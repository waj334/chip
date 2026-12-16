#ifndef _PERIPHERALS_PGC_TD
#define _PERIPHERALS_PGC_TD

include "base.td"

def PGCPeripheral : PeripheralType<"PGC", "PGC"> {
  let accessWidth = 32;
  let registers = [
    Register<"MEGA_CTRL", 0x220, 32, [
      Field<"PCR", 0, 1, ReadWrite, "Power Control PCR must not change from power-down request (pdn_req) assertion until the target subsystem is completely powered up", [
        Enum<"PCR_0", 0, "Do not switch off power even if pdn_req is asserted.">,
        Enum<"PCR_1", 1, "Switch off power when pdn_req is asserted.">,
      ]>,
    ], "PGC Mega Control Register">,
    Register<"MEGA_PUPSCR", 0x224, 32, [
      Field<"SW", 0, 6, ReadWrite, "After a power-up request (pup_req assertion), the PGC waits a number of IPG clocks equal to the value of SW before asserting power toggle on/off signal (switch_b)">,
      Field<"SW2ISO", 8, 6, ReadWrite, "After asserting power toggle on/off signal (switch_b), the PGC waits a number of IPG clocks equal to the value of SW2ISO before negating isolation">,
    ], "PGC Mega Power Up Sequence Control Register">,
    Register<"MEGA_PDNSCR", 0x228, 32, [
      Field<"ISO", 0, 6, ReadWrite, "After a power-down request (pdn_req assertion), the PGC waits a number of IPG clocks equal to the value of ISO before asserting isolation">,
      Field<"ISO2SW", 8, 6, ReadWrite, "After asserting isolation, the PGC waits a number of IPG clocks equal to the value of ISO2SW before negating power toggle on/off signal (switch_b)">,
    ], "PGC Mega Pull Down Sequence Control Register">,
    Register<"MEGA_SR", 0x22c, 32, [
      Field<"PSR", 0, 1, ReadWrite, "Power status", [
        Enum<"PSR_0", 0, "The target subsystem was not powered down for the previous power-down request.">,
        Enum<"PSR_1", 1, "The target subsystem was powered down for the previous power-down request.">,
      ]>,
    ], "PGC Mega Power Gating Controller Status Register">,
    Register<"CPU_CTRL", 0x2a0, 32, [
      Field<"PCR", 0, 1, ReadWrite, "Power Control PCR must not change from power-down request (pdn_req) assertion until the target subsystem is completely powered up", [
        Enum<"PCR_0", 0, "Do not switch off power even if pdn_req is asserted.">,
        Enum<"PCR_1", 1, "Switch off power when pdn_req is asserted.">,
      ]>,
    ], "PGC CPU Control Register">,
    Register<"CPU_PUPSCR", 0x2a4, 32, [
      Field<"SW", 0, 6, ReadWrite, "There are two different silicon revisions: 1">,
      Field<"SW2ISO", 8, 6, ReadWrite, "There are two different silicon revisions: 1">,
    ], "PGC CPU Power Up Sequence Control Register">,
    Register<"CPU_PDNSCR", 0x2a8, 32, [
      Field<"ISO", 0, 6, ReadWrite, "After a power-down request (pdn_req assertion), the PGC waits a number of 32k clocks equal to the value of ISO before asserting isolation">,
      Field<"ISO2SW", 8, 6, ReadWrite, "After asserting isolation, the PGC waits a number of 32k clocks equal to the value of ISO2SW before negating">,
    ], "PGC CPU Pull Down Sequence Control Register">,
    Register<"CPU_SR", 0x2ac, 32, [
      Field<"PSR", 0, 1, ReadWrite, "Power status", [
        Enum<"PSR_0", 0, "The target subsystem was not powered down for the previous power-down request.">,
        Enum<"PSR_1", 1, "The target subsystem was powered down for the previous power-down request.">,
      ]>,
    ], "PGC CPU Power Gating Controller Status Register">,
  ];
}

class PGCInstance<string Name, int Base> : PeripheralInstance<Name, Base, PGCPeripheral>;
def PGC : PGCInstance<"PGC", 0x400f4000>;

#endif // _PERIPHERALS_PGC_TD
