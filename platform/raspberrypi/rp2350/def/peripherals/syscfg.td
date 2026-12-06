#ifndef _PERIPHERALS_SYSCFG_TD
#define _PERIPHERALS_SYSCFG_TD

include "base.td"

def SYSCFGPeripheral : PeripheralType<"SYSCFG", "Register block for various chip control signals"> {
  let accessWidth = 32;
  let registers = [
    Register<"PROC_CONFIG", 0x0, 32, [
      Field<"PROC0_HALTED", 0, 1, Read, "Indication that proc0 has halted">,
      Field<"PROC1_HALTED", 1, 1, Read, "Indication that proc1 has halted">,
    ], "Configuration for processors">,
    Register<"PROC_IN_SYNC_BYPASS", 0x4, 32, [
      Field<"GPIO", 0, 32, ReadWrite>,
    ], "For each bit, if 1, bypass the input synchronizer between that GPIO and the GPIO input register in the SIO. The input synchronizers should generally be unbypassed, to avoid injecting metastabilities into processors. If you're feeling brave, you can bypass to save two cycles of input latency. This register applies to GPIO 0...31.">,
    Register<"PROC_IN_SYNC_BYPASS_HI", 0x8, 32, [
      Field<"GPIO", 0, 16, ReadWrite>,
      Field<"USB_DP", 24, 1, ReadWrite>,
      Field<"USB_DM", 25, 1, ReadWrite>,
      Field<"QSPI_SCK", 26, 1, ReadWrite>,
      Field<"QSPI_CSN", 27, 1, ReadWrite>,
      Field<"QSPI_SD", 28, 4, ReadWrite>,
    ], "For each bit, if 1, bypass the input synchronizer between that GPIO and the GPIO input register in the SIO. The input synchronizers should generally be unbypassed, to avoid injecting metastabilities into processors. If you're feeling brave, you can bypass to save two cycles of input latency. This register applies to GPIO 32...47. USB GPIO 56..57 QSPI GPIO 58..63">,
    Register<"DBGFORCE", 0xc, 32, [
      Field<"SWDO", 0, 1, Read, "Observe the value of SWDIO output.">,
      Field<"SWDI", 1, 1, ReadWrite, "Directly drive SWDIO input, if ATTACH is set">,
      Field<"SWCLK", 2, 1, ReadWrite, "Directly drive SWCLK, if ATTACH is set">,
      Field<"ATTACH", 3, 1, ReadWrite, "Attach chip debug port to syscfg controls, and disconnect it from external SWD pads.">,
    ], "Directly control the chip SWD debug port">,
    Register<"MEMPOWERDOWN", 0x10, 32, [
      Field<"SRAM0", 0, 1, ReadWrite>,
      Field<"SRAM1", 1, 1, ReadWrite>,
      Field<"SRAM2", 2, 1, ReadWrite>,
      Field<"SRAM3", 3, 1, ReadWrite>,
      Field<"SRAM4", 4, 1, ReadWrite>,
      Field<"SRAM5", 5, 1, ReadWrite>,
      Field<"SRAM6", 6, 1, ReadWrite>,
      Field<"SRAM7", 7, 1, ReadWrite>,
      Field<"SRAM8", 8, 1, ReadWrite>,
      Field<"SRAM9", 9, 1, ReadWrite>,
      Field<"USB", 10, 1, ReadWrite>,
      Field<"ROM", 11, 1, ReadWrite>,
      Field<"BOOTRAM", 12, 1, ReadWrite>,
    ], "Control PD pins to memories. Set high to put memories to a low power state. In this state the memories will retain contents but not be accessible Use with caution">,
    Register<"AUXCTRL", 0x14, 32, [
      Field<"AUXCTRL", 0, 8, ReadWrite, "* Bits 7:3: Reserved * Bit 2: Set to mask OTP power analogue power supply detection from resetting OTP controller and PSM * Bit 1: When clear, the LPOSC output is XORed into the TRNG ROSC output as an additional, uncorrelated entropy source. When set, this behaviour is disabled. * Bit 0: Force POWMAN clock to switch to LPOSC, by asserting its WDRESET input. This must be set before initiating a watchdog reset of the RSM from a stage that includes CLOCKS, if POWMAN is running from clk_ref at the point that the watchdog reset takes place. Otherwise, the short pulse generated on clk_ref by the reset of the CLOCKS block may affect POWMAN register state.">,
    ], "Auxiliary system control register">,
  ];
}

class SYSCFGInstance<string Name, int Base> : PeripheralInstance<Name, Base, SYSCFGPeripheral>;
def SYSCFG : SYSCFGInstance<"SYSCFG", 0x40008000>;

#endif // _PERIPHERALS_SYSCFG_TD
