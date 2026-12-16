#ifndef _PERIPHERALS_DMAMUX_TD
#define _PERIPHERALS_DMAMUX_TD

include "base.td"

def DMAMUXPeripheral : PeripheralType<"DMAMUX", "DMA_CH_MUX"> {
  let accessWidth = 32;
  let registers = [
    RepeatingRegister<"CHCFG", 32, 0x0, 32, [
      Field<"SOURCE", 0, 7, ReadWrite, "DMA Channel Source (Slot Number)">,
      Field<"A_ON", 29, 1, ReadWrite, "DMA Channel Always Enable", [
        Enum<"A_ON_0", 0, "DMA Channel Always ON function is disabled">,
        Enum<"A_ON_1", 1, "DMA Channel Always ON function is enabled">,
      ]>,
      Field<"TRIG", 30, 1, ReadWrite, "DMA Channel Trigger Enable", [
        Enum<"TRIG_0", 0, "Triggering is disabled. If triggering is disabled and ENBL is set, the DMA Channel will simply route the specified source to the DMA channel. (Normal mode)">,
        Enum<"TRIG_1", 1, "Triggering is enabled. If triggering is enabled and ENBL is set, the DMA_CH_MUX is in Periodic Trigger mode.">,
      ]>,
      Field<"ENBL", 31, 1, ReadWrite, "DMA Mux Channel Enable", [
        Enum<"ENBL_0", 0, "DMA Mux channel is disabled">,
        Enum<"ENBL_1", 1, "DMA Mux channel is enabled">,
      ]>,
    ], "Channel 0 Configuration Register">,
  ];
}

class DMAMUXInstance<string Name, int Base> : PeripheralInstance<Name, Base, DMAMUXPeripheral>;
def DMAMUX : DMAMUXInstance<"DMAMUX", 0x400ec000>;

#endif // _PERIPHERALS_DMAMUX_TD
