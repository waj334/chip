#ifndef _PERIPHERALS_TEMPMON_TD
#define _PERIPHERALS_TEMPMON_TD

include "base.td"

def TEMPMONPeripheral : PeripheralType<"TEMPMON", "Temperature Monitor"> {
  let accessWidth = 32;
  let registers = [
    Register<"TEMPSENSE0", 0x180, 32, [
      Field<"POWER_DOWN", 0, 1, ReadWrite, "This bit powers down the temperature sensor.", [
        Enum<"POWER_UP", 0, "Enable power to the temperature sensor.">,
        Enum<"POWER_DOWN", 1, "Power down the temperature sensor.">,
      ]>,
      Field<"MEASURE_TEMP", 1, 1, ReadWrite, "Starts the measurement process", [
        Enum<"STOP", 0, "Do not start the measurement process.">,
        Enum<"START", 1, "Start the measurement process.">,
      ]>,
      Field<"FINISHED", 2, 1, Read, "Indicates that the latest temp is valid", [
        Enum<"INVALID", 0, "Last measurement is not ready yet.">,
        Enum<"VALID", 1, "Last measurement is valid.">,
      ]>,
      Field<"TEMP_CNT", 8, 12, Read, "This bit field contains the last measured temperature count.">,
      Field<"ALARM_VALUE", 20, 12, ReadWrite, "This bit field contains the temperature count (raw sensor output) that will generate a high alarm when TEMP_CNT is smaller than this field">,
    ], "Tempsensor Control Register 0">,
    Register<"TEMPSENSE0_SET", 0x184, 32, [
      Field<"POWER_DOWN", 0, 1, ReadWrite, "This bit powers down the temperature sensor.", [
        Enum<"POWER_UP", 0, "Enable power to the temperature sensor.">,
        Enum<"POWER_DOWN", 1, "Power down the temperature sensor.">,
      ]>,
      Field<"MEASURE_TEMP", 1, 1, ReadWrite, "Starts the measurement process", [
        Enum<"STOP", 0, "Do not start the measurement process.">,
        Enum<"START", 1, "Start the measurement process.">,
      ]>,
      Field<"FINISHED", 2, 1, Read, "Indicates that the latest temp is valid", [
        Enum<"INVALID", 0, "Last measurement is not ready yet.">,
        Enum<"VALID", 1, "Last measurement is valid.">,
      ]>,
      Field<"TEMP_CNT", 8, 12, Read, "This bit field contains the last measured temperature count.">,
      Field<"ALARM_VALUE", 20, 12, ReadWrite, "This bit field contains the temperature count (raw sensor output) that will generate a high alarm when TEMP_CNT is smaller than this field">,
    ], "Tempsensor Control Register 0">,
    Register<"TEMPSENSE0_CLR", 0x188, 32, [
      Field<"POWER_DOWN", 0, 1, ReadWrite, "This bit powers down the temperature sensor.", [
        Enum<"POWER_UP", 0, "Enable power to the temperature sensor.">,
        Enum<"POWER_DOWN", 1, "Power down the temperature sensor.">,
      ]>,
      Field<"MEASURE_TEMP", 1, 1, ReadWrite, "Starts the measurement process", [
        Enum<"STOP", 0, "Do not start the measurement process.">,
        Enum<"START", 1, "Start the measurement process.">,
      ]>,
      Field<"FINISHED", 2, 1, Read, "Indicates that the latest temp is valid", [
        Enum<"INVALID", 0, "Last measurement is not ready yet.">,
        Enum<"VALID", 1, "Last measurement is valid.">,
      ]>,
      Field<"TEMP_CNT", 8, 12, Read, "This bit field contains the last measured temperature count.">,
      Field<"ALARM_VALUE", 20, 12, ReadWrite, "This bit field contains the temperature count (raw sensor output) that will generate a high alarm when TEMP_CNT is smaller than this field">,
    ], "Tempsensor Control Register 0">,
    Register<"TEMPSENSE0_TOG", 0x18c, 32, [
      Field<"POWER_DOWN", 0, 1, ReadWrite, "This bit powers down the temperature sensor.", [
        Enum<"POWER_UP", 0, "Enable power to the temperature sensor.">,
        Enum<"POWER_DOWN", 1, "Power down the temperature sensor.">,
      ]>,
      Field<"MEASURE_TEMP", 1, 1, ReadWrite, "Starts the measurement process", [
        Enum<"STOP", 0, "Do not start the measurement process.">,
        Enum<"START", 1, "Start the measurement process.">,
      ]>,
      Field<"FINISHED", 2, 1, Read, "Indicates that the latest temp is valid", [
        Enum<"INVALID", 0, "Last measurement is not ready yet.">,
        Enum<"VALID", 1, "Last measurement is valid.">,
      ]>,
      Field<"TEMP_CNT", 8, 12, Read, "This bit field contains the last measured temperature count.">,
      Field<"ALARM_VALUE", 20, 12, ReadWrite, "This bit field contains the temperature count (raw sensor output) that will generate a high alarm when TEMP_CNT is smaller than this field">,
    ], "Tempsensor Control Register 0">,
    Register<"TEMPSENSE1", 0x190, 32, [
      Field<"MEASURE_FREQ", 0, 16, ReadWrite, "This bits determines how many RTC clocks to wait before automatically repeating a temperature measurement">,
    ], "Tempsensor Control Register 1">,
    Register<"TEMPSENSE1_SET", 0x194, 32, [
      Field<"MEASURE_FREQ", 0, 16, ReadWrite, "This bits determines how many RTC clocks to wait before automatically repeating a temperature measurement">,
    ], "Tempsensor Control Register 1">,
    Register<"TEMPSENSE1_CLR", 0x198, 32, [
      Field<"MEASURE_FREQ", 0, 16, ReadWrite, "This bits determines how many RTC clocks to wait before automatically repeating a temperature measurement">,
    ], "Tempsensor Control Register 1">,
    Register<"TEMPSENSE1_TOG", 0x19c, 32, [
      Field<"MEASURE_FREQ", 0, 16, ReadWrite, "This bits determines how many RTC clocks to wait before automatically repeating a temperature measurement">,
    ], "Tempsensor Control Register 1">,
    Register<"TEMPSENSE2", 0x290, 32, [
      Field<"LOW_ALARM_VALUE", 0, 12, ReadWrite, "This bit field contains the temperature count that will generate a low alarm interrupt when the field is exceeded by TEMP_CNT">,
      Field<"PANIC_ALARM_VALUE", 16, 12, ReadWrite, "This bit field contains the temperature count that will generate a panic interrupt when TEMP_CNT is smaller than this field">,
    ], "Tempsensor Control Register 2">,
    Register<"TEMPSENSE2_SET", 0x294, 32, [
      Field<"LOW_ALARM_VALUE", 0, 12, ReadWrite, "This bit field contains the temperature count that will generate a low alarm interrupt when the field is exceeded by TEMP_CNT">,
      Field<"PANIC_ALARM_VALUE", 16, 12, ReadWrite, "This bit field contains the temperature count that will generate a panic interrupt when TEMP_CNT is smaller than this field">,
    ], "Tempsensor Control Register 2">,
    Register<"TEMPSENSE2_CLR", 0x298, 32, [
      Field<"LOW_ALARM_VALUE", 0, 12, ReadWrite, "This bit field contains the temperature count that will generate a low alarm interrupt when the field is exceeded by TEMP_CNT">,
      Field<"PANIC_ALARM_VALUE", 16, 12, ReadWrite, "This bit field contains the temperature count that will generate a panic interrupt when TEMP_CNT is smaller than this field">,
    ], "Tempsensor Control Register 2">,
    Register<"TEMPSENSE2_TOG", 0x29c, 32, [
      Field<"LOW_ALARM_VALUE", 0, 12, ReadWrite, "This bit field contains the temperature count that will generate a low alarm interrupt when the field is exceeded by TEMP_CNT">,
      Field<"PANIC_ALARM_VALUE", 16, 12, ReadWrite, "This bit field contains the temperature count that will generate a panic interrupt when TEMP_CNT is smaller than this field">,
    ], "Tempsensor Control Register 2">,
  ];
}

class TEMPMONInstance<string Name, int Base> : PeripheralInstance<Name, Base, TEMPMONPeripheral>;
def TEMPMON : TEMPMONInstance<"TEMPMON", 0x400d8000>;

#endif // _PERIPHERALS_TEMPMON_TD
