#ifndef _PERIPHERALS_SHA256_TD
#define _PERIPHERALS_SHA256_TD

include "base.td"

def SHA256Peripheral : PeripheralType<"SHA256", "SHA-256 hash function implementation"> {
  let accessWidth = 32;
  let registers = [
    Register<"CSR", 0x0, 32, [
      Field<"START", 0, 1, ReadWriteOneToSet, "Write 1 to prepare the SHA-256 core for a new checksum. The SUMx registers are initialised to the proper values (fractional bits of square roots of first 8 primes) and internal counters are cleared. This immediately forces WDATA_RDY and SUM_VLD high. START must be written before initiating a DMA transfer to the SHA-256 core, because the core will always request 16 transfers at a time (1 512-bit block). Additionally, the DMA channel should be configured for a multiple of 16 32-bit transfers.">,
      Field<"WDATA_RDY", 1, 1, Read, "If 1, the SHA-256 core is ready to accept more data through the WDATA register. After writing 16 words, this flag will go low for 57 cycles whilst the core completes its digest.">,
      Field<"SUM_VLD", 2, 1, Read, "If 1, the SHA-256 checksum presented in registers SUM0 through SUM7 is currently valid. Goes low when WDATA is first written, then returns high once 16 words have been written and the digest of the current 512-bit block has subsequently completed.">,
      Field<"ERR_WDATA_NOT_RDY", 4, 1, ReadWriteOneToClear, "Set when a write occurs whilst the SHA-256 core is not ready for data (WDATA_RDY is low). Write one to clear.">,
      Field<"DMA_SIZE", 8, 2, ReadWrite, "Configure DREQ logic for the correct DMA data size. Must be configured before the DMA channel is triggered. The SHA-256 core's DREQ logic requests one entire block of data at once, since there is no FIFO, and data goes straight into the core's message schedule and digest hardware. Therefore, when transferring data with DMA, CSR_DMA_SIZE must be configured in advance so that the correct number of transfers can be requested per block.", [
        Enum<"8bit", 0>,
        Enum<"16bit", 1>,
        Enum<"32bit", 2>,
      ]>,
      Field<"BSWAP", 12, 1, ReadWrite, "Enable byte swapping of 32-bit values at the point they are committed to the SHA message scheduler. This block's bus interface assembles byte/halfword data into message words in little-endian order, so that DMAing the same buffer with different transfer sizes always gives the same result on a little-endian system like RP2350. However, when marshalling bytes into blocks, SHA expects that the first byte is the *most significant* in each message word. To resolve this, once the bus interface has accumulated 32 bits of data (either a word write, two halfword writes in little-endian order, or four byte writes in little-endian order) the final value can be byte-swapped before passing to the actual SHA core. This feature is enabled by default because using the SHA core to checksum byte buffers is expected to be more common than having preformatted SHA message words lying around.">,
    ], "Control and status register">,
    Register<"WDATA", 0x4, 32, [
      Field<"WDATA", 0, 32, Write, "After pulsing START and writing 16 words of data to this register, WDATA_RDY will go low and the SHA-256 core will complete the digest of the current 512-bit block. Software is responsible for ensuring the data is correctly padded and terminated to a whole number of 512-bit blocks. After this, WDATA_RDY will return high, and more data can be written (if any). This register supports word, halfword and byte writes, so that DMA from non-word-aligned buffers can be supported. The total amount of data per block remains the same (16 words, 32 halfwords or 64 bytes) and byte/halfword transfers must not be mixed within a block.">,
    ], "Write data register">,
    Register<"SUM0", 0x8, 32, [
      Field<"SUM0", 0, 32, Read>,
    ], "256-bit checksum result. Contents are undefined when CSR_SUM_VLD is 0.">,
    Register<"SUM1", 0xc, 32, [
      Field<"SUM1", 0, 32, Read>,
    ], "256-bit checksum result. Contents are undefined when CSR_SUM_VLD is 0.">,
    Register<"SUM2", 0x10, 32, [
      Field<"SUM2", 0, 32, Read>,
    ], "256-bit checksum result. Contents are undefined when CSR_SUM_VLD is 0.">,
    Register<"SUM3", 0x14, 32, [
      Field<"SUM3", 0, 32, Read>,
    ], "256-bit checksum result. Contents are undefined when CSR_SUM_VLD is 0.">,
    Register<"SUM4", 0x18, 32, [
      Field<"SUM4", 0, 32, Read>,
    ], "256-bit checksum result. Contents are undefined when CSR_SUM_VLD is 0.">,
    Register<"SUM5", 0x1c, 32, [
      Field<"SUM5", 0, 32, Read>,
    ], "256-bit checksum result. Contents are undefined when CSR_SUM_VLD is 0.">,
    Register<"SUM6", 0x20, 32, [
      Field<"SUM6", 0, 32, Read>,
    ], "256-bit checksum result. Contents are undefined when CSR_SUM_VLD is 0.">,
    Register<"SUM7", 0x24, 32, [
      Field<"SUM7", 0, 32, Read>,
    ], "256-bit checksum result. Contents are undefined when CSR_SUM_VLD is 0.">,
  ];
}

class SHA256Instance<string Name, int Base> : PeripheralInstance<Name, Base, SHA256Peripheral>;
def SHA256 : SHA256Instance<"SHA256", 0x400f8000>;

#endif // _PERIPHERALS_SHA256_TD
