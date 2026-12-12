#ifndef _PERIPHERALS_ATSAMX5X_NVMCTRL_TD
#define _PERIPHERALS_ATSAMX5X_NVMCTRL_TD

include "base.td"

def NVMCTRLPeripheral : PeripheralType<"NVMCTRL", "Non-Volatile Memory Controller"> {
  let registers = [
    Register<"CTRLA", 0x0, 16, [
      Field<"AUTOWS", 2, 1, ReadWrite, "Auto Wait State Enable">,
      Field<"SUSPEN", 3, 1, ReadWrite, "Suspend Enable">,
      Field<"WMODE", 4, 2, ReadWrite, "Write Mode", [ Enum<"MAN", 0, "Manual Write">, Enum<"ADW", 1, "Automatic Double Word Write">, Enum<"AQW", 2, "Automatic Quad Word">, Enum<"AP", 3, "Automatic Page Write"> ]>,
      Field<"PRM", 6, 2, ReadWrite, "Power Reduction Mode during Sleep", [ Enum<"SEMIAUTO", 0, "NVM block enters low-power mode when entering standby mode. NVM block enters low-power mode when SPRM command is issued. NVM block exits low-power mode upon first access.">, Enum<"FULLAUTO", 1, "NVM block enters low-power mode when entering standby mode. NVM block enters low-power mode when SPRM command is issued. NVM block exits low-power mode when system is not in standby mode.">, Enum<"MANUAL", 3, "NVM block does not enter low-power mode when entering standby mode. NVM block enters low-power mode when SPRM command is issued. NVM block exits low-power mode upon first access."> ]>,
      Field<"RWS", 8, 4, ReadWrite, "NVM Read Wait States">,
      Field<"AHBNS0", 12, 1, ReadWrite, "Force AHB0 access to NONSEQ, burst transfers are continuously rearbitrated">,
      Field<"AHBNS1", 13, 1, ReadWrite, "Force AHB1 access to NONSEQ, burst transfers are continuously rearbitrated">,
      Field<"CACHEDIS0", 14, 1, ReadWrite, "AHB0 Cache Disable">,
      Field<"CACHEDIS1", 15, 1, ReadWrite, "AHB1 Cache Disable">,
    ], "Control A">,
    Register<"CTRLB", 0x4, 16, [
      Field<"CMD", 0, 7, WriteOnly, "Command", [ Enum<"EP", 0, "Erase Page - Only supported in the USER and AUX pages.">, Enum<"EB", 1, "Erase Block - Erases the block addressed by the ADDR register, not supported in the user page">, Enum<"WP", 3, "Write Page - Writes the contents of the page buffer to the page addressed by the ADDR register, not supported in the user page">, Enum<"WQW", 4, "Write Quad Word - Writes a 128-bit word at the location addressed by the ADDR register.">, Enum<"SWRST", 16, "Software Reset - Power-Cycle the NVM memory and replay the device automatic calibration procedure and resets the module configuration registers">, Enum<"LR", 17, "Lock Region - Locks the region containing the address location in the ADDR register.">, Enum<"UR", 18, "Unlock Region - Unlocks the region containing the address location in the ADDR register.">, Enum<"SPRM", 19, "Sets the power reduction mode.">, Enum<"CPRM", 20, "Clears the power reduction mode.">, Enum<"PBC", 21, "Page Buffer Clear - Clears the page buffer.">, Enum<"SSB", 22, "Set Security Bit">, Enum<"BKSWRST", 23, "Bank swap and system reset, if SMEE is used also reallocate SMEE data into the opposite BANK">, Enum<"CELCK", 24, "Chip Erase Lock - DSU.CE command is not available">, Enum<"CEULCK", 25, "Chip Erase Unlock - DSU.CE command is available">, Enum<"SBPDIS", 26, "Sets STATUS.BPDIS, Boot loader protection is discarded until CBPDIS is issued or next start-up sequence">, Enum<"CBPDIS", 27, "Clears STATUS.BPDIS, Boot loader protection is not discarded">, Enum<"ASEES0", 48, "Activate SmartEEPROM Sector 0, deactivate Sector 1">, Enum<"ASEES1", 49, "Activate SmartEEPROM Sector 1, deactivate Sector 0">, Enum<"SEERALOC", 50, "Starts SmartEEPROM sector reallocation algorithm">, Enum<"SEEFLUSH", 51, "Flush SMEE data when in buffered mode">, Enum<"LSEE", 52, "Lock access to SmartEEPROM data from any mean">, Enum<"USEE", 53, "Unlock access to SmartEEPROM data">, Enum<"LSEER", 54, "Lock access to the SmartEEPROM Register Address Space (above 64KB)">, Enum<"USEER", 55, "Unlock access to the SmartEEPROM Register Address Space (above 64KB)"> ]>,
      Field<"CMDEX", 8, 8, WriteOnly, "Command Execution", [ Enum<"KEY", 165, "Execution Key"> ]>,
    ], "Control B">,
    Register<"PARAM", 0x8, 32, [
      Field<"NVMP", 0, 16, ReadOnly, "NVM Pages">,
      Field<"PSZ", 16, 3, ReadOnly, "Page Size", [ Enum<"V_8", 0, "8 bytes">, Enum<"V_16", 1, "16 bytes">, Enum<"V_32", 2, "32 bytes">, Enum<"V_64", 3, "64 bytes">, Enum<"V_128", 4, "128 bytes">, Enum<"V_256", 5, "256 bytes">, Enum<"V_512", 6, "512 bytes">, Enum<"V_1024", 7, "1024 bytes"> ]>,
      Field<"SEE", 31, 1, ReadOnly, "SmartEEPROM Supported", [ Enum<"A", 10, "163840 bytes">, Enum<"V_9", 9, "147456 bytes">, Enum<"V_8", 8, "131072 bytes">, Enum<"V_7", 7, "114688 bytes">, Enum<"V_6", 6, "98304 bytes">, Enum<"V_5", 5, "81920 bytes">, Enum<"V_4", 4, "65536 bytes">, Enum<"V_3", 3, "49152 bytes">, Enum<"V_2", 2, "32768 bytes">, Enum<"V_1", 1, "16384 bytes">, Enum<"V_0", 0, "0 bytes"> ]>,
    ], "NVM Parameter">,
    Register<"INTENCLR", 0xc, 16, [
      Field<"DONE", 0, 1, ReadWriteOneToClear, "Command Done Interrupt Clear">,
      Field<"ADDRE", 1, 1, ReadWriteOneToClear, "Address Error">,
      Field<"PROGE", 2, 1, ReadWriteOneToClear, "Programming Error Interrupt Clear">,
      Field<"LOCKE", 3, 1, ReadWriteOneToClear, "Lock Error Interrupt Clear">,
      Field<"ECCSE", 4, 1, ReadWriteOneToClear, "ECC Single Error Interrupt Clear">,
      Field<"ECCDE", 5, 1, ReadWriteOneToClear, "ECC Dual Error Interrupt Clear">,
      Field<"NVME", 6, 1, ReadWriteOneToClear, "NVM Error Interrupt Clear">,
      Field<"SUSP", 7, 1, ReadWriteOneToClear, "Suspended Write Or Erase Interrupt Clear">,
      Field<"SEESFULL", 8, 1, ReadWriteOneToClear, "Active SEES Full Interrupt Clear">,
      Field<"SEESOVF", 9, 1, ReadWriteOneToClear, "Active SEES Overflow Interrupt Clear">,
      Field<"SEEWRC", 10, 1, ReadWriteOneToClear, "SEE Write Completed Interrupt Clear">,
    ], "Interrupt Enable Clear">,
    Register<"INTENSET", 0xe, 16, [
      Field<"DONE", 0, 1, ReadWriteOneToSet, "Command Done Interrupt Enable">,
      Field<"ADDRE", 1, 1, ReadWriteOneToSet, "Address Error Interrupt Enable">,
      Field<"PROGE", 2, 1, ReadWriteOneToSet, "Programming Error Interrupt Enable">,
      Field<"LOCKE", 3, 1, ReadWriteOneToSet, "Lock Error Interrupt Enable">,
      Field<"ECCSE", 4, 1, ReadWriteOneToSet, "ECC Single Error Interrupt Enable">,
      Field<"ECCDE", 5, 1, ReadWriteOneToSet, "ECC Dual Error Interrupt Enable">,
      Field<"NVME", 6, 1, ReadWriteOneToSet, "NVM Error Interrupt Enable">,
      Field<"SUSP", 7, 1, ReadWriteOneToSet, "Suspended Write Or Erase Interrupt Enable">,
      Field<"SEESFULL", 8, 1, ReadWriteOneToSet, "Active SEES Full Interrupt Enable">,
      Field<"SEESOVF", 9, 1, ReadWriteOneToSet, "Active SEES Overflow Interrupt Enable">,
      Field<"SEEWRC", 10, 1, ReadWriteOneToSet, "SEE Write Completed Interrupt Enable">,
    ], "Interrupt Enable Set">,
    Register<"INTFLAG", 0x10, 16, [
      Field<"DONE", 0, 1, ReadWriteOneToClear, "Command Done">,
      Field<"ADDRE", 1, 1, ReadWriteOneToClear, "Address Error">,
      Field<"PROGE", 2, 1, ReadWriteOneToClear, "Programming Error">,
      Field<"LOCKE", 3, 1, ReadWriteOneToClear, "Lock Error">,
      Field<"ECCSE", 4, 1, ReadWriteOneToClear, "ECC Single Error">,
      Field<"ECCDE", 5, 1, ReadWriteOneToClear, "ECC Dual Error">,
      Field<"NVME", 6, 1, ReadWriteOneToClear, "NVM Error">,
      Field<"SUSP", 7, 1, ReadWriteOneToClear, "Suspended Write Or Erase Operation">,
      Field<"SEESFULL", 8, 1, ReadWriteOneToClear, "Active SEES Full">,
      Field<"SEESOVF", 9, 1, ReadWriteOneToClear, "Active SEES Overflow">,
      Field<"SEEWRC", 10, 1, ReadWriteOneToClear, "SEE Write Completed">,
    ], "Interrupt Flag Status and Clear">,
    Register<"STATUS", 0x12, 16, [
      Field<"READY", 0, 1, ReadOnly, "Ready to accept a command">,
      Field<"PRM", 1, 1, ReadOnly, "Power Reduction Mode">,
      Field<"LOAD", 2, 1, ReadOnly, "NVM Page Buffer Active Loading">,
      Field<"SUSP", 3, 1, ReadOnly, "NVM Write Or Erase Operation Is Suspended">,
      Field<"AFIRST", 4, 1, ReadOnly, "BANKA First">,
      Field<"BPDIS", 5, 1, ReadOnly, "Boot Loader Protection Disable">,
      Field<"BOOTPROT", 8, 4, ReadOnly, "Boot Loader Protection Size", [ Enum<"V_0", 15, "0 kbytes">, Enum<"V_8", 14, "8 kbytes">, Enum<"V_16", 13, "16 kbytes">, Enum<"V_24", 12, "24 kbytes">, Enum<"V_32", 11, "32 kbytes">, Enum<"V_40", 10, "40 kbytes">, Enum<"V_48", 9, "48 kbytes">, Enum<"V_56", 8, "56 kbytes">, Enum<"V_64", 7, "64 kbytes">, Enum<"V_72", 6, "72 kbytes">, Enum<"V_80", 5, "80 kbytes">, Enum<"V_88", 4, "88 kbytes">, Enum<"V_96", 3, "96 kbytes">, Enum<"V_104", 2, "104 kbytes">, Enum<"V_112", 1, "112 kbytes">, Enum<"V_120", 0, "120 kbytes"> ]>,
    ], "Status">,
    Register<"ADDR", 0x14, 32, [
      Field<"ADDR", 0, 24, ReadWrite, "NVM Address">,
    ], "Address">,
    Register<"RUNLOCK", 0x18, 32, [
      Field<"RUNLOCK", 0, 32, ReadOnly, "Region Un-Lock Bits">,
    ], "Lock Section">,
    RepeatingRegister<"PBLDATA", 2, 0x1c, 32, [
      Field<"DATA", 0, 32, ReadOnly, "Page Buffer Data">,
    ], "Page Buffer Load Data x">,
    Register<"ECCERR", 0x24, 32, [
      Field<"ADDR", 0, 24, ReadOnly, "Error Address">,
      Field<"TYPEL", 28, 2, ReadOnly, "Low Double-Word Error Type", [ Enum<"None", 0, "No Error Detected Since Last Read">, Enum<"Single", 1, "At Least One Single Error Detected Since last Read">, Enum<"Dual", 2, "At Least One Dual Error Detected Since Last Read"> ]>,
      Field<"TYPEH", 30, 2, ReadOnly, "High Double-Word Error Type", [ Enum<"None", 0, "No Error Detected Since Last Read">, Enum<"Single", 1, "At Least One Single Error Detected Since last Read">, Enum<"Dual", 2, "At Least One Dual Error Detected Since Last Read"> ]>,
    ], "ECC Error Status Register">,
    Register<"DBGCTRL", 0x28, 8, [
      Field<"ECCDIS", 0, 1, ReadWrite, "Debugger ECC Read Disable">,
      Field<"ECCELOG", 1, 1, ReadWrite, "Debugger ECC Error Tracking Mode">,
    ], "Debug Control">,
    Register<"SEECFG", 0x2a, 8, [
      Field<"WMODE", 0, 1, ReadWrite, "Write Mode", [ Enum<"UNBUFFERED", 0, "A NVM write command is issued after each write in the pagebuffer">, Enum<"BUFFERED", 1, "A NVM write command is issued when a write to a new page is requested"> ]>,
      Field<"APRDIS", 1, 1, ReadWrite, "Automatic Page Reallocation Disable">,
    ], "SmartEEPROM Configuration Register">,
    Register<"SEESTAT", 0x2c, 32, [
      Field<"ASEES", 0, 1, ReadOnly, "Active SmartEEPROM Sector">,
      Field<"LOAD", 1, 1, ReadOnly, "Page Buffer Loaded">,
      Field<"BUSY", 2, 1, ReadOnly, "Busy">,
      Field<"LOCK", 3, 1, ReadOnly, "SmartEEPROM Write Access Is Locked">,
      Field<"RLOCK", 4, 1, ReadOnly, "SmartEEPROM Write Access To Register Address Space Is Locked">,
      Field<"SBLK", 8, 4, ReadOnly, "Blocks Number In a Sector">,
      Field<"PSZ", 16, 3, ReadOnly, "SmartEEPROM Page Size">,
    ], "SmartEEPROM Status Register">,
  ];
}

def NVMCTRL : PeripheralInstance<"NVMCTRL", 0x41004000, NVMCTRLPeripheral>;

#endif // _PERIPHERALS_ATSAMX5X_NVMCTRL_TD
