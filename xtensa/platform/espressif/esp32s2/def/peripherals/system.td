#ifndef _PERIPHERALS_SYSTEM_TD
#define _PERIPHERALS_SYSTEM_TD

include "base.td"

def SYSTEMPeripheral : PeripheralType<"SYSTEM", "System Configuration Registers"> {
  let accessWidth = 32;
  let registers = [
    Register<"ROM_CTRL_0", 0x0, 32, [
      Field<"ROM_FO", 0, 2, ReadWrite, "This field is used to force on clock gate of internal ROM.">,
    ], "System ROM configuration register 0">,
    Register<"ROM_CTRL_1", 0x4, 32, [
      Field<"ROM_FORCE_PD", 0, 2, ReadWrite, "This field is used to power down internal ROM.">,
      Field<"ROM_FORCE_PU", 2, 2, ReadWrite, "This field is used to power up internal ROM.">,
    ], "System ROM configuration register 1">,
    Register<"SRAM_CTRL_0", 0x8, 32, [
      Field<"SRAM_FO", 0, 22, ReadWrite, "This field is used to force on clock gate of internal SRAM.">,
    ], "System SRAM configuration register 0">,
    Register<"SRAM_CTRL_1", 0xc, 32, [
      Field<"SRAM_FORCE_PD", 0, 22, ReadWrite, "This field is used to power down internal SRAM.">,
    ], "System SRAM configuration register 1">,
    Register<"CPU_PERI_CLK_EN", 0x10, 32, [
      Field<"CLK_EN_DEDICATED_GPIO", 7, 1, ReadWrite, "Set this bit to enable clock of DEDICATED GPIO module.">,
    ], "CPU peripheral clock enable register">,
    Register<"CPU_PERI_RST_EN", 0x14, 32, [
      Field<"RST_EN_DEDICATED_GPIO", 7, 1, ReadWrite, "Set this bit to reset DEDICATED GPIO module.">,
    ], "CPU peripheral reset register">,
    Register<"CPU_PER_CONF", 0x18, 32, [
      Field<"CPUPERIOD_SEL", 0, 2, ReadWrite, "This field is used to select the clock frequency of CPU or CPU period.">,
      Field<"PLL_FREQ_SEL", 2, 1, ReadWrite, "This field is used to select the PLL clock frequency based on CPU period.">,
      Field<"CPU_WAIT_MODE_FORCE_ON", 3, 1, ReadWrite, "Set this bit to force on CPU wait mode. In this mode, the clock gate of CPU is turned off until any interrupts happen. This mode could also be force on via WAITI instruction.">,
      Field<"CPU_WAITI_DELAY_NUM", 4, 4, ReadWrite, "Sets the number of delay cycles to enter CPU wait mode after a WAITI instruction.">,
    ], "CPU peripheral clock configuration register">,
    Register<"JTAG_CTRL_0", 0x1c, 32, [
      Field<"CANCEL_EFUSE_DISABLE_JTAG_TEMPORARY_0", 0, 32, Write, "Stores the 0 to 31 bits of the 256 bits register used to cancel the temporary disable of eFuse to JTAG.">,
    ], "JTAG configuration register 0">,
    Register<"JTAG_CTRL_1", 0x20, 32, [
      Field<"CANCEL_EFUSE_DISABLE_JTAG_TEMPORARY_1", 0, 32, Write, "Stores the 32 to 63 bits of the 256 bits register used to cancel the temporary disable of eFuse to JTAG.">,
    ], "JTAG configuration register 1">,
    Register<"JTAG_CTRL_2", 0x24, 32, [
      Field<"CANCEL_EFUSE_DISABLE_JTAG_TEMPORARY_2", 0, 32, Write, "Stores the 64 to 95 bits of the 256 bits register used to cancel the temporary disable of eFuse to JTAG.">,
    ], "JTAG configuration register 2">,
    Register<"JTAG_CTRL_3", 0x28, 32, [
      Field<"CANCEL_EFUSE_DISABLE_JTAG_TEMPORARY_3", 0, 32, Write, "Stores the 96 to 127 bits of the 256 bits register used to cancel the temporary disable of eFuse to JTAG.">,
    ], "JTAG configuration register 3">,
    Register<"JTAG_CTRL_4", 0x2c, 32, [
      Field<"CANCEL_EFUSE_DISABLE_JTAG_TEMPORARY_4", 0, 32, Write, "Stores the 128 to 159 bits of the 256 bits register used to cancel the temporary disable of eFuse to JTAG.">,
    ], "JTAG configuration register 4">,
    Register<"JTAG_CTRL_5", 0x30, 32, [
      Field<"CANCEL_EFUSE_DISABLE_JTAG_TEMPORARY_5", 0, 32, Write, "Stores the 160 to 191 bits of the 256 bits register used to cancel the temporary disable of eFuse to JTAG.">,
    ], "JTAG configuration register 5">,
    Register<"JTAG_CTRL_6", 0x34, 32, [
      Field<"CANCEL_EFUSE_DISABLE_JTAG_TEMPORARY_6", 0, 32, Write, "Stores the 192 to 223 bits of the 256 bits register used to cancel the temporary disable of eFuse to JTAG.">,
    ], "JTAG configuration register 6">,
    Register<"JTAG_CTRL_7", 0x38, 32, [
      Field<"CANCEL_EFUSE_DISABLE_JTAG_TEMPORARY_7", 0, 32, Write, "Stores the 0 to 224 bits of the 255 bits register used to cancel the temporary disable of eFuse to JTAG.">,
    ], "JTAG configuration register 7">,
    Register<"MEM_PD_MASK", 0x3c, 32, [
      Field<"LSLP_MEM_PD_MASK", 0, 1, ReadWrite, "Set this bit to allow the memory to work as usual when the chip enters the light-sleep state.">,
    ], "Memory power-related controlling register (under low-sleep)">,
    Register<"PERIP_CLK_EN0", 0x40, 32, [
      Field<"TIMERS_CLK_EN", 0, 1, ReadWrite, "Set this bit to enable clock of timers.">,
      Field<"SPI01_CLK_EN", 1, 1, ReadWrite, "Set this bit to enable clock of SPI0 and SPI1.">,
      Field<"UART_CLK_EN", 2, 1, ReadWrite, "Set this bit to enable clock of UART0.">,
      Field<"WDG_CLK_EN", 3, 1, ReadWrite, "Set this bit to enable clock of WDG.">,
      Field<"I2S0_CLK_EN", 4, 1, ReadWrite, "Set this bit to enable clock of I2S0.">,
      Field<"UART1_CLK_EN", 5, 1, ReadWrite, "Set this bit to enable clock of UART1.">,
      Field<"SPI2_CLK_EN", 6, 1, ReadWrite, "Set this bit to enable clock of SPI2.">,
      Field<"I2C_EXT0_CLK_EN", 7, 1, ReadWrite, "Set this bit to enable clock of I2C EXT0.">,
      Field<"UHCI0_CLK_EN", 8, 1, ReadWrite, "Set this bit to enable clock of UHCI0.">,
      Field<"RMT_CLK_EN", 9, 1, ReadWrite, "Set this bit to enable clock of remote controller.">,
      Field<"PCNT_CLK_EN", 10, 1, ReadWrite, "Set this bit to enable clock of pulse count.">,
      Field<"LEDC_CLK_EN", 11, 1, ReadWrite, "Set this bit to enable clock of LED PWM.">,
      Field<"UHCI1_CLK_EN", 12, 1, ReadWrite, "Set this bit to enable clock of UHCI1.">,
      Field<"TIMERGROUP_CLK_EN", 13, 1, ReadWrite, "Set this bit to enable clock of timer group0.">,
      Field<"EFUSE_CLK_EN", 14, 1, ReadWrite, "Set this bit to enable clock of eFuse.">,
      Field<"TIMERGROUP1_CLK_EN", 15, 1, ReadWrite, "Set this bit to enable clock of timer group1.">,
      Field<"SPI3_CLK_EN", 16, 1, ReadWrite, "Set this bit to enable clock of SPI3.">,
      Field<"PWM0_CLK_EN", 17, 1, ReadWrite, "Set this bit to enable clock of PWM0.">,
      Field<"I2C_EXT1_CLK_EN", 18, 1, ReadWrite, "Set this bit to enable clock of I2C EXT1.">,
      Field<"TWAI_CLK_EN", 19, 1, ReadWrite, "Set this bit to enable clock of CAN.">,
      Field<"PWM1_CLK_EN", 20, 1, ReadWrite, "Set this bit to enable clock of PWM1.">,
      Field<"I2S1_CLK_EN", 21, 1, ReadWrite, "Set this bit to enable clock of I2S1.">,
      Field<"SPI2_DMA_CLK_EN", 22, 1, ReadWrite, "Set this bit to enable clock of SPI2 DMA.">,
      Field<"USB_CLK_EN", 23, 1, ReadWrite, "Set this bit to enable clock of USB.">,
      Field<"UART_MEM_CLK_EN", 24, 1, ReadWrite, "Set this bit to enable clock of UART memory.">,
      Field<"PWM2_CLK_EN", 25, 1, ReadWrite, "Set this bit to enable clock of PWM2.">,
      Field<"PWM3_CLK_EN", 26, 1, ReadWrite, "Set this bit to enable clock of PWM3.">,
      Field<"SPI3_DMA_CLK_EN", 27, 1, ReadWrite, "Set this bit to enable clock of SPI3 DMA.">,
      Field<"APB_SARADC_CLK_EN", 28, 1, ReadWrite, "Set this bit to enable clock of SAR ADC.">,
      Field<"SYSTIMER_CLK_EN", 29, 1, ReadWrite, "Set this bit to enable clock of system timer.">,
      Field<"ADC2_ARB_CLK_EN", 30, 1, ReadWrite, "Set this bit to enable clock of aribiter of ADC2.">,
      Field<"SPI4_CLK_EN", 31, 1, ReadWrite, "Set this bit to enable clock of SPI4.">,
    ], "System peripheral clock (for hardware accelerators) enable register">,
    Register<"PERIP_CLK_EN1", 0x44, 32, [
      Field<"CRYPTO_AES_CLK_EN", 1, 1, ReadWrite, "Set this bit to enable clock of cryptography AES.">,
      Field<"CRYPTO_SHA_CLK_EN", 2, 1, ReadWrite, "Set this bit to enable clock of cryptography SHA.">,
      Field<"CRYPTO_RSA_CLK_EN", 3, 1, ReadWrite, "Set this bit to enable clock of cryptography RSA.">,
      Field<"CRYPTO_DS_CLK_EN", 4, 1, ReadWrite, "Set this bit to enable clock of cryptography Digital Signature.">,
      Field<"CRYPTO_HMAC_CLK_EN", 5, 1, ReadWrite, "Set this bit to enable clock of cryptography HMAC.">,
      Field<"CRYPTO_DMA_CLK_EN", 6, 1, ReadWrite, "Set this bit to enable clock of cryptography DMA.">,
    ], "System peripheral clock (for hardware accelerators) enable register 1">,
    Register<"PERIP_RST_EN0", 0x48, 32, [
      Field<"TIMERS_RST", 0, 1, ReadWrite, "Set this bit to reset timers.">,
      Field<"SPI01_RST", 1, 1, ReadWrite, "Set this bit to reset SPI0 and SPI1.">,
      Field<"UART_RST", 2, 1, ReadWrite, "Set this bit to reset UART0.">,
      Field<"WDG_RST", 3, 1, ReadWrite, "Set this bit to reset WDG.">,
      Field<"I2S0_RST", 4, 1, ReadWrite, "Set this bit to reset I2S0.">,
      Field<"UART1_RST", 5, 1, ReadWrite, "Set this bit to reset UART1.">,
      Field<"SPI2_RST", 6, 1, ReadWrite, "Set this bit to reset SPI2.">,
      Field<"I2C_EXT0_RST", 7, 1, ReadWrite, "Set this bit to reset I2C EXT0.">,
      Field<"UHCI0_RST", 8, 1, ReadWrite, "Set this bit to reset UHCI0.">,
      Field<"RMT_RST", 9, 1, ReadWrite, "Set this bit to reset remote controller.">,
      Field<"PCNT_RST", 10, 1, ReadWrite, "Set this bit to reset pulse count.">,
      Field<"LEDC_RST", 11, 1, ReadWrite, "Set this bit to reset LED PWM.">,
      Field<"UHCI1_RST", 12, 1, ReadWrite, "Set this bit to reset UHCI1.">,
      Field<"TIMERGROUP_RST", 13, 1, ReadWrite, "Set this bit to reset timer group0.">,
      Field<"EFUSE_RST", 14, 1, ReadWrite, "Set this bit to reset eFuse.">,
      Field<"TIMERGROUP1_RST", 15, 1, ReadWrite, "Set this bit to reset timer group1.">,
      Field<"SPI3_RST", 16, 1, ReadWrite, "Set this bit to reset SPI3.">,
      Field<"PWM0_RST", 17, 1, ReadWrite, "Set this bit to reset PWM0.">,
      Field<"I2C_EXT1_RST", 18, 1, ReadWrite, "Set this bit to reset I2C EXT1.">,
      Field<"TWAI_RST", 19, 1, ReadWrite, "Set this bit to reset CAN.">,
      Field<"PWM1_RST", 20, 1, ReadWrite, "Set this bit to reset PWM1.">,
      Field<"I2S1_RST", 21, 1, ReadWrite, "Set this bit to reset I2S1.">,
      Field<"SPI2_DMA_RST", 22, 1, ReadWrite, "Set this bit to reset SPI2 DMA.">,
      Field<"USB_RST", 23, 1, ReadWrite, "Set this bit to reset USB.">,
      Field<"UART_MEM_RST", 24, 1, ReadWrite, "Set this bit to reset UART memory.">,
      Field<"PWM2_RST", 25, 1, ReadWrite, "Set this bit to reset PWM2.">,
      Field<"PWM3_RST", 26, 1, ReadWrite, "Set this bit to reset PWM3.">,
      Field<"SPI3_DMA_RST", 27, 1, ReadWrite, "Set this bit to reset SPI3 DMA.">,
      Field<"APB_SARADC_RST", 28, 1, ReadWrite, "Set this bit to reset SAR ADC.">,
      Field<"SYSTIMER_RST", 29, 1, ReadWrite, "Set this bit to reset system timer.">,
      Field<"ADC2_ARB_RST", 30, 1, ReadWrite, "Set this bit to reset aribiter of ADC2.">,
      Field<"SPI4_RST", 31, 1, ReadWrite, "Set this bit to reset SPI4.">,
    ], "System peripheral (hardware accelerators) reset register 0">,
    Register<"PERIP_RST_EN1", 0x4c, 32, [
      Field<"CRYPTO_AES_RST", 1, 1, ReadWrite, "Set this bit to reset cryptography AES.">,
      Field<"CRYPTO_SHA_RST", 2, 1, ReadWrite, "Set this bit to reset cryptography SHA.">,
      Field<"CRYPTO_RSA_RST", 3, 1, ReadWrite, "Set this bit to reset cryptography RSA.">,
      Field<"CRYPTO_DS_RST", 4, 1, ReadWrite, "Set this bit to reset cryptography digital signature.">,
      Field<"CRYPTO_HMAC_RST", 5, 1, ReadWrite, "Set this bit to reset cryptography HMAC.">,
      Field<"CRYPTO_DMA_RST", 6, 1, ReadWrite, "Set this bit to reset cryptography DMA.">,
    ], "System peripheral (hardware accelerators) reset register 1">,
    Register<"LPCK_DIV_INT", 0x50, 32, [
      Field<"LPCK_DIV_NUM", 0, 12, ReadWrite, "This field is used to set the integer number of the divider value.">,
    ], "Low power clock divider integer register">,
    Register<"BT_LPCK_DIV_FRAC", 0x54, 32, [
      Field<"LPCLK_SEL_RTC_SLOW", 24, 1, ReadWrite, "Set this bit to select RTC slow clock as the low power clock.">,
      Field<"LPCLK_SEL_8M", 25, 1, ReadWrite, "Set this bit to select 8m clock as the low power clock.">,
      Field<"LPCLK_SEL_XTAL", 26, 1, ReadWrite, "Set this bit to select xtal clock as the low power clock.">,
      Field<"LPCLK_SEL_XTAL32K", 27, 1, ReadWrite, "Set this bit to select xtal32k clock as the low power clock.">,
      Field<"LPCLK_RTC_EN", 28, 1, ReadWrite, "Set this bit to enable the RTC low power clock.">,
    ], "Divider fraction configuration register for low-power clock">,
    Register<"CPU_INTR_FROM_CPU_0", 0x58, 32, [
      Field<"CPU_INTR_FROM_CPU_0", 0, 1, ReadWrite, "Set this bit to generate CPU interrupt 0. This bit needs to be reset by software in the ISR process.">,
    ], "CPU interrupt controlling register 0">,
    Register<"CPU_INTR_FROM_CPU_1", 0x5c, 32, [
      Field<"CPU_INTR_FROM_CPU_1", 0, 1, ReadWrite, "Set this bit to generate CPU interrupt 1. This bit needs to be reset by software in the ISR process.">,
    ], "CPU interrupt controlling register 1">,
    Register<"CPU_INTR_FROM_CPU_2", 0x60, 32, [
      Field<"CPU_INTR_FROM_CPU_2", 0, 1, ReadWrite, "Set this bit to generate CPU interrupt 2. This bit needs to be reset by software in the ISR process.">,
    ], "CPU interrupt controlling register 2">,
    Register<"CPU_INTR_FROM_CPU_3", 0x64, 32, [
      Field<"CPU_INTR_FROM_CPU_3", 0, 1, ReadWrite, "Set this bit to generate CPU interrupt 3. This bit needs to be reset by software in the ISR process.">,
    ], "CPU interrupt controlling register 3">,
    Register<"RSA_PD_CTRL", 0x68, 32, [
      Field<"RSA_MEM_PD", 0, 1, ReadWrite, "Set this bit to power down RSA memory. This bit has the lowest priority. When Digital Signature occupies the RSA, this bit is invalid.">,
      Field<"RSA_MEM_FORCE_PU", 1, 1, ReadWrite, "Set this bit to force power up RSA memory. This bit has the second highest priority.">,
      Field<"RSA_MEM_FORCE_PD", 2, 1, ReadWrite, "Set this bit to force power down RSA memory. This bit has the highest priority.">,
    ], "RSA memory remapping register">,
    Register<"BUSTOEXTMEM_ENA", 0x6c, 32, [
      Field<"BUSTOEXTMEM_ENA", 0, 1, ReadWrite, "Set this bit to enable bus to EDMA.">,
    ], "EDMA enable register">,
    Register<"CACHE_CONTROL", 0x70, 32, [
      Field<"PRO_ICACHE_CLK_ON", 0, 1, ReadWrite, "Set this bit to enable clock of i-cache.">,
      Field<"PRO_DCACHE_CLK_ON", 1, 1, ReadWrite, "Set this bit to enable clock of d-cache.">,
      Field<"PRO_CACHE_RESET", 2, 1, ReadWrite, "Set this bit to reset cache.">,
    ], "Cache control register">,
    Register<"EXTERNAL_DEVICE_ENCRYPT_DECRYPT_CONTROL", 0x74, 32, [
      Field<"ENABLE_SPI_MANUAL_ENCRYPT", 0, 1, ReadWrite, "Set this bit to enable Manual Encryption under SPI Boot mode.">,
      Field<"ENABLE_DOWNLOAD_DB_ENCRYPT", 1, 1, ReadWrite, "Set this bit to enable Auto Encryption under Download Boot mode.">,
      Field<"ENABLE_DOWNLOAD_G0CB_DECRYPT", 2, 1, ReadWrite, "Set this bit to enable Auto Decryption under Download Boot mode.">,
      Field<"ENABLE_DOWNLOAD_MANUAL_ENCRYPT", 3, 1, ReadWrite, "Set this bit to enable Manual Encryption under Download Boot mode.">,
    ], "External memory encrypt and decrypt controlling register">,
    Register<"RTC_FASTMEM_CONFIG", 0x78, 32, [
      Field<"RTC_MEM_CRC_START", 8, 1, ReadWrite, "Set this bit to start the CRC of RTC memory.">,
      Field<"RTC_MEM_CRC_ADDR", 9, 11, ReadWrite, "This field is used to set address of RTC memory for CRC.">,
      Field<"RTC_MEM_CRC_LEN", 20, 11, ReadWrite, "This field is used to set length of RTC memory for CRC based on start address.">,
      Field<"RTC_MEM_CRC_FINISH", 31, 1, Read, "This bit stores the status of RTC memory CRC. High level means finished while low level means not finished.">,
    ], "RTC fast memory configuration register">,
    Register<"RTC_FASTMEM_CRC", 0x7c, 32, [
      Field<"RTC_MEM_CRC_RES", 0, 32, Read, "This field stores the CRC result of RTC memory.">,
    ], "RTC fast memory CRC controlling register">,
    Register<"REDUNDANT_ECO_CTRL", 0x80, 32, [
      Field<"REDUNDANT_ECO_DRIVE", 0, 1, ReadWrite, "The redundant ECO drive bit to avoid optimization in circuits.">,
      Field<"REDUNDANT_ECO_RESULT", 1, 1, Read, "The redundant ECO result bit to avoid optimization in circuits.">,
    ], "Redundant ECO control register">,
    Register<"CLOCK_GATE", 0x84, 32, [
      Field<"CLK_EN", 0, 1, ReadWrite, "Set this bit to enable clock of this module.">,
    ], "Clock gate control register">,
    Register<"SRAM_CTRL_2", 0x88, 32, [
      Field<"SRAM_FORCE_PU", 0, 22, ReadWrite, "This field is used to power up internal SRAM.">,
    ], "System SRAM configuration register 2">,
    Register<"SYSCLK_CONF", 0x8c, 32, [
      Field<"PRE_DIV_CNT", 0, 10, ReadWrite, "This field is used to set the count of prescaler of XTAL\\_CLK.">,
      Field<"SOC_CLK_SEL", 10, 2, ReadWrite, "This field is used to select SOC clock.">,
      Field<"CLK_XTAL_FREQ", 12, 7, Read, "This field is used to read XTAL frequency in MHz.">,
      Field<"CLK_DIV_EN", 19, 1, Read, "Not used, extends from ESP32.">,
    ], "SoC clock configuration register">,
    Register<"DATE", 0xffc, 32, [
      Field<"DATE", 0, 28, ReadWrite, "Version control register.">,
    ], "Version control register">,
  ];
}

class SYSTEMInstance<string Name, int Base> : PeripheralInstance<Name, Base, SYSTEMPeripheral>;
def SYSTEM : SYSTEMInstance<"SYSTEM", 0x3f4c0000>;

#endif // _PERIPHERALS_SYSTEM_TD
