//go:build riscv

.section .text.DefaultInterruptHandler, "ax", @progbits
.global  DefaultInterruptHandler
.type    DefaultInterruptHandler, @function
DefaultInterruptHandler:
    ret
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
    .word ApbCtrlHandler
    .word Uhci0Handler
    .word GpioHandler
    .word GpioNmiHandler
    .word Spi1Handler
    .word Spi2Handler
    .word I2s0Handler
    .word Uart0Handler
    .word Uart1Handler
    .word LedcHandler
    .word EfuseHandler
    .word Twai0Handler
    .word UsbDeviceHandler
    .word RtcCoreHandler
    .word RmtHandler
    .word I2cExt0Handler
    .word Timer1Handler
    .word Timer2Handler
    .word Tg0T0LevelHandler
    .word Tg0WdtLevelHandler
    .word Tg1T0LevelHandler
    .word Tg1WdtLevelHandler
    .word CacheIaHandler
    .word SystimerTarget0Handler
    .word SystimerTarget1Handler
    .word SystimerTarget2Handler
    .word SpiMemRejectCacheHandler
    .word IcachePreload0Handler
    .word IcacheSync0Handler
    .word ApbAdcHandler
    .word DmaCh0Handler
    .word DmaCh1Handler
    .word DmaCh2Handler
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
    .word BakPmsViolateHandler
    .word CacheCore0AcsHandler

.global  __irq_table_size
.set     __irq_table_size, 62

// rv32_dispatch_interrupt(line uint32) calls __irq_table[line], ignoring
// lines past the table.
.section .text.rv32_dispatch_interrupt, "ax", @progbits
.global  rv32_dispatch_interrupt
.type    rv32_dispatch_interrupt, @function
rv32_dispatch_interrupt:
    li   t0, 62
    bgeu a0, t0, 1f
    la   t1, __irq_table
    slli a0, a0, 2
    add  t1, t1, a0
    lw   t1, 0(t1)
    jr   t1
1:  ret
.size rv32_dispatch_interrupt, .-rv32_dispatch_interrupt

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
    IRQ ApbCtrlHandler           // APB_CTRL
    IRQ Uhci0Handler             // UHCI0
    IRQ GpioHandler              // GPIO
    IRQ GpioNmiHandler           // GPIO_NMI
    IRQ Spi1Handler              // SPI1
    IRQ Spi2Handler              // SPI2
    IRQ I2s0Handler              // I2S0
    IRQ Uart0Handler             // UART0
    IRQ Uart1Handler             // UART1
    IRQ LedcHandler              // LEDC
    IRQ EfuseHandler             // EFUSE
    IRQ Twai0Handler             // TWAI0
    IRQ UsbDeviceHandler         // USB_DEVICE
    IRQ RtcCoreHandler           // RTC_CORE
    IRQ RmtHandler               // RMT
    IRQ I2cExt0Handler           // I2C_EXT0
    IRQ Timer1Handler            // TIMER1
    IRQ Timer2Handler            // TIMER2
    IRQ Tg0T0LevelHandler        // TG0_T0_LEVEL
    IRQ Tg0WdtLevelHandler       // TG0_WDT_LEVEL
    IRQ Tg1T0LevelHandler        // TG1_T0_LEVEL
    IRQ Tg1WdtLevelHandler       // TG1_WDT_LEVEL
    IRQ CacheIaHandler           // CACHE_IA
    IRQ SystimerTarget0Handler   // SYSTIMER_TARGET0
    IRQ SystimerTarget1Handler   // SYSTIMER_TARGET1
    IRQ SystimerTarget2Handler   // SYSTIMER_TARGET2
    IRQ SpiMemRejectCacheHandler // SPI_MEM_REJECT_CACHE
    IRQ IcachePreload0Handler    // ICACHE_PRELOAD0
    IRQ IcacheSync0Handler       // ICACHE_SYNC0
    IRQ ApbAdcHandler            // APB_ADC
    IRQ DmaCh0Handler            // DMA_CH0
    IRQ DmaCh1Handler            // DMA_CH1
    IRQ DmaCh2Handler            // DMA_CH2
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
    IRQ BakPmsViolateHandler     // BAK_PMS_VIOLATE
    IRQ CacheCore0AcsHandler     // CACHE_CORE0_ACS
