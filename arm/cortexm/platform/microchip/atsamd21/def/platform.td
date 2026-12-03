#ifndef _ATSAMD21_PLATFORM_TD
#define _ATSAMD21_PLATFORM_TD

include "base.td"
include "arm/cortexm/interrupts.td"
include "arm/cortexm/registers.td"
include "arm/cortexm/variant.td"
include "arm/family.td"

include "peripherals/ac.td"
include "peripherals/adc.td"
include "peripherals/count16.td"
include "peripherals/count32.td"
include "peripherals/count8.td"
include "peripherals/dac.td"
include "peripherals/dmac.td"
include "peripherals/dsu.td"
include "peripherals/eic.td"
include "peripherals/evsys.td"
include "peripherals/gclk.td"
include "peripherals/hmatrixb.td"
include "peripherals/i2cm.td"
include "peripherals/i2cs.td"
include "peripherals/i2s.td"
include "peripherals/mode0.td"
include "peripherals/mode1.td"
include "peripherals/mode2.td"
include "peripherals/mtb.td"
include "peripherals/nvmctrl.td"
include "peripherals/pac.td"
include "peripherals/pm.td"
include "peripherals/port.td"
include "peripherals/spim.td"
include "peripherals/spis.td"
include "peripherals/sysctrl.td"
include "peripherals/tcc.td"
include "peripherals/usart_ext.td"
include "peripherals/usart_int.td"
include "peripherals/usb.td"
include "peripherals/wdt.td"

defvar peripherals = [
  ACPeripheral,
  ADCPeripheral,
  DACPeripheral,
  DMAC_DMAC_DESCRIPTORPeripheral,
  DMACPeripheral,
  DSUPeripheral,
  EICPeripheral,
  EVSYSPeripheral,
  GCLKPeripheral,
  HMATRIXBPeripheral,
  I2SPeripheral,
  MTBPeripheral,
  NVMCTRLPeripheral,
  PACPeripheral,
  PMPeripheral,
  PORTPeripheral,
  MODE1Peripheral,
  MODE2Peripheral,
  MODE0Peripheral,
  I2CMPeripheral,
  I2CSPeripheral,
  SPISPeripheral,
  SPIMPeripheral,
  USART_EXTPeripheral,
  USART_INTPeripheral,
  SYSCTRLPeripheral,
  COUNT32Peripheral,
  COUNT8Peripheral,
  COUNT16Peripheral,
  TCCPeripheral,
  USB_DEVICE_ENDPOINTPeripheral,
  USBPeripheral,
  WDTPeripheral,
];

class ATSAMD21Flash<string Name> : FlashConfig<
    /* DefaultProgrammer */ "",
    /* DebugInterface    */ "swd",
    /* DefaultSpeedKHz   */ 4000,
    /* JLinkDevice       */ Name,
    /* JLinkCore         */ "JLINK_CORE_CORTEX_M0",
    /* JLinkVendor       */ "Microchip",
    /* ProbeRsChip       */ Name,
    /* OpenOCDInterface  */ "",
    /* OpenOCDTarget     */ "target/at91samdXX.cfg",
    /* DFUVidPid         */ "",
    /* UF2FamilyID       */ 0x68ed2b88>;

def FLASH_256K : FlashMemoryRange<"FLASH", 0x0, KB<256>, true, ReadWrite, "Internal Flash">;
def HMCRAMC0_32K : MemoryRange<"HMCRAMC0", 0x20000000, KB<32>, true, ReadWrite, "Internal SRAM">;
def FLASH_32K : FlashMemoryRange<"FLASH", 0x0, KB<32>, true, ReadWrite, "Internal Flash">;
def HMCRAMC0_4K : MemoryRange<"HMCRAMC0", 0x20000000, KB<4>, true, ReadWrite, "Internal SRAM">;
def RWW_1K : FlashMemoryRange<"RWW", 0x400000, KB<1>, false, ReadWrite, "Read-While-Write EEPROM Emulation Flash">;
def FLASH_64K : FlashMemoryRange<"FLASH", 0x0, KB<64>, true, ReadWrite, "Internal Flash">;
def HMCRAMC0_8K : MemoryRange<"HMCRAMC0", 0x20000000, KB<8>, true, ReadWrite, "Internal SRAM">;
def RWW_2K : FlashMemoryRange<"RWW", 0x400000, KB<2>, false, ReadWrite, "Read-While-Write EEPROM Emulation Flash">;
def FLASH_128K : FlashMemoryRange<"FLASH", 0x0, KB<128>, true, ReadWrite, "Internal Flash">;
def HMCRAMC0_16K : MemoryRange<"HMCRAMC0", 0x20000000, KB<16>, true, ReadWrite, "Internal SRAM">;
def RWW_4K : FlashMemoryRange<"RWW", 0x400000, KB<4>, false, ReadWrite, "Read-While-Write EEPROM Emulation Flash">;

