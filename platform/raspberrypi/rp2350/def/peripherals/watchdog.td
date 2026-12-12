#ifndef _PERIPHERALS_WATCHDOG_TD
#define _PERIPHERALS_WATCHDOG_TD

include "base.td"

def WATCHDOGPeripheral : PeripheralType<"WATCHDOG"> {
  let accessWidth = 32;
  let registers = [
    Register<"CTRL", 0x0, 32, [
      Field<"TIME", 0, 24, Read, "Indicates the time in usec before a watchdog reset will be triggered">,
      Field<"PAUSE_JTAG", 24, 1, ReadWrite, "Pause the watchdog timer when JTAG is accessing the bus fabric">,
      Field<"PAUSE_DBG0", 25, 1, ReadWrite, "Pause the watchdog timer when processor 0 is in debug mode">,
      Field<"PAUSE_DBG1", 26, 1, ReadWrite, "Pause the watchdog timer when processor 1 is in debug mode">,
      Field<"ENABLE", 30, 1, ReadWrite, "When not enabled the watchdog timer is paused">,
      Field<"TRIGGER", 31, 1, ReadWriteOneToSet, "Trigger a watchdog reset">,
    ], "Watchdog control The rst_wdsel register determines which subsystems are reset when the watchdog is triggered. The watchdog can be triggered in software.">,
    Register<"LOAD", 0x4, 32, [
      Field<"LOAD", 0, 24, Write>,
    ], "Load the watchdog timer. The maximum setting is 0xffffff which corresponds to approximately 16 seconds.">,
    Register<"REASON", 0x8, 32, [
      Field<"TIMER", 0, 1, Read>,
      Field<"FORCE", 1, 1, Read>,
    ], "Logs the reason for the last reset. Both bits are zero for the case of a hardware reset. Additionally, as of RP2350, a debugger warm reset of either core (SYSRESETREQ or hartreset) will also clear the watchdog reason register, so that software loaded under the debugger following a watchdog timeout will not continue to see the timeout condition.">,
    Register<"SCRATCH0", 0xc, 32, [
      Field<"SCRATCH0", 0, 32, ReadWrite>,
    ], "Scratch register. Information persists through soft reset of the chip.">,
    Register<"SCRATCH1", 0x10, 32, [
      Field<"SCRATCH1", 0, 32, ReadWrite>,
    ], "Scratch register. Information persists through soft reset of the chip.">,
    Register<"SCRATCH2", 0x14, 32, [
      Field<"SCRATCH2", 0, 32, ReadWrite>,
    ], "Scratch register. Information persists through soft reset of the chip.">,
    Register<"SCRATCH3", 0x18, 32, [
      Field<"SCRATCH3", 0, 32, ReadWrite>,
    ], "Scratch register. Information persists through soft reset of the chip.">,
    Register<"SCRATCH4", 0x1c, 32, [
      Field<"SCRATCH4", 0, 32, ReadWrite>,
    ], "Scratch register. Information persists through soft reset of the chip.">,
    Register<"SCRATCH5", 0x20, 32, [
      Field<"SCRATCH5", 0, 32, ReadWrite>,
    ], "Scratch register. Information persists through soft reset of the chip.">,
    Register<"SCRATCH6", 0x24, 32, [
      Field<"SCRATCH6", 0, 32, ReadWrite>,
    ], "Scratch register. Information persists through soft reset of the chip.">,
    Register<"SCRATCH7", 0x28, 32, [
      Field<"SCRATCH7", 0, 32, ReadWrite>,
    ], "Scratch register. Information persists through soft reset of the chip.">,
  ];
}

class WATCHDOGInstance<string Name, int Base> : PeripheralInstance<Name, Base, WATCHDOGPeripheral>;
def WATCHDOG : WATCHDOGInstance<"WATCHDOG", 0x400d8000>;

#endif // _PERIPHERALS_WATCHDOG_TD
