//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package trng

import (
	"unsafe"
	"volatile"
)

var (
	Trng = (*_trng)(unsafe.Pointer(uintptr(0x400cc000)))
)

type _trng struct {
	Mctl      RegisterMctlType
	Scmisc    RegisterScmiscType
	Pkrrng    RegisterPkrrngType
	Pkrmax    RegisterPkrmaxType
	Sdctl     RegisterSdctlType
	Sblim     RegisterSblimType
	Frqmin    RegisterFrqminType
	Frqcnt    RegisterFrqcntType
	Scmc      RegisterScmcType
	Scr1c     RegisterScr1cType
	Scr2c     RegisterScr2cType
	Scr3c     RegisterScr3cType
	Scr4c     RegisterScr4cType
	Scr5c     RegisterScr5cType
	Scr6pc    RegisterScr6pcType
	Status    RegisterStatusType
	Ent       [16]RegisterEntType
	Pkrcnt10  RegisterPkrcnt10Type
	Pkrcnt32  RegisterPkrcnt32Type
	Pkrcnt54  RegisterPkrcnt54Type
	Pkrcnt76  RegisterPkrcnt76Type
	Pkrcnt98  RegisterPkrcnt98Type
	Pkrcntba  RegisterPkrcntbaType
	Pkrcntdc  RegisterPkrcntdcType
	Pkrcntfe  RegisterPkrcntfeType
	Seccfg    RegisterSeccfgType
	Intctrl   RegisterIntctrlType
	Intmask   RegisterIntmaskType
	Intstatus RegisterIntstatusType
	_         [64]byte
	Vid1      RegisterVid1Type
	Vid2      RegisterVid2Type
}

func (p *_trng) Pkrsq() *RegisterPkrsqType {
	return (*RegisterPkrsqType)(unsafe.Add(unsafe.Pointer(p), 0xc))
}

func (p *_trng) Totsam() *RegisterTotsamType {
	return (*RegisterTotsamType)(unsafe.Add(unsafe.Pointer(p), 0x14))
}

func (p *_trng) Frqmax() *RegisterFrqmaxType {
	return (*RegisterFrqmaxType)(unsafe.Add(unsafe.Pointer(p), 0x1c))
}

func (p *_trng) Scml() *RegisterScmlType {
	return (*RegisterScmlType)(unsafe.Add(unsafe.Pointer(p), 0x20))
}

func (p *_trng) Scr1l() *RegisterScr1lType {
	return (*RegisterScr1lType)(unsafe.Add(unsafe.Pointer(p), 0x24))
}

func (p *_trng) Scr2l() *RegisterScr2lType {
	return (*RegisterScr2lType)(unsafe.Add(unsafe.Pointer(p), 0x28))
}

func (p *_trng) Scr3l() *RegisterScr3lType {
	return (*RegisterScr3lType)(unsafe.Add(unsafe.Pointer(p), 0x2c))
}

func (p *_trng) Scr4l() *RegisterScr4lType {
	return (*RegisterScr4lType)(unsafe.Add(unsafe.Pointer(p), 0x30))
}

func (p *_trng) Scr5l() *RegisterScr5lType {
	return (*RegisterScr5lType)(unsafe.Add(unsafe.Pointer(p), 0x34))
}

func (p *_trng) Scr6pl() *RegisterScr6plType {
	return (*RegisterScr6plType)(unsafe.Add(unsafe.Pointer(p), 0x38))
}

// RegisterMctlType Miscellaneous Control Register
type RegisterMctlType uint32

func (r *RegisterMctlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMctlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterMctlType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1408f)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterMctlType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1408f)&^mask)
}

func (r *RegisterMctlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterMctlFieldSamp_modeEnumType uint8

const (
	// RegisterMctlFieldSampmodeEnumSamp_mode_0 use Von Neumann data into both Entropy shifter and Statistical Checker
	RegisterMctlFieldSampmodeEnumSamp_mode_0 RegisterMctlFieldSamp_modeEnumType = 0x0

	// RegisterMctlFieldSampmodeEnumSamp_mode_1 use raw data into both Entropy shifter and Statistical Checker
	RegisterMctlFieldSampmodeEnumSamp_mode_1 RegisterMctlFieldSamp_modeEnumType = 0x1

	// RegisterMctlFieldSampmodeEnumSamp_mode_2 use Von Neumann data into Entropy shifter. Use raw data into Statistical Checker
	RegisterMctlFieldSampmodeEnumSamp_mode_2 RegisterMctlFieldSamp_modeEnumType = 0x2

	// RegisterMctlFieldSampmodeEnumSamp_mode_3 undefined/reserved.
	RegisterMctlFieldSampmodeEnumSamp_mode_3 RegisterMctlFieldSamp_modeEnumType = 0x3

	RegisterMctlFieldSampmodeShift = 0
	RegisterMctlFieldSampmodeMask  = 0x3
)

// GetSampmode Sample Mode
func (r *RegisterMctlType) GetSampmode() RegisterMctlFieldSamp_modeEnumType {
	return RegisterMctlFieldSamp_modeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMctlFieldSampmodeMask) >> RegisterMctlFieldSampmodeShift)
}

// SetSampmode Sample Mode
func (r *RegisterMctlType) SetSampmode(value RegisterMctlFieldSamp_modeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1408c)|(uint32(value)<<RegisterMctlFieldSampmodeShift))
}

type RegisterMctlFieldOsc_divEnumType uint8

const (
	// RegisterMctlFieldOscdivEnumOsc_div_0 use ring oscillator with no divide
	RegisterMctlFieldOscdivEnumOsc_div_0 RegisterMctlFieldOsc_divEnumType = 0x0

	// RegisterMctlFieldOscdivEnumOsc_div_1 use ring oscillator divided-by-2
	RegisterMctlFieldOscdivEnumOsc_div_1 RegisterMctlFieldOsc_divEnumType = 0x1

	// RegisterMctlFieldOscdivEnumOsc_div_2 use ring oscillator divided-by-4
	RegisterMctlFieldOscdivEnumOsc_div_2 RegisterMctlFieldOsc_divEnumType = 0x2

	// RegisterMctlFieldOscdivEnumOsc_div_3 use ring oscillator divided-by-8
	RegisterMctlFieldOscdivEnumOsc_div_3 RegisterMctlFieldOsc_divEnumType = 0x3

	RegisterMctlFieldOscdivShift = 2
	RegisterMctlFieldOscdivMask  = 0xc
)

// GetOscdiv Oscillator Divide
func (r *RegisterMctlType) GetOscdiv() RegisterMctlFieldOsc_divEnumType {
	return RegisterMctlFieldOsc_divEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMctlFieldOscdivMask) >> RegisterMctlFieldOscdivShift)
}

// SetOscdiv Oscillator Divide
func (r *RegisterMctlType) SetOscdiv(value RegisterMctlFieldOsc_divEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x14083)|(uint32(value)<<RegisterMctlFieldOscdivShift))
}

const (
	RegisterMctlFieldUnused4Shift = 4
	RegisterMctlFieldUnused4Mask  = 0x10
)

// GetUnused4 This bit is unused. Always reads zero.
func (r *RegisterMctlType) GetUnused4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMctlFieldUnused4Mask) != 0
}

const (
	RegisterMctlFieldUnused5Shift = 5
	RegisterMctlFieldUnused5Mask  = 0x20
)

// GetUnused5 This bit is unused. Always reads zero.
func (r *RegisterMctlType) GetUnused5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMctlFieldUnused5Mask) != 0
}

const (
	RegisterMctlFieldRstdefShift = 6
	RegisterMctlFieldRstdefMask  = 0x40
)

// SetRstdef Reset Defaults
func (r *RegisterMctlType) SetRstdef(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1408f)|RegisterMctlFieldRstdefMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1408f)&^RegisterMctlFieldRstdefMask)
	}
}

const (
	RegisterMctlFieldForsclkShift = 7
	RegisterMctlFieldForsclkMask  = 0x80
)

// GetForsclk Force System Clock
func (r *RegisterMctlType) GetForsclk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMctlFieldForsclkMask) != 0
}

// SetForsclk Force System Clock
func (r *RegisterMctlType) SetForsclk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1400f)|RegisterMctlFieldForsclkMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1400f)&^RegisterMctlFieldForsclkMask)
	}
}

