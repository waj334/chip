// Code generated from MIMXRT1062.svd; DO NOT EDIT.

//go:build imxrt1062

package uart

import "pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/hal/pin"

type pinMux struct {
	p         pin.Pin
	inst      uint8
	isTX      bool
	alt       uint8
	daisyOff  uint16
	daisyVal  uint8
}

var lpuartPinMuxes = [...]pinMux{
	{pin.GPIO_EMC_13, 2, true, 2, 0x53c, 1},
	{pin.GPIO_EMC_14, 2, false, 2, 0x538, 1},
	{pin.GPIO_EMC_19, 3, true, 2, 0x544, 1},
	{pin.GPIO_EMC_20, 3, false, 2, 0x540, 1},
	{pin.GPIO_EMC_23, 4, true, 2, 0x54c, 0},
	{pin.GPIO_EMC_24, 4, false, 2, 0x548, 0},
	{pin.GPIO_EMC_25, 5, true, 2, 0x554, 0},
	{pin.GPIO_EMC_26, 5, false, 2, 0x550, 0},
	{pin.GPIO_EMC_31, 6, true, 2, 0x55c, 1},
	{pin.GPIO_EMC_32, 6, false, 2, 0x558, 1},
	{pin.GPIO_EMC_38, 7, true, 2, 0x564, 2},
	{pin.GPIO_EMC_39, 7, false, 2, 0x560, 2},
	{pin.GPIO_AD_B0_02, 5, true, 2, 0x554, 1},
	{pin.GPIO_AD_B0_03, 5, false, 2, 0x550, 1},
	{pin.GPIO_AD_B0_12, 0, true, 2, 0x0, 0},
	{pin.GPIO_AD_B0_13, 0, false, 2, 0x0, 0},
	{pin.GPIO_AD_B1_02, 1, true, 2, 0x530, 1},
	{pin.GPIO_AD_B1_03, 1, false, 2, 0x52c, 1},
	{pin.GPIO_AD_B1_06, 2, true, 2, 0x53c, 0},
	{pin.GPIO_AD_B1_07, 2, false, 2, 0x538, 0},
	{pin.GPIO_AD_B1_10, 7, true, 2, 0x564, 1},
	{pin.GPIO_AD_B1_11, 7, false, 2, 0x560, 1},
	{pin.GPIO_B0_08, 2, true, 3, 0x53c, 2},
	{pin.GPIO_B0_09, 2, false, 3, 0x538, 2},
	{pin.GPIO_B1_00, 3, true, 2, 0x544, 2},
	{pin.GPIO_B1_01, 3, false, 2, 0x540, 2},
	{pin.GPIO_B1_12, 4, true, 1, 0x54c, 1},
	{pin.GPIO_B1_13, 4, false, 1, 0x548, 1},
	{pin.GPIO_SD_B0_04, 7, true, 2, 0x564, 0},
	{pin.GPIO_SD_B0_05, 7, false, 2, 0x560, 0},
	{pin.GPIO_SD_B1_00, 3, true, 4, 0x544, 0},
	{pin.GPIO_SD_B1_01, 3, false, 4, 0x540, 0},
	{pin.GPIO_SD_B1_08, 6, true, 2, 0x55c, 0},
	{pin.GPIO_SD_B1_09, 6, false, 2, 0x558, 0},
	{pin.GPIO_SD_B1_10, 1, false, 2, 0x52c, 0},
	{pin.GPIO_SD_B1_11, 1, true, 2, 0x530, 0},
}
