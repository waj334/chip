#ifndef _PERIPHERALS_ATSAMX5X_SUPC_TD
#define _PERIPHERALS_ATSAMX5X_SUPC_TD

include "base.td"

def SUPCPeripheral : PeripheralType<"SUPC", "Supply Controller"> {
  let registers = [
    Register<"INTENCLR", 0x0, 32, [
      Field<"BOD33RDY", 0, 1, ReadWriteOneToClear, "BOD33 Ready">,
      Field<"BOD33DET", 1, 1, ReadWriteOneToClear, "BOD33 Detection">,
      Field<"B33SRDY", 2, 1, ReadWriteOneToClear, "BOD33 Synchronization Ready">,
      Field<"VREGRDY", 8, 1, ReadWriteOneToClear, "Voltage Regulator Ready">,
      Field<"VCORERDY", 10, 1, ReadWriteOneToClear, "VDDCORE Ready">,
    ], "Interrupt Enable Clear">,
    Register<"INTENSET", 0x4, 32, [
      Field<"BOD33RDY", 0, 1, ReadWriteOneToSet, "BOD33 Ready">,
      Field<"BOD33DET", 1, 1, ReadWriteOneToSet, "BOD33 Detection">,
      Field<"B33SRDY", 2, 1, ReadWriteOneToSet, "BOD33 Synchronization Ready">,
      Field<"VREGRDY", 8, 1, ReadWriteOneToSet, "Voltage Regulator Ready">,
      Field<"VCORERDY", 10, 1, ReadWriteOneToSet, "VDDCORE Ready">,
    ], "Interrupt Enable Set">,
    Register<"INTFLAG", 0x8, 32, [
      Field<"BOD33RDY", 0, 1, ReadWriteOneToClear, "BOD33 Ready">,
      Field<"BOD33DET", 1, 1, ReadWriteOneToClear, "BOD33 Detection">,
      Field<"B33SRDY", 2, 1, ReadWriteOneToClear, "BOD33 Synchronization Ready">,
      Field<"VREGRDY", 8, 1, ReadWriteOneToClear, "Voltage Regulator Ready">,
      Field<"VCORERDY", 10, 1, ReadWriteOneToClear, "VDDCORE Ready">,
    ], "Interrupt Flag Status and Clear">,
    Register<"STATUS", 0xc, 32, [
      Field<"BOD33RDY", 0, 1, ReadOnly, "BOD33 Ready">,
      Field<"BOD33DET", 1, 1, ReadOnly, "BOD33 Detection">,
      Field<"B33SRDY", 2, 1, ReadOnly, "BOD33 Synchronization Ready">,
      Field<"VREGRDY", 8, 1, ReadOnly, "Voltage Regulator Ready">,
      Field<"VCORERDY", 10, 1, ReadOnly, "VDDCORE Ready">,
    ], "Power and Clocks Status">,
    Register<"BOD33", 0x10, 32, [
      Field<"ENABLE", 1, 1, ReadWrite, "Enable">,
      Field<"ACTION", 2, 2, ReadWrite, "Action when Threshold Crossed", [
        Enum<"NONE", 0, "No action">,
        Enum<"RESET", 1, "The BOD33 generates a reset">,
        Enum<"INT", 2, "The BOD33 generates an interrupt">,
        Enum<"BKUP", 3, "The BOD33 puts the device in backup sleep mode">,
      ]>,
      Field<"STDBYCFG", 4, 1, ReadWrite, "Configuration in Standby mode">,
      Field<"RUNSTDBY", 5, 1, ReadWrite, "Run in Standby mode">,
      Field<"RUNHIB", 6, 1, ReadWrite, "Run in Hibernate mode">,
      Field<"RUNBKUP", 7, 1, ReadWrite, "Run in Backup mode">,
      Field<"HYST", 8, 4, ReadWrite, "Hysteresis value">,
      Field<"PSEL", 12, 3, ReadWrite, "Prescaler Select", [
        Enum<"NODIV", 0, "Not divided">,
        Enum<"DIV4", 1, "Divide clock by 4">,
        Enum<"DIV8", 2, "Divide clock by 8">,
        Enum<"DIV16", 3, "Divide clock by 16">,
        Enum<"DIV32", 4, "Divide clock by 32">,
        Enum<"DIV64", 5, "Divide clock by 64">,
        Enum<"DIV128", 6, "Divide clock by 128">,
        Enum<"DIV256", 7, "Divide clock by 256">,
      ]>,
      Field<"LEVEL", 16, 8, ReadWrite, "Threshold Level for VDD">,
      Field<"VBATLEVEL", 24, 8, ReadWrite, "Threshold Level in battery backup sleep mode for VBAT">,
    ], "BOD33 Control">,
    Register<"VREG", 0x18, 32, [
      Field<"ENABLE", 1, 1, ReadWrite, "Enable">,
      Field<"SEL", 2, 1, ReadWrite, "Voltage Regulator Selection", [
        Enum<"LDO", 0, "LDO selection">,
        Enum<"BUCK", 1, "Buck selection">,
      ]>,
      Field<"RUNBKUP", 7, 1, ReadWrite, "Run in Backup mode">,
      Field<"VSEN", 16, 1, ReadWrite, "Voltage Scaling Enable">,
      Field<"VSPER", 24, 3, ReadWrite, "Voltage Scaling Period">,
    ], "VREG Control">,
    Register<"VREF", 0x1c, 32, [
      Field<"TSEN", 1, 1, ReadWrite, "Temperature Sensor Output Enable">,
      Field<"VREFOE", 2, 1, ReadWrite, "Voltage Reference Output Enable">,
      Field<"TSSEL", 3, 1, ReadWrite, "Temperature Sensor Selection">,
      Field<"RUNSTDBY", 6, 1, ReadWrite, "Run during Standby">,
      Field<"ONDEMAND", 7, 1, ReadWrite, "On Demand Contrl">,
      Field<"SEL", 16, 4, ReadWrite, "Voltage Reference Selection", [
        Enum<"V_1V0", 0, "1.0V voltage reference typical value">,
        Enum<"V_1V1", 1, "1.1V voltage reference typical value">,
        Enum<"V_1V2", 2, "1.2V voltage reference typical value">,
        Enum<"V_1V25", 3, "1.25V voltage reference typical value">,
        Enum<"V_2V0", 4, "2.0V voltage reference typical value">,
        Enum<"V_2V2", 5, "2.2V voltage reference typical value">,
        Enum<"V_2V4", 6, "2.4V voltage reference typical value">,
        Enum<"V_2V5", 7, "2.5V voltage reference typical value">,
      ]>,
    ], "VREF Control">,
    Register<"BBPS", 0x20, 32, [
      Field<"CONF", 0, 1, ReadWrite, "Battery Backup Configuration", [
        Enum<"BOD33", 0, "The power switch is handled by the BOD33">,
        Enum<"FORCED", 1, "In Backup Domain, the backup domain is always supplied by battery backup power">,
      ]>,
      Field<"WAKEEN", 2, 1, ReadWrite, "Wake Enable">,
    ], "Battery Backup Power Switch">,
    Register<"BKOUT", 0x24, 32, [
      Field<"ENOUT0", 0, 1, ReadWrite, "Enable OUT0">,
      Field<"ENOUT1", 1, 1, ReadWrite, "Enable OUT1">,
      Field<"CLROUT0", 8, 1, ReadWrite, "Clear OUT0">,
      Field<"CLROUT1", 9, 1, ReadWrite, "Clear OUT1">,
      Field<"SETOUT0", 16, 1, ReadWrite, "Set OUT0">,
      Field<"SETOUT1", 17, 1, ReadWrite, "Set OUT1">,
      Field<"RTCTGLOUT0", 24, 1, ReadWrite, "RTC Toggle OUT0">,
      Field<"RTCTGLOUT1", 25, 1, ReadWrite, "RTC Toggle OUT1">,
    ], "Backup Output Control">,
    Register<"BKIN", 0x28, 32, [
      Field<"BKIN0", 0, 1, ReadOnly, "Backup Input 0">,
      Field<"BKIN1", 1, 1, ReadOnly, "Backup Input 1">,
    ], "Backup Input Control">,
  ];
}

def SUPC : PeripheralInstance<"SUPC", 0x40001800, SUPCPeripheral>;

#endif // _PERIPHERALS_ATSAMX5X_SUPC_TD
