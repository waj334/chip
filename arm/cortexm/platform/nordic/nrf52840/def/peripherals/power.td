#ifndef _PERIPHERALS_POWER_TD
#define _PERIPHERALS_POWER_TD

include "base.td"

def POWER_RAMPeripheral : PeripheralType<"RAM", "Unspecified"> {
  let accessWidth = 32;
  let size = 0x10;
  let registers = [
    Register<"POWER", 0x0, 32, [
      Field<"S0POWER", 0, 1, ReadWrite, "Keep RAM section S0 on or off in System ON mode.", [
        Enum<"Off", 0, "Off">,
        Enum<"On", 1, "On">,
      ]>,
      Field<"S1POWER", 1, 1, ReadWrite, "Keep RAM section S1 on or off in System ON mode.", [
        Enum<"Off", 0, "Off">,
        Enum<"On", 1, "On">,
      ]>,
      Field<"S2POWER", 2, 1, ReadWrite, "Keep RAM section S2 on or off in System ON mode.", [
        Enum<"Off", 0, "Off">,
        Enum<"On", 1, "On">,
      ]>,
      Field<"S3POWER", 3, 1, ReadWrite, "Keep RAM section S3 on or off in System ON mode.", [
        Enum<"Off", 0, "Off">,
        Enum<"On", 1, "On">,
      ]>,
      Field<"S4POWER", 4, 1, ReadWrite, "Keep RAM section S4 on or off in System ON mode.", [
        Enum<"Off", 0, "Off">,
        Enum<"On", 1, "On">,
      ]>,
      Field<"S5POWER", 5, 1, ReadWrite, "Keep RAM section S5 on or off in System ON mode.", [
        Enum<"Off", 0, "Off">,
        Enum<"On", 1, "On">,
      ]>,
      Field<"S6POWER", 6, 1, ReadWrite, "Keep RAM section S6 on or off in System ON mode.", [
        Enum<"Off", 0, "Off">,
        Enum<"On", 1, "On">,
      ]>,
      Field<"S7POWER", 7, 1, ReadWrite, "Keep RAM section S7 on or off in System ON mode.", [
        Enum<"Off", 0, "Off">,
        Enum<"On", 1, "On">,
      ]>,
      Field<"S8POWER", 8, 1, ReadWrite, "Keep RAM section S8 on or off in System ON mode.", [
        Enum<"Off", 0, "Off">,
        Enum<"On", 1, "On">,
      ]>,
      Field<"S9POWER", 9, 1, ReadWrite, "Keep RAM section S9 on or off in System ON mode.", [
        Enum<"Off", 0, "Off">,
        Enum<"On", 1, "On">,
      ]>,
      Field<"S10POWER", 10, 1, ReadWrite, "Keep RAM section S10 on or off in System ON mode.", [
        Enum<"Off", 0, "Off">,
        Enum<"On", 1, "On">,
      ]>,
      Field<"S11POWER", 11, 1, ReadWrite, "Keep RAM section S11 on or off in System ON mode.", [
        Enum<"Off", 0, "Off">,
        Enum<"On", 1, "On">,
      ]>,
      Field<"S12POWER", 12, 1, ReadWrite, "Keep RAM section S12 on or off in System ON mode.", [
        Enum<"Off", 0, "Off">,
        Enum<"On", 1, "On">,
      ]>,
      Field<"S13POWER", 13, 1, ReadWrite, "Keep RAM section S13 on or off in System ON mode.", [
        Enum<"Off", 0, "Off">,
        Enum<"On", 1, "On">,
      ]>,
      Field<"S14POWER", 14, 1, ReadWrite, "Keep RAM section S14 on or off in System ON mode.", [
        Enum<"Off", 0, "Off">,
        Enum<"On", 1, "On">,
      ]>,
      Field<"S15POWER", 15, 1, ReadWrite, "Keep RAM section S15 on or off in System ON mode.", [
        Enum<"Off", 0, "Off">,
        Enum<"On", 1, "On">,
      ]>,
      Field<"S0RETENTION", 16, 1, ReadWrite, "Keep retention on RAM section S0 when RAM section is off", [
        Enum<"Off", 0, "Off">,
        Enum<"On", 1, "On">,
      ]>,
      Field<"S1RETENTION", 17, 1, ReadWrite, "Keep retention on RAM section S1 when RAM section is off", [
        Enum<"Off", 0, "Off">,
        Enum<"On", 1, "On">,
      ]>,
      Field<"S2RETENTION", 18, 1, ReadWrite, "Keep retention on RAM section S2 when RAM section is off", [
        Enum<"Off", 0, "Off">,
        Enum<"On", 1, "On">,
      ]>,
      Field<"S3RETENTION", 19, 1, ReadWrite, "Keep retention on RAM section S3 when RAM section is off", [
        Enum<"Off", 0, "Off">,
        Enum<"On", 1, "On">,
      ]>,
      Field<"S4RETENTION", 20, 1, ReadWrite, "Keep retention on RAM section S4 when RAM section is off", [
        Enum<"Off", 0, "Off">,
        Enum<"On", 1, "On">,
      ]>,
      Field<"S5RETENTION", 21, 1, ReadWrite, "Keep retention on RAM section S5 when RAM section is off", [
        Enum<"Off", 0, "Off">,
        Enum<"On", 1, "On">,
      ]>,
      Field<"S6RETENTION", 22, 1, ReadWrite, "Keep retention on RAM section S6 when RAM section is off", [
        Enum<"Off", 0, "Off">,
        Enum<"On", 1, "On">,
      ]>,
      Field<"S7RETENTION", 23, 1, ReadWrite, "Keep retention on RAM section S7 when RAM section is off", [
        Enum<"Off", 0, "Off">,
        Enum<"On", 1, "On">,
      ]>,
      Field<"S8RETENTION", 24, 1, ReadWrite, "Keep retention on RAM section S8 when RAM section is off", [
        Enum<"Off", 0, "Off">,
        Enum<"On", 1, "On">,
      ]>,
      Field<"S9RETENTION", 25, 1, ReadWrite, "Keep retention on RAM section S9 when RAM section is off", [
        Enum<"Off", 0, "Off">,
        Enum<"On", 1, "On">,
      ]>,
      Field<"S10RETENTION", 26, 1, ReadWrite, "Keep retention on RAM section S10 when RAM section is off", [
        Enum<"Off", 0, "Off">,
        Enum<"On", 1, "On">,
      ]>,
      Field<"S11RETENTION", 27, 1, ReadWrite, "Keep retention on RAM section S11 when RAM section is off", [
        Enum<"Off", 0, "Off">,
        Enum<"On", 1, "On">,
      ]>,
      Field<"S12RETENTION", 28, 1, ReadWrite, "Keep retention on RAM section S12 when RAM section is off", [
        Enum<"Off", 0, "Off">,
        Enum<"On", 1, "On">,
      ]>,
      Field<"S13RETENTION", 29, 1, ReadWrite, "Keep retention on RAM section S13 when RAM section is off", [
        Enum<"Off", 0, "Off">,
        Enum<"On", 1, "On">,
      ]>,
      Field<"S14RETENTION", 30, 1, ReadWrite, "Keep retention on RAM section S14 when RAM section is off", [
        Enum<"Off", 0, "Off">,
        Enum<"On", 1, "On">,
      ]>,
      Field<"S15RETENTION", 31, 1, ReadWrite, "Keep retention on RAM section S15 when RAM section is off", [
        Enum<"Off", 0, "Off">,
        Enum<"On", 1, "On">,
      ]>,
    ], "Description cluster: RAMn power control register">,
    Register<"POWERSET", 0x4, 32, [
      Field<"S0POWER", 0, 1, Write, "Keep RAM section S0 of RAMn on or off in System ON mode", [
        Enum<"On", 1, "On">,
      ]>,
      Field<"S1POWER", 1, 1, Write, "Keep RAM section S1 of RAMn on or off in System ON mode", [
        Enum<"On", 1, "On">,
      ]>,
      Field<"S2POWER", 2, 1, Write, "Keep RAM section S2 of RAMn on or off in System ON mode", [
        Enum<"On", 1, "On">,
      ]>,
      Field<"S3POWER", 3, 1, Write, "Keep RAM section S3 of RAMn on or off in System ON mode", [
        Enum<"On", 1, "On">,
      ]>,
      Field<"S4POWER", 4, 1, Write, "Keep RAM section S4 of RAMn on or off in System ON mode", [
        Enum<"On", 1, "On">,
      ]>,
      Field<"S5POWER", 5, 1, Write, "Keep RAM section S5 of RAMn on or off in System ON mode", [
        Enum<"On", 1, "On">,
      ]>,
      Field<"S6POWER", 6, 1, Write, "Keep RAM section S6 of RAMn on or off in System ON mode", [
        Enum<"On", 1, "On">,
      ]>,
      Field<"S7POWER", 7, 1, Write, "Keep RAM section S7 of RAMn on or off in System ON mode", [
        Enum<"On", 1, "On">,
      ]>,
      Field<"S8POWER", 8, 1, Write, "Keep RAM section S8 of RAMn on or off in System ON mode", [
        Enum<"On", 1, "On">,
      ]>,
      Field<"S9POWER", 9, 1, Write, "Keep RAM section S9 of RAMn on or off in System ON mode", [
        Enum<"On", 1, "On">,
      ]>,
      Field<"S10POWER", 10, 1, Write, "Keep RAM section S10 of RAMn on or off in System ON mode", [
        Enum<"On", 1, "On">,
      ]>,
      Field<"S11POWER", 11, 1, Write, "Keep RAM section S11 of RAMn on or off in System ON mode", [
        Enum<"On", 1, "On">,
      ]>,
      Field<"S12POWER", 12, 1, Write, "Keep RAM section S12 of RAMn on or off in System ON mode", [
        Enum<"On", 1, "On">,
      ]>,
      Field<"S13POWER", 13, 1, Write, "Keep RAM section S13 of RAMn on or off in System ON mode", [
        Enum<"On", 1, "On">,
      ]>,
      Field<"S14POWER", 14, 1, Write, "Keep RAM section S14 of RAMn on or off in System ON mode", [
        Enum<"On", 1, "On">,
      ]>,
      Field<"S15POWER", 15, 1, Write, "Keep RAM section S15 of RAMn on or off in System ON mode", [
        Enum<"On", 1, "On">,
      ]>,
      Field<"S0RETENTION", 16, 1, Write, "Keep retention on RAM section S0 when RAM section is switched off", [
        Enum<"On", 1, "On">,
      ]>,
      Field<"S1RETENTION", 17, 1, Write, "Keep retention on RAM section S1 when RAM section is switched off", [
        Enum<"On", 1, "On">,
      ]>,
      Field<"S2RETENTION", 18, 1, Write, "Keep retention on RAM section S2 when RAM section is switched off", [
        Enum<"On", 1, "On">,
      ]>,
      Field<"S3RETENTION", 19, 1, Write, "Keep retention on RAM section S3 when RAM section is switched off", [
        Enum<"On", 1, "On">,
      ]>,
      Field<"S4RETENTION", 20, 1, Write, "Keep retention on RAM section S4 when RAM section is switched off", [
        Enum<"On", 1, "On">,
      ]>,
      Field<"S5RETENTION", 21, 1, Write, "Keep retention on RAM section S5 when RAM section is switched off", [
        Enum<"On", 1, "On">,
      ]>,
      Field<"S6RETENTION", 22, 1, Write, "Keep retention on RAM section S6 when RAM section is switched off", [
        Enum<"On", 1, "On">,
      ]>,
      Field<"S7RETENTION", 23, 1, Write, "Keep retention on RAM section S7 when RAM section is switched off", [
        Enum<"On", 1, "On">,
      ]>,
      Field<"S8RETENTION", 24, 1, Write, "Keep retention on RAM section S8 when RAM section is switched off", [
        Enum<"On", 1, "On">,
      ]>,
      Field<"S9RETENTION", 25, 1, Write, "Keep retention on RAM section S9 when RAM section is switched off", [
        Enum<"On", 1, "On">,
      ]>,
      Field<"S10RETENTION", 26, 1, Write, "Keep retention on RAM section S10 when RAM section is switched off", [
        Enum<"On", 1, "On">,
      ]>,
      Field<"S11RETENTION", 27, 1, Write, "Keep retention on RAM section S11 when RAM section is switched off", [
        Enum<"On", 1, "On">,
      ]>,
      Field<"S12RETENTION", 28, 1, Write, "Keep retention on RAM section S12 when RAM section is switched off", [
        Enum<"On", 1, "On">,
      ]>,
      Field<"S13RETENTION", 29, 1, Write, "Keep retention on RAM section S13 when RAM section is switched off", [
        Enum<"On", 1, "On">,
      ]>,
      Field<"S14RETENTION", 30, 1, Write, "Keep retention on RAM section S14 when RAM section is switched off", [
        Enum<"On", 1, "On">,
      ]>,
      Field<"S15RETENTION", 31, 1, Write, "Keep retention on RAM section S15 when RAM section is switched off", [
        Enum<"On", 1, "On">,
      ]>,
    ], "Description cluster: RAMn power control set register">,
    Register<"POWERCLR", 0x8, 32, [
      Field<"S0POWER", 0, 1, Write, "Keep RAM section S0 of RAMn on or off in System ON mode", [
        Enum<"Off", 1, "Off">,
      ]>,
      Field<"S1POWER", 1, 1, Write, "Keep RAM section S1 of RAMn on or off in System ON mode", [
        Enum<"Off", 1, "Off">,
      ]>,
      Field<"S2POWER", 2, 1, Write, "Keep RAM section S2 of RAMn on or off in System ON mode", [
        Enum<"Off", 1, "Off">,
      ]>,
      Field<"S3POWER", 3, 1, Write, "Keep RAM section S3 of RAMn on or off in System ON mode", [
        Enum<"Off", 1, "Off">,
      ]>,
      Field<"S4POWER", 4, 1, Write, "Keep RAM section S4 of RAMn on or off in System ON mode", [
        Enum<"Off", 1, "Off">,
      ]>,
      Field<"S5POWER", 5, 1, Write, "Keep RAM section S5 of RAMn on or off in System ON mode", [
        Enum<"Off", 1, "Off">,
      ]>,
      Field<"S6POWER", 6, 1, Write, "Keep RAM section S6 of RAMn on or off in System ON mode", [
        Enum<"Off", 1, "Off">,
      ]>,
      Field<"S7POWER", 7, 1, Write, "Keep RAM section S7 of RAMn on or off in System ON mode", [
        Enum<"Off", 1, "Off">,
      ]>,
      Field<"S8POWER", 8, 1, Write, "Keep RAM section S8 of RAMn on or off in System ON mode", [
        Enum<"Off", 1, "Off">,
      ]>,
      Field<"S9POWER", 9, 1, Write, "Keep RAM section S9 of RAMn on or off in System ON mode", [
        Enum<"Off", 1, "Off">,
      ]>,
      Field<"S10POWER", 10, 1, Write, "Keep RAM section S10 of RAMn on or off in System ON mode", [
        Enum<"Off", 1, "Off">,
      ]>,
      Field<"S11POWER", 11, 1, Write, "Keep RAM section S11 of RAMn on or off in System ON mode", [
        Enum<"Off", 1, "Off">,
      ]>,
      Field<"S12POWER", 12, 1, Write, "Keep RAM section S12 of RAMn on or off in System ON mode", [
        Enum<"Off", 1, "Off">,
      ]>,
      Field<"S13POWER", 13, 1, Write, "Keep RAM section S13 of RAMn on or off in System ON mode", [
        Enum<"Off", 1, "Off">,
      ]>,
      Field<"S14POWER", 14, 1, Write, "Keep RAM section S14 of RAMn on or off in System ON mode", [
        Enum<"Off", 1, "Off">,
      ]>,
      Field<"S15POWER", 15, 1, Write, "Keep RAM section S15 of RAMn on or off in System ON mode", [
        Enum<"Off", 1, "Off">,
      ]>,
      Field<"S0RETENTION", 16, 1, Write, "Keep retention on RAM section S0 when RAM section is switched off", [
        Enum<"Off", 1, "Off">,
      ]>,
      Field<"S1RETENTION", 17, 1, Write, "Keep retention on RAM section S1 when RAM section is switched off", [
        Enum<"Off", 1, "Off">,
      ]>,
      Field<"S2RETENTION", 18, 1, Write, "Keep retention on RAM section S2 when RAM section is switched off", [
        Enum<"Off", 1, "Off">,
      ]>,
      Field<"S3RETENTION", 19, 1, Write, "Keep retention on RAM section S3 when RAM section is switched off", [
        Enum<"Off", 1, "Off">,
      ]>,
      Field<"S4RETENTION", 20, 1, Write, "Keep retention on RAM section S4 when RAM section is switched off", [
        Enum<"Off", 1, "Off">,
      ]>,
      Field<"S5RETENTION", 21, 1, Write, "Keep retention on RAM section S5 when RAM section is switched off", [
        Enum<"Off", 1, "Off">,
      ]>,
      Field<"S6RETENTION", 22, 1, Write, "Keep retention on RAM section S6 when RAM section is switched off", [
        Enum<"Off", 1, "Off">,
      ]>,
      Field<"S7RETENTION", 23, 1, Write, "Keep retention on RAM section S7 when RAM section is switched off", [
        Enum<"Off", 1, "Off">,
      ]>,
      Field<"S8RETENTION", 24, 1, Write, "Keep retention on RAM section S8 when RAM section is switched off", [
        Enum<"Off", 1, "Off">,
      ]>,
      Field<"S9RETENTION", 25, 1, Write, "Keep retention on RAM section S9 when RAM section is switched off", [
        Enum<"Off", 1, "Off">,
      ]>,
      Field<"S10RETENTION", 26, 1, Write, "Keep retention on RAM section S10 when RAM section is switched off", [
        Enum<"Off", 1, "Off">,
      ]>,
      Field<"S11RETENTION", 27, 1, Write, "Keep retention on RAM section S11 when RAM section is switched off", [
        Enum<"Off", 1, "Off">,
      ]>,
      Field<"S12RETENTION", 28, 1, Write, "Keep retention on RAM section S12 when RAM section is switched off", [
        Enum<"Off", 1, "Off">,
      ]>,
      Field<"S13RETENTION", 29, 1, Write, "Keep retention on RAM section S13 when RAM section is switched off", [
        Enum<"Off", 1, "Off">,
      ]>,
      Field<"S14RETENTION", 30, 1, Write, "Keep retention on RAM section S14 when RAM section is switched off", [
        Enum<"Off", 1, "Off">,
      ]>,
      Field<"S15RETENTION", 31, 1, Write, "Keep retention on RAM section S15 when RAM section is switched off", [
        Enum<"Off", 1, "Off">,
      ]>,
    ], "Description cluster: RAMn power control clear register">,
  ];
}

