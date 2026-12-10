#ifndef _PERIPHERALS_ASSIST_DEBUG_TD
#define _PERIPHERALS_ASSIST_DEBUG_TD

include "base.td"

def ASSIST_DEBUGPeripheral : PeripheralType<"ASSIST_DEBUG", "Debug Assist"> {
  let accessWidth = 32;
  let registers = [
    Register<"CORE_0_MONTR_ENA", 0x0, 32, [
      Field<"CORE_0_AREA_DRAM0_0_RD_ENA", 0, 1, ReadWrite, "Core0 dram0 area0 read monitor enable">,
      Field<"CORE_0_AREA_DRAM0_0_WR_ENA", 1, 1, ReadWrite, "Core0 dram0 area0 write monitor enable">,
      Field<"CORE_0_AREA_DRAM0_1_RD_ENA", 2, 1, ReadWrite, "Core0 dram0 area1 read monitor enable">,
      Field<"CORE_0_AREA_DRAM0_1_WR_ENA", 3, 1, ReadWrite, "Core0 dram0 area1 write monitor enable">,
      Field<"CORE_0_AREA_PIF_0_RD_ENA", 4, 1, ReadWrite, "Core0 PIF area0 read monitor enable">,
      Field<"CORE_0_AREA_PIF_0_WR_ENA", 5, 1, ReadWrite, "Core0 PIF area0 write monitor enable">,
      Field<"CORE_0_AREA_PIF_1_RD_ENA", 6, 1, ReadWrite, "Core0 PIF area1 read monitor enable">,
      Field<"CORE_0_AREA_PIF_1_WR_ENA", 7, 1, ReadWrite, "Core0 PIF area1 write monitor enable">,
      Field<"CORE_0_SP_SPILL_MIN_ENA", 8, 1, ReadWrite, "Core0 stackpoint overflow monitor enable">,
      Field<"CORE_0_SP_SPILL_MAX_ENA", 9, 1, ReadWrite, "Core0 stackpoint underflow monitor enable">,
      Field<"CORE_0_IRAM0_EXCEPTION_MONITOR_ENA", 10, 1, ReadWrite, "IBUS busy monitor enable">,
      Field<"CORE_0_DRAM0_EXCEPTION_MONITOR_ENA", 11, 1, ReadWrite, "DBUS busy monitor enbale">,
    ], "core0 monitor enable configuration register">,
    Register<"CORE_0_INTR_RAW", 0x4, 32, [
      Field<"CORE_0_AREA_DRAM0_0_RD_RAW", 0, 1, Read, "Core0 dram0 area0 read monitor interrupt status">,
      Field<"CORE_0_AREA_DRAM0_0_WR_RAW", 1, 1, Read, "Core0 dram0 area0 write monitor interrupt status">,
      Field<"CORE_0_AREA_DRAM0_1_RD_RAW", 2, 1, Read, "Core0 dram0 area1 read monitor interrupt status">,
      Field<"CORE_0_AREA_DRAM0_1_WR_RAW", 3, 1, Read, "Core0 dram0 area1 write monitor interrupt status">,
      Field<"CORE_0_AREA_PIF_0_RD_RAW", 4, 1, Read, "Core0 PIF area0 read monitor interrupt status">,
      Field<"CORE_0_AREA_PIF_0_WR_RAW", 5, 1, Read, "Core0 PIF area0 write monitor interrupt status">,
      Field<"CORE_0_AREA_PIF_1_RD_RAW", 6, 1, Read, "Core0 PIF area1 read monitor interrupt status">,
      Field<"CORE_0_AREA_PIF_1_WR_RAW", 7, 1, Read, "Core0 PIF area1 write monitor interrupt status">,
      Field<"CORE_0_SP_SPILL_MIN_RAW", 8, 1, Read, "Core0 stackpoint overflow monitor interrupt status">,
      Field<"CORE_0_SP_SPILL_MAX_RAW", 9, 1, Read, "Core0 stackpoint underflow monitor interrupt status">,
      Field<"CORE_0_IRAM0_EXCEPTION_MONITOR_RAW", 10, 1, Read, "IBUS busy monitor interrupt status">,
      Field<"CORE_0_DRAM0_EXCEPTION_MONITOR_RAW", 11, 1, Read, "DBUS busy monitor initerrupt status">,
    ], "core0 monitor interrupt status register">,
    Register<"CORE_0_INTR_ENA", 0x8, 32, [
      Field<"CORE_0_AREA_DRAM0_0_RD_INTR_ENA", 0, 1, ReadWrite, "Core0 dram0 area0 read monitor interrupt enable">,
      Field<"CORE_0_AREA_DRAM0_0_WR_INTR_ENA", 1, 1, ReadWrite, "Core0 dram0 area0 write monitor interrupt enable">,
      Field<"CORE_0_AREA_DRAM0_1_RD_INTR_ENA", 2, 1, ReadWrite, "Core0 dram0 area1 read monitor interrupt enable">,
      Field<"CORE_0_AREA_DRAM0_1_WR_INTR_ENA", 3, 1, ReadWrite, "Core0 dram0 area1 write monitor interrupt enable">,
      Field<"CORE_0_AREA_PIF_0_RD_INTR_ENA", 4, 1, ReadWrite, "Core0 PIF area0 read monitor interrupt enable">,
      Field<"CORE_0_AREA_PIF_0_WR_INTR_ENA", 5, 1, ReadWrite, "Core0 PIF area0 write monitor interrupt enable">,
      Field<"CORE_0_AREA_PIF_1_RD_INTR_ENA", 6, 1, ReadWrite, "Core0 PIF area1 read monitor interrupt enable">,
      Field<"CORE_0_AREA_PIF_1_WR_INTR_ENA", 7, 1, ReadWrite, "Core0 PIF area1 write monitor interrupt enable">,
      Field<"CORE_0_SP_SPILL_MIN_INTR_ENA", 8, 1, ReadWrite, "Core0 stackpoint overflow monitor interrupt enable">,
      Field<"CORE_0_SP_SPILL_MAX_INTR_ENA", 9, 1, ReadWrite, "Core0 stackpoint underflow monitor interrupt enable">,
      Field<"CORE_0_IRAM0_EXCEPTION_MONITOR_INTR_ENA", 10, 1, ReadWrite, "IBUS busy monitor interrupt enable">,
      Field<"CORE_0_DRAM0_EXCEPTION_MONITOR_INTR_ENA", 11, 1, ReadWrite, "DBUS busy monitor interrupt enbale">,
    ], "core0 monitor interrupt enable register">,
    Register<"CORE_0_INTR_CLR", 0xc, 32, [
      Field<"CORE_0_AREA_DRAM0_0_RD_CLR", 0, 1, ReadWrite, "Core0 dram0 area0 read monitor interrupt clr">,
      Field<"CORE_0_AREA_DRAM0_0_WR_CLR", 1, 1, ReadWrite, "Core0 dram0 area0 write monitor interrupt clr">,
      Field<"CORE_0_AREA_DRAM0_1_RD_CLR", 2, 1, ReadWrite, "Core0 dram0 area1 read monitor interrupt clr">,
      Field<"CORE_0_AREA_DRAM0_1_WR_CLR", 3, 1, ReadWrite, "Core0 dram0 area1 write monitor interrupt clr">,
      Field<"CORE_0_AREA_PIF_0_RD_CLR", 4, 1, ReadWrite, "Core0 PIF area0 read monitor interrupt clr">,
      Field<"CORE_0_AREA_PIF_0_WR_CLR", 5, 1, ReadWrite, "Core0 PIF area0 write monitor interrupt clr">,
      Field<"CORE_0_AREA_PIF_1_RD_CLR", 6, 1, ReadWrite, "Core0 PIF area1 read monitor interrupt clr">,
      Field<"CORE_0_AREA_PIF_1_WR_CLR", 7, 1, ReadWrite, "Core0 PIF area1 write monitor interrupt clr">,
      Field<"CORE_0_SP_SPILL_MIN_CLR", 8, 1, ReadWrite, "Core0 stackpoint overflow monitor interrupt clr">,
      Field<"CORE_0_SP_SPILL_MAX_CLR", 9, 1, ReadWrite, "Core0 stackpoint underflow monitor interrupt clr">,
      Field<"CORE_0_IRAM0_EXCEPTION_MONITOR_CLR", 10, 1, ReadWrite, "IBUS busy monitor interrupt clr">,
      Field<"CORE_0_DRAM0_EXCEPTION_MONITOR_CLR", 11, 1, ReadWrite, "DBUS busy monitor interrupt clr">,
    ], "core0 monitor interrupt clr register">,
    Register<"CORE_0_AREA_DRAM0_0_MIN", 0x10, 32, [
      Field<"CORE_0_AREA_DRAM0_0_MIN", 0, 32, ReadWrite, "Core0 dram0 region0 start addr">,
    ], "core0 dram0 region0 addr configuration register">,
    Register<"CORE_0_AREA_DRAM0_0_MAX", 0x14, 32, [
      Field<"CORE_0_AREA_DRAM0_0_MAX", 0, 32, ReadWrite, "Core0 dram0 region0 end addr">,
    ], "core0 dram0 region0 addr configuration register">,
    Register<"CORE_0_AREA_DRAM0_1_MIN", 0x18, 32, [
      Field<"CORE_0_AREA_DRAM0_1_MIN", 0, 32, ReadWrite, "Core0 dram0 region1 start addr">,
    ], "core0 dram0 region1 addr configuration register">,
    Register<"CORE_0_AREA_DRAM0_1_MAX", 0x1c, 32, [
      Field<"CORE_0_AREA_DRAM0_1_MAX", 0, 32, ReadWrite, "Core0 dram0 region1 end addr">,
    ], "core0 dram0 region1 addr configuration register">,
    Register<"CORE_0_AREA_PIF_0_MIN", 0x20, 32, [
      Field<"CORE_0_AREA_PIF_0_MIN", 0, 32, ReadWrite, "Core0 PIF region0 start addr">,
    ], "core0 PIF region0 addr configuration register">,
    Register<"CORE_0_AREA_PIF_0_MAX", 0x24, 32, [
      Field<"CORE_0_AREA_PIF_0_MAX", 0, 32, ReadWrite, "Core0 PIF region0 end addr">,
    ], "core0 PIF region0 addr configuration register">,
    Register<"CORE_0_AREA_PIF_1_MIN", 0x28, 32, [
      Field<"CORE_0_AREA_PIF_1_MIN", 0, 32, ReadWrite, "Core0 PIF region1 start addr">,
    ], "core0 PIF region1 addr configuration register">,
    Register<"CORE_0_AREA_PIF_1_MAX", 0x2c, 32, [
      Field<"CORE_0_AREA_PIF_1_MAX", 0, 32, ReadWrite, "Core0 PIF region1 end addr">,
    ], "core0 PIF region1 addr configuration register">,
    Register<"CORE_0_AREA_SP", 0x30, 32, [
      Field<"CORE_0_AREA_SP", 0, 32, Read, "the stackpointer when first touch region monitor interrupt">,
    ], "core0 area sp status register">,
    Register<"CORE_0_AREA_PC", 0x34, 32, [
      Field<"CORE_0_AREA_PC", 0, 32, Read, "the PC when first touch region monitor interrupt">,
    ], "core0 area pc status register">,
    Register<"CORE_0_SP_UNSTABLE", 0x38, 32, [
      Field<"CORE_0_SP_UNSTABLE", 0, 8, ReadWrite, "unstable period when window change,during this period no check stackpointer">,
    ], "core0 sp unstable configuration register">,
    Register<"CORE_0_SP_MIN", 0x3c, 32, [
      Field<"CORE_0_SP_MIN", 0, 32, ReadWrite, "stack min value">,
    ], "core0 sp region configuration regsiter">,
    Register<"CORE_0_SP_MAX", 0x40, 32, [
      Field<"CORE_0_SP_MAX", 0, 32, ReadWrite, "stack max value">,
    ], "core0 sp region configuration regsiter">,
    Register<"CORE_0_SP_PC", 0x44, 32, [
      Field<"CORE_0_SP_PC", 0, 32, Read, "the PC when first touch stack monitor interrupt">,
    ], "core0 sp pc status register">,
    Register<"CORE_0_RCD_PDEBUGENABLE", 0x48, 32, [
      Field<"CORE_0_RCD_PDEBUGENABLE", 0, 1, ReadWrite, "Core0 Pdebugenable,set 1 to open core0 Pdebug interface,then can get core0 PC">,
    ], "core0 pdebug configuration register">,
    Register<"CORE_0_RCD_RECORDING", 0x4c, 32, [
      Field<"CORE_0_RCD_RECORDING", 0, 1, ReadWrite, "Pdebug record enable,set 1 to record core0 pdebug interface signal">,
    ], "core0 pdebug status register">,
    Register<"CORE_0_RCD_PDEBUGINST", 0x50, 32, [
      Field<"CORE_0_RCD_PDEBUGINST", 0, 32, Read, "core0 pdebuginst">,
    ], "core0 pdebug status register">,
    Register<"CORE_0_RCD_PDEBUGSTATUS", 0x54, 32, [
      Field<"CORE_0_RCD_PDEBUGSTATUS", 0, 8, Read, "core0 pdebugstatus">,
    ], "core0 pdebug status register">,
    Register<"CORE_0_RCD_PDEBUGDATA", 0x58, 32, [
      Field<"CORE_0_RCD_PDEBUGDATA", 0, 32, Read, "core0_pdebugdata">,
    ], "core0 pdebug status register">,
    Register<"CORE_0_RCD_PDEBUGPC", 0x5c, 32, [
      Field<"CORE_0_RCD_PDEBUGPC", 0, 32, Read, "core0_pdebugPC">,
    ], "core0 pdebug status register">,
    Register<"CORE_0_RCD_PDEBUGLS0STAT", 0x60, 32, [
      Field<"CORE_0_RCD_PDEBUGLS0STAT", 0, 32, Read, "core0_pdebug_s0stat">,
    ], "core0 pdebug status register">,
    Register<"CORE_0_RCD_PDEBUGLS0ADDR", 0x64, 32, [
      Field<"CORE_0_RCD_PDEBUGLS0ADDR", 0, 32, Read, "core0_pdebug_s0addr">,
    ], "core0 pdebug status register">,
    Register<"CORE_0_RCD_PDEBUGLS0DATA", 0x68, 32, [
      Field<"CORE_0_RCD_PDEBUGLS0DATA", 0, 32, Read, "core0_pdebug_s0data">,
    ], "core0 pdebug status register">,
    Register<"CORE_0_RCD_SP", 0x6c, 32, [
      Field<"CORE_0_RCD_SP", 0, 32, Read, "core0_stack pointer">,
    ], "core0 pdebug status register">,
    Register<"CORE_0_IRAM0_EXCEPTION_MONITOR_0", 0x70, 32, [
      Field<"CORE_0_IRAM0_RECORDING_ADDR_0", 0, 24, Read, "The first iram0's addr[25:2] status when trigger IRAM busy interrupt">,
      Field<"CORE_0_IRAM0_RECORDING_WR_0", 24, 1, Read, "The first iram0's wr status when trigger IRAM busy interrupt">,
      Field<"CORE_0_IRAM0_RECORDING_LOADSTORE_0", 25, 1, Read, "The first iram0's loadstore status when trigger IRAM busy interrupt">,
    ], "core0 bus busy status regsiter">,
    Register<"CORE_0_IRAM0_EXCEPTION_MONITOR_1", 0x74, 32, [
      Field<"CORE_0_IRAM0_RECORDING_ADDR_1", 0, 24, Read, "The second iram0's addr[25:2] status when trigger IRAM busy interrupt">,
      Field<"CORE_0_IRAM0_RECORDING_WR_1", 24, 1, Read, "The second iram0's wr status when trigger IRAM busy interrupt">,
      Field<"CORE_0_IRAM0_RECORDING_LOADSTORE_1", 25, 1, Read, "The second iram0's loadstore status when trigger IRAM busy interrupt">,
    ], "core0 bus busy status regsiter">,
    Register<"CORE_0_DRAM0_EXCEPTION_MONITOR_0", 0x78, 32, [
      Field<"CORE_0_DRAM0_RECORDING_ADDR_0", 0, 22, Read, "The first dram0's addr[25:4] status when trigger DRAM busy interrupt">,
      Field<"CORE_0_DRAM0_RECORDING_WR_0", 22, 1, Read, "The first dram0's wr status when trigger DRAM busy interrupt">,
    ], "core0 bus busy status regsiter">,
    Register<"CORE_0_DRAM0_EXCEPTION_MONITOR_1", 0x7c, 32, [
      Field<"CORE_0_DRAM0_RECORDING_BYTEEN_0", 0, 16, Read, "The first dram0's byteen status when trigger DRAM busy interrupt">,
    ], "core0 bus busy status regsiter">,
    Register<"CORE_0_DRAM0_EXCEPTION_MONITOR_2", 0x80, 32, [
      Field<"CORE_0_DRAM0_RECORDING_PC_0", 0, 32, Read, "The first dram0's PC status when trigger DRAM busy interrupt">,
    ], "core0 bus busy status regsiter">,
    Register<"CORE_0_DRAM0_EXCEPTION_MONITOR_3", 0x84, 32, [
      Field<"CORE_0_DRAM0_RECORDING_ADDR_1", 0, 22, Read, "The second dram0's addr[25:4] status when trigger DRAM busy interrupt">,
      Field<"CORE_0_DRAM0_RECORDING_WR_1", 22, 1, Read, "The second dram0's wr status when trigger DRAM busy interrupt">,
    ], "core0 bus busy status regsiter">,
    Register<"CORE_0_DRAM0_EXCEPTION_MONITOR_4", 0x88, 32, [
      Field<"CORE_0_DRAM0_RECORDING_BYTEEN_1", 0, 16, Read, "The second dram0's byteen status when trigger DRAM busy interrupt">,
    ], "core0 bus busy configuration regsiter">,
    Register<"CORE_0_DRAM0_EXCEPTION_MONITOR_5", 0x8c, 32, [
      Field<"CORE_0_DRAM0_RECORDING_PC_1", 0, 32, Read, "The second dram0's PC status when trigger DRAM busy interrupt">,
    ], "core0 bus busy configuration regsiter">,
    Register<"CORE_1_MONTR_ENA", 0x90, 32, [
      Field<"CORE_1_AREA_DRAM0_0_RD_ENA", 0, 1, ReadWrite, "Core1 dram0 area0 read monitor enable">,
      Field<"CORE_1_AREA_DRAM0_0_WR_ENA", 1, 1, ReadWrite, "Core1 dram0 area0 write monitor enable">,
      Field<"CORE_1_AREA_DRAM0_1_RD_ENA", 2, 1, ReadWrite, "Core1 dram0 area1 read monitor enable">,
      Field<"CORE_1_AREA_DRAM0_1_WR_ENA", 3, 1, ReadWrite, "Core1 dram0 area1 write monitor enable">,
      Field<"CORE_1_AREA_PIF_0_RD_ENA", 4, 1, ReadWrite, "Core1 PIF area0 read monitor enable">,
      Field<"CORE_1_AREA_PIF_0_WR_ENA", 5, 1, ReadWrite, "Core1 PIF area0 write monitor enable">,
      Field<"CORE_1_AREA_PIF_1_RD_ENA", 6, 1, ReadWrite, "Core1 PIF area1 read monitor enable">,
      Field<"CORE_1_AREA_PIF_1_WR_ENA", 7, 1, ReadWrite, "Core1 PIF area1 write monitor enable">,
      Field<"CORE_1_SP_SPILL_MIN_ENA", 8, 1, ReadWrite, "Core1 stackpoint overflow monitor enable">,
      Field<"CORE_1_SP_SPILL_MAX_ENA", 9, 1, ReadWrite, "Core1 stackpoint underflow monitor enable">,
      Field<"CORE_1_IRAM0_EXCEPTION_MONITOR_ENA", 10, 1, ReadWrite, "IBUS busy monitor enable">,
      Field<"CORE_1_DRAM0_EXCEPTION_MONITOR_ENA", 11, 1, ReadWrite, "DBUS busy monitor enbale">,
    ], "Core1 monitor enable configuration register">,
    Register<"CORE_1_INTR_RAW", 0x94, 32, [
      Field<"CORE_1_AREA_DRAM0_0_RD_RAW", 0, 1, Read, "Core1 dram0 area0 read monitor interrupt status">,
      Field<"CORE_1_AREA_DRAM0_0_WR_RAW", 1, 1, Read, "Core1 dram0 area0 write monitor interrupt status">,
      Field<"CORE_1_AREA_DRAM0_1_RD_RAW", 2, 1, Read, "Core1 dram0 area1 read monitor interrupt status">,
      Field<"CORE_1_AREA_DRAM0_1_WR_RAW", 3, 1, Read, "Core1 dram0 area1 write monitor interrupt status">,
      Field<"CORE_1_AREA_PIF_0_RD_RAW", 4, 1, Read, "Core1 PIF area0 read monitor interrupt status">,
      Field<"CORE_1_AREA_PIF_0_WR_RAW", 5, 1, Read, "Core1 PIF area0 write monitor interrupt status">,
      Field<"CORE_1_AREA_PIF_1_RD_RAW", 6, 1, Read, "Core1 PIF area1 read monitor interrupt status">,
      Field<"CORE_1_AREA_PIF_1_WR_RAW", 7, 1, Read, "Core1 PIF area1 write monitor interrupt status">,
      Field<"CORE_1_SP_SPILL_MIN_RAW", 8, 1, Read, "Core1 stackpoint overflow monitor interrupt status">,
      Field<"CORE_1_SP_SPILL_MAX_RAW", 9, 1, Read, "Core1 stackpoint underflow monitor interrupt status">,
      Field<"CORE_1_IRAM0_EXCEPTION_MONITOR_RAW", 10, 1, Read, "IBUS busy monitor interrupt status">,
      Field<"CORE_1_DRAM0_EXCEPTION_MONITOR_RAW", 11, 1, Read, "DBUS busy monitor initerrupt status">,
    ], "Core1 monitor interrupt status register">,
    Register<"CORE_1_INTR_ENA", 0x98, 32, [
      Field<"CORE_1_AREA_DRAM0_0_RD_INTR_ENA", 0, 1, ReadWrite, "Core1 dram0 area0 read monitor interrupt enable">,
      Field<"CORE_1_AREA_DRAM0_0_WR_INTR_ENA", 1, 1, ReadWrite, "Core1 dram0 area0 write monitor interrupt enable">,
      Field<"CORE_1_AREA_DRAM0_1_RD_INTR_ENA", 2, 1, ReadWrite, "Core1 dram0 area1 read monitor interrupt enable">,
      Field<"CORE_1_AREA_DRAM0_1_WR_INTR_ENA", 3, 1, ReadWrite, "Core1 dram0 area1 write monitor interrupt enable">,
      Field<"CORE_1_AREA_PIF_0_RD_INTR_ENA", 4, 1, ReadWrite, "Core1 PIF area0 read monitor interrupt enable">,
      Field<"CORE_1_AREA_PIF_0_WR_INTR_ENA", 5, 1, ReadWrite, "Core1 PIF area0 write monitor interrupt enable">,
      Field<"CORE_1_AREA_PIF_1_RD_INTR_ENA", 6, 1, ReadWrite, "Core1 PIF area1 read monitor interrupt enable">,
      Field<"CORE_1_AREA_PIF_1_WR_INTR_ENA", 7, 1, ReadWrite, "Core1 PIF area1 write monitor interrupt enable">,
      Field<"CORE_1_SP_SPILL_MIN_INTR_ENA", 8, 1, ReadWrite, "Core1 stackpoint overflow monitor interrupt enable">,
      Field<"CORE_1_SP_SPILL_MAX_INTR_ENA", 9, 1, ReadWrite, "Core1 stackpoint underflow monitor interrupt enable">,
      Field<"CORE_1_IRAM0_EXCEPTION_MONITOR_INTR_ENA", 10, 1, ReadWrite, "IBUS busy monitor interrupt enable">,
      Field<"CORE_1_DRAM0_EXCEPTION_MONITOR_INTR_ENA", 11, 1, ReadWrite, "DBUS busy monitor interrupt enbale">,
    ], "Core1 monitor interrupt enable register">,
    Register<"CORE_1_INTR_CLR", 0x9c, 32, [
      Field<"CORE_1_AREA_DRAM0_0_RD_CLR", 0, 1, ReadWrite, "Core1 dram0 area0 read monitor interrupt clr">,
      Field<"CORE_1_AREA_DRAM0_0_WR_CLR", 1, 1, ReadWrite, "Core1 dram0 area0 write monitor interrupt clr">,
      Field<"CORE_1_AREA_DRAM0_1_RD_CLR", 2, 1, ReadWrite, "Core1 dram0 area1 read monitor interrupt clr">,
      Field<"CORE_1_AREA_DRAM0_1_WR_CLR", 3, 1, ReadWrite, "Core1 dram0 area1 write monitor interrupt clr">,
      Field<"CORE_1_AREA_PIF_0_RD_CLR", 4, 1, ReadWrite, "Core1 PIF area0 read monitor interrupt clr">,
      Field<"CORE_1_AREA_PIF_0_WR_CLR", 5, 1, ReadWrite, "Core1 PIF area0 write monitor interrupt clr">,
      Field<"CORE_1_AREA_PIF_1_RD_CLR", 6, 1, ReadWrite, "Core1 PIF area1 read monitor interrupt clr">,
      Field<"CORE_1_AREA_PIF_1_WR_CLR", 7, 1, ReadWrite, "Core1 PIF area1 write monitor interrupt clr">,
      Field<"CORE_1_SP_SPILL_MIN_CLR", 8, 1, ReadWrite, "Core1 stackpoint overflow monitor interrupt clr">,
      Field<"CORE_1_SP_SPILL_MAX_CLR", 9, 1, ReadWrite, "Core1 stackpoint underflow monitor interrupt clr">,
      Field<"CORE_1_IRAM0_EXCEPTION_MONITOR_CLR", 10, 1, ReadWrite, "IBUS busy monitor interrupt clr">,
      Field<"CORE_1_DRAM0_EXCEPTION_MONITOR_CLR", 11, 1, ReadWrite, "DBUS busy monitor interrupt clr">,
    ], "Core1 monitor interrupt clr register">,
    Register<"CORE_1_AREA_DRAM0_0_MIN", 0xa0, 32, [
      Field<"CORE_1_AREA_DRAM0_0_MIN", 0, 32, ReadWrite, "Core1 dram0 region0 start addr">,
    ], "Core1 dram0 region0 addr configuration register">,
    Register<"CORE_1_AREA_DRAM0_0_MAX", 0xa4, 32, [
      Field<"CORE_1_AREA_DRAM0_0_MAX", 0, 32, ReadWrite, "Core1 dram0 region0 end addr">,
    ], "Core1 dram0 region0 addr configuration register">,
    Register<"CORE_1_AREA_DRAM0_1_MIN", 0xa8, 32, [
      Field<"CORE_1_AREA_DRAM0_1_MIN", 0, 32, ReadWrite, "Core1 dram0 region1 start addr">,
    ], "Core1 dram0 region1 addr configuration register">,
    Register<"CORE_1_AREA_DRAM0_1_MAX", 0xac, 32, [
      Field<"CORE_1_AREA_DRAM0_1_MAX", 0, 32, ReadWrite, "Core1 dram0 region1 end addr">,
    ], "Core1 dram0 region1 addr configuration register">,
    Register<"CORE_1_AREA_PIF_0_MIN", 0xb0, 32, [
      Field<"CORE_1_AREA_PIF_0_MIN", 0, 32, ReadWrite, "Core1 PIF region0 start addr">,
    ], "Core1 PIF region0 addr configuration register">,
    Register<"CORE_1_AREA_PIF_0_MAX", 0xb4, 32, [
      Field<"CORE_1_AREA_PIF_0_MAX", 0, 32, ReadWrite, "Core1 PIF region0 end addr">,
    ], "Core1 PIF region0 addr configuration register">,
    Register<"CORE_1_AREA_PIF_1_MIN", 0xb8, 32, [
      Field<"CORE_1_AREA_PIF_1_MIN", 0, 32, ReadWrite, "Core1 PIF region1 start addr">,
    ], "Core1 PIF region1 addr configuration register">,
    Register<"CORE_1_AREA_PIF_1_MAX", 0xbc, 32, [
      Field<"CORE_1_AREA_PIF_1_MAX", 0, 32, ReadWrite, "Core1 PIF region1 end addr">,
    ], "Core1 PIF region1 addr configuration register">,
    Register<"CORE_1_AREA_PC", 0xc0, 32, [
      Field<"CORE_1_AREA_PC", 0, 32, Read, "the stackpointer when first touch region monitor interrupt">,
    ], "Core1 area sp status register">,
    Register<"CORE_1_AREA_SP", 0xc4, 32, [
      Field<"CORE_1_AREA_SP", 0, 32, Read, "the PC when first touch region monitor interrupt">,
    ], "Core1 area pc status register">,
    Register<"CORE_1_SP_UNSTABLE", 0xc8, 32, [
      Field<"CORE_1_SP_UNSTABLE", 0, 8, ReadWrite, "unstable period when window change,during this period no check stackpointer">,
    ], "Core1 sp unstable configuration register">,
    Register<"CORE_1_SP_MIN", 0xcc, 32, [
      Field<"CORE_1_SP_MIN", 0, 32, ReadWrite, "stack min value">,
    ], "Core1 sp region configuration regsiter">,
    Register<"CORE_1_SP_MAX", 0xd0, 32, [
      Field<"CORE_1_SP_MAX", 0, 32, ReadWrite, "stack max value">,
    ], "Core1 sp region configuration regsiter">,
    Register<"CORE_1_SP_PC", 0xd4, 32, [
      Field<"CORE_1_SP_PC", 0, 32, Read, "the PC when first touch stack monitor interrupt">,
    ], "Core1 sp pc status register">,
    Register<"CORE_1_RCD_PDEBUGENABLE", 0xd8, 32, [
      Field<"CORE_1_RCD_PDEBUGENABLE", 0, 1, ReadWrite, "Core1 Pdebugenable,set 1 to open Core1 Pdebug interface, then can get Core1 PC">,
    ], "Core1 pdebug configuration register">,
    Register<"CORE_1_RCD_RECORDING", 0xdc, 32, [
      Field<"CORE_1_RCD_RECORDING", 0, 1, ReadWrite, "Pdebug record enable,set 1 to record Core1 pdebug interface signal">,
    ], "Core1 pdebug status register">,
    Register<"CORE_1_RCD_PDEBUGINST", 0xe0, 32, [
      Field<"CORE_1_RCD_PDEBUGINST", 0, 32, Read, "Core1 pdebuginst">,
    ], "Core1 pdebug status register">,
    Register<"CORE_1_RCD_PDEBUGSTATUS", 0xe4, 32, [
      Field<"CORE_1_RCD_PDEBUGSTATUS", 0, 8, Read, "Core1 pdebugstatus">,
    ], "Core1 pdebug status register">,
    Register<"CORE_1_RCD_PDEBUGDATA", 0xe8, 32, [
      Field<"CORE_1_RCD_PDEBUGDATA", 0, 32, Read, "Core1_pdebugdata">,
    ], "Core1 pdebug status register">,
    Register<"CORE_1_RCD_PDEBUGPC", 0xec, 32, [
      Field<"CORE_1_RCD_PDEBUGPC", 0, 32, Read, "Core1_pdebugPC">,
    ], "Core1 pdebug status register">,
    Register<"CORE_1_RCD_PDEBUGLS0STAT", 0xf0, 32, [
      Field<"CORE_1_RCD_PDEBUGLS0STAT", 0, 32, Read, "Core1_pdebug_s0stat">,
    ], "Core1 pdebug status register">,
    Register<"CORE_1_RCD_PDEBUGLS0ADDR", 0xf4, 32, [
      Field<"CORE_1_RCD_PDEBUGLS0ADDR", 0, 32, Read, "Core1_pdebug_s0addr">,
    ], "Core1 pdebug status register">,
    Register<"CORE_1_RCD_PDEBUGLS0DATA", 0xf8, 32, [
      Field<"CORE_1_RCD_PDEBUGLS0DATA", 0, 32, Read, "Core1_pdebug_s0data">,
    ], "Core1 pdebug status register">,
    Register<"CORE_1_RCD_SP", 0xfc, 32, [
      Field<"CORE_1_RCD_SP", 0, 32, Read, "Core1_stack pointer">,
    ], "Core1 pdebug status register">,
    Register<"CORE_1_IRAM0_EXCEPTION_MONITOR_0", 0x100, 32, [
      Field<"CORE_1_IRAM0_RECORDING_ADDR_0", 0, 24, Read, "The first iram0's addr[25:2] status when trigger IRAM busy interrupt">,
      Field<"CORE_1_IRAM0_RECORDING_WR_0", 24, 1, Read, "The first iram0's wr status when trigger IRAM busy interrupt">,
      Field<"CORE_1_IRAM0_RECORDING_LOADSTORE_0", 25, 1, Read, "The first iram0's loadstore status when trigger IRAM busy interrupt">,
    ], "Core1 bus busy status regsiter">,
    Register<"CORE_1_IRAM0_EXCEPTION_MONITOR_1", 0x104, 32, [
      Field<"CORE_1_IRAM0_RECORDING_ADDR_1", 0, 24, Read, "The second iram0's addr[25:2] status when trigger IRAM busy interrupt">,
      Field<"CORE_1_IRAM0_RECORDING_WR_1", 24, 1, Read, "The second iram0's wr status when trigger IRAM busy interrupt">,
      Field<"CORE_1_IRAM0_RECORDING_LOADSTORE_1", 25, 1, Read, "The second iram0's loadstore status when trigger IRAM busy interrupt">,
    ], "Core1 bus busy status regsiter">,
    Register<"CORE_1_DRAM0_EXCEPTION_MONITOR_0", 0x108, 32, [
      Field<"CORE_1_DRAM0_RECORDING_ADDR_0", 0, 22, Read, "The first dram0's addr[25:4] status when trigger DRAM busy interrupt">,
      Field<"CORE_1_DRAM0_RECORDING_WR_0", 22, 1, Read, "The first dram0's wr status when trigger DRAM busy interrupt">,
    ], "Core1 bus busy status regsiter">,
    Register<"CORE_1_DRAM0_EXCEPTION_MONITOR_1", 0x10c, 32, [
      Field<"CORE_1_DRAM0_RECORDING_BYTEEN_0", 0, 16, Read, "The first dram0's byteen status when trigger DRAM busy interrupt">,
    ], "Core1 bus busy status regsiter">,
    Register<"CORE_1_DRAM0_EXCEPTION_MONITOR_2", 0x110, 32, [
      Field<"CORE_1_DRAM0_RECORDING_PC_0", 0, 32, Read, "The first dram0's PC status when trigger DRAM busy interrupt">,
    ], "Core1 bus busy status regsiter">,
    Register<"CORE_1_DRAM0_EXCEPTION_MONITOR_3", 0x114, 32, [
      Field<"CORE_1_DRAM0_RECORDING_ADDR_1", 0, 22, Read, "The second dram0's addr[25:4] status when trigger DRAM busy interrupt">,
      Field<"CORE_1_DRAM0_RECORDING_WR_1", 22, 1, Read, "The second dram0's wr status when trigger DRAM busy interrupt">,
    ], "Core1 bus busy status regsiter">,
    Register<"CORE_1_DRAM0_EXCEPTION_MONITOR_4", 0x118, 32, [
      Field<"CORE_1_DRAM0_RECORDING_BYTEEN_1", 0, 16, Read, "The second dram0's byteen status when trigger DRAM busy interrupt">,
    ], "Core1 bus busy status regsiter">,
    Register<"CORE_1_DRAM0_EXCEPTION_MONITOR_5", 0x11c, 32, [
      Field<"CORE_1_DRAM0_RECORDING_PC_1", 0, 32, Read, "The second dram0's PC status when trigger DRAM busy interrupt">,
    ], "Core1 bus busy status regsiter">,
    Register<"CORE_X_IRAM0_DRAM0_EXCEPTION_MONITOR_0", 0x120, 32, [
      Field<"CORE_X_IRAM0_DRAM0_LIMIT_CYCLE_0", 0, 20, ReadWrite, "busy monitor window cycle">,
    ], "bus busy configuration register">,
    Register<"CORE_X_IRAM0_DRAM0_EXCEPTION_MONITOR_1", 0x124, 32, [
      Field<"CORE_X_IRAM0_DRAM0_LIMIT_CYCLE_1", 0, 20, ReadWrite, "non busy cycle,for example: when cycle=100 and cycle=10,it means that in 100 cycle, if busy access success time less than 10, it will trigger interrutpt">,
    ], "bus busy configuration register">,
    Register<"LOG_SETTING", 0x128, 32, [
      Field<"LOG_ENA", 0, 3, ReadWrite, "bus moniter enable: [0]Core1,[1]core1,[2]dma">,
      Field<"LOG_MODE", 3, 3, ReadWrite, "check_mode:0:write,1:word,2:halword,3:byte,4:doubleword,5:4word">,
      Field<"LOG_MEM_LOOP_ENABLE", 6, 1, ReadWrite, "mem_loop enable,1 means that loop write">,
    ], "log set register">,
    Register<"LOG_DATA_0", 0x12c, 32, [
      Field<"LOG_DATA_0", 0, 32, ReadWrite, "check data0">,
    ], "log check data register">,
    Register<"LOG_DATA_1", 0x130, 32, [
      Field<"LOG_DATA_1", 0, 32, ReadWrite, "check data1">,
    ], "log check data register">,
    Register<"LOG_DATA_2", 0x134, 32, [
      Field<"LOG_DATA_2", 0, 32, ReadWrite, "check data2">,
    ], "log check data register">,
    Register<"LOG_DATA_3", 0x138, 32, [
      Field<"LOG_DATA_3", 0, 32, ReadWrite, "check data3">,
    ], "log check data register">,
    Register<"LOG_DATA_MASK", 0x13c, 32, [
      Field<"LOG_DATA_SIZE", 0, 16, ReadWrite, "data mask">,
    ], "log check data mask register">,
    Register<"LOG_MIN", 0x140, 32, [
      Field<"LOG_MIN", 0, 32, ReadWrite, "check region min addr">,
    ], "log check region configuration register">,
    Register<"LOG_MAX", 0x144, 32, [
      Field<"LOG_MAX", 0, 32, ReadWrite, "check region max addr">,
    ], "log check region configuration register">,
    Register<"LOG_MEM_START", 0x148, 32, [
      Field<"LOG_MEM_START", 0, 32, ReadWrite, "mem start addr">,
    ], "log mem region configuration register">,
    Register<"LOG_MEM_END", 0x14c, 32, [
      Field<"LOG_MEM_END", 0, 32, ReadWrite, "mem end addr">,
    ], "log mem region configuration register">,
    Register<"LOG_MEM_WRITING_ADDR", 0x150, 32, [
      Field<"LOG_MEM_WRITING_ADDR", 0, 32, Read, "mem current addr, it means next writing addr">,
    ], "log mem addr status register">,
    Register<"LOG_MEM_FULL_FLAG", 0x154, 32, [
      Field<"LOG_MEM_FULL_FLAG", 0, 1, ReadWrite, "when it's 1,show that mem write loop morte than one time.">,
    ], "log mem status register">,
    Register<"DATE", 0x1fc, 32, [
      Field<"DATE", 0, 28, ReadWrite, "version register">,
    ], "version register">,
  ];
}

class ASSIST_DEBUGInstance<string Name, int Base> : PeripheralInstance<Name, Base, ASSIST_DEBUGPeripheral>;
def ASSIST_DEBUG : ASSIST_DEBUGInstance<"ASSIST_DEBUG", 0x600ce000>;

#endif // _PERIPHERALS_ASSIST_DEBUG_TD