defvar interrupts_0 = [
  Interrupt<"PM", 0, "Power Manager">,
  Interrupt<"SYSCTRL", 1, "System Controller">,
  Interrupt<"WDT", 2, "Watchdog Timer">,
  Interrupt<"RTC", 3, "Real Time Counter">,
  Interrupt<"EIC", 4, "External Interrupt Controller">,
  Interrupt<"NVMCTRL", 5, "Non-Volatile Memory Controller">,
  Interrupt<"DMAC", 6, "Direct Memory Controller">,
  Interrupt<"USB", 7, "Universal Serial Bus">,
  Interrupt<"EVSYS", 8, "Event Systems">,
  Interrupt<"SERCOM0", 9, "Serial Communication Interface 0">,
  Interrupt<"SERCOM1", 10, "Serial Communication Interface 1">,
  Interrupt<"SERCOM2", 11, "Serial Communication Interface 2">,
  Interrupt<"SERCOM3", 12, "Serial Communication Interface 3">,
  Interrupt<"SERCOM4", 13, "Serial Communication Interface 4">,
  Interrupt<"SERCOM5", 14, "Serial Communication Interface 5">,
  Interrupt<"TCC0", 15, "Timer/Counter for Control Applications 0">,
  Interrupt<"TCC1", 16, "Timer/Counter for Control Applications 1">,
  Interrupt<"TCC2", 17, "Timer/Counter for Control Applications 2">,
  Interrupt<"TC3", 18, "Timer/Counter 3">,
  Interrupt<"TC4", 19, "Timer/Counter 4">,
  Interrupt<"TC5", 20, "Timer/Counter 5">,
  Interrupt<"TC6", 21, "Timer/Counter 6">,
  Interrupt<"TC7", 22, "Timer/Counter 7">,
  Interrupt<"ADC", 23, "Analog-to-Digital Converter">,
  Interrupt<"AC", 24, "Analog Comparators">,
  Interrupt<"DAC", 25, "Digital-to-Analog Converter">,
  Interrupt<"PTC", 26, "Peripheral Touch Controller">,
  Interrupt<"I2S", 27, "Inter-IC Sound Controller">,
];

defvar interrupts_1 = [
  Interrupt<"PM", 0, "Power Manager">,
  Interrupt<"SYSCTRL", 1, "System Controller">,
  Interrupt<"WDT", 2, "Watchdog Timer">,
  Interrupt<"RTC", 3, "Real Time Counter">,
  Interrupt<"EIC", 4, "External Interrupt Controller">,
  Interrupt<"NVMCTRL", 5, "Non-Volatile Memory Controller">,
  Interrupt<"DMAC", 6, "Direct Memory Controller">,
  Interrupt<"USB", 7, "Universal Serial Bus">,
  Interrupt<"EVSYS", 8, "Event Systems">,
  Interrupt<"SERCOM0", 9, "Serial Communication Interface 0">,
  Interrupt<"SERCOM1", 10, "Serial Communication Interface 1">,
  Interrupt<"SERCOM2", 11, "Serial Communication Interface 2">,
  Interrupt<"SERCOM3", 12, "Serial Communication Interface 3">,
  Interrupt<"TCC0", 15, "Timer/Counter for Control Applications 0">,
  Interrupt<"TCC1", 16, "Timer/Counter for Control Applications 1">,
  Interrupt<"TCC2", 17, "Timer/Counter for Control Applications 2">,
  Interrupt<"TC3", 18, "Timer/Counter 3">,
  Interrupt<"TC4", 19, "Timer/Counter 4">,
  Interrupt<"TC5", 20, "Timer/Counter 5">,
  Interrupt<"ADC", 23, "Analog-to-Digital Converter">,
  Interrupt<"AC", 24, "Analog Comparators">,
  Interrupt<"DAC", 25, "Digital-to-Analog Converter">,
  Interrupt<"PTC", 26, "Peripheral Touch Controller">,
  Interrupt<"I2S", 27, "Inter-IC Sound Controller">,
];

defvar interrupts_2 = [
  Interrupt<"PM", 0, "Power Manager">,
  Interrupt<"SYSCTRL", 1, "System Controller">,
  Interrupt<"WDT", 2, "Watchdog Timer">,
  Interrupt<"RTC", 3, "Real Time Counter">,
  Interrupt<"EIC", 4, "External Interrupt Controller">,
  Interrupt<"NVMCTRL", 5, "Non-Volatile Memory Controller">,
  Interrupt<"DMAC", 6, "Direct Memory Controller">,
  Interrupt<"EVSYS", 8, "Event Systems">,
  Interrupt<"SERCOM0", 9, "Serial Communication Interface 0">,
  Interrupt<"SERCOM1", 10, "Serial Communication Interface 1">,
  Interrupt<"SERCOM2", 11, "Serial Communication Interface 2">,
  Interrupt<"SERCOM3", 12, "Serial Communication Interface 3">,
  Interrupt<"TCC0", 15, "Timer/Counter for Control Applications 0">,
  Interrupt<"TCC1", 16, "Timer/Counter for Control Applications 1">,
  Interrupt<"TCC2", 17, "Timer/Counter for Control Applications 2">,
  Interrupt<"TC3", 18, "Timer/Counter 3">,
  Interrupt<"TC4", 19, "Timer/Counter 4">,
  Interrupt<"TC5", 20, "Timer/Counter 5">,
  Interrupt<"ADC", 23, "Analog-to-Digital Converter">,
  Interrupt<"AC", 24, "Analog Comparators">,
  Interrupt<"DAC", 25, "Digital-to-Analog Converter">,
  Interrupt<"AC1", 28, "Analog Comparators 1">,
];

