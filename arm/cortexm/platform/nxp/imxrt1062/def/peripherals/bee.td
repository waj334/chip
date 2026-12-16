#ifndef _PERIPHERALS_BEE_TD
#define _PERIPHERALS_BEE_TD

include "base.td"

def BEEPeripheral : PeripheralType<"BEE", "Bus Encryption Engine"> {
  let accessWidth = 32;
  let registers = [
    Register<"CTRL", 0x0, 32, [
      Field<"BEE_ENABLE", 0, 1, ReadWrite, "BEE enable bit", [
        Enum<"BEE_ENABLE_0", 0, "Disable BEE">,
        Enum<"BEE_ENABLE_1", 1, "Enable BEE">,
      ]>,
      Field<"CTRL_CLK_EN", 1, 1, ReadWrite, "Clock enable input, low inactive">,
      Field<"CTRL_SFTRST_N", 2, 1, ReadWrite, "Soft reset input, low active">,
      Field<"KEY_VALID", 4, 1, ReadWrite, "AES-128 key is ready">,
      Field<"KEY_REGION_SEL", 5, 1, ReadWrite, "AES key region select", [
        Enum<"KEY_REGION_SEL_0", 0, "Load AES key for region0">,
        Enum<"KEY_REGION_SEL_1", 1, "Load AES key for region1">,
      ]>,
      Field<"AC_PROT_EN", 6, 1, ReadWrite, "Enable access permission control When AC_PROT_EN is asserted, all encrypted regions are limited to be ARM core access only">,
      Field<"LITTLE_ENDIAN", 7, 1, ReadWrite, "Endian swap control for the 16 bytes input and output data of AES core.", [
        Enum<"LITTLE_ENDIAN_0", 0, "The input and output data of the AES core is swapped as below: {B15,B14,B13,B12,B11,B10,B9,B8, B7,B6,B5,B4,B3,B2,B1,B0} swap to {B0,B1,B2,B3,B4,B5,B6,B7, B8,B9,B10,B11,B12,B13,B14,B15}, where B0~B15 refers to Byte0 to Byte15.">,
        Enum<"LITTLE_ENDIAN_1", 1, "The input and output data of AES core is not swapped.">,
      ]>,
      Field<"SECURITY_LEVEL_R0", 8, 2, ReadWrite, "Security level of the allowed access for memory region0">,
      Field<"CTRL_AES_MODE_R0", 10, 1, ReadWrite, "AES mode of region0", [
        Enum<"CTRL_AES_MODE_R0_0", 0, "ECB">,
        Enum<"CTRL_AES_MODE_R0_1", 1, "CTR">,
      ]>,
      Field<"SECURITY_LEVEL_R1", 12, 2, ReadWrite, "Security level of the allowed access for memory region1">,
      Field<"CTRL_AES_MODE_R1", 14, 1, ReadWrite, "AES mode of region1", [
        Enum<"CTRL_AES_MODE_R1_0", 0, "ECB">,
        Enum<"CTRL_AES_MODE_R1_1", 1, "CTR">,
      ]>,
      Field<"BEE_ENABLE_LOCK", 16, 1, ReadWrite, "Lock bit for bee_enable">,
      Field<"CTRL_CLK_EN_LOCK", 17, 1, ReadWrite, "Lock bit for ctrl_clk_en">,
      Field<"CTRL_SFTRST_N_LOCK", 18, 1, ReadWrite, "Lock bit for ctrl_sftrst">,
      Field<"REGION1_ADDR_LOCK", 19, 1, ReadWrite, "Lock bit for region1 address boundary">,
      Field<"KEY_VALID_LOCK", 20, 1, ReadWrite, "Lock bit for key_valid">,
      Field<"KEY_REGION_SEL_LOCK", 21, 1, ReadWrite, "Lock bit for key_region_sel">,
      Field<"AC_PROT_EN_LOCK", 22, 1, ReadWrite, "Lock bit for ac_prot">,
      Field<"LITTLE_ENDIAN_LOCK", 23, 1, ReadWrite, "Lock bit for little_endian">,
      Field<"SECURITY_LEVEL_R0_LOCK", 24, 2, ReadWrite, "Lock bits for security_level_r0">,
      Field<"CTRL_AES_MODE_R0_LOCK", 26, 1, ReadWrite, "Lock bit for region0 ctrl_aes_mode">,
      Field<"REGION0_KEY_LOCK", 27, 1, ReadWrite, "Lock bit for region0 AES key">,
      Field<"SECURITY_LEVEL_R1_LOCK", 28, 2, ReadWrite, "Lock bits for security_level_r1">,
      Field<"CTRL_AES_MODE_R1_LOCK", 30, 1, ReadWrite, "Lock bit for region1 ctrl_aes_mode">,
      Field<"REGION1_KEY_LOCK", 31, 1, ReadWrite, "Lock bit for region1 AES key">,
    ], "BEE Control Register">,
    Register<"ADDR_OFFSET0", 0x4, 32, [
      Field<"ADDR_OFFSET0", 0, 16, ReadWrite, "Signed offset for BEE region 0">,
      Field<"ADDR_OFFSET0_LOCK", 16, 16, ReadWrite, "Lock bits for addr_offset0">,
    ], "no description available">,
    Register<"ADDR_OFFSET1", 0x8, 32, [
      Field<"ADDR_OFFSET1", 0, 16, ReadWrite, "Signed offset for BEE region 1">,
      Field<"ADDR_OFFSET1_LOCK", 16, 16, ReadWrite, "Lock bits for addr_offset1">,
    ], "no description available">,
    Register<"AES_KEY0_W0", 0xc, 32, [
      Field<"KEY0", 0, 32, ReadWrite, "AES 128 key from software">,
    ], "no description available">,
    Register<"AES_KEY0_W1", 0x10, 32, [
      Field<"KEY1", 0, 32, ReadWrite, "AES 128 key from software">,
    ], "no description available">,
    Register<"AES_KEY0_W2", 0x14, 32, [
      Field<"KEY2", 0, 32, ReadWrite, "AES 128 key from software">,
    ], "no description available">,
    Register<"AES_KEY0_W3", 0x18, 32, [
      Field<"KEY3", 0, 32, ReadWrite, "AES 128 key from software">,
    ], "no description available">,
    Register<"STATUS", 0x1c, 32, [
      Field<"IRQ_VEC", 0, 8, ReadWriteOneToClear, "bit 7: Protected region-3 access violation bit 6: Protected region-2 access violation bit 5: Protected region-1 access violation bit 4: Protected region-0 access violation bit 3: Region-1 read channel security violation bit 2: Read channel illegal access detected bit 1: Region-0 read channel security violation bit 0: Disable abort">,
      Field<"BEE_IDLE", 8, 1, Read, "1'b1: BEE is idle; 1'b0: BEE is active">,
    ], "no description available">,
    Register<"CTR_NONCE0_W0", 0x20, 32, [
      Field<"NONCE00", 0, 32, Write, "Nonce0 from software for CTR, for region0. Nonce0={Nonce03,Nonce02,Nonce01,Nonce00}">,
    ], "no description available">,
    Register<"CTR_NONCE0_W1", 0x24, 32, [
      Field<"NONCE01", 0, 32, Write, "Nonce0 from software for CTR, for region0. Nonce0={Nonce03,Nonce02,Nonce01,Nonce00}">,
    ], "no description available">,
    Register<"CTR_NONCE0_W2", 0x28, 32, [
      Field<"NONCE02", 0, 32, Write, "Nonce0 from software for CTR, for region0. Nonce0={Nonce03,Nonce02,Nonce01,Nonce00}">,
    ], "no description available">,
    Register<"CTR_NONCE0_W3", 0x2c, 32, [
      Field<"NONCE03", 0, 32, Write, "Nonce0 from software for CTR, for region0. Nonce0={Nonce03,Nonce02,Nonce01,Nonce00}">,
    ], "no description available">,
    Register<"CTR_NONCE1_W0", 0x30, 32, [
      Field<"NONCE10", 0, 32, Write, "Nonce1 from software for CTR, for region1. Nonce1={Nonce13,Nonce12,Nonce11,Nonce10}">,
    ], "no description available">,
    Register<"CTR_NONCE1_W1", 0x34, 32, [
      Field<"NONCE11", 0, 32, Write, "Nonce1 from software for CTR, for region1. Nonce1={Nonce13,Nonce12,Nonce11,Nonce10}">,
    ], "no description available">,
    Register<"CTR_NONCE1_W2", 0x38, 32, [
      Field<"NONCE12", 0, 32, Write, "Nonce1 from software for CTR, for region1. Nonce1={Nonce13,Nonce12,Nonce11,Nonce10}">,
    ], "no description available">,
    Register<"CTR_NONCE1_W3", 0x3c, 32, [
      Field<"NONCE13", 0, 32, Write, "Nonce1 from software for CTR, for region1. Nonce1={Nonce13,Nonce12,Nonce11,Nonce10}">,
    ], "no description available">,
    Register<"REGION1_TOP", 0x40, 32, [
      Field<"REGION1_TOP", 0, 32, ReadWrite, "Address upper limit of region1">,
    ], "no description available">,
    Register<"REGION1_BOT", 0x44, 32, [
      Field<"REGION1_BOT", 0, 32, ReadWrite, "Address lower limit of region1">,
    ], "no description available">,
  ];
}

class BEEInstance<string Name, int Base> : PeripheralInstance<Name, Base, BEEPeripheral>;
def BEE : BEEInstance<"BEE", 0x403ec000>;

#endif // _PERIPHERALS_BEE_TD
