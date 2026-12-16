#ifndef _PERIPHERALS_OCOTP_TD
#define _PERIPHERALS_OCOTP_TD

include "base.td"

def OCOTPPeripheral : PeripheralType<"OCOTP", "OCOTP"> {
  let accessWidth = 32;
  let registers = [
    Register<"CTRL", 0x0, 32, [
      Field<"ADDR", 0, 6, ReadWrite, "ADDR">,
      Field<"RSVD0", 6, 2, Read, "RSVD0">,
      Field<"BUSY", 8, 1, Read, "BUSY">,
      Field<"ERROR", 9, 1, ReadWrite, "ERROR">,
      Field<"RELOAD_SHADOWS", 10, 1, ReadWrite, "RELOAD_SHADOWS">,
      Field<"CRC_TEST", 11, 1, ReadWrite, "CRC_TEST">,
      Field<"CRC_FAIL", 12, 1, ReadWrite, "CRC_FAIL">,
      Field<"RSVD1", 13, 3, Read, "RSVD1">,
      Field<"WR_UNLOCK", 16, 16, ReadWrite, "WR_UNLOCK", [
        Enum<"KEY", 15991, "Key needed to unlock HW_OCOTP_DATA register.">,
      ]>,
    ], "OTP Controller Control Register">,
    Register<"CTRL_SET", 0x4, 32, [
      Field<"ADDR", 0, 6, ReadWriteOneToSet, "ADDR">,
      Field<"RSVD0", 6, 2, Read, "RSVD0">,
      Field<"BUSY", 8, 1, Read, "BUSY">,
      Field<"ERROR", 9, 1, ReadWriteOneToSet, "ERROR">,
      Field<"RELOAD_SHADOWS", 10, 1, ReadWriteOneToSet, "RELOAD_SHADOWS">,
      Field<"CRC_TEST", 11, 1, ReadWriteOneToSet, "CRC_TEST">,
      Field<"CRC_FAIL", 12, 1, ReadWriteOneToSet, "CRC_FAIL">,
      Field<"RSVD1", 13, 3, Read, "RSVD1">,
      Field<"WR_UNLOCK", 16, 16, ReadWriteOneToSet, "WR_UNLOCK">,
    ], "OTP Controller Control Register">,
    Register<"CTRL_CLR", 0x8, 32, [
      Field<"ADDR", 0, 6, ReadWriteOneToClear, "ADDR">,
      Field<"RSVD0", 6, 2, Read, "RSVD0">,
      Field<"BUSY", 8, 1, Read, "BUSY">,
      Field<"ERROR", 9, 1, ReadWriteOneToClear, "ERROR">,
      Field<"RELOAD_SHADOWS", 10, 1, ReadWriteOneToClear, "RELOAD_SHADOWS">,
      Field<"CRC_TEST", 11, 1, ReadWriteOneToClear, "CRC_TEST">,
      Field<"CRC_FAIL", 12, 1, ReadWriteOneToClear, "CRC_FAIL">,
      Field<"RSVD1", 13, 3, Read, "RSVD1">,
      Field<"WR_UNLOCK", 16, 16, ReadWriteOneToClear, "WR_UNLOCK">,
    ], "OTP Controller Control Register">,
    Register<"CTRL_TOG", 0xc, 32, [
      Field<"ADDR", 0, 6, ReadWriteOneToToggle, "ADDR">,
      Field<"RSVD0", 6, 2, Read, "RSVD0">,
      Field<"BUSY", 8, 1, Read, "BUSY">,
      Field<"ERROR", 9, 1, ReadWriteOneToToggle, "ERROR">,
      Field<"RELOAD_SHADOWS", 10, 1, ReadWriteOneToToggle, "RELOAD_SHADOWS">,
      Field<"CRC_TEST", 11, 1, ReadWriteOneToToggle, "CRC_TEST">,
      Field<"CRC_FAIL", 12, 1, ReadWriteOneToToggle, "CRC_FAIL">,
      Field<"RSVD1", 13, 3, Read, "RSVD1">,
      Field<"WR_UNLOCK", 16, 16, ReadWriteOneToToggle, "WR_UNLOCK">,
    ], "OTP Controller Control Register">,
    Register<"TIMING", 0x10, 32, [
      Field<"STROBE_PROG", 0, 12, ReadWrite, "STROBE_PROG">,
      Field<"RELAX", 12, 4, ReadWrite, "RELAX">,
      Field<"STROBE_READ", 16, 6, ReadWrite, "STROBE_READ">,
      Field<"WAIT", 22, 6, ReadWrite, "WAIT">,
      Field<"RSRVD0", 28, 4, Read, "RSRVD0">,
    ], "OTP Controller Timing Register">,
    Register<"DATA", 0x20, 32, [
      Field<"DATA", 0, 32, ReadWrite, "DATA">,
    ], "OTP Controller Write Data Register">,
    Register<"READ_CTRL", 0x30, 32, [
      Field<"READ_FUSE", 0, 1, ReadWrite, "READ_FUSE">,
      Field<"RSVD0", 1, 31, Read, "RSVD0">,
    ], "OTP Controller Write Data Register">,
    Register<"READ_FUSE_DATA", 0x40, 32, [
      Field<"DATA", 0, 32, ReadWrite, "DATA">,
    ], "OTP Controller Read Data Register">,
    Register<"SW_STICKY", 0x50, 32, [
      Field<"BLOCK_DTCP_KEY", 0, 1, ReadWrite, "BLOCK_DTCP_KEY">,
      Field<"SRK_REVOKE_LOCK", 1, 1, ReadWrite, "SRK_REVOKE_LOCK">,
      Field<"FIELD_RETURN_LOCK", 2, 1, ReadWrite, "FIELD_RETURN_LOCK">,
      Field<"BLOCK_ROM_PART", 3, 1, ReadWrite, "BLOCK_ROM_PART">,
      Field<"JTAG_BLOCK_RELEASE", 4, 1, ReadWrite, "JTAG_BLOCK_RELEASE">,
      Field<"RSVD0", 5, 27, Read, "RSVD0">,
    ], "Sticky bit Register">,
    Register<"SCS", 0x60, 32, [
      Field<"HAB_JDE", 0, 1, ReadWrite, "HAB_JDE">,
      Field<"SPARE", 1, 30, ReadWrite, "SPARE">,
      Field<"LOCK", 31, 1, ReadWrite, "LOCK">,
    ], "Software Controllable Signals Register">,
    Register<"SCS_SET", 0x64, 32, [
      Field<"HAB_JDE", 0, 1, ReadWriteOneToSet, "HAB_JDE">,
      Field<"SPARE", 1, 30, ReadWriteOneToSet, "SPARE">,
      Field<"LOCK", 31, 1, ReadWriteOneToSet, "LOCK">,
    ], "Software Controllable Signals Register">,
    Register<"SCS_CLR", 0x68, 32, [
      Field<"HAB_JDE", 0, 1, ReadWriteOneToClear, "HAB_JDE">,
      Field<"SPARE", 1, 30, ReadWriteOneToClear, "SPARE">,
      Field<"LOCK", 31, 1, ReadWriteOneToClear, "LOCK">,
    ], "Software Controllable Signals Register">,
    Register<"SCS_TOG", 0x6c, 32, [
      Field<"HAB_JDE", 0, 1, ReadWriteOneToToggle, "HAB_JDE">,
      Field<"SPARE", 1, 30, ReadWriteOneToToggle, "SPARE">,
      Field<"LOCK", 31, 1, ReadWriteOneToToggle, "LOCK">,
    ], "Software Controllable Signals Register">,
    Register<"CRC_ADDR", 0x70, 32, [
      Field<"DATA_START_ADDR", 0, 8, ReadWrite, "DATA_START_ADDR">,
      Field<"DATA_END_ADDR", 8, 8, ReadWrite, "DATA_END_ADDR">,
      Field<"CRC_ADDR", 16, 8, ReadWrite, "CRC_ADDR">,
      Field<"OTPMK_CRC", 24, 1, ReadWrite, "OTPMK_CRC">,
      Field<"RSVD0", 25, 7, Read, "RSVD0">,
    ], "OTP Controller CRC test address">,
    Register<"CRC_VALUE", 0x80, 32, [
      Field<"DATA", 0, 32, ReadWrite, "DATA">,
    ], "OTP Controller CRC Value Register">,
    Register<"VERSION", 0x90, 32, [
      Field<"STEP", 0, 16, Read, "STEP">,
      Field<"MINOR", 16, 8, Read, "MINOR">,
      Field<"MAJOR", 24, 8, Read, "MAJOR">,
    ], "OTP Controller Version Register">,
    Register<"TIMING2", 0x100, 32, [
      Field<"RELAX_PROG", 0, 12, ReadWrite, "RELAX_PROG">,
      Field<"RSRVD0", 12, 4, Read, "RSRVD0">,
      Field<"RELAX_READ", 16, 6, ReadWrite, "RELAX_READ">,
      Field<"RSRVD1", 22, 10, Read, "RSRVD0">,
    ], "OTP Controller Timing Register">,
    Register<"LOCK", 0x400, 32, [
      Field<"TESTER", 0, 2, Read, "TESTER">,
      Field<"BOOT_CFG", 2, 2, Read, "BOOT_CFG">,
      Field<"MEM_TRIM", 4, 2, Read, "MEM_TRIM">,
      Field<"SJC_RESP", 6, 1, Read, "SJC_RESP">,
      Field<"GP4_RLOCK", 7, 1, Read, "GP4_RLOCK">,
      Field<"MAC_ADDR", 8, 2, Read, "MAC_ADDR">,
      Field<"GP1", 10, 2, Read, "GP1">,
      Field<"GP2", 12, 2, Read, "GP2">,
      Field<"ROM_PATCH", 15, 1, Read, "ROM_PATCH">,
      Field<"SW_GP1", 16, 1, Read, "SW_GP1">,
      Field<"OTPMK", 17, 1, Read, "OTPMK">,
      Field<"ANALOG", 18, 2, Read, "ANALOG">,
      Field<"OTPMK_CRC", 20, 1, Read, "OTPMK_CRC">,
      Field<"SW_GP2_LOCK", 21, 1, Read, "SW_GP2_LOCK">,
      Field<"MISC_CONF", 22, 1, Read, "MISC_CONF">,
      Field<"SW_GP2_RLOCK", 23, 1, Read, "SW_GP2_RLOCK">,
      Field<"GP4", 24, 2, Read, "GP4">,
      Field<"GP3", 26, 2, Read, "GP3">,
      Field<"FIELD_RETURN", 28, 4, ReadWrite, "FIELD_RETURN">,
    ], "Value of OTP Bank0 Word0 (Lock controls)">,
    Register<"CFG0", 0x410, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank0 Word1 (Configuration and Manufacturing Info.)">,
    Register<"CFG1", 0x420, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank0 Word2 (Configuration and Manufacturing Info.)">,
    Register<"CFG2", 0x430, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank0 Word3 (Configuration and Manufacturing Info.)">,
    Register<"CFG3", 0x440, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank0 Word4 (Configuration and Manufacturing Info.)">,
    Register<"CFG4", 0x450, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank0 Word5 (Configuration and Manufacturing Info.)">,
    Register<"CFG5", 0x460, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank0 Word6 (Configuration and Manufacturing Info.)">,
    Register<"CFG6", 0x470, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank0 Word7 (Configuration and Manufacturing Info.)">,
    Register<"MEM0", 0x480, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank1 Word0 (Memory Related Info.)">,
    Register<"MEM1", 0x490, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank1 Word1 (Memory Related Info.)">,
    Register<"MEM2", 0x4a0, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank1 Word2 (Memory Related Info.)">,
    Register<"MEM3", 0x4b0, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank1 Word3 (Memory Related Info.)">,
    Register<"MEM4", 0x4c0, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank1 Word4 (Memory Related Info.)">,
    Register<"ANA0", 0x4d0, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank1 Word5 (Memory Related Info.)">,
    Register<"ANA1", 0x4e0, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank1 Word6 (General Purpose Customer Defined Info.)">,
    Register<"ANA2", 0x4f0, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank1 Word7 (General Purpose Customer Defined Info.)">,
    Register<"OTPMK0", 0x500, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank2 Word0 (OTPMK Key)">,
    Register<"OTPMK1", 0x510, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank2 Word1 (OTPMK Key)">,
    Register<"OTPMK2", 0x520, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank2 Word2 (OTPMK Key)">,
    Register<"OTPMK3", 0x530, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank2 Word3 (OTPMK Key)">,
    Register<"OTPMK4", 0x540, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank2 Word4 (OTPMK Key)">,
    Register<"OTPMK5", 0x550, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank2 Word5 (OTPMK Key)">,
    Register<"OTPMK6", 0x560, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank2 Word6 (OTPMK Key)">,
    Register<"OTPMK7", 0x570, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank2 Word7 (OTPMK Key)">,
    Register<"SRK0", 0x580, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Shadow Register for OTP Bank3 Word0 (SRK Hash)">,
    Register<"SRK1", 0x590, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Shadow Register for OTP Bank3 Word1 (SRK Hash)">,
    Register<"SRK2", 0x5a0, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Shadow Register for OTP Bank3 Word2 (SRK Hash)">,
    Register<"SRK3", 0x5b0, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Shadow Register for OTP Bank3 Word3 (SRK Hash)">,
    Register<"SRK4", 0x5c0, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Shadow Register for OTP Bank3 Word4 (SRK Hash)">,
    Register<"SRK5", 0x5d0, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Shadow Register for OTP Bank3 Word5 (SRK Hash)">,
    Register<"SRK6", 0x5e0, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Shadow Register for OTP Bank3 Word6 (SRK Hash)">,
    Register<"SRK7", 0x5f0, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Shadow Register for OTP Bank3 Word7 (SRK Hash)">,
    Register<"SJC_RESP0", 0x600, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank4 Word0 (Secure JTAG Response Field)">,
    Register<"SJC_RESP1", 0x610, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank4 Word1 (Secure JTAG Response Field)">,
    Register<"MAC0", 0x620, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank4 Word2 (MAC Address)">,
    Register<"MAC1", 0x630, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank4 Word3 (MAC Address)">,
    Register<"MAC2", 0x640, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank4 Word4 (MAC2 Address)">,
    Register<"OTPMK_CRC32", 0x650, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank4 Word5 (CRC Key)">,
    Register<"GP1", 0x660, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank4 Word6 (General Purpose Customer Defined Info)">,
    Register<"GP2", 0x670, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank4 Word7 (General Purpose Customer Defined Info)">,
    Register<"SW_GP1", 0x680, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank5 Word0 (SW GP1)">,
    Register<"SW_GP20", 0x690, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank5 Word1 (SW GP2)">,
    Register<"SW_GP21", 0x6a0, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank5 Word2 (SW GP2)">,
    Register<"SW_GP22", 0x6b0, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank5 Word3 (SW GP2)">,
    Register<"SW_GP23", 0x6c0, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank5 Word4 (SW GP2)">,
    Register<"MISC_CONF0", 0x6d0, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank5 Word5 (Misc Conf)">,
    Register<"MISC_CONF1", 0x6e0, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank5 Word6 (Misc Conf)">,
    Register<"SRK_REVOKE", 0x6f0, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank5 Word7 (SRK Revoke)">,
    Register<"ROM_PATCH0", 0x800, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank6 Word0 (ROM Patch)">,
    Register<"ROM_PATCH1", 0x810, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank6 Word1 (ROM Patch)">,
    Register<"ROM_PATCH2", 0x820, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank6 Word2 (ROM Patch)">,
    Register<"ROM_PATCH3", 0x830, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank6 Word3 (ROM Patch)">,
    Register<"ROM_PATCH4", 0x840, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank6 Word4 (ROM Patch)">,
    Register<"ROM_PATCH5", 0x850, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank6 Word5 (ROM Patch)">,
    Register<"ROM_PATCH6", 0x860, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank6 Word6 (ROM Patch)">,
    Register<"ROM_PATCH7", 0x870, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank6 Word7 (ROM Patch)">,
    Register<"GP30", 0x880, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank7 Word0 (GP3)">,
    Register<"GP31", 0x890, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank7 Word1 (GP3)">,
    Register<"GP32", 0x8a0, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank7 Word2 (GP3)">,
    Register<"GP33", 0x8b0, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank7 Word3 (GP3)">,
    Register<"GP40", 0x8c0, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank7 Word4 (GP4)">,
    Register<"GP41", 0x8d0, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank7 Word5 (GP4)">,
    Register<"GP42", 0x8e0, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank7 Word6 (GP4)">,
    Register<"GP43", 0x8f0, 32, [
      Field<"BITS", 0, 32, ReadWrite, "BITS">,
    ], "Value of OTP Bank7 Word7 (GP4)">,
  ];
}

class OCOTPInstance<string Name, int Base> : PeripheralInstance<Name, Base, OCOTPPeripheral>;
def OCOTP : OCOTPInstance<"OCOTP", 0x401f4000>;

#endif // _PERIPHERALS_OCOTP_TD
