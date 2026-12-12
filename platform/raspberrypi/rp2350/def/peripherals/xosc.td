#ifndef _PERIPHERALS_XOSC_TD
#define _PERIPHERALS_XOSC_TD

include "base.td"

def XOSCPeripheral : PeripheralType<"XOSC", "Controls the crystal oscillator"> {
  let accessWidth = 32;
  let registers = [
    Register<"CTRL", 0x0, 32, [
      Field<"FREQ_RANGE", 0, 12, ReadWrite, "The 12-bit code is intended to give some protection against accidental writes. An invalid setting will retain the previous value. The actual value being used can be read from STATUS_FREQ_RANGE", [
        Enum<"1_15MHZ", 2720>,
        Enum<"10_30MHZ", 2721>,
        Enum<"25_60MHZ", 2722>,
        Enum<"40_100MHZ", 2723>,
      ]>,
      Field<"ENABLE", 12, 12, ReadWrite, "On power-up this field is initialised to DISABLE and the chip runs from the ROSC. If the chip has subsequently been programmed to run from the XOSC then setting this field to DISABLE may lock-up the chip. If this is a concern then run the clk_ref from the ROSC and enable the clk_sys RESUS feature. The 12-bit code is intended to give some protection against accidental writes. An invalid setting will retain the previous value. The actual value being used can be read from STATUS_ENABLED", [
        Enum<"DISABLE", 3358>,
        Enum<"ENABLE", 4011>,
      ]>,
    ], "Crystal Oscillator Control">,
    Register<"STATUS", 0x4, 32, [
      Field<"FREQ_RANGE", 0, 2, Read, "The current frequency range setting", [
        Enum<"1_15MHZ", 0>,
        Enum<"10_30MHZ", 1>,
        Enum<"25_60MHZ", 2>,
        Enum<"40_100MHZ", 3>,
      ]>,
      Field<"ENABLED", 12, 1, Read, "Oscillator is enabled but not necessarily running and stable, resets to 0">,
      Field<"BADWRITE", 24, 1, ReadWriteOneToClear, "An invalid value has been written to CTRL_ENABLE or CTRL_FREQ_RANGE or DORMANT">,
      Field<"STABLE", 31, 1, Read, "Oscillator is running and stable">,
    ], "Crystal Oscillator Status">,
    Register<"DORMANT", 0x8, 32, [
      Field<"DORMANT", 0, 32, ReadWrite, "This is used to save power by pausing the XOSC On power-up this field is initialised to WAKE An invalid write will also select WAKE WARNING: stop the PLLs before selecting dormant mode WARNING: setup the irq before selecting dormant mode", [
        Enum<"DORMANT", 1668246881>,
        Enum<"WAKE", 2002873189>,
      ]>,
    ], "Crystal Oscillator pause control">,
    Register<"STARTUP", 0xc, 32, [
      Field<"DELAY", 0, 14, ReadWrite, "in multiples of 256*xtal_period. The reset value of 0xc4 corresponds to approx 50 000 cycles.">,
      Field<"X4", 20, 1, ReadWrite, "Multiplies the startup_delay by 4, just in case. The reset value is controlled by a mask-programmable tiecell and is provided in case we are booting from XOSC and the default startup delay is insufficient">,
    ], "Controls the startup delay">,
    Register<"COUNT", 0x10, 32, [
      Field<"COUNT", 0, 16, ReadWrite>,
    ], "A down counter running at the xosc frequency which counts to zero and stops. Can be used for short software pauses when setting up time sensitive hardware. To start the counter, write a non-zero value. Reads will return 1 while the count is running and 0 when it has finished. Minimum count value is 4. Count values <4 will be treated as count value =4. Note that synchronisation to the register clock domain costs 2 register clock cycles and the counter cannot compensate for that.">,
  ];
}

class XOSCInstance<string Name, int Base> : PeripheralInstance<Name, Base, XOSCPeripheral>;
def XOSC : XOSCInstance<"XOSC", 0x40048000>;

#endif // _PERIPHERALS_XOSC_TD
