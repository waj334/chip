#ifndef _PERIPHERALS_PPI_TD
#define _PERIPHERALS_PPI_TD

include "base.td"

def PPI_TASKS_CHGPeripheral : PeripheralType<"TASKS_CHG", "Channel group tasks"> {
  let accessWidth = 32;
  let size = 0x8;
  let registers = [
    Register<"EN", 0x0, 32, [
      Field<"EN", 0, 1, Write, "Enable channel group n", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Description cluster: Enable channel group n">,
    Register<"DIS", 0x4, 32, [
      Field<"DIS", 0, 1, Write, "Disable channel group n", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Description cluster: Disable channel group n">,
  ];
}

def PPI_CHPeripheral : PeripheralType<"CH", "PPI Channel"> {
  let accessWidth = 32;
  let size = 0x8;
  let registers = [
    Register<"EEP", 0x0, 32, [
      Field<"EEP", 0, 32, ReadWrite, "Pointer to event register. Accepts only addresses to registers from the Event group.">,
    ], "Description cluster: Channel n event endpoint">,
    Register<"TEP", 0x4, 32, [
      Field<"TEP", 0, 32, ReadWrite, "Pointer to task register. Accepts only addresses to registers from the Task group.">,
    ], "Description cluster: Channel n task endpoint">,
  ];
}

def PPI_FORKPeripheral : PeripheralType<"FORK", "Fork"> {
  let accessWidth = 32;
  let size = 0x4;
  let registers = [
    Register<"TEP", 0x0, 32, [
      Field<"TEP", 0, 32, ReadWrite, "Pointer to task register">,
    ], "Description cluster: Channel n task endpoint">,
  ];
}

def PPIPeripheral : PeripheralType<"PPI", "Programmable Peripheral Interconnect"> {
  let accessWidth = 32;
  let subgroups = [
    PeripheralSubgroup<"TASKS_CHG", 0x0, 6, PPI_TASKS_CHGPeripheral, 8>,
    PeripheralSubgroup<"CH", 0x510, 20, PPI_CHPeripheral, 8>,
    PeripheralSubgroup<"FORK", 0x910, 32, PPI_FORKPeripheral, 4>,
  ];
  let registers = [
    Register<"CHEN", 0x500, 32, [
      Field<"CH0", 0, 1, ReadWrite, "Enable or disable channel 0", [
        Enum<"Disabled", 0, "Disable channel">,
        Enum<"Enabled", 1, "Enable channel">,
      ]>,
      Field<"CH1", 1, 1, ReadWrite, "Enable or disable channel 1", [
        Enum<"Disabled", 0, "Disable channel">,
        Enum<"Enabled", 1, "Enable channel">,
      ]>,
      Field<"CH2", 2, 1, ReadWrite, "Enable or disable channel 2", [
        Enum<"Disabled", 0, "Disable channel">,
        Enum<"Enabled", 1, "Enable channel">,
      ]>,
      Field<"CH3", 3, 1, ReadWrite, "Enable or disable channel 3", [
        Enum<"Disabled", 0, "Disable channel">,
        Enum<"Enabled", 1, "Enable channel">,
      ]>,
      Field<"CH4", 4, 1, ReadWrite, "Enable or disable channel 4", [
        Enum<"Disabled", 0, "Disable channel">,
        Enum<"Enabled", 1, "Enable channel">,
      ]>,
      Field<"CH5", 5, 1, ReadWrite, "Enable or disable channel 5", [
        Enum<"Disabled", 0, "Disable channel">,
        Enum<"Enabled", 1, "Enable channel">,
      ]>,
      Field<"CH6", 6, 1, ReadWrite, "Enable or disable channel 6", [
        Enum<"Disabled", 0, "Disable channel">,
        Enum<"Enabled", 1, "Enable channel">,
      ]>,
      Field<"CH7", 7, 1, ReadWrite, "Enable or disable channel 7", [
        Enum<"Disabled", 0, "Disable channel">,
        Enum<"Enabled", 1, "Enable channel">,
      ]>,
      Field<"CH8", 8, 1, ReadWrite, "Enable or disable channel 8", [
        Enum<"Disabled", 0, "Disable channel">,
        Enum<"Enabled", 1, "Enable channel">,
      ]>,
      Field<"CH9", 9, 1, ReadWrite, "Enable or disable channel 9", [
        Enum<"Disabled", 0, "Disable channel">,
        Enum<"Enabled", 1, "Enable channel">,
      ]>,
      Field<"CH10", 10, 1, ReadWrite, "Enable or disable channel 10", [
        Enum<"Disabled", 0, "Disable channel">,
        Enum<"Enabled", 1, "Enable channel">,
      ]>,
      Field<"CH11", 11, 1, ReadWrite, "Enable or disable channel 11", [
        Enum<"Disabled", 0, "Disable channel">,
        Enum<"Enabled", 1, "Enable channel">,
      ]>,
      Field<"CH12", 12, 1, ReadWrite, "Enable or disable channel 12", [
        Enum<"Disabled", 0, "Disable channel">,
        Enum<"Enabled", 1, "Enable channel">,
      ]>,
      Field<"CH13", 13, 1, ReadWrite, "Enable or disable channel 13", [
        Enum<"Disabled", 0, "Disable channel">,
        Enum<"Enabled", 1, "Enable channel">,
      ]>,
      Field<"CH14", 14, 1, ReadWrite, "Enable or disable channel 14", [
        Enum<"Disabled", 0, "Disable channel">,
        Enum<"Enabled", 1, "Enable channel">,
      ]>,
      Field<"CH15", 15, 1, ReadWrite, "Enable or disable channel 15", [
        Enum<"Disabled", 0, "Disable channel">,
        Enum<"Enabled", 1, "Enable channel">,
      ]>,
      Field<"CH16", 16, 1, ReadWrite, "Enable or disable channel 16", [
        Enum<"Disabled", 0, "Disable channel">,
        Enum<"Enabled", 1, "Enable channel">,
      ]>,
      Field<"CH17", 17, 1, ReadWrite, "Enable or disable channel 17", [
        Enum<"Disabled", 0, "Disable channel">,
        Enum<"Enabled", 1, "Enable channel">,
      ]>,
      Field<"CH18", 18, 1, ReadWrite, "Enable or disable channel 18", [
        Enum<"Disabled", 0, "Disable channel">,
        Enum<"Enabled", 1, "Enable channel">,
      ]>,
      Field<"CH19", 19, 1, ReadWrite, "Enable or disable channel 19", [
        Enum<"Disabled", 0, "Disable channel">,
        Enum<"Enabled", 1, "Enable channel">,
      ]>,
      Field<"CH20", 20, 1, ReadWrite, "Enable or disable channel 20", [
        Enum<"Disabled", 0, "Disable channel">,
        Enum<"Enabled", 1, "Enable channel">,
      ]>,
      Field<"CH21", 21, 1, ReadWrite, "Enable or disable channel 21", [
        Enum<"Disabled", 0, "Disable channel">,
        Enum<"Enabled", 1, "Enable channel">,
      ]>,
      Field<"CH22", 22, 1, ReadWrite, "Enable or disable channel 22", [
        Enum<"Disabled", 0, "Disable channel">,
        Enum<"Enabled", 1, "Enable channel">,
      ]>,
      Field<"CH23", 23, 1, ReadWrite, "Enable or disable channel 23", [
        Enum<"Disabled", 0, "Disable channel">,
        Enum<"Enabled", 1, "Enable channel">,
      ]>,
      Field<"CH24", 24, 1, ReadWrite, "Enable or disable channel 24", [
        Enum<"Disabled", 0, "Disable channel">,
        Enum<"Enabled", 1, "Enable channel">,
      ]>,
      Field<"CH25", 25, 1, ReadWrite, "Enable or disable channel 25", [
        Enum<"Disabled", 0, "Disable channel">,
        Enum<"Enabled", 1, "Enable channel">,
      ]>,
      Field<"CH26", 26, 1, ReadWrite, "Enable or disable channel 26", [
        Enum<"Disabled", 0, "Disable channel">,
        Enum<"Enabled", 1, "Enable channel">,
      ]>,
      Field<"CH27", 27, 1, ReadWrite, "Enable or disable channel 27", [
        Enum<"Disabled", 0, "Disable channel">,
        Enum<"Enabled", 1, "Enable channel">,
      ]>,
      Field<"CH28", 28, 1, ReadWrite, "Enable or disable channel 28", [
        Enum<"Disabled", 0, "Disable channel">,
        Enum<"Enabled", 1, "Enable channel">,
      ]>,
      Field<"CH29", 29, 1, ReadWrite, "Enable or disable channel 29", [
        Enum<"Disabled", 0, "Disable channel">,
        Enum<"Enabled", 1, "Enable channel">,
      ]>,
      Field<"CH30", 30, 1, ReadWrite, "Enable or disable channel 30", [
        Enum<"Disabled", 0, "Disable channel">,
        Enum<"Enabled", 1, "Enable channel">,
      ]>,
      Field<"CH31", 31, 1, ReadWrite, "Enable or disable channel 31", [
        Enum<"Disabled", 0, "Disable channel">,
        Enum<"Enabled", 1, "Enable channel">,
      ]>,
    ], "Channel enable register">,
    Register<"CHENSET", 0x504, 32, [
      Field<"CH0", 0, 1, ReadWriteOneToSet, "Channel 0 enable set register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Set", 1, "Write: Enable channel">,
      ]>,
      Field<"CH1", 1, 1, ReadWriteOneToSet, "Channel 1 enable set register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Set", 1, "Write: Enable channel">,
      ]>,
      Field<"CH2", 2, 1, ReadWriteOneToSet, "Channel 2 enable set register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Set", 1, "Write: Enable channel">,
      ]>,
      Field<"CH3", 3, 1, ReadWriteOneToSet, "Channel 3 enable set register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Set", 1, "Write: Enable channel">,
      ]>,
      Field<"CH4", 4, 1, ReadWriteOneToSet, "Channel 4 enable set register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Set", 1, "Write: Enable channel">,
      ]>,
      Field<"CH5", 5, 1, ReadWriteOneToSet, "Channel 5 enable set register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Set", 1, "Write: Enable channel">,
      ]>,
      Field<"CH6", 6, 1, ReadWriteOneToSet, "Channel 6 enable set register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Set", 1, "Write: Enable channel">,
      ]>,
      Field<"CH7", 7, 1, ReadWriteOneToSet, "Channel 7 enable set register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Set", 1, "Write: Enable channel">,
      ]>,
      Field<"CH8", 8, 1, ReadWriteOneToSet, "Channel 8 enable set register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Set", 1, "Write: Enable channel">,
      ]>,
      Field<"CH9", 9, 1, ReadWriteOneToSet, "Channel 9 enable set register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Set", 1, "Write: Enable channel">,
      ]>,
      Field<"CH10", 10, 1, ReadWriteOneToSet, "Channel 10 enable set register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Set", 1, "Write: Enable channel">,
      ]>,
      Field<"CH11", 11, 1, ReadWriteOneToSet, "Channel 11 enable set register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Set", 1, "Write: Enable channel">,
      ]>,
      Field<"CH12", 12, 1, ReadWriteOneToSet, "Channel 12 enable set register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Set", 1, "Write: Enable channel">,
      ]>,
      Field<"CH13", 13, 1, ReadWriteOneToSet, "Channel 13 enable set register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Set", 1, "Write: Enable channel">,
      ]>,
      Field<"CH14", 14, 1, ReadWriteOneToSet, "Channel 14 enable set register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Set", 1, "Write: Enable channel">,
      ]>,
      Field<"CH15", 15, 1, ReadWriteOneToSet, "Channel 15 enable set register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Set", 1, "Write: Enable channel">,
      ]>,
      Field<"CH16", 16, 1, ReadWriteOneToSet, "Channel 16 enable set register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Set", 1, "Write: Enable channel">,
      ]>,
      Field<"CH17", 17, 1, ReadWriteOneToSet, "Channel 17 enable set register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Set", 1, "Write: Enable channel">,
      ]>,
      Field<"CH18", 18, 1, ReadWriteOneToSet, "Channel 18 enable set register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Set", 1, "Write: Enable channel">,
      ]>,
      Field<"CH19", 19, 1, ReadWriteOneToSet, "Channel 19 enable set register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Set", 1, "Write: Enable channel">,
      ]>,
      Field<"CH20", 20, 1, ReadWriteOneToSet, "Channel 20 enable set register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Set", 1, "Write: Enable channel">,
      ]>,
      Field<"CH21", 21, 1, ReadWriteOneToSet, "Channel 21 enable set register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Set", 1, "Write: Enable channel">,
      ]>,
      Field<"CH22", 22, 1, ReadWriteOneToSet, "Channel 22 enable set register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Set", 1, "Write: Enable channel">,
      ]>,
      Field<"CH23", 23, 1, ReadWriteOneToSet, "Channel 23 enable set register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Set", 1, "Write: Enable channel">,
      ]>,
      Field<"CH24", 24, 1, ReadWriteOneToSet, "Channel 24 enable set register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Set", 1, "Write: Enable channel">,
      ]>,
      Field<"CH25", 25, 1, ReadWriteOneToSet, "Channel 25 enable set register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Set", 1, "Write: Enable channel">,
      ]>,
      Field<"CH26", 26, 1, ReadWriteOneToSet, "Channel 26 enable set register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Set", 1, "Write: Enable channel">,
      ]>,
      Field<"CH27", 27, 1, ReadWriteOneToSet, "Channel 27 enable set register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Set", 1, "Write: Enable channel">,
      ]>,
      Field<"CH28", 28, 1, ReadWriteOneToSet, "Channel 28 enable set register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Set", 1, "Write: Enable channel">,
      ]>,
      Field<"CH29", 29, 1, ReadWriteOneToSet, "Channel 29 enable set register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Set", 1, "Write: Enable channel">,
      ]>,
      Field<"CH30", 30, 1, ReadWriteOneToSet, "Channel 30 enable set register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Set", 1, "Write: Enable channel">,
      ]>,
      Field<"CH31", 31, 1, ReadWriteOneToSet, "Channel 31 enable set register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Set", 1, "Write: Enable channel">,
      ]>,
    ], "Channel enable set register">,
    Register<"CHENCLR", 0x508, 32, [
      Field<"CH0", 0, 1, ReadWriteOneToClear, "Channel 0 enable clear register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Clear", 1, "Write: disable channel">,
      ]>,
      Field<"CH1", 1, 1, ReadWriteOneToClear, "Channel 1 enable clear register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Clear", 1, "Write: disable channel">,
      ]>,
      Field<"CH2", 2, 1, ReadWriteOneToClear, "Channel 2 enable clear register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Clear", 1, "Write: disable channel">,
      ]>,
      Field<"CH3", 3, 1, ReadWriteOneToClear, "Channel 3 enable clear register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Clear", 1, "Write: disable channel">,
      ]>,
      Field<"CH4", 4, 1, ReadWriteOneToClear, "Channel 4 enable clear register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Clear", 1, "Write: disable channel">,
      ]>,
      Field<"CH5", 5, 1, ReadWriteOneToClear, "Channel 5 enable clear register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Clear", 1, "Write: disable channel">,
      ]>,
      Field<"CH6", 6, 1, ReadWriteOneToClear, "Channel 6 enable clear register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Clear", 1, "Write: disable channel">,
      ]>,
      Field<"CH7", 7, 1, ReadWriteOneToClear, "Channel 7 enable clear register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Clear", 1, "Write: disable channel">,
      ]>,
      Field<"CH8", 8, 1, ReadWriteOneToClear, "Channel 8 enable clear register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Clear", 1, "Write: disable channel">,
      ]>,
      Field<"CH9", 9, 1, ReadWriteOneToClear, "Channel 9 enable clear register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Clear", 1, "Write: disable channel">,
      ]>,
      Field<"CH10", 10, 1, ReadWriteOneToClear, "Channel 10 enable clear register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Clear", 1, "Write: disable channel">,
      ]>,
      Field<"CH11", 11, 1, ReadWriteOneToClear, "Channel 11 enable clear register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Clear", 1, "Write: disable channel">,
      ]>,
      Field<"CH12", 12, 1, ReadWriteOneToClear, "Channel 12 enable clear register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Clear", 1, "Write: disable channel">,
      ]>,
      Field<"CH13", 13, 1, ReadWriteOneToClear, "Channel 13 enable clear register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Clear", 1, "Write: disable channel">,
      ]>,
      Field<"CH14", 14, 1, ReadWriteOneToClear, "Channel 14 enable clear register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Clear", 1, "Write: disable channel">,
      ]>,
      Field<"CH15", 15, 1, ReadWriteOneToClear, "Channel 15 enable clear register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Clear", 1, "Write: disable channel">,
      ]>,
      Field<"CH16", 16, 1, ReadWriteOneToClear, "Channel 16 enable clear register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Clear", 1, "Write: disable channel">,
      ]>,
      Field<"CH17", 17, 1, ReadWriteOneToClear, "Channel 17 enable clear register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Clear", 1, "Write: disable channel">,
      ]>,
      Field<"CH18", 18, 1, ReadWriteOneToClear, "Channel 18 enable clear register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Clear", 1, "Write: disable channel">,
      ]>,
      Field<"CH19", 19, 1, ReadWriteOneToClear, "Channel 19 enable clear register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Clear", 1, "Write: disable channel">,
      ]>,
      Field<"CH20", 20, 1, ReadWriteOneToClear, "Channel 20 enable clear register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Clear", 1, "Write: disable channel">,
      ]>,
      Field<"CH21", 21, 1, ReadWriteOneToClear, "Channel 21 enable clear register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Clear", 1, "Write: disable channel">,
      ]>,
      Field<"CH22", 22, 1, ReadWriteOneToClear, "Channel 22 enable clear register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Clear", 1, "Write: disable channel">,
      ]>,
      Field<"CH23", 23, 1, ReadWriteOneToClear, "Channel 23 enable clear register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Clear", 1, "Write: disable channel">,
      ]>,
      Field<"CH24", 24, 1, ReadWriteOneToClear, "Channel 24 enable clear register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Clear", 1, "Write: disable channel">,
      ]>,
      Field<"CH25", 25, 1, ReadWriteOneToClear, "Channel 25 enable clear register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Clear", 1, "Write: disable channel">,
      ]>,
      Field<"CH26", 26, 1, ReadWriteOneToClear, "Channel 26 enable clear register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Clear", 1, "Write: disable channel">,
      ]>,
      Field<"CH27", 27, 1, ReadWriteOneToClear, "Channel 27 enable clear register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Clear", 1, "Write: disable channel">,
      ]>,
      Field<"CH28", 28, 1, ReadWriteOneToClear, "Channel 28 enable clear register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Clear", 1, "Write: disable channel">,
      ]>,
      Field<"CH29", 29, 1, ReadWriteOneToClear, "Channel 29 enable clear register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Clear", 1, "Write: disable channel">,
      ]>,
      Field<"CH30", 30, 1, ReadWriteOneToClear, "Channel 30 enable clear register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Clear", 1, "Write: disable channel">,
      ]>,
      Field<"CH31", 31, 1, ReadWriteOneToClear, "Channel 31 enable clear register. Writing '0' has no effect.", [
        Enum<"Disabled", 0, "Read: channel disabled">,
        Enum<"Enabled", 1, "Read: channel enabled">,
        Enum<"Clear", 1, "Write: disable channel">,
      ]>,
    ], "Channel enable clear register">,
    RepeatingRegister<"CHG", 6, 0x800, 32, [
      Field<"CH0", 0, 1, ReadWrite, "Include or exclude channel 0", [
        Enum<"Excluded", 0, "Exclude">,
        Enum<"Included", 1, "Include">,
      ]>,
      Field<"CH1", 1, 1, ReadWrite, "Include or exclude channel 1", [
        Enum<"Excluded", 0, "Exclude">,
        Enum<"Included", 1, "Include">,
      ]>,
      Field<"CH2", 2, 1, ReadWrite, "Include or exclude channel 2", [
        Enum<"Excluded", 0, "Exclude">,
        Enum<"Included", 1, "Include">,
      ]>,
      Field<"CH3", 3, 1, ReadWrite, "Include or exclude channel 3", [
        Enum<"Excluded", 0, "Exclude">,
        Enum<"Included", 1, "Include">,
      ]>,
      Field<"CH4", 4, 1, ReadWrite, "Include or exclude channel 4", [
        Enum<"Excluded", 0, "Exclude">,
        Enum<"Included", 1, "Include">,
      ]>,
      Field<"CH5", 5, 1, ReadWrite, "Include or exclude channel 5", [
        Enum<"Excluded", 0, "Exclude">,
        Enum<"Included", 1, "Include">,
      ]>,
      Field<"CH6", 6, 1, ReadWrite, "Include or exclude channel 6", [
        Enum<"Excluded", 0, "Exclude">,
        Enum<"Included", 1, "Include">,
      ]>,
      Field<"CH7", 7, 1, ReadWrite, "Include or exclude channel 7", [
        Enum<"Excluded", 0, "Exclude">,
        Enum<"Included", 1, "Include">,
      ]>,
      Field<"CH8", 8, 1, ReadWrite, "Include or exclude channel 8", [
        Enum<"Excluded", 0, "Exclude">,
        Enum<"Included", 1, "Include">,
      ]>,
      Field<"CH9", 9, 1, ReadWrite, "Include or exclude channel 9", [
        Enum<"Excluded", 0, "Exclude">,
        Enum<"Included", 1, "Include">,
      ]>,
      Field<"CH10", 10, 1, ReadWrite, "Include or exclude channel 10", [
        Enum<"Excluded", 0, "Exclude">,
        Enum<"Included", 1, "Include">,
      ]>,
      Field<"CH11", 11, 1, ReadWrite, "Include or exclude channel 11", [
        Enum<"Excluded", 0, "Exclude">,
        Enum<"Included", 1, "Include">,
      ]>,
      Field<"CH12", 12, 1, ReadWrite, "Include or exclude channel 12", [
        Enum<"Excluded", 0, "Exclude">,
        Enum<"Included", 1, "Include">,
      ]>,
      Field<"CH13", 13, 1, ReadWrite, "Include or exclude channel 13", [
        Enum<"Excluded", 0, "Exclude">,
        Enum<"Included", 1, "Include">,
      ]>,
      Field<"CH14", 14, 1, ReadWrite, "Include or exclude channel 14", [
        Enum<"Excluded", 0, "Exclude">,
        Enum<"Included", 1, "Include">,
      ]>,
      Field<"CH15", 15, 1, ReadWrite, "Include or exclude channel 15", [
        Enum<"Excluded", 0, "Exclude">,
        Enum<"Included", 1, "Include">,
      ]>,
      Field<"CH16", 16, 1, ReadWrite, "Include or exclude channel 16", [
        Enum<"Excluded", 0, "Exclude">,
        Enum<"Included", 1, "Include">,
      ]>,
      Field<"CH17", 17, 1, ReadWrite, "Include or exclude channel 17", [
        Enum<"Excluded", 0, "Exclude">,
        Enum<"Included", 1, "Include">,
      ]>,
      Field<"CH18", 18, 1, ReadWrite, "Include or exclude channel 18", [
        Enum<"Excluded", 0, "Exclude">,
        Enum<"Included", 1, "Include">,
      ]>,
      Field<"CH19", 19, 1, ReadWrite, "Include or exclude channel 19", [
        Enum<"Excluded", 0, "Exclude">,
        Enum<"Included", 1, "Include">,
      ]>,
      Field<"CH20", 20, 1, ReadWrite, "Include or exclude channel 20", [
        Enum<"Excluded", 0, "Exclude">,
        Enum<"Included", 1, "Include">,
      ]>,
      Field<"CH21", 21, 1, ReadWrite, "Include or exclude channel 21", [
        Enum<"Excluded", 0, "Exclude">,
        Enum<"Included", 1, "Include">,
      ]>,
      Field<"CH22", 22, 1, ReadWrite, "Include or exclude channel 22", [
        Enum<"Excluded", 0, "Exclude">,
        Enum<"Included", 1, "Include">,
      ]>,
      Field<"CH23", 23, 1, ReadWrite, "Include or exclude channel 23", [
        Enum<"Excluded", 0, "Exclude">,
        Enum<"Included", 1, "Include">,
      ]>,
      Field<"CH24", 24, 1, ReadWrite, "Include or exclude channel 24", [
        Enum<"Excluded", 0, "Exclude">,
        Enum<"Included", 1, "Include">,
      ]>,
      Field<"CH25", 25, 1, ReadWrite, "Include or exclude channel 25", [
        Enum<"Excluded", 0, "Exclude">,
        Enum<"Included", 1, "Include">,
      ]>,
      Field<"CH26", 26, 1, ReadWrite, "Include or exclude channel 26", [
        Enum<"Excluded", 0, "Exclude">,
        Enum<"Included", 1, "Include">,
      ]>,
      Field<"CH27", 27, 1, ReadWrite, "Include or exclude channel 27", [
        Enum<"Excluded", 0, "Exclude">,
        Enum<"Included", 1, "Include">,
      ]>,
      Field<"CH28", 28, 1, ReadWrite, "Include or exclude channel 28", [
        Enum<"Excluded", 0, "Exclude">,
        Enum<"Included", 1, "Include">,
      ]>,
      Field<"CH29", 29, 1, ReadWrite, "Include or exclude channel 29", [
        Enum<"Excluded", 0, "Exclude">,
        Enum<"Included", 1, "Include">,
      ]>,
      Field<"CH30", 30, 1, ReadWrite, "Include or exclude channel 30", [
        Enum<"Excluded", 0, "Exclude">,
        Enum<"Included", 1, "Include">,
      ]>,
      Field<"CH31", 31, 1, ReadWrite, "Include or exclude channel 31", [
        Enum<"Excluded", 0, "Exclude">,
        Enum<"Included", 1, "Include">,
      ]>,
    ], "Description collection: Channel group n">,
  ];
}

class PPIInstance<string Name, int Base> : PeripheralInstance<Name, Base, PPIPeripheral>;
def PPI : PPIInstance<"PPI", 0x4001f000>;

#endif // _PERIPHERALS_PPI_TD
