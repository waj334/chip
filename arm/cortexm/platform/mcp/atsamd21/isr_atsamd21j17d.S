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
    .long SysctrlHandler
    .long WdtHandler
    .long RtcHandler
    .long EicHandler
    .long NvmctrlHandler
    .long DmacHandler
    .long UsbHandler
    .long EvsysHandler
    .long Sercom0Handler
    .long Sercom1Handler
    .long Sercom2Handler
    .long Sercom3Handler
    .long Sercom4Handler
    .long Sercom5Handler
    .long Tcc0Handler
    .long Tcc1Handler
    .long Tcc2Handler
    .long Tc3Handler
    .long Tc4Handler
    .long Tc5Handler
    .long Tc6Handler
    .long Tc7Handler
    .long AdcHandler
    .long AcHandler
    .long DacHandler
    .long PtcHandler
    .long I2sHandler
    .long 0
    .long Tcc3Handler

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
    IRQ SysctrlHandler           // System Controller
    IRQ WdtHandler               // Watchdog Timer
    IRQ RtcHandler               // Real Time Counter
    IRQ EicHandler               // External Interrupt Controller
    IRQ NvmctrlHandler           // Non-Volatile Memory Controller
    IRQ DmacHandler              // Direct Memory Controller
    IRQ UsbHandler               // Universal Serial Bus
    IRQ EvsysHandler             // Event Systems
    IRQ Sercom0Handler           // Serial Communication Interface 0
    IRQ Sercom1Handler           // Serial Communication Interface 1
    IRQ Sercom2Handler           // Serial Communication Interface 2
    IRQ Sercom3Handler           // Serial Communication Interface 3
    IRQ Sercom4Handler           // Serial Communication Interface 4
    IRQ Sercom5Handler           // Serial Communication Interface 5
    IRQ Tcc0Handler              // Timer/Counter for Control Applications 0
    IRQ Tcc1Handler              // Timer/Counter for Control Applications 1
    IRQ Tcc2Handler              // Timer/Counter for Control Applications 2
    IRQ Tc3Handler               // Timer/Counter 3
    IRQ Tc4Handler               // Timer/Counter 4
    IRQ Tc5Handler               // Timer/Counter 5
    IRQ Tc6Handler               // Timer/Counter 6
    IRQ Tc7Handler               // Timer/Counter 7
    IRQ AdcHandler               // Analog-to-Digital Converter
    IRQ AcHandler                // Analog Comparators
    IRQ DacHandler               // Digital-to-Analog Converter
    IRQ PtcHandler               // Peripheral Touch Controller
    IRQ I2sHandler               // Inter-IC Sound Controller
    IRQ Tcc3Handler              // Timer/Counter for Control Applications 3

