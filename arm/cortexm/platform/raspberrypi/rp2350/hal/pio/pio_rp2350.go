//go:build rp2350

// Package pio drives the RP2350 programmable I/O blocks (PIO0..PIO2), each
// with 32 instruction slots and four state machines.
//
// Programs are assembled elsewhere (for example with pioasm) and loaded as
// []uint16 with AddProgram, which relocates their JMP targets.
package pio

import (
	"runtime"
	"sync/atomic"
	"unsafe"
	"volatile"

	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2350"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2350/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2350/reg/pio0"
	corehal "pkg.si-go.dev/chip/core/hal"
)

// PIO selects a PIO block.
type PIO uint8

const (
	PIO0 PIO = 0
	PIO1 PIO = 1
	PIO2 PIO = 2
)

const (
	// NumPIOs is the number of PIO blocks.
	NumPIOs = 3
	// NumStateMachines is the number of state machines per block.
	NumStateMachines = 4
	// InstructionMemorySize is the number of instruction slots per block.
	InstructionMemorySize = 32
)

// StateMachine is one state machine of a PIO block.
type StateMachine struct {
	pio PIO
	sm  uint8
}

// ShiftDirection selects the ISR/OSR shift direction.
type ShiftDirection uint8

const (
	ShiftLeft  ShiftDirection = 0
	ShiftRight ShiftDirection = 1
)

// FIFOJoin merges the TX and RX FIFOs into one 8-deep FIFO.
type FIFOJoin uint8

const (
	JoinNone FIFOJoin = iota
	JoinTX
	JoinRX
)

// Config configures a state machine. Pin bases are GPIO numbers (relative to
// the block's GPIO base, see SetGPIOBase); Wrap and WrapTarget are relative
// to the program offset AddProgram returned.
type Config struct {
	// ClockDivider is clk_sys / SM clock in 16.8 fixed point (256 = 1.0).
	// Zero means 1.0. See ClockDividerFor.
	ClockDivider uint32

	WrapTarget uint8
	Wrap       uint8

	OutBase, OutCount         uint8
	SetBase, SetCount         uint8
	InBase                    uint8
	SidesetBase, SidesetCount uint8 // SidesetCount includes the optional-enable bit
	SidesetOptional           bool
	SidesetPinDirs            bool
	JmpPin                    uint8

	OutShift       ShiftDirection
	AutoPull       bool
	PullThreshold  uint8 // 1..32 (32 encoded as 0)
	InShift        ShiftDirection
	AutoPush       bool
	PushThreshold  uint8
	FIFOJoin       FIFOJoin
	OutSticky      bool
	MovStatusLevel uint8
}

const (
	offCTRL      = 0x000
	offFSTAT     = 0x004
	offFDEBUG    = 0x008
	offTXF0      = 0x010
	offRXF0      = 0x020
	offIRQ       = 0x030
	offINSTRMEM0 = 0x048
	offSM0       = 0x0c8
	smStride     = 0x18
	offCLKDIV    = 0x00
	offEXECCTRL  = 0x04
	offSHIFTCTRL = 0x08
	offADDR      = 0x0c
	offINSTR     = 0x10
	offPINCTRL   = 0x14
	offINPUTSYNC = 0x038
	offGPIOBASE  = 0x168

	execSideEn      = 1 << 30
	execSidePinDir  = 1 << 29
	execJmpPinShift = 24
	execOutSticky   = 1 << 17
	execWrapTopSh   = 12
	execWrapBotSh   = 7
	execStatusN     = 0x1F
	execStalled     = 1 << 31

	shiftFJoinRX  = 1 << 31
	shiftFJoinTX  = 1 << 30
	shiftPullThSh = 25
	shiftPushThSh = 20
	shiftOutRight = 1 << 19
	shiftInRight  = 1 << 18
	shiftAutoPull = 1 << 17
	shiftAutoPush = 1 << 16

	pinOutBaseSh  = 0
	pinSetBaseSh  = 5
	pinSideBaseSh = 10
	pinInBaseSh   = 15
	pinOutCntSh   = 20
	pinSetCntSh   = 26
	pinSideCntSh  = 29

	opJMP       = 0x0000
	opMaskMajor = 0xE000
	opSetPins   = 0xE000
	opSetDirs   = 0xE080
)

