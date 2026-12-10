#ifndef _PERIPHERALS_SYSTEM_TD
#define _PERIPHERALS_SYSTEM_TD

include "base.td"

def SYSTEMPeripheral : PeripheralType<"SYSTEM", "System Configuration Registers"> {
  let accessWidth = 32;
  let registers = [
    Register<"CORE_1_CONTROL_0", 0x0, 32, [
      Field<"CONTROL_CORE_1_RUNSTALL", 0, 1, ReadWrite, "Set 1 to stall core1">,
      Field<"CONTROL_CORE_1_CLKGATE_EN", 1, 1, ReadWrite, "Set 1 to open core1 clock">,
      Field<"CONTROL_CORE_1_RESETING", 2, 1, ReadWrite, "Set 1 to let core1 reset">,
    ], "Core0 control regiter 0">,
    Register<"CORE_1_CONTROL_1", 0x4, 32, [
      Field<"CONTROL_CORE_1_MESSAGE", 0, 32, ReadWrite, "it's only a R/W register, no function, software can write any value">,
    ], "Core0 control regiter 1">,
    Register<"CPU_PERI_CLK_EN", 0x8, 32, [
      Field<"CLK_EN_ASSIST_DEBUG", 6, 1, ReadWrite, "Set 1 to open assist_debug module clock">,
      Field<"CLK_EN_DEDICATED_GPIO", 7, 1, ReadWrite, "Set 1 to open dedicated_gpio module clk">,
    ], "cpu_peripheral clock configuration register">,
    Register<"CPU_PERI_RST_EN", 0xc, 32, [
      Field<"RST_EN_ASSIST_DEBUG", 6, 1, ReadWrite, "Set 1 to let assist_debug module reset">,
      Field<"RST_EN_DEDICATED_GPIO", 7, 1, ReadWrite, "Set 1 to let dedicated_gpio module reset">,
    ], "cpu_peripheral reset configuration regsiter">,
    Register<"CPU_PER_CONF", 0x10, 32, [
      Field<"CPUPERIOD_SEL", 0, 2, ReadWrite, "This field used to sel cpu clock frequent.">,
      Field<"PLL_FREQ_SEL", 2, 1, ReadWrite, "This field used to sel pll frequent.">,
      Field<"CPU_WAIT_MODE_FORCE_ON", 3, 1, ReadWrite, "Set 1 to force cpu_waiti_clk enable.">,
      Field<"CPU_WAITI_DELAY_NUM", 4, 4, ReadWrite, "This field used to set delay cycle when cpu enter waiti mode, after delay waiti_clk will close">,
    ], "cpu peripheral clock configuration register">,
    Register<"MEM_PD_MASK", 0x14, 32, [
      Field<"LSLP_MEM_PD_MASK", 0, 1, ReadWrite, "Set 1 to mask memory power down.">,
    ], "memory power down mask configuration register">,
    Register<"PERIP_CLK_EN0", 0x18, 32, [
      Field<"TIMERS_CLK_EN", 0, 1, ReadWrite, "Set 1 to enable TIMERS clock">,
      Field<"SPI01_CLK_EN", 1, 1, ReadWrite, "Set 1 to enable SPI01 clock">,
      Field<"UART_CLK_EN", 2, 1, ReadWrite, "Set 1 to enable UART clock">,
      Field<"WDG_CLK_EN", 3, 1, ReadWrite, "Set 1 to enable WDG clock">,
      Field<"I2S0_CLK_EN", 4, 1, ReadWrite, "Set 1 to enable I2S0 clock">,
      Field<"UART1_CLK_EN", 5, 1, ReadWrite, "Set 1 to enable UART1 clock">,
      Field<"SPI2_CLK_EN", 6, 1, ReadWrite, "Set 1 to enable SPI2 clock">,
      Field<"I2C_EXT0_CLK_EN", 7, 1, ReadWrite, "Set 1 to enable I2C_EXT0 clock">,
      Field<"UHCI0_CLK_EN", 8, 1, ReadWrite, "Set 1 to enable UHCI0 clock">,
      Field<"RMT_CLK_EN", 9, 1, ReadWrite, "Set 1 to enable RMT clock">,
      Field<"PCNT_CLK_EN", 10, 1, ReadWrite, "Set 1 to enable PCNT clock">,
      Field<"LEDC_CLK_EN", 11, 1, ReadWrite, "Set 1 to enable LEDC clock">,
      Field<"UHCI1_CLK_EN", 12, 1, ReadWrite, "Set 1 to enable UHCI1 clock">,
      Field<"TIMERGROUP_CLK_EN", 13, 1, ReadWrite, "Set 1 to enable TIMERGROUP clock">,
      Field<"EFUSE_CLK_EN", 14, 1, ReadWrite, "Set 1 to enable EFUSE clock">,
      Field<"TIMERGROUP1_CLK_EN", 15, 1, ReadWrite, "Set 1 to enable TIMERGROUP1 clock">,
      Field<"SPI3_CLK_EN", 16, 1, ReadWrite, "Set 1 to enable SPI3 clock">,
      Field<"PWM0_CLK_EN", 17, 1, ReadWrite, "Set 1 to enable PWM0 clock">,
      Field<"I2C_EXT1_CLK_EN", 18, 1, ReadWrite, "Set 1 to enable I2C_EXT1 clock">,
      Field<"TWAI_CLK_EN", 19, 1, ReadWrite, "Set 1 to enable CAN clock">,
      Field<"PWM1_CLK_EN", 20, 1, ReadWrite, "Set 1 to enable PWM1 clock">,
      Field<"I2S1_CLK_EN", 21, 1, ReadWrite, "Set 1 to enable I2S1 clock">,
      Field<"SPI2_DMA_CLK_EN", 22, 1, ReadWrite, "Set 1 to enable SPI2_DMA clock">,
      Field<"USB_CLK_EN", 23, 1, ReadWrite, "Set 1 to enable USB clock">,
      Field<"UART_MEM_CLK_EN", 24, 1, ReadWrite, "Set 1 to enable UART_MEM clock">,
      Field<"PWM2_CLK_EN", 25, 1, ReadWrite, "Set 1 to enable PWM2 clock">,
      Field<"PWM3_CLK_EN", 26, 1, ReadWrite, "Set 1 to enable PWM3 clock">,
      Field<"SPI3_DMA_CLK_EN", 27, 1, ReadWrite, "Set 1 to enable SPI4 clock">,
      Field<"APB_SARADC_CLK_EN", 28, 1, ReadWrite, "Set 1 to enable APB_SARADC clock">,
      Field<"SYSTIMER_CLK_EN", 29, 1, ReadWrite, "Set 1 to enable SYSTEMTIMER clock">,
      Field<"ADC2_ARB_CLK_EN", 30, 1, ReadWrite, "Set 1 to enable ADC2_ARB clock">,
      Field<"SPI4_CLK_EN", 31, 1, ReadWrite, "Set 1 to enable SPI4 clock">,
    ], "peripheral clock configuration regsiter 0">,
    Register<"PERIP_CLK_EN1", 0x1c, 32, [
      Field<"PERI_BACKUP_CLK_EN", 0, 1, ReadWrite, "Set 1 to enable BACKUP clock">,
      Field<"CRYPTO_AES_CLK_EN", 1, 1, ReadWrite, "Set 1 to enable AES clock">,
      Field<"CRYPTO_SHA_CLK_EN", 2, 1, ReadWrite, "Set 1 to enable SHA clock">,
      Field<"CRYPTO_RSA_CLK_EN", 3, 1, ReadWrite, "Set 1 to enable RSA clock">,
      Field<"CRYPTO_DS_CLK_EN", 4, 1, ReadWrite, "Set 1 to enable DS clock">,
      Field<"CRYPTO_HMAC_CLK_EN", 5, 1, ReadWrite, "Set 1 to enable HMAC clock">,
      Field<"DMA_CLK_EN", 6, 1, ReadWrite, "Set 1 to enable DMA clock">,
      Field<"SDIO_HOST_CLK_EN", 7, 1, ReadWrite, "Set 1 to enable SDIO_HOST clock">,
      Field<"LCD_CAM_CLK_EN", 8, 1, ReadWrite, "Set 1 to enable LCD_CAM clock">,
      Field<"UART2_CLK_EN", 9, 1, ReadWrite, "Set 1 to enable UART2 clock">,
      Field<"USB_DEVICE_CLK_EN", 10, 1, ReadWrite, "Set 1 to enable USB_DEVICE clock">,
    ], "peripheral clock configuration regsiter 1">,
    Register<"PERIP_RST_EN0", 0x20, 32, [
      Field<"TIMERS_RST", 0, 1, ReadWrite, "Set 1 to let TIMERS reset">,
      Field<"SPI01_RST", 1, 1, ReadWrite, "Set 1 to let SPI01 reset">,
      Field<"UART_RST", 2, 1, ReadWrite, "Set 1 to let UART reset">,
      Field<"WDG_RST", 3, 1, ReadWrite, "Set 1 to let WDG reset">,
      Field<"I2S0_RST", 4, 1, ReadWrite, "Set 1 to let I2S0 reset">,
      Field<"UART1_RST", 5, 1, ReadWrite, "Set 1 to let UART1 reset">,
      Field<"SPI2_RST", 6, 1, ReadWrite, "Set 1 to let SPI2 reset">,
      Field<"I2C_EXT0_RST", 7, 1, ReadWrite, "Set 1 to let I2C_EXT0 reset">,
      Field<"UHCI0_RST", 8, 1, ReadWrite, "Set 1 to let UHCI0 reset">,
      Field<"RMT_RST", 9, 1, ReadWrite, "Set 1 to let RMT reset">,
      Field<"PCNT_RST", 10, 1, ReadWrite, "Set 1 to let PCNT reset">,
      Field<"LEDC_RST", 11, 1, ReadWrite, "Set 1 to let LEDC reset">,
      Field<"UHCI1_RST", 12, 1, ReadWrite, "Set 1 to let UHCI1 reset">,
      Field<"TIMERGROUP_RST", 13, 1, ReadWrite, "Set 1 to let TIMERGROUP reset">,
      Field<"EFUSE_RST", 14, 1, ReadWrite, "Set 1 to let EFUSE reset">,
      Field<"TIMERGROUP1_RST", 15, 1, ReadWrite, "Set 1 to let TIMERGROUP1 reset">,
      Field<"SPI3_RST", 16, 1, ReadWrite, "Set 1 to let SPI3 reset">,
      Field<"PWM0_RST", 17, 1, ReadWrite, "Set 1 to let PWM0 reset">,
      Field<"I2C_EXT1_RST", 18, 1, ReadWrite, "Set 1 to let I2C_EXT1 reset">,
      Field<"TWAI_RST", 19, 1, ReadWrite, "Set 1 to let CAN reset">,
      Field<"PWM1_RST", 20, 1, ReadWrite, "Set 1 to let PWM1 reset">,
      Field<"I2S1_RST", 21, 1, ReadWrite, "Set 1 to let I2S1 reset">,
      Field<"SPI2_DMA_RST", 22, 1, ReadWrite, "Set 1 to let SPI2 reset">,
      Field<"USB_RST", 23, 1, ReadWrite, "Set 1 to let USB reset">,
      Field<"UART_MEM_RST", 24, 1, ReadWrite, "Set 1 to let UART_MEM reset">,
      Field<"PWM2_RST", 25, 1, ReadWrite, "Set 1 to let PWM2 reset">,
      Field<"PWM3_RST", 26, 1, ReadWrite, "Set 1 to let PWM3 reset">,
      Field<"SPI3_DMA_RST", 27, 1, ReadWrite, "Set 1 to let SPI3 reset">,
      Field<"APB_SARADC_RST", 28, 1, ReadWrite, "Set 1 to let APB_SARADC reset">,
      Field<"SYSTIMER_RST", 29, 1, ReadWrite, "Set 1 to let SYSTIMER reset">,
      Field<"ADC2_ARB_RST", 30, 1, ReadWrite, "Set 1 to let ADC2_ARB reset">,
      Field<"SPI4_RST", 31, 1, ReadWrite, "Set 1 to let SPI4 reset">,
    ], "peripheral reset configuration register0">,
    Register<"PERIP_RST_EN1", 0x24, 32, [
      Field<"PERI_BACKUP_RST", 0, 1, ReadWrite, "Set 1 to let BACKUP reset">,
      Field<"CRYPTO_AES_RST", 1, 1, ReadWrite, "Set 1 to let CRYPTO_AES reset">,
      Field<"CRYPTO_SHA_RST", 2, 1, ReadWrite, "Set 1 to let CRYPTO_SHA reset">,
      Field<"CRYPTO_RSA_RST", 3, 1, ReadWrite, "Set 1 to let CRYPTO_RSA reset">,
      Field<"CRYPTO_DS_RST", 4, 1, ReadWrite, "Set 1 to let CRYPTO_DS reset">,
      Field<"CRYPTO_HMAC_RST", 5, 1, ReadWrite, "Set 1 to let CRYPTO_HMAC reset">,
      Field<"DMA_RST", 6, 1, ReadWrite, "Set 1 to let DMA reset">,
      Field<"SDIO_HOST_RST", 7, 1, ReadWrite, "Set 1 to let SDIO_HOST reset">,
      Field<"LCD_CAM_RST", 8, 1, ReadWrite, "Set 1 to let LCD_CAM reset">,
      Field<"UART2_RST", 9, 1, ReadWrite, "Set 1 to let UART2 reset">,
      Field<"USB_DEVICE_RST", 10, 1, ReadWrite, "Set 1 to let USB_DEVICE reset">,
    ], "peripheral reset configuration regsiter 1">,
    Register<"BT_LPCK_DIV_INT", 0x28, 32, [
      Field<"BT_LPCK_DIV_NUM", 0, 12, ReadWrite, "This field is lower power clock frequent division factor">,
    ], "low power clock frequent division factor configuration regsiter">,
    Register<"BT_LPCK_DIV_FRAC", 0x2c, 32, [
      Field<"BT_LPCK_DIV_B", 0, 12, ReadWrite, "This field is lower power clock frequent division factor b">,
      Field<"BT_LPCK_DIV_A", 12, 12, ReadWrite, "This field is lower power clock frequent division factor a">,
      Field<"LPCLK_SEL_RTC_SLOW", 24, 1, ReadWrite, "Set 1 to select rtc-slow clock as rtc low power clock">,
      Field<"LPCLK_SEL_8M", 25, 1, ReadWrite, "Set 1 to select 8m clock as rtc low power clock">,
      Field<"LPCLK_SEL_XTAL", 26, 1, ReadWrite, "Set 1 to select xtal clock as rtc low power clock">,
      Field<"LPCLK_SEL_XTAL32K", 27, 1, ReadWrite, "Set 1 to select xtal32k clock as low power clock">,
      Field<"LPCLK_RTC_EN", 28, 1, ReadWrite, "Set 1 to enable RTC low power clock">,
    ], "low power clock configuration register">,
    Register<"CPU_INTR_FROM_CPU_0", 0x30, 32, [
      Field<"CPU_INTR_FROM_CPU_0", 0, 1, ReadWrite, "Set 1 to generate cpu interrupt 0">,
    ], "interrupt source register 0">,
    Register<"CPU_INTR_FROM_CPU_1", 0x34, 32, [
      Field<"CPU_INTR_FROM_CPU_1", 0, 1, ReadWrite, "Set 1 to generate cpu interrupt 1">,
    ], "interrupt source register 1">,
    Register<"CPU_INTR_FROM_CPU_2", 0x38, 32, [
      Field<"CPU_INTR_FROM_CPU_2", 0, 1, ReadWrite, "Set 1 to generate cpu interrupt 2">,
    ], "interrupt source register 2">,
    Register<"CPU_INTR_FROM_CPU_3", 0x3c, 32, [
      Field<"CPU_INTR_FROM_CPU_3", 0, 1, ReadWrite, "Set 1 to generate cpu interrupt 3">,
    ], "interrupt source register 3">,
    Register<"RSA_PD_CTRL", 0x40, 32, [
      Field<"RSA_MEM_PD", 0, 1, ReadWrite, "Set 1 to power down RSA memory. This bit has the lowest priority.When Digital Signature occupies the RSA, this bit is invalid.">,
      Field<"RSA_MEM_FORCE_PU", 1, 1, ReadWrite, "Set 1 to force power up RSA memory, this bit has the second highest priority.">,
      Field<"RSA_MEM_FORCE_PD", 2, 1, ReadWrite, "Set 1 to force power down RSA memory,this bit has the highest priority.">,
    ], "rsa memory power control register">,
    Register<"EDMA_CTRL", 0x44, 32, [
      Field<"EDMA_CLK_ON", 0, 1, ReadWrite, "Set 1 to enable EDMA clock.">,
      Field<"EDMA_RESET", 1, 1, ReadWrite, "Set 1 to let EDMA reset">,
    ], "EDMA control register">,
    Register<"CACHE_CONTROL", 0x48, 32, [
      Field<"ICACHE_CLK_ON", 0, 1, ReadWrite, "Set 1 to enable icache clock">,
      Field<"ICACHE_RESET", 1, 1, ReadWrite, "Set 1 to let icache reset">,
      Field<"DCACHE_CLK_ON", 2, 1, ReadWrite, "Set 1 to enable dcache clock">,
      Field<"DCACHE_RESET", 3, 1, ReadWrite, "Set 1 to let dcache reset">,
    ], "Cache control register">,
    Register<"EXTERNAL_DEVICE_ENCRYPT_DECRYPT_CONTROL", 0x4c, 32, [
      Field<"ENABLE_SPI_MANUAL_ENCRYPT", 0, 1, ReadWrite, "Set 1 to enable the SPI manual encrypt.">,
      Field<"ENABLE_DOWNLOAD_DB_ENCRYPT", 1, 1, ReadWrite, "Set 1 to enable download DB encrypt.">,
      Field<"ENABLE_DOWNLOAD_G0CB_DECRYPT", 2, 1, ReadWrite, "Set 1 to enable download G0CB decrypt">,
      Field<"ENABLE_DOWNLOAD_MANUAL_ENCRYPT", 3, 1, ReadWrite, "Set 1 to enable download manual encrypt">,
    ], "External memory encrypt and decrypt control register">,
    Register<"RTC_FASTMEM_CONFIG", 0x50, 32, [
      Field<"RTC_MEM_CRC_START", 8, 1, ReadWrite, "Set 1 to start the CRC of RTC memory">,
      Field<"RTC_MEM_CRC_ADDR", 9, 11, ReadWrite, "This field is used to set address of RTC memory for CRC.">,
      Field<"RTC_MEM_CRC_LEN", 20, 11, ReadWrite, "This field is used to set length of RTC memory for CRC based on start address.">,
      Field<"RTC_MEM_CRC_FINISH", 31, 1, Read, "This bit stores the status of RTC memory CRC.1 means finished.">,
    ], "RTC fast memory configuration register">,
    Register<"RTC_FASTMEM_CRC", 0x54, 32, [
      Field<"RTC_MEM_CRC_RES", 0, 32, Read, "This field stores the CRC result of RTC memory.">,
    ], "RTC fast memory CRC control register">,
    Register<"REDUNDANT_ECO_CTRL", 0x58, 32, [
      Field<"REDUNDANT_ECO_DRIVE", 0, 1, ReadWrite, "******* Description ***********">,
      Field<"REDUNDANT_ECO_RESULT", 1, 1, Read, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"CLOCK_GATE", 0x5c, 32, [
      Field<"CLK_EN", 0, 1, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"SYSCLK_CONF", 0x60, 32, [
      Field<"PRE_DIV_CNT", 0, 10, ReadWrite, "This field is used to set the count of prescaler of XTAL_CLK.">,
      Field<"SOC_CLK_SEL", 10, 2, ReadWrite, "This field is used to select soc clock.">,
      Field<"CLK_XTAL_FREQ", 12, 7, Read, "This field is used to read xtal frequency in MHz.">,
      Field<"CLK_DIV_EN", 19, 1, Read, "Reserved.">,
    ], "System clock configuration register.">,
    Register<"MEM_PVT", 0x64, 32, [
      Field<"MEM_PATH_LEN", 0, 4, ReadWrite, "******* Description ***********">,
      Field<"MEM_ERR_CNT_CLR", 4, 1, Write, "******* Description ***********">,
      Field<"MONITOR_EN", 5, 1, ReadWrite, "******* Description ***********">,
      Field<"MEM_TIMING_ERR_CNT", 6, 16, Read, "******* Description ***********">,
      Field<"MEM_VT_SEL", 22, 2, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"COMB_PVT_LVT_CONF", 0x68, 32, [
      Field<"COMB_PATH_LEN_LVT", 0, 5, ReadWrite, "******* Description ***********">,
      Field<"COMB_ERR_CNT_CLR_LVT", 5, 1, Write, "******* Description ***********">,
      Field<"COMB_PVT_MONITOR_EN_LVT", 6, 1, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"COMB_PVT_NVT_CONF", 0x6c, 32, [
      Field<"COMB_PATH_LEN_NVT", 0, 5, ReadWrite, "******* Description ***********">,
      Field<"COMB_ERR_CNT_CLR_NVT", 5, 1, Write, "******* Description ***********">,
      Field<"COMB_PVT_MONITOR_EN_NVT", 6, 1, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"COMB_PVT_HVT_CONF", 0x70, 32, [
      Field<"COMB_PATH_LEN_HVT", 0, 5, ReadWrite, "******* Description ***********">,
      Field<"COMB_ERR_CNT_CLR_HVT", 5, 1, Write, "******* Description ***********">,
      Field<"COMB_PVT_MONITOR_EN_HVT", 6, 1, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"COMB_PVT_ERR_LVT_SITE0", 0x74, 32, [
      Field<"COMB_TIMING_ERR_CNT_LVT_SITE0", 0, 16, Read, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"COMB_PVT_ERR_NVT_SITE0", 0x78, 32, [
      Field<"COMB_TIMING_ERR_CNT_NVT_SITE0", 0, 16, Read, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"COMB_PVT_ERR_HVT_SITE0", 0x7c, 32, [
      Field<"COMB_TIMING_ERR_CNT_HVT_SITE0", 0, 16, Read, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"COMB_PVT_ERR_LVT_SITE1", 0x80, 32, [
      Field<"COMB_TIMING_ERR_CNT_LVT_SITE1", 0, 16, Read, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"COMB_PVT_ERR_NVT_SITE1", 0x84, 32, [
      Field<"COMB_TIMING_ERR_CNT_NVT_SITE1", 0, 16, Read, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"COMB_PVT_ERR_HVT_SITE1", 0x88, 32, [
      Field<"COMB_TIMING_ERR_CNT_HVT_SITE1", 0, 16, Read, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"COMB_PVT_ERR_LVT_SITE2", 0x8c, 32, [
      Field<"COMB_TIMING_ERR_CNT_LVT_SITE2", 0, 16, Read, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"COMB_PVT_ERR_NVT_SITE2", 0x90, 32, [
      Field<"COMB_TIMING_ERR_CNT_NVT_SITE2", 0, 16, Read, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"COMB_PVT_ERR_HVT_SITE2", 0x94, 32, [
      Field<"COMB_TIMING_ERR_CNT_HVT_SITE2", 0, 16, Read, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"COMB_PVT_ERR_LVT_SITE3", 0x98, 32, [
      Field<"COMB_TIMING_ERR_CNT_LVT_SITE3", 0, 16, Read, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"COMB_PVT_ERR_NVT_SITE3", 0x9c, 32, [
      Field<"COMB_TIMING_ERR_CNT_NVT_SITE3", 0, 16, Read, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"COMB_PVT_ERR_HVT_SITE3", 0xa0, 32, [
      Field<"COMB_TIMING_ERR_CNT_HVT_SITE3", 0, 16, Read, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"DATE", 0xffc, 32, [
      Field<"DATE", 0, 28, ReadWrite, "version register">,
    ], "version register">,
  ];
}

class SYSTEMInstance<string Name, int Base> : PeripheralInstance<Name, Base, SYSTEMPeripheral>;
def SYSTEM : SYSTEMInstance<"SYSTEM", 0x600c0000>;

#endif // _PERIPHERALS_SYSTEM_TD
