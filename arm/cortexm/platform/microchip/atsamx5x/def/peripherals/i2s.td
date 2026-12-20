#ifndef _PERIPHERALS_ATSAMX5X_I2S_TD
#define _PERIPHERALS_ATSAMX5X_I2S_TD

include "base.td"

// Writes to the SyncedRegisters below are synchronized to the peripheral
// clock: SYNCBUSY reports the write in progress (datasheet "Write-Synchronized"
// property). Repeated and read-synchronized registers are not marked.
def I2SPeripheral : PeripheralType<"I2S", "Inter-IC Sound Interface"> {
  let registers = [
    SyncedRegister<"CTRLA", 0x0, 8, WriteSync<"SYNCBUSY", "SWRST|ENABLE|CKEN0|CKEN1|TXEN|RXEN", false>, [
      Field<"SWRST", 0, 1, ReadWriteOneToSet, "Software Reset">,
      Field<"ENABLE", 1, 1, ReadWrite, "Enable">,
      Field<"CKEN0", 2, 1, ReadWrite, "Clock Unit 0 Enable">,
      Field<"CKEN1", 3, 1, ReadWrite, "Clock Unit 1 Enable">,
      Field<"TXEN", 4, 1, ReadWrite, "Tx Serializer Enable">,
      Field<"RXEN", 5, 1, ReadWrite, "Rx Serializer Enable">,
    ], "Control A">,
    RepeatingRegister<"CLKCTRL", 2, 0x4, 32, [
      Field<"SLOTSIZE", 0, 2, ReadWrite, "Slot Size", [
        Enum<"V_8", 0, "8-bit Slot for Clock Unit n">,
        Enum<"V_16", 1, "16-bit Slot for Clock Unit n">,
        Enum<"V_24", 2, "24-bit Slot for Clock Unit n">,
        Enum<"V_32", 3, "32-bit Slot for Clock Unit n">,
      ]>,
      Field<"NBSLOTS", 2, 3, ReadWrite, "Number of Slots in Frame">,
      Field<"FSWIDTH", 5, 2, ReadWrite, "Frame Sync Width", [
        Enum<"SLOT", 0, "Frame Sync Pulse is 1 Slot wide (default for I2S protocol)">,
        Enum<"HALF", 1, "Frame Sync Pulse is half a Frame wide">,
        Enum<"BIT", 2, "Frame Sync Pulse is 1 Bit wide">,
        Enum<"BURST", 3, "Clock Unit n operates in Burst mode, with a 1-bit wide Frame Sync pulse per Data sample, only when Data transfer is requested">,
      ]>,
      Field<"BITDELAY", 7, 1, ReadWrite, "Data Delay from Frame Sync", [
        Enum<"LJ", 0, "Left Justified (0 Bit Delay)">,
        Enum<"I2S", 1, "I2S (1 Bit Delay)">,
      ]>,
      Field<"FSSEL", 8, 1, ReadWrite, "Frame Sync Select", [
        Enum<"SCKDIV", 0, "Divided Serial Clock n is used as Frame Sync n source">,
        Enum<"FSPIN", 1, "FSn input pin is used as Frame Sync n source">,
      ]>,
      Field<"FSINV", 9, 1, ReadWrite, "Frame Sync Invert">,
      Field<"FSOUTINV", 10, 1, ReadWrite, "Frame Sync Output Invert">,
      Field<"SCKSEL", 11, 1, ReadWrite, "Serial Clock Select", [
        Enum<"MCKDIV", 0, "Divided Master Clock n is used as Serial Clock n source">,
        Enum<"SCKPIN", 1, "SCKn input pin is used as Serial Clock n source">,
      ]>,
      Field<"SCKOUTINV", 12, 1, ReadWrite, "Serial Clock Output Invert">,
      Field<"MCKSEL", 13, 1, ReadWrite, "Master Clock Select", [
        Enum<"GCLK", 0, "GCLK_I2S_n is used as Master Clock n source">,
        Enum<"MCKPIN", 1, "MCKn input pin is used as Master Clock n source">,
      ]>,
      Field<"MCKEN", 14, 1, ReadWrite, "Master Clock Enable">,
      Field<"MCKOUTINV", 15, 1, ReadWrite, "Master Clock Output Invert">,
      Field<"MCKDIV", 16, 6, ReadWrite, "Master Clock Division Factor">,
      Field<"MCKOUTDIV", 24, 6, ReadWrite, "Master Clock Output Division Factor">,
    ], "Clock Unit n Control">,
    Register<"INTENCLR", 0xc, 16, [
      Field<"RXRDY0", 0, 1, ReadWriteOneToClear, "Receive Ready 0 Interrupt Enable">,
      Field<"RXRDY1", 1, 1, ReadWriteOneToClear, "Receive Ready 1 Interrupt Enable">,
      Field<"RXOR0", 4, 1, ReadWriteOneToClear, "Receive Overrun 0 Interrupt Enable">,
      Field<"RXOR1", 5, 1, ReadWriteOneToClear, "Receive Overrun 1 Interrupt Enable">,
      Field<"TXRDY0", 8, 1, ReadWriteOneToClear, "Transmit Ready 0 Interrupt Enable">,
      Field<"TXRDY1", 9, 1, ReadWriteOneToClear, "Transmit Ready 1 Interrupt Enable">,
      Field<"TXUR0", 12, 1, ReadWriteOneToClear, "Transmit Underrun 0 Interrupt Enable">,
      Field<"TXUR1", 13, 1, ReadWriteOneToClear, "Transmit Underrun 1 Interrupt Enable">,
    ], "Interrupt Enable Clear">,
    Register<"INTENSET", 0x10, 16, [
      Field<"RXRDY0", 0, 1, ReadWriteOneToSet, "Receive Ready 0 Interrupt Enable">,
      Field<"RXRDY1", 1, 1, ReadWriteOneToSet, "Receive Ready 1 Interrupt Enable">,
      Field<"RXOR0", 4, 1, ReadWriteOneToSet, "Receive Overrun 0 Interrupt Enable">,
      Field<"RXOR1", 5, 1, ReadWriteOneToSet, "Receive Overrun 1 Interrupt Enable">,
      Field<"TXRDY0", 8, 1, ReadWriteOneToSet, "Transmit Ready 0 Interrupt Enable">,
      Field<"TXRDY1", 9, 1, ReadWriteOneToSet, "Transmit Ready 1 Interrupt Enable">,
      Field<"TXUR0", 12, 1, ReadWriteOneToSet, "Transmit Underrun 0 Interrupt Enable">,
      Field<"TXUR1", 13, 1, ReadWriteOneToSet, "Transmit Underrun 1 Interrupt Enable">,
    ], "Interrupt Enable Set">,
    Register<"INTFLAG", 0x14, 16, [
      Field<"RXRDY0", 0, 1, ReadWriteOneToClear, "Receive Ready 0">,
      Field<"RXRDY1", 1, 1, ReadWriteOneToClear, "Receive Ready 1">,
      Field<"RXOR0", 4, 1, ReadWriteOneToClear, "Receive Overrun 0">,
      Field<"RXOR1", 5, 1, ReadWriteOneToClear, "Receive Overrun 1">,
      Field<"TXRDY0", 8, 1, ReadWriteOneToClear, "Transmit Ready 0">,
      Field<"TXRDY1", 9, 1, ReadWriteOneToClear, "Transmit Ready 1">,
      Field<"TXUR0", 12, 1, ReadWriteOneToClear, "Transmit Underrun 0">,
      Field<"TXUR1", 13, 1, ReadWriteOneToClear, "Transmit Underrun 1">,
    ], "Interrupt Flag Status and Clear">,
    Register<"SYNCBUSY", 0x18, 16, [
      Field<"SWRST", 0, 1, ReadOnly, "Software Reset Synchronization Status">,
      Field<"ENABLE", 1, 1, ReadOnly, "Enable Synchronization Status">,
      Field<"CKEN0", 2, 1, ReadOnly, "Clock Unit 0 Enable Synchronization Status">,
      Field<"CKEN1", 3, 1, ReadOnly, "Clock Unit 1 Enable Synchronization Status">,
      Field<"TXEN", 4, 1, ReadOnly, "Tx Serializer Enable Synchronization Status">,
      Field<"RXEN", 5, 1, ReadOnly, "Rx Serializer Enable Synchronization Status">,
      Field<"TXDATA", 8, 1, ReadOnly, "Tx Data Synchronization Status">,
      Field<"RXDATA", 9, 1, ReadOnly, "Rx Data Synchronization Status">,
    ], "Synchronization Status">,
    Register<"TXCTRL", 0x20, 32, [
      Field<"SERMODE", 0, 2, ReadWrite, "Serializer Mode", [
        Enum<"RX", 0, "Receive">,
        Enum<"TX", 1, "Transmit">,
        Enum<"PDM2", 2, "Receive one PDM data on each serial clock edge">,
      ]>,
      Field<"TXDEFAULT", 2, 2, ReadWrite, "Line Default Line when Slot Disabled", [
        Enum<"ZERO", 0, "Output Default Value is 0">,
        Enum<"ONE", 1, "Output Default Value is 1">,
        Enum<"HIZ", 3, "Output Default Value is high impedance">,
      ]>,
      Field<"TXSAME", 4, 1, ReadWrite, "Transmit Data when Underrun", [
        Enum<"ZERO", 0, "Zero data transmitted in case of underrun">,
        Enum<"SAME", 1, "Last data transmitted in case of underrun">,
      ]>,
      Field<"CLKSEL", 5, 1, ReadWrite, "Clock Unit Selection", [
        Enum<"CLK0", 0, "Use Clock Unit 0">,
        Enum<"CLK1", 1, "Use Clock Unit 1">,
      ]>,
      Field<"SLOTADJ", 7, 1, ReadWrite, "Data Slot Formatting Adjust", [
        Enum<"RIGHT", 0, "Data is right adjusted in slot">,
        Enum<"LEFT", 1, "Data is left adjusted in slot">,
      ]>,
      Field<"DATASIZE", 8, 3, ReadWrite, "Data Word Size", [
        Enum<"V_32", 0, "32 bits">,
        Enum<"V_24", 1, "24 bits">,
        Enum<"V_20", 2, "20 bits">,
        Enum<"V_18", 3, "18 bits">,
        Enum<"V_16", 4, "16 bits">,
        Enum<"V_16C", 5, "16 bits compact stereo">,
        Enum<"V_8", 6, "8 bits">,
        Enum<"V_8C", 7, "8 bits compact stereo">,
      ]>,
      Field<"WORDADJ", 12, 1, ReadWrite, "Data Word Formatting Adjust", [
        Enum<"RIGHT", 0, "Data is right adjusted in word">,
        Enum<"LEFT", 1, "Data is left adjusted in word">,
      ]>,
      Field<"EXTEND", 13, 2, ReadWrite, "Data Formatting Bit Extension", [
        Enum<"ZERO", 0, "Extend with zeroes">,
        Enum<"ONE", 1, "Extend with ones">,
        Enum<"MSBIT", 2, "Extend with Most Significant Bit">,
        Enum<"LSBIT", 3, "Extend with Least Significant Bit">,
      ]>,
      Field<"BITREV", 15, 1, ReadWrite, "Data Formatting Bit Reverse", [
        Enum<"MSBIT", 0, "Transfer Data Most Significant Bit (MSB) first (default for I2S protocol)">,
        Enum<"LSBIT", 1, "Transfer Data Least Significant Bit (LSB) first">,
      ]>,
      Field<"SLOTDIS0", 16, 1, ReadWrite, "Slot 0 Disabled for this Serializer">,
      Field<"SLOTDIS1", 17, 1, ReadWrite, "Slot 1 Disabled for this Serializer">,
      Field<"SLOTDIS2", 18, 1, ReadWrite, "Slot 2 Disabled for this Serializer">,
      Field<"SLOTDIS3", 19, 1, ReadWrite, "Slot 3 Disabled for this Serializer">,
      Field<"SLOTDIS4", 20, 1, ReadWrite, "Slot 4 Disabled for this Serializer">,
      Field<"SLOTDIS5", 21, 1, ReadWrite, "Slot 5 Disabled for this Serializer">,
      Field<"SLOTDIS6", 22, 1, ReadWrite, "Slot 6 Disabled for this Serializer">,
      Field<"SLOTDIS7", 23, 1, ReadWrite, "Slot 7 Disabled for this Serializer">,
      Field<"MONO", 24, 1, ReadWrite, "Mono Mode", [
        Enum<"STEREO", 0, "Normal mode">,
        Enum<"MONO", 1, "Left channel data is duplicated to right channel">,
      ]>,
      Field<"DMA", 25, 1, ReadWrite, "Single or Multiple DMA Channels", [
        Enum<"SINGLE", 0, "Single DMA channel">,
        Enum<"MULTIPLE", 1, "One DMA channel per data channel">,
      ]>,
    ], "Tx Serializer Control">,
    Register<"RXCTRL", 0x24, 32, [
      Field<"SERMODE", 0, 2, ReadWrite, "Serializer Mode", [
        Enum<"RX", 0, "Receive">,
        Enum<"PDM2", 2, "Receive one PDM data on each serial clock edge">,
      ]>,
      Field<"CLKSEL", 5, 1, ReadWrite, "Clock Unit Selection", [
        Enum<"CLK0", 0, "Use Clock Unit 0">,
        Enum<"CLK1", 1, "Use Clock Unit 1">,
      ]>,
      Field<"SLOTADJ", 7, 1, ReadWrite, "Data Slot Formatting Adjust", [
        Enum<"RIGHT", 0, "Data is right adjusted in slot">,
        Enum<"LEFT", 1, "Data is left adjusted in slot">,
      ]>,
      Field<"DATASIZE", 8, 3, ReadWrite, "Data Word Size", [
        Enum<"V_32", 0, "32 bits">,
        Enum<"V_24", 1, "24 bits">,
        Enum<"V_20", 2, "20 bits">,
        Enum<"V_18", 3, "18 bits">,
        Enum<"V_16", 4, "16 bits">,
        Enum<"V_16C", 5, "16 bits compact stereo">,
        Enum<"V_8", 6, "8 bits">,
        Enum<"V_8C", 7, "8 bits compact stereo">,
      ]>,
      Field<"WORDADJ", 12, 1, ReadWrite, "Data Word Formatting Adjust", [
        Enum<"RIGHT", 0, "Data is right adjusted in word">,
        Enum<"LEFT", 1, "Data is left adjusted in word">,
      ]>,
      Field<"EXTEND", 13, 2, ReadWrite, "Data Formatting Bit Extension", [
        Enum<"ZERO", 0, "Extend with zeroes">,
        Enum<"ONE", 1, "Extend with ones">,
        Enum<"MSBIT", 2, "Extend with Most Significant Bit">,
        Enum<"LSBIT", 3, "Extend with Least Significant Bit">,
      ]>,
      Field<"BITREV", 15, 1, ReadWrite, "Data Formatting Bit Reverse", [
        Enum<"MSBIT", 0, "Transfer Data Most Significant Bit (MSB) first (default for I2S protocol)">,
        Enum<"LSBIT", 1, "Transfer Data Least Significant Bit (LSB) first">,
      ]>,
      Field<"SLOTDIS0", 16, 1, ReadWrite, "Slot 0 Disabled for this Serializer">,
      Field<"SLOTDIS1", 17, 1, ReadWrite, "Slot 1 Disabled for this Serializer">,
      Field<"SLOTDIS2", 18, 1, ReadWrite, "Slot 2 Disabled for this Serializer">,
      Field<"SLOTDIS3", 19, 1, ReadWrite, "Slot 3 Disabled for this Serializer">,
      Field<"SLOTDIS4", 20, 1, ReadWrite, "Slot 4 Disabled for this Serializer">,
      Field<"SLOTDIS5", 21, 1, ReadWrite, "Slot 5 Disabled for this Serializer">,
      Field<"SLOTDIS6", 22, 1, ReadWrite, "Slot 6 Disabled for this Serializer">,
      Field<"SLOTDIS7", 23, 1, ReadWrite, "Slot 7 Disabled for this Serializer">,
      Field<"MONO", 24, 1, ReadWrite, "Mono Mode", [
        Enum<"STEREO", 0, "Normal mode">,
        Enum<"MONO", 1, "Left channel data is duplicated to right channel">,
      ]>,
      Field<"DMA", 25, 1, ReadWrite, "Single or Multiple DMA Channels", [
        Enum<"SINGLE", 0, "Single DMA channel">,
        Enum<"MULTIPLE", 1, "One DMA channel per data channel">,
      ]>,
      Field<"RXLOOP", 26, 1, ReadWrite, "Loop-back Test Mode">,
    ], "Rx Serializer Control">,
    SyncedRegister<"TXDATA", 0x30, 32, WriteSync<"SYNCBUSY", "TXDATA", false>, [
      Field<"DATA", 0, 32, WriteOnly, "Sample Data">,
    ], "Tx Data">,
    Register<"RXDATA", 0x34, 32, [
      Field<"DATA", 0, 32, ReadOnly, "Sample Data">,
    ], "Rx Data">,
  ];
}

def I2S : PeripheralInstance<"I2S", 0x43002800, I2SPeripheral>;

#endif // _PERIPHERALS_ATSAMX5X_I2S_TD
