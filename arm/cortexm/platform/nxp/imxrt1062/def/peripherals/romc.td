#ifndef _PERIPHERALS_ROMC_TD
#define _PERIPHERALS_ROMC_TD

include "base.td"

def ROMCPeripheral : PeripheralType<"ROMC", "ROMC"> {
  let accessWidth = 32;
  let registers = [
    RepeatingRegister<"ROMPATCHD", 8, 0xd4, 32, [
      Field<"DATAX", 0, 32, ReadWrite, "Data Fix Registers - Stores the data used for 1-word data fix operations">,
    ], "ROMC Data Registers">,
    Register<"ROMPATCHCNTL", 0xf4, 32, [
      Field<"DATAFIX", 0, 8, ReadWrite, "Data Fix Enable - Controls the use of the first 8 address comparators for 1-word data fix or for code patch routine", [
        Enum<"DATAFIX_0", 0, "Address comparator triggers a opcode patch">,
        Enum<"DATAFIX_1", 1, "Address comparator triggers a data fix">,
      ]>,
      Field<"DIS", 29, 1, ReadWrite, "ROMC Disable -- This bit, when set, disables all ROMC operations", [
        Enum<"DIS_0", 0, "Does not affect any ROMC functions (default)">,
        Enum<"DIS_1", 1, "Disable all ROMC functions: data fixing, and opcode patching">,
      ]>,
    ], "ROMC Control Register">,
    Register<"ROMPATCHENH", 0xf8, 32, [
    ], "ROMC Enable Register High">,
    Register<"ROMPATCHENL", 0xfc, 32, [
      Field<"ENABLE", 0, 16, ReadWrite, "Enable Address Comparator - This bit enables the corresponding address comparator to trigger an event", [
        Enum<"ENABLE_0", 0, "Address comparator disabled">,
        Enum<"ENABLE_1", 1, "Address comparator enabled, ROMC will trigger a opcode patch or data fix event upon matching of the associated address">,
      ]>,
    ], "ROMC Enable Register Low">,
    RepeatingRegister<"ROMPATCHA", 16, 0x100, 32, [
      Field<"THUMBX", 0, 1, ReadWrite, "THUMB Comparator Select - Indicates that this address will trigger a THUMB opcode patch or an Arm opcode patch", [
        Enum<"THUMBX_0", 0, "Arm patch">,
        Enum<"THUMBX_1", 1, "THUMB patch (ignore if data fix)">,
      ]>,
      Field<"ADDRX", 1, 22, ReadWrite, "Address Comparator Registers - Indicates the memory address to be watched">,
    ], "ROMC Address Registers">,
    Register<"ROMPATCHSR", 0x208, 32, [
      Field<"SOURCE", 0, 6, Read, "ROMC Source Number - Binary encoding of the number of the address comparator which has an address match in the most recent patch event on ROMC AHB", [
        Enum<"SOURCE_0", 0, "Address Comparator 0 matched">,
        Enum<"SOURCE_1", 1, "Address Comparator 1 matched">,
        Enum<"SOURCE_15", 15, "Address Comparator 15 matched">,
      ]>,
      Field<"SW", 17, 1, ReadWriteOneToClear, "ROMC AHB Multiple Address Comparator matches Indicator - Indicates that multiple address comparator matches occurred", [
        Enum<"SW_0", 0, "no event or comparator collisions">,
        Enum<"SW_1", 1, "a collision has occurred">,
      ]>,
    ], "ROMC Status Register">,
  ];
}

class ROMCInstance<string Name, int Base> : PeripheralInstance<Name, Base, ROMCPeripheral>;
def ROMC : ROMCInstance<"ROMC", 0x40180000>;

#endif // _PERIPHERALS_ROMC_TD
