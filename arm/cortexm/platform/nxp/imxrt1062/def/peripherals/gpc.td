#ifndef _PERIPHERALS_GPC_TD
#define _PERIPHERALS_GPC_TD

include "base.td"

def GPCPeripheral : PeripheralType<"GPC", "GPC"> {
  let accessWidth = 32;
  let registers = [
    Register<"CNTR", 0x0, 32, [
      Field<"MEGA_PDN_REQ", 2, 1, ReadWrite, "MEGA domain power down request", [
        Enum<"MEGA_PDN_REQ_0", 0, "No Request">,
        Enum<"MEGA_PDN_REQ_1", 1, "Request power down sequence">,
      ]>,
      Field<"MEGA_PUP_REQ", 3, 1, ReadWrite, "MEGA domain power up request", [
        Enum<"MEGA_PUP_REQ_0", 0, "No Request">,
        Enum<"MEGA_PUP_REQ_1", 1, "Request power up sequence">,
      ]>,
      Field<"PDRAM0_PGE", 22, 1, ReadWrite, "FlexRAM PDRAM0 Power Gate Enable", [
        Enum<"PDRAM0_PGE_0", 0, "FlexRAM PDRAM0 domain will keep power on even if CPU core is power down.">,
        Enum<"PDRAM0_PGE_1", 1, "FlexRAM PDRAM0 domain will be power down once when CPU core is power down.">,
      ]>,
    ], "GPC Interface control register">,
    Register<"IMR1", 0x8, 32, [
      Field<"IMR1", 0, 32, ReadWrite, "IRQ[31:0] masking bits: 1-irq masked, 0-irq is not masked">,
    ], "IRQ masking register 1">,
    Register<"IMR2", 0xc, 32, [
      Field<"IMR2", 0, 32, ReadWrite, "IRQ[63:32] masking bits: 1-irq masked, 0-irq is not masked">,
    ], "IRQ masking register 2">,
    Register<"IMR3", 0x10, 32, [
      Field<"IMR3", 0, 32, ReadWrite, "IRQ[95:64] masking bits: 1-irq masked, 0-irq is not masked">,
    ], "IRQ masking register 3">,
    Register<"IMR4", 0x14, 32, [
      Field<"IMR4", 0, 32, ReadWrite, "IRQ[127:96] masking bits: 1-irq masked, 0-irq is not masked">,
    ], "IRQ masking register 4">,
    Register<"ISR1", 0x18, 32, [
      Field<"ISR1", 0, 32, Read, "IRQ[31:0] status, read only">,
    ], "IRQ status resister 1">,
    Register<"ISR2", 0x1c, 32, [
      Field<"ISR2", 0, 32, Read, "IRQ[63:32] status, read only">,
    ], "IRQ status resister 2">,
    Register<"ISR3", 0x20, 32, [
      Field<"ISR3", 0, 32, Read, "IRQ[95:64] status, read only">,
    ], "IRQ status resister 3">,
    Register<"ISR4", 0x24, 32, [
      Field<"ISR4", 0, 32, Read, "IRQ[127:96] status, read only">,
    ], "IRQ status resister 4">,
    Register<"IMR5", 0x34, 32, [
      Field<"IMR5", 0, 32, ReadWrite, "IRQ[159:128] masking bits: 1-irq masked, 0-irq is not masked">,
    ], "IRQ masking register 5">,
    Register<"ISR5", 0x38, 32, [
      Field<"ISR4", 0, 32, Read, "IRQ[159:128] status, read only">,
    ], "IRQ status resister 5">,
  ];
}

class GPCInstance<string Name, int Base> : PeripheralInstance<Name, Base, GPCPeripheral>;
def GPC : GPCInstance<"GPC", 0x400f4000>;

#endif // _PERIPHERALS_GPC_TD
