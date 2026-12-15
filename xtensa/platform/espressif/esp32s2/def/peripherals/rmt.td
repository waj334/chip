#ifndef _PERIPHERALS_RMT_TD
#define _PERIPHERALS_RMT_TD

include "base.td"

def RMTPeripheral : PeripheralType<"RMT", "Remote Control"> {
  let accessWidth = 32;
  let registers = [
    RepeatingRegister<"CHDATA", 4, 0x0, 32, [
      Field<"DATA", 0, 32, ReadWrite, "The read and write data register for CHANNEL%s by apb fifo access.">,
    ], "The read and write data register for CHANNEL%s by apb fifo access.">,
    RepeatingRegister<"CHCONF0", 4, 0x10, 32, [
      Field<"DIV_CNT", 0, 8, ReadWrite, "This register is used to configure the divider for clock of CHANNEL%s.">,
      Field<"IDLE_THRES", 8, 16, ReadWrite, "When no edge is detected on the input signal and continuous clock cycles is longer than this register value, received process is finished.">,
      Field<"MEM_SIZE", 24, 3, ReadWrite, "This register is used to configure the maximum size of memory allocated to CHANNEL%s.">,
      Field<"CARRIER_EFF_EN", 27, 1, ReadWrite, "1: Add carrier modulation on the output signal only at the send data state for CHANNEL%s. 0: Add carrier modulation on the output signal at all state for CHANNEL%s. Only valid when RMT_CARRIER_EN_CH%s is 1.">,
      Field<"CARRIER_EN", 28, 1, ReadWrite, "This is the carrier modulation enable-control bit for CHANNEL%s. 1: Add carrier modulation in the output signal. 0: No carrier modulation in sig_out.">,
      Field<"CARRIER_OUT_LV", 29, 1, ReadWrite, "This bit is used to configure the position of carrier wave for CHANNEL%s. 1'h0: add carrier wave on low level. 1'h1: add carrier wave on high level.">,
    ], "Channel %s configure register 0">,
    RepeatingRegister<"CHCONF1", 4, 0x14, 32, [
      Field<"TX_START", 0, 1, ReadWrite, "Set this bit to start sending data on CHANNEL%s.">,
      Field<"RX_EN", 1, 1, ReadWrite, "Set this bit to enable receiver to receive data on CHANNEL%s.">,
      Field<"MEM_WR_RST", 2, 1, Write, "Set this bit to reset write ram address for CHANNEL%s by accessing receiver.">,
      Field<"MEM_RD_RST", 3, 1, Write, "Set this bit to reset read ram address for CHANNEL%s by accessing transmitter.">,
      Field<"APB_MEM_RST", 4, 1, Write, "Set this bit to reset W/R ram address for CHANNEL%s by accessing apb fifo.">,
      Field<"MEM_OWNER", 5, 1, ReadWrite, "This register marks the ownership of CHANNEL%s's ram block. 1'h1: Receiver is using the ram. 1'h0: Transmitter is using the ram.">,
      Field<"TX_CONTI_MODE", 6, 1, ReadWrite, "Set this bit to restart transmission from the first data to the last data in CHANNEL%s.">,
      Field<"RX_FILTER_EN", 7, 1, ReadWrite, "This is the receive filter's enable bit for CHANNEL%s.">,
      Field<"RX_FILTER_THRES", 8, 8, ReadWrite, "Ignores the input pulse when its width is smaller than this register value in APB clock periods (in receive mode).">,
      Field<"CHK_RX_CARRIER_EN", 16, 1, ReadWrite, "Set this bit to enable memory loop read mode when carrier modulation is enabled for channel %s.">,
      Field<"REF_ALWAYS_ON", 17, 1, ReadWrite, "This bit is used to select the base clock for CHANNEL%s. 1'h1: clk_apb 1'h0:clk_ref">,
      Field<"IDLE_OUT_LV", 18, 1, ReadWrite, "This bit configures the level of output signal in CHANNEL%s when the latter is in IDLE state.">,
      Field<"IDLE_OUT_EN", 19, 1, ReadWrite, "This is the output enable-control bit for CHANNEL%s in IDLE state.">,
      Field<"TX_STOP", 20, 1, ReadWrite, "Set this bit to stop the transmitter of CHANNEL%s sending data out.">,
    ], "Channel %s configure register 1">,
    RepeatingRegister<"CHSTATUS", 4, 0x30, 32, [
      Field<"MEM_WADDR_EX", 0, 9, Read, "This register records the memory address offset when receiver of CHANNEL%s is using the RAM.">,
      Field<"MEM_RADDR_EX", 10, 9, Read, "This register records the memory address offset when transmitter of CHANNEL%s is using the RAM.">,
      Field<"STATE", 20, 3, Read, "This register records the FSM status of CHANNEL%s.">,
      Field<"MEM_OWNER_ERR", 23, 1, Read, "This status bit will be set when the ownership of memory block is wrong.">,
      Field<"MEM_FULL", 24, 1, Read, "This status bit will be set if the receiver receives more data than the memory size.">,
      Field<"MEM_EMPTY", 25, 1, Read, "This status bit will be set when the data to be set is more than memory size and the wraparound mode is disabled.">,
      Field<"APB_MEM_WR_ERR", 26, 1, Read, "This status bit will be set if the offset address out of memory size when writes via APB bus.">,
      Field<"APB_MEM_RD_ERR", 27, 1, Read, "This status bit will be set if the offset address out of memory size when reads via APB bus.">,
    ], "Channel %s status register">,
    RepeatingRegister<"CHADDR", 4, 0x40, 32, [
      Field<"APB_MEM_WADDR", 0, 9, Read, "This register records the memory address offset when writes RAM over APB bus.">,
      Field<"APB_MEM_RADDR", 10, 9, Read, "This register records the memory address offset when reads RAM over APB bus.">,
    ], "Channel %s address register">,
    Register<"INT_RAW", 0x50, 32, [
      Field<"CH_TX_END", 0, 1, Read, "The interrupt raw bit for CHANNEL%s. Triggered when transmission done.">,
      Field<"CH_RX_END", 1, 1, Read, "The interrupt raw bit for CHANNEL%s. Triggered when reception done.">,
      Field<"CH_ERR", 2, 1, Read, "The interrupt raw bit for CHANNEL%s. Triggered when error occurs.">,
      Field<"CH_TX_THR_EVENT", 12, 1, Read, "The interrupt raw bit for CHANNEL%s. Triggered when transmitter sent more data than configured value.">,
      Field<"CH_TX_LOOP", 16, 1, Read, "The interrupt raw bit for CHANNEL%s. Triggered when the loop count reaches the configured threshold value.">,
    ], "Raw interrupt status">,
    Register<"INT_ST", 0x54, 32, [
      Field<"CH_TX_END", 0, 1, Read, "The masked interrupt status bit for CH%s_TX_END_INT.">,
      Field<"CH_RX_END", 1, 1, Read, "The masked interrupt status bit for CH%s_RX_END_INT.">,
      Field<"CH_ERR", 2, 1, Read, "The masked interrupt status bit for CH%s_ERR_INT.">,
      Field<"CH_TX_THR_EVENT", 12, 1, Read, "The masked interrupt status bit for CH%s_TX_THR_EVENT_INT.">,
      Field<"CH_TX_LOOP", 16, 1, Read, "The masked interrupt status bit for CH%s_TX_LOOP_INT.">,
    ], "Masked interrupt status">,
    Register<"INT_ENA", 0x58, 32, [
      Field<"CH_TX_END", 0, 1, ReadWrite, "The interrupt enabled bit for CH%s_TX_END_INT.">,
      Field<"CH_RX_END", 1, 1, ReadWrite, "The interrupt enabled bit for CH%s_RX_END_INT.">,
      Field<"CH_ERR", 2, 1, ReadWrite, "The interrupt enabled bit for CH%s_ERR_INT.">,
      Field<"CH_TX_THR_EVENT", 12, 1, ReadWrite, "The interrupt enabled bit for CH%s_TX_THR_EVENT_INT.">,
      Field<"CH_TX_LOOP", 16, 1, ReadWrite, "The interrupt enabled bit for CH%s_TX_LOOP_INT.">,
    ], "Interrupt enable bits">,
    Register<"INT_CLR", 0x5c, 32, [
      Field<"CH_TX_END", 0, 1, Write, "Set this bit to clear the CH%s_TX_END_INT interrupt.">,
      Field<"CH_RX_END", 1, 1, Write, "Set this bit to clear the CH%s_RX_END_INT interrupt.">,
      Field<"CH_ERR", 2, 1, Write, "Set this bit to clear the CH%s_ERR_INT interrupt.">,
      Field<"CH_TX_THR_EVENT", 12, 1, Write, "Set this bit to clear the CH%s_TX_THR_EVENT_INT interrupt.">,
      Field<"CH_TX_LOOP", 16, 1, Write, "Set this bit to clear the CH%s_TX_LOOP_INT interrupt.">,
    ], "Interrupt clear bits">,
    RepeatingRegister<"CHCARRIER_DUTY", 4, 0x60, 32, [
      Field<"CARRIER_LOW", 0, 16, ReadWrite, "This register is used to configure carrier wave 's low level clock period for CHANNEL%s.">,
      Field<"CARRIER_HIGH", 16, 16, ReadWrite, "This register is used to configure carrier wave 's high level clock period for CHANNEL%s.">,
    ], "Channel %s duty cycle configuration register">,
    RepeatingRegister<"CH_TX_LIM", 4, 0x70, 32, [
      Field<"TX_LIM", 0, 9, ReadWrite, "This register is used to configure the maximum entries that CHANNEL%s can send out.">,
      Field<"TX_LOOP_NUM", 9, 10, ReadWrite, "This register is used to configure the maximum loop count when tx_conti_mode is valid.">,
      Field<"TX_LOOP_CNT_EN", 19, 1, ReadWrite, "This register is the enabled bit for loop count.">,
      Field<"LOOP_COUNT_RESET", 20, 1, Write, "This register is used to reset the loop count when tx_conti_mode is valid.">,
    ], "Channel %s Tx event configuration register">,
    Register<"APB_CONF", 0x80, 32, [
      Field<"APB_FIFO_MASK", 0, 1, ReadWrite, "1'h1: access memory directly. 1'h0: access memory by FIFO.">,
      Field<"MEM_TX_WRAP_EN", 1, 1, ReadWrite, "This is the enable bit for wraparound mode: it will resume sending at the start when the data to be sent is more than its memory size.">,
      Field<"MEM_CLK_FORCE_ON", 2, 1, ReadWrite, "Set this bit to enable the clock for RMT memory.">,
      Field<"MEM_FORCE_PD", 3, 1, ReadWrite, "Set this bit to power down RMT memory.">,
      Field<"MEM_FORCE_PU", 4, 1, ReadWrite, "1: Disable RMT memory light sleep power down function. 0: Power down RMT memory when RMT is in light sleep mode.">,
      Field<"CLK_EN", 31, 1, ReadWrite, "RMT register clock gate enable signal. 1: Power up the drive clock of registers. 0: Power down the drive clock of registers">,
    ], "RMT apb configuration register">,
    Register<"TX_SIM", 0x84, 32, [
      Field<"CH0", 0, 1, ReadWrite, "Set this bit to enable CHANNEL0 to start sending data synchronously with other enabled channels.">,
      Field<"CH1", 1, 1, ReadWrite, "Set this bit to enable CHANNEL1 to start sending data synchronously with other enabled channels.">,
      Field<"CH2", 2, 1, ReadWrite, "Set this bit to enable CHANNEL2 to start sending data synchronously with other enabled channels.">,
      Field<"CH3", 3, 1, ReadWrite, "Set this bit to enable CHANNEL3 to start sending data synchronously with other enabled channels.">,
      Field<"EN", 4, 1, ReadWrite, "This register is used to enable multiple of channels to start sending data synchronously.">,
    ], "RMT TX synchronous register">,
    Register<"REF_CNT_RST", 0x88, 32, [
      Field<"CH0", 0, 1, ReadWrite, "This register is used to reset the clock divider of CHANNEL0.">,
      Field<"CH1", 1, 1, ReadWrite, "This register is used to reset the clock divider of CHANNEL1.">,
      Field<"CH2", 2, 1, ReadWrite, "This register is used to reset the clock divider of CHANNEL2.">,
      Field<"CH3", 3, 1, ReadWrite, "This register is used to reset the clock divider of CHANNEL3.">,
    ], "RMT clock divider reset register">,
    RepeatingRegister<"CH_RX_CARRIER_RM", 4, 0x8c, 32, [
      Field<"CARRIER_LOW_THRES", 0, 16, ReadWrite, "The low level period in a carrier modulation mode is (REG_RMT_REG_CARRIER_LOW_THRES_CH%s + 1) for channel %s.">,
      Field<"CARRIER_HIGH_THRES", 16, 16, ReadWrite, "The high level period in a carrier modulation mode is (REG_RMT_REG_CARRIER_HIGH_THRES_CH%s + 1) for channel %s.">,
    ], "Channel %s carrier remove register">,
    Register<"DATE", 0xfc, 32, [
      Field<"DATE", 0, 32, ReadWrite, "This is the version register.">,
    ], "RMT version register">,
  ];
}

class RMTInstance<string Name, int Base> : PeripheralInstance<Name, Base, RMTPeripheral>;
def RMT : RMTInstance<"RMT", 0x3f416000>;

#endif // _PERIPHERALS_RMT_TD
