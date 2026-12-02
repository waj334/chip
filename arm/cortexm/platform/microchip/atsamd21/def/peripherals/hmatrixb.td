#ifndef _PERIPHERALS_ATSAMD21_HMATRIXB_TD
#define _PERIPHERALS_ATSAMD21_HMATRIXB_TD

include "base.td"

def HMATRIXB_PRSPeripheral : PeripheralType<"PRS", ""> {
  let size = 8;
  let registers = [
    Register<"PRAS", 0x0, 32, [], "Priority A for Slave">,
    Register<"PRBS", 0x4, 32, [], "Priority B for Slave">,
  ];
}

def HMATRIXBPeripheral : PeripheralType<"HMATRIXB", "HSB Matrix"> {
  let subgroups = [
    PeripheralSubgroup<"PRS", 0x80, 16, HMATRIXB_PRSPeripheral, 8>,
  ];
  let registers = [
    RepeatingRegister<"SFR", 16, 0x110, 32, [
      Field<"SFR", 0, 32, ReadWrite, "Special Function Register">,
    ], "Special Function">,
  ];
}

def HMATRIXB : PeripheralInstance<"HMATRIXB", 0x41007000, HMATRIXBPeripheral>;

#endif // _PERIPHERALS_ATSAMD21_HMATRIXB_TD
