#ifndef _PERIPHERALS_CCM_TD
#define _PERIPHERALS_CCM_TD

include "base.td"

def CCMPeripheral : PeripheralType<"CCM", "AES CCM Mode Encryption"> {
  let accessWidth = 32;
  let registers = [
    Register<"TASKS_KSGEN", 0x0, 32, [
      Field<"TASKS_KSGEN", 0, 1, Write, "Start generation of keystream. This operation will stop by itself when completed.", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Start generation of keystream. This operation will stop by itself when completed.">,
    Register<"TASKS_CRYPT", 0x4, 32, [
      Field<"TASKS_CRYPT", 0, 1, Write, "Start encryption/decryption. This operation will stop by itself when completed.", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Start encryption/decryption. This operation will stop by itself when completed.">,
    Register<"TASKS_STOP", 0x8, 32, [
      Field<"TASKS_STOP", 0, 1, Write, "Stop encryption/decryption", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Stop encryption/decryption">,
    Register<"TASKS_RATEOVERRIDE", 0xc, 32, [
      Field<"TASKS_RATEOVERRIDE", 0, 1, Write, "Override DATARATE setting in MODE register with the contents of the RATEOVERRIDE register for any ongoing encryption/decryption", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Override DATARATE setting in MODE register with the contents of the RATEOVERRIDE register for any ongoing encryption/decryption">,
    Register<"EVENTS_ENDKSGEN", 0x100, 32, [
      Field<"EVENTS_ENDKSGEN", 0, 1, ReadWrite, "Keystream generation complete", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Keystream generation complete">,
    Register<"EVENTS_ENDCRYPT", 0x104, 32, [
      Field<"EVENTS_ENDCRYPT", 0, 1, ReadWrite, "Encrypt/decrypt complete", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Encrypt/decrypt complete">,
    Register<"EVENTS_ERROR", 0x108, 32, [
      Field<"EVENTS_ERROR", 0, 1, ReadWrite, "Deprecated field - CCM error event", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Deprecated register - CCM error event">,
    Register<"SHORTS", 0x200, 32, [
      Field<"ENDKSGEN_CRYPT", 0, 1, ReadWrite, "Shortcut between event ENDKSGEN and task CRYPT", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
    ], "Shortcuts between local events and tasks">,
    Register<"INTENSET", 0x304, 32, [
      Field<"ENDKSGEN", 0, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event ENDKSGEN", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"ENDCRYPT", 1, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event ENDCRYPT", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"ERROR", 2, 1, ReadWriteOneToSet, "Deprecated intsetfield - Write '1' to enable interrupt for event ERROR", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
    ], "Enable interrupt">,
    Register<"INTENCLR", 0x308, 32, [
      Field<"ENDKSGEN", 0, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event ENDKSGEN", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"ENDCRYPT", 1, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event ENDCRYPT", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"ERROR", 2, 1, ReadWriteOneToClear, "Deprecated intclrfield - Write '1' to disable interrupt for event ERROR", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
    ], "Disable interrupt">,
    Register<"MICSTATUS", 0x400, 32, [
      Field<"MICSTATUS", 0, 1, Read, "The result of the MIC check performed during the previous decryption operation", [
        Enum<"CheckFailed", 0, "MIC check failed">,
        Enum<"CheckPassed", 1, "MIC check passed">,
      ]>,
    ], "MIC check result">,
    Register<"ENABLE", 0x500, 32, [
      Field<"ENABLE", 0, 2, ReadWrite, "Enable or disable CCM", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 2, "Enable">,
      ]>,
    ], "Enable">,
    Register<"MODE", 0x504, 32, [
      Field<"MODE", 0, 1, ReadWrite, "The mode of operation to be used. The settings in this register apply whenever either the KSGEN or CRYPT tasks are triggered.", [
        Enum<"Encryption", 0, "AES CCM packet encryption mode">,
        Enum<"Decryption", 1, "AES CCM packet decryption mode">,
      ]>,
      Field<"DATARATE", 16, 2, ReadWrite, "Radio data rate that the CCM shall run synchronous with", [
        Enum<"1Mbit", 0, "1 Mbps">,
        Enum<"2Mbit", 1, "2 Mbps">,
        Enum<"125Kbps", 2, "125 Kbps">,
        Enum<"500Kbps", 3, "500 Kbps">,
      ]>,
      Field<"LENGTH", 24, 1, ReadWrite, "Packet length configuration", [
        Enum<"Default", 0, "Default length. Effective length of LENGTH field in encrypted/decrypted packet is 5 bits. A keystream for packet payloads up to 27 bytes will be generated.">,
        Enum<"Extended", 1, "Extended length. Effective length of LENGTH field in encrypted/decrypted packet is 8 bits. A keystream for packet payloads up to MAXPACKETSIZE bytes will be generated.">,
      ]>,
    ], "Operation mode">,
    Register<"CNFPTR", 0x508, 32, [
      Field<"CNFPTR", 0, 32, ReadWrite, "Pointer to the data structure holding the AES key and the CCM NONCE vector (see Table 1 CCM data structure overview)">,
    ], "Pointer to data structure holding AES key and NONCE vector">,
    Register<"INPTR", 0x50c, 32, [
      Field<"INPTR", 0, 32, ReadWrite, "Input pointer">,
    ], "Input pointer">,
    Register<"OUTPTR", 0x510, 32, [
      Field<"OUTPTR", 0, 32, ReadWrite, "Output pointer">,
    ], "Output pointer">,
    Register<"SCRATCHPTR", 0x514, 32, [
      Field<"SCRATCHPTR", 0, 32, ReadWrite, "Pointer to a scratch data area used for temporary storage during keystream generation, MIC generation and encryption/decryption.">,
    ], "Pointer to data area used for temporary storage">,
    Register<"MAXPACKETSIZE", 0x518, 32, [
      Field<"MAXPACKETSIZE", 0, 8, ReadWrite, "Length of keystream generated when MODE.LENGTH = Extended. This value must be greater or equal to the subsequent packet payload to be encrypted/decrypted.">,
    ], "Length of keystream generated when MODE.LENGTH = Extended.">,
    Register<"RATEOVERRIDE", 0x51c, 32, [
      Field<"RATEOVERRIDE", 0, 2, ReadWrite, "Data rate override setting.", [
        Enum<"1Mbit", 0, "1 Mbps">,
        Enum<"2Mbit", 1, "2 Mbps">,
        Enum<"125Kbps", 2, "125 Kbps">,
        Enum<"500Kbps", 3, "500 Kbps">,
      ]>,
    ], "Data rate override setting.">,
  ];
}

class CCMInstance<string Name, int Base> : PeripheralInstance<Name, Base, CCMPeripheral>;
def CCM : CCMInstance<"CCM", 0x4000f000>;

#endif // _PERIPHERALS_CCM_TD
