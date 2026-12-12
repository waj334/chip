#ifndef _PERIPHERALS_XTS_AES_TD
#define _PERIPHERALS_XTS_AES_TD

include "base.td"

def XTS_AESPeripheral : PeripheralType<"XTS_AES", "XTS-AES-128 Flash Encryption"> {
  let accessWidth = 32;
  let registers = [
    RepeatingRegister<"PLAIN", 16, 0x0, 32, [
      Field<"PLAIN", 0, 32, ReadWrite, "Stores the nth 32-bit piece of plaintext.">,
    ], "Plaintext register %s">,
    Register<"LINESIZE", 0x40, 32, [
      Field<"LINESIZE", 0, 1, ReadWrite, "Configures the data size of one encryption.">,
    ], "XTS-AES line-size register">,
    Register<"DESTINATION", 0x44, 32, [
      Field<"DESTINATION", 0, 1, ReadWrite, "Configures the type of the external memory. Currently, it must be set to 0, as the Manual Encryption block only supports flash encryption. Errors may occurs if users write 1. 0:flash. 1: external RAM.">,
    ], "XTS-AES destination register">,
    Register<"PHYSICAL_ADDRESS", 0x48, 32, [
      Field<"PHYSICAL_ADDRESS", 0, 30, ReadWrite, "Those bits stores the physical address. If linesize is 16-byte, the physical address should be aligned of 16 bytes. If linesize is 32-byte, the physical address should be aligned of 32 bytes. If linesize is 64-byte, the physical address should be aligned of 64 bytes.">,
    ], "physical address">,
    Register<"TRIGGER", 0x4c, 32, [
      Field<"TRIGGER", 0, 1, WriteOneToSet, "Write 1 to activate manual encryption.">,
    ], "XTS-AES trigger register">,
    Register<"RELEASE", 0x50, 32, [
      Field<"RELEASE", 0, 1, WriteOneToSet, "Write 1 to grant SPI1 access to encrypted result.">,
    ], "XTS-AES release control register">,
    Register<"DESTROY", 0x54, 32, [
      Field<"DESTROY", 0, 1, WriteOneToSet, "Write 1 to destroy encrypted result.">,
    ], "XTS-AES destroy control register">,
    Register<"STATE", 0x58, 32, [
      Field<"STATE", 0, 2, Read, "Those bits indicates the status of the Manual Encryption block. 0X0 (XTS_AES_IDLE): idle. 0X1 (XTS_AES_BUSY): busy with encryption. 0X2 (XTS_AES_DONE): encryption is completed, but the encrypted result is not accessible to SPI. 0X3 (XTS_AES_AVAILABLE) encrypted result is accessible and available to SPI.">,
    ], "XTS-AES status register">,
    Register<"DATE", 0x5c, 32, [
      Field<"DATE", 0, 30, ReadWrite, "Manual Encryption block version information.">,
    ], "XTS-AES version control register">,
  ];
}

class XTS_AESInstance<string Name, int Base> : PeripheralInstance<Name, Base, XTS_AESPeripheral>;
def XTS_AES : XTS_AESInstance<"XTS_AES", 0x600cc000>;

#endif // _PERIPHERALS_XTS_AES_TD
