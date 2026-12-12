#ifndef _PERIPHERALS_QDEC_TD
#define _PERIPHERALS_QDEC_TD

include "base.td"

def QDEC_PSELPeripheral : PeripheralType<"PSEL", "Unspecified"> {
  let accessWidth = 32;
  let registers = [
    Register<"LED", 0x0, 32, [
      Field<"PIN", 0, 5, ReadWrite, "Pin number">,
      Field<"PORT", 5, 1, ReadWrite, "Port number">,
      Field<"CONNECT", 31, 1, ReadWrite, "Connection", [
        Enum<"Disconnected", 1, "Disconnect">,
        Enum<"Connected", 0, "Connect">,
      ]>,
    ], "Pin select for LED signal">,
    Register<"A", 0x4, 32, [
      Field<"PIN", 0, 5, ReadWrite, "Pin number">,
      Field<"PORT", 5, 1, ReadWrite, "Port number">,
      Field<"CONNECT", 31, 1, ReadWrite, "Connection", [
        Enum<"Disconnected", 1, "Disconnect">,
        Enum<"Connected", 0, "Connect">,
      ]>,
    ], "Pin select for A signal">,
    Register<"B", 0x8, 32, [
      Field<"PIN", 0, 5, ReadWrite, "Pin number">,
      Field<"PORT", 5, 1, ReadWrite, "Port number">,
      Field<"CONNECT", 31, 1, ReadWrite, "Connection", [
        Enum<"Disconnected", 1, "Disconnect">,
        Enum<"Connected", 0, "Connect">,
      ]>,
    ], "Pin select for B signal">,
  ];
}

