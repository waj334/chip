#ifndef _PERIPHERALS_AAR_TD
#define _PERIPHERALS_AAR_TD

include "base.td"

def AARPeripheral : PeripheralType<"AAR", "Accelerated Address Resolver"> {
  let accessWidth = 32;
  let registers = [
    Register<"TASKS_START", 0x0, 32, [
      Field<"TASKS_START", 0, 1, Write, "Start resolving addresses based on IRKs specified in the IRK data structure", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Start resolving addresses based on IRKs specified in the IRK data structure">,
    Register<"TASKS_STOP", 0x8, 32, [
      Field<"TASKS_STOP", 0, 1, Write, "Stop resolving addresses", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Stop resolving addresses">,
    Register<"EVENTS_END", 0x100, 32, [
      Field<"EVENTS_END", 0, 1, ReadWrite, "Address resolution procedure complete", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Address resolution procedure complete">,
    Register<"EVENTS_RESOLVED", 0x104, 32, [
      Field<"EVENTS_RESOLVED", 0, 1, ReadWrite, "Address resolved", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Address resolved">,
    Register<"EVENTS_NOTRESOLVED", 0x108, 32, [
      Field<"EVENTS_NOTRESOLVED", 0, 1, ReadWrite, "Address not resolved", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Address not resolved">,
    Register<"INTENSET", 0x304, 32, [
      Field<"END", 0, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event END", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"RESOLVED", 1, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event RESOLVED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"NOTRESOLVED", 2, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event NOTRESOLVED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
    ], "Enable interrupt">,
    Register<"INTENCLR", 0x308, 32, [
      Field<"END", 0, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event END", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"RESOLVED", 1, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event RESOLVED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"NOTRESOLVED", 2, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event NOTRESOLVED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
    ], "Disable interrupt">,
    Register<"STATUS", 0x400, 32, [
      Field<"STATUS", 0, 4, Read, "The IRK that was used last time an address was resolved">,
    ], "Resolution status">,
    Register<"ENABLE", 0x500, 32, [
      Field<"ENABLE", 0, 2, ReadWrite, "Enable or disable AAR", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 3, "Enable">,
      ]>,
    ], "Enable AAR">,
    Register<"NIRK", 0x504, 32, [
      Field<"NIRK", 0, 5, ReadWrite, "Number of Identity Root Keys available in the IRK data structure">,
    ], "Number of IRKs">,
    Register<"IRKPTR", 0x508, 32, [
      Field<"IRKPTR", 0, 32, ReadWrite, "Pointer to the IRK data structure">,
    ], "Pointer to IRK data structure">,
    Register<"ADDRPTR", 0x510, 32, [
      Field<"ADDRPTR", 0, 32, ReadWrite, "Pointer to the resolvable address (6-bytes)">,
    ], "Pointer to the resolvable address">,
    Register<"SCRATCHPTR", 0x514, 32, [
      Field<"SCRATCHPTR", 0, 32, ReadWrite, "Pointer to a scratch data area used for temporary storage during resolution. A space of minimum 3 bytes must be reserved.">,
    ], "Pointer to data area used for temporary storage">,
  ];
}

class AARInstance<string Name, int Base> : PeripheralInstance<Name, Base, AARPeripheral>;
def AAR : AARInstance<"AAR", 0x4000f000>;

#endif // _PERIPHERALS_AAR_TD
