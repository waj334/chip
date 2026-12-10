#ifndef _PERIPHERALS_INTERRUPT_CORE0_TD
#define _PERIPHERALS_INTERRUPT_CORE0_TD

include "base.td"

def INTERRUPT_CORE0Peripheral : PeripheralType<"INTERRUPT_CORE0", "Interrupt Controller (Core 0)"> {
  let accessWidth = 32;
  let registers = [
    Register<"PRO_MAC_INTR_MAP", 0x0, 32, [
      Field<"MAC_INTR_MAP", 0, 5, ReadWrite, "this register used to map mac interrupt to one of core0's external interrupt">,
    ], "mac interrupt configuration register">,
    Register<"MAC_NMI_MAP", 0x4, 32, [
      Field<"MAC_NMI_MAP", 0, 5, ReadWrite, "this register used to map_nmi interrupt to one of core0's external interrupt">,
    ], "mac_nmi interrupt configuration register">,
    Register<"PWR_INTR_MAP", 0x8, 32, [
      Field<"PWR_INTR_MAP", 0, 5, ReadWrite, "this register used to map pwr interrupt to one of core0's external interrupt">,
    ], "pwr interrupt configuration register">,
    Register<"BB_INT_MAP", 0xc, 32, [
      Field<"BB_INT_MAP", 0, 5, ReadWrite, "this register used to map bb interrupt to one of core0's external interrupt">,
    ], "bb interrupt configuration register">,
    Register<"BT_MAC_INT_MAP", 0x10, 32, [
      Field<"BT_MAC_INT_MAP", 0, 5, ReadWrite, "this register used to map bb_mac interrupt to one of core0's external interrupt">,
    ], "bb_mac interrupt configuration register">,
    Register<"BT_BB_INT_MAP", 0x14, 32, [
      Field<"BT_BB_INT_MAP", 0, 5, ReadWrite, "this register used to map bt_bb interrupt to one of core0's external interrupt">,
    ], "bt_bb interrupt configuration register">,
    Register<"BT_BB_NMI_MAP", 0x18, 32, [
      Field<"BT_BB_NMI_MAP", 0, 5, ReadWrite, "this register used to map bb_bt_nmi interrupt to one of core0's external interrupt">,
    ], "bt_bb_nmi interrupt configuration register">,
    Register<"RWBT_IRQ_MAP", 0x1c, 32, [
      Field<"RWBT_IRQ_MAP", 0, 5, ReadWrite, "this register used to map rwbt_irq interrupt to one of core0's external interrupt">,
    ], "rwbt_irq interrupt configuration register">,
    Register<"RWBLE_IRQ_MAP", 0x20, 32, [
      Field<"RWBLE_IRQ_MAP", 0, 5, ReadWrite, "this register used to map rwble_irq interrupt to one of core0's external interrupt">,
    ], "rwble_irq interrupt configuration register">,
    Register<"RWBT_NMI_MAP", 0x24, 32, [
      Field<"RWBT_NMI_MAP", 0, 5, ReadWrite, "this register used to map mac rwbt_nmi to one of core0's external interrupt">,
    ], "rwbt_nmi interrupt configuration register">,
    Register<"RWBLE_NMI_MAP", 0x28, 32, [
      Field<"RWBLE_NMI_MAP", 0, 5, ReadWrite, "this register used to map rwble_nmi interrupt to one of core0's external interrupt">,
    ], "rwble_nmi interrupt configuration register">,
    Register<"I2C_MST_INT_MAP", 0x2c, 32, [
      Field<"I2C_MST_INT_MAP", 0, 5, ReadWrite, "this register used to map i2c_mst interrupt to one of core0's external interrupt">,
    ], "i2c_mst interrupt configuration register">,
    Register<"SLC0_INTR_MAP", 0x30, 32, [
      Field<"SLC0_INTR_MAP", 0, 5, ReadWrite, "this register used to map slc0 interrupt to one of core0's external interrupt">,
    ], "slc0 interrupt configuration register">,
    Register<"SLC1_INTR_MAP", 0x34, 32, [
      Field<"SLC1_INTR_MAP", 0, 5, ReadWrite, "this register used to map slc1 interrupt to one of core0's external interrupt">,
    ], "slc1 interrupt configuration register">,
    Register<"UHCI0_INTR_MAP", 0x38, 32, [
      Field<"UHCI0_INTR_MAP", 0, 5, ReadWrite, "this register used to map uhci0 interrupt to one of core0's external interrupt">,
    ], "uhci0 interrupt configuration register">,
    Register<"UHCI1_INTR_MAP", 0x3c, 32, [
      Field<"UHCI1_INTR_MAP", 0, 5, ReadWrite, "this register used to map uhci1 interrupt to one of core0's external interrupt">,
    ], "uhci1 interrupt configuration register">,
    Register<"GPIO_INTERRUPT_PRO_MAP", 0x40, 32, [
      Field<"GPIO_INTERRUPT_PRO_MAP", 0, 5, ReadWrite, "this register used to map gpio_interrupt_pro interrupt to one of core0's external interrupt">,
    ], "gpio_interrupt_pro interrupt configuration register">,
    Register<"GPIO_INTERRUPT_PRO_NMI_MAP", 0x44, 32, [
      Field<"GPIO_INTERRUPT_PRO_NMI_MAP", 0, 5, ReadWrite, "this register used to map gpio_interrupt_pro_nmi interrupt to one of core0's external interrupt">,
    ], "gpio_interrupt_pro_nmi interrupt configuration register">,
    Register<"GPIO_INTERRUPT_APP_MAP", 0x48, 32, [
      Field<"GPIO_INTERRUPT_APP_MAP", 0, 5, ReadWrite, "this register used to map gpio_interrupt_app interrupt to one of core0's external interrupt">,
    ], "gpio_interrupt_app interrupt configuration register">,
    Register<"GPIO_INTERRUPT_APP_NMI_MAP", 0x4c, 32, [
      Field<"GPIO_INTERRUPT_APP_NMI_MAP", 0, 5, ReadWrite, "this register used to map gpio_interrupt_app_nmi interrupt to one of core0's external interrupt">,
    ], "gpio_interrupt_app_nmi interrupt configuration register">,
    Register<"SPI_INTR_1_MAP", 0x50, 32, [
      Field<"SPI_INTR_1_MAP", 0, 5, ReadWrite, "this register used to map spi_intr_1 interrupt to one of core0's external interrupt">,
    ], "spi_intr_1 interrupt configuration register">,
    Register<"SPI_INTR_2_MAP", 0x54, 32, [
      Field<"SPI_INTR_2_MAP", 0, 5, ReadWrite, "this register used to map spi_intr_2 interrupt to one of core0's external interrupt">,
    ], "spi_intr_2 interrupt configuration register">,
    Register<"SPI_INTR_3_MAP", 0x58, 32, [
      Field<"SPI_INTR_3_MAP", 0, 5, ReadWrite, "this register used to map spi_intr_3 interrupt to one of core0's external interrupt">,
    ], "spi_intr_3 interrupt configuration register">,
    Register<"SPI_INTR_4_MAP", 0x5c, 32, [
      Field<"SPI_INTR_4_MAP", 0, 5, ReadWrite, "this register used to map spi_intr_4 interrupt to one of core0's external interrupt">,
    ], "spi_intr_4 interrupt configuration register">,
    Register<"LCD_CAM_INT_MAP", 0x60, 32, [
      Field<"LCD_CAM_INT_MAP", 0, 5, ReadWrite, "this register used to map lcd_cam interrupt to one of core0's external interrupt">,
    ], "lcd_cam interrupt configuration register">,
    Register<"I2S0_INT_MAP", 0x64, 32, [
      Field<"I2S0_INT_MAP", 0, 5, ReadWrite, "this register used to map i2s0 interrupt to one of core0's external interrupt">,
    ], "i2s0 interrupt configuration register">,
    Register<"I2S1_INT_MAP", 0x68, 32, [
      Field<"I2S1_INT_MAP", 0, 5, ReadWrite, "this register used to map i2s1 interrupt to one of core0's external interrupt">,
    ], "i2s1 interrupt configuration register">,
    Register<"UART_INTR_MAP", 0x6c, 32, [
      Field<"UART_INTR_MAP", 0, 5, ReadWrite, "this register used to map uart interrupt to one of core0's external interrupt">,
    ], "uart interrupt configuration register">,
    Register<"UART1_INTR_MAP", 0x70, 32, [
      Field<"UART1_INTR_MAP", 0, 5, ReadWrite, "this register used to map uart1 interrupt to one of core0's external interrupt">,
    ], "uart1 interrupt configuration register">,
    Register<"UART2_INTR_MAP", 0x74, 32, [
      Field<"UART2_INTR_MAP", 0, 5, ReadWrite, "this register used to map uart2 interrupt to one of core0's external interrupt">,
    ], "uart2 interrupt configuration register">,
    Register<"SDIO_HOST_INTERRUPT_MAP", 0x78, 32, [
      Field<"SDIO_HOST_INTERRUPT_MAP", 0, 5, ReadWrite, "this register used to map sdio_host interrupt to one of core0's external interrupt">,
    ], "sdio_host interrupt configuration register">,
    Register<"PWM0_INTR_MAP", 0x7c, 32, [
      Field<"PWM0_INTR_MAP", 0, 5, ReadWrite, "this register used to map pwm0 interrupt to one of core0's external interrupt">,
    ], "pwm0 interrupt configuration register">,
    Register<"PWM1_INTR_MAP", 0x80, 32, [
      Field<"PWM1_INTR_MAP", 0, 5, ReadWrite, "this register used to map pwm1 interrupt to one of core0's external interrupt">,
    ], "pwm1 interrupt configuration register">,
    Register<"PWM2_INTR_MAP", 0x84, 32, [
      Field<"PWM2_INTR_MAP", 0, 5, ReadWrite, "this register used to map pwm2 interrupt to one of core0's external interrupt">,
    ], "pwm2 interrupt configuration register">,
    Register<"PWM3_INTR_MAP", 0x88, 32, [
      Field<"PWM3_INTR_MAP", 0, 5, ReadWrite, "this register used to map pwm3 interrupt to one of core0's external interrupt">,
    ], "pwm3 interrupt configuration register">,
    Register<"LEDC_INT_MAP", 0x8c, 32, [
      Field<"LEDC_INT_MAP", 0, 5, ReadWrite, "this register used to map ledc interrupt to one of core0's external interrupt">,
    ], "ledc interrupt configuration register">,
    Register<"EFUSE_INT_MAP", 0x90, 32, [
      Field<"EFUSE_INT_MAP", 0, 5, ReadWrite, "this register used to map efuse interrupt to one of core0's external interrupt">,
    ], "efuse interrupt configuration register">,
    Register<"CAN_INT_MAP", 0x94, 32, [
      Field<"CAN_INT_MAP", 0, 5, ReadWrite, "this register used to map can interrupt to one of core0's external interrupt">,
    ], "can interrupt configuration register">,
    Register<"USB_INTR_MAP", 0x98, 32, [
      Field<"USB_INTR_MAP", 0, 5, ReadWrite, "this register used to map usb interrupt to one of core0's external interrupt">,
    ], "usb interrupt configuration register">,
    Register<"RTC_CORE_INTR_MAP", 0x9c, 32, [
      Field<"RTC_CORE_INTR_MAP", 0, 5, ReadWrite, "this register used to map rtc_core interrupt to one of core0's external interrupt">,
    ], "rtc_core interrupt configuration register">,
    Register<"RMT_INTR_MAP", 0xa0, 32, [
      Field<"RMT_INTR_MAP", 0, 5, ReadWrite, "this register used to map rmt interrupt to one of core0's external interrupt">,
    ], "rmt interrupt configuration register">,
    Register<"PCNT_INTR_MAP", 0xa4, 32, [
      Field<"PCNT_INTR_MAP", 0, 5, ReadWrite, "this register used to map pcnt interrupt to one of core0's external interrupt">,
    ], "pcnt interrupt configuration register">,
    Register<"I2C_EXT0_INTR_MAP", 0xa8, 32, [
      Field<"I2C_EXT0_INTR_MAP", 0, 5, ReadWrite, "this register used to map i2c_ext0 interrupt to one of core0's external interrupt">,
    ], "i2c_ext0 interrupt configuration register">,
    Register<"I2C_EXT1_INTR_MAP", 0xac, 32, [
      Field<"I2C_EXT1_INTR_MAP", 0, 5, ReadWrite, "this register used to map i2c_ext1 interrupt to one of core0's external interrupt">,
    ], "i2c_ext1 interrupt configuration register">,
    Register<"SPI2_DMA_INT_MAP", 0xb0, 32, [
      Field<"SPI2_DMA_INT_MAP", 0, 5, ReadWrite, "this register used to map spi2_dma interrupt to one of core0's external interrupt">,
    ], "spi2_dma interrupt configuration register">,
    Register<"SPI3_DMA_INT_MAP", 0xb4, 32, [
      Field<"SPI3_DMA_INT_MAP", 0, 5, ReadWrite, "this register used to map spi3_dma interrupt to one of core0's external interrupt">,
    ], "spi3_dma interrupt configuration register">,
    Register<"SPI4_DMA_INT_MAP", 0xb8, 32, [
      Field<"SPI4_DMA_INT_MAP", 0, 5, ReadWrite, "this register used to map spi4_dma interrupt to one of core0's external interrupt">,
    ], "spi4_dma interrupt configuration register">,
    Register<"WDG_INT_MAP", 0xbc, 32, [
      Field<"WDG_INT_MAP", 0, 5, ReadWrite, "this register used to map wdg interrupt to one of core0's external interrupt">,
    ], "wdg interrupt configuration register">,
    Register<"TIMER_INT1_MAP", 0xc0, 32, [
      Field<"TIMER_INT1_MAP", 0, 5, ReadWrite, "this register used to map timer_int1 interrupt to one of core0's external interrupt">,
    ], "timer_int1 interrupt configuration register">,
    Register<"TIMER_INT2_MAP", 0xc4, 32, [
      Field<"TIMER_INT2_MAP", 0, 5, ReadWrite, "this register used to map timer_int2 interrupt to one of core0's external interrupt">,
    ], "timer_int2 interrupt configuration register">,
    Register<"TG_T0_INT_MAP", 0xc8, 32, [
      Field<"TG_T0_INT_MAP", 0, 5, ReadWrite, "this register used to map tg_t0 interrupt to one of core0's external interrupt">,
    ], "tg_t0 interrupt configuration register">,
    Register<"TG_T1_INT_MAP", 0xcc, 32, [
      Field<"TG_T1_INT_MAP", 0, 5, ReadWrite, "this register used to map tg_t1 interrupt to one of core0's external interrupt">,
    ], "tg_t1 interrupt configuration register">,
    Register<"TG_WDT_INT_MAP", 0xd0, 32, [
      Field<"TG_WDT_INT_MAP", 0, 5, ReadWrite, "this register used to map rg_wdt interrupt to one of core0's external interrupt">,
    ], "tg_wdt interrupt configuration register">,
    Register<"TG1_T0_INT_MAP", 0xd4, 32, [
      Field<"TG1_T0_INT_MAP", 0, 5, ReadWrite, "this register used to map tg1_t0 interrupt to one of core0's external interrupt">,
    ], "tg1_t0 interrupt configuration register">,
    Register<"TG1_T1_INT_MAP", 0xd8, 32, [
      Field<"TG1_T1_INT_MAP", 0, 5, ReadWrite, "this register used to map tg1_t1 interrupt to one of core0's external interrupt">,
    ], "tg1_t1 interrupt configuration register">,
    Register<"TG1_WDT_INT_MAP", 0xdc, 32, [
      Field<"TG1_WDT_INT_MAP", 0, 5, ReadWrite, "this register used to map tg1_wdt interrupt to one of core0's external interrupt">,
    ], "tg1_wdt interrupt configuration register">,
    Register<"CACHE_IA_INT_MAP", 0xe0, 32, [
      Field<"CACHE_IA_INT_MAP", 0, 5, ReadWrite, "this register used to map cache_ia interrupt to one of core0's external interrupt">,
    ], "cache_ia interrupt configuration register">,
    Register<"SYSTIMER_TARGET0_INT_MAP", 0xe4, 32, [
      Field<"SYSTIMER_TARGET0_INT_MAP", 0, 5, ReadWrite, "this register used to map systimer_target0 interrupt to one of core0's external interrupt">,
    ], "systimer_target0 interrupt configuration register">,
    Register<"SYSTIMER_TARGET1_INT_MAP", 0xe8, 32, [
      Field<"SYSTIMER_TARGET1_INT_MAP", 0, 5, ReadWrite, "this register used to map systimer_target1 interrupt to one of core0's external interrupt">,
    ], "systimer_target1 interrupt configuration register">,
    Register<"SYSTIMER_TARGET2_INT_MAP", 0xec, 32, [
      Field<"SYSTIMER_TARGET2_INT_MAP", 0, 5, ReadWrite, "this register used to map systimer_target2 interrupt to one of core0's external interrupt">,
    ], "systimer_target2 interrupt configuration register">,
    Register<"SPI_MEM_REJECT_INTR_MAP", 0xf0, 32, [
      Field<"SPI_MEM_REJECT_INTR_MAP", 0, 5, ReadWrite, "this register used to map spi_mem_reject interrupt to one of core0's external interrupt">,
    ], "spi_mem_reject interrupt configuration register">,
    Register<"DCACHE_PRELOAD_INT_MAP", 0xf4, 32, [
      Field<"DCACHE_PRELOAD_INT_MAP", 0, 5, ReadWrite, "this register used to map dcache_prelaod interrupt to one of core0's external interrupt">,
    ], "dcache_prelaod interrupt configuration register">,
    Register<"ICACHE_PRELOAD_INT_MAP", 0xf8, 32, [
      Field<"ICACHE_PRELOAD_INT_MAP", 0, 5, ReadWrite, "this register used to map icache_preload interrupt to one of core0's external interrupt">,
    ], "icache_preload interrupt configuration register">,
    Register<"DCACHE_SYNC_INT_MAP", 0xfc, 32, [
      Field<"DCACHE_SYNC_INT_MAP", 0, 5, ReadWrite, "this register used to map dcache_sync interrupt to one of core0's external interrupt">,
    ], "dcache_sync interrupt configuration register">,
    Register<"ICACHE_SYNC_INT_MAP", 0x100, 32, [
      Field<"ICACHE_SYNC_INT_MAP", 0, 5, ReadWrite, "this register used to map icache_sync interrupt to one of core0's external interrupt">,
    ], "icache_sync interrupt configuration register">,
    Register<"APB_ADC_INT_MAP", 0x104, 32, [
      Field<"APB_ADC_INT_MAP", 0, 5, ReadWrite, "this register used to map apb_adc interrupt to one of core0's external interrupt">,
    ], "apb_adc interrupt configuration register">,
    Register<"DMA_IN_CH0_INT_MAP", 0x108, 32, [
      Field<"DMA_IN_CH0_INT_MAP", 0, 5, ReadWrite, "this register used to map dma_in_ch0 interrupt to one of core0's external interrupt">,
    ], "dma_in_ch0 interrupt configuration register">,
    Register<"DMA_IN_CH1_INT_MAP", 0x10c, 32, [
      Field<"DMA_IN_CH1_INT_MAP", 0, 5, ReadWrite, "this register used to map dma_in_ch1 interrupt to one of core0's external interrupt">,
    ], "dma_in_ch1 interrupt configuration register">,
    Register<"DMA_IN_CH2_INT_MAP", 0x110, 32, [
      Field<"DMA_IN_CH2_INT_MAP", 0, 5, ReadWrite, "this register used to map dma_in_ch2 interrupt to one of core0's external interrupt">,
    ], "dma_in_ch2 interrupt configuration register">,
    Register<"DMA_IN_CH3_INT_MAP", 0x114, 32, [
      Field<"DMA_IN_CH3_INT_MAP", 0, 5, ReadWrite, "this register used to map dma_in_ch3 interrupt to one of core0's external interrupt">,
    ], "dma_in_ch3 interrupt configuration register">,
    Register<"DMA_IN_CH4_INT_MAP", 0x118, 32, [
      Field<"DMA_IN_CH4_INT_MAP", 0, 5, ReadWrite, "this register used to map dma_in_ch4 interrupt to one of core0's external interrupt">,
    ], "dma_in_ch4 interrupt configuration register">,
    Register<"DMA_OUT_CH0_INT_MAP", 0x11c, 32, [
      Field<"DMA_OUT_CH0_INT_MAP", 0, 5, ReadWrite, "this register used to map dma_out_ch0 interrupt to one of core0's external interrupt">,
    ], "dma_out_ch0 interrupt configuration register">,
    Register<"DMA_OUT_CH1_INT_MAP", 0x120, 32, [
      Field<"DMA_OUT_CH1_INT_MAP", 0, 5, ReadWrite, "this register used to map dma_out_ch1 interrupt to one of core0's external interrupt">,
    ], "dma_out_ch1 interrupt configuration register">,
    Register<"DMA_OUT_CH2_INT_MAP", 0x124, 32, [
      Field<"DMA_OUT_CH2_INT_MAP", 0, 5, ReadWrite, "this register used to map dma_out_ch2 interrupt to one of core0's external interrupt">,
    ], "dma_out_ch2 interrupt configuration register">,
    Register<"DMA_OUT_CH3_INT_MAP", 0x128, 32, [
      Field<"DMA_OUT_CH3_INT_MAP", 0, 5, ReadWrite, "this register used to map dma_out_ch3 interrupt to one of core0's external interrupt">,
    ], "dma_out_ch3 interrupt configuration register">,
    Register<"DMA_OUT_CH4_INT_MAP", 0x12c, 32, [
      Field<"DMA_OUT_CH4_INT_MAP", 0, 5, ReadWrite, "this register used to map dma_out_ch4 interrupt to one of core0's external interrupt">,
    ], "dma_out_ch4 interrupt configuration register">,
    Register<"RSA_INT_MAP", 0x130, 32, [
      Field<"RSA_INT_MAP", 0, 5, ReadWrite, "this register used to map rsa interrupt to one of core0's external interrupt">,
    ], "rsa interrupt configuration register">,
    Register<"AES_INT_MAP", 0x134, 32, [
      Field<"AES_INT_MAP", 0, 5, ReadWrite, "this register used to map aes interrupt to one of core0's external interrupt">,
    ], "aes interrupt configuration register">,
    Register<"SHA_INT_MAP", 0x138, 32, [
      Field<"SHA_INT_MAP", 0, 5, ReadWrite, "this register used to map sha interrupt to one of core0's external interrupt">,
    ], "sha interrupt configuration register">,
    Register<"CPU_INTR_FROM_CPU_0_MAP", 0x13c, 32, [
      Field<"CPU_INTR_FROM_CPU_0_MAP", 0, 5, ReadWrite, "this register used to map cpu_intr_from_cpu_0 interrupt to one of core0's external interrupt">,
    ], "cpu_intr_from_cpu_0 interrupt configuration register">,
    Register<"CPU_INTR_FROM_CPU_1_MAP", 0x140, 32, [
      Field<"CPU_INTR_FROM_CPU_1_MAP", 0, 5, ReadWrite, "this register used to map cpu_intr_from_cpu_1 interrupt to one of core0's external interrupt">,
    ], "cpu_intr_from_cpu_1 interrupt configuration register">,
    Register<"CPU_INTR_FROM_CPU_2_MAP", 0x144, 32, [
      Field<"CPU_INTR_FROM_CPU_2_MAP", 0, 5, ReadWrite, "this register used to map cpu_intr_from_cpu_2 interrupt to one of core0's external interrupt">,
    ], "cpu_intr_from_cpu_2 interrupt configuration register">,
    Register<"CPU_INTR_FROM_CPU_3_MAP", 0x148, 32, [
      Field<"CPU_INTR_FROM_CPU_3_MAP", 0, 5, ReadWrite, "this register used to map cpu_intr_from_cpu_3 interrupt to one of core0's external interrupt">,
    ], "cpu_intr_from_cpu_3 interrupt configuration register">,
    Register<"ASSIST_DEBUG_INTR_MAP", 0x14c, 32, [
      Field<"ASSIST_DEBUG_INTR_MAP", 0, 5, ReadWrite, "this register used to map assist_debug interrupt to one of core0's external interrupt">,
    ], "assist_debug interrupt configuration register">,
    Register<"DMA_APBPERI_PMS_MONITOR_VIOLATE_INTR_MAP", 0x150, 32, [
      Field<"DMA_APBPERI_PMS_MONITOR_VIOLATE_INTR_MAP", 0, 5, ReadWrite, "this register used to map dma_pms_monitor_violatile interrupt to one of core0's external interrupt">,
    ], "dma_pms_monitor_violatile interrupt configuration register">,
    Register<"CORE_0_IRAM0_PMS_MONITOR_VIOLATE_INTR_MAP", 0x154, 32, [
      Field<"CORE_0_IRAM0_PMS_MONITOR_VIOLATE_INTR_MAP", 0, 5, ReadWrite, "this register used to map core0_IRam0_pms_monitor_violatile interrupt to one of core0's external interrupt">,
    ], "core0_IRam0_pms_monitor_violatile interrupt configuration register">,
    Register<"CORE_0_DRAM0_PMS_MONITOR_VIOLATE_INTR_MAP", 0x158, 32, [
      Field<"CORE_0_DRAM0_PMS_MONITOR_VIOLATE_INTR_MAP", 0, 5, ReadWrite, "this register used to map core0_DRam0_pms_monitor_violatile interrupt to one of core0's external interrupt">,
    ], "core0_DRam0_pms_monitor_violatile interrupt configuration register">,
    Register<"CORE_0_PIF_PMS_MONITOR_VIOLATE_INTR_MAP", 0x15c, 32, [
      Field<"CORE_0_PIF_PMS_MONITOR_VIOLATE_INTR_MAP", 0, 5, ReadWrite, "this register used to map core0_PIF_pms_monitor_violatile interrupt to one of core0's external interrupt">,
    ], "core0_PIF_pms_monitor_violatile interrupt configuration register">,
    Register<"CORE_0_PIF_PMS_MONITOR_VIOLATE_SIZE_INTR_MAP", 0x160, 32, [
      Field<"CORE_0_PIF_PMS_MONITOR_VIOLATE_SIZE_INTR_MAP", 0, 5, ReadWrite, "this register used to map core0_PIF_pms_monitor_violatile_size interrupt to one of core0's external interrupt">,
    ], "core0_PIF_pms_monitor_violatile_size interrupt configuration register">,
    Register<"CORE_1_IRAM0_PMS_MONITOR_VIOLATE_INTR_MAP", 0x164, 32, [
      Field<"CORE_1_IRAM0_PMS_MONITOR_VIOLATE_INTR_MAP", 0, 5, ReadWrite, "this register used to map core1_IRam0_pms_monitor_violatile interrupt to one of core0's external interrupt">,
    ], "core1_IRam0_pms_monitor_violatile interrupt configuration register">,
    Register<"CORE_1_DRAM0_PMS_MONITOR_VIOLATE_INTR_MAP", 0x168, 32, [
      Field<"CORE_1_DRAM0_PMS_MONITOR_VIOLATE_INTR_MAP", 0, 5, ReadWrite, "this register used to map core1_DRam0_pms_monitor_violatile interrupt to one of core0's external interrupt">,
    ], "core1_DRam0_pms_monitor_violatile interrupt configuration register">,
    Register<"CORE_1_PIF_PMS_MONITOR_VIOLATE_INTR_MAP", 0x16c, 32, [
      Field<"CORE_1_PIF_PMS_MONITOR_VIOLATE_INTR_MAP", 0, 5, ReadWrite, "this register used to map core1_PIF_pms_monitor_violatile interrupt to one of core0's external interrupt">,
    ], "core1_PIF_pms_monitor_violatile interrupt configuration register">,
    Register<"CORE_1_PIF_PMS_MONITOR_VIOLATE_SIZE_INTR_MAP", 0x170, 32, [
      Field<"CORE_1_PIF_PMS_MONITOR_VIOLATE_SIZE_INTR_MAP", 0, 5, ReadWrite, "this register used to map core1_PIF_pms_monitor_violatile_size interrupt to one of core0's external interrupt">,
    ], "core1_PIF_pms_monitor_violatile_size interrupt configuration register">,
    Register<"BACKUP_PMS_VIOLATE_INTR_MAP", 0x174, 32, [
      Field<"BACKUP_PMS_VIOLATE_INTR_MAP", 0, 5, ReadWrite, "this register used to map backup_pms_monitor_violatile interrupt to one of core0's external interrupt">,
    ], "backup_pms_monitor_violatile interrupt configuration register">,
    Register<"CACHE_CORE0_ACS_INT_MAP", 0x178, 32, [
      Field<"CACHE_CORE0_ACS_INT_MAP", 0, 5, ReadWrite, "this register used to map cache_core0_acs interrupt to one of core0's external interrupt">,
    ], "cache_core0_acs interrupt configuration register">,
    Register<"CACHE_CORE1_ACS_INT_MAP", 0x17c, 32, [
      Field<"CACHE_CORE1_ACS_INT_MAP", 0, 5, ReadWrite, "this register used to map cache_core1_acs interrupt to one of core0's external interrupt">,
    ], "cache_core1_acs interrupt configuration register">,
    Register<"USB_DEVICE_INT_MAP", 0x180, 32, [
      Field<"USB_DEVICE_INT_MAP", 0, 5, ReadWrite, "this register used to map usb_device interrupt to one of core0's external interrupt">,
    ], "usb_device interrupt configuration register">,
    Register<"PERI_BACKUP_INT_MAP", 0x184, 32, [
      Field<"PERI_BACKUP_INT_MAP", 0, 5, ReadWrite, "this register used to map peri_backup interrupt to one of core0's external interrupt">,
    ], "peri_backup interrupt configuration register">,
    Register<"DMA_EXTMEM_REJECT_INT_MAP", 0x188, 32, [
      Field<"DMA_EXTMEM_REJECT_INT_MAP", 0, 5, ReadWrite, "this register used to map dma_extmem_reject interrupt to one of core0's external interrupt">,
    ], "dma_extmem_reject interrupt configuration register">,
    Register<"PRO_INTR_STATUS_0", 0x18c, 32, [
      Field<"INTR_STATUS_0", 0, 32, Read, "this register store the status of the first 32 interrupt source">,
    ], "interrupt status register">,
    Register<"PRO_INTR_STATUS_1", 0x190, 32, [
      Field<"INTR_STATUS_1", 0, 32, Read, "this register store the status of the first 32 interrupt source">,
    ], "interrupt status register">,
    Register<"PRO_INTR_STATUS_2", 0x194, 32, [
      Field<"INTR_STATUS_2", 0, 32, Read, "this register store the status of the first 32 interrupt source">,
    ], "interrupt status register">,
    Register<"PRO_INTR_STATUS_3", 0x198, 32, [
      Field<"INTR_STATUS_3", 0, 32, Read, "this register store the status of the first 32 interrupt source">,
    ], "interrupt status register">,
    Register<"CLOCK_GATE", 0x19c, 32, [
      Field<"REG_CLK_EN", 0, 1, ReadWrite, "this register uesd to control clock-gating interupt martrix">,
    ], "clock gate register">,
    Register<"DATE", 0x7fc, 32, [
      Field<"INTERRUPT_REG_DATE", 0, 28, ReadWrite, "version register">,
    ], "version register">,
  ];
}

class INTERRUPT_CORE0Instance<string Name, int Base> : PeripheralInstance<Name, Base, INTERRUPT_CORE0Peripheral>;
def INTERRUPT_CORE0 : INTERRUPT_CORE0Instance<"INTERRUPT_CORE0", 0x600c2000>;

#endif // _PERIPHERALS_INTERRUPT_CORE0_TD
