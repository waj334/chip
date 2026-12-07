#ifndef _PERIPHERALS_FICR_TD
#define _PERIPHERALS_FICR_TD

include "base.td"

def FICR_INFOPeripheral : PeripheralType<"INFO", "Device info"> {
  let accessWidth = 32;
  let registers = [
    Register<"PART", 0x0, 32, [
      Field<"PART", 0, 32, Read, "Part code", [
        Enum<"N52820", 337952, "nRF52820">,
        Enum<"N52833", 337971, "nRF52833">,
        Enum<"N52840", 337984, "nRF52840">,
        Enum<"Unspecified", 4294967295, "Unspecified">,
      ]>,
    ], "Part code">,
    Register<"VARIANT", 0x4, 32, [
      Field<"VARIANT", 0, 32, Read, "Build code (hardware version and production configuration). Encoded as ASCII.", [
        Enum<"AAAA", 1094795585, "AAAA">,
        Enum<"BAAA", 1111572801, "BAAA">,
        Enum<"CAAA", 1128350017, "CAAA">,
        Enum<"AABA", 1094795841, "AABA">,
        Enum<"AABB", 1094795842, "AABB">,
        Enum<"AACA", 1094796097, "AACA">,
        Enum<"AAAB", 1094795586, "AAAB">,
        Enum<"AAC0", 1094796080, "AAC0">,
        Enum<"AADA", 1094796353, "AADA">,
        Enum<"AAD0", 1094796336, "AAD0">,
        Enum<"AAD1", 1094796337, "AAD1">,
        Enum<"AAEA", 1094796609, "AAEA">,
        Enum<"Unspecified", 4294967295, "Unspecified">,
      ]>,
    ], "Build code (hardware version and production configuration)">,
    Register<"PACKAGE", 0x8, 32, [
      Field<"PACKAGE", 0, 32, Read, "Package option", [
        Enum<"QI", 8196, "QIxx - 7x7 73-pin aQFN">,
        Enum<"CK", 8197, "CKxx - 3.544 x 3.607 WLCSP">,
        Enum<"Unspecified", 4294967295, "Unspecified">,
      ]>,
    ], "Package option">,
    Register<"RAM", 0xc, 32, [
      Field<"RAM", 0, 32, Read, "RAM variant", [
        Enum<"K16", 16, "16 kByte RAM">,
        Enum<"K32", 32, "32 kByte RAM">,
        Enum<"K64", 64, "64 kByte RAM">,
        Enum<"K128", 128, "128 kByte RAM">,
        Enum<"K256", 256, "256 kByte RAM">,
        Enum<"Unspecified", 4294967295, "Unspecified">,
      ]>,
    ], "RAM variant">,
    Register<"FLASH", 0x10, 32, [
      Field<"FLASH", 0, 32, Read, "Flash variant", [
        Enum<"K128", 128, "128 kByte FLASH">,
        Enum<"K256", 256, "256 kByte FLASH">,
        Enum<"K512", 512, "512 kByte FLASH">,
        Enum<"K1024", 1024, "1 MByte FLASH">,
        Enum<"K2048", 2048, "2 MByte FLASH">,
        Enum<"Unspecified", 4294967295, "Unspecified">,
      ]>,
    ], "Flash variant">,
  ];
}

