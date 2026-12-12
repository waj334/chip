#ifndef _PERIPHERALS_PDM_TD
#define _PERIPHERALS_PDM_TD

include "base.td"

def PDM_PSELPeripheral : PeripheralType<"PSEL", "Unspecified"> {
  let accessWidth = 32;
  let registers = [
    Register<"CLK", 0x0, 32, [
      Field<"PIN", 0, 5, ReadWrite, "Pin number">,
      Field<"PORT", 5, 1, ReadWrite, "Port number">,
      Field<"CONNECT", 31, 1, ReadWrite, "Connection", [
        Enum<"Disconnected", 1, "Disconnect">,
        Enum<"Connected", 0, "Connect">,
      ]>,
    ], "Pin number configuration for PDM CLK signal">,
    Register<"DIN", 0x4, 32, [
      Field<"PIN", 0, 5, ReadWrite, "Pin number">,
      Field<"PORT", 5, 1, ReadWrite, "Port number">,
      Field<"CONNECT", 31, 1, ReadWrite, "Connection", [
        Enum<"Disconnected", 1, "Disconnect">,
        Enum<"Connected", 0, "Connect">,
      ]>,
    ], "Pin number configuration for PDM DIN signal">,
  ];
}

def PDM_SAMPLEPeripheral : PeripheralType<"SAMPLE", "Unspecified"> {
  let accessWidth = 32;
  let registers = [
    Register<"PTR", 0x0, 32, [
      Field<"SAMPLEPTR", 0, 32, ReadWrite, "Address to write PDM samples to over DMA">,
    ], "RAM address pointer to write samples to with EasyDMA">,
    Register<"MAXCNT", 0x4, 32, [
      Field<"BUFFSIZE", 0, 15, ReadWrite, "Length of DMA RAM allocation in number of samples">,
    ], "Number of samples to allocate memory for in EasyDMA mode">,
  ];
}

