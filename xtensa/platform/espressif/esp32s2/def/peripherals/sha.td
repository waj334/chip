#ifndef _PERIPHERALS_SHA_TD
#define _PERIPHERALS_SHA_TD

include "base.td"

def SHAPeripheral : PeripheralType<"SHA", "SHA (Secure Hash Algorithm) Accelerator"> {
  let accessWidth = 32;
  let registers = [
    Register<"MODE", 0x0, 32, [
      Field<"MODE", 0, 3, ReadWrite, "Defines the SHA algorithm.">,
    ], "Defines the algorithm of SHA accelerator">,
    Register<"T_STRING", 0x4, 32, [
      Field<"T_STRING", 0, 32, ReadWrite, "Defines t_string for calculating the initial Hash value for SHA-512/t.">,
    ], "String content register for calculating initial Hash Value (only effective for SHA-512/t)">,
    Register<"T_LENGTH", 0x8, 32, [
      Field<"T_LENGTH", 0, 6, ReadWrite, "Defines t_length for calculating the initial Hash value for SHA-512/t.">,
    ], "String length register for calculating initial Hash Value (only effective for SHA-512/t)">,
    Register<"DMA_BLOCK_NUM", 0xc, 32, [
      Field<"DMA_BLOCK_NUM", 0, 6, ReadWrite, "Defines the DMA-SHA block number.">,
    ], "Block number register (only effective for DMA-SHA)">,
    Register<"START", 0x10, 32, [
      Field<"START", 0, 1, Write, "Write 1 to start Typical SHA calculation.">,
    ], "Starts the SHA accelerator for Typical SHA operation">,
    Register<"CONTINUE", 0x14, 32, [
      Field<"CONTINUE_OP", 0, 1, Write, "Write 1 to continue Typical SHA calculation.">,
    ], "Continues SHA operation (only effective in Typical SHA mode)">,
    Register<"BUSY", 0x18, 32, [
      Field<"STATE", 0, 1, Read, "Indicates the states of SHA accelerator. 1'h0: idle 1'h1: busy">,
    ], "Indicates if SHA Accelerator is busy or not">,
    Register<"DMA_START", 0x1c, 32, [
      Field<"DMA_START", 0, 1, Write, "Write 1 to start DMA-SHA calculation.">,
    ], "Starts the SHA accelerator for DMA-SHA operation">,
    Register<"DMA_CONTINUE", 0x20, 32, [
      Field<"DMA_CONTINUE", 0, 1, Write, "Write 1 to continue DMA-SHA calculation.">,
    ], "Continues SHA operation (only effective in DMA-SHA mode)">,
    Register<"INT_CLEAR", 0x24, 32, [
      Field<"CLEAR_INTERRUPT", 0, 1, Write, "Clears DMA-SHA interrupt.">,
    ], "DMA-SHA interrupt clear register">,
    Register<"INT_ENA", 0x28, 32, [
      Field<"INTERRUPT_ENA", 0, 1, ReadWrite, "Enables DMA-SHA interrupt.">,
    ], "DMA-SHA interrupt enable register">,
    Register<"DATE", 0x2c, 32, [
      Field<"DATE", 0, 30, ReadWrite, "Version control register.">,
    ], "Version control register">,
    RepeatingRegister<"H_MEM", 16, 0x40, 32, [
      Field<"H", 0, 32, ReadWrite, "Stores the %sth 32-bit piece of the Hash value.">,
    ], "Hash value">,
    RepeatingRegister<"M_MEM", 32, 0x80, 32, [
      Field<"M", 0, 32, ReadWrite, "Stores the %sth 32-bit piece of the message.">,
    ], "Message">,
  ];
}

class SHAInstance<string Name, int Base> : PeripheralInstance<Name, Base, SHAPeripheral>;
def SHA : SHAInstance<"SHA", 0x6003b000>;

#endif // _PERIPHERALS_SHA_TD
