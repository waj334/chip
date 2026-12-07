//go:build nrf52840

// Package nrf52840 provides low-level startup, clock initialization, microsecond
// timing, factory device identification, and bootloader reset helpers for the
// Nordic Semiconductor nRF52840 SoC.
package nrf52840

import (
	"sync/atomic"
	"unsafe"

	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/reg/clock"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/reg/ficr"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/reg/nvmc"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/reg/power"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/reg/timer0"
)

const (
	// CPUFrequencyHz is the Cortex-M4F core clock frequency (64 MHz).
	CPUFrequencyHz = 64_000_000

	// PCLK16MFrequencyHz is the peripheral base clock feeding TIMER/UARTE/SPIM/TWIM.
	PCLK16MFrequencyHz = 16_000_000

	// LFCLKFrequencyHz is the 32.768 kHz low-frequency clock feeding RTC0..2 and WDT.
	LFCLKFrequencyHz = 32_768

	// SRAMBounds in the Cortex-M4 Data RAM map accessible by EasyDMA peripherals.
	SRAMStart uintptr = 0x2000_0000
	SRAMEnd   uintptr = 0x2004_0000

	// Adafruit_nRF52_Bootloader GPREGRET magic values.
	DFUMagicSerialOnlyReset = 0x4E
	DFUMagicUF2Reset        = 0x57
	DFUMagicOTAReset        = 0xA8
)

// IRQLock serializes short critical sections by masking PRIMASK.
type IRQLock struct{}

func (IRQLock) Lock() uint32       { return cortexm.DisableInterrupts() }
func (IRQLock) Unlock(mask uint32) { cortexm.EnableInterrupts(mask) }

var (
	sysTickNextUs uint32
	microsHigh    uint32
	microsLastLow uint32
	millisCount   uint64
)

// postinit enables the flash instruction cache, DC/DC buck converter, 64 MHz
// crystal oscillator (HFXO), 32.768 kHz LFCLK, and an always-on 1 MHz / 1 ms
// runtime tick on TIMER4 (since Cortex-M4 SysTick halts during WFE on nRF52).
//
//sigo:export _postinit
func postinit() {
	// 1. Enable zero-wait-state flash instruction cache.
	nvmc.Nvmc.Icachecnf.SetCacheen(true)

	// 2. Enable main DC/DC regulator for reduced current draw and heat.
	power.Power.Dcdcen.Store(1)

	// 3. Start 64 MHz external HFXO crystal required for RADIO, USBD, and NFCT.
	clock.Clock.Eventshfclkstarted.Store(0)
	clock.Clock.Taskshfclkstart.Store(1)
	for i := 0; i < 300_000 && clock.Clock.Eventshfclkstarted.Load() == 0; i++ {
	}

	// 4. Start 32.768 kHz LFCLK: prefer external LFXO crystal (SRC=1) with
	// automatic fallback to internal LFRC (SRC=0) if no crystal is fitted.
	clock.Clock.Taskslfclkstop.Store(1)
	clock.Clock.Eventslfclkstarted.Store(0)
	clock.Clock.Lfclksrc.Store(1) // Xtal
	clock.Clock.Taskslfclkstart.Store(1)
	for i := 0; i < 2_500_000 && clock.Clock.Eventslfclkstarted.Load() == 0; i++ {
	}
	if clock.Clock.Eventslfclkstarted.Load() == 0 {
		clock.Clock.Taskslfclkstop.Store(1)
		clock.Clock.Lfclksrc.Store(0) // RC
		clock.Clock.Eventslfclkstarted.Store(0)
		clock.Clock.Taskslfclkstart.Store(1)
		for i := 0; i < 200_000 && clock.Clock.Eventslfclkstarted.Load() == 0; i++ {
		}
	}

	// 5. Disable Cortex-M4 SysTick (which halts during WFE on nRF52840) and
	// drive both Micros() and the 1 ms scheduler tick from TIMER4 @ 1 MHz.
	cortexm.SysTickFrequency = CPUFrequencyHz
	cortexm.UseExternalTick = true

	t4 := timer0.Timer4
	t4.Tasksstop.Store(1)
	t4.Tasksclear.Store(1)
	t4.Mode.Store(0)      // Timer mode
	t4.Bitmode.Store(3)   // 32-bit width
	t4.Prescaler.Store(4) // 16 MHz / 2^4 = 1 MHz (1 us per tick)
	t4.Shorts.Store(0)
	t4.Intenclr.Store(0xFFFFFFFF)

	sysTickNextUs = 1000
	t4.Eventscompare[0].Store(0)
	t4.Cc[0].Store(sysTickNextUs)
	t4.Intenset.Store(1 << 16) // COMPARE0 interrupt enable

	IrqTimer4.SetPriority(0x80)
	IrqTimer4.Enable()
	t4.Tasksstart.Store(1)
}

