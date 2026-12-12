#ifndef _PERIPHERALS_RNG_TD
#define _PERIPHERALS_RNG_TD

include "base.td"

def RNGPeripheral : PeripheralType<"RNG", "Random Number Generator"> {
  let accessWidth = 32;
  let registers = [
    Register<"TASKS_START", 0x0, 32, [
      Field<"TASKS_START", 0, 1, Write, "Task starting the random number generator", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Task starting the random number generator">,
    Register<"TASKS_STOP", 0x4, 32, [
      Field<"TASKS_STOP", 0, 1, Write, "Task stopping the random number generator", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Task stopping the random number generator">,
    Register<"EVENTS_VALRDY", 0x100, 32, [
      Field<"EVENTS_VALRDY", 0, 1, ReadWrite, "Event being generated for every new random number written to the VALUE register", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Event being generated for every new random number written to the VALUE register">,
    Register<"SHORTS", 0x200, 32, [
      Field<"VALRDY_STOP", 0, 1, ReadWrite, "Shortcut between event VALRDY and task STOP", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
    ], "Shortcuts between local events and tasks">,
    Register<"INTENSET", 0x304, 32, [
      Field<"VALRDY", 0, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event VALRDY", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
    ], "Enable interrupt">,
    Register<"INTENCLR", 0x308, 32, [
      Field<"VALRDY", 0, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event VALRDY", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
    ], "Disable interrupt">,
    Register<"CONFIG", 0x504, 32, [
      Field<"DERCEN", 0, 1, ReadWrite, "Bias correction", [
        Enum<"Disabled", 0, "Disabled">,
        Enum<"Enabled", 1, "Enabled">,
      ]>,
    ], "Configuration register">,
    Register<"VALUE", 0x508, 32, [
      Field<"VALUE", 0, 8, Read, "Generated random number">,
    ], "Output random number">,
  ];
}

class RNGInstance<string Name, int Base> : PeripheralInstance<Name, Base, RNGPeripheral>;
def RNG : RNGInstance<"RNG", 0x4000d000>;

#endif // _PERIPHERALS_RNG_TD
