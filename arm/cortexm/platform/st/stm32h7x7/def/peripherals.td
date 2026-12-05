#ifndef _STM32H7x7_PERIPHERALS_TD
#define _STM32H7x7_PERIPHERALS_TD

// Peripheral register definitions shared by the Cortex-M7 and Cortex-M4
// platforms. Both cores see the same peripherals at the same addresses.

include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/adc.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/adc_common.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/art.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/axi.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/bdma.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/can_ccu.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/cec.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/comp.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/crc.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/crs.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/cryp.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/dac.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/dbgmcu.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/dcmi.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/delay_block_sdmmc1.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/dfsdm.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/dma.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/dma2d.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/dmamux.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/dsihost.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/ethernet_mac.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/exti.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/fdcan.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/flash.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/fmc.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/gpio.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/hash.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/hrtim_common.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/hrtim_master.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/hrtim_tim.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/hsem.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/i2c.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/iwdg.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/jpeg.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/lptim.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/lpuart.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/ltdc.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/mdios.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/mdma.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/opamp.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/otg_hs_device.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/otg_hs_global.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/otg_hs_host.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/otg_hs_pwrclk.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/pwr.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/quadspi.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/ramecc1.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/ramecc2.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/ramecc3.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/rcc.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/rng.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/rtc.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/sai.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/sdmmc.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/spdifrx.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/spi.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/swpmi.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/syscfg.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/tim1_8.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/tim2_3_4_5.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/tim6_7.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/tim12.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/tim13_14.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/tim15.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/tim16_17.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/usart.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/vrefbuf.td"
include "arm/cortexm/platform/st/stm32h7x7/def/peripherals/wwdg.td"

defvar peripherals = [
  ADCPeripheral,
  ADC_CommonPeripheral,
  ARTPeripheral,
  AXIPeripheral,
  BDMAPeripheral,
  CAN_CCUPeripheral,
  CECPeripheral,
  COMPPeripheral,
  CRCPeripheral,
  CRSPeripheral,
  CRYPPeripheral,
  DACPeripheral,
  DBGMCUPeripheral,
  DCMIPeripheral,
  DELAY_Block_SDMMC1Peripheral,
  DFSDMPeripheral,
  DMAPeripheral,
  DMA2DPeripheral,
  DMAMUXPeripheral,
  DSIHOSTPeripheral,
  EXTIPeripheral,
  Ethernet_MACPeripheral,
  FDCANPeripheral,
  FMCPeripheral,
  FlashPeripheral,
  GPIOPeripheral,
  HASHPeripheral,
  HRTIM_CommonPeripheral,
  HRTIM_MasterPeripheral,
  HRTIM_TIMPeripheral,
  HSEMPeripheral,
  I2CPeripheral,
  IWDGPeripheral,
  JPEGPeripheral,
  LPTIMPeripheral,
  LPUARTPeripheral,
  LTDCPeripheral,
  MDIOSPeripheral,
  MDMAPeripheral,
  OPAMPPeripheral,
  OTG_HS_DEVICEPeripheral,
  OTG_HS_GLOBALPeripheral,
  OTG_HS_HOSTPeripheral,
  OTG_HS_PWRCLKPeripheral,
  PWRPeripheral,
  QUADSPIPeripheral,
  RAMECC1Peripheral,
  RAMECC2Peripheral,
  RAMECC3Peripheral,
  RCCPeripheral,
  RNGPeripheral,
  RTCPeripheral,
  SAIPeripheral,
  SDMMCPeripheral,
  SPDIFRXPeripheral,
  SPIPeripheral,
  SWPMIPeripheral,
  SYSCFGPeripheral,
  TIM1_8Peripheral,
  TIM2_3_4_5Peripheral,
  TIM6_7Peripheral,
  TIM12Peripheral,
  TIM13_14Peripheral,
  TIM15Peripheral,
  TIM16_17Peripheral,
  USARTPeripheral,
  VREFBUFPeripheral,
  WWDGPeripheral,
];

#endif
