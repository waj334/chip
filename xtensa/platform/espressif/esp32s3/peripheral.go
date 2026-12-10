//go:build esp32s3

package esp32s3

import (
	"volatile"
)

// Peripheral names a peripheral's clock-enable and reset bit in the SYSTEM
// block: PERIP_CLK_EN0/PERIP_RST_EN0 for bits 0-31, PERIP_CLK_EN1/
// PERIP_RST_EN1 for 32-63.
type Peripheral uint8

const (
	PeriphTimers      Peripheral = 0
	PeriphSPI01       Peripheral = 1
	PeriphUART0       Peripheral = 2
	PeriphWDG         Peripheral = 3
	PeriphI2S0        Peripheral = 4
	PeriphUART1       Peripheral = 5
	PeriphSPI2        Peripheral = 6
	PeriphI2C0        Peripheral = 7
	PeriphUHCI0       Peripheral = 8
	PeriphRMT         Peripheral = 9
	PeriphPCNT        Peripheral = 10
	PeriphLEDC        Peripheral = 11
	PeriphUHCI1       Peripheral = 12
	PeriphTimerGroup0 Peripheral = 13
	PeriphEFUSE       Peripheral = 14
	PeriphTimerGroup1 Peripheral = 15
	PeriphSPI3        Peripheral = 16
	PeriphMCPWM0      Peripheral = 17
	PeriphI2C1        Peripheral = 18
	PeriphTWAI        Peripheral = 19
	PeriphMCPWM1      Peripheral = 20
	PeriphI2S1        Peripheral = 21
	PeriphSPI2DMA     Peripheral = 22
	PeriphUSB         Peripheral = 23
	PeriphUARTMem     Peripheral = 24
	PeriphSPI3DMA     Peripheral = 27
	PeriphAPBSARADC   Peripheral = 28
	PeriphSystimer    Peripheral = 29
	PeriphADC2Arb     Peripheral = 30

	PeriphPeriBackup Peripheral = 32 + 0
	PeriphAES        Peripheral = 32 + 1
	PeriphSHA        Peripheral = 32 + 2
	PeriphRSA        Peripheral = 32 + 3
	PeriphDS         Peripheral = 32 + 4
	PeriphHMAC       Peripheral = 32 + 5
	PeriphDMA        Peripheral = 32 + 6
	PeriphSDIOHost   Peripheral = 32 + 7
	PeriphLCDCAM     Peripheral = 32 + 8
	PeriphUART2      Peripheral = 32 + 9
	PeriphUSBDevice  Peripheral = 32 + 10
)

const (
	systemBase       = 0x600C_0000
	systemPeriClkEn0 = systemBase + 0x18
	systemPeriRstEn0 = systemBase + 0x20
)

func (p Peripheral) regs() (clk, rst *uint32, mask uint32) {
	off := uintptr(p/32) * 4
	return reg32(systemPeriClkEn0 + off), reg32(systemPeriRstEn0 + off), 1 << (p % 32)
}

// Enable ungates the peripheral's clock and releases its reset.
func (p Peripheral) Enable() {
	clk, rst, mask := p.regs()
	state := Lock()
	volatile.StoreUint32(clk, volatile.LoadUint32(clk)|mask)
	volatile.StoreUint32(rst, volatile.LoadUint32(rst)&^mask)
	Unlock(state)
}

// Disable holds the peripheral in reset and gates its clock.
func (p Peripheral) Disable() {
	clk, rst, mask := p.regs()
	state := Lock()
	volatile.StoreUint32(rst, volatile.LoadUint32(rst)|mask)
	volatile.StoreUint32(clk, volatile.LoadUint32(clk)&^mask)
	Unlock(state)
}

// Reset pulses the peripheral's reset with its clock running.
func (p Peripheral) Reset() {
	clk, rst, mask := p.regs()
	state := Lock()
	volatile.StoreUint32(clk, volatile.LoadUint32(clk)|mask)
	volatile.StoreUint32(rst, volatile.LoadUint32(rst)|mask)
	volatile.StoreUint32(rst, volatile.LoadUint32(rst)&^mask)
	Unlock(state)
}

// Enabled reports whether the peripheral's clock runs and its reset is
// released.
func (p Peripheral) Enabled() bool {
	clk, rst, mask := p.regs()
	return volatile.LoadUint32(clk)&mask != 0 && volatile.LoadUint32(rst)&mask == 0
}

// APBFrequency is the APB clock the peripherals run from: 80 MHz whenever
// the CPU runs from the PLL, which the bootloader selects.
const APBFrequency = 80_000_000

// XTALFrequency is the crystal frequency of every ESP32-S3 module.
const XTALFrequency = 40_000_000

// CPUFrequency returns the core clock in Hz.
func CPUFrequency() uint32 {
	return cpuFrequency()
}