const (
	RegisterMctlFieldFctfailShift = 8
	RegisterMctlFieldFctfailMask  = 0x100
)

// GetFctfail Read only: Frequency Count Fail
func (r *RegisterMctlType) GetFctfail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMctlFieldFctfailMask) != 0
}

const (
	RegisterMctlFieldFctvalShift = 9
	RegisterMctlFieldFctvalMask  = 0x200
)

// GetFctval Read only: Frequency Count Valid. Indicates that a valid frequency count may be read from FRQCNT.
func (r *RegisterMctlType) GetFctval() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMctlFieldFctvalMask) != 0
}

const (
	RegisterMctlFieldEntvalShift = 10
	RegisterMctlFieldEntvalMask  = 0x400
)

// GetEntval Read only: Entropy Valid
func (r *RegisterMctlType) GetEntval() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMctlFieldEntvalMask) != 0
}

const (
	RegisterMctlFieldTstoutShift = 11
	RegisterMctlFieldTstoutMask  = 0x800
)

// GetTstout Read only: Test point inside ring oscillator.
func (r *RegisterMctlType) GetTstout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMctlFieldTstoutMask) != 0
}

const (
	RegisterMctlFieldErrShift = 12
	RegisterMctlFieldErrMask  = 0x1000
)

// GetErr Read: Error status
func (r *RegisterMctlType) GetErr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMctlFieldErrMask) != 0
}

// ClearErr Read: Error status
//
// ClearErr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMctlType) ClearErr() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1408f)|RegisterMctlFieldErrMask)
}

const (
	RegisterMctlFieldTstopokShift = 13
	RegisterMctlFieldTstopokMask  = 0x2000
)

// GetTstopok TRNG_OK_TO_STOP
func (r *RegisterMctlType) GetTstopok() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMctlFieldTstopokMask) != 0
}

const (
	RegisterMctlFieldLruncontShift = 14
	RegisterMctlFieldLruncontMask  = 0x4000
)

// GetLruncont Long run count continues between entropy generations
func (r *RegisterMctlType) GetLruncont() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMctlFieldLruncontMask) != 0
}

// SetLruncont Long run count continues between entropy generations
func (r *RegisterMctlType) SetLruncont(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1008f)|RegisterMctlFieldLruncontMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1008f)&^RegisterMctlFieldLruncontMask)
	}
}

const (
	RegisterMctlFieldPrgmShift = 16
	RegisterMctlFieldPrgmMask  = 0x10000
)

// GetPrgm Programming Mode Select
func (r *RegisterMctlType) GetPrgm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMctlFieldPrgmMask) != 0
}

// SetPrgm Programming Mode Select
func (r *RegisterMctlType) SetPrgm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x408f)|RegisterMctlFieldPrgmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x408f)&^RegisterMctlFieldPrgmMask)
	}
}

// RegisterScmiscType Statistical Check Miscellaneous Register
type RegisterScmiscType uint32

func (r *RegisterScmiscType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScmiscType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScmiscType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScmiscType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScmiscType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScmiscFieldLrunmaxShift = 0
	RegisterScmiscFieldLrunmaxMask  = 0xff
)

// GetLrunmax LONG RUN MAX LIMIT
func (r *RegisterScmiscType) GetLrunmax() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterScmiscFieldLrunmaxMask) >> RegisterScmiscFieldLrunmaxShift)
}

// SetLrunmax LONG RUN MAX LIMIT
func (r *RegisterScmiscType) SetLrunmax(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScmiscFieldLrunmaxMask)|(uint32(value)<<RegisterScmiscFieldLrunmaxShift))
}

const (
	RegisterScmiscFieldRtyctShift = 16
	RegisterScmiscFieldRtyctMask  = 0xf0000
)

// GetRtyct RETRY COUNT
func (r *RegisterScmiscType) GetRtyct() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterScmiscFieldRtyctMask) >> RegisterScmiscFieldRtyctShift)
}

// SetRtyct RETRY COUNT
func (r *RegisterScmiscType) SetRtyct(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScmiscFieldRtyctMask)|(uint32(value)<<RegisterScmiscFieldRtyctShift))
}

// RegisterPkrrngType Poker Range Register
type RegisterPkrrngType uint32

func (r *RegisterPkrrngType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPkrrngType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPkrrngType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPkrrngType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPkrrngType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPkrrngFieldPkrrngShift = 0
	RegisterPkrrngFieldPkrrngMask  = 0xffff
)

// GetPkrrng Poker Range
func (r *RegisterPkrrngType) GetPkrrng() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPkrrngFieldPkrrngMask) >> RegisterPkrrngFieldPkrrngShift)
}

// SetPkrrng Poker Range
func (r *RegisterPkrrngType) SetPkrrng(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPkrrngFieldPkrrngMask)|(uint32(value)<<RegisterPkrrngFieldPkrrngShift))
}

// RegisterPkrmaxType Poker Maximum Limit Register
type RegisterPkrmaxType uint32

func (r *RegisterPkrmaxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPkrmaxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPkrmaxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPkrmaxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPkrmaxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPkrmaxFieldPkrmaxShift = 0
	RegisterPkrmaxFieldPkrmaxMask  = 0xffffff
)

// GetPkrmax Poker Maximum Limit.
func (r *RegisterPkrmaxType) GetPkrmax() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPkrmaxFieldPkrmaxMask) >> RegisterPkrmaxFieldPkrmaxShift)
}

// SetPkrmax Poker Maximum Limit.
func (r *RegisterPkrmaxType) SetPkrmax(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPkrmaxFieldPkrmaxMask)|(uint32(value)<<RegisterPkrmaxFieldPkrmaxShift))
}

// RegisterPkrsqType Poker Square Calculation Result Register
type RegisterPkrsqType uint32

func (r *RegisterPkrsqType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPkrsqType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPkrsqType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPkrsqType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPkrsqType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPkrsqFieldPkrsqShift = 0
	RegisterPkrsqFieldPkrsqMask  = 0xffffff
)

// GetPkrsq Poker Square Calculation Result.
func (r *RegisterPkrsqType) GetPkrsq() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPkrsqFieldPkrsqMask) >> RegisterPkrsqFieldPkrsqShift)
}

// RegisterSdctlType Seed Control Register
type RegisterSdctlType uint32

func (r *RegisterSdctlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSdctlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSdctlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSdctlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSdctlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSdctlFieldSampsizeShift = 0
	RegisterSdctlFieldSampsizeMask  = 0xffff
)

// GetSampsize Sample Size
func (r *RegisterSdctlType) GetSampsize() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSdctlFieldSampsizeMask) >> RegisterSdctlFieldSampsizeShift)
}

// SetSampsize Sample Size
func (r *RegisterSdctlType) SetSampsize(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdctlFieldSampsizeMask)|(uint32(value)<<RegisterSdctlFieldSampsizeShift))
}

const (
	RegisterSdctlFieldEntdlyShift = 16
	RegisterSdctlFieldEntdlyMask  = 0xffff0000
)

// GetEntdly Entropy Delay
func (r *RegisterSdctlType) GetEntdly() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSdctlFieldEntdlyMask) >> RegisterSdctlFieldEntdlyShift)
}

// SetEntdly Entropy Delay
func (r *RegisterSdctlType) SetEntdly(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdctlFieldEntdlyMask)|(uint32(value)<<RegisterSdctlFieldEntdlyShift))
}

// RegisterSblimType Sparse Bit Limit Register
type RegisterSblimType uint32

func (r *RegisterSblimType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSblimType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSblimType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSblimType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSblimType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSblimFieldSblimShift = 0
	RegisterSblimFieldSblimMask  = 0x3ff
)

// GetSblim Sparse Bit Limit
func (r *RegisterSblimType) GetSblim() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSblimFieldSblimMask) >> RegisterSblimFieldSblimShift)
}

// SetSblim Sparse Bit Limit
func (r *RegisterSblimType) SetSblim(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSblimFieldSblimMask)|(uint32(value)<<RegisterSblimFieldSblimShift))
}

// RegisterTotsamType Total Samples Register
type RegisterTotsamType uint32

func (r *RegisterTotsamType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTotsamType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTotsamType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTotsamType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTotsamType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTotsamFieldTotsamShift = 0
	RegisterTotsamFieldTotsamMask  = 0xfffff
)

