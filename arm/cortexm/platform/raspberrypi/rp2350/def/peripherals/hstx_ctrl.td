#ifndef _PERIPHERALS_HSTX_CTRL_TD
#define _PERIPHERALS_HSTX_CTRL_TD

include "base.td"

def HSTX_CTRLPeripheral : PeripheralType<"HSTX_CTRL", "Control interface to HSTX. For FIFO write access and status, see the HSTX_FIFO register block."> {
  let accessWidth = 32;
  let registers = [
    Register<"CSR", 0x0, 32, [
      Field<"EN", 0, 1, ReadWrite, "When EN is 1, the HSTX will shift out data as it appears in the FIFO. As long as there is data, the HSTX shift register will shift once per clock cycle, and the frequency of popping from the FIFO is determined by the ratio of SHIFT and SHIFT_THRESH. When EN is 0, the FIFO is not popped. The shift counter and clock generator are also reset to their initial state for as long as EN is low. Note the initial phase of the clock generator can be configured by the CLKPHASE field. Once the HSTX is enabled again, and data is pushed to the FIFO, the generated clock's first rising edge will be one half-period after the first data is launched.">,
      Field<"EXPAND_EN", 1, 1, ReadWrite, "Enable the command expander. When 0, raw FIFO data is passed directly to the output shift register. When 1, the command expander can perform simple operations such as run length decoding on data between the FIFO and the shift register. Do not change CXPD_EN whilst EN is set. It's safe to set CXPD_EN simultaneously with setting EN.">,
      Field<"COUPLED_MODE", 4, 1, ReadWrite, "Enable the PIO-to-HSTX 1:1 connection. The HSTX must be clocked *directly* from the system clock (not just from some other clock source of the same frequency) for this synchronous interface to function correctly. When COUPLED_MODE is set, BITx_SEL_P and SEL_N indices 24 through 31 will select bits from the 8-bit PIO-to-HSTX path, rather than shifter bits. Indices of 0 through 23 will still index the shift register as normal. The PIO outputs connected to the PIO-to-HSTX bus are those same outputs that would appear on the HSTX-capable pins if those pins' FUNCSELs were set to PIO instead of HSTX. For example, if HSTX is on GPIOs 12 through 19, then PIO outputs 12 through 19 are connected to the HSTX when coupled mode is engaged.">,
      Field<"COUPLED_SEL", 5, 2, ReadWrite, "Select which PIO to use for coupled mode operation.">,
      Field<"SHIFT", 8, 5, ReadWrite, "How many bits to right-rotate the shift register by each cycle. The use of a rotate rather than a shift allows left shifts to be emulated, by subtracting the left-shift amount from 32. It also allows data to be repeated, when the product of SHIFT and N_SHIFTS is greater than 32.">,
      Field<"N_SHIFTS", 16, 5, ReadWrite, "Number of times to shift the shift register before refilling it from the FIFO. (A count of how many times it has been shifted, *not* the total shift distance.) A register value of 0 means shift 32 times.">,
      Field<"CLKPHASE", 24, 4, ReadWrite, "Set the initial phase of the generated clock. A CLKPHASE of 0 means the clock is initially low, and the first rising edge occurs after one half period of the generated clock (i.e. CLKDIV/2 cycles of clk_hstx). Incrementing CLKPHASE by 1 will advance the initial clock phase by one half clk_hstx period. For example, if CLKDIV=2 and CLKPHASE=1: * The clock will be initially low * The first rising edge will be 0.5 clk_hstx cycles after asserting first data * The first falling edge will be 1.5 clk_hstx cycles after asserting first data This configuration would be suitable for serialising at a bit rate of clk_hstx with a centre-aligned DDR clock. When the HSTX is halted by clearing CSR_EN, the clock generator will return to its initial phase as configured by the CLKPHASE field. Note CLKPHASE must be strictly less than double the value of CLKDIV (one full period), else its operation is undefined.">,
      Field<"CLKDIV", 28, 4, ReadWrite, "Clock period of the generated clock, measured in HSTX clock cycles. Can be odd or even. The generated clock advances only on cycles where the shift register shifts. For example, a clkdiv of 5 would generate a complete output clock period for every 5 HSTX clocks (or every 10 half-clocks). A CLKDIV value of 0 is mapped to a period of 16 HSTX clock cycles.">,
    ], "">,
    Register<"BIT0", 0x4, 32, [
      Field<"SEL_P", 0, 5, ReadWrite, "Shift register data bit select for the first half of the HSTX clock cycle">,
      Field<"SEL_N", 8, 5, ReadWrite, "Shift register data bit select for the second half of the HSTX clock cycle">,
      Field<"INV", 16, 1, ReadWrite, "Invert this data output (logical NOT)">,
      Field<"CLK", 17, 1, ReadWrite, "Connect this output to the generated clock, rather than the data shift register. SEL_P and SEL_N are ignored if this bit is set, but INV can still be set to generate an antiphase clock.">,
    ], "Data control register for output bit 0">,
    Register<"BIT1", 0x8, 32, [
      Field<"SEL_P", 0, 5, ReadWrite, "Shift register data bit select for the first half of the HSTX clock cycle">,
      Field<"SEL_N", 8, 5, ReadWrite, "Shift register data bit select for the second half of the HSTX clock cycle">,
      Field<"INV", 16, 1, ReadWrite, "Invert this data output (logical NOT)">,
      Field<"CLK", 17, 1, ReadWrite, "Connect this output to the generated clock, rather than the data shift register. SEL_P and SEL_N are ignored if this bit is set, but INV can still be set to generate an antiphase clock.">,
    ], "Data control register for output bit 1">,
    Register<"BIT2", 0xc, 32, [
      Field<"SEL_P", 0, 5, ReadWrite, "Shift register data bit select for the first half of the HSTX clock cycle">,
      Field<"SEL_N", 8, 5, ReadWrite, "Shift register data bit select for the second half of the HSTX clock cycle">,
      Field<"INV", 16, 1, ReadWrite, "Invert this data output (logical NOT)">,
      Field<"CLK", 17, 1, ReadWrite, "Connect this output to the generated clock, rather than the data shift register. SEL_P and SEL_N are ignored if this bit is set, but INV can still be set to generate an antiphase clock.">,
    ], "Data control register for output bit 2">,
    Register<"BIT3", 0x10, 32, [
      Field<"SEL_P", 0, 5, ReadWrite, "Shift register data bit select for the first half of the HSTX clock cycle">,
      Field<"SEL_N", 8, 5, ReadWrite, "Shift register data bit select for the second half of the HSTX clock cycle">,
      Field<"INV", 16, 1, ReadWrite, "Invert this data output (logical NOT)">,
      Field<"CLK", 17, 1, ReadWrite, "Connect this output to the generated clock, rather than the data shift register. SEL_P and SEL_N are ignored if this bit is set, but INV can still be set to generate an antiphase clock.">,
    ], "Data control register for output bit 3">,
    Register<"BIT4", 0x14, 32, [
      Field<"SEL_P", 0, 5, ReadWrite, "Shift register data bit select for the first half of the HSTX clock cycle">,
      Field<"SEL_N", 8, 5, ReadWrite, "Shift register data bit select for the second half of the HSTX clock cycle">,
      Field<"INV", 16, 1, ReadWrite, "Invert this data output (logical NOT)">,
      Field<"CLK", 17, 1, ReadWrite, "Connect this output to the generated clock, rather than the data shift register. SEL_P and SEL_N are ignored if this bit is set, but INV can still be set to generate an antiphase clock.">,
    ], "Data control register for output bit 4">,
    Register<"BIT5", 0x18, 32, [
      Field<"SEL_P", 0, 5, ReadWrite, "Shift register data bit select for the first half of the HSTX clock cycle">,
      Field<"SEL_N", 8, 5, ReadWrite, "Shift register data bit select for the second half of the HSTX clock cycle">,
      Field<"INV", 16, 1, ReadWrite, "Invert this data output (logical NOT)">,
      Field<"CLK", 17, 1, ReadWrite, "Connect this output to the generated clock, rather than the data shift register. SEL_P and SEL_N are ignored if this bit is set, but INV can still be set to generate an antiphase clock.">,
    ], "Data control register for output bit 5">,
    Register<"BIT6", 0x1c, 32, [
      Field<"SEL_P", 0, 5, ReadWrite, "Shift register data bit select for the first half of the HSTX clock cycle">,
      Field<"SEL_N", 8, 5, ReadWrite, "Shift register data bit select for the second half of the HSTX clock cycle">,
      Field<"INV", 16, 1, ReadWrite, "Invert this data output (logical NOT)">,
      Field<"CLK", 17, 1, ReadWrite, "Connect this output to the generated clock, rather than the data shift register. SEL_P and SEL_N are ignored if this bit is set, but INV can still be set to generate an antiphase clock.">,
    ], "Data control register for output bit 6">,
    Register<"BIT7", 0x20, 32, [
      Field<"SEL_P", 0, 5, ReadWrite, "Shift register data bit select for the first half of the HSTX clock cycle">,
      Field<"SEL_N", 8, 5, ReadWrite, "Shift register data bit select for the second half of the HSTX clock cycle">,
      Field<"INV", 16, 1, ReadWrite, "Invert this data output (logical NOT)">,
      Field<"CLK", 17, 1, ReadWrite, "Connect this output to the generated clock, rather than the data shift register. SEL_P and SEL_N are ignored if this bit is set, but INV can still be set to generate an antiphase clock.">,
    ], "Data control register for output bit 7">,
    Register<"EXPAND_SHIFT", 0x24, 32, [
      Field<"RAW_SHIFT", 0, 5, ReadWrite, "How many bits to right-rotate the shift register by each time data is pushed to the output shifter, when the current command is a raw data command.">,
      Field<"RAW_N_SHIFTS", 8, 5, ReadWrite, "Number of times to consume from the shift register before refilling it from the FIFO, when the current command is a raw data command. A register value of 0 means shift 32 times.">,
      Field<"ENC_SHIFT", 16, 5, ReadWrite, "How many bits to right-rotate the shift register by each time data is pushed to the output shifter, when the current command is an encoded data command (e.g. TMDS).">,
      Field<"ENC_N_SHIFTS", 24, 5, ReadWrite, "Number of times to consume from the shift register before refilling it from the FIFO, when the current command is an encoded data command (e.g. TMDS). A register value of 0 means shift 32 times.">,
    ], "Configure the optional shifter inside the command expander">,
    Register<"EXPAND_TMDS", 0x28, 32, [
      Field<"L0_ROT", 0, 5, ReadWrite, "Right-rotate applied to the current shifter data before the lane 0 TMDS encoder. Remaining LSBs are masked to 0 after the rotate.">,
      Field<"L0_NBITS", 5, 3, ReadWrite, "Number of valid data bits for the lane 0 TMDS encoder, starting from bit 7 of the rotated data. Field values of 0 -> 7 encode counts of 1 -> 8 bits. Remaining LSBs are masked to 0 after the rotate.">,
      Field<"L1_ROT", 8, 5, ReadWrite, "Right-rotate applied to the current shifter data before the lane 1 TMDS encoder. Remaining LSBs are masked to 0 after the rotate.">,
      Field<"L1_NBITS", 13, 3, ReadWrite, "Number of valid data bits for the lane 1 TMDS encoder, starting from bit 7 of the rotated data. Field values of 0 -> 7 encode counts of 1 -> 8 bits. Remaining LSBs are masked to 0 after the rotate.">,
      Field<"L2_ROT", 16, 5, ReadWrite, "Right-rotate applied to the current shifter data before the lane 2 TMDS encoder. Remaining LSBs are masked to 0 after the rotate.">,
      Field<"L2_NBITS", 21, 3, ReadWrite, "Number of valid data bits for the lane 2 TMDS encoder, starting from bit 7 of the rotated data. Field values of 0 -> 7 encode counts of 1 -> 8 bits. Remaining LSBs are masked to 0 after the rotate.">,
    ], "Configure the optional TMDS encoder inside the command expander">,
  ];
}

class HSTX_CTRLInstance<string Name, int Base> : PeripheralInstance<Name, Base, HSTX_CTRLPeripheral>;
def HSTX_CTRL : HSTX_CTRLInstance<"HSTX_CTRL", 0x400c0000>;

#endif // _PERIPHERALS_HSTX_CTRL_TD
