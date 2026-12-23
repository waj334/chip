//go:build esp32 && semihosting

package esp32

import (
	"os"
	"sync"

	"pkg.si-go.dev/chip/xtensa/lx"
)

// qemuSemihost stages writes through an internal-DRAM buffer before issuing
// the Xtensa SYS_write simcall. In Espressif's QEMU (-machine esp32), DROM0
// (0x3F40_0000) and external PSRAM (0x3F80_0000) are mapped into per-core
// cpu_specific_mem rather than global system_memory, whereas xtensa_simcall
// reads guest buffers from system_memory (where internal DRAM 0x3FFB_0000..
// 0x3FFF_FFFF resides).
type qemuSemihost struct {
	mu  sync.Mutex
	buf [128]byte
}

var semihostConsole qemuSemihost

func (s *qemuSemihost) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	n := min(len(p), len(s.buf))
	got, err := lx.Semihosting.Read(s.buf[:n])
	if got > 0 {
		copy(p[:got], s.buf[:got])
	}
	return got, err
}

func (s *qemuSemihost) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	total := len(p)
	for len(p) > 0 {
		n := copy(s.buf[:], p)
		if _, err := lx.Semihosting.Write(s.buf[:n]); err != nil {
			return total - len(p), err
		}
		p = p[n:]
	}
	return total, nil
}

func (s *qemuSemihost) WriteString(str string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	total := len(str)
	for len(str) > 0 {
		n := copy(s.buf[:], str)
		if _, err := lx.Semihosting.Write(s.buf[:n]); err != nil {
			return total - len(str), err
		}
		str = str[n:]
	}
	return total, nil
}

// initConsole, with the semihosting tag, routes standard output and the
// exit status through simcall semihosting under Espressif's QEMU.
func initConsole() {
	os.Stdout = &semihostConsole
	os.Stderr = &semihostConsole
	lx.ExitHook = lx.Semihosting.Exit
}
