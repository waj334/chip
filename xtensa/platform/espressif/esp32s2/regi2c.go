//go:build esp32s2

package esp32s2

import "volatile"

// The analog blocks (BOD, BBPLL, SAR ADC, APLL) are configured through an
// internal I2C bus. On ESP32-S2 the mask ROM's rom_i2c_* routines are faulty,
// so RegI2CRead and RegI2CWrite drive the I2C_ANA_MST controller directly
// (matching ESP-IDF's esp_rom_regi2c_esp32s2 patch).

const (
	sysconWifiClkEn  = 0x3F42_6090
	i2cRtcClkGateEn  = 1 << 18
	i2cRtcConfig0    = 0x6000_E048
	i2cRtcMagicShift = 4
	i2cRtcMagicMask  = 0x1FFF << i2cRtcMagicShift
	i2cRtcMagicVal   = 0x1C40 << i2cRtcMagicShift
	i2cRtcConfig1    = 0x6000_E044
	i2cRtcAllMask    = 0x7FFF << 8
	i2cRtcApllMask   = 1 << 14
	i2cRtcBbpllMask  = 1 << 17
	i2cRtcSarMask    = 1 << 18
	i2cRtcBodMask    = 1 << 22
	i2cRtcConfig2    = 0x6000_E000
	i2cRtcAddrShift  = 8
	i2cRtcDataShift  = 16
	i2cRtcWrCntl     = 1 << 24
	i2cRtcBusy       = 1 << 25
)

func enableRegI2CBlock(block uint8) {
	cfg0 := reg32(i2cRtcConfig0)
	volatile.StoreUint32(cfg0, (volatile.LoadUint32(cfg0)&^i2cRtcMagicMask)|i2cRtcMagicVal)

	cfg1 := reg32(i2cRtcConfig1)
	v1 := volatile.LoadUint32(cfg1) | i2cRtcAllMask

	clk := reg32(sysconWifiClkEn)
	volatile.StoreUint32(clk, volatile.LoadUint32(clk)|i2cRtcClkGateEn)

	switch block {
	case 0x61: // BOD
		v1 &^= i2cRtcBodMask
	case 0x66: // BBPLL
		v1 &^= i2cRtcBbpllMask
	case 0x69: // SAR ADC
		v1 &^= i2cRtcSarMask
	case 0x6D: // APLL
		v1 &^= i2cRtcApllMask
	}
	volatile.StoreUint32(cfg1, v1)
}

func regI2CReadRaw(block, reg uint8) uint8 {
	cfg2 := reg32(i2cRtcConfig2)
	volatile.StoreUint32(cfg2, uint32(block)|uint32(reg)<<i2cRtcAddrShift)
	for volatile.LoadUint32(cfg2)&i2cRtcBusy != 0 {
	}
	return uint8(volatile.LoadUint32(cfg2) >> i2cRtcDataShift)
}

func regI2CWriteRaw(block, reg, val uint8) {
	cfg2 := reg32(i2cRtcConfig2)
	cmd := uint32(block) | uint32(reg)<<i2cRtcAddrShift | i2cRtcWrCntl | uint32(val)<<i2cRtcDataShift
	volatile.StoreUint32(cfg2, cmd)
	for volatile.LoadUint32(cfg2)&i2cRtcBusy != 0 {
	}
}

// RegI2CRead reads bits msb..lsb of an analog block's register.
func RegI2CRead(block, hostID, reg, msb, lsb uint8) uint8 {
	_ = hostID
	s := Lock()
	enableRegI2CBlock(block)
	raw := regI2CReadRaw(block, reg)
	Unlock(s)
	width := msb - lsb + 1
	mask := uint8((uint16(1) << width) - 1)
	return (raw >> lsb) & mask
}

// RegI2CWrite writes bits msb..lsb of an analog block's register.
func RegI2CWrite(block, hostID, reg, msb, lsb, data uint8) {
	_ = hostID
	s := Lock()
	enableRegI2CBlock(block)
	cur := regI2CReadRaw(block, reg)
	width := msb - lsb + 1
	fieldMask := uint8(((uint16(1) << width) - 1) << lsb)
	next := (cur &^ fieldMask) | ((data << lsb) & fieldMask)
	regI2CWriteRaw(block, reg, next)
	Unlock(s)
}
