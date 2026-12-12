#ifndef _PERIPHERALS_PPB_TD
#define _PERIPHERALS_PPB_TD

include "base.td"

def PPBPeripheral : PeripheralType<"PPB", "TEAL registers accessible through the debug interface"> {
  let accessWidth = 32;
  let registers = [
    Register<"ITM_STIM0", 0x0, 32, [
      Field<"STIMULUS", 0, 32, ReadWrite, "Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.">,
    ], "Provides the interface for generating Instrumentation packets">,
    Register<"ITM_STIM1", 0x4, 32, [
      Field<"STIMULUS", 0, 32, ReadWrite, "Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.">,
    ], "Provides the interface for generating Instrumentation packets">,
    Register<"ITM_STIM2", 0x8, 32, [
      Field<"STIMULUS", 0, 32, ReadWrite, "Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.">,
    ], "Provides the interface for generating Instrumentation packets">,
    Register<"ITM_STIM3", 0xc, 32, [
      Field<"STIMULUS", 0, 32, ReadWrite, "Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.">,
    ], "Provides the interface for generating Instrumentation packets">,
    Register<"ITM_STIM4", 0x10, 32, [
      Field<"STIMULUS", 0, 32, ReadWrite, "Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.">,
    ], "Provides the interface for generating Instrumentation packets">,
    Register<"ITM_STIM5", 0x14, 32, [
      Field<"STIMULUS", 0, 32, ReadWrite, "Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.">,
    ], "Provides the interface for generating Instrumentation packets">,
    Register<"ITM_STIM6", 0x18, 32, [
      Field<"STIMULUS", 0, 32, ReadWrite, "Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.">,
    ], "Provides the interface for generating Instrumentation packets">,
    Register<"ITM_STIM7", 0x1c, 32, [
      Field<"STIMULUS", 0, 32, ReadWrite, "Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.">,
    ], "Provides the interface for generating Instrumentation packets">,
    Register<"ITM_STIM8", 0x20, 32, [
      Field<"STIMULUS", 0, 32, ReadWrite, "Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.">,
    ], "Provides the interface for generating Instrumentation packets">,
    Register<"ITM_STIM9", 0x24, 32, [
      Field<"STIMULUS", 0, 32, ReadWrite, "Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.">,
    ], "Provides the interface for generating Instrumentation packets">,
    Register<"ITM_STIM10", 0x28, 32, [
      Field<"STIMULUS", 0, 32, ReadWrite, "Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.">,
    ], "Provides the interface for generating Instrumentation packets">,
    Register<"ITM_STIM11", 0x2c, 32, [
      Field<"STIMULUS", 0, 32, ReadWrite, "Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.">,
    ], "Provides the interface for generating Instrumentation packets">,
    Register<"ITM_STIM12", 0x30, 32, [
      Field<"STIMULUS", 0, 32, ReadWrite, "Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.">,
    ], "Provides the interface for generating Instrumentation packets">,
    Register<"ITM_STIM13", 0x34, 32, [
      Field<"STIMULUS", 0, 32, ReadWrite, "Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.">,
    ], "Provides the interface for generating Instrumentation packets">,
    Register<"ITM_STIM14", 0x38, 32, [
      Field<"STIMULUS", 0, 32, ReadWrite, "Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.">,
    ], "Provides the interface for generating Instrumentation packets">,
    Register<"ITM_STIM15", 0x3c, 32, [
      Field<"STIMULUS", 0, 32, ReadWrite, "Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.">,
    ], "Provides the interface for generating Instrumentation packets">,
    Register<"ITM_STIM16", 0x40, 32, [
      Field<"STIMULUS", 0, 32, ReadWrite, "Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.">,
    ], "Provides the interface for generating Instrumentation packets">,
    Register<"ITM_STIM17", 0x44, 32, [
      Field<"STIMULUS", 0, 32, ReadWrite, "Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.">,
    ], "Provides the interface for generating Instrumentation packets">,
    Register<"ITM_STIM18", 0x48, 32, [
      Field<"STIMULUS", 0, 32, ReadWrite, "Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.">,
    ], "Provides the interface for generating Instrumentation packets">,
    Register<"ITM_STIM19", 0x4c, 32, [
      Field<"STIMULUS", 0, 32, ReadWrite, "Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.">,
    ], "Provides the interface for generating Instrumentation packets">,
    Register<"ITM_STIM20", 0x50, 32, [
      Field<"STIMULUS", 0, 32, ReadWrite, "Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.">,
    ], "Provides the interface for generating Instrumentation packets">,
    Register<"ITM_STIM21", 0x54, 32, [
      Field<"STIMULUS", 0, 32, ReadWrite, "Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.">,
    ], "Provides the interface for generating Instrumentation packets">,
    Register<"ITM_STIM22", 0x58, 32, [
      Field<"STIMULUS", 0, 32, ReadWrite, "Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.">,
    ], "Provides the interface for generating Instrumentation packets">,
    Register<"ITM_STIM23", 0x5c, 32, [
      Field<"STIMULUS", 0, 32, ReadWrite, "Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.">,
    ], "Provides the interface for generating Instrumentation packets">,
    Register<"ITM_STIM24", 0x60, 32, [
      Field<"STIMULUS", 0, 32, ReadWrite, "Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.">,
    ], "Provides the interface for generating Instrumentation packets">,
    Register<"ITM_STIM25", 0x64, 32, [
      Field<"STIMULUS", 0, 32, ReadWrite, "Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.">,
    ], "Provides the interface for generating Instrumentation packets">,
    Register<"ITM_STIM26", 0x68, 32, [
      Field<"STIMULUS", 0, 32, ReadWrite, "Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.">,
    ], "Provides the interface for generating Instrumentation packets">,
    Register<"ITM_STIM27", 0x6c, 32, [
      Field<"STIMULUS", 0, 32, ReadWrite, "Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.">,
    ], "Provides the interface for generating Instrumentation packets">,
    Register<"ITM_STIM28", 0x70, 32, [
      Field<"STIMULUS", 0, 32, ReadWrite, "Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.">,
    ], "Provides the interface for generating Instrumentation packets">,
    Register<"ITM_STIM29", 0x74, 32, [
      Field<"STIMULUS", 0, 32, ReadWrite, "Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.">,
    ], "Provides the interface for generating Instrumentation packets">,
    Register<"ITM_STIM30", 0x78, 32, [
      Field<"STIMULUS", 0, 32, ReadWrite, "Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.">,
    ], "Provides the interface for generating Instrumentation packets">,
    Register<"ITM_STIM31", 0x7c, 32, [
      Field<"STIMULUS", 0, 32, ReadWrite, "Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.">,
    ], "Provides the interface for generating Instrumentation packets">,
    Register<"ITM_TER0", 0xe00, 32, [
      Field<"STIMENA", 0, 32, ReadWrite, "For STIMENA[m] in ITM_TER*n, controls whether ITM_STIM(32*n + m) is enabled">,
    ], "Provide an individual enable bit for each ITM_STIM register">,
    Register<"ITM_TPR", 0xe40, 32, [
      Field<"PRIVMASK", 0, 4, ReadWrite, "Bit mask to enable tracing on ITM stimulus ports">,
    ], "Controls which stimulus ports can be accessed by unprivileged code">,
    Register<"ITM_TCR", 0xe80, 32, [
      Field<"ITMENA", 0, 1, ReadWrite, "Enables the ITM">,
      Field<"TSENA", 1, 1, ReadWrite, "Enables Local timestamp generation">,
      Field<"SYNCENA", 2, 1, ReadWrite, "Enables Synchronization packet transmission for a synchronous TPIU">,
      Field<"TXENA", 3, 1, ReadWrite, "Enables forwarding of hardware event packet from the DWT unit to the ITM for output to the TPIU">,
      Field<"SWOENA", 4, 1, ReadWrite, "Enables asynchronous clocking of the timestamp counter">,
      Field<"STALLENA", 5, 1, ReadWrite, "Stall the PE to guarantee delivery of Data Trace packets.">,
      Field<"TSPRESCALE", 8, 2, ReadWrite, "Local timestamp prescaler, used with the trace packet reference clock">,
      Field<"GTSFREQ", 10, 2, ReadWrite, "Defines how often the ITM generates a global timestamp, based on the global timestamp clock frequency, or disables generation of global timestamps">,
      Field<"TRACEBUSID", 16, 7, ReadWrite, "Identifier for multi-source trace stream formatting. If multi-source trace is in use, the debugger must write a unique non-zero trace ID value to this field">,
      Field<"BUSY", 23, 1, Read, "Indicates whether the ITM is currently processing events">,
    ], "Configures and controls transfers through the ITM interface">,
    Register<"INT_ATREADY", 0xef0, 32, [
      Field<"ATREADY", 0, 1, Read, "A read of this bit returns the value of ATREADY">,
      Field<"AFVALID", 1, 1, Read, "A read of this bit returns the value of AFVALID">,
    ], "Integration Mode: Read ATB Ready">,
    Register<"INT_ATVALID", 0xef8, 32, [
      Field<"ATREADY", 0, 1, ReadWrite, "A write to this bit gives the value of ATVALID">,
      Field<"AFREADY", 1, 1, ReadWrite, "A write to this bit gives the value of AFREADY">,
    ], "Integration Mode: Write ATB Valid">,
    Register<"ITM_ITCTRL", 0xf00, 32, [
      Field<"IME", 0, 1, ReadWrite, "Integration mode enable bit - The possible values are: 0 - The trace unit is not in integration mode. 1 - The trace unit is in integration mode. This mode enables: A debug agent to perform topology detection. SoC test software to perform integration testing.">,
    ], "Integration Mode Control Register">,
    Register<"ITM_DEVARCH", 0xfbc, 32, [
      Field<"ARCHPART", 0, 12, Read, "Defines the architecture of the component">,
      Field<"ARCHVER", 12, 4, Read, "Defines the architecture version of the component">,
      Field<"REVISION", 16, 4, Read, "Defines the architecture revision of the component">,
      Field<"PRESENT", 20, 1, Read, "Defines that the DEVARCH register is present">,
      Field<"ARCHITECT", 21, 11, Read, "Defines the architect of the component. Bits [31:28] are the JEP106 continuation code (JEP106 bank ID, minus 1) and bits [27:21] are the JEP106 ID code.">,
    ], "Provides CoreSight discovery information for the ITM">,
    Register<"ITM_DEVTYPE", 0xfcc, 32, [
      Field<"MAJOR", 0, 4, Read, "Component major type">,
      Field<"SUB", 4, 4, Read, "Component sub-type">,
    ], "Provides CoreSight discovery information for the ITM">,
    Register<"ITM_PIDR4", 0xfd0, 32, [
      Field<"DES_2", 0, 4, Read, "See CoreSight Architecture Specification">,
      Field<"SIZE", 4, 4, Read, "See CoreSight Architecture Specification">,
    ], "Provides CoreSight discovery information for the ITM">,
    Register<"ITM_PIDR5", 0xfd4, 32, [
    ], "Provides CoreSight discovery information for the ITM">,
    Register<"ITM_PIDR6", 0xfd8, 32, [
    ], "Provides CoreSight discovery information for the ITM">,
    Register<"ITM_PIDR7", 0xfdc, 32, [
    ], "Provides CoreSight discovery information for the ITM">,
    Register<"ITM_PIDR0", 0xfe0, 32, [
      Field<"PART_0", 0, 8, Read, "See CoreSight Architecture Specification">,
    ], "Provides CoreSight discovery information for the ITM">,
    Register<"ITM_PIDR1", 0xfe4, 32, [
      Field<"PART_1", 0, 4, Read, "See CoreSight Architecture Specification">,
      Field<"DES_0", 4, 4, Read, "See CoreSight Architecture Specification">,
    ], "Provides CoreSight discovery information for the ITM">,
    Register<"ITM_PIDR2", 0xfe8, 32, [
      Field<"DES_1", 0, 3, Read, "See CoreSight Architecture Specification">,
      Field<"JEDEC", 3, 1, Read, "See CoreSight Architecture Specification">,
      Field<"REVISION", 4, 4, Read, "See CoreSight Architecture Specification">,
    ], "Provides CoreSight discovery information for the ITM">,
    Register<"ITM_PIDR3", 0xfec, 32, [
      Field<"CMOD", 0, 4, Read, "See CoreSight Architecture Specification">,
      Field<"REVAND", 4, 4, Read, "See CoreSight Architecture Specification">,
    ], "Provides CoreSight discovery information for the ITM">,
    Register<"ITM_CIDR0", 0xff0, 32, [
      Field<"PRMBL_0", 0, 8, Read, "See CoreSight Architecture Specification">,
    ], "Provides CoreSight discovery information for the ITM">,
    Register<"ITM_CIDR1", 0xff4, 32, [
      Field<"PRMBL_1", 0, 4, Read, "See CoreSight Architecture Specification">,
      Field<"CLASS", 4, 4, Read, "See CoreSight Architecture Specification">,
    ], "Provides CoreSight discovery information for the ITM">,
    Register<"ITM_CIDR2", 0xff8, 32, [
      Field<"PRMBL_2", 0, 8, Read, "See CoreSight Architecture Specification">,
    ], "Provides CoreSight discovery information for the ITM">,
    Register<"ITM_CIDR3", 0xffc, 32, [
      Field<"PRMBL_3", 0, 8, Read, "See CoreSight Architecture Specification">,
    ], "Provides CoreSight discovery information for the ITM">,
    Register<"DWT_CTRL", 0x1000, 32, [
      Field<"CYCCNTENA", 0, 1, ReadWrite, "Enables CYCCNT">,
      Field<"POSTPRESET", 1, 4, ReadWrite, "Reload value for the POSTCNT counter">,
      Field<"POSTINIT", 5, 4, ReadWrite, "Initial value for the POSTCNT counter">,
      Field<"CYCTAP", 9, 1, ReadWrite, "Selects the position of the POSTCNT tap on the CYCCNT counter">,
      Field<"SYNCTAP", 10, 2, ReadWrite, "Selects the position of the synchronization packet counter tap on the CYCCNT counter. This determines the Synchronization packet rate">,
      Field<"PCSAMPLENA", 12, 1, ReadWrite, "Enables use of POSTCNT counter as a timer for Periodic PC Sample packet generation">,
      Field<"EXTTRCENA", 16, 1, ReadWrite, "Enables generation of Exception Trace packets">,
      Field<"CPIEVTENA", 17, 1, ReadWrite, "Enables DWT_CPICNT counter">,
      Field<"EXCEVTENA", 18, 1, ReadWrite, "Enables DWT_EXCCNT counter">,
      Field<"SLEEPEVTENA", 19, 1, ReadWrite, "Enable DWT_SLEEPCNT counter">,
      Field<"LSUEVTENA", 20, 1, ReadWrite, "Enables DWT_LSUCNT counter">,
      Field<"FOLDEVTENA", 21, 1, ReadWrite, "Enables DWT_FOLDCNT counter">,
      Field<"CYCEVTENA", 22, 1, ReadWrite, "Enables Event Counter packet generation on POSTCNT underflow">,
      Field<"CYCDISS", 23, 1, ReadWrite, "Controls whether the cycle counter is disabled in Secure state">,
      Field<"NOPRFCNT", 24, 1, Read, "Indicates whether the implementation does not include the profiling counters">,
      Field<"NOCYCCNT", 25, 1, Read, "Indicates whether the implementation does not include a cycle counter">,
      Field<"NOEXTTRIG", 26, 1, Read, "Reserved, RAZ">,
      Field<"NOTRCPKT", 27, 1, Read, "Indicates whether the implementation does not support trace">,
      Field<"NUMCOMP", 28, 4, Read, "Number of DWT comparators implemented">,
    ], "Provides configuration and status information for the DWT unit, and used to control features of the unit">,
    Register<"DWT_CYCCNT", 0x1004, 32, [
      Field<"CYCCNT", 0, 32, ReadWrite, "Increments one on each processor clock cycle when DWT_CTRL.CYCCNTENA == 1 and DEMCR.TRCENA == 1. On overflow, CYCCNT wraps to zero">,
    ], "Shows or sets the value of the processor cycle counter, CYCCNT">,
    Register<"DWT_EXCCNT", 0x100c, 32, [
      Field<"EXCCNT", 0, 8, ReadWrite, "Counts one on each cycle when all of the following are true: - DWT_CTRL.EXCEVTENA == 1 and DEMCR.TRCENA == 1. - No instruction is executed, see DWT_CPICNT. - An exception-entry or exception-exit related operation is in progress. - Either SecureNoninvasiveDebugAllowed() == TRUE, or NS-Req for the operation is set to Non-secure and NoninvasiveDebugAllowed() == TRUE.">,
    ], "Counts the total cycles spent in exception processing">,
    Register<"DWT_LSUCNT", 0x1014, 32, [
      Field<"LSUCNT", 0, 8, ReadWrite, "Counts one on each cycle when all of the following are true: - DWT_CTRL.LSUEVTENA == 1 and DEMCR.TRCENA == 1. - No instruction is executed, see DWT_CPICNT. - No exception-entry or exception-exit operation is in progress, see DWT_EXCCNT. - A load-store operation is in progress. - Either SecureNoninvasiveDebugAllowed() == TRUE, or NS-Req for the operation is set to Non-secure and NoninvasiveDebugAllowed() == TRUE.">,
    ], "Increments on the additional cycles required to execute all load or store instructions">,
    Register<"DWT_FOLDCNT", 0x1018, 32, [
      Field<"FOLDCNT", 0, 8, ReadWrite, "Counts on each cycle when all of the following are true: - DWT_CTRL.FOLDEVTENA == 1 and DEMCR.TRCENA == 1. - At least two instructions are executed, see DWT_CPICNT. - Either SecureNoninvasiveDebugAllowed() == TRUE, or the PE is in Non-secure state and NoninvasiveDebugAllowed() == TRUE. The counter is incremented by the number of instructions executed, minus one">,
    ], "Increments on the additional cycles required to execute all load or store instructions">,
    Register<"DWT_COMP0", 0x1020, 32, [
      Field<"DWT_COMP0", 0, 32, ReadWrite>,
    ], "Provides a reference value for use by watchpoint comparator 0">,
    Register<"DWT_FUNCTION0", 0x1028, 32, [
      Field<"MATCH", 0, 4, ReadWrite, "Controls the type of match generated by this comparator">,
      Field<"ACTION", 4, 2, ReadWrite, "Defines the action on a match. This field is ignored and the comparator generates no actions if it is disabled by MATCH">,
      Field<"DATAVSIZE", 10, 2, ReadWrite, "Defines the size of the object being watched for by Data Value and Data Address comparators">,
      Field<"MATCHED", 24, 1, Read, "Set to 1 when the comparator matches">,
      Field<"ID", 27, 5, Read, "Identifies the capabilities for MATCH for comparator *n">,
    ], "Controls the operation of watchpoint comparator 0">,
    Register<"DWT_COMP1", 0x1030, 32, [
      Field<"DWT_COMP1", 0, 32, ReadWrite>,
    ], "Provides a reference value for use by watchpoint comparator 1">,
    Register<"DWT_FUNCTION1", 0x1038, 32, [
      Field<"MATCH", 0, 4, ReadWrite, "Controls the type of match generated by this comparator">,
      Field<"ACTION", 4, 2, ReadWrite, "Defines the action on a match. This field is ignored and the comparator generates no actions if it is disabled by MATCH">,
      Field<"DATAVSIZE", 10, 2, ReadWrite, "Defines the size of the object being watched for by Data Value and Data Address comparators">,
      Field<"MATCHED", 24, 1, Read, "Set to 1 when the comparator matches">,
      Field<"ID", 27, 5, Read, "Identifies the capabilities for MATCH for comparator *n">,
    ], "Controls the operation of watchpoint comparator 1">,
    Register<"DWT_COMP2", 0x1040, 32, [
      Field<"DWT_COMP2", 0, 32, ReadWrite>,
    ], "Provides a reference value for use by watchpoint comparator 2">,
    Register<"DWT_FUNCTION2", 0x1048, 32, [
      Field<"MATCH", 0, 4, ReadWrite, "Controls the type of match generated by this comparator">,
      Field<"ACTION", 4, 2, ReadWrite, "Defines the action on a match. This field is ignored and the comparator generates no actions if it is disabled by MATCH">,
      Field<"DATAVSIZE", 10, 2, ReadWrite, "Defines the size of the object being watched for by Data Value and Data Address comparators">,
      Field<"MATCHED", 24, 1, Read, "Set to 1 when the comparator matches">,
      Field<"ID", 27, 5, Read, "Identifies the capabilities for MATCH for comparator *n">,
    ], "Controls the operation of watchpoint comparator 2">,
    Register<"DWT_COMP3", 0x1050, 32, [
      Field<"DWT_COMP3", 0, 32, ReadWrite>,
    ], "Provides a reference value for use by watchpoint comparator 3">,
    Register<"DWT_FUNCTION3", 0x1058, 32, [
      Field<"MATCH", 0, 4, ReadWrite, "Controls the type of match generated by this comparator">,
      Field<"ACTION", 4, 2, ReadWrite, "Defines the action on a match. This field is ignored and the comparator generates no actions if it is disabled by MATCH">,
      Field<"DATAVSIZE", 10, 2, ReadWrite, "Defines the size of the object being watched for by Data Value and Data Address comparators">,
      Field<"MATCHED", 24, 1, Read, "Set to 1 when the comparator matches">,
      Field<"ID", 27, 5, Read, "Identifies the capabilities for MATCH for comparator *n">,
    ], "Controls the operation of watchpoint comparator 3">,
    Register<"DWT_DEVARCH", 0x1fbc, 32, [
      Field<"ARCHPART", 0, 12, Read, "Defines the architecture of the component">,
      Field<"ARCHVER", 12, 4, Read, "Defines the architecture version of the component">,
      Field<"REVISION", 16, 4, Read, "Defines the architecture revision of the component">,
      Field<"PRESENT", 20, 1, Read, "Defines that the DEVARCH register is present">,
      Field<"ARCHITECT", 21, 11, Read, "Defines the architect of the component. Bits [31:28] are the JEP106 continuation code (JEP106 bank ID, minus 1) and bits [27:21] are the JEP106 ID code.">,
    ], "Provides CoreSight discovery information for the DWT">,
    Register<"DWT_DEVTYPE", 0x1fcc, 32, [
      Field<"MAJOR", 0, 4, Read, "Component major type">,
      Field<"SUB", 4, 4, Read, "Component sub-type">,
    ], "Provides CoreSight discovery information for the DWT">,
    Register<"DWT_PIDR4", 0x1fd0, 32, [
      Field<"DES_2", 0, 4, Read, "See CoreSight Architecture Specification">,
      Field<"SIZE", 4, 4, Read, "See CoreSight Architecture Specification">,
    ], "Provides CoreSight discovery information for the DWT">,
    Register<"DWT_PIDR5", 0x1fd4, 32, [
    ], "Provides CoreSight discovery information for the DWT">,
    Register<"DWT_PIDR6", 0x1fd8, 32, [
    ], "Provides CoreSight discovery information for the DWT">,
    Register<"DWT_PIDR7", 0x1fdc, 32, [
    ], "Provides CoreSight discovery information for the DWT">,
    Register<"DWT_PIDR0", 0x1fe0, 32, [
      Field<"PART_0", 0, 8, Read, "See CoreSight Architecture Specification">,
    ], "Provides CoreSight discovery information for the DWT">,
    Register<"DWT_PIDR1", 0x1fe4, 32, [
      Field<"PART_1", 0, 4, Read, "See CoreSight Architecture Specification">,
      Field<"DES_0", 4, 4, Read, "See CoreSight Architecture Specification">,
    ], "Provides CoreSight discovery information for the DWT">,
    Register<"DWT_PIDR2", 0x1fe8, 32, [
      Field<"DES_1", 0, 3, Read, "See CoreSight Architecture Specification">,
      Field<"JEDEC", 3, 1, Read, "See CoreSight Architecture Specification">,
      Field<"REVISION", 4, 4, Read, "See CoreSight Architecture Specification">,
    ], "Provides CoreSight discovery information for the DWT">,
    Register<"DWT_PIDR3", 0x1fec, 32, [
      Field<"CMOD", 0, 4, Read, "See CoreSight Architecture Specification">,
      Field<"REVAND", 4, 4, Read, "See CoreSight Architecture Specification">,
    ], "Provides CoreSight discovery information for the DWT">,
    Register<"DWT_CIDR0", 0x1ff0, 32, [
      Field<"PRMBL_0", 0, 8, Read, "See CoreSight Architecture Specification">,
    ], "Provides CoreSight discovery information for the DWT">,
    Register<"DWT_CIDR1", 0x1ff4, 32, [
      Field<"PRMBL_1", 0, 4, Read, "See CoreSight Architecture Specification">,
      Field<"CLASS", 4, 4, Read, "See CoreSight Architecture Specification">,
    ], "Provides CoreSight discovery information for the DWT">,
    Register<"DWT_CIDR2", 0x1ff8, 32, [
      Field<"PRMBL_2", 0, 8, Read, "See CoreSight Architecture Specification">,
    ], "Provides CoreSight discovery information for the DWT">,
    Register<"DWT_CIDR3", 0x1ffc, 32, [
      Field<"PRMBL_3", 0, 8, Read, "See CoreSight Architecture Specification">,
    ], "Provides CoreSight discovery information for the DWT">,
    Register<"FP_CTRL", 0x2000, 32, [
      Field<"ENABLE", 0, 1, ReadWrite, "Enables the FPB">,
      Field<"KEY", 1, 1, ReadWrite, "Writes to the FP_CTRL are ignored unless KEY is concurrently written to one">,
      Field<"NUM_CODE_7_4", 4, 4, Read, "Indicates the number of implemented instruction address comparators. Zero indicates no Instruction Address comparators are implemented. The Instruction Address comparators are numbered from 0 to NUM_CODE - 1">,
      Field<"NUM_LIT", 8, 4, Read, "Indicates the number of implemented literal address comparators. The Literal Address comparators are numbered from NUM_CODE to NUM_CODE + NUM_LIT - 1">,
      Field<"NUM_CODE_14_12", 12, 3, Read, "Indicates the number of implemented instruction address comparators. Zero indicates no Instruction Address comparators are implemented. The Instruction Address comparators are numbered from 0 to NUM_CODE - 1">,
      Field<"REV", 28, 4, Read, "Flash Patch and Breakpoint Unit architecture revision">,
    ], "Provides FPB implementation information, and the global enable for the FPB unit">,
    Register<"FP_REMAP", 0x2004, 32, [
      Field<"REMAP", 5, 24, Read, "Holds the bits[28:5] of the Flash Patch remap address">,
      Field<"RMPSPT", 29, 1, Read, "Indicates whether the FPB unit supports the Flash Patch remap function">,
    ], "Indicates whether the implementation supports Flash Patch remap and, if it does, holds the target address for remap">,
    Register<"FP_COMP0", 0x2008, 32, [
      Field<"BE", 0, 1, ReadWrite, "Selects between flashpatch and breakpoint functionality">,
    ], "Holds an address for comparison. The effect of the match depends on the configuration of the FPB and whether the comparator is an instruction address comparator or a literal address comparator">,
    Register<"FP_COMP1", 0x200c, 32, [
      Field<"BE", 0, 1, ReadWrite, "Selects between flashpatch and breakpoint functionality">,
    ], "Holds an address for comparison. The effect of the match depends on the configuration of the FPB and whether the comparator is an instruction address comparator or a literal address comparator">,
    Register<"FP_COMP2", 0x2010, 32, [
      Field<"BE", 0, 1, ReadWrite, "Selects between flashpatch and breakpoint functionality">,
    ], "Holds an address for comparison. The effect of the match depends on the configuration of the FPB and whether the comparator is an instruction address comparator or a literal address comparator">,
    Register<"FP_COMP3", 0x2014, 32, [
      Field<"BE", 0, 1, ReadWrite, "Selects between flashpatch and breakpoint functionality">,
    ], "Holds an address for comparison. The effect of the match depends on the configuration of the FPB and whether the comparator is an instruction address comparator or a literal address comparator">,
    Register<"FP_COMP4", 0x2018, 32, [
      Field<"BE", 0, 1, ReadWrite, "Selects between flashpatch and breakpoint functionality">,
    ], "Holds an address for comparison. The effect of the match depends on the configuration of the FPB and whether the comparator is an instruction address comparator or a literal address comparator">,
    Register<"FP_COMP5", 0x201c, 32, [
      Field<"BE", 0, 1, ReadWrite, "Selects between flashpatch and breakpoint functionality">,
    ], "Holds an address for comparison. The effect of the match depends on the configuration of the FPB and whether the comparator is an instruction address comparator or a literal address comparator">,
    Register<"FP_COMP6", 0x2020, 32, [
      Field<"BE", 0, 1, ReadWrite, "Selects between flashpatch and breakpoint functionality">,
    ], "Holds an address for comparison. The effect of the match depends on the configuration of the FPB and whether the comparator is an instruction address comparator or a literal address comparator">,
    Register<"FP_COMP7", 0x2024, 32, [
      Field<"BE", 0, 1, ReadWrite, "Selects between flashpatch and breakpoint functionality">,
    ], "Holds an address for comparison. The effect of the match depends on the configuration of the FPB and whether the comparator is an instruction address comparator or a literal address comparator">,
    Register<"FP_DEVARCH", 0x2fbc, 32, [
      Field<"ARCHPART", 0, 12, Read, "Defines the architecture of the component">,
      Field<"ARCHVER", 12, 4, Read, "Defines the architecture version of the component">,
      Field<"REVISION", 16, 4, Read, "Defines the architecture revision of the component">,
      Field<"PRESENT", 20, 1, Read, "Defines that the DEVARCH register is present">,
      Field<"ARCHITECT", 21, 11, Read, "Defines the architect of the component. Bits [31:28] are the JEP106 continuation code (JEP106 bank ID, minus 1) and bits [27:21] are the JEP106 ID code.">,
    ], "Provides CoreSight discovery information for the FPB">,
    Register<"FP_DEVTYPE", 0x2fcc, 32, [
      Field<"MAJOR", 0, 4, Read, "Component major type">,
      Field<"SUB", 4, 4, Read, "Component sub-type">,
    ], "Provides CoreSight discovery information for the FPB">,
    Register<"FP_PIDR4", 0x2fd0, 32, [
      Field<"DES_2", 0, 4, Read, "See CoreSight Architecture Specification">,
      Field<"SIZE", 4, 4, Read, "See CoreSight Architecture Specification">,
    ], "Provides CoreSight discovery information for the FP">,
    Register<"FP_PIDR5", 0x2fd4, 32, [
    ], "Provides CoreSight discovery information for the FP">,
    Register<"FP_PIDR6", 0x2fd8, 32, [
    ], "Provides CoreSight discovery information for the FP">,
    Register<"FP_PIDR7", 0x2fdc, 32, [
    ], "Provides CoreSight discovery information for the FP">,
    Register<"FP_PIDR0", 0x2fe0, 32, [
      Field<"PART_0", 0, 8, Read, "See CoreSight Architecture Specification">,
    ], "Provides CoreSight discovery information for the FP">,
    Register<"FP_PIDR1", 0x2fe4, 32, [
      Field<"PART_1", 0, 4, Read, "See CoreSight Architecture Specification">,
      Field<"DES_0", 4, 4, Read, "See CoreSight Architecture Specification">,
    ], "Provides CoreSight discovery information for the FP">,
    Register<"FP_PIDR2", 0x2fe8, 32, [
      Field<"DES_1", 0, 3, Read, "See CoreSight Architecture Specification">,
      Field<"JEDEC", 3, 1, Read, "See CoreSight Architecture Specification">,
      Field<"REVISION", 4, 4, Read, "See CoreSight Architecture Specification">,
    ], "Provides CoreSight discovery information for the FP">,
    Register<"FP_PIDR3", 0x2fec, 32, [
      Field<"CMOD", 0, 4, Read, "See CoreSight Architecture Specification">,
      Field<"REVAND", 4, 4, Read, "See CoreSight Architecture Specification">,
    ], "Provides CoreSight discovery information for the FP">,
    Register<"FP_CIDR0", 0x2ff0, 32, [
      Field<"PRMBL_0", 0, 8, Read, "See CoreSight Architecture Specification">,
    ], "Provides CoreSight discovery information for the FP">,
    Register<"FP_CIDR1", 0x2ff4, 32, [
      Field<"PRMBL_1", 0, 4, Read, "See CoreSight Architecture Specification">,
      Field<"CLASS", 4, 4, Read, "See CoreSight Architecture Specification">,
    ], "Provides CoreSight discovery information for the FP">,
    Register<"FP_CIDR2", 0x2ff8, 32, [
      Field<"PRMBL_2", 0, 8, Read, "See CoreSight Architecture Specification">,
    ], "Provides CoreSight discovery information for the FP">,
    Register<"FP_CIDR3", 0x2ffc, 32, [
      Field<"PRMBL_3", 0, 8, Read, "See CoreSight Architecture Specification">,
    ], "Provides CoreSight discovery information for the FP">,
    Register<"ICTR", 0xe004, 32, [
      Field<"INTLINESNUM", 0, 4, Read, "Indicates the number of the highest implemented register in each of the NVIC control register sets, or in the case of NVIC_IPR*n, 4×INTLINESNUM">,
    ], "Provides information about the interrupt controller">,
    Register<"ACTLR", 0xe008, 32, [
      Field<"DISMCYCINT", 0, 1, ReadWrite, "Disable dual-issue.">,
      Field<"DISFOLD", 2, 1, ReadWrite, "Disable dual-issue.">,
      Field<"DISOOFP", 9, 1, ReadWrite, "Disable out-of-order FP instruction completion">,
      Field<"FPEXCODIS", 10, 1, ReadWrite, "Disable FPU exception outputs">,
      Field<"DISITMATBFLUSH", 12, 1, ReadWrite, "Disable ATB Flush">,
      Field<"EXTEXCLALL", 29, 1, ReadWrite, "External Exclusives Allowed with no MPU">,
    ], "Provides IMPLEMENTATION DEFINED configuration and control options">,
    Register<"SYST_CSR", 0xe010, 32, [
      Field<"ENABLE", 0, 1, ReadWrite, "Enable SysTick counter: 0 = Counter disabled. 1 = Counter enabled.">,
      Field<"TICKINT", 1, 1, ReadWrite, "Enables SysTick exception request: 0 = Counting down to zero does not assert the SysTick exception request. 1 = Counting down to zero to asserts the SysTick exception request.">,
      Field<"CLKSOURCE", 2, 1, ReadWrite, "SysTick clock source. Always reads as one if SYST_CALIB reports NOREF. Selects the SysTick timer clock source: 0 = External reference clock. 1 = Processor clock.">,
      Field<"COUNTFLAG", 16, 1, ReadClear, "Returns 1 if timer counted to 0 since last time this was read. Clears on read by application or debugger.">,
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
    Register<"NVIC_ISER0", 0xe100, 32, [
      Field<"SETENA", 0, 32, ReadWriteOneToSet, "For SETENA[m] in NVIC_ISER*n, indicates whether interrupt 32*n + m is enabled">,
    ], "Enables or reads the enabled state of each group of 32 interrupts">,
    Register<"NVIC_ISER1", 0xe104, 32, [
      Field<"SETENA", 0, 32, ReadWriteOneToSet, "For SETENA[m] in NVIC_ISER*n, indicates whether interrupt 32*n + m is enabled">,
    ], "Enables or reads the enabled state of each group of 32 interrupts">,
    Register<"NVIC_ICER0", 0xe180, 32, [
      Field<"CLRENA", 0, 32, ReadWriteOneToClear, "For CLRENA[m] in NVIC_ICER*n, indicates whether interrupt 32*n + m is enabled">,
    ], "Clears or reads the enabled state of each group of 32 interrupts">,
    Register<"NVIC_ICER1", 0xe184, 32, [
      Field<"CLRENA", 0, 32, ReadWriteOneToClear, "For CLRENA[m] in NVIC_ICER*n, indicates whether interrupt 32*n + m is enabled">,
    ], "Clears or reads the enabled state of each group of 32 interrupts">,
    Register<"NVIC_ISPR0", 0xe200, 32, [
      Field<"SETPEND", 0, 32, ReadWriteOneToSet, "For SETPEND[m] in NVIC_ISPR*n, indicates whether interrupt 32*n + m is pending">,
    ], "Enables or reads the pending state of each group of 32 interrupts">,
    Register<"NVIC_ISPR1", 0xe204, 32, [
      Field<"SETPEND", 0, 32, ReadWriteOneToSet, "For SETPEND[m] in NVIC_ISPR*n, indicates whether interrupt 32*n + m is pending">,
    ], "Enables or reads the pending state of each group of 32 interrupts">,
    Register<"NVIC_ICPR0", 0xe280, 32, [
      Field<"CLRPEND", 0, 32, ReadWriteOneToClear, "For CLRPEND[m] in NVIC_ICPR*n, indicates whether interrupt 32*n + m is pending">,
    ], "Clears or reads the pending state of each group of 32 interrupts">,
    Register<"NVIC_ICPR1", 0xe284, 32, [
      Field<"CLRPEND", 0, 32, ReadWriteOneToClear, "For CLRPEND[m] in NVIC_ICPR*n, indicates whether interrupt 32*n + m is pending">,
    ], "Clears or reads the pending state of each group of 32 interrupts">,
    Register<"NVIC_IABR0", 0xe300, 32, [
      Field<"ACTIVE", 0, 32, ReadWrite, "For ACTIVE[m] in NVIC_IABR*n, indicates the active state for interrupt 32*n+m">,
    ], "For each group of 32 interrupts, shows the active state of each interrupt">,
    Register<"NVIC_IABR1", 0xe304, 32, [
      Field<"ACTIVE", 0, 32, ReadWrite, "For ACTIVE[m] in NVIC_IABR*n, indicates the active state for interrupt 32*n+m">,
    ], "For each group of 32 interrupts, shows the active state of each interrupt">,
    Register<"NVIC_ITNS0", 0xe380, 32, [
      Field<"ITNS", 0, 32, ReadWrite, "For ITNS[m] in NVIC_ITNS*n, `IAAMO the target Security state for interrupt 32*n+m">,
    ], "For each group of 32 interrupts, determines whether each interrupt targets Non-secure or Secure state">,
    Register<"NVIC_ITNS1", 0xe384, 32, [
      Field<"ITNS", 0, 32, ReadWrite, "For ITNS[m] in NVIC_ITNS*n, `IAAMO the target Security state for interrupt 32*n+m">,
    ], "For each group of 32 interrupts, determines whether each interrupt targets Non-secure or Secure state">,
    Register<"NVIC_IPR0", 0xe400, 32, [
      Field<"PRI_N0", 4, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N1", 12, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N2", 20, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N3", 28, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt">,
    ], "Sets or reads interrupt priorities">,
    Register<"NVIC_IPR1", 0xe404, 32, [
      Field<"PRI_N0", 4, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N1", 12, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N2", 20, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N3", 28, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt">,
    ], "Sets or reads interrupt priorities">,
    Register<"NVIC_IPR2", 0xe408, 32, [
      Field<"PRI_N0", 4, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N1", 12, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N2", 20, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N3", 28, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt">,
    ], "Sets or reads interrupt priorities">,
    Register<"NVIC_IPR3", 0xe40c, 32, [
      Field<"PRI_N0", 4, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N1", 12, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N2", 20, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N3", 28, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt">,
    ], "Sets or reads interrupt priorities">,
    Register<"NVIC_IPR4", 0xe410, 32, [
      Field<"PRI_N0", 4, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N1", 12, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N2", 20, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N3", 28, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt">,
    ], "Sets or reads interrupt priorities">,
    Register<"NVIC_IPR5", 0xe414, 32, [
      Field<"PRI_N0", 4, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N1", 12, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N2", 20, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N3", 28, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt">,
    ], "Sets or reads interrupt priorities">,
    Register<"NVIC_IPR6", 0xe418, 32, [
      Field<"PRI_N0", 4, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N1", 12, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N2", 20, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N3", 28, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt">,
    ], "Sets or reads interrupt priorities">,
    Register<"NVIC_IPR7", 0xe41c, 32, [
      Field<"PRI_N0", 4, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N1", 12, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N2", 20, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N3", 28, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt">,
    ], "Sets or reads interrupt priorities">,
    Register<"NVIC_IPR8", 0xe420, 32, [
      Field<"PRI_N0", 4, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N1", 12, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N2", 20, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N3", 28, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt">,
    ], "Sets or reads interrupt priorities">,
    Register<"NVIC_IPR9", 0xe424, 32, [
      Field<"PRI_N0", 4, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N1", 12, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N2", 20, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N3", 28, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt">,
    ], "Sets or reads interrupt priorities">,
    Register<"NVIC_IPR10", 0xe428, 32, [
      Field<"PRI_N0", 4, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N1", 12, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N2", 20, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N3", 28, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt">,
    ], "Sets or reads interrupt priorities">,
    Register<"NVIC_IPR11", 0xe42c, 32, [
      Field<"PRI_N0", 4, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N1", 12, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N2", 20, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N3", 28, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt">,
    ], "Sets or reads interrupt priorities">,
    Register<"NVIC_IPR12", 0xe430, 32, [
      Field<"PRI_N0", 4, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N1", 12, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N2", 20, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N3", 28, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt">,
    ], "Sets or reads interrupt priorities">,
    Register<"NVIC_IPR13", 0xe434, 32, [
      Field<"PRI_N0", 4, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N1", 12, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N2", 20, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N3", 28, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt">,
    ], "Sets or reads interrupt priorities">,
    Register<"NVIC_IPR14", 0xe438, 32, [
      Field<"PRI_N0", 4, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N1", 12, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N2", 20, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N3", 28, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt">,
    ], "Sets or reads interrupt priorities">,
    Register<"NVIC_IPR15", 0xe43c, 32, [
      Field<"PRI_N0", 4, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N1", 12, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N2", 20, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt">,
      Field<"PRI_N3", 28, 4, ReadWrite, "For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt">,
    ], "Sets or reads interrupt priorities">,
    Register<"CPUID", 0xed00, 32, [
      Field<"REVISION", 0, 4, Read, "IMPLEMENTATION DEFINED revision number for the device">,
      Field<"PARTNO", 4, 12, Read, "IMPLEMENTATION DEFINED primary part number for the device">,
      Field<"ARCHITECTURE", 16, 4, Read, "Defines the Architecture implemented by the PE">,
      Field<"VARIANT", 20, 4, Read, "IMPLEMENTATION DEFINED variant number. Typically, this field is used to distinguish between different product variants, or major revisions of a product">,
      Field<"IMPLEMENTER", 24, 8, Read, "This field must hold an implementer code that has been assigned by ARM">,
    ], "Provides identification information for the PE, including an implementer code for the device and a device ID number">,
    Register<"ICSR", 0xed04, 32, [
      Field<"VECTACTIVE", 0, 9, Read, "The exception number of the current executing exception">,
      Field<"RETTOBASE", 11, 1, Read, "In Handler mode, indicates whether there is more than one active exception">,
      Field<"VECTPENDING", 12, 9, Read, "The exception number of the highest priority pending and enabled interrupt">,
      Field<"ISRPENDING", 22, 1, Read, "Indicates whether an external interrupt, generated by the NVIC, is pending">,
      Field<"ISRPREEMPT", 23, 1, Read, "Indicates whether a pending exception will be serviced on exit from debug halt state">,
      Field<"STTNS", 24, 1, ReadWrite, "Controls whether in a single SysTick implementation, the SysTick is Secure or Non-secure">,
      Field<"PENDSTCLR", 25, 1, WriteOneToClear, "Allows the SysTick exception pend state to be cleared `FTSSS">,
      Field<"PENDSTSET", 26, 1, ReadWriteOneToSet, "Indicates whether the SysTick `FTSSS exception is pending">,
      Field<"PENDSVCLR", 27, 1, WriteOneToClear, "Allows the PendSV exception pend state to be cleared `FTSSS">,
      Field<"PENDSVSET", 28, 1, ReadWriteOneToSet, "Indicates whether the PendSV `FTSSS exception is pending">,
      Field<"PENDNMICLR", 30, 1, WriteOneToClear, "Allows the NMI exception pend state to be cleared">,
      Field<"PENDNMISET", 31, 1, ReadWriteOneToSet, "Indicates whether the NMI exception is pending">,
    ], "Controls and provides status information for NMI, PendSV, SysTick and interrupts">,
    Register<"VTOR", 0xed08, 32, [
      Field<"TBLOFF", 7, 25, ReadWrite, "Vector table base offset field. It contains bits[31:7] of the offset of the table base from the bottom of the memory map.">,
    ], "The VTOR indicates the offset of the vector table base address from memory address 0x00000000.">,
    Register<"AIRCR", 0xed0c, 32, [
      Field<"VECTCLRACTIVE", 1, 1, ReadWrite, "Clears all active state information for fixed and configurable exceptions. This bit: is self-clearing, can only be set by the DAP when the core is halted. When set: clears all active exception status of the processor, forces a return to Thread mode, forces an IPSR of 0. A debugger must re-initialize the stack.">,
      Field<"SYSRESETREQ", 2, 1, ReadWrite, "This resets only the core on which SYSRESETREQ is asserted, and not the wider system.">,
      Field<"SYSRESETREQS", 3, 1, ReadWrite, "System reset request, Secure state only. 0 SYSRESETREQ functionality is available to both Security states. 1 SYSRESETREQ functionality is only available to Secure state.">,
      Field<"PRIGROUP", 8, 3, ReadWrite, "Interrupt priority grouping field. This field determines the split of group priority from subpriority. See https://developer.arm.com/documentation/100235/0004/the-cortex-m33-peripherals/system-control-block/application-interrupt-and-reset-control-register?lang=en">,
      Field<"BFHFNMINS", 13, 1, ReadWrite, "BusFault, HardFault, and NMI Non-secure enable. 0 BusFault, HardFault, and NMI are Secure. 1 BusFault and NMI are Non-secure and exceptions can target Non-secure HardFault.">,
      Field<"PRIS", 14, 1, ReadWrite, "Prioritize Secure exceptions. The value of this bit defines whether Secure exception priority boosting is enabled. 0 Priority ranges of Secure and Non-secure exceptions are identical. 1 Non-secure exceptions are de-prioritized.">,
      Field<"ENDIANESS", 15, 1, Read, "Data endianness implemented: 0 = Little-endian.">,
      Field<"VECTKEY", 16, 16, ReadWrite, "Register key: Reads as Unknown On writes, write 0x05FA to VECTKEY, otherwise the write is ignored.">,
    ], "Use the Application Interrupt and Reset Control Register to: determine data endianness, clear all active state information from debug halt mode, request a system reset.">,
    Register<"SCR", 0xed10, 32, [
      Field<"SLEEPONEXIT", 1, 1, ReadWrite, "Indicates sleep-on-exit when returning from Handler mode to Thread mode: 0 = Do not sleep when returning to Thread mode. 1 = Enter sleep, or deep sleep, on return from an ISR to Thread mode. Setting this bit to 1 enables an interrupt driven application to avoid returning to an empty main application.">,
      Field<"SLEEPDEEP", 2, 1, ReadWrite, "Controls whether the processor uses sleep or deep sleep as its low power mode: 0 = Sleep. 1 = Deep sleep.">,
      Field<"SLEEPDEEPS", 3, 1, ReadWrite, "0 SLEEPDEEP is available to both security states 1 SLEEPDEEP is only available to Secure state">,
      Field<"SEVONPEND", 4, 1, ReadWrite, "Send Event on Pending bit: 0 = Only enabled interrupts or events can wakeup the processor, disabled interrupts are excluded. 1 = Enabled events and all interrupts, including disabled interrupts, can wakeup the processor. When an event or interrupt becomes pending, the event signal wakes up the processor from WFE. If the processor is not waiting for an event, the event is registered and affects the next WFE. The processor also wakes up on execution of an SEV instruction or an external event.">,
    ], "System Control Register. Use the System Control Register for power-management functions: signal to the system when the processor can enter a low power state, control how the processor enters and exits low power states.">,
    Register<"CCR", 0xed14, 32, [
      Field<"RES1_1", 0, 1, Read, "Reserved, RES1">,
      Field<"USERSETMPEND", 1, 1, ReadWrite, "Determines whether unprivileged accesses are permitted to pend interrupts via the STIR">,
      Field<"UNALIGN_TRP", 3, 1, ReadWrite, "Controls the trapping of unaligned word or halfword accesses">,
      Field<"DIV_0_TRP", 4, 1, ReadWrite, "Controls the generation of a DIVBYZERO UsageFault when attempting to perform integer division by zero">,
      Field<"BFHFNMIGN", 8, 1, ReadWrite, "Determines the effect of precise BusFaults on handlers running at a requested priority less than 0">,
      Field<"RES1", 9, 1, Read, "Reserved, RES1">,
      Field<"STKOFHFNMIGN", 10, 1, ReadWrite, "Controls the effect of a stack limit violation while executing at a requested priority less than 0">,
      Field<"DC", 16, 1, Read, "Enables data caching of all data accesses to Normal memory `FTSSS">,
      Field<"IC", 17, 1, Read, "This is a global enable bit for instruction caches in the selected Security state">,
      Field<"BP", 18, 1, Read, "Enables program flow prediction `FTSSS">,
    ], "Sets or returns configuration and control data">,
    Register<"SHPR1", 0xed18, 32, [
      Field<"PRI_4_3", 5, 3, ReadWrite, "Priority of system handler 4, SecureFault">,
      Field<"PRI_5_3", 13, 3, ReadWrite, "Priority of system handler 5, SecureFault">,
      Field<"PRI_6_3", 21, 3, ReadWrite, "Priority of system handler 6, SecureFault">,
      Field<"PRI_7_3", 29, 3, ReadWrite, "Priority of system handler 7, SecureFault">,
    ], "Sets or returns priority for system handlers 4 - 7">,
    Register<"SHPR2", 0xed1c, 32, [
      Field<"PRI_8", 0, 8, Read, "Reserved, RES0">,
      Field<"PRI_9", 8, 8, Read, "Reserved, RES0">,
      Field<"PRI_10", 16, 8, Read, "Reserved, RES0">,
      Field<"PRI_11_3", 29, 3, ReadWrite, "Priority of system handler 11, SecureFault">,
    ], "Sets or returns priority for system handlers 8 - 11">,
    Register<"SHPR3", 0xed20, 32, [
      Field<"PRI_12_3", 5, 3, ReadWrite, "Priority of system handler 12, SecureFault">,
      Field<"PRI_13", 8, 8, Read, "Reserved, RES0">,
      Field<"PRI_14_3", 21, 3, ReadWrite, "Priority of system handler 14, SecureFault">,
      Field<"PRI_15_3", 29, 3, ReadWrite, "Priority of system handler 15, SecureFault">,
    ], "Sets or returns priority for system handlers 12 - 15">,
    Register<"SHCSR", 0xed24, 32, [
      Field<"MEMFAULTACT", 0, 1, ReadWrite, "`IAAMO the active state of the MemManage exception `FTSSS">,
      Field<"BUSFAULTACT", 1, 1, ReadWrite, "`IAAMO the active state of the BusFault exception">,
      Field<"HARDFAULTACT", 2, 1, ReadWrite, "Indicates and allows limited modification of the active state of the HardFault exception `FTSSS">,
      Field<"USGFAULTACT", 3, 1, ReadWrite, "`IAAMO the active state of the UsageFault exception `FTSSS">,
      Field<"SECUREFAULTACT", 4, 1, ReadWrite, "`IAAMO the active state of the SecureFault exception">,
      Field<"NMIACT", 5, 1, ReadWrite, "`IAAMO the active state of the NMI exception">,
      Field<"SVCALLACT", 7, 1, ReadWrite, "`IAAMO the active state of the SVCall exception `FTSSS">,
      Field<"MONITORACT", 8, 1, ReadWrite, "`IAAMO the active state of the DebugMonitor exception">,
      Field<"PENDSVACT", 10, 1, ReadWrite, "`IAAMO the active state of the PendSV exception `FTSSS">,
      Field<"SYSTICKACT", 11, 1, ReadWrite, "`IAAMO the active state of the SysTick exception `FTSSS">,
      Field<"USGFAULTPENDED", 12, 1, ReadWrite, "The UsageFault exception is banked between Security states, `IAAMO the pending state of the UsageFault exception `FTSSS">,
      Field<"MEMFAULTPENDED", 13, 1, ReadWrite, "`IAAMO the pending state of the MemManage exception `FTSSS">,
      Field<"BUSFAULTPENDED", 14, 1, ReadWrite, "`IAAMO the pending state of the BusFault exception">,
      Field<"SVCALLPENDED", 15, 1, ReadWrite, "`IAAMO the pending state of the SVCall exception `FTSSS">,
      Field<"MEMFAULTENA", 16, 1, ReadWrite, "`DW the MemManage exception is enabled `FTSSS">,
      Field<"BUSFAULTENA", 17, 1, ReadWrite, "`DW the BusFault exception is enabled">,
      Field<"USGFAULTENA", 18, 1, ReadWrite, "`DW the UsageFault exception is enabled `FTSSS">,
      Field<"SECUREFAULTENA", 19, 1, ReadWrite, "`DW the SecureFault exception is enabled">,
      Field<"SECUREFAULTPENDED", 20, 1, ReadWrite, "`IAAMO the pending state of the SecureFault exception">,
      Field<"HARDFAULTPENDED", 21, 1, ReadWrite, "`IAAMO the pending state of the HardFault exception `CTTSSS">,
    ], "Provides access to the active and pending status of system exceptions">,
    Register<"CFSR", 0xed28, 32, [
      Field<"MMFSR", 0, 8, ReadWriteOneToClear, "Provides information on MemManage exceptions">,
      Field<"BFSR_IBUSERR", 8, 1, ReadWriteOneToClear, "Records whether a BusFault on an instruction prefetch has occurred">,
      Field<"BFSR_PRECISERR", 9, 1, ReadWriteOneToClear, "Records whether a precise data access error has occurred">,
      Field<"BFSR_IMPRECISERR", 10, 1, ReadWriteOneToClear, "Records whether an imprecise data access error has occurred">,
      Field<"BFSR_UNSTKERR", 11, 1, ReadWriteOneToClear, "Records whether a derived BusFault occurred during exception return unstacking">,
      Field<"BFSR_STKERR", 12, 1, ReadWriteOneToClear, "Records whether a derived BusFault occurred during exception entry stacking">,
      Field<"BFSR_LSPERR", 13, 1, ReadWriteOneToClear, "Records whether a BusFault occurred during FP lazy state preservation">,
      Field<"BFSR_BFARVALID", 15, 1, ReadWriteOneToClear, "Indicates validity of the contents of the BFAR register">,
      Field<"UFSR_UNDEFINSTR", 16, 1, ReadWriteOneToClear, "Sticky flag indicating whether an undefined instruction error has occurred">,
      Field<"UFSR_INVSTATE", 17, 1, ReadWriteOneToClear, "Sticky flag indicating whether an EPSR.T or EPSR.IT validity error has occurred">,
      Field<"UFSR_INVPC", 18, 1, ReadWriteOneToClear, "Sticky flag indicating whether an integrity check error has occurred">,
      Field<"UFSR_NOCP", 19, 1, ReadWriteOneToClear, "Sticky flag indicating whether a coprocessor disabled or not present error has occurred">,
      Field<"UFSR_STKOF", 20, 1, ReadWriteOneToClear, "Sticky flag indicating whether a stack overflow error has occurred">,
      Field<"UFSR_UNALIGNED", 24, 1, ReadWriteOneToClear, "Sticky flag indicating whether an unaligned access error has occurred">,
      Field<"UFSR_DIVBYZERO", 25, 1, ReadWriteOneToClear, "Sticky flag indicating whether an integer division by zero error has occurred">,
    ], "Contains the three Configurable Fault Status Registers. 31:16 UFSR: Provides information on UsageFault exceptions 15:8 BFSR: Provides information on BusFault exceptions 7:0 MMFSR: Provides information on MemManage exceptions">,
    Register<"HFSR", 0xed2c, 32, [
      Field<"VECTTBL", 1, 1, ReadWriteOneToClear, "Indicates when a fault has occurred because of a vector table read error on exception processing">,
      Field<"FORCED", 30, 1, ReadWriteOneToClear, "Indicates that a fault with configurable priority has been escalated to a HardFault exception, because it could not be made active, because of priority, or because it was disabled">,
      Field<"DEBUGEVT", 31, 1, ReadWriteOneToClear, "Indicates when a Debug event has occurred">,
    ], "Shows the cause of any HardFaults">,
    Register<"DFSR", 0xed30, 32, [
      Field<"HALTED", 0, 1, ReadWriteOneToClear, "Sticky flag indicating that a Halt request debug event or Step debug event has occurred">,
      Field<"BKPT", 1, 1, ReadWriteOneToClear, "Sticky flag indicating whether a Breakpoint debug event has occurred">,
      Field<"DWTTRAP", 2, 1, ReadWriteOneToClear, "Sticky flag indicating whether a Watchpoint debug event has occurred">,
      Field<"VCATCH", 3, 1, ReadWriteOneToClear, "Sticky flag indicating whether a Vector catch debug event has occurred">,
      Field<"EXTERNAL", 4, 1, ReadWriteOneToClear, "Sticky flag indicating whether an External debug request debug event has occurred">,
    ], "Shows which debug event occurred">,
    Register<"MMFAR", 0xed34, 32, [
      Field<"ADDRESS", 0, 32, ReadWrite, "This register is updated with the address of a location that produced a MemManage fault. The MMFSR shows the cause of the fault, and whether this field is valid. This field is valid only when MMFSR.MMARVALID is set, otherwise it is UNKNOWN">,
    ], "Shows the address of the memory location that caused an MPU fault">,
    Register<"BFAR", 0xed38, 32, [
      Field<"ADDRESS", 0, 32, ReadWrite, "This register is updated with the address of a location that produced a BusFault. The BFSR shows the reason for the fault. This field is valid only when BFSR.BFARVALID is set, otherwise it is UNKNOWN">,
    ], "Shows the address associated with a precise data access BusFault">,
    Register<"ID_PFR0", 0xed40, 32, [
      Field<"STATE0", 0, 4, Read, "A32 instruction set support">,
      Field<"STATE1", 4, 4, Read, "T32 instruction set support">,
    ], "Gives top-level information about the instruction set supported by the PE">,
    Register<"ID_PFR1", 0xed44, 32, [
      Field<"SECURITY", 4, 4, Read, "Identifies whether the Security Extension is implemented">,
      Field<"MPROGMOD", 8, 4, Read, "Identifies support for the M-Profile programmers' model support">,
    ], "Gives information about the programmers' model and Extensions support">,
    Register<"ID_DFR0", 0xed48, 32, [
      Field<"MPROFDBG", 20, 4, Read, "Indicates the supported M-profile debug architecture">,
    ], "Provides top level information about the debug system">,
    Register<"ID_AFR0", 0xed4c, 32, [
      Field<"IMPDEF0", 0, 4, Read, "IMPLEMENTATION DEFINED meaning">,
      Field<"IMPDEF1", 4, 4, Read, "IMPLEMENTATION DEFINED meaning">,
      Field<"IMPDEF2", 8, 4, Read, "IMPLEMENTATION DEFINED meaning">,
      Field<"IMPDEF3", 12, 4, Read, "IMPLEMENTATION DEFINED meaning">,
    ], "Provides information about the IMPLEMENTATION DEFINED features of the PE">,
    Register<"ID_MMFR0", 0xed50, 32, [
      Field<"PMSA", 4, 4, Read, "Indicates support for the protected memory system architecture (PMSA)">,
      Field<"OUTERSHR", 8, 4, Read, "Indicates the outermost shareability domain implemented">,
      Field<"SHARELVL", 12, 4, Read, "Indicates the number of shareability levels implemented">,
      Field<"TCM", 16, 4, Read, "Indicates support for tightly coupled memories (TCMs)">,
      Field<"AUXREG", 20, 4, Read, "Indicates support for Auxiliary Control Registers">,
    ], "Provides information about the implemented memory model and memory management support">,
    Register<"ID_MMFR1", 0xed54, 32, [
    ], "Provides information about the implemented memory model and memory management support">,
    Register<"ID_MMFR2", 0xed58, 32, [
      Field<"WFISTALL", 24, 4, Read, "Indicates the support for Wait For Interrupt (WFI) stalling">,
    ], "Provides information about the implemented memory model and memory management support">,
    Register<"ID_MMFR3", 0xed5c, 32, [
      Field<"CMAINTVA", 0, 4, Read, "Indicates the supported cache maintenance operations by address">,
      Field<"CMAINTSW", 4, 4, Read, "Indicates the supported cache maintenance operations by set/way">,
      Field<"BPMAINT", 8, 4, Read, "Indicates the supported branch predictor maintenance">,
    ], "Provides information about the implemented memory model and memory management support">,
    Register<"ID_ISAR0", 0xed60, 32, [
      Field<"BITCOUNT", 4, 4, Read, "Indicates the supported bit count instructions">,
      Field<"BITFIELD", 8, 4, Read, "Indicates the supported bit field instructions">,
      Field<"CMPBRANCH", 12, 4, Read, "Indicates the supported combined Compare and Branch instructions">,
      Field<"COPROC", 16, 4, Read, "Indicates the supported Coprocessor instructions">,
      Field<"DEBUG", 20, 4, Read, "Indicates the implemented Debug instructions">,
      Field<"DIVIDE", 24, 4, Read, "Indicates the supported Divide instructions">,
    ], "Provides information about the instruction set implemented by the PE">,
    Register<"ID_ISAR1", 0xed64, 32, [
      Field<"EXTEND", 12, 4, Read, "Indicates the implemented Extend instructions">,
      Field<"IFTHEN", 16, 4, Read, "Indicates the implemented If-Then instructions">,
      Field<"IMMEDIATE", 20, 4, Read, "Indicates the implemented for data-processing instructions with long immediates">,
      Field<"INTERWORK", 24, 4, Read, "Indicates the implemented Interworking instructions">,
    ], "Provides information about the instruction set implemented by the PE">,
    Register<"ID_ISAR2", 0xed68, 32, [
      Field<"LOADSTORE", 0, 4, Read, "Indicates the implemented additional load/store instructions">,
      Field<"MEMHINT", 4, 4, Read, "Indicates the implemented Memory Hint instructions">,
      Field<"MULTIACCESSINT", 8, 4, Read, "Indicates the support for interruptible multi-access instructions">,
      Field<"MULT", 12, 4, Read, "Indicates the implemented additional Multiply instructions">,
      Field<"MULTS", 16, 4, Read, "Indicates the implemented advanced signed Multiply instructions">,
      Field<"MULTU", 20, 4, Read, "Indicates the implemented advanced unsigned Multiply instructions">,
      Field<"REVERSAL", 28, 4, Read, "Indicates the implemented Reversal instructions">,
    ], "Provides information about the instruction set implemented by the PE">,
    Register<"ID_ISAR3", 0xed6c, 32, [
      Field<"SATURATE", 0, 4, Read, "Indicates the implemented saturating instructions">,
      Field<"SIMD", 4, 4, Read, "Indicates the implemented SIMD instructions">,
      Field<"SVC", 8, 4, Read, "Indicates the implemented SVC instructions">,
      Field<"SYNCHPRIM", 12, 4, Read, "Used in conjunction with ID_ISAR4.SynchPrim_frac to indicate the implemented Synchronization Primitive instructions">,
      Field<"TABBRANCH", 16, 4, Read, "Indicates the implemented Table Branch instructions">,
      Field<"T32COPY", 20, 4, Read, "Indicates the support for T32 non flag-setting MOV instructions">,
      Field<"TRUENOP", 24, 4, Read, "Indicates the implemented true NOP instructions">,
    ], "Provides information about the instruction set implemented by the PE">,
    Register<"ID_ISAR4", 0xed70, 32, [
      Field<"UNPRIV", 0, 4, Read, "Indicates the implemented unprivileged instructions">,
      Field<"WITHSHIFTS", 4, 4, Read, "Indicates the support for writeback addressing modes">,
      Field<"WRITEBACK", 8, 4, Read, "Indicates the support for writeback addressing modes">,
      Field<"BARRIER", 16, 4, Read, "Indicates the implemented Barrier instructions">,
      Field<"SYNCPRIM_FRAC", 20, 4, Read, "Used in conjunction with ID_ISAR3.SynchPrim to indicate the implemented Synchronization Primitive instructions">,
      Field<"PSR_M", 24, 4, Read, "Indicates the implemented M profile instructions to modify the PSRs">,
    ], "Provides information about the instruction set implemented by the PE">,
    Register<"ID_ISAR5", 0xed74, 32, [
    ], "Provides information about the instruction set implemented by the PE">,
    Register<"CTR", 0xed7c, 32, [
      Field<"IMINLINE", 0, 4, Read, "Log2 of the number of words in the smallest cache line of all the instruction caches that are controlled by the PE">,
      Field<"RES1_1", 14, 2, Read, "Reserved, RES1">,
      Field<"DMINLINE", 16, 4, Read, "Log2 of the number of words in the smallest cache line of all the data caches and unified caches that are controlled by the PE">,
      Field<"ERG", 20, 4, Read, "Log2 of the number of words of the maximum size of the reservation granule that has been implemented for the Load-Exclusive and Store-Exclusive instructions">,
      Field<"CWG", 24, 4, Read, "Log2 of the number of words of the maximum size of memory that can be overwritten as a result of the eviction of a cache entry that has had a memory location in it modified">,
      Field<"RES1", 31, 1, Read, "Reserved, RES1">,
    ], "Provides information about the architecture of the caches. CTR is RES0 if CLIDR is zero.">,
    Register<"CPACR", 0xed88, 32, [
      Field<"CP0", 0, 2, ReadWrite, "Controls access privileges for coprocessor 0">,
      Field<"CP1", 2, 2, ReadWrite, "Controls access privileges for coprocessor 1">,
      Field<"CP2", 4, 2, ReadWrite, "Controls access privileges for coprocessor 2">,
      Field<"CP3", 6, 2, ReadWrite, "Controls access privileges for coprocessor 3">,
      Field<"CP4", 8, 2, ReadWrite, "Controls access privileges for coprocessor 4">,
      Field<"CP5", 10, 2, ReadWrite, "Controls access privileges for coprocessor 5">,
      Field<"CP6", 12, 2, ReadWrite, "Controls access privileges for coprocessor 6">,
      Field<"CP7", 14, 2, ReadWrite, "Controls access privileges for coprocessor 7">,
      Field<"CP10", 20, 2, ReadWrite, "Defines the access rights for the floating-point functionality">,
      Field<"CP11", 22, 2, ReadWrite, "The value in this field is ignored. If the implementation does not include the FP Extension, this field is RAZ/WI. If the value of this bit is not programmed to the same value as the CP10 field, then the value is UNKNOWN">,
    ], "Specifies the access privileges for coprocessors and the FP Extension">,
    Register<"NSACR", 0xed8c, 32, [
      Field<"CP0", 0, 1, ReadWrite, "Enables Non-secure access to coprocessor CP0">,
      Field<"CP1", 1, 1, ReadWrite, "Enables Non-secure access to coprocessor CP1">,
      Field<"CP2", 2, 1, ReadWrite, "Enables Non-secure access to coprocessor CP2">,
      Field<"CP3", 3, 1, ReadWrite, "Enables Non-secure access to coprocessor CP3">,
      Field<"CP4", 4, 1, ReadWrite, "Enables Non-secure access to coprocessor CP4">,
      Field<"CP5", 5, 1, ReadWrite, "Enables Non-secure access to coprocessor CP5">,
      Field<"CP6", 6, 1, ReadWrite, "Enables Non-secure access to coprocessor CP6">,
      Field<"CP7", 7, 1, ReadWrite, "Enables Non-secure access to coprocessor CP7">,
      Field<"CP10", 10, 1, ReadWrite, "Enables Non-secure access to the Floating-point Extension">,
      Field<"CP11", 11, 1, ReadWrite, "Enables Non-secure access to the Floating-point Extension">,
    ], "Defines the Non-secure access permissions for both the FP Extension and coprocessors CP0 to CP7">,
    Register<"MPU_TYPE", 0xed90, 32, [
      Field<"SEPARATE", 0, 1, Read, "Indicates support for separate instructions and data address regions">,
      Field<"DREGION", 8, 8, Read, "Number of regions supported by the MPU">,
    ], "The MPU Type Register indicates how many regions the MPU `FTSSS supports">,
    Register<"MPU_CTRL", 0xed94, 32, [
      Field<"ENABLE", 0, 1, ReadWrite, "Enables the MPU">,
      Field<"HFNMIENA", 1, 1, ReadWrite, "Controls whether handlers executing with priority less than 0 access memory with the MPU enabled or disabled. This applies to HardFaults, NMIs, and exception handlers when FAULTMASK is set to 1">,
      Field<"PRIVDEFENA", 2, 1, ReadWrite, "Controls whether the default memory map is enabled for privileged software">,
    ], "Enables the MPU and, when the MPU is enabled, controls whether the default memory map is enabled as a background region for privileged accesses, and whether the MPU is enabled for HardFaults, NMIs, and exception handlers when FAULTMASK is set to 1">,
    Register<"MPU_RNR", 0xed98, 32, [
      Field<"REGION", 0, 3, ReadWrite, "Indicates the memory region accessed by MPU_RBAR and MPU_RLAR">,
    ], "Selects the region currently accessed by MPU_RBAR and MPU_RLAR">,
    Register<"MPU_RBAR", 0xed9c, 32, [
      Field<"XN", 0, 1, ReadWrite, "Defines whether code can be executed from this region">,
      Field<"AP", 1, 2, ReadWrite, "Defines the access permissions for this region">,
      Field<"SH", 3, 2, ReadWrite, "Defines the Shareability domain of this region for Normal memory">,
      Field<"BASE", 5, 27, ReadWrite, "Contains bits [31:5] of the lower inclusive limit of the selected MPU memory region. This value is zero extended to provide the base address to be checked against">,
    ], "Provides indirect read and write access to the base address of the currently selected MPU region `FTSSS">,
    Register<"MPU_RLAR", 0xeda0, 32, [
      Field<"EN", 0, 1, ReadWrite, "Region enable">,
      Field<"ATTRINDX", 1, 3, ReadWrite, "Associates a set of attributes in the MPU_MAIR0 and MPU_MAIR1 fields">,
      Field<"LIMIT", 5, 27, ReadWrite, "Contains bits [31:5] of the upper inclusive limit of the selected MPU memory region. This value is postfixed with 0x1F to provide the limit address to be checked against">,
    ], "Provides indirect read and write access to the limit address of the currently selected MPU region `FTSSS">,
    Register<"MPU_RBAR_A1", 0xeda4, 32, [
      Field<"XN", 0, 1, ReadWrite, "Defines whether code can be executed from this region">,
      Field<"AP", 1, 2, ReadWrite, "Defines the access permissions for this region">,
      Field<"SH", 3, 2, ReadWrite, "Defines the Shareability domain of this region for Normal memory">,
      Field<"BASE", 5, 27, ReadWrite, "Contains bits [31:5] of the lower inclusive limit of the selected MPU memory region. This value is zero extended to provide the base address to be checked against">,
    ], "Provides indirect read and write access to the base address of the MPU region selected by MPU_RNR[7:2]:(1[1:0]) `FTSSS">,
    Register<"MPU_RLAR_A1", 0xeda8, 32, [
      Field<"EN", 0, 1, ReadWrite, "Region enable">,
      Field<"ATTRINDX", 1, 3, ReadWrite, "Associates a set of attributes in the MPU_MAIR0 and MPU_MAIR1 fields">,
      Field<"LIMIT", 5, 27, ReadWrite, "Contains bits [31:5] of the upper inclusive limit of the selected MPU memory region. This value is postfixed with 0x1F to provide the limit address to be checked against">,
    ], "Provides indirect read and write access to the limit address of the currently selected MPU region selected by MPU_RNR[7:2]:(1[1:0]) `FTSSS">,
    Register<"MPU_RBAR_A2", 0xedac, 32, [
      Field<"XN", 0, 1, ReadWrite, "Defines whether code can be executed from this region">,
      Field<"AP", 1, 2, ReadWrite, "Defines the access permissions for this region">,
      Field<"SH", 3, 2, ReadWrite, "Defines the Shareability domain of this region for Normal memory">,
      Field<"BASE", 5, 27, ReadWrite, "Contains bits [31:5] of the lower inclusive limit of the selected MPU memory region. This value is zero extended to provide the base address to be checked against">,
    ], "Provides indirect read and write access to the base address of the MPU region selected by MPU_RNR[7:2]:(2[1:0]) `FTSSS">,
    Register<"MPU_RLAR_A2", 0xedb0, 32, [
      Field<"EN", 0, 1, ReadWrite, "Region enable">,
      Field<"ATTRINDX", 1, 3, ReadWrite, "Associates a set of attributes in the MPU_MAIR0 and MPU_MAIR1 fields">,
      Field<"LIMIT", 5, 27, ReadWrite, "Contains bits [31:5] of the upper inclusive limit of the selected MPU memory region. This value is postfixed with 0x1F to provide the limit address to be checked against">,
    ], "Provides indirect read and write access to the limit address of the currently selected MPU region selected by MPU_RNR[7:2]:(2[1:0]) `FTSSS">,
    Register<"MPU_RBAR_A3", 0xedb4, 32, [
      Field<"XN", 0, 1, ReadWrite, "Defines whether code can be executed from this region">,
      Field<"AP", 1, 2, ReadWrite, "Defines the access permissions for this region">,
      Field<"SH", 3, 2, ReadWrite, "Defines the Shareability domain of this region for Normal memory">,
      Field<"BASE", 5, 27, ReadWrite, "Contains bits [31:5] of the lower inclusive limit of the selected MPU memory region. This value is zero extended to provide the base address to be checked against">,
    ], "Provides indirect read and write access to the base address of the MPU region selected by MPU_RNR[7:2]:(3[1:0]) `FTSSS">,
    Register<"MPU_RLAR_A3", 0xedb8, 32, [
      Field<"EN", 0, 1, ReadWrite, "Region enable">,
      Field<"ATTRINDX", 1, 3, ReadWrite, "Associates a set of attributes in the MPU_MAIR0 and MPU_MAIR1 fields">,
      Field<"LIMIT", 5, 27, ReadWrite, "Contains bits [31:5] of the upper inclusive limit of the selected MPU memory region. This value is postfixed with 0x1F to provide the limit address to be checked against">,
    ], "Provides indirect read and write access to the limit address of the currently selected MPU region selected by MPU_RNR[7:2]:(3[1:0]) `FTSSS">,
    Register<"MPU_MAIR0", 0xedc0, 32, [
      Field<"ATTR0", 0, 8, ReadWrite, "Memory attribute encoding for MPU regions with an AttrIndex of 0">,
      Field<"ATTR1", 8, 8, ReadWrite, "Memory attribute encoding for MPU regions with an AttrIndex of 1">,
      Field<"ATTR2", 16, 8, ReadWrite, "Memory attribute encoding for MPU regions with an AttrIndex of 2">,
      Field<"ATTR3", 24, 8, ReadWrite, "Memory attribute encoding for MPU regions with an AttrIndex of 3">,
    ], "Along with MPU_MAIR1, provides the memory attribute encodings corresponding to the AttrIndex values">,
    Register<"MPU_MAIR1", 0xedc4, 32, [
      Field<"ATTR4", 0, 8, ReadWrite, "Memory attribute encoding for MPU regions with an AttrIndex of 4">,
      Field<"ATTR5", 8, 8, ReadWrite, "Memory attribute encoding for MPU regions with an AttrIndex of 5">,
      Field<"ATTR6", 16, 8, ReadWrite, "Memory attribute encoding for MPU regions with an AttrIndex of 6">,
      Field<"ATTR7", 24, 8, ReadWrite, "Memory attribute encoding for MPU regions with an AttrIndex of 7">,
    ], "Along with MPU_MAIR0, provides the memory attribute encodings corresponding to the AttrIndex values">,
    Register<"SAU_CTRL", 0xedd0, 32, [
      Field<"ENABLE", 0, 1, ReadWrite, "Enables the SAU">,
      Field<"ALLNS", 1, 1, ReadWrite, "When SAU_CTRL.ENABLE is 0 this bit controls if the memory is marked as Non-secure or Secure">,
    ], "Allows enabling of the Security Attribution Unit">,
    Register<"SAU_TYPE", 0xedd4, 32, [
      Field<"SREGION", 0, 8, Read, "The number of implemented SAU regions">,
    ], "Indicates the number of regions implemented by the Security Attribution Unit">,
    Register<"SAU_RNR", 0xedd8, 32, [
      Field<"REGION", 0, 8, ReadWrite, "Indicates the SAU region accessed by SAU_RBAR and SAU_RLAR">,
    ], "Selects the region currently accessed by SAU_RBAR and SAU_RLAR">,
    Register<"SAU_RBAR", 0xeddc, 32, [
      Field<"BADDR", 5, 27, ReadWrite, "Holds bits [31:5] of the base address for the selected SAU region">,
    ], "Provides indirect read and write access to the base address of the currently selected SAU region">,
    Register<"SAU_RLAR", 0xede0, 32, [
      Field<"ENABLE", 0, 1, ReadWrite, "SAU region enable">,
      Field<"NSC", 1, 1, ReadWrite, "Controls whether Non-secure state is permitted to execute an SG instruction from this region">,
      Field<"LADDR", 5, 27, ReadWrite, "Holds bits [31:5] of the limit address for the selected SAU region">,
    ], "Provides indirect read and write access to the limit address of the currently selected SAU region">,
    Register<"SFSR", 0xede4, 32, [
      Field<"INVEP", 0, 1, ReadWriteOneToClear, "This bit is set if a function call from the Non-secure state or exception targets a non-SG instruction in the Secure state. This bit is also set if the target address is a SG instruction, but there is no matching SAU/IDAU region with the NSC flag set">,
      Field<"INVIS", 1, 1, ReadWriteOneToClear, "This bit is set if the integrity signature in an exception stack frame is found to be invalid during the unstacking operation">,
      Field<"INVER", 2, 1, ReadWriteOneToClear, "This can be caused by EXC_RETURN.DCRS being set to 0 when returning from an exception in the Non-secure state, or by EXC_RETURN.ES being set to 1 when returning from an exception in the Non-secure state">,
      Field<"AUVIOL", 3, 1, ReadWriteOneToClear, "Sticky flag indicating that an attempt was made to access parts of the address space that are marked as Secure with NS-Req for the transaction set to Non-secure. This bit is not set if the violation occurred during lazy state preservation. See LSPERR">,
      Field<"INVTRAN", 4, 1, ReadWriteOneToClear, "Sticky flag indicating that an exception was raised due to a branch that was not flagged as being domain crossing causing a transition from Secure to Non-secure memory">,
      Field<"LSPERR", 5, 1, ReadWriteOneToClear, "Stick flag indicating that an SAU or IDAU violation occurred during the lazy preservation of floating-point state">,
      Field<"SFARVALID", 6, 1, ReadWriteOneToClear, "This bit is set when the SFAR register contains a valid value. As with similar fields, such as BFSR.BFARVALID and MMFSR.MMARVALID, this bit can be cleared by other exceptions, such as BusFault">,
      Field<"LSERR", 7, 1, ReadWriteOneToClear, "Sticky flag indicating that an error occurred during lazy state activation or deactivation">,
    ], "Provides information about any security related faults">,
    Register<"SFAR", 0xede8, 32, [
      Field<"ADDRESS", 0, 32, ReadWrite, "The address of an access that caused a attribution unit violation. This field is only valid when SFSR.SFARVALID is set. This allows the actual flip flops associated with this register to be shared with other fault address registers. If an implementation chooses to share the storage in this way, care must be taken to not leak Secure address information to the Non-secure state. One way of achieving this is to share the SFAR register with the MMFAR_S register, which is not accessible to the Non-secure state">,
    ], "Shows the address of the memory location that caused a Security violation">,
    Register<"DHCSR", 0xedf0, 32, [
      Field<"C_DEBUGEN", 0, 1, ReadWrite, "Enable Halting debug">,
      Field<"C_HALT", 1, 1, ReadWrite, "PE enter Debug state halt request">,
      Field<"C_STEP", 2, 1, ReadWrite, "Enable single instruction step">,
      Field<"C_MASKINTS", 3, 1, ReadWrite, "When debug is enabled, the debugger can write to this bit to mask PendSV, SysTick and external configurable interrupts">,
      Field<"C_SNAPSTALL", 5, 1, ReadWrite, "Allow imprecise entry to Debug state">,
      Field<"S_REGRDY", 16, 1, Read, "Handshake flag to transfers through the DCRDR">,
      Field<"S_HALT", 17, 1, Read, "Indicates whether the PE is in Debug state">,
      Field<"S_SLEEP", 18, 1, Read, "Indicates whether the PE is sleeping">,
      Field<"S_LOCKUP", 19, 1, Read, "Indicates whether the PE is in Lockup state">,
      Field<"S_SDE", 20, 1, Read, "Indicates whether Secure invasive debug is allowed">,
      Field<"S_RETIRE_ST", 24, 1, Read, "Set to 1 every time the PE retires one of more instructions">,
      Field<"S_RESET_ST", 25, 1, Read, "Indicates whether the PE has been reset since the last read of the DHCSR">,
      Field<"S_RESTART_ST", 26, 1, Read, "Indicates the PE has processed a request to clear DHCSR.C_HALT to 0. That is, either a write to DHCSR that clears DHCSR.C_HALT from 1 to 0, or an External Restart Request">,
    ], "Controls halting debug">,
    Register<"DCRSR", 0xedf4, 32, [
      Field<"REGSEL", 0, 7, ReadWrite, "Specifies the general-purpose register, special-purpose register, or FP register to transfer">,
      Field<"REGWNR", 16, 1, ReadWrite, "Specifies the access type for the transfer">,
    ], "With the DCRDR, provides debug access to the general-purpose registers, special-purpose registers, and the FP extension registers. A write to the DCRSR specifies the register to transfer, whether the transfer is a read or write, and starts the transfer">,
    Register<"DCRDR", 0xedf8, 32, [
      Field<"DBGTMP", 0, 32, ReadWrite, "Provides debug access for reading and writing the general-purpose registers, special-purpose registers, and Floating-point Extension registers">,
    ], "With the DCRSR, provides debug access to the general-purpose registers, special-purpose registers, and the FP Extension registers. If the Main Extension is implemented, it can also be used for message passing between an external debugger and a debug agent running on the PE">,
    Register<"DEMCR", 0xedfc, 32, [
      Field<"VC_CORERESET", 0, 1, ReadWrite, "Enable Reset Vector Catch. This causes a warm reset to halt a running system">,
      Field<"VC_MMERR", 4, 1, ReadWrite, "Enable halting debug trap on a MemManage exception">,
      Field<"VC_NOCPERR", 5, 1, ReadWrite, "Enable halting debug trap on a UsageFault caused by an access to a coprocessor">,
      Field<"VC_CHKERR", 6, 1, ReadWrite, "Enable halting debug trap on a UsageFault exception caused by a checking error, for example an alignment check error">,
      Field<"VC_STATERR", 7, 1, ReadWrite, "Enable halting debug trap on a UsageFault exception caused by a state information error, for example an Undefined Instruction exception">,
      Field<"VC_BUSERR", 8, 1, ReadWrite, "BusFault exception halting debug vector catch enable">,
      Field<"VC_INTERR", 9, 1, ReadWrite, "Enable halting debug vector catch for faults during exception entry and return">,
      Field<"VC_HARDERR", 10, 1, ReadWrite, "HardFault exception halting debug vector catch enable">,
      Field<"VC_SFERR", 11, 1, ReadWrite, "SecureFault exception halting debug vector catch enable">,
      Field<"MON_EN", 16, 1, ReadWrite, "Enable the DebugMonitor exception">,
      Field<"MON_PEND", 17, 1, ReadWrite, "Sets or clears the pending state of the DebugMonitor exception">,
      Field<"MON_STEP", 18, 1, ReadWrite, "Enable DebugMonitor stepping">,
      Field<"MON_REQ", 19, 1, ReadWrite, "DebugMonitor semaphore bit">,
      Field<"SDME", 20, 1, Read, "Indicates whether the DebugMonitor targets the Secure or the Non-secure state and whether debug events are allowed in Secure state">,
      Field<"TRCENA", 24, 1, ReadWrite, "Global enable for all DWT and ITM features">,
    ], "Manages vector catch behavior and DebugMonitor handling when debugging">,
    Register<"DSCSR", 0xee08, 32, [
      Field<"SBRSELEN", 0, 1, ReadWrite, "Controls whether the SBRSEL field or the current Security state of the processor selects which version of the memory-mapped Banked registers are accessed to the debugger">,
      Field<"SBRSEL", 1, 1, ReadWrite, "If SBRSELEN is 1 this bit selects whether the Non-secure or the Secure version of the memory-mapped Banked registers are accessible to the debugger">,
      Field<"CDS", 16, 1, ReadWrite, "This field indicates the current Security state of the processor">,
      Field<"CDSKEY", 17, 1, ReadWrite, "Writes to the CDS bit are ignored unless CDSKEY is concurrently written to zero">,
    ], "Provides control and status information for Secure debug">,
    Register<"STIR", 0xef00, 32, [
      Field<"INTID", 0, 9, ReadWrite, "Indicates the interrupt to be pended. The value written is (ExceptionNumber - 16)">,
    ], "Provides a mechanism for software to generate an interrupt">,
    Register<"FPCCR", 0xef34, 32, [
      Field<"LSPACT", 0, 1, ReadWrite, "Indicates whether lazy preservation of the floating-point state is active">,
      Field<"USER", 1, 1, ReadWrite, "Indicates the privilege level of the software executing when the PE allocated the floating-point stack frame">,
      Field<"S", 2, 1, ReadWrite, "Security status of the floating-point context. This bit is only present in the Secure version of the register, and behaves as RAZ/WI when accessed from the Non-secure state. This bit is updated whenever lazy state preservation is activated, or when a floating-point instruction is executed">,
      Field<"THREAD", 3, 1, ReadWrite, "Indicates the PE mode when it allocated the floating-point stack frame">,
      Field<"HFRDY", 4, 1, ReadWrite, "Indicates whether the software executing when the PE allocated the floating-point stack frame was able to set the HardFault exception to pending">,
      Field<"MMRDY", 5, 1, ReadWrite, "Indicates whether the software executing when the PE allocated the floating-point stack frame was able to set the MemManage exception to pending">,
      Field<"BFRDY", 6, 1, ReadWrite, "Indicates whether the software executing when the PE allocated the floating-point stack frame was able to set the BusFault exception to pending">,
      Field<"SFRDY", 7, 1, ReadWrite, "Indicates whether the software executing when the PE allocated the floating-point stack frame was able to set the SecureFault exception to pending. This bit is only present in the Secure version of the register, and behaves as RAZ/WI when accessed from the Non-secure state">,
      Field<"MONRDY", 8, 1, ReadWrite, "Indicates whether the software executing when the PE allocated the floating-point stack frame was able to set the DebugMonitor exception to pending">,
      Field<"SPLIMVIOL", 9, 1, ReadWrite, "This bit is banked between the Security states and indicates whether the floating-point context violates the stack pointer limit that was active when lazy state preservation was activated. SPLIMVIOL modifies the lazy floating-point state preservation behavior">,
      Field<"UFRDY", 10, 1, ReadWrite, "Indicates whether the software executing when the PE allocated the floating-point stack frame was able to set the UsageFault exception to pending">,
      Field<"TS", 26, 1, ReadWrite, "Treat floating-point registers as Secure enable">,
      Field<"CLRONRETS", 27, 1, ReadWrite, "This bit controls whether the CLRONRET bit is writeable from the Non-secure state">,
      Field<"CLRONRET", 28, 1, ReadWrite, "Clear floating-point caller saved registers on exception return">,
      Field<"LSPENS", 29, 1, ReadWrite, "This bit controls whether the LSPEN bit is writeable from the Non-secure state">,
      Field<"LSPEN", 30, 1, ReadWrite, "Enables lazy context save of floating-point state">,
      Field<"ASPEN", 31, 1, ReadWrite, "When this bit is set to 1, execution of a floating-point instruction sets the CONTROL.FPCA bit to 1">,
    ], "Holds control data for the Floating-point extension">,
    Register<"FPCAR", 0xef38, 32, [
      Field<"ADDRESS", 3, 29, ReadWrite, "The location of the unpopulated floating-point register space allocated on an exception stack frame">,
    ], "Holds the location of the unpopulated floating-point register space allocated on an exception stack frame">,
    Register<"FPDSCR", 0xef3c, 32, [
      Field<"RMODE", 22, 2, ReadWrite, "Default value for FPSCR.RMode">,
      Field<"FZ", 24, 1, ReadWrite, "Default value for FPSCR.FZ">,
      Field<"DN", 25, 1, ReadWrite, "Default value for FPSCR.DN">,
      Field<"AHP", 26, 1, ReadWrite, "Default value for FPSCR.AHP">,
    ], "Holds the default values for the floating-point status control data that the PE assigns to the FPSCR when it creates a new floating-point context">,
    Register<"MVFR0", 0xef40, 32, [
      Field<"SIMDREG", 0, 4, Read, "Indicates size of FP register file">,
      Field<"FPSP", 4, 4, Read, "Indicates support for FP single-precision operations">,
      Field<"FPDP", 8, 4, Read, "Indicates support for FP double-precision operations">,
      Field<"FPDIVIDE", 16, 4, Read, "Indicates the support for FP divide operations">,
      Field<"FPSQRT", 20, 4, Read, "Indicates the support for FP square root operations">,
      Field<"FPROUND", 28, 4, Read, "Indicates the rounding modes supported by the FP Extension">,
    ], "Describes the features provided by the Floating-point Extension">,
    Register<"MVFR1", 0xef44, 32, [
      Field<"FPFTZ", 0, 4, Read, "Indicates whether subnormals are always flushed-to-zero">,
      Field<"FPDNAN", 4, 4, Read, "Indicates whether the FP hardware implementation supports NaN propagation">,
      Field<"FPHP", 24, 4, Read, "Indicates whether the FP Extension implements half-precision FP conversion instructions">,
      Field<"FMAC", 28, 4, Read, "Indicates whether the FP Extension implements the fused multiply accumulate instructions">,
    ], "Describes the features provided by the Floating-point Extension">,
    Register<"MVFR2", 0xef48, 32, [
      Field<"FPMISC", 4, 4, Read, "Indicates support for miscellaneous FP features">,
    ], "Describes the features provided by the Floating-point Extension">,
    Register<"DDEVARCH", 0xefbc, 32, [
      Field<"ARCHPART", 0, 12, Read, "Defines the architecture of the component">,
      Field<"ARCHVER", 12, 4, Read, "Defines the architecture version of the component">,
      Field<"REVISION", 16, 4, Read, "Defines the architecture revision of the component">,
      Field<"PRESENT", 20, 1, Read, "Defines that the DEVARCH register is present">,
      Field<"ARCHITECT", 21, 11, Read, "Defines the architect of the component. Bits [31:28] are the JEP106 continuation code (JEP106 bank ID, minus 1) and bits [27:21] are the JEP106 ID code.">,
    ], "Provides CoreSight discovery information for the SCS">,
    Register<"DDEVTYPE", 0xefcc, 32, [
      Field<"MAJOR", 0, 4, Read, "CoreSight major type">,
      Field<"SUB", 4, 4, Read, "Component sub-type">,
    ], "Provides CoreSight discovery information for the SCS">,
    Register<"DPIDR4", 0xefd0, 32, [
      Field<"DES_2", 0, 4, Read, "See CoreSight Architecture Specification">,
      Field<"SIZE", 4, 4, Read, "See CoreSight Architecture Specification">,
    ], "Provides CoreSight discovery information for the SCS">,
    Register<"DPIDR5", 0xefd4, 32, [
    ], "Provides CoreSight discovery information for the SCS">,
    Register<"DPIDR6", 0xefd8, 32, [
    ], "Provides CoreSight discovery information for the SCS">,
    Register<"DPIDR7", 0xefdc, 32, [
    ], "Provides CoreSight discovery information for the SCS">,
    Register<"DPIDR0", 0xefe0, 32, [
      Field<"PART_0", 0, 8, Read, "See CoreSight Architecture Specification">,
    ], "Provides CoreSight discovery information for the SCS">,
    Register<"DPIDR1", 0xefe4, 32, [
      Field<"PART_1", 0, 4, Read, "See CoreSight Architecture Specification">,
      Field<"DES_0", 4, 4, Read, "See CoreSight Architecture Specification">,
    ], "Provides CoreSight discovery information for the SCS">,
    Register<"DPIDR2", 0xefe8, 32, [
      Field<"DES_1", 0, 3, Read, "See CoreSight Architecture Specification">,
      Field<"JEDEC", 3, 1, Read, "See CoreSight Architecture Specification">,
      Field<"REVISION", 4, 4, Read, "See CoreSight Architecture Specification">,
    ], "Provides CoreSight discovery information for the SCS">,
    Register<"DPIDR3", 0xefec, 32, [
      Field<"CMOD", 0, 4, Read, "See CoreSight Architecture Specification">,
      Field<"REVAND", 4, 4, Read, "See CoreSight Architecture Specification">,
    ], "Provides CoreSight discovery information for the SCS">,
    Register<"DCIDR0", 0xeff0, 32, [
      Field<"PRMBL_0", 0, 8, Read, "See CoreSight Architecture Specification">,
    ], "Provides CoreSight discovery information for the SCS">,
    Register<"DCIDR1", 0xeff4, 32, [
      Field<"PRMBL_1", 0, 4, Read, "See CoreSight Architecture Specification">,
      Field<"CLASS", 4, 4, Read, "See CoreSight Architecture Specification">,
    ], "Provides CoreSight discovery information for the SCS">,
    Register<"DCIDR2", 0xeff8, 32, [
      Field<"PRMBL_2", 0, 8, Read, "See CoreSight Architecture Specification">,
    ], "Provides CoreSight discovery information for the SCS">,
    Register<"DCIDR3", 0xeffc, 32, [
      Field<"PRMBL_3", 0, 8, Read, "See CoreSight Architecture Specification">,
    ], "Provides CoreSight discovery information for the SCS">,
    Register<"TRCPRGCTLR", 0x41004, 32, [
      Field<"EN", 0, 1, ReadWrite, "Trace Unit Enable">,
    ], "Programming Control Register">,
    Register<"TRCSTATR", 0x4100c, 32, [
      Field<"IDLE", 0, 1, Read, "Indicates that the trace unit is inactive">,
      Field<"PMSTABLE", 1, 1, Read, "Indicates whether the ETM-Teal registers are stable and can be read">,
    ], "The TRCSTATR indicates the ETM-Teal status">,
    Register<"TRCCONFIGR", 0x41010, 32, [
      Field<"BB", 3, 1, ReadWrite, "Branch broadcast mode">,
      Field<"CCI", 4, 1, ReadWrite, "Cycle counting in instruction trace">,
      Field<"COND", 5, 6, ReadWrite, "Conditional instruction tracing">,
      Field<"TS", 11, 1, ReadWrite, "Global timestamp tracing">,
      Field<"RS", 12, 1, ReadWrite, "Return stack enable">,
    ], "The TRCCONFIGR sets the basic tracing options for the trace unit">,
    Register<"TRCEVENTCTL0R", 0x41020, 32, [
      Field<"SEL0", 0, 3, ReadWrite, "Selects the resource number, based on the value of TYPE0: When TYPE1 is 0, selects a single selected resource from 0-15 defined by SEL0[2:0]. When TYPE1 is 1, selects a Boolean combined resource pair from 0-7 defined by SEL0[2:0]">,
      Field<"TYPE0", 7, 1, ReadWrite, "Selects the resource type for event 0">,
      Field<"SEL1", 8, 3, ReadWrite, "Selects the resource number, based on the value of TYPE1: When TYPE1 is 0, selects a single selected resource from 0-15 defined by SEL1[2:0]. When TYPE1 is 1, selects a Boolean combined resource pair from 0-7 defined by SEL1[2:0]">,
      Field<"TYPE1", 15, 1, ReadWrite, "Selects the resource type for event 1">,
    ], "The TRCEVENTCTL0R controls the tracing of events in the trace stream. The events also drive the ETM-Teal external outputs.">,
    Register<"TRCEVENTCTL1R", 0x41024, 32, [
      Field<"INSTEN0", 0, 1, ReadWrite, "One bit per event, to enable generation of an event element in the instruction trace stream when the selected event occurs">,
      Field<"INSTEN1", 1, 1, ReadWrite, "One bit per event, to enable generation of an event element in the instruction trace stream when the selected event occurs">,
      Field<"ATB", 11, 1, ReadWrite, "ATB enabled">,
      Field<"LPOVERRIDE", 12, 1, ReadWrite, "Low power state behavior override">,
    ], "The TRCEVENTCTL1R controls how the events selected by TRCEVENTCTL0R behave">,
    Register<"TRCSTALLCTLR", 0x4102c, 32, [
      Field<"LEVEL", 2, 2, ReadWrite, "Threshold at which stalling becomes active. This provides four levels. This level can be varied to optimize the level of invasion caused by stalling, balanced against the risk of a FIFO overflow">,
      Field<"ISTALL", 8, 1, ReadWrite, "Stall processor based on instruction trace buffer space">,
      Field<"INSTPRIORITY", 10, 1, Read, "Reserved, RES0">,
    ], "The TRCSTALLCTLR enables ETM-Teal to stall the processor if the ETM-Teal FIFO goes over the programmed level to minimize risk of overflow">,
    Register<"TRCTSCTLR", 0x41030, 32, [
      Field<"SEL0", 0, 2, ReadWrite, "Selects the resource number, based on the value of TYPE0: When TYPE1 is 0, selects a single selected resource from 0-15 defined by SEL0[2:0]. When TYPE1 is 1, selects a Boolean combined resource pair from 0-7 defined by SEL0[2:0]">,
      Field<"TYPE0", 7, 1, ReadWrite, "Selects the resource type for event 0">,
    ], "The TRCTSCTLR controls the insertion of global timestamps into the trace stream. A timestamp is always inserted into the instruction trace stream">,
    Register<"TRCSYNCPR", 0x41034, 32, [
      Field<"PERIOD", 0, 5, Read, "Defines the number of bytes of trace between trace synchronization requests as a total of the number of bytes generated by the instruction stream. The number of bytes is 2N where N is the value of this field: - A value of zero disables these periodic trace synchronization requests, but does not disable other trace synchronization requests. - The minimum value that can be programmed, other than zero, is 8, providing a minimum trace synchronization period of 256 bytes. - The maximum value is 20, providing a maximum trace synchronization period of 2^20 bytes">,
    ], "The TRCSYNCPR specifies the period of trace synchronization of the trace streams. TRCSYNCPR defines a number of bytes of trace between requests for trace synchronization. This value is always a power of two">,
    Register<"TRCCCCTLR", 0x41038, 32, [
      Field<"THRESHOLD", 0, 12, ReadWrite, "Instruction trace cycle count threshold">,
    ], "The TRCCCCTLR sets the threshold value for instruction trace cycle counting. The threshold represents the minimum interval between cycle count trace packets">,
    Register<"TRCVICTLR", 0x41080, 32, [
      Field<"SEL0", 0, 2, ReadWrite, "Selects the resource number, based on the value of TYPE0: When TYPE1 is 0, selects a single selected resource from 0-15 defined by SEL0[2:0]. When TYPE1 is 1, selects a Boolean combined resource pair from 0-7 defined by SEL0[2:0]">,
      Field<"TYPE0", 7, 1, ReadWrite, "Selects the resource type for event 0">,
      Field<"SSSTATUS", 9, 1, ReadWrite, "Indicates the current status of the start/stop logic">,
      Field<"TRCRESET", 10, 1, ReadWrite, "Selects whether a reset exception must always be traced">,
      Field<"TRCERR", 11, 1, ReadWrite, "Selects whether a system error exception must always be traced">,
      Field<"EXLEVEL_S0", 16, 1, ReadWrite, "In Secure state, each bit controls whether instruction tracing is enabled for the corresponding exception level">,
      Field<"EXLEVEL_S3", 19, 1, ReadWrite, "In Secure state, each bit controls whether instruction tracing is enabled for the corresponding exception level">,
    ], "The TRCVICTLR controls instruction trace filtering">,
    Register<"TRCCNTRLDVR0", 0x41140, 32, [
      Field<"VALUE", 0, 16, ReadWrite, "Defines the reload value for the counter. This value is loaded into the counter each time the reload event occurs">,
    ], "The TRCCNTRLDVR defines the reload value for the reduced function counter">,
    Register<"TRCIDR8", 0x41180, 32, [
      Field<"MAXSPEC", 0, 32, Read, "reads as `ImpDef">,
    ], "TRCIDR8">,
    Register<"TRCIDR9", 0x41184, 32, [
      Field<"NUMP0KEY", 0, 32, Read, "reads as `ImpDef">,
    ], "TRCIDR9">,
    Register<"TRCIDR10", 0x41188, 32, [
      Field<"NUMP1KEY", 0, 32, Read, "reads as `ImpDef">,
    ], "TRCIDR10">,
    Register<"TRCIDR11", 0x4118c, 32, [
      Field<"NUMP1SPC", 0, 32, Read, "reads as `ImpDef">,
    ], "TRCIDR11">,
    Register<"TRCIDR12", 0x41190, 32, [
      Field<"NUMCONDKEY", 0, 32, Read, "reads as `ImpDef">,
    ], "TRCIDR12">,
    Register<"TRCIDR13", 0x41194, 32, [
      Field<"NUMCONDSPC", 0, 32, Read, "reads as `ImpDef">,
    ], "TRCIDR13">,
    Register<"TRCIMSPEC", 0x411c0, 32, [
      Field<"SUPPORT", 0, 4, Read, "Reserved, RES0">,
    ], "The TRCIMSPEC shows the presence of any IMPLEMENTATION SPECIFIC features, and enables any features that are provided">,
    Register<"TRCIDR0", 0x411e0, 32, [
      Field<"RES1", 0, 1, Read, "Reserved, RES1">,
      Field<"INSTP0", 1, 2, Read, "reads as `ImpDef">,
      Field<"TRCDATA", 3, 2, Read, "reads as `ImpDef">,
      Field<"TRCBB", 5, 1, Read, "reads as `ImpDef">,
      Field<"TRCCOND", 6, 1, Read, "reads as `ImpDef">,
      Field<"TRCCCI", 7, 1, Read, "reads as `ImpDef">,
      Field<"RETSTACK", 9, 1, Read, "reads as `ImpDef">,
      Field<"NUMEVENT", 10, 2, Read, "reads as `ImpDef">,
      Field<"CONDTYPE", 12, 2, Read, "reads as `ImpDef">,
      Field<"QFILT", 14, 1, Read, "reads as `ImpDef">,
      Field<"QSUPP", 15, 2, Read, "reads as `ImpDef">,
      Field<"TRCEXDATA", 17, 1, Read, "reads as `ImpDef">,
      Field<"TSSIZE", 24, 5, Read, "reads as `ImpDef">,
      Field<"COMMOPT", 29, 1, Read, "reads as `ImpDef">,
    ], "TRCIDR0">,
    Register<"TRCIDR1", 0x411e4, 32, [
      Field<"REVISION", 0, 4, Read, "reads as `ImpDef">,
      Field<"TRCARCHMIN", 4, 4, Read, "reads as 0b0000">,
      Field<"TRCARCHMAJ", 8, 4, Read, "reads as 0b0100">,
      Field<"RES1", 12, 4, Read, "Reserved, RES1">,
      Field<"DESIGNER", 24, 8, Read, "reads as `ImpDef">,
    ], "TRCIDR1">,
    Register<"TRCIDR2", 0x411e8, 32, [
      Field<"IASIZE", 0, 5, Read, "reads as `ImpDef">,
      Field<"CIDSIZE", 5, 5, Read, "reads as `ImpDef">,
      Field<"VMIDSIZE", 10, 5, Read, "reads as `ImpDef">,
      Field<"DASIZE", 15, 5, Read, "reads as `ImpDef">,
      Field<"DVSIZE", 20, 5, Read, "reads as `ImpDef">,
      Field<"CCSIZE", 25, 4, Read, "reads as `ImpDef">,
    ], "TRCIDR2">,
    Register<"TRCIDR3", 0x411ec, 32, [
      Field<"CCITMIN", 0, 12, Read, "reads as `ImpDef">,
      Field<"EXLEVEL_S", 16, 4, Read, "reads as `ImpDef">,
      Field<"EXLEVEL_NS", 20, 4, Read, "reads as `ImpDef">,
      Field<"TRCERR", 24, 1, Read, "reads as `ImpDef">,
      Field<"SYNCPR", 25, 1, Read, "reads as `ImpDef">,
      Field<"STALLCTL", 26, 1, Read, "reads as `ImpDef">,
      Field<"SYSSTALL", 27, 1, Read, "reads as `ImpDef">,
      Field<"NUMPROC", 28, 3, Read, "reads as `ImpDef">,
      Field<"NOOVERFLOW", 31, 1, Read, "reads as `ImpDef">,
    ], "TRCIDR3">,
    Register<"TRCIDR4", 0x411f0, 32, [
      Field<"NUMACPAIRS", 0, 4, Read, "reads as `ImpDef">,
      Field<"NUMDVC", 4, 4, Read, "reads as `ImpDef">,
      Field<"SUPPDAC", 8, 1, Read, "reads as `ImpDef">,
      Field<"NUMPC", 12, 4, Read, "reads as `ImpDef">,
      Field<"NUMRSPAIR", 16, 4, Read, "reads as `ImpDef">,
      Field<"NUMSSCC", 20, 4, Read, "reads as `ImpDef">,
      Field<"NUMCIDC", 24, 4, Read, "reads as `ImpDef">,
      Field<"NUMVMIDC", 28, 4, Read, "reads as `ImpDef">,
    ], "TRCIDR4">,
    Register<"TRCIDR5", 0x411f4, 32, [
      Field<"NUMEXTIN", 0, 9, Read, "reads as `ImpDef">,
      Field<"NUMEXTINSEL", 9, 3, Read, "reads as `ImpDef">,
      Field<"TRACEIDSIZE", 16, 6, Read, "reads as 0x07">,
      Field<"ATBTRIG", 22, 1, Read, "reads as `ImpDef">,
      Field<"LPOVERRIDE", 23, 1, Read, "reads as `ImpDef">,
      Field<"NUMSEQSTATE", 25, 3, Read, "reads as `ImpDef">,
      Field<"NUMCNTR", 28, 3, Read, "reads as `ImpDef">,
      Field<"REDFUNCNTR", 31, 1, Read, "reads as `ImpDef">,
    ], "TRCIDR5">,
    Register<"TRCIDR6", 0x411f8, 32, [
    ], "TRCIDR6">,
    Register<"TRCIDR7", 0x411fc, 32, [
    ], "TRCIDR7">,
    Register<"TRCRSCTLR2", 0x41208, 32, [
      Field<"SELECT", 0, 8, ReadWrite, "Selects one or more resources from the wanted group. One bit is provided per resource from the group">,
      Field<"GROUP", 16, 3, ReadWrite, "Selects a group of resource">,
      Field<"INV", 20, 1, ReadWrite, "Inverts the selected resources">,
      Field<"PAIRINV", 21, 1, ReadWrite, "Inverts the result of a combined pair of resources. This bit is only implemented on the lower register for a pair of resource selectors">,
    ], "The TRCRSCTLR controls the trace resources">,
    Register<"TRCRSCTLR3", 0x4120c, 32, [
      Field<"SELECT", 0, 8, ReadWrite, "Selects one or more resources from the wanted group. One bit is provided per resource from the group">,
      Field<"GROUP", 16, 3, ReadWrite, "Selects a group of resource">,
      Field<"INV", 20, 1, ReadWrite, "Inverts the selected resources">,
      Field<"PAIRINV", 21, 1, ReadWrite, "Inverts the result of a combined pair of resources. This bit is only implemented on the lower register for a pair of resource selectors">,
    ], "The TRCRSCTLR controls the trace resources">,
    Register<"TRCSSCSR", 0x412a0, 32, [
      Field<"INST", 0, 1, Read, "Reserved, RES0">,
      Field<"DA", 1, 1, Read, "Reserved, RES0">,
      Field<"DV", 2, 1, Read, "Reserved, RES0">,
      Field<"PC", 3, 1, Read, "Reserved, RES1">,
      Field<"STATUS", 31, 1, ReadWrite, "Single-shot status bit. Indicates if any of the comparators, that TRCSSCCRn.SAC or TRCSSCCRn.ARC selects, have matched">,
    ], "Controls the corresponding single-shot comparator resource">,
    Register<"TRCSSPCICR", 0x412c0, 32, [
      Field<"PC", 0, 4, ReadWrite, "Selects one or more PE comparator inputs for Single-shot control. TRCIDR4.NUMPC defines the size of the PC field. 1 bit is provided for each implemented PE comparator input. For example, if bit[1] == 1 this selects PE comparator input 1 for Single-shot control">,
    ], "Selects the PE comparator inputs for Single-shot control">,
    Register<"TRCPDCR", 0x41310, 32, [
      Field<"PU", 3, 1, ReadWrite, "Powerup request bit:">,
    ], "Requests the system to provide power to the trace unit">,
    Register<"TRCPDSR", 0x41314, 32, [
      Field<"POWER", 0, 1, Read, "Power status bit:">,
      Field<"STICKYPD", 1, 1, Read, "Sticky powerdown status bit. Indicates whether the trace register state is valid:">,
      Field<"OSLK", 5, 1, Read, "OS Lock status bit:">,
    ], "Returns the following information about the trace unit: - OS Lock status. - Core power domain status. - Power interruption status">,
    Register<"TRCITATBIDR", 0x41ee4, 32, [
      Field<"ID", 0, 7, ReadWrite, "Trace ID">,
    ], "Trace Integration ATB Identification Register">,
    Register<"TRCITIATBINR", 0x41ef4, 32, [
      Field<"ATREADYM", 0, 1, ReadWrite, "Integration Mode instruction ATREADYM in">,
      Field<"AFVALIDM", 1, 1, ReadWrite, "Integration Mode instruction AFVALIDM in">,
    ], "Trace Integration Instruction ATB In Register">,
    Register<"TRCITIATBOUTR", 0x41efc, 32, [
      Field<"ATVALID", 0, 1, ReadWrite, "Integration Mode instruction ATVALID out">,
      Field<"AFREADY", 1, 1, ReadWrite, "Integration Mode instruction AFREADY out">,
    ], "Trace Integration Instruction ATB Out Register">,
    Register<"TRCCLAIMSET", 0x41fa0, 32, [
      Field<"SET0", 0, 1, ReadWrite, "When a write to one of these bits occurs, with the value:">,
      Field<"SET1", 1, 1, ReadWrite, "When a write to one of these bits occurs, with the value:">,
      Field<"SET2", 2, 1, ReadWrite, "When a write to one of these bits occurs, with the value:">,
      Field<"SET3", 3, 1, ReadWrite, "When a write to one of these bits occurs, with the value:">,
    ], "Claim Tag Set Register">,
    Register<"TRCCLAIMCLR", 0x41fa4, 32, [
      Field<"CLR0", 0, 1, ReadWrite, "When a write to one of these bits occurs, with the value:">,
      Field<"CLR1", 1, 1, ReadWrite, "When a write to one of these bits occurs, with the value:">,
      Field<"CLR2", 2, 1, ReadWrite, "When a write to one of these bits occurs, with the value:">,
      Field<"CLR3", 3, 1, ReadWrite, "When a write to one of these bits occurs, with the value:">,
    ], "Claim Tag Clear Register">,
    Register<"TRCAUTHSTATUS", 0x41fb8, 32, [
      Field<"NSID", 0, 2, Read, "Indicates whether the trace unit supports Non-secure invasive debug:">,
      Field<"NSNID", 2, 2, Read, "Indicates whether the system enables the trace unit to support Non-secure non-invasive debug:">,
      Field<"SID", 4, 2, Read, "Indicates whether the trace unit supports Secure invasive debug:">,
      Field<"SNID", 6, 2, Read, "Indicates whether the system enables the trace unit to support Secure non-invasive debug:">,
    ], "Returns the level of tracing that the trace unit can support">,
    Register<"TRCDEVARCH", 0x41fbc, 32, [
      Field<"ARCHID", 0, 16, Read, "reads as 0b0100101000010011">,
      Field<"REVISION", 16, 4, Read, "reads as 0b0000">,
      Field<"PRESENT", 20, 1, Read, "reads as 0b1">,
      Field<"ARCHITECT", 21, 11, Read, "reads as 0b01000111011">,
    ], "TRCDEVARCH">,
    Register<"TRCDEVID", 0x41fc8, 32, [
    ], "TRCDEVID">,
    Register<"TRCDEVTYPE", 0x41fcc, 32, [
      Field<"MAJOR", 0, 4, Read, "reads as 0b0011">,
      Field<"SUB", 4, 4, Read, "reads as 0b0001">,
    ], "TRCDEVTYPE">,
    Register<"TRCPIDR4", 0x41fd0, 32, [
      Field<"DES_2", 0, 4, Read, "reads as `ImpDef">,
      Field<"SIZE", 4, 4, Read, "reads as `ImpDef">,
    ], "TRCPIDR4">,
    Register<"TRCPIDR5", 0x41fd4, 32, [
    ], "TRCPIDR5">,
    Register<"TRCPIDR6", 0x41fd8, 32, [
    ], "TRCPIDR6">,
    Register<"TRCPIDR7", 0x41fdc, 32, [
    ], "TRCPIDR7">,
    Register<"TRCPIDR0", 0x41fe0, 32, [
      Field<"PART_0", 0, 8, Read, "reads as `ImpDef">,
    ], "TRCPIDR0">,
    Register<"TRCPIDR1", 0x41fe4, 32, [
      Field<"PART_0", 0, 4, Read, "reads as `ImpDef">,
      Field<"DES_0", 4, 4, Read, "reads as `ImpDef">,
    ], "TRCPIDR1">,
    Register<"TRCPIDR2", 0x41fe8, 32, [
      Field<"DES_0", 0, 3, Read, "reads as `ImpDef">,
      Field<"JEDEC", 3, 1, Read, "reads as 0b1">,
      Field<"REVISION", 4, 4, Read, "reads as `ImpDef">,
    ], "TRCPIDR2">,
    Register<"TRCPIDR3", 0x41fec, 32, [
      Field<"CMOD", 0, 4, Read, "reads as `ImpDef">,
      Field<"REVAND", 4, 4, Read, "reads as `ImpDef">,
    ], "TRCPIDR3">,
    Register<"TRCCIDR0", 0x41ff0, 32, [
      Field<"PRMBL_0", 0, 8, Read, "reads as 0b00001101">,
    ], "TRCCIDR0">,
    Register<"TRCCIDR1", 0x41ff4, 32, [
      Field<"PRMBL_1", 0, 4, Read, "reads as 0b0000">,
      Field<"CLASS", 4, 4, Read, "reads as 0b1001">,
    ], "TRCCIDR1">,
    Register<"TRCCIDR2", 0x41ff8, 32, [
      Field<"PRMBL_2", 0, 8, Read, "reads as 0b00000101">,
    ], "TRCCIDR2">,
    Register<"TRCCIDR3", 0x41ffc, 32, [
      Field<"PRMBL_3", 0, 8, Read, "reads as 0b10110001">,
    ], "TRCCIDR3">,
    Register<"CTICONTROL", 0x42000, 32, [
      Field<"GLBEN", 0, 1, ReadWrite, "Enables or disables the CTI">,
    ], "CTI Control Register">,
    Register<"CTIINTACK", 0x42010, 32, [
      Field<"INTACK", 0, 8, ReadWrite, "Acknowledges the corresponding ctitrigout output. There is one bit of the register for each ctitrigout output. When a 1 is written to a bit in this register, the corresponding ctitrigout is acknowledged, causing it to be cleared.">,
    ], "CTI Interrupt Acknowledge Register">,
    Register<"CTIAPPSET", 0x42014, 32, [
      Field<"APPSET", 0, 4, ReadWrite, "Setting a bit HIGH generates a channel event for the selected channel. There is one bit of the register for each channel">,
    ], "CTI Application Trigger Set Register">,
    Register<"CTIAPPCLEAR", 0x42018, 32, [
      Field<"APPCLEAR", 0, 4, ReadWrite, "Sets the corresponding bits in the CTIAPPSET to 0. There is one bit of the register for each channel.">,
    ], "CTI Application Trigger Clear Register">,
    Register<"CTIAPPPULSE", 0x4201c, 32, [
      Field<"APPULSE", 0, 4, ReadWrite, "Setting a bit HIGH generates a channel event pulse for the selected channel. There is one bit of the register for each channel.">,
    ], "CTI Application Pulse Register">,
    Register<"CTIINEN0", 0x42020, 32, [
      Field<"TRIGINEN", 0, 4, ReadWrite, "Enables a cross trigger event to the corresponding channel when a ctitrigin input is activated. There is one bit of the field for each of the four channels">,
    ], "CTI Trigger to Channel Enable Registers">,
    Register<"CTIINEN1", 0x42024, 32, [
      Field<"TRIGINEN", 0, 4, ReadWrite, "Enables a cross trigger event to the corresponding channel when a ctitrigin input is activated. There is one bit of the field for each of the four channels">,
    ], "CTI Trigger to Channel Enable Registers">,
    Register<"CTIINEN2", 0x42028, 32, [
      Field<"TRIGINEN", 0, 4, ReadWrite, "Enables a cross trigger event to the corresponding channel when a ctitrigin input is activated. There is one bit of the field for each of the four channels">,
    ], "CTI Trigger to Channel Enable Registers">,
    Register<"CTIINEN3", 0x4202c, 32, [
      Field<"TRIGINEN", 0, 4, ReadWrite, "Enables a cross trigger event to the corresponding channel when a ctitrigin input is activated. There is one bit of the field for each of the four channels">,
    ], "CTI Trigger to Channel Enable Registers">,
    Register<"CTIINEN4", 0x42030, 32, [
      Field<"TRIGINEN", 0, 4, ReadWrite, "Enables a cross trigger event to the corresponding channel when a ctitrigin input is activated. There is one bit of the field for each of the four channels">,
    ], "CTI Trigger to Channel Enable Registers">,
    Register<"CTIINEN5", 0x42034, 32, [
      Field<"TRIGINEN", 0, 4, ReadWrite, "Enables a cross trigger event to the corresponding channel when a ctitrigin input is activated. There is one bit of the field for each of the four channels">,
    ], "CTI Trigger to Channel Enable Registers">,
    Register<"CTIINEN6", 0x42038, 32, [
      Field<"TRIGINEN", 0, 4, ReadWrite, "Enables a cross trigger event to the corresponding channel when a ctitrigin input is activated. There is one bit of the field for each of the four channels">,
    ], "CTI Trigger to Channel Enable Registers">,
    Register<"CTIINEN7", 0x4203c, 32, [
      Field<"TRIGINEN", 0, 4, ReadWrite, "Enables a cross trigger event to the corresponding channel when a ctitrigin input is activated. There is one bit of the field for each of the four channels">,
    ], "CTI Trigger to Channel Enable Registers">,
    Register<"CTIOUTEN0", 0x420a0, 32, [
      Field<"TRIGOUTEN", 0, 4, ReadWrite, "Enables a cross trigger event to ctitrigout when the corresponding channel is activated. There is one bit of the field for each of the four channels.">,
    ], "CTI Trigger to Channel Enable Registers">,
    Register<"CTIOUTEN1", 0x420a4, 32, [
      Field<"TRIGOUTEN", 0, 4, ReadWrite, "Enables a cross trigger event to ctitrigout when the corresponding channel is activated. There is one bit of the field for each of the four channels.">,
    ], "CTI Trigger to Channel Enable Registers">,
    Register<"CTIOUTEN2", 0x420a8, 32, [
      Field<"TRIGOUTEN", 0, 4, ReadWrite, "Enables a cross trigger event to ctitrigout when the corresponding channel is activated. There is one bit of the field for each of the four channels.">,
    ], "CTI Trigger to Channel Enable Registers">,
    Register<"CTIOUTEN3", 0x420ac, 32, [
      Field<"TRIGOUTEN", 0, 4, ReadWrite, "Enables a cross trigger event to ctitrigout when the corresponding channel is activated. There is one bit of the field for each of the four channels.">,
    ], "CTI Trigger to Channel Enable Registers">,
    Register<"CTIOUTEN4", 0x420b0, 32, [
      Field<"TRIGOUTEN", 0, 4, ReadWrite, "Enables a cross trigger event to ctitrigout when the corresponding channel is activated. There is one bit of the field for each of the four channels.">,
    ], "CTI Trigger to Channel Enable Registers">,
    Register<"CTIOUTEN5", 0x420b4, 32, [
      Field<"TRIGOUTEN", 0, 4, ReadWrite, "Enables a cross trigger event to ctitrigout when the corresponding channel is activated. There is one bit of the field for each of the four channels.">,
    ], "CTI Trigger to Channel Enable Registers">,
    Register<"CTIOUTEN6", 0x420b8, 32, [
      Field<"TRIGOUTEN", 0, 4, ReadWrite, "Enables a cross trigger event to ctitrigout when the corresponding channel is activated. There is one bit of the field for each of the four channels.">,
    ], "CTI Trigger to Channel Enable Registers">,
    Register<"CTIOUTEN7", 0x420bc, 32, [
      Field<"TRIGOUTEN", 0, 4, ReadWrite, "Enables a cross trigger event to ctitrigout when the corresponding channel is activated. There is one bit of the field for each of the four channels.">,
    ], "CTI Trigger to Channel Enable Registers">,
    Register<"CTITRIGINSTATUS", 0x42130, 32, [
      Field<"TRIGINSTATUS", 0, 8, Read, "Shows the status of the ctitrigin inputs. There is one bit of the field for each trigger input.Because the register provides a view of the raw ctitrigin inputs, the reset value is UNKNOWN.">,
    ], "CTI Trigger to Channel Enable Registers">,
    Register<"CTITRIGOUTSTATUS", 0x42134, 32, [
      Field<"TRIGOUTSTATUS", 0, 8, Read, "Shows the status of the ctitrigout outputs. There is one bit of the field for each trigger output.">,
    ], "CTI Trigger In Status Register">,
    Register<"CTICHINSTATUS", 0x42138, 32, [
      Field<"CTICHOUTSTATUS", 0, 4, Read, "Shows the status of the ctichout outputs. There is one bit of the field for each channel output">,
    ], "CTI Channel In Status Register">,
    Register<"CTIGATE", 0x42140, 32, [
      Field<"CTIGATEEN0", 0, 1, ReadWrite, "Enable ctichout0. Set to 0 to disable channel propagation.">,
      Field<"CTIGATEEN1", 1, 1, ReadWrite, "Enable ctichout1. Set to 0 to disable channel propagation.">,
      Field<"CTIGATEEN2", 2, 1, ReadWrite, "Enable ctichout2. Set to 0 to disable channel propagation.">,
      Field<"CTIGATEEN3", 3, 1, ReadWrite, "Enable ctichout3. Set to 0 to disable channel propagation.">,
    ], "Enable CTI Channel Gate register">,
    Register<"ASICCTL", 0x42144, 32, [
    ], "External Multiplexer Control register">,
    Register<"ITCHOUT", 0x42ee4, 32, [
      Field<"CTCHOUT", 0, 4, ReadWrite, "Sets the value of the ctichout outputs">,
    ], "Integration Test Channel Output register">,
    Register<"ITTRIGOUT", 0x42ee8, 32, [
      Field<"CTTRIGOUT", 0, 8, ReadWrite, "Sets the value of the ctitrigout outputs">,
    ], "Integration Test Trigger Output register">,
    Register<"ITCHIN", 0x42ef4, 32, [
      Field<"CTCHIN", 0, 4, Read, "Reads the value of the ctichin inputs.">,
    ], "Integration Test Channel Input register">,
    Register<"ITCTRL", 0x42f00, 32, [
      Field<"IME", 0, 1, ReadWrite, "Integration Mode Enable">,
    ], "Integration Mode Control register">,
    Register<"DEVARCH", 0x42fbc, 32, [
      Field<"ARCHID", 0, 16, Read, "Indicates the component">,
      Field<"REVISION", 16, 4, Read, "Indicates the architecture revision">,
      Field<"PRESENT", 20, 1, Read, "Indicates whether the DEVARCH register is present">,
      Field<"ARCHITECT", 21, 11, Read, "Indicates the component architect">,
    ], "Device Architecture register">,
    Register<"DEVID", 0x42fc8, 32, [
      Field<"EXTMUXNUM", 0, 5, Read, "Indicates the number of multiplexers available on Trigger Inputs and Trigger Outputs that are using asicctl. The default value of 0b00000 indicates that no multiplexing is present. This value of this bit depends on the Verilog define EXTMUXNUM that you must change accordingly.">,
      Field<"NUMTRIG", 8, 8, Read, "Number of ECT triggers available.">,
      Field<"NUMCH", 16, 4, Read, "Number of ECT channels available">,
    ], "Device Configuration register">,
    Register<"DEVTYPE", 0x42fcc, 32, [
      Field<"MAJOR", 0, 4, Read, "Major classification of the type of the debug component as specified in the ARM Architecture Specification for this debug and trace component.">,
      Field<"SUB", 4, 4, Read, "Sub-classification of the type of the debug component as specified in the ARM Architecture Specification within the major classification as specified in the MAJOR field.">,
    ], "Device Type Identifier register">,
    Register<"PIDR4", 0x42fd0, 32, [
      Field<"DES_2", 0, 4, Read, "Together, PIDR1.DES_0, PIDR2.DES_1, and PIDR4.DES_2 identify the designer of the component.">,
      Field<"SIZE", 4, 4, Read, "Always 0b0000. Indicates that the device only occupies 4KB of memory">,
    ], "CoreSight Peripheral ID4">,
    Register<"PIDR5", 0x42fd4, 32, [
    ], "CoreSight Peripheral ID5">,
    Register<"PIDR6", 0x42fd8, 32, [
    ], "CoreSight Peripheral ID6">,
    Register<"PIDR7", 0x42fdc, 32, [
    ], "CoreSight Peripheral ID7">,
    Register<"PIDR0", 0x42fe0, 32, [
      Field<"PART_0", 0, 8, Read, "Bits[7:0] of the 12-bit part number of the component. The designer of the component assigns this part number.">,
    ], "CoreSight Peripheral ID0">,
    Register<"PIDR1", 0x42fe4, 32, [
      Field<"PART_1", 0, 4, Read, "Bits[11:8] of the 12-bit part number of the component. The designer of the component assigns this part number.">,
      Field<"DES_0", 4, 4, Read, "Together, PIDR1.DES_0, PIDR2.DES_1, and PIDR4.DES_2 identify the designer of the component.">,
    ], "CoreSight Peripheral ID1">,
    Register<"PIDR2", 0x42fe8, 32, [
      Field<"DES_1", 0, 3, Read, "Together, PIDR1.DES_0, PIDR2.DES_1, and PIDR4.DES_2 identify the designer of the component.">,
      Field<"JEDEC", 3, 1, Read, "Always 1. Indicates that the JEDEC-assigned designer ID is used.">,
      Field<"REVISION", 4, 4, Read, "This device is at r1p0">,
    ], "CoreSight Peripheral ID2">,
    Register<"PIDR3", 0x42fec, 32, [
      Field<"CMOD", 0, 4, Read, "Customer Modified. Indicates whether the customer has modified the behavior of the component. In most cases, this field is 0b0000. Customers change this value when they make authorized modifications to this component.">,
      Field<"REVAND", 4, 4, Read, "Indicates minor errata fixes specific to the revision of the component being used, for example metal fixes after implementation. In most cases, this field is 0b0000. ARM recommends that the component designers ensure that a metal fix can change this field if required, for example, by driving it from registers that reset to 0b0000.">,
    ], "CoreSight Peripheral ID3">,
    Register<"CIDR0", 0x42ff0, 32, [
      Field<"PRMBL_0", 0, 8, Read, "Preamble[0]. Contains bits[7:0] of the component identification code">,
    ], "CoreSight Component ID0">,
    Register<"CIDR1", 0x42ff4, 32, [
      Field<"PRMBL_1", 0, 4, Read, "Preamble[1]. Contains bits[11:8] of the component identification code.">,
      Field<"CLASS", 4, 4, Read, "Class of the component, for example, whether the component is a ROM table or a generic CoreSight component. Contains bits[15:12] of the component identification code.">,
    ], "CoreSight Component ID1">,
    Register<"CIDR2", 0x42ff8, 32, [
      Field<"PRMBL_2", 0, 8, Read, "Preamble[2]. Contains bits[23:16] of the component identification code.">,
    ], "CoreSight Component ID2">,
    Register<"CIDR3", 0x42ffc, 32, [
      Field<"PRMBL_3", 0, 8, Read, "Preamble[3]. Contains bits[31:24] of the component identification code.">,
    ], "CoreSight Component ID3">,
  ];
}

class PPBInstance<string Name, int Base> : PeripheralInstance<Name, Base, PPBPeripheral>;
def PPB : PPBInstance<"PPB", 0xe0000000>;
def PPB_NS : PPBInstance<"PPB_NS", 0xe0020000>;

#endif // _PERIPHERALS_PPB_TD
