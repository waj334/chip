#ifndef _PERIPHERALS_INTERRUPT_CORE0_TD
#define _PERIPHERALS_INTERRUPT_CORE0_TD

include "base.td"

def INTERRUPT_CORE0Peripheral : PeripheralType<"INTERRUPT_CORE0", "Interrupt Controller (Core 0)"> {
  let accessWidth = 32;
  let registers = [
    Register<"PRO_MAC_INTR_MAP", 0x0, 32, [
      Field<"PRO_MAC_INTR_MAP", 0, 5, ReadWrite, "This register is used to map MAC_INTR interrupt signal to one of the CPU interrupts.">,
    ], "MAC_INTR interrupt configuration register">,
    Register<"PRO_MAC_NMI_MAP", 0x4, 32, [
      Field<"PRO_MAC_NMI_MAP", 0, 5, ReadWrite, "This register is used to map MAC_NMI interrupt signal to one of the CPU interrupts.">,
    ], "MAC_NMI interrupt configuration register">,
    Register<"PRO_PWR_INTR_MAP", 0x8, 32, [
      Field<"PRO_PWR_INTR_MAP", 0, 5, ReadWrite, "This register is used to map PWR_INTR interrupt signal to one of the CPU interrupts.">,
    ], "PWR_INTR interrupt configuration register">,
    Register<"PRO_BB_INT_MAP", 0xc, 32, [
      Field<"PRO_BB_INT_MAP", 0, 5, ReadWrite, "This register is used to map BB_INT interrupt signal to one of the CPU interrupts.">,
    ], "BB_INT interrupt configuration register">,
    Register<"PRO_BT_MAC_INT_MAP", 0x10, 32, [
      Field<"PRO_BT_MAC_INT_MAP", 0, 5, ReadWrite, "This register is used to map BT_MAC_INT interrupt signal to one of the CPU interrupts.">,
    ], "BT_MAC_INT interrupt configuration register">,
    Register<"PRO_BT_BB_INT_MAP", 0x14, 32, [
      Field<"PRO_BT_BB_INT_MAP", 0, 5, ReadWrite, "This register is used to map BT_BB_INT interrupt signal to one of the CPU interrupts.">,
    ], "BT_BB_INT interrupt configuration register">,
    Register<"PRO_BT_BB_NMI_MAP", 0x18, 32, [
      Field<"PRO_BT_BB_NMI_MAP", 0, 5, ReadWrite, "This register is used to map BT_BB_NMI interrupt signal to one of the CPU interrupts.">,
    ], "BT_BB_NMI interrupt configuration register">,
    Register<"PRO_RWBT_IRQ_MAP", 0x1c, 32, [
      Field<"PRO_RWBT_IRQ_MAP", 0, 5, ReadWrite, "This register is used to map RWBT_IRQ interrupt signal to one of the CPU interrupts.">,
    ], "RWBT_IRQ interrupt configuration register">,
    Register<"PRO_RWBLE_IRQ_MAP", 0x20, 32, [
      Field<"PRO_RWBLE_IRQ_MAP", 0, 5, ReadWrite, "This register is used to map RWBLE_IRQ interrupt signal to one of the CPU interrupts.">,
    ], "RWBLE_IRQ interrupt configuration register">,
    Register<"PRO_RWBT_NMI_MAP", 0x24, 32, [
      Field<"PRO_RWBT_NMI_MAP", 0, 5, ReadWrite, "This register is used to map RWBT_NMI interrupt signal to one of the CPU interrupts.">,
    ], "RWBT_NMI interrupt configuration register">,
    Register<"PRO_RWBLE_NMI_MAP", 0x28, 32, [
      Field<"PRO_RWBLE_NMI_MAP", 0, 5, ReadWrite, "This register is used to map RWBLE_NMI interrupt signal to one of the CPU interrupts.">,
    ], "RWBLE_NMI interrupt configuration register">,
    Register<"PRO_SLC0_INTR_MAP", 0x2c, 32, [
      Field<"PRO_SLC0_INTR_MAP", 0, 5, ReadWrite, "This register is used to map SLC0_INTR interrupt signal to one of the CPU interrupts.">,
    ], "SLC0_INTR interrupt configuration register">,
    Register<"PRO_SLC1_INTR_MAP", 0x30, 32, [
      Field<"PRO_SLC1_INTR_MAP", 0, 5, ReadWrite, "This register is used to map SLC1_INTR interrupt signal to one of the CPU interrupts.">,
    ], "SLC1_INTR interrupt configuration register">,
    Register<"PRO_UHCI0_INTR_MAP", 0x34, 32, [
      Field<"PRO_UHCI0_INTR_MAP", 0, 5, ReadWrite, "This register is used to map UHCI0_INTR interrupt signal to one of the CPU interrupts.">,
    ], "UHCI0_INTR interrupt configuration register">,
    Register<"PRO_UHCI1_INTR_MAP", 0x38, 32, [
      Field<"PRO_UHCI1_INTR_MAP", 0, 5, ReadWrite, "This register is used to map UHCI1_INTR interrupt signal to one of the CPU interrupts.">,
    ], "UHCI1_INTR interrupt configuration register">,
    Register<"PRO_TG_T0_LEVEL_INT_MAP", 0x3c, 32, [
      Field<"PRO_TG_T0_LEVEL_INT_MAP", 0, 5, ReadWrite, "This register is used to map TG_T0_LEVEL_INT interrupt signal to one of the CPU interrupts.">,
    ], "TG_T0_LEVEL_INT interrupt configuration register">,
    Register<"PRO_TG_T1_LEVEL_INT_MAP", 0x40, 32, [
      Field<"PRO_TG_T1_LEVEL_INT_MAP", 0, 5, ReadWrite, "This register is used to map TG_T1_LEVEL_INT interrupt signal to one of the CPU interrupts.">,
    ], "TG_T1_LEVEL_INT interrupt configuration register">,
    Register<"PRO_TG_WDT_LEVEL_INT_MAP", 0x44, 32, [
      Field<"PRO_TG_WDT_LEVEL_INT_MAP", 0, 5, ReadWrite, "This register is used to map TG_WDT_LEVEL_INT interrupt signal to one of the CPU interrupts.">,
    ], "TG_WDT_LEVEL_INT interrupt configuration register">,
    Register<"PRO_TG_LACT_LEVEL_INT_MAP", 0x48, 32, [
      Field<"PRO_TG_LACT_LEVEL_INT_MAP", 0, 5, ReadWrite, "This register is used to map TG_LACT_LEVEL_INT interrupt signal to one of the CPU interrupts.">,
    ], "TG_LACT_LEVEL_INT interrupt configuration register">,
    Register<"PRO_TG1_T0_LEVEL_INT_MAP", 0x4c, 32, [
      Field<"PRO_TG1_T0_LEVEL_INT_MAP", 0, 5, ReadWrite, "This register is used to map TG1_T0_LEVEL_INT interrupt signal to one of the CPU interrupts.">,
    ], "TG1_T0_LEVEL_INT interrupt configuration register">,
    Register<"PRO_TG1_T1_LEVEL_INT_MAP", 0x50, 32, [
      Field<"PRO_TG1_T1_LEVEL_INT_MAP", 0, 5, ReadWrite, "This register is used to map TG1_T1_LEVEL_INT interrupt signal to one of the CPU interrupts.">,
    ], "TG1_T1_LEVEL_INT interrupt configuration register">,
    Register<"PRO_TG1_WDT_LEVEL_INT_MAP", 0x54, 32, [
      Field<"PRO_TG1_WDT_LEVEL_INT_MAP", 0, 5, ReadWrite, "This register is used to map TG1_WDT_LEVEL_INT interrupt signal to one of the CPU interrupts.">,
    ], "TG1_WDT_LEVEL_INT interrupt configuration register">,
    Register<"PRO_TG1_LACT_LEVEL_INT_MAP", 0x58, 32, [
      Field<"PRO_TG1_LACT_LEVEL_INT_MAP", 0, 5, ReadWrite, "This register is used to map TG1_LACT_LEVEL_INT interrupt signal to one of the CPU interrupts.">,
    ], "TG1_LACT_LEVEL_INT interrupt configuration register">,
    Register<"PRO_GPIO_INTERRUPT_PRO_MAP", 0x5c, 32, [
      Field<"PRO_GPIO_INTERRUPT_PRO_MAP", 0, 5, ReadWrite, "This register is used to map GPIO_INTERRUPT_PRO interrupt signal to one of the CPU interrupts.">,
    ], "GPIO_INTERRUPT_PRO interrupt configuration register">,
    Register<"PRO_GPIO_INTERRUPT_PRO_NMI_MAP", 0x60, 32, [
      Field<"PRO_GPIO_INTERRUPT_PRO_NMI_MAP", 0, 5, ReadWrite, "This register is used to map GPIO_INTERRUPT_PRO_NMI interrupt signal to one of the CPU interrupts.">,
    ], "GPIO_INTERRUPT_PRO_NMI interrupt configuration register">,
    Register<"PRO_GPIO_INTERRUPT_APP_MAP", 0x64, 32, [
      Field<"PRO_GPIO_INTERRUPT_APP_MAP", 0, 5, ReadWrite, "This register is used to map GPIO_INTERRUPT_APP interrupt signal to one of the CPU interrupts.">,
    ], "GPIO_INTERRUPT_APP interrupt configuration register">,
    Register<"PRO_GPIO_INTERRUPT_APP_NMI_MAP", 0x68, 32, [
      Field<"PRO_GPIO_INTERRUPT_APP_NMI_MAP", 0, 5, ReadWrite, "This register is used to map GPIO_INTERRUPT_APP_NMI interrupt signal to one of the CPU interrupts.">,
    ], "GPIO_INTERRUPT_APP_NMI interrupt configuration register">,
    Register<"PRO_DEDICATED_GPIO_IN_INTR_MAP", 0x6c, 32, [
      Field<"PRO_DEDICATED_GPIO_IN_INTR_MAP", 0, 5, ReadWrite, "This register is used to map DEDICATED_GPIO_IN_INTR interrupt signal to one of the CPU interrupts.">,
    ], "DEDICATED_GPIO_IN_INTR interrupt configuration register">,
    Register<"PRO_CPU_INTR_FROM_CPU_0_MAP", 0x70, 32, [
      Field<"PRO_CPU_INTR_FROM_CPU_0_MAP", 0, 5, ReadWrite, "This register is used to map CPU_INTR_FROM_CPU_0 interrupt signal to one of the CPU interrupts.">,
    ], "CPU_INTR_FROM_CPU_0 interrupt configuration register">,
    Register<"PRO_CPU_INTR_FROM_CPU_1_MAP", 0x74, 32, [
      Field<"PRO_CPU_INTR_FROM_CPU_1_MAP", 0, 5, ReadWrite, "This register is used to map CPU_INTR_FROM_CPU_1 interrupt signal to one of the CPU interrupts.">,
    ], "CPU_INTR_FROM_CPU_1 interrupt configuration register">,
    Register<"PRO_CPU_INTR_FROM_CPU_2_MAP", 0x78, 32, [
      Field<"PRO_CPU_INTR_FROM_CPU_2_MAP", 0, 5, ReadWrite, "This register is used to map CPU_INTR_FROM_CPU_2 interrupt signal to one of the CPU interrupts.">,
    ], "CPU_INTR_FROM_CPU_2 interrupt configuration register">,
    Register<"PRO_CPU_INTR_FROM_CPU_3_MAP", 0x7c, 32, [
      Field<"PRO_CPU_INTR_FROM_CPU_3_MAP", 0, 5, ReadWrite, "This register is used to map CPU_INTR_FROM_CPU_3 interrupt signal to one of the CPU interrupts.">,
    ], "CPU_INTR_FROM_CPU_3 interrupt configuration register">,
    Register<"PRO_SPI_INTR_1_MAP", 0x80, 32, [
      Field<"PRO_SPI_INTR_1_MAP", 0, 5, ReadWrite, "This register is used to map SPI_INTR_1 interrupt signal to one of the CPU interrupts.">,
    ], "SPI_INTR_1 interrupt configuration register">,
    Register<"PRO_SPI_INTR_2_MAP", 0x84, 32, [
      Field<"PRO_SPI_INTR_2_MAP", 0, 5, ReadWrite, "This register is used to map SPI_INTR_2 interrupt signal to one of the CPU interrupts.">,
    ], "SPI_INTR_2 interrupt configuration register">,
    Register<"PRO_SPI_INTR_3_MAP", 0x88, 32, [
      Field<"PRO_SPI_INTR_3_MAP", 0, 5, ReadWrite, "This register is used to map SPI_INTR_3 interrupt signal to one of the CPU interrupts.">,
    ], "SPI_INTR_3 interrupt configuration register">,
    Register<"PRO_I2S0_INT_MAP", 0x8c, 32, [
      Field<"PRO_I2S0_INT_MAP", 0, 5, ReadWrite, "This register is used to map I2S0_INT interrupt signal to one of the CPU interrupts.">,
    ], "I2S0_INT interrupt configuration register">,
    Register<"PRO_I2S1_INT_MAP", 0x90, 32, [
      Field<"PRO_I2S1_INT_MAP", 0, 5, ReadWrite, "This register is used to map I2S1_INT interrupt signal to one of the CPU interrupts.">,
    ], "I2S1_INT interrupt configuration register">,
    Register<"PRO_UART_INTR_MAP", 0x94, 32, [
      Field<"PRO_UART_INTR_MAP", 0, 5, ReadWrite, "This register is used to map UART_INT interrupt signal to one of the CPU interrupts.">,
    ], "UART_INT interrupt configuration register">,
    Register<"PRO_UART1_INTR_MAP", 0x98, 32, [
      Field<"PRO_UART1_INTR_MAP", 0, 5, ReadWrite, "This register is used to map UART1_INT interrupt signal to one of the CPU interrupts.">,
    ], "UART1_INT interrupt configuration register">,
    Register<"PRO_UART2_INTR_MAP", 0x9c, 32, [
      Field<"PRO_UART2_INTR_MAP", 0, 5, ReadWrite, "This register is used to map UART2_INT interrupt signal to one of the CPU interrupts.">,
    ], "UART2_INT interrupt configuration register">,
    Register<"PRO_SDIO_HOST_INTERRUPT_MAP", 0xa0, 32, [
      Field<"PRO_SDIO_HOST_INTERRUPT_MAP", 0, 5, ReadWrite, "This register is used to map SDIO_HOST_INTERRUPT signal to one of the CPU interrupts.">,
    ], "SDIO_HOST_INTERRUPT configuration register">,
    Register<"PRO_PWM0_INTR_MAP", 0xa4, 32, [
      Field<"PRO_PWM0_INTR_MAP", 0, 5, ReadWrite, "This register is used to map PWM0_INTR interrupt signal to one of the CPU interrupts.">,
    ], "PWM0_INTR interrupt configuration register">,
    Register<"PRO_PWM1_INTR_MAP", 0xa8, 32, [
      Field<"PRO_PWM1_INTR_MAP", 0, 5, ReadWrite, "This register is used to map PWM1_INTR interrupt signal to one of the CPU interrupts.">,
    ], "PWM1_INTR interrupt configuration register">,
    Register<"PRO_PWM2_INTR_MAP", 0xac, 32, [
      Field<"PRO_PWM2_INTR_MAP", 0, 5, ReadWrite, "This register is used to map PWM2_INTR interrupt signal to one of the CPU interrupts.">,
    ], "PWM2_INTR interrupt configuration register">,
    Register<"PRO_PWM3_INTR_MAP", 0xb0, 32, [
      Field<"PRO_PWM3_INTR_MAP", 0, 5, ReadWrite, "This register is used to map PWM3_INTR interrupt signal to one of the CPU interrupts.">,
    ], "PWM3_INTR interrupt configuration register">,
    Register<"PRO_LEDC_INT_MAP", 0xb4, 32, [
      Field<"PRO_LEDC_INT_MAP", 0, 5, ReadWrite, "This register is used to map LEDC_INTR interrupt signal to one of the CPU interrupts.">,
    ], "LEDC_INTR interrupt configuration register">,
    Register<"PRO_EFUSE_INT_MAP", 0xb8, 32, [
      Field<"PRO_EFUSE_INT_MAP", 0, 5, ReadWrite, "This register is used to map EFUSE_INT interrupt signal to one of the CPU interrupts.">,
    ], "EFUSE_INT interrupt configuration register">,
    Register<"PRO_CAN_INT_MAP", 0xbc, 32, [
      Field<"PRO_CAN_INT_MAP", 0, 5, ReadWrite, "This register is used to map CAN_INT interrupt signal to one of the CPU interrupts.">,
    ], "CAN_INT interrupt configuration register">,
    Register<"PRO_USB_INTR_MAP", 0xc0, 32, [
      Field<"PRO_USB_INTR_MAP", 0, 5, ReadWrite, "This register is used to map USB_INT interrupt signal to one of the CPU interrupts.">,
    ], "USB_INT interrupt configuration register">,
    Register<"PRO_RTC_CORE_INTR_MAP", 0xc4, 32, [
      Field<"PRO_RTC_CORE_INTR_MAP", 0, 5, ReadWrite, "This register is used to map RTC_CORE_INTR interrupt signal to one of the CPU interrupts.">,
    ], "RTC_CORE_INTR interrupt configuration register">,
    Register<"PRO_RMT_INTR_MAP", 0xc8, 32, [
      Field<"PRO_RMT_INTR_MAP", 0, 5, ReadWrite, "This register is used to map RMT_INTR interrupt signal to one of the CPU interrupts.">,
    ], "RMT_INTR interrupt configuration register">,
    Register<"PRO_PCNT_INTR_MAP", 0xcc, 32, [
      Field<"PRO_PCNT_INTR_MAP", 0, 5, ReadWrite, "This register is used to map PCNT_INTR interrupt signal to one of the CPU interrupts.">,
    ], "PCNT_INTR interrupt configuration register">,
    Register<"PRO_I2C_EXT0_INTR_MAP", 0xd0, 32, [
      Field<"PRO_I2C_EXT0_INTR_MAP", 0, 5, ReadWrite, "This register is used to map I2C_EXT0_INTR interrupt signal to one of the CPU interrupts.">,
    ], "I2C_EXT0_INTR interrupt configuration register">,
    Register<"PRO_I2C_EXT1_INTR_MAP", 0xd4, 32, [
      Field<"PRO_I2C_EXT1_INTR_MAP", 0, 5, ReadWrite, "This register is used to map I2C_EXT1_INTR interrupt signal to one of the CPU interrupts.">,
    ], "I2C_EXT1_INTR interrupt configuration register">,
    Register<"PRO_RSA_INTR_MAP", 0xd8, 32, [
      Field<"PRO_RSA_INTR_MAP", 0, 5, ReadWrite, "This register is used to map RSA_INTR interrupt signal to one of the CPU interrupts.">,
    ], "RSA_INTR interrupt configuration register">,
    Register<"PRO_SHA_INTR_MAP", 0xdc, 32, [
      Field<"PRO_SHA_INTR_MAP", 0, 5, ReadWrite, "This register is used to map SHA_INTR interrupt signal to one of the CPU interrupts.">,
    ], "SHA_INTR interrupt configuration register">,
    Register<"PRO_AES_INTR_MAP", 0xe0, 32, [
      Field<"PRO_AES_INTR_MAP", 0, 5, ReadWrite, "This register is used to map AES_INTR interrupt signal to one of the CPU interrupts.">,
    ], "AES_INTR interrupt configuration register">,
    Register<"PRO_SPI2_DMA_INT_MAP", 0xe4, 32, [
      Field<"PRO_SPI2_DMA_INT_MAP", 0, 5, ReadWrite, "This register is used to map AES_INTR interrupt signal to one of the CPU interrupts.">,
    ], "SPI2_DMA_INT interrupt configuration register">,
    Register<"PRO_SPI3_DMA_INT_MAP", 0xe8, 32, [
      Field<"PRO_SPI3_DMA_INT_MAP", 0, 5, ReadWrite, "This register is used to map SPI3_DMA_INT dma interrupt signal to one of the CPU interrupts.">,
    ], "SPI3_DMA_INT interrupt configuration register">,
    Register<"PRO_WDG_INT_MAP", 0xec, 32, [
      Field<"PRO_WDG_INT_MAP", 0, 5, ReadWrite, "This register is used to map WDG_INT interrupt signal to one of the CPU interrupts.">,
    ], "WDG_INT interrupt configuration register">,
    Register<"PRO_TIMER_INT1_MAP", 0xf0, 32, [
      Field<"PRO_TIMER_INT1_MAP", 0, 5, ReadWrite, "This register is used to map TIMER_INT1 interrupt signal to one of the CPU interrupts.">,
    ], "TIMER_INT1 interrupt configuration register">,
    Register<"PRO_TIMER_INT2_MAP", 0xf4, 32, [
      Field<"PRO_TIMER_INT2_MAP", 0, 5, ReadWrite, "This register is used to map TIMER_INT2 interrupt signal to one of the CPU interrupts.">,
    ], "TIMER_INT2 interrupt configuration register">,
    Register<"PRO_TG_T0_EDGE_INT_MAP", 0xf8, 32, [
      Field<"PRO_TG_T0_EDGE_INT_MAP", 0, 5, ReadWrite, "This register is used to map TG_T0_EDGE_INT interrupt signal to one of the CPU interrupts.">,
    ], "TG_T0_EDGE_INT interrupt configuration register">,
    Register<"PRO_TG_T1_EDGE_INT_MAP", 0xfc, 32, [
      Field<"PRO_TG_T1_EDGE_INT_MAP", 0, 5, ReadWrite, "This register is used to map TG_T1_EDGE_INT interrupt signal to one of the CPU interrupts.">,
    ], "TG_T1_EDGE_INT interrupt configuration register">,
    Register<"PRO_TG_WDT_EDGE_INT_MAP", 0x100, 32, [
      Field<"PRO_TG_WDT_EDGE_INT_MAP", 0, 5, ReadWrite, "This register is used to map TG_WDT_EDGE_INT interrupt signal to one of the CPU interrupts.">,
    ], "TG_WDT_EDGE_INT interrupt configuration register">,
    Register<"PRO_TG_LACT_EDGE_INT_MAP", 0x104, 32, [
      Field<"PRO_TG_LACT_EDGE_INT_MAP", 0, 5, ReadWrite, "This register is used to map TG_LACT_EDGE_INT interrupt signal to one of the CPU interrupts.">,
    ], "TG_LACT_EDGE_INT interrupt configuration register">,
    Register<"PRO_TG1_T0_EDGE_INT_MAP", 0x108, 32, [
      Field<"PRO_TG1_T0_EDGE_INT_MAP", 0, 5, ReadWrite, "This register is used to map TG1_T0_EDGE_INT interrupt signal to one of the CPU interrupts.">,
    ], "TG1_T0_EDGE_INT interrupt configuration register">,
    Register<"PRO_TG1_T1_EDGE_INT_MAP", 0x10c, 32, [
      Field<"PRO_TG1_T1_EDGE_INT_MAP", 0, 5, ReadWrite, "This register is used to map TG1_T1_EDGE_INT interrupt signal to one of the CPU interrupts.">,
    ], "TG1_T1_EDGE_INT interrupt configuration register">,
    Register<"PRO_TG1_WDT_EDGE_INT_MAP", 0x110, 32, [
      Field<"PRO_TG1_WDT_EDGE_INT_MAP", 0, 5, ReadWrite, "This register is used to map TG1_WDT_EDGE_INT interrupt signal to one of the CPU interrupts.">,
    ], "TG1_WDT_EDGE_INT interrupt configuration register">,
    Register<"PRO_TG1_LACT_EDGE_INT_MAP", 0x114, 32, [
      Field<"PRO_TG1_LACT_EDGE_INT_MAP", 0, 5, ReadWrite, "This register is used to map TG1_LACT_EDGE_INT interrupt signal to one of the CPU interrupts.">,
    ], "TG1_LACT_EDGE_INT interrupt configuration register">,
    Register<"PRO_CACHE_IA_INT_MAP", 0x118, 32, [
      Field<"PRO_CACHE_IA_INT_MAP", 0, 5, ReadWrite, "This register is used to map CACHE_IA_INT interrupt signal to one of the CPU interrupts.">,
    ], "CACHE_IA_INT interrupt configuration register">,
    Register<"PRO_SYSTIMER_TARGET0_INT_MAP", 0x11c, 32, [
      Field<"PRO_SYSTIMER_TARGET0_INT_MAP", 0, 5, ReadWrite, "This register is used to map SYSTIMER_TARGET0_INT interrupt signal to one of the CPU interrupts.">,
    ], "SYSTIMER_TARGET0_INT interrupt configuration register">,
    Register<"PRO_SYSTIMER_TARGET1_INT_MAP", 0x120, 32, [
      Field<"PRO_SYSTIMER_TARGET1_INT_MAP", 0, 5, ReadWrite, "This register is used to map SYSTIMER_TARGET1_INT interrupt signal to one of the CPU interrupts.">,
    ], "SYSTIMER_TARGET1_INT interrupt configuration register">,
    Register<"PRO_SYSTIMER_TARGET2_INT_MAP", 0x124, 32, [
      Field<"PRO_SYSTIMER_TARGET2_INT_MAP", 0, 5, ReadWrite, "This register is used to map SYSTIMER_TARGET2_INT interrupt signal to one of the CPU interrupts.">,
    ], "SYSTIMER_TARGET2_INT interrupt configuration register">,
    Register<"PRO_ASSIST_DEBUG_INTR_MAP", 0x128, 32, [
      Field<"PRO_ASSIST_DEBUG_INTR_MAP", 0, 5, ReadWrite, "This register is used to map ASSIST_DEBUG_INTR interrupt signal to one of the CPU interrupts.">,
    ], "ASSIST_DEBUG_INTR interrupt configuration register">,
    Register<"PRO_PMS_PRO_IRAM0_ILG_INTR_MAP", 0x12c, 32, [
      Field<"PRO_PMS_PRO_IRAM0_ILG_INTR_MAP", 0, 5, ReadWrite, "This register is used to map PMS_PRO_IRAM0_ILG interrupt signal to one of the CPU interrupts.">,
    ], "PMS_PRO_IRAM0_ILG interrupt configuration register">,
    Register<"PRO_PMS_PRO_DRAM0_ILG_INTR_MAP", 0x130, 32, [
      Field<"PRO_PMS_PRO_DRAM0_ILG_INTR_MAP", 0, 5, ReadWrite, "This register is used to map PMS_PRO_DRAM0_ILG interrupt signal to one of the CPU interrupts.">,
    ], "PMS_PRO_DRAM0_ILG interrupt configuration register">,
    Register<"PRO_PMS_PRO_DPORT_ILG_INTR_MAP", 0x134, 32, [
      Field<"PRO_PMS_PRO_DPORT_ILG_INTR_MAP", 0, 5, ReadWrite, "This register is used to map PMS_PRO_DPORT_ILG interrupt signal to one of the CPU interrupts.">,
    ], "PMS_PRO_DPORT_ILG interrupt configuration register">,
    Register<"PRO_PMS_PRO_AHB_ILG_INTR_MAP", 0x138, 32, [
      Field<"PRO_PMS_PRO_AHB_ILG_INTR_MAP", 0, 5, ReadWrite, "This register is used to map PMS_PRO_AHB_ILG interrupt signal to one of the CPU interrupts.">,
    ], "PMS_PRO_AHB_ILG interrupt configuration register">,
    Register<"PRO_PMS_PRO_CACHE_ILG_INTR_MAP", 0x13c, 32, [
      Field<"PRO_PMS_PRO_CACHE_ILG_INTR_MAP", 0, 5, ReadWrite, "This register is used to map PMS_PRO_CACHE_ILG interrupt signal to one of the CPU interrupts.">,
    ], "PMS_PRO_CACHE_ILG interrupt configuration register">,
    Register<"PRO_PMS_DMA_APB_I_ILG_INTR_MAP", 0x140, 32, [
      Field<"PRO_PMS_DMA_APB_I_ILG_INTR_MAP", 0, 5, ReadWrite, "This register is used to map PMS_DMA_APB_I_ILG interrupt signal to one of the CPU interrupts.">,
    ], "PMS_DMA_APB_I_ILG interrupt configuration register">,
    Register<"PRO_PMS_DMA_RX_I_ILG_INTR_MAP", 0x144, 32, [
      Field<"PRO_PMS_DMA_RX_I_ILG_INTR_MAP", 0, 5, ReadWrite, "This register is used to map PMS_DMA_RX_I_ILG interrupt signal to one of the CPU interrupts.">,
    ], "PMS_DMA_RX_I_ILG interrupt configuration register">,
    Register<"PRO_PMS_DMA_TX_I_ILG_INTR_MAP", 0x148, 32, [
      Field<"PRO_PMS_DMA_TX_I_ILG_INTR_MAP", 0, 5, ReadWrite, "This register is used to map PMS_DMA_TX_I_ILG interrupt signal to one of the CPU interrupts.">,
    ], "PMS_DMA_TX_I_ILG interrupt configuration register">,
    Register<"PRO_SPI_MEM_REJECT_INTR_MAP", 0x14c, 32, [
      Field<"PRO_SPI_MEM_REJECT_INTR_MAP", 0, 5, ReadWrite, "This register is used to map SPI_MEM_REJECT_INTR interrupt signal to one of the CPU interrupts.">,
    ], "SPI_MEM_REJECT_INTR interrupt configuration register">,
    Register<"PRO_DMA_COPY_INTR_MAP", 0x150, 32, [
      Field<"PRO_DMA_COPY_INTR_MAP", 0, 5, ReadWrite, "This register is used to map DMA_COPY_INTR interrupt signal to one of the CPU interrupts.">,
    ], "DMA_COPY_INTR interrupt configuration register">,
    Register<"PRO_SPI4_DMA_INT_MAP", 0x154, 32, [
      Field<"PRO_SPI4_DMA_INT_MAP", 0, 5, ReadWrite, "This register is used to map SPI4_DMA_INT interrupt signal to one of the CPU interrupts.">,
    ], "SPI4_DMA_INT interrupt configuration register">,
    Register<"PRO_SPI_INTR_4_MAP", 0x158, 32, [
      Field<"PRO_SPI_INTR_4_MAP", 0, 5, ReadWrite, "This register is used to map SPI_INTR_4 interrupt signal to one of the CPU interrupts.">,
    ], "SPI_INTR_4 interrupt configuration register">,
    Register<"PRO_DCACHE_PRELOAD_INT_MAP", 0x15c, 32, [
      Field<"PRO_DCACHE_PRELOAD_INT_MAP", 0, 5, ReadWrite, "This register is used to map DCACHE_PRELOAD_INT interrupt signal to one of the CPU interrupts.">,
    ], "DCACHE_PRELOAD_INT interrupt configuration register">,
    Register<"PRO_ICACHE_PRELOAD_INT_MAP", 0x160, 32, [
      Field<"PRO_ICACHE_PRELOAD_INT_MAP", 0, 5, ReadWrite, "This register is used to map ICACHE_PRELOAD_INT interrupt signal to one of the CPU interrupts.">,
    ], "ICACHE_PRELOAD_INT interrupt configuration register">,
    Register<"PRO_APB_ADC_INT_MAP", 0x164, 32, [
      Field<"PRO_APB_ADC_INT_MAP", 0, 5, ReadWrite, "This register is used to map APB_ADC_INT interrupt signal to one of the CPU interrupts.">,
    ], "APB_ADC_INT interrupt configuration register">,
    Register<"PRO_CRYPTO_DMA_INT_MAP", 0x168, 32, [
      Field<"PRO_CRYPTO_DMA_INT_MAP", 0, 5, ReadWrite, "This register is used to map CRYPTO_DMA_INT interrupt signal to one of the CPU interrupts.">,
    ], "CRYPTO_DMA_INT interrupt configuration register">,
    Register<"PRO_CPU_PERI_ERROR_INT_MAP", 0x16c, 32, [
      Field<"PRO_CPU_PERI_ERROR_INT_MAP", 0, 5, ReadWrite, "This register is used to map CPU_PERI_ERROR_INT interrupt signal to one of the CPU interrupts.">,
    ], "CPU_PERI_ERROR_INT interrupt configuration register">,
    Register<"PRO_APB_PERI_ERROR_INT_MAP", 0x170, 32, [
      Field<"PRO_APB_PERI_ERROR_INT_MAP", 0, 5, ReadWrite, "This register is used to map APB_PERI_ERROR_INT interrupt signal to one of the CPU interrupts.">,
    ], "APB_PERI_ERROR_INT interrupt configuration register">,
    Register<"PRO_DCACHE_SYNC_INT_MAP", 0x174, 32, [
      Field<"PRO_DCACHE_SYNC_INT_MAP", 0, 5, ReadWrite, "This register is used to map DCACHE_SYNC_INT interrupt signal to one of the CPU interrupts.">,
    ], "DCACHE_SYNC_INT interrupt configuration register">,
    Register<"PRO_ICACHE_SYNC_INT_MAP", 0x178, 32, [
      Field<"PRO_ICACHE_SYNC_INT_MAP", 0, 5, ReadWrite, "This register is used to map ICACHE_SYNC_INT interrupt signal to one of the CPU interrupts.">,
    ], "ICACHE_SYNC_INT interrupt configuration register">,
    Register<"PRO_INTR_STATUS_0", 0x17c, 32, [
      Field<"PRO_INTR_STATUS_0", 0, 32, Read, "This register stores the status of the first 32 input interrupt sources.">,
    ], "Interrupt status register 0">,
    Register<"PRO_INTR_STATUS_1", 0x180, 32, [
      Field<"PRO_INTR_STATUS_1", 0, 32, Read, "This register stores the status of the second 32 input interrupt sources.">,
    ], "Interrupt status register 1">,
    Register<"PRO_INTR_STATUS_2", 0x184, 32, [
      Field<"PRO_INTR_STATUS_2", 0, 32, Read, "This register stores the status of the last 31 input interrupt sources.">,
    ], "Interrupt status register 2">,
    Register<"CLOCK_GATE", 0x188, 32, [
      Field<"CLK_EN", 0, 1, ReadWrite, "This bit is used to enable or disable the clock of interrupt matrix. 1: enable the clock. 0: disable the clock.">,
      Field<"PRO_NMI_MASK_HW", 1, 1, ReadWrite, "This bit is used to disable all NMI interrupt signals to CPU.">,
    ], "NMI interrupt signals mask register">,
    Register<"REG_DATE", 0xffc, 32, [
      Field<"INTERRUPT_REG_DATE", 0, 28, ReadWrite, "This is the version register.">,
    ], "Version control register">,
  ];
}

class INTERRUPT_CORE0Instance<string Name, int Base> : PeripheralInstance<Name, Base, INTERRUPT_CORE0Peripheral>;
def INTERRUPT_CORE0 : INTERRUPT_CORE0Instance<"INTERRUPT_CORE0", 0x3f4c2000>;

#endif // _PERIPHERALS_INTERRUPT_CORE0_TD
