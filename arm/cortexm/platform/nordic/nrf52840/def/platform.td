#ifndef _NRF52840_TD
#define _NRF52840_TD

include "base.td"
include "arm/cortexm/interrupts.td"
include "arm/cortexm/registers.td"
include "arm/cortexm/variant.td"
include "arm/family.td"

include "peripherals/aar.td"
include "peripherals/acl.td"
include "peripherals/approtect.td"
include "peripherals/cc_host_rgf.td"
include "peripherals/ccm.td"
include "peripherals/clock.td"
include "peripherals/comp.td"
include "peripherals/cryptocell.td"
include "peripherals/ecb.td"
include "peripherals/egu0.td"
include "peripherals/ficr.td"
include "peripherals/fpu.td"
include "peripherals/gpiote.td"
include "peripherals/i2s.td"
include "peripherals/lpcomp.td"
include "peripherals/mwu.td"
include "peripherals/nfct.td"
include "peripherals/nvmc.td"
include "peripherals/p0.td"
include "peripherals/pdm.td"
include "peripherals/power.td"
include "peripherals/ppi.td"
include "peripherals/pwm0.td"
include "peripherals/qdec.td"
include "peripherals/qspi.td"
include "peripherals/radio.td"
include "peripherals/rng.td"
include "peripherals/rtc0.td"
include "peripherals/saadc.td"
include "peripherals/spi0.td"
include "peripherals/spim0.td"
include "peripherals/spis0.td"
include "peripherals/swi0.td"
include "peripherals/temp.td"
include "peripherals/timer0.td"
include "peripherals/twi0.td"
include "peripherals/twim0.td"
include "peripherals/twis0.td"
include "peripherals/uart0.td"
include "peripherals/uarte0.td"
include "peripherals/uicr.td"
include "peripherals/usbd.td"
include "peripherals/wdt.td"

defvar peripherals = [
  AARPeripheral,
  ACLPeripheral,
  APPROTECTPeripheral,
  CCMPeripheral,
  CC_HOST_RGFPeripheral,
  CLOCKPeripheral,
  COMPPeripheral,
  CRYPTOCELLPeripheral,
  ECBPeripheral,
  EGU0Peripheral,
  FICRPeripheral,
  FPUPeripheral,
  GPIOTEPeripheral,
  I2SPeripheral,
  LPCOMPPeripheral,
  MWUPeripheral,
  NFCTPeripheral,
  NVMCPeripheral,
  P0Peripheral,
  PDMPeripheral,
  POWERPeripheral,
  PPIPeripheral,
  PWM0Peripheral,
  QDECPeripheral,
  QSPIPeripheral,
  RADIOPeripheral,
  RNGPeripheral,
  RTC0Peripheral,
  SAADCPeripheral,
  SPI0Peripheral,
  SPIM0Peripheral,
  SPIS0Peripheral,
  SWI0Peripheral,
  TEMPPeripheral,
  TIMER0Peripheral,
  TWI0Peripheral,
  TWIM0Peripheral,
  TWIS0Peripheral,
  UART0Peripheral,
  UARTE0Peripheral,
  UICRPeripheral,
  USBDPeripheral,
  WDTPeripheral,
];

