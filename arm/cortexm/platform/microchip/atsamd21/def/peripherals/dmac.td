#ifndef _PERIPHERALS_ATSAMD21_DMAC_TD
#define _PERIPHERALS_ATSAMD21_DMAC_TD

include "base.td"

def DMAC_DMAC_DESCRIPTORPeripheral : PeripheralType<"DMAC_DESCRIPTOR", "Direct Memory Access Controller"> {
  let registers = [
    Register<"BTCTRL", 0x0, 16, [
      Field<"VALID", 0, 1, ReadWrite, "Descriptor Valid">,
      Field<"EVOSEL", 1, 2, ReadWrite, "Event Output Selection", [
        Enum<"DISABLE", 0, "Event generation disabled">,
        Enum<"BLOCK", 1, "Event strobe when block transfer complete">,
        Enum<"BEAT", 3, "Event strobe when beat transfer complete">,
      ]>,
      Field<"BLOCKACT", 3, 2, ReadWrite, "Block Action", [
        Enum<"NOACT", 0, "Channel will be disabled if it is the last block transfer in the transaction">,
        Enum<"INT", 1, "Channel will be disabled if it is the last block transfer in the transaction and block interrupt">,
        Enum<"SUSPEND", 2, "Channel suspend operation is completed">,
        Enum<"BOTH", 3, "Both channel suspend operation and block interrupt">,
      ]>,
      Field<"BEATSIZE", 8, 2, ReadWrite, "Beat Size", [
        Enum<"BYTE", 0, "8-bit bus transfer">,
        Enum<"HWORD", 1, "16-bit bus transfer">,
        Enum<"WORD", 2, "32-bit bus transfer">,
      ]>,
      Field<"SRCINC", 10, 1, ReadWrite, "Source Address Increment Enable">,
      Field<"DSTINC", 11, 1, ReadWrite, "Destination Address Increment Enable">,
      Field<"STEPSEL", 12, 1, ReadWrite, "Step Selection", [
        Enum<"DST", 0, "Step size settings apply to the destination address">,
        Enum<"SRC", 1, "Step size settings apply to the source address">,
      ]>,
      Field<"STEPSIZE", 13, 3, ReadWrite, "Address Increment Step Size", [
        Enum<"X1", 0, "Next ADDR = ADDR + (1<<BEATSIZE) * 1">,
        Enum<"X2", 1, "Next ADDR = ADDR + (1<<BEATSIZE) * 2">,
        Enum<"X4", 2, "Next ADDR = ADDR + (1<<BEATSIZE) * 4">,
        Enum<"X8", 3, "Next ADDR = ADDR + (1<<BEATSIZE) * 8">,
        Enum<"X16", 4, "Next ADDR = ADDR + (1<<BEATSIZE) * 16">,
        Enum<"X32", 5, "Next ADDR = ADDR + (1<<BEATSIZE) * 32">,
        Enum<"X64", 6, "Next ADDR = ADDR + (1<<BEATSIZE) * 64">,
        Enum<"X128", 7, "Next ADDR = ADDR + (1<<BEATSIZE) * 128">,
      ]>,
    ], "Block Transfer Control">,
    Register<"BTCNT", 0x2, 16, [
      Field<"BTCNT", 0, 16, ReadWrite, "Block Transfer Count">,
    ], "Block Transfer Count">,
    Register<"SRCADDR", 0x4, 32, [
      Field<"SRCADDR", 0, 32, ReadWrite, "Transfer Source Address">,
    ], "Block Transfer Source Address">,
    Register<"DSTADDR", 0x8, 32, [
      Field<"DSTADDR", 0, 32, ReadWrite, "Transfer Destination Address">,
    ], "Block Transfer Destination Address">,
    Register<"DESCADDR", 0xc, 32, [
      Field<"DESCADDR", 0, 32, ReadWrite, "Next Descriptor Address">,
    ], "Next Descriptor Address">,
  ];
}

