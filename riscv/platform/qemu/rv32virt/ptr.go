//go:build rv32virt

package rv32virt

import "unsafe"

// ptr converts a fixed MMIO address to a pointer.
func ptr(addr uintptr) unsafe.Pointer {
	return unsafe.Pointer(addr)
}