def POWERPeripheral : PeripheralType<"POWER", "Power control"> {
  let accessWidth = 32;
  let subgroups = [
    PeripheralSubgroup<"RAM", 0x900, 9, POWER_RAMPeripheral, 16>,
  ];
  let registers = [
    Register<"TASKS_CONSTLAT", 0x78, 32, [
      Field<"TASKS_CONSTLAT", 0, 1, Write, "Enable Constant Latency mode", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Enable Constant Latency mode">,
    Register<"TASKS_LOWPWR", 0x7c, 32, [
      Field<"TASKS_LOWPWR", 0, 1, Write, "Enable Low-power mode (variable latency)", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Enable Low-power mode (variable latency)">,
    Register<"EVENTS_POFWARN", 0x108, 32, [
      Field<"EVENTS_POFWARN", 0, 1, ReadWrite, "Power failure warning", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Power failure warning">,
    Register<"EVENTS_SLEEPENTER", 0x114, 32, [
      Field<"EVENTS_SLEEPENTER", 0, 1, ReadWrite, "CPU entered WFI/WFE sleep", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "CPU entered WFI/WFE sleep">,
    Register<"EVENTS_SLEEPEXIT", 0x118, 32, [
      Field<"EVENTS_SLEEPEXIT", 0, 1, ReadWrite, "CPU exited WFI/WFE sleep", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "CPU exited WFI/WFE sleep">,
    Register<"EVENTS_USBDETECTED", 0x11c, 32, [
      Field<"EVENTS_USBDETECTED", 0, 1, ReadWrite, "Voltage supply detected on VBUS", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Voltage supply detected on VBUS">,
    Register<"EVENTS_USBREMOVED", 0x120, 32, [
      Field<"EVENTS_USBREMOVED", 0, 1, ReadWrite, "Voltage supply removed from VBUS", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Voltage supply removed from VBUS">,
    Register<"EVENTS_USBPWRRDY", 0x124, 32, [
      Field<"EVENTS_USBPWRRDY", 0, 1, ReadWrite, "USB 3.3 V supply ready", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "USB 3.3 V supply ready">,
    Register<"INTENSET", 0x304, 32, [
      Field<"POFWARN", 2, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event POFWARN", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"SLEEPENTER", 5, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event SLEEPENTER", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"SLEEPEXIT", 6, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event SLEEPEXIT", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"USBDETECTED", 7, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event USBDETECTED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"USBREMOVED", 8, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event USBREMOVED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"USBPWRRDY", 9, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event USBPWRRDY", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
    ], "Enable interrupt">,
    Register<"INTENCLR", 0x308, 32, [
      Field<"POFWARN", 2, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event POFWARN", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"SLEEPENTER", 5, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event SLEEPENTER", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"SLEEPEXIT", 6, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event SLEEPEXIT", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"USBDETECTED", 7, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event USBDETECTED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"USBREMOVED", 8, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event USBREMOVED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"USBPWRRDY", 9, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event USBPWRRDY", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
    ], "Disable interrupt">,
    Register<"RESETREAS", 0x400, 32, [
      Field<"RESETPIN", 0, 1, ReadWriteOneToClear, "Reset from pin-reset detected", [
        Enum<"NotDetected", 0, "Not detected">,
        Enum<"Detected", 1, "Detected">,
      ]>,
      Field<"DOG", 1, 1, ReadWriteOneToClear, "Reset from watchdog detected", [
        Enum<"NotDetected", 0, "Not detected">,
        Enum<"Detected", 1, "Detected">,
      ]>,
      Field<"SREQ", 2, 1, ReadWriteOneToClear, "Reset from soft reset detected", [
        Enum<"NotDetected", 0, "Not detected">,
        Enum<"Detected", 1, "Detected">,
      ]>,
      Field<"LOCKUP", 3, 1, ReadWriteOneToClear, "Reset from CPU lock-up detected", [
        Enum<"NotDetected", 0, "Not detected">,
        Enum<"Detected", 1, "Detected">,
      ]>,
      Field<"OFF", 16, 1, ReadWriteOneToClear, "Reset due to wake up from System OFF mode when wakeup is triggered from DETECT signal from GPIO", [
        Enum<"NotDetected", 0, "Not detected">,
        Enum<"Detected", 1, "Detected">,
      ]>,
      Field<"LPCOMP", 17, 1, ReadWriteOneToClear, "Reset due to wake up from System OFF mode when wakeup is triggered from ANADETECT signal from LPCOMP", [
        Enum<"NotDetected", 0, "Not detected">,
        Enum<"Detected", 1, "Detected">,
      ]>,
      Field<"DIF", 18, 1, ReadWriteOneToClear, "Reset due to wake up from System OFF mode when wakeup is triggered from entering into debug interface mode", [
        Enum<"NotDetected", 0, "Not detected">,
        Enum<"Detected", 1, "Detected">,
      ]>,
      Field<"NFC", 19, 1, ReadWriteOneToClear, "Reset due to wake up from System OFF mode by NFC field detect", [
        Enum<"NotDetected", 0, "Not detected">,
        Enum<"Detected", 1, "Detected">,
      ]>,
      Field<"VBUS", 20, 1, ReadWriteOneToClear, "Reset due to wake up from System OFF mode by VBUS rising into valid range", [
        Enum<"NotDetected", 0, "Not detected">,
        Enum<"Detected", 1, "Detected">,
      ]>,
    ], "Reset reason">,
    Register<"RAMSTATUS", 0x428, 32, [
      Field<"RAMBLOCK0", 0, 1, Read, "RAM block 0 is on or off/powering up", [
        Enum<"Off", 0, "Off">,
        Enum<"On", 1, "On">,
      ]>,
      Field<"RAMBLOCK1", 1, 1, Read, "RAM block 1 is on or off/powering up", [
        Enum<"Off", 0, "Off">,
        Enum<"On", 1, "On">,
      ]>,
      Field<"RAMBLOCK2", 2, 1, Read, "RAM block 2 is on or off/powering up", [
        Enum<"Off", 0, "Off">,
        Enum<"On", 1, "On">,
      ]>,
      Field<"RAMBLOCK3", 3, 1, Read, "RAM block 3 is on or off/powering up", [
        Enum<"Off", 0, "Off">,
        Enum<"On", 1, "On">,
      ]>,
    ], "Deprecated register - RAM status register">,
    Register<"USBREGSTATUS", 0x438, 32, [
      Field<"VBUSDETECT", 0, 1, Read, "VBUS input detection status (USBDETECTED and USBREMOVED events are derived from this information)", [
        Enum<"NoVbus", 0, "VBUS voltage below valid threshold">,
        Enum<"VbusPresent", 1, "VBUS voltage above valid threshold">,
      ]>,
      Field<"OUTPUTRDY", 1, 1, Read, "USB supply output settling time elapsed", [
        Enum<"NotReady", 0, "USBREG output settling time not elapsed">,
        Enum<"Ready", 1, "USBREG output settling time elapsed (same information as USBPWRRDY event)">,
      ]>,
    ], "USB supply status">,
    Register<"SYSTEMOFF", 0x500, 32, [
      Field<"SYSTEMOFF", 0, 1, Write, "Enable System OFF mode", [
        Enum<"Enter", 1, "Enable System OFF mode">,
      ]>,
    ], "System OFF register">,
    Register<"POFCON", 0x510, 32, [
      Field<"POF", 0, 1, ReadWrite, "Enable or disable power failure warning", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"THRESHOLD", 1, 4, ReadWrite, "Power-fail comparator threshold setting. This setting applies both for normal voltage mode (supply connected to both VDD and VDDH) and high voltage mode (supply connected to VDDH only). Values 0-3 set threshold below 1.7 V and should not be used as brown out detection will be activated before power failure warning on such low voltages.", [
        Enum<"V17", 4, "Set threshold to 1.7 V">,
        Enum<"V18", 5, "Set threshold to 1.8 V">,
        Enum<"V19", 6, "Set threshold to 1.9 V">,
        Enum<"V20", 7, "Set threshold to 2.0 V">,
        Enum<"V21", 8, "Set threshold to 2.1 V">,
        Enum<"V22", 9, "Set threshold to 2.2 V">,
        Enum<"V23", 10, "Set threshold to 2.3 V">,
        Enum<"V24", 11, "Set threshold to 2.4 V">,
        Enum<"V25", 12, "Set threshold to 2.5 V">,
        Enum<"V26", 13, "Set threshold to 2.6 V">,
        Enum<"V27", 14, "Set threshold to 2.7 V">,
        Enum<"V28", 15, "Set threshold to 2.8 V">,
      ]>,
      Field<"THRESHOLDVDDH", 8, 4, ReadWrite, "Power-fail comparator threshold setting for high voltage mode (supply connected to VDDH only). This setting does not apply for normal voltage mode (supply connected to both VDD and VDDH).", [
        Enum<"V27", 0, "Set threshold to 2.7 V">,
        Enum<"V28", 1, "Set threshold to 2.8 V">,
        Enum<"V29", 2, "Set threshold to 2.9 V">,
        Enum<"V30", 3, "Set threshold to 3.0 V">,
        Enum<"V31", 4, "Set threshold to 3.1 V">,
        Enum<"V32", 5, "Set threshold to 3.2 V">,
        Enum<"V33", 6, "Set threshold to 3.3 V">,
        Enum<"V34", 7, "Set threshold to 3.4 V">,
        Enum<"V35", 8, "Set threshold to 3.5 V">,
        Enum<"V36", 9, "Set threshold to 3.6 V">,
        Enum<"V37", 10, "Set threshold to 3.7 V">,
        Enum<"V38", 11, "Set threshold to 3.8 V">,
        Enum<"V39", 12, "Set threshold to 3.9 V">,
        Enum<"V40", 13, "Set threshold to 4.0 V">,
        Enum<"V41", 14, "Set threshold to 4.1 V">,
        Enum<"V42", 15, "Set threshold to 4.2 V">,
      ]>,
    ], "Power-fail comparator configuration">,
    Register<"GPREGRET", 0x51c, 32, [
      Field<"GPREGRET", 0, 8, ReadWrite, "General purpose retention register">,
    ], "General purpose retention register">,
    Register<"GPREGRET2", 0x520, 32, [
      Field<"GPREGRET", 0, 8, ReadWrite, "General purpose retention register">,
    ], "General purpose retention register">,
    Register<"DCDCEN", 0x578, 32, [
      Field<"DCDCEN", 0, 1, ReadWrite, "Enable DC/DC converter for REG1 stage.", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
    ], "Enable DC/DC converter for REG1 stage">,
    Register<"DCDCEN0", 0x580, 32, [
      Field<"DCDCEN", 0, 1, ReadWrite, "Enable DC/DC converter for REG0 stage.", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
    ], "Enable DC/DC converter for REG0 stage">,
    Register<"MAINREGSTATUS", 0x640, 32, [
      Field<"MAINREGSTATUS", 0, 1, Read, "Main supply status", [
        Enum<"Normal", 0, "Normal voltage mode. Voltage supplied on VDD.">,
        Enum<"High", 1, "High voltage mode. Voltage supplied on VDDH.">,
      ]>,
    ], "Main supply status">,
  ];
}

class POWERInstance<string Name, int Base> : PeripheralInstance<Name, Base, POWERPeripheral>;
def POWER : POWERInstance<"POWER", 0x40000000>;

#endif // _PERIPHERALS_POWER_TD
