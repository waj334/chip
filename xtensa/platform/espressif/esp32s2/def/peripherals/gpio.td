#ifndef _PERIPHERALS_GPIO_TD
#define _PERIPHERALS_GPIO_TD

include "base.td"

def GPIOPeripheral : PeripheralType<"GPIO", "General Purpose Input/Output"> {
  let accessWidth = 32;
  let registers = [
    Register<"BT_SELECT", 0x0, 32, [
      Field<"BT_SEL", 0, 32, ReadWrite, "Reserved">,
    ], "GPIO bit select register">,
    Register<"OUT", 0x4, 32, [
      Field<"DATA_ORIG", 0, 32, ReadWrite, "GPIO0 ~ 31 output value in simple GPIO output mode. The values of bit0 ~ bit31 correspond to the output value of GPIO0 ~ GPIO31 respectively. Bit22 ~ bit25 are invalid.">,
    ], "GPIO0 ~ 31 output register">,
    Register<"OUT_W1TS", 0x8, 32, [
      Field<"OUT_W1TS", 0, 32, Write, "GPIO0 ~ 31 output set register. If the value 1 is written to a bit here, the corre- sponding bit in GPIO_OUT_REG will be set to 1. Recommended operation: use this register to set GPIO_OUT_REG.">,
    ], "GPIO0 ~ 31 output bit set register">,
    Register<"OUT_W1TC", 0xc, 32, [
      Field<"OUT_W1TC", 0, 32, Write, "GPIO0 ~ 31 output clear register. If the value 1 is written to a bit here, the cor- responding bit in GPIO_OUT_REG will be cleared. Recommended operation: use this register to clear GPIO_OUT_REG.">,
    ], "GPIO0 ~ 31 output bit clear register">,
    Register<"OUT1", 0x10, 32, [
      Field<"DATA_ORIG", 0, 22, ReadWrite, "GPIO32 ~ 53 output value in simple GPIO output mode. The values of bit0 ~ bit13 correspond to GPIO32 ~ GPIO45. Bit14 ~ bit21 are invalid.">,
    ], "GPIO32 ~ 53 output register">,
    Register<"OUT1_W1TS", 0x14, 32, [
      Field<"OUT1_W1TS", 0, 22, Write, "GPIO32 ~ 53 output value set register. If the value 1 is written to a bit here, the corresponding bit in GPIO_OUT1_REG will be set to 1. Recommended operation: use this register to set GPIO_OUT1_REG.">,
    ], "GPIO32 ~ 53 output bit set register">,
    Register<"OUT1_W1TC", 0x18, 32, [
      Field<"OUT1_W1TC", 0, 22, Write, "GPIO32 ~ 53 output value clear register. If the value 1 is written to a bit here, the corresponding bit in GPIO_OUT1_REG will be cleared. Recommended operation: use this register to clear GPIO_OUT1_REG.">,
    ], "GPIO32 ~ 53 output bit clear register">,
    Register<"SDIO_SELECT", 0x1c, 32, [
      Field<"SDIO_SEL", 0, 8, ReadWrite, "Reserved">,
    ], "GPIO SDIO selection register">,
    Register<"ENABLE", 0x20, 32, [
      Field<"DATA", 0, 32, ReadWrite, "GPIO0~31 output enable register.">,
    ], "GPIO0 ~ 31 output enable register">,
    Register<"ENABLE_W1TS", 0x24, 32, [
      Field<"ENABLE_W1TS", 0, 32, Write, "GPIO0 ~ 31 output enable set register. If the value 1 is written to a bit here, the corresponding bit in GPIO_ENABLE_REG will be set to 1. Recommended operation: use this register to set GPIO_ENABLE_REG.">,
    ], "GPIO0 ~ 31 output enable bit set register">,
    Register<"ENABLE_W1TC", 0x28, 32, [
      Field<"ENABLE_W1TC", 0, 32, Write, "GPIO0 ~ 31 output enable clear register. If the value 1 is written to a bit here, the corresponding bit in GPIO_ENABLE_REG will be cleared. Recommended operation: use this register to clear GPIO_ENABLE_REG.">,
    ], "GPIO0 ~ 31 output enable bit clear register">,
    Register<"ENABLE1", 0x2c, 32, [
      Field<"DATA", 0, 22, ReadWrite, "GPIO32~53 output enable register.">,
    ], "GPIO32 ~ 53 output enable register">,
    Register<"ENABLE1_W1TS", 0x30, 32, [
      Field<"ENABLE1_W1TS", 0, 22, Write, "GPIO32 ~ 53 output enable set register. If the value 1 is written to a bit here, the corresponding bit in GPIO_ENABLE1_REG will be set to 1. Recommended operation: use this register to set GPIO_ENABLE1_REG.">,
    ], "GPIO32 ~ 53 output enable bit set register">,
    Register<"ENABLE1_W1TC", 0x34, 32, [
      Field<"ENABLE1_W1TC", 0, 22, Write, "GPIO32 ~ 53 output enable clear register. If the value 1 is written to a bit here, the corresponding bit in GPIO_ENABLE1_REG will be cleared. Recommended operation: use this register to clear GPIO_ENABLE1_REG.">,
    ], "GPIO32 ~ 53 output enable bit clear register">,
    Register<"STRAP", 0x38, 32, [
      Field<"STRAPPING", 0, 16, Read, "GPIO strapping values: bit4 ~ bit2 correspond to stripping pins GPIO45, GPIO0, and GPIO46 respectively.">,
    ], "Bootstrap pin value register">,
    Register<"IN", 0x3c, 32, [
      Field<"DATA_NEXT", 0, 32, ReadWrite, "GPIO0 ~ 31 input value. Each bit represents a pad input value, 1 for high level and 0 for low level.">,
    ], "GPIO0 ~ 31 input register">,
    Register<"IN1", 0x40, 32, [
      Field<"IN_DATA1_NEXT", 0, 22, Read, "GPIO32 ~ 53 input value. Each bit represents a pad input value.">,
    ], "GPIO32 ~ 53 input register">,
    Register<"STATUS", 0x44, 32, [
      Field<"INTERRUPT", 0, 32, ReadWrite, "GPIO0 ~ 31 interrupt status register.">,
    ], "GPIO0 ~ 31 interrupt status register">,
    Register<"STATUS_W1TS", 0x48, 32, [
      Field<"STATUS_W1TS", 0, 32, Write, "GPIO0 ~ 31 interrupt status set register. If the value 1 is written to a bit here, the corresponding bit in GPIO_STATUS_INTERRUPT will be set to 1. Recommended operation: use this register to set GPIO_STATUS_INTERRUPT.">,
    ], "GPIO0 ~ 31 interrupt status bit set register">,
    Register<"STATUS_W1TC", 0x4c, 32, [
      Field<"STATUS_W1TC", 0, 32, Write, "GPIO0 ~ 31 interrupt status clear register. If the value 1 is written to a bit here, the corresponding bit in GPIO_STATUS_INTERRUPT will be cleared. Recommended operation: use this register to clear GPIO_STATUS_INTERRUPT.">,
    ], "GPIO0 ~ 31 interrupt status bit clear register">,
    Register<"STATUS1", 0x50, 32, [
      Field<"INTERRUPT", 0, 22, ReadWrite, "GPIO32 ~ 53 interrupt status register.">,
    ], "GPIO32 ~ 53 interrupt status register">,
    Register<"STATUS1_W1TS", 0x54, 32, [
      Field<"STATUS1_W1TS", 0, 22, Write, "GPIO32 ~ 53 interrupt status set register. If the value 1 is written to a bit here, the corresponding bit in GPIO_STATUS1_REG will be set to 1. Recommended operation: use this register to set GPIO_STATUS1_REG.">,
    ], "GPIO32 ~ 53 interrupt status bit set register">,
    Register<"STATUS1_W1TC", 0x58, 32, [
      Field<"STATUS1_W1TC", 0, 22, Write, "GPIO32 ~ 53 interrupt status clear register. If the value 1 is written to a bit here, the corresponding bit in GPIO_STATUS1_REG will be cleared. Recommended operation: use this register to clear GPIO_STATUS1_REG.">,
    ], "GPIO32 ~ 53 interrupt status bit clear register">,
    Register<"PCPU_INT", 0x5c, 32, [
      Field<"PROCPU_INT", 0, 32, Read, "GPIO0 ~ 31 PRO_CPU interrupt status. This interrupt status is corresponding to the bit in GPIO_STATUS_REG when assert (high) enable signal (bit13 of GPIO_PINn_REG).">,
    ], "GPIO0 ~ 31 PRO_CPU interrupt status register">,
    Register<"PCPU_NMI_INT", 0x60, 32, [
      Field<"PROCPU_NMI_INT", 0, 32, Read, "GPIO0 ~ 31 PRO_CPU non-maskable interrupt status. This interrupt sta- tus is corresponding to the bit in GPIO_STATUS_REG when assert (high) enable signal (bit 14 of GPIO_PINn_REG).">,
    ], "GPIO0 ~ 31 PRO_CPU non-maskable interrupt status register">,
    Register<"CPUSDIO_INT", 0x64, 32, [
      Field<"SDIO_INT", 0, 32, Read, "GPIO0~31 CPU SDIO interrupt status.">,
    ], "GPIO0 ~ 31 CPU SDIO interrupt status register">,
    Register<"PCPU_INT1", 0x68, 32, [
      Field<"PROCPU1_INT", 0, 22, Read, "GPIO32 ~ 53 PRO_CPU interrupt status. This interrupt status is corresponding to the bit in GPIO_STATUS1_REG when assert (high) enable signal (bit 13 of GPIO_PINn_REG).">,
    ], "GPIO32 ~ 53 PRO_CPU interrupt status register">,
    Register<"PCPU_NMI_INT1", 0x6c, 32, [
      Field<"PROCPU_NMI1_INT", 0, 22, Read, "GPIO32 ~ 53 PRO_CPU non-maskable interrupt status. This interrupt status is corresponding to bit in GPIO_STATUS1_REG when assert (high) enable signal (bit 14 of GPIO_PINn_REG).">,
    ], "GPIO32 ~ 53 PRO_CPU non-maskable interrupt status register">,
    Register<"CPUSDIO_INT1", 0x70, 32, [
      Field<"SDIO1_INT", 0, 22, Read, "GPIO32~53 CPU SDIO interrupt status.">,
    ], "GPIO32 ~ 53 CPU SDIO interrupt status register">,
    RepeatingRegister<"PIN", 54, 0x74, 32, [
      Field<"SYNC2_BYPASS", 0, 2, ReadWrite, "For the second stage synchronization, GPIO input data can be syn- chronized on either edge of the APB clock. 0: no synchronization; 1: synchronized on falling edge; 2 and 3: synchronized on rising edge.">,
      Field<"PAD_DRIVER", 2, 1, ReadWrite, "Pad driver selection. 0: normal output; 1: open drain output..">,
      Field<"SYNC1_BYPASS", 3, 2, ReadWrite, "For the first stage synchronization, GPIO input data can be synchro- nized on either edge of the APB clock. 0: no synchronization; 1: synchronized on falling edge; 2 and 3: synchronized on rising edge.">,
      Field<"INT_TYPE", 7, 3, ReadWrite, "Interrupt type selection. 0: GPIO interrupt disabled; 1: rising edge trigger; 2: falling edge trigger; 3: any edge trigger; 4: low level trigger; 5: high level trigger. (R/W)">,
      Field<"WAKEUP_ENABLE", 10, 1, ReadWrite, "GPIO wake-up enable bit, only wakes up the CPU from Light-sleep.">,
      Field<"CONFIG", 11, 2, ReadWrite, "Reserved">,
      Field<"INT_ENA", 13, 5, ReadWrite, "Interrupt enable bits. bit13: CPU interrupt enabled; bit14: CPU non-maskable interrupt enabled.">,
    ], "Configuration for GPIO pin %s">,
    Register<"STATUS_NEXT", 0x14c, 32, [
      Field<"STATUS_INTERRUPT_NEXT", 0, 32, Read, "Interrupt source signal of GPIO0 ~ 31, could be rising edge interrupt, falling edge interrupt, level sensitive interrupt and any edge interrupt.">,
    ], "GPIO0 ~ 31 interrupt source register">,
    Register<"STATUS_NEXT1", 0x150, 32, [
      Field<"STATUS1_INTERRUPT_NEXT", 0, 22, Read, "Interrupt source signal of GPIO32 ~ 53.">,
    ], "GPIO32 ~ 53 interrupt source register">,
    RepeatingRegister<"FUNC_IN_SEL_CFG", 256, 0x154, 32, [
      Field<"IN_SEL", 0, 6, ReadWrite, "Selection control for peripheral input signal m, selects a pad from the 54 GPIO matrix pads to connect this input signal. Or selects 0x38 for a constantly high input or 0x3C for a constantly low input.">,
      Field<"IN_INV_SEL", 6, 1, ReadWrite, "Invert the input value. 1: invert enabled; 0: invert disabled.">,
      Field<"SEL", 7, 1, ReadWrite, "Bypass GPIO matrix. 1: route signals via GPIO matrix, 0: connect signals directly to peripheral configured in IO_MUX.">,
    ], "Peripheral function %s input selection register">,
    RepeatingRegister<"FUNC_OUT_SEL_CFG", 54, 0x554, 32, [
      Field<"OUT_SEL", 0, 9, ReadWrite, "Selection control for GPIO output n. If a value s (0<=s<256) is written to this field, the peripheral output signal s will be connected to GPIO output n. If a value 256 is written to this field, bit n of GPIO_OUT_REG/GPIO_OUT1_REG and GPIO_ENABLE_REG/GPIO_ENABLE1_REG will be selected as the output value and output enable.">,
      Field<"INV_SEL", 9, 1, ReadWrite, "0: Do not invert the output value; 1: Invert the output value.">,
      Field<"OEN_SEL", 10, 1, ReadWrite, "0: Use output enable signal from peripheral; 1: Force the output enable signal to be sourced from bit n of GPIO_ENABLE_REG.">,
      Field<"OEN_INV_SEL", 11, 1, ReadWrite, "0: Do not invert the output enable signal; 1: Invert the output enable signal.">,
    ], "Peripheral output selection for GPIO %s">,
    Register<"CLOCK_GATE", 0x62c, 32, [
      Field<"CLK_EN", 0, 1, ReadWrite, "Clock gating enable bit. If set to 1, the clock is free running.">,
    ], "GPIO clock gating register">,
    Register<"REG_DATE", 0x6fc, 32, [
      Field<"DATE", 0, 28, ReadWrite, "Version control register">,
    ], "Version control register">,
  ];
}

class GPIOInstance<string Name, int Base> : PeripheralInstance<Name, Base, GPIOPeripheral>;
def GPIO : GPIOInstance<"GPIO", 0x3f404000>;

#endif // _PERIPHERALS_GPIO_TD
