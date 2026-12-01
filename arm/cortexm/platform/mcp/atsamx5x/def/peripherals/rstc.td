#ifndef _PERIPHERALS_ATSAMX5X_RSTC_TD
#define _PERIPHERALS_ATSAMX5X_RSTC_TD

include "base.td"

def RSTCPeripheral : PeripheralType<"RSTC", "Reset Controller"> {
  let registers = [
    Register<"RCAUSE", 0x0, 8, [
      Field<"POR", 0, 1, ReadOnly, "Power On Reset">,
      Field<"BODCORE", 1, 1, ReadOnly, "Brown Out CORE Detector Reset">,
      Field<"BODVDD", 2, 1, ReadOnly, "Brown Out VDD Detector Reset">,
      Field<"NVM", 3, 1, ReadOnly, "NVM Reset">,
      Field<"EXT", 4, 1, ReadOnly, "External Reset">,
      Field<"WDT", 5, 1, ReadOnly, "Watchdog Reset">,
      Field<"SYST", 6, 1, ReadOnly, "System Reset Request">,
      Field<"BACKUP", 7, 1, ReadOnly, "Backup Reset">,
    ], "Reset Cause">,
    Register<"BKUPEXIT", 0x2, 8, [
      Field<"RTC", 1, 1, ReadOnly, "Real Timer Counter Interrupt">,
      Field<"BBPS", 2, 1, ReadOnly, "Battery Backup Power Switch">,
      Field<"HIB", 7, 1, ReadOnly, "Hibernate">,
    ], "Backup Exit Source">,
  ];
}

def RSTC : PeripheralInstance<"RSTC", 0x40000c00, RSTCPeripheral>;

#endif // _PERIPHERALS_ATSAMX5X_RSTC_TD
