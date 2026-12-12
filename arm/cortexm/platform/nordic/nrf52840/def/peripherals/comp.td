#ifndef _PERIPHERALS_COMP_TD
#define _PERIPHERALS_COMP_TD

include "base.td"

def COMPPeripheral : PeripheralType<"COMP", "Comparator"> {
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
      Field<"EVENTS_READY", 0, 1, ReadWrite, "COMP is ready and output is valid", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "COMP is ready and output is valid">,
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
    Register<"INTEN", 0x300, 32, [
      Field<"READY", 0, 1, ReadWrite, "Enable or disable interrupt for event READY", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"DOWN", 1, 1, ReadWrite, "Enable or disable interrupt for event DOWN", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"UP", 2, 1, ReadWrite, "Enable or disable interrupt for event UP", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"CROSS", 3, 1, ReadWrite, "Enable or disable interrupt for event CROSS", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
    ], "Enable or disable interrupt">,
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
        Enum<"Below", 0, "Input voltage is below the threshold (VIN+ &lt; VIN-)">,
        Enum<"Above", 1, "Input voltage is above the threshold (VIN+ &gt; VIN-)">,
      ]>,
    ], "Compare result">,
    Register<"ENABLE", 0x500, 32, [
      Field<"ENABLE", 0, 2, ReadWrite, "Enable or disable COMP", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 2, "Enable">,
      ]>,
    ], "COMP enable">,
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
    ], "Pin select">,
    Register<"REFSEL", 0x508, 32, [
      Field<"REFSEL", 0, 3, ReadWrite, "Reference select", [
        Enum<"Int1V2", 0, "VREF = internal 1.2 V reference (VDD &gt;= 1.7 V)">,
        Enum<"Int1V8", 1, "VREF = internal 1.8 V reference (VDD &gt;= VREF + 0.2 V)">,
        Enum<"Int2V4", 2, "VREF = internal 2.4 V reference (VDD &gt;= VREF + 0.2 V)">,
        Enum<"VDD", 4, "VREF = VDD">,
        Enum<"ARef", 5, "VREF = AREF">,
      ]>,
    ], "Reference source select for single-ended mode">,
    Register<"EXTREFSEL", 0x50c, 32, [
      Field<"EXTREFSEL", 0, 3, ReadWrite, "External analog reference select", [
        Enum<"AnalogReference0", 0, "Use AIN0 as external analog reference">,
        Enum<"AnalogReference1", 1, "Use AIN1 as external analog reference">,
        Enum<"AnalogReference2", 2, "Use AIN2 as external analog reference">,
        Enum<"AnalogReference3", 3, "Use AIN3 as external analog reference">,
        Enum<"AnalogReference4", 4, "Use AIN4 as external analog reference">,
        Enum<"AnalogReference5", 5, "Use AIN5 as external analog reference">,
        Enum<"AnalogReference6", 6, "Use AIN6 as external analog reference">,
        Enum<"AnalogReference7", 7, "Use AIN7 as external analog reference">,
      ]>,
    ], "External reference select">,
    Register<"TH", 0x530, 32, [
      Field<"THDOWN", 0, 6, ReadWrite, "VDOWN = (THDOWN+1)/64*VREF">,
      Field<"THUP", 8, 6, ReadWrite, "VUP = (THUP+1)/64*VREF">,
    ], "Threshold configuration for hysteresis unit">,
    Register<"MODE", 0x534, 32, [
      Field<"SP", 0, 2, ReadWrite, "Speed and power modes", [
        Enum<"Low", 0, "Low-power mode">,
        Enum<"Normal", 1, "Normal mode">,
        Enum<"High", 2, "High-speed mode">,
      ]>,
      Field<"MAIN", 8, 1, ReadWrite, "Main operation modes", [
        Enum<"SE", 0, "Single-ended mode">,
        Enum<"Diff", 1, "Differential mode">,
      ]>,
    ], "Mode configuration">,
    Register<"HYST", 0x538, 32, [
      Field<"HYST", 0, 1, ReadWrite, "Comparator hysteresis", [
        Enum<"NoHyst", 0, "Comparator hysteresis disabled">,
        Enum<"Hyst50mV", 1, "Comparator hysteresis enabled">,
      ]>,
    ], "Comparator hysteresis enable">,
  ];
}

class COMPInstance<string Name, int Base> : PeripheralInstance<Name, Base, COMPPeripheral>;
def COMP : COMPInstance<"COMP", 0x40013000>;

#endif // _PERIPHERALS_COMP_TD
