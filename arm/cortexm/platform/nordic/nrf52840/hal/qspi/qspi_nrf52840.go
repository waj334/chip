//go:build nrf52840

// Package qspi drives the nRF52840 Quad-SPI NOR flash controller (QSPI),
// supporting custom SPI commands (JEDEC ID, status/power-down), EasyDMA
// read/write/erase, and memory-mapped XIP access at 0x12000000.
package qspi

import (
	"sync"
	"unsafe"

	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/reg/qspi"
	corehal "pkg.si-go.dev/chip/core/hal"
)

const (
	// XIPBase is the CPU memory-mapped execute-in-place window for external QSPI flash.
	XIPBase uintptr = 0x1200_0000

	EraseLen4KB   uint32 = 0
	EraseLen64KB  uint32 = 1
	EraseLenAll   uint32 = 2
	SectorSize4KB        = 4096
)

// ReadMode selects single, dual, or quad read opcodes in IFCONFIG0.READOC.
type ReadMode uint8

const (
	ReadFastSingle ReadMode = 0 // 0x0B FASTREAD
	ReadDualOut    ReadMode = 1 // 0x3B READ2O
	ReadDualIO     ReadMode = 2 // 0xBB READ2IO
	ReadQuadOut    ReadMode = 3 // 0x6B READ4O
	ReadQuadIO     ReadMode = 4 // 0xEB READ4IO
)

// WriteMode selects single, dual, or quad page-program opcodes in IFCONFIG0.WRITEOC.
type WriteMode uint8

const (
	WriteSingle  WriteMode = 0 // 0x02 PP
	WriteDualOut WriteMode = 1 // 0xA2 PP2O
	WriteQuadOut WriteMode = 2 // 0x32 PP4O
	WriteQuadIO  WriteMode = 3 // 0x38 PP4IO
)

// Config configures the external QSPI NOR flash pins, clock, and transfer width.
type Config struct {
	SCK pin.Pin
	CSN pin.Pin
	IO0 pin.Pin
	IO1 pin.Pin
	IO2 pin.Pin
	IO3 pin.Pin

	FrequencyHz uint32    // 2 MHz..32 MHz (defaults to 16 MHz)
	ReadMode    ReadMode  // defaults to ReadFastSingle (works without QE bit)
	WriteMode   WriteMode // defaults to WriteSingle
	Addr32Bit   bool      // true for >16 MB 32-bit addressing
	Mode3       bool      // CPOL=1, CPHA=1 when true; Mode 0 default
}

// QSpi is the nRF52840 QSPI external flash controller.
type QSpi struct {
	mutex   sync.Mutex
	enabled bool
	// Word-aligned 256-byte SRAM bounce buffer for unaligned or Flash-sourced transfers.
	alignBuf [64]uint32
}

var (
	qspiInstance QSpi

	// QSPI is the QSPI external flash controller instance.
	QSPI = &qspiInstance
)

func sckFreqDiv(hz uint32) uint32 {
	if hz == 0 {
		hz = 16_000_000
	}
	if hz >= 32_000_000 {
		return 0 // 32 MHz / (0 + 1) = 32 MHz
	}
	div := (32_000_000 + hz - 1) / hz
	if div == 0 {
		return 0
	}
	if div > 16 {
		div = 16
	}
	return div - 1
}

func waitReady(timeoutUs uint32) error {
	hw := qspi.Qspi
	start := nrf52840.Micros()
	for hw.Eventsready.Load() == 0 {
		if nrf52840.Micros()-start > timeoutUs {
			return corehal.ErrTimeout
		}
	}
	hw.Eventsready.Store(0)
	return nil
}

