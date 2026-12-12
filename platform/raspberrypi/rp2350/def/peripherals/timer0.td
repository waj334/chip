#ifndef _PERIPHERALS_TIMER0_TD
#define _PERIPHERALS_TIMER0_TD

include "base.td"

def TIMER0Peripheral : PeripheralType<"TIMER0", "Controls time and alarms time is a 64 bit value indicating the time since power-on timeh is the top 32 bits of time & timel is the bottom 32 bits to change time write to timelw before timehw to read time read from timelr before timehr An alarm is set by setting alarm_enable and writing to the corresponding alarm register When an alarm is pending, the corresponding alarm_running signal will be high An alarm can be cancelled before it has finished by clearing the alarm_enable When an alarm fires, the corresponding alarm_irq is set and alarm_running is cleared To clear the interrupt write a 1 to the corresponding alarm_irq The timer can be locked to prevent writing"> {
  let accessWidth = 32;
  let registers = [
    Register<"TIMEHW", 0x0, 32, [
      Field<"TIMEHW", 0, 32, Write>,
    ], "Write to bits 63:32 of time always write timelw before timehw">,
    Register<"TIMELW", 0x4, 32, [
      Field<"TIMELW", 0, 32, Write>,
    ], "Write to bits 31:0 of time writes do not get copied to time until timehw is written">,
    Register<"TIMEHR", 0x8, 32, [
      Field<"TIMEHR", 0, 32, Read>,
    ], "Read from bits 63:32 of time always read timelr before timehr">,
    Register<"TIMELR", 0xc, 32, [
      Field<"TIMELR", 0, 32, Read>,
    ], "Read from bits 31:0 of time">,
    Register<"ALARM0", 0x10, 32, [
      Field<"ALARM0", 0, 32, ReadWrite>,
    ], "Arm alarm 0, and configure the time it will fire. Once armed, the alarm fires when TIMER_ALARM0 == TIMELR. The alarm will disarm itself once it fires, and can be disarmed early using the ARMED status register.">,
    Register<"ALARM1", 0x14, 32, [
      Field<"ALARM1", 0, 32, ReadWrite>,
    ], "Arm alarm 1, and configure the time it will fire. Once armed, the alarm fires when TIMER_ALARM1 == TIMELR. The alarm will disarm itself once it fires, and can be disarmed early using the ARMED status register.">,
    Register<"ALARM2", 0x18, 32, [
      Field<"ALARM2", 0, 32, ReadWrite>,
    ], "Arm alarm 2, and configure the time it will fire. Once armed, the alarm fires when TIMER_ALARM2 == TIMELR. The alarm will disarm itself once it fires, and can be disarmed early using the ARMED status register.">,
    Register<"ALARM3", 0x1c, 32, [
      Field<"ALARM3", 0, 32, ReadWrite>,
    ], "Arm alarm 3, and configure the time it will fire. Once armed, the alarm fires when TIMER_ALARM3 == TIMELR. The alarm will disarm itself once it fires, and can be disarmed early using the ARMED status register.">,
    Register<"ARMED", 0x20, 32, [
      Field<"ARMED", 0, 4, ReadWriteOneToClear>,
    ], "Indicates the armed/disarmed status of each alarm. A write to the corresponding ALARMx register arms the alarm. Alarms automatically disarm upon firing, but writing ones here will disarm immediately without waiting to fire.">,
    Register<"TIMERAWH", 0x24, 32, [
      Field<"TIMERAWH", 0, 32, Read>,
    ], "Raw read from bits 63:32 of time (no side effects)">,
    Register<"TIMERAWL", 0x28, 32, [
      Field<"TIMERAWL", 0, 32, Read>,
    ], "Raw read from bits 31:0 of time (no side effects)">,
    Register<"DBGPAUSE", 0x2c, 32, [
      Field<"DBG0", 1, 1, ReadWrite, "Pause when processor 0 is in debug mode">,
      Field<"DBG1", 2, 1, ReadWrite, "Pause when processor 1 is in debug mode">,
    ], "Set bits high to enable pause when the corresponding debug ports are active">,
    Register<"PAUSE", 0x30, 32, [
      Field<"PAUSE", 0, 1, ReadWrite>,
    ], "Set high to pause the timer">,
    Register<"LOCKED", 0x34, 32, [
      Field<"LOCKED", 0, 1, ReadWrite>,
    ], "Set locked bit to disable write access to timer Once set, cannot be cleared (without a reset)">,
    Register<"SOURCE", 0x38, 32, [
      Field<"CLK_SYS", 0, 1, ReadWrite, "", [
        Enum<"TICK", 0>,
        Enum<"CLK_SYS", 1>,
      ]>,
    ], "Selects the source for the timer. Defaults to the normal tick configured in the ticks block (typically configured to 1 microsecond). Writing to 1 will ignore the tick and count clk_sys cycles instead.">,
    Register<"INTR", 0x3c, 32, [
      Field<"ALARM_0", 0, 1, ReadWriteOneToClear>,
      Field<"ALARM_1", 1, 1, ReadWriteOneToClear>,
      Field<"ALARM_2", 2, 1, ReadWriteOneToClear>,
      Field<"ALARM_3", 3, 1, ReadWriteOneToClear>,
    ], "Raw Interrupts">,
    Register<"INTE", 0x40, 32, [
      Field<"ALARM_0", 0, 1, ReadWrite>,
      Field<"ALARM_1", 1, 1, ReadWrite>,
      Field<"ALARM_2", 2, 1, ReadWrite>,
      Field<"ALARM_3", 3, 1, ReadWrite>,
    ], "Interrupt Enable">,
    Register<"INTF", 0x44, 32, [
      Field<"ALARM_0", 0, 1, ReadWrite>,
      Field<"ALARM_1", 1, 1, ReadWrite>,
      Field<"ALARM_2", 2, 1, ReadWrite>,
      Field<"ALARM_3", 3, 1, ReadWrite>,
    ], "Interrupt Force">,
    Register<"INTS", 0x48, 32, [
      Field<"ALARM_0", 0, 1, Read>,
      Field<"ALARM_1", 1, 1, Read>,
      Field<"ALARM_2", 2, 1, Read>,
      Field<"ALARM_3", 3, 1, Read>,
    ], "Interrupt status after masking & forcing">,
  ];
}

class TIMER0Instance<string Name, int Base> : PeripheralInstance<Name, Base, TIMER0Peripheral>;
def TIMER0 : TIMER0Instance<"TIMER0", 0x400b0000>;
def TIMER1 : TIMER0Instance<"TIMER1", 0x400b8000>;

#endif // _PERIPHERALS_TIMER0_TD
