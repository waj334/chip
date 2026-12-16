#ifndef _NXP_IMXRT1062_TD
#define _NXP_IMXRT1062_TD

// NXP i.MX RT1062: ARM Cortex-M7 (FPv5-D16) up to 600 MHz, 512 KB FlexRAM
// (partitioned into 128 KB ITCM + 384 KB DTCM), 512 KB dedicated OCRAM2 on the
// AXI bus, external XIP QSPI flash on FlexSPI1 at 0x60000000, optional QSPI
// PSRAM on FlexSPI2 at 0x70000000, and two High-Speed ChipIdea USB 2.0 OTG
// controllers with integrated UTMI PHYs.

include "base.td"
include "arm/cortexm/interrupts.td"
include "arm/cortexm/registers.td"
include "arm/cortexm/variant.td"
include "arm/family.td"

include "peripherals/adc1.td"
include "peripherals/adc_etc.td"
include "peripherals/aipstz1.td"
include "peripherals/aoi1.td"
include "peripherals/bee.td"
include "peripherals/can1.td"
include "peripherals/can3.td"
include "peripherals/ccm.td"
include "peripherals/ccm_analog.td"
include "peripherals/cmp1.td"
include "peripherals/csi.td"
include "peripherals/csu.td"
include "peripherals/dcdc.td"
include "peripherals/dcp.td"
include "peripherals/dma0.td"
include "peripherals/dmamux.td"
include "peripherals/enc1.td"
include "peripherals/enet.td"
include "peripherals/ewm.td"
include "peripherals/flexio1.td"
include "peripherals/flexram.td"
include "peripherals/flexspi.td"
include "peripherals/gpc.td"
include "peripherals/gpio1.td"
include "peripherals/gpt1.td"
include "peripherals/iomuxc.td"
include "peripherals/iomuxc_gpr.td"
include "peripherals/iomuxc_snvs.td"
include "peripherals/iomuxc_snvs_gpr.td"
include "peripherals/kpp.td"
include "peripherals/lcdif.td"
include "peripherals/lpi2c1.td"
include "peripherals/lpspi1.td"
include "peripherals/lpuart1.td"
include "peripherals/ocotp.td"
include "peripherals/pgc.td"
include "peripherals/pit.td"
include "peripherals/pmu.td"
include "peripherals/pwm1.td"
include "peripherals/pxp.td"
include "peripherals/romc.td"
include "peripherals/rtwdog.td"
include "peripherals/sai1.td"
include "peripherals/semc.td"
include "peripherals/snvs.td"
include "peripherals/spdif.td"
include "peripherals/src.td"
include "peripherals/tempmon.td"
include "peripherals/tmr1.td"
include "peripherals/trng.td"
include "peripherals/tsc.td"
include "peripherals/usb1.td"
include "peripherals/usb_analog.td"
include "peripherals/usbnc1.td"
include "peripherals/usbphy1.td"
include "peripherals/usdhc1.td"
include "peripherals/wdog1.td"
include "peripherals/xbara1.td"
include "peripherals/xbarb2.td"
include "peripherals/xtalosc24m.td"

defvar peripherals = [
  ADC1Peripheral,
  ADC_ETCPeripheral,
  AIPSTZ1Peripheral,
  AOI1Peripheral,
  BEEPeripheral,
  CAN1Peripheral,
  CAN3Peripheral,
  CCMPeripheral,
  CCM_ANALOGPeripheral,
  CMP1Peripheral,
  CSIPeripheral,
  CSUPeripheral,
  DCDCPeripheral,
  DCPPeripheral,
  DMA0Peripheral,
  DMAMUXPeripheral,
  ENC1Peripheral,
  ENETPeripheral,
  EWMPeripheral,
  FLEXIO1Peripheral,
  FLEXRAMPeripheral,
  FLEXSPIPeripheral,
  GPCPeripheral,
  GPIO1Peripheral,
  GPT1Peripheral,
  IOMUXCPeripheral,
  IOMUXC_GPRPeripheral,
  IOMUXC_SNVSPeripheral,
  IOMUXC_SNVS_GPRPeripheral,
  KPPPeripheral,
  LCDIFPeripheral,
  LPI2C1Peripheral,
  LPSPI1Peripheral,
  LPUART1Peripheral,
  OCOTPPeripheral,
  PGCPeripheral,
  PITPeripheral,
  PMUPeripheral,
  PWM1Peripheral,
  PXPPeripheral,
  ROMCPeripheral,
  RTWDOGPeripheral,
  SAI1Peripheral,
  SEMCPeripheral,
  SNVSPeripheral,
  SPDIFPeripheral,
  SRCPeripheral,
  TEMPMONPeripheral,
  TMR1Peripheral,
  TRNGPeripheral,
  TSCPeripheral,
  USB1Peripheral,
  USBNC1Peripheral,
  USBPHY1Peripheral,
  USB_ANALOGPeripheral,
  USDHC1Peripheral,
  WDOG1Peripheral,
  XBARA1Peripheral,
  XBARB2Peripheral,
  XTALOSC24MPeripheral,
];

