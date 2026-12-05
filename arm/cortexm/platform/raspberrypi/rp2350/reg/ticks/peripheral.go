//go:build arm && cortexm && cortexm33 && armv8m_main && thumb && rp2350

package ticks

import (
	"unsafe"
	"volatile"
)

var (
	Ticks = (*_ticks)(unsafe.Pointer(uintptr(0x40108000)))
)

type _ticks struct {
	Proc0ctrl      RegisterProc0ctrlType
	Proc0cycles    RegisterProc0cyclesType
	Proc0count     RegisterProc0countType
	Proc1ctrl      RegisterProc1ctrlType
	Proc1cycles    RegisterProc1cyclesType
	Proc1count     RegisterProc1countType
	Timer0ctrl     RegisterTimer0ctrlType
	Timer0cycles   RegisterTimer0cyclesType
	Timer0count    RegisterTimer0countType
	Timer1ctrl     RegisterTimer1ctrlType
	Timer1cycles   RegisterTimer1cyclesType
	Timer1count    RegisterTimer1countType
	Watchdogctrl   RegisterWatchdogctrlType
	Watchdogcycles RegisterWatchdogcyclesType
	Watchdogcount  RegisterWatchdogcountType
	Riscvctrl      RegisterRiscvctrlType
	Riscvcycles    RegisterRiscvcyclesType
	Riscvcount     RegisterRiscvcountType
}

// RegisterProc0ctrlType Controls the tick generator
type RegisterProc0ctrlType uint32

func (r *RegisterProc0ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProc0ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProc0ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProc0ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProc0ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProc0ctrlFieldEnableShift = 0
	RegisterProc0ctrlFieldEnableMask  = 0x1
)

// GetEnable start / stop tick generation
func (r *RegisterProc0ctrlType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ctrlFieldEnableMask) != 0
}

// SetEnable start / stop tick generation
func (r *RegisterProc0ctrlType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0ctrlFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0ctrlFieldEnableMask)
	}
}

const (
	RegisterProc0ctrlFieldRunningShift = 1
	RegisterProc0ctrlFieldRunningMask  = 0x2
)

// GetRunning Is the tick generator running?
func (r *RegisterProc0ctrlType) GetRunning() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ctrlFieldRunningMask) != 0
}

type RegisterProc0cyclesType uint32

func (r *RegisterProc0cyclesType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProc0cyclesType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProc0cyclesType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProc0cyclesType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProc0cyclesType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProc0cyclesFieldProc0cyclesShift = 0
	RegisterProc0cyclesFieldProc0cyclesMask  = 0x1ff
)

// GetProc0cycles Total number of clk_tick cycles before the next tick.
func (r *RegisterProc0cyclesType) GetProc0cycles() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterProc0cyclesFieldProc0cyclesMask) >> RegisterProc0cyclesFieldProc0cyclesShift)
}

// SetProc0cycles Total number of clk_tick cycles before the next tick.
func (r *RegisterProc0cyclesType) SetProc0cycles(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProc0cyclesFieldProc0cyclesMask)|(uint32(value)<<RegisterProc0cyclesFieldProc0cyclesShift))
}

type RegisterProc0countType uint32

func (r *RegisterProc0countType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProc0countType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProc0countType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProc0countType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProc0countType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProc0countFieldProc0countShift = 0
	RegisterProc0countFieldProc0countMask  = 0x1ff
)

// GetProc0count Count down timer: the remaining number clk_tick cycles before the next tick is generated.
func (r *RegisterProc0countType) GetProc0count() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterProc0countFieldProc0countMask) >> RegisterProc0countFieldProc0countShift)
}

// RegisterProc1ctrlType Controls the tick generator
type RegisterProc1ctrlType uint32

func (r *RegisterProc1ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProc1ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProc1ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProc1ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProc1ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProc1ctrlFieldEnableShift = 0
	RegisterProc1ctrlFieldEnableMask  = 0x1
)

// GetEnable start / stop tick generation
func (r *RegisterProc1ctrlType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ctrlFieldEnableMask) != 0
}

// SetEnable start / stop tick generation
func (r *RegisterProc1ctrlType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1ctrlFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1ctrlFieldEnableMask)
	}
}

const (
	RegisterProc1ctrlFieldRunningShift = 1
	RegisterProc1ctrlFieldRunningMask  = 0x2
)

// GetRunning Is the tick generator running?
func (r *RegisterProc1ctrlType) GetRunning() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ctrlFieldRunningMask) != 0
}

type RegisterProc1cyclesType uint32

func (r *RegisterProc1cyclesType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProc1cyclesType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProc1cyclesType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProc1cyclesType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProc1cyclesType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProc1cyclesFieldProc1cyclesShift = 0
	RegisterProc1cyclesFieldProc1cyclesMask  = 0x1ff
)

// GetProc1cycles Total number of clk_tick cycles before the next tick.
func (r *RegisterProc1cyclesType) GetProc1cycles() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterProc1cyclesFieldProc1cyclesMask) >> RegisterProc1cyclesFieldProc1cyclesShift)
}

