#ifndef _PERIPHERALS_ATSAMX5X_CCL_TD
#define _PERIPHERALS_ATSAMX5X_CCL_TD

include "base.td"

def CCLPeripheral : PeripheralType<"CCL", "Configurable Custom Logic"> {
  let registers = [
    Register<"CTRL", 0x0, 8, [
      Field<"SWRST", 0, 1, ReadWriteOneToSet, "Software Reset">,
      Field<"ENABLE", 1, 1, ReadWrite, "Enable">,
      Field<"RUNSTDBY", 6, 1, ReadWrite, "Run in Standby">,
    ], "Control">,
    RepeatingRegister<"SEQCTRL", 2, 0x4, 8, [
      Field<"SEQSEL", 0, 4, ReadWrite, "Sequential Selection", [
        Enum<"DISABLE", 0, "Sequential logic is disabled">,
        Enum<"DFF", 1, "D flip flop">,
        Enum<"JK", 2, "JK flip flop">,
        Enum<"LATCH", 3, "D latch">,
        Enum<"RS", 4, "RS latch">,
      ]>,
    ], "SEQ Control x">,
    RepeatingRegister<"LUTCTRL", 4, 0x8, 32, [
      Field<"ENABLE", 1, 1, ReadWrite, "LUT Enable">,
      Field<"FILTSEL", 4, 2, ReadWrite, "Filter Selection", [
        Enum<"DISABLE", 0, "Filter disabled">,
        Enum<"SYNCH", 1, "Synchronizer enabled">,
        Enum<"FILTER", 2, "Filter enabled">,
      ]>,
      Field<"EDGESEL", 7, 1, ReadWrite, "Edge Selection">,
      Field<"INSEL0", 8, 4, ReadWrite, "Input Selection 0", [
        Enum<"MASK", 0, "Masked input">,
        Enum<"FEEDBACK", 1, "Feedback input source">,
        Enum<"LINK", 2, "Linked LUT input source">,
        Enum<"EVENT", 3, "Event input source">,
        Enum<"IO", 4, "I/O pin input source">,
        Enum<"AC", 5, "AC input source">,
        Enum<"TC", 6, "TC input source">,
        Enum<"ALTTC", 7, "Alternate TC input source">,
        Enum<"TCC", 8, "TCC input source">,
        Enum<"SERCOM", 9, "SERCOM input source">,
      ]>,
      Field<"INSEL1", 12, 4, ReadWrite, "Input Selection 1", [
        Enum<"MASK", 0, "Masked input">,
        Enum<"FEEDBACK", 1, "Feedback input source">,
        Enum<"LINK", 2, "Linked LUT input source">,
        Enum<"EVENT", 3, "Event input source">,
        Enum<"IO", 4, "I/O pin input source">,
        Enum<"AC", 5, "AC input source">,
        Enum<"TC", 6, "TC input source">,
        Enum<"ALTTC", 7, "Alternate TC input source">,
        Enum<"TCC", 8, "TCC input source">,
        Enum<"SERCOM", 9, "SERCOM input source">,
      ]>,
      Field<"INSEL2", 16, 4, ReadWrite, "Input Selection 2", [
        Enum<"MASK", 0, "Masked input">,
        Enum<"FEEDBACK", 1, "Feedback input source">,
        Enum<"LINK", 2, "Linked LUT input source">,
        Enum<"EVENT", 3, "Event input source">,
        Enum<"IO", 4, "I/O pin input source">,
        Enum<"AC", 5, "AC input source">,
        Enum<"TC", 6, "TC input source">,
        Enum<"ALTTC", 7, "Alternate TC input source">,
        Enum<"TCC", 8, "TCC input source">,
        Enum<"SERCOM", 9, "SERCOM input source">,
      ]>,
      Field<"INVEI", 20, 1, ReadWrite, "Inverted Event Input Enable">,
      Field<"LUTEI", 21, 1, ReadWrite, "LUT Event Input Enable">,
      Field<"LUTEO", 22, 1, ReadWrite, "LUT Event Output Enable">,
      Field<"TRUTH", 24, 8, ReadWrite, "Truth Value">,
    ], "LUT Control x">,
  ];
}

def CCL : PeripheralInstance<"CCL", 0x42003800, CCLPeripheral>;

#endif // _PERIPHERALS_ATSAMX5X_CCL_TD
