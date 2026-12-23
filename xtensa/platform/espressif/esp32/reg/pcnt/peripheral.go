//go:build xtensa && lx6 && atomics && (esp32 || esp32qemu)

package pcnt

import (
	"unsafe"
	"volatile"
)

var (
	Pcnt = (*_pcnt)(unsafe.Pointer(uintptr(0x3ff57000)))
)

type _pcnt struct {
	U0conf0 RegisterU0conf0Type
	U0conf1 RegisterU0conf1Type
	U0conf2 RegisterU0conf2Type
	U1conf0 RegisterU1conf0Type
	U1conf1 RegisterU1conf1Type
	U1conf2 RegisterU1conf2Type
	U2conf0 RegisterU2conf0Type
	U2conf1 RegisterU2conf1Type
	U2conf2 RegisterU2conf2Type
	U3conf0 RegisterU3conf0Type
	U3conf1 RegisterU3conf1Type
	U3conf2 RegisterU3conf2Type
	U4conf0 RegisterU4conf0Type
	U4conf1 RegisterU4conf1Type
	U4conf2 RegisterU4conf2Type
	U5conf0 RegisterU5conf0Type
	U5conf1 RegisterU5conf1Type
	U5conf2 RegisterU5conf2Type
	U6conf0 RegisterU6conf0Type
	U6conf1 RegisterU6conf1Type
	U6conf2 RegisterU6conf2Type
	U7conf0 RegisterU7conf0Type
	U7conf1 RegisterU7conf1Type
	U7conf2 RegisterU7conf2Type
	Ucnt    [8]RegisterUcntType
	Intraw  RegisterIntrawType
	Intst   RegisterIntstType
	Intena  RegisterIntenaType
	Intclr  RegisterIntclrType
	Ustatus [8]RegisterUstatusType
	Ctrl    RegisterCtrlType
	_       [72]byte
	Date    RegisterDateType
}

type RegisterU0conf0Type uint32

func (r *RegisterU0conf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterU0conf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterU0conf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterU0conf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterU0conf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterU0conf0FieldFilterthresShift = 0
	RegisterU0conf0FieldFilterthresMask  = 0x3ff
)

// GetFilterthres This register is used to filter pluse whose width is smaller than this value for unit0.
func (r *RegisterU0conf0Type) GetFilterthres() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU0conf0FieldFilterthresMask) >> RegisterU0conf0FieldFilterthresShift)
}

// SetFilterthres This register is used to filter pluse whose width is smaller than this value for unit0.
func (r *RegisterU0conf0Type) SetFilterthres(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU0conf0FieldFilterthresMask)|(uint32(value)<<RegisterU0conf0FieldFilterthresShift))
}

const (
	RegisterU0conf0FieldFilterenShift = 10
	RegisterU0conf0FieldFilterenMask  = 0x400
)

// GetFilteren This is the enable bit for filtering input signals for unit0.
func (r *RegisterU0conf0Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU0conf0FieldFilterenMask) != 0
}

// SetFilteren This is the enable bit for filtering input signals for unit0.
func (r *RegisterU0conf0Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU0conf0FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU0conf0FieldFilterenMask)
	}
}

const (
	RegisterU0conf0FieldThrzeroenShift = 11
	RegisterU0conf0FieldThrzeroenMask  = 0x800
)

// GetThrzeroen This is the enable bit for comparing unit0's count with 0 value.
func (r *RegisterU0conf0Type) GetThrzeroen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU0conf0FieldThrzeroenMask) != 0
}

// SetThrzeroen This is the enable bit for comparing unit0's count with 0 value.
func (r *RegisterU0conf0Type) SetThrzeroen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU0conf0FieldThrzeroenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU0conf0FieldThrzeroenMask)
	}
}

const (
	RegisterU0conf0FieldThrhlimenShift = 12
	RegisterU0conf0FieldThrhlimenMask  = 0x1000
)

// GetThrhlimen This is the enable bit for comparing unit0's count with thr_h_lim value.
func (r *RegisterU0conf0Type) GetThrhlimen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU0conf0FieldThrhlimenMask) != 0
}

// SetThrhlimen This is the enable bit for comparing unit0's count with thr_h_lim value.
func (r *RegisterU0conf0Type) SetThrhlimen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU0conf0FieldThrhlimenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU0conf0FieldThrhlimenMask)
	}
}

const (
	RegisterU0conf0FieldThrllimenShift = 13
	RegisterU0conf0FieldThrllimenMask  = 0x2000
)

// GetThrllimen This is the enable bit for comparing unit0's count with thr_l_lim value.
func (r *RegisterU0conf0Type) GetThrllimen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU0conf0FieldThrllimenMask) != 0
}

// SetThrllimen This is the enable bit for comparing unit0's count with thr_l_lim value.
func (r *RegisterU0conf0Type) SetThrllimen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU0conf0FieldThrllimenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU0conf0FieldThrllimenMask)
	}
}

const (
	RegisterU0conf0FieldThrthres0enShift = 14
	RegisterU0conf0FieldThrthres0enMask  = 0x4000
)

// GetThrthres0en This is the enable bit for comparing unit0's count with thres0 value.
func (r *RegisterU0conf0Type) GetThrthres0en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU0conf0FieldThrthres0enMask) != 0
}

// SetThrthres0en This is the enable bit for comparing unit0's count with thres0 value.
func (r *RegisterU0conf0Type) SetThrthres0en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU0conf0FieldThrthres0enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU0conf0FieldThrthres0enMask)
	}
}

const (
	RegisterU0conf0FieldThrthres1enShift = 15
	RegisterU0conf0FieldThrthres1enMask  = 0x8000
)

// GetThrthres1en This is the enable bit for comparing unit0's count with thres1 value .
func (r *RegisterU0conf0Type) GetThrthres1en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU0conf0FieldThrthres1enMask) != 0
}

// SetThrthres1en This is the enable bit for comparing unit0's count with thres1 value .
func (r *RegisterU0conf0Type) SetThrthres1en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU0conf0FieldThrthres1enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU0conf0FieldThrthres1enMask)
	}
}

const (
	RegisterU0conf0FieldCh0negmodeShift = 16
	RegisterU0conf0FieldCh0negmodeMask  = 0x30000
)

// GetCh0negmode This register is used to control the mode of channel0's input negedge signal for unit0. 2'd1: increase at the negedge of input signal 2'd2:decrease at the negedge of input signal others:forbidden
func (r *RegisterU0conf0Type) GetCh0negmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU0conf0FieldCh0negmodeMask) >> RegisterU0conf0FieldCh0negmodeShift)
}

// SetCh0negmode This register is used to control the mode of channel0's input negedge signal for unit0. 2'd1: increase at the negedge of input signal 2'd2:decrease at the negedge of input signal others:forbidden
func (r *RegisterU0conf0Type) SetCh0negmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU0conf0FieldCh0negmodeMask)|(uint32(value)<<RegisterU0conf0FieldCh0negmodeShift))
}

const (
	RegisterU0conf0FieldCh0posmodeShift = 18
	RegisterU0conf0FieldCh0posmodeMask  = 0xc0000
)

// GetCh0posmode This register is used to control the mode of channel0's input posedge signal for unit0. 2'd1: increase at the posedge of input signal 2'd2:decrease at the posedge of input signal others:forbidden
func (r *RegisterU0conf0Type) GetCh0posmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU0conf0FieldCh0posmodeMask) >> RegisterU0conf0FieldCh0posmodeShift)
}

// SetCh0posmode This register is used to control the mode of channel0's input posedge signal for unit0. 2'd1: increase at the posedge of input signal 2'd2:decrease at the posedge of input signal others:forbidden
func (r *RegisterU0conf0Type) SetCh0posmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU0conf0FieldCh0posmodeMask)|(uint32(value)<<RegisterU0conf0FieldCh0posmodeShift))
}

const (
	RegisterU0conf0FieldCh0hctrlmodeShift = 20
	RegisterU0conf0FieldCh0hctrlmodeMask  = 0x300000
)

// GetCh0hctrlmode This register is used to control the mode of channel0's high control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU0conf0Type) GetCh0hctrlmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU0conf0FieldCh0hctrlmodeMask) >> RegisterU0conf0FieldCh0hctrlmodeShift)
}

// SetCh0hctrlmode This register is used to control the mode of channel0's high control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU0conf0Type) SetCh0hctrlmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU0conf0FieldCh0hctrlmodeMask)|(uint32(value)<<RegisterU0conf0FieldCh0hctrlmodeShift))
}

const (
	RegisterU0conf0FieldCh0lctrlmodeShift = 22
	RegisterU0conf0FieldCh0lctrlmodeMask  = 0xc00000
)

// GetCh0lctrlmode This register is used to control the mode of channel0's low control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU0conf0Type) GetCh0lctrlmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU0conf0FieldCh0lctrlmodeMask) >> RegisterU0conf0FieldCh0lctrlmodeShift)
}

// SetCh0lctrlmode This register is used to control the mode of channel0's low control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU0conf0Type) SetCh0lctrlmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU0conf0FieldCh0lctrlmodeMask)|(uint32(value)<<RegisterU0conf0FieldCh0lctrlmodeShift))
}

const (
	RegisterU0conf0FieldCh1negmodeShift = 24
	RegisterU0conf0FieldCh1negmodeMask  = 0x3000000
)

// GetCh1negmode This register is used to control the mode of channel1's input negedge signal for unit0. 2'd1: increase at the negedge of input signal 2'd2:decrease at the negedge of input signal others:forbidden
func (r *RegisterU0conf0Type) GetCh1negmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU0conf0FieldCh1negmodeMask) >> RegisterU0conf0FieldCh1negmodeShift)
}

// SetCh1negmode This register is used to control the mode of channel1's input negedge signal for unit0. 2'd1: increase at the negedge of input signal 2'd2:decrease at the negedge of input signal others:forbidden
func (r *RegisterU0conf0Type) SetCh1negmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU0conf0FieldCh1negmodeMask)|(uint32(value)<<RegisterU0conf0FieldCh1negmodeShift))
}

const (
	RegisterU0conf0FieldCh1posmodeShift = 26
	RegisterU0conf0FieldCh1posmodeMask  = 0xc000000
)

// GetCh1posmode This register is used to control the mode of channel1's input posedge signal for unit0. 2'd1: increase at the posedge of input signal 2'd2:decrease at the posedge of input signal others:forbidden
func (r *RegisterU0conf0Type) GetCh1posmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU0conf0FieldCh1posmodeMask) >> RegisterU0conf0FieldCh1posmodeShift)
}

// SetCh1posmode This register is used to control the mode of channel1's input posedge signal for unit0. 2'd1: increase at the posedge of input signal 2'd2:decrease at the posedge of input signal others:forbidden
func (r *RegisterU0conf0Type) SetCh1posmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU0conf0FieldCh1posmodeMask)|(uint32(value)<<RegisterU0conf0FieldCh1posmodeShift))
}

const (
	RegisterU0conf0FieldCh1hctrlmodeShift = 28
	RegisterU0conf0FieldCh1hctrlmodeMask  = 0x30000000
)

// GetCh1hctrlmode This register is used to control the mode of channel1's high control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU0conf0Type) GetCh1hctrlmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU0conf0FieldCh1hctrlmodeMask) >> RegisterU0conf0FieldCh1hctrlmodeShift)
}

// SetCh1hctrlmode This register is used to control the mode of channel1's high control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU0conf0Type) SetCh1hctrlmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU0conf0FieldCh1hctrlmodeMask)|(uint32(value)<<RegisterU0conf0FieldCh1hctrlmodeShift))
}

const (
	RegisterU0conf0FieldCh1lctrlmodeShift = 30
	RegisterU0conf0FieldCh1lctrlmodeMask  = 0xc0000000
)

// GetCh1lctrlmode This register is used to control the mode of channel1's low control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU0conf0Type) GetCh1lctrlmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU0conf0FieldCh1lctrlmodeMask) >> RegisterU0conf0FieldCh1lctrlmodeShift)
}

// SetCh1lctrlmode This register is used to control the mode of channel1's low control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU0conf0Type) SetCh1lctrlmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU0conf0FieldCh1lctrlmodeMask)|(uint32(value)<<RegisterU0conf0FieldCh1lctrlmodeShift))
}

type RegisterU0conf1Type uint32

func (r *RegisterU0conf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterU0conf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterU0conf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterU0conf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterU0conf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterU0conf1FieldCntthres0Shift = 0
	RegisterU0conf1FieldCntthres0Mask  = 0xffff
)

// GetCntthres0 This register is used to configure thres0 value for unit0.
func (r *RegisterU0conf1Type) GetCntthres0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU0conf1FieldCntthres0Mask) >> RegisterU0conf1FieldCntthres0Shift)
}

// SetCntthres0 This register is used to configure thres0 value for unit0.
func (r *RegisterU0conf1Type) SetCntthres0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU0conf1FieldCntthres0Mask)|(uint32(value)<<RegisterU0conf1FieldCntthres0Shift))
}

const (
	RegisterU0conf1FieldCntthres1Shift = 16
	RegisterU0conf1FieldCntthres1Mask  = 0xffff0000
)

// GetCntthres1 This register is used to configure thres1 value for unit0.
func (r *RegisterU0conf1Type) GetCntthres1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU0conf1FieldCntthres1Mask) >> RegisterU0conf1FieldCntthres1Shift)
}

// SetCntthres1 This register is used to configure thres1 value for unit0.
func (r *RegisterU0conf1Type) SetCntthres1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU0conf1FieldCntthres1Mask)|(uint32(value)<<RegisterU0conf1FieldCntthres1Shift))
}

type RegisterU0conf2Type uint32

func (r *RegisterU0conf2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterU0conf2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterU0conf2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterU0conf2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterU0conf2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterU0conf2FieldCnthlimShift = 0
	RegisterU0conf2FieldCnthlimMask  = 0xffff
)

// GetCnthlim This register is used to configure thr_h_lim value for unit0.
func (r *RegisterU0conf2Type) GetCnthlim() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU0conf2FieldCnthlimMask) >> RegisterU0conf2FieldCnthlimShift)
}

// SetCnthlim This register is used to configure thr_h_lim value for unit0.
func (r *RegisterU0conf2Type) SetCnthlim(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU0conf2FieldCnthlimMask)|(uint32(value)<<RegisterU0conf2FieldCnthlimShift))
}

const (
	RegisterU0conf2FieldCntllimShift = 16
	RegisterU0conf2FieldCntllimMask  = 0xffff0000
)

// GetCntllim This register is used to confiugre thr_l_lim value for unit0.
func (r *RegisterU0conf2Type) GetCntllim() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU0conf2FieldCntllimMask) >> RegisterU0conf2FieldCntllimShift)
}

// SetCntllim This register is used to confiugre thr_l_lim value for unit0.
func (r *RegisterU0conf2Type) SetCntllim(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU0conf2FieldCntllimMask)|(uint32(value)<<RegisterU0conf2FieldCntllimShift))
}

type RegisterU1conf0Type uint32

func (r *RegisterU1conf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterU1conf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterU1conf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterU1conf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterU1conf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterU1conf0FieldFilterthresShift = 0
	RegisterU1conf0FieldFilterthresMask  = 0x3ff
)

// GetFilterthres This register is used to filter pluse whose width is smaller than this value for unit0.
func (r *RegisterU1conf0Type) GetFilterthres() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU1conf0FieldFilterthresMask) >> RegisterU1conf0FieldFilterthresShift)
}

// SetFilterthres This register is used to filter pluse whose width is smaller than this value for unit0.
func (r *RegisterU1conf0Type) SetFilterthres(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU1conf0FieldFilterthresMask)|(uint32(value)<<RegisterU1conf0FieldFilterthresShift))
}

const (
	RegisterU1conf0FieldFilterenShift = 10
	RegisterU1conf0FieldFilterenMask  = 0x400
)

// GetFilteren This is the enable bit for filtering input signals for unit0.
func (r *RegisterU1conf0Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU1conf0FieldFilterenMask) != 0
}

// SetFilteren This is the enable bit for filtering input signals for unit0.
func (r *RegisterU1conf0Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU1conf0FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU1conf0FieldFilterenMask)
	}
}

const (
	RegisterU1conf0FieldThrzeroenShift = 11
	RegisterU1conf0FieldThrzeroenMask  = 0x800
)

