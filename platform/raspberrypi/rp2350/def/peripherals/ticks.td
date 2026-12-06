#ifndef _PERIPHERALS_TICKS_TD
#define _PERIPHERALS_TICKS_TD

include "base.td"

def TICKSPeripheral : PeripheralType<"TICKS"> {
  let accessWidth = 32;
  let registers = [
    Register<"PROC0_CTRL", 0x0, 32, [
      Field<"ENABLE", 0, 1, ReadWrite, "start / stop tick generation">,
      Field<"RUNNING", 1, 1, Read, "Is the tick generator running?">,
    ], "Controls the tick generator">,
    Register<"PROC0_CYCLES", 0x4, 32, [
      Field<"PROC0_CYCLES", 0, 9, ReadWrite, "Total number of clk_tick cycles before the next tick.">,
    ], "">,
    Register<"PROC0_COUNT", 0x8, 32, [
      Field<"PROC0_COUNT", 0, 9, Read, "Count down timer: the remaining number clk_tick cycles before the next tick is generated.">,
    ], "">,
    Register<"PROC1_CTRL", 0xc, 32, [
      Field<"ENABLE", 0, 1, ReadWrite, "start / stop tick generation">,
      Field<"RUNNING", 1, 1, Read, "Is the tick generator running?">,
    ], "Controls the tick generator">,
    Register<"PROC1_CYCLES", 0x10, 32, [
      Field<"PROC1_CYCLES", 0, 9, ReadWrite, "Total number of clk_tick cycles before the next tick.">,
    ], "">,
    Register<"PROC1_COUNT", 0x14, 32, [
      Field<"PROC1_COUNT", 0, 9, Read, "Count down timer: the remaining number clk_tick cycles before the next tick is generated.">,
    ], "">,
    Register<"TIMER0_CTRL", 0x18, 32, [
      Field<"ENABLE", 0, 1, ReadWrite, "start / stop tick generation">,
      Field<"RUNNING", 1, 1, Read, "Is the tick generator running?">,
    ], "Controls the tick generator">,
    Register<"TIMER0_CYCLES", 0x1c, 32, [
      Field<"TIMER0_CYCLES", 0, 9, ReadWrite, "Total number of clk_tick cycles before the next tick.">,
    ], "">,
    Register<"TIMER0_COUNT", 0x20, 32, [
      Field<"TIMER0_COUNT", 0, 9, Read, "Count down timer: the remaining number clk_tick cycles before the next tick is generated.">,
    ], "">,
    Register<"TIMER1_CTRL", 0x24, 32, [
      Field<"ENABLE", 0, 1, ReadWrite, "start / stop tick generation">,
      Field<"RUNNING", 1, 1, Read, "Is the tick generator running?">,
    ], "Controls the tick generator">,
    Register<"TIMER1_CYCLES", 0x28, 32, [
      Field<"TIMER1_CYCLES", 0, 9, ReadWrite, "Total number of clk_tick cycles before the next tick.">,
    ], "">,
    Register<"TIMER1_COUNT", 0x2c, 32, [
      Field<"TIMER1_COUNT", 0, 9, Read, "Count down timer: the remaining number clk_tick cycles before the next tick is generated.">,
    ], "">,
    Register<"WATCHDOG_CTRL", 0x30, 32, [
      Field<"ENABLE", 0, 1, ReadWrite, "start / stop tick generation">,
      Field<"RUNNING", 1, 1, Read, "Is the tick generator running?">,
    ], "Controls the tick generator">,
    Register<"WATCHDOG_CYCLES", 0x34, 32, [
      Field<"WATCHDOG_CYCLES", 0, 9, ReadWrite, "Total number of clk_tick cycles before the next tick.">,
    ], "">,
    Register<"WATCHDOG_COUNT", 0x38, 32, [
      Field<"WATCHDOG_COUNT", 0, 9, Read, "Count down timer: the remaining number clk_tick cycles before the next tick is generated.">,
    ], "">,
    Register<"RISCV_CTRL", 0x3c, 32, [
      Field<"ENABLE", 0, 1, ReadWrite, "start / stop tick generation">,
      Field<"RUNNING", 1, 1, Read, "Is the tick generator running?">,
    ], "Controls the tick generator">,
    Register<"RISCV_CYCLES", 0x40, 32, [
      Field<"RISCV_CYCLES", 0, 9, ReadWrite, "Total number of clk_tick cycles before the next tick.">,
    ], "">,
    Register<"RISCV_COUNT", 0x44, 32, [
      Field<"RISCV_COUNT", 0, 9, Read, "Count down timer: the remaining number clk_tick cycles before the next tick is generated.">,
    ], "">,
  ];
}

class TICKSInstance<string Name, int Base> : PeripheralInstance<Name, Base, TICKSPeripheral>;
def TICKS : TICKSInstance<"TICKS", 0x40108000>;

#endif // _PERIPHERALS_TICKS_TD
