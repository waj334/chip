#ifndef _PERIPHERALS_IO_MUX_TD
#define _PERIPHERALS_IO_MUX_TD

include "base.td"

def IO_MUXPeripheral : PeripheralType<"IO_MUX", "Input/Output Multiplexer"> {
  let accessWidth = 32;
  let registers = [
    Register<"PIN_CTRL", 0x0, 32, [
      Field<"CLK_OUT1", 0, 4, ReadWrite, "If you want to output clock for I2S to CLK_OUT_out1, set this register to 0x0. CLK_OUT_out1 can be found in peripheral output signals.">,
      Field<"CLK_OUT2", 4, 4, ReadWrite, "If you want to output clock for I2S to CLK_OUT_out2, set this register to 0x0. CLK_OUT_out2 can be found in peripheral output signals.">,
      Field<"CLK_OUT3", 8, 4, ReadWrite, "If you want to output clock for I2S to CLK_OUT_out3, set this register to 0x0. CLK_OUT_out3 can be found in peripheral output signals.">,
    ], "Clock Output Configuration Register">,
    RepeatingRegister<"GPIO", 22, 0x4, 32, [
      Field<"MCU_OE", 0, 1, ReadWrite, "Output enable of the pad in sleep mode. 1: output enabled; 0: output disabled.">,
      Field<"SLP_SEL", 1, 1, ReadWrite, "Sleep mode selection of this pad. Set to 1 to put the pad in pad mode.">,
      Field<"MCU_WPD", 2, 1, ReadWrite, "Pull-down enable of the pad in sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.">,
      Field<"MCU_WPU", 3, 1, ReadWrite, "Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.">,
      Field<"MCU_IE", 4, 1, ReadWrite, "Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.">,
      Field<"FUN_WPD", 7, 1, ReadWrite, "Pull-down enable of the pad. 1: internal pull-down enabled; 0: internal pull-down disabled.">,
      Field<"FUN_WPU", 8, 1, ReadWrite, "Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled.">,
      Field<"FUN_IE", 9, 1, ReadWrite, "Input enable of the pad. 1: input enabled; 0: input disabled.">,
      Field<"FUN_DRV", 10, 2, ReadWrite, "Select the drive strength of the pad. 0: ~5 mA; 1: ~10mA; 2: ~20mA; 3: ~40mA.">,
      Field<"MCU_SEL", 12, 3, ReadWrite, "Select IO MUX function for this signal. 0: Select Function 1; 1: Select Function 2; etc.">,
      Field<"FILTER_EN", 15, 1, ReadWrite, "Enable filter for pin input signals. 1: Filter enabled; 2: Filter disabled.">,
    ], "IO MUX Configure Register for pad XTAL_32K_P">,
    Register<"DATE", 0xfc, 32, [
      Field<"REG_DATE", 0, 28, ReadWrite, "Version control register">,
    ], "IO MUX Version Control Register">,
  ];
}

class IO_MUXInstance<string Name, int Base> : PeripheralInstance<Name, Base, IO_MUXPeripheral>;
def IO_MUX : IO_MUXInstance<"IO_MUX", 0x60009000>;

#endif // _PERIPHERALS_IO_MUX_TD