// GetTotsam Total Samples
func (r *RegisterTotsamType) GetTotsam() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTotsamFieldTotsamMask) >> RegisterTotsamFieldTotsamShift)
}

// RegisterFrqminType Frequency Count Minimum Limit Register
type RegisterFrqminType uint32

func (r *RegisterFrqminType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFrqminType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFrqminType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFrqminType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFrqminType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFrqminFieldFrqminShift = 0
	RegisterFrqminFieldFrqminMask  = 0x3fffff
)

// GetFrqmin Frequency Count Minimum Limit
func (r *RegisterFrqminType) GetFrqmin() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterFrqminFieldFrqminMask) >> RegisterFrqminFieldFrqminShift)
}

// SetFrqmin Frequency Count Minimum Limit
func (r *RegisterFrqminType) SetFrqmin(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFrqminFieldFrqminMask)|(uint32(value)<<RegisterFrqminFieldFrqminShift))
}

// RegisterFrqcntType Frequency Count Register
type RegisterFrqcntType uint32

func (r *RegisterFrqcntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFrqcntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFrqcntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFrqcntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFrqcntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFrqcntFieldFrqctShift = 0
	RegisterFrqcntFieldFrqctMask  = 0x3fffff
)

// GetFrqct Frequency Count
func (r *RegisterFrqcntType) GetFrqct() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterFrqcntFieldFrqctMask) >> RegisterFrqcntFieldFrqctShift)
}

// RegisterFrqmaxType Frequency Count Maximum Limit Register
type RegisterFrqmaxType uint32

func (r *RegisterFrqmaxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFrqmaxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFrqmaxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFrqmaxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFrqmaxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFrqmaxFieldFrqmaxShift = 0
	RegisterFrqmaxFieldFrqmaxMask  = 0x3fffff
)

// GetFrqmax Frequency Counter Maximum Limit
func (r *RegisterFrqmaxType) GetFrqmax() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterFrqmaxFieldFrqmaxMask) >> RegisterFrqmaxFieldFrqmaxShift)
}

// SetFrqmax Frequency Counter Maximum Limit
func (r *RegisterFrqmaxType) SetFrqmax(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFrqmaxFieldFrqmaxMask)|(uint32(value)<<RegisterFrqmaxFieldFrqmaxShift))
}

// RegisterScmcType Statistical Check Monobit Count Register
type RegisterScmcType uint32

func (r *RegisterScmcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScmcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScmcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScmcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScmcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScmcFieldMonoctShift = 0
	RegisterScmcFieldMonoctMask  = 0xffff
)

// GetMonoct Monobit Count
func (r *RegisterScmcType) GetMonoct() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterScmcFieldMonoctMask) >> RegisterScmcFieldMonoctShift)
}

// RegisterScmlType Statistical Check Monobit Limit Register
type RegisterScmlType uint32

func (r *RegisterScmlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScmlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScmlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScmlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScmlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScmlFieldMonomaxShift = 0
	RegisterScmlFieldMonomaxMask  = 0xffff
)

// GetMonomax Monobit Maximum Limit
func (r *RegisterScmlType) GetMonomax() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterScmlFieldMonomaxMask) >> RegisterScmlFieldMonomaxShift)
}

// SetMonomax Monobit Maximum Limit
func (r *RegisterScmlType) SetMonomax(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScmlFieldMonomaxMask)|(uint32(value)<<RegisterScmlFieldMonomaxShift))
}

const (
	RegisterScmlFieldMonorngShift = 16
	RegisterScmlFieldMonorngMask  = 0xffff0000
)

// GetMonorng Monobit Range
func (r *RegisterScmlType) GetMonorng() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterScmlFieldMonorngMask) >> RegisterScmlFieldMonorngShift)
}

// SetMonorng Monobit Range
func (r *RegisterScmlType) SetMonorng(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScmlFieldMonorngMask)|(uint32(value)<<RegisterScmlFieldMonorngShift))
}

// RegisterScr1cType Statistical Check Run Length 1 Count Register
type RegisterScr1cType uint32

func (r *RegisterScr1cType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScr1cType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScr1cType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScr1cType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScr1cType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScr1cFieldR10ctShift = 0
	RegisterScr1cFieldR10ctMask  = 0x7fff
)

// GetR10ct Runs of Zero, Length 1 Count
func (r *RegisterScr1cType) GetR10ct() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterScr1cFieldR10ctMask) >> RegisterScr1cFieldR10ctShift)
}

const (
	RegisterScr1cFieldR11ctShift = 16
	RegisterScr1cFieldR11ctMask  = 0x7fff0000
)

// GetR11ct Runs of One, Length 1 Count
func (r *RegisterScr1cType) GetR11ct() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterScr1cFieldR11ctMask) >> RegisterScr1cFieldR11ctShift)
}

// RegisterScr1lType Statistical Check Run Length 1 Limit Register
type RegisterScr1lType uint32

func (r *RegisterScr1lType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScr1lType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScr1lType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScr1lType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScr1lType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScr1lFieldRun1maxShift = 0
	RegisterScr1lFieldRun1maxMask  = 0x7fff
)

// GetRun1max Run Length 1 Maximum Limit
func (r *RegisterScr1lType) GetRun1max() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterScr1lFieldRun1maxMask) >> RegisterScr1lFieldRun1maxShift)
}

// SetRun1max Run Length 1 Maximum Limit
func (r *RegisterScr1lType) SetRun1max(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScr1lFieldRun1maxMask)|(uint32(value)<<RegisterScr1lFieldRun1maxShift))
}

const (
	RegisterScr1lFieldRun1rngShift = 16
	RegisterScr1lFieldRun1rngMask  = 0x7fff0000
)

// GetRun1rng Run Length 1 Range
func (r *RegisterScr1lType) GetRun1rng() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterScr1lFieldRun1rngMask) >> RegisterScr1lFieldRun1rngShift)
}

// SetRun1rng Run Length 1 Range
func (r *RegisterScr1lType) SetRun1rng(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScr1lFieldRun1rngMask)|(uint32(value)<<RegisterScr1lFieldRun1rngShift))
}

// RegisterScr2cType Statistical Check Run Length 2 Count Register
type RegisterScr2cType uint32

func (r *RegisterScr2cType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScr2cType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScr2cType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScr2cType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScr2cType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScr2cFieldR20ctShift = 0
	RegisterScr2cFieldR20ctMask  = 0x3fff
)

// GetR20ct Runs of Zero, Length 2 Count
func (r *RegisterScr2cType) GetR20ct() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterScr2cFieldR20ctMask) >> RegisterScr2cFieldR20ctShift)
}

const (
	RegisterScr2cFieldR21ctShift = 16
	RegisterScr2cFieldR21ctMask  = 0x3fff0000
)

// GetR21ct Runs of One, Length 2 Count
func (r *RegisterScr2cType) GetR21ct() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterScr2cFieldR21ctMask) >> RegisterScr2cFieldR21ctShift)
}

// RegisterScr2lType Statistical Check Run Length 2 Limit Register
type RegisterScr2lType uint32

func (r *RegisterScr2lType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScr2lType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScr2lType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScr2lType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScr2lType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScr2lFieldRun2maxShift = 0
	RegisterScr2lFieldRun2maxMask  = 0x3fff
)

// GetRun2max Run Length 2 Maximum Limit
func (r *RegisterScr2lType) GetRun2max() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterScr2lFieldRun2maxMask) >> RegisterScr2lFieldRun2maxShift)
}

// SetRun2max Run Length 2 Maximum Limit
func (r *RegisterScr2lType) SetRun2max(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScr2lFieldRun2maxMask)|(uint32(value)<<RegisterScr2lFieldRun2maxShift))
}

const (
	RegisterScr2lFieldRun2rngShift = 16
	RegisterScr2lFieldRun2rngMask  = 0x3fff0000
)

// GetRun2rng Run Length 2 Range
func (r *RegisterScr2lType) GetRun2rng() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterScr2lFieldRun2rngMask) >> RegisterScr2lFieldRun2rngShift)
}

// SetRun2rng Run Length 2 Range
func (r *RegisterScr2lType) SetRun2rng(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScr2lFieldRun2rngMask)|(uint32(value)<<RegisterScr2lFieldRun2rngShift))
}

