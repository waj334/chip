#ifndef _PERIPHERALS_ATSAMX5X_DSU_TD
#define _PERIPHERALS_ATSAMX5X_DSU_TD

include "base.td"

def DSUPeripheral : PeripheralType<"DSU", "Device Service Unit"> {
  let registers = [
    Register<"CTRL", 0x0, 8, [
      Field<"SWRST", 0, 1, WriteOneToSet, "Software Reset">,
      Field<"CRC", 2, 1, WriteOneToSet, "32-bit Cyclic Redundancy Code">,
      Field<"MBIST", 3, 1, WriteOneToSet, "Memory built-in self-test">,
      Field<"CE", 4, 1, WriteOneToSet, "Chip-Erase">,
      Field<"ARR", 6, 1, WriteOneToSet, "Auxiliary Row Read">,
      Field<"SMSA", 7, 1, WriteOneToSet, "Start Memory Stream Access">,
    ], "Control">,
    Register<"STATUSA", 0x1, 8, [
      Field<"DONE", 0, 1, ReadWriteOneToClear, "Done">,
      Field<"CRSTEXT", 1, 1, ReadWriteOneToClear, "CPU Reset Phase Extension">,
      Field<"BERR", 2, 1, ReadWriteOneToClear, "Bus Error">,
      Field<"FAIL", 3, 1, ReadWriteOneToClear, "Failure">,
      Field<"PERR", 4, 1, ReadWriteOneToClear, "Protection Error">,
    ], "Status A">,
    Register<"STATUSB", 0x2, 8, [
      Field<"PROT", 0, 1, ReadOnly, "Protected">,
      Field<"DBGPRES", 1, 1, ReadOnly, "Debugger Present">,
      Field<"DCCD0", 2, 1, ReadOnly, "Debug Communication Channel 0 Dirty">,
      Field<"DCCD1", 3, 1, ReadOnly, "Debug Communication Channel 1 Dirty">,
      Field<"HPE", 4, 1, ReadOnly, "Hot-Plugging Enable">,
      Field<"CELCK", 5, 1, ReadOnly, "Chip Erase Locked">,
      Field<"TDCCD0", 6, 1, ReadOnly, "Test Debug Communication Channel 0 Dirty">,
      Field<"TDCCD1", 7, 1, ReadOnly, "Test Debug Communication Channel 1 Dirty">,
    ], "Status B">,
    Register<"ADDR", 0x4, 32, [
      Field<"AMOD", 0, 2, ReadWrite, "Access Mode">,
      Field<"ADDR", 2, 30, ReadWrite, "Address">,
    ], "Address">,
    Register<"LENGTH", 0x8, 32, [
      Field<"LENGTH", 2, 30, ReadWrite, "Length">,
    ], "Length">,
    Register<"DATA", 0xc, 32, [
      Field<"DATA", 0, 32, ReadWrite, "Data">,
    ], "Data">,
    RepeatingRegister<"DCC", 2, 0x10, 32, [
      Field<"DATA", 0, 32, ReadWrite, "Data">,
    ], "Debug Communication Channel n">,
    Register<"DID", 0x18, 32, [
      Field<"DEVSEL", 0, 8, ReadOnly, "Device Select">,
      Field<"REVISION", 8, 4, ReadOnly, "Revision Number">,
      Field<"DIE", 12, 4, ReadOnly, "Die Number">,
      Field<"SERIES", 16, 6, ReadOnly, "Series", [
        Enum<"V_0", 0, "Cortex-M0+ processor, basic feature set">,
        Enum<"V_1", 1, "Cortex-M0+ processor, USB">,
      ]>,
      Field<"FAMILY", 23, 5, ReadOnly, "Family", [
        Enum<"V_0", 0, "General purpose microcontroller">,
        Enum<"V_1", 1, "PicoPower">,
      ]>,
      Field<"PROCESSOR", 28, 4, ReadOnly, "Processor", [
        Enum<"CM0P", 1, "Cortex-M0+">,
        Enum<"CM23", 2, "Cortex-M23">,
        Enum<"CM3", 3, "Cortex-M3">,
        Enum<"CM4", 5, "Cortex-M4">,
        Enum<"CM4F", 6, "Cortex-M4 with FPU">,
        Enum<"CM33", 7, "Cortex-M33">,
      ]>,
    ], "Device Identification">,
    Register<"CFG", 0x1c, 32, [
      Field<"LQOS", 0, 2, ReadWrite, "Latency Quality Of Service">,
      Field<"DCCDMALEVEL", 2, 2, ReadWrite, "DMA Trigger Level", [
        Enum<"EMPTY", 0, "Trigger rises when DCC is empty">,
        Enum<"FULL", 1, "Trigger rises when DCC is full">,
      ]>,
      Field<"ETBRAMEN", 4, 1, ReadWrite, "Trace Control">,
    ], "Configuration">,
    RepeatingRegister<"DCFG", 2, 0xf0, 32, [
      Field<"DCFG", 0, 32, ReadWrite, "Device Configuration">,
    ], "Device Configuration">,
    Register<"ENTRY0", 0x1000, 32, [
      Field<"EPRES", 0, 1, ReadOnly, "Entry Present">,
      Field<"FMT", 1, 1, ReadOnly, "Format">,
      Field<"ADDOFF", 12, 20, ReadOnly, "Address Offset">,
    ], "CoreSight ROM Table Entry 0">,
    Register<"ENTRY1", 0x1004, 32, [], "CoreSight ROM Table Entry 1">,
    Register<"END", 0x1008, 32, [
      Field<"END", 0, 32, ReadOnly, "End Marker">,
    ], "CoreSight ROM Table End">,
    Register<"MEMTYPE", 0x1fcc, 32, [
      Field<"SMEMP", 0, 1, ReadOnly, "System Memory Present">,
    ], "CoreSight ROM Table Memory Type">,
    Register<"PID4", 0x1fd0, 32, [
      Field<"JEPCC", 0, 4, ReadOnly, "JEP-106 Continuation Code">,
      Field<"FKBC", 4, 4, ReadOnly, "4KB count">,
    ], "Peripheral Identification 4">,
    Register<"PID5", 0x1fd4, 32, [], "Peripheral Identification 5">,
    Register<"PID6", 0x1fd8, 32, [], "Peripheral Identification 6">,
    Register<"PID7", 0x1fdc, 32, [], "Peripheral Identification 7">,
    Register<"PID0", 0x1fe0, 32, [
      Field<"PARTNBL", 0, 8, ReadOnly, "Part Number Low">,
    ], "Peripheral Identification 0">,
    Register<"PID1", 0x1fe4, 32, [
      Field<"PARTNBH", 0, 4, ReadOnly, "Part Number High">,
      Field<"JEPIDCL", 4, 4, ReadOnly, "Low part of the JEP-106 Identity Code">,
    ], "Peripheral Identification 1">,
    Register<"PID2", 0x1fe8, 32, [
      Field<"JEPIDCH", 0, 3, ReadOnly, "JEP-106 Identity Code High">,
      Field<"JEPU", 3, 1, ReadOnly, "JEP-106 Identity Code is used">,
      Field<"REVISION", 4, 4, ReadOnly, "Revision Number">,
    ], "Peripheral Identification 2">,
    Register<"PID3", 0x1fec, 32, [
      Field<"CUSMOD", 0, 4, ReadOnly, "ARM CUSMOD">,
      Field<"REVAND", 4, 4, ReadOnly, "Revision Number">,
    ], "Peripheral Identification 3">,
    Register<"CID0", 0x1ff0, 32, [
      Field<"PREAMBLEB0", 0, 8, ReadOnly, "Preamble Byte 0">,
    ], "Component Identification 0">,
    Register<"CID1", 0x1ff4, 32, [
      Field<"PREAMBLE", 0, 4, ReadOnly, "Preamble">,
      Field<"CCLASS", 4, 4, ReadOnly, "Component Class">,
    ], "Component Identification 1">,
    Register<"CID2", 0x1ff8, 32, [
      Field<"PREAMBLEB2", 0, 8, ReadOnly, "Preamble Byte 2">,
    ], "Component Identification 2">,
    Register<"CID3", 0x1ffc, 32, [
      Field<"PREAMBLEB3", 0, 8, ReadOnly, "Preamble Byte 3">,
    ], "Component Identification 3">,
  ];
}

def DSU : PeripheralInstance<"DSU", 0x41002000, DSUPeripheral>;

#endif // _PERIPHERALS_ATSAMX5X_DSU_TD
