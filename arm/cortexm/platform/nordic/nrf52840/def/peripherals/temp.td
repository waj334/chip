#ifndef _PERIPHERALS_TEMP_TD
#define _PERIPHERALS_TEMP_TD

include "base.td"

def TEMPPeripheral : PeripheralType<"TEMP", "Temperature Sensor"> {
  let accessWidth = 32;
  let registers = [
    Register<"TASKS_START", 0x0, 32, [
      Field<"TASKS_START", 0, 1, Write, "Start temperature measurement", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Start temperature measurement">,
    Register<"TASKS_STOP", 0x4, 32, [
      Field<"TASKS_STOP", 0, 1, Write, "Stop temperature measurement", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Stop temperature measurement">,
    Register<"EVENTS_DATARDY", 0x100, 32, [
      Field<"EVENTS_DATARDY", 0, 1, ReadWrite, "Temperature measurement complete, data ready", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Temperature measurement complete, data ready">,
    Register<"INTENSET", 0x304, 32, [
      Field<"DATARDY", 0, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event DATARDY", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
    ], "Enable interrupt">,
    Register<"INTENCLR", 0x308, 32, [
      Field<"DATARDY", 0, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event DATARDY", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
    ], "Disable interrupt">,
    Register<"TEMP", 0x508, 32, [
      Field<"TEMP", 0, 32, Read, "Temperature in degC (0.25deg steps)">,
    ], "Temperature in degC (0.25deg steps)">,
    Register<"A0", 0x520, 32, [
      Field<"A0", 0, 12, ReadWrite, "Slope of first piecewise linear function">,
    ], "Slope of first piecewise linear function">,
    Register<"A1", 0x524, 32, [
      Field<"A1", 0, 12, ReadWrite, "Slope of second piecewise linear function">,
    ], "Slope of second piecewise linear function">,
    Register<"A2", 0x528, 32, [
      Field<"A2", 0, 12, ReadWrite, "Slope of third piecewise linear function">,
    ], "Slope of third piecewise linear function">,
    Register<"A3", 0x52c, 32, [
      Field<"A3", 0, 12, ReadWrite, "Slope of fourth piecewise linear function">,
    ], "Slope of fourth piecewise linear function">,
    Register<"A4", 0x530, 32, [
      Field<"A4", 0, 12, ReadWrite, "Slope of fifth piecewise linear function">,
    ], "Slope of fifth piecewise linear function">,
    Register<"A5", 0x534, 32, [
      Field<"A5", 0, 12, ReadWrite, "Slope of sixth piecewise linear function">,
    ], "Slope of sixth piecewise linear function">,
    Register<"B0", 0x540, 32, [
      Field<"B0", 0, 14, ReadWrite, "y-intercept of first piecewise linear function">,
    ], "y-intercept of first piecewise linear function">,
    Register<"B1", 0x544, 32, [
      Field<"B1", 0, 14, ReadWrite, "y-intercept of second piecewise linear function">,
    ], "y-intercept of second piecewise linear function">,
    Register<"B2", 0x548, 32, [
      Field<"B2", 0, 14, ReadWrite, "y-intercept of third piecewise linear function">,
    ], "y-intercept of third piecewise linear function">,
    Register<"B3", 0x54c, 32, [
      Field<"B3", 0, 14, ReadWrite, "y-intercept of fourth piecewise linear function">,
    ], "y-intercept of fourth piecewise linear function">,
    Register<"B4", 0x550, 32, [
      Field<"B4", 0, 14, ReadWrite, "y-intercept of fifth piecewise linear function">,
    ], "y-intercept of fifth piecewise linear function">,
    Register<"B5", 0x554, 32, [
      Field<"B5", 0, 14, ReadWrite, "y-intercept of sixth piecewise linear function">,
    ], "y-intercept of sixth piecewise linear function">,
    Register<"T0", 0x560, 32, [
      Field<"T0", 0, 8, ReadWrite, "End point of first piecewise linear function">,
    ], "End point of first piecewise linear function">,
    Register<"T1", 0x564, 32, [
      Field<"T1", 0, 8, ReadWrite, "End point of second piecewise linear function">,
    ], "End point of second piecewise linear function">,
    Register<"T2", 0x568, 32, [
      Field<"T2", 0, 8, ReadWrite, "End point of third piecewise linear function">,
    ], "End point of third piecewise linear function">,
    Register<"T3", 0x56c, 32, [
      Field<"T3", 0, 8, ReadWrite, "End point of fourth piecewise linear function">,
    ], "End point of fourth piecewise linear function">,
    Register<"T4", 0x570, 32, [
      Field<"T4", 0, 8, ReadWrite, "End point of fifth piecewise linear function">,
    ], "End point of fifth piecewise linear function">,
  ];
}

class TEMPInstance<string Name, int Base> : PeripheralInstance<Name, Base, TEMPPeripheral>;
def TEMP : TEMPInstance<"TEMP", 0x4000c000>;

#endif // _PERIPHERALS_TEMP_TD
