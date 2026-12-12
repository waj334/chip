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
    ], "Configure system timer clock">,
    Register<"UNIT0_OP", 0x4, 32, [
      Field<"TIMER_UNIT0_VALUE_VALID", 29, 1, ReadWriteOneToClear, "timer value is sync and valid">,
      Field<"TIMER_UNIT0_UPDATE", 30, 1, WriteOneToSet, "update timer_unit0">,
    ], "system timer unit0 value update register">,
    Register<"UNIT1_OP", 0x8, 32, [
      Field<"TIMER_UNIT1_VALUE_VALID", 29, 1, ReadWriteOneToClear, "timer value is sync and valid">,
      Field<"TIMER_UNIT1_UPDATE", 30, 1, WriteOneToSet, "update timer unit1">,
    ], "system timer unit1 value update register">,
    Register<"UNIT0_LOAD_HI", 0xc, 32, [
      Field<"TIMER_UNIT0_LOAD_HI", 0, 20, ReadWrite, "timer unit0 load high 20 bits">,
    ], "system timer unit0 value high load register">,
    Register<"UNIT0_LOAD_LO", 0x10, 32, [
      Field<"TIMER_UNIT0_LOAD_LO", 0, 32, ReadWrite, "timer unit0 load low 32 bits">,
    ], "system timer unit0 value low load register">,
    Register<"UNIT1_LOAD_HI", 0x14, 32, [
      Field<"TIMER_UNIT1_LOAD_HI", 0, 20, ReadWrite, "timer unit1 load high 20 bits">,
    ], "system timer unit1 value high load register">,
    Register<"UNIT1_LOAD_LO", 0x18, 32, [
      Field<"TIMER_UNIT1_LOAD_LO", 0, 32, ReadWrite, "timer unit1 load low 32 bits">,
    ], "system timer unit1 value low load register">,
    Register<"TARGET0_HI", 0x1c, 32, [
      Field<"TIMER_TARGET0_HI", 0, 20, ReadWrite, "timer taget0 high 20 bits">,
    ], "system timer comp0 value high register">,
    Register<"TARGET0_LO", 0x20, 32, [
      Field<"TIMER_TARGET0_LO", 0, 32, ReadWrite, "timer taget0 low 32 bits">,
    ], "system timer comp0 value low register">,
    Register<"TARGET1_HI", 0x24, 32, [
      Field<"TIMER_TARGET1_HI", 0, 20, ReadWrite, "timer taget1 high 20 bits">,
    ], "system timer comp1 value high register">,
    Register<"TARGET1_LO", 0x28, 32, [
      Field<"TIMER_TARGET1_LO", 0, 32, ReadWrite, "timer taget1 low 32 bits">,
    ], "system timer comp1 value low register">,
    Register<"TARGET2_HI", 0x2c, 32, [
      Field<"TIMER_TARGET2_HI", 0, 20, ReadWrite, "timer taget2 high 20 bits">,
    ], "system timer comp2 value high register">,
    Register<"TARGET2_LO", 0x30, 32, [
      Field<"TIMER_TARGET2_LO", 0, 32, ReadWrite, "timer taget2 low 32 bits">,
    ], "system timer comp2 value low register">,
    Register<"TARGET0_CONF", 0x34, 32, [
      Field<"TARGET0_PERIOD", 0, 26, ReadWrite, "target0 period">,
      Field<"TARGET0_PERIOD_MODE", 30, 1, ReadWrite, "Set target0 to period mode">,
      Field<"TARGET0_TIMER_UNIT_SEL", 31, 1, ReadWrite, "select which unit to compare">,
    ], "system timer comp0 target mode register">,
    Register<"TARGET1_CONF", 0x38, 32, [
      Field<"TARGET1_PERIOD", 0, 26, ReadWrite, "target1 period">,
      Field<"TARGET1_PERIOD_MODE", 30, 1, ReadWrite, "Set target1 to period mode">,
      Field<"TARGET1_TIMER_UNIT_SEL", 31, 1, ReadWrite, "select which unit to compare">,
    ], "system timer comp1 target mode register">,
    Register<"TARGET2_CONF", 0x3c, 32, [
      Field<"TARGET2_PERIOD", 0, 26, ReadWrite, "target2 period">,
      Field<"TARGET2_PERIOD_MODE", 30, 1, ReadWrite, "Set target2 to period mode">,
      Field<"TARGET2_TIMER_UNIT_SEL", 31, 1, ReadWrite, "select which unit to compare">,
    ], "system timer comp2 target mode register">,
    Register<"UNIT0_VALUE_HI", 0x40, 32, [
      Field<"TIMER_UNIT0_VALUE_HI", 0, 20, Read, "timer read value high 20bits">,
    ], "system timer unit0 value high register">,
    Register<"UNIT0_VALUE_LO", 0x44, 32, [
      Field<"TIMER_UNIT0_VALUE_LO", 0, 32, Read, "timer read value low 32bits">,
    ], "system timer unit0 value low register">,
    Register<"UNIT1_VALUE_HI", 0x48, 32, [
      Field<"TIMER_UNIT1_VALUE_HI", 0, 20, Read, "timer read value high 20bits">,
    ], "system timer unit1 value high register">,
    Register<"UNIT1_VALUE_LO", 0x4c, 32, [
      Field<"TIMER_UNIT1_VALUE_LO", 0, 32, Read, "timer read value low 32bits">,
    ], "system timer unit1 value low register">,
    Register<"COMP0_LOAD", 0x50, 32, [
      Field<"TIMER_COMP0_LOAD", 0, 1, WriteOneToSet, "timer comp0 sync enable signal">,
    ], "system timer comp0 conf sync register">,
    Register<"COMP1_LOAD", 0x54, 32, [
      Field<"TIMER_COMP1_LOAD", 0, 1, WriteOneToSet, "timer comp1 sync enable signal">,
    ], "system timer comp1 conf sync register">,
    Register<"COMP2_LOAD", 0x58, 32, [
      Field<"TIMER_COMP2_LOAD", 0, 1, WriteOneToSet, "timer comp2 sync enable signal">,
    ], "system timer comp2 conf sync register">,
    Register<"UNIT0_LOAD", 0x5c, 32, [
      Field<"TIMER_UNIT0_LOAD", 0, 1, WriteOneToSet, "timer unit0 sync enable signal">,
    ], "system timer unit0 conf sync register">,
    Register<"UNIT1_LOAD", 0x60, 32, [
      Field<"TIMER_UNIT1_LOAD", 0, 1, WriteOneToSet, "timer unit1 sync enable signal">,
    ], "system timer unit1 conf sync register">,
    Register<"INT_ENA", 0x64, 32, [
      Field<"TARGET0_INT_ENA", 0, 1, ReadWrite, "interupt0 enable">,
      Field<"TARGET1_INT_ENA", 1, 1, ReadWrite, "interupt1 enable">,
      Field<"TARGET2_INT_ENA", 2, 1, ReadWrite, "interupt2 enable">,
    ], "systimer interrupt enable register">,
    Register<"INT_RAW", 0x68, 32, [
      Field<"TARGET0_INT_RAW", 0, 1, ReadWriteOneToClear, "interupt0 raw">,
      Field<"TARGET1_INT_RAW", 1, 1, ReadWriteOneToClear, "interupt1 raw">,
      Field<"TARGET2_INT_RAW", 2, 1, ReadWriteOneToClear, "interupt2 raw">,
    ], "systimer interrupt raw register">,
    Register<"INT_CLR", 0x6c, 32, [
      Field<"TARGET0_INT_CLR", 0, 1, WriteOneToClear, "interupt0 clear">,
      Field<"TARGET1_INT_CLR", 1, 1, WriteOneToClear, "interupt1 clear">,
      Field<"TARGET2_INT_CLR", 2, 1, WriteOneToClear, "interupt2 clear">,
    ], "systimer interrupt clear register">,
    Register<"INT_ST", 0x70, 32, [
      Field<"TARGET0_INT_ST", 0, 1, Read, "interupt0 status">,
      Field<"TARGET1_INT_ST", 1, 1, Read, "interupt1 status">,
      Field<"TARGET2_INT_ST", 2, 1, Read, "interupt2 status">,
    ], "systimer interrupt status register">,
    Register<"REAL_TARGET0_LO", 0x74, 32, [
      Field<"TARGET0_LO_RO", 0, 32, Read, "actual target value value low 32bits">,
    ], "system timer comp0 actual target value low register">,
    Register<"REAL_TARGET0_HI", 0x78, 32, [
      Field<"TARGET0_HI_RO", 0, 20, Read, "actual target value value high 20bits">,
    ], "system timer comp0 actual target value high register">,
    Register<"REAL_TARGET1_LO", 0x7c, 32, [
      Field<"TARGET1_LO_RO", 0, 32, Read, "actual target value value low 32bits">,
    ], "system timer comp1 actual target value low register">,
    Register<"REAL_TARGET1_HI", 0x80, 32, [
      Field<"TARGET1_HI_RO", 0, 20, Read, "actual target value value high 20bits">,
    ], "system timer comp1 actual target value high register">,
    Register<"REAL_TARGET2_LO", 0x84, 32, [
      Field<"TARGET2_LO_RO", 0, 32, Read, "actual target value value low 32bits">,
    ], "system timer comp2 actual target value low register">,
    Register<"REAL_TARGET2_HI", 0x88, 32, [
      Field<"TARGET2_HI_RO", 0, 20, Read, "actual target value value high 20bits">,
    ], "system timer comp2 actual target value high register">,
    Register<"DATE", 0xfc, 32, [
      Field<"DATE", 0, 32, ReadWrite, "systimer register version">,
    ], "system timer version control register">,
  ];
}

class SYSTIMERInstance<string Name, int Base> : PeripheralInstance<Name, Base, SYSTIMERPeripheral>;
def SYSTIMER : SYSTIMERInstance<"SYSTIMER", 0x60023000>;

#endif // _PERIPHERALS_SYSTIMER_TD
