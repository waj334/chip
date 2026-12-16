#ifndef _PERIPHERALS_USBNC1_TD
#define _PERIPHERALS_USBNC1_TD

include "base.td"

def USBNC1Peripheral : PeripheralType<"USBNC1", "USB"> {
  let accessWidth = 32;
  let registers = [
    Register<"USB_OTG1_CTRL", 0x800, 32, [
      Field<"OVER_CUR_DIS", 7, 1, ReadWrite, "Disable OTG1 Overcurrent Detection", [
        Enum<"OVER_CUR_DIS_0", 0, "Enables overcurrent detection">,
        Enum<"OVER_CUR_DIS_1", 1, "Disables overcurrent detection">,
      ]>,
      Field<"OVER_CUR_POL", 8, 1, ReadWrite, "OTG1 Polarity of Overcurrent The polarity of OTG1 port overcurrent event", [
        Enum<"OVER_CUR_POL_0", 0, "High active (high on this signal represents an overcurrent condition)">,
        Enum<"OVER_CUR_POL_1", 1, "Low active (low on this signal represents an overcurrent condition)">,
      ]>,
      Field<"PWR_POL", 9, 1, ReadWrite, "OTG1 Power Polarity This bit should be set according to PMIC Power Pin polarity.", [
        Enum<"PWR_POL_0", 0, "PMIC Power Pin is Low active.">,
        Enum<"PWR_POL_1", 1, "PMIC Power Pin is High active.">,
      ]>,
      Field<"WIE", 10, 1, ReadWrite, "OTG1 Wake-up Interrupt Enable This bit enables or disables the OTG1 wake-up interrupt", [
        Enum<"WIE_0", 0, "Interrupt Disabled">,
        Enum<"WIE_1", 1, "Interrupt Enabled">,
      ]>,
      Field<"WKUP_SW_EN", 14, 1, ReadWrite, "OTG1 Software Wake-up Enable", [
        Enum<"WKUP_SW_EN_0", 0, "Disable">,
        Enum<"WKUP_SW_EN_1", 1, "Enable">,
      ]>,
      Field<"WKUP_SW", 15, 1, ReadWrite, "OTG1 Software Wake-up", [
        Enum<"WKUP_SW_0", 0, "Inactive">,
        Enum<"WKUP_SW_1", 1, "Force wake-up">,
      ]>,
      Field<"WKUP_ID_EN", 16, 1, ReadWrite, "OTG1 Wake-up on ID change enable", [
        Enum<"WKUP_ID_EN_0", 0, "Disable">,
        Enum<"WKUP_ID_EN_1", 1, "Enable">,
      ]>,
      Field<"WKUP_VBUS_EN", 17, 1, ReadWrite, "OTG1 wake-up on VBUS change enable", [
        Enum<"WKUP_VBUS_EN_0", 0, "Disable">,
        Enum<"WKUP_VBUS_EN_1", 1, "Enable">,
      ]>,
      Field<"WKUP_DPDM_EN", 29, 1, ReadWrite, "Wake-up on DPDM change enable", [
        Enum<"WKUP_DPDM_EN_0", 0, "DPDM changes wake-up to be disabled only when VBUS is 0.">,
        Enum<"WKUP_DPDM_EN_1", 1, "(Default) DPDM changes wake-up to be enabled, it is for device only.">,
      ]>,
      Field<"WIR", 31, 1, Read, "OTG1 Wake-up Interrupt Request This bit indicates that a wake-up interrupt request is received on the OTG1 port", [
        Enum<"WIR_0", 0, "No wake-up interrupt request received">,
        Enum<"WIR_1", 1, "Wake-up Interrupt Request received">,
      ]>,
    ], "USB OTG1 Control Register">,
    Register<"USB_OTG1_PHY_CTRL_0", 0x818, 32, [
      Field<"UTMI_CLK_VLD", 31, 1, ReadWrite, "Indicating whether OTG1 UTMI PHY clock is valid", [
        Enum<"UTMI_CLK_VLD_0", 0, "Invalid">,
        Enum<"UTMI_CLK_VLD_1", 1, "Valid">,
      ]>,
    ], "OTG1 UTMI PHY Control 0 Register">,
  ];
}

class USBNC1Instance<string Name, int Base> : PeripheralInstance<Name, Base, USBNC1Peripheral>;
def USBNC1 : USBNC1Instance<"USBNC1", 0x402e0000>;
def USBNC2 : USBNC1Instance<"USBNC2", 0x402e0004>;

#endif // _PERIPHERALS_USBNC1_TD