defvar interrupts_3 = [
  Interrupt<"PM", 0, "Power Manager">,
  Interrupt<"SYSCTRL", 1, "System Controller">,
  Interrupt<"WDT", 2, "Watchdog Timer">,
  Interrupt<"RTC", 3, "Real Time Counter">,
  Interrupt<"EIC", 4, "External Interrupt Controller">,
  Interrupt<"NVMCTRL", 5, "Non-Volatile Memory Controller">,
  Interrupt<"DMAC", 6, "Direct Memory Controller">,
  Interrupt<"USB", 7, "Universal Serial Bus">,
  Interrupt<"EVSYS", 8, "Event Systems">,
  Interrupt<"SERCOM0", 9, "Serial Communication Interface 0">,
  Interrupt<"SERCOM1", 10, "Serial Communication Interface 1">,
  Interrupt<"SERCOM2", 11, "Serial Communication Interface 2">,
  Interrupt<"SERCOM3", 12, "Serial Communication Interface 3">,
  Interrupt<"TCC0", 15, "Timer/Counter for Control Applications 0">,
  Interrupt<"TCC1", 16, "Timer/Counter for Control Applications 1">,
  Interrupt<"TCC2", 17, "Timer/Counter for Control Applications 2">,
  Interrupt<"TC3", 18, "Timer/Counter 3">,
  Interrupt<"TC4", 19, "Timer/Counter 4">,
  Interrupt<"TC5", 20, "Timer/Counter 5">,
  Interrupt<"ADC", 23, "Analog-to-Digital Converter">,
  Interrupt<"AC", 24, "Analog Comparators">,
  Interrupt<"DAC", 25, "Digital-to-Analog Converter">,
  Interrupt<"PTC", 26, "Peripheral Touch Controller">,
  Interrupt<"I2S", 27, "Inter-IC Sound Controller">,
  Interrupt<"TCC3", 29, "Timer/Counter for Control Applications 3">,
];

defvar interrupts_4 = [
  Interrupt<"PM", 0, "Power Manager">,
  Interrupt<"SYSCTRL", 1, "System Controller">,
  Interrupt<"WDT", 2, "Watchdog Timer">,
  Interrupt<"RTC", 3, "Real Time Counter">,
  Interrupt<"EIC", 4, "External Interrupt Controller">,
  Interrupt<"NVMCTRL", 5, "Non-Volatile Memory Controller">,
  Interrupt<"DMAC", 6, "Direct Memory Controller">,
  Interrupt<"EVSYS", 8, "Event Systems">,
  Interrupt<"SERCOM0", 9, "Serial Communication Interface 0">,
  Interrupt<"SERCOM1", 10, "Serial Communication Interface 1">,
  Interrupt<"SERCOM2", 11, "Serial Communication Interface 2">,
  Interrupt<"SERCOM3", 12, "Serial Communication Interface 3">,
  Interrupt<"TCC0", 15, "Timer/Counter for Control Applications 0">,
  Interrupt<"TCC1", 16, "Timer/Counter for Control Applications 1">,
  Interrupt<"TCC2", 17, "Timer/Counter for Control Applications 2">,
  Interrupt<"TC3", 18, "Timer/Counter 3">,
  Interrupt<"TC4", 19, "Timer/Counter 4">,
  Interrupt<"TC5", 20, "Timer/Counter 5">,
  Interrupt<"ADC", 23, "Analog-to-Digital Converter">,
  Interrupt<"AC", 24, "Analog Comparators">,
  Interrupt<"DAC", 25, "Digital-to-Analog Converter">,
  Interrupt<"AC1", 28, "Analog Comparators 1">,
  Interrupt<"TCC3", 29, "Timer/Counter for Control Applications 3">,
];

defvar interrupts_5 = [
  Interrupt<"PM", 0, "Power Manager">,
  Interrupt<"SYSCTRL", 1, "System Controller">,
  Interrupt<"WDT", 2, "Watchdog Timer">,
  Interrupt<"RTC", 3, "Real Time Counter">,
  Interrupt<"EIC", 4, "External Interrupt Controller">,
  Interrupt<"NVMCTRL", 5, "Non-Volatile Memory Controller">,
  Interrupt<"DMAC", 6, "Direct Memory Controller">,
  Interrupt<"USB", 7, "Universal Serial Bus">,
  Interrupt<"EVSYS", 8, "Event Systems">,
  Interrupt<"SERCOM0", 9, "Serial Communication Interface 0">,
  Interrupt<"SERCOM1", 10, "Serial Communication Interface 1">,
  Interrupt<"SERCOM2", 11, "Serial Communication Interface 2">,
  Interrupt<"SERCOM3", 12, "Serial Communication Interface 3">,
  Interrupt<"SERCOM4", 13, "Serial Communication Interface 4">,
  Interrupt<"SERCOM5", 14, "Serial Communication Interface 5">,
  Interrupt<"TCC0", 15, "Timer/Counter for Control Applications 0">,
  Interrupt<"TCC1", 16, "Timer/Counter for Control Applications 1">,
  Interrupt<"TCC2", 17, "Timer/Counter for Control Applications 2">,
  Interrupt<"TC3", 18, "Timer/Counter 3">,
  Interrupt<"TC4", 19, "Timer/Counter 4">,
  Interrupt<"TC5", 20, "Timer/Counter 5">,
  Interrupt<"ADC", 23, "Analog-to-Digital Converter">,
  Interrupt<"AC", 24, "Analog Comparators">,
  Interrupt<"DAC", 25, "Digital-to-Analog Converter">,
  Interrupt<"PTC", 26, "Peripheral Touch Controller">,
  Interrupt<"I2S", 27, "Inter-IC Sound Controller">,
];

