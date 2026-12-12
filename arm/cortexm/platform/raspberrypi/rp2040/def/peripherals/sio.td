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
      Field<"GPIO_IN", 0, 30, Read, "Input value for GPIO0...29">,
    ], "Input value for GPIO pins">,
    Register<"GPIO_HI_IN", 0x8, 32, [
      Field<"GPIO_HI_IN", 0, 6, Read, "Input value on QSPI IO in order 0..5: SCLK, SSn, SD0, SD1, SD2, SD3">,
    ], "Input value for QSPI pins">,
    Register<"GPIO_OUT", 0x10, 32, [
      Field<"GPIO_OUT", 0, 30, ReadWrite, "Set output level (1/0 -> high/low) for GPIO0...29. Reading back gives the last value written, NOT the input value from the pins. If core 0 and core 1 both write to GPIO_OUT simultaneously (or to a SET/CLR/XOR alias), the result is as though the write from core 0 took place first, and the write from core 1 was then applied to that intermediate result.">,
    ], "GPIO output value">,
    Register<"GPIO_OUT_SET", 0x14, 32, [
      Field<"GPIO_OUT_SET", 0, 30, WriteOneToSet, "Perform an atomic bit-set on GPIO_OUT, i.e. `GPIO_OUT |= wdata`">,
    ], "GPIO output value set">,
    Register<"GPIO_OUT_CLR", 0x18, 32, [
      Field<"GPIO_OUT_CLR", 0, 30, WriteOneToClear, "Perform an atomic bit-clear on GPIO_OUT, i.e. `GPIO_OUT &= ~wdata`">,
    ], "GPIO output value clear">,
    Register<"GPIO_OUT_XOR", 0x1c, 32, [
      Field<"GPIO_OUT_XOR", 0, 30, WriteOneToToggle, "Perform an atomic bitwise XOR on GPIO_OUT, i.e. `GPIO_OUT ^= wdata`">,
    ], "GPIO output value XOR">,
    Register<"GPIO_OE", 0x20, 32, [
      Field<"GPIO_OE", 0, 30, ReadWrite, "Set output enable (1/0 -> output/input) for GPIO0...29. Reading back gives the last value written. If core 0 and core 1 both write to GPIO_OE simultaneously (or to a SET/CLR/XOR alias), the result is as though the write from core 0 took place first, and the write from core 1 was then applied to that intermediate result.">,
    ], "GPIO output enable">,
    Register<"GPIO_OE_SET", 0x24, 32, [
      Field<"GPIO_OE_SET", 0, 30, WriteOneToSet, "Perform an atomic bit-set on GPIO_OE, i.e. `GPIO_OE |= wdata`">,
    ], "GPIO output enable set">,
    Register<"GPIO_OE_CLR", 0x28, 32, [
      Field<"GPIO_OE_CLR", 0, 30, WriteOneToClear, "Perform an atomic bit-clear on GPIO_OE, i.e. `GPIO_OE &= ~wdata`">,
    ], "GPIO output enable clear">,
    Register<"GPIO_OE_XOR", 0x2c, 32, [
      Field<"GPIO_OE_XOR", 0, 30, WriteOneToToggle, "Perform an atomic bitwise XOR on GPIO_OE, i.e. `GPIO_OE ^= wdata`">,
    ], "GPIO output enable XOR">,
    Register<"GPIO_HI_OUT", 0x30, 32, [
      Field<"GPIO_HI_OUT", 0, 6, ReadWrite, "Set output level (1/0 -> high/low) for QSPI IO0...5. Reading back gives the last value written, NOT the input value from the pins. If core 0 and core 1 both write to GPIO_HI_OUT simultaneously (or to a SET/CLR/XOR alias), the result is as though the write from core 0 took place first, and the write from core 1 was then applied to that intermediate result.">,
    ], "QSPI output value">,
    Register<"GPIO_HI_OUT_SET", 0x34, 32, [
      Field<"GPIO_HI_OUT_SET", 0, 6, WriteOneToSet, "Perform an atomic bit-set on GPIO_HI_OUT, i.e. `GPIO_HI_OUT |= wdata`">,
    ], "QSPI output value set">,
    Register<"GPIO_HI_OUT_CLR", 0x38, 32, [
      Field<"GPIO_HI_OUT_CLR", 0, 6, WriteOneToClear, "Perform an atomic bit-clear on GPIO_HI_OUT, i.e. `GPIO_HI_OUT &= ~wdata`">,
    ], "QSPI output value clear">,
    Register<"GPIO_HI_OUT_XOR", 0x3c, 32, [
      Field<"GPIO_HI_OUT_XOR", 0, 6, WriteOneToToggle, "Perform an atomic bitwise XOR on GPIO_HI_OUT, i.e. `GPIO_HI_OUT ^= wdata`">,
    ], "QSPI output value XOR">,
    Register<"GPIO_HI_OE", 0x40, 32, [
      Field<"GPIO_HI_OE", 0, 6, ReadWrite, "Set output enable (1/0 -> output/input) for QSPI IO0...5. Reading back gives the last value written. If core 0 and core 1 both write to GPIO_HI_OE simultaneously (or to a SET/CLR/XOR alias), the result is as though the write from core 0 took place first, and the write from core 1 was then applied to that intermediate result.">,
    ], "QSPI output enable">,
    Register<"GPIO_HI_OE_SET", 0x44, 32, [
      Field<"GPIO_HI_OE_SET", 0, 6, WriteOneToSet, "Perform an atomic bit-set on GPIO_HI_OE, i.e. `GPIO_HI_OE |= wdata`">,
    ], "QSPI output enable set">,
    Register<"GPIO_HI_OE_CLR", 0x48, 32, [
      Field<"GPIO_HI_OE_CLR", 0, 6, WriteOneToClear, "Perform an atomic bit-clear on GPIO_HI_OE, i.e. `GPIO_HI_OE &= ~wdata`">,
    ], "QSPI output enable clear">,
    Register<"GPIO_HI_OE_XOR", 0x4c, 32, [
      Field<"GPIO_HI_OE_XOR", 0, 6, WriteOneToToggle, "Perform an atomic bitwise XOR on GPIO_HI_OE, i.e. `GPIO_HI_OE ^= wdata`">,
    ], "QSPI output enable XOR">,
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
    Register<"DIV_UDIVIDEND", 0x60, 32, [
      Field<"DIV_UDIVIDEND", 0, 32, ReadWrite>,
    ], "Divider unsigned dividend Write to the DIVIDEND operand of the divider, i.e. the p in `p / q`. Any operand write starts a new calculation. The results appear in QUOTIENT, REMAINDER. UDIVIDEND/SDIVIDEND are aliases of the same internal register. The U alias starts an unsigned calculation, and the S alias starts a signed calculation.">,
    Register<"DIV_UDIVISOR", 0x64, 32, [
      Field<"DIV_UDIVISOR", 0, 32, ReadWrite>,
    ], "Divider unsigned divisor Write to the DIVISOR operand of the divider, i.e. the q in `p / q`. Any operand write starts a new calculation. The results appear in QUOTIENT, REMAINDER. UDIVISOR/SDIVISOR are aliases of the same internal register. The U alias starts an unsigned calculation, and the S alias starts a signed calculation.">,
    Register<"DIV_SDIVIDEND", 0x68, 32, [
      Field<"DIV_SDIVIDEND", 0, 32, ReadWrite>,
    ], "Divider signed dividend The same as UDIVIDEND, but starts a signed calculation, rather than unsigned.">,
    Register<"DIV_SDIVISOR", 0x6c, 32, [
      Field<"DIV_SDIVISOR", 0, 32, ReadWrite>,
    ], "Divider signed divisor The same as UDIVISOR, but starts a signed calculation, rather than unsigned.">,
    Register<"DIV_QUOTIENT", 0x70, 32, [
      Field<"DIV_QUOTIENT", 0, 32, ReadWrite>,
    ], "Divider result quotient The result of `DIVIDEND / DIVISOR` (division). Contents undefined while CSR_READY is low. For signed calculations, QUOTIENT is negative when the signs of DIVIDEND and DIVISOR differ. This register can be written to directly, for context save/restore purposes. This halts any in-progress calculation and sets the CSR_READY and CSR_DIRTY flags. Reading from QUOTIENT clears the CSR_DIRTY flag, so should read results in the order REMAINDER, QUOTIENT if CSR_DIRTY is used.">,
    Register<"DIV_REMAINDER", 0x74, 32, [
      Field<"DIV_REMAINDER", 0, 32, ReadWrite>,
    ], "Divider result remainder The result of `DIVIDEND % DIVISOR` (modulo). Contents undefined while CSR_READY is low. For signed calculations, REMAINDER is negative only when DIVIDEND is negative. This register can be written to directly, for context save/restore purposes. This halts any in-progress calculation and sets the CSR_READY and CSR_DIRTY flags.">,
    Register<"DIV_CSR", 0x78, 32, [
      Field<"READY", 0, 1, Read, "Reads as 0 when a calculation is in progress, 1 otherwise. Writing an operand (xDIVIDEND, xDIVISOR) will immediately start a new calculation, no matter if one is already in progress. Writing to a result register will immediately terminate any in-progress calculation and set the READY and DIRTY flags.">,
      Field<"DIRTY", 1, 1, Read, "Changes to 1 when any register is written, and back to 0 when QUOTIENT is read. Software can use this flag to make save/restore more efficient (skip if not DIRTY). If the flag is used in this way, it's recommended to either read QUOTIENT only, or REMAINDER and then QUOTIENT, to prevent data loss on context switch.">,
    ], "Control and status register for divider.">,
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
      Field<"SHIFT", 0, 5, ReadWrite, "Logical right-shift applied to accumulator before masking">,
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
      Field<"SHIFT", 0, 5, ReadWrite, "Logical right-shift applied to accumulator before masking">,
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
      Field<"SHIFT", 0, 5, ReadWrite, "Logical right-shift applied to accumulator before masking">,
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
      Field<"SHIFT", 0, 5, ReadWrite, "Logical right-shift applied to accumulator before masking">,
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
  ];
}

class SIOInstance<string Name, int Base> : PeripheralInstance<Name, Base, SIOPeripheral>;
def SIO : SIOInstance<"SIO", 0xd0000000>;

#endif // _PERIPHERALS_SIO_TD
