#ifndef _PERIPHERALS_PPB_TD
#define _PERIPHERALS_PPB_TD

include "base.td"

def PPBPeripheral : PeripheralType<"PPB"> {
  let accessWidth = 32;
  let registers = [
    Register<"SYST_CSR", 0xe010, 32, [
      Field<"ENABLE", 0, 1, ReadWrite, "Enable SysTick counter: 0 = Counter disabled. 1 = Counter enabled.">,
      Field<"TICKINT", 1, 1, ReadWrite, "Enables SysTick exception request: 0 = Counting down to zero does not assert the SysTick exception request. 1 = Counting down to zero to asserts the SysTick exception request.">,
      Field<"CLKSOURCE", 2, 1, ReadWrite, "SysTick clock source. Always reads as one if SYST_CALIB reports NOREF. Selects the SysTick timer clock source: 0 = External reference clock. 1 = Processor clock.">,
      Field<"COUNTFLAG", 16, 1, Read, "Returns 1 if timer counted to 0 since last time this was read. Clears on read by application or debugger.">,
    ], "Use the SysTick Control and Status Register to enable the SysTick features.">,
    Register<"SYST_RVR", 0xe014, 32, [
      Field<"RELOAD", 0, 24, ReadWrite, "Value to load into the SysTick Current Value Register when the counter reaches 0.">,
    ], "Use the SysTick Reload Value Register to specify the start value to load into the current value register when the counter reaches 0. It can be any value between 0 and 0x00FFFFFF. A start value of 0 is possible, but has no effect because the SysTick interrupt and COUNTFLAG are activated when counting from 1 to 0. The reset value of this register is UNKNOWN. To generate a multi-shot timer with a period of N processor clock cycles, use a RELOAD value of N-1. For example, if the SysTick interrupt is required every 100 clock pulses, set RELOAD to 99.">,
    Register<"SYST_CVR", 0xe018, 32, [
      Field<"CURRENT", 0, 24, ReadWrite, "Reads return the current value of the SysTick counter. This register is write-clear. Writing to it with any value clears the register to 0. Clearing this register also clears the COUNTFLAG bit of the SysTick Control and Status Register.">,
    ], "Use the SysTick Current Value Register to find the current value in the register. The reset value of this register is UNKNOWN.">,
    Register<"SYST_CALIB", 0xe01c, 32, [
      Field<"TENMS", 0, 24, Read, "An optional Reload value to be used for 10ms (100Hz) timing, subject to system clock skew errors. If the value reads as 0, the calibration value is not known.">,
      Field<"SKEW", 30, 1, Read, "If reads as 1, the calibration value for 10ms is inexact (due to clock frequency).">,
      Field<"NOREF", 31, 1, Read, "If reads as 1, the Reference clock is not provided - the CLKSOURCE bit of the SysTick Control and Status register will be forced to 1 and cannot be cleared to 0.">,
    ], "Use the SysTick Calibration Value Register to enable software to scale to any required speed using divide and multiply.">,
    Register<"NVIC_ISER", 0xe100, 32, [
      Field<"SETENA", 0, 32, ReadWrite, "Interrupt set-enable bits. Write: 0 = No effect. 1 = Enable interrupt. Read: 0 = Interrupt disabled. 1 = Interrupt enabled.">,
    ], "Use the Interrupt Set-Enable Register to enable interrupts and determine which interrupts are currently enabled. If a pending interrupt is enabled, the NVIC activates the interrupt based on its priority. If an interrupt is not enabled, asserting its interrupt signal changes the interrupt state to pending, but the NVIC never activates the interrupt, regardless of its priority.">,
    Register<"NVIC_ICER", 0xe180, 32, [
      Field<"CLRENA", 0, 32, ReadWrite, "Interrupt clear-enable bits. Write: 0 = No effect. 1 = Disable interrupt. Read: 0 = Interrupt disabled. 1 = Interrupt enabled.">,
    ], "Use the Interrupt Clear-Enable Registers to disable interrupts and determine which interrupts are currently enabled.">,
    Register<"NVIC_ISPR", 0xe200, 32, [
      Field<"SETPEND", 0, 32, ReadWrite, "Interrupt set-pending bits. Write: 0 = No effect. 1 = Changes interrupt state to pending. Read: 0 = Interrupt is not pending. 1 = Interrupt is pending. Note: Writing 1 to the NVIC_ISPR bit corresponding to: An interrupt that is pending has no effect. A disabled interrupt sets the state of that interrupt to pending.">,
    ], "The NVIC_ISPR forces interrupts into the pending state, and shows which interrupts are pending.">,
    Register<"NVIC_ICPR", 0xe280, 32, [
      Field<"CLRPEND", 0, 32, ReadWrite, "Interrupt clear-pending bits. Write: 0 = No effect. 1 = Removes pending state and interrupt. Read: 0 = Interrupt is not pending. 1 = Interrupt is pending.">,
    ], "Use the Interrupt Clear-Pending Register to clear pending interrupts and determine which interrupts are currently pending.">,
    Register<"NVIC_IPR0", 0xe400, 32, [
      Field<"IP_0", 6, 2, ReadWrite, "Priority of interrupt 0">,
      Field<"IP_1", 14, 2, ReadWrite, "Priority of interrupt 1">,
      Field<"IP_2", 22, 2, ReadWrite, "Priority of interrupt 2">,
      Field<"IP_3", 30, 2, ReadWrite, "Priority of interrupt 3">,
    ], "Use the Interrupt Priority Registers to assign a priority from 0 to 3 to each of the available interrupts. 0 is the highest priority, and 3 is the lowest. Note: Writing 1 to an NVIC_ICPR bit does not affect the active state of the corresponding interrupt. These registers are only word-accessible">,
    Register<"NVIC_IPR1", 0xe404, 32, [
      Field<"IP_4", 6, 2, ReadWrite, "Priority of interrupt 4">,
      Field<"IP_5", 14, 2, ReadWrite, "Priority of interrupt 5">,
      Field<"IP_6", 22, 2, ReadWrite, "Priority of interrupt 6">,
      Field<"IP_7", 30, 2, ReadWrite, "Priority of interrupt 7">,
    ], "Use the Interrupt Priority Registers to assign a priority from 0 to 3 to each of the available interrupts. 0 is the highest priority, and 3 is the lowest.">,
    Register<"NVIC_IPR2", 0xe408, 32, [
      Field<"IP_8", 6, 2, ReadWrite, "Priority of interrupt 8">,
      Field<"IP_9", 14, 2, ReadWrite, "Priority of interrupt 9">,
      Field<"IP_10", 22, 2, ReadWrite, "Priority of interrupt 10">,
      Field<"IP_11", 30, 2, ReadWrite, "Priority of interrupt 11">,
    ], "Use the Interrupt Priority Registers to assign a priority from 0 to 3 to each of the available interrupts. 0 is the highest priority, and 3 is the lowest.">,
    Register<"NVIC_IPR3", 0xe40c, 32, [
      Field<"IP_12", 6, 2, ReadWrite, "Priority of interrupt 12">,
      Field<"IP_13", 14, 2, ReadWrite, "Priority of interrupt 13">,
      Field<"IP_14", 22, 2, ReadWrite, "Priority of interrupt 14">,
      Field<"IP_15", 30, 2, ReadWrite, "Priority of interrupt 15">,
    ], "Use the Interrupt Priority Registers to assign a priority from 0 to 3 to each of the available interrupts. 0 is the highest priority, and 3 is the lowest.">,
    Register<"NVIC_IPR4", 0xe410, 32, [
      Field<"IP_16", 6, 2, ReadWrite, "Priority of interrupt 16">,
      Field<"IP_17", 14, 2, ReadWrite, "Priority of interrupt 17">,
      Field<"IP_18", 22, 2, ReadWrite, "Priority of interrupt 18">,
      Field<"IP_19", 30, 2, ReadWrite, "Priority of interrupt 19">,
    ], "Use the Interrupt Priority Registers to assign a priority from 0 to 3 to each of the available interrupts. 0 is the highest priority, and 3 is the lowest.">,
    Register<"NVIC_IPR5", 0xe414, 32, [
      Field<"IP_20", 6, 2, ReadWrite, "Priority of interrupt 20">,
      Field<"IP_21", 14, 2, ReadWrite, "Priority of interrupt 21">,
      Field<"IP_22", 22, 2, ReadWrite, "Priority of interrupt 22">,
      Field<"IP_23", 30, 2, ReadWrite, "Priority of interrupt 23">,
    ], "Use the Interrupt Priority Registers to assign a priority from 0 to 3 to each of the available interrupts. 0 is the highest priority, and 3 is the lowest.">,
    Register<"NVIC_IPR6", 0xe418, 32, [
      Field<"IP_24", 6, 2, ReadWrite, "Priority of interrupt 24">,
      Field<"IP_25", 14, 2, ReadWrite, "Priority of interrupt 25">,
      Field<"IP_26", 22, 2, ReadWrite, "Priority of interrupt 26">,
      Field<"IP_27", 30, 2, ReadWrite, "Priority of interrupt 27">,
    ], "Use the Interrupt Priority Registers to assign a priority from 0 to 3 to each of the available interrupts. 0 is the highest priority, and 3 is the lowest.">,
    Register<"NVIC_IPR7", 0xe41c, 32, [
      Field<"IP_28", 6, 2, ReadWrite, "Priority of interrupt 28">,
      Field<"IP_29", 14, 2, ReadWrite, "Priority of interrupt 29">,
      Field<"IP_30", 22, 2, ReadWrite, "Priority of interrupt 30">,
      Field<"IP_31", 30, 2, ReadWrite, "Priority of interrupt 31">,
    ], "Use the Interrupt Priority Registers to assign a priority from 0 to 3 to each of the available interrupts. 0 is the highest priority, and 3 is the lowest.">,
    Register<"CPUID", 0xed00, 32, [
      Field<"REVISION", 0, 4, Read, "Minor revision number m in the rnpm revision status: 0x1 = Patch 1.">,
      Field<"PARTNO", 4, 12, Read, "Number of processor within family: 0xC60 = Cortex-M0+">,
      Field<"ARCHITECTURE", 16, 4, Read, "Constant that defines the architecture of the processor: 0xC = ARMv6-M architecture.">,
      Field<"VARIANT", 20, 4, Read, "Major revision number n in the rnpm revision status: 0x0 = Revision 0.">,
      Field<"IMPLEMENTER", 24, 8, Read, "Implementor code: 0x41 = ARM">,
    ], "Read the CPU ID Base Register to determine: the ID number of the processor core, the version number of the processor core, the implementation details of the processor core.">,
    Register<"ICSR", 0xed04, 32, [
      Field<"VECTACTIVE", 0, 9, Read, "Active exception number field. Reset clears the VECTACTIVE field.">,
      Field<"VECTPENDING", 12, 9, Read, "Indicates the exception number for the highest priority pending exception: 0 = no pending exceptions. Non zero = The pending state includes the effect of memory-mapped enable and mask registers. It does not include the PRIMASK special-purpose register qualifier.">,
      Field<"ISRPENDING", 22, 1, Read, "External interrupt pending flag">,
      Field<"ISRPREEMPT", 23, 1, Read, "The system can only access this bit when the core is halted. It indicates that a pending interrupt is to be taken in the next running cycle. If C_MASKINTS is clear in the Debug Halting Control and Status Register, the interrupt is serviced.">,
      Field<"PENDSTCLR", 25, 1, ReadWrite, "SysTick exception clear-pending bit. Write: 0 = No effect. 1 = Removes the pending state from the SysTick exception. This bit is WO. On a register read its value is Unknown.">,
      Field<"PENDSTSET", 26, 1, ReadWrite, "SysTick exception set-pending bit. Write: 0 = No effect. 1 = Changes SysTick exception state to pending. Read: 0 = SysTick exception is not pending. 1 = SysTick exception is pending.">,
      Field<"PENDSVCLR", 27, 1, ReadWrite, "PendSV clear-pending bit. Write: 0 = No effect. 1 = Removes the pending state from the PendSV exception.">,
      Field<"PENDSVSET", 28, 1, ReadWrite, "PendSV set-pending bit. Write: 0 = No effect. 1 = Changes PendSV exception state to pending. Read: 0 = PendSV exception is not pending. 1 = PendSV exception is pending. Writing 1 to this bit is the only way to set the PendSV exception state to pending.">,
      Field<"NMIPENDSET", 31, 1, ReadWrite, "Setting this bit will activate an NMI. Since NMI is the highest priority exception, it will activate as soon as it is registered. NMI set-pending bit. Write: 0 = No effect. 1 = Changes NMI exception state to pending. Read: 0 = NMI exception is not pending. 1 = NMI exception is pending. Because NMI is the highest-priority exception, normally the processor enters the NMI exception handler as soon as it detects a write of 1 to this bit. Entering the handler then clears this bit to 0. This means a read of this bit by the NMI exception handler returns 1 only if the NMI signal is reasserted while the processor is executing that handler.">,
    ], "Use the Interrupt Control State Register to set a pending Non-Maskable Interrupt (NMI), set or clear a pending PendSV, set or clear a pending SysTick, check for pending exceptions, check the vector number of the highest priority pended exception, check the vector number of the active exception.">,
    Register<"VTOR", 0xed08, 32, [
      Field<"TBLOFF", 8, 24, ReadWrite, "Bits [31:8] of the indicate the vector table offset address.">,
    ], "The VTOR holds the vector table offset address.">,
    Register<"AIRCR", 0xed0c, 32, [
      Field<"VECTCLRACTIVE", 1, 1, ReadWrite, "Clears all active state information for fixed and configurable exceptions. This bit: is self-clearing, can only be set by the DAP when the core is halted. When set: clears all active exception status of the processor, forces a return to Thread mode, forces an IPSR of 0. A debugger must re-initialize the stack.">,
      Field<"SYSRESETREQ", 2, 1, ReadWrite, "Writing 1 to this bit causes the SYSRESETREQ signal to the outer system to be asserted to request a reset. The intention is to force a large system reset of all major components except for debug. The C_HALT bit in the DHCSR is cleared as a result of the system reset requested. The debugger does not lose contact with the device.">,
      Field<"ENDIANESS", 15, 1, Read, "Data endianness implemented: 0 = Little-endian.">,
      Field<"VECTKEY", 16, 16, ReadWrite, "Register key: Reads as Unknown On writes, write 0x05FA to VECTKEY, otherwise the write is ignored.">,
    ], "Use the Application Interrupt and Reset Control Register to: determine data endianness, clear all active state information from debug halt mode, request a system reset.">,
    Register<"SCR", 0xed10, 32, [
      Field<"SLEEPONEXIT", 1, 1, ReadWrite, "Indicates sleep-on-exit when returning from Handler mode to Thread mode: 0 = Do not sleep when returning to Thread mode. 1 = Enter sleep, or deep sleep, on return from an ISR to Thread mode. Setting this bit to 1 enables an interrupt driven application to avoid returning to an empty main application.">,
      Field<"SLEEPDEEP", 2, 1, ReadWrite, "Controls whether the processor uses sleep or deep sleep as its low power mode: 0 = Sleep. 1 = Deep sleep.">,
      Field<"SEVONPEND", 4, 1, ReadWrite, "Send Event on Pending bit: 0 = Only enabled interrupts or events can wakeup the processor, disabled interrupts are excluded. 1 = Enabled events and all interrupts, including disabled interrupts, can wakeup the processor. When an event or interrupt becomes pending, the event signal wakes up the processor from WFE. If the processor is not waiting for an event, the event is registered and affects the next WFE. The processor also wakes up on execution of an SEV instruction or an external event.">,
    ], "System Control Register. Use the System Control Register for power-management functions: signal to the system when the processor can enter a low power state, control how the processor enters and exits low power states.">,
    Register<"CCR", 0xed14, 32, [
      Field<"UNALIGN_TRP", 3, 1, Read, "Always reads as one, indicates that all unaligned accesses generate a HardFault.">,
      Field<"STKALIGN", 9, 1, Read, "Always reads as one, indicates 8-byte stack alignment on exception entry. On exception entry, the processor uses bit[9] of the stacked PSR to indicate the stack alignment. On return from the exception it uses this stacked bit to restore the correct stack alignment.">,
    ], "The Configuration and Control Register permanently enables stack alignment and causes unaligned accesses to result in a Hard Fault.">,
    Register<"SHPR2", 0xed1c, 32, [
      Field<"PRI_11", 30, 2, ReadWrite, "Priority of system handler 11, SVCall">,
    ], "System handlers are a special class of exception handler that can have their priority set to any of the priority levels. Use the System Handler Priority Register 2 to set the priority of SVCall.">,
    Register<"SHPR3", 0xed20, 32, [
      Field<"PRI_14", 22, 2, ReadWrite, "Priority of system handler 14, PendSV">,
      Field<"PRI_15", 30, 2, ReadWrite, "Priority of system handler 15, SysTick">,
    ], "System handlers are a special class of exception handler that can have their priority set to any of the priority levels. Use the System Handler Priority Register 3 to set the priority of PendSV and SysTick.">,
    Register<"SHCSR", 0xed24, 32, [
      Field<"SVCALLPENDED", 15, 1, ReadWrite, "Reads as 1 if SVCall is Pending. Write 1 to set pending SVCall, write 0 to clear pending SVCall.">,
    ], "Use the System Handler Control and State Register to determine or clear the pending status of SVCall.">,
    Register<"MPU_TYPE", 0xed90, 32, [
      Field<"SEPARATE", 0, 1, Read, "Indicates support for separate instruction and data address maps. Reads as 0 as ARMv6-M only supports a unified MPU.">,
      Field<"DREGION", 8, 8, Read, "Number of regions supported by the MPU.">,
      Field<"IREGION", 16, 8, Read, "Instruction region. Reads as zero as ARMv6-M only supports a unified MPU.">,
    ], "Read the MPU Type Register to determine if the processor implements an MPU, and how many regions the MPU supports.">,
    Register<"MPU_CTRL", 0xed94, 32, [
      Field<"ENABLE", 0, 1, ReadWrite, "Enables the MPU. If the MPU is disabled, privileged and unprivileged accesses use the default memory map. 0 = MPU disabled. 1 = MPU enabled.">,
      Field<"HFNMIENA", 1, 1, ReadWrite, "Controls the use of the MPU for HardFaults and NMIs. Setting this bit when ENABLE is clear results in UNPREDICTABLE behaviour. When the MPU is enabled: 0 = MPU is disabled during HardFault and NMI handlers, regardless of the value of the ENABLE bit. 1 = the MPU is enabled during HardFault and NMI handlers.">,
      Field<"PRIVDEFENA", 2, 1, ReadWrite, "Controls whether the default memory map is enabled as a background region for privileged accesses. This bit is ignored when ENABLE is clear. 0 = If the MPU is enabled, disables use of the default memory map. Any memory access to a location not covered by any enabled region causes a fault. 1 = If the MPU is enabled, enables use of the default memory map as a background region for privileged software accesses. When enabled, the background region acts as if it is region number -1. Any region that is defined and enabled has priority over this default map.">,
    ], "Use the MPU Control Register to enable and disable the MPU, and to control whether the default memory map is enabled as a background region for privileged accesses, and whether the MPU is enabled for HardFaults and NMIs.">,
    Register<"MPU_RNR", 0xed98, 32, [
      Field<"REGION", 0, 4, ReadWrite, "Indicates the MPU region referenced by the MPU_RBAR and MPU_RASR registers. The MPU supports 8 memory regions, so the permitted values of this field are 0-7.">,
    ], "Use the MPU Region Number Register to select the region currently accessed by MPU_RBAR and MPU_RASR.">,
    Register<"MPU_RBAR", 0xed9c, 32, [
      Field<"REGION", 0, 4, ReadWrite, "On writes, specifies the number of the region whose base address to update provided VALID is set written as 1. On reads, returns bits [3:0] of MPU_RNR.">,
      Field<"VALID", 4, 1, ReadWrite, "On writes, indicates whether the write must update the base address of the region identified by the REGION field, updating the MPU_RNR to indicate this new region. Write: 0 = MPU_RNR not changed, and the processor: Updates the base address for the region specified in the MPU_RNR. Ignores the value of the REGION field. 1 = The processor: Updates the value of the MPU_RNR to the value of the REGION field. Updates the base address for the region specified in the REGION field. Always reads as zero.">,
      Field<"ADDR", 8, 24, ReadWrite, "Base address of the region.">,
    ], "Read the MPU Region Base Address Register to determine the base address of the region identified by MPU_RNR. Write to update the base address of said region or that of a specified region, with whose number MPU_RNR will also be updated.">,
    Register<"MPU_RASR", 0xeda0, 32, [
      Field<"ENABLE", 0, 1, ReadWrite, "Enables the region.">,
      Field<"SIZE", 1, 5, ReadWrite, "Indicates the region size. Region size in bytes = 2^(SIZE+1). The minimum permitted value is 7 (b00111) = 256Bytes">,
      Field<"SRD", 8, 8, ReadWrite, "Subregion Disable. For regions of 256 bytes or larger, each bit of this field controls whether one of the eight equal subregions is enabled.">,
      Field<"ATTRS", 16, 16, ReadWrite, "The MPU Region Attribute field. Use to define the region attribute control. 28 = XN: Instruction access disable bit: 0 = Instruction fetches enabled. 1 = Instruction fetches disabled. 26:24 = AP: Access permission field 18 = S: Shareable bit 17 = C: Cacheable bit 16 = B: Bufferable bit">,
    ], "Use the MPU Region Attribute and Size Register to define the size, access behaviour and memory type of the region identified by MPU_RNR, and enable that region.">,
  ];
}

class PPBInstance<string Name, int Base> : PeripheralInstance<Name, Base, PPBPeripheral>;
def PPB : PPBInstance<"PPB", 0xe0000000>;

#endif // _PERIPHERALS_PPB_TD
