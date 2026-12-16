#ifndef _PERIPHERALS_FLEXIO1_TD
#define _PERIPHERALS_FLEXIO1_TD

include "base.td"

def FLEXIO1Peripheral : PeripheralType<"FLEXIO1", "FLEXIO"> {
  let accessWidth = 32;
  let registers = [
    Register<"VERID", 0x0, 32, [
      Field<"FEATURE", 0, 16, Read, "Feature Specification Number", [
        Enum<"FEATURE_0", 0, "Standard features implemented.">,
        Enum<"FEATURE_1", 1, "Supports state, logic and parallel modes.">,
      ]>,
      Field<"MINOR", 16, 8, Read, "Minor Version Number">,
      Field<"MAJOR", 24, 8, Read, "Major Version Number">,
    ], "Version ID Register">,
    Register<"PARAM", 0x4, 32, [
      Field<"SHIFTER", 0, 8, Read, "Shifter Number">,
      Field<"TIMER", 8, 8, Read, "Timer Number">,
      Field<"PIN", 16, 8, Read, "Pin Number">,
      Field<"TRIGGER", 24, 8, Read, "Trigger Number">,
    ], "Parameter Register">,
    Register<"CTRL", 0x8, 32, [
      Field<"FLEXEN", 0, 1, ReadWrite, "FlexIO Enable", [
        Enum<"FLEXEN_0", 0, "FlexIO module is disabled.">,
        Enum<"FLEXEN_1", 1, "FlexIO module is enabled.">,
      ]>,
      Field<"SWRST", 1, 1, ReadWrite, "Software Reset", [
        Enum<"SWRST_0", 0, "Software reset is disabled">,
        Enum<"SWRST_1", 1, "Software reset is enabled, all FlexIO registers except the Control Register are reset.">,
      ]>,
      Field<"FASTACC", 2, 1, ReadWrite, "Fast Access", [
        Enum<"FASTACC_0", 0, "Configures for normal register accesses to FlexIO">,
        Enum<"FASTACC_1", 1, "Configures for fast register accesses to FlexIO">,
      ]>,
      Field<"DBGE", 30, 1, ReadWrite, "Debug Enable", [
        Enum<"DBGE_0", 0, "FlexIO is disabled in debug modes.">,
        Enum<"DBGE_1", 1, "FlexIO is enabled in debug modes">,
      ]>,
      Field<"DOZEN", 31, 1, ReadWrite, "Doze Enable", [
        Enum<"DOZEN_0", 0, "FlexIO enabled in Doze modes.">,
        Enum<"DOZEN_1", 1, "FlexIO disabled in Doze modes.">,
      ]>,
    ], "FlexIO Control Register">,
    Register<"PIN", 0xc, 32, [
      Field<"PDI", 0, 16, Read, "Pin Data Input">,
    ], "Pin State Register">,
    Register<"SHIFTSTAT", 0x10, 32, [
      Field<"SSF", 0, 4, ReadWriteOneToClear, "Shifter Status Flag">,
    ], "Shifter Status Register">,
    Register<"SHIFTERR", 0x14, 32, [
      Field<"SEF", 0, 4, ReadWriteOneToClear, "Shifter Error Flags">,
    ], "Shifter Error Register">,
    Register<"TIMSTAT", 0x18, 32, [
      Field<"TSF", 0, 4, ReadWriteOneToClear, "Timer Status Flags">,
    ], "Timer Status Register">,
    Register<"SHIFTSIEN", 0x20, 32, [
      Field<"SSIE", 0, 4, ReadWrite, "Shifter Status Interrupt Enable">,
    ], "Shifter Status Interrupt Enable">,
    Register<"SHIFTEIEN", 0x24, 32, [
      Field<"SEIE", 0, 4, ReadWrite, "Shifter Error Interrupt Enable">,
    ], "Shifter Error Interrupt Enable">,
    Register<"TIMIEN", 0x28, 32, [
      Field<"TEIE", 0, 4, ReadWrite, "Timer Status Interrupt Enable">,
    ], "Timer Interrupt Enable Register">,
    Register<"SHIFTSDEN", 0x30, 32, [
      Field<"SSDE", 0, 4, ReadWrite, "Shifter Status DMA Enable">,
    ], "Shifter Status DMA Enable">,
    Register<"SHIFTSTATE", 0x40, 32, [
      Field<"STATE", 0, 3, ReadWrite, "Current State Pointer">,
    ], "Shifter State Register">,
    RepeatingRegister<"SHIFTCTL", 4, 0x80, 32, [
      Field<"SMOD", 0, 3, ReadWrite, "Shifter Mode", [
        Enum<"SMOD_0", 0, "Disabled.">,
        Enum<"SMOD_1", 1, "Receive mode. Captures the current Shifter content into the SHIFTBUF on expiration of the Timer.">,
        Enum<"SMOD_2", 2, "Transmit mode. Load SHIFTBUF contents into the Shifter on expiration of the Timer.">,
        Enum<"SMOD_4", 4, "Match Store mode. Shifter data is compared to SHIFTBUF content on expiration of the Timer.">,
        Enum<"SMOD_5", 5, "Match Continuous mode. Shifter data is continuously compared to SHIFTBUF contents.">,
        Enum<"SMOD_6", 6, "State mode. SHIFTBUF contents are used for storing programmable state attributes.">,
        Enum<"SMOD_7", 7, "Logic mode. SHIFTBUF contents are used for implementing programmable logic look up table.">,
      ]>,
      Field<"PINPOL", 7, 1, ReadWrite, "Shifter Pin Polarity", [
        Enum<"PINPOL_0", 0, "Pin is active high">,
        Enum<"PINPOL_1", 1, "Pin is active low">,
      ]>,
      Field<"PINSEL", 8, 4, ReadWrite, "Shifter Pin Select">,
      Field<"PINCFG", 16, 2, ReadWrite, "Shifter Pin Configuration", [
        Enum<"PINCFG_0", 0, "Shifter pin output disabled">,
        Enum<"PINCFG_1", 1, "Shifter pin open drain or bidirectional output enable">,
        Enum<"PINCFG_2", 2, "Shifter pin bidirectional output data">,
        Enum<"PINCFG_3", 3, "Shifter pin output">,
      ]>,
      Field<"TIMPOL", 23, 1, ReadWrite, "Timer Polarity", [
        Enum<"TIMPOL_0", 0, "Shift on posedge of Shift clock">,
        Enum<"TIMPOL_1", 1, "Shift on negedge of Shift clock">,
      ]>,
      Field<"TIMSEL", 24, 2, ReadWrite, "Timer Select">,
    ], "Shifter Control N Register">,
    RepeatingRegister<"SHIFTCFG", 4, 0x100, 32, [
      Field<"SSTART", 0, 2, ReadWrite, "Shifter Start bit", [
        Enum<"SSTART_0", 0, "Start bit disabled for transmitter/receiver/match store, transmitter loads data on enable">,
        Enum<"SSTART_1", 1, "Start bit disabled for transmitter/receiver/match store, transmitter loads data on first shift">,
        Enum<"SSTART_2", 2, "Transmitter outputs start bit value 0 before loading data on first shift, receiver/match store sets error flag if start bit is not 0">,
        Enum<"SSTART_3", 3, "Transmitter outputs start bit value 1 before loading data on first shift, receiver/match store sets error flag if start bit is not 1">,
      ]>,
      Field<"SSTOP", 4, 2, ReadWrite, "Shifter Stop bit", [
        Enum<"SSTOP_0", 0, "Stop bit disabled for transmitter/receiver/match store">,
        Enum<"SSTOP_2", 2, "Transmitter outputs stop bit value 0 on store, receiver/match store sets error flag if stop bit is not 0">,
        Enum<"SSTOP_3", 3, "Transmitter outputs stop bit value 1 on store, receiver/match store sets error flag if stop bit is not 1">,
      ]>,
      Field<"INSRC", 8, 1, ReadWrite, "Input Source", [
        Enum<"INSRC_0", 0, "Pin">,
        Enum<"INSRC_1", 1, "Shifter N+1 Output">,
      ]>,
      Field<"PWIDTH", 16, 4, ReadWrite, "Parallel Width">,
    ], "Shifter Configuration N Register">,
    RepeatingRegister<"SHIFTBUF", 4, 0x200, 32, [
      Field<"SHIFTBUF", 0, 32, ReadWrite, "Shift Buffer">,
    ], "Shifter Buffer N Register">,
    RepeatingRegister<"SHIFTBUFBIS", 4, 0x280, 32, [
      Field<"SHIFTBUFBIS", 0, 32, ReadWrite, "Shift Buffer">,
    ], "Shifter Buffer N Bit Swapped Register">,
    RepeatingRegister<"SHIFTBUFBYS", 4, 0x300, 32, [
      Field<"SHIFTBUFBYS", 0, 32, ReadWrite, "Shift Buffer">,
    ], "Shifter Buffer N Byte Swapped Register">,
    RepeatingRegister<"SHIFTBUFBBS", 4, 0x380, 32, [
      Field<"SHIFTBUFBBS", 0, 32, ReadWrite, "Shift Buffer">,
    ], "Shifter Buffer N Bit Byte Swapped Register">,
    RepeatingRegister<"TIMCTL", 4, 0x400, 32, [
      Field<"TIMOD", 0, 2, ReadWrite, "Timer Mode", [
        Enum<"TIMOD_0", 0, "Timer Disabled.">,
        Enum<"TIMOD_1", 1, "Dual 8-bit counters baud mode.">,
        Enum<"TIMOD_2", 2, "Dual 8-bit counters PWM high mode.">,
        Enum<"TIMOD_3", 3, "Single 16-bit counter mode.">,
      ]>,
      Field<"PINPOL", 7, 1, ReadWrite, "Timer Pin Polarity", [
        Enum<"PINPOL_0", 0, "Pin is active high">,
        Enum<"PINPOL_1", 1, "Pin is active low">,
      ]>,
      Field<"PINSEL", 8, 4, ReadWrite, "Timer Pin Select">,
      Field<"PINCFG", 16, 2, ReadWrite, "Timer Pin Configuration", [
        Enum<"PINCFG_0", 0, "Timer pin output disabled">,
        Enum<"PINCFG_1", 1, "Timer pin open drain or bidirectional output enable">,
        Enum<"PINCFG_2", 2, "Timer pin bidirectional output data">,
        Enum<"PINCFG_3", 3, "Timer pin output">,
      ]>,
      Field<"TRGSRC", 22, 1, ReadWrite, "Trigger Source", [
        Enum<"TRGSRC_0", 0, "External trigger selected">,
        Enum<"TRGSRC_1", 1, "Internal trigger selected">,
      ]>,
      Field<"TRGPOL", 23, 1, ReadWrite, "Trigger Polarity", [
        Enum<"TRGPOL_0", 0, "Trigger active high">,
        Enum<"TRGPOL_1", 1, "Trigger active low">,
      ]>,
      Field<"TRGSEL", 24, 5, ReadWrite, "Trigger Select">,
    ], "Timer Control N Register">,
    RepeatingRegister<"TIMCFG", 4, 0x480, 32, [
      Field<"TSTART", 1, 1, ReadWrite, "Timer Start Bit", [
        Enum<"TSTART_0", 0, "Start bit disabled">,
        Enum<"TSTART_1", 1, "Start bit enabled">,
      ]>,
      Field<"TSTOP", 4, 2, ReadWrite, "Timer Stop Bit", [
        Enum<"TSTOP_0", 0, "Stop bit disabled">,
        Enum<"TSTOP_1", 1, "Stop bit is enabled on timer compare">,
        Enum<"TSTOP_2", 2, "Stop bit is enabled on timer disable">,
        Enum<"TSTOP_3", 3, "Stop bit is enabled on timer compare and timer disable">,
      ]>,
      Field<"TIMENA", 8, 3, ReadWrite, "Timer Enable", [
        Enum<"TIMENA_0", 0, "Timer always enabled">,
        Enum<"TIMENA_1", 1, "Timer enabled on Timer N-1 enable">,
        Enum<"TIMENA_2", 2, "Timer enabled on Trigger high">,
        Enum<"TIMENA_3", 3, "Timer enabled on Trigger high and Pin high">,
        Enum<"TIMENA_4", 4, "Timer enabled on Pin rising edge">,
        Enum<"TIMENA_5", 5, "Timer enabled on Pin rising edge and Trigger high">,
        Enum<"TIMENA_6", 6, "Timer enabled on Trigger rising edge">,
        Enum<"TIMENA_7", 7, "Timer enabled on Trigger rising or falling edge">,
      ]>,
      Field<"TIMDIS", 12, 3, ReadWrite, "Timer Disable", [
        Enum<"TIMDIS_0", 0, "Timer never disabled">,
        Enum<"TIMDIS_1", 1, "Timer disabled on Timer N-1 disable">,
        Enum<"TIMDIS_2", 2, "Timer disabled on Timer compare (upper 8-bits match and decrement)">,
        Enum<"TIMDIS_3", 3, "Timer disabled on Timer compare (upper 8-bits match and decrement) and Trigger Low">,
        Enum<"TIMDIS_4", 4, "Timer disabled on Pin rising or falling edge">,
        Enum<"TIMDIS_5", 5, "Timer disabled on Pin rising or falling edge provided Trigger is high">,
        Enum<"TIMDIS_6", 6, "Timer disabled on Trigger falling edge">,
      ]>,
      Field<"TIMRST", 16, 3, ReadWrite, "Timer Reset", [
        Enum<"TIMRST_0", 0, "Timer never reset">,
        Enum<"TIMRST_2", 2, "Timer reset on Timer Pin equal to Timer Output">,
        Enum<"TIMRST_3", 3, "Timer reset on Timer Trigger equal to Timer Output">,
        Enum<"TIMRST_4", 4, "Timer reset on Timer Pin rising edge">,
        Enum<"TIMRST_6", 6, "Timer reset on Trigger rising edge">,
        Enum<"TIMRST_7", 7, "Timer reset on Trigger rising or falling edge">,
      ]>,
      Field<"TIMDEC", 20, 2, ReadWrite, "Timer Decrement", [
        Enum<"TIMDEC_0", 0, "Decrement counter on FlexIO clock, Shift clock equals Timer output.">,
        Enum<"TIMDEC_1", 1, "Decrement counter on Trigger input (both edges), Shift clock equals Timer output.">,
        Enum<"TIMDEC_2", 2, "Decrement counter on Pin input (both edges), Shift clock equals Pin input.">,
        Enum<"TIMDEC_3", 3, "Decrement counter on Trigger input (both edges), Shift clock equals Trigger input.">,
      ]>,
      Field<"TIMOUT", 24, 2, ReadWrite, "Timer Output", [
        Enum<"TIMOUT_0", 0, "Timer output is logic one when enabled and is not affected by timer reset">,
        Enum<"TIMOUT_1", 1, "Timer output is logic zero when enabled and is not affected by timer reset">,
        Enum<"TIMOUT_2", 2, "Timer output is logic one when enabled and on timer reset">,
        Enum<"TIMOUT_3", 3, "Timer output is logic zero when enabled and on timer reset">,
      ]>,
    ], "Timer Configuration N Register">,
    RepeatingRegister<"TIMCMP", 4, 0x500, 32, [
      Field<"CMP", 0, 16, ReadWrite, "Timer Compare Value">,
    ], "Timer Compare N Register">,
    RepeatingRegister<"SHIFTBUFNBS", 4, 0x680, 32, [
      Field<"SHIFTBUFNBS", 0, 32, ReadWrite, "Shift Buffer">,
    ], "Shifter Buffer N Nibble Byte Swapped Register">,
    RepeatingRegister<"SHIFTBUFHWS", 4, 0x700, 32, [
      Field<"SHIFTBUFHWS", 0, 32, ReadWrite, "Shift Buffer">,
    ], "Shifter Buffer N Half Word Swapped Register">,
    RepeatingRegister<"SHIFTBUFNIS", 4, 0x780, 32, [
      Field<"SHIFTBUFNIS", 0, 32, ReadWrite, "Shift Buffer">,
    ], "Shifter Buffer N Nibble Swapped Register">,
  ];
}

class FLEXIO1Instance<string Name, int Base> : PeripheralInstance<Name, Base, FLEXIO1Peripheral>;
def FLEXIO1 : FLEXIO1Instance<"FLEXIO1", 0x401ac000>;
def FLEXIO2 : FLEXIO1Instance<"FLEXIO2", 0x401b0000>;
def FLEXIO3 : FLEXIO1Instance<"FLEXIO3", 0x42020000>;

#endif // _PERIPHERALS_FLEXIO1_TD
