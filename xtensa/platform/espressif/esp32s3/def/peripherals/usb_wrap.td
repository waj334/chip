#ifndef _PERIPHERALS_USB_WRAP_TD
#define _PERIPHERALS_USB_WRAP_TD

include "base.td"

def USB_WRAPPeripheral : PeripheralType<"USB_WRAP", "USB_WRAP Peripheral"> {
  let accessWidth = 32;
  let registers = [
    Register<"OTG_CONF", 0x0, 32, [
      Field<"SRP_SESSEND_OVERRIDE", 0, 1, ReadWrite, "This bit is used to enable the software over-ride of srp session end signal. 1'b0: the signal is controlled by the chip input. 1'b1: the signal is controlled by the software.">,
      Field<"SRP_SESSEND_VALUE", 1, 1, ReadWrite, "Software over-ride value of srp session end signal.">,
      Field<"PHY_SEL", 2, 1, ReadWrite, "Select internal external PHY. 1'b0: Select internal PHY. 1'b1: Select external PHY.">,
      Field<"DFIFO_FORCE_PD", 3, 1, ReadWrite, "Force the dfifo to go into low power mode. The data in dfifo will not lost.">,
      Field<"DBNCE_FLTR_BYPASS", 4, 1, ReadWrite, "Bypass Debounce filters for avalid,bvalid,vbusvalid,session end, id signals">,
      Field<"EXCHG_PINS_OVERRIDE", 5, 1, ReadWrite, "Enable software controlle USB D+ D- exchange">,
      Field<"EXCHG_PINS", 6, 1, ReadWrite, "USB D+ D- exchange. 1'b0: don't change. 1'b1: exchange D+ D-">,
      Field<"VREFH", 7, 2, ReadWrite, "Control single-end input high threshold,1.76V to 2V, step 80mV">,
      Field<"VREFL", 9, 2, ReadWrite, "Control single-end input low threshold,0.8V to 1.04V, step 80mV">,
      Field<"VREF_OVERRIDE", 11, 1, ReadWrite, "Enable software controlle input threshold">,
      Field<"PAD_PULL_OVERRIDE", 12, 1, ReadWrite, "Enable software controlle USB D+ D- pullup pulldown">,
      Field<"DP_PULLUP", 13, 1, ReadWrite, "Controlle USB D+ pullup">,
      Field<"DP_PULLDOWN", 14, 1, ReadWrite, "Controlle USB D+ pulldown">,
      Field<"DM_PULLUP", 15, 1, ReadWrite, "Controlle USB D+ pullup">,
      Field<"DM_PULLDOWN", 16, 1, ReadWrite, "Controlle USB D+ pulldown">,
      Field<"PULLUP_VALUE", 17, 1, ReadWrite, "Controlle pullup value. 1'b0: typical value is 2.4K. 1'b1: typical value is 1.2K.">,
      Field<"USB_PAD_ENABLE", 18, 1, ReadWrite, "Enable USB pad function">,
      Field<"AHB_CLK_FORCE_ON", 19, 1, ReadWrite, "Force ahb clock always on">,
      Field<"PHY_CLK_FORCE_ON", 20, 1, ReadWrite, "Force phy clock always on">,
      Field<"PHY_TX_EDGE_SEL", 21, 1, ReadWrite, "Select phy tx signal output clock edge. 1'b0: negedge. 1'b1: posedge.">,
      Field<"DFIFO_FORCE_PU", 22, 1, ReadWrite, "Disable the dfifo to go into low power mode. The data in dfifo will not lost.">,
      Field<"CLK_EN", 31, 1, ReadWrite, "Disable auto clock gating of CSR registers">,
    ], "USB OTG Wrapper Configure Register">,
    Register<"TEST_CONF", 0x4, 32, [
      Field<"TEST_ENABLE", 0, 1, ReadWrite, "Enable test of the USB pad">,
      Field<"TEST_USB_OE", 1, 1, ReadWrite, "USB pad oen in test">,
      Field<"TEST_TX_DP", 2, 1, ReadWrite, "USB D+ tx value in test">,
      Field<"TEST_TX_DM", 3, 1, ReadWrite, "USB D- tx value in test">,
      Field<"TEST_RX_RCV", 4, 1, Read, "USB differential rx value in test">,
      Field<"TEST_RX_DP", 5, 1, Read, "USB D+ rx value in test">,
      Field<"TEST_RX_DM", 6, 1, Read, "USB D- rx value in test">,
    ], "USB Internal PHY Testing Register">,
    Register<"DATE", 0x3fc, 32, [
      Field<"USB_WRAP_DATE", 0, 32, ReadWrite, "Date register">,
    ], "Version Control Register">,
  ];
}

class USB_WRAPInstance<string Name, int Base> : PeripheralInstance<Name, Base, USB_WRAPPeripheral>;
def USB_WRAP : USB_WRAPInstance<"USB_WRAP", 0x60039000>;

#endif // _PERIPHERALS_USB_WRAP_TD
