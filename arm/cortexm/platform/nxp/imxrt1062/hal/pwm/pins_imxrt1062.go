// Code generated from MIMXRT1062.svd; DO NOT EDIT.

//go:build imxrt1062

package pwm

import "pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/hal/pin"

type pinMux struct {
	p        pin.Pin
	mod      uint8
	sub      uint8
	out      Output
	alt      uint8
	daisyOff uint16
	daisyVal uint8
}

var flexpwmPinMuxes = [...]pinMux{
	{pin.GPIO_EMC_00, 3, 0, OutputA, 1, 0x494, 0},
	{pin.GPIO_EMC_01, 3, 0, OutputB, 1, 0x0, 0},
	{pin.GPIO_EMC_02, 3, 1, OutputA, 1, 0x498, 0},
	{pin.GPIO_EMC_03, 3, 1, OutputB, 1, 0x0, 0},
	{pin.GPIO_EMC_04, 3, 2, OutputA, 1, 0x49c, 0},
	{pin.GPIO_EMC_05, 3, 2, OutputB, 1, 0x0, 0},
	{pin.GPIO_EMC_06, 1, 0, OutputA, 1, 0x478, 0},
	{pin.GPIO_EMC_07, 1, 0, OutputB, 1, 0x488, 0},
	{pin.GPIO_EMC_08, 1, 1, OutputA, 1, 0x47c, 0},
	{pin.GPIO_EMC_09, 1, 1, OutputB, 1, 0x48c, 0},
	{pin.GPIO_EMC_10, 1, 2, OutputA, 1, 0x480, 0},
	{pin.GPIO_EMC_11, 1, 2, OutputB, 1, 0x490, 0},
	{pin.GPIO_EMC_12, 0, 3, OutputA, 4, 0x454, 1},
	{pin.GPIO_EMC_13, 0, 3, OutputB, 4, 0x464, 1},
	{pin.GPIO_EMC_17, 3, 3, OutputA, 1, 0x4a0, 0},
	{pin.GPIO_EMC_18, 3, 3, OutputB, 1, 0x0, 0},
	{pin.GPIO_EMC_19, 1, 3, OutputA, 1, 0x474, 1},
	{pin.GPIO_EMC_20, 1, 3, OutputB, 1, 0x484, 1},
	{pin.GPIO_EMC_21, 2, 3, OutputA, 1, 0x0, 0},
	{pin.GPIO_EMC_22, 2, 3, OutputB, 1, 0x0, 0},
	{pin.GPIO_EMC_23, 0, 0, OutputA, 1, 0x458, 0},
	{pin.GPIO_EMC_24, 0, 0, OutputB, 1, 0x468, 0},
	{pin.GPIO_EMC_25, 0, 1, OutputA, 1, 0x45c, 0},
	{pin.GPIO_EMC_26, 0, 1, OutputB, 1, 0x46c, 0},
	{pin.GPIO_EMC_27, 0, 2, OutputA, 1, 0x460, 0},
	{pin.GPIO_EMC_28, 0, 2, OutputB, 1, 0x470, 0},
	{pin.GPIO_EMC_29, 2, 0, OutputA, 1, 0x0, 0},
	{pin.GPIO_EMC_30, 2, 0, OutputB, 1, 0x0, 0},
	{pin.GPIO_EMC_31, 2, 1, OutputA, 1, 0x0, 0},
	{pin.GPIO_EMC_32, 2, 1, OutputB, 1, 0x0, 0},
	{pin.GPIO_EMC_33, 2, 2, OutputA, 1, 0x0, 0},
	{pin.GPIO_EMC_34, 2, 2, OutputB, 1, 0x0, 0},
	{pin.GPIO_EMC_38, 0, 3, OutputA, 1, 0x454, 2},
	{pin.GPIO_EMC_39, 0, 3, OutputB, 1, 0x464, 2},
	{pin.GPIO_AD_B0_00, 1, 3, OutputA, 0, 0x474, 2},
	{pin.GPIO_AD_B0_01, 1, 3, OutputB, 0, 0x484, 2},
	{pin.GPIO_AD_B0_02, 0, 0, OutputX, 4, 0x0, 0},
	{pin.GPIO_AD_B0_03, 0, 1, OutputX, 4, 0x0, 0},
	{pin.GPIO_AD_B0_09, 1, 3, OutputA, 1, 0x474, 3},
	{pin.GPIO_AD_B0_10, 0, 3, OutputA, 1, 0x454, 3},
	{pin.GPIO_AD_B0_11, 0, 3, OutputB, 1, 0x464, 3},
	{pin.GPIO_AD_B0_12, 0, 2, OutputX, 4, 0x0, 0},
	{pin.GPIO_AD_B0_13, 0, 3, OutputX, 4, 0x0, 0},
	{pin.GPIO_AD_B1_08, 3, 0, OutputA, 1, 0x494, 1},
	{pin.GPIO_AD_B1_09, 3, 1, OutputA, 1, 0x498, 1},
	{pin.GPIO_B0_06, 1, 0, OutputA, 2, 0x478, 1},
	{pin.GPIO_B0_07, 1, 0, OutputB, 2, 0x488, 1},
	{pin.GPIO_B0_08, 1, 1, OutputA, 2, 0x47c, 1},
	{pin.GPIO_B0_09, 1, 1, OutputB, 2, 0x48c, 1},
	{pin.GPIO_B0_10, 1, 2, OutputA, 2, 0x480, 1},
	{pin.GPIO_B0_11, 1, 2, OutputB, 2, 0x490, 1},
	{pin.GPIO_B1_00, 0, 3, OutputA, 6, 0x454, 4},
	{pin.GPIO_B1_01, 0, 3, OutputB, 6, 0x464, 4},
	{pin.GPIO_B1_02, 1, 3, OutputA, 6, 0x474, 4},
	{pin.GPIO_B1_03, 1, 3, OutputB, 6, 0x484, 3},
	{pin.GPIO_B1_14, 3, 2, OutputA, 1, 0x49c, 1},
	{pin.GPIO_B1_15, 3, 3, OutputA, 1, 0x4a0, 1},
	{pin.GPIO_SD_B0_00, 0, 0, OutputA, 1, 0x458, 1},
	{pin.GPIO_SD_B0_01, 0, 0, OutputB, 1, 0x468, 1},
	{pin.GPIO_SD_B0_02, 0, 1, OutputA, 1, 0x45c, 1},
	{pin.GPIO_SD_B0_03, 0, 1, OutputB, 1, 0x46c, 1},
	{pin.GPIO_SD_B0_04, 0, 2, OutputA, 1, 0x460, 1},
	{pin.GPIO_SD_B0_05, 0, 2, OutputB, 1, 0x470, 1},
	{pin.GPIO_SD_B1_00, 0, 3, OutputA, 2, 0x454, 0},
	{pin.GPIO_SD_B1_01, 0, 3, OutputB, 2, 0x464, 0},
	{pin.GPIO_SD_B1_02, 1, 3, OutputA, 2, 0x474, 0},
	{pin.GPIO_SD_B1_03, 1, 3, OutputB, 2, 0x484, 0},
}
