#ifndef _PERIPHERALS_PWM_TD
#define _PERIPHERALS_PWM_TD

include "base.td"

def PWMPeripheral : PeripheralType<"PWM", "Simple PWM"> {
  let accessWidth = 32;
  let registers = [
    Register<"CH0_CSR", 0x0, 32, [
      Field<"EN", 0, 1, ReadWrite, "Enable the PWM channel.">,
      Field<"PH_CORRECT", 1, 1, ReadWrite, "1: Enable phase-correct modulation. 0: Trailing-edge">,
      Field<"A_INV", 2, 1, ReadWrite, "Invert output A">,
      Field<"B_INV", 3, 1, ReadWrite, "Invert output B">,
      Field<"DIVMODE", 4, 2, ReadWrite, "", [
        Enum<"div", 0, "Free-running counting at rate dictated by fractional divider">,
        Enum<"level", 1, "Fractional divider operation is gated by the PWM B pin.">,
        Enum<"rise", 2, "Counter advances with each rising edge of the PWM B pin.">,
        Enum<"fall", 3, "Counter advances with each falling edge of the PWM B pin.">,
      ]>,
      Field<"PH_RET", 6, 1, ReadWriteOneToSet, "Retard the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running.">,
      Field<"PH_ADV", 7, 1, ReadWriteOneToSet, "Advance the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running at less than full speed (div_int + div_frac / 16 > 1)">,
    ], "Control and status register">,
    Register<"CH0_DIV", 0x4, 32, [
      Field<"FRAC", 0, 4, ReadWrite>,
      Field<"INT", 4, 8, ReadWrite>,
    ], "INT and FRAC form a fixed-point fractional number. Counting rate is system clock frequency divided by this number. Fractional division uses simple 1st-order sigma-delta.">,
    Register<"CH0_CTR", 0x8, 32, [
      Field<"CH0_CTR", 0, 16, ReadWrite>,
    ], "Direct access to the PWM counter">,
    Register<"CH0_CC", 0xc, 32, [
      Field<"A", 0, 16, ReadWrite>,
      Field<"B", 16, 16, ReadWrite>,
    ], "Counter compare values">,
    Register<"CH0_TOP", 0x10, 32, [
      Field<"CH0_TOP", 0, 16, ReadWrite>,
    ], "Counter wrap value">,
    Register<"CH1_CSR", 0x14, 32, [
      Field<"EN", 0, 1, ReadWrite, "Enable the PWM channel.">,
      Field<"PH_CORRECT", 1, 1, ReadWrite, "1: Enable phase-correct modulation. 0: Trailing-edge">,
      Field<"A_INV", 2, 1, ReadWrite, "Invert output A">,
      Field<"B_INV", 3, 1, ReadWrite, "Invert output B">,
      Field<"DIVMODE", 4, 2, ReadWrite, "", [
        Enum<"div", 0, "Free-running counting at rate dictated by fractional divider">,
        Enum<"level", 1, "Fractional divider operation is gated by the PWM B pin.">,
        Enum<"rise", 2, "Counter advances with each rising edge of the PWM B pin.">,
        Enum<"fall", 3, "Counter advances with each falling edge of the PWM B pin.">,
      ]>,
      Field<"PH_RET", 6, 1, ReadWriteOneToSet, "Retard the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running.">,
      Field<"PH_ADV", 7, 1, ReadWriteOneToSet, "Advance the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running at less than full speed (div_int + div_frac / 16 > 1)">,
    ], "Control and status register">,
    Register<"CH1_DIV", 0x18, 32, [
      Field<"FRAC", 0, 4, ReadWrite>,
      Field<"INT", 4, 8, ReadWrite>,
    ], "INT and FRAC form a fixed-point fractional number. Counting rate is system clock frequency divided by this number. Fractional division uses simple 1st-order sigma-delta.">,
    Register<"CH1_CTR", 0x1c, 32, [
      Field<"CH1_CTR", 0, 16, ReadWrite>,
    ], "Direct access to the PWM counter">,
    Register<"CH1_CC", 0x20, 32, [
      Field<"A", 0, 16, ReadWrite>,
      Field<"B", 16, 16, ReadWrite>,
    ], "Counter compare values">,
    Register<"CH1_TOP", 0x24, 32, [
      Field<"CH1_TOP", 0, 16, ReadWrite>,
    ], "Counter wrap value">,
    Register<"CH2_CSR", 0x28, 32, [
      Field<"EN", 0, 1, ReadWrite, "Enable the PWM channel.">,
      Field<"PH_CORRECT", 1, 1, ReadWrite, "1: Enable phase-correct modulation. 0: Trailing-edge">,
      Field<"A_INV", 2, 1, ReadWrite, "Invert output A">,
      Field<"B_INV", 3, 1, ReadWrite, "Invert output B">,
      Field<"DIVMODE", 4, 2, ReadWrite, "", [
        Enum<"div", 0, "Free-running counting at rate dictated by fractional divider">,
        Enum<"level", 1, "Fractional divider operation is gated by the PWM B pin.">,
        Enum<"rise", 2, "Counter advances with each rising edge of the PWM B pin.">,
        Enum<"fall", 3, "Counter advances with each falling edge of the PWM B pin.">,
      ]>,
      Field<"PH_RET", 6, 1, ReadWriteOneToSet, "Retard the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running.">,
      Field<"PH_ADV", 7, 1, ReadWriteOneToSet, "Advance the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running at less than full speed (div_int + div_frac / 16 > 1)">,
    ], "Control and status register">,
    Register<"CH2_DIV", 0x2c, 32, [
      Field<"FRAC", 0, 4, ReadWrite>,
      Field<"INT", 4, 8, ReadWrite>,
    ], "INT and FRAC form a fixed-point fractional number. Counting rate is system clock frequency divided by this number. Fractional division uses simple 1st-order sigma-delta.">,
    Register<"CH2_CTR", 0x30, 32, [
      Field<"CH2_CTR", 0, 16, ReadWrite>,
    ], "Direct access to the PWM counter">,
    Register<"CH2_CC", 0x34, 32, [
      Field<"A", 0, 16, ReadWrite>,
      Field<"B", 16, 16, ReadWrite>,
    ], "Counter compare values">,
    Register<"CH2_TOP", 0x38, 32, [
      Field<"CH2_TOP", 0, 16, ReadWrite>,
    ], "Counter wrap value">,
    Register<"CH3_CSR", 0x3c, 32, [
      Field<"EN", 0, 1, ReadWrite, "Enable the PWM channel.">,
      Field<"PH_CORRECT", 1, 1, ReadWrite, "1: Enable phase-correct modulation. 0: Trailing-edge">,
      Field<"A_INV", 2, 1, ReadWrite, "Invert output A">,
      Field<"B_INV", 3, 1, ReadWrite, "Invert output B">,
      Field<"DIVMODE", 4, 2, ReadWrite, "", [
        Enum<"div", 0, "Free-running counting at rate dictated by fractional divider">,
        Enum<"level", 1, "Fractional divider operation is gated by the PWM B pin.">,
        Enum<"rise", 2, "Counter advances with each rising edge of the PWM B pin.">,
        Enum<"fall", 3, "Counter advances with each falling edge of the PWM B pin.">,
      ]>,
      Field<"PH_RET", 6, 1, ReadWriteOneToSet, "Retard the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running.">,
      Field<"PH_ADV", 7, 1, ReadWriteOneToSet, "Advance the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running at less than full speed (div_int + div_frac / 16 > 1)">,
    ], "Control and status register">,
    Register<"CH3_DIV", 0x40, 32, [
      Field<"FRAC", 0, 4, ReadWrite>,
      Field<"INT", 4, 8, ReadWrite>,
    ], "INT and FRAC form a fixed-point fractional number. Counting rate is system clock frequency divided by this number. Fractional division uses simple 1st-order sigma-delta.">,
    Register<"CH3_CTR", 0x44, 32, [
      Field<"CH3_CTR", 0, 16, ReadWrite>,
    ], "Direct access to the PWM counter">,
    Register<"CH3_CC", 0x48, 32, [
      Field<"A", 0, 16, ReadWrite>,
      Field<"B", 16, 16, ReadWrite>,
    ], "Counter compare values">,
    Register<"CH3_TOP", 0x4c, 32, [
      Field<"CH3_TOP", 0, 16, ReadWrite>,
    ], "Counter wrap value">,
    Register<"CH4_CSR", 0x50, 32, [
      Field<"EN", 0, 1, ReadWrite, "Enable the PWM channel.">,
      Field<"PH_CORRECT", 1, 1, ReadWrite, "1: Enable phase-correct modulation. 0: Trailing-edge">,
      Field<"A_INV", 2, 1, ReadWrite, "Invert output A">,
      Field<"B_INV", 3, 1, ReadWrite, "Invert output B">,
      Field<"DIVMODE", 4, 2, ReadWrite, "", [
        Enum<"div", 0, "Free-running counting at rate dictated by fractional divider">,
        Enum<"level", 1, "Fractional divider operation is gated by the PWM B pin.">,
        Enum<"rise", 2, "Counter advances with each rising edge of the PWM B pin.">,
        Enum<"fall", 3, "Counter advances with each falling edge of the PWM B pin.">,
      ]>,
      Field<"PH_RET", 6, 1, ReadWriteOneToSet, "Retard the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running.">,
      Field<"PH_ADV", 7, 1, ReadWriteOneToSet, "Advance the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running at less than full speed (div_int + div_frac / 16 > 1)">,
    ], "Control and status register">,
    Register<"CH4_DIV", 0x54, 32, [
      Field<"FRAC", 0, 4, ReadWrite>,
      Field<"INT", 4, 8, ReadWrite>,
    ], "INT and FRAC form a fixed-point fractional number. Counting rate is system clock frequency divided by this number. Fractional division uses simple 1st-order sigma-delta.">,
    Register<"CH4_CTR", 0x58, 32, [
      Field<"CH4_CTR", 0, 16, ReadWrite>,
    ], "Direct access to the PWM counter">,
    Register<"CH4_CC", 0x5c, 32, [
      Field<"A", 0, 16, ReadWrite>,
      Field<"B", 16, 16, ReadWrite>,
    ], "Counter compare values">,
    Register<"CH4_TOP", 0x60, 32, [
      Field<"CH4_TOP", 0, 16, ReadWrite>,
    ], "Counter wrap value">,
    Register<"CH5_CSR", 0x64, 32, [
      Field<"EN", 0, 1, ReadWrite, "Enable the PWM channel.">,
      Field<"PH_CORRECT", 1, 1, ReadWrite, "1: Enable phase-correct modulation. 0: Trailing-edge">,
      Field<"A_INV", 2, 1, ReadWrite, "Invert output A">,
      Field<"B_INV", 3, 1, ReadWrite, "Invert output B">,
      Field<"DIVMODE", 4, 2, ReadWrite, "", [
        Enum<"div", 0, "Free-running counting at rate dictated by fractional divider">,
        Enum<"level", 1, "Fractional divider operation is gated by the PWM B pin.">,
        Enum<"rise", 2, "Counter advances with each rising edge of the PWM B pin.">,
        Enum<"fall", 3, "Counter advances with each falling edge of the PWM B pin.">,
      ]>,
      Field<"PH_RET", 6, 1, ReadWriteOneToSet, "Retard the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running.">,
      Field<"PH_ADV", 7, 1, ReadWriteOneToSet, "Advance the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running at less than full speed (div_int + div_frac / 16 > 1)">,
    ], "Control and status register">,
    Register<"CH5_DIV", 0x68, 32, [
      Field<"FRAC", 0, 4, ReadWrite>,
      Field<"INT", 4, 8, ReadWrite>,
    ], "INT and FRAC form a fixed-point fractional number. Counting rate is system clock frequency divided by this number. Fractional division uses simple 1st-order sigma-delta.">,
    Register<"CH5_CTR", 0x6c, 32, [
      Field<"CH5_CTR", 0, 16, ReadWrite>,
    ], "Direct access to the PWM counter">,
    Register<"CH5_CC", 0x70, 32, [
      Field<"A", 0, 16, ReadWrite>,
      Field<"B", 16, 16, ReadWrite>,
    ], "Counter compare values">,
    Register<"CH5_TOP", 0x74, 32, [
      Field<"CH5_TOP", 0, 16, ReadWrite>,
    ], "Counter wrap value">,
    Register<"CH6_CSR", 0x78, 32, [
      Field<"EN", 0, 1, ReadWrite, "Enable the PWM channel.">,
      Field<"PH_CORRECT", 1, 1, ReadWrite, "1: Enable phase-correct modulation. 0: Trailing-edge">,
      Field<"A_INV", 2, 1, ReadWrite, "Invert output A">,
      Field<"B_INV", 3, 1, ReadWrite, "Invert output B">,
      Field<"DIVMODE", 4, 2, ReadWrite, "", [
        Enum<"div", 0, "Free-running counting at rate dictated by fractional divider">,
        Enum<"level", 1, "Fractional divider operation is gated by the PWM B pin.">,
        Enum<"rise", 2, "Counter advances with each rising edge of the PWM B pin.">,
        Enum<"fall", 3, "Counter advances with each falling edge of the PWM B pin.">,
      ]>,
      Field<"PH_RET", 6, 1, ReadWriteOneToSet, "Retard the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running.">,
      Field<"PH_ADV", 7, 1, ReadWriteOneToSet, "Advance the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running at less than full speed (div_int + div_frac / 16 > 1)">,
    ], "Control and status register">,
    Register<"CH6_DIV", 0x7c, 32, [
      Field<"FRAC", 0, 4, ReadWrite>,
      Field<"INT", 4, 8, ReadWrite>,
    ], "INT and FRAC form a fixed-point fractional number. Counting rate is system clock frequency divided by this number. Fractional division uses simple 1st-order sigma-delta.">,
    Register<"CH6_CTR", 0x80, 32, [
      Field<"CH6_CTR", 0, 16, ReadWrite>,
    ], "Direct access to the PWM counter">,
    Register<"CH6_CC", 0x84, 32, [
      Field<"A", 0, 16, ReadWrite>,
      Field<"B", 16, 16, ReadWrite>,
    ], "Counter compare values">,
    Register<"CH6_TOP", 0x88, 32, [
      Field<"CH6_TOP", 0, 16, ReadWrite>,
    ], "Counter wrap value">,
    Register<"CH7_CSR", 0x8c, 32, [
      Field<"EN", 0, 1, ReadWrite, "Enable the PWM channel.">,
      Field<"PH_CORRECT", 1, 1, ReadWrite, "1: Enable phase-correct modulation. 0: Trailing-edge">,
      Field<"A_INV", 2, 1, ReadWrite, "Invert output A">,
      Field<"B_INV", 3, 1, ReadWrite, "Invert output B">,
      Field<"DIVMODE", 4, 2, ReadWrite, "", [
        Enum<"div", 0, "Free-running counting at rate dictated by fractional divider">,
        Enum<"level", 1, "Fractional divider operation is gated by the PWM B pin.">,
        Enum<"rise", 2, "Counter advances with each rising edge of the PWM B pin.">,
        Enum<"fall", 3, "Counter advances with each falling edge of the PWM B pin.">,
      ]>,
      Field<"PH_RET", 6, 1, ReadWriteOneToSet, "Retard the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running.">,
      Field<"PH_ADV", 7, 1, ReadWriteOneToSet, "Advance the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running at less than full speed (div_int + div_frac / 16 > 1)">,
    ], "Control and status register">,
    Register<"CH7_DIV", 0x90, 32, [
      Field<"FRAC", 0, 4, ReadWrite>,
      Field<"INT", 4, 8, ReadWrite>,
    ], "INT and FRAC form a fixed-point fractional number. Counting rate is system clock frequency divided by this number. Fractional division uses simple 1st-order sigma-delta.">,
    Register<"CH7_CTR", 0x94, 32, [
      Field<"CH7_CTR", 0, 16, ReadWrite>,
    ], "Direct access to the PWM counter">,
    Register<"CH7_CC", 0x98, 32, [
      Field<"A", 0, 16, ReadWrite>,
      Field<"B", 16, 16, ReadWrite>,
    ], "Counter compare values">,
    Register<"CH7_TOP", 0x9c, 32, [
      Field<"CH7_TOP", 0, 16, ReadWrite>,
    ], "Counter wrap value">,
    Register<"CH8_CSR", 0xa0, 32, [
      Field<"EN", 0, 1, ReadWrite, "Enable the PWM channel.">,
      Field<"PH_CORRECT", 1, 1, ReadWrite, "1: Enable phase-correct modulation. 0: Trailing-edge">,
      Field<"A_INV", 2, 1, ReadWrite, "Invert output A">,
      Field<"B_INV", 3, 1, ReadWrite, "Invert output B">,
      Field<"DIVMODE", 4, 2, ReadWrite, "", [
        Enum<"div", 0, "Free-running counting at rate dictated by fractional divider">,
        Enum<"level", 1, "Fractional divider operation is gated by the PWM B pin.">,
        Enum<"rise", 2, "Counter advances with each rising edge of the PWM B pin.">,
        Enum<"fall", 3, "Counter advances with each falling edge of the PWM B pin.">,
      ]>,
      Field<"PH_RET", 6, 1, ReadWriteOneToSet, "Retard the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running.">,
      Field<"PH_ADV", 7, 1, ReadWriteOneToSet, "Advance the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running at less than full speed (div_int + div_frac / 16 > 1)">,
    ], "Control and status register">,
    Register<"CH8_DIV", 0xa4, 32, [
      Field<"FRAC", 0, 4, ReadWrite>,
      Field<"INT", 4, 8, ReadWrite>,
    ], "INT and FRAC form a fixed-point fractional number. Counting rate is system clock frequency divided by this number. Fractional division uses simple 1st-order sigma-delta.">,
    Register<"CH8_CTR", 0xa8, 32, [
      Field<"CH8_CTR", 0, 16, ReadWrite>,
    ], "Direct access to the PWM counter">,
    Register<"CH8_CC", 0xac, 32, [
      Field<"A", 0, 16, ReadWrite>,
      Field<"B", 16, 16, ReadWrite>,
    ], "Counter compare values">,
    Register<"CH8_TOP", 0xb0, 32, [
      Field<"CH8_TOP", 0, 16, ReadWrite>,
    ], "Counter wrap value">,
    Register<"CH9_CSR", 0xb4, 32, [
      Field<"EN", 0, 1, ReadWrite, "Enable the PWM channel.">,
      Field<"PH_CORRECT", 1, 1, ReadWrite, "1: Enable phase-correct modulation. 0: Trailing-edge">,
      Field<"A_INV", 2, 1, ReadWrite, "Invert output A">,
      Field<"B_INV", 3, 1, ReadWrite, "Invert output B">,
      Field<"DIVMODE", 4, 2, ReadWrite, "", [
        Enum<"div", 0, "Free-running counting at rate dictated by fractional divider">,
        Enum<"level", 1, "Fractional divider operation is gated by the PWM B pin.">,
        Enum<"rise", 2, "Counter advances with each rising edge of the PWM B pin.">,
        Enum<"fall", 3, "Counter advances with each falling edge of the PWM B pin.">,
      ]>,
      Field<"PH_RET", 6, 1, ReadWriteOneToSet, "Retard the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running.">,
      Field<"PH_ADV", 7, 1, ReadWriteOneToSet, "Advance the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running at less than full speed (div_int + div_frac / 16 > 1)">,
    ], "Control and status register">,
    Register<"CH9_DIV", 0xb8, 32, [
      Field<"FRAC", 0, 4, ReadWrite>,
      Field<"INT", 4, 8, ReadWrite>,
    ], "INT and FRAC form a fixed-point fractional number. Counting rate is system clock frequency divided by this number. Fractional division uses simple 1st-order sigma-delta.">,
    Register<"CH9_CTR", 0xbc, 32, [
      Field<"CH9_CTR", 0, 16, ReadWrite>,
    ], "Direct access to the PWM counter">,
    Register<"CH9_CC", 0xc0, 32, [
      Field<"A", 0, 16, ReadWrite>,
      Field<"B", 16, 16, ReadWrite>,
    ], "Counter compare values">,
    Register<"CH9_TOP", 0xc4, 32, [
      Field<"CH9_TOP", 0, 16, ReadWrite>,
    ], "Counter wrap value">,
    Register<"CH10_CSR", 0xc8, 32, [
      Field<"EN", 0, 1, ReadWrite, "Enable the PWM channel.">,
      Field<"PH_CORRECT", 1, 1, ReadWrite, "1: Enable phase-correct modulation. 0: Trailing-edge">,
      Field<"A_INV", 2, 1, ReadWrite, "Invert output A">,
      Field<"B_INV", 3, 1, ReadWrite, "Invert output B">,
      Field<"DIVMODE", 4, 2, ReadWrite, "", [
        Enum<"div", 0, "Free-running counting at rate dictated by fractional divider">,
        Enum<"level", 1, "Fractional divider operation is gated by the PWM B pin.">,
        Enum<"rise", 2, "Counter advances with each rising edge of the PWM B pin.">,
        Enum<"fall", 3, "Counter advances with each falling edge of the PWM B pin.">,
      ]>,
      Field<"PH_RET", 6, 1, ReadWriteOneToSet, "Retard the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running.">,
      Field<"PH_ADV", 7, 1, ReadWriteOneToSet, "Advance the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running at less than full speed (div_int + div_frac / 16 > 1)">,
    ], "Control and status register">,
    Register<"CH10_DIV", 0xcc, 32, [
      Field<"FRAC", 0, 4, ReadWrite>,
      Field<"INT", 4, 8, ReadWrite>,
    ], "INT and FRAC form a fixed-point fractional number. Counting rate is system clock frequency divided by this number. Fractional division uses simple 1st-order sigma-delta.">,
    Register<"CH10_CTR", 0xd0, 32, [
      Field<"CH10_CTR", 0, 16, ReadWrite>,
    ], "Direct access to the PWM counter">,
    Register<"CH10_CC", 0xd4, 32, [
      Field<"A", 0, 16, ReadWrite>,
      Field<"B", 16, 16, ReadWrite>,
    ], "Counter compare values">,
    Register<"CH10_TOP", 0xd8, 32, [
      Field<"CH10_TOP", 0, 16, ReadWrite>,
    ], "Counter wrap value">,
    Register<"CH11_CSR", 0xdc, 32, [
      Field<"EN", 0, 1, ReadWrite, "Enable the PWM channel.">,
      Field<"PH_CORRECT", 1, 1, ReadWrite, "1: Enable phase-correct modulation. 0: Trailing-edge">,
      Field<"A_INV", 2, 1, ReadWrite, "Invert output A">,
      Field<"B_INV", 3, 1, ReadWrite, "Invert output B">,
      Field<"DIVMODE", 4, 2, ReadWrite, "", [
        Enum<"div", 0, "Free-running counting at rate dictated by fractional divider">,
        Enum<"level", 1, "Fractional divider operation is gated by the PWM B pin.">,
        Enum<"rise", 2, "Counter advances with each rising edge of the PWM B pin.">,
        Enum<"fall", 3, "Counter advances with each falling edge of the PWM B pin.">,
      ]>,
      Field<"PH_RET", 6, 1, ReadWriteOneToSet, "Retard the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running.">,
      Field<"PH_ADV", 7, 1, ReadWriteOneToSet, "Advance the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running at less than full speed (div_int + div_frac / 16 > 1)">,
    ], "Control and status register">,
    Register<"CH11_DIV", 0xe0, 32, [
      Field<"FRAC", 0, 4, ReadWrite>,
      Field<"INT", 4, 8, ReadWrite>,
    ], "INT and FRAC form a fixed-point fractional number. Counting rate is system clock frequency divided by this number. Fractional division uses simple 1st-order sigma-delta.">,
    Register<"CH11_CTR", 0xe4, 32, [
      Field<"CH11_CTR", 0, 16, ReadWrite>,
    ], "Direct access to the PWM counter">,
    Register<"CH11_CC", 0xe8, 32, [
      Field<"A", 0, 16, ReadWrite>,
      Field<"B", 16, 16, ReadWrite>,
    ], "Counter compare values">,
    Register<"CH11_TOP", 0xec, 32, [
      Field<"CH11_TOP", 0, 16, ReadWrite>,
    ], "Counter wrap value">,
    Register<"EN", 0xf0, 32, [
      Field<"CH0", 0, 1, ReadWrite>,
      Field<"CH1", 1, 1, ReadWrite>,
      Field<"CH2", 2, 1, ReadWrite>,
      Field<"CH3", 3, 1, ReadWrite>,
      Field<"CH4", 4, 1, ReadWrite>,
      Field<"CH5", 5, 1, ReadWrite>,
      Field<"CH6", 6, 1, ReadWrite>,
      Field<"CH7", 7, 1, ReadWrite>,
      Field<"CH8", 8, 1, ReadWrite>,
      Field<"CH9", 9, 1, ReadWrite>,
      Field<"CH10", 10, 1, ReadWrite>,
      Field<"CH11", 11, 1, ReadWrite>,
    ], "This register aliases the CSR_EN bits for all channels. Writing to this register allows multiple channels to be enabled or disabled simultaneously, so they can run in perfect sync. For each channel, there is only one physical EN register bit, which can be accessed through here or CHx_CSR.">,
    Register<"INTR", 0xf4, 32, [
      Field<"CH0", 0, 1, ReadWriteOneToClear>,
      Field<"CH1", 1, 1, ReadWriteOneToClear>,
      Field<"CH2", 2, 1, ReadWriteOneToClear>,
      Field<"CH3", 3, 1, ReadWriteOneToClear>,
      Field<"CH4", 4, 1, ReadWriteOneToClear>,
      Field<"CH5", 5, 1, ReadWriteOneToClear>,
      Field<"CH6", 6, 1, ReadWriteOneToClear>,
      Field<"CH7", 7, 1, ReadWriteOneToClear>,
      Field<"CH8", 8, 1, ReadWriteOneToClear>,
      Field<"CH9", 9, 1, ReadWriteOneToClear>,
      Field<"CH10", 10, 1, ReadWriteOneToClear>,
      Field<"CH11", 11, 1, ReadWriteOneToClear>,
    ], "Raw Interrupts">,
    Register<"IRQ0_INTE", 0xf8, 32, [
      Field<"CH0", 0, 1, ReadWrite>,
      Field<"CH1", 1, 1, ReadWrite>,
      Field<"CH2", 2, 1, ReadWrite>,
      Field<"CH3", 3, 1, ReadWrite>,
      Field<"CH4", 4, 1, ReadWrite>,
      Field<"CH5", 5, 1, ReadWrite>,
      Field<"CH6", 6, 1, ReadWrite>,
      Field<"CH7", 7, 1, ReadWrite>,
      Field<"CH8", 8, 1, ReadWrite>,
      Field<"CH9", 9, 1, ReadWrite>,
      Field<"CH10", 10, 1, ReadWrite>,
      Field<"CH11", 11, 1, ReadWrite>,
    ], "Interrupt Enable for irq0">,
    Register<"IRQ0_INTF", 0xfc, 32, [
      Field<"CH0", 0, 1, ReadWrite>,
      Field<"CH1", 1, 1, ReadWrite>,
      Field<"CH2", 2, 1, ReadWrite>,
      Field<"CH3", 3, 1, ReadWrite>,
      Field<"CH4", 4, 1, ReadWrite>,
      Field<"CH5", 5, 1, ReadWrite>,
      Field<"CH6", 6, 1, ReadWrite>,
      Field<"CH7", 7, 1, ReadWrite>,
      Field<"CH8", 8, 1, ReadWrite>,
      Field<"CH9", 9, 1, ReadWrite>,
      Field<"CH10", 10, 1, ReadWrite>,
      Field<"CH11", 11, 1, ReadWrite>,
    ], "Interrupt Force for irq0">,
    Register<"IRQ0_INTS", 0x100, 32, [
      Field<"CH0", 0, 1, Read>,
      Field<"CH1", 1, 1, Read>,
      Field<"CH2", 2, 1, Read>,
      Field<"CH3", 3, 1, Read>,
      Field<"CH4", 4, 1, Read>,
      Field<"CH5", 5, 1, Read>,
      Field<"CH6", 6, 1, Read>,
      Field<"CH7", 7, 1, Read>,
      Field<"CH8", 8, 1, Read>,
      Field<"CH9", 9, 1, Read>,
      Field<"CH10", 10, 1, Read>,
      Field<"CH11", 11, 1, Read>,
    ], "Interrupt status after masking & forcing for irq0">,
    Register<"IRQ1_INTE", 0x104, 32, [
      Field<"CH0", 0, 1, ReadWrite>,
      Field<"CH1", 1, 1, ReadWrite>,
      Field<"CH2", 2, 1, ReadWrite>,
      Field<"CH3", 3, 1, ReadWrite>,
      Field<"CH4", 4, 1, ReadWrite>,
      Field<"CH5", 5, 1, ReadWrite>,
      Field<"CH6", 6, 1, ReadWrite>,
      Field<"CH7", 7, 1, ReadWrite>,
      Field<"CH8", 8, 1, ReadWrite>,
      Field<"CH9", 9, 1, ReadWrite>,
      Field<"CH10", 10, 1, ReadWrite>,
      Field<"CH11", 11, 1, ReadWrite>,
    ], "Interrupt Enable for irq1">,
    Register<"IRQ1_INTF", 0x108, 32, [
      Field<"CH0", 0, 1, ReadWrite>,
      Field<"CH1", 1, 1, ReadWrite>,
      Field<"CH2", 2, 1, ReadWrite>,
      Field<"CH3", 3, 1, ReadWrite>,
      Field<"CH4", 4, 1, ReadWrite>,
      Field<"CH5", 5, 1, ReadWrite>,
      Field<"CH6", 6, 1, ReadWrite>,
      Field<"CH7", 7, 1, ReadWrite>,
      Field<"CH8", 8, 1, ReadWrite>,
      Field<"CH9", 9, 1, ReadWrite>,
      Field<"CH10", 10, 1, ReadWrite>,
      Field<"CH11", 11, 1, ReadWrite>,
    ], "Interrupt Force for irq1">,
    Register<"IRQ1_INTS", 0x10c, 32, [
      Field<"CH0", 0, 1, Read>,
      Field<"CH1", 1, 1, Read>,
      Field<"CH2", 2, 1, Read>,
      Field<"CH3", 3, 1, Read>,
      Field<"CH4", 4, 1, Read>,
      Field<"CH5", 5, 1, Read>,
      Field<"CH6", 6, 1, Read>,
      Field<"CH7", 7, 1, Read>,
      Field<"CH8", 8, 1, Read>,
      Field<"CH9", 9, 1, Read>,
      Field<"CH10", 10, 1, Read>,
      Field<"CH11", 11, 1, Read>,
    ], "Interrupt status after masking & forcing for irq1">,
  ];
}

class PWMInstance<string Name, int Base> : PeripheralInstance<Name, Base, PWMPeripheral>;
def PWM : PWMInstance<"PWM", 0x400a8000>;

#endif // _PERIPHERALS_PWM_TD