def QDECPeripheral : PeripheralType<"QDEC", "Quadrature Decoder"> {
  let accessWidth = 32;
  let subgroups = [
    PeripheralSubgroup<"PSEL", 0x51c, 1, QDEC_PSELPeripheral, 0>,
  ];
  let registers = [
    Register<"TASKS_START", 0x0, 32, [
      Field<"TASKS_START", 0, 1, Write, "Task starting the quadrature decoder", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Task starting the quadrature decoder">,
    Register<"TASKS_STOP", 0x4, 32, [
      Field<"TASKS_STOP", 0, 1, Write, "Task stopping the quadrature decoder", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Task stopping the quadrature decoder">,
    Register<"TASKS_READCLRACC", 0x8, 32, [
      Field<"TASKS_READCLRACC", 0, 1, Write, "Read and clear ACC and ACCDBL", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Read and clear ACC and ACCDBL">,
    Register<"TASKS_RDCLRACC", 0xc, 32, [
      Field<"TASKS_RDCLRACC", 0, 1, Write, "Read and clear ACC", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Read and clear ACC">,
    Register<"TASKS_RDCLRDBL", 0x10, 32, [
      Field<"TASKS_RDCLRDBL", 0, 1, Write, "Read and clear ACCDBL", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Read and clear ACCDBL">,
    Register<"EVENTS_SAMPLERDY", 0x100, 32, [
      Field<"EVENTS_SAMPLERDY", 0, 1, ReadWrite, "Event being generated for every new sample value written to the SAMPLE register", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Event being generated for every new sample value written to the SAMPLE register">,
    Register<"EVENTS_REPORTRDY", 0x104, 32, [
      Field<"EVENTS_REPORTRDY", 0, 1, ReadWrite, "Non-null report ready", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Non-null report ready">,
    Register<"EVENTS_ACCOF", 0x108, 32, [
      Field<"EVENTS_ACCOF", 0, 1, ReadWrite, "ACC or ACCDBL register overflow", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "ACC or ACCDBL register overflow">,
    Register<"EVENTS_DBLRDY", 0x10c, 32, [
      Field<"EVENTS_DBLRDY", 0, 1, ReadWrite, "Double displacement(s) detected", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Double displacement(s) detected">,
    Register<"EVENTS_STOPPED", 0x110, 32, [
      Field<"EVENTS_STOPPED", 0, 1, ReadWrite, "QDEC has been stopped", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "QDEC has been stopped">,
    Register<"SHORTS", 0x200, 32, [
      Field<"REPORTRDY_READCLRACC", 0, 1, ReadWrite, "Shortcut between event REPORTRDY and task READCLRACC", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"SAMPLERDY_STOP", 1, 1, ReadWrite, "Shortcut between event SAMPLERDY and task STOP", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"REPORTRDY_RDCLRACC", 2, 1, ReadWrite, "Shortcut between event REPORTRDY and task RDCLRACC", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"REPORTRDY_STOP", 3, 1, ReadWrite, "Shortcut between event REPORTRDY and task STOP", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"DBLRDY_RDCLRDBL", 4, 1, ReadWrite, "Shortcut between event DBLRDY and task RDCLRDBL", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"DBLRDY_STOP", 5, 1, ReadWrite, "Shortcut between event DBLRDY and task STOP", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"SAMPLERDY_READCLRACC", 6, 1, ReadWrite, "Shortcut between event SAMPLERDY and task READCLRACC", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
    ], "Shortcuts between local events and tasks">,
    Register<"INTENSET", 0x304, 32, [
      Field<"SAMPLERDY", 0, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event SAMPLERDY", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"REPORTRDY", 1, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event REPORTRDY", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"ACCOF", 2, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event ACCOF", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"DBLRDY", 3, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event DBLRDY", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"STOPPED", 4, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event STOPPED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
    ], "Enable interrupt">,
    Register<"INTENCLR", 0x308, 32, [
      Field<"SAMPLERDY", 0, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event SAMPLERDY", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"REPORTRDY", 1, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event REPORTRDY", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"ACCOF", 2, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event ACCOF", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"DBLRDY", 3, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event DBLRDY", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"STOPPED", 4, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event STOPPED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
    ], "Disable interrupt">,
    Register<"ENABLE", 0x500, 32, [
      Field<"ENABLE", 0, 1, ReadWrite, "Enable or disable the quadrature decoder", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
    ], "Enable the quadrature decoder">,
    Register<"LEDPOL", 0x504, 32, [
      Field<"LEDPOL", 0, 1, ReadWrite, "LED output pin polarity", [
        Enum<"ActiveLow", 0, "Led active on output pin low">,
        Enum<"ActiveHigh", 1, "Led active on output pin high">,
      ]>,
    ], "LED output pin polarity">,
    Register<"SAMPLEPER", 0x508, 32, [
      Field<"SAMPLEPER", 0, 4, ReadWrite, "Sample period. The SAMPLE register will be updated for every new sample", [
        Enum<"128us", 0, "128 us">,
        Enum<"256us", 1, "256 us">,
        Enum<"512us", 2, "512 us">,
        Enum<"1024us", 3, "1024 us">,
        Enum<"2048us", 4, "2048 us">,
        Enum<"4096us", 5, "4096 us">,
        Enum<"8192us", 6, "8192 us">,
        Enum<"16384us", 7, "16384 us">,
        Enum<"32ms", 8, "32768 us">,
        Enum<"65ms", 9, "65536 us">,
        Enum<"131ms", 10, "131072 us">,
      ]>,
    ], "Sample period">,
    Register<"SAMPLE", 0x50c, 32, [
      Field<"SAMPLE", 0, 32, Read, "Last motion sample">,
    ], "Motion sample value">,
    Register<"REPORTPER", 0x510, 32, [
      Field<"REPORTPER", 0, 4, ReadWrite, "Specifies the number of samples to be accumulated in the ACC register before the REPORTRDY and DBLRDY events can be generated.", [
        Enum<"10Smpl", 0, "10 samples/report">,
        Enum<"40Smpl", 1, "40 samples/report">,
        Enum<"80Smpl", 2, "80 samples/report">,
        Enum<"120Smpl", 3, "120 samples/report">,
        Enum<"160Smpl", 4, "160 samples/report">,
        Enum<"200Smpl", 5, "200 samples/report">,
        Enum<"240Smpl", 6, "240 samples/report">,
        Enum<"280Smpl", 7, "280 samples/report">,
        Enum<"1Smpl", 8, "1 sample/report">,
      ]>,
    ], "Number of samples to be taken before REPORTRDY and DBLRDY events can be generated">,
    Register<"ACC", 0x514, 32, [
      Field<"ACC", 0, 32, Read, "Register accumulating all valid samples (not double transition) read from the SAMPLE register.">,
    ], "Register accumulating the valid transitions">,
    Register<"ACCREAD", 0x518, 32, [
      Field<"ACCREAD", 0, 32, Read, "Snapshot of the ACC register.">,
    ], "Snapshot of the ACC register, updated by the READCLRACC or RDCLRACC task">,
    Register<"DBFEN", 0x528, 32, [
      Field<"DBFEN", 0, 1, ReadWrite, "Enable input debounce filters", [
        Enum<"Disabled", 0, "Debounce input filters disabled">,
        Enum<"Enabled", 1, "Debounce input filters enabled">,
      ]>,
    ], "Enable input debounce filters">,
    Register<"LEDPRE", 0x540, 32, [
      Field<"LEDPRE", 0, 9, ReadWrite, "Period in us the LED is switched on prior to sampling">,
    ], "Time period the LED is switched ON prior to sampling">,
    Register<"ACCDBL", 0x544, 32, [
      Field<"ACCDBL", 0, 4, Read, "Register accumulating the number of detected double or illegal transitions. ( SAMPLE = 2 ).">,
    ], "Register accumulating the number of detected double transitions">,
    Register<"ACCDBLREAD", 0x548, 32, [
      Field<"ACCDBLREAD", 0, 4, Read, "Snapshot of the ACCDBL register. This field is updated when the READCLRACC or RDCLRDBL task is triggered.">,
    ], "Snapshot of the ACCDBL, updated by the READCLRACC or RDCLRDBL task">,
  ];
}

class QDECInstance<string Name, int Base> : PeripheralInstance<Name, Base, QDECPeripheral>;
def QDEC : QDECInstance<"QDEC", 0x40012000>;

#endif // _PERIPHERALS_QDEC_TD