// RegisterScr3cType Statistical Check Run Length 3 Count Register
type RegisterScr3cType uint32

func (r *RegisterScr3cType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScr3cType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScr3cType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScr3cType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScr3cType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScr3cFieldR30ctShift = 0
	RegisterScr3cFieldR30ctMask  = 0x1fff
)

// GetR30ct Runs of Zeroes, Length 3 Count
func (r *RegisterScr3cType) GetR30ct() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterScr3cFieldR30ctMask) >> RegisterScr3cFieldR30ctShift)
}

const (
	RegisterScr3cFieldR31ctShift = 16
	RegisterScr3cFieldR31ctMask  = 0x1fff0000
)

// GetR31ct Runs of Ones, Length 3 Count
func (r *RegisterScr3cType) GetR31ct() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterScr3cFieldR31ctMask) >> RegisterScr3cFieldR31ctShift)
}

// RegisterScr3lType Statistical Check Run Length 3 Limit Register
type RegisterScr3lType uint32

func (r *RegisterScr3lType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScr3lType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScr3lType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScr3lType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScr3lType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScr3lFieldRun3maxShift = 0
	RegisterScr3lFieldRun3maxMask  = 0x1fff
)

// GetRun3max Run Length 3 Maximum Limit
func (r *RegisterScr3lType) GetRun3max() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterScr3lFieldRun3maxMask) >> RegisterScr3lFieldRun3maxShift)
}

// SetRun3max Run Length 3 Maximum Limit
func (r *RegisterScr3lType) SetRun3max(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScr3lFieldRun3maxMask)|(uint32(value)<<RegisterScr3lFieldRun3maxShift))
}

const (
	RegisterScr3lFieldRun3rngShift = 16
	RegisterScr3lFieldRun3rngMask  = 0x1fff0000
)

// GetRun3rng Run Length 3 Range
func (r *RegisterScr3lType) GetRun3rng() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterScr3lFieldRun3rngMask) >> RegisterScr3lFieldRun3rngShift)
}

// SetRun3rng Run Length 3 Range
func (r *RegisterScr3lType) SetRun3rng(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScr3lFieldRun3rngMask)|(uint32(value)<<RegisterScr3lFieldRun3rngShift))
}

// RegisterScr4cType Statistical Check Run Length 4 Count Register
type RegisterScr4cType uint32

func (r *RegisterScr4cType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScr4cType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScr4cType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScr4cType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScr4cType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScr4cFieldR40ctShift = 0
	RegisterScr4cFieldR40ctMask  = 0xfff
)

// GetR40ct Runs of Zero, Length 4 Count
func (r *RegisterScr4cType) GetR40ct() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterScr4cFieldR40ctMask) >> RegisterScr4cFieldR40ctShift)
}

const (
	RegisterScr4cFieldR41ctShift = 16
	RegisterScr4cFieldR41ctMask  = 0xfff0000
)

// GetR41ct Runs of One, Length 4 Count
func (r *RegisterScr4cType) GetR41ct() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterScr4cFieldR41ctMask) >> RegisterScr4cFieldR41ctShift)
}

// RegisterScr4lType Statistical Check Run Length 4 Limit Register
type RegisterScr4lType uint32

func (r *RegisterScr4lType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScr4lType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScr4lType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScr4lType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScr4lType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScr4lFieldRun4maxShift = 0
	RegisterScr4lFieldRun4maxMask  = 0xfff
)

// GetRun4max Run Length 4 Maximum Limit
func (r *RegisterScr4lType) GetRun4max() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterScr4lFieldRun4maxMask) >> RegisterScr4lFieldRun4maxShift)
}

// SetRun4max Run Length 4 Maximum Limit
func (r *RegisterScr4lType) SetRun4max(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScr4lFieldRun4maxMask)|(uint32(value)<<RegisterScr4lFieldRun4maxShift))
}

const (
	RegisterScr4lFieldRun4rngShift = 16
	RegisterScr4lFieldRun4rngMask  = 0xfff0000
)

// GetRun4rng Run Length 4 Range
func (r *RegisterScr4lType) GetRun4rng() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterScr4lFieldRun4rngMask) >> RegisterScr4lFieldRun4rngShift)
}

// SetRun4rng Run Length 4 Range
func (r *RegisterScr4lType) SetRun4rng(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScr4lFieldRun4rngMask)|(uint32(value)<<RegisterScr4lFieldRun4rngShift))
}

// RegisterScr5cType Statistical Check Run Length 5 Count Register
type RegisterScr5cType uint32

func (r *RegisterScr5cType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScr5cType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScr5cType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScr5cType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScr5cType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScr5cFieldR50ctShift = 0
	RegisterScr5cFieldR50ctMask  = 0x7ff
)

// GetR50ct Runs of Zero, Length 5 Count
func (r *RegisterScr5cType) GetR50ct() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterScr5cFieldR50ctMask) >> RegisterScr5cFieldR50ctShift)
}

const (
	RegisterScr5cFieldR51ctShift = 16
	RegisterScr5cFieldR51ctMask  = 0x7ff0000
)

// GetR51ct Runs of One, Length 5 Count
func (r *RegisterScr5cType) GetR51ct() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterScr5cFieldR51ctMask) >> RegisterScr5cFieldR51ctShift)
}

// RegisterScr5lType Statistical Check Run Length 5 Limit Register
type RegisterScr5lType uint32

func (r *RegisterScr5lType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScr5lType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScr5lType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScr5lType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScr5lType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScr5lFieldRun5maxShift = 0
	RegisterScr5lFieldRun5maxMask  = 0x7ff
)

// GetRun5max Run Length 5 Maximum Limit
func (r *RegisterScr5lType) GetRun5max() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterScr5lFieldRun5maxMask) >> RegisterScr5lFieldRun5maxShift)
}

// SetRun5max Run Length 5 Maximum Limit
func (r *RegisterScr5lType) SetRun5max(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScr5lFieldRun5maxMask)|(uint32(value)<<RegisterScr5lFieldRun5maxShift))
}

const (
	RegisterScr5lFieldRun5rngShift = 16
	RegisterScr5lFieldRun5rngMask  = 0x7ff0000
)

// GetRun5rng Run Length 5 Range
func (r *RegisterScr5lType) GetRun5rng() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterScr5lFieldRun5rngMask) >> RegisterScr5lFieldRun5rngShift)
}

// SetRun5rng Run Length 5 Range
func (r *RegisterScr5lType) SetRun5rng(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScr5lFieldRun5rngMask)|(uint32(value)<<RegisterScr5lFieldRun5rngShift))
}

// RegisterScr6pcType Statistical Check Run Length 6+ Count Register
type RegisterScr6pcType uint32

func (r *RegisterScr6pcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScr6pcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScr6pcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScr6pcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScr6pcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScr6pcFieldR6p0ctShift = 0
	RegisterScr6pcFieldR6p0ctMask  = 0x7ff
)

// GetR6p0ct Runs of Zero, Length 6+ Count
func (r *RegisterScr6pcType) GetR6p0ct() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterScr6pcFieldR6p0ctMask) >> RegisterScr6pcFieldR6p0ctShift)
}

const (
	RegisterScr6pcFieldR6p1ctShift = 16
	RegisterScr6pcFieldR6p1ctMask  = 0x7ff0000
)

// GetR6p1ct Runs of One, Length 6+ Count
func (r *RegisterScr6pcType) GetR6p1ct() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterScr6pcFieldR6p1ctMask) >> RegisterScr6pcFieldR6p1ctShift)
}

// RegisterScr6plType Statistical Check Run Length 6+ Limit Register
type RegisterScr6plType uint32

func (r *RegisterScr6plType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScr6plType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScr6plType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScr6plType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScr6plType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScr6plFieldRun6pmaxShift = 0
	RegisterScr6plFieldRun6pmaxMask  = 0x7ff
)

// GetRun6pmax Run Length 6+ Maximum Limit
func (r *RegisterScr6plType) GetRun6pmax() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterScr6plFieldRun6pmaxMask) >> RegisterScr6plFieldRun6pmaxShift)
}

