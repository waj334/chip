#ifndef _PERIPHERALS_SIO_TD
#define _PERIPHERALS_SIO_TD

include "base.td"

def SIOPeripheral : PeripheralType<"SIO", "Single-cycle IO block Provides core-local and inter-core hardware for the two processors, with single-cycle access."> {
  let accessWidth = 32;
  let registers = [
    Register<"CPUID", 0x0, 32, [
      Field<"CPUID", 0, 32, Read, "Value is 0 when read from processor core 0, and 1 when read from processor core 1.">,
    ], "Processor core identifier">,
    Register<"GPIO_IN", 0x4, 32, [
      Field<"GPIO_IN", 0, 32, Read>,
    ], "Input value for GPIO0...31. In the Non-secure SIO, Secure-only GPIOs (as per ACCESSCTRL) appear as zero.">,
    Register<"GPIO_HI_IN", 0x8, 32, [
      Field<"GPIO", 0, 16, Read, "Input value on GPIO32...47">,
      Field<"USB_DP", 24, 1, Read, "Input value on USB D+ pin">,
      Field<"USB_DM", 25, 1, Read, "Input value on USB D- pin">,
      Field<"QSPI_SCK", 26, 1, Read, "Input value on QSPI SCK pin">,
      Field<"QSPI_CSN", 27, 1, Read, "Input value on QSPI CSn pin">,
      Field<"QSPI_SD", 28, 4, Read, "Input value on QSPI SD0 (MOSI), SD1 (MISO), SD2 and SD3 pins">,
    ], "Input value on GPIO32...47, QSPI IOs and USB pins In the Non-secure SIO, Secure-only GPIOs (as per ACCESSCTRL) appear as zero.">,
    Register<"GPIO_OUT", 0x10, 32, [
      Field<"GPIO_OUT", 0, 32, ReadWrite, "Set output level (1/0 -> high/low) for GPIO0...31. Reading back gives the last value written, NOT the input value from the pins. If core 0 and core 1 both write to GPIO_OUT simultaneously (or to a SET/CLR/XOR alias), the result is as though the write from core 0 took place first, and the write from core 1 was then applied to that intermediate result. In the Non-secure SIO, Secure-only GPIOs (as per ACCESSCTRL) ignore writes, and their output status reads back as zero. This is also true for SET/CLR/XOR aliases of this register.">,
    ], "GPIO0...31 output value">,
    Register<"GPIO_HI_OUT", 0x14, 32, [
      Field<"GPIO", 0, 16, ReadWrite, "Output value for GPIO32...47">,
      Field<"USB_DP", 24, 1, ReadWrite, "Output value for USB D+ pin">,
      Field<"USB_DM", 25, 1, ReadWrite, "Output value for USB D- pin">,
      Field<"QSPI_SCK", 26, 1, ReadWrite, "Output value for QSPI SCK pin">,
      Field<"QSPI_CSN", 27, 1, ReadWrite, "Output value for QSPI CSn pin">,
      Field<"QSPI_SD", 28, 4, ReadWrite, "Output value for QSPI SD0 (MOSI), SD1 (MISO), SD2 and SD3 pins">,
    ], "Output value for GPIO32...47, QSPI IOs and USB pins. Write to set output level (1/0 -> high/low). Reading back gives the last value written, NOT the input value from the pins. If core 0 and core 1 both write to GPIO_HI_OUT simultaneously (or to a SET/CLR/XOR alias), the result is as though the write from core 0 took place first, and the write from core 1 was then applied to that intermediate result. In the Non-secure SIO, Secure-only GPIOs (as per ACCESSCTRL) ignore writes, and their output status reads back as zero. This is also true for SET/CLR/XOR aliases of this register.">,
    Register<"GPIO_OUT_SET", 0x18, 32, [
      Field<"GPIO_OUT_SET", 0, 32, WriteOneToSet, "Perform an atomic bit-set on GPIO_OUT, i.e. `GPIO_OUT |= wdata`">,
    ], "GPIO0...31 output value set">,
    Register<"GPIO_HI_OUT_SET", 0x1c, 32, [
      Field<"GPIO", 0, 16, Write>,
      Field<"USB_DP", 24, 1, Write>,
      Field<"USB_DM", 25, 1, Write>,
      Field<"QSPI_SCK", 26, 1, Write>,
      Field<"QSPI_CSN", 27, 1, Write>,
      Field<"QSPI_SD", 28, 4, Write>,
    ], "Output value set for GPIO32..47, QSPI IOs and USB pins. Perform an atomic bit-set on GPIO_HI_OUT, i.e. `GPIO_HI_OUT |= wdata`">,
    Register<"GPIO_OUT_CLR", 0x20, 32, [
      Field<"GPIO_OUT_CLR", 0, 32, WriteOneToClear, "Perform an atomic bit-clear on GPIO_OUT, i.e. `GPIO_OUT &= ~wdata`">,
    ], "GPIO0...31 output value clear">,
    Register<"GPIO_HI_OUT_CLR", 0x24, 32, [
      Field<"GPIO", 0, 16, Write>,
      Field<"USB_DP", 24, 1, Write>,
      Field<"USB_DM", 25, 1, Write>,
      Field<"QSPI_SCK", 26, 1, Write>,
      Field<"QSPI_CSN", 27, 1, Write>,
      Field<"QSPI_SD", 28, 4, Write>,
    ], "Output value clear for GPIO32..47, QSPI IOs and USB pins. Perform an atomic bit-clear on GPIO_HI_OUT, i.e. `GPIO_HI_OUT &= ~wdata`">,
    Register<"GPIO_OUT_XOR", 0x28, 32, [
      Field<"GPIO_OUT_XOR", 0, 32, WriteOneToToggle, "Perform an atomic bitwise XOR on GPIO_OUT, i.e. `GPIO_OUT ^= wdata`">,
    ], "GPIO0...31 output value XOR">,
    Register<"GPIO_HI_OUT_XOR", 0x2c, 32, [
      Field<"GPIO", 0, 16, Write>,
      Field<"USB_DP", 24, 1, Write>,
      Field<"USB_DM", 25, 1, Write>,
      Field<"QSPI_SCK", 26, 1, Write>,
      Field<"QSPI_CSN", 27, 1, Write>,
      Field<"QSPI_SD", 28, 4, Write>,
    ], "Output value XOR for GPIO32..47, QSPI IOs and USB pins. Perform an atomic bitwise XOR on GPIO_HI_OUT, i.e. `GPIO_HI_OUT ^= wdata`">,
    Register<"GPIO_OE", 0x30, 32, [
      Field<"GPIO_OE", 0, 32, ReadWrite, "Set output enable (1/0 -> output/input) for GPIO0...31. Reading back gives the last value written. If core 0 and core 1 both write to GPIO_OE simultaneously (or to a SET/CLR/XOR alias), the result is as though the write from core 0 took place first, and the write from core 1 was then applied to that intermediate result. In the Non-secure SIO, Secure-only GPIOs (as per ACCESSCTRL) ignore writes, and their output status reads back as zero. This is also true for SET/CLR/XOR aliases of this register.">,
    ], "GPIO0...31 output enable">,
    Register<"GPIO_HI_OE", 0x34, 32, [
      Field<"GPIO", 0, 16, ReadWrite, "Output enable value for GPIO32...47">,
      Field<"USB_DP", 24, 1, ReadWrite, "Output enable value for USB D+ pin">,
      Field<"USB_DM", 25, 1, ReadWrite, "Output enable value for USB D- pin">,
      Field<"QSPI_SCK", 26, 1, ReadWrite, "Output enable value for QSPI SCK pin">,
      Field<"QSPI_CSN", 27, 1, ReadWrite, "Output enable value for QSPI CSn pin">,
      Field<"QSPI_SD", 28, 4, ReadWrite, "Output enable value for QSPI SD0 (MOSI), SD1 (MISO), SD2 and SD3 pins">,
    ], "Output enable value for GPIO32...47, QSPI IOs and USB pins. Write output enable (1/0 -> output/input). Reading back gives the last value written. If core 0 and core 1 both write to GPIO_HI_OE simultaneously (or to a SET/CLR/XOR alias), the result is as though the write from core 0 took place first, and the write from core 1 was then applied to that intermediate result. In the Non-secure SIO, Secure-only GPIOs (as per ACCESSCTRL) ignore writes, and their output status reads back as zero. This is also true for SET/CLR/XOR aliases of this register.">,
    Register<"GPIO_OE_SET", 0x38, 32, [
      Field<"GPIO_OE_SET", 0, 32, WriteOneToSet, "Perform an atomic bit-set on GPIO_OE, i.e. `GPIO_OE |= wdata`">,
    ], "GPIO0...31 output enable set">,
    Register<"GPIO_HI_OE_SET", 0x3c, 32, [
      Field<"GPIO", 0, 16, Write>,
      Field<"USB_DP", 24, 1, Write>,
      Field<"USB_DM", 25, 1, Write>,
      Field<"QSPI_SCK", 26, 1, Write>,
      Field<"QSPI_CSN", 27, 1, Write>,
      Field<"QSPI_SD", 28, 4, Write>,
    ], "Output enable set for GPIO32...47, QSPI IOs and USB pins. Perform an atomic bit-set on GPIO_HI_OE, i.e. `GPIO_HI_OE |= wdata`">,
    Register<"GPIO_OE_CLR", 0x40, 32, [
      Field<"GPIO_OE_CLR", 0, 32, WriteOneToClear, "Perform an atomic bit-clear on GPIO_OE, i.e. `GPIO_OE &= ~wdata`">,
    ], "GPIO0...31 output enable clear">,
    Register<"GPIO_HI_OE_CLR", 0x44, 32, [
      Field<"GPIO", 0, 16, Write>,
      Field<"USB_DP", 24, 1, Write>,
      Field<"USB_DM", 25, 1, Write>,
      Field<"QSPI_SCK", 26, 1, Write>,
      Field<"QSPI_CSN", 27, 1, Write>,
      Field<"QSPI_SD", 28, 4, Write>,
    ], "Output enable clear for GPIO32...47, QSPI IOs and USB pins. Perform an atomic bit-clear on GPIO_HI_OE, i.e. `GPIO_HI_OE &= ~wdata`">,
    Register<"GPIO_OE_XOR", 0x48, 32, [
      Field<"GPIO_OE_XOR", 0, 32, WriteOneToToggle, "Perform an atomic bitwise XOR on GPIO_OE, i.e. `GPIO_OE ^= wdata`">,
    ], "GPIO0...31 output enable XOR">,
    Register<"GPIO_HI_OE_XOR", 0x4c, 32, [
      Field<"GPIO", 0, 16, Write>,
      Field<"USB_DP", 24, 1, Write>,
      Field<"USB_DM", 25, 1, Write>,
      Field<"QSPI_SCK", 26, 1, Write>,
      Field<"QSPI_CSN", 27, 1, Write>,
      Field<"QSPI_SD", 28, 4, Write>,
    ], "Output enable XOR for GPIO32...47, QSPI IOs and USB pins. Perform an atomic bitwise XOR on GPIO_HI_OE, i.e. `GPIO_HI_OE ^= wdata`">,
    Register<"FIFO_ST", 0x50, 32, [
      Field<"VLD", 0, 1, Read, "Value is 1 if this core's RX FIFO is not empty (i.e. if FIFO_RD is valid)">,
      Field<"RDY", 1, 1, Read, "Value is 1 if this core's TX FIFO is not full (i.e. if FIFO_WR is ready for more data)">,
      Field<"WOF", 2, 1, ReadWriteOneToClear, "Sticky flag indicating the TX FIFO was written when full. This write was ignored by the FIFO.">,
      Field<"ROE", 3, 1, ReadWriteOneToClear, "Sticky flag indicating the RX FIFO was read when empty. This read was ignored by the FIFO.">,
    ], "Status register for inter-core FIFOs (mailboxes). There is one FIFO in the core 0 -> core 1 direction, and one core 1 -> core 0. Both are 32 bits wide and 8 words deep. Core 0 can see the read side of the 1->0 FIFO (RX), and the write side of 0->1 FIFO (TX). Core 1 can see the read side of the 0->1 FIFO (RX), and the write side of 1->0 FIFO (TX). The SIO IRQ for each core is the logical OR of the VLD, WOF and ROE fields of its FIFO_ST register.">,
    Register<"FIFO_WR", 0x54, 32, [
      Field<"FIFO_WR", 0, 32, Write>,
    ], "Write access to this core's TX FIFO">,
    Register<"FIFO_RD", 0x58, 32, [
      Field<"FIFO_RD", 0, 32, Read>,
    ], "Read access to this core's RX FIFO">,
    Register<"SPINLOCK_ST", 0x5c, 32, [
      Field<"SPINLOCK_ST", 0, 32, Read>,
    ], "Spinlock state A bitmap containing the state of all 32 spinlocks (1=locked). Mainly intended for debugging.">,
    Register<"INTERP0_ACCUM0", 0x80, 32, [
      Field<"INTERP0_ACCUM0", 0, 32, ReadWrite>,
    ], "Read/write access to accumulator 0">,
    Register<"INTERP0_ACCUM1", 0x84, 32, [
      Field<"INTERP0_ACCUM1", 0, 32, ReadWrite>,
    ], "Read/write access to accumulator 1">,
    Register<"INTERP0_BASE0", 0x88, 32, [
      Field<"INTERP0_BASE0", 0, 32, ReadWrite>,
    ], "Read/write access to BASE0 register.">,
    Register<"INTERP0_BASE1", 0x8c, 32, [
      Field<"INTERP0_BASE1", 0, 32, ReadWrite>,
    ], "Read/write access to BASE1 register.">,
    Register<"INTERP0_BASE2", 0x90, 32, [
      Field<"INTERP0_BASE2", 0, 32, ReadWrite>,
    ], "Read/write access to BASE2 register.">,
    Register<"INTERP0_POP_LANE0", 0x94, 32, [
      Field<"INTERP0_POP_LANE0", 0, 32, Read>,
    ], "Read LANE0 result, and simultaneously write lane results to both accumulators (POP).">,
    Register<"INTERP0_POP_LANE1", 0x98, 32, [
      Field<"INTERP0_POP_LANE1", 0, 32, Read>,
    ], "Read LANE1 result, and simultaneously write lane results to both accumulators (POP).">,
    Register<"INTERP0_POP_FULL", 0x9c, 32, [
      Field<"INTERP0_POP_FULL", 0, 32, Read>,
    ], "Read FULL result, and simultaneously write lane results to both accumulators (POP).">,
    Register<"INTERP0_PEEK_LANE0", 0xa0, 32, [
      Field<"INTERP0_PEEK_LANE0", 0, 32, Read>,
    ], "Read LANE0 result, without altering any internal state (PEEK).">,
    Register<"INTERP0_PEEK_LANE1", 0xa4, 32, [
      Field<"INTERP0_PEEK_LANE1", 0, 32, Read>,
    ], "Read LANE1 result, without altering any internal state (PEEK).">,
    Register<"INTERP0_PEEK_FULL", 0xa8, 32, [
      Field<"INTERP0_PEEK_FULL", 0, 32, Read>,
    ], "Read FULL result, without altering any internal state (PEEK).">,
    Register<"INTERP0_CTRL_LANE0", 0xac, 32, [
      Field<"SHIFT", 0, 5, ReadWrite, "Right-rotate applied to accumulator before masking. By appropriately configuring the masks, left and right shifts can be synthesised.">,
      Field<"MASK_LSB", 5, 5, ReadWrite, "The least-significant bit allowed to pass by the mask (inclusive)">,
      Field<"MASK_MSB", 10, 5, ReadWrite, "The most-significant bit allowed to pass by the mask (inclusive) Setting MSB < LSB may cause chip to turn inside-out">,
      Field<"SIGNED", 15, 1, ReadWrite, "If SIGNED is set, the shifted and masked accumulator value is sign-extended to 32 bits before adding to BASE0, and LANE0 PEEK/POP appear extended to 32 bits when read by processor.">,
      Field<"CROSS_INPUT", 16, 1, ReadWrite, "If 1, feed the opposite lane's accumulator into this lane's shift + mask hardware. Takes effect even if ADD_RAW is set (the CROSS_INPUT mux is before the shift+mask bypass)">,
      Field<"CROSS_RESULT", 17, 1, ReadWrite, "If 1, feed the opposite lane's result into this lane's accumulator on POP.">,
      Field<"ADD_RAW", 18, 1, ReadWrite, "If 1, mask + shift is bypassed for LANE0 result. This does not affect FULL result.">,
      Field<"FORCE_MSB", 19, 2, ReadWrite, "ORed into bits 29:28 of the lane result presented to the processor on the bus. No effect on the internal 32-bit datapath. Handy for using a lane to generate sequence of pointers into flash or SRAM.">,
      Field<"BLEND", 21, 1, ReadWrite, "Only present on INTERP0 on each core. If BLEND mode is enabled: - LANE1 result is a linear interpolation between BASE0 and BASE1, controlled by the 8 LSBs of lane 1 shift and mask value (a fractional number between 0 and 255/256ths) - LANE0 result does not have BASE0 added (yields only the 8 LSBs of lane 1 shift+mask value) - FULL result does not have lane 1 shift+mask value added (BASE2 + lane 0 shift+mask) LANE1 SIGNED flag controls whether the interpolation is signed or unsigned.">,
      Field<"OVERF0", 23, 1, Read, "Indicates if any masked-off MSBs in ACCUM0 are set.">,
      Field<"OVERF1", 24, 1, Read, "Indicates if any masked-off MSBs in ACCUM1 are set.">,
      Field<"OVERF", 25, 1, Read, "Set if either OVERF0 or OVERF1 is set.">,
    ], "Control register for lane 0">,
    Register<"INTERP0_CTRL_LANE1", 0xb0, 32, [
      Field<"SHIFT", 0, 5, ReadWrite, "Right-rotate applied to accumulator before masking. By appropriately configuring the masks, left and right shifts can be synthesised.">,
      Field<"MASK_LSB", 5, 5, ReadWrite, "The least-significant bit allowed to pass by the mask (inclusive)">,
      Field<"MASK_MSB", 10, 5, ReadWrite, "The most-significant bit allowed to pass by the mask (inclusive) Setting MSB < LSB may cause chip to turn inside-out">,
      Field<"SIGNED", 15, 1, ReadWrite, "If SIGNED is set, the shifted and masked accumulator value is sign-extended to 32 bits before adding to BASE1, and LANE1 PEEK/POP appear extended to 32 bits when read by processor.">,
      Field<"CROSS_INPUT", 16, 1, ReadWrite, "If 1, feed the opposite lane's accumulator into this lane's shift + mask hardware. Takes effect even if ADD_RAW is set (the CROSS_INPUT mux is before the shift+mask bypass)">,
      Field<"CROSS_RESULT", 17, 1, ReadWrite, "If 1, feed the opposite lane's result into this lane's accumulator on POP.">,
      Field<"ADD_RAW", 18, 1, ReadWrite, "If 1, mask + shift is bypassed for LANE1 result. This does not affect FULL result.">,
      Field<"FORCE_MSB", 19, 2, ReadWrite, "ORed into bits 29:28 of the lane result presented to the processor on the bus. No effect on the internal 32-bit datapath. Handy for using a lane to generate sequence of pointers into flash or SRAM.">,
    ], "Control register for lane 1">,
    Register<"INTERP0_ACCUM0_ADD", 0xb4, 32, [
      Field<"INTERP0_ACCUM0_ADD", 0, 24, ReadWrite>,
    ], "Values written here are atomically added to ACCUM0 Reading yields lane 0's raw shift and mask value (BASE0 not added).">,
    Register<"INTERP0_ACCUM1_ADD", 0xb8, 32, [
      Field<"INTERP0_ACCUM1_ADD", 0, 24, ReadWrite>,
    ], "Values written here are atomically added to ACCUM1 Reading yields lane 1's raw shift and mask value (BASE1 not added).">,
    Register<"INTERP0_BASE_1AND0", 0xbc, 32, [
      Field<"INTERP0_BASE_1AND0", 0, 32, Write>,
    ], "On write, the lower 16 bits go to BASE0, upper bits to BASE1 simultaneously. Each half is sign-extended to 32 bits if that lane's SIGNED flag is set.">,
    Register<"INTERP1_ACCUM0", 0xc0, 32, [
      Field<"INTERP1_ACCUM0", 0, 32, ReadWrite>,
    ], "Read/write access to accumulator 0">,
    Register<"INTERP1_ACCUM1", 0xc4, 32, [
      Field<"INTERP1_ACCUM1", 0, 32, ReadWrite>,
    ], "Read/write access to accumulator 1">,
    Register<"INTERP1_BASE0", 0xc8, 32, [
      Field<"INTERP1_BASE0", 0, 32, ReadWrite>,
    ], "Read/write access to BASE0 register.">,
    Register<"INTERP1_BASE1", 0xcc, 32, [
      Field<"INTERP1_BASE1", 0, 32, ReadWrite>,
    ], "Read/write access to BASE1 register.">,
    Register<"INTERP1_BASE2", 0xd0, 32, [
      Field<"INTERP1_BASE2", 0, 32, ReadWrite>,
    ], "Read/write access to BASE2 register.">,
    Register<"INTERP1_POP_LANE0", 0xd4, 32, [
      Field<"INTERP1_POP_LANE0", 0, 32, Read>,
    ], "Read LANE0 result, and simultaneously write lane results to both accumulators (POP).">,
    Register<"INTERP1_POP_LANE1", 0xd8, 32, [
      Field<"INTERP1_POP_LANE1", 0, 32, Read>,
    ], "Read LANE1 result, and simultaneously write lane results to both accumulators (POP).">,
    Register<"INTERP1_POP_FULL", 0xdc, 32, [
      Field<"INTERP1_POP_FULL", 0, 32, Read>,
    ], "Read FULL result, and simultaneously write lane results to both accumulators (POP).">,
    Register<"INTERP1_PEEK_LANE0", 0xe0, 32, [
      Field<"INTERP1_PEEK_LANE0", 0, 32, Read>,
    ], "Read LANE0 result, without altering any internal state (PEEK).">,
    Register<"INTERP1_PEEK_LANE1", 0xe4, 32, [
      Field<"INTERP1_PEEK_LANE1", 0, 32, Read>,
    ], "Read LANE1 result, without altering any internal state (PEEK).">,
    Register<"INTERP1_PEEK_FULL", 0xe8, 32, [
      Field<"INTERP1_PEEK_FULL", 0, 32, Read>,
    ], "Read FULL result, without altering any internal state (PEEK).">,
    Register<"INTERP1_CTRL_LANE0", 0xec, 32, [
      Field<"SHIFT", 0, 5, ReadWrite, "Right-rotate applied to accumulator before masking. By appropriately configuring the masks, left and right shifts can be synthesised.">,
      Field<"MASK_LSB", 5, 5, ReadWrite, "The least-significant bit allowed to pass by the mask (inclusive)">,
      Field<"MASK_MSB", 10, 5, ReadWrite, "The most-significant bit allowed to pass by the mask (inclusive) Setting MSB < LSB may cause chip to turn inside-out">,
      Field<"SIGNED", 15, 1, ReadWrite, "If SIGNED is set, the shifted and masked accumulator value is sign-extended to 32 bits before adding to BASE0, and LANE0 PEEK/POP appear extended to 32 bits when read by processor.">,
      Field<"CROSS_INPUT", 16, 1, ReadWrite, "If 1, feed the opposite lane's accumulator into this lane's shift + mask hardware. Takes effect even if ADD_RAW is set (the CROSS_INPUT mux is before the shift+mask bypass)">,
      Field<"CROSS_RESULT", 17, 1, ReadWrite, "If 1, feed the opposite lane's result into this lane's accumulator on POP.">,
      Field<"ADD_RAW", 18, 1, ReadWrite, "If 1, mask + shift is bypassed for LANE0 result. This does not affect FULL result.">,
      Field<"FORCE_MSB", 19, 2, ReadWrite, "ORed into bits 29:28 of the lane result presented to the processor on the bus. No effect on the internal 32-bit datapath. Handy for using a lane to generate sequence of pointers into flash or SRAM.">,
      Field<"CLAMP", 22, 1, ReadWrite, "Only present on INTERP1 on each core. If CLAMP mode is enabled: - LANE0 result is shifted and masked ACCUM0, clamped by a lower bound of BASE0 and an upper bound of BASE1. - Signedness of these comparisons is determined by LANE0_CTRL_SIGNED">,
      Field<"OVERF0", 23, 1, Read, "Indicates if any masked-off MSBs in ACCUM0 are set.">,
      Field<"OVERF1", 24, 1, Read, "Indicates if any masked-off MSBs in ACCUM1 are set.">,
      Field<"OVERF", 25, 1, Read, "Set if either OVERF0 or OVERF1 is set.">,
    ], "Control register for lane 0">,
    Register<"INTERP1_CTRL_LANE1", 0xf0, 32, [
      Field<"SHIFT", 0, 5, ReadWrite, "Right-rotate applied to accumulator before masking. By appropriately configuring the masks, left and right shifts can be synthesised.">,
      Field<"MASK_LSB", 5, 5, ReadWrite, "The least-significant bit allowed to pass by the mask (inclusive)">,
      Field<"MASK_MSB", 10, 5, ReadWrite, "The most-significant bit allowed to pass by the mask (inclusive) Setting MSB < LSB may cause chip to turn inside-out">,
      Field<"SIGNED", 15, 1, ReadWrite, "If SIGNED is set, the shifted and masked accumulator value is sign-extended to 32 bits before adding to BASE1, and LANE1 PEEK/POP appear extended to 32 bits when read by processor.">,
      Field<"CROSS_INPUT", 16, 1, ReadWrite, "If 1, feed the opposite lane's accumulator into this lane's shift + mask hardware. Takes effect even if ADD_RAW is set (the CROSS_INPUT mux is before the shift+mask bypass)">,
      Field<"CROSS_RESULT", 17, 1, ReadWrite, "If 1, feed the opposite lane's result into this lane's accumulator on POP.">,
      Field<"ADD_RAW", 18, 1, ReadWrite, "If 1, mask + shift is bypassed for LANE1 result. This does not affect FULL result.">,
      Field<"FORCE_MSB", 19, 2, ReadWrite, "ORed into bits 29:28 of the lane result presented to the processor on the bus. No effect on the internal 32-bit datapath. Handy for using a lane to generate sequence of pointers into flash or SRAM.">,
    ], "Control register for lane 1">,
    Register<"INTERP1_ACCUM0_ADD", 0xf4, 32, [
      Field<"INTERP1_ACCUM0_ADD", 0, 24, ReadWrite>,
    ], "Values written here are atomically added to ACCUM0 Reading yields lane 0's raw shift and mask value (BASE0 not added).">,
    Register<"INTERP1_ACCUM1_ADD", 0xf8, 32, [
      Field<"INTERP1_ACCUM1_ADD", 0, 24, ReadWrite>,
    ], "Values written here are atomically added to ACCUM1 Reading yields lane 1's raw shift and mask value (BASE1 not added).">,
    Register<"INTERP1_BASE_1AND0", 0xfc, 32, [
      Field<"INTERP1_BASE_1AND0", 0, 32, Write>,
    ], "On write, the lower 16 bits go to BASE0, upper bits to BASE1 simultaneously. Each half is sign-extended to 32 bits if that lane's SIGNED flag is set.">,
    Register<"SPINLOCK0", 0x100, 32, [
      Field<"SPINLOCK0", 0, 32, ReadWrite>,
    ], "Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.">,
    Register<"SPINLOCK1", 0x104, 32, [
      Field<"SPINLOCK1", 0, 32, ReadWrite>,
    ], "Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.">,
    Register<"SPINLOCK2", 0x108, 32, [
      Field<"SPINLOCK2", 0, 32, ReadWrite>,
    ], "Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.">,
    Register<"SPINLOCK3", 0x10c, 32, [
      Field<"SPINLOCK3", 0, 32, ReadWrite>,
    ], "Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.">,
    Register<"SPINLOCK4", 0x110, 32, [
      Field<"SPINLOCK4", 0, 32, ReadWrite>,
    ], "Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.">,
    Register<"SPINLOCK5", 0x114, 32, [
      Field<"SPINLOCK5", 0, 32, ReadWrite>,
    ], "Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.">,
    Register<"SPINLOCK6", 0x118, 32, [
      Field<"SPINLOCK6", 0, 32, ReadWrite>,
    ], "Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.">,
    Register<"SPINLOCK7", 0x11c, 32, [
      Field<"SPINLOCK7", 0, 32, ReadWrite>,
    ], "Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.">,
    Register<"SPINLOCK8", 0x120, 32, [
      Field<"SPINLOCK8", 0, 32, ReadWrite>,
    ], "Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.">,
    Register<"SPINLOCK9", 0x124, 32, [
      Field<"SPINLOCK9", 0, 32, ReadWrite>,
    ], "Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.">,
    Register<"SPINLOCK10", 0x128, 32, [
      Field<"SPINLOCK10", 0, 32, ReadWrite>,
    ], "Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.">,
    Register<"SPINLOCK11", 0x12c, 32, [
      Field<"SPINLOCK11", 0, 32, ReadWrite>,
    ], "Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.">,
    Register<"SPINLOCK12", 0x130, 32, [
      Field<"SPINLOCK12", 0, 32, ReadWrite>,
    ], "Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.">,
    Register<"SPINLOCK13", 0x134, 32, [
      Field<"SPINLOCK13", 0, 32, ReadWrite>,
    ], "Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.">,
    Register<"SPINLOCK14", 0x138, 32, [
      Field<"SPINLOCK14", 0, 32, ReadWrite>,
    ], "Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.">,
    Register<"SPINLOCK15", 0x13c, 32, [
      Field<"SPINLOCK15", 0, 32, ReadWrite>,
    ], "Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.">,
    Register<"SPINLOCK16", 0x140, 32, [
      Field<"SPINLOCK16", 0, 32, ReadWrite>,
    ], "Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.">,
    Register<"SPINLOCK17", 0x144, 32, [
      Field<"SPINLOCK17", 0, 32, ReadWrite>,
    ], "Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.">,
    Register<"SPINLOCK18", 0x148, 32, [
      Field<"SPINLOCK18", 0, 32, ReadWrite>,
    ], "Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.">,
    Register<"SPINLOCK19", 0x14c, 32, [
      Field<"SPINLOCK19", 0, 32, ReadWrite>,
    ], "Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.">,
    Register<"SPINLOCK20", 0x150, 32, [
      Field<"SPINLOCK20", 0, 32, ReadWrite>,
    ], "Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.">,
    Register<"SPINLOCK21", 0x154, 32, [
      Field<"SPINLOCK21", 0, 32, ReadWrite>,
    ], "Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.">,
    Register<"SPINLOCK22", 0x158, 32, [
      Field<"SPINLOCK22", 0, 32, ReadWrite>,
    ], "Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.">,
    Register<"SPINLOCK23", 0x15c, 32, [
      Field<"SPINLOCK23", 0, 32, ReadWrite>,
    ], "Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.">,
    Register<"SPINLOCK24", 0x160, 32, [
      Field<"SPINLOCK24", 0, 32, ReadWrite>,
    ], "Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.">,
    Register<"SPINLOCK25", 0x164, 32, [
      Field<"SPINLOCK25", 0, 32, ReadWrite>,
    ], "Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.">,
    Register<"SPINLOCK26", 0x168, 32, [
      Field<"SPINLOCK26", 0, 32, ReadWrite>,
    ], "Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.">,
    Register<"SPINLOCK27", 0x16c, 32, [
      Field<"SPINLOCK27", 0, 32, ReadWrite>,
    ], "Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.">,
    Register<"SPINLOCK28", 0x170, 32, [
      Field<"SPINLOCK28", 0, 32, ReadWrite>,
    ], "Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.">,
    Register<"SPINLOCK29", 0x174, 32, [
      Field<"SPINLOCK29", 0, 32, ReadWrite>,
    ], "Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.">,
    Register<"SPINLOCK30", 0x178, 32, [
      Field<"SPINLOCK30", 0, 32, ReadWrite>,
    ], "Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.">,
    Register<"SPINLOCK31", 0x17c, 32, [
      Field<"SPINLOCK31", 0, 32, ReadWrite>,
    ], "Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.">,
    Register<"DOORBELL_OUT_SET", 0x180, 32, [
      Field<"DOORBELL_OUT_SET", 0, 8, ReadWriteOneToSet>,
    ], "Trigger a doorbell interrupt on the opposite core. Write 1 to a bit to set the corresponding bit in DOORBELL_IN on the opposite core. This raises the opposite core's doorbell interrupt. Read to get the status of the doorbells currently asserted on the opposite core. This is equivalent to that core reading its own DOORBELL_IN status.">,
    Register<"DOORBELL_OUT_CLR", 0x184, 32, [
      Field<"DOORBELL_OUT_CLR", 0, 8, ReadWriteOneToClear>,
    ], "Clear doorbells which have been posted to the opposite core. This register is intended for debugging and initialisation purposes. Writing 1 to a bit in DOORBELL_OUT_CLR clears the corresponding bit in DOORBELL_IN on the opposite core. Clearing all bits will cause that core's doorbell interrupt to deassert. Since the usual order of events is for software to send events using DOORBELL_OUT_SET, and acknowledge incoming events by writing to DOORBELL_IN_CLR, this register should be used with caution to avoid race conditions. Reading returns the status of the doorbells currently asserted on the other core, i.e. is equivalent to that core reading its own DOORBELL_IN status.">,
    Register<"DOORBELL_IN_SET", 0x188, 32, [
      Field<"DOORBELL_IN_SET", 0, 8, ReadWriteOneToSet>,
    ], "Write 1s to trigger doorbell interrupts on this core. Read to get status of doorbells currently asserted on this core.">,
    Register<"DOORBELL_IN_CLR", 0x18c, 32, [
      Field<"DOORBELL_IN_CLR", 0, 8, ReadWriteOneToClear>,
    ], "Check and acknowledge doorbells posted to this core. This core's doorbell interrupt is asserted when any bit in this register is 1. Write 1 to each bit to clear that bit. The doorbell interrupt deasserts once all bits are cleared. Read to get status of doorbells currently asserted on this core.">,
    Register<"PERI_NONSEC", 0x190, 32, [
      Field<"INTERP0", 0, 1, ReadWrite, "If 1, detach interpolator 0 (of this core) from the Secure SIO, and attach to the Non-secure SIO.">,
      Field<"INTERP1", 1, 1, ReadWrite, "If 1, detach interpolator 1 (of this core) from the Secure SIO, and attach to the Non-secure SIO.">,
      Field<"TMDS", 5, 1, ReadWrite, "IF 1, detach TMDS encoder (of this core) from the Secure SIO, and attach to the Non-secure SIO.">,
    ], "Detach certain core-local peripherals from Secure SIO, and attach them to Non-secure SIO, so that Non-secure software can use them. Attempting to access one of these peripherals from the Secure SIO when it is attached to the Non-secure SIO, or vice versa, will generate a bus error. This register is per-core, and is only present on the Secure SIO. Most SIO hardware is duplicated across the Secure and Non-secure SIO, so is not listed in this register.">,
    Register<"RISCV_SOFTIRQ", 0x1a0, 32, [
      Field<"CORE0_SET", 0, 1, ReadWrite, "Write 1 to atomically set the core 0 software interrupt flag. Read to get the status of this flag.">,
      Field<"CORE1_SET", 1, 1, ReadWrite, "Write 1 to atomically set the core 1 software interrupt flag. Read to get the status of this flag.">,
      Field<"CORE0_CLR", 8, 1, ReadWrite, "Write 1 to atomically clear the core 0 software interrupt flag. Read to get the status of this flag.">,
      Field<"CORE1_CLR", 9, 1, ReadWrite, "Write 1 to atomically clear the core 1 software interrupt flag. Read to get the status of this flag.">,
    ], "Control the assertion of the standard software interrupt (MIP.MSIP) on the RISC-V cores. Unlike the RISC-V timer, this interrupt is not routed to a normal system-level interrupt line, so can not be used by the Arm cores. It is safe for both cores to write to this register on the same cycle. The set/clear effect is accumulated across both cores, and then applied. If a flag is both set and cleared on the same cycle, only the set takes effect.">,
    Register<"MTIME_CTRL", 0x1a4, 32, [
      Field<"EN", 0, 1, ReadWrite, "Timer enable bit. When 0, the timer will not increment automatically.">,
      Field<"FULLSPEED", 1, 1, ReadWrite, "If 1, increment the timer every cycle (i.e. run directly from the system clock), rather than incrementing on the system-level timer tick input.">,
      Field<"DBGPAUSE_CORE0", 2, 1, ReadWrite, "If 1, the timer pauses when core 0 is in the debug halt state.">,
      Field<"DBGPAUSE_CORE1", 3, 1, ReadWrite, "If 1, the timer pauses when core 1 is in the debug halt state.">,
    ], "Control register for the RISC-V 64-bit Machine-mode timer. This timer is only present in the Secure SIO, so is only accessible to an Arm core in Secure mode or a RISC-V core in Machine mode. Note whilst this timer follows the RISC-V privileged specification, it is equally usable by the Arm cores. The interrupts are routed to normal system-level interrupt lines as well as to the MIP.MTIP inputs on the RISC-V cores.">,
    Register<"MTIME", 0x1b0, 32, [
      Field<"MTIME", 0, 32, ReadWrite>,
    ], "Read/write access to the low half of RISC-V Machine-mode timer. This register is shared between both cores. If both cores write on the same cycle, core 1 takes precedence.">,
    Register<"MTIMEH", 0x1b4, 32, [
      Field<"MTIMEH", 0, 32, ReadWrite>,
    ], "Read/write access to the high half of RISC-V Machine-mode timer. This register is shared between both cores. If both cores write on the same cycle, core 1 takes precedence.">,
    Register<"MTIMECMP", 0x1b8, 32, [
      Field<"MTIMECMP", 0, 32, ReadWrite>,
    ], "Low half of RISC-V Machine-mode timer comparator. This register is core-local, i.e., each core gets a copy of this register, with the comparison result routed to its own interrupt line. The timer interrupt is asserted whenever MTIME is greater than or equal to MTIMECMP. This comparison is unsigned, and performed on the full 64-bit values.">,
    Register<"MTIMECMPH", 0x1bc, 32, [
      Field<"MTIMECMPH", 0, 32, ReadWrite>,
    ], "High half of RISC-V Machine-mode timer comparator. This register is core-local. The timer interrupt is asserted whenever MTIME is greater than or equal to MTIMECMP. This comparison is unsigned, and performed on the full 64-bit values.">,
    Register<"TMDS_CTRL", 0x1c0, 32, [
      Field<"L0_ROT", 0, 4, ReadWrite, "Right-rotate the 16 LSBs of the colour accumulator by 0-15 bits, in order to get the MSB of the lane 0 (blue) colour data aligned with the MSB of the 8-bit encoder input. For example, for RGB565 (red most significant), blue is bits 4:0, so should be right-rotated by 13 to align with bits 7:3 of the encoder input.">,
      Field<"L1_ROT", 4, 4, ReadWrite, "Right-rotate the 16 LSBs of the colour accumulator by 0-15 bits, in order to get the MSB of the lane 1 (green) colour data aligned with the MSB of the 8-bit encoder input. For example, for RGB565, green is bits 10:5, so should be right-rotated by 3 bits to align with bits 7:2 of the encoder input.">,
      Field<"L2_ROT", 8, 4, ReadWrite, "Right-rotate the 16 LSBs of the colour accumulator by 0-15 bits, in order to get the MSB of the lane 2 (red) colour data aligned with the MSB of the 8-bit encoder input. For example, for RGB565 (red most significant), red is bits 15:11, so should be right-rotated by 8 bits to align with bits 7:3 of the encoder input.">,
      Field<"L0_NBITS", 12, 3, ReadWrite, "Number of valid colour MSBs for lane 0 (1-8 bits, encoded as 0 through 7). Remaining LSBs are masked to 0 after the rotate.">,
      Field<"L1_NBITS", 15, 3, ReadWrite, "Number of valid colour MSBs for lane 1 (1-8 bits, encoded as 0 through 7). Remaining LSBs are masked to 0 after the rotate.">,
      Field<"L2_NBITS", 18, 3, ReadWrite, "Number of valid colour MSBs for lane 2 (1-8 bits, encoded as 0 through 7). Remaining LSBs are masked to 0 after the rotate.">,
      Field<"INTERLEAVE", 23, 1, ReadWrite, "Enable lane interleaving for reads of PEEK_SINGLE/POP_SINGLE. When interleaving is disabled, each of the 3 symbols appears as a contiguous 10-bit field, with lane 0 being the least-significant and starting at bit 0 of the register. When interleaving is enabled, the symbols are packed into 5 chunks of 3 lanes times 2 bits (30 bits total). Each chunk contains two bits of a TMDS symbol per lane, with lane 0 being the least significant.">,
      Field<"PIX_SHIFT", 24, 3, ReadWrite, "Shift applied to the colour data register with each read of a POP alias register. Reading from the POP_SINGLE register, or reading from the POP_DOUBLE register with PIX2_NOSHIFT set (for pixel doubling), shifts by the indicated amount. Reading from a POP_DOUBLE register when PIX2_NOSHIFT is clear will shift by double the indicated amount. (Shift by 32 means no shift.)", [
        Enum<"0", 0, "Do not shift the colour data register.">,
        Enum<"1", 1, "Shift the colour data register by 1 bit">,
        Enum<"2", 2, "Shift the colour data register by 2 bits">,
        Enum<"4", 3, "Shift the colour data register by 4 bits">,
        Enum<"8", 4, "Shift the colour data register by 8 bits">,
        Enum<"16", 5, "Shift the colour data register by 16 bits">,
      ]>,
      Field<"PIX2_NOSHIFT", 27, 1, ReadWrite, "When encoding two pixels's worth of symbols in one cycle (a read of a PEEK/POP_DOUBLE register), the second encoder sees a shifted version of the colour data register. This control disables that shift, so that both encoder layers see the same pixel data. This is used for pixel doubling.">,
      Field<"CLEAR_BALANCE", 28, 1, ReadWriteOneToSet, "Clear the running DC balance state of the TMDS encoders. This bit should be written once at the beginning of each scanline.">,
    ], "Control register for TMDS encoder.">,
    Register<"TMDS_WDATA", 0x1c4, 32, [
      Field<"TMDS_WDATA", 0, 32, Write>,
    ], "Write-only access to the TMDS colour data register.">,
    Register<"TMDS_PEEK_SINGLE", 0x1c8, 32, [
      Field<"TMDS_PEEK_SINGLE", 0, 32, Read>,
    ], "Get the encoding of one pixel's worth of colour data, packed into a 32-bit value (3x10-bit symbols). The PEEK alias does not shift the colour register when read, but still advances the running DC balance state of each encoder. This is useful for pixel doubling.">,
    Register<"TMDS_POP_SINGLE", 0x1cc, 32, [
      Field<"TMDS_POP_SINGLE", 0, 32, Read>,
    ], "Get the encoding of one pixel's worth of colour data, packed into a 32-bit value. The packing is 5 chunks of 3 lanes times 2 bits (30 bits total). Each chunk contains two bits of a TMDS symbol per lane. This format is intended for shifting out with the HSTX peripheral on RP2350. The POP alias shifts the colour register when read, as well as advancing the running DC balance state of each encoder.">,
    Register<"TMDS_PEEK_DOUBLE_L0", 0x1d0, 32, [
      Field<"TMDS_PEEK_DOUBLE_L0", 0, 32, Read>,
    ], "Get lane 0 of the encoding of two pixels' worth of colour data. Two 10-bit TMDS symbols are packed at the bottom of a 32-bit word. The PEEK alias does not shift the colour register when read, but still advances the lane 0 DC balance state. This is useful if all 3 lanes' worth of encode are to be read at once, rather than processing the entire scanline for one lane before moving to the next lane.">,
    Register<"TMDS_POP_DOUBLE_L0", 0x1d4, 32, [
      Field<"TMDS_POP_DOUBLE_L0", 0, 32, Read>,
    ], "Get lane 0 of the encoding of two pixels' worth of colour data. Two 10-bit TMDS symbols are packed at the bottom of a 32-bit word. The POP alias shifts the colour register when read, according to the values of PIX_SHIFT and PIX2_NOSHIFT.">,
    Register<"TMDS_PEEK_DOUBLE_L1", 0x1d8, 32, [
      Field<"TMDS_PEEK_DOUBLE_L1", 0, 32, Read>,
    ], "Get lane 1 of the encoding of two pixels' worth of colour data. Two 10-bit TMDS symbols are packed at the bottom of a 32-bit word. The PEEK alias does not shift the colour register when read, but still advances the lane 1 DC balance state. This is useful if all 3 lanes' worth of encode are to be read at once, rather than processing the entire scanline for one lane before moving to the next lane.">,
    Register<"TMDS_POP_DOUBLE_L1", 0x1dc, 32, [
      Field<"TMDS_POP_DOUBLE_L1", 0, 32, Read>,
    ], "Get lane 1 of the encoding of two pixels' worth of colour data. Two 10-bit TMDS symbols are packed at the bottom of a 32-bit word. The POP alias shifts the colour register when read, according to the values of PIX_SHIFT and PIX2_NOSHIFT.">,
    Register<"TMDS_PEEK_DOUBLE_L2", 0x1e0, 32, [
      Field<"TMDS_PEEK_DOUBLE_L2", 0, 32, Read>,
    ], "Get lane 2 of the encoding of two pixels' worth of colour data. Two 10-bit TMDS symbols are packed at the bottom of a 32-bit word. The PEEK alias does not shift the colour register when read, but still advances the lane 2 DC balance state. This is useful if all 3 lanes' worth of encode are to be read at once, rather than processing the entire scanline for one lane before moving to the next lane.">,
    Register<"TMDS_POP_DOUBLE_L2", 0x1e4, 32, [
      Field<"TMDS_POP_DOUBLE_L2", 0, 32, Read>,
    ], "Get lane 2 of the encoding of two pixels' worth of colour data. Two 10-bit TMDS symbols are packed at the bottom of a 32-bit word. The POP alias shifts the colour register when read, according to the values of PIX_SHIFT and PIX2_NOSHIFT.">,
  ];
}

class SIOInstance<string Name, int Base> : PeripheralInstance<Name, Base, SIOPeripheral>;
def SIO : SIOInstance<"SIO", 0xd0000000>;
def SIO_NS : SIOInstance<"SIO_NS", 0xd0020000>;

#endif // _PERIPHERALS_SIO_TD
