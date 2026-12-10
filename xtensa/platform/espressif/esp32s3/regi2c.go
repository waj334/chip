//go:build esp32s3

package esp32s3

// The analog blocks (PLL, bias, SAR ADC) are configured through an
// internal I2C bus; the mask ROM provides its accessors. They are not
// reentrant, so both cores serialize on the register lock.

//sigo:extern rom_i2c_readReg_Mask
func romI2CReadRegMask(block, hostID, reg, msb, lsb uint32) uint32

//sigo:extern rom_i2c_writeReg_Mask
func romI2CWriteRegMask(block, hostID, reg, msb, lsb, data uint32)

// RegI2CRead reads bits msb..lsb of an analog block's register.
func RegI2CRead(block, hostID, reg, msb, lsb uint8) uint8 {
	s := Lock()
	v := uint8(romI2CReadRegMask(uint32(block), uint32(hostID), uint32(reg), uint32(msb), uint32(lsb)))
	Unlock(s)
	return v
}

// RegI2CWrite writes bits msb..lsb of an analog block's register.
func RegI2CWrite(block, hostID, reg, msb, lsb, data uint8) {
	s := Lock()
	romI2CWriteRegMask(uint32(block), uint32(hostID), uint32(reg), uint32(msb), uint32(lsb), uint32(data))
	Unlock(s)
}
