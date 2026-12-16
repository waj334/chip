//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package flexram

import (
	"unsafe"
	"volatile"
)

var (
	Flexram = (*_flexram)(unsafe.Pointer(uintptr(0x400b0000)))
)

type _flexram struct {
	Tcmctrl   RegisterTcmctrlType
	_         [12]byte
	Intstatus RegisterIntstatusType
	Intstaten RegisterIntstatenType
	Intsigen  RegisterIntsigenType
}

// RegisterTcmctrlType TCM CRTL Register
type RegisterTcmctrlType uint32

func (r *RegisterTcmctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTcmctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTcmctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTcmctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTcmctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTcmctrlFieldTcm_wwait_enEnumType bool

const (
	// RegisterTcmctrlFieldTcmwwaitenEnumTcm_wwait_en_0 TCM write fast mode: Write RAM accesses are expected to be finished in 1-cycle.
	RegisterTcmctrlFieldTcmwwaitenEnumTcm_wwait_en_0 RegisterTcmctrlFieldTcm_wwait_enEnumType = false

	// RegisterTcmctrlFieldTcmwwaitenEnumTcm_wwait_en_1 TCM write wait mode: Write RAM accesses are expected to be finished in 2-cycles.
	RegisterTcmctrlFieldTcmwwaitenEnumTcm_wwait_en_1 RegisterTcmctrlFieldTcm_wwait_enEnumType = true

	RegisterTcmctrlFieldTcmwwaitenShift = 0
	RegisterTcmctrlFieldTcmwwaitenMask  = 0x1
)

// GetTcmwwaiten TCM Write Wait Mode Enable
func (r *RegisterTcmctrlType) GetTcmwwaiten() RegisterTcmctrlFieldTcm_wwait_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcmctrlFieldTcmwwaitenMask) != 0
}

// SetTcmwwaiten TCM Write Wait Mode Enable
func (r *RegisterTcmctrlType) SetTcmwwaiten(value RegisterTcmctrlFieldTcm_wwait_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTcmctrlFieldTcmwwaitenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTcmctrlFieldTcmwwaitenMask)
	}
}

type RegisterTcmctrlFieldTcm_rwait_enEnumType bool

const (
	// RegisterTcmctrlFieldTcmrwaitenEnumTcm_rwait_en_0 TCM read fast mode: Read RAM accesses are expected to be finished in 1-cycle.
	RegisterTcmctrlFieldTcmrwaitenEnumTcm_rwait_en_0 RegisterTcmctrlFieldTcm_rwait_enEnumType = false

	// RegisterTcmctrlFieldTcmrwaitenEnumTcm_rwait_en_1 TCM read wait mode: Read RAM accesses are expected to be finished in 2-cycles.
	RegisterTcmctrlFieldTcmrwaitenEnumTcm_rwait_en_1 RegisterTcmctrlFieldTcm_rwait_enEnumType = true

	RegisterTcmctrlFieldTcmrwaitenShift = 1
	RegisterTcmctrlFieldTcmrwaitenMask  = 0x2
)

// GetTcmrwaiten TCM Read Wait Mode Enable
func (r *RegisterTcmctrlType) GetTcmrwaiten() RegisterTcmctrlFieldTcm_rwait_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcmctrlFieldTcmrwaitenMask) != 0
}

// SetTcmrwaiten TCM Read Wait Mode Enable
func (r *RegisterTcmctrlType) SetTcmrwaiten(value RegisterTcmctrlFieldTcm_rwait_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTcmctrlFieldTcmrwaitenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTcmctrlFieldTcmrwaitenMask)
	}
}

const (
	RegisterTcmctrlFieldForceclkonShift = 2
	RegisterTcmctrlFieldForceclkonMask  = 0x4
)

// GetForceclkon Force RAM Clock Always On
func (r *RegisterTcmctrlType) GetForceclkon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcmctrlFieldForceclkonMask) != 0
}

// SetForceclkon Force RAM Clock Always On
func (r *RegisterTcmctrlType) SetForceclkon(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTcmctrlFieldForceclkonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTcmctrlFieldForceclkonMask)
	}
}

