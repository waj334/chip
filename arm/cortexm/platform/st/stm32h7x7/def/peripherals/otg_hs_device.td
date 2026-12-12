#ifndef _PERIPHERALS_OTG_HS_DEVICE_TD
#define _PERIPHERALS_OTG_HS_DEVICE_TD

include "base.td"

def OTG_HS_IN_ENDPOINTPeripheral : PeripheralType<"OTG_HS_IN_ENDPOINT", "USB OTG Device IN Endpoint"> {
  let accessWidth = 32;
  let size = 32;
  let registers = [
    Register<"DIEPCTL", 0x0, 32, [
      Field<"MPSIZ", 0, 11, ReadWrite, "Maximum packet size">,
      Field<"USBAEP", 15, 1, ReadWrite, "USB active endpoint">,
      Field<"EONUM_DPID", 16, 1, Read, "Even/odd frame or data PID">,
      Field<"NAKSTS", 17, 1, Read, "NAK status">,
      Field<"EPTYP", 18, 2, ReadWrite, "Endpoint type">,
      Field<"STALL", 21, 1, ReadWrite, "STALL handshake">,
      Field<"TXFNUM", 22, 4, ReadWrite, "TxFIFO number">,
      Field<"CNAK", 26, 1, WriteOneToSet, "Clear NAK">,
      Field<"SNAK", 27, 1, WriteOneToSet, "Set NAK">,
      Field<"SD0PID_SEVNFRM", 28, 1, WriteOneToSet, "Set DATA0 PID / even frame">,
      Field<"SODDFRM", 29, 1, WriteOneToSet, "Set odd frame">,
      Field<"EPDIS", 30, 1, ReadWriteOneToSet, "Endpoint disable">,
      Field<"EPENA", 31, 1, ReadWriteOneToSet, "Endpoint enable">,
    ], "OTG device IN endpoint control register">,
    Register<"DIEPINT", 0x8, 32, [
      Field<"XFRC", 0, 1, ReadWriteOneToClear, "Transfer completed interrupt">,
      Field<"EPDISD", 1, 1, ReadWriteOneToClear, "Endpoint disabled interrupt">,
      Field<"TOC", 3, 1, ReadWriteOneToClear, "Timeout condition">,
      Field<"ITTXFE", 4, 1, ReadWriteOneToClear, "IN token received when TxFIFO is empty">,
      Field<"INEPNM", 5, 1, ReadWriteOneToClear, "IN token received with EP mismatch">,
      Field<"INEPNE", 6, 1, ReadWriteOneToClear, "IN endpoint NAK effective">,
      Field<"TXFE", 7, 1, Read, "Transmit FIFO empty">,
      Field<"TXFIFOUDRN", 8, 1, ReadWriteOneToClear, "Transmit Fifo Underrun">,
      Field<"BNA", 9, 1, ReadWriteOneToClear, "Buffer not available interrupt">,
      Field<"PKTDRPSTS", 11, 1, ReadWriteOneToClear, "Packet dropped status">,
      Field<"BERR", 12, 1, ReadWriteOneToClear, "Babble error interrupt">,
      Field<"NAK", 13, 1, ReadWriteOneToClear, "NAK interrupt">,
    ], "OTG device IN endpoint interrupt register">,
    Register<"DIEPTSIZ", 0x10, 32, [
      Field<"XFRSIZ", 0, 19, ReadWrite, "Transfer size">,
      Field<"PKTCNT", 19, 10, ReadWrite, "Packet count">,
      Field<"MCNT", 29, 2, ReadWrite, "Multi count">,
    ], "OTG device IN endpoint transfer size register">,
    Register<"DIEPDMA", 0x14, 32, [
      Field<"DMAADDR", 0, 32, ReadWrite, "DMA address">,
    ], "OTG device IN endpoint DMA address register">,
    Register<"DTXFSTS", 0x18, 32, [
      Field<"INEPTFSAV", 0, 16, Read, "IN endpoint TxFIFO space available">,
    ], "OTG device IN endpoint transmit FIFO status register">,
  ];
}

