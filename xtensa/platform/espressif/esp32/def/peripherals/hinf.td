#ifndef _PERIPHERALS_HINF_TD
#define _PERIPHERALS_HINF_TD

include "base.td"

def HINFPeripheral : PeripheralType<"HINF", "HINF Peripheral"> {
  let accessWidth = 32;
  let registers = [
    Register<"CFG_DATA0", 0x0, 32, [
      Field<"USER_ID_FN1", 0, 16, ReadWrite>,
      Field<"DEVICE_ID_FN1", 16, 16, ReadWrite>,
    ], "">,
    Register<"CFG_DATA1", 0x4, 32, [
      Field<"SDIO_ENABLE", 0, 1, ReadWrite>,
      Field<"SDIO_IOREADY1", 1, 1, ReadWrite>,
      Field<"HIGHSPEED_ENABLE", 2, 1, ReadWrite>,
      Field<"HIGHSPEED_MODE", 3, 1, Read>,
      Field<"SDIO_CD_ENABLE", 4, 1, ReadWrite>,
      Field<"SDIO_IOREADY2", 5, 1, ReadWrite>,
      Field<"SDIO_INT_MASK", 6, 1, ReadWrite>,
      Field<"IOENABLE2", 7, 1, Read>,
      Field<"CD_DISABLE", 8, 1, Read>,
      Field<"FUNC1_EPS", 9, 1, Read>,
      Field<"EMP", 10, 1, Read>,
      Field<"IOENABLE1", 11, 1, Read>,
      Field<"SDIO20_CONF0", 12, 4, ReadWrite>,
      Field<"SDIO_VER", 16, 12, ReadWrite>,
      Field<"FUNC2_EPS", 28, 1, Read>,
      Field<"SDIO20_CONF1", 29, 3, ReadWrite>,
    ], "">,
    Register<"CFG_DATA7", 0x1c, 32, [
      Field<"PIN_STATE", 0, 8, ReadWrite>,
      Field<"CHIP_STATE", 8, 8, ReadWrite>,
      Field<"SDIO_RST", 16, 1, ReadWrite>,
      Field<"SDIO_IOREADY0", 17, 1, ReadWrite>,
    ], "">,
    Register<"CIS_CONF0", 0x20, 32, [
      Field<"CIS_CONF_W0", 0, 32, ReadWrite>,
    ], "">,
    Register<"CIS_CONF1", 0x24, 32, [
      Field<"CIS_CONF_W1", 0, 32, ReadWrite>,
    ], "">,
    Register<"CIS_CONF2", 0x28, 32, [
      Field<"CIS_CONF_W2", 0, 32, ReadWrite>,
    ], "">,
    Register<"CIS_CONF3", 0x2c, 32, [
      Field<"CIS_CONF_W3", 0, 32, ReadWrite>,
    ], "">,
    Register<"CIS_CONF4", 0x30, 32, [
      Field<"CIS_CONF_W4", 0, 32, ReadWrite>,
    ], "">,
    Register<"CIS_CONF5", 0x34, 32, [
      Field<"CIS_CONF_W5", 0, 32, ReadWrite>,
    ], "">,
    Register<"CIS_CONF6", 0x38, 32, [
      Field<"CIS_CONF_W6", 0, 32, ReadWrite>,
    ], "">,
    Register<"CIS_CONF7", 0x3c, 32, [
      Field<"CIS_CONF_W7", 0, 32, ReadWrite>,
    ], "">,
    Register<"CFG_DATA16", 0x40, 32, [
      Field<"USER_ID_FN2", 0, 16, ReadWrite>,
      Field<"DEVICE_ID_FN2", 16, 16, ReadWrite>,
    ], "">,
    Register<"DATE", 0xfc, 32, [
      Field<"SDIO_DATE", 0, 32, ReadWrite>,
    ], "">,
  ];
}

class HINFInstance<string Name, int Base> : PeripheralInstance<Name, Base, HINFPeripheral>;
def HINF : HINFInstance<"HINF", 0x3ff4b000>;

#endif // _PERIPHERALS_HINF_TD
