#ifndef _PERIPHERALS_IOMUXC_SNVS_GPR_TD
#define _PERIPHERALS_IOMUXC_SNVS_GPR_TD

include "base.td"

def IOMUXC_SNVS_GPRPeripheral : PeripheralType<"IOMUXC_SNVS_GPR", "IOMUXC"> {
  let accessWidth = 32;
  let registers = [
    Register<"GPR0", 0x0, 32, [
    ], "GPR0 General Purpose Register">,
    Register<"GPR1", 0x4, 32, [
    ], "GPR1 General Purpose Register">,
    Register<"GPR2", 0x8, 32, [
    ], "GPR2 General Purpose Register">,
    Register<"GPR3", 0xc, 32, [
      Field<"LPSR_MODE_ENABLE", 0, 1, ReadWrite, "Set to enable LPSR mode.">,
      Field<"DCDC_STATUS_CAPT_CLR", 1, 1, ReadWrite, "DCDC captured status clear">,
      Field<"POR_PULL_TYPE", 2, 2, ReadWrite, "POR_B pad control">,
      Field<"DCDC_IN_LOW_VOL", 16, 1, Read, "DCDC_IN low voltage detect.">,
      Field<"DCDC_OVER_CUR", 17, 1, Read, "DCDC output over current alert">,
      Field<"DCDC_OVER_VOL", 18, 1, Read, "DCDC output over voltage alert">,
      Field<"DCDC_STS_DC_OK", 19, 1, Read, "DCDC status OK">,
    ], "GPR3 General Purpose Register">,
  ];
}

class IOMUXC_SNVS_GPRInstance<string Name, int Base> : PeripheralInstance<Name, Base, IOMUXC_SNVS_GPRPeripheral>;
def IOMUXC_SNVS_GPR : IOMUXC_SNVS_GPRInstance<"IOMUXC_SNVS_GPR", 0x400a4000>;

#endif // _PERIPHERALS_IOMUXC_SNVS_GPR_TD
