#ifndef _PERIPHERALS_ATSAMX5X_CMCC_TD
#define _PERIPHERALS_ATSAMX5X_CMCC_TD

include "base.td"

def CMCCPeripheral : PeripheralType<"CMCC", "Cortex M Cache Controller"> {
  let registers = [
    Register<"TYPE", 0x0, 32, [
      Field<"GCLK", 1, 1, ReadOnly, "dynamic Clock Gating supported">,
      Field<"RRP", 4, 1, ReadOnly, "Round Robin Policy supported">,
      Field<"WAYNUM", 5, 2, ReadOnly, "Number of Way", [
        Enum<"DMAPPED", 0, "Direct Mapped Cache">,
        Enum<"ARCH2WAY", 1, "2-WAY set associative">,
        Enum<"ARCH4WAY", 2, "4-WAY set associative">,
      ]>,
      Field<"LCKDOWN", 7, 1, ReadOnly, "Lock Down supported">,
      Field<"CSIZE", 8, 3, ReadOnly, "Cache Size", [
        Enum<"CSIZE_1KB", 0, "Cache Size is 1 KB">,
        Enum<"CSIZE_2KB", 1, "Cache Size is 2 KB">,
        Enum<"CSIZE_4KB", 2, "Cache Size is 4 KB">,
        Enum<"CSIZE_8KB", 3, "Cache Size is 8 KB">,
        Enum<"CSIZE_16KB", 4, "Cache Size is 16 KB">,
        Enum<"CSIZE_32KB", 5, "Cache Size is 32 KB">,
        Enum<"CSIZE_64KB", 6, "Cache Size is 64 KB">,
      ]>,
      Field<"CLSIZE", 11, 3, ReadOnly, "Cache Line Size", [
        Enum<"CLSIZE_4B", 0, "Cache Line Size is 4 bytes">,
        Enum<"CLSIZE_8B", 1, "Cache Line Size is 8 bytes">,
        Enum<"CLSIZE_16B", 2, "Cache Line Size is 16 bytes">,
        Enum<"CLSIZE_32B", 3, "Cache Line Size is 32 bytes">,
        Enum<"CLSIZE_64B", 4, "Cache Line Size is 64 bytes">,
        Enum<"CLSIZE_128B", 5, "Cache Line Size is 128 bytes">,
      ]>,
    ], "Cache Type Register">,
    Register<"CFG", 0x4, 32, [
      Field<"ICDIS", 1, 1, ReadWrite, "Instruction Cache Disable">,
      Field<"DCDIS", 2, 1, ReadWrite, "Data Cache Disable">,
      Field<"CSIZESW", 4, 3, ReadWrite, "Cache size configured by software", [
        Enum<"CONF_CSIZE_1KB", 0, "The Cache Size is configured to 1KB">,
        Enum<"CONF_CSIZE_2KB", 1, "The Cache Size is configured to 2KB">,
        Enum<"CONF_CSIZE_4KB", 2, "The Cache Size is configured to 4KB">,
        Enum<"CONF_CSIZE_8KB", 3, "The Cache Size is configured to 8KB">,
        Enum<"CONF_CSIZE_16KB", 4, "The Cache Size is configured to 16KB">,
        Enum<"CONF_CSIZE_32KB", 5, "The Cache Size is configured to 32KB">,
        Enum<"CONF_CSIZE_64KB", 6, "The Cache Size is configured to 64KB">,
      ]>,
    ], "Cache Configuration Register">,
    Register<"CTRL", 0x8, 32, [
      Field<"CEN", 0, 1, WriteOnly, "Cache Controller Enable">,
    ], "Cache Control Register">,
    Register<"SR", 0xc, 32, [
      Field<"CSTS", 0, 1, ReadOnly, "Cache Controller Status">,
    ], "Cache Status Register">,
    Register<"LCKWAY", 0x10, 32, [
      Field<"LCKWAY", 0, 4, ReadWrite, "Lockdown way Register">,
    ], "Cache Lock per Way Register">,
    Register<"MAINT0", 0x20, 32, [
      Field<"INVALL", 0, 1, WriteOnly, "Cache Controller invalidate All">,
    ], "Cache Maintenance Register 0">,
    Register<"MAINT1", 0x24, 32, [
      Field<"INDEX", 4, 8, WriteOnly, "Invalidate Index">,
      Field<"WAY", 28, 4, WriteOnly, "Invalidate Way", [
        Enum<"WAY0", 0, "Way 0 is selection for index invalidation">,
        Enum<"WAY1", 1, "Way 1 is selection for index invalidation">,
        Enum<"WAY2", 2, "Way 2 is selection for index invalidation">,
        Enum<"WAY3", 3, "Way 3 is selection for index invalidation">,
      ]>,
    ], "Cache Maintenance Register 1">,
    Register<"MCFG", 0x28, 32, [
      Field<"MODE", 0, 2, ReadWrite, "Cache Controller Monitor Counter Mode", [
        Enum<"CYCLE_COUNT", 0, "Cycle counter">,
        Enum<"IHIT_COUNT", 1, "Instruction hit counter">,
        Enum<"DHIT_COUNT", 2, "Data hit counter">,
      ]>,
    ], "Cache Monitor Configuration Register">,
    Register<"MEN", 0x2c, 32, [
      Field<"MENABLE", 0, 1, ReadWrite, "Cache Controller Monitor Enable">,
    ], "Cache Monitor Enable Register">,
    Register<"MCTRL", 0x30, 32, [
      Field<"SWRST", 0, 1, WriteOneToSet, "Cache Controller Software Reset">,
    ], "Cache Monitor Control Register">,
    Register<"MSR", 0x34, 32, [
      Field<"EVENT_CNT", 0, 32, ReadOnly, "Monitor Event Counter">,
    ], "Cache Monitor Status Register">,
  ];
}

def CMCC : PeripheralInstance<"CMCC", 0x41006000, CMCCPeripheral>;

#endif // _PERIPHERALS_ATSAMX5X_CMCC_TD
