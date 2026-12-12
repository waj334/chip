#ifndef _PERIPHERALS_SHA_TD
#define _PERIPHERALS_SHA_TD

include "base.td"

def SHAPeripheral : PeripheralType<"SHA", "SHA (Secure Hash Algorithm) Accelerator"> {
  let accessWidth = 32;
  let registers = [
    Register<"MODE", 0x0, 32, [
      Field<"MODE", 0, 3, ReadWrite, "Sha mode.">,
    ], "Initial configuration register.">,
    Register<"T_STRING", 0x4, 32, [
      Field<"T_STRING", 0, 32, ReadWrite, "Sha t_string (used if and only if mode == SHA_512/t).">,
    ], "SHA 512/t configuration register 0.">,
    Register<"T_LENGTH", 0x8, 32, [
      Field<"T_LENGTH", 0, 6, ReadWrite, "Sha t_length (used if and only if mode == SHA_512/t).">,
    ], "SHA 512/t configuration register 1.">,
    Register<"DMA_BLOCK_NUM", 0xc, 32, [
      Field<"DMA_BLOCK_NUM", 0, 6, ReadWrite, "Dma-sha block number.">,
    ], "DMA configuration register 0.">,
    Register<"START", 0x10, 32, [
      Field<"START", 1, 31, Write, "Reserved.">,
    ], "Typical SHA configuration register 0.">,
    Register<"CONTINUE", 0x14, 32, [
      Field<"CONTINUE", 1, 31, Write, "Reserved.">,
    ], "Typical SHA configuration register 1.">,
    Register<"BUSY", 0x18, 32, [
      Field<"STATE", 0, 1, Read, "Sha busy state. 1'b0: idle. 1'b1: busy.">,
    ], "Busy register.">,
    Register<"DMA_START", 0x1c, 32, [
      Field<"DMA_START", 0, 1, WriteOneToSet, "Start dma-sha.">,
    ], "DMA configuration register 1.">,
    Register<"DMA_CONTINUE", 0x20, 32, [
      Field<"DMA_CONTINUE", 0, 1, WriteOneToSet, "Continue dma-sha.">,
    ], "DMA configuration register 2.">,
    Register<"CLEAR_IRQ", 0x24, 32, [
      Field<"CLEAR_INTERRUPT", 0, 1, WriteOneToClear, "Clear sha interrupt.">,
    ], "Interrupt clear register.">,
    Register<"IRQ_ENA", 0x28, 32, [
      Field<"INTERRUPT_ENA", 0, 1, ReadWrite, "Sha interrupt enable register. 1'b0: disable(default). 1'b1: enable.">,
    ], "Interrupt enable register.">,
    Register<"DATE", 0x2c, 32, [
      Field<"DATE", 0, 30, ReadWrite, "Sha date information/ sha version information.">,
    ], "Date register.">,
    RepeatingRegister<"H_MEM", 8, 0x40, 32, [
    ], "Sha H memory which contains intermediate hash or finial hash.">,
    RepeatingRegister<"M_MEM", 16, 0x80, 32, [
    ], "Sha M memory which contains message.">,
  ];
}

class SHAInstance<string Name, int Base> : PeripheralInstance<Name, Base, SHAPeripheral>;
def SHA : SHAInstance<"SHA", 0x6003b000>;

#endif // _PERIPHERALS_SHA_TD
