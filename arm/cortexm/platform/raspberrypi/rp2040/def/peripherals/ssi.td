#ifndef _PERIPHERALS_SSI_TD
#define _PERIPHERALS_SSI_TD

include "base.td"

def SSIPeripheral : PeripheralType<"SSI", "DW_apb_ssi has the following features: * APB interface – Allows for easy integration into a DesignWare Synthesizable Components for AMBA 2 implementation. * APB3 and APB4 protocol support. * Scalable APB data bus width – Supports APB data bus widths of 8, 16, and 32 bits. * Serial-master or serial-slave operation – Enables serial communication with serial-master or serial-slave peripheral devices. * Programmable Dual/Quad/Octal SPI support in Master Mode. * Dual Data Rate (DDR) and Read Data Strobe (RDS) Support - Enables the DW_apb_ssi master to perform operations with the device in DDR and RDS modes when working in Dual/Quad/Octal mode of operation. * Data Mask Support - Enables the DW_apb_ssi to selectively update the bytes in the device. This feature is applicable only in enhanced SPI modes. * eXecute-In-Place (XIP) support - Enables the DW_apb_ssi master to behave as a memory mapped I/O and fetches the data from the device based on the APB read request. This feature is applicable only in enhanced SPI modes. * DMA Controller Interface – Enables the DW_apb_ssi to interface to a DMA controller over the bus using a handshaking interface for transfer requests. * Independent masking of interrupts – Master collision, transmit FIFO overflow, transmit FIFO empty, receive FIFO full, receive FIFO underflow, and receive FIFO overflow interrupts can all be masked independently. * Multi-master contention detection – Informs the processor of multiple serial-master accesses on the serial bus. * Bypass of meta-stability flip-flops for synchronous clocks – When the APB clock (pclk) and the DW_apb_ssi serial clock (ssi_clk) are synchronous, meta-stable flip-flops are not used when transferring control signals across these clock domains. * Programmable delay on the sample time of the received serial data bit (rxd); enables programmable control of routing delays resulting in higher serial data-bit rates. * Programmable features: - Serial interface operation – Choice of Motorola SPI, Texas Instruments Synchronous Serial Protocol or National Semiconductor Microwire. - Clock bit-rate – Dynamic control of the serial bit rate of the data transfer; used in only serial-master mode of operation. - Data Item size (4 to 32 bits) – Item size of each data transfer under the control of the programmer. * Configured features: - FIFO depth – 16 words deep. The FIFO width is fixed at 32 bits. - 1 slave select output. - Hardware slave-select – Dedicated hardware slave-select line. - Combined interrupt line - one combined interrupt line from the DW_apb_ssi to the interrupt controller. - Interrupt polarity – active high interrupt lines. - Serial clock polarity – low serial-clock polarity directly after reset. - Serial clock phase – capture on first edge of serial-clock directly after reset."> {
  let accessWidth = 32;
  let registers = [
    Register<"CTRLR0", 0x0, 32, [
      Field<"DFS", 0, 4, ReadWrite, "Data frame size">,
      Field<"FRF", 4, 2, ReadWrite, "Frame format">,
      Field<"SCPH", 6, 1, ReadWrite, "Serial clock phase">,
      Field<"SCPOL", 7, 1, ReadWrite, "Serial clock polarity">,
      Field<"TMOD", 8, 2, ReadWrite, "Transfer mode", [
        Enum<"TX_AND_RX", 0, "Both transmit and receive">,
        Enum<"TX_ONLY", 1, "Transmit only (not for FRF == 0, standard SPI mode)">,
        Enum<"RX_ONLY", 2, "Receive only (not for FRF == 0, standard SPI mode)">,
        Enum<"EEPROM_READ", 3, "EEPROM read mode (TX then RX; RX starts after control data TX'd)">,
      ]>,
      Field<"SLV_OE", 10, 1, ReadWrite, "Slave output enable">,
      Field<"SRL", 11, 1, ReadWrite, "Shift register loop (test mode)">,
      Field<"CFS", 12, 4, ReadWrite, "Control frame size Value of n -> n+1 clocks per frame.">,
      Field<"DFS_32", 16, 5, ReadWrite, "Data frame size in 32b transfer mode Value of n -> n+1 clocks per frame.">,
      Field<"SPI_FRF", 21, 2, ReadWrite, "SPI frame format", [
        Enum<"STD", 0, "Standard 1-bit SPI frame format; 1 bit per SCK, full-duplex">,
        Enum<"DUAL", 1, "Dual-SPI frame format; two bits per SCK, half-duplex">,
        Enum<"QUAD", 2, "Quad-SPI frame format; four bits per SCK, half-duplex">,
      ]>,
      Field<"SSTE", 24, 1, ReadWrite, "Slave select toggle enable">,
    ], "Control register 0">,
    Register<"CTRLR1", 0x4, 32, [
      Field<"NDF", 0, 16, ReadWrite, "Number of data frames">,
    ], "Master Control register 1">,
    Register<"SSIENR", 0x8, 32, [
      Field<"SSI_EN", 0, 1, ReadWrite, "SSI enable">,
    ], "SSI Enable">,
    Register<"MWCR", 0xc, 32, [
      Field<"MWMOD", 0, 1, ReadWrite, "Microwire transfer mode">,
      Field<"MDD", 1, 1, ReadWrite, "Microwire control">,
      Field<"MHS", 2, 1, ReadWrite, "Microwire handshaking">,
    ], "Microwire Control">,
    Register<"SER", 0x10, 32, [
      Field<"SER", 0, 1, ReadWrite, "For each bit: 0 -> slave not selected 1 -> slave selected">,
    ], "Slave enable">,
    Register<"BAUDR", 0x14, 32, [
      Field<"SCKDV", 0, 16, ReadWrite, "SSI clock divider">,
    ], "Baud rate">,
    Register<"TXFTLR", 0x18, 32, [
      Field<"TFT", 0, 8, ReadWrite, "Transmit FIFO threshold">,
    ], "TX FIFO threshold level">,
    Register<"RXFTLR", 0x1c, 32, [
      Field<"RFT", 0, 8, ReadWrite, "Receive FIFO threshold">,
    ], "RX FIFO threshold level">,
    Register<"TXFLR", 0x20, 32, [
      Field<"TFTFL", 0, 8, Read, "Transmit FIFO level">,
    ], "TX FIFO level">,
    Register<"RXFLR", 0x24, 32, [
      Field<"RXTFL", 0, 8, Read, "Receive FIFO level">,
    ], "RX FIFO level">,
    Register<"SR", 0x28, 32, [
      Field<"BUSY", 0, 1, Read, "SSI busy flag">,
      Field<"TFNF", 1, 1, Read, "Transmit FIFO not full">,
      Field<"TFE", 2, 1, Read, "Transmit FIFO empty">,
      Field<"RFNE", 3, 1, Read, "Receive FIFO not empty">,
      Field<"RFF", 4, 1, Read, "Receive FIFO full">,
      Field<"TXE", 5, 1, Read, "Transmission error">,
      Field<"DCOL", 6, 1, Read, "Data collision error">,
    ], "Status register">,
    Register<"IMR", 0x2c, 32, [
      Field<"TXEIM", 0, 1, ReadWrite, "Transmit FIFO empty interrupt mask">,
      Field<"TXOIM", 1, 1, ReadWrite, "Transmit FIFO overflow interrupt mask">,
      Field<"RXUIM", 2, 1, ReadWrite, "Receive FIFO underflow interrupt mask">,
      Field<"RXOIM", 3, 1, ReadWrite, "Receive FIFO overflow interrupt mask">,
      Field<"RXFIM", 4, 1, ReadWrite, "Receive FIFO full interrupt mask">,
      Field<"MSTIM", 5, 1, ReadWrite, "Multi-master contention interrupt mask">,
    ], "Interrupt mask">,
    Register<"ISR", 0x30, 32, [
      Field<"TXEIS", 0, 1, Read, "Transmit FIFO empty interrupt status">,
      Field<"TXOIS", 1, 1, Read, "Transmit FIFO overflow interrupt status">,
      Field<"RXUIS", 2, 1, Read, "Receive FIFO underflow interrupt status">,
      Field<"RXOIS", 3, 1, Read, "Receive FIFO overflow interrupt status">,
      Field<"RXFIS", 4, 1, Read, "Receive FIFO full interrupt status">,
      Field<"MSTIS", 5, 1, Read, "Multi-master contention interrupt status">,
    ], "Interrupt status">,
    Register<"RISR", 0x34, 32, [
      Field<"TXEIR", 0, 1, Read, "Transmit FIFO empty raw interrupt status">,
      Field<"TXOIR", 1, 1, Read, "Transmit FIFO overflow raw interrupt status">,
      Field<"RXUIR", 2, 1, Read, "Receive FIFO underflow raw interrupt status">,
      Field<"RXOIR", 3, 1, Read, "Receive FIFO overflow raw interrupt status">,
      Field<"RXFIR", 4, 1, Read, "Receive FIFO full raw interrupt status">,
      Field<"MSTIR", 5, 1, Read, "Multi-master contention raw interrupt status">,
    ], "Raw interrupt status">,
    Register<"TXOICR", 0x38, 32, [
      Field<"TXOICR", 0, 1, Read, "Clear-on-read transmit FIFO overflow interrupt">,
    ], "TX FIFO overflow interrupt clear">,
    Register<"RXOICR", 0x3c, 32, [
      Field<"RXOICR", 0, 1, Read, "Clear-on-read receive FIFO overflow interrupt">,
    ], "RX FIFO overflow interrupt clear">,
    Register<"RXUICR", 0x40, 32, [
      Field<"RXUICR", 0, 1, Read, "Clear-on-read receive FIFO underflow interrupt">,
    ], "RX FIFO underflow interrupt clear">,
    Register<"MSTICR", 0x44, 32, [
      Field<"MSTICR", 0, 1, Read, "Clear-on-read multi-master contention interrupt">,
    ], "Multi-master interrupt clear">,
    Register<"ICR", 0x48, 32, [
      Field<"ICR", 0, 1, Read, "Clear-on-read all active interrupts">,
    ], "Interrupt clear">,
    Register<"DMACR", 0x4c, 32, [
      Field<"RDMAE", 0, 1, ReadWrite, "Receive DMA enable">,
      Field<"TDMAE", 1, 1, ReadWrite, "Transmit DMA enable">,
    ], "DMA control">,
    Register<"DMATDLR", 0x50, 32, [
      Field<"DMATDL", 0, 8, ReadWrite, "Transmit data watermark level">,
    ], "DMA TX data level">,
    Register<"DMARDLR", 0x54, 32, [
      Field<"DMARDL", 0, 8, ReadWrite, "Receive data watermark level (DMARDLR+1)">,
    ], "DMA RX data level">,
    Register<"IDR", 0x58, 32, [
      Field<"IDCODE", 0, 32, Read, "Peripheral dentification code">,
    ], "Identification register">,
    Register<"SSI_VERSION_ID", 0x5c, 32, [
      Field<"SSI_COMP_VERSION", 0, 32, Read, "SNPS component version (format X.YY)">,
    ], "Version ID">,
    Register<"DR0", 0x60, 32, [
      Field<"DR", 0, 32, ReadWrite, "First data register of 36">,
    ], "Data Register 0 (of 36)">,
    Register<"RX_SAMPLE_DLY", 0xf0, 32, [
      Field<"RSD", 0, 8, ReadWrite, "RXD sample delay (in SCLK cycles)">,
    ], "RX sample delay">,
    Register<"SPI_CTRLR0", 0xf4, 32, [
      Field<"TRANS_TYPE", 0, 2, ReadWrite, "Address and instruction transfer format", [
        Enum<"1C1A", 0, "Command and address both in standard SPI frame format">,
        Enum<"1C2A", 1, "Command in standard SPI format, address in format specified by FRF">,
        Enum<"2C2A", 2, "Command and address both in format specified by FRF (e.g. Dual-SPI)">,
      ]>,
      Field<"ADDR_L", 2, 4, ReadWrite, "Address length (0b-60b in 4b increments)">,
      Field<"INST_L", 8, 2, ReadWrite, "Instruction length (0/4/8/16b)", [
        Enum<"NONE", 0, "No instruction">,
        Enum<"4B", 1, "4-bit instruction">,
        Enum<"8B", 2, "8-bit instruction">,
        Enum<"16B", 3, "16-bit instruction">,
      ]>,
      Field<"WAIT_CYCLES", 11, 5, ReadWrite, "Wait cycles between control frame transmit and data reception (in SCLK cycles)">,
      Field<"SPI_DDR_EN", 16, 1, ReadWrite, "SPI DDR transfer enable">,
      Field<"INST_DDR_EN", 17, 1, ReadWrite, "Instruction DDR transfer enable">,
      Field<"SPI_RXDS_EN", 18, 1, ReadWrite, "Read data strobe enable">,
      Field<"XIP_CMD", 24, 8, ReadWrite, "SPI Command to send in XIP mode (INST_L = 8-bit) or to append to Address (INST_L = 0-bit)">,
    ], "SPI control">,
    Register<"TXD_DRIVE_EDGE", 0xf8, 32, [
      Field<"TDE", 0, 8, ReadWrite, "TXD drive edge">,
    ], "TX drive edge">,
  ];
}

class SSIInstance<string Name, int Base> : PeripheralInstance<Name, Base, SSIPeripheral>;
def SSI : SSIInstance<"SSI", 0x18000000>;

#endif // _PERIPHERALS_SSI_TD
