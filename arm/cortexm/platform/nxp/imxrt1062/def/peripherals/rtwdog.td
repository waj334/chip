#ifndef _PERIPHERALS_RTWDOG_TD
#define _PERIPHERALS_RTWDOG_TD

include "base.td"

def RTWDOGPeripheral : PeripheralType<"RTWDOG", "WDOG"> {
  let accessWidth = 32;
  let registers = [
    Register<"CS", 0x0, 32, [
      Field<"STOP", 0, 1, ReadWrite, "Stop Enable", [
        Enum<"STOP_0", 0, "Watchdog disabled in chip stop mode.">,
        Enum<"STOP_1", 1, "Watchdog enabled in chip stop mode.">,
      ]>,
      Field<"WAIT", 1, 1, ReadWrite, "Wait Enable", [
        Enum<"WAIT_0", 0, "Watchdog disabled in chip wait mode.">,
        Enum<"WAIT_1", 1, "Watchdog enabled in chip wait mode.">,
      ]>,
      Field<"DBG", 2, 1, ReadWrite, "Debug Enable", [
        Enum<"DBG_0", 0, "Watchdog disabled in chip debug mode.">,
        Enum<"DBG_1", 1, "Watchdog enabled in chip debug mode.">,
      ]>,
      Field<"TST", 3, 2, ReadWrite, "Watchdog Test", [
        Enum<"TST_0", 0, "Watchdog test mode disabled.">,
        Enum<"TST_1", 1, "Watchdog user mode enabled. (Watchdog test mode disabled.) After testing the watchdog, software should use this setting to indicate that the watchdog is functioning normally in user mode.">,
        Enum<"TST_2", 2, "Watchdog test mode enabled, only the low byte is used. CNT[CNTLOW] is compared with TOVAL[TOVALLOW].">,
        Enum<"TST_3", 3, "Watchdog test mode enabled, only the high byte is used. CNT[CNTHIGH] is compared with TOVAL[TOVALHIGH].">,
      ]>,
      Field<"UPDATE", 5, 1, ReadWrite, "Allow updates", [
        Enum<"UPDATE_0", 0, "Updates not allowed. After the initial configuration, the watchdog cannot be later modified without forcing a reset.">,
        Enum<"UPDATE_1", 1, "Updates allowed. Software can modify the watchdog configuration registers within 128 bus clocks after performing the unlock write sequence.">,
      ]>,
      Field<"INT", 6, 1, ReadWrite, "Watchdog Interrupt", [
        Enum<"INT_0", 0, "Watchdog interrupts are disabled. Watchdog resets are not delayed.">,
        Enum<"INT_1", 1, "Watchdog interrupts are enabled. Watchdog resets are delayed by 128 bus clocks from the interrupt vector fetch.">,
      ]>,
      Field<"EN", 7, 1, ReadWrite, "Watchdog Enable", [
        Enum<"EN_0", 0, "Watchdog disabled.">,
        Enum<"EN_1", 1, "Watchdog enabled.">,
      ]>,
      Field<"CLK", 8, 2, ReadWrite, "Watchdog Clock", [
        Enum<"CLK_0", 0, "Bus clock">,
        Enum<"CLK_1", 1, "LPO clock">,
        Enum<"CLK_2", 2, "INTCLK (internal clock)">,
        Enum<"CLK_3", 3, "ERCLK (external reference clock)">,
      ]>,
      Field<"RCS", 10, 1, Read, "Reconfiguration Success", [
        Enum<"RCS_0", 0, "Reconfiguring WDOG.">,
        Enum<"RCS_1", 1, "Reconfiguration is successful.">,
      ]>,
      Field<"ULK", 11, 1, Read, "Unlock status", [
        Enum<"ULK_0", 0, "WDOG is locked.">,
        Enum<"ULK_1", 1, "WDOG is unlocked.">,
      ]>,
      Field<"PRES", 12, 1, ReadWrite, "Watchdog prescaler", [
        Enum<"PRES_0", 0, "256 prescaler disabled.">,
        Enum<"PRES_1", 1, "256 prescaler enabled.">,
      ]>,
      Field<"CMD32EN", 13, 1, ReadWrite, "Enables or disables WDOG support for 32-bit (otherwise 16-bit or 8-bit) refresh/unlock command write words", [
        Enum<"CMD32EN_0", 0, "Disables support for 32-bit refresh/unlock command write words. Only 16-bit or 8-bit is supported.">,
        Enum<"CMD32EN_1", 1, "Enables support for 32-bit refresh/unlock command write words. 16-bit or 8-bit is NOT supported.">,
      ]>,
      Field<"FLG", 14, 1, ReadWriteOneToClear, "Watchdog Interrupt Flag", [
        Enum<"FLG_0", 0, "No interrupt occurred.">,
        Enum<"FLG_1", 1, "An interrupt occurred.">,
      ]>,
      Field<"WIN", 15, 1, ReadWrite, "Watchdog Window", [
        Enum<"WIN_0", 0, "Window mode disabled.">,
        Enum<"WIN_1", 1, "Window mode enabled.">,
      ]>,
    ], "Watchdog Control and Status Register">,
    Register<"CNT", 0x4, 32, [
      Field<"CNTLOW", 0, 8, ReadWrite, "Low byte of the Watchdog Counter">,
      Field<"CNTHIGH", 8, 8, ReadWrite, "High byte of the Watchdog Counter">,
    ], "Watchdog Counter Register">,
    Register<"TOVAL", 0x8, 32, [
      Field<"TOVALLOW", 0, 8, ReadWrite, "Low byte of the timeout value">,
      Field<"TOVALHIGH", 8, 8, ReadWrite, "High byte of the timeout value">,
    ], "Watchdog Timeout Value Register">,
    Register<"WIN", 0xc, 32, [
      Field<"WINLOW", 0, 8, ReadWrite, "Low byte of Watchdog Window">,
      Field<"WINHIGH", 8, 8, ReadWrite, "High byte of Watchdog Window">,
    ], "Watchdog Window Register">,
  ];
}

class RTWDOGInstance<string Name, int Base> : PeripheralInstance<Name, Base, RTWDOGPeripheral>;
def RTWDOG : RTWDOGInstance<"RTWDOG", 0x400bc000>;

#endif // _PERIPHERALS_RTWDOG_TD
