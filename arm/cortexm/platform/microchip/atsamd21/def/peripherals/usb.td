#ifndef _PERIPHERALS_ATSAMD21_USB_TD
#define _PERIPHERALS_ATSAMD21_USB_TD

include "base.td"

def USB_DEVICE_ENDPOINTPeripheral : PeripheralType<"USB_DEVICE_ENDPOINT", "USB Device Endpoint"> {
  let size = 32;
  let registers = [
    Register<"EPCFG", 0x0, 8, [
      Field<"EPTYPE0", 0, 3, ReadWrite, "End Point Type 0">,
      Field<"EPTYPE1", 4, 3, ReadWrite, "End Point Type 1">,
      Field<"NYETDIS", 7, 1, ReadWrite, "NYET Token Disable">,
    ], "Device End Point Configuration">,
    Register<"EPSTATUSCLR", 0x4, 8, [
      Field<"DTGLOUT", 0, 1, WriteOnly, "Data Toggle OUT Clear">,
      Field<"DTGLIN", 1, 1, WriteOnly, "Data Toggle IN Clear">,
      Field<"CURBK", 2, 1, WriteOnly, "Current Bank Clear">,
      Field<"STALLRQ0", 4, 1, WriteOnly, "Stall 0 Request Clear">,
      Field<"STALLRQ1", 5, 1, WriteOnly, "Stall 1 Request Clear">,
      Field<"BK0RDY", 6, 1, WriteOnly, "Bank 0 Ready Clear">,
      Field<"BK1RDY", 7, 1, WriteOnly, "Bank 1 Ready Clear">,
    ], "Device End Point Pipe Status Clear">,
    Register<"EPSTATUSSET", 0x5, 8, [
      Field<"DTGLOUT", 0, 1, WriteOnly, "Data Toggle OUT Set">,
      Field<"DTGLIN", 1, 1, WriteOnly, "Data Toggle IN Set">,
      Field<"CURBK", 2, 1, WriteOnly, "Current Bank Set">,
      Field<"STALLRQ0", 4, 1, WriteOnly, "Stall 0 Request Set">,
      Field<"STALLRQ1", 5, 1, WriteOnly, "Stall 1 Request Set">,
      Field<"BK0RDY", 6, 1, WriteOnly, "Bank 0 Ready Set">,
      Field<"BK1RDY", 7, 1, WriteOnly, "Bank 1 Ready Set">,
    ], "Device End Point Pipe Status Set">,
    Register<"EPSTATUS", 0x6, 8, [
      Field<"DTGLOUT", 0, 1, ReadOnly, "Data Toggle Out">,
      Field<"DTGLIN", 1, 1, ReadOnly, "Data Toggle In">,
      Field<"CURBK", 2, 1, ReadOnly, "Current Bank">,
      Field<"STALLRQ0", 4, 1, ReadOnly, "Stall 0 Request">,
      Field<"STALLRQ1", 5, 1, ReadOnly, "Stall 1 Request">,
      Field<"BK0RDY", 6, 1, ReadOnly, "Bank 0 Ready">,
      Field<"BK1RDY", 7, 1, ReadOnly, "Bank 1 Ready">,
    ], "Device End Point Pipe Status">,
    Register<"EPINTFLAG", 0x7, 8, [
      Field<"TRCPT0", 0, 1, ReadWrite, "Transfer Complete 0">,
      Field<"TRCPT1", 1, 1, ReadWrite, "Transfer Complete 1">,
      Field<"TRFAIL0", 2, 1, ReadWrite, "Error Flow 0">,
      Field<"TRFAIL1", 3, 1, ReadWrite, "Error Flow 1">,
      Field<"RXSTP", 4, 1, ReadWrite, "Received Setup">,
      Field<"STALL0", 5, 1, ReadWrite, "Stall 0 In/Out">,
      Field<"STALL1", 6, 1, ReadWrite, "Stall 1 In/Out">,
    ], "Device End Point Interrupt Flag">,
    Register<"EPINTENCLR", 0x8, 8, [
      Field<"TRCPT0", 0, 1, ReadWrite, "Transfer Complete 0 Interrupt Disable">,
      Field<"TRCPT1", 1, 1, ReadWrite, "Transfer Complete 1 Interrupt Disable">,
      Field<"TRFAIL0", 2, 1, ReadWrite, "Error Flow 0 Interrupt Disable">,
      Field<"TRFAIL1", 3, 1, ReadWrite, "Error Flow 1 Interrupt Disable">,
      Field<"RXSTP", 4, 1, ReadWrite, "Received Setup Interrupt Disable">,
      Field<"STALL0", 5, 1, ReadWrite, "Stall 0 Interrupt Disable">,
      Field<"STALL1", 6, 1, ReadWrite, "Stall 1 Interrupt Disable">,
    ], "Device End Point Interrupt Clear Enable">,
    Register<"EPINTENSET", 0x9, 8, [
      Field<"TRCPT0", 0, 1, ReadWrite, "Transfer Complete 0 Interrupt Enable">,
      Field<"TRCPT1", 1, 1, ReadWrite, "Transfer Complete 1 Interrupt Enable">,
      Field<"TRFAIL0", 2, 1, ReadWrite, "Error Flow 0 Interrupt Enable">,
      Field<"TRFAIL1", 3, 1, ReadWrite, "Error Flow 1 Interrupt Enable">,
      Field<"RXSTP", 4, 1, ReadWrite, "Received Setup Interrupt Enable">,
      Field<"STALL0", 5, 1, ReadWrite, "Stall 0 Interrupt Enable">,
      Field<"STALL1", 6, 1, ReadWrite, "Stall 1 Interrupt Enable">,
    ], "Device End Point Interrupt Set Enable">,
  ];
}

