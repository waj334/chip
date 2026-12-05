#ifndef _PERIPHERALS_XIP_AUX_TD
#define _PERIPHERALS_XIP_AUX_TD

include "base.td"

def XIP_AUXPeripheral : PeripheralType<"XIP_AUX", "Auxiliary DMA access to XIP FIFOs, via fast AHB bus access"> {
  let accessWidth = 32;
  let registers = [
    Register<"STREAM", 0x0, 32, [
      Field<"STREAM", 0, 32, Read>,
    ], "Read the XIP stream FIFO (fast bus access to XIP_CTRL_STREAM_FIFO)">,
    Register<"QMI_DIRECT_TX", 0x4, 32, [
      Field<"DATA", 0, 16, Write, "Data pushed here will be clocked out falling edges of SCK (or before the very first rising edge of SCK, if this is the first pulse). For each byte clocked out, the interface will simultaneously sample one byte, on rising edges of SCK, and push this to the DIRECT_RX FIFO. For 16-bit data, the least-significant byte is transmitted first.">,
      Field<"IWIDTH", 16, 2, Write, "Configure whether this FIFO record is transferred with single/dual/quad interface width (0/1/2). Different widths can be mixed freely.", [
        Enum<"S", 0, "Single width">,
        Enum<"D", 1, "Dual width">,
        Enum<"Q", 2, "Quad width">,
      ]>,
      Field<"DWIDTH", 18, 1, Write, "Data width. If 0, hardware will transmit the 8 LSBs of the DIRECT_TX DATA field, and return an 8-bit value in the 8 LSBs of DIRECT_RX. If 1, the full 16-bit width is used. 8-bit and 16-bit transfers can be mixed freely.">,
      Field<"OE", 19, 1, Write, "Output enable (active-high). For single width (SPI), this field is ignored, and SD0 is always set to output, with SD1 always set to input. For dual and quad width (DSPI/QSPI), this sets whether the relevant SDx pads are set to output whilst transferring this FIFO record. In this case the command/address should have OE set, and the data transfer should have OE set or clear depending on the direction of the transfer.">,
      Field<"NOPUSH", 20, 1, Write, "Inhibit the RX FIFO push that would correspond to this TX FIFO entry. Useful to avoid garbage appearing in the RX FIFO when pushing the command at the beginning of a SPI transfer.">,
    ], "Write to the QMI direct-mode TX FIFO (fast bus access to QMI_DIRECT_TX)">,
    Register<"QMI_DIRECT_RX", 0x8, 32, [
      Field<"QMI_DIRECT_RX", 0, 16, Read, "With each byte clocked out on the serial interface, one byte will simultaneously be clocked in, and will appear in this FIFO. The serial interface will stall when this FIFO is full, to avoid dropping data. When 16-bit data is pushed into the TX FIFO, the corresponding RX FIFO push will also contain 16 bits of data. The least-significant byte is the first one received.">,
    ], "Read from the QMI direct-mode RX FIFO (fast bus access to QMI_DIRECT_RX)">,
  ];
}

class XIP_AUXInstance<string Name, int Base> : PeripheralInstance<Name, Base, XIP_AUXPeripheral>;
def XIP_AUX : XIP_AUXInstance<"XIP_AUX", 0x50500000>;

#endif // _PERIPHERALS_XIP_AUX_TD