// GetThrzeroen This is the enable bit for comparing unit0's count with 0 value.
func (r *RegisterU1conf0Type) GetThrzeroen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU1conf0FieldThrzeroenMask) != 0
}

// SetThrzeroen This is the enable bit for comparing unit0's count with 0 value.
func (r *RegisterU1conf0Type) SetThrzeroen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU1conf0FieldThrzeroenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU1conf0FieldThrzeroenMask)
	}
}

const (
	RegisterU1conf0FieldThrhlimenShift = 12
	RegisterU1conf0FieldThrhlimenMask  = 0x1000
)

// GetThrhlimen This is the enable bit for comparing unit0's count with thr_h_lim value.
func (r *RegisterU1conf0Type) GetThrhlimen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU1conf0FieldThrhlimenMask) != 0
}

// SetThrhlimen This is the enable bit for comparing unit0's count with thr_h_lim value.
func (r *RegisterU1conf0Type) SetThrhlimen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU1conf0FieldThrhlimenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU1conf0FieldThrhlimenMask)
	}
}

const (
	RegisterU1conf0FieldThrllimenShift = 13
	RegisterU1conf0FieldThrllimenMask  = 0x2000
)

// GetThrllimen This is the enable bit for comparing unit0's count with thr_l_lim value.
func (r *RegisterU1conf0Type) GetThrllimen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU1conf0FieldThrllimenMask) != 0
}

// SetThrllimen This is the enable bit for comparing unit0's count with thr_l_lim value.
func (r *RegisterU1conf0Type) SetThrllimen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU1conf0FieldThrllimenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU1conf0FieldThrllimenMask)
	}
}

const (
	RegisterU1conf0FieldThrthres0enShift = 14
	RegisterU1conf0FieldThrthres0enMask  = 0x4000
)

// GetThrthres0en This is the enable bit for comparing unit0's count with thres0 value.
func (r *RegisterU1conf0Type) GetThrthres0en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU1conf0FieldThrthres0enMask) != 0
}

// SetThrthres0en This is the enable bit for comparing unit0's count with thres0 value.
func (r *RegisterU1conf0Type) SetThrthres0en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU1conf0FieldThrthres0enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU1conf0FieldThrthres0enMask)
	}
}

const (
	RegisterU1conf0FieldThrthres1enShift = 15
	RegisterU1conf0FieldThrthres1enMask  = 0x8000
)

// GetThrthres1en This is the enable bit for comparing unit0's count with thres1 value .
func (r *RegisterU1conf0Type) GetThrthres1en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU1conf0FieldThrthres1enMask) != 0
}

// SetThrthres1en This is the enable bit for comparing unit0's count with thres1 value .
func (r *RegisterU1conf0Type) SetThrthres1en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU1conf0FieldThrthres1enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU1conf0FieldThrthres1enMask)
	}
}

const (
	RegisterU1conf0FieldCh0negmodeShift = 16
	RegisterU1conf0FieldCh0negmodeMask  = 0x30000
)

// GetCh0negmode This register is used to control the mode of channel0's input negedge signal for unit0. 2'd1: increase at the negedge of input signal 2'd2:decrease at the negedge of input signal others:forbidden
func (r *RegisterU1conf0Type) GetCh0negmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU1conf0FieldCh0negmodeMask) >> RegisterU1conf0FieldCh0negmodeShift)
}

// SetCh0negmode This register is used to control the mode of channel0's input negedge signal for unit0. 2'd1: increase at the negedge of input signal 2'd2:decrease at the negedge of input signal others:forbidden
func (r *RegisterU1conf0Type) SetCh0negmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU1conf0FieldCh0negmodeMask)|(uint32(value)<<RegisterU1conf0FieldCh0negmodeShift))
}

const (
	RegisterU1conf0FieldCh0posmodeShift = 18
	RegisterU1conf0FieldCh0posmodeMask  = 0xc0000
)

// GetCh0posmode This register is used to control the mode of channel0's input posedge signal for unit0. 2'd1: increase at the posedge of input signal 2'd2:decrease at the posedge of input signal others:forbidden
func (r *RegisterU1conf0Type) GetCh0posmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU1conf0FieldCh0posmodeMask) >> RegisterU1conf0FieldCh0posmodeShift)
}

// SetCh0posmode This register is used to control the mode of channel0's input posedge signal for unit0. 2'd1: increase at the posedge of input signal 2'd2:decrease at the posedge of input signal others:forbidden
func (r *RegisterU1conf0Type) SetCh0posmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU1conf0FieldCh0posmodeMask)|(uint32(value)<<RegisterU1conf0FieldCh0posmodeShift))
}

const (
	RegisterU1conf0FieldCh0hctrlmodeShift = 20
	RegisterU1conf0FieldCh0hctrlmodeMask  = 0x300000
)

// GetCh0hctrlmode This register is used to control the mode of channel0's high control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU1conf0Type) GetCh0hctrlmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU1conf0FieldCh0hctrlmodeMask) >> RegisterU1conf0FieldCh0hctrlmodeShift)
}

// SetCh0hctrlmode This register is used to control the mode of channel0's high control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU1conf0Type) SetCh0hctrlmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU1conf0FieldCh0hctrlmodeMask)|(uint32(value)<<RegisterU1conf0FieldCh0hctrlmodeShift))
}

const (
	RegisterU1conf0FieldCh0lctrlmodeShift = 22
	RegisterU1conf0FieldCh0lctrlmodeMask  = 0xc00000
)

// GetCh0lctrlmode This register is used to control the mode of channel0's low control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU1conf0Type) GetCh0lctrlmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU1conf0FieldCh0lctrlmodeMask) >> RegisterU1conf0FieldCh0lctrlmodeShift)
}

// SetCh0lctrlmode This register is used to control the mode of channel0's low control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU1conf0Type) SetCh0lctrlmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU1conf0FieldCh0lctrlmodeMask)|(uint32(value)<<RegisterU1conf0FieldCh0lctrlmodeShift))
}

const (
	RegisterU1conf0FieldCh1negmodeShift = 24
	RegisterU1conf0FieldCh1negmodeMask  = 0x3000000
)

// GetCh1negmode This register is used to control the mode of channel1's input negedge signal for unit0. 2'd1: increase at the negedge of input signal 2'd2:decrease at the negedge of input signal others:forbidden
func (r *RegisterU1conf0Type) GetCh1negmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU1conf0FieldCh1negmodeMask) >> RegisterU1conf0FieldCh1negmodeShift)
}

// SetCh1negmode This register is used to control the mode of channel1's input negedge signal for unit0. 2'd1: increase at the negedge of input signal 2'd2:decrease at the negedge of input signal others:forbidden
func (r *RegisterU1conf0Type) SetCh1negmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU1conf0FieldCh1negmodeMask)|(uint32(value)<<RegisterU1conf0FieldCh1negmodeShift))
}

const (
	RegisterU1conf0FieldCh1posmodeShift = 26
	RegisterU1conf0FieldCh1posmodeMask  = 0xc000000
)

// GetCh1posmode This register is used to control the mode of channel1's input posedge signal for unit0. 2'd1: increase at the posedge of input signal 2'd2:decrease at the posedge of input signal others:forbidden
func (r *RegisterU1conf0Type) GetCh1posmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU1conf0FieldCh1posmodeMask) >> RegisterU1conf0FieldCh1posmodeShift)
}

// SetCh1posmode This register is used to control the mode of channel1's input posedge signal for unit0. 2'd1: increase at the posedge of input signal 2'd2:decrease at the posedge of input signal others:forbidden
func (r *RegisterU1conf0Type) SetCh1posmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU1conf0FieldCh1posmodeMask)|(uint32(value)<<RegisterU1conf0FieldCh1posmodeShift))
}

const (
	RegisterU1conf0FieldCh1hctrlmodeShift = 28
	RegisterU1conf0FieldCh1hctrlmodeMask  = 0x30000000
)

// GetCh1hctrlmode This register is used to control the mode of channel1's high control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU1conf0Type) GetCh1hctrlmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU1conf0FieldCh1hctrlmodeMask) >> RegisterU1conf0FieldCh1hctrlmodeShift)
}

// SetCh1hctrlmode This register is used to control the mode of channel1's high control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU1conf0Type) SetCh1hctrlmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU1conf0FieldCh1hctrlmodeMask)|(uint32(value)<<RegisterU1conf0FieldCh1hctrlmodeShift))
}

const (
	RegisterU1conf0FieldCh1lctrlmodeShift = 30
	RegisterU1conf0FieldCh1lctrlmodeMask  = 0xc0000000
)

// GetCh1lctrlmode This register is used to control the mode of channel1's low control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU1conf0Type) GetCh1lctrlmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU1conf0FieldCh1lctrlmodeMask) >> RegisterU1conf0FieldCh1lctrlmodeShift)
}

// SetCh1lctrlmode This register is used to control the mode of channel1's low control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU1conf0Type) SetCh1lctrlmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU1conf0FieldCh1lctrlmodeMask)|(uint32(value)<<RegisterU1conf0FieldCh1lctrlmodeShift))
}

type RegisterU1conf1Type uint32

func (r *RegisterU1conf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterU1conf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterU1conf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterU1conf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterU1conf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterU1conf1FieldCntthres0Shift = 0
	RegisterU1conf1FieldCntthres0Mask  = 0xffff
)

// GetCntthres0 This register is used to configure thres0 value for unit0.
func (r *RegisterU1conf1Type) GetCntthres0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU1conf1FieldCntthres0Mask) >> RegisterU1conf1FieldCntthres0Shift)
}

// SetCntthres0 This register is used to configure thres0 value for unit0.
func (r *RegisterU1conf1Type) SetCntthres0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU1conf1FieldCntthres0Mask)|(uint32(value)<<RegisterU1conf1FieldCntthres0Shift))
}

const (
	RegisterU1conf1FieldCntthres1Shift = 16
	RegisterU1conf1FieldCntthres1Mask  = 0xffff0000
)

// GetCntthres1 This register is used to configure thres1 value for unit0.
func (r *RegisterU1conf1Type) GetCntthres1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU1conf1FieldCntthres1Mask) >> RegisterU1conf1FieldCntthres1Shift)
}

// SetCntthres1 This register is used to configure thres1 value for unit0.
func (r *RegisterU1conf1Type) SetCntthres1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU1conf1FieldCntthres1Mask)|(uint32(value)<<RegisterU1conf1FieldCntthres1Shift))
}

type RegisterU1conf2Type uint32

func (r *RegisterU1conf2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterU1conf2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterU1conf2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterU1conf2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterU1conf2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterU1conf2FieldCnthlimShift = 0
	RegisterU1conf2FieldCnthlimMask  = 0xffff
)

// GetCnthlim This register is used to configure thr_h_lim value for unit0.
func (r *RegisterU1conf2Type) GetCnthlim() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU1conf2FieldCnthlimMask) >> RegisterU1conf2FieldCnthlimShift)
}

// SetCnthlim This register is used to configure thr_h_lim value for unit0.
func (r *RegisterU1conf2Type) SetCnthlim(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU1conf2FieldCnthlimMask)|(uint32(value)<<RegisterU1conf2FieldCnthlimShift))
}

const (
	RegisterU1conf2FieldCntllimShift = 16
	RegisterU1conf2FieldCntllimMask  = 0xffff0000
)

// GetCntllim This register is used to confiugre thr_l_lim value for unit0.
func (r *RegisterU1conf2Type) GetCntllim() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU1conf2FieldCntllimMask) >> RegisterU1conf2FieldCntllimShift)
}

// SetCntllim This register is used to confiugre thr_l_lim value for unit0.
func (r *RegisterU1conf2Type) SetCntllim(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU1conf2FieldCntllimMask)|(uint32(value)<<RegisterU1conf2FieldCntllimShift))
}

type RegisterU2conf0Type uint32

func (r *RegisterU2conf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterU2conf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterU2conf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterU2conf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterU2conf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterU2conf0FieldFilterthresShift = 0
	RegisterU2conf0FieldFilterthresMask  = 0x3ff
)

// GetFilterthres This register is used to filter pluse whose width is smaller than this value for unit0.
func (r *RegisterU2conf0Type) GetFilterthres() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU2conf0FieldFilterthresMask) >> RegisterU2conf0FieldFilterthresShift)
}

// SetFilterthres This register is used to filter pluse whose width is smaller than this value for unit0.
func (r *RegisterU2conf0Type) SetFilterthres(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU2conf0FieldFilterthresMask)|(uint32(value)<<RegisterU2conf0FieldFilterthresShift))
}

const (
	RegisterU2conf0FieldFilterenShift = 10
	RegisterU2conf0FieldFilterenMask  = 0x400
)

// GetFilteren This is the enable bit for filtering input signals for unit0.
func (r *RegisterU2conf0Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU2conf0FieldFilterenMask) != 0
}

// SetFilteren This is the enable bit for filtering input signals for unit0.
func (r *RegisterU2conf0Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU2conf0FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU2conf0FieldFilterenMask)
	}
}

const (
	RegisterU2conf0FieldThrzeroenShift = 11
	RegisterU2conf0FieldThrzeroenMask  = 0x800
)

// GetThrzeroen This is the enable bit for comparing unit0's count with 0 value.
func (r *RegisterU2conf0Type) GetThrzeroen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU2conf0FieldThrzeroenMask) != 0
}

// SetThrzeroen This is the enable bit for comparing unit0's count with 0 value.
func (r *RegisterU2conf0Type) SetThrzeroen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU2conf0FieldThrzeroenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU2conf0FieldThrzeroenMask)
	}
}

const (
	RegisterU2conf0FieldThrhlimenShift = 12
	RegisterU2conf0FieldThrhlimenMask  = 0x1000
)

// GetThrhlimen This is the enable bit for comparing unit0's count with thr_h_lim value.
func (r *RegisterU2conf0Type) GetThrhlimen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU2conf0FieldThrhlimenMask) != 0
}

// SetThrhlimen This is the enable bit for comparing unit0's count with thr_h_lim value.
func (r *RegisterU2conf0Type) SetThrhlimen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU2conf0FieldThrhlimenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU2conf0FieldThrhlimenMask)
	}
}

const (
	RegisterU2conf0FieldThrllimenShift = 13
	RegisterU2conf0FieldThrllimenMask  = 0x2000
)

// GetThrllimen This is the enable bit for comparing unit0's count with thr_l_lim value.
func (r *RegisterU2conf0Type) GetThrllimen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU2conf0FieldThrllimenMask) != 0
}

// SetThrllimen This is the enable bit for comparing unit0's count with thr_l_lim value.
func (r *RegisterU2conf0Type) SetThrllimen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU2conf0FieldThrllimenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU2conf0FieldThrllimenMask)
	}
}

const (
	RegisterU2conf0FieldThrthres0enShift = 14
	RegisterU2conf0FieldThrthres0enMask  = 0x4000
)

// GetThrthres0en This is the enable bit for comparing unit0's count with thres0 value.
func (r *RegisterU2conf0Type) GetThrthres0en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU2conf0FieldThrthres0enMask) != 0
}

// SetThrthres0en This is the enable bit for comparing unit0's count with thres0 value.
func (r *RegisterU2conf0Type) SetThrthres0en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU2conf0FieldThrthres0enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU2conf0FieldThrthres0enMask)
	}
}

const (
	RegisterU2conf0FieldThrthres1enShift = 15
	RegisterU2conf0FieldThrthres1enMask  = 0x8000
)

// GetThrthres1en This is the enable bit for comparing unit0's count with thres1 value .
func (r *RegisterU2conf0Type) GetThrthres1en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU2conf0FieldThrthres1enMask) != 0
}

// SetThrthres1en This is the enable bit for comparing unit0's count with thres1 value .
func (r *RegisterU2conf0Type) SetThrthres1en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU2conf0FieldThrthres1enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU2conf0FieldThrthres1enMask)
	}
}

const (
	RegisterU2conf0FieldCh0negmodeShift = 16
	RegisterU2conf0FieldCh0negmodeMask  = 0x30000
)

// GetCh0negmode This register is used to control the mode of channel0's input negedge signal for unit0. 2'd1: increase at the negedge of input signal 2'd2:decrease at the negedge of input signal others:forbidden
func (r *RegisterU2conf0Type) GetCh0negmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU2conf0FieldCh0negmodeMask) >> RegisterU2conf0FieldCh0negmodeShift)
}

