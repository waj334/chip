#ifndef _PERIPHERALS_CC_HOST_RGF_TD
#define _PERIPHERALS_CC_HOST_RGF_TD

include "base.td"

def CC_HOST_RGFPeripheral : PeripheralType<"CC_HOST_RGF", "CRYPTOCELL HOST_RGF interface"> {
  let accessWidth = 32;
  let registers = [
    Register<"HOST_CRYPTOKEY_SEL", 0x1a38, 32, [
      Field<"HOST_CRYPTOKEY_SEL", 0, 2, ReadWrite, "Select the source of the HW key that is used by the AES engine", [
        Enum<"K_DR", 0, "Use device root key K_DR from CRYPTOCELL AO power domain">,
        Enum<"K_PRTL", 1, "Use hard-coded RTL key K_PRTL">,
        Enum<"Session", 2, "Use provided session key">,
      ]>,
    ], "AES hardware key select">,
    Register<"HOST_IOT_KPRTL_LOCK", 0x1a4c, 32, [
      Field<"HOST_IOT_KPRTL_LOCK", 0, 1, ReadWrite, "This register is the K_PRTL lock register. When this register is set, K_PRTL cannot be used and a zeroed key will be used instead. The value of this register is saved in the CRYPTOCELL AO power domain.", [
        Enum<"Disabled", 0, "K_PRTL can be selected for use from register HOST_CRYPTOKEY_SEL">,
        Enum<"Enabled", 1, "K_PRTL has been locked until next power-on reset (POR). If K_PRTL is selected anyway, a zeroed key will be used instead.">,
      ]>,
    ], "This write-once register is the K_PRTL lock register. When this register is set, K_PRTL cannot be used and a zeroed key will be used instead. The value of this register is saved in the CRYPTOCELL AO power domain.">,
    Register<"HOST_IOT_KDR0", 0x1a50, 32, [
      Field<"HOST_IOT_KDR0", 0, 32, ReadWrite, "Write: K_DR bits 31:0. Read: 0x00000000 when 128-bit K_DR key value is not yet retained in the CRYPTOCELL AO power domain. Read: 0x00000001 when 128-bit K_DR key value is successfully retained in the CRYPTOCELL AO power domain.">,
    ], "This register holds bits 31:0 of K_DR. The value of this register is saved in the CRYPTOCELL AO power domain. Reading from this address returns the K_DR valid status indicating if K_DR is successfully retained.">,
    Register<"HOST_IOT_KDR1", 0x1a54, 32, [
      Field<"HOST_IOT_KDR1", 0, 32, Write, "K_DR bits 63:32">,
    ], "This register holds bits 63:32 of K_DR. The value of this register is saved in the CRYPTOCELL AO power domain.">,
    Register<"HOST_IOT_KDR2", 0x1a58, 32, [
      Field<"HOST_IOT_KDR2", 0, 32, Write, "K_DR bits 95:64">,
    ], "This register holds bits 95:64 of K_DR. The value of this register is saved in the CRYPTOCELL AO power domain.">,
    Register<"HOST_IOT_KDR3", 0x1a5c, 32, [
      Field<"HOST_IOT_KDR3", 0, 32, Write, "K_DR bits 127:96">,
    ], "This register holds bits 127:96 of K_DR. The value of this register is saved in the CRYPTOCELL AO power domain.">,
    Register<"HOST_IOT_LCS", 0x1a60, 32, [
      Field<"LCS", 0, 3, ReadWrite, "Lifecycle state value. This field is write-once per reset.", [
        Enum<"Debug", 0, "CC310 operates in debug mode">,
        Enum<"Secure", 2, "CC310 operates in secure mode">,
      ]>,
      Field<"LCS_IS_VALID", 8, 1, ReadWrite, "Read-only field. Indicates if CRYPTOCELL LCS has been successfully configured since last reset.", [
        Enum<"Invalid", 0, "Valid LCS not yet retained in the CRYPTOCELL AO power domain">,
        Enum<"Valid", 1, "Valid LCS successfully retained in the CRYPTOCELL AO power domain">,
      ]>,
    ], "Controls lifecycle state (LCS) for CRYPTOCELL subsystem">,
  ];
}

class CC_HOST_RGFInstance<string Name, int Base> : PeripheralInstance<Name, Base, CC_HOST_RGFPeripheral>;
def CC_HOST_RGF : CC_HOST_RGFInstance<"CC_HOST_RGF", 0x5002a000>;

#endif // _PERIPHERALS_CC_HOST_RGF_TD
