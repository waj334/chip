#ifndef _PERIPHERALS_TSC_TD
#define _PERIPHERALS_TSC_TD

include "base.td"

def TSCPeripheral : PeripheralType<"TSC", "Touch Screen Controller"> {
  let accessWidth = 32;
  let registers = [
    Register<"BASIC_SETTING", 0x0, 32, [
      Field<"AUTO_MEASURE", 0, 1, ReadWrite, "Auto Measure", [
        Enum<"AUTO_MEASURE_0", 0, "Disable Auto Measure">,
        Enum<"AUTO_MEASURE_1", 1, "Auto Measure">,
      ]>,
      Field<"_4_5_WIRE", 4, 1, ReadWrite, "4/5 Wire detection", [
        Enum<"4_5_WIRE_0", 0, "4-Wire Detection Mode">,
        Enum<"4_5_WIRE_1", 1, "5-Wire Detection Mode">,
      ]>,
      Field<"MEASURE_DELAY_TIME", 8, 24, ReadWrite, "Measure Delay Time">,
    ], "no description available">,
    Register<"PRE_CHARGE_TIME", 0x10, 32, [
      Field<"PRE_CHARGE_TIME", 0, 32, ReadWrite, "Before detection, the top screen needs some time before being pulled up to a high voltage.">,
    ], "no description available">,
    Register<"FLOW_CONTROL", 0x20, 32, [
      Field<"SW_RST", 0, 1, ReadWrite, "Soft Reset">,
      Field<"START_MEASURE", 4, 1, ReadWrite, "Start Measure", [
        Enum<"START_MEASURE_0", 0, "Do not start measure for now">,
        Enum<"START_MEASURE_1", 1, "Start measure the X/Y coordinate value">,
      ]>,
      Field<"DROP_MEASURE", 8, 1, ReadWrite, "Drop Measure", [
        Enum<"DROP_MEASURE_0", 0, "Do not drop measure for now">,
        Enum<"DROP_MEASURE_1", 1, "Drop the measure and controller return to idle status">,
      ]>,
      Field<"START_SENSE", 12, 1, ReadWrite, "Start Sense", [
        Enum<"START_SENSE_0", 0, "Stay at idle status">,
        Enum<"START_SENSE_1", 1, "Start sense detection and (if auto_measure set to 1) measure after detect a touch">,
      ]>,
      Field<"DISABLE", 16, 1, ReadWrite, "This bit is for SW disable registers", [
        Enum<"DISABLE_0", 0, "Leave HW state machine control">,
        Enum<"DISABLE_1", 1, "SW set to idle status">,
      ]>,
    ], "Flow Control">,
    Register<"MEASEURE_VALUE", 0x30, 32, [
      Field<"Y_VALUE", 0, 12, Read, "Y Value">,
      Field<"X_VALUE", 16, 12, Read, "X Value">,
    ], "Measure Value">,
    Register<"INT_EN", 0x40, 32, [
      Field<"MEASURE_INT_EN", 0, 1, ReadWrite, "Measure Interrupt Enable", [
        Enum<"MEASURE_INT_EN_0", 0, "Disable measure interrupt">,
        Enum<"MEASURE_INT_EN_1", 1, "Enable measure interrupt">,
      ]>,
      Field<"DETECT_INT_EN", 4, 1, ReadWrite, "Detect Interrupt Enable", [
        Enum<"DETECT_INT_EN_0", 0, "Disable detect interrupt">,
        Enum<"DETECT_INT_EN_1", 1, "Enable detect interrupt">,
      ]>,
      Field<"IDLE_SW_INT_EN", 12, 1, ReadWrite, "Idle Software Interrupt Enable", [
        Enum<"IDLE_SW_INT_EN_0", 0, "Disable idle software interrupt">,
        Enum<"IDLE_SW_INT_EN_1", 1, "Enable idle software interrupt">,
      ]>,
    ], "Interrupt Enable">,
    Register<"INT_SIG_EN", 0x50, 32, [
      Field<"MEASURE_SIG_EN", 0, 1, ReadWrite, "Measure Signal Enable">,
      Field<"DETECT_SIG_EN", 4, 1, ReadWrite, "Detect Signal Enable", [
        Enum<"DETECT_SIG_EN_0", 0, "Disable detect signal">,
        Enum<"DETECT_SIG_EN_1", 1, "Enable detect signal">,
      ]>,
      Field<"VALID_SIG_EN", 8, 1, ReadWrite, "Valid Signal Enable", [
        Enum<"VALID_SIG_EN_0", 0, "Disable valid signal">,
        Enum<"VALID_SIG_EN_1", 1, "Enable valid signal">,
      ]>,
      Field<"IDLE_SW_SIG_EN", 12, 1, ReadWrite, "Idle Software Signal Enable", [
        Enum<"IDLE_SW_SIG_EN_0", 0, "Disable idle software signal">,
        Enum<"IDLE_SW_SIG_EN_1", 1, "Enable idle software signal">,
      ]>,
    ], "Interrupt Signal Enable">,
    Register<"INT_STATUS", 0x60, 32, [
      Field<"MEASURE", 0, 1, ReadWrite, "Measure Signal", [
        Enum<"MEASURE_0", 0, "Does not exist a measure signal">,
        Enum<"MEASURE_1", 1, "Exist a measure signal">,
      ]>,
      Field<"DETECT", 4, 1, ReadWrite, "Detect Signal", [
        Enum<"DETECT_0", 0, "Does not exist a detect signal">,
        Enum<"DETECT_1", 1, "Exist detect signal">,
      ]>,
      Field<"VALID", 8, 1, ReadWrite, "Valid Signal", [
        Enum<"VALID_0", 0, "There is no touch detected after measurement, indicates that the measured value is not valid">,
        Enum<"VALID_1", 1, "There is touch detection after measurement, indicates that the measure is valid">,
      ]>,
      Field<"IDLE_SW", 12, 1, ReadWrite, "Idle Software", [
        Enum<"IDLE_SW_0", 0, "Haven't return to idle status">,
        Enum<"IDLE_SW_1", 1, "Already return to idle status">,
      ]>,
    ], "Intterrupt Status">,
    Register<"DEBUG_MODE", 0x70, 32, [
      Field<"ADC_CONV_VALUE", 0, 12, Read, "ADC Conversion Value">,
      Field<"ADC_COCO", 12, 1, Read, "ADC COCO Signal">,
      Field<"EXT_HWTS", 16, 5, ReadWrite, "Hardware Trigger Select Signal">,
      Field<"TRIGGER", 24, 1, ReadWrite, "Trigger", [
        Enum<"TRIGGER_0", 0, "No hardware trigger signal">,
        Enum<"TRIGGER_1", 1, "Hardware trigger signal, the signal must last at least 1 ips clock period">,
      ]>,
      Field<"ADC_COCO_CLEAR", 25, 1, ReadWrite, "ADC Coco Clear", [
        Enum<"ADC_COCO_CLEAR_0", 0, "No ADC COCO clear">,
        Enum<"ADC_COCO_CLEAR_1", 1, "Set ADC COCO clear">,
      ]>,
      Field<"ADC_COCO_CLEAR_DISABLE", 26, 1, ReadWrite, "ADC COCO Clear Disable", [
        Enum<"ADC_COCO_CLEAR_DISABLE_0", 0, "Allow TSC hardware generates ADC COCO clear">,
        Enum<"ADC_COCO_CLEAR_DISABLE_1", 1, "Prevent TSC from generate ADC COCO clear signal">,
      ]>,
      Field<"DEBUG_EN", 28, 1, ReadWrite, "Debug Enable", [
        Enum<"DEBUG_EN_0", 0, "Enable debug mode">,
        Enum<"DEBUG_EN_1", 1, "Disable debug mode">,
      ]>,
    ], "no description available">,
    Register<"DEBUG_MODE2", 0x80, 32, [
      Field<"XPUL_PULL_DOWN", 0, 1, ReadWrite, "XPUL Wire Pull Down Switch", [
        Enum<"XPUL_PULL_DOWN_0", 0, "Close the switch">,
        Enum<"XPUL_PULL_DOWN_1", 1, "Open up the switch">,
      ]>,
      Field<"XPUL_PULL_UP", 1, 1, ReadWrite, "XPUL Wire Pull Up Switch", [
        Enum<"XPUL_PULL_UP_0", 0, "Close the switch">,
        Enum<"XPUL_PULL_UP_1", 1, "Open up the switch">,
      ]>,
      Field<"XPUL_200K_PULL_UP", 2, 1, ReadWrite, "XPUL Wire 200K Pull Up Switch", [
        Enum<"XPUL_200K_PULL_UP_0", 0, "Close the switch">,
        Enum<"XPUL_200K_PULL_UP_1", 1, "Open up the switch">,
      ]>,
      Field<"XNUR_PULL_DOWN", 3, 1, ReadWrite, "XNUR Wire Pull Down Switch", [
        Enum<"XNUR_PULL_DOWN_0", 0, "Close the switch">,
        Enum<"XNUR_PULL_DOWN_1", 1, "Open up the switch">,
      ]>,
      Field<"XNUR_PULL_UP", 4, 1, ReadWrite, "XNUR Wire Pull Up Switch", [
        Enum<"XNUR_PULL_UP_0", 0, "Close the switch">,
        Enum<"XNUR_PULL_UP_1", 1, "Open up the switch">,
      ]>,
      Field<"XNUR_200K_PULL_UP", 5, 1, ReadWrite, "XNUR Wire 200K Pull Up Switch", [
        Enum<"XNUR_200K_PULL_UP_0", 0, "Close the switch">,
        Enum<"XNUR_200K_PULL_UP_1", 1, "Open up the switch">,
      ]>,
      Field<"YPLL_PULL_DOWN", 6, 1, ReadWrite, "YPLL Wire Pull Down Switch", [
        Enum<"YPLL_PULL_DOWN_0", 0, "Close the switch">,
        Enum<"YPLL_PULL_DOWN_1", 1, "Open up the switch">,
      ]>,
      Field<"YPLL_PULL_UP", 7, 1, ReadWrite, "YPLL Wire Pull Up Switch", [
        Enum<"YPLL_PULL_UP_0", 0, "Close the switch">,
        Enum<"YPLL_PULL_UP_1", 1, "Open the switch">,
      ]>,
      Field<"YPLL_200K_PULL_UP", 8, 1, ReadWrite, "YPLL Wire 200K Pull Up Switch", [
        Enum<"YPLL_200K_PULL_UP_0", 0, "Close the switch">,
        Enum<"YPLL_200K_PULL_UP_1", 1, "Open up the switch">,
      ]>,
      Field<"YNLR_PULL_DOWN", 9, 1, ReadWrite, "YNLR Wire Pull Down Switch", [
        Enum<"YNLR_PULL_DOWN_0", 0, "Close the switch">,
        Enum<"YNLR_PULL_DOWN_1", 1, "Open up the switch">,
      ]>,
      Field<"YNLR_PULL_UP", 10, 1, ReadWrite, "YNLR Wire Pull Up Switch", [
        Enum<"YNLR_PULL_UP_0", 0, "Close the switch">,
        Enum<"YNLR_PULL_UP_1", 1, "Open up the switch">,
      ]>,
      Field<"YNLR_200K_PULL_UP", 11, 1, ReadWrite, "YNLR Wire 200K Pull Up Switch", [
        Enum<"YNLR_200K_PULL_UP_0", 0, "Close the switch">,
        Enum<"YNLR_200K_PULL_UP_1", 1, "Open up the switch">,
      ]>,
      Field<"WIPER_PULL_DOWN", 12, 1, ReadWrite, "Wiper Wire Pull Down Switch", [
        Enum<"WIPER_PULL_DOWN_0", 0, "Close the switch">,
        Enum<"WIPER_PULL_DOWN_1", 1, "Open up the switch">,
      ]>,
      Field<"WIPER_PULL_UP", 13, 1, ReadWrite, "Wiper Wire Pull Up Switch", [
        Enum<"WIPER_PULL_UP_0", 0, "Close the switch">,
        Enum<"WIPER_PULL_UP_1", 1, "Open up the switch">,
      ]>,
      Field<"WIPER_200K_PULL_UP", 14, 1, ReadWrite, "Wiper Wire 200K Pull Up Switch", [
        Enum<"WIPER_200K_PULL_UP_0", 0, "Close the switch">,
        Enum<"WIPER_200K_PULL_UP_1", 1, "Open up the switch">,
      ]>,
      Field<"DETECT_FOUR_WIRE", 16, 1, Read, "Detect Four Wire", [
        Enum<"DETECT_FOUR_WIRE_0", 0, "No detect signal">,
        Enum<"DETECT_FOUR_WIRE_1", 1, "Yes, there is a detect on the touch screen.">,
      ]>,
      Field<"DETECT_FIVE_WIRE", 17, 1, Read, "Detect Five Wire", [
        Enum<"DETECT_FIVE_WIRE_0", 0, "No detect signal">,
        Enum<"DETECT_FIVE_WIRE_1", 1, "Yes, there is a detect on the touch screen.">,
      ]>,
      Field<"STATE_MACHINE", 20, 3, Read, "State Machine", [
        Enum<"STATE_MACHINE_0", 0, "Idle">,
        Enum<"STATE_MACHINE_1", 1, "Pre-charge">,
        Enum<"STATE_MACHINE_2", 2, "Detect">,
        Enum<"STATE_MACHINE_3", 3, "X-measure">,
        Enum<"STATE_MACHINE_4", 4, "Y-measure">,
        Enum<"STATE_MACHINE_5", 5, "Pre-charge">,
        Enum<"STATE_MACHINE_6", 6, "Detect">,
      ]>,
      Field<"INTERMEDIATE", 23, 1, Read, "Intermediate State", [
        Enum<"INTERMEDIATE_0", 0, "Not in intermedia">,
        Enum<"INTERMEDIATE_1", 1, "Intermedia">,
      ]>,
      Field<"DETECT_ENABLE_FOUR_WIRE", 24, 1, ReadWrite, "Detect Enable Four Wire", [
        Enum<"DETECT_ENABLE_FOUR_WIRE_0", 0, "Do not read four wire detect value, read default value from analogue">,
        Enum<"DETECT_ENABLE_FOUR_WIRE_1", 1, "Read four wire detect status from analogue">,
      ]>,
      Field<"DETECT_ENABLE_FIVE_WIRE", 28, 1, ReadWrite, "Detect Enable Five Wire", [
        Enum<"DETECT_ENABLE_FIVE_WIRE_0", 0, "Do not read five wire detect value, read default value from analogue">,
        Enum<"DETECT_ENABLE_FIVE_WIRE_1", 1, "Read five wire detect status from analogue">,
      ]>,
      Field<"DE_GLITCH", 29, 2, Read, "This field indicates glitch threshold", [
        Enum<"DE_GLITCH_0", 0, "Normal function: 0x1fff ipg clock cycles; Low power mode: 0x9 low power clock cycles">,
        Enum<"DE_GLITCH_1", 1, "Normal function: 0xfff ipg clock cycles; Low power mode: :0x7 low power clock cycles">,
        Enum<"DE_GLITCH_2", 2, "Normal function: 0x7ff ipg clock cycles; Low power mode:0x5 low power clock cycles">,
        Enum<"DE_GLITCH_3", 3, "Normal function: 0x3 ipg clock cycles; Low power mode:0x3 low power clock cycles">,
      ]>,
    ], "no description available">,
  ];
}

class TSCInstance<string Name, int Base> : PeripheralInstance<Name, Base, TSCPeripheral>;
def TSC : TSCInstance<"TSC", 0x400e0000>;

#endif // _PERIPHERALS_TSC_TD
