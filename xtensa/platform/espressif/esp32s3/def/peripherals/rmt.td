#ifndef _PERIPHERALS_RMT_TD
#define _PERIPHERALS_RMT_TD

include "base.td"

def RMTPeripheral : PeripheralType<"RMT", "Remote Control"> {
  let accessWidth = 32;
  let registers = [
    RepeatingRegister<"CHDATA", 8, 0x0, 32, [
      Field<"DATA", 0, 32, ReadWrite, "Read and write data for channel %s via APB FIFO.">,
    ], "The read and write data register for CHANNEL%s by apb fifo access.">,
    RepeatingRegister<"CH_TX_CONF0", 4, 0x20, 32, [
      Field<"TX_START", 0, 1, WriteOneToSet, "Set this bit to start sending data on CHANNEL%s.">,
      Field<"MEM_RD_RST", 1, 1, WriteOneToSet, "Set this bit to reset read ram address for CHANNEL%s by accessing transmitter.">,
      Field<"APB_MEM_RST", 2, 1, WriteOneToSet, "Set this bit to reset W/R ram address for CHANNEL%s by accessing apb fifo.">,
      Field<"TX_CONTI_MODE", 3, 1, ReadWrite, "Set this bit to restart transmission from the first data to the last data in CHANNEL%s.">,
      Field<"MEM_TX_WRAP_EN", 4, 1, ReadWrite, "This is the channel %s enable bit for wraparound mode: it will resume sending at the start when the data to be sent is more than its memory size.">,
      Field<"IDLE_OUT_LV", 5, 1, ReadWrite, "This bit configures the level of output signal in CHANNEL%s when the latter is in IDLE state.">,
      Field<"IDLE_OUT_EN", 6, 1, ReadWrite, "This is the output enable-control bit for CHANNEL%s in IDLE state.">,
      Field<"TX_STOP", 7, 1, ReadWriteOneToSet, "Set this bit to stop the transmitter of CHANNEL%s sending data out.">,
      Field<"DIV_CNT", 8, 8, ReadWrite, "This register is used to configure the divider for clock of CHANNEL%s.">,
      Field<"MEM_SIZE", 16, 4, ReadWrite, "This register is used to configure the maximum size of memory allocated to CHANNEL%s.">,
      Field<"CARRIER_EFF_EN", 20, 1, ReadWrite, "1: Add carrier modulation on the output signal only at the send data state for CHANNEL%s. 0: Add carrier modulation on the output signal at all state for CHANNEL%s. Only valid when RMT_CARRIER_EN_CH%s is 1.">,
      Field<"CARRIER_EN", 21, 1, ReadWrite, "This is the carrier modulation enable-control bit for CHANNEL%s. 1: Add carrier modulation in the output signal. 0: No carrier modulation in sig_out.">,
      Field<"CARRIER_OUT_LV", 22, 1, ReadWrite, "This bit is used to configure the position of carrier wave for CHANNEL%s. 1'h0: add carrier wave on low level. 1'h1: add carrier wave on high level.">,
      Field<"AFIFO_RST", 23, 1, WriteOneToSet, "Reserved">,
      Field<"CONF_UPDATE", 24, 1, WriteOneToSet, "synchronization bit for CHANNEL%s">,
    ], "Channel %s configure register 0">,
    RepeatingRegister<"CH_RX_CONF0", 4, 0x30, 32, [
      Field<"DIV_CNT", 0, 8, ReadWrite, "This register is used to configure the divider for clock of CHANNEL%s.">,
      Field<"IDLE_THRES", 8, 15, ReadWrite, "When no edge is detected on the input signal and continuous clock cycles is longer than this register value, received process is finished.">,
      Field<"MEM_SIZE", 24, 4, ReadWrite, "This register is used to configure the maximum size of memory allocated to CHANNEL%s.">,
      Field<"CARRIER_EN", 28, 1, ReadWrite, "This is the carrier modulation enable-control bit for CHANNEL%s. 1: Add carrier modulation in the output signal. 0: No carrier modulation in sig_out.">,
      Field<"CARRIER_OUT_LV", 29, 1, ReadWrite, "This bit is used to configure the position of carrier wave for CHANNEL%s. 1'h0: add carrier wave on low level. 1'h1: add carrier wave on high level.">,
    ], "Channel %s configure register 0">,
    RepeatingRegister<"CH_RX_CONF1", 4, 0x34, 32, [
      Field<"RX_EN", 0, 1, ReadWrite, "Set this bit to enable receiver to receive data on CHANNEL%s.">,
      Field<"MEM_WR_RST", 1, 1, WriteOneToSet, "Set this bit to reset write ram address for CHANNEL%s by accessing receiver.">,
      Field<"APB_MEM_RST", 2, 1, WriteOneToSet, "Set this bit to reset W/R ram address for CHANNEL%s by accessing apb fifo.">,
      Field<"MEM_OWNER", 3, 1, ReadWriteOneToSet, "This register marks the ownership of CHANNEL%s's ram block. 1'h1: Receiver is using the ram. 1'h0: APB bus is using the ram.">,
      Field<"RX_FILTER_EN", 4, 1, ReadWrite, "This is the receive filter's enable bit for CHANNEL%s.">,
      Field<"RX_FILTER_THRES", 5, 8, ReadWrite, "Ignores the input pulse when its width is smaller than this register value in APB clock periods (in receive mode).">,
      Field<"MEM_RX_WRAP_EN", 13, 1, ReadWrite, "This is the channel %s enable bit for wraparound mode: it will resume receiving at the start when the data to be received is more than its memory size.">,
      Field<"AFIFO_RST", 14, 1, WriteOneToSet, "Reserved">,
      Field<"CONF_UPDATE", 15, 1, WriteOneToSet, "synchronization bit for CHANNEL%s">,
    ], "Channel %s configure register 1">,
    RepeatingRegister<"CH_TX_STATUS", 4, 0x50, 32, [
      Field<"MEM_RADDR_EX", 0, 10, Read, "This register records the memory address offset when transmitter of CHANNEL%s is using the RAM.">,
      Field<"APB_MEM_WADDR", 11, 10, Read, "This register records the memory address offset when writes RAM over APB bus.">,
      Field<"STATE", 22, 3, Read, "This register records the FSM status of CHANNEL%s.">,
      Field<"MEM_EMPTY", 25, 1, Read, "This status bit will be set when the data to be set is more than memory size and the wraparound mode is disabled.">,
      Field<"APB_MEM_WR_ERR", 26, 1, Read, "This status bit will be set if the offset address out of memory size when writes via APB bus.">,
    ], "Channel %s status register">,
    RepeatingRegister<"CH_RX_STATUS", 4, 0x60, 32, [
      Field<"MEM_WADDR_EX", 0, 10, Read, "This register records the memory address offset when receiver of CHANNEL%s is using the RAM.">,
      Field<"APB_MEM_RADDR", 11, 10, Read, "This register records the memory address offset when reads RAM over APB bus.">,
      Field<"STATE", 22, 3, Read, "This register records the FSM status of CHANNEL%s.">,
      Field<"MEM_OWNER_ERR", 25, 1, Read, "This status bit will be set when the ownership of memory block is wrong.">,
      Field<"MEM_FULL", 26, 1, Read, "This status bit will be set if the receiver receives more data than the memory size.">,
      Field<"APB_MEM_RD_ERR", 27, 1, Read, "This status bit will be set if the offset address out of memory size when reads via APB bus.">,
    ], "Channel %s status register">,
    Register<"INT_RAW", 0x70, 32, [
      Field<"CH_TX_END", 0, 1, ReadWrite, "The interrupt raw bit for CHANNEL%s. Triggered when transmission done.">,
      Field<"CH_TX_ERR", 4, 1, ReadWrite, "The interrupt raw bit for CHANNEL%s. Triggered when error occurs.">,
      Field<"CH_TX_THR_EVENT", 8, 1, ReadWrite, "The interrupt raw bit for CHANNEL%s. Triggered when transmitter sent more data than configured value.">,
      Field<"CH_TX_LOOP", 12, 1, ReadWrite, "The interrupt raw bit for CHANNEL%s. Triggered when the loop count reaches the configured threshold value.">,
      Field<"CH_RX_END", 16, 1, ReadWrite, "The interrupt raw bit for CHANNEL4. Triggered when reception done.">,
      Field<"CH_RX_ERR", 20, 1, ReadWrite, "The interrupt raw bit for CHANNEL4. Triggered when error occurs.">,
      Field<"CH_RX_THR_EVENT", 24, 1, ReadWrite, "The interrupt raw bit for CHANNEL4. Triggered when receiver receive more data than configured value.">,
      Field<"TX_CH3_DMA_ACCESS_FAIL", 28, 1, ReadWrite, "The interrupt raw bit for CHANNEL3. Triggered when dma accessing CHANNEL3 fails.">,
      Field<"RX_CH7_DMA_ACCESS_FAIL", 29, 1, ReadWrite, "The interrupt raw bit for CHANNEL7. Triggered when dma accessing CHANNEL7 fails.">,
    ], "Raw interrupt status">,
    Register<"INT_ST", 0x74, 32, [
      Field<"CH_TX_END", 0, 1, Read, "The masked interrupt status bit for CH%s_TX_END_INT.">,
      Field<"CH_TX_ERR", 4, 1, Read, "The masked interrupt status bit for CH%s_ERR_INT.">,
      Field<"CH_TX_THR_EVENT", 8, 1, Read, "The masked interrupt status bit for CH%s_TX_THR_EVENT_INT.">,
      Field<"CH_TX_LOOP", 12, 1, Read, "The masked interrupt status bit for CH%s_TX_LOOP_INT.">,
      Field<"CH_RX_END", 16, 1, Read, "The masked interrupt status bit for CH4_RX_END_INT.">,
      Field<"CH_RX_ERR", 20, 1, Read, "The masked interrupt status bit for CH4_ERR_INT.">,
      Field<"CH_RX_THR_EVENT", 24, 1, Read, "The masked interrupt status bit for CH4_RX_THR_EVENT_INT.">,
      Field<"TX_CH3_DMA_ACCESS_FAIL", 28, 1, Read, "The masked interrupt status bit for CH3_DMA_ACCESS_FAIL_INT.">,
      Field<"RX_CH7_DMA_ACCESS_FAIL", 29, 1, Read, "The masked interrupt status bit for CH7_DMA_ACCESS_FAIL_INT.">,
    ], "Masked interrupt status">,
    Register<"INT_ENA", 0x78, 32, [
      Field<"CH_TX_END", 0, 1, ReadWrite, "The interrupt enable bit for CH%s_TX_END_INT.">,
      Field<"CH_TX_ERR", 4, 1, ReadWrite, "The interrupt enable bit for CH%s_ERR_INT.">,
      Field<"CH_TX_THR_EVENT", 8, 1, ReadWrite, "The interrupt enable bit for CH%s_TX_THR_EVENT_INT.">,
      Field<"CH_TX_LOOP", 12, 1, ReadWrite, "The interrupt enable bit for CH%s_TX_LOOP_INT.">,
      Field<"CH_RX_END", 16, 1, ReadWrite, "The interrupt enable bit for CH4_RX_END_INT.">,
      Field<"CH_RX_ERR", 20, 1, ReadWrite, "The interrupt enable bit for CH4_ERR_INT.">,
      Field<"CH_RX_THR_EVENT", 24, 1, ReadWrite, "The interrupt enable bit for CH4_RX_THR_EVENT_INT.">,
      Field<"TX_CH3_DMA_ACCESS_FAIL", 28, 1, ReadWrite, "The interrupt enable bit for CH3_DMA_ACCESS_FAIL_INT.">,
      Field<"RX_CH7_DMA_ACCESS_FAIL", 29, 1, ReadWrite, "The interrupt enable bit for CH7_DMA_ACCESS_FAIL_INT.">,
    ], "Interrupt enable bits">,
    Register<"INT_CLR", 0x7c, 32, [
      Field<"CH_TX_END", 0, 1, Write, "Set this bit to clear theCH%s_TX_END_INT interrupt.">,
      Field<"CH_TX_ERR", 4, 1, Write, "Set this bit to clear theCH%s_ERR_INT interrupt.">,
      Field<"CH_TX_THR_EVENT", 8, 1, Write, "Set this bit to clear theCH%s_TX_THR_EVENT_INT interrupt.">,
      Field<"CH_TX_LOOP", 12, 1, Write, "Set this bit to clear theCH%s_TX_LOOP_INT interrupt.">,
      Field<"CH_RX_END", 16, 1, Write, "Set this bit to clear theCH4_RX_END_INT interrupt.">,
      Field<"CH_RX_ERR", 20, 1, Write, "Set this bit to clear theCH4_ERR_INT interrupt.">,
      Field<"CH_RX_THR_EVENT", 24, 1, Write, "Set this bit to clear theCH4_RX_THR_EVENT_INT interrupt.">,
      Field<"TX_CH3_DMA_ACCESS_FAIL", 28, 1, Write, "Set this bit to clear the CH3_DMA_ACCESS_FAIL_INT interrupt.">,
      Field<"RX_CH7_DMA_ACCESS_FAIL", 29, 1, Write, "Set this bit to clear the CH7_DMA_ACCESS_FAIL_INT interrupt.">,
    ], "Interrupt clear bits">,
    RepeatingRegister<"CHCARRIER_DUTY", 4, 0x80, 32, [
      Field<"CARRIER_LOW", 0, 16, ReadWrite, "This register is used to configure carrier wave 's low level clock period for CHANNEL%s.">,
      Field<"CARRIER_HIGH", 16, 16, ReadWrite, "This register is used to configure carrier wave 's high level clock period for CHANNEL%s.">,
    ], "Channel %s duty cycle configuration register">,
    RepeatingRegister<"CH_RX_CARRIER_RM", 4, 0x90, 32, [
      Field<"CARRIER_LOW_THRES", 0, 16, ReadWrite, "The low level period in a carrier modulation mode is (REG_RMT_REG_CARRIER_LOW_THRES_CH%s + 1) for channel %s.">,
      Field<"CARRIER_HIGH_THRES", 16, 16, ReadWrite, "The high level period in a carrier modulation mode is (REG_RMT_REG_CARRIER_HIGH_THRES_CH%s + 1) for channel %s.">,
    ], "Channel %s carrier remove register">,
    RepeatingRegister<"CH_TX_LIM", 4, 0xa0, 32, [
      Field<"TX_LIM", 0, 9, ReadWrite, "This register is used to configure the maximum entries that CHANNEL%s can send out.">,
      Field<"TX_LOOP_NUM", 9, 10, ReadWrite, "This register is used to configure the maximum loop count when tx_conti_mode is valid.">,
      Field<"TX_LOOP_CNT_EN", 19, 1, ReadWrite, "This register is the enabled bit for loop count.">,
      Field<"LOOP_COUNT_RESET", 20, 1, WriteOneToSet, "This register is used to reset the loop count when tx_conti_mode is valid.">,
      Field<"LOOP_STOP_EN", 21, 1, ReadWrite, "This bit is used to enable the loop send stop function after the loop counter counts to loop number for CHANNEL%s.">,
    ], "Channel %s Tx event configuration register">,
    RepeatingRegister<"CH_RX_LIM", 4, 0xb0, 32, [
      Field<"RX_LIM", 0, 9, ReadWrite, "This register is used to configure the maximum entries that CHANNEL%s can receive.">,
    ], "Channel %s Rx event configuration register">,
    Register<"SYS_CONF", 0xc0, 32, [
      Field<"APB_FIFO_MASK", 0, 1, ReadWrite, "1'h1: access memory directly. 1'h0: access memory by FIFO.">,
      Field<"MEM_CLK_FORCE_ON", 1, 1, ReadWrite, "Set this bit to enable the clock for RMT memory.">,
      Field<"MEM_FORCE_PD", 2, 1, ReadWrite, "Set this bit to power down RMT memory.">,
      Field<"MEM_FORCE_PU", 3, 1, ReadWrite, "1: Disable RMT memory light sleep power down function. 0: Power down RMT memory when RMT is in light sleep mode.">,
      Field<"SCLK_DIV_NUM", 4, 8, ReadWrite, "the integral part of the fractional divisor">,
      Field<"SCLK_DIV_A", 12, 6, ReadWrite, "the numerator of the fractional part of the fractional divisor">,
      Field<"SCLK_DIV_B", 18, 6, ReadWrite, "the denominator of the fractional part of the fractional divisor">,
      Field<"SCLK_SEL", 24, 2, ReadWrite, "choose the clock source of rmt_sclk. 1:CLK_80Mhz;2:CLK_8MHz; 2:XTAL">,
      Field<"SCLK_ACTIVE", 26, 1, ReadWrite, "rmt_sclk switch">,
      Field<"CLK_EN", 31, 1, ReadWrite, "RMT register clock gate enable signal. 1: Power up the drive clock of registers. 0: Power down the drive clock of registers">,
    ], "RMT apb configuration register">,
    Register<"TX_SIM", 0xc4, 32, [
      Field<"CH0", 0, 1, ReadWrite, "Set this bit to enable CHANNEL0 to start sending data synchronously with other enabled channels.">,
      Field<"CH1", 1, 1, ReadWrite, "Set this bit to enable CHANNEL1 to start sending data synchronously with other enabled channels.">,
      Field<"CH2", 2, 1, ReadWrite, "Set this bit to enable CHANNEL2 to start sending data synchronously with other enabled channels.">,
      Field<"CH3", 3, 1, ReadWrite, "Set this bit to enable CHANNEL3 to start sending data synchronously with other enabled channels.">,
      Field<"EN", 4, 1, ReadWrite, "This register is used to enable multiple of channels to start sending data synchronously.">,
    ], "RMT TX synchronous register">,
    Register<"REF_CNT_RST", 0xc8, 32, [
      Field<"CH", 0, 1, WriteOneToSet, "This register is used to reset the clock divider of CHANNEL%s.">,
    ], "RMT clock divider reset register">,
    Register<"DATE", 0xcc, 32, [
      Field<"DATE", 0, 28, ReadWrite, "This is the version register.">,
    ], "RMT version register">,
  ];
}

class RMTInstance<string Name, int Base> : PeripheralInstance<Name, Base, RMTPeripheral>;
def RMT : RMTInstance<"RMT", 0x60016000>;

#endif // _PERIPHERALS_RMT_TD
