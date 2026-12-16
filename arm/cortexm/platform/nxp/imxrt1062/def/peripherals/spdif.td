#ifndef _PERIPHERALS_SPDIF_TD
#define _PERIPHERALS_SPDIF_TD

include "base.td"

def SPDIFPeripheral : PeripheralType<"SPDIF", "SPDIF"> {
  let accessWidth = 32;
  let registers = [
    Register<"SCR", 0x0, 32, [
      Field<"USRC_SEL", 0, 2, ReadWrite, "no description available", [
        Enum<"USrc_Sel_0", 0, "No embedded U channel">,
        Enum<"USrc_Sel_1", 1, "U channel from SPDIF receive block (CD mode)">,
        Enum<"USrc_Sel_3", 3, "U channel from on chip transmitter">,
      ]>,
      Field<"TXSEL", 2, 3, ReadWrite, "no description available", [
        Enum<"TxSel_0", 0, "Off and output 0">,
        Enum<"TxSel_1", 1, "Feed-through SPDIFIN">,
        Enum<"TxSel_5", 5, "Tx Normal operation">,
      ]>,
      Field<"VALCTRL", 5, 1, ReadWrite, "no description available", [
        Enum<"ValCtrl_0", 0, "Outgoing Validity always set">,
        Enum<"ValCtrl_1", 1, "Outgoing Validity always clear">,
      ]>,
      Field<"DMA_TX_EN", 8, 1, ReadWrite, "DMA Transmit Request Enable (Tx FIFO empty)">,
      Field<"DMA_RX_EN", 9, 1, ReadWrite, "DMA Receive Request Enable (RX FIFO full)">,
      Field<"TXFIFO_CTRL", 10, 2, ReadWrite, "no description available", [
        Enum<"TxFIFO_Ctrl_0", 0, "Send out digital zero on SPDIF Tx">,
        Enum<"TxFIFO_Ctrl_1", 1, "Tx Normal operation">,
        Enum<"TxFIFO_Ctrl_2", 2, "Reset to 1 sample remaining">,
      ]>,
      Field<"SOFT_RESET", 12, 1, ReadWrite, "When write 1 to this bit, it will cause SPDIF software reset">,
      Field<"LOW_POWER", 13, 1, ReadWrite, "When write 1 to this bit, it will cause SPDIF enter low-power mode">,
      Field<"TXFIFOEMPTY_SEL", 15, 2, ReadWrite, "no description available", [
        Enum<"TxFIFOEmpty_Sel_0", 0, "Empty interrupt if 0 sample in Tx left and right FIFOs">,
        Enum<"TxFIFOEmpty_Sel_1", 1, "Empty interrupt if at most 4 sample in Tx left and right FIFOs">,
        Enum<"TxFIFOEmpty_Sel_2", 2, "Empty interrupt if at most 8 sample in Tx left and right FIFOs">,
        Enum<"TxFIFOEmpty_Sel_3", 3, "Empty interrupt if at most 12 sample in Tx left and right FIFOs">,
      ]>,
      Field<"TXAUTOSYNC", 17, 1, ReadWrite, "no description available", [
        Enum<"TxAutoSync_0", 0, "Tx FIFO auto sync off">,
        Enum<"TxAutoSync_1", 1, "Tx FIFO auto sync on">,
      ]>,
      Field<"RXAUTOSYNC", 18, 1, ReadWrite, "no description available", [
        Enum<"RxAutoSync_0", 0, "Rx FIFO auto sync off">,
        Enum<"RxAutoSync_1", 1, "RxFIFO auto sync on">,
      ]>,
      Field<"RXFIFOFULL_SEL", 19, 2, ReadWrite, "no description available", [
        Enum<"RxFIFOFull_Sel_0", 0, "Full interrupt if at least 1 sample in Rx left and right FIFOs">,
        Enum<"RxFIFOFull_Sel_1", 1, "Full interrupt if at least 4 sample in Rx left and right FIFOs">,
        Enum<"RxFIFOFull_Sel_2", 2, "Full interrupt if at least 8 sample in Rx left and right FIFOs">,
        Enum<"RxFIFOFull_Sel_3", 3, "Full interrupt if at least 16 sample in Rx left and right FIFO">,
      ]>,
      Field<"RXFIFO_RST", 21, 1, ReadWrite, "no description available", [
        Enum<"RxFIFO_Rst_0", 0, "Normal operation">,
        Enum<"RxFIFO_Rst_1", 1, "Reset register to 1 sample remaining">,
      ]>,
      Field<"RXFIFO_OFF_ON", 22, 1, ReadWrite, "no description available", [
        Enum<"RxFIFO_Off_On_0", 0, "SPDIF Rx FIFO is on">,
        Enum<"RxFIFO_Off_On_1", 1, "SPDIF Rx FIFO is off. Does not accept data from interface">,
      ]>,
      Field<"RXFIFO_CTRL", 23, 1, ReadWrite, "no description available", [
        Enum<"RxFIFO_Ctrl_0", 0, "Normal operation">,
        Enum<"RxFIFO_Ctrl_1", 1, "Always read zero from Rx data register">,
      ]>,
    ], "SPDIF Configuration Register">,
    Register<"SRCD", 0x4, 32, [
      Field<"USYNCMODE", 1, 1, ReadWrite, "no description available", [
        Enum<"USyncMode_0", 0, "Non-CD data">,
        Enum<"USyncMode_1", 1, "CD user channel subcode">,
      ]>,
    ], "CDText Control Register">,
    Register<"SRPC", 0x8, 32, [
      Field<"GAINSEL", 3, 3, ReadWrite, "Gain selection:", [
        Enum<"GainSel_0", 0, "24*(2**10)">,
        Enum<"GainSel_1", 1, "16*(2**10)">,
        Enum<"GainSel_2", 2, "12*(2**10)">,
        Enum<"GainSel_3", 3, "8*(2**10)">,
        Enum<"GainSel_4", 4, "6*(2**10)">,
        Enum<"GainSel_5", 5, "4*(2**10)">,
        Enum<"GainSel_6", 6, "3*(2**10)">,
      ]>,
      Field<"LOCK", 6, 1, Read, "LOCK bit to show that the internal DPLL is locked, read only">,
      Field<"CLKSRC_SEL", 7, 4, ReadWrite, "Clock source selection, all other settings not shown are reserved:", [
        Enum<"ClkSrc_Sel_0", 0, "if (DPLL Locked) SPDIF_RxClk else REF_CLK_32K (XTALOSC)">,
        Enum<"ClkSrc_Sel_1", 1, "if (DPLL Locked) SPDIF_RxClk else tx_clk (SPDIF0_CLK_ROOT)">,
        Enum<"ClkSrc_Sel_3", 3, "if (DPLL Locked) SPDIF_RxClk else SPDIF_EXT_CLK">,
        Enum<"ClkSrc_Sel_5", 5, "REF_CLK_32K (XTALOSC)">,
        Enum<"ClkSrc_Sel_6", 6, "tx_clk (SPDIF0_CLK_ROOT)">,
        Enum<"ClkSrc_Sel_8", 8, "SPDIF_EXT_CLK">,
      ]>,
    ], "PhaseConfig Register">,
    Register<"SIE", 0xc, 32, [
      Field<"RXFIFOFUL", 0, 1, ReadWrite, "SPDIF Rx FIFO full, can't be cleared with reg. IntClear. To clear it, read from Rx FIFO.">,
      Field<"TXEM", 1, 1, ReadWrite, "SPDIF Tx FIFO empty, can't be cleared with reg. IntClear. To clear it, write toTx FIFO.">,
      Field<"LOCKLOSS", 2, 1, ReadWrite, "SPDIF receiver loss of lock">,
      Field<"RXFIFORESYN", 3, 1, ReadWrite, "Rx FIFO resync">,
      Field<"RXFIFOUNOV", 4, 1, ReadWrite, "Rx FIFO underrun/overrun">,
      Field<"UQERR", 5, 1, ReadWrite, "U/Q Channel framing error">,
      Field<"UQSYNC", 6, 1, ReadWrite, "U/Q Channel sync found">,
      Field<"QRXOV", 7, 1, ReadWrite, "Q Channel receive register overrun">,
      Field<"QRXFUL", 8, 1, ReadWrite, "Q Channel receive register full, can't be cleared with reg">,
      Field<"URXOV", 9, 1, ReadWrite, "U Channel receive register overrun">,
      Field<"URXFUL", 10, 1, ReadWrite, "U Channel receive register full, can't be cleared with reg">,
      Field<"BITERR", 14, 1, ReadWrite, "SPDIF receiver found parity bit error">,
      Field<"SYMERR", 15, 1, ReadWrite, "SPDIF receiver found illegal symbol">,
      Field<"VALNOGOOD", 16, 1, ReadWrite, "SPDIF validity flag no good">,
      Field<"CNEW", 17, 1, ReadWrite, "SPDIF receive change in value of control channel">,
      Field<"TXRESYN", 18, 1, ReadWrite, "SPDIF Tx FIFO resync">,
      Field<"TXUNOV", 19, 1, ReadWrite, "SPDIF Tx FIFO under/overrun">,
      Field<"LOCK", 20, 1, ReadWrite, "SPDIF receiver's DPLL is locked">,
    ], "InterruptEn Register">,
    Register<"SIC", 0x10, 32, [
      Field<"LOCKLOSS", 2, 1, Write, "SPDIF receiver loss of lock">,
      Field<"RXFIFORESYN", 3, 1, Write, "Rx FIFO resync">,
      Field<"RXFIFOUNOV", 4, 1, Write, "Rx FIFO underrun/overrun">,
      Field<"UQERR", 5, 1, Write, "U/Q Channel framing error">,
      Field<"UQSYNC", 6, 1, Write, "U/Q Channel sync found">,
      Field<"QRXOV", 7, 1, Write, "Q Channel receive register overrun">,
      Field<"URXOV", 9, 1, Write, "U Channel receive register overrun">,
      Field<"BITERR", 14, 1, Write, "SPDIF receiver found parity bit error">,
      Field<"SYMERR", 15, 1, Write, "SPDIF receiver found illegal symbol">,
      Field<"VALNOGOOD", 16, 1, Write, "SPDIF validity flag no good">,
      Field<"CNEW", 17, 1, Write, "SPDIF receive change in value of control channel">,
      Field<"TXRESYN", 18, 1, Write, "SPDIF Tx FIFO resync">,
      Field<"TXUNOV", 19, 1, Write, "SPDIF Tx FIFO under/overrun">,
      Field<"LOCK", 20, 1, Write, "SPDIF receiver's DPLL is locked">,
    ], "InterruptClear Register">,
    Register<"SIS", 0x10, 32, [
      Field<"RXFIFOFUL", 0, 1, Read, "SPDIF Rx FIFO full, can't be cleared with reg. IntClear. To clear it, read from Rx FIFO.">,
      Field<"TXEM", 1, 1, Read, "SPDIF Tx FIFO empty, can't be cleared with reg. IntClear. To clear it, write toTx FIFO.">,
      Field<"LOCKLOSS", 2, 1, Read, "SPDIF receiver loss of lock">,
      Field<"RXFIFORESYN", 3, 1, Read, "Rx FIFO resync">,
      Field<"RXFIFOUNOV", 4, 1, Read, "Rx FIFO underrun/overrun">,
      Field<"UQERR", 5, 1, Read, "U/Q Channel framing error">,
      Field<"UQSYNC", 6, 1, Read, "U/Q Channel sync found">,
      Field<"QRXOV", 7, 1, Read, "Q Channel receive register overrun">,
      Field<"QRXFUL", 8, 1, Read, "Q Channel receive register full, can't be cleared with reg">,
      Field<"URXOV", 9, 1, Read, "U Channel receive register overrun">,
      Field<"URXFUL", 10, 1, Read, "U Channel receive register full, can't be cleared with reg">,
      Field<"BITERR", 14, 1, Read, "SPDIF receiver found parity bit error">,
      Field<"SYMERR", 15, 1, Read, "SPDIF receiver found illegal symbol">,
      Field<"VALNOGOOD", 16, 1, Read, "SPDIF validity flag no good">,
      Field<"CNEW", 17, 1, Read, "SPDIF receive change in value of control channel">,
      Field<"TXRESYN", 18, 1, Read, "SPDIF Tx FIFO resync">,
      Field<"TXUNOV", 19, 1, Read, "SPDIF Tx FIFO under/overrun">,
      Field<"LOCK", 20, 1, Read, "SPDIF receiver's DPLL is locked">,
    ], "InterruptStat Register">,
    Register<"SRL", 0x14, 32, [
      Field<"RXDATALEFT", 0, 24, Read, "Processor receive SPDIF data left">,
    ], "SPDIFRxLeft Register">,
    Register<"SRR", 0x18, 32, [
      Field<"RXDATARIGHT", 0, 24, Read, "Processor receive SPDIF data right">,
    ], "SPDIFRxRight Register">,
    Register<"SRCSH", 0x1c, 32, [
      Field<"RXCCHANNEL_H", 0, 24, Read, "SPDIF receive C channel register, contains first 24 bits of C channel without interpretation">,
    ], "SPDIFRxCChannel_h Register">,
    Register<"SRCSL", 0x20, 32, [
      Field<"RXCCHANNEL_L", 0, 24, Read, "SPDIF receive C channel register, contains next 24 bits of C channel without interpretation">,
    ], "SPDIFRxCChannel_l Register">,
    Register<"SRU", 0x24, 32, [
      Field<"RXUCHANNEL", 0, 24, Read, "SPDIF receive U channel register, contains next 3 U channel bytes">,
    ], "UchannelRx Register">,
    Register<"SRQ", 0x28, 32, [
      Field<"RXQCHANNEL", 0, 24, Read, "SPDIF receive Q channel register, contains next 3 Q channel bytes">,
    ], "QchannelRx Register">,
    Register<"STL", 0x2c, 32, [
      Field<"TXDATALEFT", 0, 24, Write, "SPDIF transmit left channel data. It is write-only, and always returns zeros when read">,
    ], "SPDIFTxLeft Register">,
    Register<"STR", 0x30, 32, [
      Field<"TXDATARIGHT", 0, 24, Write, "SPDIF transmit right channel data. It is write-only, and always returns zeros when read">,
    ], "SPDIFTxRight Register">,
    Register<"STCSCH", 0x34, 32, [
      Field<"TXCCHANNELCONS_H", 0, 24, ReadWrite, "SPDIF transmit Cons">,
    ], "SPDIFTxCChannelCons_h Register">,
    Register<"STCSCL", 0x38, 32, [
      Field<"TXCCHANNELCONS_L", 0, 24, ReadWrite, "SPDIF transmit Cons">,
    ], "SPDIFTxCChannelCons_l Register">,
    Register<"SRFM", 0x44, 32, [
      Field<"FREQMEAS", 0, 24, Read, "Frequency measurement data">,
    ], "FreqMeas Register">,
    Register<"STC", 0x50, 32, [
      Field<"TXCLK_DF", 0, 7, ReadWrite, "Divider factor (1-128)", [
        Enum<"TxClk_DF_0", 0, "divider factor is 1">,
        Enum<"TxClk_DF_1", 1, "divider factor is 2">,
        Enum<"TxClk_DF_127", 127, "divider factor is 128">,
      ]>,
      Field<"TX_ALL_CLK_EN", 7, 1, ReadWrite, "Spdif transfer clock enable. When data is going to be transfered, this bit should be set to1.", [
        Enum<"tx_all_clk_en_0", 0, "disable transfer clock.">,
        Enum<"tx_all_clk_en_1", 1, "enable transfer clock.">,
      ]>,
      Field<"TXCLK_SOURCE", 8, 3, ReadWrite, "no description available", [
        Enum<"TxClk_Source_0", 0, "XTALOSC input (XTALOSC clock)">,
        Enum<"TxClk_Source_1", 1, "tx_clk input (from SPDIF0_CLK_ROOT. See CCM.)">,
        Enum<"TxClk_Source_2", 2, "tx_clk1 (from SAI1)">,
        Enum<"TxClk_Source_3", 3, "tx_clk2 SPDIF_EXT_CLK, from pads">,
        Enum<"TxClk_Source_4", 4, "tx_clk3 (from SAI2)">,
        Enum<"TxClk_Source_5", 5, "ipg_clk input (frequency divided)">,
        Enum<"TxClk_Source_6", 6, "tx_clk4 (from SAI3)">,
      ]>,
      Field<"SYSCLK_DF", 11, 9, ReadWrite, "system clock divider factor, 2~512.", [
        Enum<"SYSCLK_DF_0", 0, "no clock signal">,
        Enum<"SYSCLK_DF_1", 1, "divider factor is 2">,
        Enum<"SYSCLK_DF_511", 511, "divider factor is 512">,
      ]>,
    ], "SPDIFTxClk Register">,
  ];
}

class SPDIFInstance<string Name, int Base> : PeripheralInstance<Name, Base, SPDIFPeripheral>;
def SPDIF : SPDIFInstance<"SPDIF", 0x40380000>;

#endif // _PERIPHERALS_SPDIF_TD
