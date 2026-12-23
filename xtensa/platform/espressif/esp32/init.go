//go:build esp32 || esp32qemu

package esp32

import (
	_ "pkg.si-go.dev/chip/xtensa/lx"
	_ "pkg.si-go.dev/chip/xtensa/platform/espressif/esp32/def"
)
