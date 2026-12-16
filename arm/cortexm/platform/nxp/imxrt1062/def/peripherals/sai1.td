#ifndef _PERIPHERALS_SAI1_TD
#define _PERIPHERALS_SAI1_TD

include "base.td"

def SAI1Peripheral : PeripheralType<"SAI1", "I2S"> {
  let accessWidth = 32;
  let registers = [
    Register<"VERID", 0x0, 32, [
      Field<"FEATURE", 0, 16, Read, "Feature Specification Number", [
        Enum<"FEATURE_0", 0, "Standard feature set.">,
      ]>,
      Field<"MINOR", 16, 8, Read, "Minor Version Number">,
      Field<"MAJOR", 24, 8, Read, "Major Version Number">,
    ], "Version ID Register">,
    Register<"PARAM", 0x4, 32, [
      Field<"DATALINE", 0, 4, Read, "Number of Datalines">,
      Field<"FIFO", 8, 4, Read, "FIFO Size">,
      Field<"FRAME", 16, 4, Read, "Frame Size">,
    ], "Parameter Register">,
    Register<"TCSR", 0x8, 32, [
      Field<"FRDE", 0, 1, ReadWrite, "FIFO Request DMA Enable", [
        Enum<"FRDE_0", 0, "Disables the DMA request.">,
        Enum<"FRDE_1", 1, "Enables the DMA request.">,
      ]>,
      Field<"FWDE", 1, 1, ReadWrite, "FIFO Warning DMA Enable", [
        Enum<"FWDE_0", 0, "Disables the DMA request.">,
        Enum<"FWDE_1", 1, "Enables the DMA request.">,
      ]>,
      Field<"FRIE", 8, 1, ReadWrite, "FIFO Request Interrupt Enable", [
        Enum<"FRIE_0", 0, "Disables the interrupt.">,
        Enum<"FRIE_1", 1, "Enables the interrupt.">,
      ]>,
      Field<"FWIE", 9, 1, ReadWrite, "FIFO Warning Interrupt Enable", [
        Enum<"FWIE_0", 0, "Disables the interrupt.">,
        Enum<"FWIE_1", 1, "Enables the interrupt.">,
      ]>,
      Field<"FEIE", 10, 1, ReadWrite, "FIFO Error Interrupt Enable", [
        Enum<"FEIE_0", 0, "Disables the interrupt.">,
        Enum<"FEIE_1", 1, "Enables the interrupt.">,
      ]>,
      Field<"SEIE", 11, 1, ReadWrite, "Sync Error Interrupt Enable", [
        Enum<"SEIE_0", 0, "Disables interrupt.">,
        Enum<"SEIE_1", 1, "Enables interrupt.">,
      ]>,
      Field<"WSIE", 12, 1, ReadWrite, "Word Start Interrupt Enable", [
        Enum<"WSIE_0", 0, "Disables interrupt.">,
        Enum<"WSIE_1", 1, "Enables interrupt.">,
      ]>,
      Field<"FRF", 16, 1, Read, "FIFO Request Flag", [
        Enum<"FRF_0", 0, "Transmit FIFO watermark has not been reached.">,
        Enum<"FRF_1", 1, "Transmit FIFO watermark has been reached.">,
      ]>,
      Field<"FWF", 17, 1, Read, "FIFO Warning Flag", [
        Enum<"FWF_0", 0, "No enabled transmit FIFO is empty.">,
        Enum<"FWF_1", 1, "Enabled transmit FIFO is empty.">,
      ]>,
      Field<"FEF", 18, 1, ReadWriteOneToClear, "FIFO Error Flag", [
        Enum<"FEF_0", 0, "Transmit underrun not detected.">,
        Enum<"FEF_1", 1, "Transmit underrun detected.">,
      ]>,
      Field<"SEF", 19, 1, ReadWriteOneToClear, "Sync Error Flag", [
        Enum<"SEF_0", 0, "Sync error not detected.">,
        Enum<"SEF_1", 1, "Frame sync error detected.">,
      ]>,
      Field<"WSF", 20, 1, ReadWriteOneToClear, "Word Start Flag", [
        Enum<"WSF_0", 0, "Start of word not detected.">,
        Enum<"WSF_1", 1, "Start of word detected.">,
      ]>,
      Field<"SR", 24, 1, ReadWrite, "Software Reset", [
        Enum<"SR_0", 0, "No effect.">,
        Enum<"SR_1", 1, "Software reset.">,
      ]>,
      Field<"FR", 25, 1, ReadWrite, "FIFO Reset", [
        Enum<"FR_0", 0, "No effect.">,
        Enum<"FR_1", 1, "FIFO reset.">,
      ]>,
      Field<"BCE", 28, 1, ReadWrite, "Bit Clock Enable", [
        Enum<"BCE_0", 0, "Transmit bit clock is disabled.">,
        Enum<"BCE_1", 1, "Transmit bit clock is enabled.">,
      ]>,
      Field<"DBGE", 29, 1, ReadWrite, "Debug Enable", [
        Enum<"DBGE_0", 0, "Transmitter is disabled in Debug mode, after completing the current frame.">,
        Enum<"DBGE_1", 1, "Transmitter is enabled in Debug mode.">,
      ]>,
      Field<"STOPE", 30, 1, ReadWrite, "Stop Enable", [
        Enum<"STOPE_0", 0, "Transmitter disabled in Stop mode.">,
        Enum<"STOPE_1", 1, "Transmitter enabled in Stop mode.">,
      ]>,
      Field<"TE", 31, 1, ReadWrite, "Transmitter Enable", [
        Enum<"TE_0", 0, "Transmitter is disabled.">,
        Enum<"TE_1", 1, "Transmitter is enabled, or transmitter has been disabled and has not yet reached end of frame.">,
      ]>,
    ], "SAI Transmit Control Register">,
    Register<"TCR1", 0xc, 32, [
      Field<"TFW", 0, 5, ReadWrite, "Transmit FIFO Watermark">,
    ], "SAI Transmit Configuration 1 Register">,
    Register<"TCR2", 0x10, 32, [
      Field<"DIV", 0, 8, ReadWrite, "Bit Clock Divide">,
      Field<"BCD", 24, 1, ReadWrite, "Bit Clock Direction", [
        Enum<"BCD_0", 0, "Bit clock is generated externally in Slave mode.">,
        Enum<"BCD_1", 1, "Bit clock is generated internally in Master mode.">,
      ]>,
      Field<"BCP", 25, 1, ReadWrite, "Bit Clock Polarity", [
        Enum<"BCP_0", 0, "Bit clock is active high with drive outputs on rising edge and sample inputs on falling edge.">,
        Enum<"BCP_1", 1, "Bit clock is active low with drive outputs on falling edge and sample inputs on rising edge.">,
      ]>,
      Field<"MSEL", 26, 2, ReadWrite, "MCLK Select", [
        Enum<"MSEL_0", 0, "Bus Clock selected.">,
        Enum<"MSEL_1", 1, "Master Clock (MCLK) 1 option selected.">,
        Enum<"MSEL_2", 2, "Master Clock (MCLK) 2 option selected.">,
        Enum<"MSEL_3", 3, "Master Clock (MCLK) 3 option selected.">,
      ]>,
      Field<"BCI", 28, 1, ReadWrite, "Bit Clock Input", [
        Enum<"BCI_0", 0, "No effect.">,
        Enum<"BCI_1", 1, "Internal logic is clocked as if bit clock was externally generated.">,
      ]>,
      Field<"BCS", 29, 1, ReadWrite, "Bit Clock Swap", [
        Enum<"BCS_0", 0, "Use the normal bit clock source.">,
        Enum<"BCS_1", 1, "Swap the bit clock source.">,
      ]>,
      Field<"SYNC", 30, 2, ReadWrite, "Synchronous Mode", [
        Enum<"SYNC_0", 0, "Asynchronous mode.">,
        Enum<"SYNC_1", 1, "Synchronous with receiver.">,
      ]>,
    ], "SAI Transmit Configuration 2 Register">,
    Register<"TCR3", 0x14, 32, [
      Field<"WDFL", 0, 5, ReadWrite, "Word Flag Configuration">,
      Field<"TCE", 16, 4, ReadWrite, "Transmit Channel Enable">,
      Field<"CFR", 24, 4, ReadWrite, "Channel FIFO Reset">,
    ], "SAI Transmit Configuration 3 Register">,
    Register<"TCR4", 0x18, 32, [
      Field<"FSD", 0, 1, ReadWrite, "Frame Sync Direction", [
        Enum<"FSD_0", 0, "Frame sync is generated externally in Slave mode.">,
        Enum<"FSD_1", 1, "Frame sync is generated internally in Master mode.">,
      ]>,
      Field<"FSP", 1, 1, ReadWrite, "Frame Sync Polarity", [
        Enum<"FSP_0", 0, "Frame sync is active high.">,
        Enum<"FSP_1", 1, "Frame sync is active low.">,
      ]>,
      Field<"ONDEM", 2, 1, ReadWrite, "On Demand Mode", [
        Enum<"ONDEM_0", 0, "Internal frame sync is generated continuously.">,
        Enum<"ONDEM_1", 1, "Internal frame sync is generated when the FIFO warning flag is clear.">,
      ]>,
      Field<"FSE", 3, 1, ReadWrite, "Frame Sync Early", [
        Enum<"FSE_0", 0, "Frame sync asserts with the first bit of the frame.">,
        Enum<"FSE_1", 1, "Frame sync asserts one bit before the first bit of the frame.">,
      ]>,
      Field<"MF", 4, 1, ReadWrite, "MSB First", [
        Enum<"MF_0", 0, "LSB is transmitted first.">,
        Enum<"MF_1", 1, "MSB is transmitted first.">,
      ]>,
      Field<"CHMOD", 5, 1, ReadWrite, "Channel Mode", [
        Enum<"CHMOD_0", 0, "TDM mode, transmit data pins are tri-stated when slots are masked or channels are disabled.">,
        Enum<"CHMOD_1", 1, "Output mode, transmit data pins are never tri-stated and will output zero when slots are masked or channels are disabled.">,
      ]>,
      Field<"SYWD", 8, 5, ReadWrite, "Sync Width">,
      Field<"FRSZ", 16, 5, ReadWrite, "Frame size">,
      Field<"FPACK", 24, 2, ReadWrite, "FIFO Packing Mode", [
        Enum<"FPACK_0", 0, "FIFO packing is disabled">,
        Enum<"FPACK_2", 2, "8-bit FIFO packing is enabled">,
        Enum<"FPACK_3", 3, "16-bit FIFO packing is enabled">,
      ]>,
      Field<"FCOMB", 26, 2, ReadWrite, "FIFO Combine Mode", [
        Enum<"FCOMB_0", 0, "FIFO combine mode disabled.">,
        Enum<"FCOMB_1", 1, "FIFO combine mode enabled on FIFO reads (from transmit shift registers).">,
        Enum<"FCOMB_2", 2, "FIFO combine mode enabled on FIFO writes (by software).">,
        Enum<"FCOMB_3", 3, "FIFO combine mode enabled on FIFO reads (from transmit shift registers) and writes (by software).">,
      ]>,
      Field<"FCONT", 28, 1, ReadWrite, "FIFO Continue on Error", [
        Enum<"FCONT_0", 0, "On FIFO error, the SAI will continue from the start of the next frame after the FIFO error flag has been cleared.">,
        Enum<"FCONT_1", 1, "On FIFO error, the SAI will continue from the same word that caused the FIFO error to set after the FIFO warning flag has been cleared.">,
      ]>,
    ], "SAI Transmit Configuration 4 Register">,
    Register<"TCR5", 0x1c, 32, [
      Field<"FBT", 8, 5, ReadWrite, "First Bit Shifted">,
      Field<"W0W", 16, 5, ReadWrite, "Word 0 Width">,
      Field<"WNW", 24, 5, ReadWrite, "Word N Width">,
    ], "SAI Transmit Configuration 5 Register">,
    RepeatingRegister<"TDR", 4, 0x20, 32, [
      Field<"TDR", 0, 32, ReadWrite, "Transmit Data Register">,
    ], "SAI Transmit Data Register">,
    RepeatingRegister<"TFR", 4, 0x40, 32, [
      Field<"RFP", 0, 6, Read, "Read FIFO Pointer">,
      Field<"WFP", 16, 6, Read, "Write FIFO Pointer">,
      Field<"WCP", 31, 1, Read, "Write Channel Pointer", [
        Enum<"WCP_0", 0, "No effect.">,
        Enum<"WCP_1", 1, "FIFO combine is enabled for FIFO writes and this FIFO will be written on the next FIFO write.">,
      ]>,
    ], "SAI Transmit FIFO Register">,
    Register<"TMR", 0x60, 32, [
      Field<"TWM", 0, 32, ReadWrite, "Transmit Word Mask", [
        Enum<"TWM_0", 0, "Word N is enabled.">,
        Enum<"TWM_1", 1, "Word N is masked. The transmit data pins are tri-stated or drive zero when masked.">,
      ]>,
    ], "SAI Transmit Mask Register">,
    Register<"RCSR", 0x88, 32, [
      Field<"FRDE", 0, 1, ReadWrite, "FIFO Request DMA Enable", [
        Enum<"FRDE_0", 0, "Disables the DMA request.">,
        Enum<"FRDE_1", 1, "Enables the DMA request.">,
      ]>,
      Field<"FWDE", 1, 1, ReadWrite, "FIFO Warning DMA Enable", [
        Enum<"FWDE_0", 0, "Disables the DMA request.">,
        Enum<"FWDE_1", 1, "Enables the DMA request.">,
      ]>,
      Field<"FRIE", 8, 1, ReadWrite, "FIFO Request Interrupt Enable", [
        Enum<"FRIE_0", 0, "Disables the interrupt.">,
        Enum<"FRIE_1", 1, "Enables the interrupt.">,
      ]>,
      Field<"FWIE", 9, 1, ReadWrite, "FIFO Warning Interrupt Enable", [
        Enum<"FWIE_0", 0, "Disables the interrupt.">,
        Enum<"FWIE_1", 1, "Enables the interrupt.">,
      ]>,
      Field<"FEIE", 10, 1, ReadWrite, "FIFO Error Interrupt Enable", [
        Enum<"FEIE_0", 0, "Disables the interrupt.">,
        Enum<"FEIE_1", 1, "Enables the interrupt.">,
      ]>,
      Field<"SEIE", 11, 1, ReadWrite, "Sync Error Interrupt Enable", [
        Enum<"SEIE_0", 0, "Disables interrupt.">,
        Enum<"SEIE_1", 1, "Enables interrupt.">,
      ]>,
      Field<"WSIE", 12, 1, ReadWrite, "Word Start Interrupt Enable", [
        Enum<"WSIE_0", 0, "Disables interrupt.">,
        Enum<"WSIE_1", 1, "Enables interrupt.">,
      ]>,
      Field<"FRF", 16, 1, Read, "FIFO Request Flag", [
        Enum<"FRF_0", 0, "Receive FIFO watermark not reached.">,
        Enum<"FRF_1", 1, "Receive FIFO watermark has been reached.">,
      ]>,
      Field<"FWF", 17, 1, Read, "FIFO Warning Flag", [
        Enum<"FWF_0", 0, "No enabled receive FIFO is full.">,
        Enum<"FWF_1", 1, "Enabled receive FIFO is full.">,
      ]>,
      Field<"FEF", 18, 1, ReadWriteOneToClear, "FIFO Error Flag", [
        Enum<"FEF_0", 0, "Receive overflow not detected.">,
        Enum<"FEF_1", 1, "Receive overflow detected.">,
      ]>,
      Field<"SEF", 19, 1, ReadWriteOneToClear, "Sync Error Flag", [
        Enum<"SEF_0", 0, "Sync error not detected.">,
        Enum<"SEF_1", 1, "Frame sync error detected.">,
      ]>,
      Field<"WSF", 20, 1, ReadWriteOneToClear, "Word Start Flag", [
        Enum<"WSF_0", 0, "Start of word not detected.">,
        Enum<"WSF_1", 1, "Start of word detected.">,
      ]>,
      Field<"SR", 24, 1, ReadWrite, "Software Reset", [
        Enum<"SR_0", 0, "No effect.">,
        Enum<"SR_1", 1, "Software reset.">,
      ]>,
      Field<"FR", 25, 1, ReadWrite, "FIFO Reset", [
        Enum<"FR_0", 0, "No effect.">,
        Enum<"FR_1", 1, "FIFO reset.">,
      ]>,
      Field<"BCE", 28, 1, ReadWrite, "Bit Clock Enable", [
        Enum<"BCE_0", 0, "Receive bit clock is disabled.">,
        Enum<"BCE_1", 1, "Receive bit clock is enabled.">,
      ]>,
      Field<"DBGE", 29, 1, ReadWrite, "Debug Enable", [
        Enum<"DBGE_0", 0, "Receiver is disabled in Debug mode, after completing the current frame.">,
        Enum<"DBGE_1", 1, "Receiver is enabled in Debug mode.">,
      ]>,
      Field<"STOPE", 30, 1, ReadWrite, "Stop Enable", [
        Enum<"STOPE_0", 0, "Receiver disabled in Stop mode.">,
        Enum<"STOPE_1", 1, "Receiver enabled in Stop mode.">,
      ]>,
      Field<"RE", 31, 1, ReadWrite, "Receiver Enable", [
        Enum<"RE_0", 0, "Receiver is disabled.">,
        Enum<"RE_1", 1, "Receiver is enabled, or receiver has been disabled and has not yet reached end of frame.">,
      ]>,
    ], "SAI Receive Control Register">,
    Register<"RCR1", 0x8c, 32, [
      Field<"RFW", 0, 5, ReadWrite, "Receive FIFO Watermark">,
    ], "SAI Receive Configuration 1 Register">,
    Register<"RCR2", 0x90, 32, [
      Field<"DIV", 0, 8, ReadWrite, "Bit Clock Divide">,
      Field<"BCD", 24, 1, ReadWrite, "Bit Clock Direction", [
        Enum<"BCD_0", 0, "Bit clock is generated externally in Slave mode.">,
        Enum<"BCD_1", 1, "Bit clock is generated internally in Master mode.">,
      ]>,
      Field<"BCP", 25, 1, ReadWrite, "Bit Clock Polarity", [
        Enum<"BCP_0", 0, "Bit Clock is active high with drive outputs on rising edge and sample inputs on falling edge.">,
        Enum<"BCP_1", 1, "Bit Clock is active low with drive outputs on falling edge and sample inputs on rising edge.">,
      ]>,
      Field<"MSEL", 26, 2, ReadWrite, "MCLK Select", [
        Enum<"MSEL_0", 0, "Bus Clock selected.">,
        Enum<"MSEL_1", 1, "Master Clock (MCLK) 1 option selected.">,
        Enum<"MSEL_2", 2, "Master Clock (MCLK) 2 option selected.">,
        Enum<"MSEL_3", 3, "Master Clock (MCLK) 3 option selected.">,
      ]>,
      Field<"BCI", 28, 1, ReadWrite, "Bit Clock Input", [
        Enum<"BCI_0", 0, "No effect.">,
        Enum<"BCI_1", 1, "Internal logic is clocked as if bit clock was externally generated.">,
      ]>,
      Field<"BCS", 29, 1, ReadWrite, "Bit Clock Swap", [
        Enum<"BCS_0", 0, "Use the normal bit clock source.">,
        Enum<"BCS_1", 1, "Swap the bit clock source.">,
      ]>,
      Field<"SYNC", 30, 2, ReadWrite, "Synchronous Mode", [
        Enum<"SYNC_0", 0, "Asynchronous mode.">,
        Enum<"SYNC_1", 1, "Synchronous with transmitter.">,
      ]>,
    ], "SAI Receive Configuration 2 Register">,
    Register<"RCR3", 0x94, 32, [
      Field<"WDFL", 0, 5, ReadWrite, "Word Flag Configuration">,
      Field<"RCE", 16, 4, ReadWrite, "Receive Channel Enable">,
      Field<"CFR", 24, 4, ReadWrite, "Channel FIFO Reset">,
    ], "SAI Receive Configuration 3 Register">,
    Register<"RCR4", 0x98, 32, [
      Field<"FSD", 0, 1, ReadWrite, "Frame Sync Direction", [
        Enum<"FSD_0", 0, "Frame Sync is generated externally in Slave mode.">,
        Enum<"FSD_1", 1, "Frame Sync is generated internally in Master mode.">,
      ]>,
      Field<"FSP", 1, 1, ReadWrite, "Frame Sync Polarity", [
        Enum<"FSP_0", 0, "Frame sync is active high.">,
        Enum<"FSP_1", 1, "Frame sync is active low.">,
      ]>,
      Field<"ONDEM", 2, 1, ReadWrite, "On Demand Mode", [
        Enum<"ONDEM_0", 0, "Internal frame sync is generated continuously.">,
        Enum<"ONDEM_1", 1, "Internal frame sync is generated when the FIFO warning flag is clear.">,
      ]>,
      Field<"FSE", 3, 1, ReadWrite, "Frame Sync Early", [
        Enum<"FSE_0", 0, "Frame sync asserts with the first bit of the frame.">,
        Enum<"FSE_1", 1, "Frame sync asserts one bit before the first bit of the frame.">,
      ]>,
      Field<"MF", 4, 1, ReadWrite, "MSB First", [
        Enum<"MF_0", 0, "LSB is received first.">,
        Enum<"MF_1", 1, "MSB is received first.">,
      ]>,
      Field<"SYWD", 8, 5, ReadWrite, "Sync Width">,
      Field<"FRSZ", 16, 5, ReadWrite, "Frame Size">,
      Field<"FPACK", 24, 2, ReadWrite, "FIFO Packing Mode", [
        Enum<"FPACK_0", 0, "FIFO packing is disabled">,
        Enum<"FPACK_2", 2, "8-bit FIFO packing is enabled">,
        Enum<"FPACK_3", 3, "16-bit FIFO packing is enabled">,
      ]>,
      Field<"FCOMB", 26, 2, ReadWrite, "FIFO Combine Mode", [
        Enum<"FCOMB_0", 0, "FIFO combine mode disabled.">,
        Enum<"FCOMB_1", 1, "FIFO combine mode enabled on FIFO writes (from receive shift registers).">,
        Enum<"FCOMB_2", 2, "FIFO combine mode enabled on FIFO reads (by software).">,
        Enum<"FCOMB_3", 3, "FIFO combine mode enabled on FIFO writes (from receive shift registers) and reads (by software).">,
      ]>,
      Field<"FCONT", 28, 1, ReadWrite, "FIFO Continue on Error", [
        Enum<"FCONT_0", 0, "On FIFO error, the SAI will continue from the start of the next frame after the FIFO error flag has been cleared.">,
        Enum<"FCONT_1", 1, "On FIFO error, the SAI will continue from the same word that caused the FIFO error to set after the FIFO warning flag has been cleared.">,
      ]>,
    ], "SAI Receive Configuration 4 Register">,
    Register<"RCR5", 0x9c, 32, [
      Field<"FBT", 8, 5, ReadWrite, "First Bit Shifted">,
      Field<"W0W", 16, 5, ReadWrite, "Word 0 Width">,
      Field<"WNW", 24, 5, ReadWrite, "Word N Width">,
    ], "SAI Receive Configuration 5 Register">,
    RepeatingRegister<"RDR", 4, 0xa0, 32, [
      Field<"RDR", 0, 32, Read, "Receive Data Register">,
    ], "SAI Receive Data Register">,
    RepeatingRegister<"RFR", 4, 0xc0, 32, [
      Field<"RFP", 0, 6, Read, "Read FIFO Pointer">,
      Field<"RCP", 15, 1, Read, "Receive Channel Pointer", [
        Enum<"RCP_0", 0, "No effect.">,
        Enum<"RCP_1", 1, "FIFO combine is enabled for FIFO reads and this FIFO will be read on the next FIFO read.">,
      ]>,
      Field<"WFP", 16, 6, Read, "Write FIFO Pointer">,
    ], "SAI Receive FIFO Register">,
    Register<"RMR", 0xe0, 32, [
      Field<"RWM", 0, 32, ReadWrite, "Receive Word Mask", [
        Enum<"RWM_0", 0, "Word N is enabled.">,
        Enum<"RWM_1", 1, "Word N is masked.">,
      ]>,
    ], "SAI Receive Mask Register">,
  ];
}

class SAI1Instance<string Name, int Base> : PeripheralInstance<Name, Base, SAI1Peripheral>;
def SAI1 : SAI1Instance<"SAI1", 0x40384000>;
def SAI2 : SAI1Instance<"SAI2", 0x40388000>;
def SAI3 : SAI1Instance<"SAI3", 0x4038c000>;

#endif // _PERIPHERALS_SAI1_TD
