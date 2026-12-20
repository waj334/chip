#ifndef _PERIPHERALS_ATSAMX5X_ICM_TD
#define _PERIPHERALS_ATSAMX5X_ICM_TD

include "base.td"

def ICM_ICM_DESCRIPTORPeripheral : PeripheralType<"ICM_DESCRIPTOR", "Integrity Check Monitor"> {
  let registers = [
    Register<"RADDR", 0x0, 32, [], "Region Start Address">,
    Register<"RCFG", 0x4, 32, [
      Field<"CDWBN", 0, 1, ReadWrite, "Compare Digest Write Back", [
        Enum<"WRBA", 0, "">,
        Enum<"COMP", 1, "">,
      ]>,
      Field<"WRAP", 1, 1, ReadWrite, "Region Wrap", [
        Enum<"NO", 0, "">,
        Enum<"YES", 1, "">,
      ]>,
      Field<"EOM", 2, 1, ReadWrite, "End of Monitoring", [
        Enum<"NO", 0, "">,
        Enum<"YES", 1, "">,
      ]>,
      Field<"RHIEN", 4, 1, ReadWrite, "Region Hash Interrupt Enable", [
        Enum<"EN", 0, "">,
        Enum<"DIS", 1, "">,
      ]>,
      Field<"DMIEN", 5, 1, ReadWrite, "Region Digest Mismatch Interrupt Enable", [
        Enum<"EN", 0, "">,
        Enum<"DIS", 1, "">,
      ]>,
      Field<"BEIEN", 6, 1, ReadWrite, "Region Bus Error Interrupt Enable", [
        Enum<"EN", 0, "">,
        Enum<"DIS", 1, "">,
      ]>,
      Field<"WCIEN", 7, 1, ReadWrite, "Region Wrap Condition Detected Interrupt Enable", [
        Enum<"EN", 0, "">,
        Enum<"DIS", 1, "">,
      ]>,
      Field<"ECIEN", 8, 1, ReadWrite, "Region End bit Condition detected Interrupt Enable", [
        Enum<"EN", 0, "">,
        Enum<"DIS", 1, "">,
      ]>,
      Field<"SUIEN", 9, 1, ReadWrite, "Region Status Updated Interrupt Enable", [
        Enum<"EN", 0, "">,
        Enum<"DIS", 1, "">,
      ]>,
      Field<"PROCDLY", 10, 1, ReadWrite, "SHA Processing Delay", [
        Enum<"SHORT", 0, "">,
        Enum<"LONG", 1, "">,
      ]>,
      Field<"ALGO", 12, 3, ReadWrite, "SHA Algorithm">,
      Field<"MRPROT", 24, 6, ReadWrite, "Memory Region AHB Protection">,
    ], "Region Configuration">,
    Register<"RCTRL", 0x8, 32, [
      Field<"TRSIZE", 0, 16, ReadWrite, "Transfer Size">,
    ], "Region Control">,
    Register<"RNEXT", 0xc, 32, [], "Region Next Address">,
  ];
}

