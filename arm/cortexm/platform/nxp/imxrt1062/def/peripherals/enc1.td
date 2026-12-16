#ifndef _PERIPHERALS_ENC1_TD
#define _PERIPHERALS_ENC1_TD

include "base.td"

def ENC1Peripheral : PeripheralType<"ENC1", "Quadrature Decoder"> {
  let accessWidth = 32;
  let registers = [
    Register<"CTRL", 0x0, 16, [
      Field<"CMPIE", 0, 1, ReadWrite, "Compare Interrupt Enable", [
        Enum<"CMPIE_0", 0, "Compare interrupt is disabled">,
        Enum<"CMPIE_1", 1, "Compare interrupt is enabled">,
      ]>,
      Field<"CMPIRQ", 1, 1, ReadWriteOneToClear, "Compare Interrupt Request", [
        Enum<"CMPIRQ_0", 0, "No match has occurred">,
        Enum<"CMPIRQ_1", 1, "COMP match has occurred">,
      ]>,
      Field<"WDE", 2, 1, ReadWrite, "Watchdog Enable", [
        Enum<"WDE_0", 0, "Watchdog timer is disabled">,
        Enum<"WDE_1", 1, "Watchdog timer is enabled">,
      ]>,
      Field<"DIE", 3, 1, ReadWrite, "Watchdog Timeout Interrupt Enable", [
        Enum<"DIE_0", 0, "Watchdog timer interrupt is disabled">,
        Enum<"DIE_1", 1, "Watchdog timer interrupt is enabled">,
      ]>,
      Field<"DIRQ", 4, 1, ReadWriteOneToClear, "Watchdog Timeout Interrupt Request", [
        Enum<"DIRQ_0", 0, "No interrupt has occurred">,
        Enum<"DIRQ_1", 1, "Watchdog timeout interrupt has occurred">,
      ]>,
      Field<"XNE", 5, 1, ReadWrite, "Use Negative Edge of INDEX Pulse", [
        Enum<"XNE_0", 0, "Use positive transition edge of INDEX pulse">,
        Enum<"XNE_1", 1, "Use negative transition edge of INDEX pulse">,
      ]>,
      Field<"XIP", 6, 1, ReadWrite, "INDEX Triggered Initialization of Position Counters UPOS and LPOS", [
        Enum<"XIP_0", 0, "No action">,
        Enum<"XIP_1", 1, "INDEX pulse initializes the position counter">,
      ]>,
      Field<"XIE", 7, 1, ReadWrite, "INDEX Pulse Interrupt Enable", [
        Enum<"XIE_0", 0, "INDEX pulse interrupt is disabled">,
        Enum<"XIE_1", 1, "INDEX pulse interrupt is enabled">,
      ]>,
      Field<"XIRQ", 8, 1, ReadWriteOneToClear, "INDEX Pulse Interrupt Request", [
        Enum<"XIRQ_0", 0, "No interrupt has occurred">,
        Enum<"XIRQ_1", 1, "INDEX pulse interrupt has occurred">,
      ]>,
      Field<"PH1", 9, 1, ReadWrite, "Enable Signal Phase Count Mode", [
        Enum<"PH1_0", 0, "Use standard quadrature decoder where PHASEA and PHASEB represent a two phase quadrature signal.">,
        Enum<"PH1_1", 1, "Bypass the quadrature decoder. A positive transition of the PHASEA input generates a count signal. The PHASEB input and the REV bit control the counter direction. If CTRL[REV] = 0, PHASEB = 0, then count up If CTRL[REV] = 0, PHASEB = 1, then count down If CTRL[REV] = 1, PHASEB = 0, then count down If CTRL[REV] = 1, PHASEB = 1, then count up">,
      ]>,
      Field<"REV", 10, 1, ReadWrite, "Enable Reverse Direction Counting", [
        Enum<"REV_0", 0, "Count normally">,
        Enum<"REV_1", 1, "Count in the reverse direction">,
      ]>,
      Field<"SWIP", 11, 1, ReadWrite, "Software Triggered Initialization of Position Counters UPOS and LPOS", [
        Enum<"SWIP_0", 0, "No action">,
        Enum<"SWIP_1", 1, "Initialize position counter">,
      ]>,
      Field<"HNE", 12, 1, ReadWrite, "Use Negative Edge of HOME Input", [
        Enum<"HNE_0", 0, "Use positive going edge-to-trigger initialization of position counters UPOS and LPOS">,
        Enum<"HNE_1", 1, "Use negative going edge-to-trigger initialization of position counters UPOS and LPOS">,
      ]>,
      Field<"HIP", 13, 1, ReadWrite, "Enable HOME to Initialize Position Counters UPOS and LPOS", [
        Enum<"HIP_0", 0, "No action">,
        Enum<"HIP_1", 1, "HOME signal initializes the position counter">,
      ]>,
      Field<"HIE", 14, 1, ReadWrite, "HOME Interrupt Enable", [
        Enum<"HIE_0", 0, "Disable HOME interrupts">,
        Enum<"HIE_1", 1, "Enable HOME interrupts">,
      ]>,
      Field<"HIRQ", 15, 1, ReadWriteOneToClear, "HOME Signal Transition Interrupt Request", [
        Enum<"HIRQ_0", 0, "No interrupt">,
        Enum<"HIRQ_1", 1, "HOME signal transition interrupt request">,
      ]>,
    ], "Control Register">,
    Register<"FILT", 0x2, 16, [
      Field<"FILT_PER", 0, 8, ReadWrite, "Input Filter Sample Period">,
      Field<"FILT_CNT", 8, 3, ReadWrite, "Input Filter Sample Count">,
    ], "Input Filter Register">,
    Register<"WTR", 0x4, 16, [
      Field<"WDOG", 0, 16, ReadWrite, "WDOG[15:0] is a binary representation of the number of clock cycles plus one that the watchdog timer counts before timing out and optionally generating an interrupt">,
    ], "Watchdog Timeout Register">,
    Register<"POSD", 0x6, 16, [
      Field<"POSD", 0, 16, ReadWrite, "This read/write register contains the position change in value occurring between each read of the position register">,
    ], "Position Difference Counter Register">,
    Register<"POSDH", 0x8, 16, [
      Field<"POSDH", 0, 16, Read, "This read-only register contains a snapshot of the value of the POSD register">,
    ], "Position Difference Hold Register">,
    Register<"REV", 0xa, 16, [
      Field<"REV", 0, 16, ReadWrite, "This read/write register contains the current value of the revolution counter.">,
    ], "Revolution Counter Register">,
    Register<"REVH", 0xc, 16, [
      Field<"REVH", 0, 16, Read, "This read-only register contains a snapshot of the value of the REV register.">,
    ], "Revolution Hold Register">,
    Register<"UPOS", 0xe, 16, [
      Field<"POS", 0, 16, ReadWrite, "This read/write register contains the upper (most significant) half of the position counter">,
    ], "Upper Position Counter Register">,
    Register<"LPOS", 0x10, 16, [
      Field<"POS", 0, 16, ReadWrite, "This read/write register contains the lower (least significant) half of the position counter">,
    ], "Lower Position Counter Register">,
    Register<"UPOSH", 0x12, 16, [
      Field<"POSH", 0, 16, Read, "This read-only register contains a snapshot of the UPOS register.">,
    ], "Upper Position Hold Register">,
    Register<"LPOSH", 0x14, 16, [
      Field<"POSH", 0, 16, Read, "This read-only register contains a snapshot of the LPOS register.">,
    ], "Lower Position Hold Register">,
    Register<"UINIT", 0x16, 16, [
      Field<"INIT", 0, 16, ReadWrite, "This read/write register contains the value to be used to initialize the upper half of the position counter (UPOS)">,
    ], "Upper Initialization Register">,
    Register<"LINIT", 0x18, 16, [
      Field<"INIT", 0, 16, ReadWrite, "This read/write register contains the value to be used to initialize the lower half of the position counter (LPOS)">,
    ], "Lower Initialization Register">,
    Register<"IMR", 0x1a, 16, [
      Field<"HOME", 0, 1, Read, "This is the raw HOME input.">,
      Field<"INDEX", 1, 1, Read, "This is the raw INDEX input.">,
      Field<"PHB", 2, 1, Read, "This is the raw PHASEB input.">,
      Field<"PHA", 3, 1, Read, "This is the raw PHASEA input.">,
      Field<"FHOM", 4, 1, Read, "This is the filtered version of HOME input.">,
      Field<"FIND", 5, 1, Read, "This is the filtered version of INDEX input.">,
      Field<"FPHB", 6, 1, Read, "This is the filtered version of PHASEB input.">,
      Field<"FPHA", 7, 1, Read, "This is the filtered version of PHASEA input.">,
    ], "Input Monitor Register">,
    Register<"TST", 0x1c, 16, [
      Field<"TEST_COUNT", 0, 8, ReadWrite, "These bits hold the number of quadrature advances to generate.">,
      Field<"TEST_PERIOD", 8, 5, ReadWrite, "These bits hold the period of quadrature phase in IPBus clock cycles.">,
      Field<"QDN", 13, 1, ReadWrite, "Quadrature Decoder Negative Signal", [
        Enum<"QDN_0", 0, "Leaves quadrature decoder signal in a positive direction">,
        Enum<"QDN_1", 1, "Generates a negative quadrature decoder signal">,
      ]>,
      Field<"TCE", 14, 1, ReadWrite, "Test Counter Enable", [
        Enum<"TCE_0", 0, "Test count is not enabled">,
        Enum<"TCE_1", 1, "Test count is enabled">,
      ]>,
      Field<"TEN", 15, 1, ReadWrite, "Test Mode Enable", [
        Enum<"TEN_0", 0, "Test module is not enabled">,
        Enum<"TEN_1", 1, "Test module is enabled">,
      ]>,
    ], "Test Register">,
    Register<"CTRL2", 0x1e, 16, [
      Field<"UPDHLD", 0, 1, ReadWrite, "Update Hold Registers", [
        Enum<"UPDHLD_0", 0, "Disable updates of hold registers on rising edge of TRIGGER">,
        Enum<"UPDHLD_1", 1, "Enable updates of hold registers on rising edge of TRIGGER">,
      ]>,
      Field<"UPDPOS", 1, 1, ReadWrite, "Update Position Registers", [
        Enum<"UPDPOS_0", 0, "No action for POSD, REV, UPOS and LPOS on rising edge of TRIGGER">,
        Enum<"UPDPOS_1", 1, "Clear POSD, REV, UPOS and LPOS on rising edge of TRIGGER">,
      ]>,
      Field<"MOD", 2, 1, ReadWrite, "Enable Modulo Counting", [
        Enum<"MOD_0", 0, "Disable modulo counting">,
        Enum<"MOD_1", 1, "Enable modulo counting">,
      ]>,
      Field<"DIR", 3, 1, Read, "Count Direction Flag", [
        Enum<"DIR_0", 0, "Last count was in the down direction">,
        Enum<"DIR_1", 1, "Last count was in the up direction">,
      ]>,
      Field<"RUIE", 4, 1, ReadWrite, "Roll-under Interrupt Enable", [
        Enum<"RUIE_0", 0, "Roll-under interrupt is disabled">,
        Enum<"RUIE_1", 1, "Roll-under interrupt is enabled">,
      ]>,
      Field<"RUIRQ", 5, 1, ReadWriteOneToClear, "Roll-under Interrupt Request", [
        Enum<"RUIRQ_0", 0, "No roll-under has occurred">,
        Enum<"RUIRQ_1", 1, "Roll-under has occurred">,
      ]>,
      Field<"ROIE", 6, 1, ReadWrite, "Roll-over Interrupt Enable", [
        Enum<"ROIE_0", 0, "Roll-over interrupt is disabled">,
        Enum<"ROIE_1", 1, "Roll-over interrupt is enabled">,
      ]>,
      Field<"ROIRQ", 7, 1, ReadWriteOneToClear, "Roll-over Interrupt Request", [
        Enum<"ROIRQ_0", 0, "No roll-over has occurred">,
        Enum<"ROIRQ_1", 1, "Roll-over has occurred">,
      ]>,
      Field<"REVMOD", 8, 1, ReadWrite, "Revolution Counter Modulus Enable", [
        Enum<"REVMOD_0", 0, "Use INDEX pulse to increment/decrement revolution counter (REV).">,
        Enum<"REVMOD_1", 1, "Use modulus counting roll-over/under to increment/decrement revolution counter (REV).">,
      ]>,
      Field<"OUTCTL", 9, 1, ReadWrite, "Output Control", [
        Enum<"OUTCTL_0", 0, "POSMATCH pulses when a match occurs between the position counters (POS) and the compare value (COMP).">,
        Enum<"OUTCTL_1", 1, "POSMATCH pulses when the UPOS, LPOS, REV, or POSD registers are read.">,
      ]>,
      Field<"SABIE", 10, 1, ReadWrite, "Simultaneous PHASEA and PHASEB Change Interrupt Enable", [
        Enum<"SABIE_0", 0, "Simultaneous PHASEA and PHASEB change interrupt disabled.">,
        Enum<"SABIE_1", 1, "Simultaneous PHASEA and PHASEB change interrupt enabled.">,
      ]>,
      Field<"SABIRQ", 11, 1, ReadWriteOneToClear, "Simultaneous PHASEA and PHASEB Change Interrupt Request", [
        Enum<"SABIRQ_0", 0, "No simultaneous change of PHASEA and PHASEB has occurred.">,
        Enum<"SABIRQ_1", 1, "A simultaneous change of PHASEA and PHASEB has occurred.">,
      ]>,
    ], "Control 2 Register">,
    Register<"UMOD", 0x20, 16, [
      Field<"MOD", 0, 16, ReadWrite, "This read/write register contains the upper (most significant) half of the modulus register">,
    ], "Upper Modulus Register">,
    Register<"LMOD", 0x22, 16, [
      Field<"MOD", 0, 16, ReadWrite, "This read/write register contains the lower (least significant) half of the modulus register">,
    ], "Lower Modulus Register">,
    Register<"UCOMP", 0x24, 16, [
      Field<"COMP", 0, 16, ReadWrite, "This read/write register contains the upper (most significant) half of the position compare register">,
    ], "Upper Position Compare Register">,
    Register<"LCOMP", 0x26, 16, [
      Field<"COMP", 0, 16, ReadWrite, "This read/write register contains the lower (least significant) half of the position compare register">,
    ], "Lower Position Compare Register">,
  ];
}

class ENC1Instance<string Name, int Base> : PeripheralInstance<Name, Base, ENC1Peripheral>;
def ENC1 : ENC1Instance<"ENC1", 0x403c8000>;
def ENC2 : ENC1Instance<"ENC2", 0x403cc000>;
def ENC3 : ENC1Instance<"ENC3", 0x403d0000>;
def ENC4 : ENC1Instance<"ENC4", 0x403d4000>;

#endif // _PERIPHERALS_ENC1_TD
