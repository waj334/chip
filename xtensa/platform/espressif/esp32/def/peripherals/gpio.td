#ifndef _PERIPHERALS_GPIO_TD
#define _PERIPHERALS_GPIO_TD

include "base.td"

def GPIOPeripheral : PeripheralType<"GPIO", "General Purpose Input/Output"> {
  let accessWidth = 32;
  let registers = [
    Register<"BT_SELECT", 0x0, 32, [
      Field<"BT_SEL", 0, 32, ReadWrite, "NA">,
    ], "">,
    Register<"OUT", 0x4, 32, [
      Field<"DATA", 0, 32, ReadWrite, "GPIO0~31 output value">,
    ], "">,
    Register<"OUT_W1TS", 0x8, 32, [
      Field<"OUT_DATA_W1TS", 0, 32, ReadWrite, "GPIO0~31 output value write 1 to set">,
    ], "">,
    Register<"OUT_W1TC", 0xc, 32, [
      Field<"OUT_DATA_W1TC", 0, 32, ReadWrite, "GPIO0~31 output value write 1 to clear">,
    ], "">,
    Register<"OUT1", 0x10, 32, [
      Field<"DATA", 0, 8, ReadWrite, "GPIO32~39 output value">,
    ], "">,
    Register<"OUT1_W1TS", 0x14, 32, [
      Field<"OUT1_DATA_W1TS", 0, 8, ReadWrite, "GPIO32~39 output value write 1 to set">,
    ], "">,
    Register<"OUT1_W1TC", 0x18, 32, [
      Field<"OUT1_DATA_W1TC", 0, 8, ReadWrite, "GPIO32~39 output value write 1 to clear">,
    ], "">,
    Register<"SDIO_SELECT", 0x1c, 32, [
      Field<"SDIO_SEL", 0, 8, ReadWrite, "SDIO PADS on/off control from outside">,
    ], "">,
    Register<"ENABLE", 0x20, 32, [
      Field<"DATA", 0, 32, ReadWrite, "GPIO0~31 output enable">,
    ], "">,
    Register<"ENABLE_W1TS", 0x24, 32, [
      Field<"ENABLE_DATA_W1TS", 0, 32, ReadWrite, "GPIO0~31 output enable write 1 to set">,
    ], "">,
    Register<"ENABLE_W1TC", 0x28, 32, [
      Field<"ENABLE_DATA_W1TC", 0, 32, ReadWrite, "GPIO0~31 output enable write 1 to clear">,
    ], "">,
    Register<"ENABLE1", 0x2c, 32, [
      Field<"DATA", 0, 8, ReadWrite, "GPIO32~39 output enable">,
    ], "">,
    Register<"ENABLE1_W1TS", 0x30, 32, [
      Field<"ENABLE1_DATA_W1TS", 0, 8, ReadWrite, "GPIO32~39 output enable write 1 to set">,
    ], "">,
    Register<"ENABLE1_W1TC", 0x34, 32, [
      Field<"ENABLE1_DATA_W1TC", 0, 8, ReadWrite, "GPIO32~39 output enable write 1 to clear">,
    ], "">,
    Register<"STRAP", 0x38, 32, [
      Field<"STRAPPING", 0, 16, Read, "{10'b0, MTDI, GPIO0, GPIO2, GPIO4, MTDO, GPIO5}">,
    ], "">,
    Register<"IN", 0x3c, 32, [
      Field<"DATA_NEXT", 0, 32, ReadWrite, "GPIO0~31 input value">,
    ], "">,
    Register<"IN1", 0x40, 32, [
      Field<"DATA_NEXT", 0, 8, ReadWrite, "GPIO32~39 input value">,
    ], "">,
    Register<"STATUS", 0x44, 32, [
      Field<"INT", 0, 32, ReadWrite, "GPIO0~31 interrupt status">,
    ], "">,
    Register<"STATUS_W1TS", 0x48, 32, [
      Field<"STATUS_INT_W1TS", 0, 32, ReadWrite, "GPIO0~31 interrupt status write 1 to set">,
    ], "">,
    Register<"STATUS_W1TC", 0x4c, 32, [
      Field<"STATUS_INT_W1TC", 0, 32, ReadWrite, "GPIO0~31 interrupt status write 1 to clear">,
    ], "">,
    Register<"STATUS1", 0x50, 32, [
      Field<"INT", 0, 8, ReadWrite, "GPIO32~39 interrupt status">,
    ], "">,
    Register<"STATUS1_W1TS", 0x54, 32, [
      Field<"STATUS1_INT_W1TS", 0, 8, ReadWrite, "GPIO32~39 interrupt status write 1 to set">,
    ], "">,
    Register<"STATUS1_W1TC", 0x58, 32, [
      Field<"STATUS1_INT_W1TC", 0, 8, ReadWrite, "GPIO32~39 interrupt status write 1 to clear">,
    ], "">,
    Register<"ACPU_INT", 0x60, 32, [
      Field<"APPCPU_INT", 0, 32, Read, "GPIO0~31 APP CPU interrupt status">,
    ], "">,
    Register<"ACPU_NMI_INT", 0x64, 32, [
      Field<"APPCPU_NMI_INT", 0, 32, Read, "GPIO0~31 APP CPU non-maskable interrupt status">,
    ], "">,
    Register<"PCPU_INT", 0x68, 32, [
      Field<"PROCPU_INT", 0, 32, Read, "GPIO0~31 PRO CPU interrupt status">,
    ], "">,
    Register<"PCPU_NMI_INT", 0x6c, 32, [
      Field<"PROCPU_NMI_INT", 0, 32, Read, "GPIO0~31 PRO CPU non-maskable interrupt status">,
    ], "">,
    Register<"CPUSDIO_INT", 0x70, 32, [
      Field<"SDIO_INT", 0, 32, Read, "SDIO's extent GPIO0~31 interrupt">,
    ], "">,
    Register<"ACPU_INT1", 0x74, 32, [
      Field<"APPCPU_INT_H", 0, 8, Read, "GPIO32~39 APP CPU interrupt status">,
    ], "">,
    Register<"ACPU_NMI_INT1", 0x78, 32, [
      Field<"APPCPU_NMI_INT_H", 0, 8, Read, "GPIO32~39 APP CPU non-maskable interrupt status">,
    ], "">,
    Register<"PCPU_INT1", 0x7c, 32, [
      Field<"PROCPU_INT_H", 0, 8, Read, "GPIO32~39 PRO CPU interrupt status">,
    ], "">,
    Register<"PCPU_NMI_INT1", 0x80, 32, [
      Field<"PROCPU_NMI_INT_H", 0, 8, Read, "GPIO32~39 PRO CPU non-maskable interrupt status">,
    ], "">,
    Register<"CPUSDIO_INT1", 0x84, 32, [
      Field<"SDIO_INT_H", 0, 8, Read, "SDIO's extent GPIO32~39 interrupt">,
      Field<"PIN_PAD_DRIVER", 2, 1, ReadWrite>,
      Field<"PIN_INT_TYPE", 7, 3, ReadWrite>,
      Field<"PIN_WAKEUP_ENABLE", 10, 1, ReadWrite>,
      Field<"PIN_CONFIG", 11, 2, ReadWrite>,
      Field<"PIN_INT_ENA", 13, 5, ReadWrite>,
    ], "">,
    RepeatingRegister<"PIN", 40, 0x88, 32, [
      Field<"PAD_DRIVER", 2, 1, ReadWrite, "if set to 0: normal output if set to 1: open drain">,
      Field<"INT_TYPE", 7, 3, ReadWrite, "if set to 0: GPIO interrupt disable if set to 1: rising edge trigger if set to 2: falling edge trigger if set to 3: any edge trigger if set to 4: low level trigger if set to 5: high level trigger">,
      Field<"WAKEUP_ENABLE", 10, 1, ReadWrite, "GPIO wake up enable only available in light sleep">,
      Field<"CONFIG", 11, 2, ReadWrite, "NA">,
      Field<"INT_ENA", 13, 5, ReadWrite, "bit0: APP CPU interrupt enable bit1: APP CPU non-maskable interrupt enable bit3: PRO CPU interrupt enable bit4: PRO CPU non-maskable interrupt enable bit5: SDIO's extent interrupt enable">,
    ], "">,
    Register<"CALI_CONF", 0x128, 32, [
      Field<"CALI_RTC_MAX", 0, 10, ReadWrite>,
      Field<"CALI_START", 31, 1, ReadWrite>,
    ], "">,
    Register<"CALI_DATA", 0x12c, 32, [
      Field<"CALI_VALUE_SYNC2", 0, 20, Read>,
      Field<"CALI_RDY_REAL", 30, 1, Read>,
      Field<"CALI_RDY_SYNC2", 31, 1, Read>,
    ], "">,
    RepeatingRegister<"FUNC_IN_SEL_CFG", 256, 0x130, 32, [
      Field<"IN_SEL", 0, 6, ReadWrite, "select one of the 256 inputs">,
      Field<"IN_INV_SEL", 6, 1, ReadWrite, "revert the value of the input if you want to revert please set the value to 1">,
      Field<"SEL", 7, 1, ReadWrite, "if the slow signal bypass the io matrix or not if you want setting the value to 1">,
    ], "">,
    RepeatingRegister<"FUNC_OUT_SEL_CFG", 40, 0x530, 32, [
      Field<"OUT_SEL", 0, 9, ReadWrite, "select one of the 256 output to 40 GPIO">,
      Field<"INV_SEL", 9, 1, ReadWrite, "invert the output value if you want to revert the output value setting the value to 1">,
      Field<"OEN_SEL", 10, 1, ReadWrite, "weather using the logical oen signal or not using the value setting by the register">,
      Field<"OEN_INV_SEL", 11, 1, ReadWrite, "invert the output enable value if you want to revert the output enable value setting the value to 1">,
    ], "">,
  ];
}

class GPIOInstance<string Name, int Base> : PeripheralInstance<Name, Base, GPIOPeripheral>;
def GPIO : GPIOInstance<"GPIO", 0x3ff44000>;

#endif // _PERIPHERALS_GPIO_TD
