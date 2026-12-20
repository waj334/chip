//go:build arm && !riscv && !xtensa

.syntax unified
.thumb

.section .text.DefaultHandler
.global  DefaultHandler
.type    DefaultHandler, %function
.thumb_func
DefaultHandler:
    wfe
    b    DefaultHandler
.size DefaultHandler, .-DefaultHandler

.macro IRQ handler
    .weak  \handler
    .set   \handler, DefaultHandler
.endm

.section .isr_vector, "a", %progbits
.balign  1024
.global  __isr_vector
__isr_vector:
    .long __stack
    .long ResetHandler
    .long NmiHandler
    .long HardfaultHandler
    .long MemoryManageHandler
    .long BusFaultHandler
    .long UsageFaultHandler
    .long 0
    .long 0
    .long 0
    .long 0
    .long SvCallHandler
    .long DebugMonitorHandler
    .long 0
    .long PendSvHandler
    .long SysTickHandler
    .long PmHandler
    .long MclkHandler
    .long OscctrlXosc0Handler
    .long OscctrlXosc1Handler
    .long OscctrlDfllHandler
    .long OscctrlDpll0Handler
    .long OscctrlDpll1Handler
    .long Osc32kctrlHandler
    .long SupcOtherHandler
    .long SupcBoddetHandler
    .long WdtHandler
    .long RtcHandler
    .long EicExtint0Handler
    .long EicExtint1Handler
    .long EicExtint2Handler
    .long EicExtint3Handler
    .long EicExtint4Handler
    .long EicExtint5Handler
    .long EicExtint6Handler
    .long EicExtint7Handler
    .long EicExtint8Handler
    .long EicExtint9Handler
    .long EicExtint10Handler
    .long EicExtint11Handler
    .long EicExtint12Handler
    .long EicExtint13Handler
    .long EicExtint14Handler
    .long EicExtint15Handler
    .long FreqmHandler
    .long Nvmctrl0Handler
    .long Nvmctrl1Handler
    .long Dmac0Handler
    .long Dmac1Handler
    .long Dmac2Handler
    .long Dmac3Handler
    .long DmacOtherHandler
    .long Evsys0Handler
    .long Evsys1Handler
    .long Evsys2Handler
    .long Evsys3Handler
    .long EvsysOtherHandler
    .long PacHandler
    .long 0
    .long 0
    .long 0
    .long RameccHandler
    .long Sercom00Handler
    .long Sercom01Handler
    .long Sercom02Handler
    .long Sercom0OtherHandler
    .long Sercom10Handler
    .long Sercom11Handler
    .long Sercom12Handler
    .long Sercom1OtherHandler
    .long Sercom20Handler
    .long Sercom21Handler
    .long Sercom22Handler
    .long Sercom2OtherHandler
    .long Sercom30Handler
    .long Sercom31Handler
    .long Sercom32Handler
    .long Sercom3OtherHandler
    .long Sercom40Handler
    .long Sercom41Handler
    .long Sercom42Handler
    .long Sercom4OtherHandler
    .long Sercom50Handler
    .long Sercom51Handler
    .long Sercom52Handler
    .long Sercom5OtherHandler
    .long Sercom60Handler
    .long Sercom61Handler
    .long Sercom62Handler
    .long Sercom6OtherHandler
    .long Sercom70Handler
    .long Sercom71Handler
    .long Sercom72Handler
    .long Sercom7OtherHandler
    .long Can0Handler
    .long Can1Handler
    .long UsbOtherHandler
    .long UsbSofHsofHandler
    .long UsbTrcpt0Handler
    .long UsbTrcpt1Handler
    .long GmacHandler
    .long Tcc0OtherHandler
    .long Tcc0Mc0Handler
    .long Tcc0Mc1Handler
    .long Tcc0Mc2Handler
    .long Tcc0Mc3Handler
    .long Tcc0Mc4Handler
    .long Tcc0Mc5Handler
    .long Tcc1OtherHandler
    .long Tcc1Mc0Handler
    .long Tcc1Mc1Handler
    .long Tcc1Mc2Handler
    .long Tcc1Mc3Handler
    .long Tcc2OtherHandler
    .long Tcc2Mc0Handler
    .long Tcc2Mc1Handler
    .long Tcc2Mc2Handler
    .long Tcc3OtherHandler
    .long Tcc3Mc0Handler
    .long Tcc3Mc1Handler
    .long Tcc4OtherHandler
    .long Tcc4Mc0Handler
    .long Tcc4Mc1Handler
    .long Tc0Handler
    .long Tc1Handler
    .long Tc2Handler
    .long Tc3Handler
    .long Tc4Handler
    .long Tc5Handler
    .long Tc6Handler
    .long Tc7Handler
    .long PdecOtherHandler
    .long PdecMc0Handler
    .long PdecMc1Handler
    .long Adc0OtherHandler
    .long Adc0ResrdyHandler
    .long Adc1OtherHandler
    .long Adc1ResrdyHandler
    .long AcHandler
    .long DacOtherHandler
    .long DacEmpty0Handler
    .long DacEmpty1Handler
    .long DacResrdy0Handler
    .long DacResrdy1Handler
    .long I2sHandler
    .long PccHandler
    .long AesHandler
    .long TrngHandler
    .long IcmHandler
    .long PukccHandler
    .long QspiHandler
    .long Sdhc0Handler
    .long Sdhc1Handler

    IRQ ResetHandler             // Reset Vector, invoked on Power up and warm reset.
    IRQ NmiHandler               // Non maskable Interrupt, cannot be stopped or preempted.
    IRQ HardfaultHandler         // Hard Fault, all classes of Fault.
    IRQ MemoryManageHandler      // Memory Management, MPU mismatch, including Access Violation and No Match.
    IRQ BusFaultHandler          // Bus Fault, Pre-Fetch-, Memory Access Fault, other address/memory related Fault.
    IRQ UsageFaultHandler        // Usage Fault, i.e. Undef Instruction, Illegal State Transition
    IRQ SvCallHandler            // System Service Call via SVC instruction.
    IRQ DebugMonitorHandler      // Debug Monitor.
    IRQ PendSvHandler            // Pendable request for system service.
    IRQ SysTickHandler           // System Tick Timer.
    IRQ PmHandler                // Power Manager
    IRQ MclkHandler              // Main Clock
    IRQ OscctrlXosc0Handler      // External Oscillator 0
    IRQ OscctrlXosc1Handler      // External Oscillator 1
    IRQ OscctrlDfllHandler       // Digital Frequency Locked Loop
    IRQ OscctrlDpll0Handler      // Digital Phase Locked Loop 0
    IRQ OscctrlDpll1Handler      // Digital Phase Locked Loop 1
    IRQ Osc32kctrlHandler        // 32Khz Oscillator Controller
    IRQ SupcOtherHandler         // Suppyly controller
    IRQ SupcBoddetHandler        // Brown Out Detection
    IRQ WdtHandler               // Watch Dog Timer
    IRQ RtcHandler               // Real Time Counter
    IRQ EicExtint0Handler        // EIC Channel 0
    IRQ EicExtint1Handler        // EIC Channel 1
    IRQ EicExtint2Handler        // EIC Channel 2
    IRQ EicExtint3Handler        // EIC Channel 3
    IRQ EicExtint4Handler        // EIC Channel 4
    IRQ EicExtint5Handler        // EIC Channel 5
    IRQ EicExtint6Handler        // EIC Channel 6
    IRQ EicExtint7Handler        // EIC Channel 7
    IRQ EicExtint8Handler        // EIC Channel 8
    IRQ EicExtint9Handler        // EIC Channel 9
    IRQ EicExtint10Handler       // EIC Channel 10
    IRQ EicExtint11Handler       // EIC Channel 11
    IRQ EicExtint12Handler       // EIC Channel 12
    IRQ EicExtint13Handler       // EIC Channel 13
    IRQ EicExtint14Handler       // EIC Channel 14
    IRQ EicExtint15Handler       // EIC Channel 15
    IRQ FreqmHandler             // Frequency Meter
    IRQ Nvmctrl0Handler          // Non-Volatile Memory Controller
    IRQ Nvmctrl1Handler          // NVMCTRL SmartEEPROM Interrupts
    IRQ Dmac0Handler             // DMA Channel 0
    IRQ Dmac1Handler             // DMA Channel 1
    IRQ Dmac2Handler             // DMA Channel 2
    IRQ Dmac3Handler             // DMA Channel 3
    IRQ DmacOtherHandler         // DMA Channel 4..X
    IRQ Evsys0Handler            // Event System Channel 0
    IRQ Evsys1Handler            // Event System Channel 1
    IRQ Evsys2Handler            // Event System Channel 2
    IRQ Evsys3Handler            // Event System Channel 3
    IRQ EvsysOtherHandler        // Event System Channel 4..X
    IRQ PacHandler               // Peripheral Access Controller
    IRQ RameccHandler            // RAM Error Correction Code
    IRQ Sercom00Handler          // Serial Communication Interface 0
    IRQ Sercom01Handler          // Serial Communication Interface 0
    IRQ Sercom02Handler          // Serial Communication Interface 0
    IRQ Sercom0OtherHandler      // Serial Communication Interface 0
    IRQ Sercom10Handler          // Serial Communication Interface 1
    IRQ Sercom11Handler          // Serial Communication Interface 1
    IRQ Sercom12Handler          // Serial Communication Interface 1
    IRQ Sercom1OtherHandler      // Serial Communication Interface 1
    IRQ Sercom20Handler          // Serial Communication Interface 2
    IRQ Sercom21Handler          // Serial Communication Interface 2
    IRQ Sercom22Handler          // Serial Communication Interface 2
    IRQ Sercom2OtherHandler      // Serial Communication Interface 2
    IRQ Sercom30Handler          // Serial Communication Interface 3
    IRQ Sercom31Handler          // Serial Communication Interface 3
    IRQ Sercom32Handler          // Serial Communication Interface 3
    IRQ Sercom3OtherHandler      // Serial Communication Interface 3
    IRQ Sercom40Handler          // Serial Communication Interface 4
    IRQ Sercom41Handler          // Serial Communication Interface 4
    IRQ Sercom42Handler          // Serial Communication Interface 4
    IRQ Sercom4OtherHandler      // Serial Communication Interface 4
    IRQ Sercom50Handler          // Serial Communication Interface 5
    IRQ Sercom51Handler          // Serial Communication Interface 5
    IRQ Sercom52Handler          // Serial Communication Interface 5
    IRQ Sercom5OtherHandler      // Serial Communication Interface 5
    IRQ Sercom60Handler          // Serial Communication Interface 6
    IRQ Sercom61Handler          // Serial Communication Interface 6
    IRQ Sercom62Handler          // Serial Communication Interface 6
    IRQ Sercom6OtherHandler      // Serial Communication Interface 6
    IRQ Sercom70Handler          // Serial Communication Interface 7
    IRQ Sercom71Handler          // Serial Communication Interface 7
    IRQ Sercom72Handler          // Serial Communication Interface 7
    IRQ Sercom7OtherHandler      // Serial Communication Interface 7
    IRQ Can0Handler              // Controller Area Network 0
    IRQ Can1Handler              // Controller Area Network 1
    IRQ UsbOtherHandler          // Universal Serial Bus
    IRQ UsbSofHsofHandler        // USB Start of Frame
    IRQ UsbTrcpt0Handler         // USB Transfer Complete 0
    IRQ UsbTrcpt1Handler         // USB Transfer Complete 1
    IRQ GmacHandler              // Ethernet MAC
    IRQ Tcc0OtherHandler         // Timer Counter Control 0
    IRQ Tcc0Mc0Handler           // TCC Match/Compare 0
    IRQ Tcc0Mc1Handler           // TCC Match/Compare 1
    IRQ Tcc0Mc2Handler           // TCC Match/Compare 2
    IRQ Tcc0Mc3Handler           // TCC Match/Compare 3
    IRQ Tcc0Mc4Handler           // TCC Match/Compare 4
    IRQ Tcc0Mc5Handler           // TCC Match/Compare 5
    IRQ Tcc1OtherHandler         // Timer Counter Control 1
    IRQ Tcc1Mc0Handler           // TCC Match/Compare 0
    IRQ Tcc1Mc1Handler           // TCC Match/Compare 1
    IRQ Tcc1Mc2Handler           // TCC Match/Compare 2
    IRQ Tcc1Mc3Handler           // TCC Match/Compare 3
    IRQ Tcc2OtherHandler         // Timer Counter Control 2
    IRQ Tcc2Mc0Handler           // TCC Match/Compare 0
    IRQ Tcc2Mc1Handler           // TCC Match/Compare 1
    IRQ Tcc2Mc2Handler           // TCC Match/Compare 2
    IRQ Tcc3OtherHandler         // Timer Counter Control 3
    IRQ Tcc3Mc0Handler           // TCC Match/Compare 0
    IRQ Tcc3Mc1Handler           // TCC Match/Compare 1
    IRQ Tcc4OtherHandler         // Timer Counter Control 4
    IRQ Tcc4Mc0Handler           // TCC Match/Compare 0
    IRQ Tcc4Mc1Handler           // TCC Match/Compare 1
    IRQ Tc0Handler               // Timer Counter 0
    IRQ Tc1Handler               // Timer Counter 1
    IRQ Tc2Handler               // Timer Counter 2
    IRQ Tc3Handler               // Timer Counter 3
    IRQ Tc4Handler               // Timer Counter 4
    IRQ Tc5Handler               // Timer Counter 5
    IRQ Tc6Handler               // Timer Counter 6
    IRQ Tc7Handler               // Timer Counter 7
    IRQ PdecOtherHandler         // Position Decoder
    IRQ PdecMc0Handler           // PDEC Match/Compare 0
    IRQ PdecMc1Handler           // PDEC Match Compare 1
    IRQ Adc0OtherHandler         // Analog To Digital Converter 0
    IRQ Adc0ResrdyHandler        // ADC0 Result Ready
    IRQ Adc1OtherHandler         // Analog To Digital Converter 1
    IRQ Adc1ResrdyHandler        // ADC1 Result Ready
    IRQ AcHandler                // Analog Comparator
    IRQ DacOtherHandler          // Digital to Analog Converter
    IRQ DacEmpty0Handler         // DAC Buffer 0 Empty
    IRQ DacEmpty1Handler         // DAC Buffer 1 Empty
    IRQ DacResrdy0Handler        // DAC Filter 0 Result Ready
    IRQ DacResrdy1Handler        // DAC Filter 1 Result Ready
    IRQ I2sHandler               // Inter-IC Sound Interface
    IRQ PccHandler               // Parallel Capture Controller
    IRQ AesHandler               // Advanced Encryption Standard
    IRQ TrngHandler              // True Random Generator
    IRQ IcmHandler               // Integrity Check Monitor
    IRQ PukccHandler             // Public-Key Cryptography Controller
    IRQ QspiHandler              // Quad SPI interface
    IRQ Sdhc0Handler             // SD/MMC Host Controller 0
    IRQ Sdhc1Handler             // SD/MMC Host Controller 1

