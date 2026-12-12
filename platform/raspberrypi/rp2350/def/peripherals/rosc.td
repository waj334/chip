#ifndef _PERIPHERALS_ROSC_TD
#define _PERIPHERALS_ROSC_TD

include "base.td"

def ROSCPeripheral : PeripheralType<"ROSC"> {
  let accessWidth = 32;
  let registers = [
    Register<"CTRL", 0x0, 32, [
      Field<"FREQ_RANGE", 0, 12, ReadWrite, "Controls the number of delay stages in the ROSC ring LOW uses stages 0 to 7 MEDIUM uses stages 0 to 5 HIGH uses stages 0 to 3 TOOHIGH uses stages 0 to 1 and should not be used because its frequency exceeds design specifications The clock output will not glitch when changing the range up one step at a time The clock output will glitch when changing the range down Note: the values here are gray coded which is why HIGH comes before TOOHIGH", [
        Enum<"LOW", 4004>,
        Enum<"MEDIUM", 4005>,
        Enum<"HIGH", 4007>,
        Enum<"TOOHIGH", 4006>,
      ]>,
      Field<"ENABLE", 12, 12, ReadWrite, "On power-up this field is initialised to ENABLE The system clock must be switched to another source before setting this field to DISABLE otherwise the chip will lock up The 12-bit code is intended to give some protection against accidental writes. An invalid setting will enable the oscillator.", [
        Enum<"DISABLE", 3358>,
        Enum<"ENABLE", 4011>,
      ]>,
    ], "Ring Oscillator control">,
    Register<"FREQA", 0x4, 32, [
      Field<"DS0", 0, 3, ReadWrite, "Stage 0 drive strength">,
      Field<"DS0_RANDOM", 3, 1, ReadWrite, "Randomises the stage 0 drive strength">,
      Field<"DS1", 4, 3, ReadWrite, "Stage 1 drive strength">,
      Field<"DS1_RANDOM", 7, 1, ReadWrite, "Randomises the stage 1 drive strength">,
      Field<"DS2", 8, 3, ReadWrite, "Stage 2 drive strength">,
      Field<"DS3", 12, 3, ReadWrite, "Stage 3 drive strength">,
      Field<"PASSWD", 16, 16, ReadWrite, "Set to 0x9696 to apply the settings Any other value in this field will set all drive strengths to 0", [
        Enum<"PASS", 38550>,
      ]>,
    ], "The FREQA & FREQB registers control the frequency by controlling the drive strength of each stage The drive strength has 4 levels determined by the number of bits set Increasing the number of bits set increases the drive strength and increases the oscillation frequency 0 bits set is the default drive strength 1 bit set doubles the drive strength 2 bits set triples drive strength 3 bits set quadruples drive strength For frequency randomisation set both DS0_RANDOM=1 & DS1_RANDOM=1">,
    Register<"FREQB", 0x8, 32, [
      Field<"DS4", 0, 3, ReadWrite, "Stage 4 drive strength">,
      Field<"DS5", 4, 3, ReadWrite, "Stage 5 drive strength">,
      Field<"DS6", 8, 3, ReadWrite, "Stage 6 drive strength">,
      Field<"DS7", 12, 3, ReadWrite, "Stage 7 drive strength">,
      Field<"PASSWD", 16, 16, ReadWrite, "Set to 0x9696 to apply the settings Any other value in this field will set all drive strengths to 0", [
        Enum<"PASS", 38550>,
      ]>,
    ], "For a detailed description see freqa register">,
    Register<"RANDOM", 0xc, 32, [
      Field<"SEED", 0, 32, ReadWrite>,
    ], "Loads a value to the LFSR randomiser">,
    Register<"DORMANT", 0x10, 32, [
      Field<"DORMANT", 0, 32, ReadWrite, "This is used to save power by pausing the ROSC On power-up this field is initialised to WAKE An invalid write will also select WAKE Warning: setup the irq before selecting dormant mode", [
        Enum<"DORMANT", 1668246881>,
        Enum<"WAKE", 2002873189>,
      ]>,
    ], "Ring Oscillator pause control">,
    Register<"DIV", 0x14, 32, [
      Field<"DIV", 0, 16, ReadWrite, "set to 0xaa00 + div where div = 0 divides by 256 div = 1-255 divides by div any other value sets div=256 this register resets to div=32", [
        Enum<"PASS", 43520>,
      ]>,
    ], "Controls the output divider">,
    Register<"PHASE", 0x18, 32, [
      Field<"SHIFT", 0, 2, ReadWrite, "phase shift the phase-shifted output by SHIFT input clocks this can be changed on-the-fly must be set to 0 before setting div=1">,
      Field<"FLIP", 2, 1, ReadWrite, "invert the phase-shifted output this is ignored when div=1">,
      Field<"ENABLE", 3, 1, ReadWrite, "enable the phase-shifted output this can be changed on-the-fly">,
      Field<"PASSWD", 4, 8, ReadWrite, "set to 0xaa any other value enables the output with shift=0">,
    ], "Controls the phase shifted output">,
    Register<"STATUS", 0x1c, 32, [
      Field<"ENABLED", 12, 1, Read, "Oscillator is enabled but not necessarily running and stable this resets to 0 but transitions to 1 during chip startup">,
      Field<"DIV_RUNNING", 16, 1, Read, "post-divider is running this resets to 0 but transitions to 1 during chip startup">,
      Field<"BADWRITE", 24, 1, ReadWriteOneToClear, "An invalid value has been written to CTRL_ENABLE or CTRL_FREQ_RANGE or FREQA or FREQB or DIV or PHASE or DORMANT">,
      Field<"STABLE", 31, 1, Read, "Oscillator is running and stable">,
    ], "Ring Oscillator Status">,
    Register<"RANDOMBIT", 0x20, 32, [
      Field<"RANDOMBIT", 0, 1, Read>,
    ], "This just reads the state of the oscillator output so randomness is compromised if the ring oscillator is stopped or run at a harmonic of the bus frequency">,
    Register<"COUNT", 0x24, 32, [
      Field<"COUNT", 0, 16, ReadWrite>,
    ], "A down counter running at the ROSC frequency which counts to zero and stops. To start the counter write a non-zero value. Can be used for short software pauses when setting up time sensitive hardware.">,
  ];
}

class ROSCInstance<string Name, int Base> : PeripheralInstance<Name, Base, ROSCPeripheral>;
def ROSC : ROSCInstance<"ROSC", 0x400e8000>;

#endif // _PERIPHERALS_ROSC_TD