//sigo:interrupt timer4Handler Timer4Handler
func timer4Handler() {
	t4 := timer0.Timer4
	if t4.Eventscompare[0].Load() == 0 {
		return
	}
	t4.Eventscompare[0].Store(0)

	// Capture current 32-bit microsecond count on CC[4] (dedicated to ISR).
	t4.Taskscapture[4].Store(1)
	now := t4.Cc[4].Load()
	if now < microsLastLow {
		atomic.AddUint32(&microsHigh, 1)
	}
	microsLastLow = now

	// Advance compare deadline in 1000 us steps without cumulative drift.
	steps := 0
	for int32(now-sysTickNextUs) >= 0 {
		sysTickNextUs += 1000
		t4.Cc[0].Store(sysTickNextUs)
		steps++
		t4.Taskscapture[4].Store(1)
		now = t4.Cc[4].Load()
		if steps >= 8 {
			sysTickNextUs = now + 1000
			t4.Cc[0].Store(sysTickNextUs)
			break
		}
	}
	if steps == 0 {
		sysTickNextUs += 1000
		t4.Cc[0].Store(sysTickNextUs)
		steps = 1
	}

	for i := 0; i < steps; i++ {
		atomic.AddUint64(&millisCount, 1)
		cortexm.AdvanceTick()
	}
}

// Micros returns the lower 32 bits of the 1 MHz free-running microsecond counter.
func Micros() uint32 {
	state := cortexm.DisableInterrupts()
	t4 := timer0.Timer4
	t4.Taskscapture[5].Store(1)
	us := t4.Cc[5].Load()
	cortexm.EnableInterrupts(state)
	return us
}

// Micros64 returns the monotonic 64-bit microsecond count since boot.
func Micros64() uint64 {
	state := cortexm.DisableInterrupts()
	t4 := timer0.Timer4
	t4.Taskscapture[5].Store(1)
	lo := t4.Cc[5].Load()
	hi := atomic.LoadUint32(&microsHigh)
	if lo < microsLastLow {
		hi++
	}
	cortexm.EnableInterrupts(state)
	return uint64(hi)<<32 | uint64(lo)
}

// Ticks returns the monotonic millisecond count since boot.
func Ticks() uint64 {
	return atomic.LoadUint64(&millisCount)
}

// DelayMicros busy-waits for at least us microseconds.
func DelayMicros(us uint32) {
	start := Micros()
	for Micros()-start < us {
	}
}

// InDataRAM reports whether ptr lies within the 256 KB internal SRAM region
// accessible by nRF52840 EasyDMA engines.
func InDataRAM(ptr unsafe.Pointer) bool {
	addr := uintptr(ptr)
	return addr >= SRAMStart && addr < SRAMEnd
}

// EnsureHFXO starts the 64 MHz crystal oscillator if it is not already active
// and waits until HFXO is running.
func EnsureHFXO() {
	// HFCLKSTAT: bit 0 = SRC (1 = Xtal), bit 16 = STATE (1 = Running).
	if clock.Clock.Hfclkstat.Load()&0x10001 == 0x10001 {
		return
	}
	clock.Clock.Eventshfclkstarted.Store(0)
	clock.Clock.Taskshfclkstart.Store(1)
	for i := 0; i < 300_000 && clock.Clock.Eventshfclkstarted.Load() == 0; i++ {
	}
}

// HFCLKRunningOnCrystal reports whether the 64 MHz HFXO crystal is active.
func HFCLKRunningOnCrystal() bool {
	return clock.Clock.Hfclkstat.Load()&0x10001 == 0x10001
}

// DeviceID returns the factory-programmed 64-bit unique device identifier from FICR.
func DeviceID() uint64 {
	lo := ficr.Ficr.Deviceid[0].Load()
	hi := ficr.Ficr.Deviceid[1].Load()
	return uint64(hi)<<32 | uint64(lo)
}

// DeviceAddr returns the factory-programmed 48-bit Bluetooth device address
// (little-endian: addr[0] is LSB, addr[5] is MSB) and whether it is a Random
// Static address. For Random Static addresses, bits 47:46 are set to 11b per
// Bluetooth Core Specification Vol 6, Part B, Section 1.3.2.1.
func DeviceAddr() (addr [6]byte, randomStatic bool) {
	lo := ficr.Ficr.Deviceaddr[0].Load()
	hi := ficr.Ficr.Deviceaddr[1].Load()
	addr[0] = byte(lo)
	addr[1] = byte(lo >> 8)
	addr[2] = byte(lo >> 16)
	addr[3] = byte(lo >> 24)
	addr[4] = byte(hi)
	addr[5] = byte(hi >> 8)
	randomStatic = (ficr.Ficr.Deviceaddrtype.Load() & 1) != 0
	if randomStatic {
		addr[5] |= 0xC0
	}
	return addr, randomStatic
}

// SystemReset triggers a full Cortex-M4 system reset.
func SystemReset() {
	cortexm.SystemReset()
}

// ResetToUF2Bootloader sets GPREGRET = 0x57 and resets into the Adafruit UF2 bootloader.
func ResetToUF2Bootloader() {
	cortexm.DisableInterrupts()
	power.Power.Gpregret.Store(DFUMagicUF2Reset)
	cortexm.SystemReset()
}

// ResetToSerialDFU sets GPREGRET = 0x4E and resets into Adafruit Serial-Only DFU mode.
func ResetToSerialDFU() {
	cortexm.DisableInterrupts()
	power.Power.Gpregret.Store(DFUMagicSerialOnlyReset)
	cortexm.SystemReset()
}
