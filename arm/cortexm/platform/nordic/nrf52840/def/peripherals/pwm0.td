#ifndef _PERIPHERALS_PWM0_TD
#define _PERIPHERALS_PWM0_TD

include "base.td"

def PWM0_SEQPeripheral : PeripheralType<"SEQ", "Unspecified"> {
  let accessWidth = 32;
  let size = 0x20;
  let registers = [
    Register<"PTR", 0x0, 32, [
      Field<"PTR", 0, 32, ReadWrite, "Beginning address in RAM of this sequence">,
    ], "Description cluster: Beginning address in RAM of this sequence">,
    Register<"CNT", 0x4, 32, [
      Field<"CNT", 0, 15, ReadWrite, "Number of values (duty cycles) in this sequence", [
        Enum<"Disabled", 0, "Sequence is disabled, and shall not be started as it is empty">,
      ]>,
    ], "Description cluster: Number of values (duty cycles) in this sequence">,
    Register<"REFRESH", 0x8, 32, [
      Field<"CNT", 0, 24, ReadWrite, "Number of additional PWM periods between samples loaded into compare register (load every REFRESH.CNT+1 PWM periods)", [
        Enum<"Continuous", 0, "Update every PWM period">,
      ]>,
    ], "Description cluster: Number of additional PWM periods between samples loaded into compare register">,
    Register<"ENDDELAY", 0xc, 32, [
      Field<"CNT", 0, 24, ReadWrite, "Time added after the sequence in PWM periods">,
    ], "Description cluster: Time added after the sequence">,
  ];
}

def PWM0_PSELPeripheral : PeripheralType<"PSEL", "Unspecified"> {
  let accessWidth = 32;
  let registers = [
    RepeatingRegister<"OUT", 4, 0x0, 32, [
      Field<"PIN", 0, 5, ReadWrite, "Pin number">,
      Field<"PORT", 5, 1, ReadWrite, "Port number">,
      Field<"CONNECT", 31, 1, ReadWrite, "Connection", [
        Enum<"Disconnected", 1, "Disconnect">,
        Enum<"Connected", 0, "Connect">,
      ]>,
    ], "Description collection: Output pin select for PWM channel n">,
  ];
}

