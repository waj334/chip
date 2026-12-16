#ifndef _PERIPHERALS_USB_ANALOG_TD
#define _PERIPHERALS_USB_ANALOG_TD

include "base.td"

def USB_ANALOGPeripheral : PeripheralType<"USB_ANALOG", "USB Analog"> {
  let accessWidth = 32;
  let registers = [
    Register<"USB1_VBUS_DETECT", 0x1a0, 32, [
      Field<"VBUSVALID_THRESH", 0, 3, ReadWrite, "Set the threshold for the VBUSVALID comparator", [
        Enum<"4V0", 0, "4.0V">,
        Enum<"4V1", 1, "4.1V">,
        Enum<"4V2", 2, "4.2V">,
        Enum<"4V3", 3, "4.3V">,
        Enum<"4V4", 4, "4.4V (default)">,
        Enum<"4V5", 5, "4.5V">,
        Enum<"4V6", 6, "4.6V">,
        Enum<"4V7", 7, "4.7V">,
      ]>,
      Field<"VBUSVALID_PWRUP_CMPS", 20, 1, ReadWrite, "Powers up comparators for vbus_valid detector.">,
      Field<"DISCHARGE_VBUS", 26, 1, ReadWrite, "USB OTG discharge VBUS.">,
      Field<"CHARGE_VBUS", 27, 1, ReadWrite, "USB OTG charge VBUS.">,
    ], "USB VBUS Detect Register">,
    Register<"USB1_VBUS_DETECT_SET", 0x1a4, 32, [
      Field<"VBUSVALID_THRESH", 0, 3, ReadWrite, "Set the threshold for the VBUSVALID comparator", [
        Enum<"4V0", 0, "4.0V">,
        Enum<"4V1", 1, "4.1V">,
        Enum<"4V2", 2, "4.2V">,
        Enum<"4V3", 3, "4.3V">,
        Enum<"4V4", 4, "4.4V (default)">,
        Enum<"4V5", 5, "4.5V">,
        Enum<"4V6", 6, "4.6V">,
        Enum<"4V7", 7, "4.7V">,
      ]>,
      Field<"VBUSVALID_PWRUP_CMPS", 20, 1, ReadWrite, "Powers up comparators for vbus_valid detector.">,
      Field<"DISCHARGE_VBUS", 26, 1, ReadWrite, "USB OTG discharge VBUS.">,
      Field<"CHARGE_VBUS", 27, 1, ReadWrite, "USB OTG charge VBUS.">,
    ], "USB VBUS Detect Register">,
    Register<"USB1_VBUS_DETECT_CLR", 0x1a8, 32, [
      Field<"VBUSVALID_THRESH", 0, 3, ReadWrite, "Set the threshold for the VBUSVALID comparator", [
        Enum<"4V0", 0, "4.0V">,
        Enum<"4V1", 1, "4.1V">,
        Enum<"4V2", 2, "4.2V">,
        Enum<"4V3", 3, "4.3V">,
        Enum<"4V4", 4, "4.4V (default)">,
        Enum<"4V5", 5, "4.5V">,
        Enum<"4V6", 6, "4.6V">,
        Enum<"4V7", 7, "4.7V">,
      ]>,
      Field<"VBUSVALID_PWRUP_CMPS", 20, 1, ReadWrite, "Powers up comparators for vbus_valid detector.">,
      Field<"DISCHARGE_VBUS", 26, 1, ReadWrite, "USB OTG discharge VBUS.">,
      Field<"CHARGE_VBUS", 27, 1, ReadWrite, "USB OTG charge VBUS.">,
    ], "USB VBUS Detect Register">,
    Register<"USB1_VBUS_DETECT_TOG", 0x1ac, 32, [
      Field<"VBUSVALID_THRESH", 0, 3, ReadWrite, "Set the threshold for the VBUSVALID comparator", [
        Enum<"4V0", 0, "4.0V">,
        Enum<"4V1", 1, "4.1V">,
        Enum<"4V2", 2, "4.2V">,
        Enum<"4V3", 3, "4.3V">,
        Enum<"4V4", 4, "4.4V (default)">,
        Enum<"4V5", 5, "4.5V">,
        Enum<"4V6", 6, "4.6V">,
        Enum<"4V7", 7, "4.7V">,
      ]>,
      Field<"VBUSVALID_PWRUP_CMPS", 20, 1, ReadWrite, "Powers up comparators for vbus_valid detector.">,
      Field<"DISCHARGE_VBUS", 26, 1, ReadWrite, "USB OTG discharge VBUS.">,
      Field<"CHARGE_VBUS", 27, 1, ReadWrite, "USB OTG charge VBUS.">,
    ], "USB VBUS Detect Register">,
    Register<"USB1_CHRG_DETECT", 0x1b0, 32, [
      Field<"CHK_CONTACT", 18, 1, ReadWrite, "Check the contact of USB plug", [
        Enum<"NO_CHECK", 0, "Do not check the contact of USB plug.">,
        Enum<"CHECK", 1, "Check whether the USB plug has been in contact with each other">,
      ]>,
      Field<"CHK_CHRG_B", 19, 1, ReadWrite, "Check the charger connection", [
        Enum<"CHECK", 0, "Check whether a charger (either a dedicated charger or a host charger) is connected to USB port.">,
        Enum<"NO_CHECK", 1, "Do not check whether a charger is connected to the USB port.">,
      ]>,
      Field<"EN_B", 20, 1, ReadWrite, "Control the charger detector.", [
        Enum<"ENABLE", 0, "Enable the charger detector.">,
        Enum<"DISABLE", 1, "Disable the charger detector.">,
      ]>,
    ], "USB Charger Detect Register">,
    Register<"USB1_CHRG_DETECT_SET", 0x1b4, 32, [
      Field<"CHK_CONTACT", 18, 1, ReadWrite, "Check the contact of USB plug", [
        Enum<"NO_CHECK", 0, "Do not check the contact of USB plug.">,
        Enum<"CHECK", 1, "Check whether the USB plug has been in contact with each other">,
      ]>,
      Field<"CHK_CHRG_B", 19, 1, ReadWrite, "Check the charger connection", [
        Enum<"CHECK", 0, "Check whether a charger (either a dedicated charger or a host charger) is connected to USB port.">,
        Enum<"NO_CHECK", 1, "Do not check whether a charger is connected to the USB port.">,
      ]>,
      Field<"EN_B", 20, 1, ReadWrite, "Control the charger detector.", [
        Enum<"ENABLE", 0, "Enable the charger detector.">,
        Enum<"DISABLE", 1, "Disable the charger detector.">,
      ]>,
    ], "USB Charger Detect Register">,
    Register<"USB1_CHRG_DETECT_CLR", 0x1b8, 32, [
      Field<"CHK_CONTACT", 18, 1, ReadWrite, "Check the contact of USB plug", [
        Enum<"NO_CHECK", 0, "Do not check the contact of USB plug.">,
        Enum<"CHECK", 1, "Check whether the USB plug has been in contact with each other">,
      ]>,
      Field<"CHK_CHRG_B", 19, 1, ReadWrite, "Check the charger connection", [
        Enum<"CHECK", 0, "Check whether a charger (either a dedicated charger or a host charger) is connected to USB port.">,
        Enum<"NO_CHECK", 1, "Do not check whether a charger is connected to the USB port.">,
      ]>,
      Field<"EN_B", 20, 1, ReadWrite, "Control the charger detector.", [
        Enum<"ENABLE", 0, "Enable the charger detector.">,
        Enum<"DISABLE", 1, "Disable the charger detector.">,
      ]>,
    ], "USB Charger Detect Register">,
    Register<"USB1_CHRG_DETECT_TOG", 0x1bc, 32, [
      Field<"CHK_CONTACT", 18, 1, ReadWrite, "Check the contact of USB plug", [
        Enum<"NO_CHECK", 0, "Do not check the contact of USB plug.">,
        Enum<"CHECK", 1, "Check whether the USB plug has been in contact with each other">,
      ]>,
      Field<"CHK_CHRG_B", 19, 1, ReadWrite, "Check the charger connection", [
        Enum<"CHECK", 0, "Check whether a charger (either a dedicated charger or a host charger) is connected to USB port.">,
        Enum<"NO_CHECK", 1, "Do not check whether a charger is connected to the USB port.">,
      ]>,
      Field<"EN_B", 20, 1, ReadWrite, "Control the charger detector.", [
        Enum<"ENABLE", 0, "Enable the charger detector.">,
        Enum<"DISABLE", 1, "Disable the charger detector.">,
      ]>,
    ], "USB Charger Detect Register">,
    Register<"USB1_VBUS_DETECT_STAT", 0x1c0, 32, [
      Field<"SESSEND", 0, 1, Read, "Session End for USB OTG">,
      Field<"BVALID", 1, 1, Read, "Indicates VBus is valid for a B-peripheral">,
      Field<"AVALID", 2, 1, Read, "Indicates VBus is valid for a A-peripheral">,
      Field<"VBUS_VALID", 3, 1, Read, "VBus valid for USB OTG">,
    ], "USB VBUS Detect Status Register">,
    Register<"USB1_CHRG_DETECT_STAT", 0x1d0, 32, [
      Field<"PLUG_CONTACT", 0, 1, Read, "State of the USB plug contact detector.", [
        Enum<"NO_CONTACT", 0, "The USB plug has not made contact.">,
        Enum<"GOOD_CONTACT", 1, "The USB plug has made good contact.">,
      ]>,
      Field<"CHRG_DETECTED", 1, 1, Read, "State of charger detection. This bit is a read only version of the state of the analog signal.", [
        Enum<"CHARGER_NOT_PRESENT", 0, "The USB port is not connected to a charger.">,
        Enum<"CHARGER_PRESENT", 1, "A charger (either a dedicated charger or a host charger) is connected to the USB port.">,
      ]>,
      Field<"DM_STATE", 2, 1, Read, "DM line state output of the charger detector.">,
      Field<"DP_STATE", 3, 1, Read, "DP line state output of the charger detector.">,
    ], "USB Charger Detect Status Register">,
    Register<"USB1_LOOPBACK", 0x1e0, 32, [
      Field<"UTMI_TESTSTART", 0, 1, ReadWrite, "Setting this bit can enable 1">,
    ], "USB Loopback Test Register">,
    Register<"USB1_LOOPBACK_SET", 0x1e4, 32, [
      Field<"UTMI_TESTSTART", 0, 1, ReadWrite, "Setting this bit can enable 1">,
    ], "USB Loopback Test Register">,
    Register<"USB1_LOOPBACK_CLR", 0x1e8, 32, [
      Field<"UTMI_TESTSTART", 0, 1, ReadWrite, "Setting this bit can enable 1">,
    ], "USB Loopback Test Register">,
    Register<"USB1_LOOPBACK_TOG", 0x1ec, 32, [
      Field<"UTMI_TESTSTART", 0, 1, ReadWrite, "Setting this bit can enable 1">,
    ], "USB Loopback Test Register">,
    Register<"USB1_MISC", 0x1f0, 32, [
      Field<"HS_USE_EXTERNAL_R", 0, 1, ReadWrite, "Use external resistor to generate the current bias for the high speed transmitter">,
      Field<"EN_DEGLITCH", 1, 1, ReadWrite, "Enable the deglitching circuit of the USB PLL output.">,
      Field<"EN_CLK_UTMI", 30, 1, ReadWrite, "Enables the clk to the UTMI block.">,
    ], "USB Misc Register">,
    Register<"USB1_MISC_SET", 0x1f4, 32, [
      Field<"HS_USE_EXTERNAL_R", 0, 1, ReadWrite, "Use external resistor to generate the current bias for the high speed transmitter">,
      Field<"EN_DEGLITCH", 1, 1, ReadWrite, "Enable the deglitching circuit of the USB PLL output.">,
      Field<"EN_CLK_UTMI", 30, 1, ReadWrite, "Enables the clk to the UTMI block.">,
    ], "USB Misc Register">,
    Register<"USB1_MISC_CLR", 0x1f8, 32, [
      Field<"HS_USE_EXTERNAL_R", 0, 1, ReadWrite, "Use external resistor to generate the current bias for the high speed transmitter">,
      Field<"EN_DEGLITCH", 1, 1, ReadWrite, "Enable the deglitching circuit of the USB PLL output.">,
      Field<"EN_CLK_UTMI", 30, 1, ReadWrite, "Enables the clk to the UTMI block.">,
    ], "USB Misc Register">,
    Register<"USB1_MISC_TOG", 0x1fc, 32, [
      Field<"HS_USE_EXTERNAL_R", 0, 1, ReadWrite, "Use external resistor to generate the current bias for the high speed transmitter">,
      Field<"EN_DEGLITCH", 1, 1, ReadWrite, "Enable the deglitching circuit of the USB PLL output.">,
      Field<"EN_CLK_UTMI", 30, 1, ReadWrite, "Enables the clk to the UTMI block.">,
    ], "USB Misc Register">,
    Register<"USB2_VBUS_DETECT", 0x200, 32, [
      Field<"VBUSVALID_THRESH", 0, 3, ReadWrite, "Set the threshold for the VBUSVALID comparator", [
        Enum<"4V0", 0, "4.0V">,
        Enum<"4V1", 1, "4.1V">,
        Enum<"4V2", 2, "4.2V">,
        Enum<"4V3", 3, "4.3V">,
        Enum<"4V4", 4, "4.4V (default)">,
        Enum<"4V5", 5, "4.5V">,
        Enum<"4V6", 6, "4.6V">,
        Enum<"4V7", 7, "4.7V">,
      ]>,
      Field<"VBUSVALID_PWRUP_CMPS", 20, 1, ReadWrite, "Powers up comparators for vbus_valid detector.">,
      Field<"DISCHARGE_VBUS", 26, 1, ReadWrite, "USB OTG discharge VBUS.">,
      Field<"CHARGE_VBUS", 27, 1, ReadWrite, "USB OTG charge VBUS.">,
    ], "USB VBUS Detect Register">,
    Register<"USB2_VBUS_DETECT_SET", 0x204, 32, [
      Field<"VBUSVALID_THRESH", 0, 3, ReadWrite, "Set the threshold for the VBUSVALID comparator", [
        Enum<"4V0", 0, "4.0V">,
        Enum<"4V1", 1, "4.1V">,
        Enum<"4V2", 2, "4.2V">,
        Enum<"4V3", 3, "4.3V">,
        Enum<"4V4", 4, "4.4V (default)">,
        Enum<"4V5", 5, "4.5V">,
        Enum<"4V6", 6, "4.6V">,
        Enum<"4V7", 7, "4.7V">,
      ]>,
      Field<"VBUSVALID_PWRUP_CMPS", 20, 1, ReadWrite, "Powers up comparators for vbus_valid detector.">,
      Field<"DISCHARGE_VBUS", 26, 1, ReadWrite, "USB OTG discharge VBUS.">,
      Field<"CHARGE_VBUS", 27, 1, ReadWrite, "USB OTG charge VBUS.">,
    ], "USB VBUS Detect Register">,
    Register<"USB2_VBUS_DETECT_CLR", 0x208, 32, [
      Field<"VBUSVALID_THRESH", 0, 3, ReadWrite, "Set the threshold for the VBUSVALID comparator", [
        Enum<"4V0", 0, "4.0V">,
        Enum<"4V1", 1, "4.1V">,
        Enum<"4V2", 2, "4.2V">,
        Enum<"4V3", 3, "4.3V">,
        Enum<"4V4", 4, "4.4V (default)">,
        Enum<"4V5", 5, "4.5V">,
        Enum<"4V6", 6, "4.6V">,
        Enum<"4V7", 7, "4.7V">,
      ]>,
      Field<"VBUSVALID_PWRUP_CMPS", 20, 1, ReadWrite, "Powers up comparators for vbus_valid detector.">,
      Field<"DISCHARGE_VBUS", 26, 1, ReadWrite, "USB OTG discharge VBUS.">,
      Field<"CHARGE_VBUS", 27, 1, ReadWrite, "USB OTG charge VBUS.">,
    ], "USB VBUS Detect Register">,
    Register<"USB2_VBUS_DETECT_TOG", 0x20c, 32, [
      Field<"VBUSVALID_THRESH", 0, 3, ReadWrite, "Set the threshold for the VBUSVALID comparator", [
        Enum<"4V0", 0, "4.0V">,
        Enum<"4V1", 1, "4.1V">,
        Enum<"4V2", 2, "4.2V">,
        Enum<"4V3", 3, "4.3V">,
        Enum<"4V4", 4, "4.4V (default)">,
        Enum<"4V5", 5, "4.5V">,
        Enum<"4V6", 6, "4.6V">,
        Enum<"4V7", 7, "4.7V">,
      ]>,
      Field<"VBUSVALID_PWRUP_CMPS", 20, 1, ReadWrite, "Powers up comparators for vbus_valid detector.">,
      Field<"DISCHARGE_VBUS", 26, 1, ReadWrite, "USB OTG discharge VBUS.">,
      Field<"CHARGE_VBUS", 27, 1, ReadWrite, "USB OTG charge VBUS.">,
    ], "USB VBUS Detect Register">,
    Register<"USB2_CHRG_DETECT", 0x210, 32, [
      Field<"CHK_CONTACT", 18, 1, ReadWrite, "Check the contact of USB plug", [
        Enum<"NO_CHECK", 0, "Do not check the contact of USB plug.">,
        Enum<"CHECK", 1, "Check whether the USB plug has been in contact with each other">,
      ]>,
      Field<"CHK_CHRG_B", 19, 1, ReadWrite, "Check the charger connection", [
        Enum<"CHECK", 0, "Check whether a charger (either a dedicated charger or a host charger) is connected to USB port.">,
        Enum<"NO_CHECK", 1, "Do not check whether a charger is connected to the USB port.">,
      ]>,
      Field<"EN_B", 20, 1, ReadWrite, "Control the charger detector.", [
        Enum<"ENABLE", 0, "Enable the charger detector.">,
        Enum<"DISABLE", 1, "Disable the charger detector.">,
      ]>,
    ], "USB Charger Detect Register">,
    Register<"USB2_CHRG_DETECT_SET", 0x214, 32, [
      Field<"CHK_CONTACT", 18, 1, ReadWrite, "Check the contact of USB plug", [
        Enum<"NO_CHECK", 0, "Do not check the contact of USB plug.">,
        Enum<"CHECK", 1, "Check whether the USB plug has been in contact with each other">,
      ]>,
      Field<"CHK_CHRG_B", 19, 1, ReadWrite, "Check the charger connection", [
        Enum<"CHECK", 0, "Check whether a charger (either a dedicated charger or a host charger) is connected to USB port.">,
        Enum<"NO_CHECK", 1, "Do not check whether a charger is connected to the USB port.">,
      ]>,
      Field<"EN_B", 20, 1, ReadWrite, "Control the charger detector.", [
        Enum<"ENABLE", 0, "Enable the charger detector.">,
        Enum<"DISABLE", 1, "Disable the charger detector.">,
      ]>,
    ], "USB Charger Detect Register">,
    Register<"USB2_CHRG_DETECT_CLR", 0x218, 32, [
      Field<"CHK_CONTACT", 18, 1, ReadWrite, "Check the contact of USB plug", [
        Enum<"NO_CHECK", 0, "Do not check the contact of USB plug.">,
        Enum<"CHECK", 1, "Check whether the USB plug has been in contact with each other">,
      ]>,
      Field<"CHK_CHRG_B", 19, 1, ReadWrite, "Check the charger connection", [
        Enum<"CHECK", 0, "Check whether a charger (either a dedicated charger or a host charger) is connected to USB port.">,
        Enum<"NO_CHECK", 1, "Do not check whether a charger is connected to the USB port.">,
      ]>,
      Field<"EN_B", 20, 1, ReadWrite, "Control the charger detector.", [
        Enum<"ENABLE", 0, "Enable the charger detector.">,
        Enum<"DISABLE", 1, "Disable the charger detector.">,
      ]>,
    ], "USB Charger Detect Register">,
    Register<"USB2_CHRG_DETECT_TOG", 0x21c, 32, [
      Field<"CHK_CONTACT", 18, 1, ReadWrite, "Check the contact of USB plug", [
        Enum<"NO_CHECK", 0, "Do not check the contact of USB plug.">,
        Enum<"CHECK", 1, "Check whether the USB plug has been in contact with each other">,
      ]>,
      Field<"CHK_CHRG_B", 19, 1, ReadWrite, "Check the charger connection", [
        Enum<"CHECK", 0, "Check whether a charger (either a dedicated charger or a host charger) is connected to USB port.">,
        Enum<"NO_CHECK", 1, "Do not check whether a charger is connected to the USB port.">,
      ]>,
      Field<"EN_B", 20, 1, ReadWrite, "Control the charger detector.", [
        Enum<"ENABLE", 0, "Enable the charger detector.">,
        Enum<"DISABLE", 1, "Disable the charger detector.">,
      ]>,
    ], "USB Charger Detect Register">,
    Register<"USB2_VBUS_DETECT_STAT", 0x220, 32, [
      Field<"SESSEND", 0, 1, Read, "Session End for USB OTG">,
      Field<"BVALID", 1, 1, Read, "Indicates VBus is valid for a B-peripheral">,
      Field<"AVALID", 2, 1, Read, "Indicates VBus is valid for a A-peripheral">,
      Field<"VBUS_VALID", 3, 1, Read, "VBus valid for USB OTG">,
    ], "USB VBUS Detect Status Register">,
    Register<"USB2_CHRG_DETECT_STAT", 0x230, 32, [
      Field<"PLUG_CONTACT", 0, 1, Read, "State of the USB plug contact detector.", [
        Enum<"NO_CONTACT", 0, "The USB plug has not made contact.">,
        Enum<"GOOD_CONTACT", 1, "The USB plug has made good contact.">,
      ]>,
      Field<"CHRG_DETECTED", 1, 1, Read, "State of charger detection. This bit is a read only version of the state of the analog signal.", [
        Enum<"CHARGER_NOT_PRESENT", 0, "The USB port is not connected to a charger.">,
        Enum<"CHARGER_PRESENT", 1, "A charger (either a dedicated charger or a host charger) is connected to the USB port.">,
      ]>,
      Field<"DM_STATE", 2, 1, Read, "DM line state output of the charger detector.">,
      Field<"DP_STATE", 3, 1, Read, "DP line state output of the charger detector.">,
    ], "USB Charger Detect Status Register">,
    Register<"USB2_LOOPBACK", 0x240, 32, [
      Field<"UTMI_TESTSTART", 0, 1, ReadWrite, "Setting this bit can enable 1">,
    ], "USB Loopback Test Register">,
    Register<"USB2_LOOPBACK_SET", 0x244, 32, [
      Field<"UTMI_TESTSTART", 0, 1, ReadWrite, "Setting this bit can enable 1">,
    ], "USB Loopback Test Register">,
    Register<"USB2_LOOPBACK_CLR", 0x248, 32, [
      Field<"UTMI_TESTSTART", 0, 1, ReadWrite, "Setting this bit can enable 1">,
    ], "USB Loopback Test Register">,
    Register<"USB2_LOOPBACK_TOG", 0x24c, 32, [
      Field<"UTMI_TESTSTART", 0, 1, ReadWrite, "Setting this bit can enable 1">,
    ], "USB Loopback Test Register">,
    Register<"USB2_MISC", 0x250, 32, [
      Field<"HS_USE_EXTERNAL_R", 0, 1, ReadWrite, "Use external resistor to generate the current bias for the high speed transmitter">,
      Field<"EN_DEGLITCH", 1, 1, ReadWrite, "Enable the deglitching circuit of the USB PLL output.">,
      Field<"EN_CLK_UTMI", 30, 1, ReadWrite, "Enables the clk to the UTMI block.">,
    ], "USB Misc Register">,
    Register<"USB2_MISC_SET", 0x254, 32, [
      Field<"HS_USE_EXTERNAL_R", 0, 1, ReadWrite, "Use external resistor to generate the current bias for the high speed transmitter">,
      Field<"EN_DEGLITCH", 1, 1, ReadWrite, "Enable the deglitching circuit of the USB PLL output.">,
      Field<"EN_CLK_UTMI", 30, 1, ReadWrite, "Enables the clk to the UTMI block.">,
    ], "USB Misc Register">,
    Register<"USB2_MISC_CLR", 0x258, 32, [
      Field<"HS_USE_EXTERNAL_R", 0, 1, ReadWrite, "Use external resistor to generate the current bias for the high speed transmitter">,
      Field<"EN_DEGLITCH", 1, 1, ReadWrite, "Enable the deglitching circuit of the USB PLL output.">,
      Field<"EN_CLK_UTMI", 30, 1, ReadWrite, "Enables the clk to the UTMI block.">,
    ], "USB Misc Register">,
    Register<"USB2_MISC_TOG", 0x25c, 32, [
      Field<"HS_USE_EXTERNAL_R", 0, 1, ReadWrite, "Use external resistor to generate the current bias for the high speed transmitter">,
      Field<"EN_DEGLITCH", 1, 1, ReadWrite, "Enable the deglitching circuit of the USB PLL output.">,
      Field<"EN_CLK_UTMI", 30, 1, ReadWrite, "Enables the clk to the UTMI block.">,
    ], "USB Misc Register">,
    Register<"DIGPROG", 0x260, 32, [
      Field<"SILICON_REVISION", 0, 32, Read, "Chip silicon revision", [
        Enum<"SILICON_REVISION_7077888", 7077888, "Silicon revision 1.0">,
      ]>,
    ], "Chip Silicon Version">,
  ];
}

class USB_ANALOGInstance<string Name, int Base> : PeripheralInstance<Name, Base, USB_ANALOGPeripheral>;
def USB_ANALOG : USB_ANALOGInstance<"USB_ANALOG", 0x400d8000>;

#endif // _PERIPHERALS_USB_ANALOG_TD