// SetRun6pmax Run Length 6+ Maximum Limit
func (r *RegisterScr6plType) SetRun6pmax(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScr6plFieldRun6pmaxMask)|(uint32(value)<<RegisterScr6plFieldRun6pmaxShift))
}

const (
	RegisterScr6plFieldRun6prngShift = 16
	RegisterScr6plFieldRun6prngMask  = 0x7ff0000
)

// GetRun6prng Run Length 6+ Range
func (r *RegisterScr6plType) GetRun6prng() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterScr6plFieldRun6prngMask) >> RegisterScr6plFieldRun6prngShift)
}

// SetRun6prng Run Length 6+ Range
func (r *RegisterScr6plType) SetRun6prng(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScr6plFieldRun6prngMask)|(uint32(value)<<RegisterScr6plFieldRun6prngShift))
}

// RegisterStatusType Status Register
type RegisterStatusType uint32

func (r *RegisterStatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStatusFieldTf1br0Shift = 0
	RegisterStatusFieldTf1br0Mask  = 0x1
)

// GetTf1br0 Test Fail, 1-Bit Run, Sampling 0s. If TF1BR0=1, the 1-Bit Run, Sampling 0s Test has failed.
func (r *RegisterStatusType) GetTf1br0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldTf1br0Mask) != 0
}

const (
	RegisterStatusFieldTf1br1Shift = 1
	RegisterStatusFieldTf1br1Mask  = 0x2
)

// GetTf1br1 Test Fail, 1-Bit Run, Sampling 1s. If TF1BR1=1, the 1-Bit Run, Sampling 1s Test has failed.
func (r *RegisterStatusType) GetTf1br1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldTf1br1Mask) != 0
}

const (
	RegisterStatusFieldTf2br0Shift = 2
	RegisterStatusFieldTf2br0Mask  = 0x4
)

// GetTf2br0 Test Fail, 2-Bit Run, Sampling 0s. If TF2BR0=1, the 2-Bit Run, Sampling 0s Test has failed.
func (r *RegisterStatusType) GetTf2br0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldTf2br0Mask) != 0
}

const (
	RegisterStatusFieldTf2br1Shift = 3
	RegisterStatusFieldTf2br1Mask  = 0x8
)

// GetTf2br1 Test Fail, 2-Bit Run, Sampling 1s. If TF2BR1=1, the 2-Bit Run, Sampling 1s Test has failed.
func (r *RegisterStatusType) GetTf2br1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldTf2br1Mask) != 0
}

const (
	RegisterStatusFieldTf3br0Shift = 4
	RegisterStatusFieldTf3br0Mask  = 0x10
)

// GetTf3br0 Test Fail, 3-Bit Run, Sampling 0s. If TF3BR0=1, the 3-Bit Run, Sampling 0s Test has failed.
func (r *RegisterStatusType) GetTf3br0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldTf3br0Mask) != 0
}

const (
	RegisterStatusFieldTf3br1Shift = 5
	RegisterStatusFieldTf3br1Mask  = 0x20
)

// GetTf3br1 Test Fail, 3-Bit Run, Sampling 1s. If TF3BR1=1, the 3-Bit Run, Sampling 1s Test has failed.
func (r *RegisterStatusType) GetTf3br1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldTf3br1Mask) != 0
}

const (
	RegisterStatusFieldTf4br0Shift = 6
	RegisterStatusFieldTf4br0Mask  = 0x40
)

// GetTf4br0 Test Fail, 4-Bit Run, Sampling 0s. If TF4BR0=1, the 4-Bit Run, Sampling 0s Test has failed.
func (r *RegisterStatusType) GetTf4br0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldTf4br0Mask) != 0
}

const (
	RegisterStatusFieldTf4br1Shift = 7
	RegisterStatusFieldTf4br1Mask  = 0x80
)

// GetTf4br1 Test Fail, 4-Bit Run, Sampling 1s. If TF4BR1=1, the 4-Bit Run, Sampling 1s Test has failed.
func (r *RegisterStatusType) GetTf4br1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldTf4br1Mask) != 0
}

const (
	RegisterStatusFieldTf5br0Shift = 8
	RegisterStatusFieldTf5br0Mask  = 0x100
)

// GetTf5br0 Test Fail, 5-Bit Run, Sampling 0s. If TF5BR0=1, the 5-Bit Run, Sampling 0s Test has failed.
func (r *RegisterStatusType) GetTf5br0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldTf5br0Mask) != 0
}

const (
	RegisterStatusFieldTf5br1Shift = 9
	RegisterStatusFieldTf5br1Mask  = 0x200
)

// GetTf5br1 Test Fail, 5-Bit Run, Sampling 1s. If TF5BR1=1, the 5-Bit Run, Sampling 1s Test has failed.
func (r *RegisterStatusType) GetTf5br1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldTf5br1Mask) != 0
}

const (
	RegisterStatusFieldTf6pbr0Shift = 10
	RegisterStatusFieldTf6pbr0Mask  = 0x400
)

// GetTf6pbr0 Test Fail, 6 Plus Bit Run, Sampling 0s
func (r *RegisterStatusType) GetTf6pbr0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldTf6pbr0Mask) != 0
}

const (
	RegisterStatusFieldTf6pbr1Shift = 11
	RegisterStatusFieldTf6pbr1Mask  = 0x800
)

// GetTf6pbr1 Test Fail, 6 Plus Bit Run, Sampling 1s
func (r *RegisterStatusType) GetTf6pbr1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldTf6pbr1Mask) != 0
}

const (
	RegisterStatusFieldTfsbShift = 12
	RegisterStatusFieldTfsbMask  = 0x1000
)

// GetTfsb Test Fail, Sparse Bit. If TFSB=1, the Sparse Bit Test has failed.
func (r *RegisterStatusType) GetTfsb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldTfsbMask) != 0
}

const (
	RegisterStatusFieldTflrShift = 13
	RegisterStatusFieldTflrMask  = 0x2000
)

// GetTflr Test Fail, Long Run. If TFLR=1, the Long Run Test has failed.
func (r *RegisterStatusType) GetTflr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldTflrMask) != 0
}

const (
	RegisterStatusFieldTfpShift = 14
	RegisterStatusFieldTfpMask  = 0x4000
)

// GetTfp Test Fail, Poker. If TFP=1, the Poker Test has failed.
func (r *RegisterStatusType) GetTfp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldTfpMask) != 0
}

const (
	RegisterStatusFieldTfmbShift = 15
	RegisterStatusFieldTfmbMask  = 0x8000
)

// GetTfmb Test Fail, Mono Bit. If TFMB=1, the Mono Bit Test has failed.
func (r *RegisterStatusType) GetTfmb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldTfmbMask) != 0
}

const (
	RegisterStatusFieldRetryctShift = 16
	RegisterStatusFieldRetryctMask  = 0xf0000
)

// GetRetryct RETRY COUNT
func (r *RegisterStatusType) GetRetryct() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldRetryctMask) >> RegisterStatusFieldRetryctShift)
}

// RegisterEntType Entropy Read Register
type RegisterEntType uint32

func (r *RegisterEntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEntFieldEntShift = 0
	RegisterEntFieldEntMask  = 0xffffffff
)

// GetEnt Entropy Value
func (r *RegisterEntType) GetEnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterEntFieldEntMask) >> RegisterEntFieldEntShift)
}

// RegisterPkrcnt10Type Statistical Check Poker Count 1 and 0 Register
type RegisterPkrcnt10Type uint32

func (r *RegisterPkrcnt10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPkrcnt10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPkrcnt10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPkrcnt10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPkrcnt10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPkrcnt10FieldPkr0ctShift = 0
	RegisterPkrcnt10FieldPkr0ctMask  = 0xffff
)

// GetPkr0ct Poker 0h Count
func (r *RegisterPkrcnt10Type) GetPkr0ct() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPkrcnt10FieldPkr0ctMask) >> RegisterPkrcnt10FieldPkr0ctShift)
}

const (
	RegisterPkrcnt10FieldPkr1ctShift = 16
	RegisterPkrcnt10FieldPkr1ctMask  = 0xffff0000
)

// GetPkr1ct Poker 1h Count
func (r *RegisterPkrcnt10Type) GetPkr1ct() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPkrcnt10FieldPkr1ctMask) >> RegisterPkrcnt10FieldPkr1ctShift)
}

