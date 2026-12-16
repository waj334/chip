#ifndef _PERIPHERALS_CMP1_TD
#define _PERIPHERALS_CMP1_TD

include "base.td"

def CMP1Peripheral : PeripheralType<"CMP1", "High-Speed Comparator (CMP), Voltage Reference (VREF) Digital-to-Analog Converter (DAC), and Analog Mux (ANMUX)"> {
  let accessWidth = 32;
  let registers = [
    Register<"CR0", 0x0, 8, [
      Field<"HYSTCTR", 0, 2, ReadWrite, "Comparator hard block hysteresis control", [
        Enum<"HYSTCTR_0", 0, "Level 0">,
        Enum<"HYSTCTR_1", 1, "Level 1">,
        Enum<"HYSTCTR_2", 2, "Level 2">,
        Enum<"HYSTCTR_3", 3, "Level 3">,
      ]>,
      Field<"FILTER_CNT", 4, 3, ReadWrite, "Filter Sample Count", [
        Enum<"FILTER_CNT_0", 0, "Filter is disabled. If SE = 1, then COUT is a logic 0. This is not a legal state, and is not recommended. If SE = 0, COUT = COUTA.">,
        Enum<"FILTER_CNT_1", 1, "One sample must agree. The comparator output is simply sampled.">,
        Enum<"FILTER_CNT_2", 2, "2 consecutive samples must agree.">,
        Enum<"FILTER_CNT_3", 3, "3 consecutive samples must agree.">,
        Enum<"FILTER_CNT_4", 4, "4 consecutive samples must agree.">,
        Enum<"FILTER_CNT_5", 5, "5 consecutive samples must agree.">,
        Enum<"FILTER_CNT_6", 6, "6 consecutive samples must agree.">,
        Enum<"FILTER_CNT_7", 7, "7 consecutive samples must agree.">,
      ]>,
    ], "CMP Control Register 0">,
    Register<"CR1", 0x1, 8, [
      Field<"EN", 0, 1, ReadWrite, "Comparator Module Enable", [
        Enum<"EN_0", 0, "Analog Comparator is disabled.">,
        Enum<"EN_1", 1, "Analog Comparator is enabled.">,
      ]>,
      Field<"OPE", 1, 1, ReadWrite, "Comparator Output Pin Enable", [
        Enum<"OPE_0", 0, "CMPO is not available on the associated CMPO output pin. If the comparator does not own the pin, this field has no effect.">,
        Enum<"OPE_1", 1, "CMPO is available on the associated CMPO output pin. The comparator output (CMPO) is driven out on the associated CMPO output pin if the comparator owns the pin. If the comparator does not own the field, this bit has no effect.">,
      ]>,
      Field<"COS", 2, 1, ReadWrite, "Comparator Output Select", [
        Enum<"COS_0", 0, "Set the filtered comparator output (CMPO) to equal COUT.">,
        Enum<"COS_1", 1, "Set the unfiltered comparator output (CMPO) to equal COUTA.">,
      ]>,
      Field<"INV", 3, 1, ReadWrite, "Comparator INVERT", [
        Enum<"INV_0", 0, "Does not invert the comparator output.">,
        Enum<"INV_1", 1, "Inverts the comparator output.">,
      ]>,
      Field<"PMODE", 4, 1, ReadWrite, "Power Mode Select", [
        Enum<"PMODE_0", 0, "Low-Speed (LS) Comparison mode selected. In this mode, CMP has slower output propagation delay and lower current consumption.">,
        Enum<"PMODE_1", 1, "High-Speed (HS) Comparison mode selected. In this mode, CMP has faster output propagation delay and higher current consumption.">,
      ]>,
      Field<"WE", 6, 1, ReadWrite, "Windowing Enable", [
        Enum<"WE_0", 0, "Windowing mode is not selected.">,
        Enum<"WE_1", 1, "Windowing mode is selected.">,
      ]>,
      Field<"SE", 7, 1, ReadWrite, "Sample Enable", [
        Enum<"SE_0", 0, "Sampling mode is not selected.">,
        Enum<"SE_1", 1, "Sampling mode is selected.">,
      ]>,
    ], "CMP Control Register 1">,
    Register<"FPR", 0x2, 8, [
      Field<"FILT_PER", 0, 8, ReadWrite, "Filter Sample Period">,
    ], "CMP Filter Period Register">,
    Register<"SCR", 0x3, 8, [
      Field<"COUT", 0, 1, Read, "Analog Comparator Output">,
      Field<"CFF", 1, 1, ReadWriteOneToClear, "Analog Comparator Flag Falling", [
        Enum<"CFF_0", 0, "Falling-edge on COUT has not been detected.">,
        Enum<"CFF_1", 1, "Falling-edge on COUT has occurred.">,
      ]>,
      Field<"CFR", 2, 1, ReadWriteOneToClear, "Analog Comparator Flag Rising", [
        Enum<"CFR_0", 0, "Rising-edge on COUT has not been detected.">,
        Enum<"CFR_1", 1, "Rising-edge on COUT has occurred.">,
      ]>,
      Field<"IEF", 3, 1, ReadWrite, "Comparator Interrupt Enable Falling", [
        Enum<"IEF_0", 0, "Interrupt is disabled.">,
        Enum<"IEF_1", 1, "Interrupt is enabled.">,
      ]>,
      Field<"IER", 4, 1, ReadWrite, "Comparator Interrupt Enable Rising", [
        Enum<"IER_0", 0, "Interrupt is disabled.">,
        Enum<"IER_1", 1, "Interrupt is enabled.">,
      ]>,
      Field<"DMAEN", 6, 1, ReadWrite, "DMA Enable Control", [
        Enum<"DMAEN_0", 0, "DMA is disabled.">,
        Enum<"DMAEN_1", 1, "DMA is enabled.">,
      ]>,
    ], "CMP Status and Control Register">,
    Register<"DACCR", 0x4, 8, [
      Field<"VOSEL", 0, 6, ReadWrite, "DAC Output Voltage Select">,
      Field<"VRSEL", 6, 1, ReadWrite, "Supply Voltage Reference Source Select", [
        Enum<"VRSEL_0", 0, "Vin1 is selected as resistor ladder network supply reference.">,
        Enum<"VRSEL_1", 1, "Vin2 is selected as resistor ladder network supply reference.">,
      ]>,
      Field<"DACEN", 7, 1, ReadWrite, "DAC Enable", [
        Enum<"DACEN_0", 0, "DAC is disabled.">,
        Enum<"DACEN_1", 1, "DAC is enabled.">,
      ]>,
    ], "DAC Control Register">,
    Register<"MUXCR", 0x5, 8, [
      Field<"MSEL", 0, 3, ReadWrite, "Minus Input Mux Control", [
        Enum<"MSEL_0", 0, "IN0">,
        Enum<"MSEL_1", 1, "IN1">,
        Enum<"MSEL_2", 2, "IN2">,
        Enum<"MSEL_3", 3, "IN3">,
        Enum<"MSEL_4", 4, "IN4">,
        Enum<"MSEL_5", 5, "IN5">,
        Enum<"MSEL_6", 6, "IN6">,
        Enum<"MSEL_7", 7, "IN7">,
      ]>,
      Field<"PSEL", 3, 3, ReadWrite, "Plus Input Mux Control", [
        Enum<"PSEL_0", 0, "IN0">,
        Enum<"PSEL_1", 1, "IN1">,
        Enum<"PSEL_2", 2, "IN2">,
        Enum<"PSEL_3", 3, "IN3">,
        Enum<"PSEL_4", 4, "IN4">,
        Enum<"PSEL_5", 5, "IN5">,
        Enum<"PSEL_6", 6, "IN6">,
        Enum<"PSEL_7", 7, "IN7">,
      ]>,
    ], "MUX Control Register">,
  ];
}

class CMP1Instance<string Name, int Base> : PeripheralInstance<Name, Base, CMP1Peripheral>;
def CMP1 : CMP1Instance<"CMP1", 0x40094000>;
def CMP2 : CMP1Instance<"CMP2", 0x40094008>;
def CMP3 : CMP1Instance<"CMP3", 0x40094010>;
def CMP4 : CMP1Instance<"CMP4", 0x40094018>;

#endif // _PERIPHERALS_CMP1_TD
