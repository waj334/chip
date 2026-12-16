#ifndef _PERIPHERALS_WDOG1_TD
#define _PERIPHERALS_WDOG1_TD

include "base.td"

def WDOG1Peripheral : PeripheralType<"WDOG1", "WDOG"> {
  let accessWidth = 32;
  let registers = [
    Register<"WCR", 0x0, 16, [
      Field<"WDZST", 0, 1, ReadWrite, "WDZST", [
        Enum<"WDZST_0", 0, "Continue timer operation (Default).">,
        Enum<"WDZST_1", 1, "Suspend the watchdog timer.">,
      ]>,
      Field<"WDBG", 1, 1, ReadWrite, "WDBG", [
        Enum<"WDBG_0", 0, "Continue WDOG timer operation (Default).">,
        Enum<"WDBG_1", 1, "Suspend the watchdog timer.">,
      ]>,
      Field<"WDE", 2, 1, ReadWrite, "WDE", [
        Enum<"WDE_0", 0, "Disable the Watchdog (Default).">,
        Enum<"WDE_1", 1, "Enable the Watchdog.">,
      ]>,
      Field<"WDT", 3, 1, ReadWrite, "WDT", [
        Enum<"WDT_0", 0, "No effect on WDOG_B (Default).">,
        Enum<"WDT_1", 1, "Assert WDOG_B upon a Watchdog Time-out event.">,
      ]>,
      Field<"SRS", 4, 1, ReadWrite, "SRS", [
        Enum<"SRS_0", 0, "Assert system reset signal.">,
        Enum<"SRS_1", 1, "No effect on the system (Default).">,
      ]>,
      Field<"WDA", 5, 1, ReadWrite, "WDA", [
        Enum<"WDA_0", 0, "Assert WDOG_B output.">,
        Enum<"WDA_1", 1, "No effect on system (Default).">,
      ]>,
      Field<"SRE", 6, 1, ReadWrite, "software reset extension, an option way to generate software reset", [
        Enum<"SRE_0", 0, "using original way to generate software reset (default)">,
        Enum<"SRE_1", 1, "using new way to generate software reset.">,
      ]>,
      Field<"WDW", 7, 1, ReadWrite, "WDW", [
        Enum<"WDW_0", 0, "Continue WDOG timer operation (Default).">,
        Enum<"WDW_1", 1, "Suspend WDOG timer operation.">,
      ]>,
      Field<"WT", 8, 8, ReadWrite, "WT", [
        Enum<"WT_0", 0, "- 0.5 Seconds (Default).">,
        Enum<"WT_1", 1, "- 1.0 Seconds.">,
        Enum<"WT_2", 2, "- 1.5 Seconds.">,
        Enum<"WT_3", 3, "- 2.0 Seconds.">,
        Enum<"WT_255", 255, "- 128 Seconds.">,
      ]>,
    ], "Watchdog Control Register">,
    Register<"WSR", 0x2, 16, [
      Field<"WSR", 0, 16, ReadWrite, "WSR", [
        Enum<"WSR_21845", 21845, "Write to the Watchdog Service Register (WDOG_WSR).">,
        Enum<"WSR_43690", 43690, "Write to the Watchdog Service Register (WDOG_WSR).">,
      ]>,
    ], "Watchdog Service Register">,
    Register<"WRSR", 0x4, 16, [
      Field<"SFTW", 0, 1, Read, "SFTW", [
        Enum<"SFTW_0", 0, "Reset is not the result of a software reset.">,
        Enum<"SFTW_1", 1, "Reset is the result of a software reset.">,
      ]>,
      Field<"TOUT", 1, 1, Read, "TOUT", [
        Enum<"TOUT_0", 0, "Reset is not the result of a WDOG timeout.">,
        Enum<"TOUT_1", 1, "Reset is the result of a WDOG timeout.">,
      ]>,
      Field<"POR", 4, 1, Read, "POR", [
        Enum<"POR_0", 0, "Reset is not the result of a power on reset.">,
        Enum<"POR_1", 1, "Reset is the result of a power on reset.">,
      ]>,
    ], "Watchdog Reset Status Register">,
    Register<"WICR", 0x6, 16, [
      Field<"WICT", 0, 8, ReadWrite, "WICT", [
        Enum<"WICT_0", 0, "WICT[7:0] = Time duration between interrupt and time-out is 0 seconds.">,
        Enum<"WICT_1", 1, "WICT[7:0] = Time duration between interrupt and time-out is 0.5 seconds.">,
        Enum<"WICT_4", 4, "WICT[7:0] = Time duration between interrupt and time-out is 2 seconds (Default).">,
        Enum<"WICT_255", 255, "WICT[7:0] = Time duration between interrupt and time-out is 127.5 seconds.">,
      ]>,
      Field<"WTIS", 14, 1, ReadWriteOneToClear, "WTIS", [
        Enum<"WTIS_0", 0, "No interrupt has occurred (Default).">,
        Enum<"WTIS_1", 1, "Interrupt has occurred">,
      ]>,
      Field<"WIE", 15, 1, ReadWrite, "WIE", [
        Enum<"WIE_0", 0, "Disable Interrupt (Default).">,
        Enum<"WIE_1", 1, "Enable Interrupt.">,
      ]>,
    ], "Watchdog Interrupt Control Register">,
    Register<"WMCR", 0x8, 16, [
      Field<"PDE", 0, 1, ReadWrite, "PDE", [
        Enum<"PDE_0", 0, "Power Down Counter of WDOG is disabled.">,
        Enum<"PDE_1", 1, "Power Down Counter of WDOG is enabled (Default).">,
      ]>,
    ], "Watchdog Miscellaneous Control Register">,
  ];
}

class WDOG1Instance<string Name, int Base> : PeripheralInstance<Name, Base, WDOG1Peripheral>;
def WDOG1 : WDOG1Instance<"WDOG1", 0x400b8000>;
def WDOG2 : WDOG1Instance<"WDOG2", 0x400d0000>;

#endif // _PERIPHERALS_WDOG1_TD
