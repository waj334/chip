#ifndef _PERIPHERALS_ASSIST_DEBUG_TD
#define _PERIPHERALS_ASSIST_DEBUG_TD

include "base.td"

def ASSIST_DEBUGPeripheral : PeripheralType<"ASSIST_DEBUG", "Debug Assist"> {
  let accessWidth = 32;
  let registers = [
    Register<"CORE_0_MONTR_ENA", 0x0, 32, [
      Field<"CORE_0_AREA_DRAM0_0_RD_ENA", 0, 1, ReadWrite, "reg_core_0_area_dram0_0_rd_ena">,
      Field<"CORE_0_AREA_DRAM0_0_WR_ENA", 1, 1, ReadWrite, "reg_core_0_area_dram0_0_wr_ena">,
      Field<"CORE_0_AREA_DRAM0_1_RD_ENA", 2, 1, ReadWrite, "reg_core_0_area_dram0_1_rd_ena">,
      Field<"CORE_0_AREA_DRAM0_1_WR_ENA", 3, 1, ReadWrite, "reg_core_0_area_dram0_1_wr_ena">,
      Field<"CORE_0_AREA_PIF_0_RD_ENA", 4, 1, ReadWrite, "reg_core_0_area_pif_0_rd_ena">,
      Field<"CORE_0_AREA_PIF_0_WR_ENA", 5, 1, ReadWrite, "reg_core_0_area_pif_0_wr_ena">,
      Field<"CORE_0_AREA_PIF_1_RD_ENA", 6, 1, ReadWrite, "reg_core_0_area_pif_1_rd_ena">,
      Field<"CORE_0_AREA_PIF_1_WR_ENA", 7, 1, ReadWrite, "reg_core_0_area_pif_1_wr_ena">,
      Field<"CORE_0_SP_SPILL_MIN_ENA", 8, 1, ReadWrite, "reg_core_0_sp_spill_min_ena">,
      Field<"CORE_0_SP_SPILL_MAX_ENA", 9, 1, ReadWrite, "reg_core_0_sp_spill_max_ena">,
      Field<"CORE_0_IRAM0_EXCEPTION_MONITOR_ENA", 10, 1, ReadWrite, "reg_core_0_iram0_exception_monitor_ena">,
      Field<"CORE_0_DRAM0_EXCEPTION_MONITOR_ENA", 11, 1, ReadWrite, "reg_core_0_dram0_exception_monitor_ena">,
    ], "ASSIST_DEBUG_C0RE_0_MONTR_ENA_REG">,
    Register<"CORE_0_INTR_RAW", 0x4, 32, [
      Field<"CORE_0_AREA_DRAM0_0_RD_RAW", 0, 1, Read, "reg_core_0_area_dram0_0_rd_raw">,
      Field<"CORE_0_AREA_DRAM0_0_WR_RAW", 1, 1, Read, "reg_core_0_area_dram0_0_wr_raw">,
      Field<"CORE_0_AREA_DRAM0_1_RD_RAW", 2, 1, Read, "reg_core_0_area_dram0_1_rd_raw">,
      Field<"CORE_0_AREA_DRAM0_1_WR_RAW", 3, 1, Read, "reg_core_0_area_dram0_1_wr_raw">,
      Field<"CORE_0_AREA_PIF_0_RD_RAW", 4, 1, Read, "reg_core_0_area_pif_0_rd_raw">,
      Field<"CORE_0_AREA_PIF_0_WR_RAW", 5, 1, Read, "reg_core_0_area_pif_0_wr_raw">,
      Field<"CORE_0_AREA_PIF_1_RD_RAW", 6, 1, Read, "reg_core_0_area_pif_1_rd_raw">,
      Field<"CORE_0_AREA_PIF_1_WR_RAW", 7, 1, Read, "reg_core_0_area_pif_1_wr_raw">,
      Field<"CORE_0_SP_SPILL_MIN_RAW", 8, 1, Read, "reg_core_0_sp_spill_min_raw">,
      Field<"CORE_0_SP_SPILL_MAX_RAW", 9, 1, Read, "reg_core_0_sp_spill_max_raw">,
      Field<"CORE_0_IRAM0_EXCEPTION_MONITOR_RAW", 10, 1, Read, "reg_core_0_iram0_exception_monitor_raw">,
      Field<"CORE_0_DRAM0_EXCEPTION_MONITOR_RAW", 11, 1, Read, "reg_core_0_dram0_exception_monitor_raw">,
    ], "ASSIST_DEBUG_CORE_0_INTR_RAW_REG">,
    Register<"CORE_0_INTR_ENA", 0x8, 32, [
      Field<"CORE_0_AREA_DRAM0_0_RD_INTR_ENA", 0, 1, ReadWrite, "reg_core_0_area_dram0_0_rd_intr_ena">,
      Field<"CORE_0_AREA_DRAM0_0_WR_INTR_ENA", 1, 1, ReadWrite, "reg_core_0_area_dram0_0_wr_intr_ena">,
      Field<"CORE_0_AREA_DRAM0_1_RD_INTR_ENA", 2, 1, ReadWrite, "reg_core_0_area_dram0_1_rd_intr_ena">,
      Field<"CORE_0_AREA_DRAM0_1_WR_INTR_ENA", 3, 1, ReadWrite, "reg_core_0_area_dram0_1_wr_intr_ena">,
      Field<"CORE_0_AREA_PIF_0_RD_INTR_ENA", 4, 1, ReadWrite, "reg_core_0_area_pif_0_rd_intr_ena">,
      Field<"CORE_0_AREA_PIF_0_WR_INTR_ENA", 5, 1, ReadWrite, "reg_core_0_area_pif_0_wr_intr_ena">,
      Field<"CORE_0_AREA_PIF_1_RD_INTR_ENA", 6, 1, ReadWrite, "reg_core_0_area_pif_1_rd_intr_ena">,
      Field<"CORE_0_AREA_PIF_1_WR_INTR_ENA", 7, 1, ReadWrite, "reg_core_0_area_pif_1_wr_intr_ena">,
      Field<"CORE_0_SP_SPILL_MIN_INTR_ENA", 8, 1, ReadWrite, "reg_core_0_sp_spill_min_intr_ena">,
      Field<"CORE_0_SP_SPILL_MAX_INTR_ENA", 9, 1, ReadWrite, "reg_core_0_sp_spill_max_intr_ena">,
      Field<"CORE_0_IRAM0_EXCEPTION_MONITOR_RLS", 10, 1, ReadWrite, "reg_core_0_iram0_exception_monitor_ena">,
      Field<"CORE_0_DRAM0_EXCEPTION_MONITOR_RLS", 11, 1, ReadWrite, "reg_core_0_dram0_exception_monitor_ena">,
    ], "ASSIST_DEBUG_CORE_0_INTR_ENA_REG">,
    Register<"CORE_0_INTR_CLR", 0xc, 32, [
      Field<"CORE_0_AREA_DRAM0_0_RD_CLR", 0, 1, ReadWrite, "reg_core_0_area_dram0_0_rd_clr">,
      Field<"CORE_0_AREA_DRAM0_0_WR_CLR", 1, 1, ReadWrite, "reg_core_0_area_dram0_0_wr_clr">,
      Field<"CORE_0_AREA_DRAM0_1_RD_CLR", 2, 1, ReadWrite, "reg_core_0_area_dram0_1_rd_clr">,
      Field<"CORE_0_AREA_DRAM0_1_WR_CLR", 3, 1, ReadWrite, "reg_core_0_area_dram0_1_wr_clr">,
      Field<"CORE_0_AREA_PIF_0_RD_CLR", 4, 1, ReadWrite, "reg_core_0_area_pif_0_rd_clr">,
      Field<"CORE_0_AREA_PIF_0_WR_CLR", 5, 1, ReadWrite, "reg_core_0_area_pif_0_wr_clr">,
      Field<"CORE_0_AREA_PIF_1_RD_CLR", 6, 1, ReadWrite, "reg_core_0_area_pif_1_rd_clr">,
      Field<"CORE_0_AREA_PIF_1_WR_CLR", 7, 1, ReadWrite, "reg_core_0_area_pif_1_wr_clr">,
      Field<"CORE_0_SP_SPILL_MIN_CLR", 8, 1, ReadWrite, "reg_core_0_sp_spill_min_clr">,
      Field<"CORE_0_SP_SPILL_MAX_CLR", 9, 1, ReadWrite, "reg_core_0_sp_spill_max_clr">,
      Field<"CORE_0_IRAM0_EXCEPTION_MONITOR_CLR", 10, 1, ReadWrite, "reg_core_0_iram0_exception_monitor_clr">,
      Field<"CORE_0_DRAM0_EXCEPTION_MONITOR_CLR", 11, 1, ReadWrite, "reg_core_0_dram0_exception_monitor_clr">,
    ], "ASSIST_DEBUG_CORE_0_INTR_CLR_REG">,
    Register<"CORE_0_AREA_DRAM0_0_MIN", 0x10, 32, [
      Field<"CORE_0_AREA_DRAM0_0_MIN", 0, 32, ReadWrite, "reg_core_0_area_dram0_0_min">,
    ], "ASSIST_DEBUG_CORE_0_AREA_DRAM0_0_MIN_REG">,
    Register<"CORE_0_AREA_DRAM0_0_MAX", 0x14, 32, [
      Field<"CORE_0_AREA_DRAM0_0_MAX", 0, 32, ReadWrite, "reg_core_0_area_dram0_0_max">,
    ], "ASSIST_DEBUG_CORE_0_AREA_DRAM0_0_MAX_REG">,
    Register<"CORE_0_AREA_DRAM0_1_MIN", 0x18, 32, [
      Field<"CORE_0_AREA_DRAM0_1_MIN", 0, 32, ReadWrite, "reg_core_0_area_dram0_1_min">,
    ], "ASSIST_DEBUG_CORE_0_AREA_DRAM0_1_MIN_REG">,
    Register<"CORE_0_AREA_DRAM0_1_MAX", 0x1c, 32, [
      Field<"CORE_0_AREA_DRAM0_1_MAX", 0, 32, ReadWrite, "reg_core_0_area_dram0_1_max">,
    ], "ASSIST_DEBUG_CORE_0_AREA_DRAM0_1_MAX_REG">,
    Register<"CORE_0_AREA_PIF_0_MIN", 0x20, 32, [
      Field<"CORE_0_AREA_PIF_0_MIN", 0, 32, ReadWrite, "reg_core_0_area_pif_0_min">,
    ], "ASSIST_DEBUG_CORE_0_AREA_PIF_0_MIN_REG">,
    Register<"CORE_0_AREA_PIF_0_MAX", 0x24, 32, [
      Field<"CORE_0_AREA_PIF_0_MAX", 0, 32, ReadWrite, "reg_core_0_area_pif_0_max">,
    ], "ASSIST_DEBUG_CORE_0_AREA_PIF_0_MAX_REG">,
    Register<"CORE_0_AREA_PIF_1_MIN", 0x28, 32, [
      Field<"CORE_0_AREA_PIF_1_MIN", 0, 32, ReadWrite, "reg_core_0_area_pif_1_min">,
    ], "ASSIST_DEBUG_CORE_0_AREA_PIF_1_MIN_REG">,
    Register<"CORE_0_AREA_PIF_1_MAX", 0x2c, 32, [
      Field<"CORE_0_AREA_PIF_1_MAX", 0, 32, ReadWrite, "reg_core_0_area_pif_1_max">,
    ], "ASSIST_DEBUG_CORE_0_AREA_PIF_1_MAX_REG">,
    Register<"CORE_0_AREA_PC", 0x30, 32, [
      Field<"CORE_0_AREA_PC", 0, 32, Read, "reg_core_0_area_pc">,
    ], "ASSIST_DEBUG_CORE_0_AREA_PC_REG">,
    Register<"CORE_0_AREA_SP", 0x34, 32, [
      Field<"CORE_0_AREA_SP", 0, 32, Read, "reg_core_0_area_sp">,
    ], "ASSIST_DEBUG_CORE_0_AREA_SP_REG">,
    Register<"CORE_0_SP_MIN", 0x38, 32, [
      Field<"CORE_0_SP_MIN", 0, 32, ReadWrite, "reg_core_0_sp_min">,
    ], "ASSIST_DEBUG_CORE_0_SP_MIN_REG">,
    Register<"CORE_0_SP_MAX", 0x3c, 32, [
      Field<"CORE_0_SP_MAX", 0, 32, ReadWrite, "reg_core_0_sp_max">,
    ], "ASSIST_DEBUG_CORE_0_SP_MAX_REG">,
    Register<"CORE_0_SP_PC", 0x40, 32, [
      Field<"CORE_0_SP_PC", 0, 32, Read, "reg_core_0_sp_pc">,
    ], "ASSIST_DEBUG_CORE_0_SP_PC_REG">,
    Register<"CORE_0_RCD_EN", 0x44, 32, [
      Field<"CORE_0_RCD_RECORDEN", 0, 1, ReadWrite, "reg_core_0_rcd_recorden">,
      Field<"CORE_0_RCD_PDEBUGEN", 1, 1, ReadWrite, "reg_core_0_rcd_pdebugen">,
    ], "ASSIST_DEBUG_CORE_0_RCD_EN_REG">,
    Register<"CORE_0_RCD_PDEBUGPC", 0x48, 32, [
      Field<"CORE_0_RCD_PDEBUGPC", 0, 32, Read, "reg_core_0_rcd_pdebugpc">,
    ], "ASSIST_DEBUG_CORE_0_RCD_PDEBUGPC_REG">,
    Register<"CORE_0_RCD_PDEBUGSP", 0x4c, 32, [
      Field<"CORE_0_RCD_PDEBUGSP", 0, 32, Read, "reg_core_0_rcd_pdebugsp">,
    ], "ASSIST_DEBUG_CORE_0_RCD_PDEBUGSP_REG">,
    Register<"CORE_0_IRAM0_EXCEPTION_MONITOR_0", 0x50, 32, [
      Field<"CORE_0_IRAM0_RECORDING_ADDR_0", 0, 24, Read, "reg_core_0_iram0_recording_addr_0">,
      Field<"CORE_0_IRAM0_RECORDING_WR_0", 24, 1, Read, "reg_core_0_iram0_recording_wr_0">,
      Field<"CORE_0_IRAM0_RECORDING_LOADSTORE_0", 25, 1, Read, "reg_core_0_iram0_recording_loadstore_0">,
    ], "ASSIST_DEBUG_CORE_0_RCD_PDEBUGSP_REG">,
    Register<"CORE_0_IRAM0_EXCEPTION_MONITOR_1", 0x54, 32, [
      Field<"CORE_0_IRAM0_RECORDING_ADDR_1", 0, 24, Read, "reg_core_0_iram0_recording_addr_1">,
      Field<"CORE_0_IRAM0_RECORDING_WR_1", 24, 1, Read, "reg_core_0_iram0_recording_wr_1">,
      Field<"CORE_0_IRAM0_RECORDING_LOADSTORE_1", 25, 1, Read, "reg_core_0_iram0_recording_loadstore_1">,
    ], "ASSIST_DEBUG_CORE_0_IRAM0_EXCEPTION_MONITOR_1_REG">,
    Register<"CORE_0_DRAM0_EXCEPTION_MONITOR_0", 0x58, 32, [
      Field<"CORE_0_DRAM0_RECORDING_ADDR_0", 0, 24, Read, "reg_core_0_dram0_recording_addr_0">,
      Field<"CORE_0_DRAM0_RECORDING_WR_0", 24, 1, Read, "reg_core_0_dram0_recording_wr_0">,
      Field<"CORE_0_DRAM0_RECORDING_BYTEEN_0", 25, 4, Read, "reg_core_0_dram0_recording_byteen_0">,
    ], "ASSIST_DEBUG_CORE_0_DRAM0_EXCEPTION_MONITOR_0_REG">,
    Register<"CORE_0_DRAM0_EXCEPTION_MONITOR_1", 0x5c, 32, [
      Field<"CORE_0_DRAM0_RECORDING_PC_0", 0, 32, Read, "reg_core_0_dram0_recording_pc_0">,
    ], "ASSIST_DEBUG_CORE_0_DRAM0_EXCEPTION_MONITOR_1_REG">,
    Register<"CORE_0_DRAM0_EXCEPTION_MONITOR_2", 0x60, 32, [
      Field<"CORE_0_DRAM0_RECORDING_ADDR_1", 0, 24, Read, "reg_core_0_dram0_recording_addr_1">,
      Field<"CORE_0_DRAM0_RECORDING_WR_1", 24, 1, Read, "reg_core_0_dram0_recording_wr_1">,
      Field<"CORE_0_DRAM0_RECORDING_BYTEEN_1", 25, 4, Read, "reg_core_0_dram0_recording_byteen_1">,
    ], "ASSIST_DEBUG_CORE_0_DRAM0_EXCEPTION_MONITOR_1_REG">,
    Register<"CORE_0_DRAM0_EXCEPTION_MONITOR_3", 0x64, 32, [
      Field<"CORE_0_DRAM0_RECORDING_PC_1", 0, 32, Read, "reg_core_0_dram0_recording_pc_1">,
    ], "ASSIST_DEBUG_CORE_0_DRAM0_EXCEPTION_MONITOR_3_REG">,
    Register<"CORE_X_IRAM0_DRAM0_EXCEPTION_MONITOR_0", 0x68, 32, [
      Field<"CORE_X_IRAM0_DRAM0_LIMIT_CYCLE_0", 0, 20, ReadWrite, "reg_core_x_iram0_dram0_limit_cycle_0">,
    ], "ASSIST_DEBUG_CORE_X_IRAM0_DRAM0_EXCEPTION_MONITOR_0_REG">,
    Register<"CORE_X_IRAM0_DRAM0_EXCEPTION_MONITOR_1", 0x6c, 32, [
      Field<"CORE_X_IRAM0_DRAM0_LIMIT_CYCLE_1", 0, 20, ReadWrite, "reg_core_x_iram0_dram0_limit_cycle_1">,
    ], "ASSIST_DEBUG_CORE_X_IRAM0_DRAM0_EXCEPTION_MONITOR_1_REG">,
    Register<"LOG_SETTING", 0x70, 32, [
      Field<"LOG_ENA", 0, 3, ReadWrite, "reg_log_ena">,
      Field<"LOG_MODE", 3, 4, ReadWrite, "reg_log_mode">,
      Field<"LOG_MEM_LOOP_ENABLE", 7, 1, ReadWrite, "reg_log_mem_loop_enable">,
    ], "ASSIST_DEBUG_LOG_SETTING">,
    Register<"LOG_DATA_0", 0x74, 32, [
      Field<"LOG_DATA_0", 0, 32, ReadWrite, "reg_log_data_0">,
    ], "ASSIST_DEBUG_LOG_DATA_0_REG">,
    Register<"LOG_DATA_MASK", 0x78, 32, [
      Field<"LOG_DATA_SIZE", 0, 16, ReadWrite, "reg_log_data_size">,
    ], "ASSIST_DEBUG_LOG_DATA_MASK_REG">,
    Register<"LOG_MIN", 0x7c, 32, [
      Field<"LOG_MIN", 0, 32, ReadWrite, "reg_log_min">,
    ], "ASSIST_DEBUG_LOG_MIN_REG">,
    Register<"LOG_MAX", 0x80, 32, [
      Field<"LOG_MAX", 0, 32, ReadWrite, "reg_log_max">,
    ], "ASSIST_DEBUG_LOG_MAX_REG">,
    Register<"LOG_MEM_START", 0x84, 32, [
      Field<"LOG_MEM_START", 0, 32, ReadWrite, "reg_log_mem_start">,
    ], "ASSIST_DEBUG_LOG_MEM_START_REG">,
    Register<"LOG_MEM_END", 0x88, 32, [
      Field<"LOG_MEM_END", 0, 32, ReadWrite, "reg_log_mem_end">,
    ], "ASSIST_DEBUG_LOG_MEM_END_REG">,
    Register<"LOG_MEM_WRITING_ADDR", 0x8c, 32, [
      Field<"LOG_MEM_WRITING_ADDR", 0, 32, Read, "reg_log_mem_writing_addr">,
    ], "ASSIST_DEBUG_LOG_MEM_WRITING_ADDR_REG">,
    Register<"LOG_MEM_FULL_FLAG", 0x90, 32, [
      Field<"LOG_MEM_FULL_FLAG", 0, 1, Read, "reg_log_mem_full_flag">,
      Field<"CLR_LOG_MEM_FULL_FLAG", 1, 1, ReadWrite, "reg_clr_log_mem_full_flag">,
    ], "ASSIST_DEBUG_LOG_MEM_FULL_FLAG_REG">,
    Register<"C0RE_0_LASTPC_BEFORE_EXCEPTION", 0x94, 32, [
      Field<"CORE_0_LASTPC_BEFORE_EXC", 0, 32, Read, "reg_core_0_lastpc_before_exc">,
    ], "ASSIST_DEBUG_C0RE_0_LASTPC_BEFORE_EXCEPTION">,
    Register<"C0RE_0_DEBUG_MODE", 0x98, 32, [
      Field<"CORE_0_DEBUG_MODE", 0, 1, Read, "reg_core_0_debug_mode">,
      Field<"CORE_0_DEBUG_MODULE_ACTIVE", 1, 1, Read, "reg_core_0_debug_module_active">,
    ], "ASSIST_DEBUG_C0RE_0_DEBUG_MODE">,
    Register<"DATE", 0x1fc, 32, [
      Field<"ASSIST_DEBUG_DATE", 0, 28, ReadWrite, "reg_assist_debug_date">,
    ], "ASSIST_DEBUG_DATE_REG">,
  ];
}

class ASSIST_DEBUGInstance<string Name, int Base> : PeripheralInstance<Name, Base, ASSIST_DEBUGPeripheral>;
def ASSIST_DEBUG : ASSIST_DEBUGInstance<"ASSIST_DEBUG", 0x600ce000>;

#endif // _PERIPHERALS_ASSIST_DEBUG_TD
