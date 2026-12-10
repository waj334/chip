//go:build xtensa

// Handlers are ordinary windowed-ABI functions.
.section .text.DefaultInterruptHandler, "ax", @progbits
.global  DefaultInterruptHandler
.type    DefaultInterruptHandler, @function
.balign  4
DefaultInterruptHandler:
    entry a1, 32
    retw
.size DefaultInterruptHandler, .-DefaultInterruptHandler

.macro IRQ handler
    .weak  \handler
    .set   \handler, DefaultInterruptHandler
.endm

.section .rodata.__irq_table, "a", @progbits
.balign  4
.global  __irq_table
__irq_table:
    .word WifiMacHandler
    .word WifiMacNmiHandler
    .word WifiPwrHandler
    .word WifiBbHandler
    .word BtMacHandler
    .word BtBbHandler
    .word BtBbNmiHandler
    .word RwbtHandler
    .word RwbleHandler
    .word RwbtNmiHandler
    .word RwbleNmiHandler
    .word I2cMasterHandler
    .word Slc0Handler
    .word Slc1Handler
    .word Uhci0Handler
    .word Uhci1Handler
    .word GpioHandler
    .word GpioNmiHandler
    .word GpioAppHandler
    .word GpioAppNmiHandler
    .word Spi1Handler
    .word Spi2Handler
    .word Spi3Handler
    .word Spi4Handler
    .word LcdCamHandler
    .word I2s0Handler
    .word I2s1Handler
    .word Uart0Handler
    .word Uart1Handler
    .word Uart2Handler
    .word SdioHostHandler
    .word Mcpwm0Handler
    .word Mcpwm1Handler
    .word Pwm2Handler
    .word Pwm3Handler
    .word LedcHandler
    .word EfuseHandler
    .word Twai0Handler
    .word UsbHandler
    .word RtcCoreHandler
    .word RmtHandler
    .word PcntHandler
    .word I2cExt0Handler
    .word I2cExt1Handler
    .word Spi2DmaHandler
    .word Spi3DmaHandler
    .word Spi4DmaHandler
    .word WdtHandler
    .word Timer1Handler
    .word Timer2Handler
    .word Tg0T0LevelHandler
    .word Tg0T1LevelHandler
    .word Tg0WdtLevelHandler
    .word Tg1T0LevelHandler
    .word Tg1T1LevelHandler
    .word Tg1WdtLevelHandler
    .word CacheIaHandler
    .word SystimerTarget0Handler
    .word SystimerTarget1Handler
    .word SystimerTarget2Handler
    .word SpiMemRejectCacheHandler
    .word DcachePreload0Handler
    .word IcachePreload0Handler
    .word DcacheSync0Handler
    .word IcacheSync0Handler
    .word ApbAdcHandler
    .word DmaInCh0Handler
    .word DmaInCh1Handler
    .word DmaInCh2Handler
    .word DmaInCh3Handler
    .word DmaInCh4Handler
    .word DmaOutCh0Handler
    .word DmaOutCh1Handler
    .word DmaOutCh2Handler
    .word DmaOutCh3Handler
    .word DmaOutCh4Handler
    .word RsaHandler
    .word AesHandler
    .word ShaHandler
    .word FromCpuIntr0Handler
    .word FromCpuIntr1Handler
    .word FromCpuIntr2Handler
    .word FromCpuIntr3Handler
    .word AssistDebugHandler
    .word DmaApbperiPmsHandler
    .word Core0Iram0PmsHandler
    .word Core0Dram0PmsHandler
    .word Core0PifPmsHandler
    .word Core0PifPmsSizeHandler
    .word Core1Iram0PmsHandler
    .word Core1Dram0PmsHandler
    .word Core1PifPmsHandler
    .word Core1PifPmsSizeHandler
    .word BackupPmsViolateHandler
    .word CacheCore0AcsHandler
    .word CacheCore1AcsHandler
    .word UsbDeviceHandler
    .word PeriBackupHandler
    .word DmaExtmemRejectHandler

.global  __irq_table_size
.set     __irq_table_size, 99

// lx_dispatch_interrupt(line uint32) calls __irq_table[line], ignoring
// lines past the table.
.section .text.lx_dispatch_interrupt, "ax", @progbits
.literal_position
.literal .Lirq_table, __irq_table
.global  lx_dispatch_interrupt
.type    lx_dispatch_interrupt, @function
.balign  4
lx_dispatch_interrupt:
    entry  a1, 32
    movi   a3, 99
    bgeu   a2, a3, 1f
    l32r   a3, .Lirq_table
    addx4  a3, a2, a3
    l32i   a8, a3, 0
    callx8 a8
