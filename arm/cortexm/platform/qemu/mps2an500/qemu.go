//go:build mps2an500

package mps2an500

import (
	"os"

	// The SysTick handler calls runtime.checksleep, which is defined by the
	// time package; link it in even when the program does not import time.
	_ "time"

	"pkg.si-go.dev/chip/arm/cortexm"
)

func init() {
	// The MPS2 FPGA images clock the core (and SysTick) at 25MHz.
	cortexm.SysTickFrequency = 25_000_000

	// Route standard output (fmt, print/println, panic messages) through
	// semihosting so it appears on the emulator's stdout.
	os.Stdout = &cortexm.Semihosting
	os.Stderr = &cortexm.Semihosting

	// Report main's return or a runtime abort as the emulator's exit status.
	cortexm.ExitHook = func(code int) { cortexm.Semihosting.Exit(code) }
}
