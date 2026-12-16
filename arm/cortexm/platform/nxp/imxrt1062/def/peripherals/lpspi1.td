#ifndef _PERIPHERALS_LPSPI1_TD
#define _PERIPHERALS_LPSPI1_TD

include "base.td"

def LPSPI1Peripheral : PeripheralType<"LPSPI1", "LPSPI"> {
  let accessWidth = 32;
  let registers = [
    Register<"VERID", 0x0, 32, [
      Field<"FEATURE", 0, 16, Read, "Module Identification Number", [
        Enum<"FEATURE_4", 4, "Standard feature set supporting a 32-bit shift register.">,
      ]>,
      Field<"MINOR", 16, 8, Read, "Minor Version Number">,
      Field<"MAJOR", 24, 8, Read, "Major Version Number">,
    ], "Version ID Register">,
    Register<"PARAM", 0x4, 32, [
      Field<"TXFIFO", 0, 8, Read, "Transmit FIFO Size">,
      Field<"RXFIFO", 8, 8, Read, "Receive FIFO Size">,
      Field<"PCSNUM", 16, 8, Read, "PCS Number">,
    ], "Parameter Register">,
    Register<"CR", 0x10, 32, [
      Field<"MEN", 0, 1, ReadWrite, "Module Enable", [
        Enum<"MEN_0", 0, "Module is disabled">,
        Enum<"MEN_1", 1, "Module is enabled">,
      ]>,
      Field<"RST", 1, 1, ReadWrite, "Software Reset", [
        Enum<"RST_0", 0, "Module is not reset">,
        Enum<"RST_1", 1, "Module is reset">,
      ]>,
      Field<"DOZEN", 2, 1, ReadWrite, "Doze mode enable", [
        Enum<"DOZEN_0", 0, "Module is enabled in Doze mode">,
        Enum<"DOZEN_1", 1, "Module is disabled in Doze mode">,
      ]>,
      Field<"DBGEN", 3, 1, ReadWrite, "Debug Enable", [
        Enum<"DBGEN_0", 0, "Module is disabled in debug mode">,
        Enum<"DBGEN_1", 1, "Module is enabled in debug mode">,
      ]>,
      Field<"RTF", 8, 1, Write, "Reset Transmit FIFO", [
        Enum<"RTF_0", 0, "No effect">,
        Enum<"RTF_1", 1, "Transmit FIFO is reset">,
      ]>,
      Field<"RRF", 9, 1, Write, "Reset Receive FIFO", [
        Enum<"RRF_0", 0, "No effect">,
        Enum<"RRF_1", 1, "Receive FIFO is reset">,
      ]>,
    ], "Control Register">,
    Register<"SR", 0x14, 32, [
      Field<"TDF", 0, 1, Read, "Transmit Data Flag", [
        Enum<"TDF_0", 0, "Transmit data not requested">,
        Enum<"TDF_1", 1, "Transmit data is requested">,
      ]>,
      Field<"RDF", 1, 1, Read, "Receive Data Flag", [
        Enum<"RDF_0", 0, "Receive Data is not ready">,
        Enum<"RDF_1", 1, "Receive data is ready">,
      ]>,
      Field<"WCF", 8, 1, ReadWriteOneToClear, "Word Complete Flag", [
        Enum<"WCF_0", 0, "Transfer of a received word has not yet completed">,
        Enum<"WCF_1", 1, "Transfer of a received word has completed">,
      ]>,
      Field<"FCF", 9, 1, ReadWriteOneToClear, "Frame Complete Flag", [
        Enum<"FCF_0", 0, "Frame transfer has not completed">,
        Enum<"FCF_1", 1, "Frame transfer has completed">,
      ]>,
      Field<"TCF", 10, 1, ReadWriteOneToClear, "Transfer Complete Flag", [
        Enum<"TCF_0", 0, "All transfers have not completed">,
        Enum<"TCF_1", 1, "All transfers have completed">,
      ]>,
      Field<"TEF", 11, 1, ReadWriteOneToClear, "Transmit Error Flag", [
        Enum<"TEF_0", 0, "Transmit FIFO underrun has not occurred">,
        Enum<"TEF_1", 1, "Transmit FIFO underrun has occurred">,
      ]>,
      Field<"REF", 12, 1, ReadWriteOneToClear, "Receive Error Flag", [
        Enum<"REF_0", 0, "Receive FIFO has not overflowed">,
        Enum<"REF_1", 1, "Receive FIFO has overflowed">,
      ]>,
      Field<"DMF", 13, 1, ReadWriteOneToClear, "Data Match Flag", [
        Enum<"DMF_0", 0, "Have not received matching data">,
        Enum<"DMF_1", 1, "Have received matching data">,
      ]>,
      Field<"MBF", 24, 1, Read, "Module Busy Flag", [
        Enum<"MBF_0", 0, "LPSPI is idle">,
        Enum<"MBF_1", 1, "LPSPI is busy">,
      ]>,
    ], "Status Register">,
    Register<"IER", 0x18, 32, [
      Field<"TDIE", 0, 1, ReadWrite, "Transmit Data Interrupt Enable", [
        Enum<"TDIE_0", 0, "Disabled">,
        Enum<"TDIE_1", 1, "Enabled">,
      ]>,
      Field<"RDIE", 1, 1, ReadWrite, "Receive Data Interrupt Enable", [
        Enum<"RDIE_0", 0, "Disabled">,
        Enum<"RDIE_1", 1, "Enabled">,
      ]>,
      Field<"WCIE", 8, 1, ReadWrite, "Word Complete Interrupt Enable", [
        Enum<"WCIE_0", 0, "Disabled">,
        Enum<"WCIE_1", 1, "Enabled">,
      ]>,
      Field<"FCIE", 9, 1, ReadWrite, "Frame Complete Interrupt Enable", [
        Enum<"FCIE_0", 0, "Disabled">,
        Enum<"FCIE_1", 1, "Enabled">,
      ]>,
      Field<"TCIE", 10, 1, ReadWrite, "Transfer Complete Interrupt Enable", [
        Enum<"TCIE_0", 0, "Disabled">,
        Enum<"TCIE_1", 1, "Enabled">,
      ]>,
      Field<"TEIE", 11, 1, ReadWrite, "Transmit Error Interrupt Enable", [
        Enum<"TEIE_0", 0, "Disabled">,
        Enum<"TEIE_1", 1, "Enabled">,
      ]>,
      Field<"REIE", 12, 1, ReadWrite, "Receive Error Interrupt Enable", [
        Enum<"REIE_0", 0, "Disabled">,
        Enum<"REIE_1", 1, "Enabled">,
      ]>,
      Field<"DMIE", 13, 1, ReadWrite, "Data Match Interrupt Enable", [
        Enum<"DMIE_0", 0, "Disabled">,
        Enum<"DMIE_1", 1, "Enabled">,
      ]>,
    ], "Interrupt Enable Register">,
    Register<"DER", 0x1c, 32, [
      Field<"TDDE", 0, 1, ReadWrite, "Transmit Data DMA Enable", [
        Enum<"TDDE_0", 0, "DMA request is disabled">,
        Enum<"TDDE_1", 1, "DMA request is enabled">,
      ]>,
      Field<"RDDE", 1, 1, ReadWrite, "Receive Data DMA Enable", [
        Enum<"RDDE_0", 0, "DMA request is disabled">,
        Enum<"RDDE_1", 1, "DMA request is enabled">,
      ]>,
    ], "DMA Enable Register">,
    Register<"CFGR0", 0x20, 32, [
      Field<"HREN", 0, 1, ReadWrite, "Host Request Enable", [
        Enum<"HREN_0", 0, "Host request is disabled">,
        Enum<"HREN_1", 1, "Host request is enabled">,
      ]>,
      Field<"HRPOL", 1, 1, ReadWrite, "Host Request Polarity", [
        Enum<"HRPOL_0", 0, "Active low">,
        Enum<"HRPOL_1", 1, "Active high">,
      ]>,
      Field<"HRSEL", 2, 1, ReadWrite, "Host Request Select", [
        Enum<"HRSEL_0", 0, "Host request input is the LPSPI_HREQ pin">,
        Enum<"HRSEL_1", 1, "Host request input is the input trigger">,
      ]>,
      Field<"CIRFIFO", 8, 1, ReadWrite, "Circular FIFO Enable", [
        Enum<"CIRFIFO_0", 0, "Circular FIFO is disabled">,
        Enum<"CIRFIFO_1", 1, "Circular FIFO is enabled">,
      ]>,
      Field<"RDMO", 9, 1, ReadWrite, "Receive Data Match Only", [
        Enum<"RDMO_0", 0, "Received data is stored in the receive FIFO as in normal operations">,
        Enum<"RDMO_1", 1, "Received data is discarded unless the Data Match Flag (DMF) is set">,
      ]>,
    ], "Configuration Register 0">,
    Register<"CFGR1", 0x24, 32, [
      Field<"MASTER", 0, 1, ReadWrite, "Master Mode", [
        Enum<"MASTER_0", 0, "Slave mode">,
        Enum<"MASTER_1", 1, "Master mode">,
      ]>,
      Field<"SAMPLE", 1, 1, ReadWrite, "Sample Point", [
        Enum<"SAMPLE_0", 0, "Input data is sampled on SCK edge">,
        Enum<"SAMPLE_1", 1, "Input data is sampled on delayed SCK edge">,
      ]>,
      Field<"AUTOPCS", 2, 1, ReadWrite, "Automatic PCS", [
        Enum<"AUTOPCS_0", 0, "Automatic PCS generation is disabled">,
        Enum<"AUTOPCS_1", 1, "Automatic PCS generation is enabled">,
      ]>,
      Field<"NOSTALL", 3, 1, ReadWrite, "No Stall", [
        Enum<"NOSTALL_0", 0, "Transfers will stall when the transmit FIFO is empty or the receive FIFO is full">,
        Enum<"NOSTALL_1", 1, "Transfers will not stall, allowing transmit FIFO underruns or receive FIFO overruns to occur">,
      ]>,
      Field<"PCSPOL", 8, 4, ReadWrite, "Peripheral Chip Select Polarity", [
        Enum<"PCSPOL_0", 0, "The Peripheral Chip Select pin PCSx is active low">,
        Enum<"PCSPOL_1", 1, "The Peripheral Chip Select pin PCSx is active high">,
      ]>,
      Field<"MATCFG", 16, 3, ReadWrite, "Match Configuration", [
        Enum<"MATCFG_0", 0, "Match is disabled">,
        Enum<"MATCFG_2", 2, "010b - Match is enabled, if 1st data word equals MATCH0 OR MATCH1, i.e., (1st data word = MATCH0 + MATCH1)">,
        Enum<"MATCFG_3", 3, "011b - Match is enabled, if any data word equals MATCH0 OR MATCH1, i.e., (any data word = MATCH0 + MATCH1)">,
        Enum<"MATCFG_4", 4, "100b - Match is enabled, if 1st data word equals MATCH0 AND 2nd data word equals MATCH1, i.e., [(1st data word = MATCH0) * (2nd data word = MATCH1)]">,
        Enum<"MATCFG_5", 5, "101b - Match is enabled, if any data word equals MATCH0 AND the next data word equals MATCH1, i.e., [(any data word = MATCH0) * (next data word = MATCH1)]">,
        Enum<"MATCFG_6", 6, "110b - Match is enabled, if (1st data word AND MATCH1) equals (MATCH0 AND MATCH1), i.e., [(1st data word * MATCH1) = (MATCH0 * MATCH1)]">,
        Enum<"MATCFG_7", 7, "111b - Match is enabled, if (any data word AND MATCH1) equals (MATCH0 AND MATCH1), i.e., [(any data word * MATCH1) = (MATCH0 * MATCH1)]">,
      ]>,
      Field<"PINCFG", 24, 2, ReadWrite, "Pin Configuration", [
        Enum<"PINCFG_0", 0, "SIN is used for input data and SOUT is used for output data">,
        Enum<"PINCFG_1", 1, "SIN is used for both input and output data">,
        Enum<"PINCFG_2", 2, "SOUT is used for both input and output data">,
        Enum<"PINCFG_3", 3, "SOUT is used for input data and SIN is used for output data">,
      ]>,
      Field<"OUTCFG", 26, 1, ReadWrite, "Output Config", [
        Enum<"OUTCFG_0", 0, "Output data retains last value when chip select is negated">,
        Enum<"OUTCFG_1", 1, "Output data is tristated when chip select is negated">,
      ]>,
      Field<"PCSCFG", 27, 1, ReadWrite, "Peripheral Chip Select Configuration", [
        Enum<"PCSCFG_0", 0, "PCS[3:2] are enabled">,
        Enum<"PCSCFG_1", 1, "PCS[3:2] are disabled">,
      ]>,
    ], "Configuration Register 1">,
    Register<"DMR0", 0x30, 32, [
      Field<"MATCH0", 0, 32, ReadWrite, "Match 0 Value">,
    ], "Data Match Register 0">,
    Register<"DMR1", 0x34, 32, [
      Field<"MATCH1", 0, 32, ReadWrite, "Match 1 Value">,
    ], "Data Match Register 1">,
    Register<"CCR", 0x40, 32, [
      Field<"SCKDIV", 0, 8, ReadWrite, "SCK Divider">,
      Field<"DBT", 8, 8, ReadWrite, "Delay Between Transfers">,
      Field<"PCSSCK", 16, 8, ReadWrite, "PCS-to-SCK Delay">,
      Field<"SCKPCS", 24, 8, ReadWrite, "SCK-to-PCS Delay">,
    ], "Clock Configuration Register">,
    Register<"FCR", 0x58, 32, [
      Field<"TXWATER", 0, 4, ReadWrite, "Transmit FIFO Watermark">,
      Field<"RXWATER", 16, 4, ReadWrite, "Receive FIFO Watermark">,
    ], "FIFO Control Register">,
    Register<"FSR", 0x5c, 32, [
      Field<"TXCOUNT", 0, 5, Read, "Transmit FIFO Count">,
      Field<"RXCOUNT", 16, 5, Read, "Receive FIFO Count">,
    ], "FIFO Status Register">,
    Register<"TCR", 0x60, 32, [
      Field<"FRAMESZ", 0, 12, ReadWrite, "Frame Size">,
      Field<"WIDTH", 16, 2, ReadWrite, "Transfer Width", [
        Enum<"WIDTH_0", 0, "1 bit transfer">,
        Enum<"WIDTH_1", 1, "2 bit transfer">,
        Enum<"WIDTH_2", 2, "4 bit transfer">,
      ]>,
      Field<"TXMSK", 18, 1, ReadWrite, "Transmit Data Mask", [
        Enum<"TXMSK_0", 0, "Normal transfer">,
        Enum<"TXMSK_1", 1, "Mask transmit data">,
      ]>,
      Field<"RXMSK", 19, 1, ReadWrite, "Receive Data Mask", [
        Enum<"RXMSK_0", 0, "Normal transfer">,
        Enum<"RXMSK_1", 1, "Receive data is masked">,
      ]>,
      Field<"CONTC", 20, 1, ReadWrite, "Continuing Command", [
        Enum<"CONTC_0", 0, "Command word for start of new transfer">,
        Enum<"CONTC_1", 1, "Command word for continuing transfer">,
      ]>,
      Field<"CONT", 21, 1, ReadWrite, "Continuous Transfer", [
        Enum<"CONT_0", 0, "Continuous transfer is disabled">,
        Enum<"CONT_1", 1, "Continuous transfer is enabled">,
      ]>,
      Field<"BYSW", 22, 1, ReadWrite, "Byte Swap", [
        Enum<"BYSW_0", 0, "Byte swap is disabled">,
        Enum<"BYSW_1", 1, "Byte swap is enabled">,
      ]>,
      Field<"LSBF", 23, 1, ReadWrite, "LSB First", [
        Enum<"LSBF_0", 0, "Data is transferred MSB first">,
        Enum<"LSBF_1", 1, "Data is transferred LSB first">,
      ]>,
      Field<"PCS", 24, 2, ReadWrite, "Peripheral Chip Select", [
        Enum<"PCS_0", 0, "Transfer using LPSPI_PCS[0]">,
        Enum<"PCS_1", 1, "Transfer using LPSPI_PCS[1]">,
        Enum<"PCS_2", 2, "Transfer using LPSPI_PCS[2]">,
        Enum<"PCS_3", 3, "Transfer using LPSPI_PCS[3]">,
      ]>,
      Field<"PRESCALE", 27, 3, ReadWrite, "Prescaler Value", [
        Enum<"PRESCALE_0", 0, "Divide by 1">,
        Enum<"PRESCALE_1", 1, "Divide by 2">,
        Enum<"PRESCALE_2", 2, "Divide by 4">,
        Enum<"PRESCALE_3", 3, "Divide by 8">,
        Enum<"PRESCALE_4", 4, "Divide by 16">,
        Enum<"PRESCALE_5", 5, "Divide by 32">,
        Enum<"PRESCALE_6", 6, "Divide by 64">,
        Enum<"PRESCALE_7", 7, "Divide by 128">,
      ]>,
      Field<"CPHA", 30, 1, ReadWrite, "Clock Phase", [
        Enum<"CPHA_0", 0, "Data is captured on the leading edge of SCK and changed on the following edge of SCK">,
        Enum<"CPHA_1", 1, "Data is changed on the leading edge of SCK and captured on the following edge of SCK">,
      ]>,
      Field<"CPOL", 31, 1, ReadWrite, "Clock Polarity", [
        Enum<"CPOL_0", 0, "The inactive state value of SCK is low">,
        Enum<"CPOL_1", 1, "The inactive state value of SCK is high">,
      ]>,
    ], "Transmit Command Register">,
    Register<"TDR", 0x64, 32, [
      Field<"DATA", 0, 32, Write, "Transmit Data">,
    ], "Transmit Data Register">,
    Register<"RSR", 0x70, 32, [
      Field<"SOF", 0, 1, Read, "Start Of Frame", [
        Enum<"SOF_0", 0, "Subsequent data word received after LPSPI_PCS assertion">,
        Enum<"SOF_1", 1, "First data word received after LPSPI_PCS assertion">,
      ]>,
      Field<"RXEMPTY", 1, 1, Read, "RX FIFO Empty", [
        Enum<"RXEMPTY_0", 0, "RX FIFO is not empty">,
        Enum<"RXEMPTY_1", 1, "RX FIFO is empty">,
      ]>,
    ], "Receive Status Register">,
    Register<"RDR", 0x74, 32, [
      Field<"DATA", 0, 32, Read, "Receive Data">,
    ], "Receive Data Register">,
  ];
}

class LPSPI1Instance<string Name, int Base> : PeripheralInstance<Name, Base, LPSPI1Peripheral>;
def LPSPI1 : LPSPI1Instance<"LPSPI1", 0x40394000>;
def LPSPI2 : LPSPI1Instance<"LPSPI2", 0x40398000>;
def LPSPI3 : LPSPI1Instance<"LPSPI3", 0x4039c000>;
def LPSPI4 : LPSPI1Instance<"LPSPI4", 0x403a0000>;

#endif // _PERIPHERALS_LPSPI1_TD