defvar interrupts_6 = [
  Interrupt<"PM", 0, "Power Manager">,
  Interrupt<"SYSCTRL", 1, "System Controller">,
  Interrupt<"WDT", 2, "Watchdog Timer">,
  Interrupt<"RTC", 3, "Real Time Counter">,
  Interrupt<"EIC", 4, "External Interrupt Controller">,
  Interrupt<"NVMCTRL", 5, "Non-Volatile Memory Controller">,
  Interrupt<"DMAC", 6, "Direct Memory Controller">,
  Interrupt<"EVSYS", 8, "Event Systems">,
  Interrupt<"SERCOM0", 9, "Serial Communication Interface 0">,
  Interrupt<"SERCOM1", 10, "Serial Communication Interface 1">,
  Interrupt<"SERCOM2", 11, "Serial Communication Interface 2">,
  Interrupt<"SERCOM3", 12, "Serial Communication Interface 3">,
  Interrupt<"SERCOM4", 13, "Serial Communication Interface 4">,
  Interrupt<"SERCOM5", 14, "Serial Communication Interface 5">,
  Interrupt<"TCC0", 15, "Timer/Counter for Control Applications 0">,
  Interrupt<"TCC1", 16, "Timer/Counter for Control Applications 1">,
  Interrupt<"TCC2", 17, "Timer/Counter for Control Applications 2">,
  Interrupt<"TC3", 18, "Timer/Counter 3">,
  Interrupt<"TC4", 19, "Timer/Counter 4">,
  Interrupt<"TC5", 20, "Timer/Counter 5">,
  Interrupt<"TC6", 21, "Timer/Counter 6">,
  Interrupt<"TC7", 22, "Timer/Counter 7">,
  Interrupt<"ADC", 23, "Analog-to-Digital Converter">,
  Interrupt<"AC", 24, "Analog Comparators">,
  Interrupt<"DAC", 25, "Digital-to-Analog Converter">,
  Interrupt<"AC1", 28, "Analog Comparators 1">,
];

defvar interrupts_7 = [
  Interrupt<"PM", 0, "Power Manager">,
  Interrupt<"SYSCTRL", 1, "System Controller">,
  Interrupt<"WDT", 2, "Watchdog Timer">,
  Interrupt<"RTC", 3, "Real Time Counter">,
  Interrupt<"EIC", 4, "External Interrupt Controller">,
  Interrupt<"NVMCTRL", 5, "Non-Volatile Memory Controller">,
  Interrupt<"DMAC", 6, "Direct Memory Controller">,
  Interrupt<"USB", 7, "Universal Serial Bus">,
  Interrupt<"EVSYS", 8, "Event Systems">,
  Interrupt<"SERCOM0", 9, "Serial Communication Interface 0">,
  Interrupt<"SERCOM1", 10, "Serial Communication Interface 1">,
  Interrupt<"SERCOM2", 11, "Serial Communication Interface 2">,
  Interrupt<"SERCOM3", 12, "Serial Communication Interface 3">,
  Interrupt<"SERCOM4", 13, "Serial Communication Interface 4">,
  Interrupt<"SERCOM5", 14, "Serial Communication Interface 5">,
  Interrupt<"TCC0", 15, "Timer/Counter for Control Applications 0">,
  Interrupt<"TCC1", 16, "Timer/Counter for Control Applications 1">,
  Interrupt<"TCC2", 17, "Timer/Counter for Control Applications 2">,
  Interrupt<"TC3", 18, "Timer/Counter 3">,
  Interrupt<"TC4", 19, "Timer/Counter 4">,
  Interrupt<"TC5", 20, "Timer/Counter 5">,
  Interrupt<"ADC", 23, "Analog-to-Digital Converter">,
  Interrupt<"AC", 24, "Analog Comparators">,
  Interrupt<"DAC", 25, "Digital-to-Analog Converter">,
  Interrupt<"PTC", 26, "Peripheral Touch Controller">,
  Interrupt<"I2S", 27, "Inter-IC Sound Controller">,
  Interrupt<"TCC3", 29, "Timer/Counter for Control Applications 3">,
];

