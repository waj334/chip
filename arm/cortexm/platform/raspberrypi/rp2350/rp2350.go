//go:build rp2350

package rp2350

import (
	"unsafe"
	"volatile"

	"pkg.si-go.dev/chip/arm/cortexm"
)

const (
	RegAliasXOR uintptr = 0x1000
	RegAliasSET uintptr = 0x2000
	RegAliasCLR uintptr = 0x3000

	ClocksBase uintptr = 0x40010000
	ResetsBase uintptr = 0x40020000
	XOSCBase   uintptr = 0x40048000
	PLLSysBase uintptr = 0x40050000
	SIOBase    uintptr = 0xD0000000

	ResetBitPLLSys uint32 = 1 << 14
)

func regPtr(base, off uintptr) *uint32 {
	return (*uint32)(unsafe.Pointer(base + off))
}

//sigo:export _postinit
func postinit() {
	// Start 12 MHz XOSC and configure PLL_SYS = 150 MHz (12 MHz * 125 / 5 / 2).
	volatile.StoreUint32(regPtr(XOSCBase, 0x0C), 47)
	volatile.StoreUint32(regPtr(XOSCBase, 0x00), 0x00FABAA0)
	for (volatile.LoadUint32(regPtr(XOSCBase, 0x04)) & (1 << 31)) == 0 {
	}

	volatile.StoreUint32(regPtr(ClocksBase+RegAliasCLR, 0x3C), 0x3)
	for (volatile.LoadUint32(regPtr(ClocksBase, 0x44)) & 0x1) == 0 {
	}

	volatile.StoreUint32(regPtr(ClocksBase, 0x30), 0x2)
	for (volatile.LoadUint32(regPtr(ClocksBase, 0x38)) & (1 << 2)) == 0 {
	}

	volatile.StoreUint32(regPtr(ResetsBase+RegAliasSET, 0x00), ResetBitPLLSys)
	cortexm.DSB()
	volatile.StoreUint32(regPtr(ResetsBase+RegAliasCLR, 0x00), ResetBitPLLSys)
	for (volatile.LoadUint32(regPtr(ResetsBase, 0x08)) & ResetBitPLLSys) == 0 {
	}

	volatile.StoreUint32(regPtr(PLLSysBase, 0x00), 1)
	volatile.StoreUint32(regPtr(PLLSysBase, 0x08), 125)
	volatile.StoreUint32(regPtr(PLLSysBase+RegAliasCLR, 0x04), (1<<0)|(1<<5))
	for (volatile.LoadUint32(regPtr(PLLSysBase, 0x00)) & (1 << 31)) == 0 {
	}
	volatile.StoreUint32(regPtr(PLLSysBase, 0x0C), (5<<16)|(2<<12))
	volatile.StoreUint32(regPtr(PLLSysBase+RegAliasCLR, 0x04), 1<<3)

	volatile.StoreUint32(regPtr(ClocksBase, 0x40), 1<<16)
	volatile.StoreUint32(regPtr(ClocksBase, 0x3C), 0x1)
	for (volatile.LoadUint32(regPtr(ClocksBase, 0x44)) & (1 << 1)) == 0 {
	}

	cortexm.SysTickFrequency = 150_000_000
}

// HardwareCoreID returns 0 on Core 0 and 1 on Core 1 via SIO.CPUID.
func HardwareCoreID() uint32 {
	return volatile.LoadUint32(regPtr(SIOBase, 0x000))
}
