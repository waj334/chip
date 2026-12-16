#ifndef _PERIPHERALS_TMR1_TD
#define _PERIPHERALS_TMR1_TD

include "base.td"

def TMR1Peripheral : PeripheralType<"TMR1", "Quad Timer"> {
  let accessWidth = 32;
  let registers = [
    Register<"COMP10", 0x0, 16, [
      Field<"COMPARISON_1", 0, 16, ReadWrite, "Comparison Value 1">,
    ], "Timer Channel Compare Register 1">,
    Register<"COMP20", 0x2, 16, [
      Field<"COMPARISON_2", 0, 16, ReadWrite, "Comparison Value 2">,
    ], "Timer Channel Compare Register 2">,
    Register<"CAPT0", 0x4, 16, [
      Field<"CAPTURE", 0, 16, ReadWrite, "Capture Value">,
    ], "Timer Channel Capture Register">,
    Register<"LOAD0", 0x6, 16, [
      Field<"LOAD", 0, 16, ReadWrite, "Timer Load Register">,
    ], "Timer Channel Load Register">,
    Register<"HOLD0", 0x8, 16, [
      Field<"HOLD", 0, 16, ReadWrite, "This read/write register stores the counter's values of specific channels whenever any of the four counters within a module is read">,
    ], "Timer Channel Hold Register">,
    Register<"CNTR0", 0xa, 16, [
      Field<"COUNTER", 0, 16, ReadWrite, "This read/write register is the counter for the corresponding channel in a timer module.">,
    ], "Timer Channel Counter Register">,
    Register<"CTRL0", 0xc, 16, [
      Field<"OUTMODE", 0, 3, ReadWrite, "Output Mode", [
        Enum<"OUTMODE_0", 0, "Asserted while counter is active">,
        Enum<"OUTMODE_1", 1, "Clear OFLAG output on successful compare">,
        Enum<"OUTMODE_2", 2, "Set OFLAG output on successful compare">,
        Enum<"OUTMODE_3", 3, "Toggle OFLAG output on successful compare">,
        Enum<"OUTMODE_4", 4, "Toggle OFLAG output using alternating compare registers">,
        Enum<"OUTMODE_5", 5, "Set on compare, cleared on secondary source input edge">,
        Enum<"OUTMODE_6", 6, "Set on compare, cleared on counter rollover">,
        Enum<"OUTMODE_7", 7, "Enable gated clock output while counter is active">,
      ]>,
      Field<"COINIT", 3, 1, ReadWrite, "Co-Channel Initialization", [
        Enum<"COINIT_0", 0, "Co-channel counter/timers cannot force a re-initialization of this counter/timer">,
        Enum<"COINIT_1", 1, "Co-channel counter/timers may force a re-initialization of this counter/timer">,
      ]>,
      Field<"DIR", 4, 1, ReadWrite, "Count Direction", [
        Enum<"DIR_0", 0, "Count up.">,
        Enum<"DIR_1", 1, "Count down.">,
      ]>,
      Field<"LENGTH", 5, 1, ReadWrite, "Count Length", [
        Enum<"LENGTH_0", 0, "Count until roll over at $FFFF and continue from $0000.">,
        Enum<"LENGTH_1", 1, "Count until compare, then re-initialize. If counting up, a successful compare occurs when the counter reaches a COMP1 value. If counting down, a successful compare occurs when the counter reaches a COMP2 value. When output mode $4 is used, alternating values of COMP1 and COMP2 are used to generate successful comparisons. For example, the counter counts until a COMP1 value is reached, re-initializes, counts until COMP2 value is reached, re-initializes, counts until COMP1 value is reached, and so on.">,
      ]>,
      Field<"ONCE", 6, 1, ReadWrite, "Count Once", [
        Enum<"ONCE_0", 0, "Count repeatedly.">,
        Enum<"ONCE_1", 1, "Count until compare and then stop. If counting up, a successful compare occurs when the counter reaches a COMP1 value. If counting down, a successful compare occurs when the counter reaches a COMP2 value. When output mode $4 is used, the counter re-initializes after reaching the COMP1 value, continues to count to the COMP2 value, and then stops.">,
      ]>,
      Field<"SCS", 7, 2, ReadWrite, "Secondary Count Source", [
        Enum<"SCS_0", 0, "Counter 0 input pin">,
        Enum<"SCS_1", 1, "Counter 1 input pin">,
        Enum<"SCS_2", 2, "Counter 2 input pin">,
        Enum<"SCS_3", 3, "Counter 3 input pin">,
      ]>,
      Field<"PCS", 9, 4, ReadWrite, "Primary Count Source", [
        Enum<"PCS_0", 0, "Counter 0 input pin">,
        Enum<"PCS_1", 1, "Counter 1 input pin">,
        Enum<"PCS_2", 2, "Counter 2 input pin">,
        Enum<"PCS_3", 3, "Counter 3 input pin">,
        Enum<"PCS_4", 4, "Counter 0 output">,
        Enum<"PCS_5", 5, "Counter 1 output">,
        Enum<"PCS_6", 6, "Counter 2 output">,
        Enum<"PCS_7", 7, "Counter 3 output">,
        Enum<"PCS_8", 8, "IP bus clock divide by 1 prescaler">,
        Enum<"PCS_9", 9, "IP bus clock divide by 2 prescaler">,
        Enum<"PCS_10", 10, "IP bus clock divide by 4 prescaler">,
        Enum<"PCS_11", 11, "IP bus clock divide by 8 prescaler">,
        Enum<"PCS_12", 12, "IP bus clock divide by 16 prescaler">,
        Enum<"PCS_13", 13, "IP bus clock divide by 32 prescaler">,
        Enum<"PCS_14", 14, "IP bus clock divide by 64 prescaler">,
        Enum<"PCS_15", 15, "IP bus clock divide by 128 prescaler">,
      ]>,
      Field<"CM", 13, 3, ReadWrite, "Count Mode", [
        Enum<"CM_0", 0, "No operation">,
        Enum<"CM_1", 1, "Count rising edges of primary sourceRising edges are counted only when SCTRL[IPS] = 0. Falling edges are counted when SCTRL[IPS] = 1. If the primary count source is IP bus clock divide by 1, only rising edges are counted regardless of the value of SCTRL[IPS].">,
        Enum<"CM_2", 2, "Count rising and falling edges of primary sourceIP bus clock divide by 1 cannot be used as a primary count source in edge count mode.">,
        Enum<"CM_3", 3, "Count rising edges of primary source while secondary input high active">,
        Enum<"CM_4", 4, "Quadrature count mode, uses primary and secondary sources">,
        Enum<"CM_5", 5, "Count rising edges of primary source; secondary source specifies directionRising edges are counted only when SCTRL[IPS] = 0. Falling edges are counted when SCTRL[IPS] = 1.">,
        Enum<"CM_6", 6, "Edge of secondary source triggers primary count until compare">,
        Enum<"CM_7", 7, "Cascaded counter mode (up/down)The primary count source must be set to one of the counter outputs.">,
      ]>,
    ], "Timer Channel Control Register">,
    Register<"SCTRL0", 0xe, 16, [
      Field<"OEN", 0, 1, ReadWrite, "Output Enable", [
        Enum<"OEN_0", 0, "The external pin is configured as an input.">,
        Enum<"OEN_1", 1, "The OFLAG output signal is driven on the external pin. Other timer groups using this external pin as their input see the driven value. The polarity of the signal is determined by OPS.">,
      ]>,
      Field<"OPS", 1, 1, ReadWrite, "Output Polarity Select", [
        Enum<"OPS_0", 0, "True polarity.">,
        Enum<"OPS_1", 1, "Inverted polarity.">,
      ]>,
      Field<"FORCE", 2, 1, ReadWrite, "Force OFLAG Output">,
      Field<"VAL", 3, 1, ReadWrite, "Forced OFLAG Value">,
      Field<"EEOF", 4, 1, ReadWrite, "Enable External OFLAG Force">,
      Field<"MSTR", 5, 1, ReadWrite, "Master Mode">,
      Field<"CAPTURE_MODE", 6, 2, ReadWrite, "Input Capture Mode", [
        Enum<"CAPTURE_MODE_0", 0, "Capture function is disabled">,
        Enum<"CAPTURE_MODE_1", 1, "Load capture register on rising edge (when IPS=0) or falling edge (when IPS=1) of input">,
        Enum<"CAPTURE_MODE_2", 2, "Load capture register on falling edge (when IPS=0) or rising edge (when IPS=1) of input">,
        Enum<"CAPTURE_MODE_3", 3, "Load capture register on both edges of input">,
      ]>,
      Field<"INPUT", 8, 1, Read, "External Input Signal">,
      Field<"IPS", 9, 1, ReadWrite, "Input Polarity Select">,
      Field<"IEFIE", 10, 1, ReadWrite, "Input Edge Flag Interrupt Enable">,
      Field<"IEF", 11, 1, ReadWrite, "Input Edge Flag">,
      Field<"TOFIE", 12, 1, ReadWrite, "Timer Overflow Flag Interrupt Enable">,
      Field<"TOF", 13, 1, ReadWrite, "Timer Overflow Flag">,
      Field<"TCFIE", 14, 1, ReadWrite, "Timer Compare Flag Interrupt Enable">,
      Field<"TCF", 15, 1, ReadWrite, "Timer Compare Flag">,
    ], "Timer Channel Status and Control Register">,
    Register<"CMPLD10", 0x10, 16, [
      Field<"COMPARATOR_LOAD_1", 0, 16, ReadWrite, "This read/write register is the comparator 1 preload value for the COMP1 register for the corresponding channel in a timer module">,
    ], "Timer Channel Comparator Load Register 1">,
    Register<"CMPLD20", 0x12, 16, [
      Field<"COMPARATOR_LOAD_2", 0, 16, ReadWrite, "This read/write register is the comparator 2 preload value for the COMP2 register for the corresponding channel in a timer module">,
    ], "Timer Channel Comparator Load Register 2">,
    Register<"CSCTRL0", 0x14, 16, [
      Field<"CL1", 0, 2, ReadWrite, "Compare Load Control 1", [
        Enum<"CL1_0", 0, "Never preload">,
        Enum<"CL1_1", 1, "Load upon successful compare with the value in COMP1">,
        Enum<"CL1_2", 2, "Load upon successful compare with the value in COMP2">,
      ]>,
      Field<"CL2", 2, 2, ReadWrite, "Compare Load Control 2", [
        Enum<"CL2_0", 0, "Never preload">,
        Enum<"CL2_1", 1, "Load upon successful compare with the value in COMP1">,
        Enum<"CL2_2", 2, "Load upon successful compare with the value in COMP2">,
      ]>,
      Field<"TCF1", 4, 1, ReadWrite, "Timer Compare 1 Interrupt Flag">,
      Field<"TCF2", 5, 1, ReadWrite, "Timer Compare 2 Interrupt Flag">,
      Field<"TCF1EN", 6, 1, ReadWrite, "Timer Compare 1 Interrupt Enable">,
      Field<"TCF2EN", 7, 1, ReadWrite, "Timer Compare 2 Interrupt Enable">,
      Field<"UP", 9, 1, Read, "Counting Direction Indicator", [
        Enum<"UP_0", 0, "The last count was in the DOWN direction.">,
        Enum<"UP_1", 1, "The last count was in the UP direction.">,
      ]>,
      Field<"TCI", 10, 1, ReadWrite, "Triggered Count Initialization Control", [
        Enum<"TCI_0", 0, "Stop counter upon receiving a second trigger event while still counting from the first trigger event.">,
        Enum<"TCI_1", 1, "Reload the counter upon receiving a second trigger event while still counting from the first trigger event.">,
      ]>,
      Field<"ROC", 11, 1, ReadWrite, "Reload on Capture", [
        Enum<"ROC_0", 0, "Do not reload the counter on a capture event.">,
        Enum<"ROC_1", 1, "Reload the counter on a capture event.">,
      ]>,
      Field<"ALT_LOAD", 12, 1, ReadWrite, "Alternative Load Enable", [
        Enum<"ALT_LOAD_0", 0, "Counter can be re-initialized only with the LOAD register.">,
        Enum<"ALT_LOAD_1", 1, "Counter can be re-initialized with the LOAD or CMPLD2 registers depending on count direction.">,
      ]>,
      Field<"FAULT", 13, 1, ReadWrite, "Fault Enable", [
        Enum<"FAULT_0", 0, "Fault function disabled.">,
        Enum<"FAULT_1", 1, "Fault function enabled.">,
      ]>,
      Field<"DBG_EN", 14, 2, ReadWrite, "Debug Actions Enable", [
        Enum<"DBG_EN_0", 0, "Continue with normal operation during debug mode. (default)">,
        Enum<"DBG_EN_1", 1, "Halt TMR counter during debug mode.">,
        Enum<"DBG_EN_2", 2, "Force TMR output to logic 0 (prior to consideration of SCTRL[OPS]).">,
        Enum<"DBG_EN_3", 3, "Both halt counter and force output to 0 during debug mode.">,
      ]>,
    ], "Timer Channel Comparator Status and Control Register">,
    Register<"FILT0", 0x16, 16, [
      Field<"FILT_PER", 0, 8, ReadWrite, "Input Filter Sample Period">,
      Field<"FILT_CNT", 8, 3, ReadWrite, "Input Filter Sample Count">,
    ], "Timer Channel Input Filter Register">,
    Register<"DMA0", 0x18, 16, [
      Field<"IEFDE", 0, 1, ReadWrite, "Input Edge Flag DMA Enable">,
      Field<"CMPLD1DE", 1, 1, ReadWrite, "Comparator Preload Register 1 DMA Enable">,
      Field<"CMPLD2DE", 2, 1, ReadWrite, "Comparator Preload Register 2 DMA Enable">,
    ], "Timer Channel DMA Enable Register">,
    Register<"ENBL", 0x1e, 16, [
      Field<"ENBL", 0, 4, ReadWrite, "Timer Channel Enable", [
        Enum<"ENBL_0", 0, "Timer channel is disabled.">,
        Enum<"ENBL_1", 1, "Timer channel is enabled. (default)">,
      ]>,
    ], "Timer Channel Enable Register">,
    Register<"COMP11", 0x20, 16, [
      Field<"COMPARISON_1", 0, 16, ReadWrite, "Comparison Value 1">,
    ], "Timer Channel Compare Register 1">,
    Register<"COMP21", 0x22, 16, [
      Field<"COMPARISON_2", 0, 16, ReadWrite, "Comparison Value 2">,
    ], "Timer Channel Compare Register 2">,
    Register<"CAPT1", 0x24, 16, [
      Field<"CAPTURE", 0, 16, ReadWrite, "Capture Value">,
    ], "Timer Channel Capture Register">,
    Register<"LOAD1", 0x26, 16, [
      Field<"LOAD", 0, 16, ReadWrite, "Timer Load Register">,
    ], "Timer Channel Load Register">,
    Register<"HOLD1", 0x28, 16, [
      Field<"HOLD", 0, 16, ReadWrite, "This read/write register stores the counter's values of specific channels whenever any of the four counters within a module is read">,
    ], "Timer Channel Hold Register">,
    Register<"CNTR1", 0x2a, 16, [
      Field<"COUNTER", 0, 16, ReadWrite, "This read/write register is the counter for the corresponding channel in a timer module.">,
    ], "Timer Channel Counter Register">,
    Register<"CTRL1", 0x2c, 16, [
      Field<"OUTMODE", 0, 3, ReadWrite, "Output Mode", [
        Enum<"OUTMODE_0", 0, "Asserted while counter is active">,
        Enum<"OUTMODE_1", 1, "Clear OFLAG output on successful compare">,
        Enum<"OUTMODE_2", 2, "Set OFLAG output on successful compare">,
        Enum<"OUTMODE_3", 3, "Toggle OFLAG output on successful compare">,
        Enum<"OUTMODE_4", 4, "Toggle OFLAG output using alternating compare registers">,
        Enum<"OUTMODE_5", 5, "Set on compare, cleared on secondary source input edge">,
        Enum<"OUTMODE_6", 6, "Set on compare, cleared on counter rollover">,
        Enum<"OUTMODE_7", 7, "Enable gated clock output while counter is active">,
      ]>,
      Field<"COINIT", 3, 1, ReadWrite, "Co-Channel Initialization", [
        Enum<"COINIT_0", 0, "Co-channel counter/timers cannot force a re-initialization of this counter/timer">,
        Enum<"COINIT_1", 1, "Co-channel counter/timers may force a re-initialization of this counter/timer">,
      ]>,
      Field<"DIR", 4, 1, ReadWrite, "Count Direction", [
        Enum<"DIR_0", 0, "Count up.">,
        Enum<"DIR_1", 1, "Count down.">,
      ]>,
      Field<"LENGTH", 5, 1, ReadWrite, "Count Length", [
        Enum<"LENGTH_0", 0, "Count until roll over at $FFFF and continue from $0000.">,
        Enum<"LENGTH_1", 1, "Count until compare, then re-initialize. If counting up, a successful compare occurs when the counter reaches a COMP1 value. If counting down, a successful compare occurs when the counter reaches a COMP2 value. When output mode $4 is used, alternating values of COMP1 and COMP2 are used to generate successful comparisons. For example, the counter counts until a COMP1 value is reached, re-initializes, counts until COMP2 value is reached, re-initializes, counts until COMP1 value is reached, and so on.">,
      ]>,
      Field<"ONCE", 6, 1, ReadWrite, "Count Once", [
        Enum<"ONCE_0", 0, "Count repeatedly.">,
        Enum<"ONCE_1", 1, "Count until compare and then stop. If counting up, a successful compare occurs when the counter reaches a COMP1 value. If counting down, a successful compare occurs when the counter reaches a COMP2 value. When output mode $4 is used, the counter re-initializes after reaching the COMP1 value, continues to count to the COMP2 value, and then stops.">,
      ]>,
      Field<"SCS", 7, 2, ReadWrite, "Secondary Count Source", [
        Enum<"SCS_0", 0, "Counter 0 input pin">,
        Enum<"SCS_1", 1, "Counter 1 input pin">,
        Enum<"SCS_2", 2, "Counter 2 input pin">,
        Enum<"SCS_3", 3, "Counter 3 input pin">,
      ]>,
      Field<"PCS", 9, 4, ReadWrite, "Primary Count Source", [
        Enum<"PCS_0", 0, "Counter 0 input pin">,
        Enum<"PCS_1", 1, "Counter 1 input pin">,
        Enum<"PCS_2", 2, "Counter 2 input pin">,
        Enum<"PCS_3", 3, "Counter 3 input pin">,
        Enum<"PCS_4", 4, "Counter 0 output">,
        Enum<"PCS_5", 5, "Counter 1 output">,
        Enum<"PCS_6", 6, "Counter 2 output">,
        Enum<"PCS_7", 7, "Counter 3 output">,
        Enum<"PCS_8", 8, "IP bus clock divide by 1 prescaler">,
        Enum<"PCS_9", 9, "IP bus clock divide by 2 prescaler">,
        Enum<"PCS_10", 10, "IP bus clock divide by 4 prescaler">,
        Enum<"PCS_11", 11, "IP bus clock divide by 8 prescaler">,
        Enum<"PCS_12", 12, "IP bus clock divide by 16 prescaler">,
        Enum<"PCS_13", 13, "IP bus clock divide by 32 prescaler">,
        Enum<"PCS_14", 14, "IP bus clock divide by 64 prescaler">,
        Enum<"PCS_15", 15, "IP bus clock divide by 128 prescaler">,
      ]>,
      Field<"CM", 13, 3, ReadWrite, "Count Mode", [
        Enum<"CM_0", 0, "No operation">,
        Enum<"CM_1", 1, "Count rising edges of primary sourceRising edges are counted only when SCTRL[IPS] = 0. Falling edges are counted when SCTRL[IPS] = 1. If the primary count source is IP bus clock divide by 1, only rising edges are counted regardless of the value of SCTRL[IPS].">,
        Enum<"CM_2", 2, "Count rising and falling edges of primary sourceIP bus clock divide by 1 cannot be used as a primary count source in edge count mode.">,
        Enum<"CM_3", 3, "Count rising edges of primary source while secondary input high active">,
        Enum<"CM_4", 4, "Quadrature count mode, uses primary and secondary sources">,
        Enum<"CM_5", 5, "Count rising edges of primary source; secondary source specifies directionRising edges are counted only when SCTRL[IPS] = 0. Falling edges are counted when SCTRL[IPS] = 1.">,
        Enum<"CM_6", 6, "Edge of secondary source triggers primary count until compare">,
        Enum<"CM_7", 7, "Cascaded counter mode (up/down)The primary count source must be set to one of the counter outputs.">,
      ]>,
    ], "Timer Channel Control Register">,
    Register<"SCTRL1", 0x2e, 16, [
      Field<"OEN", 0, 1, ReadWrite, "Output Enable", [
        Enum<"OEN_0", 0, "The external pin is configured as an input.">,
        Enum<"OEN_1", 1, "The OFLAG output signal is driven on the external pin. Other timer groups using this external pin as their input see the driven value. The polarity of the signal is determined by OPS.">,
      ]>,
      Field<"OPS", 1, 1, ReadWrite, "Output Polarity Select", [
        Enum<"OPS_0", 0, "True polarity.">,
        Enum<"OPS_1", 1, "Inverted polarity.">,
      ]>,
      Field<"FORCE", 2, 1, ReadWrite, "Force OFLAG Output">,
      Field<"VAL", 3, 1, ReadWrite, "Forced OFLAG Value">,
      Field<"EEOF", 4, 1, ReadWrite, "Enable External OFLAG Force">,
      Field<"MSTR", 5, 1, ReadWrite, "Master Mode">,
      Field<"CAPTURE_MODE", 6, 2, ReadWrite, "Input Capture Mode", [
        Enum<"CAPTURE_MODE_0", 0, "Capture function is disabled">,
        Enum<"CAPTURE_MODE_1", 1, "Load capture register on rising edge (when IPS=0) or falling edge (when IPS=1) of input">,
        Enum<"CAPTURE_MODE_2", 2, "Load capture register on falling edge (when IPS=0) or rising edge (when IPS=1) of input">,
        Enum<"CAPTURE_MODE_3", 3, "Load capture register on both edges of input">,
      ]>,
      Field<"INPUT", 8, 1, Read, "External Input Signal">,
      Field<"IPS", 9, 1, ReadWrite, "Input Polarity Select">,
      Field<"IEFIE", 10, 1, ReadWrite, "Input Edge Flag Interrupt Enable">,
      Field<"IEF", 11, 1, ReadWrite, "Input Edge Flag">,
      Field<"TOFIE", 12, 1, ReadWrite, "Timer Overflow Flag Interrupt Enable">,
      Field<"TOF", 13, 1, ReadWrite, "Timer Overflow Flag">,
      Field<"TCFIE", 14, 1, ReadWrite, "Timer Compare Flag Interrupt Enable">,
      Field<"TCF", 15, 1, ReadWrite, "Timer Compare Flag">,
    ], "Timer Channel Status and Control Register">,
    Register<"CMPLD11", 0x30, 16, [
      Field<"COMPARATOR_LOAD_1", 0, 16, ReadWrite, "This read/write register is the comparator 1 preload value for the COMP1 register for the corresponding channel in a timer module">,
    ], "Timer Channel Comparator Load Register 1">,
    Register<"CMPLD21", 0x32, 16, [
      Field<"COMPARATOR_LOAD_2", 0, 16, ReadWrite, "This read/write register is the comparator 2 preload value for the COMP2 register for the corresponding channel in a timer module">,
    ], "Timer Channel Comparator Load Register 2">,
    Register<"CSCTRL1", 0x34, 16, [
      Field<"CL1", 0, 2, ReadWrite, "Compare Load Control 1", [
        Enum<"CL1_0", 0, "Never preload">,
        Enum<"CL1_1", 1, "Load upon successful compare with the value in COMP1">,
        Enum<"CL1_2", 2, "Load upon successful compare with the value in COMP2">,
      ]>,
      Field<"CL2", 2, 2, ReadWrite, "Compare Load Control 2", [
        Enum<"CL2_0", 0, "Never preload">,
        Enum<"CL2_1", 1, "Load upon successful compare with the value in COMP1">,
        Enum<"CL2_2", 2, "Load upon successful compare with the value in COMP2">,
      ]>,
      Field<"TCF1", 4, 1, ReadWrite, "Timer Compare 1 Interrupt Flag">,
      Field<"TCF2", 5, 1, ReadWrite, "Timer Compare 2 Interrupt Flag">,
      Field<"TCF1EN", 6, 1, ReadWrite, "Timer Compare 1 Interrupt Enable">,
      Field<"TCF2EN", 7, 1, ReadWrite, "Timer Compare 2 Interrupt Enable">,
      Field<"UP", 9, 1, Read, "Counting Direction Indicator", [
        Enum<"UP_0", 0, "The last count was in the DOWN direction.">,
        Enum<"UP_1", 1, "The last count was in the UP direction.">,
      ]>,
      Field<"TCI", 10, 1, ReadWrite, "Triggered Count Initialization Control", [
        Enum<"TCI_0", 0, "Stop counter upon receiving a second trigger event while still counting from the first trigger event.">,
        Enum<"TCI_1", 1, "Reload the counter upon receiving a second trigger event while still counting from the first trigger event.">,
      ]>,
      Field<"ROC", 11, 1, ReadWrite, "Reload on Capture", [
        Enum<"ROC_0", 0, "Do not reload the counter on a capture event.">,
        Enum<"ROC_1", 1, "Reload the counter on a capture event.">,
      ]>,
      Field<"ALT_LOAD", 12, 1, ReadWrite, "Alternative Load Enable", [
        Enum<"ALT_LOAD_0", 0, "Counter can be re-initialized only with the LOAD register.">,
        Enum<"ALT_LOAD_1", 1, "Counter can be re-initialized with the LOAD or CMPLD2 registers depending on count direction.">,
      ]>,
      Field<"FAULT", 13, 1, ReadWrite, "Fault Enable", [
        Enum<"FAULT_0", 0, "Fault function disabled.">,
        Enum<"FAULT_1", 1, "Fault function enabled.">,
      ]>,
      Field<"DBG_EN", 14, 2, ReadWrite, "Debug Actions Enable", [
        Enum<"DBG_EN_0", 0, "Continue with normal operation during debug mode. (default)">,
        Enum<"DBG_EN_1", 1, "Halt TMR counter during debug mode.">,
        Enum<"DBG_EN_2", 2, "Force TMR output to logic 0 (prior to consideration of SCTRL[OPS]).">,
        Enum<"DBG_EN_3", 3, "Both halt counter and force output to 0 during debug mode.">,
      ]>,
    ], "Timer Channel Comparator Status and Control Register">,
    Register<"FILT1", 0x36, 16, [
      Field<"FILT_PER", 0, 8, ReadWrite, "Input Filter Sample Period">,
      Field<"FILT_CNT", 8, 3, ReadWrite, "Input Filter Sample Count">,
    ], "Timer Channel Input Filter Register">,
    Register<"DMA1", 0x38, 16, [
      Field<"IEFDE", 0, 1, ReadWrite, "Input Edge Flag DMA Enable">,
      Field<"CMPLD1DE", 1, 1, ReadWrite, "Comparator Preload Register 1 DMA Enable">,
      Field<"CMPLD2DE", 2, 1, ReadWrite, "Comparator Preload Register 2 DMA Enable">,
    ], "Timer Channel DMA Enable Register">,
    Register<"COMP12", 0x40, 16, [
      Field<"COMPARISON_1", 0, 16, ReadWrite, "Comparison Value 1">,
    ], "Timer Channel Compare Register 1">,
    Register<"COMP22", 0x42, 16, [
      Field<"COMPARISON_2", 0, 16, ReadWrite, "Comparison Value 2">,
    ], "Timer Channel Compare Register 2">,
    Register<"CAPT2", 0x44, 16, [
      Field<"CAPTURE", 0, 16, ReadWrite, "Capture Value">,
    ], "Timer Channel Capture Register">,
    Register<"LOAD2", 0x46, 16, [
      Field<"LOAD", 0, 16, ReadWrite, "Timer Load Register">,
    ], "Timer Channel Load Register">,
    Register<"HOLD2", 0x48, 16, [
      Field<"HOLD", 0, 16, ReadWrite, "This read/write register stores the counter's values of specific channels whenever any of the four counters within a module is read">,
    ], "Timer Channel Hold Register">,
    Register<"CNTR2", 0x4a, 16, [
      Field<"COUNTER", 0, 16, ReadWrite, "This read/write register is the counter for the corresponding channel in a timer module.">,
    ], "Timer Channel Counter Register">,
    Register<"CTRL2", 0x4c, 16, [
      Field<"OUTMODE", 0, 3, ReadWrite, "Output Mode", [
        Enum<"OUTMODE_0", 0, "Asserted while counter is active">,
        Enum<"OUTMODE_1", 1, "Clear OFLAG output on successful compare">,
        Enum<"OUTMODE_2", 2, "Set OFLAG output on successful compare">,
        Enum<"OUTMODE_3", 3, "Toggle OFLAG output on successful compare">,
        Enum<"OUTMODE_4", 4, "Toggle OFLAG output using alternating compare registers">,
        Enum<"OUTMODE_5", 5, "Set on compare, cleared on secondary source input edge">,
        Enum<"OUTMODE_6", 6, "Set on compare, cleared on counter rollover">,
        Enum<"OUTMODE_7", 7, "Enable gated clock output while counter is active">,
      ]>,
      Field<"COINIT", 3, 1, ReadWrite, "Co-Channel Initialization", [
        Enum<"COINIT_0", 0, "Co-channel counter/timers cannot force a re-initialization of this counter/timer">,
        Enum<"COINIT_1", 1, "Co-channel counter/timers may force a re-initialization of this counter/timer">,
      ]>,
      Field<"DIR", 4, 1, ReadWrite, "Count Direction", [
        Enum<"DIR_0", 0, "Count up.">,
        Enum<"DIR_1", 1, "Count down.">,
      ]>,
      Field<"LENGTH", 5, 1, ReadWrite, "Count Length", [
        Enum<"LENGTH_0", 0, "Count until roll over at $FFFF and continue from $0000.">,
        Enum<"LENGTH_1", 1, "Count until compare, then re-initialize. If counting up, a successful compare occurs when the counter reaches a COMP1 value. If counting down, a successful compare occurs when the counter reaches a COMP2 value. When output mode $4 is used, alternating values of COMP1 and COMP2 are used to generate successful comparisons. For example, the counter counts until a COMP1 value is reached, re-initializes, counts until COMP2 value is reached, re-initializes, counts until COMP1 value is reached, and so on.">,
      ]>,
      Field<"ONCE", 6, 1, ReadWrite, "Count Once", [
        Enum<"ONCE_0", 0, "Count repeatedly.">,
        Enum<"ONCE_1", 1, "Count until compare and then stop. If counting up, a successful compare occurs when the counter reaches a COMP1 value. If counting down, a successful compare occurs when the counter reaches a COMP2 value. When output mode $4 is used, the counter re-initializes after reaching the COMP1 value, continues to count to the COMP2 value, and then stops.">,
      ]>,
      Field<"SCS", 7, 2, ReadWrite, "Secondary Count Source", [
        Enum<"SCS_0", 0, "Counter 0 input pin">,
        Enum<"SCS_1", 1, "Counter 1 input pin">,
        Enum<"SCS_2", 2, "Counter 2 input pin">,
        Enum<"SCS_3", 3, "Counter 3 input pin">,
      ]>,
      Field<"PCS", 9, 4, ReadWrite, "Primary Count Source", [
        Enum<"PCS_0", 0, "Counter 0 input pin">,
        Enum<"PCS_1", 1, "Counter 1 input pin">,
        Enum<"PCS_2", 2, "Counter 2 input pin">,
        Enum<"PCS_3", 3, "Counter 3 input pin">,
        Enum<"PCS_4", 4, "Counter 0 output">,
        Enum<"PCS_5", 5, "Counter 1 output">,
        Enum<"PCS_6", 6, "Counter 2 output">,
        Enum<"PCS_7", 7, "Counter 3 output">,
        Enum<"PCS_8", 8, "IP bus clock divide by 1 prescaler">,
        Enum<"PCS_9", 9, "IP bus clock divide by 2 prescaler">,
        Enum<"PCS_10", 10, "IP bus clock divide by 4 prescaler">,
        Enum<"PCS_11", 11, "IP bus clock divide by 8 prescaler">,
        Enum<"PCS_12", 12, "IP bus clock divide by 16 prescaler">,
        Enum<"PCS_13", 13, "IP bus clock divide by 32 prescaler">,
        Enum<"PCS_14", 14, "IP bus clock divide by 64 prescaler">,
        Enum<"PCS_15", 15, "IP bus clock divide by 128 prescaler">,
      ]>,
      Field<"CM", 13, 3, ReadWrite, "Count Mode", [
        Enum<"CM_0", 0, "No operation">,
        Enum<"CM_1", 1, "Count rising edges of primary sourceRising edges are counted only when SCTRL[IPS] = 0. Falling edges are counted when SCTRL[IPS] = 1. If the primary count source is IP bus clock divide by 1, only rising edges are counted regardless of the value of SCTRL[IPS].">,
        Enum<"CM_2", 2, "Count rising and falling edges of primary sourceIP bus clock divide by 1 cannot be used as a primary count source in edge count mode.">,
        Enum<"CM_3", 3, "Count rising edges of primary source while secondary input high active">,
        Enum<"CM_4", 4, "Quadrature count mode, uses primary and secondary sources">,
        Enum<"CM_5", 5, "Count rising edges of primary source; secondary source specifies directionRising edges are counted only when SCTRL[IPS] = 0. Falling edges are counted when SCTRL[IPS] = 1.">,
        Enum<"CM_6", 6, "Edge of secondary source triggers primary count until compare">,
        Enum<"CM_7", 7, "Cascaded counter mode (up/down)The primary count source must be set to one of the counter outputs.">,
      ]>,
    ], "Timer Channel Control Register">,
    Register<"SCTRL2", 0x4e, 16, [
      Field<"OEN", 0, 1, ReadWrite, "Output Enable", [
        Enum<"OEN_0", 0, "The external pin is configured as an input.">,
        Enum<"OEN_1", 1, "The OFLAG output signal is driven on the external pin. Other timer groups using this external pin as their input see the driven value. The polarity of the signal is determined by OPS.">,
      ]>,
      Field<"OPS", 1, 1, ReadWrite, "Output Polarity Select", [
        Enum<"OPS_0", 0, "True polarity.">,
        Enum<"OPS_1", 1, "Inverted polarity.">,
      ]>,
      Field<"FORCE", 2, 1, ReadWrite, "Force OFLAG Output">,
      Field<"VAL", 3, 1, ReadWrite, "Forced OFLAG Value">,
      Field<"EEOF", 4, 1, ReadWrite, "Enable External OFLAG Force">,
      Field<"MSTR", 5, 1, ReadWrite, "Master Mode">,
      Field<"CAPTURE_MODE", 6, 2, ReadWrite, "Input Capture Mode", [
        Enum<"CAPTURE_MODE_0", 0, "Capture function is disabled">,
        Enum<"CAPTURE_MODE_1", 1, "Load capture register on rising edge (when IPS=0) or falling edge (when IPS=1) of input">,
        Enum<"CAPTURE_MODE_2", 2, "Load capture register on falling edge (when IPS=0) or rising edge (when IPS=1) of input">,
        Enum<"CAPTURE_MODE_3", 3, "Load capture register on both edges of input">,
      ]>,
      Field<"INPUT", 8, 1, Read, "External Input Signal">,
      Field<"IPS", 9, 1, ReadWrite, "Input Polarity Select">,
      Field<"IEFIE", 10, 1, ReadWrite, "Input Edge Flag Interrupt Enable">,
      Field<"IEF", 11, 1, ReadWrite, "Input Edge Flag">,
      Field<"TOFIE", 12, 1, ReadWrite, "Timer Overflow Flag Interrupt Enable">,
      Field<"TOF", 13, 1, ReadWrite, "Timer Overflow Flag">,
      Field<"TCFIE", 14, 1, ReadWrite, "Timer Compare Flag Interrupt Enable">,
      Field<"TCF", 15, 1, ReadWrite, "Timer Compare Flag">,
    ], "Timer Channel Status and Control Register">,
    Register<"CMPLD12", 0x50, 16, [
      Field<"COMPARATOR_LOAD_1", 0, 16, ReadWrite, "This read/write register is the comparator 1 preload value for the COMP1 register for the corresponding channel in a timer module">,
    ], "Timer Channel Comparator Load Register 1">,
    Register<"CMPLD22", 0x52, 16, [
      Field<"COMPARATOR_LOAD_2", 0, 16, ReadWrite, "This read/write register is the comparator 2 preload value for the COMP2 register for the corresponding channel in a timer module">,
    ], "Timer Channel Comparator Load Register 2">,
    Register<"CSCTRL2", 0x54, 16, [
      Field<"CL1", 0, 2, ReadWrite, "Compare Load Control 1", [
        Enum<"CL1_0", 0, "Never preload">,
        Enum<"CL1_1", 1, "Load upon successful compare with the value in COMP1">,
        Enum<"CL1_2", 2, "Load upon successful compare with the value in COMP2">,
      ]>,
      Field<"CL2", 2, 2, ReadWrite, "Compare Load Control 2", [
        Enum<"CL2_0", 0, "Never preload">,
        Enum<"CL2_1", 1, "Load upon successful compare with the value in COMP1">,
        Enum<"CL2_2", 2, "Load upon successful compare with the value in COMP2">,
      ]>,
      Field<"TCF1", 4, 1, ReadWrite, "Timer Compare 1 Interrupt Flag">,
      Field<"TCF2", 5, 1, ReadWrite, "Timer Compare 2 Interrupt Flag">,
      Field<"TCF1EN", 6, 1, ReadWrite, "Timer Compare 1 Interrupt Enable">,
      Field<"TCF2EN", 7, 1, ReadWrite, "Timer Compare 2 Interrupt Enable">,
      Field<"UP", 9, 1, Read, "Counting Direction Indicator", [
        Enum<"UP_0", 0, "The last count was in the DOWN direction.">,
        Enum<"UP_1", 1, "The last count was in the UP direction.">,
      ]>,
      Field<"TCI", 10, 1, ReadWrite, "Triggered Count Initialization Control", [
        Enum<"TCI_0", 0, "Stop counter upon receiving a second trigger event while still counting from the first trigger event.">,
        Enum<"TCI_1", 1, "Reload the counter upon receiving a second trigger event while still counting from the first trigger event.">,
      ]>,
      Field<"ROC", 11, 1, ReadWrite, "Reload on Capture", [
        Enum<"ROC_0", 0, "Do not reload the counter on a capture event.">,
        Enum<"ROC_1", 1, "Reload the counter on a capture event.">,
      ]>,
      Field<"ALT_LOAD", 12, 1, ReadWrite, "Alternative Load Enable", [
        Enum<"ALT_LOAD_0", 0, "Counter can be re-initialized only with the LOAD register.">,
        Enum<"ALT_LOAD_1", 1, "Counter can be re-initialized with the LOAD or CMPLD2 registers depending on count direction.">,
      ]>,
      Field<"FAULT", 13, 1, ReadWrite, "Fault Enable", [
        Enum<"FAULT_0", 0, "Fault function disabled.">,
        Enum<"FAULT_1", 1, "Fault function enabled.">,
      ]>,
      Field<"DBG_EN", 14, 2, ReadWrite, "Debug Actions Enable", [
        Enum<"DBG_EN_0", 0, "Continue with normal operation during debug mode. (default)">,
        Enum<"DBG_EN_1", 1, "Halt TMR counter during debug mode.">,
        Enum<"DBG_EN_2", 2, "Force TMR output to logic 0 (prior to consideration of SCTRL[OPS]).">,
        Enum<"DBG_EN_3", 3, "Both halt counter and force output to 0 during debug mode.">,
      ]>,
    ], "Timer Channel Comparator Status and Control Register">,
    Register<"FILT2", 0x56, 16, [
      Field<"FILT_PER", 0, 8, ReadWrite, "Input Filter Sample Period">,
      Field<"FILT_CNT", 8, 3, ReadWrite, "Input Filter Sample Count">,
    ], "Timer Channel Input Filter Register">,
    Register<"DMA2", 0x58, 16, [
      Field<"IEFDE", 0, 1, ReadWrite, "Input Edge Flag DMA Enable">,
      Field<"CMPLD1DE", 1, 1, ReadWrite, "Comparator Preload Register 1 DMA Enable">,
      Field<"CMPLD2DE", 2, 1, ReadWrite, "Comparator Preload Register 2 DMA Enable">,
    ], "Timer Channel DMA Enable Register">,
    Register<"COMP13", 0x60, 16, [
      Field<"COMPARISON_1", 0, 16, ReadWrite, "Comparison Value 1">,
    ], "Timer Channel Compare Register 1">,
    Register<"COMP23", 0x62, 16, [
      Field<"COMPARISON_2", 0, 16, ReadWrite, "Comparison Value 2">,
    ], "Timer Channel Compare Register 2">,
    Register<"CAPT3", 0x64, 16, [
      Field<"CAPTURE", 0, 16, ReadWrite, "Capture Value">,
    ], "Timer Channel Capture Register">,
    Register<"LOAD3", 0x66, 16, [
      Field<"LOAD", 0, 16, ReadWrite, "Timer Load Register">,
    ], "Timer Channel Load Register">,
    Register<"HOLD3", 0x68, 16, [
      Field<"HOLD", 0, 16, ReadWrite, "This read/write register stores the counter's values of specific channels whenever any of the four counters within a module is read">,
    ], "Timer Channel Hold Register">,
    Register<"CNTR3", 0x6a, 16, [
      Field<"COUNTER", 0, 16, ReadWrite, "This read/write register is the counter for the corresponding channel in a timer module.">,
    ], "Timer Channel Counter Register">,
    Register<"CTRL3", 0x6c, 16, [
      Field<"OUTMODE", 0, 3, ReadWrite, "Output Mode", [
        Enum<"OUTMODE_0", 0, "Asserted while counter is active">,
        Enum<"OUTMODE_1", 1, "Clear OFLAG output on successful compare">,
        Enum<"OUTMODE_2", 2, "Set OFLAG output on successful compare">,
        Enum<"OUTMODE_3", 3, "Toggle OFLAG output on successful compare">,
        Enum<"OUTMODE_4", 4, "Toggle OFLAG output using alternating compare registers">,
        Enum<"OUTMODE_5", 5, "Set on compare, cleared on secondary source input edge">,
        Enum<"OUTMODE_6", 6, "Set on compare, cleared on counter rollover">,
        Enum<"OUTMODE_7", 7, "Enable gated clock output while counter is active">,
      ]>,
      Field<"COINIT", 3, 1, ReadWrite, "Co-Channel Initialization", [
        Enum<"COINIT_0", 0, "Co-channel counter/timers cannot force a re-initialization of this counter/timer">,
        Enum<"COINIT_1", 1, "Co-channel counter/timers may force a re-initialization of this counter/timer">,
      ]>,
      Field<"DIR", 4, 1, ReadWrite, "Count Direction", [
        Enum<"DIR_0", 0, "Count up.">,
        Enum<"DIR_1", 1, "Count down.">,
      ]>,
      Field<"LENGTH", 5, 1, ReadWrite, "Count Length", [
        Enum<"LENGTH_0", 0, "Count until roll over at $FFFF and continue from $0000.">,
        Enum<"LENGTH_1", 1, "Count until compare, then re-initialize. If counting up, a successful compare occurs when the counter reaches a COMP1 value. If counting down, a successful compare occurs when the counter reaches a COMP2 value. When output mode $4 is used, alternating values of COMP1 and COMP2 are used to generate successful comparisons. For example, the counter counts until a COMP1 value is reached, re-initializes, counts until COMP2 value is reached, re-initializes, counts until COMP1 value is reached, and so on.">,
      ]>,
      Field<"ONCE", 6, 1, ReadWrite, "Count Once", [
        Enum<"ONCE_0", 0, "Count repeatedly.">,
        Enum<"ONCE_1", 1, "Count until compare and then stop. If counting up, a successful compare occurs when the counter reaches a COMP1 value. If counting down, a successful compare occurs when the counter reaches a COMP2 value. When output mode $4 is used, the counter re-initializes after reaching the COMP1 value, continues to count to the COMP2 value, and then stops.">,
      ]>,
      Field<"SCS", 7, 2, ReadWrite, "Secondary Count Source", [
        Enum<"SCS_0", 0, "Counter 0 input pin">,
        Enum<"SCS_1", 1, "Counter 1 input pin">,
        Enum<"SCS_2", 2, "Counter 2 input pin">,
        Enum<"SCS_3", 3, "Counter 3 input pin">,
      ]>,
      Field<"PCS", 9, 4, ReadWrite, "Primary Count Source", [
        Enum<"PCS_0", 0, "Counter 0 input pin">,
        Enum<"PCS_1", 1, "Counter 1 input pin">,
        Enum<"PCS_2", 2, "Counter 2 input pin">,
        Enum<"PCS_3", 3, "Counter 3 input pin">,
        Enum<"PCS_4", 4, "Counter 0 output">,
        Enum<"PCS_5", 5, "Counter 1 output">,
        Enum<"PCS_6", 6, "Counter 2 output">,
        Enum<"PCS_7", 7, "Counter 3 output">,
        Enum<"PCS_8", 8, "IP bus clock divide by 1 prescaler">,
        Enum<"PCS_9", 9, "IP bus clock divide by 2 prescaler">,
        Enum<"PCS_10", 10, "IP bus clock divide by 4 prescaler">,
        Enum<"PCS_11", 11, "IP bus clock divide by 8 prescaler">,
        Enum<"PCS_12", 12, "IP bus clock divide by 16 prescaler">,
        Enum<"PCS_13", 13, "IP bus clock divide by 32 prescaler">,
        Enum<"PCS_14", 14, "IP bus clock divide by 64 prescaler">,
        Enum<"PCS_15", 15, "IP bus clock divide by 128 prescaler">,
      ]>,
      Field<"CM", 13, 3, ReadWrite, "Count Mode", [
        Enum<"CM_0", 0, "No operation">,
        Enum<"CM_1", 1, "Count rising edges of primary sourceRising edges are counted only when SCTRL[IPS] = 0. Falling edges are counted when SCTRL[IPS] = 1. If the primary count source is IP bus clock divide by 1, only rising edges are counted regardless of the value of SCTRL[IPS].">,
        Enum<"CM_2", 2, "Count rising and falling edges of primary sourceIP bus clock divide by 1 cannot be used as a primary count source in edge count mode.">,
        Enum<"CM_3", 3, "Count rising edges of primary source while secondary input high active">,
        Enum<"CM_4", 4, "Quadrature count mode, uses primary and secondary sources">,
        Enum<"CM_5", 5, "Count rising edges of primary source; secondary source specifies directionRising edges are counted only when SCTRL[IPS] = 0. Falling edges are counted when SCTRL[IPS] = 1.">,
        Enum<"CM_6", 6, "Edge of secondary source triggers primary count until compare">,
        Enum<"CM_7", 7, "Cascaded counter mode (up/down)The primary count source must be set to one of the counter outputs.">,
      ]>,
    ], "Timer Channel Control Register">,
    Register<"SCTRL3", 0x6e, 16, [
      Field<"OEN", 0, 1, ReadWrite, "Output Enable", [
        Enum<"OEN_0", 0, "The external pin is configured as an input.">,
        Enum<"OEN_1", 1, "The OFLAG output signal is driven on the external pin. Other timer groups using this external pin as their input see the driven value. The polarity of the signal is determined by OPS.">,
      ]>,
      Field<"OPS", 1, 1, ReadWrite, "Output Polarity Select", [
        Enum<"OPS_0", 0, "True polarity.">,
        Enum<"OPS_1", 1, "Inverted polarity.">,
      ]>,
      Field<"FORCE", 2, 1, ReadWrite, "Force OFLAG Output">,
      Field<"VAL", 3, 1, ReadWrite, "Forced OFLAG Value">,
      Field<"EEOF", 4, 1, ReadWrite, "Enable External OFLAG Force">,
      Field<"MSTR", 5, 1, ReadWrite, "Master Mode">,
      Field<"CAPTURE_MODE", 6, 2, ReadWrite, "Input Capture Mode", [
        Enum<"CAPTURE_MODE_0", 0, "Capture function is disabled">,
        Enum<"CAPTURE_MODE_1", 1, "Load capture register on rising edge (when IPS=0) or falling edge (when IPS=1) of input">,
        Enum<"CAPTURE_MODE_2", 2, "Load capture register on falling edge (when IPS=0) or rising edge (when IPS=1) of input">,
        Enum<"CAPTURE_MODE_3", 3, "Load capture register on both edges of input">,
      ]>,
      Field<"INPUT", 8, 1, Read, "External Input Signal">,
      Field<"IPS", 9, 1, ReadWrite, "Input Polarity Select">,
      Field<"IEFIE", 10, 1, ReadWrite, "Input Edge Flag Interrupt Enable">,
      Field<"IEF", 11, 1, ReadWrite, "Input Edge Flag">,
      Field<"TOFIE", 12, 1, ReadWrite, "Timer Overflow Flag Interrupt Enable">,
      Field<"TOF", 13, 1, ReadWrite, "Timer Overflow Flag">,
      Field<"TCFIE", 14, 1, ReadWrite, "Timer Compare Flag Interrupt Enable">,
      Field<"TCF", 15, 1, ReadWrite, "Timer Compare Flag">,
    ], "Timer Channel Status and Control Register">,
    Register<"CMPLD13", 0x70, 16, [
      Field<"COMPARATOR_LOAD_1", 0, 16, ReadWrite, "This read/write register is the comparator 1 preload value for the COMP1 register for the corresponding channel in a timer module">,
    ], "Timer Channel Comparator Load Register 1">,
    Register<"CMPLD23", 0x72, 16, [
      Field<"COMPARATOR_LOAD_2", 0, 16, ReadWrite, "This read/write register is the comparator 2 preload value for the COMP2 register for the corresponding channel in a timer module">,
    ], "Timer Channel Comparator Load Register 2">,
    Register<"CSCTRL3", 0x74, 16, [
      Field<"CL1", 0, 2, ReadWrite, "Compare Load Control 1", [
        Enum<"CL1_0", 0, "Never preload">,
        Enum<"CL1_1", 1, "Load upon successful compare with the value in COMP1">,
        Enum<"CL1_2", 2, "Load upon successful compare with the value in COMP2">,
      ]>,
      Field<"CL2", 2, 2, ReadWrite, "Compare Load Control 2", [
        Enum<"CL2_0", 0, "Never preload">,
        Enum<"CL2_1", 1, "Load upon successful compare with the value in COMP1">,
        Enum<"CL2_2", 2, "Load upon successful compare with the value in COMP2">,
      ]>,
      Field<"TCF1", 4, 1, ReadWrite, "Timer Compare 1 Interrupt Flag">,
      Field<"TCF2", 5, 1, ReadWrite, "Timer Compare 2 Interrupt Flag">,
      Field<"TCF1EN", 6, 1, ReadWrite, "Timer Compare 1 Interrupt Enable">,
      Field<"TCF2EN", 7, 1, ReadWrite, "Timer Compare 2 Interrupt Enable">,
      Field<"UP", 9, 1, Read, "Counting Direction Indicator", [
        Enum<"UP_0", 0, "The last count was in the DOWN direction.">,
        Enum<"UP_1", 1, "The last count was in the UP direction.">,
      ]>,
      Field<"TCI", 10, 1, ReadWrite, "Triggered Count Initialization Control", [
        Enum<"TCI_0", 0, "Stop counter upon receiving a second trigger event while still counting from the first trigger event.">,
        Enum<"TCI_1", 1, "Reload the counter upon receiving a second trigger event while still counting from the first trigger event.">,
      ]>,
      Field<"ROC", 11, 1, ReadWrite, "Reload on Capture", [
        Enum<"ROC_0", 0, "Do not reload the counter on a capture event.">,
        Enum<"ROC_1", 1, "Reload the counter on a capture event.">,
      ]>,
      Field<"ALT_LOAD", 12, 1, ReadWrite, "Alternative Load Enable", [
        Enum<"ALT_LOAD_0", 0, "Counter can be re-initialized only with the LOAD register.">,
        Enum<"ALT_LOAD_1", 1, "Counter can be re-initialized with the LOAD or CMPLD2 registers depending on count direction.">,
      ]>,
      Field<"FAULT", 13, 1, ReadWrite, "Fault Enable", [
        Enum<"FAULT_0", 0, "Fault function disabled.">,
        Enum<"FAULT_1", 1, "Fault function enabled.">,
      ]>,
      Field<"DBG_EN", 14, 2, ReadWrite, "Debug Actions Enable", [
        Enum<"DBG_EN_0", 0, "Continue with normal operation during debug mode. (default)">,
        Enum<"DBG_EN_1", 1, "Halt TMR counter during debug mode.">,
        Enum<"DBG_EN_2", 2, "Force TMR output to logic 0 (prior to consideration of SCTRL[OPS]).">,
        Enum<"DBG_EN_3", 3, "Both halt counter and force output to 0 during debug mode.">,
      ]>,
    ], "Timer Channel Comparator Status and Control Register">,
    Register<"FILT3", 0x76, 16, [
      Field<"FILT_PER", 0, 8, ReadWrite, "Input Filter Sample Period">,
      Field<"FILT_CNT", 8, 3, ReadWrite, "Input Filter Sample Count">,
    ], "Timer Channel Input Filter Register">,
    Register<"DMA3", 0x78, 16, [
      Field<"IEFDE", 0, 1, ReadWrite, "Input Edge Flag DMA Enable">,
      Field<"CMPLD1DE", 1, 1, ReadWrite, "Comparator Preload Register 1 DMA Enable">,
      Field<"CMPLD2DE", 2, 1, ReadWrite, "Comparator Preload Register 2 DMA Enable">,
    ], "Timer Channel DMA Enable Register">,
  ];
}

class TMR1Instance<string Name, int Base> : PeripheralInstance<Name, Base, TMR1Peripheral>;
def TMR1 : TMR1Instance<"TMR1", 0x401dc000>;
def TMR2 : TMR1Instance<"TMR2", 0x401e0000>;
def TMR3 : TMR1Instance<"TMR3", 0x401e4000>;
def TMR4 : TMR1Instance<"TMR4", 0x401e8000>;

#endif // _PERIPHERALS_TMR1_TD