var (
	inited    [NumPIOs]uint32
	usedInstr [NumPIOs]uint32 // instruction slot bitmaps
	claimedSM [NumPIOs]uint32 // state machine bitmaps
	lock      rp2350.IRQLock
)

func (p PIO) base() unsafe.Pointer {
	return unsafe.Pointer(pio0.Instances[p%NumPIOs])
}

func (p PIO) reg(off uintptr) *uint32 {
	return (*uint32)(unsafe.Add(p.base(), off))
}

func (p PIO) resetMask() uint32 {
	switch p {
	case PIO1:
		return rp2350.ResetBitPIO1
	case PIO2:
		return rp2350.ResetBitPIO2
	}
	return rp2350.ResetBitPIO0
}

// Function is the GPIO function that routes a pin to this block.
func (p PIO) Function() pin.Function {
	return pin.FuncPIO0 + pin.Function(p%NumPIOs)
}

func (p PIO) ensureInit() {
	if atomic.CompareAndSwapUint32(&inited[p%NumPIOs], 0, 1) {
		rp2350.ResetPeripheral(p.resetMask())
	}
}

// SetGPIOBase selects GPIO 0..31 (base 0) or 16..47 (base 16, RP2350B) as
// the block's pin window. Change it only while no state machine runs.
func (p PIO) SetGPIOBase(base uint8) error {
	if base != 0 && base != 16 {
		return corehal.ErrInvalidParameter
	}
	p.ensureInit()
	volatile.StoreUint32(p.reg(offGPIOBASE), uint32(base))
	return nil
}

// SetInputSyncBypass bypasses (or restores) the two-flip-flop input
// synchronizer on GPIO gp for this block. Bypassing removes two clk_sys
// cycles of input delay, as fast synchronous inputs such as SPI data need,
// at the risk of sampling a metastable level.
func (p PIO) SetInputSyncBypass(gp pin.Pin, bypass bool) {
	p.ensureInit()
	base := volatile.LoadUint32(p.reg(offGPIOBASE)) & 0x10
	if uint32(gp) < base || uint32(gp)-base >= 32 {
		return
	}
	mask := uint32(1) << (uint32(gp) - base)
	state := lock.Lock()
	r := p.reg(offINPUTSYNC)
	if bypass {
		volatile.StoreUint32(r, volatile.LoadUint32(r)|mask)
	} else {
		volatile.StoreUint32(r, volatile.LoadUint32(r)&^mask)
	}
	lock.Unlock(state)
}

// InitPin routes GPIO gp to this block.
func (p PIO) InitPin(gp pin.Pin) {
	gp.SetFunction(p.Function())
}

// relocate adds offset to JMP targets.
func relocate(instr uint16, offset uint8) uint16 {
	if instr&opMaskMajor == opJMP {
		return instr&^0x1F | (instr+uint16(offset))&0x1F
	}
	return instr
}

// AddProgram loads prog into free instruction memory and returns its offset.
// origin < 0 places it anywhere; otherwise it must load at origin.
func (p PIO) AddProgram(prog []uint16, origin int) (uint8, error) {
	n := len(prog)
	if p >= NumPIOs || n == 0 || n > InstructionMemorySize || origin >= InstructionMemorySize {
		return 0, corehal.ErrInvalidParameter
	}
	p.ensureInit()
	mask := uint32(1)<<n - 1
	if n == InstructionMemorySize {
		mask = 0xFFFFFFFF
	}
	state := lock.Lock()
	used := usedInstr[p]
	off := -1
	if origin >= 0 {
		if origin+n <= InstructionMemorySize && used&(mask<<origin) == 0 {
			off = origin
		}
	} else {
		// Allocate from the top like the Pico SDK, keeping low slots for
		// programs that need a fixed origin.
		for o := InstructionMemorySize - n; o >= 0; o-- {
			if used&(mask<<o) == 0 {
				off = o
				break
			}
		}
	}
	if off < 0 {
		lock.Unlock(state)
		return 0, corehal.ErrBusy
	}
	usedInstr[p] = used | mask<<off
	for i, instr := range prog {
		volatile.StoreUint32(p.reg(offINSTRMEM0+uintptr(off+i)*4), uint32(relocate(instr, uint8(off))))
	}
	lock.Unlock(state)
	return uint8(off), nil
}

