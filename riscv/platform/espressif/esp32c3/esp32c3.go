//go:build esp32c3

package esp32c3

import (
	"os"
	"unsafe"
	"volatile"

	"pkg.si-go.dev/chip/riscv/platform/espressif/esp32c3/reg/systimer"
	"pkg.si-go.dev/chip/riscv/rv32"
)

const (
	// Write-protect keys of the watchdogs.
	wdtKey = 0x50D8_3AA1
	swdKey = 0x8F1D_312A

	// The system timer counts at 16 MHz whatever the CPU clock.
	systimerFrequency = 16_000_000
	ticksPerMillis    = systimerFrequency / 1000

	sourceSystimerTarget0 = 37
)

// CPU interrupt lines. Every enabled peripheral source shares lineDevices;
// the scheduler tick has its own line.
const (
	lineDevices = 1
	lineTick    = 2
)

func init() {
	SetCPUFrequency(160_000_000)
	os.Stdout = &Console
	os.Stderr = &Console
	rv32.ExitHook = exit
	rv32.Controller = intmatrix{}
}

// Watchdog registers. disableWatchdogs runs before .data and package
// initialization are guaranteed, so it uses fixed addresses rather than the
// reg packages' pointer variables.
const (
	timg0Base       = 0x6001_F000
	timg1Base       = 0x6002_0000
	timgWdtConfig0  = 0x48
	timgWdtProtect  = 0x64
	timgWdtUpdateEn = 1 << 22 // WDT_CONF_UPDATE_EN

	rtcCntlBase      = 0x6000_8000
	rtcWdtConfig0    = rtcCntlBase + 0x90
	rtcWdtProtect    = rtcCntlBase + 0xA8
	rtcSwdConf       = rtcCntlBase + 0xAC
	rtcSwdProtect    = rtcCntlBase + 0xB0
	rtcSwdAutoFeedEn = 1 << 31
)

// disableWatchdogs stops the watchdogs the ROM and the bootloader leave
// running: both timer-group watchdogs, the RTC watchdog, and the super
// watchdog (set to feed itself). It runs first, before .bss is cleared.
//
//sigo:export _preinit
//sigo:section .iram1
func disableWatchdogs() {
	for _, base := range [2]uintptr{timg0Base, timg1Base} {
		volatile.StoreUint32(reg32(base+timgWdtProtect), wdtKey)
		volatile.StoreUint32(reg32(base+timgWdtConfig0), 0)
		volatile.StoreUint32(reg32(base+timgWdtConfig0), timgWdtUpdateEn)
		volatile.StoreUint32(reg32(base+timgWdtProtect), 0)
	}

	volatile.StoreUint32(reg32(rtcWdtProtect), wdtKey)
	volatile.StoreUint32(reg32(rtcWdtConfig0), 0)
	volatile.StoreUint32(reg32(rtcWdtProtect), 0)

	volatile.StoreUint32(reg32(rtcSwdProtect), swdKey)
	volatile.StoreUint32(reg32(rtcSwdConf), volatile.LoadUint32(reg32(rtcSwdConf))|rtcSwdAutoFeedEn)
	volatile.StoreUint32(reg32(rtcSwdProtect), 0)
}

// Interrupt matrix (INTERRUPT_CORE0).
const (
	intmatrixBase    = 0x600C_2000
	intStatus0       = intmatrixBase + 0x0F8
	intStatus1       = intmatrixBase + 0x0FC
	cpuIntEnable     = intmatrixBase + 0x104
	cpuIntType       = intmatrixBase + 0x108
	cpuIntPriority0  = intmatrixBase + 0x114
	cpuIntThreshold  = intmatrixBase + 0x194
	intmatrixSources = 62
)

func reg32(addr uintptr) *uint32 {
	return (*uint32)(unsafe.Pointer(addr))
}

// mapSource routes an interrupt source to a CPU line; line 0 disconnects it.
func mapSource(source, line uint32) {
	volatile.StoreUint32(reg32(intmatrixBase+uintptr(source)*4), line)
}

// enabledSources is the set of sources routed to lineDevices.
var enabledSources [2]uint32

type intmatrix struct{}

func (intmatrix) Enable(i rv32.Interrupt) {
	if i < 0 || i >= intmatrixSources {
		return
	}
	state := rv32.DisableInterrupts()
	enabledSources[i/32] |= 1 << (i % 32)
	mapSource(uint32(i), lineDevices)
	rv32.EnableInterrupts(state)
}

func (intmatrix) Disable(i rv32.Interrupt) {
	if i < 0 || i >= intmatrixSources {
		return
	}
	state := rv32.DisableInterrupts()
	mapSource(uint32(i), 0)
	enabledSources[i/32] &^= 1 << (i % 32)
	rv32.EnableInterrupts(state)
}

// SetPriority is a no-op: priorities belong to CPU lines, and every source
// shares one.
func (intmatrix) SetPriority(rv32.Interrupt, uint8) {}

func enableLine(line uint32) {
	// Level-triggered, priority 1, at the threshold (lines below it are
	// masked).
	volatile.StoreUint32(reg32(cpuIntType), volatile.LoadUint32(reg32(cpuIntType))&^(1<<line))
	volatile.StoreUint32(reg32(cpuIntPriority0+uintptr(line)*4), 1)
	volatile.StoreUint32(reg32(cpuIntEnable), volatile.LoadUint32(reg32(cpuIntEnable))|1<<line)
}

//sigo:export _rv32_start_timer
func startTimer() {
	// Disconnect every source the bootloader may have left routed.
	for s := uint32(0); s < intmatrixSources; s++ {
		mapSource(s, 0)
	}
	volatile.StoreUint32(reg32(cpuIntThreshold), 1)

	st := systimer.Systimer
	st.Target0conf.Store(ticksPerMillis | systimer.RegisterTarget0confFieldTarget0periodmodeMask)
	st.Comp0load.Store(systimer.RegisterComp0loadFieldTimercomp0loadMask)
	st.Conf.StoreBits(systimer.RegisterConfFieldTarget0workenMask)
	st.Intclr.Store(systimer.RegisterIntclrFieldTarget0intclrMask)
	st.Intena.StoreBits(systimer.RegisterIntenaFieldTarget0intenaMask)

	mapSource(sourceSystimerTarget0, lineTick)
	enableLine(lineTick)
	enableLine(lineDevices)
}

//sigo:export _rv32_interrupt
//sigo:section .iram1
func interrupt(line uint32) {
	switch line {
	case lineTick:
		systimer.Systimer.Intclr.Store(systimer.RegisterIntclrFieldTarget0intclrMask)
		rv32.Tick()
	case lineDevices:
		pending := [2]uint32{
			volatile.LoadUint32(reg32(intStatus0)) & enabledSources[0],
			volatile.LoadUint32(reg32(intStatus1)) & enabledSources[1],
		}
		for w, bits := range pending {
			for bits != 0 {
				b := uint32(0)
				for bits&(1<<b) == 0 {
					b++
				}
				bits &^= 1 << b
				dispatchInterrupt(uint32(w)*32 + b)
			}
		}
	}
}

//sigo:extern rv32_dispatch_interrupt
func dispatchInterrupt(source uint32)

func exit(code int) {
	print("\nexit status ", code, "\n")
	for {
		rv32.WFI()
	}
}
