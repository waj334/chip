#ifndef _PERIPHERALS_ATSAMD21_MTB_TD
#define _PERIPHERALS_ATSAMD21_MTB_TD

include "base.td"

def MTBPeripheral : PeripheralType<"MTB", "Cortex-M0+ Micro-Trace Buffer"> {
  let registers = [
    Register<"POSITION", 0x0, 32, [
      Field<"WRAP", 2, 1, ReadWrite, "Pointer Value Wraps">,
      Field<"POINTER", 3, 29, ReadWrite, "Trace Packet Location Pointer">,
    ], "MTB Position">,
    Register<"MASTER", 0x4, 32, [
      Field<"MASK", 0, 5, ReadWrite, "Maximum Value of the Trace Buffer in SRAM">,
      Field<"TSTARTEN", 5, 1, ReadWrite, "Trace Start Input Enable">,
      Field<"TSTOPEN", 6, 1, ReadWrite, "Trace Stop Input Enable">,
      Field<"SFRWPRIV", 7, 1, ReadWrite, "Special Function Register Write Privilege">,
      Field<"RAMPRIV", 8, 1, ReadWrite, "SRAM Privilege">,
      Field<"HALTREQ", 9, 1, ReadWrite, "Halt Request">,
      Field<"EN", 31, 1, ReadWrite, "Main Trace Enable">,
    ], "MTB Master">,
    Register<"FLOW", 0x8, 32, [
      Field<"AUTOSTOP", 0, 1, ReadWrite, "Auto Stop Tracing">,
      Field<"AUTOHALT", 1, 1, ReadWrite, "Auto Halt Request">,
      Field<"WATERMARK", 3, 29, ReadWrite, "Watermark value">,
    ], "MTB Flow">,
    Register<"BASE", 0xc, 32, [], "MTB Base">,
    Register<"ITCTRL", 0xf00, 32, [], "MTB Integration Mode Control">,
    Register<"CLAIMSET", 0xfa0, 32, [], "MTB Claim Set">,
    Register<"CLAIMCLR", 0xfa4, 32, [], "MTB Claim Clear">,
    Register<"LOCKACCESS", 0xfb0, 32, [], "MTB Lock Access">,
    Register<"LOCKSTATUS", 0xfb4, 32, [], "MTB Lock Status">,
    Register<"AUTHSTATUS", 0xfb8, 32, [], "MTB Authentication Status">,
    Register<"DEVARCH", 0xfbc, 32, [], "MTB Device Architecture">,
    Register<"DEVID", 0xfc8, 32, [], "MTB Device Configuration">,
    Register<"DEVTYPE", 0xfcc, 32, [], "MTB Device Type">,
    Register<"PID4", 0xfd0, 32, [], "CoreSight">,
    Register<"PID5", 0xfd4, 32, [], "CoreSight">,
    Register<"PID6", 0xfd8, 32, [], "CoreSight">,
    Register<"PID7", 0xfdc, 32, [], "CoreSight">,
    Register<"PID0", 0xfe0, 32, [], "CoreSight">,
    Register<"PID1", 0xfe4, 32, [], "CoreSight">,
    Register<"PID2", 0xfe8, 32, [], "CoreSight">,
    Register<"PID3", 0xfec, 32, [], "CoreSight">,
    Register<"CID0", 0xff0, 32, [], "CoreSight">,
    Register<"CID1", 0xff4, 32, [], "CoreSight">,
    Register<"CID2", 0xff8, 32, [], "CoreSight">,
    Register<"CID3", 0xffc, 32, [], "CoreSight">,
  ];
}

def MTB : PeripheralInstance<"MTB", 0x41006000, MTBPeripheral>;

#endif // _PERIPHERALS_ATSAMD21_MTB_TD