// Indexable instance tables (generated as <pkg>.Instances).
def GPIOInstances    : PeripheralGroup<[ GPIO1, GPIO2, GPIO3, GPIO4, GPIO5, GPIO6, GPIO7, GPIO8, GPIO9 ]>;
def LPUARTInstances  : PeripheralGroup<[ LPUART1, LPUART2, LPUART3, LPUART4, LPUART5, LPUART6, LPUART7, LPUART8 ]>;
def LPSPIInstances   : PeripheralGroup<[ LPSPI1, LPSPI2, LPSPI3, LPSPI4 ]>;
def LPI2CInstances   : PeripheralGroup<[ LPI2C1, LPI2C2, LPI2C3, LPI2C4 ]>;
def GPTInstances     : PeripheralGroup<[ GPT1, GPT2 ]>;
def ADCInstances     : PeripheralGroup<[ ADC1, ADC2 ]>;
def PWMInstances     : PeripheralGroup<[ PWM1, PWM2, PWM3, PWM4 ]>;
def FLEXSPIInstances : PeripheralGroup<[ FLEXSPI, FLEXSPI2 ]>;
def USBInstances     : PeripheralGroup<[ USB1, USB2 ]>;
def USBPHYInstances  : PeripheralGroup<[ USBPHY1, USBPHY2 ]>;

