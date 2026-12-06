//go:build esp32c3

package esp32c3

import (
	"volatile"

	"pkg.si-go.dev/chip/riscv/rv32"
)

// Peripheral names a peripheral's clock-enable and reset bit in the SYSTEM
// block: PERIP_CLK_EN0/PERIP_RST_EN0 for bits 0-31, PERIP_CLK_EN1/
// PERIP_RST_EN1 for 32-63.
type Peripheral uint8

const (
	PeriphTimers      Peripheral = 0
	PeriphUART0       Peripheral = 2
	PeriphWDG         Peripheral = 3
	PeriphI2S0        Peripheral = 4
	PeriphUART1       Peripheral = 5
	PeriphSPI2        Peripheral = 6
	PeriphI2C0        Peripheral = 7
	PeriphUHCI0       Peripheral = 8
	PeriphRMT         Peripheral = 9
	PeriphLEDC        Peripheral = 11
	PeriphTimerGroup0 Peripheral = 13
	PeriphTimerGroup1 Peripheral = 15
	PeriphTWAI        Peripheral = 19
	PeriphSPI2DMA     Peripheral = 22
	PeriphUSBDevice   Peripheral = 23
	PeriphUARTMem     Peripheral = 24
	PeriphAPBSARADC   Peripheral = 28
	PeriphSystimer    Peripheral = 29

	PeriphAES   Peripheral = 32 + 1
	PeriphSHA   Peripheral = 32 + 2
	PeriphRSA   Peripheral = 32 + 3
	PeriphDS    Peripheral = 32 + 4
	PeriphHMAC  Peripheral = 32 + 5
	PeriphDMA   Peripheral = 32 + 6
	PeriphTSENS Peripheral = 32 + 10
)

const (
	systemBase       = 0x600C_0000
	systemCPUPerConf = systemBase + 0x08
	systemPeriClkEn0 = systemBase + 0x10
	systemPeriRstEn0 = systemBase + 0x18
	systemSysclkConf = systemBase + 0x58
)

func (p Peripheral) regs() (clk, rst *uint32, mask uint32) {
	off := uintptr(p/32) * 4
	return reg32(systemPeriClkEn0 + off), reg32(systemPeriRstEn0 + off), 1 << (p % 32)
}

// Enable ungates the peripheral's clock and releases its reset.
func (p Peripheral) Enable() {
	clk, rst, mask := p.regs()
	state := rv32.DisableInterrupts()
	volatile.StoreUint32(clk, volatile.LoadUint32(clk)|mask)
	volatile.StoreUint32(rst, volatile.LoadUint32(rst)&^mask)
	rv32.EnableInterrupts(state)
}

// Disable holds the peripheral in reset and gates its clock.
func (p Peripheral) Disable() {
	clk, rst, mask := p.regs()
	state := rv32.DisableInterrupts()
	volatile.StoreUint32(rst, volatile.LoadUint32(rst)|mask)
	volatile.StoreUint32(clk, volatile.LoadUint32(clk)&^mask)
	rv32.EnableInterrupts(state)
}

// Reset pulses the peripheral's reset with its clock running.
func (p Peripheral) Reset() {
	clk, rst, mask := p.regs()
	state := rv32.DisableInterrupts()
	volatile.StoreUint32(clk, volatile.LoadUint32(clk)|mask)
	volatile.StoreUint32(rst, volatile.LoadUint32(rst)|mask)
	volatile.StoreUint32(rst, volatile.LoadUint32(rst)&^mask)
	rv32.EnableInterrupts(state)
}

// Enabled reports whether the peripheral is clocked and out of reset.
func (p Peripheral) Enabled() bool {
	clk, rst, mask := p.regs()
	return volatile.LoadUint32(clk)&mask != 0 && volatile.LoadUint32(rst)&mask == 0
}

// Clocks. The crystal is 40 MHz on every ESP32-C3 module.
const (
	XTALFrequency   = 40_000_000
	FOSCFrequency   = 17_500_000
	PLLAPBFrequency = 80_000_000
)

