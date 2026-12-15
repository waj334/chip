//go:build esp32s2

package esp32s2

import (
	"unsafe"
	"volatile"
)

const (
	// PSRAMBase is the start of the DCache's external-RAM window on the data
	// bus (ESP32-S2 TRM, "External Memory").
	PSRAMBase uintptr = 0x3F50_0000
	psramEnd  uintptr = 0x3FF8_0000

	// MSPI controller bases and register offsets (ESP32-S2 spi_mem_reg.h).
	// The SVD derives SPI0 and SPI1 from GP-SPI, whose register map differs
	// past USER2, so the MSPI registers are addressed directly here.
	spi0MemBase uintptr = 0x3F40_3000
	spi1MemBase uintptr = 0x3F40_2000

	spiMemCtrlOff       uintptr = 0x008
	spiMemUserOff       uintptr = 0x018
	spiMemUser1Off      uintptr = 0x01C
	spiMemUser2Off      uintptr = 0x020
	spiMemMiscOff       uintptr = 0x034
	spiMemCacheSctrlOff uintptr = 0x040
	spiMemSramDrdCmdOff uintptr = 0x048
	spiMemSramDwrCmdOff uintptr = 0x04C
	spiMemSramClkOff    uintptr = 0x050

	spiMemFcmdQuad    uint32 = 1 << 8
	spiMemCs1Dis      uint32 = 1 << 1
	spiMemEquSysclk   uint32 = 1 << 31
	spiMemUsrSramDio  uint32 = 1 << 1
	spiMemUsrSramQio  uint32 = 1 << 2
	spiMemUsrRdDummy  uint32 = 1 << 4
	spiMemUsrRcmd     uint32 = 1 << 5
	spiMemRdummyShift uint32 = 6
	spiMemRdummyMask  uint32 = 0xFF << spiMemRdummyShift
	spiMemAddrShift   uint32 = 14
	spiMemAddrMask    uint32 = 0x3F << spiMemAddrShift
	spiMemUsrWcmd     uint32 = 1 << 20

	// AP Memory Quad SPI PSRAM commands.
	psramCmdResetEn      uint16 = 0x66
	psramCmdReset        uint16 = 0x99
	psramCmdDeviceID     uint16 = 0x9F
	psramCmdEnterQPI     uint16 = 0x35
	psramCmdExitQPI      uint16 = 0xF5
	psramCmdQuadWrite    uint32 = 0x38
	psramCmdFastReadQuad uint32 = 0xEB
	psramFastReadDummy   uint32 = 6

	psramCS1Mask        uint8  = 1 << 1
	psramWPDefaultGPIO  uint8  = 28
	romSpiQioMode       uint32 = 0
	romSpiSlowRdMode    uint32 = 5
	mmuAccessSPIRAM     uint32  = 1 << 16
	mmuPageKB           uint32  = 64
	mmuPageBytes        uintptr = 64 << 10
	extmemDcacheCtrl1   uintptr = 0x6180_0004
	dcacheBusMaskAll    uint32  = 0x7
)

// romSpiCmd matches the mask ROM's esp_rom_spiflash_common_cmd_t layout.
type romSpiCmd struct {
	cmd          uint16
	cmdBitLen    uint16
	addr         *uint32
	addrBitLen   uint32
	txData       *uint32
	txDataBitLen uint32
	rxData       *uint32
	rxDataBitLen uint32
	dummyBitLen  uint32
}

//sigo:extern __heap_start
var __heap_start byte

//sigo:extern __internal_heap_start
var __internal_heap_start byte

//sigo:extern __internal_heap_end
var __internal_heap_end byte

//sigo:extern ets_efuse_get_spiconfig
func romEfuseGetSpiConfig() uint32

//sigo:extern SelectSpiQIO
func romSelectSpiQIO(wpGPIO uint8, spiConfig uint32)

//sigo:extern esp_rom_spi_set_op_mode
func romSpiSetOpMode(spiNum, mode uint32)

//sigo:extern esp_rom_spi_cmd_config
func romSpiCmdConfig(spiNum uint32, cmd *romSpiCmd)

//sigo:extern esp_rom_spi_cmd_start
func romSpiCmdStart(spiNum uint32, rxBuf *byte, rxLen uint16, csEnMask uint8, isWriteErase bool)

//sigo:extern cache_dbus_mmu_set
func romCacheDBusMMUSet(extRAM, vaddr, paddr, psize, num, fixed uint32) int32

//sigo:extern Cache_Invalidate_DCache_All
func romCacheInvalidateDCacheAll()

var (
	psramSize    uintptr
	psramCmdBuf  romSpiCmd
	psramCmdAddr uint32
	psramDevID   uint32
)

// PSRAMSize returns the detected and mapped PSRAM capacity in bytes, or 0 on
// parts without PSRAM (such as ESP32-S2FH4).
func PSRAMSize() uintptr {
	return psramSize
}

// PSRAM returns the mapped PSRAM window, or nil when no PSRAM was detected.
// Do not write directly to this slice when the Go heap itself is placed in
// PSRAM (-tags psram).
func PSRAM() []byte {
	if psramSize == 0 {
		return nil
	}
	return unsafe.Slice((*byte)(unsafe.Pointer(PSRAMBase)), int(psramSize))
}

// InternalHeapBounds returns the bounds of the dedicated internal-DRAM arena
// reserved when the Go heap is placed in PSRAM; start == end when the main
// heap is already in internal DRAM.
func InternalHeapBounds() (start, end uintptr) {
	return uintptr(unsafe.Pointer(&__internal_heap_start)), uintptr(unsafe.Pointer(&__internal_heap_end))
}

