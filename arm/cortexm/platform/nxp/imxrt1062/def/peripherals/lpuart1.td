#ifndef _PERIPHERALS_LPUART1_TD
#define _PERIPHERALS_LPUART1_TD

include "base.td"

def LPUART1Peripheral : PeripheralType<"LPUART1", "LPUART"> {
  let accessWidth = 32;
  let registers = [
    Register<"VERID", 0x0, 32, [
      Field<"FEATURE", 0, 16, Read, "Feature Identification Number", [
        Enum<"FEATURE_1", 1, "Standard feature set.">,
        Enum<"FEATURE_3", 3, "Standard feature set with MODEM/IrDA support.">,
      ]>,
      Field<"MINOR", 16, 8, Read, "Minor Version Number">,
      Field<"MAJOR", 24, 8, Read, "Major Version Number">,
    ], "Version ID Register">,
    Register<"PARAM", 0x4, 32, [
      Field<"TXFIFO", 0, 8, Read, "Transmit FIFO Size">,
      Field<"RXFIFO", 8, 8, Read, "Receive FIFO Size">,
    ], "Parameter Register">,
    Register<"GLOBAL", 0x8, 32, [
      Field<"RST", 1, 1, ReadWrite, "Software Reset", [
        Enum<"RST_0", 0, "Module is not reset.">,
        Enum<"RST_1", 1, "Module is reset.">,
      ]>,
    ], "LPUART Global Register">,
    Register<"PINCFG", 0xc, 32, [
      Field<"TRGSEL", 0, 2, ReadWrite, "Trigger Select", [
        Enum<"TRGSEL_0", 0, "Input trigger is disabled.">,
        Enum<"TRGSEL_1", 1, "Input trigger is used instead of RXD pin input.">,
        Enum<"TRGSEL_2", 2, "Input trigger is used instead of CTS_B pin input.">,
        Enum<"TRGSEL_3", 3, "Input trigger is used to modulate the TXD pin output. The TXD pin output (after TXINV configuration) is ANDed with the input trigger.">,
      ]>,
    ], "LPUART Pin Configuration Register">,
    Register<"BAUD", 0x10, 32, [
      Field<"SBR", 0, 13, ReadWrite, "Baud Rate Modulo Divisor.">,
      Field<"SBNS", 13, 1, ReadWrite, "Stop Bit Number Select", [
        Enum<"SBNS_0", 0, "One stop bit.">,
        Enum<"SBNS_1", 1, "Two stop bits.">,
      ]>,
      Field<"RXEDGIE", 14, 1, ReadWrite, "RX Input Active Edge Interrupt Enable", [
        Enum<"RXEDGIE_0", 0, "Hardware interrupts from STAT[RXEDGIF] are disabled.">,
        Enum<"RXEDGIE_1", 1, "Hardware interrupt is requested when STAT[RXEDGIF] flag is 1.">,
      ]>,
      Field<"LBKDIE", 15, 1, ReadWrite, "LIN Break Detect Interrupt Enable", [
        Enum<"LBKDIE_0", 0, "Hardware interrupts from STAT[LBKDIF] flag are disabled (use polling).">,
        Enum<"LBKDIE_1", 1, "Hardware interrupt requested when STAT[LBKDIF] flag is 1.">,
      ]>,
      Field<"RESYNCDIS", 16, 1, ReadWrite, "Resynchronization Disable", [
        Enum<"RESYNCDIS_0", 0, "Resynchronization during received data word is supported">,
        Enum<"RESYNCDIS_1", 1, "Resynchronization during received data word is disabled">,
      ]>,
      Field<"BOTHEDGE", 17, 1, ReadWrite, "Both Edge Sampling", [
        Enum<"BOTHEDGE_0", 0, "Receiver samples input data using the rising edge of the baud rate clock.">,
        Enum<"BOTHEDGE_1", 1, "Receiver samples input data using the rising and falling edge of the baud rate clock.">,
      ]>,
      Field<"MATCFG", 18, 2, ReadWrite, "Match Configuration", [
        Enum<"MATCFG_0", 0, "Address Match Wakeup">,
        Enum<"MATCFG_1", 1, "Idle Match Wakeup">,
        Enum<"MATCFG_2", 2, "Match On and Match Off">,
        Enum<"MATCFG_3", 3, "Enables RWU on Data Match and Match On/Off for transmitter CTS input">,
      ]>,
      Field<"RIDMAE", 20, 1, ReadWrite, "Receiver Idle DMA Enable", [
        Enum<"RIDMAE_0", 0, "DMA request disabled.">,
        Enum<"RIDMAE_1", 1, "DMA request enabled.">,
      ]>,
      Field<"RDMAE", 21, 1, ReadWrite, "Receiver Full DMA Enable", [
        Enum<"RDMAE_0", 0, "DMA request disabled.">,
        Enum<"RDMAE_1", 1, "DMA request enabled.">,
      ]>,
      Field<"TDMAE", 23, 1, ReadWrite, "Transmitter DMA Enable", [
        Enum<"TDMAE_0", 0, "DMA request disabled.">,
        Enum<"TDMAE_1", 1, "DMA request enabled.">,
      ]>,
      Field<"OSR", 24, 5, ReadWrite, "Oversampling Ratio", [
        Enum<"OSR_0", 0, "Writing 0 to this field will result in an oversampling ratio of 16">,
        Enum<"OSR_3", 3, "Oversampling ratio of 4, requires BOTHEDGE to be set.">,
        Enum<"OSR_4", 4, "Oversampling ratio of 5, requires BOTHEDGE to be set.">,
        Enum<"OSR_5", 5, "Oversampling ratio of 6, requires BOTHEDGE to be set.">,
        Enum<"OSR_6", 6, "Oversampling ratio of 7, requires BOTHEDGE to be set.">,
        Enum<"OSR_7", 7, "Oversampling ratio of 8.">,
        Enum<"OSR_8", 8, "Oversampling ratio of 9.">,
        Enum<"OSR_9", 9, "Oversampling ratio of 10.">,
        Enum<"OSR_10", 10, "Oversampling ratio of 11.">,
        Enum<"OSR_11", 11, "Oversampling ratio of 12.">,
        Enum<"OSR_12", 12, "Oversampling ratio of 13.">,
        Enum<"OSR_13", 13, "Oversampling ratio of 14.">,
        Enum<"OSR_14", 14, "Oversampling ratio of 15.">,
        Enum<"OSR_15", 15, "Oversampling ratio of 16.">,
        Enum<"OSR_16", 16, "Oversampling ratio of 17.">,
        Enum<"OSR_17", 17, "Oversampling ratio of 18.">,
        Enum<"OSR_18", 18, "Oversampling ratio of 19.">,
        Enum<"OSR_19", 19, "Oversampling ratio of 20.">,
        Enum<"OSR_20", 20, "Oversampling ratio of 21.">,
        Enum<"OSR_21", 21, "Oversampling ratio of 22.">,
        Enum<"OSR_22", 22, "Oversampling ratio of 23.">,
        Enum<"OSR_23", 23, "Oversampling ratio of 24.">,
        Enum<"OSR_24", 24, "Oversampling ratio of 25.">,
        Enum<"OSR_25", 25, "Oversampling ratio of 26.">,
        Enum<"OSR_26", 26, "Oversampling ratio of 27.">,
        Enum<"OSR_27", 27, "Oversampling ratio of 28.">,
        Enum<"OSR_28", 28, "Oversampling ratio of 29.">,
        Enum<"OSR_29", 29, "Oversampling ratio of 30.">,
        Enum<"OSR_30", 30, "Oversampling ratio of 31.">,
        Enum<"OSR_31", 31, "Oversampling ratio of 32.">,
      ]>,
      Field<"M10", 29, 1, ReadWrite, "10-bit Mode select", [
        Enum<"M10_0", 0, "Receiver and transmitter use 7-bit to 9-bit data characters.">,
        Enum<"M10_1", 1, "Receiver and transmitter use 10-bit data characters.">,
      ]>,
      Field<"MAEN2", 30, 1, ReadWrite, "Match Address Mode Enable 2", [
        Enum<"MAEN2_0", 0, "Normal operation.">,
        Enum<"MAEN2_1", 1, "Enables automatic address matching or data matching mode for MATCH[MA2].">,
      ]>,
      Field<"MAEN1", 31, 1, ReadWrite, "Match Address Mode Enable 1", [
        Enum<"MAEN1_0", 0, "Normal operation.">,
        Enum<"MAEN1_1", 1, "Enables automatic address matching or data matching mode for MATCH[MA1].">,
      ]>,
    ], "LPUART Baud Rate Register">,
    Register<"STAT", 0x14, 32, [
      Field<"MA2F", 14, 1, ReadWriteOneToClear, "Match 2 Flag", [
        Enum<"MA2F_0", 0, "Received data is not equal to MA2">,
        Enum<"MA2F_1", 1, "Received data is equal to MA2">,
      ]>,
      Field<"MA1F", 15, 1, ReadWriteOneToClear, "Match 1 Flag", [
        Enum<"MA1F_0", 0, "Received data is not equal to MA1">,
        Enum<"MA1F_1", 1, "Received data is equal to MA1">,
      ]>,
      Field<"PF", 16, 1, ReadWriteOneToClear, "Parity Error Flag", [
        Enum<"PF_0", 0, "No parity error.">,
        Enum<"PF_1", 1, "Parity error.">,
      ]>,
      Field<"FE", 17, 1, ReadWriteOneToClear, "Framing Error Flag", [
        Enum<"FE_0", 0, "No framing error detected. This does not guarantee the framing is correct.">,
        Enum<"FE_1", 1, "Framing error.">,
      ]>,
      Field<"NF", 18, 1, ReadWriteOneToClear, "Noise Flag", [
        Enum<"NF_0", 0, "No noise detected.">,
        Enum<"NF_1", 1, "Noise detected in the received character in the DATA register.">,
      ]>,
      Field<"OR", 19, 1, ReadWriteOneToClear, "Receiver Overrun Flag", [
        Enum<"OR_0", 0, "No overrun.">,
        Enum<"OR_1", 1, "Receive overrun (new LPUART data lost).">,
      ]>,
      Field<"IDLE", 20, 1, ReadWriteOneToClear, "Idle Line Flag", [
        Enum<"IDLE_0", 0, "No idle line detected.">,
        Enum<"IDLE_1", 1, "Idle line was detected.">,
      ]>,
      Field<"RDRF", 21, 1, Read, "Receive Data Register Full Flag", [
        Enum<"RDRF_0", 0, "Receive data buffer empty.">,
        Enum<"RDRF_1", 1, "Receive data buffer full.">,
      ]>,
      Field<"TC", 22, 1, Read, "Transmission Complete Flag", [
        Enum<"TC_0", 0, "Transmitter active (sending data, a preamble, or a break).">,
        Enum<"TC_1", 1, "Transmitter idle (transmission activity complete).">,
      ]>,
      Field<"TDRE", 23, 1, Read, "Transmit Data Register Empty Flag", [
        Enum<"TDRE_0", 0, "Transmit data buffer full.">,
        Enum<"TDRE_1", 1, "Transmit data buffer empty.">,
      ]>,
      Field<"RAF", 24, 1, Read, "Receiver Active Flag", [
        Enum<"RAF_0", 0, "LPUART receiver idle waiting for a start bit.">,
        Enum<"RAF_1", 1, "LPUART receiver active (RXD input not idle).">,
      ]>,
      Field<"LBKDE", 25, 1, ReadWrite, "LIN Break Detection Enable", [
        Enum<"LBKDE_0", 0, "LIN break detect is disabled, normal break character can be detected.">,
        Enum<"LBKDE_1", 1, "LIN break detect is enabled. LIN break character is detected at length of 11 bit times (if M = 0) or 12 (if M = 1) or 13 (M10 = 1).">,
      ]>,
      Field<"BRK13", 26, 1, ReadWrite, "Break Character Generation Length", [
        Enum<"BRK13_0", 0, "Break character is transmitted with length of 9 to 13 bit times.">,
        Enum<"BRK13_1", 1, "Break character is transmitted with length of 12 to 15 bit times.">,
      ]>,
      Field<"RWUID", 27, 1, ReadWrite, "Receive Wake Up Idle Detect", [
        Enum<"RWUID_0", 0, "During receive standby state (RWU = 1), the IDLE bit does not get set upon detection of an idle character. During address match wakeup, the IDLE bit does not set when an address does not match.">,
        Enum<"RWUID_1", 1, "During receive standby state (RWU = 1), the IDLE bit gets set upon detection of an idle character. During address match wakeup, the IDLE bit does set when an address does not match.">,
      ]>,
      Field<"RXINV", 28, 1, ReadWrite, "Receive Data Inversion", [
        Enum<"RXINV_0", 0, "Receive data not inverted.">,
        Enum<"RXINV_1", 1, "Receive data inverted.">,
      ]>,
      Field<"MSBF", 29, 1, ReadWrite, "MSB First", [
        Enum<"MSBF_0", 0, "LSB (bit0) is the first bit that is transmitted following the start bit. Further, the first bit received after the start bit is identified as bit0.">,
        Enum<"MSBF_1", 1, "MSB (bit9, bit8, bit7 or bit6) is the first bit that is transmitted following the start bit depending on the setting of CTRL[M], CTRL[PE] and BAUD[M10]. Further, the first bit received after the start bit is identified as bit9, bit8, bit7 or bit6 depending on the setting of CTRL[M] and CTRL[PE].">,
      ]>,
      Field<"RXEDGIF", 30, 1, ReadWriteOneToClear, "RXD Pin Active Edge Interrupt Flag", [
        Enum<"RXEDGIF_0", 0, "No active edge on the receive pin has occurred.">,
        Enum<"RXEDGIF_1", 1, "An active edge on the receive pin has occurred.">,
      ]>,
      Field<"LBKDIF", 31, 1, ReadWriteOneToClear, "LIN Break Detect Interrupt Flag", [
        Enum<"LBKDIF_0", 0, "No LIN break character has been detected.">,
        Enum<"LBKDIF_1", 1, "LIN break character has been detected.">,
      ]>,
    ], "LPUART Status Register">,
    Register<"CTRL", 0x18, 32, [
      Field<"PT", 0, 1, ReadWrite, "Parity Type", [
        Enum<"PT_0", 0, "Even parity.">,
        Enum<"PT_1", 1, "Odd parity.">,
      ]>,
      Field<"PE", 1, 1, ReadWrite, "Parity Enable", [
        Enum<"PE_0", 0, "No hardware parity generation or checking.">,
        Enum<"PE_1", 1, "Parity enabled.">,
      ]>,
      Field<"ILT", 2, 1, ReadWrite, "Idle Line Type Select", [
        Enum<"ILT_0", 0, "Idle character bit count starts after start bit.">,
        Enum<"ILT_1", 1, "Idle character bit count starts after stop bit.">,
      ]>,
      Field<"WAKE", 3, 1, ReadWrite, "Receiver Wakeup Method Select", [
        Enum<"WAKE_0", 0, "Configures RWU for idle-line wakeup.">,
        Enum<"WAKE_1", 1, "Configures RWU with address-mark wakeup.">,
      ]>,
      Field<"M", 4, 1, ReadWrite, "9-Bit or 8-Bit Mode Select", [
        Enum<"M_0", 0, "Receiver and transmitter use 8-bit data characters.">,
        Enum<"M_1", 1, "Receiver and transmitter use 9-bit data characters.">,
      ]>,
      Field<"RSRC", 5, 1, ReadWrite, "Receiver Source Select", [
        Enum<"RSRC_0", 0, "Provided LOOPS is set, RSRC is cleared, selects internal loop back mode and the LPUART does not use the RXD pin.">,
        Enum<"RSRC_1", 1, "Single-wire LPUART mode where the TXD pin is connected to the transmitter output and receiver input.">,
      ]>,
      Field<"DOZEEN", 6, 1, ReadWrite, "Doze Enable", [
        Enum<"DOZEEN_0", 0, "LPUART is enabled in Doze mode.">,
        Enum<"DOZEEN_1", 1, "LPUART is disabled in Doze mode.">,
      ]>,
      Field<"LOOPS", 7, 1, ReadWrite, "Loop Mode Select", [
        Enum<"LOOPS_0", 0, "Normal operation - RXD and TXD use separate pins.">,
        Enum<"LOOPS_1", 1, "Loop mode or single-wire mode where transmitter outputs are internally connected to receiver input (see RSRC bit).">,
      ]>,
      Field<"IDLECFG", 8, 3, ReadWrite, "Idle Configuration", [
        Enum<"IDLECFG_0", 0, "1 idle character">,
        Enum<"IDLECFG_1", 1, "2 idle characters">,
        Enum<"IDLECFG_2", 2, "4 idle characters">,
        Enum<"IDLECFG_3", 3, "8 idle characters">,
        Enum<"IDLECFG_4", 4, "16 idle characters">,
        Enum<"IDLECFG_5", 5, "32 idle characters">,
        Enum<"IDLECFG_6", 6, "64 idle characters">,
        Enum<"IDLECFG_7", 7, "128 idle characters">,
      ]>,
      Field<"M7", 11, 1, ReadWrite, "7-Bit Mode Select", [
        Enum<"M7_0", 0, "Receiver and transmitter use 8-bit to 10-bit data characters.">,
        Enum<"M7_1", 1, "Receiver and transmitter use 7-bit data characters.">,
      ]>,
      Field<"MA2IE", 14, 1, ReadWrite, "Match 2 Interrupt Enable", [
        Enum<"MA2IE_0", 0, "MA2F interrupt disabled">,
        Enum<"MA2IE_1", 1, "MA2F interrupt enabled">,
      ]>,
      Field<"MA1IE", 15, 1, ReadWrite, "Match 1 Interrupt Enable", [
        Enum<"MA1IE_0", 0, "MA1F interrupt disabled">,
        Enum<"MA1IE_1", 1, "MA1F interrupt enabled">,
      ]>,
      Field<"SBK", 16, 1, ReadWrite, "Send Break", [
        Enum<"SBK_0", 0, "Normal transmitter operation.">,
        Enum<"SBK_1", 1, "Queue break character(s) to be sent.">,
      ]>,
      Field<"RWU", 17, 1, ReadWrite, "Receiver Wakeup Control", [
        Enum<"RWU_0", 0, "Normal receiver operation.">,
        Enum<"RWU_1", 1, "LPUART receiver in standby waiting for wakeup condition.">,
      ]>,
      Field<"RE", 18, 1, ReadWrite, "Receiver Enable", [
        Enum<"RE_0", 0, "Receiver disabled.">,
        Enum<"RE_1", 1, "Receiver enabled.">,
      ]>,
      Field<"TE", 19, 1, ReadWrite, "Transmitter Enable", [
        Enum<"TE_0", 0, "Transmitter disabled.">,
        Enum<"TE_1", 1, "Transmitter enabled.">,
      ]>,
      Field<"ILIE", 20, 1, ReadWrite, "Idle Line Interrupt Enable", [
        Enum<"ILIE_0", 0, "Hardware interrupts from IDLE disabled; use polling.">,
        Enum<"ILIE_1", 1, "Hardware interrupt requested when IDLE flag is 1.">,
      ]>,
      Field<"RIE", 21, 1, ReadWrite, "Receiver Interrupt Enable", [
        Enum<"RIE_0", 0, "Hardware interrupts from RDRF disabled; use polling.">,
        Enum<"RIE_1", 1, "Hardware interrupt requested when RDRF flag is 1.">,
      ]>,
      Field<"TCIE", 22, 1, ReadWrite, "Transmission Complete Interrupt Enable for", [
        Enum<"TCIE_0", 0, "Hardware interrupts from TC disabled; use polling.">,
        Enum<"TCIE_1", 1, "Hardware interrupt requested when TC flag is 1.">,
      ]>,
      Field<"TIE", 23, 1, ReadWrite, "Transmit Interrupt Enable", [
        Enum<"TIE_0", 0, "Hardware interrupts from TDRE disabled; use polling.">,
        Enum<"TIE_1", 1, "Hardware interrupt requested when TDRE flag is 1.">,
      ]>,
      Field<"PEIE", 24, 1, ReadWrite, "Parity Error Interrupt Enable", [
        Enum<"PEIE_0", 0, "PF interrupts disabled; use polling).">,
        Enum<"PEIE_1", 1, "Hardware interrupt requested when PF is set.">,
      ]>,
      Field<"FEIE", 25, 1, ReadWrite, "Framing Error Interrupt Enable", [
        Enum<"FEIE_0", 0, "FE interrupts disabled; use polling.">,
        Enum<"FEIE_1", 1, "Hardware interrupt requested when FE is set.">,
      ]>,
      Field<"NEIE", 26, 1, ReadWrite, "Noise Error Interrupt Enable", [
        Enum<"NEIE_0", 0, "NF interrupts disabled; use polling.">,
        Enum<"NEIE_1", 1, "Hardware interrupt requested when NF is set.">,
      ]>,
      Field<"ORIE", 27, 1, ReadWrite, "Overrun Interrupt Enable", [
        Enum<"ORIE_0", 0, "OR interrupts disabled; use polling.">,
        Enum<"ORIE_1", 1, "Hardware interrupt requested when OR is set.">,
      ]>,
      Field<"TXINV", 28, 1, ReadWrite, "Transmit Data Inversion", [
        Enum<"TXINV_0", 0, "Transmit data not inverted.">,
        Enum<"TXINV_1", 1, "Transmit data inverted.">,
      ]>,
      Field<"TXDIR", 29, 1, ReadWrite, "TXD Pin Direction in Single-Wire Mode", [
        Enum<"TXDIR_0", 0, "TXD pin is an input in single-wire mode.">,
        Enum<"TXDIR_1", 1, "TXD pin is an output in single-wire mode.">,
      ]>,
      Field<"R9T8", 30, 1, ReadWrite, "Receive Bit 9 / Transmit Bit 8">,
      Field<"R8T9", 31, 1, ReadWrite, "Receive Bit 8 / Transmit Bit 9">,
    ], "LPUART Control Register">,
    Register<"DATA", 0x1c, 32, [
      Field<"R0T0", 0, 1, ReadWrite, "R0T0">,
      Field<"R1T1", 1, 1, ReadWrite, "R1T1">,
      Field<"R2T2", 2, 1, ReadWrite, "R2T2">,
      Field<"R3T3", 3, 1, ReadWrite, "R3T3">,
      Field<"R4T4", 4, 1, ReadWrite, "R4T4">,
      Field<"R5T5", 5, 1, ReadWrite, "R5T5">,
      Field<"R6T6", 6, 1, ReadWrite, "R6T6">,
      Field<"R7T7", 7, 1, ReadWrite, "R7T7">,
      Field<"R8T8", 8, 1, ReadWrite, "R8T8">,
      Field<"R9T9", 9, 1, ReadWrite, "R9T9">,
      Field<"IDLINE", 11, 1, Read, "Idle Line", [
        Enum<"IDLINE_0", 0, "Receiver was not idle before receiving this character.">,
        Enum<"IDLINE_1", 1, "Receiver was idle before receiving this character.">,
      ]>,
      Field<"RXEMPT", 12, 1, Read, "Receive Buffer Empty", [
        Enum<"RXEMPT_0", 0, "Receive buffer contains valid data.">,
        Enum<"RXEMPT_1", 1, "Receive buffer is empty, data returned on read is not valid.">,
      ]>,
      Field<"FRETSC", 13, 1, ReadWrite, "Frame Error / Transmit Special Character", [
        Enum<"FRETSC_0", 0, "The dataword was received without a frame error on read, or transmit a normal character on write.">,
        Enum<"FRETSC_1", 1, "The dataword was received with a frame error, or transmit an idle or break character on transmit.">,
      ]>,
      Field<"PARITYE", 14, 1, Read, "PARITYE", [
        Enum<"PARITYE_0", 0, "The dataword was received without a parity error.">,
        Enum<"PARITYE_1", 1, "The dataword was received with a parity error.">,
      ]>,
      Field<"NOISY", 15, 1, Read, "NOISY", [
        Enum<"NOISY_0", 0, "The dataword was received without noise.">,
        Enum<"NOISY_1", 1, "The data was received with noise.">,
      ]>,
    ], "LPUART Data Register">,
    Register<"MATCH", 0x20, 32, [
      Field<"MA1", 0, 10, ReadWrite, "Match Address 1">,
      Field<"MA2", 16, 10, ReadWrite, "Match Address 2">,
    ], "LPUART Match Address Register">,
    Register<"MODIR", 0x24, 32, [
      Field<"TXCTSE", 0, 1, ReadWrite, "Transmitter clear-to-send enable", [
        Enum<"TXCTSE_0", 0, "CTS has no effect on the transmitter.">,
        Enum<"TXCTSE_1", 1, "Enables clear-to-send operation. The transmitter checks the state of CTS each time it is ready to send a character. If CTS is asserted, the character is sent. If CTS is deasserted, the signal TXD remains in the mark state and transmission is delayed until CTS is asserted. Changes in CTS as a character is being sent do not affect its transmission.">,
      ]>,
      Field<"TXRTSE", 1, 1, ReadWrite, "Transmitter request-to-send enable", [
        Enum<"TXRTSE_0", 0, "The transmitter has no effect on RTS.">,
        Enum<"TXRTSE_1", 1, "When a character is placed into an empty transmitter data buffer , RTS asserts one bit time before the start bit is transmitted. RTS deasserts one bit time after all characters in the transmitter data buffer and shift register are completely sent, including the last stop bit.">,
      ]>,
      Field<"TXRTSPOL", 2, 1, ReadWrite, "Transmitter request-to-send polarity", [
        Enum<"TXRTSPOL_0", 0, "Transmitter RTS is active low.">,
        Enum<"TXRTSPOL_1", 1, "Transmitter RTS is active high.">,
      ]>,
      Field<"RXRTSE", 3, 1, ReadWrite, "Receiver request-to-send enable", [
        Enum<"RXRTSE_0", 0, "The receiver has no effect on RTS.">,
        Enum<"RXRTSE_1", 1, "RTS is deasserted if the receiver data register is full or a start bit has been detected that would cause the receiver data register to become full. RTS is asserted if the receiver data register is not full and has not detected a start bit that would cause the receiver data register to become full.">,
      ]>,
      Field<"TXCTSC", 4, 1, ReadWrite, "Transmit CTS Configuration", [
        Enum<"TXCTSC_0", 0, "CTS input is sampled at the start of each character.">,
        Enum<"TXCTSC_1", 1, "CTS input is sampled when the transmitter is idle.">,
      ]>,
      Field<"TXCTSSRC", 5, 1, ReadWrite, "Transmit CTS Source", [
        Enum<"TXCTSSRC_0", 0, "CTS input is the CTS_B pin.">,
        Enum<"TXCTSSRC_1", 1, "CTS input is the inverted Receiver Match result.">,
      ]>,
      Field<"RTSWATER", 8, 2, ReadWrite, "Receive RTS Configuration">,
      Field<"TNP", 16, 2, ReadWrite, "Transmitter narrow pulse", [
        Enum<"TNP_0", 0, "1/OSR.">,
        Enum<"TNP_1", 1, "2/OSR.">,
        Enum<"TNP_2", 2, "3/OSR.">,
        Enum<"TNP_3", 3, "4/OSR.">,
      ]>,
      Field<"IREN", 18, 1, ReadWrite, "Infrared enable", [
        Enum<"IREN_0", 0, "IR disabled.">,
        Enum<"IREN_1", 1, "IR enabled.">,
      ]>,
    ], "LPUART Modem IrDA Register">,
    Register<"FIFO", 0x28, 32, [
      Field<"RXFIFOSIZE", 0, 3, Read, "Receive FIFO Buffer Depth", [
        Enum<"RXFIFOSIZE_0", 0, "Receive FIFO/Buffer depth = 1 dataword.">,
        Enum<"RXFIFOSIZE_1", 1, "Receive FIFO/Buffer depth = 4 datawords.">,
        Enum<"RXFIFOSIZE_2", 2, "Receive FIFO/Buffer depth = 8 datawords.">,
        Enum<"RXFIFOSIZE_3", 3, "Receive FIFO/Buffer depth = 16 datawords.">,
        Enum<"RXFIFOSIZE_4", 4, "Receive FIFO/Buffer depth = 32 datawords.">,
        Enum<"RXFIFOSIZE_5", 5, "Receive FIFO/Buffer depth = 64 datawords.">,
        Enum<"RXFIFOSIZE_6", 6, "Receive FIFO/Buffer depth = 128 datawords.">,
        Enum<"RXFIFOSIZE_7", 7, "Receive FIFO/Buffer depth = 256 datawords.">,
      ]>,
      Field<"RXFE", 3, 1, ReadWrite, "Receive FIFO Enable", [
        Enum<"RXFE_0", 0, "Receive FIFO is not enabled. Buffer is depth 1.">,
        Enum<"RXFE_1", 1, "Receive FIFO is enabled. Buffer is depth indicted by RXFIFOSIZE.">,
      ]>,
      Field<"TXFIFOSIZE", 4, 3, Read, "Transmit FIFO Buffer Depth", [
        Enum<"TXFIFOSIZE_0", 0, "Transmit FIFO/Buffer depth = 1 dataword.">,
        Enum<"TXFIFOSIZE_1", 1, "Transmit FIFO/Buffer depth = 4 datawords.">,
        Enum<"TXFIFOSIZE_2", 2, "Transmit FIFO/Buffer depth = 8 datawords.">,
        Enum<"TXFIFOSIZE_3", 3, "Transmit FIFO/Buffer depth = 16 datawords.">,
        Enum<"TXFIFOSIZE_4", 4, "Transmit FIFO/Buffer depth = 32 datawords.">,
        Enum<"TXFIFOSIZE_5", 5, "Transmit FIFO/Buffer depth = 64 datawords.">,
        Enum<"TXFIFOSIZE_6", 6, "Transmit FIFO/Buffer depth = 128 datawords.">,
        Enum<"TXFIFOSIZE_7", 7, "Transmit FIFO/Buffer depth = 256 datawords">,
      ]>,
      Field<"TXFE", 7, 1, ReadWrite, "Transmit FIFO Enable", [
        Enum<"TXFE_0", 0, "Transmit FIFO is not enabled. Buffer is depth 1.">,
        Enum<"TXFE_1", 1, "Transmit FIFO is enabled. Buffer is depth indicated by TXFIFOSIZE.">,
      ]>,
      Field<"RXUFE", 8, 1, ReadWrite, "Receive FIFO Underflow Interrupt Enable", [
        Enum<"RXUFE_0", 0, "RXUF flag does not generate an interrupt to the host.">,
        Enum<"RXUFE_1", 1, "RXUF flag generates an interrupt to the host.">,
      ]>,
      Field<"TXOFE", 9, 1, ReadWrite, "Transmit FIFO Overflow Interrupt Enable", [
        Enum<"TXOFE_0", 0, "TXOF flag does not generate an interrupt to the host.">,
        Enum<"TXOFE_1", 1, "TXOF flag generates an interrupt to the host.">,
      ]>,
      Field<"RXIDEN", 10, 3, ReadWrite, "Receiver Idle Empty Enable", [
        Enum<"RXIDEN_0", 0, "Disable RDRF assertion due to partially filled FIFO when receiver is idle.">,
        Enum<"RXIDEN_1", 1, "Enable RDRF assertion due to partially filled FIFO when receiver is idle for 1 character.">,
        Enum<"RXIDEN_2", 2, "Enable RDRF assertion due to partially filled FIFO when receiver is idle for 2 characters.">,
        Enum<"RXIDEN_3", 3, "Enable RDRF assertion due to partially filled FIFO when receiver is idle for 4 characters.">,
        Enum<"RXIDEN_4", 4, "Enable RDRF assertion due to partially filled FIFO when receiver is idle for 8 characters.">,
        Enum<"RXIDEN_5", 5, "Enable RDRF assertion due to partially filled FIFO when receiver is idle for 16 characters.">,
        Enum<"RXIDEN_6", 6, "Enable RDRF assertion due to partially filled FIFO when receiver is idle for 32 characters.">,
        Enum<"RXIDEN_7", 7, "Enable RDRF assertion due to partially filled FIFO when receiver is idle for 64 characters.">,
      ]>,
      Field<"RXFLUSH", 14, 1, ReadWrite, "Receive FIFO/Buffer Flush", [
        Enum<"RXFLUSH_0", 0, "No flush operation occurs.">,
        Enum<"RXFLUSH_1", 1, "All data in the receive FIFO/buffer is cleared out.">,
      ]>,
      Field<"TXFLUSH", 15, 1, ReadWrite, "Transmit FIFO/Buffer Flush", [
        Enum<"TXFLUSH_0", 0, "No flush operation occurs.">,
        Enum<"TXFLUSH_1", 1, "All data in the transmit FIFO/Buffer is cleared out.">,
      ]>,
      Field<"RXUF", 16, 1, ReadWriteOneToClear, "Receiver Buffer Underflow Flag", [
        Enum<"RXUF_0", 0, "No receive buffer underflow has occurred since the last time the flag was cleared.">,
        Enum<"RXUF_1", 1, "At least one receive buffer underflow has occurred since the last time the flag was cleared.">,
      ]>,
      Field<"TXOF", 17, 1, ReadWriteOneToClear, "Transmitter Buffer Overflow Flag", [
        Enum<"TXOF_0", 0, "No transmit buffer overflow has occurred since the last time the flag was cleared.">,
        Enum<"TXOF_1", 1, "At least one transmit buffer overflow has occurred since the last time the flag was cleared.">,
      ]>,
      Field<"RXEMPT", 22, 1, Read, "Receive Buffer/FIFO Empty", [
        Enum<"RXEMPT_0", 0, "Receive buffer is not empty.">,
        Enum<"RXEMPT_1", 1, "Receive buffer is empty.">,
      ]>,
      Field<"TXEMPT", 23, 1, Read, "Transmit Buffer/FIFO Empty", [
        Enum<"TXEMPT_0", 0, "Transmit buffer is not empty.">,
        Enum<"TXEMPT_1", 1, "Transmit buffer is empty.">,
      ]>,
    ], "LPUART FIFO Register">,
    Register<"WATER", 0x2c, 32, [
      Field<"TXWATER", 0, 2, ReadWrite, "Transmit Watermark">,
      Field<"TXCOUNT", 8, 3, Read, "Transmit Counter">,
      Field<"RXWATER", 16, 2, ReadWrite, "Receive Watermark">,
      Field<"RXCOUNT", 24, 3, Read, "Receive Counter">,
    ], "LPUART Watermark Register">,
  ];
}

class LPUART1Instance<string Name, int Base> : PeripheralInstance<Name, Base, LPUART1Peripheral>;
def LPUART1 : LPUART1Instance<"LPUART1", 0x40184000>;
def LPUART2 : LPUART1Instance<"LPUART2", 0x40188000>;
def LPUART3 : LPUART1Instance<"LPUART3", 0x4018c000>;
def LPUART4 : LPUART1Instance<"LPUART4", 0x40190000>;
def LPUART5 : LPUART1Instance<"LPUART5", 0x40194000>;
def LPUART6 : LPUART1Instance<"LPUART6", 0x40198000>;
def LPUART7 : LPUART1Instance<"LPUART7", 0x4019c000>;
def LPUART8 : LPUART1Instance<"LPUART8", 0x401a0000>;

#endif // _PERIPHERALS_LPUART1_TD