def FICR_TEMPPeripheral : PeripheralType<"TEMP", "Registers storing factory TEMP module linearization coefficients"> {
  let accessWidth = 32;
  let registers = [
    Register<"A0", 0x0, 32, [
      Field<"A", 0, 12, Read, "A (slope definition) register.">,
    ], "Slope definition A0">,
    Register<"A1", 0x4, 32, [
      Field<"A", 0, 12, Read, "A (slope definition) register.">,
    ], "Slope definition A1">,
    Register<"A2", 0x8, 32, [
      Field<"A", 0, 12, Read, "A (slope definition) register.">,
    ], "Slope definition A2">,
    Register<"A3", 0xc, 32, [
      Field<"A", 0, 12, Read, "A (slope definition) register.">,
    ], "Slope definition A3">,
    Register<"A4", 0x10, 32, [
      Field<"A", 0, 12, Read, "A (slope definition) register.">,
    ], "Slope definition A4">,
    Register<"A5", 0x14, 32, [
      Field<"A", 0, 12, Read, "A (slope definition) register.">,
    ], "Slope definition A5">,
    Register<"B0", 0x18, 32, [
      Field<"B", 0, 14, Read, "B (y-intercept)">,
    ], "Y-intercept B0">,
    Register<"B1", 0x1c, 32, [
      Field<"B", 0, 14, Read, "B (y-intercept)">,
    ], "Y-intercept B1">,
    Register<"B2", 0x20, 32, [
      Field<"B", 0, 14, Read, "B (y-intercept)">,
    ], "Y-intercept B2">,
    Register<"B3", 0x24, 32, [
      Field<"B", 0, 14, Read, "B (y-intercept)">,
    ], "Y-intercept B3">,
    Register<"B4", 0x28, 32, [
      Field<"B", 0, 14, Read, "B (y-intercept)">,
    ], "Y-intercept B4">,
    Register<"B5", 0x2c, 32, [
      Field<"B", 0, 14, Read, "B (y-intercept)">,
    ], "Y-intercept B5">,
    Register<"T0", 0x30, 32, [
      Field<"T", 0, 8, Read, "T (segment end) register">,
    ], "Segment end T0">,
    Register<"T1", 0x34, 32, [
      Field<"T", 0, 8, Read, "T (segment end) register">,
    ], "Segment end T1">,
    Register<"T2", 0x38, 32, [
      Field<"T", 0, 8, Read, "T (segment end) register">,
    ], "Segment end T2">,
    Register<"T3", 0x3c, 32, [
      Field<"T", 0, 8, Read, "T (segment end) register">,
    ], "Segment end T3">,
    Register<"T4", 0x40, 32, [
      Field<"T", 0, 8, Read, "T (segment end) register">,
    ], "Segment end T4">,
  ];
}

def FICR_NFCPeripheral : PeripheralType<"NFC", "Unspecified"> {
  let accessWidth = 32;
  let registers = [
    Register<"TAGHEADER0", 0x0, 32, [
      Field<"MFGID", 0, 8, Read, "Default Manufacturer ID: Nordic Semiconductor ASA has ICM 0x5F">,
      Field<"UD1", 8, 8, Read, "Unique identifier byte 1">,
      Field<"UD2", 16, 8, Read, "Unique identifier byte 2">,
      Field<"UD3", 24, 8, Read, "Unique identifier byte 3">,
    ], "Default header for NFC tag. Software can read these values to populate NFCID1_3RD_LAST, NFCID1_2ND_LAST, and NFCID1_LAST.">,
    Register<"TAGHEADER1", 0x4, 32, [
      Field<"UD4", 0, 8, Read, "Unique identifier byte 4">,
      Field<"UD5", 8, 8, Read, "Unique identifier byte 5">,
      Field<"UD6", 16, 8, Read, "Unique identifier byte 6">,
      Field<"UD7", 24, 8, Read, "Unique identifier byte 7">,
    ], "Default header for NFC tag. Software can read these values to populate NFCID1_3RD_LAST, NFCID1_2ND_LAST, and NFCID1_LAST.">,
    Register<"TAGHEADER2", 0x8, 32, [
      Field<"UD8", 0, 8, Read, "Unique identifier byte 8">,
      Field<"UD9", 8, 8, Read, "Unique identifier byte 9">,
      Field<"UD10", 16, 8, Read, "Unique identifier byte 10">,
      Field<"UD11", 24, 8, Read, "Unique identifier byte 11">,
    ], "Default header for NFC tag. Software can read these values to populate NFCID1_3RD_LAST, NFCID1_2ND_LAST, and NFCID1_LAST.">,
    Register<"TAGHEADER3", 0xc, 32, [
      Field<"UD12", 0, 8, Read, "Unique identifier byte 12">,
      Field<"UD13", 8, 8, Read, "Unique identifier byte 13">,
      Field<"UD14", 16, 8, Read, "Unique identifier byte 14">,
      Field<"UD15", 24, 8, Read, "Unique identifier byte 15">,
    ], "Default header for NFC tag. Software can read these values to populate NFCID1_3RD_LAST, NFCID1_2ND_LAST, and NFCID1_LAST.">,
  ];
}

