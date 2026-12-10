//go:build esp32s3 && psram

package esp32s3

import (
	"unsafe"
	"volatile"
)

//sigo:extern __heap_start
var __heap_start byte

//sigo:extern __heap_end
var __heap_end byte

const (
	// The cache MMU's table: one entry per 64 KB page of the flash
	// windows, shared by the data bus (from 0x3C00_0000) and the
	// instruction bus (from 0x4200_0000).
	mmuTable     = 0x600C5000
	mmuPageShift = 16
	mmuDBusBase  = 0x3C000000
	// mmuPSRAM selects PSRAM rather than flash as an entry's target.
	mmuPSRAM = 1 << 15
)

// mapPSRAM maps the heap's pages of PSRAM, from its start, into the data
// bus. It runs in _preinit: it writes only registers.
func mapPSRAM() {
	start := uintptr(unsafe.Pointer(&__heap_start)) &^ (1<<mmuPageShift - 1)
	end := uintptr(unsafe.Pointer(&__heap_end))
	first := (start - mmuDBusBase) >> mmuPageShift
	for page := uintptr(0); start+page<<mmuPageShift < end; page++ {
		entry := (*uint32)(unsafe.Pointer(uintptr(mmuTable + 4*(first+page))))
		volatile.StoreUint32(entry, mmuPSRAM|uint32(page))
	}
}
