#ifndef _PERIPHERALS_ATSAMX5X_PM_TD
#define _PERIPHERALS_ATSAMX5X_PM_TD

include "base.td"

def PMPeripheral : PeripheralType<"PM", "Power Manager"> {
  let registers = [
    Register<"CTRLA", 0x0, 8, [
      Field<"IORET", 2, 1, ReadWrite, "I/O Retention">,
    ], "Control A">,
    Register<"SLEEPCFG", 0x1, 8, [
      Field<"SLEEPMODE", 0, 3, ReadWrite, "Sleep Mode", [
        Enum<"IDLE", 2, "CPU, AHBx, and APBx clocks are OFF">,
        Enum<"STANDBY", 4, "All Clocks are OFF">,
        Enum<"HIBERNATE", 5, "Backup domain is ON as well as some PDRAMs">,
        Enum<"BACKUP", 6, "Only Backup domain is powered ON">,
        Enum<"OFF", 7, "All power domains are powered OFF">,
      ]>,
    ], "Sleep Configuration">,
    Register<"INTENCLR", 0x4, 8, [
      Field<"SLEEPRDY", 0, 1, ReadWriteOneToClear, "Sleep Mode Entry Ready Enable">,
    ], "Interrupt Enable Clear">,
    Register<"INTENSET", 0x5, 8, [
      Field<"SLEEPRDY", 0, 1, ReadWriteOneToSet, "Sleep Mode Entry Ready Enable">,
    ], "Interrupt Enable Set">,
    Register<"INTFLAG", 0x6, 8, [
      Field<"SLEEPRDY", 0, 1, ReadWriteOneToClear, "Sleep Mode Entry Ready">,
    ], "Interrupt Flag Status and Clear">,
    Register<"STDBYCFG", 0x8, 8, [
      Field<"RAMCFG", 0, 2, ReadWrite, "Ram Configuration", [
        Enum<"RET", 0, "All the system RAM is retained">,
        Enum<"PARTIAL", 1, "Only the first 32Kbytes of the system RAM is retained">,
        Enum<"OFF", 2, "All the system RAM is turned OFF">,
      ]>,
      Field<"FASTWKUP", 4, 2, ReadWrite, "Fast Wakeup", [
        Enum<"NO", 0, "Fast Wakeup is disabled">,
        Enum<"NVM", 1, "Fast Wakeup is enabled on NVM">,
        Enum<"MAINVREG", 2, "Fast Wakeup is enabled on the main voltage regulator (MAINVREG)">,
        Enum<"BOTH", 3, "Fast Wakeup is enabled on both NVM and MAINVREG">,
      ]>,
    ], "Standby Configuration">,
    Register<"HIBCFG", 0x9, 8, [
      Field<"RAMCFG", 0, 2, ReadWrite, "Ram Configuration", [
        Enum<"RET", 0, "All the system RAM is retained">,
        Enum<"PARTIAL", 1, "Only the first 32Kbytes of the system RAM is retained">,
        Enum<"OFF", 2, "All the system RAM is turned OFF">,
      ]>,
      Field<"BRAMCFG", 2, 2, ReadWrite, "Backup Ram Configuration", [
        Enum<"RET", 0, "All the backup RAM is retained">,
        Enum<"PARTIAL", 1, "Only the first 4Kbytes of the backup RAM is retained">,
        Enum<"OFF", 2, "All the backup RAM is turned OFF">,
      ]>,
    ], "Hibernate Configuration">,
    Register<"BKUPCFG", 0xa, 8, [
      Field<"BRAMCFG", 0, 2, ReadWrite, "Ram Configuration", [
        Enum<"RET", 0, "All the backup RAM is retained">,
        Enum<"PARTIAL", 1, "Only the first 4Kbytes of the backup RAM is retained">,
        Enum<"OFF", 2, "All the backup RAM is turned OFF">,
      ]>,
    ], "Backup Configuration">,
    Register<"PWSAKDLY", 0x12, 8, [
      Field<"DLYVAL", 0, 7, ReadWrite, "Delay Value">,
      Field<"IGNACK", 7, 1, ReadWrite, "Ignore Acknowledge">,
    ], "Power Switch Acknowledge Delay">,
  ];
}

def PM : PeripheralInstance<"PM", 0x40000400, PMPeripheral>;

#endif // _PERIPHERALS_ATSAMX5X_PM_TD