// RegisterPkrcnt32Type Statistical Check Poker Count 3 and 2 Register
type RegisterPkrcnt32Type uint32

func (r *RegisterPkrcnt32Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPkrcnt32Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPkrcnt32Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPkrcnt32Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPkrcnt32Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPkrcnt32FieldPkr2ctShift = 0
	RegisterPkrcnt32FieldPkr2ctMask  = 0xffff
)

// GetPkr2ct Poker 2h Count
func (r *RegisterPkrcnt32Type) GetPkr2ct() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPkrcnt32FieldPkr2ctMask) >> RegisterPkrcnt32FieldPkr2ctShift)
}

const (
	RegisterPkrcnt32FieldPkr3ctShift = 16
	RegisterPkrcnt32FieldPkr3ctMask  = 0xffff0000
)

// GetPkr3ct Poker 3h Count
func (r *RegisterPkrcnt32Type) GetPkr3ct() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPkrcnt32FieldPkr3ctMask) >> RegisterPkrcnt32FieldPkr3ctShift)
}

// RegisterPkrcnt54Type Statistical Check Poker Count 5 and 4 Register
type RegisterPkrcnt54Type uint32

func (r *RegisterPkrcnt54Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPkrcnt54Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPkrcnt54Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPkrcnt54Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPkrcnt54Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPkrcnt54FieldPkr4ctShift = 0
	RegisterPkrcnt54FieldPkr4ctMask  = 0xffff
)

// GetPkr4ct Poker 4h Count
func (r *RegisterPkrcnt54Type) GetPkr4ct() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPkrcnt54FieldPkr4ctMask) >> RegisterPkrcnt54FieldPkr4ctShift)
}

const (
	RegisterPkrcnt54FieldPkr5ctShift = 16
	RegisterPkrcnt54FieldPkr5ctMask  = 0xffff0000
)

// GetPkr5ct Poker 5h Count
func (r *RegisterPkrcnt54Type) GetPkr5ct() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPkrcnt54FieldPkr5ctMask) >> RegisterPkrcnt54FieldPkr5ctShift)
}

// RegisterPkrcnt76Type Statistical Check Poker Count 7 and 6 Register
type RegisterPkrcnt76Type uint32

func (r *RegisterPkrcnt76Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPkrcnt76Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPkrcnt76Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPkrcnt76Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPkrcnt76Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPkrcnt76FieldPkr6ctShift = 0
	RegisterPkrcnt76FieldPkr6ctMask  = 0xffff
)

// GetPkr6ct Poker 6h Count
func (r *RegisterPkrcnt76Type) GetPkr6ct() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPkrcnt76FieldPkr6ctMask) >> RegisterPkrcnt76FieldPkr6ctShift)
}

const (
	RegisterPkrcnt76FieldPkr7ctShift = 16
	RegisterPkrcnt76FieldPkr7ctMask  = 0xffff0000
)

// GetPkr7ct Poker 7h Count
func (r *RegisterPkrcnt76Type) GetPkr7ct() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPkrcnt76FieldPkr7ctMask) >> RegisterPkrcnt76FieldPkr7ctShift)
}

// RegisterPkrcnt98Type Statistical Check Poker Count 9 and 8 Register
type RegisterPkrcnt98Type uint32

func (r *RegisterPkrcnt98Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPkrcnt98Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPkrcnt98Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPkrcnt98Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPkrcnt98Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPkrcnt98FieldPkr8ctShift = 0
	RegisterPkrcnt98FieldPkr8ctMask  = 0xffff
)

// GetPkr8ct Poker 8h Count
func (r *RegisterPkrcnt98Type) GetPkr8ct() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPkrcnt98FieldPkr8ctMask) >> RegisterPkrcnt98FieldPkr8ctShift)
}

const (
	RegisterPkrcnt98FieldPkr9ctShift = 16
	RegisterPkrcnt98FieldPkr9ctMask  = 0xffff0000
)

// GetPkr9ct Poker 9h Count
func (r *RegisterPkrcnt98Type) GetPkr9ct() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPkrcnt98FieldPkr9ctMask) >> RegisterPkrcnt98FieldPkr9ctShift)
}

// RegisterPkrcntbaType Statistical Check Poker Count B and A Register
type RegisterPkrcntbaType uint32

func (r *RegisterPkrcntbaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPkrcntbaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPkrcntbaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPkrcntbaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPkrcntbaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPkrcntbaFieldPkractShift = 0
	RegisterPkrcntbaFieldPkractMask  = 0xffff
)

// GetPkract Poker Ah Count
func (r *RegisterPkrcntbaType) GetPkract() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPkrcntbaFieldPkractMask) >> RegisterPkrcntbaFieldPkractShift)
}

const (
	RegisterPkrcntbaFieldPkrbctShift = 16
	RegisterPkrcntbaFieldPkrbctMask  = 0xffff0000
)

// GetPkrbct Poker Bh Count
func (r *RegisterPkrcntbaType) GetPkrbct() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPkrcntbaFieldPkrbctMask) >> RegisterPkrcntbaFieldPkrbctShift)
}

// RegisterPkrcntdcType Statistical Check Poker Count D and C Register
type RegisterPkrcntdcType uint32

func (r *RegisterPkrcntdcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPkrcntdcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPkrcntdcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPkrcntdcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPkrcntdcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPkrcntdcFieldPkrcctShift = 0
	RegisterPkrcntdcFieldPkrcctMask  = 0xffff
)

// GetPkrcct Poker Ch Count
func (r *RegisterPkrcntdcType) GetPkrcct() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPkrcntdcFieldPkrcctMask) >> RegisterPkrcntdcFieldPkrcctShift)
}

const (
	RegisterPkrcntdcFieldPkrdctShift = 16
	RegisterPkrcntdcFieldPkrdctMask  = 0xffff0000
)

// GetPkrdct Poker Dh Count
func (r *RegisterPkrcntdcType) GetPkrdct() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPkrcntdcFieldPkrdctMask) >> RegisterPkrcntdcFieldPkrdctShift)
}

// RegisterPkrcntfeType Statistical Check Poker Count F and E Register
type RegisterPkrcntfeType uint32

func (r *RegisterPkrcntfeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPkrcntfeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPkrcntfeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPkrcntfeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPkrcntfeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPkrcntfeFieldPkrectShift = 0
	RegisterPkrcntfeFieldPkrectMask  = 0xffff
)

// GetPkrect Poker Eh Count
func (r *RegisterPkrcntfeType) GetPkrect() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPkrcntfeFieldPkrectMask) >> RegisterPkrcntfeFieldPkrectShift)
}

const (
	RegisterPkrcntfeFieldPkrfctShift = 16
	RegisterPkrcntfeFieldPkrfctMask  = 0xffff0000
)

// GetPkrfct Poker Fh Count
func (r *RegisterPkrcntfeType) GetPkrfct() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPkrcntfeFieldPkrfctMask) >> RegisterPkrcntfeFieldPkrfctShift)
}

// RegisterSeccfgType Security Configuration Register
type RegisterSeccfgType uint32

func (r *RegisterSeccfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSeccfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSeccfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSeccfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSeccfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSeccfgFieldUnused0Shift = 0
	RegisterSeccfgFieldUnused0Mask  = 0x1
)

// GetUnused0 This bit is unused. Ignore.
func (r *RegisterSeccfgType) GetUnused0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSeccfgFieldUnused0Mask) != 0
}

// SetUnused0 This bit is unused. Ignore.
func (r *RegisterSeccfgType) SetUnused0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSeccfgFieldUnused0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSeccfgFieldUnused0Mask)
	}
}

type RegisterSeccfgFieldNo_prgmEnumType bool

const (
	// RegisterSeccfgFieldNoprgmEnumNo_prgm_0 Programability of registers controlled only by the Miscellaneous Control Register's access mode bit.
	RegisterSeccfgFieldNoprgmEnumNo_prgm_0 RegisterSeccfgFieldNo_prgmEnumType = false

	// RegisterSeccfgFieldNoprgmEnumNo_prgm_1 Overides Miscellaneous Control Register access mode and prevents TRNG register programming.
	RegisterSeccfgFieldNoprgmEnumNo_prgm_1 RegisterSeccfgFieldNo_prgmEnumType = true

	RegisterSeccfgFieldNoprgmShift = 1
	RegisterSeccfgFieldNoprgmMask  = 0x2
)

