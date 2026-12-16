// Code generated from MIMXRT1062.svd; DO NOT EDIT.

//go:build imxrt1062

package i2c

import "pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/hal/pin"

type pinMux struct {
	p        pin.Pin
	inst     uint8
	isSCL    bool
	alt      uint8
	daisyOff uint16
	daisyVal uint8
}

var lpi2cPinMuxes = [...]pinMux{
	{pin.GPIO_EMC_11, 3, false, 2, 0x4e8, 0},
	{pin.GPIO_EMC_12, 3, true, 2, 0x4e4, 0},
	{pin.GPIO_EMC_21, 2, false, 2, 0x4e0, 0},
	{pin.GPIO_EMC_22, 2, true, 2, 0x4dc, 0},
	{pin.GPIO_AD_B0_12, 3, true, 0, 0x4e4, 1},
	{pin.GPIO_AD_B0_13, 3, false, 0, 0x4e8, 1},
	{pin.GPIO_AD_B1_00, 0, true, 3, 0x4cc, 1},
	{pin.GPIO_AD_B1_01, 0, false, 3, 0x4d0, 1},
	{pin.GPIO_AD_B1_06, 2, false, 1, 0x4e0, 2},
	{pin.GPIO_AD_B1_07, 2, true, 1, 0x4dc, 2},
	{pin.GPIO_B0_04, 1, true, 2, 0x4d4, 1},
	{pin.GPIO_B0_05, 1, false, 2, 0x4d8, 1},
	{pin.GPIO_SD_B0_00, 2, true, 2, 0x4dc, 1},
	{pin.GPIO_SD_B0_01, 2, false, 2, 0x4e0, 1},
	{pin.GPIO_SD_B1_04, 0, true, 2, 0x4cc, 0},
	{pin.GPIO_SD_B1_05, 0, false, 2, 0x4d0, 0},
	{pin.GPIO_SD_B1_10, 1, false, 3, 0x4d8, 0},
	{pin.GPIO_SD_B1_11, 1, true, 3, 0x4d4, 0},
}
