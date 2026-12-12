#ifndef _PERIPHERALS_XTS_AES_TD
#define _PERIPHERALS_XTS_AES_TD

include "base.td"

def XTS_AESPeripheral : PeripheralType<"XTS_AES", "XTS-AES-128 Flash Encryption"> {
  let accessWidth = 32;
  let registers = [
    RepeatingRegister<"PLAIN_MEM", 4, 0x0, 32, [
    ], "The memory that stores plaintext">,
    Register<"LINESIZE", 0x40, 32, [
      Field<"LINESIZE", 0, 1, ReadWrite, "This bit stores the line size parameter. 0: 16Byte, 1: 32Byte.">,
    ], "XTS-AES line-size register">,
    Register<"DESTINATION", 0x44, 32, [
      Field<"DESTINATION", 0, 1, ReadWrite, "This bit stores the destination. 0: flash(default). 1: reserved.">,
    ], "XTS-AES destination register">,
    Register<"PHYSICAL_ADDRESS", 0x48, 32, [
      Field<"PHYSICAL_ADDRESS", 0, 30, ReadWrite, "Those bits stores the physical address. If linesize is 16-byte, the physical address should be aligned of 16 bytes. If linesize is 32-byte, the physical address should be aligned of 32 bytes.">,
    ], "XTS-AES physical address register">,
    Register<"TRIGGER", 0x4c, 32, [
      Field<"TRIGGER", 0, 1, WriteOneToSet, "Set this bit to start manual encryption calculation">,
    ], "XTS-AES trigger register">,
    Register<"RELEASE", 0x50, 32, [
      Field<"RELEASE", 0, 1, WriteOneToSet, "Set this bit to release the manual encrypted result, after that the result will be visible to spi">,
    ], "XTS-AES release register">,
    Register<"DESTROY", 0x54, 32, [
      Field<"DESTROY", 0, 1, WriteOneToSet, "Set this bit to destroy XTS-AES result.">,
    ], "XTS-AES destroy register">,
    Register<"STATE", 0x58, 32, [
      Field<"STATE", 0, 2, Read, "Those bits shows XTS-AES status. 0=IDLE, 1=WORK, 2=RELEASE, 3=USE. IDLE means that XTS-AES is idle. WORK means that XTS-AES is busy with calculation. RELEASE means the encrypted result is generated but not visible to mspi. USE means that the encrypted result is visible to mspi.">,
    ], "XTS-AES status register">,
    Register<"DATE", 0x5c, 32, [
      Field<"DATE", 0, 30, ReadWrite, "Those bits stores the version information of XTS-AES.">,
    ], "XTS-AES version control register">,
  ];
}

class XTS_AESInstance<string Name, int Base> : PeripheralInstance<Name, Base, XTS_AESPeripheral>;
def XTS_AES : XTS_AESInstance<"XTS_AES", 0x600cc000>;

#endif // _PERIPHERALS_XTS_AES_TD
