#ifndef _PERIPHERALS_SRC_TD
#define _PERIPHERALS_SRC_TD

include "base.td"

def SRCPeripheral : PeripheralType<"SRC", "SRC"> {
  let accessWidth = 32;
  let registers = [
    Register<"SCR", 0x0, 32, [
      Field<"MASK_WDOG_RST", 7, 4, ReadWrite, "Mask wdog_rst_b source", [
        Enum<"mask_wdog_rst_5", 5, "wdog_rst_b is masked">,
        Enum<"mask_wdog_rst_10", 10, "wdog_rst_b is not masked (default)">,
      ]>,
      Field<"CORE0_RST", 13, 1, ReadWrite, "Software reset for core0 only", [
        Enum<"core0_rst_0", 0, "do not assert core0 reset">,
        Enum<"core0_rst_1", 1, "assert core0 reset">,
      ]>,
      Field<"CORE0_DBG_RST", 17, 1, ReadWrite, "Software reset for core0 debug only", [
        Enum<"core0_dbg_rst_0", 0, "do not assert core0 debug reset">,
        Enum<"core0_dbg_rst_1", 1, "assert core0 debug reset">,
      ]>,
      Field<"DBG_RST_MSK_PG", 25, 1, ReadWrite, "Do not assert debug resets after power gating event of core", [
        Enum<"dbg_rst_msk_pg_0", 0, "do not mask core debug resets (debug resets will be asserted after power gating event)">,
        Enum<"dbg_rst_msk_pg_1", 1, "mask core debug resets (debug resets won't be asserted after power gating event)">,
      ]>,
      Field<"MASK_WDOG3_RST", 28, 4, ReadWrite, "Mask wdog3_rst_b source", [
        Enum<"mask_wdog3_rst_5", 5, "wdog3_rst_b is masked">,
        Enum<"mask_wdog3_rst_10", 10, "wdog3_rst_b is not masked">,
      ]>,
    ], "SRC Control Register">,
    Register<"SBMR1", 0x4, 32, [
      Field<"BOOT_CFG1", 0, 8, Read, "Refer to fusemap.">,
      Field<"BOOT_CFG2", 8, 8, Read, "Refer to fusemap.">,
      Field<"BOOT_CFG3", 16, 8, Read, "Refer to fusemap.">,
      Field<"BOOT_CFG4", 24, 8, Read, "Refer to fusemap.">,
    ], "SRC Boot Mode Register 1">,
    Register<"SRSR", 0x8, 32, [
      Field<"IPP_RESET_B", 0, 1, ReadWriteOneToClear, "Indicates whether reset was the result of ipp_reset_b pin (Power-up sequence)", [
        Enum<"ipp_reset_b_0", 0, "Reset is not a result of ipp_reset_b pin.">,
        Enum<"ipp_reset_b_1", 1, "Reset is a result of ipp_reset_b pin.">,
      ]>,
      Field<"LOCKUP_SYSRESETREQ", 1, 1, ReadWriteOneToClear, "Indicates a reset has been caused by CPU lockup or software setting of SYSRESETREQ bit in Application Interrupt and Reset Control Register of the ARM core", [
        Enum<"lockup_sysresetreq_0", 0, "Reset is not a result of the mentioned case.">,
        Enum<"lockup_sysresetreq_1", 1, "Reset is a result of the mentioned case.">,
      ]>,
      Field<"CSU_RESET_B", 2, 1, ReadWriteOneToClear, "Indicates whether the reset was the result of the csu_reset_b input.", [
        Enum<"csu_reset_b_0", 0, "Reset is not a result of the csu_reset_b event.">,
        Enum<"csu_reset_b_1", 1, "Reset is a result of the csu_reset_b event.">,
      ]>,
      Field<"IPP_USER_RESET_B", 3, 1, ReadWriteOneToClear, "Indicates whether the reset was the result of the ipp_user_reset_b qualified reset.", [
        Enum<"ipp_user_reset_b_0", 0, "Reset is not a result of the ipp_user_reset_b qualified as COLD reset event.">,
        Enum<"ipp_user_reset_b_1", 1, "Reset is a result of the ipp_user_reset_b qualified as COLD reset event.">,
      ]>,
      Field<"WDOG_RST_B", 4, 1, ReadWriteOneToClear, "IC Watchdog Time-out reset", [
        Enum<"wdog_rst_b_0", 0, "Reset is not a result of the watchdog time-out event.">,
        Enum<"wdog_rst_b_1", 1, "Reset is a result of the watchdog time-out event.">,
      ]>,
      Field<"JTAG_RST_B", 5, 1, ReadWriteOneToClear, "HIGH - Z JTAG reset. Indicates whether the reset was the result of HIGH-Z reset from JTAG.", [
        Enum<"jtag_rst_b_0", 0, "Reset is not a result of HIGH-Z reset from JTAG.">,
        Enum<"jtag_rst_b_1", 1, "Reset is a result of HIGH-Z reset from JTAG.">,
      ]>,
      Field<"JTAG_SW_RST", 6, 1, ReadWriteOneToClear, "JTAG software reset. Indicates whether the reset was the result of software reset from JTAG.", [
        Enum<"jtag_sw_rst_0", 0, "Reset is not a result of software reset from JTAG.">,
        Enum<"jtag_sw_rst_1", 1, "Reset is a result of software reset from JTAG.">,
      ]>,
      Field<"WDOG3_RST_B", 7, 1, ReadWriteOneToClear, "IC Watchdog3 Time-out reset", [
        Enum<"wdog3_rst_b_0", 0, "Reset is not a result of the watchdog3 time-out event.">,
        Enum<"wdog3_rst_b_1", 1, "Reset is a result of the watchdog3 time-out event.">,
      ]>,
      Field<"TEMPSENSE_RST_B", 8, 1, ReadWrite, "Temper Sensor software reset", [
        Enum<"tempsense_rst_b_0", 0, "Reset is not a result of software reset from Temperature Sensor.">,
        Enum<"tempsense_rst_b_1", 1, "Reset is a result of software reset from Temperature Sensor.">,
      ]>,
    ], "SRC Reset Status Register">,
    Register<"SBMR2", 0x1c, 32, [
      Field<"SEC_CONFIG", 0, 2, Read, "SECONFIG[1] shows the state of the SECONFIG[1] fuse">,
      Field<"DIR_BT_DIS", 3, 1, Read, "DIR_BT_DIS shows the state of the DIR_BT_DIS fuse">,
      Field<"BT_FUSE_SEL", 4, 1, Read, "BT_FUSE_SEL (connected to gpio bt_fuse_sel) shows the state of the BT_FUSE_SEL fuse">,
      Field<"BMOD", 24, 2, Read, "BMOD[1:0] shows the latched state of the BOOT_MODE1 and BOOT_MODE0 signals on the rising edge of POR_B">,
    ], "SRC Boot Mode Register 2">,
    Register<"GPR1", 0x20, 32, [
      Field<"PERSISTENT_ENTRY0", 0, 32, ReadWrite, "Holds entry function for core0 for waking-up from low power mode">,
    ], "SRC General Purpose Register 1">,
    Register<"GPR2", 0x24, 32, [
      Field<"PERSISTENT_ARG0", 0, 32, ReadWrite, "Holds argument of entry function for core0 for waking-up from low power mode">,
    ], "SRC General Purpose Register 2">,
    Register<"GPR3", 0x28, 32, [
    ], "SRC General Purpose Register 3">,
    Register<"GPR4", 0x2c, 32, [
    ], "SRC General Purpose Register 4">,
    Register<"GPR5", 0x30, 32, [
    ], "SRC General Purpose Register 5">,
    Register<"GPR6", 0x34, 32, [
    ], "SRC General Purpose Register 6">,
    Register<"GPR7", 0x38, 32, [
    ], "SRC General Purpose Register 7">,
    Register<"GPR8", 0x3c, 32, [
    ], "SRC General Purpose Register 8">,
    Register<"GPR9", 0x40, 32, [
    ], "SRC General Purpose Register 9">,
    Register<"GPR10", 0x44, 32, [
    ], "SRC General Purpose Register 10">,
  ];
}

class SRCInstance<string Name, int Base> : PeripheralInstance<Name, Base, SRCPeripheral>;
def SRC : SRCInstance<"SRC", 0x400f8000>;

#endif // _PERIPHERALS_SRC_TD
