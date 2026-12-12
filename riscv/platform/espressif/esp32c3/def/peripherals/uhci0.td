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
      Field<"SEPER_EN", 5, 1, ReadWrite, "Set this bit to separate the data frame using a special char.">,
      Field<"HEAD_EN", 6, 1, ReadWrite, "Set this bit to encode the data packet with a formatting header.">,
      Field<"CRC_REC_EN", 7, 1, ReadWrite, "Set this bit to enable UHCI to receive the 16 bit CRC.">,
      Field<"UART_IDLE_EOF_EN", 8, 1, ReadWrite, "If this bit is set to 1, UHCI will end the payload receiving process when UART has been in idle state.">,
      Field<"LEN_EOF_EN", 9, 1, ReadWrite, "If this bit is set to 1, UHCI decoder receiving payload data is end when the receiving byte count has reached the specified value. The value is payload length indicated by UHCI packet header when UHCI_HEAD_EN is 1 or the value is configuration value when UHCI_HEAD_EN is 0. If this bit is set to 0, UHCI decoder receiving payload data is end when 0xc0 is received.">,
      Field<"ENCODE_CRC_EN", 10, 1, ReadWrite, "Set this bit to enable data integrity checking by appending a 16 bit CCITT-CRC to end of the payload.">,
      Field<"CLK_EN", 11, 1, ReadWrite, "1'b1: Force clock on for register. 1'b0: Support clock only when application writes registers.">,
      Field<"UART_RX_BRK_EOF_EN", 12, 1, ReadWrite, "If this bit is set to 1, UHCI will end payload receive process when NULL frame is received by UART.">,
    ], "a">,
    Register<"INT_RAW", 0x4, 32, [
      Field<"RX_START_INT_RAW", 0, 1, ReadWriteOneToClear, "a">,
      Field<"TX_START_INT_RAW", 1, 1, ReadWriteOneToClear, "a">,
      Field<"RX_HUNG_INT_RAW", 2, 1, ReadWriteOneToClear, "a">,
      Field<"TX_HUNG_INT_RAW", 3, 1, ReadWriteOneToClear, "a">,
      Field<"SEND_S_REG_Q_INT_RAW", 4, 1, ReadWrite, "a">,
      Field<"SEND_A_REG_Q_INT_RAW", 5, 1, ReadWrite, "a">,
      Field<"OUT_EOF_INT_RAW", 6, 1, ReadWrite, "This is the interrupt raw bit. Triggered when there are some errors in EOF in the">,
      Field<"APP_CTRL0_INT_RAW", 7, 1, ReadWrite, "Soft control int raw bit.">,
      Field<"APP_CTRL1_INT_RAW", 8, 1, ReadWrite, "Soft control int raw bit.">,
    ], "a">,
    Register<"INT_ST", 0x8, 32, [
      Field<"RX_START_INT_ST", 0, 1, Read, "a">,
      Field<"TX_START_INT_ST", 1, 1, Read, "a">,
      Field<"RX_HUNG_INT_ST", 2, 1, Read, "a">,
      Field<"TX_HUNG_INT_ST", 3, 1, Read, "a">,
      Field<"SEND_S_REG_Q_INT_ST", 4, 1, Read, "a">,
      Field<"SEND_A_REG_Q_INT_ST", 5, 1, Read, "a">,
      Field<"OUTLINK_EOF_ERR_INT_ST", 6, 1, Read, "a">,
      Field<"APP_CTRL0_INT_ST", 7, 1, Read, "a">,
      Field<"APP_CTRL1_INT_ST", 8, 1, Read, "a">,
    ], "a">,
    Register<"INT_ENA", 0xc, 32, [
      Field<"RX_START_INT_ENA", 0, 1, ReadWrite, "a">,
      Field<"TX_START_INT_ENA", 1, 1, ReadWrite, "a">,
      Field<"RX_HUNG_INT_ENA", 2, 1, ReadWrite, "a">,
      Field<"TX_HUNG_INT_ENA", 3, 1, ReadWrite, "a">,
      Field<"SEND_S_REG_Q_INT_ENA", 4, 1, ReadWrite, "a">,
      Field<"SEND_A_REG_Q_INT_ENA", 5, 1, ReadWrite, "a">,
      Field<"OUTLINK_EOF_ERR_INT_ENA", 6, 1, ReadWrite, "a">,
      Field<"APP_CTRL0_INT_ENA", 7, 1, ReadWrite, "a">,
      Field<"APP_CTRL1_INT_ENA", 8, 1, ReadWrite, "a">,
    ], "a">,
    Register<"INT_CLR", 0x10, 32, [
      Field<"RX_START_INT_CLR", 0, 1, WriteOneToClear, "a">,
      Field<"TX_START_INT_CLR", 1, 1, WriteOneToClear, "a">,
      Field<"RX_HUNG_INT_CLR", 2, 1, WriteOneToClear, "a">,
      Field<"TX_HUNG_INT_CLR", 3, 1, WriteOneToClear, "a">,
      Field<"SEND_S_REG_Q_INT_CLR", 4, 1, Write, "a">,
      Field<"SEND_A_REG_Q_INT_CLR", 5, 1, Write, "a">,
      Field<"OUTLINK_EOF_ERR_INT_CLR", 6, 1, WriteOneToClear, "a">,
      Field<"APP_CTRL0_INT_CLR", 7, 1, WriteOneToClear, "a">,
      Field<"APP_CTRL1_INT_CLR", 8, 1, WriteOneToClear, "a">,
    ], "a">,
    Register<"CONF1", 0x14, 32, [
      Field<"CHECK_SUM_EN", 0, 1, ReadWrite, "a">,
      Field<"CHECK_SEQ_EN", 1, 1, ReadWrite, "a">,
      Field<"CRC_DISABLE", 2, 1, ReadWrite, "a">,
      Field<"SAVE_HEAD", 3, 1, ReadWrite, "a">,
      Field<"TX_CHECK_SUM_RE", 4, 1, ReadWrite, "a">,
      Field<"TX_ACK_NUM_RE", 5, 1, ReadWrite, "a">,
      Field<"WAIT_SW_START", 7, 1, ReadWrite, "a">,
      Field<"SW_START", 8, 1, ReadWriteOneToSet, "a">,
    ], "a">,
    Register<"STATE0", 0x18, 32, [
      Field<"RX_ERR_CAUSE", 0, 3, Read, "a">,
      Field<"DECODE_STATE", 3, 3, Read, "a">,
    ], "a">,
    Register<"STATE1", 0x1c, 32, [
      Field<"ENCODE_STATE", 0, 3, Read, "a">,
    ], "a">,
    Register<"ESCAPE_CONF", 0x20, 32, [
      Field<"TX_C0_ESC_EN", 0, 1, ReadWrite, "a">,
      Field<"TX_DB_ESC_EN", 1, 1, ReadWrite, "a">,
      Field<"TX_11_ESC_EN", 2, 1, ReadWrite, "a">,
      Field<"TX_13_ESC_EN", 3, 1, ReadWrite, "a">,
      Field<"RX_C0_ESC_EN", 4, 1, ReadWrite, "a">,
      Field<"RX_DB_ESC_EN", 5, 1, ReadWrite, "a">,
      Field<"RX_11_ESC_EN", 6, 1, ReadWrite, "a">,
      Field<"RX_13_ESC_EN", 7, 1, ReadWrite, "a">,
    ], "a">,
    Register<"HUNG_CONF", 0x24, 32, [
      Field<"TXFIFO_TIMEOUT", 0, 8, ReadWrite, "a">,
      Field<"TXFIFO_TIMEOUT_SHIFT", 8, 3, ReadWrite, "a">,
      Field<"TXFIFO_TIMEOUT_ENA", 11, 1, ReadWrite, "a">,
      Field<"RXFIFO_TIMEOUT", 12, 8, ReadWrite, "a">,
      Field<"RXFIFO_TIMEOUT_SHIFT", 20, 3, ReadWrite, "a">,
      Field<"RXFIFO_TIMEOUT_ENA", 23, 1, ReadWrite, "a">,
    ], "a">,
    Register<"ACK_NUM", 0x28, 32, [
      Field<"ACK_NUM", 0, 3, ReadWrite, "a">,
      Field<"LOAD", 3, 1, WriteOneToSet, "a">,
    ], "a">,
    Register<"RX_HEAD", 0x2c, 32, [
      Field<"RX_HEAD", 0, 32, Read, "a">,
    ], "a">,
    Register<"QUICK_SENT", 0x30, 32, [
      Field<"SINGLE_SEND_NUM", 0, 3, ReadWrite, "a">,
      Field<"SINGLE_SEND_EN", 3, 1, ReadWriteOneToSet, "a">,
      Field<"ALWAYS_SEND_NUM", 4, 3, ReadWrite, "a">,
      Field<"ALWAYS_SEND_EN", 7, 1, ReadWrite, "a">,
    ], "a">,
    Register<"REG_Q0_WORD0", 0x34, 32, [
      Field<"SEND_Q0_WORD0", 0, 32, ReadWrite, "a">,
    ], "a">,
    Register<"REG_Q0_WORD1", 0x38, 32, [
      Field<"SEND_Q0_WORD1", 0, 32, ReadWrite, "a">,
    ], "a">,
    Register<"REG_Q1_WORD0", 0x3c, 32, [
      Field<"SEND_Q1_WORD0", 0, 32, ReadWrite, "a">,
    ], "a">,
    Register<"REG_Q1_WORD1", 0x40, 32, [
      Field<"SEND_Q1_WORD1", 0, 32, ReadWrite, "a">,
    ], "a">,
    Register<"REG_Q2_WORD0", 0x44, 32, [
      Field<"SEND_Q2_WORD0", 0, 32, ReadWrite, "a">,
    ], "a">,
    Register<"REG_Q2_WORD1", 0x48, 32, [
      Field<"SEND_Q2_WORD1", 0, 32, ReadWrite, "a">,
    ], "a">,
    Register<"REG_Q3_WORD0", 0x4c, 32, [
      Field<"SEND_Q3_WORD0", 0, 32, ReadWrite, "a">,
    ], "a">,
    Register<"REG_Q3_WORD1", 0x50, 32, [
      Field<"SEND_Q3_WORD1", 0, 32, ReadWrite, "a">,
    ], "a">,
    Register<"REG_Q4_WORD0", 0x54, 32, [
      Field<"SEND_Q4_WORD0", 0, 32, ReadWrite, "a">,
    ], "a">,
    Register<"REG_Q4_WORD1", 0x58, 32, [
      Field<"SEND_Q4_WORD1", 0, 32, ReadWrite, "a">,
    ], "a">,
    Register<"REG_Q5_WORD0", 0x5c, 32, [
      Field<"SEND_Q5_WORD0", 0, 32, ReadWrite, "a">,
    ], "a">,
    Register<"REG_Q5_WORD1", 0x60, 32, [
      Field<"SEND_Q5_WORD1", 0, 32, ReadWrite, "a">,
    ], "a">,
    Register<"REG_Q6_WORD0", 0x64, 32, [
      Field<"SEND_Q6_WORD0", 0, 32, ReadWrite, "a">,
    ], "a">,
    Register<"REG_Q6_WORD1", 0x68, 32, [
      Field<"SEND_Q6_WORD1", 0, 32, ReadWrite, "a">,
    ], "a">,
    Register<"ESC_CONF0", 0x6c, 32, [
      Field<"SEPER_CHAR", 0, 8, ReadWrite, "a">,
      Field<"SEPER_ESC_CHAR0", 8, 8, ReadWrite, "a">,
      Field<"SEPER_ESC_CHAR1", 16, 8, ReadWrite, "a">,
    ], "a">,
    Register<"ESC_CONF1", 0x70, 32, [
      Field<"ESC_SEQ0", 0, 8, ReadWrite, "a">,
      Field<"ESC_SEQ0_CHAR0", 8, 8, ReadWrite, "a">,
      Field<"ESC_SEQ0_CHAR1", 16, 8, ReadWrite, "a">,
    ], "a">,
    Register<"ESC_CONF2", 0x74, 32, [
      Field<"ESC_SEQ1", 0, 8, ReadWrite, "a">,
      Field<"ESC_SEQ1_CHAR0", 8, 8, ReadWrite, "a">,
      Field<"ESC_SEQ1_CHAR1", 16, 8, ReadWrite, "a">,
    ], "a">,
    Register<"ESC_CONF3", 0x78, 32, [
      Field<"ESC_SEQ2", 0, 8, ReadWrite, "a">,
      Field<"ESC_SEQ2_CHAR0", 8, 8, ReadWrite, "a">,
      Field<"ESC_SEQ2_CHAR1", 16, 8, ReadWrite, "a">,
    ], "a">,
    Register<"PKT_THRES", 0x7c, 32, [
      Field<"PKT_THRS", 0, 13, ReadWrite, "a">,
    ], "a">,
    Register<"DATE", 0x80, 32, [
      Field<"DATE", 0, 32, ReadWrite, "a">,
    ], "a">,
  ];
}

class UHCI0Instance<string Name, int Base> : PeripheralInstance<Name, Base, UHCI0Peripheral>;
def UHCI1 : UHCI0Instance<"UHCI1", 0x6000c000>;
def UHCI0 : UHCI0Instance<"UHCI0", 0x60014000>;

#endif // _PERIPHERALS_UHCI0_TD