// SetCh0negmode This register is used to control the mode of channel0's input negedge signal for unit0. 2'd1: increase at the negedge of input signal 2'd2:decrease at the negedge of input signal others:forbidden
func (r *RegisterU2conf0Type) SetCh0negmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU2conf0FieldCh0negmodeMask)|(uint32(value)<<RegisterU2conf0FieldCh0negmodeShift))
}

const (
	RegisterU2conf0FieldCh0posmodeShift = 18
	RegisterU2conf0FieldCh0posmodeMask  = 0xc0000
)

// GetCh0posmode This register is used to control the mode of channel0's input posedge signal for unit0. 2'd1: increase at the posedge of input signal 2'd2:decrease at the posedge of input signal others:forbidden
func (r *RegisterU2conf0Type) GetCh0posmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU2conf0FieldCh0posmodeMask) >> RegisterU2conf0FieldCh0posmodeShift)
}

// SetCh0posmode This register is used to control the mode of channel0's input posedge signal for unit0. 2'd1: increase at the posedge of input signal 2'd2:decrease at the posedge of input signal others:forbidden
func (r *RegisterU2conf0Type) SetCh0posmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU2conf0FieldCh0posmodeMask)|(uint32(value)<<RegisterU2conf0FieldCh0posmodeShift))
}

const (
	RegisterU2conf0FieldCh0hctrlmodeShift = 20
	RegisterU2conf0FieldCh0hctrlmodeMask  = 0x300000
)

// GetCh0hctrlmode This register is used to control the mode of channel0's high control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU2conf0Type) GetCh0hctrlmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU2conf0FieldCh0hctrlmodeMask) >> RegisterU2conf0FieldCh0hctrlmodeShift)
}

// SetCh0hctrlmode This register is used to control the mode of channel0's high control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU2conf0Type) SetCh0hctrlmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU2conf0FieldCh0hctrlmodeMask)|(uint32(value)<<RegisterU2conf0FieldCh0hctrlmodeShift))
}

const (
	RegisterU2conf0FieldCh0lctrlmodeShift = 22
	RegisterU2conf0FieldCh0lctrlmodeMask  = 0xc00000
)

// GetCh0lctrlmode This register is used to control the mode of channel0's low control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU2conf0Type) GetCh0lctrlmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU2conf0FieldCh0lctrlmodeMask) >> RegisterU2conf0FieldCh0lctrlmodeShift)
}

// SetCh0lctrlmode This register is used to control the mode of channel0's low control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU2conf0Type) SetCh0lctrlmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU2conf0FieldCh0lctrlmodeMask)|(uint32(value)<<RegisterU2conf0FieldCh0lctrlmodeShift))
}

const (
	RegisterU2conf0FieldCh1negmodeShift = 24
	RegisterU2conf0FieldCh1negmodeMask  = 0x3000000
)

// GetCh1negmode This register is used to control the mode of channel1's input negedge signal for unit0. 2'd1: increase at the negedge of input signal 2'd2:decrease at the negedge of input signal others:forbidden
func (r *RegisterU2conf0Type) GetCh1negmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU2conf0FieldCh1negmodeMask) >> RegisterU2conf0FieldCh1negmodeShift)
}

// SetCh1negmode This register is used to control the mode of channel1's input negedge signal for unit0. 2'd1: increase at the negedge of input signal 2'd2:decrease at the negedge of input signal others:forbidden
func (r *RegisterU2conf0Type) SetCh1negmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU2conf0FieldCh1negmodeMask)|(uint32(value)<<RegisterU2conf0FieldCh1negmodeShift))
}

const (
	RegisterU2conf0FieldCh1posmodeShift = 26
	RegisterU2conf0FieldCh1posmodeMask  = 0xc000000
)

// GetCh1posmode This register is used to control the mode of channel1's input posedge signal for unit0. 2'd1: increase at the posedge of input signal 2'd2:decrease at the posedge of input signal others:forbidden
func (r *RegisterU2conf0Type) GetCh1posmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU2conf0FieldCh1posmodeMask) >> RegisterU2conf0FieldCh1posmodeShift)
}

// SetCh1posmode This register is used to control the mode of channel1's input posedge signal for unit0. 2'd1: increase at the posedge of input signal 2'd2:decrease at the posedge of input signal others:forbidden
func (r *RegisterU2conf0Type) SetCh1posmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU2conf0FieldCh1posmodeMask)|(uint32(value)<<RegisterU2conf0FieldCh1posmodeShift))
}

const (
	RegisterU2conf0FieldCh1hctrlmodeShift = 28
	RegisterU2conf0FieldCh1hctrlmodeMask  = 0x30000000
)

// GetCh1hctrlmode This register is used to control the mode of channel1's high control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU2conf0Type) GetCh1hctrlmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU2conf0FieldCh1hctrlmodeMask) >> RegisterU2conf0FieldCh1hctrlmodeShift)
}

// SetCh1hctrlmode This register is used to control the mode of channel1's high control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU2conf0Type) SetCh1hctrlmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU2conf0FieldCh1hctrlmodeMask)|(uint32(value)<<RegisterU2conf0FieldCh1hctrlmodeShift))
}

const (
	RegisterU2conf0FieldCh1lctrlmodeShift = 30
	RegisterU2conf0FieldCh1lctrlmodeMask  = 0xc0000000
)

// GetCh1lctrlmode This register is used to control the mode of channel1's low control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU2conf0Type) GetCh1lctrlmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU2conf0FieldCh1lctrlmodeMask) >> RegisterU2conf0FieldCh1lctrlmodeShift)
}

// SetCh1lctrlmode This register is used to control the mode of channel1's low control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU2conf0Type) SetCh1lctrlmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU2conf0FieldCh1lctrlmodeMask)|(uint32(value)<<RegisterU2conf0FieldCh1lctrlmodeShift))
}

type RegisterU2conf1Type uint32

func (r *RegisterU2conf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterU2conf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterU2conf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterU2conf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterU2conf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterU2conf1FieldCntthres0Shift = 0
	RegisterU2conf1FieldCntthres0Mask  = 0xffff
)

// GetCntthres0 This register is used to configure thres0 value for unit0.
func (r *RegisterU2conf1Type) GetCntthres0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU2conf1FieldCntthres0Mask) >> RegisterU2conf1FieldCntthres0Shift)
}

// SetCntthres0 This register is used to configure thres0 value for unit0.
func (r *RegisterU2conf1Type) SetCntthres0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU2conf1FieldCntthres0Mask)|(uint32(value)<<RegisterU2conf1FieldCntthres0Shift))
}

const (
	RegisterU2conf1FieldCntthres1Shift = 16
	RegisterU2conf1FieldCntthres1Mask  = 0xffff0000
)

// GetCntthres1 This register is used to configure thres1 value for unit0.
func (r *RegisterU2conf1Type) GetCntthres1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU2conf1FieldCntthres1Mask) >> RegisterU2conf1FieldCntthres1Shift)
}

// SetCntthres1 This register is used to configure thres1 value for unit0.
func (r *RegisterU2conf1Type) SetCntthres1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU2conf1FieldCntthres1Mask)|(uint32(value)<<RegisterU2conf1FieldCntthres1Shift))
}

type RegisterU2conf2Type uint32

func (r *RegisterU2conf2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterU2conf2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterU2conf2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterU2conf2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterU2conf2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterU2conf2FieldCnthlimShift = 0
	RegisterU2conf2FieldCnthlimMask  = 0xffff
)

// GetCnthlim This register is used to configure thr_h_lim value for unit0.
func (r *RegisterU2conf2Type) GetCnthlim() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU2conf2FieldCnthlimMask) >> RegisterU2conf2FieldCnthlimShift)
}

// SetCnthlim This register is used to configure thr_h_lim value for unit0.
func (r *RegisterU2conf2Type) SetCnthlim(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU2conf2FieldCnthlimMask)|(uint32(value)<<RegisterU2conf2FieldCnthlimShift))
}

const (
	RegisterU2conf2FieldCntllimShift = 16
	RegisterU2conf2FieldCntllimMask  = 0xffff0000
)

// GetCntllim This register is used to confiugre thr_l_lim value for unit0.
func (r *RegisterU2conf2Type) GetCntllim() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU2conf2FieldCntllimMask) >> RegisterU2conf2FieldCntllimShift)
}

// SetCntllim This register is used to confiugre thr_l_lim value for unit0.
func (r *RegisterU2conf2Type) SetCntllim(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU2conf2FieldCntllimMask)|(uint32(value)<<RegisterU2conf2FieldCntllimShift))
}

type RegisterU3conf0Type uint32

func (r *RegisterU3conf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterU3conf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterU3conf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterU3conf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterU3conf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterU3conf0FieldFilterthresShift = 0
	RegisterU3conf0FieldFilterthresMask  = 0x3ff
)

// GetFilterthres This register is used to filter pluse whose width is smaller than this value for unit0.
func (r *RegisterU3conf0Type) GetFilterthres() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU3conf0FieldFilterthresMask) >> RegisterU3conf0FieldFilterthresShift)
}

// SetFilterthres This register is used to filter pluse whose width is smaller than this value for unit0.
func (r *RegisterU3conf0Type) SetFilterthres(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU3conf0FieldFilterthresMask)|(uint32(value)<<RegisterU3conf0FieldFilterthresShift))
}

const (
	RegisterU3conf0FieldFilterenShift = 10
	RegisterU3conf0FieldFilterenMask  = 0x400
)

// GetFilteren This is the enable bit for filtering input signals for unit0.
func (r *RegisterU3conf0Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU3conf0FieldFilterenMask) != 0
}

// SetFilteren This is the enable bit for filtering input signals for unit0.
func (r *RegisterU3conf0Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU3conf0FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU3conf0FieldFilterenMask)
	}
}

const (
	RegisterU3conf0FieldThrzeroenShift = 11
	RegisterU3conf0FieldThrzeroenMask  = 0x800
)

// GetThrzeroen This is the enable bit for comparing unit0's count with 0 value.
func (r *RegisterU3conf0Type) GetThrzeroen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU3conf0FieldThrzeroenMask) != 0
}

// SetThrzeroen This is the enable bit for comparing unit0's count with 0 value.
func (r *RegisterU3conf0Type) SetThrzeroen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU3conf0FieldThrzeroenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU3conf0FieldThrzeroenMask)
	}
}

const (
	RegisterU3conf0FieldThrhlimenShift = 12
	RegisterU3conf0FieldThrhlimenMask  = 0x1000
)

// GetThrhlimen This is the enable bit for comparing unit0's count with thr_h_lim value.
func (r *RegisterU3conf0Type) GetThrhlimen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU3conf0FieldThrhlimenMask) != 0
}

// SetThrhlimen This is the enable bit for comparing unit0's count with thr_h_lim value.
func (r *RegisterU3conf0Type) SetThrhlimen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU3conf0FieldThrhlimenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU3conf0FieldThrhlimenMask)
	}
}

const (
	RegisterU3conf0FieldThrllimenShift = 13
	RegisterU3conf0FieldThrllimenMask  = 0x2000
)

// GetThrllimen This is the enable bit for comparing unit0's count with thr_l_lim value.
func (r *RegisterU3conf0Type) GetThrllimen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU3conf0FieldThrllimenMask) != 0
}

// SetThrllimen This is the enable bit for comparing unit0's count with thr_l_lim value.
func (r *RegisterU3conf0Type) SetThrllimen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU3conf0FieldThrllimenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU3conf0FieldThrllimenMask)
	}
}

const (
	RegisterU3conf0FieldThrthres0enShift = 14
	RegisterU3conf0FieldThrthres0enMask  = 0x4000
)

// GetThrthres0en This is the enable bit for comparing unit0's count with thres0 value.
func (r *RegisterU3conf0Type) GetThrthres0en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU3conf0FieldThrthres0enMask) != 0
}

// SetThrthres0en This is the enable bit for comparing unit0's count with thres0 value.
func (r *RegisterU3conf0Type) SetThrthres0en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU3conf0FieldThrthres0enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU3conf0FieldThrthres0enMask)
	}
}

const (
	RegisterU3conf0FieldThrthres1enShift = 15
	RegisterU3conf0FieldThrthres1enMask  = 0x8000
)

// GetThrthres1en This is the enable bit for comparing unit0's count with thres1 value .
func (r *RegisterU3conf0Type) GetThrthres1en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU3conf0FieldThrthres1enMask) != 0
}

// SetThrthres1en This is the enable bit for comparing unit0's count with thres1 value .
func (r *RegisterU3conf0Type) SetThrthres1en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU3conf0FieldThrthres1enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU3conf0FieldThrthres1enMask)
	}
}

const (
	RegisterU3conf0FieldCh0negmodeShift = 16
	RegisterU3conf0FieldCh0negmodeMask  = 0x30000
)

// GetCh0negmode This register is used to control the mode of channel0's input negedge signal for unit0. 2'd1: increase at the negedge of input signal 2'd2:decrease at the negedge of input signal others:forbidden
func (r *RegisterU3conf0Type) GetCh0negmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU3conf0FieldCh0negmodeMask) >> RegisterU3conf0FieldCh0negmodeShift)
}

// SetCh0negmode This register is used to control the mode of channel0's input negedge signal for unit0. 2'd1: increase at the negedge of input signal 2'd2:decrease at the negedge of input signal others:forbidden
func (r *RegisterU3conf0Type) SetCh0negmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU3conf0FieldCh0negmodeMask)|(uint32(value)<<RegisterU3conf0FieldCh0negmodeShift))
}

const (
	RegisterU3conf0FieldCh0posmodeShift = 18
	RegisterU3conf0FieldCh0posmodeMask  = 0xc0000
)

// GetCh0posmode This register is used to control the mode of channel0's input posedge signal for unit0. 2'd1: increase at the posedge of input signal 2'd2:decrease at the posedge of input signal others:forbidden
func (r *RegisterU3conf0Type) GetCh0posmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU3conf0FieldCh0posmodeMask) >> RegisterU3conf0FieldCh0posmodeShift)
}

// SetCh0posmode This register is used to control the mode of channel0's input posedge signal for unit0. 2'd1: increase at the posedge of input signal 2'd2:decrease at the posedge of input signal others:forbidden
func (r *RegisterU3conf0Type) SetCh0posmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU3conf0FieldCh0posmodeMask)|(uint32(value)<<RegisterU3conf0FieldCh0posmodeShift))
}

const (
	RegisterU3conf0FieldCh0hctrlmodeShift = 20
	RegisterU3conf0FieldCh0hctrlmodeMask  = 0x300000
)

// GetCh0hctrlmode This register is used to control the mode of channel0's high control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU3conf0Type) GetCh0hctrlmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU3conf0FieldCh0hctrlmodeMask) >> RegisterU3conf0FieldCh0hctrlmodeShift)
}

// SetCh0hctrlmode This register is used to control the mode of channel0's high control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU3conf0Type) SetCh0hctrlmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU3conf0FieldCh0hctrlmodeMask)|(uint32(value)<<RegisterU3conf0FieldCh0hctrlmodeShift))
}

const (
	RegisterU3conf0FieldCh0lctrlmodeShift = 22
	RegisterU3conf0FieldCh0lctrlmodeMask  = 0xc00000
)

// GetCh0lctrlmode This register is used to control the mode of channel0's low control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU3conf0Type) GetCh0lctrlmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU3conf0FieldCh0lctrlmodeMask) >> RegisterU3conf0FieldCh0lctrlmodeShift)
}

// SetCh0lctrlmode This register is used to control the mode of channel0's low control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU3conf0Type) SetCh0lctrlmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU3conf0FieldCh0lctrlmodeMask)|(uint32(value)<<RegisterU3conf0FieldCh0lctrlmodeShift))
}

const (
	RegisterU3conf0FieldCh1negmodeShift = 24
	RegisterU3conf0FieldCh1negmodeMask  = 0x3000000
)

// GetCh1negmode This register is used to control the mode of channel1's input negedge signal for unit0. 2'd1: increase at the negedge of input signal 2'd2:decrease at the negedge of input signal others:forbidden
func (r *RegisterU3conf0Type) GetCh1negmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU3conf0FieldCh1negmodeMask) >> RegisterU3conf0FieldCh1negmodeShift)
}

