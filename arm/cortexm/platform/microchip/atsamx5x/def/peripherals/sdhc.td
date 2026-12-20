#ifndef _PERIPHERALS_ATSAMX5X_SDHC_TD
#define _PERIPHERALS_ATSAMX5X_SDHC_TD

include "base.td"

def SDHCPeripheral : PeripheralType<"SDHC", "SD/MMC Host Controller"> {
  let registers = [
    Register<"SSAR", 0x0, 32, [
      Field<"DEFAULT_ADDR", 0, 32, ReadWrite, "SDMA System Address">,
      Field<"CMD23_ARG2", 0, 32, ReadWrite, "Argument 2">,
    ], "SDMA System Address / Argument 2">,
    Register<"BSR", 0x4, 16, [
      Field<"BLOCKSIZE", 0, 10, ReadWrite, "Transfer Block Size">,
      Field<"BOUNDARY", 12, 3, ReadWrite, "SDMA Buffer Boundary", [
        Enum<"V_4K", 0, "4k bytes">,
        Enum<"V_8K", 1, "8k bytes">,
        Enum<"V_16K", 2, "16k bytes">,
        Enum<"V_32K", 3, "32k bytes">,
        Enum<"V_64K", 4, "64k bytes">,
        Enum<"V_128K", 5, "128k bytes">,
        Enum<"V_256K", 6, "256k bytes">,
        Enum<"V_512K", 7, "512k bytes">,
      ]>,
    ], "Block Size">,
    Register<"BCR", 0x6, 16, [
      Field<"BCNT", 0, 16, ReadWrite, "Blocks Count for Current Transfer">,
    ], "Block Count">,
    Register<"ARG1R", 0x8, 32, [
      Field<"ARG", 0, 32, ReadWrite, "Argument 1">,
    ], "Argument 1">,
    Register<"TMR", 0xc, 16, [
      Field<"DMAEN", 0, 1, ReadWrite, "DMA Enable", [
        Enum<"DISABLE", 0, "No data transfer or Non DMA data transfer">,
        Enum<"ENABLE", 1, "DMA data transfer">,
      ]>,
      Field<"BCEN", 1, 1, ReadWrite, "Block Count Enable", [
        Enum<"DISABLE", 0, "Disable">,
        Enum<"ENABLE", 1, "Enable">,
      ]>,
      Field<"ACMDEN", 2, 2, ReadWrite, "Auto Command Enable", [
        Enum<"DISABLED", 0, "Auto Command Disabled">,
        Enum<"CMD12", 1, "Auto CMD12 Enable">,
        Enum<"CMD23", 2, "Auto CMD23 Enable">,
      ]>,
      Field<"DTDSEL", 4, 1, ReadWrite, "Data Transfer Direction Selection", [
        Enum<"WRITE", 0, "Write (Host to Card)">,
        Enum<"READ", 1, "Read (Card to Host)">,
      ]>,
      Field<"MSBSEL", 5, 1, ReadWrite, "Multi/Single Block Selection", [
        Enum<"SINGLE", 0, "Single Block">,
        Enum<"MULTIPLE", 1, "Multiple Block">,
      ]>,
    ], "Transfer Mode">,
    Register<"CR", 0xe, 16, [
      Field<"RESPTYP", 0, 2, ReadWrite, "Response Type", [
        Enum<"NONE", 0, "No response">,
        Enum<"V_136_BIT", 1, "136-bit response">,
        Enum<"V_48_BIT", 2, "48-bit response">,
        Enum<"V_48_BIT_BUSY", 3, "48-bit response check busy after response">,
      ]>,
      Field<"CMDCCEN", 3, 1, ReadWrite, "Command CRC Check Enable", [
        Enum<"DISABLE", 0, "Disable">,
        Enum<"ENABLE", 1, "Enable">,
      ]>,
      Field<"CMDICEN", 4, 1, ReadWrite, "Command Index Check Enable", [
        Enum<"DISABLE", 0, "Disable">,
        Enum<"ENABLE", 1, "Enable">,
      ]>,
      Field<"DPSEL", 5, 1, ReadWrite, "Data Present Select", [
        Enum<"NO_DATA", 0, "No Data Present">,
        Enum<"DATA", 1, "Data Present">,
      ]>,
      Field<"CMDTYP", 6, 2, ReadWrite, "Command Type", [
        Enum<"NORMAL", 0, "Other commands">,
        Enum<"SUSPEND", 1, "CMD52 for writing Bus Suspend in CCCR">,
        Enum<"RESUME", 2, "CMD52 for writing Function Select in CCCR">,
        Enum<"ABORT", 3, "CMD12, CMD52 for writing I/O Abort in CCCR">,
      ]>,
      Field<"CMDIDX", 8, 6, ReadWrite, "Command Index">,
    ], "Command">,
    RepeatingRegister<"RR", 4, 0x10, 32, [
      Field<"CMDRESP", 0, 32, ReadOnly, "Command Response">,
    ], "Response">,
    Register<"BDPR", 0x20, 32, [
      Field<"BUFDATA", 0, 32, ReadWrite, "Buffer Data">,
    ], "Buffer Data Port">,
    Register<"PSR", 0x24, 32, [
      Field<"CMDINHC", 0, 1, ReadOnly, "Command Inhibit (CMD)", [
        Enum<"CAN", 0, "Can issue command using only CMD line">,
        Enum<"CANNOT", 1, "Cannot issue command">,
      ]>,
      Field<"CMDINHD", 1, 1, ReadOnly, "Command Inhibit (DAT)", [
        Enum<"CAN", 0, "Can issue command which uses the DAT line">,
        Enum<"CANNOT", 1, "Cannot issue command which uses the DAT line">,
      ]>,
      Field<"DLACT", 2, 1, ReadOnly, "DAT Line Active", [
        Enum<"INACTIVE", 0, "DAT Line Inactive">,
        Enum<"ACTIVE", 1, "DAT Line Active">,
      ]>,
      Field<"RTREQ", 3, 1, ReadOnly, "Re-Tuning Request", [
        Enum<"OK", 0, "Fixed or well-tuned sampling clock">,
        Enum<"REQUIRED", 1, "Sampling clock needs re-tuning">,
      ]>,
      Field<"WTACT", 8, 1, ReadOnly, "Write Transfer Active", [
        Enum<"NO", 0, "No valid data">,
        Enum<"YES", 1, "Transferring data">,
      ]>,
      Field<"RTACT", 9, 1, ReadOnly, "Read Transfer Active", [
        Enum<"NO", 0, "No valid data">,
        Enum<"YES", 1, "Transferring data">,
      ]>,
      Field<"BUFWREN", 10, 1, ReadOnly, "Buffer Write Enable", [
        Enum<"DISABLE", 0, "Write disable">,
        Enum<"ENABLE", 1, "Write enable">,
      ]>,
      Field<"BUFRDEN", 11, 1, ReadOnly, "Buffer Read Enable", [
        Enum<"DISABLE", 0, "Read disable">,
        Enum<"ENABLE", 1, "Read enable">,
      ]>,
      Field<"CARDINS", 16, 1, ReadOnly, "Card Inserted", [
        Enum<"NO", 0, "Reset or Debouncing or No Card">,
        Enum<"YES", 1, "Card inserted">,
      ]>,
      Field<"CARDSS", 17, 1, ReadOnly, "Card State Stable", [
        Enum<"NO", 0, "Reset or Debouncing">,
        Enum<"YES", 1, "No Card or Insered">,
      ]>,
      Field<"CARDDPL", 18, 1, ReadOnly, "Card Detect Pin Level", [
        Enum<"NO", 0, "No card present (SDCD#=1)">,
        Enum<"YES", 1, "Card present (SDCD#=0)">,
      ]>,
      Field<"WRPPL", 19, 1, ReadOnly, "Write Protect Pin Level", [
        Enum<"PROTECTED", 0, "Write protected (SDWP#=0)">,
        Enum<"ENABLED", 1, "Write enabled (SDWP#=1)">,
      ]>,
      Field<"DATLL", 20, 4, ReadOnly, "DAT[3:0] Line Level">,
      Field<"CMDLL", 24, 1, ReadOnly, "CMD Line Level">,
    ], "Present State">,
    Register<"HC1R", 0x28, 8, [
      Field<"DEFAULT_LEDCTRL", 0, 1, ReadWrite, "LED Control", [
        Enum<"OFF", 0, "LED off">,
        Enum<"ON", 1, "LED on">,
      ]>,
      Field<"DW", 1, 1, ReadWrite, "Data Width", [
        Enum<"V_1BIT", 0, "1-bit mode">,
        Enum<"V_4BIT", 1, "4-bit mode">,
      ]>,
      Field<"HSEN", 2, 1, ReadWrite, "High Speed Enable", [
        Enum<"NORMAL", 0, "Normal Speed mode">,
        Enum<"HIGH", 1, "High Speed mode">,
      ]>,
      Field<"DMASEL", 3, 2, ReadWrite, "DMA Select", [
        Enum<"SDMA", 0, "SDMA is selected">,
        Enum<"V_32BIT", 2, "32-bit Address ADMA2 is selected">,
      ]>,
      Field<"DEFAULT_CARDDTL", 6, 1, ReadWrite, "Card Detect Test Level", [
        Enum<"NO", 0, "No Card">,
        Enum<"YES", 1, "Card Inserted">,
      ]>,
      Field<"DEFAULT_CARDDSEL", 7, 1, ReadWrite, "Card Detect Signal Selection", [
        Enum<"NORMAL", 0, "SDCD# is selected (for normal use)">,
        Enum<"TEST", 1, "The Card Select Test Level is selected (for test purpose)">,
      ]>,
    ], "Host Control 1">,
    Register<"PCR", 0x29, 8, [
      Field<"SDBPWR", 0, 1, ReadWrite, "SD Bus Power", [
        Enum<"OFF", 0, "Power off">,
        Enum<"ON", 1, "Power on">,
      ]>,
      Field<"SDBVSEL", 1, 3, ReadWrite, "SD Bus Voltage Select", [
        Enum<"V_1V8", 5, "1.8V (Typ.)">,
        Enum<"V_3V0", 6, "3.0V (Typ.)">,
        Enum<"V_3V3", 7, "3.3V (Typ.)">,
      ]>,
    ], "Power Control">,
    Register<"BGCR", 0x2a, 8, [
      Field<"STPBGR", 0, 1, ReadWrite, "Stop at Block Gap Request", [
        Enum<"TRANSFER", 0, "Transfer">,
        Enum<"STOP", 1, "Stop">,
      ]>,
      Field<"CONTR", 1, 1, ReadWrite, "Continue Request", [
        Enum<"GO_ON", 0, "Not affected">,
        Enum<"RESTART", 1, "Restart">,
      ]>,
      Field<"DEFAULT_RWCTRL", 2, 1, ReadWrite, "Read Wait Control", [
        Enum<"DISABLE", 0, "Disable Read Wait Control">,
        Enum<"ENABLE", 1, "Enable Read Wait Control">,
      ]>,
      Field<"DEFAULT_INTBG", 3, 1, ReadWrite, "Interrupt at Block Gap", [
        Enum<"DISABLED", 0, "Disabled">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
    ], "Block Gap Control">,
    Register<"WCR", 0x2b, 8, [
      Field<"WKENCINT", 0, 1, ReadWrite, "Wakeup Event Enable on Card Interrupt", [
        Enum<"DISABLE", 0, "Disable">,
        Enum<"ENABLE", 1, "Enable">,
      ]>,
      Field<"WKENCINS", 1, 1, ReadWrite, "Wakeup Event Enable on Card Insertion", [
        Enum<"DISABLE", 0, "Disable">,
        Enum<"ENABLE", 1, "Enable">,
      ]>,
      Field<"WKENCREM", 2, 1, ReadWrite, "Wakeup Event Enable on Card Removal", [
        Enum<"DISABLE", 0, "Disable">,
        Enum<"ENABLE", 1, "Enable">,
      ]>,
    ], "Wakeup Control">,
    Register<"CCR", 0x2c, 16, [
      Field<"INTCLKEN", 0, 1, ReadWrite, "Internal Clock Enable", [
        Enum<"OFF", 0, "Stop">,
        Enum<"ON", 1, "Oscillate">,
      ]>,
      Field<"INTCLKS", 1, 1, ReadWrite, "Internal Clock Stable", [
        Enum<"NOT_READY", 0, "Not Ready">,
        Enum<"READY", 1, "Ready">,
      ]>,
      Field<"SDCLKEN", 2, 1, ReadWrite, "SD Clock Enable", [
        Enum<"DISABLE", 0, "Disable">,
        Enum<"ENABLE", 1, "Enable">,
      ]>,
      Field<"CLKGSEL", 5, 1, ReadWrite, "Clock Generator Select", [
        Enum<"DIV", 0, "Divided Clock Mode">,
        Enum<"PROG", 1, "Programmable Clock Mode">,
      ]>,
      Field<"USDCLKFSEL", 6, 2, ReadWrite, "Upper Bits of SDCLK Frequency Select">,
      Field<"SDCLKFSEL", 8, 8, ReadWrite, "SDCLK Frequency Select">,
    ], "Clock Control">,
    Register<"TCR", 0x2e, 8, [
      Field<"DTCVAL", 0, 4, ReadWrite, "Data Timeout Counter Value">,
    ], "Timeout Control">,
    Register<"SRR", 0x2f, 8, [
      Field<"SWRSTALL", 0, 1, ReadWrite, "Software Reset For All", [
        Enum<"WORK", 0, "Work">,
        Enum<"RESET", 1, "Reset">,
      ]>,
      Field<"SWRSTCMD", 1, 1, ReadWrite, "Software Reset For CMD Line", [
        Enum<"WORK", 0, "Work">,
        Enum<"RESET", 1, "Reset">,
      ]>,
      Field<"SWRSTDAT", 2, 1, ReadWrite, "Software Reset For DAT Line", [
        Enum<"WORK", 0, "Work">,
        Enum<"RESET", 1, "Reset">,
      ]>,
    ], "Software Reset">,
    Register<"NISTR", 0x30, 16, [
      Field<"CMDC", 0, 1, ReadWriteOneToClear, "Command Complete", [
        Enum<"NO", 0, "No command complete">,
        Enum<"YES", 1, "Command complete">,
      ]>,
      Field<"TRFC", 1, 1, ReadWriteOneToClear, "Transfer Complete", [
        Enum<"NO", 0, "Not complete">,
        Enum<"YES", 1, "Command execution is completed">,
      ]>,
      Field<"BLKGE", 2, 1, ReadWriteOneToClear, "Block Gap Event", [
        Enum<"NO", 0, "No Block Gap Event">,
        Enum<"STOP", 1, "Transaction stopped at block gap">,
      ]>,
      Field<"DMAINT", 3, 1, ReadWriteOneToClear, "DMA Interrupt", [
        Enum<"NO", 0, "No DMA Interrupt">,
        Enum<"YES", 1, "DMA Interrupt is generated">,
      ]>,
      Field<"BWRRDY", 4, 1, ReadWriteOneToClear, "Buffer Write Ready", [
        Enum<"NO", 0, "Not ready to write buffer">,
        Enum<"YES", 1, "Ready to write buffer">,
      ]>,
      Field<"BRDRDY", 5, 1, ReadWriteOneToClear, "Buffer Read Ready", [
        Enum<"NO", 0, "Not ready to read buffer">,
        Enum<"YES", 1, "Ready to read buffer">,
      ]>,
      Field<"DEFAULT_CINS", 6, 1, ReadWriteOneToClear, "Card Insertion", [
        Enum<"NO", 0, "Card state stable or Debouncing">,
        Enum<"YES", 1, "Card inserted">,
      ]>,
      Field<"DEFAULT_CREM", 7, 1, ReadWriteOneToClear, "Card Removal", [
        Enum<"NO", 0, "Card state stable or Debouncing">,
        Enum<"YES", 1, "Card Removed">,
      ]>,
      Field<"DEFAULT_CINT", 8, 1, ReadWriteOneToClear, "Card Interrupt", [
        Enum<"NO", 0, "No Card Interrupt">,
        Enum<"YES", 1, "Generate Card Interrupt">,
      ]>,
      Field<"EMMC_BOOTAR", 14, 1, ReadWriteOneToClear, "Boot Acknowledge Received">,
      Field<"ERRINT", 15, 1, ReadWriteOneToClear, "Error Interrupt", [
        Enum<"NO", 0, "No Error">,
        Enum<"YES", 1, "Error">,
      ]>,
    ], "Normal Interrupt Status">,
    Register<"EISTR", 0x32, 16, [
      Field<"CMDTEO", 0, 1, ReadWriteOneToClear, "Command Timeout Error", [
        Enum<"NO", 0, "No Error">,
        Enum<"YES", 1, "Timeout">,
      ]>,
      Field<"CMDCRC", 1, 1, ReadWriteOneToClear, "Command CRC Error", [
        Enum<"NO", 0, "No Error">,
        Enum<"YES", 1, "CRC Error Generated">,
      ]>,
      Field<"CMDEND", 2, 1, ReadWriteOneToClear, "Command End Bit Error", [
        Enum<"NO", 0, "No error">,
        Enum<"YES", 1, "End Bit Error Generated">,
      ]>,
      Field<"CMDIDX", 3, 1, ReadWriteOneToClear, "Command Index Error", [
        Enum<"NO", 0, "No Error">,
        Enum<"YES", 1, "Error">,
      ]>,
      Field<"DATTEO", 4, 1, ReadWriteOneToClear, "Data Timeout Error", [
        Enum<"NO", 0, "No Error">,
        Enum<"YES", 1, "Timeout">,
      ]>,
      Field<"DATCRC", 5, 1, ReadWriteOneToClear, "Data CRC Error", [
        Enum<"NO", 0, "No Error">,
        Enum<"YES", 1, "Error">,
      ]>,
      Field<"DATEND", 6, 1, ReadWriteOneToClear, "Data End Bit Error", [
        Enum<"NO", 0, "No Error">,
        Enum<"YES", 1, "Error">,
      ]>,
      Field<"CURLIM", 7, 1, ReadWriteOneToClear, "Current Limit Error", [
        Enum<"NO", 0, "No Error">,
        Enum<"YES", 1, "Power Fail">,
      ]>,
      Field<"ACMD", 8, 1, ReadWriteOneToClear, "Auto CMD Error", [
        Enum<"NO", 0, "No Error">,
        Enum<"YES", 1, "Error">,
      ]>,
      Field<"ADMA", 9, 1, ReadWriteOneToClear, "ADMA Error", [
        Enum<"NO", 0, "No Error">,
        Enum<"YES", 1, "Error">,
      ]>,
      Field<"EMMC_BOOTAE", 12, 1, ReadWriteOneToClear, "Boot Acknowledge Error", [
        Enum<"V_0", 0, "FIFO contains at least one byte">,
        Enum<"V_1", 1, "FIFO is empty">,
      ]>,
    ], "Error Interrupt Status">,
    Register<"NISTER", 0x34, 16, [
      Field<"CMDC", 0, 1, ReadWrite, "Command Complete Status Enable", [
        Enum<"MASKED", 0, "Masked">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
      Field<"TRFC", 1, 1, ReadWrite, "Transfer Complete Status Enable", [
        Enum<"MASKED", 0, "Masked">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
      Field<"BLKGE", 2, 1, ReadWrite, "Block Gap Event Status Enable", [
        Enum<"MASKED", 0, "Masked">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
      Field<"DMAINT", 3, 1, ReadWrite, "DMA Interrupt Status Enable", [
        Enum<"MASKED", 0, "Masked">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
      Field<"BWRRDY", 4, 1, ReadWrite, "Buffer Write Ready Status Enable", [
        Enum<"MASKED", 0, "Masked">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
      Field<"BRDRDY", 5, 1, ReadWrite, "Buffer Read Ready Status Enable", [
        Enum<"MASKED", 0, "Masked">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
      Field<"DEFAULT_CINS", 6, 1, ReadWrite, "Card Insertion Status Enable", [
        Enum<"MASKED", 0, "Masked">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
      Field<"DEFAULT_CREM", 7, 1, ReadWrite, "Card Removal Status Enable", [
        Enum<"MASKED", 0, "Masked">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
      Field<"DEFAULT_CINT", 8, 1, ReadWrite, "Card Interrupt Status Enable", [
        Enum<"MASKED", 0, "Masked">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
      Field<"EMMC_BOOTAR", 14, 1, ReadWrite, "Boot Acknowledge Received Status Enable">,
    ], "Normal Interrupt Status Enable">,
    Register<"EISTER", 0x36, 16, [
      Field<"CMDTEO", 0, 1, ReadWrite, "Command Timeout Error Status Enable", [
        Enum<"MASKED", 0, "Masked">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
      Field<"CMDCRC", 1, 1, ReadWrite, "Command CRC Error Status Enable", [
        Enum<"MASKED", 0, "Masked">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
      Field<"CMDEND", 2, 1, ReadWrite, "Command End Bit Error Status Enable", [
        Enum<"MASKED", 0, "Masked">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
      Field<"CMDIDX", 3, 1, ReadWrite, "Command Index Error Status Enable", [
        Enum<"MASKED", 0, "Masked">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
      Field<"DATTEO", 4, 1, ReadWrite, "Data Timeout Error Status Enable", [
        Enum<"MASKED", 0, "Masked">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
      Field<"DATCRC", 5, 1, ReadWrite, "Data CRC Error Status Enable", [
        Enum<"MASKED", 0, "Masked">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
      Field<"DATEND", 6, 1, ReadWrite, "Data End Bit Error Status Enable", [
        Enum<"MASKED", 0, "Masked">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
      Field<"CURLIM", 7, 1, ReadWrite, "Current Limit Error Status Enable", [
        Enum<"MASKED", 0, "Masked">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
      Field<"ACMD", 8, 1, ReadWrite, "Auto CMD Error Status Enable", [
        Enum<"MASKED", 0, "Masked">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
      Field<"ADMA", 9, 1, ReadWrite, "ADMA Error Status Enable", [
        Enum<"MASKED", 0, "Masked">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
      Field<"EMMC_BOOTAE", 12, 1, ReadWrite, "Boot Acknowledge Error Status Enable">,
    ], "Error Interrupt Status Enable">,
    Register<"NISIER", 0x38, 16, [
      Field<"CMDC", 0, 1, ReadWrite, "Command Complete Signal Enable", [
        Enum<"MASKED", 0, "Masked">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
      Field<"TRFC", 1, 1, ReadWrite, "Transfer Complete Signal Enable", [
        Enum<"MASKED", 0, "Masked">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
      Field<"BLKGE", 2, 1, ReadWrite, "Block Gap Event Signal Enable", [
        Enum<"MASKED", 0, "Masked">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
      Field<"DMAINT", 3, 1, ReadWrite, "DMA Interrupt Signal Enable", [
        Enum<"MASKED", 0, "Masked">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
      Field<"BWRRDY", 4, 1, ReadWrite, "Buffer Write Ready Signal Enable", [
        Enum<"MASKED", 0, "Masked">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
      Field<"BRDRDY", 5, 1, ReadWrite, "Buffer Read Ready Signal Enable", [
        Enum<"MASKED", 0, "Masked">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
      Field<"DEFAULT_CINS", 6, 1, ReadWrite, "Card Insertion Signal Enable", [
        Enum<"MASKED", 0, "Masked">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
      Field<"DEFAULT_CREM", 7, 1, ReadWrite, "Card Removal Signal Enable", [
        Enum<"MASKED", 0, "Masked">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
      Field<"DEFAULT_CINT", 8, 1, ReadWrite, "Card Interrupt Signal Enable", [
        Enum<"MASKED", 0, "Masked">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
      Field<"EMMC_BOOTAR", 14, 1, ReadWrite, "Boot Acknowledge Received Signal Enable">,
    ], "Normal Interrupt Signal Enable">,
    Register<"EISIER", 0x3a, 16, [
      Field<"CMDTEO", 0, 1, ReadWrite, "Command Timeout Error Signal Enable", [
        Enum<"MASKED", 0, "Masked">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
      Field<"CMDCRC", 1, 1, ReadWrite, "Command CRC Error Signal Enable", [
        Enum<"MASKED", 0, "Masked">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
      Field<"CMDEND", 2, 1, ReadWrite, "Command End Bit Error Signal Enable", [
        Enum<"MASKED", 0, "Masked">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
      Field<"CMDIDX", 3, 1, ReadWrite, "Command Index Error Signal Enable", [
        Enum<"MASKED", 0, "Masked">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
      Field<"DATTEO", 4, 1, ReadWrite, "Data Timeout Error Signal Enable", [
        Enum<"MASKED", 0, "Masked">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
      Field<"DATCRC", 5, 1, ReadWrite, "Data CRC Error Signal Enable", [
        Enum<"MASKED", 0, "Masked">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
      Field<"DATEND", 6, 1, ReadWrite, "Data End Bit Error Signal Enable", [
        Enum<"MASKED", 0, "Masked">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
      Field<"CURLIM", 7, 1, ReadWrite, "Current Limit Error Signal Enable", [
        Enum<"MASKED", 0, "Masked">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
      Field<"ACMD", 8, 1, ReadWrite, "Auto CMD Error Signal Enable", [
        Enum<"MASKED", 0, "Masked">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
      Field<"ADMA", 9, 1, ReadWrite, "ADMA Error Signal Enable", [
        Enum<"MASKED", 0, "Masked">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
      Field<"EMMC_BOOTAE", 12, 1, ReadWrite, "Boot Acknowledge Error Signal Enable">,
    ], "Error Interrupt Signal Enable">,
    Register<"ACESR", 0x3c, 16, [
      Field<"ACMD12NE", 0, 1, ReadOnly, "Auto CMD12 Not Executed", [
        Enum<"EXEC", 0, "Executed">,
        Enum<"NOT_EXEC", 1, "Not executed">,
      ]>,
      Field<"ACMDTEO", 1, 1, ReadOnly, "Auto CMD Timeout Error", [
        Enum<"NO", 0, "No error">,
        Enum<"YES", 1, "Timeout">,
      ]>,
      Field<"ACMDCRC", 2, 1, ReadOnly, "Auto CMD CRC Error", [
        Enum<"NO", 0, "No error">,
        Enum<"YES", 1, "CRC Error Generated">,
      ]>,
      Field<"ACMDEND", 3, 1, ReadOnly, "Auto CMD End Bit Error", [
        Enum<"NO", 0, "No error">,
        Enum<"YES", 1, "End Bit Error Generated">,
      ]>,
      Field<"ACMDIDX", 4, 1, ReadOnly, "Auto CMD Index Error", [
        Enum<"NO", 0, "No error">,
        Enum<"YES", 1, "Error">,
      ]>,
      Field<"CMDNI", 7, 1, ReadOnly, "Command not Issued By Auto CMD12 Error", [
        Enum<"OK", 0, "No error">,
        Enum<"NOT_ISSUED", 1, "Not Issued">,
      ]>,
    ], "Auto CMD Error Status">,
    Register<"HC2R", 0x3e, 16, [
      Field<"DEFAULT_UHSMS", 0, 3, ReadWrite, "UHS Mode Select", [
        Enum<"SDR12", 0, "SDR12">,
        Enum<"SDR25", 1, "SDR25">,
        Enum<"SDR50", 2, "SDR50">,
        Enum<"SDR104", 3, "SDR104">,
        Enum<"DDR50", 4, "DDR50">,
      ]>,
      Field<"EMMC_HS200EN", 0, 4, ReadWrite, "HS200 Mode Enable", [
        Enum<"SDR12", 0, "SDR12">,
        Enum<"SDR25", 1, "SDR25">,
        Enum<"SDR50", 2, "SDR50">,
        Enum<"SDR104", 3, "SDR104">,
        Enum<"DDR50", 4, "DDR50">,
      ]>,
      Field<"DEFAULT_VS18EN", 3, 1, ReadWrite, "1.8V Signaling Enable", [
        Enum<"S33V", 0, "3.3V Signaling">,
        Enum<"S18V", 1, "1.8V Signaling">,
      ]>,
      Field<"DRVSEL", 4, 2, ReadWrite, "Driver Strength Select", [
        Enum<"B", 0, "Driver Type B is Selected (Default)">,
        Enum<"A", 1, "Driver Type A is Selected">,
        Enum<"C", 2, "Driver Type C is Selected">,
        Enum<"D", 3, "Driver Type D is Selected">,
      ]>,
      Field<"EXTUN", 6, 1, ReadWrite, "Execute Tuning", [
        Enum<"NO", 0, "Not Tuned or Tuning Completed">,
        Enum<"REQUESTED", 1, "Execute Tuning">,
      ]>,
      Field<"SLCKSEL", 7, 1, ReadWrite, "Sampling Clock Select", [
        Enum<"FIXED", 0, "Fixed clock is used to sample data">,
        Enum<"TUNED", 1, "Tuned clock is used to sample data">,
      ]>,
      Field<"DEFAULT_ASINTEN", 14, 1, ReadWrite, "Asynchronous Interrupt Enable", [
        Enum<"DISABLED", 0, "Disabled">,
        Enum<"ENABLED", 1, "Enabled">,
      ]>,
      Field<"PVALEN", 15, 1, ReadWrite, "Preset Value Enable", [
        Enum<"HOST", 0, "SDCLK and Driver Strength are controlled by Host Controller">,
        Enum<"AUTO", 1, "Automatic Selection by Preset Value is Enabled">,
      ]>,
    ], "Host Control 2">,
    Register<"CA0R", 0x40, 32, [
      Field<"TEOCLKF", 0, 6, ReadOnly, "Timeout Clock Frequency", [
        Enum<"OTHER", 0, "Get information via another method">,
      ]>,
      Field<"TEOCLKU", 7, 1, ReadOnly, "Timeout Clock Unit", [
        Enum<"KHZ", 0, "KHz">,
        Enum<"MHZ", 1, "MHz">,
      ]>,
      Field<"BASECLKF", 8, 8, ReadOnly, "Base Clock Frequency", [
        Enum<"OTHER", 0, "Get information via another method">,
      ]>,
      Field<"MAXBLKL", 16, 2, ReadOnly, "Max Block Length", [
        Enum<"V_512", 0, "512 bytes">,
        Enum<"V_1024", 1, "1024 bytes">,
        Enum<"V_2048", 2, "2048 bytes">,
      ]>,
      Field<"ED8SUP", 18, 1, ReadOnly, "8-bit Support for Embedded Device", [
        Enum<"NO", 0, "8-bit Bus Width not Supported">,
        Enum<"YES", 1, "8-bit Bus Width Supported">,
      ]>,
      Field<"ADMA2SUP", 19, 1, ReadOnly, "ADMA2 Support", [
        Enum<"NO", 0, "ADMA2 not Supported">,
        Enum<"YES", 1, "ADMA2 Supported">,
      ]>,
      Field<"HSSUP", 21, 1, ReadOnly, "High Speed Support", [
        Enum<"NO", 0, "High Speed not Supported">,
        Enum<"YES", 1, "High Speed Supported">,
      ]>,
      Field<"SDMASUP", 22, 1, ReadOnly, "SDMA Support", [
        Enum<"NO", 0, "SDMA not Supported">,
        Enum<"YES", 1, "SDMA Supported">,
      ]>,
      Field<"SRSUP", 23, 1, ReadOnly, "Suspend/Resume Support", [
        Enum<"NO", 0, "Suspend/Resume not Supported">,
        Enum<"YES", 1, "Suspend/Resume Supported">,
      ]>,
      Field<"V33VSUP", 24, 1, ReadOnly, "Voltage Support 3.3V", [
        Enum<"NO", 0, "3.3V Not Supported">,
        Enum<"YES", 1, "3.3V Supported">,
      ]>,
      Field<"V30VSUP", 25, 1, ReadOnly, "Voltage Support 3.0V", [
        Enum<"NO", 0, "3.0V Not Supported">,
        Enum<"YES", 1, "3.0V Supported">,
      ]>,
      Field<"V18VSUP", 26, 1, ReadOnly, "Voltage Support 1.8V", [
        Enum<"NO", 0, "1.8V Not Supported">,
        Enum<"YES", 1, "1.8V Supported">,
      ]>,
      Field<"SB64SUP", 28, 1, ReadOnly, "64-Bit System Bus Support", [
        Enum<"NO", 0, "32-bit Address Descriptors and System Bus">,
        Enum<"YES", 1, "64-bit Address Descriptors and System Bus">,
      ]>,
      Field<"ASINTSUP", 29, 1, ReadOnly, "Asynchronous Interrupt Support", [
        Enum<"NO", 0, "Asynchronous Interrupt not Supported">,
        Enum<"YES", 1, "Asynchronous Interrupt supported">,
      ]>,
      Field<"SLTYPE", 30, 2, ReadOnly, "Slot Type", [
        Enum<"REMOVABLE", 0, "Removable Card Slot">,
        Enum<"EMBEDDED", 1, "Embedded Slot for One Device">,
      ]>,
    ], "Capabilities 0">,
    Register<"CA1R", 0x44, 32, [
      Field<"SDR50SUP", 0, 1, ReadOnly, "SDR50 Support", [
        Enum<"NO", 0, "SDR50 is Not Supported">,
        Enum<"YES", 1, "SDR50 is Supported">,
      ]>,
      Field<"SDR104SUP", 1, 1, ReadOnly, "SDR104 Support", [
        Enum<"NO", 0, "SDR104 is Not Supported">,
        Enum<"YES", 1, "SDR104 is Supported">,
      ]>,
      Field<"DDR50SUP", 2, 1, ReadOnly, "DDR50 Support", [
        Enum<"NO", 0, "DDR50 is Not Supported">,
        Enum<"YES", 1, "DDR50 is Supported">,
      ]>,
      Field<"DRVASUP", 4, 1, ReadOnly, "Driver Type A Support", [
        Enum<"NO", 0, "Driver Type A is Not Supported">,
        Enum<"YES", 1, "Driver Type A is Supported">,
      ]>,
      Field<"DRVCSUP", 5, 1, ReadOnly, "Driver Type C Support", [
        Enum<"NO", 0, "Driver Type C is Not Supported">,
        Enum<"YES", 1, "Driver Type C is Supported">,
      ]>,
      Field<"DRVDSUP", 6, 1, ReadOnly, "Driver Type D Support", [
        Enum<"NO", 0, "Driver Type D is Not Supported">,
        Enum<"YES", 1, "Driver Type D is Supported">,
      ]>,
      Field<"TCNTRT", 8, 4, ReadOnly, "Timer Count for Re-Tuning", [
        Enum<"DISABLED", 0, "Re-Tuning Timer disabled">,
        Enum<"V_1S", 1, "1 second">,
        Enum<"V_2S", 2, "2 seconds">,
        Enum<"V_4S", 3, "4 seconds">,
        Enum<"V_8S", 4, "8 seconds">,
        Enum<"V_16S", 5, "16 seconds">,
        Enum<"V_32S", 6, "32 seconds">,
        Enum<"V_64S", 7, "64 seconds">,
        Enum<"V_128S", 8, "128 seconds">,
        Enum<"V_256S", 9, "256 seconds">,
        Enum<"V_512S", 10, "512 seconds">,
        Enum<"V_1024S", 11, "1024 seconds">,
        Enum<"OTHER", 15, "Get information from other source">,
      ]>,
      Field<"TSDR50", 13, 1, ReadOnly, "Use Tuning for SDR50", [
        Enum<"NO", 0, "SDR50 does not require tuning">,
        Enum<"YES", 1, "SDR50 requires tuning">,
      ]>,
      Field<"CLKMULT", 16, 8, ReadOnly, "Clock Multiplier", [
        Enum<"NO", 0, "Clock Multiplier is Not Supported">,
      ]>,
    ], "Capabilities 1">,
    Register<"MCCAR", 0x48, 32, [
      Field<"MAXCUR33V", 0, 8, ReadOnly, "Maximum Current for 3.3V", [
        Enum<"OTHER", 0, "Get information via another method">,
        Enum<"V_4MA", 1, "4mA">,
        Enum<"V_8MA", 2, "8mA">,
        Enum<"V_12MA", 3, "12mA">,
      ]>,
      Field<"MAXCUR30V", 8, 8, ReadOnly, "Maximum Current for 3.0V", [
        Enum<"OTHER", 0, "Get information via another method">,
        Enum<"V_4MA", 1, "4mA">,
        Enum<"V_8MA", 2, "8mA">,
        Enum<"V_12MA", 3, "12mA">,
      ]>,
      Field<"MAXCUR18V", 16, 8, ReadOnly, "Maximum Current for 1.8V", [
        Enum<"OTHER", 0, "Get information via another method">,
        Enum<"V_4MA", 1, "4mA">,
        Enum<"V_8MA", 2, "8mA">,
        Enum<"V_12MA", 3, "12mA">,
      ]>,
    ], "Maximum Current Capabilities">,
    Register<"FERACES", 0x50, 16, [
      Field<"ACMD12NE", 0, 1, WriteOnly, "Force Event for Auto CMD12 Not Executed", [
        Enum<"NO", 0, "No Interrupt">,
        Enum<"YES", 1, "Interrupt is generated">,
      ]>,
      Field<"ACMDTEO", 1, 1, WriteOnly, "Force Event for Auto CMD Timeout Error", [
        Enum<"NO", 0, "No Interrupt">,
        Enum<"YES", 1, "Interrupt is generated">,
      ]>,
      Field<"ACMDCRC", 2, 1, WriteOnly, "Force Event for Auto CMD CRC Error", [
        Enum<"NO", 0, "No Interrupt">,
        Enum<"YES", 1, "Interrupt is generated">,
      ]>,
      Field<"ACMDEND", 3, 1, WriteOnly, "Force Event for Auto CMD End Bit Error", [
        Enum<"NO", 0, "No Interrupt">,
        Enum<"YES", 1, "Interrupt is generated">,
      ]>,
      Field<"ACMDIDX", 4, 1, WriteOnly, "Force Event for Auto CMD Index Error", [
        Enum<"NO", 0, "No Interrupt">,
        Enum<"YES", 1, "Interrupt is generated">,
      ]>,
      Field<"CMDNI", 7, 1, WriteOnly, "Force Event for Command Not Issued By Auto CMD12 Error", [
        Enum<"NO", 0, "No Interrupt">,
        Enum<"YES", 1, "Interrupt is generated">,
      ]>,
    ], "Force Event for Auto CMD Error Status">,
    Register<"FEREIS", 0x52, 16, [
      Field<"CMDTEO", 0, 1, WriteOnly, "Force Event for Command Timeout Error", [
        Enum<"NO", 0, "No Interrupt">,
        Enum<"YES", 1, "Interrupt is generated">,
      ]>,
      Field<"CMDCRC", 1, 1, WriteOnly, "Force Event for Command CRC Error", [
        Enum<"NO", 0, "No Interrupt">,
        Enum<"YES", 1, "Interrupt is generated">,
      ]>,
      Field<"CMDEND", 2, 1, WriteOnly, "Force Event for Command End Bit Error", [
        Enum<"NO", 0, "No Interrupt">,
        Enum<"YES", 1, "Interrupt is generated">,
      ]>,
      Field<"CMDIDX", 3, 1, WriteOnly, "Force Event for Command Index Error", [
        Enum<"NO", 0, "No Interrupt">,
        Enum<"YES", 1, "Interrupt is generated">,
      ]>,
      Field<"DATTEO", 4, 1, WriteOnly, "Force Event for Data Timeout Error", [
        Enum<"NO", 0, "No Interrupt">,
        Enum<"YES", 1, "Interrupt is generated">,
      ]>,
      Field<"DATCRC", 5, 1, WriteOnly, "Force Event for Data CRC Error", [
        Enum<"NO", 0, "No Interrupt">,
        Enum<"YES", 1, "Interrupt is generated">,
      ]>,
      Field<"DATEND", 6, 1, WriteOnly, "Force Event for Data End Bit Error", [
        Enum<"NO", 0, "No Interrupt">,
        Enum<"YES", 1, "Interrupt is generated">,
      ]>,
      Field<"CURLIM", 7, 1, WriteOnly, "Force Event for Current Limit Error", [
        Enum<"NO", 0, "No Interrupt">,
        Enum<"YES", 1, "Interrupt is generated">,
      ]>,
      Field<"ACMD", 8, 1, WriteOnly, "Force Event for Auto CMD Error", [
        Enum<"NO", 0, "No Interrupt">,
        Enum<"YES", 1, "Interrupt is generated">,
      ]>,
      Field<"ADMA", 9, 1, WriteOnly, "Force Event for ADMA Error", [
        Enum<"NO", 0, "No Interrupt">,
        Enum<"YES", 1, "Interrupt is generated">,
      ]>,
      Field<"BOOTAE", 12, 1, WriteOnly, "Force Event for Boot Acknowledge Error", [
        Enum<"NO", 0, "No Interrupt">,
        Enum<"YES", 1, "Interrupt is generated">,
      ]>,
    ], "Force Event for Error Interrupt Status">,
    Register<"AESR", 0x54, 8, [
      Field<"ERRST", 0, 2, ReadOnly, "ADMA Error State", [
        Enum<"STOP", 0, "ST_STOP (Stop DMA)">,
        Enum<"FDS", 1, "ST_FDS (Fetch Descriptor)">,
        Enum<"TFR", 3, "ST_TFR (Transfer Data)">,
      ]>,
      Field<"LMIS", 2, 1, ReadOnly, "ADMA Length Mismatch Error", [
        Enum<"NO", 0, "No Error">,
        Enum<"YES", 1, "Error">,
      ]>,
    ], "ADMA Error Status">,
    Register<"ASAR", 0x58, 32, [
      Field<"ADMASA", 0, 32, ReadWrite, "ADMA System Address">,
    ], "ADMA System Address n">,
    RepeatingRegister<"PVR", 8, 0x60, 16, [
      Field<"SDCLKFSEL", 0, 10, ReadWrite, "SDCLK Frequency Select Value for Initialization">,
      Field<"CLKGSEL", 10, 1, ReadWrite, "Clock Generator Select Value for Initialization", [
        Enum<"DIV", 0, "Host Controller Ver2.00 Compatible Clock Generator (Divider)">,
        Enum<"PROG", 1, "Programmable Clock Generator">,
      ]>,
      Field<"DRVSEL", 14, 2, ReadWrite, "Driver Strength Select Value for Initialization", [
        Enum<"B", 0, "Driver Type B is Selected">,
        Enum<"A", 1, "Driver Type A is Selected">,
        Enum<"C", 2, "Driver Type C is Selected">,
        Enum<"D", 3, "Driver Type D is Selected">,
      ]>,
    ], "Preset Value n">,
    Register<"SISR", 0xfc, 16, [
      Field<"INTSSL", 0, 1, ReadOnly, "Interrupt Signal for Each Slot">,
    ], "Slot Interrupt Status">,
    Register<"HCVR", 0xfe, 16, [
      Field<"SVER", 0, 8, ReadOnly, "Spec Version">,
      Field<"VVER", 8, 8, ReadOnly, "Vendor Version">,
    ], "Host Controller Version">,
    Register<"MC1R", 0x204, 8, [
      Field<"CMDTYP", 0, 2, ReadWrite, "e.MMC Command Type", [
        Enum<"NORMAL", 0, "Not a MMC specific command">,
        Enum<"WAITIRQ", 1, "Wait IRQ Command">,
        Enum<"STREAM", 2, "Stream Command">,
        Enum<"BOOT", 3, "Boot Command">,
      ]>,
      Field<"DDR", 3, 1, ReadWrite, "e.MMC HSDDR Mode">,
      Field<"OPD", 4, 1, ReadWrite, "e.MMC Open Drain Mode">,
      Field<"BOOTA", 5, 1, ReadWrite, "e.MMC Boot Acknowledge Enable">,
      Field<"RSTN", 6, 1, ReadWrite, "e.MMC Reset Signal">,
      Field<"FCD", 7, 1, ReadWrite, "e.MMC Force Card Detect">,
    ], "MMC Control 1">,
    Register<"MC2R", 0x205, 8, [
      Field<"SRESP", 0, 1, WriteOnly, "e.MMC Abort Wait IRQ">,
      Field<"ABOOT", 1, 1, WriteOnly, "e.MMC Abort Boot">,
    ], "MMC Control 2">,
    Register<"ACR", 0x208, 32, [
      Field<"BMAX", 0, 2, ReadWrite, "AHB Maximum Burst", [
        Enum<"INCR16", 0, "">,
        Enum<"INCR8", 1, "">,
        Enum<"INCR4", 2, "">,
        Enum<"SINGLE", 3, "">,
      ]>,
    ], "AHB Control">,
    Register<"CC2R", 0x20c, 32, [
      Field<"FSDCLKD", 0, 1, ReadWrite, "Force SDCK Disabled", [
        Enum<"NOEFFECT", 0, "No effect">,
        Enum<"DISABLE", 1, "SDCLK can be stopped at any time after DATA transfer.SDCLK enable forcing for 8 SDCLK cycles is disabled">,
      ]>,
    ], "Clock Control 2">,
    Register<"CACR", 0x230, 32, [
      Field<"CAPWREN", 0, 1, ReadWrite, "Capabilities Registers Write Enable (Required to write the correct frequencies in the Capabilities Registers)">,
      Field<"KEY", 8, 8, ReadWrite, "Key (0x46)">,
    ], "Capabilities Control">,
    Register<"DBGR", 0x234, 8, [
      Field<"NIDBG", 0, 1, ReadWrite, "Non-intrusive debug enable", [
        Enum<"IDBG", 0, "Debugging is intrusive (reads of BDPR from debugger are considered and increment the internal buffer pointer)">,
        Enum<"NIDBG", 1, "Debugging is not intrusive (reads of BDPR from debugger are discarded and do not increment the internal buffer pointer)">,
      ]>,
    ], "Debug">,
  ];
}

def SDHC0 : PeripheralInstance<"SDHC0", 0x45000000, SDHCPeripheral>;
def SDHC1 : PeripheralInstance<"SDHC1", 0x46000000, SDHCPeripheral>;
def SDHCGroup : PeripheralGroup<[ SDHC0, SDHC1 ]>;

#endif // _PERIPHERALS_ATSAMX5X_SDHC_TD
