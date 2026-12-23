//go:build esp32

package esp32

import "volatile"

const (
	wdtWriteKey = 0x50D8_3AA1

	rtcCntlBase   = 0x3FF4_8000
	rtcOptions0   = rtcCntlBase + 0x00
	rtcClkConf    = rtcCntlBase + 0x70
	rtcWdtConfig0 = rtcCntlBase + 0x8C
	rtcWdtProtect = rtcCntlBase + 0xA4
	rtcSwCPUStall = rtcCntlBase + 0xAC

	timg0Base       = 0x3FF5_F000
	timg1Base       = 0x3FF6_0000
	timgWdtConfig0  = 0x48
	timgWdtWProtect = 0x64
)

// disableWatchdogs stops the watchdogs the ROM and the bootloader leave
// running: the RTC watchdog and both timer groups' main watchdogs.
func disableWatchdogs() {
	volatile.StoreUint32(reg32(rtcWdtProtect), wdtWriteKey)
	volatile.StoreUint32(reg32(rtcWdtConfig0), 0)
	volatile.StoreUint32(reg32(rtcWdtProtect), 0)

	volatile.StoreUint32(reg32(timg0Base+timgWdtWProtect), wdtWriteKey)
	volatile.StoreUint32(reg32(timg0Base+timgWdtConfig0), 0)
	volatile.StoreUint32(reg32(timg0Base+timgWdtWProtect), 0)

	volatile.StoreUint32(reg32(timg1Base+timgWdtWProtect), wdtWriteKey)
	volatile.StoreUint32(reg32(timg1Base+timgWdtConfig0), 0)
	volatile.StoreUint32(reg32(timg1Base+timgWdtWProtect), 0)
}

//sigo:extern ets_update_cpu_frequency_rom
func romUpdateCPUFrequency(mhz uint32)

//sigo:extern g_ticks_per_us_app
var gTicksPerUsApp uint32

// cpuFreqHz is the core clock in Hz, latched in raiseCPUClock from the
// hardware clock registers.
var cpuFreqHz uint32 = 80_000_000

// cpuFrequency returns the core clock in Hz (CCOUNT counts at this rate).
func cpuFrequency() uint32 {
	return cpuFreqHz
}

const (
	dportCPUPerConf  = dportBase + 0x3C
	cpuPeriodSelMask = 3
	cpuPeriodSel80   = 0
	cpuPeriodSel160  = 1
	cpuPeriodSel240  = 2
	socClkSelShift   = 27
	socClkSelMask    = 3
	socClkSelPLL     = 1
)

// raiseCPUClock moves the cores from the bootloader's 80 MHz to 160 MHz,
// ESP-IDF's default for the ESP32, and synchronizes both cores' ROM
// ticks-per-microsecond counters with the actual hardware clock. Both 80 and
// 160 MHz run at the same core voltage; 240 MHz needs a higher one, so it is
// left alone if already selected by the bootloader.
func raiseCPUClock() {
	clkConf := volatile.LoadUint32(reg32(rtcClkConf))
	var mhz uint32
	if (clkConf>>socClkSelShift)&socClkSelMask == socClkSelPLL {
		perConf := volatile.LoadUint32(reg32(dportCPUPerConf))
		sel := perConf & cpuPeriodSelMask
		if sel == cpuPeriodSel80 {
			volatile.StoreUint32(reg32(dportCPUPerConf), (perConf&^cpuPeriodSelMask)|cpuPeriodSel160)
			sel = cpuPeriodSel160
		}
		switch sel {
		case cpuPeriodSel160:
			mhz = 160
		case cpuPeriodSel240:
			mhz = 240
		default:
			mhz = 80
		}
	} else {
		mhz = XTALFrequency / 1_000_000
	}
	cpuFreqHz = mhz * 1_000_000
	romUpdateCPUFrequency(mhz)
	volatile.StoreUint32(&gTicksPerUsApp, mhz)
}

// Monotonic 64-bit hardware timer: TIMG0's dedicated LACT counter running at
// 2 MHz (80 MHz APB / 40), leaving all four general-purpose timers (TIMG0
// T0/T1 and TIMG1 T0/T1) free for hal/timer. Supported on both real ESP32
// hardware and Espressif's QEMU (-machine esp32).
const (
	lactConfig = timg0Base + 0x70
	lactLo     = timg0Base + 0x78
	lactHi     = timg0Base + 0x7C
	lactUpdate = timg0Base + 0x80
	lactLoadLo = timg0Base + 0x8C
	lactLoadHi = timg0Base + 0x90
	lactLoad   = timg0Base + 0x94

	lactDivShift = 13
	lactIncrease = 1 << 30
	lactEn       = 1 << 31

	// SystimerFrequency is the monotonic hardware timer's count rate (2 MHz).
	SystimerFrequency = 2_000_000
	lactDivider       = APBFrequency / SystimerFrequency // 40
)

// startSystimer starts TIMG0's 64-bit LACT counter at 2 MHz. It only writes
// registers, so it runs in _preinit.
func startSystimer() {
	clk, rst, mask := PeriphTimerGroup0.regs()
	if volatile.LoadUint32(clk)&mask == 0 || volatile.LoadUint32(rst)&mask != 0 {
		volatile.StoreUint32(clk, volatile.LoadUint32(clk)|mask)
		volatile.StoreUint32(rst, volatile.LoadUint32(rst)&^mask)
	}
	volatile.StoreUint32(reg32(lactConfig), 0)
	volatile.StoreUint32(reg32(lactLoadLo), 0)
	volatile.StoreUint32(reg32(lactLoadHi), 0)
	volatile.StoreUint32(reg32(lactLoad), 1)
	volatile.StoreUint32(reg32(lactConfig), (lactDivider<<lactDivShift)|lactIncrease|lactEn)
}

// Ticks returns the monotonic timer count (2 MHz, 64 bits).
func Ticks() uint64 {
	state := Lock()
	volatile.StoreUint32(reg32(lactUpdate), 1)
	lo := volatile.LoadUint32(reg32(lactLo))
	hi := volatile.LoadUint32(reg32(lactHi))
	Unlock(state)
	return uint64(hi)<<32 | uint64(lo)
}

// nanotime is the runtime's clock: the 64-bit LACT counter, so time keeps
// step with the hardware even when a core misses scheduler ticks while its
// interrupts are masked.
//
//sigo:export nanotime runtime.nanotime
func nanotime() uint64 {
	return Ticks() * (1_000_000_000 / SystimerFrequency)
}

// Micros returns microseconds since boot from the LACT counter.
func Micros() uint64 {
	return Ticks() / (SystimerFrequency / 1_000_000)
}

// DelayMicros busy-waits for us microseconds.
func DelayMicros(us uint32) {
	end := Ticks() + uint64(us)*(SystimerFrequency/1_000_000)
	for Ticks() < end {
	}
}

// SystemReset resets the chip (digital system and CPUs) through the RTC
// controller; the bootloader runs again.
func SystemReset() {
	const swSysRst = 1 << 31
	volatile.StoreUint32(reg32(rtcOptions0), volatile.LoadUint32(reg32(rtcOptions0))|swSysRst)
	for {
	}
}
