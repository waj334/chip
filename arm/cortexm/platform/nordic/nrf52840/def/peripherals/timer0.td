#ifndef _PERIPHERALS_TIMER0_TD
#define _PERIPHERALS_TIMER0_TD

include "base.td"

def TIMER0Peripheral : PeripheralType<"TIMER0", "Timer/Counter 0"> {
  let accessWidth = 32;
  let registers = [
    Register<"TASKS_START", 0x0, 32, [
      Field<"TASKS_START", 0, 1, Write, "Start Timer", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Start Timer">,
    Register<"TASKS_STOP", 0x4, 32, [
      Field<"TASKS_STOP", 0, 1, Write, "Stop Timer", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Stop Timer">,
    Register<"TASKS_COUNT", 0x8, 32, [
      Field<"TASKS_COUNT", 0, 1, Write, "Increment Timer (Counter mode only)", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Increment Timer (Counter mode only)">,
    Register<"TASKS_CLEAR", 0xc, 32, [
      Field<"TASKS_CLEAR", 0, 1, Write, "Clear time", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Clear time">,
    Register<"TASKS_SHUTDOWN", 0x10, 32, [
      Field<"TASKS_SHUTDOWN", 0, 1, Write, "Deprecated field - Shut down timer", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Deprecated register - Shut down timer">,
    RepeatingRegister<"TASKS_CAPTURE", 6, 0x40, 32, [
      Field<"TASKS_CAPTURE", 0, 1, Write, "Capture Timer value to CC[n] register", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Description collection: Capture Timer value to CC[n] register">,
    RepeatingRegister<"EVENTS_COMPARE", 6, 0x140, 32, [
      Field<"EVENTS_COMPARE", 0, 1, ReadWrite, "Compare event on CC[n] match", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Description collection: Compare event on CC[n] match">,
    Register<"SHORTS", 0x200, 32, [
      Field<"COMPARE0_CLEAR", 0, 1, ReadWrite, "Shortcut between event COMPARE[0] and task CLEAR", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"COMPARE1_CLEAR", 1, 1, ReadWrite, "Shortcut between event COMPARE[1] and task CLEAR", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"COMPARE2_CLEAR", 2, 1, ReadWrite, "Shortcut between event COMPARE[2] and task CLEAR", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"COMPARE3_CLEAR", 3, 1, ReadWrite, "Shortcut between event COMPARE[3] and task CLEAR", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"COMPARE4_CLEAR", 4, 1, ReadWrite, "Shortcut between event COMPARE[4] and task CLEAR", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"COMPARE5_CLEAR", 5, 1, ReadWrite, "Shortcut between event COMPARE[5] and task CLEAR", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"COMPARE0_STOP", 8, 1, ReadWrite, "Shortcut between event COMPARE[0] and task STOP", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"COMPARE1_STOP", 9, 1, ReadWrite, "Shortcut between event COMPARE[1] and task STOP", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"COMPARE2_STOP", 10, 1, ReadWrite, "Shortcut between event COMPARE[2] and task STOP", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"COMPARE3_STOP", 11, 1, ReadWrite, "Shortcut between event COMPARE[3] and task STOP", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"COMPARE4_STOP", 12, 1, ReadWrite, "Shortcut between event COMPARE[4] and task STOP", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"COMPARE5_STOP", 13, 1, ReadWrite, "Shortcut between event COMPARE[5] and task STOP", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
    ], "Shortcuts between local events and tasks">,
    Register<"INTENSET", 0x304, 32, [
      Field<"COMPARE0", 16, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event COMPARE[0]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"COMPARE1", 17, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event COMPARE[1]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"COMPARE2", 18, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event COMPARE[2]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"COMPARE3", 19, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event COMPARE[3]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"COMPARE4", 20, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event COMPARE[4]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"COMPARE5", 21, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event COMPARE[5]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
    ], "Enable interrupt">,
    Register<"INTENCLR", 0x308, 32, [
      Field<"COMPARE0", 16, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event COMPARE[0]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"COMPARE1", 17, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event COMPARE[1]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"COMPARE2", 18, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event COMPARE[2]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"COMPARE3", 19, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event COMPARE[3]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"COMPARE4", 20, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event COMPARE[4]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"COMPARE5", 21, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event COMPARE[5]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
    ], "Disable interrupt">,
    Register<"MODE", 0x504, 32, [
      Field<"MODE", 0, 2, ReadWrite, "Timer mode", [
        Enum<"Timer", 0, "Select Timer mode">,
        Enum<"Counter", 1, "Deprecated enumerator - Select Counter mode">,
        Enum<"LowPowerCounter", 2, "Select Low Power Counter mode">,
      ]>,
    ], "Timer mode selection">,
    Register<"BITMODE", 0x508, 32, [
      Field<"BITMODE", 0, 2, ReadWrite, "Timer bit width", [
        Enum<"16Bit", 0, "16 bit timer bit width">,
        Enum<"08Bit", 1, "8 bit timer bit width">,
        Enum<"24Bit", 2, "24 bit timer bit width">,
        Enum<"32Bit", 3, "32 bit timer bit width">,
      ]>,
    ], "Configure the number of bits used by the TIMER">,
    Register<"PRESCALER", 0x510, 32, [
      Field<"PRESCALER", 0, 4, ReadWrite, "Prescaler value">,
    ], "Timer prescaler register">,
    RepeatingRegister<"CC", 6, 0x540, 32, [
      Field<"CC", 0, 32, ReadWrite, "Capture/Compare value">,
    ], "Description collection: Capture/Compare register n">,
  ];
}

class TIMER0Instance<string Name, int Base> : PeripheralInstance<Name, Base, TIMER0Peripheral>;
def TIMER0 : TIMER0Instance<"TIMER0", 0x40008000>;
def TIMER1 : TIMER0Instance<"TIMER1", 0x40009000>;
def TIMER2 : TIMER0Instance<"TIMER2", 0x4000a000>;
def TIMER3 : TIMER0Instance<"TIMER3", 0x4001a000>;
def TIMER4 : TIMER0Instance<"TIMER4", 0x4001b000>;

#endif // _PERIPHERALS_TIMER0_TD