def ICMPeripheral : PeripheralType<"ICM", "Integrity Check Monitor"> {
  let registers = [
    Register<"CFG", 0x0, 32, [
      Field<"WBDIS", 0, 1, ReadWrite, "Write Back Disable">,
      Field<"EOMDIS", 1, 1, ReadWrite, "End of Monitoring Disable">,
      Field<"SLBDIS", 2, 1, ReadWrite, "Secondary List Branching Disable">,
      Field<"BBC", 4, 4, ReadWrite, "Bus Burden Control">,
      Field<"ASCD", 8, 1, ReadWrite, "Automatic Switch To Compare Digest">,
      Field<"DUALBUFF", 9, 1, ReadWrite, "Dual Input Buffer">,
      Field<"UIHASH", 12, 1, ReadWrite, "User Initial Hash Value">,
      Field<"UALGO", 13, 3, ReadWrite, "User SHA Algorithm", [
        Enum<"SHA1", 0, "SHA1 Algorithm">,
        Enum<"SHA256", 1, "SHA256 Algorithm">,
        Enum<"SHA224", 4, "SHA224 Algorithm">,
      ]>,
      Field<"HAPROT", 16, 6, ReadWrite, "Region Hash Area Protection">,
      Field<"DAPROT", 24, 6, ReadWrite, "Region Descriptor Area Protection">,
    ], "Configuration">,
    Register<"CTRL", 0x4, 32, [
      Field<"ENABLE", 0, 1, WriteOnly, "ICM Enable">,
      Field<"DISABLE", 1, 1, WriteOnly, "ICM Disable Register">,
      Field<"SWRST", 2, 1, WriteOneToSet, "Software Reset">,
      Field<"REHASH", 4, 4, WriteOnly, "Recompute Internal Hash">,
      Field<"RMDIS", 8, 4, WriteOnly, "Region Monitoring Disable">,
      Field<"RMEN", 12, 4, WriteOnly, "Region Monitoring Enable">,
    ], "Control">,
    Register<"SR", 0x8, 32, [
      Field<"ENABLE", 0, 1, ReadOnly, "ICM Controller Enable Register">,
      Field<"RAWRMDIS", 8, 4, ReadOnly, "RAW Region Monitoring Disabled Status">,
      Field<"RMDIS", 12, 4, ReadOnly, "Region Monitoring Disabled Status">,
    ], "Status">,
    Register<"IER", 0x10, 32, [
      Field<"RHC", 0, 4, WriteOnly, "Region Hash Completed Interrupt Enable">,
      Field<"RDM", 4, 4, WriteOnly, "Region Digest Mismatch Interrupt Enable">,
      Field<"RBE", 8, 4, WriteOnly, "Region Bus Error Interrupt Enable">,
      Field<"RWC", 12, 4, WriteOnly, "Region Wrap Condition detected Interrupt Enable">,
      Field<"REC", 16, 4, WriteOnly, "Region End bit Condition Detected Interrupt Enable">,
      Field<"RSU", 20, 4, WriteOnly, "Region Status Updated Interrupt Disable">,
      Field<"URAD", 24, 1, WriteOnly, "Undefined Register Access Detection Interrupt Enable">,
    ], "Interrupt Enable">,
    Register<"IDR", 0x14, 32, [
      Field<"RHC", 0, 4, WriteOnly, "Region Hash Completed Interrupt Disable">,
      Field<"RDM", 4, 4, WriteOnly, "Region Digest Mismatch Interrupt Disable">,
      Field<"RBE", 8, 4, WriteOnly, "Region Bus Error Interrupt Disable">,
      Field<"RWC", 12, 4, WriteOnly, "Region Wrap Condition Detected Interrupt Disable">,
      Field<"REC", 16, 4, WriteOnly, "Region End bit Condition detected Interrupt Disable">,
      Field<"RSU", 20, 4, WriteOnly, "Region Status Updated Interrupt Disable">,
      Field<"URAD", 24, 1, WriteOnly, "Undefined Register Access Detection Interrupt Disable">,
    ], "Interrupt Disable">,
    Register<"IMR", 0x18, 32, [
      Field<"RHC", 0, 4, ReadOnly, "Region Hash Completed Interrupt Mask">,
      Field<"RDM", 4, 4, ReadOnly, "Region Digest Mismatch Interrupt Mask">,
      Field<"RBE", 8, 4, ReadOnly, "Region Bus Error Interrupt Mask">,
      Field<"RWC", 12, 4, ReadOnly, "Region Wrap Condition Detected Interrupt Mask">,
      Field<"REC", 16, 4, ReadOnly, "Region End bit Condition Detected Interrupt Mask">,
      Field<"RSU", 20, 4, ReadOnly, "Region Status Updated Interrupt Mask">,
      Field<"URAD", 24, 1, ReadOnly, "Undefined Register Access Detection Interrupt Mask">,
    ], "Interrupt Mask">,
    Register<"ISR", 0x1c, 32, [
      Field<"RHC", 0, 4, ReadOnly, "Region Hash Completed">,
      Field<"RDM", 4, 4, ReadOnly, "Region Digest Mismatch">,
      Field<"RBE", 8, 4, ReadOnly, "Region Bus Error">,
      Field<"RWC", 12, 4, ReadOnly, "Region Wrap Condition Detected">,
      Field<"REC", 16, 4, ReadOnly, "Region End bit Condition Detected">,
      Field<"RSU", 20, 4, ReadOnly, "Region Status Updated Detected">,
      Field<"URAD", 24, 1, ReadOnly, "Undefined Register Access Detection Status">,
    ], "Interrupt Status">,
    Register<"UASR", 0x20, 32, [
      Field<"URAT", 0, 3, ReadOnly, "Undefined Register Access Trace", [
        Enum<"UNSPEC_STRUCT_MEMBER", 0, "Unspecified structure member set to one detected when the descriptor is loaded">,
        Enum<"CFG_MODIFIED", 1, "CFG modified during active monitoring">,
        Enum<"DSCR_MODIFIED", 2, "DSCR modified during active monitoring">,
        Enum<"HASH_MODIFIED", 3, "HASH modified during active monitoring">,
        Enum<"READ_ACCESS", 4, "Write-only register read access">,
      ]>,
    ], "Undefined Access Status">,
    Register<"DSCR", 0x30, 32, [
      Field<"DASA", 6, 26, ReadWrite, "Descriptor Area Start Address">,
    ], "Region Descriptor Area Start Address">,
    Register<"HASH", 0x34, 32, [
      Field<"HASA", 7, 25, ReadWrite, "Hash Area Start Address">,
    ], "Region Hash Area Start Address">,
    RepeatingRegister<"UIHVAL", 8, 0x38, 32, [
      Field<"VAL", 0, 32, WriteOnly, "Initial Hash Value">,
    ], "User Initial Hash Value n">,
  ];
}

def ICM : PeripheralInstance<"ICM", 0x42002c00, ICMPeripheral>;

#endif // _PERIPHERALS_ATSAMX5X_ICM_TD
