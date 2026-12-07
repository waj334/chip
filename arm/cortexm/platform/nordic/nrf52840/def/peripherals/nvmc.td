#ifndef _PERIPHERALS_NVMC_TD
#define _PERIPHERALS_NVMC_TD

include "base.td"

def NVMCPeripheral : PeripheralType<"NVMC", "Non Volatile Memory Controller"> {
  let accessWidth = 32;
  let registers = [
    Register<"READY", 0x400, 32, [
      Field<"READY", 0, 1, Read, "NVMC is ready or busy", [
        Enum<"Busy", 0, "NVMC is busy (on-going write or erase operation)">,
        Enum<"Ready", 1, "NVMC is ready">,
      ]>,
    ], "Ready flag">,
    Register<"READYNEXT", 0x408, 32, [
      Field<"READYNEXT", 0, 1, Read, "NVMC can accept a new write operation", [
        Enum<"Busy", 0, "NVMC cannot accept any write operation">,
        Enum<"Ready", 1, "NVMC is ready">,
      ]>,
    ], "Ready flag">,
    Register<"CONFIG", 0x504, 32, [
      Field<"WEN", 0, 2, ReadWrite, "Program memory access mode. It is strongly recommended to only activate erase and write modes when they are actively used. Enabling write or erase will invalidate the cache and keep it invalidated.", [
        Enum<"Ren", 0, "Read only access">,
        Enum<"Wen", 1, "Write enabled">,
        Enum<"Een", 2, "Erase enabled">,
      ]>,
    ], "Configuration register">,
    Register<"ERASEPAGE", 0x508, 32, [
      Field<"ERASEPAGE", 0, 32, Write, "Register for starting erase of a page in code area">,
    ], "Register for erasing a page in code area">,
    Register<"ERASEPCR1", 0x508, 32, [
      Field<"ERASEPCR1", 0, 32, Write, "Register for erasing a page in code area, equivalent to ERASEPAGE">,
    ], "Deprecated register - Register for erasing a page in code area, equivalent to ERASEPAGE">,
    Register<"ERASEALL", 0x50c, 32, [
      Field<"ERASEALL", 0, 1, Write, "Erase all non-volatile memory including UICR registers. The erase must be enabled using CONFIG.WEN before the non-volatile memory can be erased.", [
        Enum<"NoOperation", 0, "No operation">,
        Enum<"Erase", 1, "Start chip erase">,
      ]>,
    ], "Register for erasing all non-volatile user memory">,
    Register<"ERASEPCR0", 0x510, 32, [
      Field<"ERASEPCR0", 0, 32, Write, "Register for starting erase of a page in code area, equivalent to ERASEPAGE">,
    ], "Deprecated register - Register for erasing a page in code area, equivalent to ERASEPAGE">,
    Register<"ERASEUICR", 0x514, 32, [
      Field<"ERASEUICR", 0, 1, Write, "Register starting erase of all user information configuration registers. The erase must be enabled using CONFIG.WEN before the UICR can be erased.", [
        Enum<"NoOperation", 0, "No operation">,
        Enum<"Erase", 1, "Start erase of UICR">,
      ]>,
    ], "Register for erasing user information configuration registers">,
    Register<"ERASEPAGEPARTIAL", 0x518, 32, [
      Field<"ERASEPAGEPARTIAL", 0, 32, Write, "Register for starting partial erase of a page in code area">,
    ], "Register for partial erase of a page in code area">,
    Register<"ERASEPAGEPARTIALCFG", 0x51c, 32, [
      Field<"DURATION", 0, 7, ReadWrite, "Duration of the partial erase in milliseconds">,
    ], "Register for partial erase configuration">,
    Register<"ICACHECNF", 0x540, 32, [
      Field<"CACHEEN", 0, 1, ReadWrite, "Cache enable", [
        Enum<"Disabled", 0, "Disable cache. Invalidates all cache entries.">,
        Enum<"Enabled", 1, "Enable cache">,
      ]>,
      Field<"CACHEPROFEN", 8, 1, ReadWrite, "Cache profiling enable", [
        Enum<"Disabled", 0, "Disable cache profiling">,
        Enum<"Enabled", 1, "Enable cache profiling">,
      ]>,
    ], "I-code cache configuration register">,
    Register<"IHIT", 0x548, 32, [
      Field<"HITS", 0, 32, ReadWrite, "Number of cache hits. Register is writable, but only to '0'.">,
    ], "I-code cache hit counter">,
    Register<"IMISS", 0x54c, 32, [
      Field<"MISSES", 0, 32, ReadWrite, "Number of cache misses. Register is writable, but only to '0'.">,
    ], "I-code cache miss counter">,
  ];
}

class NVMCInstance<string Name, int Base> : PeripheralInstance<Name, Base, NVMCPeripheral>;
def NVMC : NVMCInstance<"NVMC", 0x4001e000>;

#endif // _PERIPHERALS_NVMC_TD
