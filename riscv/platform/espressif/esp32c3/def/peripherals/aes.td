#ifndef _PERIPHERALS_AES_TD
#define _PERIPHERALS_AES_TD

include "base.td"

def AESPeripheral : PeripheralType<"AES", "AES (Advanced Encryption Standard) Accelerator"> {
  let accessWidth = 32;
  let registers = [
    Register<"KEY_0", 0x0, 32, [
      Field<"KEY_0", 0, 32, ReadWrite, "This bits stores key_0 that is a part of key material.">,
    ], "Key material key_0 configure register">,
    Register<"KEY_1", 0x4, 32, [
      Field<"KEY_1", 0, 32, ReadWrite, "This bits stores key_1 that is a part of key material.">,
    ], "Key material key_1 configure register">,
    Register<"KEY_2", 0x8, 32, [
      Field<"KEY_2", 0, 32, ReadWrite, "This bits stores key_2 that is a part of key material.">,
    ], "Key material key_2 configure register">,
    Register<"KEY_3", 0xc, 32, [
      Field<"KEY_3", 0, 32, ReadWrite, "This bits stores key_3 that is a part of key material.">,
    ], "Key material key_3 configure register">,
    Register<"KEY_4", 0x10, 32, [
      Field<"KEY_4", 0, 32, ReadWrite, "This bits stores key_4 that is a part of key material.">,
    ], "Key material key_4 configure register">,
    Register<"KEY_5", 0x14, 32, [
      Field<"KEY_5", 0, 32, ReadWrite, "This bits stores key_5 that is a part of key material.">,
    ], "Key material key_5 configure register">,
    Register<"KEY_6", 0x18, 32, [
      Field<"KEY_6", 0, 32, ReadWrite, "This bits stores key_6 that is a part of key material.">,
    ], "Key material key_6 configure register">,
    Register<"KEY_7", 0x1c, 32, [
      Field<"KEY_7", 0, 32, ReadWrite, "This bits stores key_7 that is a part of key material.">,
    ], "Key material key_7 configure register">,
    Register<"TEXT_IN_0", 0x20, 32, [
      Field<"TEXT_IN_0", 0, 32, ReadWrite, "This bits stores text_in_0 that is a part of source text material.">,
    ], "source text material text_in_0 configure register">,
    Register<"TEXT_IN_1", 0x24, 32, [
      Field<"TEXT_IN_1", 0, 32, ReadWrite, "This bits stores text_in_1 that is a part of source text material.">,
    ], "source text material text_in_1 configure register">,
    Register<"TEXT_IN_2", 0x28, 32, [
      Field<"TEXT_IN_2", 0, 32, ReadWrite, "This bits stores text_in_2 that is a part of source text material.">,
    ], "source text material text_in_2 configure register">,
    Register<"TEXT_IN_3", 0x2c, 32, [
      Field<"TEXT_IN_3", 0, 32, ReadWrite, "This bits stores text_in_3 that is a part of source text material.">,
    ], "source text material text_in_3 configure register">,
    Register<"TEXT_OUT_0", 0x30, 32, [
      Field<"TEXT_OUT_0", 0, 32, ReadWrite, "This bits stores text_out_0 that is a part of result text material.">,
    ], "result text material text_out_0 configure register">,
    Register<"TEXT_OUT_1", 0x34, 32, [
      Field<"TEXT_OUT_1", 0, 32, ReadWrite, "This bits stores text_out_1 that is a part of result text material.">,
    ], "result text material text_out_1 configure register">,
    Register<"TEXT_OUT_2", 0x38, 32, [
      Field<"TEXT_OUT_2", 0, 32, ReadWrite, "This bits stores text_out_2 that is a part of result text material.">,
    ], "result text material text_out_2 configure register">,
    Register<"TEXT_OUT_3", 0x3c, 32, [
      Field<"TEXT_OUT_3", 0, 32, ReadWrite, "This bits stores text_out_3 that is a part of result text material.">,
    ], "result text material text_out_3 configure register">,
    Register<"MODE", 0x40, 32, [
      Field<"MODE", 0, 3, ReadWrite, "This bits decides which one operation mode will be used. 3'd0: AES-EN-128, 3'd1: AES-EN-192, 3'd2: AES-EN-256, 3'd4: AES-DE-128, 3'd5: AES-DE-192, 3'd6: AES-DE-256.">,
    ], "AES Mode register">,
    Register<"ENDIAN", 0x44, 32, [
      Field<"ENDIAN", 0, 6, ReadWrite, "endian. [1:0] key endian, [3:2] text_in endian or in_stream endian, [5:4] text_out endian or out_stream endian">,
    ], "AES Endian configure register">,
    Register<"TRIGGER", 0x48, 32, [
      Field<"TRIGGER", 0, 1, WriteOneToSet, "Set this bit to start AES calculation.">,
    ], "AES trigger register">,
    Register<"STATE", 0x4c, 32, [
      Field<"STATE", 0, 2, Read, "Those bits shows AES status. For typical AES, 0: idle, 1: busy. For DMA-AES, 0: idle, 1: busy, 2: calculation_done.">,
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
      Field<"DMA_ENABLE", 0, 1, ReadWrite, "1'b0: typical AES working mode, 1'b1: DMA-AES working mode.">,
    ], "DMA-AES working mode register">,
    Register<"BLOCK_MODE", 0x94, 32, [
      Field<"BLOCK_MODE", 0, 3, ReadWrite, "Those bits decides which block mode will be used. 0x0: ECB, 0x1: CBC, 0x2: OFB, 0x3: CTR, 0x4: CFB-8, 0x5: CFB-128, 0x6: GCM, 0x7: reserved.">,
    ], "AES cipher block mode register">,
    Register<"BLOCK_NUM", 0x98, 32, [
      Field<"BLOCK_NUM", 0, 32, ReadWrite, "Those bits stores the number of Plaintext/ciphertext block.">,
    ], "AES block number register">,
    Register<"INC_SEL", 0x9c, 32, [
      Field<"INC_SEL", 0, 1, ReadWrite, "This bit decides the standard incrementing function. 0: INC32. 1: INC128.">,
    ], "Standard incrementing function configure register">,
    Register<"AAD_BLOCK_NUM", 0xa0, 32, [
      Field<"AAD_BLOCK_NUM", 0, 32, ReadWrite, "Those bits stores the number of AAD block.">,
    ], "Additional Authential Data block number register">,
    Register<"REMAINDER_BIT_NUM", 0xa4, 32, [
      Field<"REMAINDER_BIT_NUM", 0, 7, ReadWrite, "Those bits stores the number of remainder bit.">,
    ], "AES remainder bit number register">,
    Register<"CONTINUE", 0xa8, 32, [
      Field<"CONTINUE", 0, 1, WriteOneToSet, "Set this bit to continue GCM operation.">,
    ], "AES continue register">,
    Register<"INT_CLEAR", 0xac, 32, [
      Field<"INT_CLEAR", 0, 1, WriteOneToClear, "Set this bit to clear the AES interrupt.">,
    ], "AES Interrupt clear register">,
    Register<"INT_ENA", 0xb0, 32, [
      Field<"INT_ENA", 0, 1, ReadWrite, "Set this bit to enable interrupt that occurs when DMA-AES calculation is done.">,
    ], "AES Interrupt enable register">,
    Register<"DATE", 0xb4, 32, [
      Field<"DATE", 0, 30, ReadWrite, "This bits stores the version information of AES.">,
    ], "AES version control register">,
    Register<"DMA_EXIT", 0xb8, 32, [
      Field<"DMA_EXIT", 0, 1, WriteOneToSet, "Set this register to leave calculation done stage. Recommend to use it after software finishes reading DMA's output buffer.">,
    ], "AES-DMA exit config">,
  ];
}

class AESInstance<string Name, int Base> : PeripheralInstance<Name, Base, AESPeripheral>;
def AES : AESInstance<"AES", 0x6003a000>;

#endif // _PERIPHERALS_AES_TD