def PWM0Peripheral : PeripheralType<"PWM0", "Pulse width modulation unit 0"> {
  let accessWidth = 32;
  let subgroups = [
    PeripheralSubgroup<"SEQ", 0x520, 2, PWM0_SEQPeripheral, 32>,
    PeripheralSubgroup<"PSEL", 0x560, 1, PWM0_PSELPeripheral, 0>,
  ];
  let registers = [
    Register<"TASKS_STOP", 0x4, 32, [
      Field<"TASKS_STOP", 0, 1, Write, "Stops PWM pulse generation on all channels at the end of current PWM period, and stops sequence playback", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Stops PWM pulse generation on all channels at the end of current PWM period, and stops sequence playback">,
    RepeatingRegister<"TASKS_SEQSTART", 2, 0x8, 32, [
      Field<"TASKS_SEQSTART", 0, 1, Write, "Loads the first PWM value on all enabled channels from sequence n, and starts playing that sequence at the rate defined in SEQ[n]REFRESH and/or DECODER.MODE. Causes PWM generation to start if not running.", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Description collection: Loads the first PWM value on all enabled channels from sequence n, and starts playing that sequence at the rate defined in SEQ[n]REFRESH and/or DECODER.MODE. Causes PWM generation to start if not running.">,
    Register<"TASKS_NEXTSTEP", 0x10, 32, [
      Field<"TASKS_NEXTSTEP", 0, 1, Write, "Steps by one value in the current sequence on all enabled channels if DECODER.MODE=NextStep. Does not cause PWM generation to start if not running.", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Steps by one value in the current sequence on all enabled channels if DECODER.MODE=NextStep. Does not cause PWM generation to start if not running.">,
    Register<"EVENTS_STOPPED", 0x104, 32, [
      Field<"EVENTS_STOPPED", 0, 1, ReadWrite, "Response to STOP task, emitted when PWM pulses are no longer generated", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Response to STOP task, emitted when PWM pulses are no longer generated">,
    RepeatingRegister<"EVENTS_SEQSTARTED", 2, 0x108, 32, [
      Field<"EVENTS_SEQSTARTED", 0, 1, ReadWrite, "First PWM period started on sequence n", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Description collection: First PWM period started on sequence n">,
    RepeatingRegister<"EVENTS_SEQEND", 2, 0x110, 32, [
      Field<"EVENTS_SEQEND", 0, 1, ReadWrite, "Emitted at end of every sequence n, when last value from RAM has been applied to wave counter", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Description collection: Emitted at end of every sequence n, when last value from RAM has been applied to wave counter">,
    Register<"EVENTS_PWMPERIODEND", 0x118, 32, [
      Field<"EVENTS_PWMPERIODEND", 0, 1, ReadWrite, "Emitted at the end of each PWM period", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Emitted at the end of each PWM period">,
    Register<"EVENTS_LOOPSDONE", 0x11c, 32, [
      Field<"EVENTS_LOOPSDONE", 0, 1, ReadWrite, "Concatenated sequences have been played the amount of times defined in LOOP.CNT", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Concatenated sequences have been played the amount of times defined in LOOP.CNT">,
    Register<"SHORTS", 0x200, 32, [
      Field<"SEQEND0_STOP", 0, 1, ReadWrite, "Shortcut between event SEQEND[0] and task STOP", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"SEQEND1_STOP", 1, 1, ReadWrite, "Shortcut between event SEQEND[1] and task STOP", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"LOOPSDONE_SEQSTART0", 2, 1, ReadWrite, "Shortcut between event LOOPSDONE and task SEQSTART[0]", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"LOOPSDONE_SEQSTART1", 3, 1, ReadWrite, "Shortcut between event LOOPSDONE and task SEQSTART[1]", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"LOOPSDONE_STOP", 4, 1, ReadWrite, "Shortcut between event LOOPSDONE and task STOP", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
    ], "Shortcuts between local events and tasks">,
    Register<"INTEN", 0x300, 32, [
      Field<"STOPPED", 1, 1, ReadWrite, "Enable or disable interrupt for event STOPPED", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"SEQSTARTED0", 2, 1, ReadWrite, "Enable or disable interrupt for event SEQSTARTED[0]", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"SEQSTARTED1", 3, 1, ReadWrite, "Enable or disable interrupt for event SEQSTARTED[1]", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"SEQEND0", 4, 1, ReadWrite, "Enable or disable interrupt for event SEQEND[0]", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"SEQEND1", 5, 1, ReadWrite, "Enable or disable interrupt for event SEQEND[1]", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"PWMPERIODEND", 6, 1, ReadWrite, "Enable or disable interrupt for event PWMPERIODEND", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"LOOPSDONE", 7, 1, ReadWrite, "Enable or disable interrupt for event LOOPSDONE", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
    ], "Enable or disable interrupt">,
    Register<"INTENSET", 0x304, 32, [
      Field<"STOPPED", 1, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event STOPPED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"SEQSTARTED0", 2, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event SEQSTARTED[0]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"SEQSTARTED1", 3, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event SEQSTARTED[1]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"SEQEND0", 4, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event SEQEND[0]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"SEQEND1", 5, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event SEQEND[1]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"PWMPERIODEND", 6, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event PWMPERIODEND", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"LOOPSDONE", 7, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event LOOPSDONE", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
    ], "Enable interrupt">,
    Register<"INTENCLR", 0x308, 32, [
      Field<"STOPPED", 1, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event STOPPED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"SEQSTARTED0", 2, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event SEQSTARTED[0]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"SEQSTARTED1", 3, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event SEQSTARTED[1]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"SEQEND0", 4, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event SEQEND[0]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"SEQEND1", 5, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event SEQEND[1]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"PWMPERIODEND", 6, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event PWMPERIODEND", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"LOOPSDONE", 7, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event LOOPSDONE", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
    ], "Disable interrupt">,
    Register<"ENABLE", 0x500, 32, [
      Field<"ENABLE", 0, 1, ReadWrite, "Enable or disable PWM module", [
        Enum<"Disabled", 0, "Disabled">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
    ], "PWM module enable register">,
    Register<"MODE", 0x504, 32, [
      Field<"UPDOWN", 0, 1, ReadWrite, "Selects up mode or up-and-down mode for the counter", [
        Enum<"Up", 0, "Up counter, edge-aligned PWM duty cycle">,
        Enum<"UpAndDown", 1, "Up and down counter, center-aligned PWM duty cycle">,
      ]>,
    ], "Selects operating mode of the wave counter">,
    Register<"COUNTERTOP", 0x508, 32, [
      Field<"COUNTERTOP", 0, 15, ReadWrite, "Value up to which the pulse generator counter counts. This register is ignored when DECODER.MODE=WaveForm and only values from RAM are used.">,
    ], "Value up to which the pulse generator counter counts">,
    Register<"PRESCALER", 0x50c, 32, [
      Field<"PRESCALER", 0, 3, ReadWrite, "Prescaler of PWM_CLK", [
        Enum<"DIV_1", 0, "Divide by 1 (16 MHz)">,
        Enum<"DIV_2", 1, "Divide by 2 (8 MHz)">,
        Enum<"DIV_4", 2, "Divide by 4 (4 MHz)">,
        Enum<"DIV_8", 3, "Divide by 8 (2 MHz)">,
        Enum<"DIV_16", 4, "Divide by 16 (1 MHz)">,
        Enum<"DIV_32", 5, "Divide by 32 (500 kHz)">,
        Enum<"DIV_64", 6, "Divide by 64 (250 kHz)">,
        Enum<"DIV_128", 7, "Divide by 128 (125 kHz)">,
      ]>,
    ], "Configuration for PWM_CLK">,
    Register<"DECODER", 0x510, 32, [
      Field<"LOAD", 0, 2, ReadWrite, "How a sequence is read from RAM and spread to the compare register", [
        Enum<"Common", 0, "1st half word (16-bit) used in all PWM channels 0..3">,
        Enum<"Grouped", 1, "1st half word (16-bit) used in channel 0..1; 2nd word in channel 2..3">,
        Enum<"Individual", 2, "1st half word (16-bit) in ch.0; 2nd in ch.1; ...; 4th in ch.3">,
        Enum<"WaveForm", 3, "1st half word (16-bit) in ch.0; 2nd in ch.1; ...; 4th in COUNTERTOP">,
      ]>,
      Field<"MODE", 8, 1, ReadWrite, "Selects source for advancing the active sequence", [
        Enum<"RefreshCount", 0, "SEQ[n].REFRESH is used to determine loading internal compare registers">,
        Enum<"NextStep", 1, "NEXTSTEP task causes a new value to be loaded to internal compare registers">,
      ]>,
    ], "Configuration of the decoder">,
    Register<"LOOP", 0x514, 32, [
      Field<"CNT", 0, 16, ReadWrite, "Number of playbacks of pattern cycles", [
        Enum<"Disabled", 0, "Looping disabled (stop at the end of the sequence)">,
      ]>,
    ], "Number of playbacks of a loop">,
  ];
}

class PWM0Instance<string Name, int Base> : PeripheralInstance<Name, Base, PWM0Peripheral>;
def PWM0 : PWM0Instance<"PWM0", 0x4001c000>;
def PWM1 : PWM0Instance<"PWM1", 0x40021000>;
def PWM2 : PWM0Instance<"PWM2", 0x40022000>;
def PWM3 : PWM0Instance<"PWM3", 0x4002d000>;

#endif // _PERIPHERALS_PWM0_TD