defvar interrupts_8 = [
  Interrupt<"PM", 0, "Power Manager">,
  Interrupt<"SYSCTRL", 1, "System Controller">,
  Interrupt<"WDT", 2, "Watchdog Timer">,
  Interrupt<"RTC", 3, "Real Time Counter">,
  Interrupt<"EIC", 4, "External Interrupt Controller">,
  Interrupt<"NVMCTRL", 5, "Non-Volatile Memory Controller">,
  Interrupt<"DMAC", 6, "Direct Memory Controller">,
  Interrupt<"EVSYS", 8, "Event Systems">,
  Interrupt<"SERCOM0", 9, "Serial Communication Interface 0">,
  Interrupt<"SERCOM1", 10, "Serial Communication Interface 1">,
  Interrupt<"SERCOM2", 11, "Serial Communication Interface 2">,
  Interrupt<"SERCOM3", 12, "Serial Communication Interface 3">,
  Interrupt<"SERCOM4", 13, "Serial Communication Interface 4">,
  Interrupt<"SERCOM5", 14, "Serial Communication Interface 5">,
  Interrupt<"TCC0", 15, "Timer/Counter for Control Applications 0">,
  Interrupt<"TCC1", 16, "Timer/Counter for Control Applications 1">,
  Interrupt<"TCC2", 17, "Timer/Counter for Control Applications 2">,
  Interrupt<"TC3", 18, "Timer/Counter 3">,
  Interrupt<"TC4", 19, "Timer/Counter 4">,
  Interrupt<"TC5", 20, "Timer/Counter 5">,
  Interrupt<"TC6", 21, "Timer/Counter 6">,
  Interrupt<"TC7", 22, "Timer/Counter 7">,
  Interrupt<"ADC", 23, "Analog-to-Digital Converter">,
  Interrupt<"AC", 24, "Analog Comparators">,
  Interrupt<"DAC", 25, "Digital-to-Analog Converter">,
  Interrupt<"AC1", 28, "Analog Comparators 1">,
  Interrupt<"TCC3", 29, "Timer/Counter for Control Applications 3">,
];

defvar interrupts_9 = [
  Interrupt<"PM", 0, "Power Manager">,
  Interrupt<"SYSCTRL", 1, "System Controller">,
  Interrupt<"WDT", 2, "Watchdog Timer">,
  Interrupt<"RTC", 3, "Real Time Counter">,
  Interrupt<"EIC", 4, "External Interrupt Controller">,
  Interrupt<"NVMCTRL", 5, "Non-Volatile Memory Controller">,
  Interrupt<"DMAC", 6, "Direct Memory Controller">,
  Interrupt<"USB", 7, "Universal Serial Bus">,
  Interrupt<"EVSYS", 8, "Event Systems">,
  Interrupt<"SERCOM0", 9, "Serial Communication Interface 0">,
  Interrupt<"SERCOM1", 10, "Serial Communication Interface 1">,
  Interrupt<"SERCOM2", 11, "Serial Communication Interface 2">,
  Interrupt<"SERCOM3", 12, "Serial Communication Interface 3">,
  Interrupt<"SERCOM4", 13, "Serial Communication Interface 4">,
  Interrupt<"SERCOM5", 14, "Serial Communication Interface 5">,
  Interrupt<"TCC0", 15, "Timer/Counter for Control Applications 0">,
  Interrupt<"TCC1", 16, "Timer/Counter for Control Applications 1">,
  Interrupt<"TCC2", 17, "Timer/Counter for Control Applications 2">,
  Interrupt<"TC3", 18, "Timer/Counter 3">,
  Interrupt<"TC4", 19, "Timer/Counter 4">,
  Interrupt<"TC5", 20, "Timer/Counter 5">,
  Interrupt<"TC6", 21, "Timer/Counter 6">,
  Interrupt<"TC7", 22, "Timer/Counter 7">,
  Interrupt<"ADC", 23, "Analog-to-Digital Converter">,
  Interrupt<"AC", 24, "Analog Comparators">,
  Interrupt<"DAC", 25, "Digital-to-Analog Converter">,
  Interrupt<"PTC", 26, "Peripheral Touch Controller">,
  Interrupt<"I2S", 27, "Inter-IC Sound Controller">,
  Interrupt<"TCC3", 29, "Timer/Counter for Control Applications 3">,
];

