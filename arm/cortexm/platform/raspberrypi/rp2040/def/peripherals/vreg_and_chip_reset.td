#ifndef _PERIPHERALS_VREG_AND_CHIP_RESET_TD
#define _PERIPHERALS_VREG_AND_CHIP_RESET_TD

include "base.td"

def VREG_AND_CHIP_RESETPeripheral : PeripheralType<"VREG_AND_CHIP_RESET", "control and status for on-chip voltage regulator and chip level reset subsystem"> {
  let accessWidth = 32;
  let registers = [
    Register<"VREG", 0x0, 32, [
      Field<"EN", 0, 1, ReadWrite, "enable 0=not enabled, 1=enabled">,
      Field<"HIZ", 1, 1, ReadWrite, "high impedance mode select 0=not in high impedance mode, 1=in high impedance mode">,
      Field<"VSEL", 4, 4, ReadWrite, "output voltage select 0000 to 0101 - 0.80V 0110 - 0.85V 0111 - 0.90V 1000 - 0.95V 1001 - 1.00V 1010 - 1.05V 1011 - 1.10V (default) 1100 - 1.15V 1101 - 1.20V 1110 - 1.25V 1111 - 1.30V">,
      Field<"ROK", 12, 1, Read, "regulation status 0=not in regulation, 1=in regulation">,
    ], "Voltage regulator control and status">,
    Register<"BOD", 0x4, 32, [
      Field<"EN", 0, 1, ReadWrite, "enable 0=not enabled, 1=enabled">,
      Field<"VSEL", 4, 4, ReadWrite, "threshold select 0000 - 0.473V 0001 - 0.516V 0010 - 0.559V 0011 - 0.602V 0100 - 0.645V 0101 - 0.688V 0110 - 0.731V 0111 - 0.774V 1000 - 0.817V 1001 - 0.860V (default) 1010 - 0.903V 1011 - 0.946V 1100 - 0.989V 1101 - 1.032V 1110 - 1.075V 1111 - 1.118V">,
    ], "brown-out detection control">,
    Register<"CHIP_RESET", 0x8, 32, [
      Field<"HAD_POR", 8, 1, Read, "Last reset was from the power-on reset or brown-out detection blocks">,
      Field<"HAD_RUN", 16, 1, Read, "Last reset was from the RUN pin">,
      Field<"HAD_PSM_RESTART", 20, 1, Read, "Last reset was from the debug port">,
      Field<"PSM_RESTART_FLAG", 24, 1, ReadWriteOneToClear, "This is set by psm_restart from the debugger. Its purpose is to branch bootcode to a safe mode when the debugger has issued a psm_restart in order to recover from a boot lock-up. In the safe mode the debugger can repair the boot code, clear this flag then reboot the processor.">,
    ], "Chip reset control and status">,
  ];
}

class VREG_AND_CHIP_RESETInstance<string Name, int Base> : PeripheralInstance<Name, Base, VREG_AND_CHIP_RESETPeripheral>;
def VREG_AND_CHIP_RESET : VREG_AND_CHIP_RESETInstance<"VREG_AND_CHIP_RESET", 0x40064000>;

#endif // _PERIPHERALS_VREG_AND_CHIP_RESET_TD
