//go:build riscv && (rp2350 || rp2350_riscv)

package rp2350

import (
	_ "pkg.si-go.dev/chip/platform/raspberrypi/rp2350/def"
	_ "pkg.si-go.dev/chip/riscv/rv32"
)
