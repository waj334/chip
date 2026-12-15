#ifndef _PERIPHERALS_SYSTIMER_TD
#define _PERIPHERALS_SYSTIMER_TD

include "base.td"

def SYSTIMERPeripheral : PeripheralType<"SYSTIMER", "System Timer"> {
  let accessWidth = 32;
  let registers = [
    Register<"CONF", 0x0, 32, [
      Field<"CLK_FO", 0, 1, ReadWrite, "System timer clock force enable.">,
      Field<"CLK_EN", 31, 1, ReadWrite, "Register clock enable.">,
    ], "Configure system timer clock">,
    Register<"LOAD", 0x4, 32, [
      Field<"TIMER_LOAD", 31, 1, Write, "Set this bit to 1, the value stored in SYSTIMER_TIMER_LOAD_HI and in SYSTIMER_TIMER_LOAD_LO will be loaded to system timer">,
    ], "Load value to system timer">,
    Register<"LOAD_HI", 0x8, 32, [
      Field<"TIMER_LOAD_HI", 0, 32, ReadWrite, "The value to be loaded into system timer, high 32 bits.">,
    ], "High 32 bits to be loaded to system timer">,
    Register<"LOAD_LO", 0xc, 32, [
      Field<"TIMER_LOAD_LO", 0, 32, ReadWrite, "The value to be loaded into system timer, low 32 bits.">,
    ], "Low 32 bits to be loaded to system timer">,
    Register<"STEP", 0x10, 32, [
      Field<"TIMER_XTAL_STEP", 0, 10, ReadWrite, "Set system timer increment step when using XTAL_CLK.">,
      Field<"TIMER_PLL_STEP", 10, 10, ReadWrite, "Set system timer increment step when using PLL_CLK">,
    ], "System timer accumulation step">,
    Register<"TARGET0_HI", 0x14, 32, [
      Field<"TIMER_TARGET0_HI", 0, 32, ReadWrite, "System timer target 0, high 32 bits.">,
    ], "System timer target 0, high 32 bits">,
    Register<"TARGET0_LO", 0x18, 32, [
      Field<"TIMER_TARGET0_LO", 0, 32, ReadWrite, "System timer target 0, low 32 bits.">,
    ], "System timer target 0, low 32 bits">,
    Register<"TARGET1_HI", 0x1c, 32, [
      Field<"TIMER_TARGET1_HI", 0, 32, ReadWrite, "System timer target 1, high 32 bits.">,
    ], "System timer target 1, high 32 bits">,
    Register<"TARGET1_LO", 0x20, 32, [
      Field<"TIMER_TARGET1_LO", 0, 32, ReadWrite, "System timer target 1, low 32 bits.">,
    ], "System timer target 1, low 32 bits">,
    Register<"TARGET2_HI", 0x24, 32, [
      Field<"TIMER_TARGET2_HI", 0, 32, ReadWrite, "System timer target 2, high 32 bits.">,
    ], "System timer target 2, high 32 bits">,
    Register<"TARGET2_LO", 0x28, 32, [
      Field<"TIMER_TARGET2_LO", 0, 32, ReadWrite, "System timer target 2, low 32 bits.">,
    ], "System timer target 2, low 32 bits">,
    Register<"TARGET0_CONF", 0x2c, 32, [
      Field<"TARGET0_PERIOD", 0, 30, ReadWrite, "Set alarm period for system timer target 0, only valid in periodic alarms mode.">,
      Field<"TARGET0_PERIOD_MODE", 30, 1, ReadWrite, "Set work mode for system timer target 0. 0: work in a timedelay alarm mode; 1: work in periodic alarms mode.">,
      Field<"TARGET0_WORK_EN", 31, 1, ReadWrite, "System timer target 0 work enable.">,
    ], "Configure work mode for system timer target 0">,
    Register<"TARGET1_CONF", 0x30, 32, [
      Field<"TARGET1_PERIOD", 0, 30, ReadWrite, "Set alarm period for system timer target 1, only valid in periodic alarms mode.">,
      Field<"TARGET1_PERIOD_MODE", 30, 1, ReadWrite, "Set work mode for system timer target 1. 0: work in a timedelay alarm mode; 1: work in periodic alarms mode.">,
      Field<"TARGET1_WORK_EN", 31, 1, ReadWrite, "System timer target 1 work enable.">,
    ], "Configure work mode for system timer target 1">,
    Register<"TARGET2_CONF", 0x34, 32, [
      Field<"TARGET2_PERIOD", 0, 30, ReadWrite, "Set alarm period for system timer target 2, only valid in periodic alarms mode.">,
      Field<"TARGET2_PERIOD_MODE", 30, 1, ReadWrite, "Set work mode for system timer target 2. 0: work in a timedelay alarm mode; 1: work in periodic alarms mode.">,
      Field<"TARGET2_WORK_EN", 31, 1, ReadWrite, "System timer target 2 work enable.">,
    ], "Configure work mode for system timer target 2">,
    Register<"UNIT0_OP", 0x38, 32, [
      Field<"TIMER_UNIT0_VALUE_VALID", 30, 1, Read, "Check if it is valid to read out timer value from registers. 0: Not ready to read timer value from registers; 1: Ready to read timer value from registers">,
      Field<"TIMER_UNIT0_UPDATE", 31, 1, Write, "Update system timer value to registers.">,
    ], "Read out system timer value">,
    Register<"UNIT0_VALUE_HI", 0x3c, 32, [
      Field<"TIMER_VALUE_HI", 0, 32, Read, "System timer value, high 32 bits.">,
    ], "System timer value, high 32 bits">,
    Register<"UNIT0_VALUE_LO", 0x40, 32, [
      Field<"TIMER_VALUE_LO", 0, 32, Read, "System timer value, low 32 bits.">,
    ], "System timer value, low 32 bits">,
    Register<"INT_ENA", 0x44, 32, [
      Field<"TARGET0_INT_ENA", 0, 1, ReadWrite, "Interrupt enable bit of system timer target 0.">,
      Field<"TARGET1_INT_ENA", 1, 1, ReadWrite, "Interrupt enable bit of system timer target 1.">,
      Field<"TARGET2_INT_ENA", 2, 1, ReadWrite, "Interrupt enable bit of system timer target 2.">,
    ], "System timer interrupt enable">,
    Register<"INT_RAW", 0x48, 32, [
      Field<"INT0_RAW", 0, 1, Read, "Interrupt raw bit of system timer target 0.">,
      Field<"INT1_RAW", 1, 1, Read, "Interrupt raw bit of system timer target 1.">,
      Field<"INT2_RAW", 2, 1, Read, "Interrupt raw bit of system timer target 2.">,
    ], "System timer interrupt raw">,
    Register<"INT_CLR", 0x4c, 32, [
      Field<"TARGET0_INT_CLR", 0, 1, Write, "Interrupt clear bit of system timer target 0.">,
      Field<"TARGET1_INT_CLR", 1, 1, Write, "Interrupt clear bit of system timer target 1.">,
      Field<"TARGET2_INT_CLR", 2, 1, Write, "Interrupt clear bit of system timer target 2.">,
    ], "System timer interrupt clear">,
    Register<"DATE", 0xfc, 32, [
      Field<"DATE", 0, 32, ReadWrite, "Version control register">,
    ], "Version control register">,
  ];
}

class SYSTIMERInstance<string Name, int Base> : PeripheralInstance<Name, Base, SYSTIMERPeripheral>;
def SYSTIMER : SYSTIMERInstance<"SYSTIMER", 0x3f423000>;

#endif // _PERIPHERALS_SYSTIMER_TD
