#ifndef _PERIPHERALS_SPI0_TD
#define _PERIPHERALS_SPI0_TD

include "base.td"

def SPI0Peripheral : PeripheralType<"SPI0", "SPI (Serial Peripheral Interface) Controller 0"> {
  let accessWidth = 32;
  let registers = [
    Register<"CTRL", 0x8, 32, [
      Field<"FDUMMY_OUT", 3, 1, ReadWrite, "In the dummy phase the signal level of spi is output by the spi controller.">,
      Field<"FCMD_DUAL", 7, 1, ReadWrite, "Apply 2 signals during command phase 1:enable 0: disable">,
      Field<"FCMD_QUAD", 8, 1, ReadWrite, "Apply 4 signals during command phase 1:enable 0: disable">,
      Field<"FASTRD_MODE", 13, 1, ReadWrite, "This bit enable the bits: spi_mem_fread_qio, spi_mem_fread_dio, spi_mem_fread_qout and spi_mem_fread_dout. 1: enable 0: disable.">,
      Field<"FREAD_DUAL", 14, 1, ReadWrite, "In the read operations, read-data phase apply 2 signals. 1: enable 0: disable.">,
      Field<"Q_POL", 18, 1, ReadWrite, "The bit is used to set MISO line polarity, 1: high 0, low">,
      Field<"D_POL", 19, 1, ReadWrite, "The bit is used to set MOSI line polarity, 1: high 0, low">,
      Field<"FREAD_QUAD", 20, 1, ReadWrite, "In the read operations read-data phase apply 4 signals. 1: enable 0: disable.">,
      Field<"WP", 21, 1, ReadWrite, "Write protect signal output when SPI is idle. 1: output high, 0: output low.">,
      Field<"FREAD_DIO", 23, 1, ReadWrite, "In the read operations address phase and read-data phase apply 2 signals. 1: enable 0: disable.">,
      Field<"FREAD_QIO", 24, 1, ReadWrite, "In the read operations address phase and read-data phase apply 4 signals. 1: enable 0: disable.">,
    ], "SPI0 control register.">,
    Register<"CTRL1", 0xc, 32, [
      Field<"CLK_MODE", 0, 2, ReadWrite, "SPI clock mode bits. 0: SPI clock is off when CS inactive 1: SPI clock is delayed one cycle after CS inactive 2: SPI clock is delayed two cycles after CS inactive 3: SPI clock is alwasy on.">,
      Field<"RXFIFO_RST", 30, 1, WriteOneToSet, "SPI0 RX FIFO reset signal.">,
    ], "SPI0 control1 register.">,
    Register<"CTRL2", 0x10, 32, [
      Field<"CS_SETUP_TIME", 0, 5, ReadWrite, "(cycles-1) of prepare phase by spi clock this bits are combined with spi_mem_cs_setup bit.">,
      Field<"CS_HOLD_TIME", 5, 5, ReadWrite, "Spi cs signal is delayed to inactive by spi clock this bits are combined with spi_mem_cs_hold bit.">,
      Field<"CS_HOLD_DELAY", 25, 6, ReadWrite, "These bits are used to set the minimum CS high time tSHSL between SPI burst transfer when accesses to flash. tSHSL is (SPI_MEM_CS_HOLD_DELAY[5:0] + 1) MSPI core clock cycles.">,
      Field<"SYNC_RESET", 31, 1, WriteOneToSet, "The FSM will be reset.">,
    ], "SPI0 control2 register.">,
    Register<"CLOCK", 0x14, 32, [
      Field<"CLKCNT_L", 0, 8, ReadWrite, "In the master mode it must be equal to spi_mem_clkcnt_N.">,
      Field<"CLKCNT_H", 8, 8, ReadWrite, "In the master mode it must be floor((spi_mem_clkcnt_N+1)/2-1).">,
      Field<"CLKCNT_N", 16, 8, ReadWrite, "In the master mode it is the divider of spi_mem_clk. So spi_mem_clk frequency is system/(spi_mem_clkcnt_N+1)">,
      Field<"CLK_EQU_SYSCLK", 31, 1, ReadWrite, "Set this bit in 1-division mode.">,
    ], "SPI clock division control register.">,
    Register<"USER", 0x18, 32, [
      Field<"CS_HOLD", 6, 1, ReadWrite, "spi cs keep low when spi is in done phase. 1: enable 0: disable.">,
      Field<"CS_SETUP", 7, 1, ReadWrite, "spi cs is enable when spi is in prepare phase. 1: enable 0: disable.">,
      Field<"CK_OUT_EDGE", 9, 1, ReadWrite, "the bit combined with spi_mem_mosi_delay_mode bits to set mosi signal delay mode.">,
      Field<"USR_DUMMY_IDLE", 26, 1, ReadWrite, "spi clock is disable in dummy phase when the bit is enable.">,
      Field<"USR_DUMMY", 29, 1, ReadWrite, "This bit enable the dummy phase of an operation.">,
    ], "SPI0 user register.">,
    Register<"USER1", 0x1c, 32, [
      Field<"USR_DUMMY_CYCLELEN", 0, 6, ReadWrite, "The length in spi_mem_clk cycles of dummy phase. The register value shall be (cycle_num-1).">,
      Field<"USR_ADDR_BITLEN", 26, 6, ReadWrite, "The length in bits of address phase. The register value shall be (bit_num-1).">,
    ], "SPI0 user1 register.">,
    Register<"USER2", 0x20, 32, [
      Field<"USR_COMMAND_VALUE", 0, 16, ReadWrite, "The value of command.">,
      Field<"USR_COMMAND_BITLEN", 28, 4, ReadWrite, "The length in bits of command phase. The register value shall be (bit_num-1)">,
    ], "SPI0 user2 register.">,
    Register<"RD_STATUS", 0x2c, 32, [
      Field<"WB_MODE", 16, 8, ReadWrite, "Mode bits in the flash fast read mode it is combined with spi_mem_fastrd_mode bit.">,
    ], "SPI0 read control register.">,
    Register<"MISC", 0x34, 32, [
      Field<"TRANS_END", 3, 1, ReadWrite, "The bit is used to indicate the spi0_mst_st controlled transmitting is done.">,
      Field<"TRANS_END_INT_ENA", 4, 1, ReadWrite, "The bit is used to enable the interrupt of spi0_mst_st controlled transmitting is done.">,
      Field<"CSPI_ST_TRANS_END", 5, 1, ReadWrite, "The bit is used to indicate the spi0_slv_st controlled transmitting is done.">,
      Field<"CSPI_ST_TRANS_END_INT_ENA", 6, 1, ReadWrite, "The bit is used to enable the interrupt of spi0_slv_st controlled transmitting is done.">,
      Field<"CK_IDLE_EDGE", 9, 1, ReadWrite, "1: spi clk line is high when idle 0: spi clk line is low when idle">,
      Field<"CS_KEEP_ACTIVE", 10, 1, ReadWrite, "spi cs line keep low when the bit is set.">,
    ], "SPI0 misc register">,
    Register<"CACHE_FCTRL", 0x3c, 32, [
      Field<"CACHE_REQ_EN", 0, 1, ReadWrite, "For SPI0, Cache access enable, 1: enable, 0:disable.">,
      Field<"CACHE_USR_ADDR_4BYTE", 1, 1, ReadWrite, "For SPI0, cache read flash with 4 bytes address, 1: enable, 0:disable.">,
      Field<"CACHE_FLASH_USR_CMD", 2, 1, ReadWrite, "For SPI0, cache read flash for user define command, 1: enable, 0:disable.">,
      Field<"FDIN_DUAL", 3, 1, ReadWrite, "For SPI0 flash, din phase apply 2 signals. 1: enable 0: disable. The bit is the same with spi_mem_fread_dio.">,
      Field<"FDOUT_DUAL", 4, 1, ReadWrite, "For SPI0 flash, dout phase apply 2 signals. 1: enable 0: disable. The bit is the same with spi_mem_fread_dio.">,
      Field<"FADDR_DUAL", 5, 1, ReadWrite, "For SPI0 flash, address phase apply 2 signals. 1: enable 0: disable. The bit is the same with spi_mem_fread_dio.">,
      Field<"FDIN_QUAD", 6, 1, ReadWrite, "For SPI0 flash, din phase apply 4 signals. 1: enable 0: disable. The bit is the same with spi_mem_fread_qio.">,
      Field<"FDOUT_QUAD", 7, 1, ReadWrite, "For SPI0 flash, dout phase apply 4 signals. 1: enable 0: disable. The bit is the same with spi_mem_fread_qio.">,
      Field<"FADDR_QUAD", 8, 1, ReadWrite, "For SPI0 flash, address phase apply 4 signals. 1: enable 0: disable. The bit is the same with spi_mem_fread_qio.">,
    ], "SPI0 bit mode control register.">,
    Register<"FSM", 0x54, 32, [
      Field<"CSPI_ST", 0, 4, Read, "The current status of SPI0 slave FSM: spi0_slv_st. 0: idle state, 1: preparation state, 2: send command state, 3: send address state, 4: wait state, 5: read data state, 6:write data state, 7: done state, 8: read data end state.">,
      Field<"EM_ST", 4, 3, Read, "The current status of SPI0 master FSM: spi0_mst_st. 0: idle state, 1:EM_CACHE_GRANT , 2: program/erase suspend state, 3: SPI0 read data state, 4: wait cache/EDMA sent data is stored in SPI0 TX FIFO, 5: SPI0 write data state.">,
      Field<"CSPI_LOCK_DELAY_TIME", 7, 5, ReadWrite, "The lock delay time of SPI0/1 arbiter by spi0_slv_st, after PER is sent by SPI1.">,
    ], "SPI0 FSM status register">,
    Register<"TIMING_CALI", 0xa8, 32, [
      Field<"TIMING_CLK_ENA", 0, 1, ReadWrite, "The bit is used to enable timing adjust clock for all reading operations.">,
      Field<"TIMING_CALI", 1, 1, ReadWrite, "The bit is used to enable timing auto-calibration for all reading operations.">,
      Field<"EXTRA_DUMMY_CYCLELEN", 2, 3, ReadWrite, "add extra dummy spi clock cycle length for spi clock calibration.">,
    ], "SPI0 timing calibration register">,
    Register<"DIN_MODE", 0xac, 32, [
      Field<"DIN0_MODE", 0, 2, ReadWrite, "the input signals are delayed by system clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the posedge of clk_160, 4 input with the negedge of clk_160, 5: input with the spi_clk high edge, 6: input with the spi_clk low edge">,
      Field<"DIN1_MODE", 2, 2, ReadWrite, "the input signals are delayed by system clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the posedge of clk_160, 4 input with the negedge of clk_160, 5: input with the spi_clk high edge, 6: input with the spi_clk low edge">,
      Field<"DIN2_MODE", 4, 2, ReadWrite, "the input signals are delayed by system clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the posedge of clk_160, 4 input with the negedge of clk_160, 5: input with the spi_clk high edge, 6: input with the spi_clk low edge">,
      Field<"DIN3_MODE", 6, 2, ReadWrite, "the input signals are delayed by system clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the posedge of clk_160, 4 input with the negedge of clk_160, 5: input with the spi_clk high edge, 6: input with the spi_clk low edge">,
    ], "SPI0 input delay mode control register">,
    Register<"DIN_NUM", 0xb0, 32, [
      Field<"DIN0_NUM", 0, 2, ReadWrite, "the input signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,...">,
      Field<"DIN1_NUM", 2, 2, ReadWrite, "the input signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,...">,
      Field<"DIN2_NUM", 4, 2, ReadWrite, "the input signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,...">,
      Field<"DIN3_NUM", 6, 2, ReadWrite, "the input signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,...">,
    ], "SPI0 input delay number control register">,
    Register<"DOUT_MODE", 0xb4, 32, [
      Field<"DOUT0_MODE", 0, 1, ReadWrite, "the output signals are delayed by system clock cycles, 0: output without delayed, 1: output with the posedge of clk_apb,2 output with the negedge of clk_apb, 3: output with the posedge of clk_160,4 output with the negedge of clk_160,5: output with the spi_clk high edge ,6: output with the spi_clk low edge">,
      Field<"DOUT1_MODE", 1, 1, ReadWrite, "the output signals are delayed by system clock cycles, 0: output without delayed, 1: output with the posedge of clk_apb,2 output with the negedge of clk_apb, 3: output with the posedge of clk_160,4 output with the negedge of clk_160,5: output with the spi_clk high edge ,6: output with the spi_clk low edge">,
      Field<"DOUT2_MODE", 2, 1, ReadWrite, "the output signals are delayed by system clock cycles, 0: output without delayed, 1: output with the posedge of clk_apb,2 output with the negedge of clk_apb, 3: output with the posedge of clk_160,4 output with the negedge of clk_160,5: output with the spi_clk high edge ,6: output with the spi_clk low edge">,
      Field<"DOUT3_MODE", 3, 1, ReadWrite, "the output signals are delayed by system clock cycles, 0: output without delayed, 1: output with the posedge of clk_apb,2 output with the negedge of clk_apb, 3: output with the posedge of clk_160,4 output with the negedge of clk_160,5: output with the spi_clk high edge ,6: output with the spi_clk low edge">,
    ], "SPI0 output delay mode control register">,
    Register<"CLOCK_GATE", 0xdc, 32, [
      Field<"CLK_EN", 0, 1, ReadWrite, "Register clock gate enable signal. 1: Enable. 0: Disable.">,
    ], "SPI0 clk_gate register">,
    Register<"CORE_CLK_SEL", 0xe0, 32, [
      Field<"SPI01_CLK_SEL", 0, 2, ReadWrite, "When the digital system clock selects PLL clock and the frequency of PLL clock is 480MHz, the value of reg_spi01_clk_sel: 0: SPI0/1 module clock (clk) is 80MHz. 1: SPI0/1 module clock (clk) is 120MHz. 2: SPI0/1 module clock (clk) 160MHz. 3: Not used. When the digital system clock selects PLL clock and the frequency of PLL clock is 320MHz, the value of reg_spi01_clk_sel: 0: SPI0/1 module clock (clk) is 80MHz. 1: SPI0/1 module clock (clk) is 80MHz. 2: SPI0/1 module clock (clk) 160MHz. 3: Not used.">,
    ], "SPI0 module clock select register">,
    Register<"DATE", 0x3fc, 32, [
      Field<"DATE", 0, 28, ReadWrite, "SPI register version.">,
    ], "Version control register">,
  ];
}

class SPI0Instance<string Name, int Base> : PeripheralInstance<Name, Base, SPI0Peripheral>;
def SPI0 : SPI0Instance<"SPI0", 0x60003000>;

#endif // _PERIPHERALS_SPI0_TD
