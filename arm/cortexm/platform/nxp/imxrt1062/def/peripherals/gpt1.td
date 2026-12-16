#ifndef _PERIPHERALS_GPT1_TD
#define _PERIPHERALS_GPT1_TD

include "base.td"

def GPT1Peripheral : PeripheralType<"GPT1", "GPT"> {
  let accessWidth = 32;
  let registers = [
    Register<"CR", 0x0, 32, [
      Field<"EN", 0, 1, ReadWrite, "GPT Enable", [
        Enum<"EN_0", 0, "GPT is disabled.">,
        Enum<"EN_1", 1, "GPT is enabled.">,
      ]>,
      Field<"ENMOD", 1, 1, ReadWrite, "GPT Enable mode", [
        Enum<"ENMOD_0", 0, "GPT counter will retain its value when it is disabled.">,
        Enum<"ENMOD_1", 1, "GPT counter value is reset to 0 when it is disabled.">,
      ]>,
      Field<"DBGEN", 2, 1, ReadWrite, "GPT debug mode enable", [
        Enum<"DBGEN_0", 0, "GPT is disabled in debug mode.">,
        Enum<"DBGEN_1", 1, "GPT is enabled in debug mode.">,
      ]>,
      Field<"WAITEN", 3, 1, ReadWrite, "GPT Wait Mode enable", [
        Enum<"WAITEN_0", 0, "GPT is disabled in wait mode.">,
        Enum<"WAITEN_1", 1, "GPT is enabled in wait mode.">,
      ]>,
      Field<"DOZEEN", 4, 1, ReadWrite, "GPT Doze Mode Enable", [
        Enum<"DOZEEN_0", 0, "GPT is disabled in doze mode.">,
        Enum<"DOZEEN_1", 1, "GPT is enabled in doze mode.">,
      ]>,
      Field<"STOPEN", 5, 1, ReadWrite, "GPT Stop Mode enable", [
        Enum<"STOPEN_0", 0, "GPT is disabled in Stop mode.">,
        Enum<"STOPEN_1", 1, "GPT is enabled in Stop mode.">,
      ]>,
      Field<"CLKSRC", 6, 3, ReadWrite, "Clock Source select", [
        Enum<"CLKSRC_0", 0, "No clock">,
        Enum<"CLKSRC_1", 1, "Peripheral Clock (ipg_clk)">,
        Enum<"CLKSRC_2", 2, "High Frequency Reference Clock (ipg_clk_highfreq)">,
        Enum<"CLKSRC_3", 3, "External Clock">,
        Enum<"CLKSRC_4", 4, "Low Frequency Reference Clock (ipg_clk_32k)">,
        Enum<"CLKSRC_5", 5, "Crystal oscillator as Reference Clock (ipg_clk_24M)">,
      ]>,
      Field<"FRR", 9, 1, ReadWrite, "Free-Run or Restart mode", [
        Enum<"FRR_0", 0, "Restart mode">,
        Enum<"FRR_1", 1, "Free-Run mode">,
      ]>,
      Field<"EN_24M", 10, 1, ReadWrite, "Enable 24 MHz clock input from crystal", [
        Enum<"EN_24M_0", 0, "24M clock disabled">,
        Enum<"EN_24M_1", 1, "24M clock enabled">,
      ]>,
      Field<"SWR", 15, 1, ReadWrite, "Software reset", [
        Enum<"SWR_0", 0, "GPT is not in reset state">,
        Enum<"SWR_1", 1, "GPT is in reset state">,
      ]>,
      Field<"IM1", 16, 2, ReadWrite, "See IM2">,
      Field<"IM2", 18, 2, ReadWrite, "IM2 (bits 19-18, Input Capture Channel 2 operating mode) IM1 (bits 17-16, Input Capture Channel 1 operating mode) The IMn bit field determines the transition on the input pin (for Input capture channel n), which will trigger a capture event", [
        Enum<"IM2_0", 0, "capture disabled">,
        Enum<"IM2_1", 1, "capture on rising edge only">,
        Enum<"IM2_2", 2, "capture on falling edge only">,
        Enum<"IM2_3", 3, "capture on both edges">,
      ]>,
      Field<"OM1", 20, 3, ReadWrite, "See OM3">,
      Field<"OM2", 23, 3, ReadWrite, "See OM3">,
      Field<"OM3", 26, 3, ReadWrite, "OM3 (bits 28-26) controls the Output Compare Channel 3 operating mode", [
        Enum<"OM3_0", 0, "Output disconnected. No response on pin.">,
        Enum<"OM3_1", 1, "Toggle output pin">,
        Enum<"OM3_2", 2, "Clear output pin">,
        Enum<"OM3_3", 3, "Set output pin">,
      ]>,
      Field<"FO1", 29, 1, ReadWrite, "See F03">,
      Field<"FO2", 30, 1, ReadWrite, "See F03">,
      Field<"FO3", 31, 1, ReadWrite, "FO3 Force Output Compare Channel 3 FO2 Force Output Compare Channel 2 FO1 Force Output Compare Channel 1 The FOn bit causes the pin action programmed for the timer Output Compare n pin (according to the OMn bits in this register)", [
        Enum<"FO3_0", 0, "Writing a 0 has no effect.">,
        Enum<"FO3_1", 1, "Causes the programmed pin action on the timer Output Compare n pin; the OFn flag is not set.">,
      ]>,
    ], "GPT Control Register">,
    Register<"PR", 0x4, 32, [
      Field<"PRESCALER", 0, 12, ReadWrite, "Prescaler bits", [
        Enum<"PRESCALER_0", 0, "Divide by 1">,
        Enum<"PRESCALER_1", 1, "Divide by 2">,
        Enum<"PRESCALER_4095", 4095, "Divide by 4096">,
      ]>,
      Field<"PRESCALER24M", 12, 4, ReadWrite, "Prescaler bits", [
        Enum<"PRESCALER24M_0", 0, "Divide by 1">,
        Enum<"PRESCALER24M_1", 1, "Divide by 2">,
        Enum<"PRESCALER24M_15", 15, "Divide by 16">,
      ]>,
    ], "GPT Prescaler Register">,
    Register<"SR", 0x8, 32, [
      Field<"OF1", 0, 1, ReadWriteOneToClear, "See OF3">,
      Field<"OF2", 1, 1, ReadWriteOneToClear, "See OF3">,
      Field<"OF3", 2, 1, ReadWriteOneToClear, "OF3 Output Compare 3 Flag OF2 Output Compare 2 Flag OF1 Output Compare 1 Flag The OFn bit indicates that a compare event has occurred on Output Compare channel n", [
        Enum<"OF3_0", 0, "Compare event has not occurred.">,
        Enum<"OF3_1", 1, "Compare event has occurred.">,
      ]>,
      Field<"IF1", 3, 1, ReadWriteOneToClear, "See IF2">,
      Field<"IF2", 4, 1, ReadWriteOneToClear, "IF2 Input capture 2 Flag IF1 Input capture 1 Flag The IFn bit indicates that a capture event has occurred on Input Capture channel n", [
        Enum<"IF2_0", 0, "Capture event has not occurred.">,
        Enum<"IF2_1", 1, "Capture event has occurred.">,
      ]>,
      Field<"ROV", 5, 1, ReadWriteOneToClear, "Rollover Flag", [
        Enum<"ROV_0", 0, "Rollover has not occurred.">,
        Enum<"ROV_1", 1, "Rollover has occurred.">,
      ]>,
    ], "GPT Status Register">,
    Register<"IR", 0xc, 32, [
      Field<"OF1IE", 0, 1, ReadWrite, "See OF3IE">,
      Field<"OF2IE", 1, 1, ReadWrite, "See OF3IE">,
      Field<"OF3IE", 2, 1, ReadWrite, "OF3IE Output Compare 3 Interrupt Enable OF2IE Output Compare 2 Interrupt Enable OF1IE Output Compare 1 Interrupt Enable The OFnIE bit controls the Output Compare Channel n interrupt", [
        Enum<"OF3IE_0", 0, "Output Compare Channel n interrupt is disabled.">,
        Enum<"OF3IE_1", 1, "Output Compare Channel n interrupt is enabled.">,
      ]>,
      Field<"IF1IE", 3, 1, ReadWrite, "See IF2IE">,
      Field<"IF2IE", 4, 1, ReadWrite, "IF2IE Input capture 2 Interrupt Enable IF1IE Input capture 1 Interrupt Enable The IFnIE bit controls the IFnIE Input Capture n Interrupt Enable", [
        Enum<"IF2IE_0", 0, "IF2IE Input Capture n Interrupt Enable is disabled.">,
        Enum<"IF2IE_1", 1, "IF2IE Input Capture n Interrupt Enable is enabled.">,
      ]>,
      Field<"ROVIE", 5, 1, ReadWrite, "Rollover Interrupt Enable. The ROVIE bit controls the Rollover interrupt.", [
        Enum<"ROVIE_0", 0, "Rollover interrupt is disabled.">,
        Enum<"ROVIE_1", 1, "Rollover interrupt enabled.">,
      ]>,
    ], "GPT Interrupt Register">,
    Register<"OCR1", 0x10, 32, [
      Field<"COMP", 0, 32, ReadWrite, "Compare Value">,
    ], "GPT Output Compare Register 1">,
    Register<"OCR2", 0x14, 32, [
      Field<"COMP", 0, 32, ReadWrite, "Compare Value">,
    ], "GPT Output Compare Register 2">,
    Register<"OCR3", 0x18, 32, [
      Field<"COMP", 0, 32, ReadWrite, "Compare Value">,
    ], "GPT Output Compare Register 3">,
    Register<"ICR1", 0x1c, 32, [
      Field<"CAPT", 0, 32, Read, "Capture Value">,
    ], "GPT Input Capture Register 1">,
    Register<"ICR2", 0x20, 32, [
      Field<"CAPT", 0, 32, Read, "Capture Value">,
    ], "GPT Input Capture Register 2">,
    Register<"CNT", 0x24, 32, [
      Field<"COUNT", 0, 32, Read, "Counter Value. The COUNT bits show the current count value of the GPT counter.">,
    ], "GPT Counter Register">,
  ];
}

class GPT1Instance<string Name, int Base> : PeripheralInstance<Name, Base, GPT1Peripheral>;
def GPT1 : GPT1Instance<"GPT1", 0x401ec000>;
def GPT2 : GPT1Instance<"GPT2", 0x401f0000>;

#endif // _PERIPHERALS_GPT1_TD
