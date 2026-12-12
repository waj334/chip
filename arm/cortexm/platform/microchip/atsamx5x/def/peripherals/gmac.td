#ifndef _PERIPHERALS_ATSAMX5X_GMAC_TD
#define _PERIPHERALS_ATSAMX5X_GMAC_TD

include "base.td"

def GMAC_SAPeripheral : PeripheralType<"SA", ""> {
  let size = 8;
  let registers = [
    Register<"SAB", 0x0, 32, [
      Field<"ADDR", 0, 32, ReadWrite, "Specific Address 1">,
    ], "Specific Address Bottom [31:0] Register">,
    Register<"SAT", 0x4, 32, [
      Field<"ADDR", 0, 16, ReadWrite, "Specific Address 1">,
    ], "Specific Address Top [47:32] Register">,
  ];
}

def GMACPeripheral : PeripheralType<"GMAC", "Ethernet MAC"> {
  let subgroups = [
    PeripheralSubgroup<"SA", 0x88, 4, GMAC_SAPeripheral, 8>,
  ];
  let registers = [
    Register<"NCR", 0x0, 32, [
      Field<"LBL", 1, 1, ReadWrite, "Loop Back Local">,
      Field<"RXEN", 2, 1, ReadWrite, "Receive Enable">,
      Field<"TXEN", 3, 1, ReadWrite, "Transmit Enable">,
      Field<"MPE", 4, 1, ReadWrite, "Management Port Enable">,
      Field<"CLRSTAT", 5, 1, ReadWrite, "Clear Statistics Registers">,
      Field<"INCSTAT", 6, 1, ReadWrite, "Increment Statistics Registers">,
      Field<"WESTAT", 7, 1, ReadWrite, "Write Enable for Statistics Registers">,
      Field<"BP", 8, 1, ReadWrite, "Back pressure">,
      Field<"TSTART", 9, 1, ReadWrite, "Start Transmission">,
      Field<"THALT", 10, 1, ReadWrite, "Transmit Halt">,
      Field<"TXPF", 11, 1, ReadWrite, "Transmit Pause Frame">,
      Field<"TXZQPF", 12, 1, ReadWrite, "Transmit Zero Quantum Pause Frame">,
      Field<"SRTSM", 15, 1, ReadWrite, "Store Receive Time Stamp to Memory">,
      Field<"ENPBPR", 16, 1, ReadWrite, "Enable PFC Priority-based Pause Reception">,
      Field<"TXPBPF", 17, 1, ReadWrite, "Transmit PFC Priority-based Pause Frame">,
      Field<"FNP", 18, 1, ReadWrite, "Flush Next Packet">,
      Field<"LPI", 19, 1, ReadWrite, "Low Power Idle Enable">,
    ], "Network Control Register">,
    Register<"NCFGR", 0x4, 32, [
      Field<"SPD", 0, 1, ReadWrite, "Speed">,
      Field<"FD", 1, 1, ReadWrite, "Full Duplex">,
      Field<"DNVLAN", 2, 1, ReadWrite, "Discard Non-VLAN FRAMES">,
      Field<"JFRAME", 3, 1, ReadWrite, "Jumbo Frame Size">,
      Field<"CAF", 4, 1, ReadWrite, "Copy All Frames">,
      Field<"NBC", 5, 1, ReadWrite, "No Broadcast">,
      Field<"MTIHEN", 6, 1, ReadWrite, "Multicast Hash Enable">,
      Field<"UNIHEN", 7, 1, ReadWrite, "Unicast Hash Enable">,
      Field<"MAXFS", 8, 1, ReadWrite, "1536 Maximum Frame Size">,
      Field<"RTY", 12, 1, ReadWrite, "Retry Test">,
      Field<"PEN", 13, 1, ReadWrite, "Pause Enable">,
      Field<"RXBUFO", 14, 2, ReadWrite, "Receive Buffer Offset">,
      Field<"LFERD", 16, 1, ReadWrite, "Length Field Error Frame Discard">,
      Field<"RFCS", 17, 1, ReadWrite, "Remove FCS">,
      Field<"CLK", 18, 3, ReadWrite, "MDC CLock Division">,
      Field<"DBW", 21, 2, ReadWrite, "Data Bus Width">,
      Field<"DCPF", 23, 1, ReadWrite, "Disable Copy of Pause Frames">,
      Field<"RXCOEN", 24, 1, ReadWrite, "Receive Checksum Offload Enable">,
      Field<"EFRHD", 25, 1, ReadWrite, "Enable Frames Received in Half Duplex">,
      Field<"IRXFCS", 26, 1, ReadWrite, "Ignore RX FCS">,
      Field<"IPGSEN", 28, 1, ReadWrite, "IP Stretch Enable">,
      Field<"RXBP", 29, 1, ReadWrite, "Receive Bad Preamble">,
      Field<"IRXER", 30, 1, ReadWrite, "Ignore IPG GRXER">,
    ], "Network Configuration Register">,
    Register<"NSR", 0x8, 32, [
      Field<"MDIO", 1, 1, ReadOnly, "MDIO Input Status">,
      Field<"IDLE", 2, 1, ReadOnly, "PHY Management Logic Idle">,
    ], "Network Status Register">,
    Register<"UR", 0xc, 32, [
      Field<"MII", 0, 1, ReadWrite, "MII Mode">,
    ], "User Register">,
    Register<"DCFGR", 0x10, 32, [
      Field<"FBLDO", 0, 5, ReadWrite, "Fixed Burst Length for DMA Data Operations:">,
      Field<"ESMA", 6, 1, ReadWrite, "Endian Swap Mode Enable for Management Descriptor Accesses">,
      Field<"ESPA", 7, 1, ReadWrite, "Endian Swap Mode Enable for Packet Data Accesses">,
      Field<"RXBMS", 8, 2, ReadWrite, "Receiver Packet Buffer Memory Size Select">,
      Field<"TXPBMS", 10, 1, ReadWrite, "Transmitter Packet Buffer Memory Size Select">,
      Field<"TXCOEN", 11, 1, ReadWrite, "Transmitter Checksum Generation Offload Enable">,
      Field<"DRBS", 16, 8, ReadWrite, "DMA Receive Buffer Size">,
      Field<"DDRP", 24, 1, ReadWrite, "DMA Discard Receive Packets">,
    ], "DMA Configuration Register">,
    Register<"TSR", 0x14, 32, [
      Field<"UBR", 0, 1, ReadWriteOneToClear, "Used Bit Read">,
      Field<"COL", 1, 1, ReadWriteOneToClear, "Collision Occurred">,
      Field<"RLE", 2, 1, ReadWriteOneToClear, "Retry Limit Exceeded">,
      Field<"TXGO", 3, 1, Read, "Transmit Go">,
      Field<"TFC", 4, 1, ReadWriteOneToClear, "Transmit Frame Corruption Due to AHB Error">,
      Field<"TXCOMP", 5, 1, ReadWriteOneToClear, "Transmit Complete">,
      Field<"UND", 6, 1, ReadWriteOneToClear, "Transmit Underrun">,
      Field<"HRESP", 8, 1, ReadWriteOneToClear, "HRESP Not OK">,
    ], "Transmit Status Register">,
    Register<"RBQB", 0x18, 32, [
      Field<"ADDR", 2, 30, ReadWrite, "Receive Buffer Queue Base Address">,
    ], "Receive Buffer Queue Base Address">,
    Register<"TBQB", 0x1c, 32, [
      Field<"ADDR", 2, 30, ReadWrite, "Transmit Buffer Queue Base Address">,
    ], "Transmit Buffer Queue Base Address">,
    Register<"RSR", 0x20, 32, [
      Field<"BNA", 0, 1, ReadWriteOneToClear, "Buffer Not Available">,
      Field<"REC", 1, 1, ReadWriteOneToClear, "Frame Received">,
      Field<"RXOVR", 2, 1, ReadWriteOneToClear, "Receive Overrun">,
      Field<"HNO", 3, 1, ReadWriteOneToClear, "HRESP Not OK">,
    ], "Receive Status Register">,
    Register<"ISR", 0x24, 32, [
      Field<"MFS", 0, 1, ReadClear, "Management Frame Sent">,
      Field<"RCOMP", 1, 1, ReadClear, "Receive Complete">,
      Field<"RXUBR", 2, 1, ReadClear, "RX Used Bit Read">,
      Field<"TXUBR", 3, 1, ReadClear, "TX Used Bit Read">,
      Field<"TUR", 4, 1, ReadClear, "Transmit Underrun">,
      Field<"RLEX", 5, 1, ReadClear, "Retry Limit Exceeded">,
      Field<"TFC", 6, 1, ReadClear, "Transmit Frame Corruption Due to AHB Error">,
      Field<"TCOMP", 7, 1, ReadClear, "Transmit Complete">,
      Field<"ROVR", 10, 1, ReadClear, "Receive Overrun">,
      Field<"HRESP", 11, 1, ReadClear, "HRESP Not OK">,
      Field<"PFNZ", 12, 1, ReadClear, "Pause Frame with Non-zero Pause Quantum Received">,
      Field<"PTZ", 13, 1, ReadClear, "Pause Time Zero">,
      Field<"PFTR", 14, 1, ReadClear, "Pause Frame Transmitted">,
      Field<"DRQFR", 18, 1, ReadClear, "PTP Delay Request Frame Received">,
      Field<"SFR", 19, 1, ReadClear, "PTP Sync Frame Received">,
      Field<"DRQFT", 20, 1, ReadClear, "PTP Delay Request Frame Transmitted">,
      Field<"SFT", 21, 1, ReadClear, "PTP Sync Frame Transmitted">,
      Field<"PDRQFR", 22, 1, ReadClear, "PDelay Request Frame Received">,
      Field<"PDRSFR", 23, 1, ReadClear, "PDelay Response Frame Received">,
      Field<"PDRQFT", 24, 1, ReadClear, "PDelay Request Frame Transmitted">,
      Field<"PDRSFT", 25, 1, ReadClear, "PDelay Response Frame Transmitted">,
      Field<"SRI", 26, 1, ReadClear, "TSU Seconds Register Increment">,
      Field<"WOL", 28, 1, ReadClear, "Wake On LAN">,
      Field<"TSUCMP", 29, 1, ReadClear, "Tsu timer comparison">,
    ], "Interrupt Status Register">,
    Register<"IER", 0x28, 32, [
      Field<"MFS", 0, 1, WriteOnly, "Management Frame Sent">,
      Field<"RCOMP", 1, 1, WriteOnly, "Receive Complete">,
      Field<"RXUBR", 2, 1, WriteOnly, "RX Used Bit Read">,
      Field<"TXUBR", 3, 1, WriteOnly, "TX Used Bit Read">,
      Field<"TUR", 4, 1, WriteOnly, "Transmit Underrun">,
      Field<"RLEX", 5, 1, WriteOnly, "Retry Limit Exceeded or Late Collision">,
      Field<"TFC", 6, 1, WriteOnly, "Transmit Frame Corruption Due to AHB Error">,
      Field<"TCOMP", 7, 1, WriteOnly, "Transmit Complete">,
      Field<"ROVR", 10, 1, WriteOnly, "Receive Overrun">,
      Field<"HRESP", 11, 1, WriteOnly, "HRESP Not OK">,
      Field<"PFNZ", 12, 1, WriteOnly, "Pause Frame with Non-zero Pause Quantum Received">,
      Field<"PTZ", 13, 1, WriteOnly, "Pause Time Zero">,
      Field<"PFTR", 14, 1, WriteOnly, "Pause Frame Transmitted">,
      Field<"EXINT", 15, 1, WriteOnly, "External Interrupt">,
      Field<"DRQFR", 18, 1, WriteOnly, "PTP Delay Request Frame Received">,
      Field<"SFR", 19, 1, WriteOnly, "PTP Sync Frame Received">,
      Field<"DRQFT", 20, 1, WriteOnly, "PTP Delay Request Frame Transmitted">,
      Field<"SFT", 21, 1, WriteOnly, "PTP Sync Frame Transmitted">,
      Field<"PDRQFR", 22, 1, WriteOnly, "PDelay Request Frame Received">,
      Field<"PDRSFR", 23, 1, WriteOnly, "PDelay Response Frame Received">,
      Field<"PDRQFT", 24, 1, WriteOnly, "PDelay Request Frame Transmitted">,
      Field<"PDRSFT", 25, 1, WriteOnly, "PDelay Response Frame Transmitted">,
      Field<"SRI", 26, 1, WriteOnly, "TSU Seconds Register Increment">,
      Field<"WOL", 28, 1, WriteOnly, "Wake On LAN">,
      Field<"TSUCMP", 29, 1, WriteOnly, "Tsu timer comparison">,
    ], "Interrupt Enable Register">,
    Register<"IDR", 0x2c, 32, [
      Field<"MFS", 0, 1, WriteOnly, "Management Frame Sent">,
      Field<"RCOMP", 1, 1, WriteOnly, "Receive Complete">,
      Field<"RXUBR", 2, 1, WriteOnly, "RX Used Bit Read">,
      Field<"TXUBR", 3, 1, WriteOnly, "TX Used Bit Read">,
      Field<"TUR", 4, 1, WriteOnly, "Transmit Underrun">,
      Field<"RLEX", 5, 1, WriteOnly, "Retry Limit Exceeded or Late Collision">,
      Field<"TFC", 6, 1, WriteOnly, "Transmit Frame Corruption Due to AHB Error">,
      Field<"TCOMP", 7, 1, WriteOnly, "Transmit Complete">,
      Field<"ROVR", 10, 1, WriteOnly, "Receive Overrun">,
      Field<"HRESP", 11, 1, WriteOnly, "HRESP Not OK">,
      Field<"PFNZ", 12, 1, WriteOnly, "Pause Frame with Non-zero Pause Quantum Received">,
      Field<"PTZ", 13, 1, WriteOnly, "Pause Time Zero">,
      Field<"PFTR", 14, 1, WriteOnly, "Pause Frame Transmitted">,
      Field<"EXINT", 15, 1, WriteOnly, "External Interrupt">,
      Field<"DRQFR", 18, 1, WriteOnly, "PTP Delay Request Frame Received">,
      Field<"SFR", 19, 1, WriteOnly, "PTP Sync Frame Received">,
      Field<"DRQFT", 20, 1, WriteOnly, "PTP Delay Request Frame Transmitted">,
      Field<"SFT", 21, 1, WriteOnly, "PTP Sync Frame Transmitted">,
      Field<"PDRQFR", 22, 1, WriteOnly, "PDelay Request Frame Received">,
      Field<"PDRSFR", 23, 1, WriteOnly, "PDelay Response Frame Received">,
      Field<"PDRQFT", 24, 1, WriteOnly, "PDelay Request Frame Transmitted">,
      Field<"PDRSFT", 25, 1, WriteOnly, "PDelay Response Frame Transmitted">,
      Field<"SRI", 26, 1, WriteOnly, "TSU Seconds Register Increment">,
      Field<"WOL", 28, 1, WriteOnly, "Wake On LAN">,
      Field<"TSUCMP", 29, 1, WriteOnly, "Tsu timer comparison">,
    ], "Interrupt Disable Register">,
    Register<"IMR", 0x30, 32, [
      Field<"MFS", 0, 1, ReadOnly, "Management Frame Sent">,
      Field<"RCOMP", 1, 1, ReadOnly, "Receive Complete">,
      Field<"RXUBR", 2, 1, ReadOnly, "RX Used Bit Read">,
      Field<"TXUBR", 3, 1, ReadOnly, "TX Used Bit Read">,
      Field<"TUR", 4, 1, ReadOnly, "Transmit Underrun">,
      Field<"RLEX", 5, 1, ReadOnly, "Retry Limit Exceeded">,
      Field<"TFC", 6, 1, ReadOnly, "Transmit Frame Corruption Due to AHB Error">,
      Field<"TCOMP", 7, 1, ReadOnly, "Transmit Complete">,
      Field<"ROVR", 10, 1, ReadOnly, "Receive Overrun">,
      Field<"HRESP", 11, 1, ReadOnly, "HRESP Not OK">,
      Field<"PFNZ", 12, 1, ReadOnly, "Pause Frame with Non-zero Pause Quantum Received">,
      Field<"PTZ", 13, 1, ReadOnly, "Pause Time Zero">,
      Field<"PFTR", 14, 1, ReadOnly, "Pause Frame Transmitted">,
      Field<"EXINT", 15, 1, ReadOnly, "External Interrupt">,
      Field<"DRQFR", 18, 1, ReadOnly, "PTP Delay Request Frame Received">,
      Field<"SFR", 19, 1, ReadOnly, "PTP Sync Frame Received">,
      Field<"DRQFT", 20, 1, ReadOnly, "PTP Delay Request Frame Transmitted">,
      Field<"SFT", 21, 1, ReadOnly, "PTP Sync Frame Transmitted">,
      Field<"PDRQFR", 22, 1, ReadOnly, "PDelay Request Frame Received">,
      Field<"PDRSFR", 23, 1, ReadOnly, "PDelay Response Frame Received">,
      Field<"PDRQFT", 24, 1, ReadOnly, "PDelay Request Frame Transmitted">,
      Field<"PDRSFT", 25, 1, ReadOnly, "PDelay Response Frame Transmitted">,
      Field<"SRI", 26, 1, ReadOnly, "TSU Seconds Register Increment">,
      Field<"WOL", 28, 1, ReadOnly, "Wake On Lan">,
      Field<"TSUCMP", 29, 1, ReadOnly, "Tsu timer comparison">,
    ], "Interrupt Mask Register">,
    Register<"MAN", 0x34, 32, [
      Field<"DATA", 0, 16, ReadWrite, "PHY Data">,
      Field<"WTN", 16, 2, ReadWrite, "Write Ten">,
      Field<"REGA", 18, 5, ReadWrite, "Register Address">,
      Field<"PHYA", 23, 5, ReadWrite, "PHY Address">,
      Field<"OP", 28, 2, ReadWrite, "Operation">,
      Field<"CLTTO", 30, 1, ReadWrite, "Clause 22 Operation">,
      Field<"WZO", 31, 1, ReadWrite, "Write ZERO">,
    ], "PHY Maintenance Register">,
    Register<"RPQ", 0x38, 32, [
      Field<"RPQ", 0, 16, ReadOnly, "Received Pause Quantum">,
    ], "Received Pause Quantum Register">,
    Register<"TPQ", 0x3c, 32, [
      Field<"TPQ", 0, 16, ReadWrite, "Transmit Pause Quantum">,
    ], "Transmit Pause Quantum Register">,
    Register<"TPSF", 0x40, 32, [
      Field<"TPB1ADR", 0, 10, ReadWrite, "TX packet buffer address">,
      Field<"ENTXP", 31, 1, ReadWrite, "Enable TX partial store and forward operation">,
    ], "TX partial store and forward Register">,
    Register<"RPSF", 0x44, 32, [
      Field<"RPB1ADR", 0, 10, ReadWrite, "RX packet buffer address">,
      Field<"ENRXP", 31, 1, ReadWrite, "Enable RX partial store and forward operation">,
    ], "RX partial store and forward Register">,
    Register<"RJFML", 0x48, 32, [
      Field<"FML", 0, 14, ReadWrite, "Frame Max Length">,
    ], "RX Jumbo Frame Max Length Register">,
    Register<"HRB", 0x80, 32, [
      Field<"ADDR", 0, 32, ReadWrite, "Hash Address">,
    ], "Hash Register Bottom [31:0]">,
    Register<"HRT", 0x84, 32, [
      Field<"ADDR", 0, 32, ReadWrite, "Hash Address">,
    ], "Hash Register Top [63:32]">,
    RepeatingRegister<"TIDM", 4, 0xa8, 32, [
      Field<"TID", 0, 16, ReadWrite, "Type ID Match 1">,
    ], "Type ID Match Register">,
    Register<"WOL", 0xb8, 32, [
      Field<"IP", 0, 16, ReadWrite, "IP address">,
      Field<"MAG", 16, 1, ReadWrite, "Event enable">,
      Field<"ARP", 17, 1, ReadWrite, "LAN ARP req">,
      Field<"SA1", 18, 1, ReadWrite, "WOL specific address reg 1">,
      Field<"MTI", 19, 1, ReadWrite, "WOL LAN multicast">,
    ], "Wake on LAN">,
    Register<"IPGS", 0xbc, 32, [
      Field<"FL", 0, 16, ReadWrite, "Frame Length">,
    ], "IPG Stretch Register">,
    Register<"SVLAN", 0xc0, 32, [
      Field<"VLAN_TYPE", 0, 16, ReadWrite, "User Defined VLAN_TYPE Field">,
      Field<"ESVLAN", 31, 1, ReadWrite, "Enable Stacked VLAN Processing Mode">,
    ], "Stacked VLAN Register">,
    Register<"TPFCP", 0xc4, 32, [
      Field<"PEV", 0, 8, ReadWrite, "Priority Enable Vector">,
      Field<"PQ", 8, 8, ReadWrite, "Pause Quantum">,
    ], "Transmit PFC Pause Register">,
    Register<"SAMB1", 0xc8, 32, [
      Field<"ADDR", 0, 32, ReadWrite, "Specific Address 1 Mask">,
    ], "Specific Address 1 Mask Bottom [31:0] Register">,
    Register<"SAMT1", 0xcc, 32, [
      Field<"ADDR", 0, 16, ReadWrite, "Specific Address 1 Mask">,
    ], "Specific Address 1 Mask Top [47:32] Register">,
    Register<"NSC", 0xdc, 32, [
      Field<"NANOSEC", 0, 21, ReadWrite, "1588 Timer Nanosecond comparison value">,
    ], "Tsu timer comparison nanoseconds Register">,
    Register<"SCL", 0xe0, 32, [
      Field<"SEC", 0, 32, ReadWrite, "1588 Timer Second comparison value">,
    ], "Tsu timer second comparison Register">,
    Register<"SCH", 0xe4, 32, [
      Field<"SEC", 0, 16, ReadWrite, "1588 Timer Second comparison value">,
    ], "Tsu timer second comparison Register">,
    Register<"EFTSH", 0xe8, 32, [
      Field<"RUD", 0, 16, ReadOnly, "Register Update">,
    ], "PTP Event Frame Transmitted Seconds High Register">,
    Register<"EFRSH", 0xec, 32, [
      Field<"RUD", 0, 16, ReadOnly, "Register Update">,
    ], "PTP Event Frame Received Seconds High Register">,
    Register<"PEFTSH", 0xf0, 32, [
      Field<"RUD", 0, 16, ReadOnly, "Register Update">,
    ], "PTP Peer Event Frame Transmitted Seconds High Register">,
    Register<"PEFRSH", 0xf4, 32, [
      Field<"RUD", 0, 16, ReadOnly, "Register Update">,
    ], "PTP Peer Event Frame Received Seconds High Register">,
    Register<"OTLO", 0x100, 32, [
      Field<"TXO", 0, 32, ReadOnly, "Transmitted Octets">,
    ], "Octets Transmitted [31:0] Register">,
    Register<"OTHI", 0x104, 32, [
      Field<"TXO", 0, 16, ReadOnly, "Transmitted Octets">,
    ], "Octets Transmitted [47:32] Register">,
    Register<"FT", 0x108, 32, [
      Field<"FTX", 0, 32, ReadOnly, "Frames Transmitted without Error">,
    ], "Frames Transmitted Register">,
    Register<"BCFT", 0x10c, 32, [
      Field<"BFTX", 0, 32, ReadOnly, "Broadcast Frames Transmitted without Error">,
    ], "Broadcast Frames Transmitted Register">,
    Register<"MFT", 0x110, 32, [
      Field<"MFTX", 0, 32, ReadOnly, "Multicast Frames Transmitted without Error">,
    ], "Multicast Frames Transmitted Register">,
    Register<"PFT", 0x114, 32, [
      Field<"PFTX", 0, 16, ReadOnly, "Pause Frames Transmitted Register">,
    ], "Pause Frames Transmitted Register">,
    Register<"BFT64", 0x118, 32, [
      Field<"NFTX", 0, 32, ReadOnly, "64 Byte Frames Transmitted without Error">,
    ], "64 Byte Frames Transmitted Register">,
    Register<"TBFT127", 0x11c, 32, [
      Field<"NFTX", 0, 32, ReadOnly, "65 to 127 Byte Frames Transmitted without Error">,
    ], "65 to 127 Byte Frames Transmitted Register">,
    Register<"TBFT255", 0x120, 32, [
      Field<"NFTX", 0, 32, ReadOnly, "128 to 255 Byte Frames Transmitted without Error">,
    ], "128 to 255 Byte Frames Transmitted Register">,
    Register<"TBFT511", 0x124, 32, [
      Field<"NFTX", 0, 32, ReadOnly, "256 to 511 Byte Frames Transmitted without Error">,
    ], "256 to 511 Byte Frames Transmitted Register">,
    Register<"TBFT1023", 0x128, 32, [
      Field<"NFTX", 0, 32, ReadOnly, "512 to 1023 Byte Frames Transmitted without Error">,
    ], "512 to 1023 Byte Frames Transmitted Register">,
    Register<"TBFT1518", 0x12c, 32, [
      Field<"NFTX", 0, 32, ReadOnly, "1024 to 1518 Byte Frames Transmitted without Error">,
    ], "1024 to 1518 Byte Frames Transmitted Register">,
    Register<"GTBFT1518", 0x130, 32, [
      Field<"NFTX", 0, 32, ReadOnly, "Greater than 1518 Byte Frames Transmitted without Error">,
    ], "Greater Than 1518 Byte Frames Transmitted Register">,
    Register<"TUR", 0x134, 32, [
      Field<"TXUNR", 0, 10, ReadOnly, "Transmit Underruns">,
    ], "Transmit Underruns Register">,
    Register<"SCF", 0x138, 32, [
      Field<"SCOL", 0, 18, ReadOnly, "Single Collision">,
    ], "Single Collision Frames Register">,
    Register<"MCF", 0x13c, 32, [
      Field<"MCOL", 0, 18, ReadOnly, "Multiple Collision">,
    ], "Multiple Collision Frames Register">,
    Register<"EC", 0x140, 32, [
      Field<"XCOL", 0, 10, ReadOnly, "Excessive Collisions">,
    ], "Excessive Collisions Register">,
    Register<"LC", 0x144, 32, [
      Field<"LCOL", 0, 10, ReadOnly, "Late Collisions">,
    ], "Late Collisions Register">,
    Register<"DTF", 0x148, 32, [
      Field<"DEFT", 0, 18, ReadOnly, "Deferred Transmission">,
    ], "Deferred Transmission Frames Register">,
    Register<"CSE", 0x14c, 32, [
      Field<"CSR", 0, 10, ReadOnly, "Carrier Sense Error">,
    ], "Carrier Sense Errors Register">,
    Register<"ORLO", 0x150, 32, [
      Field<"RXO", 0, 32, ReadOnly, "Received Octets">,
    ], "Octets Received [31:0] Received">,
    Register<"ORHI", 0x154, 32, [
      Field<"RXO", 0, 16, ReadOnly, "Received Octets">,
    ], "Octets Received [47:32] Received">,
    Register<"FR", 0x158, 32, [
      Field<"FRX", 0, 32, ReadOnly, "Frames Received without Error">,
    ], "Frames Received Register">,
    Register<"BCFR", 0x15c, 32, [
      Field<"BFRX", 0, 32, ReadOnly, "Broadcast Frames Received without Error">,
    ], "Broadcast Frames Received Register">,
    Register<"MFR", 0x160, 32, [
      Field<"MFRX", 0, 32, ReadOnly, "Multicast Frames Received without Error">,
    ], "Multicast Frames Received Register">,
    Register<"PFR", 0x164, 32, [
      Field<"PFRX", 0, 16, ReadOnly, "Pause Frames Received Register">,
    ], "Pause Frames Received Register">,
    Register<"BFR64", 0x168, 32, [
      Field<"NFRX", 0, 32, ReadOnly, "64 Byte Frames Received without Error">,
    ], "64 Byte Frames Received Register">,
    Register<"TBFR127", 0x16c, 32, [
      Field<"NFRX", 0, 32, ReadOnly, "65 to 127 Byte Frames Received without Error">,
    ], "65 to 127 Byte Frames Received Register">,
    Register<"TBFR255", 0x170, 32, [
      Field<"NFRX", 0, 32, ReadOnly, "128 to 255 Byte Frames Received without Error">,
    ], "128 to 255 Byte Frames Received Register">,
    Register<"TBFR511", 0x174, 32, [
      Field<"NFRX", 0, 32, ReadOnly, "256 to 511 Byte Frames Received without Error">,
    ], "256 to 511Byte Frames Received Register">,
    Register<"TBFR1023", 0x178, 32, [
      Field<"NFRX", 0, 32, ReadOnly, "512 to 1023 Byte Frames Received without Error">,
    ], "512 to 1023 Byte Frames Received Register">,
    Register<"TBFR1518", 0x17c, 32, [
      Field<"NFRX", 0, 32, ReadOnly, "1024 to 1518 Byte Frames Received without Error">,
    ], "1024 to 1518 Byte Frames Received Register">,
    Register<"TMXBFR", 0x180, 32, [
      Field<"NFRX", 0, 32, ReadOnly, "1519 to Maximum Byte Frames Received without Error">,
    ], "1519 to Maximum Byte Frames Received Register">,
    Register<"UFR", 0x184, 32, [
      Field<"UFRX", 0, 10, ReadOnly, "Undersize Frames Received">,
    ], "Undersize Frames Received Register">,
    Register<"OFR", 0x188, 32, [
      Field<"OFRX", 0, 10, ReadOnly, "Oversized Frames Received">,
    ], "Oversize Frames Received Register">,
    Register<"JR", 0x18c, 32, [
      Field<"JRX", 0, 10, ReadOnly, "Jabbers Received">,
    ], "Jabbers Received Register">,
    Register<"FCSE", 0x190, 32, [
      Field<"FCKR", 0, 10, ReadOnly, "Frame Check Sequence Errors">,
    ], "Frame Check Sequence Errors Register">,
    Register<"LFFE", 0x194, 32, [
      Field<"LFER", 0, 10, ReadOnly, "Length Field Frame Errors">,
    ], "Length Field Frame Errors Register">,
    Register<"RSE", 0x198, 32, [
      Field<"RXSE", 0, 10, ReadOnly, "Receive Symbol Errors">,
    ], "Receive Symbol Errors Register">,
    Register<"AE", 0x19c, 32, [
      Field<"AER", 0, 10, ReadOnly, "Alignment Errors">,
    ], "Alignment Errors Register">,
    Register<"RRE", 0x1a0, 32, [
      Field<"RXRER", 0, 18, ReadOnly, "Receive Resource Errors">,
    ], "Receive Resource Errors Register">,
    Register<"ROE", 0x1a4, 32, [
      Field<"RXOVR", 0, 10, ReadOnly, "Receive Overruns">,
    ], "Receive Overrun Register">,
    Register<"IHCE", 0x1a8, 32, [
      Field<"HCKER", 0, 8, ReadOnly, "IP Header Checksum Errors">,
    ], "IP Header Checksum Errors Register">,
    Register<"TCE", 0x1ac, 32, [
      Field<"TCKER", 0, 8, ReadOnly, "TCP Checksum Errors">,
    ], "TCP Checksum Errors Register">,
    Register<"UCE", 0x1b0, 32, [
      Field<"UCKER", 0, 8, ReadOnly, "UDP Checksum Errors">,
    ], "UDP Checksum Errors Register">,
    Register<"TISUBN", 0x1bc, 32, [
      Field<"LSBTIR", 0, 16, ReadWrite, "Lower Significant Bits of Timer Increment">,
    ], "1588 Timer Increment [15:0] Sub-Nanoseconds Register">,
    Register<"TSH", 0x1c0, 32, [
      Field<"TCS", 0, 16, ReadWrite, "Timer Count in Seconds">,
    ], "1588 Timer Seconds High [15:0] Register">,
    Register<"TSSSL", 0x1c8, 32, [
      Field<"VTS", 0, 32, ReadWrite, "Value of Timer Seconds Register Capture">,
    ], "1588 Timer Sync Strobe Seconds [31:0] Register">,
    Register<"TSSN", 0x1cc, 32, [
      Field<"VTN", 0, 30, ReadWrite, "Value Timer Nanoseconds Register Capture">,
    ], "1588 Timer Sync Strobe Nanoseconds Register">,
    Register<"TSL", 0x1d0, 32, [
      Field<"TCS", 0, 32, ReadWrite, "Timer Count in Seconds">,
    ], "1588 Timer Seconds [31:0] Register">,
    Register<"TN", 0x1d4, 32, [
      Field<"TNS", 0, 30, ReadWrite, "Timer Count in Nanoseconds">,
    ], "1588 Timer Nanoseconds Register">,
    Register<"TA", 0x1d8, 32, [
      Field<"ITDT", 0, 30, WriteOnly, "Increment/Decrement">,
      Field<"ADJ", 31, 1, WriteOnly, "Adjust 1588 Timer">,
    ], "1588 Timer Adjust Register">,
    Register<"TI", 0x1dc, 32, [
      Field<"CNS", 0, 8, ReadWrite, "Count Nanoseconds">,
      Field<"ACNS", 8, 8, ReadWrite, "Alternative Count Nanoseconds">,
      Field<"NIT", 16, 8, ReadWrite, "Number of Increments">,
    ], "1588 Timer Increment Register">,
    Register<"EFTSL", 0x1e0, 32, [
      Field<"RUD", 0, 32, ReadOnly, "Register Update">,
    ], "PTP Event Frame Transmitted Seconds Low Register">,
    Register<"EFTN", 0x1e4, 32, [
      Field<"RUD", 0, 30, ReadOnly, "Register Update">,
    ], "PTP Event Frame Transmitted Nanoseconds">,
    Register<"EFRSL", 0x1e8, 32, [
      Field<"RUD", 0, 32, ReadOnly, "Register Update">,
    ], "PTP Event Frame Received Seconds Low Register">,
    Register<"EFRN", 0x1ec, 32, [
      Field<"RUD", 0, 30, ReadOnly, "Register Update">,
    ], "PTP Event Frame Received Nanoseconds">,
    Register<"PEFTSL", 0x1f0, 32, [
      Field<"RUD", 0, 32, ReadOnly, "Register Update">,
    ], "PTP Peer Event Frame Transmitted Seconds Low Register">,
    Register<"PEFTN", 0x1f4, 32, [
      Field<"RUD", 0, 30, ReadOnly, "Register Update">,
    ], "PTP Peer Event Frame Transmitted Nanoseconds">,
    Register<"PEFRSL", 0x1f8, 32, [
      Field<"RUD", 0, 32, ReadOnly, "Register Update">,
    ], "PTP Peer Event Frame Received Seconds Low Register">,
    Register<"PEFRN", 0x1fc, 32, [
      Field<"RUD", 0, 30, ReadOnly, "Register Update">,
    ], "PTP Peer Event Frame Received Nanoseconds">,
    Register<"RLPITR", 0x270, 32, [
      Field<"RLPITR", 0, 16, ReadOnly, "Count number of times transition from rx normal idle to low power idle">,
    ], "Receive LPI transition Register">,
    Register<"RLPITI", 0x274, 32, [
      Field<"RLPITI", 0, 24, ReadOnly, "Increment once over 16 ahb clock when LPI indication bit 20 is set in rx mode">,
    ], "Receive LPI Time Register">,
    Register<"TLPITR", 0x278, 32, [
      Field<"TLPITR", 0, 16, ReadOnly, "Count number of times enable LPI tx bit 20 goes from low to high">,
    ], "Receive LPI transition Register">,
    Register<"TLPITI", 0x27c, 32, [
      Field<"TLPITI", 0, 24, ReadOnly, "Increment once over 16 ahb clock when LPI indication bit 20 is set in tx mode">,
    ], "Receive LPI Time Register">,
  ];
}

def GMAC : PeripheralInstance<"GMAC", 0x42000800, GMACPeripheral>;

#endif // _PERIPHERALS_ATSAMX5X_GMAC_TD
