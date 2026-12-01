#ifndef _PERIPHERALS_ATSAMX5X_HMATRIXB_TD
#define _PERIPHERALS_ATSAMX5X_HMATRIXB_TD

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
  ];
}

def HMATRIXB : PeripheralInstance<"HMATRIXB", 0x4100c000, HMATRIXBPeripheral>;

#endif // _PERIPHERALS_ATSAMX5X_HMATRIXB_TD
