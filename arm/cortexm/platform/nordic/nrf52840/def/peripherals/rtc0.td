#ifndef _PERIPHERALS_RTC0_TD
#define _PERIPHERALS_RTC0_TD

include "base.td"

def RTC0Peripheral : PeripheralType<"RTC0", "Real time counter 0"> {
  let accessWidth = 32;
  let registers = [
    Register<"TASKS_START", 0x0, 32, [
      Field<"TASKS_START", 0, 1, Write, "Start RTC COUNTER", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Start RTC COUNTER">,
    Register<"TASKS_STOP", 0x4, 32, [
      Field<"TASKS_STOP", 0, 1, Write, "Stop RTC COUNTER", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Stop RTC COUNTER">,
    Register<"TASKS_CLEAR", 0x8, 32, [
      Field<"TASKS_CLEAR", 0, 1, Write, "Clear RTC COUNTER", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Clear RTC COUNTER">,
    Register<"TASKS_TRIGOVRFLW", 0xc, 32, [
      Field<"TASKS_TRIGOVRFLW", 0, 1, Write, "Set COUNTER to 0xFFFFF0", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Set COUNTER to 0xFFFFF0">,
    Register<"EVENTS_TICK", 0x100, 32, [
      Field<"EVENTS_TICK", 0, 1, ReadWrite, "Event on COUNTER increment", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Event on COUNTER increment">,
    Register<"EVENTS_OVRFLW", 0x104, 32, [
      Field<"EVENTS_OVRFLW", 0, 1, ReadWrite, "Event on COUNTER overflow", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Event on COUNTER overflow">,
    RepeatingRegister<"EVENTS_COMPARE", 4, 0x140, 32, [
      Field<"EVENTS_COMPARE", 0, 1, ReadWrite, "Compare event on CC[n] match", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Description collection: Compare event on CC[n] match">,
    Register<"INTENSET", 0x304, 32, [
      Field<"TICK", 0, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event TICK", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"OVRFLW", 1, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event OVRFLW", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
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
    ], "Enable interrupt">,
    Register<"INTENCLR", 0x308, 32, [
      Field<"TICK", 0, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event TICK", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"OVRFLW", 1, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event OVRFLW", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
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
    ], "Disable interrupt">,
    Register<"EVTEN", 0x340, 32, [
      Field<"TICK", 0, 1, ReadWrite, "Enable or disable event routing for event TICK", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Disable">,
      ]>,
      Field<"OVRFLW", 1, 1, ReadWrite, "Enable or disable event routing for event OVRFLW", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Disable">,
      ]>,
      Field<"COMPARE0", 16, 1, ReadWrite, "Enable or disable event routing for event COMPARE[0]", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Disable">,
      ]>,
      Field<"COMPARE1", 17, 1, ReadWrite, "Enable or disable event routing for event COMPARE[1]", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Disable">,
      ]>,
      Field<"COMPARE2", 18, 1, ReadWrite, "Enable or disable event routing for event COMPARE[2]", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Disable">,
      ]>,
      Field<"COMPARE3", 19, 1, ReadWrite, "Enable or disable event routing for event COMPARE[3]", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Disable">,
      ]>,
    ], "Enable or disable event routing">,
    Register<"EVTENSET", 0x344, 32, [
      Field<"TICK", 0, 1, ReadWriteOneToSet, "Write '1' to enable event routing for event TICK", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"OVRFLW", 1, 1, ReadWriteOneToSet, "Write '1' to enable event routing for event OVRFLW", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"COMPARE0", 16, 1, ReadWriteOneToSet, "Write '1' to enable event routing for event COMPARE[0]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"COMPARE1", 17, 1, ReadWriteOneToSet, "Write '1' to enable event routing for event COMPARE[1]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"COMPARE2", 18, 1, ReadWriteOneToSet, "Write '1' to enable event routing for event COMPARE[2]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"COMPARE3", 19, 1, ReadWriteOneToSet, "Write '1' to enable event routing for event COMPARE[3]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
    ], "Enable event routing">,
    Register<"EVTENCLR", 0x348, 32, [
      Field<"TICK", 0, 1, ReadWriteOneToClear, "Write '1' to disable event routing for event TICK", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"OVRFLW", 1, 1, ReadWriteOneToClear, "Write '1' to disable event routing for event OVRFLW", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"COMPARE0", 16, 1, ReadWriteOneToClear, "Write '1' to disable event routing for event COMPARE[0]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"COMPARE1", 17, 1, ReadWriteOneToClear, "Write '1' to disable event routing for event COMPARE[1]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"COMPARE2", 18, 1, ReadWriteOneToClear, "Write '1' to disable event routing for event COMPARE[2]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"COMPARE3", 19, 1, ReadWriteOneToClear, "Write '1' to disable event routing for event COMPARE[3]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
    ], "Disable event routing">,
    Register<"COUNTER", 0x504, 32, [
      Field<"COUNTER", 0, 24, Read, "Counter value">,
    ], "Current COUNTER value">,
    Register<"PRESCALER", 0x508, 32, [
      Field<"PRESCALER", 0, 12, ReadWrite, "Prescaler value">,
    ], "12 bit prescaler for COUNTER frequency (32768/(PRESCALER+1)). Must be written when RTC is stopped.">,
    RepeatingRegister<"CC", 4, 0x540, 32, [
      Field<"COMPARE", 0, 24, ReadWrite, "Compare value">,
    ], "Description collection: Compare register n">,
  ];
}

class RTC0Instance<string Name, int Base> : PeripheralInstance<Name, Base, RTC0Peripheral>;
def RTC0 : RTC0Instance<"RTC0", 0x4000b000>;
def RTC1 : RTC0Instance<"RTC1", 0x40011000>;
def RTC2 : RTC0Instance<"RTC2", 0x40024000>;

#endif // _PERIPHERALS_RTC0_TD
