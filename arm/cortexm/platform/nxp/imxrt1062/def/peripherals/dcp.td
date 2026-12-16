#ifndef _PERIPHERALS_DCP_TD
#define _PERIPHERALS_DCP_TD

include "base.td"

def DCPPeripheral : PeripheralType<"DCP", "DCP register reference index"> {
  let accessWidth = 32;
  let registers = [
    Register<"CTRL", 0x0, 32, [
      Field<"CHANNEL_INTERRUPT_ENABLE", 0, 8, ReadWrite, "Per-channel interrupt enable bit", [
        Enum<"CH0", 1, "CH0">,
        Enum<"CH1", 2, "CH1">,
        Enum<"CH2", 4, "CH2">,
        Enum<"CH3", 8, "CH3">,
      ]>,
      Field<"ENABLE_CONTEXT_SWITCHING", 21, 1, ReadWrite, "Enable automatic context switching for the channels">,
      Field<"ENABLE_CONTEXT_CACHING", 22, 1, ReadWrite, "The software must set this bit to enable the caching of contexts between the operations">,
      Field<"GATHER_RESIDUAL_WRITES", 23, 1, ReadWrite, "The software must set this bit to enable the ragged writes to the unaligned buffers to be gathered between multiple write operations">,
      Field<"PRESENT_SHA", 28, 1, Read, "Indicates whether the SHA1/SHA2 functions are present.", [
        Enum<"Absent", 0, "Absent">,
        Enum<"Present", 1, "Present">,
      ]>,
      Field<"PRESENT_CRYPTO", 29, 1, Read, "Indicates whether the crypto (cipher/hash) functions are present.", [
        Enum<"Absent", 0, "Absent">,
        Enum<"Present", 1, "Present">,
      ]>,
      Field<"CLKGATE", 30, 1, ReadWrite, "This bit must be set to zero for a normal operation">,
      Field<"SFTRST", 31, 1, ReadWrite, "Set this bit to zero to enable a normal DCP operation">,
    ], "DCP control register 0">,
    Register<"CTRL_SET", 0x4, 32, [
      Field<"CHANNEL_INTERRUPT_ENABLE", 0, 8, ReadWrite, "Per-channel interrupt enable bit", [
        Enum<"CH0", 1, "CH0">,
        Enum<"CH1", 2, "CH1">,
        Enum<"CH2", 4, "CH2">,
        Enum<"CH3", 8, "CH3">,
      ]>,
      Field<"ENABLE_CONTEXT_SWITCHING", 21, 1, ReadWrite, "Enable automatic context switching for the channels">,
      Field<"ENABLE_CONTEXT_CACHING", 22, 1, ReadWrite, "The software must set this bit to enable the caching of contexts between the operations">,
      Field<"GATHER_RESIDUAL_WRITES", 23, 1, ReadWrite, "The software must set this bit to enable the ragged writes to the unaligned buffers to be gathered between multiple write operations">,
      Field<"PRESENT_SHA", 28, 1, Read, "Indicates whether the SHA1/SHA2 functions are present.", [
        Enum<"Absent", 0, "Absent">,
        Enum<"Present", 1, "Present">,
      ]>,
      Field<"PRESENT_CRYPTO", 29, 1, Read, "Indicates whether the crypto (cipher/hash) functions are present.", [
        Enum<"Absent", 0, "Absent">,
        Enum<"Present", 1, "Present">,
      ]>,
      Field<"CLKGATE", 30, 1, ReadWrite, "This bit must be set to zero for a normal operation">,
      Field<"SFTRST", 31, 1, ReadWrite, "Set this bit to zero to enable a normal DCP operation">,
    ], "DCP control register 0">,
    Register<"CTRL_CLR", 0x8, 32, [
      Field<"CHANNEL_INTERRUPT_ENABLE", 0, 8, ReadWrite, "Per-channel interrupt enable bit", [
        Enum<"CH0", 1, "CH0">,
        Enum<"CH1", 2, "CH1">,
        Enum<"CH2", 4, "CH2">,
        Enum<"CH3", 8, "CH3">,
      ]>,
      Field<"ENABLE_CONTEXT_SWITCHING", 21, 1, ReadWrite, "Enable automatic context switching for the channels">,
      Field<"ENABLE_CONTEXT_CACHING", 22, 1, ReadWrite, "The software must set this bit to enable the caching of contexts between the operations">,
      Field<"GATHER_RESIDUAL_WRITES", 23, 1, ReadWrite, "The software must set this bit to enable the ragged writes to the unaligned buffers to be gathered between multiple write operations">,
      Field<"PRESENT_SHA", 28, 1, Read, "Indicates whether the SHA1/SHA2 functions are present.", [
        Enum<"Absent", 0, "Absent">,
        Enum<"Present", 1, "Present">,
      ]>,
      Field<"PRESENT_CRYPTO", 29, 1, Read, "Indicates whether the crypto (cipher/hash) functions are present.", [
        Enum<"Absent", 0, "Absent">,
        Enum<"Present", 1, "Present">,
      ]>,
      Field<"CLKGATE", 30, 1, ReadWrite, "This bit must be set to zero for a normal operation">,
      Field<"SFTRST", 31, 1, ReadWrite, "Set this bit to zero to enable a normal DCP operation">,
    ], "DCP control register 0">,
    Register<"CTRL_TOG", 0xc, 32, [
      Field<"CHANNEL_INTERRUPT_ENABLE", 0, 8, ReadWrite, "Per-channel interrupt enable bit", [
        Enum<"CH0", 1, "CH0">,
        Enum<"CH1", 2, "CH1">,
        Enum<"CH2", 4, "CH2">,
        Enum<"CH3", 8, "CH3">,
      ]>,
      Field<"ENABLE_CONTEXT_SWITCHING", 21, 1, ReadWrite, "Enable automatic context switching for the channels">,
      Field<"ENABLE_CONTEXT_CACHING", 22, 1, ReadWrite, "The software must set this bit to enable the caching of contexts between the operations">,
      Field<"GATHER_RESIDUAL_WRITES", 23, 1, ReadWrite, "The software must set this bit to enable the ragged writes to the unaligned buffers to be gathered between multiple write operations">,
      Field<"PRESENT_SHA", 28, 1, Read, "Indicates whether the SHA1/SHA2 functions are present.", [
        Enum<"Absent", 0, "Absent">,
        Enum<"Present", 1, "Present">,
      ]>,
      Field<"PRESENT_CRYPTO", 29, 1, Read, "Indicates whether the crypto (cipher/hash) functions are present.", [
        Enum<"Absent", 0, "Absent">,
        Enum<"Present", 1, "Present">,
      ]>,
      Field<"CLKGATE", 30, 1, ReadWrite, "This bit must be set to zero for a normal operation">,
      Field<"SFTRST", 31, 1, ReadWrite, "Set this bit to zero to enable a normal DCP operation">,
    ], "DCP control register 0">,
    Register<"STAT", 0x10, 32, [
      Field<"IRQ", 0, 4, ReadWrite, "Indicates which channels have pending interrupt requests">,
      Field<"READY_CHANNELS", 16, 8, Read, "Indicates which channels are ready to proceed with a transfer (the active channel is also included)", [
        Enum<"CH0", 1, "CH0">,
        Enum<"CH1", 2, "CH1">,
        Enum<"CH2", 4, "CH2">,
        Enum<"CH3", 8, "CH3">,
      ]>,
      Field<"CUR_CHANNEL", 24, 4, Read, "Current (active) channel (encoded)", [
        Enum<"None", 0, "None">,
        Enum<"CH0", 1, "CH0">,
        Enum<"CH1", 2, "CH1">,
        Enum<"CH2", 3, "CH2">,
        Enum<"CH3", 4, "CH3">,
      ]>,
      Field<"OTP_KEY_READY", 28, 1, Read, "When set, it indicates that the OTP key is shifted from the fuse block and is ready for use.">,
    ], "DCP status register">,
    Register<"STAT_SET", 0x14, 32, [
      Field<"IRQ", 0, 4, ReadWrite, "Indicates which channels have pending interrupt requests">,
      Field<"READY_CHANNELS", 16, 8, Read, "Indicates which channels are ready to proceed with a transfer (the active channel is also included)", [
        Enum<"CH0", 1, "CH0">,
        Enum<"CH1", 2, "CH1">,
        Enum<"CH2", 4, "CH2">,
        Enum<"CH3", 8, "CH3">,
      ]>,
      Field<"CUR_CHANNEL", 24, 4, Read, "Current (active) channel (encoded)", [
        Enum<"None", 0, "None">,
        Enum<"CH0", 1, "CH0">,
        Enum<"CH1", 2, "CH1">,
        Enum<"CH2", 3, "CH2">,
        Enum<"CH3", 4, "CH3">,
      ]>,
      Field<"OTP_KEY_READY", 28, 1, Read, "When set, it indicates that the OTP key is shifted from the fuse block and is ready for use.">,
    ], "DCP status register">,
    Register<"STAT_CLR", 0x18, 32, [
      Field<"IRQ", 0, 4, ReadWrite, "Indicates which channels have pending interrupt requests">,
      Field<"READY_CHANNELS", 16, 8, Read, "Indicates which channels are ready to proceed with a transfer (the active channel is also included)", [
        Enum<"CH0", 1, "CH0">,
        Enum<"CH1", 2, "CH1">,
        Enum<"CH2", 4, "CH2">,
        Enum<"CH3", 8, "CH3">,
      ]>,
      Field<"CUR_CHANNEL", 24, 4, Read, "Current (active) channel (encoded)", [
        Enum<"None", 0, "None">,
        Enum<"CH0", 1, "CH0">,
        Enum<"CH1", 2, "CH1">,
        Enum<"CH2", 3, "CH2">,
        Enum<"CH3", 4, "CH3">,
      ]>,
      Field<"OTP_KEY_READY", 28, 1, Read, "When set, it indicates that the OTP key is shifted from the fuse block and is ready for use.">,
    ], "DCP status register">,
    Register<"STAT_TOG", 0x1c, 32, [
      Field<"IRQ", 0, 4, ReadWrite, "Indicates which channels have pending interrupt requests">,
      Field<"READY_CHANNELS", 16, 8, Read, "Indicates which channels are ready to proceed with a transfer (the active channel is also included)", [
        Enum<"CH0", 1, "CH0">,
        Enum<"CH1", 2, "CH1">,
        Enum<"CH2", 4, "CH2">,
        Enum<"CH3", 8, "CH3">,
      ]>,
      Field<"CUR_CHANNEL", 24, 4, Read, "Current (active) channel (encoded)", [
        Enum<"None", 0, "None">,
        Enum<"CH0", 1, "CH0">,
        Enum<"CH1", 2, "CH1">,
        Enum<"CH2", 3, "CH2">,
        Enum<"CH3", 4, "CH3">,
      ]>,
      Field<"OTP_KEY_READY", 28, 1, Read, "When set, it indicates that the OTP key is shifted from the fuse block and is ready for use.">,
    ], "DCP status register">,
    Register<"CHANNELCTRL", 0x20, 32, [
      Field<"ENABLE_CHANNEL", 0, 8, ReadWrite, "Setting a bit in this field enables the DMA channel associated with it", [
        Enum<"CH0", 1, "CH0">,
        Enum<"CH1", 2, "CH1">,
        Enum<"CH2", 4, "CH2">,
        Enum<"CH3", 8, "CH3">,
      ]>,
      Field<"HIGH_PRIORITY_CHANNEL", 8, 8, ReadWrite, "Setting a bit in this field causes the corresponding channel to have high-priority arbitration", [
        Enum<"CH0", 1, "CH0">,
        Enum<"CH1", 2, "CH1">,
        Enum<"CH2", 4, "CH2">,
        Enum<"CH3", 8, "CH3">,
      ]>,
      Field<"CH0_IRQ_MERGED", 16, 1, ReadWrite, "Indicates that the interrupt for channel 0 must be merged with the other interrupts on the shared dcp_irq interrupt">,
    ], "DCP channel control register">,
    Register<"CHANNELCTRL_SET", 0x24, 32, [
      Field<"ENABLE_CHANNEL", 0, 8, ReadWrite, "Setting a bit in this field enables the DMA channel associated with it", [
        Enum<"CH0", 1, "CH0">,
        Enum<"CH1", 2, "CH1">,
        Enum<"CH2", 4, "CH2">,
        Enum<"CH3", 8, "CH3">,
      ]>,
      Field<"HIGH_PRIORITY_CHANNEL", 8, 8, ReadWrite, "Setting a bit in this field causes the corresponding channel to have high-priority arbitration", [
        Enum<"CH0", 1, "CH0">,
        Enum<"CH1", 2, "CH1">,
        Enum<"CH2", 4, "CH2">,
        Enum<"CH3", 8, "CH3">,
      ]>,
      Field<"CH0_IRQ_MERGED", 16, 1, ReadWrite, "Indicates that the interrupt for channel 0 must be merged with the other interrupts on the shared dcp_irq interrupt">,
    ], "DCP channel control register">,
    Register<"CHANNELCTRL_CLR", 0x28, 32, [
      Field<"ENABLE_CHANNEL", 0, 8, ReadWrite, "Setting a bit in this field enables the DMA channel associated with it", [
        Enum<"CH0", 1, "CH0">,
        Enum<"CH1", 2, "CH1">,
        Enum<"CH2", 4, "CH2">,
        Enum<"CH3", 8, "CH3">,
      ]>,
      Field<"HIGH_PRIORITY_CHANNEL", 8, 8, ReadWrite, "Setting a bit in this field causes the corresponding channel to have high-priority arbitration", [
        Enum<"CH0", 1, "CH0">,
        Enum<"CH1", 2, "CH1">,
        Enum<"CH2", 4, "CH2">,
        Enum<"CH3", 8, "CH3">,
      ]>,
      Field<"CH0_IRQ_MERGED", 16, 1, ReadWrite, "Indicates that the interrupt for channel 0 must be merged with the other interrupts on the shared dcp_irq interrupt">,
    ], "DCP channel control register">,
    Register<"CHANNELCTRL_TOG", 0x2c, 32, [
      Field<"ENABLE_CHANNEL", 0, 8, ReadWrite, "Setting a bit in this field enables the DMA channel associated with it", [
        Enum<"CH0", 1, "CH0">,
        Enum<"CH1", 2, "CH1">,
        Enum<"CH2", 4, "CH2">,
        Enum<"CH3", 8, "CH3">,
      ]>,
      Field<"HIGH_PRIORITY_CHANNEL", 8, 8, ReadWrite, "Setting a bit in this field causes the corresponding channel to have high-priority arbitration", [
        Enum<"CH0", 1, "CH0">,
        Enum<"CH1", 2, "CH1">,
        Enum<"CH2", 4, "CH2">,
        Enum<"CH3", 8, "CH3">,
      ]>,
      Field<"CH0_IRQ_MERGED", 16, 1, ReadWrite, "Indicates that the interrupt for channel 0 must be merged with the other interrupts on the shared dcp_irq interrupt">,
    ], "DCP channel control register">,
    Register<"CAPABILITY0", 0x30, 32, [
      Field<"NUM_KEYS", 0, 8, Read, "Encoded value indicating the number of key-storage locations implemented in the design">,
      Field<"NUM_CHANNELS", 8, 4, Read, "Encoded value indicating the number of channels implemented in the design">,
      Field<"DISABLE_UNIQUE_KEY", 29, 1, ReadWrite, "Write to a 1 to disable the per-device unique key">,
      Field<"DISABLE_DECRYPT", 31, 1, ReadWrite, "Write to 1 to disable the decryption">,
    ], "DCP capability 0 register">,
    Register<"CAPABILITY1", 0x40, 32, [
      Field<"CIPHER_ALGORITHMS", 0, 16, Read, "One-hot field indicating which cipher algorithms are available", [
        Enum<"AES128", 1, "AES128">,
      ]>,
      Field<"HASH_ALGORITHMS", 16, 16, Read, "One-hot field indicating which hashing features are implemented in the hardware", [
        Enum<"SHA1", 1, "SHA1">,
        Enum<"CRC32", 2, "CRC32">,
        Enum<"SHA256", 4, "SHA256">,
      ]>,
    ], "DCP capability 1 register">,
    Register<"CONTEXT", 0x50, 32, [
      Field<"ADDR", 0, 32, ReadWrite, "Context pointer address">,
    ], "DCP context buffer pointer">,
    Register<"KEY", 0x60, 32, [
      Field<"SUBWORD", 0, 2, ReadWrite, "Key subword pointer">,
      Field<"INDEX", 4, 2, ReadWrite, "Key index pointer. The valid indices are 0-[number_keys].">,
    ], "DCP key index">,
    Register<"KEYDATA", 0x70, 32, [
      Field<"DATA", 0, 32, ReadWrite, "Word 0 data for the key. This is the least-significant word.">,
    ], "DCP key data">,
    Register<"PACKET0", 0x80, 32, [
      Field<"ADDR", 0, 32, Read, "Next pointer register">,
    ], "DCP work packet 0 status register">,
    Register<"PACKET1", 0x90, 32, [
      Field<"INTERRUPT", 0, 1, Read, "Reflects whether the channel must issue an interrupt upon the completion of the packet.">,
      Field<"DECR_SEMAPHORE", 1, 1, Read, "Reflects whether the channel's semaphore must be decremented at the end of the current operation">,
      Field<"CHAIN", 2, 1, Read, "Reflects whether the next command pointer register must be loaded into the channel's current descriptor pointer">,
      Field<"CHAIN_CONTIGUOUS", 3, 1, Read, "Reflects whether the next packet's address is located following this packet's payload.">,
      Field<"ENABLE_MEMCOPY", 4, 1, Read, "Reflects whether the selected hashing function should be enabled for this operation.">,
      Field<"ENABLE_CIPHER", 5, 1, Read, "Reflects whether the selected cipher function must be enabled for this operation.">,
      Field<"ENABLE_HASH", 6, 1, Read, "Reflects whether the selected hashing function must be enabled for this operation.">,
      Field<"ENABLE_BLIT", 7, 1, Read, "Reflects whether the DCP must perform a blit operation">,
      Field<"CIPHER_ENCRYPT", 8, 1, Read, "When the cipher block is enabled, this bit indicates whether the operation is encryption or decryption", [
        Enum<"DECRYPT", 0, "DECRYPT">,
        Enum<"ENCRYPT", 1, "ENCRYPT">,
      ]>,
      Field<"CIPHER_INIT", 9, 1, Read, "Reflects whether the cipher block must load the initialization vector from the payload for this operation">,
      Field<"OTP_KEY", 10, 1, Read, "Reflects whether a hardware-based key must be used">,
      Field<"PAYLOAD_KEY", 11, 1, Read, "When set, it indicates the payload contains the key">,
      Field<"HASH_INIT", 12, 1, Read, "Reflects whether the current hashing block is the initial block in the hashing operation, so the hash registers must be initialized before the operation">,
      Field<"HASH_TERM", 13, 1, Read, "Reflects whether the current hashing block is the final block in the hashing operation, so the hash padding must be applied by the hardware">,
      Field<"CHECK_HASH", 14, 1, Read, "Reflects whether the calculated hash value must be compared to the hash provided in the payload.">,
      Field<"HASH_OUTPUT", 15, 1, Read, "When the hashing is enabled, this bit controls whether the input or output data is hashed.", [
        Enum<"INPUT", 0, "INPUT">,
        Enum<"OUTPUT", 1, "OUTPUT">,
      ]>,
      Field<"CONSTANT_FILL", 16, 1, Read, "When this bit is set (MEMCOPY and BLIT modes only), the DCP simply fills the destination buffer with the value found in the source address field">,
      Field<"TEST_SEMA_IRQ", 17, 1, Read, "This bit is used to test the channel semaphore transition to 0. FOR TEST USE ONLY!">,
      Field<"KEY_BYTESWAP", 18, 1, Read, "Reflects whether the DCP engine swaps the key bytes (big-endian key).">,
      Field<"KEY_WORDSWAP", 19, 1, Read, "Reflects whether the DCP engine swaps the key words (big-endian key).">,
      Field<"INPUT_BYTESWAP", 20, 1, Read, "Reflects whether the DCP engine byteswaps the input data (big-endian data).">,
      Field<"INPUT_WORDSWAP", 21, 1, Read, "Reflects whether the DCP engine wordswaps the input data (big-endian data).">,
      Field<"OUTPUT_BYTESWAP", 22, 1, Read, "Reflects whether the DCP engine byteswaps the output data (big-endian data).">,
      Field<"OUTPUT_WORDSWAP", 23, 1, Read, "Reflects whether the DCP engine wordswaps the output data (big-endian data).">,
      Field<"TAG", 24, 8, Read, "Packet Tag">,
    ], "DCP work packet 1 status register">,
    Register<"PACKET2", 0xa0, 32, [
      Field<"CIPHER_SELECT", 0, 4, Read, "Cipher selection field", [
        Enum<"AES128", 0, "AES128">,
      ]>,
      Field<"CIPHER_MODE", 4, 4, Read, "Cipher mode selection field. Reflects the mode of operation for the cipher operations.", [
        Enum<"ECB", 0, "ECB">,
        Enum<"CBC", 1, "CBC">,
      ]>,
      Field<"KEY_SELECT", 8, 8, Read, "Key selection field", [
        Enum<"KEY0", 0, "KEY0">,
        Enum<"KEY1", 1, "KEY1">,
        Enum<"KEY2", 2, "KEY2">,
        Enum<"KEY3", 3, "KEY3">,
        Enum<"UNIQUE_KEY", 254, "UNIQUE_KEY">,
        Enum<"OTP_KEY", 255, "OTP_KEY">,
      ]>,
      Field<"HASH_SELECT", 16, 4, Read, "Hash Selection Field", [
        Enum<"SHA1", 0, "SHA1">,
        Enum<"CRC32", 1, "CRC32">,
        Enum<"SHA256", 2, "SHA256">,
      ]>,
      Field<"CIPHER_CFG", 24, 8, Read, "Cipher configuration bits. Optional configuration bits are required for the ciphers.">,
    ], "DCP work packet 2 status register">,
    Register<"PACKET3", 0xb0, 32, [
      Field<"ADDR", 0, 32, Read, "Source buffer address pointer">,
    ], "DCP work packet 3 status register">,
    Register<"PACKET4", 0xc0, 32, [
      Field<"ADDR", 0, 32, Read, "Destination buffer address pointer">,
    ], "DCP work packet 4 status register">,
    Register<"PACKET5", 0xd0, 32, [
      Field<"COUNT", 0, 32, Read, "Byte count register. This value is the working value and updates as the operation proceeds.">,
    ], "DCP work packet 5 status register">,
    Register<"PACKET6", 0xe0, 32, [
      Field<"ADDR", 0, 32, Read, "This regiser reflects the payload pointer for the current control packet.">,
    ], "DCP work packet 6 status register">,
    Register<"CH0CMDPTR", 0x100, 32, [
      Field<"ADDR", 0, 32, ReadWrite, "Pointer to the descriptor structure to be processed for channel 0.">,
    ], "DCP channel 0 command pointer address register">,
    Register<"CH0SEMA", 0x110, 32, [
      Field<"INCREMENT", 0, 8, ReadWrite, "The value written to this field is added to the semaphore count in an atomic way such that the simultaneous software adds and DCP hardware substracts happening on the same clock are protected">,
      Field<"VALUE", 16, 8, Read, "This read-only field shows the current (instantaneous) value of the semaphore counter.">,
    ], "DCP channel 0 semaphore register">,
    Register<"CH0STAT", 0x120, 32, [
      Field<"HASH_MISMATCH", 1, 1, ReadWrite, "This bit indicates that a hashing check operation mismatched for the control packets that enable the HASH_CHECK bit">,
      Field<"ERROR_SETUP", 2, 1, ReadWrite, "This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)">,
      Field<"ERROR_PACKET", 3, 1, ReadWrite, "This bit indicates that a bus error occurred when reading the packet or payload, or when writing the status back to the packet payload">,
      Field<"ERROR_SRC", 4, 1, ReadWrite, "This bit indicates that a bus error occurred when reading from the source buffer">,
      Field<"ERROR_DST", 5, 1, ReadWrite, "This bit indicates that a bus error occurred when storing to the destination buffer">,
      Field<"ERROR_PAGEFAULT", 6, 1, ReadWrite, "This bit indicates that a page fault occurred while converting a virtual address to a physical address">,
      Field<"ERROR_CODE", 16, 8, ReadWrite, "Indicates the additional error codes for some of the error conditions", [
        Enum<"NEXT_CHAIN_IS_0", 1, "Error signalled because the next pointer is 0x00000000">,
        Enum<"NO_CHAIN", 2, "Error signalled because the semaphore is non-zero and neither chain bit is set">,
        Enum<"CONTEXT_ERROR", 3, "Error signalled because an error is reported reading/writing the context buffer">,
        Enum<"PAYLOAD_ERROR", 4, "Error signalled because an error is reported reading/writing the payload">,
        Enum<"INVALID_MODE", 5, "Error signalled because the control packet specifies an invalid mode select (for instance, blit + hash)">,
      ]>,
      Field<"TAG", 24, 8, Read, "Indicates the tag from the last completed packet in the command structure">,
    ], "DCP channel 0 status register">,
    Register<"CH0STAT_SET", 0x124, 32, [
      Field<"HASH_MISMATCH", 1, 1, ReadWrite, "This bit indicates that a hashing check operation mismatched for the control packets that enable the HASH_CHECK bit">,
      Field<"ERROR_SETUP", 2, 1, ReadWrite, "This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)">,
      Field<"ERROR_PACKET", 3, 1, ReadWrite, "This bit indicates that a bus error occurred when reading the packet or payload, or when writing the status back to the packet payload">,
      Field<"ERROR_SRC", 4, 1, ReadWrite, "This bit indicates that a bus error occurred when reading from the source buffer">,
      Field<"ERROR_DST", 5, 1, ReadWrite, "This bit indicates that a bus error occurred when storing to the destination buffer">,
      Field<"ERROR_PAGEFAULT", 6, 1, ReadWrite, "This bit indicates that a page fault occurred while converting a virtual address to a physical address">,
      Field<"ERROR_CODE", 16, 8, ReadWrite, "Indicates the additional error codes for some of the error conditions", [
        Enum<"NEXT_CHAIN_IS_0", 1, "Error signalled because the next pointer is 0x00000000">,
        Enum<"NO_CHAIN", 2, "Error signalled because the semaphore is non-zero and neither chain bit is set">,
        Enum<"CONTEXT_ERROR", 3, "Error signalled because an error is reported reading/writing the context buffer">,
        Enum<"PAYLOAD_ERROR", 4, "Error signalled because an error is reported reading/writing the payload">,
        Enum<"INVALID_MODE", 5, "Error signalled because the control packet specifies an invalid mode select (for instance, blit + hash)">,
      ]>,
      Field<"TAG", 24, 8, Read, "Indicates the tag from the last completed packet in the command structure">,
    ], "DCP channel 0 status register">,
    Register<"CH0STAT_CLR", 0x128, 32, [
      Field<"HASH_MISMATCH", 1, 1, ReadWrite, "This bit indicates that a hashing check operation mismatched for the control packets that enable the HASH_CHECK bit">,
      Field<"ERROR_SETUP", 2, 1, ReadWrite, "This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)">,
      Field<"ERROR_PACKET", 3, 1, ReadWrite, "This bit indicates that a bus error occurred when reading the packet or payload, or when writing the status back to the packet payload">,
      Field<"ERROR_SRC", 4, 1, ReadWrite, "This bit indicates that a bus error occurred when reading from the source buffer">,
      Field<"ERROR_DST", 5, 1, ReadWrite, "This bit indicates that a bus error occurred when storing to the destination buffer">,
      Field<"ERROR_PAGEFAULT", 6, 1, ReadWrite, "This bit indicates that a page fault occurred while converting a virtual address to a physical address">,
      Field<"ERROR_CODE", 16, 8, ReadWrite, "Indicates the additional error codes for some of the error conditions", [
        Enum<"NEXT_CHAIN_IS_0", 1, "Error signalled because the next pointer is 0x00000000">,
        Enum<"NO_CHAIN", 2, "Error signalled because the semaphore is non-zero and neither chain bit is set">,
        Enum<"CONTEXT_ERROR", 3, "Error signalled because an error is reported reading/writing the context buffer">,
        Enum<"PAYLOAD_ERROR", 4, "Error signalled because an error is reported reading/writing the payload">,
        Enum<"INVALID_MODE", 5, "Error signalled because the control packet specifies an invalid mode select (for instance, blit + hash)">,
      ]>,
      Field<"TAG", 24, 8, Read, "Indicates the tag from the last completed packet in the command structure">,
    ], "DCP channel 0 status register">,
    Register<"CH0STAT_TOG", 0x12c, 32, [
      Field<"HASH_MISMATCH", 1, 1, ReadWrite, "This bit indicates that a hashing check operation mismatched for the control packets that enable the HASH_CHECK bit">,
      Field<"ERROR_SETUP", 2, 1, ReadWrite, "This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)">,
      Field<"ERROR_PACKET", 3, 1, ReadWrite, "This bit indicates that a bus error occurred when reading the packet or payload, or when writing the status back to the packet payload">,
      Field<"ERROR_SRC", 4, 1, ReadWrite, "This bit indicates that a bus error occurred when reading from the source buffer">,
      Field<"ERROR_DST", 5, 1, ReadWrite, "This bit indicates that a bus error occurred when storing to the destination buffer">,
      Field<"ERROR_PAGEFAULT", 6, 1, ReadWrite, "This bit indicates that a page fault occurred while converting a virtual address to a physical address">,
      Field<"ERROR_CODE", 16, 8, ReadWrite, "Indicates the additional error codes for some of the error conditions", [
        Enum<"NEXT_CHAIN_IS_0", 1, "Error signalled because the next pointer is 0x00000000">,
        Enum<"NO_CHAIN", 2, "Error signalled because the semaphore is non-zero and neither chain bit is set">,
        Enum<"CONTEXT_ERROR", 3, "Error signalled because an error is reported reading/writing the context buffer">,
        Enum<"PAYLOAD_ERROR", 4, "Error signalled because an error is reported reading/writing the payload">,
        Enum<"INVALID_MODE", 5, "Error signalled because the control packet specifies an invalid mode select (for instance, blit + hash)">,
      ]>,
      Field<"TAG", 24, 8, Read, "Indicates the tag from the last completed packet in the command structure">,
    ], "DCP channel 0 status register">,
    Register<"CH0OPTS", 0x130, 32, [
      Field<"RECOVERY_TIMER", 0, 16, ReadWrite, "This field indicates the recovery time for the channel">,
    ], "DCP channel 0 options register">,
    Register<"CH0OPTS_SET", 0x134, 32, [
      Field<"RECOVERY_TIMER", 0, 16, ReadWrite, "This field indicates the recovery time for the channel">,
    ], "DCP channel 0 options register">,
    Register<"CH0OPTS_CLR", 0x138, 32, [
      Field<"RECOVERY_TIMER", 0, 16, ReadWrite, "This field indicates the recovery time for the channel">,
    ], "DCP channel 0 options register">,
    Register<"CH0OPTS_TOG", 0x13c, 32, [
      Field<"RECOVERY_TIMER", 0, 16, ReadWrite, "This field indicates the recovery time for the channel">,
    ], "DCP channel 0 options register">,
    Register<"CH1CMDPTR", 0x140, 32, [
      Field<"ADDR", 0, 32, ReadWrite, "Pointer to the descriptor structure to be processed for channel 1.">,
    ], "DCP channel 1 command pointer address register">,
    Register<"CH1SEMA", 0x150, 32, [
      Field<"INCREMENT", 0, 8, ReadWrite, "The value written to this field is added to the semaphore count in an atomic way, such that the simultaneous software adds and the DCP hardware substracts happening on the same clock are protected">,
      Field<"VALUE", 16, 8, Read, "This read-only field shows the current (instantaneous) value of the semaphore counter.">,
    ], "DCP channel 1 semaphore register">,
    Register<"CH1STAT", 0x160, 32, [
      Field<"HASH_MISMATCH", 1, 1, ReadWrite, "This bit indicates that a hashing check operation is mismatched for the control packets that enable the HASH_CHECK bit">,
      Field<"ERROR_SETUP", 2, 1, ReadWrite, "This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)">,
      Field<"ERROR_PACKET", 3, 1, ReadWrite, "This bit indicates that a bus error occurred when reading the packet or payload, or when writing the status back to the packet paylaod">,
      Field<"ERROR_SRC", 4, 1, ReadWrite, "This bit indicates that a bus error occurred when reading from the source buffer">,
      Field<"ERROR_DST", 5, 1, ReadWrite, "This bit indicates that a bus error occurred when storing to the destination buffer">,
      Field<"ERROR_PAGEFAULT", 6, 1, ReadWrite, "This bit indicates that a page fault occurred while converting a virtual address to a physical address">,
      Field<"ERROR_CODE", 16, 8, ReadWrite, "Indicates the additional error codes for some of the error conditions.", [
        Enum<"NEXT_CHAIN_IS_0", 1, "Error is signalled because the next pointer is 0x00000000.">,
        Enum<"NO_CHAIN", 2, "Error is signalled because the semaphore is of a non-zero value and neither of the chain bits is set.">,
        Enum<"CONTEXT_ERROR", 3, "Error is signalled because an error was reported when reading/writing the context buffer.">,
        Enum<"PAYLOAD_ERROR", 4, "Error is signalled because an error was reported when reading/writing the payload.">,
        Enum<"INVALID_MODE", 5, "Error is signalled because the control packet specifies an invalid mode select (for example, blit + hash).">,
      ]>,
      Field<"TAG", 24, 8, Read, "Indicates the tag from the last completed packet in the command structure.">,
    ], "DCP channel 1 status register">,
    Register<"CH1STAT_SET", 0x164, 32, [
      Field<"HASH_MISMATCH", 1, 1, ReadWrite, "This bit indicates that a hashing check operation is mismatched for the control packets that enable the HASH_CHECK bit">,
      Field<"ERROR_SETUP", 2, 1, ReadWrite, "This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)">,
      Field<"ERROR_PACKET", 3, 1, ReadWrite, "This bit indicates that a bus error occurred when reading the packet or payload, or when writing the status back to the packet paylaod">,
      Field<"ERROR_SRC", 4, 1, ReadWrite, "This bit indicates that a bus error occurred when reading from the source buffer">,
      Field<"ERROR_DST", 5, 1, ReadWrite, "This bit indicates that a bus error occurred when storing to the destination buffer">,
      Field<"ERROR_PAGEFAULT", 6, 1, ReadWrite, "This bit indicates that a page fault occurred while converting a virtual address to a physical address">,
      Field<"ERROR_CODE", 16, 8, ReadWrite, "Indicates the additional error codes for some of the error conditions.", [
        Enum<"NEXT_CHAIN_IS_0", 1, "Error is signalled because the next pointer is 0x00000000.">,
        Enum<"NO_CHAIN", 2, "Error is signalled because the semaphore is of a non-zero value and neither of the chain bits is set.">,
        Enum<"CONTEXT_ERROR", 3, "Error is signalled because an error was reported when reading/writing the context buffer.">,
        Enum<"PAYLOAD_ERROR", 4, "Error is signalled because an error was reported when reading/writing the payload.">,
        Enum<"INVALID_MODE", 5, "Error is signalled because the control packet specifies an invalid mode select (for example, blit + hash).">,
      ]>,
      Field<"TAG", 24, 8, Read, "Indicates the tag from the last completed packet in the command structure.">,
    ], "DCP channel 1 status register">,
    Register<"CH1STAT_CLR", 0x168, 32, [
      Field<"HASH_MISMATCH", 1, 1, ReadWrite, "This bit indicates that a hashing check operation is mismatched for the control packets that enable the HASH_CHECK bit">,
      Field<"ERROR_SETUP", 2, 1, ReadWrite, "This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)">,
      Field<"ERROR_PACKET", 3, 1, ReadWrite, "This bit indicates that a bus error occurred when reading the packet or payload, or when writing the status back to the packet paylaod">,
      Field<"ERROR_SRC", 4, 1, ReadWrite, "This bit indicates that a bus error occurred when reading from the source buffer">,
      Field<"ERROR_DST", 5, 1, ReadWrite, "This bit indicates that a bus error occurred when storing to the destination buffer">,
      Field<"ERROR_PAGEFAULT", 6, 1, ReadWrite, "This bit indicates that a page fault occurred while converting a virtual address to a physical address">,
      Field<"ERROR_CODE", 16, 8, ReadWrite, "Indicates the additional error codes for some of the error conditions.", [
        Enum<"NEXT_CHAIN_IS_0", 1, "Error is signalled because the next pointer is 0x00000000.">,
        Enum<"NO_CHAIN", 2, "Error is signalled because the semaphore is of a non-zero value and neither of the chain bits is set.">,
        Enum<"CONTEXT_ERROR", 3, "Error is signalled because an error was reported when reading/writing the context buffer.">,
        Enum<"PAYLOAD_ERROR", 4, "Error is signalled because an error was reported when reading/writing the payload.">,
        Enum<"INVALID_MODE", 5, "Error is signalled because the control packet specifies an invalid mode select (for example, blit + hash).">,
      ]>,
      Field<"TAG", 24, 8, Read, "Indicates the tag from the last completed packet in the command structure.">,
    ], "DCP channel 1 status register">,
    Register<"CH1STAT_TOG", 0x16c, 32, [
      Field<"HASH_MISMATCH", 1, 1, ReadWrite, "This bit indicates that a hashing check operation is mismatched for the control packets that enable the HASH_CHECK bit">,
      Field<"ERROR_SETUP", 2, 1, ReadWrite, "This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)">,
      Field<"ERROR_PACKET", 3, 1, ReadWrite, "This bit indicates that a bus error occurred when reading the packet or payload, or when writing the status back to the packet paylaod">,
      Field<"ERROR_SRC", 4, 1, ReadWrite, "This bit indicates that a bus error occurred when reading from the source buffer">,
      Field<"ERROR_DST", 5, 1, ReadWrite, "This bit indicates that a bus error occurred when storing to the destination buffer">,
      Field<"ERROR_PAGEFAULT", 6, 1, ReadWrite, "This bit indicates that a page fault occurred while converting a virtual address to a physical address">,
      Field<"ERROR_CODE", 16, 8, ReadWrite, "Indicates the additional error codes for some of the error conditions.", [
        Enum<"NEXT_CHAIN_IS_0", 1, "Error is signalled because the next pointer is 0x00000000.">,
        Enum<"NO_CHAIN", 2, "Error is signalled because the semaphore is of a non-zero value and neither of the chain bits is set.">,
        Enum<"CONTEXT_ERROR", 3, "Error is signalled because an error was reported when reading/writing the context buffer.">,
        Enum<"PAYLOAD_ERROR", 4, "Error is signalled because an error was reported when reading/writing the payload.">,
        Enum<"INVALID_MODE", 5, "Error is signalled because the control packet specifies an invalid mode select (for example, blit + hash).">,
      ]>,
      Field<"TAG", 24, 8, Read, "Indicates the tag from the last completed packet in the command structure.">,
    ], "DCP channel 1 status register">,
    Register<"CH1OPTS", 0x170, 32, [
      Field<"RECOVERY_TIMER", 0, 16, ReadWrite, "This field indicates the recovery time for the channel">,
    ], "DCP channel 1 options register">,
    Register<"CH1OPTS_SET", 0x174, 32, [
      Field<"RECOVERY_TIMER", 0, 16, ReadWrite, "This field indicates the recovery time for the channel">,
    ], "DCP channel 1 options register">,
    Register<"CH1OPTS_CLR", 0x178, 32, [
      Field<"RECOVERY_TIMER", 0, 16, ReadWrite, "This field indicates the recovery time for the channel">,
    ], "DCP channel 1 options register">,
    Register<"CH1OPTS_TOG", 0x17c, 32, [
      Field<"RECOVERY_TIMER", 0, 16, ReadWrite, "This field indicates the recovery time for the channel">,
    ], "DCP channel 1 options register">,
    Register<"CH2CMDPTR", 0x180, 32, [
      Field<"ADDR", 0, 32, ReadWrite, "Pointer to the descriptor structure to be processed for channel 2.">,
    ], "DCP channel 2 command pointer address register">,
    Register<"CH2SEMA", 0x190, 32, [
      Field<"INCREMENT", 0, 8, ReadWrite, "The value written to this field is added to the semaphore count in an atomic way, such that the simultaneous software adds and DCP hardware substracts happening on the same clock are protected">,
      Field<"VALUE", 16, 8, Read, "This read-only field shows the current (instantaneous) value of the semaphore counter.">,
    ], "DCP channel 2 semaphore register">,
    Register<"CH2STAT", 0x1a0, 32, [
      Field<"HASH_MISMATCH", 1, 1, ReadWrite, "This bit indicates that a hashing check operation is mismatched for the control packets that enable the HASH_CHECK bit">,
      Field<"ERROR_SETUP", 2, 1, ReadWrite, "This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)">,
      Field<"ERROR_PACKET", 3, 1, ReadWrite, "This bit indicates that a bus error occurred when reading the packet or payload, or when writing the status back to the packet paylaod">,
      Field<"ERROR_SRC", 4, 1, ReadWrite, "This bit indicates that a bus error occurred when reading from the source buffer">,
      Field<"ERROR_DST", 5, 1, ReadWrite, "This bit indicates that a bus error occurred when storing to the destination buffer">,
      Field<"ERROR_PAGEFAULT", 6, 1, ReadWrite, "This bit indicates that a page fault occurred while converting a virtual address to a physical address">,
      Field<"ERROR_CODE", 16, 8, ReadWrite, "Indicates additional error codes for some of the error conditions.", [
        Enum<"NEXT_CHAIN_IS_0", 1, "Error is signalled because the next pointer is 0x00000000.">,
        Enum<"NO_CHAIN", 2, "Error is signalled because the semaphore is of a non-zero value and neither of the chain bits is set.">,
        Enum<"CONTEXT_ERROR", 3, "Error is signalled because an error was reported while reading/writing the context buffer.">,
        Enum<"PAYLOAD_ERROR", 4, "Error is signalled because an error was reported while reading/writing the payload.">,
        Enum<"INVALID_MODE", 5, "Error is signalled because the control packet specifies an invalid mode select (for instance, blit + hash).">,
      ]>,
      Field<"TAG", 24, 8, Read, "Indicates the tag from the last completed packet in the command structure.">,
    ], "DCP channel 2 status register">,
    Register<"CH2STAT_SET", 0x1a4, 32, [
      Field<"HASH_MISMATCH", 1, 1, ReadWrite, "This bit indicates that a hashing check operation is mismatched for the control packets that enable the HASH_CHECK bit">,
      Field<"ERROR_SETUP", 2, 1, ReadWrite, "This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)">,
      Field<"ERROR_PACKET", 3, 1, ReadWrite, "This bit indicates that a bus error occurred when reading the packet or payload, or when writing the status back to the packet paylaod">,
      Field<"ERROR_SRC", 4, 1, ReadWrite, "This bit indicates that a bus error occurred when reading from the source buffer">,
      Field<"ERROR_DST", 5, 1, ReadWrite, "This bit indicates that a bus error occurred when storing to the destination buffer">,
      Field<"ERROR_PAGEFAULT", 6, 1, ReadWrite, "This bit indicates that a page fault occurred while converting a virtual address to a physical address">,
      Field<"ERROR_CODE", 16, 8, ReadWrite, "Indicates additional error codes for some of the error conditions.", [
        Enum<"NEXT_CHAIN_IS_0", 1, "Error is signalled because the next pointer is 0x00000000.">,
        Enum<"NO_CHAIN", 2, "Error is signalled because the semaphore is of a non-zero value and neither of the chain bits is set.">,
        Enum<"CONTEXT_ERROR", 3, "Error is signalled because an error was reported while reading/writing the context buffer.">,
        Enum<"PAYLOAD_ERROR", 4, "Error is signalled because an error was reported while reading/writing the payload.">,
        Enum<"INVALID_MODE", 5, "Error is signalled because the control packet specifies an invalid mode select (for instance, blit + hash).">,
      ]>,
      Field<"TAG", 24, 8, Read, "Indicates the tag from the last completed packet in the command structure.">,
    ], "DCP channel 2 status register">,
    Register<"CH2STAT_CLR", 0x1a8, 32, [
      Field<"HASH_MISMATCH", 1, 1, ReadWrite, "This bit indicates that a hashing check operation is mismatched for the control packets that enable the HASH_CHECK bit">,
      Field<"ERROR_SETUP", 2, 1, ReadWrite, "This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)">,
      Field<"ERROR_PACKET", 3, 1, ReadWrite, "This bit indicates that a bus error occurred when reading the packet or payload, or when writing the status back to the packet paylaod">,
      Field<"ERROR_SRC", 4, 1, ReadWrite, "This bit indicates that a bus error occurred when reading from the source buffer">,
      Field<"ERROR_DST", 5, 1, ReadWrite, "This bit indicates that a bus error occurred when storing to the destination buffer">,
      Field<"ERROR_PAGEFAULT", 6, 1, ReadWrite, "This bit indicates that a page fault occurred while converting a virtual address to a physical address">,
      Field<"ERROR_CODE", 16, 8, ReadWrite, "Indicates additional error codes for some of the error conditions.", [
        Enum<"NEXT_CHAIN_IS_0", 1, "Error is signalled because the next pointer is 0x00000000.">,
        Enum<"NO_CHAIN", 2, "Error is signalled because the semaphore is of a non-zero value and neither of the chain bits is set.">,
        Enum<"CONTEXT_ERROR", 3, "Error is signalled because an error was reported while reading/writing the context buffer.">,
        Enum<"PAYLOAD_ERROR", 4, "Error is signalled because an error was reported while reading/writing the payload.">,
        Enum<"INVALID_MODE", 5, "Error is signalled because the control packet specifies an invalid mode select (for instance, blit + hash).">,
      ]>,
      Field<"TAG", 24, 8, Read, "Indicates the tag from the last completed packet in the command structure.">,
    ], "DCP channel 2 status register">,
    Register<"CH2STAT_TOG", 0x1ac, 32, [
      Field<"HASH_MISMATCH", 1, 1, ReadWrite, "This bit indicates that a hashing check operation is mismatched for the control packets that enable the HASH_CHECK bit">,
      Field<"ERROR_SETUP", 2, 1, ReadWrite, "This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)">,
      Field<"ERROR_PACKET", 3, 1, ReadWrite, "This bit indicates that a bus error occurred when reading the packet or payload, or when writing the status back to the packet paylaod">,
      Field<"ERROR_SRC", 4, 1, ReadWrite, "This bit indicates that a bus error occurred when reading from the source buffer">,
      Field<"ERROR_DST", 5, 1, ReadWrite, "This bit indicates that a bus error occurred when storing to the destination buffer">,
      Field<"ERROR_PAGEFAULT", 6, 1, ReadWrite, "This bit indicates that a page fault occurred while converting a virtual address to a physical address">,
      Field<"ERROR_CODE", 16, 8, ReadWrite, "Indicates additional error codes for some of the error conditions.", [
        Enum<"NEXT_CHAIN_IS_0", 1, "Error is signalled because the next pointer is 0x00000000.">,
        Enum<"NO_CHAIN", 2, "Error is signalled because the semaphore is of a non-zero value and neither of the chain bits is set.">,
        Enum<"CONTEXT_ERROR", 3, "Error is signalled because an error was reported while reading/writing the context buffer.">,
        Enum<"PAYLOAD_ERROR", 4, "Error is signalled because an error was reported while reading/writing the payload.">,
        Enum<"INVALID_MODE", 5, "Error is signalled because the control packet specifies an invalid mode select (for instance, blit + hash).">,
      ]>,
      Field<"TAG", 24, 8, Read, "Indicates the tag from the last completed packet in the command structure.">,
    ], "DCP channel 2 status register">,
    Register<"CH2OPTS", 0x1b0, 32, [
      Field<"RECOVERY_TIMER", 0, 16, ReadWrite, "This field indicates the recovery time for the channel">,
    ], "DCP channel 2 options register">,
    Register<"CH2OPTS_SET", 0x1b4, 32, [
      Field<"RECOVERY_TIMER", 0, 16, ReadWrite, "This field indicates the recovery time for the channel">,
    ], "DCP channel 2 options register">,
    Register<"CH2OPTS_CLR", 0x1b8, 32, [
      Field<"RECOVERY_TIMER", 0, 16, ReadWrite, "This field indicates the recovery time for the channel">,
    ], "DCP channel 2 options register">,
    Register<"CH2OPTS_TOG", 0x1bc, 32, [
      Field<"RECOVERY_TIMER", 0, 16, ReadWrite, "This field indicates the recovery time for the channel">,
    ], "DCP channel 2 options register">,
    Register<"CH3CMDPTR", 0x1c0, 32, [
      Field<"ADDR", 0, 32, ReadWrite, "Pointer to the descriptor structure to be processed for channel 3.">,
    ], "DCP channel 3 command pointer address register">,
    Register<"CH3SEMA", 0x1d0, 32, [
      Field<"INCREMENT", 0, 8, ReadWrite, "The value written to this field is added to the semaphore count in an atomic way, such that the simultaneous software adds and DCP hardware substracts happening on the same clock are protected">,
      Field<"VALUE", 16, 8, Read, "This read-only field shows the current (instantaneous) value of the semaphore counter.">,
    ], "DCP channel 3 semaphore register">,
    Register<"CH3STAT", 0x1e0, 32, [
      Field<"HASH_MISMATCH", 1, 1, ReadWrite, "This bit indicates that a hashing check operation is mismatched for the control packets that enable the HASH_CHECK bit">,
      Field<"ERROR_SETUP", 2, 1, ReadWrite, "This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)">,
      Field<"ERROR_PACKET", 3, 1, ReadWrite, "This bit indicates that a bus error occurred when reading the packet or payload or when writing the status back to the packet paylaod">,
      Field<"ERROR_SRC", 4, 1, ReadWrite, "This bit indicates that a bus error occurred when reading from the source buffer">,
      Field<"ERROR_DST", 5, 1, ReadWrite, "This bit indicates that a bus error occurred when storing to the destination buffer">,
      Field<"ERROR_PAGEFAULT", 6, 1, ReadWrite, "This bit indicates that a page fault occurred while converting a virtual address to a physical address">,
      Field<"ERROR_CODE", 16, 8, ReadWrite, "Indicates additional error codes for some of the error conditions.", [
        Enum<"NEXT_CHAIN_IS_0", 1, "Error is signalled because the next pointer is 0x00000000.">,
        Enum<"NO_CHAIN", 2, "Error is signalled because the semaphore is of a non-zero value and neither of the chain bits is set.">,
        Enum<"CONTEXT_ERROR", 3, "Error is signalled because an error was reported while reading/writing the context buffer.">,
        Enum<"PAYLOAD_ERROR", 4, "Error is signalled because an error was reported while reading/writing the payload.">,
        Enum<"INVALID_MODE", 5, "Error is signalled because the control packet specifies an invalid mode select (for example, blit + hash).">,
      ]>,
      Field<"TAG", 24, 8, Read, "Indicates the tag from the last completed packet in the command structure.">,
    ], "DCP channel 3 status register">,
    Register<"CH3STAT_SET", 0x1e4, 32, [
      Field<"HASH_MISMATCH", 1, 1, ReadWrite, "This bit indicates that a hashing check operation is mismatched for the control packets that enable the HASH_CHECK bit">,
      Field<"ERROR_SETUP", 2, 1, ReadWrite, "This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)">,
      Field<"ERROR_PACKET", 3, 1, ReadWrite, "This bit indicates that a bus error occurred when reading the packet or payload or when writing the status back to the packet paylaod">,
      Field<"ERROR_SRC", 4, 1, ReadWrite, "This bit indicates that a bus error occurred when reading from the source buffer">,
      Field<"ERROR_DST", 5, 1, ReadWrite, "This bit indicates that a bus error occurred when storing to the destination buffer">,
      Field<"ERROR_PAGEFAULT", 6, 1, ReadWrite, "This bit indicates that a page fault occurred while converting a virtual address to a physical address">,
      Field<"ERROR_CODE", 16, 8, ReadWrite, "Indicates additional error codes for some of the error conditions.", [
        Enum<"NEXT_CHAIN_IS_0", 1, "Error is signalled because the next pointer is 0x00000000.">,
        Enum<"NO_CHAIN", 2, "Error is signalled because the semaphore is of a non-zero value and neither of the chain bits is set.">,
        Enum<"CONTEXT_ERROR", 3, "Error is signalled because an error was reported while reading/writing the context buffer.">,
        Enum<"PAYLOAD_ERROR", 4, "Error is signalled because an error was reported while reading/writing the payload.">,
        Enum<"INVALID_MODE", 5, "Error is signalled because the control packet specifies an invalid mode select (for example, blit + hash).">,
      ]>,
      Field<"TAG", 24, 8, Read, "Indicates the tag from the last completed packet in the command structure.">,
    ], "DCP channel 3 status register">,
    Register<"CH3STAT_CLR", 0x1e8, 32, [
      Field<"HASH_MISMATCH", 1, 1, ReadWrite, "This bit indicates that a hashing check operation is mismatched for the control packets that enable the HASH_CHECK bit">,
      Field<"ERROR_SETUP", 2, 1, ReadWrite, "This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)">,
      Field<"ERROR_PACKET", 3, 1, ReadWrite, "This bit indicates that a bus error occurred when reading the packet or payload or when writing the status back to the packet paylaod">,
      Field<"ERROR_SRC", 4, 1, ReadWrite, "This bit indicates that a bus error occurred when reading from the source buffer">,
      Field<"ERROR_DST", 5, 1, ReadWrite, "This bit indicates that a bus error occurred when storing to the destination buffer">,
      Field<"ERROR_PAGEFAULT", 6, 1, ReadWrite, "This bit indicates that a page fault occurred while converting a virtual address to a physical address">,
      Field<"ERROR_CODE", 16, 8, ReadWrite, "Indicates additional error codes for some of the error conditions.", [
        Enum<"NEXT_CHAIN_IS_0", 1, "Error is signalled because the next pointer is 0x00000000.">,
        Enum<"NO_CHAIN", 2, "Error is signalled because the semaphore is of a non-zero value and neither of the chain bits is set.">,
        Enum<"CONTEXT_ERROR", 3, "Error is signalled because an error was reported while reading/writing the context buffer.">,
        Enum<"PAYLOAD_ERROR", 4, "Error is signalled because an error was reported while reading/writing the payload.">,
        Enum<"INVALID_MODE", 5, "Error is signalled because the control packet specifies an invalid mode select (for example, blit + hash).">,
      ]>,
      Field<"TAG", 24, 8, Read, "Indicates the tag from the last completed packet in the command structure.">,
    ], "DCP channel 3 status register">,
    Register<"CH3STAT_TOG", 0x1ec, 32, [
      Field<"HASH_MISMATCH", 1, 1, ReadWrite, "This bit indicates that a hashing check operation is mismatched for the control packets that enable the HASH_CHECK bit">,
      Field<"ERROR_SETUP", 2, 1, ReadWrite, "This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)">,
      Field<"ERROR_PACKET", 3, 1, ReadWrite, "This bit indicates that a bus error occurred when reading the packet or payload or when writing the status back to the packet paylaod">,
      Field<"ERROR_SRC", 4, 1, ReadWrite, "This bit indicates that a bus error occurred when reading from the source buffer">,
      Field<"ERROR_DST", 5, 1, ReadWrite, "This bit indicates that a bus error occurred when storing to the destination buffer">,
      Field<"ERROR_PAGEFAULT", 6, 1, ReadWrite, "This bit indicates that a page fault occurred while converting a virtual address to a physical address">,
      Field<"ERROR_CODE", 16, 8, ReadWrite, "Indicates additional error codes for some of the error conditions.", [
        Enum<"NEXT_CHAIN_IS_0", 1, "Error is signalled because the next pointer is 0x00000000.">,
        Enum<"NO_CHAIN", 2, "Error is signalled because the semaphore is of a non-zero value and neither of the chain bits is set.">,
        Enum<"CONTEXT_ERROR", 3, "Error is signalled because an error was reported while reading/writing the context buffer.">,
        Enum<"PAYLOAD_ERROR", 4, "Error is signalled because an error was reported while reading/writing the payload.">,
        Enum<"INVALID_MODE", 5, "Error is signalled because the control packet specifies an invalid mode select (for example, blit + hash).">,
      ]>,
      Field<"TAG", 24, 8, Read, "Indicates the tag from the last completed packet in the command structure.">,
    ], "DCP channel 3 status register">,
    Register<"CH3OPTS", 0x1f0, 32, [
      Field<"RECOVERY_TIMER", 0, 16, ReadWrite, "This field indicates the recovery time for the channel">,
    ], "DCP channel 3 options register">,
    Register<"CH3OPTS_SET", 0x1f4, 32, [
      Field<"RECOVERY_TIMER", 0, 16, ReadWrite, "This field indicates the recovery time for the channel">,
    ], "DCP channel 3 options register">,
    Register<"CH3OPTS_CLR", 0x1f8, 32, [
      Field<"RECOVERY_TIMER", 0, 16, ReadWrite, "This field indicates the recovery time for the channel">,
    ], "DCP channel 3 options register">,
    Register<"CH3OPTS_TOG", 0x1fc, 32, [
      Field<"RECOVERY_TIMER", 0, 16, ReadWrite, "This field indicates the recovery time for the channel">,
    ], "DCP channel 3 options register">,
    Register<"DBGSELECT", 0x400, 32, [
      Field<"INDEX", 0, 8, ReadWrite, "Selects a value to read via the debug data register.", [
        Enum<"CONTROL", 1, "CONTROL">,
        Enum<"OTPKEY0", 16, "OTPKEY0">,
        Enum<"OTPKEY1", 17, "OTPKEY1">,
        Enum<"OTPKEY2", 18, "OTPKEY2">,
        Enum<"OTPKEY3", 19, "OTPKEY3">,
      ]>,
    ], "DCP debug select register">,
    Register<"DBGDATA", 0x410, 32, [
      Field<"DATA", 0, 32, Read, "Debug data">,
    ], "DCP debug data register">,
    Register<"PAGETABLE", 0x420, 32, [
      Field<"ENABLE", 0, 1, ReadWrite, "Page table enable control">,
      Field<"FLUSH", 1, 1, ReadWrite, "Page table flush control. To flush the TLB, write this bit to 1 and then back to 0.">,
      Field<"BASE", 2, 30, ReadWrite, "Page table base address">,
    ], "DCP page table register">,
    Register<"VERSION", 0x430, 32, [
      Field<"STEP", 0, 16, Read, "Fixed read-only value reflecting the stepping of the version of the design implementation.">,
      Field<"MINOR", 16, 8, Read, "Fixed read-only value reflecting the MINOR version of the design implementation.">,
      Field<"MAJOR", 24, 8, Read, "Fixed read-only value reflecting the MAJOR version of the design implementation.">,
    ], "DCP version register">,
  ];
}

class DCPInstance<string Name, int Base> : PeripheralInstance<Name, Base, DCPPeripheral>;
def DCP : DCPInstance<"DCP", 0x402fc000>;

#endif // _PERIPHERALS_DCP_TD
