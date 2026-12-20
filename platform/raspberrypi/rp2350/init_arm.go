//go:build arm && !riscv && !xtensa && (rp2350 || rp2350_riscv)

package rp2350

import (
	_ "pkg.si-go.dev/chip/arm/cortexm"
	_ "pkg.si-go.dev/chip/platform/raspberrypi/rp2350/def"
)
