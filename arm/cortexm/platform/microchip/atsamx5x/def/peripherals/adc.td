#ifndef _PERIPHERALS_ATSAMX5X_ADC_TD
#define _PERIPHERALS_ATSAMX5X_ADC_TD

include "base.td"

// Writes to the SyncedRegisters below are synchronized to the peripheral
// clock: SYNCBUSY reports the write in progress (datasheet "Write-Synchronized"
// property). Repeated and read-synchronized registers are not marked.
def ADCPeripheral : PeripheralType<"ADC", "Analog Digital Converter"> {
  let registers = [
    SyncedRegister<"CTRLA", 0x0, 16, WriteSync<"SYNCBUSY", "SWRST|ENABLE", false>, [
      Field<"SWRST", 0, 1, ReadWriteOneToSet, "Software Reset">,
      Field<"ENABLE", 1, 1, ReadWrite, "Enable">,
      Field<"DUALSEL", 3, 2, ReadWrite, "Dual Mode Trigger Selection", [
        Enum<"BOTH", 0, "Start event or software trigger will start a conversion on both ADCs">,
        Enum<"INTERLEAVE", 1, "START event or software trigger will alternatingly start a conversion on ADC0 and ADC1">,
      ]>,
      Field<"SLAVEEN", 5, 1, ReadWrite, "Slave Enable">,
      Field<"RUNSTDBY", 6, 1, ReadWrite, "Run in Standby">,
      Field<"ONDEMAND", 7, 1, ReadWrite, "On Demand Control">,
      Field<"PRESCALER", 8, 3, ReadWrite, "Prescaler Configuration", [
        Enum<"DIV2", 0, "Peripheral clock divided by 2">,
        Enum<"DIV4", 1, "Peripheral clock divided by 4">,
        Enum<"DIV8", 2, "Peripheral clock divided by 8">,
        Enum<"DIV16", 3, "Peripheral clock divided by 16">,
        Enum<"DIV32", 4, "Peripheral clock divided by 32">,
        Enum<"DIV64", 5, "Peripheral clock divided by 64">,
        Enum<"DIV128", 6, "Peripheral clock divided by 128">,
        Enum<"DIV256", 7, "Peripheral clock divided by 256">,
      ]>,
      Field<"R2R", 15, 1, ReadWrite, "Rail to Rail Operation Enable">,
    ], "Control A">,
    Register<"EVCTRL", 0x2, 8, [
      Field<"FLUSHEI", 0, 1, ReadWrite, "Flush Event Input Enable">,
      Field<"STARTEI", 1, 1, ReadWrite, "Start Conversion Event Input Enable">,
      Field<"FLUSHINV", 2, 1, ReadWrite, "Flush Event Invert Enable">,
      Field<"STARTINV", 3, 1, ReadWrite, "Start Conversion Event Invert Enable">,
      Field<"RESRDYEO", 4, 1, ReadWrite, "Result Ready Event Out">,
      Field<"WINMONEO", 5, 1, ReadWrite, "Window Monitor Event Out">,
    ], "Event Control">,
    Register<"DBGCTRL", 0x3, 8, [
      Field<"DBGRUN", 0, 1, ReadWrite, "Debug Run">,
    ], "Debug Control">,
    SyncedRegister<"INPUTCTRL", 0x4, 16, WriteSync<"SYNCBUSY", "INPUTCTRL", false>, [
      Field<"MUXPOS", 0, 5, ReadWrite, "Positive Mux Input Selection", [
        Enum<"AIN0", 0, "ADC AIN0 Pin">,
        Enum<"AIN1", 1, "ADC AIN1 Pin">,
        Enum<"AIN2", 2, "ADC AIN2 Pin">,
        Enum<"AIN3", 3, "ADC AIN3 Pin">,
        Enum<"AIN4", 4, "ADC AIN4 Pin">,
        Enum<"AIN5", 5, "ADC AIN5 Pin">,
        Enum<"AIN6", 6, "ADC AIN6 Pin">,
        Enum<"AIN7", 7, "ADC AIN7 Pin">,
        Enum<"AIN8", 8, "ADC AIN8 Pin">,
        Enum<"AIN9", 9, "ADC AIN9 Pin">,
        Enum<"AIN10", 10, "ADC AIN10 Pin">,
        Enum<"AIN11", 11, "ADC AIN11 Pin">,
        Enum<"AIN12", 12, "ADC AIN12 Pin">,
        Enum<"AIN13", 13, "ADC AIN13 Pin">,
        Enum<"AIN14", 14, "ADC AIN14 Pin">,
        Enum<"AIN15", 15, "ADC AIN15 Pin">,
        Enum<"AIN16", 16, "ADC AIN16 Pin">,
        Enum<"AIN17", 17, "ADC AIN17 Pin">,
        Enum<"AIN18", 18, "ADC AIN18 Pin">,
        Enum<"AIN19", 19, "ADC AIN19 Pin">,
        Enum<"AIN20", 20, "ADC AIN20 Pin">,
        Enum<"AIN21", 21, "ADC AIN21 Pin">,
        Enum<"AIN22", 22, "ADC AIN22 Pin">,
        Enum<"AIN23", 23, "ADC AIN23 Pin">,
        Enum<"SCALEDCOREVCC", 24, "1/4 Scaled Core Supply">,
        Enum<"SCALEDVBAT", 25, "1/4 Scaled VBAT Supply">,
        Enum<"SCALEDIOVCC", 26, "1/4 Scaled I/O Supply">,
        Enum<"BANDGAP", 27, "Bandgap Voltage">,
        Enum<"PTAT", 28, "Temperature Sensor">,
        Enum<"CTAT", 29, "Temperature Sensor">,
        Enum<"DAC", 30, "DAC Output">,
        Enum<"PTC", 31, "PTC output (only on ADC0)">,
      ]>,
      Field<"DIFFMODE", 7, 1, ReadWrite, "Differential Mode">,
      Field<"MUXNEG", 8, 5, ReadWrite, "Negative Mux Input Selection", [
        Enum<"AIN0", 0, "ADC AIN0 Pin">,
        Enum<"AIN1", 1, "ADC AIN1 Pin">,
        Enum<"AIN2", 2, "ADC AIN2 Pin">,
        Enum<"AIN3", 3, "ADC AIN3 Pin">,
        Enum<"AIN4", 4, "ADC AIN4 Pin">,
        Enum<"AIN5", 5, "ADC AIN5 Pin">,
        Enum<"AIN6", 6, "ADC AIN6 Pin">,
        Enum<"AIN7", 7, "ADC AIN7 Pin">,
        Enum<"GND", 24, "Internal Ground">,
      ]>,
      Field<"DSEQSTOP", 15, 1, ReadWrite, "Stop DMA Sequencing">,
    ], "Input Control">,
    SyncedRegister<"CTRLB", 0x6, 16, WriteSync<"SYNCBUSY", "CTRLB", false>, [
      Field<"LEFTADJ", 0, 1, ReadWrite, "Left-Adjusted Result">,
      Field<"FREERUN", 1, 1, ReadWrite, "Free Running Mode">,
      Field<"CORREN", 2, 1, ReadWrite, "Digital Correction Logic Enable">,
      Field<"RESSEL", 3, 2, ReadWrite, "Conversion Result Resolution", [
        Enum<"V_12BIT", 0, "12-bit result">,
        Enum<"V_16BIT", 1, "For averaging mode output">,
        Enum<"V_10BIT", 2, "10-bit result">,
        Enum<"V_8BIT", 3, "8-bit result">,
      ]>,
      Field<"WINMODE", 8, 3, ReadWrite, "Window Monitor Mode", [
        Enum<"DISABLE", 0, "No window mode (default)">,
        Enum<"MODE1", 1, "RESULT > WINLT">,
        Enum<"MODE2", 2, "RESULT < WINUT">,
        Enum<"MODE3", 3, "WINLT < RESULT < WINUT">,
        Enum<"MODE4", 4, "!(WINLT < RESULT < WINUT)">,
      ]>,
      Field<"WINSS", 11, 1, ReadWrite, "Window Single Sample">,
    ], "Control B">,
    SyncedRegister<"REFCTRL", 0x8, 8, WriteSync<"SYNCBUSY", "REFCTRL", false>, [
      Field<"REFSEL", 0, 4, ReadWrite, "Reference Selection", [
        Enum<"INTREF", 0, "Internal Bandgap Reference">,
        Enum<"INTVCC0", 2, "1/2 VDDANA">,
        Enum<"INTVCC1", 3, "VDDANA">,
        Enum<"AREFA", 4, "External Reference">,
        Enum<"AREFB", 5, "External Reference">,
        Enum<"AREFC", 6, "External Reference (only on ADC1)">,
      ]>,
      Field<"REFCOMP", 7, 1, ReadWrite, "Reference Buffer Offset Compensation Enable">,
    ], "Reference Control">,
    SyncedRegister<"AVGCTRL", 0xa, 8, WriteSync<"SYNCBUSY", "AVGCTRL", false>, [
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
    SyncedRegister<"SAMPCTRL", 0xb, 8, WriteSync<"SYNCBUSY", "SAMPCTRL", false>, [
      Field<"SAMPLEN", 0, 6, ReadWrite, "Sampling Time Length">,
      Field<"OFFCOMP", 7, 1, ReadWrite, "Comparator Offset Compensation Enable">,
    ], "Sample Time Control">,
    SyncedRegister<"WINLT", 0xc, 16, WriteSync<"SYNCBUSY", "WINLT", false>, [
      Field<"WINLT", 0, 16, ReadWrite, "Window Lower Threshold">,
    ], "Window Monitor Lower Threshold">,
    SyncedRegister<"WINUT", 0xe, 16, WriteSync<"SYNCBUSY", "WINUT", false>, [
      Field<"WINUT", 0, 16, ReadWrite, "Window Upper Threshold">,
    ], "Window Monitor Upper Threshold">,
    SyncedRegister<"GAINCORR", 0x10, 16, WriteSync<"SYNCBUSY", "GAINCORR", false>, [
      Field<"GAINCORR", 0, 12, ReadWrite, "Gain Correction Value">,
    ], "Gain Correction">,
    SyncedRegister<"OFFSETCORR", 0x12, 16, WriteSync<"SYNCBUSY", "OFFSETCORR", false>, [
      Field<"OFFSETCORR", 0, 12, ReadWrite, "Offset Correction Value">,
    ], "Offset Correction">,
    SyncedRegister<"SWTRIG", 0x14, 8, WriteSync<"SYNCBUSY", "SWTRIG", false>, [
      Field<"FLUSH", 0, 1, ReadWrite, "ADC Conversion Flush">,
      Field<"START", 1, 1, ReadWrite, "Start ADC Conversion">,
    ], "Software Trigger">,
    Register<"INTENCLR", 0x2c, 8, [
      Field<"RESRDY", 0, 1, ReadWriteOneToClear, "Result Ready Interrupt Disable">,
      Field<"OVERRUN", 1, 1, ReadWriteOneToClear, "Overrun Interrupt Disable">,
      Field<"WINMON", 2, 1, ReadWriteOneToClear, "Window Monitor Interrupt Disable">,
    ], "Interrupt Enable Clear">,
    Register<"INTENSET", 0x2d, 8, [
      Field<"RESRDY", 0, 1, ReadWriteOneToSet, "Result Ready Interrupt Enable">,
      Field<"OVERRUN", 1, 1, ReadWriteOneToSet, "Overrun Interrupt Enable">,
      Field<"WINMON", 2, 1, ReadWriteOneToSet, "Window Monitor Interrupt Enable">,
    ], "Interrupt Enable Set">,
    Register<"INTFLAG", 0x2e, 8, [
      Field<"RESRDY", 0, 1, ReadWriteOneToClear, "Result Ready Interrupt Flag">,
      Field<"OVERRUN", 1, 1, ReadWriteOneToClear, "Overrun Interrupt Flag">,
      Field<"WINMON", 2, 1, ReadWriteOneToClear, "Window Monitor Interrupt Flag">,
    ], "Interrupt Flag Status and Clear">,
    Register<"STATUS", 0x2f, 8, [
      Field<"ADCBUSY", 0, 1, ReadOnly, "ADC Busy Status">,
      Field<"WCC", 2, 6, ReadOnly, "Window Comparator Counter">,
    ], "Status">,
    Register<"SYNCBUSY", 0x30, 32, [
      Field<"SWRST", 0, 1, ReadOnly, "SWRST Synchronization Busy">,
      Field<"ENABLE", 1, 1, ReadOnly, "ENABLE Synchronization Busy">,
      Field<"INPUTCTRL", 2, 1, ReadOnly, "Input Control Synchronization Busy">,
      Field<"CTRLB", 3, 1, ReadOnly, "Control B Synchronization Busy">,
      Field<"REFCTRL", 4, 1, ReadOnly, "Reference Control Synchronization Busy">,
      Field<"AVGCTRL", 5, 1, ReadOnly, "Average Control Synchronization Busy">,
      Field<"SAMPCTRL", 6, 1, ReadOnly, "Sampling Time Control Synchronization Busy">,
      Field<"WINLT", 7, 1, ReadOnly, "Window Monitor Lower Threshold Synchronization Busy">,
      Field<"WINUT", 8, 1, ReadOnly, "Window Monitor Upper Threshold Synchronization Busy">,
      Field<"GAINCORR", 9, 1, ReadOnly, "Gain Correction Synchronization Busy">,
      Field<"OFFSETCORR", 10, 1, ReadOnly, "Offset Correction Synchronization Busy">,
      Field<"SWTRIG", 11, 1, ReadOnly, "Software Trigger Synchronization Busy">,
    ], "Synchronization Busy">,
    Register<"DSEQDATA", 0x34, 32, [
      Field<"DATA", 0, 32, WriteOnly, "DMA Sequential Data">,
    ], "DMA Sequencial Data">,
    Register<"DSEQCTRL", 0x38, 32, [
      Field<"INPUTCTRL", 0, 1, ReadWrite, "Input Control">,
      Field<"CTRLB", 1, 1, ReadWrite, "Control B">,
      Field<"REFCTRL", 2, 1, ReadWrite, "Reference Control">,
      Field<"AVGCTRL", 3, 1, ReadWrite, "Average Control">,
      Field<"SAMPCTRL", 4, 1, ReadWrite, "Sampling Time Control">,
      Field<"WINLT", 5, 1, ReadWrite, "Window Monitor Lower Threshold">,
      Field<"WINUT", 6, 1, ReadWrite, "Window Monitor Upper Threshold">,
      Field<"GAINCORR", 7, 1, ReadWrite, "Gain Correction">,
      Field<"OFFSETCORR", 8, 1, ReadWrite, "Offset Correction">,
      Field<"AUTOSTART", 31, 1, ReadWrite, "ADC Auto-Start Conversion">,
    ], "DMA Sequential Control">,
    Register<"DSEQSTAT", 0x3c, 32, [
      Field<"INPUTCTRL", 0, 1, ReadOnly, "Input Control">,
      Field<"CTRLB", 1, 1, ReadOnly, "Control B">,
      Field<"REFCTRL", 2, 1, ReadOnly, "Reference Control">,
      Field<"AVGCTRL", 3, 1, ReadOnly, "Average Control">,
      Field<"SAMPCTRL", 4, 1, ReadOnly, "Sampling Time Control">,
      Field<"WINLT", 5, 1, ReadOnly, "Window Monitor Lower Threshold">,
      Field<"WINUT", 6, 1, ReadOnly, "Window Monitor Upper Threshold">,
      Field<"GAINCORR", 7, 1, ReadOnly, "Gain Correction">,
      Field<"OFFSETCORR", 8, 1, ReadOnly, "Offset Correction">,
      Field<"BUSY", 31, 1, ReadOnly, "DMA Sequencing Busy">,
    ], "DMA Sequencial Status">,
    Register<"RESULT", 0x40, 16, [
      Field<"RESULT", 0, 16, ReadOnly, "Result Conversion Value">,
    ], "Result Conversion Value">,
    Register<"RESS", 0x44, 16, [
      Field<"RESS", 0, 16, ReadOnly, "Last ADC conversion result">,
    ], "Last Sample Result">,
    Register<"CALIB", 0x48, 16, [
      Field<"BIASCOMP", 0, 3, ReadWrite, "Bias Comparator Scaling">,
      Field<"BIASR2R", 4, 3, ReadWrite, "Bias R2R Ampli scaling">,
      Field<"BIASREFBUF", 8, 3, ReadWrite, "Bias Reference Buffer Scaling">,
    ], "Calibration">,
  ];
}

def ADC0 : PeripheralInstance<"ADC0", 0x43001c00, ADCPeripheral>;
def ADC1 : PeripheralInstance<"ADC1", 0x43002000, ADCPeripheral>;
def ADCGroup : PeripheralGroup<[ ADC0, ADC1 ]>;

#endif // _PERIPHERALS_ATSAMX5X_ADC_TD