// SetProc1cycles Total number of clk_tick cycles before the next tick.
func (r *RegisterProc1cyclesType) SetProc1cycles(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProc1cyclesFieldProc1cyclesMask)|(uint32(value)<<RegisterProc1cyclesFieldProc1cyclesShift))
}

type RegisterProc1countType uint32

func (r *RegisterProc1countType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProc1countType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProc1countType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProc1countType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProc1countType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProc1countFieldProc1countShift = 0
	RegisterProc1countFieldProc1countMask  = 0x1ff
)

// GetProc1count Count down timer: the remaining number clk_tick cycles before the next tick is generated.
func (r *RegisterProc1countType) GetProc1count() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterProc1countFieldProc1countMask) >> RegisterProc1countFieldProc1countShift)
}

// RegisterTimer0ctrlType Controls the tick generator
type RegisterTimer0ctrlType uint32

func (r *RegisterTimer0ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimer0ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimer0ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimer0ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimer0ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimer0ctrlFieldEnableShift = 0
	RegisterTimer0ctrlFieldEnableMask  = 0x1
)

// GetEnable start / stop tick generation
func (r *RegisterTimer0ctrlType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer0ctrlFieldEnableMask) != 0
}

// SetEnable start / stop tick generation
func (r *RegisterTimer0ctrlType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimer0ctrlFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimer0ctrlFieldEnableMask)
	}
}

const (
	RegisterTimer0ctrlFieldRunningShift = 1
	RegisterTimer0ctrlFieldRunningMask  = 0x2
)

// GetRunning Is the tick generator running?
func (r *RegisterTimer0ctrlType) GetRunning() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer0ctrlFieldRunningMask) != 0
}

type RegisterTimer0cyclesType uint32

func (r *RegisterTimer0cyclesType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimer0cyclesType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimer0cyclesType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimer0cyclesType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimer0cyclesType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimer0cyclesFieldTimer0cyclesShift = 0
	RegisterTimer0cyclesFieldTimer0cyclesMask  = 0x1ff
)

// GetTimer0cycles Total number of clk_tick cycles before the next tick.
func (r *RegisterTimer0cyclesType) GetTimer0cycles() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer0cyclesFieldTimer0cyclesMask) >> RegisterTimer0cyclesFieldTimer0cyclesShift)
}

// SetTimer0cycles Total number of clk_tick cycles before the next tick.
func (r *RegisterTimer0cyclesType) SetTimer0cycles(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer0cyclesFieldTimer0cyclesMask)|(uint32(value)<<RegisterTimer0cyclesFieldTimer0cyclesShift))
}

type RegisterTimer0countType uint32

func (r *RegisterTimer0countType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimer0countType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimer0countType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimer0countType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimer0countType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimer0countFieldTimer0countShift = 0
	RegisterTimer0countFieldTimer0countMask  = 0x1ff
)

// GetTimer0count Count down timer: the remaining number clk_tick cycles before the next tick is generated.
func (r *RegisterTimer0countType) GetTimer0count() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer0countFieldTimer0countMask) >> RegisterTimer0countFieldTimer0countShift)
}

// RegisterTimer1ctrlType Controls the tick generator
type RegisterTimer1ctrlType uint32

func (r *RegisterTimer1ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimer1ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimer1ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimer1ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimer1ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimer1ctrlFieldEnableShift = 0
	RegisterTimer1ctrlFieldEnableMask  = 0x1
)

// GetEnable start / stop tick generation
func (r *RegisterTimer1ctrlType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer1ctrlFieldEnableMask) != 0
}

// SetEnable start / stop tick generation
func (r *RegisterTimer1ctrlType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimer1ctrlFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimer1ctrlFieldEnableMask)
	}
}

const (
	RegisterTimer1ctrlFieldRunningShift = 1
	RegisterTimer1ctrlFieldRunningMask  = 0x2
)

// GetRunning Is the tick generator running?
func (r *RegisterTimer1ctrlType) GetRunning() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer1ctrlFieldRunningMask) != 0
}

type RegisterTimer1cyclesType uint32

func (r *RegisterTimer1cyclesType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimer1cyclesType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimer1cyclesType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimer1cyclesType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimer1cyclesType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimer1cyclesFieldTimer1cyclesShift = 0
	RegisterTimer1cyclesFieldTimer1cyclesMask  = 0x1ff
)

// GetTimer1cycles Total number of clk_tick cycles before the next tick.
func (r *RegisterTimer1cyclesType) GetTimer1cycles() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer1cyclesFieldTimer1cyclesMask) >> RegisterTimer1cyclesFieldTimer1cyclesShift)
}

// SetTimer1cycles Total number of clk_tick cycles before the next tick.
func (r *RegisterTimer1cyclesType) SetTimer1cycles(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer1cyclesFieldTimer1cyclesMask)|(uint32(value)<<RegisterTimer1cyclesFieldTimer1cyclesShift))
}

type RegisterTimer1countType uint32

func (r *RegisterTimer1countType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimer1countType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimer1countType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimer1countType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimer1countType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimer1countFieldTimer1countShift = 0
	RegisterTimer1countFieldTimer1countMask  = 0x1ff
)

