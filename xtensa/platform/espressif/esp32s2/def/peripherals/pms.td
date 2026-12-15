#ifndef _PERIPHERALS_PMS_TD
#define _PERIPHERALS_PMS_TD

include "base.td"

def PMSPeripheral : PeripheralType<"PMS", "Permissions Controller"> {
  let accessWidth = 32;
  let registers = [
    Register<"SDIO_0", 0x0, 32, [
      Field<"SDIO_LOCK", 0, 1, ReadWrite, "Lock register. Setting to 1 locks SDIO permission control registers.">,
    ], "SDIO permission control register 0.">,
    Register<"SDIO_1", 0x4, 32, [
      Field<"SDIO_DISABLE", 0, 1, ReadWrite, "Setting to 1 disables the SDIO function.">,
    ], "SDIO permission control register 1.">,
    Register<"MAC_DUMP_0", 0x8, 32, [
      Field<"MAC_DUMP_LOCK", 0, 1, ReadWrite, "Lock register. Setting to 1 locks MAC dump permission control registers.">,
    ], "MAC dump permission control register 0.">,
    Register<"MAC_DUMP_1", 0xc, 32, [
      Field<"MAC_DUMP_CONNECT", 0, 12, ReadWrite, "Configure MAC dump connection.">,
    ], "MAC dump permission control register 1.">,
    Register<"PRO_IRAM0_0", 0x10, 32, [
      Field<"PRO_IRAM0_LOCK", 0, 1, ReadWrite, "Lock register. Setting to 1 locks IBUS permission control registers.">,
    ], "IBUS permission control register 0.">,
    Register<"PRO_IRAM0_1", 0x14, 32, [
      Field<"PRO_IRAM0_SRAM_0_F", 0, 1, ReadWrite, "Setting to 1 grants IBUS permission to fetch SRAM Block 0.">,
      Field<"PRO_IRAM0_SRAM_0_R", 1, 1, ReadWrite, "Setting to 1 grants IBUS permission to read SRAM Block 0.">,
      Field<"PRO_IRAM0_SRAM_0_W", 2, 1, ReadWrite, "Setting to 1 grants IBUS permission to write SRAM Block 0.">,
      Field<"PRO_IRAM0_SRAM_1_F", 3, 1, ReadWrite, "Setting to 1 grants IBUS permission to fetch SRAM Block 1.">,
      Field<"PRO_IRAM0_SRAM_1_R", 4, 1, ReadWrite, "Setting to 1 grants IBUS permission to read SRAM Block 1.">,
      Field<"PRO_IRAM0_SRAM_1_W", 5, 1, ReadWrite, "Setting to 1 grants IBUS permission to write SRAM Block 1.">,
      Field<"PRO_IRAM0_SRAM_2_F", 6, 1, ReadWrite, "Setting to 1 grants IBUS permission to fetch SRAM Block 2.">,
      Field<"PRO_IRAM0_SRAM_2_R", 7, 1, ReadWrite, "Setting to 1 grants IBUS permission to read SRAM Block 2.">,
      Field<"PRO_IRAM0_SRAM_2_W", 8, 1, ReadWrite, "Setting to 1 grants IBUS permission to write SRAM Block 2.">,
      Field<"PRO_IRAM0_SRAM_3_F", 9, 1, ReadWrite, "Setting to 1 grants IBUS permission to fetch SRAM Block 3.">,
      Field<"PRO_IRAM0_SRAM_3_R", 10, 1, ReadWrite, "Setting to 1 grants IBUS permission to read SRAM Block 3.">,
      Field<"PRO_IRAM0_SRAM_3_W", 11, 1, ReadWrite, "Setting to 1 grants IBUS permission to write SRAM Block 3.">,
    ], "IBUS permission control register 1.">,
    Register<"PRO_IRAM0_2", 0x18, 32, [
      Field<"PRO_IRAM0_SRAM_4_SPLTADDR", 0, 17, ReadWrite, "Configure the split address of SRAM Block 4-21 for IBUS access.">,
      Field<"PRO_IRAM0_SRAM_4_L_F", 17, 1, ReadWrite, "Setting to 1 grants IBUS permission to fetch SRAM Block 4-21 low address region.">,
      Field<"PRO_IRAM0_SRAM_4_L_R", 18, 1, ReadWrite, "Setting to 1 grants IBUS permission to read SRAM Block 4-21 low address region.">,
      Field<"PRO_IRAM0_SRAM_4_L_W", 19, 1, ReadWrite, "Setting to 1 grants IBUS permission to write SRAM Block 4-21 low address region.">,
      Field<"PRO_IRAM0_SRAM_4_H_F", 20, 1, ReadWrite, "Setting to 1 grants IBUS permission to fetch SRAM Block 4-21 high address region.">,
      Field<"PRO_IRAM0_SRAM_4_H_R", 21, 1, ReadWrite, "Setting to 1 grants IBUS permission to read SRAM Block 4-21 high address region.">,
      Field<"PRO_IRAM0_SRAM_4_H_W", 22, 1, ReadWrite, "Setting to 1 grants IBUS permission to write SRAM Block 4-21 high address region.">,
    ], "IBUS permission control register 2.">,
    Register<"PRO_IRAM0_3", 0x1c, 32, [
      Field<"PRO_IRAM0_RTCFAST_SPLTADDR", 0, 11, ReadWrite, "Configure the split address of RTC FAST for IBUS access.">,
      Field<"PRO_IRAM0_RTCFAST_L_F", 11, 1, ReadWrite, "Setting to 1 grants IBUS permission to fetch RTC FAST low address region.">,
      Field<"PRO_IRAM0_RTCFAST_L_R", 12, 1, ReadWrite, "Setting to 1 grants IBUS permission to read RTC FAST low address region.">,
      Field<"PRO_IRAM0_RTCFAST_L_W", 13, 1, ReadWrite, "Setting to 1 grants IBUS permission to write RTC FAST low address region.">,
      Field<"PRO_IRAM0_RTCFAST_H_F", 14, 1, ReadWrite, "Setting to 1 grants IBUS permission to fetch RTC FAST high address region.">,
      Field<"PRO_IRAM0_RTCFAST_H_R", 15, 1, ReadWrite, "Setting to 1 grants IBUS permission to read RTC FAST high address region.">,
      Field<"PRO_IRAM0_RTCFAST_H_W", 16, 1, ReadWrite, "Setting to 1 grants IBUS permission to write RTC FAST high address region.">,
    ], "IBUS permission control register 3.">,
    Register<"PRO_IRAM0_4", 0x20, 32, [
      Field<"PRO_IRAM0_ILG_CLR", 0, 1, ReadWrite, "The clear signal for IBUS access interrupt.">,
      Field<"PRO_IRAM0_ILG_EN", 1, 1, ReadWrite, "The enable signal for IBUS access interrupt.">,
      Field<"PRO_IRAM0_ILG_INTR", 2, 1, Read, "IBUS access interrupt signal.">,
    ], "IBUS permission control register 4.">,
    Register<"PRO_IRAM0_5", 0x24, 32, [
      Field<"PRO_IRAM0_ILG_ST", 0, 22, Read, "Record the illegitimate information of IBUS. [21:2]: store the bits [21:2] of IBUS address. [1]: 1 means data access, 0 means instruction access. [0]: 1 means write operation, 0 means read operation.">,
    ], "IBUS status register.">,
    Register<"PRO_DRAM0_0", 0x28, 32, [
      Field<"PRO_DRAM0_LOCK", 0, 1, ReadWrite, "Lock register. Setting to 1 locks DBUS0 permission control registers.">,
    ], "DBUS permission control register 0.">,
    Register<"PRO_DRAM0_1", 0x2c, 32, [
      Field<"PRO_DRAM0_SRAM_0_R", 0, 1, ReadWrite, "Setting to 1 grants DBUS0 permission to read SRAM Block 0.">,
      Field<"PRO_DRAM0_SRAM_0_W", 1, 1, ReadWrite, "Setting to 1 grants DBUS0 permission to write SRAM Block 0.">,
      Field<"PRO_DRAM0_SRAM_1_R", 2, 1, ReadWrite, "Setting to 1 grants DBUS0 permission to read SRAM Block 1.">,
      Field<"PRO_DRAM0_SRAM_1_W", 3, 1, ReadWrite, "Setting to 1 grants DBUS0 permission to write SRAM Block 1.">,
      Field<"PRO_DRAM0_SRAM_2_R", 4, 1, ReadWrite, "Setting to 1 grants DBUS0 permission to read SRAM Block 2.">,
      Field<"PRO_DRAM0_SRAM_2_W", 5, 1, ReadWrite, "Setting to 1 grants DBUS0 permission to write SRAM Block 2.">,
      Field<"PRO_DRAM0_SRAM_3_R", 6, 1, ReadWrite, "Setting to 1 grants DBUS0 permission to read SRAM Block 3.">,
      Field<"PRO_DRAM0_SRAM_3_W", 7, 1, ReadWrite, "Setting to 1 grants DBUS0 permission to write SRAM Block 3.">,
      Field<"PRO_DRAM0_SRAM_4_SPLTADDR", 8, 17, ReadWrite, "Configure the split address of SRAM Block 4-21 for DBUS0 access.">,
      Field<"PRO_DRAM0_SRAM_4_L_R", 25, 1, ReadWrite, "Setting to 1 grants DBUS0 permission to read SRAM Block 4-21 low address region.">,
      Field<"PRO_DRAM0_SRAM_4_L_W", 26, 1, ReadWrite, "Setting to 1 grants DBUS0 permission to write SRAM Block 4-21 low address region.">,
      Field<"PRO_DRAM0_SRAM_4_H_R", 27, 1, ReadWrite, "Setting to 1 grants DBUS0 permission to read SRAM Block 4-21 high address region.">,
      Field<"PRO_DRAM0_SRAM_4_H_W", 28, 1, ReadWrite, "Setting to 1 grants DBUS0 permission to write SRAM Block 4-21 high address region.">,
    ], "DBUS permission control register 1.">,
    Register<"PRO_DRAM0_2", 0x30, 32, [
      Field<"PRO_DRAM0_RTCFAST_SPLTADDR", 0, 11, ReadWrite, "Configure the split address of RTC FAST for DBUS0 access.">,
      Field<"PRO_DRAM0_RTCFAST_L_R", 11, 1, ReadWrite, "Setting to 1 grants DBUS0 permission to read RTC FAST low address region.">,
      Field<"PRO_DRAM0_RTCFAST_L_W", 12, 1, ReadWrite, "Setting to 1 grants DBUS0 permission to write RTC FAST low address region.">,
      Field<"PRO_DRAM0_RTCFAST_H_R", 13, 1, ReadWrite, "Setting to 1 grants DBUS0 permission to read RTC FAST high address region.">,
      Field<"PRO_DRAM0_RTCFAST_H_W", 14, 1, ReadWrite, "Setting to 1 grants DBUS0 permission to write RTC FAST high address region.">,
    ], "DBUS permission control register 2.">,
    Register<"PRO_DRAM0_3", 0x34, 32, [
      Field<"PRO_DRAM0_ILG_CLR", 0, 1, ReadWrite, "The clear signal for DBUS0 access interrupt.">,
      Field<"PRO_DRAM0_ILG_EN", 1, 1, ReadWrite, "The enable signal for DBUS0 access interrupt.">,
      Field<"PRO_DRAM0_ILG_INTR", 2, 1, Read, "DBUS0 access interrupt signal.">,
    ], "DBUS permission control register 3.">,
    Register<"PRO_DRAM0_4", 0x38, 32, [
      Field<"PRO_DRAM0_ILG_ST", 0, 26, Read, "Record the illegitimate information of DBUS. [25:6]: store the bits [21:2] of DBUS address. [5]: 1 means atomic access, 0 means nonatomic access. [4]: 1 means write operation, 0 means read operation. [3:0]: DBUS0 bus byte enables.">,
    ], "DBUS status register.">,
    Register<"PRO_DPORT_0", 0x3c, 32, [
      Field<"PRO_DPORT_LOCK", 0, 1, ReadWrite, "Lock register. Setting to 1 locks PeriBus1 permission control registers.">,
    ], "PeriBus1 permission control register 0.">,
    Register<"PRO_DPORT_1", 0x40, 32, [
      Field<"PRO_DPORT_APB_PERIPHERAL_FORBID", 0, 1, ReadWrite, "Setting to 1 denies PeriBus1 bus???s access to APB peripheral.">,
      Field<"PRO_DPORT_RTCSLOW_SPLTADDR", 1, 11, ReadWrite, "Configure the split address of RTC FAST for PeriBus1 access.">,
      Field<"PRO_DPORT_RTCSLOW_L_R", 12, 1, ReadWrite, "Setting to 1 grants PeriBus1 permission to read RTC FAST low address region.">,
      Field<"PRO_DPORT_RTCSLOW_L_W", 13, 1, ReadWrite, "Setting to 1 grants PeriBus1 permission to write RTC FAST low address region.">,
      Field<"PRO_DPORT_RTCSLOW_H_R", 14, 1, ReadWrite, "Setting to 1 grants PeriBus1 permission to read RTC FAST high address region.">,
      Field<"PRO_DPORT_RTCSLOW_H_W", 15, 1, ReadWrite, "Setting to 1 grants PeriBus1 permission to write RTC FAST high address region.">,
      Field<"PRO_DPORT_RESERVE_FIFO_VALID", 16, 4, ReadWrite, "Configure whether to enable read protection for user-configured FIFO address.">,
    ], "PeriBus1 permission control register 1.">,
    Register<"PRO_DPORT_2", 0x44, 32, [
      Field<"PRO_DPORT_RESERVE_FIFO_0", 0, 18, ReadWrite, "Configure read-protection address 0.">,
    ], "PeriBus1 permission control register 2.">,
    Register<"PRO_DPORT_3", 0x48, 32, [
      Field<"PRO_DPORT_RESERVE_FIFO_1", 0, 18, ReadWrite, "Configure read-protection address 1.">,
    ], "PeriBus1 permission control register 3.">,
    Register<"PRO_DPORT_4", 0x4c, 32, [
      Field<"PRO_DPORT_RESERVE_FIFO_2", 0, 18, ReadWrite, "Configure read-protection address 2.">,
    ], "PeriBus1 permission control register 4.">,
    Register<"PRO_DPORT_5", 0x50, 32, [
      Field<"PRO_DPORT_RESERVE_FIFO_3", 0, 18, ReadWrite, "Configure read-protection address 3.">,
    ], "PeriBus1 permission control register 5.">,
    Register<"PRO_DPORT_6", 0x54, 32, [
      Field<"PRO_DPORT_ILG_CLR", 0, 1, ReadWrite, "The clear signal for PeriBus1 access interrupt.">,
      Field<"PRO_DPORT_ILG_EN", 1, 1, ReadWrite, "The enable signal for PeriBus1 access interrupt.">,
      Field<"PRO_DPORT_ILG_INTR", 2, 1, Read, "PeriBus1 access interrupt signal.">,
    ], "PeriBus1 permission control register 6.">,
    Register<"PRO_DPORT_7", 0x58, 32, [
      Field<"PRO_DPORT_ILG_ST", 0, 26, Read, "Record the illegitimate information of PeriBus1. [25:6]: store the bits [21:2] of PeriBus1 address. [5]: 1 means atomic access, 0 means nonatomic access. [4]: if bits [31:22] of PeriBus1 address are 0xfd, then the bit value is 1, otherwise it is 0. [3:0]: PeriBus1 byte enables.">,
    ], "PeriBus1 status register.">,
    Register<"PRO_AHB_0", 0x5c, 32, [
      Field<"PRO_AHB_LOCK", 0, 1, ReadWrite, "Lock register. Setting to 1 locks PeriBus2 permission control registers.">,
    ], "PeriBus2 permission control register 0.">,
    Register<"PRO_AHB_1", 0x60, 32, [
      Field<"PRO_AHB_RTCSLOW_0_SPLTADDR", 0, 11, ReadWrite, "Configure the split address of RTCSlow_0 for PeriBus2 access.">,
      Field<"PRO_AHB_RTCSLOW_0_L_F", 11, 1, ReadWrite, "Setting to 1 grants PeriBus2 permission to fetch RTCSlow_0 low address region.">,
      Field<"PRO_AHB_RTCSLOW_0_L_R", 12, 1, ReadWrite, "Setting to 1 grants PeriBus2 permission to read RTCSlow_0 low address region.">,
      Field<"PRO_AHB_RTCSLOW_0_L_W", 13, 1, ReadWrite, "Setting to 1 grants PeriBus2 permission to write RTCSlow_0 low address region.">,
      Field<"PRO_AHB_RTCSLOW_0_H_F", 14, 1, ReadWrite, "Setting to 1 grants PeriBus2 permission to fetch RTCSlow_0 high address region.">,
      Field<"PRO_AHB_RTCSLOW_0_H_R", 15, 1, ReadWrite, "Setting to 1 grants PeriBus2 permission to read RTCSlow_0 high address region.">,
      Field<"PRO_AHB_RTCSLOW_0_H_W", 16, 1, ReadWrite, "Setting to 1 grants PeriBus2 permission to write RTCSlow_0 high address region.">,
    ], "PeriBus2 permission control register 1.">,
    Register<"PRO_AHB_2", 0x64, 32, [
      Field<"PRO_AHB_RTCSLOW_1_SPLTADDR", 0, 11, ReadWrite, "Configure the split address of RTCSlow_1 for PeriBus2 access.">,
      Field<"PRO_AHB_RTCSLOW_1_L_F", 11, 1, ReadWrite, "Setting to 1 grants PeriBus2 permission to fetch RTCSlow_1 low address region.">,
      Field<"PRO_AHB_RTCSLOW_1_L_R", 12, 1, ReadWrite, "Setting to 1 grants PeriBus2 permission to read RTCSlow_1 low address region.">,
      Field<"PRO_AHB_RTCSLOW_1_L_W", 13, 1, ReadWrite, "Setting to 1 grants PeriBus2 permission to write RTCSlow_1 low address region.">,
      Field<"PRO_AHB_RTCSLOW_1_H_F", 14, 1, ReadWrite, "Setting to 1 grants PeriBus2 permission to fetch RTCSlow_1 high address region.">,
      Field<"PRO_AHB_RTCSLOW_1_H_R", 15, 1, ReadWrite, "Setting to 1 grants PeriBus2 permission to read RTCSlow_1 high address region.">,
      Field<"PRO_AHB_RTCSLOW_1_H_W", 16, 1, ReadWrite, "Setting to 1 grants PeriBus2 permission to write RTCSlow_1 high address region.">,
    ], "PeriBus2 permission control register 2.">,
    Register<"PRO_AHB_3", 0x68, 32, [
      Field<"PRO_AHB_ILG_CLR", 0, 1, ReadWrite, "The clear signal for PeriBus2 access interrupt.">,
      Field<"PRO_AHB_ILG_EN", 1, 1, ReadWrite, "The enable signal for PeriBus2 access interrupt.">,
      Field<"PRO_AHB_ILG_INTR", 2, 1, Read, "PeriBus2 access interrupt signal.">,
    ], "PeriBus2 permission control register 3.">,
    Register<"PRO_AHB_4", 0x6c, 32, [
      Field<"PRO_AHB_ILG_ST", 0, 32, Read, "Record the illegitimate information of PeriBus2. [31:2]: store the bits [31:2] of PeriBus2 address. [1]: 1 means data access, 0 means instruction access. [0]: 1 means write operation, 0 means read operation.">,
    ], "PeriBus2 status register.">,
    Register<"PRO_TRACE_0", 0x70, 32, [
      Field<"PRO_TRACE_LOCK", 0, 1, ReadWrite, "Lock register. Setting to 1 locks trace function permission control registers.">,
    ], "Trace memory permission control register 0.">,
    Register<"PRO_TRACE_1", 0x74, 32, [
      Field<"PRO_TRACE_DISABLE", 0, 1, ReadWrite, "Setting to 1 disables the trace memory function.">,
    ], "Trace memory permission control register 1.">,
    Register<"PRO_CACHE_0", 0x78, 32, [
      Field<"PRO_CACHE_LOCK", 0, 1, ReadWrite, "Lock register. Setting to 1 locks cache permission control registers.">,
    ], "Cache permission control register 0.">,
    Register<"PRO_CACHE_1", 0x7c, 32, [
      Field<"PRO_CACHE_CONNECT", 0, 16, ReadWrite, "Configure which SRAM Block will be occupied by Icache or Dcache.">,
    ], "Cache permission control register 1.">,
    Register<"PRO_CACHE_2", 0x80, 32, [
      Field<"PRO_CACHE_ILG_CLR", 0, 1, ReadWrite, "The clear signal for cache access interrupt.">,
      Field<"PRO_CACHE_ILG_EN", 1, 1, ReadWrite, "The enable signal for cache access interrupt.">,
      Field<"PRO_CACHE_ILG_INTR", 2, 1, Read, "Cache access interrupt signal.">,
    ], "Cache permission control register 2.">,
    Register<"PRO_CACHE_3", 0x84, 32, [
      Field<"PRO_CACHE_ILG_ST_I", 0, 17, Read, "Record the illegitimate information of ICache to access memory. [16]: access enable, active low. [15:4]: store the bits [11:0] of address. [3:0]: Icache bus write byte enables, active low.">,
    ], "Icache status register.">,
    Register<"PRO_CACHE_4", 0x88, 32, [
      Field<"PRO_CACHE_ILG_ST_D", 0, 17, Read, "Record the illegitimate information of Dcache to access memory. [16]: access enable, active low. [15:4]: store the bits [11:0] of address. [3:0]: Dcache bus write byte enables, active low.">,
    ], "Dcache status register.">,
    Register<"DMA_APB_I_0", 0x8c, 32, [
      Field<"DMA_APB_I_LOCK", 0, 1, ReadWrite, "Lock register. Setting to 1 locks internal DMA permission control registers.">,
    ], "Internal DMA permission control register 0.">,
    Register<"DMA_APB_I_1", 0x90, 32, [
      Field<"DMA_APB_I_SRAM_0_R", 0, 1, ReadWrite, "Setting to 1 grants internal DMA permission to read SRAM Block 0.">,
      Field<"DMA_APB_I_SRAM_0_W", 1, 1, ReadWrite, "Setting to 1 grants internal DMA permission to write SRAM Block 0.">,
      Field<"DMA_APB_I_SRAM_1_R", 2, 1, ReadWrite, "Setting to 1 grants internal DMA permission to read SRAM Block 1.">,
      Field<"DMA_APB_I_SRAM_1_W", 3, 1, ReadWrite, "Setting to 1 grants internal DMA permission to write SRAM Block 1.">,
      Field<"DMA_APB_I_SRAM_2_R", 4, 1, ReadWrite, "Setting to 1 grants internal DMA permission to read SRAM Block 2.">,
      Field<"DMA_APB_I_SRAM_2_W", 5, 1, ReadWrite, "Setting to 1 grants internal DMA permission to write SRAM Block 2.">,
      Field<"DMA_APB_I_SRAM_3_R", 6, 1, ReadWrite, "Setting to 1 grants internal DMA permission to read SRAM Block 3.">,
      Field<"DMA_APB_I_SRAM_3_W", 7, 1, ReadWrite, "Setting to 1 grants internal DMA permission to write SRAM Block 3.">,
      Field<"DMA_APB_I_SRAM_4_SPLTADDR", 8, 17, ReadWrite, "Configure the split address of SRAM Block 4-21 for internal DMA access.">,
      Field<"DMA_APB_I_SRAM_4_L_R", 25, 1, ReadWrite, "Setting to 1 grants internal DMA permission to read SRAM Block 4-21 low address region.">,
      Field<"DMA_APB_I_SRAM_4_L_W", 26, 1, ReadWrite, "Setting to 1 grants internal DMA permission to write SRAM Block 4-21 low address region.">,
      Field<"DMA_APB_I_SRAM_4_H_R", 27, 1, ReadWrite, "Setting to 1 grants internal DMA permission to read SRAM Block 4-21 high address region.">,
      Field<"DMA_APB_I_SRAM_4_H_W", 28, 1, ReadWrite, "Setting to 1 grants internal DMA permission to write SRAM Block 4-21 high address region.">,
    ], "Internal DMA permission control register 1.">,
    Register<"DMA_APB_I_2", 0x94, 32, [
      Field<"DMA_APB_I_ILG_CLR", 0, 1, ReadWrite, "The clear signal for internal DMA access interrupt.">,
      Field<"DMA_APB_I_ILG_EN", 1, 1, ReadWrite, "The enable signal for internal DMA access interrupt.">,
      Field<"DMA_APB_I_ILG_INTR", 2, 1, Read, "Internal DMA access interrupt signal.">,
    ], "Internal DMA permission control register 2.">,
    Register<"DMA_APB_I_3", 0x98, 32, [
      Field<"DMA_APB_I_ILG_ST", 0, 23, Read, "Record the illegitimate information of Internal DMA. [22:6]: store the bits [18:2] of address. [5]: if bits [31:19] of address are 0x7ff, then the bit value is 1, otherwise it is 0. [4]: 1 means write operation, 0 means read operation. [3:0]: Internal DMA bus byte enables.">,
    ], "Internal DMA status register.">,
    Register<"DMA_RX_I_0", 0x9c, 32, [
      Field<"DMA_RX_I_LOCK", 0, 1, ReadWrite, "Lock register. Setting to 1 locks RX Copy DMA permission control registers.">,
    ], "RX Copy DMA permission control register 0.">,
    Register<"DMA_RX_I_1", 0xa0, 32, [
      Field<"DMA_RX_I_SRAM_0_R", 0, 1, ReadWrite, "Setting to 1 grants RX Copy DMA permission to read SRAM Block 0.">,
      Field<"DMA_RX_I_SRAM_0_W", 1, 1, ReadWrite, "Setting to 1 grants RX Copy DMA permission to write SRAM Block 0.">,
      Field<"DMA_RX_I_SRAM_1_R", 2, 1, ReadWrite, "Setting to 1 grants RX Copy DMA permission to read SRAM Block 1.">,
      Field<"DMA_RX_I_SRAM_1_W", 3, 1, ReadWrite, "Setting to 1 grants RX Copy DMA permission to write SRAM Block 1.">,
      Field<"DMA_RX_I_SRAM_2_R", 4, 1, ReadWrite, "Setting to 1 grants RX Copy DMA permission to read SRAM Block 2.">,
      Field<"DMA_RX_I_SRAM_2_W", 5, 1, ReadWrite, "Setting to 1 grants RX Copy DMA permission to write SRAM Block 2.">,
      Field<"DMA_RX_I_SRAM_3_R", 6, 1, ReadWrite, "Setting to 1 grants RX Copy DMA permission to read SRAM Block 3.">,
      Field<"DMA_RX_I_SRAM_3_W", 7, 1, ReadWrite, "Setting to 1 grants RX Copy DMA permission to write SRAM Block 3.">,
      Field<"DMA_RX_I_SRAM_4_SPLTADDR", 8, 17, ReadWrite, "Configure the split address of SRAM Block 4-21 for RX Copy DMA access.">,
      Field<"DMA_RX_I_SRAM_4_L_R", 25, 1, ReadWrite, "Setting to 1 grants RX Copy DMA permission to read SRAM Block 4-21 low address region.">,
      Field<"DMA_RX_I_SRAM_4_L_W", 26, 1, ReadWrite, "Setting to 1 grants RX Copy DMA permission to write SRAM Block 4-21 low address region.">,
      Field<"DMA_RX_I_SRAM_4_H_R", 27, 1, ReadWrite, "Setting to 1 grants RX Copy DMA permission to read SRAM Block 4-21 high address region.">,
      Field<"DMA_RX_I_SRAM_4_H_W", 28, 1, ReadWrite, "Setting to 1 grants RX Copy DMA permission to write SRAM Block 4~21 high address region.">,
    ], "RX Copy DMA permission control register 1.">,
    Register<"DMA_RX_I_2", 0xa4, 32, [
      Field<"DMA_RX_I_ILG_CLR", 0, 1, ReadWrite, "The clear signal for RX Copy DMA access interrupt.">,
      Field<"DMA_RX_I_ILG_EN", 1, 1, ReadWrite, "The enable signal for RX Copy DMA access interrupt.">,
      Field<"DMA_RX_I_ILG_INTR", 2, 1, Read, "RX Copy DMA access interrupt signal.">,
    ], "RX Copy DMA permission control register 2.">,
    Register<"DMA_RX_I_3", 0xa8, 32, [
      Field<"DMA_RX_I_ILG_ST", 0, 23, Read, "Record the illegitimate information of RX Copy DMA. [22:6]: store the bits [18:2] of address. [5]: if bits [31:19] of address are 0x7ff, then the bit value is 1, otherwise it is 0. [4]: 1 means write operation, 0 means read operation. [3:0]: RX Copy DMA bus byte enables.">,
    ], "RX Copy DMA status register.">,
    Register<"DMA_TX_I_0", 0xac, 32, [
      Field<"DMA_TX_I_LOCK", 0, 1, ReadWrite, "Lock register. Setting to 1 locks TX Copy DMA permission control registers.">,
    ], "TX Copy DMA permission control register 0.">,
    Register<"DMA_TX_I_1", 0xb0, 32, [
      Field<"DMA_TX_I_SRAM_0_R", 0, 1, ReadWrite, "Setting to 1 grants TX Copy DMA permission to read SRAM Block 0.">,
      Field<"DMA_TX_I_SRAM_0_W", 1, 1, ReadWrite, "Setting to 1 grants TX Copy DMA permission to write SRAM Block 0.">,
      Field<"DMA_TX_I_SRAM_1_R", 2, 1, ReadWrite, "Setting to 1 grants TX Copy DMA permission to read SRAM Block 1.">,
      Field<"DMA_TX_I_SRAM_1_W", 3, 1, ReadWrite, "Setting to 1 grants TX Copy DMA permission to write SRAM Block 1.">,
      Field<"DMA_TX_I_SRAM_2_R", 4, 1, ReadWrite, "Setting to 1 grants TX Copy DMA permission to read SRAM Block 2.">,
      Field<"DMA_TX_I_SRAM_2_W", 5, 1, ReadWrite, "Setting to 1 grants TX Copy DMA permission to write SRAM Block 2.">,
      Field<"DMA_TX_I_SRAM_3_R", 6, 1, ReadWrite, "Setting to 1 grants TX Copy DMA permission to read SRAM Block 3.">,
      Field<"DMA_TX_I_SRAM_3_W", 7, 1, ReadWrite, "Setting to 1 grants TX Copy DMA permission to write SRAM Block 3.">,
      Field<"DMA_TX_I_SRAM_4_SPLTADDR", 8, 17, ReadWrite, "Configure the split address of SRAM Block 4-21 for TX Copy DMA access.">,
      Field<"DMA_TX_I_SRAM_4_L_R", 25, 1, ReadWrite, "Setting to 1 grants TX Copy DMA permission to read SRAM Block 4-21 low address region.">,
      Field<"DMA_TX_I_SRAM_4_L_W", 26, 1, ReadWrite, "Setting to 1 grants TX Copy DMA permission to write SRAM Block 4-21 low address region.">,
      Field<"DMA_TX_I_SRAM_4_H_R", 27, 1, ReadWrite, "Setting to 1 grants TX Copy DMA permission to read SRAM Block 4-21 high address region.">,
      Field<"DMA_TX_I_SRAM_4_H_W", 28, 1, ReadWrite, "Setting to 1 grants TX Copy DMA permission to write SRAM Block 4-21 high address region.">,
    ], "TX Copy DMA permission control register 1.">,
    Register<"DMA_TX_I_2", 0xb4, 32, [
      Field<"DMA_TX_I_ILG_CLR", 0, 1, ReadWrite, "The clear signal for TX Copy DMA access interrupt.">,
      Field<"DMA_TX_I_ILG_EN", 1, 1, ReadWrite, "The enable signal for TX Copy DMA access interrupt.">,
      Field<"DMA_TX_I_ILG_INTR", 2, 1, Read, "TX Copy DMA access interrupt signal.">,
    ], "TX Copy DMA permission control register 2.">,
    Register<"DMA_TX_I_3", 0xb8, 32, [
      Field<"DMA_TX_I_ILG_ST", 0, 23, Read, "Record the illegitimate information of TX Copy DMA. [22:6]: store the bits [18:2] of address. [5]: if bits [31:19] of address are 0x7ff, then the bit value is 1, otherwise it is 0. [4]: 1 means write operation, 0 means read operation. [3:0]: TX Copy DMA bus byte enables.">,
    ], "TX Copy DMA status register.">,
    Register<"PRO_BOOT_LOCATION_0", 0xbc, 32, [
      Field<"PRO_BOOT_LOCATION_LOCK", 0, 1, ReadWrite, "Lock register. Setting to 1 locks boot remap permission control registers.">,
    ], "Boot permission control register 0.">,
    Register<"PRO_BOOT_LOCATION_1", 0xc0, 32, [
      Field<"PRO_BOOT_REMAP", 0, 1, ReadWrite, "If set to 1, enable boot remap function.">,
    ], "Boot permission control register 1.">,
    Register<"CACHE_SOURCE_0", 0xc4, 32, [
      Field<"CACHE_SOURCE_LOCK", 0, 1, ReadWrite, "Lock register. Setting to 1 locks cache access permission control registers.">,
    ], "Cache access permission control register 0.">,
    Register<"CACHE_SOURCE_1", 0xc8, 32, [
      Field<"PRO_CACHE_I_SOURCE_PRO_IRAM1", 0, 1, ReadWrite, "xx">,
      Field<"PRO_CACHE_I_SOURCE_PRO_IROM0", 1, 1, ReadWrite, "xx">,
      Field<"PRO_CACHE_I_SOURCE_PRO_DROM0", 2, 1, ReadWrite, "xx">,
      Field<"PRO_CACHE_D_SOURCE_PRO_DRAM0", 3, 1, ReadWrite, "xx">,
      Field<"PRO_CACHE_D_SOURCE_PRO_DPORT", 4, 1, ReadWrite, "xx">,
      Field<"PRO_CACHE_D_SOURCE_PRO_DROM0", 5, 1, ReadWrite, "xx">,
    ], "Cache access permission control register 1.">,
    Register<"APB_PERIPHERAL_0", 0xcc, 32, [
      Field<"APB_PERIPHERAL_LOCK", 0, 1, ReadWrite, "Lock register. Setting to 1 locks TX Copy DMA permission control registers.">,
    ], "Peripheral access permission control register 0.">,
    Register<"APB_PERIPHERAL_1", 0xd0, 32, [
      Field<"APB_PERIPHERAL_SPLIT_BURST", 0, 1, ReadWrite, "Setting to 1 splits the data phase of the last access and the address phase of following access.">,
    ], "Peripheral access permission control register 1.">,
    Register<"OCCUPY_0", 0xd4, 32, [
      Field<"OCCUPY_LOCK", 0, 1, ReadWrite, "Lock register. Setting to 1 locks occupy permission control registers.">,
    ], "Occupy permission control register 0.">,
    Register<"OCCUPY_1", 0xd8, 32, [
      Field<"OCCUPY_CACHE", 0, 4, ReadWrite, "Configure whether SRAM Block 0-3 is used as cache memory.">,
    ], "Occupy permission control register 1.">,
    Register<"OCCUPY_2", 0xdc, 32, [
      Field<"OCCUPY_MAC_DUMP", 0, 4, ReadWrite, "Configure whether SRAM Block 18-21 is used as mac dump.">,
    ], "Occupy permission control register 2.">,
    Register<"OCCUPY_3", 0xe0, 32, [
      Field<"OCCUPY_PRO_TRACE", 0, 18, ReadWrite, "Configure one block of SRAM Block 4-21 is used as trace memory.">,
    ], "Occupy permission control register 3.">,
    Register<"CACHE_TAG_ACCESS_0", 0xe4, 32, [
      Field<"CACHE_TAG_ACCESS_LOCK", 0, 1, ReadWrite, "Lock register. Setting to 1 locks cache tag permission control registers.">,
    ], "Cache tag permission control register 0.">,
    Register<"CACHE_TAG_ACCESS_1", 0xe8, 32, [
      Field<"PRO_I_TAG_RD_ACS", 0, 1, ReadWrite, "Setting to 1 permits read access to Icache tag memory.">,
      Field<"PRO_I_TAG_WR_ACS", 1, 1, ReadWrite, "Setting to 1 permits write access to Icache tag memory.">,
      Field<"PRO_D_TAG_RD_ACS", 2, 1, ReadWrite, "Setting to 1 permits read access to Dcache tag memory.">,
      Field<"PRO_D_TAG_WR_ACS", 3, 1, ReadWrite, "Setting to 1 permits write access to Dcache tag memory.">,
    ], "Cache tag permission control register 1.">,
    Register<"CACHE_MMU_ACCESS_0", 0xec, 32, [
      Field<"CACHE_MMU_ACCESS_LOCK", 0, 1, ReadWrite, "Lock register. Setting to 1 locks cache MMU permission control registers.">,
    ], "Cache MMU permission control register 0.">,
    Register<"CACHE_MMU_ACCESS_1", 0xf0, 32, [
      Field<"PRO_MMU_RD_ACS", 0, 1, ReadWrite, "Setting to 1 permits read access to MMU memory.">,
      Field<"PRO_MMU_WR_ACS", 1, 1, ReadWrite, "Setting to 1 permits write access to MMU memory.">,
    ], "Cache MMU permission control register 1.">,
    Register<"APB_PERIPHERAL_INTR", 0xf4, 32, [
      Field<"APB_PERI_BYTE_ERROR_CLR", 0, 1, ReadWrite, "The clear signal for APB peripheral interrupt.">,
      Field<"APB_PERI_BYTE_ERROR_EN", 1, 1, ReadWrite, "The enable signal for APB peripheral access interrupt.">,
      Field<"APB_PERI_BYTE_ERROR_INTR", 2, 1, Read, "APB peripheral access interrupt signal.">,
    ], "PeribBus2 permission control register.">,
    Register<"APB_PERIPHERAL_STATUS", 0xf8, 32, [
      Field<"APB_PERI_BYTE_ERROR_ADDR", 0, 32, Read, "Record the illegitimate address of APB peripheral.">,
    ], "PeribBus2 peripheral access status register.">,
    Register<"CPU_PERIPHERAL_INTR", 0xfc, 32, [
      Field<"CPU_PERI_BYTE_ERROR_CLR", 0, 1, ReadWrite, "The clear signal for CPU peripheral access interrupt.">,
      Field<"CPU_PERI_BYTE_ERROR_EN", 1, 1, ReadWrite, "The enable signal for CPU peripheral access interrupt.">,
      Field<"CPU_PERI_BYTE_ERROR_INTR", 2, 1, Read, "CPU peripheral access interrupt signal.">,
    ], "PeribBus1 permission control register.">,
    Register<"CPU_PERIPHERAL_STATUS", 0x100, 32, [
      Field<"CPU_PERI_BYTE_ERROR_ADDR", 0, 32, Read, "Record the illegitimate address of CPU peripheral.">,
    ], "PeribBus1 peripheral access status register.">,
    Register<"CLOCK_GATE", 0x104, 32, [
      Field<"CLK_EN", 0, 1, ReadWrite, "Enable the clock of permission control module when set to 1.">,
    ], "Clock gate register of permission control.">,
    Register<"DATE", 0xffc, 32, [
      Field<"DATE", 0, 28, ReadWrite, "Version control register.">,
    ], "Version control register.">,
  ];
}

class PMSInstance<string Name, int Base> : PeripheralInstance<Name, Base, PMSPeripheral>;
def PMS : PMSInstance<"PMS", 0x3f4c1000>;

#endif // _PERIPHERALS_PMS_TD
