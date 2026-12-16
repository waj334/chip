#ifndef _PERIPHERALS_CAN1_TD
#define _PERIPHERALS_CAN1_TD

include "base.td"

def CAN1Peripheral : PeripheralType<"CAN1", "FLEXCAN"> {
  let accessWidth = 32;
  let registers = [
    Register<"MCR", 0x0, 32, [
      Field<"MAXMB", 0, 7, ReadWrite, "This 7-bit field defines the number of the last Message Buffers that will take part in the matching and arbitration processes">,
      Field<"IDAM", 8, 2, ReadWrite, "This 2-bit field identifies the format of the elements of the Rx FIFO filter table, as shown below", [
        Enum<"IDAM_0", 0, "Format A One full ID (standard or extended) per ID filter Table element.">,
        Enum<"IDAM_1", 1, "Format B Two full standard IDs or two partial 14-bit extended IDs per ID filter Table element.">,
        Enum<"IDAM_2", 2, "Format C Four partial 8-bit IDs (standard or extended) per ID filter Table element.">,
        Enum<"IDAM_3", 3, "Format D All frames rejected.">,
      ]>,
      Field<"AEN", 12, 1, ReadWrite, "This bit is supplied for backwards compatibility reasons", [
        Enum<"AEN_0", 0, "Abort disabled">,
        Enum<"AEN_1", 1, "Abort enabled">,
      ]>,
      Field<"LPRIOEN", 13, 1, ReadWrite, "This bit is provided for backwards compatibility reasons", [
        Enum<"LPRIOEN_0", 0, "Local Priority disabled">,
        Enum<"LPRIOEN_1", 1, "Local Priority enabled">,
      ]>,
      Field<"IRMQ", 16, 1, ReadWrite, "This bit indicates whether Rx matching process will be based either on individual masking and queue or on masking scheme with RXMGMASK, RX14MASK and RX15MASK, RXFGMASK", [
        Enum<"IRMQ_0", 0, "Individual Rx masking and queue feature are disabled.For backward compatibility, the reading of C/S word locks the MB even if it is EMPTY.">,
        Enum<"IRMQ_1", 1, "Individual Rx masking and queue feature are enabled.">,
      ]>,
      Field<"SRXDIS", 17, 1, ReadWrite, "This bit defines whether FlexCAN is allowed to receive frames transmitted by itself", [
        Enum<"SRXDIS_0", 0, "Self reception enabled">,
        Enum<"SRXDIS_1", 1, "Self reception disabled">,
      ]>,
      Field<"WAKSRC", 19, 1, ReadWrite, "This bit defines whether the integrated low-pass filter is applied to protect the FLEXCAN_RX input from spurious wake up", [
        Enum<"WAKSRC_0", 0, "FLEXCAN uses the unfiltered FLEXCAN_RX input to detect recessive to dominant edges on the CAN bus.">,
        Enum<"WAKSRC_1", 1, "FLEXCAN uses the filtered FLEXCAN_RX input to detect recessive to dominant edges on the CAN bus">,
      ]>,
      Field<"LPMACK", 20, 1, Read, "This read-only bit indicates that FLEXCAN is either in Disable Mode or Stop Mode", [
        Enum<"LPMACK_0", 0, "FLEXCAN not in any of the low power modes">,
        Enum<"LPMACK_1", 1, "FLEXCAN is either in Disable Mode, or Stop mode">,
      ]>,
      Field<"WRNEN", 21, 1, ReadWrite, "When asserted, this bit enables the generation of the TWRN_INT and RWRN_INT flags in the Error and Status Register", [
        Enum<"WRNEN_0", 0, "TWRN_INT and RWRN_INT bits are zero, independent of the values in the error counters.">,
        Enum<"WRNEN_1", 1, "TWRN_INT and RWRN_INT bits are set when the respective error counter transition from <96 to >= 96.">,
      ]>,
      Field<"SLFWAK", 22, 1, ReadWrite, "This bit enables the Self Wake Up feature when FLEXCAN is in Stop Mode", [
        Enum<"SLFWAK_0", 0, "FLEXCAN Self Wake Up feature is disabled">,
        Enum<"SLFWAK_1", 1, "FLEXCAN Self Wake Up feature is enabled">,
      ]>,
      Field<"SUPV", 23, 1, ReadWrite, "This bit configures some of the FLEXCAN registers to be either in Supervisor or User Mode", [
        Enum<"SUPV_0", 0, "FlexCAN is in User Mode. Affected registers allow both Supervisor and Unrestricted accesses">,
        Enum<"SUPV_1", 1, "FlexCAN is in Supervisor Mode. Affected registers allow only Supervisor access. Unrestricted access behaves as though the access was done to an unimplemented register location">,
      ]>,
      Field<"FRZACK", 24, 1, Read, "This read-only bit indicates that FLEXCAN is in Freeze Mode and its prescaler is stopped", [
        Enum<"FRZACK_0", 0, "FLEXCAN not in Freeze Mode, prescaler running">,
        Enum<"FRZACK_1", 1, "FLEXCAN in Freeze Mode, prescaler stopped">,
      ]>,
      Field<"SOFTRST", 25, 1, ReadWrite, "When this bit is asserted, FlexCAN resets its internal state machines and some of the memory mapped registers", [
        Enum<"SOFTRST_0", 0, "No reset request">,
        Enum<"SOFTRST_1", 1, "Reset the registers">,
      ]>,
      Field<"WAKMSK", 26, 1, ReadWrite, "This bit enables the Wake Up Interrupt generation.", [
        Enum<"WAKMSK_0", 0, "Wake Up Interrupt is disabled">,
        Enum<"WAKMSK_1", 1, "Wake Up Interrupt is enabled">,
      ]>,
      Field<"NOTRDY", 27, 1, Read, "This read-only bit indicates that FLEXCAN is either in Disable Mode, Stop Mode or Freeze Mode", [
        Enum<"NOTRDY_0", 0, "FLEXCAN module is either in Normal Mode, Listen-Only Mode or Loop-Back Mode">,
        Enum<"NOTRDY_1", 1, "FLEXCAN module is either in Disable Mode, Stop Mode or Freeze Mode">,
      ]>,
      Field<"HALT", 28, 1, ReadWrite, "Assertion of this bit puts the FLEXCAN module into Freeze Mode", [
        Enum<"HALT_0", 0, "No Freeze Mode request.">,
        Enum<"HALT_1", 1, "Enters Freeze Mode if the FRZ bit is asserted.">,
      ]>,
      Field<"RFEN", 29, 1, ReadWrite, "This bit controls whether the Rx FIFO feature is enabled or not", [
        Enum<"RFEN_0", 0, "FIFO not enabled">,
        Enum<"RFEN_1", 1, "FIFO enabled">,
      ]>,
      Field<"FRZ", 30, 1, ReadWrite, "The FRZ bit specifies the FLEXCAN behavior when the HALT bit in the MCR Register is set or when Debug Mode is requested at Arm level", [
        Enum<"FRZ_0", 0, "Not enabled to enter Freeze Mode">,
        Enum<"FRZ_1", 1, "Enabled to enter Freeze Mode">,
      ]>,
      Field<"MDIS", 31, 1, ReadWrite, "This bit controls whether FLEXCAN is enabled or not", [
        Enum<"MDIS_0", 0, "Enable the FLEXCAN module">,
        Enum<"MDIS_1", 1, "Disable the FLEXCAN module">,
      ]>,
    ], "Module Configuration Register">,
    Register<"CTRL1", 0x4, 32, [
      Field<"PROPSEG", 0, 3, ReadWrite, "This 3-bit field defines the length of the Propagation Segment in the bit time">,
      Field<"LOM", 3, 1, ReadWrite, "This bit configures FLEXCAN to operate in Listen Only Mode", [
        Enum<"LOM_0", 0, "Listen Only Mode is deactivated">,
        Enum<"LOM_1", 1, "FLEXCAN module operates in Listen Only Mode">,
      ]>,
      Field<"LBUF", 4, 1, ReadWrite, "This bit defines the ordering mechanism for Message Buffer transmission", [
        Enum<"LBUF_0", 0, "Buffer with highest priority is transmitted first">,
        Enum<"LBUF_1", 1, "Lowest number buffer is transmitted first">,
      ]>,
      Field<"TSYN", 5, 1, ReadWrite, "This bit enables a mechanism that resets the free-running timer each time a message is received in Message Buffer 0", [
        Enum<"TSYN_0", 0, "Timer Sync feature disabled">,
        Enum<"TSYN_1", 1, "Timer Sync feature enabled">,
      ]>,
      Field<"BOFFREC", 6, 1, ReadWrite, "This bit defines how FLEXCAN recovers from Bus Off state", [
        Enum<"BOFFREC_0", 0, "Automatic recovering from Bus Off state enabled, according to CAN Spec 2.0 part B">,
        Enum<"BOFFREC_1", 1, "Automatic recovering from Bus Off state disabled">,
      ]>,
      Field<"SMP", 7, 1, ReadWrite, "This bit defines the sampling mode of CAN bits at the FLEXCAN_RX", [
        Enum<"SMP_0", 0, "Just one sample is used to determine the bit value">,
        Enum<"SMP_1", 1, "Three samples are used to determine the value of the received bit: the regular one (sample point) and 2 preceding samples, a majority rule is used">,
      ]>,
      Field<"RWRNMSK", 10, 1, ReadWrite, "This bit provides a mask for the Rx Warning Interrupt associated with the RWRN_INT flag in the Error and Status Register", [
        Enum<"RWRNMSK_0", 0, "Rx Warning Interrupt disabled">,
        Enum<"RWRNMSK_1", 1, "Rx Warning Interrupt enabled">,
      ]>,
      Field<"TWRNMSK", 11, 1, ReadWrite, "This bit provides a mask for the Tx Warning Interrupt associated with the TWRN_INT flag in the Error and Status Register", [
        Enum<"TWRNMSK_0", 0, "Tx Warning Interrupt disabled">,
        Enum<"TWRNMSK_1", 1, "Tx Warning Interrupt enabled">,
      ]>,
      Field<"LPB", 12, 1, ReadWrite, "This bit configures FlexCAN to operate in Loop-Back Mode", [
        Enum<"LPB_0", 0, "Loop Back disabled">,
        Enum<"LPB_1", 1, "Loop Back enabled">,
      ]>,
      Field<"ERRMSK", 14, 1, ReadWrite, "This bit provides a mask for the Error Interrupt.", [
        Enum<"ERRMSK_0", 0, "Error interrupt disabled">,
        Enum<"ERRMSK_1", 1, "Error interrupt enabled">,
      ]>,
      Field<"BOFFMSK", 15, 1, ReadWrite, "This bit provides a mask for the Bus Off Interrupt.", [
        Enum<"BOFFMSK_0", 0, "Bus Off interrupt disabled">,
        Enum<"BOFFMSK_1", 1, "Bus Off interrupt enabled">,
      ]>,
      Field<"PSEG2", 16, 3, ReadWrite, "This 3-bit field defines the length of Phase Buffer Segment 2 in the bit time">,
      Field<"PSEG1", 19, 3, ReadWrite, "This 3-bit field defines the length of Phase Buffer Segment 1 in the bit time">,
      Field<"RJW", 22, 2, ReadWrite, "This 2-bit field defines the maximum number of time quanta One time quantum is equal to the Sclock period">,
      Field<"PRESDIV", 24, 8, ReadWrite, "This 8-bit field defines the ratio between the PE clock frequency and the Serial Clock (Sclock) frequency">,
    ], "Control 1 Register">,
    Register<"TIMER", 0x8, 32, [
      Field<"TIMER", 0, 16, ReadWrite, "TIMER">,
    ], "Free Running Timer Register">,
    Register<"RXMGMASK", 0x10, 32, [
      Field<"MG", 0, 32, ReadWrite, "These bits mask the Mailbox filter bits as shown in the figure above", [
        Enum<"MG_0", 0, "the corresponding bit in the filter is \"don't care\"">,
        Enum<"MG_1", 1, "The corresponding bit in the filter is checked against the one received">,
      ]>,
    ], "Rx Mailboxes Global Mask Register">,
    Register<"RX14MASK", 0x14, 32, [
      Field<"RX14M", 0, 32, ReadWrite, "These bits mask Mailbox 14 filter bits in the same fashion as RXMGMASK masks other Mailboxes filters (see RXMGMASKRx Mailboxes Global Mask Register )", [
        Enum<"RX14M_0", 0, "the corresponding bit in the filter is \"don't care\"">,
        Enum<"RX14M_1", 1, "The corresponding bit in the filter is checked">,
      ]>,
    ], "Rx Buffer 14 Mask Register">,
    Register<"RX15MASK", 0x18, 32, [
      Field<"RX15M", 0, 32, ReadWrite, "These bits mask Mailbox 15 filter bits in the same fashion as RXMGMASK masks other Mailboxes filters (see RXMGMASKRx Mailboxes Global Mask Register )", [
        Enum<"RX15M_0", 0, "the corresponding bit in the filter is \"don't care\"">,
        Enum<"RX15M_1", 1, "The corresponding bit in the filter is checked">,
      ]>,
    ], "Rx Buffer 15 Mask Register">,
    Register<"ECR", 0x1c, 32, [
      Field<"TX_ERR_COUNTER", 0, 8, ReadWrite, "Tx_Err_Counter">,
      Field<"RX_ERR_COUNTER", 8, 8, ReadWrite, "Rx_Err_Counter">,
    ], "Error Counter Register">,
    Register<"ESR1", 0x20, 32, [
      Field<"WAKINT", 0, 1, ReadWrite, "When FLEXCAN is Stop Mode and a recessive to dominant transition is detected on the CAN bus and if the WAK_MSK bit in the MCR Register is set, an interrupt is generated to the Arm", [
        Enum<"WAKINT_0", 0, "No such occurrence">,
        Enum<"WAKINT_1", 1, "Indicates a recessive to dominant transition received on the CAN bus when the FLEXCAN module is in Stop Mode">,
      ]>,
      Field<"ERRINT", 1, 1, ReadWrite, "This bit indicates that at least one of the Error Bits (bits 15-10) is set", [
        Enum<"ERRINT_0", 0, "No such occurrence">,
        Enum<"ERRINT_1", 1, "Indicates setting of any Error Bit in the Error and Status Register">,
      ]>,
      Field<"BOFFINT", 2, 1, ReadWrite, "This bit is set when FLEXCAN enters 'Bus Off' state", [
        Enum<"BOFFINT_0", 0, "No such occurrence">,
        Enum<"BOFFINT_1", 1, "FLEXCAN module entered 'Bus Off' state">,
      ]>,
      Field<"RX", 3, 1, Read, "This bit indicates if FlexCAN is receiving a message. Refer to .", [
        Enum<"RX_0", 0, "FLEXCAN is receiving a message">,
        Enum<"RX_1", 1, "FLEXCAN is transmitting a message">,
      ]>,
      Field<"FLTCONF", 4, 2, Read, "If the LOM bit in the Control Register is asserted, after some delay that depends on the CAN bit timing the FLT_CONF field will indicate \"Error Passive\"", [
        Enum<"FLTCONF_0", 0, "Error Active">,
        Enum<"FLTCONF_1", 1, "Error Passive">,
      ]>,
      Field<"TX", 6, 1, Read, "This bit indicates if FLEXCAN is transmitting a message.Refer to .", [
        Enum<"TX_0", 0, "FLEXCAN is receiving a message">,
        Enum<"TX_1", 1, "FLEXCAN is transmitting a message">,
      ]>,
      Field<"IDLE", 7, 1, Read, "This bit indicates when CAN bus is in IDLE state.Refer to .", [
        Enum<"IDLE_0", 0, "No such occurrence">,
        Enum<"IDLE_1", 1, "CAN bus is now IDLE">,
      ]>,
      Field<"RXWRN", 8, 1, Read, "This bit indicates when repetitive errors are occurring during message reception.", [
        Enum<"RXWRN_0", 0, "No such occurrence">,
        Enum<"RXWRN_1", 1, "Rx_Err_Counter >= 96">,
      ]>,
      Field<"TXWRN", 9, 1, Read, "This bit indicates when repetitive errors are occurring during message transmission.", [
        Enum<"TXWRN_0", 0, "No such occurrence">,
        Enum<"TXWRN_1", 1, "TX_Err_Counter >= 96">,
      ]>,
      Field<"STFERR", 10, 1, Read, "This bit indicates that a Stuffing Error has been detected.", [
        Enum<"STFERR_0", 0, "No such occurrence.">,
        Enum<"STFERR_1", 1, "A Stuffing Error occurred since last read of this register.">,
      ]>,
      Field<"FRMERR", 11, 1, Read, "This bit indicates that a Form Error has been detected by the receiver node, i", [
        Enum<"FRMERR_0", 0, "No such occurrence">,
        Enum<"FRMERR_1", 1, "A Form Error occurred since last read of this register">,
      ]>,
      Field<"CRCERR", 12, 1, Read, "This bit indicates that a CRC Error has been detected by the receiver node, i", [
        Enum<"CRCERR_0", 0, "No such occurrence">,
        Enum<"CRCERR_1", 1, "A CRC error occurred since last read of this register.">,
      ]>,
      Field<"ACKERR", 13, 1, Read, "This bit indicates that an Acknowledge Error has been detected by the transmitter node, i", [
        Enum<"ACKERR_0", 0, "No such occurrence">,
        Enum<"ACKERR_1", 1, "An ACK error occurred since last read of this register">,
      ]>,
      Field<"BIT0ERR", 14, 1, Read, "This bit indicates when an inconsistency occurs between the transmitted and the received bit in a message", [
        Enum<"BIT0ERR_0", 0, "No such occurrence">,
        Enum<"BIT0ERR_1", 1, "At least one bit sent as dominant is received as recessive">,
      ]>,
      Field<"BIT1ERR", 15, 1, Read, "This bit indicates when an inconsistency occurs between the transmitted and the received bit in a message", [
        Enum<"BIT1ERR_0", 0, "No such occurrence">,
        Enum<"BIT1ERR_1", 1, "At least one bit sent as recessive is received as dominant">,
      ]>,
      Field<"RWRNINT", 16, 1, ReadWrite, "If the WRN_EN bit in MCR is asserted, the RWRN_INT bit is set when the RX_WRN flag transition from '0' to '1', meaning that the Rx error counters reached 96", [
        Enum<"RWRNINT_0", 0, "No such occurrence">,
        Enum<"RWRNINT_1", 1, "The Rx error counter transition from < 96 to >= 96">,
      ]>,
      Field<"TWRNINT", 17, 1, ReadWrite, "If the WRN_EN bit in MCR is asserted, the TWRN_INT bit is set when the TX_WRN flag transition from '0' to '1', meaning that the Tx error counter reached 96", [
        Enum<"TWRNINT_0", 0, "No such occurrence">,
        Enum<"TWRNINT_1", 1, "The Tx error counter transition from < 96 to >= 96">,
      ]>,
      Field<"SYNCH", 18, 1, Read, "This read-only flag indicates whether the FlexCAN is synchronized to the CAN bus and able to participate in the communication process", [
        Enum<"SYNCH_0", 0, "FlexCAN is not synchronized to the CAN bus">,
        Enum<"SYNCH_1", 1, "FlexCAN is synchronized to the CAN bus">,
      ]>,
    ], "Error and Status 1 Register">,
    Register<"IMASK2", 0x24, 32, [
      Field<"BUFHM", 0, 32, ReadWrite, "Each bit enables or disables the respective FLEXCAN Message Buffer (MB32 to MB63) Interrupt", [
        Enum<"BUFHM_0", 0, "The corresponding buffer Interrupt is disabled">,
        Enum<"BUFHM_1", 1, "The corresponding buffer Interrupt is enabled">,
      ]>,
    ], "Interrupt Masks 2 Register">,
    Register<"IMASK1", 0x28, 32, [
      Field<"BUFLM", 0, 32, ReadWrite, "Each bit enables or disables the respective FLEXCAN Message Buffer (MB0 to MB31) Interrupt", [
        Enum<"BUFLM_0", 0, "The corresponding buffer Interrupt is disabled">,
        Enum<"BUFLM_1", 1, "The corresponding buffer Interrupt is enabled">,
      ]>,
    ], "Interrupt Masks 1 Register">,
    Register<"IFLAG2", 0x2c, 32, [
      Field<"BUFHI", 0, 32, ReadWrite, "Each bit flags the respective FLEXCAN Message Buffer (MB32 to MB63) interrupt.", [
        Enum<"BUFHI_0", 0, "No such occurrence">,
        Enum<"BUFHI_1", 1, "The corresponding buffer has successfully completed transmission or reception">,
      ]>,
    ], "Interrupt Flags 2 Register">,
    Register<"IFLAG1", 0x30, 32, [
      Field<"BUF4TO0I", 0, 5, ReadWrite, "If the Rx FIFO is not enabled, these bits flag the interrupts for MB0 to MB4", [
        Enum<"BUF4TO0I_0", 0, "No such occurrence">,
        Enum<"BUF4TO0I_1", 1, "Corresponding MB completed transmission/reception">,
      ]>,
      Field<"BUF5I", 5, 1, ReadWrite, "If the Rx FIFO is not enabled, this bit flags the interrupt for MB5", [
        Enum<"BUF5I_0", 0, "No such occurrence">,
        Enum<"BUF5I_1", 1, "MB5 completed transmission/reception or frames available in the FIFO">,
      ]>,
      Field<"BUF6I", 6, 1, ReadWrite, "If the Rx FIFO is not enabled, this bit flags the interrupt for MB6", [
        Enum<"BUF6I_0", 0, "No such occurrence">,
        Enum<"BUF6I_1", 1, "MB6 completed transmission/reception or FIFO almost full">,
      ]>,
      Field<"BUF7I", 7, 1, ReadWrite, "If the Rx FIFO is not enabled, this bit flags the interrupt for MB7", [
        Enum<"BUF7I_0", 0, "No such occurrence">,
        Enum<"BUF7I_1", 1, "MB7 completed transmission/reception or FIFO overflow">,
      ]>,
      Field<"BUF31TO8I", 8, 24, ReadWrite, "Each bit flags the respective FLEXCAN Message Buffer (MB8 to MB31) interrupt.", [
        Enum<"BUF31TO8I_0", 0, "No such occurrence">,
        Enum<"BUF31TO8I_1", 1, "The corresponding MB has successfully completed transmission or reception">,
      ]>,
    ], "Interrupt Flags 1 Register">,
    Register<"CTRL2", 0x34, 32, [
      Field<"EACEN", 16, 1, ReadWrite, "This bit controls the comparison of IDE and RTR bits within Rx Mailboxes filters with their corresponding bits in the incoming frame by the matching process", [
        Enum<"EACEN_0", 0, "Rx Mailbox filter's IDE bit is always compared and RTR is never compared despite mask bits.">,
        Enum<"EACEN_1", 1, "Enables the comparison of both Rx Mailbox filter's IDE and RTR bit with their corresponding bits within the incoming frame. Mask bits do apply.">,
      ]>,
      Field<"RRS", 17, 1, ReadWrite, "If this bit is asserted Remote Request Frame is submitted to a matching process and stored in the corresponding Message Buffer in the same fashion of a Data Frame", [
        Enum<"RRS_0", 0, "Remote Response Frame is generated">,
        Enum<"RRS_1", 1, "Remote Request Frame is stored">,
      ]>,
      Field<"MRP", 18, 1, ReadWrite, "If this bit is set the matching process starts from the Mailboxes and if no match occurs the matching continues on the Rx FIFO", [
        Enum<"MRP_0", 0, "Matching starts from Rx FIFO and continues on Mailboxes">,
        Enum<"MRP_1", 1, "Matching starts from Mailboxes and continues on Rx FIFO">,
      ]>,
      Field<"TASD", 19, 5, ReadWrite, "This 5-bit field indicates how many CAN bits the Tx arbitration process start point can be delayed from the first bit of CRC field on CAN bus">,
      Field<"RFFN", 24, 4, ReadWrite, "This 4-bit field defines the number of Rx FIFO filters according to">,
      Field<"WRMFRZ", 28, 1, ReadWrite, "Enable unrestricted write access to FlexCAN memory in Freeze mode", [
        Enum<"WRMFRZ_0", 0, "Keep the write access restricted in some regions of FlexCAN memory">,
        Enum<"WRMFRZ_1", 1, "Enable unrestricted write access to FlexCAN memory">,
      ]>,
    ], "Control 2 Register">,
    Register<"ESR2", 0x38, 32, [
      Field<"IMB", 13, 1, Read, "If ESR2[VPS] is asserted, this bit indicates whether there is any inactive Mailbox (CODE field is either 0b1000 or 0b0000)", [
        Enum<"IMB_0", 0, "If ESR2[VPS] is asserted, the ESR2[LPTM] is not an inactive Mailbox.">,
        Enum<"IMB_1", 1, "If ESR2[VPS] is asserted, there is at least one inactive Mailbox. LPTM content is the number of the first one.">,
      ]>,
      Field<"VPS", 14, 1, Read, "This bit indicates whether IMB and LPTM contents are currently valid or not", [
        Enum<"VPS_0", 0, "Contents of IMB and LPTM are invalid">,
        Enum<"VPS_1", 1, "Contents of IMB and LPTM are valid">,
      ]>,
      Field<"LPTM", 16, 7, Read, "If ESR2[VPS] is asserted, his 7-bit field indicates the lowest number inactive Mailbox (refer to IMB bit description)">,
    ], "Error and Status 2 Register">,
    Register<"CRCR", 0x44, 32, [
      Field<"TXCRC", 0, 15, Read, "This field indicates the CRC value of the last message transmitted">,
      Field<"MBCRC", 16, 7, Read, "This field indicates the number of the Mailbox corresponding to the value in TXCRC field.">,
    ], "CRC Register">,
    Register<"RXFGMASK", 0x48, 32, [
      Field<"FGM", 0, 32, ReadWrite, "These bits mask the ID Filter Table elements bits in a perfect alignment", [
        Enum<"FGM_0", 0, "The corresponding bit in the filter is \"don't care\"">,
        Enum<"FGM_1", 1, "The corresponding bit in the filter is checked">,
      ]>,
    ], "Rx FIFO Global Mask Register">,
    Register<"RXFIR", 0x4c, 32, [
      Field<"IDHIT", 0, 9, Read, "This 9-bit field indicates which Identifier Acceptance Filter (see Rx FIFO Structure) was hit by the received message that is in the output of the Rx FIFO">,
    ], "Rx FIFO Information Register">,
    Register<"DBG1", 0x58, 32, [
      Field<"CFSM", 0, 6, Read, "CAN Finite State Machine">,
      Field<"CBN", 24, 5, Read, "CAN Bit Number">,
    ], "Debug 1 register">,
    Register<"DBG2", 0x5c, 32, [
      Field<"RMP", 0, 7, Read, "Rx Matching Pointer">,
      Field<"MPP", 7, 1, Read, "Matching Process in Progress", [
        Enum<"MPP_0", 0, "No matching process ongoing.">,
        Enum<"MPP_1", 1, "Matching process is in progress.">,
      ]>,
      Field<"TAP", 8, 7, Read, "Tx Arbitration Pointer">,
      Field<"APP", 15, 1, Read, "Arbitration Process in Progress", [
        Enum<"APP_0", 0, "No matching process ongoing.">,
        Enum<"APP_1", 1, "Matching process is in progress.">,
      ]>,
    ], "Debug 2 register">,
    RepeatingRegister<"RXIMR", 64, 0x880, 32, [
      Field<"MI", 0, 32, ReadWrite, "These bits mask both Mailbox filter and Rx FIFO ID Filter Table element in distinct ways", [
        Enum<"MI_0", 0, "the corresponding bit in the filter is \"don't care\"">,
        Enum<"MI_1", 1, "The corresponding bit in the filter is checked">,
      ]>,
    ], "Rx Individual Mask Registers">,
    Register<"GFWR", 0x9e0, 32, [
      Field<"GFWR", 0, 8, ReadWrite, "It determines the Glitch Filter Width">,
    ], "Glitch Filter Width Registers">,
  ];
}

class CAN1Instance<string Name, int Base> : PeripheralInstance<Name, Base, CAN1Peripheral>;
def CAN1 : CAN1Instance<"CAN1", 0x401d0000>;
def CAN2 : CAN1Instance<"CAN2", 0x401d4000>;

#endif // _PERIPHERALS_CAN1_TD
