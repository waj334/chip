#ifndef _PERIPHERALS_ATSAMX5X_AES_TD
#define _PERIPHERALS_ATSAMX5X_AES_TD

include "base.td"

def AESPeripheral : PeripheralType<"AES", "Advanced Encryption Standard"> {
  let registers = [
    Register<"CTRLA", 0x0, 32, [
      Field<"SWRST", 0, 1, ReadWriteOneToSet, "Software Reset">,
      Field<"ENABLE", 1, 1, ReadWrite, "Enable">,
      Field<"AESMODE", 2, 3, ReadWrite, "AES Modes of operation", [
        Enum<"ECB", 0, "Electronic code book mode">,
        Enum<"CBC", 1, "Cipher block chaining mode">,
        Enum<"OFB", 2, "Output feedback mode">,
        Enum<"CFB", 3, "Cipher feedback mode">,
        Enum<"COUNTER", 4, "Counter mode">,
        Enum<"CCM", 5, "CCM mode">,
        Enum<"GCM", 6, "Galois counter mode">,
      ]>,
      Field<"CFBS", 5, 3, ReadWrite, "Cipher Feedback Block Size", [
        Enum<"V_128BIT", 0, "128-bit Input data block for Encryption/Decryption in Cipher Feedback mode">,
        Enum<"V_64BIT", 1, "64-bit Input data block for Encryption/Decryption in Cipher Feedback mode">,
        Enum<"V_32BIT", 2, "32-bit Input data block for Encryption/Decryption in Cipher Feedback mode">,
        Enum<"V_16BIT", 3, "16-bit Input data block for Encryption/Decryption in Cipher Feedback mode">,
        Enum<"V_8BIT", 4, "8-bit Input data block for Encryption/Decryption in Cipher Feedback mode">,
      ]>,
      Field<"KEYSIZE", 8, 2, ReadWrite, "Encryption Key Size", [
        Enum<"V_128BIT", 0, "128-bit Key for Encryption / Decryption">,
        Enum<"V_192BIT", 1, "192-bit Key for Encryption / Decryption">,
        Enum<"V_256BIT", 2, "256-bit Key for Encryption / Decryption">,
      ]>,
      Field<"CIPHER", 10, 1, ReadWrite, "Cipher Mode", [
        Enum<"DEC", 0, "Decryption">,
        Enum<"ENC", 1, "Encryption">,
      ]>,
      Field<"STARTMODE", 11, 1, ReadWrite, "Start Mode Select", [
        Enum<"MANUAL", 0, "Start Encryption / Decryption in Manual mode">,
        Enum<"AUTO", 1, "Start Encryption / Decryption in Auto mode">,
      ]>,
      Field<"LOD", 12, 1, ReadWrite, "Last Output Data Mode", [
        Enum<"NONE", 0, "No effect">,
        Enum<"LAST", 1, "Start encryption in Last Output Data mode">,
      ]>,
      Field<"KEYGEN", 13, 1, ReadWrite, "Last Key Generation", [
        Enum<"NONE", 0, "No effect">,
        Enum<"LAST", 1, "Start Computation of the last NK words of the expanded key">,
      ]>,
      Field<"XORKEY", 14, 1, ReadWrite, "XOR Key Operation", [
        Enum<"NONE", 0, "No effect">,
        Enum<"XOR", 1, "The user keyword gets XORed with the previous keyword register content.">,
      ]>,
      Field<"CTYPE", 16, 4, ReadWrite, "Counter Measure Type">,
    ], "Control A">,
    Register<"CTRLB", 0x4, 8, [
      Field<"START", 0, 1, ReadWrite, "Start Encryption/Decryption">,
      Field<"NEWMSG", 1, 1, ReadWrite, "New message">,
      Field<"EOM", 2, 1, ReadWrite, "End of message">,
      Field<"GFMUL", 3, 1, ReadWrite, "GF Multiplication">,
    ], "Control B">,
    Register<"INTENCLR", 0x5, 8, [
      Field<"ENCCMP", 0, 1, ReadWriteOneToClear, "Encryption Complete Interrupt Enable">,
      Field<"GFMCMP", 1, 1, ReadWriteOneToClear, "GF Multiplication Complete Interrupt Enable">,
    ], "Interrupt Enable Clear">,
    Register<"INTENSET", 0x6, 8, [
      Field<"ENCCMP", 0, 1, ReadWriteOneToSet, "Encryption Complete Interrupt Enable">,
      Field<"GFMCMP", 1, 1, ReadWriteOneToSet, "GF Multiplication Complete Interrupt Enable">,
    ], "Interrupt Enable Set">,
    Register<"INTFLAG", 0x7, 8, [
      Field<"ENCCMP", 0, 1, ReadWriteOneToClear, "Encryption Complete">,
      Field<"GFMCMP", 1, 1, ReadWriteOneToClear, "GF Multiplication Complete">,
    ], "Interrupt Flag Status">,
    Register<"DATABUFPTR", 0x8, 8, [
      Field<"INDATAPTR", 0, 2, ReadWrite, "Input Data Pointer">,
    ], "Data buffer pointer">,
    Register<"DBGCTRL", 0x9, 8, [
      Field<"DBGRUN", 0, 1, ReadWrite, "Debug Run">,
    ], "Debug control">,
    RepeatingRegister<"KEYWORD", 8, 0xc, 32, [], "Keyword n">,
    Register<"INDATA", 0x38, 32, [], "Indata">,
    RepeatingRegister<"INTVECTV", 4, 0x3c, 32, [], "Initialisation Vector n">,
    RepeatingRegister<"HASHKEY", 4, 0x5c, 32, [], "Hash key n">,
    RepeatingRegister<"GHASH", 4, 0x6c, 32, [], "Galois Hash n">,
    Register<"CIPLEN", 0x80, 32, [], "Cipher Length">,
    Register<"RANDSEED", 0x84, 32, [], "Random Seed">,
  ];
}

def AES : PeripheralInstance<"AES", 0x42002400, AESPeripheral>;

#endif // _PERIPHERALS_ATSAMX5X_AES_TD
