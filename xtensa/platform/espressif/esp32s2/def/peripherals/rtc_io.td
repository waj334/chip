#ifndef _PERIPHERALS_RTC_IO_TD
#define _PERIPHERALS_RTC_IO_TD

include "base.td"

def RTC_IOPeripheral : PeripheralType<"RTC_IO", "Low-power Input/Output"> {
  let accessWidth = 32;
  let registers = [
    Register<"RTC_GPIO_OUT", 0x0, 32, [
      Field<"GPIO_OUT_DATA", 10, 22, ReadWrite, "GPIO0 ~ 21 output register. Bit10 corresponds to GPIO0, bit11 corresponds to GPIO1, etc.">,
    ], "RTC GPIO output register">,
    Register<"RTC_GPIO_OUT_W1TS", 0x4, 32, [
      Field<"GPIO_OUT_DATA_W1TS", 10, 22, Write, "GPIO0 ~ 21 output set register. If the value 1 is written to a bit here, the corresponding bit in RTCIO_RTC_GPIO_OUT_REG will be set to 1. Recommended operation: use this register to set RTCIO_RTC_GPIO_OUT_REG.">,
    ], "RTC GPIO output bit set register">,
    Register<"RTC_GPIO_OUT_W1TC", 0x8, 32, [
      Field<"GPIO_OUT_DATA_W1TC", 10, 22, Write, "GPIO0 ~ 21 output clear register. If the value 1 is written to a bit here, the corresponding bit in RTCIO_RTC_GPIO_OUT_REG will be cleared. Recommended operation: use this register to clear RTCIO_RTC_GPIO_OUT_REG.">,
    ], "RTC GPIO output bit clear register">,
    Register<"RTC_GPIO_ENABLE", 0xc, 32, [
      Field<"REG_RTCIO_REG_GPIO_ENABLE", 10, 22, ReadWrite, "GPIO0 ~ 21 output enable. Bit10 corresponds to GPIO0, bit11 corresponds to GPIO1, etc. If the bit is set to 1, it means this GPIO pad is output.">,
    ], "RTC GPIO output enable register">,
    Register<"RTC_GPIO_ENABLE_W1TS", 0x10, 32, [
      Field<"REG_RTCIO_REG_GPIO_ENABLE_W1TS", 10, 22, Write, "GPIO0 ~ 21 output enable set register. If the value 1 is written to a bit here, the corresponding bit in RTCIO_RTC_GPIO_ENABLE_REG will be set to 1. Recommended operation: use this register to set RTCIO_RTC_GPIO_ENABLE_REG.">,
    ], "RTC GPIO output enable bit set register">,
    Register<"ENABLE_W1TC", 0x14, 32, [
      Field<"ENABLE_W1TC", 10, 22, Write, "GPIO0 ~ 21 output enable clear register. If the value 1 is written to a bit here, the corresponding bit in RTCIO_RTC_GPIO_ENABLE_REG will be cleared. Recommended operation: use this register to clear RTCIO_RTC_GPIO_ENABLE_REG.">,
    ], "RTC GPIO output enable bit clear register">,
    Register<"RTC_GPIO_STATUS", 0x18, 32, [
      Field<"GPIO_STATUS_INT", 10, 22, ReadWrite, "GPIO0 ~ 21 interrupt status register. Bit10 corresponds to GPIO0, bit11 corresponds to GPIO1, etc. This register should be used together with RTCIO_RTC_GPIO_PINn_INT_TYPE in RTCIO_RTC_GPIO_PINn_REG. 0: no interrupt; 1: corresponding interrupt.">,
    ], "RTC GPIO interrupt status register">,
    Register<"RTC_GPIO_STATUS_W1TS", 0x1c, 32, [
      Field<"GPIO_STATUS_INT_W1TS", 10, 22, Write, "GPIO0 ~ 21 interrupt set register. If the value 1 is written to a bit here, the corresponding bit in RTCIO_GPIO_STATUS_INT will be set to 1. Recommended operation: use this register to set RTCIO_GPIO_STATUS_INT.">,
    ], "RTC GPIO interrupt status bit set register">,
    Register<"RTC_GPIO_STATUS_W1TC", 0x20, 32, [
      Field<"GPIO_STATUS_INT_W1TC", 10, 22, Write, "GPIO0 ~ 21 interrupt clear register. If the value 1 is written to a bit here, the corresponding bit in RTCIO_GPIO_STATUS_INT will be cleared. Recommended operation: use this register to clear RTCIO_GPIO_STATUS_INT.">,
    ], "RTC GPIO interrupt status bit clear register">,
    Register<"RTC_GPIO_IN", 0x24, 32, [
      Field<"GPIO_IN_NEXT", 10, 22, Read, "GPIO0 ~ 21 input value. Bit10 corresponds to GPIO0, bit11 corresponds to GPIO1, etc. Each bit represents a pad input value, 1 for high level, and 0 for low level.">,
    ], "RTC GPIO input register">,
    RepeatingRegister<"PIN", 22, 0x28, 32, [
      Field<"PAD_DRIVER", 2, 1, ReadWrite, "Pad driver selection. 0: normal output. 1: open drain.">,
      Field<"GPIO_PIN_INT_TYPE", 7, 3, ReadWrite, "GPIO interrupt type selection. 0: GPIO interrupt disabled. 1: rising edge trigger. 2: falling edge trigger. 3: any edge trigger. 4: low level trigger. 5: high level trigger.">,
      Field<"GPIO_PIN_WAKEUP_ENABLE", 10, 1, ReadWrite, "GPIO wake-up enable. This will only wake up ESP32-S2 from Light-sleep.">,
    ], "RTC configuration for pin %s">,
    Register<"RTC_DEBUG_SEL", 0x80, 32, [
      Field<"RTC_DEBUG_SEL0", 0, 5, ReadWrite>,
      Field<"RTC_DEBUG_SEL1", 5, 5, ReadWrite>,
      Field<"RTC_DEBUG_SEL2", 10, 5, ReadWrite>,
      Field<"RTC_DEBUG_SEL3", 15, 5, ReadWrite>,
      Field<"RTC_DEBUG_SEL4", 20, 5, ReadWrite>,
      Field<"RTC_DEBUG_12M_NO_GATING", 25, 1, ReadWrite>,
    ], "RTC debug select register">,
    RepeatingRegister<"TOUCH_PAD", 15, 0x84, 32, [
      Field<"FUN_IE", 13, 1, ReadWrite, "Input enable in normal execution.">,
      Field<"SLP_OE", 14, 1, ReadWrite, "Output enable in sleep mode.">,
      Field<"SLP_IE", 15, 1, ReadWrite, "Input enable in sleep mode.">,
      Field<"SLP_SEL", 16, 1, ReadWrite, "0: no sleep mode. 1: enable sleep mode.">,
      Field<"FUN_SEL", 17, 2, ReadWrite, "Function selection.">,
      Field<"MUX_SEL", 19, 1, ReadWrite, "Connect the RTC pad input to digital pad input. 0 is available.">,
      Field<"XPD", 20, 1, ReadWrite, "Touch sensor power on.">,
      Field<"TIE_OPT", 21, 1, ReadWrite, "The tie option of touch sensor. 0: tie low. 1: tie high.">,
      Field<"START", 22, 1, ReadWrite, "Start touch sensor.">,
      Field<"DAC", 23, 3, ReadWrite, "Touch sensor slope control. 3-bit for each touch pad, defaults to 0x4.">,
      Field<"RUE", 27, 1, ReadWrite, "Pull-down enable of the pad. 1: internal pull-down enabled. 0: internal pull-down disabled.">,
      Field<"RDE", 28, 1, ReadWrite, "Pull-up enable of the pad. 1: internal pull-up enabled. 0: internal pull-up disabled.">,
      Field<"DRV", 29, 2, ReadWrite, "Select the drive strength of the pad. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.">,
    ], "Touch pad %s configuration register">,
    Register<"XTAL_32P_PAD", 0xc0, 32, [
      Field<"X32P_FUN_IE", 13, 1, ReadWrite, "Input enable in normal execution.">,
      Field<"X32P_SLP_OE", 14, 1, ReadWrite, "output enable in sleep mode.">,
      Field<"X32P_SLP_IE", 15, 1, ReadWrite, "input enable in sleep mode.">,
      Field<"X32P_SLP_SEL", 16, 1, ReadWrite, "1: enable sleep mode. 0: no sleep mode.">,
      Field<"X32P_FUN_SEL", 17, 2, ReadWrite, "Function selection.">,
      Field<"X32P_MUX_SEL", 19, 1, ReadWrite, "1: use RTC GPIO. 0: use digital GPIO.">,
      Field<"X32P_RUE", 27, 1, ReadWrite, "Pull-down enable of the pad. 1: internal pull-down enabled. 0: internal pull-down disabled.">,
      Field<"X32P_RDE", 28, 1, ReadWrite, "Pull-up enable of the pad. 1: internal pull-up enabled. 0: internal pull-up disabled.">,
      Field<"X32P_DRV", 29, 2, ReadWrite, "Select the drive strength of the pad. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.">,
    ], "32KHz crystal P-pad configuration register">,
    Register<"XTAL_32N_PAD", 0xc4, 32, [
      Field<"X32N_FUN_IE", 13, 1, ReadWrite, "Input enable in normal execution.">,
      Field<"X32N_SLP_OE", 14, 1, ReadWrite, "Output enable in sleep mode.">,
      Field<"X32N_SLP_IE", 15, 1, ReadWrite, "Input enable in sleep mode.">,
      Field<"X32N_SLP_SEL", 16, 1, ReadWrite, "1: enable sleep mode. 0: no sleep mode.">,
      Field<"X32N_FUN_SEL", 17, 2, ReadWrite, "Function selection.">,
      Field<"X32N_MUX_SEL", 19, 1, ReadWrite, "1: use RTC GPIO. 0: use digital GPIO.">,
      Field<"X32N_RUE", 27, 1, ReadWrite, "Pull-down enable of the pad. 1: internal pull-down enabled. 0: internal pull-down disabled.">,
      Field<"X32N_RDE", 28, 1, ReadWrite, "Pull-up enable of the pad. 1: internal pull-up enabled. 0: internal pull-up disabled.">,
      Field<"X32N_DRV", 29, 2, ReadWrite, "Select the drive strength of the pad. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.">,
    ], "32KHz crystal N-pad configuration register">,
    Register<"PAD_DAC1", 0xc8, 32, [
      Field<"PDAC1_DAC", 3, 8, ReadWrite, "Configure DAC_1 output when RTCIO_PDAC1_DAC_XPD_FORCE is set to 1.">,
      Field<"PDAC1_XPD_DAC", 11, 1, ReadWrite, "When RTCIO_PDAC1_DAC_XPD_FORCE is set to 1, 1: enable DAC_1 output. 0: disable DAC_1 output.">,
      Field<"PDAC1_DAC_XPD_FORCE", 12, 1, ReadWrite, "1: use RTCIO_PDAC1_XPD_DAC to control DAC_1 output. 0: use SAR ADC FSM to control DAC_1 output.">,
      Field<"PDAC1_FUN_IE", 13, 1, ReadWrite, "Input enable in normal execution.">,
      Field<"PDAC1_SLP_OE", 14, 1, ReadWrite, "Output enable in sleep mode">,
      Field<"PDAC1_SLP_IE", 15, 1, ReadWrite, "Input enable in sleep mode">,
      Field<"PDAC1_SLP_SEL", 16, 1, ReadWrite, "1: enable sleep mode. 0: no sleep mode">,
      Field<"PDAC1_FUN_SEL", 17, 2, ReadWrite, "DAC_1 function selection.">,
      Field<"PDAC1_MUX_SEL", 19, 1, ReadWrite, "1: use RTC GPIO. 0: use digital GPIO">,
      Field<"PDAC1_RUE", 27, 1, ReadWrite, "Pull-down enable of the pad. 1: internal pull-down enabled. 0: internal pull-down disabled.">,
      Field<"PDAC1_RDE", 28, 1, ReadWrite, "Pull-up enable of the pad. 1: internal pull-up enabled. 0: internal pull-up disabled.">,
      Field<"PDAC1_DRV", 29, 2, ReadWrite, "Select the drive strength of the pad. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.">,
    ], "DAC1 configuration register">,
    Register<"PAD_DAC2", 0xcc, 32, [
      Field<"PDAC2_DAC", 3, 8, ReadWrite, "Configure DAC_2 output when RTCIO_PDAC2_DAC_XPD_FORCE is set to 1.">,
      Field<"PDAC2_XPD_DAC", 11, 1, ReadWrite, "When RTCIO_PDAC2_DAC_XPD_FORCE is set to 1, 1: enable DAC_2 output. 0: disable DAC_2 output.">,
      Field<"PDAC2_DAC_XPD_FORCE", 12, 1, ReadWrite, "1: use RTCIO_PDAC2_XPD_DAC to control DAC_2 output. 0: use SAR ADC FSM to control DAC_2 output.">,
      Field<"PDAC2_FUN_IE", 13, 1, ReadWrite, "Input enable in normal execution.">,
      Field<"PDAC2_SLP_OE", 14, 1, ReadWrite, "Output enable in sleep mode.">,
      Field<"PDAC2_SLP_IE", 15, 1, ReadWrite, "Input enable in sleep mode.">,
      Field<"PDAC2_SLP_SEL", 16, 1, ReadWrite, "1: enable sleep mode. 0: no sleep mode.">,
      Field<"PDAC2_FUN_SEL", 17, 2, ReadWrite, "DAC_2 function selection.">,
      Field<"PDAC2_MUX_SEL", 19, 1, ReadWrite, "1: use RTC GPIO. 0: use digital GPIO.">,
      Field<"PDAC2_RUE", 27, 1, ReadWrite, "Pull-down enable of the pad. 1: internal pull-down enabled. 0: internal pull-down disabled.">,
      Field<"PDAC2_RDE", 28, 1, ReadWrite, "Pull-up enable of the pad. 1: internal pull-up enabled. 0: internal pull-up disabled.">,
      Field<"PDAC2_DRV", 29, 2, ReadWrite, "Select the drive strength of the pad. 0: ~5 mA: 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.">,
    ], "DAC2 configuration register">,
    Register<"RTC_PAD19", 0xd0, 32, [
      Field<"FUN_IE", 13, 1, ReadWrite, "Input enable in normal execution.">,
      Field<"SLP_OE", 14, 1, ReadWrite, "Output enable in sleep mode.">,
      Field<"SLP_IE", 15, 1, ReadWrite, "Input enable in sleep mode.">,
      Field<"SLP_SEL", 16, 1, ReadWrite, "1: enable sleep mode. 0: no sleep mode">,
      Field<"FUN_SEL", 17, 2, ReadWrite, "Function selection.">,
      Field<"MUX_SEL", 19, 1, ReadWrite, "1: use RTC GPIO. 0: use digital GPIO.">,
      Field<"RUE", 27, 1, ReadWrite, "Pull-down enable of the pad. 1: internal pull-down enabled. 0: internal pull-down disabled.">,
      Field<"RDE", 28, 1, ReadWrite, "Pull-up enable of the pad. 1: internal pull-up enabled. 0: internal pull-up disabled.">,
      Field<"DRV", 29, 2, ReadWrite, "Select the drive strength of the pad. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.">,
    ], "Touch pad 19 configuration register">,
    Register<"RTC_PAD20", 0xd4, 32, [
      Field<"FUN_IE", 13, 1, ReadWrite, "Input enable in normal execution.">,
      Field<"SLP_OE", 14, 1, ReadWrite, "Output enable in sleep mode.">,
      Field<"SLP_IE", 15, 1, ReadWrite, "Input enable in sleep mode.">,
      Field<"SLP_SEL", 16, 1, ReadWrite, "1: enable sleep mode. 0: no sleep mode.">,
      Field<"FUN_SEL", 17, 2, ReadWrite, "Function selection.">,
      Field<"MUX_SEL", 19, 1, ReadWrite, "1: use RTC GPIO. 0: use digital GPIO.">,
      Field<"RUE", 27, 1, ReadWrite, "Pull-down enable of the pad. 1: internal pull-down enabled. 0: internal pull-down disabled.">,
      Field<"RDE", 28, 1, ReadWrite, "Pull-up enable of the pad. 1: internal pull-up enabled. 0: internal pull-up disabled.">,
      Field<"DRV", 29, 2, ReadWrite, "Select the drive strength of the pad. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.">,
    ], "Touch pad 20 configuration register">,
    Register<"RTC_PAD21", 0xd8, 32, [
      Field<"FUN_IE", 13, 1, ReadWrite, "Input enable in normal execution.">,
      Field<"SLP_OE", 14, 1, ReadWrite, "Output enable in sleep mode.">,
      Field<"SLP_IE", 15, 1, ReadWrite, "Input enable in sleep mode.">,
      Field<"SLP_SEL", 16, 1, ReadWrite, "1: enable sleep mode. 0: no sleep mode.">,
      Field<"FUN_SEL", 17, 2, ReadWrite, "Function selection.">,
      Field<"MUX_SEL", 19, 1, ReadWrite, "1: use RTC GPIO. 0: use digital GPIO.">,
      Field<"RUE", 27, 1, ReadWrite, "Pull-down enable of the pad. 1: internal pull-down enabled. 0: internal pull-down disabled.">,
      Field<"RDE", 28, 1, ReadWrite, "Pull-up enable of the pad. 1: internal pull-up enabled. 0: internal pull-up disabled.">,
      Field<"DRV", 29, 2, ReadWrite, "Select the drive strength of the pad. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.">,
    ], "Touch pad 21 configuration register">,
    Register<"EXT_WAKEUP0", 0xdc, 32, [
      Field<"SEL", 27, 5, ReadWrite, "GPIO[0-17] can be used to wake up the chip when the chip is in the sleep mode. This register prompts the pad source to wake up the chip when the latter is indeep/light sleep mode. 0: select GPIO0; 1: select GPIO2, etc">,
    ], "External wake up configuration register">,
    Register<"XTL_EXT_CTR", 0xe0, 32, [
      Field<"SEL", 27, 5, ReadWrite, "Select the external crystal power down enable source to get into sleep mode. 0: select GPIO0. 1: select GPIO1, etc. The input value on this pin XOR RTC_CNTL_EXT_XTL_CONF_REG[30] is the crystal power down enable signal.">,
    ], "Crystal power down enable GPIO source">,
    Register<"SAR_I2C_IO", 0xe4, 32, [
      Field<"SAR_DEBUG_BIT_SEL", 23, 5, ReadWrite>,
      Field<"SAR_I2C_SCL_SEL", 28, 2, ReadWrite, "Selects a pad the RTC I2C SCL signal connects to. 0: use TOUCH PAD0. 1: use TOUCH PAD2.">,
      Field<"SAR_I2C_SDA_SEL", 30, 2, ReadWrite, "Selects a pad the RTC I2C SDA signal connects to. 0: use TOUCH PAD1. 1: use TOUCH PAD3.">,
    ], "RTC I2C pad selection">,
    Register<"RTC_IO_TOUCH_CTRL", 0xe8, 32, [
      Field<"IO_TOUCH_BUFSEL", 0, 4, ReadWrite>,
      Field<"IO_TOUCH_BUFMODE", 4, 1, ReadWrite>,
    ], "Touch control register">,
    Register<"RTC_IO_DATE", 0x1fc, 32, [
      Field<"IO_DATE", 0, 28, ReadWrite, "Version control register">,
    ], "Version control register">,
  ];
}

class RTC_IOInstance<string Name, int Base> : PeripheralInstance<Name, Base, RTC_IOPeripheral>;
def RTC_IO : RTC_IOInstance<"RTC_IO", 0x3f408400>;

#endif // _PERIPHERALS_RTC_IO_TD
