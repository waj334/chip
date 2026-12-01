//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package rstc

import (
	"unsafe"
	"volatile"
)

var (
	Rstc = (*_rstc)(unsafe.Pointer(uintptr(0x40000c00)))
)

type _rstc struct {
	Rcause   RegisterRcauseType
	_        [1]byte
	Bkupexit RegisterBkupexitType
}

// RegisterRcauseType Reset Cause
type RegisterRcauseType uint8

func (r *RegisterRcauseType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterRcauseType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterRcauseType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterRcauseType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterRcauseType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterRcauseFieldPorShift = 0
	RegisterRcauseFieldPorMask  = 0x1
)

// GetPor Power On Reset
func (r *RegisterRcauseType) GetPor() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterRcauseFieldPorMask) != 0
}

const (
	RegisterRcauseFieldBodcoreShift = 1
	RegisterRcauseFieldBodcoreMask  = 0x2
)

// GetBodcore Brown Out CORE Detector Reset
func (r *RegisterRcauseType) GetBodcore() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterRcauseFieldBodcoreMask) != 0
}

const (
	RegisterRcauseFieldBodvddShift = 2
	RegisterRcauseFieldBodvddMask  = 0x4
)

// GetBodvdd Brown Out VDD Detector Reset
func (r *RegisterRcauseType) GetBodvdd() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterRcauseFieldBodvddMask) != 0
}

const (
	RegisterRcauseFieldNvmShift = 3
	RegisterRcauseFieldNvmMask  = 0x8
)

// GetNvm NVM Reset
func (r *RegisterRcauseType) GetNvm() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterRcauseFieldNvmMask) != 0
}

const (
	RegisterRcauseFieldExtShift = 4
	RegisterRcauseFieldExtMask  = 0x10
)

// GetExt External Reset
func (r *RegisterRcauseType) GetExt() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterRcauseFieldExtMask) != 0
}

const (
	RegisterRcauseFieldWdtShift = 5
	RegisterRcauseFieldWdtMask  = 0x20
)

// GetWdt Watchdog Reset
func (r *RegisterRcauseType) GetWdt() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterRcauseFieldWdtMask) != 0
}

const (
	RegisterRcauseFieldSystShift = 6
	RegisterRcauseFieldSystMask  = 0x40
)

// GetSyst System Reset Request
func (r *RegisterRcauseType) GetSyst() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterRcauseFieldSystMask) != 0
}

const (
	RegisterRcauseFieldBackupShift = 7
	RegisterRcauseFieldBackupMask  = 0x80
)

// GetBackup Backup Reset
func (r *RegisterRcauseType) GetBackup() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterRcauseFieldBackupMask) != 0
}

// RegisterBkupexitType Backup Exit Source
type RegisterBkupexitType uint8

func (r *RegisterBkupexitType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterBkupexitType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterBkupexitType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterBkupexitType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterBkupexitType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterBkupexitFieldRtcShift = 1
	RegisterBkupexitFieldRtcMask  = 0x2
)

// GetRtc Real Timer Counter Interrupt
func (r *RegisterBkupexitType) GetRtc() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterBkupexitFieldRtcMask) != 0
}

const (
	RegisterBkupexitFieldBbpsShift = 2
	RegisterBkupexitFieldBbpsMask  = 0x4
)

// GetBbps Battery Backup Power Switch
func (r *RegisterBkupexitType) GetBbps() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterBkupexitFieldBbpsMask) != 0
}

const (
	RegisterBkupexitFieldHibShift = 7
	RegisterBkupexitFieldHibMask  = 0x80
)

// GetHib Hibernate
func (r *RegisterBkupexitType) GetHib() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterBkupexitFieldHibMask) != 0
}