def FICR_TRNG90BPeripheral : PeripheralType<"TRNG90B", "NIST800-90B RNG calibration data"> {
  let accessWidth = 32;
  let registers = [
    Register<"BYTES", 0x0, 32, [
      Field<"BYTES", 0, 32, Read, "Amount of bytes for the required entropy bits">,
    ], "Amount of bytes for the required entropy bits">,
    Register<"RCCUTOFF", 0x4, 32, [
      Field<"RCCUTOFF", 0, 32, Read, "Repetition counter cutoff">,
    ], "Repetition counter cutoff">,
    Register<"APCUTOFF", 0x8, 32, [
      Field<"APCUTOFF", 0, 32, Read, "Adaptive proportion cutoff">,
    ], "Adaptive proportion cutoff">,
    Register<"STARTUP", 0xc, 32, [
      Field<"STARTUP", 0, 32, Read, "Amount of bytes for the startup tests">,
    ], "Amount of bytes for the startup tests">,
    Register<"ROSC1", 0x10, 32, [
      Field<"ROSC1", 0, 32, Read, "Sample count for ring oscillator 1">,
    ], "Sample count for ring oscillator 1">,
    Register<"ROSC2", 0x14, 32, [
      Field<"ROSC2", 0, 32, Read, "Sample count for ring oscillator 2">,
    ], "Sample count for ring oscillator 2">,
    Register<"ROSC3", 0x18, 32, [
      Field<"ROSC3", 0, 32, Read, "Sample count for ring oscillator 3">,
    ], "Sample count for ring oscillator 3">,
    Register<"ROSC4", 0x1c, 32, [
      Field<"ROSC4", 0, 32, Read, "Sample count for ring oscillator 4">,
    ], "Sample count for ring oscillator 4">,
  ];
}

def FICRPeripheral : PeripheralType<"FICR", "Factory information configuration registers"> {
  let accessWidth = 32;
  let subgroups = [
    PeripheralSubgroup<"INFO", 0x100, 1, FICR_INFOPeripheral, 0>,
    PeripheralSubgroup<"TEMP", 0x404, 1, FICR_TEMPPeripheral, 0>,
    PeripheralSubgroup<"NFC", 0x450, 1, FICR_NFCPeripheral, 0>,
    PeripheralSubgroup<"TRNG90B", 0xc00, 1, FICR_TRNG90BPeripheral, 0>,
  ];
  let registers = [
    Register<"CODEPAGESIZE", 0x10, 32, [
      Field<"CODEPAGESIZE", 0, 32, Read, "Code memory page size">,
    ], "Code memory page size">,
    Register<"CODESIZE", 0x14, 32, [
      Field<"CODESIZE", 0, 32, Read, "Code memory size in number of pages">,
    ], "Code memory size">,
    RepeatingRegister<"DEVICEID", 2, 0x60, 32, [
      Field<"DEVICEID", 0, 32, Read, "64 bit unique device identifier">,
    ], "Description collection: Device identifier">,
    RepeatingRegister<"ER", 4, 0x80, 32, [
      Field<"ER", 0, 32, Read, "Encryption root, word n">,
    ], "Description collection: Encryption root, word n">,
    RepeatingRegister<"IR", 4, 0x90, 32, [
      Field<"IR", 0, 32, Read, "Identity Root, word n">,
    ], "Description collection: Identity Root, word n">,
    Register<"DEVICEADDRTYPE", 0xa0, 32, [
      Field<"DEVICEADDRTYPE", 0, 1, Read, "Device address type", [
        Enum<"Public", 0, "Public address">,
        Enum<"Random", 1, "Random address">,
      ]>,
    ], "Device address type">,
    RepeatingRegister<"DEVICEADDR", 2, 0xa4, 32, [
      Field<"DEVICEADDR", 0, 32, Read, "48 bit device address">,
    ], "Description collection: Device address n">,
    RepeatingRegister<"PRODTEST", 3, 0x350, 32, [
      Field<"PRODTEST", 0, 32, Read, "Production test signature n", [
        Enum<"Done", 3141677471, "Production tests done">,
        Enum<"NotDone", 4294967295, "Production tests not done">,
      ]>,
    ], "Description collection: Production test signature n">,
  ];
}

class FICRInstance<string Name, int Base> : PeripheralInstance<Name, Base, FICRPeripheral>;
def FICR : FICRInstance<"FICR", 0x10000000>;

#endif // _PERIPHERALS_FICR_TD
