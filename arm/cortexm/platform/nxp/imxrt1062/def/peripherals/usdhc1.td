#ifndef _PERIPHERALS_USDHC1_TD
#define _PERIPHERALS_USDHC1_TD

include "base.td"

def USDHC1Peripheral : PeripheralType<"USDHC1", "uSDHC"> {
  let accessWidth = 32;
  let registers = [
    Register<"DS_ADDR", 0x0, 32, [
      Field<"DS_ADDR", 0, 32, ReadWrite, "DS_ADDR">,
    ], "DMA System Address">,
    Register<"BLK_ATT", 0x4, 32, [
      Field<"BLKSIZE", 0, 13, ReadWrite, "Block Size", [
        Enum<"BLKSIZE_0", 0, "No data transfer">,
        Enum<"BLKSIZE_1", 1, "1 Byte">,
        Enum<"BLKSIZE_2", 2, "2 Bytes">,
        Enum<"BLKSIZE_3", 3, "3 Bytes">,
        Enum<"BLKSIZE_4", 4, "4 Bytes">,
        Enum<"BLKSIZE_511", 511, "511 Bytes">,
        Enum<"BLKSIZE_512", 512, "512 Bytes">,
        Enum<"BLKSIZE_2048", 2048, "2048 Bytes">,
        Enum<"BLKSIZE_4096", 4096, "4096 Bytes">,
      ]>,
      Field<"BLKCNT", 16, 16, ReadWrite, "Block Count", [
        Enum<"BLKCNT_0", 0, "Stop Count">,
        Enum<"BLKCNT_1", 1, "1 block">,
        Enum<"BLKCNT_2", 2, "2 blocks">,
        Enum<"BLKCNT_65535", 65535, "65535 blocks">,
      ]>,
    ], "Block Attributes">,
    Register<"CMD_ARG", 0x8, 32, [
      Field<"CMDARG", 0, 32, ReadWrite, "Command Argument">,
    ], "Command Argument">,
    Register<"CMD_XFR_TYP", 0xc, 32, [
      Field<"RSPTYP", 16, 2, ReadWrite, "Response Type Select", [
        Enum<"RSPTYP_0", 0, "No Response">,
        Enum<"RSPTYP_1", 1, "Response Length 136">,
        Enum<"RSPTYP_2", 2, "Response Length 48">,
        Enum<"RSPTYP_3", 3, "Response Length 48, check Busy after response">,
      ]>,
      Field<"CCCEN", 19, 1, ReadWrite, "Command CRC Check Enable", [
        Enum<"CCCEN_0", 0, "Disable">,
        Enum<"CCCEN_1", 1, "Enable">,
      ]>,
      Field<"CICEN", 20, 1, ReadWrite, "Command Index Check Enable", [
        Enum<"CICEN_0", 0, "Disable">,
        Enum<"CICEN_1", 1, "Enable">,
      ]>,
      Field<"DPSEL", 21, 1, ReadWrite, "Data Present Select", [
        Enum<"DPSEL_0", 0, "No Data Present">,
        Enum<"DPSEL_1", 1, "Data Present">,
      ]>,
      Field<"CMDTYP", 22, 2, ReadWrite, "Command Type", [
        Enum<"CMDTYP_0", 0, "Normal Other commands">,
        Enum<"CMDTYP_1", 1, "Suspend CMD52 for writing Bus Suspend in CCCR">,
        Enum<"CMDTYP_2", 2, "Resume CMD52 for writing Function Select in CCCR">,
        Enum<"CMDTYP_3", 3, "Abort CMD12, CMD52 for writing I/O Abort in CCCR">,
      ]>,
      Field<"CMDINX", 24, 6, ReadWrite, "Command Index">,
    ], "Command Transfer Type">,
    Register<"CMD_RSP0", 0x10, 32, [
      Field<"CMDRSP0", 0, 32, Read, "Command Response 0">,
    ], "Command Response0">,
    Register<"CMD_RSP1", 0x14, 32, [
      Field<"CMDRSP1", 0, 32, Read, "Command Response 1">,
    ], "Command Response1">,
    Register<"CMD_RSP2", 0x18, 32, [
      Field<"CMDRSP2", 0, 32, Read, "Command Response 2">,
    ], "Command Response2">,
    Register<"CMD_RSP3", 0x1c, 32, [
      Field<"CMDRSP3", 0, 32, Read, "Command Response 3">,
    ], "Command Response3">,
    Register<"DATA_BUFF_ACC_PORT", 0x20, 32, [
      Field<"DATCONT", 0, 32, ReadWrite, "Data Content">,
    ], "Data Buffer Access Port">,
    Register<"PRES_STATE", 0x24, 32, [
      Field<"CIHB", 0, 1, Read, "Command Inhibit (CMD)", [
        Enum<"CIHB_0", 0, "Can issue command using only CMD line">,
        Enum<"CIHB_1", 1, "Cannot issue command">,
      ]>,
      Field<"CDIHB", 1, 1, Read, "Command Inhibit (DATA)", [
        Enum<"CDIHB_0", 0, "Can issue command which uses the DATA line">,
        Enum<"CDIHB_1", 1, "Cannot issue command which uses the DATA line">,
      ]>,
      Field<"DLA", 2, 1, Read, "Data Line Active", [
        Enum<"DLA_0", 0, "DATA Line Inactive">,
        Enum<"DLA_1", 1, "DATA Line Active">,
      ]>,
      Field<"SDSTB", 3, 1, Read, "SD Clock Stable", [
        Enum<"SDSTB_0", 0, "Clock is changing frequency and not stable.">,
        Enum<"SDSTB_1", 1, "Clock is stable.">,
      ]>,
      Field<"IPGOFF", 4, 1, Read, "IPG_CLK Gated Off Internally", [
        Enum<"IPGOFF_0", 0, "IPG_CLK is active.">,
        Enum<"IPGOFF_1", 1, "IPG_CLK is gated off.">,
      ]>,
      Field<"HCKOFF", 5, 1, Read, "HCLK Gated Off Internally", [
        Enum<"HCKOFF_0", 0, "HCLK is active.">,
        Enum<"HCKOFF_1", 1, "HCLK is gated off.">,
      ]>,
      Field<"PEROFF", 6, 1, Read, "IPG_PERCLK Gated Off Internally", [
        Enum<"PEROFF_0", 0, "IPG_PERCLK is active.">,
        Enum<"PEROFF_1", 1, "IPG_PERCLK is gated off.">,
      ]>,
      Field<"SDOFF", 7, 1, Read, "SD Clock Gated Off Internally", [
        Enum<"SDOFF_0", 0, "SD Clock is active.">,
        Enum<"SDOFF_1", 1, "SD Clock is gated off.">,
      ]>,
      Field<"WTA", 8, 1, Read, "Write Transfer Active", [
        Enum<"WTA_0", 0, "No valid data">,
        Enum<"WTA_1", 1, "Transferring data">,
      ]>,
      Field<"RTA", 9, 1, Read, "Read Transfer Active", [
        Enum<"RTA_0", 0, "No valid data">,
        Enum<"RTA_1", 1, "Transferring data">,
      ]>,
      Field<"BWEN", 10, 1, Read, "Buffer Write Enable", [
        Enum<"BWEN_0", 0, "Write disable">,
        Enum<"BWEN_1", 1, "Write enable">,
      ]>,
      Field<"BREN", 11, 1, Read, "Buffer Read Enable", [
        Enum<"BREN_0", 0, "Read disable">,
        Enum<"BREN_1", 1, "Read enable">,
      ]>,
      Field<"RTR", 12, 1, Read, "Re-Tuning Request (only for SD3.0 SDR104 mode and EMMC HS200 mode)", [
        Enum<"RTR_0", 0, "Fixed or well tuned sampling clock">,
        Enum<"RTR_1", 1, "Sampling clock needs re-tuning">,
      ]>,
      Field<"TSCD", 15, 1, Read, "Tape Select Change Done", [
        Enum<"TSCD_0", 0, "Delay cell select change is not finished.">,
        Enum<"TSCD_1", 1, "Delay cell select change is finished.">,
      ]>,
      Field<"CINST", 16, 1, Read, "Card Inserted", [
        Enum<"CINST_0", 0, "Power on Reset or No Card">,
        Enum<"CINST_1", 1, "Card Inserted">,
      ]>,
      Field<"CDPL", 18, 1, Read, "Card Detect Pin Level", [
        Enum<"CDPL_0", 0, "No card present (CD_B = 1)">,
        Enum<"CDPL_1", 1, "Card present (CD_B = 0)">,
      ]>,
      Field<"WPSPL", 19, 1, Read, "Write Protect Switch Pin Level", [
        Enum<"WPSPL_0", 0, "Write protected (WP = 1)">,
        Enum<"WPSPL_1", 1, "Write enabled (WP = 0)">,
      ]>,
      Field<"CLSL", 23, 1, Read, "CMD Line Signal Level">,
      Field<"DLSL", 24, 8, Read, "DATA[7:0] Line Signal Level", [
        Enum<"DATA0", 0, "Data 0 line signal level">,
        Enum<"DATA1", 1, "Data 1 line signal level">,
        Enum<"DATA2", 2, "Data 2 line signal level">,
        Enum<"DATA3", 3, "Data 3 line signal level">,
        Enum<"DATA4", 4, "Data 4 line signal level">,
        Enum<"DATA5", 5, "Data 5 line signal level">,
        Enum<"DATA6", 6, "Data 6 line signal level">,
        Enum<"DATA7", 7, "Data 7 line signal level">,
      ]>,
    ], "Present State">,
    Register<"PROT_CTRL", 0x28, 32, [
      Field<"LCTL", 0, 1, ReadWrite, "LED Control", [
        Enum<"LCTL_0", 0, "LED off">,
        Enum<"LCTL_1", 1, "LED on">,
      ]>,
      Field<"DTW", 1, 2, ReadWrite, "Data Transfer Width", [
        Enum<"DTW_0", 0, "1-bit mode">,
        Enum<"DTW_1", 1, "4-bit mode">,
        Enum<"DTW_2", 2, "8-bit mode">,
      ]>,
      Field<"D3CD", 3, 1, ReadWrite, "DATA3 as Card Detection Pin", [
        Enum<"D3CD_0", 0, "DATA3 does not monitor Card Insertion">,
        Enum<"D3CD_1", 1, "DATA3 as Card Detection Pin">,
      ]>,
      Field<"EMODE", 4, 2, ReadWrite, "Endian Mode", [
        Enum<"EMODE_0", 0, "Big Endian Mode">,
        Enum<"EMODE_1", 1, "Half Word Big Endian Mode">,
        Enum<"EMODE_2", 2, "Little Endian Mode">,
      ]>,
      Field<"CDTL", 6, 1, ReadWrite, "Card Detect Test Level", [
        Enum<"CDTL_0", 0, "Card Detect Test Level is 0, no card inserted">,
        Enum<"CDTL_1", 1, "Card Detect Test Level is 1, card inserted">,
      ]>,
      Field<"CDSS", 7, 1, ReadWrite, "Card Detect Signal Selection", [
        Enum<"CDSS_0", 0, "Card Detection Level is selected (for normal purpose).">,
        Enum<"CDSS_1", 1, "Card Detection Test Level is selected (for test purpose).">,
      ]>,
      Field<"DMASEL", 8, 2, ReadWrite, "DMA Select", [
        Enum<"DMASEL_0", 0, "No DMA or Simple DMA is selected">,
        Enum<"DMASEL_1", 1, "ADMA1 is selected">,
        Enum<"DMASEL_2", 2, "ADMA2 is selected">,
      ]>,
      Field<"SABGREQ", 16, 1, ReadWrite, "Stop At Block Gap Request", [
        Enum<"SABGREQ_0", 0, "Transfer">,
        Enum<"SABGREQ_1", 1, "Stop">,
      ]>,
      Field<"CREQ", 17, 1, ReadWrite, "Continue Request", [
        Enum<"CREQ_0", 0, "No effect">,
        Enum<"CREQ_1", 1, "Restart">,
      ]>,
      Field<"RWCTL", 18, 1, ReadWrite, "Read Wait Control", [
        Enum<"RWCTL_0", 0, "Disable Read Wait Control, and stop SD Clock at block gap when SABGREQ bit is set">,
        Enum<"RWCTL_1", 1, "Enable Read Wait Control, and assert Read Wait without stopping SD Clock at block gap when SABGREQ bit is set">,
      ]>,
      Field<"IABG", 19, 1, ReadWrite, "Interrupt At Block Gap", [
        Enum<"IABG_0", 0, "Disabled">,
        Enum<"IABG_1", 1, "Enabled">,
      ]>,
      Field<"RD_DONE_NO_8CLK", 20, 1, ReadWrite, "RD_DONE_NO_8CLK">,
      Field<"WECINT", 24, 1, ReadWrite, "Wakeup Event Enable On Card Interrupt", [
        Enum<"WECINT_0", 0, "Disable">,
        Enum<"WECINT_1", 1, "Enable">,
      ]>,
      Field<"WECINS", 25, 1, ReadWrite, "Wakeup Event Enable On SD Card Insertion", [
        Enum<"WECINS_0", 0, "Disable">,
        Enum<"WECINS_1", 1, "Enable">,
      ]>,
      Field<"WECRM", 26, 1, ReadWrite, "Wakeup Event Enable On SD Card Removal", [
        Enum<"WECRM_0", 0, "Disable">,
        Enum<"WECRM_1", 1, "Enable">,
      ]>,
      Field<"BURST_LEN_EN", 27, 3, ReadWrite, "BURST length enable for INCR, INCR4 / INCR8 / INCR16, INCR4-WRAP / INCR8-WRAP / INCR16-WRAP">,
      Field<"NON_EXACT_BLK_RD", 30, 1, ReadWrite, "NON_EXACT_BLK_RD", [
        Enum<"NON_EXACT_BLK_RD_0", 0, "The block read is exact block read. Host driver doesn't need to issue abort command to terminate this multi-block read.">,
        Enum<"NON_EXACT_BLK_RD_1", 1, "The block read is non-exact block read. Host driver needs to issue abort command to terminate this multi-block read.">,
      ]>,
    ], "Protocol Control">,
    Register<"SYS_CTRL", 0x2c, 32, [
      Field<"DVS", 4, 4, ReadWrite, "Divisor", [
        Enum<"DVS_0", 0, "Divide-by-1">,
        Enum<"DVS_1", 1, "Divide-by-2">,
        Enum<"DVS_14", 14, "Divide-by-15">,
        Enum<"DVS_15", 15, "Divide-by-16">,
      ]>,
      Field<"SDCLKFS", 8, 8, ReadWrite, "SDCLK Frequency Select">,
      Field<"DTOCV", 16, 4, ReadWrite, "Data Timeout Counter Value", [
        Enum<"DTOCV_0", 0, "SDCLK x 2 14">,
        Enum<"DTOCV_1", 1, "SDCLK x 2 15">,
        Enum<"DTOCV_13", 13, "SDCLK x 2 27">,
        Enum<"DTOCV_14", 14, "SDCLK x 2 28">,
        Enum<"DTOCV_15", 15, "SDCLK x 2 29">,
      ]>,
      Field<"IPP_RST_N", 23, 1, ReadWrite, "IPP_RST_N">,
      Field<"RSTA", 24, 1, ReadWrite, "Software Reset For ALL", [
        Enum<"RSTA_0", 0, "No Reset">,
        Enum<"RSTA_1", 1, "Reset">,
      ]>,
      Field<"RSTC", 25, 1, ReadWrite, "Software Reset For CMD Line", [
        Enum<"RSTC_0", 0, "No Reset">,
        Enum<"RSTC_1", 1, "Reset">,
      ]>,
      Field<"RSTD", 26, 1, ReadWrite, "Software Reset For DATA Line", [
        Enum<"RSTD_0", 0, "No Reset">,
        Enum<"RSTD_1", 1, "Reset">,
      ]>,
      Field<"INITA", 27, 1, ReadWrite, "Initialization Active">,
      Field<"RSTT", 28, 1, ReadWrite, "Reset Tuning">,
    ], "System Control">,
    Register<"INT_STATUS", 0x30, 32, [
      Field<"CC", 0, 1, ReadWriteOneToClear, "Command Complete", [
        Enum<"CC_0", 0, "Command not complete">,
        Enum<"CC_1", 1, "Command complete">,
      ]>,
      Field<"TC", 1, 1, ReadWriteOneToClear, "Transfer Complete", [
        Enum<"TC_0", 0, "Transfer not complete">,
        Enum<"TC_1", 1, "Transfer complete">,
      ]>,
      Field<"BGE", 2, 1, ReadWriteOneToClear, "Block Gap Event", [
        Enum<"BGE_0", 0, "No block gap event">,
        Enum<"BGE_1", 1, "Transaction stopped at block gap">,
      ]>,
      Field<"DINT", 3, 1, ReadWriteOneToClear, "DMA Interrupt", [
        Enum<"DINT_0", 0, "No DMA Interrupt">,
        Enum<"DINT_1", 1, "DMA Interrupt is generated">,
      ]>,
      Field<"BWR", 4, 1, ReadWriteOneToClear, "Buffer Write Ready", [
        Enum<"BWR_0", 0, "Not ready to write buffer">,
        Enum<"BWR_1", 1, "Ready to write buffer:">,
      ]>,
      Field<"BRR", 5, 1, ReadWriteOneToClear, "Buffer Read Ready", [
        Enum<"BRR_0", 0, "Not ready to read buffer">,
        Enum<"BRR_1", 1, "Ready to read buffer">,
      ]>,
      Field<"CINS", 6, 1, ReadWriteOneToClear, "Card Insertion", [
        Enum<"CINS_0", 0, "Card state unstable or removed">,
        Enum<"CINS_1", 1, "Card inserted">,
      ]>,
      Field<"CRM", 7, 1, ReadWriteOneToClear, "Card Removal", [
        Enum<"CRM_0", 0, "Card state unstable or inserted">,
        Enum<"CRM_1", 1, "Card removed">,
      ]>,
      Field<"CINT", 8, 1, ReadWriteOneToClear, "Card Interrupt", [
        Enum<"CINT_0", 0, "No Card Interrupt">,
        Enum<"CINT_1", 1, "Generate Card Interrupt">,
      ]>,
      Field<"RTE", 12, 1, ReadWriteOneToClear, "Re-Tuning Event: (only for SD3.0 SDR104 mode and EMMC HS200 mode)", [
        Enum<"RTE_0", 0, "Re-Tuning is not required">,
        Enum<"RTE_1", 1, "Re-Tuning should be performed">,
      ]>,
      Field<"TP", 14, 1, ReadWriteOneToClear, "Tuning Pass:(only for SD3.0 SDR104 mode and EMMC HS200 mode)">,
      Field<"CTOE", 16, 1, ReadWriteOneToClear, "Command Timeout Error", [
        Enum<"CTOE_0", 0, "No Error">,
        Enum<"CTOE_1", 1, "Time out">,
      ]>,
      Field<"CCE", 17, 1, ReadWriteOneToClear, "Command CRC Error", [
        Enum<"CCE_0", 0, "No Error">,
        Enum<"CCE_1", 1, "CRC Error Generated.">,
      ]>,
      Field<"CEBE", 18, 1, ReadWriteOneToClear, "Command End Bit Error", [
        Enum<"CEBE_0", 0, "No Error">,
        Enum<"CEBE_1", 1, "End Bit Error Generated">,
      ]>,
      Field<"CIE", 19, 1, ReadWriteOneToClear, "Command Index Error", [
        Enum<"CIE_0", 0, "No Error">,
        Enum<"CIE_1", 1, "Error">,
      ]>,
      Field<"DTOE", 20, 1, ReadWriteOneToClear, "Data Timeout Error", [
        Enum<"DTOE_0", 0, "No Error">,
        Enum<"DTOE_1", 1, "Time out">,
      ]>,
      Field<"DCE", 21, 1, ReadWriteOneToClear, "Data CRC Error", [
        Enum<"DCE_0", 0, "No Error">,
        Enum<"DCE_1", 1, "Error">,
      ]>,
      Field<"DEBE", 22, 1, ReadWriteOneToClear, "Data End Bit Error", [
        Enum<"DEBE_0", 0, "No Error">,
        Enum<"DEBE_1", 1, "Error">,
      ]>,
      Field<"AC12E", 24, 1, ReadWriteOneToClear, "Auto CMD12 Error", [
        Enum<"AC12E_0", 0, "No Error">,
        Enum<"AC12E_1", 1, "Error">,
      ]>,
      Field<"TNE", 26, 1, ReadWriteOneToClear, "Tuning Error: (only for SD3.0 SDR104 mode and EMMC HS200 mode)">,
      Field<"DMAE", 28, 1, ReadWriteOneToClear, "DMA Error", [
        Enum<"DMAE_0", 0, "No Error">,
        Enum<"DMAE_1", 1, "Error">,
      ]>,
    ], "Interrupt Status">,
    Register<"INT_STATUS_EN", 0x34, 32, [
      Field<"CCSEN", 0, 1, ReadWrite, "Command Complete Status Enable", [
        Enum<"CCSEN_0", 0, "Masked">,
        Enum<"CCSEN_1", 1, "Enabled">,
      ]>,
      Field<"TCSEN", 1, 1, ReadWrite, "Transfer Complete Status Enable", [
        Enum<"TCSEN_0", 0, "Masked">,
        Enum<"TCSEN_1", 1, "Enabled">,
      ]>,
      Field<"BGESEN", 2, 1, ReadWrite, "Block Gap Event Status Enable", [
        Enum<"BGESEN_0", 0, "Masked">,
        Enum<"BGESEN_1", 1, "Enabled">,
      ]>,
      Field<"DINTSEN", 3, 1, ReadWrite, "DMA Interrupt Status Enable", [
        Enum<"DINTSEN_0", 0, "Masked">,
        Enum<"DINTSEN_1", 1, "Enabled">,
      ]>,
      Field<"BWRSEN", 4, 1, ReadWrite, "Buffer Write Ready Status Enable", [
        Enum<"BWRSEN_0", 0, "Masked">,
        Enum<"BWRSEN_1", 1, "Enabled">,
      ]>,
      Field<"BRRSEN", 5, 1, ReadWrite, "Buffer Read Ready Status Enable", [
        Enum<"BRRSEN_0", 0, "Masked">,
        Enum<"BRRSEN_1", 1, "Enabled">,
      ]>,
      Field<"CINSSEN", 6, 1, ReadWrite, "Card Insertion Status Enable", [
        Enum<"CINSSEN_0", 0, "Masked">,
        Enum<"CINSSEN_1", 1, "Enabled">,
      ]>,
      Field<"CRMSEN", 7, 1, ReadWrite, "Card Removal Status Enable", [
        Enum<"CRMSEN_0", 0, "Masked">,
        Enum<"CRMSEN_1", 1, "Enabled">,
      ]>,
      Field<"CINTSEN", 8, 1, ReadWrite, "Card Interrupt Status Enable", [
        Enum<"CINTSEN_0", 0, "Masked">,
        Enum<"CINTSEN_1", 1, "Enabled">,
      ]>,
      Field<"RTESEN", 12, 1, ReadWrite, "Re-Tuning Event Status Enable", [
        Enum<"RTESEN_0", 0, "Masked">,
        Enum<"RTESEN_1", 1, "Enabled">,
      ]>,
      Field<"TPSEN", 14, 1, ReadWrite, "Tuning Pass Status Enable", [
        Enum<"TPSEN_0", 0, "Masked">,
        Enum<"TPSEN_1", 1, "Enabled">,
      ]>,
      Field<"CTOESEN", 16, 1, ReadWrite, "Command Timeout Error Status Enable", [
        Enum<"CTOESEN_0", 0, "Masked">,
        Enum<"CTOESEN_1", 1, "Enabled">,
      ]>,
      Field<"CCESEN", 17, 1, ReadWrite, "Command CRC Error Status Enable", [
        Enum<"CCESEN_0", 0, "Masked">,
        Enum<"CCESEN_1", 1, "Enabled">,
      ]>,
      Field<"CEBESEN", 18, 1, ReadWrite, "Command End Bit Error Status Enable", [
        Enum<"CEBESEN_0", 0, "Masked">,
        Enum<"CEBESEN_1", 1, "Enabled">,
      ]>,
      Field<"CIESEN", 19, 1, ReadWrite, "Command Index Error Status Enable", [
        Enum<"CIESEN_0", 0, "Masked">,
        Enum<"CIESEN_1", 1, "Enabled">,
      ]>,
      Field<"DTOESEN", 20, 1, ReadWrite, "Data Timeout Error Status Enable", [
        Enum<"DTOESEN_0", 0, "Masked">,
        Enum<"DTOESEN_1", 1, "Enabled">,
      ]>,
      Field<"DCESEN", 21, 1, ReadWrite, "Data CRC Error Status Enable", [
        Enum<"DCESEN_0", 0, "Masked">,
        Enum<"DCESEN_1", 1, "Enabled">,
      ]>,
      Field<"DEBESEN", 22, 1, ReadWrite, "Data End Bit Error Status Enable", [
        Enum<"DEBESEN_0", 0, "Masked">,
        Enum<"DEBESEN_1", 1, "Enabled">,
      ]>,
      Field<"AC12ESEN", 24, 1, ReadWrite, "Auto CMD12 Error Status Enable", [
        Enum<"AC12ESEN_0", 0, "Masked">,
        Enum<"AC12ESEN_1", 1, "Enabled">,
      ]>,
      Field<"TNESEN", 26, 1, ReadWrite, "Tuning Error Status Enable", [
        Enum<"TNESEN_0", 0, "Masked">,
        Enum<"TNESEN_1", 1, "Enabled">,
      ]>,
      Field<"DMAESEN", 28, 1, ReadWrite, "DMA Error Status Enable", [
        Enum<"DMAESEN_0", 0, "Masked">,
        Enum<"DMAESEN_1", 1, "Enabled">,
      ]>,
    ], "Interrupt Status Enable">,
    Register<"INT_SIGNAL_EN", 0x38, 32, [
      Field<"CCIEN", 0, 1, ReadWrite, "Command Complete Interrupt Enable", [
        Enum<"CCIEN_0", 0, "Masked">,
        Enum<"CCIEN_1", 1, "Enabled">,
      ]>,
      Field<"TCIEN", 1, 1, ReadWrite, "Transfer Complete Interrupt Enable", [
        Enum<"TCIEN_0", 0, "Masked">,
        Enum<"TCIEN_1", 1, "Enabled">,
      ]>,
      Field<"BGEIEN", 2, 1, ReadWrite, "Block Gap Event Interrupt Enable", [
        Enum<"BGEIEN_0", 0, "Masked">,
        Enum<"BGEIEN_1", 1, "Enabled">,
      ]>,
      Field<"DINTIEN", 3, 1, ReadWrite, "DMA Interrupt Enable", [
        Enum<"DINTIEN_0", 0, "Masked">,
        Enum<"DINTIEN_1", 1, "Enabled">,
      ]>,
      Field<"BWRIEN", 4, 1, ReadWrite, "Buffer Write Ready Interrupt Enable", [
        Enum<"BWRIEN_0", 0, "Masked">,
        Enum<"BWRIEN_1", 1, "Enabled">,
      ]>,
      Field<"BRRIEN", 5, 1, ReadWrite, "Buffer Read Ready Interrupt Enable", [
        Enum<"BRRIEN_0", 0, "Masked">,
        Enum<"BRRIEN_1", 1, "Enabled">,
      ]>,
      Field<"CINSIEN", 6, 1, ReadWrite, "Card Insertion Interrupt Enable", [
        Enum<"CINSIEN_0", 0, "Masked">,
        Enum<"CINSIEN_1", 1, "Enabled">,
      ]>,
      Field<"CRMIEN", 7, 1, ReadWrite, "Card Removal Interrupt Enable", [
        Enum<"CRMIEN_0", 0, "Masked">,
        Enum<"CRMIEN_1", 1, "Enabled">,
      ]>,
      Field<"CINTIEN", 8, 1, ReadWrite, "Card Interrupt Interrupt Enable", [
        Enum<"CINTIEN_0", 0, "Masked">,
        Enum<"CINTIEN_1", 1, "Enabled">,
      ]>,
      Field<"RTEIEN", 12, 1, ReadWrite, "Re-Tuning Event Interrupt Enable", [
        Enum<"RTEIEN_0", 0, "Masked">,
        Enum<"RTEIEN_1", 1, "Enabled">,
      ]>,
      Field<"TPIEN", 14, 1, ReadWrite, "Tuning Pass Interrupt Enable", [
        Enum<"TPIEN_0", 0, "Masked">,
        Enum<"TPIEN_1", 1, "Enabled">,
      ]>,
      Field<"CTOEIEN", 16, 1, ReadWrite, "Command Timeout Error Interrupt Enable", [
        Enum<"CTOEIEN_0", 0, "Masked">,
        Enum<"CTOEIEN_1", 1, "Enabled">,
      ]>,
      Field<"CCEIEN", 17, 1, ReadWrite, "Command CRC Error Interrupt Enable", [
        Enum<"CCEIEN_0", 0, "Masked">,
        Enum<"CCEIEN_1", 1, "Enabled">,
      ]>,
      Field<"CEBEIEN", 18, 1, ReadWrite, "Command End Bit Error Interrupt Enable", [
        Enum<"CEBEIEN_0", 0, "Masked">,
        Enum<"CEBEIEN_1", 1, "Enabled">,
      ]>,
      Field<"CIEIEN", 19, 1, ReadWrite, "Command Index Error Interrupt Enable", [
        Enum<"CIEIEN_0", 0, "Masked">,
        Enum<"CIEIEN_1", 1, "Enabled">,
      ]>,
      Field<"DTOEIEN", 20, 1, ReadWrite, "Data Timeout Error Interrupt Enable", [
        Enum<"DTOEIEN_0", 0, "Masked">,
        Enum<"DTOEIEN_1", 1, "Enabled">,
      ]>,
      Field<"DCEIEN", 21, 1, ReadWrite, "Data CRC Error Interrupt Enable", [
        Enum<"DCEIEN_0", 0, "Masked">,
        Enum<"DCEIEN_1", 1, "Enabled">,
      ]>,
      Field<"DEBEIEN", 22, 1, ReadWrite, "Data End Bit Error Interrupt Enable", [
        Enum<"DEBEIEN_0", 0, "Masked">,
        Enum<"DEBEIEN_1", 1, "Enabled">,
      ]>,
      Field<"AC12EIEN", 24, 1, ReadWrite, "Auto CMD12 Error Interrupt Enable", [
        Enum<"AC12EIEN_0", 0, "Masked">,
        Enum<"AC12EIEN_1", 1, "Enabled">,
      ]>,
      Field<"TNEIEN", 26, 1, ReadWrite, "Tuning Error Interrupt Enable", [
        Enum<"TNEIEN_0", 0, "Masked">,
        Enum<"TNEIEN_1", 1, "Enabled">,
      ]>,
      Field<"DMAEIEN", 28, 1, ReadWrite, "DMA Error Interrupt Enable", [
        Enum<"DMAEIEN_0", 0, "Masked">,
        Enum<"DMAEIEN_1", 1, "Enable">,
      ]>,
    ], "Interrupt Signal Enable">,
    Register<"AUTOCMD12_ERR_STATUS", 0x3c, 32, [
      Field<"AC12NE", 0, 1, Read, "Auto CMD12 Not Executed", [
        Enum<"AC12NE_0", 0, "Executed">,
        Enum<"AC12NE_1", 1, "Not executed">,
      ]>,
      Field<"AC12TOE", 1, 1, Read, "Auto CMD12 / 23 Timeout Error", [
        Enum<"AC12TOE_0", 0, "No error">,
        Enum<"AC12TOE_1", 1, "Time out">,
      ]>,
      Field<"AC12EBE", 2, 1, Read, "Auto CMD12 / 23 End Bit Error", [
        Enum<"AC12EBE_0", 0, "No error">,
        Enum<"AC12EBE_1", 1, "End Bit Error Generated">,
      ]>,
      Field<"AC12CE", 3, 1, Read, "Auto CMD12 / 23 CRC Error", [
        Enum<"AC12CE_0", 0, "No CRC error">,
        Enum<"AC12CE_1", 1, "CRC Error Met in Auto CMD12/23 Response">,
      ]>,
      Field<"AC12IE", 4, 1, Read, "Auto CMD12 / 23 Index Error", [
        Enum<"AC12IE_0", 0, "No error">,
        Enum<"AC12IE_1", 1, "Error, the CMD index in response is not CMD12/23">,
      ]>,
      Field<"CNIBAC12E", 7, 1, Read, "Command Not Issued By Auto CMD12 Error", [
        Enum<"CNIBAC12E_0", 0, "No error">,
        Enum<"CNIBAC12E_1", 1, "Not Issued">,
      ]>,
      Field<"EXECUTE_TUNING", 22, 1, ReadWrite, "Execute Tuning">,
      Field<"SMP_CLK_SEL", 23, 1, ReadWrite, "Sample Clock Select", [
        Enum<"SMP_CLK_SEL_0", 0, "Fixed clock is used to sample data">,
        Enum<"SMP_CLK_SEL_1", 1, "Tuned clock is used to sample data">,
      ]>,
    ], "Auto CMD12 Error Status">,
    Register<"HOST_CTRL_CAP", 0x40, 32, [
      Field<"SDR50_SUPPORT", 0, 1, Read, "SDR50 support">,
      Field<"SDR104_SUPPORT", 1, 1, Read, "SDR104 support">,
      Field<"DDR50_SUPPORT", 2, 1, Read, "DDR50 support">,
      Field<"TIME_COUNT_RETUNING", 8, 4, ReadWrite, "Time Counter for Retuning">,
      Field<"USE_TUNING_SDR50", 13, 1, ReadWrite, "Use Tuning for SDR50", [
        Enum<"USE_TUNING_SDR50_0", 0, "SDR does not require tuning">,
        Enum<"USE_TUNING_SDR50_1", 1, "SDR50 requires tuning">,
      ]>,
      Field<"RETUNING_MODE", 14, 2, Read, "Retuning Mode", [
        Enum<"RETUNING_MODE_0", 0, "Mode 1">,
        Enum<"RETUNING_MODE_1", 1, "Mode 2">,
        Enum<"RETUNING_MODE_2", 2, "Mode 3">,
      ]>,
      Field<"MBL", 16, 3, Read, "Max Block Length", [
        Enum<"MBL_0", 0, "512 bytes">,
        Enum<"MBL_1", 1, "1024 bytes">,
        Enum<"MBL_2", 2, "2048 bytes">,
        Enum<"MBL_3", 3, "4096 bytes">,
      ]>,
      Field<"ADMAS", 20, 1, Read, "ADMA Support", [
        Enum<"ADMAS_0", 0, "Advanced DMA Not supported">,
        Enum<"ADMAS_1", 1, "Advanced DMA Supported">,
      ]>,
      Field<"HSS", 21, 1, Read, "High Speed Support", [
        Enum<"HSS_0", 0, "High Speed Not Supported">,
        Enum<"HSS_1", 1, "High Speed Supported">,
      ]>,
      Field<"DMAS", 22, 1, Read, "DMA Support", [
        Enum<"DMAS_0", 0, "DMA not supported">,
        Enum<"DMAS_1", 1, "DMA Supported">,
      ]>,
      Field<"SRS", 23, 1, Read, "Suspend / Resume Support", [
        Enum<"SRS_0", 0, "Not supported">,
        Enum<"SRS_1", 1, "Supported">,
      ]>,
      Field<"VS33", 24, 1, Read, "Voltage Support 3.3V", [
        Enum<"VS33_0", 0, "3.3V not supported">,
        Enum<"VS33_1", 1, "3.3V supported">,
      ]>,
      Field<"VS30", 25, 1, Read, "Voltage Support 3.0 V", [
        Enum<"VS30_0", 0, "3.0V not supported">,
        Enum<"VS30_1", 1, "3.0V supported">,
      ]>,
      Field<"VS18", 26, 1, Read, "Voltage Support 1.8 V", [
        Enum<"VS18_0", 0, "1.8V not supported">,
        Enum<"VS18_1", 1, "1.8V supported">,
      ]>,
    ], "Host Controller Capabilities">,
    Register<"WTMK_LVL", 0x44, 32, [
      Field<"RD_WML", 0, 8, ReadWrite, "Read Watermark Level">,
      Field<"RD_BRST_LEN", 8, 5, ReadWrite, "Read Burst Length Due to system restriction, the actual burst length may not exceed 16.">,
      Field<"WR_WML", 16, 8, ReadWrite, "Write Watermark Level">,
      Field<"WR_BRST_LEN", 24, 5, ReadWrite, "Write Burst Length Due to system restriction, the actual burst length may not exceed 16.">,
    ], "Watermark Level">,
    Register<"MIX_CTRL", 0x48, 32, [
      Field<"DMAEN", 0, 1, ReadWrite, "DMA Enable", [
        Enum<"DMAEN_0", 0, "Disable">,
        Enum<"DMAEN_1", 1, "Enable">,
      ]>,
      Field<"BCEN", 1, 1, ReadWrite, "Block Count Enable", [
        Enum<"BCEN_0", 0, "Disable">,
        Enum<"BCEN_1", 1, "Enable">,
      ]>,
      Field<"AC12EN", 2, 1, ReadWrite, "Auto CMD12 Enable", [
        Enum<"AC12EN_0", 0, "Disable">,
        Enum<"AC12EN_1", 1, "Enable">,
      ]>,
      Field<"DDR_EN", 3, 1, ReadWrite, "Dual Data Rate mode selection">,
      Field<"DTDSEL", 4, 1, ReadWrite, "Data Transfer Direction Select", [
        Enum<"DTDSEL_0", 0, "Write (Host to Card)">,
        Enum<"DTDSEL_1", 1, "Read (Card to Host)">,
      ]>,
      Field<"MSBSEL", 5, 1, ReadWrite, "Multi / Single Block Select", [
        Enum<"MSBSEL_0", 0, "Single Block">,
        Enum<"MSBSEL_1", 1, "Multiple Blocks">,
      ]>,
      Field<"NIBBLE_POS", 6, 1, ReadWrite, "NIBBLE_POS">,
      Field<"AC23EN", 7, 1, ReadWrite, "Auto CMD23 Enable">,
      Field<"EXE_TUNE", 22, 1, ReadWrite, "Execute Tuning: (Only used for SD3.0, SDR104 mode and EMMC HS200 mode)", [
        Enum<"EXE_TUNE_0", 0, "Not Tuned or Tuning Completed">,
        Enum<"EXE_TUNE_1", 1, "Execute Tuning">,
      ]>,
      Field<"SMP_CLK_SEL", 23, 1, ReadWrite, "SMP_CLK_SEL", [
        Enum<"SMP_CLK_SEL_0", 0, "Fixed clock is used to sample data / cmd">,
        Enum<"SMP_CLK_SEL_1", 1, "Tuned clock is used to sample data / cmd">,
      ]>,
      Field<"AUTO_TUNE_EN", 24, 1, ReadWrite, "Auto Tuning Enable (Only used for SD3.0, SDR104 mode and and EMMC HS200 mode)", [
        Enum<"AUTO_TUNE_EN_0", 0, "Disable auto tuning">,
        Enum<"AUTO_TUNE_EN_1", 1, "Enable auto tuning">,
      ]>,
      Field<"FBCLK_SEL", 25, 1, ReadWrite, "Feedback Clock Source Selection (Only used for SD3.0, SDR104 mode and EMMC HS200 mode)", [
        Enum<"FBCLK_SEL_0", 0, "Feedback clock comes from the loopback CLK">,
        Enum<"FBCLK_SEL_1", 1, "Feedback clock comes from the ipp_card_clk_out">,
      ]>,
    ], "Mixer Control">,
    Register<"FORCE_EVENT", 0x50, 32, [
      Field<"FEVTAC12NE", 0, 1, ReadWrite, "Force Event Auto Command 12 Not Executed">,
      Field<"FEVTAC12TOE", 1, 1, ReadWrite, "Force Event Auto Command 12 Time Out Error">,
      Field<"FEVTAC12CE", 2, 1, ReadWrite, "Force Event Auto Command 12 CRC Error">,
      Field<"FEVTAC12EBE", 3, 1, ReadWrite, "Force Event Auto Command 12 End Bit Error">,
      Field<"FEVTAC12IE", 4, 1, ReadWrite, "Force Event Auto Command 12 Index Error">,
      Field<"FEVTCNIBAC12E", 7, 1, ReadWrite, "Force Event Command Not Executed By Auto Command 12 Error">,
      Field<"FEVTCTOE", 16, 1, ReadWrite, "Force Event Command Time Out Error">,
      Field<"FEVTCCE", 17, 1, ReadWrite, "Force Event Command CRC Error">,
      Field<"FEVTCEBE", 18, 1, ReadWrite, "Force Event Command End Bit Error">,
      Field<"FEVTCIE", 19, 1, ReadWrite, "Force Event Command Index Error">,
      Field<"FEVTDTOE", 20, 1, ReadWrite, "Force Event Data Time Out Error">,
      Field<"FEVTDCE", 21, 1, ReadWrite, "Force Event Data CRC Error">,
      Field<"FEVTDEBE", 22, 1, ReadWrite, "Force Event Data End Bit Error">,
      Field<"FEVTAC12E", 24, 1, ReadWrite, "Force Event Auto Command 12 Error">,
      Field<"FEVTTNE", 26, 1, ReadWrite, "Force Tuning Error">,
      Field<"FEVTDMAE", 28, 1, ReadWrite, "Force Event DMA Error">,
      Field<"FEVTCINT", 31, 1, ReadWrite, "Force Event Card Interrupt">,
    ], "Force Event">,
    Register<"ADMA_ERR_STATUS", 0x54, 32, [
      Field<"ADMAES", 0, 2, Read, "ADMA Error State (when ADMA Error is occurred)">,
      Field<"ADMALME", 2, 1, Read, "ADMA Length Mismatch Error", [
        Enum<"ADMALME_0", 0, "No Error">,
        Enum<"ADMALME_1", 1, "Error">,
      ]>,
      Field<"ADMADCE", 3, 1, Read, "ADMA Descriptor Error", [
        Enum<"ADMADCE_0", 0, "No Error">,
        Enum<"ADMADCE_1", 1, "Error">,
      ]>,
    ], "ADMA Error Status Register">,
    Register<"ADMA_SYS_ADDR", 0x58, 32, [
      Field<"ADS_ADDR", 2, 30, ReadWrite, "ADMA System Address">,
    ], "ADMA System Address">,
    Register<"DLL_CTRL", 0x60, 32, [
      Field<"DLL_CTRL_ENABLE", 0, 1, ReadWrite, "DLL_CTRL_ENABLE">,
      Field<"DLL_CTRL_RESET", 1, 1, ReadWrite, "DLL_CTRL_RESET">,
      Field<"DLL_CTRL_SLV_FORCE_UPD", 2, 1, ReadWrite, "DLL_CTRL_SLV_FORCE_UPD">,
      Field<"DLL_CTRL_SLV_DLY_TARGET0", 3, 4, ReadWrite, "DLL_CTRL_SLV_DLY_TARGET0">,
      Field<"DLL_CTRL_GATE_UPDATE", 7, 1, ReadWrite, "DLL_CTRL_GATE_UPDATE">,
      Field<"DLL_CTRL_SLV_OVERRIDE", 8, 1, ReadWrite, "DLL_CTRL_SLV_OVERRIDE">,
      Field<"DLL_CTRL_SLV_OVERRIDE_VAL", 9, 7, ReadWrite, "DLL_CTRL_SLV_OVERRIDE_VAL">,
      Field<"DLL_CTRL_SLV_DLY_TARGET1", 16, 3, ReadWrite, "DLL_CTRL_SLV_DLY_TARGET1">,
      Field<"DLL_CTRL_SLV_UPDATE_INT", 20, 8, ReadWrite, "DLL_CTRL_SLV_UPDATE_INT">,
      Field<"DLL_CTRL_REF_UPDATE_INT", 28, 4, ReadWrite, "DLL_CTRL_REF_UPDATE_INT">,
    ], "DLL (Delay Line) Control">,
    Register<"DLL_STATUS", 0x64, 32, [
      Field<"DLL_STS_SLV_LOCK", 0, 1, Read, "DLL_STS_SLV_LOCK">,
      Field<"DLL_STS_REF_LOCK", 1, 1, Read, "DLL_STS_REF_LOCK">,
      Field<"DLL_STS_SLV_SEL", 2, 7, Read, "DLL_STS_SLV_SEL">,
      Field<"DLL_STS_REF_SEL", 9, 7, Read, "DLL_STS_REF_SEL">,
    ], "DLL Status">,
    Register<"CLK_TUNE_CTRL_STATUS", 0x68, 32, [
      Field<"DLY_CELL_SET_POST", 0, 4, ReadWrite, "DLY_CELL_SET_POST">,
      Field<"DLY_CELL_SET_OUT", 4, 4, ReadWrite, "DLY_CELL_SET_OUT">,
      Field<"DLY_CELL_SET_PRE", 8, 7, ReadWrite, "DLY_CELL_SET_PRE">,
      Field<"NXT_ERR", 15, 1, Read, "NXT_ERR">,
      Field<"TAP_SEL_POST", 16, 4, Read, "TAP_SEL_POST">,
      Field<"TAP_SEL_OUT", 20, 4, Read, "TAP_SEL_OUT">,
      Field<"TAP_SEL_PRE", 24, 7, Read, "TAP_SEL_PRE">,
      Field<"PRE_ERR", 31, 1, Read, "PRE_ERR">,
    ], "CLK Tuning Control and Status">,
    Register<"VEND_SPEC", 0xc0, 32, [
      Field<"VSELECT", 1, 1, ReadWrite, "Voltage Selection", [
        Enum<"VSELECT_0", 0, "Change the voltage to high voltage range, around 3.0 V">,
        Enum<"VSELECT_1", 1, "Change the voltage to low voltage range, around 1.8 V">,
      ]>,
      Field<"CONFLICT_CHK_EN", 2, 1, ReadWrite, "Conflict check enable.", [
        Enum<"CONFLICT_CHK_EN_0", 0, "Conflict check disable">,
        Enum<"CONFLICT_CHK_EN_1", 1, "Conflict check enable">,
      ]>,
      Field<"AC12_WR_CHKBUSY_EN", 3, 1, ReadWrite, "AC12_WR_CHKBUSY_EN", [
        Enum<"AC12_WR_CHKBUSY_EN_0", 0, "Do not check busy after auto CMD12 for write data packet">,
        Enum<"AC12_WR_CHKBUSY_EN_1", 1, "Check busy after auto CMD12 for write data packet">,
      ]>,
      Field<"FRC_SDCLK_ON", 8, 1, ReadWrite, "FRC_SDCLK_ON", [
        Enum<"FRC_SDCLK_ON_0", 0, "CLK active or inactive is fully controlled by the hardware.">,
        Enum<"FRC_SDCLK_ON_1", 1, "Force CLK active.">,
      ]>,
      Field<"CRC_CHK_DIS", 15, 1, ReadWrite, "CRC Check Disable", [
        Enum<"CRC_CHK_DIS_0", 0, "Check CRC16 for every read data packet and check CRC bits for every write data packet">,
        Enum<"CRC_CHK_DIS_1", 1, "Ignore CRC16 check for every read data packet and ignore CRC bits check for every write data packet">,
      ]>,
      Field<"CMD_BYTE_EN", 31, 1, ReadWrite, "CMD_BYTE_EN", [
        Enum<"CMD_BYTE_EN_0", 0, "Disable">,
        Enum<"CMD_BYTE_EN_1", 1, "Enable">,
      ]>,
    ], "Vendor Specific Register">,
    Register<"MMC_BOOT", 0xc4, 32, [
      Field<"DTOCV_ACK", 0, 4, ReadWrite, "DTOCV_ACK", [
        Enum<"DTOCV_ACK_0", 0, "SDCLK x 2^14">,
        Enum<"DTOCV_ACK_1", 1, "SDCLK x 2^15">,
        Enum<"DTOCV_ACK_2", 2, "SDCLK x 2^16">,
        Enum<"DTOCV_ACK_3", 3, "SDCLK x 2^17">,
        Enum<"DTOCV_ACK_4", 4, "SDCLK x 2^18">,
        Enum<"DTOCV_ACK_5", 5, "SDCLK x 2^19">,
        Enum<"DTOCV_ACK_6", 6, "SDCLK x 2^20">,
        Enum<"DTOCV_ACK_7", 7, "SDCLK x 2^21">,
        Enum<"DTOCV_ACK_14", 14, "SDCLK x 2^28">,
        Enum<"DTOCV_ACK_15", 15, "SDCLK x 2^29">,
      ]>,
      Field<"BOOT_ACK", 4, 1, ReadWrite, "BOOT_ACK", [
        Enum<"BOOT_ACK_0", 0, "No ack">,
        Enum<"BOOT_ACK_1", 1, "Ack">,
      ]>,
      Field<"BOOT_MODE", 5, 1, ReadWrite, "BOOT_MODE", [
        Enum<"BOOT_MODE_0", 0, "Normal boot">,
        Enum<"BOOT_MODE_1", 1, "Alternative boot">,
      ]>,
      Field<"BOOT_EN", 6, 1, ReadWrite, "BOOT_EN", [
        Enum<"BOOT_EN_0", 0, "Fast boot disable">,
        Enum<"BOOT_EN_1", 1, "Fast boot enable">,
      ]>,
      Field<"AUTO_SABG_EN", 7, 1, ReadWrite, "AUTO_SABG_EN">,
      Field<"DISABLE_TIME_OUT", 8, 1, ReadWrite, "Disable Time Out", [
        Enum<"DISABLE_TIME_OUT_0", 0, "Enable time out">,
        Enum<"DISABLE_TIME_OUT_1", 1, "Disable time out">,
      ]>,
      Field<"BOOT_BLK_CNT", 16, 16, ReadWrite, "BOOT_BLK_CNT">,
    ], "MMC Boot Register">,
    Register<"VEND_SPEC2", 0xc8, 32, [
      Field<"CARD_INT_D3_TEST", 3, 1, ReadWrite, "Card Interrupt Detection Test", [
        Enum<"CARD_INT_D3_TEST_0", 0, "Check the card interrupt only when DATA3 is high.">,
        Enum<"CARD_INT_D3_TEST_1", 1, "Check the card interrupt by ignoring the status of DATA3.">,
      ]>,
      Field<"TUNING_8BIT_EN", 4, 1, ReadWrite, "TUNING_8bit_EN">,
      Field<"TUNING_1BIT_EN", 5, 1, ReadWrite, "TUNING_1bit_EN">,
      Field<"TUNING_CMD_EN", 6, 1, ReadWrite, "TUNING_CMD_EN", [
        Enum<"TUNING_CMD_EN_0", 0, "Auto tuning circuit does not check the CMD line.">,
        Enum<"TUNING_CMD_EN_1", 1, "Auto tuning circuit checks the CMD line.">,
      ]>,
      Field<"ACMD23_ARGU2_EN", 12, 1, ReadWrite, "Argument2 register enable for ACMD23", [
        Enum<"ACMD23_ARGU2_EN_0", 0, "Disable">,
        Enum<"ACMD23_ARGU2_EN_1", 1, "Argument2 register enable for ACMD23 sharing with SDMA system address register. Default is enable.">,
      ]>,
      Field<"PART_DLL_DEBUG", 13, 1, ReadWrite, "debug for part dll">,
      Field<"BUS_RST", 14, 1, ReadWrite, "BUS reset">,
    ], "Vendor Specific 2 Register">,
    Register<"TUNING_CTRL", 0xcc, 32, [
      Field<"TUNING_START_TAP", 0, 8, ReadWrite, "TUNING_START_TAP">,
      Field<"TUNING_COUNTER", 8, 8, ReadWrite, "TUNING_COUNTER">,
      Field<"TUNING_STEP", 16, 3, ReadWrite, "TUNING_STEP">,
      Field<"TUNING_WINDOW", 20, 3, ReadWrite, "TUNING_WINDOW">,
      Field<"STD_TUNING_EN", 24, 1, ReadWrite, "STD_TUNING_EN">,
    ], "Tuning Control Register">,
  ];
}

class USDHC1Instance<string Name, int Base> : PeripheralInstance<Name, Base, USDHC1Peripheral>;
def USDHC1 : USDHC1Instance<"USDHC1", 0x402c0000>;
def USDHC2 : USDHC1Instance<"USDHC2", 0x402c4000>;

#endif // _PERIPHERALS_USDHC1_TD