defvar interrupts = [
  Interrupt<"POWER_CLOCK", 0>,
  Interrupt<"RADIO", 1>,
  Interrupt<"UARTE0_UART0", 2>,
  Interrupt<"SPIM0_SPIS0_TWIM0_TWIS0_SPI0_TWI0", 3>,
  Interrupt<"SPIM1_SPIS1_TWIM1_TWIS1_SPI1_TWI1", 4>,
  Interrupt<"NFCT", 5>,
  Interrupt<"GPIOTE", 6>,
  Interrupt<"SAADC", 7>,
  Interrupt<"TIMER0", 8>,
  Interrupt<"TIMER1", 9>,
  Interrupt<"TIMER2", 10>,
  Interrupt<"RTC0", 11>,
  Interrupt<"TEMP", 12>,
  Interrupt<"RNG", 13>,
  Interrupt<"ECB", 14>,
  Interrupt<"CCM_AAR", 15>,
  Interrupt<"WDT", 16>,
  Interrupt<"RTC1", 17>,
  Interrupt<"QDEC", 18>,
  Interrupt<"COMP_LPCOMP", 19>,
  Interrupt<"SWI0_EGU0", 20>,
  Interrupt<"SWI1_EGU1", 21>,
  Interrupt<"SWI2_EGU2", 22>,
  Interrupt<"SWI3_EGU3", 23>,
  Interrupt<"SWI4_EGU4", 24>,
  Interrupt<"SWI5_EGU5", 25>,
  Interrupt<"TIMER3", 26>,
  Interrupt<"TIMER4", 27>,
  Interrupt<"PWM0", 28>,
  Interrupt<"PDM", 29>,
  Interrupt<"MWU", 32>,
  Interrupt<"PWM1", 33>,
  Interrupt<"PWM2", 34>,
  Interrupt<"SPIM2_SPIS2_SPI2", 35>,
  Interrupt<"RTC2", 36>,
  Interrupt<"I2S", 37>,
  Interrupt<"FPU", 38>,
  Interrupt<"USBD", 39>,
  Interrupt<"UARTE1", 40>,
  Interrupt<"QSPI", 41>,
  Interrupt<"CRYPTOCELL", 42>,
  Interrupt<"PWM3", 45>,
  Interrupt<"SPIM3", 47>,
];

defvar tags = [ "nordic", "nrf52", "nrf52840" ];

def GPIOInstances  : PeripheralGroup<[ P0, P1 ]>;
def UARTEInstances : PeripheralGroup<[ UARTE0, UARTE1 ]>;
def SPIMInstances  : PeripheralGroup<[ SPIM0, SPIM1, SPIM2, SPIM3 ]>;
def SPISInstances  : PeripheralGroup<[ SPIS0, SPIS1, SPIS2 ]>;
def SPIInstances   : PeripheralGroup<[ SPI0, SPI1, SPI2 ]>;
def TWIMInstances  : PeripheralGroup<[ TWIM0, TWIM1 ]>;
def TWISInstances  : PeripheralGroup<[ TWIS0, TWIS1 ]>;
def TWIInstances   : PeripheralGroup<[ TWI0, TWI1 ]>;
def TIMERInstances : PeripheralGroup<[ TIMER0, TIMER1, TIMER2, TIMER3, TIMER4 ]>;
def RTCInstances   : PeripheralGroup<[ RTC0, RTC1, RTC2 ]>;
def PWMInstances   : PeripheralGroup<[ PWM0, PWM1, PWM2, PWM3 ]>;
def EGUInstances   : PeripheralGroup<[ EGU0, EGU1, EGU2, EGU3, EGU4, EGU5 ]>;
def SWIInstances   : PeripheralGroup<[ SWI0, SWI1, SWI2, SWI3, SWI4, SWI5 ]>;

def FLASH : FlashMemoryRange<"FLASH", 0x00000000, MB<1>, true, ReadOnly, "Internal 1 MB Flash">;
def SRAM  : MemoryRange<"SRAM", 0x20000000, KB<256>, true, ReadWrite, "Internal 256 KB SRAM">;

defvar memories = [ FLASH, SRAM ];

def NRF52840Flash : FlashConfig {
  let defaultProgrammer = "uf2";
  let debugInterface = "swd";
  let defaultSpeedKHz = 4000;
  let jlinkDevice = "nRF52840_xxAA";
  let jlinkCore = "Cortex-M4";
  let jlinkVendor = "Nordic Semi";
  let probeRsChip = "nRF52840_xxAA";
  let openocdTarget = "nrf52.cfg";
  let uf2FamilyID = 0xada52840;
}

def NRF52840Variant : CortexMVariant<"NRF52840", memories, interrupts, KB<8>, tags,
    "Nordic Semiconductor nRF52840 (64 MHz Cortex-M4F)", FLASH, SRAM, SRAM, SRAM,
    NRF52840Flash>;

def NRF52840 : Series<"NRF52840", CortexM4> {
  let variants = [ NRF52840Variant ];
  let peripheralTypes = peripherals;
  let runtimePackages = [
    "pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/def"
  ];
}

#endif // _NRF52840_TD
