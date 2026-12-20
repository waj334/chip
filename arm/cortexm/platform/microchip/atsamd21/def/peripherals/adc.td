#ifndef _PERIPHERALS_ATSAMD21_ADC_TD
#define _PERIPHERALS_ATSAMD21_ADC_TD

include "base.td"

def ADCPeripheral : PeripheralType<"ADC", "Analog Digital Converter"> {
  let registers = [
    Register<"CTRLA", 0x0, 8, [
      Field<"SWRST", 0, 1, ReadWriteOneToSet, "Software Reset">,
      Field<"ENABLE", 1, 1, ReadWrite, "Enable">,
      Field<"RUNSTDBY", 2, 1, ReadWrite, "Run in Standby">,
    ], "Control A">,
    Register<"REFCTRL", 0x1, 8, [
      Field<"REFSEL", 0, 4, ReadWrite, "Reference Selection", [
        Enum<"INT1V", 0, "1.0V voltage reference">,
        Enum<"INTVCC0", 1, "1/1.48 VDDANA">,
        Enum<"INTVCC1", 2, "1/2 VDDANA (only for VDDANA > 2.0V)">,
        Enum<"AREFA", 3, "External reference A">,
        Enum<"AREFB", 4, "External reference B">,
      ]>,
      Field<"REFCOMP", 7, 1, ReadWrite, "Reference Buffer Offset Compensation Enable">,
    ], "Reference Control">,
    Register<"AVGCTRL", 0x2, 8, [
      Field<"SAMPLENUM", 0, 4, ReadWrite, "Number of Samples to be Collected", [
        Enum<"V_1", 0, "1 sample">,
        Enum<"V_2", 1, "2 samples">,
        Enum<"V_4", 2, "4 samples">,
        Enum<"V_8", 3, "8 samples">,
        Enum<"V_16", 4, "16 samples">,
        Enum<"V_32", 5, "32 samples">,
        Enum<"V_64", 6, "64 samples">,
        Enum<"V_128", 7, "128 samples">,
        Enum<"V_256", 8, "256 samples">,
        Enum<"V_512", 9, "512 samples">,
        Enum<"V_1024", 10, "1024 samples">,
      ]>,
      Field<"ADJRES", 4, 3, ReadWrite, "Adjusting Result / Division Coefficient">,
    ], "Average Control">,
    Register<"SAMPCTRL", 0x3, 8, [
      Field<"SAMPLEN", 0, 6, ReadWrite, "Sampling Time Length">,
    ], "Sampling Time Control">,
    Register<"CTRLB", 0x4, 16, [
      Field<"DIFFMODE", 0, 1, ReadWrite, "Differential Mode">,
      Field<"LEFTADJ", 1, 1, ReadWrite, "Left-Adjusted Result">,
      Field<"FREERUN", 2, 1, ReadWrite, "Free Running Mode">,
      Field<"CORREN", 3, 1, ReadWrite, "Digital Correction Logic Enabled">,
      Field<"RESSEL", 4, 2, ReadWrite, "Conversion Result Resolution", [
        Enum<"V_12BIT", 0, "12-bit result">,
        Enum<"V_16BIT", 1, "16-bit averaging mode">,
        Enum<"V_10BIT", 2, "10-bit result">,
        Enum<"V_8BIT", 3, "8-bit result">,
      ]>,
      Field<"PRESCALER", 8, 3, ReadWrite, "Prescaler Configuration", [
        Enum<"DIV4", 0, "Peripheral clock divided by 4">,
        Enum<"DIV8", 1, "Peripheral clock divided by 8">,
        Enum<"DIV16", 2, "Peripheral clock divided by 16">,
        Enum<"DIV32", 3, "Peripheral clock divided by 32">,
        Enum<"DIV64", 4, "Peripheral clock divided by 64">,
        Enum<"DIV128", 5, "Peripheral clock divided by 128">,
        Enum<"DIV256", 6, "Peripheral clock divided by 256">,
        Enum<"DIV512", 7, "Peripheral clock divided by 512">,
      ]>,
    ], "Control B">,
    Register<"WINCTRL", 0x8, 8, [
      Field<"WINMODE", 0, 3, ReadWrite, "Window Monitor Mode", [
        Enum<"DISABLE", 0, "No window mode (default)">,
        Enum<"MODE1", 1, "Mode 1: RESULT > WINLT">,
        Enum<"MODE2", 2, "Mode 2: RESULT < WINUT">,
        Enum<"MODE3", 3, "Mode 3: WINLT < RESULT < WINUT">,
        Enum<"MODE4", 4, "Mode 4: !(WINLT < RESULT < WINUT)">,
      ]>,
    ], "Window Monitor Control">,
    Register<"SWTRIG", 0xc, 8, [
      Field<"FLUSH", 0, 1, ReadWrite, "ADC Conversion Flush">,
      Field<"START", 1, 1, ReadWrite, "ADC Start Conversion">,
    ], "Software Trigger">,
    Register<"INPUTCTRL", 0x10, 32, [
      Field<"MUXPOS", 0, 5, ReadWrite, "Positive Mux Input Selection", [
        Enum<"PIN0", 0, "ADC AIN0 Pin">,
        Enum<"PIN1", 1, "ADC AIN1 Pin">,
        Enum<"PIN2", 2, "ADC AIN2 Pin">,
        Enum<"PIN3", 3, "ADC AIN3 Pin">,
        Enum<"PIN4", 4, "ADC AIN4 Pin">,
        Enum<"PIN5", 5, "ADC AIN5 Pin">,
        Enum<"PIN6", 6, "ADC AIN6 Pin">,
        Enum<"PIN7", 7, "ADC AIN7 Pin">,
        Enum<"PIN8", 8, "ADC AIN8 Pin">,
        Enum<"PIN9", 9, "ADC AIN9 Pin">,
        Enum<"PIN10", 10, "ADC AIN10 Pin">,
        Enum<"PIN11", 11, "ADC AIN11 Pin">,
        Enum<"PIN12", 12, "ADC AIN12 Pin">,
        Enum<"PIN13", 13, "ADC AIN13 Pin">,
        Enum<"PIN14", 14, "ADC AIN14 Pin">,
        Enum<"PIN15", 15, "ADC AIN15 Pin">,
        Enum<"PIN16", 16, "ADC AIN16 Pin">,
        Enum<"PIN17", 17, "ADC AIN17 Pin">,
        Enum<"PIN18", 18, "ADC AIN18 Pin">,
        Enum<"PIN19", 19, "ADC AIN19 Pin">,
        Enum<"TEMP", 24, "Temperature Reference">,
        Enum<"BANDGAP", 25, "Bandgap Voltage">,
        Enum<"SCALEDCOREVCC", 26, "1/4 Scaled Core Supply">,
        Enum<"SCALEDIOVCC", 27, "1/4 Scaled I/O Supply">,
        Enum<"DAC", 28, "DAC Output">,
      ]>,
      Field<"MUXNEG", 8, 5, ReadWrite, "Negative Mux Input Selection", [
        Enum<"PIN0", 0, "ADC AIN0 Pin">,
        Enum<"PIN1", 1, "ADC AIN1 Pin">,
        Enum<"PIN2", 2, "ADC AIN2 Pin">,
        Enum<"PIN3", 3, "ADC AIN3 Pin">,
        Enum<"PIN4", 4, "ADC AIN4 Pin">,
        Enum<"PIN5", 5, "ADC AIN5 Pin">,
        Enum<"PIN6", 6, "ADC AIN6 Pin">,
        Enum<"PIN7", 7, "ADC AIN7 Pin">,
        Enum<"GND", 24, "Internal Ground">,
        Enum<"IOGND", 25, "I/O Ground">,
      ]>,
      Field<"INPUTSCAN", 16, 4, ReadWrite, "Number of Input Channels Included in Scan">,
      Field<"INPUTOFFSET", 20, 4, ReadWrite, "Positive Mux Setting Offset">,
      Field<"GAIN", 24, 4, ReadWrite, "Gain Factor Selection", [
        Enum<"V_1X", 0, "1x">,
        Enum<"V_2X", 1, "2x">,
        Enum<"V_4X", 2, "4x">,
        Enum<"V_8X", 3, "8x">,
        Enum<"V_16X", 4, "16x">,
        Enum<"DIV2", 15, "1/2x">,
      ]>,
    ], "Input Control">,
    Register<"EVCTRL", 0x14, 8, [
      Field<"STARTEI", 0, 1, ReadWrite, "Start Conversion Event In">,
      Field<"SYNCEI", 1, 1, ReadWrite, "Synchronization Event In">,
      Field<"RESRDYEO", 4, 1, ReadWrite, "Result Ready Event Out">,
      Field<"WINMONEO", 5, 1, ReadWrite, "Window Monitor Event Out">,
    ], "Event Control">,
    Register<"INTENCLR", 0x16, 8, [
      Field<"RESRDY", 0, 1, ReadWriteOneToClear, "Result Ready Interrupt Enable">,
      Field<"OVERRUN", 1, 1, ReadWriteOneToClear, "Overrun Interrupt Enable">,
      Field<"WINMON", 2, 1, ReadWriteOneToClear, "Window Monitor Interrupt Enable">,
      Field<"SYNCRDY", 3, 1, ReadWriteOneToClear, "Synchronization Ready Interrupt Enable">,
    ], "Interrupt Enable Clear">,
    Register<"INTENSET", 0x17, 8, [
      Field<"RESRDY", 0, 1, ReadWriteOneToSet, "Result Ready Interrupt Enable">,
      Field<"OVERRUN", 1, 1, ReadWriteOneToSet, "Overrun Interrupt Enable">,
      Field<"WINMON", 2, 1, ReadWriteOneToSet, "Window Monitor Interrupt Enable">,
      Field<"SYNCRDY", 3, 1, ReadWriteOneToSet, "Synchronization Ready Interrupt Enable">,
    ], "Interrupt Enable Set">,
    Register<"INTFLAG", 0x18, 8, [
      Field<"RESRDY", 0, 1, ReadWriteOneToClear, "Result Ready">,
      Field<"OVERRUN", 1, 1, ReadWriteOneToClear, "Overrun">,
      Field<"WINMON", 2, 1, ReadWriteOneToClear, "Window Monitor">,
      Field<"SYNCRDY", 3, 1, ReadWriteOneToClear, "Synchronization Ready">,
    ], "Interrupt Flag Status and Clear">,
    Register<"STATUS", 0x19, 8, [
      Field<"SYNCBUSY", 7, 1, ReadOnly, "Synchronization Busy">,
    ], "Status">,
    Register<"RESULT", 0x1a, 16, [
      Field<"RESULT", 0, 16, ReadOnly, "Result Conversion Value">,
    ], "Result">,
    Register<"WINLT", 0x1c, 16, [
      Field<"WINLT", 0, 16, ReadWrite, "Window Lower Threshold">,
    ], "Window Monitor Lower Threshold">,
    Register<"WINUT", 0x20, 16, [
      Field<"WINUT", 0, 16, ReadWrite, "Window Upper Threshold">,
    ], "Window Monitor Upper Threshold">,
    Register<"GAINCORR", 0x24, 16, [
      Field<"GAINCORR", 0, 12, ReadWrite, "Gain Correction Value">,
    ], "Gain Correction">,
    Register<"OFFSETCORR", 0x26, 16, [
      Field<"OFFSETCORR", 0, 12, ReadWrite, "Offset Correction Value">,
    ], "Offset Correction">,
    Register<"CALIB", 0x28, 16, [
      Field<"LINEARITY_CAL", 0, 8, ReadWrite, "Linearity Calibration Value">,
      Field<"BIAS_CAL", 8, 3, ReadWrite, "Bias Calibration Value">,
    ], "Calibration">,
    Register<"DBGCTRL", 0x2a, 8, [
      Field<"DBGRUN", 0, 1, ReadWrite, "Debug Run">,
    ], "Debug Control">,
  ];
}

def ADC : PeripheralInstance<"ADC", 0x42004000, ADCPeripheral>;

#endif // _PERIPHERALS_ATSAMD21_ADC_TD
