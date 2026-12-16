#ifndef _PERIPHERALS_LPI2C1_TD
#define _PERIPHERALS_LPI2C1_TD

include "base.td"

def LPI2C1Peripheral : PeripheralType<"LPI2C1", "LPI2C"> {
  let accessWidth = 32;
  let registers = [
    Register<"VERID", 0x0, 32, [
      Field<"FEATURE", 0, 16, Read, "Feature Specification Number", [
        Enum<"FEATURE_2", 2, "Master only, with standard feature set">,
        Enum<"FEATURE_3", 3, "Master and slave, with standard feature set">,
      ]>,
      Field<"MINOR", 16, 8, Read, "Minor Version Number">,
      Field<"MAJOR", 24, 8, Read, "Major Version Number">,
    ], "Version ID Register">,
    Register<"PARAM", 0x4, 32, [
      Field<"MTXFIFO", 0, 4, Read, "Master Transmit FIFO Size">,
      Field<"MRXFIFO", 8, 4, Read, "Master Receive FIFO Size">,
    ], "Parameter Register">,
    Register<"MCR", 0x10, 32, [
      Field<"MEN", 0, 1, ReadWrite, "Master Enable", [
        Enum<"MEN_0", 0, "Master logic is disabled">,
        Enum<"MEN_1", 1, "Master logic is enabled">,
      ]>,
      Field<"RST", 1, 1, ReadWrite, "Software Reset", [
        Enum<"RST_0", 0, "Master logic is not reset">,
        Enum<"RST_1", 1, "Master logic is reset">,
      ]>,
      Field<"DOZEN", 2, 1, ReadWrite, "Doze mode enable", [
        Enum<"DOZEN_0", 0, "Master is enabled in Doze mode">,
        Enum<"DOZEN_1", 1, "Master is disabled in Doze mode">,
      ]>,
      Field<"DBGEN", 3, 1, ReadWrite, "Debug Enable", [
        Enum<"DBGEN_0", 0, "Master is disabled in debug mode">,
        Enum<"DBGEN_1", 1, "Master is enabled in debug mode">,
      ]>,
      Field<"RTF", 8, 1, ReadWrite, "Reset Transmit FIFO", [
        Enum<"RTF_0", 0, "No effect">,
        Enum<"RTF_1", 1, "Transmit FIFO is reset">,
      ]>,
      Field<"RRF", 9, 1, ReadWrite, "Reset Receive FIFO", [
        Enum<"RRF_0", 0, "No effect">,
        Enum<"RRF_1", 1, "Receive FIFO is reset">,
      ]>,
    ], "Master Control Register">,
    Register<"MSR", 0x14, 32, [
      Field<"TDF", 0, 1, Read, "Transmit Data Flag", [
        Enum<"TDF_0", 0, "Transmit data is not requested">,
        Enum<"TDF_1", 1, "Transmit data is requested">,
      ]>,
      Field<"RDF", 1, 1, Read, "Receive Data Flag", [
        Enum<"RDF_0", 0, "Receive Data is not ready">,
        Enum<"RDF_1", 1, "Receive data is ready">,
      ]>,
      Field<"EPF", 8, 1, ReadWriteOneToClear, "End Packet Flag", [
        Enum<"EPF_0", 0, "Master has not generated a STOP or Repeated START condition">,
        Enum<"EPF_1", 1, "Master has generated a STOP or Repeated START condition">,
      ]>,
      Field<"SDF", 9, 1, ReadWriteOneToClear, "STOP Detect Flag", [
        Enum<"SDF_0", 0, "Master has not generated a STOP condition">,
        Enum<"SDF_1", 1, "Master has generated a STOP condition">,
      ]>,
      Field<"NDF", 10, 1, ReadWriteOneToClear, "NACK Detect Flag", [
        Enum<"NDF_0", 0, "Unexpected NACK was not detected">,
        Enum<"NDF_1", 1, "Unexpected NACK was detected">,
      ]>,
      Field<"ALF", 11, 1, ReadWriteOneToClear, "Arbitration Lost Flag", [
        Enum<"ALF_0", 0, "Master has not lost arbitration">,
        Enum<"ALF_1", 1, "Master has lost arbitration">,
      ]>,
      Field<"FEF", 12, 1, ReadWriteOneToClear, "FIFO Error Flag", [
        Enum<"FEF_0", 0, "No error">,
        Enum<"FEF_1", 1, "Master sending or receiving data without a START condition">,
      ]>,
      Field<"PLTF", 13, 1, ReadWriteOneToClear, "Pin Low Timeout Flag", [
        Enum<"PLTF_0", 0, "Pin low timeout has not occurred or is disabled">,
        Enum<"PLTF_1", 1, "Pin low timeout has occurred">,
      ]>,
      Field<"DMF", 14, 1, ReadWriteOneToClear, "Data Match Flag", [
        Enum<"DMF_0", 0, "Have not received matching data">,
        Enum<"DMF_1", 1, "Have received matching data">,
      ]>,
      Field<"MBF", 24, 1, Read, "Master Busy Flag", [
        Enum<"MBF_0", 0, "I2C Master is idle">,
        Enum<"MBF_1", 1, "I2C Master is busy">,
      ]>,
      Field<"BBF", 25, 1, Read, "Bus Busy Flag", [
        Enum<"BBF_0", 0, "I2C Bus is idle">,
        Enum<"BBF_1", 1, "I2C Bus is busy">,
      ]>,
    ], "Master Status Register">,
    Register<"MIER", 0x18, 32, [
      Field<"TDIE", 0, 1, ReadWrite, "Transmit Data Interrupt Enable", [
        Enum<"TDIE_0", 0, "Disabled">,
        Enum<"TDIE_1", 1, "Enabled">,
      ]>,
      Field<"RDIE", 1, 1, ReadWrite, "Receive Data Interrupt Enable", [
        Enum<"RDIE_0", 0, "Disabled">,
        Enum<"RDIE_1", 1, "Enabled">,
      ]>,
      Field<"EPIE", 8, 1, ReadWrite, "End Packet Interrupt Enable", [
        Enum<"EPIE_0", 0, "Disabled">,
        Enum<"EPIE_1", 1, "Enabled">,
      ]>,
      Field<"SDIE", 9, 1, ReadWrite, "STOP Detect Interrupt Enable", [
        Enum<"SDIE_0", 0, "Disabled">,
        Enum<"SDIE_1", 1, "Enabled">,
      ]>,
      Field<"NDIE", 10, 1, ReadWrite, "NACK Detect Interrupt Enable", [
        Enum<"NDIE_0", 0, "Disabled">,
        Enum<"NDIE_1", 1, "Enabled">,
      ]>,
      Field<"ALIE", 11, 1, ReadWrite, "Arbitration Lost Interrupt Enable", [
        Enum<"ALIE_0", 0, "Disabled">,
        Enum<"ALIE_1", 1, "Enabled">,
      ]>,
      Field<"FEIE", 12, 1, ReadWrite, "FIFO Error Interrupt Enable", [
        Enum<"FEIE_0", 0, "Enabled">,
        Enum<"FEIE_1", 1, "Disabled">,
      ]>,
      Field<"PLTIE", 13, 1, ReadWrite, "Pin Low Timeout Interrupt Enable", [
        Enum<"PLTIE_0", 0, "Disabled">,
        Enum<"PLTIE_1", 1, "Enabled">,
      ]>,
      Field<"DMIE", 14, 1, ReadWrite, "Data Match Interrupt Enable", [
        Enum<"DMIE_0", 0, "Disabled">,
        Enum<"DMIE_1", 1, "Enabled">,
      ]>,
    ], "Master Interrupt Enable Register">,
    Register<"MDER", 0x1c, 32, [
      Field<"TDDE", 0, 1, ReadWrite, "Transmit Data DMA Enable", [
        Enum<"TDDE_0", 0, "DMA request is disabled">,
        Enum<"TDDE_1", 1, "DMA request is enabled">,
      ]>,
      Field<"RDDE", 1, 1, ReadWrite, "Receive Data DMA Enable", [
        Enum<"RDDE_0", 0, "DMA request is disabled">,
        Enum<"RDDE_1", 1, "DMA request is enabled">,
      ]>,
    ], "Master DMA Enable Register">,
    Register<"MCFGR0", 0x20, 32, [
      Field<"HREN", 0, 1, ReadWrite, "Host Request Enable", [
        Enum<"HREN_0", 0, "Host request input is disabled">,
        Enum<"HREN_1", 1, "Host request input is enabled">,
      ]>,
      Field<"HRPOL", 1, 1, ReadWrite, "Host Request Polarity", [
        Enum<"HRPOL_0", 0, "Active low">,
        Enum<"HRPOL_1", 1, "Active high">,
      ]>,
      Field<"HRSEL", 2, 1, ReadWrite, "Host Request Select", [
        Enum<"HRSEL_0", 0, "Host request input is pin HREQ">,
        Enum<"HRSEL_1", 1, "Host request input is input trigger">,
      ]>,
      Field<"CIRFIFO", 8, 1, ReadWrite, "Circular FIFO Enable", [
        Enum<"CIRFIFO_0", 0, "Circular FIFO is disabled">,
        Enum<"CIRFIFO_1", 1, "Circular FIFO is enabled">,
      ]>,
      Field<"RDMO", 9, 1, ReadWrite, "Receive Data Match Only", [
        Enum<"RDMO_0", 0, "Received data is stored in the receive FIFO">,
        Enum<"RDMO_1", 1, "Received data is discarded unless the the Data Match Flag (MSR[DMF]) is set">,
      ]>,
    ], "Master Configuration Register 0">,
    Register<"MCFGR1", 0x24, 32, [
      Field<"PRESCALE", 0, 3, ReadWrite, "Prescaler", [
        Enum<"PRESCALE_0", 0, "Divide by 1">,
        Enum<"PRESCALE_1", 1, "Divide by 2">,
        Enum<"PRESCALE_2", 2, "Divide by 4">,
        Enum<"PRESCALE_3", 3, "Divide by 8">,
        Enum<"PRESCALE_4", 4, "Divide by 16">,
        Enum<"PRESCALE_5", 5, "Divide by 32">,
        Enum<"PRESCALE_6", 6, "Divide by 64">,
        Enum<"PRESCALE_7", 7, "Divide by 128">,
      ]>,
      Field<"AUTOSTOP", 8, 1, ReadWrite, "Automatic STOP Generation", [
        Enum<"AUTOSTOP_0", 0, "No effect">,
        Enum<"AUTOSTOP_1", 1, "STOP condition is automatically generated whenever the transmit FIFO is empty and the LPI2C master is busy">,
      ]>,
      Field<"IGNACK", 9, 1, ReadWrite, "IGNACK", [
        Enum<"IGNACK_0", 0, "LPI2C Master will receive ACK and NACK normally">,
        Enum<"IGNACK_1", 1, "LPI2C Master will treat a received NACK as if it (NACK) was an ACK">,
      ]>,
      Field<"TIMECFG", 10, 1, ReadWrite, "Timeout Configuration", [
        Enum<"TIMECFG_0", 0, "Pin Low Timeout Flag will set if SCL is low for longer than the configured timeout">,
        Enum<"TIMECFG_1", 1, "Pin Low Timeout Flag will set if either SCL or SDA is low for longer than the configured timeout">,
      ]>,
      Field<"MATCFG", 16, 3, ReadWrite, "Match Configuration", [
        Enum<"MATCFG_0", 0, "Match is disabled">,
        Enum<"MATCFG_2", 2, "Match is enabled (1st data word equals MATCH0 OR MATCH1)">,
        Enum<"MATCFG_3", 3, "Match is enabled (any data word equals MATCH0 OR MATCH1)">,
        Enum<"MATCFG_4", 4, "Match is enabled (1st data word equals MATCH0 AND 2nd data word equals MATCH1)">,
        Enum<"MATCFG_5", 5, "Match is enabled (any data word equals MATCH0 AND next data word equals MATCH1)">,
        Enum<"MATCFG_6", 6, "Match is enabled (1st data word AND MATCH1 equals MATCH0 AND MATCH1)">,
        Enum<"MATCFG_7", 7, "Match is enabled (any data word AND MATCH1 equals MATCH0 AND MATCH1)">,
      ]>,
      Field<"PINCFG", 24, 3, ReadWrite, "Pin Configuration", [
        Enum<"PINCFG_0", 0, "2-pin open drain mode">,
        Enum<"PINCFG_1", 1, "2-pin output only mode (ultra-fast mode)">,
        Enum<"PINCFG_2", 2, "2-pin push-pull mode">,
        Enum<"PINCFG_3", 3, "4-pin push-pull mode">,
        Enum<"PINCFG_4", 4, "2-pin open drain mode with separate LPI2C slave">,
        Enum<"PINCFG_5", 5, "2-pin output only mode (ultra-fast mode) with separate LPI2C slave">,
        Enum<"PINCFG_6", 6, "2-pin push-pull mode with separate LPI2C slave">,
        Enum<"PINCFG_7", 7, "4-pin push-pull mode (inverted outputs)">,
      ]>,
    ], "Master Configuration Register 1">,
    Register<"MCFGR2", 0x28, 32, [
      Field<"BUSIDLE", 0, 12, ReadWrite, "Bus Idle Timeout">,
      Field<"FILTSCL", 16, 4, ReadWrite, "Glitch Filter SCL">,
      Field<"FILTSDA", 24, 4, ReadWrite, "Glitch Filter SDA">,
    ], "Master Configuration Register 2">,
    Register<"MCFGR3", 0x2c, 32, [
      Field<"PINLOW", 8, 12, ReadWrite, "Pin Low Timeout">,
    ], "Master Configuration Register 3">,
    Register<"MDMR", 0x40, 32, [
      Field<"MATCH0", 0, 8, ReadWrite, "Match 0 Value">,
      Field<"MATCH1", 16, 8, ReadWrite, "Match 1 Value">,
    ], "Master Data Match Register">,
    Register<"MCCR0", 0x48, 32, [
      Field<"CLKLO", 0, 6, ReadWrite, "Clock Low Period">,
      Field<"CLKHI", 8, 6, ReadWrite, "Clock High Period">,
      Field<"SETHOLD", 16, 6, ReadWrite, "Setup Hold Delay">,
      Field<"DATAVD", 24, 6, ReadWrite, "Data Valid Delay">,
    ], "Master Clock Configuration Register 0">,
    Register<"MCCR1", 0x50, 32, [
      Field<"CLKLO", 0, 6, ReadWrite, "Clock Low Period">,
      Field<"CLKHI", 8, 6, ReadWrite, "Clock High Period">,
      Field<"SETHOLD", 16, 6, ReadWrite, "Setup Hold Delay">,
      Field<"DATAVD", 24, 6, ReadWrite, "Data Valid Delay">,
    ], "Master Clock Configuration Register 1">,
    Register<"MFCR", 0x58, 32, [
      Field<"TXWATER", 0, 2, ReadWrite, "Transmit FIFO Watermark">,
      Field<"RXWATER", 16, 2, ReadWrite, "Receive FIFO Watermark">,
    ], "Master FIFO Control Register">,
    Register<"MFSR", 0x5c, 32, [
      Field<"TXCOUNT", 0, 3, Read, "Transmit FIFO Count">,
      Field<"RXCOUNT", 16, 3, Read, "Receive FIFO Count">,
    ], "Master FIFO Status Register">,
    Register<"MTDR", 0x60, 32, [
      Field<"DATA", 0, 8, Write, "Transmit Data">,
      Field<"CMD", 8, 3, Write, "Command Data", [
        Enum<"CMD_0", 0, "Transmit DATA[7:0]">,
        Enum<"CMD_1", 1, "Receive (DATA[7:0] + 1) bytes">,
        Enum<"CMD_2", 2, "Generate STOP condition">,
        Enum<"CMD_3", 3, "Receive and discard (DATA[7:0] + 1) bytes">,
        Enum<"CMD_4", 4, "Generate (repeated) START and transmit address in DATA[7:0]">,
        Enum<"CMD_5", 5, "Generate (repeated) START and transmit address in DATA[7:0]. This transfer expects a NACK to be returned.">,
        Enum<"CMD_6", 6, "Generate (repeated) START and transmit address in DATA[7:0] using high speed mode">,
        Enum<"CMD_7", 7, "Generate (repeated) START and transmit address in DATA[7:0] using high speed mode. This transfer expects a NACK to be returned.">,
      ]>,
    ], "Master Transmit Data Register">,
    Register<"MRDR", 0x70, 32, [
      Field<"DATA", 0, 8, Read, "Receive Data">,
      Field<"RXEMPTY", 14, 1, Read, "RX Empty", [
        Enum<"RXEMPTY_0", 0, "Receive FIFO is not empty">,
        Enum<"RXEMPTY_1", 1, "Receive FIFO is empty">,
      ]>,
    ], "Master Receive Data Register">,
    Register<"SCR", 0x110, 32, [
      Field<"SEN", 0, 1, ReadWrite, "Slave Enable", [
        Enum<"SEN_0", 0, "I2C Slave mode is disabled">,
        Enum<"SEN_1", 1, "I2C Slave mode is enabled">,
      ]>,
      Field<"RST", 1, 1, ReadWrite, "Software Reset", [
        Enum<"RST_0", 0, "Slave mode logic is not reset">,
        Enum<"RST_1", 1, "Slave mode logic is reset">,
      ]>,
      Field<"FILTEN", 4, 1, ReadWrite, "Filter Enable", [
        Enum<"FILTEN_0", 0, "Disable digital filter and output delay counter for slave mode">,
        Enum<"FILTEN_1", 1, "Enable digital filter and output delay counter for slave mode">,
      ]>,
      Field<"FILTDZ", 5, 1, ReadWrite, "Filter Doze Enable", [
        Enum<"FILTDZ_0", 0, "Filter remains enabled in Doze mode">,
        Enum<"FILTDZ_1", 1, "Filter is disabled in Doze mode">,
      ]>,
      Field<"RTF", 8, 1, ReadWrite, "Reset Transmit FIFO", [
        Enum<"RTF_0", 0, "No effect">,
        Enum<"RTF_1", 1, "Transmit Data Register is now empty">,
      ]>,
      Field<"RRF", 9, 1, ReadWrite, "Reset Receive FIFO", [
        Enum<"RRF_0", 0, "No effect">,
        Enum<"RRF_1", 1, "Receive Data Register is now empty">,
      ]>,
    ], "Slave Control Register">,
    Register<"SSR", 0x114, 32, [
      Field<"TDF", 0, 1, Read, "Transmit Data Flag", [
        Enum<"TDF_0", 0, "Transmit data not requested">,
        Enum<"TDF_1", 1, "Transmit data is requested">,
      ]>,
      Field<"RDF", 1, 1, Read, "Receive Data Flag", [
        Enum<"RDF_0", 0, "Receive data is not ready">,
        Enum<"RDF_1", 1, "Receive data is ready">,
      ]>,
      Field<"AVF", 2, 1, Read, "Address Valid Flag", [
        Enum<"AVF_0", 0, "Address Status Register is not valid">,
        Enum<"AVF_1", 1, "Address Status Register is valid">,
      ]>,
      Field<"TAF", 3, 1, Read, "Transmit ACK Flag", [
        Enum<"TAF_0", 0, "Transmit ACK/NACK is not required">,
        Enum<"TAF_1", 1, "Transmit ACK/NACK is required">,
      ]>,
      Field<"RSF", 8, 1, ReadWriteOneToClear, "Repeated Start Flag", [
        Enum<"RSF_0", 0, "Slave has not detected a Repeated START condition">,
        Enum<"RSF_1", 1, "Slave has detected a Repeated START condition">,
      ]>,
      Field<"SDF", 9, 1, ReadWriteOneToClear, "STOP Detect Flag", [
        Enum<"SDF_0", 0, "Slave has not detected a STOP condition">,
        Enum<"SDF_1", 1, "Slave has detected a STOP condition">,
      ]>,
      Field<"BEF", 10, 1, ReadWriteOneToClear, "Bit Error Flag", [
        Enum<"BEF_0", 0, "Slave has not detected a bit error">,
        Enum<"BEF_1", 1, "Slave has detected a bit error">,
      ]>,
      Field<"FEF", 11, 1, ReadWriteOneToClear, "FIFO Error Flag", [
        Enum<"FEF_0", 0, "FIFO underflow or overflow was not detected">,
        Enum<"FEF_1", 1, "FIFO underflow or overflow was detected">,
      ]>,
      Field<"AM0F", 12, 1, Read, "Address Match 0 Flag", [
        Enum<"AM0F_0", 0, "Have not received an ADDR0 matching address">,
        Enum<"AM0F_1", 1, "Have received an ADDR0 matching address">,
      ]>,
      Field<"AM1F", 13, 1, Read, "Address Match 1 Flag", [
        Enum<"AM1F_0", 0, "Have not received an ADDR1 or ADDR0/ADDR1 range matching address">,
        Enum<"AM1F_1", 1, "Have received an ADDR1 or ADDR0/ADDR1 range matching address">,
      ]>,
      Field<"GCF", 14, 1, Read, "General Call Flag", [
        Enum<"GCF_0", 0, "Slave has not detected the General Call Address or the General Call Address is disabled">,
        Enum<"GCF_1", 1, "Slave has detected the General Call Address">,
      ]>,
      Field<"SARF", 15, 1, Read, "SMBus Alert Response Flag", [
        Enum<"SARF_0", 0, "SMBus Alert Response is disabled or not detected">,
        Enum<"SARF_1", 1, "SMBus Alert Response is enabled and detected">,
      ]>,
      Field<"SBF", 24, 1, Read, "Slave Busy Flag", [
        Enum<"SBF_0", 0, "I2C Slave is idle">,
        Enum<"SBF_1", 1, "I2C Slave is busy">,
      ]>,
      Field<"BBF", 25, 1, Read, "Bus Busy Flag", [
        Enum<"BBF_0", 0, "I2C Bus is idle">,
        Enum<"BBF_1", 1, "I2C Bus is busy">,
      ]>,
    ], "Slave Status Register">,
    Register<"SIER", 0x118, 32, [
      Field<"TDIE", 0, 1, ReadWrite, "Transmit Data Interrupt Enable", [
        Enum<"TDIE_0", 0, "Disabled">,
        Enum<"TDIE_1", 1, "Enabled">,
      ]>,
      Field<"RDIE", 1, 1, ReadWrite, "Receive Data Interrupt Enable", [
        Enum<"RDIE_0", 0, "Disabled">,
        Enum<"RDIE_1", 1, "Enabled">,
      ]>,
      Field<"AVIE", 2, 1, ReadWrite, "Address Valid Interrupt Enable", [
        Enum<"AVIE_0", 0, "Disabled">,
        Enum<"AVIE_1", 1, "Enabled">,
      ]>,
      Field<"TAIE", 3, 1, ReadWrite, "Transmit ACK Interrupt Enable", [
        Enum<"TAIE_0", 0, "Disabled">,
        Enum<"TAIE_1", 1, "Enabled">,
      ]>,
      Field<"RSIE", 8, 1, ReadWrite, "Repeated Start Interrupt Enable", [
        Enum<"RSIE_0", 0, "Disabled">,
        Enum<"RSIE_1", 1, "Enabled">,
      ]>,
      Field<"SDIE", 9, 1, ReadWrite, "STOP Detect Interrupt Enable", [
        Enum<"SDIE_0", 0, "Disabled">,
        Enum<"SDIE_1", 1, "Enabled">,
      ]>,
      Field<"BEIE", 10, 1, ReadWrite, "Bit Error Interrupt Enable", [
        Enum<"BEIE_0", 0, "Disabled">,
        Enum<"BEIE_1", 1, "Enabled">,
      ]>,
      Field<"FEIE", 11, 1, ReadWrite, "FIFO Error Interrupt Enable", [
        Enum<"FEIE_0", 0, "Disabled">,
        Enum<"FEIE_1", 1, "Enabled">,
      ]>,
      Field<"AM0IE", 12, 1, ReadWrite, "Address Match 0 Interrupt Enable", [
        Enum<"AM0IE_0", 0, "Enabled">,
        Enum<"AM0IE_1", 1, "Disabled">,
      ]>,
      Field<"AM1F", 13, 1, ReadWrite, "Address Match 1 Interrupt Enable", [
        Enum<"AM1F_0", 0, "Disabled">,
        Enum<"AM1F_1", 1, "Enabled">,
      ]>,
      Field<"GCIE", 14, 1, ReadWrite, "General Call Interrupt Enable", [
        Enum<"GCIE_0", 0, "Disabled">,
        Enum<"GCIE_1", 1, "Enabled">,
      ]>,
      Field<"SARIE", 15, 1, ReadWrite, "SMBus Alert Response Interrupt Enable", [
        Enum<"SARIE_0", 0, "Disabled">,
        Enum<"SARIE_1", 1, "Enabled">,
      ]>,
    ], "Slave Interrupt Enable Register">,
    Register<"SDER", 0x11c, 32, [
      Field<"TDDE", 0, 1, ReadWrite, "Transmit Data DMA Enable", [
        Enum<"TDDE_0", 0, "DMA request is disabled">,
        Enum<"TDDE_1", 1, "DMA request is enabled">,
      ]>,
      Field<"RDDE", 1, 1, ReadWrite, "Receive Data DMA Enable", [
        Enum<"RDDE_0", 0, "DMA request is disabled">,
        Enum<"RDDE_1", 1, "DMA request is enabled">,
      ]>,
      Field<"AVDE", 2, 1, ReadWrite, "Address Valid DMA Enable", [
        Enum<"AVDE_0", 0, "DMA request is disabled">,
        Enum<"AVDE_1", 1, "DMA request is enabled">,
      ]>,
    ], "Slave DMA Enable Register">,
    Register<"SCFGR1", 0x124, 32, [
      Field<"ADRSTALL", 0, 1, ReadWrite, "Address SCL Stall", [
        Enum<"ADRSTALL_0", 0, "Clock stretching is disabled">,
        Enum<"ADRSTALL_1", 1, "Clock stretching is enabled">,
      ]>,
      Field<"RXSTALL", 1, 1, ReadWrite, "RX SCL Stall", [
        Enum<"RXSTALL_0", 0, "Clock stretching is disabled">,
        Enum<"RXSTALL_1", 1, "Clock stretching is enabled">,
      ]>,
      Field<"TXDSTALL", 2, 1, ReadWrite, "TX Data SCL Stall", [
        Enum<"TXDSTALL_0", 0, "Clock stretching is disabled">,
        Enum<"TXDSTALL_1", 1, "Clock stretching is enabled">,
      ]>,
      Field<"ACKSTALL", 3, 1, ReadWrite, "ACK SCL Stall", [
        Enum<"ACKSTALL_0", 0, "Clock stretching is disabled">,
        Enum<"ACKSTALL_1", 1, "Clock stretching is enabled">,
      ]>,
      Field<"GCEN", 8, 1, ReadWrite, "General Call Enable", [
        Enum<"GCEN_0", 0, "General Call address is disabled">,
        Enum<"GCEN_1", 1, "General Call address is enabled">,
      ]>,
      Field<"SAEN", 9, 1, ReadWrite, "SMBus Alert Enable", [
        Enum<"SAEN_0", 0, "Disables match on SMBus Alert">,
        Enum<"SAEN_1", 1, "Enables match on SMBus Alert">,
      ]>,
      Field<"TXCFG", 10, 1, ReadWrite, "Transmit Flag Configuration", [
        Enum<"TXCFG_0", 0, "Transmit Data Flag will only assert during a slave-transmit transfer when the Transmit Data register is empty">,
        Enum<"TXCFG_1", 1, "Transmit Data Flag will assert whenever the Transmit Data register is empty">,
      ]>,
      Field<"RXCFG", 11, 1, ReadWrite, "Receive Data Configuration", [
        Enum<"RXCFG_0", 0, "Reading the Receive Data register will return received data and clear the Receive Data flag (MSR[RDF]).">,
        Enum<"RXCFG_1", 1, "Reading the Receive Data register when the Address Valid flag (SSR[AVF])is set, will return the Address Status register and clear the Address Valid flag. Reading the Receive Data register when the Address Valid flag is clear, will return received data and clear the Receive Data flag (MSR[RDF]).">,
      ]>,
      Field<"IGNACK", 12, 1, ReadWrite, "Ignore NACK", [
        Enum<"IGNACK_0", 0, "Slave will end transfer when NACK is detected">,
        Enum<"IGNACK_1", 1, "Slave will not end transfer when NACK detected">,
      ]>,
      Field<"HSMEN", 13, 1, ReadWrite, "High Speed Mode Enable", [
        Enum<"HSMEN_0", 0, "Disables detection of HS-mode master code">,
        Enum<"HSMEN_1", 1, "Enables detection of HS-mode master code">,
      ]>,
      Field<"ADDRCFG", 16, 3, ReadWrite, "Address Configuration", [
        Enum<"ADDRCFG_0", 0, "Address match 0 (7-bit)">,
        Enum<"ADDRCFG_1", 1, "Address match 0 (10-bit)">,
        Enum<"ADDRCFG_2", 2, "Address match 0 (7-bit) or Address match 1 (7-bit)">,
        Enum<"ADDRCFG_3", 3, "Address match 0 (10-bit) or Address match 1 (10-bit)">,
        Enum<"ADDRCFG_4", 4, "Address match 0 (7-bit) or Address match 1 (10-bit)">,
        Enum<"ADDRCFG_5", 5, "Address match 0 (10-bit) or Address match 1 (7-bit)">,
        Enum<"ADDRCFG_6", 6, "From Address match 0 (7-bit) to Address match 1 (7-bit)">,
        Enum<"ADDRCFG_7", 7, "From Address match 0 (10-bit) to Address match 1 (10-bit)">,
      ]>,
    ], "Slave Configuration Register 1">,
    Register<"SCFGR2", 0x128, 32, [
      Field<"CLKHOLD", 0, 4, ReadWrite, "Clock Hold Time">,
      Field<"DATAVD", 8, 6, ReadWrite, "Data Valid Delay">,
      Field<"FILTSCL", 16, 4, ReadWrite, "Glitch Filter SCL">,
      Field<"FILTSDA", 24, 4, ReadWrite, "Glitch Filter SDA">,
    ], "Slave Configuration Register 2">,
    Register<"SAMR", 0x140, 32, [
      Field<"ADDR0", 1, 10, ReadWrite, "Address 0 Value">,
      Field<"ADDR1", 17, 10, ReadWrite, "Address 1 Value">,
    ], "Slave Address Match Register">,
    Register<"SASR", 0x150, 32, [
      Field<"RADDR", 0, 11, Read, "Received Address">,
      Field<"ANV", 14, 1, Read, "Address Not Valid", [
        Enum<"ANV_0", 0, "Received Address (RADDR) is valid">,
        Enum<"ANV_1", 1, "Received Address (RADDR) is not valid">,
      ]>,
    ], "Slave Address Status Register">,
    Register<"STAR", 0x154, 32, [
      Field<"TXNACK", 0, 1, ReadWrite, "Transmit NACK", [
        Enum<"TXNACK_0", 0, "Write a Transmit ACK for each received word">,
        Enum<"TXNACK_1", 1, "Write a Transmit NACK for each received word">,
      ]>,
    ], "Slave Transmit ACK Register">,
    Register<"STDR", 0x160, 32, [
      Field<"DATA", 0, 8, Write, "Transmit Data">,
    ], "Slave Transmit Data Register">,
    Register<"SRDR", 0x170, 32, [
      Field<"DATA", 0, 8, Read, "Receive Data">,
      Field<"RXEMPTY", 14, 1, Read, "RX Empty", [
        Enum<"RXEMPTY_0", 0, "The Receive Data Register is not empty">,
        Enum<"RXEMPTY_1", 1, "The Receive Data Register is empty">,
      ]>,
      Field<"SOF", 15, 1, Read, "Start Of Frame", [
        Enum<"SOF_0", 0, "Indicates this is not the first data word since a (repeated) START or STOP condition">,
        Enum<"SOF_1", 1, "Indicates this is the first data word since a (repeated) START or STOP condition">,
      ]>,
    ], "Slave Receive Data Register">,
  ];
}

class LPI2C1Instance<string Name, int Base> : PeripheralInstance<Name, Base, LPI2C1Peripheral>;
def LPI2C1 : LPI2C1Instance<"LPI2C1", 0x403f0000>;
def LPI2C2 : LPI2C1Instance<"LPI2C2", 0x403f4000>;
def LPI2C3 : LPI2C1Instance<"LPI2C3", 0x403f8000>;
def LPI2C4 : LPI2C1Instance<"LPI2C4", 0x403fc000>;

#endif // _PERIPHERALS_LPI2C1_TD
