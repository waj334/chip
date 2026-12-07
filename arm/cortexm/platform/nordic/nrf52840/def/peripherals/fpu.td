#ifndef _PERIPHERALS_FPU_TD
#define _PERIPHERALS_FPU_TD

include "base.td"

def FPUPeripheral : PeripheralType<"FPU", "FPU"> {
  let accessWidth = 32;
  let registers = [
    Register<"UNUSED", 0x0, 32, [
    ], "Unused.">,
  ];
}

class FPUInstance<string Name, int Base> : PeripheralInstance<Name, Base, FPUPeripheral>;
def FPU : FPUInstance<"FPU", 0x40026000>;

#endif // _PERIPHERALS_FPU_TD
