#ifndef _PERIPHERALS_FLEXRAM_TD
#define _PERIPHERALS_FLEXRAM_TD

include "base.td"

def FLEXRAMPeripheral : PeripheralType<"FLEXRAM", "FLEXRAM"> {
  let accessWidth = 32;
  let registers = [
    Register<"TCM_CTRL", 0x0, 32, [
      Field<"TCM_WWAIT_EN", 0, 1, ReadWrite, "TCM Write Wait Mode Enable", [
        Enum<"TCM_WWAIT_EN_0", 0, "TCM write fast mode: Write RAM accesses are expected to be finished in 1-cycle.">,
        Enum<"TCM_WWAIT_EN_1", 1, "TCM write wait mode: Write RAM accesses are expected to be finished in 2-cycles.">,
      ]>,
      Field<"TCM_RWAIT_EN", 1, 1, ReadWrite, "TCM Read Wait Mode Enable", [
        Enum<"TCM_RWAIT_EN_0", 0, "TCM read fast mode: Read RAM accesses are expected to be finished in 1-cycle.">,
        Enum<"TCM_RWAIT_EN_1", 1, "TCM read wait mode: Read RAM accesses are expected to be finished in 2-cycles.">,
      ]>,
      Field<"FORCE_CLK_ON", 2, 1, ReadWrite, "Force RAM Clock Always On">,
    ], "TCM CRTL Register">,
    Register<"INT_STATUS", 0x10, 32, [
      Field<"ITCM_ERR_STATUS", 3, 1, ReadWriteOneToClear, "ITCM Access Error Status", [
        Enum<"ITCM_ERR_STATUS_0", 0, "ITCM access error does not happen">,
        Enum<"ITCM_ERR_STATUS_1", 1, "ITCM access error happens.">,
      ]>,
      Field<"DTCM_ERR_STATUS", 4, 1, ReadWriteOneToClear, "DTCM Access Error Status", [
        Enum<"DTCM_ERR_STATUS_0", 0, "DTCM access error does not happen">,
        Enum<"DTCM_ERR_STATUS_1", 1, "DTCM access error happens.">,
      ]>,
      Field<"OCRAM_ERR_STATUS", 5, 1, ReadWriteOneToClear, "OCRAM Access Error Status", [
        Enum<"OCRAM_ERR_STATUS_0", 0, "OCRAM access error does not happen">,
        Enum<"OCRAM_ERR_STATUS_1", 1, "OCRAM access error happens.">,
      ]>,
    ], "Interrupt Status Register">,
    Register<"INT_STAT_EN", 0x14, 32, [
      Field<"ITCM_ERR_STAT_EN", 3, 1, ReadWrite, "ITCM Access Error Status Enable", [
        Enum<"ITCM_ERR_STAT_EN_0", 0, "Masked">,
        Enum<"ITCM_ERR_STAT_EN_1", 1, "Enabled">,
      ]>,
      Field<"DTCM_ERR_STAT_EN", 4, 1, ReadWrite, "DTCM Access Error Status Enable", [
        Enum<"DTCM_ERR_STAT_EN_0", 0, "Masked">,
        Enum<"DTCM_ERR_STAT_EN_1", 1, "Enabled">,
      ]>,
      Field<"OCRAM_ERR_STAT_EN", 5, 1, ReadWrite, "OCRAM Access Error Status Enable", [
        Enum<"OCRAM_ERR_STAT_EN_0", 0, "Masked">,
        Enum<"OCRAM_ERR_STAT_EN_1", 1, "Enabled">,
      ]>,
    ], "Interrupt Status Enable Register">,
    Register<"INT_SIG_EN", 0x18, 32, [
      Field<"ITCM_ERR_SIG_EN", 3, 1, ReadWrite, "ITCM Access Error Interrupt Enable", [
        Enum<"ITCM_ERR_SIG_EN_0", 0, "Masked">,
        Enum<"ITCM_ERR_SIG_EN_1", 1, "Enabled">,
      ]>,
      Field<"DTCM_ERR_SIG_EN", 4, 1, ReadWrite, "DTCM Access Error Interrupt Enable", [
        Enum<"DTCM_ERR_SIG_EN_0", 0, "Masked">,
        Enum<"DTCM_ERR_SIG_EN_1", 1, "Enabled">,
      ]>,
      Field<"OCRAM_ERR_SIG_EN", 5, 1, ReadWrite, "OCRAM Access Error Interrupt Enable", [
        Enum<"OCRAM_ERR_SIG_EN_0", 0, "Masked">,
        Enum<"OCRAM_ERR_SIG_EN_1", 1, "Enabled">,
      ]>,
    ], "Interrupt Enable Register">,
  ];
}

class FLEXRAMInstance<string Name, int Base> : PeripheralInstance<Name, Base, FLEXRAMPeripheral>;
def FLEXRAM : FLEXRAMInstance<"FLEXRAM", 0x400b0000>;

#endif // _PERIPHERALS_FLEXRAM_TD
