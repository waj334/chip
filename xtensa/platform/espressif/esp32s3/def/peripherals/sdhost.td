#ifndef _PERIPHERALS_SDHOST_TD
#define _PERIPHERALS_SDHOST_TD

include "base.td"

def SDHOSTPeripheral : PeripheralType<"SDHOST", "SD/MMC Host Controller"> {
  let accessWidth = 32;
  let registers = [
    Register<"CTRL", 0x0, 32, [
      Field<"CONTROLLER_RESET", 0, 1, ReadWriteOneToSet, "To reset controller, firmware should set this bit. This bit is auto-cleared after two AHB and two sdhost_cclk_in clock cycles.">,
      Field<"FIFO_RESET", 1, 1, ReadWriteOneToSet, "To reset FIFO, firmware should set bit to 1. This bit is auto-cleared after completion of reset operation. Note: FIFO pointers will be out of reset after 2 cycles of system clocks in addition to synchronization delay (2 cycles of card clock), after the fifo_reset is cleared.">,
      Field<"DMA_RESET", 2, 1, ReadWriteOneToSet, "To reset DMA interface, firmware should set bit to 1. This bit is auto-cleared after two AHB clocks.">,
      Field<"INT_ENABLE", 4, 1, ReadWrite, "Global interrupt enable/disable bit. 0: Disable; 1: Enable.">,
      Field<"READ_WAIT", 6, 1, ReadWrite, "For sending read-wait to SDIO cards.">,
      Field<"SEND_IRQ_RESPONSE", 7, 1, ReadWrite, "Bit automatically clears once response is sent. To wait for MMC card interrupts, host issues CMD40 and waits for interrupt response from MMC card(s). In the meantime, if host wants SD/MMC to exit waiting for interrupt state, it can set this bit, at which time SD/MMC command state-machine sends CMD40 response on bus and returns to idle state.">,
      Field<"ABORT_READ_DATA", 8, 1, ReadWrite, "After a suspend-command is issued during a read-operation, software polls the card to find when the suspend-event occurred. Once the suspend-event has occurred, software sets the bit which will reset the data state machine that is waiting for the next block of data. This bit is automatically cleared once the data state machine is reset to idle.">,
      Field<"SEND_CCSD", 9, 1, ReadWrite, "When set, SD/MMC sends CCSD to the CE-ATA device. Software sets this bit only if the current command is expecting CCS (that is, RW_BLK), and if interrupts are enabled for the CE-ATA device. Once the CCSD pattern is sent to the device, SD/MMC automatically clears the SDHOST_SEND_CCSD bit. It also sets the Command Done (CD) bit in the SDHOST_RINTSTS_REG register, and generates an interrupt for the host, in case the Command Done interrupt is not masked. NOTE: Once the SDHOST_SEND_CCSD bit is set, it takes two card clock cycles to drive the CCSD on the CMD line. Due to this, within the boundary conditions the CCSD may be sent to the CE-ATA device, even if the device has signalled CCS.">,
      Field<"SEND_AUTO_STOP_CCSD", 10, 1, ReadWrite, "Always Set SDHOST_SEND_AUTO_STOP_CCSD and SDHOST_SEND_CCSD bits together; SDHOST_SEND_AUTO_STOP_CCSD should not be set independently of send_ccsd. When set, SD/MMC automatically sends an internally-generated STOP command (CMD12) to the CE-ATA device. After sending this internally-generated STOP command, the Auto Command Done (ACD) bit in SDHOST_RINTSTS_REG is set and an interrupt is generated for the host, in case the ACD interrupt is not masked. After sending the Command Completion Signal Disable (CCSD), SD/MMC automatically clears the SDHOST_SEND_AUTO_STOP_CCSD bit.">,
      Field<"CEATA_DEVICE_INTERRUPT_STATUS", 11, 1, ReadWrite, "Software should appropriately write to this bit after the power-on reset or any other reset to the CE-ATA device. After reset, the CE-ATA device's interrupt is usually disabled (nIEN = 1). If the host enables the CE-ATA device's interrupt, then software should set this bit.">,
    ], "Control register">,
    Register<"CLKDIV", 0x8, 32, [
      Field<"CLK_DIVIDER0", 0, 8, ReadWrite, "Clock divider0 value. Clock divisor is 2*n, where n = 0 bypasses the divider (divisor of 1). For example, a value of 1 means divided by 2*1 = 2, a value of 0xFF means divided by 2*255 = 510, and so on.">,
      Field<"CLK_DIVIDER1", 8, 8, ReadWrite, "Clock divider1 value. Clock divisor is 2*n, where n = 0 bypasses the divider (divisor of 1). For example, a value of 1 means divided by 2*1 = 2, a value of 0xFF means divided by 2*255 = 510, and so on.">,
      Field<"CLK_DIVIDER2", 16, 8, ReadWrite, "Clock divider2 value. Clock divisor is 2*n, where n = 0 bypasses the divider (divisor of 1). For example, a value of 1 means divided by 2*1 = 2, a value of 0xFF means divided by 2*255 = 510, and so on.">,
      Field<"CLK_DIVIDER3", 24, 8, ReadWrite, "Clock divider3 value. Clock divisor is 2*n, where n = 0 bypasses the divider (divisor of 1). For example, a value of 1 means divided by 2*1 = 2, a value of 0xFF means divided by 2*255 = 510, and so on.">,
    ], "Clock divider configuration register">,
    Register<"CLKSRC", 0xc, 32, [
      Field<"CLKSRC", 0, 4, ReadWrite, "Clock divider source for two SD cards is supported. Each card has two bits assigned to it. For example, bit[1:0] are assigned for card 0, bit[3:2] are assigned for card 1. Card 0 maps and internally routes clock divider[0:3] outputs to cclk_out[1:0] pins, depending on bit value. 00 : Clock divider 0; 01 : Clock divider 1; 10 : Clock divider 2; 11 : Clock divider 3.">,
    ], "Clock source selection register">,
    Register<"CLKENA", 0x10, 32, [
      Field<"CCLK_ENABLE", 0, 2, ReadWrite, "Clock-enable control for two SD card clocks and one MMC card clock is supported. One bit per card. 0: Clock disabled; 1: Clock enabled.">,
      Field<"LP_ENABLE", 16, 2, ReadWrite, "Disable clock when the card is in IDLE state. One bit per card. 0: clock disabled; 1: clock enabled.">,
    ], "Clock enable register">,
    Register<"TMOUT", 0x14, 32, [
      Field<"RESPONSE_TIMEOUT", 0, 8, ReadWrite, "Response timeout value. Value is specified in terms of number of card output clocks, i.e., sdhost_cclk_out.">,
      Field<"DATA_TIMEOUT", 8, 24, ReadWrite, "Value for card data read timeout. This value is also used for data starvation by host timeout. The timeout counter is started only after the card clock is stopped. This value is specified in number of card output clocks, i.e. sdhost_cclk_out of the selected card. NOTE: The software timer should be used if the timeout value is in the order of 100 ms. In this case, read data timeout interrupt needs to be disabled.">,
    ], "Data and response timeout configuration register">,
    Register<"CTYPE", 0x18, 32, [
      Field<"CARD_WIDTH4", 0, 2, ReadWrite, "One bit per card indicates if card is 1-bit or 4-bit mode. 0: 1-bit mode; 1: 4-bit mode. Bit[1:0] correspond to card[1:0] respectively.">,
      Field<"CARD_WIDTH8", 16, 2, ReadWrite, "One bit per card indicates if card is in 8-bit mode. 0: Non 8-bit mode; 1: 8-bit mode. Bit[17:16] correspond to card[1:0] respectively.">,
    ], "Card bus width configuration register">,
    Register<"BLKSIZ", 0x1c, 32, [
      Field<"BLOCK_SIZE", 0, 16, ReadWrite, "Block size.">,
    ], "Card data block size configuration register">,
    Register<"BYTCNT", 0x20, 32, [
      Field<"BYTE_COUNT", 0, 32, ReadWrite, "Number of bytes to be transferred, should be an integral multiple of Block Size for block transfers. For data transfers of undefined byte lengths, byte count should be set to 0. When byte count is set to 0, it is the responsibility of host to explicitly send stop/abort command to terminate data transfer.">,
    ], "Data transfer length configuration register">,
    Register<"INTMASK", 0x24, 32, [
      Field<"INT_MASK", 0, 16, ReadWrite, "These bits used to mask unwanted interrupts. A value of 0 masks interrupt, and a value of 1 enables the interrupt. Bit 15 (EBE): End-bit error/no CRC error; Bit 14 (ACD): Auto command done; Bit 13 (SBE/BCI): Rx Start Bit Error; Bit 12 (HLE): Hardware locked write error; Bit 11 (FRUN): FIFO underrun/overrun error; Bit 10 (HTO): Data starvation-by-host timeout; Bit 9 (DRTO): Data read timeout; Bit 8 (RTO): Response timeout; Bit 7 (DCRC): Data CRC error; Bit 6 (RCRC): Response CRC error; Bit 5 (RXDR): Receive FIFO data request; Bit 4 (TXDR): Transmit FIFO data request; Bit 3 (DTO): Data transfer over; Bit 2 (CD): Command done; Bit 1 (RE): Response error; Bit 0 (CD): Card detect.">,
      Field<"SDIO_INT_MASK", 16, 2, ReadWrite, "SDIO interrupt mask, one bit for each card. Bit[17:16] correspond to card[15:0] respectively. When masked, SDIO interrupt detection for that card is disabled. 0 masks an interrupt, and 1 enables an interrupt.">,
    ], "SDIO interrupt mask register">,
    Register<"CMDARG", 0x28, 32, [
      Field<"CMDARG", 0, 32, ReadWrite, "Value indicates command argument to be passed to the card.">,
    ], "Command argument data register">,
    Register<"CMD", 0x2c, 32, [
      Field<"INDEX", 0, 6, ReadWrite, "Command index.">,
      Field<"RESPONSE_EXPECT", 6, 1, ReadWrite, "0: No response expected from card; 1: Response expected from card.">,
      Field<"RESPONSE_LENGTH", 7, 1, ReadWrite, "0: Short response expected from card; 1: Long response expected from card.">,
      Field<"CHECK_RESPONSE_CRC", 8, 1, ReadWrite, "0: Do not check; 1: Check response CRC. Some of command responses do not return valid CRC bits. Software should disable CRC checks for those commands in order to disable CRC checking by controller.">,
      Field<"DATA_EXPECTED", 9, 1, ReadWrite, "0: No data transfer expected; 1: Data transfer expected.">,
      Field<"READ_WRITE", 10, 1, ReadWrite, "0: Read from card; 1: Write to card. Don't care if no data is expected from card.">,
      Field<"TRANSFER_MODE", 11, 1, ReadWrite, "0: Block data transfer command; 1: Stream data transfer command. Don't care if no data expected.">,
      Field<"SEND_AUTO_STOP", 12, 1, ReadWrite, "0: No stop command is sent at the end of data transfer; 1: Send stop command at the end of data transfer.">,
      Field<"WAIT_PRVDATA_COMPLETE", 13, 1, ReadWrite, "0: Send command at once, even if previous data transfer has not completed; 1: Wait for previous data transfer to complete before sending Command. The SDHOST_WAIT_PRVDATA_COMPLETE] = 0 option is typically used to query status of card during data transfer or to stop current data transfer. SDHOST_CARD_NUMBERr should be same as in previous command.">,
      Field<"STOP_ABORT_CMD", 14, 1, ReadWrite, "0: Neither stop nor abort command can stop current data transfer. If abort is sent to function-number currently selected or not in data-transfer mode, then bit should be set to 0; 1: Stop or abort command intended to stop current data transfer in progress. When open-ended or predefined data transfer is in progress, and host issues stop or abort command to stop data transfer, bit should be set so that command/data state-machines of CIU can return correctly to idle state.">,
      Field<"SEND_INITIALIZATION", 15, 1, ReadWrite, "0: Do not send initialization sequence (80 clocks of 1) before sending this command; 1: Send initialization sequence before sending this command. After powered on, 80 clocks must be sent to card for initialization before sending any commands to card. Bit should be set while sending first command to card so that controller will initialize clocks before sending command to card.">,
      Field<"CARD_NUMBER", 16, 5, ReadWrite, "Card number in use. Represents physical slot number of card being accessed. In SD-only mode, up to two cards are supported.">,
      Field<"UPDATE_CLOCK_REGISTERS_ONLY", 21, 1, ReadWrite, "0: Normal command sequence; 1: Do not send commands, just update clock register value into card clock domain. Following register values are transferred into card clock domain: CLKDIV, CLRSRC, and CLKENA. Changes card clocks (change frequency, truncate off or on, and set low-frequency mode). This is provided in order to change clock frequency or stop clock without having to send command to cards. During normal command sequence, when sdhost_update_clock_registers_only = 0, following control registers are transferred from BIU to CIU: CMD, CMDARG, TMOUT, CTYPE, BLKSIZ, and BYTCNT. CIU uses new register values for new command sequence to card(s). When bit is set, there are no Command Done interrupts because no command is sent to SD_MMC_CEATA cards.">,
      Field<"READ_CEATA_DEVICE", 22, 1, ReadWrite, "Read access flag. 0: Host is not performing read access (RW_REG or RW_BLK)towards CE-ATA device; 1: Host is performing read access (RW_REG or RW_BLK) towards CE-ATA device. Software should set this bit to indicate that CE-ATA device is being accessed for read transfer. This bit is used to disable read data timeout indication while performing CE-ATA read transfers. Maximum value of I/O transmission delay can be no less than 10 seconds. SD/MMC should not indicate read data timeout while waiting for data from CE-ATA device.">,
      Field<"CCS_EXPECTED", 23, 1, ReadWrite, "Expected Command Completion Signal (CCS) configuration. 0: Interrupts are not enabled in CE-ATA device (nIEN = 1 in ATA control register), or command does not expect CCS from device; 1: Interrupts are enabled in CE-ATA device (nIEN = 0), and RW_BLK command expects command completion signal from CE-ATA device. If the command expects Command Completion Signal (CCS) from the CE-ATA device, the software should set this control bit. SD/MMC sets Data Transfer Over (DTO) bit in RINTSTS register and generates interrupt to host if Data Transfer Over interrupt is not masked.">,
      Field<"USE_HOLE", 29, 1, ReadWrite, "Use Hold Register. 0: CMD and DATA sent to card bypassing HOLD Register; 1: CMD and DATA sent to card through the HOLD Register.">,
      Field<"START_CMD", 31, 1, ReadWriteOneToSet, "Start command. Once command is served by the CIU, this bit is automatically cleared. When this bit is set, host should not attempt to write to any command registers. If a write is attempted, hardware lock error is set in raw interrupt register. Once command is sent and a response is received from SD_MMC_CEATA cards, Command Done bit is set in the raw interrupt Register.">,
    ], "Command and boot configuration register">,
    Register<"RESP0", 0x30, 32, [
      Field<"RESPONSE0", 0, 32, Read, "Bit[31:0] of response.">,
    ], "Response data register">,
    Register<"RESP1", 0x34, 32, [
      Field<"RESPONSE1", 0, 32, Read, "Bit[63:32] of long response.">,
    ], "Long response data register">,
    Register<"RESP2", 0x38, 32, [
      Field<"RESPONSE2", 0, 32, Read, "Bit[95:64] of long response.">,
    ], "Long response data register">,
    Register<"RESP3", 0x3c, 32, [
      Field<"RESPONSE3", 0, 32, Read, "Bit[127:96] of long response.">,
    ], "Long response data register">,
    Register<"MINTSTS", 0x40, 32, [
      Field<"INT_STATUS_MSK", 0, 16, Read, "Interrupt enabled only if corresponding bit in interrupt mask register is set. Bit 15 (EBE): End-bit error/no CRC error; Bit 14 (ACD): Auto command done; Bit 13 (SBE/BCI): RX Start Bit Error; Bit 12 (HLE): Hardware locked write error; Bit 11 (FRUN): FIFO underrun/overrun error; Bit 10 (HTO): Data starvation by host timeout (HTO); Bit 9 (DTRO): Data read timeout; Bit 8 (RTO): Response timeout; Bit 7 (DCRC): Data CRC error; Bit 6 (RCRC): Response CRC error; Bit 5 (RXDR): Receive FIFO data request; Bit 4 (TXDR): Transmit FIFO data request; Bit 3 (DTO): Data transfer over; Bit 2 (CD): Command done; Bit 1 (RE): Response error; Bit 0 (CD): Card detect.">,
      Field<"SDIO_INTERRUPT_MSK", 16, 2, Read, "Interrupt from SDIO card, one bit for each card. Bit[17:16] correspond to card1 and card0, respectively. SDIO interrupt for card is enabled only if corresponding sdhost_sdio_int_mask bit is set in Interrupt mask register (Setting mask bit enables interrupt).">,
    ], "Masked interrupt status register">,
    Register<"RINTSTS", 0x44, 32, [
      Field<"INT_STATUS_RAW", 0, 16, ReadWriteOneToClear, "Setting a bit clears the corresponding interrupt and writing 0 has no effect. Bits are logged regardless of interrupt mask status. Bit 15 (EBE): End-bit error/no CRC error; Bit 14 (ACD): Auto command done; Bit 13 (SBE/BCI): RX Start Bit Error; Bit 12 (HLE): Hardware locked write error; Bit 11 (FRUN): FIFO underrun/overrun error; Bit 10 (HTO): Data starvation by host timeout (HTO); Bit 9 (DTRO): Data read timeout; Bit 8 (RTO): Response timeout; Bit 7 (DCRC): Data CRC error; Bit 6 (RCRC): Response CRC error; Bit 5 (RXDR): Receive FIFO data request; Bit 4 (TXDR): Transmit FIFO data request; Bit 3 (DTO): Data transfer over; Bit 2 (CD): Command done; Bit 1 (RE): Response error; Bit 0 (CD): Card detect.">,
      Field<"SDIO_INTERRUPT_RAW", 16, 2, ReadWriteOneToClear, "Interrupt from SDIO card, one bit for each card. Bit[17:16] correspond to card1 and card0, respectively. Setting a bit clears the corresponding interrupt bit and writing 0 has no effect. 0: No SDIO interrupt from card; 1: SDIO interrupt from card.">,
    ], "Raw interrupt status register">,
    Register<"STATUS", 0x48, 32, [
      Field<"FIFO_RX_WATERMARK", 0, 1, Read, "FIFO reached Receive watermark level, not qualified with data transfer.">,
      Field<"FIFO_TX_WATERMARK", 1, 1, Read, "FIFO reached Transmit watermark level, not qualified with data transfer.">,
      Field<"FIFO_EMPTY", 2, 1, Read, "FIFO is empty status.">,
      Field<"FIFO_FULL", 3, 1, Read, "FIFO is full status.">,
      Field<"COMMAND_FSM_STATES", 4, 4, Read, "Command FSM states. 0: Idle; 1: Send init sequence; 2: Send cmd start bit; 3: Send cmd tx bit; 4: Send cmd index + arg; 5: Send cmd crc7; 6: Send cmd end bit; 7: Receive resp start bit; 8: Receive resp IRQ response; 9: Receive resp tx bit; 10: Receive resp cmd idx; 11: Receive resp data; 12: Receive resp crc7; 13: Receive resp end bit; 14: Cmd path wait NCC; 15: Wait, cmd-to-response turnaround.">,
      Field<"DATA_3_STATUS", 8, 1, Read, "Raw selected sdhost_card_data[3], checks whether card is present. 0: card not present; 1: card present.">,
      Field<"DATA_BUSY", 9, 1, Read, "Inverted version of raw selected sdhost_card_data[0]. 0: Card data not busy; 1: Card data busy.">,
      Field<"DATA_STATE_MC_BUSY", 10, 1, Read, "Data transmit or receive state-machine is busy.">,
      Field<"RESPONSE_INDEX", 11, 6, Read, "Index of previous response, including any auto-stop sent by core.">,
      Field<"FIFO_COUNT", 17, 13, Read, "FIFO count, number of filled locations in FIFO.">,
    ], "SD/MMC status register">,
    Register<"FIFOTH", 0x4c, 32, [
      Field<"TX_WMARK", 0, 12, ReadWrite, "FIFO threshold watermark level when transmitting data to card. When FIFO data count is less than or equal to this number, DMA/FIFO request is raised. If Interrupt is enabled, then interrupt occurs. During end of packet, request or interrupt is generated, regardless of threshold programming.In non-DMA mode, when transmit FIFO threshold (TXDR) interrupt is enabled, then interrupt is generated instead of DMA request. During end of packet, on last interrupt, host is responsible for filling FIFO with only required remaining bytes (not before FIFO is full or after CIU completes data transfers, because FIFO may not be empty). In DMA mode, at end of packet, if last transfer is less than burst size, DMA controller does single cycles until required bytes are transferred.">,
      Field<"RX_WMARK", 16, 11, ReadWrite, "FIFO threshold watermark level when receiving data to card.When FIFO data count reaches greater than this number , DMA/FIFO request is raised. During end of packet, request is generated regardless of threshold programming in order to complete any remaining data.In non-DMA mode, when receiver FIFO threshold (RXDR) interrupt is enabled, then interrupt is generated instead of DMA request.During end of packet, interrupt is not generated if threshold programming is larger than any remaining data. It is responsibility of host to read remaining bytes on seeing Data Transfer Done interrupt.In DMA mode, at end of packet, even if remaining bytes are less than threshold, DMA request does single transfers to flush out any remaining bytes before Data Transfer Done interrupt is set.">,
      Field<"DMA_MULTIPLE_TRANSACTION_SIZE", 28, 3, ReadWrite, "Burst size of multiple transaction, should be programmed same as DMA controller multiple-transaction-size SDHOST_SRC/DEST_MSIZE. 000: 1-byte transfer; 001: 4-byte transfer; 010: 8-byte transfer; 011: 16-byte transfer; 100: 32-byte transfer; 101: 64-byte transfer; 110: 128-byte transfer; 111: 256-byte transfer.">,
    ], "FIFO configuration register">,
    Register<"CDETECT", 0x50, 32, [
      Field<"CARD_DETECT_N", 0, 2, Read, "Value on sdhost_card_detect_n input ports (1 bit per card), read-only bits. 0 represents presence of card. Only NUM_CARDS number of bits are implemented.">,
    ], "Card detect register">,
    Register<"WRTPRT", 0x54, 32, [
      Field<"WRITE_PROTECT", 0, 2, Read, "Value on sdhost_card_write_prt input ports (1 bit per card). 1 represents write protection. Only NUM_CARDS number of bits are implemented.">,
    ], "Card write protection (WP) status register">,
    Register<"TCBCNT", 0x5c, 32, [
      Field<"TCBCNT", 0, 32, Read, "Number of bytes transferred by CIU unit to card.">,
    ], "Transferred byte count register">,
    Register<"TBBCNT", 0x60, 32, [
      Field<"TBBCNT", 0, 32, Read, "Number of bytes transferred between Host/DMA memory and BIU FIFO.">,
    ], "Transferred byte count register">,
    Register<"DEBNCE", 0x64, 32, [
      Field<"DEBOUNCE_COUNT", 0, 24, ReadWrite, "Number of host clocks (clk) used by debounce filter logic. The typical debounce time is 5 \\verb+~+ 25 ms to prevent the card instability when the card is inserted or removed.">,
    ], "Debounce filter time configuration register">,
    Register<"USRID", 0x68, 32, [
      Field<"USRID", 0, 32, ReadWrite, "User identification register, value set by user. Can also be used as a scratchpad register by user.">,
    ], "User ID (scratchpad) register">,
    Register<"VERID", 0x6c, 32, [
      Field<"VERSIONID", 0, 32, Read, "Hardware version register. Can also be read by fireware.">,
    ], "Version ID (scratchpad) register">,
    Register<"HCON", 0x70, 32, [
      Field<"CARD_TYPE", 0, 1, Read, "Hardware support SDIO and MMC.">,
      Field<"CARD_NUM", 1, 5, Read, "Support card number is 2.">,
      Field<"BUS_TYPE", 6, 1, Read, "Register config is APB bus.">,
      Field<"DATA_WIDTH", 7, 3, Read, "Regisger data widht is 32.">,
      Field<"ADDR_WIDTH", 10, 6, Read, "Register address width is 32.">,
      Field<"DMA_WIDTH", 18, 3, Read, "DMA data witdth is 32.">,
      Field<"RAM_INDISE", 21, 1, Read, "Inside RAM in SDMMC module.">,
      Field<"HOLD", 22, 1, Read, "Have a hold regiser in data path .">,
      Field<"NUM_CLK_DIV", 24, 2, Read, "Have 4 clk divider in design .">,
    ], "Hardware feature register">,
    Register<"UHS", 0x74, 32, [
      Field<"DDR", 16, 2, ReadWrite, "DDR mode selecton,1 bit for each card. 0-Non-DDR mdoe. 1-DDR mdoe.">,
    ], "UHS-1 register">,
    Register<"RST_N", 0x78, 32, [
      Field<"CARD_RESET", 0, 2, ReadWrite, "Hardware reset. 1: Active mode; 0: Reset. These bits cause the cards to enter pre-idle state, which requires them to be re-initialized. SDHOST_RST_CARD_RESET[0] should be set to 1'b0 to reset card0, SDHOST_RST_CARD_RESET[1] should be set to 1'b0 to reset card1.">,
    ], "Card reset register">,
    Register<"BMOD", 0x80, 32, [
      Field<"SWR", 0, 1, ReadWriteOneToSet, "Software Reset. When set, the DMA Controller resets all its internal registers. It is automatically cleared after one clock cycle.">,
      Field<"FB", 1, 1, ReadWrite, "Fixed Burst. Controls whether the AHB Master interface performs fixed burst transfers or not. When set, the AHB will use only SINGLE, INCR4, INCR8 or INCR16 during start of normal burst transfers. When reset, the AHB will use SINGLE and INCR burst transfer operations.">,
      Field<"DE", 7, 1, ReadWrite, "IDMAC Enable. When set, the IDMAC is enabled.">,
      Field<"PBL", 8, 3, ReadWrite, "Programmable Burst Length. These bits indicate the maximum number of beats to be performed in one IDMAC???Internal DMA Control???transaction. The IDMAC will always attempt to burst as specified in PBL each time it starts a burst transfer on the host bus. The permissible values are 1, 4, 8, 16, 32, 64, 128 and 256. This value is the mirror of MSIZE of FIFOTH register. In order to change this value, write the required value to FIFOTH register. This is an encode value as follows: 000: 1-byte transfer; 001: 4-byte transfer; 010: 8-byte transfer; 011: 16-byte transfer; 100: 32-byte transfer; 101: 64-byte transfer; 110: 128-byte transfer; 111: 256-byte transfer. PBL is a read-only value and is applicable only for data access, it does not apply to descriptor access.">,
    ], "Burst mode transfer configuration register">,
    Register<"PLDMND", 0x84, 32, [
      Field<"PD", 0, 32, Write, "Poll Demand. If the OWNER bit of a descriptor is not set, the FSM goes to the Suspend state. The host needs to write any value into this register for the IDMAC FSM to resume normal descriptor fetch operation. This is a write only .">,
    ], "Poll demand configuration register">,
    Register<"DBADDR", 0x88, 32, [
      Field<"DBADDR", 0, 32, ReadWrite, "Start of Descriptor List. Contains the base address of the First Descriptor. The LSB bits [1:0] are ignored and taken as all-zero by the IDMAC internally. Hence these LSB bits may be treated as read-only.">,
    ], "Descriptor base address register">,
    Register<"IDSTS", 0x8c, 32, [
      Field<"TI", 0, 1, ReadWriteOneToClear, "Transmit Interrupt. Indicates that data transmission is finished for a descriptor. Writing 1 clears this bit.">,
      Field<"RI", 1, 1, ReadWriteOneToClear, "Receive Interrupt. Indicates the completion of data reception for a descriptor. Writing 1 clears this bit.">,
      Field<"FBE", 2, 1, ReadWriteOneToClear, "Fatal Bus Error Interrupt. Indicates that a Bus Error occurred (IDSTS[12:10]) . When this bit is set, the DMA disables all its bus accesses. Writing 1 clears this bit.">,
      Field<"DU", 4, 1, ReadWriteOneToClear, "Descriptor Unavailable Interrupt. This bit is set when the descriptor is unavailable due to OWNER bit = 0 (DES0[31] = 0). Writing 1 clears this bit.">,
      Field<"CES", 5, 1, ReadWriteOneToClear, "Card Error Summary. Indicates the status of the transaction to/from the card, also present in RINTSTS. Indicates the logical OR of the following bits: EBE : End Bit Error; RTO : Response Timeout/Boot Ack Timeout; RCRC : Response CRC; SBE : Start Bit Error; DRTO : Data Read Timeout/BDS timeout; DCRC : Data CRC for Receive; RE : Response Error. Writing 1 clears this bit. The abort condition of the IDMAC depends on the setting of this CES bit. If the CES bit is enabled, then the IDMAC aborts on a response error.">,
      Field<"NIS", 8, 1, ReadWriteOneToClear, "Normal Interrupt Summary. Logical OR of the following: IDSTS[0] : Transmit Interrupt, IDSTS[1] : Receive Interrupt. Only unmasked bits affect this bit. This is a sticky bit and must be cleared each time a corresponding bit that causes NIS to be set is cleared. Writing 1 clears this bit.">,
      Field<"AIS", 9, 1, ReadWriteOneToClear, "Abnormal Interrupt Summary. Logical OR of the following: IDSTS[2] : Fatal Bus Interrupt, IDSTS[4] : DU bit Interrupt. Only unmasked bits affect this bit. This is a sticky bit and must be cleared each time a corresponding bit that causes AIS to be set is cleared. Writing 1 clears this bit.">,
      Field<"FBE_CODE", 10, 3, ReadWriteOneToClear, "Fatal Bus Error Code. Indicates the type of error that caused a Bus Error. Valid only when the Fatal Bus Error bit IDSTS[2] is set. This field does not generate an interrupt. 001: Host Abort received during transmission; 010: Host Abort received during reception; Others: Reserved.">,
      Field<"FSM", 13, 4, ReadWrite, "DMAC FSM present state. 0: DMA_IDLE (idle state); 1: DMA_SUSPEND (suspend state); 2: DESC_RD (descriptor reading state); 3: DESC_CHK (descriptor checking state); 4: DMA_RD_REQ_WAIT (read-data request waiting state); 5: DMA_WR_REQ_WAIT (write-data request waiting state); 6: DMA_RD (data-read state); 7: DMA_WR (data-write state); 8: DESC_CLOSE (descriptor close state).">,
    ], "IDMAC status register">,
    Register<"IDINTEN", 0x90, 32, [
      Field<"TI", 0, 1, ReadWrite, "Transmit Interrupt Enable. When set with Normal Interrupt Summary Enable, Transmit Interrupt is enabled. When reset, Transmit Interrupt is disabled.">,
      Field<"RI", 1, 1, ReadWrite, "Receive Interrupt Enable. When set with Normal Interrupt Summary Enable, Receive Interrupt is enabled. When reset, Receive Interrupt is disabled.">,
      Field<"FBE", 2, 1, ReadWrite, "Fatal Bus Error Enable. When set with Abnormal Interrupt Summary Enable, the Fatal Bus Error Interrupt is enabled. When reset, Fatal Bus Error Enable Interrupt is disabled.">,
      Field<"DU", 4, 1, ReadWrite, "Descriptor Unavailable Interrupt. When set along with Abnormal Interrupt Summary Enable, the DU interrupt is enabled.">,
      Field<"CES", 5, 1, ReadWrite, "Card Error summary Interrupt Enable. When set, it enables the Card Interrupt summary.">,
      Field<"NI", 8, 1, ReadWrite, "Normal Interrupt Summary Enable. When set, a normal interrupt is enabled. When reset, a normal interrupt is disabled. This bit enables the following bits: IDINTEN[0]: Transmit Interrupt; IDINTEN[1]: Receive Interrupt.">,
      Field<"AI", 9, 1, ReadWrite, "Abnormal Interrupt Summary Enable. When set, an abnormal interrupt is enabled. This bit enables the following bits: IDINTEN[2]: Fatal Bus Error Interrupt; IDINTEN[4]: DU Interrupt.">,
    ], "IDMAC interrupt enable register">,
    Register<"DSCADDR", 0x94, 32, [
      Field<"DSCADDR", 0, 32, Read, "Host Descriptor Address Pointer, updated by IDMAC during operation and cleared on reset. This register points to the start address of the current descriptor read by the IDMAC.">,
    ], "Host descriptor address pointer">,
    Register<"BUFADDR", 0x98, 32, [
      Field<"BUFADDR", 0, 32, Read, "Host Buffer Address Pointer, updated by IDMAC during operation and cleared on reset. This register points to the current Data Buffer Address being accessed by the IDMAC.">,
    ], "Host buffer address pointer register">,
    Register<"CARDTHRCTL", 0x100, 32, [
      Field<"CARDRDTHREN", 0, 1, ReadWrite, "Card read threshold enable. 1'b0-Card read threshold disabled. 1'b1-Card read threshold enabled.">,
      Field<"CARDCLRINTEN", 1, 1, ReadWrite, "Busy clear interrupt generation: 1'b0-Busy clear interrypt disabled. 1'b1-Busy clear interrypt enabled.">,
      Field<"CARDWRTHREN", 2, 1, ReadWrite, "Applicable when HS400 mode is enabled. 1'b0-Card write Threshold disabled. 1'b1-Card write Threshold enabled.">,
      Field<"CARDTHRESHOLD", 16, 16, ReadWrite, "The inside FIFO size is 512,This register is applicable when SDHOST_CARDERTHREN_REG is set to 1 or SDHOST_CARDRDTHREN_REG set to 1.">,
    ], "Card Threshold Control register">,
    Register<"EMMCDDR", 0x10c, 32, [
      Field<"HALFSTARTBIT", 0, 2, ReadWrite, "Control for start bit detection mechanism duration of start bit.Each bit refers to one slot.Set this bit to 1 for eMMC4.5 and above,set to 0 for SD applications.For eMMC4.5,start bit can be: 1'b0-Full cycle. 1'b1-less than one full cycle.">,
      Field<"HS400_MODE", 31, 1, ReadWrite, "Set 1 to enable HS400 mode.">,
    ], "eMMC DDR register">,
    Register<"ENSHIFT", 0x110, 32, [
      Field<"ENABLE_SHIFT", 0, 4, ReadWrite, "Control for the amount of phase shift provided on the default enables in the design.Two bits assigned for each card. 2'b00-Default phase shift. 2'b01-Enables shifted to next immediate positive edge. 2'b10-Enables shifted to next immediate negative edge. 2'b11-Reserved.">,
    ], "Enable Phase Shift register">,
    Register<"BUFFIFO", 0x200, 32, [
      Field<"BUFFIFO", 0, 32, ReadWrite, "CPU write and read transmit data by FIFO. This register points to the current Data FIFO .">,
    ], "CPU write and read transmit data by FIFO">,
    Register<"CLK_EDGE_SEL", 0x800, 32, [
      Field<"CCLKIN_EDGE_DRV_SEL", 0, 3, ReadWrite, "It's used to select the clock phase of the output signal from phase 0, phase 90, phase 180, phase 270.">,
      Field<"CCLKIN_EDGE_SAM_SEL", 3, 3, ReadWrite, "It's used to select the clock phase of the input signal from phase 0, phase 90, phase 180, phase 270.">,
      Field<"CCLKIN_EDGE_SLF_SEL", 6, 3, ReadWrite, "It's used to select the clock phase of the internal signal from phase 0, phase 90, phase 180, phase 270.">,
      Field<"CCLLKIN_EDGE_H", 9, 4, ReadWrite, "The high level of the divider clock. The value should be smaller than CCLKIN_EDGE_L.">,
      Field<"CCLLKIN_EDGE_L", 13, 4, ReadWrite, "The low level of the divider clock. The value should be larger than CCLKIN_EDGE_H.">,
      Field<"CCLLKIN_EDGE_N", 17, 4, ReadWrite, "The clock division of cclk_in.">,
      Field<"ESDIO_MODE", 21, 1, ReadWrite, "Enable esdio mode.">,
      Field<"ESD_MODE", 22, 1, ReadWrite, "Enable esd mode.">,
      Field<"CCLK_EN", 23, 1, ReadWrite, "Sdio clock enable.">,
    ], "SDIO control register.">,
  ];
}

class SDHOSTInstance<string Name, int Base> : PeripheralInstance<Name, Base, SDHOSTPeripheral>;
def SDHOST : SDHOSTInstance<"SDHOST", 0x60028000>;

#endif // _PERIPHERALS_SDHOST_TD
