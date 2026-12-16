#ifndef _PERIPHERALS_KPP_TD
#define _PERIPHERALS_KPP_TD

include "base.td"

def KPPPeripheral : PeripheralType<"KPP", "KPP Registers"> {
  let accessWidth = 32;
  let registers = [
    Register<"KPCR", 0x0, 16, [
      Field<"KRE", 0, 8, ReadWrite, "Keypad Row Enable", [
        Enum<"KRE_0", 0, "Row is not included in the keypad key press detect.">,
        Enum<"KRE_1", 1, "Row is included in the keypad key press detect.">,
      ]>,
      Field<"KCO", 8, 8, ReadWrite, "Keypad Column Strobe Open-Drain Enable", [
        Enum<"TOTEM_POLE", 0, "Column strobe output is totem pole drive.">,
        Enum<"OPEN_DRAIN", 1, "Column strobe output is open drain.">,
      ]>,
    ], "Keypad Control Register">,
    Register<"KPSR", 0x2, 16, [
      Field<"KPKD", 0, 1, ReadWriteOneToClear, "Keypad Key Depress", [
        Enum<"KPKD_0", 0, "No key presses detected">,
        Enum<"KPKD_1", 1, "A key has been depressed">,
      ]>,
      Field<"KPKR", 1, 1, ReadWriteOneToClear, "Keypad Key Release", [
        Enum<"KPKR_0", 0, "No key release detected">,
        Enum<"KPKR_1", 1, "All keys have been released">,
      ]>,
      Field<"KDSC", 2, 1, ReadWrite, "Key Depress Synchronizer Clear", [
        Enum<"KDSC_0", 0, "No effect">,
        Enum<"KDSC_1", 1, "Set bits that clear the keypad depress synchronizer chain">,
      ]>,
      Field<"KRSS", 3, 1, ReadWrite, "Key Release Synchronizer Set", [
        Enum<"KRSS_0", 0, "No effect">,
        Enum<"KRSS_1", 1, "Set bits which sets keypad release synchronizer chain">,
      ]>,
      Field<"KDIE", 8, 1, ReadWrite, "Keypad Key Depress Interrupt Enable", [
        Enum<"KDIE_0", 0, "No interrupt request is generated when KPKD is set.">,
        Enum<"KDIE_1", 1, "An interrupt request is generated when KPKD is set.">,
      ]>,
      Field<"KRIE", 9, 1, ReadWrite, "Keypad Release Interrupt Enable", [
        Enum<"KRIE_0", 0, "No interrupt request is generated when KPKR is set.">,
        Enum<"KRIE_1", 1, "An interrupt request is generated when KPKR is set.">,
      ]>,
    ], "Keypad Status Register">,
    Register<"KDDR", 0x4, 16, [
      Field<"KRDD", 0, 8, ReadWrite, "Keypad Row Data Direction", [
        Enum<"INPUT", 0, "ROWn pin configured as an input.">,
        Enum<"OUTPUT", 1, "ROWn pin configured as an output.">,
      ]>,
      Field<"KCDD", 8, 8, ReadWrite, "Keypad Column Data Direction Register", [
        Enum<"INPUT", 0, "COLn pin is configured as an input.">,
        Enum<"OUTPUT", 1, "COLn pin is configured as an output.">,
      ]>,
    ], "Keypad Data Direction Register">,
    Register<"KPDR", 0x6, 16, [
      Field<"KRD", 0, 8, ReadWrite, "Keypad Row Data">,
      Field<"KCD", 8, 8, ReadWrite, "Keypad Column Data">,
    ], "Keypad Data Register">,
  ];
}

class KPPInstance<string Name, int Base> : PeripheralInstance<Name, Base, KPPPeripheral>;
def KPP : KPPInstance<"KPP", 0x401fc000>;

#endif // _PERIPHERALS_KPP_TD
