#ifndef _PERIPHERALS_UHCI0_TD
#define _PERIPHERALS_UHCI0_TD

include "base.td"

def UHCI0Peripheral : PeripheralType<"UHCI0", "Universal Host Controller Interface 0"> {
  let accessWidth = 32;
  let registers = [
    Register<"CONF0", 0x0, 32, [
      Field<"IN_RST", 0, 1, ReadWrite, "Set this bit to reset in DMA FSM.">,
      Field<"OUT_RST", 1, 1, ReadWrite, "Set this bit to reset out DMA FSM.">,
      Field<"AHBM_FIFO_RST", 2, 1, ReadWrite, "Set this bit to reset AHB interface cmdFIFO of DMA.">,
      Field<"AHBM_RST", 3, 1, ReadWrite, "Set this bit to reset AHB interface of DMA.">,
      Field<"IN_LOOP_TEST", 4, 1, ReadWrite, "Reserved.">,
      Field<"OUT_LOOP_TEST", 5, 1, ReadWrite, "Reserved.">,
      Field<"OUT_AUTO_WRBACK", 6, 1, ReadWrite, "Set this bit to enable automatic outlink writeback when all the data in TX FIFO has been transmitted.">,
      Field<"OUT_NO_RESTART_CLR", 7, 1, ReadWrite, "Reserved.">,
      Field<"OUT_EOF_MODE", 8, 1, ReadWrite, "This register is used to specify the generation mode of UHCI_OUT_EOF_INT interrupt. 1: When DMA has popped all data from FIFO. 0: When AHB has pushed all data to FIFO.">,
      Field<"UART0_CE", 9, 1, ReadWrite, "Set this bit to link up UHCI and UART0.">,
      Field<"UART1_CE", 10, 1, ReadWrite, "Set this bit to link up UHCI and UART1.">,
      Field<"OUTDSCR_BURST_EN", 12, 1, ReadWrite, "This register is used to specify DMA transmit descriptor transfer mode. 1: burst mode. 0: byte mode.">,
      Field<"INDSCR_BURST_EN", 13, 1, ReadWrite, "This register is used to specify DMA receive descriptor transfer mode. 1: burst mode. 0: byte mode.">,
      Field<"MEM_TRANS_EN", 15, 1, ReadWrite, "1: UHCI transmitted data would be write back into DMA INFIFO.">,
      Field<"SEPER_EN", 16, 1, ReadWrite, "Set this bit to separate the data frame using a special character.">,
      Field<"HEAD_EN", 17, 1, ReadWrite, "Set this bit to encode the data packet with a formatting header.">,
      Field<"CRC_REC_EN", 18, 1, ReadWrite, "Set this bit to enable UHCI to receive the 16 bit CRC.">,
      Field<"UART_IDLE_EOF_EN", 19, 1, ReadWrite, "If this bit is set to 1, UHCI will end the payload receiving process when UART has been in idle state.">,
      Field<"LEN_EOF_EN", 20, 1, ReadWrite, "If this bit is set to 1, UHCI decoder stops receiving payload data when the number of received data bytes has reached the specified value. The value is payload length indicated by UCHI packet header when UHCI_HEAD_EN is 1 or the value is a configuration value when UHCI_HEAD_EN is 0. If this bit is set to 0, UHCI decoder stops receiving payload data upon receiving 0xC0.">,
      Field<"ENCODE_CRC_EN", 21, 1, ReadWrite, "Set this bit to enable data integrity checking by appending a 16 bit CCITT-CRC to the end of the payload.">,
      Field<"CLK_EN", 22, 1, ReadWrite, "1: Force clock on for registers. 0: Support clock only when application writes registers.">,
      Field<"UART_RX_BRK_EOF_EN", 23, 1, ReadWrite, "If this bit is set to 1, UHCI stops receiving payload data when a NULL frame is received by UART.">,
    ], "UHCI configuration register">,
    Register<"INT_RAW", 0x4, 32, [
      Field<"RX_START_INT_RAW", 0, 1, Read, "This is the interrupt raw bit for UHCI_RX_START_INT interrupt. The interrupt is triggered when a separator has been sent.">,
      Field<"TX_START_INT_RAW", 1, 1, Read, "This is the interrupt raw bit for UHCI_TX_START_INT interrupt. The interrupt is triggered when DMA detects a separator.">,
      Field<"RX_HUNG_INT_RAW", 2, 1, Read, "This is the interrupt raw bit for UHCI_RX_HUNG_INT interrupt. The interrupt is triggered when DMA takes more time to receive data than the configure value.">,
      Field<"TX_HUNG_INT_RAW", 3, 1, Read, "This is the interrupt raw bit for UHCI_TX_HUNG_INT interrupt. The interrupt is triggered when DMA takes more time to read data from RAM than the configured value.">,
      Field<"IN_DONE_INT_RAW", 4, 1, Read, "This is the interrupt raw bit for UHCI_IN_DONE_INT interrupt. The interrupt is triggered when an receive descriptor is completed.">,
      Field<"IN_SUC_EOF_INT_RAW", 5, 1, Read, "This is the interrupt raw bit for UHCI_IN_SUC_EOF_INT interrupt. The interrupt is triggered when a data packet has been received successfully.">,
      Field<"IN_ERR_EOF_INT_RAW", 6, 1, Read, "This is the interrupt raw bit for UHCI_IN_ERR_EOF_INT interrupt. The interrupt is triggered when there are some errors in EOF in the receive descriptor.">,
      Field<"OUT_DONE_INT_RAW", 7, 1, Read, "This is the interrupt raw bit for UHCI_OUT_DONE_INT interrupt. The interrupt is triggered when an transmit descriptor is completed.">,
      Field<"OUT_EOF_INT_RAW", 8, 1, Read, "This is the interrupt raw bit for UHCI_OUT_EOF_INT interrupt. The interrupt is triggered when the current descriptor's EOF bit is 1.">,
      Field<"IN_DSCR_ERR_INT_RAW", 9, 1, Read, "This is the interrupt raw bit for UHCI_IN_DSCR_ERR_INT interrupt. The interrupt is triggered when there are some errors in the receive descriptor.">,
      Field<"OUT_DSCR_ERR_INT_RAW", 10, 1, Read, "This is the interrupt raw bit for UHCI_OUT_DSCR_ERR_INT interrupt. The interrupt is triggered when there are some errors in the transmit descriptor.">,
      Field<"IN_DSCR_EMPTY_INT_RAW", 11, 1, Read, "This is the interrupt raw bit for UHCI_IN_DSCR_EMPTY_INT interrupt. The interrupt is triggered when there are not enough inlinks for DMA.">,
      Field<"OUTLINK_EOF_ERR_INT_RAW", 12, 1, Read, "This is the interrupt raw bit for UHCI_OUTLINK_EOF_ERR_INT interrupt. The interrupt is triggered when there are some errors in EOF in the transmit descriptor.">,
      Field<"OUT_TOTAL_EOF_INT_RAW", 13, 1, Read, "This is the interrupt raw bit for UHCI_OUT_TOTAL_EOF_INT interrupt. The interrupt is triggered when all data in the last buffer address has been sent out.">,
      Field<"SEND_S_REG_Q_INT_RAW", 14, 1, Read, "This is the interrupt raw bit for UHCI_SEND_S_REG_Q_INT interrupt. The interrupt is triggered when DMA has sent out a short packet using single_send mode.">,
      Field<"SEND_A_REG_Q_INT_RAW", 15, 1, Read, "This is the interrupt raw bit for UHCI_SEND_A_REG_Q_INT interrupt. The interrupt is triggered when DMA has sent out a short packet using always_send mode.">,
      Field<"DMA_INFIFO_FULL_WM_INT_RAW", 16, 1, Read, "This is the interrupt raw bit for UHCI_DMA_INFIFO_FULL_WM_INT interrupt. The interrupt is triggered when the number of data bytes in DMA RX FIFO has reached the configured threshold value.">,
    ], "Raw interrupt status">,
    Register<"INT_ST", 0x8, 32, [
      Field<"RX_START_INT_ST", 0, 1, Read, "This is the masked interrupt bit for UHCI_RX_START_INT interrupt when UHCI_RX_START_INT_ENA is set to 1.">,
      Field<"TX_START_INT_ST", 1, 1, Read, "This is the masked interrupt bit for UHCI_TX_START_INT interrupt when UHCI_TX_START_INT_ENA is set to 1.">,
      Field<"RX_HUNG_INT_ST", 2, 1, Read, "This is the masked interrupt bit for UHCI_RX_HUNG_INT interrupt when UHCI_RX_HUNG_INT_ENA is set to 1.">,
      Field<"TX_HUNG_INT_ST", 3, 1, Read, "This is the masked interrupt bit for UHCI_TX_HUNG_INT interrupt when UHCI_TX_HUNG_INT_ENA is set to 1.">,
      Field<"IN_DONE_INT_ST", 4, 1, Read, "This is the masked interrupt bit for UHCI_IN_DONE_INT interrupt when UHCI_IN_DONE_INT_ENA is set to 1.">,
      Field<"IN_SUC_EOF_INT_ST", 5, 1, Read, "This is the masked interrupt bit for UHCI_IN_SUC_EOF_INT interrupt when UHCI_IN_SUC_EOF_INT_ENA is set to 1.">,
      Field<"IN_ERR_EOF_INT_ST", 6, 1, Read, "This is the masked interrupt bit for UHCI_IN_ERR_EOF_INT interrupt when UHCI_IN_ERR_EOF_INT_ENA is set to 1.">,
      Field<"OUT_DONE_INT_ST", 7, 1, Read, "This is the masked interrupt bit for UHCI_OUT_DONE_INT interrupt when UHCI_OUT_DONE_INT_ENA is set to 1.">,
      Field<"OUT_EOF_INT_ST", 8, 1, Read, "This is the masked interrupt bit for UHCI_OUT_EOF_INT interrupt when UHCI_OUT_EOF_INT_ENA is set to 1.">,
      Field<"IN_DSCR_ERR_INT_ST", 9, 1, Read, "This is the masked interrupt bit for UHCI_IN_DSCR_ERR_INT interrupt when UHCI_IN_DSCR_ERR_INT is set to 1.">,
      Field<"OUT_DSCR_ERR_INT_ST", 10, 1, Read, "This is the masked interrupt bit for UHCI_OUT_DSCR_ERR_INT interrupt when UHCI_OUT_DSCR_ERR_INT_ENA is set to 1.">,
      Field<"IN_DSCR_EMPTY_INT_ST", 11, 1, Read, "This is the masked interrupt bit for UHCI_IN_DSCR_EMPTY_INT interrupt when UHCI_IN_DSCR_EMPTY_INT_ENA is set to 1.">,
      Field<"OUTLINK_EOF_ERR_INT_ST", 12, 1, Read, "This is the masked interrupt bit for UHCI_OUTLINK_EOF_ERR_INT interrupt when UHCI_OUTLINK_EOF_ERR_INT_ENA is set to 1.">,
      Field<"OUT_TOTAL_EOF_INT_ST", 13, 1, Read, "This is the masked interrupt bit for UHCI_OUT_TOTAL_EOF_INT interrupt when UHCI_OUT_TOTAL_EOF_INT_ENA is set to 1.">,
      Field<"SEND_S_REG_Q_INT_ST", 14, 1, Read, "This is the masked interrupt bit for UHCI_SEND_S_REG_Q_INT interrupt when UHCI_SEND_S_REG_Q_INT_ENA is set to 1.">,
      Field<"SEND_A_REG_Q_INT_ST", 15, 1, Read, "This is the masked interrupt bit for UHCI_SEND_A_REG_Q_INT interrupt when UHCI_SEND_A_REG_Q_INT_ENA is set to 1.">,
      Field<"DMA_INFIFO_FULL_WM_INT_ST", 16, 1, Read, "This is the masked interrupt bit for UHCI_DMA_INFIFO_FULL_WM_INT INTERRUPT when UHCI_DMA_INFIFO_FULL_WM_INT_ENA is set to 1.">,
    ], "Masked interrupt status">,
    Register<"INT_ENA", 0xc, 32, [
      Field<"RX_START_INT_ENA", 0, 1, ReadWrite, "This is the interrupt enable bit for UHCI_RX_START_INT interrupt.">,
      Field<"TX_START_INT_ENA", 1, 1, ReadWrite, "This is the interrupt enable bit for UHCI_TX_START_INT interrupt.">,
      Field<"RX_HUNG_INT_ENA", 2, 1, ReadWrite, "This is the interrupt enable bit for UHCI_RX_HUNG_INT interrupt.">,
      Field<"TX_HUNG_INT_ENA", 3, 1, ReadWrite, "This is the interrupt enable bit for UHCI_TX_HUNG_INT interrupt.">,
      Field<"IN_DONE_INT_ENA", 4, 1, ReadWrite, "This is the interrupt enable bit for UHCI_IN_DONE_INT interrupt.">,
      Field<"IN_SUC_EOF_INT_ENA", 5, 1, ReadWrite, "This is the interrupt enable bit for UHCI_IN_SUC_EOF_INT interrupt.">,
      Field<"IN_ERR_EOF_INT_ENA", 6, 1, ReadWrite, "This is the interrupt enable bit for UHCI_IN_ERR_EOF_INT interrupt.">,
      Field<"OUT_DONE_INT_ENA", 7, 1, ReadWrite, "This is the interrupt enable bit for UHCI_OUT_DONE_INT interrupt.">,
      Field<"OUT_EOF_INT_ENA", 8, 1, ReadWrite, "This is the interrupt enable bit for UHCI_OUT_EOF_INT interrupt.">,
      Field<"IN_DSCR_ERR_INT_ENA", 9, 1, ReadWrite, "This is the interrupt enable bit for UHCI_IN_DSCR_ERR_INT interrupt.">,
      Field<"OUT_DSCR_ERR_INT_ENA", 10, 1, ReadWrite, "This is the interrupt enable bit for UHCI_OUT_DSCR_ERR_INT interrupt.">,
      Field<"IN_DSCR_EMPTY_INT_ENA", 11, 1, ReadWrite, "This is the interrupt enable bit for UHCI_IN_DSCR_EMPTY_INT interrupt.">,
      Field<"OUTLINK_EOF_ERR_INT_ENA", 12, 1, ReadWrite, "This is the interrupt enable bit for UHCI_OUTLINK_EOF_ERR_INT interrupt.">,
      Field<"OUT_TOTAL_EOF_INT_ENA", 13, 1, ReadWrite, "This is the interrupt enable bit for UHCI_OUT_TOTAL_EOF_INT interrupt.">,
      Field<"SEND_S_REG_Q_INT_ENA", 14, 1, ReadWrite, "This is the interrupt enable bit for UHCI_SEND_S_REG_Q_INT interrupt.">,
      Field<"SEND_A_REG_Q_INT_ENA", 15, 1, ReadWrite, "This is the interrupt enable bit for UHCI_SEND_A_REG_Q_INT interrupt.">,
      Field<"DMA_INFIFO_FULL_WM_INT_ENA", 16, 1, ReadWrite, "This is the interrupt enable bit for UHCI_DMA_INFIFO_FULL_WM_INT interrupt.">,
    ], "Interrupt enable bits">,
    Register<"INT_CLR", 0x10, 32, [
      Field<"RX_START_INT_CLR", 0, 1, Write, "Set this bit to clear UHCI_RX_START_INT interrupt.">,
      Field<"TX_START_INT_CLR", 1, 1, Write, "Set this bit to clear UHCI_TX_START_INT interrupt.">,
      Field<"RX_HUNG_INT_CLR", 2, 1, Write, "Set this bit to clear UHCI_RX_HUNG_INT interrupt.">,
      Field<"TX_HUNG_INT_CLR", 3, 1, Write, "Set this bit to clear UHCI_TX_HUNG_INT interrupt.">,
      Field<"IN_DONE_INT_CLR", 4, 1, Write, "Set this bit to clear UHCI_IN_DONE_INT interrupt.">,
      Field<"IN_SUC_EOF_INT_CLR", 5, 1, Write, "Set this bit to clear UHCI_IN_SUC_EOF_INT interrupt.">,
      Field<"IN_ERR_EOF_INT_CLR", 6, 1, Write, "Set this bit to clear UHCI_IN_ERR_EOF_INT interrupt.">,
      Field<"OUT_DONE_INT_CLR", 7, 1, Write, "Set this bit to clear UHCI_OUT_DONE_INT interrupt.">,
      Field<"OUT_EOF_INT_CLR", 8, 1, Write, "Set this bit to clear UHCI_OUT_EOF_INT interrupt.">,
      Field<"IN_DSCR_ERR_INT_CLR", 9, 1, Write, "Set this bit to clear UHCI_IN_DSCR_ERR_INT interrupt.">,
      Field<"OUT_DSCR_ERR_INT_CLR", 10, 1, Write, "Set this bit to clear UHCI_OUT_DSCR_ERR_INT interrupt.">,
      Field<"IN_DSCR_EMPTY_INT_CLR", 11, 1, Write, "Set this bit to clear UHCI_IN_DSCR_EMPTY_INT interrupt.">,
      Field<"OUTLINK_EOF_ERR_INT_CLR", 12, 1, Write, "Set this bit to clear UHCI_OUTLINK_EOF_ERR_INT interrupt.">,
      Field<"OUT_TOTAL_EOF_INT_CLR", 13, 1, Write, "Set this bit to clear UHCI_OUT_TOTAL_EOF_INT interrupt.">,
      Field<"SEND_S_REG_Q_INT_CLR", 14, 1, Write, "Set this bit to clear UHCI_SEND_S_REG_Q_INT interrupt.">,
      Field<"SEND_A_REG_Q_INT_CLR", 15, 1, Write, "Set this bit to clear UHCI_SEND_A_REG_Q_INT interrupt.">,
      Field<"DMA_INFIFO_FULL_WM_INT_CLR", 16, 1, Write, "Set this bit to clear UHCI_DMA_INFIFO_FULL_WM_INT interrupt.">,
    ], "Interrupt clear bits">,
    Register<"DMA_OUT_STATUS", 0x14, 32, [
      Field<"OUT_FULL", 0, 1, Read, "1: DMA TX FIFO is full.">,
      Field<"OUT_EMPTY", 1, 1, Read, "1: DMA TX FIFO is empty.">,
    ], "DMA data-output status register">,
    Register<"DMA_OUT_PUSH", 0x18, 32, [
      Field<"OUTFIFO_WDATA", 0, 9, ReadWrite, "This is the data that need to be pushed into TX FIFO.">,
      Field<"OUTFIFO_PUSH", 16, 1, ReadWrite, "Set this bit to push data into TX FIFO.">,
    ], "Push control register of TX FIFO">,
    Register<"DMA_IN_STATUS", 0x1c, 32, [
      Field<"IN_FULL", 0, 1, Read, "Data-input FIFO full signal.">,
      Field<"IN_EMPTY", 1, 1, Read, "Data-input FIFO empty signal.">,
      Field<"RX_ERR_CAUSE", 4, 3, Read, "This register indicates the error type when DMA has received a packet with error. 3'b001: Checksum error in the HCI packet; 3'b010: Sequence number error in the HCI packet; 3'b011: CRC bit error in the HCI packet; 3'b100: 0xC0 is found but the received HCI packet is not end; 3'b101: 0xC0 is not found when the HCI packet has been received; 3'b110: CRC check error.">,
    ], "UHCI data-input status register">,
    Register<"DMA_IN_POP", 0x20, 32, [
      Field<"INFIFO_RDATA", 0, 12, Read, "This register stores the data popping from RX FIFO.">,
      Field<"INFIFO_POP", 16, 1, ReadWrite, "Set this bit to pop data from RX FIFO.">,
    ], "Pop control register of RX FIFO">,
    Register<"DMA_OUT_LINK", 0x24, 32, [
      Field<"OUTLINK_ADDR", 0, 20, ReadWrite, "This register is used to specify the least significant 20 bits of the first transmit descriptor's address.">,
      Field<"OUTLINK_STOP", 28, 1, ReadWrite, "Set this bit to stop dealing with the transmit descriptor.">,
      Field<"OUTLINK_START", 29, 1, ReadWrite, "Set this bit to start a new transmit descriptor.">,
      Field<"OUTLINK_RESTART", 30, 1, ReadWrite, "Set this bit to restart the transmit descriptor from the last address.">,
      Field<"OUTLINK_PARK", 31, 1, Read, "1: the transmit descriptor's FSM is in idle state. 0: the transmit descriptor's FSM is working.">,
    ], "Link descriptor address and control">,
    Register<"DMA_IN_LINK", 0x28, 32, [
      Field<"INLINK_ADDR", 0, 20, ReadWrite, "This register is used to specify the least significant 20 bits of the first receive descriptor's address.">,
      Field<"INLINK_AUTO_RET", 20, 1, ReadWrite, "This is the enable bit to return to current receive descriptor's address, when there are some errors in current packet.">,
      Field<"INLINK_STOP", 28, 1, ReadWrite, "Set this bit to stop dealing with the receive descriptors.">,
      Field<"INLINK_START", 29, 1, ReadWrite, "Set this bit to start dealing with the receive descriptors.">,
      Field<"INLINK_RESTART", 30, 1, ReadWrite, "Set this bit to restart new receive descriptors.">,
      Field<"INLINK_PARK", 31, 1, Read, "1: the receive descriptor's FSM is in idle state. 0: the receive descriptor's FSM is working.">,
    ], "Link descriptor address and control">,
    Register<"CONF1", 0x2c, 32, [
      Field<"CHECK_SUM_EN", 0, 1, ReadWrite, "This is the enable bit to check header checksum when UHCI receives a data packet.">,
      Field<"CHECK_SEQ_EN", 1, 1, ReadWrite, "This is the enable bit to check sequence number when UHCI receives a data packet.">,
      Field<"CRC_DISABLE", 2, 1, ReadWrite, "Set this bit to support CRC calculation. Data Integrity check present bit in UHCI packet frame should be 1.">,
      Field<"SAVE_HEAD", 3, 1, ReadWrite, "Set this bit to save the packet header when UHCI receives a data packet.">,
      Field<"TX_CHECK_SUM_RE", 4, 1, ReadWrite, "Set this bit to encode the data packet with a checksum.">,
      Field<"TX_ACK_NUM_RE", 5, 1, ReadWrite, "Set this bit to encode the data packet with an acknowledgement when a reliable packet is to be transmit.">,
      Field<"CHECK_OWNER", 6, 1, ReadWrite, "1: Check the link list descriptor when link list owner is DMA controller; 0: Always check link list descriptor.">,
      Field<"WAIT_SW_START", 7, 1, ReadWrite, "The UHCI encoder will jump to ST_SW_WAIT status if this register is set to 1.">,
      Field<"SW_START", 8, 1, ReadWrite, "If current UHCI_ENCODE_STATE is ST_SW_WAIT, the UHCI will start to send data packet out when this bit is set to 1.">,
      Field<"DMA_INFIFO_FULL_THRS", 9, 12, ReadWrite, "This field is used to generate the UHCI_DMA_INFIFO_FULL_WM_INT interrupt when the counter value of DMA RX FIFO exceeds the value of the register.">,
    ], "UHCI configuration register">,
    Register<"STATE0", 0x30, 32, [
      Field<"INLINK_DSCR_ADDR", 0, 18, Read, "This register stores the current receive descriptor's address.">,
      Field<"IN_DSCR_STATE", 18, 2, Read, "Reserved.">,
      Field<"IN_STATE", 20, 3, Read, "Reserved.">,
      Field<"INFIFO_CNT_DEBUG", 23, 5, Read, "This register stores the number of data bytes in RX FIFO.">,
      Field<"DECODE_STATE", 28, 3, Read, "UHCI decoder status.">,
    ], "UHCI decoder status register">,
    Register<"STATE1", 0x34, 32, [
      Field<"OUTLINK_DSCR_ADDR", 0, 18, Read, "This register stores the current transmit descriptor's address.">,
      Field<"OUT_DSCR_STATE", 18, 2, Read, "Reserved.">,
      Field<"OUT_STATE", 20, 3, Read, "Reserved.">,
      Field<"OUTFIFO_CNT", 23, 5, Read, "This register stores the number of data bytes in TX FIFO.">,
      Field<"ENCODE_STATE", 28, 3, Read, "UHCI encoder status.">,
    ], "UHCI encoder status register">,
    Register<"DMA_OUT_EOF_DES_ADDR", 0x38, 32, [
      Field<"OUT_EOF_DES_ADDR", 0, 32, Read, "This register stores the address of the transmit descriptor when the EOF bit in this descriptor is 1.">,
    ], "Outlink descriptor address when EOF occurs">,
    Register<"DMA_IN_SUC_EOF_DES_ADDR", 0x3c, 32, [
      Field<"IN_SUC_EOF_DES_ADDR", 0, 32, Read, "This register stores the address of the receive descriptor when received successful EOF.">,
    ], "Inlink descriptor address when EOF occurs">,
    Register<"DMA_IN_ERR_EOF_DES_ADDR", 0x40, 32, [
      Field<"IN_ERR_EOF_DES_ADDR", 0, 32, Read, "This register stores the address of the receive descriptor when there are some errors in this descriptor.">,
    ], "Inlink descriptor address when errors occur">,
    Register<"DMA_OUT_EOF_BFR_DES_ADDR", 0x44, 32, [
      Field<"OUT_EOF_BFR_DES_ADDR", 0, 32, Read, "This register stores the address of the transmit descriptor before the last transmit descriptor.">,
    ], "Outlink descriptor address before the last transmit descriptor">,
    Register<"AHB_TEST", 0x48, 32, [
      Field<"AHB_TESTMODE", 0, 3, ReadWrite, "Reserved.">,
      Field<"AHB_TESTADDR", 4, 2, ReadWrite, "Reserved.">,
    ], "AHB test register">,
    Register<"DMA_IN_DSCR", 0x4c, 32, [
      Field<"INLINK_DSCR", 0, 32, Read, "This register stores the third word of the next receive descriptor.">,
    ], "The third word of the next receive descriptor">,
    Register<"DMA_IN_DSCR_BF0", 0x50, 32, [
      Field<"INLINK_DSCR_BF0", 0, 32, Read, "This register stores the third word of the current receive descriptor.">,
    ], "The third word of current receive descriptor">,
    Register<"DMA_OUT_DSCR", 0x58, 32, [
      Field<"OUTLINK_DSCR", 0, 32, Read, "This register stores the third word of the next transmit descriptor.">,
    ], "The third word of the next transmit descriptor">,
    Register<"DMA_OUT_DSCR_BF0", 0x5c, 32, [
      Field<"OUTLINK_DSCR_BF0", 0, 32, Read, "This register stores the third word of the current transmit descriptor.">,
    ], "The third word of current transmit descriptor">,
    Register<"ESCAPE_CONF", 0x64, 32, [
      Field<"TX_C0_ESC_EN", 0, 1, ReadWrite, "Set this bit to decode character 0xC0 when DMA receives data.">,
      Field<"TX_DB_ESC_EN", 1, 1, ReadWrite, "Set this bit to decode character 0xDB when DMA receives data.">,
      Field<"TX_11_ESC_EN", 2, 1, ReadWrite, "Set this bit to decode flow control character 0x11 when DMA receives data.">,
      Field<"TX_13_ESC_EN", 3, 1, ReadWrite, "Set this bit to decode flow control character 0x13 when DMA receives data.">,
      Field<"RX_C0_ESC_EN", 4, 1, ReadWrite, "Set this bit to replace 0xC0 by special characters when DMA sends data.">,
      Field<"RX_DB_ESC_EN", 5, 1, ReadWrite, "Set this bit to replace 0xDB by special characters when DMA sends data.">,
      Field<"RX_11_ESC_EN", 6, 1, ReadWrite, "Set this bit to replace flow control character 0x11 by special characters when DMA sends data.">,
      Field<"RX_13_ESC_EN", 7, 1, ReadWrite, "Set this bit to replace flow control character 0x13 by special characters when DMA sends data.">,
    ], "Escape character configuration">,
    Register<"HUNG_CONF", 0x68, 32, [
      Field<"TXFIFO_TIMEOUT", 0, 8, ReadWrite, "This register stores the timeout value. UHCI produce the UHCI_TX_HUNG_INT interrupt when DMA takes more time to receive data.">,
      Field<"TXFIFO_TIMEOUT_SHIFT", 8, 3, ReadWrite, "This register is used to configure the maximum tick count.">,
      Field<"TXFIFO_TIMEOUT_ENA", 11, 1, ReadWrite, "This is the enable bit for TX FIFO receive timeout.">,
      Field<"RXFIFO_TIMEOUT", 12, 8, ReadWrite, "This register stores the timeout value. UHCI produce the UHCI_RX_HUNG_INT interrupt when DMA takes more time to read data from RAM.">,
      Field<"RXFIFO_TIMEOUT_SHIFT", 20, 3, ReadWrite, "This register is used to configure the maximum tick count.">,
      Field<"RXFIFO_TIMEOUT_ENA", 23, 1, ReadWrite, "This is the enable bit for DMA send timeout.">,
    ], "Timeout configuration">,
    Register<"RX_HEAD", 0x70, 32, [
      Field<"RX_HEAD", 0, 32, Read, "This register stores the header of the current received packet.">,
    ], "UHCI packet header register">,
    Register<"QUICK_SENT", 0x74, 32, [
      Field<"SINGLE_SEND_NUM", 0, 3, ReadWrite, "This register is used to specify the single_send mode.">,
      Field<"SINGLE_SEND_EN", 3, 1, ReadWrite, "Set this bit to enable single_send mode to send short packets.">,
      Field<"ALWAYS_SEND_NUM", 4, 3, ReadWrite, "This register is used to specify the always_send mode.">,
      Field<"ALWAYS_SEND_EN", 7, 1, ReadWrite, "Set this bit to enable always_send mode to send short packets.">,
    ], "UHCI quick_sent configuration register">,
    Register<"Q0_WORD0", 0x78, 32, [
      Field<"SEND_Q0_WORD0", 0, 32, ReadWrite, "This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.">,
    ], "Q0_WORD0 quick_sent register">,
    Register<"Q0_WORD1", 0x7c, 32, [
      Field<"SEND_Q0_WORD1", 0, 32, ReadWrite, "This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.">,
    ], "Q0_WORD1 quick_sent register">,
    Register<"Q1_WORD0", 0x80, 32, [
      Field<"SEND_Q1_WORD0", 0, 32, ReadWrite, "This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.">,
    ], "Q1_WORD0 quick_sent register">,
    Register<"Q1_WORD1", 0x84, 32, [
      Field<"SEND_Q1_WORD1", 0, 32, ReadWrite, "This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.">,
    ], "Q1_WORD1 quick_sent register">,
    Register<"Q2_WORD0", 0x88, 32, [
      Field<"SEND_Q2_WORD0", 0, 32, ReadWrite, "This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.">,
    ], "Q2_WORD0 quick_sent register">,
    Register<"Q2_WORD1", 0x8c, 32, [
      Field<"SEND_Q2_WORD1", 0, 32, ReadWrite, "This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.">,
    ], "Q2_WORD1 quick_sent register">,
    Register<"Q3_WORD0", 0x90, 32, [
      Field<"SEND_Q3_WORD0", 0, 32, ReadWrite, "This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.">,
    ], "Q3_WORD0 quick_sent register">,
    Register<"Q3_WORD1", 0x94, 32, [
      Field<"SEND_Q3_WORD1", 0, 32, ReadWrite, "This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.">,
    ], "Q3_WORD1 quick_sent register">,
    Register<"Q4_WORD0", 0x98, 32, [
      Field<"SEND_Q4_WORD0", 0, 32, ReadWrite, "This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.">,
    ], "Q4_WORD0 quick_sent register">,
    Register<"Q4_WORD1", 0x9c, 32, [
      Field<"SEND_Q4_WORD1", 0, 32, ReadWrite, "This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.">,
    ], "Q4_WORD1 quick_sent register">,
    Register<"Q5_WORD0", 0xa0, 32, [
      Field<"SEND_Q5_WORD0", 0, 32, ReadWrite, "This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.">,
    ], "Q5_WORD0 quick_sent register">,
    Register<"Q5_WORD1", 0xa4, 32, [
      Field<"SEND_Q5_WORD1", 0, 32, ReadWrite, "This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.">,
    ], "Q5_WORD1 quick_sent register">,
    Register<"Q6_WORD0", 0xa8, 32, [
      Field<"SEND_Q6_WORD0", 0, 32, ReadWrite, "This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.">,
    ], "Q6_WORD0 quick_sent register">,
    Register<"Q6_WORD1", 0xac, 32, [
      Field<"SEND_Q6_WORD1", 0, 32, ReadWrite, "This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.">,
    ], "Q6_WORD1 quick_sent register">,
    Register<"ESC_CONF0", 0xb0, 32, [
      Field<"SEPER_CHAR", 0, 8, ReadWrite, "This register is used to define separators to encode data packets. The default value is 0xC0.">,
      Field<"SEPER_ESC_CHAR0", 8, 8, ReadWrite, "This register is used to define the first character of SLIP escape sequence. The default value is 0xDB.">,
      Field<"SEPER_ESC_CHAR1", 16, 8, ReadWrite, "This register is used to define the second character of SLIP escape sequence. The default value is 0xDC.">,
    ], "Escape sequence configuration register 0">,
    Register<"ESC_CONF1", 0xb4, 32, [
      Field<"ESC_SEQ0", 0, 8, ReadWrite, "This register is used to define a character that need to be encoded. The default value is 0xDB that used as the first character of SLIP escape sequence.">,
      Field<"ESC_SEQ0_CHAR0", 8, 8, ReadWrite, "This register is used to define the first character of SLIP escape sequence. The default value is 0xDB.">,
      Field<"ESC_SEQ0_CHAR1", 16, 8, ReadWrite, "This register is used to define the second character of SLIP escape sequence. The default value is 0xDD.">,
    ], "Escape sequence configuration register 1">,
    Register<"ESC_CONF2", 0xb8, 32, [
      Field<"ESC_SEQ1", 0, 8, ReadWrite, "This register is used to define a character that need to be encoded. The default value is 0x11 that used as a flow control character.">,
      Field<"ESC_SEQ1_CHAR0", 8, 8, ReadWrite, "This register is used to define the first character of SLIP escape sequence. The default value is 0xDB.">,
      Field<"ESC_SEQ1_CHAR1", 16, 8, ReadWrite, "This register is used to define the second character of SLIP escape sequence. The default value is 0xDE.">,
    ], "Escape sequence configuration register 2">,
    Register<"ESC_CONF3", 0xbc, 32, [
      Field<"ESC_SEQ2", 0, 8, ReadWrite, "This register is used to define a character that need to be decoded. The default value is 0x13 that used as a flow control character.">,
      Field<"ESC_SEQ2_CHAR0", 8, 8, ReadWrite, "This register is used to define the first character of SLIP escape sequence. The default value is 0xDB.">,
      Field<"ESC_SEQ2_CHAR1", 16, 8, ReadWrite, "This register is used to define the second character of SLIP escape sequence. The default value is 0xDF.">,
    ], "Escape sequence configuration register 3">,
    Register<"PKT_THRES", 0xc0, 32, [
      Field<"PKT_THRS", 0, 13, ReadWrite, "This register is used to configure the maximum value of the packet length when UHCI_HEAD_EN is 0.">,
    ], "Configure register for packet length">,
    Register<"DATE", 0xfc, 32, [
      Field<"DATE", 0, 32, ReadWrite, "This is the version control register.">,
    ], "UHCI version control register">,
  ];
}

class UHCI0Instance<string Name, int Base> : PeripheralInstance<Name, Base, UHCI0Peripheral>;
def UHCI0 : UHCI0Instance<"UHCI0", 0x3f414000>;

#endif // _PERIPHERALS_UHCI0_TD
