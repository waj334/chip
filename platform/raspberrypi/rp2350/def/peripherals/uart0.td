#ifndef _PERIPHERALS_UART0_TD
#define _PERIPHERALS_UART0_TD

include "base.td"

def UART0Peripheral : PeripheralType<"UART0"> {
  let accessWidth = 32;
  let registers = [
    Register<"UARTDR", 0x0, 32, [
      Field<"DATA", 0, 8, ReadWrite, "Receive (read) data character. Transmit (write) data character.">,
      Field<"FE", 8, 1, Read, "Framing error. When set to 1, it indicates that the received character did not have a valid stop bit (a valid stop bit is 1). In FIFO mode, this error is associated with the character at the top of the FIFO.">,
      Field<"PE", 9, 1, Read, "Parity error. When set to 1, it indicates that the parity of the received data character does not match the parity that the EPS and SPS bits in the Line Control Register, UARTLCR_H. In FIFO mode, this error is associated with the character at the top of the FIFO.">,
      Field<"BE", 10, 1, Read, "Break error. This bit is set to 1 if a break condition was detected, indicating that the received data input was held LOW for longer than a full-word transmission time (defined as start, data, parity and stop bits). In FIFO mode, this error is associated with the character at the top of the FIFO. When a break occurs, only one 0 character is loaded into the FIFO. The next character is only enabled after the receive data input goes to a 1 (marking state), and the next valid start bit is received.">,
      Field<"OE", 11, 1, Read, "Overrun error. This bit is set to 1 if data is received and the receive FIFO is already full. This is cleared to 0 once there is an empty space in the FIFO and a new character can be written to it.">,
    ], "Data Register, UARTDR">,
    Register<"UARTRSR", 0x4, 32, [
      Field<"FE", 0, 1, ReadWriteOneToClear, "Framing error. When set to 1, it indicates that the received character did not have a valid stop bit (a valid stop bit is 1). This bit is cleared to 0 by a write to UARTECR. In FIFO mode, this error is associated with the character at the top of the FIFO.">,
      Field<"PE", 1, 1, ReadWriteOneToClear, "Parity error. When set to 1, it indicates that the parity of the received data character does not match the parity that the EPS and SPS bits in the Line Control Register, UARTLCR_H. This bit is cleared to 0 by a write to UARTECR. In FIFO mode, this error is associated with the character at the top of the FIFO.">,
      Field<"BE", 2, 1, ReadWriteOneToClear, "Break error. This bit is set to 1 if a break condition was detected, indicating that the received data input was held LOW for longer than a full-word transmission time (defined as start, data, parity, and stop bits). This bit is cleared to 0 after a write to UARTECR. In FIFO mode, this error is associated with the character at the top of the FIFO. When a break occurs, only one 0 character is loaded into the FIFO. The next character is only enabled after the receive data input goes to a 1 (marking state) and the next valid start bit is received.">,
      Field<"OE", 3, 1, ReadWriteOneToClear, "Overrun error. This bit is set to 1 if data is received and the FIFO is already full. This bit is cleared to 0 by a write to UARTECR. The FIFO contents remain valid because no more data is written when the FIFO is full, only the contents of the shift register are overwritten. The CPU must now read the data, to empty the FIFO.">,
    ], "Receive Status Register/Error Clear Register, UARTRSR/UARTECR">,
    Register<"UARTFR", 0x18, 32, [
      Field<"CTS", 0, 1, Read, "Clear to send. This bit is the complement of the UART clear to send, nUARTCTS, modem status input. That is, the bit is 1 when nUARTCTS is LOW.">,
      Field<"DSR", 1, 1, Read, "Data set ready. This bit is the complement of the UART data set ready, nUARTDSR, modem status input. That is, the bit is 1 when nUARTDSR is LOW.">,
      Field<"DCD", 2, 1, Read, "Data carrier detect. This bit is the complement of the UART data carrier detect, nUARTDCD, modem status input. That is, the bit is 1 when nUARTDCD is LOW.">,
      Field<"BUSY", 3, 1, Read, "UART busy. If this bit is set to 1, the UART is busy transmitting data. This bit remains set until the complete byte, including all the stop bits, has been sent from the shift register. This bit is set as soon as the transmit FIFO becomes non-empty, regardless of whether the UART is enabled or not.">,
      Field<"RXFE", 4, 1, Read, "Receive FIFO empty. The meaning of this bit depends on the state of the FEN bit in the UARTLCR_H Register. If the FIFO is disabled, this bit is set when the receive holding register is empty. If the FIFO is enabled, the RXFE bit is set when the receive FIFO is empty.">,
      Field<"TXFF", 5, 1, Read, "Transmit FIFO full. The meaning of this bit depends on the state of the FEN bit in the UARTLCR_H Register. If the FIFO is disabled, this bit is set when the transmit holding register is full. If the FIFO is enabled, the TXFF bit is set when the transmit FIFO is full.">,
      Field<"RXFF", 6, 1, Read, "Receive FIFO full. The meaning of this bit depends on the state of the FEN bit in the UARTLCR_H Register. If the FIFO is disabled, this bit is set when the receive holding register is full. If the FIFO is enabled, the RXFF bit is set when the receive FIFO is full.">,
      Field<"TXFE", 7, 1, Read, "Transmit FIFO empty. The meaning of this bit depends on the state of the FEN bit in the Line Control Register, UARTLCR_H. If the FIFO is disabled, this bit is set when the transmit holding register is empty. If the FIFO is enabled, the TXFE bit is set when the transmit FIFO is empty. This bit does not indicate if there is data in the transmit shift register.">,
      Field<"RI", 8, 1, Read, "Ring indicator. This bit is the complement of the UART ring indicator, nUARTRI, modem status input. That is, the bit is 1 when nUARTRI is LOW.">,
    ], "Flag Register, UARTFR">,
    Register<"UARTILPR", 0x20, 32, [
      Field<"ILPDVSR", 0, 8, ReadWrite, "8-bit low-power divisor value. These bits are cleared to 0 at reset.">,
    ], "IrDA Low-Power Counter Register, UARTILPR">,
    Register<"UARTIBRD", 0x24, 32, [
      Field<"BAUD_DIVINT", 0, 16, ReadWrite, "The integer baud rate divisor. These bits are cleared to 0 on reset.">,
    ], "Integer Baud Rate Register, UARTIBRD">,
    Register<"UARTFBRD", 0x28, 32, [
      Field<"BAUD_DIVFRAC", 0, 6, ReadWrite, "The fractional baud rate divisor. These bits are cleared to 0 on reset.">,
    ], "Fractional Baud Rate Register, UARTFBRD">,
    Register<"UARTLCR_H", 0x2c, 32, [
      Field<"BRK", 0, 1, ReadWrite, "Send break. If this bit is set to 1, a low-level is continually output on the UARTTXD output, after completing transmission of the current character. For the proper execution of the break command, the software must set this bit for at least two complete frames. For normal use, this bit must be cleared to 0.">,
      Field<"PEN", 1, 1, ReadWrite, "Parity enable: 0 = parity is disabled and no parity bit added to the data frame 1 = parity checking and generation is enabled.">,
      Field<"EPS", 2, 1, ReadWrite, "Even parity select. Controls the type of parity the UART uses during transmission and reception: 0 = odd parity. The UART generates or checks for an odd number of 1s in the data and parity bits. 1 = even parity. The UART generates or checks for an even number of 1s in the data and parity bits. This bit has no effect when the PEN bit disables parity checking and generation.">,
      Field<"STP2", 3, 1, ReadWrite, "Two stop bits select. If this bit is set to 1, two stop bits are transmitted at the end of the frame. The receive logic does not check for two stop bits being received.">,
      Field<"FEN", 4, 1, ReadWrite, "Enable FIFOs: 0 = FIFOs are disabled (character mode) that is, the FIFOs become 1-byte-deep holding registers 1 = transmit and receive FIFO buffers are enabled (FIFO mode).">,
      Field<"WLEN", 5, 2, ReadWrite, "Word length. These bits indicate the number of data bits transmitted or received in a frame as follows: b11 = 8 bits b10 = 7 bits b01 = 6 bits b00 = 5 bits.">,
      Field<"SPS", 7, 1, ReadWrite, "Stick parity select. 0 = stick parity is disabled 1 = either: * if the EPS bit is 0 then the parity bit is transmitted and checked as a 1 * if the EPS bit is 1 then the parity bit is transmitted and checked as a 0. This bit has no effect when the PEN bit disables parity checking and generation.">,
    ], "Line Control Register, UARTLCR_H">,
    Register<"UARTCR", 0x30, 32, [
      Field<"UARTEN", 0, 1, ReadWrite, "UART enable: 0 = UART is disabled. If the UART is disabled in the middle of transmission or reception, it completes the current character before stopping. 1 = the UART is enabled. Data transmission and reception occurs for either UART signals or SIR signals depending on the setting of the SIREN bit.">,
      Field<"SIREN", 1, 1, ReadWrite, "SIR enable: 0 = IrDA SIR ENDEC is disabled. nSIROUT remains LOW (no light pulse generated), and signal transitions on SIRIN have no effect. 1 = IrDA SIR ENDEC is enabled. Data is transmitted and received on nSIROUT and SIRIN. UARTTXD remains HIGH, in the marking state. Signal transitions on UARTRXD or modem status inputs have no effect. This bit has no effect if the UARTEN bit disables the UART.">,
      Field<"SIRLP", 2, 1, ReadWrite, "SIR low-power IrDA mode. This bit selects the IrDA encoding mode. If this bit is cleared to 0, low-level bits are transmitted as an active high pulse with a width of 3 / 16th of the bit period. If this bit is set to 1, low-level bits are transmitted with a pulse width that is 3 times the period of the IrLPBaud16 input signal, regardless of the selected bit rate. Setting this bit uses less power, but might reduce transmission distances.">,
      Field<"LBE", 7, 1, ReadWrite, "Loopback enable. If this bit is set to 1 and the SIREN bit is set to 1 and the SIRTEST bit in the Test Control Register, UARTTCR is set to 1, then the nSIROUT path is inverted, and fed through to the SIRIN path. The SIRTEST bit in the test register must be set to 1 to override the normal half-duplex SIR operation. This must be the requirement for accessing the test registers during normal operation, and SIRTEST must be cleared to 0 when loopback testing is finished. This feature reduces the amount of external coupling required during system test. If this bit is set to 1, and the SIRTEST bit is set to 0, the UARTTXD path is fed through to the UARTRXD path. In either SIR mode or UART mode, when this bit is set, the modem outputs are also fed through to the modem inputs. This bit is cleared to 0 on reset, to disable loopback.">,
      Field<"TXE", 8, 1, ReadWrite, "Transmit enable. If this bit is set to 1, the transmit section of the UART is enabled. Data transmission occurs for either UART signals, or SIR signals depending on the setting of the SIREN bit. When the UART is disabled in the middle of transmission, it completes the current character before stopping.">,
      Field<"RXE", 9, 1, ReadWrite, "Receive enable. If this bit is set to 1, the receive section of the UART is enabled. Data reception occurs for either UART signals or SIR signals depending on the setting of the SIREN bit. When the UART is disabled in the middle of reception, it completes the current character before stopping.">,
      Field<"DTR", 10, 1, ReadWrite, "Data transmit ready. This bit is the complement of the UART data transmit ready, nUARTDTR, modem status output. That is, when the bit is programmed to a 1 then nUARTDTR is LOW.">,
      Field<"RTS", 11, 1, ReadWrite, "Request to send. This bit is the complement of the UART request to send, nUARTRTS, modem status output. That is, when the bit is programmed to a 1 then nUARTRTS is LOW.">,
      Field<"OUT1", 12, 1, ReadWrite, "This bit is the complement of the UART Out1 (nUARTOut1) modem status output. That is, when the bit is programmed to a 1 the output is 0. For DTE this can be used as Data Carrier Detect (DCD).">,
      Field<"OUT2", 13, 1, ReadWrite, "This bit is the complement of the UART Out2 (nUARTOut2) modem status output. That is, when the bit is programmed to a 1, the output is 0. For DTE this can be used as Ring Indicator (RI).">,
      Field<"RTSEN", 14, 1, ReadWrite, "RTS hardware flow control enable. If this bit is set to 1, RTS hardware flow control is enabled. Data is only requested when there is space in the receive FIFO for it to be received.">,
      Field<"CTSEN", 15, 1, ReadWrite, "CTS hardware flow control enable. If this bit is set to 1, CTS hardware flow control is enabled. Data is only transmitted when the nUARTCTS signal is asserted.">,
    ], "Control Register, UARTCR">,
    Register<"UARTIFLS", 0x34, 32, [
      Field<"TXIFLSEL", 0, 3, ReadWrite, "Transmit interrupt FIFO level select. The trigger points for the transmit interrupt are as follows: b000 = Transmit FIFO becomes <= 1 / 8 full b001 = Transmit FIFO becomes <= 1 / 4 full b010 = Transmit FIFO becomes <= 1 / 2 full b011 = Transmit FIFO becomes <= 3 / 4 full b100 = Transmit FIFO becomes <= 7 / 8 full b101-b111 = reserved.">,
      Field<"RXIFLSEL", 3, 3, ReadWrite, "Receive interrupt FIFO level select. The trigger points for the receive interrupt are as follows: b000 = Receive FIFO becomes >= 1 / 8 full b001 = Receive FIFO becomes >= 1 / 4 full b010 = Receive FIFO becomes >= 1 / 2 full b011 = Receive FIFO becomes >= 3 / 4 full b100 = Receive FIFO becomes >= 7 / 8 full b101-b111 = reserved.">,
    ], "Interrupt FIFO Level Select Register, UARTIFLS">,
    Register<"UARTIMSC", 0x38, 32, [
      Field<"RIMIM", 0, 1, ReadWrite, "nUARTRI modem interrupt mask. A read returns the current mask for the UARTRIINTR interrupt. On a write of 1, the mask of the UARTRIINTR interrupt is set. A write of 0 clears the mask.">,
      Field<"CTSMIM", 1, 1, ReadWrite, "nUARTCTS modem interrupt mask. A read returns the current mask for the UARTCTSINTR interrupt. On a write of 1, the mask of the UARTCTSINTR interrupt is set. A write of 0 clears the mask.">,
      Field<"DCDMIM", 2, 1, ReadWrite, "nUARTDCD modem interrupt mask. A read returns the current mask for the UARTDCDINTR interrupt. On a write of 1, the mask of the UARTDCDINTR interrupt is set. A write of 0 clears the mask.">,
      Field<"DSRMIM", 3, 1, ReadWrite, "nUARTDSR modem interrupt mask. A read returns the current mask for the UARTDSRINTR interrupt. On a write of 1, the mask of the UARTDSRINTR interrupt is set. A write of 0 clears the mask.">,
      Field<"RXIM", 4, 1, ReadWrite, "Receive interrupt mask. A read returns the current mask for the UARTRXINTR interrupt. On a write of 1, the mask of the UARTRXINTR interrupt is set. A write of 0 clears the mask.">,
      Field<"TXIM", 5, 1, ReadWrite, "Transmit interrupt mask. A read returns the current mask for the UARTTXINTR interrupt. On a write of 1, the mask of the UARTTXINTR interrupt is set. A write of 0 clears the mask.">,
      Field<"RTIM", 6, 1, ReadWrite, "Receive timeout interrupt mask. A read returns the current mask for the UARTRTINTR interrupt. On a write of 1, the mask of the UARTRTINTR interrupt is set. A write of 0 clears the mask.">,
      Field<"FEIM", 7, 1, ReadWrite, "Framing error interrupt mask. A read returns the current mask for the UARTFEINTR interrupt. On a write of 1, the mask of the UARTFEINTR interrupt is set. A write of 0 clears the mask.">,
      Field<"PEIM", 8, 1, ReadWrite, "Parity error interrupt mask. A read returns the current mask for the UARTPEINTR interrupt. On a write of 1, the mask of the UARTPEINTR interrupt is set. A write of 0 clears the mask.">,
      Field<"BEIM", 9, 1, ReadWrite, "Break error interrupt mask. A read returns the current mask for the UARTBEINTR interrupt. On a write of 1, the mask of the UARTBEINTR interrupt is set. A write of 0 clears the mask.">,
      Field<"OEIM", 10, 1, ReadWrite, "Overrun error interrupt mask. A read returns the current mask for the UARTOEINTR interrupt. On a write of 1, the mask of the UARTOEINTR interrupt is set. A write of 0 clears the mask.">,
    ], "Interrupt Mask Set/Clear Register, UARTIMSC">,
    Register<"UARTRIS", 0x3c, 32, [
      Field<"RIRMIS", 0, 1, Read, "nUARTRI modem interrupt status. Returns the raw interrupt state of the UARTRIINTR interrupt.">,
      Field<"CTSRMIS", 1, 1, Read, "nUARTCTS modem interrupt status. Returns the raw interrupt state of the UARTCTSINTR interrupt.">,
      Field<"DCDRMIS", 2, 1, Read, "nUARTDCD modem interrupt status. Returns the raw interrupt state of the UARTDCDINTR interrupt.">,
      Field<"DSRRMIS", 3, 1, Read, "nUARTDSR modem interrupt status. Returns the raw interrupt state of the UARTDSRINTR interrupt.">,
      Field<"RXRIS", 4, 1, Read, "Receive interrupt status. Returns the raw interrupt state of the UARTRXINTR interrupt.">,
      Field<"TXRIS", 5, 1, Read, "Transmit interrupt status. Returns the raw interrupt state of the UARTTXINTR interrupt.">,
      Field<"RTRIS", 6, 1, Read, "Receive timeout interrupt status. Returns the raw interrupt state of the UARTRTINTR interrupt. a">,
      Field<"FERIS", 7, 1, Read, "Framing error interrupt status. Returns the raw interrupt state of the UARTFEINTR interrupt.">,
      Field<"PERIS", 8, 1, Read, "Parity error interrupt status. Returns the raw interrupt state of the UARTPEINTR interrupt.">,
      Field<"BERIS", 9, 1, Read, "Break error interrupt status. Returns the raw interrupt state of the UARTBEINTR interrupt.">,
      Field<"OERIS", 10, 1, Read, "Overrun error interrupt status. Returns the raw interrupt state of the UARTOEINTR interrupt.">,
    ], "Raw Interrupt Status Register, UARTRIS">,
    Register<"UARTMIS", 0x40, 32, [
      Field<"RIMMIS", 0, 1, Read, "nUARTRI modem masked interrupt status. Returns the masked interrupt state of the UARTRIINTR interrupt.">,
      Field<"CTSMMIS", 1, 1, Read, "nUARTCTS modem masked interrupt status. Returns the masked interrupt state of the UARTCTSINTR interrupt.">,
      Field<"DCDMMIS", 2, 1, Read, "nUARTDCD modem masked interrupt status. Returns the masked interrupt state of the UARTDCDINTR interrupt.">,
      Field<"DSRMMIS", 3, 1, Read, "nUARTDSR modem masked interrupt status. Returns the masked interrupt state of the UARTDSRINTR interrupt.">,
      Field<"RXMIS", 4, 1, Read, "Receive masked interrupt status. Returns the masked interrupt state of the UARTRXINTR interrupt.">,
      Field<"TXMIS", 5, 1, Read, "Transmit masked interrupt status. Returns the masked interrupt state of the UARTTXINTR interrupt.">,
      Field<"RTMIS", 6, 1, Read, "Receive timeout masked interrupt status. Returns the masked interrupt state of the UARTRTINTR interrupt.">,
      Field<"FEMIS", 7, 1, Read, "Framing error masked interrupt status. Returns the masked interrupt state of the UARTFEINTR interrupt.">,
      Field<"PEMIS", 8, 1, Read, "Parity error masked interrupt status. Returns the masked interrupt state of the UARTPEINTR interrupt.">,
      Field<"BEMIS", 9, 1, Read, "Break error masked interrupt status. Returns the masked interrupt state of the UARTBEINTR interrupt.">,
      Field<"OEMIS", 10, 1, Read, "Overrun error masked interrupt status. Returns the masked interrupt state of the UARTOEINTR interrupt.">,
    ], "Masked Interrupt Status Register, UARTMIS">,
    Register<"UARTICR", 0x44, 32, [
      Field<"RIMIC", 0, 1, ReadWriteOneToClear, "nUARTRI modem interrupt clear. Clears the UARTRIINTR interrupt.">,
      Field<"CTSMIC", 1, 1, ReadWriteOneToClear, "nUARTCTS modem interrupt clear. Clears the UARTCTSINTR interrupt.">,
      Field<"DCDMIC", 2, 1, ReadWriteOneToClear, "nUARTDCD modem interrupt clear. Clears the UARTDCDINTR interrupt.">,
      Field<"DSRMIC", 3, 1, ReadWriteOneToClear, "nUARTDSR modem interrupt clear. Clears the UARTDSRINTR interrupt.">,
      Field<"RXIC", 4, 1, ReadWriteOneToClear, "Receive interrupt clear. Clears the UARTRXINTR interrupt.">,
      Field<"TXIC", 5, 1, ReadWriteOneToClear, "Transmit interrupt clear. Clears the UARTTXINTR interrupt.">,
      Field<"RTIC", 6, 1, ReadWriteOneToClear, "Receive timeout interrupt clear. Clears the UARTRTINTR interrupt.">,
      Field<"FEIC", 7, 1, ReadWriteOneToClear, "Framing error interrupt clear. Clears the UARTFEINTR interrupt.">,
      Field<"PEIC", 8, 1, ReadWriteOneToClear, "Parity error interrupt clear. Clears the UARTPEINTR interrupt.">,
      Field<"BEIC", 9, 1, ReadWriteOneToClear, "Break error interrupt clear. Clears the UARTBEINTR interrupt.">,
      Field<"OEIC", 10, 1, ReadWriteOneToClear, "Overrun error interrupt clear. Clears the UARTOEINTR interrupt.">,
    ], "Interrupt Clear Register, UARTICR">,
    Register<"UARTDMACR", 0x48, 32, [
      Field<"RXDMAE", 0, 1, ReadWrite, "Receive DMA enable. If this bit is set to 1, DMA for the receive FIFO is enabled.">,
      Field<"TXDMAE", 1, 1, ReadWrite, "Transmit DMA enable. If this bit is set to 1, DMA for the transmit FIFO is enabled.">,
      Field<"DMAONERR", 2, 1, ReadWrite, "DMA on error. If this bit is set to 1, the DMA receive request outputs, UARTRXDMASREQ or UARTRXDMABREQ, are disabled when the UART error interrupt is asserted.">,
    ], "DMA Control Register, UARTDMACR">,
    Register<"UARTPERIPHID0", 0xfe0, 32, [
      Field<"PARTNUMBER0", 0, 8, Read, "These bits read back as 0x11">,
    ], "UARTPeriphID0 Register">,
    Register<"UARTPERIPHID1", 0xfe4, 32, [
      Field<"PARTNUMBER1", 0, 4, Read, "These bits read back as 0x0">,
      Field<"DESIGNER0", 4, 4, Read, "These bits read back as 0x1">,
    ], "UARTPeriphID1 Register">,
    Register<"UARTPERIPHID2", 0xfe8, 32, [
      Field<"DESIGNER1", 0, 4, Read, "These bits read back as 0x4">,
      Field<"REVISION", 4, 4, Read, "This field depends on the revision of the UART: r1p0 0x0 r1p1 0x1 r1p3 0x2 r1p4 0x2 r1p5 0x3">,
    ], "UARTPeriphID2 Register">,
    Register<"UARTPERIPHID3", 0xfec, 32, [
      Field<"CONFIGURATION", 0, 8, Read, "These bits read back as 0x00">,
    ], "UARTPeriphID3 Register">,
    Register<"UARTPCELLID0", 0xff0, 32, [
      Field<"UARTPCELLID0", 0, 8, Read, "These bits read back as 0x0D">,
    ], "UARTPCellID0 Register">,
    Register<"UARTPCELLID1", 0xff4, 32, [
      Field<"UARTPCELLID1", 0, 8, Read, "These bits read back as 0xF0">,
    ], "UARTPCellID1 Register">,
    Register<"UARTPCELLID2", 0xff8, 32, [
      Field<"UARTPCELLID2", 0, 8, Read, "These bits read back as 0x05">,
    ], "UARTPCellID2 Register">,
    Register<"UARTPCELLID3", 0xffc, 32, [
      Field<"UARTPCELLID3", 0, 8, Read, "These bits read back as 0xB1">,
    ], "UARTPCellID3 Register">,
  ];
}

class UART0Instance<string Name, int Base> : PeripheralInstance<Name, Base, UART0Peripheral>;
def UART0 : UART0Instance<"UART0", 0x40070000>;
def UART1 : UART0Instance<"UART1", 0x40078000>;

#endif // _PERIPHERALS_UART0_TD
