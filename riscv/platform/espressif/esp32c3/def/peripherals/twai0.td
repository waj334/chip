#ifndef _PERIPHERALS_TWAI0_TD
#define _PERIPHERALS_TWAI0_TD

include "base.td"

def TWAI0Peripheral : PeripheralType<"TWAI0", "Two-Wire Automotive Interface"> {
  let accessWidth = 32;
  let registers = [
    Register<"MODE", 0x0, 32, [
      Field<"RESET_MODE", 0, 1, ReadWrite, "This bit is used to configure the operating mode of the TWAI Controller. 1: Reset mode; 0: Operating mode.">,
      Field<"LISTEN_ONLY_MODE", 1, 1, ReadWrite, "1: Listen only mode. In this mode the nodes will only receive messages from the bus, without generating the acknowledge signal nor updating the RX error counter.">,
      Field<"SELF_TEST_MODE", 2, 1, ReadWrite, "1: Self test mode. In this mode the TX nodes can perform a successful transmission without receiving the acknowledge signal. This mode is often used to test a single node with the self reception request command.">,
      Field<"RX_FILTER_MODE", 3, 1, ReadWrite, "This bit is used to configure the filter mode. 0: Dual filter mode; 1: Single filter mode.">,
    ], "Mode Register">,
    Register<"CMD", 0x4, 32, [
      Field<"TX_REQ", 0, 1, WriteOneToSet, "Set the bit to 1 to allow the driving nodes start transmission.">,
      Field<"ABORT_TX", 1, 1, WriteOneToSet, "Set the bit to 1 to cancel a pending transmission request.">,
      Field<"RELEASE_BUF", 2, 1, WriteOneToSet, "Set the bit to 1 to release the RX buffer.">,
      Field<"CLR_OVERRUN", 3, 1, WriteOneToClear, "Set the bit to 1 to clear the data overrun status bit.">,
      Field<"SELF_RX_REQ", 4, 1, WriteOneToSet, "Self reception request command. Set the bit to 1 to allow a message be transmitted and received simultaneously.">,
    ], "Command Register">,
    Register<"STATUS", 0x8, 32, [
      Field<"RX_BUF_ST", 0, 1, Read, "1: The data in the RX buffer is not empty, with at least one received data packet.">,
      Field<"OVERRUN_ST", 1, 1, Read, "1: The RX FIFO is full and data overrun has occurred.">,
      Field<"TX_BUF_ST", 2, 1, Read, "1: The TX buffer is empty, the CPU may write a message into it.">,
      Field<"TX_COMPLETE", 3, 1, Read, "1: The TWAI controller has successfully received a packet from the bus.">,
      Field<"RX_ST", 4, 1, Read, "1: The TWAI Controller is receiving a message from the bus.">,
      Field<"TX_ST", 5, 1, Read, "1: The TWAI Controller is transmitting a message to the bus.">,
      Field<"ERR_ST", 6, 1, Read, "1: At least one of the RX/TX error counter has reached or exceeded the value set in register TWAI_ERR_WARNING_LIMIT_REG.">,
      Field<"BUS_OFF_ST", 7, 1, Read, "1: In bus-off status, the TWAI Controller is no longer involved in bus activities.">,
      Field<"MISS_ST", 8, 1, Read, "This bit reflects whether the data packet in the RX FIFO is complete. 1: The current packet is missing; 0: The current packet is complete">,
    ], "Status register">,
    Register<"INT_RAW", 0xc, 32, [
      Field<"RX_INT_ST", 0, 1, ReadClear, "Receive interrupt. If this bit is set to 1, it indicates there are messages to be handled in the RX FIFO.">,
      Field<"TX_INT_ST", 1, 1, ReadClear, "Transmit interrupt. If this bit is set to 1, it indicates the message transmitting mis- sion is finished and a new transmission is able to execute.">,
      Field<"ERR_WARN_INT_ST", 2, 1, ReadClear, "Error warning interrupt. If this bit is set to 1, it indicates the error status signal and the bus-off status signal of Status register have changed (e.g., switched from 0 to 1 or from 1 to 0).">,
      Field<"OVERRUN_INT_ST", 3, 1, ReadClear, "Data overrun interrupt. If this bit is set to 1, it indicates a data overrun interrupt is generated in the RX FIFO.">,
      Field<"ERR_PASSIVE_INT_ST", 5, 1, ReadClear, "Error passive interrupt. If this bit is set to 1, it indicates the TWAI Controller is switched between error active status and error passive status due to the change of error counters.">,
      Field<"ARB_LOST_INT_ST", 6, 1, ReadClear, "Arbitration lost interrupt. If this bit is set to 1, it indicates an arbitration lost interrupt is generated.">,
      Field<"BUS_ERR_INT_ST", 7, 1, ReadClear, "Error interrupt. If this bit is set to 1, it indicates an error is detected on the bus.">,
    ], "Interrupt Register">,
    Register<"INT_ENA", 0x10, 32, [
      Field<"RX_INT_ENA", 0, 1, ReadWrite, "Set this bit to 1 to enable receive interrupt.">,
      Field<"TX_INT_ENA", 1, 1, ReadWrite, "Set this bit to 1 to enable transmit interrupt.">,
      Field<"ERR_WARN_INT_ENA", 2, 1, ReadWrite, "Set this bit to 1 to enable error warning interrupt.">,
      Field<"OVERRUN_INT_ENA", 3, 1, ReadWrite, "Set this bit to 1 to enable data overrun interrupt.">,
      Field<"ERR_PASSIVE_INT_ENA", 5, 1, ReadWrite, "Set this bit to 1 to enable error passive interrupt.">,
      Field<"ARB_LOST_INT_ENA", 6, 1, ReadWrite, "Set this bit to 1 to enable arbitration lost interrupt.">,
      Field<"BUS_ERR_INT_ENA", 7, 1, ReadWrite, "Set this bit to 1 to enable error interrupt.">,
    ], "Interrupt Enable Register">,
    Register<"BUS_TIMING_0", 0x18, 32, [
      Field<"BAUD_PRESC", 0, 14, ReadWrite, "Baud Rate Prescaler, determines the frequency dividing ratio.">,
      Field<"SYNC_JUMP_WIDTH", 14, 2, ReadWrite, "Synchronization Jump Width (SJW), 1 \\verb+~+ 14 Tq wide.">,
    ], "Bus Timing Register 0">,
    Register<"BUS_TIMING_1", 0x1c, 32, [
      Field<"TIME_SEG1", 0, 4, ReadWrite, "The width of PBS1.">,
      Field<"TIME_SEG2", 4, 3, ReadWrite, "The width of PBS2.">,
      Field<"TIME_SAMP", 7, 1, ReadWrite, "The number of sample points. 0: the bus is sampled once; 1: the bus is sampled three times">,
    ], "Bus Timing Register 1">,
    Register<"ARB_LOST_CAP", 0x2c, 32, [
      Field<"ARB_LOST_CAP", 0, 5, Read, "This register contains information about the bit position of lost arbitration.">,
    ], "Arbitration Lost Capture Register">,
    Register<"ERR_CODE_CAP", 0x30, 32, [
      Field<"ECC_SEGMENT", 0, 5, Read, "This register contains information about the location of errors, see Table 181 for details.">,
      Field<"ECC_DIRECTION", 5, 1, Read, "This register contains information about transmission direction of the node when error occurs. 1: Error occurs when receiving a message; 0: Error occurs when transmitting a message">,
      Field<"ECC_TYPE", 6, 2, Read, "This register contains information about error types: 00: bit error; 01: form error; 10: stuff error; 11: other type of error">,
    ], "Error Code Capture Register">,
    Register<"ERR_WARNING_LIMIT", 0x34, 32, [
      Field<"ERR_WARNING_LIMIT", 0, 8, ReadWrite, "Error warning threshold. In the case when any of a error counter value exceeds the threshold, or all the error counter values are below the threshold, an error warning interrupt will be triggered (given the enable signal is valid).">,
    ], "Error Warning Limit Register">,
    Register<"RX_ERR_CNT", 0x38, 32, [
      Field<"RX_ERR_CNT", 0, 8, ReadWrite, "The RX error counter register, reflects value changes under reception status.">,
    ], "Receive Error Counter Register">,
    Register<"TX_ERR_CNT", 0x3c, 32, [
      Field<"TX_ERR_CNT", 0, 8, ReadWrite, "The TX error counter register, reflects value changes under transmission status.">,
    ], "Transmit Error Counter Register">,
    Register<"DATA_0", 0x40, 32, [
      Field<"TX_BYTE_0", 0, 8, ReadWrite, "In reset mode, it is acceptance code register 0 with R/W Permission. In operation mode, it stores the 0th byte of the data to be transmitted or received. In operation mode, writing writes to the transmit buffer while reading reads from the receive buffer.">,
    ], "Data register 0">,
    Register<"DATA_1", 0x44, 32, [
      Field<"TX_BYTE_1", 0, 8, ReadWrite, "In reset mode, it is acceptance code register 1 with R/W Permission. In operation mode, it stores the 1st byte of the data to be transmitted or received. In operation mode, writing writes to the transmit buffer while reading reads from the receive buffer.">,
    ], "Data register 1">,
    Register<"DATA_2", 0x48, 32, [
      Field<"TX_BYTE_2", 0, 8, ReadWrite, "In reset mode, it is acceptance code register 2 with R/W Permission. In operation mode, it stores the 2nd byte of the data to be transmitted or received. In operation mode, writing writes to the transmit buffer while reading reads from the receive buffer.">,
    ], "Data register 2">,
    Register<"DATA_3", 0x4c, 32, [
      Field<"TX_BYTE_3", 0, 8, ReadWrite, "In reset mode, it is acceptance code register 3 with R/W Permission. In operation mode, it stores the 3rd byte of the data to be transmitted or received. In operation mode, writing writes to the transmit buffer while reading reads from the receive buffer.">,
    ], "Data register 3">,
    Register<"DATA_4", 0x50, 32, [
      Field<"TX_BYTE_4", 0, 8, ReadWrite, "In reset mode, it is acceptance code register 4 with R/W Permission. In operation mode, it stores the 4th byte of the data to be transmitted or received. In operation mode, writing writes to the transmit buffer while reading reads from the receive buffer.">,
    ], "Data register 4">,
    Register<"DATA_5", 0x54, 32, [
      Field<"TX_BYTE_5", 0, 8, ReadWrite, "In reset mode, it is acceptance code register 5 with R/W Permission. In operation mode, it stores the 5th byte of the data to be transmitted or received. In operation mode, writing writes to the transmit buffer while reading reads from the receive buffer.">,
    ], "Data register 5">,
    Register<"DATA_6", 0x58, 32, [
      Field<"TX_BYTE_6", 0, 8, ReadWrite, "In reset mode, it is acceptance code register 6 with R/W Permission. In operation mode, it stores the 6th byte of the data to be transmitted or received. In operation mode, writing writes to the transmit buffer while reading reads from the receive buffer.">,
    ], "Data register 6">,
    Register<"DATA_7", 0x5c, 32, [
      Field<"TX_BYTE_7", 0, 8, ReadWrite, "In reset mode, it is acceptance code register 7 with R/W Permission. In operation mode, it stores the 7th byte of the data to be transmitted or received. In operation mode, writing writes to the transmit buffer while reading reads from the receive buffer.">,
    ], "Data register 7">,
    Register<"DATA_8", 0x60, 32, [
      Field<"TX_BYTE_8", 0, 8, ReadWrite, "In operation mode, it stores the 8th byte of the data to be transmitted or received. In operation mode, writing writes to the transmit buffer while reading reads from the receive buffer.">,
    ], "Data register 8">,
    Register<"DATA_9", 0x64, 32, [
      Field<"TX_BYTE_9", 0, 8, ReadWrite, "In operation mode, it stores the 9th byte of the data to be transmitted or received. In operation mode, writing writes to the transmit buffer while reading reads from the receive buffer.">,
    ], "Data register 9">,
    Register<"DATA_10", 0x68, 32, [
      Field<"TX_BYTE_10", 0, 8, ReadWrite, "In operation mode, it stores the 10th byte of the data to be transmitted or received. In operation mode, writing writes to the transmit buffer while reading reads from the receive buffer.">,
    ], "Data register 10">,
    Register<"DATA_11", 0x6c, 32, [
      Field<"TX_BYTE_11", 0, 8, ReadWrite, "In operation mode, it stores the 11th byte of the data to be transmitted or received. In operation mode, writing writes to the transmit buffer while reading reads from the receive buffer.">,
    ], "Data register 11">,
    Register<"DATA_12", 0x70, 32, [
      Field<"TX_BYTE_12", 0, 8, ReadWrite, "In operation mode, it stores the 12th byte of the data to be transmitted or received. In operation mode, writing writes to the transmit buffer while reading reads from the receive buffer.">,
    ], "Data register 12">,
    Register<"RX_MESSAGE_CNT", 0x74, 32, [
      Field<"RX_MESSAGE_COUNTER", 0, 7, Read, "This register reflects the number of messages available within the RX FIFO.">,
    ], "Receive Message Counter Register">,
    Register<"CLOCK_DIVIDER", 0x7c, 32, [
      Field<"CD", 0, 8, ReadWrite, "These bits are used to configure frequency dividing coefficients of the external CLKOUT pin.">,
      Field<"CLOCK_OFF", 8, 1, ReadWrite, "This bit can be configured under reset mode. 1: Disable the external CLKOUT pin; 0: Enable the external CLKOUT pin">,
    ], "Clock Divider register">,
  ];
}

class TWAI0Instance<string Name, int Base> : PeripheralInstance<Name, Base, TWAI0Peripheral>;
def TWAI0 : TWAI0Instance<"TWAI0", 0x6002b000>;

#endif // _PERIPHERALS_TWAI0_TD
