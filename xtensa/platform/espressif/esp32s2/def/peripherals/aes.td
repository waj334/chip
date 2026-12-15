#ifndef _PERIPHERALS_AES_TD
#define _PERIPHERALS_AES_TD

include "base.td"

def AESPeripheral : PeripheralType<"AES", "AES (Advanced Encryption Standard) Accelerator"> {
  let accessWidth = 32;
  let registers = [
    RepeatingRegister<"KEY", 8, 0x0, 32, [
      Field<"KEY", 0, 32, ReadWrite, "Stores AES keys.">,
    ], "AES key register %s">,
    RepeatingRegister<"TEXT_IN", 4, 0x20, 32, [
      Field<"TEXT_IN", 0, 32, ReadWrite, "Stores the source data when the AES Accelerator operates in the Typical AES working mode.">,
    ], "Source data register %s">,
    RepeatingRegister<"TEXT_OUT", 4, 0x30, 32, [
      Field<"TEXT_OUT", 0, 32, ReadWrite, "Stores the result data when the AES Accelerator operates in the Typical AES working mode.">,
    ], "Result data register %s">,
    Register<"MODE", 0x40, 32, [
      Field<"MODE", 0, 3, ReadWrite, "Defines the operation type of the AES Accelerator operating under the Typical AES working mode. & 0x0(AES_EN_128): AES-EN-128 # 0x1(AES_EN_192): AES-EN-192 # 0x2(AES_EN_256): AES-EN-256 # 0x4(AES_DE_128): AES-DE-128 # 0x5(AES_DE_192): AES-DE-192 # 0x6(AES_DE_256): AES-DE-256 &">,
    ], "AES working mode configuration register">,
    Register<"ENDIAN", 0x44, 32, [
      Field<"ENDIAN", 0, 6, ReadWrite, "Defines the endianness of input and output texts. & [1:0] key endian # [3:2] text_in endian or in_stream endian # [5:4] text_out endian or out_stream endian # &">,
    ], "Endian configuration register">,
    Register<"TRIGGER", 0x48, 32, [
      Field<"TRIGGER", 0, 1, Write, "Set this bit to 1 to start AES operation.">,
    ], "Operation start controlling register">,
    Register<"STATE", 0x4c, 32, [
      Field<"STATE", 0, 2, Read, "Stores the working status of the AES Accelerator. For details, see Table 3 for Typical AES working mode and Table 9 for DMA AES working mode. For typical AES; 0 = idle; 1 = busy. For DMA-AES; 0 = idle; 1 = busy; 2 = calculation_done.">,
    ], "Operation status register">,
    RepeatingRegister<"IV", 4, 0x50, 32, [
      Field<"IV", 0, 32, ReadWrite, "This register stores the %sth 32-bit piece of 128-bit initialization vector">,
    ], "initialization vector">,
    RepeatingRegister<"H", 4, 0x60, 32, [
      Field<"H", 0, 32, Read, "GCM hash subkey">,
    ], "GCM hash subkey">,
    RepeatingRegister<"J0", 4, 0x70, 32, [
      Field<"J0", 0, 32, ReadWrite, "This register stores the %sth 32-bit piece of 128-bit J0">,
    ], "J0">,
    RepeatingRegister<"T0", 4, 0x80, 32, [
      Field<"T0", 0, 32, Read, "This register stores the %sth 32-bit piece of 128-bit T0">,
    ], "T0">,
    Register<"DMA_ENABLE", 0x90, 32, [
      Field<"DMA_ENABLE", 0, 1, ReadWrite, "Defines the working mode of the AES Accelerator. For details, see Table 1. 1'h0: typical AES operation 1'h1: DMA-AES operation">,
    ], "DMA enable register">,
    Register<"BLOCK_MODE", 0x94, 32, [
      Field<"BLOCK_MODE", 0, 3, ReadWrite, "Defines the operation type of the AES Accelerator operating under the DMA-AES working mode. For details, see Table 8. & 3'h0(BLOCK_MODE_ECB): ECB # 3'h1(BLOCK_MODE_CBC): CBC # 3'h2(BLOCK_MODE_OFB): OFB # 3'h3(BLOCK_MODE_CTR): CTR # 3'h4(BLOCK_MODE_CFB8): CFB-8 # 3'h5(BLOCK_MODE_CFB128): CFB-128 # 3'h6(BLOCK_MODE_GCM): GCM &">,
    ], "Block operation type register">,
    Register<"BLOCK_NUM", 0x98, 32, [
      Field<"BLOCK_NUM", 0, 32, ReadWrite, "Stores the Block Number of plaintext or cipertext when the AES Accelerator operates under the DMA-AES working mode. For details, see Section 1.5.4.">,
    ], "Block number configuration register">,
    Register<"INC_SEL", 0x9c, 32, [
      Field<"INC_SEL", 0, 1, ReadWrite, "Defines the Standard Incrementing Function for CTR block operation. Set this bit to 0 or 1 to choose INC 32 or INC 128 .">,
    ], "Standard incrementing function register">,
    Register<"AAD_BLOCK_NUM", 0xa0, 32, [
      Field<"AAD_BLOCK_NUM", 0, 32, ReadWrite, "Stores the ADD Block Number for the GCM operation.">,
    ], "AAD block number configuration register">,
    Register<"REMAINDER_BIT_NUM", 0xa4, 32, [
      Field<"REMAINDER_BIT_NUM", 0, 7, ReadWrite, "Stores the Remainder Bit Number for the GCM operation.">,
    ], "Remainder bit number of plaintext/ciphertext">,
    Register<"CONTINUE_OP", 0xa8, 32, [
      Field<"CONTINUE_OP", 0, 1, Write, "Set this bit to 1 to continue AES operation.">,
    ], "Operation continue controlling register">,
    Register<"INT_CLR", 0xac, 32, [
      Field<"INT_CLR", 0, 1, Write, "Set this bit to 1 to clear AES interrupt.">,
    ], "DMA-AES interrupt clear register">,
    Register<"INT_ENA", 0xb0, 32, [
      Field<"INT_ENA", 0, 1, ReadWrite, "Set this bit to 1 to enable AES interrupt and 0 to disable interrupt.">,
    ], "DMA-AES interrupt enable register">,
    Register<"DATE", 0xb4, 32, [
      Field<"DATE", 0, 30, ReadWrite, "Version control register">,
    ], "Version control register">,
    Register<"DMA_EXIT", 0xb8, 32, [
      Field<"DMA_EXIT", 0, 1, Write, "Set this bit to 1 to exit AES operation. This register is only effective for DMA-AES operation.">,
    ], "Operation exit controlling register">,
  ];
}

class AESInstance<string Name, int Base> : PeripheralInstance<Name, Base, AESPeripheral>;
def AES : AESInstance<"AES", 0x6003a000>;

#endif // _PERIPHERALS_AES_TD
