#ifndef _PERIPHERALS_LPCOMP_TD
#define _PERIPHERALS_LPCOMP_TD

include "base.td"

def LPCOMPPeripheral : PeripheralType<"LPCOMP", "Low-power comparator"> {
  let accessWidth = 32;
  let registers = [
    Register<"TASKS_START", 0x0, 32, [
      Field<"TASKS_START", 0, 1, Write, "Start comparator", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Start comparator">,
    Register<"TASKS_STOP", 0x4, 32, [
      Field<"TASKS_STOP", 0, 1, Write, "Stop comparator", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Stop comparator">,
    Register<"TASKS_SAMPLE", 0x8, 32, [
      Field<"TASKS_SAMPLE", 0, 1, Write, "Sample comparator value", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Sample comparator value">,
    Register<"EVENTS_READY", 0x100, 32, [
      Field<"EVENTS_READY", 0, 1, ReadWrite, "LPCOMP is ready and output is valid", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "LPCOMP is ready and output is valid">,
    Register<"EVENTS_DOWN", 0x104, 32, [
      Field<"EVENTS_DOWN", 0, 1, ReadWrite, "Downward crossing", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Downward crossing">,
    Register<"EVENTS_UP", 0x108, 32, [
      Field<"EVENTS_UP", 0, 1, ReadWrite, "Upward crossing", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Upward crossing">,
    Register<"EVENTS_CROSS", 0x10c, 32, [
      Field<"EVENTS_CROSS", 0, 1, ReadWrite, "Downward or upward crossing", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Downward or upward crossing">,
    Register<"SHORTS", 0x200, 32, [
      Field<"READY_SAMPLE", 0, 1, ReadWrite, "Shortcut between event READY and task SAMPLE", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"READY_STOP", 1, 1, ReadWrite, "Shortcut between event READY and task STOP", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"DOWN_STOP", 2, 1, ReadWrite, "Shortcut between event DOWN and task STOP", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"UP_STOP", 3, 1, ReadWrite, "Shortcut between event UP and task STOP", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"CROSS_STOP", 4, 1, ReadWrite, "Shortcut between event CROSS and task STOP", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
    ], "Shortcuts between local events and tasks">,
    Register<"INTENSET", 0x304, 32, [
      Field<"READY", 0, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event READY", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"DOWN", 1, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event DOWN", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"UP", 2, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event UP", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"CROSS", 3, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event CROSS", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
    ], "Enable interrupt">,
    Register<"INTENCLR", 0x308, 32, [
      Field<"READY", 0, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event READY", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"DOWN", 1, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event DOWN", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"UP", 2, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event UP", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"CROSS", 3, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event CROSS", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
    ], "Disable interrupt">,
    Register<"RESULT", 0x400, 32, [
      Field<"RESULT", 0, 1, Read, "Result of last compare. Decision point SAMPLE task.", [
        Enum<"Below", 0, "Input voltage is below the reference threshold (VIN+ &lt; VIN-)">,
        Enum<"Above", 1, "Input voltage is above the reference threshold (VIN+ &gt; VIN-)">,
      ]>,
    ], "Compare result">,
    Register<"ENABLE", 0x500, 32, [
      Field<"ENABLE", 0, 2, ReadWrite, "Enable or disable LPCOMP", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
    ], "Enable LPCOMP">,
    Register<"PSEL", 0x504, 32, [
      Field<"PSEL", 0, 3, ReadWrite, "Analog pin select", [
        Enum<"AnalogInput0", 0, "AIN0 selected as analog input">,
        Enum<"AnalogInput1", 1, "AIN1 selected as analog input">,
        Enum<"AnalogInput2", 2, "AIN2 selected as analog input">,
        Enum<"AnalogInput3", 3, "AIN3 selected as analog input">,
        Enum<"AnalogInput4", 4, "AIN4 selected as analog input">,
        Enum<"AnalogInput5", 5, "AIN5 selected as analog input">,
        Enum<"AnalogInput6", 6, "AIN6 selected as analog input">,
        Enum<"AnalogInput7", 7, "AIN7 selected as analog input">,
      ]>,
    ], "Input pin select">,
    Register<"REFSEL", 0x508, 32, [
      Field<"REFSEL", 0, 4, ReadWrite, "Reference select", [
        Enum<"Ref1_8Vdd", 0, "VDD * 1/8 selected as reference">,
        Enum<"Ref2_8Vdd", 1, "VDD * 2/8 selected as reference">,
        Enum<"Ref3_8Vdd", 2, "VDD * 3/8 selected as reference">,
        Enum<"Ref4_8Vdd", 3, "VDD * 4/8 selected as reference">,
        Enum<"Ref5_8Vdd", 4, "VDD * 5/8 selected as reference">,
        Enum<"Ref6_8Vdd", 5, "VDD * 6/8 selected as reference">,
        Enum<"Ref7_8Vdd", 6, "VDD * 7/8 selected as reference">,
        Enum<"ARef", 7, "External analog reference selected">,
        Enum<"Ref1_16Vdd", 8, "VDD * 1/16 selected as reference">,
        Enum<"Ref3_16Vdd", 9, "VDD * 3/16 selected as reference">,
        Enum<"Ref5_16Vdd", 10, "VDD * 5/16 selected as reference">,
        Enum<"Ref7_16Vdd", 11, "VDD * 7/16 selected as reference">,
        Enum<"Ref9_16Vdd", 12, "VDD * 9/16 selected as reference">,
        Enum<"Ref11_16Vdd", 13, "VDD * 11/16 selected as reference">,
        Enum<"Ref13_16Vdd", 14, "VDD * 13/16 selected as reference">,
        Enum<"Ref15_16Vdd", 15, "VDD * 15/16 selected as reference">,
      ]>,
    ], "Reference select">,
    Register<"EXTREFSEL", 0x50c, 32, [
      Field<"EXTREFSEL", 0, 1, ReadWrite, "External analog reference select", [
        Enum<"AnalogReference0", 0, "Use AIN0 as external analog reference">,
        Enum<"AnalogReference1", 1, "Use AIN1 as external analog reference">,
      ]>,
    ], "External reference select">,
    Register<"ANADETECT", 0x520, 32, [
      Field<"ANADETECT", 0, 2, ReadWrite, "Analog detect configuration", [
        Enum<"Cross", 0, "Generate ANADETECT on crossing, both upward crossing and downward crossing">,
        Enum<"Up", 1, "Generate ANADETECT on upward crossing only">,
        Enum<"Down", 2, "Generate ANADETECT on downward crossing only">,
      ]>,
    ], "Analog detect configuration">,
    Register<"HYST", 0x538, 32, [
      Field<"HYST", 0, 1, ReadWrite, "Comparator hysteresis enable", [
        Enum<"Disabled", 0, "Comparator hysteresis disabled">,
        Enum<"Enabled", 1, "Comparator hysteresis enabled">,
      ]>,
    ], "Comparator hysteresis enable">,
  ];
}

class LPCOMPInstance<string Name, int Base> : PeripheralInstance<Name, Base, LPCOMPPeripheral>;
def LPCOMP : LPCOMPInstance<"LPCOMP", 0x40013000>;

#endif // _PERIPHERALS_LPCOMP_TD
