//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package pgc

import (
	"unsafe"
	"volatile"
)

var (
	Pgc = (*_pgc)(unsafe.Pointer(uintptr(0x400f4000)))
)

type _pgc struct {
	_          [544]byte
	Megactrl   RegisterMegactrlType
	Megapupscr RegisterMegapupscrType
	Megapdnscr RegisterMegapdnscrType
	Megasr     RegisterMegasrType
	_          [112]byte
	Cpuctrl    RegisterCpuctrlType
	Cpupupscr  RegisterCpupupscrType
	Cpupdnscr  RegisterCpupdnscrType
	Cpusr      RegisterCpusrType
}

// RegisterMegactrlType PGC Mega Control Register
type RegisterMegactrlType uint32

func (r *RegisterMegactrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMegactrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMegactrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMegactrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMegactrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterMegactrlFieldPcrEnumType bool

const (
	// RegisterMegactrlFieldPcrEnumPcr_0 Do not switch off power even if pdn_req is asserted.
	RegisterMegactrlFieldPcrEnumPcr_0 RegisterMegactrlFieldPcrEnumType = false

	// RegisterMegactrlFieldPcrEnumPcr_1 Switch off power when pdn_req is asserted.
	RegisterMegactrlFieldPcrEnumPcr_1 RegisterMegactrlFieldPcrEnumType = true

	RegisterMegactrlFieldPcrShift = 0
	RegisterMegactrlFieldPcrMask  = 0x1
)

// GetPcr Power Control PCR must not change from power-down request (pdn_req) assertion until the target subsystem is completely powered up
func (r *RegisterMegactrlType) GetPcr() RegisterMegactrlFieldPcrEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMegactrlFieldPcrMask) != 0
}

// SetPcr Power Control PCR must not change from power-down request (pdn_req) assertion until the target subsystem is completely powered up
func (r *RegisterMegactrlType) SetPcr(value RegisterMegactrlFieldPcrEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMegactrlFieldPcrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMegactrlFieldPcrMask)
	}
}

// RegisterMegapupscrType PGC Mega Power Up Sequence Control Register
type RegisterMegapupscrType uint32

func (r *RegisterMegapupscrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMegapupscrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMegapupscrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMegapupscrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMegapupscrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMegapupscrFieldSwShift = 0
	RegisterMegapupscrFieldSwMask  = 0x3f
)

// GetSw After a power-up request (pup_req assertion), the PGC waits a number of IPG clocks equal to the value of SW before asserting power toggle on/off signal (switch_b)
func (r *RegisterMegapupscrType) GetSw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMegapupscrFieldSwMask) >> RegisterMegapupscrFieldSwShift)
}

// SetSw After a power-up request (pup_req assertion), the PGC waits a number of IPG clocks equal to the value of SW before asserting power toggle on/off signal (switch_b)
func (r *RegisterMegapupscrType) SetSw(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMegapupscrFieldSwMask)|(uint32(value)<<RegisterMegapupscrFieldSwShift))
}

const (
	RegisterMegapupscrFieldSw2isoShift = 8
	RegisterMegapupscrFieldSw2isoMask  = 0x3f00
)

// GetSw2iso After asserting power toggle on/off signal (switch_b), the PGC waits a number of IPG clocks equal to the value of SW2ISO before negating isolation
func (r *RegisterMegapupscrType) GetSw2iso() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMegapupscrFieldSw2isoMask) >> RegisterMegapupscrFieldSw2isoShift)
}

// SetSw2iso After asserting power toggle on/off signal (switch_b), the PGC waits a number of IPG clocks equal to the value of SW2ISO before negating isolation
func (r *RegisterMegapupscrType) SetSw2iso(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMegapupscrFieldSw2isoMask)|(uint32(value)<<RegisterMegapupscrFieldSw2isoShift))
}

// RegisterMegapdnscrType PGC Mega Pull Down Sequence Control Register
type RegisterMegapdnscrType uint32

func (r *RegisterMegapdnscrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMegapdnscrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMegapdnscrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMegapdnscrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMegapdnscrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMegapdnscrFieldIsoShift = 0
	RegisterMegapdnscrFieldIsoMask  = 0x3f
)

