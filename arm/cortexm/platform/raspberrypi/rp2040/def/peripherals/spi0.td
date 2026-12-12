#ifndef _PERIPHERALS_SPI0_TD
#define _PERIPHERALS_SPI0_TD

include "base.td"

def SPI0Peripheral : PeripheralType<"SPI0"> {
  let accessWidth = 32;
  let registers = [
    Register<"SSPCR0", 0x0, 32, [
      Field<"DSS", 0, 4, ReadWrite, "Data Size Select: 0000 Reserved, undefined operation. 0001 Reserved, undefined operation. 0010 Reserved, undefined operation. 0011 4-bit data. 0100 5-bit data. 0101 6-bit data. 0110 7-bit data. 0111 8-bit data. 1000 9-bit data. 1001 10-bit data. 1010 11-bit data. 1011 12-bit data. 1100 13-bit data. 1101 14-bit data. 1110 15-bit data. 1111 16-bit data.">,
      Field<"FRF", 4, 2, ReadWrite, "Frame format: 00 Motorola SPI frame format. 01 TI synchronous serial frame format. 10 National Microwire frame format. 11 Reserved, undefined operation.">,
      Field<"SPO", 6, 1, ReadWrite, "SSPCLKOUT polarity, applicable to Motorola SPI frame format only. See Motorola SPI frame format on page 2-10.">,
      Field<"SPH", 7, 1, ReadWrite, "SSPCLKOUT phase, applicable to Motorola SPI frame format only. See Motorola SPI frame format on page 2-10.">,
      Field<"SCR", 8, 8, ReadWrite, "Serial clock rate. The value SCR is used to generate the transmit and receive bit rate of the PrimeCell SSP. The bit rate is: F SSPCLK CPSDVSR x (1+SCR) where CPSDVSR is an even value from 2-254, programmed through the SSPCPSR register and SCR is a value from 0-255.">,
    ], "Control register 0, SSPCR0 on page 3-4">,
    Register<"SSPCR1", 0x4, 32, [
      Field<"LBM", 0, 1, ReadWrite, "Loop back mode: 0 Normal serial port operation enabled. 1 Output of transmit serial shifter is connected to input of receive serial shifter internally.">,
      Field<"SSE", 1, 1, ReadWrite, "Synchronous serial port enable: 0 SSP operation disabled. 1 SSP operation enabled.">,
      Field<"MS", 2, 1, ReadWrite, "Master or slave mode select. This bit can be modified only when the PrimeCell SSP is disabled, SSE=0: 0 Device configured as master, default. 1 Device configured as slave.">,
      Field<"SOD", 3, 1, ReadWrite, "Slave-mode output disable. This bit is relevant only in the slave mode, MS=1. In multiple-slave systems, it is possible for an PrimeCell SSP master to broadcast a message to all slaves in the system while ensuring that only one slave drives data onto its serial output line. In such systems the RXD lines from multiple slaves could be tied together. To operate in such systems, the SOD bit can be set if the PrimeCell SSP slave is not supposed to drive the SSPTXD line: 0 SSP can drive the SSPTXD output in slave mode. 1 SSP must not drive the SSPTXD output in slave mode.">,
    ], "Control register 1, SSPCR1 on page 3-5">,
    Register<"SSPDR", 0x8, 32, [
      Field<"DATA", 0, 16, ReadWrite, "Transmit/Receive FIFO: Read Receive FIFO. Write Transmit FIFO. You must right-justify data when the PrimeCell SSP is programmed for a data size that is less than 16 bits. Unused bits at the top are ignored by transmit logic. The receive logic automatically right-justifies.">,
    ], "Data register, SSPDR on page 3-6">,
    Register<"SSPSR", 0xc, 32, [
      Field<"TFE", 0, 1, Read, "Transmit FIFO empty, RO: 0 Transmit FIFO is not empty. 1 Transmit FIFO is empty.">,
      Field<"TNF", 1, 1, Read, "Transmit FIFO not full, RO: 0 Transmit FIFO is full. 1 Transmit FIFO is not full.">,
      Field<"RNE", 2, 1, Read, "Receive FIFO not empty, RO: 0 Receive FIFO is empty. 1 Receive FIFO is not empty.">,
      Field<"RFF", 3, 1, Read, "Receive FIFO full, RO: 0 Receive FIFO is not full. 1 Receive FIFO is full.">,
      Field<"BSY", 4, 1, Read, "PrimeCell SSP busy flag, RO: 0 SSP is idle. 1 SSP is currently transmitting and/or receiving a frame or the transmit FIFO is not empty.">,
    ], "Status register, SSPSR on page 3-7">,
    Register<"SSPCPSR", 0x10, 32, [
      Field<"CPSDVSR", 0, 8, ReadWrite, "Clock prescale divisor. Must be an even number from 2-254, depending on the frequency of SSPCLK. The least significant bit always returns zero on reads.">,
    ], "Clock prescale register, SSPCPSR on page 3-8">,
    Register<"SSPIMSC", 0x14, 32, [
      Field<"RORIM", 0, 1, ReadWrite, "Receive overrun interrupt mask: 0 Receive FIFO written to while full condition interrupt is masked. 1 Receive FIFO written to while full condition interrupt is not masked.">,
      Field<"RTIM", 1, 1, ReadWrite, "Receive timeout interrupt mask: 0 Receive FIFO not empty and no read prior to timeout period interrupt is masked. 1 Receive FIFO not empty and no read prior to timeout period interrupt is not masked.">,
      Field<"RXIM", 2, 1, ReadWrite, "Receive FIFO interrupt mask: 0 Receive FIFO half full or less condition interrupt is masked. 1 Receive FIFO half full or less condition interrupt is not masked.">,
      Field<"TXIM", 3, 1, ReadWrite, "Transmit FIFO interrupt mask: 0 Transmit FIFO half empty or less condition interrupt is masked. 1 Transmit FIFO half empty or less condition interrupt is not masked.">,
    ], "Interrupt mask set or clear register, SSPIMSC on page 3-9">,
    Register<"SSPRIS", 0x18, 32, [
      Field<"RORRIS", 0, 1, Read, "Gives the raw interrupt state, prior to masking, of the SSPRORINTR interrupt">,
      Field<"RTRIS", 1, 1, Read, "Gives the raw interrupt state, prior to masking, of the SSPRTINTR interrupt">,
      Field<"RXRIS", 2, 1, Read, "Gives the raw interrupt state, prior to masking, of the SSPRXINTR interrupt">,
      Field<"TXRIS", 3, 1, Read, "Gives the raw interrupt state, prior to masking, of the SSPTXINTR interrupt">,
    ], "Raw interrupt status register, SSPRIS on page 3-10">,
    Register<"SSPMIS", 0x1c, 32, [
      Field<"RORMIS", 0, 1, Read, "Gives the receive over run masked interrupt status, after masking, of the SSPRORINTR interrupt">,
      Field<"RTMIS", 1, 1, Read, "Gives the receive timeout masked interrupt state, after masking, of the SSPRTINTR interrupt">,
      Field<"RXMIS", 2, 1, Read, "Gives the receive FIFO masked interrupt state, after masking, of the SSPRXINTR interrupt">,
      Field<"TXMIS", 3, 1, Read, "Gives the transmit FIFO masked interrupt state, after masking, of the SSPTXINTR interrupt">,
    ], "Masked interrupt status register, SSPMIS on page 3-11">,
    Register<"SSPICR", 0x20, 32, [
      Field<"RORIC", 0, 1, ReadWriteOneToClear, "Clears the SSPRORINTR interrupt">,
      Field<"RTIC", 1, 1, ReadWriteOneToClear, "Clears the SSPRTINTR interrupt">,
    ], "Interrupt clear register, SSPICR on page 3-11">,
    Register<"SSPDMACR", 0x24, 32, [
      Field<"RXDMAE", 0, 1, ReadWrite, "Receive DMA Enable. If this bit is set to 1, DMA for the receive FIFO is enabled.">,
      Field<"TXDMAE", 1, 1, ReadWrite, "Transmit DMA Enable. If this bit is set to 1, DMA for the transmit FIFO is enabled.">,
    ], "DMA control register, SSPDMACR on page 3-12">,
    Register<"SSPPERIPHID0", 0xfe0, 32, [
      Field<"PARTNUMBER0", 0, 8, Read, "These bits read back as 0x22">,
    ], "Peripheral identification registers, SSPPeriphID0-3 on page 3-13">,
    Register<"SSPPERIPHID1", 0xfe4, 32, [
      Field<"PARTNUMBER1", 0, 4, Read, "These bits read back as 0x0">,
      Field<"DESIGNER0", 4, 4, Read, "These bits read back as 0x1">,
    ], "Peripheral identification registers, SSPPeriphID0-3 on page 3-13">,
    Register<"SSPPERIPHID2", 0xfe8, 32, [
      Field<"DESIGNER1", 0, 4, Read, "These bits read back as 0x4">,
      Field<"REVISION", 4, 4, Read, "These bits return the peripheral revision">,
    ], "Peripheral identification registers, SSPPeriphID0-3 on page 3-13">,
    Register<"SSPPERIPHID3", 0xfec, 32, [
      Field<"CONFIGURATION", 0, 8, Read, "These bits read back as 0x00">,
    ], "Peripheral identification registers, SSPPeriphID0-3 on page 3-13">,
    Register<"SSPPCELLID0", 0xff0, 32, [
      Field<"SSPPCELLID0", 0, 8, Read, "These bits read back as 0x0D">,
    ], "PrimeCell identification registers, SSPPCellID0-3 on page 3-16">,
    Register<"SSPPCELLID1", 0xff4, 32, [
      Field<"SSPPCELLID1", 0, 8, Read, "These bits read back as 0xF0">,
    ], "PrimeCell identification registers, SSPPCellID0-3 on page 3-16">,
    Register<"SSPPCELLID2", 0xff8, 32, [
      Field<"SSPPCELLID2", 0, 8, Read, "These bits read back as 0x05">,
    ], "PrimeCell identification registers, SSPPCellID0-3 on page 3-16">,
    Register<"SSPPCELLID3", 0xffc, 32, [
      Field<"SSPPCELLID3", 0, 8, Read, "These bits read back as 0xB1">,
    ], "PrimeCell identification registers, SSPPCellID0-3 on page 3-16">,
  ];
}

class SPI0Instance<string Name, int Base> : PeripheralInstance<Name, Base, SPI0Peripheral>;
def SPI0 : SPI0Instance<"SPI0", 0x4003c000>;
def SPI1 : SPI0Instance<"SPI1", 0x40040000>;

#endif // _PERIPHERALS_SPI0_TD