// Clock sources for SYSCLK_CONF.SOC_CLK_SEL.
const (
	clkSelXTAL = 0
	clkSelPLL  = 1
	clkSelFOSC = 2
)

func sysclk() (sel, preDiv uint32) {
	v := volatile.LoadUint32(reg32(systemSysclkConf))
	return (v >> 10) & 3, v & 0x3FF
}

// CPUFrequency returns the CPU clock in Hz.
func CPUFrequency() uint32 {
	sel, preDiv := sysclk()
	switch sel {
	case clkSelPLL:
		if volatile.LoadUint32(reg32(systemCPUPerConf))&3 == 1 {
			return 160_000_000
		}
		return 80_000_000
	case clkSelFOSC:
		return FOSCFrequency / (preDiv + 1)
	}
	return XTALFrequency / (preDiv + 1)
}

// APBFrequency returns the APB (peripheral bus) clock in Hz: 80 MHz while
// the CPU runs from the PLL, else the CPU clock.
func APBFrequency() uint32 {
	if sel, _ := sysclk(); sel == clkSelPLL {
		return PLLAPBFrequency
	}
	return CPUFrequency()
}

//sigo:extern ets_update_cpu_frequency
func romUpdateCPUFrequency(mhz uint32)

// SetCPUFrequency selects 80 or 160 MHz from the PLL. The bootloader leaves
// the PLL running (it clocks flash from it); from the crystal this returns
// false and changes nothing.
func SetCPUFrequency(hz uint32) bool {
	sel, _ := sysclk()
	if sel != clkSelPLL {
		return false
	}
	var period uint32
	switch hz {
	case 80_000_000:
		period = 0
	case 160_000_000:
		period = 1
	default:
		return false
	}
	state := rv32.DisableInterrupts()
	v := volatile.LoadUint32(reg32(systemCPUPerConf))
	volatile.StoreUint32(reg32(systemCPUPerConf), v&^3|period)
	romUpdateCPUFrequency(hz / 1_000_000)
	rv32.EnableInterrupts(state)
	return true
}

// System timer (unit 0, 16 MHz, also the scheduler tick's counter).
const (
	systimerBase    = 0x6002_3000
	systimerUnit0Op = systimerBase + 0x04
	systimerUnit0Hi = systimerBase + 0x40
	systimerUnit0Lo = systimerBase + 0x44

	// SystimerFrequency is the system timer's count rate.
	SystimerFrequency = systimerFrequency
)

// Ticks returns the system timer count (16 MHz, 52 bits).
func Ticks() uint64 {
	state := rv32.DisableInterrupts()
	volatile.StoreUint32(reg32(systimerUnit0Op), 1<<30) // TIMER_UNIT0_UPDATE
	for volatile.LoadUint32(reg32(systimerUnit0Op))&(1<<29) == 0 {
	}
	hi := volatile.LoadUint32(reg32(systimerUnit0Hi))
	lo := volatile.LoadUint32(reg32(systimerUnit0Lo))
	rv32.EnableInterrupts(state)
	return uint64(hi)<<32 | uint64(lo)
}

// Micros returns microseconds since boot from the system timer.
func Micros() uint64 {
	return Ticks() / (SystimerFrequency / 1_000_000)
}

// DelayMicros busy-waits for us microseconds.
func DelayMicros(us uint32) {
	end := Ticks() + uint64(us)*(SystimerFrequency/1_000_000)
	for Ticks() < end {
	}
}

// SystemReset resets the chip (digital system and CPU) through the RTC
// controller; the bootloader runs again.
func SystemReset() {
	const rtcOptions0 = 0x6000_8000
	const swSysRst = 1 << 31
	volatile.StoreUint32(reg32(rtcOptions0), volatile.LoadUint32(reg32(rtcOptions0))|swSysRst)
	for {
	}
}
