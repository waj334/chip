//go:build !cortexm0 || cortexm0plus

package cortexm

import (
	"unsafe"

	"pkg.si-go.dev/chip/arm/cortexm/reg/scb"
)

//sigo:extern __isr_vector
var __isr_vector byte

func initVTOR() {
	scb.Scb.Vtor.Store(uint32(uintptr(unsafe.Pointer(&__isr_vector))))
	DSB()
	ISB()
}