// RegisterIntstatusType Interrupt Status Register
type RegisterIntstatusType uint32

func (r *RegisterIntstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntstatusType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntstatusType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIntstatusFieldItcm_err_statusEnumType bool

const (
	// RegisterIntstatusFieldItcmerrstatusEnumItcm_err_status_0 ITCM access error does not happen
	RegisterIntstatusFieldItcmerrstatusEnumItcm_err_status_0 RegisterIntstatusFieldItcm_err_statusEnumType = false

	// RegisterIntstatusFieldItcmerrstatusEnumItcm_err_status_1 ITCM access error happens.
	RegisterIntstatusFieldItcmerrstatusEnumItcm_err_status_1 RegisterIntstatusFieldItcm_err_statusEnumType = true

	RegisterIntstatusFieldItcmerrstatusShift = 3
	RegisterIntstatusFieldItcmerrstatusMask  = 0x8
)

// GetItcmerrstatus ITCM Access Error Status
func (r *RegisterIntstatusType) GetItcmerrstatus() RegisterIntstatusFieldItcm_err_statusEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldItcmerrstatusMask) != 0
}

// ClearItcmerrstatus ITCM Access Error Status
//
// ClearItcmerrstatus clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntstatusType) ClearItcmerrstatus() {
	volatile.StoreUint32((*uint32)(r), RegisterIntstatusFieldItcmerrstatusMask)
}

type RegisterIntstatusFieldDtcm_err_statusEnumType bool

const (
	// RegisterIntstatusFieldDtcmerrstatusEnumDtcm_err_status_0 DTCM access error does not happen
	RegisterIntstatusFieldDtcmerrstatusEnumDtcm_err_status_0 RegisterIntstatusFieldDtcm_err_statusEnumType = false

	// RegisterIntstatusFieldDtcmerrstatusEnumDtcm_err_status_1 DTCM access error happens.
	RegisterIntstatusFieldDtcmerrstatusEnumDtcm_err_status_1 RegisterIntstatusFieldDtcm_err_statusEnumType = true

	RegisterIntstatusFieldDtcmerrstatusShift = 4
	RegisterIntstatusFieldDtcmerrstatusMask  = 0x10
)

// GetDtcmerrstatus DTCM Access Error Status
func (r *RegisterIntstatusType) GetDtcmerrstatus() RegisterIntstatusFieldDtcm_err_statusEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldDtcmerrstatusMask) != 0
}

// ClearDtcmerrstatus DTCM Access Error Status
//
// ClearDtcmerrstatus clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntstatusType) ClearDtcmerrstatus() {
	volatile.StoreUint32((*uint32)(r), RegisterIntstatusFieldDtcmerrstatusMask)
}

type RegisterIntstatusFieldOcram_err_statusEnumType bool

const (
	// RegisterIntstatusFieldOcramerrstatusEnumOcram_err_status_0 OCRAM access error does not happen
	RegisterIntstatusFieldOcramerrstatusEnumOcram_err_status_0 RegisterIntstatusFieldOcram_err_statusEnumType = false

	// RegisterIntstatusFieldOcramerrstatusEnumOcram_err_status_1 OCRAM access error happens.
	RegisterIntstatusFieldOcramerrstatusEnumOcram_err_status_1 RegisterIntstatusFieldOcram_err_statusEnumType = true

	RegisterIntstatusFieldOcramerrstatusShift = 5
	RegisterIntstatusFieldOcramerrstatusMask  = 0x20
)

// GetOcramerrstatus OCRAM Access Error Status
func (r *RegisterIntstatusType) GetOcramerrstatus() RegisterIntstatusFieldOcram_err_statusEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldOcramerrstatusMask) != 0
}

// ClearOcramerrstatus OCRAM Access Error Status
//
// ClearOcramerrstatus clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntstatusType) ClearOcramerrstatus() {
	volatile.StoreUint32((*uint32)(r), RegisterIntstatusFieldOcramerrstatusMask)
}

// RegisterIntstatenType Interrupt Status Enable Register
type RegisterIntstatenType uint32

