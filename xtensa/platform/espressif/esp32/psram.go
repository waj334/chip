//go:build esp32 && psram

package esp32

import "volatile"

const (
	dportProCacheCtrl1PSRAM = dportBase + 0x44
	dportAppCacheCtrl1PSRAM = dportBase + 0x5C
	cacheMaskDRAM1          = 1 << 3
	extSRAMMMUTablePro      = 0x3FF1_1000
	extSRAMMMUTableApp      = 0x3FF1_3000
	extSRAMMMUPages         = 128 // 128 x 32 KB = 4 MB
)

// mapPSRAM maps the 4 MB external PSRAM window (0x3F80_0000) into both
// cores' caches for ESP32QEMU (-machine esp32 -m 4M). Runs in _preinit.
func mapPSRAM() {
	for i := uintptr(0); i < extSRAMMMUPages; i++ {
		volatile.StoreUint32(reg32(extSRAMMMUTablePro+i*4), uint32(i))
		volatile.StoreUint32(reg32(extSRAMMMUTableApp+i*4), uint32(i))
	}
	p := reg32(dportProCacheCtrl1PSRAM)
	volatile.StoreUint32(p, volatile.LoadUint32(p)&^cacheMaskDRAM1)
	a := reg32(dportAppCacheCtrl1PSRAM)
	volatile.StoreUint32(a, volatile.LoadUint32(a)&^cacheMaskDRAM1)
}
