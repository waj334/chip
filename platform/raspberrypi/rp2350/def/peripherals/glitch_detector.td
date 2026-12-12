#ifndef _PERIPHERALS_GLITCH_DETECTOR_TD
#define _PERIPHERALS_GLITCH_DETECTOR_TD

include "base.td"

def GLITCH_DETECTORPeripheral : PeripheralType<"GLITCH_DETECTOR", "Glitch detector controls"> {
  let accessWidth = 32;
  let registers = [
    Register<"ARM", 0x0, 32, [
      Field<"ARM", 0, 16, ReadWrite, "", [
        Enum<"no", 23469, "Do not force the glitch detectors to be armed">,
        Enum<"yes", 0, "Force the glitch detectors to be armed. (Any value other than ARM_NO counts as YES)">,
      ]>,
    ], "Forcibly arm the glitch detectors, if they are not already armed by OTP. When armed, any individual detector trigger will cause a restart of the switched core power domain's power-on reset state machine. Glitch detector triggers are recorded accumulatively in TRIG_STATUS. If the system is reset by a glitch detector trigger, this is recorded in POWMAN_CHIP_RESET. This register is Secure read/write only.">,
    Register<"DISARM", 0x4, 32, [
      Field<"DISARM", 0, 16, ReadWrite, "Forcibly disarm the glitch detectors, if they are armed by OTP. Ignored if ARM is YES. This register is Secure read/write only.", [
        Enum<"no", 0, "Do not disarm the glitch detectors. (Any value other than DISARM_YES counts as NO)">,
        Enum<"yes", 56495, "Disarm the glitch detectors">,
      ]>,
    ], "">,
    Register<"SENSITIVITY", 0x8, 32, [
      Field<"DET0", 0, 2, ReadWrite, "Set sensitivity for detector 0. Higher values are more sensitive.">,
      Field<"DET1", 2, 2, ReadWrite, "Set sensitivity for detector 1. Higher values are more sensitive.">,
      Field<"DET2", 4, 2, ReadWrite, "Set sensitivity for detector 2. Higher values are more sensitive.">,
      Field<"DET3", 6, 2, ReadWrite, "Set sensitivity for detector 3. Higher values are more sensitive.">,
      Field<"DET0_INV", 8, 2, ReadWrite, "Must be the inverse of DET0, else the default value is used.">,
      Field<"DET1_INV", 10, 2, ReadWrite, "Must be the inverse of DET1, else the default value is used.">,
      Field<"DET2_INV", 12, 2, ReadWrite, "Must be the inverse of DET2, else the default value is used.">,
      Field<"DET3_INV", 14, 2, ReadWrite, "Must be the inverse of DET3, else the default value is used.">,
      Field<"DEFAULT", 24, 8, ReadWrite, "", [
        Enum<"yes", 0, "Use the default sensitivity configured in OTP for all detectors. (Any value other than DEFAULT_NO counts as YES)">,
        Enum<"no", 222, "Do not use the default sensitivity configured in OTP. Instead use the value from this register.">,
      ]>,
    ], "Adjust the sensitivity of glitch detectors to values other than their OTP-provided defaults. This register is Secure read/write only.">,
    Register<"LOCK", 0xc, 32, [
      Field<"LOCK", 0, 8, ReadWrite, "Write any nonzero value to disable writes to ARM, DISARM, SENSITIVITY and LOCK. This register is Secure read/write only.">,
    ], "">,
    Register<"TRIG_STATUS", 0x10, 32, [
      Field<"DET0", 0, 1, ReadWriteOneToClear>,
      Field<"DET1", 1, 1, ReadWriteOneToClear>,
      Field<"DET2", 2, 1, ReadWriteOneToClear>,
      Field<"DET3", 3, 1, ReadWriteOneToClear>,
    ], "Set when a detector output triggers. Write-1-clear. (May immediately return high if the detector remains in a failed state. Detectors can only be cleared by a full reset of the switched core power domain.) This register is Secure read/write only.">,
    Register<"TRIG_FORCE", 0x14, 32, [
      Field<"TRIG_FORCE", 0, 4, ReadWriteOneToClear>,
    ], "Simulate the firing of one or more detectors. Writing ones to this register will set the matching bits in STATUS_TRIG. If the glitch detectors are currently armed, writing ones will also immediately reset the switched core power domain, and set the reset reason latches in POWMAN_CHIP_RESET to indicate a glitch detector resets. This register is Secure read/write only.">,
  ];
}

class GLITCH_DETECTORInstance<string Name, int Base> : PeripheralInstance<Name, Base, GLITCH_DETECTORPeripheral>;
def GLITCH_DETECTOR : GLITCH_DETECTORInstance<"GLITCH_DETECTOR", 0x40158000>;

#endif // _PERIPHERALS_GLITCH_DETECTOR_TD
