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
    .word WifiBbHandler
    .word BtMacHandler
    .word BtBbHandler
    .word BtBbNmiHandler
    .word RwbtHandler
    .word RwbleHandler
    .word RwbtNmiHandler
    .word RwbleNmiHandler
    .word Slc0Handler
    .word Slc1Handler
    .word Uhci0Handler
    .word Uhci1Handler
    .word Tg0T0LevelHandler
    .word Tg0T1LevelHandler
    .word Tg0WdtLevelHandler
    .word Tg0LactLevelHandler
    .word Tg1T0LevelHandler
    .word Tg1T1LevelHandler
    .word Tg1WdtLevelHandler
    .word Tg1LactLevelHandler
    .word GpioHandler
    .word GpioNmiHandler
    .word FromCpuIntr0Handler
    .word FromCpuIntr1Handler
    .word FromCpuIntr2Handler
    .word FromCpuIntr3Handler
    .word Spi0Handler
    .word Spi1Handler
    .word Spi2Handler
    .word Spi3Handler
    .word I2s0Handler
    .word I2s1Handler
    .word Uart0Handler
    .word Uart1Handler
    .word Uart2Handler
    .word SdioHostHandler
    .word EthMacHandler
    .word Pwm0Handler
    .word Pwm1Handler
    .word DefaultInterruptHandler
    .word DefaultInterruptHandler
    .word LedcHandler
    .word EfuseHandler
    .word TwaiHandler
    .word RtcCoreHandler
    .word RmtHandler
    .word PcntHandler
    .word I2cExt0Handler
    .word I2cExt1Handler
    .word RsaHandler
    .word Spi1DmaHandler
    .word Spi2DmaHandler
    .word Spi3DmaHandler
    .word WdtHandler
    .word Timer1Handler
    .word Timer2Handler
    .word Tg0T0EdgeHandler
    .word Tg0T1EdgeHandler
    .word Tg0WdtEdgeHandler
    .word Tg0LactEdgeHandler
    .word Tg1T0EdgeHandler
    .word Tg1T1EdgeHandler
    .word Tg1WdtEdgeHandler
    .word Tg1LactEdgeHandler
    .word MmuIaHandler
    .word MpuIaHandler
    .word CacheIaHandler

.global  __irq_table_size
.set     __irq_table_size, 69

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
    movi   a3, 69
    bgeu   a2, a3, 1f
    l32r   a3, .Lirq_table
    addx4  a3, a2, a3
    l32i   a8, a3, 0
    callx8 a8
1:  retw
.size lx_dispatch_interrupt, .-lx_dispatch_interrupt

    IRQ WifiMacHandler      // WIFI_MAC
    IRQ WifiMacNmiHandler   // WIFI_MAC_NMI
    IRQ WifiBbHandler       // WIFI_BB
    IRQ BtMacHandler        // BT_MAC
    IRQ BtBbHandler         // BT_BB
    IRQ BtBbNmiHandler      // BT_BB_NMI
    IRQ RwbtHandler         // RWBT
    IRQ RwbleHandler        // RWBLE
    IRQ RwbtNmiHandler      // RWBT_NMI
    IRQ RwbleNmiHandler     // RWBLE_NMI
    IRQ Slc0Handler         // SLC0
    IRQ Slc1Handler         // SLC1
    IRQ Uhci0Handler        // UHCI0
    IRQ Uhci1Handler        // UHCI1
    IRQ Tg0T0LevelHandler   // TG0_T0_LEVEL
    IRQ Tg0T1LevelHandler   // TG0_T1_LEVEL
    IRQ Tg0WdtLevelHandler  // TG0_WDT_LEVEL
    IRQ Tg0LactLevelHandler // TG0_LACT_LEVEL
    IRQ Tg1T0LevelHandler   // TG1_T0_LEVEL
    IRQ Tg1T1LevelHandler   // TG1_T1_LEVEL
    IRQ Tg1WdtLevelHandler  // TG1_WDT_LEVEL
    IRQ Tg1LactLevelHandler // TG1_LACT_LEVEL
    IRQ GpioHandler         // GPIO
    IRQ GpioNmiHandler      // GPIO_NMI
    IRQ FromCpuIntr0Handler // FROM_CPU_INTR0
    IRQ FromCpuIntr1Handler // FROM_CPU_INTR1
    IRQ FromCpuIntr2Handler // FROM_CPU_INTR2
    IRQ FromCpuIntr3Handler // FROM_CPU_INTR3
    IRQ Spi0Handler         // SPI0
    IRQ Spi1Handler         // SPI1
    IRQ Spi2Handler         // SPI2
    IRQ Spi3Handler         // SPI3
    IRQ I2s0Handler         // I2S0
    IRQ I2s1Handler         // I2S1
    IRQ Uart0Handler        // UART0
    IRQ Uart1Handler        // UART1
    IRQ Uart2Handler        // UART2
    IRQ SdioHostHandler     // SDIO_HOST
    IRQ EthMacHandler       // ETH_MAC
    IRQ Pwm0Handler         // PWM0
    IRQ Pwm1Handler         // PWM1
    IRQ LedcHandler         // LEDC
    IRQ EfuseHandler        // EFUSE
    IRQ TwaiHandler         // TWAI
    IRQ RtcCoreHandler      // RTC_CORE
    IRQ RmtHandler          // RMT
    IRQ PcntHandler         // PCNT
    IRQ I2cExt0Handler      // I2C_EXT0
    IRQ I2cExt1Handler      // I2C_EXT1
    IRQ RsaHandler          // RSA
    IRQ Spi1DmaHandler      // SPI1_DMA
    IRQ Spi2DmaHandler      // SPI2_DMA
    IRQ Spi3DmaHandler      // SPI3_DMA
    IRQ WdtHandler          // WDT
    IRQ Timer1Handler       // TIMER1
    IRQ Timer2Handler       // TIMER2
    IRQ Tg0T0EdgeHandler    // TG0_T0_EDGE
    IRQ Tg0T1EdgeHandler    // TG0_T1_EDGE
    IRQ Tg0WdtEdgeHandler   // TG0_WDT_EDGE
    IRQ Tg0LactEdgeHandler  // TG0_LACT_EDGE
    IRQ Tg1T0EdgeHandler    // TG1_T0_EDGE
    IRQ Tg1T1EdgeHandler    // TG1_T1_EDGE
    IRQ Tg1WdtEdgeHandler   // TG1_WDT_EDGE
    IRQ Tg1LactEdgeHandler  // TG1_LACT_EDGE
    IRQ MmuIaHandler        // MMU_IA
    IRQ MpuIaHandler        // MPU_IA
    IRQ CacheIaHandler      // CACHE_IA
