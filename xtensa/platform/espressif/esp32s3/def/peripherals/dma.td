#ifndef _PERIPHERALS_DMA_TD
#define _PERIPHERALS_DMA_TD

include "base.td"

def DMAPeripheral : PeripheralType<"DMA", "DMA (Direct Memory Access) Controller"> {
  let accessWidth = 32;
  let registers = [
    RepeatingRegister<"IN_CONF0_CH", 5, 0x0, 32, [
      Field<"IN_RST", 0, 1, ReadWrite, "This bit is used to reset DMA channel 0 Rx FSM and Rx FIFO pointer.">,
      Field<"IN_LOOP_TEST", 1, 1, ReadWrite, "reserved">,
      Field<"INDSCR_BURST_EN", 2, 1, ReadWrite, "Set this bit to 1 to enable INCR burst transfer for Rx channel 0 reading link descriptor when accessing internal SRAM.">,
      Field<"IN_DATA_BURST_EN", 3, 1, ReadWrite, "Set this bit to 1 to enable INCR burst transfer for Rx channel 0 receiving data when accessing internal SRAM.">,
      Field<"MEM_TRANS_EN", 4, 1, ReadWrite, "Set this bit 1 to enable automatic transmitting data from memory to memory via DMA.">,
    ], "Configure 0 register of Rx channel 0">,
    RepeatingRegister<"IN_CONF1_CH", 5, 0x4, 32, [
      Field<"DMA_INFIFO_FULL_THRS", 0, 12, ReadWrite, "This register is used to generate the INFIFO_FULL_WM_INT interrupt when Rx channel 0 received byte number in Rx FIFO is up to the value of the register.">,
      Field<"IN_CHECK_OWNER", 12, 1, ReadWrite, "Set this bit to enable checking the owner attribute of the link descriptor.">,
      Field<"IN_EXT_MEM_BK_SIZE", 13, 2, ReadWrite, "Block size of Rx channel 0 when DMA access external SRAM. 0: 16 bytes 1: 32 bytes 2/3:reserved">,
    ], "Configure 1 register of Rx channel 0">,
    RepeatingRegister<"IN_INT_RAW_CH", 5, 0x8, 32, [
      Field<"IN_DONE", 0, 1, ReadWriteOneToClear, "The raw interrupt bit turns to high level when the last data pointed by one inlink descriptor has been received for Rx channel 0.">,
      Field<"IN_SUC_EOF", 1, 1, ReadWriteOneToClear, "The raw interrupt bit turns to high level when the last data pointed by one inlink descriptor has been received for Rx channel 0. For UHCI0, the raw interrupt bit turns to high level when the last data pointed by one inlink descriptor has been received and no data error is detected for Rx channel 0.">,
      Field<"IN_ERR_EOF", 2, 1, ReadWriteOneToClear, "The raw interrupt bit turns to high level when data error is detected only in the case that the peripheral is UHCI0 for Rx channel 0. For other peripherals, this raw interrupt is reserved.">,
      Field<"IN_DSCR_ERR", 3, 1, ReadWriteOneToClear, "The raw interrupt bit turns to high level when detecting inlink descriptor error, including owner error, the second and third word error of inlink descriptor for Rx channel 0.">,
      Field<"IN_DSCR_EMPTY", 4, 1, ReadWriteOneToClear, "The raw interrupt bit turns to high level when Rx buffer pointed by inlink is full and receiving data is not completed, but there is no more inlink for Rx channel 0.">,
      Field<"INFIFO_FULL_WM", 5, 1, ReadWriteOneToClear, "The raw interrupt bit turns to high level when received data byte number is up to threshold configured by REG_DMA_INFIFO_FULL_THRS_CH0 in Rx FIFO of channel 0.">,
      Field<"INFIFO_OVF_L1", 6, 1, ReadWriteOneToClear, "This raw interrupt bit turns to high level when level 1 fifo of Rx channel 0 is overflow.">,
      Field<"INFIFO_UDF_L1", 7, 1, ReadWriteOneToClear, "This raw interrupt bit turns to high level when level 1 fifo of Rx channel 0 is underflow.">,
      Field<"INFIFO_OVF_L3", 8, 1, ReadWriteOneToClear, "This raw interrupt bit turns to high level when level 3 fifo of Rx channel 0 is overflow.">,
      Field<"INFIFO_UDF_L3", 9, 1, ReadWriteOneToClear, "This raw interrupt bit turns to high level when level 3 fifo of Rx channel 0 is underflow.">,
    ], "Raw status interrupt of Rx channel 0">,
    RepeatingRegister<"IN_INT_ST_CH", 5, 0xc, 32, [
      Field<"IN_DONE", 0, 1, Read, "The raw interrupt status bit for the IN_DONE_CH_INT interrupt.">,
      Field<"IN_SUC_EOF", 1, 1, Read, "The raw interrupt status bit for the IN_SUC_EOF_CH_INT interrupt.">,
      Field<"IN_ERR_EOF", 2, 1, Read, "The raw interrupt status bit for the IN_ERR_EOF_CH_INT interrupt.">,
      Field<"IN_DSCR_ERR", 3, 1, Read, "The raw interrupt status bit for the IN_DSCR_ERR_CH_INT interrupt.">,
      Field<"IN_DSCR_EMPTY", 4, 1, Read, "The raw interrupt status bit for the IN_DSCR_EMPTY_CH_INT interrupt.">,
      Field<"INFIFO_FULL_WM", 5, 1, Read, "The raw interrupt status bit for the INFIFO_FULL_WM_CH_INT interrupt.">,
      Field<"INFIFO_OVF_L1", 6, 1, Read, "The raw interrupt status bit for the INFIFO_OVF_L1_CH_INT interrupt.">,
      Field<"INFIFO_UDF_L1", 7, 1, Read, "The raw interrupt status bit for the INFIFO_UDF_L1_CH_INT interrupt.">,
      Field<"INFIFO_OVF_L3", 8, 1, Read, "The raw interrupt status bit for the INFIFO_OVF_L3_CH_INT interrupt.">,
      Field<"INFIFO_UDF_L3", 9, 1, Read, "The raw interrupt status bit for the INFIFO_UDF_L3_CH_INT interrupt.">,
    ], "Masked interrupt of Rx channel 0">,
    RepeatingRegister<"IN_INT_ENA_CH", 5, 0x10, 32, [
      Field<"IN_DONE", 0, 1, ReadWrite, "The interrupt enable bit for the IN_DONE_CH_INT interrupt.">,
      Field<"IN_SUC_EOF", 1, 1, ReadWrite, "The interrupt enable bit for the IN_SUC_EOF_CH_INT interrupt.">,
      Field<"IN_ERR_EOF", 2, 1, ReadWrite, "The interrupt enable bit for the IN_ERR_EOF_CH_INT interrupt.">,
      Field<"IN_DSCR_ERR", 3, 1, ReadWrite, "The interrupt enable bit for the IN_DSCR_ERR_CH_INT interrupt.">,
      Field<"IN_DSCR_EMPTY", 4, 1, ReadWrite, "The interrupt enable bit for the IN_DSCR_EMPTY_CH_INT interrupt.">,
      Field<"INFIFO_FULL_WM", 5, 1, ReadWrite, "The interrupt enable bit for the INFIFO_FULL_WM_CH_INT interrupt.">,
      Field<"INFIFO_OVF_L1", 6, 1, ReadWrite, "The interrupt enable bit for the INFIFO_OVF_L1_CH_INT interrupt.">,
      Field<"INFIFO_UDF_L1", 7, 1, ReadWrite, "The interrupt enable bit for the INFIFO_UDF_L1_CH_INT interrupt.">,
      Field<"INFIFO_OVF_L3", 8, 1, ReadWrite, "The interrupt enable bit for the INFIFO_OVF_L3_CH_INT interrupt.">,
      Field<"INFIFO_UDF_L3", 9, 1, ReadWrite, "The interrupt enable bit for the INFIFO_UDF_L3_CH_INT interrupt.">,
    ], "Interrupt enable bits of Rx channel 0">,
    RepeatingRegister<"IN_INT_CLR_CH", 5, 0x14, 32, [
      Field<"IN_DONE", 0, 1, WriteOneToSet, "Set this bit to clear the IN_DONE_CH_INT interrupt.">,
      Field<"IN_SUC_EOF", 1, 1, WriteOneToSet, "Set this bit to clear the IN_SUC_EOF_CH_INT interrupt.">,
      Field<"IN_ERR_EOF", 2, 1, WriteOneToSet, "Set this bit to clear the IN_ERR_EOF_CH_INT interrupt.">,
      Field<"IN_DSCR_ERR", 3, 1, WriteOneToSet, "Set this bit to clear the IN_DSCR_ERR_CH_INT interrupt.">,
      Field<"IN_DSCR_EMPTY", 4, 1, WriteOneToSet, "Set this bit to clear the IN_DSCR_EMPTY_CH_INT interrupt.">,
      Field<"DMA_INFIFO_FULL_WM", 5, 1, WriteOneToSet, "Set this bit to clear the INFIFO_FULL_WM_CH_INT interrupt.">,
      Field<"INFIFO_OVF_L1", 6, 1, WriteOneToSet, "Set this bit to clear the INFIFO_OVF_L1_CH_INT interrupt.">,
      Field<"INFIFO_UDF_L1", 7, 1, WriteOneToSet, "Set this bit to clear the INFIFO_UDF_L1_CH_INT interrupt.">,
      Field<"INFIFO_OVF_L3", 8, 1, WriteOneToSet, "Set this bit to clear the INFIFO_OVF_L3_CH_INT interrupt.">,
      Field<"INFIFO_UDF_L3", 9, 1, WriteOneToSet, "Set this bit to clear the INFIFO_UDF_L3_CH_INT interrupt.">,
    ], "Interrupt clear bits of Rx channel 0">,
    RepeatingRegister<"INFIFO_STATUS_CH", 5, 0x18, 32, [
      Field<"INFIFO_FULL_L1", 0, 1, Read, "L1 Rx FIFO full signal for Rx channel 0.">,
      Field<"INFIFO_EMPTY_L1", 1, 1, Read, "L1 Rx FIFO empty signal for Rx channel 0.">,
      Field<"INFIFO_FULL_L2", 2, 1, Read, "L2 Rx FIFO full signal for Rx channel 0.">,
      Field<"INFIFO_EMPTY_L2", 3, 1, Read, "L2 Rx FIFO empty signal for Rx channel 0.">,
      Field<"INFIFO_FULL_L3", 4, 1, Read, "L3 Rx FIFO full signal for Rx channel 0.">,
      Field<"INFIFO_EMPTY_L3", 5, 1, Read, "L3 Rx FIFO empty signal for Rx channel 0.">,
      Field<"INFIFO_CNT_L1", 6, 6, Read, "The register stores the byte number of the data in L1 Rx FIFO for Rx channel 0.">,
      Field<"INFIFO_CNT_L2", 12, 7, Read, "The register stores the byte number of the data in L2 Rx FIFO for Rx channel 0.">,
      Field<"INFIFO_CNT_L3", 19, 5, Read, "The register stores the byte number of the data in L3 Rx FIFO for Rx channel 0.">,
      Field<"IN_REMAIN_UNDER_1B_L3", 24, 1, Read, "reserved">,
      Field<"IN_REMAIN_UNDER_2B_L3", 25, 1, Read, "reserved">,
      Field<"IN_REMAIN_UNDER_3B_L3", 26, 1, Read, "reserved">,
      Field<"IN_REMAIN_UNDER_4B_L3", 27, 1, Read, "reserved">,
      Field<"IN_BUF_HUNGRY", 28, 1, Read, "reserved">,
    ], "Receive FIFO status of Rx channel 0">,
    RepeatingRegister<"IN_POP_CH", 5, 0x1c, 32, [
      Field<"INFIFO_RDATA", 0, 12, Read, "This register stores the data popping from DMA FIFO.">,
      Field<"INFIFO_POP", 12, 1, ReadWriteOneToSet, "Set this bit to pop data from DMA FIFO.">,
    ], "Pop control register of Rx channel 0">,
    RepeatingRegister<"IN_LINK_CH", 5, 0x20, 32, [
      Field<"INLINK_ADDR", 0, 20, ReadWrite, "This register stores the 20 least significant bits of the first inlink descriptor's address.">,
      Field<"INLINK_AUTO_RET", 20, 1, ReadWrite, "Set this bit to return to current inlink descriptor's address, when there are some errors in current receiving data.">,
      Field<"INLINK_STOP", 21, 1, ReadWriteOneToSet, "Set this bit to stop dealing with the inlink descriptors.">,
      Field<"INLINK_START", 22, 1, ReadWriteOneToSet, "Set this bit to start dealing with the inlink descriptors.">,
      Field<"INLINK_RESTART", 23, 1, ReadWriteOneToSet, "Set this bit to mount a new inlink descriptor.">,
      Field<"INLINK_PARK", 24, 1, Read, "1: the inlink descriptor's FSM is in idle state. 0: the inlink descriptor's FSM is working.">,
    ], "Link descriptor configure and control register of Rx channel 0">,
    RepeatingRegister<"IN_STATE_CH", 5, 0x24, 32, [
      Field<"INLINK_DSCR_ADDR", 0, 18, Read, "This register stores the current inlink descriptor's address.">,
      Field<"IN_DSCR_STATE", 18, 2, Read, "reserved">,
      Field<"IN_STATE", 20, 3, Read, "reserved">,
    ], "Receive status of Rx channel 0">,
    RepeatingRegister<"IN_SUC_EOF_DES_ADDR_CH", 5, 0x28, 32, [
      Field<"IN_SUC_EOF_DES_ADDR", 0, 32, Read, "This register stores the address of the inlink descriptor when the EOF bit in this descriptor is 1.">,
    ], "Inlink descriptor address when EOF occurs of Rx channel 0">,
    RepeatingRegister<"IN_ERR_EOF_DES_ADDR_CH", 5, 0x2c, 32, [
      Field<"IN_ERR_EOF_DES_ADDR", 0, 32, Read, "This register stores the address of the inlink descriptor when there are some errors in current receiving data. Only used when peripheral is UHCI0.">,
    ], "Inlink descriptor address when errors occur of Rx channel 0">,
    RepeatingRegister<"IN_DSCR_CH", 5, 0x30, 32, [
      Field<"INLINK_DSCR", 0, 32, Read, "The address of the current inlink descriptor x.">,
    ], "Current inlink descriptor address of Rx channel 0">,
    RepeatingRegister<"IN_DSCR_BF0_CH", 5, 0x34, 32, [
      Field<"INLINK_DSCR_BF0", 0, 32, Read, "The address of the last inlink descriptor x-1.">,
    ], "The last inlink descriptor address of Rx channel 0">,
    RepeatingRegister<"IN_DSCR_BF1_CH", 5, 0x38, 32, [
      Field<"INLINK_DSCR_BF1", 0, 32, Read, "The address of the second-to-last inlink descriptor x-2.">,
    ], "The second-to-last inlink descriptor address of Rx channel 0">,
    RepeatingRegister<"IN_WIGHT_CH", 5, 0x3c, 32, [
      Field<"RX_WEIGHT", 8, 4, ReadWrite, "The weight of Rx channel 0.">,
    ], "Weight register of Rx channel 0">,
    RepeatingRegister<"IN_PRI_CH", 5, 0x44, 32, [
      Field<"RX_PRI", 0, 4, ReadWrite, "The priority of Rx channel 0. The larger of the value, the higher of the priority.">,
    ], "Priority register of Rx channel 0">,
    RepeatingRegister<"IN_PERI_SEL_CH", 5, 0x48, 32, [
      Field<"PERI_IN_SEL", 0, 6, ReadWrite, "This register is used to select peripheral for Rx channel 0. 0:SPI2. 1: SPI3. 2: UHCI0. 3: I2S0. 4: I2S1. 5: LCD_CAM. 6: AES. 7: SHA. 8: ADC_DAC. 9: RMT.">,
    ], "Peripheral selection of Rx channel 0">,
    RepeatingRegister<"OUT_CONF0_CH", 5, 0x60, 32, [
      Field<"OUT_RST", 0, 1, ReadWrite, "This bit is used to reset DMA channel 0 Tx FSM and Tx FIFO pointer.">,
      Field<"OUT_LOOP_TEST", 1, 1, ReadWrite, "reserved">,
      Field<"OUT_AUTO_WRBACK", 2, 1, ReadWrite, "Set this bit to enable automatic outlink-writeback when all the data in tx buffer has been transmitted.">,
      Field<"OUT_EOF_MODE", 3, 1, ReadWrite, "EOF flag generation mode when transmitting data. 1: EOF flag for Tx channel 0 is generated when data need to transmit has been popped from FIFO in DMA">,
      Field<"OUTDSCR_BURST_EN", 4, 1, ReadWrite, "Set this bit to 1 to enable INCR burst transfer for Tx channel 0 reading link descriptor when accessing internal SRAM.">,
      Field<"OUT_DATA_BURST_EN", 5, 1, ReadWrite, "Set this bit to 1 to enable INCR burst transfer for Tx channel 0 transmitting data when accessing internal SRAM.">,
    ], "Configure 0 register of Tx channel 0">,
    RepeatingRegister<"OUT_CONF1_CH", 5, 0x64, 32, [
      Field<"OUT_CHECK_OWNER", 12, 1, ReadWrite, "Set this bit to enable checking the owner attribute of the link descriptor.">,
      Field<"OUT_EXT_MEM_BK_SIZE", 13, 2, ReadWrite, "Block size of Tx channel 0 when DMA access external SRAM. 0: 16 bytes 1: 32 bytes 2/3:reserved">,
    ], "Configure 1 register of Tx channel 0">,
    RepeatingRegister<"OUT_INT_RAW_CH", 5, 0x68, 32, [
      Field<"OUT_DONE", 0, 1, ReadWriteOneToClear, "The raw interrupt bit turns to high level when the last data pointed by one outlink descriptor has been transmitted to peripherals for Tx channel 0.">,
      Field<"OUT_EOF", 1, 1, ReadWriteOneToClear, "The raw interrupt bit turns to high level when the last data pointed by one outlink descriptor has been read from memory for Tx channel 0.">,
      Field<"OUT_DSCR_ERR", 2, 1, ReadWriteOneToClear, "The raw interrupt bit turns to high level when detecting outlink descriptor error, including owner error, the second and third word error of outlink descriptor for Tx channel 0.">,
      Field<"OUT_TOTAL_EOF", 3, 1, ReadWriteOneToClear, "The raw interrupt bit turns to high level when data corresponding a outlink (includes one link descriptor or few link descriptors) is transmitted out for Tx channel 0.">,
      Field<"OUTFIFO_OVF_L1", 4, 1, ReadWriteOneToClear, "This raw interrupt bit turns to high level when level 1 fifo of Tx channel 0 is overflow.">,
      Field<"OUTFIFO_UDF_L1", 5, 1, ReadWriteOneToClear, "This raw interrupt bit turns to high level when level 1 fifo of Tx channel 0 is underflow.">,
      Field<"OUTFIFO_OVF_L3", 6, 1, ReadWriteOneToClear, "This raw interrupt bit turns to high level when level 3 fifo of Tx channel 0 is overflow.">,
      Field<"OUTFIFO_UDF_L3", 7, 1, ReadWriteOneToClear, "This raw interrupt bit turns to high level when level 3 fifo of Tx channel 0 is underflow.">,
    ], "Raw status interrupt of Tx channel 0">,
    RepeatingRegister<"OUT_INT_ST_CH", 5, 0x6c, 32, [
      Field<"OUT_DONE", 0, 1, Read, "The raw interrupt status bit for the OUT_DONE_CH_INT interrupt.">,
      Field<"OUT_EOF", 1, 1, Read, "The raw interrupt status bit for the OUT_EOF_CH_INT interrupt.">,
      Field<"OUT_DSCR_ERR", 2, 1, Read, "The raw interrupt status bit for the OUT_DSCR_ERR_CH_INT interrupt.">,
      Field<"OUT_TOTAL_EOF", 3, 1, Read, "The raw interrupt status bit for the OUT_TOTAL_EOF_CH_INT interrupt.">,
      Field<"OUTFIFO_OVF_L1", 4, 1, Read, "The raw interrupt status bit for the OUTFIFO_OVF_L1_CH_INT interrupt.">,
      Field<"OUTFIFO_UDF_L1", 5, 1, Read, "The raw interrupt status bit for the OUTFIFO_UDF_L1_CH_INT interrupt.">,
      Field<"OUTFIFO_OVF_L3", 6, 1, Read, "The raw interrupt status bit for the OUTFIFO_OVF_L3_CH_INT interrupt.">,
      Field<"OUTFIFO_UDF_L3", 7, 1, Read, "The raw interrupt status bit for the OUTFIFO_UDF_L3_CH_INT interrupt.">,
    ], "Masked interrupt of Tx channel 0">,
    RepeatingRegister<"OUT_INT_ENA_CH", 5, 0x70, 32, [
      Field<"OUT_DONE", 0, 1, ReadWrite, "The interrupt enable bit for the OUT_DONE_CH_INT interrupt.">,
      Field<"OUT_EOF", 1, 1, ReadWrite, "The interrupt enable bit for the OUT_EOF_CH_INT interrupt.">,
      Field<"OUT_DSCR_ERR", 2, 1, ReadWrite, "The interrupt enable bit for the OUT_DSCR_ERR_CH_INT interrupt.">,
      Field<"OUT_TOTAL_EOF", 3, 1, ReadWrite, "The interrupt enable bit for the OUT_TOTAL_EOF_CH_INT interrupt.">,
      Field<"OUTFIFO_OVF_L1", 4, 1, ReadWrite, "The interrupt enable bit for the OUTFIFO_OVF_L1_CH_INT interrupt.">,
      Field<"OUTFIFO_UDF_L1", 5, 1, ReadWrite, "The interrupt enable bit for the OUTFIFO_UDF_L1_CH_INT interrupt.">,
      Field<"OUTFIFO_OVF_L3", 6, 1, ReadWrite, "The interrupt enable bit for the OUTFIFO_OVF_L3_CH_INT interrupt.">,
      Field<"OUTFIFO_UDF_L3", 7, 1, ReadWrite, "The interrupt enable bit for the OUTFIFO_UDF_L3_CH_INT interrupt.">,
    ], "Interrupt enable bits of Tx channel 0">,
    RepeatingRegister<"OUT_INT_CLR_CH", 5, 0x74, 32, [
      Field<"OUT_DONE", 0, 1, WriteOneToSet, "Set this bit to clear the OUT_DONE_CH_INT interrupt.">,
      Field<"OUT_EOF", 1, 1, WriteOneToSet, "Set this bit to clear the OUT_EOF_CH_INT interrupt.">,
      Field<"OUT_DSCR_ERR", 2, 1, WriteOneToSet, "Set this bit to clear the OUT_DSCR_ERR_CH_INT interrupt.">,
      Field<"OUT_TOTAL_EOF", 3, 1, WriteOneToSet, "Set this bit to clear the OUT_TOTAL_EOF_CH_INT interrupt.">,
      Field<"OUTFIFO_OVF_L1", 4, 1, Write, "Set this bit to clear the OUTFIFO_OVF_L1_CH_INT interrupt.">,
      Field<"OUTFIFO_UDF_L1", 5, 1, Write, "Set this bit to clear the OUTFIFO_UDF_L1_CH_INT interrupt.">,
      Field<"OUTFIFO_OVF_L3", 6, 1, Write, "Set this bit to clear the OUTFIFO_OVF_L3_CH_INT interrupt.">,
      Field<"OUTFIFO_UDF_L3", 7, 1, Write, "Set this bit to clear the OUTFIFO_UDF_L3_CH_INT interrupt.">,
    ], "Interrupt clear bits of Tx channel 0">,
    RepeatingRegister<"OUTFIFO_STATUS_CH", 5, 0x78, 32, [
      Field<"OUTFIFO_FULL_L1", 0, 1, Read, "L1 Tx FIFO full signal for Tx channel 0.">,
      Field<"OUTFIFO_EMPTY_L1", 1, 1, Read, "L1 Tx FIFO empty signal for Tx channel 0.">,
      Field<"OUTFIFO_FULL_L2", 2, 1, Read, "L2 Tx FIFO full signal for Tx channel 0.">,
      Field<"OUTFIFO_EMPTY_L2", 3, 1, Read, "L2 Tx FIFO empty signal for Tx channel 0.">,
      Field<"OUTFIFO_FULL_L3", 4, 1, Read, "L3 Tx FIFO full signal for Tx channel 0.">,
      Field<"OUTFIFO_EMPTY_L3", 5, 1, Read, "L3 Tx FIFO empty signal for Tx channel 0.">,
      Field<"OUTFIFO_CNT_L1", 6, 5, Read, "The register stores the byte number of the data in L1 Tx FIFO for Tx channel 0.">,
      Field<"OUTFIFO_CNT_L2", 11, 7, Read, "The register stores the byte number of the data in L2 Tx FIFO for Tx channel 0.">,
      Field<"OUTFIFO_CNT_L3", 18, 5, Read, "The register stores the byte number of the data in L3 Tx FIFO for Tx channel 0.">,
      Field<"OUT_REMAIN_UNDER_1B_L3", 23, 1, Read, "reserved">,
      Field<"OUT_REMAIN_UNDER_2B_L3", 24, 1, Read, "reserved">,
      Field<"OUT_REMAIN_UNDER_3B_L3", 25, 1, Read, "reserved">,
      Field<"OUT_REMAIN_UNDER_4B_L3", 26, 1, Read, "reserved">,
    ], "Transmit FIFO status of Tx channel 0">,
    RepeatingRegister<"OUT_PUSH_CH", 5, 0x7c, 32, [
      Field<"OUTFIFO_WDATA", 0, 9, ReadWrite, "This register stores the data that need to be pushed into DMA FIFO.">,
      Field<"OUTFIFO_PUSH", 9, 1, ReadWriteOneToSet, "Set this bit to push data into DMA FIFO.">,
    ], "Push control register of Rx channel 0">,
    RepeatingRegister<"OUT_LINK_CH", 5, 0x80, 32, [
      Field<"OUTLINK_ADDR", 0, 20, ReadWrite, "This register stores the 20 least significant bits of the first outlink descriptor's address.">,
      Field<"OUTLINK_STOP", 20, 1, ReadWriteOneToSet, "Set this bit to stop dealing with the outlink descriptors.">,
      Field<"OUTLINK_START", 21, 1, ReadWriteOneToSet, "Set this bit to start dealing with the outlink descriptors.">,
      Field<"OUTLINK_RESTART", 22, 1, ReadWriteOneToSet, "Set this bit to restart a new outlink from the last address.">,
      Field<"OUTLINK_PARK", 23, 1, Read, "1: the outlink descriptor's FSM is in idle state. 0: the outlink descriptor's FSM is working.">,
    ], "Link descriptor configure and control register of Tx channel 0">,
    RepeatingRegister<"OUT_STATE_CH", 5, 0x84, 32, [
      Field<"OUTLINK_DSCR_ADDR", 0, 18, Read, "This register stores the current outlink descriptor's address.">,
      Field<"OUT_DSCR_STATE", 18, 2, Read, "reserved">,
      Field<"OUT_STATE", 20, 3, Read, "reserved">,
    ], "Transmit status of Tx channel 0">,
    RepeatingRegister<"OUT_EOF_DES_ADDR_CH", 5, 0x88, 32, [
      Field<"OUT_EOF_DES_ADDR", 0, 32, Read, "This register stores the address of the outlink descriptor when the EOF bit in this descriptor is 1.">,
    ], "Outlink descriptor address when EOF occurs of Tx channel 0">,
    RepeatingRegister<"OUT_EOF_BFR_DES_ADDR_CH", 5, 0x8c, 32, [
      Field<"OUT_EOF_BFR_DES_ADDR", 0, 32, Read, "This register stores the address of the outlink descriptor before the last outlink descriptor.">,
    ], "The last outlink descriptor address when EOF occurs of Tx channel 0">,
    RepeatingRegister<"OUT_DSCR_CH", 5, 0x90, 32, [
      Field<"OUTLINK_DSCR", 0, 32, Read, "The address of the current outlink descriptor y.">,
    ], "Current inlink descriptor address of Tx channel 0">,
    RepeatingRegister<"OUT_DSCR_BF0_CH", 5, 0x94, 32, [
      Field<"OUTLINK_DSCR_BF0", 0, 32, Read, "The address of the last outlink descriptor y-1.">,
    ], "The last inlink descriptor address of Tx channel 0">,
    RepeatingRegister<"OUT_DSCR_BF1_CH", 5, 0x98, 32, [
      Field<"OUTLINK_DSCR_BF1", 0, 32, Read, "The address of the second-to-last inlink descriptor x-2.">,
    ], "The second-to-last inlink descriptor address of Tx channel 0">,
    RepeatingRegister<"OUT_WIGHT_CH", 5, 0x9c, 32, [
      Field<"TX_WEIGHT", 8, 4, ReadWrite, "The weight of Tx channel 0.">,
    ], "Weight register of Rx channel 0">,
    RepeatingRegister<"OUT_PRI_CH", 5, 0xa4, 32, [
      Field<"TX_PRI", 0, 4, ReadWrite, "The priority of Tx channel 0. The larger of the value, the higher of the priority.">,
    ], "Priority register of Tx channel 0.">,
    RepeatingRegister<"OUT_PERI_SEL_CH", 5, 0xa8, 32, [
      Field<"PERI_OUT_SEL", 0, 6, ReadWrite, "This register is used to select peripheral for Tx channel 0. 0:SPI2. 1: SPI3. 2: UHCI0. 3: I2S0. 4: I2S1. 5: LCD_CAM. 6: AES. 7: SHA. 8: ADC_DAC. 9: RMT.">,
    ], "Peripheral selection of Tx channel 0">,
    Register<"AHB_TEST", 0x3c0, 32, [
      Field<"AHB_TESTMODE", 0, 3, ReadWrite, "reserved">,
      Field<"AHB_TESTADDR", 4, 2, ReadWrite, "reserved">,
    ], "reserved">,
    Register<"PD_CONF", 0x3c4, 32, [
      Field<"DMA_RAM_FORCE_PD", 4, 1, ReadWrite, "Set this bit to force power down DMA internal memory.">,
      Field<"DMA_RAM_FORCE_PU", 5, 1, ReadWrite, "Set this bit to force power up DMA internal memory">,
      Field<"DMA_RAM_CLK_FO", 6, 1, ReadWrite, "1: Force to open the clock and bypass the gate-clock when accessing the RAM in DMA. 0: A gate-clock will be used when accessing the RAM in DMA.">,
    ], "reserved">,
    Register<"MISC_CONF", 0x3c8, 32, [
      Field<"AHBM_RST_INTER", 0, 1, ReadWrite, "Set this bit, then clear this bit to reset the internal ahb FSM.">,
      Field<"AHBM_RST_EXTER", 1, 1, ReadWrite, "Set this bit, then clear this bit to reset the external ahb FSM.">,
      Field<"ARB_PRI_DIS", 2, 1, ReadWrite, "Set this bit to disable priority arbitration function.">,
      Field<"CLK_EN", 4, 1, ReadWrite, "1'h1: Force clock on for register. 1'h0: Support clock only when application writes registers.">,
    ], "MISC register">,
    RepeatingRegister<"IN_SRAM_SIZE_CH", 5, 0x3cc, 32, [
      Field<"IN_SIZE", 0, 7, ReadWrite, "This register is used to configure the size of L2 Tx FIFO for Rx channel 0. 0:16 bytes. 1:24 bytes. 2:32 bytes. 3: 40 bytes. 4: 48 bytes. 5:56 bytes. 6: 64 bytes. 7: 72 bytes. 8: 80 bytes.">,
    ], "Receive L2 FIFO depth of Rx channel 0">,
    RepeatingRegister<"OUT_SRAM_SIZE_CH", 5, 0x3d0, 32, [
      Field<"OUT_SIZE", 0, 7, ReadWrite, "This register is used to configure the size of L2 Tx FIFO for Tx channel 0. 0:16 bytes. 1:24 bytes. 2:32 bytes. 3: 40 bytes. 4: 48 bytes. 5:56 bytes. 6: 64 bytes. 7: 72 bytes. 8: 80 bytes.">,
    ], "Transmit L2 FIFO depth of Tx channel 0">,
    Register<"EXTMEM_REJECT_ADDR", 0x3f4, 32, [
      Field<"EXTMEM_REJECT_ADDR", 0, 32, Read, "This register store the first address rejected by permission control when accessing external RAM.">,
    ], "Reject address accessing external RAM">,
    Register<"EXTMEM_REJECT_ST", 0x3f8, 32, [
      Field<"EXTMEM_REJECT_ATRR", 0, 2, Read, "The reject accessing. Bit 0: if this bit is 1, the rejected accessing is READ. Bit 1: if this bit is 1, the rejected accessing is WRITE.">,
      Field<"EXTMEM_REJECT_CHANNEL_NUM", 2, 4, Read, "The register indicate the reject accessing from which channel.">,
      Field<"EXTMEM_REJECT_PERI_NUM", 6, 6, Read, "This register indicate reject accessing from which peripheral.">,
    ], "Reject status accessing external RAM">,
    Register<"EXTMEM_REJECT_INT_RAW", 0x3fc, 32, [
      Field<"EXTMEM_REJECT_INT_RAW", 0, 1, ReadWriteOneToClear, "The raw interrupt bit turns to high level when accessing external RAM is rejected by permission control.">,
    ], "Raw interrupt status of external RAM permission">,
    Register<"EXTMEM_REJECT_INT_ST", 0x400, 32, [
      Field<"EXTMEM_REJECT_INT_ST", 0, 1, Read, "The raw interrupt status bit for the EXTMEM_REJECT_INT interrupt.">,
    ], "Masked interrupt status of external RAM permission">,
    Register<"EXTMEM_REJECT_INT_ENA", 0x404, 32, [
      Field<"EXTMEM_REJECT_INT_ENA", 0, 1, ReadWrite, "The interrupt enable bit for the EXTMEM_REJECT_INT interrupt.">,
    ], "Interrupt enable bits of external RAM permission">,
    Register<"EXTMEM_REJECT_INT_CLR", 0x408, 32, [
      Field<"EXTMEM_REJECT_INT_CLR", 0, 1, WriteOneToClear, "Set this bit to clear the EXTMEM_REJECT_INT interrupt.">,
    ], "Interrupt clear bits of external RAM permission">,
    Register<"DATE", 0x40c, 32, [
      Field<"DATE", 0, 32, ReadWrite, "register version.">,
    ], "Version control register">,
  ];
}

class DMAInstance<string Name, int Base> : PeripheralInstance<Name, Base, DMAPeripheral>;
def DMA : DMAInstance<"DMA", 0x6003f000>;

#endif // _PERIPHERALS_DMA_TD
