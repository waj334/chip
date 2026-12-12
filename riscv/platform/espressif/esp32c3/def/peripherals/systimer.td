#ifndef _PERIPHERALS_SYSTIMER_TD
#define _PERIPHERALS_SYSTIMER_TD

include "base.td"

def SYSTIMERPeripheral : PeripheralType<"SYSTIMER", "System Timer"> {
  let accessWidth = 32;
  let registers = [
    Register<"CONF", 0x0, 32, [
      Field<"SYSTIMER_CLK_FO", 0, 1, ReadWrite, "systimer clock force on">,
      Field<"TARGET2_WORK_EN", 22, 1, ReadWrite, "target2 work enable">,
      Field<"TARGET1_WORK_EN", 23, 1, ReadWrite, "target1 work enable">,
      Field<"TARGET0_WORK_EN", 24, 1, ReadWrite, "target0 work enable">,
      Field<"TIMER_UNIT1_CORE1_STALL_EN", 25, 1, ReadWrite, "If timer unit1 is stalled when core1 stalled">,
      Field<"TIMER_UNIT1_CORE0_STALL_EN", 26, 1, ReadWrite, "If timer unit1 is stalled when core0 stalled">,
      Field<"TIMER_UNIT0_CORE1_STALL_EN", 27, 1, ReadWrite, "If timer unit0 is stalled when core1 stalled">,
      Field<"TIMER_UNIT0_CORE0_STALL_EN", 28, 1, ReadWrite, "If timer unit0 is stalled when core0 stalled">,
      Field<"TIMER_UNIT1_WORK_EN", 29, 1, ReadWrite, "timer unit1 work enable">,
      Field<"TIMER_UNIT0_WORK_EN", 30, 1, ReadWrite, "timer unit0 work enable">,
      Field<"CLK_EN", 31, 1, ReadWrite, "register file clk gating">,
    ], "SYSTIMER_CONF.">,
    Register<"UNIT0_OP", 0x4, 32, [
      Field<"TIMER_UNIT0_VALUE_VALID", 29, 1, ReadWriteOneToClear, "reg_timer_unit0_value_valid">,
      Field<"TIMER_UNIT0_UPDATE", 30, 1, WriteOneToSet, "update timer_unit0">,
    ], "SYSTIMER_UNIT0_OP.">,
    Register<"UNIT1_OP", 0x8, 32, [
      Field<"TIMER_UNIT1_VALUE_VALID", 29, 1, ReadWriteOneToClear, "timer value is sync and valid">,
      Field<"TIMER_UNIT1_UPDATE", 30, 1, WriteOneToSet, "update timer unit1">,
    ], "SYSTIMER_UNIT1_OP.">,
    Register<"UNIT0_LOAD_HI", 0xc, 32, [
      Field<"TIMER_UNIT0_LOAD_HI", 0, 20, ReadWrite, "timer unit0 load high 32 bit">,
    ], "SYSTIMER_UNIT0_LOAD_HI.">,
    Register<"UNIT0_LOAD_LO", 0x10, 32, [
      Field<"TIMER_UNIT0_LOAD_LO", 0, 32, ReadWrite, "timer unit0 load low 32 bit">,
    ], "SYSTIMER_UNIT0_LOAD_LO.">,
    Register<"UNIT1_LOAD_HI", 0x14, 32, [
      Field<"TIMER_UNIT1_LOAD_HI", 0, 20, ReadWrite, "timer unit1 load high 32 bit">,
    ], "SYSTIMER_UNIT1_LOAD_HI.">,
    Register<"UNIT1_LOAD_LO", 0x18, 32, [
      Field<"TIMER_UNIT1_LOAD_LO", 0, 32, ReadWrite, "timer unit1 load low 32 bit">,
    ], "SYSTIMER_UNIT1_LOAD_LO.">,
    Register<"TARGET0_HI", 0x1c, 32, [
      Field<"TIMER_TARGET0_HI", 0, 20, ReadWrite, "timer taget0 high 32 bit">,
    ], "SYSTIMER_TARGET0_HI.">,
    Register<"TARGET0_LO", 0x20, 32, [
      Field<"TIMER_TARGET0_LO", 0, 32, ReadWrite, "timer taget0 low 32 bit">,
    ], "SYSTIMER_TARGET0_LO.">,
    Register<"TARGET1_HI", 0x24, 32, [
      Field<"TIMER_TARGET1_HI", 0, 20, ReadWrite, "timer taget1 high 32 bit">,
    ], "SYSTIMER_TARGET1_HI.">,
    Register<"TARGET1_LO", 0x28, 32, [
      Field<"TIMER_TARGET1_LO", 0, 32, ReadWrite, "timer taget1 low 32 bit">,
    ], "SYSTIMER_TARGET1_LO.">,
    Register<"TARGET2_HI", 0x2c, 32, [
      Field<"TIMER_TARGET2_HI", 0, 20, ReadWrite, "timer taget2 high 32 bit">,
    ], "SYSTIMER_TARGET2_HI.">,
    Register<"TARGET2_LO", 0x30, 32, [
      Field<"TIMER_TARGET2_LO", 0, 32, ReadWrite, "timer taget2 low 32 bit">,
    ], "SYSTIMER_TARGET2_LO.">,
    Register<"TARGET0_CONF", 0x34, 32, [
      Field<"TARGET0_PERIOD", 0, 26, ReadWrite, "target0 period">,
      Field<"TARGET0_PERIOD_MODE", 30, 1, ReadWrite, "Set target0 to period mode">,
      Field<"TARGET0_TIMER_UNIT_SEL", 31, 1, ReadWrite, "select which unit to compare">,
    ], "SYSTIMER_TARGET0_CONF.">,
    Register<"TARGET1_CONF", 0x38, 32, [
      Field<"TARGET1_PERIOD", 0, 26, ReadWrite, "target1 period">,
      Field<"TARGET1_PERIOD_MODE", 30, 1, ReadWrite, "Set target1 to period mode">,
      Field<"TARGET1_TIMER_UNIT_SEL", 31, 1, ReadWrite, "select which unit to compare">,
    ], "SYSTIMER_TARGET1_CONF.">,
    Register<"TARGET2_CONF", 0x3c, 32, [
      Field<"TARGET2_PERIOD", 0, 26, ReadWrite, "target2 period">,
      Field<"TARGET2_PERIOD_MODE", 30, 1, ReadWrite, "Set target2 to period mode">,
      Field<"TARGET2_TIMER_UNIT_SEL", 31, 1, ReadWrite, "select which unit to compare">,
    ], "SYSTIMER_TARGET2_CONF.">,
    Register<"UNIT0_VALUE_HI", 0x40, 32, [
      Field<"TIMER_UNIT0_VALUE_HI", 0, 20, Read, "timer read value high 32bit">,
    ], "SYSTIMER_UNIT0_VALUE_HI.">,
    Register<"UNIT0_VALUE_LO", 0x44, 32, [
      Field<"TIMER_UNIT0_VALUE_LO", 0, 32, Read, "timer read value low 32bit">,
    ], "SYSTIMER_UNIT0_VALUE_LO.">,
    Register<"UNIT1_VALUE_HI", 0x48, 32, [
      Field<"TIMER_UNIT1_VALUE_HI", 0, 20, Read, "timer read value high 32bit">,
    ], "SYSTIMER_UNIT1_VALUE_HI.">,
    Register<"UNIT1_VALUE_LO", 0x4c, 32, [
      Field<"TIMER_UNIT1_VALUE_LO", 0, 32, Read, "timer read value low 32bit">,
    ], "SYSTIMER_UNIT1_VALUE_LO.">,
    Register<"COMP0_LOAD", 0x50, 32, [
      Field<"TIMER_COMP0_LOAD", 0, 1, WriteOneToSet, "timer comp0 load value">,
    ], "SYSTIMER_COMP0_LOAD.">,
    Register<"COMP1_LOAD", 0x54, 32, [
      Field<"TIMER_COMP1_LOAD", 0, 1, WriteOneToSet, "timer comp1 load value">,
    ], "SYSTIMER_COMP1_LOAD.">,
    Register<"COMP2_LOAD", 0x58, 32, [
      Field<"TIMER_COMP2_LOAD", 0, 1, WriteOneToSet, "timer comp2 load value">,
    ], "SYSTIMER_COMP2_LOAD.">,
    Register<"UNIT0_LOAD", 0x5c, 32, [
      Field<"TIMER_UNIT0_LOAD", 0, 1, WriteOneToSet, "timer unit0 load value">,
    ], "SYSTIMER_UNIT0_LOAD.">,
    Register<"UNIT1_LOAD", 0x60, 32, [
      Field<"TIMER_UNIT1_LOAD", 0, 1, WriteOneToSet, "timer unit1 load value">,
    ], "SYSTIMER_UNIT1_LOAD.">,
    Register<"INT_ENA", 0x64, 32, [
      Field<"TARGET0_INT_ENA", 0, 1, ReadWrite, "interupt0 enable">,
      Field<"TARGET1_INT_ENA", 1, 1, ReadWrite, "interupt1 enable">,
      Field<"TARGET2_INT_ENA", 2, 1, ReadWrite, "interupt2 enable">,
    ], "SYSTIMER_INT_ENA.">,
    Register<"INT_RAW", 0x68, 32, [
      Field<"TARGET0_INT_RAW", 0, 1, ReadWriteOneToClear, "interupt0 raw">,
      Field<"TARGET1_INT_RAW", 1, 1, ReadWriteOneToClear, "interupt1 raw">,
      Field<"TARGET2_INT_RAW", 2, 1, ReadWriteOneToClear, "interupt2 raw">,
    ], "SYSTIMER_INT_RAW.">,
    Register<"INT_CLR", 0x6c, 32, [
      Field<"TARGET0_INT_CLR", 0, 1, WriteOneToClear, "interupt0 clear">,
      Field<"TARGET1_INT_CLR", 1, 1, WriteOneToClear, "interupt1 clear">,
      Field<"TARGET2_INT_CLR", 2, 1, WriteOneToClear, "interupt2 clear">,
    ], "SYSTIMER_INT_CLR.">,
    Register<"INT_ST", 0x70, 32, [
      Field<"TARGET0_INT_ST", 0, 1, Read, "reg_target0_int_st">,
      Field<"TARGET1_INT_ST", 1, 1, Read, "reg_target1_int_st">,
      Field<"TARGET2_INT_ST", 2, 1, Read, "reg_target2_int_st">,
    ], "SYSTIMER_INT_ST.">,
    Register<"DATE", 0xfc, 32, [
      Field<"DATE", 0, 32, ReadWrite, "reg_date">,
    ], "SYSTIMER_DATE.">,
  ];
}

class SYSTIMERInstance<string Name, int Base> : PeripheralInstance<Name, Base, SYSTIMERPeripheral>;
def SYSTIMER : SYSTIMERInstance<"SYSTIMER", 0x60023000>;

#endif // _PERIPHERALS_SYSTIMER_TD