defvar interrupts = [
  Interrupt<"DMA0_DMA16", 0>,
  Interrupt<"DMA1_DMA17", 1>,
  Interrupt<"DMA2_DMA18", 2>,
  Interrupt<"DMA3_DMA19", 3>,
  Interrupt<"DMA4_DMA20", 4>,
  Interrupt<"DMA5_DMA21", 5>,
  Interrupt<"DMA6_DMA22", 6>,
  Interrupt<"DMA7_DMA23", 7>,
  Interrupt<"DMA8_DMA24", 8>,
  Interrupt<"DMA9_DMA25", 9>,
  Interrupt<"DMA10_DMA26", 10>,
  Interrupt<"DMA11_DMA27", 11>,
  Interrupt<"DMA12_DMA28", 12>,
  Interrupt<"DMA13_DMA29", 13>,
  Interrupt<"DMA14_DMA30", 14>,
  Interrupt<"DMA15_DMA31", 15>,
  Interrupt<"DMA_ERROR", 16>,
  Interrupt<"CTI0_ERROR", 17>,
  Interrupt<"CTI1_ERROR", 18>,
  Interrupt<"CORE", 19>,
  Interrupt<"LPUART1", 20>,
  Interrupt<"LPUART2", 21>,
  Interrupt<"LPUART3", 22>,
  Interrupt<"LPUART4", 23>,
  Interrupt<"LPUART5", 24>,
  Interrupt<"LPUART6", 25>,
  Interrupt<"LPUART7", 26>,
  Interrupt<"LPUART8", 27>,
  Interrupt<"LPI2C1", 28>,
  Interrupt<"LPI2C2", 29>,
  Interrupt<"LPI2C3", 30>,
  Interrupt<"LPI2C4", 31>,
  Interrupt<"LPSPI1", 32>,
  Interrupt<"LPSPI2", 33>,
  Interrupt<"LPSPI3", 34>,
  Interrupt<"LPSPI4", 35>,
  Interrupt<"CAN1", 36>,
  Interrupt<"CAN2", 37>,
  Interrupt<"FLEXRAM", 38>,
  Interrupt<"KPP", 39>,
  Interrupt<"TSC_DIG", 40>,
  Interrupt<"GPR_IRQ", 41>,
  Interrupt<"LCDIF", 42>,
  Interrupt<"CSI", 43>,
  Interrupt<"PXP", 44>,
  Interrupt<"WDOG2", 45>,
  Interrupt<"SNVS_HP_WRAPPER", 46>,
  Interrupt<"SNVS_HP_WRAPPER_TZ", 47>,
  Interrupt<"SNVS_LP_WRAPPER", 48>,
  Interrupt<"CSU", 49>,
  Interrupt<"DCP", 50>,
  Interrupt<"DCP_VMI", 51>,
  Interrupt<"RESERVED68", 52>,
  Interrupt<"TRNG", 53>,
  Interrupt<"SJC", 54>,
  Interrupt<"BEE", 55>,
  Interrupt<"SAI1", 56>,
  Interrupt<"SAI2", 57>,
  Interrupt<"SAI3_RX", 58>,
  Interrupt<"SAI3_TX", 59>,
  Interrupt<"SPDIF", 60>,
  Interrupt<"PMU_EVENT", 61>,
  Interrupt<"RESERVED78", 62>,
  Interrupt<"TEMP_LOW_HIGH", 63>,
  Interrupt<"TEMP_PANIC", 64>,
  Interrupt<"USB_PHY1", 65>,
  Interrupt<"USB_PHY2", 66>,
  Interrupt<"ADC1", 67>,
  Interrupt<"ADC2", 68>,
  Interrupt<"DCDC", 69>,
  Interrupt<"RESERVED86", 70>,
  Interrupt<"RESERVED87", 71>,
  Interrupt<"GPIO1_INT0", 72>,
  Interrupt<"GPIO1_INT1", 73>,
  Interrupt<"GPIO1_INT2", 74>,
  Interrupt<"GPIO1_INT3", 75>,
  Interrupt<"GPIO1_INT4", 76>,
  Interrupt<"GPIO1_INT5", 77>,
  Interrupt<"GPIO1_INT6", 78>,
  Interrupt<"GPIO1_INT7", 79>,
  Interrupt<"GPIO1_COMBINED_0_15", 80>,
  Interrupt<"GPIO1_COMBINED_16_31", 81>,
  Interrupt<"GPIO2_COMBINED_0_15", 82>,
  Interrupt<"GPIO2_COMBINED_16_31", 83>,
  Interrupt<"GPIO3_COMBINED_0_15", 84>,
  Interrupt<"GPIO3_COMBINED_16_31", 85>,
  Interrupt<"GPIO4_COMBINED_0_15", 86>,
  Interrupt<"GPIO4_COMBINED_16_31", 87>,
  Interrupt<"GPIO5_COMBINED_0_15", 88>,
  Interrupt<"GPIO5_COMBINED_16_31", 89>,
  Interrupt<"FLEXIO1", 90>,
  Interrupt<"FLEXIO2", 91>,
  Interrupt<"WDOG1", 92>,
  Interrupt<"RTWDOG", 93>,
  Interrupt<"EWM", 94>,
  Interrupt<"CCM_1", 95>,
  Interrupt<"CCM_2", 96>,
  Interrupt<"GPC", 97>,
  Interrupt<"SRC", 98>,
  Interrupt<"RESERVED115", 99>,
  Interrupt<"GPT1", 100>,
  Interrupt<"GPT2", 101>,
  Interrupt<"PWM1_0", 102>,
  Interrupt<"PWM1_1", 103>,
  Interrupt<"PWM1_2", 104>,
  Interrupt<"PWM1_3", 105>,
  Interrupt<"PWM1_FAULT", 106>,
  Interrupt<"FLEXSPI2", 107>,
  Interrupt<"FLEXSPI", 108>,
  Interrupt<"SEMC", 109>,
  Interrupt<"USDHC1", 110>,
  Interrupt<"USDHC2", 111>,
  Interrupt<"USB_OTG2", 112>,
  Interrupt<"USB_OTG1", 113>,
  Interrupt<"ENET", 114>,
  Interrupt<"ENET_1588_TIMER", 115>,
  Interrupt<"XBAR1_IRQ_0_1", 116>,
  Interrupt<"XBAR1_IRQ_2_3", 117>,
  Interrupt<"ADC_ETC_IRQ0", 118>,
  Interrupt<"ADC_ETC_IRQ1", 119>,
  Interrupt<"ADC_ETC_IRQ2", 120>,
  Interrupt<"ADC_ETC_ERROR_IRQ", 121>,
  Interrupt<"PIT", 122>,
  Interrupt<"ACMP1", 123>,
  Interrupt<"ACMP2", 124>,
  Interrupt<"ACMP3", 125>,
  Interrupt<"ACMP4", 126>,
  Interrupt<"RESERVED143", 127>,
  Interrupt<"RESERVED144", 128>,
  Interrupt<"ENC1", 129>,
  Interrupt<"ENC2", 130>,
  Interrupt<"ENC3", 131>,
  Interrupt<"ENC4", 132>,
  Interrupt<"TMR1", 133>,
  Interrupt<"TMR2", 134>,
  Interrupt<"TMR3", 135>,
  Interrupt<"TMR4", 136>,
  Interrupt<"PWM2_0", 137>,
  Interrupt<"PWM2_1", 138>,
  Interrupt<"PWM2_2", 139>,
  Interrupt<"PWM2_3", 140>,
  Interrupt<"PWM2_FAULT", 141>,
  Interrupt<"PWM3_0", 142>,
  Interrupt<"PWM3_1", 143>,
  Interrupt<"PWM3_2", 144>,
  Interrupt<"PWM3_3", 145>,
  Interrupt<"PWM3_FAULT", 146>,
  Interrupt<"PWM4_0", 147>,
  Interrupt<"PWM4_1", 148>,
  Interrupt<"PWM4_2", 149>,
  Interrupt<"PWM4_3", 150>,
  Interrupt<"PWM4_FAULT", 151>,
  Interrupt<"ENET2", 152>,
  Interrupt<"ENET2_1588_TIMER", 153>,
  Interrupt<"CAN3", 154>,
  Interrupt<"RESERVED171", 155>,
  Interrupt<"FLEXIO3", 156>,
  Interrupt<"GPIO6_7_8_9", 157>,
];