// RemoveProgram frees the n slots at offset.
func (p PIO) RemoveProgram(offset uint8, n int) {
	if p >= NumPIOs || n <= 0 || int(offset)+n > InstructionMemorySize {
		return
	}
	mask := uint32(1)<<n - 1
	if n == InstructionMemorySize {
		mask = 0xFFFFFFFF
	}
	state := lock.Lock()
	usedInstr[p] &^= mask << offset
	lock.Unlock(state)
}

// ClaimStateMachine reserves a free state machine.
func (p PIO) ClaimStateMachine() (StateMachine, bool) {
	if p >= NumPIOs {
		return StateMachine{}, false
	}
	p.ensureInit()
	state := lock.Lock()
	for sm := uint8(0); sm < NumStateMachines; sm++ {
		if claimedSM[p]&(1<<sm) == 0 {
			claimedSM[p] |= 1 << sm
			lock.Unlock(state)
			return StateMachine{pio: p, sm: sm}, true
		}
	}
	lock.Unlock(state)
	return StateMachine{}, false
}

// StateMachine returns state machine sm of p without claiming it.
func (p PIO) StateMachine(sm uint8) StateMachine {
	return StateMachine{pio: p % NumPIOs, sm: sm % NumStateMachines}
}

// Release disables sm and returns it to the free pool.
func (s StateMachine) Release() {
	s.SetEnabled(false)
	state := lock.Lock()
	claimedSM[s.pio] &^= 1 << s.sm
	lock.Unlock(state)
}

// PIO returns the state machine's block.
func (s StateMachine) PIO() PIO { return s.pio }

// Index returns the state machine number (0..3).
func (s StateMachine) Index() uint8 { return s.sm }

func (s StateMachine) reg(off uintptr) *uint32 {
	return s.pio.reg(offSM0 + uintptr(s.sm)*smStride + off)
}

// ClockDividerFor returns the 16.8 fixed-point divider that runs a state
// machine at hz (rounded to the nearest 1/256), clamped to 1..65536.
func ClockDividerFor(hz uint32) uint32 {
	if hz == 0 {
		return 0
	}
	div := (uint64(rp2350.SysFrequencyHz)*256 + uint64(hz)/2) / uint64(hz)
	switch {
	case div < 256:
		div = 256
	case div > 65536*256:
		div = 65536 * 256
	}
	return uint32(div)
}

