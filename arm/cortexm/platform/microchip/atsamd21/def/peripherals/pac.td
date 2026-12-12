#ifndef _PERIPHERALS_ATSAMD21_PAC_TD
#define _PERIPHERALS_ATSAMD21_PAC_TD

include "base.td"

def PACPeripheral : PeripheralType<"PAC", "Peripheral Access Controller"> {
  let registers = [
    Register<"WPCLR", 0x0, 32, [
      Field<"WP", 1, 31, ReadWriteOneToClear, "Write Protection Clear">,
    ], "Write Protection Clear">,
    Register<"WPSET", 0x4, 32, [
      Field<"WP", 1, 31, ReadWriteOneToSet, "Write Protection Set">,
    ], "Write Protection Set">,
  ];
}

def PAC0 : PeripheralInstance<"PAC0", 0x40000000, PACPeripheral>;
def PAC1 : PeripheralInstance<"PAC1", 0x41000000, PACPeripheral>;
def PAC2 : PeripheralInstance<"PAC2", 0x42000000, PACPeripheral>;
def PACGroup : PeripheralGroup<[ PAC0, PAC1, PAC2 ]>;

#endif // _PERIPHERALS_ATSAMD21_PAC_TD
