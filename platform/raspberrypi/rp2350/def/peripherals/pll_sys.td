#ifndef _PERIPHERALS_PLL_SYS_TD
#define _PERIPHERALS_PLL_SYS_TD

include "base.td"

def PLL_SYSPeripheral : PeripheralType<"PLL_SYS"> {
  let accessWidth = 32;
  let registers = [
    Register<"CS", 0x0, 32, [
      Field<"REFDIV", 0, 6, ReadWrite, "Divides the PLL input reference clock. Behaviour is undefined for div=0. PLL output will be unpredictable during refdiv changes, wait for lock=1 before using it.">,
      Field<"BYPASS", 8, 1, ReadWrite, "Passes the reference clock to the output instead of the divided VCO. The VCO continues to run so the user can switch between the reference clock and the divided VCO but the output will glitch when doing so.">,
      Field<"LOCK_N", 30, 1, ReadWriteOneToClear, "PLL is not locked Ideally this is cleared when PLL lock is seen and this should never normally be set">,
      Field<"LOCK", 31, 1, Read, "PLL is locked">,
    ], "Control and Status GENERAL CONSTRAINTS: Reference clock frequency min=5MHz, max=800MHz Feedback divider min=16, max=320 VCO frequency min=750MHz, max=1600MHz">,
    Register<"PWR", 0x4, 32, [
      Field<"PD", 0, 1, ReadWrite, "PLL powerdown To save power set high when PLL output not required.">,
      Field<"DSMPD", 2, 1, ReadWrite, "PLL DSM powerdown Nothing is achieved by setting this low.">,
      Field<"POSTDIVPD", 3, 1, ReadWrite, "PLL post divider powerdown To save power set high when PLL output not required or bypass=1.">,
      Field<"VCOPD", 5, 1, ReadWrite, "PLL VCO powerdown To save power set high when PLL output not required or bypass=1.">,
    ], "Controls the PLL power modes.">,
    Register<"FBDIV_INT", 0x8, 32, [
      Field<"FBDIV_INT", 0, 12, ReadWrite, "see ctrl reg description for constraints">,
    ], "Feedback divisor (note: this PLL does not support fractional division)">,
    Register<"PRIM", 0xc, 32, [
      Field<"POSTDIV2", 12, 3, ReadWrite, "divide by 1-7">,
      Field<"POSTDIV1", 16, 3, ReadWrite, "divide by 1-7">,
    ], "Controls the PLL post dividers for the primary output (note: this PLL does not have a secondary output) the primary output is driven from VCO divided by postdiv1*postdiv2">,
    Register<"INTR", 0x10, 32, [
      Field<"LOCK_N_STICKY", 0, 1, ReadWriteOneToClear>,
    ], "Raw Interrupts">,
    Register<"INTE", 0x14, 32, [
      Field<"LOCK_N_STICKY", 0, 1, ReadWrite>,
    ], "Interrupt Enable">,
    Register<"INTF", 0x18, 32, [
      Field<"LOCK_N_STICKY", 0, 1, ReadWrite>,
    ], "Interrupt Force">,
    Register<"INTS", 0x1c, 32, [
      Field<"LOCK_N_STICKY", 0, 1, Read>,
    ], "Interrupt status after masking & forcing">,
  ];
}

class PLL_SYSInstance<string Name, int Base> : PeripheralInstance<Name, Base, PLL_SYSPeripheral>;
def PLL_SYS : PLL_SYSInstance<"PLL_SYS", 0x40050000>;
def PLL_USB : PLL_SYSInstance<"PLL_USB", 0x40058000>;

#endif // _PERIPHERALS_PLL_SYS_TD
