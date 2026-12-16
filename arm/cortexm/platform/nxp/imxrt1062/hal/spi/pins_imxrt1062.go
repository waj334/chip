// Code generated from MIMXRT1062.svd; DO NOT EDIT.

//go:build imxrt1062

package spi

import "pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/hal/pin"

type pinRole uint8

const (
	roleSCK pinRole = iota
	roleSDO
	roleSDI
	rolePCS0
)

type pinMux struct {
	p        pin.Pin
	inst     uint8
	role     pinRole
	alt      uint8
	daisyOff uint16
	daisyVal uint8
}

var lpspiPinMuxes = [...]pinMux{
	{pin.GPIO_EMC_00, 1, roleSCK, 2, 0x500, 1},
	{pin.GPIO_EMC_01, 1, rolePCS0, 2, 0x4fc, 1},
	{pin.GPIO_EMC_02, 1, roleSDO, 2, 0x508, 1},
	{pin.GPIO_EMC_03, 1, roleSDI, 2, 0x504, 1},
	{pin.GPIO_EMC_27, 0, roleSCK, 3, 0x4f0, 0},
	{pin.GPIO_EMC_28, 0, roleSDO, 3, 0x4f8, 0},
	{pin.GPIO_EMC_29, 0, roleSDI, 3, 0x4f4, 0},
	{pin.GPIO_EMC_30, 0, rolePCS0, 3, 0x4ec, 1},
	{pin.GPIO_AD_B0_00, 2, roleSCK, 7, 0x510, 0},
	{pin.GPIO_AD_B0_01, 2, roleSDO, 7, 0x518, 0},
	{pin.GPIO_AD_B0_02, 2, roleSDI, 7, 0x514, 0},
	{pin.GPIO_AD_B0_03, 2, rolePCS0, 7, 0x50c, 0},
	{pin.GPIO_AD_B1_12, 2, rolePCS0, 2, 0x50c, 1},
	{pin.GPIO_AD_B1_13, 2, roleSDI, 2, 0x514, 1},
	{pin.GPIO_AD_B1_14, 2, roleSDO, 2, 0x518, 1},
	{pin.GPIO_AD_B1_15, 2, roleSCK, 2, 0x510, 1},
	{pin.GPIO_B0_00, 3, rolePCS0, 3, 0x51c, 0},
	{pin.GPIO_B0_01, 3, roleSDI, 3, 0x524, 0},
	{pin.GPIO_B0_02, 3, roleSDO, 3, 0x528, 0},
	{pin.GPIO_B0_03, 3, roleSCK, 3, 0x520, 0},
	{pin.GPIO_B1_04, 3, rolePCS0, 1, 0x51c, 1},
	{pin.GPIO_B1_05, 3, roleSDI, 1, 0x524, 1},
	{pin.GPIO_B1_06, 3, roleSDO, 1, 0x528, 1},
	{pin.GPIO_B1_07, 3, roleSCK, 1, 0x520, 1},
	{pin.GPIO_SD_B0_00, 0, roleSCK, 4, 0x4f0, 1},
	{pin.GPIO_SD_B0_01, 0, rolePCS0, 4, 0x4ec, 0},
	{pin.GPIO_SD_B0_02, 0, roleSDO, 4, 0x4f8, 1},
	{pin.GPIO_SD_B0_03, 0, roleSDI, 4, 0x0, 0},
	{pin.GPIO_SD_B1_06, 1, rolePCS0, 4, 0x4fc, 0},
	{pin.GPIO_SD_B1_07, 1, roleSCK, 4, 0x500, 0},
	{pin.GPIO_SD_B1_09, 1, roleSDI, 4, 0x504, 0},
}
