#ifndef _PERIPHERALS_INTERRUPT_CORE0_TD
#define _PERIPHERALS_INTERRUPT_CORE0_TD

include "base.td"

def INTERRUPT_CORE0Peripheral : PeripheralType<"INTERRUPT_CORE0", "Interrupt Controller (Core 0)"> {
  let accessWidth = 32;
  let registers = [
    Register<"MAC_INTR_MAP", 0x0, 32, [
      Field<"MAC_INTR_MAP", 0, 5, ReadWrite, "core0_mac_intr_map">,
    ], "mac intr map register">,
    Register<"MAC_NMI_MAP", 0x4, 32, [
      Field<"MAC_NMI_MAP", 0, 5, ReadWrite, "reg_core0_mac_nmi_map">,
    ], "mac nmi_intr map register">,
    Register<"PWR_INTR_MAP", 0x8, 32, [
      Field<"PWR_INTR_MAP", 0, 5, ReadWrite, "reg_core0_pwr_intr_map">,
    ], "pwr intr map register">,
    Register<"BB_INT_MAP", 0xc, 32, [
      Field<"BB_INT_MAP", 0, 5, ReadWrite, "reg_core0_bb_int_map">,
    ], "bb intr map register">,
    Register<"BT_MAC_INT_MAP", 0x10, 32, [
      Field<"BT_MAC_INT_MAP", 0, 5, ReadWrite, "reg_core0_bt_mac_int_map">,
    ], "bt intr map register">,
    Register<"BT_BB_INT_MAP", 0x14, 32, [
      Field<"BT_BB_INT_MAP", 0, 5, ReadWrite, "reg_core0_bt_bb_int_map">,
    ], "bb_bt intr map register">,
    Register<"BT_BB_NMI_MAP", 0x18, 32, [
      Field<"BT_BB_NMI_MAP", 0, 5, ReadWrite, "reg_core0_bt_bb_nmi_map">,
    ], "bb_bt_nmi intr map register">,
    Register<"RWBT_IRQ_MAP", 0x1c, 32, [
      Field<"RWBT_IRQ_MAP", 0, 5, ReadWrite, "reg_core0_rwbt_irq_map">,
    ], "rwbt intr map register">,
    Register<"RWBLE_IRQ_MAP", 0x20, 32, [
      Field<"RWBLE_IRQ_MAP", 0, 5, ReadWrite, "reg_core0_rwble_irq_map">,
    ], "rwble intr map register">,
    Register<"RWBT_NMI_MAP", 0x24, 32, [
      Field<"RWBT_NMI_MAP", 0, 5, ReadWrite, "reg_core0_rwbt_nmi_map">,
    ], "rwbt_nmi intr map register">,
    Register<"RWBLE_NMI_MAP", 0x28, 32, [
      Field<"RWBLE_NMI_MAP", 0, 5, ReadWrite, "reg_core0_rwble_nmi_map">,
    ], "rwble_nmi intr map register">,
    Register<"I2C_MST_INT_MAP", 0x2c, 32, [
      Field<"I2C_MST_INT_MAP", 0, 5, ReadWrite, "reg_core0_i2c_mst_int_map">,
    ], "i2c intr map register">,
    Register<"SLC0_INTR_MAP", 0x30, 32, [
      Field<"SLC0_INTR_MAP", 0, 5, ReadWrite, "reg_core0_slc0_intr_map">,
    ], "slc0 intr map register">,
    Register<"SLC1_INTR_MAP", 0x34, 32, [
      Field<"SLC1_INTR_MAP", 0, 5, ReadWrite, "reg_core0_slc1_intr_map">,
    ], "slc1 intr map register">,
    Register<"APB_CTRL_INTR_MAP", 0x38, 32, [
      Field<"APB_CTRL_INTR_MAP", 0, 5, ReadWrite, "reg_core0_apb_ctrl_intr_map">,
    ], "apb_ctrl intr map register">,
    Register<"UHCI0_INTR_MAP", 0x3c, 32, [
      Field<"UHCI0_INTR_MAP", 0, 5, ReadWrite, "reg_core0_uhci0_intr_map">,
    ], "uchi0 intr map register">,
    Register<"GPIO_INTERRUPT_PRO_MAP", 0x40, 32, [
      Field<"GPIO_INTERRUPT_PRO_MAP", 0, 5, ReadWrite, "reg_core0_gpio_interrupt_pro_map">,
    ], "gpio intr map register">,
    Register<"GPIO_INTERRUPT_PRO_NMI_MAP", 0x44, 32, [
      Field<"GPIO_INTERRUPT_PRO_NMI_MAP", 0, 5, ReadWrite, "reg_core0_gpio_interrupt_pro_nmi_map">,
    ], "gpio_pro intr map register">,
    Register<"SPI_INTR_1_MAP", 0x48, 32, [
      Field<"SPI_INTR_1_MAP", 0, 5, ReadWrite, "reg_core0_spi_intr_1_map">,
    ], "gpio_pro_nmi intr map register">,
    Register<"SPI_INTR_2_MAP", 0x4c, 32, [
      Field<"SPI_INTR_2_MAP", 0, 5, ReadWrite, "reg_core0_spi_intr_2_map">,
    ], "spi1 intr map register">,
    Register<"I2S1_INT_MAP", 0x50, 32, [
      Field<"I2S1_INT_MAP", 0, 5, ReadWrite, "reg_core0_i2s1_int_map">,
    ], "spi2 intr map register">,
    Register<"UART_INTR_MAP", 0x54, 32, [
      Field<"UART_INTR_MAP", 0, 5, ReadWrite, "reg_core0_uart_intr_map">,
    ], "i2s1 intr map register">,
    Register<"UART1_INTR_MAP", 0x58, 32, [
      Field<"UART1_INTR_MAP", 0, 5, ReadWrite, "reg_core0_uart1_intr_map">,
    ], "uart1 intr map register">,
    Register<"LEDC_INT_MAP", 0x5c, 32, [
      Field<"LEDC_INT_MAP", 0, 5, ReadWrite, "reg_core0_ledc_int_map">,
    ], "ledc intr map register">,
    Register<"EFUSE_INT_MAP", 0x60, 32, [
      Field<"EFUSE_INT_MAP", 0, 5, ReadWrite, "reg_core0_efuse_int_map">,
    ], "efuse intr map register">,
    Register<"CAN_INT_MAP", 0x64, 32, [
      Field<"CAN_INT_MAP", 0, 5, ReadWrite, "reg_core0_can_int_map">,
    ], "can intr map register">,
    Register<"USB_INTR_MAP", 0x68, 32, [
      Field<"USB_INTR_MAP", 0, 5, ReadWrite, "reg_core0_usb_intr_map">,
    ], "usb intr map register">,
    Register<"RTC_CORE_INTR_MAP", 0x6c, 32, [
      Field<"RTC_CORE_INTR_MAP", 0, 5, ReadWrite, "reg_core0_rtc_core_intr_map">,
    ], "rtc intr map register">,
    Register<"RMT_INTR_MAP", 0x70, 32, [
      Field<"RMT_INTR_MAP", 0, 5, ReadWrite, "reg_core0_rmt_intr_map">,
    ], "rmt intr map register">,
    Register<"I2C_EXT0_INTR_MAP", 0x74, 32, [
      Field<"I2C_EXT0_INTR_MAP", 0, 5, ReadWrite, "reg_core0_i2c_ext0_intr_map">,
    ], "i2c intr map register">,
    Register<"TIMER_INT1_MAP", 0x78, 32, [
      Field<"TIMER_INT1_MAP", 0, 5, ReadWrite, "reg_core0_timer_int1_map">,
    ], "timer1 intr map register">,
    Register<"TIMER_INT2_MAP", 0x7c, 32, [
      Field<"TIMER_INT2_MAP", 0, 5, ReadWrite, "reg_core0_timer_int2_map">,
    ], "timer2 intr map register">,
    Register<"TG_T0_INT_MAP", 0x80, 32, [
      Field<"TG_T0_INT_MAP", 0, 5, ReadWrite, "reg_core0_tg_t0_int_map">,
    ], "tg to intr map register">,
    Register<"TG_WDT_INT_MAP", 0x84, 32, [
      Field<"TG_WDT_INT_MAP", 0, 5, ReadWrite, "reg_core0_tg_wdt_int_map">,
    ], "tg wdt intr map register">,
    Register<"TG1_T0_INT_MAP", 0x88, 32, [
      Field<"TG1_T0_INT_MAP", 0, 5, ReadWrite, "reg_core0_tg1_t0_int_map">,
    ], "tg1 to intr map register">,
    Register<"TG1_WDT_INT_MAP", 0x8c, 32, [
      Field<"TG1_WDT_INT_MAP", 0, 5, ReadWrite, "reg_core0_tg1_wdt_int_map">,
    ], "tg1 wdt intr map register">,
    Register<"CACHE_IA_INT_MAP", 0x90, 32, [
      Field<"CACHE_IA_INT_MAP", 0, 5, ReadWrite, "reg_core0_cache_ia_int_map">,
    ], "cache ia intr map register">,
    Register<"SYSTIMER_TARGET0_INT_MAP", 0x94, 32, [
      Field<"SYSTIMER_TARGET0_INT_MAP", 0, 5, ReadWrite, "reg_core0_systimer_target0_int_map">,
    ], "systimer intr map register">,
    Register<"SYSTIMER_TARGET1_INT_MAP", 0x98, 32, [
      Field<"SYSTIMER_TARGET1_INT_MAP", 0, 5, ReadWrite, "reg_core0_systimer_target1_int_map">,
    ], "systimer target1 intr map register">,
    Register<"SYSTIMER_TARGET2_INT_MAP", 0x9c, 32, [
      Field<"SYSTIMER_TARGET2_INT_MAP", 0, 5, ReadWrite, "reg_core0_systimer_target2_int_map">,
    ], "systimer target2 intr map register">,
    Register<"SPI_MEM_REJECT_INTR_MAP", 0xa0, 32, [
      Field<"SPI_MEM_REJECT_INTR_MAP", 0, 5, ReadWrite, "reg_core0_spi_mem_reject_intr_map">,
    ], "spi mem reject intr map register">,
    Register<"ICACHE_PRELOAD_INT_MAP", 0xa4, 32, [
      Field<"ICACHE_PRELOAD_INT_MAP", 0, 5, ReadWrite, "reg_core0_icache_preload_int_map">,
    ], "icache perload intr map register">,
    Register<"ICACHE_SYNC_INT_MAP", 0xa8, 32, [
      Field<"ICACHE_SYNC_INT_MAP", 0, 5, ReadWrite, "reg_core0_icache_sync_int_map">,
    ], "icache sync intr map register">,
    Register<"APB_ADC_INT_MAP", 0xac, 32, [
      Field<"APB_ADC_INT_MAP", 0, 5, ReadWrite, "reg_core0_apb_adc_int_map">,
    ], "adc intr map register">,
    Register<"DMA_CH0_INT_MAP", 0xb0, 32, [
      Field<"DMA_CH0_INT_MAP", 0, 5, ReadWrite, "reg_core0_dma_ch0_int_map">,
    ], "dma ch0 intr map register">,
    Register<"DMA_CH1_INT_MAP", 0xb4, 32, [
      Field<"DMA_CH1_INT_MAP", 0, 5, ReadWrite, "reg_core0_dma_ch1_int_map">,
    ], "dma ch1 intr map register">,
    Register<"DMA_CH2_INT_MAP", 0xb8, 32, [
      Field<"DMA_CH2_INT_MAP", 0, 5, ReadWrite, "reg_core0_dma_ch2_int_map">,
    ], "dma ch2 intr map register">,
    Register<"RSA_INT_MAP", 0xbc, 32, [
      Field<"RSA_INT_MAP", 0, 5, ReadWrite, "reg_core0_rsa_int_map">,
    ], "rsa intr map register">,
    Register<"AES_INT_MAP", 0xc0, 32, [
      Field<"AES_INT_MAP", 0, 5, ReadWrite, "reg_core0_aes_int_map">,
    ], "aes intr map register">,
    Register<"SHA_INT_MAP", 0xc4, 32, [
      Field<"SHA_INT_MAP", 0, 5, ReadWrite, "reg_core0_sha_int_map">,
    ], "sha intr map register">,
    Register<"CPU_INTR_FROM_CPU_0_MAP", 0xc8, 32, [
      Field<"CPU_INTR_FROM_CPU_0_MAP", 0, 5, ReadWrite, "reg_core0_cpu_intr_from_cpu_0_map">,
    ], "cpu from cpu 0 intr map register">,
    Register<"CPU_INTR_FROM_CPU_1_MAP", 0xcc, 32, [
      Field<"CPU_INTR_FROM_CPU_1_MAP", 0, 5, ReadWrite, "reg_core0_cpu_intr_from_cpu_1_map">,
    ], "cpu from cpu 0 intr map register">,
    Register<"CPU_INTR_FROM_CPU_2_MAP", 0xd0, 32, [
      Field<"CPU_INTR_FROM_CPU_2_MAP", 0, 5, ReadWrite, "reg_core0_cpu_intr_from_cpu_2_map">,
    ], "cpu from cpu 1 intr map register">,
    Register<"CPU_INTR_FROM_CPU_3_MAP", 0xd4, 32, [
      Field<"CPU_INTR_FROM_CPU_3_MAP", 0, 5, ReadWrite, "reg_core0_cpu_intr_from_cpu_3_map">,
    ], "cpu from cpu 3 intr map register">,
    Register<"ASSIST_DEBUG_INTR_MAP", 0xd8, 32, [
      Field<"ASSIST_DEBUG_INTR_MAP", 0, 5, ReadWrite, "reg_core0_assist_debug_intr_map">,
    ], "assist debug intr map register">,
    Register<"DMA_APBPERI_PMS_MONITOR_VIOLATE_INTR_MAP", 0xdc, 32, [
      Field<"DMA_APBPERI_PMS_MONITOR_VIOLATE_INTR_MAP", 0, 5, ReadWrite, "reg_core0_dma_apbperi_pms_monitor_violate_intr_map">,
    ], "dma pms violatile intr map register">,
    Register<"CORE_0_IRAM0_PMS_MONITOR_VIOLATE_INTR_MAP", 0xe0, 32, [
      Field<"CORE_0_IRAM0_PMS_MONITOR_VIOLATE_INTR_MAP", 0, 5, ReadWrite, "reg_core0_core_0_iram0_pms_monitor_violate_intr_map">,
    ], "iram0 pms violatile intr map register">,
    Register<"CORE_0_DRAM0_PMS_MONITOR_VIOLATE_INTR_MAP", 0xe4, 32, [
      Field<"CORE_0_DRAM0_PMS_MONITOR_VIOLATE_INTR_MAP", 0, 5, ReadWrite, "reg_core0_core_0_dram0_pms_monitor_violate_intr_map">,
    ], "mac intr map register">,
    Register<"CORE_0_PIF_PMS_MONITOR_VIOLATE_INTR_MAP", 0xe8, 32, [
      Field<"CORE_0_PIF_PMS_MONITOR_VIOLATE_INTR_MAP", 0, 5, ReadWrite, "reg_core0_core_0_pif_pms_monitor_violate_intr_map">,
    ], "mac intr map register">,
    Register<"CORE_0_PIF_PMS_MONITOR_VIOLATE_SIZE_INTR_MAP", 0xec, 32, [
      Field<"CORE_0_PIF_PMS_MONITOR_VIOLATE_SIZE_INTR_MAP", 0, 5, ReadWrite, "reg_core0_core_0_pif_pms_monitor_violate_size_intr_map">,
    ], "mac intr map register">,
    Register<"BACKUP_PMS_VIOLATE_INTR_MAP", 0xf0, 32, [
      Field<"BACKUP_PMS_VIOLATE_INTR_MAP", 0, 5, ReadWrite, "reg_core0_backup_pms_violate_intr_map">,
    ], "mac intr map register">,
    Register<"CACHE_CORE0_ACS_INT_MAP", 0xf4, 32, [
      Field<"CACHE_CORE0_ACS_INT_MAP", 0, 5, ReadWrite, "reg_core0_cache_core0_acs_int_map">,
    ], "mac intr map register">,
    Register<"INTR_STATUS_REG_0", 0xf8, 32, [
      Field<"INTR_STATUS_0", 0, 32, Read, "reg_core0_intr_status_0">,
    ], "mac intr map register">,
    Register<"INTR_STATUS_REG_1", 0xfc, 32, [
      Field<"INTR_STATUS_1", 0, 32, Read, "reg_core0_intr_status_1">,
    ], "mac intr map register">,
    Register<"CLOCK_GATE", 0x100, 32, [
      Field<"REG_CLK_EN", 0, 1, ReadWrite, "reg_core0_reg_clk_en">,
    ], "mac intr map register">,
    Register<"CPU_INT_ENABLE", 0x104, 32, [
      Field<"CPU_INT_ENABLE", 0, 32, ReadWrite, "reg_core0_cpu_int_enable">,
    ], "mac intr map register">,
    Register<"CPU_INT_TYPE", 0x108, 32, [
      Field<"CPU_INT_TYPE", 0, 32, ReadWrite, "reg_core0_cpu_int_type">,
    ], "mac intr map register">,
    Register<"CPU_INT_CLEAR", 0x10c, 32, [
      Field<"CPU_INT_CLEAR", 0, 32, ReadWrite, "reg_core0_cpu_int_clear">,
    ], "mac intr map register">,
    Register<"CPU_INT_EIP_STATUS", 0x110, 32, [
      Field<"CPU_INT_EIP_STATUS", 0, 32, Read, "reg_core0_cpu_int_eip_status">,
    ], "mac intr map register">,
    Register<"CPU_INT_PRI_0", 0x114, 32, [
      Field<"CPU_PRI_0_MAP", 0, 4, ReadWrite, "reg_core0_cpu_pri_0_map">,
    ], "mac intr map register">,
    Register<"CPU_INT_PRI_1", 0x118, 32, [
      Field<"CPU_PRI_1_MAP", 0, 4, ReadWrite, "reg_core0_cpu_pri_1_map">,
    ], "mac intr map register">,
    Register<"CPU_INT_PRI_2", 0x11c, 32, [
      Field<"CPU_PRI_2_MAP", 0, 4, ReadWrite, "reg_core0_cpu_pri_2_map">,
    ], "mac intr map register">,
    Register<"CPU_INT_PRI_3", 0x120, 32, [
      Field<"CPU_PRI_3_MAP", 0, 4, ReadWrite, "reg_core0_cpu_pri_3_map">,
    ], "mac intr map register">,
    Register<"CPU_INT_PRI_4", 0x124, 32, [
      Field<"CPU_PRI_4_MAP", 0, 4, ReadWrite, "reg_core0_cpu_pri_4_map">,
    ], "mac intr map register">,
    Register<"CPU_INT_PRI_5", 0x128, 32, [
      Field<"CPU_PRI_5_MAP", 0, 4, ReadWrite, "reg_core0_cpu_pri_5_map">,
    ], "mac intr map register">,
    Register<"CPU_INT_PRI_6", 0x12c, 32, [
      Field<"CPU_PRI_6_MAP", 0, 4, ReadWrite, "reg_core0_cpu_pri_6_map">,
    ], "mac intr map register">,
    Register<"CPU_INT_PRI_7", 0x130, 32, [
      Field<"CPU_PRI_7_MAP", 0, 4, ReadWrite, "reg_core0_cpu_pri_7_map">,
    ], "mac intr map register">,
    Register<"CPU_INT_PRI_8", 0x134, 32, [
      Field<"CPU_PRI_8_MAP", 0, 4, ReadWrite, "reg_core0_cpu_pri_8_map">,
    ], "mac intr map register">,
    Register<"CPU_INT_PRI_9", 0x138, 32, [
      Field<"CPU_PRI_9_MAP", 0, 4, ReadWrite, "reg_core0_cpu_pri_9_map">,
    ], "mac intr map register">,
    Register<"CPU_INT_PRI_10", 0x13c, 32, [
      Field<"CPU_PRI_10_MAP", 0, 4, ReadWrite, "reg_core0_cpu_pri_10_map">,
    ], "mac intr map register">,
    Register<"CPU_INT_PRI_11", 0x140, 32, [
      Field<"CPU_PRI_11_MAP", 0, 4, ReadWrite, "reg_core0_cpu_pri_11_map">,
    ], "mac intr map register">,
    Register<"CPU_INT_PRI_12", 0x144, 32, [
      Field<"CPU_PRI_12_MAP", 0, 4, ReadWrite, "reg_core0_cpu_pri_12_map">,
    ], "mac intr map register">,
    Register<"CPU_INT_PRI_13", 0x148, 32, [
      Field<"CPU_PRI_13_MAP", 0, 4, ReadWrite, "reg_core0_cpu_pri_13_map">,
    ], "mac intr map register">,
    Register<"CPU_INT_PRI_14", 0x14c, 32, [
      Field<"CPU_PRI_14_MAP", 0, 4, ReadWrite, "reg_core0_cpu_pri_14_map">,
    ], "mac intr map register">,
    Register<"CPU_INT_PRI_15", 0x150, 32, [
      Field<"CPU_PRI_15_MAP", 0, 4, ReadWrite, "reg_core0_cpu_pri_15_map">,
    ], "mac intr map register">,
    Register<"CPU_INT_PRI_16", 0x154, 32, [
      Field<"CPU_PRI_16_MAP", 0, 4, ReadWrite, "reg_core0_cpu_pri_16_map">,
    ], "mac intr map register">,
    Register<"CPU_INT_PRI_17", 0x158, 32, [
      Field<"CPU_PRI_17_MAP", 0, 4, ReadWrite, "reg_core0_cpu_pri_17_map">,
    ], "mac intr map register">,
    Register<"CPU_INT_PRI_18", 0x15c, 32, [
      Field<"CPU_PRI_18_MAP", 0, 4, ReadWrite, "reg_core0_cpu_pri_18_map">,
    ], "mac intr map register">,
    Register<"CPU_INT_PRI_19", 0x160, 32, [
      Field<"CPU_PRI_19_MAP", 0, 4, ReadWrite, "reg_core0_cpu_pri_19_map">,
    ], "mac intr map register">,
    Register<"CPU_INT_PRI_20", 0x164, 32, [
      Field<"CPU_PRI_20_MAP", 0, 4, ReadWrite, "reg_core0_cpu_pri_20_map">,
    ], "mac intr map register">,
    Register<"CPU_INT_PRI_21", 0x168, 32, [
      Field<"CPU_PRI_21_MAP", 0, 4, ReadWrite, "reg_core0_cpu_pri_21_map">,
    ], "mac intr map register">,
    Register<"CPU_INT_PRI_22", 0x16c, 32, [
      Field<"CPU_PRI_22_MAP", 0, 4, ReadWrite, "reg_core0_cpu_pri_22_map">,
    ], "mac intr map register">,
    Register<"CPU_INT_PRI_23", 0x170, 32, [
      Field<"CPU_PRI_23_MAP", 0, 4, ReadWrite, "reg_core0_cpu_pri_23_map">,
    ], "mac intr map register">,
    Register<"CPU_INT_PRI_24", 0x174, 32, [
      Field<"CPU_PRI_24_MAP", 0, 4, ReadWrite, "reg_core0_cpu_pri_24_map">,
    ], "mac intr map register">,
    Register<"CPU_INT_PRI_25", 0x178, 32, [
      Field<"CPU_PRI_25_MAP", 0, 4, ReadWrite, "reg_core0_cpu_pri_25_map">,
    ], "mac intr map register">,
    Register<"CPU_INT_PRI_26", 0x17c, 32, [
      Field<"CPU_PRI_26_MAP", 0, 4, ReadWrite, "reg_core0_cpu_pri_26_map">,
    ], "mac intr map register">,
    Register<"CPU_INT_PRI_27", 0x180, 32, [
      Field<"CPU_PRI_27_MAP", 0, 4, ReadWrite, "reg_core0_cpu_pri_27_map">,
    ], "mac intr map register">,
    Register<"CPU_INT_PRI_28", 0x184, 32, [
      Field<"CPU_PRI_28_MAP", 0, 4, ReadWrite, "reg_core0_cpu_pri_28_map">,
    ], "mac intr map register">,
    Register<"CPU_INT_PRI_29", 0x188, 32, [
      Field<"CPU_PRI_29_MAP", 0, 4, ReadWrite, "reg_core0_cpu_pri_29_map">,
    ], "mac intr map register">,
    Register<"CPU_INT_PRI_30", 0x18c, 32, [
      Field<"CPU_PRI_30_MAP", 0, 4, ReadWrite, "reg_core0_cpu_pri_30_map">,
    ], "mac intr map register">,
    Register<"CPU_INT_PRI_31", 0x190, 32, [
      Field<"CPU_PRI_31_MAP", 0, 4, ReadWrite, "reg_core0_cpu_pri_31_map">,
    ], "mac intr map register">,
    Register<"CPU_INT_THRESH", 0x194, 32, [
      Field<"CPU_INT_THRESH", 0, 4, ReadWrite, "reg_core0_cpu_int_thresh">,
    ], "mac intr map register">,
    Register<"INTERRUPT_REG_DATE", 0x7fc, 32, [
      Field<"INTERRUPT_REG_DATE", 0, 28, ReadWrite, "reg_core0_interrupt_reg_date">,
    ], "mac intr map register">,
  ];
}

class INTERRUPT_CORE0Instance<string Name, int Base> : PeripheralInstance<Name, Base, INTERRUPT_CORE0Peripheral>;
def INTERRUPT_CORE0 : INTERRUPT_CORE0Instance<"INTERRUPT_CORE0", 0x600c2000>;

#endif // _PERIPHERALS_INTERRUPT_CORE0_TD
