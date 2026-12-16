#ifndef _PERIPHERALS_ADC1_TD
#define _PERIPHERALS_ADC1_TD

include "base.td"

def ADC1Peripheral : PeripheralType<"ADC1", "Analog-to-Digital Converter"> {
  let accessWidth = 32;
  let registers = [
    Register<"HC0", 0x0, 32, [
      Field<"ADCH", 0, 5, ReadWrite, "Input Channel Select", [
        Enum<"ADCH_16", 16, "External channel selection from ADC_ETC">,
        Enum<"ADCH_25", 25, "VREFSH = internal channel, for ADC self-test, hard connected to VRH internally">,
        Enum<"ADCH_31", 31, "Conversion Disabled. Hardware Triggers will not initiate any conversion.">,
      ]>,
      Field<"AIEN", 7, 1, ReadWrite, "Conversion Complete Interrupt Enable/Disable Control", [
        Enum<"AIEN_0", 0, "Conversion complete interrupt disabled">,
        Enum<"AIEN_1", 1, "Conversion complete interrupt enabled">,
      ]>,
    ], "Control register for hardware triggers">,
    RepeatingRegister<"HC", 7, 0x4, 32, [
      Field<"ADCH", 0, 5, ReadWrite, "Input Channel Select", [
        Enum<"ADCH_16", 16, "External channel selection from ADC_ETC">,
        Enum<"ADCH_25", 25, "VREFSH = internal channel, for ADC self-test, hard connected to VRH internally">,
        Enum<"ADCH_31", 31, "Conversion Disabled. Hardware Triggers will not initiate any conversion.">,
      ]>,
      Field<"AIEN", 7, 1, ReadWrite, "Conversion Complete Interrupt Enable/Disable Control", [
        Enum<"AIEN_0", 0, "Conversion complete interrupt disabled">,
        Enum<"AIEN_1", 1, "Conversion complete interrupt enabled">,
      ]>,
    ], "Control register for hardware triggers">,
    Register<"HS", 0x20, 32, [
      Field<"COCO0", 0, 1, Read, "Conversion Complete Flag">,
    ], "Status register for HW triggers">,
    Register<"R0", 0x24, 32, [
      Field<"CDATA", 0, 12, Read, "Data (result of an ADC conversion)">,
    ], "Data result register for HW triggers">,
    RepeatingRegister<"R", 7, 0x28, 32, [
      Field<"CDATA", 0, 12, Read, "Data (result of an ADC conversion)">,
    ], "Data result register for HW triggers">,
    Register<"CFG", 0x44, 32, [
      Field<"ADICLK", 0, 2, ReadWrite, "Input Clock Select", [
        Enum<"ADICLK_0", 0, "IPG clock">,
        Enum<"ADICLK_1", 1, "IPG clock divided by 2">,
        Enum<"ADICLK_3", 3, "Asynchronous clock (ADACK)">,
      ]>,
      Field<"MODE", 2, 2, ReadWrite, "Conversion Mode Selection", [
        Enum<"MODE_0", 0, "8-bit conversion">,
        Enum<"MODE_1", 1, "10-bit conversion">,
        Enum<"MODE_2", 2, "12-bit conversion">,
      ]>,
      Field<"ADLSMP", 4, 1, ReadWrite, "Long Sample Time Configuration", [
        Enum<"ADLSMP_0", 0, "Short sample mode.">,
        Enum<"ADLSMP_1", 1, "Long sample mode.">,
      ]>,
      Field<"ADIV", 5, 2, ReadWrite, "Clock Divide Select", [
        Enum<"ADIV_0", 0, "Input clock">,
        Enum<"ADIV_1", 1, "Input clock / 2">,
        Enum<"ADIV_2", 2, "Input clock / 4">,
        Enum<"ADIV_3", 3, "Input clock / 8">,
      ]>,
      Field<"ADLPC", 7, 1, ReadWrite, "Low-Power Configuration", [
        Enum<"ADLPC_0", 0, "ADC hard block not in low power mode.">,
        Enum<"ADLPC_1", 1, "ADC hard block in low power mode.">,
      ]>,
      Field<"ADSTS", 8, 2, ReadWrite, "Defines the sample time duration", [
        Enum<"ADSTS_0", 0, "Sample period (ADC clocks) = 2 if ADLSMP=0b Sample period (ADC clocks) = 12 if ADLSMP=1b">,
        Enum<"ADSTS_1", 1, "Sample period (ADC clocks) = 4 if ADLSMP=0b Sample period (ADC clocks) = 16 if ADLSMP=1b">,
        Enum<"ADSTS_2", 2, "Sample period (ADC clocks) = 6 if ADLSMP=0b Sample period (ADC clocks) = 20 if ADLSMP=1b">,
        Enum<"ADSTS_3", 3, "Sample period (ADC clocks) = 8 if ADLSMP=0b Sample period (ADC clocks) = 24 if ADLSMP=1b">,
      ]>,
      Field<"ADHSC", 10, 1, ReadWrite, "High Speed Configuration", [
        Enum<"ADHSC_0", 0, "Normal conversion selected.">,
        Enum<"ADHSC_1", 1, "High speed conversion selected.">,
      ]>,
      Field<"REFSEL", 11, 2, ReadWrite, "Voltage Reference Selection", [
        Enum<"REFSEL_0", 0, "Selects VREFH/VREFL as reference voltage.">,
      ]>,
      Field<"ADTRG", 13, 1, ReadWrite, "Conversion Trigger Select", [
        Enum<"ADTRG_0", 0, "Software trigger selected">,
        Enum<"ADTRG_1", 1, "Hardware trigger selected">,
      ]>,
      Field<"AVGS", 14, 2, ReadWrite, "Hardware Average select", [
        Enum<"AVGS_0", 0, "4 samples averaged">,
        Enum<"AVGS_1", 1, "8 samples averaged">,
        Enum<"AVGS_2", 2, "16 samples averaged">,
        Enum<"AVGS_3", 3, "32 samples averaged">,
      ]>,
      Field<"OVWREN", 16, 1, ReadWrite, "Data Overwrite Enable", [
        Enum<"OVWREN_0", 0, "Disable the overwriting. Existing Data in Data result register will not be overwritten by subsequent converted data.">,
        Enum<"OVWREN_1", 1, "Enable the overwriting.">,
      ]>,
    ], "Configuration register">,
    Register<"GC", 0x48, 32, [
      Field<"ADACKEN", 0, 1, ReadWrite, "Asynchronous clock output enable", [
        Enum<"ADACKEN_0", 0, "Asynchronous clock output disabled; Asynchronous clock only enabled if selected by ADICLK and a conversion is active.">,
        Enum<"ADACKEN_1", 1, "Asynchronous clock and clock output enabled regardless of the state of the ADC">,
      ]>,
      Field<"DMAEN", 1, 1, ReadWrite, "DMA Enable", [
        Enum<"DMAEN_0", 0, "DMA disabled (default)">,
        Enum<"DMAEN_1", 1, "DMA enabled">,
      ]>,
      Field<"ACREN", 2, 1, ReadWrite, "Compare Function Range Enable", [
        Enum<"ACREN_0", 0, "Range function disabled. Only the compare value 1 of ADC_CV register (CV1) is compared.">,
        Enum<"ACREN_1", 1, "Range function enabled. Both compare values of ADC_CV registers (CV1 and CV2) are compared.">,
      ]>,
      Field<"ACFGT", 3, 1, ReadWrite, "Compare Function Greater Than Enable", [
        Enum<"ACFGT_0", 0, "Configures \"Less Than Threshold, Outside Range Not Inclusive and Inside Range Not Inclusive\" functionality based on the values placed in the ADC_CV register.">,
        Enum<"ACFGT_1", 1, "Configures \"Greater Than Or Equal To Threshold, Outside Range Inclusive and Inside Range Inclusive\" functionality based on the values placed in the ADC_CV registers.">,
      ]>,
      Field<"ACFE", 4, 1, ReadWrite, "Compare Function Enable", [
        Enum<"ACFE_0", 0, "Compare function disabled">,
        Enum<"ACFE_1", 1, "Compare function enabled">,
      ]>,
      Field<"AVGE", 5, 1, ReadWrite, "Hardware average enable", [
        Enum<"AVGE_0", 0, "Hardware average function disabled">,
        Enum<"AVGE_1", 1, "Hardware average function enabled">,
      ]>,
      Field<"ADCO", 6, 1, ReadWrite, "Continuous Conversion Enable", [
        Enum<"ADCO_0", 0, "One conversion or one set of conversions if the hardware average function is enabled (AVGE=1) after initiating a conversion.">,
        Enum<"ADCO_1", 1, "Continuous conversions or sets of conversions if the hardware average function is enabled (AVGE=1) after initiating a conversion.">,
      ]>,
      Field<"CAL", 7, 1, ReadWrite, "Calibration">,
    ], "General control register">,
    Register<"GS", 0x4c, 32, [
      Field<"ADACT", 0, 1, Read, "Conversion Active", [
        Enum<"ADACT_0", 0, "Conversion not in progress.">,
        Enum<"ADACT_1", 1, "Conversion in progress.">,
      ]>,
      Field<"CALF", 1, 1, ReadWriteOneToClear, "Calibration Failed Flag", [
        Enum<"CALF_0", 0, "Calibration completed normally.">,
        Enum<"CALF_1", 1, "Calibration failed. ADC accuracy specifications are not guaranteed.">,
      ]>,
      Field<"AWKST", 2, 1, ReadWriteOneToClear, "Asynchronous wakeup interrupt status", [
        Enum<"AWKST_0", 0, "No asynchronous interrupt.">,
        Enum<"AWKST_1", 1, "Asynchronous wake up interrupt occurred in stop mode.">,
      ]>,
    ], "General status register">,
    Register<"CV", 0x50, 32, [
      Field<"CV1", 0, 12, ReadWrite, "Compare Value 1">,
      Field<"CV2", 16, 12, ReadWrite, "Compare Value 2">,
    ], "Compare value register">,
    Register<"OFS", 0x54, 32, [
      Field<"OFS", 0, 12, ReadWrite, "Offset value">,
      Field<"SIGN", 12, 1, ReadWrite, "Sign bit", [
        Enum<"SIGN_0", 0, "The offset value is added with the raw result">,
        Enum<"SIGN_1", 1, "The offset value is subtracted from the raw converted value">,
      ]>,
    ], "Offset correction value register">,
    Register<"CAL", 0x58, 32, [
      Field<"CAL_CODE", 0, 4, ReadWrite, "Calibration Result Value">,
    ], "Calibration value register">,
  ];
}

class ADC1Instance<string Name, int Base> : PeripheralInstance<Name, Base, ADC1Peripheral>;
def ADC1 : ADC1Instance<"ADC1", 0x400c4000>;
def ADC2 : ADC1Instance<"ADC2", 0x400c8000>;

#endif // _PERIPHERALS_ADC1_TD
