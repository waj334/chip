#ifndef _PERIPHERALS_SYSTEM_TD
#define _PERIPHERALS_SYSTEM_TD

include "base.td"

def SYSTEMPeripheral : PeripheralType<"SYSTEM", "System Configuration Registers"> {
  let accessWidth = 32;
  let registers = [
    Register<"CPU_PERI_CLK_EN", 0x0, 32, [
      Field<"CLK_EN_ASSIST_DEBUG", 6, 1, ReadWrite, "reg_clk_en_assist_debug">,
      Field<"CLK_EN_DEDICATED_GPIO", 7, 1, ReadWrite, "reg_clk_en_dedicated_gpio">,
    ], "cpu_peripheral clock gating register">,
    Register<"CPU_PERI_RST_EN", 0x4, 32, [
      Field<"RST_EN_ASSIST_DEBUG", 6, 1, ReadWrite, "reg_rst_en_assist_debug">,
      Field<"RST_EN_DEDICATED_GPIO", 7, 1, ReadWrite, "reg_rst_en_dedicated_gpio">,
    ], "cpu_peripheral reset register">,
    Register<"CPU_PER_CONF", 0x8, 32, [
      Field<"CPUPERIOD_SEL", 0, 2, ReadWrite, "reg_cpuperiod_sel">,
      Field<"PLL_FREQ_SEL", 2, 1, ReadWrite, "reg_pll_freq_sel">,
      Field<"CPU_WAIT_MODE_FORCE_ON", 3, 1, ReadWrite, "reg_cpu_wait_mode_force_on">,
      Field<"CPU_WAITI_DELAY_NUM", 4, 4, ReadWrite, "reg_cpu_waiti_delay_num">,
    ], "cpu clock config register">,
    Register<"MEM_PD_MASK", 0xc, 32, [
      Field<"LSLP_MEM_PD_MASK", 0, 1, ReadWrite, "reg_lslp_mem_pd_mask">,
    ], "memory power down mask register">,
    Register<"PERIP_CLK_EN0", 0x10, 32, [
      Field<"TIMERS_CLK_EN", 0, 1, ReadWrite, "reg_timers_clk_en">,
      Field<"SPI01_CLK_EN", 1, 1, ReadWrite, "reg_spi01_clk_en">,
      Field<"UART_CLK_EN", 2, 1, ReadWrite, "reg_uart_clk_en">,
      Field<"WDG_CLK_EN", 3, 1, ReadWrite, "reg_wdg_clk_en">,
      Field<"I2S0_CLK_EN", 4, 1, ReadWrite, "reg_i2s0_clk_en">,
      Field<"UART1_CLK_EN", 5, 1, ReadWrite, "reg_uart1_clk_en">,
      Field<"SPI2_CLK_EN", 6, 1, ReadWrite, "reg_spi2_clk_en">,
      Field<"I2C_EXT0_CLK_EN", 7, 1, ReadWrite, "reg_ext0_clk_en">,
      Field<"UHCI0_CLK_EN", 8, 1, ReadWrite, "reg_uhci0_clk_en">,
      Field<"RMT_CLK_EN", 9, 1, ReadWrite, "reg_rmt_clk_en">,
      Field<"PCNT_CLK_EN", 10, 1, ReadWrite, "reg_pcnt_clk_en">,
      Field<"LEDC_CLK_EN", 11, 1, ReadWrite, "reg_ledc_clk_en">,
      Field<"UHCI1_CLK_EN", 12, 1, ReadWrite, "reg_uhci1_clk_en">,
      Field<"TIMERGROUP_CLK_EN", 13, 1, ReadWrite, "reg_timergroup_clk_en">,
      Field<"EFUSE_CLK_EN", 14, 1, ReadWrite, "reg_efuse_clk_en">,
      Field<"TIMERGROUP1_CLK_EN", 15, 1, ReadWrite, "reg_timergroup1_clk_en">,
      Field<"SPI3_CLK_EN", 16, 1, ReadWrite, "reg_spi3_clk_en">,
      Field<"PWM0_CLK_EN", 17, 1, ReadWrite, "reg_pwm0_clk_en">,
      Field<"EXT1_CLK_EN", 18, 1, ReadWrite, "reg_ext1_clk_en">,
      Field<"TWAI_CLK_EN", 19, 1, ReadWrite, "reg_can_clk_en">,
      Field<"PWM1_CLK_EN", 20, 1, ReadWrite, "reg_pwm1_clk_en">,
      Field<"I2S1_CLK_EN", 21, 1, ReadWrite, "reg_i2s1_clk_en">,
      Field<"SPI2_DMA_CLK_EN", 22, 1, ReadWrite, "reg_spi2_dma_clk_en">,
      Field<"USB_DEVICE_CLK_EN", 23, 1, ReadWrite, "reg_usb_device_clk_en">,
      Field<"UART_MEM_CLK_EN", 24, 1, ReadWrite, "reg_uart_mem_clk_en">,
      Field<"PWM2_CLK_EN", 25, 1, ReadWrite, "reg_pwm2_clk_en">,
      Field<"PWM3_CLK_EN", 26, 1, ReadWrite, "reg_pwm3_clk_en">,
      Field<"SPI3_DMA_CLK_EN", 27, 1, ReadWrite, "reg_spi3_dma_clk_en">,
      Field<"APB_SARADC_CLK_EN", 28, 1, ReadWrite, "reg_apb_saradc_clk_en">,
      Field<"SYSTIMER_CLK_EN", 29, 1, ReadWrite, "reg_systimer_clk_en">,
      Field<"ADC2_ARB_CLK_EN", 30, 1, ReadWrite, "reg_adc2_arb_clk_en">,
      Field<"SPI4_CLK_EN", 31, 1, ReadWrite, "reg_spi4_clk_en">,
    ], "peripheral clock gating register">,
    Register<"PERIP_CLK_EN1", 0x14, 32, [
      Field<"CRYPTO_AES_CLK_EN", 1, 1, ReadWrite, "reg_crypto_aes_clk_en">,
      Field<"CRYPTO_SHA_CLK_EN", 2, 1, ReadWrite, "reg_crypto_sha_clk_en">,
      Field<"CRYPTO_RSA_CLK_EN", 3, 1, ReadWrite, "reg_crypto_rsa_clk_en">,
      Field<"CRYPTO_DS_CLK_EN", 4, 1, ReadWrite, "reg_crypto_ds_clk_en">,
      Field<"CRYPTO_HMAC_CLK_EN", 5, 1, ReadWrite, "reg_crypto_hmac_clk_en">,
      Field<"DMA_CLK_EN", 6, 1, ReadWrite, "reg_dma_clk_en">,
      Field<"SDIO_HOST_CLK_EN", 7, 1, ReadWrite, "reg_sdio_host_clk_en">,
      Field<"LCD_CAM_CLK_EN", 8, 1, ReadWrite, "reg_lcd_cam_clk_en">,
      Field<"UART2_CLK_EN", 9, 1, ReadWrite, "reg_uart2_clk_en">,
      Field<"TSENS_CLK_EN", 10, 1, ReadWrite, "reg_tsens_clk_en">,
    ], "peripheral clock gating register">,
    Register<"PERIP_RST_EN0", 0x18, 32, [
      Field<"TIMERS_RST", 0, 1, ReadWrite, "reg_timers_rst">,
      Field<"SPI01_RST", 1, 1, ReadWrite, "reg_spi01_rst">,
      Field<"UART_RST", 2, 1, ReadWrite, "reg_uart_rst">,
      Field<"WDG_RST", 3, 1, ReadWrite, "reg_wdg_rst">,
      Field<"I2S0_RST", 4, 1, ReadWrite, "reg_i2s0_rst">,
      Field<"UART1_RST", 5, 1, ReadWrite, "reg_uart1_rst">,
      Field<"SPI2_RST", 6, 1, ReadWrite, "reg_spi2_rst">,
      Field<"I2C_EXT0_RST", 7, 1, ReadWrite, "reg_ext0_rst">,
      Field<"UHCI0_RST", 8, 1, ReadWrite, "reg_uhci0_rst">,
      Field<"RMT_RST", 9, 1, ReadWrite, "reg_rmt_rst">,
      Field<"PCNT_RST", 10, 1, ReadWrite, "reg_pcnt_rst">,
      Field<"LEDC_RST", 11, 1, ReadWrite, "reg_ledc_rst">,
      Field<"UHCI1_RST", 12, 1, ReadWrite, "reg_uhci1_rst">,
      Field<"TIMERGROUP_RST", 13, 1, ReadWrite, "reg_timergroup_rst">,
      Field<"EFUSE_RST", 14, 1, ReadWrite, "reg_efuse_rst">,
      Field<"TIMERGROUP1_RST", 15, 1, ReadWrite, "reg_timergroup1_rst">,
      Field<"SPI3_RST", 16, 1, ReadWrite, "reg_spi3_rst">,
      Field<"PWM0_RST", 17, 1, ReadWrite, "reg_pwm0_rst">,
      Field<"EXT1_RST", 18, 1, ReadWrite, "reg_ext1_rst">,
      Field<"TWAI_RST", 19, 1, ReadWrite, "reg_can_rst">,
      Field<"PWM1_RST", 20, 1, ReadWrite, "reg_pwm1_rst">,
      Field<"I2S1_RST", 21, 1, ReadWrite, "reg_i2s1_rst">,
      Field<"SPI2_DMA_RST", 22, 1, ReadWrite, "reg_spi2_dma_rst">,
      Field<"USB_DEVICE_RST", 23, 1, ReadWrite, "reg_usb_device_rst">,
      Field<"UART_MEM_RST", 24, 1, ReadWrite, "reg_uart_mem_rst">,
      Field<"PWM2_RST", 25, 1, ReadWrite, "reg_pwm2_rst">,
      Field<"PWM3_RST", 26, 1, ReadWrite, "reg_pwm3_rst">,
      Field<"SPI3_DMA_RST", 27, 1, ReadWrite, "reg_spi3_dma_rst">,
      Field<"APB_SARADC_RST", 28, 1, ReadWrite, "reg_apb_saradc_rst">,
      Field<"SYSTIMER_RST", 29, 1, ReadWrite, "reg_systimer_rst">,
      Field<"ADC2_ARB_RST", 30, 1, ReadWrite, "reg_adc2_arb_rst">,
      Field<"SPI4_RST", 31, 1, ReadWrite, "reg_spi4_rst">,
    ], "reserved">,
    Register<"PERIP_RST_EN1", 0x1c, 32, [
      Field<"CRYPTO_AES_RST", 1, 1, ReadWrite, "reg_crypto_aes_rst">,
      Field<"CRYPTO_SHA_RST", 2, 1, ReadWrite, "reg_crypto_sha_rst">,
      Field<"CRYPTO_RSA_RST", 3, 1, ReadWrite, "reg_crypto_rsa_rst">,
      Field<"CRYPTO_DS_RST", 4, 1, ReadWrite, "reg_crypto_ds_rst">,
      Field<"CRYPTO_HMAC_RST", 5, 1, ReadWrite, "reg_crypto_hmac_rst">,
      Field<"DMA_RST", 6, 1, ReadWrite, "reg_dma_rst">,
      Field<"SDIO_HOST_RST", 7, 1, ReadWrite, "reg_sdio_host_rst">,
      Field<"LCD_CAM_RST", 8, 1, ReadWrite, "reg_lcd_cam_rst">,
      Field<"UART2_RST", 9, 1, ReadWrite, "reg_uart2_rst">,
      Field<"TSENS_RST", 10, 1, ReadWrite, "reg_tsens_rst">,
    ], "peripheral reset register">,
    Register<"BT_LPCK_DIV_INT", 0x20, 32, [
      Field<"BT_LPCK_DIV_NUM", 0, 12, ReadWrite, "reg_bt_lpck_div_num">,
    ], "clock config register">,
    Register<"BT_LPCK_DIV_FRAC", 0x24, 32, [
      Field<"BT_LPCK_DIV_B", 0, 12, ReadWrite, "reg_bt_lpck_div_b">,
      Field<"BT_LPCK_DIV_A", 12, 12, ReadWrite, "reg_bt_lpck_div_a">,
      Field<"LPCLK_SEL_RTC_SLOW", 24, 1, ReadWrite, "reg_lpclk_sel_rtc_slow">,
      Field<"LPCLK_SEL_8M", 25, 1, ReadWrite, "reg_lpclk_sel_8m">,
      Field<"LPCLK_SEL_XTAL", 26, 1, ReadWrite, "reg_lpclk_sel_xtal">,
      Field<"LPCLK_SEL_XTAL32K", 27, 1, ReadWrite, "reg_lpclk_sel_xtal32k">,
      Field<"LPCLK_RTC_EN", 28, 1, ReadWrite, "reg_lpclk_rtc_en">,
    ], "clock config register">,
    Register<"CPU_INTR_FROM_CPU_0", 0x28, 32, [
      Field<"CPU_INTR_FROM_CPU_0", 0, 1, ReadWrite, "reg_cpu_intr_from_cpu_0">,
    ], "interrupt generate register">,
    Register<"CPU_INTR_FROM_CPU_1", 0x2c, 32, [
      Field<"CPU_INTR_FROM_CPU_1", 0, 1, ReadWrite, "reg_cpu_intr_from_cpu_1">,
    ], "interrupt generate register">,
    Register<"CPU_INTR_FROM_CPU_2", 0x30, 32, [
      Field<"CPU_INTR_FROM_CPU_2", 0, 1, ReadWrite, "reg_cpu_intr_from_cpu_2">,
    ], "interrupt generate register">,
    Register<"CPU_INTR_FROM_CPU_3", 0x34, 32, [
      Field<"CPU_INTR_FROM_CPU_3", 0, 1, ReadWrite, "reg_cpu_intr_from_cpu_3">,
    ], "interrupt generate register">,
    Register<"RSA_PD_CTRL", 0x38, 32, [
      Field<"RSA_MEM_PD", 0, 1, ReadWrite, "reg_rsa_mem_pd">,
      Field<"RSA_MEM_FORCE_PU", 1, 1, ReadWrite, "reg_rsa_mem_force_pu">,
      Field<"RSA_MEM_FORCE_PD", 2, 1, ReadWrite, "reg_rsa_mem_force_pd">,
    ], "rsa memory power control register">,
    Register<"EDMA_CTRL", 0x3c, 32, [
      Field<"EDMA_CLK_ON", 0, 1, ReadWrite, "reg_edma_clk_on">,
      Field<"EDMA_RESET", 1, 1, ReadWrite, "reg_edma_reset">,
    ], "EDMA clock and reset register">,
    Register<"CACHE_CONTROL", 0x40, 32, [
      Field<"ICACHE_CLK_ON", 0, 1, ReadWrite, "reg_icache_clk_on">,
      Field<"ICACHE_RESET", 1, 1, ReadWrite, "reg_icache_reset">,
      Field<"DCACHE_CLK_ON", 2, 1, ReadWrite, "reg_dcache_clk_on">,
      Field<"DCACHE_RESET", 3, 1, ReadWrite, "reg_dcache_reset">,
    ], "cache control register">,
    Register<"EXTERNAL_DEVICE_ENCRYPT_DECRYPT_CONTROL", 0x44, 32, [
      Field<"ENABLE_SPI_MANUAL_ENCRYPT", 0, 1, ReadWrite, "reg_enable_spi_manual_encrypt">,
      Field<"ENABLE_DOWNLOAD_DB_ENCRYPT", 1, 1, ReadWrite, "reg_enable_download_db_encrypt">,
      Field<"ENABLE_DOWNLOAD_G0CB_DECRYPT", 2, 1, ReadWrite, "reg_enable_download_g0cb_decrypt">,
      Field<"ENABLE_DOWNLOAD_MANUAL_ENCRYPT", 3, 1, ReadWrite, "reg_enable_download_manual_encrypt">,
    ], "SYSTEM_EXTERNAL_DEVICE_ENCRYPT_DECRYPT_CONTROL_REG">,
    Register<"RTC_FASTMEM_CONFIG", 0x48, 32, [
      Field<"RTC_MEM_CRC_START", 8, 1, ReadWrite, "reg_rtc_mem_crc_start">,
      Field<"RTC_MEM_CRC_ADDR", 9, 11, ReadWrite, "reg_rtc_mem_crc_addr">,
      Field<"RTC_MEM_CRC_LEN", 20, 11, ReadWrite, "reg_rtc_mem_crc_len">,
      Field<"RTC_MEM_CRC_FINISH", 31, 1, Read, "reg_rtc_mem_crc_finish">,
    ], "fast memory config register">,
    Register<"RTC_FASTMEM_CRC", 0x4c, 32, [
      Field<"RTC_MEM_CRC_RES", 0, 32, Read, "reg_rtc_mem_crc_res">,
    ], "reserved">,
    Register<"REDUNDANT_ECO_CTRL", 0x50, 32, [
      Field<"REDUNDANT_ECO_DRIVE", 0, 1, ReadWrite, "reg_redundant_eco_drive">,
      Field<"REDUNDANT_ECO_RESULT", 1, 1, Read, "reg_redundant_eco_result">,
    ], "eco register">,
    Register<"CLOCK_GATE", 0x54, 32, [
      Field<"CLK_EN", 0, 1, ReadWrite, "reg_clk_en">,
    ], "clock gating register">,
    Register<"SYSCLK_CONF", 0x58, 32, [
      Field<"PRE_DIV_CNT", 0, 10, ReadWrite, "reg_pre_div_cnt">,
      Field<"SOC_CLK_SEL", 10, 2, ReadWrite, "reg_soc_clk_sel">,
      Field<"CLK_XTAL_FREQ", 12, 7, Read, "reg_clk_xtal_freq">,
      Field<"CLK_DIV_EN", 19, 1, Read, "reg_clk_div_en">,
    ], "system clock config register">,
    Register<"MEM_PVT", 0x5c, 32, [
      Field<"MEM_PATH_LEN", 0, 4, ReadWrite, "reg_mem_path_len">,
      Field<"MEM_ERR_CNT_CLR", 4, 1, Write, "reg_mem_err_cnt_clr">,
      Field<"MONITOR_EN", 5, 1, ReadWrite, "reg_mem_pvt_monitor_en">,
      Field<"MEM_TIMING_ERR_CNT", 6, 16, Read, "reg_mem_timing_err_cnt">,
      Field<"MEM_VT_SEL", 22, 2, ReadWrite, "reg_mem_vt_sel">,
    ], "mem pvt register">,
    Register<"COMB_PVT_LVT_CONF", 0x60, 32, [
      Field<"COMB_PATH_LEN_LVT", 0, 5, ReadWrite, "reg_comb_path_len_lvt">,
      Field<"COMB_ERR_CNT_CLR_LVT", 5, 1, Write, "reg_comb_err_cnt_clr_lvt">,
      Field<"COMB_PVT_MONITOR_EN_LVT", 6, 1, ReadWrite, "reg_comb_pvt_monitor_en_lvt">,
    ], "mem pvt register">,
    Register<"COMB_PVT_NVT_CONF", 0x64, 32, [
      Field<"COMB_PATH_LEN_NVT", 0, 5, ReadWrite, "reg_comb_path_len_nvt">,
      Field<"COMB_ERR_CNT_CLR_NVT", 5, 1, Write, "reg_comb_err_cnt_clr_nvt">,
      Field<"COMB_PVT_MONITOR_EN_NVT", 6, 1, ReadWrite, "reg_comb_pvt_monitor_en_nvt">,
    ], "mem pvt register">,
    Register<"COMB_PVT_HVT_CONF", 0x68, 32, [
      Field<"COMB_PATH_LEN_HVT", 0, 5, ReadWrite, "reg_comb_path_len_hvt">,
      Field<"COMB_ERR_CNT_CLR_HVT", 5, 1, Write, "reg_comb_err_cnt_clr_hvt">,
      Field<"COMB_PVT_MONITOR_EN_HVT", 6, 1, ReadWrite, "reg_comb_pvt_monitor_en_hvt">,
    ], "mem pvt register">,
    Register<"COMB_PVT_ERR_LVT_SITE0", 0x6c, 32, [
      Field<"COMB_TIMING_ERR_CNT_LVT_SITE0", 0, 16, Read, "reg_comb_timing_err_cnt_lvt_site0">,
    ], "mem pvt register">,
    Register<"COMB_PVT_ERR_NVT_SITE0", 0x70, 32, [
      Field<"COMB_TIMING_ERR_CNT_NVT_SITE0", 0, 16, Read, "reg_comb_timing_err_cnt_nvt_site0">,
    ], "mem pvt register">,
    Register<"COMB_PVT_ERR_HVT_SITE0", 0x74, 32, [
      Field<"COMB_TIMING_ERR_CNT_HVT_SITE0", 0, 16, Read, "reg_comb_timing_err_cnt_hvt_site0">,
    ], "mem pvt register">,
    Register<"COMB_PVT_ERR_LVT_SITE1", 0x78, 32, [
      Field<"COMB_TIMING_ERR_CNT_LVT_SITE1", 0, 16, Read, "reg_comb_timing_err_cnt_lvt_site1">,
    ], "mem pvt register">,
    Register<"COMB_PVT_ERR_NVT_SITE1", 0x7c, 32, [
      Field<"COMB_TIMING_ERR_CNT_NVT_SITE1", 0, 16, Read, "reg_comb_timing_err_cnt_nvt_site1">,
    ], "mem pvt register">,
    Register<"COMB_PVT_ERR_HVT_SITE1", 0x80, 32, [
      Field<"COMB_TIMING_ERR_CNT_HVT_SITE1", 0, 16, Read, "reg_comb_timing_err_cnt_hvt_site1">,
    ], "mem pvt register">,
    Register<"COMB_PVT_ERR_LVT_SITE2", 0x84, 32, [
      Field<"COMB_TIMING_ERR_CNT_LVT_SITE2", 0, 16, Read, "reg_comb_timing_err_cnt_lvt_site2">,
    ], "mem pvt register">,
    Register<"COMB_PVT_ERR_NVT_SITE2", 0x88, 32, [
      Field<"COMB_TIMING_ERR_CNT_NVT_SITE2", 0, 16, Read, "reg_comb_timing_err_cnt_nvt_site2">,
    ], "mem pvt register">,
    Register<"COMB_PVT_ERR_HVT_SITE2", 0x8c, 32, [
      Field<"COMB_TIMING_ERR_CNT_HVT_SITE2", 0, 16, Read, "reg_comb_timing_err_cnt_hvt_site2">,
    ], "mem pvt register">,
    Register<"COMB_PVT_ERR_LVT_SITE3", 0x90, 32, [
      Field<"COMB_TIMING_ERR_CNT_LVT_SITE3", 0, 16, Read, "reg_comb_timing_err_cnt_lvt_site3">,
    ], "mem pvt register">,
    Register<"COMB_PVT_ERR_NVT_SITE3", 0x94, 32, [
      Field<"COMB_TIMING_ERR_CNT_NVT_SITE3", 0, 16, Read, "reg_comb_timing_err_cnt_nvt_site3">,
    ], "mem pvt register">,
    Register<"COMB_PVT_ERR_HVT_SITE3", 0x98, 32, [
      Field<"COMB_TIMING_ERR_CNT_HVT_SITE3", 0, 16, Read, "reg_comb_timing_err_cnt_hvt_site3">,
    ], "mem pvt register">,
    Register<"SYSTEM_REG_DATE", 0xffc, 32, [
      Field<"SYSTEM_REG_DATE", 0, 28, ReadWrite, "reg_system_reg_date">,
    ], "Version register">,
  ];
}

class SYSTEMInstance<string Name, int Base> : PeripheralInstance<Name, Base, SYSTEMPeripheral>;
def SYSTEM : SYSTEMInstance<"SYSTEM", 0x600c0000>;

#endif // _PERIPHERALS_SYSTEM_TD
