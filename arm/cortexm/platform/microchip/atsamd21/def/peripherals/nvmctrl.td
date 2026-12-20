#ifndef _PERIPHERALS_ATSAMD21_NVMCTRL_TD
#define _PERIPHERALS_ATSAMD21_NVMCTRL_TD

include "base.td"

def NVMCTRLPeripheral : PeripheralType<"NVMCTRL", "Non-Volatile Memory Controller"> {
  let registers = [
    Register<"CTRLA", 0x0, 16, [
      Field<"CMD", 0, 7, ReadWrite, "Command", [
        Enum<"ER", 2, "Erase Row - Erases the row addressed by the ADDR register.">,
        Enum<"WP", 4, "Write Page - Writes the contents of the page buffer to the page addressed by the ADDR register.">,
        Enum<"EAR", 5, "Erase Auxiliary Row - Erases the auxiliary row addressed by the ADDR register. This command can be given only when the security bit is not set and only to the user configuration row.">,
        Enum<"WAP", 6, "Write Auxiliary Page - Writes the contents of the page buffer to the page addressed by the ADDR register. This command can be given only when the security bit is not set and only to the user configuration row.">,
        Enum<"SF", 10, "Security Flow Command">,
        Enum<"WL", 15, "Write lockbits">,
        Enum<"LR", 64, "Lock Region - Locks the region containing the address location in the ADDR register.">,
        Enum<"UR", 65, "Unlock Region - Unlocks the region containing the address location in the ADDR register.">,
        Enum<"SPRM", 66, "Sets the power reduction mode.">,
        Enum<"CPRM", 67, "Clears the power reduction mode.">,
        Enum<"PBC", 68, "Page Buffer Clear - Clears the page buffer.">,
        Enum<"SSB", 69, "Set Security Bit - Sets the security bit by writing 0x00 to the first byte in the lockbit row.">,
        Enum<"INVALL", 70, "Invalidates all cache lines.">,
      ]>,
      Field<"CMDEX", 8, 8, ReadWrite, "Command Execution", [
        Enum<"KEY", 165, "Execution Key">,
      ]>,
    ], "Control A">,
    Register<"CTRLB", 0x4, 32, [
      Field<"RWS", 1, 4, ReadWrite, "NVM Read Wait States", [
        Enum<"SINGLE", 0, "Single Auto Wait State">,
        Enum<"HALF", 1, "Half Auto Wait State">,
        Enum<"DUAL", 2, "Dual Auto Wait State">,
      ]>,
      Field<"MANW", 7, 1, ReadWrite, "Manual Write">,
      Field<"SLEEPPRM", 8, 2, ReadWrite, "Power Reduction Mode during Sleep", [
        Enum<"WAKEONACCESS", 0, "NVM block enters low-power mode when entering sleep.NVM block exits low-power mode upon first access.">,
        Enum<"WAKEUPINSTANT", 1, "NVM block enters low-power mode when entering sleep.NVM block exits low-power mode when exiting sleep.">,
        Enum<"DISABLED", 3, "Auto power reduction disabled.">,
      ]>,
      Field<"READMODE", 16, 2, ReadWrite, "NVMCTRL Read Mode", [
        Enum<"NO_MISS_PENALTY", 0, "The NVM Controller (cache system) does not insert wait states on a cache miss. Gives the best system performance.">,
        Enum<"LOW_POWER", 1, "Reduces power consumption of the cache system, but inserts a wait state each time there is a cache miss. This mode may not be relevant if CPU performance is required, as the application will be stalled and may lead to increase run time.">,
        Enum<"DETERMINISTIC", 2, "The cache system ensures that a cache hit or miss takes the same amount of time, determined by the number of programmed flash wait states. This mode can be used for real-time applications that require deterministic execution timings.">,
      ]>,
      Field<"CACHEDIS", 18, 1, ReadWrite, "Cache Disable">,
    ], "Control B">,
    Register<"PARAM", 0x8, 32, [
      Field<"NVMP", 0, 16, ReadWrite, "NVM Pages">,
      Field<"PSZ", 16, 3, ReadWrite, "Page Size", [
        Enum<"V_8", 0, "8 bytes">,
        Enum<"V_16", 1, "16 bytes">,
        Enum<"V_32", 2, "32 bytes">,
        Enum<"V_64", 3, "64 bytes">,
        Enum<"V_128", 4, "128 bytes">,
        Enum<"V_256", 5, "256 bytes">,
        Enum<"V_512", 6, "512 bytes">,
        Enum<"V_1024", 7, "1024 bytes">,
      ]>,
    ], "NVM Parameter">,
    Register<"INTENCLR", 0xc, 8, [
      Field<"READY", 0, 1, ReadWriteOneToClear, "NVM Ready Interrupt Enable">,
      Field<"ERROR", 1, 1, ReadWriteOneToClear, "Error Interrupt Enable">,
    ], "Interrupt Enable Clear">,
    Register<"INTENSET", 0x10, 8, [
      Field<"READY", 0, 1, ReadWriteOneToSet, "NVM Ready Interrupt Enable">,
      Field<"ERROR", 1, 1, ReadWriteOneToSet, "Error Interrupt Enable">,
    ], "Interrupt Enable Set">,
    Register<"INTFLAG", 0x14, 8, [
      Field<"READY", 0, 1, ReadWriteOneToClear, "NVM Ready">,
      Field<"ERROR", 1, 1, ReadWriteOneToClear, "Error">,
    ], "Interrupt Flag Status and Clear">,
    Register<"STATUS", 0x18, 16, [
      Field<"PRM", 0, 1, Read, "Power Reduction Mode">,
      Field<"LOAD", 1, 1, ReadWriteOneToClear, "NVM Page Buffer Active Loading">,
      Field<"PROGE", 2, 1, ReadWriteOneToClear, "Programming Error Status">,
      Field<"LOCKE", 3, 1, ReadWriteOneToClear, "Lock Error Status">,
      Field<"NVME", 4, 1, ReadWriteOneToClear, "NVM Error">,
      Field<"SB", 8, 1, Read, "Security Bit Status">,
    ], "Status">,
    Register<"ADDR", 0x1c, 32, [
      Field<"ADDR", 0, 22, ReadWrite, "NVM Address">,
    ], "Address">,
    Register<"LOCK", 0x20, 16, [
      Field<"LOCK", 0, 16, ReadWrite, "Region Lock Bits">,
    ], "Lock Section">,
  ];
}

def NVMCTRL : PeripheralInstance<"NVMCTRL", 0x41004000, NVMCTRLPeripheral>;

#endif // _PERIPHERALS_ATSAMD21_NVMCTRL_TD