def Variant_ATSAMD21J18A : CortexMVariant<"ATSAMD21J18A", [ FLASH_256K, HMCRAMC0_32K ], interrupts_0, KB<4>, [ "atsamd21" ], "ATSAMD21J18A", FLASH_256K, HMCRAMC0_32K, HMCRAMC0_32K, HMCRAMC0_32K, ATSAMD21Flash<"ATSAMD21J18A">>;
def Variant_ATSAMD21E15A : CortexMVariant<"ATSAMD21E15A", [ FLASH_32K, HMCRAMC0_4K ], interrupts_1, KB<1>, [ "atsamd21" ], "ATSAMD21E15A", FLASH_32K, HMCRAMC0_4K, HMCRAMC0_4K, HMCRAMC0_4K, ATSAMD21Flash<"ATSAMD21E15A">>;
def Variant_ATSAMD21E15B : CortexMVariant<"ATSAMD21E15B", [ FLASH_32K, RWW_1K, HMCRAMC0_4K ], interrupts_1, KB<1>, [ "atsamd21" ], "ATSAMD21E15B", FLASH_32K, HMCRAMC0_4K, HMCRAMC0_4K, HMCRAMC0_4K, ATSAMD21Flash<"ATSAMD21E15B">>;
def Variant_ATSAMD21E15BU : CortexMVariant<"ATSAMD21E15BU", [ FLASH_32K, RWW_1K, HMCRAMC0_4K ], interrupts_1, KB<1>, [ "atsamd21" ], "ATSAMD21E15BU", FLASH_32K, HMCRAMC0_4K, HMCRAMC0_4K, HMCRAMC0_4K, ATSAMD21Flash<"ATSAMD21E15BU">>;
def Variant_ATSAMD21E15CU : CortexMVariant<"ATSAMD21E15CU", [ FLASH_32K, RWW_1K, HMCRAMC0_4K ], interrupts_1, KB<1>, [ "atsamd21" ], "ATSAMD21E15CU", FLASH_32K, HMCRAMC0_4K, HMCRAMC0_4K, HMCRAMC0_4K, ATSAMD21Flash<"ATSAMD21E15CU">>;
def Variant_ATSAMD21E15L : CortexMVariant<"ATSAMD21E15L", [ FLASH_32K, RWW_1K, HMCRAMC0_4K ], interrupts_2, KB<1>, [ "atsamd21" ], "ATSAMD21E15L", FLASH_32K, HMCRAMC0_4K, HMCRAMC0_4K, HMCRAMC0_4K, ATSAMD21Flash<"ATSAMD21E15L">>;
def Variant_ATSAMD21E16A : CortexMVariant<"ATSAMD21E16A", [ FLASH_64K, HMCRAMC0_8K ], interrupts_1, KB<2>, [ "atsamd21" ], "ATSAMD21E16A", FLASH_64K, HMCRAMC0_8K, HMCRAMC0_8K, HMCRAMC0_8K, ATSAMD21Flash<"ATSAMD21E16A">>;
def Variant_ATSAMD21E16B : CortexMVariant<"ATSAMD21E16B", [ FLASH_64K, RWW_2K, HMCRAMC0_8K ], interrupts_1, KB<2>, [ "atsamd21" ], "ATSAMD21E16B", FLASH_64K, HMCRAMC0_8K, HMCRAMC0_8K, HMCRAMC0_8K, ATSAMD21Flash<"ATSAMD21E16B">>;
def Variant_ATSAMD21E16BU : CortexMVariant<"ATSAMD21E16BU", [ FLASH_64K, RWW_2K, HMCRAMC0_8K ], interrupts_1, KB<2>, [ "atsamd21" ], "ATSAMD21E16BU", FLASH_64K, HMCRAMC0_8K, HMCRAMC0_8K, HMCRAMC0_8K, ATSAMD21Flash<"ATSAMD21E16BU">>;
def Variant_ATSAMD21E16CU : CortexMVariant<"ATSAMD21E16CU", [ FLASH_64K, RWW_2K, HMCRAMC0_8K ], interrupts_1, KB<2>, [ "atsamd21" ], "ATSAMD21E16CU", FLASH_64K, HMCRAMC0_8K, HMCRAMC0_8K, HMCRAMC0_8K, ATSAMD21Flash<"ATSAMD21E16CU">>;
def Variant_ATSAMD21E16L : CortexMVariant<"ATSAMD21E16L", [ FLASH_64K, RWW_2K, HMCRAMC0_8K ], interrupts_2, KB<2>, [ "atsamd21" ], "ATSAMD21E16L", FLASH_64K, HMCRAMC0_8K, HMCRAMC0_8K, HMCRAMC0_8K, ATSAMD21Flash<"ATSAMD21E16L">>;
def Variant_ATSAMD21E17A : CortexMVariant<"ATSAMD21E17A", [ FLASH_128K, HMCRAMC0_16K ], interrupts_1, KB<2>, [ "atsamd21" ], "ATSAMD21E17A", FLASH_128K, HMCRAMC0_16K, HMCRAMC0_16K, HMCRAMC0_16K, ATSAMD21Flash<"ATSAMD21E17A">>;
def Variant_ATSAMD21E17D : CortexMVariant<"ATSAMD21E17D", [ FLASH_128K, RWW_4K, HMCRAMC0_16K ], interrupts_3, KB<2>, [ "atsamd21" ], "ATSAMD21E17D", FLASH_128K, HMCRAMC0_16K, HMCRAMC0_16K, HMCRAMC0_16K, ATSAMD21Flash<"ATSAMD21E17D">>;
def Variant_ATSAMD21E17DU : CortexMVariant<"ATSAMD21E17DU", [ FLASH_128K, RWW_4K, HMCRAMC0_16K ], interrupts_3, KB<2>, [ "atsamd21" ], "ATSAMD21E17DU", FLASH_128K, HMCRAMC0_16K, HMCRAMC0_16K, HMCRAMC0_16K, ATSAMD21Flash<"ATSAMD21E17DU">>;
def Variant_ATSAMD21E17L : CortexMVariant<"ATSAMD21E17L", [ FLASH_128K, RWW_4K, HMCRAMC0_16K ], interrupts_4, KB<2>, [ "atsamd21" ], "ATSAMD21E17L", FLASH_128K, HMCRAMC0_16K, HMCRAMC0_16K, HMCRAMC0_16K, ATSAMD21Flash<"ATSAMD21E17L">>;
def Variant_ATSAMD21E18A : CortexMVariant<"ATSAMD21E18A", [ FLASH_256K, HMCRAMC0_32K ], interrupts_1, KB<4>, [ "atsamd21" ], "ATSAMD21E18A", FLASH_256K, HMCRAMC0_32K, HMCRAMC0_32K, HMCRAMC0_32K, ATSAMD21Flash<"ATSAMD21E18A">>;
def Variant_ATSAMD21G15A : CortexMVariant<"ATSAMD21G15A", [ FLASH_32K, HMCRAMC0_4K ], interrupts_5, KB<1>, [ "atsamd21" ], "ATSAMD21G15A", FLASH_32K, HMCRAMC0_4K, HMCRAMC0_4K, HMCRAMC0_4K, ATSAMD21Flash<"ATSAMD21G15A">>;
def Variant_ATSAMD21G15B : CortexMVariant<"ATSAMD21G15B", [ FLASH_32K, RWW_1K, HMCRAMC0_4K ], interrupts_5, KB<1>, [ "atsamd21" ], "ATSAMD21G15B", FLASH_32K, HMCRAMC0_4K, HMCRAMC0_4K, HMCRAMC0_4K, ATSAMD21Flash<"ATSAMD21G15B">>;
def Variant_ATSAMD21G15L : CortexMVariant<"ATSAMD21G15L", [ FLASH_32K, RWW_1K, HMCRAMC0_4K ], interrupts_6, KB<1>, [ "atsamd21" ], "ATSAMD21G15L", FLASH_32K, HMCRAMC0_4K, HMCRAMC0_4K, HMCRAMC0_4K, ATSAMD21Flash<"ATSAMD21G15L">>;
def Variant_ATSAMD21G16A : CortexMVariant<"ATSAMD21G16A", [ FLASH_64K, HMCRAMC0_8K ], interrupts_5, KB<2>, [ "atsamd21" ], "ATSAMD21G16A", FLASH_64K, HMCRAMC0_8K, HMCRAMC0_8K, HMCRAMC0_8K, ATSAMD21Flash<"ATSAMD21G16A">>;
def Variant_ATSAMD21G16B : CortexMVariant<"ATSAMD21G16B", [ FLASH_64K, RWW_2K, HMCRAMC0_8K ], interrupts_5, KB<2>, [ "atsamd21" ], "ATSAMD21G16B", FLASH_64K, HMCRAMC0_8K, HMCRAMC0_8K, HMCRAMC0_8K, ATSAMD21Flash<"ATSAMD21G16B">>;
def Variant_ATSAMD21G16L : CortexMVariant<"ATSAMD21G16L", [ FLASH_64K, RWW_2K, HMCRAMC0_8K ], interrupts_6, KB<2>, [ "atsamd21" ], "ATSAMD21G16L", FLASH_64K, HMCRAMC0_8K, HMCRAMC0_8K, HMCRAMC0_8K, ATSAMD21Flash<"ATSAMD21G16L">>;
def Variant_ATSAMD21G17A : CortexMVariant<"ATSAMD21G17A", [ FLASH_128K, HMCRAMC0_16K ], interrupts_5, KB<2>, [ "atsamd21" ], "ATSAMD21G17A", FLASH_128K, HMCRAMC0_16K, HMCRAMC0_16K, HMCRAMC0_16K, ATSAMD21Flash<"ATSAMD21G17A">>;
def Variant_ATSAMD21G17AU : CortexMVariant<"ATSAMD21G17AU", [ FLASH_128K, HMCRAMC0_16K ], interrupts_0, KB<2>, [ "atsamd21" ], "ATSAMD21G17AU", FLASH_128K, HMCRAMC0_16K, HMCRAMC0_16K, HMCRAMC0_16K, ATSAMD21Flash<"ATSAMD21G17AU">>;
def Variant_ATSAMD21G17D : CortexMVariant<"ATSAMD21G17D", [ FLASH_128K, RWW_4K, HMCRAMC0_16K ], interrupts_7, KB<2>, [ "atsamd21" ], "ATSAMD21G17D", FLASH_128K, HMCRAMC0_16K, HMCRAMC0_16K, HMCRAMC0_16K, ATSAMD21Flash<"ATSAMD21G17D">>;
def Variant_ATSAMD21G17L : CortexMVariant<"ATSAMD21G17L", [ FLASH_128K, RWW_4K, HMCRAMC0_16K ], interrupts_8, KB<2>, [ "atsamd21" ], "ATSAMD21G17L", FLASH_128K, HMCRAMC0_16K, HMCRAMC0_16K, HMCRAMC0_16K, ATSAMD21Flash<"ATSAMD21G17L">>;
def Variant_ATSAMD21G18A : CortexMVariant<"ATSAMD21G18A", [ FLASH_256K, HMCRAMC0_32K ], interrupts_5, KB<4>, [ "atsamd21" ], "ATSAMD21G18A", FLASH_256K, HMCRAMC0_32K, HMCRAMC0_32K, HMCRAMC0_32K, ATSAMD21Flash<"ATSAMD21G18A">>;
def Variant_ATSAMD21G18AU : CortexMVariant<"ATSAMD21G18AU", [ FLASH_256K, HMCRAMC0_32K ], interrupts_0, KB<4>, [ "atsamd21" ], "ATSAMD21G18AU", FLASH_256K, HMCRAMC0_32K, HMCRAMC0_32K, HMCRAMC0_32K, ATSAMD21Flash<"ATSAMD21G18AU">>;
def Variant_ATSAMD21J15A : CortexMVariant<"ATSAMD21J15A", [ FLASH_32K, HMCRAMC0_4K ], interrupts_0, KB<1>, [ "atsamd21" ], "ATSAMD21J15A", FLASH_32K, HMCRAMC0_4K, HMCRAMC0_4K, HMCRAMC0_4K, ATSAMD21Flash<"ATSAMD21J15A">>;
def Variant_ATSAMD21J15B : CortexMVariant<"ATSAMD21J15B", [ FLASH_32K, RWW_1K, HMCRAMC0_4K ], interrupts_0, KB<1>, [ "atsamd21" ], "ATSAMD21J15B", FLASH_32K, HMCRAMC0_4K, HMCRAMC0_4K, HMCRAMC0_4K, ATSAMD21Flash<"ATSAMD21J15B">>;
def Variant_ATSAMD21J16A : CortexMVariant<"ATSAMD21J16A", [ FLASH_64K, HMCRAMC0_8K ], interrupts_0, KB<2>, [ "atsamd21" ], "ATSAMD21J16A", FLASH_64K, HMCRAMC0_8K, HMCRAMC0_8K, HMCRAMC0_8K, ATSAMD21Flash<"ATSAMD21J16A">>;
def Variant_ATSAMD21J16B : CortexMVariant<"ATSAMD21J16B", [ FLASH_64K, RWW_2K, HMCRAMC0_8K ], interrupts_0, KB<2>, [ "atsamd21" ], "ATSAMD21J16B", FLASH_64K, HMCRAMC0_8K, HMCRAMC0_8K, HMCRAMC0_8K, ATSAMD21Flash<"ATSAMD21J16B">>;
def Variant_ATSAMD21J17A : CortexMVariant<"ATSAMD21J17A", [ FLASH_128K, HMCRAMC0_16K ], interrupts_0, KB<2>, [ "atsamd21" ], "ATSAMD21J17A", FLASH_128K, HMCRAMC0_16K, HMCRAMC0_16K, HMCRAMC0_16K, ATSAMD21Flash<"ATSAMD21J17A">>;
def Variant_ATSAMD21J17D : CortexMVariant<"ATSAMD21J17D", [ FLASH_128K, RWW_4K, HMCRAMC0_16K ], interrupts_9, KB<2>, [ "atsamd21" ], "ATSAMD21J17D", FLASH_128K, HMCRAMC0_16K, HMCRAMC0_16K, HMCRAMC0_16K, ATSAMD21Flash<"ATSAMD21J17D">>;