def PDMPeripheral : PeripheralType<"PDM", "Pulse Density Modulation (Digital Microphone) Interface"> {
  let accessWidth = 32;
  let subgroups = [
    PeripheralSubgroup<"PSEL", 0x540, 1, PDM_PSELPeripheral, 0>,
    PeripheralSubgroup<"SAMPLE", 0x560, 1, PDM_SAMPLEPeripheral, 0>,
  ];
  let registers = [
    Register<"TASKS_START", 0x0, 32, [
      Field<"TASKS_START", 0, 1, Write, "Starts continuous PDM transfer", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Starts continuous PDM transfer">,
    Register<"TASKS_STOP", 0x4, 32, [
      Field<"TASKS_STOP", 0, 1, Write, "Stops PDM transfer", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Stops PDM transfer">,
    Register<"EVENTS_STARTED", 0x100, 32, [
      Field<"EVENTS_STARTED", 0, 1, ReadWrite, "PDM transfer has started", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "PDM transfer has started">,
    Register<"EVENTS_STOPPED", 0x104, 32, [
      Field<"EVENTS_STOPPED", 0, 1, ReadWrite, "PDM transfer has finished", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "PDM transfer has finished">,
    Register<"EVENTS_END", 0x108, 32, [
      Field<"EVENTS_END", 0, 1, ReadWrite, "The PDM has written the last sample specified by SAMPLE.MAXCNT (or the last sample after a STOP task has been received) to Data RAM", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "The PDM has written the last sample specified by SAMPLE.MAXCNT (or the last sample after a STOP task has been received) to Data RAM">,
    Register<"INTEN", 0x300, 32, [
      Field<"STARTED", 0, 1, ReadWrite, "Enable or disable interrupt for event STARTED", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"STOPPED", 1, 1, ReadWrite, "Enable or disable interrupt for event STOPPED", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"END", 2, 1, ReadWrite, "Enable or disable interrupt for event END", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
    ], "Enable or disable interrupt">,
    Register<"INTENSET", 0x304, 32, [
      Field<"STARTED", 0, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event STARTED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"STOPPED", 1, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event STOPPED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"END", 2, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event END", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
    ], "Enable interrupt">,
    Register<"INTENCLR", 0x308, 32, [
      Field<"STARTED", 0, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event STARTED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"STOPPED", 1, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event STOPPED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"END", 2, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event END", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
    ], "Disable interrupt">,
    Register<"ENABLE", 0x500, 32, [
      Field<"ENABLE", 0, 1, ReadWrite, "Enable or disable PDM module", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
    ], "PDM module enable register">,
    Register<"PDMCLKCTRL", 0x504, 32, [
      Field<"FREQ", 0, 32, ReadWrite, "PDM_CLK frequency configuration", [
        Enum<"1000K", 134217728, "PDM_CLK = 32 MHz / 32 = 1.000 MHz">,
        Enum<"Default", 138412032, "PDM_CLK = 32 MHz / 31 = 1.032 MHz. Nominal clock for RATIO=Ratio64.">,
        Enum<"1067K", 142606336, "PDM_CLK = 32 MHz / 30 = 1.067 MHz">,
        Enum<"1231K", 159383552, "PDM_CLK = 32 MHz / 26 = 1.231 MHz">,
        Enum<"1280K", 167772160, "PDM_CLK = 32 MHz / 25 = 1.280 MHz. Nominal clock for RATIO=Ratio80.">,
        Enum<"1333K", 176160768, "PDM_CLK = 32 MHz / 24 = 1.333 MHz">,
      ]>,
    ], "PDM clock generator control">,
    Register<"MODE", 0x508, 32, [
      Field<"OPERATION", 0, 1, ReadWrite, "Mono or stereo operation", [
        Enum<"Stereo", 0, "Sample and store one pair (left + right) of 16-bit samples per RAM word R=[31:16]; L=[15:0]">,
        Enum<"Mono", 1, "Sample and store two successive left samples (16 bits each) per RAM word L1=[31:16]; L0=[15:0]">,
      ]>,
      Field<"EDGE", 1, 1, ReadWrite, "Defines on which PDM_CLK edge left (or mono) is sampled", [
        Enum<"LeftFalling", 0, "Left (or mono) is sampled on falling edge of PDM_CLK">,
        Enum<"LeftRising", 1, "Left (or mono) is sampled on rising edge of PDM_CLK">,
      ]>,
    ], "Defines the routing of the connected PDM microphones' signals">,
    Register<"GAINL", 0x518, 32, [
      Field<"GAINL", 0, 7, ReadWrite, "Left output gain adjustment, in 0.5 dB steps, around the default module gain (see electrical parameters) 0x00 -20 dB gain adjust 0x01 -19.5 dB gain adjust (...) 0x27 -0.5 dB gain adjust 0x28 0 dB gain adjust 0x29 +0.5 dB gain adjust (...) 0x4F +19.5 dB gain adjust 0x50 +20 dB gain adjust", [
        Enum<"MinGain", 0, "-20 dB gain adjustment (minimum)">,
        Enum<"DefaultGain", 40, "0 dB gain adjustment">,
        Enum<"MaxGain", 80, "+20 dB gain adjustment (maximum)">,
      ]>,
    ], "Left output gain adjustment">,
    Register<"GAINR", 0x51c, 32, [
      Field<"GAINR", 0, 7, ReadWrite, "Right output gain adjustment, in 0.5 dB steps, around the default module gain (see electrical parameters)", [
        Enum<"MinGain", 0, "-20 dB gain adjustment (minimum)">,
        Enum<"DefaultGain", 40, "0 dB gain adjustment">,
        Enum<"MaxGain", 80, "+20 dB gain adjustment (maximum)">,
      ]>,
    ], "Right output gain adjustment">,
    Register<"RATIO", 0x520, 32, [
      Field<"RATIO", 0, 1, ReadWrite, "Selects the ratio between PDM_CLK and output sample rate", [
        Enum<"Ratio64", 0, "Ratio of 64">,
        Enum<"Ratio80", 1, "Ratio of 80">,
      ]>,
    ], "Selects the ratio between PDM_CLK and output sample rate. Change PDMCLKCTRL accordingly.">,
  ];
}

class PDMInstance<string Name, int Base> : PeripheralInstance<Name, Base, PDMPeripheral>;
def PDM : PDMInstance<"PDM", 0x4001d000>;

#endif // _PERIPHERALS_PDM_TD
