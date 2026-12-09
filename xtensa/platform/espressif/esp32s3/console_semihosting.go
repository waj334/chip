//go:build esp32s3 && semihosting

package esp32s3

import (
	"os"

	"pkg.si-go.dev/chip/xtensa/lx"
)

// initConsole, with the semihosting tag, routes standard output and the
// exit status through simcall semihosting: under Espressif's QEMU
// (-semihosting) they reach the host, which is how tests run headlessly.
// On a board, simcall needs a debugger attached.
func initConsole() {
	os.Stdout = &lx.Semihosting
	os.Stderr = &lx.Semihosting
	lx.ExitHook = lx.Semihosting.Exit
}