def DMACPeripheral : PeripheralType<"DMAC", "Direct Memory Access Controller"> {
  let registers = [
    Register<"CTRL", 0x0, 16, [
      Field<"SWRST", 0, 1, ReadWriteOneToSet, "Software Reset">,
      Field<"DMAENABLE", 1, 1, ReadWrite, "DMA Enable">,
      Field<"CRCENABLE", 2, 1, ReadWrite, "CRC Enable">,
      Field<"LVLEN0", 8, 1, ReadWrite, "Priority Level 0 Enable">,
      Field<"LVLEN1", 9, 1, ReadWrite, "Priority Level 1 Enable">,
      Field<"LVLEN2", 10, 1, ReadWrite, "Priority Level 2 Enable">,
      Field<"LVLEN3", 11, 1, ReadWrite, "Priority Level 3 Enable">,
    ], "Control">,
    Register<"CRCCTRL", 0x2, 16, [
      Field<"CRCBEATSIZE", 0, 2, ReadWrite, "CRC Beat Size", [
        Enum<"BYTE", 0, "8-bit bus transfer">,
        Enum<"HWORD", 1, "16-bit bus transfer">,
        Enum<"WORD", 2, "32-bit bus transfer">,
      ]>,
      Field<"CRCPOLY", 2, 2, ReadWrite, "CRC Polynomial Type", [
        Enum<"CRC16", 0, "CRC-16 (CRC-CCITT)">,
        Enum<"CRC32", 1, "CRC32 (IEEE 802.3)">,
      ]>,
      Field<"CRCSRC", 8, 6, ReadWrite, "CRC Input Source", [
        Enum<"NOACT", 0, "No action">,
        Enum<"IO", 1, "I/O interface">,
      ]>,
    ], "CRC Control">,
    Register<"CRCDATAIN", 0x4, 32, [
      Field<"CRCDATAIN", 0, 32, ReadWrite, "CRC Data Input">,
    ], "CRC Data Input">,
    Register<"CRCCHKSUM", 0x8, 32, [
      Field<"CRCCHKSUM", 0, 32, ReadWrite, "CRC Checksum">,
    ], "CRC Checksum">,
    Register<"CRCSTATUS", 0xc, 8, [
      Field<"CRCBUSY", 0, 1, ReadWriteOneToClear, "CRC Module Busy">,
      Field<"CRCZERO", 1, 1, Read, "CRC Zero">,
    ], "CRC Status">,
    Register<"DBGCTRL", 0xd, 8, [
      Field<"DBGRUN", 0, 1, ReadWrite, "Debug Run">,
    ], "Debug Control">,
    Register<"QOSCTRL", 0xe, 8, [
      Field<"WRBQOS", 0, 2, ReadWrite, "Write-Back Quality of Service", [
        Enum<"DISABLE", 0, "Background (no sensitive operation)">,
        Enum<"LOW", 1, "Sensitive Bandwidth">,
        Enum<"MEDIUM", 2, "Sensitive Latency">,
        Enum<"HIGH", 3, "Critical Latency">,
      ]>,
      Field<"FQOS", 2, 2, ReadWrite, "Fetch Quality of Service", [
        Enum<"DISABLE", 0, "Background (no sensitive operation)">,
        Enum<"LOW", 1, "Sensitive Bandwidth">,
        Enum<"MEDIUM", 2, "Sensitive Latency">,
        Enum<"HIGH", 3, "Critical Latency">,
      ]>,
      Field<"DQOS", 4, 2, ReadWrite, "Data Transfer Quality of Service", [
        Enum<"DISABLE", 0, "Background (no sensitive operation)">,
        Enum<"LOW", 1, "Sensitive Bandwidth">,
        Enum<"MEDIUM", 2, "Sensitive Latency">,
        Enum<"HIGH", 3, "Critical Latency">,
      ]>,
    ], "QOS Control">,
    Register<"SWTRIGCTRL", 0x10, 32, [
      Field<"SWTRIG0", 0, 1, ReadWrite, "Channel 0 Software Trigger">,
      Field<"SWTRIG1", 1, 1, ReadWrite, "Channel 1 Software Trigger">,
      Field<"SWTRIG2", 2, 1, ReadWrite, "Channel 2 Software Trigger">,
      Field<"SWTRIG3", 3, 1, ReadWrite, "Channel 3 Software Trigger">,
      Field<"SWTRIG4", 4, 1, ReadWrite, "Channel 4 Software Trigger">,
      Field<"SWTRIG5", 5, 1, ReadWrite, "Channel 5 Software Trigger">,
      Field<"SWTRIG6", 6, 1, ReadWrite, "Channel 6 Software Trigger">,
      Field<"SWTRIG7", 7, 1, ReadWrite, "Channel 7 Software Trigger">,
      Field<"SWTRIG8", 8, 1, ReadWrite, "Channel 8 Software Trigger">,
      Field<"SWTRIG9", 9, 1, ReadWrite, "Channel 9 Software Trigger">,
      Field<"SWTRIG10", 10, 1, ReadWrite, "Channel 10 Software Trigger">,
      Field<"SWTRIG11", 11, 1, ReadWrite, "Channel 11 Software Trigger">,
    ], "Software Trigger Control">,
    Register<"PRICTRL0", 0x14, 32, [
      Field<"LVLPRI0", 0, 4, ReadWrite, "Level 0 Channel Priority Number">,
      Field<"RRLVLEN0", 7, 1, ReadWrite, "Level 0 Round-Robin Scheduling Enable">,
      Field<"LVLPRI1", 8, 4, ReadWrite, "Level 1 Channel Priority Number">,
      Field<"RRLVLEN1", 15, 1, ReadWrite, "Level 1 Round-Robin Scheduling Enable">,
      Field<"LVLPRI2", 16, 4, ReadWrite, "Level 2 Channel Priority Number">,
      Field<"RRLVLEN2", 23, 1, ReadWrite, "Level 2 Round-Robin Scheduling Enable">,
      Field<"LVLPRI3", 24, 4, ReadWrite, "Level 3 Channel Priority Number">,
      Field<"RRLVLEN3", 31, 1, ReadWrite, "Level 3 Round-Robin Scheduling Enable">,
    ], "Priority Control 0">,
    Register<"INTPEND", 0x20, 16, [
      Field<"ID", 0, 4, ReadWrite, "Channel ID">,
      Field<"TERR", 8, 1, ReadWriteOneToClear, "Transfer Error">,
      Field<"TCMPL", 9, 1, ReadWriteOneToClear, "Transfer Complete">,
      Field<"SUSP", 10, 1, ReadWriteOneToClear, "Channel Suspend">,
      Field<"FERR", 13, 1, Read, "Fetch Error">,
      Field<"BUSY", 14, 1, Read, "Busy">,
      Field<"PEND", 15, 1, Read, "Pending">,
    ], "Interrupt Pending">,
    Register<"INTSTATUS", 0x24, 32, [
      Field<"CHINT0", 0, 1, ReadOnly, "Channel 0 Pending Interrupt">,
      Field<"CHINT1", 1, 1, ReadOnly, "Channel 1 Pending Interrupt">,
      Field<"CHINT2", 2, 1, ReadOnly, "Channel 2 Pending Interrupt">,
      Field<"CHINT3", 3, 1, ReadOnly, "Channel 3 Pending Interrupt">,
      Field<"CHINT4", 4, 1, ReadOnly, "Channel 4 Pending Interrupt">,
      Field<"CHINT5", 5, 1, ReadOnly, "Channel 5 Pending Interrupt">,
      Field<"CHINT6", 6, 1, ReadOnly, "Channel 6 Pending Interrupt">,
      Field<"CHINT7", 7, 1, ReadOnly, "Channel 7 Pending Interrupt">,
      Field<"CHINT8", 8, 1, ReadOnly, "Channel 8 Pending Interrupt">,
      Field<"CHINT9", 9, 1, ReadOnly, "Channel 9 Pending Interrupt">,
      Field<"CHINT10", 10, 1, ReadOnly, "Channel 10 Pending Interrupt">,
      Field<"CHINT11", 11, 1, ReadOnly, "Channel 11 Pending Interrupt">,
    ], "Interrupt Status">,
    Register<"BUSYCH", 0x28, 32, [
      Field<"BUSYCH0", 0, 1, ReadOnly, "Busy Channel 0">,
      Field<"BUSYCH1", 1, 1, ReadOnly, "Busy Channel 1">,
      Field<"BUSYCH2", 2, 1, ReadOnly, "Busy Channel 2">,
      Field<"BUSYCH3", 3, 1, ReadOnly, "Busy Channel 3">,
      Field<"BUSYCH4", 4, 1, ReadOnly, "Busy Channel 4">,
      Field<"BUSYCH5", 5, 1, ReadOnly, "Busy Channel 5">,
      Field<"BUSYCH6", 6, 1, ReadOnly, "Busy Channel 6">,
      Field<"BUSYCH7", 7, 1, ReadOnly, "Busy Channel 7">,
      Field<"BUSYCH8", 8, 1, ReadOnly, "Busy Channel 8">,
      Field<"BUSYCH9", 9, 1, ReadOnly, "Busy Channel 9">,
      Field<"BUSYCH10", 10, 1, ReadOnly, "Busy Channel 10">,
      Field<"BUSYCH11", 11, 1, ReadOnly, "Busy Channel 11">,
    ], "Busy Channels">,
    Register<"PENDCH", 0x2c, 32, [
      Field<"PENDCH0", 0, 1, ReadOnly, "Pending Channel 0">,
      Field<"PENDCH1", 1, 1, ReadOnly, "Pending Channel 1">,
      Field<"PENDCH2", 2, 1, ReadOnly, "Pending Channel 2">,
      Field<"PENDCH3", 3, 1, ReadOnly, "Pending Channel 3">,
      Field<"PENDCH4", 4, 1, ReadOnly, "Pending Channel 4">,
      Field<"PENDCH5", 5, 1, ReadOnly, "Pending Channel 5">,
      Field<"PENDCH6", 6, 1, ReadOnly, "Pending Channel 6">,
      Field<"PENDCH7", 7, 1, ReadOnly, "Pending Channel 7">,
      Field<"PENDCH8", 8, 1, ReadOnly, "Pending Channel 8">,
      Field<"PENDCH9", 9, 1, ReadOnly, "Pending Channel 9">,
      Field<"PENDCH10", 10, 1, ReadOnly, "Pending Channel 10">,
      Field<"PENDCH11", 11, 1, ReadOnly, "Pending Channel 11">,
    ], "Pending Channels">,
    Register<"ACTIVE", 0x30, 32, [
      Field<"LVLEX0", 0, 1, ReadOnly, "Level 0 Channel Trigger Request Executing">,
      Field<"LVLEX1", 1, 1, ReadOnly, "Level 1 Channel Trigger Request Executing">,
      Field<"LVLEX2", 2, 1, ReadOnly, "Level 2 Channel Trigger Request Executing">,
      Field<"LVLEX3", 3, 1, ReadOnly, "Level 3 Channel Trigger Request Executing">,
      Field<"ID", 8, 5, ReadOnly, "Active Channel ID">,
      Field<"ABUSY", 15, 1, ReadOnly, "Active Channel Busy">,
      Field<"BTCNT", 16, 16, ReadOnly, "Active Channel Block Transfer Count">,
    ], "Active Channel and Levels">,
    Register<"BASEADDR", 0x34, 32, [
      Field<"BASEADDR", 0, 32, ReadWrite, "Descriptor Memory Base Address">,
    ], "Descriptor Memory Section Base Address">,
    Register<"WRBADDR", 0x38, 32, [
      Field<"WRBADDR", 0, 32, ReadWrite, "Write-Back Memory Base Address">,
    ], "Write-Back Memory Section Base Address">,
    Register<"CHID", 0x3f, 8, [
      Field<"ID", 0, 4, ReadWrite, "Channel ID">,
    ], "Channel ID">,
    Register<"CHCTRLA", 0x40, 8, [
      Field<"SWRST", 0, 1, ReadWriteOneToSet, "Channel Software Reset">,
      Field<"ENABLE", 1, 1, ReadWrite, "Channel Enable">,
    ], "Channel Control A">,
    Register<"CHCTRLB", 0x44, 32, [
      Field<"EVACT", 0, 3, ReadWrite, "Event Input Action", [
        Enum<"NOACT", 0, "No action">,
        Enum<"TRIG", 1, "Transfer and periodic transfer trigger">,
        Enum<"CTRIG", 2, "Conditional transfer trigger">,
        Enum<"CBLOCK", 3, "Conditional block transfer">,
        Enum<"SUSPEND", 4, "Channel suspend operation">,
        Enum<"RESUME", 5, "Channel resume operation">,
        Enum<"SSKIP", 6, "Skip next block suspend action">,
      ]>,
      Field<"EVIE", 3, 1, ReadWrite, "Channel Event Input Enable">,
      Field<"EVOE", 4, 1, ReadWrite, "Channel Event Output Enable">,
      Field<"LVL", 5, 2, ReadWrite, "Channel Arbitration Level", [
        Enum<"LVL0", 0, "Channel Priority Level 0">,
        Enum<"LVL1", 1, "Channel Priority Level 1">,
        Enum<"LVL2", 2, "Channel Priority Level 2">,
        Enum<"LVL3", 3, "Channel Priority Level 3">,
      ]>,
      Field<"TRIGSRC", 8, 6, ReadWrite, "Trigger Source", [
        Enum<"DISABLE", 0, "Only software/event triggers">,
      ]>,
      Field<"TRIGACT", 22, 2, ReadWrite, "Trigger Action", [
        Enum<"BLOCK", 0, "One trigger required for each block transfer">,
        Enum<"BEAT", 2, "One trigger required for each beat transfer">,
        Enum<"TRANSACTION", 3, "One trigger required for each transaction">,
      ]>,
      Field<"CMD", 24, 2, ReadWrite, "Software Command", [
        Enum<"NOACT", 0, "No action">,
        Enum<"SUSPEND", 1, "Channel suspend operation">,
        Enum<"RESUME", 2, "Channel resume operation">,
      ]>,
    ], "Channel Control B">,
    Register<"CHINTENCLR", 0x4c, 8, [
      Field<"TERR", 0, 1, ReadWriteOneToClear, "Channel Transfer Error Interrupt Enable">,
      Field<"TCMPL", 1, 1, ReadWriteOneToClear, "Channel Transfer Complete Interrupt Enable">,
      Field<"SUSP", 2, 1, ReadWriteOneToClear, "Channel Suspend Interrupt Enable">,
    ], "Channel Interrupt Enable Clear">,
    Register<"CHINTENSET", 0x4d, 8, [
      Field<"TERR", 0, 1, ReadWriteOneToSet, "Channel Transfer Error Interrupt Enable">,
      Field<"TCMPL", 1, 1, ReadWriteOneToSet, "Channel Transfer Complete Interrupt Enable">,
      Field<"SUSP", 2, 1, ReadWriteOneToSet, "Channel Suspend Interrupt Enable">,
    ], "Channel Interrupt Enable Set">,
    Register<"CHINTFLAG", 0x4e, 8, [
      Field<"TERR", 0, 1, ReadWriteOneToClear, "Channel Transfer Error">,
      Field<"TCMPL", 1, 1, ReadWriteOneToClear, "Channel Transfer Complete">,
      Field<"SUSP", 2, 1, ReadWriteOneToClear, "Channel Suspend">,
    ], "Channel Interrupt Flag Status and Clear">,
    Register<"CHSTATUS", 0x4f, 8, [
      Field<"PEND", 0, 1, ReadOnly, "Channel Pending">,
      Field<"BUSY", 1, 1, ReadOnly, "Channel Busy">,
      Field<"FERR", 2, 1, ReadOnly, "Channel Fetch Error">,
    ], "Channel Status">,
  ];
}

def DMAC : PeripheralInstance<"DMAC", 0x41004800, DMACPeripheral>;

#endif // _PERIPHERALS_ATSAMD21_DMAC_TD
