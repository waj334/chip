#ifndef _PERIPHERALS_DMA0_TD
#define _PERIPHERALS_DMA0_TD

include "base.td"

def DMA0Peripheral : PeripheralType<"DMA0", "DMA"> {
  let accessWidth = 32;
  let registers = [
    Register<"CR", 0x0, 32, [
      Field<"EDBG", 1, 1, ReadWrite, "Enable Debug", [
        Enum<"EDBG_0", 0, "When in debug mode, the DMA continues to operate.">,
        Enum<"EDBG_1", 1, "When in debug mode, the DMA stalls the start of a new channel. Executing channels are allowed to complete. Channel execution resumes when the system exits debug mode or the EDBG bit is cleared.">,
      ]>,
      Field<"ERCA", 2, 1, ReadWrite, "Enable Round Robin Channel Arbitration", [
        Enum<"ERCA_0", 0, "Fixed priority arbitration is used for channel selection within each group.">,
        Enum<"ERCA_1", 1, "Round robin arbitration is used for channel selection within each group.">,
      ]>,
      Field<"ERGA", 3, 1, ReadWrite, "Enable Round Robin Group Arbitration", [
        Enum<"ERGA_0", 0, "Fixed priority arbitration is used for selection among the groups.">,
        Enum<"ERGA_1", 1, "Round robin arbitration is used for selection among the groups.">,
      ]>,
      Field<"HOE", 4, 1, ReadWrite, "Halt On Error", [
        Enum<"HOE_0", 0, "Normal operation">,
        Enum<"HOE_1", 1, "Any error causes the HALT bit to set. Subsequently, all service requests are ignored until the HALT bit is cleared.">,
      ]>,
      Field<"HALT", 5, 1, ReadWrite, "Halt DMA Operations", [
        Enum<"HALT_0", 0, "Normal operation">,
        Enum<"HALT_1", 1, "Stall the start of any new channels. Executing channels are allowed to complete. Channel execution resumes when this bit is cleared.">,
      ]>,
      Field<"CLM", 6, 1, ReadWrite, "Continuous Link Mode", [
        Enum<"CLM_0", 0, "A minor loop channel link made to itself goes through channel arbitration before being activated again.">,
        Enum<"CLM_1", 1, "A minor loop channel link made to itself does not go through channel arbitration before being activated again. Upon minor loop completion, the channel activates again if that channel has a minor loop channel link enabled and the link channel is itself. This effectively applies the minor loop offsets and restarts the next minor loop.">,
      ]>,
      Field<"EMLM", 7, 1, ReadWrite, "Enable Minor Loop Mapping", [
        Enum<"EMLM_0", 0, "Disabled. TCDn.word2 is defined as a 32-bit NBYTES field.">,
        Enum<"EMLM_1", 1, "Enabled. TCDn.word2 is redefined to include individual enable fields, an offset field, and the NBYTES field. The individual enable fields allow the minor loop offset to be applied to the source address, the destination address, or both. The NBYTES field is reduced when either offset is enabled.">,
      ]>,
      Field<"GRP0PRI", 8, 1, ReadWrite, "Channel Group 0 Priority">,
      Field<"GRP1PRI", 10, 1, ReadWrite, "Channel Group 1 Priority">,
      Field<"ECX", 16, 1, ReadWrite, "Error Cancel Transfer", [
        Enum<"ECX_0", 0, "Normal operation">,
        Enum<"ECX_1", 1, "Cancel the remaining data transfer in the same fashion as the CX bit. Stop the executing channel and force the minor loop to finish. The cancel takes effect after the last write of the current read/write sequence. The ECX bit clears itself after the cancel is honored. In addition to cancelling the transfer, ECX treats the cancel as an error condition, thus updating the Error Status register (DMAx_ES) and generating an optional error interrupt.">,
      ]>,
      Field<"CX", 17, 1, ReadWrite, "Cancel Transfer", [
        Enum<"CX_0", 0, "Normal operation">,
        Enum<"CX_1", 1, "Cancel the remaining data transfer. Stop the executing channel and force the minor loop to finish. The cancel takes effect after the last write of the current read/write sequence. The CX bit clears itself after the cancel has been honored. This cancel retires the channel normally as if the minor loop was completed.">,
      ]>,
      Field<"ACTIVE", 31, 1, Read, "DMA Active Status", [
        Enum<"ACTIVE_0", 0, "eDMA is idle.">,
        Enum<"ACTIVE_1", 1, "eDMA is executing a channel.">,
      ]>,
    ], "Control Register">,
    Register<"ES", 0x4, 32, [
      Field<"DBE", 0, 1, Read, "Destination Bus Error", [
        Enum<"DBE_0", 0, "No destination bus error">,
        Enum<"DBE_1", 1, "The last recorded error was a bus error on a destination write">,
      ]>,
      Field<"SBE", 1, 1, Read, "Source Bus Error", [
        Enum<"SBE_0", 0, "No source bus error">,
        Enum<"SBE_1", 1, "The last recorded error was a bus error on a source read">,
      ]>,
      Field<"SGE", 2, 1, Read, "Scatter/Gather Configuration Error", [
        Enum<"SGE_0", 0, "No scatter/gather configuration error">,
        Enum<"SGE_1", 1, "The last recorded error was a configuration error detected in the TCDn_DLASTSGA field. This field is checked at the beginning of a scatter/gather operation after major loop completion if TCDn_CSR[ESG] is enabled. TCDn_DLASTSGA is not on a 32 byte boundary.">,
      ]>,
      Field<"NCE", 3, 1, Read, "NBYTES/CITER Configuration Error", [
        Enum<"NCE_0", 0, "No NBYTES/CITER configuration error">,
        Enum<"NCE_1", 1, "The last recorded error was a configuration error detected in the TCDn_NBYTES or TCDn_CITER fields. TCDn_NBYTES is not a multiple of TCDn_ATTR[SSIZE] and TCDn_ATTR[DSIZE], or TCDn_CITER[CITER] is equal to zero, or TCDn_CITER[ELINK] is not equal to TCDn_BITER[ELINK]">,
      ]>,
      Field<"DOE", 4, 1, Read, "Destination Offset Error", [
        Enum<"DOE_0", 0, "No destination offset configuration error">,
        Enum<"DOE_1", 1, "The last recorded error was a configuration error detected in the TCDn_DOFF field. TCDn_DOFF is inconsistent with TCDn_ATTR[DSIZE].">,
      ]>,
      Field<"DAE", 5, 1, Read, "Destination Address Error", [
        Enum<"DAE_0", 0, "No destination address configuration error">,
        Enum<"DAE_1", 1, "The last recorded error was a configuration error detected in the TCDn_DADDR field. TCDn_DADDR is inconsistent with TCDn_ATTR[DSIZE].">,
      ]>,
      Field<"SOE", 6, 1, Read, "Source Offset Error", [
        Enum<"SOE_0", 0, "No source offset configuration error">,
        Enum<"SOE_1", 1, "The last recorded error was a configuration error detected in the TCDn_SOFF field. TCDn_SOFF is inconsistent with TCDn_ATTR[SSIZE].">,
      ]>,
      Field<"SAE", 7, 1, Read, "Source Address Error", [
        Enum<"SAE_0", 0, "No source address configuration error.">,
        Enum<"SAE_1", 1, "The last recorded error was a configuration error detected in the TCDn_SADDR field. TCDn_SADDR is inconsistent with TCDn_ATTR[SSIZE].">,
      ]>,
      Field<"ERRCHN", 8, 5, Read, "Error Channel Number or Canceled Channel Number">,
      Field<"CPE", 14, 1, Read, "Channel Priority Error", [
        Enum<"CPE_0", 0, "No channel priority error">,
        Enum<"CPE_1", 1, "The last recorded error was a configuration error in the channel priorities within a group. Channel priorities within a group are not unique.">,
      ]>,
      Field<"GPE", 15, 1, Read, "Group Priority Error", [
        Enum<"GPE_0", 0, "No group priority error">,
        Enum<"GPE_1", 1, "The last recorded error was a configuration error among the group priorities. All group priorities are not unique.">,
      ]>,
      Field<"ECX", 16, 1, Read, "Transfer Canceled", [
        Enum<"ECX_0", 0, "No canceled transfers">,
        Enum<"ECX_1", 1, "The last recorded entry was a canceled transfer by the error cancel transfer input">,
      ]>,
      Field<"VLD", 31, 1, Read, "VLD", [
        Enum<"VLD_0", 0, "No ERR bits are set.">,
        Enum<"VLD_1", 1, "At least one ERR bit is set indicating a valid error exists that has not been cleared.">,
      ]>,
    ], "Error Status Register">,
    Register<"ERQ", 0xc, 32, [
      Field<"ERQ0", 0, 1, ReadWrite, "Enable DMA Request 0", [
        Enum<"ERQ0_0", 0, "The DMA request signal for the corresponding channel is disabled">,
        Enum<"ERQ0_1", 1, "The DMA request signal for the corresponding channel is enabled">,
      ]>,
      Field<"ERQ1", 1, 1, ReadWrite, "Enable DMA Request 1", [
        Enum<"ERQ1_0", 0, "The DMA request signal for the corresponding channel is disabled">,
        Enum<"ERQ1_1", 1, "The DMA request signal for the corresponding channel is enabled">,
      ]>,
      Field<"ERQ2", 2, 1, ReadWrite, "Enable DMA Request 2", [
        Enum<"ERQ2_0", 0, "The DMA request signal for the corresponding channel is disabled">,
        Enum<"ERQ2_1", 1, "The DMA request signal for the corresponding channel is enabled">,
      ]>,
      Field<"ERQ3", 3, 1, ReadWrite, "Enable DMA Request 3", [
        Enum<"ERQ3_0", 0, "The DMA request signal for the corresponding channel is disabled">,
        Enum<"ERQ3_1", 1, "The DMA request signal for the corresponding channel is enabled">,
      ]>,
      Field<"ERQ4", 4, 1, ReadWrite, "Enable DMA Request 4", [
        Enum<"ERQ4_0", 0, "The DMA request signal for the corresponding channel is disabled">,
        Enum<"ERQ4_1", 1, "The DMA request signal for the corresponding channel is enabled">,
      ]>,
      Field<"ERQ5", 5, 1, ReadWrite, "Enable DMA Request 5", [
        Enum<"ERQ5_0", 0, "The DMA request signal for the corresponding channel is disabled">,
        Enum<"ERQ5_1", 1, "The DMA request signal for the corresponding channel is enabled">,
      ]>,
      Field<"ERQ6", 6, 1, ReadWrite, "Enable DMA Request 6", [
        Enum<"ERQ6_0", 0, "The DMA request signal for the corresponding channel is disabled">,
        Enum<"ERQ6_1", 1, "The DMA request signal for the corresponding channel is enabled">,
      ]>,
      Field<"ERQ7", 7, 1, ReadWrite, "Enable DMA Request 7", [
        Enum<"ERQ7_0", 0, "The DMA request signal for the corresponding channel is disabled">,
        Enum<"ERQ7_1", 1, "The DMA request signal for the corresponding channel is enabled">,
      ]>,
      Field<"ERQ8", 8, 1, ReadWrite, "Enable DMA Request 8", [
        Enum<"ERQ8_0", 0, "The DMA request signal for the corresponding channel is disabled">,
        Enum<"ERQ8_1", 1, "The DMA request signal for the corresponding channel is enabled">,
      ]>,
      Field<"ERQ9", 9, 1, ReadWrite, "Enable DMA Request 9", [
        Enum<"ERQ9_0", 0, "The DMA request signal for the corresponding channel is disabled">,
        Enum<"ERQ9_1", 1, "The DMA request signal for the corresponding channel is enabled">,
      ]>,
      Field<"ERQ10", 10, 1, ReadWrite, "Enable DMA Request 10", [
        Enum<"ERQ10_0", 0, "The DMA request signal for the corresponding channel is disabled">,
        Enum<"ERQ10_1", 1, "The DMA request signal for the corresponding channel is enabled">,
      ]>,
      Field<"ERQ11", 11, 1, ReadWrite, "Enable DMA Request 11", [
        Enum<"ERQ11_0", 0, "The DMA request signal for the corresponding channel is disabled">,
        Enum<"ERQ11_1", 1, "The DMA request signal for the corresponding channel is enabled">,
      ]>,
      Field<"ERQ12", 12, 1, ReadWrite, "Enable DMA Request 12", [
        Enum<"ERQ12_0", 0, "The DMA request signal for the corresponding channel is disabled">,
        Enum<"ERQ12_1", 1, "The DMA request signal for the corresponding channel is enabled">,
      ]>,
      Field<"ERQ13", 13, 1, ReadWrite, "Enable DMA Request 13", [
        Enum<"ERQ13_0", 0, "The DMA request signal for the corresponding channel is disabled">,
        Enum<"ERQ13_1", 1, "The DMA request signal for the corresponding channel is enabled">,
      ]>,
      Field<"ERQ14", 14, 1, ReadWrite, "Enable DMA Request 14", [
        Enum<"ERQ14_0", 0, "The DMA request signal for the corresponding channel is disabled">,
        Enum<"ERQ14_1", 1, "The DMA request signal for the corresponding channel is enabled">,
      ]>,
      Field<"ERQ15", 15, 1, ReadWrite, "Enable DMA Request 15", [
        Enum<"ERQ15_0", 0, "The DMA request signal for the corresponding channel is disabled">,
        Enum<"ERQ15_1", 1, "The DMA request signal for the corresponding channel is enabled">,
      ]>,
      Field<"ERQ16", 16, 1, ReadWrite, "Enable DMA Request 16", [
        Enum<"ERQ16_0", 0, "The DMA request signal for the corresponding channel is disabled">,
        Enum<"ERQ16_1", 1, "The DMA request signal for the corresponding channel is enabled">,
      ]>,
      Field<"ERQ17", 17, 1, ReadWrite, "Enable DMA Request 17", [
        Enum<"ERQ17_0", 0, "The DMA request signal for the corresponding channel is disabled">,
        Enum<"ERQ17_1", 1, "The DMA request signal for the corresponding channel is enabled">,
      ]>,
      Field<"ERQ18", 18, 1, ReadWrite, "Enable DMA Request 18", [
        Enum<"ERQ18_0", 0, "The DMA request signal for the corresponding channel is disabled">,
        Enum<"ERQ18_1", 1, "The DMA request signal for the corresponding channel is enabled">,
      ]>,
      Field<"ERQ19", 19, 1, ReadWrite, "Enable DMA Request 19", [
        Enum<"ERQ19_0", 0, "The DMA request signal for the corresponding channel is disabled">,
        Enum<"ERQ19_1", 1, "The DMA request signal for the corresponding channel is enabled">,
      ]>,
      Field<"ERQ20", 20, 1, ReadWrite, "Enable DMA Request 20", [
        Enum<"ERQ20_0", 0, "The DMA request signal for the corresponding channel is disabled">,
        Enum<"ERQ20_1", 1, "The DMA request signal for the corresponding channel is enabled">,
      ]>,
      Field<"ERQ21", 21, 1, ReadWrite, "Enable DMA Request 21", [
        Enum<"ERQ21_0", 0, "The DMA request signal for the corresponding channel is disabled">,
        Enum<"ERQ21_1", 1, "The DMA request signal for the corresponding channel is enabled">,
      ]>,
      Field<"ERQ22", 22, 1, ReadWrite, "Enable DMA Request 22", [
        Enum<"ERQ22_0", 0, "The DMA request signal for the corresponding channel is disabled">,
        Enum<"ERQ22_1", 1, "The DMA request signal for the corresponding channel is enabled">,
      ]>,
      Field<"ERQ23", 23, 1, ReadWrite, "Enable DMA Request 23", [
        Enum<"ERQ23_0", 0, "The DMA request signal for the corresponding channel is disabled">,
        Enum<"ERQ23_1", 1, "The DMA request signal for the corresponding channel is enabled">,
      ]>,
      Field<"ERQ24", 24, 1, ReadWrite, "Enable DMA Request 24", [
        Enum<"ERQ24_0", 0, "The DMA request signal for the corresponding channel is disabled">,
        Enum<"ERQ24_1", 1, "The DMA request signal for the corresponding channel is enabled">,
      ]>,
      Field<"ERQ25", 25, 1, ReadWrite, "Enable DMA Request 25", [
        Enum<"ERQ25_0", 0, "The DMA request signal for the corresponding channel is disabled">,
        Enum<"ERQ25_1", 1, "The DMA request signal for the corresponding channel is enabled">,
      ]>,
      Field<"ERQ26", 26, 1, ReadWrite, "Enable DMA Request 26", [
        Enum<"ERQ26_0", 0, "The DMA request signal for the corresponding channel is disabled">,
        Enum<"ERQ26_1", 1, "The DMA request signal for the corresponding channel is enabled">,
      ]>,
      Field<"ERQ27", 27, 1, ReadWrite, "Enable DMA Request 27", [
        Enum<"ERQ27_0", 0, "The DMA request signal for the corresponding channel is disabled">,
        Enum<"ERQ27_1", 1, "The DMA request signal for the corresponding channel is enabled">,
      ]>,
      Field<"ERQ28", 28, 1, ReadWrite, "Enable DMA Request 28", [
        Enum<"ERQ28_0", 0, "The DMA request signal for the corresponding channel is disabled">,
        Enum<"ERQ28_1", 1, "The DMA request signal for the corresponding channel is enabled">,
      ]>,
      Field<"ERQ29", 29, 1, ReadWrite, "Enable DMA Request 29", [
        Enum<"ERQ29_0", 0, "The DMA request signal for the corresponding channel is disabled">,
        Enum<"ERQ29_1", 1, "The DMA request signal for the corresponding channel is enabled">,
      ]>,
      Field<"ERQ30", 30, 1, ReadWrite, "Enable DMA Request 30", [
        Enum<"ERQ30_0", 0, "The DMA request signal for the corresponding channel is disabled">,
        Enum<"ERQ30_1", 1, "The DMA request signal for the corresponding channel is enabled">,
      ]>,
      Field<"ERQ31", 31, 1, ReadWrite, "Enable DMA Request 31", [
        Enum<"ERQ31_0", 0, "The DMA request signal for the corresponding channel is disabled">,
        Enum<"ERQ31_1", 1, "The DMA request signal for the corresponding channel is enabled">,
      ]>,
    ], "Enable Request Register">,
    Register<"EEI", 0x14, 32, [
      Field<"EEI0", 0, 1, ReadWrite, "Enable Error Interrupt 0", [
        Enum<"EEI0_0", 0, "The error signal for corresponding channel does not generate an error interrupt">,
        Enum<"EEI0_1", 1, "The assertion of the error signal for corresponding channel generates an error interrupt request">,
      ]>,
      Field<"EEI1", 1, 1, ReadWrite, "Enable Error Interrupt 1", [
        Enum<"EEI1_0", 0, "The error signal for corresponding channel does not generate an error interrupt">,
        Enum<"EEI1_1", 1, "The assertion of the error signal for corresponding channel generates an error interrupt request">,
      ]>,
      Field<"EEI2", 2, 1, ReadWrite, "Enable Error Interrupt 2", [
        Enum<"EEI2_0", 0, "The error signal for corresponding channel does not generate an error interrupt">,
        Enum<"EEI2_1", 1, "The assertion of the error signal for corresponding channel generates an error interrupt request">,
      ]>,
      Field<"EEI3", 3, 1, ReadWrite, "Enable Error Interrupt 3", [
        Enum<"EEI3_0", 0, "The error signal for corresponding channel does not generate an error interrupt">,
        Enum<"EEI3_1", 1, "The assertion of the error signal for corresponding channel generates an error interrupt request">,
      ]>,
      Field<"EEI4", 4, 1, ReadWrite, "Enable Error Interrupt 4", [
        Enum<"EEI4_0", 0, "The error signal for corresponding channel does not generate an error interrupt">,
        Enum<"EEI4_1", 1, "The assertion of the error signal for corresponding channel generates an error interrupt request">,
      ]>,
      Field<"EEI5", 5, 1, ReadWrite, "Enable Error Interrupt 5", [
        Enum<"EEI5_0", 0, "The error signal for corresponding channel does not generate an error interrupt">,
        Enum<"EEI5_1", 1, "The assertion of the error signal for corresponding channel generates an error interrupt request">,
      ]>,
      Field<"EEI6", 6, 1, ReadWrite, "Enable Error Interrupt 6", [
        Enum<"EEI6_0", 0, "The error signal for corresponding channel does not generate an error interrupt">,
        Enum<"EEI6_1", 1, "The assertion of the error signal for corresponding channel generates an error interrupt request">,
      ]>,
      Field<"EEI7", 7, 1, ReadWrite, "Enable Error Interrupt 7", [
        Enum<"EEI7_0", 0, "The error signal for corresponding channel does not generate an error interrupt">,
        Enum<"EEI7_1", 1, "The assertion of the error signal for corresponding channel generates an error interrupt request">,
      ]>,
      Field<"EEI8", 8, 1, ReadWrite, "Enable Error Interrupt 8", [
        Enum<"EEI8_0", 0, "The error signal for corresponding channel does not generate an error interrupt">,
        Enum<"EEI8_1", 1, "The assertion of the error signal for corresponding channel generates an error interrupt request">,
      ]>,
      Field<"EEI9", 9, 1, ReadWrite, "Enable Error Interrupt 9", [
        Enum<"EEI9_0", 0, "The error signal for corresponding channel does not generate an error interrupt">,
        Enum<"EEI9_1", 1, "The assertion of the error signal for corresponding channel generates an error interrupt request">,
      ]>,
      Field<"EEI10", 10, 1, ReadWrite, "Enable Error Interrupt 10", [
        Enum<"EEI10_0", 0, "The error signal for corresponding channel does not generate an error interrupt">,
        Enum<"EEI10_1", 1, "The assertion of the error signal for corresponding channel generates an error interrupt request">,
      ]>,
      Field<"EEI11", 11, 1, ReadWrite, "Enable Error Interrupt 11", [
        Enum<"EEI11_0", 0, "The error signal for corresponding channel does not generate an error interrupt">,
        Enum<"EEI11_1", 1, "The assertion of the error signal for corresponding channel generates an error interrupt request">,
      ]>,
      Field<"EEI12", 12, 1, ReadWrite, "Enable Error Interrupt 12", [
        Enum<"EEI12_0", 0, "The error signal for corresponding channel does not generate an error interrupt">,
        Enum<"EEI12_1", 1, "The assertion of the error signal for corresponding channel generates an error interrupt request">,
      ]>,
      Field<"EEI13", 13, 1, ReadWrite, "Enable Error Interrupt 13", [
        Enum<"EEI13_0", 0, "The error signal for corresponding channel does not generate an error interrupt">,
        Enum<"EEI13_1", 1, "The assertion of the error signal for corresponding channel generates an error interrupt request">,
      ]>,
      Field<"EEI14", 14, 1, ReadWrite, "Enable Error Interrupt 14", [
        Enum<"EEI14_0", 0, "The error signal for corresponding channel does not generate an error interrupt">,
        Enum<"EEI14_1", 1, "The assertion of the error signal for corresponding channel generates an error interrupt request">,
      ]>,
      Field<"EEI15", 15, 1, ReadWrite, "Enable Error Interrupt 15", [
        Enum<"EEI15_0", 0, "The error signal for corresponding channel does not generate an error interrupt">,
        Enum<"EEI15_1", 1, "The assertion of the error signal for corresponding channel generates an error interrupt request">,
      ]>,
      Field<"EEI16", 16, 1, ReadWrite, "Enable Error Interrupt 16", [
        Enum<"EEI16_0", 0, "The error signal for corresponding channel does not generate an error interrupt">,
        Enum<"EEI16_1", 1, "The assertion of the error signal for corresponding channel generates an error interrupt request">,
      ]>,
      Field<"EEI17", 17, 1, ReadWrite, "Enable Error Interrupt 17", [
        Enum<"EEI17_0", 0, "The error signal for corresponding channel does not generate an error interrupt">,
        Enum<"EEI17_1", 1, "The assertion of the error signal for corresponding channel generates an error interrupt request">,
      ]>,
      Field<"EEI18", 18, 1, ReadWrite, "Enable Error Interrupt 18", [
        Enum<"EEI18_0", 0, "The error signal for corresponding channel does not generate an error interrupt">,
        Enum<"EEI18_1", 1, "The assertion of the error signal for corresponding channel generates an error interrupt request">,
      ]>,
      Field<"EEI19", 19, 1, ReadWrite, "Enable Error Interrupt 19", [
        Enum<"EEI19_0", 0, "The error signal for corresponding channel does not generate an error interrupt">,
        Enum<"EEI19_1", 1, "The assertion of the error signal for corresponding channel generates an error interrupt request">,
      ]>,
      Field<"EEI20", 20, 1, ReadWrite, "Enable Error Interrupt 20", [
        Enum<"EEI20_0", 0, "The error signal for corresponding channel does not generate an error interrupt">,
        Enum<"EEI20_1", 1, "The assertion of the error signal for corresponding channel generates an error interrupt request">,
      ]>,
      Field<"EEI21", 21, 1, ReadWrite, "Enable Error Interrupt 21", [
        Enum<"EEI21_0", 0, "The error signal for corresponding channel does not generate an error interrupt">,
        Enum<"EEI21_1", 1, "The assertion of the error signal for corresponding channel generates an error interrupt request">,
      ]>,
      Field<"EEI22", 22, 1, ReadWrite, "Enable Error Interrupt 22", [
        Enum<"EEI22_0", 0, "The error signal for corresponding channel does not generate an error interrupt">,
        Enum<"EEI22_1", 1, "The assertion of the error signal for corresponding channel generates an error interrupt request">,
      ]>,
      Field<"EEI23", 23, 1, ReadWrite, "Enable Error Interrupt 23", [
        Enum<"EEI23_0", 0, "The error signal for corresponding channel does not generate an error interrupt">,
        Enum<"EEI23_1", 1, "The assertion of the error signal for corresponding channel generates an error interrupt request">,
      ]>,
      Field<"EEI24", 24, 1, ReadWrite, "Enable Error Interrupt 24", [
        Enum<"EEI24_0", 0, "The error signal for corresponding channel does not generate an error interrupt">,
        Enum<"EEI24_1", 1, "The assertion of the error signal for corresponding channel generates an error interrupt request">,
      ]>,
      Field<"EEI25", 25, 1, ReadWrite, "Enable Error Interrupt 25", [
        Enum<"EEI25_0", 0, "The error signal for corresponding channel does not generate an error interrupt">,
        Enum<"EEI25_1", 1, "The assertion of the error signal for corresponding channel generates an error interrupt request">,
      ]>,
      Field<"EEI26", 26, 1, ReadWrite, "Enable Error Interrupt 26", [
        Enum<"EEI26_0", 0, "The error signal for corresponding channel does not generate an error interrupt">,
        Enum<"EEI26_1", 1, "The assertion of the error signal for corresponding channel generates an error interrupt request">,
      ]>,
      Field<"EEI27", 27, 1, ReadWrite, "Enable Error Interrupt 27", [
        Enum<"EEI27_0", 0, "The error signal for corresponding channel does not generate an error interrupt">,
        Enum<"EEI27_1", 1, "The assertion of the error signal for corresponding channel generates an error interrupt request">,
      ]>,
      Field<"EEI28", 28, 1, ReadWrite, "Enable Error Interrupt 28", [
        Enum<"EEI28_0", 0, "The error signal for corresponding channel does not generate an error interrupt">,
        Enum<"EEI28_1", 1, "The assertion of the error signal for corresponding channel generates an error interrupt request">,
      ]>,
      Field<"EEI29", 29, 1, ReadWrite, "Enable Error Interrupt 29", [
        Enum<"EEI29_0", 0, "The error signal for corresponding channel does not generate an error interrupt">,
        Enum<"EEI29_1", 1, "The assertion of the error signal for corresponding channel generates an error interrupt request">,
      ]>,
      Field<"EEI30", 30, 1, ReadWrite, "Enable Error Interrupt 30", [
        Enum<"EEI30_0", 0, "The error signal for corresponding channel does not generate an error interrupt">,
        Enum<"EEI30_1", 1, "The assertion of the error signal for corresponding channel generates an error interrupt request">,
      ]>,
      Field<"EEI31", 31, 1, ReadWrite, "Enable Error Interrupt 31", [
        Enum<"EEI31_0", 0, "The error signal for corresponding channel does not generate an error interrupt">,
        Enum<"EEI31_1", 1, "The assertion of the error signal for corresponding channel generates an error interrupt request">,
      ]>,
    ], "Enable Error Interrupt Register">,
    Register<"CEEI", 0x18, 8, [
      Field<"CEEI", 0, 5, ReadWrite, "Clear Enable Error Interrupt">,
      Field<"CAEE", 6, 1, ReadWrite, "Clear All Enable Error Interrupts", [
        Enum<"CAEE_0", 0, "Clear only the EEI bit specified in the CEEI field">,
        Enum<"CAEE_1", 1, "Clear all bits in EEI">,
      ]>,
      Field<"NOP", 7, 1, ReadWrite, "No Op enable", [
        Enum<"NOP_0", 0, "Normal operation">,
        Enum<"NOP_1", 1, "No operation, ignore the other bits in this register">,
      ]>,
    ], "Clear Enable Error Interrupt Register">,
    Register<"SEEI", 0x19, 8, [
      Field<"SEEI", 0, 5, ReadWrite, "Set Enable Error Interrupt">,
      Field<"SAEE", 6, 1, ReadWrite, "Sets All Enable Error Interrupts", [
        Enum<"SAEE_0", 0, "Set only the EEI bit specified in the SEEI field.">,
        Enum<"SAEE_1", 1, "Sets all bits in EEI">,
      ]>,
      Field<"NOP", 7, 1, ReadWrite, "No Op enable", [
        Enum<"NOP_0", 0, "Normal operation">,
        Enum<"NOP_1", 1, "No operation, ignore the other bits in this register">,
      ]>,
    ], "Set Enable Error Interrupt Register">,
    Register<"CERQ", 0x1a, 8, [
      Field<"CERQ", 0, 5, ReadWrite, "Clear Enable Request">,
      Field<"CAER", 6, 1, ReadWrite, "Clear All Enable Requests", [
        Enum<"CAER_0", 0, "Clear only the ERQ bit specified in the CERQ field">,
        Enum<"CAER_1", 1, "Clear all bits in ERQ">,
      ]>,
      Field<"NOP", 7, 1, ReadWrite, "No Op enable", [
        Enum<"NOP_0", 0, "Normal operation">,
        Enum<"NOP_1", 1, "No operation, ignore the other bits in this register">,
      ]>,
    ], "Clear Enable Request Register">,
    Register<"SERQ", 0x1b, 8, [
      Field<"SERQ", 0, 5, ReadWrite, "Set Enable Request">,
      Field<"SAER", 6, 1, ReadWrite, "Set All Enable Requests", [
        Enum<"SAER_0", 0, "Set only the ERQ bit specified in the SERQ field">,
        Enum<"SAER_1", 1, "Set all bits in ERQ">,
      ]>,
      Field<"NOP", 7, 1, ReadWrite, "No Op enable", [
        Enum<"NOP_0", 0, "Normal operation">,
        Enum<"NOP_1", 1, "No operation, ignore the other bits in this register">,
      ]>,
    ], "Set Enable Request Register">,
    Register<"CDNE", 0x1c, 8, [
      Field<"CDNE", 0, 5, ReadWrite, "Clear DONE Bit">,
      Field<"CADN", 6, 1, ReadWrite, "Clears All DONE Bits", [
        Enum<"CADN_0", 0, "Clears only the TCDn_CSR[DONE] bit specified in the CDNE field">,
        Enum<"CADN_1", 1, "Clears all bits in TCDn_CSR[DONE]">,
      ]>,
      Field<"NOP", 7, 1, ReadWrite, "No Op enable", [
        Enum<"NOP_0", 0, "Normal operation">,
        Enum<"NOP_1", 1, "No operation, ignore the other bits in this register">,
      ]>,
    ], "Clear DONE Status Bit Register">,
    Register<"SSRT", 0x1d, 8, [
      Field<"SSRT", 0, 5, ReadWrite, "Set START Bit">,
      Field<"SAST", 6, 1, ReadWrite, "Set All START Bits (activates all channels)", [
        Enum<"SAST_0", 0, "Set only the TCDn_CSR[START] bit specified in the SSRT field">,
        Enum<"SAST_1", 1, "Set all bits in TCDn_CSR[START]">,
      ]>,
      Field<"NOP", 7, 1, ReadWrite, "No Op enable", [
        Enum<"NOP_0", 0, "Normal operation">,
        Enum<"NOP_1", 1, "No operation, ignore the other bits in this register">,
      ]>,
    ], "Set START Bit Register">,
    Register<"CERR", 0x1e, 8, [
      Field<"CERR", 0, 5, ReadWrite, "Clear Error Indicator">,
      Field<"CAEI", 6, 1, ReadWrite, "Clear All Error Indicators", [
        Enum<"CAEI_0", 0, "Clear only the ERR bit specified in the CERR field">,
        Enum<"CAEI_1", 1, "Clear all bits in ERR">,
      ]>,
      Field<"NOP", 7, 1, ReadWrite, "No Op enable", [
        Enum<"NOP_0", 0, "Normal operation">,
        Enum<"NOP_1", 1, "No operation, ignore the other bits in this register">,
      ]>,
    ], "Clear Error Register">,
    Register<"CINT", 0x1f, 8, [
      Field<"CINT", 0, 5, ReadWrite, "Clear Interrupt Request">,
      Field<"CAIR", 6, 1, ReadWrite, "Clear All Interrupt Requests", [
        Enum<"CAIR_0", 0, "Clear only the INT bit specified in the CINT field">,
        Enum<"CAIR_1", 1, "Clear all bits in INT">,
      ]>,
      Field<"NOP", 7, 1, ReadWrite, "No Op enable", [
        Enum<"NOP_0", 0, "Normal operation">,
        Enum<"NOP_1", 1, "No operation, ignore the other bits in this register">,
      ]>,
    ], "Clear Interrupt Request Register">,
    Register<"INT", 0x24, 32, [
      Field<"INT0", 0, 1, ReadWriteOneToClear, "Interrupt Request 0", [
        Enum<"INT0_0", 0, "The interrupt request for corresponding channel is cleared">,
        Enum<"INT0_1", 1, "The interrupt request for corresponding channel is active">,
      ]>,
      Field<"INT1", 1, 1, ReadWriteOneToClear, "Interrupt Request 1", [
        Enum<"INT1_0", 0, "The interrupt request for corresponding channel is cleared">,
        Enum<"INT1_1", 1, "The interrupt request for corresponding channel is active">,
      ]>,
      Field<"INT2", 2, 1, ReadWriteOneToClear, "Interrupt Request 2", [
        Enum<"INT2_0", 0, "The interrupt request for corresponding channel is cleared">,
        Enum<"INT2_1", 1, "The interrupt request for corresponding channel is active">,
      ]>,
      Field<"INT3", 3, 1, ReadWriteOneToClear, "Interrupt Request 3", [
        Enum<"INT3_0", 0, "The interrupt request for corresponding channel is cleared">,
        Enum<"INT3_1", 1, "The interrupt request for corresponding channel is active">,
      ]>,
      Field<"INT4", 4, 1, ReadWriteOneToClear, "Interrupt Request 4", [
        Enum<"INT4_0", 0, "The interrupt request for corresponding channel is cleared">,
        Enum<"INT4_1", 1, "The interrupt request for corresponding channel is active">,
      ]>,
      Field<"INT5", 5, 1, ReadWriteOneToClear, "Interrupt Request 5", [
        Enum<"INT5_0", 0, "The interrupt request for corresponding channel is cleared">,
        Enum<"INT5_1", 1, "The interrupt request for corresponding channel is active">,
      ]>,
      Field<"INT6", 6, 1, ReadWriteOneToClear, "Interrupt Request 6", [
        Enum<"INT6_0", 0, "The interrupt request for corresponding channel is cleared">,
        Enum<"INT6_1", 1, "The interrupt request for corresponding channel is active">,
      ]>,
      Field<"INT7", 7, 1, ReadWriteOneToClear, "Interrupt Request 7", [
        Enum<"INT7_0", 0, "The interrupt request for corresponding channel is cleared">,
        Enum<"INT7_1", 1, "The interrupt request for corresponding channel is active">,
      ]>,
      Field<"INT8", 8, 1, ReadWriteOneToClear, "Interrupt Request 8", [
        Enum<"INT8_0", 0, "The interrupt request for corresponding channel is cleared">,
        Enum<"INT8_1", 1, "The interrupt request for corresponding channel is active">,
      ]>,
      Field<"INT9", 9, 1, ReadWriteOneToClear, "Interrupt Request 9", [
        Enum<"INT9_0", 0, "The interrupt request for corresponding channel is cleared">,
        Enum<"INT9_1", 1, "The interrupt request for corresponding channel is active">,
      ]>,
      Field<"INT10", 10, 1, ReadWriteOneToClear, "Interrupt Request 10", [
        Enum<"INT10_0", 0, "The interrupt request for corresponding channel is cleared">,
        Enum<"INT10_1", 1, "The interrupt request for corresponding channel is active">,
      ]>,
      Field<"INT11", 11, 1, ReadWriteOneToClear, "Interrupt Request 11", [
        Enum<"INT11_0", 0, "The interrupt request for corresponding channel is cleared">,
        Enum<"INT11_1", 1, "The interrupt request for corresponding channel is active">,
      ]>,
      Field<"INT12", 12, 1, ReadWriteOneToClear, "Interrupt Request 12", [
        Enum<"INT12_0", 0, "The interrupt request for corresponding channel is cleared">,
        Enum<"INT12_1", 1, "The interrupt request for corresponding channel is active">,
      ]>,
      Field<"INT13", 13, 1, ReadWriteOneToClear, "Interrupt Request 13", [
        Enum<"INT13_0", 0, "The interrupt request for corresponding channel is cleared">,
        Enum<"INT13_1", 1, "The interrupt request for corresponding channel is active">,
      ]>,
      Field<"INT14", 14, 1, ReadWriteOneToClear, "Interrupt Request 14", [
        Enum<"INT14_0", 0, "The interrupt request for corresponding channel is cleared">,
        Enum<"INT14_1", 1, "The interrupt request for corresponding channel is active">,
      ]>,
      Field<"INT15", 15, 1, ReadWriteOneToClear, "Interrupt Request 15", [
        Enum<"INT15_0", 0, "The interrupt request for corresponding channel is cleared">,
        Enum<"INT15_1", 1, "The interrupt request for corresponding channel is active">,
      ]>,
      Field<"INT16", 16, 1, ReadWriteOneToClear, "Interrupt Request 16", [
        Enum<"INT16_0", 0, "The interrupt request for corresponding channel is cleared">,
        Enum<"INT16_1", 1, "The interrupt request for corresponding channel is active">,
      ]>,
      Field<"INT17", 17, 1, ReadWriteOneToClear, "Interrupt Request 17", [
        Enum<"INT17_0", 0, "The interrupt request for corresponding channel is cleared">,
        Enum<"INT17_1", 1, "The interrupt request for corresponding channel is active">,
      ]>,
      Field<"INT18", 18, 1, ReadWriteOneToClear, "Interrupt Request 18", [
        Enum<"INT18_0", 0, "The interrupt request for corresponding channel is cleared">,
        Enum<"INT18_1", 1, "The interrupt request for corresponding channel is active">,
      ]>,
      Field<"INT19", 19, 1, ReadWriteOneToClear, "Interrupt Request 19", [
        Enum<"INT19_0", 0, "The interrupt request for corresponding channel is cleared">,
        Enum<"INT19_1", 1, "The interrupt request for corresponding channel is active">,
      ]>,
      Field<"INT20", 20, 1, ReadWriteOneToClear, "Interrupt Request 20", [
        Enum<"INT20_0", 0, "The interrupt request for corresponding channel is cleared">,
        Enum<"INT20_1", 1, "The interrupt request for corresponding channel is active">,
      ]>,
      Field<"INT21", 21, 1, ReadWriteOneToClear, "Interrupt Request 21", [
        Enum<"INT21_0", 0, "The interrupt request for corresponding channel is cleared">,
        Enum<"INT21_1", 1, "The interrupt request for corresponding channel is active">,
      ]>,
      Field<"INT22", 22, 1, ReadWriteOneToClear, "Interrupt Request 22", [
        Enum<"INT22_0", 0, "The interrupt request for corresponding channel is cleared">,
        Enum<"INT22_1", 1, "The interrupt request for corresponding channel is active">,
      ]>,
      Field<"INT23", 23, 1, ReadWriteOneToClear, "Interrupt Request 23", [
        Enum<"INT23_0", 0, "The interrupt request for corresponding channel is cleared">,
        Enum<"INT23_1", 1, "The interrupt request for corresponding channel is active">,
      ]>,
      Field<"INT24", 24, 1, ReadWriteOneToClear, "Interrupt Request 24", [
        Enum<"INT24_0", 0, "The interrupt request for corresponding channel is cleared">,
        Enum<"INT24_1", 1, "The interrupt request for corresponding channel is active">,
      ]>,
      Field<"INT25", 25, 1, ReadWriteOneToClear, "Interrupt Request 25", [
        Enum<"INT25_0", 0, "The interrupt request for corresponding channel is cleared">,
        Enum<"INT25_1", 1, "The interrupt request for corresponding channel is active">,
      ]>,
      Field<"INT26", 26, 1, ReadWriteOneToClear, "Interrupt Request 26", [
        Enum<"INT26_0", 0, "The interrupt request for corresponding channel is cleared">,
        Enum<"INT26_1", 1, "The interrupt request for corresponding channel is active">,
      ]>,
      Field<"INT27", 27, 1, ReadWriteOneToClear, "Interrupt Request 27", [
        Enum<"INT27_0", 0, "The interrupt request for corresponding channel is cleared">,
        Enum<"INT27_1", 1, "The interrupt request for corresponding channel is active">,
      ]>,
      Field<"INT28", 28, 1, ReadWriteOneToClear, "Interrupt Request 28", [
        Enum<"INT28_0", 0, "The interrupt request for corresponding channel is cleared">,
        Enum<"INT28_1", 1, "The interrupt request for corresponding channel is active">,
      ]>,
      Field<"INT29", 29, 1, ReadWriteOneToClear, "Interrupt Request 29", [
        Enum<"INT29_0", 0, "The interrupt request for corresponding channel is cleared">,
        Enum<"INT29_1", 1, "The interrupt request for corresponding channel is active">,
      ]>,
      Field<"INT30", 30, 1, ReadWriteOneToClear, "Interrupt Request 30", [
        Enum<"INT30_0", 0, "The interrupt request for corresponding channel is cleared">,
        Enum<"INT30_1", 1, "The interrupt request for corresponding channel is active">,
      ]>,
      Field<"INT31", 31, 1, ReadWriteOneToClear, "Interrupt Request 31", [
        Enum<"INT31_0", 0, "The interrupt request for corresponding channel is cleared">,
        Enum<"INT31_1", 1, "The interrupt request for corresponding channel is active">,
      ]>,
    ], "Interrupt Request Register">,
    Register<"ERR", 0x2c, 32, [
      Field<"ERR0", 0, 1, ReadWriteOneToClear, "Error In Channel 0", [
        Enum<"ERR0_0", 0, "An error in this channel has not occurred">,
        Enum<"ERR0_1", 1, "An error in this channel has occurred">,
      ]>,
      Field<"ERR1", 1, 1, ReadWriteOneToClear, "Error In Channel 1", [
        Enum<"ERR1_0", 0, "An error in this channel has not occurred">,
        Enum<"ERR1_1", 1, "An error in this channel has occurred">,
      ]>,
      Field<"ERR2", 2, 1, ReadWriteOneToClear, "Error In Channel 2", [
        Enum<"ERR2_0", 0, "An error in this channel has not occurred">,
        Enum<"ERR2_1", 1, "An error in this channel has occurred">,
      ]>,
      Field<"ERR3", 3, 1, ReadWriteOneToClear, "Error In Channel 3", [
        Enum<"ERR3_0", 0, "An error in this channel has not occurred">,
        Enum<"ERR3_1", 1, "An error in this channel has occurred">,
      ]>,
      Field<"ERR4", 4, 1, ReadWriteOneToClear, "Error In Channel 4", [
        Enum<"ERR4_0", 0, "An error in this channel has not occurred">,
        Enum<"ERR4_1", 1, "An error in this channel has occurred">,
      ]>,
      Field<"ERR5", 5, 1, ReadWriteOneToClear, "Error In Channel 5", [
        Enum<"ERR5_0", 0, "An error in this channel has not occurred">,
        Enum<"ERR5_1", 1, "An error in this channel has occurred">,
      ]>,
      Field<"ERR6", 6, 1, ReadWriteOneToClear, "Error In Channel 6", [
        Enum<"ERR6_0", 0, "An error in this channel has not occurred">,
        Enum<"ERR6_1", 1, "An error in this channel has occurred">,
      ]>,
      Field<"ERR7", 7, 1, ReadWriteOneToClear, "Error In Channel 7", [
        Enum<"ERR7_0", 0, "An error in this channel has not occurred">,
        Enum<"ERR7_1", 1, "An error in this channel has occurred">,
      ]>,
      Field<"ERR8", 8, 1, ReadWriteOneToClear, "Error In Channel 8", [
        Enum<"ERR8_0", 0, "An error in this channel has not occurred">,
        Enum<"ERR8_1", 1, "An error in this channel has occurred">,
      ]>,
      Field<"ERR9", 9, 1, ReadWriteOneToClear, "Error In Channel 9", [
        Enum<"ERR9_0", 0, "An error in this channel has not occurred">,
        Enum<"ERR9_1", 1, "An error in this channel has occurred">,
      ]>,
      Field<"ERR10", 10, 1, ReadWriteOneToClear, "Error In Channel 10", [
        Enum<"ERR10_0", 0, "An error in this channel has not occurred">,
        Enum<"ERR10_1", 1, "An error in this channel has occurred">,
      ]>,
      Field<"ERR11", 11, 1, ReadWriteOneToClear, "Error In Channel 11", [
        Enum<"ERR11_0", 0, "An error in this channel has not occurred">,
        Enum<"ERR11_1", 1, "An error in this channel has occurred">,
      ]>,
      Field<"ERR12", 12, 1, ReadWriteOneToClear, "Error In Channel 12", [
        Enum<"ERR12_0", 0, "An error in this channel has not occurred">,
        Enum<"ERR12_1", 1, "An error in this channel has occurred">,
      ]>,
      Field<"ERR13", 13, 1, ReadWriteOneToClear, "Error In Channel 13", [
        Enum<"ERR13_0", 0, "An error in this channel has not occurred">,
        Enum<"ERR13_1", 1, "An error in this channel has occurred">,
      ]>,
      Field<"ERR14", 14, 1, ReadWriteOneToClear, "Error In Channel 14", [
        Enum<"ERR14_0", 0, "An error in this channel has not occurred">,
        Enum<"ERR14_1", 1, "An error in this channel has occurred">,
      ]>,
      Field<"ERR15", 15, 1, ReadWriteOneToClear, "Error In Channel 15", [
        Enum<"ERR15_0", 0, "An error in this channel has not occurred">,
        Enum<"ERR15_1", 1, "An error in this channel has occurred">,
      ]>,
      Field<"ERR16", 16, 1, ReadWriteOneToClear, "Error In Channel 16", [
        Enum<"ERR16_0", 0, "An error in this channel has not occurred">,
        Enum<"ERR16_1", 1, "An error in this channel has occurred">,
      ]>,
      Field<"ERR17", 17, 1, ReadWriteOneToClear, "Error In Channel 17", [
        Enum<"ERR17_0", 0, "An error in this channel has not occurred">,
        Enum<"ERR17_1", 1, "An error in this channel has occurred">,
      ]>,
      Field<"ERR18", 18, 1, ReadWriteOneToClear, "Error In Channel 18", [
        Enum<"ERR18_0", 0, "An error in this channel has not occurred">,
        Enum<"ERR18_1", 1, "An error in this channel has occurred">,
      ]>,
      Field<"ERR19", 19, 1, ReadWriteOneToClear, "Error In Channel 19", [
        Enum<"ERR19_0", 0, "An error in this channel has not occurred">,
        Enum<"ERR19_1", 1, "An error in this channel has occurred">,
      ]>,
      Field<"ERR20", 20, 1, ReadWriteOneToClear, "Error In Channel 20", [
        Enum<"ERR20_0", 0, "An error in this channel has not occurred">,
        Enum<"ERR20_1", 1, "An error in this channel has occurred">,
      ]>,
      Field<"ERR21", 21, 1, ReadWriteOneToClear, "Error In Channel 21", [
        Enum<"ERR21_0", 0, "An error in this channel has not occurred">,
        Enum<"ERR21_1", 1, "An error in this channel has occurred">,
      ]>,
      Field<"ERR22", 22, 1, ReadWriteOneToClear, "Error In Channel 22", [
        Enum<"ERR22_0", 0, "An error in this channel has not occurred">,
        Enum<"ERR22_1", 1, "An error in this channel has occurred">,
      ]>,
      Field<"ERR23", 23, 1, ReadWriteOneToClear, "Error In Channel 23", [
        Enum<"ERR23_0", 0, "An error in this channel has not occurred">,
        Enum<"ERR23_1", 1, "An error in this channel has occurred">,
      ]>,
      Field<"ERR24", 24, 1, ReadWriteOneToClear, "Error In Channel 24", [
        Enum<"ERR24_0", 0, "An error in this channel has not occurred">,
        Enum<"ERR24_1", 1, "An error in this channel has occurred">,
      ]>,
      Field<"ERR25", 25, 1, ReadWriteOneToClear, "Error In Channel 25", [
        Enum<"ERR25_0", 0, "An error in this channel has not occurred">,
        Enum<"ERR25_1", 1, "An error in this channel has occurred">,
      ]>,
      Field<"ERR26", 26, 1, ReadWriteOneToClear, "Error In Channel 26", [
        Enum<"ERR26_0", 0, "An error in this channel has not occurred">,
        Enum<"ERR26_1", 1, "An error in this channel has occurred">,
      ]>,
      Field<"ERR27", 27, 1, ReadWriteOneToClear, "Error In Channel 27", [
        Enum<"ERR27_0", 0, "An error in this channel has not occurred">,
        Enum<"ERR27_1", 1, "An error in this channel has occurred">,
      ]>,
      Field<"ERR28", 28, 1, ReadWriteOneToClear, "Error In Channel 28", [
        Enum<"ERR28_0", 0, "An error in this channel has not occurred">,
        Enum<"ERR28_1", 1, "An error in this channel has occurred">,
      ]>,
      Field<"ERR29", 29, 1, ReadWriteOneToClear, "Error In Channel 29", [
        Enum<"ERR29_0", 0, "An error in this channel has not occurred">,
        Enum<"ERR29_1", 1, "An error in this channel has occurred">,
      ]>,
      Field<"ERR30", 30, 1, ReadWriteOneToClear, "Error In Channel 30", [
        Enum<"ERR30_0", 0, "An error in this channel has not occurred">,
        Enum<"ERR30_1", 1, "An error in this channel has occurred">,
      ]>,
      Field<"ERR31", 31, 1, ReadWriteOneToClear, "Error In Channel 31", [
        Enum<"ERR31_0", 0, "An error in this channel has not occurred">,
        Enum<"ERR31_1", 1, "An error in this channel has occurred">,
      ]>,
    ], "Error Register">,
    Register<"HRS", 0x34, 32, [
      Field<"HRS0", 0, 1, Read, "Hardware Request Status Channel 0", [
        Enum<"HRS0_0", 0, "A hardware service request for channel 0 is not present">,
        Enum<"HRS0_1", 1, "A hardware service request for channel 0 is present">,
      ]>,
      Field<"HRS1", 1, 1, Read, "Hardware Request Status Channel 1", [
        Enum<"HRS1_0", 0, "A hardware service request for channel 1 is not present">,
        Enum<"HRS1_1", 1, "A hardware service request for channel 1 is present">,
      ]>,
      Field<"HRS2", 2, 1, Read, "Hardware Request Status Channel 2", [
        Enum<"HRS2_0", 0, "A hardware service request for channel 2 is not present">,
        Enum<"HRS2_1", 1, "A hardware service request for channel 2 is present">,
      ]>,
      Field<"HRS3", 3, 1, Read, "Hardware Request Status Channel 3", [
        Enum<"HRS3_0", 0, "A hardware service request for channel 3 is not present">,
        Enum<"HRS3_1", 1, "A hardware service request for channel 3 is present">,
      ]>,
      Field<"HRS4", 4, 1, Read, "Hardware Request Status Channel 4", [
        Enum<"HRS4_0", 0, "A hardware service request for channel 4 is not present">,
        Enum<"HRS4_1", 1, "A hardware service request for channel 4 is present">,
      ]>,
      Field<"HRS5", 5, 1, Read, "Hardware Request Status Channel 5", [
        Enum<"HRS5_0", 0, "A hardware service request for channel 5 is not present">,
        Enum<"HRS5_1", 1, "A hardware service request for channel 5 is present">,
      ]>,
      Field<"HRS6", 6, 1, Read, "Hardware Request Status Channel 6", [
        Enum<"HRS6_0", 0, "A hardware service request for channel 6 is not present">,
        Enum<"HRS6_1", 1, "A hardware service request for channel 6 is present">,
      ]>,
      Field<"HRS7", 7, 1, Read, "Hardware Request Status Channel 7", [
        Enum<"HRS7_0", 0, "A hardware service request for channel 7 is not present">,
        Enum<"HRS7_1", 1, "A hardware service request for channel 7 is present">,
      ]>,
      Field<"HRS8", 8, 1, Read, "Hardware Request Status Channel 8", [
        Enum<"HRS8_0", 0, "A hardware service request for channel 8 is not present">,
        Enum<"HRS8_1", 1, "A hardware service request for channel 8 is present">,
      ]>,
      Field<"HRS9", 9, 1, Read, "Hardware Request Status Channel 9", [
        Enum<"HRS9_0", 0, "A hardware service request for channel 9 is not present">,
        Enum<"HRS9_1", 1, "A hardware service request for channel 9 is present">,
      ]>,
      Field<"HRS10", 10, 1, Read, "Hardware Request Status Channel 10", [
        Enum<"HRS10_0", 0, "A hardware service request for channel 10 is not present">,
        Enum<"HRS10_1", 1, "A hardware service request for channel 10 is present">,
      ]>,
      Field<"HRS11", 11, 1, Read, "Hardware Request Status Channel 11", [
        Enum<"HRS11_0", 0, "A hardware service request for channel 11 is not present">,
        Enum<"HRS11_1", 1, "A hardware service request for channel 11 is present">,
      ]>,
      Field<"HRS12", 12, 1, Read, "Hardware Request Status Channel 12", [
        Enum<"HRS12_0", 0, "A hardware service request for channel 12 is not present">,
        Enum<"HRS12_1", 1, "A hardware service request for channel 12 is present">,
      ]>,
      Field<"HRS13", 13, 1, Read, "Hardware Request Status Channel 13", [
        Enum<"HRS13_0", 0, "A hardware service request for channel 13 is not present">,
        Enum<"HRS13_1", 1, "A hardware service request for channel 13 is present">,
      ]>,
      Field<"HRS14", 14, 1, Read, "Hardware Request Status Channel 14", [
        Enum<"HRS14_0", 0, "A hardware service request for channel 14 is not present">,
        Enum<"HRS14_1", 1, "A hardware service request for channel 14 is present">,
      ]>,
      Field<"HRS15", 15, 1, Read, "Hardware Request Status Channel 15", [
        Enum<"HRS15_0", 0, "A hardware service request for channel 15 is not present">,
        Enum<"HRS15_1", 1, "A hardware service request for channel 15 is present">,
      ]>,
      Field<"HRS16", 16, 1, Read, "Hardware Request Status Channel 16", [
        Enum<"HRS16_0", 0, "A hardware service request for channel 16 is not present">,
        Enum<"HRS16_1", 1, "A hardware service request for channel 16 is present">,
      ]>,
      Field<"HRS17", 17, 1, Read, "Hardware Request Status Channel 17", [
        Enum<"HRS17_0", 0, "A hardware service request for channel 17 is not present">,
        Enum<"HRS17_1", 1, "A hardware service request for channel 17 is present">,
      ]>,
      Field<"HRS18", 18, 1, Read, "Hardware Request Status Channel 18", [
        Enum<"HRS18_0", 0, "A hardware service request for channel 18 is not present">,
        Enum<"HRS18_1", 1, "A hardware service request for channel 18 is present">,
      ]>,
      Field<"HRS19", 19, 1, Read, "Hardware Request Status Channel 19", [
        Enum<"HRS19_0", 0, "A hardware service request for channel 19 is not present">,
        Enum<"HRS19_1", 1, "A hardware service request for channel 19 is present">,
      ]>,
      Field<"HRS20", 20, 1, Read, "Hardware Request Status Channel 20", [
        Enum<"HRS20_0", 0, "A hardware service request for channel 20 is not present">,
        Enum<"HRS20_1", 1, "A hardware service request for channel 20 is present">,
      ]>,
      Field<"HRS21", 21, 1, Read, "Hardware Request Status Channel 21", [
        Enum<"HRS21_0", 0, "A hardware service request for channel 21 is not present">,
        Enum<"HRS21_1", 1, "A hardware service request for channel 21 is present">,
      ]>,
      Field<"HRS22", 22, 1, Read, "Hardware Request Status Channel 22", [
        Enum<"HRS22_0", 0, "A hardware service request for channel 22 is not present">,
        Enum<"HRS22_1", 1, "A hardware service request for channel 22 is present">,
      ]>,
      Field<"HRS23", 23, 1, Read, "Hardware Request Status Channel 23", [
        Enum<"HRS23_0", 0, "A hardware service request for channel 23 is not present">,
        Enum<"HRS23_1", 1, "A hardware service request for channel 23 is present">,
      ]>,
      Field<"HRS24", 24, 1, Read, "Hardware Request Status Channel 24", [
        Enum<"HRS24_0", 0, "A hardware service request for channel 24 is not present">,
        Enum<"HRS24_1", 1, "A hardware service request for channel 24 is present">,
      ]>,
      Field<"HRS25", 25, 1, Read, "Hardware Request Status Channel 25", [
        Enum<"HRS25_0", 0, "A hardware service request for channel 25 is not present">,
        Enum<"HRS25_1", 1, "A hardware service request for channel 25 is present">,
      ]>,
      Field<"HRS26", 26, 1, Read, "Hardware Request Status Channel 26", [
        Enum<"HRS26_0", 0, "A hardware service request for channel 26 is not present">,
        Enum<"HRS26_1", 1, "A hardware service request for channel 26 is present">,
      ]>,
      Field<"HRS27", 27, 1, Read, "Hardware Request Status Channel 27", [
        Enum<"HRS27_0", 0, "A hardware service request for channel 27 is not present">,
        Enum<"HRS27_1", 1, "A hardware service request for channel 27 is present">,
      ]>,
      Field<"HRS28", 28, 1, Read, "Hardware Request Status Channel 28", [
        Enum<"HRS28_0", 0, "A hardware service request for channel 28 is not present">,
        Enum<"HRS28_1", 1, "A hardware service request for channel 28 is present">,
      ]>,
      Field<"HRS29", 29, 1, Read, "Hardware Request Status Channel 29", [
        Enum<"HRS29_0", 0, "A hardware service request for channel 29 is not preset">,
        Enum<"HRS29_1", 1, "A hardware service request for channel 29 is present">,
      ]>,
      Field<"HRS30", 30, 1, Read, "Hardware Request Status Channel 30", [
        Enum<"HRS30_0", 0, "A hardware service request for channel 30 is not present">,
        Enum<"HRS30_1", 1, "A hardware service request for channel 30 is present">,
      ]>,
      Field<"HRS31", 31, 1, Read, "Hardware Request Status Channel 31", [
        Enum<"HRS31_0", 0, "A hardware service request for channel 31 is not present">,
        Enum<"HRS31_1", 1, "A hardware service request for channel 31 is present">,
      ]>,
    ], "Hardware Request Status Register">,
    Register<"EARS", 0x44, 32, [
      Field<"EDREQ_0", 0, 1, ReadWrite, "Enable asynchronous DMA request in stop mode for channel 0.", [
        Enum<"EDREQ_0_0", 0, "Disable asynchronous DMA request for channel 0.">,
        Enum<"EDREQ_0_1", 1, "Enable asynchronous DMA request for channel 0.">,
      ]>,
      Field<"EDREQ_1", 1, 1, ReadWrite, "Enable asynchronous DMA request in stop mode for channel 1.", [
        Enum<"EDREQ_1_0", 0, "Disable asynchronous DMA request for channel 1">,
        Enum<"EDREQ_1_1", 1, "Enable asynchronous DMA request for channel 1.">,
      ]>,
      Field<"EDREQ_2", 2, 1, ReadWrite, "Enable asynchronous DMA request in stop mode for channel 2.", [
        Enum<"EDREQ_2_0", 0, "Disable asynchronous DMA request for channel 2.">,
        Enum<"EDREQ_2_1", 1, "Enable asynchronous DMA request for channel 2.">,
      ]>,
      Field<"EDREQ_3", 3, 1, ReadWrite, "Enable asynchronous DMA request in stop mode for channel 3.", [
        Enum<"EDREQ_3_0", 0, "Disable asynchronous DMA request for channel 3.">,
        Enum<"EDREQ_3_1", 1, "Enable asynchronous DMA request for channel 3.">,
      ]>,
      Field<"EDREQ_4", 4, 1, ReadWrite, "Enable asynchronous DMA request in stop mode for channel 4", [
        Enum<"EDREQ_4_0", 0, "Disable asynchronous DMA request for channel 4.">,
        Enum<"EDREQ_4_1", 1, "Enable asynchronous DMA request for channel 4.">,
      ]>,
      Field<"EDREQ_5", 5, 1, ReadWrite, "Enable asynchronous DMA request in stop mode for channel 5", [
        Enum<"EDREQ_5_0", 0, "Disable asynchronous DMA request for channel 5.">,
        Enum<"EDREQ_5_1", 1, "Enable asynchronous DMA request for channel 5.">,
      ]>,
      Field<"EDREQ_6", 6, 1, ReadWrite, "Enable asynchronous DMA request in stop mode for channel 6", [
        Enum<"EDREQ_6_0", 0, "Disable asynchronous DMA request for channel 6.">,
        Enum<"EDREQ_6_1", 1, "Enable asynchronous DMA request for channel 6.">,
      ]>,
      Field<"EDREQ_7", 7, 1, ReadWrite, "Enable asynchronous DMA request in stop mode for channel 7", [
        Enum<"EDREQ_7_0", 0, "Disable asynchronous DMA request for channel 7.">,
        Enum<"EDREQ_7_1", 1, "Enable asynchronous DMA request for channel 7.">,
      ]>,
      Field<"EDREQ_8", 8, 1, ReadWrite, "Enable asynchronous DMA request in stop mode for channel 8", [
        Enum<"EDREQ_8_0", 0, "Disable asynchronous DMA request for channel 8.">,
        Enum<"EDREQ_8_1", 1, "Enable asynchronous DMA request for channel 8.">,
      ]>,
      Field<"EDREQ_9", 9, 1, ReadWrite, "Enable asynchronous DMA request in stop mode for channel 9", [
        Enum<"EDREQ_9_0", 0, "Disable asynchronous DMA request for channel 9.">,
        Enum<"EDREQ_9_1", 1, "Enable asynchronous DMA request for channel 9.">,
      ]>,
      Field<"EDREQ_10", 10, 1, ReadWrite, "Enable asynchronous DMA request in stop mode for channel 10", [
        Enum<"EDREQ_10_0", 0, "Disable asynchronous DMA request for channel 10.">,
        Enum<"EDREQ_10_1", 1, "Enable asynchronous DMA request for channel 10.">,
      ]>,
      Field<"EDREQ_11", 11, 1, ReadWrite, "Enable asynchronous DMA request in stop mode for channel 11", [
        Enum<"EDREQ_11_0", 0, "Disable asynchronous DMA request for channel 11.">,
        Enum<"EDREQ_11_1", 1, "Enable asynchronous DMA request for channel 11.">,
      ]>,
      Field<"EDREQ_12", 12, 1, ReadWrite, "Enable asynchronous DMA request in stop mode for channel 12", [
        Enum<"EDREQ_12_0", 0, "Disable asynchronous DMA request for channel 12.">,
        Enum<"EDREQ_12_1", 1, "Enable asynchronous DMA request for channel 12.">,
      ]>,
      Field<"EDREQ_13", 13, 1, ReadWrite, "Enable asynchronous DMA request in stop mode for channel 13", [
        Enum<"EDREQ_13_0", 0, "Disable asynchronous DMA request for channel 13.">,
        Enum<"EDREQ_13_1", 1, "Enable asynchronous DMA request for channel 13.">,
      ]>,
      Field<"EDREQ_14", 14, 1, ReadWrite, "Enable asynchronous DMA request in stop mode for channel 14", [
        Enum<"EDREQ_14_0", 0, "Disable asynchronous DMA request for channel 14.">,
        Enum<"EDREQ_14_1", 1, "Enable asynchronous DMA request for channel 14.">,
      ]>,
      Field<"EDREQ_15", 15, 1, ReadWrite, "Enable asynchronous DMA request in stop mode for channel 15", [
        Enum<"EDREQ_15_0", 0, "Disable asynchronous DMA request for channel 15.">,
        Enum<"EDREQ_15_1", 1, "Enable asynchronous DMA request for channel 15.">,
      ]>,
      Field<"EDREQ_16", 16, 1, ReadWrite, "Enable asynchronous DMA request in stop mode for channel 16", [
        Enum<"EDREQ_16_0", 0, "Disable asynchronous DMA request for channel 16">,
        Enum<"EDREQ_16_1", 1, "Enable asynchronous DMA request for channel 16">,
      ]>,
      Field<"EDREQ_17", 17, 1, ReadWrite, "Enable asynchronous DMA request in stop mode for channel 17", [
        Enum<"EDREQ_17_0", 0, "Disable asynchronous DMA request for channel 17">,
        Enum<"EDREQ_17_1", 1, "Enable asynchronous DMA request for channel 17">,
      ]>,
      Field<"EDREQ_18", 18, 1, ReadWrite, "Enable asynchronous DMA request in stop mode for channel 18", [
        Enum<"EDREQ_18_0", 0, "Disable asynchronous DMA request for channel 18">,
        Enum<"EDREQ_18_1", 1, "Enable asynchronous DMA request for channel 18">,
      ]>,
      Field<"EDREQ_19", 19, 1, ReadWrite, "Enable asynchronous DMA request in stop mode for channel 19", [
        Enum<"EDREQ_19_0", 0, "Disable asynchronous DMA request for channel 19">,
        Enum<"EDREQ_19_1", 1, "Enable asynchronous DMA request for channel 19">,
      ]>,
      Field<"EDREQ_20", 20, 1, ReadWrite, "Enable asynchronous DMA request in stop mode for channel 20", [
        Enum<"EDREQ_20_0", 0, "Disable asynchronous DMA request for channel 20">,
        Enum<"EDREQ_20_1", 1, "Enable asynchronous DMA request for channel 20">,
      ]>,
      Field<"EDREQ_21", 21, 1, ReadWrite, "Enable asynchronous DMA request in stop mode for channel 21", [
        Enum<"EDREQ_21_0", 0, "Disable asynchronous DMA request for channel 21">,
        Enum<"EDREQ_21_1", 1, "Enable asynchronous DMA request for channel 21">,
      ]>,
      Field<"EDREQ_22", 22, 1, ReadWrite, "Enable asynchronous DMA request in stop mode for channel 22", [
        Enum<"EDREQ_22_0", 0, "Disable asynchronous DMA request for channel 22">,
        Enum<"EDREQ_22_1", 1, "Enable asynchronous DMA request for channel 22">,
      ]>,
      Field<"EDREQ_23", 23, 1, ReadWrite, "Enable asynchronous DMA request in stop mode for channel 23", [
        Enum<"EDREQ_23_0", 0, "Disable asynchronous DMA request for channel 23">,
        Enum<"EDREQ_23_1", 1, "Enable asynchronous DMA request for channel 23">,
      ]>,
      Field<"EDREQ_24", 24, 1, ReadWrite, "Enable asynchronous DMA request in stop mode for channel 24", [
        Enum<"EDREQ_24_0", 0, "Disable asynchronous DMA request for channel 24">,
        Enum<"EDREQ_24_1", 1, "Enable asynchronous DMA request for channel 24">,
      ]>,
      Field<"EDREQ_25", 25, 1, ReadWrite, "Enable asynchronous DMA request in stop mode for channel 25", [
        Enum<"EDREQ_25_0", 0, "Disable asynchronous DMA request for channel 25">,
        Enum<"EDREQ_25_1", 1, "Enable asynchronous DMA request for channel 25">,
      ]>,
      Field<"EDREQ_26", 26, 1, ReadWrite, "Enable asynchronous DMA request in stop mode for channel 26", [
        Enum<"EDREQ_26_0", 0, "Disable asynchronous DMA request for channel 26">,
        Enum<"EDREQ_26_1", 1, "Enable asynchronous DMA request for channel 26">,
      ]>,
      Field<"EDREQ_27", 27, 1, ReadWrite, "Enable asynchronous DMA request in stop mode for channel 27", [
        Enum<"EDREQ_27_0", 0, "Disable asynchronous DMA request for channel 27">,
        Enum<"EDREQ_27_1", 1, "Enable asynchronous DMA request for channel 27">,
      ]>,
      Field<"EDREQ_28", 28, 1, ReadWrite, "Enable asynchronous DMA request in stop mode for channel 28", [
        Enum<"EDREQ_28_0", 0, "Disable asynchronous DMA request for channel 28">,
        Enum<"EDREQ_28_1", 1, "Enable asynchronous DMA request for channel 28">,
      ]>,
      Field<"EDREQ_29", 29, 1, ReadWrite, "Enable asynchronous DMA request in stop mode for channel 29", [
        Enum<"EDREQ_29_0", 0, "Disable asynchronous DMA request for channel 29">,
        Enum<"EDREQ_29_1", 1, "Enable asynchronous DMA request for channel 29">,
      ]>,
      Field<"EDREQ_30", 30, 1, ReadWrite, "Enable asynchronous DMA request in stop mode for channel 30", [
        Enum<"EDREQ_30_0", 0, "Disable asynchronous DMA request for channel 30">,
        Enum<"EDREQ_30_1", 1, "Enable asynchronous DMA request for channel 30">,
      ]>,
      Field<"EDREQ_31", 31, 1, ReadWrite, "Enable asynchronous DMA request in stop mode for channel 31", [
        Enum<"EDREQ_31_0", 0, "Disable asynchronous DMA request for channel 31">,
        Enum<"EDREQ_31_1", 1, "Enable asynchronous DMA request for channel 31">,
      ]>,
    ], "Enable Asynchronous Request in Stop Register">,
    Register<"DCHPRI3", 0x100, 8, [
      Field<"CHPRI", 0, 4, ReadWrite, "Channel n Arbitration Priority">,
      Field<"GRPPRI", 4, 2, Read, "Channel n Current Group Priority">,
      Field<"DPA", 6, 1, ReadWrite, "Disable Preempt Ability. This field resets to 0.", [
        Enum<"DPA_0", 0, "Channel n can suspend a lower priority channel.">,
        Enum<"DPA_1", 1, "Channel n cannot suspend any channel, regardless of channel priority.">,
      ]>,
      Field<"ECP", 7, 1, ReadWrite, "Enable Channel Preemption. This field resets to 0.", [
        Enum<"ECP_0", 0, "Channel n cannot be suspended by a higher priority channel's service request.">,
        Enum<"ECP_1", 1, "Channel n can be temporarily suspended by the service request of a higher priority channel.">,
      ]>,
    ], "Channel n Priority Register">,
    Register<"DCHPRI2", 0x101, 8, [
      Field<"CHPRI", 0, 4, ReadWrite, "Channel n Arbitration Priority">,
      Field<"GRPPRI", 4, 2, Read, "Channel n Current Group Priority">,
      Field<"DPA", 6, 1, ReadWrite, "Disable Preempt Ability. This field resets to 0.", [
        Enum<"DPA_0", 0, "Channel n can suspend a lower priority channel.">,
        Enum<"DPA_1", 1, "Channel n cannot suspend any channel, regardless of channel priority.">,
      ]>,
      Field<"ECP", 7, 1, ReadWrite, "Enable Channel Preemption. This field resets to 0.", [
        Enum<"ECP_0", 0, "Channel n cannot be suspended by a higher priority channel's service request.">,
        Enum<"ECP_1", 1, "Channel n can be temporarily suspended by the service request of a higher priority channel.">,
      ]>,
    ], "Channel n Priority Register">,
    Register<"DCHPRI1", 0x102, 8, [
      Field<"CHPRI", 0, 4, ReadWrite, "Channel n Arbitration Priority">,
      Field<"GRPPRI", 4, 2, Read, "Channel n Current Group Priority">,
      Field<"DPA", 6, 1, ReadWrite, "Disable Preempt Ability. This field resets to 0.", [
        Enum<"DPA_0", 0, "Channel n can suspend a lower priority channel.">,
        Enum<"DPA_1", 1, "Channel n cannot suspend any channel, regardless of channel priority.">,
      ]>,
      Field<"ECP", 7, 1, ReadWrite, "Enable Channel Preemption. This field resets to 0.", [
        Enum<"ECP_0", 0, "Channel n cannot be suspended by a higher priority channel's service request.">,
        Enum<"ECP_1", 1, "Channel n can be temporarily suspended by the service request of a higher priority channel.">,
      ]>,
    ], "Channel n Priority Register">,
    Register<"DCHPRI0", 0x103, 8, [
      Field<"CHPRI", 0, 4, ReadWrite, "Channel n Arbitration Priority">,
      Field<"GRPPRI", 4, 2, Read, "Channel n Current Group Priority">,
      Field<"DPA", 6, 1, ReadWrite, "Disable Preempt Ability. This field resets to 0.", [
        Enum<"DPA_0", 0, "Channel n can suspend a lower priority channel.">,
        Enum<"DPA_1", 1, "Channel n cannot suspend any channel, regardless of channel priority.">,
      ]>,
      Field<"ECP", 7, 1, ReadWrite, "Enable Channel Preemption. This field resets to 0.", [
        Enum<"ECP_0", 0, "Channel n cannot be suspended by a higher priority channel's service request.">,
        Enum<"ECP_1", 1, "Channel n can be temporarily suspended by the service request of a higher priority channel.">,
      ]>,
    ], "Channel n Priority Register">,
    Register<"DCHPRI7", 0x104, 8, [
      Field<"CHPRI", 0, 4, ReadWrite, "Channel n Arbitration Priority">,
      Field<"GRPPRI", 4, 2, Read, "Channel n Current Group Priority">,
      Field<"DPA", 6, 1, ReadWrite, "Disable Preempt Ability. This field resets to 0.", [
        Enum<"DPA_0", 0, "Channel n can suspend a lower priority channel.">,
        Enum<"DPA_1", 1, "Channel n cannot suspend any channel, regardless of channel priority.">,
      ]>,
      Field<"ECP", 7, 1, ReadWrite, "Enable Channel Preemption. This field resets to 0.", [
        Enum<"ECP_0", 0, "Channel n cannot be suspended by a higher priority channel's service request.">,
        Enum<"ECP_1", 1, "Channel n can be temporarily suspended by the service request of a higher priority channel.">,
      ]>,
    ], "Channel n Priority Register">,
    Register<"DCHPRI6", 0x105, 8, [
      Field<"CHPRI", 0, 4, ReadWrite, "Channel n Arbitration Priority">,
      Field<"GRPPRI", 4, 2, Read, "Channel n Current Group Priority">,
      Field<"DPA", 6, 1, ReadWrite, "Disable Preempt Ability. This field resets to 0.", [
        Enum<"DPA_0", 0, "Channel n can suspend a lower priority channel.">,
        Enum<"DPA_1", 1, "Channel n cannot suspend any channel, regardless of channel priority.">,
      ]>,
      Field<"ECP", 7, 1, ReadWrite, "Enable Channel Preemption. This field resets to 0.", [
        Enum<"ECP_0", 0, "Channel n cannot be suspended by a higher priority channel's service request.">,
        Enum<"ECP_1", 1, "Channel n can be temporarily suspended by the service request of a higher priority channel.">,
      ]>,
    ], "Channel n Priority Register">,
    Register<"DCHPRI5", 0x106, 8, [
      Field<"CHPRI", 0, 4, ReadWrite, "Channel n Arbitration Priority">,
      Field<"GRPPRI", 4, 2, Read, "Channel n Current Group Priority">,
      Field<"DPA", 6, 1, ReadWrite, "Disable Preempt Ability. This field resets to 0.", [
        Enum<"DPA_0", 0, "Channel n can suspend a lower priority channel.">,
        Enum<"DPA_1", 1, "Channel n cannot suspend any channel, regardless of channel priority.">,
      ]>,
      Field<"ECP", 7, 1, ReadWrite, "Enable Channel Preemption. This field resets to 0.", [
        Enum<"ECP_0", 0, "Channel n cannot be suspended by a higher priority channel's service request.">,
        Enum<"ECP_1", 1, "Channel n can be temporarily suspended by the service request of a higher priority channel.">,
      ]>,
    ], "Channel n Priority Register">,
    Register<"DCHPRI4", 0x107, 8, [
      Field<"CHPRI", 0, 4, ReadWrite, "Channel n Arbitration Priority">,
      Field<"GRPPRI", 4, 2, Read, "Channel n Current Group Priority">,
      Field<"DPA", 6, 1, ReadWrite, "Disable Preempt Ability. This field resets to 0.", [
        Enum<"DPA_0", 0, "Channel n can suspend a lower priority channel.">,
        Enum<"DPA_1", 1, "Channel n cannot suspend any channel, regardless of channel priority.">,
      ]>,
      Field<"ECP", 7, 1, ReadWrite, "Enable Channel Preemption. This field resets to 0.", [
        Enum<"ECP_0", 0, "Channel n cannot be suspended by a higher priority channel's service request.">,
        Enum<"ECP_1", 1, "Channel n can be temporarily suspended by the service request of a higher priority channel.">,
      ]>,
    ], "Channel n Priority Register">,
    Register<"DCHPRI11", 0x108, 8, [
      Field<"CHPRI", 0, 4, ReadWrite, "Channel n Arbitration Priority">,
      Field<"GRPPRI", 4, 2, Read, "Channel n Current Group Priority">,
      Field<"DPA", 6, 1, ReadWrite, "Disable Preempt Ability. This field resets to 0.", [
        Enum<"DPA_0", 0, "Channel n can suspend a lower priority channel.">,
        Enum<"DPA_1", 1, "Channel n cannot suspend any channel, regardless of channel priority.">,
      ]>,
      Field<"ECP", 7, 1, ReadWrite, "Enable Channel Preemption. This field resets to 0.", [
        Enum<"ECP_0", 0, "Channel n cannot be suspended by a higher priority channel's service request.">,
        Enum<"ECP_1", 1, "Channel n can be temporarily suspended by the service request of a higher priority channel.">,
      ]>,
    ], "Channel n Priority Register">,
    Register<"DCHPRI10", 0x109, 8, [
      Field<"CHPRI", 0, 4, ReadWrite, "Channel n Arbitration Priority">,
      Field<"GRPPRI", 4, 2, Read, "Channel n Current Group Priority">,
      Field<"DPA", 6, 1, ReadWrite, "Disable Preempt Ability. This field resets to 0.", [
        Enum<"DPA_0", 0, "Channel n can suspend a lower priority channel.">,
        Enum<"DPA_1", 1, "Channel n cannot suspend any channel, regardless of channel priority.">,
      ]>,
      Field<"ECP", 7, 1, ReadWrite, "Enable Channel Preemption. This field resets to 0.", [
        Enum<"ECP_0", 0, "Channel n cannot be suspended by a higher priority channel's service request.">,
        Enum<"ECP_1", 1, "Channel n can be temporarily suspended by the service request of a higher priority channel.">,
      ]>,
    ], "Channel n Priority Register">,
    Register<"DCHPRI9", 0x10a, 8, [
      Field<"CHPRI", 0, 4, ReadWrite, "Channel n Arbitration Priority">,
      Field<"GRPPRI", 4, 2, Read, "Channel n Current Group Priority">,
      Field<"DPA", 6, 1, ReadWrite, "Disable Preempt Ability. This field resets to 0.", [
        Enum<"DPA_0", 0, "Channel n can suspend a lower priority channel.">,
        Enum<"DPA_1", 1, "Channel n cannot suspend any channel, regardless of channel priority.">,
      ]>,
      Field<"ECP", 7, 1, ReadWrite, "Enable Channel Preemption. This field resets to 0.", [
        Enum<"ECP_0", 0, "Channel n cannot be suspended by a higher priority channel's service request.">,
        Enum<"ECP_1", 1, "Channel n can be temporarily suspended by the service request of a higher priority channel.">,
      ]>,
    ], "Channel n Priority Register">,
    Register<"DCHPRI8", 0x10b, 8, [
      Field<"CHPRI", 0, 4, ReadWrite, "Channel n Arbitration Priority">,
      Field<"GRPPRI", 4, 2, Read, "Channel n Current Group Priority">,
      Field<"DPA", 6, 1, ReadWrite, "Disable Preempt Ability. This field resets to 0.", [
        Enum<"DPA_0", 0, "Channel n can suspend a lower priority channel.">,
        Enum<"DPA_1", 1, "Channel n cannot suspend any channel, regardless of channel priority.">,
      ]>,
      Field<"ECP", 7, 1, ReadWrite, "Enable Channel Preemption. This field resets to 0.", [
        Enum<"ECP_0", 0, "Channel n cannot be suspended by a higher priority channel's service request.">,
        Enum<"ECP_1", 1, "Channel n can be temporarily suspended by the service request of a higher priority channel.">,
      ]>,
    ], "Channel n Priority Register">,
    Register<"DCHPRI15", 0x10c, 8, [
      Field<"CHPRI", 0, 4, ReadWrite, "Channel n Arbitration Priority">,
      Field<"GRPPRI", 4, 2, Read, "Channel n Current Group Priority">,
      Field<"DPA", 6, 1, ReadWrite, "Disable Preempt Ability. This field resets to 0.", [
        Enum<"DPA_0", 0, "Channel n can suspend a lower priority channel.">,
        Enum<"DPA_1", 1, "Channel n cannot suspend any channel, regardless of channel priority.">,
      ]>,
      Field<"ECP", 7, 1, ReadWrite, "Enable Channel Preemption. This field resets to 0.", [
        Enum<"ECP_0", 0, "Channel n cannot be suspended by a higher priority channel's service request.">,
        Enum<"ECP_1", 1, "Channel n can be temporarily suspended by the service request of a higher priority channel.">,
      ]>,
    ], "Channel n Priority Register">,
    Register<"DCHPRI14", 0x10d, 8, [
      Field<"CHPRI", 0, 4, ReadWrite, "Channel n Arbitration Priority">,
      Field<"GRPPRI", 4, 2, Read, "Channel n Current Group Priority">,
      Field<"DPA", 6, 1, ReadWrite, "Disable Preempt Ability. This field resets to 0.", [
        Enum<"DPA_0", 0, "Channel n can suspend a lower priority channel.">,
        Enum<"DPA_1", 1, "Channel n cannot suspend any channel, regardless of channel priority.">,
      ]>,
      Field<"ECP", 7, 1, ReadWrite, "Enable Channel Preemption. This field resets to 0.", [
        Enum<"ECP_0", 0, "Channel n cannot be suspended by a higher priority channel's service request.">,
        Enum<"ECP_1", 1, "Channel n can be temporarily suspended by the service request of a higher priority channel.">,
      ]>,
    ], "Channel n Priority Register">,
    Register<"DCHPRI13", 0x10e, 8, [
      Field<"CHPRI", 0, 4, ReadWrite, "Channel n Arbitration Priority">,
      Field<"GRPPRI", 4, 2, Read, "Channel n Current Group Priority">,
      Field<"DPA", 6, 1, ReadWrite, "Disable Preempt Ability. This field resets to 0.", [
        Enum<"DPA_0", 0, "Channel n can suspend a lower priority channel.">,
        Enum<"DPA_1", 1, "Channel n cannot suspend any channel, regardless of channel priority.">,
      ]>,
      Field<"ECP", 7, 1, ReadWrite, "Enable Channel Preemption. This field resets to 0.", [
        Enum<"ECP_0", 0, "Channel n cannot be suspended by a higher priority channel's service request.">,
        Enum<"ECP_1", 1, "Channel n can be temporarily suspended by the service request of a higher priority channel.">,
      ]>,
    ], "Channel n Priority Register">,
    Register<"DCHPRI12", 0x10f, 8, [
      Field<"CHPRI", 0, 4, ReadWrite, "Channel n Arbitration Priority">,
      Field<"GRPPRI", 4, 2, Read, "Channel n Current Group Priority">,
      Field<"DPA", 6, 1, ReadWrite, "Disable Preempt Ability. This field resets to 0.", [
        Enum<"DPA_0", 0, "Channel n can suspend a lower priority channel.">,
        Enum<"DPA_1", 1, "Channel n cannot suspend any channel, regardless of channel priority.">,
      ]>,
      Field<"ECP", 7, 1, ReadWrite, "Enable Channel Preemption. This field resets to 0.", [
        Enum<"ECP_0", 0, "Channel n cannot be suspended by a higher priority channel's service request.">,
        Enum<"ECP_1", 1, "Channel n can be temporarily suspended by the service request of a higher priority channel.">,
      ]>,
    ], "Channel n Priority Register">,
    Register<"DCHPRI19", 0x110, 8, [
      Field<"CHPRI", 0, 4, ReadWrite, "Channel n Arbitration Priority">,
      Field<"GRPPRI", 4, 2, Read, "Channel n Current Group Priority">,
      Field<"DPA", 6, 1, ReadWrite, "Disable Preempt Ability. This field resets to 0.", [
        Enum<"DPA_0", 0, "Channel n can suspend a lower priority channel.">,
        Enum<"DPA_1", 1, "Channel n cannot suspend any channel, regardless of channel priority.">,
      ]>,
      Field<"ECP", 7, 1, ReadWrite, "Enable Channel Preemption. This field resets to 0.", [
        Enum<"ECP_0", 0, "Channel n cannot be suspended by a higher priority channel's service request.">,
        Enum<"ECP_1", 1, "Channel n can be temporarily suspended by the service request of a higher priority channel.">,
      ]>,
    ], "Channel n Priority Register">,
    Register<"DCHPRI18", 0x111, 8, [
      Field<"CHPRI", 0, 4, ReadWrite, "Channel n Arbitration Priority">,
      Field<"GRPPRI", 4, 2, Read, "Channel n Current Group Priority">,
      Field<"DPA", 6, 1, ReadWrite, "Disable Preempt Ability. This field resets to 0.", [
        Enum<"DPA_0", 0, "Channel n can suspend a lower priority channel.">,
        Enum<"DPA_1", 1, "Channel n cannot suspend any channel, regardless of channel priority.">,
      ]>,
      Field<"ECP", 7, 1, ReadWrite, "Enable Channel Preemption. This field resets to 0.", [
        Enum<"ECP_0", 0, "Channel n cannot be suspended by a higher priority channel's service request.">,
        Enum<"ECP_1", 1, "Channel n can be temporarily suspended by the service request of a higher priority channel.">,
      ]>,
    ], "Channel n Priority Register">,
    Register<"DCHPRI17", 0x112, 8, [
      Field<"CHPRI", 0, 4, ReadWrite, "Channel n Arbitration Priority">,
      Field<"GRPPRI", 4, 2, Read, "Channel n Current Group Priority">,
      Field<"DPA", 6, 1, ReadWrite, "Disable Preempt Ability. This field resets to 0.", [
        Enum<"DPA_0", 0, "Channel n can suspend a lower priority channel.">,
        Enum<"DPA_1", 1, "Channel n cannot suspend any channel, regardless of channel priority.">,
      ]>,
      Field<"ECP", 7, 1, ReadWrite, "Enable Channel Preemption. This field resets to 0.", [
        Enum<"ECP_0", 0, "Channel n cannot be suspended by a higher priority channel's service request.">,
        Enum<"ECP_1", 1, "Channel n can be temporarily suspended by the service request of a higher priority channel.">,
      ]>,
    ], "Channel n Priority Register">,
    Register<"DCHPRI16", 0x113, 8, [
      Field<"CHPRI", 0, 4, ReadWrite, "Channel n Arbitration Priority">,
      Field<"GRPPRI", 4, 2, Read, "Channel n Current Group Priority">,
      Field<"DPA", 6, 1, ReadWrite, "Disable Preempt Ability. This field resets to 0.", [
        Enum<"DPA_0", 0, "Channel n can suspend a lower priority channel.">,
        Enum<"DPA_1", 1, "Channel n cannot suspend any channel, regardless of channel priority.">,
      ]>,
      Field<"ECP", 7, 1, ReadWrite, "Enable Channel Preemption. This field resets to 0.", [
        Enum<"ECP_0", 0, "Channel n cannot be suspended by a higher priority channel's service request.">,
        Enum<"ECP_1", 1, "Channel n can be temporarily suspended by the service request of a higher priority channel.">,
      ]>,
    ], "Channel n Priority Register">,
    Register<"DCHPRI23", 0x114, 8, [
      Field<"CHPRI", 0, 4, ReadWrite, "Channel n Arbitration Priority">,
      Field<"GRPPRI", 4, 2, Read, "Channel n Current Group Priority">,
      Field<"DPA", 6, 1, ReadWrite, "Disable Preempt Ability. This field resets to 0.", [
        Enum<"DPA_0", 0, "Channel n can suspend a lower priority channel.">,
        Enum<"DPA_1", 1, "Channel n cannot suspend any channel, regardless of channel priority.">,
      ]>,
      Field<"ECP", 7, 1, ReadWrite, "Enable Channel Preemption. This field resets to 0.", [
        Enum<"ECP_0", 0, "Channel n cannot be suspended by a higher priority channel's service request.">,
        Enum<"ECP_1", 1, "Channel n can be temporarily suspended by the service request of a higher priority channel.">,
      ]>,
    ], "Channel n Priority Register">,
    Register<"DCHPRI22", 0x115, 8, [
      Field<"CHPRI", 0, 4, ReadWrite, "Channel n Arbitration Priority">,
      Field<"GRPPRI", 4, 2, Read, "Channel n Current Group Priority">,
      Field<"DPA", 6, 1, ReadWrite, "Disable Preempt Ability. This field resets to 0.", [
        Enum<"DPA_0", 0, "Channel n can suspend a lower priority channel.">,
        Enum<"DPA_1", 1, "Channel n cannot suspend any channel, regardless of channel priority.">,
      ]>,
      Field<"ECP", 7, 1, ReadWrite, "Enable Channel Preemption. This field resets to 0.", [
        Enum<"ECP_0", 0, "Channel n cannot be suspended by a higher priority channel's service request.">,
        Enum<"ECP_1", 1, "Channel n can be temporarily suspended by the service request of a higher priority channel.">,
      ]>,
    ], "Channel n Priority Register">,
    Register<"DCHPRI21", 0x116, 8, [
      Field<"CHPRI", 0, 4, ReadWrite, "Channel n Arbitration Priority">,
      Field<"GRPPRI", 4, 2, Read, "Channel n Current Group Priority">,
      Field<"DPA", 6, 1, ReadWrite, "Disable Preempt Ability. This field resets to 0.", [
        Enum<"DPA_0", 0, "Channel n can suspend a lower priority channel.">,
        Enum<"DPA_1", 1, "Channel n cannot suspend any channel, regardless of channel priority.">,
      ]>,
      Field<"ECP", 7, 1, ReadWrite, "Enable Channel Preemption. This field resets to 0.", [
        Enum<"ECP_0", 0, "Channel n cannot be suspended by a higher priority channel's service request.">,
        Enum<"ECP_1", 1, "Channel n can be temporarily suspended by the service request of a higher priority channel.">,
      ]>,
    ], "Channel n Priority Register">,
    Register<"DCHPRI20", 0x117, 8, [
      Field<"CHPRI", 0, 4, ReadWrite, "Channel n Arbitration Priority">,
      Field<"GRPPRI", 4, 2, Read, "Channel n Current Group Priority">,
      Field<"DPA", 6, 1, ReadWrite, "Disable Preempt Ability. This field resets to 0.", [
        Enum<"DPA_0", 0, "Channel n can suspend a lower priority channel.">,
        Enum<"DPA_1", 1, "Channel n cannot suspend any channel, regardless of channel priority.">,
      ]>,
      Field<"ECP", 7, 1, ReadWrite, "Enable Channel Preemption. This field resets to 0.", [
        Enum<"ECP_0", 0, "Channel n cannot be suspended by a higher priority channel's service request.">,
        Enum<"ECP_1", 1, "Channel n can be temporarily suspended by the service request of a higher priority channel.">,
      ]>,
    ], "Channel n Priority Register">,
    Register<"DCHPRI27", 0x118, 8, [
      Field<"CHPRI", 0, 4, ReadWrite, "Channel n Arbitration Priority">,
      Field<"GRPPRI", 4, 2, Read, "Channel n Current Group Priority">,
      Field<"DPA", 6, 1, ReadWrite, "Disable Preempt Ability. This field resets to 0.", [
        Enum<"DPA_0", 0, "Channel n can suspend a lower priority channel.">,
        Enum<"DPA_1", 1, "Channel n cannot suspend any channel, regardless of channel priority.">,
      ]>,
      Field<"ECP", 7, 1, ReadWrite, "Enable Channel Preemption. This field resets to 0.", [
        Enum<"ECP_0", 0, "Channel n cannot be suspended by a higher priority channel's service request.">,
        Enum<"ECP_1", 1, "Channel n can be temporarily suspended by the service request of a higher priority channel.">,
      ]>,
    ], "Channel n Priority Register">,
    Register<"DCHPRI26", 0x119, 8, [
      Field<"CHPRI", 0, 4, ReadWrite, "Channel n Arbitration Priority">,
      Field<"GRPPRI", 4, 2, Read, "Channel n Current Group Priority">,
      Field<"DPA", 6, 1, ReadWrite, "Disable Preempt Ability. This field resets to 0.", [
        Enum<"DPA_0", 0, "Channel n can suspend a lower priority channel.">,
        Enum<"DPA_1", 1, "Channel n cannot suspend any channel, regardless of channel priority.">,
      ]>,
      Field<"ECP", 7, 1, ReadWrite, "Enable Channel Preemption. This field resets to 0.", [
        Enum<"ECP_0", 0, "Channel n cannot be suspended by a higher priority channel's service request.">,
        Enum<"ECP_1", 1, "Channel n can be temporarily suspended by the service request of a higher priority channel.">,
      ]>,
    ], "Channel n Priority Register">,
    Register<"DCHPRI25", 0x11a, 8, [
      Field<"CHPRI", 0, 4, ReadWrite, "Channel n Arbitration Priority">,
      Field<"GRPPRI", 4, 2, Read, "Channel n Current Group Priority">,
      Field<"DPA", 6, 1, ReadWrite, "Disable Preempt Ability. This field resets to 0.", [
        Enum<"DPA_0", 0, "Channel n can suspend a lower priority channel.">,
        Enum<"DPA_1", 1, "Channel n cannot suspend any channel, regardless of channel priority.">,
      ]>,
      Field<"ECP", 7, 1, ReadWrite, "Enable Channel Preemption. This field resets to 0.", [
        Enum<"ECP_0", 0, "Channel n cannot be suspended by a higher priority channel's service request.">,
        Enum<"ECP_1", 1, "Channel n can be temporarily suspended by the service request of a higher priority channel.">,
      ]>,
    ], "Channel n Priority Register">,
    Register<"DCHPRI24", 0x11b, 8, [
      Field<"CHPRI", 0, 4, ReadWrite, "Channel n Arbitration Priority">,
      Field<"GRPPRI", 4, 2, Read, "Channel n Current Group Priority">,
      Field<"DPA", 6, 1, ReadWrite, "Disable Preempt Ability. This field resets to 0.", [
        Enum<"DPA_0", 0, "Channel n can suspend a lower priority channel.">,
        Enum<"DPA_1", 1, "Channel n cannot suspend any channel, regardless of channel priority.">,
      ]>,
      Field<"ECP", 7, 1, ReadWrite, "Enable Channel Preemption. This field resets to 0.", [
        Enum<"ECP_0", 0, "Channel n cannot be suspended by a higher priority channel's service request.">,
        Enum<"ECP_1", 1, "Channel n can be temporarily suspended by the service request of a higher priority channel.">,
      ]>,
    ], "Channel n Priority Register">,
    Register<"DCHPRI31", 0x11c, 8, [
      Field<"CHPRI", 0, 4, ReadWrite, "Channel n Arbitration Priority">,
      Field<"GRPPRI", 4, 2, Read, "Channel n Current Group Priority">,
      Field<"DPA", 6, 1, ReadWrite, "Disable Preempt Ability. This field resets to 0.", [
        Enum<"DPA_0", 0, "Channel n can suspend a lower priority channel.">,
        Enum<"DPA_1", 1, "Channel n cannot suspend any channel, regardless of channel priority.">,
      ]>,
      Field<"ECP", 7, 1, ReadWrite, "Enable Channel Preemption. This field resets to 0.", [
        Enum<"ECP_0", 0, "Channel n cannot be suspended by a higher priority channel's service request.">,
        Enum<"ECP_1", 1, "Channel n can be temporarily suspended by the service request of a higher priority channel.">,
      ]>,
    ], "Channel n Priority Register">,
    Register<"DCHPRI30", 0x11d, 8, [
      Field<"CHPRI", 0, 4, ReadWrite, "Channel n Arbitration Priority">,
      Field<"GRPPRI", 4, 2, Read, "Channel n Current Group Priority">,
      Field<"DPA", 6, 1, ReadWrite, "Disable Preempt Ability. This field resets to 0.", [
        Enum<"DPA_0", 0, "Channel n can suspend a lower priority channel.">,
        Enum<"DPA_1", 1, "Channel n cannot suspend any channel, regardless of channel priority.">,
      ]>,
      Field<"ECP", 7, 1, ReadWrite, "Enable Channel Preemption. This field resets to 0.", [
        Enum<"ECP_0", 0, "Channel n cannot be suspended by a higher priority channel's service request.">,
        Enum<"ECP_1", 1, "Channel n can be temporarily suspended by the service request of a higher priority channel.">,
      ]>,
    ], "Channel n Priority Register">,
    Register<"DCHPRI29", 0x11e, 8, [
      Field<"CHPRI", 0, 4, ReadWrite, "Channel n Arbitration Priority">,
      Field<"GRPPRI", 4, 2, Read, "Channel n Current Group Priority">,
      Field<"DPA", 6, 1, ReadWrite, "Disable Preempt Ability. This field resets to 0.", [
        Enum<"DPA_0", 0, "Channel n can suspend a lower priority channel.">,
        Enum<"DPA_1", 1, "Channel n cannot suspend any channel, regardless of channel priority.">,
      ]>,
      Field<"ECP", 7, 1, ReadWrite, "Enable Channel Preemption. This field resets to 0.", [
        Enum<"ECP_0", 0, "Channel n cannot be suspended by a higher priority channel's service request.">,
        Enum<"ECP_1", 1, "Channel n can be temporarily suspended by the service request of a higher priority channel.">,
      ]>,
    ], "Channel n Priority Register">,
    Register<"DCHPRI28", 0x11f, 8, [
      Field<"CHPRI", 0, 4, ReadWrite, "Channel n Arbitration Priority">,
      Field<"GRPPRI", 4, 2, Read, "Channel n Current Group Priority">,
      Field<"DPA", 6, 1, ReadWrite, "Disable Preempt Ability. This field resets to 0.", [
        Enum<"DPA_0", 0, "Channel n can suspend a lower priority channel.">,
        Enum<"DPA_1", 1, "Channel n cannot suspend any channel, regardless of channel priority.">,
      ]>,
      Field<"ECP", 7, 1, ReadWrite, "Enable Channel Preemption. This field resets to 0.", [
        Enum<"ECP_0", 0, "Channel n cannot be suspended by a higher priority channel's service request.">,
        Enum<"ECP_1", 1, "Channel n can be temporarily suspended by the service request of a higher priority channel.">,
      ]>,
    ], "Channel n Priority Register">,
    Register<"TCD0_SADDR", 0x1000, 32, [
      Field<"SADDR", 0, 32, ReadWrite, "Source Address">,
    ], "TCD Source Address">,
    Register<"TCD0_SOFF", 0x1004, 16, [
      Field<"SOFF", 0, 16, ReadWrite, "Source address signed offset">,
    ], "TCD Signed Source Address Offset">,
    Register<"TCD0_ATTR", 0x1006, 16, [
      Field<"DSIZE", 0, 3, ReadWrite, "Destination data transfer size">,
      Field<"DMOD", 3, 5, ReadWrite, "Destination Address Modulo">,
      Field<"SSIZE", 8, 3, ReadWrite, "Source data transfer size", [
        Enum<"SSIZE_0", 0, "8-bit">,
        Enum<"SSIZE_1", 1, "16-bit">,
        Enum<"SSIZE_2", 2, "32-bit">,
        Enum<"SSIZE_3", 3, "64-bit">,
        Enum<"SSIZE_5", 5, "32-byte burst (4 beats of 64 bits)">,
      ]>,
      Field<"SMOD", 11, 5, ReadWrite, "Source Address Modulo", [
        Enum<"SMOD_0", 0, "Source address modulo feature is disabled">,
        Enum<"SMOD_1", 1, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_2", 2, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_3", 3, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_4", 4, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_5", 5, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_6", 6, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_7", 7, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_8", 8, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_9", 9, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
      ]>,
    ], "TCD Transfer Attributes">,
    Register<"TCD0_NBYTES_MLNO", 0x1008, 32, [
      Field<"NBYTES", 0, 32, ReadWrite, "Minor Byte Transfer Count">,
    ], "TCD Minor Byte Count (Minor Loop Mapping Disabled)">,
    Register<"TCD0_NBYTES_MLOFFNO", 0x1008, 32, [
      Field<"NBYTES", 0, 30, ReadWrite, "Minor Byte Transfer Count">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping Enabled and Offset Disabled)">,
    Register<"TCD0_NBYTES_MLOFFYES", 0x1008, 32, [
      Field<"NBYTES", 0, 10, ReadWrite, "Minor Byte Transfer Count">,
      Field<"MLOFF", 10, 20, ReadWrite, "If SMLOE or DMLOE is set, this field represents a sign-extended offset applied to the source or destination address to form the next-state value after the minor loop completes.">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping and Offset Enabled)">,
    Register<"TCD0_SLAST", 0x100c, 32, [
      Field<"SLAST", 0, 32, ReadWrite, "Last Source Address Adjustment">,
    ], "TCD Last Source Address Adjustment">,
    Register<"TCD0_DADDR", 0x1010, 32, [
      Field<"DADDR", 0, 32, ReadWrite, "Destination Address">,
    ], "TCD Destination Address">,
    Register<"TCD0_DOFF", 0x1014, 16, [
      Field<"DOFF", 0, 16, ReadWrite, "Destination Address Signed Offset">,
    ], "TCD Signed Destination Address Offset">,
    Register<"TCD0_CITER_ELINKNO", 0x1016, 16, [
      Field<"CITER", 0, 15, ReadWrite, "Current Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD0_CITER_ELINKYES", 0x1016, 16, [
      Field<"CITER", 0, 9, ReadWrite, "Current Major Iteration Count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Minor Loop Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD0_DLASTSGA", 0x1018, 32, [
      Field<"DLASTSGA", 0, 32, ReadWrite, "DLASTSGA">,
    ], "TCD Last Destination Address Adjustment/Scatter Gather Address">,
    Register<"TCD0_CSR", 0x101c, 16, [
      Field<"START", 0, 1, ReadWrite, "Channel Start", [
        Enum<"START_0", 0, "The channel is not explicitly started.">,
        Enum<"START_1", 1, "The channel is explicitly started via a software initiated service request.">,
      ]>,
      Field<"INTMAJOR", 1, 1, ReadWrite, "Enable an interrupt when major iteration count completes.", [
        Enum<"INTMAJOR_0", 0, "The end-of-major loop interrupt is disabled.">,
        Enum<"INTMAJOR_1", 1, "The end-of-major loop interrupt is enabled.">,
      ]>,
      Field<"INTHALF", 2, 1, ReadWrite, "Enable an interrupt when major counter is half complete.", [
        Enum<"INTHALF_0", 0, "The half-point interrupt is disabled.">,
        Enum<"INTHALF_1", 1, "The half-point interrupt is enabled.">,
      ]>,
      Field<"DREQ", 3, 1, ReadWrite, "Disable Request", [
        Enum<"DREQ_0", 0, "The channel's ERQ bit is not affected.">,
        Enum<"DREQ_1", 1, "The channel's ERQ bit is cleared when the major loop is complete.">,
      ]>,
      Field<"ESG", 4, 1, ReadWrite, "Enable Scatter/Gather Processing", [
        Enum<"ESG_0", 0, "The current channel's TCD is normal format.">,
        Enum<"ESG_1", 1, "The current channel's TCD specifies a scatter gather format. The DLASTSGA field provides a memory pointer to the next TCD to be loaded into this channel after the major loop completes its execution.">,
      ]>,
      Field<"MAJORELINK", 5, 1, ReadWrite, "Enable channel-to-channel linking on major loop complete", [
        Enum<"MAJORELINK_0", 0, "The channel-to-channel linking is disabled.">,
        Enum<"MAJORELINK_1", 1, "The channel-to-channel linking is enabled.">,
      ]>,
      Field<"ACTIVE", 6, 1, Read, "Channel Active">,
      Field<"DONE", 7, 1, ReadWriteZeroToClear, "Channel Done">,
      Field<"MAJORLINKCH", 8, 5, ReadWrite, "Major Loop Link Channel Number">,
      Field<"BWC", 14, 2, ReadWrite, "Bandwidth Control", [
        Enum<"BWC_0", 0, "No eDMA engine stalls.">,
        Enum<"BWC_2", 2, "eDMA engine stalls for 4 cycles after each R/W.">,
        Enum<"BWC_3", 3, "eDMA engine stalls for 8 cycles after each R/W.">,
      ]>,
    ], "TCD Control and Status">,
    Register<"TCD0_BITER_ELINKNO", 0x101e, 16, [
      Field<"BITER", 0, 15, ReadWrite, "Starting Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD0_BITER_ELINKYES", 0x101e, 16, [
      Field<"BITER", 0, 9, ReadWrite, "Starting major iteration count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD1_SADDR", 0x1020, 32, [
      Field<"SADDR", 0, 32, ReadWrite, "Source Address">,
    ], "TCD Source Address">,
    Register<"TCD1_SOFF", 0x1024, 16, [
      Field<"SOFF", 0, 16, ReadWrite, "Source address signed offset">,
    ], "TCD Signed Source Address Offset">,
    Register<"TCD1_ATTR", 0x1026, 16, [
      Field<"DSIZE", 0, 3, ReadWrite, "Destination data transfer size">,
      Field<"DMOD", 3, 5, ReadWrite, "Destination Address Modulo">,
      Field<"SSIZE", 8, 3, ReadWrite, "Source data transfer size", [
        Enum<"SSIZE_0", 0, "8-bit">,
        Enum<"SSIZE_1", 1, "16-bit">,
        Enum<"SSIZE_2", 2, "32-bit">,
        Enum<"SSIZE_3", 3, "64-bit">,
        Enum<"SSIZE_5", 5, "32-byte burst (4 beats of 64 bits)">,
      ]>,
      Field<"SMOD", 11, 5, ReadWrite, "Source Address Modulo", [
        Enum<"SMOD_0", 0, "Source address modulo feature is disabled">,
        Enum<"SMOD_1", 1, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_2", 2, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_3", 3, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_4", 4, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_5", 5, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_6", 6, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_7", 7, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_8", 8, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_9", 9, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
      ]>,
    ], "TCD Transfer Attributes">,
    Register<"TCD1_NBYTES_MLNO", 0x1028, 32, [
      Field<"NBYTES", 0, 32, ReadWrite, "Minor Byte Transfer Count">,
    ], "TCD Minor Byte Count (Minor Loop Mapping Disabled)">,
    Register<"TCD1_NBYTES_MLOFFNO", 0x1028, 32, [
      Field<"NBYTES", 0, 30, ReadWrite, "Minor Byte Transfer Count">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping Enabled and Offset Disabled)">,
    Register<"TCD1_NBYTES_MLOFFYES", 0x1028, 32, [
      Field<"NBYTES", 0, 10, ReadWrite, "Minor Byte Transfer Count">,
      Field<"MLOFF", 10, 20, ReadWrite, "If SMLOE or DMLOE is set, this field represents a sign-extended offset applied to the source or destination address to form the next-state value after the minor loop completes.">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping and Offset Enabled)">,
    Register<"TCD1_SLAST", 0x102c, 32, [
      Field<"SLAST", 0, 32, ReadWrite, "Last Source Address Adjustment">,
    ], "TCD Last Source Address Adjustment">,
    Register<"TCD1_DADDR", 0x1030, 32, [
      Field<"DADDR", 0, 32, ReadWrite, "Destination Address">,
    ], "TCD Destination Address">,
    Register<"TCD1_DOFF", 0x1034, 16, [
      Field<"DOFF", 0, 16, ReadWrite, "Destination Address Signed Offset">,
    ], "TCD Signed Destination Address Offset">,
    Register<"TCD1_CITER_ELINKNO", 0x1036, 16, [
      Field<"CITER", 0, 15, ReadWrite, "Current Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD1_CITER_ELINKYES", 0x1036, 16, [
      Field<"CITER", 0, 9, ReadWrite, "Current Major Iteration Count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Minor Loop Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD1_DLASTSGA", 0x1038, 32, [
      Field<"DLASTSGA", 0, 32, ReadWrite, "DLASTSGA">,
    ], "TCD Last Destination Address Adjustment/Scatter Gather Address">,
    Register<"TCD1_CSR", 0x103c, 16, [
      Field<"START", 0, 1, ReadWrite, "Channel Start", [
        Enum<"START_0", 0, "The channel is not explicitly started.">,
        Enum<"START_1", 1, "The channel is explicitly started via a software initiated service request.">,
      ]>,
      Field<"INTMAJOR", 1, 1, ReadWrite, "Enable an interrupt when major iteration count completes.", [
        Enum<"INTMAJOR_0", 0, "The end-of-major loop interrupt is disabled.">,
        Enum<"INTMAJOR_1", 1, "The end-of-major loop interrupt is enabled.">,
      ]>,
      Field<"INTHALF", 2, 1, ReadWrite, "Enable an interrupt when major counter is half complete.", [
        Enum<"INTHALF_0", 0, "The half-point interrupt is disabled.">,
        Enum<"INTHALF_1", 1, "The half-point interrupt is enabled.">,
      ]>,
      Field<"DREQ", 3, 1, ReadWrite, "Disable Request", [
        Enum<"DREQ_0", 0, "The channel's ERQ bit is not affected.">,
        Enum<"DREQ_1", 1, "The channel's ERQ bit is cleared when the major loop is complete.">,
      ]>,
      Field<"ESG", 4, 1, ReadWrite, "Enable Scatter/Gather Processing", [
        Enum<"ESG_0", 0, "The current channel's TCD is normal format.">,
        Enum<"ESG_1", 1, "The current channel's TCD specifies a scatter gather format. The DLASTSGA field provides a memory pointer to the next TCD to be loaded into this channel after the major loop completes its execution.">,
      ]>,
      Field<"MAJORELINK", 5, 1, ReadWrite, "Enable channel-to-channel linking on major loop complete", [
        Enum<"MAJORELINK_0", 0, "The channel-to-channel linking is disabled.">,
        Enum<"MAJORELINK_1", 1, "The channel-to-channel linking is enabled.">,
      ]>,
      Field<"ACTIVE", 6, 1, Read, "Channel Active">,
      Field<"DONE", 7, 1, ReadWriteZeroToClear, "Channel Done">,
      Field<"MAJORLINKCH", 8, 5, ReadWrite, "Major Loop Link Channel Number">,
      Field<"BWC", 14, 2, ReadWrite, "Bandwidth Control", [
        Enum<"BWC_0", 0, "No eDMA engine stalls.">,
        Enum<"BWC_2", 2, "eDMA engine stalls for 4 cycles after each R/W.">,
        Enum<"BWC_3", 3, "eDMA engine stalls for 8 cycles after each R/W.">,
      ]>,
    ], "TCD Control and Status">,
    Register<"TCD1_BITER_ELINKNO", 0x103e, 16, [
      Field<"BITER", 0, 15, ReadWrite, "Starting Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD1_BITER_ELINKYES", 0x103e, 16, [
      Field<"BITER", 0, 9, ReadWrite, "Starting major iteration count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD2_SADDR", 0x1040, 32, [
      Field<"SADDR", 0, 32, ReadWrite, "Source Address">,
    ], "TCD Source Address">,
    Register<"TCD2_SOFF", 0x1044, 16, [
      Field<"SOFF", 0, 16, ReadWrite, "Source address signed offset">,
    ], "TCD Signed Source Address Offset">,
    Register<"TCD2_ATTR", 0x1046, 16, [
      Field<"DSIZE", 0, 3, ReadWrite, "Destination data transfer size">,
      Field<"DMOD", 3, 5, ReadWrite, "Destination Address Modulo">,
      Field<"SSIZE", 8, 3, ReadWrite, "Source data transfer size", [
        Enum<"SSIZE_0", 0, "8-bit">,
        Enum<"SSIZE_1", 1, "16-bit">,
        Enum<"SSIZE_2", 2, "32-bit">,
        Enum<"SSIZE_3", 3, "64-bit">,
        Enum<"SSIZE_5", 5, "32-byte burst (4 beats of 64 bits)">,
      ]>,
      Field<"SMOD", 11, 5, ReadWrite, "Source Address Modulo", [
        Enum<"SMOD_0", 0, "Source address modulo feature is disabled">,
        Enum<"SMOD_1", 1, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_2", 2, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_3", 3, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_4", 4, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_5", 5, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_6", 6, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_7", 7, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_8", 8, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_9", 9, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
      ]>,
    ], "TCD Transfer Attributes">,
    Register<"TCD2_NBYTES_MLNO", 0x1048, 32, [
      Field<"NBYTES", 0, 32, ReadWrite, "Minor Byte Transfer Count">,
    ], "TCD Minor Byte Count (Minor Loop Mapping Disabled)">,
    Register<"TCD2_NBYTES_MLOFFNO", 0x1048, 32, [
      Field<"NBYTES", 0, 30, ReadWrite, "Minor Byte Transfer Count">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping Enabled and Offset Disabled)">,
    Register<"TCD2_NBYTES_MLOFFYES", 0x1048, 32, [
      Field<"NBYTES", 0, 10, ReadWrite, "Minor Byte Transfer Count">,
      Field<"MLOFF", 10, 20, ReadWrite, "If SMLOE or DMLOE is set, this field represents a sign-extended offset applied to the source or destination address to form the next-state value after the minor loop completes.">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping and Offset Enabled)">,
    Register<"TCD2_SLAST", 0x104c, 32, [
      Field<"SLAST", 0, 32, ReadWrite, "Last Source Address Adjustment">,
    ], "TCD Last Source Address Adjustment">,
    Register<"TCD2_DADDR", 0x1050, 32, [
      Field<"DADDR", 0, 32, ReadWrite, "Destination Address">,
    ], "TCD Destination Address">,
    Register<"TCD2_DOFF", 0x1054, 16, [
      Field<"DOFF", 0, 16, ReadWrite, "Destination Address Signed Offset">,
    ], "TCD Signed Destination Address Offset">,
    Register<"TCD2_CITER_ELINKNO", 0x1056, 16, [
      Field<"CITER", 0, 15, ReadWrite, "Current Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD2_CITER_ELINKYES", 0x1056, 16, [
      Field<"CITER", 0, 9, ReadWrite, "Current Major Iteration Count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Minor Loop Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD2_DLASTSGA", 0x1058, 32, [
      Field<"DLASTSGA", 0, 32, ReadWrite, "DLASTSGA">,
    ], "TCD Last Destination Address Adjustment/Scatter Gather Address">,
    Register<"TCD2_CSR", 0x105c, 16, [
      Field<"START", 0, 1, ReadWrite, "Channel Start", [
        Enum<"START_0", 0, "The channel is not explicitly started.">,
        Enum<"START_1", 1, "The channel is explicitly started via a software initiated service request.">,
      ]>,
      Field<"INTMAJOR", 1, 1, ReadWrite, "Enable an interrupt when major iteration count completes.", [
        Enum<"INTMAJOR_0", 0, "The end-of-major loop interrupt is disabled.">,
        Enum<"INTMAJOR_1", 1, "The end-of-major loop interrupt is enabled.">,
      ]>,
      Field<"INTHALF", 2, 1, ReadWrite, "Enable an interrupt when major counter is half complete.", [
        Enum<"INTHALF_0", 0, "The half-point interrupt is disabled.">,
        Enum<"INTHALF_1", 1, "The half-point interrupt is enabled.">,
      ]>,
      Field<"DREQ", 3, 1, ReadWrite, "Disable Request", [
        Enum<"DREQ_0", 0, "The channel's ERQ bit is not affected.">,
        Enum<"DREQ_1", 1, "The channel's ERQ bit is cleared when the major loop is complete.">,
      ]>,
      Field<"ESG", 4, 1, ReadWrite, "Enable Scatter/Gather Processing", [
        Enum<"ESG_0", 0, "The current channel's TCD is normal format.">,
        Enum<"ESG_1", 1, "The current channel's TCD specifies a scatter gather format. The DLASTSGA field provides a memory pointer to the next TCD to be loaded into this channel after the major loop completes its execution.">,
      ]>,
      Field<"MAJORELINK", 5, 1, ReadWrite, "Enable channel-to-channel linking on major loop complete", [
        Enum<"MAJORELINK_0", 0, "The channel-to-channel linking is disabled.">,
        Enum<"MAJORELINK_1", 1, "The channel-to-channel linking is enabled.">,
      ]>,
      Field<"ACTIVE", 6, 1, Read, "Channel Active">,
      Field<"DONE", 7, 1, ReadWriteZeroToClear, "Channel Done">,
      Field<"MAJORLINKCH", 8, 5, ReadWrite, "Major Loop Link Channel Number">,
      Field<"BWC", 14, 2, ReadWrite, "Bandwidth Control", [
        Enum<"BWC_0", 0, "No eDMA engine stalls.">,
        Enum<"BWC_2", 2, "eDMA engine stalls for 4 cycles after each R/W.">,
        Enum<"BWC_3", 3, "eDMA engine stalls for 8 cycles after each R/W.">,
      ]>,
    ], "TCD Control and Status">,
    Register<"TCD2_BITER_ELINKNO", 0x105e, 16, [
      Field<"BITER", 0, 15, ReadWrite, "Starting Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD2_BITER_ELINKYES", 0x105e, 16, [
      Field<"BITER", 0, 9, ReadWrite, "Starting major iteration count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD3_SADDR", 0x1060, 32, [
      Field<"SADDR", 0, 32, ReadWrite, "Source Address">,
    ], "TCD Source Address">,
    Register<"TCD3_SOFF", 0x1064, 16, [
      Field<"SOFF", 0, 16, ReadWrite, "Source address signed offset">,
    ], "TCD Signed Source Address Offset">,
    Register<"TCD3_ATTR", 0x1066, 16, [
      Field<"DSIZE", 0, 3, ReadWrite, "Destination data transfer size">,
      Field<"DMOD", 3, 5, ReadWrite, "Destination Address Modulo">,
      Field<"SSIZE", 8, 3, ReadWrite, "Source data transfer size", [
        Enum<"SSIZE_0", 0, "8-bit">,
        Enum<"SSIZE_1", 1, "16-bit">,
        Enum<"SSIZE_2", 2, "32-bit">,
        Enum<"SSIZE_3", 3, "64-bit">,
        Enum<"SSIZE_5", 5, "32-byte burst (4 beats of 64 bits)">,
      ]>,
      Field<"SMOD", 11, 5, ReadWrite, "Source Address Modulo", [
        Enum<"SMOD_0", 0, "Source address modulo feature is disabled">,
        Enum<"SMOD_1", 1, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_2", 2, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_3", 3, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_4", 4, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_5", 5, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_6", 6, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_7", 7, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_8", 8, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_9", 9, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
      ]>,
    ], "TCD Transfer Attributes">,
    Register<"TCD3_NBYTES_MLNO", 0x1068, 32, [
      Field<"NBYTES", 0, 32, ReadWrite, "Minor Byte Transfer Count">,
    ], "TCD Minor Byte Count (Minor Loop Mapping Disabled)">,
    Register<"TCD3_NBYTES_MLOFFNO", 0x1068, 32, [
      Field<"NBYTES", 0, 30, ReadWrite, "Minor Byte Transfer Count">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping Enabled and Offset Disabled)">,
    Register<"TCD3_NBYTES_MLOFFYES", 0x1068, 32, [
      Field<"NBYTES", 0, 10, ReadWrite, "Minor Byte Transfer Count">,
      Field<"MLOFF", 10, 20, ReadWrite, "If SMLOE or DMLOE is set, this field represents a sign-extended offset applied to the source or destination address to form the next-state value after the minor loop completes.">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping and Offset Enabled)">,
    Register<"TCD3_SLAST", 0x106c, 32, [
      Field<"SLAST", 0, 32, ReadWrite, "Last Source Address Adjustment">,
    ], "TCD Last Source Address Adjustment">,
    Register<"TCD3_DADDR", 0x1070, 32, [
      Field<"DADDR", 0, 32, ReadWrite, "Destination Address">,
    ], "TCD Destination Address">,
    Register<"TCD3_DOFF", 0x1074, 16, [
      Field<"DOFF", 0, 16, ReadWrite, "Destination Address Signed Offset">,
    ], "TCD Signed Destination Address Offset">,
    Register<"TCD3_CITER_ELINKNO", 0x1076, 16, [
      Field<"CITER", 0, 15, ReadWrite, "Current Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD3_CITER_ELINKYES", 0x1076, 16, [
      Field<"CITER", 0, 9, ReadWrite, "Current Major Iteration Count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Minor Loop Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD3_DLASTSGA", 0x1078, 32, [
      Field<"DLASTSGA", 0, 32, ReadWrite, "DLASTSGA">,
    ], "TCD Last Destination Address Adjustment/Scatter Gather Address">,
    Register<"TCD3_CSR", 0x107c, 16, [
      Field<"START", 0, 1, ReadWrite, "Channel Start", [
        Enum<"START_0", 0, "The channel is not explicitly started.">,
        Enum<"START_1", 1, "The channel is explicitly started via a software initiated service request.">,
      ]>,
      Field<"INTMAJOR", 1, 1, ReadWrite, "Enable an interrupt when major iteration count completes.", [
        Enum<"INTMAJOR_0", 0, "The end-of-major loop interrupt is disabled.">,
        Enum<"INTMAJOR_1", 1, "The end-of-major loop interrupt is enabled.">,
      ]>,
      Field<"INTHALF", 2, 1, ReadWrite, "Enable an interrupt when major counter is half complete.", [
        Enum<"INTHALF_0", 0, "The half-point interrupt is disabled.">,
        Enum<"INTHALF_1", 1, "The half-point interrupt is enabled.">,
      ]>,
      Field<"DREQ", 3, 1, ReadWrite, "Disable Request", [
        Enum<"DREQ_0", 0, "The channel's ERQ bit is not affected.">,
        Enum<"DREQ_1", 1, "The channel's ERQ bit is cleared when the major loop is complete.">,
      ]>,
      Field<"ESG", 4, 1, ReadWrite, "Enable Scatter/Gather Processing", [
        Enum<"ESG_0", 0, "The current channel's TCD is normal format.">,
        Enum<"ESG_1", 1, "The current channel's TCD specifies a scatter gather format. The DLASTSGA field provides a memory pointer to the next TCD to be loaded into this channel after the major loop completes its execution.">,
      ]>,
      Field<"MAJORELINK", 5, 1, ReadWrite, "Enable channel-to-channel linking on major loop complete", [
        Enum<"MAJORELINK_0", 0, "The channel-to-channel linking is disabled.">,
        Enum<"MAJORELINK_1", 1, "The channel-to-channel linking is enabled.">,
      ]>,
      Field<"ACTIVE", 6, 1, Read, "Channel Active">,
      Field<"DONE", 7, 1, ReadWriteZeroToClear, "Channel Done">,
      Field<"MAJORLINKCH", 8, 5, ReadWrite, "Major Loop Link Channel Number">,
      Field<"BWC", 14, 2, ReadWrite, "Bandwidth Control", [
        Enum<"BWC_0", 0, "No eDMA engine stalls.">,
        Enum<"BWC_2", 2, "eDMA engine stalls for 4 cycles after each R/W.">,
        Enum<"BWC_3", 3, "eDMA engine stalls for 8 cycles after each R/W.">,
      ]>,
    ], "TCD Control and Status">,
    Register<"TCD3_BITER_ELINKNO", 0x107e, 16, [
      Field<"BITER", 0, 15, ReadWrite, "Starting Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD3_BITER_ELINKYES", 0x107e, 16, [
      Field<"BITER", 0, 9, ReadWrite, "Starting major iteration count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD4_SADDR", 0x1080, 32, [
      Field<"SADDR", 0, 32, ReadWrite, "Source Address">,
    ], "TCD Source Address">,
    Register<"TCD4_SOFF", 0x1084, 16, [
      Field<"SOFF", 0, 16, ReadWrite, "Source address signed offset">,
    ], "TCD Signed Source Address Offset">,
    Register<"TCD4_ATTR", 0x1086, 16, [
      Field<"DSIZE", 0, 3, ReadWrite, "Destination data transfer size">,
      Field<"DMOD", 3, 5, ReadWrite, "Destination Address Modulo">,
      Field<"SSIZE", 8, 3, ReadWrite, "Source data transfer size", [
        Enum<"SSIZE_0", 0, "8-bit">,
        Enum<"SSIZE_1", 1, "16-bit">,
        Enum<"SSIZE_2", 2, "32-bit">,
        Enum<"SSIZE_3", 3, "64-bit">,
        Enum<"SSIZE_5", 5, "32-byte burst (4 beats of 64 bits)">,
      ]>,
      Field<"SMOD", 11, 5, ReadWrite, "Source Address Modulo", [
        Enum<"SMOD_0", 0, "Source address modulo feature is disabled">,
        Enum<"SMOD_1", 1, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_2", 2, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_3", 3, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_4", 4, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_5", 5, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_6", 6, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_7", 7, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_8", 8, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_9", 9, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
      ]>,
    ], "TCD Transfer Attributes">,
    Register<"TCD4_NBYTES_MLNO", 0x1088, 32, [
      Field<"NBYTES", 0, 32, ReadWrite, "Minor Byte Transfer Count">,
    ], "TCD Minor Byte Count (Minor Loop Mapping Disabled)">,
    Register<"TCD4_NBYTES_MLOFFNO", 0x1088, 32, [
      Field<"NBYTES", 0, 30, ReadWrite, "Minor Byte Transfer Count">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping Enabled and Offset Disabled)">,
    Register<"TCD4_NBYTES_MLOFFYES", 0x1088, 32, [
      Field<"NBYTES", 0, 10, ReadWrite, "Minor Byte Transfer Count">,
      Field<"MLOFF", 10, 20, ReadWrite, "If SMLOE or DMLOE is set, this field represents a sign-extended offset applied to the source or destination address to form the next-state value after the minor loop completes.">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping and Offset Enabled)">,
    Register<"TCD4_SLAST", 0x108c, 32, [
      Field<"SLAST", 0, 32, ReadWrite, "Last Source Address Adjustment">,
    ], "TCD Last Source Address Adjustment">,
    Register<"TCD4_DADDR", 0x1090, 32, [
      Field<"DADDR", 0, 32, ReadWrite, "Destination Address">,
    ], "TCD Destination Address">,
    Register<"TCD4_DOFF", 0x1094, 16, [
      Field<"DOFF", 0, 16, ReadWrite, "Destination Address Signed Offset">,
    ], "TCD Signed Destination Address Offset">,
    Register<"TCD4_CITER_ELINKNO", 0x1096, 16, [
      Field<"CITER", 0, 15, ReadWrite, "Current Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD4_CITER_ELINKYES", 0x1096, 16, [
      Field<"CITER", 0, 9, ReadWrite, "Current Major Iteration Count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Minor Loop Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD4_DLASTSGA", 0x1098, 32, [
      Field<"DLASTSGA", 0, 32, ReadWrite, "DLASTSGA">,
    ], "TCD Last Destination Address Adjustment/Scatter Gather Address">,
    Register<"TCD4_CSR", 0x109c, 16, [
      Field<"START", 0, 1, ReadWrite, "Channel Start", [
        Enum<"START_0", 0, "The channel is not explicitly started.">,
        Enum<"START_1", 1, "The channel is explicitly started via a software initiated service request.">,
      ]>,
      Field<"INTMAJOR", 1, 1, ReadWrite, "Enable an interrupt when major iteration count completes.", [
        Enum<"INTMAJOR_0", 0, "The end-of-major loop interrupt is disabled.">,
        Enum<"INTMAJOR_1", 1, "The end-of-major loop interrupt is enabled.">,
      ]>,
      Field<"INTHALF", 2, 1, ReadWrite, "Enable an interrupt when major counter is half complete.", [
        Enum<"INTHALF_0", 0, "The half-point interrupt is disabled.">,
        Enum<"INTHALF_1", 1, "The half-point interrupt is enabled.">,
      ]>,
      Field<"DREQ", 3, 1, ReadWrite, "Disable Request", [
        Enum<"DREQ_0", 0, "The channel's ERQ bit is not affected.">,
        Enum<"DREQ_1", 1, "The channel's ERQ bit is cleared when the major loop is complete.">,
      ]>,
      Field<"ESG", 4, 1, ReadWrite, "Enable Scatter/Gather Processing", [
        Enum<"ESG_0", 0, "The current channel's TCD is normal format.">,
        Enum<"ESG_1", 1, "The current channel's TCD specifies a scatter gather format. The DLASTSGA field provides a memory pointer to the next TCD to be loaded into this channel after the major loop completes its execution.">,
      ]>,
      Field<"MAJORELINK", 5, 1, ReadWrite, "Enable channel-to-channel linking on major loop complete", [
        Enum<"MAJORELINK_0", 0, "The channel-to-channel linking is disabled.">,
        Enum<"MAJORELINK_1", 1, "The channel-to-channel linking is enabled.">,
      ]>,
      Field<"ACTIVE", 6, 1, Read, "Channel Active">,
      Field<"DONE", 7, 1, ReadWriteZeroToClear, "Channel Done">,
      Field<"MAJORLINKCH", 8, 5, ReadWrite, "Major Loop Link Channel Number">,
      Field<"BWC", 14, 2, ReadWrite, "Bandwidth Control", [
        Enum<"BWC_0", 0, "No eDMA engine stalls.">,
        Enum<"BWC_2", 2, "eDMA engine stalls for 4 cycles after each R/W.">,
        Enum<"BWC_3", 3, "eDMA engine stalls for 8 cycles after each R/W.">,
      ]>,
    ], "TCD Control and Status">,
    Register<"TCD4_BITER_ELINKNO", 0x109e, 16, [
      Field<"BITER", 0, 15, ReadWrite, "Starting Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD4_BITER_ELINKYES", 0x109e, 16, [
      Field<"BITER", 0, 9, ReadWrite, "Starting major iteration count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD5_SADDR", 0x10a0, 32, [
      Field<"SADDR", 0, 32, ReadWrite, "Source Address">,
    ], "TCD Source Address">,
    Register<"TCD5_SOFF", 0x10a4, 16, [
      Field<"SOFF", 0, 16, ReadWrite, "Source address signed offset">,
    ], "TCD Signed Source Address Offset">,
    Register<"TCD5_ATTR", 0x10a6, 16, [
      Field<"DSIZE", 0, 3, ReadWrite, "Destination data transfer size">,
      Field<"DMOD", 3, 5, ReadWrite, "Destination Address Modulo">,
      Field<"SSIZE", 8, 3, ReadWrite, "Source data transfer size", [
        Enum<"SSIZE_0", 0, "8-bit">,
        Enum<"SSIZE_1", 1, "16-bit">,
        Enum<"SSIZE_2", 2, "32-bit">,
        Enum<"SSIZE_3", 3, "64-bit">,
        Enum<"SSIZE_5", 5, "32-byte burst (4 beats of 64 bits)">,
      ]>,
      Field<"SMOD", 11, 5, ReadWrite, "Source Address Modulo", [
        Enum<"SMOD_0", 0, "Source address modulo feature is disabled">,
        Enum<"SMOD_1", 1, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_2", 2, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_3", 3, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_4", 4, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_5", 5, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_6", 6, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_7", 7, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_8", 8, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_9", 9, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
      ]>,
    ], "TCD Transfer Attributes">,
    Register<"TCD5_NBYTES_MLNO", 0x10a8, 32, [
      Field<"NBYTES", 0, 32, ReadWrite, "Minor Byte Transfer Count">,
    ], "TCD Minor Byte Count (Minor Loop Mapping Disabled)">,
    Register<"TCD5_NBYTES_MLOFFNO", 0x10a8, 32, [
      Field<"NBYTES", 0, 30, ReadWrite, "Minor Byte Transfer Count">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping Enabled and Offset Disabled)">,
    Register<"TCD5_NBYTES_MLOFFYES", 0x10a8, 32, [
      Field<"NBYTES", 0, 10, ReadWrite, "Minor Byte Transfer Count">,
      Field<"MLOFF", 10, 20, ReadWrite, "If SMLOE or DMLOE is set, this field represents a sign-extended offset applied to the source or destination address to form the next-state value after the minor loop completes.">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping and Offset Enabled)">,
    Register<"TCD5_SLAST", 0x10ac, 32, [
      Field<"SLAST", 0, 32, ReadWrite, "Last Source Address Adjustment">,
    ], "TCD Last Source Address Adjustment">,
    Register<"TCD5_DADDR", 0x10b0, 32, [
      Field<"DADDR", 0, 32, ReadWrite, "Destination Address">,
    ], "TCD Destination Address">,
    Register<"TCD5_DOFF", 0x10b4, 16, [
      Field<"DOFF", 0, 16, ReadWrite, "Destination Address Signed Offset">,
    ], "TCD Signed Destination Address Offset">,
    Register<"TCD5_CITER_ELINKNO", 0x10b6, 16, [
      Field<"CITER", 0, 15, ReadWrite, "Current Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD5_CITER_ELINKYES", 0x10b6, 16, [
      Field<"CITER", 0, 9, ReadWrite, "Current Major Iteration Count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Minor Loop Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD5_DLASTSGA", 0x10b8, 32, [
      Field<"DLASTSGA", 0, 32, ReadWrite, "DLASTSGA">,
    ], "TCD Last Destination Address Adjustment/Scatter Gather Address">,
    Register<"TCD5_CSR", 0x10bc, 16, [
      Field<"START", 0, 1, ReadWrite, "Channel Start", [
        Enum<"START_0", 0, "The channel is not explicitly started.">,
        Enum<"START_1", 1, "The channel is explicitly started via a software initiated service request.">,
      ]>,
      Field<"INTMAJOR", 1, 1, ReadWrite, "Enable an interrupt when major iteration count completes.", [
        Enum<"INTMAJOR_0", 0, "The end-of-major loop interrupt is disabled.">,
        Enum<"INTMAJOR_1", 1, "The end-of-major loop interrupt is enabled.">,
      ]>,
      Field<"INTHALF", 2, 1, ReadWrite, "Enable an interrupt when major counter is half complete.", [
        Enum<"INTHALF_0", 0, "The half-point interrupt is disabled.">,
        Enum<"INTHALF_1", 1, "The half-point interrupt is enabled.">,
      ]>,
      Field<"DREQ", 3, 1, ReadWrite, "Disable Request", [
        Enum<"DREQ_0", 0, "The channel's ERQ bit is not affected.">,
        Enum<"DREQ_1", 1, "The channel's ERQ bit is cleared when the major loop is complete.">,
      ]>,
      Field<"ESG", 4, 1, ReadWrite, "Enable Scatter/Gather Processing", [
        Enum<"ESG_0", 0, "The current channel's TCD is normal format.">,
        Enum<"ESG_1", 1, "The current channel's TCD specifies a scatter gather format. The DLASTSGA field provides a memory pointer to the next TCD to be loaded into this channel after the major loop completes its execution.">,
      ]>,
      Field<"MAJORELINK", 5, 1, ReadWrite, "Enable channel-to-channel linking on major loop complete", [
        Enum<"MAJORELINK_0", 0, "The channel-to-channel linking is disabled.">,
        Enum<"MAJORELINK_1", 1, "The channel-to-channel linking is enabled.">,
      ]>,
      Field<"ACTIVE", 6, 1, Read, "Channel Active">,
      Field<"DONE", 7, 1, ReadWriteZeroToClear, "Channel Done">,
      Field<"MAJORLINKCH", 8, 5, ReadWrite, "Major Loop Link Channel Number">,
      Field<"BWC", 14, 2, ReadWrite, "Bandwidth Control", [
        Enum<"BWC_0", 0, "No eDMA engine stalls.">,
        Enum<"BWC_2", 2, "eDMA engine stalls for 4 cycles after each R/W.">,
        Enum<"BWC_3", 3, "eDMA engine stalls for 8 cycles after each R/W.">,
      ]>,
    ], "TCD Control and Status">,
    Register<"TCD5_BITER_ELINKNO", 0x10be, 16, [
      Field<"BITER", 0, 15, ReadWrite, "Starting Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD5_BITER_ELINKYES", 0x10be, 16, [
      Field<"BITER", 0, 9, ReadWrite, "Starting major iteration count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD6_SADDR", 0x10c0, 32, [
      Field<"SADDR", 0, 32, ReadWrite, "Source Address">,
    ], "TCD Source Address">,
    Register<"TCD6_SOFF", 0x10c4, 16, [
      Field<"SOFF", 0, 16, ReadWrite, "Source address signed offset">,
    ], "TCD Signed Source Address Offset">,
    Register<"TCD6_ATTR", 0x10c6, 16, [
      Field<"DSIZE", 0, 3, ReadWrite, "Destination data transfer size">,
      Field<"DMOD", 3, 5, ReadWrite, "Destination Address Modulo">,
      Field<"SSIZE", 8, 3, ReadWrite, "Source data transfer size", [
        Enum<"SSIZE_0", 0, "8-bit">,
        Enum<"SSIZE_1", 1, "16-bit">,
        Enum<"SSIZE_2", 2, "32-bit">,
        Enum<"SSIZE_3", 3, "64-bit">,
        Enum<"SSIZE_5", 5, "32-byte burst (4 beats of 64 bits)">,
      ]>,
      Field<"SMOD", 11, 5, ReadWrite, "Source Address Modulo", [
        Enum<"SMOD_0", 0, "Source address modulo feature is disabled">,
        Enum<"SMOD_1", 1, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_2", 2, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_3", 3, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_4", 4, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_5", 5, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_6", 6, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_7", 7, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_8", 8, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_9", 9, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
      ]>,
    ], "TCD Transfer Attributes">,
    Register<"TCD6_NBYTES_MLNO", 0x10c8, 32, [
      Field<"NBYTES", 0, 32, ReadWrite, "Minor Byte Transfer Count">,
    ], "TCD Minor Byte Count (Minor Loop Mapping Disabled)">,
    Register<"TCD6_NBYTES_MLOFFNO", 0x10c8, 32, [
      Field<"NBYTES", 0, 30, ReadWrite, "Minor Byte Transfer Count">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping Enabled and Offset Disabled)">,
    Register<"TCD6_NBYTES_MLOFFYES", 0x10c8, 32, [
      Field<"NBYTES", 0, 10, ReadWrite, "Minor Byte Transfer Count">,
      Field<"MLOFF", 10, 20, ReadWrite, "If SMLOE or DMLOE is set, this field represents a sign-extended offset applied to the source or destination address to form the next-state value after the minor loop completes.">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping and Offset Enabled)">,
    Register<"TCD6_SLAST", 0x10cc, 32, [
      Field<"SLAST", 0, 32, ReadWrite, "Last Source Address Adjustment">,
    ], "TCD Last Source Address Adjustment">,
    Register<"TCD6_DADDR", 0x10d0, 32, [
      Field<"DADDR", 0, 32, ReadWrite, "Destination Address">,
    ], "TCD Destination Address">,
    Register<"TCD6_DOFF", 0x10d4, 16, [
      Field<"DOFF", 0, 16, ReadWrite, "Destination Address Signed Offset">,
    ], "TCD Signed Destination Address Offset">,
    Register<"TCD6_CITER_ELINKNO", 0x10d6, 16, [
      Field<"CITER", 0, 15, ReadWrite, "Current Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD6_CITER_ELINKYES", 0x10d6, 16, [
      Field<"CITER", 0, 9, ReadWrite, "Current Major Iteration Count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Minor Loop Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD6_DLASTSGA", 0x10d8, 32, [
      Field<"DLASTSGA", 0, 32, ReadWrite, "DLASTSGA">,
    ], "TCD Last Destination Address Adjustment/Scatter Gather Address">,
    Register<"TCD6_CSR", 0x10dc, 16, [
      Field<"START", 0, 1, ReadWrite, "Channel Start", [
        Enum<"START_0", 0, "The channel is not explicitly started.">,
        Enum<"START_1", 1, "The channel is explicitly started via a software initiated service request.">,
      ]>,
      Field<"INTMAJOR", 1, 1, ReadWrite, "Enable an interrupt when major iteration count completes.", [
        Enum<"INTMAJOR_0", 0, "The end-of-major loop interrupt is disabled.">,
        Enum<"INTMAJOR_1", 1, "The end-of-major loop interrupt is enabled.">,
      ]>,
      Field<"INTHALF", 2, 1, ReadWrite, "Enable an interrupt when major counter is half complete.", [
        Enum<"INTHALF_0", 0, "The half-point interrupt is disabled.">,
        Enum<"INTHALF_1", 1, "The half-point interrupt is enabled.">,
      ]>,
      Field<"DREQ", 3, 1, ReadWrite, "Disable Request", [
        Enum<"DREQ_0", 0, "The channel's ERQ bit is not affected.">,
        Enum<"DREQ_1", 1, "The channel's ERQ bit is cleared when the major loop is complete.">,
      ]>,
      Field<"ESG", 4, 1, ReadWrite, "Enable Scatter/Gather Processing", [
        Enum<"ESG_0", 0, "The current channel's TCD is normal format.">,
        Enum<"ESG_1", 1, "The current channel's TCD specifies a scatter gather format. The DLASTSGA field provides a memory pointer to the next TCD to be loaded into this channel after the major loop completes its execution.">,
      ]>,
      Field<"MAJORELINK", 5, 1, ReadWrite, "Enable channel-to-channel linking on major loop complete", [
        Enum<"MAJORELINK_0", 0, "The channel-to-channel linking is disabled.">,
        Enum<"MAJORELINK_1", 1, "The channel-to-channel linking is enabled.">,
      ]>,
      Field<"ACTIVE", 6, 1, Read, "Channel Active">,
      Field<"DONE", 7, 1, ReadWriteZeroToClear, "Channel Done">,
      Field<"MAJORLINKCH", 8, 5, ReadWrite, "Major Loop Link Channel Number">,
      Field<"BWC", 14, 2, ReadWrite, "Bandwidth Control", [
        Enum<"BWC_0", 0, "No eDMA engine stalls.">,
        Enum<"BWC_2", 2, "eDMA engine stalls for 4 cycles after each R/W.">,
        Enum<"BWC_3", 3, "eDMA engine stalls for 8 cycles after each R/W.">,
      ]>,
    ], "TCD Control and Status">,
    Register<"TCD6_BITER_ELINKNO", 0x10de, 16, [
      Field<"BITER", 0, 15, ReadWrite, "Starting Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD6_BITER_ELINKYES", 0x10de, 16, [
      Field<"BITER", 0, 9, ReadWrite, "Starting major iteration count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD7_SADDR", 0x10e0, 32, [
      Field<"SADDR", 0, 32, ReadWrite, "Source Address">,
    ], "TCD Source Address">,
    Register<"TCD7_SOFF", 0x10e4, 16, [
      Field<"SOFF", 0, 16, ReadWrite, "Source address signed offset">,
    ], "TCD Signed Source Address Offset">,
    Register<"TCD7_ATTR", 0x10e6, 16, [
      Field<"DSIZE", 0, 3, ReadWrite, "Destination data transfer size">,
      Field<"DMOD", 3, 5, ReadWrite, "Destination Address Modulo">,
      Field<"SSIZE", 8, 3, ReadWrite, "Source data transfer size", [
        Enum<"SSIZE_0", 0, "8-bit">,
        Enum<"SSIZE_1", 1, "16-bit">,
        Enum<"SSIZE_2", 2, "32-bit">,
        Enum<"SSIZE_3", 3, "64-bit">,
        Enum<"SSIZE_5", 5, "32-byte burst (4 beats of 64 bits)">,
      ]>,
      Field<"SMOD", 11, 5, ReadWrite, "Source Address Modulo", [
        Enum<"SMOD_0", 0, "Source address modulo feature is disabled">,
        Enum<"SMOD_1", 1, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_2", 2, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_3", 3, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_4", 4, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_5", 5, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_6", 6, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_7", 7, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_8", 8, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_9", 9, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
      ]>,
    ], "TCD Transfer Attributes">,
    Register<"TCD7_NBYTES_MLNO", 0x10e8, 32, [
      Field<"NBYTES", 0, 32, ReadWrite, "Minor Byte Transfer Count">,
    ], "TCD Minor Byte Count (Minor Loop Mapping Disabled)">,
    Register<"TCD7_NBYTES_MLOFFNO", 0x10e8, 32, [
      Field<"NBYTES", 0, 30, ReadWrite, "Minor Byte Transfer Count">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping Enabled and Offset Disabled)">,
    Register<"TCD7_NBYTES_MLOFFYES", 0x10e8, 32, [
      Field<"NBYTES", 0, 10, ReadWrite, "Minor Byte Transfer Count">,
      Field<"MLOFF", 10, 20, ReadWrite, "If SMLOE or DMLOE is set, this field represents a sign-extended offset applied to the source or destination address to form the next-state value after the minor loop completes.">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping and Offset Enabled)">,
    Register<"TCD7_SLAST", 0x10ec, 32, [
      Field<"SLAST", 0, 32, ReadWrite, "Last Source Address Adjustment">,
    ], "TCD Last Source Address Adjustment">,
    Register<"TCD7_DADDR", 0x10f0, 32, [
      Field<"DADDR", 0, 32, ReadWrite, "Destination Address">,
    ], "TCD Destination Address">,
    Register<"TCD7_DOFF", 0x10f4, 16, [
      Field<"DOFF", 0, 16, ReadWrite, "Destination Address Signed Offset">,
    ], "TCD Signed Destination Address Offset">,
    Register<"TCD7_CITER_ELINKNO", 0x10f6, 16, [
      Field<"CITER", 0, 15, ReadWrite, "Current Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD7_CITER_ELINKYES", 0x10f6, 16, [
      Field<"CITER", 0, 9, ReadWrite, "Current Major Iteration Count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Minor Loop Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD7_DLASTSGA", 0x10f8, 32, [
      Field<"DLASTSGA", 0, 32, ReadWrite, "DLASTSGA">,
    ], "TCD Last Destination Address Adjustment/Scatter Gather Address">,
    Register<"TCD7_CSR", 0x10fc, 16, [
      Field<"START", 0, 1, ReadWrite, "Channel Start", [
        Enum<"START_0", 0, "The channel is not explicitly started.">,
        Enum<"START_1", 1, "The channel is explicitly started via a software initiated service request.">,
      ]>,
      Field<"INTMAJOR", 1, 1, ReadWrite, "Enable an interrupt when major iteration count completes.", [
        Enum<"INTMAJOR_0", 0, "The end-of-major loop interrupt is disabled.">,
        Enum<"INTMAJOR_1", 1, "The end-of-major loop interrupt is enabled.">,
      ]>,
      Field<"INTHALF", 2, 1, ReadWrite, "Enable an interrupt when major counter is half complete.", [
        Enum<"INTHALF_0", 0, "The half-point interrupt is disabled.">,
        Enum<"INTHALF_1", 1, "The half-point interrupt is enabled.">,
      ]>,
      Field<"DREQ", 3, 1, ReadWrite, "Disable Request", [
        Enum<"DREQ_0", 0, "The channel's ERQ bit is not affected.">,
        Enum<"DREQ_1", 1, "The channel's ERQ bit is cleared when the major loop is complete.">,
      ]>,
      Field<"ESG", 4, 1, ReadWrite, "Enable Scatter/Gather Processing", [
        Enum<"ESG_0", 0, "The current channel's TCD is normal format.">,
        Enum<"ESG_1", 1, "The current channel's TCD specifies a scatter gather format. The DLASTSGA field provides a memory pointer to the next TCD to be loaded into this channel after the major loop completes its execution.">,
      ]>,
      Field<"MAJORELINK", 5, 1, ReadWrite, "Enable channel-to-channel linking on major loop complete", [
        Enum<"MAJORELINK_0", 0, "The channel-to-channel linking is disabled.">,
        Enum<"MAJORELINK_1", 1, "The channel-to-channel linking is enabled.">,
      ]>,
      Field<"ACTIVE", 6, 1, Read, "Channel Active">,
      Field<"DONE", 7, 1, ReadWriteZeroToClear, "Channel Done">,
      Field<"MAJORLINKCH", 8, 5, ReadWrite, "Major Loop Link Channel Number">,
      Field<"BWC", 14, 2, ReadWrite, "Bandwidth Control", [
        Enum<"BWC_0", 0, "No eDMA engine stalls.">,
        Enum<"BWC_2", 2, "eDMA engine stalls for 4 cycles after each R/W.">,
        Enum<"BWC_3", 3, "eDMA engine stalls for 8 cycles after each R/W.">,
      ]>,
    ], "TCD Control and Status">,
    Register<"TCD7_BITER_ELINKNO", 0x10fe, 16, [
      Field<"BITER", 0, 15, ReadWrite, "Starting Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD7_BITER_ELINKYES", 0x10fe, 16, [
      Field<"BITER", 0, 9, ReadWrite, "Starting major iteration count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD8_SADDR", 0x1100, 32, [
      Field<"SADDR", 0, 32, ReadWrite, "Source Address">,
    ], "TCD Source Address">,
    Register<"TCD8_SOFF", 0x1104, 16, [
      Field<"SOFF", 0, 16, ReadWrite, "Source address signed offset">,
    ], "TCD Signed Source Address Offset">,
    Register<"TCD8_ATTR", 0x1106, 16, [
      Field<"DSIZE", 0, 3, ReadWrite, "Destination data transfer size">,
      Field<"DMOD", 3, 5, ReadWrite, "Destination Address Modulo">,
      Field<"SSIZE", 8, 3, ReadWrite, "Source data transfer size", [
        Enum<"SSIZE_0", 0, "8-bit">,
        Enum<"SSIZE_1", 1, "16-bit">,
        Enum<"SSIZE_2", 2, "32-bit">,
        Enum<"SSIZE_3", 3, "64-bit">,
        Enum<"SSIZE_5", 5, "32-byte burst (4 beats of 64 bits)">,
      ]>,
      Field<"SMOD", 11, 5, ReadWrite, "Source Address Modulo", [
        Enum<"SMOD_0", 0, "Source address modulo feature is disabled">,
        Enum<"SMOD_1", 1, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_2", 2, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_3", 3, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_4", 4, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_5", 5, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_6", 6, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_7", 7, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_8", 8, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_9", 9, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
      ]>,
    ], "TCD Transfer Attributes">,
    Register<"TCD8_NBYTES_MLNO", 0x1108, 32, [
      Field<"NBYTES", 0, 32, ReadWrite, "Minor Byte Transfer Count">,
    ], "TCD Minor Byte Count (Minor Loop Mapping Disabled)">,
    Register<"TCD8_NBYTES_MLOFFNO", 0x1108, 32, [
      Field<"NBYTES", 0, 30, ReadWrite, "Minor Byte Transfer Count">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping Enabled and Offset Disabled)">,
    Register<"TCD8_NBYTES_MLOFFYES", 0x1108, 32, [
      Field<"NBYTES", 0, 10, ReadWrite, "Minor Byte Transfer Count">,
      Field<"MLOFF", 10, 20, ReadWrite, "If SMLOE or DMLOE is set, this field represents a sign-extended offset applied to the source or destination address to form the next-state value after the minor loop completes.">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping and Offset Enabled)">,
    Register<"TCD8_SLAST", 0x110c, 32, [
      Field<"SLAST", 0, 32, ReadWrite, "Last Source Address Adjustment">,
    ], "TCD Last Source Address Adjustment">,
    Register<"TCD8_DADDR", 0x1110, 32, [
      Field<"DADDR", 0, 32, ReadWrite, "Destination Address">,
    ], "TCD Destination Address">,
    Register<"TCD8_DOFF", 0x1114, 16, [
      Field<"DOFF", 0, 16, ReadWrite, "Destination Address Signed Offset">,
    ], "TCD Signed Destination Address Offset">,
    Register<"TCD8_CITER_ELINKNO", 0x1116, 16, [
      Field<"CITER", 0, 15, ReadWrite, "Current Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD8_CITER_ELINKYES", 0x1116, 16, [
      Field<"CITER", 0, 9, ReadWrite, "Current Major Iteration Count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Minor Loop Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD8_DLASTSGA", 0x1118, 32, [
      Field<"DLASTSGA", 0, 32, ReadWrite, "DLASTSGA">,
    ], "TCD Last Destination Address Adjustment/Scatter Gather Address">,
    Register<"TCD8_CSR", 0x111c, 16, [
      Field<"START", 0, 1, ReadWrite, "Channel Start", [
        Enum<"START_0", 0, "The channel is not explicitly started.">,
        Enum<"START_1", 1, "The channel is explicitly started via a software initiated service request.">,
      ]>,
      Field<"INTMAJOR", 1, 1, ReadWrite, "Enable an interrupt when major iteration count completes.", [
        Enum<"INTMAJOR_0", 0, "The end-of-major loop interrupt is disabled.">,
        Enum<"INTMAJOR_1", 1, "The end-of-major loop interrupt is enabled.">,
      ]>,
      Field<"INTHALF", 2, 1, ReadWrite, "Enable an interrupt when major counter is half complete.", [
        Enum<"INTHALF_0", 0, "The half-point interrupt is disabled.">,
        Enum<"INTHALF_1", 1, "The half-point interrupt is enabled.">,
      ]>,
      Field<"DREQ", 3, 1, ReadWrite, "Disable Request", [
        Enum<"DREQ_0", 0, "The channel's ERQ bit is not affected.">,
        Enum<"DREQ_1", 1, "The channel's ERQ bit is cleared when the major loop is complete.">,
      ]>,
      Field<"ESG", 4, 1, ReadWrite, "Enable Scatter/Gather Processing", [
        Enum<"ESG_0", 0, "The current channel's TCD is normal format.">,
        Enum<"ESG_1", 1, "The current channel's TCD specifies a scatter gather format. The DLASTSGA field provides a memory pointer to the next TCD to be loaded into this channel after the major loop completes its execution.">,
      ]>,
      Field<"MAJORELINK", 5, 1, ReadWrite, "Enable channel-to-channel linking on major loop complete", [
        Enum<"MAJORELINK_0", 0, "The channel-to-channel linking is disabled.">,
        Enum<"MAJORELINK_1", 1, "The channel-to-channel linking is enabled.">,
      ]>,
      Field<"ACTIVE", 6, 1, Read, "Channel Active">,
      Field<"DONE", 7, 1, ReadWriteZeroToClear, "Channel Done">,
      Field<"MAJORLINKCH", 8, 5, ReadWrite, "Major Loop Link Channel Number">,
      Field<"BWC", 14, 2, ReadWrite, "Bandwidth Control", [
        Enum<"BWC_0", 0, "No eDMA engine stalls.">,
        Enum<"BWC_2", 2, "eDMA engine stalls for 4 cycles after each R/W.">,
        Enum<"BWC_3", 3, "eDMA engine stalls for 8 cycles after each R/W.">,
      ]>,
    ], "TCD Control and Status">,
    Register<"TCD8_BITER_ELINKNO", 0x111e, 16, [
      Field<"BITER", 0, 15, ReadWrite, "Starting Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD8_BITER_ELINKYES", 0x111e, 16, [
      Field<"BITER", 0, 9, ReadWrite, "Starting major iteration count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD9_SADDR", 0x1120, 32, [
      Field<"SADDR", 0, 32, ReadWrite, "Source Address">,
    ], "TCD Source Address">,
    Register<"TCD9_SOFF", 0x1124, 16, [
      Field<"SOFF", 0, 16, ReadWrite, "Source address signed offset">,
    ], "TCD Signed Source Address Offset">,
    Register<"TCD9_ATTR", 0x1126, 16, [
      Field<"DSIZE", 0, 3, ReadWrite, "Destination data transfer size">,
      Field<"DMOD", 3, 5, ReadWrite, "Destination Address Modulo">,
      Field<"SSIZE", 8, 3, ReadWrite, "Source data transfer size", [
        Enum<"SSIZE_0", 0, "8-bit">,
        Enum<"SSIZE_1", 1, "16-bit">,
        Enum<"SSIZE_2", 2, "32-bit">,
        Enum<"SSIZE_3", 3, "64-bit">,
        Enum<"SSIZE_5", 5, "32-byte burst (4 beats of 64 bits)">,
      ]>,
      Field<"SMOD", 11, 5, ReadWrite, "Source Address Modulo", [
        Enum<"SMOD_0", 0, "Source address modulo feature is disabled">,
        Enum<"SMOD_1", 1, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_2", 2, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_3", 3, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_4", 4, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_5", 5, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_6", 6, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_7", 7, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_8", 8, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_9", 9, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
      ]>,
    ], "TCD Transfer Attributes">,
    Register<"TCD9_NBYTES_MLNO", 0x1128, 32, [
      Field<"NBYTES", 0, 32, ReadWrite, "Minor Byte Transfer Count">,
    ], "TCD Minor Byte Count (Minor Loop Mapping Disabled)">,
    Register<"TCD9_NBYTES_MLOFFNO", 0x1128, 32, [
      Field<"NBYTES", 0, 30, ReadWrite, "Minor Byte Transfer Count">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping Enabled and Offset Disabled)">,
    Register<"TCD9_NBYTES_MLOFFYES", 0x1128, 32, [
      Field<"NBYTES", 0, 10, ReadWrite, "Minor Byte Transfer Count">,
      Field<"MLOFF", 10, 20, ReadWrite, "If SMLOE or DMLOE is set, this field represents a sign-extended offset applied to the source or destination address to form the next-state value after the minor loop completes.">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping and Offset Enabled)">,
    Register<"TCD9_SLAST", 0x112c, 32, [
      Field<"SLAST", 0, 32, ReadWrite, "Last Source Address Adjustment">,
    ], "TCD Last Source Address Adjustment">,
    Register<"TCD9_DADDR", 0x1130, 32, [
      Field<"DADDR", 0, 32, ReadWrite, "Destination Address">,
    ], "TCD Destination Address">,
    Register<"TCD9_DOFF", 0x1134, 16, [
      Field<"DOFF", 0, 16, ReadWrite, "Destination Address Signed Offset">,
    ], "TCD Signed Destination Address Offset">,
    Register<"TCD9_CITER_ELINKNO", 0x1136, 16, [
      Field<"CITER", 0, 15, ReadWrite, "Current Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD9_CITER_ELINKYES", 0x1136, 16, [
      Field<"CITER", 0, 9, ReadWrite, "Current Major Iteration Count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Minor Loop Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD9_DLASTSGA", 0x1138, 32, [
      Field<"DLASTSGA", 0, 32, ReadWrite, "DLASTSGA">,
    ], "TCD Last Destination Address Adjustment/Scatter Gather Address">,
    Register<"TCD9_CSR", 0x113c, 16, [
      Field<"START", 0, 1, ReadWrite, "Channel Start", [
        Enum<"START_0", 0, "The channel is not explicitly started.">,
        Enum<"START_1", 1, "The channel is explicitly started via a software initiated service request.">,
      ]>,
      Field<"INTMAJOR", 1, 1, ReadWrite, "Enable an interrupt when major iteration count completes.", [
        Enum<"INTMAJOR_0", 0, "The end-of-major loop interrupt is disabled.">,
        Enum<"INTMAJOR_1", 1, "The end-of-major loop interrupt is enabled.">,
      ]>,
      Field<"INTHALF", 2, 1, ReadWrite, "Enable an interrupt when major counter is half complete.", [
        Enum<"INTHALF_0", 0, "The half-point interrupt is disabled.">,
        Enum<"INTHALF_1", 1, "The half-point interrupt is enabled.">,
      ]>,
      Field<"DREQ", 3, 1, ReadWrite, "Disable Request", [
        Enum<"DREQ_0", 0, "The channel's ERQ bit is not affected.">,
        Enum<"DREQ_1", 1, "The channel's ERQ bit is cleared when the major loop is complete.">,
      ]>,
      Field<"ESG", 4, 1, ReadWrite, "Enable Scatter/Gather Processing", [
        Enum<"ESG_0", 0, "The current channel's TCD is normal format.">,
        Enum<"ESG_1", 1, "The current channel's TCD specifies a scatter gather format. The DLASTSGA field provides a memory pointer to the next TCD to be loaded into this channel after the major loop completes its execution.">,
      ]>,
      Field<"MAJORELINK", 5, 1, ReadWrite, "Enable channel-to-channel linking on major loop complete", [
        Enum<"MAJORELINK_0", 0, "The channel-to-channel linking is disabled.">,
        Enum<"MAJORELINK_1", 1, "The channel-to-channel linking is enabled.">,
      ]>,
      Field<"ACTIVE", 6, 1, Read, "Channel Active">,
      Field<"DONE", 7, 1, ReadWriteZeroToClear, "Channel Done">,
      Field<"MAJORLINKCH", 8, 5, ReadWrite, "Major Loop Link Channel Number">,
      Field<"BWC", 14, 2, ReadWrite, "Bandwidth Control", [
        Enum<"BWC_0", 0, "No eDMA engine stalls.">,
        Enum<"BWC_2", 2, "eDMA engine stalls for 4 cycles after each R/W.">,
        Enum<"BWC_3", 3, "eDMA engine stalls for 8 cycles after each R/W.">,
      ]>,
    ], "TCD Control and Status">,
    Register<"TCD9_BITER_ELINKNO", 0x113e, 16, [
      Field<"BITER", 0, 15, ReadWrite, "Starting Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD9_BITER_ELINKYES", 0x113e, 16, [
      Field<"BITER", 0, 9, ReadWrite, "Starting major iteration count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD10_SADDR", 0x1140, 32, [
      Field<"SADDR", 0, 32, ReadWrite, "Source Address">,
    ], "TCD Source Address">,
    Register<"TCD10_SOFF", 0x1144, 16, [
      Field<"SOFF", 0, 16, ReadWrite, "Source address signed offset">,
    ], "TCD Signed Source Address Offset">,
    Register<"TCD10_ATTR", 0x1146, 16, [
      Field<"DSIZE", 0, 3, ReadWrite, "Destination data transfer size">,
      Field<"DMOD", 3, 5, ReadWrite, "Destination Address Modulo">,
      Field<"SSIZE", 8, 3, ReadWrite, "Source data transfer size", [
        Enum<"SSIZE_0", 0, "8-bit">,
        Enum<"SSIZE_1", 1, "16-bit">,
        Enum<"SSIZE_2", 2, "32-bit">,
        Enum<"SSIZE_3", 3, "64-bit">,
        Enum<"SSIZE_5", 5, "32-byte burst (4 beats of 64 bits)">,
      ]>,
      Field<"SMOD", 11, 5, ReadWrite, "Source Address Modulo", [
        Enum<"SMOD_0", 0, "Source address modulo feature is disabled">,
        Enum<"SMOD_1", 1, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_2", 2, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_3", 3, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_4", 4, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_5", 5, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_6", 6, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_7", 7, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_8", 8, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_9", 9, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
      ]>,
    ], "TCD Transfer Attributes">,
    Register<"TCD10_NBYTES_MLNO", 0x1148, 32, [
      Field<"NBYTES", 0, 32, ReadWrite, "Minor Byte Transfer Count">,
    ], "TCD Minor Byte Count (Minor Loop Mapping Disabled)">,
    Register<"TCD10_NBYTES_MLOFFNO", 0x1148, 32, [
      Field<"NBYTES", 0, 30, ReadWrite, "Minor Byte Transfer Count">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping Enabled and Offset Disabled)">,
    Register<"TCD10_NBYTES_MLOFFYES", 0x1148, 32, [
      Field<"NBYTES", 0, 10, ReadWrite, "Minor Byte Transfer Count">,
      Field<"MLOFF", 10, 20, ReadWrite, "If SMLOE or DMLOE is set, this field represents a sign-extended offset applied to the source or destination address to form the next-state value after the minor loop completes.">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping and Offset Enabled)">,
    Register<"TCD10_SLAST", 0x114c, 32, [
      Field<"SLAST", 0, 32, ReadWrite, "Last Source Address Adjustment">,
    ], "TCD Last Source Address Adjustment">,
    Register<"TCD10_DADDR", 0x1150, 32, [
      Field<"DADDR", 0, 32, ReadWrite, "Destination Address">,
    ], "TCD Destination Address">,
    Register<"TCD10_DOFF", 0x1154, 16, [
      Field<"DOFF", 0, 16, ReadWrite, "Destination Address Signed Offset">,
    ], "TCD Signed Destination Address Offset">,
    Register<"TCD10_CITER_ELINKNO", 0x1156, 16, [
      Field<"CITER", 0, 15, ReadWrite, "Current Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD10_CITER_ELINKYES", 0x1156, 16, [
      Field<"CITER", 0, 9, ReadWrite, "Current Major Iteration Count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Minor Loop Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD10_DLASTSGA", 0x1158, 32, [
      Field<"DLASTSGA", 0, 32, ReadWrite, "DLASTSGA">,
    ], "TCD Last Destination Address Adjustment/Scatter Gather Address">,
    Register<"TCD10_CSR", 0x115c, 16, [
      Field<"START", 0, 1, ReadWrite, "Channel Start", [
        Enum<"START_0", 0, "The channel is not explicitly started.">,
        Enum<"START_1", 1, "The channel is explicitly started via a software initiated service request.">,
      ]>,
      Field<"INTMAJOR", 1, 1, ReadWrite, "Enable an interrupt when major iteration count completes.", [
        Enum<"INTMAJOR_0", 0, "The end-of-major loop interrupt is disabled.">,
        Enum<"INTMAJOR_1", 1, "The end-of-major loop interrupt is enabled.">,
      ]>,
      Field<"INTHALF", 2, 1, ReadWrite, "Enable an interrupt when major counter is half complete.", [
        Enum<"INTHALF_0", 0, "The half-point interrupt is disabled.">,
        Enum<"INTHALF_1", 1, "The half-point interrupt is enabled.">,
      ]>,
      Field<"DREQ", 3, 1, ReadWrite, "Disable Request", [
        Enum<"DREQ_0", 0, "The channel's ERQ bit is not affected.">,
        Enum<"DREQ_1", 1, "The channel's ERQ bit is cleared when the major loop is complete.">,
      ]>,
      Field<"ESG", 4, 1, ReadWrite, "Enable Scatter/Gather Processing", [
        Enum<"ESG_0", 0, "The current channel's TCD is normal format.">,
        Enum<"ESG_1", 1, "The current channel's TCD specifies a scatter gather format. The DLASTSGA field provides a memory pointer to the next TCD to be loaded into this channel after the major loop completes its execution.">,
      ]>,
      Field<"MAJORELINK", 5, 1, ReadWrite, "Enable channel-to-channel linking on major loop complete", [
        Enum<"MAJORELINK_0", 0, "The channel-to-channel linking is disabled.">,
        Enum<"MAJORELINK_1", 1, "The channel-to-channel linking is enabled.">,
      ]>,
      Field<"ACTIVE", 6, 1, Read, "Channel Active">,
      Field<"DONE", 7, 1, ReadWriteZeroToClear, "Channel Done">,
      Field<"MAJORLINKCH", 8, 5, ReadWrite, "Major Loop Link Channel Number">,
      Field<"BWC", 14, 2, ReadWrite, "Bandwidth Control", [
        Enum<"BWC_0", 0, "No eDMA engine stalls.">,
        Enum<"BWC_2", 2, "eDMA engine stalls for 4 cycles after each R/W.">,
        Enum<"BWC_3", 3, "eDMA engine stalls for 8 cycles after each R/W.">,
      ]>,
    ], "TCD Control and Status">,
    Register<"TCD10_BITER_ELINKNO", 0x115e, 16, [
      Field<"BITER", 0, 15, ReadWrite, "Starting Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD10_BITER_ELINKYES", 0x115e, 16, [
      Field<"BITER", 0, 9, ReadWrite, "Starting major iteration count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD11_SADDR", 0x1160, 32, [
      Field<"SADDR", 0, 32, ReadWrite, "Source Address">,
    ], "TCD Source Address">,
    Register<"TCD11_SOFF", 0x1164, 16, [
      Field<"SOFF", 0, 16, ReadWrite, "Source address signed offset">,
    ], "TCD Signed Source Address Offset">,
    Register<"TCD11_ATTR", 0x1166, 16, [
      Field<"DSIZE", 0, 3, ReadWrite, "Destination data transfer size">,
      Field<"DMOD", 3, 5, ReadWrite, "Destination Address Modulo">,
      Field<"SSIZE", 8, 3, ReadWrite, "Source data transfer size", [
        Enum<"SSIZE_0", 0, "8-bit">,
        Enum<"SSIZE_1", 1, "16-bit">,
        Enum<"SSIZE_2", 2, "32-bit">,
        Enum<"SSIZE_3", 3, "64-bit">,
        Enum<"SSIZE_5", 5, "32-byte burst (4 beats of 64 bits)">,
      ]>,
      Field<"SMOD", 11, 5, ReadWrite, "Source Address Modulo", [
        Enum<"SMOD_0", 0, "Source address modulo feature is disabled">,
        Enum<"SMOD_1", 1, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_2", 2, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_3", 3, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_4", 4, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_5", 5, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_6", 6, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_7", 7, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_8", 8, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_9", 9, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
      ]>,
    ], "TCD Transfer Attributes">,
    Register<"TCD11_NBYTES_MLNO", 0x1168, 32, [
      Field<"NBYTES", 0, 32, ReadWrite, "Minor Byte Transfer Count">,
    ], "TCD Minor Byte Count (Minor Loop Mapping Disabled)">,
    Register<"TCD11_NBYTES_MLOFFNO", 0x1168, 32, [
      Field<"NBYTES", 0, 30, ReadWrite, "Minor Byte Transfer Count">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping Enabled and Offset Disabled)">,
    Register<"TCD11_NBYTES_MLOFFYES", 0x1168, 32, [
      Field<"NBYTES", 0, 10, ReadWrite, "Minor Byte Transfer Count">,
      Field<"MLOFF", 10, 20, ReadWrite, "If SMLOE or DMLOE is set, this field represents a sign-extended offset applied to the source or destination address to form the next-state value after the minor loop completes.">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping and Offset Enabled)">,
    Register<"TCD11_SLAST", 0x116c, 32, [
      Field<"SLAST", 0, 32, ReadWrite, "Last Source Address Adjustment">,
    ], "TCD Last Source Address Adjustment">,
    Register<"TCD11_DADDR", 0x1170, 32, [
      Field<"DADDR", 0, 32, ReadWrite, "Destination Address">,
    ], "TCD Destination Address">,
    Register<"TCD11_DOFF", 0x1174, 16, [
      Field<"DOFF", 0, 16, ReadWrite, "Destination Address Signed Offset">,
    ], "TCD Signed Destination Address Offset">,
    Register<"TCD11_CITER_ELINKNO", 0x1176, 16, [
      Field<"CITER", 0, 15, ReadWrite, "Current Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD11_CITER_ELINKYES", 0x1176, 16, [
      Field<"CITER", 0, 9, ReadWrite, "Current Major Iteration Count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Minor Loop Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD11_DLASTSGA", 0x1178, 32, [
      Field<"DLASTSGA", 0, 32, ReadWrite, "DLASTSGA">,
    ], "TCD Last Destination Address Adjustment/Scatter Gather Address">,
    Register<"TCD11_CSR", 0x117c, 16, [
      Field<"START", 0, 1, ReadWrite, "Channel Start", [
        Enum<"START_0", 0, "The channel is not explicitly started.">,
        Enum<"START_1", 1, "The channel is explicitly started via a software initiated service request.">,
      ]>,
      Field<"INTMAJOR", 1, 1, ReadWrite, "Enable an interrupt when major iteration count completes.", [
        Enum<"INTMAJOR_0", 0, "The end-of-major loop interrupt is disabled.">,
        Enum<"INTMAJOR_1", 1, "The end-of-major loop interrupt is enabled.">,
      ]>,
      Field<"INTHALF", 2, 1, ReadWrite, "Enable an interrupt when major counter is half complete.", [
        Enum<"INTHALF_0", 0, "The half-point interrupt is disabled.">,
        Enum<"INTHALF_1", 1, "The half-point interrupt is enabled.">,
      ]>,
      Field<"DREQ", 3, 1, ReadWrite, "Disable Request", [
        Enum<"DREQ_0", 0, "The channel's ERQ bit is not affected.">,
        Enum<"DREQ_1", 1, "The channel's ERQ bit is cleared when the major loop is complete.">,
      ]>,
      Field<"ESG", 4, 1, ReadWrite, "Enable Scatter/Gather Processing", [
        Enum<"ESG_0", 0, "The current channel's TCD is normal format.">,
        Enum<"ESG_1", 1, "The current channel's TCD specifies a scatter gather format. The DLASTSGA field provides a memory pointer to the next TCD to be loaded into this channel after the major loop completes its execution.">,
      ]>,
      Field<"MAJORELINK", 5, 1, ReadWrite, "Enable channel-to-channel linking on major loop complete", [
        Enum<"MAJORELINK_0", 0, "The channel-to-channel linking is disabled.">,
        Enum<"MAJORELINK_1", 1, "The channel-to-channel linking is enabled.">,
      ]>,
      Field<"ACTIVE", 6, 1, Read, "Channel Active">,
      Field<"DONE", 7, 1, ReadWriteZeroToClear, "Channel Done">,
      Field<"MAJORLINKCH", 8, 5, ReadWrite, "Major Loop Link Channel Number">,
      Field<"BWC", 14, 2, ReadWrite, "Bandwidth Control", [
        Enum<"BWC_0", 0, "No eDMA engine stalls.">,
        Enum<"BWC_2", 2, "eDMA engine stalls for 4 cycles after each R/W.">,
        Enum<"BWC_3", 3, "eDMA engine stalls for 8 cycles after each R/W.">,
      ]>,
    ], "TCD Control and Status">,
    Register<"TCD11_BITER_ELINKNO", 0x117e, 16, [
      Field<"BITER", 0, 15, ReadWrite, "Starting Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD11_BITER_ELINKYES", 0x117e, 16, [
      Field<"BITER", 0, 9, ReadWrite, "Starting major iteration count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD12_SADDR", 0x1180, 32, [
      Field<"SADDR", 0, 32, ReadWrite, "Source Address">,
    ], "TCD Source Address">,
    Register<"TCD12_SOFF", 0x1184, 16, [
      Field<"SOFF", 0, 16, ReadWrite, "Source address signed offset">,
    ], "TCD Signed Source Address Offset">,
    Register<"TCD12_ATTR", 0x1186, 16, [
      Field<"DSIZE", 0, 3, ReadWrite, "Destination data transfer size">,
      Field<"DMOD", 3, 5, ReadWrite, "Destination Address Modulo">,
      Field<"SSIZE", 8, 3, ReadWrite, "Source data transfer size", [
        Enum<"SSIZE_0", 0, "8-bit">,
        Enum<"SSIZE_1", 1, "16-bit">,
        Enum<"SSIZE_2", 2, "32-bit">,
        Enum<"SSIZE_3", 3, "64-bit">,
        Enum<"SSIZE_5", 5, "32-byte burst (4 beats of 64 bits)">,
      ]>,
      Field<"SMOD", 11, 5, ReadWrite, "Source Address Modulo", [
        Enum<"SMOD_0", 0, "Source address modulo feature is disabled">,
        Enum<"SMOD_1", 1, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_2", 2, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_3", 3, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_4", 4, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_5", 5, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_6", 6, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_7", 7, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_8", 8, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_9", 9, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
      ]>,
    ], "TCD Transfer Attributes">,
    Register<"TCD12_NBYTES_MLNO", 0x1188, 32, [
      Field<"NBYTES", 0, 32, ReadWrite, "Minor Byte Transfer Count">,
    ], "TCD Minor Byte Count (Minor Loop Mapping Disabled)">,
    Register<"TCD12_NBYTES_MLOFFNO", 0x1188, 32, [
      Field<"NBYTES", 0, 30, ReadWrite, "Minor Byte Transfer Count">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping Enabled and Offset Disabled)">,
    Register<"TCD12_NBYTES_MLOFFYES", 0x1188, 32, [
      Field<"NBYTES", 0, 10, ReadWrite, "Minor Byte Transfer Count">,
      Field<"MLOFF", 10, 20, ReadWrite, "If SMLOE or DMLOE is set, this field represents a sign-extended offset applied to the source or destination address to form the next-state value after the minor loop completes.">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping and Offset Enabled)">,
    Register<"TCD12_SLAST", 0x118c, 32, [
      Field<"SLAST", 0, 32, ReadWrite, "Last Source Address Adjustment">,
    ], "TCD Last Source Address Adjustment">,
    Register<"TCD12_DADDR", 0x1190, 32, [
      Field<"DADDR", 0, 32, ReadWrite, "Destination Address">,
    ], "TCD Destination Address">,
    Register<"TCD12_DOFF", 0x1194, 16, [
      Field<"DOFF", 0, 16, ReadWrite, "Destination Address Signed Offset">,
    ], "TCD Signed Destination Address Offset">,
    Register<"TCD12_CITER_ELINKNO", 0x1196, 16, [
      Field<"CITER", 0, 15, ReadWrite, "Current Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD12_CITER_ELINKYES", 0x1196, 16, [
      Field<"CITER", 0, 9, ReadWrite, "Current Major Iteration Count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Minor Loop Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD12_DLASTSGA", 0x1198, 32, [
      Field<"DLASTSGA", 0, 32, ReadWrite, "DLASTSGA">,
    ], "TCD Last Destination Address Adjustment/Scatter Gather Address">,
    Register<"TCD12_CSR", 0x119c, 16, [
      Field<"START", 0, 1, ReadWrite, "Channel Start", [
        Enum<"START_0", 0, "The channel is not explicitly started.">,
        Enum<"START_1", 1, "The channel is explicitly started via a software initiated service request.">,
      ]>,
      Field<"INTMAJOR", 1, 1, ReadWrite, "Enable an interrupt when major iteration count completes.", [
        Enum<"INTMAJOR_0", 0, "The end-of-major loop interrupt is disabled.">,
        Enum<"INTMAJOR_1", 1, "The end-of-major loop interrupt is enabled.">,
      ]>,
      Field<"INTHALF", 2, 1, ReadWrite, "Enable an interrupt when major counter is half complete.", [
        Enum<"INTHALF_0", 0, "The half-point interrupt is disabled.">,
        Enum<"INTHALF_1", 1, "The half-point interrupt is enabled.">,
      ]>,
      Field<"DREQ", 3, 1, ReadWrite, "Disable Request", [
        Enum<"DREQ_0", 0, "The channel's ERQ bit is not affected.">,
        Enum<"DREQ_1", 1, "The channel's ERQ bit is cleared when the major loop is complete.">,
      ]>,
      Field<"ESG", 4, 1, ReadWrite, "Enable Scatter/Gather Processing", [
        Enum<"ESG_0", 0, "The current channel's TCD is normal format.">,
        Enum<"ESG_1", 1, "The current channel's TCD specifies a scatter gather format. The DLASTSGA field provides a memory pointer to the next TCD to be loaded into this channel after the major loop completes its execution.">,
      ]>,
      Field<"MAJORELINK", 5, 1, ReadWrite, "Enable channel-to-channel linking on major loop complete", [
        Enum<"MAJORELINK_0", 0, "The channel-to-channel linking is disabled.">,
        Enum<"MAJORELINK_1", 1, "The channel-to-channel linking is enabled.">,
      ]>,
      Field<"ACTIVE", 6, 1, Read, "Channel Active">,
      Field<"DONE", 7, 1, ReadWriteZeroToClear, "Channel Done">,
      Field<"MAJORLINKCH", 8, 5, ReadWrite, "Major Loop Link Channel Number">,
      Field<"BWC", 14, 2, ReadWrite, "Bandwidth Control", [
        Enum<"BWC_0", 0, "No eDMA engine stalls.">,
        Enum<"BWC_2", 2, "eDMA engine stalls for 4 cycles after each R/W.">,
        Enum<"BWC_3", 3, "eDMA engine stalls for 8 cycles after each R/W.">,
      ]>,
    ], "TCD Control and Status">,
    Register<"TCD12_BITER_ELINKNO", 0x119e, 16, [
      Field<"BITER", 0, 15, ReadWrite, "Starting Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD12_BITER_ELINKYES", 0x119e, 16, [
      Field<"BITER", 0, 9, ReadWrite, "Starting major iteration count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD13_SADDR", 0x11a0, 32, [
      Field<"SADDR", 0, 32, ReadWrite, "Source Address">,
    ], "TCD Source Address">,
    Register<"TCD13_SOFF", 0x11a4, 16, [
      Field<"SOFF", 0, 16, ReadWrite, "Source address signed offset">,
    ], "TCD Signed Source Address Offset">,
    Register<"TCD13_ATTR", 0x11a6, 16, [
      Field<"DSIZE", 0, 3, ReadWrite, "Destination data transfer size">,
      Field<"DMOD", 3, 5, ReadWrite, "Destination Address Modulo">,
      Field<"SSIZE", 8, 3, ReadWrite, "Source data transfer size", [
        Enum<"SSIZE_0", 0, "8-bit">,
        Enum<"SSIZE_1", 1, "16-bit">,
        Enum<"SSIZE_2", 2, "32-bit">,
        Enum<"SSIZE_3", 3, "64-bit">,
        Enum<"SSIZE_5", 5, "32-byte burst (4 beats of 64 bits)">,
      ]>,
      Field<"SMOD", 11, 5, ReadWrite, "Source Address Modulo", [
        Enum<"SMOD_0", 0, "Source address modulo feature is disabled">,
        Enum<"SMOD_1", 1, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_2", 2, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_3", 3, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_4", 4, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_5", 5, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_6", 6, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_7", 7, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_8", 8, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_9", 9, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
      ]>,
    ], "TCD Transfer Attributes">,
    Register<"TCD13_NBYTES_MLNO", 0x11a8, 32, [
      Field<"NBYTES", 0, 32, ReadWrite, "Minor Byte Transfer Count">,
    ], "TCD Minor Byte Count (Minor Loop Mapping Disabled)">,
    Register<"TCD13_NBYTES_MLOFFNO", 0x11a8, 32, [
      Field<"NBYTES", 0, 30, ReadWrite, "Minor Byte Transfer Count">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping Enabled and Offset Disabled)">,
    Register<"TCD13_NBYTES_MLOFFYES", 0x11a8, 32, [
      Field<"NBYTES", 0, 10, ReadWrite, "Minor Byte Transfer Count">,
      Field<"MLOFF", 10, 20, ReadWrite, "If SMLOE or DMLOE is set, this field represents a sign-extended offset applied to the source or destination address to form the next-state value after the minor loop completes.">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping and Offset Enabled)">,
    Register<"TCD13_SLAST", 0x11ac, 32, [
      Field<"SLAST", 0, 32, ReadWrite, "Last Source Address Adjustment">,
    ], "TCD Last Source Address Adjustment">,
    Register<"TCD13_DADDR", 0x11b0, 32, [
      Field<"DADDR", 0, 32, ReadWrite, "Destination Address">,
    ], "TCD Destination Address">,
    Register<"TCD13_DOFF", 0x11b4, 16, [
      Field<"DOFF", 0, 16, ReadWrite, "Destination Address Signed Offset">,
    ], "TCD Signed Destination Address Offset">,
    Register<"TCD13_CITER_ELINKNO", 0x11b6, 16, [
      Field<"CITER", 0, 15, ReadWrite, "Current Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD13_CITER_ELINKYES", 0x11b6, 16, [
      Field<"CITER", 0, 9, ReadWrite, "Current Major Iteration Count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Minor Loop Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD13_DLASTSGA", 0x11b8, 32, [
      Field<"DLASTSGA", 0, 32, ReadWrite, "DLASTSGA">,
    ], "TCD Last Destination Address Adjustment/Scatter Gather Address">,
    Register<"TCD13_CSR", 0x11bc, 16, [
      Field<"START", 0, 1, ReadWrite, "Channel Start", [
        Enum<"START_0", 0, "The channel is not explicitly started.">,
        Enum<"START_1", 1, "The channel is explicitly started via a software initiated service request.">,
      ]>,
      Field<"INTMAJOR", 1, 1, ReadWrite, "Enable an interrupt when major iteration count completes.", [
        Enum<"INTMAJOR_0", 0, "The end-of-major loop interrupt is disabled.">,
        Enum<"INTMAJOR_1", 1, "The end-of-major loop interrupt is enabled.">,
      ]>,
      Field<"INTHALF", 2, 1, ReadWrite, "Enable an interrupt when major counter is half complete.", [
        Enum<"INTHALF_0", 0, "The half-point interrupt is disabled.">,
        Enum<"INTHALF_1", 1, "The half-point interrupt is enabled.">,
      ]>,
      Field<"DREQ", 3, 1, ReadWrite, "Disable Request", [
        Enum<"DREQ_0", 0, "The channel's ERQ bit is not affected.">,
        Enum<"DREQ_1", 1, "The channel's ERQ bit is cleared when the major loop is complete.">,
      ]>,
      Field<"ESG", 4, 1, ReadWrite, "Enable Scatter/Gather Processing", [
        Enum<"ESG_0", 0, "The current channel's TCD is normal format.">,
        Enum<"ESG_1", 1, "The current channel's TCD specifies a scatter gather format. The DLASTSGA field provides a memory pointer to the next TCD to be loaded into this channel after the major loop completes its execution.">,
      ]>,
      Field<"MAJORELINK", 5, 1, ReadWrite, "Enable channel-to-channel linking on major loop complete", [
        Enum<"MAJORELINK_0", 0, "The channel-to-channel linking is disabled.">,
        Enum<"MAJORELINK_1", 1, "The channel-to-channel linking is enabled.">,
      ]>,
      Field<"ACTIVE", 6, 1, Read, "Channel Active">,
      Field<"DONE", 7, 1, ReadWriteZeroToClear, "Channel Done">,
      Field<"MAJORLINKCH", 8, 5, ReadWrite, "Major Loop Link Channel Number">,
      Field<"BWC", 14, 2, ReadWrite, "Bandwidth Control", [
        Enum<"BWC_0", 0, "No eDMA engine stalls.">,
        Enum<"BWC_2", 2, "eDMA engine stalls for 4 cycles after each R/W.">,
        Enum<"BWC_3", 3, "eDMA engine stalls for 8 cycles after each R/W.">,
      ]>,
    ], "TCD Control and Status">,
    Register<"TCD13_BITER_ELINKNO", 0x11be, 16, [
      Field<"BITER", 0, 15, ReadWrite, "Starting Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD13_BITER_ELINKYES", 0x11be, 16, [
      Field<"BITER", 0, 9, ReadWrite, "Starting major iteration count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD14_SADDR", 0x11c0, 32, [
      Field<"SADDR", 0, 32, ReadWrite, "Source Address">,
    ], "TCD Source Address">,
    Register<"TCD14_SOFF", 0x11c4, 16, [
      Field<"SOFF", 0, 16, ReadWrite, "Source address signed offset">,
    ], "TCD Signed Source Address Offset">,
    Register<"TCD14_ATTR", 0x11c6, 16, [
      Field<"DSIZE", 0, 3, ReadWrite, "Destination data transfer size">,
      Field<"DMOD", 3, 5, ReadWrite, "Destination Address Modulo">,
      Field<"SSIZE", 8, 3, ReadWrite, "Source data transfer size", [
        Enum<"SSIZE_0", 0, "8-bit">,
        Enum<"SSIZE_1", 1, "16-bit">,
        Enum<"SSIZE_2", 2, "32-bit">,
        Enum<"SSIZE_3", 3, "64-bit">,
        Enum<"SSIZE_5", 5, "32-byte burst (4 beats of 64 bits)">,
      ]>,
      Field<"SMOD", 11, 5, ReadWrite, "Source Address Modulo", [
        Enum<"SMOD_0", 0, "Source address modulo feature is disabled">,
        Enum<"SMOD_1", 1, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_2", 2, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_3", 3, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_4", 4, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_5", 5, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_6", 6, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_7", 7, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_8", 8, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_9", 9, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
      ]>,
    ], "TCD Transfer Attributes">,
    Register<"TCD14_NBYTES_MLNO", 0x11c8, 32, [
      Field<"NBYTES", 0, 32, ReadWrite, "Minor Byte Transfer Count">,
    ], "TCD Minor Byte Count (Minor Loop Mapping Disabled)">,
    Register<"TCD14_NBYTES_MLOFFNO", 0x11c8, 32, [
      Field<"NBYTES", 0, 30, ReadWrite, "Minor Byte Transfer Count">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping Enabled and Offset Disabled)">,
    Register<"TCD14_NBYTES_MLOFFYES", 0x11c8, 32, [
      Field<"NBYTES", 0, 10, ReadWrite, "Minor Byte Transfer Count">,
      Field<"MLOFF", 10, 20, ReadWrite, "If SMLOE or DMLOE is set, this field represents a sign-extended offset applied to the source or destination address to form the next-state value after the minor loop completes.">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping and Offset Enabled)">,
    Register<"TCD14_SLAST", 0x11cc, 32, [
      Field<"SLAST", 0, 32, ReadWrite, "Last Source Address Adjustment">,
    ], "TCD Last Source Address Adjustment">,
    Register<"TCD14_DADDR", 0x11d0, 32, [
      Field<"DADDR", 0, 32, ReadWrite, "Destination Address">,
    ], "TCD Destination Address">,
    Register<"TCD14_DOFF", 0x11d4, 16, [
      Field<"DOFF", 0, 16, ReadWrite, "Destination Address Signed Offset">,
    ], "TCD Signed Destination Address Offset">,
    Register<"TCD14_CITER_ELINKNO", 0x11d6, 16, [
      Field<"CITER", 0, 15, ReadWrite, "Current Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD14_CITER_ELINKYES", 0x11d6, 16, [
      Field<"CITER", 0, 9, ReadWrite, "Current Major Iteration Count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Minor Loop Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD14_DLASTSGA", 0x11d8, 32, [
      Field<"DLASTSGA", 0, 32, ReadWrite, "DLASTSGA">,
    ], "TCD Last Destination Address Adjustment/Scatter Gather Address">,
    Register<"TCD14_CSR", 0x11dc, 16, [
      Field<"START", 0, 1, ReadWrite, "Channel Start", [
        Enum<"START_0", 0, "The channel is not explicitly started.">,
        Enum<"START_1", 1, "The channel is explicitly started via a software initiated service request.">,
      ]>,
      Field<"INTMAJOR", 1, 1, ReadWrite, "Enable an interrupt when major iteration count completes.", [
        Enum<"INTMAJOR_0", 0, "The end-of-major loop interrupt is disabled.">,
        Enum<"INTMAJOR_1", 1, "The end-of-major loop interrupt is enabled.">,
      ]>,
      Field<"INTHALF", 2, 1, ReadWrite, "Enable an interrupt when major counter is half complete.", [
        Enum<"INTHALF_0", 0, "The half-point interrupt is disabled.">,
        Enum<"INTHALF_1", 1, "The half-point interrupt is enabled.">,
      ]>,
      Field<"DREQ", 3, 1, ReadWrite, "Disable Request", [
        Enum<"DREQ_0", 0, "The channel's ERQ bit is not affected.">,
        Enum<"DREQ_1", 1, "The channel's ERQ bit is cleared when the major loop is complete.">,
      ]>,
      Field<"ESG", 4, 1, ReadWrite, "Enable Scatter/Gather Processing", [
        Enum<"ESG_0", 0, "The current channel's TCD is normal format.">,
        Enum<"ESG_1", 1, "The current channel's TCD specifies a scatter gather format. The DLASTSGA field provides a memory pointer to the next TCD to be loaded into this channel after the major loop completes its execution.">,
      ]>,
      Field<"MAJORELINK", 5, 1, ReadWrite, "Enable channel-to-channel linking on major loop complete", [
        Enum<"MAJORELINK_0", 0, "The channel-to-channel linking is disabled.">,
        Enum<"MAJORELINK_1", 1, "The channel-to-channel linking is enabled.">,
      ]>,
      Field<"ACTIVE", 6, 1, Read, "Channel Active">,
      Field<"DONE", 7, 1, ReadWriteZeroToClear, "Channel Done">,
      Field<"MAJORLINKCH", 8, 5, ReadWrite, "Major Loop Link Channel Number">,
      Field<"BWC", 14, 2, ReadWrite, "Bandwidth Control", [
        Enum<"BWC_0", 0, "No eDMA engine stalls.">,
        Enum<"BWC_2", 2, "eDMA engine stalls for 4 cycles after each R/W.">,
        Enum<"BWC_3", 3, "eDMA engine stalls for 8 cycles after each R/W.">,
      ]>,
    ], "TCD Control and Status">,
    Register<"TCD14_BITER_ELINKNO", 0x11de, 16, [
      Field<"BITER", 0, 15, ReadWrite, "Starting Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD14_BITER_ELINKYES", 0x11de, 16, [
      Field<"BITER", 0, 9, ReadWrite, "Starting major iteration count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD15_SADDR", 0x11e0, 32, [
      Field<"SADDR", 0, 32, ReadWrite, "Source Address">,
    ], "TCD Source Address">,
    Register<"TCD15_SOFF", 0x11e4, 16, [
      Field<"SOFF", 0, 16, ReadWrite, "Source address signed offset">,
    ], "TCD Signed Source Address Offset">,
    Register<"TCD15_ATTR", 0x11e6, 16, [
      Field<"DSIZE", 0, 3, ReadWrite, "Destination data transfer size">,
      Field<"DMOD", 3, 5, ReadWrite, "Destination Address Modulo">,
      Field<"SSIZE", 8, 3, ReadWrite, "Source data transfer size", [
        Enum<"SSIZE_0", 0, "8-bit">,
        Enum<"SSIZE_1", 1, "16-bit">,
        Enum<"SSIZE_2", 2, "32-bit">,
        Enum<"SSIZE_3", 3, "64-bit">,
        Enum<"SSIZE_5", 5, "32-byte burst (4 beats of 64 bits)">,
      ]>,
      Field<"SMOD", 11, 5, ReadWrite, "Source Address Modulo", [
        Enum<"SMOD_0", 0, "Source address modulo feature is disabled">,
        Enum<"SMOD_1", 1, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_2", 2, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_3", 3, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_4", 4, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_5", 5, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_6", 6, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_7", 7, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_8", 8, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_9", 9, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
      ]>,
    ], "TCD Transfer Attributes">,
    Register<"TCD15_NBYTES_MLNO", 0x11e8, 32, [
      Field<"NBYTES", 0, 32, ReadWrite, "Minor Byte Transfer Count">,
    ], "TCD Minor Byte Count (Minor Loop Mapping Disabled)">,
    Register<"TCD15_NBYTES_MLOFFNO", 0x11e8, 32, [
      Field<"NBYTES", 0, 30, ReadWrite, "Minor Byte Transfer Count">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping Enabled and Offset Disabled)">,
    Register<"TCD15_NBYTES_MLOFFYES", 0x11e8, 32, [
      Field<"NBYTES", 0, 10, ReadWrite, "Minor Byte Transfer Count">,
      Field<"MLOFF", 10, 20, ReadWrite, "If SMLOE or DMLOE is set, this field represents a sign-extended offset applied to the source or destination address to form the next-state value after the minor loop completes.">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping and Offset Enabled)">,
    Register<"TCD15_SLAST", 0x11ec, 32, [
      Field<"SLAST", 0, 32, ReadWrite, "Last Source Address Adjustment">,
    ], "TCD Last Source Address Adjustment">,
    Register<"TCD15_DADDR", 0x11f0, 32, [
      Field<"DADDR", 0, 32, ReadWrite, "Destination Address">,
    ], "TCD Destination Address">,
    Register<"TCD15_DOFF", 0x11f4, 16, [
      Field<"DOFF", 0, 16, ReadWrite, "Destination Address Signed Offset">,
    ], "TCD Signed Destination Address Offset">,
    Register<"TCD15_CITER_ELINKNO", 0x11f6, 16, [
      Field<"CITER", 0, 15, ReadWrite, "Current Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD15_CITER_ELINKYES", 0x11f6, 16, [
      Field<"CITER", 0, 9, ReadWrite, "Current Major Iteration Count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Minor Loop Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD15_DLASTSGA", 0x11f8, 32, [
      Field<"DLASTSGA", 0, 32, ReadWrite, "DLASTSGA">,
    ], "TCD Last Destination Address Adjustment/Scatter Gather Address">,
    Register<"TCD15_CSR", 0x11fc, 16, [
      Field<"START", 0, 1, ReadWrite, "Channel Start", [
        Enum<"START_0", 0, "The channel is not explicitly started.">,
        Enum<"START_1", 1, "The channel is explicitly started via a software initiated service request.">,
      ]>,
      Field<"INTMAJOR", 1, 1, ReadWrite, "Enable an interrupt when major iteration count completes.", [
        Enum<"INTMAJOR_0", 0, "The end-of-major loop interrupt is disabled.">,
        Enum<"INTMAJOR_1", 1, "The end-of-major loop interrupt is enabled.">,
      ]>,
      Field<"INTHALF", 2, 1, ReadWrite, "Enable an interrupt when major counter is half complete.", [
        Enum<"INTHALF_0", 0, "The half-point interrupt is disabled.">,
        Enum<"INTHALF_1", 1, "The half-point interrupt is enabled.">,
      ]>,
      Field<"DREQ", 3, 1, ReadWrite, "Disable Request", [
        Enum<"DREQ_0", 0, "The channel's ERQ bit is not affected.">,
        Enum<"DREQ_1", 1, "The channel's ERQ bit is cleared when the major loop is complete.">,
      ]>,
      Field<"ESG", 4, 1, ReadWrite, "Enable Scatter/Gather Processing", [
        Enum<"ESG_0", 0, "The current channel's TCD is normal format.">,
        Enum<"ESG_1", 1, "The current channel's TCD specifies a scatter gather format. The DLASTSGA field provides a memory pointer to the next TCD to be loaded into this channel after the major loop completes its execution.">,
      ]>,
      Field<"MAJORELINK", 5, 1, ReadWrite, "Enable channel-to-channel linking on major loop complete", [
        Enum<"MAJORELINK_0", 0, "The channel-to-channel linking is disabled.">,
        Enum<"MAJORELINK_1", 1, "The channel-to-channel linking is enabled.">,
      ]>,
      Field<"ACTIVE", 6, 1, Read, "Channel Active">,
      Field<"DONE", 7, 1, ReadWriteZeroToClear, "Channel Done">,
      Field<"MAJORLINKCH", 8, 5, ReadWrite, "Major Loop Link Channel Number">,
      Field<"BWC", 14, 2, ReadWrite, "Bandwidth Control", [
        Enum<"BWC_0", 0, "No eDMA engine stalls.">,
        Enum<"BWC_2", 2, "eDMA engine stalls for 4 cycles after each R/W.">,
        Enum<"BWC_3", 3, "eDMA engine stalls for 8 cycles after each R/W.">,
      ]>,
    ], "TCD Control and Status">,
    Register<"TCD15_BITER_ELINKNO", 0x11fe, 16, [
      Field<"BITER", 0, 15, ReadWrite, "Starting Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD15_BITER_ELINKYES", 0x11fe, 16, [
      Field<"BITER", 0, 9, ReadWrite, "Starting major iteration count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD16_SADDR", 0x1200, 32, [
      Field<"SADDR", 0, 32, ReadWrite, "Source Address">,
    ], "TCD Source Address">,
    Register<"TCD16_SOFF", 0x1204, 16, [
      Field<"SOFF", 0, 16, ReadWrite, "Source address signed offset">,
    ], "TCD Signed Source Address Offset">,
    Register<"TCD16_ATTR", 0x1206, 16, [
      Field<"DSIZE", 0, 3, ReadWrite, "Destination data transfer size">,
      Field<"DMOD", 3, 5, ReadWrite, "Destination Address Modulo">,
      Field<"SSIZE", 8, 3, ReadWrite, "Source data transfer size", [
        Enum<"SSIZE_0", 0, "8-bit">,
        Enum<"SSIZE_1", 1, "16-bit">,
        Enum<"SSIZE_2", 2, "32-bit">,
        Enum<"SSIZE_3", 3, "64-bit">,
        Enum<"SSIZE_5", 5, "32-byte burst (4 beats of 64 bits)">,
      ]>,
      Field<"SMOD", 11, 5, ReadWrite, "Source Address Modulo", [
        Enum<"SMOD_0", 0, "Source address modulo feature is disabled">,
        Enum<"SMOD_1", 1, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_2", 2, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_3", 3, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_4", 4, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_5", 5, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_6", 6, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_7", 7, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_8", 8, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_9", 9, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
      ]>,
    ], "TCD Transfer Attributes">,
    Register<"TCD16_NBYTES_MLNO", 0x1208, 32, [
      Field<"NBYTES", 0, 32, ReadWrite, "Minor Byte Transfer Count">,
    ], "TCD Minor Byte Count (Minor Loop Mapping Disabled)">,
    Register<"TCD16_NBYTES_MLOFFNO", 0x1208, 32, [
      Field<"NBYTES", 0, 30, ReadWrite, "Minor Byte Transfer Count">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping Enabled and Offset Disabled)">,
    Register<"TCD16_NBYTES_MLOFFYES", 0x1208, 32, [
      Field<"NBYTES", 0, 10, ReadWrite, "Minor Byte Transfer Count">,
      Field<"MLOFF", 10, 20, ReadWrite, "If SMLOE or DMLOE is set, this field represents a sign-extended offset applied to the source or destination address to form the next-state value after the minor loop completes.">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping and Offset Enabled)">,
    Register<"TCD16_SLAST", 0x120c, 32, [
      Field<"SLAST", 0, 32, ReadWrite, "Last Source Address Adjustment">,
    ], "TCD Last Source Address Adjustment">,
    Register<"TCD16_DADDR", 0x1210, 32, [
      Field<"DADDR", 0, 32, ReadWrite, "Destination Address">,
    ], "TCD Destination Address">,
    Register<"TCD16_DOFF", 0x1214, 16, [
      Field<"DOFF", 0, 16, ReadWrite, "Destination Address Signed Offset">,
    ], "TCD Signed Destination Address Offset">,
    Register<"TCD16_CITER_ELINKNO", 0x1216, 16, [
      Field<"CITER", 0, 15, ReadWrite, "Current Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD16_CITER_ELINKYES", 0x1216, 16, [
      Field<"CITER", 0, 9, ReadWrite, "Current Major Iteration Count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Minor Loop Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD16_DLASTSGA", 0x1218, 32, [
      Field<"DLASTSGA", 0, 32, ReadWrite, "DLASTSGA">,
    ], "TCD Last Destination Address Adjustment/Scatter Gather Address">,
    Register<"TCD16_CSR", 0x121c, 16, [
      Field<"START", 0, 1, ReadWrite, "Channel Start", [
        Enum<"START_0", 0, "The channel is not explicitly started.">,
        Enum<"START_1", 1, "The channel is explicitly started via a software initiated service request.">,
      ]>,
      Field<"INTMAJOR", 1, 1, ReadWrite, "Enable an interrupt when major iteration count completes.", [
        Enum<"INTMAJOR_0", 0, "The end-of-major loop interrupt is disabled.">,
        Enum<"INTMAJOR_1", 1, "The end-of-major loop interrupt is enabled.">,
      ]>,
      Field<"INTHALF", 2, 1, ReadWrite, "Enable an interrupt when major counter is half complete.", [
        Enum<"INTHALF_0", 0, "The half-point interrupt is disabled.">,
        Enum<"INTHALF_1", 1, "The half-point interrupt is enabled.">,
      ]>,
      Field<"DREQ", 3, 1, ReadWrite, "Disable Request", [
        Enum<"DREQ_0", 0, "The channel's ERQ bit is not affected.">,
        Enum<"DREQ_1", 1, "The channel's ERQ bit is cleared when the major loop is complete.">,
      ]>,
      Field<"ESG", 4, 1, ReadWrite, "Enable Scatter/Gather Processing", [
        Enum<"ESG_0", 0, "The current channel's TCD is normal format.">,
        Enum<"ESG_1", 1, "The current channel's TCD specifies a scatter gather format. The DLASTSGA field provides a memory pointer to the next TCD to be loaded into this channel after the major loop completes its execution.">,
      ]>,
      Field<"MAJORELINK", 5, 1, ReadWrite, "Enable channel-to-channel linking on major loop complete", [
        Enum<"MAJORELINK_0", 0, "The channel-to-channel linking is disabled.">,
        Enum<"MAJORELINK_1", 1, "The channel-to-channel linking is enabled.">,
      ]>,
      Field<"ACTIVE", 6, 1, Read, "Channel Active">,
      Field<"DONE", 7, 1, ReadWriteZeroToClear, "Channel Done">,
      Field<"MAJORLINKCH", 8, 5, ReadWrite, "Major Loop Link Channel Number">,
      Field<"BWC", 14, 2, ReadWrite, "Bandwidth Control", [
        Enum<"BWC_0", 0, "No eDMA engine stalls.">,
        Enum<"BWC_2", 2, "eDMA engine stalls for 4 cycles after each R/W.">,
        Enum<"BWC_3", 3, "eDMA engine stalls for 8 cycles after each R/W.">,
      ]>,
    ], "TCD Control and Status">,
    Register<"TCD16_BITER_ELINKNO", 0x121e, 16, [
      Field<"BITER", 0, 15, ReadWrite, "Starting Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD16_BITER_ELINKYES", 0x121e, 16, [
      Field<"BITER", 0, 9, ReadWrite, "Starting major iteration count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD17_SADDR", 0x1220, 32, [
      Field<"SADDR", 0, 32, ReadWrite, "Source Address">,
    ], "TCD Source Address">,
    Register<"TCD17_SOFF", 0x1224, 16, [
      Field<"SOFF", 0, 16, ReadWrite, "Source address signed offset">,
    ], "TCD Signed Source Address Offset">,
    Register<"TCD17_ATTR", 0x1226, 16, [
      Field<"DSIZE", 0, 3, ReadWrite, "Destination data transfer size">,
      Field<"DMOD", 3, 5, ReadWrite, "Destination Address Modulo">,
      Field<"SSIZE", 8, 3, ReadWrite, "Source data transfer size", [
        Enum<"SSIZE_0", 0, "8-bit">,
        Enum<"SSIZE_1", 1, "16-bit">,
        Enum<"SSIZE_2", 2, "32-bit">,
        Enum<"SSIZE_3", 3, "64-bit">,
        Enum<"SSIZE_5", 5, "32-byte burst (4 beats of 64 bits)">,
      ]>,
      Field<"SMOD", 11, 5, ReadWrite, "Source Address Modulo", [
        Enum<"SMOD_0", 0, "Source address modulo feature is disabled">,
        Enum<"SMOD_1", 1, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_2", 2, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_3", 3, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_4", 4, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_5", 5, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_6", 6, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_7", 7, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_8", 8, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_9", 9, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
      ]>,
    ], "TCD Transfer Attributes">,
    Register<"TCD17_NBYTES_MLNO", 0x1228, 32, [
      Field<"NBYTES", 0, 32, ReadWrite, "Minor Byte Transfer Count">,
    ], "TCD Minor Byte Count (Minor Loop Mapping Disabled)">,
    Register<"TCD17_NBYTES_MLOFFNO", 0x1228, 32, [
      Field<"NBYTES", 0, 30, ReadWrite, "Minor Byte Transfer Count">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping Enabled and Offset Disabled)">,
    Register<"TCD17_NBYTES_MLOFFYES", 0x1228, 32, [
      Field<"NBYTES", 0, 10, ReadWrite, "Minor Byte Transfer Count">,
      Field<"MLOFF", 10, 20, ReadWrite, "If SMLOE or DMLOE is set, this field represents a sign-extended offset applied to the source or destination address to form the next-state value after the minor loop completes.">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping and Offset Enabled)">,
    Register<"TCD17_SLAST", 0x122c, 32, [
      Field<"SLAST", 0, 32, ReadWrite, "Last Source Address Adjustment">,
    ], "TCD Last Source Address Adjustment">,
    Register<"TCD17_DADDR", 0x1230, 32, [
      Field<"DADDR", 0, 32, ReadWrite, "Destination Address">,
    ], "TCD Destination Address">,
    Register<"TCD17_DOFF", 0x1234, 16, [
      Field<"DOFF", 0, 16, ReadWrite, "Destination Address Signed Offset">,
    ], "TCD Signed Destination Address Offset">,
    Register<"TCD17_CITER_ELINKNO", 0x1236, 16, [
      Field<"CITER", 0, 15, ReadWrite, "Current Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD17_CITER_ELINKYES", 0x1236, 16, [
      Field<"CITER", 0, 9, ReadWrite, "Current Major Iteration Count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Minor Loop Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD17_DLASTSGA", 0x1238, 32, [
      Field<"DLASTSGA", 0, 32, ReadWrite, "DLASTSGA">,
    ], "TCD Last Destination Address Adjustment/Scatter Gather Address">,
    Register<"TCD17_CSR", 0x123c, 16, [
      Field<"START", 0, 1, ReadWrite, "Channel Start", [
        Enum<"START_0", 0, "The channel is not explicitly started.">,
        Enum<"START_1", 1, "The channel is explicitly started via a software initiated service request.">,
      ]>,
      Field<"INTMAJOR", 1, 1, ReadWrite, "Enable an interrupt when major iteration count completes.", [
        Enum<"INTMAJOR_0", 0, "The end-of-major loop interrupt is disabled.">,
        Enum<"INTMAJOR_1", 1, "The end-of-major loop interrupt is enabled.">,
      ]>,
      Field<"INTHALF", 2, 1, ReadWrite, "Enable an interrupt when major counter is half complete.", [
        Enum<"INTHALF_0", 0, "The half-point interrupt is disabled.">,
        Enum<"INTHALF_1", 1, "The half-point interrupt is enabled.">,
      ]>,
      Field<"DREQ", 3, 1, ReadWrite, "Disable Request", [
        Enum<"DREQ_0", 0, "The channel's ERQ bit is not affected.">,
        Enum<"DREQ_1", 1, "The channel's ERQ bit is cleared when the major loop is complete.">,
      ]>,
      Field<"ESG", 4, 1, ReadWrite, "Enable Scatter/Gather Processing", [
        Enum<"ESG_0", 0, "The current channel's TCD is normal format.">,
        Enum<"ESG_1", 1, "The current channel's TCD specifies a scatter gather format. The DLASTSGA field provides a memory pointer to the next TCD to be loaded into this channel after the major loop completes its execution.">,
      ]>,
      Field<"MAJORELINK", 5, 1, ReadWrite, "Enable channel-to-channel linking on major loop complete", [
        Enum<"MAJORELINK_0", 0, "The channel-to-channel linking is disabled.">,
        Enum<"MAJORELINK_1", 1, "The channel-to-channel linking is enabled.">,
      ]>,
      Field<"ACTIVE", 6, 1, Read, "Channel Active">,
      Field<"DONE", 7, 1, ReadWriteZeroToClear, "Channel Done">,
      Field<"MAJORLINKCH", 8, 5, ReadWrite, "Major Loop Link Channel Number">,
      Field<"BWC", 14, 2, ReadWrite, "Bandwidth Control", [
        Enum<"BWC_0", 0, "No eDMA engine stalls.">,
        Enum<"BWC_2", 2, "eDMA engine stalls for 4 cycles after each R/W.">,
        Enum<"BWC_3", 3, "eDMA engine stalls for 8 cycles after each R/W.">,
      ]>,
    ], "TCD Control and Status">,
    Register<"TCD17_BITER_ELINKNO", 0x123e, 16, [
      Field<"BITER", 0, 15, ReadWrite, "Starting Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD17_BITER_ELINKYES", 0x123e, 16, [
      Field<"BITER", 0, 9, ReadWrite, "Starting major iteration count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD18_SADDR", 0x1240, 32, [
      Field<"SADDR", 0, 32, ReadWrite, "Source Address">,
    ], "TCD Source Address">,
    Register<"TCD18_SOFF", 0x1244, 16, [
      Field<"SOFF", 0, 16, ReadWrite, "Source address signed offset">,
    ], "TCD Signed Source Address Offset">,
    Register<"TCD18_ATTR", 0x1246, 16, [
      Field<"DSIZE", 0, 3, ReadWrite, "Destination data transfer size">,
      Field<"DMOD", 3, 5, ReadWrite, "Destination Address Modulo">,
      Field<"SSIZE", 8, 3, ReadWrite, "Source data transfer size", [
        Enum<"SSIZE_0", 0, "8-bit">,
        Enum<"SSIZE_1", 1, "16-bit">,
        Enum<"SSIZE_2", 2, "32-bit">,
        Enum<"SSIZE_3", 3, "64-bit">,
        Enum<"SSIZE_5", 5, "32-byte burst (4 beats of 64 bits)">,
      ]>,
      Field<"SMOD", 11, 5, ReadWrite, "Source Address Modulo", [
        Enum<"SMOD_0", 0, "Source address modulo feature is disabled">,
        Enum<"SMOD_1", 1, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_2", 2, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_3", 3, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_4", 4, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_5", 5, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_6", 6, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_7", 7, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_8", 8, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_9", 9, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
      ]>,
    ], "TCD Transfer Attributes">,
    Register<"TCD18_NBYTES_MLNO", 0x1248, 32, [
      Field<"NBYTES", 0, 32, ReadWrite, "Minor Byte Transfer Count">,
    ], "TCD Minor Byte Count (Minor Loop Mapping Disabled)">,
    Register<"TCD18_NBYTES_MLOFFNO", 0x1248, 32, [
      Field<"NBYTES", 0, 30, ReadWrite, "Minor Byte Transfer Count">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping Enabled and Offset Disabled)">,
    Register<"TCD18_NBYTES_MLOFFYES", 0x1248, 32, [
      Field<"NBYTES", 0, 10, ReadWrite, "Minor Byte Transfer Count">,
      Field<"MLOFF", 10, 20, ReadWrite, "If SMLOE or DMLOE is set, this field represents a sign-extended offset applied to the source or destination address to form the next-state value after the minor loop completes.">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping and Offset Enabled)">,
    Register<"TCD18_SLAST", 0x124c, 32, [
      Field<"SLAST", 0, 32, ReadWrite, "Last Source Address Adjustment">,
    ], "TCD Last Source Address Adjustment">,
    Register<"TCD18_DADDR", 0x1250, 32, [
      Field<"DADDR", 0, 32, ReadWrite, "Destination Address">,
    ], "TCD Destination Address">,
    Register<"TCD18_DOFF", 0x1254, 16, [
      Field<"DOFF", 0, 16, ReadWrite, "Destination Address Signed Offset">,
    ], "TCD Signed Destination Address Offset">,
    Register<"TCD18_CITER_ELINKNO", 0x1256, 16, [
      Field<"CITER", 0, 15, ReadWrite, "Current Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD18_CITER_ELINKYES", 0x1256, 16, [
      Field<"CITER", 0, 9, ReadWrite, "Current Major Iteration Count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Minor Loop Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD18_DLASTSGA", 0x1258, 32, [
      Field<"DLASTSGA", 0, 32, ReadWrite, "DLASTSGA">,
    ], "TCD Last Destination Address Adjustment/Scatter Gather Address">,
    Register<"TCD18_CSR", 0x125c, 16, [
      Field<"START", 0, 1, ReadWrite, "Channel Start", [
        Enum<"START_0", 0, "The channel is not explicitly started.">,
        Enum<"START_1", 1, "The channel is explicitly started via a software initiated service request.">,
      ]>,
      Field<"INTMAJOR", 1, 1, ReadWrite, "Enable an interrupt when major iteration count completes.", [
        Enum<"INTMAJOR_0", 0, "The end-of-major loop interrupt is disabled.">,
        Enum<"INTMAJOR_1", 1, "The end-of-major loop interrupt is enabled.">,
      ]>,
      Field<"INTHALF", 2, 1, ReadWrite, "Enable an interrupt when major counter is half complete.", [
        Enum<"INTHALF_0", 0, "The half-point interrupt is disabled.">,
        Enum<"INTHALF_1", 1, "The half-point interrupt is enabled.">,
      ]>,
      Field<"DREQ", 3, 1, ReadWrite, "Disable Request", [
        Enum<"DREQ_0", 0, "The channel's ERQ bit is not affected.">,
        Enum<"DREQ_1", 1, "The channel's ERQ bit is cleared when the major loop is complete.">,
      ]>,
      Field<"ESG", 4, 1, ReadWrite, "Enable Scatter/Gather Processing", [
        Enum<"ESG_0", 0, "The current channel's TCD is normal format.">,
        Enum<"ESG_1", 1, "The current channel's TCD specifies a scatter gather format. The DLASTSGA field provides a memory pointer to the next TCD to be loaded into this channel after the major loop completes its execution.">,
      ]>,
      Field<"MAJORELINK", 5, 1, ReadWrite, "Enable channel-to-channel linking on major loop complete", [
        Enum<"MAJORELINK_0", 0, "The channel-to-channel linking is disabled.">,
        Enum<"MAJORELINK_1", 1, "The channel-to-channel linking is enabled.">,
      ]>,
      Field<"ACTIVE", 6, 1, Read, "Channel Active">,
      Field<"DONE", 7, 1, ReadWriteZeroToClear, "Channel Done">,
      Field<"MAJORLINKCH", 8, 5, ReadWrite, "Major Loop Link Channel Number">,
      Field<"BWC", 14, 2, ReadWrite, "Bandwidth Control", [
        Enum<"BWC_0", 0, "No eDMA engine stalls.">,
        Enum<"BWC_2", 2, "eDMA engine stalls for 4 cycles after each R/W.">,
        Enum<"BWC_3", 3, "eDMA engine stalls for 8 cycles after each R/W.">,
      ]>,
    ], "TCD Control and Status">,
    Register<"TCD18_BITER_ELINKNO", 0x125e, 16, [
      Field<"BITER", 0, 15, ReadWrite, "Starting Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD18_BITER_ELINKYES", 0x125e, 16, [
      Field<"BITER", 0, 9, ReadWrite, "Starting major iteration count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD19_SADDR", 0x1260, 32, [
      Field<"SADDR", 0, 32, ReadWrite, "Source Address">,
    ], "TCD Source Address">,
    Register<"TCD19_SOFF", 0x1264, 16, [
      Field<"SOFF", 0, 16, ReadWrite, "Source address signed offset">,
    ], "TCD Signed Source Address Offset">,
    Register<"TCD19_ATTR", 0x1266, 16, [
      Field<"DSIZE", 0, 3, ReadWrite, "Destination data transfer size">,
      Field<"DMOD", 3, 5, ReadWrite, "Destination Address Modulo">,
      Field<"SSIZE", 8, 3, ReadWrite, "Source data transfer size", [
        Enum<"SSIZE_0", 0, "8-bit">,
        Enum<"SSIZE_1", 1, "16-bit">,
        Enum<"SSIZE_2", 2, "32-bit">,
        Enum<"SSIZE_3", 3, "64-bit">,
        Enum<"SSIZE_5", 5, "32-byte burst (4 beats of 64 bits)">,
      ]>,
      Field<"SMOD", 11, 5, ReadWrite, "Source Address Modulo", [
        Enum<"SMOD_0", 0, "Source address modulo feature is disabled">,
        Enum<"SMOD_1", 1, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_2", 2, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_3", 3, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_4", 4, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_5", 5, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_6", 6, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_7", 7, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_8", 8, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_9", 9, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
      ]>,
    ], "TCD Transfer Attributes">,
    Register<"TCD19_NBYTES_MLNO", 0x1268, 32, [
      Field<"NBYTES", 0, 32, ReadWrite, "Minor Byte Transfer Count">,
    ], "TCD Minor Byte Count (Minor Loop Mapping Disabled)">,
    Register<"TCD19_NBYTES_MLOFFNO", 0x1268, 32, [
      Field<"NBYTES", 0, 30, ReadWrite, "Minor Byte Transfer Count">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping Enabled and Offset Disabled)">,
    Register<"TCD19_NBYTES_MLOFFYES", 0x1268, 32, [
      Field<"NBYTES", 0, 10, ReadWrite, "Minor Byte Transfer Count">,
      Field<"MLOFF", 10, 20, ReadWrite, "If SMLOE or DMLOE is set, this field represents a sign-extended offset applied to the source or destination address to form the next-state value after the minor loop completes.">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping and Offset Enabled)">,
    Register<"TCD19_SLAST", 0x126c, 32, [
      Field<"SLAST", 0, 32, ReadWrite, "Last Source Address Adjustment">,
    ], "TCD Last Source Address Adjustment">,
    Register<"TCD19_DADDR", 0x1270, 32, [
      Field<"DADDR", 0, 32, ReadWrite, "Destination Address">,
    ], "TCD Destination Address">,
    Register<"TCD19_DOFF", 0x1274, 16, [
      Field<"DOFF", 0, 16, ReadWrite, "Destination Address Signed Offset">,
    ], "TCD Signed Destination Address Offset">,
    Register<"TCD19_CITER_ELINKNO", 0x1276, 16, [
      Field<"CITER", 0, 15, ReadWrite, "Current Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD19_CITER_ELINKYES", 0x1276, 16, [
      Field<"CITER", 0, 9, ReadWrite, "Current Major Iteration Count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Minor Loop Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD19_DLASTSGA", 0x1278, 32, [
      Field<"DLASTSGA", 0, 32, ReadWrite, "DLASTSGA">,
    ], "TCD Last Destination Address Adjustment/Scatter Gather Address">,
    Register<"TCD19_CSR", 0x127c, 16, [
      Field<"START", 0, 1, ReadWrite, "Channel Start", [
        Enum<"START_0", 0, "The channel is not explicitly started.">,
        Enum<"START_1", 1, "The channel is explicitly started via a software initiated service request.">,
      ]>,
      Field<"INTMAJOR", 1, 1, ReadWrite, "Enable an interrupt when major iteration count completes.", [
        Enum<"INTMAJOR_0", 0, "The end-of-major loop interrupt is disabled.">,
        Enum<"INTMAJOR_1", 1, "The end-of-major loop interrupt is enabled.">,
      ]>,
      Field<"INTHALF", 2, 1, ReadWrite, "Enable an interrupt when major counter is half complete.", [
        Enum<"INTHALF_0", 0, "The half-point interrupt is disabled.">,
        Enum<"INTHALF_1", 1, "The half-point interrupt is enabled.">,
      ]>,
      Field<"DREQ", 3, 1, ReadWrite, "Disable Request", [
        Enum<"DREQ_0", 0, "The channel's ERQ bit is not affected.">,
        Enum<"DREQ_1", 1, "The channel's ERQ bit is cleared when the major loop is complete.">,
      ]>,
      Field<"ESG", 4, 1, ReadWrite, "Enable Scatter/Gather Processing", [
        Enum<"ESG_0", 0, "The current channel's TCD is normal format.">,
        Enum<"ESG_1", 1, "The current channel's TCD specifies a scatter gather format. The DLASTSGA field provides a memory pointer to the next TCD to be loaded into this channel after the major loop completes its execution.">,
      ]>,
      Field<"MAJORELINK", 5, 1, ReadWrite, "Enable channel-to-channel linking on major loop complete", [
        Enum<"MAJORELINK_0", 0, "The channel-to-channel linking is disabled.">,
        Enum<"MAJORELINK_1", 1, "The channel-to-channel linking is enabled.">,
      ]>,
      Field<"ACTIVE", 6, 1, Read, "Channel Active">,
      Field<"DONE", 7, 1, ReadWriteZeroToClear, "Channel Done">,
      Field<"MAJORLINKCH", 8, 5, ReadWrite, "Major Loop Link Channel Number">,
      Field<"BWC", 14, 2, ReadWrite, "Bandwidth Control", [
        Enum<"BWC_0", 0, "No eDMA engine stalls.">,
        Enum<"BWC_2", 2, "eDMA engine stalls for 4 cycles after each R/W.">,
        Enum<"BWC_3", 3, "eDMA engine stalls for 8 cycles after each R/W.">,
      ]>,
    ], "TCD Control and Status">,
    Register<"TCD19_BITER_ELINKNO", 0x127e, 16, [
      Field<"BITER", 0, 15, ReadWrite, "Starting Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD19_BITER_ELINKYES", 0x127e, 16, [
      Field<"BITER", 0, 9, ReadWrite, "Starting major iteration count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD20_SADDR", 0x1280, 32, [
      Field<"SADDR", 0, 32, ReadWrite, "Source Address">,
    ], "TCD Source Address">,
    Register<"TCD20_SOFF", 0x1284, 16, [
      Field<"SOFF", 0, 16, ReadWrite, "Source address signed offset">,
    ], "TCD Signed Source Address Offset">,
    Register<"TCD20_ATTR", 0x1286, 16, [
      Field<"DSIZE", 0, 3, ReadWrite, "Destination data transfer size">,
      Field<"DMOD", 3, 5, ReadWrite, "Destination Address Modulo">,
      Field<"SSIZE", 8, 3, ReadWrite, "Source data transfer size", [
        Enum<"SSIZE_0", 0, "8-bit">,
        Enum<"SSIZE_1", 1, "16-bit">,
        Enum<"SSIZE_2", 2, "32-bit">,
        Enum<"SSIZE_3", 3, "64-bit">,
        Enum<"SSIZE_5", 5, "32-byte burst (4 beats of 64 bits)">,
      ]>,
      Field<"SMOD", 11, 5, ReadWrite, "Source Address Modulo", [
        Enum<"SMOD_0", 0, "Source address modulo feature is disabled">,
        Enum<"SMOD_1", 1, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_2", 2, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_3", 3, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_4", 4, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_5", 5, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_6", 6, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_7", 7, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_8", 8, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_9", 9, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
      ]>,
    ], "TCD Transfer Attributes">,
    Register<"TCD20_NBYTES_MLNO", 0x1288, 32, [
      Field<"NBYTES", 0, 32, ReadWrite, "Minor Byte Transfer Count">,
    ], "TCD Minor Byte Count (Minor Loop Mapping Disabled)">,
    Register<"TCD20_NBYTES_MLOFFNO", 0x1288, 32, [
      Field<"NBYTES", 0, 30, ReadWrite, "Minor Byte Transfer Count">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping Enabled and Offset Disabled)">,
    Register<"TCD20_NBYTES_MLOFFYES", 0x1288, 32, [
      Field<"NBYTES", 0, 10, ReadWrite, "Minor Byte Transfer Count">,
      Field<"MLOFF", 10, 20, ReadWrite, "If SMLOE or DMLOE is set, this field represents a sign-extended offset applied to the source or destination address to form the next-state value after the minor loop completes.">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping and Offset Enabled)">,
    Register<"TCD20_SLAST", 0x128c, 32, [
      Field<"SLAST", 0, 32, ReadWrite, "Last Source Address Adjustment">,
    ], "TCD Last Source Address Adjustment">,
    Register<"TCD20_DADDR", 0x1290, 32, [
      Field<"DADDR", 0, 32, ReadWrite, "Destination Address">,
    ], "TCD Destination Address">,
    Register<"TCD20_DOFF", 0x1294, 16, [
      Field<"DOFF", 0, 16, ReadWrite, "Destination Address Signed Offset">,
    ], "TCD Signed Destination Address Offset">,
    Register<"TCD20_CITER_ELINKNO", 0x1296, 16, [
      Field<"CITER", 0, 15, ReadWrite, "Current Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD20_CITER_ELINKYES", 0x1296, 16, [
      Field<"CITER", 0, 9, ReadWrite, "Current Major Iteration Count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Minor Loop Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD20_DLASTSGA", 0x1298, 32, [
      Field<"DLASTSGA", 0, 32, ReadWrite, "DLASTSGA">,
    ], "TCD Last Destination Address Adjustment/Scatter Gather Address">,
    Register<"TCD20_CSR", 0x129c, 16, [
      Field<"START", 0, 1, ReadWrite, "Channel Start", [
        Enum<"START_0", 0, "The channel is not explicitly started.">,
        Enum<"START_1", 1, "The channel is explicitly started via a software initiated service request.">,
      ]>,
      Field<"INTMAJOR", 1, 1, ReadWrite, "Enable an interrupt when major iteration count completes.", [
        Enum<"INTMAJOR_0", 0, "The end-of-major loop interrupt is disabled.">,
        Enum<"INTMAJOR_1", 1, "The end-of-major loop interrupt is enabled.">,
      ]>,
      Field<"INTHALF", 2, 1, ReadWrite, "Enable an interrupt when major counter is half complete.", [
        Enum<"INTHALF_0", 0, "The half-point interrupt is disabled.">,
        Enum<"INTHALF_1", 1, "The half-point interrupt is enabled.">,
      ]>,
      Field<"DREQ", 3, 1, ReadWrite, "Disable Request", [
        Enum<"DREQ_0", 0, "The channel's ERQ bit is not affected.">,
        Enum<"DREQ_1", 1, "The channel's ERQ bit is cleared when the major loop is complete.">,
      ]>,
      Field<"ESG", 4, 1, ReadWrite, "Enable Scatter/Gather Processing", [
        Enum<"ESG_0", 0, "The current channel's TCD is normal format.">,
        Enum<"ESG_1", 1, "The current channel's TCD specifies a scatter gather format. The DLASTSGA field provides a memory pointer to the next TCD to be loaded into this channel after the major loop completes its execution.">,
      ]>,
      Field<"MAJORELINK", 5, 1, ReadWrite, "Enable channel-to-channel linking on major loop complete", [
        Enum<"MAJORELINK_0", 0, "The channel-to-channel linking is disabled.">,
        Enum<"MAJORELINK_1", 1, "The channel-to-channel linking is enabled.">,
      ]>,
      Field<"ACTIVE", 6, 1, Read, "Channel Active">,
      Field<"DONE", 7, 1, ReadWriteZeroToClear, "Channel Done">,
      Field<"MAJORLINKCH", 8, 5, ReadWrite, "Major Loop Link Channel Number">,
      Field<"BWC", 14, 2, ReadWrite, "Bandwidth Control", [
        Enum<"BWC_0", 0, "No eDMA engine stalls.">,
        Enum<"BWC_2", 2, "eDMA engine stalls for 4 cycles after each R/W.">,
        Enum<"BWC_3", 3, "eDMA engine stalls for 8 cycles after each R/W.">,
      ]>,
    ], "TCD Control and Status">,
    Register<"TCD20_BITER_ELINKNO", 0x129e, 16, [
      Field<"BITER", 0, 15, ReadWrite, "Starting Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD20_BITER_ELINKYES", 0x129e, 16, [
      Field<"BITER", 0, 9, ReadWrite, "Starting major iteration count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD21_SADDR", 0x12a0, 32, [
      Field<"SADDR", 0, 32, ReadWrite, "Source Address">,
    ], "TCD Source Address">,
    Register<"TCD21_SOFF", 0x12a4, 16, [
      Field<"SOFF", 0, 16, ReadWrite, "Source address signed offset">,
    ], "TCD Signed Source Address Offset">,
    Register<"TCD21_ATTR", 0x12a6, 16, [
      Field<"DSIZE", 0, 3, ReadWrite, "Destination data transfer size">,
      Field<"DMOD", 3, 5, ReadWrite, "Destination Address Modulo">,
      Field<"SSIZE", 8, 3, ReadWrite, "Source data transfer size", [
        Enum<"SSIZE_0", 0, "8-bit">,
        Enum<"SSIZE_1", 1, "16-bit">,
        Enum<"SSIZE_2", 2, "32-bit">,
        Enum<"SSIZE_3", 3, "64-bit">,
        Enum<"SSIZE_5", 5, "32-byte burst (4 beats of 64 bits)">,
      ]>,
      Field<"SMOD", 11, 5, ReadWrite, "Source Address Modulo", [
        Enum<"SMOD_0", 0, "Source address modulo feature is disabled">,
        Enum<"SMOD_1", 1, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_2", 2, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_3", 3, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_4", 4, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_5", 5, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_6", 6, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_7", 7, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_8", 8, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_9", 9, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
      ]>,
    ], "TCD Transfer Attributes">,
    Register<"TCD21_NBYTES_MLNO", 0x12a8, 32, [
      Field<"NBYTES", 0, 32, ReadWrite, "Minor Byte Transfer Count">,
    ], "TCD Minor Byte Count (Minor Loop Mapping Disabled)">,
    Register<"TCD21_NBYTES_MLOFFNO", 0x12a8, 32, [
      Field<"NBYTES", 0, 30, ReadWrite, "Minor Byte Transfer Count">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping Enabled and Offset Disabled)">,
    Register<"TCD21_NBYTES_MLOFFYES", 0x12a8, 32, [
      Field<"NBYTES", 0, 10, ReadWrite, "Minor Byte Transfer Count">,
      Field<"MLOFF", 10, 20, ReadWrite, "If SMLOE or DMLOE is set, this field represents a sign-extended offset applied to the source or destination address to form the next-state value after the minor loop completes.">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping and Offset Enabled)">,
    Register<"TCD21_SLAST", 0x12ac, 32, [
      Field<"SLAST", 0, 32, ReadWrite, "Last Source Address Adjustment">,
    ], "TCD Last Source Address Adjustment">,
    Register<"TCD21_DADDR", 0x12b0, 32, [
      Field<"DADDR", 0, 32, ReadWrite, "Destination Address">,
    ], "TCD Destination Address">,
    Register<"TCD21_DOFF", 0x12b4, 16, [
      Field<"DOFF", 0, 16, ReadWrite, "Destination Address Signed Offset">,
    ], "TCD Signed Destination Address Offset">,
    Register<"TCD21_CITER_ELINKNO", 0x12b6, 16, [
      Field<"CITER", 0, 15, ReadWrite, "Current Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD21_CITER_ELINKYES", 0x12b6, 16, [
      Field<"CITER", 0, 9, ReadWrite, "Current Major Iteration Count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Minor Loop Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD21_DLASTSGA", 0x12b8, 32, [
      Field<"DLASTSGA", 0, 32, ReadWrite, "DLASTSGA">,
    ], "TCD Last Destination Address Adjustment/Scatter Gather Address">,
    Register<"TCD21_CSR", 0x12bc, 16, [
      Field<"START", 0, 1, ReadWrite, "Channel Start", [
        Enum<"START_0", 0, "The channel is not explicitly started.">,
        Enum<"START_1", 1, "The channel is explicitly started via a software initiated service request.">,
      ]>,
      Field<"INTMAJOR", 1, 1, ReadWrite, "Enable an interrupt when major iteration count completes.", [
        Enum<"INTMAJOR_0", 0, "The end-of-major loop interrupt is disabled.">,
        Enum<"INTMAJOR_1", 1, "The end-of-major loop interrupt is enabled.">,
      ]>,
      Field<"INTHALF", 2, 1, ReadWrite, "Enable an interrupt when major counter is half complete.", [
        Enum<"INTHALF_0", 0, "The half-point interrupt is disabled.">,
        Enum<"INTHALF_1", 1, "The half-point interrupt is enabled.">,
      ]>,
      Field<"DREQ", 3, 1, ReadWrite, "Disable Request", [
        Enum<"DREQ_0", 0, "The channel's ERQ bit is not affected.">,
        Enum<"DREQ_1", 1, "The channel's ERQ bit is cleared when the major loop is complete.">,
      ]>,
      Field<"ESG", 4, 1, ReadWrite, "Enable Scatter/Gather Processing", [
        Enum<"ESG_0", 0, "The current channel's TCD is normal format.">,
        Enum<"ESG_1", 1, "The current channel's TCD specifies a scatter gather format. The DLASTSGA field provides a memory pointer to the next TCD to be loaded into this channel after the major loop completes its execution.">,
      ]>,
      Field<"MAJORELINK", 5, 1, ReadWrite, "Enable channel-to-channel linking on major loop complete", [
        Enum<"MAJORELINK_0", 0, "The channel-to-channel linking is disabled.">,
        Enum<"MAJORELINK_1", 1, "The channel-to-channel linking is enabled.">,
      ]>,
      Field<"ACTIVE", 6, 1, Read, "Channel Active">,
      Field<"DONE", 7, 1, ReadWriteZeroToClear, "Channel Done">,
      Field<"MAJORLINKCH", 8, 5, ReadWrite, "Major Loop Link Channel Number">,
      Field<"BWC", 14, 2, ReadWrite, "Bandwidth Control", [
        Enum<"BWC_0", 0, "No eDMA engine stalls.">,
        Enum<"BWC_2", 2, "eDMA engine stalls for 4 cycles after each R/W.">,
        Enum<"BWC_3", 3, "eDMA engine stalls for 8 cycles after each R/W.">,
      ]>,
    ], "TCD Control and Status">,
    Register<"TCD21_BITER_ELINKNO", 0x12be, 16, [
      Field<"BITER", 0, 15, ReadWrite, "Starting Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD21_BITER_ELINKYES", 0x12be, 16, [
      Field<"BITER", 0, 9, ReadWrite, "Starting major iteration count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD22_SADDR", 0x12c0, 32, [
      Field<"SADDR", 0, 32, ReadWrite, "Source Address">,
    ], "TCD Source Address">,
    Register<"TCD22_SOFF", 0x12c4, 16, [
      Field<"SOFF", 0, 16, ReadWrite, "Source address signed offset">,
    ], "TCD Signed Source Address Offset">,
    Register<"TCD22_ATTR", 0x12c6, 16, [
      Field<"DSIZE", 0, 3, ReadWrite, "Destination data transfer size">,
      Field<"DMOD", 3, 5, ReadWrite, "Destination Address Modulo">,
      Field<"SSIZE", 8, 3, ReadWrite, "Source data transfer size", [
        Enum<"SSIZE_0", 0, "8-bit">,
        Enum<"SSIZE_1", 1, "16-bit">,
        Enum<"SSIZE_2", 2, "32-bit">,
        Enum<"SSIZE_3", 3, "64-bit">,
        Enum<"SSIZE_5", 5, "32-byte burst (4 beats of 64 bits)">,
      ]>,
      Field<"SMOD", 11, 5, ReadWrite, "Source Address Modulo", [
        Enum<"SMOD_0", 0, "Source address modulo feature is disabled">,
        Enum<"SMOD_1", 1, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_2", 2, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_3", 3, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_4", 4, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_5", 5, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_6", 6, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_7", 7, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_8", 8, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_9", 9, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
      ]>,
    ], "TCD Transfer Attributes">,
    Register<"TCD22_NBYTES_MLNO", 0x12c8, 32, [
      Field<"NBYTES", 0, 32, ReadWrite, "Minor Byte Transfer Count">,
    ], "TCD Minor Byte Count (Minor Loop Mapping Disabled)">,
    Register<"TCD22_NBYTES_MLOFFNO", 0x12c8, 32, [
      Field<"NBYTES", 0, 30, ReadWrite, "Minor Byte Transfer Count">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping Enabled and Offset Disabled)">,
    Register<"TCD22_NBYTES_MLOFFYES", 0x12c8, 32, [
      Field<"NBYTES", 0, 10, ReadWrite, "Minor Byte Transfer Count">,
      Field<"MLOFF", 10, 20, ReadWrite, "If SMLOE or DMLOE is set, this field represents a sign-extended offset applied to the source or destination address to form the next-state value after the minor loop completes.">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping and Offset Enabled)">,
    Register<"TCD22_SLAST", 0x12cc, 32, [
      Field<"SLAST", 0, 32, ReadWrite, "Last Source Address Adjustment">,
    ], "TCD Last Source Address Adjustment">,
    Register<"TCD22_DADDR", 0x12d0, 32, [
      Field<"DADDR", 0, 32, ReadWrite, "Destination Address">,
    ], "TCD Destination Address">,
    Register<"TCD22_DOFF", 0x12d4, 16, [
      Field<"DOFF", 0, 16, ReadWrite, "Destination Address Signed Offset">,
    ], "TCD Signed Destination Address Offset">,
    Register<"TCD22_CITER_ELINKNO", 0x12d6, 16, [
      Field<"CITER", 0, 15, ReadWrite, "Current Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD22_CITER_ELINKYES", 0x12d6, 16, [
      Field<"CITER", 0, 9, ReadWrite, "Current Major Iteration Count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Minor Loop Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD22_DLASTSGA", 0x12d8, 32, [
      Field<"DLASTSGA", 0, 32, ReadWrite, "DLASTSGA">,
    ], "TCD Last Destination Address Adjustment/Scatter Gather Address">,
    Register<"TCD22_CSR", 0x12dc, 16, [
      Field<"START", 0, 1, ReadWrite, "Channel Start", [
        Enum<"START_0", 0, "The channel is not explicitly started.">,
        Enum<"START_1", 1, "The channel is explicitly started via a software initiated service request.">,
      ]>,
      Field<"INTMAJOR", 1, 1, ReadWrite, "Enable an interrupt when major iteration count completes.", [
        Enum<"INTMAJOR_0", 0, "The end-of-major loop interrupt is disabled.">,
        Enum<"INTMAJOR_1", 1, "The end-of-major loop interrupt is enabled.">,
      ]>,
      Field<"INTHALF", 2, 1, ReadWrite, "Enable an interrupt when major counter is half complete.", [
        Enum<"INTHALF_0", 0, "The half-point interrupt is disabled.">,
        Enum<"INTHALF_1", 1, "The half-point interrupt is enabled.">,
      ]>,
      Field<"DREQ", 3, 1, ReadWrite, "Disable Request", [
        Enum<"DREQ_0", 0, "The channel's ERQ bit is not affected.">,
        Enum<"DREQ_1", 1, "The channel's ERQ bit is cleared when the major loop is complete.">,
      ]>,
      Field<"ESG", 4, 1, ReadWrite, "Enable Scatter/Gather Processing", [
        Enum<"ESG_0", 0, "The current channel's TCD is normal format.">,
        Enum<"ESG_1", 1, "The current channel's TCD specifies a scatter gather format. The DLASTSGA field provides a memory pointer to the next TCD to be loaded into this channel after the major loop completes its execution.">,
      ]>,
      Field<"MAJORELINK", 5, 1, ReadWrite, "Enable channel-to-channel linking on major loop complete", [
        Enum<"MAJORELINK_0", 0, "The channel-to-channel linking is disabled.">,
        Enum<"MAJORELINK_1", 1, "The channel-to-channel linking is enabled.">,
      ]>,
      Field<"ACTIVE", 6, 1, Read, "Channel Active">,
      Field<"DONE", 7, 1, ReadWriteZeroToClear, "Channel Done">,
      Field<"MAJORLINKCH", 8, 5, ReadWrite, "Major Loop Link Channel Number">,
      Field<"BWC", 14, 2, ReadWrite, "Bandwidth Control", [
        Enum<"BWC_0", 0, "No eDMA engine stalls.">,
        Enum<"BWC_2", 2, "eDMA engine stalls for 4 cycles after each R/W.">,
        Enum<"BWC_3", 3, "eDMA engine stalls for 8 cycles after each R/W.">,
      ]>,
    ], "TCD Control and Status">,
    Register<"TCD22_BITER_ELINKNO", 0x12de, 16, [
      Field<"BITER", 0, 15, ReadWrite, "Starting Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD22_BITER_ELINKYES", 0x12de, 16, [
      Field<"BITER", 0, 9, ReadWrite, "Starting major iteration count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD23_SADDR", 0x12e0, 32, [
      Field<"SADDR", 0, 32, ReadWrite, "Source Address">,
    ], "TCD Source Address">,
    Register<"TCD23_SOFF", 0x12e4, 16, [
      Field<"SOFF", 0, 16, ReadWrite, "Source address signed offset">,
    ], "TCD Signed Source Address Offset">,
    Register<"TCD23_ATTR", 0x12e6, 16, [
      Field<"DSIZE", 0, 3, ReadWrite, "Destination data transfer size">,
      Field<"DMOD", 3, 5, ReadWrite, "Destination Address Modulo">,
      Field<"SSIZE", 8, 3, ReadWrite, "Source data transfer size", [
        Enum<"SSIZE_0", 0, "8-bit">,
        Enum<"SSIZE_1", 1, "16-bit">,
        Enum<"SSIZE_2", 2, "32-bit">,
        Enum<"SSIZE_3", 3, "64-bit">,
        Enum<"SSIZE_5", 5, "32-byte burst (4 beats of 64 bits)">,
      ]>,
      Field<"SMOD", 11, 5, ReadWrite, "Source Address Modulo", [
        Enum<"SMOD_0", 0, "Source address modulo feature is disabled">,
        Enum<"SMOD_1", 1, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_2", 2, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_3", 3, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_4", 4, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_5", 5, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_6", 6, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_7", 7, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_8", 8, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_9", 9, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
      ]>,
    ], "TCD Transfer Attributes">,
    Register<"TCD23_NBYTES_MLNO", 0x12e8, 32, [
      Field<"NBYTES", 0, 32, ReadWrite, "Minor Byte Transfer Count">,
    ], "TCD Minor Byte Count (Minor Loop Mapping Disabled)">,
    Register<"TCD23_NBYTES_MLOFFNO", 0x12e8, 32, [
      Field<"NBYTES", 0, 30, ReadWrite, "Minor Byte Transfer Count">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping Enabled and Offset Disabled)">,
    Register<"TCD23_NBYTES_MLOFFYES", 0x12e8, 32, [
      Field<"NBYTES", 0, 10, ReadWrite, "Minor Byte Transfer Count">,
      Field<"MLOFF", 10, 20, ReadWrite, "If SMLOE or DMLOE is set, this field represents a sign-extended offset applied to the source or destination address to form the next-state value after the minor loop completes.">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping and Offset Enabled)">,
    Register<"TCD23_SLAST", 0x12ec, 32, [
      Field<"SLAST", 0, 32, ReadWrite, "Last Source Address Adjustment">,
    ], "TCD Last Source Address Adjustment">,
    Register<"TCD23_DADDR", 0x12f0, 32, [
      Field<"DADDR", 0, 32, ReadWrite, "Destination Address">,
    ], "TCD Destination Address">,
    Register<"TCD23_DOFF", 0x12f4, 16, [
      Field<"DOFF", 0, 16, ReadWrite, "Destination Address Signed Offset">,
    ], "TCD Signed Destination Address Offset">,
    Register<"TCD23_CITER_ELINKNO", 0x12f6, 16, [
      Field<"CITER", 0, 15, ReadWrite, "Current Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD23_CITER_ELINKYES", 0x12f6, 16, [
      Field<"CITER", 0, 9, ReadWrite, "Current Major Iteration Count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Minor Loop Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD23_DLASTSGA", 0x12f8, 32, [
      Field<"DLASTSGA", 0, 32, ReadWrite, "DLASTSGA">,
    ], "TCD Last Destination Address Adjustment/Scatter Gather Address">,
    Register<"TCD23_CSR", 0x12fc, 16, [
      Field<"START", 0, 1, ReadWrite, "Channel Start", [
        Enum<"START_0", 0, "The channel is not explicitly started.">,
        Enum<"START_1", 1, "The channel is explicitly started via a software initiated service request.">,
      ]>,
      Field<"INTMAJOR", 1, 1, ReadWrite, "Enable an interrupt when major iteration count completes.", [
        Enum<"INTMAJOR_0", 0, "The end-of-major loop interrupt is disabled.">,
        Enum<"INTMAJOR_1", 1, "The end-of-major loop interrupt is enabled.">,
      ]>,
      Field<"INTHALF", 2, 1, ReadWrite, "Enable an interrupt when major counter is half complete.", [
        Enum<"INTHALF_0", 0, "The half-point interrupt is disabled.">,
        Enum<"INTHALF_1", 1, "The half-point interrupt is enabled.">,
      ]>,
      Field<"DREQ", 3, 1, ReadWrite, "Disable Request", [
        Enum<"DREQ_0", 0, "The channel's ERQ bit is not affected.">,
        Enum<"DREQ_1", 1, "The channel's ERQ bit is cleared when the major loop is complete.">,
      ]>,
      Field<"ESG", 4, 1, ReadWrite, "Enable Scatter/Gather Processing", [
        Enum<"ESG_0", 0, "The current channel's TCD is normal format.">,
        Enum<"ESG_1", 1, "The current channel's TCD specifies a scatter gather format. The DLASTSGA field provides a memory pointer to the next TCD to be loaded into this channel after the major loop completes its execution.">,
      ]>,
      Field<"MAJORELINK", 5, 1, ReadWrite, "Enable channel-to-channel linking on major loop complete", [
        Enum<"MAJORELINK_0", 0, "The channel-to-channel linking is disabled.">,
        Enum<"MAJORELINK_1", 1, "The channel-to-channel linking is enabled.">,
      ]>,
      Field<"ACTIVE", 6, 1, Read, "Channel Active">,
      Field<"DONE", 7, 1, ReadWriteZeroToClear, "Channel Done">,
      Field<"MAJORLINKCH", 8, 5, ReadWrite, "Major Loop Link Channel Number">,
      Field<"BWC", 14, 2, ReadWrite, "Bandwidth Control", [
        Enum<"BWC_0", 0, "No eDMA engine stalls.">,
        Enum<"BWC_2", 2, "eDMA engine stalls for 4 cycles after each R/W.">,
        Enum<"BWC_3", 3, "eDMA engine stalls for 8 cycles after each R/W.">,
      ]>,
    ], "TCD Control and Status">,
    Register<"TCD23_BITER_ELINKNO", 0x12fe, 16, [
      Field<"BITER", 0, 15, ReadWrite, "Starting Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD23_BITER_ELINKYES", 0x12fe, 16, [
      Field<"BITER", 0, 9, ReadWrite, "Starting major iteration count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD24_SADDR", 0x1300, 32, [
      Field<"SADDR", 0, 32, ReadWrite, "Source Address">,
    ], "TCD Source Address">,
    Register<"TCD24_SOFF", 0x1304, 16, [
      Field<"SOFF", 0, 16, ReadWrite, "Source address signed offset">,
    ], "TCD Signed Source Address Offset">,
    Register<"TCD24_ATTR", 0x1306, 16, [
      Field<"DSIZE", 0, 3, ReadWrite, "Destination data transfer size">,
      Field<"DMOD", 3, 5, ReadWrite, "Destination Address Modulo">,
      Field<"SSIZE", 8, 3, ReadWrite, "Source data transfer size", [
        Enum<"SSIZE_0", 0, "8-bit">,
        Enum<"SSIZE_1", 1, "16-bit">,
        Enum<"SSIZE_2", 2, "32-bit">,
        Enum<"SSIZE_3", 3, "64-bit">,
        Enum<"SSIZE_5", 5, "32-byte burst (4 beats of 64 bits)">,
      ]>,
      Field<"SMOD", 11, 5, ReadWrite, "Source Address Modulo", [
        Enum<"SMOD_0", 0, "Source address modulo feature is disabled">,
        Enum<"SMOD_1", 1, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_2", 2, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_3", 3, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_4", 4, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_5", 5, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_6", 6, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_7", 7, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_8", 8, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_9", 9, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
      ]>,
    ], "TCD Transfer Attributes">,
    Register<"TCD24_NBYTES_MLNO", 0x1308, 32, [
      Field<"NBYTES", 0, 32, ReadWrite, "Minor Byte Transfer Count">,
    ], "TCD Minor Byte Count (Minor Loop Mapping Disabled)">,
    Register<"TCD24_NBYTES_MLOFFNO", 0x1308, 32, [
      Field<"NBYTES", 0, 30, ReadWrite, "Minor Byte Transfer Count">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping Enabled and Offset Disabled)">,
    Register<"TCD24_NBYTES_MLOFFYES", 0x1308, 32, [
      Field<"NBYTES", 0, 10, ReadWrite, "Minor Byte Transfer Count">,
      Field<"MLOFF", 10, 20, ReadWrite, "If SMLOE or DMLOE is set, this field represents a sign-extended offset applied to the source or destination address to form the next-state value after the minor loop completes.">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping and Offset Enabled)">,
    Register<"TCD24_SLAST", 0x130c, 32, [
      Field<"SLAST", 0, 32, ReadWrite, "Last Source Address Adjustment">,
    ], "TCD Last Source Address Adjustment">,
    Register<"TCD24_DADDR", 0x1310, 32, [
      Field<"DADDR", 0, 32, ReadWrite, "Destination Address">,
    ], "TCD Destination Address">,
    Register<"TCD24_DOFF", 0x1314, 16, [
      Field<"DOFF", 0, 16, ReadWrite, "Destination Address Signed Offset">,
    ], "TCD Signed Destination Address Offset">,
    Register<"TCD24_CITER_ELINKNO", 0x1316, 16, [
      Field<"CITER", 0, 15, ReadWrite, "Current Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD24_CITER_ELINKYES", 0x1316, 16, [
      Field<"CITER", 0, 9, ReadWrite, "Current Major Iteration Count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Minor Loop Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD24_DLASTSGA", 0x1318, 32, [
      Field<"DLASTSGA", 0, 32, ReadWrite, "DLASTSGA">,
    ], "TCD Last Destination Address Adjustment/Scatter Gather Address">,
    Register<"TCD24_CSR", 0x131c, 16, [
      Field<"START", 0, 1, ReadWrite, "Channel Start", [
        Enum<"START_0", 0, "The channel is not explicitly started.">,
        Enum<"START_1", 1, "The channel is explicitly started via a software initiated service request.">,
      ]>,
      Field<"INTMAJOR", 1, 1, ReadWrite, "Enable an interrupt when major iteration count completes.", [
        Enum<"INTMAJOR_0", 0, "The end-of-major loop interrupt is disabled.">,
        Enum<"INTMAJOR_1", 1, "The end-of-major loop interrupt is enabled.">,
      ]>,
      Field<"INTHALF", 2, 1, ReadWrite, "Enable an interrupt when major counter is half complete.", [
        Enum<"INTHALF_0", 0, "The half-point interrupt is disabled.">,
        Enum<"INTHALF_1", 1, "The half-point interrupt is enabled.">,
      ]>,
      Field<"DREQ", 3, 1, ReadWrite, "Disable Request", [
        Enum<"DREQ_0", 0, "The channel's ERQ bit is not affected.">,
        Enum<"DREQ_1", 1, "The channel's ERQ bit is cleared when the major loop is complete.">,
      ]>,
      Field<"ESG", 4, 1, ReadWrite, "Enable Scatter/Gather Processing", [
        Enum<"ESG_0", 0, "The current channel's TCD is normal format.">,
        Enum<"ESG_1", 1, "The current channel's TCD specifies a scatter gather format. The DLASTSGA field provides a memory pointer to the next TCD to be loaded into this channel after the major loop completes its execution.">,
      ]>,
      Field<"MAJORELINK", 5, 1, ReadWrite, "Enable channel-to-channel linking on major loop complete", [
        Enum<"MAJORELINK_0", 0, "The channel-to-channel linking is disabled.">,
        Enum<"MAJORELINK_1", 1, "The channel-to-channel linking is enabled.">,
      ]>,
      Field<"ACTIVE", 6, 1, Read, "Channel Active">,
      Field<"DONE", 7, 1, ReadWriteZeroToClear, "Channel Done">,
      Field<"MAJORLINKCH", 8, 5, ReadWrite, "Major Loop Link Channel Number">,
      Field<"BWC", 14, 2, ReadWrite, "Bandwidth Control", [
        Enum<"BWC_0", 0, "No eDMA engine stalls.">,
        Enum<"BWC_2", 2, "eDMA engine stalls for 4 cycles after each R/W.">,
        Enum<"BWC_3", 3, "eDMA engine stalls for 8 cycles after each R/W.">,
      ]>,
    ], "TCD Control and Status">,
    Register<"TCD24_BITER_ELINKNO", 0x131e, 16, [
      Field<"BITER", 0, 15, ReadWrite, "Starting Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD24_BITER_ELINKYES", 0x131e, 16, [
      Field<"BITER", 0, 9, ReadWrite, "Starting major iteration count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD25_SADDR", 0x1320, 32, [
      Field<"SADDR", 0, 32, ReadWrite, "Source Address">,
    ], "TCD Source Address">,
    Register<"TCD25_SOFF", 0x1324, 16, [
      Field<"SOFF", 0, 16, ReadWrite, "Source address signed offset">,
    ], "TCD Signed Source Address Offset">,
    Register<"TCD25_ATTR", 0x1326, 16, [
      Field<"DSIZE", 0, 3, ReadWrite, "Destination data transfer size">,
      Field<"DMOD", 3, 5, ReadWrite, "Destination Address Modulo">,
      Field<"SSIZE", 8, 3, ReadWrite, "Source data transfer size", [
        Enum<"SSIZE_0", 0, "8-bit">,
        Enum<"SSIZE_1", 1, "16-bit">,
        Enum<"SSIZE_2", 2, "32-bit">,
        Enum<"SSIZE_3", 3, "64-bit">,
        Enum<"SSIZE_5", 5, "32-byte burst (4 beats of 64 bits)">,
      ]>,
      Field<"SMOD", 11, 5, ReadWrite, "Source Address Modulo", [
        Enum<"SMOD_0", 0, "Source address modulo feature is disabled">,
        Enum<"SMOD_1", 1, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_2", 2, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_3", 3, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_4", 4, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_5", 5, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_6", 6, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_7", 7, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_8", 8, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_9", 9, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
      ]>,
    ], "TCD Transfer Attributes">,
    Register<"TCD25_NBYTES_MLNO", 0x1328, 32, [
      Field<"NBYTES", 0, 32, ReadWrite, "Minor Byte Transfer Count">,
    ], "TCD Minor Byte Count (Minor Loop Mapping Disabled)">,
    Register<"TCD25_NBYTES_MLOFFNO", 0x1328, 32, [
      Field<"NBYTES", 0, 30, ReadWrite, "Minor Byte Transfer Count">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping Enabled and Offset Disabled)">,
    Register<"TCD25_NBYTES_MLOFFYES", 0x1328, 32, [
      Field<"NBYTES", 0, 10, ReadWrite, "Minor Byte Transfer Count">,
      Field<"MLOFF", 10, 20, ReadWrite, "If SMLOE or DMLOE is set, this field represents a sign-extended offset applied to the source or destination address to form the next-state value after the minor loop completes.">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping and Offset Enabled)">,
    Register<"TCD25_SLAST", 0x132c, 32, [
      Field<"SLAST", 0, 32, ReadWrite, "Last Source Address Adjustment">,
    ], "TCD Last Source Address Adjustment">,
    Register<"TCD25_DADDR", 0x1330, 32, [
      Field<"DADDR", 0, 32, ReadWrite, "Destination Address">,
    ], "TCD Destination Address">,
    Register<"TCD25_DOFF", 0x1334, 16, [
      Field<"DOFF", 0, 16, ReadWrite, "Destination Address Signed Offset">,
    ], "TCD Signed Destination Address Offset">,
    Register<"TCD25_CITER_ELINKNO", 0x1336, 16, [
      Field<"CITER", 0, 15, ReadWrite, "Current Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD25_CITER_ELINKYES", 0x1336, 16, [
      Field<"CITER", 0, 9, ReadWrite, "Current Major Iteration Count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Minor Loop Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD25_DLASTSGA", 0x1338, 32, [
      Field<"DLASTSGA", 0, 32, ReadWrite, "DLASTSGA">,
    ], "TCD Last Destination Address Adjustment/Scatter Gather Address">,
    Register<"TCD25_CSR", 0x133c, 16, [
      Field<"START", 0, 1, ReadWrite, "Channel Start", [
        Enum<"START_0", 0, "The channel is not explicitly started.">,
        Enum<"START_1", 1, "The channel is explicitly started via a software initiated service request.">,
      ]>,
      Field<"INTMAJOR", 1, 1, ReadWrite, "Enable an interrupt when major iteration count completes.", [
        Enum<"INTMAJOR_0", 0, "The end-of-major loop interrupt is disabled.">,
        Enum<"INTMAJOR_1", 1, "The end-of-major loop interrupt is enabled.">,
      ]>,
      Field<"INTHALF", 2, 1, ReadWrite, "Enable an interrupt when major counter is half complete.", [
        Enum<"INTHALF_0", 0, "The half-point interrupt is disabled.">,
        Enum<"INTHALF_1", 1, "The half-point interrupt is enabled.">,
      ]>,
      Field<"DREQ", 3, 1, ReadWrite, "Disable Request", [
        Enum<"DREQ_0", 0, "The channel's ERQ bit is not affected.">,
        Enum<"DREQ_1", 1, "The channel's ERQ bit is cleared when the major loop is complete.">,
      ]>,
      Field<"ESG", 4, 1, ReadWrite, "Enable Scatter/Gather Processing", [
        Enum<"ESG_0", 0, "The current channel's TCD is normal format.">,
        Enum<"ESG_1", 1, "The current channel's TCD specifies a scatter gather format. The DLASTSGA field provides a memory pointer to the next TCD to be loaded into this channel after the major loop completes its execution.">,
      ]>,
      Field<"MAJORELINK", 5, 1, ReadWrite, "Enable channel-to-channel linking on major loop complete", [
        Enum<"MAJORELINK_0", 0, "The channel-to-channel linking is disabled.">,
        Enum<"MAJORELINK_1", 1, "The channel-to-channel linking is enabled.">,
      ]>,
      Field<"ACTIVE", 6, 1, Read, "Channel Active">,
      Field<"DONE", 7, 1, ReadWriteZeroToClear, "Channel Done">,
      Field<"MAJORLINKCH", 8, 5, ReadWrite, "Major Loop Link Channel Number">,
      Field<"BWC", 14, 2, ReadWrite, "Bandwidth Control", [
        Enum<"BWC_0", 0, "No eDMA engine stalls.">,
        Enum<"BWC_2", 2, "eDMA engine stalls for 4 cycles after each R/W.">,
        Enum<"BWC_3", 3, "eDMA engine stalls for 8 cycles after each R/W.">,
      ]>,
    ], "TCD Control and Status">,
    Register<"TCD25_BITER_ELINKNO", 0x133e, 16, [
      Field<"BITER", 0, 15, ReadWrite, "Starting Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD25_BITER_ELINKYES", 0x133e, 16, [
      Field<"BITER", 0, 9, ReadWrite, "Starting major iteration count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD26_SADDR", 0x1340, 32, [
      Field<"SADDR", 0, 32, ReadWrite, "Source Address">,
    ], "TCD Source Address">,
    Register<"TCD26_SOFF", 0x1344, 16, [
      Field<"SOFF", 0, 16, ReadWrite, "Source address signed offset">,
    ], "TCD Signed Source Address Offset">,
    Register<"TCD26_ATTR", 0x1346, 16, [
      Field<"DSIZE", 0, 3, ReadWrite, "Destination data transfer size">,
      Field<"DMOD", 3, 5, ReadWrite, "Destination Address Modulo">,
      Field<"SSIZE", 8, 3, ReadWrite, "Source data transfer size", [
        Enum<"SSIZE_0", 0, "8-bit">,
        Enum<"SSIZE_1", 1, "16-bit">,
        Enum<"SSIZE_2", 2, "32-bit">,
        Enum<"SSIZE_3", 3, "64-bit">,
        Enum<"SSIZE_5", 5, "32-byte burst (4 beats of 64 bits)">,
      ]>,
      Field<"SMOD", 11, 5, ReadWrite, "Source Address Modulo", [
        Enum<"SMOD_0", 0, "Source address modulo feature is disabled">,
        Enum<"SMOD_1", 1, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_2", 2, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_3", 3, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_4", 4, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_5", 5, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_6", 6, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_7", 7, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_8", 8, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_9", 9, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
      ]>,
    ], "TCD Transfer Attributes">,
    Register<"TCD26_NBYTES_MLNO", 0x1348, 32, [
      Field<"NBYTES", 0, 32, ReadWrite, "Minor Byte Transfer Count">,
    ], "TCD Minor Byte Count (Minor Loop Mapping Disabled)">,
    Register<"TCD26_NBYTES_MLOFFNO", 0x1348, 32, [
      Field<"NBYTES", 0, 30, ReadWrite, "Minor Byte Transfer Count">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping Enabled and Offset Disabled)">,
    Register<"TCD26_NBYTES_MLOFFYES", 0x1348, 32, [
      Field<"NBYTES", 0, 10, ReadWrite, "Minor Byte Transfer Count">,
      Field<"MLOFF", 10, 20, ReadWrite, "If SMLOE or DMLOE is set, this field represents a sign-extended offset applied to the source or destination address to form the next-state value after the minor loop completes.">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping and Offset Enabled)">,
    Register<"TCD26_SLAST", 0x134c, 32, [
      Field<"SLAST", 0, 32, ReadWrite, "Last Source Address Adjustment">,
    ], "TCD Last Source Address Adjustment">,
    Register<"TCD26_DADDR", 0x1350, 32, [
      Field<"DADDR", 0, 32, ReadWrite, "Destination Address">,
    ], "TCD Destination Address">,
    Register<"TCD26_DOFF", 0x1354, 16, [
      Field<"DOFF", 0, 16, ReadWrite, "Destination Address Signed Offset">,
    ], "TCD Signed Destination Address Offset">,
    Register<"TCD26_CITER_ELINKNO", 0x1356, 16, [
      Field<"CITER", 0, 15, ReadWrite, "Current Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD26_CITER_ELINKYES", 0x1356, 16, [
      Field<"CITER", 0, 9, ReadWrite, "Current Major Iteration Count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Minor Loop Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD26_DLASTSGA", 0x1358, 32, [
      Field<"DLASTSGA", 0, 32, ReadWrite, "DLASTSGA">,
    ], "TCD Last Destination Address Adjustment/Scatter Gather Address">,
    Register<"TCD26_CSR", 0x135c, 16, [
      Field<"START", 0, 1, ReadWrite, "Channel Start", [
        Enum<"START_0", 0, "The channel is not explicitly started.">,
        Enum<"START_1", 1, "The channel is explicitly started via a software initiated service request.">,
      ]>,
      Field<"INTMAJOR", 1, 1, ReadWrite, "Enable an interrupt when major iteration count completes.", [
        Enum<"INTMAJOR_0", 0, "The end-of-major loop interrupt is disabled.">,
        Enum<"INTMAJOR_1", 1, "The end-of-major loop interrupt is enabled.">,
      ]>,
      Field<"INTHALF", 2, 1, ReadWrite, "Enable an interrupt when major counter is half complete.", [
        Enum<"INTHALF_0", 0, "The half-point interrupt is disabled.">,
        Enum<"INTHALF_1", 1, "The half-point interrupt is enabled.">,
      ]>,
      Field<"DREQ", 3, 1, ReadWrite, "Disable Request", [
        Enum<"DREQ_0", 0, "The channel's ERQ bit is not affected.">,
        Enum<"DREQ_1", 1, "The channel's ERQ bit is cleared when the major loop is complete.">,
      ]>,
      Field<"ESG", 4, 1, ReadWrite, "Enable Scatter/Gather Processing", [
        Enum<"ESG_0", 0, "The current channel's TCD is normal format.">,
        Enum<"ESG_1", 1, "The current channel's TCD specifies a scatter gather format. The DLASTSGA field provides a memory pointer to the next TCD to be loaded into this channel after the major loop completes its execution.">,
      ]>,
      Field<"MAJORELINK", 5, 1, ReadWrite, "Enable channel-to-channel linking on major loop complete", [
        Enum<"MAJORELINK_0", 0, "The channel-to-channel linking is disabled.">,
        Enum<"MAJORELINK_1", 1, "The channel-to-channel linking is enabled.">,
      ]>,
      Field<"ACTIVE", 6, 1, Read, "Channel Active">,
      Field<"DONE", 7, 1, ReadWriteZeroToClear, "Channel Done">,
      Field<"MAJORLINKCH", 8, 5, ReadWrite, "Major Loop Link Channel Number">,
      Field<"BWC", 14, 2, ReadWrite, "Bandwidth Control", [
        Enum<"BWC_0", 0, "No eDMA engine stalls.">,
        Enum<"BWC_2", 2, "eDMA engine stalls for 4 cycles after each R/W.">,
        Enum<"BWC_3", 3, "eDMA engine stalls for 8 cycles after each R/W.">,
      ]>,
    ], "TCD Control and Status">,
    Register<"TCD26_BITER_ELINKNO", 0x135e, 16, [
      Field<"BITER", 0, 15, ReadWrite, "Starting Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD26_BITER_ELINKYES", 0x135e, 16, [
      Field<"BITER", 0, 9, ReadWrite, "Starting major iteration count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD27_SADDR", 0x1360, 32, [
      Field<"SADDR", 0, 32, ReadWrite, "Source Address">,
    ], "TCD Source Address">,
    Register<"TCD27_SOFF", 0x1364, 16, [
      Field<"SOFF", 0, 16, ReadWrite, "Source address signed offset">,
    ], "TCD Signed Source Address Offset">,
    Register<"TCD27_ATTR", 0x1366, 16, [
      Field<"DSIZE", 0, 3, ReadWrite, "Destination data transfer size">,
      Field<"DMOD", 3, 5, ReadWrite, "Destination Address Modulo">,
      Field<"SSIZE", 8, 3, ReadWrite, "Source data transfer size", [
        Enum<"SSIZE_0", 0, "8-bit">,
        Enum<"SSIZE_1", 1, "16-bit">,
        Enum<"SSIZE_2", 2, "32-bit">,
        Enum<"SSIZE_3", 3, "64-bit">,
        Enum<"SSIZE_5", 5, "32-byte burst (4 beats of 64 bits)">,
      ]>,
      Field<"SMOD", 11, 5, ReadWrite, "Source Address Modulo", [
        Enum<"SMOD_0", 0, "Source address modulo feature is disabled">,
        Enum<"SMOD_1", 1, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_2", 2, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_3", 3, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_4", 4, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_5", 5, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_6", 6, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_7", 7, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_8", 8, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_9", 9, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
      ]>,
    ], "TCD Transfer Attributes">,
    Register<"TCD27_NBYTES_MLNO", 0x1368, 32, [
      Field<"NBYTES", 0, 32, ReadWrite, "Minor Byte Transfer Count">,
    ], "TCD Minor Byte Count (Minor Loop Mapping Disabled)">,
    Register<"TCD27_NBYTES_MLOFFNO", 0x1368, 32, [
      Field<"NBYTES", 0, 30, ReadWrite, "Minor Byte Transfer Count">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping Enabled and Offset Disabled)">,
    Register<"TCD27_NBYTES_MLOFFYES", 0x1368, 32, [
      Field<"NBYTES", 0, 10, ReadWrite, "Minor Byte Transfer Count">,
      Field<"MLOFF", 10, 20, ReadWrite, "If SMLOE or DMLOE is set, this field represents a sign-extended offset applied to the source or destination address to form the next-state value after the minor loop completes.">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping and Offset Enabled)">,
    Register<"TCD27_SLAST", 0x136c, 32, [
      Field<"SLAST", 0, 32, ReadWrite, "Last Source Address Adjustment">,
    ], "TCD Last Source Address Adjustment">,
    Register<"TCD27_DADDR", 0x1370, 32, [
      Field<"DADDR", 0, 32, ReadWrite, "Destination Address">,
    ], "TCD Destination Address">,
    Register<"TCD27_DOFF", 0x1374, 16, [
      Field<"DOFF", 0, 16, ReadWrite, "Destination Address Signed Offset">,
    ], "TCD Signed Destination Address Offset">,
    Register<"TCD27_CITER_ELINKNO", 0x1376, 16, [
      Field<"CITER", 0, 15, ReadWrite, "Current Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD27_CITER_ELINKYES", 0x1376, 16, [
      Field<"CITER", 0, 9, ReadWrite, "Current Major Iteration Count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Minor Loop Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD27_DLASTSGA", 0x1378, 32, [
      Field<"DLASTSGA", 0, 32, ReadWrite, "DLASTSGA">,
    ], "TCD Last Destination Address Adjustment/Scatter Gather Address">,
    Register<"TCD27_CSR", 0x137c, 16, [
      Field<"START", 0, 1, ReadWrite, "Channel Start", [
        Enum<"START_0", 0, "The channel is not explicitly started.">,
        Enum<"START_1", 1, "The channel is explicitly started via a software initiated service request.">,
      ]>,
      Field<"INTMAJOR", 1, 1, ReadWrite, "Enable an interrupt when major iteration count completes.", [
        Enum<"INTMAJOR_0", 0, "The end-of-major loop interrupt is disabled.">,
        Enum<"INTMAJOR_1", 1, "The end-of-major loop interrupt is enabled.">,
      ]>,
      Field<"INTHALF", 2, 1, ReadWrite, "Enable an interrupt when major counter is half complete.", [
        Enum<"INTHALF_0", 0, "The half-point interrupt is disabled.">,
        Enum<"INTHALF_1", 1, "The half-point interrupt is enabled.">,
      ]>,
      Field<"DREQ", 3, 1, ReadWrite, "Disable Request", [
        Enum<"DREQ_0", 0, "The channel's ERQ bit is not affected.">,
        Enum<"DREQ_1", 1, "The channel's ERQ bit is cleared when the major loop is complete.">,
      ]>,
      Field<"ESG", 4, 1, ReadWrite, "Enable Scatter/Gather Processing", [
        Enum<"ESG_0", 0, "The current channel's TCD is normal format.">,
        Enum<"ESG_1", 1, "The current channel's TCD specifies a scatter gather format. The DLASTSGA field provides a memory pointer to the next TCD to be loaded into this channel after the major loop completes its execution.">,
      ]>,
      Field<"MAJORELINK", 5, 1, ReadWrite, "Enable channel-to-channel linking on major loop complete", [
        Enum<"MAJORELINK_0", 0, "The channel-to-channel linking is disabled.">,
        Enum<"MAJORELINK_1", 1, "The channel-to-channel linking is enabled.">,
      ]>,
      Field<"ACTIVE", 6, 1, Read, "Channel Active">,
      Field<"DONE", 7, 1, ReadWriteZeroToClear, "Channel Done">,
      Field<"MAJORLINKCH", 8, 5, ReadWrite, "Major Loop Link Channel Number">,
      Field<"BWC", 14, 2, ReadWrite, "Bandwidth Control", [
        Enum<"BWC_0", 0, "No eDMA engine stalls.">,
        Enum<"BWC_2", 2, "eDMA engine stalls for 4 cycles after each R/W.">,
        Enum<"BWC_3", 3, "eDMA engine stalls for 8 cycles after each R/W.">,
      ]>,
    ], "TCD Control and Status">,
    Register<"TCD27_BITER_ELINKNO", 0x137e, 16, [
      Field<"BITER", 0, 15, ReadWrite, "Starting Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD27_BITER_ELINKYES", 0x137e, 16, [
      Field<"BITER", 0, 9, ReadWrite, "Starting major iteration count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD28_SADDR", 0x1380, 32, [
      Field<"SADDR", 0, 32, ReadWrite, "Source Address">,
    ], "TCD Source Address">,
    Register<"TCD28_SOFF", 0x1384, 16, [
      Field<"SOFF", 0, 16, ReadWrite, "Source address signed offset">,
    ], "TCD Signed Source Address Offset">,
    Register<"TCD28_ATTR", 0x1386, 16, [
      Field<"DSIZE", 0, 3, ReadWrite, "Destination data transfer size">,
      Field<"DMOD", 3, 5, ReadWrite, "Destination Address Modulo">,
      Field<"SSIZE", 8, 3, ReadWrite, "Source data transfer size", [
        Enum<"SSIZE_0", 0, "8-bit">,
        Enum<"SSIZE_1", 1, "16-bit">,
        Enum<"SSIZE_2", 2, "32-bit">,
        Enum<"SSIZE_3", 3, "64-bit">,
        Enum<"SSIZE_5", 5, "32-byte burst (4 beats of 64 bits)">,
      ]>,
      Field<"SMOD", 11, 5, ReadWrite, "Source Address Modulo", [
        Enum<"SMOD_0", 0, "Source address modulo feature is disabled">,
        Enum<"SMOD_1", 1, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_2", 2, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_3", 3, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_4", 4, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_5", 5, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_6", 6, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_7", 7, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_8", 8, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_9", 9, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
      ]>,
    ], "TCD Transfer Attributes">,
    Register<"TCD28_NBYTES_MLNO", 0x1388, 32, [
      Field<"NBYTES", 0, 32, ReadWrite, "Minor Byte Transfer Count">,
    ], "TCD Minor Byte Count (Minor Loop Mapping Disabled)">,
    Register<"TCD28_NBYTES_MLOFFNO", 0x1388, 32, [
      Field<"NBYTES", 0, 30, ReadWrite, "Minor Byte Transfer Count">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping Enabled and Offset Disabled)">,
    Register<"TCD28_NBYTES_MLOFFYES", 0x1388, 32, [
      Field<"NBYTES", 0, 10, ReadWrite, "Minor Byte Transfer Count">,
      Field<"MLOFF", 10, 20, ReadWrite, "If SMLOE or DMLOE is set, this field represents a sign-extended offset applied to the source or destination address to form the next-state value after the minor loop completes.">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping and Offset Enabled)">,
    Register<"TCD28_SLAST", 0x138c, 32, [
      Field<"SLAST", 0, 32, ReadWrite, "Last Source Address Adjustment">,
    ], "TCD Last Source Address Adjustment">,
    Register<"TCD28_DADDR", 0x1390, 32, [
      Field<"DADDR", 0, 32, ReadWrite, "Destination Address">,
    ], "TCD Destination Address">,
    Register<"TCD28_DOFF", 0x1394, 16, [
      Field<"DOFF", 0, 16, ReadWrite, "Destination Address Signed Offset">,
    ], "TCD Signed Destination Address Offset">,
    Register<"TCD28_CITER_ELINKNO", 0x1396, 16, [
      Field<"CITER", 0, 15, ReadWrite, "Current Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD28_CITER_ELINKYES", 0x1396, 16, [
      Field<"CITER", 0, 9, ReadWrite, "Current Major Iteration Count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Minor Loop Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD28_DLASTSGA", 0x1398, 32, [
      Field<"DLASTSGA", 0, 32, ReadWrite, "DLASTSGA">,
    ], "TCD Last Destination Address Adjustment/Scatter Gather Address">,
    Register<"TCD28_CSR", 0x139c, 16, [
      Field<"START", 0, 1, ReadWrite, "Channel Start", [
        Enum<"START_0", 0, "The channel is not explicitly started.">,
        Enum<"START_1", 1, "The channel is explicitly started via a software initiated service request.">,
      ]>,
      Field<"INTMAJOR", 1, 1, ReadWrite, "Enable an interrupt when major iteration count completes.", [
        Enum<"INTMAJOR_0", 0, "The end-of-major loop interrupt is disabled.">,
        Enum<"INTMAJOR_1", 1, "The end-of-major loop interrupt is enabled.">,
      ]>,
      Field<"INTHALF", 2, 1, ReadWrite, "Enable an interrupt when major counter is half complete.", [
        Enum<"INTHALF_0", 0, "The half-point interrupt is disabled.">,
        Enum<"INTHALF_1", 1, "The half-point interrupt is enabled.">,
      ]>,
      Field<"DREQ", 3, 1, ReadWrite, "Disable Request", [
        Enum<"DREQ_0", 0, "The channel's ERQ bit is not affected.">,
        Enum<"DREQ_1", 1, "The channel's ERQ bit is cleared when the major loop is complete.">,
      ]>,
      Field<"ESG", 4, 1, ReadWrite, "Enable Scatter/Gather Processing", [
        Enum<"ESG_0", 0, "The current channel's TCD is normal format.">,
        Enum<"ESG_1", 1, "The current channel's TCD specifies a scatter gather format. The DLASTSGA field provides a memory pointer to the next TCD to be loaded into this channel after the major loop completes its execution.">,
      ]>,
      Field<"MAJORELINK", 5, 1, ReadWrite, "Enable channel-to-channel linking on major loop complete", [
        Enum<"MAJORELINK_0", 0, "The channel-to-channel linking is disabled.">,
        Enum<"MAJORELINK_1", 1, "The channel-to-channel linking is enabled.">,
      ]>,
      Field<"ACTIVE", 6, 1, Read, "Channel Active">,
      Field<"DONE", 7, 1, ReadWriteZeroToClear, "Channel Done">,
      Field<"MAJORLINKCH", 8, 5, ReadWrite, "Major Loop Link Channel Number">,
      Field<"BWC", 14, 2, ReadWrite, "Bandwidth Control", [
        Enum<"BWC_0", 0, "No eDMA engine stalls.">,
        Enum<"BWC_2", 2, "eDMA engine stalls for 4 cycles after each R/W.">,
        Enum<"BWC_3", 3, "eDMA engine stalls for 8 cycles after each R/W.">,
      ]>,
    ], "TCD Control and Status">,
    Register<"TCD28_BITER_ELINKNO", 0x139e, 16, [
      Field<"BITER", 0, 15, ReadWrite, "Starting Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD28_BITER_ELINKYES", 0x139e, 16, [
      Field<"BITER", 0, 9, ReadWrite, "Starting major iteration count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD29_SADDR", 0x13a0, 32, [
      Field<"SADDR", 0, 32, ReadWrite, "Source Address">,
    ], "TCD Source Address">,
    Register<"TCD29_SOFF", 0x13a4, 16, [
      Field<"SOFF", 0, 16, ReadWrite, "Source address signed offset">,
    ], "TCD Signed Source Address Offset">,
    Register<"TCD29_ATTR", 0x13a6, 16, [
      Field<"DSIZE", 0, 3, ReadWrite, "Destination data transfer size">,
      Field<"DMOD", 3, 5, ReadWrite, "Destination Address Modulo">,
      Field<"SSIZE", 8, 3, ReadWrite, "Source data transfer size", [
        Enum<"SSIZE_0", 0, "8-bit">,
        Enum<"SSIZE_1", 1, "16-bit">,
        Enum<"SSIZE_2", 2, "32-bit">,
        Enum<"SSIZE_3", 3, "64-bit">,
        Enum<"SSIZE_5", 5, "32-byte burst (4 beats of 64 bits)">,
      ]>,
      Field<"SMOD", 11, 5, ReadWrite, "Source Address Modulo", [
        Enum<"SMOD_0", 0, "Source address modulo feature is disabled">,
        Enum<"SMOD_1", 1, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_2", 2, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_3", 3, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_4", 4, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_5", 5, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_6", 6, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_7", 7, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_8", 8, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_9", 9, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
      ]>,
    ], "TCD Transfer Attributes">,
    Register<"TCD29_NBYTES_MLNO", 0x13a8, 32, [
      Field<"NBYTES", 0, 32, ReadWrite, "Minor Byte Transfer Count">,
    ], "TCD Minor Byte Count (Minor Loop Mapping Disabled)">,
    Register<"TCD29_NBYTES_MLOFFNO", 0x13a8, 32, [
      Field<"NBYTES", 0, 30, ReadWrite, "Minor Byte Transfer Count">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping Enabled and Offset Disabled)">,
    Register<"TCD29_NBYTES_MLOFFYES", 0x13a8, 32, [
      Field<"NBYTES", 0, 10, ReadWrite, "Minor Byte Transfer Count">,
      Field<"MLOFF", 10, 20, ReadWrite, "If SMLOE or DMLOE is set, this field represents a sign-extended offset applied to the source or destination address to form the next-state value after the minor loop completes.">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping and Offset Enabled)">,
    Register<"TCD29_SLAST", 0x13ac, 32, [
      Field<"SLAST", 0, 32, ReadWrite, "Last Source Address Adjustment">,
    ], "TCD Last Source Address Adjustment">,
    Register<"TCD29_DADDR", 0x13b0, 32, [
      Field<"DADDR", 0, 32, ReadWrite, "Destination Address">,
    ], "TCD Destination Address">,
    Register<"TCD29_DOFF", 0x13b4, 16, [
      Field<"DOFF", 0, 16, ReadWrite, "Destination Address Signed Offset">,
    ], "TCD Signed Destination Address Offset">,
    Register<"TCD29_CITER_ELINKNO", 0x13b6, 16, [
      Field<"CITER", 0, 15, ReadWrite, "Current Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD29_CITER_ELINKYES", 0x13b6, 16, [
      Field<"CITER", 0, 9, ReadWrite, "Current Major Iteration Count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Minor Loop Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD29_DLASTSGA", 0x13b8, 32, [
      Field<"DLASTSGA", 0, 32, ReadWrite, "DLASTSGA">,
    ], "TCD Last Destination Address Adjustment/Scatter Gather Address">,
    Register<"TCD29_CSR", 0x13bc, 16, [
      Field<"START", 0, 1, ReadWrite, "Channel Start", [
        Enum<"START_0", 0, "The channel is not explicitly started.">,
        Enum<"START_1", 1, "The channel is explicitly started via a software initiated service request.">,
      ]>,
      Field<"INTMAJOR", 1, 1, ReadWrite, "Enable an interrupt when major iteration count completes.", [
        Enum<"INTMAJOR_0", 0, "The end-of-major loop interrupt is disabled.">,
        Enum<"INTMAJOR_1", 1, "The end-of-major loop interrupt is enabled.">,
      ]>,
      Field<"INTHALF", 2, 1, ReadWrite, "Enable an interrupt when major counter is half complete.", [
        Enum<"INTHALF_0", 0, "The half-point interrupt is disabled.">,
        Enum<"INTHALF_1", 1, "The half-point interrupt is enabled.">,
      ]>,
      Field<"DREQ", 3, 1, ReadWrite, "Disable Request", [
        Enum<"DREQ_0", 0, "The channel's ERQ bit is not affected.">,
        Enum<"DREQ_1", 1, "The channel's ERQ bit is cleared when the major loop is complete.">,
      ]>,
      Field<"ESG", 4, 1, ReadWrite, "Enable Scatter/Gather Processing", [
        Enum<"ESG_0", 0, "The current channel's TCD is normal format.">,
        Enum<"ESG_1", 1, "The current channel's TCD specifies a scatter gather format. The DLASTSGA field provides a memory pointer to the next TCD to be loaded into this channel after the major loop completes its execution.">,
      ]>,
      Field<"MAJORELINK", 5, 1, ReadWrite, "Enable channel-to-channel linking on major loop complete", [
        Enum<"MAJORELINK_0", 0, "The channel-to-channel linking is disabled.">,
        Enum<"MAJORELINK_1", 1, "The channel-to-channel linking is enabled.">,
      ]>,
      Field<"ACTIVE", 6, 1, Read, "Channel Active">,
      Field<"DONE", 7, 1, ReadWriteZeroToClear, "Channel Done">,
      Field<"MAJORLINKCH", 8, 5, ReadWrite, "Major Loop Link Channel Number">,
      Field<"BWC", 14, 2, ReadWrite, "Bandwidth Control", [
        Enum<"BWC_0", 0, "No eDMA engine stalls.">,
        Enum<"BWC_2", 2, "eDMA engine stalls for 4 cycles after each R/W.">,
        Enum<"BWC_3", 3, "eDMA engine stalls for 8 cycles after each R/W.">,
      ]>,
    ], "TCD Control and Status">,
    Register<"TCD29_BITER_ELINKNO", 0x13be, 16, [
      Field<"BITER", 0, 15, ReadWrite, "Starting Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD29_BITER_ELINKYES", 0x13be, 16, [
      Field<"BITER", 0, 9, ReadWrite, "Starting major iteration count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD30_SADDR", 0x13c0, 32, [
      Field<"SADDR", 0, 32, ReadWrite, "Source Address">,
    ], "TCD Source Address">,
    Register<"TCD30_SOFF", 0x13c4, 16, [
      Field<"SOFF", 0, 16, ReadWrite, "Source address signed offset">,
    ], "TCD Signed Source Address Offset">,
    Register<"TCD30_ATTR", 0x13c6, 16, [
      Field<"DSIZE", 0, 3, ReadWrite, "Destination data transfer size">,
      Field<"DMOD", 3, 5, ReadWrite, "Destination Address Modulo">,
      Field<"SSIZE", 8, 3, ReadWrite, "Source data transfer size", [
        Enum<"SSIZE_0", 0, "8-bit">,
        Enum<"SSIZE_1", 1, "16-bit">,
        Enum<"SSIZE_2", 2, "32-bit">,
        Enum<"SSIZE_3", 3, "64-bit">,
        Enum<"SSIZE_5", 5, "32-byte burst (4 beats of 64 bits)">,
      ]>,
      Field<"SMOD", 11, 5, ReadWrite, "Source Address Modulo", [
        Enum<"SMOD_0", 0, "Source address modulo feature is disabled">,
        Enum<"SMOD_1", 1, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_2", 2, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_3", 3, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_4", 4, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_5", 5, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_6", 6, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_7", 7, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_8", 8, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_9", 9, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
      ]>,
    ], "TCD Transfer Attributes">,
    Register<"TCD30_NBYTES_MLNO", 0x13c8, 32, [
      Field<"NBYTES", 0, 32, ReadWrite, "Minor Byte Transfer Count">,
    ], "TCD Minor Byte Count (Minor Loop Mapping Disabled)">,
    Register<"TCD30_NBYTES_MLOFFNO", 0x13c8, 32, [
      Field<"NBYTES", 0, 30, ReadWrite, "Minor Byte Transfer Count">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping Enabled and Offset Disabled)">,
    Register<"TCD30_NBYTES_MLOFFYES", 0x13c8, 32, [
      Field<"NBYTES", 0, 10, ReadWrite, "Minor Byte Transfer Count">,
      Field<"MLOFF", 10, 20, ReadWrite, "If SMLOE or DMLOE is set, this field represents a sign-extended offset applied to the source or destination address to form the next-state value after the minor loop completes.">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping and Offset Enabled)">,
    Register<"TCD30_SLAST", 0x13cc, 32, [
      Field<"SLAST", 0, 32, ReadWrite, "Last Source Address Adjustment">,
    ], "TCD Last Source Address Adjustment">,
    Register<"TCD30_DADDR", 0x13d0, 32, [
      Field<"DADDR", 0, 32, ReadWrite, "Destination Address">,
    ], "TCD Destination Address">,
    Register<"TCD30_DOFF", 0x13d4, 16, [
      Field<"DOFF", 0, 16, ReadWrite, "Destination Address Signed Offset">,
    ], "TCD Signed Destination Address Offset">,
    Register<"TCD30_CITER_ELINKNO", 0x13d6, 16, [
      Field<"CITER", 0, 15, ReadWrite, "Current Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD30_CITER_ELINKYES", 0x13d6, 16, [
      Field<"CITER", 0, 9, ReadWrite, "Current Major Iteration Count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Minor Loop Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD30_DLASTSGA", 0x13d8, 32, [
      Field<"DLASTSGA", 0, 32, ReadWrite, "DLASTSGA">,
    ], "TCD Last Destination Address Adjustment/Scatter Gather Address">,
    Register<"TCD30_CSR", 0x13dc, 16, [
      Field<"START", 0, 1, ReadWrite, "Channel Start", [
        Enum<"START_0", 0, "The channel is not explicitly started.">,
        Enum<"START_1", 1, "The channel is explicitly started via a software initiated service request.">,
      ]>,
      Field<"INTMAJOR", 1, 1, ReadWrite, "Enable an interrupt when major iteration count completes.", [
        Enum<"INTMAJOR_0", 0, "The end-of-major loop interrupt is disabled.">,
        Enum<"INTMAJOR_1", 1, "The end-of-major loop interrupt is enabled.">,
      ]>,
      Field<"INTHALF", 2, 1, ReadWrite, "Enable an interrupt when major counter is half complete.", [
        Enum<"INTHALF_0", 0, "The half-point interrupt is disabled.">,
        Enum<"INTHALF_1", 1, "The half-point interrupt is enabled.">,
      ]>,
      Field<"DREQ", 3, 1, ReadWrite, "Disable Request", [
        Enum<"DREQ_0", 0, "The channel's ERQ bit is not affected.">,
        Enum<"DREQ_1", 1, "The channel's ERQ bit is cleared when the major loop is complete.">,
      ]>,
      Field<"ESG", 4, 1, ReadWrite, "Enable Scatter/Gather Processing", [
        Enum<"ESG_0", 0, "The current channel's TCD is normal format.">,
        Enum<"ESG_1", 1, "The current channel's TCD specifies a scatter gather format. The DLASTSGA field provides a memory pointer to the next TCD to be loaded into this channel after the major loop completes its execution.">,
      ]>,
      Field<"MAJORELINK", 5, 1, ReadWrite, "Enable channel-to-channel linking on major loop complete", [
        Enum<"MAJORELINK_0", 0, "The channel-to-channel linking is disabled.">,
        Enum<"MAJORELINK_1", 1, "The channel-to-channel linking is enabled.">,
      ]>,
      Field<"ACTIVE", 6, 1, Read, "Channel Active">,
      Field<"DONE", 7, 1, ReadWriteZeroToClear, "Channel Done">,
      Field<"MAJORLINKCH", 8, 5, ReadWrite, "Major Loop Link Channel Number">,
      Field<"BWC", 14, 2, ReadWrite, "Bandwidth Control", [
        Enum<"BWC_0", 0, "No eDMA engine stalls.">,
        Enum<"BWC_2", 2, "eDMA engine stalls for 4 cycles after each R/W.">,
        Enum<"BWC_3", 3, "eDMA engine stalls for 8 cycles after each R/W.">,
      ]>,
    ], "TCD Control and Status">,
    Register<"TCD30_BITER_ELINKNO", 0x13de, 16, [
      Field<"BITER", 0, 15, ReadWrite, "Starting Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD30_BITER_ELINKYES", 0x13de, 16, [
      Field<"BITER", 0, 9, ReadWrite, "Starting major iteration count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD31_SADDR", 0x13e0, 32, [
      Field<"SADDR", 0, 32, ReadWrite, "Source Address">,
    ], "TCD Source Address">,
    Register<"TCD31_SOFF", 0x13e4, 16, [
      Field<"SOFF", 0, 16, ReadWrite, "Source address signed offset">,
    ], "TCD Signed Source Address Offset">,
    Register<"TCD31_ATTR", 0x13e6, 16, [
      Field<"DSIZE", 0, 3, ReadWrite, "Destination data transfer size">,
      Field<"DMOD", 3, 5, ReadWrite, "Destination Address Modulo">,
      Field<"SSIZE", 8, 3, ReadWrite, "Source data transfer size", [
        Enum<"SSIZE_0", 0, "8-bit">,
        Enum<"SSIZE_1", 1, "16-bit">,
        Enum<"SSIZE_2", 2, "32-bit">,
        Enum<"SSIZE_3", 3, "64-bit">,
        Enum<"SSIZE_5", 5, "32-byte burst (4 beats of 64 bits)">,
      ]>,
      Field<"SMOD", 11, 5, ReadWrite, "Source Address Modulo", [
        Enum<"SMOD_0", 0, "Source address modulo feature is disabled">,
        Enum<"SMOD_1", 1, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_2", 2, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_3", 3, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_4", 4, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_5", 5, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_6", 6, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_7", 7, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_8", 8, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
        Enum<"SMOD_9", 9, "This value defines a specific address range specified to be the value after SADDR + SOFF calculation is performed on the original register value. Setting this field provides the ability to implement a circular data queue easily. For data queues requiring power-of-2 size bytes, the queue should start at a 0-modulo-size address and the SMOD field should be set to the appropriate value for the queue, freezing the desired number of upper address bits. The value programmed into this field specifies the number of lower address bits allowed to change. For a circular queue application, the SOFF is typically set to the transfer size to implement post-increment addressing with the SMOD function constraining the addresses to a 0-modulo-size range.">,
      ]>,
    ], "TCD Transfer Attributes">,
    Register<"TCD31_NBYTES_MLNO", 0x13e8, 32, [
      Field<"NBYTES", 0, 32, ReadWrite, "Minor Byte Transfer Count">,
    ], "TCD Minor Byte Count (Minor Loop Mapping Disabled)">,
    Register<"TCD31_NBYTES_MLOFFNO", 0x13e8, 32, [
      Field<"NBYTES", 0, 30, ReadWrite, "Minor Byte Transfer Count">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping Enabled and Offset Disabled)">,
    Register<"TCD31_NBYTES_MLOFFYES", 0x13e8, 32, [
      Field<"NBYTES", 0, 10, ReadWrite, "Minor Byte Transfer Count">,
      Field<"MLOFF", 10, 20, ReadWrite, "If SMLOE or DMLOE is set, this field represents a sign-extended offset applied to the source or destination address to form the next-state value after the minor loop completes.">,
      Field<"DMLOE", 30, 1, ReadWrite, "Destination Minor Loop Offset enable", [
        Enum<"DMLOE_0", 0, "The minor loop offset is not applied to the DADDR">,
        Enum<"DMLOE_1", 1, "The minor loop offset is applied to the DADDR">,
      ]>,
      Field<"SMLOE", 31, 1, ReadWrite, "Source Minor Loop Offset Enable", [
        Enum<"SMLOE_0", 0, "The minor loop offset is not applied to the SADDR">,
        Enum<"SMLOE_1", 1, "The minor loop offset is applied to the SADDR">,
      ]>,
    ], "TCD Signed Minor Loop Offset (Minor Loop Mapping and Offset Enabled)">,
    Register<"TCD31_SLAST", 0x13ec, 32, [
      Field<"SLAST", 0, 32, ReadWrite, "Last Source Address Adjustment">,
    ], "TCD Last Source Address Adjustment">,
    Register<"TCD31_DADDR", 0x13f0, 32, [
      Field<"DADDR", 0, 32, ReadWrite, "Destination Address">,
    ], "TCD Destination Address">,
    Register<"TCD31_DOFF", 0x13f4, 16, [
      Field<"DOFF", 0, 16, ReadWrite, "Destination Address Signed Offset">,
    ], "TCD Signed Destination Address Offset">,
    Register<"TCD31_CITER_ELINKNO", 0x13f6, 16, [
      Field<"CITER", 0, 15, ReadWrite, "Current Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD31_CITER_ELINKYES", 0x13f6, 16, [
      Field<"CITER", 0, 9, ReadWrite, "Current Major Iteration Count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Minor Loop Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enable channel-to-channel linking on minor-loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Current Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
    Register<"TCD31_DLASTSGA", 0x13f8, 32, [
      Field<"DLASTSGA", 0, 32, ReadWrite, "DLASTSGA">,
    ], "TCD Last Destination Address Adjustment/Scatter Gather Address">,
    Register<"TCD31_CSR", 0x13fc, 16, [
      Field<"START", 0, 1, ReadWrite, "Channel Start", [
        Enum<"START_0", 0, "The channel is not explicitly started.">,
        Enum<"START_1", 1, "The channel is explicitly started via a software initiated service request.">,
      ]>,
      Field<"INTMAJOR", 1, 1, ReadWrite, "Enable an interrupt when major iteration count completes.", [
        Enum<"INTMAJOR_0", 0, "The end-of-major loop interrupt is disabled.">,
        Enum<"INTMAJOR_1", 1, "The end-of-major loop interrupt is enabled.">,
      ]>,
      Field<"INTHALF", 2, 1, ReadWrite, "Enable an interrupt when major counter is half complete.", [
        Enum<"INTHALF_0", 0, "The half-point interrupt is disabled.">,
        Enum<"INTHALF_1", 1, "The half-point interrupt is enabled.">,
      ]>,
      Field<"DREQ", 3, 1, ReadWrite, "Disable Request", [
        Enum<"DREQ_0", 0, "The channel's ERQ bit is not affected.">,
        Enum<"DREQ_1", 1, "The channel's ERQ bit is cleared when the major loop is complete.">,
      ]>,
      Field<"ESG", 4, 1, ReadWrite, "Enable Scatter/Gather Processing", [
        Enum<"ESG_0", 0, "The current channel's TCD is normal format.">,
        Enum<"ESG_1", 1, "The current channel's TCD specifies a scatter gather format. The DLASTSGA field provides a memory pointer to the next TCD to be loaded into this channel after the major loop completes its execution.">,
      ]>,
      Field<"MAJORELINK", 5, 1, ReadWrite, "Enable channel-to-channel linking on major loop complete", [
        Enum<"MAJORELINK_0", 0, "The channel-to-channel linking is disabled.">,
        Enum<"MAJORELINK_1", 1, "The channel-to-channel linking is enabled.">,
      ]>,
      Field<"ACTIVE", 6, 1, Read, "Channel Active">,
      Field<"DONE", 7, 1, ReadWriteZeroToClear, "Channel Done">,
      Field<"MAJORLINKCH", 8, 5, ReadWrite, "Major Loop Link Channel Number">,
      Field<"BWC", 14, 2, ReadWrite, "Bandwidth Control", [
        Enum<"BWC_0", 0, "No eDMA engine stalls.">,
        Enum<"BWC_2", 2, "eDMA engine stalls for 4 cycles after each R/W.">,
        Enum<"BWC_3", 3, "eDMA engine stalls for 8 cycles after each R/W.">,
      ]>,
    ], "TCD Control and Status">,
    Register<"TCD31_BITER_ELINKNO", 0x13fe, 16, [
      Field<"BITER", 0, 15, ReadWrite, "Starting Major Iteration Count">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Disabled)">,
    Register<"TCD31_BITER_ELINKYES", 0x13fe, 16, [
      Field<"BITER", 0, 9, ReadWrite, "Starting major iteration count">,
      Field<"LINKCH", 9, 5, ReadWrite, "Link Channel Number">,
      Field<"ELINK", 15, 1, ReadWrite, "Enables channel-to-channel linking on minor loop complete", [
        Enum<"ELINK_0", 0, "The channel-to-channel linking is disabled">,
        Enum<"ELINK_1", 1, "The channel-to-channel linking is enabled">,
      ]>,
    ], "TCD Beginning Minor Loop Link, Major Loop Count (Channel Linking Enabled)">,
  ];
}

class DMA0Instance<string Name, int Base> : PeripheralInstance<Name, Base, DMA0Peripheral>;
def DMA0 : DMA0Instance<"DMA0", 0x400e8000>;

#endif // _PERIPHERALS_DMA0_TD
