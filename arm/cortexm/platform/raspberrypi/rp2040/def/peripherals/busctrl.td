#ifndef _PERIPHERALS_BUSCTRL_TD
#define _PERIPHERALS_BUSCTRL_TD

include "base.td"

def BUSCTRLPeripheral : PeripheralType<"BUSCTRL", "Register block for busfabric control signals and performance counters"> {
  let accessWidth = 32;
  let registers = [
    Register<"BUS_PRIORITY", 0x0, 32, [
      Field<"PROC0", 0, 1, ReadWrite, "0 - low priority, 1 - high priority">,
      Field<"PROC1", 4, 1, ReadWrite, "0 - low priority, 1 - high priority">,
      Field<"DMA_R", 8, 1, ReadWrite, "0 - low priority, 1 - high priority">,
      Field<"DMA_W", 12, 1, ReadWrite, "0 - low priority, 1 - high priority">,
    ], "Set the priority of each master for bus arbitration.">,
    Register<"BUS_PRIORITY_ACK", 0x4, 32, [
      Field<"BUS_PRIORITY_ACK", 0, 1, Read, "Goes to 1 once all arbiters have registered the new global priority levels. Arbiters update their local priority when servicing a new nonsequential access. In normal circumstances this will happen almost immediately.">,
    ], "Bus priority acknowledge">,
    Register<"PERFCTR0", 0x8, 32, [
      Field<"PERFCTR0", 0, 24, ReadWriteOneToClear, "Busfabric saturating performance counter 0 Count some event signal from the busfabric arbiters. Write any value to clear. Select an event to count using PERFSEL0">,
    ], "Bus fabric performance counter 0">,
    Register<"PERFSEL0", 0xc, 32, [
      Field<"PERFSEL0", 0, 5, ReadWrite, "Select an event for PERFCTR0. Count either contested accesses, or all accesses, on a downstream port of the main crossbar.", [
        Enum<"apb_contested", 0>,
        Enum<"apb", 1>,
        Enum<"fastperi_contested", 2>,
        Enum<"fastperi", 3>,
        Enum<"sram5_contested", 4>,
        Enum<"sram5", 5>,
        Enum<"sram4_contested", 6>,
        Enum<"sram4", 7>,
        Enum<"sram3_contested", 8>,
        Enum<"sram3", 9>,
        Enum<"sram2_contested", 10>,
        Enum<"sram2", 11>,
        Enum<"sram1_contested", 12>,
        Enum<"sram1", 13>,
        Enum<"sram0_contested", 14>,
        Enum<"sram0", 15>,
        Enum<"xip_main_contested", 16>,
        Enum<"xip_main", 17>,
        Enum<"rom_contested", 18>,
        Enum<"rom", 19>,
      ]>,
    ], "Bus fabric performance event select for PERFCTR0">,
    Register<"PERFCTR1", 0x10, 32, [
      Field<"PERFCTR1", 0, 24, ReadWriteOneToClear, "Busfabric saturating performance counter 1 Count some event signal from the busfabric arbiters. Write any value to clear. Select an event to count using PERFSEL1">,
    ], "Bus fabric performance counter 1">,
    Register<"PERFSEL1", 0x14, 32, [
      Field<"PERFSEL1", 0, 5, ReadWrite, "Select an event for PERFCTR1. Count either contested accesses, or all accesses, on a downstream port of the main crossbar.", [
        Enum<"apb_contested", 0>,
        Enum<"apb", 1>,
        Enum<"fastperi_contested", 2>,
        Enum<"fastperi", 3>,
        Enum<"sram5_contested", 4>,
        Enum<"sram5", 5>,
        Enum<"sram4_contested", 6>,
        Enum<"sram4", 7>,
        Enum<"sram3_contested", 8>,
        Enum<"sram3", 9>,
        Enum<"sram2_contested", 10>,
        Enum<"sram2", 11>,
        Enum<"sram1_contested", 12>,
        Enum<"sram1", 13>,
        Enum<"sram0_contested", 14>,
        Enum<"sram0", 15>,
        Enum<"xip_main_contested", 16>,
        Enum<"xip_main", 17>,
        Enum<"rom_contested", 18>,
        Enum<"rom", 19>,
      ]>,
    ], "Bus fabric performance event select for PERFCTR1">,
    Register<"PERFCTR2", 0x18, 32, [
      Field<"PERFCTR2", 0, 24, ReadWriteOneToClear, "Busfabric saturating performance counter 2 Count some event signal from the busfabric arbiters. Write any value to clear. Select an event to count using PERFSEL2">,
    ], "Bus fabric performance counter 2">,
    Register<"PERFSEL2", 0x1c, 32, [
      Field<"PERFSEL2", 0, 5, ReadWrite, "Select an event for PERFCTR2. Count either contested accesses, or all accesses, on a downstream port of the main crossbar.", [
        Enum<"apb_contested", 0>,
        Enum<"apb", 1>,
        Enum<"fastperi_contested", 2>,
        Enum<"fastperi", 3>,
        Enum<"sram5_contested", 4>,
        Enum<"sram5", 5>,
        Enum<"sram4_contested", 6>,
        Enum<"sram4", 7>,
        Enum<"sram3_contested", 8>,
        Enum<"sram3", 9>,
        Enum<"sram2_contested", 10>,
        Enum<"sram2", 11>,
        Enum<"sram1_contested", 12>,
        Enum<"sram1", 13>,
        Enum<"sram0_contested", 14>,
        Enum<"sram0", 15>,
        Enum<"xip_main_contested", 16>,
        Enum<"xip_main", 17>,
        Enum<"rom_contested", 18>,
        Enum<"rom", 19>,
      ]>,
    ], "Bus fabric performance event select for PERFCTR2">,
    Register<"PERFCTR3", 0x20, 32, [
      Field<"PERFCTR3", 0, 24, ReadWriteOneToClear, "Busfabric saturating performance counter 3 Count some event signal from the busfabric arbiters. Write any value to clear. Select an event to count using PERFSEL3">,
    ], "Bus fabric performance counter 3">,
    Register<"PERFSEL3", 0x24, 32, [
      Field<"PERFSEL3", 0, 5, ReadWrite, "Select an event for PERFCTR3. Count either contested accesses, or all accesses, on a downstream port of the main crossbar.", [
        Enum<"apb_contested", 0>,
        Enum<"apb", 1>,
        Enum<"fastperi_contested", 2>,
        Enum<"fastperi", 3>,
        Enum<"sram5_contested", 4>,
        Enum<"sram5", 5>,
        Enum<"sram4_contested", 6>,
        Enum<"sram4", 7>,
        Enum<"sram3_contested", 8>,
        Enum<"sram3", 9>,
        Enum<"sram2_contested", 10>,
        Enum<"sram2", 11>,
        Enum<"sram1_contested", 12>,
        Enum<"sram1", 13>,
        Enum<"sram0_contested", 14>,
        Enum<"sram0", 15>,
        Enum<"xip_main_contested", 16>,
        Enum<"xip_main", 17>,
        Enum<"rom_contested", 18>,
        Enum<"rom", 19>,
      ]>,
    ], "Bus fabric performance event select for PERFCTR3">,
  ];
}

class BUSCTRLInstance<string Name, int Base> : PeripheralInstance<Name, Base, BUSCTRLPeripheral>;
def BUSCTRL : BUSCTRLInstance<"BUSCTRL", 0x40030000>;

#endif // _PERIPHERALS_BUSCTRL_TD
