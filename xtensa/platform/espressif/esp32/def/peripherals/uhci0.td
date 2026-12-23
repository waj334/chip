#ifndef _PERIPHERALS_UHCI0_TD
#define _PERIPHERALS_UHCI0_TD

include "base.td"

def UHCI0Peripheral : PeripheralType<"UHCI0", "Universal Host Controller Interface 0"> {
  let accessWidth = 32;
  let registers = [
    Register<"CONF0", 0x0, 32, [
      Field<"IN_RST", 0, 1, ReadWrite, "Set this bit to reset in link operations.">,
      Field<"OUT_RST", 1, 1, ReadWrite, "Set this bit to reset out link operations.">,
      Field<"AHBM_FIFO_RST", 2, 1, ReadWrite, "Set this bit to reset dma ahb fifo.">,
      Field<"AHBM_RST", 3, 1, ReadWrite, "Set this bit to reset dma ahb interface.">,
      Field<"IN_LOOP_TEST", 4, 1, ReadWrite, "Set this bit to enable loop test for in links.">,
      Field<"OUT_LOOP_TEST", 5, 1, ReadWrite, "Set this bit to enable loop test for out links.">,
      Field<"OUT_AUTO_WRBACK", 6, 1, ReadWrite, "when in link's length is 0 go on to use the next in link automatically.">,
      Field<"OUT_NO_RESTART_CLR", 7, 1, ReadWrite, "don't use">,
      Field<"OUT_EOF_MODE", 8, 1, ReadWrite, "Set this bit to produce eof after DMA pops all data clear this bit to produce eof after DMA pushes all data">,
      Field<"UART0_CE", 9, 1, ReadWrite, "Set this bit to use UART to transmit or receive data.">,
      Field<"UART1_CE", 10, 1, ReadWrite, "Set this bit to use UART1 to transmit or receive data.">,
      Field<"UART2_CE", 11, 1, ReadWrite, "Set this bit to use UART2 to transmit or receive data.">,
      Field<"OUTDSCR_BURST_EN", 12, 1, ReadWrite, "Set this bit to enable DMA in links to use burst mode.">,
      Field<"INDSCR_BURST_EN", 13, 1, ReadWrite, "Set this bit to enable DMA out links to use burst mode.">,
      Field<"OUT_DATA_BURST_EN", 14, 1, ReadWrite, "Set this bit to enable DMA burst MODE">,
      Field<"MEM_TRANS_EN", 15, 1, ReadWrite>,
      Field<"SEPER_EN", 16, 1, ReadWrite, "Set this bit to use special char to separate the data frame.">,
      Field<"HEAD_EN", 17, 1, ReadWrite, "Set this bit to enable to use head packet before the data frame.">,
      Field<"CRC_REC_EN", 18, 1, ReadWrite, "Set this bit to enable receiver''s ability of crc calculation when crc_en bit in head packet is 1 then there will be crc bytes after data_frame">,
      Field<"UART_IDLE_EOF_EN", 19, 1, ReadWrite, "Set this bit to enable to use idle time when the idle time after data frame is satisfied this means the end of a data frame.">,
      Field<"LEN_EOF_EN", 20, 1, ReadWrite, "Set this bit to enable to use packet_len in packet head when the received data is equal to packet_len this means the end of a data frame.">,
      Field<"ENCODE_CRC_EN", 21, 1, ReadWrite, "Set this bit to enable crc calculation for data frame when bit6 in the head packet is 1.">,
      Field<"CLK_EN", 22, 1, ReadWrite, "Set this bit to enable clock-gating for read or write registers.">,
      Field<"UART_RX_BRK_EOF_EN", 23, 1, ReadWrite, "Set this bit to enable to use brk char as the end of a data frame.">,
    ], "">,
    Register<"INT_RAW", 0x4, 32, [
      Field<"RX_START_INT_RAW", 0, 1, Read, "when a separator char has been send it will produce uhci_rx_start_int interrupt.">,
      Field<"TX_START_INT_RAW", 1, 1, Read, "when DMA detects a separator char it will produce uhci_tx_start_int interrupt.">,
      Field<"RX_HUNG_INT_RAW", 2, 1, Read, "when DMA takes a lot of time to receive a data it will produce uhci_rx_hung_int interrupt.">,
      Field<"TX_HUNG_INT_RAW", 3, 1, Read, "when DMA takes a lot of time to read a data from RAM it will produce uhci_tx_hung_int interrupt.">,
      Field<"IN_DONE_INT_RAW", 4, 1, Read, "when a in link descriptor has been completed it will produce uhci_in_done_int interrupt.">,
      Field<"IN_SUC_EOF_INT_RAW", 5, 1, Read, "when a data packet has been received it will produce uhci_in_suc_eof_int interrupt.">,
      Field<"IN_ERR_EOF_INT_RAW", 6, 1, Read, "when there are some errors about eof in in link descriptor it will produce uhci_in_err_eof_int interrupt.">,
      Field<"OUT_DONE_INT_RAW", 7, 1, Read, "when a out link descriptor is completed it will produce uhci_out_done_int interrupt.">,
      Field<"OUT_EOF_INT_RAW", 8, 1, Read, "when the current descriptor's eof bit is 1 it will produce uhci_out_eof_int interrupt.">,
      Field<"IN_DSCR_ERR_INT_RAW", 9, 1, Read, "when there are some errors about the out link descriptor it will produce uhci_in_dscr_err_int interrupt.">,
      Field<"OUT_DSCR_ERR_INT_RAW", 10, 1, Read, "when there are some errors about the in link descriptor it will produce uhci_out_dscr_err_int interrupt.">,
      Field<"IN_DSCR_EMPTY_INT_RAW", 11, 1, Read, "when there are not enough in links for DMA it will produce uhci_in_dscr_err_int interrupt.">,
      Field<"OUTLINK_EOF_ERR_INT_RAW", 12, 1, Read, "when there are some errors about eof in outlink descriptor it will produce uhci_outlink_eof_err_int interrupt.">,
      Field<"OUT_TOTAL_EOF_INT_RAW", 13, 1, Read, "When all data have been send it will produce uhci_out_total_eof_int interrupt.">,
      Field<"SEND_S_Q_INT_RAW", 14, 1, Read, "When use single send registers to send a short packets it will produce this interrupt when dma has send the short packet.">,
      Field<"SEND_A_Q_INT_RAW", 15, 1, Read, "When use always_send registers to send a series of short packets it will produce this interrupt when dma has send the short packet.">,
      Field<"DMA_INFIFO_FULL_WM_INT_RAW", 16, 1, Read>,
    ], "">,
    Register<"INT_ST", 0x8, 32, [
      Field<"RX_START_INT_ST", 0, 1, Read>,
      Field<"TX_START_INT_ST", 1, 1, Read>,
      Field<"RX_HUNG_INT_ST", 2, 1, Read>,
      Field<"TX_HUNG_INT_ST", 3, 1, Read>,
      Field<"IN_DONE_INT_ST", 4, 1, Read>,
      Field<"IN_SUC_EOF_INT_ST", 5, 1, Read>,
      Field<"IN_ERR_EOF_INT_ST", 6, 1, Read>,
      Field<"OUT_DONE_INT_ST", 7, 1, Read>,
      Field<"OUT_EOF_INT_ST", 8, 1, Read>,
      Field<"IN_DSCR_ERR_INT_ST", 9, 1, Read>,
      Field<"OUT_DSCR_ERR_INT_ST", 10, 1, Read>,
      Field<"IN_DSCR_EMPTY_INT_ST", 11, 1, Read>,
      Field<"OUTLINK_EOF_ERR_INT_ST", 12, 1, Read>,
      Field<"OUT_TOTAL_EOF_INT_ST", 13, 1, Read>,
      Field<"SEND_S_Q_INT_ST", 14, 1, Read>,
      Field<"SEND_A_Q_INT_ST", 15, 1, Read>,
      Field<"DMA_INFIFO_FULL_WM_INT_ST", 16, 1, Read>,
    ], "">,
    Register<"INT_ENA", 0xc, 32, [
      Field<"RX_START_INT_ENA", 0, 1, ReadWrite>,
      Field<"TX_START_INT_ENA", 1, 1, ReadWrite>,
      Field<"RX_HUNG_INT_ENA", 2, 1, ReadWrite>,
      Field<"TX_HUNG_INT_ENA", 3, 1, ReadWrite>,
      Field<"IN_DONE_INT_ENA", 4, 1, ReadWrite>,
      Field<"IN_SUC_EOF_INT_ENA", 5, 1, ReadWrite>,
      Field<"IN_ERR_EOF_INT_ENA", 6, 1, ReadWrite>,
      Field<"OUT_DONE_INT_ENA", 7, 1, ReadWrite>,
      Field<"OUT_EOF_INT_ENA", 8, 1, ReadWrite>,
      Field<"IN_DSCR_ERR_INT_ENA", 9, 1, ReadWrite>,
      Field<"OUT_DSCR_ERR_INT_ENA", 10, 1, ReadWrite>,
      Field<"IN_DSCR_EMPTY_INT_ENA", 11, 1, ReadWrite>,
      Field<"OUTLINK_EOF_ERR_INT_ENA", 12, 1, ReadWrite>,
      Field<"OUT_TOTAL_EOF_INT_ENA", 13, 1, ReadWrite>,
      Field<"SEND_S_Q_INT_ENA", 14, 1, ReadWrite>,
      Field<"SEND_A_Q_INT_ENA", 15, 1, ReadWrite>,
      Field<"DMA_INFIFO_FULL_WM_INT_ENA", 16, 1, ReadWrite>,
    ], "">,
    Register<"INT_CLR", 0x10, 32, [
      Field<"RX_START_INT_CLR", 0, 1, Write>,
      Field<"TX_START_INT_CLR", 1, 1, Write>,
      Field<"RX_HUNG_INT_CLR", 2, 1, Write>,
      Field<"TX_HUNG_INT_CLR", 3, 1, Write>,
      Field<"IN_DONE_INT_CLR", 4, 1, Write>,
      Field<"IN_SUC_EOF_INT_CLR", 5, 1, Write>,
      Field<"IN_ERR_EOF_INT_CLR", 6, 1, Write>,
      Field<"OUT_DONE_INT_CLR", 7, 1, Write>,
      Field<"OUT_EOF_INT_CLR", 8, 1, Write>,
      Field<"IN_DSCR_ERR_INT_CLR", 9, 1, Write>,
      Field<"OUT_DSCR_ERR_INT_CLR", 10, 1, Write>,
      Field<"IN_DSCR_EMPTY_INT_CLR", 11, 1, Write>,
      Field<"OUTLINK_EOF_ERR_INT_CLR", 12, 1, Write>,
      Field<"OUT_TOTAL_EOF_INT_CLR", 13, 1, Write>,
      Field<"SEND_S_Q_INT_CLR", 14, 1, Write>,
      Field<"SEND_A_Q_INT_CLR", 15, 1, Write>,
      Field<"DMA_INFIFO_FULL_WM_INT_CLR", 16, 1, Write>,
    ], "">,
    Register<"DMA_OUT_STATUS", 0x14, 32, [
      Field<"OUT_FULL", 0, 1, Read, "1:DMA out link descriptor's fifo is full.">,
      Field<"OUT_EMPTY", 1, 1, Read, "1:DMA in link descriptor's fifo is empty.">,
    ], "">,
    Register<"DMA_OUT_PUSH", 0x18, 32, [
      Field<"OUTFIFO_WDATA", 0, 9, ReadWrite, "This is the data need to be pushed into out link descriptor's fifo.">,
      Field<"OUTFIFO_PUSH", 16, 1, ReadWrite, "Set this bit to push data in out link descriptor's fifo.">,
    ], "">,
    Register<"DMA_IN_STATUS", 0x1c, 32, [
      Field<"IN_FULL", 0, 1, Read>,
      Field<"IN_EMPTY", 1, 1, Read>,
      Field<"RX_ERR_CAUSE", 4, 3, Read, "This register stores the errors caused in out link descriptor's data packet.">,
    ], "">,
    Register<"DMA_IN_POP", 0x20, 32, [
      Field<"INFIFO_RDATA", 0, 12, Read, "This register stores the data pop from in link descriptor's fifo.">,
      Field<"INFIFO_POP", 16, 1, ReadWrite, "Set this bit to pop data in in link descriptor's fifo.">,
    ], "">,
    Register<"DMA_OUT_LINK", 0x24, 32, [
      Field<"OUTLINK_ADDR", 0, 20, ReadWrite, "This register stores the least 20 bits of the first out link descriptor's address.">,
      Field<"OUTLINK_STOP", 28, 1, ReadWrite, "Set this bit to stop dealing with the out link descriptors.">,
      Field<"OUTLINK_START", 29, 1, ReadWrite, "Set this bit to start dealing with the out link descriptors.">,
      Field<"OUTLINK_RESTART", 30, 1, ReadWrite, "Set this bit to mount on new out link descriptors">,
      Field<"OUTLINK_PARK", 31, 1, Read, "1£º the out link descriptor's fsm is in idle state. 0:the out link descriptor's fsm is working.">,
    ], "">,
    Register<"DMA_IN_LINK", 0x28, 32, [
      Field<"INLINK_ADDR", 0, 20, ReadWrite, "This register stores the least 20 bits of the first in link descriptor's address.">,
      Field<"INLINK_AUTO_RET", 20, 1, ReadWrite, "1:when a packet is wrong in link descriptor returns to the descriptor which is lately used.">,
      Field<"INLINK_STOP", 28, 1, ReadWrite, "Set this bit to stop dealing with the in link descriptors.">,
      Field<"INLINK_START", 29, 1, ReadWrite, "Set this bit to start dealing with the in link descriptors.">,
      Field<"INLINK_RESTART", 30, 1, ReadWrite, "Set this bit to mount on new in link descriptors">,
      Field<"INLINK_PARK", 31, 1, Read, "1:the in link descriptor's fsm is in idle state. 0:the in link descriptor's fsm is working">,
    ], "">,
    Register<"CONF1", 0x2c, 32, [
      Field<"CHECK_SUM_EN", 0, 1, ReadWrite, "Set this bit to enable decoder to check check_sum in packet header.">,
      Field<"CHECK_SEQ_EN", 1, 1, ReadWrite, "Set this bit to enable decoder to check seq num in packet header.">,
      Field<"CRC_DISABLE", 2, 1, ReadWrite, "Set this bit to disable crc calculation.">,
      Field<"SAVE_HEAD", 3, 1, ReadWrite, "Set this bit to save packet header .">,
      Field<"TX_CHECK_SUM_RE", 4, 1, ReadWrite, "Set this bit to enable hardware replace check_sum in packet header automatically.">,
      Field<"TX_ACK_NUM_RE", 5, 1, ReadWrite, "Set this bit to enable hardware replace ack num in packet header automatically.">,
      Field<"CHECK_OWNER", 6, 1, ReadWrite, "Set this bit to check the owner bit in link descriptor.">,
      Field<"WAIT_SW_START", 7, 1, ReadWrite, "Set this bit to enable software way to add packet header.">,
      Field<"SW_START", 8, 1, ReadWrite, "Set this bit to start inserting the packet header.">,
      Field<"DMA_INFIFO_FULL_THRS", 9, 12, ReadWrite, "when data amount in link descriptor's fifo is more than this register value it will produce uhci_dma_infifo_full_wm_int interrupt.">,
    ], "">,
    Register<"STATE0", 0x30, 32, [
      Field<"STATE0", 0, 32, Read>,
    ], "">,
    Register<"STATE1", 0x34, 32, [
      Field<"STATE1", 0, 32, Read>,
    ], "">,
    Register<"DMA_OUT_EOF_DES_ADDR", 0x38, 32, [
      Field<"OUT_EOF_DES_ADDR", 0, 32, Read, "This register stores the address of out link descriptoir when eof bit in this descriptor is 1.">,
    ], "">,
    Register<"DMA_IN_SUC_EOF_DES_ADDR", 0x3c, 32, [
      Field<"IN_SUC_EOF_DES_ADDR", 0, 32, Read, "This register stores the address of in link descriptor when eof bit in this descriptor is 1.">,
    ], "">,
    Register<"DMA_IN_ERR_EOF_DES_ADDR", 0x40, 32, [
      Field<"IN_ERR_EOF_DES_ADDR", 0, 32, Read, "This register stores the address of in link descriptor when there are some errors in this descriptor.">,
    ], "">,
    Register<"DMA_OUT_EOF_BFR_DES_ADDR", 0x44, 32, [
      Field<"OUT_EOF_BFR_DES_ADDR", 0, 32, Read, "This register stores the address of out link descriptor when there are some errors in this descriptor.">,
    ], "">,
    Register<"AHB_TEST", 0x48, 32, [
      Field<"AHB_TESTMODE", 0, 3, ReadWrite, "bit2 is ahb bus test enable ,bit1 is used to choose wrtie(1) or read(0) mode. bit0 is used to choose test only once(1) or continue(0)">,
      Field<"AHB_TESTADDR", 4, 2, ReadWrite, "The two bits represent ahb bus address bit[20:19]">,
    ], "">,
    Register<"DMA_IN_DSCR", 0x4c, 32, [
      Field<"INLINK_DSCR", 0, 32, Read, "The content of current in link descriptor's third dword">,
    ], "">,
    Register<"DMA_IN_DSCR_BF0", 0x50, 32, [
      Field<"INLINK_DSCR_BF0", 0, 32, Read, "The content of current in link descriptor's first dword">,
    ], "">,
    Register<"DMA_IN_DSCR_BF1", 0x54, 32, [
      Field<"INLINK_DSCR_BF1", 0, 32, Read, "The content of current in link descriptor's second dword">,
    ], "">,
    Register<"DMA_OUT_DSCR", 0x58, 32, [
      Field<"OUTLINK_DSCR", 0, 32, Read, "The content of current out link descriptor's third dword">,
    ], "">,
    Register<"DMA_OUT_DSCR_BF0", 0x5c, 32, [
      Field<"OUTLINK_DSCR_BF0", 0, 32, Read, "The content of current out link descriptor's first dword">,
    ], "">,
    Register<"DMA_OUT_DSCR_BF1", 0x60, 32, [
      Field<"OUTLINK_DSCR_BF1", 0, 32, Read, "The content of current out link descriptor's second dword">,
    ], "">,
    Register<"ESCAPE_CONF", 0x64, 32, [
      Field<"TX_C0_ESC_EN", 0, 1, ReadWrite, "Set this bit to enable 0xc0 char decode when DMA receives data.">,
      Field<"TX_DB_ESC_EN", 1, 1, ReadWrite, "Set this bit to enable 0xdb char decode when DMA receives data.">,
      Field<"TX_11_ESC_EN", 2, 1, ReadWrite, "Set this bit to enable flow control char 0x11 decode when DMA receives data.">,
      Field<"TX_13_ESC_EN", 3, 1, ReadWrite, "Set this bit to enable flow control char 0x13 decode when DMA receives data.">,
      Field<"RX_C0_ESC_EN", 4, 1, ReadWrite, "Set this bit to enable 0xc0 char replace when DMA sends data.">,
      Field<"RX_DB_ESC_EN", 5, 1, ReadWrite, "Set this bit to enable 0xdb char replace when DMA sends data.">,
      Field<"RX_11_ESC_EN", 6, 1, ReadWrite, "Set this bit to enable flow control char 0x11 replace when DMA sends data.">,
      Field<"RX_13_ESC_EN", 7, 1, ReadWrite, "Set this bit to enable flow control char 0x13 replace when DMA sends data.">,
    ], "">,
    Register<"HUNG_CONF", 0x68, 32, [
      Field<"TXFIFO_TIMEOUT", 0, 8, ReadWrite, "This register stores the timeout value.when DMA takes more time than this register value to receive a data it will produce uhci_tx_hung_int interrupt.">,
      Field<"TXFIFO_TIMEOUT_SHIFT", 8, 3, ReadWrite, "The tick count is cleared when its value >=(17'd8000>>reg_txfifo_timeout_shift)">,
      Field<"TXFIFO_TIMEOUT_ENA", 11, 1, ReadWrite, "The enable bit for txfifo receive data timeout">,
      Field<"RXFIFO_TIMEOUT", 12, 8, ReadWrite, "This register stores the timeout value.when DMA takes more time than this register value to read a data from RAM it will produce uhci_rx_hung_int interrupt.">,
      Field<"RXFIFO_TIMEOUT_SHIFT", 20, 3, ReadWrite, "The tick count is cleared when its value >=(17'd8000>>reg_rxfifo_timeout_shift)">,
      Field<"RXFIFO_TIMEOUT_ENA", 23, 1, ReadWrite, "This is the enable bit for DMA send data timeout">,
    ], "">,
    Register<"ACK_NUM", 0x6c, 32, [], "">,
    Register<"RX_HEAD", 0x70, 32, [
      Field<"RX_HEAD", 0, 32, Read, "This register stores the packet header received by DMA">,
    ], "">,
    Register<"QUICK_SENT", 0x74, 32, [
      Field<"SINGLE_SEND_NUM", 0, 3, ReadWrite, "The bits are used to choose which short packet">,
      Field<"SINGLE_SEND_EN", 3, 1, ReadWrite, "Set this bit to enable send a short packet">,
      Field<"ALWAYS_SEND_NUM", 4, 3, ReadWrite, "The bits are used to choose which short packet">,
      Field<"ALWAYS_SEND_EN", 7, 1, ReadWrite, "Set this bit to enable continuously send the same short packet">,
    ], "">,
    Register<"Q0_WORD0", 0x78, 32, [
      Field<"SEND_Q0_WORD0", 0, 32, ReadWrite, "This register stores the content of short packet's first dword">,
    ], "">,
    Register<"Q0_WORD1", 0x7c, 32, [
      Field<"SEND_Q0_WORD1", 0, 32, ReadWrite, "This register stores the content of short packet's second dword">,
    ], "">,
    Register<"Q1_WORD0", 0x80, 32, [
      Field<"SEND_Q1_WORD0", 0, 32, ReadWrite, "This register stores the content of short packet's first dword">,
    ], "">,
    Register<"Q1_WORD1", 0x84, 32, [
      Field<"SEND_Q1_WORD1", 0, 32, ReadWrite, "This register stores the content of short packet's second dword">,
    ], "">,
    Register<"Q2_WORD0", 0x88, 32, [
      Field<"SEND_Q2_WORD0", 0, 32, ReadWrite, "This register stores the content of short packet's first dword">,
    ], "">,
    Register<"Q2_WORD1", 0x8c, 32, [
      Field<"SEND_Q2_WORD1", 0, 32, ReadWrite, "This register stores the content of short packet's second dword">,
    ], "">,
    Register<"Q3_WORD0", 0x90, 32, [
      Field<"SEND_Q3_WORD0", 0, 32, ReadWrite, "This register stores the content of short packet's first dword">,
    ], "">,
    Register<"Q3_WORD1", 0x94, 32, [
      Field<"SEND_Q3_WORD1", 0, 32, ReadWrite, "This register stores the content of short packet's second dword">,
    ], "">,
    Register<"Q4_WORD0", 0x98, 32, [
      Field<"SEND_Q4_WORD0", 0, 32, ReadWrite, "This register stores the content of short packet's first dword">,
    ], "">,
    Register<"Q4_WORD1", 0x9c, 32, [
      Field<"SEND_Q4_WORD1", 0, 32, ReadWrite, "This register stores the content of short packet's second dword">,
    ], "">,
    Register<"Q5_WORD0", 0xa0, 32, [
      Field<"SEND_Q5_WORD0", 0, 32, ReadWrite, "This register stores the content of short packet's first dword">,
    ], "">,
    Register<"Q5_WORD1", 0xa4, 32, [
      Field<"SEND_Q5_WORD1", 0, 32, ReadWrite, "This register stores the content of short packet's second dword">,
    ], "">,
    Register<"Q6_WORD0", 0xa8, 32, [
      Field<"SEND_Q6_WORD0", 0, 32, ReadWrite, "This register stores the content of short packet's first dword">,
    ], "">,
    Register<"Q6_WORD1", 0xac, 32, [
      Field<"SEND_Q6_WORD1", 0, 32, ReadWrite, "This register stores the content of short packet's second dword">,
    ], "">,
    Register<"ESC_CONF0", 0xb0, 32, [
      Field<"SEPER_CHAR", 0, 8, ReadWrite, "This register stores the seperator char seperator char is used to seperate the data frame.">,
      Field<"SEPER_ESC_CHAR0", 8, 8, ReadWrite, "This register stores thee first char used to replace seperator char in data.">,
      Field<"SEPER_ESC_CHAR1", 16, 8, ReadWrite, "This register stores the second char used to replace seperator char in data . 0xdc 0xdb replace 0xc0 by default.">,
    ], "">,
    Register<"ESC_CONF1", 0xb4, 32, [
      Field<"ESC_SEQ0", 0, 8, ReadWrite, "This register stores the first substitute char used to replace the seperator char.">,
      Field<"ESC_SEQ0_CHAR0", 8, 8, ReadWrite, "This register stores the first char used to replace reg_esc_seq0 in data.">,
      Field<"ESC_SEQ0_CHAR1", 16, 8, ReadWrite, "This register stores the second char used to replace the reg_esc_seq0 in data">,
    ], "">,
    Register<"ESC_CONF2", 0xb8, 32, [
      Field<"ESC_SEQ1", 0, 8, ReadWrite, "This register stores the flow control char to turn on the flow_control">,
      Field<"ESC_SEQ1_CHAR0", 8, 8, ReadWrite, "This register stores the first char used to replace the reg_esc_seq1 in data.">,
      Field<"ESC_SEQ1_CHAR1", 16, 8, ReadWrite, "This register stores the second char used to replace the reg_esc_seq1 in data.">,
    ], "">,
    Register<"ESC_CONF3", 0xbc, 32, [
      Field<"ESC_SEQ2", 0, 8, ReadWrite, "This register stores the flow_control char to turn off the flow_control">,
      Field<"ESC_SEQ2_CHAR0", 8, 8, ReadWrite, "This register stores the first char used to replace the reg_esc_seq2 in data.">,
      Field<"ESC_SEQ2_CHAR1", 16, 8, ReadWrite, "This register stores the second char used to replace the reg_esc_seq2 in data.">,
    ], "">,
    Register<"PKT_THRES", 0xc0, 32, [
      Field<"PKT_THRS", 0, 13, ReadWrite, "when the amount of packet payload is greater than this value the process of receiving data is done.">,
    ], "">,
    Register<"DATE", 0xfc, 32, [
      Field<"DATE", 0, 32, ReadWrite, "version information">,
    ], "">,
  ];
}

class UHCI0Instance<string Name, int Base> : PeripheralInstance<Name, Base, UHCI0Peripheral>;
def UHCI1 : UHCI0Instance<"UHCI1", 0x3ff4c000>;
def UHCI0 : UHCI0Instance<"UHCI0", 0x3ff54000>;

#endif // _PERIPHERALS_UHCI0_TD
