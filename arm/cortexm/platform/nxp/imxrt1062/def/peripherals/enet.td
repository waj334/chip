#ifndef _PERIPHERALS_ENET_TD
#define _PERIPHERALS_ENET_TD

include "base.td"

def ENETPeripheral : PeripheralType<"ENET", "Ethernet MAC-NET Core"> {
  let accessWidth = 32;
  let registers = [
    Register<"EIR", 0x4, 32, [
      Field<"TS_TIMER", 15, 1, ReadWriteOneToClear, "Timestamp Timer">,
      Field<"TS_AVAIL", 16, 1, ReadWriteOneToClear, "Transmit Timestamp Available">,
      Field<"WAKEUP", 17, 1, ReadWriteOneToClear, "Node Wakeup Request Indication">,
      Field<"PLR", 18, 1, ReadWriteOneToClear, "Payload Receive Error">,
      Field<"UN", 19, 1, ReadWriteOneToClear, "Transmit FIFO Underrun">,
      Field<"RL", 20, 1, ReadWriteOneToClear, "Collision Retry Limit">,
      Field<"LC", 21, 1, ReadWriteOneToClear, "Late Collision">,
      Field<"EBERR", 22, 1, ReadWriteOneToClear, "Ethernet Bus Error">,
      Field<"MII", 23, 1, ReadWriteOneToClear, "MII Interrupt.">,
      Field<"RXB", 24, 1, ReadWriteOneToClear, "Receive Buffer Interrupt">,
      Field<"RXF", 25, 1, ReadWriteOneToClear, "Receive Frame Interrupt">,
      Field<"TXB", 26, 1, ReadWriteOneToClear, "Transmit Buffer Interrupt">,
      Field<"TXF", 27, 1, ReadWriteOneToClear, "Transmit Frame Interrupt">,
      Field<"GRA", 28, 1, ReadWriteOneToClear, "Graceful Stop Complete">,
      Field<"BABT", 29, 1, ReadWriteOneToClear, "Babbling Transmit Error">,
      Field<"BABR", 30, 1, ReadWriteOneToClear, "Babbling Receive Error">,
    ], "Interrupt Event Register">,
    Register<"EIMR", 0x8, 32, [
      Field<"TS_TIMER", 15, 1, ReadWrite, "TS_TIMER Interrupt Mask">,
      Field<"TS_AVAIL", 16, 1, ReadWrite, "TS_AVAIL Interrupt Mask">,
      Field<"WAKEUP", 17, 1, ReadWrite, "WAKEUP Interrupt Mask">,
      Field<"PLR", 18, 1, ReadWrite, "PLR Interrupt Mask">,
      Field<"UN", 19, 1, ReadWrite, "UN Interrupt Mask">,
      Field<"RL", 20, 1, ReadWrite, "RL Interrupt Mask">,
      Field<"LC", 21, 1, ReadWrite, "LC Interrupt Mask">,
      Field<"EBERR", 22, 1, ReadWrite, "EBERR Interrupt Mask">,
      Field<"MII", 23, 1, ReadWrite, "MII Interrupt Mask">,
      Field<"RXB", 24, 1, ReadWrite, "RXB Interrupt Mask">,
      Field<"RXF", 25, 1, ReadWrite, "RXF Interrupt Mask">,
      Field<"TXB", 26, 1, ReadWrite, "TXB Interrupt Mask", [
        Enum<"TXB_0", 0, "The corresponding interrupt source is masked.">,
        Enum<"TXB_1", 1, "The corresponding interrupt source is not masked.">,
      ]>,
      Field<"TXF", 27, 1, ReadWrite, "TXF Interrupt Mask", [
        Enum<"TXF_0", 0, "The corresponding interrupt source is masked.">,
        Enum<"TXF_1", 1, "The corresponding interrupt source is not masked.">,
      ]>,
      Field<"GRA", 28, 1, ReadWrite, "GRA Interrupt Mask", [
        Enum<"GRA_0", 0, "The corresponding interrupt source is masked.">,
        Enum<"GRA_1", 1, "The corresponding interrupt source is not masked.">,
      ]>,
      Field<"BABT", 29, 1, ReadWrite, "BABT Interrupt Mask", [
        Enum<"BABT_0", 0, "The corresponding interrupt source is masked.">,
        Enum<"BABT_1", 1, "The corresponding interrupt source is not masked.">,
      ]>,
      Field<"BABR", 30, 1, ReadWrite, "BABR Interrupt Mask", [
        Enum<"BABR_0", 0, "The corresponding interrupt source is masked.">,
        Enum<"BABR_1", 1, "The corresponding interrupt source is not masked.">,
      ]>,
    ], "Interrupt Mask Register">,
    Register<"RDAR", 0x10, 32, [
      Field<"RDAR", 24, 1, ReadWrite, "Receive Descriptor Active">,
    ], "Receive Descriptor Active Register">,
    Register<"TDAR", 0x14, 32, [
      Field<"TDAR", 24, 1, ReadWrite, "Transmit Descriptor Active">,
    ], "Transmit Descriptor Active Register">,
    Register<"ECR", 0x24, 32, [
      Field<"RESET", 0, 1, ReadWrite, "Ethernet MAC Reset">,
      Field<"ETHEREN", 1, 1, ReadWrite, "Ethernet Enable", [
        Enum<"ETHEREN_0", 0, "Reception immediately stops and transmission stops after a bad CRC is appended to any currently transmitted frame.">,
        Enum<"ETHEREN_1", 1, "MAC is enabled, and reception and transmission are possible.">,
      ]>,
      Field<"MAGICEN", 2, 1, ReadWrite, "Magic Packet Detection Enable", [
        Enum<"MAGICEN_0", 0, "Magic detection logic disabled.">,
        Enum<"MAGICEN_1", 1, "The MAC core detects magic packets and asserts EIR[WAKEUP] when a frame is detected.">,
      ]>,
      Field<"SLEEP", 3, 1, ReadWrite, "Sleep Mode Enable", [
        Enum<"SLEEP_0", 0, "Normal operating mode.">,
        Enum<"SLEEP_1", 1, "Sleep mode.">,
      ]>,
      Field<"EN1588", 4, 1, ReadWrite, "EN1588 Enable", [
        Enum<"EN1588_0", 0, "Legacy FEC buffer descriptors and functions enabled.">,
        Enum<"EN1588_1", 1, "Enhanced frame time-stamping functions enabled.">,
      ]>,
      Field<"DBGEN", 6, 1, ReadWrite, "Debug Enable", [
        Enum<"DBGEN_0", 0, "MAC continues operation in debug mode.">,
        Enum<"DBGEN_1", 1, "MAC enters hardware freeze mode when the processor is in debug mode.">,
      ]>,
      Field<"DBSWP", 8, 1, ReadWrite, "Descriptor Byte Swapping Enable", [
        Enum<"DBSWP_0", 0, "The buffer descriptor bytes are not swapped to support big-endian devices.">,
        Enum<"DBSWP_1", 1, "The buffer descriptor bytes are swapped to support little-endian devices.">,
      ]>,
    ], "Ethernet Control Register">,
    Register<"MMFR", 0x40, 32, [
      Field<"DATA", 0, 16, ReadWrite, "Management Frame Data">,
      Field<"TA", 16, 2, ReadWrite, "Turn Around">,
      Field<"RA", 18, 5, ReadWrite, "Register Address">,
      Field<"PA", 23, 5, ReadWrite, "PHY Address">,
      Field<"OP", 28, 2, ReadWrite, "Operation Code">,
      Field<"ST", 30, 2, ReadWrite, "Start Of Frame Delimiter">,
    ], "MII Management Frame Register">,
    Register<"MSCR", 0x44, 32, [
      Field<"MII_SPEED", 1, 6, ReadWrite, "MII Speed">,
      Field<"DIS_PRE", 7, 1, ReadWrite, "Disable Preamble", [
        Enum<"DIS_PRE_0", 0, "Preamble enabled.">,
        Enum<"DIS_PRE_1", 1, "Preamble (32 ones) is not prepended to the MII management frame.">,
      ]>,
      Field<"HOLDTIME", 8, 3, ReadWrite, "Hold time On MDIO Output", [
        Enum<"HOLDTIME_0", 0, "1 internal module clock cycle">,
        Enum<"HOLDTIME_1", 1, "2 internal module clock cycles">,
        Enum<"HOLDTIME_2", 2, "3 internal module clock cycles">,
        Enum<"HOLDTIME_7", 7, "8 internal module clock cycles">,
      ]>,
    ], "MII Speed Control Register">,
    Register<"MIBC", 0x64, 32, [
      Field<"MIB_CLEAR", 29, 1, ReadWrite, "MIB Clear", [
        Enum<"MIB_CLEAR_0", 0, "See note above.">,
        Enum<"MIB_CLEAR_1", 1, "All statistics counters are reset to 0.">,
      ]>,
      Field<"MIB_IDLE", 30, 1, Read, "MIB Idle", [
        Enum<"MIB_IDLE_0", 0, "The MIB block is updating MIB counters.">,
        Enum<"MIB_IDLE_1", 1, "The MIB block is not currently updating any MIB counters.">,
      ]>,
      Field<"MIB_DIS", 31, 1, ReadWrite, "Disable MIB Logic", [
        Enum<"MIB_DIS_0", 0, "MIB logic is enabled.">,
        Enum<"MIB_DIS_1", 1, "MIB logic is disabled. The MIB logic halts and does not update any MIB counters.">,
      ]>,
    ], "MIB Control Register">,
    Register<"RCR", 0x84, 32, [
      Field<"LOOP", 0, 1, ReadWrite, "Internal Loopback", [
        Enum<"LOOP_0", 0, "Loopback disabled.">,
        Enum<"LOOP_1", 1, "Transmitted frames are looped back internal to the device and transmit MII output signals are not asserted. DRT must be cleared.">,
      ]>,
      Field<"DRT", 1, 1, ReadWrite, "Disable Receive On Transmit", [
        Enum<"DRT_0", 0, "Receive path operates independently of transmit (i.e., full-duplex mode). Can also be used to monitor transmit activity in half-duplex mode.">,
        Enum<"DRT_1", 1, "Disable reception of frames while transmitting. (Normally used for half-duplex mode.)">,
      ]>,
      Field<"MII_MODE", 2, 1, ReadWrite, "Media Independent Interface Mode", [
        Enum<"MII_MODE_1", 1, "MII or RMII mode, as indicated by the RMII_MODE field.">,
      ]>,
      Field<"PROM", 3, 1, ReadWrite, "Promiscuous Mode", [
        Enum<"PROM_0", 0, "Disabled.">,
        Enum<"PROM_1", 1, "Enabled.">,
      ]>,
      Field<"BC_REJ", 4, 1, ReadWrite, "Broadcast Frame Reject">,
      Field<"FCE", 5, 1, ReadWrite, "Flow Control Enable">,
      Field<"RMII_MODE", 8, 1, ReadWrite, "RMII Mode Enable", [
        Enum<"RMII_MODE_0", 0, "MAC configured for MII mode.">,
        Enum<"RMII_MODE_1", 1, "MAC configured for RMII operation.">,
      ]>,
      Field<"RMII_10T", 9, 1, ReadWrite, "Enables 10-Mbit/s mode of the RMII .", [
        Enum<"RMII_10T_0", 0, "100-Mbit/s operation.">,
        Enum<"RMII_10T_1", 1, "10-Mbit/s operation.">,
      ]>,
      Field<"PADEN", 12, 1, ReadWrite, "Enable Frame Padding Remove On Receive", [
        Enum<"PADEN_0", 0, "No padding is removed on receive by the MAC.">,
        Enum<"PADEN_1", 1, "Padding is removed from received frames.">,
      ]>,
      Field<"PAUFWD", 13, 1, ReadWrite, "Terminate/Forward Pause Frames", [
        Enum<"PAUFWD_0", 0, "Pause frames are terminated and discarded in the MAC.">,
        Enum<"PAUFWD_1", 1, "Pause frames are forwarded to the user application.">,
      ]>,
      Field<"CRCFWD", 14, 1, ReadWrite, "Terminate/Forward Received CRC", [
        Enum<"CRCFWD_0", 0, "The CRC field of received frames is transmitted to the user application.">,
        Enum<"CRCFWD_1", 1, "The CRC field is stripped from the frame.">,
      ]>,
      Field<"CFEN", 15, 1, ReadWrite, "MAC Control Frame Enable", [
        Enum<"CFEN_0", 0, "MAC control frames with any opcode other than 0x0001 (pause frame) are accepted and forwarded to the client interface.">,
        Enum<"CFEN_1", 1, "MAC control frames with any opcode other than 0x0001 (pause frame) are silently discarded.">,
      ]>,
      Field<"MAX_FL", 16, 14, ReadWrite, "Maximum Frame Length">,
      Field<"NLC", 30, 1, ReadWrite, "Payload Length Check Disable", [
        Enum<"NLC_0", 0, "The payload length check is disabled.">,
        Enum<"NLC_1", 1, "The core checks the frame's payload length with the frame length/type field. Errors are indicated in the EIR[PLR] field.">,
      ]>,
      Field<"GRS", 31, 1, Read, "Graceful Receive Stopped">,
    ], "Receive Control Register">,
    Register<"TCR", 0xc4, 32, [
      Field<"GTS", 0, 1, ReadWrite, "Graceful Transmit Stop">,
      Field<"FDEN", 2, 1, ReadWrite, "Full-Duplex Enable">,
      Field<"TFC_PAUSE", 3, 1, ReadWrite, "Transmit Frame Control Pause", [
        Enum<"TFC_PAUSE_0", 0, "No PAUSE frame transmitted.">,
        Enum<"TFC_PAUSE_1", 1, "The MAC stops transmission of data frames after the current transmission is complete.">,
      ]>,
      Field<"RFC_PAUSE", 4, 1, Read, "Receive Frame Control Pause">,
      Field<"ADDSEL", 5, 3, ReadWrite, "Source MAC Address Select On Transmit", [
        Enum<"ADDSEL_0", 0, "Node MAC address programmed on PADDR1/2 registers.">,
      ]>,
      Field<"ADDINS", 8, 1, ReadWrite, "Set MAC Address On Transmit", [
        Enum<"ADDINS_0", 0, "The source MAC address is not modified by the MAC.">,
        Enum<"ADDINS_1", 1, "The MAC overwrites the source MAC address with the programmed MAC address according to ADDSEL.">,
      ]>,
      Field<"CRCFWD", 9, 1, ReadWrite, "Forward Frame From Application With CRC", [
        Enum<"CRCFWD_0", 0, "TxBD[TC] controls whether the frame has a CRC from the application.">,
        Enum<"CRCFWD_1", 1, "The transmitter does not append any CRC to transmitted frames, as it is expecting a frame with CRC from the application.">,
      ]>,
    ], "Transmit Control Register">,
    Register<"PALR", 0xe4, 32, [
      Field<"PADDR1", 0, 32, ReadWrite, "Pause Address">,
    ], "Physical Address Lower Register">,
    Register<"PAUR", 0xe8, 32, [
      Field<"TYPE", 0, 16, Read, "Type Field In PAUSE Frames">,
      Field<"PADDR2", 16, 16, ReadWrite, "Bytes 4 (bits 31:24) and 5 (bits 23:16) of the 6-byte individual address used for exact match, and the source address field in PAUSE frames">,
    ], "Physical Address Upper Register">,
    Register<"OPD", 0xec, 32, [
      Field<"PAUSE_DUR", 0, 16, ReadWrite, "Pause Duration">,
      Field<"OPCODE", 16, 16, Read, "Opcode Field In PAUSE Frames">,
    ], "Opcode/Pause Duration Register">,
    Register<"TXIC", 0xf0, 32, [
      Field<"ICTT", 0, 16, ReadWrite, "Interrupt coalescing timer threshold">,
      Field<"ICFT", 20, 8, ReadWrite, "Interrupt coalescing frame count threshold">,
      Field<"ICCS", 30, 1, ReadWrite, "Interrupt Coalescing Timer Clock Source Select", [
        Enum<"ICCS_0", 0, "Use MII/GMII TX clocks.">,
        Enum<"ICCS_1", 1, "Use ENET system clock.">,
      ]>,
      Field<"ICEN", 31, 1, ReadWrite, "Interrupt Coalescing Enable", [
        Enum<"ICEN_0", 0, "Disable Interrupt coalescing.">,
        Enum<"ICEN_1", 1, "Enable Interrupt coalescing.">,
      ]>,
    ], "Transmit Interrupt Coalescing Register">,
    Register<"RXIC", 0x100, 32, [
      Field<"ICTT", 0, 16, ReadWrite, "Interrupt coalescing timer threshold">,
      Field<"ICFT", 20, 8, ReadWrite, "Interrupt coalescing frame count threshold">,
      Field<"ICCS", 30, 1, ReadWrite, "Interrupt Coalescing Timer Clock Source Select", [
        Enum<"ICCS_0", 0, "Use MII/GMII TX clocks.">,
        Enum<"ICCS_1", 1, "Use ENET system clock.">,
      ]>,
      Field<"ICEN", 31, 1, ReadWrite, "Interrupt Coalescing Enable", [
        Enum<"ICEN_0", 0, "Disable Interrupt coalescing.">,
        Enum<"ICEN_1", 1, "Enable Interrupt coalescing.">,
      ]>,
    ], "Receive Interrupt Coalescing Register">,
    Register<"IAUR", 0x118, 32, [
      Field<"IADDR1", 0, 32, ReadWrite, "Contains the upper 32 bits of the 64-bit hash table used in the address recognition process for receive frames with a unicast address">,
    ], "Descriptor Individual Upper Address Register">,
    Register<"IALR", 0x11c, 32, [
      Field<"IADDR2", 0, 32, ReadWrite, "Contains the lower 32 bits of the 64-bit hash table used in the address recognition process for receive frames with a unicast address">,
    ], "Descriptor Individual Lower Address Register">,
    Register<"GAUR", 0x120, 32, [
      Field<"GADDR1", 0, 32, ReadWrite, "Contains the upper 32 bits of the 64-bit hash table used in the address recognition process for receive frames with a multicast address">,
    ], "Descriptor Group Upper Address Register">,
    Register<"GALR", 0x124, 32, [
      Field<"GADDR2", 0, 32, ReadWrite, "Contains the lower 32 bits of the 64-bit hash table used in the address recognition process for receive frames with a multicast address">,
    ], "Descriptor Group Lower Address Register">,
    Register<"TFWR", 0x144, 32, [
      Field<"TFWR", 0, 6, ReadWrite, "Transmit FIFO Write", [
        Enum<"TFWR_0", 0, "64 bytes written.">,
        Enum<"TFWR_1", 1, "64 bytes written.">,
        Enum<"TFWR_2", 2, "128 bytes written.">,
        Enum<"TFWR_3", 3, "192 bytes written.">,
        Enum<"TFWR_31", 31, "1984 bytes written.">,
      ]>,
      Field<"STRFWD", 8, 1, ReadWrite, "Store And Forward Enable", [
        Enum<"STRFWD_0", 0, "Reset. The transmission start threshold is programmed in TFWR[TFWR].">,
        Enum<"STRFWD_1", 1, "Enabled.">,
      ]>,
    ], "Transmit FIFO Watermark Register">,
    Register<"RDSR", 0x180, 32, [
      Field<"R_DES_START", 3, 29, ReadWrite, "Pointer to the beginning of the receive buffer descriptor queue.">,
    ], "Receive Descriptor Ring Start Register">,
    Register<"TDSR", 0x184, 32, [
      Field<"X_DES_START", 3, 29, ReadWrite, "Pointer to the beginning of the transmit buffer descriptor queue.">,
    ], "Transmit Buffer Descriptor Ring Start Register">,
    Register<"MRBR", 0x188, 32, [
      Field<"R_BUF_SIZE", 4, 10, ReadWrite, "Receive buffer size in bytes">,
    ], "Maximum Receive Buffer Size Register">,
    Register<"RSFL", 0x190, 32, [
      Field<"RX_SECTION_FULL", 0, 8, ReadWrite, "Value Of Receive FIFO Section Full Threshold">,
    ], "Receive FIFO Section Full Threshold">,
    Register<"RSEM", 0x194, 32, [
      Field<"RX_SECTION_EMPTY", 0, 8, ReadWrite, "Value Of The Receive FIFO Section Empty Threshold">,
      Field<"STAT_SECTION_EMPTY", 16, 5, ReadWrite, "RX Status FIFO Section Empty Threshold">,
    ], "Receive FIFO Section Empty Threshold">,
    Register<"RAEM", 0x198, 32, [
      Field<"RX_ALMOST_EMPTY", 0, 8, ReadWrite, "Value Of The Receive FIFO Almost Empty Threshold">,
    ], "Receive FIFO Almost Empty Threshold">,
    Register<"RAFL", 0x19c, 32, [
      Field<"RX_ALMOST_FULL", 0, 8, ReadWrite, "Value Of The Receive FIFO Almost Full Threshold">,
    ], "Receive FIFO Almost Full Threshold">,
    Register<"TSEM", 0x1a0, 32, [
      Field<"TX_SECTION_EMPTY", 0, 8, ReadWrite, "Value Of The Transmit FIFO Section Empty Threshold">,
    ], "Transmit FIFO Section Empty Threshold">,
    Register<"TAEM", 0x1a4, 32, [
      Field<"TX_ALMOST_EMPTY", 0, 8, ReadWrite, "Value of Transmit FIFO Almost Empty Threshold">,
    ], "Transmit FIFO Almost Empty Threshold">,
    Register<"TAFL", 0x1a8, 32, [
      Field<"TX_ALMOST_FULL", 0, 8, ReadWrite, "Value Of The Transmit FIFO Almost Full Threshold">,
    ], "Transmit FIFO Almost Full Threshold">,
    Register<"TIPG", 0x1ac, 32, [
      Field<"IPG", 0, 5, ReadWrite, "Transmit Inter-Packet Gap">,
    ], "Transmit Inter-Packet Gap">,
    Register<"FTRL", 0x1b0, 32, [
      Field<"TRUNC_FL", 0, 14, ReadWrite, "Frame Truncation Length">,
    ], "Frame Truncation Length">,
    Register<"TACC", 0x1c0, 32, [
      Field<"SHIFT16", 0, 1, ReadWrite, "TX FIFO Shift-16", [
        Enum<"SHIFT16_0", 0, "Disabled.">,
        Enum<"SHIFT16_1", 1, "Indicates to the transmit data FIFO that the written frames contain two additional octets before the frame data. This means the actual frame begins at bit 16 of the first word written into the FIFO. This function allows putting the frame payload on a 32-bit boundary in memory, as the 14-byte Ethernet header is extended to a 16-byte header.">,
      ]>,
      Field<"IPCHK", 3, 1, ReadWrite, "Enables insertion of IP header checksum.", [
        Enum<"IPCHK_0", 0, "Checksum is not inserted.">,
        Enum<"IPCHK_1", 1, "If an IP frame is transmitted, the checksum is inserted automatically. The IP header checksum field must be cleared. If a non-IP frame is transmitted the frame is not modified.">,
      ]>,
      Field<"PROCHK", 4, 1, ReadWrite, "Enables insertion of protocol checksum.", [
        Enum<"PROCHK_0", 0, "Checksum not inserted.">,
        Enum<"PROCHK_1", 1, "If an IP frame with a known protocol is transmitted, the checksum is inserted automatically into the frame. The checksum field must be cleared. The other frames are not modified.">,
      ]>,
    ], "Transmit Accelerator Function Configuration">,
    Register<"RACC", 0x1c4, 32, [
      Field<"PADREM", 0, 1, ReadWrite, "Enable Padding Removal For Short IP Frames", [
        Enum<"PADREM_0", 0, "Padding not removed.">,
        Enum<"PADREM_1", 1, "Any bytes following the IP payload section of the frame are removed from the frame.">,
      ]>,
      Field<"IPDIS", 1, 1, ReadWrite, "Enable Discard Of Frames With Wrong IPv4 Header Checksum", [
        Enum<"IPDIS_0", 0, "Frames with wrong IPv4 header checksum are not discarded.">,
        Enum<"IPDIS_1", 1, "If an IPv4 frame is received with a mismatching header checksum, the frame is discarded. IPv6 has no header checksum and is not affected by this setting. Discarding is only available when the RX FIFO operates in store and forward mode (RSFL cleared).">,
      ]>,
      Field<"PRODIS", 2, 1, ReadWrite, "Enable Discard Of Frames With Wrong Protocol Checksum", [
        Enum<"PRODIS_0", 0, "Frames with wrong checksum are not discarded.">,
        Enum<"PRODIS_1", 1, "If a TCP/IP, UDP/IP, or ICMP/IP frame is received that has a wrong TCP, UDP, or ICMP checksum, the frame is discarded. Discarding is only available when the RX FIFO operates in store and forward mode (RSFL cleared).">,
      ]>,
      Field<"LINEDIS", 6, 1, ReadWrite, "Enable Discard Of Frames With MAC Layer Errors", [
        Enum<"LINEDIS_0", 0, "Frames with errors are not discarded.">,
        Enum<"LINEDIS_1", 1, "Any frame received with a CRC, length, or PHY error is automatically discarded and not forwarded to the user application interface.">,
      ]>,
      Field<"SHIFT16", 7, 1, ReadWrite, "RX FIFO Shift-16", [
        Enum<"SHIFT16_0", 0, "Disabled.">,
        Enum<"SHIFT16_1", 1, "Instructs the MAC to write two additional bytes in front of each frame received into the RX FIFO.">,
      ]>,
    ], "Receive Accelerator Function Configuration">,
    Register<"RMON_T_DROP", 0x200, 32, [
    ], "Reserved Statistic Register">,
    Register<"RMON_T_PACKETS", 0x204, 32, [
      Field<"TXPKTS", 0, 16, Read, "Packet count">,
    ], "Tx Packet Count Statistic Register">,
    Register<"RMON_T_BC_PKT", 0x208, 32, [
      Field<"TXPKTS", 0, 16, Read, "Broadcast packets">,
    ], "Tx Broadcast Packets Statistic Register">,
    Register<"RMON_T_MC_PKT", 0x20c, 32, [
      Field<"TXPKTS", 0, 16, Read, "Multicast packets">,
    ], "Tx Multicast Packets Statistic Register">,
    Register<"RMON_T_CRC_ALIGN", 0x210, 32, [
      Field<"TXPKTS", 0, 16, Read, "Packets with CRC/align error">,
    ], "Tx Packets with CRC/Align Error Statistic Register">,
    Register<"RMON_T_UNDERSIZE", 0x214, 32, [
      Field<"TXPKTS", 0, 16, Read, "Number of transmit packets less than 64 bytes with good CRC">,
    ], "Tx Packets Less Than Bytes and Good CRC Statistic Register">,
    Register<"RMON_T_OVERSIZE", 0x218, 32, [
      Field<"TXPKTS", 0, 16, Read, "Number of transmit packets greater than MAX_FL bytes with good CRC">,
    ], "Tx Packets GT MAX_FL bytes and Good CRC Statistic Register">,
    Register<"RMON_T_FRAG", 0x21c, 32, [
      Field<"TXPKTS", 0, 16, Read, "Number of packets less than 64 bytes with bad CRC">,
    ], "Tx Packets Less Than 64 Bytes and Bad CRC Statistic Register">,
    Register<"RMON_T_JAB", 0x220, 32, [
      Field<"TXPKTS", 0, 16, Read, "Number of transmit packets greater than MAX_FL bytes and bad CRC">,
    ], "Tx Packets Greater Than MAX_FL bytes and Bad CRC Statistic Register">,
    Register<"RMON_T_COL", 0x224, 32, [
      Field<"TXPKTS", 0, 16, Read, "Number of transmit collisions">,
    ], "Tx Collision Count Statistic Register">,
    Register<"RMON_T_P64", 0x228, 32, [
      Field<"TXPKTS", 0, 16, Read, "Number of 64-byte transmit packets">,
    ], "Tx 64-Byte Packets Statistic Register">,
    Register<"RMON_T_P65TO127", 0x22c, 32, [
      Field<"TXPKTS", 0, 16, Read, "Number of 65- to 127-byte transmit packets">,
    ], "Tx 65- to 127-byte Packets Statistic Register">,
    Register<"RMON_T_P128TO255", 0x230, 32, [
      Field<"TXPKTS", 0, 16, Read, "Number of 128- to 255-byte transmit packets">,
    ], "Tx 128- to 255-byte Packets Statistic Register">,
    Register<"RMON_T_P256TO511", 0x234, 32, [
      Field<"TXPKTS", 0, 16, Read, "Number of 256- to 511-byte transmit packets">,
    ], "Tx 256- to 511-byte Packets Statistic Register">,
    Register<"RMON_T_P512TO1023", 0x238, 32, [
      Field<"TXPKTS", 0, 16, Read, "Number of 512- to 1023-byte transmit packets">,
    ], "Tx 512- to 1023-byte Packets Statistic Register">,
    Register<"RMON_T_P1024TO2047", 0x23c, 32, [
      Field<"TXPKTS", 0, 16, Read, "Number of 1024- to 2047-byte transmit packets">,
    ], "Tx 1024- to 2047-byte Packets Statistic Register">,
    Register<"RMON_T_P_GTE2048", 0x240, 32, [
      Field<"TXPKTS", 0, 16, Read, "Number of transmit packets greater than 2048 bytes">,
    ], "Tx Packets Greater Than 2048 Bytes Statistic Register">,
    Register<"RMON_T_OCTETS", 0x244, 32, [
      Field<"TXOCTS", 0, 32, Read, "Number of transmit octets">,
    ], "Tx Octets Statistic Register">,
    Register<"IEEE_T_DROP", 0x248, 32, [
    ], "Reserved Statistic Register">,
    Register<"IEEE_T_FRAME_OK", 0x24c, 32, [
      Field<"COUNT", 0, 16, Read, "Number of frames transmitted OK">,
    ], "Frames Transmitted OK Statistic Register">,
    Register<"IEEE_T_1COL", 0x250, 32, [
      Field<"COUNT", 0, 16, Read, "Number of frames transmitted with one collision">,
    ], "Frames Transmitted with Single Collision Statistic Register">,
    Register<"IEEE_T_MCOL", 0x254, 32, [
      Field<"COUNT", 0, 16, Read, "Number of frames transmitted with multiple collisions">,
    ], "Frames Transmitted with Multiple Collisions Statistic Register">,
    Register<"IEEE_T_DEF", 0x258, 32, [
      Field<"COUNT", 0, 16, Read, "Number of frames transmitted with deferral delay">,
    ], "Frames Transmitted after Deferral Delay Statistic Register">,
    Register<"IEEE_T_LCOL", 0x25c, 32, [
      Field<"COUNT", 0, 16, Read, "Number of frames transmitted with late collision">,
    ], "Frames Transmitted with Late Collision Statistic Register">,
    Register<"IEEE_T_EXCOL", 0x260, 32, [
      Field<"COUNT", 0, 16, Read, "Number of frames transmitted with excessive collisions">,
    ], "Frames Transmitted with Excessive Collisions Statistic Register">,
    Register<"IEEE_T_MACERR", 0x264, 32, [
      Field<"COUNT", 0, 16, Read, "Number of frames transmitted with transmit FIFO underrun">,
    ], "Frames Transmitted with Tx FIFO Underrun Statistic Register">,
    Register<"IEEE_T_CSERR", 0x268, 32, [
      Field<"COUNT", 0, 16, Read, "Number of frames transmitted with carrier sense error">,
    ], "Frames Transmitted with Carrier Sense Error Statistic Register">,
    Register<"IEEE_T_SQE", 0x26c, 32, [
      Field<"COUNT", 0, 16, Read, "This read-only field is reserved and always has the value 0">,
    ], "Reserved Statistic Register">,
    Register<"IEEE_T_FDXFC", 0x270, 32, [
      Field<"COUNT", 0, 16, Read, "Number of flow-control pause frames transmitted">,
    ], "Flow Control Pause Frames Transmitted Statistic Register">,
    Register<"IEEE_T_OCTETS_OK", 0x274, 32, [
      Field<"COUNT", 0, 32, Read, "Octet count for frames transmitted without error Counts total octets (includes header and FCS fields).">,
    ], "Octet Count for Frames Transmitted w/o Error Statistic Register">,
    Register<"RMON_R_PACKETS", 0x284, 32, [
      Field<"COUNT", 0, 16, Read, "Number of packets received">,
    ], "Rx Packet Count Statistic Register">,
    Register<"RMON_R_BC_PKT", 0x288, 32, [
      Field<"COUNT", 0, 16, Read, "Number of receive broadcast packets">,
    ], "Rx Broadcast Packets Statistic Register">,
    Register<"RMON_R_MC_PKT", 0x28c, 32, [
      Field<"COUNT", 0, 16, Read, "Number of receive multicast packets">,
    ], "Rx Multicast Packets Statistic Register">,
    Register<"RMON_R_CRC_ALIGN", 0x290, 32, [
      Field<"COUNT", 0, 16, Read, "Number of receive packets with CRC or align error">,
    ], "Rx Packets with CRC/Align Error Statistic Register">,
    Register<"RMON_R_UNDERSIZE", 0x294, 32, [
      Field<"COUNT", 0, 16, Read, "Number of receive packets with less than 64 bytes and good CRC">,
    ], "Rx Packets with Less Than 64 Bytes and Good CRC Statistic Register">,
    Register<"RMON_R_OVERSIZE", 0x298, 32, [
      Field<"COUNT", 0, 16, Read, "Number of receive packets greater than MAX_FL and good CRC">,
    ], "Rx Packets Greater Than MAX_FL and Good CRC Statistic Register">,
    Register<"RMON_R_FRAG", 0x29c, 32, [
      Field<"COUNT", 0, 16, Read, "Number of receive packets with less than 64 bytes and bad CRC">,
    ], "Rx Packets Less Than 64 Bytes and Bad CRC Statistic Register">,
    Register<"RMON_R_JAB", 0x2a0, 32, [
      Field<"COUNT", 0, 16, Read, "Number of receive packets greater than MAX_FL and bad CRC">,
    ], "Rx Packets Greater Than MAX_FL Bytes and Bad CRC Statistic Register">,
    Register<"RMON_R_RESVD_0", 0x2a4, 32, [
    ], "Reserved Statistic Register">,
    Register<"RMON_R_P64", 0x2a8, 32, [
      Field<"COUNT", 0, 16, Read, "Number of 64-byte receive packets">,
    ], "Rx 64-Byte Packets Statistic Register">,
    Register<"RMON_R_P65TO127", 0x2ac, 32, [
      Field<"COUNT", 0, 16, Read, "Number of 65- to 127-byte recieve packets">,
    ], "Rx 65- to 127-Byte Packets Statistic Register">,
    Register<"RMON_R_P128TO255", 0x2b0, 32, [
      Field<"COUNT", 0, 16, Read, "Number of 128- to 255-byte recieve packets">,
    ], "Rx 128- to 255-Byte Packets Statistic Register">,
    Register<"RMON_R_P256TO511", 0x2b4, 32, [
      Field<"COUNT", 0, 16, Read, "Number of 256- to 511-byte recieve packets">,
    ], "Rx 256- to 511-Byte Packets Statistic Register">,
    Register<"RMON_R_P512TO1023", 0x2b8, 32, [
      Field<"COUNT", 0, 16, Read, "Number of 512- to 1023-byte recieve packets">,
    ], "Rx 512- to 1023-Byte Packets Statistic Register">,
    Register<"RMON_R_P1024TO2047", 0x2bc, 32, [
      Field<"COUNT", 0, 16, Read, "Number of 1024- to 2047-byte recieve packets">,
    ], "Rx 1024- to 2047-Byte Packets Statistic Register">,
    Register<"RMON_R_P_GTE2048", 0x2c0, 32, [
      Field<"COUNT", 0, 16, Read, "Number of greater-than-2048-byte recieve packets">,
    ], "Rx Packets Greater than 2048 Bytes Statistic Register">,
    Register<"RMON_R_OCTETS", 0x2c4, 32, [
      Field<"COUNT", 0, 32, Read, "Number of receive octets">,
    ], "Rx Octets Statistic Register">,
    Register<"IEEE_R_DROP", 0x2c8, 32, [
      Field<"COUNT", 0, 16, Read, "Frame count">,
    ], "Frames not Counted Correctly Statistic Register">,
    Register<"IEEE_R_FRAME_OK", 0x2cc, 32, [
      Field<"COUNT", 0, 16, Read, "Number of frames received OK">,
    ], "Frames Received OK Statistic Register">,
    Register<"IEEE_R_CRC", 0x2d0, 32, [
      Field<"COUNT", 0, 16, Read, "Number of frames received with CRC error">,
    ], "Frames Received with CRC Error Statistic Register">,
    Register<"IEEE_R_ALIGN", 0x2d4, 32, [
      Field<"COUNT", 0, 16, Read, "Number of frames received with alignment error">,
    ], "Frames Received with Alignment Error Statistic Register">,
    Register<"IEEE_R_MACERR", 0x2d8, 32, [
      Field<"COUNT", 0, 16, Read, "Receive FIFO overflow count">,
    ], "Receive FIFO Overflow Count Statistic Register">,
    Register<"IEEE_R_FDXFC", 0x2dc, 32, [
      Field<"COUNT", 0, 16, Read, "Number of flow-control pause frames received">,
    ], "Flow Control Pause Frames Received Statistic Register">,
    Register<"IEEE_R_OCTETS_OK", 0x2e0, 32, [
      Field<"COUNT", 0, 32, Read, "Number of octets for frames received without error">,
    ], "Octet Count for Frames Received without Error Statistic Register">,
    Register<"ATCR", 0x400, 32, [
      Field<"EN", 0, 1, ReadWrite, "Enable Timer", [
        Enum<"EN_0", 0, "The timer stops at the current value.">,
        Enum<"EN_1", 1, "The timer starts incrementing.">,
      ]>,
      Field<"OFFEN", 2, 1, ReadWrite, "Enable One-Shot Offset Event", [
        Enum<"OFFEN_0", 0, "Disable.">,
        Enum<"OFFEN_1", 1, "The timer can be reset to zero when the given offset time is reached (offset event). The field is cleared when the offset event is reached, so no further event occurs until the field is set again. The timer offset value must be set before setting this field.">,
      ]>,
      Field<"OFFRST", 3, 1, ReadWrite, "Reset Timer On Offset Event", [
        Enum<"OFFRST_0", 0, "The timer is not affected and no action occurs, besides clearing OFFEN, when the offset is reached.">,
        Enum<"OFFRST_1", 1, "If OFFEN is set, the timer resets to zero when the offset setting is reached. The offset event does not cause a timer interrupt.">,
      ]>,
      Field<"PEREN", 4, 1, ReadWrite, "Enable Periodical Event", [
        Enum<"PEREN_0", 0, "Disable.">,
        Enum<"PEREN_1", 1, "A period event interrupt can be generated (EIR[TS_TIMER]) and the event signal output is asserted when the timer wraps around according to the periodic setting ATPER. The timer period value must be set before setting this bit. Not all devices contain the event signal output. See the chip configuration details.">,
      ]>,
      Field<"PINPER", 7, 1, ReadWrite, "Enables event signal output assertion on period event", [
        Enum<"PINPER_0", 0, "Disable.">,
        Enum<"PINPER_1", 1, "Enable.">,
      ]>,
      Field<"RESTART", 9, 1, ReadWrite, "Reset Timer">,
      Field<"CAPTURE", 11, 1, ReadWrite, "Capture Timer Value", [
        Enum<"CAPTURE_0", 0, "No effect.">,
        Enum<"CAPTURE_1", 1, "The current time is captured and can be read from the ATVR register.">,
      ]>,
      Field<"SLAVE", 13, 1, ReadWrite, "Enable Timer Slave Mode", [
        Enum<"SLAVE_0", 0, "The timer is active and all configuration fields in this register are relevant.">,
        Enum<"SLAVE_1", 1, "The internal timer is disabled and the externally provided timer value is used. All other fields, except CAPTURE, in this register have no effect. CAPTURE can still be used to capture the current timer value.">,
      ]>,
    ], "Adjustable Timer Control Register">,
    Register<"ATVR", 0x404, 32, [
      Field<"ATIME", 0, 32, ReadWrite, "A write sets the timer">,
    ], "Timer Value Register">,
    Register<"ATOFF", 0x408, 32, [
      Field<"OFFSET", 0, 32, ReadWrite, "Offset value for one-shot event generation">,
    ], "Timer Offset Register">,
    Register<"ATPER", 0x40c, 32, [
      Field<"PERIOD", 0, 32, ReadWrite, "Value for generating periodic events">,
    ], "Timer Period Register">,
    Register<"ATCOR", 0x410, 32, [
      Field<"COR", 0, 31, ReadWrite, "Correction Counter Wrap-Around Value">,
    ], "Timer Correction Register">,
    Register<"ATINC", 0x414, 32, [
      Field<"INC", 0, 7, ReadWrite, "Clock Period Of The Timestamping Clock (ts_clk) In Nanoseconds">,
      Field<"INC_CORR", 8, 7, ReadWrite, "Correction Increment Value">,
    ], "Time-Stamping Clock Period Register">,
    Register<"ATSTMP", 0x418, 32, [
      Field<"TIMESTAMP", 0, 32, Read, "Timestamp of the last frame transmitted by the core that had TxBD[TS] set">,
    ], "Timestamp of Last Transmitted Frame">,
    Register<"TGSR", 0x604, 32, [
      Field<"TF0", 0, 1, ReadWriteOneToClear, "Copy Of Timer Flag For Channel 0", [
        Enum<"TF0_0", 0, "Timer Flag for Channel 0 is clear">,
        Enum<"TF0_1", 1, "Timer Flag for Channel 0 is set">,
      ]>,
      Field<"TF1", 1, 1, ReadWriteOneToClear, "Copy Of Timer Flag For Channel 1", [
        Enum<"TF1_0", 0, "Timer Flag for Channel 1 is clear">,
        Enum<"TF1_1", 1, "Timer Flag for Channel 1 is set">,
      ]>,
      Field<"TF2", 2, 1, ReadWriteOneToClear, "Copy Of Timer Flag For Channel 2", [
        Enum<"TF2_0", 0, "Timer Flag for Channel 2 is clear">,
        Enum<"TF2_1", 1, "Timer Flag for Channel 2 is set">,
      ]>,
      Field<"TF3", 3, 1, ReadWriteOneToClear, "Copy Of Timer Flag For Channel 3", [
        Enum<"TF3_0", 0, "Timer Flag for Channel 3 is clear">,
        Enum<"TF3_1", 1, "Timer Flag for Channel 3 is set">,
      ]>,
    ], "Timer Global Status Register">,
    Register<"TCSR0", 0x608, 32, [
      Field<"TDRE", 0, 1, ReadWrite, "Timer DMA Request Enable", [
        Enum<"TDRE_0", 0, "DMA request is disabled">,
        Enum<"TDRE_1", 1, "DMA request is enabled">,
      ]>,
      Field<"TMODE", 2, 4, ReadWrite, "Timer Mode", [
        Enum<"TMODE_0", 0, "Timer Channel is disabled.">,
        Enum<"TMODE_1", 1, "Timer Channel is configured for Input Capture on rising edge.">,
        Enum<"TMODE_2", 2, "Timer Channel is configured for Input Capture on falling edge.">,
        Enum<"TMODE_3", 3, "Timer Channel is configured for Input Capture on both edges.">,
        Enum<"TMODE_4", 4, "Timer Channel is configured for Output Compare - software only.">,
        Enum<"TMODE_5", 5, "Timer Channel is configured for Output Compare - toggle output on compare.">,
        Enum<"TMODE_6", 6, "Timer Channel is configured for Output Compare - clear output on compare.">,
        Enum<"TMODE_7", 7, "Timer Channel is configured for Output Compare - set output on compare.">,
        Enum<"TMODE_10", 10, "Timer Channel is configured for Output Compare - clear output on compare, set output on overflow.">,
        Enum<"TMODE_14", 14, "Timer Channel is configured for Output Compare - pulse output low on compare for 1 to 32 1588-clock cycles as specified by TPWC.">,
        Enum<"TMODE_15", 15, "Timer Channel is configured for Output Compare - pulse output high on compare for 1 to 32 1588-clock cycles as specified by TPWC.">,
      ]>,
      Field<"TIE", 6, 1, ReadWrite, "Timer Interrupt Enable", [
        Enum<"TIE_0", 0, "Interrupt is disabled">,
        Enum<"TIE_1", 1, "Interrupt is enabled">,
      ]>,
      Field<"TF", 7, 1, ReadWriteOneToClear, "Timer Flag", [
        Enum<"TF_0", 0, "Input Capture or Output Compare has not occurred.">,
        Enum<"TF_1", 1, "Input Capture or Output Compare has occurred.">,
      ]>,
      Field<"TPWC", 11, 5, ReadWrite, "Timer PulseWidth Control", [
        Enum<"TPWC_0", 0, "Pulse width is one 1588-clock cycle.">,
        Enum<"TPWC_1", 1, "Pulse width is two 1588-clock cycles.">,
        Enum<"TPWC_2", 2, "Pulse width is three 1588-clock cycles.">,
        Enum<"TPWC_3", 3, "Pulse width is four 1588-clock cycles.">,
        Enum<"TPWC_31", 31, "Pulse width is 32 1588-clock cycles.">,
      ]>,
    ], "Timer Control Status Register">,
    Register<"TCCR0", 0x60c, 32, [
      Field<"TCC", 0, 32, ReadWrite, "Timer Capture Compare">,
    ], "Timer Compare Capture Register">,
    Register<"TCSR1", 0x610, 32, [
      Field<"TDRE", 0, 1, ReadWrite, "Timer DMA Request Enable", [
        Enum<"TDRE_0", 0, "DMA request is disabled">,
        Enum<"TDRE_1", 1, "DMA request is enabled">,
      ]>,
      Field<"TMODE", 2, 4, ReadWrite, "Timer Mode", [
        Enum<"TMODE_0", 0, "Timer Channel is disabled.">,
        Enum<"TMODE_1", 1, "Timer Channel is configured for Input Capture on rising edge.">,
        Enum<"TMODE_2", 2, "Timer Channel is configured for Input Capture on falling edge.">,
        Enum<"TMODE_3", 3, "Timer Channel is configured for Input Capture on both edges.">,
        Enum<"TMODE_4", 4, "Timer Channel is configured for Output Compare - software only.">,
        Enum<"TMODE_5", 5, "Timer Channel is configured for Output Compare - toggle output on compare.">,
        Enum<"TMODE_6", 6, "Timer Channel is configured for Output Compare - clear output on compare.">,
        Enum<"TMODE_7", 7, "Timer Channel is configured for Output Compare - set output on compare.">,
        Enum<"TMODE_10", 10, "Timer Channel is configured for Output Compare - clear output on compare, set output on overflow.">,
        Enum<"TMODE_14", 14, "Timer Channel is configured for Output Compare - pulse output low on compare for 1 to 32 1588-clock cycles as specified by TPWC.">,
        Enum<"TMODE_15", 15, "Timer Channel is configured for Output Compare - pulse output high on compare for 1 to 32 1588-clock cycles as specified by TPWC.">,
      ]>,
      Field<"TIE", 6, 1, ReadWrite, "Timer Interrupt Enable", [
        Enum<"TIE_0", 0, "Interrupt is disabled">,
        Enum<"TIE_1", 1, "Interrupt is enabled">,
      ]>,
      Field<"TF", 7, 1, ReadWriteOneToClear, "Timer Flag", [
        Enum<"TF_0", 0, "Input Capture or Output Compare has not occurred.">,
        Enum<"TF_1", 1, "Input Capture or Output Compare has occurred.">,
      ]>,
      Field<"TPWC", 11, 5, ReadWrite, "Timer PulseWidth Control", [
        Enum<"TPWC_0", 0, "Pulse width is one 1588-clock cycle.">,
        Enum<"TPWC_1", 1, "Pulse width is two 1588-clock cycles.">,
        Enum<"TPWC_2", 2, "Pulse width is three 1588-clock cycles.">,
        Enum<"TPWC_3", 3, "Pulse width is four 1588-clock cycles.">,
        Enum<"TPWC_31", 31, "Pulse width is 32 1588-clock cycles.">,
      ]>,
    ], "Timer Control Status Register">,
    Register<"TCCR1", 0x614, 32, [
      Field<"TCC", 0, 32, ReadWrite, "Timer Capture Compare">,
    ], "Timer Compare Capture Register">,
    Register<"TCSR2", 0x618, 32, [
      Field<"TDRE", 0, 1, ReadWrite, "Timer DMA Request Enable", [
        Enum<"TDRE_0", 0, "DMA request is disabled">,
        Enum<"TDRE_1", 1, "DMA request is enabled">,
      ]>,
      Field<"TMODE", 2, 4, ReadWrite, "Timer Mode", [
        Enum<"TMODE_0", 0, "Timer Channel is disabled.">,
        Enum<"TMODE_1", 1, "Timer Channel is configured for Input Capture on rising edge.">,
        Enum<"TMODE_2", 2, "Timer Channel is configured for Input Capture on falling edge.">,
        Enum<"TMODE_3", 3, "Timer Channel is configured for Input Capture on both edges.">,
        Enum<"TMODE_4", 4, "Timer Channel is configured for Output Compare - software only.">,
        Enum<"TMODE_5", 5, "Timer Channel is configured for Output Compare - toggle output on compare.">,
        Enum<"TMODE_6", 6, "Timer Channel is configured for Output Compare - clear output on compare.">,
        Enum<"TMODE_7", 7, "Timer Channel is configured for Output Compare - set output on compare.">,
        Enum<"TMODE_10", 10, "Timer Channel is configured for Output Compare - clear output on compare, set output on overflow.">,
        Enum<"TMODE_14", 14, "Timer Channel is configured for Output Compare - pulse output low on compare for 1 to 32 1588-clock cycles as specified by TPWC.">,
        Enum<"TMODE_15", 15, "Timer Channel is configured for Output Compare - pulse output high on compare for 1 to 32 1588-clock cycles as specified by TPWC.">,
      ]>,
      Field<"TIE", 6, 1, ReadWrite, "Timer Interrupt Enable", [
        Enum<"TIE_0", 0, "Interrupt is disabled">,
        Enum<"TIE_1", 1, "Interrupt is enabled">,
      ]>,
      Field<"TF", 7, 1, ReadWriteOneToClear, "Timer Flag", [
        Enum<"TF_0", 0, "Input Capture or Output Compare has not occurred.">,
        Enum<"TF_1", 1, "Input Capture or Output Compare has occurred.">,
      ]>,
      Field<"TPWC", 11, 5, ReadWrite, "Timer PulseWidth Control", [
        Enum<"TPWC_0", 0, "Pulse width is one 1588-clock cycle.">,
        Enum<"TPWC_1", 1, "Pulse width is two 1588-clock cycles.">,
        Enum<"TPWC_2", 2, "Pulse width is three 1588-clock cycles.">,
        Enum<"TPWC_3", 3, "Pulse width is four 1588-clock cycles.">,
        Enum<"TPWC_31", 31, "Pulse width is 32 1588-clock cycles.">,
      ]>,
    ], "Timer Control Status Register">,
    Register<"TCCR2", 0x61c, 32, [
      Field<"TCC", 0, 32, ReadWrite, "Timer Capture Compare">,
    ], "Timer Compare Capture Register">,
    Register<"TCSR3", 0x620, 32, [
      Field<"TDRE", 0, 1, ReadWrite, "Timer DMA Request Enable", [
        Enum<"TDRE_0", 0, "DMA request is disabled">,
        Enum<"TDRE_1", 1, "DMA request is enabled">,
      ]>,
      Field<"TMODE", 2, 4, ReadWrite, "Timer Mode", [
        Enum<"TMODE_0", 0, "Timer Channel is disabled.">,
        Enum<"TMODE_1", 1, "Timer Channel is configured for Input Capture on rising edge.">,
        Enum<"TMODE_2", 2, "Timer Channel is configured for Input Capture on falling edge.">,
        Enum<"TMODE_3", 3, "Timer Channel is configured for Input Capture on both edges.">,
        Enum<"TMODE_4", 4, "Timer Channel is configured for Output Compare - software only.">,
        Enum<"TMODE_5", 5, "Timer Channel is configured for Output Compare - toggle output on compare.">,
        Enum<"TMODE_6", 6, "Timer Channel is configured for Output Compare - clear output on compare.">,
        Enum<"TMODE_7", 7, "Timer Channel is configured for Output Compare - set output on compare.">,
        Enum<"TMODE_10", 10, "Timer Channel is configured for Output Compare - clear output on compare, set output on overflow.">,
        Enum<"TMODE_14", 14, "Timer Channel is configured for Output Compare - pulse output low on compare for 1 to 32 1588-clock cycles as specified by TPWC.">,
        Enum<"TMODE_15", 15, "Timer Channel is configured for Output Compare - pulse output high on compare for 1 to 32 1588-clock cycles as specified by TPWC.">,
      ]>,
      Field<"TIE", 6, 1, ReadWrite, "Timer Interrupt Enable", [
        Enum<"TIE_0", 0, "Interrupt is disabled">,
        Enum<"TIE_1", 1, "Interrupt is enabled">,
      ]>,
      Field<"TF", 7, 1, ReadWriteOneToClear, "Timer Flag", [
        Enum<"TF_0", 0, "Input Capture or Output Compare has not occurred.">,
        Enum<"TF_1", 1, "Input Capture or Output Compare has occurred.">,
      ]>,
      Field<"TPWC", 11, 5, ReadWrite, "Timer PulseWidth Control", [
        Enum<"TPWC_0", 0, "Pulse width is one 1588-clock cycle.">,
        Enum<"TPWC_1", 1, "Pulse width is two 1588-clock cycles.">,
        Enum<"TPWC_2", 2, "Pulse width is three 1588-clock cycles.">,
        Enum<"TPWC_3", 3, "Pulse width is four 1588-clock cycles.">,
        Enum<"TPWC_31", 31, "Pulse width is 32 1588-clock cycles.">,
      ]>,
    ], "Timer Control Status Register">,
    Register<"TCCR3", 0x624, 32, [
      Field<"TCC", 0, 32, ReadWrite, "Timer Capture Compare">,
    ], "Timer Compare Capture Register">,
  ];
}

class ENETInstance<string Name, int Base> : PeripheralInstance<Name, Base, ENETPeripheral>;
def ENET2 : ENETInstance<"ENET2", 0x402d4000>;
def ENET : ENETInstance<"ENET", 0x402d8000>;

#endif // _PERIPHERALS_ENET_TD