def OTG_HS_OUT_ENDPOINTPeripheral : PeripheralType<"OTG_HS_OUT_ENDPOINT", "USB OTG Device OUT Endpoint"> {
  let accessWidth = 32;
  let size = 32;
  let registers = [
    Register<"DOEPCTL", 0x0, 32, [
      Field<"MPSIZ", 0, 11, ReadWrite, "Maximum packet size">,
      Field<"USBAEP", 15, 1, ReadWrite, "USB active endpoint">,
      Field<"EONUM_DPID", 16, 1, Read, "Even odd frame/Endpoint data PID">,
      Field<"NAKSTS", 17, 1, Read, "NAK status">,
      Field<"EPTYP", 18, 2, ReadWrite, "Endpoint type">,
      Field<"SNPM", 20, 1, ReadWrite, "Snoop mode">,
      Field<"STALL", 21, 1, ReadWrite, "STALL handshake">,
      Field<"CNAK", 26, 1, WriteOneToSet, "Clear NAK">,
      Field<"SNAK", 27, 1, WriteOneToSet, "Set NAK">,
      Field<"SD0PID_SEVNFRM", 28, 1, WriteOneToSet, "Set DATA0 PID/Set even frame">,
      Field<"SODDFRM", 29, 1, WriteOneToSet, "Set odd frame">,
      Field<"EPDIS", 30, 1, ReadWriteOneToSet, "Endpoint disable">,
      Field<"EPENA", 31, 1, ReadWriteOneToSet, "Endpoint enable">,
    ], "OTG device OUT endpoint control register">,
    Register<"DOEPINT", 0x8, 32, [
      Field<"XFRC", 0, 1, ReadWriteOneToClear, "Transfer completed interrupt">,
      Field<"EPDISD", 1, 1, ReadWriteOneToClear, "Endpoint disabled interrupt">,
      Field<"STUP", 3, 1, ReadWriteOneToClear, "SETUP phase done">,
      Field<"OTEPDIS", 4, 1, ReadWriteOneToClear, "OUT token received when endpoint disabled">,
      Field<"STSPHSRX", 5, 1, ReadWriteOneToClear, "Status phase received for control write">,
      Field<"B2BSTUP", 6, 1, ReadWriteOneToClear, "Back-to-back SETUP packets received">,
      Field<"NYET", 14, 1, ReadWriteOneToClear, "NYET interrupt">,
    ], "OTG device OUT endpoint interrupt register">,
    Register<"DOEPTSIZ", 0x10, 32, [
      Field<"XFRSIZ", 0, 19, ReadWrite, "Transfer size">,
      Field<"PKTCNT", 19, 10, ReadWrite, "Packet count">,
      Field<"RXDPID_STUPCNT", 29, 2, ReadWrite, "Received data PID/SETUP packet count">,
    ], "OTG device OUT endpoint transfer size register">,
    Register<"DOEPDMA", 0x14, 32, [
      Field<"DMAADDR", 0, 32, ReadWrite, "DMA address">,
    ], "OTG device OUT endpoint DMA address register">,
  ];
}