//sigo:section .iram1
func psramExecCmd(qpi bool, cmd uint16, addrBitLen uint32, rxBitLen uint32) {
	ctrl := (*uint32)(unsafe.Pointer(spi1MemBase + spiMemCtrlOff))
	user := (*uint32)(unsafe.Pointer(spi1MemBase + spiMemUserOff))
	user1 := (*uint32)(unsafe.Pointer(spi1MemBase + spiMemUser1Off))
	user2 := (*uint32)(unsafe.Pointer(spi1MemBase + spiMemUser2Off))

	savedCtrl := volatile.LoadUint32(ctrl)
	savedUser := volatile.LoadUint32(user)
	savedUser1 := volatile.LoadUint32(user1)
	savedUser2 := volatile.LoadUint32(user2)

	if qpi {
		romSpiSetOpMode(1, romSpiQioMode)
		volatile.StoreUint32(ctrl, volatile.LoadUint32(ctrl)|spiMemFcmdQuad)
	} else {
		romSpiSetOpMode(1, romSpiSlowRdMode)
	}

	psramCmdAddr = 0
	var rxPtr *uint32
	var rxBytePtr *byte
	if rxBitLen != 0 {
		psramDevID = 0
		rxPtr = &psramDevID
		rxBytePtr = (*byte)(unsafe.Pointer(&psramDevID))
	}
	psramCmdBuf = romSpiCmd{
		cmd:          cmd,
		cmdBitLen:    8,
		addr:         &psramCmdAddr,
		addrBitLen:   addrBitLen,
		rxData:       rxPtr,
		rxDataBitLen: rxBitLen,
	}
	romSpiCmdConfig(1, &psramCmdBuf)
	romSpiCmdStart(1, rxBytePtr, uint16(rxBitLen/8), psramCS1Mask, false)

	volatile.StoreUint32(user, savedUser)
	volatile.StoreUint32(user1, savedUser1)
	volatile.StoreUint32(user2, savedUser2)
	volatile.StoreUint32(ctrl, savedCtrl)
}

// initPSRAM probes for Quad SPI PSRAM on SPI1 CS1, switches it to 80 MHz QPI
// mode, and maps it at PSRAMBase through the data cache MMU. It runs in
// _postinit (after .bss is zeroed and before initgc touches the Go heap).
//
//sigo:section .iram1
func initPSRAM() {
	spiCfg := romEfuseGetSpiConfig()
	if spiCfg == 0 {
		romSelectSpiQIO(psramWPDefaultGPIO, spiCfg)

		// Leave QPI mode in case a warm reset left the PSRAM chip in QPI,
		// then read its 24-bit JEDEC/AP-Memory device ID over 1-bit SPI.
		psramExecCmd(true, psramCmdExitQPI, 0, 0)
		psramExecCmd(false, psramCmdDeviceID, 24, 24)
		rawID := psramDevID & 0xFF_FFFF
		if rawID != 0 && rawID != 0xFF_FFFF {
			sizeID := (rawID >> 21) & 0x7
			size := uintptr(2 << 20)
			switch sizeID {
			case 1:
				size = 4 << 20
			case 2:
				size = 8 << 20
			}

			psramExecCmd(false, psramCmdResetEn, 0, 0)
			psramExecCmd(false, psramCmdReset, 0, 0)
			psramExecCmd(false, psramCmdEnterQPI, 0, 0)

			// Configure SPI0's cache read/write phases for 24-bit QPI PSRAM
			// at 80 MHz (divider 1).
			sctrl := (*uint32)(unsafe.Pointer(spi0MemBase + spiMemCacheSctrlOff))
			v := volatile.LoadUint32(sctrl)
			v &^= spiMemUsrSramDio | spiMemAddrMask | spiMemRdummyMask
			v |= spiMemUsrSramQio | spiMemUsrRcmd | spiMemUsrWcmd | spiMemUsrRdDummy |
				(23 << spiMemAddrShift) | ((psramFastReadDummy - 1) << spiMemRdummyShift)
			volatile.StoreUint32(sctrl, v)

			volatile.StoreUint32((*uint32)(unsafe.Pointer(spi0MemBase+spiMemSramDwrCmdOff)), (7<<28)|psramCmdQuadWrite)
			volatile.StoreUint32((*uint32)(unsafe.Pointer(spi0MemBase+spiMemSramDrdCmdOff)), (7<<28)|psramCmdFastReadQuad)

			misc := (*uint32)(unsafe.Pointer(spi0MemBase + spiMemMiscOff))
			volatile.StoreUint32(misc, volatile.LoadUint32(misc)&^spiMemCs1Dis)

			volatile.StoreUint32((*uint32)(unsafe.Pointer(spi0MemBase+spiMemSramClkOff)), spiMemEquSysclk)

			pages := uint32(size / mmuPageBytes)
			if romCacheDBusMMUSet(mmuAccessSPIRAM, uint32(PSRAMBase), 0, mmuPageKB, pages, 0) == 0 {
				dc1 := (*uint32)(unsafe.Pointer(extmemDcacheCtrl1))
				volatile.StoreUint32(dc1, volatile.LoadUint32(dc1)&^dcacheBusMaskAll)
				romCacheInvalidateDCacheAll()
				psramSize = size
			}
		}
	}

	// If the binary linked its heap in PSRAM (-tags psram) on a board without
	// PSRAM, stop here rather than faulting inside GC bitmap initialization.
	heapStart := uintptr(unsafe.Pointer(&__heap_start))
	if heapStart >= PSRAMBase && heapStart < psramEnd && psramSize == 0 {
		for {
		}
	}
}
