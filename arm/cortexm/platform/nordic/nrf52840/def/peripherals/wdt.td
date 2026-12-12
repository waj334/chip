#ifndef _PERIPHERALS_WDT_TD
#define _PERIPHERALS_WDT_TD

include "base.td"

def WDTPeripheral : PeripheralType<"WDT", "Watchdog Timer"> {
  let accessWidth = 32;
  let registers = [
    Register<"TASKS_START", 0x0, 32, [
      Field<"TASKS_START", 0, 1, Write, "Start the watchdog", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Start the watchdog">,
    Register<"EVENTS_TIMEOUT", 0x100, 32, [
      Field<"EVENTS_TIMEOUT", 0, 1, ReadWrite, "Watchdog timeout", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Watchdog timeout">,
    Register<"INTENSET", 0x304, 32, [
      Field<"TIMEOUT", 0, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event TIMEOUT", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
    ], "Enable interrupt">,
    Register<"INTENCLR", 0x308, 32, [
      Field<"TIMEOUT", 0, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event TIMEOUT", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
    ], "Disable interrupt">,
    Register<"RUNSTATUS", 0x400, 32, [
      Field<"RUNSTATUS", 0, 1, Read, "Indicates whether or not the watchdog is running", [
        Enum<"NotRunning", 0, "Watchdog not running">,
        Enum<"Running", 1, "Watchdog is running">,
      ]>,
    ], "Run status">,
    Register<"REQSTATUS", 0x404, 32, [
      Field<"RR0", 0, 1, Read, "Request status for RR[0] register", [
        Enum<"DisabledOrRequested", 0, "RR[0] register is not enabled, or are already requesting reload">,
        Enum<"EnabledAndUnrequested", 1, "RR[0] register is enabled, and are not yet requesting reload">,
      ]>,
      Field<"RR1", 1, 1, Read, "Request status for RR[1] register", [
        Enum<"DisabledOrRequested", 0, "RR[1] register is not enabled, or are already requesting reload">,
        Enum<"EnabledAndUnrequested", 1, "RR[1] register is enabled, and are not yet requesting reload">,
      ]>,
      Field<"RR2", 2, 1, Read, "Request status for RR[2] register", [
        Enum<"DisabledOrRequested", 0, "RR[2] register is not enabled, or are already requesting reload">,
        Enum<"EnabledAndUnrequested", 1, "RR[2] register is enabled, and are not yet requesting reload">,
      ]>,
      Field<"RR3", 3, 1, Read, "Request status for RR[3] register", [
        Enum<"DisabledOrRequested", 0, "RR[3] register is not enabled, or are already requesting reload">,
        Enum<"EnabledAndUnrequested", 1, "RR[3] register is enabled, and are not yet requesting reload">,
      ]>,
      Field<"RR4", 4, 1, Read, "Request status for RR[4] register", [
        Enum<"DisabledOrRequested", 0, "RR[4] register is not enabled, or are already requesting reload">,
        Enum<"EnabledAndUnrequested", 1, "RR[4] register is enabled, and are not yet requesting reload">,
      ]>,
      Field<"RR5", 5, 1, Read, "Request status for RR[5] register", [
        Enum<"DisabledOrRequested", 0, "RR[5] register is not enabled, or are already requesting reload">,
        Enum<"EnabledAndUnrequested", 1, "RR[5] register is enabled, and are not yet requesting reload">,
      ]>,
      Field<"RR6", 6, 1, Read, "Request status for RR[6] register", [
        Enum<"DisabledOrRequested", 0, "RR[6] register is not enabled, or are already requesting reload">,
        Enum<"EnabledAndUnrequested", 1, "RR[6] register is enabled, and are not yet requesting reload">,
      ]>,
      Field<"RR7", 7, 1, Read, "Request status for RR[7] register", [
        Enum<"DisabledOrRequested", 0, "RR[7] register is not enabled, or are already requesting reload">,
        Enum<"EnabledAndUnrequested", 1, "RR[7] register is enabled, and are not yet requesting reload">,
      ]>,
    ], "Request status">,
    Register<"CRV", 0x504, 32, [
      Field<"CRV", 0, 32, ReadWrite, "Counter reload value in number of cycles of the 32.768 kHz clock">,
    ], "Counter reload value">,
    Register<"RREN", 0x508, 32, [
      Field<"RR0", 0, 1, ReadWrite, "Enable or disable RR[0] register", [
        Enum<"Disabled", 0, "Disable RR[0] register">,
        Enum<"Enabled", 1, "Enable RR[0] register">,
      ]>,
      Field<"RR1", 1, 1, ReadWrite, "Enable or disable RR[1] register", [
        Enum<"Disabled", 0, "Disable RR[1] register">,
        Enum<"Enabled", 1, "Enable RR[1] register">,
      ]>,
      Field<"RR2", 2, 1, ReadWrite, "Enable or disable RR[2] register", [
        Enum<"Disabled", 0, "Disable RR[2] register">,
        Enum<"Enabled", 1, "Enable RR[2] register">,
      ]>,
      Field<"RR3", 3, 1, ReadWrite, "Enable or disable RR[3] register", [
        Enum<"Disabled", 0, "Disable RR[3] register">,
        Enum<"Enabled", 1, "Enable RR[3] register">,
      ]>,
      Field<"RR4", 4, 1, ReadWrite, "Enable or disable RR[4] register", [
        Enum<"Disabled", 0, "Disable RR[4] register">,
        Enum<"Enabled", 1, "Enable RR[4] register">,
      ]>,
      Field<"RR5", 5, 1, ReadWrite, "Enable or disable RR[5] register", [
        Enum<"Disabled", 0, "Disable RR[5] register">,
        Enum<"Enabled", 1, "Enable RR[5] register">,
      ]>,
      Field<"RR6", 6, 1, ReadWrite, "Enable or disable RR[6] register", [
        Enum<"Disabled", 0, "Disable RR[6] register">,
        Enum<"Enabled", 1, "Enable RR[6] register">,
      ]>,
      Field<"RR7", 7, 1, ReadWrite, "Enable or disable RR[7] register", [
        Enum<"Disabled", 0, "Disable RR[7] register">,
        Enum<"Enabled", 1, "Enable RR[7] register">,
      ]>,
    ], "Enable register for reload request registers">,
    Register<"CONFIG", 0x50c, 32, [
      Field<"SLEEP", 0, 1, ReadWrite, "Configure the watchdog to either be paused, or kept running, while the CPU is sleeping", [
        Enum<"Pause", 0, "Pause watchdog while the CPU is sleeping">,
        Enum<"Run", 1, "Keep the watchdog running while the CPU is sleeping">,
      ]>,
      Field<"HALT", 3, 1, ReadWrite, "Configure the watchdog to either be paused, or kept running, while the CPU is halted by the debugger", [
        Enum<"Pause", 0, "Pause watchdog while the CPU is halted by the debugger">,
        Enum<"Run", 1, "Keep the watchdog running while the CPU is halted by the debugger">,
      ]>,
    ], "Configuration register">,
    RepeatingRegister<"RR", 8, 0x600, 32, [
      Field<"RR", 0, 32, Write, "Reload request register", [
        Enum<"Reload", 1850885685, "Value to request a reload of the watchdog timer">,
      ]>,
    ], "Description collection: Reload request n">,
  ];
}

class WDTInstance<string Name, int Base> : PeripheralInstance<Name, Base, WDTPeripheral>;
def WDT : WDTInstance<"WDT", 0x40010000>;

#endif // _PERIPHERALS_WDT_TD
