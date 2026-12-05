#ifndef _PERIPHERALS_EPPB_TD
#define _PERIPHERALS_EPPB_TD

include "base.td"

def EPPBPeripheral : PeripheralType<"EPPB", "Cortex-M33 EPPB vendor register block for RP2350"> {
  let accessWidth = 32;
  let registers = [
    Register<"NMI_MASK0", 0x0, 32, [
      Field<"NMI_MASK0", 0, 32, ReadWrite>,
    ], "NMI mask for IRQs 0 through 31. This register is core-local, and is reset by a processor warm reset.">,
    Register<"NMI_MASK1", 0x4, 32, [
      Field<"NMI_MASK1", 0, 20, ReadWrite>,
    ], "NMI mask for IRQs 32 though 51. This register is core-local, and is reset by a processor warm reset.">,
    Register<"SLEEPCTRL", 0x8, 32, [
      Field<"LIGHT_SLEEP", 0, 1, ReadWrite, "By default, any processor sleep will deassert the system-level clock request. Reenabling the clocks incurs 5 cycles of additional latency on wakeup. Setting LIGHT_SLEEP to 1 keeps the clock request asserted during a normal sleep (Arm SCR.SLEEPDEEP = 0), for faster wakeup. Processor deep sleep (Arm SCR.SLEEPDEEP = 1) is not affected, and will always deassert the system-level clock request.">,
      Field<"WICENREQ", 1, 1, ReadWrite, "Request that the next processor deep sleep is a WIC sleep. After setting this bit, before sleeping, poll WICENACK to ensure the processor interrupt controller has acknowledged the change.">,
      Field<"WICENACK", 2, 1, Read, "Status signal from the processor's interrupt controller. Changes to WICENREQ are eventually reflected in WICENACK.">,
    ], "Nonstandard sleep control register">,
  ];
}

class EPPBInstance<string Name, int Base> : PeripheralInstance<Name, Base, EPPBPeripheral>;
def EPPB : EPPBInstance<"EPPB", 0xe0080000>;

#endif // _PERIPHERALS_EPPB_TD
