#ifndef _PERIPHERALS_AIPSTZ1_TD
#define _PERIPHERALS_AIPSTZ1_TD

include "base.td"

def AIPSTZ1Peripheral : PeripheralType<"AIPSTZ1", "AIPSTZ Control Registers"> {
  let accessWidth = 32;
  let registers = [
    Register<"MPR", 0x0, 32, [
      Field<"MPROT5", 8, 4, ReadWrite, "Master 5 Priviledge, Buffer, Read, Write Control.">,
      Field<"MPROT3", 16, 4, ReadWrite, "Master 3 Priviledge, Buffer, Read, Write Control.">,
      Field<"MPROT2", 20, 4, ReadWrite, "Master 2 Priviledge, Buffer, Read, Write Control">,
      Field<"MPROT1", 24, 4, ReadWrite, "Master 1 Priviledge, Buffer, Read, Write Control">,
      Field<"MPROT0", 28, 4, ReadWrite, "Master 0 Priviledge, Buffer, Read, Write Control">,
    ], "Master Priviledge Registers">,
    Register<"OPACR", 0x40, 32, [
      Field<"OPAC7", 0, 4, ReadWrite, "Off-platform Peripheral Access Control 7">,
      Field<"OPAC6", 4, 4, ReadWrite, "Off-platform Peripheral Access Control 6">,
      Field<"OPAC5", 8, 4, ReadWrite, "Off-platform Peripheral Access Control 5">,
      Field<"OPAC4", 12, 4, ReadWrite, "Off-platform Peripheral Access Control 4">,
      Field<"OPAC3", 16, 4, ReadWrite, "Off-platform Peripheral Access Control 3">,
      Field<"OPAC2", 20, 4, ReadWrite, "Off-platform Peripheral Access Control 2">,
      Field<"OPAC1", 24, 4, ReadWrite, "Off-platform Peripheral Access Control 1">,
      Field<"OPAC0", 28, 4, ReadWrite, "Off-platform Peripheral Access Control 0">,
    ], "Off-Platform Peripheral Access Control Registers">,
    Register<"OPACR1", 0x44, 32, [
      Field<"OPAC15", 0, 4, ReadWrite, "Off-platform Peripheral Access Control 15">,
      Field<"OPAC14", 4, 4, ReadWrite, "Off-platform Peripheral Access Control 14">,
      Field<"OPAC13", 8, 4, ReadWrite, "Off-platform Peripheral Access Control 13">,
      Field<"OPAC12", 12, 4, ReadWrite, "Off-platform Peripheral Access Control 12">,
      Field<"OPAC11", 16, 4, ReadWrite, "Off-platform Peripheral Access Control 11">,
      Field<"OPAC10", 20, 4, ReadWrite, "Off-platform Peripheral Access Control 10">,
      Field<"OPAC9", 24, 4, ReadWrite, "Off-platform Peripheral Access Control 9">,
      Field<"OPAC8", 28, 4, ReadWrite, "Off-platform Peripheral Access Control 8">,
    ], "Off-Platform Peripheral Access Control Registers">,
    Register<"OPACR2", 0x48, 32, [
      Field<"OPAC23", 0, 4, ReadWrite, "Off-platform Peripheral Access Control 23">,
      Field<"OPAC22", 4, 4, ReadWrite, "Off-platform Peripheral Access Control 22">,
      Field<"OPAC21", 8, 4, ReadWrite, "Off-platform Peripheral Access Control 21">,
      Field<"OPAC20", 12, 4, ReadWrite, "Off-platform Peripheral Access Control 20">,
      Field<"OPAC19", 16, 4, ReadWrite, "Off-platform Peripheral Access Control 19">,
      Field<"OPAC18", 20, 4, ReadWrite, "Off-platform Peripheral Access Control 18">,
      Field<"OPAC17", 24, 4, ReadWrite, "Off-platform Peripheral Access Control 17">,
      Field<"OPAC16", 28, 4, ReadWrite, "Off-platform Peripheral Access Control 16">,
    ], "Off-Platform Peripheral Access Control Registers">,
    Register<"OPACR3", 0x4c, 32, [
      Field<"OPAC31", 0, 4, ReadWrite, "Off-platform Peripheral Access Control 31">,
      Field<"OPAC30", 4, 4, ReadWrite, "Off-platform Peripheral Access Control 30">,
      Field<"OPAC29", 8, 4, ReadWrite, "Off-platform Peripheral Access Control 29">,
      Field<"OPAC28", 12, 4, ReadWrite, "Off-platform Peripheral Access Control 28">,
      Field<"OPAC27", 16, 4, ReadWrite, "Off-platform Peripheral Access Control 27">,
      Field<"OPAC26", 20, 4, ReadWrite, "Off-platform Peripheral Access Control 26">,
      Field<"OPAC25", 24, 4, ReadWrite, "Off-platform Peripheral Access Control 25">,
      Field<"OPAC24", 28, 4, ReadWrite, "Off-platform Peripheral Access Control 24">,
    ], "Off-Platform Peripheral Access Control Registers">,
    Register<"OPACR4", 0x50, 32, [
      Field<"OPAC33", 24, 4, ReadWrite, "Off-platform Peripheral Access Control 33">,
      Field<"OPAC32", 28, 4, ReadWrite, "Off-platform Peripheral Access Control 32">,
    ], "Off-Platform Peripheral Access Control Registers">,
  ];
}

class AIPSTZ1Instance<string Name, int Base> : PeripheralInstance<Name, Base, AIPSTZ1Peripheral>;
def AIPSTZ1 : AIPSTZ1Instance<"AIPSTZ1", 0x4007c000>;
def AIPSTZ2 : AIPSTZ1Instance<"AIPSTZ2", 0x4017c000>;
def AIPSTZ3 : AIPSTZ1Instance<"AIPSTZ3", 0x4027c000>;
def AIPSTZ4 : AIPSTZ1Instance<"AIPSTZ4", 0x4037c000>;

#endif // _PERIPHERALS_AIPSTZ1_TD