// GetNoprgm If set, the TRNG registers cannot be programmed
func (r *RegisterSeccfgType) GetNoprgm() RegisterSeccfgFieldNo_prgmEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSeccfgFieldNoprgmMask) != 0
}

// SetNoprgm If set, the TRNG registers cannot be programmed
func (r *RegisterSeccfgType) SetNoprgm(value RegisterSeccfgFieldNo_prgmEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSeccfgFieldNoprgmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSeccfgFieldNoprgmMask)
	}
}

const (
	RegisterSeccfgFieldUnused2Shift = 2
	RegisterSeccfgFieldUnused2Mask  = 0x4
)

// GetUnused2 This bit is unused. Ignore.
func (r *RegisterSeccfgType) GetUnused2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSeccfgFieldUnused2Mask) != 0
}

// SetUnused2 This bit is unused. Ignore.
func (r *RegisterSeccfgType) SetUnused2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSeccfgFieldUnused2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSeccfgFieldUnused2Mask)
	}
}

// RegisterIntctrlType Interrupt Control Register
type RegisterIntctrlType uint32

func (r *RegisterIntctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIntctrlFieldHw_errEnumType bool

const (
	// RegisterIntctrlFieldHwerrEnumHw_err_0 Corresponding bit of INT_STATUS register cleared.
	RegisterIntctrlFieldHwerrEnumHw_err_0 RegisterIntctrlFieldHw_errEnumType = false

	// RegisterIntctrlFieldHwerrEnumHw_err_1 Corresponding bit of INT_STATUS register active.
	RegisterIntctrlFieldHwerrEnumHw_err_1 RegisterIntctrlFieldHw_errEnumType = true

	RegisterIntctrlFieldHwerrShift = 0
	RegisterIntctrlFieldHwerrMask  = 0x1
)

// GetHwerr Bit position that can be cleared if corresponding bit of INT_STATUS register has been asserted.
func (r *RegisterIntctrlType) GetHwerr() RegisterIntctrlFieldHw_errEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntctrlFieldHwerrMask) != 0
}

// SetHwerr Bit position that can be cleared if corresponding bit of INT_STATUS register has been asserted.
func (r *RegisterIntctrlType) SetHwerr(value RegisterIntctrlFieldHw_errEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntctrlFieldHwerrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntctrlFieldHwerrMask)
	}
}

type RegisterIntctrlFieldEnt_valEnumType bool

const (
	// RegisterIntctrlFieldEntvalEnumEnt_val_0 Same behavior as bit 0 of this register.
	RegisterIntctrlFieldEntvalEnumEnt_val_0 RegisterIntctrlFieldEnt_valEnumType = false

	// RegisterIntctrlFieldEntvalEnumEnt_val_1 Same behavior as bit 0 of this register.
	RegisterIntctrlFieldEntvalEnumEnt_val_1 RegisterIntctrlFieldEnt_valEnumType = true

	RegisterIntctrlFieldEntvalShift = 1
	RegisterIntctrlFieldEntvalMask  = 0x2
)

// GetEntval Same behavior as bit 0 of this register.
func (r *RegisterIntctrlType) GetEntval() RegisterIntctrlFieldEnt_valEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntctrlFieldEntvalMask) != 0
}

// SetEntval Same behavior as bit 0 of this register.
func (r *RegisterIntctrlType) SetEntval(value RegisterIntctrlFieldEnt_valEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntctrlFieldEntvalMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntctrlFieldEntvalMask)
	}
}

type RegisterIntctrlFieldFrq_ct_failEnumType bool

const (
	// RegisterIntctrlFieldFrqctfailEnumFrq_ct_fail_0 Same behavior as bit 0 of this register.
	RegisterIntctrlFieldFrqctfailEnumFrq_ct_fail_0 RegisterIntctrlFieldFrq_ct_failEnumType = false

	// RegisterIntctrlFieldFrqctfailEnumFrq_ct_fail_1 Same behavior as bit 0 of this register.
	RegisterIntctrlFieldFrqctfailEnumFrq_ct_fail_1 RegisterIntctrlFieldFrq_ct_failEnumType = true

	RegisterIntctrlFieldFrqctfailShift = 2
	RegisterIntctrlFieldFrqctfailMask  = 0x4
)

// GetFrqctfail Same behavior as bit 0 of this register.
func (r *RegisterIntctrlType) GetFrqctfail() RegisterIntctrlFieldFrq_ct_failEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntctrlFieldFrqctfailMask) != 0
}

// SetFrqctfail Same behavior as bit 0 of this register.
func (r *RegisterIntctrlType) SetFrqctfail(value RegisterIntctrlFieldFrq_ct_failEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntctrlFieldFrqctfailMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntctrlFieldFrqctfailMask)
	}
}

// RegisterIntmaskType Mask Register
type RegisterIntmaskType uint32

func (r *RegisterIntmaskType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntmaskType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntmaskType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntmaskType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntmaskType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIntmaskFieldHw_errEnumType bool

const (
	// RegisterIntmaskFieldHwerrEnumHw_err_0 Corresponding interrupt of INT_STATUS is masked.
	RegisterIntmaskFieldHwerrEnumHw_err_0 RegisterIntmaskFieldHw_errEnumType = false

	// RegisterIntmaskFieldHwerrEnumHw_err_1 Corresponding bit of INT_STATUS is active.
	RegisterIntmaskFieldHwerrEnumHw_err_1 RegisterIntmaskFieldHw_errEnumType = true

	RegisterIntmaskFieldHwerrShift = 0
	RegisterIntmaskFieldHwerrMask  = 0x1
)

// GetHwerr Bit position that can be cleared if corresponding bit of INT_STATUS has been asserted.
func (r *RegisterIntmaskType) GetHwerr() RegisterIntmaskFieldHw_errEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntmaskFieldHwerrMask) != 0
}

// SetHwerr Bit position that can be cleared if corresponding bit of INT_STATUS has been asserted.
func (r *RegisterIntmaskType) SetHwerr(value RegisterIntmaskFieldHw_errEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntmaskFieldHwerrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntmaskFieldHwerrMask)
	}
}

type RegisterIntmaskFieldEnt_valEnumType bool

const (
	// RegisterIntmaskFieldEntvalEnumEnt_val_0 Same behavior as bit 0 of this register.
	RegisterIntmaskFieldEntvalEnumEnt_val_0 RegisterIntmaskFieldEnt_valEnumType = false

	// RegisterIntmaskFieldEntvalEnumEnt_val_1 Same behavior as bit 0 of this register.
	RegisterIntmaskFieldEntvalEnumEnt_val_1 RegisterIntmaskFieldEnt_valEnumType = true

	RegisterIntmaskFieldEntvalShift = 1
	RegisterIntmaskFieldEntvalMask  = 0x2
)

// GetEntval Same behavior as bit 0 of this register.
func (r *RegisterIntmaskType) GetEntval() RegisterIntmaskFieldEnt_valEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntmaskFieldEntvalMask) != 0
}

// SetEntval Same behavior as bit 0 of this register.
func (r *RegisterIntmaskType) SetEntval(value RegisterIntmaskFieldEnt_valEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntmaskFieldEntvalMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntmaskFieldEntvalMask)
	}
}

type RegisterIntmaskFieldFrq_ct_failEnumType bool

const (
	// RegisterIntmaskFieldFrqctfailEnumFrq_ct_fail_0 Same behavior as bit 0 of this register.
	RegisterIntmaskFieldFrqctfailEnumFrq_ct_fail_0 RegisterIntmaskFieldFrq_ct_failEnumType = false

	// RegisterIntmaskFieldFrqctfailEnumFrq_ct_fail_1 Same behavior as bit 0 of this register.
	RegisterIntmaskFieldFrqctfailEnumFrq_ct_fail_1 RegisterIntmaskFieldFrq_ct_failEnumType = true

	RegisterIntmaskFieldFrqctfailShift = 2
	RegisterIntmaskFieldFrqctfailMask  = 0x4
)