// SetCh1negmode This register is used to control the mode of channel1's input negedge signal for unit0. 2'd1: increase at the negedge of input signal 2'd2:decrease at the negedge of input signal others:forbidden
func (r *RegisterU3conf0Type) SetCh1negmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU3conf0FieldCh1negmodeMask)|(uint32(value)<<RegisterU3conf0FieldCh1negmodeShift))
}

const (
	RegisterU3conf0FieldCh1posmodeShift = 26
	RegisterU3conf0FieldCh1posmodeMask  = 0xc000000
)

// GetCh1posmode This register is used to control the mode of channel1's input posedge signal for unit0. 2'd1: increase at the posedge of input signal 2'd2:decrease at the posedge of input signal others:forbidden
func (r *RegisterU3conf0Type) GetCh1posmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU3conf0FieldCh1posmodeMask) >> RegisterU3conf0FieldCh1posmodeShift)
}

// SetCh1posmode This register is used to control the mode of channel1's input posedge signal for unit0. 2'd1: increase at the posedge of input signal 2'd2:decrease at the posedge of input signal others:forbidden
func (r *RegisterU3conf0Type) SetCh1posmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU3conf0FieldCh1posmodeMask)|(uint32(value)<<RegisterU3conf0FieldCh1posmodeShift))
}

const (
	RegisterU3conf0FieldCh1hctrlmodeShift = 28
	RegisterU3conf0FieldCh1hctrlmodeMask  = 0x30000000
)

// GetCh1hctrlmode This register is used to control the mode of channel1's high control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU3conf0Type) GetCh1hctrlmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU3conf0FieldCh1hctrlmodeMask) >> RegisterU3conf0FieldCh1hctrlmodeShift)
}

// SetCh1hctrlmode This register is used to control the mode of channel1's high control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU3conf0Type) SetCh1hctrlmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU3conf0FieldCh1hctrlmodeMask)|(uint32(value)<<RegisterU3conf0FieldCh1hctrlmodeShift))
}

const (
	RegisterU3conf0FieldCh1lctrlmodeShift = 30
	RegisterU3conf0FieldCh1lctrlmodeMask  = 0xc0000000
)

// GetCh1lctrlmode This register is used to control the mode of channel1's low control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU3conf0Type) GetCh1lctrlmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU3conf0FieldCh1lctrlmodeMask) >> RegisterU3conf0FieldCh1lctrlmodeShift)
}

// SetCh1lctrlmode This register is used to control the mode of channel1's low control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU3conf0Type) SetCh1lctrlmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU3conf0FieldCh1lctrlmodeMask)|(uint32(value)<<RegisterU3conf0FieldCh1lctrlmodeShift))
}

type RegisterU3conf1Type uint32

func (r *RegisterU3conf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterU3conf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterU3conf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterU3conf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterU3conf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterU3conf1FieldCntthres0Shift = 0
	RegisterU3conf1FieldCntthres0Mask  = 0xffff
)

// GetCntthres0 This register is used to configure thres0 value for unit0.
func (r *RegisterU3conf1Type) GetCntthres0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU3conf1FieldCntthres0Mask) >> RegisterU3conf1FieldCntthres0Shift)
}

// SetCntthres0 This register is used to configure thres0 value for unit0.
func (r *RegisterU3conf1Type) SetCntthres0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU3conf1FieldCntthres0Mask)|(uint32(value)<<RegisterU3conf1FieldCntthres0Shift))
}

const (
	RegisterU3conf1FieldCntthres1Shift = 16
	RegisterU3conf1FieldCntthres1Mask  = 0xffff0000
)

// GetCntthres1 This register is used to configure thres1 value for unit0.
func (r *RegisterU3conf1Type) GetCntthres1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU3conf1FieldCntthres1Mask) >> RegisterU3conf1FieldCntthres1Shift)
}

// SetCntthres1 This register is used to configure thres1 value for unit0.
func (r *RegisterU3conf1Type) SetCntthres1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU3conf1FieldCntthres1Mask)|(uint32(value)<<RegisterU3conf1FieldCntthres1Shift))
}

type RegisterU3conf2Type uint32

func (r *RegisterU3conf2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterU3conf2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterU3conf2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterU3conf2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterU3conf2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterU3conf2FieldCnthlimShift = 0
	RegisterU3conf2FieldCnthlimMask  = 0xffff
)

// GetCnthlim This register is used to configure thr_h_lim value for unit0.
func (r *RegisterU3conf2Type) GetCnthlim() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU3conf2FieldCnthlimMask) >> RegisterU3conf2FieldCnthlimShift)
}

// SetCnthlim This register is used to configure thr_h_lim value for unit0.
func (r *RegisterU3conf2Type) SetCnthlim(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU3conf2FieldCnthlimMask)|(uint32(value)<<RegisterU3conf2FieldCnthlimShift))
}

const (
	RegisterU3conf2FieldCntllimShift = 16
	RegisterU3conf2FieldCntllimMask  = 0xffff0000
)

// GetCntllim This register is used to confiugre thr_l_lim value for unit0.
func (r *RegisterU3conf2Type) GetCntllim() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU3conf2FieldCntllimMask) >> RegisterU3conf2FieldCntllimShift)
}

// SetCntllim This register is used to confiugre thr_l_lim value for unit0.
func (r *RegisterU3conf2Type) SetCntllim(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU3conf2FieldCntllimMask)|(uint32(value)<<RegisterU3conf2FieldCntllimShift))
}

type RegisterU4conf0Type uint32

func (r *RegisterU4conf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterU4conf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterU4conf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterU4conf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterU4conf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterU4conf0FieldFilterthresShift = 0
	RegisterU4conf0FieldFilterthresMask  = 0x3ff
)

// GetFilterthres This register is used to filter pluse whose width is smaller than this value for unit0.
func (r *RegisterU4conf0Type) GetFilterthres() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU4conf0FieldFilterthresMask) >> RegisterU4conf0FieldFilterthresShift)
}

// SetFilterthres This register is used to filter pluse whose width is smaller than this value for unit0.
func (r *RegisterU4conf0Type) SetFilterthres(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU4conf0FieldFilterthresMask)|(uint32(value)<<RegisterU4conf0FieldFilterthresShift))
}

const (
	RegisterU4conf0FieldFilterenShift = 10
	RegisterU4conf0FieldFilterenMask  = 0x400
)

// GetFilteren This is the enable bit for filtering input signals for unit0.
func (r *RegisterU4conf0Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU4conf0FieldFilterenMask) != 0
}

// SetFilteren This is the enable bit for filtering input signals for unit0.
func (r *RegisterU4conf0Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU4conf0FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU4conf0FieldFilterenMask)
	}
}

const (
	RegisterU4conf0FieldThrzeroenShift = 11
	RegisterU4conf0FieldThrzeroenMask  = 0x800
)

// GetThrzeroen This is the enable bit for comparing unit0's count with 0 value.
func (r *RegisterU4conf0Type) GetThrzeroen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU4conf0FieldThrzeroenMask) != 0
}

// SetThrzeroen This is the enable bit for comparing unit0's count with 0 value.
func (r *RegisterU4conf0Type) SetThrzeroen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU4conf0FieldThrzeroenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU4conf0FieldThrzeroenMask)
	}
}

const (
	RegisterU4conf0FieldThrhlimenShift = 12
	RegisterU4conf0FieldThrhlimenMask  = 0x1000
)

// GetThrhlimen This is the enable bit for comparing unit0's count with thr_h_lim value.
func (r *RegisterU4conf0Type) GetThrhlimen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU4conf0FieldThrhlimenMask) != 0
}

// SetThrhlimen This is the enable bit for comparing unit0's count with thr_h_lim value.
func (r *RegisterU4conf0Type) SetThrhlimen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU4conf0FieldThrhlimenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU4conf0FieldThrhlimenMask)
	}
}

const (
	RegisterU4conf0FieldThrllimenShift = 13
	RegisterU4conf0FieldThrllimenMask  = 0x2000
)

// GetThrllimen This is the enable bit for comparing unit0's count with thr_l_lim value.
func (r *RegisterU4conf0Type) GetThrllimen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU4conf0FieldThrllimenMask) != 0
}

// SetThrllimen This is the enable bit for comparing unit0's count with thr_l_lim value.
func (r *RegisterU4conf0Type) SetThrllimen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU4conf0FieldThrllimenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU4conf0FieldThrllimenMask)
	}
}

const (
	RegisterU4conf0FieldThrthres0enShift = 14
	RegisterU4conf0FieldThrthres0enMask  = 0x4000
)

// GetThrthres0en This is the enable bit for comparing unit0's count with thres0 value.
func (r *RegisterU4conf0Type) GetThrthres0en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU4conf0FieldThrthres0enMask) != 0
}

// SetThrthres0en This is the enable bit for comparing unit0's count with thres0 value.
func (r *RegisterU4conf0Type) SetThrthres0en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU4conf0FieldThrthres0enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU4conf0FieldThrthres0enMask)
	}
}

const (
	RegisterU4conf0FieldThrthres1enShift = 15
	RegisterU4conf0FieldThrthres1enMask  = 0x8000
)

// GetThrthres1en This is the enable bit for comparing unit0's count with thres1 value .
func (r *RegisterU4conf0Type) GetThrthres1en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU4conf0FieldThrthres1enMask) != 0
}

// SetThrthres1en This is the enable bit for comparing unit0's count with thres1 value .
func (r *RegisterU4conf0Type) SetThrthres1en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU4conf0FieldThrthres1enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU4conf0FieldThrthres1enMask)
	}
}

const (
	RegisterU4conf0FieldCh0negmodeShift = 16
	RegisterU4conf0FieldCh0negmodeMask  = 0x30000
)

// GetCh0negmode This register is used to control the mode of channel0's input negedge signal for unit0. 2'd1: increase at the negedge of input signal 2'd2:decrease at the negedge of input signal others:forbidden
func (r *RegisterU4conf0Type) GetCh0negmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU4conf0FieldCh0negmodeMask) >> RegisterU4conf0FieldCh0negmodeShift)
}

// SetCh0negmode This register is used to control the mode of channel0's input negedge signal for unit0. 2'd1: increase at the negedge of input signal 2'd2:decrease at the negedge of input signal others:forbidden
func (r *RegisterU4conf0Type) SetCh0negmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU4conf0FieldCh0negmodeMask)|(uint32(value)<<RegisterU4conf0FieldCh0negmodeShift))
}

const (
	RegisterU4conf0FieldCh0posmodeShift = 18
	RegisterU4conf0FieldCh0posmodeMask  = 0xc0000
)

// GetCh0posmode This register is used to control the mode of channel0's input posedge signal for unit0. 2'd1: increase at the posedge of input signal 2'd2:decrease at the posedge of input signal others:forbidden
func (r *RegisterU4conf0Type) GetCh0posmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU4conf0FieldCh0posmodeMask) >> RegisterU4conf0FieldCh0posmodeShift)
}

// SetCh0posmode This register is used to control the mode of channel0's input posedge signal for unit0. 2'd1: increase at the posedge of input signal 2'd2:decrease at the posedge of input signal others:forbidden
func (r *RegisterU4conf0Type) SetCh0posmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU4conf0FieldCh0posmodeMask)|(uint32(value)<<RegisterU4conf0FieldCh0posmodeShift))
}

const (
	RegisterU4conf0FieldCh0hctrlmodeShift = 20
	RegisterU4conf0FieldCh0hctrlmodeMask  = 0x300000
)

// GetCh0hctrlmode This register is used to control the mode of channel0's high control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU4conf0Type) GetCh0hctrlmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU4conf0FieldCh0hctrlmodeMask) >> RegisterU4conf0FieldCh0hctrlmodeShift)
}

// SetCh0hctrlmode This register is used to control the mode of channel0's high control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU4conf0Type) SetCh0hctrlmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU4conf0FieldCh0hctrlmodeMask)|(uint32(value)<<RegisterU4conf0FieldCh0hctrlmodeShift))
}

const (
	RegisterU4conf0FieldCh0lctrlmodeShift = 22
	RegisterU4conf0FieldCh0lctrlmodeMask  = 0xc00000
)

// GetCh0lctrlmode This register is used to control the mode of channel0's low control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU4conf0Type) GetCh0lctrlmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU4conf0FieldCh0lctrlmodeMask) >> RegisterU4conf0FieldCh0lctrlmodeShift)
}

// SetCh0lctrlmode This register is used to control the mode of channel0's low control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU4conf0Type) SetCh0lctrlmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU4conf0FieldCh0lctrlmodeMask)|(uint32(value)<<RegisterU4conf0FieldCh0lctrlmodeShift))
}

const (
	RegisterU4conf0FieldCh1negmodeShift = 24
	RegisterU4conf0FieldCh1negmodeMask  = 0x3000000
)

// GetCh1negmode This register is used to control the mode of channel1's input negedge signal for unit0. 2'd1: increase at the negedge of input signal 2'd2:decrease at the negedge of input signal others:forbidden
func (r *RegisterU4conf0Type) GetCh1negmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU4conf0FieldCh1negmodeMask) >> RegisterU4conf0FieldCh1negmodeShift)
}

// SetCh1negmode This register is used to control the mode of channel1's input negedge signal for unit0. 2'd1: increase at the negedge of input signal 2'd2:decrease at the negedge of input signal others:forbidden
func (r *RegisterU4conf0Type) SetCh1negmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU4conf0FieldCh1negmodeMask)|(uint32(value)<<RegisterU4conf0FieldCh1negmodeShift))
}

const (
	RegisterU4conf0FieldCh1posmodeShift = 26
	RegisterU4conf0FieldCh1posmodeMask  = 0xc000000
)

// GetCh1posmode This register is used to control the mode of channel1's input posedge signal for unit0. 2'd1: increase at the posedge of input signal 2'd2:decrease at the posedge of input signal others:forbidden
func (r *RegisterU4conf0Type) GetCh1posmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU4conf0FieldCh1posmodeMask) >> RegisterU4conf0FieldCh1posmodeShift)
}

// SetCh1posmode This register is used to control the mode of channel1's input posedge signal for unit0. 2'd1: increase at the posedge of input signal 2'd2:decrease at the posedge of input signal others:forbidden
func (r *RegisterU4conf0Type) SetCh1posmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU4conf0FieldCh1posmodeMask)|(uint32(value)<<RegisterU4conf0FieldCh1posmodeShift))
}

const (
	RegisterU4conf0FieldCh1hctrlmodeShift = 28
	RegisterU4conf0FieldCh1hctrlmodeMask  = 0x30000000
)

// GetCh1hctrlmode This register is used to control the mode of channel1's high control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU4conf0Type) GetCh1hctrlmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU4conf0FieldCh1hctrlmodeMask) >> RegisterU4conf0FieldCh1hctrlmodeShift)
}

// SetCh1hctrlmode This register is used to control the mode of channel1's high control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU4conf0Type) SetCh1hctrlmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU4conf0FieldCh1hctrlmodeMask)|(uint32(value)<<RegisterU4conf0FieldCh1hctrlmodeShift))
}

const (
	RegisterU4conf0FieldCh1lctrlmodeShift = 30
	RegisterU4conf0FieldCh1lctrlmodeMask  = 0xc0000000
)

// GetCh1lctrlmode This register is used to control the mode of channel1's low control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU4conf0Type) GetCh1lctrlmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU4conf0FieldCh1lctrlmodeMask) >> RegisterU4conf0FieldCh1lctrlmodeShift)
}

// SetCh1lctrlmode This register is used to control the mode of channel1's low control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU4conf0Type) SetCh1lctrlmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU4conf0FieldCh1lctrlmodeMask)|(uint32(value)<<RegisterU4conf0FieldCh1lctrlmodeShift))
}

type RegisterU4conf1Type uint32

func (r *RegisterU4conf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterU4conf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterU4conf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterU4conf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterU4conf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterU4conf1FieldCntthres0Shift = 0
	RegisterU4conf1FieldCntthres0Mask  = 0xffff
)

// GetCntthres0 This register is used to configure thres0 value for unit0.
func (r *RegisterU4conf1Type) GetCntthres0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU4conf1FieldCntthres0Mask) >> RegisterU4conf1FieldCntthres0Shift)
}

// SetCntthres0 This register is used to configure thres0 value for unit0.
func (r *RegisterU4conf1Type) SetCntthres0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU4conf1FieldCntthres0Mask)|(uint32(value)<<RegisterU4conf1FieldCntthres0Shift))
}