def USBPeripheral : PeripheralType<"USB", "Universal Serial Bus (Device Mode)"> {
  let registers = [
    Register<"CTRLA", 0x0, 8, [
      Field<"SWRST", 0, 1, ReadWrite, "Software Reset">,
      Field<"ENABLE", 1, 1, ReadWrite, "Enable">,
      Field<"RUNSTDBY", 2, 1, ReadWrite, "Run in Standby Mode">,
      Field<"MODE", 7, 1, ReadWrite, "Operating Mode", [ Enum<"DEVICE", 0, "USB Device mode">, Enum<"HOST", 1, "USB Host mode"> ]>,
    ], "Control A">,
    Register<"SYNCBUSY", 0x2, 8, [
      Field<"SWRST", 0, 1, ReadOnly, "Software Reset Synchronization Busy">,
      Field<"ENABLE", 1, 1, ReadOnly, "Enable Synchronization Busy">,
    ], "Synchronization Busy">,
    Register<"QOSCTRL", 0x3, 8, [
      Field<"CQOS", 0, 2, ReadWrite, "Configuration Quality of Service">,
      Field<"DQOS", 2, 2, ReadWrite, "Data Quality of Service">,
    ], "USB Quality Of Service">,
    Register<"CTRLB", 0x8, 16, [
      Field<"DETACH", 0, 1, ReadWrite, "Detach">,
      Field<"UPRSM", 1, 1, ReadWrite, "Upstream Resume">,
      Field<"SPDCONF", 2, 2, ReadWrite, "Speed Configuration", [ Enum<"FS", 0, "Full-speed">, Enum<"LS", 1, "Low-speed"> ]>,
      Field<"NREPLY", 4, 1, ReadWrite, "No Reply">,
      Field<"TSTJ", 5, 1, ReadWrite, "Test mode J">,
      Field<"TSTK", 6, 1, ReadWrite, "Test mode K">,
      Field<"TSTPCKT", 7, 1, ReadWrite, "Test packet mode">,
      Field<"OPMODE2", 8, 1, ReadWrite, "Specific Operational Mode">,
      Field<"GNAK", 9, 1, ReadWrite, "Global NAK">,
      Field<"LPMHDSK", 10, 2, ReadWrite, "Link Power Management Handshake">,
    ], "DEVICE Control B">,
    Register<"DADD", 0xa, 8, [
      Field<"DADD", 0, 7, ReadWrite, "Device Address">,
      Field<"ADDEN", 7, 1, ReadWrite, "Device Address Enable">,
    ], "DEVICE Device Address">,
    Register<"STATUS", 0xc, 8, [
      Field<"SPEED", 2, 2, ReadOnly, "Speed Status">,
      Field<"LINESTATE", 6, 2, ReadOnly, "USB Line State Status">,
    ], "DEVICE Status">,
    Register<"FSMSTATUS", 0xd, 8, [
      Field<"FSMSTATE", 0, 7, ReadOnly, "Fine State Machine Status">,
    ], "Finite State Machine Status">,
    Register<"FNUM", 0x10, 16, [
      Field<"MFNUM", 0, 3, ReadOnly, "Micro Frame Number">,
      Field<"FNUM", 3, 11, ReadOnly, "Frame Number">,
      Field<"FNCERR", 15, 1, ReadOnly, "Frame Number CRC Error">,
    ], "DEVICE Device Frame Number">,
    Register<"INTENCLR", 0x14, 16, [
      Field<"SUSPEND", 0, 1, ReadWrite, "Suspend Interrupt Disable">,
      Field<"SOF", 2, 1, ReadWrite, "Start Of Frame Interrupt Disable">,
      Field<"EORST", 3, 1, ReadWrite, "End of Reset Interrupt Disable">,
      Field<"WAKEUP", 4, 1, ReadWrite, "Wake Up Interrupt Disable">,
      Field<"EORSM", 5, 1, ReadWrite, "End Of Resume Interrupt Disable">,
      Field<"UPRSM", 6, 1, ReadWrite, "Upstream Resume Interrupt Disable">,
      Field<"RAMACER", 7, 1, ReadWrite, "Ram Access Interrupt Disable">,
      Field<"LPMNYET", 8, 1, ReadWrite, "Link Power Management Not Yet Interrupt Disable">,
      Field<"LPMSUSP", 9, 1, ReadWrite, "Link Power Management Suspend Interrupt Disable">,
    ], "DEVICE Device Interrupt Enable Clear">,
    Register<"INTENSET", 0x18, 16, [
      Field<"SUSPEND", 0, 1, ReadWrite, "Suspend Interrupt Enable">,
      Field<"SOF", 2, 1, ReadWrite, "Start Of Frame Interrupt Enable">,
      Field<"EORST", 3, 1, ReadWrite, "End of Reset Interrupt Enable">,
      Field<"WAKEUP", 4, 1, ReadWrite, "Wake Up Interrupt Enable">,
      Field<"EORSM", 5, 1, ReadWrite, "End Of Resume Interrupt Enable">,
      Field<"UPRSM", 6, 1, ReadWrite, "Upstream Resume Interrupt Enable">,
      Field<"RAMACER", 7, 1, ReadWrite, "Ram Access Interrupt Enable">,
      Field<"LPMNYET", 8, 1, ReadWrite, "Link Power Management Not Yet Interrupt Enable">,
      Field<"LPMSUSP", 9, 1, ReadWrite, "Link Power Management Suspend Interrupt Enable">,
    ], "DEVICE Device Interrupt Enable Set">,
    Register<"INTFLAG", 0x1c, 16, [
      Field<"SUSPEND", 0, 1, ReadWrite, "Suspend">,
      Field<"SOF", 2, 1, ReadWrite, "Start Of Frame">,
      Field<"EORST", 3, 1, ReadWrite, "End of Reset">,
      Field<"WAKEUP", 4, 1, ReadWrite, "Wake Up">,
      Field<"EORSM", 5, 1, ReadWrite, "End Of Resume">,
      Field<"UPRSM", 6, 1, ReadWrite, "Upstream Resume">,
      Field<"RAMACER", 7, 1, ReadWrite, "Ram Access">,
      Field<"LPMNYET", 8, 1, ReadWrite, "Link Power Management Not Yet">,
      Field<"LPMSUSP", 9, 1, ReadWrite, "Link Power Management Suspend">,
    ], "DEVICE Device Interrupt Flag">,
    Register<"EPINTSMRY", 0x20, 16, [
      Field<"EPINT", 0, 8, ReadOnly, "End Point Interrupt">,
    ], "DEVICE End Point Interrupt Summary">,
    Register<"DESCADD", 0x24, 32, [
      Field<"DESCADD", 0, 32, ReadWrite, "Descriptor Address Value">,
    ], "Descriptor Address">,
    Register<"PADCAL", 0x28, 16, [
      Field<"TRANSP", 0, 5, ReadWrite, "USB Pad Transp calibration">,
      Field<"TRANSN", 6, 5, ReadWrite, "USB Pad Transn calibration">,
      Field<"TRIM", 12, 3, ReadWrite, "USB Pad Trim calibration">,
    ], "USB PAD Calibration">,
  ];
  let subgroups = [
    PeripheralSubgroup<"DeviceEndpoint", 0x100, 8, USB_DEVICE_ENDPOINTPeripheral, 0x20>,
  ];
}

def USB : PeripheralInstance<"USB", 0x41005000, USBPeripheral>;

#endif // _PERIPHERALS_ATSAMD21_USB_TD