// GetIso After a power-down request (pdn_req assertion), the PGC waits a number of IPG clocks equal to the value of ISO before asserting isolation
func (r *RegisterMegapdnscrType) GetIso() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMegapdnscrFieldIsoMask) >> RegisterMegapdnscrFieldIsoShift)
}

// SetIso After a power-down request (pdn_req assertion), the PGC waits a number of IPG clocks equal to the value of ISO before asserting isolation
func (r *RegisterMegapdnscrType) SetIso(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMegapdnscrFieldIsoMask)|(uint32(value)<<RegisterMegapdnscrFieldIsoShift))
}

const (
	RegisterMegapdnscrFieldIso2swShift = 8
	RegisterMegapdnscrFieldIso2swMask  = 0x3f00
)

// GetIso2sw After asserting isolation, the PGC waits a number of IPG clocks equal to the value of ISO2SW before negating power toggle on/off signal (switch_b)
func (r *RegisterMegapdnscrType) GetIso2sw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMegapdnscrFieldIso2swMask) >> RegisterMegapdnscrFieldIso2swShift)
}

// SetIso2sw After asserting isolation, the PGC waits a number of IPG clocks equal to the value of ISO2SW before negating power toggle on/off signal (switch_b)
func (r *RegisterMegapdnscrType) SetIso2sw(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMegapdnscrFieldIso2swMask)|(uint32(value)<<RegisterMegapdnscrFieldIso2swShift))
}

// RegisterMegasrType PGC Mega Power Gating Controller Status Register
type RegisterMegasrType uint32

func (r *RegisterMegasrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMegasrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMegasrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMegasrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMegasrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterMegasrFieldPsrEnumType bool

const (
	// RegisterMegasrFieldPsrEnumPsr_0 The target subsystem was not powered down for the previous power-down request.
	RegisterMegasrFieldPsrEnumPsr_0 RegisterMegasrFieldPsrEnumType = false

	// RegisterMegasrFieldPsrEnumPsr_1 The target subsystem was powered down for the previous power-down request.
	RegisterMegasrFieldPsrEnumPsr_1 RegisterMegasrFieldPsrEnumType = true

	RegisterMegasrFieldPsrShift = 0
	RegisterMegasrFieldPsrMask  = 0x1
)

// GetPsr Power status
func (r *RegisterMegasrType) GetPsr() RegisterMegasrFieldPsrEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMegasrFieldPsrMask) != 0
}

// SetPsr Power status
func (r *RegisterMegasrType) SetPsr(value RegisterMegasrFieldPsrEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMegasrFieldPsrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMegasrFieldPsrMask)
	}
}

// RegisterCpuctrlType PGC CPU Control Register
type RegisterCpuctrlType uint32

func (r *RegisterCpuctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCpuctrlFieldPcrEnumType bool

const (
	// RegisterCpuctrlFieldPcrEnumPcr_0 Do not switch off power even if pdn_req is asserted.
	RegisterCpuctrlFieldPcrEnumPcr_0 RegisterCpuctrlFieldPcrEnumType = false

	// RegisterCpuctrlFieldPcrEnumPcr_1 Switch off power when pdn_req is asserted.
	RegisterCpuctrlFieldPcrEnumPcr_1 RegisterCpuctrlFieldPcrEnumType = true

	RegisterCpuctrlFieldPcrShift = 0
	RegisterCpuctrlFieldPcrMask  = 0x1
)

// GetPcr Power Control PCR must not change from power-down request (pdn_req) assertion until the target subsystem is completely powered up
func (r *RegisterCpuctrlType) GetPcr() RegisterCpuctrlFieldPcrEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpuctrlFieldPcrMask) != 0
}

// SetPcr Power Control PCR must not change from power-down request (pdn_req) assertion until the target subsystem is completely powered up
func (r *RegisterCpuctrlType) SetPcr(value RegisterCpuctrlFieldPcrEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpuctrlFieldPcrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpuctrlFieldPcrMask)
	}
}

// RegisterCpupupscrType PGC CPU Power Up Sequence Control Register
type RegisterCpupupscrType uint32

