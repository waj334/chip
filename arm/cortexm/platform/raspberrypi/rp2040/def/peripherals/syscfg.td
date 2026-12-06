#ifndef _PERIPHERALS_SYSCFG_TD
#define _PERIPHERALS_SYSCFG_TD

include "base.td"

def SYSCFGPeripheral : PeripheralType<"SYSCFG", "Register block for various chip control signals"> {
  let accessWidth = 32;
  let registers = [
    Register<"PROC0_NMI_MASK", 0x0, 32, [
      Field<"PROC0_NMI_MASK", 0, 32, ReadWrite, "Set a bit high to enable NMI from that IRQ">,
    ], "Processor core 0 NMI source mask">,
    Register<"PROC1_NMI_MASK", 0x4, 32, [
      Field<"PROC1_NMI_MASK", 0, 32, ReadWrite, "Set a bit high to enable NMI from that IRQ">,
    ], "Processor core 1 NMI source mask">,
    Register<"PROC_CONFIG", 0x8, 32, [
      Field<"PROC0_HALTED", 0, 1, Read, "Indication that proc0 has halted">,
      Field<"PROC1_HALTED", 1, 1, Read, "Indication that proc1 has halted">,
      Field<"PROC0_DAP_INSTID", 24, 4, ReadWrite, "Configure proc0 DAP instance ID. Recommend that this is NOT changed until you require debug access in multi-chip environment WARNING: do not set to 15 as this is reserved for RescueDP">,
      Field<"PROC1_DAP_INSTID", 28, 4, ReadWrite, "Configure proc1 DAP instance ID. Recommend that this is NOT changed until you require debug access in multi-chip environment WARNING: do not set to 15 as this is reserved for RescueDP">,
    ], "Configuration for processors">,
    Register<"PROC_IN_SYNC_BYPASS", 0xc, 32, [
      Field<"PROC_IN_SYNC_BYPASS", 0, 30, ReadWrite>,
    ], "For each bit, if 1, bypass the input synchronizer between that GPIO and the GPIO input register in the SIO. The input synchronizers should generally be unbypassed, to avoid injecting metastabilities into processors. If you're feeling brave, you can bypass to save two cycles of input latency. This register applies to GPIO 0...29.">,
    Register<"PROC_IN_SYNC_BYPASS_HI", 0x10, 32, [
      Field<"PROC_IN_SYNC_BYPASS_HI", 0, 6, ReadWrite>,
    ], "For each bit, if 1, bypass the input synchronizer between that GPIO and the GPIO input register in the SIO. The input synchronizers should generally be unbypassed, to avoid injecting metastabilities into processors. If you're feeling brave, you can bypass to save two cycles of input latency. This register applies to GPIO 30...35 (the QSPI IOs).">,
    Register<"DBGFORCE", 0x14, 32, [
      Field<"PROC0_SWDO", 0, 1, Read, "Observe the value of processor 0 SWDIO output.">,
      Field<"PROC0_SWDI", 1, 1, ReadWrite, "Directly drive processor 0 SWDIO input, if PROC0_ATTACH is set">,
      Field<"PROC0_SWCLK", 2, 1, ReadWrite, "Directly drive processor 0 SWCLK, if PROC0_ATTACH is set">,
      Field<"PROC0_ATTACH", 3, 1, ReadWrite, "Attach processor 0 debug port to syscfg controls, and disconnect it from external SWD pads.">,
      Field<"PROC1_SWDO", 4, 1, Read, "Observe the value of processor 1 SWDIO output.">,
      Field<"PROC1_SWDI", 5, 1, ReadWrite, "Directly drive processor 1 SWDIO input, if PROC1_ATTACH is set">,
      Field<"PROC1_SWCLK", 6, 1, ReadWrite, "Directly drive processor 1 SWCLK, if PROC1_ATTACH is set">,
      Field<"PROC1_ATTACH", 7, 1, ReadWrite, "Attach processor 1 debug port to syscfg controls, and disconnect it from external SWD pads.">,
    ], "Directly control the SWD debug port of either processor">,
    Register<"MEMPOWERDOWN", 0x18, 32, [
      Field<"SRAM0", 0, 1, ReadWrite>,
      Field<"SRAM1", 1, 1, ReadWrite>,
      Field<"SRAM2", 2, 1, ReadWrite>,
      Field<"SRAM3", 3, 1, ReadWrite>,
      Field<"SRAM4", 4, 1, ReadWrite>,
      Field<"SRAM5", 5, 1, ReadWrite>,
      Field<"USB", 6, 1, ReadWrite>,
      Field<"ROM", 7, 1, ReadWrite>,
    ], "Control power downs to memories. Set high to power down memories. Use with extreme caution">,
  ];
}

class SYSCFGInstance<string Name, int Base> : PeripheralInstance<Name, Base, SYSCFGPeripheral>;
def SYSCFG : SYSCFGInstance<"SYSCFG", 0x40004000>;

#endif // _PERIPHERALS_SYSCFG_TD
