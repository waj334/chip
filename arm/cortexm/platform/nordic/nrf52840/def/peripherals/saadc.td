#ifndef _PERIPHERALS_SAADC_TD
#define _PERIPHERALS_SAADC_TD

include "base.td"

def SAADC_EVENTS_CHPeripheral : PeripheralType<"EVENTS_CH", "Peripheral events."> {
  let accessWidth = 32;
  let size = 0x8;
  let registers = [
    Register<"LIMITH", 0x0, 32, [
      Field<"LIMITH", 0, 1, ReadWrite, "Last result is equal or above CH[n].LIMIT.HIGH", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Description cluster: Last result is equal or above CH[n].LIMIT.HIGH">,
    Register<"LIMITL", 0x4, 32, [
      Field<"LIMITL", 0, 1, ReadWrite, "Last result is equal or below CH[n].LIMIT.LOW", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Description cluster: Last result is equal or below CH[n].LIMIT.LOW">,
  ];
}

def SAADC_CHPeripheral : PeripheralType<"CH", "Unspecified"> {
  let accessWidth = 32;
  let size = 0x10;
  let registers = [
    Register<"PSELP", 0x0, 32, [
      Field<"PSELP", 0, 5, ReadWrite, "Analog positive input channel", [
        Enum<"NC", 0, "Not connected">,
        Enum<"AnalogInput0", 1, "AIN0">,
        Enum<"AnalogInput1", 2, "AIN1">,
        Enum<"AnalogInput2", 3, "AIN2">,
        Enum<"AnalogInput3", 4, "AIN3">,
        Enum<"AnalogInput4", 5, "AIN4">,
        Enum<"AnalogInput5", 6, "AIN5">,
        Enum<"AnalogInput6", 7, "AIN6">,
        Enum<"AnalogInput7", 8, "AIN7">,
        Enum<"VDD", 9, "VDD">,
        Enum<"VDDHDIV5", 13, "VDDH/5">,
      ]>,
    ], "Description cluster: Input positive pin selection for CH[n]">,
    Register<"PSELN", 0x4, 32, [
      Field<"PSELN", 0, 5, ReadWrite, "Analog negative input, enables differential channel", [
        Enum<"NC", 0, "Not connected">,
        Enum<"AnalogInput0", 1, "AIN0">,
        Enum<"AnalogInput1", 2, "AIN1">,
        Enum<"AnalogInput2", 3, "AIN2">,
        Enum<"AnalogInput3", 4, "AIN3">,
        Enum<"AnalogInput4", 5, "AIN4">,
        Enum<"AnalogInput5", 6, "AIN5">,
        Enum<"AnalogInput6", 7, "AIN6">,
        Enum<"AnalogInput7", 8, "AIN7">,
        Enum<"VDD", 9, "VDD">,
        Enum<"VDDHDIV5", 13, "VDDH/5">,
      ]>,
    ], "Description cluster: Input negative pin selection for CH[n]">,
    Register<"CONFIG", 0x8, 32, [
      Field<"RESP", 0, 2, ReadWrite, "Positive channel resistor control", [
        Enum<"Bypass", 0, "Bypass resistor ladder">,
        Enum<"Pulldown", 1, "Pull-down to GND">,
        Enum<"Pullup", 2, "Pull-up to VDD">,
        Enum<"VDD1_2", 3, "Set input at VDD/2">,
      ]>,
      Field<"RESN", 4, 2, ReadWrite, "Negative channel resistor control", [
        Enum<"Bypass", 0, "Bypass resistor ladder">,
        Enum<"Pulldown", 1, "Pull-down to GND">,
        Enum<"Pullup", 2, "Pull-up to VDD">,
        Enum<"VDD1_2", 3, "Set input at VDD/2">,
      ]>,
      Field<"GAIN", 8, 3, ReadWrite, "Gain control", [
        Enum<"Gain1_6", 0, "1/6">,
        Enum<"Gain1_5", 1, "1/5">,
        Enum<"Gain1_4", 2, "1/4">,
        Enum<"Gain1_3", 3, "1/3">,
        Enum<"Gain1_2", 4, "1/2">,
        Enum<"Gain1", 5, "1">,
        Enum<"Gain2", 6, "2">,
        Enum<"Gain4", 7, "4">,
      ]>,
      Field<"REFSEL", 12, 1, ReadWrite, "Reference control", [
        Enum<"Internal", 0, "Internal reference (0.6 V)">,
        Enum<"VDD1_4", 1, "VDD/4 as reference">,
      ]>,
      Field<"TACQ", 16, 3, ReadWrite, "Acquisition time, the time the SAADC uses to sample the input voltage", [
        Enum<"3us", 0, "3 us">,
        Enum<"5us", 1, "5 us">,
        Enum<"10us", 2, "10 us">,
        Enum<"15us", 3, "15 us">,
        Enum<"20us", 4, "20 us">,
        Enum<"40us", 5, "40 us">,
      ]>,
      Field<"MODE", 20, 1, ReadWrite, "Enable differential mode", [
        Enum<"SE", 0, "Single-ended, PSELN will be ignored, negative input to SAADC shorted to GND">,
        Enum<"Diff", 1, "Differential">,
      ]>,
      Field<"BURST", 24, 1, ReadWrite, "Enable burst mode", [
        Enum<"Disabled", 0, "Burst mode is disabled (normal operation)">,
        Enum<"Enabled", 1, "Burst mode is enabled. SAADC takes 2^OVERSAMPLE number of samples as fast as it can, and sends the average to Data RAM.">,
      ]>,
    ], "Description cluster: Input configuration for CH[n]">,
    Register<"LIMIT", 0xc, 32, [
      Field<"LOW", 0, 16, ReadWrite, "Low level limit">,
      Field<"HIGH", 16, 16, ReadWrite, "High level limit">,
    ], "Description cluster: High/low limits for event monitoring of a channel">,
  ];
}

def SAADC_RESULTPeripheral : PeripheralType<"RESULT", "RESULT EasyDMA channel"> {
  let accessWidth = 32;
  let registers = [
    Register<"PTR", 0x0, 32, [
      Field<"PTR", 0, 32, ReadWrite, "Data pointer">,
    ], "Data pointer">,
    Register<"MAXCNT", 0x4, 32, [
      Field<"MAXCNT", 0, 15, ReadWrite, "Maximum number of 16-bit samples to be written to output RAM buffer">,
    ], "Maximum number of 16-bit samples to be written to output RAM buffer">,
    Register<"AMOUNT", 0x8, 32, [
      Field<"AMOUNT", 0, 15, Read, "Number of 16-bit samples written to output RAM buffer since the previous START task. This register can be read after an END or STOPPED event.">,
    ], "Number of 16-bit samples written to output RAM buffer since the previous START task">,
  ];
}

def SAADCPeripheral : PeripheralType<"SAADC", "Successive approximation register (SAR) analog-to-digital converter"> {
  let accessWidth = 32;
  let subgroups = [
    PeripheralSubgroup<"EVENTS_CH", 0x118, 8, SAADC_EVENTS_CHPeripheral, 8>,
    PeripheralSubgroup<"CH", 0x510, 8, SAADC_CHPeripheral, 16>,
    PeripheralSubgroup<"RESULT", 0x62c, 1, SAADC_RESULTPeripheral, 0>,
  ];
  let registers = [
    Register<"TASKS_START", 0x0, 32, [
      Field<"TASKS_START", 0, 1, Write, "Starts the SAADC and prepares the result buffer in RAM", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Starts the SAADC and prepares the result buffer in RAM">,
    Register<"TASKS_SAMPLE", 0x4, 32, [
      Field<"TASKS_SAMPLE", 0, 1, Write, "Takes one SAADC sample", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Takes one SAADC sample">,
    Register<"TASKS_STOP", 0x8, 32, [
      Field<"TASKS_STOP", 0, 1, Write, "Stops the SAADC and terminates all on-going conversions", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Stops the SAADC and terminates all on-going conversions">,
    Register<"TASKS_CALIBRATEOFFSET", 0xc, 32, [
      Field<"TASKS_CALIBRATEOFFSET", 0, 1, Write, "Starts offset auto-calibration", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Starts offset auto-calibration">,
    Register<"EVENTS_STARTED", 0x100, 32, [
      Field<"EVENTS_STARTED", 0, 1, ReadWrite, "The SAADC has started", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "The SAADC has started">,
    Register<"EVENTS_END", 0x104, 32, [
      Field<"EVENTS_END", 0, 1, ReadWrite, "The SAADC has filled up the result buffer", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "The SAADC has filled up the result buffer">,
    Register<"EVENTS_DONE", 0x108, 32, [
      Field<"EVENTS_DONE", 0, 1, ReadWrite, "A conversion task has been completed. Depending on the configuration, multiple conversions might be needed for a result to be transferred to RAM.", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "A conversion task has been completed. Depending on the configuration, multiple conversions might be needed for a result to be transferred to RAM.">,
    Register<"EVENTS_RESULTDONE", 0x10c, 32, [
      Field<"EVENTS_RESULTDONE", 0, 1, ReadWrite, "Result ready for transfer to RAM", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Result ready for transfer to RAM">,
    Register<"EVENTS_CALIBRATEDONE", 0x110, 32, [
      Field<"EVENTS_CALIBRATEDONE", 0, 1, ReadWrite, "Calibration is complete", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Calibration is complete">,
    Register<"EVENTS_STOPPED", 0x114, 32, [
      Field<"EVENTS_STOPPED", 0, 1, ReadWrite, "The SAADC has stopped", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "The SAADC has stopped">,
    Register<"INTEN", 0x300, 32, [
      Field<"STARTED", 0, 1, ReadWrite, "Enable or disable interrupt for event STARTED", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"END", 1, 1, ReadWrite, "Enable or disable interrupt for event END", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"DONE", 2, 1, ReadWrite, "Enable or disable interrupt for event DONE", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"RESULTDONE", 3, 1, ReadWrite, "Enable or disable interrupt for event RESULTDONE", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"CALIBRATEDONE", 4, 1, ReadWrite, "Enable or disable interrupt for event CALIBRATEDONE", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"STOPPED", 5, 1, ReadWrite, "Enable or disable interrupt for event STOPPED", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"CH0LIMITH", 6, 1, ReadWrite, "Enable or disable interrupt for event CH0LIMITH", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"CH0LIMITL", 7, 1, ReadWrite, "Enable or disable interrupt for event CH0LIMITL", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"CH1LIMITH", 8, 1, ReadWrite, "Enable or disable interrupt for event CH1LIMITH", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"CH1LIMITL", 9, 1, ReadWrite, "Enable or disable interrupt for event CH1LIMITL", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"CH2LIMITH", 10, 1, ReadWrite, "Enable or disable interrupt for event CH2LIMITH", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"CH2LIMITL", 11, 1, ReadWrite, "Enable or disable interrupt for event CH2LIMITL", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"CH3LIMITH", 12, 1, ReadWrite, "Enable or disable interrupt for event CH3LIMITH", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"CH3LIMITL", 13, 1, ReadWrite, "Enable or disable interrupt for event CH3LIMITL", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"CH4LIMITH", 14, 1, ReadWrite, "Enable or disable interrupt for event CH4LIMITH", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"CH4LIMITL", 15, 1, ReadWrite, "Enable or disable interrupt for event CH4LIMITL", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"CH5LIMITH", 16, 1, ReadWrite, "Enable or disable interrupt for event CH5LIMITH", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"CH5LIMITL", 17, 1, ReadWrite, "Enable or disable interrupt for event CH5LIMITL", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"CH6LIMITH", 18, 1, ReadWrite, "Enable or disable interrupt for event CH6LIMITH", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"CH6LIMITL", 19, 1, ReadWrite, "Enable or disable interrupt for event CH6LIMITL", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"CH7LIMITH", 20, 1, ReadWrite, "Enable or disable interrupt for event CH7LIMITH", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"CH7LIMITL", 21, 1, ReadWrite, "Enable or disable interrupt for event CH7LIMITL", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
    ], "Enable or disable interrupt">,
    Register<"INTENSET", 0x304, 32, [
      Field<"STARTED", 0, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event STARTED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"END", 1, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event END", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"DONE", 2, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event DONE", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"RESULTDONE", 3, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event RESULTDONE", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"CALIBRATEDONE", 4, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event CALIBRATEDONE", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"STOPPED", 5, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event STOPPED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"CH0LIMITH", 6, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event CH0LIMITH", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"CH0LIMITL", 7, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event CH0LIMITL", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"CH1LIMITH", 8, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event CH1LIMITH", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"CH1LIMITL", 9, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event CH1LIMITL", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"CH2LIMITH", 10, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event CH2LIMITH", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"CH2LIMITL", 11, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event CH2LIMITL", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"CH3LIMITH", 12, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event CH3LIMITH", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"CH3LIMITL", 13, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event CH3LIMITL", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"CH4LIMITH", 14, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event CH4LIMITH", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"CH4LIMITL", 15, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event CH4LIMITL", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"CH5LIMITH", 16, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event CH5LIMITH", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"CH5LIMITL", 17, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event CH5LIMITL", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"CH6LIMITH", 18, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event CH6LIMITH", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"CH6LIMITL", 19, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event CH6LIMITL", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"CH7LIMITH", 20, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event CH7LIMITH", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"CH7LIMITL", 21, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event CH7LIMITL", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
    ], "Enable interrupt">,
    Register<"INTENCLR", 0x308, 32, [
      Field<"STARTED", 0, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event STARTED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"END", 1, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event END", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"DONE", 2, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event DONE", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"RESULTDONE", 3, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event RESULTDONE", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"CALIBRATEDONE", 4, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event CALIBRATEDONE", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"STOPPED", 5, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event STOPPED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"CH0LIMITH", 6, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event CH0LIMITH", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"CH0LIMITL", 7, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event CH0LIMITL", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"CH1LIMITH", 8, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event CH1LIMITH", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"CH1LIMITL", 9, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event CH1LIMITL", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"CH2LIMITH", 10, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event CH2LIMITH", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"CH2LIMITL", 11, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event CH2LIMITL", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"CH3LIMITH", 12, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event CH3LIMITH", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"CH3LIMITL", 13, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event CH3LIMITL", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"CH4LIMITH", 14, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event CH4LIMITH", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"CH4LIMITL", 15, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event CH4LIMITL", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"CH5LIMITH", 16, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event CH5LIMITH", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"CH5LIMITL", 17, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event CH5LIMITL", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"CH6LIMITH", 18, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event CH6LIMITH", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"CH6LIMITL", 19, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event CH6LIMITL", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"CH7LIMITH", 20, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event CH7LIMITH", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"CH7LIMITL", 21, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event CH7LIMITL", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
    ], "Disable interrupt">,
    Register<"STATUS", 0x400, 32, [
      Field<"STATUS", 0, 1, Read, "Status", [
        Enum<"Ready", 0, "SAADC is ready. No on-going conversions.">,
        Enum<"Busy", 1, "SAADC is busy. Conversion in progress.">,
      ]>,
    ], "Status">,
    Register<"ENABLE", 0x500, 32, [
      Field<"ENABLE", 0, 1, ReadWrite, "Enable or disable SAADC", [
        Enum<"Disabled", 0, "Disable SAADC">,
        Enum<"Enabled", 1, "Enable SAADC">,
      ]>,
    ], "Enable or disable SAADC">,
    Register<"RESOLUTION", 0x5f0, 32, [
      Field<"VAL", 0, 3, ReadWrite, "Set the resolution", [
        Enum<"8bit", 0, "8 bits">,
        Enum<"10bit", 1, "10 bits">,
        Enum<"12bit", 2, "12 bits">,
        Enum<"14bit", 3, "14 bits">,
      ]>,
    ], "Resolution configuration">,
    Register<"OVERSAMPLE", 0x5f4, 32, [
      Field<"OVERSAMPLE", 0, 4, ReadWrite, "Oversample control", [
        Enum<"Bypass", 0, "Bypass oversampling">,
        Enum<"Over2x", 1, "Oversample 2x">,
        Enum<"Over4x", 2, "Oversample 4x">,
        Enum<"Over8x", 3, "Oversample 8x">,
        Enum<"Over16x", 4, "Oversample 16x">,
        Enum<"Over32x", 5, "Oversample 32x">,
        Enum<"Over64x", 6, "Oversample 64x">,
        Enum<"Over128x", 7, "Oversample 128x">,
        Enum<"Over256x", 8, "Oversample 256x">,
      ]>,
    ], "Oversampling configuration. The RESOLUTION is applied before averaging, thus for high OVERSAMPLE a higher RESOLUTION should be used.">,
    Register<"SAMPLERATE", 0x5f8, 32, [
      Field<"CC", 0, 11, ReadWrite, "Capture and compare value. Sample rate is 16 MHz/CC">,
      Field<"MODE", 12, 1, ReadWrite, "Select mode for sample rate control", [
        Enum<"Task", 0, "Rate is controlled from SAMPLE task">,
        Enum<"Timers", 1, "Rate is controlled from local timer (use CC to control the rate)">,
      ]>,
    ], "Controls normal or continuous sample rate">,
  ];
}

class SAADCInstance<string Name, int Base> : PeripheralInstance<Name, Base, SAADCPeripheral>;
def SAADC : SAADCInstance<"SAADC", 0x40007000>;

#endif // _PERIPHERALS_SAADC_TD