1:  retw
.size lx_dispatch_interrupt, .-lx_dispatch_interrupt

    IRQ WifiMacHandler           // WIFI_MAC
    IRQ WifiMacNmiHandler        // WIFI_MAC_NMI
    IRQ WifiPwrHandler           // WIFI_PWR
    IRQ WifiBbHandler            // WIFI_BB
    IRQ BtMacHandler             // BT_MAC
    IRQ BtBbHandler              // BT_BB
    IRQ BtBbNmiHandler           // BT_BB_NMI
    IRQ RwbtHandler              // RWBT
    IRQ RwbleHandler             // RWBLE
    IRQ RwbtNmiHandler           // RWBT_NMI
    IRQ RwbleNmiHandler          // RWBLE_NMI
    IRQ I2cMasterHandler         // I2C_MASTER
    IRQ Slc0Handler              // SLC0
    IRQ Slc1Handler              // SLC1
    IRQ Uhci0Handler             // UHCI0
    IRQ Uhci1Handler             // UHCI1
    IRQ GpioHandler              // GPIO
    IRQ GpioNmiHandler           // GPIO_NMI
    IRQ GpioAppHandler           // GPIO_APP
    IRQ GpioAppNmiHandler        // GPIO_APP_NMI
    IRQ Spi1Handler              // SPI1
    IRQ Spi2Handler              // SPI2
    IRQ Spi3Handler              // SPI3
    IRQ Spi4Handler              // SPI4
    IRQ LcdCamHandler            // LCD_CAM
    IRQ I2s0Handler              // I2S0
    IRQ I2s1Handler              // I2S1
    IRQ Uart0Handler             // UART0
    IRQ Uart1Handler             // UART1
    IRQ Uart2Handler             // UART2
    IRQ SdioHostHandler          // SDIO_HOST
    IRQ Mcpwm0Handler            // MCPWM0
    IRQ Mcpwm1Handler            // MCPWM1
    IRQ Pwm2Handler              // PWM2
    IRQ Pwm3Handler              // PWM3
    IRQ LedcHandler              // LEDC
    IRQ EfuseHandler             // EFUSE
    IRQ Twai0Handler             // TWAI0
    IRQ UsbHandler               // USB
    IRQ RtcCoreHandler           // RTC_CORE
    IRQ RmtHandler               // RMT
    IRQ PcntHandler              // PCNT
    IRQ I2cExt0Handler           // I2C_EXT0
    IRQ I2cExt1Handler           // I2C_EXT1
    IRQ Spi2DmaHandler           // SPI2_DMA
    IRQ Spi3DmaHandler           // SPI3_DMA
    IRQ Spi4DmaHandler           // SPI4_DMA
    IRQ WdtHandler               // WDT
    IRQ Timer1Handler            // TIMER1
    IRQ Timer2Handler            // TIMER2
    IRQ Tg0T0LevelHandler        // TG0_T0_LEVEL
    IRQ Tg0T1LevelHandler        // TG0_T1_LEVEL
    IRQ Tg0WdtLevelHandler       // TG0_WDT_LEVEL
    IRQ Tg1T0LevelHandler        // TG1_T0_LEVEL
    IRQ Tg1T1LevelHandler        // TG1_T1_LEVEL
    IRQ Tg1WdtLevelHandler       // TG1_WDT_LEVEL
    IRQ CacheIaHandler           // CACHE_IA
    IRQ SystimerTarget0Handler   // SYSTIMER_TARGET0
    IRQ SystimerTarget1Handler   // SYSTIMER_TARGET1
    IRQ SystimerTarget2Handler   // SYSTIMER_TARGET2
    IRQ SpiMemRejectCacheHandler // SPI_MEM_REJECT_CACHE
    IRQ DcachePreload0Handler    // DCACHE_PRELOAD0
    IRQ IcachePreload0Handler    // ICACHE_PRELOAD0
    IRQ DcacheSync0Handler       // DCACHE_SYNC0
    IRQ IcacheSync0Handler       // ICACHE_SYNC0
    IRQ ApbAdcHandler            // APB_ADC
    IRQ DmaInCh0Handler          // DMA_IN_CH0
    IRQ DmaInCh1Handler          // DMA_IN_CH1
    IRQ DmaInCh2Handler          // DMA_IN_CH2
    IRQ DmaInCh3Handler          // DMA_IN_CH3
    IRQ DmaInCh4Handler          // DMA_IN_CH4
    IRQ DmaOutCh0Handler         // DMA_OUT_CH0
    IRQ DmaOutCh1Handler         // DMA_OUT_CH1
    IRQ DmaOutCh2Handler         // DMA_OUT_CH2
    IRQ DmaOutCh3Handler         // DMA_OUT_CH3
    IRQ DmaOutCh4Handler         // DMA_OUT_CH4
    IRQ RsaHandler               // RSA
    IRQ AesHandler               // AES
    IRQ ShaHandler               // SHA
    IRQ FromCpuIntr0Handler      // FROM_CPU_INTR0
    IRQ FromCpuIntr1Handler      // FROM_CPU_INTR1
    IRQ FromCpuIntr2Handler      // FROM_CPU_INTR2
    IRQ FromCpuIntr3Handler      // FROM_CPU_INTR3
    IRQ AssistDebugHandler       // ASSIST_DEBUG
    IRQ DmaApbperiPmsHandler     // DMA_APBPERI_PMS
    IRQ Core0Iram0PmsHandler     // CORE0_IRAM0_PMS
    IRQ Core0Dram0PmsHandler     // CORE0_DRAM0_PMS
    IRQ Core0PifPmsHandler       // CORE0_PIF_PMS
    IRQ Core0PifPmsSizeHandler   // CORE0_PIF_PMS_SIZE
    IRQ Core1Iram0PmsHandler     // CORE1_IRAM0_PMS
    IRQ Core1Dram0PmsHandler     // CORE1_DRAM0_PMS
    IRQ Core1PifPmsHandler       // CORE1_PIF_PMS
    IRQ Core1PifPmsSizeHandler   // CORE1_PIF_PMS_SIZE
    IRQ BackupPmsViolateHandler  // BACKUP_PMS_VIOLATE
    IRQ CacheCore0AcsHandler     // CACHE_CORE0_ACS
    IRQ CacheCore1AcsHandler     // CACHE_CORE1_ACS
    IRQ UsbDeviceHandler         // USB_DEVICE
    IRQ PeriBackupHandler        // PERI_BACKUP
    IRQ DmaExtmemRejectHandler   // DMA_EXTMEM_REJECT