func (r *RegisterIntstatenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntstatenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntstatenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntstatenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntstatenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIntstatenFieldItcm_err_stat_enEnumType bool

const (
	// RegisterIntstatenFieldItcmerrstatenEnumItcm_err_stat_en_0 Masked
	RegisterIntstatenFieldItcmerrstatenEnumItcm_err_stat_en_0 RegisterIntstatenFieldItcm_err_stat_enEnumType = false

	// RegisterIntstatenFieldItcmerrstatenEnumItcm_err_stat_en_1 Enabled
	RegisterIntstatenFieldItcmerrstatenEnumItcm_err_stat_en_1 RegisterIntstatenFieldItcm_err_stat_enEnumType = true

	RegisterIntstatenFieldItcmerrstatenShift = 3
	RegisterIntstatenFieldItcmerrstatenMask  = 0x8
)

// GetItcmerrstaten ITCM Access Error Status Enable
func (r *RegisterIntstatenType) GetItcmerrstaten() RegisterIntstatenFieldItcm_err_stat_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatenFieldItcmerrstatenMask) != 0
}

// SetItcmerrstaten ITCM Access Error Status Enable
func (r *RegisterIntstatenType) SetItcmerrstaten(value RegisterIntstatenFieldItcm_err_stat_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntstatenFieldItcmerrstatenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntstatenFieldItcmerrstatenMask)
	}
}

type RegisterIntstatenFieldDtcm_err_stat_enEnumType bool

const (
	// RegisterIntstatenFieldDtcmerrstatenEnumDtcm_err_stat_en_0 Masked
	RegisterIntstatenFieldDtcmerrstatenEnumDtcm_err_stat_en_0 RegisterIntstatenFieldDtcm_err_stat_enEnumType = false

	// RegisterIntstatenFieldDtcmerrstatenEnumDtcm_err_stat_en_1 Enabled
	RegisterIntstatenFieldDtcmerrstatenEnumDtcm_err_stat_en_1 RegisterIntstatenFieldDtcm_err_stat_enEnumType = true

	RegisterIntstatenFieldDtcmerrstatenShift = 4
	RegisterIntstatenFieldDtcmerrstatenMask  = 0x10
)

// GetDtcmerrstaten DTCM Access Error Status Enable
func (r *RegisterIntstatenType) GetDtcmerrstaten() RegisterIntstatenFieldDtcm_err_stat_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatenFieldDtcmerrstatenMask) != 0
}

// SetDtcmerrstaten DTCM Access Error Status Enable
func (r *RegisterIntstatenType) SetDtcmerrstaten(value RegisterIntstatenFieldDtcm_err_stat_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntstatenFieldDtcmerrstatenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntstatenFieldDtcmerrstatenMask)
	}
}

type RegisterIntstatenFieldOcram_err_stat_enEnumType bool

const (
	// RegisterIntstatenFieldOcramerrstatenEnumOcram_err_stat_en_0 Masked
	RegisterIntstatenFieldOcramerrstatenEnumOcram_err_stat_en_0 RegisterIntstatenFieldOcram_err_stat_enEnumType = false

	// RegisterIntstatenFieldOcramerrstatenEnumOcram_err_stat_en_1 Enabled
	RegisterIntstatenFieldOcramerrstatenEnumOcram_err_stat_en_1 RegisterIntstatenFieldOcram_err_stat_enEnumType = true

	RegisterIntstatenFieldOcramerrstatenShift = 5
	RegisterIntstatenFieldOcramerrstatenMask  = 0x20
)

// GetOcramerrstaten OCRAM Access Error Status Enable
func (r *RegisterIntstatenType) GetOcramerrstaten() RegisterIntstatenFieldOcram_err_stat_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatenFieldOcramerrstatenMask) != 0
}

// SetOcramerrstaten OCRAM Access Error Status Enable
func (r *RegisterIntstatenType) SetOcramerrstaten(value RegisterIntstatenFieldOcram_err_stat_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntstatenFieldOcramerrstatenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntstatenFieldOcramerrstatenMask)
	}
}

// RegisterIntsigenType Interrupt Enable Register
type RegisterIntsigenType uint32

