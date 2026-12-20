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
.balign  512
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
    .long Timer0Irq0Handler
    .long Timer0Irq1Handler
    .long Timer0Irq2Handler
    .long Timer0Irq3Handler
    .long Timer1Irq0Handler
    .long Timer1Irq1Handler
    .long Timer1Irq2Handler
    .long Timer1Irq3Handler
    .long PwmIrqWrap0Handler
    .long PwmIrqWrap1Handler
    .long DmaIrq0Handler
    .long DmaIrq1Handler
    .long DmaIrq2Handler
    .long DmaIrq3Handler
    .long UsbctrlIrqHandler
    .long Pio0Irq0Handler
    .long Pio0Irq1Handler
    .long Pio1Irq0Handler
    .long Pio1Irq1Handler
    .long Pio2Irq0Handler
    .long Pio2Irq1Handler
    .long IoIrqBank0Handler
    .long IoIrqBank0NsHandler
    .long IoIrqQspiHandler
    .long IoIrqQspiNsHandler
    .long SioIrqFifoHandler
    .long SioIrqBellHandler
    .long SioIrqFifoNsHandler
    .long SioIrqBellNsHandler
    .long SioIrqMtimecmpHandler
    .long ClocksIrqHandler
    .long Spi0IrqHandler
    .long Spi1IrqHandler
    .long Uart0IrqHandler
    .long Uart1IrqHandler
    .long AdcIrqFifoHandler
    .long I2c0IrqHandler
    .long I2c1IrqHandler
    .long OtpIrqHandler
    .long TrngIrqHandler
    .long Proc0IrqCtiHandler
    .long Proc1IrqCtiHandler
    .long PllSysIrqHandler
    .long PllUsbIrqHandler
    .long PowmanIrqPowHandler
    .long PowmanIrqTimerHandler
    .long SpareIrq0Handler
    .long SpareIrq1Handler
    .long SpareIrq2Handler
    .long SpareIrq3Handler
    .long SpareIrq4Handler
    .long SpareIrq5Handler

    IRQ ResetHandler                // Reset Vector, invoked on Power up and warm reset.
    IRQ NmiHandler                  // Non maskable Interrupt, cannot be stopped or preempted.
    IRQ HardfaultHandler            // Hard Fault, all classes of Fault.
    IRQ MemoryManageHandler         // Memory Management, MPU mismatch, including Access Violation and No Match.
    IRQ BusFaultHandler             // Bus Fault, Pre-Fetch-, Memory Access Fault, other address/memory related Fault.
    IRQ UsageFaultHandler           // Usage Fault, i.e. Undef Instruction, Illegal State Transition
    IRQ SvCallHandler               // System Service Call via SVC instruction.
    IRQ DebugMonitorHandler         // Debug Monitor.
    IRQ PendSvHandler               // Pendable request for system service.
    IRQ SysTickHandler              // System Tick Timer.
    IRQ Timer0Irq0Handler          
    IRQ Timer0Irq1Handler          
    IRQ Timer0Irq2Handler          
    IRQ Timer0Irq3Handler          
    IRQ Timer1Irq0Handler          
    IRQ Timer1Irq1Handler          
    IRQ Timer1Irq2Handler          
    IRQ Timer1Irq3Handler          
    IRQ PwmIrqWrap0Handler         
    IRQ PwmIrqWrap1Handler         
    IRQ DmaIrq0Handler             
    IRQ DmaIrq1Handler             
    IRQ DmaIrq2Handler             
    IRQ DmaIrq3Handler             
    IRQ UsbctrlIrqHandler          
    IRQ Pio0Irq0Handler            
    IRQ Pio0Irq1Handler            
    IRQ Pio1Irq0Handler            
    IRQ Pio1Irq1Handler            
    IRQ Pio2Irq0Handler            
    IRQ Pio2Irq1Handler            
    IRQ IoIrqBank0Handler          
    IRQ IoIrqBank0NsHandler        
    IRQ IoIrqQspiHandler           
    IRQ IoIrqQspiNsHandler         
    IRQ SioIrqFifoHandler          
    IRQ SioIrqBellHandler          
    IRQ SioIrqFifoNsHandler        
    IRQ SioIrqBellNsHandler        
    IRQ SioIrqMtimecmpHandler      
    IRQ ClocksIrqHandler           
    IRQ Spi0IrqHandler             
    IRQ Spi1IrqHandler             
    IRQ Uart0IrqHandler            
    IRQ Uart1IrqHandler            
    IRQ AdcIrqFifoHandler          
    IRQ I2c0IrqHandler             
    IRQ I2c1IrqHandler             
    IRQ OtpIrqHandler              
    IRQ TrngIrqHandler             
    IRQ Proc0IrqCtiHandler         
    IRQ Proc1IrqCtiHandler         
    IRQ PllSysIrqHandler           
    IRQ PllUsbIrqHandler           
    IRQ PowmanIrqPowHandler        
    IRQ PowmanIrqTimerHandler      
    IRQ SpareIrq0Handler           
    IRQ SpareIrq1Handler           
    IRQ SpareIrq2Handler           
    IRQ SpareIrq3Handler           
    IRQ SpareIrq4Handler           
    IRQ SpareIrq5Handler           

