#ifndef _PERIPHERALS_USB_DEVICE_TD
#define _PERIPHERALS_USB_DEVICE_TD

include "base.td"

def USB_DEVICEPeripheral : PeripheralType<"USB_DEVICE", "Full-speed USB Serial/JTAG Controller"> {
  let accessWidth = 32;
  let registers = [
    Register<"EP1", 0x0, 32, [
      Field<"RDWR_BYTE", 0, 8, ReadWrite, "Write and read byte data to/from UART Tx/Rx FIFO through this field. When USB_DEVICE_SERIAL_IN_EMPTY_INT is set, then user can write data (up to 64 bytes) into UART Tx FIFO. When USB_DEVICE_SERIAL_OUT_RECV_PKT_INT is set, user can check USB_DEVICE_OUT_EP1_WR_ADDR USB_DEVICE_OUT_EP0_RD_ADDR to know how many data is received, then read data from UART Rx FIFO.">,
    ], "Endpoint 1 FIFO register">,
    Register<"EP1_CONF", 0x4, 32, [
      Field<"WR_DONE", 0, 1, WriteOneToSet, "Set this bit to indicate writing byte data to UART Tx FIFO is done.">,
      Field<"SERIAL_IN_EP_DATA_FREE", 1, 1, Read, "1'b1: Indicate UART Tx FIFO is not full and can write data into in. After writing USB_DEVICE_WR_DONE, this bit would be 0 until data in UART Tx FIFO is read by USB Host.">,
      Field<"SERIAL_OUT_EP_DATA_AVAIL", 2, 1, Read, "1'b1: Indicate there is data in UART Rx FIFO.">,
    ], "Endpoint 1 configure and status register">,
    Register<"INT_RAW", 0x8, 32, [
      Field<"JTAG_IN_FLUSH_INT_RAW", 0, 1, ReadWriteOneToClear, "The raw interrupt bit turns to high level when flush cmd is received for IN endpoint 2 of JTAG.">,
      Field<"SOF_INT_RAW", 1, 1, ReadWriteOneToClear, "The raw interrupt bit turns to high level when SOF frame is received.">,
      Field<"SERIAL_OUT_RECV_PKT_INT_RAW", 2, 1, ReadWriteOneToClear, "The raw interrupt bit turns to high level when Serial Port OUT Endpoint received one packet.">,
      Field<"SERIAL_IN_EMPTY_INT_RAW", 3, 1, ReadWriteOneToClear, "The raw interrupt bit turns to high level when Serial Port IN Endpoint is empty.">,
      Field<"PID_ERR_INT_RAW", 4, 1, ReadWriteOneToClear, "The raw interrupt bit turns to high level when pid error is detected.">,
      Field<"CRC5_ERR_INT_RAW", 5, 1, ReadWriteOneToClear, "The raw interrupt bit turns to high level when CRC5 error is detected.">,
      Field<"CRC16_ERR_INT_RAW", 6, 1, ReadWriteOneToClear, "The raw interrupt bit turns to high level when CRC16 error is detected.">,
      Field<"STUFF_ERR_INT_RAW", 7, 1, ReadWriteOneToClear, "The raw interrupt bit turns to high level when stuff error is detected.">,
      Field<"IN_TOKEN_REC_IN_EP1_INT_RAW", 8, 1, ReadWriteOneToClear, "The raw interrupt bit turns to high level when IN token for IN endpoint 1 is received.">,
      Field<"USB_BUS_RESET_INT_RAW", 9, 1, ReadWriteOneToClear, "The raw interrupt bit turns to high level when usb bus reset is detected.">,
      Field<"OUT_EP1_ZERO_PAYLOAD_INT_RAW", 10, 1, ReadWriteOneToClear, "The raw interrupt bit turns to high level when OUT endpoint 1 received packet with zero palyload.">,
      Field<"OUT_EP2_ZERO_PAYLOAD_INT_RAW", 11, 1, ReadWriteOneToClear, "The raw interrupt bit turns to high level when OUT endpoint 2 received packet with zero palyload.">,
    ], "Raw status interrupt">,
    Register<"INT_ST", 0xc, 32, [
      Field<"JTAG_IN_FLUSH_INT_ST", 0, 1, Read, "The raw interrupt status bit for the USB_DEVICE_JTAG_IN_FLUSH_INT interrupt.">,
      Field<"SOF_INT_ST", 1, 1, Read, "The raw interrupt status bit for the USB_DEVICE_SOF_INT interrupt.">,
      Field<"SERIAL_OUT_RECV_PKT_INT_ST", 2, 1, Read, "The raw interrupt status bit for the USB_DEVICE_SERIAL_OUT_RECV_PKT_INT interrupt.">,
      Field<"SERIAL_IN_EMPTY_INT_ST", 3, 1, Read, "The raw interrupt status bit for the USB_DEVICE_SERIAL_IN_EMPTY_INT interrupt.">,
      Field<"PID_ERR_INT_ST", 4, 1, Read, "The raw interrupt status bit for the USB_DEVICE_PID_ERR_INT interrupt.">,
      Field<"CRC5_ERR_INT_ST", 5, 1, Read, "The raw interrupt status bit for the USB_DEVICE_CRC5_ERR_INT interrupt.">,
      Field<"CRC16_ERR_INT_ST", 6, 1, Read, "The raw interrupt status bit for the USB_DEVICE_CRC16_ERR_INT interrupt.">,
      Field<"STUFF_ERR_INT_ST", 7, 1, Read, "The raw interrupt status bit for the USB_DEVICE_STUFF_ERR_INT interrupt.">,
      Field<"IN_TOKEN_REC_IN_EP1_INT_ST", 8, 1, Read, "The raw interrupt status bit for the USB_DEVICE_IN_TOKEN_REC_IN_EP1_INT interrupt.">,
      Field<"USB_BUS_RESET_INT_ST", 9, 1, Read, "The raw interrupt status bit for the USB_DEVICE_USB_BUS_RESET_INT interrupt.">,
      Field<"OUT_EP1_ZERO_PAYLOAD_INT_ST", 10, 1, Read, "The raw interrupt status bit for the USB_DEVICE_OUT_EP1_ZERO_PAYLOAD_INT interrupt.">,
      Field<"OUT_EP2_ZERO_PAYLOAD_INT_ST", 11, 1, Read, "The raw interrupt status bit for the USB_DEVICE_OUT_EP2_ZERO_PAYLOAD_INT interrupt.">,
    ], "Masked interrupt">,
    Register<"INT_ENA", 0x10, 32, [
      Field<"JTAG_IN_FLUSH_INT_ENA", 0, 1, ReadWrite, "The interrupt enable bit for the USB_DEVICE_JTAG_IN_FLUSH_INT interrupt.">,
      Field<"SOF_INT_ENA", 1, 1, ReadWrite, "The interrupt enable bit for the USB_DEVICE_SOF_INT interrupt.">,
      Field<"SERIAL_OUT_RECV_PKT_INT_ENA", 2, 1, ReadWrite, "The interrupt enable bit for the USB_DEVICE_SERIAL_OUT_RECV_PKT_INT interrupt.">,
      Field<"SERIAL_IN_EMPTY_INT_ENA", 3, 1, ReadWrite, "The interrupt enable bit for the USB_DEVICE_SERIAL_IN_EMPTY_INT interrupt.">,
      Field<"PID_ERR_INT_ENA", 4, 1, ReadWrite, "The interrupt enable bit for the USB_DEVICE_PID_ERR_INT interrupt.">,
      Field<"CRC5_ERR_INT_ENA", 5, 1, ReadWrite, "The interrupt enable bit for the USB_DEVICE_CRC5_ERR_INT interrupt.">,
      Field<"CRC16_ERR_INT_ENA", 6, 1, ReadWrite, "The interrupt enable bit for the USB_DEVICE_CRC16_ERR_INT interrupt.">,
      Field<"STUFF_ERR_INT_ENA", 7, 1, ReadWrite, "The interrupt enable bit for the USB_DEVICE_STUFF_ERR_INT interrupt.">,
      Field<"IN_TOKEN_REC_IN_EP1_INT_ENA", 8, 1, ReadWrite, "The interrupt enable bit for the USB_DEVICE_IN_TOKEN_REC_IN_EP1_INT interrupt.">,
      Field<"USB_BUS_RESET_INT_ENA", 9, 1, ReadWrite, "The interrupt enable bit for the USB_DEVICE_USB_BUS_RESET_INT interrupt.">,
      Field<"OUT_EP1_ZERO_PAYLOAD_INT_ENA", 10, 1, ReadWrite, "The interrupt enable bit for the USB_DEVICE_OUT_EP1_ZERO_PAYLOAD_INT interrupt.">,
      Field<"OUT_EP2_ZERO_PAYLOAD_INT_ENA", 11, 1, ReadWrite, "The interrupt enable bit for the USB_DEVICE_OUT_EP2_ZERO_PAYLOAD_INT interrupt.">,
    ], "Interrupt enable bits">,
    Register<"INT_CLR", 0x14, 32, [
      Field<"JTAG_IN_FLUSH_INT_CLR", 0, 1, WriteOneToClear, "Set this bit to clear the USB_DEVICE_JTAG_IN_FLUSH_INT interrupt.">,
      Field<"SOF_INT_CLR", 1, 1, WriteOneToClear, "Set this bit to clear the USB_DEVICE_JTAG_SOF_INT interrupt.">,
      Field<"SERIAL_OUT_RECV_PKT_INT_CLR", 2, 1, WriteOneToClear, "Set this bit to clear the USB_DEVICE_SERIAL_OUT_RECV_PKT_INT interrupt.">,
      Field<"SERIAL_IN_EMPTY_INT_CLR", 3, 1, WriteOneToClear, "Set this bit to clear the USB_DEVICE_SERIAL_IN_EMPTY_INT interrupt.">,
      Field<"PID_ERR_INT_CLR", 4, 1, WriteOneToClear, "Set this bit to clear the USB_DEVICE_PID_ERR_INT interrupt.">,
      Field<"CRC5_ERR_INT_CLR", 5, 1, WriteOneToClear, "Set this bit to clear the USB_DEVICE_CRC5_ERR_INT interrupt.">,
      Field<"CRC16_ERR_INT_CLR", 6, 1, WriteOneToClear, "Set this bit to clear the USB_DEVICE_CRC16_ERR_INT interrupt.">,
      Field<"STUFF_ERR_INT_CLR", 7, 1, WriteOneToClear, "Set this bit to clear the USB_DEVICE_STUFF_ERR_INT interrupt.">,
      Field<"IN_TOKEN_REC_IN_EP1_INT_CLR", 8, 1, WriteOneToClear, "Set this bit to clear the USB_DEVICE_IN_TOKEN_IN_EP1_INT interrupt.">,
      Field<"USB_BUS_RESET_INT_CLR", 9, 1, WriteOneToClear, "Set this bit to clear the USB_DEVICE_USB_BUS_RESET_INT interrupt.">,
      Field<"OUT_EP1_ZERO_PAYLOAD_INT_CLR", 10, 1, WriteOneToClear, "Set this bit to clear the USB_DEVICE_OUT_EP1_ZERO_PAYLOAD_INT interrupt.">,
      Field<"OUT_EP2_ZERO_PAYLOAD_INT_CLR", 11, 1, WriteOneToClear, "Set this bit to clear the USB_DEVICE_OUT_EP2_ZERO_PAYLOAD_INT interrupt.">,
    ], "Interrupt clear bits">,
    Register<"CONF0", 0x18, 32, [
      Field<"PHY_SEL", 0, 1, ReadWrite, "Select internal/external PHY">,
      Field<"EXCHG_PINS_OVERRIDE", 1, 1, ReadWrite, "Enable software control USB D+ D- exchange">,
      Field<"EXCHG_PINS", 2, 1, ReadWrite, "USB D+ D- exchange">,
      Field<"VREFH", 3, 2, ReadWrite, "Control single-end input high threshold,1.76V to 2V, step 80mV">,
      Field<"VREFL", 5, 2, ReadWrite, "Control single-end input low threshold,0.8V to 1.04V, step 80mV">,
      Field<"VREF_OVERRIDE", 7, 1, ReadWrite, "Enable software control input threshold">,
      Field<"PAD_PULL_OVERRIDE", 8, 1, ReadWrite, "Enable software control USB D+ D- pullup pulldown">,
      Field<"DP_PULLUP", 9, 1, ReadWrite, "Control USB D+ pull up.">,
      Field<"DP_PULLDOWN", 10, 1, ReadWrite, "Control USB D+ pull down.">,
      Field<"DM_PULLUP", 11, 1, ReadWrite, "Control USB D- pull up.">,
      Field<"DM_PULLDOWN", 12, 1, ReadWrite, "Control USB D- pull down.">,
      Field<"PULLUP_VALUE", 13, 1, ReadWrite, "Control pull up value.">,
      Field<"USB_PAD_ENABLE", 14, 1, ReadWrite, "Enable USB pad function.">,
      Field<"PHY_TX_EDGE_SEL", 15, 1, ReadWrite, "0: TX output at clock negedge. 1: Tx output at clock posedge.">,
      Field<"USB_JTAG_BRIDGE_EN", 16, 1, ReadWrite, "Set this bit usb_jtag, the connection between usb_jtag and internal JTAG is disconnected, and MTMS, MTDI, MTCK are output through GPIO Matrix, MTDO is input through GPIO Matrix.">,
    ], "Configure 0 register">,
    Register<"TEST", 0x1c, 32, [
      Field<"ENABLE", 0, 1, ReadWrite, "Enable test of the USB pad">,
      Field<"USB_OE", 1, 1, ReadWrite, "USB pad oen in test">,
      Field<"TX_DP", 2, 1, ReadWrite, "USB D+ tx value in test">,
      Field<"TX_DM", 3, 1, ReadWrite, "USB D- tx value in test">,
      Field<"RX_RCV", 4, 1, Read, "USB differential rx value in test">,
      Field<"RX_DP", 5, 1, Read, "USB D+ rx value in test">,
      Field<"RX_DM", 6, 1, Read, "USB D- rx value in test">,
    ], "USB Internal PHY test register">,
    Register<"JFIFO_ST", 0x20, 32, [
      Field<"IN_FIFO_CNT", 0, 2, Read, "JTAT in fifo counter.">,
      Field<"IN_FIFO_EMPTY", 2, 1, Read, "1: JTAG in fifo is empty.">,
      Field<"IN_FIFO_FULL", 3, 1, Read, "1: JTAG in fifo is full.">,
      Field<"OUT_FIFO_CNT", 4, 2, Read, "JTAT out fifo counter.">,
      Field<"OUT_FIFO_EMPTY", 6, 1, Read, "1: JTAG out fifo is empty.">,
      Field<"OUT_FIFO_FULL", 7, 1, Read, "1: JTAG out fifo is full.">,
      Field<"IN_FIFO_RESET", 8, 1, ReadWrite, "Write 1 to reset JTAG in fifo.">,
      Field<"OUT_FIFO_RESET", 9, 1, ReadWrite, "Write 1 to reset JTAG out fifo.">,
    ], "USB-JTAG FIFO status">,
    Register<"FRAM_NUM", 0x24, 32, [
      Field<"SOF_FRAME_INDEX", 0, 11, Read, "Frame index of received SOF frame.">,
    ], "SOF frame number">,
    Register<"IN_EP0_ST", 0x28, 32, [
      Field<"IN_EP0_STATE", 0, 2, Read, "State of IN Endpoint 0.">,
      Field<"IN_EP0_WR_ADDR", 2, 7, Read, "Write data address of IN endpoint 0.">,
      Field<"IN_EP0_RD_ADDR", 9, 7, Read, "Read data address of IN endpoint 0.">,
    ], "IN Endpoint 0 status">,
    Register<"IN_EP1_ST", 0x2c, 32, [
      Field<"IN_EP1_STATE", 0, 2, Read, "State of IN Endpoint 1.">,
      Field<"IN_EP1_WR_ADDR", 2, 7, Read, "Write data address of IN endpoint 1.">,
      Field<"IN_EP1_RD_ADDR", 9, 7, Read, "Read data address of IN endpoint 1.">,
    ], "IN Endpoint 1 status">,
    Register<"IN_EP2_ST", 0x30, 32, [
      Field<"IN_EP2_STATE", 0, 2, Read, "State of IN Endpoint 2.">,
      Field<"IN_EP2_WR_ADDR", 2, 7, Read, "Write data address of IN endpoint 2.">,
      Field<"IN_EP2_RD_ADDR", 9, 7, Read, "Read data address of IN endpoint 2.">,
    ], "IN Endpoint 2 status">,
    Register<"IN_EP3_ST", 0x34, 32, [
      Field<"IN_EP3_STATE", 0, 2, Read, "State of IN Endpoint 3.">,
      Field<"IN_EP3_WR_ADDR", 2, 7, Read, "Write data address of IN endpoint 3.">,
      Field<"IN_EP3_RD_ADDR", 9, 7, Read, "Read data address of IN endpoint 3.">,
    ], "IN Endpoint 3 status">,
    Register<"OUT_EP0_ST", 0x38, 32, [
      Field<"OUT_EP0_STATE", 0, 2, Read, "State of OUT Endpoint 0.">,
      Field<"OUT_EP0_WR_ADDR", 2, 7, Read, "Write data address of OUT endpoint 0. When USB_DEVICE_SERIAL_OUT_RECV_PKT_INT is detected, there are USB_DEVICE_OUT_EP0_WR_ADDR-2 bytes data in OUT EP0.">,
      Field<"OUT_EP0_RD_ADDR", 9, 7, Read, "Read data address of OUT endpoint 0.">,
    ], "OUT Endpoint 0 status">,
    Register<"OUT_EP1_ST", 0x3c, 32, [
      Field<"OUT_EP1_STATE", 0, 2, Read, "State of OUT Endpoint 1.">,
      Field<"OUT_EP1_WR_ADDR", 2, 7, Read, "Write data address of OUT endpoint 1. When USB_DEVICE_SERIAL_OUT_RECV_PKT_INT is detected, there are USB_DEVICE_OUT_EP1_WR_ADDR-2 bytes data in OUT EP1.">,
      Field<"OUT_EP1_RD_ADDR", 9, 7, Read, "Read data address of OUT endpoint 1.">,
      Field<"OUT_EP1_REC_DATA_CNT", 16, 7, Read, "Data count in OUT endpoint 1 when one packet is received.">,
    ], "OUT Endpoint 1 status">,
    Register<"OUT_EP2_ST", 0x40, 32, [
      Field<"OUT_EP2_STATE", 0, 2, Read, "State of OUT Endpoint 2.">,
      Field<"OUT_EP2_WR_ADDR", 2, 7, Read, "Write data address of OUT endpoint 2. When USB_DEVICE_SERIAL_OUT_RECV_PKT_INT is detected, there are USB_DEVICE_OUT_EP2_WR_ADDR-2 bytes data in OUT EP2.">,
      Field<"OUT_EP2_RD_ADDR", 9, 7, Read, "Read data address of OUT endpoint 2.">,
    ], "OUT Endpoint 2 status">,
    Register<"MISC_CONF", 0x44, 32, [
      Field<"CLK_EN", 0, 1, ReadWrite, "1'h1: Force clock on for register. 1'h0: Support clock only when application writes registers.">,
    ], "MISC register">,
    Register<"MEM_CONF", 0x48, 32, [
      Field<"USB_MEM_PD", 0, 1, ReadWrite, "1: power down usb memory.">,
      Field<"USB_MEM_CLK_EN", 1, 1, ReadWrite, "1: Force clock on for usb memory.">,
    ], "Power control">,
    Register<"DATE", 0x80, 32, [
      Field<"DATE", 0, 32, ReadWrite, "register version.">,
    ], "Version control register">,
  ];
}

class USB_DEVICEInstance<string Name, int Base> : PeripheralInstance<Name, Base, USB_DEVICEPeripheral>;
def USB_DEVICE : USB_DEVICEInstance<"USB_DEVICE", 0x60038000>;

#endif // _PERIPHERALS_USB_DEVICE_TD
