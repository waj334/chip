//go:build esp32s3sim

package esp32s3sim

import (
	"asm"
	"asm/register"
	"os"

	"pkg.si-go.dev/chip/xtensa/lx"
)

const (
	// timer0Interrupt is the core interrupt line of CCOMPARE0 on the
	// ESP32-S3 core (level 1).
	timer0Interrupt = 6

	// The sim machine clocks the core at 40 MHz.
	ccountFrequency = 40_000_000
	ticksPerMillis  = ccountFrequency / 1000
)

func init() {
	// Route standard output (fmt, print/println, panic messages) through
	// semihosting so it appears on the emulator's stdout.
	os.Stdout = &lx.Semihosting
	os.Stderr = &lx.Semihosting

	// Report main's return or a runtime abort as the emulator's exit status.
	lx.ExitHook = lx.Semihosting.Exit
}

// setAtomCtl lets S32C1I (compare-and-swap) work on the sim machine's RAM,
// which QEMU maps as uncached (bypass): the reset value of ATOMCTL (0x28)
// raises an exception there. 0x29 performs it as a read-compare-write bus
// transaction, keeping the cached cases at the reset value.
func setAtomCtl() {
	asm.Inline(`
		movi a8, 0x29
		wsr a8, atomctl
		rsync
	`, asm.Clobber(register.A8))
}

//sigo:export _preinit
func preinit() {
	setAtomCtl()
}

// nextTick holds each core's next CCOMPARE0 deadline: every core has its
// own CCOUNT and timer.
var nextTick [2]uint32

// startCoreTimer arms the calling core's 1 ms tick.
func startCoreTimer() {
	c := lx.CoreID()
	nextTick[c] = lx.CycleCount() + ticksPerMillis
	lx.SetCompare0(nextTick[c])
	lx.EnableCoreInterrupts(1 << timer0Interrupt)
}

//sigo:export _lx_start_timer
func startTimer() {
	startCoreTimer()
}

//sigo:export _lx_interrupt
func interrupt() {
	c := lx.CoreID()
	pending := lx.PendingInterrupts()
	if pending&(1<<timer0Interrupt) != 0 {
		nextTick[c] += ticksPerMillis
		if now := lx.CycleCount(); int32(nextTick[c]-now) <= 0 {
			// Skip ticks missed while interrupts were masked.
			nextTick[c] = now + ticksPerMillis
		}
		// Writing CCOMPARE0 also clears the interrupt.
		lx.SetCompare0(nextTick[c])
		if c == 0 {
			// Core 0 keeps time.
			lx.Tick()
		} else {
			lx.Preempt()
		}
		pending &^= 1 << timer0Interrupt
		pollIPI(c)
	}
	if pending != 0 {
		lx.DisableCoreInterrupts(pending)
	}
}
