//go:build esp32

package esp32

import "volatile"

// Peripheral names a peripheral's clock-enable and reset bit in DPORT:
// PERIP_CLK_EN / PERIP_RST_EN (0x3FF0_00C0 / 0x3FF0_00C4) for bits 0-31,
// PERI_CLK_EN / PERI_RST_EN (0x3FF0_001C / 0x3FF0_0020) for bits 32-63.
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
	PeriphPWM0        Peripheral = 17
	PeriphI2C1        Peripheral = 18
	PeriphTWAI        Peripheral = 19
	PeriphPWM1        Peripheral = 20
	PeriphI2S1        Peripheral = 21
	PeriphSPIDMA      Peripheral = 22
	PeriphUART2       Peripheral = 23
	PeriphUARTMem     Peripheral = 24
	PeriphPWM2        Peripheral = 25
	PeriphPWM3        Peripheral = 26

	PeriphAES Peripheral = 32 + 0
	PeriphSHA Peripheral = 32 + 1
	PeriphRSA Peripheral = 32 + 2
)

const (
	dportBase       = 0x3FF0_0000
	dportPeriClkEn  = dportBase + 0x1C
	dportPeriRstEn  = dportBase + 0x20
	dportPeripClkEn = dportBase + 0xC0
	dportPeripRstEn = dportBase + 0xC4
)

func (p Peripheral) regs() (clk, rst *uint32, mask uint32) {
	if p >= 32 {
		return reg32(dportPeriClkEn), reg32(dportPeriRstEn), 1 << (p - 32)
	}
	return reg32(dportPeripClkEn), reg32(dportPeripRstEn), 1 << p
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

// XTALFrequency is the crystal frequency of standard ESP32-WROOM modules.
const XTALFrequency = 40_000_000

// CPUFrequency returns the core clock in Hz.
func CPUFrequency() uint32 {
	return cpuFrequency()
}