const (
	RegisterU4conf1FieldCntthres1Shift = 16
	RegisterU4conf1FieldCntthres1Mask  = 0xffff0000
)

// GetCntthres1 This register is used to configure thres1 value for unit0.
func (r *RegisterU4conf1Type) GetCntthres1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU4conf1FieldCntthres1Mask) >> RegisterU4conf1FieldCntthres1Shift)
}

// SetCntthres1 This register is used to configure thres1 value for unit0.
func (r *RegisterU4conf1Type) SetCntthres1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU4conf1FieldCntthres1Mask)|(uint32(value)<<RegisterU4conf1FieldCntthres1Shift))
}

type RegisterU4conf2Type uint32

func (r *RegisterU4conf2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterU4conf2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterU4conf2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterU4conf2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterU4conf2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterU4conf2FieldCnthlimShift = 0
	RegisterU4conf2FieldCnthlimMask  = 0xffff
)

// GetCnthlim This register is used to configure thr_h_lim value for unit0.
func (r *RegisterU4conf2Type) GetCnthlim() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU4conf2FieldCnthlimMask) >> RegisterU4conf2FieldCnthlimShift)
}

// SetCnthlim This register is used to configure thr_h_lim value for unit0.
func (r *RegisterU4conf2Type) SetCnthlim(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU4conf2FieldCnthlimMask)|(uint32(value)<<RegisterU4conf2FieldCnthlimShift))
}

const (
	RegisterU4conf2FieldCntllimShift = 16
	RegisterU4conf2FieldCntllimMask  = 0xffff0000
)

// GetCntllim This register is used to confiugre thr_l_lim value for unit0.
func (r *RegisterU4conf2Type) GetCntllim() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU4conf2FieldCntllimMask) >> RegisterU4conf2FieldCntllimShift)
}

// SetCntllim This register is used to confiugre thr_l_lim value for unit0.
func (r *RegisterU4conf2Type) SetCntllim(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU4conf2FieldCntllimMask)|(uint32(value)<<RegisterU4conf2FieldCntllimShift))
}

type RegisterU5conf0Type uint32

func (r *RegisterU5conf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterU5conf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterU5conf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterU5conf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterU5conf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterU5conf0FieldFilterthresShift = 0
	RegisterU5conf0FieldFilterthresMask  = 0x3ff
)

// GetFilterthres This register is used to filter pluse whose width is smaller than this value for unit0.
func (r *RegisterU5conf0Type) GetFilterthres() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU5conf0FieldFilterthresMask) >> RegisterU5conf0FieldFilterthresShift)
}

// SetFilterthres This register is used to filter pluse whose width is smaller than this value for unit0.
func (r *RegisterU5conf0Type) SetFilterthres(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU5conf0FieldFilterthresMask)|(uint32(value)<<RegisterU5conf0FieldFilterthresShift))
}

const (
	RegisterU5conf0FieldFilterenShift = 10
	RegisterU5conf0FieldFilterenMask  = 0x400
)

// GetFilteren This is the enable bit for filtering input signals for unit0.
func (r *RegisterU5conf0Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU5conf0FieldFilterenMask) != 0
}

// SetFilteren This is the enable bit for filtering input signals for unit0.
func (r *RegisterU5conf0Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU5conf0FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU5conf0FieldFilterenMask)
	}
}

const (
	RegisterU5conf0FieldThrzeroenShift = 11
	RegisterU5conf0FieldThrzeroenMask  = 0x800
)

// GetThrzeroen This is the enable bit for comparing unit0's count with 0 value.
func (r *RegisterU5conf0Type) GetThrzeroen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU5conf0FieldThrzeroenMask) != 0
}

// SetThrzeroen This is the enable bit for comparing unit0's count with 0 value.
func (r *RegisterU5conf0Type) SetThrzeroen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU5conf0FieldThrzeroenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU5conf0FieldThrzeroenMask)
	}
}

const (
	RegisterU5conf0FieldThrhlimenShift = 12
	RegisterU5conf0FieldThrhlimenMask  = 0x1000
)

// GetThrhlimen This is the enable bit for comparing unit0's count with thr_h_lim value.
func (r *RegisterU5conf0Type) GetThrhlimen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU5conf0FieldThrhlimenMask) != 0
}

// SetThrhlimen This is the enable bit for comparing unit0's count with thr_h_lim value.
func (r *RegisterU5conf0Type) SetThrhlimen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU5conf0FieldThrhlimenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU5conf0FieldThrhlimenMask)
	}
}

const (
	RegisterU5conf0FieldThrllimenShift = 13
	RegisterU5conf0FieldThrllimenMask  = 0x2000
)

// GetThrllimen This is the enable bit for comparing unit0's count with thr_l_lim value.
func (r *RegisterU5conf0Type) GetThrllimen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU5conf0FieldThrllimenMask) != 0
}

// SetThrllimen This is the enable bit for comparing unit0's count with thr_l_lim value.
func (r *RegisterU5conf0Type) SetThrllimen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU5conf0FieldThrllimenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU5conf0FieldThrllimenMask)
	}
}

const (
	RegisterU5conf0FieldThrthres0enShift = 14
	RegisterU5conf0FieldThrthres0enMask  = 0x4000
)

// GetThrthres0en This is the enable bit for comparing unit0's count with thres0 value.
func (r *RegisterU5conf0Type) GetThrthres0en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU5conf0FieldThrthres0enMask) != 0
}

// SetThrthres0en This is the enable bit for comparing unit0's count with thres0 value.
func (r *RegisterU5conf0Type) SetThrthres0en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU5conf0FieldThrthres0enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU5conf0FieldThrthres0enMask)
	}
}

const (
	RegisterU5conf0FieldThrthres1enShift = 15
	RegisterU5conf0FieldThrthres1enMask  = 0x8000
)

// GetThrthres1en This is the enable bit for comparing unit0's count with thres1 value .
func (r *RegisterU5conf0Type) GetThrthres1en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU5conf0FieldThrthres1enMask) != 0
}

// SetThrthres1en This is the enable bit for comparing unit0's count with thres1 value .
func (r *RegisterU5conf0Type) SetThrthres1en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU5conf0FieldThrthres1enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU5conf0FieldThrthres1enMask)
	}
}

const (
	RegisterU5conf0FieldCh0negmodeShift = 16
	RegisterU5conf0FieldCh0negmodeMask  = 0x30000
)

// GetCh0negmode This register is used to control the mode of channel0's input negedge signal for unit0. 2'd1: increase at the negedge of input signal 2'd2:decrease at the negedge of input signal others:forbidden
func (r *RegisterU5conf0Type) GetCh0negmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU5conf0FieldCh0negmodeMask) >> RegisterU5conf0FieldCh0negmodeShift)
}

// SetCh0negmode This register is used to control the mode of channel0's input negedge signal for unit0. 2'd1: increase at the negedge of input signal 2'd2:decrease at the negedge of input signal others:forbidden
func (r *RegisterU5conf0Type) SetCh0negmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU5conf0FieldCh0negmodeMask)|(uint32(value)<<RegisterU5conf0FieldCh0negmodeShift))
}

const (
	RegisterU5conf0FieldCh0posmodeShift = 18
	RegisterU5conf0FieldCh0posmodeMask  = 0xc0000
)

// GetCh0posmode This register is used to control the mode of channel0's input posedge signal for unit0. 2'd1: increase at the posedge of input signal 2'd2:decrease at the posedge of input signal others:forbidden
func (r *RegisterU5conf0Type) GetCh0posmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU5conf0FieldCh0posmodeMask) >> RegisterU5conf0FieldCh0posmodeShift)
}

// SetCh0posmode This register is used to control the mode of channel0's input posedge signal for unit0. 2'd1: increase at the posedge of input signal 2'd2:decrease at the posedge of input signal others:forbidden
func (r *RegisterU5conf0Type) SetCh0posmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU5conf0FieldCh0posmodeMask)|(uint32(value)<<RegisterU5conf0FieldCh0posmodeShift))
}

const (
	RegisterU5conf0FieldCh0hctrlmodeShift = 20
	RegisterU5conf0FieldCh0hctrlmodeMask  = 0x300000
)

// GetCh0hctrlmode This register is used to control the mode of channel0's high control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU5conf0Type) GetCh0hctrlmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU5conf0FieldCh0hctrlmodeMask) >> RegisterU5conf0FieldCh0hctrlmodeShift)
}

// SetCh0hctrlmode This register is used to control the mode of channel0's high control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU5conf0Type) SetCh0hctrlmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU5conf0FieldCh0hctrlmodeMask)|(uint32(value)<<RegisterU5conf0FieldCh0hctrlmodeShift))
}

const (
	RegisterU5conf0FieldCh0lctrlmodeShift = 22
	RegisterU5conf0FieldCh0lctrlmodeMask  = 0xc00000
)

// GetCh0lctrlmode This register is used to control the mode of channel0's low control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU5conf0Type) GetCh0lctrlmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU5conf0FieldCh0lctrlmodeMask) >> RegisterU5conf0FieldCh0lctrlmodeShift)
}

// SetCh0lctrlmode This register is used to control the mode of channel0's low control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU5conf0Type) SetCh0lctrlmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU5conf0FieldCh0lctrlmodeMask)|(uint32(value)<<RegisterU5conf0FieldCh0lctrlmodeShift))
}

const (
	RegisterU5conf0FieldCh1negmodeShift = 24
	RegisterU5conf0FieldCh1negmodeMask  = 0x3000000
)

// GetCh1negmode This register is used to control the mode of channel1's input negedge signal for unit0. 2'd1: increase at the negedge of input signal 2'd2:decrease at the negedge of input signal others:forbidden
func (r *RegisterU5conf0Type) GetCh1negmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU5conf0FieldCh1negmodeMask) >> RegisterU5conf0FieldCh1negmodeShift)
}

// SetCh1negmode This register is used to control the mode of channel1's input negedge signal for unit0. 2'd1: increase at the negedge of input signal 2'd2:decrease at the negedge of input signal others:forbidden
func (r *RegisterU5conf0Type) SetCh1negmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU5conf0FieldCh1negmodeMask)|(uint32(value)<<RegisterU5conf0FieldCh1negmodeShift))
}

const (
	RegisterU5conf0FieldCh1posmodeShift = 26
	RegisterU5conf0FieldCh1posmodeMask  = 0xc000000
)

// GetCh1posmode This register is used to control the mode of channel1's input posedge signal for unit0. 2'd1: increase at the posedge of input signal 2'd2:decrease at the posedge of input signal others:forbidden
func (r *RegisterU5conf0Type) GetCh1posmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU5conf0FieldCh1posmodeMask) >> RegisterU5conf0FieldCh1posmodeShift)
}

// SetCh1posmode This register is used to control the mode of channel1's input posedge signal for unit0. 2'd1: increase at the posedge of input signal 2'd2:decrease at the posedge of input signal others:forbidden
func (r *RegisterU5conf0Type) SetCh1posmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU5conf0FieldCh1posmodeMask)|(uint32(value)<<RegisterU5conf0FieldCh1posmodeShift))
}

const (
	RegisterU5conf0FieldCh1hctrlmodeShift = 28
	RegisterU5conf0FieldCh1hctrlmodeMask  = 0x30000000
)

// GetCh1hctrlmode This register is used to control the mode of channel1's high control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU5conf0Type) GetCh1hctrlmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU5conf0FieldCh1hctrlmodeMask) >> RegisterU5conf0FieldCh1hctrlmodeShift)
}

// SetCh1hctrlmode This register is used to control the mode of channel1's high control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU5conf0Type) SetCh1hctrlmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU5conf0FieldCh1hctrlmodeMask)|(uint32(value)<<RegisterU5conf0FieldCh1hctrlmodeShift))
}

const (
	RegisterU5conf0FieldCh1lctrlmodeShift = 30
	RegisterU5conf0FieldCh1lctrlmodeMask  = 0xc0000000
)

// GetCh1lctrlmode This register is used to control the mode of channel1's low control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU5conf0Type) GetCh1lctrlmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU5conf0FieldCh1lctrlmodeMask) >> RegisterU5conf0FieldCh1lctrlmodeShift)
}

// SetCh1lctrlmode This register is used to control the mode of channel1's low control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU5conf0Type) SetCh1lctrlmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU5conf0FieldCh1lctrlmodeMask)|(uint32(value)<<RegisterU5conf0FieldCh1lctrlmodeShift))
}

type RegisterU5conf1Type uint32

func (r *RegisterU5conf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterU5conf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterU5conf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterU5conf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterU5conf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterU5conf1FieldCntthres0Shift = 0
	RegisterU5conf1FieldCntthres0Mask  = 0xffff
)

// GetCntthres0 This register is used to configure thres0 value for unit0.
func (r *RegisterU5conf1Type) GetCntthres0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU5conf1FieldCntthres0Mask) >> RegisterU5conf1FieldCntthres0Shift)
}

// SetCntthres0 This register is used to configure thres0 value for unit0.
func (r *RegisterU5conf1Type) SetCntthres0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU5conf1FieldCntthres0Mask)|(uint32(value)<<RegisterU5conf1FieldCntthres0Shift))
}

const (
	RegisterU5conf1FieldCntthres1Shift = 16
	RegisterU5conf1FieldCntthres1Mask  = 0xffff0000
)

// GetCntthres1 This register is used to configure thres1 value for unit0.
func (r *RegisterU5conf1Type) GetCntthres1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU5conf1FieldCntthres1Mask) >> RegisterU5conf1FieldCntthres1Shift)
}

// SetCntthres1 This register is used to configure thres1 value for unit0.
func (r *RegisterU5conf1Type) SetCntthres1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU5conf1FieldCntthres1Mask)|(uint32(value)<<RegisterU5conf1FieldCntthres1Shift))
}

type RegisterU5conf2Type uint32

func (r *RegisterU5conf2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterU5conf2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterU5conf2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterU5conf2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterU5conf2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterU5conf2FieldCnthlimShift = 0
	RegisterU5conf2FieldCnthlimMask  = 0xffff
)

// GetCnthlim This register is used to configure thr_h_lim value for unit0.
func (r *RegisterU5conf2Type) GetCnthlim() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU5conf2FieldCnthlimMask) >> RegisterU5conf2FieldCnthlimShift)
}

// SetCnthlim This register is used to configure thr_h_lim value for unit0.
func (r *RegisterU5conf2Type) SetCnthlim(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU5conf2FieldCnthlimMask)|(uint32(value)<<RegisterU5conf2FieldCnthlimShift))
}

const (
	RegisterU5conf2FieldCntllimShift = 16
	RegisterU5conf2FieldCntllimMask  = 0xffff0000
)

// GetCntllim This register is used to confiugre thr_l_lim value for unit0.
func (r *RegisterU5conf2Type) GetCntllim() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU5conf2FieldCntllimMask) >> RegisterU5conf2FieldCntllimShift)
}

// SetCntllim This register is used to confiugre thr_l_lim value for unit0.
func (r *RegisterU5conf2Type) SetCntllim(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU5conf2FieldCntllimMask)|(uint32(value)<<RegisterU5conf2FieldCntllimShift))
}

type RegisterU6conf0Type uint32

func (r *RegisterU6conf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterU6conf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterU6conf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterU6conf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterU6conf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterU6conf0FieldFilterthresShift = 0
	RegisterU6conf0FieldFilterthresMask  = 0x3ff
)

// GetFilterthres This register is used to filter pluse whose width is smaller than this value for unit0.
func (r *RegisterU6conf0Type) GetFilterthres() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU6conf0FieldFilterthresMask) >> RegisterU6conf0FieldFilterthresShift)
}

// SetFilterthres This register is used to filter pluse whose width is smaller than this value for unit0.
func (r *RegisterU6conf0Type) SetFilterthres(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU6conf0FieldFilterthresMask)|(uint32(value)<<RegisterU6conf0FieldFilterthresShift))
}

const (
	RegisterU6conf0FieldFilterenShift = 10
	RegisterU6conf0FieldFilterenMask  = 0x400
)

// GetFilteren This is the enable bit for filtering input signals for unit0.
func (r *RegisterU6conf0Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU6conf0FieldFilterenMask) != 0
}

// SetFilteren This is the enable bit for filtering input signals for unit0.
func (r *RegisterU6conf0Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU6conf0FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU6conf0FieldFilterenMask)
	}
}