func (r *RegisterCpupupscrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpupupscrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpupupscrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpupupscrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpupupscrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpupupscrFieldSwShift = 0
	RegisterCpupupscrFieldSwMask  = 0x3f
)

// GetSw There are two different silicon revisions: 1
func (r *RegisterCpupupscrType) GetSw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpupupscrFieldSwMask) >> RegisterCpupupscrFieldSwShift)
}

// SetSw There are two different silicon revisions: 1
func (r *RegisterCpupupscrType) SetSw(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpupupscrFieldSwMask)|(uint32(value)<<RegisterCpupupscrFieldSwShift))
}

const (
	RegisterCpupupscrFieldSw2isoShift = 8
	RegisterCpupupscrFieldSw2isoMask  = 0x3f00
)

// GetSw2iso There are two different silicon revisions: 1
func (r *RegisterCpupupscrType) GetSw2iso() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpupupscrFieldSw2isoMask) >> RegisterCpupupscrFieldSw2isoShift)
}

// SetSw2iso There are two different silicon revisions: 1
func (r *RegisterCpupupscrType) SetSw2iso(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpupupscrFieldSw2isoMask)|(uint32(value)<<RegisterCpupupscrFieldSw2isoShift))
}

// RegisterCpupdnscrType PGC CPU Pull Down Sequence Control Register
type RegisterCpupdnscrType uint32

func (r *RegisterCpupdnscrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpupdnscrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpupdnscrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpupdnscrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpupdnscrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpupdnscrFieldIsoShift = 0
	RegisterCpupdnscrFieldIsoMask  = 0x3f
)

// GetIso After a power-down request (pdn_req assertion), the PGC waits a number of 32k clocks equal to the value of ISO before asserting isolation
func (r *RegisterCpupdnscrType) GetIso() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpupdnscrFieldIsoMask) >> RegisterCpupdnscrFieldIsoShift)
}

// SetIso After a power-down request (pdn_req assertion), the PGC waits a number of 32k clocks equal to the value of ISO before asserting isolation
func (r *RegisterCpupdnscrType) SetIso(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpupdnscrFieldIsoMask)|(uint32(value)<<RegisterCpupdnscrFieldIsoShift))
}

const (
	RegisterCpupdnscrFieldIso2swShift = 8
	RegisterCpupdnscrFieldIso2swMask  = 0x3f00
)

// GetIso2sw After asserting isolation, the PGC waits a number of 32k clocks equal to the value of ISO2SW before negating
func (r *RegisterCpupdnscrType) GetIso2sw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpupdnscrFieldIso2swMask) >> RegisterCpupdnscrFieldIso2swShift)
}

// SetIso2sw After asserting isolation, the PGC waits a number of 32k clocks equal to the value of ISO2SW before negating
func (r *RegisterCpupdnscrType) SetIso2sw(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpupdnscrFieldIso2swMask)|(uint32(value)<<RegisterCpupdnscrFieldIso2swShift))
}

// RegisterCpusrType PGC CPU Power Gating Controller Status Register
type RegisterCpusrType uint32

func (r *RegisterCpusrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpusrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpusrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpusrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpusrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCpusrFieldPsrEnumType bool

const (
	// RegisterCpusrFieldPsrEnumPsr_0 The target subsystem was not powered down for the previous power-down request.
	RegisterCpusrFieldPsrEnumPsr_0 RegisterCpusrFieldPsrEnumType = false

	// RegisterCpusrFieldPsrEnumPsr_1 The target subsystem was powered down for the previous power-down request.
	RegisterCpusrFieldPsrEnumPsr_1 RegisterCpusrFieldPsrEnumType = true

	RegisterCpusrFieldPsrShift = 0
	RegisterCpusrFieldPsrMask  = 0x1
)

// GetPsr Power status
func (r *RegisterCpusrType) GetPsr() RegisterCpusrFieldPsrEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpusrFieldPsrMask) != 0
}

// SetPsr Power status
func (r *RegisterCpusrType) SetPsr(value RegisterCpusrFieldPsrEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpusrFieldPsrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpusrFieldPsrMask)
	}
}
