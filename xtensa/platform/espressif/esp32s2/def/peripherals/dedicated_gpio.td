#ifndef _PERIPHERALS_DEDICATED_GPIO_TD
#define _PERIPHERALS_DEDICATED_GPIO_TD

include "base.td"

def DEDICATED_GPIOPeripheral : PeripheralType<"DEDICATED_GPIO", "DEDICATED_GPIO Peripheral"> {
  let accessWidth = 32;
  let registers = [
    Register<"OUT_DRT", 0x0, 32, [
      Field<"VLAUE", 0, 8, Write, "This register is used to configure directive output value of 8-channel dedicated GPIO.">,
    ], "Dedicated GPIO directive output register">,
    Register<"OUT_MSK", 0x4, 32, [
      Field<"OUT_VALUE", 0, 8, Write, "This register is used to configure updated output value of 8-channel dedicated GPIO.">,
      Field<"OUT_MSK", 8, 8, Write, "This register is used to configure channels which would be updated. 1: corresponding channel's output would be updated.">,
    ], "Dedicated GPIO mask output register">,
    Register<"OUT_IDV", 0x8, 32, [
      Field<"CH0", 0, 2, Write, "Configure channel 0 output value. 0: hold output value. 1: set output value. 2: clear output value. 3: inverse output value.">,
      Field<"CH1", 2, 2, Write, "Configure channel 1 output value. 0: hold output value. 1: set output value. 2: clear output value. 3: inverse output value.">,
      Field<"CH2", 4, 2, Write, "Configure channel 2 output value. 0: hold output value. 1: set output value. 2: clear output value. 3: inverse output value.">,
      Field<"CH3", 6, 2, Write, "Configure channel 3 output value. 0: hold output value. 1: set output value. 2: clear output value. 3: inverse output value.">,
      Field<"CH4", 8, 2, Write, "Configure channel 4 output value. 0: hold output value. 1: set output value. 2: clear output value. 3: inverse output value.">,
      Field<"CH5", 10, 2, Write, "Configure channel 5 output value. 0: hold output value. 1: set output value. 2: clear output value. 3: inverse output value.">,
      Field<"CH6", 12, 2, Write, "Configure channel 6 output value. 0: hold output value. 1: set output value. 2: clear output value. 3: inverse output value.">,
      Field<"CH7", 14, 2, Write, "Configure channel 7 output value. 0: hold output value. 1: set output value. 2: clear output value. 3: inverse output value.">,
    ], "Dedicated GPIO individual output register">,
    Register<"OUT_SCAN", 0xc, 32, [
      Field<"OUT_STATUS", 0, 8, Read, "GPIO out value configured by DEDIC_GPIO_OUT_DRT_REG, DEDIC_GPIO_OUT_MSK_REG, DEDIC_GPIO_OUT_IDV_REG.">,
    ], "Dedicated GPIO output status register">,
    Register<"OUT_CPU", 0x10, 32, [
      Field<"SEL0", 0, 1, ReadWrite, "Select GPIO out value configured by registers or CPU instructions for channel 0. 0: Configured by registers. 1: configured by CPU instructions.">,
      Field<"SEL1", 1, 1, ReadWrite, "Select GPIO out value configured by registers or CPU instructions for channel 1. 0: Configured by registers. 1: configured by CPU instructions.">,
      Field<"SEL2", 2, 1, ReadWrite, "Select GPIO out value configured by registers or CPU instructions for channel 2. 0: Configured by registers. 1: configured by CPU instructions.">,
      Field<"SEL3", 3, 1, ReadWrite, "Select GPIO out value configured by registers or CPU instructions for channel 3. 0: Configured by registers. 1: configured by CPU instructions.">,
      Field<"SEL4", 4, 1, ReadWrite, "Select GPIO out value configured by registers or CPU instructions for channel 4. 0: Configured by registers. 1: configured by CPU instructions.">,
      Field<"SEL5", 5, 1, ReadWrite, "Select GPIO out value configured by registers or CPU instructions for channel 5. 0: Configured by registers. 1: configured by CPU instructions.">,
      Field<"SEL6", 6, 1, ReadWrite, "Select GPIO out value configured by registers or CPU instructions for channel 6. 0: Configured by registers. 1: configured by CPU instructions.">,
      Field<"SEL7", 7, 1, ReadWrite, "Select GPIO out value configured by registers or CPU instructions for channel 7. 0: Configured by registers. 1: configured by CPU instructions.">,
    ], "Dedicated GPIO output mode selection register">,
    Register<"IN_DLY", 0x14, 32, [
      Field<"CH0", 0, 2, ReadWrite, "Configure GPIO0 input delay. 0: no delay. 1: one clock delay. 2: two clock delay. 3: three clock delay.">,
      Field<"CH1", 2, 2, ReadWrite, "Configure GPIO1 input delay. 0: no delay. 1: one clock delay. 2: two clock delay. 3: three clock delay.">,
      Field<"CH2", 4, 2, ReadWrite, "Configure GPIO2 input delay. 0: no delay. 1: one clock delay. 2: two clock delay. 3: three clock delay.">,
      Field<"CH3", 6, 2, ReadWrite, "Configure GPIO3 input delay. 0: no delay. 1: one clock delay. 2: two clock delay. 3: three clock delay.">,
      Field<"CH4", 8, 2, ReadWrite, "Configure GPIO4 input delay. 0: no delay. 1: one clock delay. 2: two clock delay. 3: three clock delay.">,
      Field<"CH5", 10, 2, ReadWrite, "Configure GPIO5 input delay. 0: no delay. 1: one clock delay. 2: two clock delay. 3: three clock delay.">,
      Field<"CH6", 12, 2, ReadWrite, "Configure GPIO6 input delay. 0: no delay. 1: one clock delay. 2: two clock delay. 3: three clock delay.">,
      Field<"CH7", 14, 2, ReadWrite, "Configure GPIO7 input delay. 0: no delay. 1: one clock delay. 2: two clock delay. 3: three clock delay.">,
    ], "Dedicated GPIO input delay configuration register">,
    Register<"IN_SCAN", 0x18, 32, [
      Field<"IN_STATUS", 0, 8, Read, "GPIO input value after configured by DEDIC_GPIO_IN_DLY_REG.">,
    ], "Dedicated GPIO input status register">,
    Register<"INTR_RCGN", 0x1c, 32, [
      Field<"INTR_MODE_CH0", 0, 3, ReadWrite, "Configure channel 0 interrupt generate mode. 0/1: do not generate interrupt. 2: low level trigger. 3: high level trigger. 4: falling edge trigger. 5: raising edge trigger. 6/7: falling and raising edge trigger.">,
      Field<"INTR_MODE_CH1", 3, 3, ReadWrite, "Configure channel 1 interrupt generate mode. 0/1: do not generate interrupt. 2: low level trigger. 3: high level trigger. 4: falling edge trigger. 5: raising edge trigger. 6/7: falling and raising edge trigger.">,
      Field<"INTR_MODE_CH2", 6, 3, ReadWrite, "Configure channel 2 interrupt generate mode. 0/1: do not generate interrupt. 2: low level trigger. 3: high level trigger. 4: falling edge trigger. 5: raising edge trigger. 6/7: falling and raising edge trigger.">,
      Field<"INTR_MODE_CH3", 9, 3, ReadWrite, "Configure channel 3 interrupt generate mode. 0/1: do not generate interrupt. 2: low level trigger. 3: high level trigger. 4: falling edge trigger. 5: raising edge trigger. 6/7: falling and raising edge trigger.">,
      Field<"INTR_MODE_CH4", 12, 3, ReadWrite, "Configure channel 4 interrupt generate mode. 0/1: do not generate interrupt. 2: low level trigger. 3: high level trigger. 4: falling edge trigger. 5: raising edge trigger. 6/7: falling and raising edge trigger.">,
      Field<"INTR_MODE_CH5", 15, 3, ReadWrite, "Configure channel 5 interrupt generate mode. 0/1: do not generate interrupt. 2: low level trigger. 3: high level trigger. 4: falling edge trigger. 5: raising edge trigger. 6/7: falling and raising edge trigger.">,
      Field<"INTR_MODE_CH6", 18, 3, ReadWrite, "Configure channel 6 interrupt generate mode. 0/1: do not generate interrupt. 2: low level trigger. 3: high level trigger. 4: falling edge trigger. 5: raising edge trigger. 6/7: falling and raising edge trigger.">,
      Field<"INTR_MODE_CH7", 21, 3, ReadWrite, "Configure channel 7 interrupt generate mode. 0/1: do not generate interrupt. 2: low level trigger. 3: high level trigger. 4: falling edge trigger. 5: raising edge trigger. 6/7: falling and raising edge trigger.">,
    ], "Dedicated GPIO interrupts generation mode register">,
    Register<"INTR_RAW", 0x20, 32, [
      Field<"GPIO0", 0, 1, Read, "This interrupt raw bit turns to high level when dedicated GPIO0 has level/edge change configured by DEDIC_GPIO_INTR_RCGN_REG.">,
      Field<"GPIO1", 1, 1, Read, "This interrupt raw bit turns to high level when dedicated GPIO1 has level/edge change configured by DEDIC_GPIO_INTR_RCGN_REG.">,
      Field<"GPIO2", 2, 1, Read, "This interrupt raw bit turns to high level when dedicated GPIO2 has level/edge change configured by DEDIC_GPIO_INTR_RCGN_REG.">,
      Field<"GPIO3", 3, 1, Read, "This interrupt raw bit turns to high level when dedicated GPIO3 has level/edge change configured by DEDIC_GPIO_INTR_RCGN_REG.">,
      Field<"GPIO4", 4, 1, Read, "This interrupt raw bit turns to high level when dedicated GPIO4 has level/edge change configured by DEDIC_GPIO_INTR_RCGN_REG.">,
      Field<"GPIO5", 5, 1, Read, "This interrupt raw bit turns to high level when dedicated GPIO5 has level/edge change configured by DEDIC_GPIO_INTR_RCGN_REG.">,
      Field<"GPIO6", 6, 1, Read, "This interrupt raw bit turns to high level when dedicated GPIO6 has level/edge change configured by DEDIC_GPIO_INTR_RCGN_REG.">,
      Field<"GPIO7", 7, 1, Read, "This interrupt raw bit turns to high level when dedicated GPIO7 has level/edge change configured by DEDIC_GPIO_INTR_RCGN_REG.">,
    ], "Raw interrupt status">,
    Register<"INTR_RLS", 0x24, 32, [
      Field<"GPIO0_INT_ENA", 0, 1, ReadWrite, "The enable bit for DEDIC_GPIO0_INT_ST register.">,
      Field<"GPIO1_INT_ENA", 1, 1, ReadWrite, "The enable bit for DEDIC_GPIO1_INT_ST register.">,
      Field<"GPIO2_INT_ENA", 2, 1, ReadWrite, "The enable bit for DEDIC_GPIO2_INT_ST register.">,
      Field<"GPIO3_INT_ENA", 3, 1, ReadWrite, "The enable bit for DEDIC_GPIO3_INT_ST register.">,
      Field<"GPIO4_INT_ENA", 4, 1, ReadWrite, "The enable bit for DEDIC_GPIO4_INT_ST register.">,
      Field<"GPIO5_INT_ENA", 5, 1, ReadWrite, "The enable bit for DEDIC_GPIO5_INT_ST register.">,
      Field<"GPIO6_INT_ENA", 6, 1, ReadWrite, "The enable bit for DEDIC_GPIO6_INT_ST register.">,
      Field<"GPIO7_INT_ENA", 7, 1, ReadWrite, "The enable bit for DEDIC_GPIO7_INT_ST register.">,
    ], "Interrupt enable bits">,
    Register<"INTR_ST", 0x28, 32, [
      Field<"GPIO0_INT_ST", 0, 1, Read, "This is the status bit for DEDIC_GPIO0_INT_RAW when DEDIC_GPIO7_INT_ENA is set to 1.">,
      Field<"GPIO1_INT_ST", 1, 1, Read, "This is the status bit for DEDIC_GPIO1_INT_RAW when DEDIC_GPIO7_INT_ENA is set to 1.">,
      Field<"GPIO2_INT_ST", 2, 1, Read, "This is the status bit for DEDIC_GPIO2_INT_RAW when DEDIC_GPIO7_INT_ENA is set to 1.">,
      Field<"GPIO3_INT_ST", 3, 1, Read, "This is the status bit for DEDIC_GPIO3_INT_RAW when DEDIC_GPIO7_INT_ENA is set to 1.">,
      Field<"GPIO4_INT_ST", 4, 1, Read, "This is the status bit for DEDIC_GPIO4_INT_RAW when DEDIC_GPIO7_INT_ENA is set to 1.">,
      Field<"GPIO5_INT_ST", 5, 1, Read, "This is the status bit for DEDIC_GPIO5_INT_RAW when DEDIC_GPIO7_INT_ENA is set to 1.">,
      Field<"GPIO6_INT_ST", 6, 1, Read, "This is the status bit for DEDIC_GPIO6_INT_RAW when DEDIC_GPIO7_INT_ENA is set to 1.">,
      Field<"GPIO7_INT_ST", 7, 1, Read, "This is the status bit for DEDIC_GPIO7_INT_RAW when DEDIC_GPIO7_INT_ENA is set to 1.">,
    ], "Masked interrupt status">,
    Register<"INTR_CLR", 0x2c, 32, [
      Field<"GPIO0_INT_CLR", 0, 1, Write, "Set this bit to clear the DEDIC_GPIO0_INT_RAW interrupt.">,
      Field<"GPIO1_INT_CLR", 1, 1, Write, "Set this bit to clear the DEDIC_GPIO1_INT_RAW interrupt.">,
      Field<"GPIO2_INT_CLR", 2, 1, Write, "Set this bit to clear the DEDIC_GPIO2_INT_RAW interrupt.">,
      Field<"GPIO3_INT_CLR", 3, 1, Write, "Set this bit to clear the DEDIC_GPIO3_INT_RAW interrupt.">,
      Field<"GPIO4_INT_CLR", 4, 1, Write, "Set this bit to clear the DEDIC_GPIO4_INT_RAW interrupt.">,
      Field<"GPIO5_INT_CLR", 5, 1, Write, "Set this bit to clear the DEDIC_GPIO5_INT_RAW interrupt.">,
      Field<"GPIO6_INT_CLR", 6, 1, Write, "Set this bit to clear the DEDIC_GPIO6_INT_RAW interrupt.">,
      Field<"GPIO7_INT_CLR", 7, 1, Write, "Set this bit to clear the DEDIC_GPIO7_INT_RAW interrupt.">,
    ], "Interrupt clear bits">,
  ];
}

class DEDICATED_GPIOInstance<string Name, int Base> : PeripheralInstance<Name, Base, DEDICATED_GPIOPeripheral>;
def DEDICATED_GPIO : DEDICATED_GPIOInstance<"DEDICATED_GPIO", 0x3f4cf000>;

#endif // _PERIPHERALS_DEDICATED_GPIO_TD
