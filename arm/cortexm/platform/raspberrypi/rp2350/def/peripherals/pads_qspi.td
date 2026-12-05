#ifndef _PERIPHERALS_PADS_QSPI_TD
#define _PERIPHERALS_PADS_QSPI_TD

include "base.td"

def PADS_QSPIPeripheral : PeripheralType<"PADS_QSPI"> {
  let accessWidth = 32;
  let registers = [
    Register<"VOLTAGE_SELECT", 0x0, 32, [
      Field<"VOLTAGE_SELECT", 0, 1, ReadWrite, "", [
        Enum<"3v3", 0, "Set voltage to 3.3V (DVDD >= 2V5)">,
        Enum<"1v8", 1, "Set voltage to 1.8V (DVDD <= 1V8)">,
      ]>,
    ], "Voltage select. Per bank control">,
    Register<"GPIO_QSPI_SCLK", 0x4, 32, [
      Field<"SLEWFAST", 0, 1, ReadWrite, "Slew rate control. 1 = Fast, 0 = Slow">,
      Field<"SCHMITT", 1, 1, ReadWrite, "Enable schmitt trigger">,
      Field<"PDE", 2, 1, ReadWrite, "Pull down enable">,
      Field<"PUE", 3, 1, ReadWrite, "Pull up enable">,
      Field<"DRIVE", 4, 2, ReadWrite, "Drive strength.", [
        Enum<"2mA", 0>,
        Enum<"4mA", 1>,
        Enum<"8mA", 2>,
        Enum<"12mA", 3>,
      ]>,
      Field<"IE", 6, 1, ReadWrite, "Input enable">,
      Field<"OD", 7, 1, ReadWrite, "Output disable. Has priority over output enable from peripherals">,
      Field<"ISO", 8, 1, ReadWrite, "Pad isolation control. Remove this once the pad is configured by software.">,
    ], "">,
    Register<"GPIO_QSPI_SD0", 0x8, 32, [
      Field<"SLEWFAST", 0, 1, ReadWrite, "Slew rate control. 1 = Fast, 0 = Slow">,
      Field<"SCHMITT", 1, 1, ReadWrite, "Enable schmitt trigger">,
      Field<"PDE", 2, 1, ReadWrite, "Pull down enable">,
      Field<"PUE", 3, 1, ReadWrite, "Pull up enable">,
      Field<"DRIVE", 4, 2, ReadWrite, "Drive strength.", [
        Enum<"2mA", 0>,
        Enum<"4mA", 1>,
        Enum<"8mA", 2>,
        Enum<"12mA", 3>,
      ]>,
      Field<"IE", 6, 1, ReadWrite, "Input enable">,
      Field<"OD", 7, 1, ReadWrite, "Output disable. Has priority over output enable from peripherals">,
      Field<"ISO", 8, 1, ReadWrite, "Pad isolation control. Remove this once the pad is configured by software.">,
    ], "">,
    Register<"GPIO_QSPI_SD1", 0xc, 32, [
      Field<"SLEWFAST", 0, 1, ReadWrite, "Slew rate control. 1 = Fast, 0 = Slow">,
      Field<"SCHMITT", 1, 1, ReadWrite, "Enable schmitt trigger">,
      Field<"PDE", 2, 1, ReadWrite, "Pull down enable">,
      Field<"PUE", 3, 1, ReadWrite, "Pull up enable">,
      Field<"DRIVE", 4, 2, ReadWrite, "Drive strength.", [
        Enum<"2mA", 0>,
        Enum<"4mA", 1>,
        Enum<"8mA", 2>,
        Enum<"12mA", 3>,
      ]>,
      Field<"IE", 6, 1, ReadWrite, "Input enable">,
      Field<"OD", 7, 1, ReadWrite, "Output disable. Has priority over output enable from peripherals">,
      Field<"ISO", 8, 1, ReadWrite, "Pad isolation control. Remove this once the pad is configured by software.">,
    ], "">,
    Register<"GPIO_QSPI_SD2", 0x10, 32, [
      Field<"SLEWFAST", 0, 1, ReadWrite, "Slew rate control. 1 = Fast, 0 = Slow">,
      Field<"SCHMITT", 1, 1, ReadWrite, "Enable schmitt trigger">,
      Field<"PDE", 2, 1, ReadWrite, "Pull down enable">,
      Field<"PUE", 3, 1, ReadWrite, "Pull up enable">,
      Field<"DRIVE", 4, 2, ReadWrite, "Drive strength.", [
        Enum<"2mA", 0>,
        Enum<"4mA", 1>,
        Enum<"8mA", 2>,
        Enum<"12mA", 3>,
      ]>,
      Field<"IE", 6, 1, ReadWrite, "Input enable">,
      Field<"OD", 7, 1, ReadWrite, "Output disable. Has priority over output enable from peripherals">,
      Field<"ISO", 8, 1, ReadWrite, "Pad isolation control. Remove this once the pad is configured by software.">,
    ], "">,
    Register<"GPIO_QSPI_SD3", 0x14, 32, [
      Field<"SLEWFAST", 0, 1, ReadWrite, "Slew rate control. 1 = Fast, 0 = Slow">,
      Field<"SCHMITT", 1, 1, ReadWrite, "Enable schmitt trigger">,
      Field<"PDE", 2, 1, ReadWrite, "Pull down enable">,
      Field<"PUE", 3, 1, ReadWrite, "Pull up enable">,
      Field<"DRIVE", 4, 2, ReadWrite, "Drive strength.", [
        Enum<"2mA", 0>,
        Enum<"4mA", 1>,
        Enum<"8mA", 2>,
        Enum<"12mA", 3>,
      ]>,
      Field<"IE", 6, 1, ReadWrite, "Input enable">,
      Field<"OD", 7, 1, ReadWrite, "Output disable. Has priority over output enable from peripherals">,
      Field<"ISO", 8, 1, ReadWrite, "Pad isolation control. Remove this once the pad is configured by software.">,
    ], "">,
    Register<"GPIO_QSPI_SS", 0x18, 32, [
      Field<"SLEWFAST", 0, 1, ReadWrite, "Slew rate control. 1 = Fast, 0 = Slow">,
      Field<"SCHMITT", 1, 1, ReadWrite, "Enable schmitt trigger">,
      Field<"PDE", 2, 1, ReadWrite, "Pull down enable">,
      Field<"PUE", 3, 1, ReadWrite, "Pull up enable">,
      Field<"DRIVE", 4, 2, ReadWrite, "Drive strength.", [
        Enum<"2mA", 0>,
        Enum<"4mA", 1>,
        Enum<"8mA", 2>,
        Enum<"12mA", 3>,
      ]>,
      Field<"IE", 6, 1, ReadWrite, "Input enable">,
      Field<"OD", 7, 1, ReadWrite, "Output disable. Has priority over output enable from peripherals">,
      Field<"ISO", 8, 1, ReadWrite, "Pad isolation control. Remove this once the pad is configured by software.">,
    ], "">,
  ];
}

class PADS_QSPIInstance<string Name, int Base> : PeripheralInstance<Name, Base, PADS_QSPIPeripheral>;
def PADS_QSPI : PADS_QSPIInstance<"PADS_QSPI", 0x40040000>;

#endif // _PERIPHERALS_PADS_QSPI_TD
