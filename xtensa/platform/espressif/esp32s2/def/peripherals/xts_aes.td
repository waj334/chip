#ifndef _PERIPHERALS_XTS_AES_TD
#define _PERIPHERALS_XTS_AES_TD

include "base.td"

def XTS_AESPeripheral : PeripheralType<"XTS_AES", "XTS-AES-128 Flash Encryption"> {
  let accessWidth = 32;
  let registers = [
    RepeatingRegister<"PLAIN", 16, 0x100, 32, [
      Field<"PLAIN", 0, 32, ReadWrite, "This register stores %sth 32-bit piece of plaintext.">,
    ], "Plaintext register %s">,
    Register<"LINESIZE", 0x140, 32, [
      Field<"LINESIZE", 0, 2, ReadWrite, "Configures the data size of a single encryption. 0: 128 bits. 1: 256 bits. 2: 512 bits.">,
    ], "Configures the size of target memory space">,
    Register<"DESTINATION", 0x144, 32, [
      Field<"DESTINATION", 0, 1, ReadWrite, "Configures the type of the external memory. Currently, it must be set to 0, as the Manual Encryption block only supports flash encryption. Errors may occur if users write 1. 0: flash. 1: external RAM.">,
    ], "Configures the type of the external memory">,
    Register<"PHYSICAL_ADDRESS", 0x148, 32, [
      Field<"PHYSICAL_ADDRESS", 0, 30, ReadWrite, "Physical address.">,
    ], "Physical address">,
    Register<"TRIGGER", 0x14c, 32, [
      Field<"TRIGGER", 0, 1, Write, "Set to enable manual encryption.">,
    ], "Activates AES algorithm">,
    Register<"RELEASE", 0x150, 32, [
      Field<"RELEASE", 0, 1, Write, "Set to grant SPI1 access to encrypted result.">,
    ], "Release control">,
    Register<"DESTROY", 0x154, 32, [
      Field<"DESTROY", 0, 1, Write, "Set to destroy encrypted result.">,
    ], "Destroys control">,
    Register<"STATE", 0x158, 32, [
      Field<"STATE", 0, 2, Read, "Indicates the status of the Manual Encryption block. 0x0 (XTS_AES_IDLE): idle. 0x1 (XTS_AES_BUSY): busy with encryption. 0x2 (XTS_AES_DONE): encryption is completed, but the encrypted result is not accessible to SPI. 0X3 (XTS_AES_RELEASE): encrypted result is accessible to SPI.">,
    ], "Status register">,
    Register<"DATE", 0x15c, 32, [
      Field<"DATE", 0, 30, Read, "Version control register.">,
    ], "Version control register">,
  ];
}

class XTS_AESInstance<string Name, int Base> : PeripheralInstance<Name, Base, XTS_AESPeripheral>;
def XTS_AES : XTS_AESInstance<"XTS_AES", 0x6003a100>;

#endif // _PERIPHERALS_XTS_AES_TD
