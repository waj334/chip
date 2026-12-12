#ifndef _PERIPHERALS_GPIOTE_TD
#define _PERIPHERALS_GPIOTE_TD

include "base.td"

def GPIOTEPeripheral : PeripheralType<"GPIOTE", "GPIO Tasks and Events"> {
  let accessWidth = 32;
  let registers = [
    RepeatingRegister<"TASKS_OUT", 8, 0x0, 32, [
      Field<"TASKS_OUT", 0, 1, Write, "Task for writing to pin specified in CONFIG[n].PSEL. Action on pin is configured in CONFIG[n].POLARITY.", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Description collection: Task for writing to pin specified in CONFIG[n].PSEL. Action on pin is configured in CONFIG[n].POLARITY.">,
    RepeatingRegister<"TASKS_SET", 8, 0x30, 32, [
      Field<"TASKS_SET", 0, 1, Write, "Task for writing to pin specified in CONFIG[n].PSEL. Action on pin is to set it high.", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Description collection: Task for writing to pin specified in CONFIG[n].PSEL. Action on pin is to set it high.">,
    RepeatingRegister<"TASKS_CLR", 8, 0x60, 32, [
      Field<"TASKS_CLR", 0, 1, Write, "Task for writing to pin specified in CONFIG[n].PSEL. Action on pin is to set it low.", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Description collection: Task for writing to pin specified in CONFIG[n].PSEL. Action on pin is to set it low.">,
    RepeatingRegister<"EVENTS_IN", 8, 0x100, 32, [
      Field<"EVENTS_IN", 0, 1, ReadWrite, "Event generated from pin specified in CONFIG[n].PSEL", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Description collection: Event generated from pin specified in CONFIG[n].PSEL">,
    Register<"EVENTS_PORT", 0x17c, 32, [
      Field<"EVENTS_PORT", 0, 1, ReadWrite, "Event generated from multiple input GPIO pins with SENSE mechanism enabled", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Event generated from multiple input GPIO pins with SENSE mechanism enabled">,
    Register<"INTENSET", 0x304, 32, [
      Field<"IN0", 0, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event IN[0]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"IN1", 1, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event IN[1]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"IN2", 2, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event IN[2]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"IN3", 3, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event IN[3]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"IN4", 4, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event IN[4]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"IN5", 5, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event IN[5]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"IN6", 6, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event IN[6]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"IN7", 7, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event IN[7]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"PORT", 31, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event PORT", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
    ], "Enable interrupt">,
    Register<"INTENCLR", 0x308, 32, [
      Field<"IN0", 0, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event IN[0]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"IN1", 1, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event IN[1]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"IN2", 2, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event IN[2]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"IN3", 3, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event IN[3]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"IN4", 4, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event IN[4]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"IN5", 5, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event IN[5]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"IN6", 6, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event IN[6]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"IN7", 7, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event IN[7]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"PORT", 31, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event PORT", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
    ], "Disable interrupt">,
    RepeatingRegister<"CONFIG", 8, 0x510, 32, [
      Field<"MODE", 0, 2, ReadWrite, "Mode", [
        Enum<"Disabled", 0, "Disabled. Pin specified by PSEL will not be acquired by the GPIOTE module.">,
        Enum<"Event", 1, "Event mode">,
        Enum<"Task", 3, "Task mode">,
      ]>,
      Field<"PSEL", 8, 5, ReadWrite, "GPIO number associated with SET[n], CLR[n], and OUT[n] tasks and IN[n] event">,
      Field<"PORT", 13, 1, ReadWrite, "Port number">,
      Field<"POLARITY", 16, 2, ReadWrite, "When In task mode: Operation to be performed on output when OUT[n] task is triggered. When In event mode: Operation on input that shall trigger IN[n] event.", [
        Enum<"None", 0, "Task mode: No effect on pin from OUT[n] task. Event mode: no IN[n] event generated on pin activity.">,
        Enum<"LoToHi", 1, "Task mode: Set pin from OUT[n] task. Event mode: Generate IN[n] event when rising edge on pin.">,
        Enum<"HiToLo", 2, "Task mode: Clear pin from OUT[n] task. Event mode: Generate IN[n] event when falling edge on pin.">,
        Enum<"Toggle", 3, "Task mode: Toggle pin from OUT[n]. Event mode: Generate IN[n] when any change on pin.">,
      ]>,
      Field<"OUTINIT", 20, 1, ReadWrite, "When in task mode: Initial value of the output when the GPIOTE channel is configured. When in event mode: No effect.", [
        Enum<"Low", 0, "Task mode: Initial value of pin before task triggering is low">,
        Enum<"High", 1, "Task mode: Initial value of pin before task triggering is high">,
      ]>,
    ], "Description collection: Configuration for OUT[n], SET[n], and CLR[n] tasks and IN[n] event">,
  ];
}

class GPIOTEInstance<string Name, int Base> : PeripheralInstance<Name, Base, GPIOTEPeripheral>;
def GPIOTE : GPIOTEInstance<"GPIOTE", 0x40006000>;

#endif // _PERIPHERALS_GPIOTE_TD