const (
	RegisterU6conf0FieldThrzeroenShift = 11
	RegisterU6conf0FieldThrzeroenMask  = 0x800
)

// GetThrzeroen This is the enable bit for comparing unit0's count with 0 value.
func (r *RegisterU6conf0Type) GetThrzeroen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU6conf0FieldThrzeroenMask) != 0
}

// SetThrzeroen This is the enable bit for comparing unit0's count with 0 value.
func (r *RegisterU6conf0Type) SetThrzeroen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU6conf0FieldThrzeroenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU6conf0FieldThrzeroenMask)
	}
}

const (
	RegisterU6conf0FieldThrhlimenShift = 12
	RegisterU6conf0FieldThrhlimenMask  = 0x1000
)

// GetThrhlimen This is the enable bit for comparing unit0's count with thr_h_lim value.
func (r *RegisterU6conf0Type) GetThrhlimen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU6conf0FieldThrhlimenMask) != 0
}

// SetThrhlimen This is the enable bit for comparing unit0's count with thr_h_lim value.
func (r *RegisterU6conf0Type) SetThrhlimen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU6conf0FieldThrhlimenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU6conf0FieldThrhlimenMask)
	}
}

const (
	RegisterU6conf0FieldThrllimenShift = 13
	RegisterU6conf0FieldThrllimenMask  = 0x2000
)

// GetThrllimen This is the enable bit for comparing unit0's count with thr_l_lim value.
func (r *RegisterU6conf0Type) GetThrllimen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU6conf0FieldThrllimenMask) != 0
}

// SetThrllimen This is the enable bit for comparing unit0's count with thr_l_lim value.
func (r *RegisterU6conf0Type) SetThrllimen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU6conf0FieldThrllimenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU6conf0FieldThrllimenMask)
	}
}

const (
	RegisterU6conf0FieldThrthres0enShift = 14
	RegisterU6conf0FieldThrthres0enMask  = 0x4000
)

// GetThrthres0en This is the enable bit for comparing unit0's count with thres0 value.
func (r *RegisterU6conf0Type) GetThrthres0en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU6conf0FieldThrthres0enMask) != 0
}

// SetThrthres0en This is the enable bit for comparing unit0's count with thres0 value.
func (r *RegisterU6conf0Type) SetThrthres0en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU6conf0FieldThrthres0enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU6conf0FieldThrthres0enMask)
	}
}

const (
	RegisterU6conf0FieldThrthres1enShift = 15
	RegisterU6conf0FieldThrthres1enMask  = 0x8000
)

// GetThrthres1en This is the enable bit for comparing unit0's count with thres1 value .
func (r *RegisterU6conf0Type) GetThrthres1en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU6conf0FieldThrthres1enMask) != 0
}

// SetThrthres1en This is the enable bit for comparing unit0's count with thres1 value .
func (r *RegisterU6conf0Type) SetThrthres1en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU6conf0FieldThrthres1enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU6conf0FieldThrthres1enMask)
	}
}

const (
	RegisterU6conf0FieldCh0negmodeShift = 16
	RegisterU6conf0FieldCh0negmodeMask  = 0x30000
)

// GetCh0negmode This register is used to control the mode of channel0's input negedge signal for unit0. 2'd1: increase at the negedge of input signal 2'd2:decrease at the negedge of input signal others:forbidden
func (r *RegisterU6conf0Type) GetCh0negmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU6conf0FieldCh0negmodeMask) >> RegisterU6conf0FieldCh0negmodeShift)
}

// SetCh0negmode This register is used to control the mode of channel0's input negedge signal for unit0. 2'd1: increase at the negedge of input signal 2'd2:decrease at the negedge of input signal others:forbidden
func (r *RegisterU6conf0Type) SetCh0negmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU6conf0FieldCh0negmodeMask)|(uint32(value)<<RegisterU6conf0FieldCh0negmodeShift))
}

const (
	RegisterU6conf0FieldCh0posmodeShift = 18
	RegisterU6conf0FieldCh0posmodeMask  = 0xc0000
)

// GetCh0posmode This register is used to control the mode of channel0's input posedge signal for unit0. 2'd1: increase at the posedge of input signal 2'd2:decrease at the posedge of input signal others:forbidden
func (r *RegisterU6conf0Type) GetCh0posmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU6conf0FieldCh0posmodeMask) >> RegisterU6conf0FieldCh0posmodeShift)
}

// SetCh0posmode This register is used to control the mode of channel0's input posedge signal for unit0. 2'd1: increase at the posedge of input signal 2'd2:decrease at the posedge of input signal others:forbidden
func (r *RegisterU6conf0Type) SetCh0posmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU6conf0FieldCh0posmodeMask)|(uint32(value)<<RegisterU6conf0FieldCh0posmodeShift))
}

const (
	RegisterU6conf0FieldCh0hctrlmodeShift = 20
	RegisterU6conf0FieldCh0hctrlmodeMask  = 0x300000
)

// GetCh0hctrlmode This register is used to control the mode of channel0's high control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU6conf0Type) GetCh0hctrlmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU6conf0FieldCh0hctrlmodeMask) >> RegisterU6conf0FieldCh0hctrlmodeShift)
}

// SetCh0hctrlmode This register is used to control the mode of channel0's high control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU6conf0Type) SetCh0hctrlmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU6conf0FieldCh0hctrlmodeMask)|(uint32(value)<<RegisterU6conf0FieldCh0hctrlmodeShift))
}

const (
	RegisterU6conf0FieldCh0lctrlmodeShift = 22
	RegisterU6conf0FieldCh0lctrlmodeMask  = 0xc00000
)

// GetCh0lctrlmode This register is used to control the mode of channel0's low control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU6conf0Type) GetCh0lctrlmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU6conf0FieldCh0lctrlmodeMask) >> RegisterU6conf0FieldCh0lctrlmodeShift)
}

// SetCh0lctrlmode This register is used to control the mode of channel0's low control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU6conf0Type) SetCh0lctrlmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU6conf0FieldCh0lctrlmodeMask)|(uint32(value)<<RegisterU6conf0FieldCh0lctrlmodeShift))
}

const (
	RegisterU6conf0FieldCh1negmodeShift = 24
	RegisterU6conf0FieldCh1negmodeMask  = 0x3000000
)

// GetCh1negmode This register is used to control the mode of channel1's input negedge signal for unit0. 2'd1: increase at the negedge of input signal 2'd2:decrease at the negedge of input signal others:forbidden
func (r *RegisterU6conf0Type) GetCh1negmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU6conf0FieldCh1negmodeMask) >> RegisterU6conf0FieldCh1negmodeShift)
}

// SetCh1negmode This register is used to control the mode of channel1's input negedge signal for unit0. 2'd1: increase at the negedge of input signal 2'd2:decrease at the negedge of input signal others:forbidden
func (r *RegisterU6conf0Type) SetCh1negmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU6conf0FieldCh1negmodeMask)|(uint32(value)<<RegisterU6conf0FieldCh1negmodeShift))
}

const (
	RegisterU6conf0FieldCh1posmodeShift = 26
	RegisterU6conf0FieldCh1posmodeMask  = 0xc000000
)

// GetCh1posmode This register is used to control the mode of channel1's input posedge signal for unit0. 2'd1: increase at the posedge of input signal 2'd2:decrease at the posedge of input signal others:forbidden
func (r *RegisterU6conf0Type) GetCh1posmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU6conf0FieldCh1posmodeMask) >> RegisterU6conf0FieldCh1posmodeShift)
}

// SetCh1posmode This register is used to control the mode of channel1's input posedge signal for unit0. 2'd1: increase at the posedge of input signal 2'd2:decrease at the posedge of input signal others:forbidden
func (r *RegisterU6conf0Type) SetCh1posmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU6conf0FieldCh1posmodeMask)|(uint32(value)<<RegisterU6conf0FieldCh1posmodeShift))
}

const (
	RegisterU6conf0FieldCh1hctrlmodeShift = 28
	RegisterU6conf0FieldCh1hctrlmodeMask  = 0x30000000
)

// GetCh1hctrlmode This register is used to control the mode of channel1's high control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU6conf0Type) GetCh1hctrlmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU6conf0FieldCh1hctrlmodeMask) >> RegisterU6conf0FieldCh1hctrlmodeShift)
}

// SetCh1hctrlmode This register is used to control the mode of channel1's high control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU6conf0Type) SetCh1hctrlmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU6conf0FieldCh1hctrlmodeMask)|(uint32(value)<<RegisterU6conf0FieldCh1hctrlmodeShift))
}

const (
	RegisterU6conf0FieldCh1lctrlmodeShift = 30
	RegisterU6conf0FieldCh1lctrlmodeMask  = 0xc0000000
)

// GetCh1lctrlmode This register is used to control the mode of channel1's low control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU6conf0Type) GetCh1lctrlmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU6conf0FieldCh1lctrlmodeMask) >> RegisterU6conf0FieldCh1lctrlmodeShift)
}

// SetCh1lctrlmode This register is used to control the mode of channel1's low control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU6conf0Type) SetCh1lctrlmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU6conf0FieldCh1lctrlmodeMask)|(uint32(value)<<RegisterU6conf0FieldCh1lctrlmodeShift))
}

type RegisterU6conf1Type uint32

func (r *RegisterU6conf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterU6conf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterU6conf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterU6conf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterU6conf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterU6conf1FieldCntthres0Shift = 0
	RegisterU6conf1FieldCntthres0Mask  = 0xffff
)

// GetCntthres0 This register is used to configure thres0 value for unit0.
func (r *RegisterU6conf1Type) GetCntthres0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU6conf1FieldCntthres0Mask) >> RegisterU6conf1FieldCntthres0Shift)
}

// SetCntthres0 This register is used to configure thres0 value for unit0.
func (r *RegisterU6conf1Type) SetCntthres0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU6conf1FieldCntthres0Mask)|(uint32(value)<<RegisterU6conf1FieldCntthres0Shift))
}

const (
	RegisterU6conf1FieldCntthres1Shift = 16
	RegisterU6conf1FieldCntthres1Mask  = 0xffff0000
)

// GetCntthres1 This register is used to configure thres1 value for unit0.
func (r *RegisterU6conf1Type) GetCntthres1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU6conf1FieldCntthres1Mask) >> RegisterU6conf1FieldCntthres1Shift)
}

// SetCntthres1 This register is used to configure thres1 value for unit0.
func (r *RegisterU6conf1Type) SetCntthres1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU6conf1FieldCntthres1Mask)|(uint32(value)<<RegisterU6conf1FieldCntthres1Shift))
}

type RegisterU6conf2Type uint32

func (r *RegisterU6conf2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterU6conf2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterU6conf2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterU6conf2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterU6conf2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterU6conf2FieldCnthlimShift = 0
	RegisterU6conf2FieldCnthlimMask  = 0xffff
)

// GetCnthlim This register is used to configure thr_h_lim value for unit0.
func (r *RegisterU6conf2Type) GetCnthlim() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU6conf2FieldCnthlimMask) >> RegisterU6conf2FieldCnthlimShift)
}

// SetCnthlim This register is used to configure thr_h_lim value for unit0.
func (r *RegisterU6conf2Type) SetCnthlim(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU6conf2FieldCnthlimMask)|(uint32(value)<<RegisterU6conf2FieldCnthlimShift))
}

const (
	RegisterU6conf2FieldCntllimShift = 16
	RegisterU6conf2FieldCntllimMask  = 0xffff0000
)

// GetCntllim This register is used to confiugre thr_l_lim value for unit0.
func (r *RegisterU6conf2Type) GetCntllim() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU6conf2FieldCntllimMask) >> RegisterU6conf2FieldCntllimShift)
}

// SetCntllim This register is used to confiugre thr_l_lim value for unit0.
func (r *RegisterU6conf2Type) SetCntllim(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU6conf2FieldCntllimMask)|(uint32(value)<<RegisterU6conf2FieldCntllimShift))
}

type RegisterU7conf0Type uint32

func (r *RegisterU7conf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterU7conf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterU7conf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterU7conf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterU7conf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterU7conf0FieldFilterthresShift = 0
	RegisterU7conf0FieldFilterthresMask  = 0x3ff
)

// GetFilterthres This register is used to filter pluse whose width is smaller than this value for unit0.
func (r *RegisterU7conf0Type) GetFilterthres() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU7conf0FieldFilterthresMask) >> RegisterU7conf0FieldFilterthresShift)
}

// SetFilterthres This register is used to filter pluse whose width is smaller than this value for unit0.
func (r *RegisterU7conf0Type) SetFilterthres(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU7conf0FieldFilterthresMask)|(uint32(value)<<RegisterU7conf0FieldFilterthresShift))
}

const (
	RegisterU7conf0FieldFilterenShift = 10
	RegisterU7conf0FieldFilterenMask  = 0x400
)

// GetFilteren This is the enable bit for filtering input signals for unit0.
func (r *RegisterU7conf0Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU7conf0FieldFilterenMask) != 0
}

// SetFilteren This is the enable bit for filtering input signals for unit0.
func (r *RegisterU7conf0Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU7conf0FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU7conf0FieldFilterenMask)
	}
}

const (
	RegisterU7conf0FieldThrzeroenShift = 11
	RegisterU7conf0FieldThrzeroenMask  = 0x800
)

// GetThrzeroen This is the enable bit for comparing unit0's count with 0 value.
func (r *RegisterU7conf0Type) GetThrzeroen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU7conf0FieldThrzeroenMask) != 0
}

// SetThrzeroen This is the enable bit for comparing unit0's count with 0 value.
func (r *RegisterU7conf0Type) SetThrzeroen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU7conf0FieldThrzeroenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU7conf0FieldThrzeroenMask)
	}
}

const (
	RegisterU7conf0FieldThrhlimenShift = 12
	RegisterU7conf0FieldThrhlimenMask  = 0x1000
)

// GetThrhlimen This is the enable bit for comparing unit0's count with thr_h_lim value.
func (r *RegisterU7conf0Type) GetThrhlimen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU7conf0FieldThrhlimenMask) != 0
}

// SetThrhlimen This is the enable bit for comparing unit0's count with thr_h_lim value.
func (r *RegisterU7conf0Type) SetThrhlimen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU7conf0FieldThrhlimenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU7conf0FieldThrhlimenMask)
	}
}

const (
	RegisterU7conf0FieldThrllimenShift = 13
	RegisterU7conf0FieldThrllimenMask  = 0x2000
)

// GetThrllimen This is the enable bit for comparing unit0's count with thr_l_lim value.
func (r *RegisterU7conf0Type) GetThrllimen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU7conf0FieldThrllimenMask) != 0
}

// SetThrllimen This is the enable bit for comparing unit0's count with thr_l_lim value.
func (r *RegisterU7conf0Type) SetThrllimen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU7conf0FieldThrllimenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU7conf0FieldThrllimenMask)
	}
}

const (
	RegisterU7conf0FieldThrthres0enShift = 14
	RegisterU7conf0FieldThrthres0enMask  = 0x4000
)

// GetThrthres0en This is the enable bit for comparing unit0's count with thres0 value.
func (r *RegisterU7conf0Type) GetThrthres0en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU7conf0FieldThrthres0enMask) != 0
}

// SetThrthres0en This is the enable bit for comparing unit0's count with thres0 value.
func (r *RegisterU7conf0Type) SetThrthres0en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU7conf0FieldThrthres0enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU7conf0FieldThrthres0enMask)
	}
}

const (
	RegisterU7conf0FieldThrthres1enShift = 15
	RegisterU7conf0FieldThrthres1enMask  = 0x8000
)

// GetThrthres1en This is the enable bit for comparing unit0's count with thres1 value .
func (r *RegisterU7conf0Type) GetThrthres1en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterU7conf0FieldThrthres1enMask) != 0
}

// SetThrthres1en This is the enable bit for comparing unit0's count with thres1 value .
func (r *RegisterU7conf0Type) SetThrthres1en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterU7conf0FieldThrthres1enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterU7conf0FieldThrthres1enMask)
	}
}

const (
	RegisterU7conf0FieldCh0negmodeShift = 16
	RegisterU7conf0FieldCh0negmodeMask  = 0x30000
)

// GetCh0negmode This register is used to control the mode of channel0's input negedge signal for unit0. 2'd1: increase at the negedge of input signal 2'd2:decrease at the negedge of input signal others:forbidden
func (r *RegisterU7conf0Type) GetCh0negmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU7conf0FieldCh0negmodeMask) >> RegisterU7conf0FieldCh0negmodeShift)
}