// GetFrqctfail Same behavior as bit 0 of this register.
func (r *RegisterIntmaskType) GetFrqctfail() RegisterIntmaskFieldFrq_ct_failEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntmaskFieldFrqctfailMask) != 0
}

// SetFrqctfail Same behavior as bit 0 of this register.
func (r *RegisterIntmaskType) SetFrqctfail(value RegisterIntmaskFieldFrq_ct_failEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntmaskFieldFrqctfailMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntmaskFieldFrqctfailMask)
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

func (r *RegisterIntstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIntstatusFieldHw_errEnumType bool

const (
	// RegisterIntstatusFieldHwerrEnumHw_err_0 no error
	RegisterIntstatusFieldHwerrEnumHw_err_0 RegisterIntstatusFieldHw_errEnumType = false

	// RegisterIntstatusFieldHwerrEnumHw_err_1 error detected.
	RegisterIntstatusFieldHwerrEnumHw_err_1 RegisterIntstatusFieldHw_errEnumType = true

	RegisterIntstatusFieldHwerrShift = 0
	RegisterIntstatusFieldHwerrMask  = 0x1
)

// GetHwerr Read: Error status
func (r *RegisterIntstatusType) GetHwerr() RegisterIntstatusFieldHw_errEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldHwerrMask) != 0
}

type RegisterIntstatusFieldEnt_valEnumType bool

const (
	// RegisterIntstatusFieldEntvalEnumEnt_val_0 Busy generation entropy. Any value read is invalid.
	RegisterIntstatusFieldEntvalEnumEnt_val_0 RegisterIntstatusFieldEnt_valEnumType = false

	// RegisterIntstatusFieldEntvalEnumEnt_val_1 TRNG can be stopped and entropy is valid if read.
	RegisterIntstatusFieldEntvalEnumEnt_val_1 RegisterIntstatusFieldEnt_valEnumType = true

	RegisterIntstatusFieldEntvalShift = 1
	RegisterIntstatusFieldEntvalMask  = 0x2
)

// GetEntval Read only: Entropy Valid
func (r *RegisterIntstatusType) GetEntval() RegisterIntstatusFieldEnt_valEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldEntvalMask) != 0
}

type RegisterIntstatusFieldFrq_ct_failEnumType bool

const (
	// RegisterIntstatusFieldFrqctfailEnumFrq_ct_fail_0 No hardware nor self test frequency errors.
	RegisterIntstatusFieldFrqctfailEnumFrq_ct_fail_0 RegisterIntstatusFieldFrq_ct_failEnumType = false

	// RegisterIntstatusFieldFrqctfailEnumFrq_ct_fail_1 The frequency counter has detected a failure.
	RegisterIntstatusFieldFrqctfailEnumFrq_ct_fail_1 RegisterIntstatusFieldFrq_ct_failEnumType = true

	RegisterIntstatusFieldFrqctfailShift = 2
	RegisterIntstatusFieldFrqctfailMask  = 0x4
)

// GetFrqctfail Read only: Frequency Count Fail
func (r *RegisterIntstatusType) GetFrqctfail() RegisterIntstatusFieldFrq_ct_failEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldFrqctfailMask) != 0
}

// RegisterVid1Type Version ID Register (MS)
type RegisterVid1Type uint32

func (r *RegisterVid1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterVid1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterVid1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterVid1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterVid1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterVid1FieldMin_revEnumType uint8

const (
	// RegisterVid1FieldMinrevEnumMin_rev_0 Minor revision number for TRNG.
	RegisterVid1FieldMinrevEnumMin_rev_0 RegisterVid1FieldMin_revEnumType = 0x0

	RegisterVid1FieldMinrevShift = 0
	RegisterVid1FieldMinrevMask  = 0xff
)

// GetMinrev Shows the IP's Minor revision of the TRNG.
func (r *RegisterVid1Type) GetMinrev() RegisterVid1FieldMin_revEnumType {
	return RegisterVid1FieldMin_revEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterVid1FieldMinrevMask) >> RegisterVid1FieldMinrevShift)
}

type RegisterVid1FieldMaj_revEnumType uint8

const (
	// RegisterVid1FieldMajrevEnumMaj_rev_1 Major revision number for TRNG.
	RegisterVid1FieldMajrevEnumMaj_rev_1 RegisterVid1FieldMaj_revEnumType = 0x1

	RegisterVid1FieldMajrevShift = 8
	RegisterVid1FieldMajrevMask  = 0xff00
)

// GetMajrev Shows the IP's Major revision of the TRNG.
func (r *RegisterVid1Type) GetMajrev() RegisterVid1FieldMaj_revEnumType {
	return RegisterVid1FieldMaj_revEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterVid1FieldMajrevMask) >> RegisterVid1FieldMajrevShift)
}

type RegisterVid1FieldIp_idEnumType uint16

const (
	// RegisterVid1FieldIpidEnumIp_id_48 ID for TRNG.
	RegisterVid1FieldIpidEnumIp_id_48 RegisterVid1FieldIp_idEnumType = 0x30

	RegisterVid1FieldIpidShift = 16
	RegisterVid1FieldIpidMask  = 0xffff0000
)

// GetIpid Shows the IP ID.
func (r *RegisterVid1Type) GetIpid() RegisterVid1FieldIp_idEnumType {
	return RegisterVid1FieldIp_idEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterVid1FieldIpidMask) >> RegisterVid1FieldIpidShift)
}

// RegisterVid2Type Version ID Register (LS)
type RegisterVid2Type uint32

func (r *RegisterVid2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterVid2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterVid2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterVid2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterVid2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterVid2FieldConfig_optEnumType uint8

const (
	// RegisterVid2FieldConfigoptEnumConfig_opt_0 TRNG_CONFIG_OPT for TRNG.
	RegisterVid2FieldConfigoptEnumConfig_opt_0 RegisterVid2FieldConfig_optEnumType = 0x0

	RegisterVid2FieldConfigoptShift = 0
	RegisterVid2FieldConfigoptMask  = 0xff
)

// GetConfigopt Shows the IP's Configuaration options for the TRNG.
func (r *RegisterVid2Type) GetConfigopt() RegisterVid2FieldConfig_optEnumType {
	return RegisterVid2FieldConfig_optEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterVid2FieldConfigoptMask) >> RegisterVid2FieldConfigoptShift)
}

type RegisterVid2FieldEco_revEnumType uint8

const (
	// RegisterVid2FieldEcorevEnumEco_rev_0 TRNG_ECO_REV for TRNG.
	RegisterVid2FieldEcorevEnumEco_rev_0 RegisterVid2FieldEco_revEnumType = 0x0

	RegisterVid2FieldEcorevShift = 8
	RegisterVid2FieldEcorevMask  = 0xff00
)

// GetEcorev Shows the IP's ECO revision of the TRNG.
func (r *RegisterVid2Type) GetEcorev() RegisterVid2FieldEco_revEnumType {
	return RegisterVid2FieldEco_revEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterVid2FieldEcorevMask) >> RegisterVid2FieldEcorevShift)
}

type RegisterVid2FieldIntg_optEnumType uint8

const (
	// RegisterVid2FieldIntgoptEnumIntg_opt_0 INTG_OPT for TRNG.
	RegisterVid2FieldIntgoptEnumIntg_opt_0 RegisterVid2FieldIntg_optEnumType = 0x0

	RegisterVid2FieldIntgoptShift = 16
	RegisterVid2FieldIntgoptMask  = 0xff0000
)

// GetIntgopt Shows the integration options for the TRNG.
func (r *RegisterVid2Type) GetIntgopt() RegisterVid2FieldIntg_optEnumType {
	return RegisterVid2FieldIntg_optEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterVid2FieldIntgoptMask) >> RegisterVid2FieldIntgoptShift)
}

type RegisterVid2FieldEraEnumType uint8

const (
	// RegisterVid2FieldEraEnumEra_0 COMPILE_OPT for TRNG.
	RegisterVid2FieldEraEnumEra_0 RegisterVid2FieldEraEnumType = 0x0

	RegisterVid2FieldEraShift = 24
	RegisterVid2FieldEraMask  = 0xff000000
)

// GetEra Shows the compile options for the TRNG.
func (r *RegisterVid2Type) GetEra() RegisterVid2FieldEraEnumType {
	return RegisterVid2FieldEraEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterVid2FieldEraMask) >> RegisterVid2FieldEraShift)
}
