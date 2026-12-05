#ifndef _PERIPHERALS_BOOTRAM_TD
#define _PERIPHERALS_BOOTRAM_TD

include "base.td"

def BOOTRAMPeripheral : PeripheralType<"BOOTRAM", "Additional registers mapped adjacent to the bootram, for use by the bootrom."> {
  let accessWidth = 32;
  let registers = [
    Register<"WRITE_ONCE0", 0x800, 32, [
      Field<"WRITE_ONCE0", 0, 32, ReadWrite>,
    ], "This registers always ORs writes into its current contents. Once a bit is set, it can only be cleared by a reset.">,
    Register<"WRITE_ONCE1", 0x804, 32, [
      Field<"WRITE_ONCE1", 0, 32, ReadWrite>,
    ], "This registers always ORs writes into its current contents. Once a bit is set, it can only be cleared by a reset.">,
    Register<"BOOTLOCK_STAT", 0x808, 32, [
      Field<"BOOTLOCK_STAT", 0, 8, ReadWrite>,
    ], "Bootlock status register. 1=unclaimed, 0=claimed. These locks function identically to the SIO spinlocks, but are reserved for bootrom use.">,
    Register<"BOOTLOCK0", 0x80c, 32, [
      Field<"BOOTLOCK0", 0, 32, ReadWrite>,
    ], "Read to claim and check. Write to unclaim. The value returned on successful claim is 1 << n, and on failed claim is zero.">,
    Register<"BOOTLOCK1", 0x810, 32, [
      Field<"BOOTLOCK1", 0, 32, ReadWrite>,
    ], "Read to claim and check. Write to unclaim. The value returned on successful claim is 1 << n, and on failed claim is zero.">,
    Register<"BOOTLOCK2", 0x814, 32, [
      Field<"BOOTLOCK2", 0, 32, ReadWrite>,
    ], "Read to claim and check. Write to unclaim. The value returned on successful claim is 1 << n, and on failed claim is zero.">,
    Register<"BOOTLOCK3", 0x818, 32, [
      Field<"BOOTLOCK3", 0, 32, ReadWrite>,
    ], "Read to claim and check. Write to unclaim. The value returned on successful claim is 1 << n, and on failed claim is zero.">,
    Register<"BOOTLOCK4", 0x81c, 32, [
      Field<"BOOTLOCK4", 0, 32, ReadWrite>,
    ], "Read to claim and check. Write to unclaim. The value returned on successful claim is 1 << n, and on failed claim is zero.">,
    Register<"BOOTLOCK5", 0x820, 32, [
      Field<"BOOTLOCK5", 0, 32, ReadWrite>,
    ], "Read to claim and check. Write to unclaim. The value returned on successful claim is 1 << n, and on failed claim is zero.">,
    Register<"BOOTLOCK6", 0x824, 32, [
      Field<"BOOTLOCK6", 0, 32, ReadWrite>,
    ], "Read to claim and check. Write to unclaim. The value returned on successful claim is 1 << n, and on failed claim is zero.">,
    Register<"BOOTLOCK7", 0x828, 32, [
      Field<"BOOTLOCK7", 0, 32, ReadWrite>,
    ], "Read to claim and check. Write to unclaim. The value returned on successful claim is 1 << n, and on failed claim is zero.">,
  ];
}

class BOOTRAMInstance<string Name, int Base> : PeripheralInstance<Name, Base, BOOTRAMPeripheral>;
def BOOTRAM : BOOTRAMInstance<"BOOTRAM", 0x400e0000>;

#endif // _PERIPHERALS_BOOTRAM_TD
