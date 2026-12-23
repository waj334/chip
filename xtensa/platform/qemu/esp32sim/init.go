//go:build esp32sim

package esp32sim

import (
	_ "pkg.si-go.dev/chip/xtensa/lx"
	_ "pkg.si-go.dev/chip/xtensa/platform/qemu/esp32sim/def"
)
