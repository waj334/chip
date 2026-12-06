#ifndef _PERIPHERALS_GPIO_TD
#define _PERIPHERALS_GPIO_TD

include "base.td"

def GPIOPeripheral : PeripheralType<"GPIO", "General Purpose Input/Output"> {
  let accessWidth = 32;
  let registers = [
    Register<"BT_SELECT", 0x0, 32, [
      Field<"BT_SEL", 0, 32, ReadWrite, "GPIO bit select register">,
    ], "GPIO bit select register">,
    Register<"OUT", 0x4, 32, [
      Field<"DATA_ORIG", 0, 26, ReadWrite, "GPIO output register for GPIO0-25">,
    ], "GPIO output register">,
    Register<"OUT_W1TS", 0x8, 32, [
      Field<"OUT_W1TS", 0, 26, Write, "GPIO output set register for GPIO0-25">,
    ], "GPIO output set register">,
    Register<"OUT_W1TC", 0xc, 32, [
      Field<"OUT_W1TC", 0, 26, Write, "GPIO output clear register for GPIO0-25">,
    ], "GPIO output clear register">,
    Register<"SDIO_SELECT", 0x1c, 32, [
      Field<"SDIO_SEL", 0, 8, ReadWrite, "GPIO sdio select register">,
    ], "GPIO sdio select register">,
    Register<"ENABLE", 0x20, 32, [
      Field<"DATA", 0, 26, ReadWrite, "GPIO output enable register for GPIO0-25">,
    ], "GPIO output enable register">,
    Register<"ENABLE_W1TS", 0x24, 32, [
      Field<"ENABLE_W1TS", 0, 26, Write, "GPIO output enable set register for GPIO0-25">,
    ], "GPIO output enable set register">,
    Register<"ENABLE_W1TC", 0x28, 32, [
      Field<"ENABLE_W1TC", 0, 26, Write, "GPIO output enable clear register for GPIO0-25">,
    ], "GPIO output enable clear register">,
    Register<"STRAP", 0x38, 32, [
      Field<"STRAPPING", 0, 16, Read, "pad strapping register">,
    ], "pad strapping register">,
    Register<"IN", 0x3c, 32, [
      Field<"DATA_NEXT", 0, 26, Read, "GPIO input register for GPIO0-25">,
    ], "GPIO input register">,
    Register<"STATUS", 0x44, 32, [
      Field<"INTERRUPT", 0, 26, ReadWrite, "GPIO interrupt status register for GPIO0-25">,
    ], "GPIO interrupt status register">,
    Register<"STATUS_W1TS", 0x48, 32, [
      Field<"STATUS_W1TS", 0, 26, Write, "GPIO interrupt status set register for GPIO0-25">,
    ], "GPIO interrupt status set register">,
    Register<"STATUS_W1TC", 0x4c, 32, [
      Field<"STATUS_W1TC", 0, 26, Write, "GPIO interrupt status clear register for GPIO0-25">,
    ], "GPIO interrupt status clear register">,
    Register<"PCPU_INT", 0x5c, 32, [
      Field<"PROCPU_INT", 0, 26, Read, "GPIO PRO_CPU interrupt status register for GPIO0-25">,
    ], "GPIO PRO_CPU interrupt status register">,
    Register<"PCPU_NMI_INT", 0x60, 32, [
      Field<"PROCPU_NMI_INT", 0, 26, Read, "GPIO PRO_CPU(not shielded) interrupt status register for GPIO0-25">,
    ], "GPIO PRO_CPU(not shielded) interrupt status register">,
    Register<"CPUSDIO_INT", 0x64, 32, [
      Field<"SDIO_INT", 0, 26, Read, "GPIO CPUSDIO interrupt status register for GPIO0-25">,
    ], "GPIO CPUSDIO interrupt status register">,
    RepeatingRegister<"PIN", 26, 0x74, 32, [
      Field<"SYNC2_BYPASS", 0, 2, ReadWrite, "set GPIO input_sync2 signal mode. 0:disable. 1:trigger at negedge. 2or3:trigger at posedge.">,
      Field<"PAD_DRIVER", 2, 1, ReadWrite, "set this bit to select pad driver. 1:open-drain. 0:normal.">,
      Field<"SYNC1_BYPASS", 3, 2, ReadWrite, "set GPIO input_sync1 signal mode. 0:disable. 1:trigger at negedge. 2or3:trigger at posedge.">,
      Field<"INT_TYPE", 7, 3, ReadWrite, "set this value to choose interrupt mode. 0:disable GPIO interrupt. 1:trigger at posedge. 2:trigger at negedge. 3:trigger at any edge. 4:valid at low level. 5:valid at high level">,
      Field<"WAKEUP_ENABLE", 10, 1, ReadWrite, "set this bit to enable GPIO wakeup.(can only wakeup CPU from Light-sleep Mode)">,
      Field<"CONFIG", 11, 2, ReadWrite, "reserved">,
      Field<"INT_ENA", 13, 5, ReadWrite, "set bit 13 to enable CPU interrupt. set bit 14 to enable CPU(not shielded) interrupt.">,
    ], "GPIO pin configuration register">,
    Register<"STATUS_NEXT", 0x14c, 32, [
      Field<"STATUS_INTERRUPT_NEXT", 0, 26, Read, "GPIO interrupt source register for GPIO0-25">,
    ], "GPIO interrupt source register">,
    RepeatingRegister<"FUNC_IN_SEL_CFG", 128, 0x154, 32, [
      Field<"IN_SEL", 0, 5, ReadWrite, "set this value: s=0-53: connect GPIO[s] to this port. s=0x38: set this port always high level. s=0x3C: set this port always low level.">,
      Field<"IN_INV_SEL", 5, 1, ReadWrite, "set this bit to invert input signal. 1:invert. 0:not invert.">,
      Field<"SEL", 6, 1, ReadWrite, "set this bit to bypass GPIO. 1:do not bypass GPIO. 0:bypass GPIO.">,
    ], "GPIO input function configuration register">,
    RepeatingRegister<"FUNC_OUT_SEL_CFG", 26, 0x554, 32, [
      Field<"OUT_SEL", 0, 8, ReadWrite, "The value of the bits: 0<=s<=256. Set the value to select output signal. s=0-255: output of GPIO[n] equals input of peripheral[s]. s=256: output of GPIO[n] equals GPIO_OUT_REG[n].">,
      Field<"INV_SEL", 8, 1, ReadWrite, "set this bit to invert output signal.1:invert.0:not invert.">,
      Field<"OEN_SEL", 9, 1, ReadWrite, "set this bit to select output enable signal.1:use GPIO_ENABLE_REG[n] as output enable signal.0:use peripheral output enable signal.">,
      Field<"OEN_INV_SEL", 10, 1, ReadWrite, "set this bit to invert output enable signal.1:invert.0:not invert.">,
    ], "GPIO output function select register">,
    Register<"CLOCK_GATE", 0x62c, 32, [
      Field<"CLK_EN", 0, 1, ReadWrite, "set this bit to enable GPIO clock gate">,
    ], "GPIO clock gate register">,
    Register<"REG_DATE", 0x6fc, 32, [
      Field<"REG_DATE", 0, 28, ReadWrite, "version register">,
    ], "GPIO version register">,
  ];
}

class GPIOInstance<string Name, int Base> : PeripheralInstance<Name, Base, GPIOPeripheral>;
def GPIO : GPIOInstance<"GPIO", 0x60004000>;

#endif // _PERIPHERALS_GPIO_TD
