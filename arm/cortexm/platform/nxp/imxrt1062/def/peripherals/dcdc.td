#ifndef _PERIPHERALS_DCDC_TD
#define _PERIPHERALS_DCDC_TD

include "base.td"

def DCDCPeripheral : PeripheralType<"DCDC", "DCDC"> {
  let accessWidth = 32;
  let registers = [
    Register<"REG0", 0x0, 32, [
      Field<"PWD_ZCD", 0, 1, ReadWrite, "power down the zero cross detection function for discontinuous conductor mode">,
      Field<"DISABLE_AUTO_CLK_SWITCH", 1, 1, ReadWrite, "Disable automatic clock switch from internal osc to xtal clock.">,
      Field<"SEL_CLK", 2, 1, ReadWrite, "select 24 MHz Crystal clock for DCDC, when dcdc_disable_auto_clk_switch is set.">,
      Field<"PWD_OSC_INT", 3, 1, ReadWrite, "Power down internal osc. Only set this bit, when 24 MHz crystal osc is available">,
      Field<"PWD_CUR_SNS_CMP", 4, 1, ReadWrite, "The power down signal of the current detector.">,
      Field<"CUR_SNS_THRSH", 5, 3, ReadWrite, "Set the threshold of current detector, if the peak current of the inductor exceeds the threshold, the current detector will assert">,
      Field<"PWD_OVERCUR_DET", 8, 1, ReadWrite, "power down overcurrent detection comparator">,
      Field<"OVERCUR_TRIG_ADJ", 9, 2, ReadWrite, "The threshold of over current detection in run mode and power save mode: run mode power save mode 0x0 1 A 0">,
      Field<"PWD_CMP_BATT_DET", 11, 1, ReadWrite, "set to \"1\" to power down the low voltage detection comparator">,
      Field<"ADJ_POSLIMIT_BUCK", 12, 4, ReadWrite, "adjust value to poslimit_buck register">,
      Field<"EN_LP_OVERLOAD_SNS", 16, 1, ReadWrite, "enable the overload detection in power save mode, if current is larger than the overloading threshold (typical value is 50 mA), DCDC will switch to the run mode automatically">,
      Field<"PWD_HIGH_VOLT_DET", 17, 1, ReadWrite, "power down overvoltage detection comparator">,
      Field<"LP_OVERLOAD_THRSH", 18, 2, ReadWrite, "the threshold of the counting number of charging times during the period that lp_overload_freq_sel sets in power save mode">,
      Field<"LP_OVERLOAD_FREQ_SEL", 20, 1, ReadWrite, "the period of counting the charging times in power save mode 0: eight 32k cycle 1: sixteen 32k cycle">,
      Field<"LP_HIGH_HYS", 21, 1, ReadWrite, "Adjust hysteretic value in low power from 12.5mV to 25mV">,
      Field<"PWD_CMP_OFFSET", 26, 1, ReadWrite, "power down output range comparator">,
      Field<"XTALOK_DISABLE", 27, 1, ReadWrite, "1'b1: Disable xtalok detection circuit 1'b0: Enable xtalok detection circuit">,
      Field<"CURRENT_ALERT_RESET", 28, 1, ReadWrite, "reset current alert signal">,
      Field<"XTAL_24M_OK", 29, 1, ReadWrite, "set to 1 to switch internal ring osc to xtal 24M">,
      Field<"STS_DC_OK", 31, 1, Read, "Status register to indicate DCDC status. 1'b1: DCDC already settled 1'b0: DCDC is settling">,
    ], "DCDC Register 0">,
    Register<"REG1", 0x4, 32, [
      Field<"REG_FBK_SEL", 7, 2, ReadWrite, "select the feedback point of the internal regulator">,
      Field<"REG_RLOAD_SW", 9, 1, ReadWrite, "control the load resistor of the internal regulator of DCDC, the load resistor is connected as default \"1\", and need set to \"0\" to disconnect the load resistor">,
      Field<"LP_CMP_ISRC_SEL", 12, 2, ReadWrite, "set the current bias of low power comparator 0x0: 50 nA 0x1: 100 nA 0x2: 200 nA 0x3: 400 nA">,
      Field<"LOOPCTRL_HST_THRESH", 21, 1, ReadWrite, "increase the threshold detection for common mode analog comparator">,
      Field<"LOOPCTRL_EN_HYST", 23, 1, ReadWrite, "Enable hysteresis in switching converter common mode analog comparators">,
      Field<"VBG_TRIM", 24, 5, ReadWrite, "trim bandgap voltage">,
    ], "DCDC Register 1">,
    Register<"REG2", 0x8, 32, [
      Field<"LOOPCTRL_DC_C", 0, 2, ReadWrite, "Ratio of integral control parameter to proportional control parameter in the switching DC-DC converter, and can be used to optimize efficiency and loop response">,
      Field<"LOOPCTRL_DC_R", 2, 4, ReadWrite, "Magnitude of proportional control parameter in the switching DC-DC converter control loop.">,
      Field<"LOOPCTRL_DC_FF", 6, 3, ReadWrite, "Two's complement feed forward step in duty cycle in the switching DC-DC converter">,
      Field<"LOOPCTRL_EN_RCSCALE", 9, 3, ReadWrite, "Enable analog circuit of DC-DC converter to respond faster under transient load conditions.">,
      Field<"LOOPCTRL_RCSCALE_THRSH", 12, 1, ReadWrite, "Increase the threshold detection for RC scale circuit.">,
      Field<"LOOPCTRL_HYST_SIGN", 13, 1, ReadWrite, "Invert the sign of the hysteresis in DC-DC analog comparators.">,
      Field<"DISABLE_PULSE_SKIP", 27, 1, ReadWrite, "Set to \"0\" : stop charging if the duty cycle is lower than what set by dcdc_neglimit_in">,
      Field<"DCM_SET_CTRL", 28, 1, ReadWrite, "Set high to improve the transition from heavy load to light load">,
    ], "DCDC Register 2">,
    Register<"REG3", 0xc, 32, [
      Field<"TRG", 0, 5, ReadWrite, "Target value of VDD_SOC, 25 mV each step 0x0: 0.8V 0xE: 1.15V 0x1F:1.575V">,
      Field<"TARGET_LP", 8, 3, ReadWrite, "Target value of standby (low power) mode 0x0: 0">,
      Field<"MINPWR_DC_HALFCLK", 24, 1, ReadWrite, "Set DCDC clock to half freqeuncy for continuous mode">,
      Field<"MISC_DELAY_TIMING", 27, 1, ReadWrite, "Ajust delay to reduce ground noise">,
      Field<"MISC_DISABLEFET_LOGIC", 28, 1, ReadWrite, "Reserved">,
      Field<"DISABLE_STEP", 30, 1, ReadWrite, "Disable stepping for the output VDD_SOC of DCDC">,
    ], "DCDC Register 3">,
  ];
}

class DCDCInstance<string Name, int Base> : PeripheralInstance<Name, Base, DCDCPeripheral>;
def DCDC : DCDCInstance<"DCDC", 0x40080000>;

#endif // _PERIPHERALS_DCDC_TD