// SetCh0negmode This register is used to control the mode of channel0's input negedge signal for unit0. 2'd1: increase at the negedge of input signal 2'd2:decrease at the negedge of input signal others:forbidden
func (r *RegisterU7conf0Type) SetCh0negmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU7conf0FieldCh0negmodeMask)|(uint32(value)<<RegisterU7conf0FieldCh0negmodeShift))
}

const (
	RegisterU7conf0FieldCh0posmodeShift = 18
	RegisterU7conf0FieldCh0posmodeMask  = 0xc0000
)

// GetCh0posmode This register is used to control the mode of channel0's input posedge signal for unit0. 2'd1: increase at the posedge of input signal 2'd2:decrease at the posedge of input signal others:forbidden
func (r *RegisterU7conf0Type) GetCh0posmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU7conf0FieldCh0posmodeMask) >> RegisterU7conf0FieldCh0posmodeShift)
}

// SetCh0posmode This register is used to control the mode of channel0's input posedge signal for unit0. 2'd1: increase at the posedge of input signal 2'd2:decrease at the posedge of input signal others:forbidden
func (r *RegisterU7conf0Type) SetCh0posmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU7conf0FieldCh0posmodeMask)|(uint32(value)<<RegisterU7conf0FieldCh0posmodeShift))
}

const (
	RegisterU7conf0FieldCh0hctrlmodeShift = 20
	RegisterU7conf0FieldCh0hctrlmodeMask  = 0x300000
)

// GetCh0hctrlmode This register is used to control the mode of channel0's high control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU7conf0Type) GetCh0hctrlmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU7conf0FieldCh0hctrlmodeMask) >> RegisterU7conf0FieldCh0hctrlmodeShift)
}

// SetCh0hctrlmode This register is used to control the mode of channel0's high control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU7conf0Type) SetCh0hctrlmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU7conf0FieldCh0hctrlmodeMask)|(uint32(value)<<RegisterU7conf0FieldCh0hctrlmodeShift))
}

const (
	RegisterU7conf0FieldCh0lctrlmodeShift = 22
	RegisterU7conf0FieldCh0lctrlmodeMask  = 0xc00000
)

// GetCh0lctrlmode This register is used to control the mode of channel0's low control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU7conf0Type) GetCh0lctrlmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU7conf0FieldCh0lctrlmodeMask) >> RegisterU7conf0FieldCh0lctrlmodeShift)
}

// SetCh0lctrlmode This register is used to control the mode of channel0's low control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU7conf0Type) SetCh0lctrlmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU7conf0FieldCh0lctrlmodeMask)|(uint32(value)<<RegisterU7conf0FieldCh0lctrlmodeShift))
}

const (
	RegisterU7conf0FieldCh1negmodeShift = 24
	RegisterU7conf0FieldCh1negmodeMask  = 0x3000000
)

// GetCh1negmode This register is used to control the mode of channel1's input negedge signal for unit0. 2'd1: increase at the negedge of input signal 2'd2:decrease at the negedge of input signal others:forbidden
func (r *RegisterU7conf0Type) GetCh1negmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU7conf0FieldCh1negmodeMask) >> RegisterU7conf0FieldCh1negmodeShift)
}

// SetCh1negmode This register is used to control the mode of channel1's input negedge signal for unit0. 2'd1: increase at the negedge of input signal 2'd2:decrease at the negedge of input signal others:forbidden
func (r *RegisterU7conf0Type) SetCh1negmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU7conf0FieldCh1negmodeMask)|(uint32(value)<<RegisterU7conf0FieldCh1negmodeShift))
}

const (
	RegisterU7conf0FieldCh1posmodeShift = 26
	RegisterU7conf0FieldCh1posmodeMask  = 0xc000000
)

// GetCh1posmode This register is used to control the mode of channel1's input posedge signal for unit0. 2'd1: increase at the posedge of input signal 2'd2:decrease at the posedge of input signal others:forbidden
func (r *RegisterU7conf0Type) GetCh1posmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU7conf0FieldCh1posmodeMask) >> RegisterU7conf0FieldCh1posmodeShift)
}

// SetCh1posmode This register is used to control the mode of channel1's input posedge signal for unit0. 2'd1: increase at the posedge of input signal 2'd2:decrease at the posedge of input signal others:forbidden
func (r *RegisterU7conf0Type) SetCh1posmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU7conf0FieldCh1posmodeMask)|(uint32(value)<<RegisterU7conf0FieldCh1posmodeShift))
}

const (
	RegisterU7conf0FieldCh1hctrlmodeShift = 28
	RegisterU7conf0FieldCh1hctrlmodeMask  = 0x30000000
)

// GetCh1hctrlmode This register is used to control the mode of channel1's high control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU7conf0Type) GetCh1hctrlmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU7conf0FieldCh1hctrlmodeMask) >> RegisterU7conf0FieldCh1hctrlmodeShift)
}

// SetCh1hctrlmode This register is used to control the mode of channel1's high control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU7conf0Type) SetCh1hctrlmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU7conf0FieldCh1hctrlmodeMask)|(uint32(value)<<RegisterU7conf0FieldCh1hctrlmodeShift))
}

const (
	RegisterU7conf0FieldCh1lctrlmodeShift = 30
	RegisterU7conf0FieldCh1lctrlmodeMask  = 0xc0000000
)

// GetCh1lctrlmode This register is used to control the mode of channel1's low control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU7conf0Type) GetCh1lctrlmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterU7conf0FieldCh1lctrlmodeMask) >> RegisterU7conf0FieldCh1lctrlmodeShift)
}

// SetCh1lctrlmode This register is used to control the mode of channel1's low control signal for unit0. 2'd0:increase when control signal is low 2'd1: decrease when control signal is high others:forbidden
func (r *RegisterU7conf0Type) SetCh1lctrlmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU7conf0FieldCh1lctrlmodeMask)|(uint32(value)<<RegisterU7conf0FieldCh1lctrlmodeShift))
}

type RegisterU7conf1Type uint32

func (r *RegisterU7conf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterU7conf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterU7conf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterU7conf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterU7conf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterU7conf1FieldCntthres0Shift = 0
	RegisterU7conf1FieldCntthres0Mask  = 0xffff
)

// GetCntthres0 This register is used to configure thres0 value for unit0.
func (r *RegisterU7conf1Type) GetCntthres0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU7conf1FieldCntthres0Mask) >> RegisterU7conf1FieldCntthres0Shift)
}

// SetCntthres0 This register is used to configure thres0 value for unit0.
func (r *RegisterU7conf1Type) SetCntthres0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU7conf1FieldCntthres0Mask)|(uint32(value)<<RegisterU7conf1FieldCntthres0Shift))
}

const (
	RegisterU7conf1FieldCntthres1Shift = 16
	RegisterU7conf1FieldCntthres1Mask  = 0xffff0000
)

// GetCntthres1 This register is used to configure thres1 value for unit0.
func (r *RegisterU7conf1Type) GetCntthres1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU7conf1FieldCntthres1Mask) >> RegisterU7conf1FieldCntthres1Shift)
}

// SetCntthres1 This register is used to configure thres1 value for unit0.
func (r *RegisterU7conf1Type) SetCntthres1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU7conf1FieldCntthres1Mask)|(uint32(value)<<RegisterU7conf1FieldCntthres1Shift))
}

type RegisterU7conf2Type uint32

func (r *RegisterU7conf2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterU7conf2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterU7conf2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterU7conf2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterU7conf2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterU7conf2FieldCnthlimShift = 0
	RegisterU7conf2FieldCnthlimMask  = 0xffff
)

// GetCnthlim This register is used to configure thr_h_lim value for unit0.
func (r *RegisterU7conf2Type) GetCnthlim() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU7conf2FieldCnthlimMask) >> RegisterU7conf2FieldCnthlimShift)
}

// SetCnthlim This register is used to configure thr_h_lim value for unit0.
func (r *RegisterU7conf2Type) SetCnthlim(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU7conf2FieldCnthlimMask)|(uint32(value)<<RegisterU7conf2FieldCnthlimShift))
}

const (
	RegisterU7conf2FieldCntllimShift = 16
	RegisterU7conf2FieldCntllimMask  = 0xffff0000
)

// GetCntllim This register is used to confiugre thr_l_lim value for unit0.
func (r *RegisterU7conf2Type) GetCntllim() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterU7conf2FieldCntllimMask) >> RegisterU7conf2FieldCntllimShift)
}

// SetCntllim This register is used to confiugre thr_l_lim value for unit0.
func (r *RegisterU7conf2Type) SetCntllim(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterU7conf2FieldCntllimMask)|(uint32(value)<<RegisterU7conf2FieldCntllimShift))
}

type RegisterUcntType uint32

func (r *RegisterUcntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUcntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUcntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUcntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUcntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUcntFieldCntShift = 0
	RegisterUcntFieldCntMask  = 0xffff
)

// GetCnt This register stores the current pulse count value for unit0.
func (r *RegisterUcntType) GetCnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterUcntFieldCntMask) >> RegisterUcntFieldCntShift)
}

type RegisterIntrawType uint32

func (r *RegisterIntrawType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntrawType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntrawType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntrawType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntrawType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntrawFieldCntthreventu0Shift = 0
	RegisterIntrawFieldCntthreventu0Mask  = 0x1
)

// GetCntthreventu0 This is the interrupt raw bit for channel0 event.
func (r *RegisterIntrawType) GetCntthreventu0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldCntthreventu0Mask) != 0
}

const (
	RegisterIntrawFieldCntthreventu1Shift = 1
	RegisterIntrawFieldCntthreventu1Mask  = 0x2
)

// GetCntthreventu1 This is the interrupt raw bit for channel1 event.
func (r *RegisterIntrawType) GetCntthreventu1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldCntthreventu1Mask) != 0
}

const (
	RegisterIntrawFieldCntthreventu2Shift = 2
	RegisterIntrawFieldCntthreventu2Mask  = 0x4
)

// GetCntthreventu2 This is the interrupt raw bit for channel2 event.
func (r *RegisterIntrawType) GetCntthreventu2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldCntthreventu2Mask) != 0
}

const (
	RegisterIntrawFieldCntthreventu3Shift = 3
	RegisterIntrawFieldCntthreventu3Mask  = 0x8
)

// GetCntthreventu3 This is the interrupt raw bit for channel3 event.
func (r *RegisterIntrawType) GetCntthreventu3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldCntthreventu3Mask) != 0
}

const (
	RegisterIntrawFieldCntthreventu4Shift = 4
	RegisterIntrawFieldCntthreventu4Mask  = 0x10
)

// GetCntthreventu4 This is the interrupt raw bit for channel4 event.
func (r *RegisterIntrawType) GetCntthreventu4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldCntthreventu4Mask) != 0
}

const (
	RegisterIntrawFieldCntthreventu5Shift = 5
	RegisterIntrawFieldCntthreventu5Mask  = 0x20
)

// GetCntthreventu5 This is the interrupt raw bit for channel5 event.
func (r *RegisterIntrawType) GetCntthreventu5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldCntthreventu5Mask) != 0
}

const (
	RegisterIntrawFieldCntthreventu6Shift = 6
	RegisterIntrawFieldCntthreventu6Mask  = 0x40
)

// GetCntthreventu6 This is the interrupt raw bit for channel6 event.
func (r *RegisterIntrawType) GetCntthreventu6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldCntthreventu6Mask) != 0
}

const (
	RegisterIntrawFieldCntthreventu7Shift = 7
	RegisterIntrawFieldCntthreventu7Mask  = 0x80
)

// GetCntthreventu7 This is the interrupt raw bit for channel7 event.
func (r *RegisterIntrawType) GetCntthreventu7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldCntthreventu7Mask) != 0
}

type RegisterIntstType uint32

func (r *RegisterIntstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntstFieldCntthreventu0Shift = 0
	RegisterIntstFieldCntthreventu0Mask  = 0x1
)

// GetCntthreventu0 This is the interrupt status bit for channel0 event.
func (r *RegisterIntstType) GetCntthreventu0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldCntthreventu0Mask) != 0
}

const (
	RegisterIntstFieldCntthreventu1Shift = 1
	RegisterIntstFieldCntthreventu1Mask  = 0x2
)

// GetCntthreventu1 This is the interrupt status bit for channel1 event.
func (r *RegisterIntstType) GetCntthreventu1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldCntthreventu1Mask) != 0
}

const (
	RegisterIntstFieldCntthreventu2Shift = 2
	RegisterIntstFieldCntthreventu2Mask  = 0x4
)

// GetCntthreventu2 This is the interrupt status bit for channel2 event.
func (r *RegisterIntstType) GetCntthreventu2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldCntthreventu2Mask) != 0
}

const (
	RegisterIntstFieldCntthreventu3Shift = 3
	RegisterIntstFieldCntthreventu3Mask  = 0x8
)

// GetCntthreventu3 This is the interrupt status bit for channel3 event.
func (r *RegisterIntstType) GetCntthreventu3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldCntthreventu3Mask) != 0
}

const (
	RegisterIntstFieldCntthreventu4Shift = 4
	RegisterIntstFieldCntthreventu4Mask  = 0x10
)

// GetCntthreventu4 This is the interrupt status bit for channel4 event.
func (r *RegisterIntstType) GetCntthreventu4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldCntthreventu4Mask) != 0
}

const (
	RegisterIntstFieldCntthreventu5Shift = 5
	RegisterIntstFieldCntthreventu5Mask  = 0x20
)

// GetCntthreventu5 This is the interrupt status bit for channel5 event.
func (r *RegisterIntstType) GetCntthreventu5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldCntthreventu5Mask) != 0
}

const (
	RegisterIntstFieldCntthreventu6Shift = 6
	RegisterIntstFieldCntthreventu6Mask  = 0x40
)

// GetCntthreventu6 This is the interrupt status bit for channel6 event.
func (r *RegisterIntstType) GetCntthreventu6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldCntthreventu6Mask) != 0
}

const (
	RegisterIntstFieldCntthreventu7Shift = 7
	RegisterIntstFieldCntthreventu7Mask  = 0x80
)

// GetCntthreventu7 This is the interrupt status bit for channel7 event.
func (r *RegisterIntstType) GetCntthreventu7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldCntthreventu7Mask) != 0
}

type RegisterIntenaType uint32

func (r *RegisterIntenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntenaFieldCntthreventu0Shift = 0
	RegisterIntenaFieldCntthreventu0Mask  = 0x1
)

// GetCntthreventu0 This is the interrupt enable bit for channel0 event.
func (r *RegisterIntenaType) GetCntthreventu0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldCntthreventu0Mask) != 0
}

// SetCntthreventu0 This is the interrupt enable bit for channel0 event.
func (r *RegisterIntenaType) SetCntthreventu0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldCntthreventu0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldCntthreventu0Mask)
	}
}

const (
	RegisterIntenaFieldCntthreventu1Shift = 1
	RegisterIntenaFieldCntthreventu1Mask  = 0x2
)

// GetCntthreventu1 This is the interrupt enable bit for channel1 event.
func (r *RegisterIntenaType) GetCntthreventu1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldCntthreventu1Mask) != 0
}

// SetCntthreventu1 This is the interrupt enable bit for channel1 event.
func (r *RegisterIntenaType) SetCntthreventu1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldCntthreventu1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldCntthreventu1Mask)
	}
}

const (
	RegisterIntenaFieldCntthreventu2Shift = 2
	RegisterIntenaFieldCntthreventu2Mask  = 0x4
)

// GetCntthreventu2 This is the interrupt enable bit for channel2 event.
func (r *RegisterIntenaType) GetCntthreventu2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldCntthreventu2Mask) != 0
}

// SetCntthreventu2 This is the interrupt enable bit for channel2 event.
func (r *RegisterIntenaType) SetCntthreventu2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldCntthreventu2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldCntthreventu2Mask)
	}
}

const (
	RegisterIntenaFieldCntthreventu3Shift = 3
	RegisterIntenaFieldCntthreventu3Mask  = 0x8
)

// GetCntthreventu3 This is the interrupt enable bit for channel3 event.
func (r *RegisterIntenaType) GetCntthreventu3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldCntthreventu3Mask) != 0
}