// GetTimer1count Count down timer: the remaining number clk_tick cycles before the next tick is generated.
func (r *RegisterTimer1countType) GetTimer1count() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer1countFieldTimer1countMask) >> RegisterTimer1countFieldTimer1countShift)
}

// RegisterWatchdogctrlType Controls the tick generator
type RegisterWatchdogctrlType uint32

func (r *RegisterWatchdogctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWatchdogctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWatchdogctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWatchdogctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWatchdogctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWatchdogctrlFieldEnableShift = 0
	RegisterWatchdogctrlFieldEnableMask  = 0x1
)

// GetEnable start / stop tick generation
func (r *RegisterWatchdogctrlType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWatchdogctrlFieldEnableMask) != 0
}

// SetEnable start / stop tick generation
func (r *RegisterWatchdogctrlType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWatchdogctrlFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWatchdogctrlFieldEnableMask)
	}
}

const (
	RegisterWatchdogctrlFieldRunningShift = 1
	RegisterWatchdogctrlFieldRunningMask  = 0x2
)

// GetRunning Is the tick generator running?
func (r *RegisterWatchdogctrlType) GetRunning() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWatchdogctrlFieldRunningMask) != 0
}

type RegisterWatchdogcyclesType uint32

func (r *RegisterWatchdogcyclesType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWatchdogcyclesType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWatchdogcyclesType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWatchdogcyclesType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWatchdogcyclesType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWatchdogcyclesFieldWatchdogcyclesShift = 0
	RegisterWatchdogcyclesFieldWatchdogcyclesMask  = 0x1ff
)

// GetWatchdogcycles Total number of clk_tick cycles before the next tick.
func (r *RegisterWatchdogcyclesType) GetWatchdogcycles() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterWatchdogcyclesFieldWatchdogcyclesMask) >> RegisterWatchdogcyclesFieldWatchdogcyclesShift)
}

// SetWatchdogcycles Total number of clk_tick cycles before the next tick.
func (r *RegisterWatchdogcyclesType) SetWatchdogcycles(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWatchdogcyclesFieldWatchdogcyclesMask)|(uint32(value)<<RegisterWatchdogcyclesFieldWatchdogcyclesShift))
}

type RegisterWatchdogcountType uint32

func (r *RegisterWatchdogcountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWatchdogcountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWatchdogcountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWatchdogcountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWatchdogcountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWatchdogcountFieldWatchdogcountShift = 0
	RegisterWatchdogcountFieldWatchdogcountMask  = 0x1ff
)

// GetWatchdogcount Count down timer: the remaining number clk_tick cycles before the next tick is generated.
func (r *RegisterWatchdogcountType) GetWatchdogcount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterWatchdogcountFieldWatchdogcountMask) >> RegisterWatchdogcountFieldWatchdogcountShift)
}

// RegisterRiscvctrlType Controls the tick generator
type RegisterRiscvctrlType uint32

func (r *RegisterRiscvctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRiscvctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRiscvctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRiscvctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRiscvctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRiscvctrlFieldEnableShift = 0
	RegisterRiscvctrlFieldEnableMask  = 0x1
)

// GetEnable start / stop tick generation
func (r *RegisterRiscvctrlType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRiscvctrlFieldEnableMask) != 0
}

// SetEnable start / stop tick generation
func (r *RegisterRiscvctrlType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRiscvctrlFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRiscvctrlFieldEnableMask)
	}
}

const (
	RegisterRiscvctrlFieldRunningShift = 1
	RegisterRiscvctrlFieldRunningMask  = 0x2
)

// GetRunning Is the tick generator running?
func (r *RegisterRiscvctrlType) GetRunning() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRiscvctrlFieldRunningMask) != 0
}

type RegisterRiscvcyclesType uint32

func (r *RegisterRiscvcyclesType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRiscvcyclesType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRiscvcyclesType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRiscvcyclesType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRiscvcyclesType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRiscvcyclesFieldRiscvcyclesShift = 0
	RegisterRiscvcyclesFieldRiscvcyclesMask  = 0x1ff
)

// GetRiscvcycles Total number of clk_tick cycles before the next tick.
func (r *RegisterRiscvcyclesType) GetRiscvcycles() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRiscvcyclesFieldRiscvcyclesMask) >> RegisterRiscvcyclesFieldRiscvcyclesShift)
}

// SetRiscvcycles Total number of clk_tick cycles before the next tick.
func (r *RegisterRiscvcyclesType) SetRiscvcycles(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRiscvcyclesFieldRiscvcyclesMask)|(uint32(value)<<RegisterRiscvcyclesFieldRiscvcyclesShift))
}

type RegisterRiscvcountType uint32

func (r *RegisterRiscvcountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRiscvcountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRiscvcountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRiscvcountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRiscvcountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRiscvcountFieldRiscvcountShift = 0
	RegisterRiscvcountFieldRiscvcountMask  = 0x1ff
)

// GetRiscvcount Count down timer: the remaining number clk_tick cycles before the next tick is generated.
func (r *RegisterRiscvcountType) GetRiscvcount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRiscvcountFieldRiscvcountMask) >> RegisterRiscvcountFieldRiscvcountShift)
}
