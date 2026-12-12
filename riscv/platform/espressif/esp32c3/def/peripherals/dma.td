#ifndef _PERIPHERALS_DMA_TD
#define _PERIPHERALS_DMA_TD

include "base.td"

def DMAPeripheral : PeripheralType<"DMA", "DMA (Direct Memory Access) Controller"> {
  let accessWidth = 32;
  let registers = [
    RepeatingRegister<"INT_RAW_CH", 3, 0x0, 32, [
      Field<"IN_DONE", 0, 1, ReadWriteOneToClear, "The raw interrupt bit turns to high level when the last data pointed by one inlink descriptor has been received for Rx channel 0.">,
      Field<"IN_SUC_EOF", 1, 1, ReadWriteOneToClear, "The raw interrupt bit turns to high level when the last data pointed by one inlink descriptor has been received for Rx channel 0. For UHCI0, the raw interrupt bit turns to high level when the last data pointed by one inlink descriptor has been received and no data error is detected for Rx channel 0.">,
      Field<"IN_ERR_EOF", 2, 1, ReadWriteOneToClear, "The raw interrupt bit turns to high level when data error is detected only in the case that the peripheral is UHCI0 for Rx channel 0. For other peripherals, this raw interrupt is reserved.">,
      Field<"OUT_DONE", 3, 1, ReadWriteOneToClear, "The raw interrupt bit turns to high level when the last data pointed by one outlink descriptor has been transmitted to peripherals for Tx channel 0.">,
      Field<"OUT_EOF", 4, 1, ReadWriteOneToClear, "The raw interrupt bit turns to high level when the last data pointed by one outlink descriptor has been read from memory for Tx channel 0.">,
      Field<"IN_DSCR_ERR", 5, 1, ReadWriteOneToClear, "The raw interrupt bit turns to high level when detecting inlink descriptor error, including owner error, the second and third word error of inlink descriptor for Rx channel 0.">,
      Field<"OUT_DSCR_ERR", 6, 1, ReadWriteOneToClear, "The raw interrupt bit turns to high level when detecting outlink descriptor error, including owner error, the second and third word error of outlink descriptor for Tx channel 0.">,
      Field<"IN_DSCR_EMPTY", 7, 1, ReadWriteOneToClear, "The raw interrupt bit turns to high level when Rx buffer pointed by inlink is full and receiving data is not completed, but there is no more inlink for Rx channel 0.">,
      Field<"OUT_TOTAL_EOF", 8, 1, ReadWriteOneToClear, "The raw interrupt bit turns to high level when data corresponding a outlink (includes one link descriptor or few link descriptors) is transmitted out for Tx channel 0.">,
      Field<"INFIFO_OVF", 9, 1, ReadWriteOneToClear, "This raw interrupt bit turns to high level when level 1 fifo of Rx channel 0 is overflow.">,
      Field<"INFIFO_UDF", 10, 1, ReadWriteOneToClear, "This raw interrupt bit turns to high level when level 1 fifo of Rx channel 0 is underflow.">,
      Field<"OUTFIFO_OVF", 11, 1, ReadWriteOneToClear, "This raw interrupt bit turns to high level when level 1 fifo of Tx channel 0 is overflow.">,
      Field<"OUTFIFO_UDF", 12, 1, ReadWriteOneToClear, "This raw interrupt bit turns to high level when level 1 fifo of Tx channel 0 is underflow.">,
    ], "DMA_INT_RAW_CH%s_REG.">,
    Register<"INT_ST_CH0", 0x4, 32, [
      Field<"IN_DONE", 0, 1, Read, "The raw interrupt status bit for the IN_DONE_CH_INT interrupt.">,
      Field<"IN_SUC_EOF", 1, 1, Read, "The raw interrupt status bit for the IN_SUC_EOF_CH_INT interrupt.">,
      Field<"IN_ERR_EOF", 2, 1, Read, "The raw interrupt status bit for the IN_ERR_EOF_CH_INT interrupt.">,
      Field<"OUT_DONE", 3, 1, Read, "The raw interrupt status bit for the OUT_DONE_CH_INT interrupt.">,
      Field<"OUT_EOF", 4, 1, Read, "The raw interrupt status bit for the OUT_EOF_CH_INT interrupt.">,
      Field<"IN_DSCR_ERR", 5, 1, Read, "The raw interrupt status bit for the IN_DSCR_ERR_CH_INT interrupt.">,
      Field<"OUT_DSCR_ERR", 6, 1, Read, "The raw interrupt status bit for the OUT_DSCR_ERR_CH_INT interrupt.">,
      Field<"IN_DSCR_EMPTY", 7, 1, Read, "The raw interrupt status bit for the IN_DSCR_EMPTY_CH_INT interrupt.">,
      Field<"OUT_TOTAL_EOF", 8, 1, Read, "The raw interrupt status bit for the OUT_TOTAL_EOF_CH_INT interrupt.">,
      Field<"INFIFO_OVF", 9, 1, Read, "The raw interrupt status bit for the INFIFO_OVF_L1_CH_INT interrupt.">,
      Field<"INFIFO_UDF", 10, 1, Read, "The raw interrupt status bit for the INFIFO_UDF_L1_CH_INT interrupt.">,
      Field<"OUTFIFO_OVF", 11, 1, Read, "The raw interrupt status bit for the OUTFIFO_OVF_L1_CH_INT interrupt.">,
      Field<"OUTFIFO_UDF", 12, 1, Read, "The raw interrupt status bit for the OUTFIFO_UDF_L1_CH_INT interrupt.">,
    ], "DMA_INT_ST_CH0_REG.">,
    RepeatingRegister<"INT_ENA_CH", 3, 0x8, 32, [
      Field<"IN_DONE", 0, 1, ReadWrite, "The interrupt enable bit for the IN_DONE_CH_INT interrupt.">,
      Field<"IN_SUC_EOF", 1, 1, ReadWrite, "The interrupt enable bit for the IN_SUC_EOF_CH_INT interrupt.">,
      Field<"IN_ERR_EOF", 2, 1, ReadWrite, "The interrupt enable bit for the IN_ERR_EOF_CH_INT interrupt.">,
      Field<"OUT_DONE", 3, 1, ReadWrite, "The interrupt enable bit for the OUT_DONE_CH_INT interrupt.">,
      Field<"OUT_EOF", 4, 1, ReadWrite, "The interrupt enable bit for the OUT_EOF_CH_INT interrupt.">,
      Field<"IN_DSCR_ERR", 5, 1, ReadWrite, "The interrupt enable bit for the IN_DSCR_ERR_CH_INT interrupt.">,
      Field<"OUT_DSCR_ERR", 6, 1, ReadWrite, "The interrupt enable bit for the OUT_DSCR_ERR_CH_INT interrupt.">,
      Field<"IN_DSCR_EMPTY", 7, 1, ReadWrite, "The interrupt enable bit for the IN_DSCR_EMPTY_CH_INT interrupt.">,
      Field<"OUT_TOTAL_EOF", 8, 1, ReadWrite, "The interrupt enable bit for the OUT_TOTAL_EOF_CH_INT interrupt.">,
      Field<"INFIFO_OVF", 9, 1, ReadWrite, "The interrupt enable bit for the INFIFO_OVF_L1_CH_INT interrupt.">,
      Field<"INFIFO_UDF", 10, 1, ReadWrite, "The interrupt enable bit for the INFIFO_UDF_L1_CH_INT interrupt.">,
      Field<"OUTFIFO_OVF", 11, 1, ReadWrite, "The interrupt enable bit for the OUTFIFO_OVF_L1_CH_INT interrupt.">,
      Field<"OUTFIFO_UDF", 12, 1, ReadWrite, "The interrupt enable bit for the OUTFIFO_UDF_L1_CH_INT interrupt.">,
    ], "DMA_INT_ENA_CH%s_REG.">,
    RepeatingRegister<"INT_CLR_CH", 3, 0xc, 32, [
      Field<"IN_DONE", 0, 1, WriteOneToSet, "Set this bit to clear the IN_DONE_CH_INT interrupt.">,
      Field<"IN_SUC_EOF", 1, 1, WriteOneToSet, "Set this bit to clear the IN_SUC_EOF_CH_INT interrupt.">,
      Field<"IN_ERR_EOF", 2, 1, WriteOneToSet, "Set this bit to clear the IN_ERR_EOF_CH_INT interrupt.">,
      Field<"OUT_DONE", 3, 1, WriteOneToSet, "Set this bit to clear the OUT_DONE_CH_INT interrupt.">,
      Field<"OUT_EOF", 4, 1, WriteOneToSet, "Set this bit to clear the OUT_EOF_CH_INT interrupt.">,
      Field<"IN_DSCR_ERR", 5, 1, WriteOneToSet, "Set this bit to clear the IN_DSCR_ERR_CH_INT interrupt.">,
      Field<"OUT_DSCR_ERR", 6, 1, WriteOneToSet, "Set this bit to clear the OUT_DSCR_ERR_CH_INT interrupt.">,
      Field<"IN_DSCR_EMPTY", 7, 1, WriteOneToSet, "Set this bit to clear the IN_DSCR_EMPTY_CH_INT interrupt.">,
      Field<"OUT_TOTAL_EOF", 8, 1, WriteOneToSet, "Set this bit to clear the OUT_TOTAL_EOF_CH_INT interrupt.">,
      Field<"INFIFO_OVF", 9, 1, WriteOneToSet, "Set this bit to clear the INFIFO_OVF_L1_CH_INT interrupt.">,
      Field<"INFIFO_UDF", 10, 1, WriteOneToSet, "Set this bit to clear the INFIFO_UDF_L1_CH_INT interrupt.">,
      Field<"OUTFIFO_OVF", 11, 1, WriteOneToSet, "Set this bit to clear the OUTFIFO_OVF_L1_CH_INT interrupt.">,
      Field<"OUTFIFO_UDF", 12, 1, WriteOneToSet, "Set this bit to clear the OUTFIFO_UDF_L1_CH_INT interrupt.">,
    ], "DMA_INT_CLR_CH%s_REG.">,
    Register<"INT_ST_CH1", 0x14, 32, [
      Field<"IN_DONE", 0, 1, Read, "The raw interrupt status bit for the IN_DONE_CH_INT interrupt.">,
      Field<"IN_SUC_EOF", 1, 1, Read, "The raw interrupt status bit for the IN_SUC_EOF_CH_INT interrupt.">,
      Field<"IN_ERR_EOF", 2, 1, Read, "The raw interrupt status bit for the IN_ERR_EOF_CH_INT interrupt.">,
      Field<"OUT_DONE", 3, 1, Read, "The raw interrupt status bit for the OUT_DONE_CH_INT interrupt.">,
      Field<"OUT_EOF", 4, 1, Read, "The raw interrupt status bit for the OUT_EOF_CH_INT interrupt.">,
      Field<"IN_DSCR_ERR", 5, 1, Read, "The raw interrupt status bit for the IN_DSCR_ERR_CH_INT interrupt.">,
      Field<"OUT_DSCR_ERR", 6, 1, Read, "The raw interrupt status bit for the OUT_DSCR_ERR_CH_INT interrupt.">,
      Field<"IN_DSCR_EMPTY", 7, 1, Read, "The raw interrupt status bit for the IN_DSCR_EMPTY_CH_INT interrupt.">,
      Field<"OUT_TOTAL_EOF", 8, 1, Read, "The raw interrupt status bit for the OUT_TOTAL_EOF_CH_INT interrupt.">,
      Field<"INFIFO_OVF", 9, 1, Read, "The raw interrupt status bit for the INFIFO_OVF_L1_CH_INT interrupt.">,
      Field<"INFIFO_UDF", 10, 1, Read, "The raw interrupt status bit for the INFIFO_UDF_L1_CH_INT interrupt.">,
      Field<"OUTFIFO_OVF", 11, 1, Read, "The raw interrupt status bit for the OUTFIFO_OVF_L1_CH_INT interrupt.">,
      Field<"OUTFIFO_UDF", 12, 1, Read, "The raw interrupt status bit for the OUTFIFO_UDF_L1_CH_INT interrupt.">,
    ], "DMA_INT_ST_CH1_REG.">,
    Register<"INT_ST_CH2", 0x24, 32, [
      Field<"IN_DONE", 0, 1, Read, "The raw interrupt status bit for the IN_DONE_CH_INT interrupt.">,
      Field<"IN_SUC_EOF", 1, 1, Read, "The raw interrupt status bit for the IN_SUC_EOF_CH_INT interrupt.">,
      Field<"IN_ERR_EOF", 2, 1, Read, "The raw interrupt status bit for the IN_ERR_EOF_CH_INT interrupt.">,
      Field<"OUT_DONE", 3, 1, Read, "The raw interrupt status bit for the OUT_DONE_CH_INT interrupt.">,
      Field<"OUT_EOF", 4, 1, Read, "The raw interrupt status bit for the OUT_EOF_CH_INT interrupt.">,
      Field<"IN_DSCR_ERR", 5, 1, Read, "The raw interrupt status bit for the IN_DSCR_ERR_CH_INT interrupt.">,
      Field<"OUT_DSCR_ERR", 6, 1, Read, "The raw interrupt status bit for the OUT_DSCR_ERR_CH_INT interrupt.">,
      Field<"IN_DSCR_EMPTY", 7, 1, Read, "The raw interrupt status bit for the IN_DSCR_EMPTY_CH_INT interrupt.">,
      Field<"OUT_TOTAL_EOF", 8, 1, Read, "The raw interrupt status bit for the OUT_TOTAL_EOF_CH_INT interrupt.">,
      Field<"INFIFO_OVF", 9, 1, Read, "The raw interrupt status bit for the INFIFO_OVF_L1_CH_INT interrupt.">,
      Field<"INFIFO_UDF", 10, 1, Read, "The raw interrupt status bit for the INFIFO_UDF_L1_CH_INT interrupt.">,
      Field<"OUTFIFO_OVF", 11, 1, Read, "The raw interrupt status bit for the OUTFIFO_OVF_L1_CH_INT interrupt.">,
      Field<"OUTFIFO_UDF", 12, 1, Read, "The raw interrupt status bit for the OUTFIFO_UDF_L1_CH_INT interrupt.">,
    ], "DMA_INT_ST_CH2_REG.">,
    Register<"AHB_TEST", 0x40, 32, [
      Field<"AHB_TESTMODE", 0, 3, ReadWrite, "reserved">,
      Field<"AHB_TESTADDR", 4, 2, ReadWrite, "reserved">,
    ], "DMA_AHB_TEST_REG.">,
    Register<"MISC_CONF", 0x44, 32, [
      Field<"AHBM_RST_INTER", 0, 1, ReadWrite, "Set this bit, then clear this bit to reset the internal ahb FSM.">,
      Field<"ARB_PRI_DIS", 2, 1, ReadWrite, "Set this bit to disable priority arbitration function.">,
      Field<"CLK_EN", 3, 1, ReadWrite, "reg_clk_en">,
    ], "DMA_MISC_CONF_REG.">,
    Register<"DATE", 0x48, 32, [
      Field<"DATE", 0, 32, ReadWrite, "register version.">,
    ], "DMA_DATE_REG.">,
    RepeatingRegister<"IN_CONF0_CH", 3, 0x70, 32, [
      Field<"IN_RST", 0, 1, ReadWrite, "This bit is used to reset DMA channel 0 Rx FSM and Rx FIFO pointer.">,
      Field<"IN_LOOP_TEST", 1, 1, ReadWrite, "reserved">,
      Field<"INDSCR_BURST_EN", 2, 1, ReadWrite, "Set this bit to 1 to enable INCR burst transfer for Rx channel 0 reading link descriptor when accessing internal SRAM.">,
      Field<"IN_DATA_BURST_EN", 3, 1, ReadWrite, "Set this bit to 1 to enable INCR burst transfer for Rx channel 0 receiving data when accessing internal SRAM.">,
      Field<"MEM_TRANS_EN", 4, 1, ReadWrite, "Set this bit 1 to enable automatic transmitting data from memory to memory via DMA.">,
    ], "DMA_IN_CONF%s_CH%s_REG.">,
    Register<"IN_CONF1_CH0", 0x74, 32, [
      Field<"IN_CHECK_OWNER", 12, 1, ReadWrite, "Set this bit to enable checking the owner attribute of the link descriptor.">,
    ], "DMA_IN_CONF1_CH0_REG.">,
    Register<"INFIFO_STATUS_CH0", 0x78, 32, [
      Field<"INFIFO_FULL", 0, 1, Read, "L1 Rx FIFO full signal for Rx channel 0.">,
      Field<"INFIFO_EMPTY", 1, 1, Read, "L1 Rx FIFO empty signal for Rx channel 0.">,
      Field<"INFIFO_CNT", 2, 6, Read, "The register stores the byte number of the data in L1 Rx FIFO for Rx channel 0.">,
      Field<"IN_REMAIN_UNDER_1B", 23, 1, Read, "reserved">,
      Field<"IN_REMAIN_UNDER_2B", 24, 1, Read, "reserved">,
      Field<"IN_REMAIN_UNDER_3B", 25, 1, Read, "reserved">,
      Field<"IN_REMAIN_UNDER_4B", 26, 1, Read, "reserved">,
      Field<"IN_BUF_HUNGRY", 27, 1, Read, "reserved">,
    ], "DMA_INFIFO_STATUS_CH0_REG.">,
    Register<"IN_POP_CH0", 0x7c, 32, [
      Field<"INFIFO_RDATA", 0, 12, Read, "This register stores the data popping from DMA FIFO.">,
      Field<"INFIFO_POP", 12, 1, ReadWriteOneToSet, "Set this bit to pop data from DMA FIFO.">,
    ], "DMA_IN_POP_CH0_REG.">,
    RepeatingRegister<"IN_LINK_CH", 3, 0x80, 32, [
      Field<"INLINK_ADDR", 0, 20, ReadWrite, "This register stores the 20 least significant bits of the first inlink descriptor's address.">,
      Field<"INLINK_AUTO_RET", 20, 1, ReadWrite, "Set this bit to return to current inlink descriptor's address, when there are some errors in current receiving data.">,
      Field<"INLINK_STOP", 21, 1, ReadWriteOneToSet, "Set this bit to stop dealing with the inlink descriptors.">,
      Field<"INLINK_START", 22, 1, ReadWriteOneToSet, "Set this bit to start dealing with the inlink descriptors.">,
      Field<"INLINK_RESTART", 23, 1, ReadWriteOneToSet, "Set this bit to mount a new inlink descriptor.">,
      Field<"INLINK_PARK", 24, 1, Read, "1: the inlink descriptor's FSM is in idle state. 0: the inlink descriptor's FSM is working.">,
    ], "DMA_IN_LINK_CH%s_REG.">,
    Register<"IN_STATE_CH0", 0x84, 32, [
      Field<"INLINK_DSCR_ADDR", 0, 18, Read, "This register stores the current inlink descriptor's address.">,
      Field<"IN_DSCR_STATE", 18, 2, Read, "reserved">,
      Field<"IN_STATE", 20, 3, Read, "reserved">,
    ], "DMA_IN_STATE_CH0_REG.">,
    Register<"IN_SUC_EOF_DES_ADDR_CH0", 0x88, 32, [
      Field<"IN_SUC_EOF_DES_ADDR", 0, 32, Read, "This register stores the address of the inlink descriptor when the EOF bit in this descriptor is 1.">,
    ], "DMA_IN_SUC_EOF_DES_ADDR_CH0_REG.">,
    Register<"IN_ERR_EOF_DES_ADDR_CH0", 0x8c, 32, [
      Field<"IN_ERR_EOF_DES_ADDR", 0, 32, Read, "This register stores the address of the inlink descriptor when there are some errors in current receiving data. Only used when peripheral is UHCI0.">,
    ], "DMA_IN_ERR_EOF_DES_ADDR_CH0_REG.">,
    Register<"IN_DSCR_CH0", 0x90, 32, [
      Field<"INLINK_DSCR", 0, 32, Read, "The address of the current inlink descriptor x.">,
    ], "DMA_IN_DSCR_CH0_REG.">,
    RepeatingRegister<"IN_DSCR_BF0_CH", 3, 0x94, 32, [
      Field<"INLINK_DSCR_BF0", 0, 32, Read, "The address of the last inlink descriptor x-1.">,
    ], "DMA_IN_DSCR_BF%s_CH%s_REG.">,
    Register<"IN_DSCR_BF1_CH0", 0x98, 32, [
      Field<"INLINK_DSCR_BF1", 0, 32, Read, "The address of the second-to-last inlink descriptor x-2.">,
    ], "DMA_IN_DSCR_BF1_CH0_REG.">,
    RepeatingRegister<"IN_PRI_CH", 3, 0x9c, 32, [
      Field<"RX_PRI", 0, 4, ReadWrite, "The priority of Rx channel 0. The larger of the value, the higher of the priority.">,
    ], "DMA_IN_PRI_CH%s_REG.">,
    RepeatingRegister<"IN_PERI_SEL_CH", 3, 0xa0, 32, [
      Field<"PERI_IN_SEL", 0, 6, ReadWrite, "This register is used to select peripheral for Rx channel 0. 0:SPI2. 1: reserved. 2: UHCI0. 3: I2S0. 4: reserved. 5: reserved. 6: AES. 7: SHA. 8: ADC_DAC.">,
    ], "DMA_IN_PERI_SEL_CH%s_REG.">,
    RepeatingRegister<"OUT_CONF0_CH", 3, 0xd0, 32, [
      Field<"OUT_RST", 0, 1, ReadWrite, "This bit is used to reset DMA channel 0 Tx FSM and Tx FIFO pointer.">,
      Field<"OUT_LOOP_TEST", 1, 1, ReadWrite, "reserved">,
      Field<"OUT_AUTO_WRBACK", 2, 1, ReadWrite, "Set this bit to enable automatic outlink-writeback when all the data in tx buffer has been transmitted.">,
      Field<"OUT_EOF_MODE", 3, 1, ReadWrite, "EOF flag generation mode when transmitting data. 1: EOF flag for Tx channel 0 is generated when data need to transmit has been popped from FIFO in DMA">,
      Field<"OUTDSCR_BURST_EN", 4, 1, ReadWrite, "Set this bit to 1 to enable INCR burst transfer for Tx channel 0 reading link descriptor when accessing internal SRAM.">,
      Field<"OUT_DATA_BURST_EN", 5, 1, ReadWrite, "Set this bit to 1 to enable INCR burst transfer for Tx channel 0 transmitting data when accessing internal SRAM.">,
    ], "DMA_OUT_CONF%s_CH%s_REG.">,
    RepeatingRegister<"OUT_CONF1_CH", 3, 0xd4, 32, [
      Field<"OUT_CHECK_OWNER", 12, 1, ReadWrite, "Set this bit to enable checking the owner attribute of the link descriptor.">,
    ], "DMA_OUT_CONF1_CH%s_REG.">,
    Register<"OUTFIFO_STATUS_CH0", 0xd8, 32, [
      Field<"OUTFIFO_FULL", 0, 1, Read, "L1 Tx FIFO full signal for Tx channel 0.">,
      Field<"OUTFIFO_EMPTY", 1, 1, Read, "L1 Tx FIFO empty signal for Tx channel 0.">,
      Field<"OUTFIFO_CNT", 2, 6, Read, "The register stores the byte number of the data in L1 Tx FIFO for Tx channel 0.">,
      Field<"OUT_REMAIN_UNDER_1B", 23, 1, Read, "reserved">,
      Field<"OUT_REMAIN_UNDER_2B", 24, 1, Read, "reserved">,
      Field<"OUT_REMAIN_UNDER_3B", 25, 1, Read, "reserved">,
      Field<"OUT_REMAIN_UNDER_4B", 26, 1, Read, "reserved">,
    ], "DMA_OUTFIFO_STATUS_CH0_REG.">,
    Register<"OUT_PUSH_CH0", 0xdc, 32, [
      Field<"OUTFIFO_WDATA", 0, 9, ReadWrite, "This register stores the data that need to be pushed into DMA FIFO.">,
      Field<"OUTFIFO_PUSH", 9, 1, ReadWriteOneToSet, "Set this bit to push data into DMA FIFO.">,
    ], "DMA_OUT_PUSH_CH0_REG.">,
    RepeatingRegister<"OUT_LINK_CH", 3, 0xe0, 32, [
      Field<"OUTLINK_ADDR", 0, 20, ReadWrite, "This register stores the 20 least significant bits of the first outlink descriptor's address.">,
      Field<"OUTLINK_STOP", 20, 1, ReadWriteOneToSet, "Set this bit to stop dealing with the outlink descriptors.">,
      Field<"OUTLINK_START", 21, 1, ReadWriteOneToSet, "Set this bit to start dealing with the outlink descriptors.">,
      Field<"OUTLINK_RESTART", 22, 1, ReadWriteOneToSet, "Set this bit to restart a new outlink from the last address.">,
      Field<"OUTLINK_PARK", 23, 1, Read, "1: the outlink descriptor's FSM is in idle state. 0: the outlink descriptor's FSM is working.">,
    ], "DMA_OUT_LINK_CH%s_REG.">,
    Register<"OUT_STATE_CH0", 0xe4, 32, [
      Field<"OUTLINK_DSCR_ADDR", 0, 18, Read, "This register stores the current outlink descriptor's address.">,
      Field<"OUT_DSCR_STATE", 18, 2, Read, "reserved">,
      Field<"OUT_STATE", 20, 3, Read, "reserved">,
    ], "DMA_OUT_STATE_CH0_REG.">,
    RepeatingRegister<"OUT_EOF_DES_ADDR_CH", 3, 0xe8, 32, [
      Field<"OUT_EOF_DES_ADDR", 0, 32, Read, "This register stores the address of the outlink descriptor when the EOF bit in this descriptor is 1.">,
    ], "DMA_OUT_EOF_DES_ADDR_CH%s_REG.">,
    Register<"OUT_EOF_BFR_DES_ADDR_CH0", 0xec, 32, [
      Field<"OUT_EOF_BFR_DES_ADDR", 0, 32, Read, "This register stores the address of the outlink descriptor before the last outlink descriptor.">,
    ], "DMA_OUT_EOF_BFR_DES_ADDR_CH0_REG.">,
    Register<"OUT_DSCR_CH0", 0xf0, 32, [
      Field<"OUTLINK_DSCR", 0, 32, Read, "The address of the current outlink descriptor y.">,
    ], "DMA_OUT_DSCR_CH0_REG.">,
    Register<"OUT_DSCR_BF0_CH0", 0xf4, 32, [
      Field<"OUTLINK_DSCR_BF0", 0, 32, Read, "The address of the last outlink descriptor y-1.">,
    ], "DMA_OUT_DSCR_BF0_CH0_REG.">,
    Register<"OUT_DSCR_BF1_CH0", 0xf8, 32, [
      Field<"OUTLINK_DSCR_BF1", 0, 32, Read, "The address of the second-to-last inlink descriptor x-2.">,
    ], "DMA_OUT_DSCR_BF1_CH0_REG.">,
    RepeatingRegister<"OUT_PRI_CH", 3, 0xfc, 32, [
      Field<"TX_PRI", 0, 4, ReadWrite, "The priority of Tx channel 0. The larger of the value, the higher of the priority.">,
    ], "DMA_OUT_PRI_CH%s_REG.">,
    RepeatingRegister<"OUT_PERI_SEL_CH", 3, 0x100, 32, [
      Field<"PERI_OUT_SEL", 0, 6, ReadWrite, "This register is used to select peripheral for Tx channel 0. 0:SPI2. 1: reserved. 2: UHCI0. 3: I2S0. 4: reserved. 5: reserved. 6: AES. 7: SHA. 8: ADC_DAC.">,
    ], "DMA_OUT_PERI_SEL_CH%s_REG.">,
    Register<"IN_CONF1_CH1", 0x134, 32, [
      Field<"IN_CHECK_OWNER", 12, 1, ReadWrite, "Set this bit to enable checking the owner attribute of the link descriptor.">,
    ], "DMA_IN_CONF1_CH1_REG.">,
    Register<"INFIFO_STATUS_CH1", 0x138, 32, [
      Field<"INFIFO_FULL", 0, 1, Read, "L1 Rx FIFO full signal for Rx channel 1.">,
      Field<"INFIFO_EMPTY", 1, 1, Read, "L1 Rx FIFO empty signal for Rx channel 1.">,
      Field<"INFIFO_CNT", 2, 6, Read, "The register stores the byte number of the data in L1 Rx FIFO for Rx channel 1.">,
      Field<"IN_REMAIN_UNDER_1B", 23, 1, Read, "reserved">,
      Field<"IN_REMAIN_UNDER_2B", 24, 1, Read, "reserved">,
      Field<"IN_REMAIN_UNDER_3B", 25, 1, Read, "reserved">,
      Field<"IN_REMAIN_UNDER_4B", 26, 1, Read, "reserved">,
      Field<"IN_BUF_HUNGRY", 27, 1, Read, "reserved">,
    ], "DMA_INFIFO_STATUS_CH1_REG.">,
    Register<"IN_POP_CH1", 0x13c, 32, [
      Field<"INFIFO_RDATA", 0, 12, Read, "This register stores the data popping from DMA FIFO.">,
      Field<"INFIFO_POP", 12, 1, ReadWriteOneToSet, "Set this bit to pop data from DMA FIFO.">,
    ], "DMA_IN_POP_CH1_REG.">,
    Register<"IN_STATE_CH1", 0x144, 32, [
      Field<"INLINK_DSCR_ADDR", 0, 18, Read, "This register stores the current inlink descriptor's address.">,
      Field<"IN_DSCR_STATE", 18, 2, Read, "reserved">,
      Field<"IN_STATE", 20, 3, Read, "reserved">,
    ], "DMA_IN_STATE_CH1_REG.">,
    Register<"IN_SUC_EOF_DES_ADDR_CH1", 0x148, 32, [
      Field<"IN_SUC_EOF_DES_ADDR", 0, 32, Read, "This register stores the address of the inlink descriptor when the EOF bit in this descriptor is 1.">,
    ], "DMA_IN_SUC_EOF_DES_ADDR_CH1_REG.">,
    Register<"IN_ERR_EOF_DES_ADDR_CH1", 0x14c, 32, [
      Field<"IN_ERR_EOF_DES_ADDR", 0, 32, Read, "This register stores the address of the inlink descriptor when there are some errors in current receiving data. Only used when peripheral is UHCI0.">,
    ], "DMA_IN_ERR_EOF_DES_ADDR_CH1_REG.">,
    Register<"IN_DSCR_CH1", 0x150, 32, [
      Field<"INLINK_DSCR", 0, 32, Read, "The address of the current inlink descriptor x.">,
    ], "DMA_IN_DSCR_CH1_REG.">,
    Register<"IN_DSCR_BF1_CH1", 0x158, 32, [
      Field<"INLINK_DSCR_BF1", 0, 32, Read, "The address of the second-to-last inlink descriptor x-2.">,
    ], "DMA_IN_DSCR_BF1_CH1_REG.">,
    Register<"OUTFIFO_STATUS_CH1", 0x198, 32, [
      Field<"OUTFIFO_FULL", 0, 1, Read, "L1 Tx FIFO full signal for Tx channel 1.">,
      Field<"OUTFIFO_EMPTY", 1, 1, Read, "L1 Tx FIFO empty signal for Tx channel 1.">,
      Field<"OUTFIFO_CNT", 2, 6, Read, "The register stores the byte number of the data in L1 Tx FIFO for Tx channel 1.">,
      Field<"OUT_REMAIN_UNDER_1B", 23, 1, Read, "reserved">,
      Field<"OUT_REMAIN_UNDER_2B", 24, 1, Read, "reserved">,
      Field<"OUT_REMAIN_UNDER_3B", 25, 1, Read, "reserved">,
      Field<"OUT_REMAIN_UNDER_4B", 26, 1, Read, "reserved">,
    ], "DMA_OUTFIFO_STATUS_CH1_REG.">,
    Register<"OUT_PUSH_CH1", 0x19c, 32, [
      Field<"OUTFIFO_WDATA", 0, 9, ReadWrite, "This register stores the data that need to be pushed into DMA FIFO.">,
      Field<"OUTFIFO_PUSH", 9, 1, ReadWriteOneToSet, "Set this bit to push data into DMA FIFO.">,
    ], "DMA_OUT_PUSH_CH1_REG.">,
    Register<"OUT_STATE_CH1", 0x1a4, 32, [
      Field<"OUTLINK_DSCR_ADDR", 0, 18, Read, "This register stores the current outlink descriptor's address.">,
      Field<"OUT_DSCR_STATE", 18, 2, Read, "reserved">,
      Field<"OUT_STATE", 20, 3, Read, "reserved">,
    ], "DMA_OUT_STATE_CH1_REG.">,
    Register<"OUT_EOF_BFR_DES_ADDR_CH1", 0x1ac, 32, [
      Field<"OUT_EOF_BFR_DES_ADDR", 0, 32, Read, "This register stores the address of the outlink descriptor before the last outlink descriptor.">,
    ], "DMA_OUT_EOF_BFR_DES_ADDR_CH1_REG.">,
    Register<"OUT_DSCR_CH1", 0x1b0, 32, [
      Field<"OUTLINK_DSCR", 0, 32, Read, "The address of the current outlink descriptor y.">,
    ], "DMA_OUT_DSCR_CH1_REG.">,
    Register<"OUT_DSCR_BF0_CH1", 0x1b4, 32, [
      Field<"OUTLINK_DSCR_BF0", 0, 32, Read, "The address of the last outlink descriptor y-1.">,
    ], "DMA_OUT_DSCR_BF0_CH1_REG.">,
    Register<"OUT_DSCR_BF1_CH1", 0x1b8, 32, [
      Field<"OUTLINK_DSCR_BF1", 0, 32, Read, "The address of the second-to-last inlink descriptor x-2.">,
    ], "DMA_OUT_DSCR_BF1_CH1_REG.">,
    Register<"IN_CONF1_CH2", 0x1f4, 32, [
      Field<"IN_CHECK_OWNER", 12, 1, ReadWrite, "Set this bit to enable checking the owner attribute of the link descriptor.">,
    ], "DMA_IN_CONF1_CH2_REG.">,
    Register<"INFIFO_STATUS_CH2", 0x1f8, 32, [
      Field<"INFIFO_FULL", 0, 1, Read, "L1 Rx FIFO full signal for Rx channel 2.">,
      Field<"INFIFO_EMPTY", 1, 1, Read, "L1 Rx FIFO empty signal for Rx channel 2.">,
      Field<"INFIFO_CNT", 2, 6, Read, "The register stores the byte number of the data in L1 Rx FIFO for Rx channel 2.">,
      Field<"IN_REMAIN_UNDER_1B", 23, 1, Read, "reserved">,
      Field<"IN_REMAIN_UNDER_2B", 24, 1, Read, "reserved">,
      Field<"IN_REMAIN_UNDER_3B", 25, 1, Read, "reserved">,
      Field<"IN_REMAIN_UNDER_4B", 26, 1, Read, "reserved">,
      Field<"IN_BUF_HUNGRY", 27, 1, Read, "reserved">,
    ], "DMA_INFIFO_STATUS_CH2_REG.">,
    Register<"IN_POP_CH2", 0x1fc, 32, [
      Field<"INFIFO_RDATA", 0, 12, Read, "This register stores the data popping from DMA FIFO.">,
      Field<"INFIFO_POP", 12, 1, ReadWriteOneToSet, "Set this bit to pop data from DMA FIFO.">,
    ], "DMA_IN_POP_CH2_REG.">,
    Register<"IN_STATE_CH2", 0x204, 32, [
      Field<"INLINK_DSCR_ADDR", 0, 18, Read, "This register stores the current inlink descriptor's address.">,
      Field<"IN_DSCR_STATE", 18, 2, Read, "reserved">,
      Field<"IN_STATE", 20, 3, Read, "reserved">,
    ], "DMA_IN_STATE_CH2_REG.">,
    Register<"IN_SUC_EOF_DES_ADDR_CH2", 0x208, 32, [
      Field<"IN_SUC_EOF_DES_ADDR", 0, 32, Read, "This register stores the address of the inlink descriptor when the EOF bit in this descriptor is 1.">,
    ], "DMA_IN_SUC_EOF_DES_ADDR_CH2_REG.">,
    Register<"IN_ERR_EOF_DES_ADDR_CH2", 0x20c, 32, [
      Field<"IN_ERR_EOF_DES_ADDR", 0, 32, Read, "This register stores the address of the inlink descriptor when there are some errors in current receiving data. Only used when peripheral is UHCI0.">,
    ], "DMA_IN_ERR_EOF_DES_ADDR_CH2_REG.">,
    Register<"IN_DSCR_CH2", 0x210, 32, [
      Field<"INLINK_DSCR", 0, 32, Read, "The address of the current inlink descriptor x.">,
    ], "DMA_IN_DSCR_CH2_REG.">,
    Register<"IN_DSCR_BF1_CH2", 0x218, 32, [
      Field<"INLINK_DSCR_BF1", 0, 32, Read, "The address of the second-to-last inlink descriptor x-2.">,
    ], "DMA_IN_DSCR_BF1_CH2_REG.">,
    Register<"OUTFIFO_STATUS_CH2", 0x258, 32, [
      Field<"OUTFIFO_FULL", 0, 1, Read, "L1 Tx FIFO full signal for Tx channel 2.">,
      Field<"OUTFIFO_EMPTY", 1, 1, Read, "L1 Tx FIFO empty signal for Tx channel 2.">,
      Field<"OUTFIFO_CNT", 2, 6, Read, "The register stores the byte number of the data in L1 Tx FIFO for Tx channel 2.">,
      Field<"OUT_REMAIN_UNDER_1B", 23, 1, Read, "reserved">,
      Field<"OUT_REMAIN_UNDER_2B", 24, 1, Read, "reserved">,
      Field<"OUT_REMAIN_UNDER_3B", 25, 1, Read, "reserved">,
      Field<"OUT_REMAIN_UNDER_4B", 26, 1, Read, "reserved">,
    ], "DMA_OUTFIFO_STATUS_CH2_REG.">,
    Register<"OUT_PUSH_CH2", 0x25c, 32, [
      Field<"OUTFIFO_WDATA", 0, 9, ReadWrite, "This register stores the data that need to be pushed into DMA FIFO.">,
      Field<"OUTFIFO_PUSH", 9, 1, ReadWriteOneToSet, "Set this bit to push data into DMA FIFO.">,
    ], "DMA_OUT_PUSH_CH2_REG.">,
    Register<"OUT_STATE_CH2", 0x264, 32, [
      Field<"OUTLINK_DSCR_ADDR", 0, 18, Read, "This register stores the current outlink descriptor's address.">,
      Field<"OUT_DSCR_STATE", 18, 2, Read, "reserved">,
      Field<"OUT_STATE", 20, 3, Read, "reserved">,
    ], "DMA_OUT_STATE_CH2_REG.">,
    Register<"OUT_EOF_BFR_DES_ADDR_CH2", 0x26c, 32, [
      Field<"OUT_EOF_BFR_DES_ADDR", 0, 32, Read, "This register stores the address of the outlink descriptor before the last outlink descriptor.">,
    ], "DMA_OUT_EOF_BFR_DES_ADDR_CH2_REG.">,
    Register<"OUT_DSCR_CH2", 0x270, 32, [
      Field<"OUTLINK_DSCR", 0, 32, Read, "The address of the current outlink descriptor y.">,
    ], "DMA_OUT_DSCR_CH2_REG.">,
    Register<"OUT_DSCR_BF0_CH2", 0x274, 32, [
      Field<"OUTLINK_DSCR_BF0", 0, 32, Read, "The address of the last outlink descriptor y-1.">,
    ], "DMA_OUT_DSCR_BF0_CH2_REG.">,
    Register<"OUT_DSCR_BF1_CH2", 0x278, 32, [
      Field<"OUTLINK_DSCR_BF1", 0, 32, Read, "The address of the second-to-last inlink descriptor x-2.">,
    ], "DMA_OUT_DSCR_BF1_CH2_REG.">,
  ];
}

class DMAInstance<string Name, int Base> : PeripheralInstance<Name, Base, DMAPeripheral>;
def DMA : DMAInstance<"DMA", 0x6003f000>;

#endif // _PERIPHERALS_DMA_TD
