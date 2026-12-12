#ifndef _PERIPHERALS_ECB_TD
#define _PERIPHERALS_ECB_TD

include "base.td"

def ECBPeripheral : PeripheralType<"ECB", "AES ECB Mode Encryption"> {
  let accessWidth = 32;
  let registers = [
    Register<"TASKS_STARTECB", 0x0, 32, [
      Field<"TASKS_STARTECB", 0, 1, Write, "Start ECB block encrypt", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Start ECB block encrypt">,
    Register<"TASKS_STOPECB", 0x4, 32, [
      Field<"TASKS_STOPECB", 0, 1, Write, "Abort a possible executing ECB operation", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Abort a possible executing ECB operation">,
    Register<"EVENTS_ENDECB", 0x100, 32, [
      Field<"EVENTS_ENDECB", 0, 1, ReadWrite, "ECB block encrypt complete", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "ECB block encrypt complete">,
    Register<"EVENTS_ERRORECB", 0x104, 32, [
      Field<"EVENTS_ERRORECB", 0, 1, ReadWrite, "ECB block encrypt aborted because of a STOPECB task or due to an error", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "ECB block encrypt aborted because of a STOPECB task or due to an error">,
    Register<"INTENSET", 0x304, 32, [
      Field<"ENDECB", 0, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event ENDECB", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"ERRORECB", 1, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event ERRORECB", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
    ], "Enable interrupt">,
    Register<"INTENCLR", 0x308, 32, [
      Field<"ENDECB", 0, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event ENDECB", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"ERRORECB", 1, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event ERRORECB", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
    ], "Disable interrupt">,
    Register<"ECBDATAPTR", 0x504, 32, [
      Field<"ECBDATAPTR", 0, 32, ReadWrite, "Pointer to the ECB data structure (see Table 1 ECB data structure overview)">,
    ], "ECB block encrypt memory pointers">,
  ];
}

class ECBInstance<string Name, int Base> : PeripheralInstance<Name, Base, ECBPeripheral>;
def ECB : ECBInstance<"ECB", 0x4000e000>;

#endif // _PERIPHERALS_ECB_TD
