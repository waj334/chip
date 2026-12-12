#ifndef _PERIPHERALS_CLOCK_TD
#define _PERIPHERALS_CLOCK_TD

include "base.td"

def CLOCKPeripheral : PeripheralType<"CLOCK", "Clock control"> {
  let accessWidth = 32;
  let registers = [
    Register<"TASKS_HFCLKSTART", 0x0, 32, [
      Field<"TASKS_HFCLKSTART", 0, 1, Write, "Start HFXO crystal oscillator", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Start HFXO crystal oscillator">,
    Register<"TASKS_HFCLKSTOP", 0x4, 32, [
      Field<"TASKS_HFCLKSTOP", 0, 1, Write, "Stop HFXO crystal oscillator", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Stop HFXO crystal oscillator">,
    Register<"TASKS_LFCLKSTART", 0x8, 32, [
      Field<"TASKS_LFCLKSTART", 0, 1, Write, "Start LFCLK", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Start LFCLK">,
    Register<"TASKS_LFCLKSTOP", 0xc, 32, [
      Field<"TASKS_LFCLKSTOP", 0, 1, Write, "Stop LFCLK", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Stop LFCLK">,
    Register<"TASKS_CAL", 0x10, 32, [
      Field<"TASKS_CAL", 0, 1, Write, "Start calibration of LFRC", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Start calibration of LFRC">,
    Register<"TASKS_CTSTART", 0x14, 32, [
      Field<"TASKS_CTSTART", 0, 1, Write, "Start calibration timer", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Start calibration timer">,
    Register<"TASKS_CTSTOP", 0x18, 32, [
      Field<"TASKS_CTSTOP", 0, 1, Write, "Stop calibration timer", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Stop calibration timer">,
    Register<"EVENTS_HFCLKSTARTED", 0x100, 32, [
      Field<"EVENTS_HFCLKSTARTED", 0, 1, ReadWrite, "HFXO crystal oscillator started", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "HFXO crystal oscillator started">,
    Register<"EVENTS_LFCLKSTARTED", 0x104, 32, [
      Field<"EVENTS_LFCLKSTARTED", 0, 1, ReadWrite, "LFCLK started", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "LFCLK started">,
    Register<"EVENTS_DONE", 0x10c, 32, [
      Field<"EVENTS_DONE", 0, 1, ReadWrite, "Calibration of LFRC completed", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Calibration of LFRC completed">,
    Register<"EVENTS_CTTO", 0x110, 32, [
      Field<"EVENTS_CTTO", 0, 1, ReadWrite, "Calibration timer timeout", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Calibration timer timeout">,
    Register<"EVENTS_CTSTARTED", 0x128, 32, [
      Field<"EVENTS_CTSTARTED", 0, 1, ReadWrite, "Calibration timer has been started and is ready to process new tasks", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Calibration timer has been started and is ready to process new tasks">,
    Register<"EVENTS_CTSTOPPED", 0x12c, 32, [
      Field<"EVENTS_CTSTOPPED", 0, 1, ReadWrite, "Calibration timer has been stopped and is ready to process new tasks", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Calibration timer has been stopped and is ready to process new tasks">,
    Register<"INTENSET", 0x304, 32, [
      Field<"HFCLKSTARTED", 0, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event HFCLKSTARTED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"LFCLKSTARTED", 1, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event LFCLKSTARTED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"DONE", 3, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event DONE", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"CTTO", 4, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event CTTO", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"CTSTARTED", 10, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event CTSTARTED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"CTSTOPPED", 11, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event CTSTOPPED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
    ], "Enable interrupt">,
    Register<"INTENCLR", 0x308, 32, [
      Field<"HFCLKSTARTED", 0, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event HFCLKSTARTED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"LFCLKSTARTED", 1, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event LFCLKSTARTED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"DONE", 3, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event DONE", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"CTTO", 4, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event CTTO", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"CTSTARTED", 10, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event CTSTARTED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"CTSTOPPED", 11, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event CTSTOPPED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
    ], "Disable interrupt">,
    Register<"HFCLKRUN", 0x408, 32, [
      Field<"STATUS", 0, 1, Read, "HFCLKSTART task triggered or not", [
        Enum<"NotTriggered", 0, "Task not triggered">,
        Enum<"Triggered", 1, "Task triggered">,
      ]>,
    ], "Status indicating that HFCLKSTART task has been triggered">,
    Register<"HFCLKSTAT", 0x40c, 32, [
      Field<"SRC", 0, 1, Read, "Source of HFCLK", [
        Enum<"RC", 0, "64 MHz internal oscillator (HFINT)">,
        Enum<"Xtal", 1, "64 MHz crystal oscillator (HFXO)">,
      ]>,
      Field<"STATE", 16, 1, Read, "HFCLK state", [
        Enum<"NotRunning", 0, "HFCLK not running">,
        Enum<"Running", 1, "HFCLK running">,
      ]>,
    ], "HFCLK status">,
    Register<"LFCLKRUN", 0x414, 32, [
      Field<"STATUS", 0, 1, Read, "LFCLKSTART task triggered or not", [
        Enum<"NotTriggered", 0, "Task not triggered">,
        Enum<"Triggered", 1, "Task triggered">,
      ]>,
    ], "Status indicating that LFCLKSTART task has been triggered">,
    Register<"LFCLKSTAT", 0x418, 32, [
      Field<"SRC", 0, 2, Read, "Source of LFCLK", [
        Enum<"RC", 0, "32.768 kHz RC oscillator (LFRC)">,
        Enum<"Xtal", 1, "32.768 kHz crystal oscillator (LFXO)">,
        Enum<"Synth", 2, "32.768 kHz synthesized from HFCLK (LFSYNT)">,
      ]>,
      Field<"STATE", 16, 1, Read, "LFCLK state", [
        Enum<"NotRunning", 0, "LFCLK not running">,
        Enum<"Running", 1, "LFCLK running">,
      ]>,
    ], "LFCLK status">,
    Register<"LFCLKSRCCOPY", 0x41c, 32, [
      Field<"SRC", 0, 2, Read, "Clock source", [
        Enum<"RC", 0, "32.768 kHz RC oscillator (LFRC)">,
        Enum<"Xtal", 1, "32.768 kHz crystal oscillator (LFXO)">,
        Enum<"Synth", 2, "32.768 kHz synthesized from HFCLK (LFSYNT)">,
      ]>,
    ], "Copy of LFCLKSRC register, set when LFCLKSTART task was triggered">,
    Register<"LFCLKSRC", 0x518, 32, [
      Field<"SRC", 0, 2, ReadWrite, "Clock source", [
        Enum<"RC", 0, "32.768 kHz RC oscillator (LFRC)">,
        Enum<"Xtal", 1, "32.768 kHz crystal oscillator (LFXO)">,
        Enum<"Synth", 2, "32.768 kHz synthesized from HFCLK (LFSYNT)">,
      ]>,
      Field<"BYPASS", 16, 1, ReadWrite, "Enable or disable bypass of LFCLK crystal oscillator with external clock source", [
        Enum<"Disabled", 0, "Disable (use with Xtal or low-swing external source)">,
        Enum<"Enabled", 1, "Enable (use with rail-to-rail external source)">,
      ]>,
      Field<"EXTERNAL", 17, 1, ReadWrite, "Enable or disable external source for LFCLK", [
        Enum<"Disabled", 0, "Disable external source (use with Xtal)">,
        Enum<"Enabled", 1, "Enable use of external source instead of Xtal (SRC needs to be set to Xtal)">,
      ]>,
    ], "Clock source for the LFCLK">,
    Register<"HFXODEBOUNCE", 0x528, 32, [
      Field<"HFXODEBOUNCE", 0, 8, ReadWrite, "HFXO debounce time. Debounce time = HFXODEBOUNCE * 16 us.", [
        Enum<"Db256us", 16, "256 us debounce time. Recommended for TSX-3225, FA-20H and FA-128 crystals.">,
        Enum<"Db1024us", 64, "1024 us debounce time. Recommended for NX1612AA and NX1210AB crystals.">,
      ]>,
    ], "HFXO debounce time. The HFXO is started by triggering the TASKS_HFCLKSTART task.">,
    Register<"CTIV", 0x538, 32, [
      Field<"CTIV", 0, 7, ReadWrite, "Calibration timer interval in multiple of 0.25 seconds. Range: 0.25 seconds to 31.75 seconds.">,
    ], "Calibration timer interval">,
    Register<"TRACECONFIG", 0x55c, 32, [
      Field<"TRACEPORTSPEED", 0, 2, ReadWrite, "Speed of trace port clock. Note that the TRACECLK pin will output this clock divided by two.", [
        Enum<"32MHz", 0, "32 MHz trace port clock (TRACECLK = 16 MHz)">,
        Enum<"16MHz", 1, "16 MHz trace port clock (TRACECLK = 8 MHz)">,
        Enum<"8MHz", 2, "8 MHz trace port clock (TRACECLK = 4 MHz)">,
        Enum<"4MHz", 3, "4 MHz trace port clock (TRACECLK = 2 MHz)">,
      ]>,
      Field<"TRACEMUX", 16, 2, ReadWrite, "Pin multiplexing of trace signals. See pin assignment chapter for more details.", [
        Enum<"GPIO", 0, "No trace signals routed to pins. All pins can be used as regular GPIOs.">,
        Enum<"Serial", 1, "SWO trace signal routed to pin. Remaining pins can be used as regular GPIOs.">,
        Enum<"Parallel", 2, "All trace signals (TRACECLK and TRACEDATA[n]) routed to pins.">,
      ]>,
    ], "Clocking options for the trace port debug interface">,
    Register<"LFRCMODE", 0x5b4, 32, [
      Field<"MODE", 0, 1, ReadWrite, "Set LFRC mode", [
        Enum<"Normal", 0, "Normal mode">,
        Enum<"ULP", 1, "Ultra-low power mode (ULP)">,
      ]>,
      Field<"STATUS", 16, 1, ReadWrite, "Active LFRC mode. This field is read only.", [
        Enum<"Normal", 0, "Normal mode">,
        Enum<"ULP", 1, "Ultra-low power mode (ULP)">,
      ]>,
    ], "LFRC mode configuration">,
  ];
}

class CLOCKInstance<string Name, int Base> : PeripheralInstance<Name, Base, CLOCKPeripheral>;
def CLOCK : CLOCKInstance<"CLOCK", 0x40000000>;

#endif // _PERIPHERALS_CLOCK_TD
