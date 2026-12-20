//go:build riscv && rv32virt && rv32virt

package rv32virt

import "pkg.si-go.dev/chip/riscv/rv32"

const (
	// IrqUart0 NS16550A UART
	IrqUart0 rv32.Interrupt = 10
)
