#ifndef _PERIPHERALS_EMAC_EXT_TD
#define _PERIPHERALS_EMAC_EXT_TD

include "base.td"

def EMAC_EXTPeripheral : PeripheralType<"EMAC_EXT", "Ethernet Clock, PHY type, and SRAM configuration registers"> {
  let accessWidth = 32;
  let registers = [
    Register<"EX_CLKOUT_CONF", 0x0, 32, [
      Field<"DIV_NUM", 0, 4, ReadWrite>,
      Field<"H_DIV_NUM", 4, 4, ReadWrite>,
      Field<"DLY_NUM", 8, 2, ReadWrite>,
    ], "RMII clock divider setting">,
    Register<"EX_OSCCLK_CONF", 0x4, 32, [
      Field<"DIV_NUM_10M", 0, 6, ReadWrite>,
      Field<"H_DIV_NUM_10M", 6, 6, ReadWrite>,
      Field<"DIV_NUM_100M", 12, 6, ReadWrite>,
      Field<"H_DIV_NUM_100M", 18, 6, ReadWrite>,
      Field<"CLK_SEL", 24, 1, ReadWrite>,
    ], "RMII clock half and whole divider settings">,
    Register<"EX_CLK_CTRL", 0x8, 32, [
      Field<"EXT_EN", 0, 1, ReadWrite>,
      Field<"INT_EN", 1, 1, ReadWrite>,
      Field<"RX_125_CLK_EN", 2, 1, ReadWrite>,
      Field<"MII_CLK_TX_EN", 3, 1, ReadWrite>,
      Field<"MII_CLK_RX_EN", 4, 1, ReadWrite>,
      Field<"CLK_EN", 5, 1, ReadWrite>,
    ], "Clock enable and external/internal clock selection">,
    Register<"EX_PHYINF_CONF", 0xc, 32, [
      Field<"INT_REVMII_RX_CLK_SEL", 0, 1, ReadWrite>,
      Field<"EXT_REVMII_RX_CLK_SEL", 1, 1, ReadWrite>,
      Field<"SBD_FLOWCTRL", 2, 1, ReadWrite>,
      Field<"CORE_PHY_ADDR", 3, 5, ReadWrite>,
      Field<"REVMII_PHY_ADDR", 8, 5, ReadWrite>,
      Field<"PHY_INTF_SEL", 13, 3, ReadWrite>,
      Field<"SS_MODE", 16, 1, ReadWrite>,
      Field<"SBD_CLK_GATING_EN", 17, 1, ReadWrite>,
      Field<"PMT_CTRL_EN", 18, 1, ReadWrite>,
      Field<"SCR_SMI_DLY_RX_SYNC", 19, 1, ReadWrite>,
      Field<"TX_ERR_OUT_EN", 20, 1, ReadWrite>,
    ], "Selection of MII/RMII phy">,
    Register<"PD_SEL", 0x10, 32, [
      Field<"RAM_PD_EN", 0, 2, ReadWrite>,
    ], "Ethernet RAM power-down enable">,
    Register<"EX_DATE", 0xfc, 32, [], "">,
  ];
}

class EMAC_EXTInstance<string Name, int Base> : PeripheralInstance<Name, Base, EMAC_EXTPeripheral>;
def EMAC_EXT : EMAC_EXTInstance<"EMAC_EXT", 0x3ff69800>;

#endif // _PERIPHERALS_EMAC_EXT_TD
