#ifndef _PERIPHERALS_ACL_TD
#define _PERIPHERALS_ACL_TD

include "base.td"

def ACL_ACLPeripheral : PeripheralType<"ACL", "Unspecified"> {
  let accessWidth = 32;
  let size = 0x10;
  let registers = [
    Register<"ADDR", 0x0, 32, [
      Field<"ADDR", 0, 32, ReadWrite, "Start address of flash region n. The start address must point to a flash page boundary.">,
    ], "Description cluster: Start address of region to protect. The start address must be word-aligned.">,
    Register<"SIZE", 0x4, 32, [
      Field<"SIZE", 0, 32, ReadWrite, "Size of flash region n in bytes. Must be a multiple of the flash page size.">,
    ], "Description cluster: Size of region to protect counting from address ACL[n].ADDR. Write '0' as no effect.">,
    Register<"PERM", 0x8, 32, [
      Field<"WRITE", 1, 1, ReadWrite, "Configure write and erase permissions for region n. Write '0' has no effect.", [
        Enum<"Enable", 0, "Allow write and erase instructions to region n">,
        Enum<"Disable", 1, "Block write and erase instructions to region n">,
      ]>,
      Field<"READ", 2, 1, ReadWrite, "Configure read permissions for region n. Write '0' has no effect.", [
        Enum<"Enable", 0, "Allow read instructions to region n">,
        Enum<"Disable", 1, "Block read instructions to region n">,
      ]>,
    ], "Description cluster: Access permissions for region n as defined by start address ACL[n].ADDR and size ACL[n].SIZE">,
  ];
}

def ACLPeripheral : PeripheralType<"ACL", "Access control lists"> {
  let accessWidth = 32;
  let subgroups = [
    PeripheralSubgroup<"ACL", 0x800, 8, ACL_ACLPeripheral, 16>,
  ];
}

class ACLInstance<string Name, int Base> : PeripheralInstance<Name, Base, ACLPeripheral>;
def ACL : ACLInstance<"ACL", 0x4001e000>;

#endif // _PERIPHERALS_ACL_TD
