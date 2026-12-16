#ifndef _PERIPHERALS_AOI1_TD
#define _PERIPHERALS_AOI1_TD

include "base.td"

def AOI1Peripheral : PeripheralType<"AOI1", "AND/OR/INVERT module"> {
  let accessWidth = 32;
  let registers = [
    Register<"BFCRT010", 0x0, 16, [
      Field<"PT1_DC", 0, 2, ReadWrite, "Product term 1, D input configuration", [
        Enum<"PT1_DC_0", 0, "Force the D input in this product term to a logical zero">,
        Enum<"PT1_DC_1", 1, "Pass the D input in this product term">,
        Enum<"PT1_DC_2", 2, "Complement the D input in this product term">,
        Enum<"PT1_DC_3", 3, "Force the D input in this product term to a logical one">,
      ]>,
      Field<"PT1_CC", 2, 2, ReadWrite, "Product term 1, C input configuration", [
        Enum<"PT1_CC_0", 0, "Force the C input in this product term to a logical zero">,
        Enum<"PT1_CC_1", 1, "Pass the C input in this product term">,
        Enum<"PT1_CC_2", 2, "Complement the C input in this product term">,
        Enum<"PT1_CC_3", 3, "Force the C input in this product term to a logical one">,
      ]>,
      Field<"PT1_BC", 4, 2, ReadWrite, "Product term 1, B input configuration", [
        Enum<"PT1_BC_0", 0, "Force the B input in this product term to a logical zero">,
        Enum<"PT1_BC_1", 1, "Pass the B input in this product term">,
        Enum<"PT1_BC_2", 2, "Complement the B input in this product term">,
        Enum<"PT1_BC_3", 3, "Force the B input in this product term to a logical one">,
      ]>,
      Field<"PT1_AC", 6, 2, ReadWrite, "Product term 1, A input configuration", [
        Enum<"PT1_AC_0", 0, "Force the A input in this product term to a logical zero">,
        Enum<"PT1_AC_1", 1, "Pass the A input in this product term">,
        Enum<"PT1_AC_2", 2, "Complement the A input in this product term">,
        Enum<"PT1_AC_3", 3, "Force the A input in this product term to a logical one">,
      ]>,
      Field<"PT0_DC", 8, 2, ReadWrite, "Product term 0, D input configuration", [
        Enum<"PT0_DC_0", 0, "Force the D input in this product term to a logical zero">,
        Enum<"PT0_DC_1", 1, "Pass the D input in this product term">,
        Enum<"PT0_DC_2", 2, "Complement the D input in this product term">,
        Enum<"PT0_DC_3", 3, "Force the D input in this product term to a logical one">,
      ]>,
      Field<"PT0_CC", 10, 2, ReadWrite, "Product term 0, C input configuration", [
        Enum<"PT0_CC_0", 0, "Force the C input in this product term to a logical zero">,
        Enum<"PT0_CC_1", 1, "Pass the C input in this product term">,
        Enum<"PT0_CC_2", 2, "Complement the C input in this product term">,
        Enum<"PT0_CC_3", 3, "Force the C input in this product term to a logical one">,
      ]>,
      Field<"PT0_BC", 12, 2, ReadWrite, "Product term 0, B input configuration", [
        Enum<"PT0_BC_0", 0, "Force the B input in this product term to a logical zero">,
        Enum<"PT0_BC_1", 1, "Pass the B input in this product term">,
        Enum<"PT0_BC_2", 2, "Complement the B input in this product term">,
        Enum<"PT0_BC_3", 3, "Force the B input in this product term to a logical one">,
      ]>,
      Field<"PT0_AC", 14, 2, ReadWrite, "Product term 0, A input configuration", [
        Enum<"PT0_AC_0", 0, "Force the A input in this product term to a logical zero">,
        Enum<"PT0_AC_1", 1, "Pass the A input in this product term">,
        Enum<"PT0_AC_2", 2, "Complement the A input in this product term">,
        Enum<"PT0_AC_3", 3, "Force the A input in this product term to a logical one">,
      ]>,
    ], "Boolean Function Term 0 and 1 Configuration Register for EVENTn">,
    Register<"BFCRT230", 0x2, 16, [
      Field<"PT3_DC", 0, 2, ReadWrite, "Product term 3, D input configuration", [
        Enum<"PT3_DC_0", 0, "Force the D input in this product term to a logical zero">,
        Enum<"PT3_DC_1", 1, "Pass the D input in this product term">,
        Enum<"PT3_DC_2", 2, "Complement the D input in this product term">,
        Enum<"PT3_DC_3", 3, "Force the D input in this product term to a logical one">,
      ]>,
      Field<"PT3_CC", 2, 2, ReadWrite, "Product term 3, C input configuration", [
        Enum<"PT3_CC_0", 0, "Force the C input in this product term to a logical zero">,
        Enum<"PT3_CC_1", 1, "Pass the C input in this product term">,
        Enum<"PT3_CC_2", 2, "Complement the C input in this product term">,
        Enum<"PT3_CC_3", 3, "Force the C input in this product term to a logical one">,
      ]>,
      Field<"PT3_BC", 4, 2, ReadWrite, "Product term 3, B input configuration", [
        Enum<"PT3_BC_0", 0, "Force the B input in this product term to a logical zero">,
        Enum<"PT3_BC_1", 1, "Pass the B input in this product term">,
        Enum<"PT3_BC_2", 2, "Complement the B input in this product term">,
        Enum<"PT3_BC_3", 3, "Force the B input in this product term to a logical one">,
      ]>,
      Field<"PT3_AC", 6, 2, ReadWrite, "Product term 3, A input configuration", [
        Enum<"PT3_AC_0", 0, "Force the A input in this product term to a logical zero">,
        Enum<"PT3_AC_1", 1, "Pass the A input in this product term">,
        Enum<"PT3_AC_2", 2, "Complement the A input in this product term">,
        Enum<"PT3_AC_3", 3, "Force the A input in this product term to a logical one">,
      ]>,
      Field<"PT2_DC", 8, 2, ReadWrite, "Product term 2, D input configuration", [
        Enum<"PT2_DC_0", 0, "Force the D input in this product term to a logical zero">,
        Enum<"PT2_DC_1", 1, "Pass the D input in this product term">,
        Enum<"PT2_DC_2", 2, "Complement the D input in this product term">,
        Enum<"PT2_DC_3", 3, "Force the D input in this product term to a logical one">,
      ]>,
      Field<"PT2_CC", 10, 2, ReadWrite, "Product term 2, C input configuration", [
        Enum<"PT2_CC_0", 0, "Force the C input in this product term to a logical zero">,
        Enum<"PT2_CC_1", 1, "Pass the C input in this product term">,
        Enum<"PT2_CC_2", 2, "Complement the C input in this product term">,
        Enum<"PT2_CC_3", 3, "Force the C input in this product term to a logical one">,
      ]>,
      Field<"PT2_BC", 12, 2, ReadWrite, "Product term 2, B input configuration", [
        Enum<"PT2_BC_0", 0, "Force the B input in this product term to a logical zero">,
        Enum<"PT2_BC_1", 1, "Pass the B input in this product term">,
        Enum<"PT2_BC_2", 2, "Complement the B input in this product term">,
        Enum<"PT2_BC_3", 3, "Force the B input in this product term to a logical one">,
      ]>,
      Field<"PT2_AC", 14, 2, ReadWrite, "Product term 2, A input configuration", [
        Enum<"PT2_AC_0", 0, "Force the A input in this product term to a logical zero">,
        Enum<"PT2_AC_1", 1, "Pass the A input in this product term">,
        Enum<"PT2_AC_2", 2, "Complement the A input in this product term">,
        Enum<"PT2_AC_3", 3, "Force the A input in this product term to a logical one">,
      ]>,
    ], "Boolean Function Term 2 and 3 Configuration Register for EVENTn">,
    Register<"BFCRT011", 0x4, 16, [
      Field<"PT1_DC", 0, 2, ReadWrite, "Product term 1, D input configuration", [
        Enum<"PT1_DC_0", 0, "Force the D input in this product term to a logical zero">,
        Enum<"PT1_DC_1", 1, "Pass the D input in this product term">,
        Enum<"PT1_DC_2", 2, "Complement the D input in this product term">,
        Enum<"PT1_DC_3", 3, "Force the D input in this product term to a logical one">,
      ]>,
      Field<"PT1_CC", 2, 2, ReadWrite, "Product term 1, C input configuration", [
        Enum<"PT1_CC_0", 0, "Force the C input in this product term to a logical zero">,
        Enum<"PT1_CC_1", 1, "Pass the C input in this product term">,
        Enum<"PT1_CC_2", 2, "Complement the C input in this product term">,
        Enum<"PT1_CC_3", 3, "Force the C input in this product term to a logical one">,
      ]>,
      Field<"PT1_BC", 4, 2, ReadWrite, "Product term 1, B input configuration", [
        Enum<"PT1_BC_0", 0, "Force the B input in this product term to a logical zero">,
        Enum<"PT1_BC_1", 1, "Pass the B input in this product term">,
        Enum<"PT1_BC_2", 2, "Complement the B input in this product term">,
        Enum<"PT1_BC_3", 3, "Force the B input in this product term to a logical one">,
      ]>,
      Field<"PT1_AC", 6, 2, ReadWrite, "Product term 1, A input configuration", [
        Enum<"PT1_AC_0", 0, "Force the A input in this product term to a logical zero">,
        Enum<"PT1_AC_1", 1, "Pass the A input in this product term">,
        Enum<"PT1_AC_2", 2, "Complement the A input in this product term">,
        Enum<"PT1_AC_3", 3, "Force the A input in this product term to a logical one">,
      ]>,
      Field<"PT0_DC", 8, 2, ReadWrite, "Product term 0, D input configuration", [
        Enum<"PT0_DC_0", 0, "Force the D input in this product term to a logical zero">,
        Enum<"PT0_DC_1", 1, "Pass the D input in this product term">,
        Enum<"PT0_DC_2", 2, "Complement the D input in this product term">,
        Enum<"PT0_DC_3", 3, "Force the D input in this product term to a logical one">,
      ]>,
      Field<"PT0_CC", 10, 2, ReadWrite, "Product term 0, C input configuration", [
        Enum<"PT0_CC_0", 0, "Force the C input in this product term to a logical zero">,
        Enum<"PT0_CC_1", 1, "Pass the C input in this product term">,
        Enum<"PT0_CC_2", 2, "Complement the C input in this product term">,
        Enum<"PT0_CC_3", 3, "Force the C input in this product term to a logical one">,
      ]>,
      Field<"PT0_BC", 12, 2, ReadWrite, "Product term 0, B input configuration", [
        Enum<"PT0_BC_0", 0, "Force the B input in this product term to a logical zero">,
        Enum<"PT0_BC_1", 1, "Pass the B input in this product term">,
        Enum<"PT0_BC_2", 2, "Complement the B input in this product term">,
        Enum<"PT0_BC_3", 3, "Force the B input in this product term to a logical one">,
      ]>,
      Field<"PT0_AC", 14, 2, ReadWrite, "Product term 0, A input configuration", [
        Enum<"PT0_AC_0", 0, "Force the A input in this product term to a logical zero">,
        Enum<"PT0_AC_1", 1, "Pass the A input in this product term">,
        Enum<"PT0_AC_2", 2, "Complement the A input in this product term">,
        Enum<"PT0_AC_3", 3, "Force the A input in this product term to a logical one">,
      ]>,
    ], "Boolean Function Term 0 and 1 Configuration Register for EVENTn">,
    Register<"BFCRT231", 0x6, 16, [
      Field<"PT3_DC", 0, 2, ReadWrite, "Product term 3, D input configuration", [
        Enum<"PT3_DC_0", 0, "Force the D input in this product term to a logical zero">,
        Enum<"PT3_DC_1", 1, "Pass the D input in this product term">,
        Enum<"PT3_DC_2", 2, "Complement the D input in this product term">,
        Enum<"PT3_DC_3", 3, "Force the D input in this product term to a logical one">,
      ]>,
      Field<"PT3_CC", 2, 2, ReadWrite, "Product term 3, C input configuration", [
        Enum<"PT3_CC_0", 0, "Force the C input in this product term to a logical zero">,
        Enum<"PT3_CC_1", 1, "Pass the C input in this product term">,
        Enum<"PT3_CC_2", 2, "Complement the C input in this product term">,
        Enum<"PT3_CC_3", 3, "Force the C input in this product term to a logical one">,
      ]>,
      Field<"PT3_BC", 4, 2, ReadWrite, "Product term 3, B input configuration", [
        Enum<"PT3_BC_0", 0, "Force the B input in this product term to a logical zero">,
        Enum<"PT3_BC_1", 1, "Pass the B input in this product term">,
        Enum<"PT3_BC_2", 2, "Complement the B input in this product term">,
        Enum<"PT3_BC_3", 3, "Force the B input in this product term to a logical one">,
      ]>,
      Field<"PT3_AC", 6, 2, ReadWrite, "Product term 3, A input configuration", [
        Enum<"PT3_AC_0", 0, "Force the A input in this product term to a logical zero">,
        Enum<"PT3_AC_1", 1, "Pass the A input in this product term">,
        Enum<"PT3_AC_2", 2, "Complement the A input in this product term">,
        Enum<"PT3_AC_3", 3, "Force the A input in this product term to a logical one">,
      ]>,
      Field<"PT2_DC", 8, 2, ReadWrite, "Product term 2, D input configuration", [
        Enum<"PT2_DC_0", 0, "Force the D input in this product term to a logical zero">,
        Enum<"PT2_DC_1", 1, "Pass the D input in this product term">,
        Enum<"PT2_DC_2", 2, "Complement the D input in this product term">,
        Enum<"PT2_DC_3", 3, "Force the D input in this product term to a logical one">,
      ]>,
      Field<"PT2_CC", 10, 2, ReadWrite, "Product term 2, C input configuration", [
        Enum<"PT2_CC_0", 0, "Force the C input in this product term to a logical zero">,
        Enum<"PT2_CC_1", 1, "Pass the C input in this product term">,
        Enum<"PT2_CC_2", 2, "Complement the C input in this product term">,
        Enum<"PT2_CC_3", 3, "Force the C input in this product term to a logical one">,
      ]>,
      Field<"PT2_BC", 12, 2, ReadWrite, "Product term 2, B input configuration", [
        Enum<"PT2_BC_0", 0, "Force the B input in this product term to a logical zero">,
        Enum<"PT2_BC_1", 1, "Pass the B input in this product term">,
        Enum<"PT2_BC_2", 2, "Complement the B input in this product term">,
        Enum<"PT2_BC_3", 3, "Force the B input in this product term to a logical one">,
      ]>,
      Field<"PT2_AC", 14, 2, ReadWrite, "Product term 2, A input configuration", [
        Enum<"PT2_AC_0", 0, "Force the A input in this product term to a logical zero">,
        Enum<"PT2_AC_1", 1, "Pass the A input in this product term">,
        Enum<"PT2_AC_2", 2, "Complement the A input in this product term">,
        Enum<"PT2_AC_3", 3, "Force the A input in this product term to a logical one">,
      ]>,
    ], "Boolean Function Term 2 and 3 Configuration Register for EVENTn">,
    Register<"BFCRT012", 0x8, 16, [
      Field<"PT1_DC", 0, 2, ReadWrite, "Product term 1, D input configuration", [
        Enum<"PT1_DC_0", 0, "Force the D input in this product term to a logical zero">,
        Enum<"PT1_DC_1", 1, "Pass the D input in this product term">,
        Enum<"PT1_DC_2", 2, "Complement the D input in this product term">,
        Enum<"PT1_DC_3", 3, "Force the D input in this product term to a logical one">,
      ]>,
      Field<"PT1_CC", 2, 2, ReadWrite, "Product term 1, C input configuration", [
        Enum<"PT1_CC_0", 0, "Force the C input in this product term to a logical zero">,
        Enum<"PT1_CC_1", 1, "Pass the C input in this product term">,
        Enum<"PT1_CC_2", 2, "Complement the C input in this product term">,
        Enum<"PT1_CC_3", 3, "Force the C input in this product term to a logical one">,
      ]>,
      Field<"PT1_BC", 4, 2, ReadWrite, "Product term 1, B input configuration", [
        Enum<"PT1_BC_0", 0, "Force the B input in this product term to a logical zero">,
        Enum<"PT1_BC_1", 1, "Pass the B input in this product term">,
        Enum<"PT1_BC_2", 2, "Complement the B input in this product term">,
        Enum<"PT1_BC_3", 3, "Force the B input in this product term to a logical one">,
      ]>,
      Field<"PT1_AC", 6, 2, ReadWrite, "Product term 1, A input configuration", [
        Enum<"PT1_AC_0", 0, "Force the A input in this product term to a logical zero">,
        Enum<"PT1_AC_1", 1, "Pass the A input in this product term">,
        Enum<"PT1_AC_2", 2, "Complement the A input in this product term">,
        Enum<"PT1_AC_3", 3, "Force the A input in this product term to a logical one">,
      ]>,
      Field<"PT0_DC", 8, 2, ReadWrite, "Product term 0, D input configuration", [
        Enum<"PT0_DC_0", 0, "Force the D input in this product term to a logical zero">,
        Enum<"PT0_DC_1", 1, "Pass the D input in this product term">,
        Enum<"PT0_DC_2", 2, "Complement the D input in this product term">,
        Enum<"PT0_DC_3", 3, "Force the D input in this product term to a logical one">,
      ]>,
      Field<"PT0_CC", 10, 2, ReadWrite, "Product term 0, C input configuration", [
        Enum<"PT0_CC_0", 0, "Force the C input in this product term to a logical zero">,
        Enum<"PT0_CC_1", 1, "Pass the C input in this product term">,
        Enum<"PT0_CC_2", 2, "Complement the C input in this product term">,
        Enum<"PT0_CC_3", 3, "Force the C input in this product term to a logical one">,
      ]>,
      Field<"PT0_BC", 12, 2, ReadWrite, "Product term 0, B input configuration", [
        Enum<"PT0_BC_0", 0, "Force the B input in this product term to a logical zero">,
        Enum<"PT0_BC_1", 1, "Pass the B input in this product term">,
        Enum<"PT0_BC_2", 2, "Complement the B input in this product term">,
        Enum<"PT0_BC_3", 3, "Force the B input in this product term to a logical one">,
      ]>,
      Field<"PT0_AC", 14, 2, ReadWrite, "Product term 0, A input configuration", [
        Enum<"PT0_AC_0", 0, "Force the A input in this product term to a logical zero">,
        Enum<"PT0_AC_1", 1, "Pass the A input in this product term">,
        Enum<"PT0_AC_2", 2, "Complement the A input in this product term">,
        Enum<"PT0_AC_3", 3, "Force the A input in this product term to a logical one">,
      ]>,
    ], "Boolean Function Term 0 and 1 Configuration Register for EVENTn">,
    Register<"BFCRT232", 0xa, 16, [
      Field<"PT3_DC", 0, 2, ReadWrite, "Product term 3, D input configuration", [
        Enum<"PT3_DC_0", 0, "Force the D input in this product term to a logical zero">,
        Enum<"PT3_DC_1", 1, "Pass the D input in this product term">,
        Enum<"PT3_DC_2", 2, "Complement the D input in this product term">,
        Enum<"PT3_DC_3", 3, "Force the D input in this product term to a logical one">,
      ]>,
      Field<"PT3_CC", 2, 2, ReadWrite, "Product term 3, C input configuration", [
        Enum<"PT3_CC_0", 0, "Force the C input in this product term to a logical zero">,
        Enum<"PT3_CC_1", 1, "Pass the C input in this product term">,
        Enum<"PT3_CC_2", 2, "Complement the C input in this product term">,
        Enum<"PT3_CC_3", 3, "Force the C input in this product term to a logical one">,
      ]>,
      Field<"PT3_BC", 4, 2, ReadWrite, "Product term 3, B input configuration", [
        Enum<"PT3_BC_0", 0, "Force the B input in this product term to a logical zero">,
        Enum<"PT3_BC_1", 1, "Pass the B input in this product term">,
        Enum<"PT3_BC_2", 2, "Complement the B input in this product term">,
        Enum<"PT3_BC_3", 3, "Force the B input in this product term to a logical one">,
      ]>,
      Field<"PT3_AC", 6, 2, ReadWrite, "Product term 3, A input configuration", [
        Enum<"PT3_AC_0", 0, "Force the A input in this product term to a logical zero">,
        Enum<"PT3_AC_1", 1, "Pass the A input in this product term">,
        Enum<"PT3_AC_2", 2, "Complement the A input in this product term">,
        Enum<"PT3_AC_3", 3, "Force the A input in this product term to a logical one">,
      ]>,
      Field<"PT2_DC", 8, 2, ReadWrite, "Product term 2, D input configuration", [
        Enum<"PT2_DC_0", 0, "Force the D input in this product term to a logical zero">,
        Enum<"PT2_DC_1", 1, "Pass the D input in this product term">,
        Enum<"PT2_DC_2", 2, "Complement the D input in this product term">,
        Enum<"PT2_DC_3", 3, "Force the D input in this product term to a logical one">,
      ]>,
      Field<"PT2_CC", 10, 2, ReadWrite, "Product term 2, C input configuration", [
        Enum<"PT2_CC_0", 0, "Force the C input in this product term to a logical zero">,
        Enum<"PT2_CC_1", 1, "Pass the C input in this product term">,
        Enum<"PT2_CC_2", 2, "Complement the C input in this product term">,
        Enum<"PT2_CC_3", 3, "Force the C input in this product term to a logical one">,
      ]>,
      Field<"PT2_BC", 12, 2, ReadWrite, "Product term 2, B input configuration", [
        Enum<"PT2_BC_0", 0, "Force the B input in this product term to a logical zero">,
        Enum<"PT2_BC_1", 1, "Pass the B input in this product term">,
        Enum<"PT2_BC_2", 2, "Complement the B input in this product term">,
        Enum<"PT2_BC_3", 3, "Force the B input in this product term to a logical one">,
      ]>,
      Field<"PT2_AC", 14, 2, ReadWrite, "Product term 2, A input configuration", [
        Enum<"PT2_AC_0", 0, "Force the A input in this product term to a logical zero">,
        Enum<"PT2_AC_1", 1, "Pass the A input in this product term">,
        Enum<"PT2_AC_2", 2, "Complement the A input in this product term">,
        Enum<"PT2_AC_3", 3, "Force the A input in this product term to a logical one">,
      ]>,
    ], "Boolean Function Term 2 and 3 Configuration Register for EVENTn">,
    Register<"BFCRT013", 0xc, 16, [
      Field<"PT1_DC", 0, 2, ReadWrite, "Product term 1, D input configuration", [
        Enum<"PT1_DC_0", 0, "Force the D input in this product term to a logical zero">,
        Enum<"PT1_DC_1", 1, "Pass the D input in this product term">,
        Enum<"PT1_DC_2", 2, "Complement the D input in this product term">,
        Enum<"PT1_DC_3", 3, "Force the D input in this product term to a logical one">,
      ]>,
      Field<"PT1_CC", 2, 2, ReadWrite, "Product term 1, C input configuration", [
        Enum<"PT1_CC_0", 0, "Force the C input in this product term to a logical zero">,
        Enum<"PT1_CC_1", 1, "Pass the C input in this product term">,
        Enum<"PT1_CC_2", 2, "Complement the C input in this product term">,
        Enum<"PT1_CC_3", 3, "Force the C input in this product term to a logical one">,
      ]>,
      Field<"PT1_BC", 4, 2, ReadWrite, "Product term 1, B input configuration", [
        Enum<"PT1_BC_0", 0, "Force the B input in this product term to a logical zero">,
        Enum<"PT1_BC_1", 1, "Pass the B input in this product term">,
        Enum<"PT1_BC_2", 2, "Complement the B input in this product term">,
        Enum<"PT1_BC_3", 3, "Force the B input in this product term to a logical one">,
      ]>,
      Field<"PT1_AC", 6, 2, ReadWrite, "Product term 1, A input configuration", [
        Enum<"PT1_AC_0", 0, "Force the A input in this product term to a logical zero">,
        Enum<"PT1_AC_1", 1, "Pass the A input in this product term">,
        Enum<"PT1_AC_2", 2, "Complement the A input in this product term">,
        Enum<"PT1_AC_3", 3, "Force the A input in this product term to a logical one">,
      ]>,
      Field<"PT0_DC", 8, 2, ReadWrite, "Product term 0, D input configuration", [
        Enum<"PT0_DC_0", 0, "Force the D input in this product term to a logical zero">,
        Enum<"PT0_DC_1", 1, "Pass the D input in this product term">,
        Enum<"PT0_DC_2", 2, "Complement the D input in this product term">,
        Enum<"PT0_DC_3", 3, "Force the D input in this product term to a logical one">,
      ]>,
      Field<"PT0_CC", 10, 2, ReadWrite, "Product term 0, C input configuration", [
        Enum<"PT0_CC_0", 0, "Force the C input in this product term to a logical zero">,
        Enum<"PT0_CC_1", 1, "Pass the C input in this product term">,
        Enum<"PT0_CC_2", 2, "Complement the C input in this product term">,
        Enum<"PT0_CC_3", 3, "Force the C input in this product term to a logical one">,
      ]>,
      Field<"PT0_BC", 12, 2, ReadWrite, "Product term 0, B input configuration", [
        Enum<"PT0_BC_0", 0, "Force the B input in this product term to a logical zero">,
        Enum<"PT0_BC_1", 1, "Pass the B input in this product term">,
        Enum<"PT0_BC_2", 2, "Complement the B input in this product term">,
        Enum<"PT0_BC_3", 3, "Force the B input in this product term to a logical one">,
      ]>,
      Field<"PT0_AC", 14, 2, ReadWrite, "Product term 0, A input configuration", [
        Enum<"PT0_AC_0", 0, "Force the A input in this product term to a logical zero">,
        Enum<"PT0_AC_1", 1, "Pass the A input in this product term">,
        Enum<"PT0_AC_2", 2, "Complement the A input in this product term">,
        Enum<"PT0_AC_3", 3, "Force the A input in this product term to a logical one">,
      ]>,
    ], "Boolean Function Term 0 and 1 Configuration Register for EVENTn">,
    Register<"BFCRT233", 0xe, 16, [
      Field<"PT3_DC", 0, 2, ReadWrite, "Product term 3, D input configuration", [
        Enum<"PT3_DC_0", 0, "Force the D input in this product term to a logical zero">,
        Enum<"PT3_DC_1", 1, "Pass the D input in this product term">,
        Enum<"PT3_DC_2", 2, "Complement the D input in this product term">,
        Enum<"PT3_DC_3", 3, "Force the D input in this product term to a logical one">,
      ]>,
      Field<"PT3_CC", 2, 2, ReadWrite, "Product term 3, C input configuration", [
        Enum<"PT3_CC_0", 0, "Force the C input in this product term to a logical zero">,
        Enum<"PT3_CC_1", 1, "Pass the C input in this product term">,
        Enum<"PT3_CC_2", 2, "Complement the C input in this product term">,
        Enum<"PT3_CC_3", 3, "Force the C input in this product term to a logical one">,
      ]>,
      Field<"PT3_BC", 4, 2, ReadWrite, "Product term 3, B input configuration", [
        Enum<"PT3_BC_0", 0, "Force the B input in this product term to a logical zero">,
        Enum<"PT3_BC_1", 1, "Pass the B input in this product term">,
        Enum<"PT3_BC_2", 2, "Complement the B input in this product term">,
        Enum<"PT3_BC_3", 3, "Force the B input in this product term to a logical one">,
      ]>,
      Field<"PT3_AC", 6, 2, ReadWrite, "Product term 3, A input configuration", [
        Enum<"PT3_AC_0", 0, "Force the A input in this product term to a logical zero">,
        Enum<"PT3_AC_1", 1, "Pass the A input in this product term">,
        Enum<"PT3_AC_2", 2, "Complement the A input in this product term">,
        Enum<"PT3_AC_3", 3, "Force the A input in this product term to a logical one">,
      ]>,
      Field<"PT2_DC", 8, 2, ReadWrite, "Product term 2, D input configuration", [
        Enum<"PT2_DC_0", 0, "Force the D input in this product term to a logical zero">,
        Enum<"PT2_DC_1", 1, "Pass the D input in this product term">,
        Enum<"PT2_DC_2", 2, "Complement the D input in this product term">,
        Enum<"PT2_DC_3", 3, "Force the D input in this product term to a logical one">,
      ]>,
      Field<"PT2_CC", 10, 2, ReadWrite, "Product term 2, C input configuration", [
        Enum<"PT2_CC_0", 0, "Force the C input in this product term to a logical zero">,
        Enum<"PT2_CC_1", 1, "Pass the C input in this product term">,
        Enum<"PT2_CC_2", 2, "Complement the C input in this product term">,
        Enum<"PT2_CC_3", 3, "Force the C input in this product term to a logical one">,
      ]>,
      Field<"PT2_BC", 12, 2, ReadWrite, "Product term 2, B input configuration", [
        Enum<"PT2_BC_0", 0, "Force the B input in this product term to a logical zero">,
        Enum<"PT2_BC_1", 1, "Pass the B input in this product term">,
        Enum<"PT2_BC_2", 2, "Complement the B input in this product term">,
        Enum<"PT2_BC_3", 3, "Force the B input in this product term to a logical one">,
      ]>,
      Field<"PT2_AC", 14, 2, ReadWrite, "Product term 2, A input configuration", [
        Enum<"PT2_AC_0", 0, "Force the A input in this product term to a logical zero">,
        Enum<"PT2_AC_1", 1, "Pass the A input in this product term">,
        Enum<"PT2_AC_2", 2, "Complement the A input in this product term">,
        Enum<"PT2_AC_3", 3, "Force the A input in this product term to a logical one">,
      ]>,
    ], "Boolean Function Term 2 and 3 Configuration Register for EVENTn">,
  ];
}

class AOI1Instance<string Name, int Base> : PeripheralInstance<Name, Base, AOI1Peripheral>;
def AOI1 : AOI1Instance<"AOI1", 0x403b4000>;
def AOI2 : AOI1Instance<"AOI2", 0x403b8000>;

#endif // _PERIPHERALS_AOI1_TD