// Init disables the state machine, applies cfg, clears its FIFOs, restarts
// it and jumps it to offset (the program start). It leaves the state machine
// disabled; call SetEnabled to run it.
func (s StateMachine) Init(offset uint8, cfg Config) error {
	if offset >= InstructionMemorySize || uint32(offset)+uint32(cfg.Wrap) >= InstructionMemorySize ||
		cfg.WrapTarget > cfg.Wrap || cfg.SidesetCount > 5 || cfg.SetCount > 5 || cfg.OutCount > 32 ||
		cfg.PullThreshold > 32 || cfg.PushThreshold > 32 {
		return corehal.ErrInvalidParameter
	}
	s.SetEnabled(false)

	div := cfg.ClockDivider
	if div == 0 {
		div = 256
	}
	divInt := div >> 8
	if divInt >= 65536 {
		divInt = 0 // 0 encodes 65536
	}
	volatile.StoreUint32(s.reg(offCLKDIV), divInt<<16|(div&0xFF)<<8)

	exec := uint32(offset+cfg.Wrap)<<execWrapTopSh | uint32(offset+cfg.WrapTarget)<<execWrapBotSh |
		uint32(cfg.JmpPin&0x1F)<<execJmpPinShift | uint32(cfg.MovStatusLevel)&execStatusN
	if cfg.SidesetOptional {
		exec |= execSideEn
	}
	if cfg.SidesetPinDirs {
		exec |= execSidePinDir
	}
	if cfg.OutSticky {
		exec |= execOutSticky
	}
	volatile.StoreUint32(s.reg(offEXECCTRL), exec)

	shift := uint32(cfg.PullThreshold&0x1F)<<shiftPullThSh | uint32(cfg.PushThreshold&0x1F)<<shiftPushThSh
	if cfg.OutShift == ShiftRight {
		shift |= shiftOutRight
	}
	if cfg.InShift == ShiftRight {
		shift |= shiftInRight
	}
	if cfg.AutoPull {
		shift |= shiftAutoPull
	}
	if cfg.AutoPush {
		shift |= shiftAutoPush
	}
	switch cfg.FIFOJoin {
	case JoinTX:
		shift |= shiftFJoinTX
	case JoinRX:
		shift |= shiftFJoinRX
	}
	volatile.StoreUint32(s.reg(offSHIFTCTRL), shift)

	outCount := uint32(cfg.OutCount)
	volatile.StoreUint32(s.reg(offPINCTRL),
		uint32(cfg.OutBase&0x1F)<<pinOutBaseSh|uint32(cfg.SetBase&0x1F)<<pinSetBaseSh|
			uint32(cfg.SidesetBase&0x1F)<<pinSideBaseSh|uint32(cfg.InBase&0x1F)<<pinInBaseSh|
			(outCount&0x3F)<<pinOutCntSh|uint32(cfg.SetCount)<<pinSetCntSh|uint32(cfg.SidesetCount)<<pinSideCntSh)

	s.ClearFIFOs()
	// Clear the sticky FIFO debug flags for this state machine.
	volatile.StoreUint32(s.pio.reg(offFDEBUG), 0x01010101<<s.sm)
	s.Restart()
	s.Exec(opJMP | uint16(offset))
	return nil
}

func (s StateMachine) ctrlUpdate(clear, set uint32) {
	state := lock.Lock()
	r := s.pio.reg(offCTRL)
	volatile.StoreUint32(r, volatile.LoadUint32(r)&^clear|set)
	lock.Unlock(state)
}

// SetEnabled starts or stops the state machine.
func (s StateMachine) SetEnabled(enabled bool) {
	if enabled {
		s.ctrlUpdate(0, 1<<s.sm)
	} else {
		s.ctrlUpdate(1<<s.sm, 0)
	}
}

// Restart clears the state machine's internal state (shift counters, ISR,
// OSR, stalls) and its clock divider phase. It does not change the PC.
func (s StateMachine) Restart() {
	s.ctrlUpdate(0, (1<<(4+s.sm))|(1<<(8+s.sm))) // SM_RESTART, CLKDIV_RESTART: self-clearing
}

// ClearFIFOs discards both FIFOs' contents.
func (s StateMachine) ClearFIFOs() {
	r := s.reg(offSHIFTCTRL)
	v := volatile.LoadUint32(r)
	volatile.StoreUint32(r, v^shiftFJoinRX)
	volatile.StoreUint32(r, v)
}

// Exec runs one instruction immediately, stalling the state machine's own
// program until it completes.
func (s StateMachine) Exec(instr uint16) {
	volatile.StoreUint32(s.reg(offINSTR), uint32(instr))
}

// PC returns the current program counter.
func (s StateMachine) PC() uint8 {
	return uint8(volatile.LoadUint32(s.reg(offADDR)) & 0x1F)
}

// setPins applies op (SET PINS or SET PINDIRS) to count pins from base,
// five at a time, using a temporary pin mapping with side-set disabled.
func (s StateMachine) setPins(op uint16, base, count uint8, values uint32) {
	pinctrl := s.reg(offPINCTRL)
	exec := s.reg(offEXECCTRL)
	savedPin := volatile.LoadUint32(pinctrl)
	savedExec := volatile.LoadUint32(exec)
	volatile.StoreUint32(exec, savedExec&^execOutSticky)
	for count > 0 {
		n := count
		if n > 5 {
			n = 5
		}
		volatile.StoreUint32(pinctrl, uint32(n)<<pinSetCntSh|uint32(base&0x1F)<<pinSetBaseSh)
		s.Exec(op | uint16(values&(1<<n-1)))
		values >>= n
		base += n
		count -= n
	}
	volatile.StoreUint32(pinctrl, savedPin)
	volatile.StoreUint32(exec, savedExec)
}

