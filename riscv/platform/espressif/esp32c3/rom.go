//go:build esp32c3

package esp32c3

import (
	"errors"
	"unsafe"

	"pkg.si-go.dev/chip/riscv/rv32"
)

// Mask ROM entry points (linked via PROVIDE in esp32c3.ld).

//sigo:extern ets_delay_us
func romDelayUs(us uint32)

//sigo:extern uart_tx_one_char
func romUartTxOneChar(c uint8) int32

//sigo:extern uart_tx_flush
func romUartTxFlush(uart uint8)

//sigo:extern esp_rom_spiflash_unlock
func romSpiFlashUnlock() int32

//sigo:extern esp_rom_spiflash_erase_sector
func romSpiFlashEraseSector(sector uint32) int32

//sigo:extern esp_rom_spiflash_erase_block
func romSpiFlashEraseBlock(block uint32) int32

//sigo:extern esp_rom_spiflash_write
func romSpiFlashWrite(destAddr uint32, src *uint32, length int32) int32

//sigo:extern esp_rom_spiflash_read
func romSpiFlashRead(srcAddr uint32, dest *uint32, length int32) int32

//sigo:extern Cache_Suspend_ICache
func romCacheSuspendICache() uint32

//sigo:extern Cache_Resume_ICache
func romCacheResumeICache(autoload uint32)

//sigo:extern Cache_Invalidate_ICache_All
func romCacheInvalidateAll()

// Early ROM console helpers. Safe before .bss/.data or HAL initialization.

// ROMWriteByte sends one byte through the ROM UART0 routine.
//
//sigo:section .iram1
func ROMWriteByte(c byte) {
	romUartTxOneChar(c)
}

// ROMWriteString writes s through the ROM UART0 routine, converting '\n' to
// "\r\n". Callers running with flash cache disabled must pass a string backed
// by SRAM.
func ROMWriteString(s string) {
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			romUartTxOneChar('\r')
		}
		romUartTxOneChar(s[i])
	}
}

// ROMFlush waits for the ROM UART0 TX FIFO to drain.
//
//sigo:section .iram1
func ROMFlush() {
	romUartTxFlush(0)
}

// ROMDelayMicros busy-waits us microseconds using the ROM cycle counter
// calibrated by SetCPUFrequency.
//
//sigo:section .iram1
func ROMDelayMicros(us uint32) {
	romDelayUs(us)
}

// External SPI flash geometry and errors.
const (
	FlashSectorSize = 4096
	FlashBlockSize  = 65536
)

var (
	ErrFlashAlign   = errors.New("esp32c3: unaligned flash address or length")
	ErrFlashOp      = errors.New("esp32c3: flash operation failed")
	ErrFlashTimeout = errors.New("esp32c3: flash operation timed out")
)

var flashUnlocked bool

func flashResult(rc int32) error {
	switch rc {
	case 0:
		return nil
	case 2:
		return ErrFlashTimeout
	default:
		return ErrFlashOp
	}
}

// Low-level flash wrappers live in IRAM because they suspend the instruction/
// data flash cache while SPI1 talks to the flash chip.

//sigo:section .iram1
//sigo:nowritebarrier
func iramFlashRead(addr uint32, dst *uint32, n int32) int32 {
	state := rv32.DisableInterrupts()
	auto := romCacheSuspendICache()
	rc := romSpiFlashRead(addr, dst, n)
	romCacheResumeICache(auto)
	rv32.EnableInterrupts(state)
	return rc
}

//sigo:section .iram1
//sigo:nowritebarrier
func iramFlashEraseSector(sector uint32, unlock bool) int32 {
	state := rv32.DisableInterrupts()
	auto := romCacheSuspendICache()
	if unlock {
		romSpiFlashUnlock()
	}
	rc := romSpiFlashEraseSector(sector)
	romCacheInvalidateAll()
	romCacheResumeICache(auto)
	rv32.EnableInterrupts(state)
	return rc
}

//sigo:section .iram1
//sigo:nowritebarrier
func iramFlashWrite(addr uint32, src *uint32, n int32, unlock bool) int32 {
	state := rv32.DisableInterrupts()
	auto := romCacheSuspendICache()
	if unlock {
		romSpiFlashUnlock()
	}
	rc := romSpiFlashWrite(addr, src, n)
	romCacheInvalidateAll()
	romCacheResumeICache(auto)
	rv32.EnableInterrupts(state)
	return rc
}

// FlashRead reads len(dst) bytes from external flash at byte offset addr.
// Neither addr nor dst needs to be word-aligned.
func FlashRead(addr uint32, dst []byte) error {
	if len(dst) == 0 {
		return nil
	}
	var buf [64]uint32 // 256 bytes in DRAM (stack)
	bufBytes := unsafe.Slice((*byte)(unsafe.Pointer(&buf[0])), len(buf)*4)
	pos := 0
	for pos < len(dst) {
		cur := addr + uint32(pos)
		lead := int(cur & 3)
		aligned := cur &^ 3
		want := len(dst) - pos
		if lead+want > len(bufBytes) {
			want = len(bufBytes) - lead
		}
		readLen := (lead + want + 3) &^ 3
		if rc := iramFlashRead(aligned, &buf[0], int32(readLen)); rc != 0 {
			return flashResult(rc)
		}
		copy(dst[pos:pos+want], bufBytes[lead:lead+want])
		pos += want
	}
	return nil
}

// FlashEraseSector erases one 4 KB sector (sector = byte_offset / 4096).
func FlashEraseSector(sector uint32) error {
	unlock := !flashUnlocked
	rc := iramFlashEraseSector(sector, unlock)
	if rc == 0 {
		flashUnlocked = true
	}
	return flashResult(rc)
}

// FlashWrite writes src to external flash starting at addr. Both addr and
// len(src) must be multiples of 4 bytes, and the target region must already be
// erased. src may reside in flash (DROM) or SRAM.
func FlashWrite(addr uint32, src []byte) error {
	if len(src) == 0 {
		return nil
	}
	if addr&3 != 0 || len(src)&3 != 0 {
		return ErrFlashAlign
	}
	var buf [64]uint32 // stage in DRAM before suspending cache
	bufBytes := unsafe.Slice((*byte)(unsafe.Pointer(&buf[0])), len(buf)*4)
	for off := 0; off < len(src); off += len(bufBytes) {
		m := len(src) - off
		if m > len(bufBytes) {
			m = len(bufBytes)
		}
		copy(bufBytes[:m], src[off:off+m])
		unlock := !flashUnlocked
		rc := iramFlashWrite(addr+uint32(off), &buf[0], int32(m), unlock)
		if rc != 0 {
			return flashResult(rc)
		}
		flashUnlocked = true
	}
	return nil
}
