#ifndef _PERIPHERALS_LCDIF_TD
#define _PERIPHERALS_LCDIF_TD

include "base.td"

def LCDIFPeripheral : PeripheralType<"LCDIF", "LCDIF Register Reference Index"> {
  let accessWidth = 32;
  let registers = [
    Register<"CTRL", 0x0, 32, [
      Field<"RUN", 0, 1, ReadWrite, "When this bit is set by software, the LCDIF will begin transferring data between the SoC and the display">,
      Field<"DATA_FORMAT_24_BIT", 1, 1, ReadWrite, "Used only when WORD_LENGTH = 3, i", [
        Enum<"ALL_24_BITS_VALID", 0, "Data input to the block is in 24 bpp format, such that all RGB 888 data is contained in 24 bits.">,
        Enum<"DROP_UPPER_2_BITS_PER_BYTE", 1, "Data input to the block is actually RGB 18 bpp, but there is 1 color per byte, hence the upper 2 bits in each byte do not contain any useful data, and should be dropped.">,
      ]>,
      Field<"DATA_FORMAT_18_BIT", 2, 1, ReadWrite, "Used only when WORD_LENGTH = 2, i.e. 18-bit.", [
        Enum<"LOWER_18_BITS_VALID", 0, "Data input to the block is in 18 bpp format, such that lower 18 bits contain RGB 666 and upper 14 bits do not contain any useful data.">,
        Enum<"UPPER_18_BITS_VALID", 1, "Data input to the block is in 18 bpp format, such that upper 18 bits contain RGB 666 and lower 14 bits do not contain any useful data.">,
      ]>,
      Field<"DATA_FORMAT_16_BIT", 3, 1, ReadWrite, "When this bit is 1 and WORD_LENGTH = 0, it implies that the 16-bit data is in ARGB555 format">,
      Field<"MASTER", 5, 1, ReadWrite, "Set this bit to make the LCDIF act as a bus master">,
      Field<"ENABLE_PXP_HANDSHAKE", 6, 1, ReadWrite, "If this bit is set and LCDIF_MASTER bit is set, the LCDIF will act as bus master and the handshake mechanism between LCDIF and PXP will be turned on">,
      Field<"WORD_LENGTH", 8, 2, ReadWrite, "Input data format.", [
        Enum<"16_BIT", 0, "Input data is 16 bits per pixel.">,
        Enum<"8_BIT", 1, "Input data is 8 bits wide.">,
        Enum<"18_BIT", 2, "Input data is 18 bits per pixel.">,
        Enum<"24_BIT", 3, "Input data is 24 bits per pixel.">,
      ]>,
      Field<"LCD_DATABUS_WIDTH", 10, 2, ReadWrite, "LCD Data bus transfer width.", [
        Enum<"16_BIT", 0, "16-bit data bus mode.">,
        Enum<"8_BIT", 1, "8-bit data bus mode.">,
        Enum<"18_BIT", 2, "18-bit data bus mode.">,
        Enum<"24_BIT", 3, "24-bit data bus mode.">,
      ]>,
      Field<"CSC_DATA_SWIZZLE", 12, 2, ReadWrite, "This field specifies how to swap the bytes after the data has been converted into an internal representation of 24 bits per pixel and before it is transmitted over the LCD interface bus", [
        Enum<"NO_SWAP", 0, "No byte swapping.(Little endian)">,
        Enum<"BIG_ENDIAN_SWAP", 1, "Big Endian swap (swap bytes 0,3 and 1,2).">,
        Enum<"HWD_SWAP", 2, "Swap half-words.">,
        Enum<"HWD_BYTE_SWAP", 3, "Swap bytes within each half-word.">,
      ]>,
      Field<"INPUT_DATA_SWIZZLE", 14, 2, ReadWrite, "This field specifies how to swap the bytes fetched by the bus master interface", [
        Enum<"NO_SWAP", 0, "No byte swapping.(Little endian)">,
        Enum<"BIG_ENDIAN_SWAP", 1, "Big Endian swap (swap bytes 0,3 and 1,2).">,
        Enum<"HWD_SWAP", 2, "Swap half-words.">,
        Enum<"HWD_BYTE_SWAP", 3, "Swap bytes within each half-word.">,
      ]>,
      Field<"DOTCLK_MODE", 17, 1, ReadWrite, "Set this bit to 1 to make the hardware go into the DOTCLK mode, i">,
      Field<"BYPASS_COUNT", 19, 1, ReadWrite, "When this bit is 0, it means that LCDIF will stop the block operation and turn off the RUN bit after the amount of data indicated by the LCDIF_TRANSFER_COUNT register has been transferred out">,
      Field<"SHIFT_NUM_BITS", 21, 5, ReadWrite, "The data to be transmitted is shifted left or right by this number of bits.">,
      Field<"DATA_SHIFT_DIR", 26, 1, ReadWrite, "Use this bit to determine the direction of shift of transmit data.", [
        Enum<"TXDATA_SHIFT_LEFT", 0, "Data to be transmitted is shifted LEFT by SHIFT_NUM_BITS bits.">,
        Enum<"TXDATA_SHIFT_RIGHT", 1, "Data to be transmitted is shifted RIGHT by SHIFT_NUM_BITS bits.">,
      ]>,
      Field<"CLKGATE", 30, 1, ReadWrite, "This bit must be set to zero for normal operation">,
      Field<"SFTRST", 31, 1, ReadWrite, "This bit must be set to zero to enable normal operation of the LCDIF">,
    ], "LCDIF General Control Register">,
    Register<"CTRL_SET", 0x4, 32, [
      Field<"RUN", 0, 1, ReadWrite, "When this bit is set by software, the LCDIF will begin transferring data between the SoC and the display">,
      Field<"DATA_FORMAT_24_BIT", 1, 1, ReadWrite, "Used only when WORD_LENGTH = 3, i", [
        Enum<"ALL_24_BITS_VALID", 0, "Data input to the block is in 24 bpp format, such that all RGB 888 data is contained in 24 bits.">,
        Enum<"DROP_UPPER_2_BITS_PER_BYTE", 1, "Data input to the block is actually RGB 18 bpp, but there is 1 color per byte, hence the upper 2 bits in each byte do not contain any useful data, and should be dropped.">,
      ]>,
      Field<"DATA_FORMAT_18_BIT", 2, 1, ReadWrite, "Used only when WORD_LENGTH = 2, i.e. 18-bit.", [
        Enum<"LOWER_18_BITS_VALID", 0, "Data input to the block is in 18 bpp format, such that lower 18 bits contain RGB 666 and upper 14 bits do not contain any useful data.">,
        Enum<"UPPER_18_BITS_VALID", 1, "Data input to the block is in 18 bpp format, such that upper 18 bits contain RGB 666 and lower 14 bits do not contain any useful data.">,
      ]>,
      Field<"DATA_FORMAT_16_BIT", 3, 1, ReadWrite, "When this bit is 1 and WORD_LENGTH = 0, it implies that the 16-bit data is in ARGB555 format">,
      Field<"MASTER", 5, 1, ReadWrite, "Set this bit to make the LCDIF act as a bus master">,
      Field<"ENABLE_PXP_HANDSHAKE", 6, 1, ReadWrite, "If this bit is set and LCDIF_MASTER bit is set, the LCDIF will act as bus master and the handshake mechanism between LCDIF and PXP will be turned on">,
      Field<"WORD_LENGTH", 8, 2, ReadWrite, "Input data format.", [
        Enum<"16_BIT", 0, "Input data is 16 bits per pixel.">,
        Enum<"8_BIT", 1, "Input data is 8 bits wide.">,
        Enum<"18_BIT", 2, "Input data is 18 bits per pixel.">,
        Enum<"24_BIT", 3, "Input data is 24 bits per pixel.">,
      ]>,
      Field<"LCD_DATABUS_WIDTH", 10, 2, ReadWrite, "LCD Data bus transfer width.", [
        Enum<"16_BIT", 0, "16-bit data bus mode.">,
        Enum<"8_BIT", 1, "8-bit data bus mode.">,
        Enum<"18_BIT", 2, "18-bit data bus mode.">,
        Enum<"24_BIT", 3, "24-bit data bus mode.">,
      ]>,
      Field<"CSC_DATA_SWIZZLE", 12, 2, ReadWrite, "This field specifies how to swap the bytes after the data has been converted into an internal representation of 24 bits per pixel and before it is transmitted over the LCD interface bus", [
        Enum<"NO_SWAP", 0, "No byte swapping.(Little endian)">,
        Enum<"BIG_ENDIAN_SWAP", 1, "Big Endian swap (swap bytes 0,3 and 1,2).">,
        Enum<"HWD_SWAP", 2, "Swap half-words.">,
        Enum<"HWD_BYTE_SWAP", 3, "Swap bytes within each half-word.">,
      ]>,
      Field<"INPUT_DATA_SWIZZLE", 14, 2, ReadWrite, "This field specifies how to swap the bytes fetched by the bus master interface", [
        Enum<"NO_SWAP", 0, "No byte swapping.(Little endian)">,
        Enum<"BIG_ENDIAN_SWAP", 1, "Big Endian swap (swap bytes 0,3 and 1,2).">,
        Enum<"HWD_SWAP", 2, "Swap half-words.">,
        Enum<"HWD_BYTE_SWAP", 3, "Swap bytes within each half-word.">,
      ]>,
      Field<"DOTCLK_MODE", 17, 1, ReadWrite, "Set this bit to 1 to make the hardware go into the DOTCLK mode, i">,
      Field<"BYPASS_COUNT", 19, 1, ReadWrite, "When this bit is 0, it means that LCDIF will stop the block operation and turn off the RUN bit after the amount of data indicated by the LCDIF_TRANSFER_COUNT register has been transferred out">,
      Field<"SHIFT_NUM_BITS", 21, 5, ReadWrite, "The data to be transmitted is shifted left or right by this number of bits.">,
      Field<"DATA_SHIFT_DIR", 26, 1, ReadWrite, "Use this bit to determine the direction of shift of transmit data.", [
        Enum<"TXDATA_SHIFT_LEFT", 0, "Data to be transmitted is shifted LEFT by SHIFT_NUM_BITS bits.">,
        Enum<"TXDATA_SHIFT_RIGHT", 1, "Data to be transmitted is shifted RIGHT by SHIFT_NUM_BITS bits.">,
      ]>,
      Field<"CLKGATE", 30, 1, ReadWrite, "This bit must be set to zero for normal operation">,
      Field<"SFTRST", 31, 1, ReadWrite, "This bit must be set to zero to enable normal operation of the LCDIF">,
    ], "LCDIF General Control Register">,
    Register<"CTRL_CLR", 0x8, 32, [
      Field<"RUN", 0, 1, ReadWrite, "When this bit is set by software, the LCDIF will begin transferring data between the SoC and the display">,
      Field<"DATA_FORMAT_24_BIT", 1, 1, ReadWrite, "Used only when WORD_LENGTH = 3, i", [
        Enum<"ALL_24_BITS_VALID", 0, "Data input to the block is in 24 bpp format, such that all RGB 888 data is contained in 24 bits.">,
        Enum<"DROP_UPPER_2_BITS_PER_BYTE", 1, "Data input to the block is actually RGB 18 bpp, but there is 1 color per byte, hence the upper 2 bits in each byte do not contain any useful data, and should be dropped.">,
      ]>,
      Field<"DATA_FORMAT_18_BIT", 2, 1, ReadWrite, "Used only when WORD_LENGTH = 2, i.e. 18-bit.", [
        Enum<"LOWER_18_BITS_VALID", 0, "Data input to the block is in 18 bpp format, such that lower 18 bits contain RGB 666 and upper 14 bits do not contain any useful data.">,
        Enum<"UPPER_18_BITS_VALID", 1, "Data input to the block is in 18 bpp format, such that upper 18 bits contain RGB 666 and lower 14 bits do not contain any useful data.">,
      ]>,
      Field<"DATA_FORMAT_16_BIT", 3, 1, ReadWrite, "When this bit is 1 and WORD_LENGTH = 0, it implies that the 16-bit data is in ARGB555 format">,
      Field<"MASTER", 5, 1, ReadWrite, "Set this bit to make the LCDIF act as a bus master">,
      Field<"ENABLE_PXP_HANDSHAKE", 6, 1, ReadWrite, "If this bit is set and LCDIF_MASTER bit is set, the LCDIF will act as bus master and the handshake mechanism between LCDIF and PXP will be turned on">,
      Field<"WORD_LENGTH", 8, 2, ReadWrite, "Input data format.", [
        Enum<"16_BIT", 0, "Input data is 16 bits per pixel.">,
        Enum<"8_BIT", 1, "Input data is 8 bits wide.">,
        Enum<"18_BIT", 2, "Input data is 18 bits per pixel.">,
        Enum<"24_BIT", 3, "Input data is 24 bits per pixel.">,
      ]>,
      Field<"LCD_DATABUS_WIDTH", 10, 2, ReadWrite, "LCD Data bus transfer width.", [
        Enum<"16_BIT", 0, "16-bit data bus mode.">,
        Enum<"8_BIT", 1, "8-bit data bus mode.">,
        Enum<"18_BIT", 2, "18-bit data bus mode.">,
        Enum<"24_BIT", 3, "24-bit data bus mode.">,
      ]>,
      Field<"CSC_DATA_SWIZZLE", 12, 2, ReadWrite, "This field specifies how to swap the bytes after the data has been converted into an internal representation of 24 bits per pixel and before it is transmitted over the LCD interface bus", [
        Enum<"NO_SWAP", 0, "No byte swapping.(Little endian)">,
        Enum<"BIG_ENDIAN_SWAP", 1, "Big Endian swap (swap bytes 0,3 and 1,2).">,
        Enum<"HWD_SWAP", 2, "Swap half-words.">,
        Enum<"HWD_BYTE_SWAP", 3, "Swap bytes within each half-word.">,
      ]>,
      Field<"INPUT_DATA_SWIZZLE", 14, 2, ReadWrite, "This field specifies how to swap the bytes fetched by the bus master interface", [
        Enum<"NO_SWAP", 0, "No byte swapping.(Little endian)">,
        Enum<"BIG_ENDIAN_SWAP", 1, "Big Endian swap (swap bytes 0,3 and 1,2).">,
        Enum<"HWD_SWAP", 2, "Swap half-words.">,
        Enum<"HWD_BYTE_SWAP", 3, "Swap bytes within each half-word.">,
      ]>,
      Field<"DOTCLK_MODE", 17, 1, ReadWrite, "Set this bit to 1 to make the hardware go into the DOTCLK mode, i">,
      Field<"BYPASS_COUNT", 19, 1, ReadWrite, "When this bit is 0, it means that LCDIF will stop the block operation and turn off the RUN bit after the amount of data indicated by the LCDIF_TRANSFER_COUNT register has been transferred out">,
      Field<"SHIFT_NUM_BITS", 21, 5, ReadWrite, "The data to be transmitted is shifted left or right by this number of bits.">,
      Field<"DATA_SHIFT_DIR", 26, 1, ReadWrite, "Use this bit to determine the direction of shift of transmit data.", [
        Enum<"TXDATA_SHIFT_LEFT", 0, "Data to be transmitted is shifted LEFT by SHIFT_NUM_BITS bits.">,
        Enum<"TXDATA_SHIFT_RIGHT", 1, "Data to be transmitted is shifted RIGHT by SHIFT_NUM_BITS bits.">,
      ]>,
      Field<"CLKGATE", 30, 1, ReadWrite, "This bit must be set to zero for normal operation">,
      Field<"SFTRST", 31, 1, ReadWrite, "This bit must be set to zero to enable normal operation of the LCDIF">,
    ], "LCDIF General Control Register">,
    Register<"CTRL_TOG", 0xc, 32, [
      Field<"RUN", 0, 1, ReadWrite, "When this bit is set by software, the LCDIF will begin transferring data between the SoC and the display">,
      Field<"DATA_FORMAT_24_BIT", 1, 1, ReadWrite, "Used only when WORD_LENGTH = 3, i", [
        Enum<"ALL_24_BITS_VALID", 0, "Data input to the block is in 24 bpp format, such that all RGB 888 data is contained in 24 bits.">,
        Enum<"DROP_UPPER_2_BITS_PER_BYTE", 1, "Data input to the block is actually RGB 18 bpp, but there is 1 color per byte, hence the upper 2 bits in each byte do not contain any useful data, and should be dropped.">,
      ]>,
      Field<"DATA_FORMAT_18_BIT", 2, 1, ReadWrite, "Used only when WORD_LENGTH = 2, i.e. 18-bit.", [
        Enum<"LOWER_18_BITS_VALID", 0, "Data input to the block is in 18 bpp format, such that lower 18 bits contain RGB 666 and upper 14 bits do not contain any useful data.">,
        Enum<"UPPER_18_BITS_VALID", 1, "Data input to the block is in 18 bpp format, such that upper 18 bits contain RGB 666 and lower 14 bits do not contain any useful data.">,
      ]>,
      Field<"DATA_FORMAT_16_BIT", 3, 1, ReadWrite, "When this bit is 1 and WORD_LENGTH = 0, it implies that the 16-bit data is in ARGB555 format">,
      Field<"MASTER", 5, 1, ReadWrite, "Set this bit to make the LCDIF act as a bus master">,
      Field<"ENABLE_PXP_HANDSHAKE", 6, 1, ReadWrite, "If this bit is set and LCDIF_MASTER bit is set, the LCDIF will act as bus master and the handshake mechanism between LCDIF and PXP will be turned on">,
      Field<"WORD_LENGTH", 8, 2, ReadWrite, "Input data format.", [
        Enum<"16_BIT", 0, "Input data is 16 bits per pixel.">,
        Enum<"8_BIT", 1, "Input data is 8 bits wide.">,
        Enum<"18_BIT", 2, "Input data is 18 bits per pixel.">,
        Enum<"24_BIT", 3, "Input data is 24 bits per pixel.">,
      ]>,
      Field<"LCD_DATABUS_WIDTH", 10, 2, ReadWrite, "LCD Data bus transfer width.", [
        Enum<"16_BIT", 0, "16-bit data bus mode.">,
        Enum<"8_BIT", 1, "8-bit data bus mode.">,
        Enum<"18_BIT", 2, "18-bit data bus mode.">,
        Enum<"24_BIT", 3, "24-bit data bus mode.">,
      ]>,
      Field<"CSC_DATA_SWIZZLE", 12, 2, ReadWrite, "This field specifies how to swap the bytes after the data has been converted into an internal representation of 24 bits per pixel and before it is transmitted over the LCD interface bus", [
        Enum<"NO_SWAP", 0, "No byte swapping.(Little endian)">,
        Enum<"BIG_ENDIAN_SWAP", 1, "Big Endian swap (swap bytes 0,3 and 1,2).">,
        Enum<"HWD_SWAP", 2, "Swap half-words.">,
        Enum<"HWD_BYTE_SWAP", 3, "Swap bytes within each half-word.">,
      ]>,
      Field<"INPUT_DATA_SWIZZLE", 14, 2, ReadWrite, "This field specifies how to swap the bytes fetched by the bus master interface", [
        Enum<"NO_SWAP", 0, "No byte swapping.(Little endian)">,
        Enum<"BIG_ENDIAN_SWAP", 1, "Big Endian swap (swap bytes 0,3 and 1,2).">,
        Enum<"HWD_SWAP", 2, "Swap half-words.">,
        Enum<"HWD_BYTE_SWAP", 3, "Swap bytes within each half-word.">,
      ]>,
      Field<"DOTCLK_MODE", 17, 1, ReadWrite, "Set this bit to 1 to make the hardware go into the DOTCLK mode, i">,
      Field<"BYPASS_COUNT", 19, 1, ReadWrite, "When this bit is 0, it means that LCDIF will stop the block operation and turn off the RUN bit after the amount of data indicated by the LCDIF_TRANSFER_COUNT register has been transferred out">,
      Field<"SHIFT_NUM_BITS", 21, 5, ReadWrite, "The data to be transmitted is shifted left or right by this number of bits.">,
      Field<"DATA_SHIFT_DIR", 26, 1, ReadWrite, "Use this bit to determine the direction of shift of transmit data.", [
        Enum<"TXDATA_SHIFT_LEFT", 0, "Data to be transmitted is shifted LEFT by SHIFT_NUM_BITS bits.">,
        Enum<"TXDATA_SHIFT_RIGHT", 1, "Data to be transmitted is shifted RIGHT by SHIFT_NUM_BITS bits.">,
      ]>,
      Field<"CLKGATE", 30, 1, ReadWrite, "This bit must be set to zero for normal operation">,
      Field<"SFTRST", 31, 1, ReadWrite, "This bit must be set to zero to enable normal operation of the LCDIF">,
    ], "LCDIF General Control Register">,
    Register<"CTRL1", 0x10, 32, [
      Field<"VSYNC_EDGE_IRQ", 8, 1, ReadWrite, "This bit is set to indicate that an interrupt is requested by the LCDIF block", [
        Enum<"NO_REQUEST", 0, "No Interrupt Request Pending.">,
        Enum<"REQUEST", 1, "Interrupt Request Pending.">,
      ]>,
      Field<"CUR_FRAME_DONE_IRQ", 9, 1, ReadWrite, "This bit is set to indicate that an interrupt is requested by the LCDIF block", [
        Enum<"NO_REQUEST", 0, "No Interrupt Request Pending.">,
        Enum<"REQUEST", 1, "Interrupt Request Pending.">,
      ]>,
      Field<"UNDERFLOW_IRQ", 10, 1, ReadWrite, "This bit is set to indicate that an interrupt is requested by the LCDIF block", [
        Enum<"NO_REQUEST", 0, "No Interrupt Request Pending.">,
        Enum<"REQUEST", 1, "Interrupt Request Pending.">,
      ]>,
      Field<"OVERFLOW_IRQ", 11, 1, ReadWrite, "This bit is set to indicate that an interrupt is requested by the LCDIF block", [
        Enum<"NO_REQUEST", 0, "No Interrupt Request Pending.">,
        Enum<"REQUEST", 1, "Interrupt Request Pending.">,
      ]>,
      Field<"VSYNC_EDGE_IRQ_EN", 12, 1, ReadWrite, "This bit is set to enable an interrupt every time the hardware encounters the leading VSYNC edge in the VSYNC and DOTCLK modes, or the beginning of every field in DVI mode">,
      Field<"CUR_FRAME_DONE_IRQ_EN", 13, 1, ReadWrite, "This bit is set to 1 enable an interrupt every time the hardware enters in the vertical blanking state">,
      Field<"UNDERFLOW_IRQ_EN", 14, 1, ReadWrite, "This bit is set to enable an underflow interrupt in the TXFIFO in the write mode.">,
      Field<"OVERFLOW_IRQ_EN", 15, 1, ReadWrite, "This bit is set to enable an overflow interrupt in the TXFIFO in the write mode.">,
      Field<"BYTE_PACKING_FORMAT", 16, 4, ReadWrite, "This bitfield is used to show which data bytes in a 32-bit word are valid">,
      Field<"IRQ_ON_ALTERNATE_FIELDS", 20, 1, ReadWrite, "If this bit is set, the LCDIF block will assert the cur_frame_done interrupt only on alternate fields, otherwise it will issue the interrupt on both odd and even field">,
      Field<"FIFO_CLEAR", 21, 1, ReadWrite, "Set this bit to clear all the data in the latency FIFO (LFIFO), TXFIFO and the RXFIFO.">,
      Field<"START_INTERLACE_FROM_SECOND_FIELD", 22, 1, ReadWrite, "The default is to grab the odd lines first and then the even lines">,
      Field<"INTERLACE_FIELDS", 23, 1, ReadWrite, "Set this bit if it is required that the LCDIF block fetches odd lines in one field and even lines in the other field">,
      Field<"RECOVER_ON_UNDERFLOW", 24, 1, ReadWrite, "Set this bit to enable the LCDIF block to recover in the next field/frame if there was an underflow in the current field/frame">,
      Field<"BM_ERROR_IRQ", 25, 1, ReadWrite, "This bit is set to indicate that an interrupt is requested by the LCDIF block", [
        Enum<"NO_REQUEST", 0, "No Interrupt Request Pending.">,
        Enum<"REQUEST", 1, "Interrupt Request Pending.">,
      ]>,
      Field<"BM_ERROR_IRQ_EN", 26, 1, ReadWrite, "This bit is set to enable bus master error interrupt in the LCDIF master mode.">,
      Field<"CS_OUT_SELECT", 30, 1, ReadWrite, "This bit is CS0/CS1 valid select signals">,
      Field<"IMAGE_DATA_SELECT", 31, 1, ReadWrite, "Command Mode MIPI image data select bit">,
    ], "LCDIF General Control1 Register">,
    Register<"CTRL1_SET", 0x14, 32, [
      Field<"VSYNC_EDGE_IRQ", 8, 1, ReadWrite, "This bit is set to indicate that an interrupt is requested by the LCDIF block", [
        Enum<"NO_REQUEST", 0, "No Interrupt Request Pending.">,
        Enum<"REQUEST", 1, "Interrupt Request Pending.">,
      ]>,
      Field<"CUR_FRAME_DONE_IRQ", 9, 1, ReadWrite, "This bit is set to indicate that an interrupt is requested by the LCDIF block", [
        Enum<"NO_REQUEST", 0, "No Interrupt Request Pending.">,
        Enum<"REQUEST", 1, "Interrupt Request Pending.">,
      ]>,
      Field<"UNDERFLOW_IRQ", 10, 1, ReadWrite, "This bit is set to indicate that an interrupt is requested by the LCDIF block", [
        Enum<"NO_REQUEST", 0, "No Interrupt Request Pending.">,
        Enum<"REQUEST", 1, "Interrupt Request Pending.">,
      ]>,
      Field<"OVERFLOW_IRQ", 11, 1, ReadWrite, "This bit is set to indicate that an interrupt is requested by the LCDIF block", [
        Enum<"NO_REQUEST", 0, "No Interrupt Request Pending.">,
        Enum<"REQUEST", 1, "Interrupt Request Pending.">,
      ]>,
      Field<"VSYNC_EDGE_IRQ_EN", 12, 1, ReadWrite, "This bit is set to enable an interrupt every time the hardware encounters the leading VSYNC edge in the VSYNC and DOTCLK modes, or the beginning of every field in DVI mode">,
      Field<"CUR_FRAME_DONE_IRQ_EN", 13, 1, ReadWrite, "This bit is set to 1 enable an interrupt every time the hardware enters in the vertical blanking state">,
      Field<"UNDERFLOW_IRQ_EN", 14, 1, ReadWrite, "This bit is set to enable an underflow interrupt in the TXFIFO in the write mode.">,
      Field<"OVERFLOW_IRQ_EN", 15, 1, ReadWrite, "This bit is set to enable an overflow interrupt in the TXFIFO in the write mode.">,
      Field<"BYTE_PACKING_FORMAT", 16, 4, ReadWrite, "This bitfield is used to show which data bytes in a 32-bit word are valid">,
      Field<"IRQ_ON_ALTERNATE_FIELDS", 20, 1, ReadWrite, "If this bit is set, the LCDIF block will assert the cur_frame_done interrupt only on alternate fields, otherwise it will issue the interrupt on both odd and even field">,
      Field<"FIFO_CLEAR", 21, 1, ReadWrite, "Set this bit to clear all the data in the latency FIFO (LFIFO), TXFIFO and the RXFIFO.">,
      Field<"START_INTERLACE_FROM_SECOND_FIELD", 22, 1, ReadWrite, "The default is to grab the odd lines first and then the even lines">,
      Field<"INTERLACE_FIELDS", 23, 1, ReadWrite, "Set this bit if it is required that the LCDIF block fetches odd lines in one field and even lines in the other field">,
      Field<"RECOVER_ON_UNDERFLOW", 24, 1, ReadWrite, "Set this bit to enable the LCDIF block to recover in the next field/frame if there was an underflow in the current field/frame">,
      Field<"BM_ERROR_IRQ", 25, 1, ReadWrite, "This bit is set to indicate that an interrupt is requested by the LCDIF block", [
        Enum<"NO_REQUEST", 0, "No Interrupt Request Pending.">,
        Enum<"REQUEST", 1, "Interrupt Request Pending.">,
      ]>,
      Field<"BM_ERROR_IRQ_EN", 26, 1, ReadWrite, "This bit is set to enable bus master error interrupt in the LCDIF master mode.">,
      Field<"CS_OUT_SELECT", 30, 1, ReadWrite, "This bit is CS0/CS1 valid select signals">,
      Field<"IMAGE_DATA_SELECT", 31, 1, ReadWrite, "Command Mode MIPI image data select bit">,
    ], "LCDIF General Control1 Register">,
    Register<"CTRL1_CLR", 0x18, 32, [
      Field<"VSYNC_EDGE_IRQ", 8, 1, ReadWrite, "This bit is set to indicate that an interrupt is requested by the LCDIF block", [
        Enum<"NO_REQUEST", 0, "No Interrupt Request Pending.">,
        Enum<"REQUEST", 1, "Interrupt Request Pending.">,
      ]>,
      Field<"CUR_FRAME_DONE_IRQ", 9, 1, ReadWrite, "This bit is set to indicate that an interrupt is requested by the LCDIF block", [
        Enum<"NO_REQUEST", 0, "No Interrupt Request Pending.">,
        Enum<"REQUEST", 1, "Interrupt Request Pending.">,
      ]>,
      Field<"UNDERFLOW_IRQ", 10, 1, ReadWrite, "This bit is set to indicate that an interrupt is requested by the LCDIF block", [
        Enum<"NO_REQUEST", 0, "No Interrupt Request Pending.">,
        Enum<"REQUEST", 1, "Interrupt Request Pending.">,
      ]>,
      Field<"OVERFLOW_IRQ", 11, 1, ReadWrite, "This bit is set to indicate that an interrupt is requested by the LCDIF block", [
        Enum<"NO_REQUEST", 0, "No Interrupt Request Pending.">,
        Enum<"REQUEST", 1, "Interrupt Request Pending.">,
      ]>,
      Field<"VSYNC_EDGE_IRQ_EN", 12, 1, ReadWrite, "This bit is set to enable an interrupt every time the hardware encounters the leading VSYNC edge in the VSYNC and DOTCLK modes, or the beginning of every field in DVI mode">,
      Field<"CUR_FRAME_DONE_IRQ_EN", 13, 1, ReadWrite, "This bit is set to 1 enable an interrupt every time the hardware enters in the vertical blanking state">,
      Field<"UNDERFLOW_IRQ_EN", 14, 1, ReadWrite, "This bit is set to enable an underflow interrupt in the TXFIFO in the write mode.">,
      Field<"OVERFLOW_IRQ_EN", 15, 1, ReadWrite, "This bit is set to enable an overflow interrupt in the TXFIFO in the write mode.">,
      Field<"BYTE_PACKING_FORMAT", 16, 4, ReadWrite, "This bitfield is used to show which data bytes in a 32-bit word are valid">,
      Field<"IRQ_ON_ALTERNATE_FIELDS", 20, 1, ReadWrite, "If this bit is set, the LCDIF block will assert the cur_frame_done interrupt only on alternate fields, otherwise it will issue the interrupt on both odd and even field">,
      Field<"FIFO_CLEAR", 21, 1, ReadWrite, "Set this bit to clear all the data in the latency FIFO (LFIFO), TXFIFO and the RXFIFO.">,
      Field<"START_INTERLACE_FROM_SECOND_FIELD", 22, 1, ReadWrite, "The default is to grab the odd lines first and then the even lines">,
      Field<"INTERLACE_FIELDS", 23, 1, ReadWrite, "Set this bit if it is required that the LCDIF block fetches odd lines in one field and even lines in the other field">,
      Field<"RECOVER_ON_UNDERFLOW", 24, 1, ReadWrite, "Set this bit to enable the LCDIF block to recover in the next field/frame if there was an underflow in the current field/frame">,
      Field<"BM_ERROR_IRQ", 25, 1, ReadWrite, "This bit is set to indicate that an interrupt is requested by the LCDIF block", [
        Enum<"NO_REQUEST", 0, "No Interrupt Request Pending.">,
        Enum<"REQUEST", 1, "Interrupt Request Pending.">,
      ]>,
      Field<"BM_ERROR_IRQ_EN", 26, 1, ReadWrite, "This bit is set to enable bus master error interrupt in the LCDIF master mode.">,
      Field<"CS_OUT_SELECT", 30, 1, ReadWrite, "This bit is CS0/CS1 valid select signals">,
      Field<"IMAGE_DATA_SELECT", 31, 1, ReadWrite, "Command Mode MIPI image data select bit">,
    ], "LCDIF General Control1 Register">,
    Register<"CTRL1_TOG", 0x1c, 32, [
      Field<"VSYNC_EDGE_IRQ", 8, 1, ReadWrite, "This bit is set to indicate that an interrupt is requested by the LCDIF block", [
        Enum<"NO_REQUEST", 0, "No Interrupt Request Pending.">,
        Enum<"REQUEST", 1, "Interrupt Request Pending.">,
      ]>,
      Field<"CUR_FRAME_DONE_IRQ", 9, 1, ReadWrite, "This bit is set to indicate that an interrupt is requested by the LCDIF block", [
        Enum<"NO_REQUEST", 0, "No Interrupt Request Pending.">,
        Enum<"REQUEST", 1, "Interrupt Request Pending.">,
      ]>,
      Field<"UNDERFLOW_IRQ", 10, 1, ReadWrite, "This bit is set to indicate that an interrupt is requested by the LCDIF block", [
        Enum<"NO_REQUEST", 0, "No Interrupt Request Pending.">,
        Enum<"REQUEST", 1, "Interrupt Request Pending.">,
      ]>,
      Field<"OVERFLOW_IRQ", 11, 1, ReadWrite, "This bit is set to indicate that an interrupt is requested by the LCDIF block", [
        Enum<"NO_REQUEST", 0, "No Interrupt Request Pending.">,
        Enum<"REQUEST", 1, "Interrupt Request Pending.">,
      ]>,
      Field<"VSYNC_EDGE_IRQ_EN", 12, 1, ReadWrite, "This bit is set to enable an interrupt every time the hardware encounters the leading VSYNC edge in the VSYNC and DOTCLK modes, or the beginning of every field in DVI mode">,
      Field<"CUR_FRAME_DONE_IRQ_EN", 13, 1, ReadWrite, "This bit is set to 1 enable an interrupt every time the hardware enters in the vertical blanking state">,
      Field<"UNDERFLOW_IRQ_EN", 14, 1, ReadWrite, "This bit is set to enable an underflow interrupt in the TXFIFO in the write mode.">,
      Field<"OVERFLOW_IRQ_EN", 15, 1, ReadWrite, "This bit is set to enable an overflow interrupt in the TXFIFO in the write mode.">,
      Field<"BYTE_PACKING_FORMAT", 16, 4, ReadWrite, "This bitfield is used to show which data bytes in a 32-bit word are valid">,
      Field<"IRQ_ON_ALTERNATE_FIELDS", 20, 1, ReadWrite, "If this bit is set, the LCDIF block will assert the cur_frame_done interrupt only on alternate fields, otherwise it will issue the interrupt on both odd and even field">,
      Field<"FIFO_CLEAR", 21, 1, ReadWrite, "Set this bit to clear all the data in the latency FIFO (LFIFO), TXFIFO and the RXFIFO.">,
      Field<"START_INTERLACE_FROM_SECOND_FIELD", 22, 1, ReadWrite, "The default is to grab the odd lines first and then the even lines">,
      Field<"INTERLACE_FIELDS", 23, 1, ReadWrite, "Set this bit if it is required that the LCDIF block fetches odd lines in one field and even lines in the other field">,
      Field<"RECOVER_ON_UNDERFLOW", 24, 1, ReadWrite, "Set this bit to enable the LCDIF block to recover in the next field/frame if there was an underflow in the current field/frame">,
      Field<"BM_ERROR_IRQ", 25, 1, ReadWrite, "This bit is set to indicate that an interrupt is requested by the LCDIF block", [
        Enum<"NO_REQUEST", 0, "No Interrupt Request Pending.">,
        Enum<"REQUEST", 1, "Interrupt Request Pending.">,
      ]>,
      Field<"BM_ERROR_IRQ_EN", 26, 1, ReadWrite, "This bit is set to enable bus master error interrupt in the LCDIF master mode.">,
      Field<"CS_OUT_SELECT", 30, 1, ReadWrite, "This bit is CS0/CS1 valid select signals">,
      Field<"IMAGE_DATA_SELECT", 31, 1, ReadWrite, "Command Mode MIPI image data select bit">,
    ], "LCDIF General Control1 Register">,
    Register<"CTRL2", 0x20, 32, [
      Field<"EVEN_LINE_PATTERN", 12, 3, ReadWrite, "This field determines the order of the RGB components of each pixel in EVEN lines (line numbers 2,4,6,", [
        Enum<"RGB", 0, "RGB">,
        Enum<"RBG", 1, "RBG">,
        Enum<"GBR", 2, "GBR">,
        Enum<"GRB", 3, "GRB">,
        Enum<"BRG", 4, "BRG">,
        Enum<"BGR", 5, "BGR">,
      ]>,
      Field<"ODD_LINE_PATTERN", 16, 3, ReadWrite, "This field determines the order of the RGB components of each pixel in ODD lines (line numbers 1,3,5,", [
        Enum<"RGB", 0, "RGB">,
        Enum<"RBG", 1, "RBG">,
        Enum<"GBR", 2, "GBR">,
        Enum<"GRB", 3, "GRB">,
        Enum<"BRG", 4, "BRG">,
        Enum<"BGR", 5, "BGR">,
      ]>,
      Field<"BURST_LEN_8", 20, 1, ReadWrite, "By default, when the LCDIF is in the bus master mode, it will issue AXI bursts of length 16 (except when in packed 24 bpp mode, it will issue bursts of length 15)">,
      Field<"OUTSTANDING_REQS", 21, 3, ReadWrite, "This bitfield indicates the maximum number of outstanding transactions that LCDIF should request when it is acting as a bus master", [
        Enum<"REQ_1", 0, "REQ_1">,
        Enum<"REQ_2", 1, "REQ_2">,
        Enum<"REQ_4", 2, "REQ_4">,
        Enum<"REQ_8", 3, "REQ_8">,
        Enum<"REQ_16", 4, "REQ_16">,
      ]>,
    ], "LCDIF General Control2 Register">,
    Register<"CTRL2_SET", 0x24, 32, [
      Field<"EVEN_LINE_PATTERN", 12, 3, ReadWrite, "This field determines the order of the RGB components of each pixel in EVEN lines (line numbers 2,4,6,", [
        Enum<"RGB", 0, "RGB">,
        Enum<"RBG", 1, "RBG">,
        Enum<"GBR", 2, "GBR">,
        Enum<"GRB", 3, "GRB">,
        Enum<"BRG", 4, "BRG">,
        Enum<"BGR", 5, "BGR">,
      ]>,
      Field<"ODD_LINE_PATTERN", 16, 3, ReadWrite, "This field determines the order of the RGB components of each pixel in ODD lines (line numbers 1,3,5,", [
        Enum<"RGB", 0, "RGB">,
        Enum<"RBG", 1, "RBG">,
        Enum<"GBR", 2, "GBR">,
        Enum<"GRB", 3, "GRB">,
        Enum<"BRG", 4, "BRG">,
        Enum<"BGR", 5, "BGR">,
      ]>,
      Field<"BURST_LEN_8", 20, 1, ReadWrite, "By default, when the LCDIF is in the bus master mode, it will issue AXI bursts of length 16 (except when in packed 24 bpp mode, it will issue bursts of length 15)">,
      Field<"OUTSTANDING_REQS", 21, 3, ReadWrite, "This bitfield indicates the maximum number of outstanding transactions that LCDIF should request when it is acting as a bus master", [
        Enum<"REQ_1", 0, "REQ_1">,
        Enum<"REQ_2", 1, "REQ_2">,
        Enum<"REQ_4", 2, "REQ_4">,
        Enum<"REQ_8", 3, "REQ_8">,
        Enum<"REQ_16", 4, "REQ_16">,
      ]>,
    ], "LCDIF General Control2 Register">,
    Register<"CTRL2_CLR", 0x28, 32, [
      Field<"EVEN_LINE_PATTERN", 12, 3, ReadWrite, "This field determines the order of the RGB components of each pixel in EVEN lines (line numbers 2,4,6,", [
        Enum<"RGB", 0, "RGB">,
        Enum<"RBG", 1, "RBG">,
        Enum<"GBR", 2, "GBR">,
        Enum<"GRB", 3, "GRB">,
        Enum<"BRG", 4, "BRG">,
        Enum<"BGR", 5, "BGR">,
      ]>,
      Field<"ODD_LINE_PATTERN", 16, 3, ReadWrite, "This field determines the order of the RGB components of each pixel in ODD lines (line numbers 1,3,5,", [
        Enum<"RGB", 0, "RGB">,
        Enum<"RBG", 1, "RBG">,
        Enum<"GBR", 2, "GBR">,
        Enum<"GRB", 3, "GRB">,
        Enum<"BRG", 4, "BRG">,
        Enum<"BGR", 5, "BGR">,
      ]>,
      Field<"BURST_LEN_8", 20, 1, ReadWrite, "By default, when the LCDIF is in the bus master mode, it will issue AXI bursts of length 16 (except when in packed 24 bpp mode, it will issue bursts of length 15)">,
      Field<"OUTSTANDING_REQS", 21, 3, ReadWrite, "This bitfield indicates the maximum number of outstanding transactions that LCDIF should request when it is acting as a bus master", [
        Enum<"REQ_1", 0, "REQ_1">,
        Enum<"REQ_2", 1, "REQ_2">,
        Enum<"REQ_4", 2, "REQ_4">,
        Enum<"REQ_8", 3, "REQ_8">,
        Enum<"REQ_16", 4, "REQ_16">,
      ]>,
    ], "LCDIF General Control2 Register">,
    Register<"CTRL2_TOG", 0x2c, 32, [
      Field<"EVEN_LINE_PATTERN", 12, 3, ReadWrite, "This field determines the order of the RGB components of each pixel in EVEN lines (line numbers 2,4,6,", [
        Enum<"RGB", 0, "RGB">,
        Enum<"RBG", 1, "RBG">,
        Enum<"GBR", 2, "GBR">,
        Enum<"GRB", 3, "GRB">,
        Enum<"BRG", 4, "BRG">,
        Enum<"BGR", 5, "BGR">,
      ]>,
      Field<"ODD_LINE_PATTERN", 16, 3, ReadWrite, "This field determines the order of the RGB components of each pixel in ODD lines (line numbers 1,3,5,", [
        Enum<"RGB", 0, "RGB">,
        Enum<"RBG", 1, "RBG">,
        Enum<"GBR", 2, "GBR">,
        Enum<"GRB", 3, "GRB">,
        Enum<"BRG", 4, "BRG">,
        Enum<"BGR", 5, "BGR">,
      ]>,
      Field<"BURST_LEN_8", 20, 1, ReadWrite, "By default, when the LCDIF is in the bus master mode, it will issue AXI bursts of length 16 (except when in packed 24 bpp mode, it will issue bursts of length 15)">,
      Field<"OUTSTANDING_REQS", 21, 3, ReadWrite, "This bitfield indicates the maximum number of outstanding transactions that LCDIF should request when it is acting as a bus master", [
        Enum<"REQ_1", 0, "REQ_1">,
        Enum<"REQ_2", 1, "REQ_2">,
        Enum<"REQ_4", 2, "REQ_4">,
        Enum<"REQ_8", 3, "REQ_8">,
        Enum<"REQ_16", 4, "REQ_16">,
      ]>,
    ], "LCDIF General Control2 Register">,
    Register<"TRANSFER_COUNT", 0x30, 32, [
      Field<"H_COUNT", 0, 16, ReadWrite, "Total valid data (pixels) in each horizontal line">,
      Field<"V_COUNT", 16, 16, ReadWrite, "Number of horizontal lines per frame which contain valid data">,
    ], "LCDIF Horizontal and Vertical Valid Data Count Register">,
    Register<"CUR_BUF", 0x40, 32, [
      Field<"ADDR", 0, 32, ReadWrite, "Address of the current frame being transmitted by LCDIF.">,
    ], "LCD Interface Current Buffer Address Register">,
    Register<"NEXT_BUF", 0x50, 32, [
      Field<"ADDR", 0, 32, ReadWrite, "Address of the next frame that will be transmitted by LCDIF.">,
    ], "LCD Interface Next Buffer Address Register">,
    Register<"VDCTRL0", 0x70, 32, [
      Field<"VSYNC_PULSE_WIDTH", 0, 18, ReadWrite, "Number of units for which VSYNC signal is active">,
      Field<"HALF_LINE_MODE", 18, 1, ReadWrite, "When this bit is 0, the first field (VSYNC period) will end in half a horizontal line and the second field will begin with half a horizontal line">,
      Field<"HALF_LINE", 19, 1, ReadWrite, "Setting this bit to 1 will make the total VSYNC period equal to the VSYNC_PERIOD field plus half the HORIZONTAL_PERIOD field (i">,
      Field<"VSYNC_PULSE_WIDTH_UNIT", 20, 1, ReadWrite, "Default 0 for counting VSYNC_PULSE_WIDTH in terms of DISPLAY CLOCK (pix_clk) cycles">,
      Field<"VSYNC_PERIOD_UNIT", 21, 1, ReadWrite, "Default 0 for counting VSYNC_PERIOD in terms of DISPLAY CLOCK (pix_clk) cycles">,
      Field<"ENABLE_POL", 24, 1, ReadWrite, "Default 0 active low during valid data transfer on each horizontal line.">,
      Field<"DOTCLK_POL", 25, 1, ReadWrite, "Default is data launched at negative edge of DOTCLK and captured at positive edge">,
      Field<"HSYNC_POL", 26, 1, ReadWrite, "Default 0 active low during HSYNC_PULSE_WIDTH time and will be high during the rest of the HSYNC period">,
      Field<"VSYNC_POL", 27, 1, ReadWrite, "Default 0 active low during VSYNC_PULSE_WIDTH time and will be high during the rest of the VSYNC period">,
      Field<"ENABLE_PRESENT", 28, 1, ReadWrite, "Setting this bit to 1 will make the hardware generate the ENABLE signal in the DOTCLK mode, thereby making it the true RGB interface along with the remaining three signals VSYNC, HSYNC and DOTCLK">,
    ], "LCDIF VSYNC Mode and Dotclk Mode Control Register0">,
    Register<"VDCTRL0_SET", 0x74, 32, [
      Field<"VSYNC_PULSE_WIDTH", 0, 18, ReadWrite, "Number of units for which VSYNC signal is active">,
      Field<"HALF_LINE_MODE", 18, 1, ReadWrite, "When this bit is 0, the first field (VSYNC period) will end in half a horizontal line and the second field will begin with half a horizontal line">,
      Field<"HALF_LINE", 19, 1, ReadWrite, "Setting this bit to 1 will make the total VSYNC period equal to the VSYNC_PERIOD field plus half the HORIZONTAL_PERIOD field (i">,
      Field<"VSYNC_PULSE_WIDTH_UNIT", 20, 1, ReadWrite, "Default 0 for counting VSYNC_PULSE_WIDTH in terms of DISPLAY CLOCK (pix_clk) cycles">,
      Field<"VSYNC_PERIOD_UNIT", 21, 1, ReadWrite, "Default 0 for counting VSYNC_PERIOD in terms of DISPLAY CLOCK (pix_clk) cycles">,
      Field<"ENABLE_POL", 24, 1, ReadWrite, "Default 0 active low during valid data transfer on each horizontal line.">,
      Field<"DOTCLK_POL", 25, 1, ReadWrite, "Default is data launched at negative edge of DOTCLK and captured at positive edge">,
      Field<"HSYNC_POL", 26, 1, ReadWrite, "Default 0 active low during HSYNC_PULSE_WIDTH time and will be high during the rest of the HSYNC period">,
      Field<"VSYNC_POL", 27, 1, ReadWrite, "Default 0 active low during VSYNC_PULSE_WIDTH time and will be high during the rest of the VSYNC period">,
      Field<"ENABLE_PRESENT", 28, 1, ReadWrite, "Setting this bit to 1 will make the hardware generate the ENABLE signal in the DOTCLK mode, thereby making it the true RGB interface along with the remaining three signals VSYNC, HSYNC and DOTCLK">,
    ], "LCDIF VSYNC Mode and Dotclk Mode Control Register0">,
    Register<"VDCTRL0_CLR", 0x78, 32, [
      Field<"VSYNC_PULSE_WIDTH", 0, 18, ReadWrite, "Number of units for which VSYNC signal is active">,
      Field<"HALF_LINE_MODE", 18, 1, ReadWrite, "When this bit is 0, the first field (VSYNC period) will end in half a horizontal line and the second field will begin with half a horizontal line">,
      Field<"HALF_LINE", 19, 1, ReadWrite, "Setting this bit to 1 will make the total VSYNC period equal to the VSYNC_PERIOD field plus half the HORIZONTAL_PERIOD field (i">,
      Field<"VSYNC_PULSE_WIDTH_UNIT", 20, 1, ReadWrite, "Default 0 for counting VSYNC_PULSE_WIDTH in terms of DISPLAY CLOCK (pix_clk) cycles">,
      Field<"VSYNC_PERIOD_UNIT", 21, 1, ReadWrite, "Default 0 for counting VSYNC_PERIOD in terms of DISPLAY CLOCK (pix_clk) cycles">,
      Field<"ENABLE_POL", 24, 1, ReadWrite, "Default 0 active low during valid data transfer on each horizontal line.">,
      Field<"DOTCLK_POL", 25, 1, ReadWrite, "Default is data launched at negative edge of DOTCLK and captured at positive edge">,
      Field<"HSYNC_POL", 26, 1, ReadWrite, "Default 0 active low during HSYNC_PULSE_WIDTH time and will be high during the rest of the HSYNC period">,
      Field<"VSYNC_POL", 27, 1, ReadWrite, "Default 0 active low during VSYNC_PULSE_WIDTH time and will be high during the rest of the VSYNC period">,
      Field<"ENABLE_PRESENT", 28, 1, ReadWrite, "Setting this bit to 1 will make the hardware generate the ENABLE signal in the DOTCLK mode, thereby making it the true RGB interface along with the remaining three signals VSYNC, HSYNC and DOTCLK">,
    ], "LCDIF VSYNC Mode and Dotclk Mode Control Register0">,
    Register<"VDCTRL0_TOG", 0x7c, 32, [
      Field<"VSYNC_PULSE_WIDTH", 0, 18, ReadWrite, "Number of units for which VSYNC signal is active">,
      Field<"HALF_LINE_MODE", 18, 1, ReadWrite, "When this bit is 0, the first field (VSYNC period) will end in half a horizontal line and the second field will begin with half a horizontal line">,
      Field<"HALF_LINE", 19, 1, ReadWrite, "Setting this bit to 1 will make the total VSYNC period equal to the VSYNC_PERIOD field plus half the HORIZONTAL_PERIOD field (i">,
      Field<"VSYNC_PULSE_WIDTH_UNIT", 20, 1, ReadWrite, "Default 0 for counting VSYNC_PULSE_WIDTH in terms of DISPLAY CLOCK (pix_clk) cycles">,
      Field<"VSYNC_PERIOD_UNIT", 21, 1, ReadWrite, "Default 0 for counting VSYNC_PERIOD in terms of DISPLAY CLOCK (pix_clk) cycles">,
      Field<"ENABLE_POL", 24, 1, ReadWrite, "Default 0 active low during valid data transfer on each horizontal line.">,
      Field<"DOTCLK_POL", 25, 1, ReadWrite, "Default is data launched at negative edge of DOTCLK and captured at positive edge">,
      Field<"HSYNC_POL", 26, 1, ReadWrite, "Default 0 active low during HSYNC_PULSE_WIDTH time and will be high during the rest of the HSYNC period">,
      Field<"VSYNC_POL", 27, 1, ReadWrite, "Default 0 active low during VSYNC_PULSE_WIDTH time and will be high during the rest of the VSYNC period">,
      Field<"ENABLE_PRESENT", 28, 1, ReadWrite, "Setting this bit to 1 will make the hardware generate the ENABLE signal in the DOTCLK mode, thereby making it the true RGB interface along with the remaining three signals VSYNC, HSYNC and DOTCLK">,
    ], "LCDIF VSYNC Mode and Dotclk Mode Control Register0">,
    Register<"VDCTRL1", 0x80, 32, [
      Field<"VSYNC_PERIOD", 0, 32, ReadWrite, "Total number of units between two positive or two negative edges of the VSYNC signal">,
    ], "LCDIF VSYNC Mode and Dotclk Mode Control Register1">,
    Register<"VDCTRL2", 0x90, 32, [
      Field<"HSYNC_PERIOD", 0, 18, ReadWrite, "Total number of DISPLAY CLOCK (pix_clk) cycles between two positive or two negative edges of the HSYNC signal">,
      Field<"HSYNC_PULSE_WIDTH", 18, 14, ReadWrite, "Number of DISPLAY CLOCK (pix_clk) cycles for which HSYNC signal is active.">,
    ], "LCDIF VSYNC Mode and Dotclk Mode Control Register2">,
    Register<"VDCTRL3", 0xa0, 32, [
      Field<"VERTICAL_WAIT_CNT", 0, 16, ReadWrite, "In the VSYNC interface mode, wait for this number of DISPLAY CLOCK (pix_clk) cycles from the falling VSYNC edge (or rising if VSYNC_POL is 1) before starting LCD transactions and is applicable only if WAIT_FOR_VSYNC_EDGE is set">,
      Field<"HORIZONTAL_WAIT_CNT", 16, 12, ReadWrite, "In the DOTCLK mode, wait for this number of clocks from falling edge (or rising if HSYNC_POL is 1) of HSYNC signal to account for horizontal back porch plus the number of DOTCLKs before the moving picture information begins">,
      Field<"VSYNC_ONLY", 28, 1, ReadWrite, "This bit must be set to 1 in the VSYNC mode of operation, and 0 in the DOTCLK mode of operation.">,
      Field<"MUX_SYNC_SIGNALS", 29, 1, ReadWrite, "When this bit is set, the LCDIF block will internally mux HSYNC with LCD_D14, DOTCLK with LCD_D13 and ENABLE with LCD_D12, otherwise these signals will go out on separate pins">,
    ], "LCDIF VSYNC Mode and Dotclk Mode Control Register3">,
    Register<"VDCTRL4", 0xb0, 32, [
      Field<"DOTCLK_H_VALID_DATA_CNT", 0, 18, ReadWrite, "Total number of DISPLAY CLOCK (pix_clk) cycles on each horizontal line that carry valid data in DOTCLK mode">,
      Field<"SYNC_SIGNALS_ON", 18, 1, ReadWrite, "Set this field to 1 if the LCD controller requires that the VSYNC or VSYNC/HSYNC/DOTCLK control signals should be active at least one frame before the data transfers actually start and remain active at least one frame after the data transfers end">,
      Field<"DOTCLK_DLY_SEL", 29, 3, ReadWrite, "This bitfield selects the amount of time by which the DOTCLK signal should be delayed before coming out of the LCD_DOTCK pin">,
    ], "LCDIF VSYNC Mode and Dotclk Mode Control Register4">,
    Register<"BM_ERROR_STAT", 0x190, 32, [
      Field<"ADDR", 0, 32, ReadWrite, "Virtual address at which bus master error occurred.">,
    ], "Bus Master Error Status Register">,
    Register<"CRC_STAT", 0x1a0, 32, [
      Field<"CRC_VALUE", 0, 32, ReadWrite, "Calculated CRC value.">,
    ], "CRC Status Register">,
    Register<"STAT", 0x1b0, 32, [
      Field<"LFIFO_COUNT", 0, 9, Read, "Read only view of the current count in Latency buffer (LFIFO).">,
      Field<"TXFIFO_EMPTY", 26, 1, Read, "Read only view of the signals that indicates LCD TXFIFO is empty.">,
      Field<"TXFIFO_FULL", 27, 1, Read, "Read only view of the signals that indicates LCD TXFIFO is full.">,
      Field<"LFIFO_EMPTY", 28, 1, Read, "Read only view of the signals that indicates LCD LFIFO is empty.">,
      Field<"LFIFO_FULL", 29, 1, Read, "Read only view of the signals that indicates LCD LFIFO is full.">,
      Field<"DMA_REQ", 30, 1, Read, "Reflects the current state of the DMA Request line for the LCDIF">,
      Field<"PRESENT", 31, 1, Read, "0: LCDIF not present on this product 1: LCDIF is present.">,
    ], "LCD Interface Status Register">,
    Register<"PIGEONCTRL0", 0x380, 32, [
      Field<"FD_PERIOD", 0, 12, ReadWrite, "Period of line counter during FD phase">,
      Field<"LD_PERIOD", 16, 12, ReadWrite, "Period of pclk counter during LD phase">,
    ], "LCDIF Pigeon Mode Control0 Register">,
    Register<"PIGEONCTRL0_SET", 0x384, 32, [
      Field<"FD_PERIOD", 0, 12, ReadWrite, "Period of line counter during FD phase">,
      Field<"LD_PERIOD", 16, 12, ReadWrite, "Period of pclk counter during LD phase">,
    ], "LCDIF Pigeon Mode Control0 Register">,
    Register<"PIGEONCTRL0_CLR", 0x388, 32, [
      Field<"FD_PERIOD", 0, 12, ReadWrite, "Period of line counter during FD phase">,
      Field<"LD_PERIOD", 16, 12, ReadWrite, "Period of pclk counter during LD phase">,
    ], "LCDIF Pigeon Mode Control0 Register">,
    Register<"PIGEONCTRL0_TOG", 0x38c, 32, [
      Field<"FD_PERIOD", 0, 12, ReadWrite, "Period of line counter during FD phase">,
      Field<"LD_PERIOD", 16, 12, ReadWrite, "Period of pclk counter during LD phase">,
    ], "LCDIF Pigeon Mode Control0 Register">,
    Register<"PIGEONCTRL1", 0x390, 32, [
      Field<"FRAME_CNT_PERIOD", 0, 12, ReadWrite, "Period of frame counter">,
      Field<"FRAME_CNT_CYCLES", 16, 12, ReadWrite, "Max cycles of frame counter">,
    ], "LCDIF Pigeon Mode Control1 Register">,
    Register<"PIGEONCTRL1_SET", 0x394, 32, [
      Field<"FRAME_CNT_PERIOD", 0, 12, ReadWrite, "Period of frame counter">,
      Field<"FRAME_CNT_CYCLES", 16, 12, ReadWrite, "Max cycles of frame counter">,
    ], "LCDIF Pigeon Mode Control1 Register">,
    Register<"PIGEONCTRL1_CLR", 0x398, 32, [
      Field<"FRAME_CNT_PERIOD", 0, 12, ReadWrite, "Period of frame counter">,
      Field<"FRAME_CNT_CYCLES", 16, 12, ReadWrite, "Max cycles of frame counter">,
    ], "LCDIF Pigeon Mode Control1 Register">,
    Register<"PIGEONCTRL1_TOG", 0x39c, 32, [
      Field<"FRAME_CNT_PERIOD", 0, 12, ReadWrite, "Period of frame counter">,
      Field<"FRAME_CNT_CYCLES", 16, 12, ReadWrite, "Max cycles of frame counter">,
    ], "LCDIF Pigeon Mode Control1 Register">,
    Register<"PIGEONCTRL2", 0x3a0, 32, [
      Field<"PIGEON_DATA_EN", 0, 1, ReadWrite, "Pigeon mode data enable">,
      Field<"PIGEON_CLK_GATE", 1, 1, ReadWrite, "Pigeon mode dot clock gate enable">,
    ], "LCDIF Pigeon Mode Control2 Register">,
    Register<"PIGEONCTRL2_SET", 0x3a4, 32, [
      Field<"PIGEON_DATA_EN", 0, 1, ReadWrite, "Pigeon mode data enable">,
      Field<"PIGEON_CLK_GATE", 1, 1, ReadWrite, "Pigeon mode dot clock gate enable">,
    ], "LCDIF Pigeon Mode Control2 Register">,
    Register<"PIGEONCTRL2_CLR", 0x3a8, 32, [
      Field<"PIGEON_DATA_EN", 0, 1, ReadWrite, "Pigeon mode data enable">,
      Field<"PIGEON_CLK_GATE", 1, 1, ReadWrite, "Pigeon mode dot clock gate enable">,
    ], "LCDIF Pigeon Mode Control2 Register">,
    Register<"PIGEONCTRL2_TOG", 0x3ac, 32, [
      Field<"PIGEON_DATA_EN", 0, 1, ReadWrite, "Pigeon mode data enable">,
      Field<"PIGEON_CLK_GATE", 1, 1, ReadWrite, "Pigeon mode dot clock gate enable">,
    ], "LCDIF Pigeon Mode Control2 Register">,
    Register<"PIGEON_0_0", 0x800, 32, [
      Field<"EN", 0, 1, ReadWrite, "Enable pigeon Mode on this signal">,
      Field<"POL", 1, 1, ReadWrite, "Polarity of signal output", [
        Enum<"ACTIVE_HIGH", 0, "Normal Signal (Active high)">,
        Enum<"ACTIVE_LOW", 1, "Inverted signal (Active low)">,
      ]>,
      Field<"INC_SEL", 2, 2, ReadWrite, "Event to incrment local counter", [
        Enum<"PCLK", 0, "pclk">,
        Enum<"LINE", 1, "Line start pulse">,
        Enum<"FRAME", 2, "Frame start pulse">,
        Enum<"SIG_ANOTHER", 3, "Use another signal as tick event">,
      ]>,
      Field<"OFFSET", 4, 4, ReadWrite, "offset on pclk unit">,
      Field<"MASK_CNT_SEL", 8, 4, ReadWrite, "select global counters as mask condition, use together with MASK_CNT", [
        Enum<"HSTATE_CNT", 0, "pclk counter within one hscan state">,
        Enum<"HSTATE_CYCLE", 1, "pclk cycle within one hscan state">,
        Enum<"VSTATE_CNT", 2, "line counter within one vscan state">,
        Enum<"VSTATE_CYCLE", 3, "line cycle within one vscan state">,
        Enum<"FRAME_CNT", 4, "frame counter">,
        Enum<"FRAME_CYCLE", 5, "frame cycle">,
        Enum<"HCNT", 6, "horizontal counter (pclk counter within one line )">,
        Enum<"VCNT", 7, "vertical counter (line counter within one frame)">,
      ]>,
      Field<"MASK_CNT", 12, 12, ReadWrite, "When the global counter selected through MASK_CNT_SEL matches value in this reg, pigeon local counter start ticking">,
      Field<"STATE_MASK", 24, 8, ReadWrite, "state_mask = (FS|FB|FD|FE) and (LS|LB|LD|LE) , select any combination of scan states as reference point for local counter to start ticking", [
        Enum<"FS", 1, "FRAME SYNC">,
        Enum<"FB", 2, "FRAME BEGIN">,
        Enum<"FD", 4, "FRAME DATA">,
        Enum<"FE", 8, "FRAME END">,
        Enum<"LS", 16, "LINE SYNC">,
        Enum<"LB", 32, "LINE BEGIN">,
        Enum<"LD", 64, "LINE DATA">,
        Enum<"LE", 128, "LINE END">,
      ]>,
    ], "Panel Interface Signal Generator Register">,
    Register<"PIGEON_0_1", 0x810, 32, [
      Field<"SET_CNT", 0, 16, ReadWrite, "Assert signal output when counter match this value", [
        Enum<"START_ACTIVE", 0, "Start as active">,
      ]>,
      Field<"CLR_CNT", 16, 16, ReadWrite, "Deassert signal output when counter match this value", [
        Enum<"CLEAR_USING_MASK", 0, "Keep active until mask off">,
      ]>,
    ], "Panel Interface Signal Generator Register">,
    Register<"PIGEON_0_2", 0x820, 32, [
      Field<"SIG_LOGIC", 0, 4, ReadWrite, "Logic operation with another signal: DIS/AND/OR/COND", [
        Enum<"DIS", 0, "No logic operation">,
        Enum<"AND", 1, "sigout = sig_another AND this_sig">,
        Enum<"OR", 2, "sigout = sig_another OR this_sig">,
        Enum<"MASK", 3, "mask = sig_another AND other_masks">,
      ]>,
      Field<"SIG_ANOTHER", 4, 5, ReadWrite, "Select another signal for logic operation or as mask or counter tick event", [
        Enum<"CLEAR_USING_MASK", 0, "Keep active until mask off">,
      ]>,
    ], "Panel Interface Signal Generator Register">,
    Register<"PIGEON_1_0", 0x840, 32, [
      Field<"EN", 0, 1, ReadWrite, "Enable pigeon Mode on this signal">,
      Field<"POL", 1, 1, ReadWrite, "Polarity of signal output", [
        Enum<"ACTIVE_HIGH", 0, "Normal Signal (Active high)">,
        Enum<"ACTIVE_LOW", 1, "Inverted signal (Active low)">,
      ]>,
      Field<"INC_SEL", 2, 2, ReadWrite, "Event to incrment local counter", [
        Enum<"PCLK", 0, "pclk">,
        Enum<"LINE", 1, "Line start pulse">,
        Enum<"FRAME", 2, "Frame start pulse">,
        Enum<"SIG_ANOTHER", 3, "Use another signal as tick event">,
      ]>,
      Field<"OFFSET", 4, 4, ReadWrite, "offset on pclk unit">,
      Field<"MASK_CNT_SEL", 8, 4, ReadWrite, "select global counters as mask condition, use together with MASK_CNT", [
        Enum<"HSTATE_CNT", 0, "pclk counter within one hscan state">,
        Enum<"HSTATE_CYCLE", 1, "pclk cycle within one hscan state">,
        Enum<"VSTATE_CNT", 2, "line counter within one vscan state">,
        Enum<"VSTATE_CYCLE", 3, "line cycle within one vscan state">,
        Enum<"FRAME_CNT", 4, "frame counter">,
        Enum<"FRAME_CYCLE", 5, "frame cycle">,
        Enum<"HCNT", 6, "horizontal counter (pclk counter within one line )">,
        Enum<"VCNT", 7, "vertical counter (line counter within one frame)">,
      ]>,
      Field<"MASK_CNT", 12, 12, ReadWrite, "When the global counter selected through MASK_CNT_SEL matches value in this reg, pigeon local counter start ticking">,
      Field<"STATE_MASK", 24, 8, ReadWrite, "state_mask = (FS|FB|FD|FE) and (LS|LB|LD|LE) , select any combination of scan states as reference point for local counter to start ticking", [
        Enum<"FS", 1, "FRAME SYNC">,
        Enum<"FB", 2, "FRAME BEGIN">,
        Enum<"FD", 4, "FRAME DATA">,
        Enum<"FE", 8, "FRAME END">,
        Enum<"LS", 16, "LINE SYNC">,
        Enum<"LB", 32, "LINE BEGIN">,
        Enum<"LD", 64, "LINE DATA">,
        Enum<"LE", 128, "LINE END">,
      ]>,
    ], "Panel Interface Signal Generator Register">,
    Register<"PIGEON_1_1", 0x850, 32, [
      Field<"SET_CNT", 0, 16, ReadWrite, "Assert signal output when counter match this value", [
        Enum<"START_ACTIVE", 0, "Start as active">,
      ]>,
      Field<"CLR_CNT", 16, 16, ReadWrite, "Deassert signal output when counter match this value", [
        Enum<"CLEAR_USING_MASK", 0, "Keep active until mask off">,
      ]>,
    ], "Panel Interface Signal Generator Register">,
    Register<"PIGEON_1_2", 0x860, 32, [
      Field<"SIG_LOGIC", 0, 4, ReadWrite, "Logic operation with another signal: DIS/AND/OR/COND", [
        Enum<"DIS", 0, "No logic operation">,
        Enum<"AND", 1, "sigout = sig_another AND this_sig">,
        Enum<"OR", 2, "sigout = sig_another OR this_sig">,
        Enum<"MASK", 3, "mask = sig_another AND other_masks">,
      ]>,
      Field<"SIG_ANOTHER", 4, 5, ReadWrite, "Select another signal for logic operation or as mask or counter tick event", [
        Enum<"CLEAR_USING_MASK", 0, "Keep active until mask off">,
      ]>,
    ], "Panel Interface Signal Generator Register">,
    Register<"PIGEON_2_0", 0x880, 32, [
      Field<"EN", 0, 1, ReadWrite, "Enable pigeon Mode on this signal">,
      Field<"POL", 1, 1, ReadWrite, "Polarity of signal output", [
        Enum<"ACTIVE_HIGH", 0, "Normal Signal (Active high)">,
        Enum<"ACTIVE_LOW", 1, "Inverted signal (Active low)">,
      ]>,
      Field<"INC_SEL", 2, 2, ReadWrite, "Event to incrment local counter", [
        Enum<"PCLK", 0, "pclk">,
        Enum<"LINE", 1, "Line start pulse">,
        Enum<"FRAME", 2, "Frame start pulse">,
        Enum<"SIG_ANOTHER", 3, "Use another signal as tick event">,
      ]>,
      Field<"OFFSET", 4, 4, ReadWrite, "offset on pclk unit">,
      Field<"MASK_CNT_SEL", 8, 4, ReadWrite, "select global counters as mask condition, use together with MASK_CNT", [
        Enum<"HSTATE_CNT", 0, "pclk counter within one hscan state">,
        Enum<"HSTATE_CYCLE", 1, "pclk cycle within one hscan state">,
        Enum<"VSTATE_CNT", 2, "line counter within one vscan state">,
        Enum<"VSTATE_CYCLE", 3, "line cycle within one vscan state">,
        Enum<"FRAME_CNT", 4, "frame counter">,
        Enum<"FRAME_CYCLE", 5, "frame cycle">,
        Enum<"HCNT", 6, "horizontal counter (pclk counter within one line )">,
        Enum<"VCNT", 7, "vertical counter (line counter within one frame)">,
      ]>,
      Field<"MASK_CNT", 12, 12, ReadWrite, "When the global counter selected through MASK_CNT_SEL matches value in this reg, pigeon local counter start ticking">,
      Field<"STATE_MASK", 24, 8, ReadWrite, "state_mask = (FS|FB|FD|FE) and (LS|LB|LD|LE) , select any combination of scan states as reference point for local counter to start ticking", [
        Enum<"FS", 1, "FRAME SYNC">,
        Enum<"FB", 2, "FRAME BEGIN">,
        Enum<"FD", 4, "FRAME DATA">,
        Enum<"FE", 8, "FRAME END">,
        Enum<"LS", 16, "LINE SYNC">,
        Enum<"LB", 32, "LINE BEGIN">,
        Enum<"LD", 64, "LINE DATA">,
        Enum<"LE", 128, "LINE END">,
      ]>,
    ], "Panel Interface Signal Generator Register">,
    Register<"PIGEON_2_1", 0x890, 32, [
      Field<"SET_CNT", 0, 16, ReadWrite, "Assert signal output when counter match this value", [
        Enum<"START_ACTIVE", 0, "Start as active">,
      ]>,
      Field<"CLR_CNT", 16, 16, ReadWrite, "Deassert signal output when counter match this value", [
        Enum<"CLEAR_USING_MASK", 0, "Keep active until mask off">,
      ]>,
    ], "Panel Interface Signal Generator Register">,
    Register<"PIGEON_2_2", 0x8a0, 32, [
      Field<"SIG_LOGIC", 0, 4, ReadWrite, "Logic operation with another signal: DIS/AND/OR/COND", [
        Enum<"DIS", 0, "No logic operation">,
        Enum<"AND", 1, "sigout = sig_another AND this_sig">,
        Enum<"OR", 2, "sigout = sig_another OR this_sig">,
        Enum<"MASK", 3, "mask = sig_another AND other_masks">,
      ]>,
      Field<"SIG_ANOTHER", 4, 5, ReadWrite, "Select another signal for logic operation or as mask or counter tick event", [
        Enum<"CLEAR_USING_MASK", 0, "Keep active until mask off">,
      ]>,
    ], "Panel Interface Signal Generator Register">,
    Register<"PIGEON_3_0", 0x8c0, 32, [
      Field<"EN", 0, 1, ReadWrite, "Enable pigeon Mode on this signal">,
      Field<"POL", 1, 1, ReadWrite, "Polarity of signal output", [
        Enum<"ACTIVE_HIGH", 0, "Normal Signal (Active high)">,
        Enum<"ACTIVE_LOW", 1, "Inverted signal (Active low)">,
      ]>,
      Field<"INC_SEL", 2, 2, ReadWrite, "Event to incrment local counter", [
        Enum<"PCLK", 0, "pclk">,
        Enum<"LINE", 1, "Line start pulse">,
        Enum<"FRAME", 2, "Frame start pulse">,
        Enum<"SIG_ANOTHER", 3, "Use another signal as tick event">,
      ]>,
      Field<"OFFSET", 4, 4, ReadWrite, "offset on pclk unit">,
      Field<"MASK_CNT_SEL", 8, 4, ReadWrite, "select global counters as mask condition, use together with MASK_CNT", [
        Enum<"HSTATE_CNT", 0, "pclk counter within one hscan state">,
        Enum<"HSTATE_CYCLE", 1, "pclk cycle within one hscan state">,
        Enum<"VSTATE_CNT", 2, "line counter within one vscan state">,
        Enum<"VSTATE_CYCLE", 3, "line cycle within one vscan state">,
        Enum<"FRAME_CNT", 4, "frame counter">,
        Enum<"FRAME_CYCLE", 5, "frame cycle">,
        Enum<"HCNT", 6, "horizontal counter (pclk counter within one line )">,
        Enum<"VCNT", 7, "vertical counter (line counter within one frame)">,
      ]>,
      Field<"MASK_CNT", 12, 12, ReadWrite, "When the global counter selected through MASK_CNT_SEL matches value in this reg, pigeon local counter start ticking">,
      Field<"STATE_MASK", 24, 8, ReadWrite, "state_mask = (FS|FB|FD|FE) and (LS|LB|LD|LE) , select any combination of scan states as reference point for local counter to start ticking", [
        Enum<"FS", 1, "FRAME SYNC">,
        Enum<"FB", 2, "FRAME BEGIN">,
        Enum<"FD", 4, "FRAME DATA">,
        Enum<"FE", 8, "FRAME END">,
        Enum<"LS", 16, "LINE SYNC">,
        Enum<"LB", 32, "LINE BEGIN">,
        Enum<"LD", 64, "LINE DATA">,
        Enum<"LE", 128, "LINE END">,
      ]>,
    ], "Panel Interface Signal Generator Register">,
    Register<"PIGEON_3_1", 0x8d0, 32, [
      Field<"SET_CNT", 0, 16, ReadWrite, "Assert signal output when counter match this value", [
        Enum<"START_ACTIVE", 0, "Start as active">,
      ]>,
      Field<"CLR_CNT", 16, 16, ReadWrite, "Deassert signal output when counter match this value", [
        Enum<"CLEAR_USING_MASK", 0, "Keep active until mask off">,
      ]>,
    ], "Panel Interface Signal Generator Register">,
    Register<"PIGEON_3_2", 0x8e0, 32, [
      Field<"SIG_LOGIC", 0, 4, ReadWrite, "Logic operation with another signal: DIS/AND/OR/COND", [
        Enum<"DIS", 0, "No logic operation">,
        Enum<"AND", 1, "sigout = sig_another AND this_sig">,
        Enum<"OR", 2, "sigout = sig_another OR this_sig">,
        Enum<"MASK", 3, "mask = sig_another AND other_masks">,
      ]>,
      Field<"SIG_ANOTHER", 4, 5, ReadWrite, "Select another signal for logic operation or as mask or counter tick event", [
        Enum<"CLEAR_USING_MASK", 0, "Keep active until mask off">,
      ]>,
    ], "Panel Interface Signal Generator Register">,
    Register<"PIGEON_4_0", 0x900, 32, [
      Field<"EN", 0, 1, ReadWrite, "Enable pigeon Mode on this signal">,
      Field<"POL", 1, 1, ReadWrite, "Polarity of signal output", [
        Enum<"ACTIVE_HIGH", 0, "Normal Signal (Active high)">,
        Enum<"ACTIVE_LOW", 1, "Inverted signal (Active low)">,
      ]>,
      Field<"INC_SEL", 2, 2, ReadWrite, "Event to incrment local counter", [
        Enum<"PCLK", 0, "pclk">,
        Enum<"LINE", 1, "Line start pulse">,
        Enum<"FRAME", 2, "Frame start pulse">,
        Enum<"SIG_ANOTHER", 3, "Use another signal as tick event">,
      ]>,
      Field<"OFFSET", 4, 4, ReadWrite, "offset on pclk unit">,
      Field<"MASK_CNT_SEL", 8, 4, ReadWrite, "select global counters as mask condition, use together with MASK_CNT", [
        Enum<"HSTATE_CNT", 0, "pclk counter within one hscan state">,
        Enum<"HSTATE_CYCLE", 1, "pclk cycle within one hscan state">,
        Enum<"VSTATE_CNT", 2, "line counter within one vscan state">,
        Enum<"VSTATE_CYCLE", 3, "line cycle within one vscan state">,
        Enum<"FRAME_CNT", 4, "frame counter">,
        Enum<"FRAME_CYCLE", 5, "frame cycle">,
        Enum<"HCNT", 6, "horizontal counter (pclk counter within one line )">,
        Enum<"VCNT", 7, "vertical counter (line counter within one frame)">,
      ]>,
      Field<"MASK_CNT", 12, 12, ReadWrite, "When the global counter selected through MASK_CNT_SEL matches value in this reg, pigeon local counter start ticking">,
      Field<"STATE_MASK", 24, 8, ReadWrite, "state_mask = (FS|FB|FD|FE) and (LS|LB|LD|LE) , select any combination of scan states as reference point for local counter to start ticking", [
        Enum<"FS", 1, "FRAME SYNC">,
        Enum<"FB", 2, "FRAME BEGIN">,
        Enum<"FD", 4, "FRAME DATA">,
        Enum<"FE", 8, "FRAME END">,
        Enum<"LS", 16, "LINE SYNC">,
        Enum<"LB", 32, "LINE BEGIN">,
        Enum<"LD", 64, "LINE DATA">,
        Enum<"LE", 128, "LINE END">,
      ]>,
    ], "Panel Interface Signal Generator Register">,
    Register<"PIGEON_4_1", 0x910, 32, [
      Field<"SET_CNT", 0, 16, ReadWrite, "Assert signal output when counter match this value", [
        Enum<"START_ACTIVE", 0, "Start as active">,
      ]>,
      Field<"CLR_CNT", 16, 16, ReadWrite, "Deassert signal output when counter match this value", [
        Enum<"CLEAR_USING_MASK", 0, "Keep active until mask off">,
      ]>,
    ], "Panel Interface Signal Generator Register">,
    Register<"PIGEON_4_2", 0x920, 32, [
      Field<"SIG_LOGIC", 0, 4, ReadWrite, "Logic operation with another signal: DIS/AND/OR/COND", [
        Enum<"DIS", 0, "No logic operation">,
        Enum<"AND", 1, "sigout = sig_another AND this_sig">,
        Enum<"OR", 2, "sigout = sig_another OR this_sig">,
        Enum<"MASK", 3, "mask = sig_another AND other_masks">,
      ]>,
      Field<"SIG_ANOTHER", 4, 5, ReadWrite, "Select another signal for logic operation or as mask or counter tick event", [
        Enum<"CLEAR_USING_MASK", 0, "Keep active until mask off">,
      ]>,
    ], "Panel Interface Signal Generator Register">,
    Register<"PIGEON_5_0", 0x940, 32, [
      Field<"EN", 0, 1, ReadWrite, "Enable pigeon Mode on this signal">,
      Field<"POL", 1, 1, ReadWrite, "Polarity of signal output", [
        Enum<"ACTIVE_HIGH", 0, "Normal Signal (Active high)">,
        Enum<"ACTIVE_LOW", 1, "Inverted signal (Active low)">,
      ]>,
      Field<"INC_SEL", 2, 2, ReadWrite, "Event to incrment local counter", [
        Enum<"PCLK", 0, "pclk">,
        Enum<"LINE", 1, "Line start pulse">,
        Enum<"FRAME", 2, "Frame start pulse">,
        Enum<"SIG_ANOTHER", 3, "Use another signal as tick event">,
      ]>,
      Field<"OFFSET", 4, 4, ReadWrite, "offset on pclk unit">,
      Field<"MASK_CNT_SEL", 8, 4, ReadWrite, "select global counters as mask condition, use together with MASK_CNT", [
        Enum<"HSTATE_CNT", 0, "pclk counter within one hscan state">,
        Enum<"HSTATE_CYCLE", 1, "pclk cycle within one hscan state">,
        Enum<"VSTATE_CNT", 2, "line counter within one vscan state">,
        Enum<"VSTATE_CYCLE", 3, "line cycle within one vscan state">,
        Enum<"FRAME_CNT", 4, "frame counter">,
        Enum<"FRAME_CYCLE", 5, "frame cycle">,
        Enum<"HCNT", 6, "horizontal counter (pclk counter within one line )">,
        Enum<"VCNT", 7, "vertical counter (line counter within one frame)">,
      ]>,
      Field<"MASK_CNT", 12, 12, ReadWrite, "When the global counter selected through MASK_CNT_SEL matches value in this reg, pigeon local counter start ticking">,
      Field<"STATE_MASK", 24, 8, ReadWrite, "state_mask = (FS|FB|FD|FE) and (LS|LB|LD|LE) , select any combination of scan states as reference point for local counter to start ticking", [
        Enum<"FS", 1, "FRAME SYNC">,
        Enum<"FB", 2, "FRAME BEGIN">,
        Enum<"FD", 4, "FRAME DATA">,
        Enum<"FE", 8, "FRAME END">,
        Enum<"LS", 16, "LINE SYNC">,
        Enum<"LB", 32, "LINE BEGIN">,
        Enum<"LD", 64, "LINE DATA">,
        Enum<"LE", 128, "LINE END">,
      ]>,
    ], "Panel Interface Signal Generator Register">,
    Register<"PIGEON_5_1", 0x950, 32, [
      Field<"SET_CNT", 0, 16, ReadWrite, "Assert signal output when counter match this value", [
        Enum<"START_ACTIVE", 0, "Start as active">,
      ]>,
      Field<"CLR_CNT", 16, 16, ReadWrite, "Deassert signal output when counter match this value", [
        Enum<"CLEAR_USING_MASK", 0, "Keep active until mask off">,
      ]>,
    ], "Panel Interface Signal Generator Register">,
    Register<"PIGEON_5_2", 0x960, 32, [
      Field<"SIG_LOGIC", 0, 4, ReadWrite, "Logic operation with another signal: DIS/AND/OR/COND", [
        Enum<"DIS", 0, "No logic operation">,
        Enum<"AND", 1, "sigout = sig_another AND this_sig">,
        Enum<"OR", 2, "sigout = sig_another OR this_sig">,
        Enum<"MASK", 3, "mask = sig_another AND other_masks">,
      ]>,
      Field<"SIG_ANOTHER", 4, 5, ReadWrite, "Select another signal for logic operation or as mask or counter tick event", [
        Enum<"CLEAR_USING_MASK", 0, "Keep active until mask off">,
      ]>,
    ], "Panel Interface Signal Generator Register">,
    Register<"PIGEON_6_0", 0x980, 32, [
      Field<"EN", 0, 1, ReadWrite, "Enable pigeon Mode on this signal">,
      Field<"POL", 1, 1, ReadWrite, "Polarity of signal output", [
        Enum<"ACTIVE_HIGH", 0, "Normal Signal (Active high)">,
        Enum<"ACTIVE_LOW", 1, "Inverted signal (Active low)">,
      ]>,
      Field<"INC_SEL", 2, 2, ReadWrite, "Event to incrment local counter", [
        Enum<"PCLK", 0, "pclk">,
        Enum<"LINE", 1, "Line start pulse">,
        Enum<"FRAME", 2, "Frame start pulse">,
        Enum<"SIG_ANOTHER", 3, "Use another signal as tick event">,
      ]>,
      Field<"OFFSET", 4, 4, ReadWrite, "offset on pclk unit">,
      Field<"MASK_CNT_SEL", 8, 4, ReadWrite, "select global counters as mask condition, use together with MASK_CNT", [
        Enum<"HSTATE_CNT", 0, "pclk counter within one hscan state">,
        Enum<"HSTATE_CYCLE", 1, "pclk cycle within one hscan state">,
        Enum<"VSTATE_CNT", 2, "line counter within one vscan state">,
        Enum<"VSTATE_CYCLE", 3, "line cycle within one vscan state">,
        Enum<"FRAME_CNT", 4, "frame counter">,
        Enum<"FRAME_CYCLE", 5, "frame cycle">,
        Enum<"HCNT", 6, "horizontal counter (pclk counter within one line )">,
        Enum<"VCNT", 7, "vertical counter (line counter within one frame)">,
      ]>,
      Field<"MASK_CNT", 12, 12, ReadWrite, "When the global counter selected through MASK_CNT_SEL matches value in this reg, pigeon local counter start ticking">,
      Field<"STATE_MASK", 24, 8, ReadWrite, "state_mask = (FS|FB|FD|FE) and (LS|LB|LD|LE) , select any combination of scan states as reference point for local counter to start ticking", [
        Enum<"FS", 1, "FRAME SYNC">,
        Enum<"FB", 2, "FRAME BEGIN">,
        Enum<"FD", 4, "FRAME DATA">,
        Enum<"FE", 8, "FRAME END">,
        Enum<"LS", 16, "LINE SYNC">,
        Enum<"LB", 32, "LINE BEGIN">,
        Enum<"LD", 64, "LINE DATA">,
        Enum<"LE", 128, "LINE END">,
      ]>,
    ], "Panel Interface Signal Generator Register">,
    Register<"PIGEON_6_1", 0x990, 32, [
      Field<"SET_CNT", 0, 16, ReadWrite, "Assert signal output when counter match this value", [
        Enum<"START_ACTIVE", 0, "Start as active">,
      ]>,
      Field<"CLR_CNT", 16, 16, ReadWrite, "Deassert signal output when counter match this value", [
        Enum<"CLEAR_USING_MASK", 0, "Keep active until mask off">,
      ]>,
    ], "Panel Interface Signal Generator Register">,
    Register<"PIGEON_6_2", 0x9a0, 32, [
      Field<"SIG_LOGIC", 0, 4, ReadWrite, "Logic operation with another signal: DIS/AND/OR/COND", [
        Enum<"DIS", 0, "No logic operation">,
        Enum<"AND", 1, "sigout = sig_another AND this_sig">,
        Enum<"OR", 2, "sigout = sig_another OR this_sig">,
        Enum<"MASK", 3, "mask = sig_another AND other_masks">,
      ]>,
      Field<"SIG_ANOTHER", 4, 5, ReadWrite, "Select another signal for logic operation or as mask or counter tick event", [
        Enum<"CLEAR_USING_MASK", 0, "Keep active until mask off">,
      ]>,
    ], "Panel Interface Signal Generator Register">,
    Register<"PIGEON_7_0", 0x9c0, 32, [
      Field<"EN", 0, 1, ReadWrite, "Enable pigeon Mode on this signal">,
      Field<"POL", 1, 1, ReadWrite, "Polarity of signal output", [
        Enum<"ACTIVE_HIGH", 0, "Normal Signal (Active high)">,
        Enum<"ACTIVE_LOW", 1, "Inverted signal (Active low)">,
      ]>,
      Field<"INC_SEL", 2, 2, ReadWrite, "Event to incrment local counter", [
        Enum<"PCLK", 0, "pclk">,
        Enum<"LINE", 1, "Line start pulse">,
        Enum<"FRAME", 2, "Frame start pulse">,
        Enum<"SIG_ANOTHER", 3, "Use another signal as tick event">,
      ]>,
      Field<"OFFSET", 4, 4, ReadWrite, "offset on pclk unit">,
      Field<"MASK_CNT_SEL", 8, 4, ReadWrite, "select global counters as mask condition, use together with MASK_CNT", [
        Enum<"HSTATE_CNT", 0, "pclk counter within one hscan state">,
        Enum<"HSTATE_CYCLE", 1, "pclk cycle within one hscan state">,
        Enum<"VSTATE_CNT", 2, "line counter within one vscan state">,
        Enum<"VSTATE_CYCLE", 3, "line cycle within one vscan state">,
        Enum<"FRAME_CNT", 4, "frame counter">,
        Enum<"FRAME_CYCLE", 5, "frame cycle">,
        Enum<"HCNT", 6, "horizontal counter (pclk counter within one line )">,
        Enum<"VCNT", 7, "vertical counter (line counter within one frame)">,
      ]>,
      Field<"MASK_CNT", 12, 12, ReadWrite, "When the global counter selected through MASK_CNT_SEL matches value in this reg, pigeon local counter start ticking">,
      Field<"STATE_MASK", 24, 8, ReadWrite, "state_mask = (FS|FB|FD|FE) and (LS|LB|LD|LE) , select any combination of scan states as reference point for local counter to start ticking", [
        Enum<"FS", 1, "FRAME SYNC">,
        Enum<"FB", 2, "FRAME BEGIN">,
        Enum<"FD", 4, "FRAME DATA">,
        Enum<"FE", 8, "FRAME END">,
        Enum<"LS", 16, "LINE SYNC">,
        Enum<"LB", 32, "LINE BEGIN">,
        Enum<"LD", 64, "LINE DATA">,
        Enum<"LE", 128, "LINE END">,
      ]>,
    ], "Panel Interface Signal Generator Register">,
    Register<"PIGEON_7_1", 0x9d0, 32, [
      Field<"SET_CNT", 0, 16, ReadWrite, "Assert signal output when counter match this value", [
        Enum<"START_ACTIVE", 0, "Start as active">,
      ]>,
      Field<"CLR_CNT", 16, 16, ReadWrite, "Deassert signal output when counter match this value", [
        Enum<"CLEAR_USING_MASK", 0, "Keep active until mask off">,
      ]>,
    ], "Panel Interface Signal Generator Register">,
    Register<"PIGEON_7_2", 0x9e0, 32, [
      Field<"SIG_LOGIC", 0, 4, ReadWrite, "Logic operation with another signal: DIS/AND/OR/COND", [
        Enum<"DIS", 0, "No logic operation">,
        Enum<"AND", 1, "sigout = sig_another AND this_sig">,
        Enum<"OR", 2, "sigout = sig_another OR this_sig">,
        Enum<"MASK", 3, "mask = sig_another AND other_masks">,
      ]>,
      Field<"SIG_ANOTHER", 4, 5, ReadWrite, "Select another signal for logic operation or as mask or counter tick event", [
        Enum<"CLEAR_USING_MASK", 0, "Keep active until mask off">,
      ]>,
    ], "Panel Interface Signal Generator Register">,
    Register<"PIGEON_8_0", 0xa00, 32, [
      Field<"EN", 0, 1, ReadWrite, "Enable pigeon Mode on this signal">,
      Field<"POL", 1, 1, ReadWrite, "Polarity of signal output", [
        Enum<"ACTIVE_HIGH", 0, "Normal Signal (Active high)">,
        Enum<"ACTIVE_LOW", 1, "Inverted signal (Active low)">,
      ]>,
      Field<"INC_SEL", 2, 2, ReadWrite, "Event to incrment local counter", [
        Enum<"PCLK", 0, "pclk">,
        Enum<"LINE", 1, "Line start pulse">,
        Enum<"FRAME", 2, "Frame start pulse">,
        Enum<"SIG_ANOTHER", 3, "Use another signal as tick event">,
      ]>,
      Field<"OFFSET", 4, 4, ReadWrite, "offset on pclk unit">,
      Field<"MASK_CNT_SEL", 8, 4, ReadWrite, "select global counters as mask condition, use together with MASK_CNT", [
        Enum<"HSTATE_CNT", 0, "pclk counter within one hscan state">,
        Enum<"HSTATE_CYCLE", 1, "pclk cycle within one hscan state">,
        Enum<"VSTATE_CNT", 2, "line counter within one vscan state">,
        Enum<"VSTATE_CYCLE", 3, "line cycle within one vscan state">,
        Enum<"FRAME_CNT", 4, "frame counter">,
        Enum<"FRAME_CYCLE", 5, "frame cycle">,
        Enum<"HCNT", 6, "horizontal counter (pclk counter within one line )">,
        Enum<"VCNT", 7, "vertical counter (line counter within one frame)">,
      ]>,
      Field<"MASK_CNT", 12, 12, ReadWrite, "When the global counter selected through MASK_CNT_SEL matches value in this reg, pigeon local counter start ticking">,
      Field<"STATE_MASK", 24, 8, ReadWrite, "state_mask = (FS|FB|FD|FE) and (LS|LB|LD|LE) , select any combination of scan states as reference point for local counter to start ticking", [
        Enum<"FS", 1, "FRAME SYNC">,
        Enum<"FB", 2, "FRAME BEGIN">,
        Enum<"FD", 4, "FRAME DATA">,
        Enum<"FE", 8, "FRAME END">,
        Enum<"LS", 16, "LINE SYNC">,
        Enum<"LB", 32, "LINE BEGIN">,
        Enum<"LD", 64, "LINE DATA">,
        Enum<"LE", 128, "LINE END">,
      ]>,
    ], "Panel Interface Signal Generator Register">,
    Register<"PIGEON_8_1", 0xa10, 32, [
      Field<"SET_CNT", 0, 16, ReadWrite, "Assert signal output when counter match this value", [
        Enum<"START_ACTIVE", 0, "Start as active">,
      ]>,
      Field<"CLR_CNT", 16, 16, ReadWrite, "Deassert signal output when counter match this value", [
        Enum<"CLEAR_USING_MASK", 0, "Keep active until mask off">,
      ]>,
    ], "Panel Interface Signal Generator Register">,
    Register<"PIGEON_8_2", 0xa20, 32, [
      Field<"SIG_LOGIC", 0, 4, ReadWrite, "Logic operation with another signal: DIS/AND/OR/COND", [
        Enum<"DIS", 0, "No logic operation">,
        Enum<"AND", 1, "sigout = sig_another AND this_sig">,
        Enum<"OR", 2, "sigout = sig_another OR this_sig">,
        Enum<"MASK", 3, "mask = sig_another AND other_masks">,
      ]>,
      Field<"SIG_ANOTHER", 4, 5, ReadWrite, "Select another signal for logic operation or as mask or counter tick event", [
        Enum<"CLEAR_USING_MASK", 0, "Keep active until mask off">,
      ]>,
    ], "Panel Interface Signal Generator Register">,
    Register<"PIGEON_9_0", 0xa40, 32, [
      Field<"EN", 0, 1, ReadWrite, "Enable pigeon Mode on this signal">,
      Field<"POL", 1, 1, ReadWrite, "Polarity of signal output", [
        Enum<"ACTIVE_HIGH", 0, "Normal Signal (Active high)">,
        Enum<"ACTIVE_LOW", 1, "Inverted signal (Active low)">,
      ]>,
      Field<"INC_SEL", 2, 2, ReadWrite, "Event to incrment local counter", [
        Enum<"PCLK", 0, "pclk">,
        Enum<"LINE", 1, "Line start pulse">,
        Enum<"FRAME", 2, "Frame start pulse">,
        Enum<"SIG_ANOTHER", 3, "Use another signal as tick event">,
      ]>,
      Field<"OFFSET", 4, 4, ReadWrite, "offset on pclk unit">,
      Field<"MASK_CNT_SEL", 8, 4, ReadWrite, "select global counters as mask condition, use together with MASK_CNT", [
        Enum<"HSTATE_CNT", 0, "pclk counter within one hscan state">,
        Enum<"HSTATE_CYCLE", 1, "pclk cycle within one hscan state">,
        Enum<"VSTATE_CNT", 2, "line counter within one vscan state">,
        Enum<"VSTATE_CYCLE", 3, "line cycle within one vscan state">,
        Enum<"FRAME_CNT", 4, "frame counter">,
        Enum<"FRAME_CYCLE", 5, "frame cycle">,
        Enum<"HCNT", 6, "horizontal counter (pclk counter within one line )">,
        Enum<"VCNT", 7, "vertical counter (line counter within one frame)">,
      ]>,
      Field<"MASK_CNT", 12, 12, ReadWrite, "When the global counter selected through MASK_CNT_SEL matches value in this reg, pigeon local counter start ticking">,
      Field<"STATE_MASK", 24, 8, ReadWrite, "state_mask = (FS|FB|FD|FE) and (LS|LB|LD|LE) , select any combination of scan states as reference point for local counter to start ticking", [
        Enum<"FS", 1, "FRAME SYNC">,
        Enum<"FB", 2, "FRAME BEGIN">,
        Enum<"FD", 4, "FRAME DATA">,
        Enum<"FE", 8, "FRAME END">,
        Enum<"LS", 16, "LINE SYNC">,
        Enum<"LB", 32, "LINE BEGIN">,
        Enum<"LD", 64, "LINE DATA">,
        Enum<"LE", 128, "LINE END">,
      ]>,
    ], "Panel Interface Signal Generator Register">,
    Register<"PIGEON_9_1", 0xa50, 32, [
      Field<"SET_CNT", 0, 16, ReadWrite, "Assert signal output when counter match this value", [
        Enum<"START_ACTIVE", 0, "Start as active">,
      ]>,
      Field<"CLR_CNT", 16, 16, ReadWrite, "Deassert signal output when counter match this value", [
        Enum<"CLEAR_USING_MASK", 0, "Keep active until mask off">,
      ]>,
    ], "Panel Interface Signal Generator Register">,
    Register<"PIGEON_9_2", 0xa60, 32, [
      Field<"SIG_LOGIC", 0, 4, ReadWrite, "Logic operation with another signal: DIS/AND/OR/COND", [
        Enum<"DIS", 0, "No logic operation">,
        Enum<"AND", 1, "sigout = sig_another AND this_sig">,
        Enum<"OR", 2, "sigout = sig_another OR this_sig">,
        Enum<"MASK", 3, "mask = sig_another AND other_masks">,
      ]>,
      Field<"SIG_ANOTHER", 4, 5, ReadWrite, "Select another signal for logic operation or as mask or counter tick event", [
        Enum<"CLEAR_USING_MASK", 0, "Keep active until mask off">,
      ]>,
    ], "Panel Interface Signal Generator Register">,
    Register<"PIGEON_10_0", 0xa80, 32, [
      Field<"EN", 0, 1, ReadWrite, "Enable pigeon Mode on this signal">,
      Field<"POL", 1, 1, ReadWrite, "Polarity of signal output", [
        Enum<"ACTIVE_HIGH", 0, "Normal Signal (Active high)">,
        Enum<"ACTIVE_LOW", 1, "Inverted signal (Active low)">,
      ]>,
      Field<"INC_SEL", 2, 2, ReadWrite, "Event to incrment local counter", [
        Enum<"PCLK", 0, "pclk">,
        Enum<"LINE", 1, "Line start pulse">,
        Enum<"FRAME", 2, "Frame start pulse">,
        Enum<"SIG_ANOTHER", 3, "Use another signal as tick event">,
      ]>,
      Field<"OFFSET", 4, 4, ReadWrite, "offset on pclk unit">,
      Field<"MASK_CNT_SEL", 8, 4, ReadWrite, "select global counters as mask condition, use together with MASK_CNT", [
        Enum<"HSTATE_CNT", 0, "pclk counter within one hscan state">,
        Enum<"HSTATE_CYCLE", 1, "pclk cycle within one hscan state">,
        Enum<"VSTATE_CNT", 2, "line counter within one vscan state">,
        Enum<"VSTATE_CYCLE", 3, "line cycle within one vscan state">,
        Enum<"FRAME_CNT", 4, "frame counter">,
        Enum<"FRAME_CYCLE", 5, "frame cycle">,
        Enum<"HCNT", 6, "horizontal counter (pclk counter within one line )">,
        Enum<"VCNT", 7, "vertical counter (line counter within one frame)">,
      ]>,
      Field<"MASK_CNT", 12, 12, ReadWrite, "When the global counter selected through MASK_CNT_SEL matches value in this reg, pigeon local counter start ticking">,
      Field<"STATE_MASK", 24, 8, ReadWrite, "state_mask = (FS|FB|FD|FE) and (LS|LB|LD|LE) , select any combination of scan states as reference point for local counter to start ticking", [
        Enum<"FS", 1, "FRAME SYNC">,
        Enum<"FB", 2, "FRAME BEGIN">,
        Enum<"FD", 4, "FRAME DATA">,
        Enum<"FE", 8, "FRAME END">,
        Enum<"LS", 16, "LINE SYNC">,
        Enum<"LB", 32, "LINE BEGIN">,
        Enum<"LD", 64, "LINE DATA">,
        Enum<"LE", 128, "LINE END">,
      ]>,
    ], "Panel Interface Signal Generator Register">,
    Register<"PIGEON_10_1", 0xa90, 32, [
      Field<"SET_CNT", 0, 16, ReadWrite, "Assert signal output when counter match this value", [
        Enum<"START_ACTIVE", 0, "Start as active">,
      ]>,
      Field<"CLR_CNT", 16, 16, ReadWrite, "Deassert signal output when counter match this value", [
        Enum<"CLEAR_USING_MASK", 0, "Keep active until mask off">,
      ]>,
    ], "Panel Interface Signal Generator Register">,
    Register<"PIGEON_10_2", 0xaa0, 32, [
      Field<"SIG_LOGIC", 0, 4, ReadWrite, "Logic operation with another signal: DIS/AND/OR/COND", [
        Enum<"DIS", 0, "No logic operation">,
        Enum<"AND", 1, "sigout = sig_another AND this_sig">,
        Enum<"OR", 2, "sigout = sig_another OR this_sig">,
        Enum<"MASK", 3, "mask = sig_another AND other_masks">,
      ]>,
      Field<"SIG_ANOTHER", 4, 5, ReadWrite, "Select another signal for logic operation or as mask or counter tick event", [
        Enum<"CLEAR_USING_MASK", 0, "Keep active until mask off">,
      ]>,
    ], "Panel Interface Signal Generator Register">,
    Register<"PIGEON_11_0", 0xac0, 32, [
      Field<"EN", 0, 1, ReadWrite, "Enable pigeon Mode on this signal">,
      Field<"POL", 1, 1, ReadWrite, "Polarity of signal output", [
        Enum<"ACTIVE_HIGH", 0, "Normal Signal (Active high)">,
        Enum<"ACTIVE_LOW", 1, "Inverted signal (Active low)">,
      ]>,
      Field<"INC_SEL", 2, 2, ReadWrite, "Event to incrment local counter", [
        Enum<"PCLK", 0, "pclk">,
        Enum<"LINE", 1, "Line start pulse">,
        Enum<"FRAME", 2, "Frame start pulse">,
        Enum<"SIG_ANOTHER", 3, "Use another signal as tick event">,
      ]>,
      Field<"OFFSET", 4, 4, ReadWrite, "offset on pclk unit">,
      Field<"MASK_CNT_SEL", 8, 4, ReadWrite, "select global counters as mask condition, use together with MASK_CNT", [
        Enum<"HSTATE_CNT", 0, "pclk counter within one hscan state">,
        Enum<"HSTATE_CYCLE", 1, "pclk cycle within one hscan state">,
        Enum<"VSTATE_CNT", 2, "line counter within one vscan state">,
        Enum<"VSTATE_CYCLE", 3, "line cycle within one vscan state">,
        Enum<"FRAME_CNT", 4, "frame counter">,
        Enum<"FRAME_CYCLE", 5, "frame cycle">,
        Enum<"HCNT", 6, "horizontal counter (pclk counter within one line )">,
        Enum<"VCNT", 7, "vertical counter (line counter within one frame)">,
      ]>,
      Field<"MASK_CNT", 12, 12, ReadWrite, "When the global counter selected through MASK_CNT_SEL matches value in this reg, pigeon local counter start ticking">,
      Field<"STATE_MASK", 24, 8, ReadWrite, "state_mask = (FS|FB|FD|FE) and (LS|LB|LD|LE) , select any combination of scan states as reference point for local counter to start ticking", [
        Enum<"FS", 1, "FRAME SYNC">,
        Enum<"FB", 2, "FRAME BEGIN">,
        Enum<"FD", 4, "FRAME DATA">,
        Enum<"FE", 8, "FRAME END">,
        Enum<"LS", 16, "LINE SYNC">,
        Enum<"LB", 32, "LINE BEGIN">,
        Enum<"LD", 64, "LINE DATA">,
        Enum<"LE", 128, "LINE END">,
      ]>,
    ], "Panel Interface Signal Generator Register">,
    Register<"PIGEON_11_1", 0xad0, 32, [
      Field<"SET_CNT", 0, 16, ReadWrite, "Assert signal output when counter match this value", [
        Enum<"START_ACTIVE", 0, "Start as active">,
      ]>,
      Field<"CLR_CNT", 16, 16, ReadWrite, "Deassert signal output when counter match this value", [
        Enum<"CLEAR_USING_MASK", 0, "Keep active until mask off">,
      ]>,
    ], "Panel Interface Signal Generator Register">,
    Register<"PIGEON_11_2", 0xae0, 32, [
      Field<"SIG_LOGIC", 0, 4, ReadWrite, "Logic operation with another signal: DIS/AND/OR/COND", [
        Enum<"DIS", 0, "No logic operation">,
        Enum<"AND", 1, "sigout = sig_another AND this_sig">,
        Enum<"OR", 2, "sigout = sig_another OR this_sig">,
        Enum<"MASK", 3, "mask = sig_another AND other_masks">,
      ]>,
      Field<"SIG_ANOTHER", 4, 5, ReadWrite, "Select another signal for logic operation or as mask or counter tick event", [
        Enum<"CLEAR_USING_MASK", 0, "Keep active until mask off">,
      ]>,
    ], "Panel Interface Signal Generator Register">,
    Register<"LUT_CTRL", 0xb00, 32, [
      Field<"LUT_BYPASS", 0, 1, ReadWrite, "Setting this bit will bypass the LUT memory resource completely">,
    ], "Lookup Table Data Register.">,
    Register<"LUT0_ADDR", 0xb10, 32, [
      Field<"ADDR", 0, 8, ReadWrite, "LUT indexed address pointer">,
    ], "Lookup Table Control Register.">,
    Register<"LUT0_DATA", 0xb20, 32, [
      Field<"DATA", 0, 32, ReadWrite, "Writing this field will load 4 bytes, aligned to four byte boundaries, of data indexed by the ADDR field of the REG_LUT_CTRL register">,
    ], "Lookup Table Data Register.">,
    Register<"LUT1_ADDR", 0xb30, 32, [
      Field<"ADDR", 0, 8, ReadWrite, "LUT indexed address pointer">,
    ], "Lookup Table Control Register.">,
    Register<"LUT1_DATA", 0xb40, 32, [
      Field<"DATA", 0, 32, ReadWrite, "Writing this field will load 4 bytes, aligned to four byte boundaries, of data indexed by the ADDR field of the REG_LUT_CTRL register">,
    ], "Lookup Table Data Register.">,
  ];
}

class LCDIFInstance<string Name, int Base> : PeripheralInstance<Name, Base, LCDIFPeripheral>;
def LCDIF : LCDIFInstance<"LCDIF", 0x402b8000>;

#endif // _PERIPHERALS_LCDIF_TD