// SetCntthreventu3 This is the interrupt enable bit for channel3 event.
func (r *RegisterIntenaType) SetCntthreventu3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldCntthreventu3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldCntthreventu3Mask)
	}
}

const (
	RegisterIntenaFieldCntthreventu4Shift = 4
	RegisterIntenaFieldCntthreventu4Mask  = 0x10
)

// GetCntthreventu4 This is the interrupt enable bit for channel4 event.
func (r *RegisterIntenaType) GetCntthreventu4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldCntthreventu4Mask) != 0
}

// SetCntthreventu4 This is the interrupt enable bit for channel4 event.
func (r *RegisterIntenaType) SetCntthreventu4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldCntthreventu4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldCntthreventu4Mask)
	}
}

const (
	RegisterIntenaFieldCntthreventu5Shift = 5
	RegisterIntenaFieldCntthreventu5Mask  = 0x20
)

// GetCntthreventu5 This is the interrupt enable bit for channel5 event.
func (r *RegisterIntenaType) GetCntthreventu5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldCntthreventu5Mask) != 0
}

// SetCntthreventu5 This is the interrupt enable bit for channel5 event.
func (r *RegisterIntenaType) SetCntthreventu5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldCntthreventu5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldCntthreventu5Mask)
	}
}

const (
	RegisterIntenaFieldCntthreventu6Shift = 6
	RegisterIntenaFieldCntthreventu6Mask  = 0x40
)

// GetCntthreventu6 This is the interrupt enable bit for channel6 event.
func (r *RegisterIntenaType) GetCntthreventu6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldCntthreventu6Mask) != 0
}

// SetCntthreventu6 This is the interrupt enable bit for channel6 event.
func (r *RegisterIntenaType) SetCntthreventu6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldCntthreventu6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldCntthreventu6Mask)
	}
}

const (
	RegisterIntenaFieldCntthreventu7Shift = 7
	RegisterIntenaFieldCntthreventu7Mask  = 0x80
)

// GetCntthreventu7 This is the interrupt enable bit for channel7 event.
func (r *RegisterIntenaType) GetCntthreventu7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldCntthreventu7Mask) != 0
}

// SetCntthreventu7 This is the interrupt enable bit for channel7 event.
func (r *RegisterIntenaType) SetCntthreventu7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldCntthreventu7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldCntthreventu7Mask)
	}
}

type RegisterIntclrType uint32

func (r *RegisterIntclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntclrFieldCntthreventu0Shift = 0
	RegisterIntclrFieldCntthreventu0Mask  = 0x1
)

// SetCntthreventu0 Set this bit to clear channel0 event interrupt.
func (r *RegisterIntclrType) SetCntthreventu0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldCntthreventu0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldCntthreventu0Mask)
	}
}

const (
	RegisterIntclrFieldCntthreventu1Shift = 1
	RegisterIntclrFieldCntthreventu1Mask  = 0x2
)

// SetCntthreventu1 Set this bit to clear channel1 event interrupt.
func (r *RegisterIntclrType) SetCntthreventu1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldCntthreventu1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldCntthreventu1Mask)
	}
}

const (
	RegisterIntclrFieldCntthreventu2Shift = 2
	RegisterIntclrFieldCntthreventu2Mask  = 0x4
)

// SetCntthreventu2 Set this bit to clear channel2 event interrupt.
func (r *RegisterIntclrType) SetCntthreventu2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldCntthreventu2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldCntthreventu2Mask)
	}
}

const (
	RegisterIntclrFieldCntthreventu3Shift = 3
	RegisterIntclrFieldCntthreventu3Mask  = 0x8
)

// SetCntthreventu3 Set this bit to clear channel3 event interrupt.
func (r *RegisterIntclrType) SetCntthreventu3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldCntthreventu3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldCntthreventu3Mask)
	}
}

const (
	RegisterIntclrFieldCntthreventu4Shift = 4
	RegisterIntclrFieldCntthreventu4Mask  = 0x10
)

// SetCntthreventu4 Set this bit to clear channel4 event interrupt.
func (r *RegisterIntclrType) SetCntthreventu4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldCntthreventu4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldCntthreventu4Mask)
	}
}

const (
	RegisterIntclrFieldCntthreventu5Shift = 5
	RegisterIntclrFieldCntthreventu5Mask  = 0x20
)

// SetCntthreventu5 Set this bit to clear channel5 event interrupt.
func (r *RegisterIntclrType) SetCntthreventu5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldCntthreventu5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldCntthreventu5Mask)
	}
}

const (
	RegisterIntclrFieldCntthreventu6Shift = 6
	RegisterIntclrFieldCntthreventu6Mask  = 0x40
)

// SetCntthreventu6 Set this bit to clear channel6 event interrupt.
func (r *RegisterIntclrType) SetCntthreventu6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldCntthreventu6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldCntthreventu6Mask)
	}
}

const (
	RegisterIntclrFieldCntthreventu7Shift = 7
	RegisterIntclrFieldCntthreventu7Mask  = 0x80
)

// SetCntthreventu7 Set this bit to clear channel7 event interrupt.
func (r *RegisterIntclrType) SetCntthreventu7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldCntthreventu7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldCntthreventu7Mask)
	}
}

type RegisterUstatusType uint32

func (r *RegisterUstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUstatusFieldCorestatusu0Shift = 0
	RegisterUstatusFieldCorestatusu0Mask  = 0xffffffff
)

func (r *RegisterUstatusType) GetCorestatusu0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterUstatusFieldCorestatusu0Mask) >> RegisterUstatusFieldCorestatusu0Shift)
}

const (
	RegisterUstatusFieldZeromodeShift = 0
	RegisterUstatusFieldZeromodeMask  = 0x3
)

func (r *RegisterUstatusType) GetZeromode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUstatusFieldZeromodeMask) >> RegisterUstatusFieldZeromodeShift)
}

func (r *RegisterUstatusType) SetZeromode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUstatusFieldZeromodeMask)|(uint32(value)<<RegisterUstatusFieldZeromodeShift))
}

const (
	RegisterUstatusFieldThres1Shift = 2
	RegisterUstatusFieldThres1Mask  = 0x4
)

func (r *RegisterUstatusType) GetThres1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUstatusFieldThres1Mask) != 0
}

func (r *RegisterUstatusType) SetThres1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUstatusFieldThres1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUstatusFieldThres1Mask)
	}
}

const (
	RegisterUstatusFieldThres0Shift = 3
	RegisterUstatusFieldThres0Mask  = 0x8
)

func (r *RegisterUstatusType) GetThres0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUstatusFieldThres0Mask) != 0
}

func (r *RegisterUstatusType) SetThres0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUstatusFieldThres0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUstatusFieldThres0Mask)
	}
}

const (
	RegisterUstatusFieldLlimShift = 4
	RegisterUstatusFieldLlimMask  = 0x10
)

func (r *RegisterUstatusType) GetLlim() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUstatusFieldLlimMask) != 0
}

func (r *RegisterUstatusType) SetLlim(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUstatusFieldLlimMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUstatusFieldLlimMask)
	}
}

const (
	RegisterUstatusFieldHlimShift = 5
	RegisterUstatusFieldHlimMask  = 0x20
)

func (r *RegisterUstatusType) GetHlim() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUstatusFieldHlimMask) != 0
}

func (r *RegisterUstatusType) SetHlim(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUstatusFieldHlimMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUstatusFieldHlimMask)
	}
}

const (
	RegisterUstatusFieldZeroShift = 6
	RegisterUstatusFieldZeroMask  = 0x40
)

func (r *RegisterUstatusType) GetZero() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUstatusFieldZeroMask) != 0
}

func (r *RegisterUstatusType) SetZero(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUstatusFieldZeroMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUstatusFieldZeroMask)
	}
}

type RegisterCtrlType uint32

func (r *RegisterCtrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrlFieldCntrstu0Shift = 0
	RegisterCtrlFieldCntrstu0Mask  = 0x1
)

// GetCntrstu0 Set this bit to clear unit0's counter.
func (r *RegisterCtrlType) GetCntrstu0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldCntrstu0Mask) != 0
}

// SetCntrstu0 Set this bit to clear unit0's counter.
func (r *RegisterCtrlType) SetCntrstu0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldCntrstu0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldCntrstu0Mask)
	}
}

const (
	RegisterCtrlFieldCntpauseu0Shift = 1
	RegisterCtrlFieldCntpauseu0Mask  = 0x2
)

// GetCntpauseu0 Set this bit to pause unit0's counter.
func (r *RegisterCtrlType) GetCntpauseu0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldCntpauseu0Mask) != 0
}

// SetCntpauseu0 Set this bit to pause unit0's counter.
func (r *RegisterCtrlType) SetCntpauseu0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldCntpauseu0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldCntpauseu0Mask)
	}
}

const (
	RegisterCtrlFieldCntrstu1Shift = 2
	RegisterCtrlFieldCntrstu1Mask  = 0x4
)

// GetCntrstu1 Set this bit to clear unit1's counter.
func (r *RegisterCtrlType) GetCntrstu1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldCntrstu1Mask) != 0
}

// SetCntrstu1 Set this bit to clear unit1's counter.
func (r *RegisterCtrlType) SetCntrstu1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldCntrstu1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldCntrstu1Mask)
	}
}

const (
	RegisterCtrlFieldCntpauseu1Shift = 3
	RegisterCtrlFieldCntpauseu1Mask  = 0x8
)

// GetCntpauseu1 Set this bit to pause unit1's counter.
func (r *RegisterCtrlType) GetCntpauseu1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldCntpauseu1Mask) != 0
}

// SetCntpauseu1 Set this bit to pause unit1's counter.
func (r *RegisterCtrlType) SetCntpauseu1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldCntpauseu1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldCntpauseu1Mask)
	}
}

const (
	RegisterCtrlFieldCntrstu2Shift = 4
	RegisterCtrlFieldCntrstu2Mask  = 0x10
)

// GetCntrstu2 Set this bit to clear unit2's counter.
func (r *RegisterCtrlType) GetCntrstu2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldCntrstu2Mask) != 0
}

// SetCntrstu2 Set this bit to clear unit2's counter.
func (r *RegisterCtrlType) SetCntrstu2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldCntrstu2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldCntrstu2Mask)
	}
}

const (
	RegisterCtrlFieldCntpauseu2Shift = 5
	RegisterCtrlFieldCntpauseu2Mask  = 0x20
)

// GetCntpauseu2 Set this bit to pause unit2's counter.
func (r *RegisterCtrlType) GetCntpauseu2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldCntpauseu2Mask) != 0
}

// SetCntpauseu2 Set this bit to pause unit2's counter.
func (r *RegisterCtrlType) SetCntpauseu2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldCntpauseu2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldCntpauseu2Mask)
	}
}

const (
	RegisterCtrlFieldCntrstu3Shift = 6
	RegisterCtrlFieldCntrstu3Mask  = 0x40
)

// GetCntrstu3 Set this bit to clear unit3's counter.
func (r *RegisterCtrlType) GetCntrstu3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldCntrstu3Mask) != 0
}

// SetCntrstu3 Set this bit to clear unit3's counter.
func (r *RegisterCtrlType) SetCntrstu3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldCntrstu3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldCntrstu3Mask)
	}
}

const (
	RegisterCtrlFieldCntpauseu3Shift = 7
	RegisterCtrlFieldCntpauseu3Mask  = 0x80
)

// GetCntpauseu3 Set this bit to pause unit3's counter.
func (r *RegisterCtrlType) GetCntpauseu3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldCntpauseu3Mask) != 0
}

// SetCntpauseu3 Set this bit to pause unit3's counter.
func (r *RegisterCtrlType) SetCntpauseu3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldCntpauseu3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldCntpauseu3Mask)
	}
}

const (
	RegisterCtrlFieldCntrstu4Shift = 8
	RegisterCtrlFieldCntrstu4Mask  = 0x100
)

// GetCntrstu4 Set this bit to clear unit4's counter.
func (r *RegisterCtrlType) GetCntrstu4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldCntrstu4Mask) != 0
}

// SetCntrstu4 Set this bit to clear unit4's counter.
func (r *RegisterCtrlType) SetCntrstu4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldCntrstu4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldCntrstu4Mask)
	}
}

const (
	RegisterCtrlFieldCntpauseu4Shift = 9
	RegisterCtrlFieldCntpauseu4Mask  = 0x200
)

// GetCntpauseu4 Set this bit to pause unit4's counter.
func (r *RegisterCtrlType) GetCntpauseu4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldCntpauseu4Mask) != 0
}

// SetCntpauseu4 Set this bit to pause unit4's counter.
func (r *RegisterCtrlType) SetCntpauseu4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldCntpauseu4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldCntpauseu4Mask)
	}
}

const (
	RegisterCtrlFieldCntrstu5Shift = 10
	RegisterCtrlFieldCntrstu5Mask  = 0x400
)

// GetCntrstu5 Set this bit to clear unit5's counter.
func (r *RegisterCtrlType) GetCntrstu5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldCntrstu5Mask) != 0
}

// SetCntrstu5 Set this bit to clear unit5's counter.
func (r *RegisterCtrlType) SetCntrstu5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldCntrstu5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldCntrstu5Mask)
	}
}

const (
	RegisterCtrlFieldCntpauseu5Shift = 11
	RegisterCtrlFieldCntpauseu5Mask  = 0x800
)

// GetCntpauseu5 Set this bit to pause unit5's counter.
func (r *RegisterCtrlType) GetCntpauseu5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldCntpauseu5Mask) != 0
}

// SetCntpauseu5 Set this bit to pause unit5's counter.
func (r *RegisterCtrlType) SetCntpauseu5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldCntpauseu5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldCntpauseu5Mask)
	}
}

const (
	RegisterCtrlFieldCntrstu6Shift = 12
	RegisterCtrlFieldCntrstu6Mask  = 0x1000
)

// GetCntrstu6 Set this bit to clear unit6's counter.
func (r *RegisterCtrlType) GetCntrstu6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldCntrstu6Mask) != 0
}

// SetCntrstu6 Set this bit to clear unit6's counter.
func (r *RegisterCtrlType) SetCntrstu6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldCntrstu6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldCntrstu6Mask)
	}
}

const (
	RegisterCtrlFieldCntpauseu6Shift = 13
	RegisterCtrlFieldCntpauseu6Mask  = 0x2000
)

// GetCntpauseu6 Set this bit to pause unit6's counter.
func (r *RegisterCtrlType) GetCntpauseu6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldCntpauseu6Mask) != 0
}

// SetCntpauseu6 Set this bit to pause unit6's counter.
func (r *RegisterCtrlType) SetCntpauseu6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldCntpauseu6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldCntpauseu6Mask)
	}
}

const (
	RegisterCtrlFieldCntrstu7Shift = 14
	RegisterCtrlFieldCntrstu7Mask  = 0x4000
)

// GetCntrstu7 Set this bit to clear unit7's counter.
func (r *RegisterCtrlType) GetCntrstu7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldCntrstu7Mask) != 0
}

// SetCntrstu7 Set this bit to clear unit7's counter.
func (r *RegisterCtrlType) SetCntrstu7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldCntrstu7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldCntrstu7Mask)
	}
}

const (
	RegisterCtrlFieldCntpauseu7Shift = 15
	RegisterCtrlFieldCntpauseu7Mask  = 0x8000
)

// GetCntpauseu7 Set this bit to pause unit7's counter.
func (r *RegisterCtrlType) GetCntpauseu7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldCntpauseu7Mask) != 0
}

// SetCntpauseu7 Set this bit to pause unit7's counter.
func (r *RegisterCtrlType) SetCntpauseu7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldCntpauseu7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldCntpauseu7Mask)
	}
}

const (
	RegisterCtrlFieldClkenShift = 16
	RegisterCtrlFieldClkenMask  = 0x10000
)

func (r *RegisterCtrlType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldClkenMask) != 0
}

func (r *RegisterCtrlType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldClkenMask)
	}
}

type RegisterDateType uint32

func (r *RegisterDateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDateFieldDateShift = 0
	RegisterDateFieldDateMask  = 0xffffffff
)

func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