def OTG_HS_DEVICEPeripheral : PeripheralType<"OTG_HS_DEVICE", "USB 1 on the go high speed"> {
  let accessWidth = 32;
  let registers = [
    Register<"OTG_HS_DCFG", 0x0, 32, [
      Field<"DSPD", 0, 2, ReadWrite, "Device speed">,
      Field<"NZLSOHSK", 2, 1, ReadWrite, "Nonzero-length status OUT handshake">,
      Field<"DAD", 4, 7, ReadWrite, "Device address">,
      Field<"PFIVL", 11, 2, ReadWrite, "Periodic (micro)frame interval">,
      Field<"PERSCHIVL", 24, 2, ReadWrite, "Periodic scheduling interval">,
    ], "OTG_HS device configuration register">,
    Register<"OTG_HS_DCTL", 0x4, 32, [
      Field<"RWUSIG", 0, 1, ReadWrite, "Remote wakeup signaling">,
      Field<"SDIS", 1, 1, ReadWrite, "Soft disconnect">,
      Field<"GINSTS", 2, 1, Read, "Global IN NAK status">,
      Field<"GONSTS", 3, 1, Read, "Global OUT NAK status">,
      Field<"TCTL", 4, 3, ReadWrite, "Test control">,
      Field<"SGINAK", 7, 1, WriteOneToSet, "Set global IN NAK">,
      Field<"CGINAK", 8, 1, WriteOneToSet, "Clear global IN NAK">,
      Field<"SGONAK", 9, 1, WriteOneToSet, "Set global OUT NAK">,
      Field<"CGONAK", 10, 1, WriteOneToSet, "Clear global OUT NAK">,
      Field<"POPRGDNE", 11, 1, ReadWrite, "Power-on programming done">,
    ], "OTG_HS device control register">,
    Register<"OTG_HS_DSTS", 0x8, 32, [
      Field<"SUSPSTS", 0, 1, ReadWrite, "Suspend status">,
      Field<"ENUMSPD", 1, 2, ReadWrite, "Enumerated speed">,
      Field<"EERR", 3, 1, ReadWrite, "Erratic error">,
      Field<"FNSOF", 8, 14, ReadWrite, "Frame number of the received SOF">,
    ], "OTG_HS device status register">,
    Register<"OTG_HS_DIEPMSK", 0x10, 32, [
      Field<"XFRCM", 0, 1, ReadWrite, "Transfer completed interrupt mask">,
      Field<"EPDM", 1, 1, ReadWrite, "Endpoint disabled interrupt mask">,
      Field<"TOM", 3, 1, ReadWrite, "Timeout condition mask (nonisochronous endpoints)">,
      Field<"ITTXFEMSK", 4, 1, ReadWrite, "IN token received when TxFIFO empty mask">,
      Field<"INEPNMM", 5, 1, ReadWrite, "IN token received with EP mismatch mask">,
      Field<"INEPNEM", 6, 1, ReadWrite, "IN endpoint NAK effective mask">,
      Field<"TXFURM", 8, 1, ReadWrite, "FIFO underrun mask">,
      Field<"BIM", 9, 1, ReadWrite, "BNA interrupt mask">,
    ], "OTG_HS device IN endpoint common interrupt mask register">,
    Register<"OTG_HS_DOEPMSK", 0x14, 32, [
      Field<"XFRCM", 0, 1, ReadWrite, "Transfer completed interrupt mask">,
      Field<"EPDM", 1, 1, ReadWrite, "Endpoint disabled interrupt mask">,
      Field<"STUPM", 3, 1, ReadWrite, "SETUP phase done mask">,
      Field<"OTEPDM", 4, 1, ReadWrite, "OUT token received when endpoint disabled mask">,
      Field<"B2BSTUP", 6, 1, ReadWrite, "Back-to-back SETUP packets received mask">,
      Field<"OPEM", 8, 1, ReadWrite, "OUT packet error mask">,
      Field<"BOIM", 9, 1, ReadWrite, "BNA interrupt mask">,
    ], "OTG_HS device OUT endpoint common interrupt mask register">,
    Register<"OTG_HS_DAINT", 0x18, 32, [
      Field<"IEPINT", 0, 16, ReadWrite, "IN endpoint interrupt bits">,
      Field<"OEPINT", 16, 16, ReadWrite, "OUT endpoint interrupt bits">,
    ], "OTG_HS device all endpoints interrupt register">,
    Register<"OTG_HS_DAINTMSK", 0x1c, 32, [
      Field<"IEPM", 0, 16, ReadWrite, "IN EP interrupt mask bits">,
      Field<"OEPM", 16, 16, ReadWrite, "OUT EP interrupt mask bits">,
    ], "OTG_HS all endpoints interrupt mask register">,
    Register<"OTG_HS_DVBUSDIS", 0x28, 32, [
      Field<"VBUSDT", 0, 16, ReadWrite, "Device VBUS discharge time">,
    ], "OTG_HS device VBUS discharge time register">,
    Register<"OTG_HS_DVBUSPULSE", 0x2c, 32, [
      Field<"DVBUSP", 0, 12, ReadWrite, "Device VBUS pulsing time">,
    ], "OTG_HS device VBUS pulsing time register">,
    Register<"OTG_HS_DTHRCTL", 0x30, 32, [
      Field<"NONISOTHREN", 0, 1, ReadWrite, "Nonisochronous IN endpoints threshold enable">,
      Field<"ISOTHREN", 1, 1, ReadWrite, "ISO IN endpoint threshold enable">,
      Field<"TXTHRLEN", 2, 9, ReadWrite, "Transmit threshold length">,
      Field<"RXTHREN", 16, 1, ReadWrite, "Receive threshold enable">,
      Field<"RXTHRLEN", 17, 9, ReadWrite, "Receive threshold length">,
      Field<"ARPEN", 27, 1, ReadWrite, "Arbiter parking enable">,
    ], "OTG_HS Device threshold control register">,
    Register<"OTG_HS_DIEPEMPMSK", 0x34, 32, [
      Field<"INEPTXFEM", 0, 16, ReadWrite, "IN EP Tx FIFO empty interrupt mask bits">,
    ], "OTG_HS device IN endpoint FIFO empty interrupt mask register">,
    Register<"OTG_HS_DEACHINT", 0x38, 32, [
      Field<"IEP1INT", 1, 1, ReadWrite, "IN endpoint 1interrupt bit">,
      Field<"OEP1INT", 17, 1, ReadWrite, "OUT endpoint 1 interrupt bit">,
    ], "OTG_HS device each endpoint interrupt register">,
    Register<"OTG_HS_DEACHINTMSK", 0x3c, 32, [
      Field<"IEP1INTM", 1, 1, ReadWrite, "IN Endpoint 1 interrupt mask bit">,
      Field<"OEP1INTM", 17, 1, ReadWrite, "OUT Endpoint 1 interrupt mask bit">,
    ], "OTG_HS device each endpoint interrupt register mask">,
  ];
  let subgroups = [
    PeripheralSubgroup<"InEndpoint", 0x100, 9, OTG_HS_IN_ENDPOINTPeripheral, 0x20>,
    PeripheralSubgroup<"OutEndpoint", 0x300, 9, OTG_HS_OUT_ENDPOINTPeripheral, 0x20>,
  ];
}

class OTG_HS_DEVICEInstance<string Name, int Base> : PeripheralInstance<Name, Base, OTG_HS_DEVICEPeripheral>;
def OTG1_HS_DEVICE : OTG_HS_DEVICEInstance<"OTG1_HS_DEVICE", 0x40040800>;
def OTG2_HS_DEVICE : OTG_HS_DEVICEInstance<"OTG2_HS_DEVICE", 0x40080800>;

def OTG_HS_DEVICEGroup : PeripheralGroup<[ OTG1_HS_DEVICE, OTG2_HS_DEVICE ]>;

#endif // _PERIPHERALS_OTG_HS_DEVICE_TD
