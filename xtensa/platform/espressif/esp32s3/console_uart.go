//go:build esp32s3 && !semihosting

package esp32s3

import (
	"os"

	"pkg.si-go.dev/chip/xtensa/lx"
)

// initConsole routes standard output (fmt, print/println, panic messages)
// to UART0. When main returns or the runtime aborts, the core parks after
// the output drains.
func initConsole() {
	os.Stdout = &Console
	os.Stderr = &Console
	lx.ExitHook = func(code int) {
		Console.flush()
		for {
			lx.DisableInterrupts()
			lx.WaitForInterrupt()
		}
	}
}
