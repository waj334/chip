#ifndef _PERIPHERALS_UHCI0_TD
#define _PERIPHERALS_UHCI0_TD

include "base.td"

def UHCI0Peripheral : PeripheralType<"UHCI0", "Universal Host Controller Interface 0"> {
  let accessWidth = 32;
  let registers = [
    Register<"CONF0", 0x0, 32, [
      Field<"TX_RST", 0, 1, ReadWrite, "Write 1, then write 0 to this bit to reset decode state machine.">,
      Field<"RX_RST", 1, 1, ReadWrite, "Write 1, then write 0 to this bit to reset encode state machine.">,
      Field<"UART0_CE", 2, 1, ReadWrite, "Set this bit to link up HCI and UART0.">,
      Field<"UART1_CE", 3, 1, ReadWrite, "Set this bit to link up HCI and UART1.">,
      Field<"UART2_CE", 4, 1, ReadWrite, "Set this bit to link up HCI and UART2.">,
      Field<"SEPER_EN", 5, 1, ReadWrite, "Set this bit to separate the data frame using a special char.">,
      Field<"HEAD_EN", 6, 1, ReadWrite, "Set this bit to encode the data packet with a formatting header.">,
      Field<"CRC_REC_EN", 7, 1, ReadWrite, "Set this bit to enable UHCI to receive the 16 bit CRC.">,
      Field<"UART_IDLE_EOF_EN", 8, 1, ReadWrite, "If this bit is set to 1, UHCI will end the payload receiving process when UART has been in idle state.">,
      Field<"LEN_EOF_EN", 9, 1, ReadWrite, "If this bit is set to 1, UHCI decoder receiving payload data is end when the receiving byte count has reached the specified value. The value is payload length indicated by UHCI packet header when UHCI_HEAD_EN is 1 or the value is configuration value when UHCI_HEAD_EN is 0. If this bit is set to 0, UHCI decoder receiving payload data is end when 0xc0 is received.">,
      Field<"ENCODE_CRC_EN", 10, 1, ReadWrite, "Set this bit to enable data integrity checking by appending a 16 bit CCITT-CRC to end of the payload.">,
      Field<"CLK_EN", 11, 1, ReadWrite, "1'b1: Force clock on for register. 1'b0: Support clock only when application writes registers.">,
      Field<"UART_RX_BRK_EOF_EN", 12, 1, ReadWrite, "If this bit is set to 1, UHCI will end payload receive process when NULL frame is received by UART.">,
    ], "UHCI configuration register">,
    Register<"INT_RAW", 0x4, 32, [
      Field<"RX_START_INT_RAW", 0, 1, ReadWrite, "This is the interrupt raw bit. Triggered when a separator char has been sent.">,
      Field<"TX_START_INT_RAW", 1, 1, ReadWrite, "This is the interrupt raw bit. Triggered when UHCI detects a separator char.">,
      Field<"RX_HUNG_INT_RAW", 2, 1, ReadWrite, "This is the interrupt raw bit. Triggered when UHCI takes more time to receive data than configure value.">,
      Field<"TX_HUNG_INT_RAW", 3, 1, ReadWrite, "This is the interrupt raw bit. Triggered when UHCI takes more time to read data from RAM than the configured value.">,
      Field<"SEND_S_REG_Q_INT_RAW", 4, 1, ReadWrite, "This is the interrupt raw bit. Triggered when UHCI has sent out a short packet using single_send registers.">,
      Field<"SEND_A_REG_Q_INT_RAW", 5, 1, ReadWrite, "This is the interrupt raw bit. Triggered when UHCI has sent out a short packet using always_send registers.">,
      Field<"OUT_EOF_INT_RAW", 6, 1, ReadWrite, "This is the interrupt raw bit. Triggered when there are some errors in EOF in the transmit data.">,
      Field<"APP_CTRL0_INT_RAW", 7, 1, ReadWrite, "This is the interrupt raw bit. Triggered when set UHCI_APP_CTRL0_IN_SET.">,
      Field<"APP_CTRL1_INT_RAW", 8, 1, ReadWrite, "This is the interrupt raw bit. Triggered when set UHCI_APP_CTRL1_IN_SET.">,
    ], "Raw interrupt status">,
    Register<"INT_ST", 0x8, 32, [
      Field<"RX_START_INT_ST", 0, 1, Read, "This is the masked interrupt bit for UHCI_RX_START_INT interrupt when UHCI_RX_START_INT_ENA is set to 1.">,
      Field<"TX_START_INT_ST", 1, 1, Read, "This is the masked interrupt bit for UHCI_TX_START_INT interrupt when UHCI_TX_START_INT_ENA is set to 1.">,
      Field<"RX_HUNG_INT_ST", 2, 1, Read, "This is the masked interrupt bit for UHCI_RX_HUNG_INT interrupt when UHCI_RX_HUNG_INT_ENA is set to 1.">,
      Field<"TX_HUNG_INT_ST", 3, 1, Read, "This is the masked interrupt bit for UHCI_TX_HUNG_INT interrupt when UHCI_TX_HUNG_INT_ENA is set to 1.">,
      Field<"SEND_S_REG_Q_INT_ST", 4, 1, Read, "This is the masked interrupt bit for UHCI_SEND_S_REQ_Q_INT interrupt when UHCI_SEND_S_REQ_Q_INT_ENA is set to 1.">,
      Field<"SEND_A_REG_Q_INT_ST", 5, 1, Read, "This is the masked interrupt bit for UHCI_SEND_A_REQ_Q_INT interrupt when UHCI_SEND_A_REQ_Q_INT_ENA is set to 1.">,
      Field<"OUTLINK_EOF_ERR_INT_ST", 6, 1, Read, "This is the masked interrupt bit for UHCI_OUTLINK_EOF_ERR_INT interrupt when UHCI_OUTLINK_EOF_ERR_INT_ENA is set to 1.">,
      Field<"APP_CTRL0_INT_ST", 7, 1, Read, "This is the masked interrupt bit for UHCI_APP_CTRL0_INT interrupt when UHCI_APP_CTRL0_INT_ENA is set to 1.">,
      Field<"APP_CTRL1_INT_ST", 8, 1, Read, "This is the masked interrupt bit for UHCI_APP_CTRL1_INT interrupt when UHCI_APP_CTRL1_INT_ENA is set to 1.">,
    ], "Masked interrupt status">,
    Register<"INT_ENA", 0xc, 32, [
      Field<"RX_START_INT_ENA", 0, 1, ReadWrite, "This is the interrupt enable bit for UHCI_RX_START_INT interrupt.">,
      Field<"TX_START_INT_ENA", 1, 1, ReadWrite, "This is the interrupt enable bit for UHCI_TX_START_INT interrupt.">,
      Field<"RX_HUNG_INT_ENA", 2, 1, ReadWrite, "This is the interrupt enable bit for UHCI_RX_HUNG_INT interrupt.">,
      Field<"TX_HUNG_INT_ENA", 3, 1, ReadWrite, "This is the interrupt enable bit for UHCI_TX_HUNG_INT interrupt.">,
      Field<"SEND_S_REG_Q_INT_ENA", 4, 1, ReadWrite, "This is the interrupt enable bit for UHCI_SEND_S_REQ_Q_INT interrupt.">,
      Field<"SEND_A_REG_Q_INT_ENA", 5, 1, ReadWrite, "This is the interrupt enable bit for UHCI_SEND_A_REQ_Q_INT interrupt.">,
      Field<"OUTLINK_EOF_ERR_INT_ENA", 6, 1, ReadWrite, "This is the interrupt enable bit for UHCI_OUTLINK_EOF_ERR_INT interrupt.">,
      Field<"APP_CTRL0_INT_ENA", 7, 1, ReadWrite, "This is the interrupt enable bit for UHCI_APP_CTRL0_INT interrupt.">,
      Field<"APP_CTRL1_INT_ENA", 8, 1, ReadWrite, "This is the interrupt enable bit for UHCI_APP_CTRL1_INT interrupt.">,
    ], "Interrupt enable bits">,
    Register<"INT_CLR", 0x10, 32, [
      Field<"RX_START_INT_CLR", 0, 1, Write, "Set this bit to clear UHCI_RX_START_INT interrupt.">,
      Field<"TX_START_INT_CLR", 1, 1, Write, "Set this bit to clear UHCI_TX_START_INT interrupt.">,
      Field<"RX_HUNG_INT_CLR", 2, 1, Write, "Set this bit to clear UHCI_RX_HUNG_INT interrupt.">,
      Field<"TX_HUNG_INT_CLR", 3, 1, Write, "Set this bit to clear UHCI_TX_HUNG_INT interrupt.">,
      Field<"SEND_S_REG_Q_INT_CLR", 4, 1, Write, "Set this bit to clear UHCI_SEND_S_REQ_Q_INT interrupt.">,
      Field<"SEND_A_REG_Q_INT_CLR", 5, 1, Write, "Set this bit to clear UHCI_SEND_A_REQ_Q_INT interrupt.">,
      Field<"OUTLINK_EOF_ERR_INT_CLR", 6, 1, Write, "Set this bit to clear UHCI_OUTLINK_EOF_ERR_INT interrupt.">,
      Field<"APP_CTRL0_INT_CLR", 7, 1, Write, "Set this bit to clear UHCI_APP_CTRL0_INT interrupt.">,
      Field<"APP_CTRL1_INT_CLR", 8, 1, Write, "Set this bit to clear UHCI_APP_CTRL1_INT interrupt.">,
    ], "Interrupt clear bits">,
    Register<"APP_INT_SET", 0x14, 32, [
      Field<"APP_CTRL0_INT_SET", 0, 1, Write, "This bit is software interrupt trigger source of UHCI_APP_CTRL0_INT.">,
      Field<"APP_CTRL1_INT_SET", 1, 1, Write, "This bit is software interrupt trigger source of UHCI_APP_CTRL1_INT.">,
    ], "Software interrupt trigger source">,
    Register<"CONF1", 0x18, 32, [
      Field<"CHECK_SUM_EN", 0, 1, ReadWrite, "This is the enable bit to check header checksum when UHCI receives a data packet.">,
      Field<"CHECK_SEQ_EN", 1, 1, ReadWrite, "This is the enable bit to check sequence number when UHCI receives a data packet.">,
      Field<"CRC_DISABLE", 2, 1, ReadWrite, "Set this bit to support CRC calculation. Data Integrity Check Present bit in UHCI packet frame should be 1.">,
      Field<"SAVE_HEAD", 3, 1, ReadWrite, "Set this bit to save the packet header when HCI receives a data packet.">,
      Field<"TX_CHECK_SUM_RE", 4, 1, ReadWrite, "Set this bit to encode the data packet with a checksum.">,
      Field<"TX_ACK_NUM_RE", 5, 1, ReadWrite, "Set this bit to encode the data packet with an acknowledgment when a reliable packet is to be transmit.">,
      Field<"WAIT_SW_START", 7, 1, ReadWrite, "The uhci-encoder will jump to ST_SW_WAIT status if this register is set to 1.">,
      Field<"SW_START", 8, 1, ReadWrite, "If current UHCI_ENCODE_STATE is ST_SW_WAIT, the UHCI will start to send data packet out when this bit is set to 1.">,
    ], "UHCI configuration register">,
    Register<"STATE0", 0x1c, 32, [
      Field<"RX_ERR_CAUSE", 0, 3, Read, "This register indicates the error type when DMA has received a packet with error. 3'b001: Checksum error in HCI packet. 3'b010: Sequence number error in HCI packet. 3'b011: CRC bit error in HCI packet. 3'b100: 0xc0 is found but received HCI packet is not end. 3'b101: 0xc0 is not found when receiving HCI packet is end. 3'b110: CRC check error.">,
      Field<"DECODE_STATE", 3, 3, Read, "UHCI decoder status.">,
    ], "UHCI receive status">,
    Register<"STATE1", 0x20, 32, [
      Field<"ENCODE_STATE", 0, 3, Read, "UHCI encoder status.">,
    ], "UHCI transmit status">,
    Register<"ESCAPE_CONF", 0x24, 32, [
      Field<"TX_C0_ESC_EN", 0, 1, ReadWrite, "Set this bit to enable decoding char 0xc0 when DMA receives data.">,
      Field<"TX_DB_ESC_EN", 1, 1, ReadWrite, "Set this bit to enable decoding char 0xdb when DMA receives data.">,
      Field<"TX_11_ESC_EN", 2, 1, ReadWrite, "Set this bit to enable decoding flow control char 0x11 when DMA receives data.">,
      Field<"TX_13_ESC_EN", 3, 1, ReadWrite, "Set this bit to enable decoding flow control char 0x13 when DMA receives data.">,
      Field<"RX_C0_ESC_EN", 4, 1, ReadWrite, "Set this bit to enable replacing 0xc0 by special char when DMA sends data.">,
      Field<"RX_DB_ESC_EN", 5, 1, ReadWrite, "Set this bit to enable replacing 0xdb by special char when DMA sends data.">,
      Field<"RX_11_ESC_EN", 6, 1, ReadWrite, "Set this bit to enable replacing flow control char 0x11 by special char when DMA sends data.">,
      Field<"RX_13_ESC_EN", 7, 1, ReadWrite, "Set this bit to enable replacing flow control char 0x13 by special char when DMA sends data.">,
    ], "Escape character configuration">,
    Register<"HUNG_CONF", 0x28, 32, [
      Field<"TXFIFO_TIMEOUT", 0, 8, ReadWrite, "This register stores the timeout value. It will produce the UHCI_TX_HUNG_INT interrupt when DMA takes more time to receive data.">,
      Field<"TXFIFO_TIMEOUT_SHIFT", 8, 3, ReadWrite, "This register is used to configure the tick count maximum value.">,
      Field<"TXFIFO_TIMEOUT_ENA", 11, 1, ReadWrite, "This is the enable bit for Tx-FIFO receive-data timeout.">,
      Field<"RXFIFO_TIMEOUT", 12, 8, ReadWrite, "This register stores the timeout value. It will produce the UHCI_RX_HUNG_INT interrupt when DMA takes more time to read data from RAM.">,
      Field<"RXFIFO_TIMEOUT_SHIFT", 20, 3, ReadWrite, "This register is used to configure the tick count maximum value.">,
      Field<"RXFIFO_TIMEOUT_ENA", 23, 1, ReadWrite, "This is the enable bit for DMA send-data timeout.">,
    ], "Timeout configuration">,
    Register<"ACK_NUM", 0x2c, 32, [
      Field<"ACK_NUM", 0, 3, ReadWrite, "This ACK number used in software flow control.">,
      Field<"LOAD", 3, 1, Write, "Set this bit to 1, the value configured by UHCI_ACK_NUM would be loaded.">,
    ], "UHCI ACK number configuration">,
    Register<"RX_HEAD", 0x30, 32, [
      Field<"RX_HEAD", 0, 32, Read, "This register stores the header of the current received packet.">,
    ], "UHCI packet header register">,
    Register<"QUICK_SENT", 0x34, 32, [
      Field<"SINGLE_SEND_NUM", 0, 3, ReadWrite, "This register is used to specify the single_send register.">,
      Field<"SINGLE_SEND_EN", 3, 1, ReadWrite, "Set this bit to enable single_send mode to send short packet.">,
      Field<"ALWAYS_SEND_NUM", 4, 3, ReadWrite, "This register is used to specify the always_send register.">,
      Field<"ALWAYS_SEND_EN", 7, 1, ReadWrite, "Set this bit to enable always_send mode to send short packet.">,
    ], "UHCI quick send configuration register">,
    Register<"REG_Q0_WORD0", 0x38, 32, [
      Field<"SEND_Q0_WORD0", 0, 32, ReadWrite, "This register is used as a quick_sent register when specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.">,
    ], "Q0_WORD0 quick_sent register">,
    Register<"REG_Q0_WORD1", 0x3c, 32, [
      Field<"SEND_Q0_WORD1", 0, 32, ReadWrite, "This register is used as a quick_sent register when specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.">,
    ], "Q0_WORD1 quick_sent register">,
    Register<"REG_Q1_WORD0", 0x40, 32, [
      Field<"SEND_Q1_WORD0", 0, 32, ReadWrite, "This register is used as a quick_sent register when specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.">,
    ], "Q1_WORD0 quick_sent register">,
    Register<"REG_Q1_WORD1", 0x44, 32, [
      Field<"SEND_Q1_WORD1", 0, 32, ReadWrite, "This register is used as a quick_sent register when specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.">,
    ], "Q1_WORD1 quick_sent register">,
    Register<"REG_Q2_WORD0", 0x48, 32, [
      Field<"SEND_Q2_WORD0", 0, 32, ReadWrite, "This register is used as a quick_sent register when specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.">,
    ], "Q2_WORD0 quick_sent register">,
    Register<"REG_Q2_WORD1", 0x4c, 32, [
      Field<"SEND_Q2_WORD1", 0, 32, ReadWrite, "This register is used as a quick_sent register when specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.">,
    ], "Q2_WORD1 quick_sent register">,
    Register<"REG_Q3_WORD0", 0x50, 32, [
      Field<"SEND_Q3_WORD0", 0, 32, ReadWrite, "This register is used as a quick_sent register when specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.">,
    ], "Q3_WORD0 quick_sent register">,
    Register<"REG_Q3_WORD1", 0x54, 32, [
      Field<"SEND_Q3_WORD1", 0, 32, ReadWrite, "This register is used as a quick_sent register when specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.">,
    ], "Q3_WORD1 quick_sent register">,
    Register<"REG_Q4_WORD0", 0x58, 32, [
      Field<"SEND_Q4_WORD0", 0, 32, ReadWrite, "This register is used as a quick_sent register when specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.">,
    ], "Q4_WORD0 quick_sent register">,
    Register<"REG_Q4_WORD1", 0x5c, 32, [
      Field<"SEND_Q4_WORD1", 0, 32, ReadWrite, "This register is used as a quick_sent register when specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.">,
    ], "Q4_WORD1 quick_sent register">,
    Register<"REG_Q5_WORD0", 0x60, 32, [
      Field<"SEND_Q5_WORD0", 0, 32, ReadWrite, "This register is used as a quick_sent register when specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.">,
    ], "Q5_WORD0 quick_sent register">,
    Register<"REG_Q5_WORD1", 0x64, 32, [
      Field<"SEND_Q5_WORD1", 0, 32, ReadWrite, "This register is used as a quick_sent register when specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.">,
    ], "Q5_WORD1 quick_sent register">,
    Register<"REG_Q6_WORD0", 0x68, 32, [
      Field<"SEND_Q6_WORD0", 0, 32, ReadWrite, "This register is used as a quick_sent register when specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.">,
    ], "Q6_WORD0 quick_sent register">,
    Register<"REG_Q6_WORD1", 0x6c, 32, [
      Field<"SEND_Q6_WORD1", 0, 32, ReadWrite, "This register is used as a quick_sent register when specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.">,
    ], "Q6_WORD1 quick_sent register">,
    Register<"ESC_CONF0", 0x70, 32, [
      Field<"SEPER_CHAR", 0, 8, ReadWrite, "This register is used to define the separate char that need to be encoded, default is 0xc0.">,
      Field<"SEPER_ESC_CHAR0", 8, 8, ReadWrite, "This register is used to define the first char of slip escape sequence when encoding the separate char, default is 0xdb.">,
      Field<"SEPER_ESC_CHAR1", 16, 8, ReadWrite, "This register is used to define the second char of slip escape sequence when encoding the separate char, default is 0xdc.">,
    ], "Escape sequence configuration register 0">,
    Register<"ESC_CONF1", 0x74, 32, [
      Field<"ESC_SEQ0", 0, 8, ReadWrite, "This register is used to define a char that need to be encoded, default is 0xdb that used as the first char of slip escape sequence.">,
      Field<"ESC_SEQ0_CHAR0", 8, 8, ReadWrite, "This register is used to define the first char of slip escape sequence when encoding the UHCI_ESC_SEQ0, default is 0xdb.">,
      Field<"ESC_SEQ0_CHAR1", 16, 8, ReadWrite, "This register is used to define the second char of slip escape sequence when encoding the UHCI_ESC_SEQ0, default is 0xdd.">,
    ], "Escape sequence configuration register 1">,
    Register<"ESC_CONF2", 0x78, 32, [
      Field<"ESC_SEQ1", 0, 8, ReadWrite, "This register is used to define a char that need to be encoded, default is 0x11 that used as flow control char.">,
      Field<"ESC_SEQ1_CHAR0", 8, 8, ReadWrite, "This register is used to define the first char of slip escape sequence when encoding the UHCI_ESC_SEQ1, default is 0xdb.">,
      Field<"ESC_SEQ1_CHAR1", 16, 8, ReadWrite, "This register is used to define the second char of slip escape sequence when encoding the UHCI_ESC_SEQ1, default is 0xde.">,
    ], "Escape sequence configuration register 2">,
    Register<"ESC_CONF3", 0x7c, 32, [
      Field<"ESC_SEQ2", 0, 8, ReadWrite, "This register is used to define a char that need to be decoded, default is 0x13 that used as flow control char.">,
      Field<"ESC_SEQ2_CHAR0", 8, 8, ReadWrite, "This register is used to define the first char of slip escape sequence when encoding the UHCI_ESC_SEQ2, default is 0xdb.">,
      Field<"ESC_SEQ2_CHAR1", 16, 8, ReadWrite, "This register is used to define the second char of slip escape sequence when encoding the UHCI_ESC_SEQ2, default is 0xdf.">,
    ], "Escape sequence configuration register 3">,
    Register<"PKT_THRES", 0x80, 32, [
      Field<"PKT_THRS", 0, 13, ReadWrite, "This register is used to configure the maximum value of the packet length when UHCI_HEAD_EN is 0.">,
    ], "Configure register for packet length">,
    Register<"DATE", 0x84, 32, [
      Field<"DATE", 0, 32, ReadWrite, "This is the version control register.">,
    ], "UHCI version control register">,
  ];
}

class UHCI0Instance<string Name, int Base> : PeripheralInstance<Name, Base, UHCI0Peripheral>;
def UHCI1 : UHCI0Instance<"UHCI1", 0x6000c000>;
def UHCI0 : UHCI0Instance<"UHCI0", 0x60014000>;

#endif // _PERIPHERALS_UHCI0_TD