defvar tags = [ "nxp", "imxrt", "imxrt1062", "mimxrt1062", "cm7" ];

def ITCM   : MemoryRange<"ITCM",   0x00000000, KB<128>,  true,  ReadWrite, "Instruction TCM (4 x 32 KB FlexRAM banks)">;
def DTCM   : MemoryRange<"DTCM",   0x20000000, KB<384>,  false, ReadWrite, "Data TCM (12 x 32 KB FlexRAM banks, uncached)">;
def OCRAM2 : MemoryRange<"OCRAM2", 0x20200000, KB<512>,  true,  ReadWrite, "On-chip RAM 2 (512 KB AXI SRAM)">;
def FLASH  : FlashMemoryRange<"FLASH", 0x60000000, KB<7936>, true, ReadOnly, "FlexSPI1 XIP QSPI flash (8 MB minus EEPROM/restore area)">;
def PSRAM  : MemoryRange<"PSRAM",  0x70000000, MB<16>,   false, ReadWrite, "Optional external QSPI PSRAM on FlexSPI2 (up to 16 MB)">;

defvar memories = [ ITCM, DTCM, OCRAM2, FLASH, PSRAM ];

def IMXRT1062Flash : FlashConfig {
  let defaultProgrammer = "teensy";
  let debugInterface = "swd";
  let defaultSpeedKHz = 4000;
  let jlinkDevice = "MIMXRT1062xxx6A";
  let jlinkCore = "JLINK_CORE_CORTEX_M7";
  let jlinkVendor = "NXP";
  let probeRsChip = "MIMXRT1062xxx6A";
  let openocdTarget = "target/imxrt.cfg";
}

def IMXRT1062Variant : CortexMVariant<"IMXRT1062", memories, interrupts, KB<16>, tags,
    "NXP i.MX RT1062 (Cortex-M7 @ 600 MHz)", FLASH, DTCM, OCRAM2, DTCM,
    IMXRT1062Flash, 1> {
  let programLayout = "imxrt1062.ld";
}

defvar allVariants = [ IMXRT1062Variant ];

def IMXRT1062 : Series<"IMXRT1062", CortexM7> {
  let variants = allVariants;
  let peripheralTypes = peripherals;
  let runtimePackages = [
      "pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/def"
  ];
}

#endif // _NXP_IMXRT1062_TD