func (r *RegisterIntsigenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntsigenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntsigenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntsigenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntsigenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIntsigenFieldItcm_err_sig_enEnumType bool

const (
	// RegisterIntsigenFieldItcmerrsigenEnumItcm_err_sig_en_0 Masked
	RegisterIntsigenFieldItcmerrsigenEnumItcm_err_sig_en_0 RegisterIntsigenFieldItcm_err_sig_enEnumType = false

	// RegisterIntsigenFieldItcmerrsigenEnumItcm_err_sig_en_1 Enabled
	RegisterIntsigenFieldItcmerrsigenEnumItcm_err_sig_en_1 RegisterIntsigenFieldItcm_err_sig_enEnumType = true

	RegisterIntsigenFieldItcmerrsigenShift = 3
	RegisterIntsigenFieldItcmerrsigenMask  = 0x8
)

// GetItcmerrsigen ITCM Access Error Interrupt Enable
func (r *RegisterIntsigenType) GetItcmerrsigen() RegisterIntsigenFieldItcm_err_sig_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsigenFieldItcmerrsigenMask) != 0
}

// SetItcmerrsigen ITCM Access Error Interrupt Enable
func (r *RegisterIntsigenType) SetItcmerrsigen(value RegisterIntsigenFieldItcm_err_sig_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntsigenFieldItcmerrsigenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntsigenFieldItcmerrsigenMask)
	}
}

type RegisterIntsigenFieldDtcm_err_sig_enEnumType bool

const (
	// RegisterIntsigenFieldDtcmerrsigenEnumDtcm_err_sig_en_0 Masked
	RegisterIntsigenFieldDtcmerrsigenEnumDtcm_err_sig_en_0 RegisterIntsigenFieldDtcm_err_sig_enEnumType = false

	// RegisterIntsigenFieldDtcmerrsigenEnumDtcm_err_sig_en_1 Enabled
	RegisterIntsigenFieldDtcmerrsigenEnumDtcm_err_sig_en_1 RegisterIntsigenFieldDtcm_err_sig_enEnumType = true

	RegisterIntsigenFieldDtcmerrsigenShift = 4
	RegisterIntsigenFieldDtcmerrsigenMask  = 0x10
)

// GetDtcmerrsigen DTCM Access Error Interrupt Enable
func (r *RegisterIntsigenType) GetDtcmerrsigen() RegisterIntsigenFieldDtcm_err_sig_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsigenFieldDtcmerrsigenMask) != 0
}

// SetDtcmerrsigen DTCM Access Error Interrupt Enable
func (r *RegisterIntsigenType) SetDtcmerrsigen(value RegisterIntsigenFieldDtcm_err_sig_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntsigenFieldDtcmerrsigenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntsigenFieldDtcmerrsigenMask)
	}
}

type RegisterIntsigenFieldOcram_err_sig_enEnumType bool

const (
	// RegisterIntsigenFieldOcramerrsigenEnumOcram_err_sig_en_0 Masked
	RegisterIntsigenFieldOcramerrsigenEnumOcram_err_sig_en_0 RegisterIntsigenFieldOcram_err_sig_enEnumType = false

	// RegisterIntsigenFieldOcramerrsigenEnumOcram_err_sig_en_1 Enabled
	RegisterIntsigenFieldOcramerrsigenEnumOcram_err_sig_en_1 RegisterIntsigenFieldOcram_err_sig_enEnumType = true

	RegisterIntsigenFieldOcramerrsigenShift = 5
	RegisterIntsigenFieldOcramerrsigenMask  = 0x20
)

// GetOcramerrsigen OCRAM Access Error Interrupt Enable
func (r *RegisterIntsigenType) GetOcramerrsigen() RegisterIntsigenFieldOcram_err_sig_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsigenFieldOcramerrsigenMask) != 0
}

// SetOcramerrsigen OCRAM Access Error Interrupt Enable
func (r *RegisterIntsigenType) SetOcramerrsigen(value RegisterIntsigenFieldOcram_err_sig_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntsigenFieldOcramerrsigenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntsigenFieldOcramerrsigenMask)
	}
}
