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
      Field<"TEXT_IN", 0, 32, ReadWrite, "Stores the source data when the AES accelerator operates in the Typical AES working mode.">,
    ], "Source data register %s">,
    RepeatingRegister<"TEXT_OUT", 4, 0x30, 32, [
      Field<"TEXT_OUT", 0, 32, ReadWrite, "Stores the result data when the AES accelerator operates in the Typical AES working mode.">,
    ], "Result data register %s">,
    Register<"MODE", 0x40, 32, [
      Field<"MODE", 0, 3, ReadWrite, "Defines the key length and the encryption/decryption of the AES accelerator.">,
    ], "AES Mode register">,
    Register<"TRIGGER", 0x48, 32, [
      Field<"TRIGGER", 0, 1, WriteOneToSet, "Set this bit to 1 to start AES calculation.">,
    ], "AES trigger register">,
    Register<"STATE", 0x4c, 32, [
      Field<"STATE", 0, 2, Read, "Stores the working status of the AES accelerator. For typical AES, 0: idle, 1: busy. For DMA-AES, 0: idle, 1: busy, 2: calculation_done.">,
    ], "AES state register">,
    RepeatingRegister<"IV_MEM", 4, 0x50, 32, [
    ], "The memory that stores initialization vector">,
    RepeatingRegister<"H_MEM", 4, 0x60, 32, [
    ], "The memory that stores GCM hash subkey">,
    RepeatingRegister<"J0_MEM", 4, 0x70, 32, [
    ], "The memory that stores J0">,
    RepeatingRegister<"T0_MEM", 4, 0x80, 32, [
    ], "The memory that stores T0">,
    Register<"DMA_ENABLE", 0x90, 32, [
      Field<"DMA_ENABLE", 0, 1, ReadWrite, "Defines the working mode of the AES accelerator. 1'b0: typical AES working mode, 1'b1: DMA-AES working mode.">,
    ], "AES accelerator working mode register">,
    Register<"BLOCK_MODE", 0x94, 32, [
      Field<"BLOCK_MODE", 0, 3, ReadWrite, "Defines the block cipher mode of the AES accelerator operating under the DMA-AES working mode. 0x0: ECB, 0x1: CBC, 0x2: OFB, 0x3: CTR, 0x4: CFB-8, 0x5: CFB-128, 0x6: reserved, 0x7: reserved.">,
    ], "AES cipher block mode register">,
    Register<"BLOCK_NUM", 0x98, 32, [
      Field<"BLOCK_NUM", 0, 32, ReadWrite, "Stores the Block Number of plaintext or ciphertext when the AES accelerator operates under the DMA-AES working mode.">,
    ], "AES block number register">,
    Register<"INC_SEL", 0x9c, 32, [
      Field<"INC_SEL", 0, 1, ReadWrite, "Defines the Standard Incrementing Function for CTR block operation. Set this bit to 0 or 1 to choose INC32 or INC128.">,
    ], "Standard incrementing function configure register">,
    Register<"AAD_BLOCK_NUM", 0xa0, 32, [
      Field<"AAD_BLOCK_NUM", 0, 32, ReadWrite, "Those bits stores the number of AAD block.">,
    ], "Additional Authential Data block number register">,
    Register<"REMAINDER_BIT_NUM", 0xa4, 32, [
      Field<"REMAINDER_BIT_NUM", 0, 7, ReadWrite, "Those bits stores the number of remainder bit.">,
    ], "AES remainder bit number register">,
    Register<"CONTINUE", 0xa8, 32, [
      Field<"CONTINUE", 0, 1, WriteOneToSet, "Set this bit to 1 to continue GCM operation.">,
    ], "AES continue register">,
    Register<"INT_CLR", 0xac, 32, [
      Field<"INT_CLEAR", 0, 1, WriteOneToClear, "Set this bit to 1 to clear AES interrupt.">,
    ], "AES Interrupt clear register">,
    Register<"INT_ENA", 0xb0, 32, [
      Field<"INT_ENA", 0, 1, ReadWrite, "Set this bit to 1 to enable AES interrupt and 0 to disable interrupt. This field is only effective for DMA-AES operation.">,
    ], "DMA-AES Interrupt enable register">,
    Register<"DATE", 0xb4, 32, [
      Field<"DATE", 0, 30, ReadWrite, "This bits stores the version information of AES.">,
    ], "AES version control register">,
    Register<"DMA_EXIT", 0xb8, 32, [
      Field<"DMA_EXIT", 0, 1, WriteOneToSet, "Set this bit to 1 to exit AES operation. This field is only effective for DMA-AES operation.">,
    ], "AES-DMA exit config">,
  ];
}

class AESInstance<string Name, int Base> : PeripheralInstance<Name, Base, AESPeripheral>;
def AES : AESInstance<"AES", 0x6003a000>;

#endif // _PERIPHERALS_AES_TD
