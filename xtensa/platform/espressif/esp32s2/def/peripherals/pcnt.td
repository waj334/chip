#ifndef _PERIPHERALS_PCNT_TD
#define _PERIPHERALS_PCNT_TD

include "base.td"

def PCNTPeripheral : PeripheralType<"PCNT", "Pulse Count Controller"> {
  let accessWidth = 32;
  let registers = [
    RepeatingRegister<"U_CONF0", 4, 0x0, 32, [
      Field<"FILTER_THRES", 0, 10, ReadWrite, "This sets the maximum threshold, in APB_CLK cycles, for the filter. Any pulses with width less than this will be ignored when the filter is enabled.">,
      Field<"FILTER_EN", 10, 1, ReadWrite, "This is the enable bit for unit %s's input filter.">,
      Field<"THR_ZERO_EN", 11, 1, ReadWrite, "This is the enable bit for unit %s's zero comparator.">,
      Field<"THR_H_LIM_EN", 12, 1, ReadWrite, "This is the enable bit for unit %s's thr_h_lim comparator.">,
      Field<"THR_L_LIM_EN", 13, 1, ReadWrite, "This is the enable bit for unit %s's thr_l_lim comparator.">,
      Field<"THR_THRES0_EN", 14, 1, ReadWrite, "This is the enable bit for unit %s's thres0 comparator.">,
      Field<"THR_THRES1_EN", 15, 1, ReadWrite, "This is the enable bit for unit %s's thres1 comparator.">,
      Field<"CH0_NEG_MODE", 16, 2, ReadWrite, "This register sets the behavior when the signal input of channel 0 detects a negative edge. 1: Increase the counter. 2: Decrease the counter. 0, 3: No effect on counter.">,
      Field<"CH0_POS_MODE", 18, 2, ReadWrite, "This register sets the behavior when the signal input of channel 0 detects a positive edge. 1: Increase the counter. 2: Decrease the counter. 0, 3: No effect on counter.">,
      Field<"CH0_HCTRL_MODE", 20, 2, ReadWrite, "This register configures how the CH%s_POS_MODE/CH%s_NEG_MODE settings will be modified when the control signal is high. 0: No modification. 1: Invert behavior (increase -> decrease, decrease -> increase). 2, 3: Inhibit counter modification.">,
      Field<"CH0_LCTRL_MODE", 22, 2, ReadWrite, "This register configures how the CH%s_POS_MODE/CH%s_NEG_MODE settings will be modified when the control signal is low. 0: No modification. 1: Invert behavior (increase -> decrease, decrease -> increase). 2, 3: Inhibit counter modification.">,
      Field<"CH1_NEG_MODE", 24, 2, ReadWrite, "This register sets the behavior when the signal input of channel 1 detects a negative edge. 1: Increment the counter. 2: Decrement the counter. 0, 3: No effect on counter.">,
      Field<"CH1_POS_MODE", 26, 2, ReadWrite, "This register sets the behavior when the signal input of channel 1 detects a positive edge. 1: Increment the counter. 2: Decrement the counter. 0, 3: No effect on counter.">,
      Field<"CH1_HCTRL_MODE", 28, 2, ReadWrite, "This register configures how the CH%s_POS_MODE/CH%s_NEG_MODE settings will be modified when the control signal is high. 0: No modification. 1: Invert behavior (increase -> decrease, decrease -> increase). 2, 3: Inhibit counter modification.">,
      Field<"CH1_LCTRL_MODE", 30, 2, ReadWrite, "This register configures how the CH%s_POS_MODE/CH%s_NEG_MODE settings will be modified when the control signal is low. 0: No modification. 1: Invert behavior (increase -> decrease, decrease -> increase). 2, 3: Inhibit counter modification.">,
    ], "Configuration register 0 for unit %s">,
    RepeatingRegister<"U_CONF1", 4, 0x4, 32, [
      Field<"CNT_THRES0", 0, 16, ReadWrite, "This register is used to configure the thres0 value for unit %s.">,
      Field<"CNT_THRES1", 16, 16, ReadWrite, "This register is used to configure the thres1 value for unit %s.">,
    ], "Configuration register 1 for unit %s">,
    RepeatingRegister<"U_CONF2", 4, 0x8, 32, [
      Field<"CNT_H_LIM", 0, 16, ReadWrite, "This register is used to configure the thr_h_lim value for unit %s.">,
      Field<"CNT_L_LIM", 16, 16, ReadWrite, "This register is used to configure the thr_l_lim value for unit %s.">,
    ], "Configuration register 2 for unit %s">,
    RepeatingRegister<"U_CNT", 4, 0x30, 32, [
      Field<"CNT", 0, 16, Read, "This register stores the current pulse count value for unit %s.">,
    ], "Counter value for unit %s">,
    Register<"INT_RAW", 0x40, 32, [
      Field<"CNT_THR_EVENT_U0", 0, 1, Read, "The raw interrupt status bit for the PCNT_CNT_THR_EVENT_U0_INT interrupt.">,
      Field<"CNT_THR_EVENT_U1", 1, 1, Read, "The raw interrupt status bit for the PCNT_CNT_THR_EVENT_U1_INT interrupt.">,
      Field<"CNT_THR_EVENT_U2", 2, 1, Read, "The raw interrupt status bit for the PCNT_CNT_THR_EVENT_U2_INT interrupt.">,
      Field<"CNT_THR_EVENT_U3", 3, 1, Read, "The raw interrupt status bit for the PCNT_CNT_THR_EVENT_U3_INT interrupt.">,
    ], "Interrupt raw status register">,
    Register<"INT_ST", 0x44, 32, [
      Field<"CNT_THR_EVENT_U0", 0, 1, Read, "The masked interrupt status bit for the PCNT_CNT_THR_EVENT_U0_INT interrupt.">,
      Field<"CNT_THR_EVENT_U1", 1, 1, Read, "The masked interrupt status bit for the PCNT_CNT_THR_EVENT_U1_INT interrupt.">,
      Field<"CNT_THR_EVENT_U2", 2, 1, Read, "The masked interrupt status bit for the PCNT_CNT_THR_EVENT_U2_INT interrupt.">,
      Field<"CNT_THR_EVENT_U3", 3, 1, Read, "The masked interrupt status bit for the PCNT_CNT_THR_EVENT_U3_INT interrupt.">,
    ], "Interrupt status register">,
    Register<"INT_ENA", 0x48, 32, [
      Field<"CNT_THR_EVENT_U0", 0, 1, ReadWrite, "The interrupt enable bit for the PCNT_CNT_THR_EVENT_U0_INT interrupt.">,
      Field<"CNT_THR_EVENT_U1", 1, 1, ReadWrite, "The interrupt enable bit for the PCNT_CNT_THR_EVENT_U1_INT interrupt.">,
      Field<"CNT_THR_EVENT_U2", 2, 1, ReadWrite, "The interrupt enable bit for the PCNT_CNT_THR_EVENT_U2_INT interrupt.">,
      Field<"CNT_THR_EVENT_U3", 3, 1, ReadWrite, "The interrupt enable bit for the PCNT_CNT_THR_EVENT_U3_INT interrupt.">,
    ], "Interrupt enable register">,
    Register<"INT_CLR", 0x4c, 32, [
      Field<"CNT_THR_EVENT_U0", 0, 1, Write, "Set this bit to clear the PCNT_CNT_THR_EVENT_U0_INT interrupt.">,
      Field<"CNT_THR_EVENT_U1", 1, 1, Write, "Set this bit to clear the PCNT_CNT_THR_EVENT_U1_INT interrupt.">,
      Field<"CNT_THR_EVENT_U2", 2, 1, Write, "Set this bit to clear the PCNT_CNT_THR_EVENT_U2_INT interrupt.">,
      Field<"CNT_THR_EVENT_U3", 3, 1, Write, "Set this bit to clear the PCNT_CNT_THR_EVENT_U3_INT interrupt.">,
    ], "Interrupt clear register">,
    RepeatingRegister<"U_STATUS", 4, 0x50, 32, [
      Field<"ZERO_MODE", 0, 2, Read, "The pulse counter status of PCNT_U%s corresponding to 0. 0: pulse counter decreases from positive to 0. 1: pulse counter increases from negative to 0. 2: pulse counter is negative. 3: pulse counter is positive.">,
      Field<"THRES1", 2, 1, Read, "The latched value of thres1 event of PCNT_U%s when threshold event interrupt is valid. 1: the current pulse counter equals to thres1 and thres1 event is valid. 0: others.">,
      Field<"THRES0", 3, 1, Read, "The latched value of thres0 event of PCNT_U%s when threshold event interrupt is valid. 1: the current pulse counter equals to thres0 and thres0 event is valid. 0: others.">,
      Field<"L_LIM", 4, 1, Read, "The latched value of low limit event of PCNT_U%s when threshold event interrupt is valid. 1: the current pulse counter equals to thr_l_lim and low limit event is valid. 0: others.">,
      Field<"H_LIM", 5, 1, Read, "The latched value of high limit event of PCNT_U%s when threshold event interrupt is valid. 1: the current pulse counter equals to thr_h_lim and high limit event is valid. 0: others.">,
      Field<"ZERO", 6, 1, Read, "The latched value of zero threshold event of PCNT_U%s when threshold event interrupt is valid. 1: the current pulse counter equals to 0 and zero threshold event is valid. 0: others.">,
    ], "PNCT UNIT%s status register">,
    Register<"CTRL", 0x60, 32, [
      Field<"CNT_RST_U0", 0, 1, ReadWrite, "Set this bit to clear unit 0's counter.">,
      Field<"CNT_PAUSE_U0", 1, 1, ReadWrite, "Set this bit to freeze unit 1's counter.">,
      Field<"CNT_RST_U1", 2, 1, ReadWrite, "Set this bit to clear unit 2's counter.">,
      Field<"CNT_PAUSE_U1", 3, 1, ReadWrite, "Set this bit to freeze unit 3's counter.">,
      Field<"CNT_RST_U2", 4, 1, ReadWrite, "Set this bit to clear unit 4's counter.">,
      Field<"CNT_PAUSE_U2", 5, 1, ReadWrite, "Set this bit to freeze unit 5's counter.">,
      Field<"CNT_RST_U3", 6, 1, ReadWrite, "Set this bit to clear unit 6's counter.">,
      Field<"CNT_PAUSE_U3", 7, 1, ReadWrite, "Set this bit to freeze unit 7's counter.">,
      Field<"CLK_EN", 16, 1, ReadWrite, "The registers clock gate enable signal of PCNT module. 1: the registers can be read and written by application. 0: the registers can not be read or written by application">,
    ], "Control register for all counters">,
    Register<"DATE", 0xfc, 32, [
      Field<"DATE", 0, 32, ReadWrite, "This is the PCNT version control register.">,
    ], "PCNT version control register">,
  ];
}

class PCNTInstance<string Name, int Base> : PeripheralInstance<Name, Base, PCNTPeripheral>;
def PCNT : PCNTInstance<"PCNT", 0x3f417000>;

#endif // _PERIPHERALS_PCNT_TD
