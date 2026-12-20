#ifndef _PERIPHERALS_ATSAMX5X_PDEC_TD
#define _PERIPHERALS_ATSAMX5X_PDEC_TD

include "base.td"

// Writes to the SyncedRegisters below are synchronized to the peripheral
// clock: SYNCBUSY reports the write in progress (datasheet "Write-Synchronized"
// property). Repeated and read-synchronized registers are not marked.
def PDECPeripheral : PeripheralType<"PDEC", "Quadrature Decodeur"> {
  let registers = [
    SyncedRegister<"CTRLA", 0x0, 32, WriteSync<"SYNCBUSY", "SWRST|ENABLE", false>, [
      Field<"SWRST", 0, 1, ReadWriteOneToSet, "Software Reset">,
      Field<"ENABLE", 1, 1, ReadWrite, "Enable">,
      Field<"MODE", 2, 2, ReadWrite, "Operation Mode", [
        Enum<"QDEC", 0, "QDEC operating mode">,
        Enum<"HALL", 1, "HALL operating mode">,
        Enum<"COUNTER", 2, "COUNTER operating mode">,
      ]>,
      Field<"RUNSTDBY", 6, 1, ReadWrite, "Run in Standby">,
      Field<"CONF", 8, 3, ReadWrite, "PDEC Configuration", [
        Enum<"X4", 0, "Quadrature decoder direction">,
        Enum<"X4S", 1, "Secure Quadrature decoder direction">,
        Enum<"X2", 2, "Decoder direction">,
        Enum<"X2S", 3, "Secure decoder direction">,
        Enum<"AUTOC", 4, "Auto correction mode">,
      ]>,
      Field<"ALOCK", 11, 1, ReadWrite, "Auto Lock">,
      Field<"SWAP", 14, 1, ReadWrite, "PDEC Phase A and B Swap">,
      Field<"PEREN", 15, 1, ReadWrite, "Period Enable">,
      Field<"PINEN0", 16, 1, ReadWrite, "PDEC Input From Pin 0 Enable">,
      Field<"PINEN1", 17, 1, ReadWrite, "PDEC Input From Pin 1 Enable">,
      Field<"PINEN2", 18, 1, ReadWrite, "PDEC Input From Pin 2 Enable">,
      Field<"PINVEN0", 20, 1, ReadWrite, "IO Pin 0 Invert Enable">,
      Field<"PINVEN1", 21, 1, ReadWrite, "IO Pin 1 Invert Enable">,
      Field<"PINVEN2", 22, 1, ReadWrite, "IO Pin 2 Invert Enable">,
      Field<"ANGULAR", 24, 3, ReadWrite, "Angular Counter Length">,
      Field<"MAXCMP", 28, 4, ReadWrite, "Maximum Consecutive Missing Pulses">,
    ], "Control A">,
    SyncedRegister<"CTRLBCLR", 0x4, 8, WriteSync<"SYNCBUSY", "CTRLB", false>, [
      Field<"LUPD", 1, 1, ReadWriteOneToClear, "Lock Update">,
      Field<"CMD", 5, 3, ReadWriteOneToClear, "Command", [
        Enum<"NONE", 0, "No action">,
        Enum<"RETRIGGER", 1, "Force a counter restart or retrigger">,
        Enum<"UPDATE", 2, "Force update of double buffered registers">,
        Enum<"READSYNC", 3, "Force a read synchronization of COUNT">,
        Enum<"START", 4, "Start QDEC/HALL">,
        Enum<"STOP", 5, "Stop QDEC/HALL">,
      ]>,
    ], "Control B Clear">,
    SyncedRegister<"CTRLBSET", 0x5, 8, WriteSync<"SYNCBUSY", "CTRLB", false>, [
      Field<"LUPD", 1, 1, ReadWriteOneToSet, "Lock Update">,
      Field<"CMD", 5, 3, ReadWriteOneToSet, "Command", [
        Enum<"NONE", 0, "No action">,
        Enum<"RETRIGGER", 1, "Force a counter restart or retrigger">,
        Enum<"UPDATE", 2, "Force update of double buffered registers">,
        Enum<"READSYNC", 3, "Force a read synchronization of COUNT">,
        Enum<"START", 4, "Start QDEC/HALL">,
        Enum<"STOP", 5, "Stop QDEC/HALL">,
      ]>,
    ], "Control B Set">,
    Register<"EVCTRL", 0x6, 16, [
      Field<"EVACT", 0, 2, ReadWrite, "Event Action", [
        Enum<"OFF", 0, "Event action disabled">,
        Enum<"RETRIGGER", 1, "Start, restart or retrigger on event">,
        Enum<"COUNT", 2, "Count on event">,
      ]>,
      Field<"EVINV", 2, 3, ReadWrite, "Inverted Event Input Enable">,
      Field<"EVEI", 5, 3, ReadWrite, "Event Input Enable">,
      Field<"OVFEO", 8, 1, ReadWrite, "Overflow/Underflow Output Event Enable">,
      Field<"ERREO", 9, 1, ReadWrite, "Error Output Event Enable">,
      Field<"DIREO", 10, 1, ReadWrite, "Direction Output Event Enable">,
      Field<"VLCEO", 11, 1, ReadWrite, "Velocity Output Event Enable">,
      Field<"MCEO0", 12, 1, ReadWrite, "Match Channel 0 Event Output Enable">,
      Field<"MCEO1", 13, 1, ReadWrite, "Match Channel 1 Event Output Enable">,
    ], "Event Control">,
    Register<"INTENCLR", 0x8, 8, [
      Field<"OVF", 0, 1, ReadWriteOneToClear, "Overflow/Underflow Interrupt Disable">,
      Field<"ERR", 1, 1, ReadWriteOneToClear, "Error Interrupt Disable">,
      Field<"DIR", 2, 1, ReadWriteOneToClear, "Direction Interrupt Disable">,
      Field<"VLC", 3, 1, ReadWriteOneToClear, "Velocity Interrupt Disable">,
      Field<"MC0", 4, 1, ReadWriteOneToClear, "Channel 0 Compare Match Disable">,
      Field<"MC1", 5, 1, ReadWriteOneToClear, "Channel 1 Compare Match Disable">,
    ], "Interrupt Enable Clear">,
    Register<"INTENSET", 0x9, 8, [
      Field<"OVF", 0, 1, ReadWriteOneToSet, "Overflow/Underflow Interrupt Enable">,
      Field<"ERR", 1, 1, ReadWriteOneToSet, "Error Interrupt Enable">,
      Field<"DIR", 2, 1, ReadWriteOneToSet, "Direction Interrupt Enable">,
      Field<"VLC", 3, 1, ReadWriteOneToSet, "Velocity Interrupt Enable">,
      Field<"MC0", 4, 1, ReadWriteOneToSet, "Channel 0 Compare Match Enable">,
      Field<"MC1", 5, 1, ReadWriteOneToSet, "Channel 1 Compare Match Enable">,
    ], "Interrupt Enable Set">,
    Register<"INTFLAG", 0xa, 8, [
      Field<"OVF", 0, 1, ReadWriteOneToClear, "Overflow/Underflow">,
      Field<"ERR", 1, 1, ReadWriteOneToClear, "Error">,
      Field<"DIR", 2, 1, ReadWriteOneToClear, "Direction Change">,
      Field<"VLC", 3, 1, ReadWriteOneToClear, "Velocity">,
      Field<"MC0", 4, 1, ReadWriteOneToClear, "Channel 0 Compare Match">,
      Field<"MC1", 5, 1, ReadWriteOneToClear, "Channel 1 Compare Match">,
    ], "Interrupt Flag Status and Clear">,
    SyncedRegister<"STATUS", 0xc, 16, WriteSync<"SYNCBUSY", "STATUS", false>, [
      Field<"QERR", 0, 1, ReadWriteOneToClear, "Quadrature Error Flag">,
      Field<"IDXERR", 1, 1, ReadWriteOneToClear, "Index Error Flag">,
      Field<"MPERR", 2, 1, ReadWriteOneToClear, "Missing Pulse Error flag">,
      Field<"WINERR", 4, 1, ReadWriteOneToClear, "Window Error Flag">,
      Field<"HERR", 5, 1, ReadWriteOneToClear, "Hall Error Flag">,
      Field<"STOP", 6, 1, Read, "Stop">,
      Field<"DIR", 7, 1, Read, "Direction Status Flag">,
      Field<"PRESCBUFV", 8, 1, ReadWriteOneToClear, "Prescaler Buffer Valid">,
      Field<"FILTERBUFV", 9, 1, ReadWriteOneToClear, "Filter Buffer Valid">,
      Field<"CCBUFV0", 12, 1, ReadWriteOneToClear, "Compare Channel 0 Buffer Valid">,
      Field<"CCBUFV1", 13, 1, ReadWriteOneToClear, "Compare Channel 1 Buffer Valid">,
    ], "Status">,
    Register<"DBGCTRL", 0xf, 8, [
      Field<"DBGRUN", 0, 1, ReadWrite, "Debug Run Mode">,
    ], "Debug Control">,
    Register<"SYNCBUSY", 0x10, 32, [
      Field<"SWRST", 0, 1, ReadOnly, "Software Reset Synchronization Busy">,
      Field<"ENABLE", 1, 1, ReadOnly, "Enable Synchronization Busy">,
      Field<"CTRLB", 2, 1, ReadOnly, "Control B Synchronization Busy">,
      Field<"STATUS", 3, 1, ReadOnly, "Status Synchronization Busy">,
      Field<"PRESC", 4, 1, ReadOnly, "Prescaler Synchronization Busy">,
      Field<"FILTER", 5, 1, ReadOnly, "Filter Synchronization Busy">,
      Field<"COUNT", 6, 1, ReadOnly, "Count Synchronization Busy">,
      Field<"CC0", 7, 1, ReadOnly, "Compare Channel 0 Synchronization Busy">,
      Field<"CC1", 8, 1, ReadOnly, "Compare Channel 1 Synchronization Busy">,
    ], "Synchronization Status">,
    SyncedRegister<"PRESC", 0x14, 8, WriteSync<"SYNCBUSY", "PRESC", false>, [
      Field<"PRESC", 0, 4, ReadWrite, "Prescaler Value", [
        Enum<"DIV1", 0, "No division">,
        Enum<"DIV2", 1, "Divide by 2">,
        Enum<"DIV4", 2, "Divide by 4">,
        Enum<"DIV8", 3, "Divide by 8">,
        Enum<"DIV16", 4, "Divide by 16">,
        Enum<"DIV32", 5, "Divide by 32">,
        Enum<"DIV64", 6, "Divide by 64">,
        Enum<"DIV128", 7, "Divide by 128">,
        Enum<"DIV256", 8, "Divide by 256">,
        Enum<"DIV512", 9, "Divide by 512">,
        Enum<"DIV1024", 10, "Divide by 1024">,
      ]>,
    ], "Prescaler Value">,
    SyncedRegister<"FILTER", 0x15, 8, WriteSync<"SYNCBUSY", "FILTER", false>, [
      Field<"FILTER", 0, 8, ReadWrite, "Filter Value">,
    ], "Filter Value">,
    Register<"PRESCBUF", 0x18, 8, [
      Field<"PRESCBUF", 0, 4, ReadWrite, "Prescaler Buffer Value", [
        Enum<"DIV1", 0, "No division">,
        Enum<"DIV2", 1, "Divide by 2">,
        Enum<"DIV4", 2, "Divide by 4">,
        Enum<"DIV8", 3, "Divide by 8">,
        Enum<"DIV16", 4, "Divide by 16">,
        Enum<"DIV32", 5, "Divide by 32">,
        Enum<"DIV64", 6, "Divide by 64">,
        Enum<"DIV128", 7, "Divide by 128">,
        Enum<"DIV256", 8, "Divide by 256">,
        Enum<"DIV512", 9, "Divide by 512">,
        Enum<"DIV1024", 10, "Divide by 1024">,
      ]>,
    ], "Prescaler Buffer Value">,
    Register<"FILTERBUF", 0x19, 8, [
      Field<"FILTERBUF", 0, 8, ReadWrite, "Filter Buffer Value">,
    ], "Filter Buffer Value">,
    SyncedRegister<"COUNT", 0x1c, 32, WriteSync<"SYNCBUSY", "COUNT", false>, [
      Field<"COUNT", 0, 16, ReadWrite, "Counter Value">,
    ], "Counter Value">,
    RepeatingRegister<"CC", 2, 0x20, 32, [
      Field<"CC", 0, 16, ReadWrite, "Channel Compare Value">,
    ], "Channel n Compare Value">,
    RepeatingRegister<"CCBUF", 2, 0x30, 32, [
      Field<"CCBUF", 0, 16, ReadWrite, "Channel Compare Buffer Value">,
    ], "Channel Compare Buffer Value">,
  ];
}

def PDEC : PeripheralInstance<"PDEC", 0x42001c00, PDECPeripheral>;

#endif // _PERIPHERALS_ATSAMX5X_PDEC_TD
