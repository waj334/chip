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
.balign  256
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
    .long PowerClockHandler
    .long RadioHandler
    .long Uarte0Uart0Handler
    .long Spim0Spis0Twim0Twis0Spi0Twi0Handler
    .long Spim1Spis1Twim1Twis1Spi1Twi1Handler
    .long NfctHandler
    .long GpioteHandler
    .long SaadcHandler
    .long Timer0Handler
    .long Timer1Handler
    .long Timer2Handler
    .long Rtc0Handler
    .long TempHandler
    .long RngHandler
    .long EcbHandler
    .long CcmAarHandler
    .long WdtHandler
    .long Rtc1Handler
    .long QdecHandler
    .long CompLpcompHandler
    .long Swi0Egu0Handler
    .long Swi1Egu1Handler
    .long Swi2Egu2Handler
    .long Swi3Egu3Handler
    .long Swi4Egu4Handler
    .long Swi5Egu5Handler
    .long Timer3Handler
    .long Timer4Handler
    .long Pwm0Handler
    .long PdmHandler
    .long 0
    .long 0
    .long MwuHandler
    .long Pwm1Handler
    .long Pwm2Handler
    .long Spim2Spis2Spi2Handler
    .long Rtc2Handler
    .long I2sHandler
    .long FpuHandler
    .long UsbdHandler
    .long Uarte1Handler
    .long QspiHandler
    .long CryptocellHandler
    .long 0
    .long 0
    .long Pwm3Handler
    .long 0
    .long Spim3Handler

    IRQ ResetHandler                                 // Reset Vector, invoked on Power up and warm reset.
    IRQ NmiHandler                                   // Non maskable Interrupt, cannot be stopped or preempted.
    IRQ HardfaultHandler                             // Hard Fault, all classes of Fault.
    IRQ MemoryManageHandler                          // Memory Management, MPU mismatch, including Access Violation and No Match.
    IRQ BusFaultHandler                              // Bus Fault, Pre-Fetch-, Memory Access Fault, other address/memory related Fault.
    IRQ UsageFaultHandler                            // Usage Fault, i.e. Undef Instruction, Illegal State Transition
    IRQ SvCallHandler                                // System Service Call via SVC instruction.
    IRQ DebugMonitorHandler                          // Debug Monitor.
    IRQ PendSvHandler                                // Pendable request for system service.
    IRQ SysTickHandler                               // System Tick Timer.
    IRQ PowerClockHandler                           
    IRQ RadioHandler                                
    IRQ Uarte0Uart0Handler                          
    IRQ Spim0Spis0Twim0Twis0Spi0Twi0Handler         
    IRQ Spim1Spis1Twim1Twis1Spi1Twi1Handler         
    IRQ NfctHandler                                 
    IRQ GpioteHandler                               
    IRQ SaadcHandler                                
    IRQ Timer0Handler                               
    IRQ Timer1Handler                               
    IRQ Timer2Handler                               
    IRQ Rtc0Handler                                 
    IRQ TempHandler                                 
    IRQ RngHandler                                  
    IRQ EcbHandler                                  
    IRQ CcmAarHandler                               
    IRQ WdtHandler                                  
    IRQ Rtc1Handler                                 
    IRQ QdecHandler                                 
    IRQ CompLpcompHandler                           
    IRQ Swi0Egu0Handler                             
    IRQ Swi1Egu1Handler                             
    IRQ Swi2Egu2Handler                             
    IRQ Swi3Egu3Handler                             
    IRQ Swi4Egu4Handler                             
    IRQ Swi5Egu5Handler                             
    IRQ Timer3Handler                               
    IRQ Timer4Handler                               
    IRQ Pwm0Handler                                 
    IRQ PdmHandler                                  
    IRQ MwuHandler                                  
    IRQ Pwm1Handler                                 
    IRQ Pwm2Handler                                 
    IRQ Spim2Spis2Spi2Handler                       
    IRQ Rtc2Handler                                 
    IRQ I2sHandler                                  
    IRQ FpuHandler                                  
    IRQ UsbdHandler                                 
    IRQ Uarte1Handler                               
    IRQ QspiHandler                                 
    IRQ CryptocellHandler                           
    IRQ Pwm3Handler                                 
    IRQ Spim3Handler                                

