//go:build esp32s3 || esp32s3qemu

package esp32s3

import (
	_ "pkg.si-go.dev/chip/xtensa/lx"
	_ "pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s3/def"
)