def ATSAMD21 : Series<"ATSAMD21", CortexM0Plus> {
  let variants = [
    Variant_ATSAMD21J18A,
    Variant_ATSAMD21E15A,
    Variant_ATSAMD21E15B,
    Variant_ATSAMD21E15BU,
    Variant_ATSAMD21E15CU,
    Variant_ATSAMD21E15L,
    Variant_ATSAMD21E16A,
    Variant_ATSAMD21E16B,
    Variant_ATSAMD21E16BU,
    Variant_ATSAMD21E16CU,
    Variant_ATSAMD21E16L,
    Variant_ATSAMD21E17A,
    Variant_ATSAMD21E17D,
    Variant_ATSAMD21E17DU,
    Variant_ATSAMD21E17L,
    Variant_ATSAMD21E18A,
    Variant_ATSAMD21G15A,
    Variant_ATSAMD21G15B,
    Variant_ATSAMD21G15L,
    Variant_ATSAMD21G16A,
    Variant_ATSAMD21G16B,
    Variant_ATSAMD21G16L,
    Variant_ATSAMD21G17A,
    Variant_ATSAMD21G17AU,
    Variant_ATSAMD21G17D,
    Variant_ATSAMD21G17L,
    Variant_ATSAMD21G18A,
    Variant_ATSAMD21G18AU,
    Variant_ATSAMD21J15A,
    Variant_ATSAMD21J15B,
    Variant_ATSAMD21J16A,
    Variant_ATSAMD21J16B,
    Variant_ATSAMD21J17A,
    Variant_ATSAMD21J17D,
  ];
  let peripheralTypes = peripherals;
  let runtimePackages = [
    "pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/def"
  ];
}

#endif // _ATSAMD21_PLATFORM_TD
