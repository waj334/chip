#ifndef _PERIPHERALS_WCL_TD
#define _PERIPHERALS_WCL_TD

include "base.td"

def WCLPeripheral : PeripheralType<"WCL", "WCL Peripheral"> {
  let accessWidth = 32;
  let registers = [
    Register<"CORE_0_ENTRY_1_ADDR", 0x0, 32, [
      Field<"CORE_0_ENTRY_1_ADDR", 0, 32, ReadWrite, "Core_0 Entry 1 address from WORLD1 to WORLD0">,
    ], "Core_0 Entry 1 address configuration Register">,
    Register<"CORE_0_ENTRY_2_ADDR", 0x4, 32, [
      Field<"CORE_0_ENTRY_2_ADDR", 0, 32, ReadWrite, "Core_0 Entry 2 address from WORLD1 to WORLD0">,
    ], "Core_0 Entry 2 address configuration Register">,
    Register<"CORE_0_ENTRY_3_ADDR", 0x8, 32, [
      Field<"CORE_0_ENTRY_3_ADDR", 0, 32, ReadWrite, "Core_0 Entry 3 address from WORLD1 to WORLD0">,
    ], "Core_0 Entry 3 address configuration Register">,
    Register<"CORE_0_ENTRY_4_ADDR", 0xc, 32, [
      Field<"CORE_0_ENTRY_4_ADDR", 0, 32, ReadWrite, "Core_0 Entry 4 address from WORLD1 to WORLD0">,
    ], "Core_0 Entry 4 address configuration Register">,
    Register<"CORE_0_ENTRY_5_ADDR", 0x10, 32, [
      Field<"CORE_0_ENTRY_5_ADDR", 0, 32, ReadWrite, "Core_0 Entry 5 address from WORLD1 to WORLD0">,
    ], "Core_0 Entry 5 address configuration Register">,
    Register<"CORE_0_ENTRY_6_ADDR", 0x14, 32, [
      Field<"CORE_0_ENTRY_6_ADDR", 0, 32, ReadWrite, "Core_0 Entry 6 address from WORLD1 to WORLD0">,
    ], "Core_0 Entry 6 address configuration Register">,
    Register<"CORE_0_ENTRY_7_ADDR", 0x18, 32, [
      Field<"CORE_0_ENTRY_7_ADDR", 0, 32, ReadWrite, "Core_0 Entry 7 address from WORLD1 to WORLD0">,
    ], "Core_0 Entry 7 address configuration Register">,
    Register<"CORE_0_ENTRY_8_ADDR", 0x1c, 32, [
      Field<"CORE_0_ENTRY_8_ADDR", 0, 32, ReadWrite, "Core_0 Entry 8 address from WORLD1 to WORLD0">,
    ], "Core_0 Entry 8 address configuration Register">,
    Register<"CORE_0_ENTRY_9_ADDR", 0x20, 32, [
      Field<"CORE_0_ENTRY_9_ADDR", 0, 32, ReadWrite, "Core_0 Entry 9 address from WORLD1 to WORLD0">,
    ], "Core_0 Entry 9 address configuration Register">,
    Register<"CORE_0_ENTRY_10_ADDR", 0x24, 32, [
      Field<"CORE_0_ENTRY_10_ADDR", 0, 32, ReadWrite, "Core_0 Entry 10 address from WORLD1 to WORLD0">,
    ], "Core_0 Entry 10 address configuration Register">,
    Register<"CORE_0_ENTRY_11_ADDR", 0x28, 32, [
      Field<"CORE_0_ENTRY_11_ADDR", 0, 32, ReadWrite, "Core_0 Entry 11 address from WORLD1 to WORLD0">,
    ], "Core_0 Entry 11 address configuration Register">,
    Register<"CORE_0_ENTRY_12_ADDR", 0x2c, 32, [
      Field<"CORE_0_ENTRY_12_ADDR", 0, 32, ReadWrite, "Core_0 Entry 12 address from WORLD1 to WORLD0">,
    ], "Core_0 Entry 12 address configuration Register">,
    Register<"CORE_0_ENTRY_13_ADDR", 0x30, 32, [
      Field<"CORE_0_ENTRY_13_ADDR", 0, 32, ReadWrite, "Core_0 Entry 13 address from WORLD1 to WORLD0">,
    ], "Core_0 Entry 13 address configuration Register">,
    Register<"CORE_0_ENTRY_CHECK", 0x7c, 32, [
      Field<"CORE_0_ENTRY_CHECK", 1, 13, ReadWrite, "This filed is used to enable entry address check">,
    ], "Core_0 Entry check configuration Register">,
    Register<"CORE_0_STATUSTABLE1", 0x80, 32, [
      Field<"CORE_0_FROM_WORLD_1", 0, 1, ReadWrite, "This bit is used to confirm world before enter entry 1">,
      Field<"CORE_0_FROM_ENTRY_1", 1, 4, ReadWrite, "This filed is used to confirm in which entry before enter entry 1">,
      Field<"CORE_0_CURRENT_1", 5, 1, ReadWrite, "This bit is used to confirm whether the current state is in entry 1">,
    ], "Status register of world switch of entry 1">,
    Register<"CORE_0_STATUSTABLE2", 0x84, 32, [
      Field<"CORE_0_FROM_WORLD_2", 0, 1, ReadWrite, "This bit is used to confirm world before enter entry 2">,
      Field<"CORE_0_FROM_ENTRY_2", 1, 4, ReadWrite, "This filed is used to confirm in which entry before enter entry 2">,
      Field<"CORE_0_CURRENT_2", 5, 1, ReadWrite, "This bit is used to confirm whether the current state is in entry 2">,
    ], "Status register of world switch of entry 2">,
    Register<"CORE_0_STATUSTABLE3", 0x88, 32, [
      Field<"CORE_0_FROM_WORLD_3", 0, 1, ReadWrite, "This bit is used to confirm world before enter entry 3">,
      Field<"CORE_0_FROM_ENTRY_3", 1, 4, ReadWrite, "This filed is used to confirm in which entry before enter entry 3">,
      Field<"CORE_0_CURRENT_3", 5, 1, ReadWrite, "This bit is used to confirm whether the current state is in entry 3">,
    ], "Status register of world switch of entry 3">,
    Register<"CORE_0_STATUSTABLE4", 0x8c, 32, [
      Field<"CORE_0_FROM_WORLD_4", 0, 1, ReadWrite, "This bit is used to confirm world before enter entry 4">,
      Field<"CORE_0_FROM_ENTRY_4", 1, 4, ReadWrite, "This filed is used to confirm in which entry before enter entry 4">,
      Field<"CORE_0_CURRENT_4", 5, 1, ReadWrite, "This bit is used to confirm whether the current state is in entry 4">,
    ], "Status register of world switch of entry 4">,
    Register<"CORE_0_STATUSTABLE5", 0x90, 32, [
      Field<"CORE_0_FROM_WORLD_5", 0, 1, ReadWrite, "This bit is used to confirm world before enter entry 5">,
      Field<"CORE_0_FROM_ENTRY_5", 1, 4, ReadWrite, "This filed is used to confirm in which entry before enter entry 5">,
      Field<"CORE_0_CURRENT_5", 5, 1, ReadWrite, "This bit is used to confirm whether the current state is in entry 5">,
    ], "Status register of world switch of entry 5">,
    Register<"CORE_0_STATUSTABLE6", 0x94, 32, [
      Field<"CORE_0_FROM_WORLD_6", 0, 1, ReadWrite, "This bit is used to confirm world before enter entry 6">,
      Field<"CORE_0_FROM_ENTRY_6", 1, 4, ReadWrite, "This filed is used to confirm in which entry before enter entry 6">,
      Field<"CORE_0_CURRENT_6", 5, 1, ReadWrite, "This bit is used to confirm whether the current state is in entry 6">,
    ], "Status register of world switch of entry 6">,
    Register<"CORE_0_STATUSTABLE7", 0x98, 32, [
      Field<"CORE_0_FROM_WORLD_7", 0, 1, ReadWrite, "This bit is used to confirm world before enter entry 7">,
      Field<"CORE_0_FROM_ENTRY_7", 1, 4, ReadWrite, "This filed is used to confirm in which entry before enter entry 7">,
      Field<"CORE_0_CURRENT_7", 5, 1, ReadWrite, "This bit is used to confirm whether the current state is in entry 7">,
    ], "Status register of world switch of entry 7">,
    Register<"CORE_0_STATUSTABLE8", 0x9c, 32, [
      Field<"CORE_0_FROM_WORLD_8", 0, 1, ReadWrite, "This bit is used to confirm world before enter entry 8">,
      Field<"CORE_0_FROM_ENTRY_8", 1, 4, ReadWrite, "This filed is used to confirm in which entry before enter entry 8">,
      Field<"CORE_0_CURRENT_8", 5, 1, ReadWrite, "This bit is used to confirm whether the current state is in entry 8">,
    ], "Status register of world switch of entry 8">,
    Register<"CORE_0_STATUSTABLE9", 0xa0, 32, [
      Field<"CORE_0_FROM_WORLD_9", 0, 1, ReadWrite, "This bit is used to confirm world before enter entry 9">,
      Field<"CORE_0_FROM_ENTRY_9", 1, 4, ReadWrite, "This filed is used to confirm in which entry before enter entry 9">,
      Field<"CORE_0_CURRENT_9", 5, 1, ReadWrite, "This bit is used to confirm whether the current state is in entry 9">,
    ], "Status register of world switch of entry 9">,
    Register<"CORE_0_STATUSTABLE10", 0xa4, 32, [
      Field<"CORE_0_FROM_WORLD_10", 0, 1, ReadWrite, "This bit is used to confirm world before enter entry 10">,
      Field<"CORE_0_FROM_ENTRY_10", 1, 4, ReadWrite, "This filed is used to confirm in which entry before enter entry 10">,
      Field<"CORE_0_CURRENT_10", 5, 1, ReadWrite, "This bit is used to confirm whether the current state is in entry 10">,
    ], "Status register of world switch of entry 10">,
    Register<"CORE_0_STATUSTABLE11", 0xa8, 32, [
      Field<"CORE_0_FROM_WORLD_11", 0, 1, ReadWrite, "This bit is used to confirm world before enter entry 11">,
      Field<"CORE_0_FROM_ENTRY_11", 1, 4, ReadWrite, "This filed is used to confirm in which entry before enter entry 11">,
      Field<"CORE_0_CURRENT_11", 5, 1, ReadWrite, "This bit is used to confirm whether the current state is in entry 11">,
    ], "Status register of world switch of entry 11">,
    Register<"CORE_0_STATUSTABLE12", 0xac, 32, [
      Field<"CORE_0_FROM_WORLD_12", 0, 1, ReadWrite, "This bit is used to confirm world before enter entry 12">,
      Field<"CORE_0_FROM_ENTRY_12", 1, 4, ReadWrite, "This filed is used to confirm in which entry before enter entry 12">,
      Field<"CORE_0_CURRENT_12", 5, 1, ReadWrite, "This bit is used to confirm whether the current state is in entry 12">,
    ], "Status register of world switch of entry 12">,
    Register<"CORE_0_STATUSTABLE13", 0xb0, 32, [
      Field<"CORE_0_FROM_WORLD_13", 0, 1, ReadWrite, "This bit is used to confirm world before enter entry 13">,
      Field<"CORE_0_FROM_ENTRY_13", 1, 4, ReadWrite, "This filed is used to confirm in which entry before enter entry 13">,
      Field<"CORE_0_CURRENT_13", 5, 1, ReadWrite, "This bit is used to confirm whether the current state is in entry 13">,
    ], "Status register of world switch of entry 13">,
    Register<"CORE_0_STATUSTABLE_CURRENT", 0xfc, 32, [
      Field<"CORE_0_STATUSTABLE_CURRENT", 1, 13, ReadWrite, "This field is used to quickly read and rewrite the current field of all STATUSTABLE registers,for example,bit 1 represents the current field of STATUSTABLE1,bit2 represents the current field of STATUSTABLE2">,
    ], "Status register of statustable current">,
    Register<"CORE_0_MESSAGE_ADDR", 0x100, 32, [
      Field<"CORE_0_MESSAGE_ADDR", 0, 32, ReadWrite, "This field is used to set address that need to write when enter WORLD0">,
    ], "Clear writer_buffer write address configuration register">,
    Register<"CORE_0_MESSAGE_MAX", 0x104, 32, [
      Field<"CORE_0_MESSAGE_MAX", 0, 4, ReadWrite, "This filed is used to set the max value of clear write_buffer">,
    ], "Clear writer_buffer write number configuration register">,
    Register<"CORE_0_MESSAGE_PHASE", 0x108, 32, [
      Field<"CORE_0_MESSAGE_MATCH", 0, 1, Read, "This bit indicates whether the check is successful">,
      Field<"CORE_0_MESSAGE_EXPECT", 1, 4, Read, "This field indicates the data to be written next time">,
      Field<"CORE_0_MESSAGE_DATAPHASE", 5, 1, Read, "If this bit is 1, it means that is checking clear write_buffer operation,and is checking data">,
      Field<"CORE_0_MESSAGE_ADDRESSPHASE", 6, 1, Read, "If this bit is 1, it means that is checking clear write_buffer operation,and is checking address.">,
    ], "Clear writer_buffer status register">,
    Register<"CORE_0_WORLD_TRIGGER_ADDR", 0x140, 32, [
      Field<"CORE_0_WORLD_TRIGGER_ADDR", 0, 32, ReadWrite, "This field is used to configure the entry address from WORLD0 to WORLD1,when the CPU executes to this address,switch to WORLD1">,
    ], "Core_0 trigger address configuration Register">,
    Register<"CORE_0_WORLD_PREPARE", 0x144, 32, [
      Field<"CORE_0_WORLD_PREPARE", 0, 2, ReadWrite, "This field to used to set world to enter, 2'b01 means WORLD0, 2'b10 means WORLD1">,
    ], "Core_0 prepare world configuration Register">,
    Register<"CORE_0_WORLD_UPDATE", 0x148, 32, [
      Field<"CORE_0_UPDATE", 0, 32, Write, "This field is used to update configuration completed, can write any value,the hardware only checks the write operation of this register and does not case about its value">,
    ], "Core_0 configuration update register">,
    Register<"CORE_0_WORLD_CANCEL", 0x14c, 32, [
      Field<"CORE_0_WORLD_CANCEL", 0, 32, Write, "This field is used to cancel switch world configuration,if the trigger address and update configuration complete,use this register to cancel world switch, jujst need write any value,the hardware only checks the write operation of this register and does not case about its value">,
    ], "Core_0 configuration cancel register">,
    Register<"CORE_0_WORLD_IRAM0", 0x150, 32, [
      Field<"CORE_0_WORLD_IRAM0", 0, 2, ReadWrite, "this field is used to read current world of Iram0 bus">,
    ], "Core_0 Iram0 world register">,
    Register<"CORE_0_WORLD_DRAM0_PIF", 0x154, 32, [
      Field<"CORE_0_WORLD_DRAM0_PIF", 0, 2, ReadWrite, "this field is used to read current world of Dram0 bus and PIF bus">,
    ], "Core_0 dram0 and PIF world register">,
    Register<"CORE_0_WORLD_PHASE", 0x158, 32, [
      Field<"CORE_0_WORLD_PHASE", 0, 1, Read, "This bit indicates whether is preparing to switch to WORLD1, 1 means value.">,
    ], "Core_0 world status register">,
    Register<"CORE_0_NMI_MASK_ENABLE", 0x180, 32, [
      Field<"CORE_0_NMI_MASK_ENABLE", 0, 32, Write, "this field is used to set NMI mask,it can write any value,when write this register,the hardware start masking NMI interrupt">,
    ], "Core_0 NMI mask enable register">,
    Register<"CORE_0_NMI_MASK_TRIGGER_ADDR", 0x184, 32, [
      Field<"CORE_0_NMI_MASK_TRIGGER_ADDR", 0, 32, ReadWrite, "this field to used to set trigger address, when CPU executes to this address,NMI mask automatically fails">,
    ], "Core_0 NMI mask trigger address register">,
    Register<"CORE_0_NMI_MASK_DISABLE", 0x188, 32, [
      Field<"CORE_0_NMI_MASK_DISABLE", 0, 32, Write, "this field is used to disable NMI mask,it will not take effect immediately,only when the CPU executes to the trigger address will it start to cancel NMI mask">,
    ], "Core_0 NMI mask disable register">,
    Register<"CORE_0_NMI_MASK_CANCLE", 0x18c, 32, [
      Field<"CORE_0_NMI_MASK_CANCEL", 0, 32, Write, "this field is used to cancel NMI mask disable function.">,
    ], "Core_0 NMI mask disable register">,
    Register<"CORE_0_NMI_MASK", 0x190, 32, [
      Field<"CORE_0_NMI_MASK", 0, 1, ReadWrite, "this bit is used to mask NMI interrupt,it can directly mask NMI interrupt">,
    ], "Core_0 NMI mask register">,
    Register<"CORE_0_NMI_MASK_PHASE", 0x194, 32, [
      Field<"CORE_0_NMI_MASK_PHASE", 0, 1, Read, "this bit is used to indicates whether the NMI interrupt is being masked, 1 means NMI interrupt is being masked">,
    ], "Core_0 NMI mask phase register">,
    Register<"CORE_1_ENTRY_1_ADDR", 0x400, 32, [
      Field<"CORE_1_ENTRY_1_ADDR", 0, 32, ReadWrite, "Core_1 Entry 1 address from WORLD1 to WORLD0">,
    ], "Core_1 Entry 1 address configuration Register">,
    Register<"CORE_1_ENTRY_2_ADDR", 0x404, 32, [
      Field<"CORE_1_ENTRY_2_ADDR", 0, 32, ReadWrite, "Core_1 Entry 2 address from WORLD1 to WORLD0">,
    ], "Core_1 Entry 2 address configuration Register">,
    Register<"CORE_1_ENTRY_3_ADDR", 0x408, 32, [
      Field<"CORE_1_ENTRY_3_ADDR", 0, 32, ReadWrite, "Core_1 Entry 3 address from WORLD1 to WORLD0">,
    ], "Core_1 Entry 3 address configuration Register">,
    Register<"CORE_1_ENTRY_4_ADDR", 0x40c, 32, [
      Field<"CORE_1_ENTRY_4_ADDR", 0, 32, ReadWrite, "Core_1 Entry 4 address from WORLD1 to WORLD0">,
    ], "Core_1 Entry 4 address configuration Register">,
    Register<"CORE_1_ENTRY_5_ADDR", 0x410, 32, [
      Field<"CORE_1_ENTRY_5_ADDR", 0, 32, ReadWrite, "Core_1 Entry 5 address from WORLD1 to WORLD0">,
    ], "Core_1 Entry 5 address configuration Register">,
    Register<"CORE_1_ENTRY_6_ADDR", 0x414, 32, [
      Field<"CORE_1_ENTRY_6_ADDR", 0, 32, ReadWrite, "Core_1 Entry 6 address from WORLD1 to WORLD0">,
    ], "Core_1 Entry 6 address configuration Register">,
    Register<"CORE_1_ENTRY_7_ADDR", 0x418, 32, [
      Field<"CORE_1_ENTRY_7_ADDR", 0, 32, ReadWrite, "Core_1 Entry 7 address from WORLD1 to WORLD0">,
    ], "Core_1 Entry 7 address configuration Register">,
    Register<"CORE_1_ENTRY_8_ADDR", 0x41c, 32, [
      Field<"CORE_1_ENTRY_8_ADDR", 0, 32, ReadWrite, "Core_1 Entry 8 address from WORLD1 to WORLD0">,
    ], "Core_1 Entry 8 address configuration Register">,
    Register<"CORE_1_ENTRY_9_ADDR", 0x420, 32, [
      Field<"CORE_1_ENTRY_9_ADDR", 0, 32, ReadWrite, "Core_1 Entry 9 address from WORLD1 to WORLD0">,
    ], "Core_1 Entry 9 address configuration Register">,
    Register<"CORE_1_ENTRY_10_ADDR", 0x424, 32, [
      Field<"CORE_1_ENTRY_10_ADDR", 0, 32, ReadWrite, "Core_1 Entry 10 address from WORLD1 to WORLD0">,
    ], "Core_1 Entry 10 address configuration Register">,
    Register<"CORE_1_ENTRY_11_ADDR", 0x428, 32, [
      Field<"CORE_1_ENTRY_11_ADDR", 0, 32, ReadWrite, "Core_1 Entry 11 address from WORLD1 to WORLD0">,
    ], "Core_1 Entry 11 address configuration Register">,
    Register<"CORE_1_ENTRY_12_ADDR", 0x42c, 32, [
      Field<"CORE_1_ENTRY_12_ADDR", 0, 32, ReadWrite, "Core_1 Entry 12 address from WORLD1 to WORLD0">,
    ], "Core_1 Entry 12 address configuration Register">,
    Register<"CORE_1_ENTRY_13_ADDR", 0x430, 32, [
      Field<"CORE_1_ENTRY_13_ADDR", 0, 32, ReadWrite, "Core_1 Entry 13 address from WORLD1 to WORLD0">,
    ], "Core_1 Entry 13 address configuration Register">,
    Register<"CORE_1_ENTRY_CHECK", 0x47c, 32, [
      Field<"CORE_1_ENTRY_CHECK", 1, 13, ReadWrite, "This filed is used to enable entry address check">,
    ], "Core_1 Entry check configuration Register">,
    Register<"CORE_1_STATUSTABLE1", 0x480, 32, [
      Field<"CORE_1_FROM_WORLD_1", 0, 1, ReadWrite, "This bit is used to confirm world before enter entry 1">,
      Field<"CORE_1_FROM_ENTRY_1", 1, 4, ReadWrite, "This filed is used to confirm in which entry before enter entry 1">,
      Field<"CORE_1_CURRENT_1", 5, 1, ReadWrite, "This bit is used to confirm whether the current state is in entry 1">,
    ], "Status register of world switch of entry 1">,
    Register<"CORE_1_STATUSTABLE2", 0x484, 32, [
      Field<"CORE_1_FROM_WORLD_2", 0, 1, ReadWrite, "This bit is used to confirm world before enter entry 2">,
      Field<"CORE_1_FROM_ENTRY_2", 1, 4, ReadWrite, "This filed is used to confirm in which entry before enter entry 2">,
      Field<"CORE_1_CURRENT_2", 5, 1, ReadWrite, "This bit is used to confirm whether the current state is in entry 2">,
    ], "Status register of world switch of entry 2">,
    Register<"CORE_1_STATUSTABLE3", 0x488, 32, [
      Field<"CORE_1_FROM_WORLD_3", 0, 1, ReadWrite, "This bit is used to confirm world before enter entry 3">,
      Field<"CORE_1_FROM_ENTRY_3", 1, 4, ReadWrite, "This filed is used to confirm in which entry before enter entry 3">,
      Field<"CORE_1_CURRENT_3", 5, 1, ReadWrite, "This bit is used to confirm whether the current state is in entry 3">,
    ], "Status register of world switch of entry 3">,
    Register<"CORE_1_STATUSTABLE4", 0x48c, 32, [
      Field<"CORE_1_FROM_WORLD_4", 0, 1, ReadWrite, "This bit is used to confirm world before enter entry 4">,
      Field<"CORE_1_FROM_ENTRY_4", 1, 4, ReadWrite, "This filed is used to confirm in which entry before enter entry 4">,
      Field<"CORE_1_CURRENT_4", 5, 1, ReadWrite, "This bit is used to confirm whether the current state is in entry 4">,
    ], "Status register of world switch of entry 4">,
    Register<"CORE_1_STATUSTABLE5", 0x490, 32, [
      Field<"CORE_1_FROM_WORLD_5", 0, 1, ReadWrite, "This bit is used to confirm world before enter entry 5">,
      Field<"CORE_1_FROM_ENTRY_5", 1, 4, ReadWrite, "This filed is used to confirm in which entry before enter entry 5">,
      Field<"CORE_1_CURRENT_5", 5, 1, ReadWrite, "This bit is used to confirm whether the current state is in entry 5">,
    ], "Status register of world switch of entry 5">,
    Register<"CORE_1_STATUSTABLE6", 0x494, 32, [
      Field<"CORE_1_FROM_WORLD_6", 0, 1, ReadWrite, "This bit is used to confirm world before enter entry 6">,
      Field<"CORE_1_FROM_ENTRY_6", 1, 4, ReadWrite, "This filed is used to confirm in which entry before enter entry 6">,
      Field<"CORE_1_CURRENT_6", 5, 1, ReadWrite, "This bit is used to confirm whether the current state is in entry 6">,
    ], "Status register of world switch of entry 6">,
    Register<"CORE_1_STATUSTABLE7", 0x498, 32, [
      Field<"CORE_1_FROM_WORLD_7", 0, 1, ReadWrite, "This bit is used to confirm world before enter entry 7">,
      Field<"CORE_1_FROM_ENTRY_7", 1, 4, ReadWrite, "This filed is used to confirm in which entry before enter entry 7">,
      Field<"CORE_1_CURRENT_7", 5, 1, ReadWrite, "This bit is used to confirm whether the current state is in entry 7">,
    ], "Status register of world switch of entry 7">,
    Register<"CORE_1_STATUSTABLE8", 0x49c, 32, [
      Field<"CORE_1_FROM_WORLD_8", 0, 1, ReadWrite, "This bit is used to confirm world before enter entry 8">,
      Field<"CORE_1_FROM_ENTRY_8", 1, 4, ReadWrite, "This filed is used to confirm in which entry before enter entry 8">,
      Field<"CORE_1_CURRENT_8", 5, 1, ReadWrite, "This bit is used to confirm whether the current state is in entry 8">,
    ], "Status register of world switch of entry 8">,
    Register<"CORE_1_STATUSTABLE9", 0x4a0, 32, [
      Field<"CORE_1_FROM_WORLD_9", 0, 1, ReadWrite, "This bit is used to confirm world before enter entry 9">,
      Field<"CORE_1_FROM_ENTRY_9", 1, 4, ReadWrite, "This filed is used to confirm in which entry before enter entry 9">,
      Field<"CORE_1_CURRENT_9", 5, 1, ReadWrite, "This bit is used to confirm whether the current state is in entry 9">,
    ], "Status register of world switch of entry 9">,
    Register<"CORE_1_STATUSTABLE10", 0x4a4, 32, [
      Field<"CORE_1_FROM_WORLD_10", 0, 1, ReadWrite, "This bit is used to confirm world before enter entry 10">,
      Field<"CORE_1_FROM_ENTRY_10", 1, 4, ReadWrite, "This filed is used to confirm in which entry before enter entry 10">,
      Field<"CORE_1_CURRENT_10", 5, 1, ReadWrite, "This bit is used to confirm whether the current state is in entry 10">,
    ], "Status register of world switch of entry 10">,
    Register<"CORE_1_STATUSTABLE11", 0x4a8, 32, [
      Field<"CORE_1_FROM_WORLD_11", 0, 1, ReadWrite, "This bit is used to confirm world before enter entry 11">,
      Field<"CORE_1_FROM_ENTRY_11", 1, 4, ReadWrite, "This filed is used to confirm in which entry before enter entry 11">,
      Field<"CORE_1_CURRENT_11", 5, 1, ReadWrite, "This bit is used to confirm whether the current state is in entry 11">,
    ], "Status register of world switch of entry 11">,
    Register<"CORE_1_STATUSTABLE12", 0x4ac, 32, [
      Field<"CORE_1_FROM_WORLD_12", 0, 1, ReadWrite, "This bit is used to confirm world before enter entry 12">,
      Field<"CORE_1_FROM_ENTRY_12", 1, 4, ReadWrite, "This filed is used to confirm in which entry before enter entry 12">,
      Field<"CORE_1_CURRENT_12", 5, 1, ReadWrite, "This bit is used to confirm whether the current state is in entry 12">,
    ], "Status register of world switch of entry 12">,
    Register<"CORE_1_STATUSTABLE13", 0x4b0, 32, [
      Field<"CORE_1_FROM_WORLD_13", 0, 1, ReadWrite, "This bit is used to confirm world before enter entry 13">,
      Field<"CORE_1_FROM_ENTRY_13", 1, 4, ReadWrite, "This filed is used to confirm in which entry before enter entry 13">,
      Field<"CORE_1_CURRENT_13", 5, 1, ReadWrite, "This bit is used to confirm whether the current state is in entry 13">,
    ], "Status register of world switch of entry 13">,
    Register<"CORE_1_STATUSTABLE_CURRENT", 0x4fc, 32, [
      Field<"CORE_1_STATUSTABLE_CURRENT", 1, 13, ReadWrite, "This field is used to quickly read and rewrite the current field of all STATUSTABLE registers,for example,bit 1 represents the current field of STATUSTABLE1">,
    ], "Status register of statustable current">,
    Register<"CORE_1_MESSAGE_ADDR", 0x500, 32, [
      Field<"CORE_1_MESSAGE_ADDR", 0, 32, ReadWrite, "This field is used to set address that need to write when enter WORLD0">,
    ], "Clear writer_buffer write address configuration register">,
    Register<"CORE_1_MESSAGE_MAX", 0x504, 32, [
      Field<"CORE_1_MESSAGE_MAX", 0, 4, ReadWrite, "This filed is used to set the max value of clear write_buffer">,
    ], "Clear writer_buffer write number configuration register">,
    Register<"CORE_1_MESSAGE_PHASE", 0x508, 32, [
      Field<"CORE_1_MESSAGE_MATCH", 0, 1, Read, "This bit indicates whether the check is successful">,
      Field<"CORE_1_MESSAGE_EXPECT", 1, 4, Read, "This field indicates the data to be written next time">,
      Field<"CORE_1_MESSAGE_DATAPHASE", 5, 1, Read, "If this bit is 1, it means that is checking clear write_buffer operation, and is checking data">,
      Field<"CORE_1_MESSAGE_ADDRESSPHASE", 6, 1, Read, "If this bit is 1, it means that is checking clear write_buffer operation, and is checking address.">,
    ], "Clear writer_buffer status register">,
    Register<"CORE_1_WORLD_TRIGGER_ADDR", 0x540, 32, [
      Field<"CORE_1_WORLD_TRIGGER_ADDR", 0, 32, ReadWrite, "This field is used to configure the entry address from WORLD0 to WORLD1,when the CPU executes to this address,switch to WORLD1">,
    ], "Core_1 trigger address configuration Register">,
    Register<"CORE_1_WORLD_PREPARE", 0x544, 32, [
      Field<"CORE_1_WORLD_PREPARE", 0, 2, ReadWrite, "This field to used to set world to enter,2'b01 means WORLD0, 2'b10 means WORLD1">,
    ], "Core_1 prepare world configuration Register">,
    Register<"CORE_1_WORLD_UPDATE", 0x548, 32, [
      Field<"CORE_1_UPDATE", 0, 32, Write, "This field is used to update configuration completed, can write any value,the hardware only checks the write operation of this register and does not case about its value">,
    ], "Core_1 configuration update register">,
    Register<"CORE_1_WORLD_CANCEL", 0x54c, 32, [
      Field<"CORE_1_WORLD_CANCEL", 0, 32, Write, "This field is used to cancel switch world configuration,if the trigger address and update configuration complete,can use this register to cancel world switch. can write any value, the hardware only checks the write operation of this register and does not case about its value">,
    ], "Core_1 configuration cancel register">,
    Register<"CORE_1_WORLD_IRAM0", 0x550, 32, [
      Field<"CORE_1_WORLD_IRAM0", 0, 2, ReadWrite, "this field is used to read current world of Iram0 bus">,
    ], "Core_1 Iram0 world register">,
    Register<"CORE_1_WORLD_DRAM0_PIF", 0x554, 32, [
      Field<"CORE_1_WORLD_DRAM0_PIF", 0, 2, ReadWrite, "this field is used to read current world of Dram0 bus and PIF bus">,
    ], "Core_1 dram0 and PIF world register">,
    Register<"CORE_1_WORLD_PHASE", 0x558, 32, [
      Field<"CORE_1_WORLD_PHASE", 0, 1, Read, "This bit indicates whether is preparing to switch to WORLD1,1 means value.">,
    ], "Core_0 world status register">,
    Register<"CORE_1_NMI_MASK_ENABLE", 0x580, 32, [
      Field<"CORE_1_NMI_MASK_ENABLE", 0, 32, Write, "this field is used to set NMI mask, it can write any value, when write this register,the hardware start masking NMI interrupt">,
    ], "Core_1 NMI mask enable register">,
    Register<"CORE_1_NMI_MASK_TRIGGER_ADDR", 0x584, 32, [
      Field<"CORE_1_NMI_MASK_TRIGGER_ADDR", 0, 32, ReadWrite, "this field to used to set trigger address">,
    ], "Core_1 NMI mask trigger addr register">,
    Register<"CORE_1_NMI_MASK_DISABLE", 0x588, 32, [
      Field<"CORE_1_NMI_MASK_DISABLE", 0, 32, Write, "this field is used to disable NMI mask, it will not take effect immediately,only when the CPU executes to the trigger address will it start to cancel NMI mask">,
    ], "Core_1 NMI mask disable register">,
    Register<"CORE_1_NMI_MASK_CANCLE", 0x58c, 32, [
      Field<"CORE_1_NMI_MASK_CANCEL", 0, 32, Write, "this field is used to cancel NMI mask disable function.">,
    ], "Core_1 NMI mask disable register">,
    Register<"CORE_1_NMI_MASK", 0x590, 32, [
      Field<"CORE_1_NMI_MASK", 0, 1, ReadWrite, "this bit is used to mask NMI interrupt,it can directly mask NMI interrupt">,
    ], "Core_1 NMI mask register">,
    Register<"CORE_1_NMI_MASK_PHASE", 0x594, 32, [
      Field<"CORE_1_NMI_MASK_PHASE", 0, 1, Read, "this bit is used to indicates whether the NMI interrupt is being masked, 1 means NMI interrupt is being masked">,
    ], "Core_1 NMI mask phase register">,
  ];
}

class WCLInstance<string Name, int Base> : PeripheralInstance<Name, Base, WCLPeripheral>;
def WCL : WCLInstance<"WCL", 0x600d0000>;

#endif // _PERIPHERALS_WCL_TD
