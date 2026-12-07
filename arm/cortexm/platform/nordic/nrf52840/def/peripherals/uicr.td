#ifndef _PERIPHERALS_UICR_TD
#define _PERIPHERALS_UICR_TD

include "base.td"

def UICRPeripheral : PeripheralType<"UICR", "User information configuration registers"> {
  let accessWidth = 32;
  let registers = [
    RepeatingRegister<"NRFFW", 13, 0x14, 32, [
      Field<"NRFFW", 0, 32, ReadWrite, "Reserved for Nordic firmware design">,
    ], "Description collection: Reserved for Nordic firmware design">,
    RepeatingRegister<"NRFHW", 12, 0x50, 32, [
      Field<"NRFHW", 0, 32, ReadWrite, "Reserved for Nordic hardware design">,
    ], "Description collection: Reserved for Nordic hardware design">,
    RepeatingRegister<"CUSTOMER", 32, 0x80, 32, [
      Field<"CUSTOMER", 0, 32, ReadWrite, "Reserved for customer">,
    ], "Description collection: Reserved for customer">,
    RepeatingRegister<"PSELRESET", 2, 0x200, 32, [
      Field<"PIN", 0, 5, ReadWrite, "GPIO pin number onto which nRESET is exposed">,
      Field<"PORT", 5, 1, ReadWrite, "Port number onto which nRESET is exposed">,
      Field<"CONNECT", 31, 1, ReadWrite, "Connection", [
        Enum<"Disconnected", 1, "Disconnect">,
        Enum<"Connected", 0, "Connect">,
      ]>,
    ], "Description collection: Mapping of the nRESET function (see POWER chapter for details)">,
    Register<"APPROTECT", 0x208, 32, [
      Field<"PALL", 0, 8, ReadWrite, "Enable or disable access port protection.", [
        Enum<"Disabled", 255, "Hardware disable of access port protection for devices where access port protection is controlled by hardware">,
        Enum<"HwDisabled", 90, "Hardware disable of access port protection for devices where access port protection is controlled by hardware and software">,
        Enum<"Enabled", 0, "Enable">,
      ]>,
    ], "Access port protection">,
    Register<"NFCPINS", 0x20c, 32, [
      Field<"PROTECT", 0, 1, ReadWrite, "Setting of pins dedicated to NFC functionality", [
        Enum<"Disabled", 0, "Operation as GPIO pins. Same protection as normal GPIO pins.">,
        Enum<"NFC", 1, "Operation as NFC antenna pins. Configures the protection for NFC operation.">,
      ]>,
    ], "Setting of pins dedicated to NFC functionality: NFC antenna or GPIO">,
    Register<"DEBUGCTRL", 0x210, 32, [
      Field<"CPUNIDEN", 0, 8, ReadWrite, "Configure CPU non-intrusive debug features", [
        Enum<"Enabled", 255, "Enable CPU ITM and ETM functionality (default behavior)">,
        Enum<"Disabled", 0, "Disable CPU ITM and ETM functionality">,
      ]>,
      Field<"CPUFPBEN", 8, 8, ReadWrite, "Configure CPU flash patch and breakpoint (FPB) unit behavior", [
        Enum<"Enabled", 255, "Enable CPU FPB unit (default behavior)">,
        Enum<"Disabled", 0, "Disable CPU FPB unit. Writes into the FPB registers will be ignored.">,
      ]>,
    ], "Processor debug control">,
    Register<"REGOUT0", 0x304, 32, [
      Field<"VOUT", 0, 3, ReadWrite, "Output voltage from REG0 regulator stage.", [
        Enum<"1V8", 0, "1.8 V">,
        Enum<"2V1", 1, "2.1 V">,
        Enum<"2V4", 2, "2.4 V">,
        Enum<"2V7", 3, "2.7 V">,
        Enum<"3V0", 4, "3.0 V">,
        Enum<"3V3", 5, "3.3 V">,
        Enum<"DEFAULT", 7, "Default voltage: 1.8 V">,
      ]>,
    ], "Output voltage from REG0 regulator stage. The maximum output voltage from this stage is given as VDDH - V_VDDH-VDD.">,
  ];
}

class UICRInstance<string Name, int Base> : PeripheralInstance<Name, Base, UICRPeripheral>;
def UICR : UICRInstance<"UICR", 0x10001000>;

#endif // _PERIPHERALS_UICR_TD
