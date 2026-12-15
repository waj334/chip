package sdmmc

import "unsafe"

// Memory regions accessible by both SDMMC1 and SDMMC2 IDMA per RM0399 §2.1.7
// "Bus master peripherals".
//
//   - SDMMC1: 32-bit AXI bus matrix master in D1 domain. Reaches AXI SRAM,
//     Flash, FMC, and QUADSPI only. It has no path to the D2 or D3 SRAMs:
//     an IDMA transfer there fails with STA.IDMATE (seen on the STM32H747
//     with a Cortex-M4 buffer in SRAM1).
//   - SDMMC2: 32-bit AHB bus matrix master in D2 domain. Reaches D2 SRAMs
//     directly. Reaches AXI SRAM, Flash, FMC via D2-to-D1 bridge and D3
//     SRAMs via D2-to-D3 bridge.
//
// Neither can reach ITCM or DTCM, which are private to the Cortex-M7 core
// and have no bus matrix path.
//
// Note: D3 SRAM (SRAM4, BKPSRAM) is power-gated independently. Accessing
// it from a non-D3 master while D3 is in low-power state will fault.
// Callers using D3 buffers must keep the D3 domain awake during transfers.

const (
	// Flash (AXI-mapped) — read-only for IDMA, used for firmware blobs in .rodata
	flashAXIBase = uintptr(0x08000000)
	flashAXISize = uintptr(2 * 1024 * 1024)

	// AXI SRAM — D1 domain, primary DMA target for SDMMC1
	axiSRAMBase = uintptr(0x24000000)
	axiSRAMSize = uintptr(512 * 1024)

	// SRAM1 — D2 domain
	sram1Base = uintptr(0x30000000)
	sram1Size = uintptr(128 * 1024)

	// SRAM2 — D2 domain
	sram2Base = uintptr(0x30020000)
	sram2Size = uintptr(128 * 1024)

	// SRAM3 — D2 domain
	sram3Base = uintptr(0x30040000)
	sram3Size = uintptr(32 * 1024)

	// SRAM4 — D3 domain (reachable via inter-domain bridge; requires D3 awake)
	sram4Base = uintptr(0x38000000)
	sram4Size = uintptr(64 * 1024)

	// Backup SRAM — D3 domain (reachable via inter-domain bridge; requires D3 awake)
	bkpSRAMBase = uintptr(0x38800000)
	bkpSRAMSize = uintptr(4 * 1024)

	// FMC banks — external memories via FMC controller in D1 domain
	fmcNORBase    = uintptr(0x60000000)
	fmcNORSize    = uintptr(256 * 1024 * 1024)
	fmcNANDBase   = uintptr(0x80000000)
	fmcNANDSize   = uintptr(256 * 1024 * 1024)
	fmcSDRAM1Base = uintptr(0xC0000000)
	fmcSDRAM1Size = uintptr(256 * 1024 * 1024)
	fmcSDRAM2Base = uintptr(0xD0000000)
	fmcSDRAM2Size = uintptr(256 * 1024 * 1024)

	// Quad-SPI memory-mapped region — read-only for IDMA, often used for
	// firmware blob storage. Accessible from both SDMMC peripherals via
	// the QSPI controller in D1.
	qspiBase = uintptr(0x90000000)
	qspiSize = uintptr(256 * 1024 * 1024)
)

type memRegion struct {
	base uintptr
	size uintptr
}

var idmaRegions = [...]memRegion{
	{flashAXIBase, flashAXISize},
	{axiSRAMBase, axiSRAMSize},
	{sram1Base, sram1Size},
	{sram2Base, sram2Size},
	{sram3Base, sram3Size},
	{sram4Base, sram4Size},
	{bkpSRAMBase, bkpSRAMSize},
	{fmcNORBase, fmcNORSize},
	{fmcNANDBase, fmcNANDSize},
	{fmcSDRAM1Base, fmcSDRAM1Size},
	{fmcSDRAM2Base, fmcSDRAM2Size},
	{qspiBase, qspiSize},
}

// Memory regions reachable by SDMMC1 IDMA per RM0399 §2.1.7.
//
// SDMMC1 is a D1-domain master on the AXI bus matrix and reaches only the
// D1 memories and the AXI-mapped external memories. Buffers in SRAM1-4 or
// backup SRAM (including the Cortex-M4's RAM) are rejected.
var sdmmc1Regions = [...]memRegion{
	{flashAXIBase, flashAXISize},
	{axiSRAMBase, axiSRAMSize},
	{fmcNORBase, fmcNORSize},
	{fmcNANDBase, fmcNANDSize},
	{fmcSDRAM1Base, fmcSDRAM1Size},
	{fmcSDRAM2Base, fmcSDRAM2Size},
	{qspiBase, qspiSize},
}

// Memory regions reachable by SDMMC2 IDMA per RM0399 §2.1.7.
//
// SDMMC2 is a D2-domain master on the AHB bus matrix. It reaches D2 memories
// natively, D1 memories via the D2-to-D1 AHB bridge, and D3 memories via
// the D2-to-D3 AHB bridge.
//
// As with SDMMC1, D3 entries require the D3 domain to be powered.
var sdmmc2Regions = [...]memRegion{
	{flashAXIBase, flashAXISize},
	{axiSRAMBase, axiSRAMSize},
	{sram1Base, sram1Size},
	{sram2Base, sram2Size},
	{sram3Base, sram3Size},
	{sram4Base, sram4Size},
	{bkpSRAMBase, bkpSRAMSize},
	{fmcNORBase, fmcNORSize},
	{fmcNANDBase, fmcNANDSize},
	{fmcSDRAM1Base, fmcSDRAM1Size},
	{fmcSDRAM2Base, fmcSDRAM2Size},
	{qspiBase, qspiSize},
}

func regionsFor(instance SDMMC) []memRegion {
	switch instance {
	case SDMMC1:
		return sdmmc1Regions[:]
	case SDMMC2:
		return sdmmc2Regions[:]
	default:
		return nil
	}
}

// The Cortex-M4 sees D2 SRAM1-3 (0x30000000, 288 KiB) through a private
// alias at 0x10000000 (RM0399 §2.3.2), which is where a CM4 image places its
// RAM. Bus masters such as the SDMMC IDMA do not see that alias: they reach
// the same memory only at 0x30000000. The Cortex-M4 has no data cache, so the
// two addresses are coherent.
const (
	d2SRAMAliasBase = uintptr(0x10000000)
	d2SRAMAliasSize = sram1Size + sram2Size + sram3Size
)

// idmaAddress returns the bus-matrix address IDMA must use for p, translating
// the Cortex-M4 D2 SRAM alias.
func idmaAddress(p uintptr) uintptr {
	if p >= d2SRAMAliasBase && p-d2SRAMAliasBase < d2SRAMAliasSize {
		return p - d2SRAMAliasBase + sram1Base
	}
	return p
}

func isIDMAAccessible(p uintptr, n int, instance SDMMC) bool {
	if n <= 0 {
		return false
	}
	p = idmaAddress(p)
	end := p + uintptr(n)
	if end < p {
		return false // overflow
	}
	for _, r := range regionsFor(instance) {
		if p >= r.base && end <= r.base+r.size {
			return true
		}
	}
	return false
}

func IsSDMMCDMABuffer(data []byte, instance SDMMC) bool {
	if len(data) == 0 {
		return false
	}
	p := uintptr(unsafe.Pointer(unsafe.SliceData(data)))
	return isIDMAAccessible(p, len(data), instance)
}