// SetPinDirs sets count consecutive pins from base to outputs (out) or inputs
// by executing SET PINDIRS. Call it while the state machine is disabled.
func (s StateMachine) SetPinDirs(base, count uint8, out bool) {
	v := uint32(0)
	if out {
		v = 0xFFFFFFFF
	}
	s.setPins(opSetDirs, base, count, v)
}

// SetPins drives count consecutive pins from base to the low bits of values
// by executing SET PINS. Call it while the state machine is disabled.
func (s StateMachine) SetPins(base, count uint8, values uint32) {
	s.setPins(opSetPins, base, count, values)
}

func (s StateMachine) fstat(shift uint) bool {
	return volatile.LoadUint32(s.pio.reg(offFSTAT))&(1<<(shift+uint(s.sm))) != 0
}

// TxFull reports whether the TX FIFO is full.
func (s StateMachine) TxFull() bool { return s.fstat(16) }

// TxEmpty reports whether the TX FIFO is empty.
func (s StateMachine) TxEmpty() bool { return s.fstat(24) }

// RxFull reports whether the RX FIFO is full.
func (s StateMachine) RxFull() bool { return s.fstat(0) }

// RxEmpty reports whether the RX FIFO is empty.
func (s StateMachine) RxEmpty() bool { return s.fstat(8) }

// TxStalled reports (and clears) whether the state machine stalled on an
// empty TX FIFO since the last call: useful to wait for a transmission to
// drain completely.
func (s StateMachine) TxStalled() bool {
	r := s.pio.reg(offFDEBUG)
	bit := uint32(1) << (24 + s.sm)
	if volatile.LoadUint32(r)&bit == 0 {
		return false
	}
	volatile.StoreUint32(r, bit)
	return true
}

// TryPut writes v to the TX FIFO if it has room.
func (s StateMachine) TryPut(v uint32) bool {
	if s.TxFull() {
		return false
	}
	volatile.StoreUint32(s.TxFIFO(), v)
	return true
}

// Put writes v to the TX FIFO, yielding while it is full.
func (s StateMachine) Put(v uint32) {
	for s.TxFull() {
		runtime.Gosched()
	}
	volatile.StoreUint32(s.TxFIFO(), v)
}

// TryGet reads the RX FIFO if it holds data.
func (s StateMachine) TryGet() (uint32, bool) {
	if s.RxEmpty() {
		return 0, false
	}
	return volatile.LoadUint32(s.RxFIFO()), true
}

// Get reads the RX FIFO, yielding while it is empty.
func (s StateMachine) Get() uint32 {
	for s.RxEmpty() {
		runtime.Gosched()
	}
	return volatile.LoadUint32(s.RxFIFO())
}

// TxFIFO returns the TX FIFO register, for DMA.
func (s StateMachine) TxFIFO() *uint32 {
	return s.pio.reg(offTXF0 + uintptr(s.sm)*4)
}

// RxFIFO returns the RX FIFO register, for DMA.
func (s StateMachine) RxFIFO() *uint32 {
	return s.pio.reg(offRXF0 + uintptr(s.sm)*4)
}

// TxDREQ returns the DMA DREQ number paced by this TX FIFO.
func (s StateMachine) TxDREQ() uint8 {
	return uint8(s.pio)*8 + s.sm
}

// RxDREQ returns the DMA DREQ number paced by this RX FIFO.
func (s StateMachine) RxDREQ() uint8 {
	return uint8(s.pio)*8 + 4 + s.sm
}

// IRQFlags returns the block's eight PIO IRQ flags.
func (p PIO) IRQFlags() uint8 {
	return uint8(volatile.LoadUint32(p.reg(offIRQ)))
}

// ClearIRQFlags clears the PIO IRQ flags in mask.
func (p PIO) ClearIRQFlags(mask uint8) {
	volatile.StoreUint32(p.reg(offIRQ), uint32(mask))
}
