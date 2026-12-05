#ifndef _PERIPHERALS_QMI_TD
#define _PERIPHERALS_QMI_TD

include "base.td"

def QMIPeripheral : PeripheralType<"QMI", "QSPI Memory Interface. Provides a memory-mapped interface to up to two SPI/DSPI/QSPI flash or PSRAM devices. Also provides a serial interface for programming and configuration of the external device."> {
  let accessWidth = 32;
  let registers = [
    Register<"DIRECT_CSR", 0x0, 32, [
      Field<"EN", 0, 1, ReadWrite, "Enable direct mode. In direct mode, software controls the chip select lines, and can perform direct SPI transfers by pushing data to the DIRECT_TX FIFO, and popping the same amount of data from the DIRECT_RX FIFO. Memory-mapped accesses will generate bus errors when direct serial mode is enabled.">,
      Field<"BUSY", 1, 1, Read, "Direct mode busy flag. If 1, data is currently being shifted in/out (or would be if the interface were not stalled on the RX FIFO), and the chip select must not yet be deasserted. The busy flag will also be set to 1 if a memory-mapped transfer is still in progress when direct mode is enabled. Direct mode blocks new memory-mapped transfers, but can't halt a transfer that is already in progress. If there is a chance that memory-mapped transfers may be in progress, the busy flag should be polled for 0 before asserting the chip select. (In practice you will usually discover this timing condition through other means, because any subsequent memory-mapped transfers when direct mode is enabled will return bus errors, which are difficult to ignore.)">,
      Field<"ASSERT_CS0N", 2, 1, ReadWrite, "When 1, assert (i.e. drive low) the CS0n chip select line. Note that this applies even when DIRECT_CSR_EN is 0.">,
      Field<"ASSERT_CS1N", 3, 1, ReadWrite, "When 1, assert (i.e. drive low) the CS1n chip select line. Note that this applies even when DIRECT_CSR_EN is 0.">,
      Field<"AUTO_CS0N", 6, 1, ReadWrite, "When 1, automatically assert the CS0n chip select line whenever the BUSY flag is set.">,
      Field<"AUTO_CS1N", 7, 1, ReadWrite, "When 1, automatically assert the CS1n chip select line whenever the BUSY flag is set.">,
      Field<"TXFULL", 10, 1, Read, "When 1, the DIRECT_TX FIFO is currently full. If the processor tries to write more data, that data will be ignored.">,
      Field<"TXEMPTY", 11, 1, Read, "When 1, the DIRECT_TX FIFO is currently empty. Unless the processor pushes more data, transmission will stop and BUSY will go low once the current 8-bit serial frame completes.">,
      Field<"TXLEVEL", 12, 3, Read, "Current level of DIRECT_TX FIFO">,
      Field<"RXEMPTY", 16, 1, Read, "When 1, the DIRECT_RX FIFO is currently empty. If the processor attempts to read more data, the FIFO state is not affected, but the value returned to the processor is undefined.">,
      Field<"RXFULL", 17, 1, Read, "When 1, the DIRECT_RX FIFO is currently full. The serial interface will be stalled until data is popped; the interface will not begin a new serial frame when the DIRECT_TX FIFO is empty or the DIRECT_RX FIFO is full.">,
      Field<"RXLEVEL", 18, 3, Read, "Current level of DIRECT_RX FIFO">,
      Field<"CLKDIV", 22, 8, ReadWrite, "Clock divisor for direct serial mode. Divisors of 1..255 are encoded directly, and the maximum divisor of 256 is encoded by a value of CLKDIV=0. The clock divisor can be changed on-the-fly by software, without halting or otherwise coordinating with the serial interface. The serial interface will sample the latest clock divisor each time it begins the transmission of a new byte.">,
      Field<"RXDELAY", 30, 2, ReadWrite, "Delay the read data sample timing, in units of one half of a system clock cycle. (Not necessarily half of an SCK cycle.)">,
    ], "Control and status for direct serial mode Direct serial mode allows the processor to send and receive raw serial frames, for programming, configuration and control of the external memory devices. Only SPI mode 0 (CPOL=0 CPHA=0) is supported.">,
    Register<"DIRECT_TX", 0x4, 32, [
      Field<"DATA", 0, 16, Write, "Data pushed here will be clocked out falling edges of SCK (or before the very first rising edge of SCK, if this is the first pulse). For each byte clocked out, the interface will simultaneously sample one byte, on rising edges of SCK, and push this to the DIRECT_RX FIFO. For 16-bit data, the least-significant byte is transmitted first.">,
      Field<"IWIDTH", 16, 2, Write, "Configure whether this FIFO record is transferred with single/dual/quad interface width (0/1/2). Different widths can be mixed freely.", [
        Enum<"S", 0, "Single width">,
        Enum<"D", 1, "Dual width">,
        Enum<"Q", 2, "Quad width">,
      ]>,
      Field<"DWIDTH", 18, 1, Write, "Data width. If 0, hardware will transmit the 8 LSBs of the DIRECT_TX DATA field, and return an 8-bit value in the 8 LSBs of DIRECT_RX. If 1, the full 16-bit width is used. 8-bit and 16-bit transfers can be mixed freely.">,
      Field<"OE", 19, 1, Write, "Output enable (active-high). For single width (SPI), this field is ignored, and SD0 is always set to output, with SD1 always set to input. For dual and quad width (DSPI/QSPI), this sets whether the relevant SDx pads are set to output whilst transferring this FIFO record. In this case the command/address should have OE set, and the data transfer should have OE set or clear depending on the direction of the transfer.">,
      Field<"NOPUSH", 20, 1, Write, "Inhibit the RX FIFO push that would correspond to this TX FIFO entry. Useful to avoid garbage appearing in the RX FIFO when pushing the command at the beginning of a SPI transfer.">,
    ], "Transmit FIFO for direct mode">,
    Register<"DIRECT_RX", 0x8, 32, [
      Field<"DIRECT_RX", 0, 16, Read, "With each byte clocked out on the serial interface, one byte will simultaneously be clocked in, and will appear in this FIFO. The serial interface will stall when this FIFO is full, to avoid dropping data. When 16-bit data is pushed into the TX FIFO, the corresponding RX FIFO push will also contain 16 bits of data. The least-significant byte is the first one received.">,
    ], "Receive FIFO for direct mode">,
    Register<"M0_TIMING", 0xc, 32, [
      Field<"CLKDIV", 0, 8, ReadWrite, "Clock divisor. Odd and even divisors are supported. Defines the SCK clock period in units of 1 system clock cycle. Divisors 1..255 are encoded directly, and a divisor of 256 is encoded with a value of CLKDIV=0. The clock divisor can be changed on-the-fly, even when the QMI is currently accessing memory in this address window. All other parameters must only be changed when the QMI is idle. If software is increasing CLKDIV in anticipation of an increase in the system clock frequency, a dummy access to either memory window (and appropriate processor barriers/fences) must be inserted after the Mx_TIMING write to ensure the SCK divisor change is in effect _before_ the system clock is changed.">,
      Field<"RXDELAY", 8, 3, ReadWrite, "Delay the read data sample timing, in units of one half of a system clock cycle. (Not necessarily half of an SCK cycle.) An RXDELAY of 0 means the sample is captured at the SDI input registers simultaneously with the rising edge of SCK launched from the SCK output register. At higher SCK frequencies, RXDELAY may need to be increased to account for the round trip delay of the pads, and the clock-to-Q delay of the QSPI memory device.">,
      Field<"MIN_DESELECT", 12, 5, ReadWrite, "After this window's chip select is deasserted, it remains deasserted for half an SCK cycle (rounded up to an integer number of system clock cycles), plus MIN_DESELECT additional system clock cycles, before the QMI reasserts either chip select pin. Nonzero values may be required for PSRAM devices which enforce a longer minimum CS deselect time, so that they can perform internal DRAM refresh cycles whilst deselected.">,
      Field<"MAX_SELECT", 17, 6, ReadWrite, "Enforce a maximum assertion duration for this window's chip select, in units of 64 system clock cycles. If 0, the QMI is permitted to keep the chip select asserted indefinitely when servicing sequential memory accesses (see COOLDOWN). This feature is required to meet timing constraints of PSRAM devices, which specify a maximum chip select assertion so they can perform DRAM refresh cycles. See also MIN_DESELECT, which can enforce a minimum deselect time. If a memory access is in progress at the time MAX_SELECT is reached, the QMI will wait for the access to complete before deasserting the chip select. This additional time must be accounted for to calculate a safe MAX_SELECT value. In the worst case, this may be a fully-formed serial transfer, including command prefix and address, with a data payload as large as one cache line.">,
      Field<"SELECT_HOLD", 23, 2, ReadWrite, "Add up to three additional system clock cycles of active hold between the last falling edge of SCK and the deassertion of this window's chip select. The default hold time is one system clock cycle. Note that flash datasheets usually give chip select active hold time from the last *rising* edge of SCK, and so even zero hold from the last falling edge would be safe. Note that this is a minimum hold time guaranteed by the QMI: the actual chip select active hold may be slightly longer for read transfers with low clock divisors and/or high sample delays. Specifically, if the point two cycles after the last RX data sample is later than the last SCK falling edge, then the hold time is measured from *this* point. Note also that, in case the final SCK pulse is masked to save energy (true for non-DTR reads when COOLDOWN is disabled or PAGE_BREAK is reached), all of QMI's timing logic behaves as though the clock pulse were still present. The SELECT_HOLD time is applied from the point where the last SCK falling edge would be if the clock pulse were not masked.">,
      Field<"SELECT_SETUP", 25, 1, ReadWrite, "Add up to one additional system clock cycle of setup between chip select assertion and the first rising edge of SCK. The default setup time is one half SCK period, which is usually sufficient except for very high SCK frequencies with some flash devices.">,
      Field<"PAGEBREAK", 28, 2, ReadWrite, "When page break is enabled, chip select will automatically deassert when crossing certain power-of-2-aligned address boundaries. The next access will always begin a new read/write SPI burst, even if the address of the next access follows in sequence with the last access before the page boundary. Some flash and PSRAM devices forbid crossing page boundaries with a single read/write transfer, or restrict the operating frequency for transfers that do cross page a boundary. This option allows the QMI to safely support those devices. This field has no effect when COOLDOWN is disabled.", [
        Enum<"NONE", 0, "No page boundary is enforced">,
        Enum<"256", 1, "Break bursts crossing a 256-byte page boundary">,
        Enum<"1024", 2, "Break bursts crossing a 1024-byte quad-page boundary">,
        Enum<"4096", 3, "Break bursts crossing a 4096-byte sector boundary">,
      ]>,
      Field<"COOLDOWN", 30, 2, ReadWrite, "Chip select cooldown period. When a memory transfer finishes, the chip select remains asserted for 64 x COOLDOWN system clock cycles, plus half an SCK clock period (rounded up for odd SCK divisors). After this cooldown expires, the chip select is always deasserted to save power. If the next memory access arrives within the cooldown period, the QMI may be able to append more SCK cycles to the currently ongoing SPI transfer, rather than starting a new transfer. This reduces access latency and increases bus throughput. Specifically, the next access must be in the same direction (read/write), access the same memory window (chip select 0/1), and follow sequentially the address of the last transfer. If any of these are false, the new access will first deassert the chip select, then begin a new transfer. If COOLDOWN is 0, the address alignment configured by PAGEBREAK has been reached, or the total chip select assertion limit MAX_SELECT has been reached, the cooldown period is skipped, and the chip select will always be deasserted one half SCK period after the transfer finishes.">,
    ], "Timing configuration register for memory address window 0.">,
    Register<"M0_RFMT", 0x10, 32, [
      Field<"PREFIX_WIDTH", 0, 2, ReadWrite, "The transfer width used for the command prefix, if any", [
        Enum<"S", 0, "Single width">,
        Enum<"D", 1, "Dual width">,
        Enum<"Q", 2, "Quad width">,
      ]>,
      Field<"ADDR_WIDTH", 2, 2, ReadWrite, "The transfer width used for the address. The address phase always transfers 24 bits in total.", [
        Enum<"S", 0, "Single width">,
        Enum<"D", 1, "Dual width">,
        Enum<"Q", 2, "Quad width">,
      ]>,
      Field<"SUFFIX_WIDTH", 4, 2, ReadWrite, "The width used for the post-address command suffix, if any", [
        Enum<"S", 0, "Single width">,
        Enum<"D", 1, "Dual width">,
        Enum<"Q", 2, "Quad width">,
      ]>,
      Field<"DUMMY_WIDTH", 6, 2, ReadWrite, "The width used for the dummy phase, if any. If width is single, SD0/MOSI is held asserted low during the dummy phase, and SD1...SD3 are tristated. If width is dual/quad, all IOs are tristated during the dummy phase.", [
        Enum<"S", 0, "Single width">,
        Enum<"D", 1, "Dual width">,
        Enum<"Q", 2, "Quad width">,
      ]>,
      Field<"DATA_WIDTH", 8, 2, ReadWrite, "The width used for the data transfer", [
        Enum<"S", 0, "Single width">,
        Enum<"D", 1, "Dual width">,
        Enum<"Q", 2, "Quad width">,
      ]>,
      Field<"PREFIX_LEN", 12, 1, ReadWrite, "Length of command prefix, in units of 8 bits. (i.e. 2 cycles for quad width, 4 for dual, 8 for single)", [
        Enum<"NONE", 0, "No prefix">,
        Enum<"8", 1, "8-bit prefix">,
      ]>,
      Field<"SUFFIX_LEN", 14, 2, ReadWrite, "Length of post-address command suffix, in units of 4 bits. (i.e. 1 cycle for quad width, 2 for dual, 4 for single) Only values of 0 and 8 bits are supported.", [
        Enum<"NONE", 0, "No suffix">,
        Enum<"8", 2, "8-bit suffix">,
      ]>,
      Field<"DUMMY_LEN", 16, 3, ReadWrite, "Length of dummy phase between command suffix and data phase, in units of 4 bits. (i.e. 1 cycle for quad width, 2 for dual, 4 for single)", [
        Enum<"NONE", 0, "No dummy phase">,
        Enum<"4", 1, "4 dummy bits">,
        Enum<"8", 2, "8 dummy bits">,
        Enum<"12", 3, "12 dummy bits">,
        Enum<"16", 4, "16 dummy bits">,
        Enum<"20", 5, "20 dummy bits">,
        Enum<"24", 6, "24 dummy bits">,
        Enum<"28", 7, "28 dummy bits">,
      ]>,
      Field<"DTR", 28, 1, ReadWrite, "Enable double transfer rate (DTR) for read commands: address, suffix and read data phases are active on both edges of SCK. SDO data is launched centre-aligned on each SCK edge, and SDI data is captured on the SCK edge that follows its launch. DTR is implemented by halving the clock rate; SCK has a period of 2 x CLK_DIV throughout the transfer. The prefix and dummy phases are still single transfer rate. If the suffix is quad-width, it must be 0 or 8 bits in length, to ensure an even number of SCK edges.">,
    ], "Read transfer format configuration for memory address window 0. Configure the bus width of each transfer phase individually, and configure the length or presence of the command prefix, command suffix and dummy/turnaround transfer phases. Only 24-bit addresses are supported. The reset value of the M0_RFMT register is configured to support a basic 03h serial read transfer with no additional configuration.">,
    Register<"M0_RCMD", 0x14, 32, [
      Field<"PREFIX", 0, 8, ReadWrite, "The command prefix bits to prepend on each new transfer, if Mx_RFMT_PREFIX_LEN is nonzero.">,
      Field<"SUFFIX", 8, 8, ReadWrite, "The command suffix bits following the address, if Mx_RFMT_SUFFIX_LEN is nonzero.">,
    ], "Command constants used for reads from memory address window 0. The reset value of the M0_RCMD register is configured to support a basic 03h serial read transfer with no additional configuration.">,
    Register<"M0_WFMT", 0x18, 32, [
      Field<"PREFIX_WIDTH", 0, 2, ReadWrite, "The transfer width used for the command prefix, if any", [
        Enum<"S", 0, "Single width">,
        Enum<"D", 1, "Dual width">,
        Enum<"Q", 2, "Quad width">,
      ]>,
      Field<"ADDR_WIDTH", 2, 2, ReadWrite, "The transfer width used for the address. The address phase always transfers 24 bits in total.", [
        Enum<"S", 0, "Single width">,
        Enum<"D", 1, "Dual width">,
        Enum<"Q", 2, "Quad width">,
      ]>,
      Field<"SUFFIX_WIDTH", 4, 2, ReadWrite, "The width used for the post-address command suffix, if any", [
        Enum<"S", 0, "Single width">,
        Enum<"D", 1, "Dual width">,
        Enum<"Q", 2, "Quad width">,
      ]>,
      Field<"DUMMY_WIDTH", 6, 2, ReadWrite, "The width used for the dummy phase, if any. If width is single, SD0/MOSI is held asserted low during the dummy phase, and SD1...SD3 are tristated. If width is dual/quad, all IOs are tristated during the dummy phase.", [
        Enum<"S", 0, "Single width">,
        Enum<"D", 1, "Dual width">,
        Enum<"Q", 2, "Quad width">,
      ]>,
      Field<"DATA_WIDTH", 8, 2, ReadWrite, "The width used for the data transfer", [
        Enum<"S", 0, "Single width">,
        Enum<"D", 1, "Dual width">,
        Enum<"Q", 2, "Quad width">,
      ]>,
      Field<"PREFIX_LEN", 12, 1, ReadWrite, "Length of command prefix, in units of 8 bits. (i.e. 2 cycles for quad width, 4 for dual, 8 for single)", [
        Enum<"NONE", 0, "No prefix">,
        Enum<"8", 1, "8-bit prefix">,
      ]>,
      Field<"SUFFIX_LEN", 14, 2, ReadWrite, "Length of post-address command suffix, in units of 4 bits. (i.e. 1 cycle for quad width, 2 for dual, 4 for single) Only values of 0 and 8 bits are supported.", [
        Enum<"NONE", 0, "No suffix">,
        Enum<"8", 2, "8-bit suffix">,
      ]>,
      Field<"DUMMY_LEN", 16, 3, ReadWrite, "Length of dummy phase between command suffix and data phase, in units of 4 bits. (i.e. 1 cycle for quad width, 2 for dual, 4 for single)", [
        Enum<"NONE", 0, "No dummy phase">,
        Enum<"4", 1, "4 dummy bits">,
        Enum<"8", 2, "8 dummy bits">,
        Enum<"12", 3, "12 dummy bits">,
        Enum<"16", 4, "16 dummy bits">,
        Enum<"20", 5, "20 dummy bits">,
        Enum<"24", 6, "24 dummy bits">,
        Enum<"28", 7, "28 dummy bits">,
      ]>,
      Field<"DTR", 28, 1, ReadWrite, "Enable double transfer rate (DTR) for write commands: address, suffix and write data phases are active on both edges of SCK. SDO data is launched centre-aligned on each SCK edge, and SDI data is captured on the SCK edge that follows its launch. DTR is implemented by halving the clock rate; SCK has a period of 2 x CLK_DIV throughout the transfer. The prefix and dummy phases are still single transfer rate. If the suffix is quad-width, it must be 0 or 8 bits in length, to ensure an even number of SCK edges.">,
    ], "Write transfer format configuration for memory address window 0. Configure the bus width of each transfer phase individually, and configure the length or presence of the command prefix, command suffix and dummy/turnaround transfer phases. Only 24-bit addresses are supported. The reset value of the M0_WFMT register is configured to support a basic 02h serial write transfer. However, writes to this window must first be enabled via the XIP_CTRL_WRITABLE_M0 bit, as XIP memory is read-only by default.">,
    Register<"M0_WCMD", 0x1c, 32, [
      Field<"PREFIX", 0, 8, ReadWrite, "The command prefix bits to prepend on each new transfer, if Mx_WFMT_PREFIX_LEN is nonzero.">,
      Field<"SUFFIX", 8, 8, ReadWrite, "The command suffix bits following the address, if Mx_WFMT_SUFFIX_LEN is nonzero.">,
    ], "Command constants used for writes to memory address window 0. The reset value of the M0_WCMD register is configured to support a basic 02h serial write transfer with no additional configuration.">,
    Register<"M1_TIMING", 0x20, 32, [
      Field<"CLKDIV", 0, 8, ReadWrite, "Clock divisor. Odd and even divisors are supported. Defines the SCK clock period in units of 1 system clock cycle. Divisors 1..255 are encoded directly, and a divisor of 256 is encoded with a value of CLKDIV=0. The clock divisor can be changed on-the-fly, even when the QMI is currently accessing memory in this address window. All other parameters must only be changed when the QMI is idle. If software is increasing CLKDIV in anticipation of an increase in the system clock frequency, a dummy access to either memory window (and appropriate processor barriers/fences) must be inserted after the Mx_TIMING write to ensure the SCK divisor change is in effect _before_ the system clock is changed.">,
      Field<"RXDELAY", 8, 3, ReadWrite, "Delay the read data sample timing, in units of one half of a system clock cycle. (Not necessarily half of an SCK cycle.) An RXDELAY of 0 means the sample is captured at the SDI input registers simultaneously with the rising edge of SCK launched from the SCK output register. At higher SCK frequencies, RXDELAY may need to be increased to account for the round trip delay of the pads, and the clock-to-Q delay of the QSPI memory device.">,
      Field<"MIN_DESELECT", 12, 5, ReadWrite, "After this window's chip select is deasserted, it remains deasserted for half an SCK cycle (rounded up to an integer number of system clock cycles), plus MIN_DESELECT additional system clock cycles, before the QMI reasserts either chip select pin. Nonzero values may be required for PSRAM devices which enforce a longer minimum CS deselect time, so that they can perform internal DRAM refresh cycles whilst deselected.">,
      Field<"MAX_SELECT", 17, 6, ReadWrite, "Enforce a maximum assertion duration for this window's chip select, in units of 64 system clock cycles. If 0, the QMI is permitted to keep the chip select asserted indefinitely when servicing sequential memory accesses (see COOLDOWN). This feature is required to meet timing constraints of PSRAM devices, which specify a maximum chip select assertion so they can perform DRAM refresh cycles. See also MIN_DESELECT, which can enforce a minimum deselect time. If a memory access is in progress at the time MAX_SELECT is reached, the QMI will wait for the access to complete before deasserting the chip select. This additional time must be accounted for to calculate a safe MAX_SELECT value. In the worst case, this may be a fully-formed serial transfer, including command prefix and address, with a data payload as large as one cache line.">,
      Field<"SELECT_HOLD", 23, 2, ReadWrite, "Add up to three additional system clock cycles of active hold between the last falling edge of SCK and the deassertion of this window's chip select. The default hold time is one system clock cycle. Note that flash datasheets usually give chip select active hold time from the last *rising* edge of SCK, and so even zero hold from the last falling edge would be safe. Note that this is a minimum hold time guaranteed by the QMI: the actual chip select active hold may be slightly longer for read transfers with low clock divisors and/or high sample delays. Specifically, if the point two cycles after the last RX data sample is later than the last SCK falling edge, then the hold time is measured from *this* point. Note also that, in case the final SCK pulse is masked to save energy (true for non-DTR reads when COOLDOWN is disabled or PAGE_BREAK is reached), all of QMI's timing logic behaves as though the clock pulse were still present. The SELECT_HOLD time is applied from the point where the last SCK falling edge would be if the clock pulse were not masked.">,
      Field<"SELECT_SETUP", 25, 1, ReadWrite, "Add up to one additional system clock cycle of setup between chip select assertion and the first rising edge of SCK. The default setup time is one half SCK period, which is usually sufficient except for very high SCK frequencies with some flash devices.">,
      Field<"PAGEBREAK", 28, 2, ReadWrite, "When page break is enabled, chip select will automatically deassert when crossing certain power-of-2-aligned address boundaries. The next access will always begin a new read/write SPI burst, even if the address of the next access follows in sequence with the last access before the page boundary. Some flash and PSRAM devices forbid crossing page boundaries with a single read/write transfer, or restrict the operating frequency for transfers that do cross page a boundary. This option allows the QMI to safely support those devices. This field has no effect when COOLDOWN is disabled.", [
        Enum<"NONE", 0, "No page boundary is enforced">,
        Enum<"256", 1, "Break bursts crossing a 256-byte page boundary">,
        Enum<"1024", 2, "Break bursts crossing a 1024-byte quad-page boundary">,
        Enum<"4096", 3, "Break bursts crossing a 4096-byte sector boundary">,
      ]>,
      Field<"COOLDOWN", 30, 2, ReadWrite, "Chip select cooldown period. When a memory transfer finishes, the chip select remains asserted for 64 x COOLDOWN system clock cycles, plus half an SCK clock period (rounded up for odd SCK divisors). After this cooldown expires, the chip select is always deasserted to save power. If the next memory access arrives within the cooldown period, the QMI may be able to append more SCK cycles to the currently ongoing SPI transfer, rather than starting a new transfer. This reduces access latency and increases bus throughput. Specifically, the next access must be in the same direction (read/write), access the same memory window (chip select 0/1), and follow sequentially the address of the last transfer. If any of these are false, the new access will first deassert the chip select, then begin a new transfer. If COOLDOWN is 0, the address alignment configured by PAGEBREAK has been reached, or the total chip select assertion limit MAX_SELECT has been reached, the cooldown period is skipped, and the chip select will always be deasserted one half SCK period after the transfer finishes.">,
    ], "Timing configuration register for memory address window 1.">,
    Register<"M1_RFMT", 0x24, 32, [
      Field<"PREFIX_WIDTH", 0, 2, ReadWrite, "The transfer width used for the command prefix, if any", [
        Enum<"S", 0, "Single width">,
        Enum<"D", 1, "Dual width">,
        Enum<"Q", 2, "Quad width">,
      ]>,
      Field<"ADDR_WIDTH", 2, 2, ReadWrite, "The transfer width used for the address. The address phase always transfers 24 bits in total.", [
        Enum<"S", 0, "Single width">,
        Enum<"D", 1, "Dual width">,
        Enum<"Q", 2, "Quad width">,
      ]>,
      Field<"SUFFIX_WIDTH", 4, 2, ReadWrite, "The width used for the post-address command suffix, if any", [
        Enum<"S", 0, "Single width">,
        Enum<"D", 1, "Dual width">,
        Enum<"Q", 2, "Quad width">,
      ]>,
      Field<"DUMMY_WIDTH", 6, 2, ReadWrite, "The width used for the dummy phase, if any. If width is single, SD0/MOSI is held asserted low during the dummy phase, and SD1...SD3 are tristated. If width is dual/quad, all IOs are tristated during the dummy phase.", [
        Enum<"S", 0, "Single width">,
        Enum<"D", 1, "Dual width">,
        Enum<"Q", 2, "Quad width">,
      ]>,
      Field<"DATA_WIDTH", 8, 2, ReadWrite, "The width used for the data transfer", [
        Enum<"S", 0, "Single width">,
        Enum<"D", 1, "Dual width">,
        Enum<"Q", 2, "Quad width">,
      ]>,
      Field<"PREFIX_LEN", 12, 1, ReadWrite, "Length of command prefix, in units of 8 bits. (i.e. 2 cycles for quad width, 4 for dual, 8 for single)", [
        Enum<"NONE", 0, "No prefix">,
        Enum<"8", 1, "8-bit prefix">,
      ]>,
      Field<"SUFFIX_LEN", 14, 2, ReadWrite, "Length of post-address command suffix, in units of 4 bits. (i.e. 1 cycle for quad width, 2 for dual, 4 for single) Only values of 0 and 8 bits are supported.", [
        Enum<"NONE", 0, "No suffix">,
        Enum<"8", 2, "8-bit suffix">,
      ]>,
      Field<"DUMMY_LEN", 16, 3, ReadWrite, "Length of dummy phase between command suffix and data phase, in units of 4 bits. (i.e. 1 cycle for quad width, 2 for dual, 4 for single)", [
        Enum<"NONE", 0, "No dummy phase">,
        Enum<"4", 1, "4 dummy bits">,
        Enum<"8", 2, "8 dummy bits">,
        Enum<"12", 3, "12 dummy bits">,
        Enum<"16", 4, "16 dummy bits">,
        Enum<"20", 5, "20 dummy bits">,
        Enum<"24", 6, "24 dummy bits">,
        Enum<"28", 7, "28 dummy bits">,
      ]>,
      Field<"DTR", 28, 1, ReadWrite, "Enable double transfer rate (DTR) for read commands: address, suffix and read data phases are active on both edges of SCK. SDO data is launched centre-aligned on each SCK edge, and SDI data is captured on the SCK edge that follows its launch. DTR is implemented by halving the clock rate; SCK has a period of 2 x CLK_DIV throughout the transfer. The prefix and dummy phases are still single transfer rate. If the suffix is quad-width, it must be 0 or 8 bits in length, to ensure an even number of SCK edges.">,
    ], "Read transfer format configuration for memory address window 1. Configure the bus width of each transfer phase individually, and configure the length or presence of the command prefix, command suffix and dummy/turnaround transfer phases. Only 24-bit addresses are supported. The reset value of the M1_RFMT register is configured to support a basic 03h serial read transfer with no additional configuration.">,
    Register<"M1_RCMD", 0x28, 32, [
      Field<"PREFIX", 0, 8, ReadWrite, "The command prefix bits to prepend on each new transfer, if Mx_RFMT_PREFIX_LEN is nonzero.">,
      Field<"SUFFIX", 8, 8, ReadWrite, "The command suffix bits following the address, if Mx_RFMT_SUFFIX_LEN is nonzero.">,
    ], "Command constants used for reads from memory address window 1. The reset value of the M1_RCMD register is configured to support a basic 03h serial read transfer with no additional configuration.">,
    Register<"M1_WFMT", 0x2c, 32, [
      Field<"PREFIX_WIDTH", 0, 2, ReadWrite, "The transfer width used for the command prefix, if any", [
        Enum<"S", 0, "Single width">,
        Enum<"D", 1, "Dual width">,
        Enum<"Q", 2, "Quad width">,
      ]>,
      Field<"ADDR_WIDTH", 2, 2, ReadWrite, "The transfer width used for the address. The address phase always transfers 24 bits in total.", [
        Enum<"S", 0, "Single width">,
        Enum<"D", 1, "Dual width">,
        Enum<"Q", 2, "Quad width">,
      ]>,
      Field<"SUFFIX_WIDTH", 4, 2, ReadWrite, "The width used for the post-address command suffix, if any", [
        Enum<"S", 0, "Single width">,
        Enum<"D", 1, "Dual width">,
        Enum<"Q", 2, "Quad width">,
      ]>,
      Field<"DUMMY_WIDTH", 6, 2, ReadWrite, "The width used for the dummy phase, if any. If width is single, SD0/MOSI is held asserted low during the dummy phase, and SD1...SD3 are tristated. If width is dual/quad, all IOs are tristated during the dummy phase.", [
        Enum<"S", 0, "Single width">,
        Enum<"D", 1, "Dual width">,
        Enum<"Q", 2, "Quad width">,
      ]>,
      Field<"DATA_WIDTH", 8, 2, ReadWrite, "The width used for the data transfer", [
        Enum<"S", 0, "Single width">,
        Enum<"D", 1, "Dual width">,
        Enum<"Q", 2, "Quad width">,
      ]>,
      Field<"PREFIX_LEN", 12, 1, ReadWrite, "Length of command prefix, in units of 8 bits. (i.e. 2 cycles for quad width, 4 for dual, 8 for single)", [
        Enum<"NONE", 0, "No prefix">,
        Enum<"8", 1, "8-bit prefix">,
      ]>,
      Field<"SUFFIX_LEN", 14, 2, ReadWrite, "Length of post-address command suffix, in units of 4 bits. (i.e. 1 cycle for quad width, 2 for dual, 4 for single) Only values of 0 and 8 bits are supported.", [
        Enum<"NONE", 0, "No suffix">,
        Enum<"8", 2, "8-bit suffix">,
      ]>,
      Field<"DUMMY_LEN", 16, 3, ReadWrite, "Length of dummy phase between command suffix and data phase, in units of 4 bits. (i.e. 1 cycle for quad width, 2 for dual, 4 for single)", [
        Enum<"NONE", 0, "No dummy phase">,
        Enum<"4", 1, "4 dummy bits">,
        Enum<"8", 2, "8 dummy bits">,
        Enum<"12", 3, "12 dummy bits">,
        Enum<"16", 4, "16 dummy bits">,
        Enum<"20", 5, "20 dummy bits">,
        Enum<"24", 6, "24 dummy bits">,
        Enum<"28", 7, "28 dummy bits">,
      ]>,
      Field<"DTR", 28, 1, ReadWrite, "Enable double transfer rate (DTR) for write commands: address, suffix and write data phases are active on both edges of SCK. SDO data is launched centre-aligned on each SCK edge, and SDI data is captured on the SCK edge that follows its launch. DTR is implemented by halving the clock rate; SCK has a period of 2 x CLK_DIV throughout the transfer. The prefix and dummy phases are still single transfer rate. If the suffix is quad-width, it must be 0 or 8 bits in length, to ensure an even number of SCK edges.">,
    ], "Write transfer format configuration for memory address window 1. Configure the bus width of each transfer phase individually, and configure the length or presence of the command prefix, command suffix and dummy/turnaround transfer phases. Only 24-bit addresses are supported. The reset value of the M1_WFMT register is configured to support a basic 02h serial write transfer. However, writes to this window must first be enabled via the XIP_CTRL_WRITABLE_M1 bit, as XIP memory is read-only by default.">,
    Register<"M1_WCMD", 0x30, 32, [
      Field<"PREFIX", 0, 8, ReadWrite, "The command prefix bits to prepend on each new transfer, if Mx_WFMT_PREFIX_LEN is nonzero.">,
      Field<"SUFFIX", 8, 8, ReadWrite, "The command suffix bits following the address, if Mx_WFMT_SUFFIX_LEN is nonzero.">,
    ], "Command constants used for writes to memory address window 1. The reset value of the M1_WCMD register is configured to support a basic 02h serial write transfer with no additional configuration.">,
    Register<"ATRANS0", 0x34, 32, [
      Field<"BASE", 0, 12, ReadWrite, "Physical address base for this virtual address range, in units of 4 kiB (one flash sector). Taking a 24-bit virtual address, firstly bits 23:22 (the two MSBs) are masked to zero, and then BASE is added to bits 23:12 (the upper 12 bits) to form the physical address. Translation wraps on a 16 MiB boundary.">,
      Field<"SIZE", 16, 11, ReadWrite, "Translation aperture size for this virtual address range, in units of 4 kiB (one flash sector). Bits 21:12 of the virtual address are compared to SIZE. Offsets greater than SIZE return a bus error, and do not cause a QSPI access.">,
    ], "Configure address translation for XIP virtual addresses 0x000000 through 0x3fffff (a 4 MiB window starting at +0 MiB). Address translation allows a program image to be executed in place at multiple physical flash addresses (for example, a double-buffered flash image for over-the-air updates), without the overhead of position-independent code. At reset, the address translation registers are initialised to an identity mapping, so that they can be ignored if address translation is not required. Note that the XIP cache is fully virtually addressed, so a cache flush is required after changing the address translation.">,
    Register<"ATRANS1", 0x38, 32, [
      Field<"BASE", 0, 12, ReadWrite, "Physical address base for this virtual address range, in units of 4 kiB (one flash sector). Taking a 24-bit virtual address, firstly bits 23:22 (the two MSBs) are masked to zero, and then BASE is added to bits 23:12 (the upper 12 bits) to form the physical address. Translation wraps on a 16 MiB boundary.">,
      Field<"SIZE", 16, 11, ReadWrite, "Translation aperture size for this virtual address range, in units of 4 kiB (one flash sector). Bits 21:12 of the virtual address are compared to SIZE. Offsets greater than SIZE return a bus error, and do not cause a QSPI access.">,
    ], "Configure address translation for XIP virtual addresses 0x400000 through 0x7fffff (a 4 MiB window starting at +4 MiB). Address translation allows a program image to be executed in place at multiple physical flash addresses (for example, a double-buffered flash image for over-the-air updates), without the overhead of position-independent code. At reset, the address translation registers are initialised to an identity mapping, so that they can be ignored if address translation is not required. Note that the XIP cache is fully virtually addressed, so a cache flush is required after changing the address translation.">,
    Register<"ATRANS2", 0x3c, 32, [
      Field<"BASE", 0, 12, ReadWrite, "Physical address base for this virtual address range, in units of 4 kiB (one flash sector). Taking a 24-bit virtual address, firstly bits 23:22 (the two MSBs) are masked to zero, and then BASE is added to bits 23:12 (the upper 12 bits) to form the physical address. Translation wraps on a 16 MiB boundary.">,
      Field<"SIZE", 16, 11, ReadWrite, "Translation aperture size for this virtual address range, in units of 4 kiB (one flash sector). Bits 21:12 of the virtual address are compared to SIZE. Offsets greater than SIZE return a bus error, and do not cause a QSPI access.">,
    ], "Configure address translation for XIP virtual addresses 0x800000 through 0xbfffff (a 4 MiB window starting at +8 MiB). Address translation allows a program image to be executed in place at multiple physical flash addresses (for example, a double-buffered flash image for over-the-air updates), without the overhead of position-independent code. At reset, the address translation registers are initialised to an identity mapping, so that they can be ignored if address translation is not required. Note that the XIP cache is fully virtually addressed, so a cache flush is required after changing the address translation.">,
    Register<"ATRANS3", 0x40, 32, [
      Field<"BASE", 0, 12, ReadWrite, "Physical address base for this virtual address range, in units of 4 kiB (one flash sector). Taking a 24-bit virtual address, firstly bits 23:22 (the two MSBs) are masked to zero, and then BASE is added to bits 23:12 (the upper 12 bits) to form the physical address. Translation wraps on a 16 MiB boundary.">,
      Field<"SIZE", 16, 11, ReadWrite, "Translation aperture size for this virtual address range, in units of 4 kiB (one flash sector). Bits 21:12 of the virtual address are compared to SIZE. Offsets greater than SIZE return a bus error, and do not cause a QSPI access.">,
    ], "Configure address translation for XIP virtual addresses 0xc00000 through 0xffffff (a 4 MiB window starting at +12 MiB). Address translation allows a program image to be executed in place at multiple physical flash addresses (for example, a double-buffered flash image for over-the-air updates), without the overhead of position-independent code. At reset, the address translation registers are initialised to an identity mapping, so that they can be ignored if address translation is not required. Note that the XIP cache is fully virtually addressed, so a cache flush is required after changing the address translation.">,
    Register<"ATRANS4", 0x44, 32, [
      Field<"BASE", 0, 12, ReadWrite, "Physical address base for this virtual address range, in units of 4 kiB (one flash sector). Taking a 24-bit virtual address, firstly bits 23:22 (the two MSBs) are masked to zero, and then BASE is added to bits 23:12 (the upper 12 bits) to form the physical address. Translation wraps on a 16 MiB boundary.">,
      Field<"SIZE", 16, 11, ReadWrite, "Translation aperture size for this virtual address range, in units of 4 kiB (one flash sector). Bits 21:12 of the virtual address are compared to SIZE. Offsets greater than SIZE return a bus error, and do not cause a QSPI access.">,
    ], "Configure address translation for XIP virtual addresses 0x1000000 through 0x13fffff (a 4 MiB window starting at +16 MiB). Address translation allows a program image to be executed in place at multiple physical flash addresses (for example, a double-buffered flash image for over-the-air updates), without the overhead of position-independent code. At reset, the address translation registers are initialised to an identity mapping, so that they can be ignored if address translation is not required. Note that the XIP cache is fully virtually addressed, so a cache flush is required after changing the address translation.">,
    Register<"ATRANS5", 0x48, 32, [
      Field<"BASE", 0, 12, ReadWrite, "Physical address base for this virtual address range, in units of 4 kiB (one flash sector). Taking a 24-bit virtual address, firstly bits 23:22 (the two MSBs) are masked to zero, and then BASE is added to bits 23:12 (the upper 12 bits) to form the physical address. Translation wraps on a 16 MiB boundary.">,
      Field<"SIZE", 16, 11, ReadWrite, "Translation aperture size for this virtual address range, in units of 4 kiB (one flash sector). Bits 21:12 of the virtual address are compared to SIZE. Offsets greater than SIZE return a bus error, and do not cause a QSPI access.">,
    ], "Configure address translation for XIP virtual addresses 0x1400000 through 0x17fffff (a 4 MiB window starting at +20 MiB). Address translation allows a program image to be executed in place at multiple physical flash addresses (for example, a double-buffered flash image for over-the-air updates), without the overhead of position-independent code. At reset, the address translation registers are initialised to an identity mapping, so that they can be ignored if address translation is not required. Note that the XIP cache is fully virtually addressed, so a cache flush is required after changing the address translation.">,
    Register<"ATRANS6", 0x4c, 32, [
      Field<"BASE", 0, 12, ReadWrite, "Physical address base for this virtual address range, in units of 4 kiB (one flash sector). Taking a 24-bit virtual address, firstly bits 23:22 (the two MSBs) are masked to zero, and then BASE is added to bits 23:12 (the upper 12 bits) to form the physical address. Translation wraps on a 16 MiB boundary.">,
      Field<"SIZE", 16, 11, ReadWrite, "Translation aperture size for this virtual address range, in units of 4 kiB (one flash sector). Bits 21:12 of the virtual address are compared to SIZE. Offsets greater than SIZE return a bus error, and do not cause a QSPI access.">,
    ], "Configure address translation for XIP virtual addresses 0x1800000 through 0x1bfffff (a 4 MiB window starting at +24 MiB). Address translation allows a program image to be executed in place at multiple physical flash addresses (for example, a double-buffered flash image for over-the-air updates), without the overhead of position-independent code. At reset, the address translation registers are initialised to an identity mapping, so that they can be ignored if address translation is not required. Note that the XIP cache is fully virtually addressed, so a cache flush is required after changing the address translation.">,
    Register<"ATRANS7", 0x50, 32, [
      Field<"BASE", 0, 12, ReadWrite, "Physical address base for this virtual address range, in units of 4 kiB (one flash sector). Taking a 24-bit virtual address, firstly bits 23:22 (the two MSBs) are masked to zero, and then BASE is added to bits 23:12 (the upper 12 bits) to form the physical address. Translation wraps on a 16 MiB boundary.">,
      Field<"SIZE", 16, 11, ReadWrite, "Translation aperture size for this virtual address range, in units of 4 kiB (one flash sector). Bits 21:12 of the virtual address are compared to SIZE. Offsets greater than SIZE return a bus error, and do not cause a QSPI access.">,
    ], "Configure address translation for XIP virtual addresses 0x1c00000 through 0x1ffffff (a 4 MiB window starting at +28 MiB). Address translation allows a program image to be executed in place at multiple physical flash addresses (for example, a double-buffered flash image for over-the-air updates), without the overhead of position-independent code. At reset, the address translation registers are initialised to an identity mapping, so that they can be ignored if address translation is not required. Note that the XIP cache is fully virtually addressed, so a cache flush is required after changing the address translation.">,
  ];
}

class QMIInstance<string Name, int Base> : PeripheralInstance<Name, Base, QMIPeripheral>;
def QMI : QMIInstance<"QMI", 0x400d0000>;

#endif // _PERIPHERALS_QMI_TD