func (c *QSpi) Configure(cfg Config) error {
	if !cfg.SCK.Valid() || !cfg.CSN.Valid() || !cfg.IO0.Valid() || !cfg.IO1.Valid() {
		return corehal.ErrInvalidPinout
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()

	hw := qspi.Qspi
	if c.enabled {
		hw.Tasksdeactivate.Store(1)
		hw.Enable.Store(0)
		c.enabled = false
	}
	hw.Intenclr.Store(0xFFFFFFFF)

	// High-drive (H0H1) pads are required by nRF52840 PS §6.19.6 for QSPI signals.
	for _, p := range []pin.Pin{cfg.SCK, cfg.CSN, cfg.IO0, cfg.IO1, cfg.IO2, cfg.IO3} {
		if p.Valid() {
			p.SetSpeedMode(pin.SpeedHigh)
		}
	}
	cfg.CSN.High()
	cfg.CSN.SetMode(pin.Output)

	hw.Psel.Sck.Store(cfg.SCK.PSEL())
	hw.Psel.Csn.Store(cfg.CSN.PSEL())
	hw.Psel.Io0.Store(cfg.IO0.PSEL())
	hw.Psel.Io1.Store(cfg.IO1.PSEL())
	hw.Psel.Io2.Store(cfg.IO2.PSEL())
	hw.Psel.Io3.Store(cfg.IO3.PSEL())

	var ifcfg0 uint32
	ifcfg0 |= uint32(cfg.ReadMode) & 0x7
	ifcfg0 |= (uint32(cfg.WriteMode) & 0x7) << 3
	if cfg.Addr32Bit {
		ifcfg0 |= 1 << 6
	}
	hw.Ifconfig0.Store(ifcfg0)

	// IFCONFIG1: SCKDELAY=8 (bits 7:0), SPIMODE (bit 25), SCKFREQ (bits 31:28).
	ifcfg1 := uint32(8) | (sckFreqDiv(cfg.FrequencyHz) << 28)
	if cfg.Mode3 {
		ifcfg1 |= 1 << 25
	}
	hw.Ifconfig1.Store(ifcfg1)
	hw.Xipoffset.Store(0)

	hw.Enable.Store(1)
	hw.Eventsready.Store(0)
	hw.Tasksactivate.Store(1)
	if err := waitReady(50_000); err != nil {
		hw.Enable.Store(0)
		return err
	}
	c.enabled = true
	return nil
}

func (c *QSpi) Close() {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if !c.enabled {
		return
	}
	qspi.Qspi.Tasksdeactivate.Store(1)
	qspi.Qspi.Enable.Store(0)
	c.enabled = false
}

// CustomInstruction executes a 1-byte SPI flash opcode with up to 8 payload
// bytes (tx written to CINSTRDAT0/1, rx read back from CINSTRDAT0/1).
func (c *QSpi) CustomInstruction(opcode byte, tx, rx []byte) error {
	if !c.enabled {
		return corehal.ErrInvalidConfig
	}
	n := len(tx)
	if len(rx) > n {
		n = len(rx)
	}
	if n > 8 {
		return corehal.ErrInvalidParameter
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()

	var d0, d1 uint32
	for i := 0; i < len(tx); i++ {
		if i < 4 {
			d0 |= uint32(tx[i]) << uint(i*8)
		} else {
			d1 |= uint32(tx[i]) << uint((i-4)*8)
		}
	}

	hw := qspi.Qspi
	hw.Cinstrdat0.Store(d0)
	hw.Cinstrdat1.Store(d1)
	hw.Eventsready.Store(0)

	// CINSTRCONF: OPCODE (bits 7:0), LENGTH = n+1 (bits 11:8), LIO2=1 (bit 12), LIO3=1 (bit 13).
	conf := uint32(opcode) | (uint32(n+1) << 8) | (1 << 12) | (1 << 13)
	hw.Cinstrconf.Store(conf)
	if err := waitReady(50_000); err != nil {
		return err
	}

	if len(rx) > 0 {
		r0 := hw.Cinstrdat0.Load()
		r1 := hw.Cinstrdat1.Load()
		for i := 0; i < len(rx); i++ {
			if i < 4 {
				rx[i] = byte(r0 >> uint(i*8))
			} else {
				rx[i] = byte(r1 >> uint((i-4)*8))
			}
		}
	}
	return nil
}

// ReadJEDECID sends opcode 0x9F (RDID) and returns the 3-byte manufacturer,
// memory-type, and capacity identifier (e.g. [0x85, 0x60, 0x15] for P25Q16H).
func (c *QSpi) ReadJEDECID() ([3]byte, error) {
	var id [3]byte
	// Wake from Deep Power-Down (0xAB) first in case bootloader slept the flash.
	_ = c.CustomInstruction(0xAB, nil, nil)
	nrf52840.DelayMicros(30)
	err := c.CustomInstruction(0x9F, nil, id[:])
	return id, err
}

func (c *QSpi) bounceBytes() []byte {
	return unsafe.Slice((*byte)(unsafe.Pointer(&c.alignBuf[0])), len(c.alignBuf)*4)
}

// Read reads len(dst) bytes from external flash byte offset addr, transparently
// handling nRF52840 QSPI 4-byte address/length/pointer alignment requirements.
func (c *QSpi) Read(addr uint32, dst []byte) error {
	if !c.enabled {
		return corehal.ErrInvalidConfig
	}
	if len(dst) == 0 {
		return nil
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()

	hw := qspi.Qspi
	// Fast path: 4-byte aligned flash offset, length, and SRAM destination pointer.
	dstPtr := unsafe.Pointer(&dst[0])
	if addr&3 == 0 && len(dst)&3 == 0 && uintptr(dstPtr)&3 == 0 && nrf52840.InDataRAM(dstPtr) {
		hw.Eventsready.Store(0)
		hw.Read.Src.Store(addr)
		hw.Read.Dst.Store(uint32(uintptr(dstPtr)))
		hw.Read.Cnt.Store(uint32(len(dst)))
		cortexm.DSB()
		hw.Tasksreadstart.Store(1)
		return waitReady(500_000)
	}

	// Bounce-buffered path for arbitrary alignment.
	bounce := c.bounceBytes()
	off := 0
	for off < len(dst) {
		curAddr := addr + uint32(off)
		alignedAddr := curAddr &^ 3
		lead := int(curAddr - alignedAddr)
		want := len(dst) - off
		if lead+want > len(bounce) {
			want = len(bounce) - lead
		}
		dmaLen := (lead + want + 3) &^ 3

		hw.Eventsready.Store(0)
		hw.Read.Src.Store(alignedAddr)
		hw.Read.Dst.Store(uint32(uintptr(unsafe.Pointer(&bounce[0]))))
		hw.Read.Cnt.Store(uint32(dmaLen))
		cortexm.DSB()
		hw.Tasksreadstart.Store(1)
		if err := waitReady(200_000); err != nil {
			return err
		}
		copy(dst[off:off+want], bounce[lead:lead+want])
		off += want
	}
	return nil
}

// Write programs src to external flash at 4-byte aligned addr (len(src) must be
// a multiple of 4 bytes per nRF52840 QSPI EasyDMA hardware rules).
func (c *QSpi) Write(addr uint32, src []byte) error {
	if !c.enabled {
		return corehal.ErrInvalidConfig
	}
	if len(src) == 0 {
		return nil
	}
	if addr&3 != 0 || len(src)&3 != 0 {
		return corehal.ErrInvalidParameter
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()

	hw := qspi.Qspi
	srcPtr := unsafe.Pointer(&src[0])
	if uintptr(srcPtr)&3 == 0 && nrf52840.InDataRAM(srcPtr) {
		hw.Eventsready.Store(0)
		hw.Write.Dst.Store(addr)
		hw.Write.Src.Store(uint32(uintptr(srcPtr)))
		hw.Write.Cnt.Store(uint32(len(src)))
		cortexm.DSB()
		hw.Taskswritestart.Store(1)
		return waitReady(1_000_000)
	}

	bounce := c.bounceBytes()
	for off := 0; off < len(src); off += len(bounce) {
		chunk := len(src) - off
		if chunk > len(bounce) {
			chunk = len(bounce)
		}
		copy(bounce[:chunk], src[off:off+chunk])
		hw.Eventsready.Store(0)
		hw.Write.Dst.Store(addr + uint32(off))
		hw.Write.Src.Store(uint32(uintptr(unsafe.Pointer(&bounce[0]))))
		hw.Write.Cnt.Store(uint32(chunk))
		cortexm.DSB()
		hw.Taskswritestart.Store(1)
		if err := waitReady(500_000); err != nil {
			return err
		}
	}
	return nil
}

// EraseSector4K erases the 4 KB flash sector containing addr.
func (c *QSpi) EraseSector4K(addr uint32) error {
	if !c.enabled {
		return corehal.ErrInvalidConfig
	}
	c.mutex.Lock()
	defer c.mutex.Unlock()

	hw := qspi.Qspi
	hw.Eventsready.Store(0)
	hw.Erase.Ptr.Store(addr &^ (SectorSize4KB - 1))
	hw.Erase.Len.Store(EraseLen4KB)
	hw.Taskserasestart.Store(1)
	return waitReady(1_000_000)
}

// EraseBlock64K erases the 64 KB flash block containing addr.
func (c *QSpi) EraseBlock64K(addr uint32) error {
	if !c.enabled {
		return corehal.ErrInvalidConfig
	}
	c.mutex.Lock()
	defer c.mutex.Unlock()

	hw := qspi.Qspi
	hw.Eventsready.Store(0)
	hw.Erase.Ptr.Store(addr &^ (65536 - 1))
	hw.Erase.Len.Store(EraseLen64KB)
	hw.Taskserasestart.Store(1)
	return waitReady(3_000_000)
}

// XIPSlice returns a read-only memory-mapped slice into the QSPI XIP window.
func XIPSlice(offset, length uint32) []byte {
	return unsafe.Slice((*byte)(unsafe.Pointer(XIPBase+uintptr(offset))), int(length))
}
