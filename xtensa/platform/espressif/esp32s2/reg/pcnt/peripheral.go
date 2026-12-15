//go:build xtensa && lx7 && esp32s2

package pcnt

import (
	"unsafe"
	"volatile"
)

var (
	Pcnt = (*_pcnt)(unsafe.Pointer(uintptr(0x3f417000)))
)

type _pcnt struct {
	Uconf0  [4]RegisterUconf0Type
	_       [32]byte
	Ucnt    [4]RegisterUcntType
	Intraw  RegisterIntrawType
	Intst   RegisterIntstType
	Intena  RegisterIntenaType
	Intclr  RegisterIntclrType
	Ustatus [4]RegisterUstatusType
	Ctrl    RegisterCtrlType
	_       [152]byte
	Date    RegisterDateType
}

func (p *_pcnt) Uconf1() *RegisterUconf1Type {
	return (*RegisterUconf1Type)(unsafe.Add(unsafe.Pointer(p), 0x4))
}

func (p *_pcnt) Uconf2() *RegisterUconf2Type {
	return (*RegisterUconf2Type)(unsafe.Add(unsafe.Pointer(p), 0x8))
}

// RegisterUconf0Type Configuration register 0 for unit %s
type RegisterUconf0Type uint32

func (r *RegisterUconf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUconf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUconf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUconf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUconf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUconf0FieldFilterthresShift = 0
	RegisterUconf0FieldFilterthresMask  = 0x3ff
)

// GetFilterthres This sets the maximum threshold, in APB_CLK cycles, for the filter. Any pulses with width less than this will be ignored when the filter is enabled.
func (r *RegisterUconf0Type) GetFilterthres() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterUconf0FieldFilterthresMask) >> RegisterUconf0FieldFilterthresShift)
}

// SetFilterthres This sets the maximum threshold, in APB_CLK cycles, for the filter. Any pulses with width less than this will be ignored when the filter is enabled.
func (r *RegisterUconf0Type) SetFilterthres(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUconf0FieldFilterthresMask)|(uint32(value)<<RegisterUconf0FieldFilterthresShift))
}

const (
	RegisterUconf0FieldFilterenShift = 10
	RegisterUconf0FieldFilterenMask  = 0x400
)

// GetFilteren This is the enable bit for unit %s's input filter.
func (r *RegisterUconf0Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUconf0FieldFilterenMask) != 0
}

// SetFilteren This is the enable bit for unit %s's input filter.
func (r *RegisterUconf0Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUconf0FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUconf0FieldFilterenMask)
	}
}

const (
	RegisterUconf0FieldThrzeroenShift = 11
	RegisterUconf0FieldThrzeroenMask  = 0x800
)

// GetThrzeroen This is the enable bit for unit %s's zero comparator.
func (r *RegisterUconf0Type) GetThrzeroen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUconf0FieldThrzeroenMask) != 0
}

// SetThrzeroen This is the enable bit for unit %s's zero comparator.
func (r *RegisterUconf0Type) SetThrzeroen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUconf0FieldThrzeroenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUconf0FieldThrzeroenMask)
	}
}

const (
	RegisterUconf0FieldThrhlimenShift = 12
	RegisterUconf0FieldThrhlimenMask  = 0x1000
)

// GetThrhlimen This is the enable bit for unit %s's thr_h_lim comparator.
func (r *RegisterUconf0Type) GetThrhlimen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUconf0FieldThrhlimenMask) != 0
}

// SetThrhlimen This is the enable bit for unit %s's thr_h_lim comparator.
func (r *RegisterUconf0Type) SetThrhlimen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUconf0FieldThrhlimenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUconf0FieldThrhlimenMask)
	}
}

const (
	RegisterUconf0FieldThrllimenShift = 13
	RegisterUconf0FieldThrllimenMask  = 0x2000
)

// GetThrllimen This is the enable bit for unit %s's thr_l_lim comparator.
func (r *RegisterUconf0Type) GetThrllimen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUconf0FieldThrllimenMask) != 0
}

// SetThrllimen This is the enable bit for unit %s's thr_l_lim comparator.
func (r *RegisterUconf0Type) SetThrllimen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUconf0FieldThrllimenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUconf0FieldThrllimenMask)
	}
}

const (
	RegisterUconf0FieldThrthres0enShift = 14
	RegisterUconf0FieldThrthres0enMask  = 0x4000
)

// GetThrthres0en This is the enable bit for unit %s's thres0 comparator.
func (r *RegisterUconf0Type) GetThrthres0en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUconf0FieldThrthres0enMask) != 0
}

// SetThrthres0en This is the enable bit for unit %s's thres0 comparator.
func (r *RegisterUconf0Type) SetThrthres0en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUconf0FieldThrthres0enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUconf0FieldThrthres0enMask)
	}
}

const (
	RegisterUconf0FieldThrthres1enShift = 15
	RegisterUconf0FieldThrthres1enMask  = 0x8000
)

// GetThrthres1en This is the enable bit for unit %s's thres1 comparator.
func (r *RegisterUconf0Type) GetThrthres1en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUconf0FieldThrthres1enMask) != 0
}

// SetThrthres1en This is the enable bit for unit %s's thres1 comparator.
func (r *RegisterUconf0Type) SetThrthres1en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUconf0FieldThrthres1enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUconf0FieldThrthres1enMask)
	}
}

const (
	RegisterUconf0FieldCh0negmodeShift = 16
	RegisterUconf0FieldCh0negmodeMask  = 0x30000
)

// GetCh0negmode This register sets the behavior when the signal input of channel 0 detects a negative edge. 1: Increase the counter. 2: Decrease the counter. 0, 3: No effect on counter.
func (r *RegisterUconf0Type) GetCh0negmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUconf0FieldCh0negmodeMask) >> RegisterUconf0FieldCh0negmodeShift)
}

// SetCh0negmode This register sets the behavior when the signal input of channel 0 detects a negative edge. 1: Increase the counter. 2: Decrease the counter. 0, 3: No effect on counter.
func (r *RegisterUconf0Type) SetCh0negmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUconf0FieldCh0negmodeMask)|(uint32(value)<<RegisterUconf0FieldCh0negmodeShift))
}

const (
	RegisterUconf0FieldCh0posmodeShift = 18
	RegisterUconf0FieldCh0posmodeMask  = 0xc0000
)

// GetCh0posmode This register sets the behavior when the signal input of channel 0 detects a positive edge. 1: Increase the counter. 2: Decrease the counter. 0, 3: No effect on counter.
func (r *RegisterUconf0Type) GetCh0posmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUconf0FieldCh0posmodeMask) >> RegisterUconf0FieldCh0posmodeShift)
}

// SetCh0posmode This register sets the behavior when the signal input of channel 0 detects a positive edge. 1: Increase the counter. 2: Decrease the counter. 0, 3: No effect on counter.
func (r *RegisterUconf0Type) SetCh0posmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUconf0FieldCh0posmodeMask)|(uint32(value)<<RegisterUconf0FieldCh0posmodeShift))
}

const (
	RegisterUconf0FieldCh0hctrlmodeShift = 20
	RegisterUconf0FieldCh0hctrlmodeMask  = 0x300000
)

// GetCh0hctrlmode This register configures how the CH%s_POS_MODE/CH%s_NEG_MODE settings will be modified when the control signal is high. 0: No modification. 1: Invert behavior (increase -> decrease, decrease -> increase). 2, 3: Inhibit counter modification.
func (r *RegisterUconf0Type) GetCh0hctrlmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUconf0FieldCh0hctrlmodeMask) >> RegisterUconf0FieldCh0hctrlmodeShift)
}

// SetCh0hctrlmode This register configures how the CH%s_POS_MODE/CH%s_NEG_MODE settings will be modified when the control signal is high. 0: No modification. 1: Invert behavior (increase -> decrease, decrease -> increase). 2, 3: Inhibit counter modification.
func (r *RegisterUconf0Type) SetCh0hctrlmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUconf0FieldCh0hctrlmodeMask)|(uint32(value)<<RegisterUconf0FieldCh0hctrlmodeShift))
}

const (
	RegisterUconf0FieldCh0lctrlmodeShift = 22
	RegisterUconf0FieldCh0lctrlmodeMask  = 0xc00000
)

// GetCh0lctrlmode This register configures how the CH%s_POS_MODE/CH%s_NEG_MODE settings will be modified when the control signal is low. 0: No modification. 1: Invert behavior (increase -> decrease, decrease -> increase). 2, 3: Inhibit counter modification.
func (r *RegisterUconf0Type) GetCh0lctrlmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUconf0FieldCh0lctrlmodeMask) >> RegisterUconf0FieldCh0lctrlmodeShift)
}

// SetCh0lctrlmode This register configures how the CH%s_POS_MODE/CH%s_NEG_MODE settings will be modified when the control signal is low. 0: No modification. 1: Invert behavior (increase -> decrease, decrease -> increase). 2, 3: Inhibit counter modification.
func (r *RegisterUconf0Type) SetCh0lctrlmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUconf0FieldCh0lctrlmodeMask)|(uint32(value)<<RegisterUconf0FieldCh0lctrlmodeShift))
}

const (
	RegisterUconf0FieldCh1negmodeShift = 24
	RegisterUconf0FieldCh1negmodeMask  = 0x3000000
)

// GetCh1negmode This register sets the behavior when the signal input of channel 1 detects a negative edge. 1: Increment the counter. 2: Decrement the counter. 0, 3: No effect on counter.
func (r *RegisterUconf0Type) GetCh1negmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUconf0FieldCh1negmodeMask) >> RegisterUconf0FieldCh1negmodeShift)
}

// SetCh1negmode This register sets the behavior when the signal input of channel 1 detects a negative edge. 1: Increment the counter. 2: Decrement the counter. 0, 3: No effect on counter.
func (r *RegisterUconf0Type) SetCh1negmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUconf0FieldCh1negmodeMask)|(uint32(value)<<RegisterUconf0FieldCh1negmodeShift))
}

const (
	RegisterUconf0FieldCh1posmodeShift = 26
	RegisterUconf0FieldCh1posmodeMask  = 0xc000000
)

// GetCh1posmode This register sets the behavior when the signal input of channel 1 detects a positive edge. 1: Increment the counter. 2: Decrement the counter. 0, 3: No effect on counter.
func (r *RegisterUconf0Type) GetCh1posmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUconf0FieldCh1posmodeMask) >> RegisterUconf0FieldCh1posmodeShift)
}

// SetCh1posmode This register sets the behavior when the signal input of channel 1 detects a positive edge. 1: Increment the counter. 2: Decrement the counter. 0, 3: No effect on counter.
func (r *RegisterUconf0Type) SetCh1posmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUconf0FieldCh1posmodeMask)|(uint32(value)<<RegisterUconf0FieldCh1posmodeShift))
}

const (
	RegisterUconf0FieldCh1hctrlmodeShift = 28
	RegisterUconf0FieldCh1hctrlmodeMask  = 0x30000000
)

// GetCh1hctrlmode This register configures how the CH%s_POS_MODE/CH%s_NEG_MODE settings will be modified when the control signal is high. 0: No modification. 1: Invert behavior (increase -> decrease, decrease -> increase). 2, 3: Inhibit counter modification.
func (r *RegisterUconf0Type) GetCh1hctrlmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUconf0FieldCh1hctrlmodeMask) >> RegisterUconf0FieldCh1hctrlmodeShift)
}

// SetCh1hctrlmode This register configures how the CH%s_POS_MODE/CH%s_NEG_MODE settings will be modified when the control signal is high. 0: No modification. 1: Invert behavior (increase -> decrease, decrease -> increase). 2, 3: Inhibit counter modification.
func (r *RegisterUconf0Type) SetCh1hctrlmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUconf0FieldCh1hctrlmodeMask)|(uint32(value)<<RegisterUconf0FieldCh1hctrlmodeShift))
}

const (
	RegisterUconf0FieldCh1lctrlmodeShift = 30
	RegisterUconf0FieldCh1lctrlmodeMask  = 0xc0000000
)

// GetCh1lctrlmode This register configures how the CH%s_POS_MODE/CH%s_NEG_MODE settings will be modified when the control signal is low. 0: No modification. 1: Invert behavior (increase -> decrease, decrease -> increase). 2, 3: Inhibit counter modification.
func (r *RegisterUconf0Type) GetCh1lctrlmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUconf0FieldCh1lctrlmodeMask) >> RegisterUconf0FieldCh1lctrlmodeShift)
}

// SetCh1lctrlmode This register configures how the CH%s_POS_MODE/CH%s_NEG_MODE settings will be modified when the control signal is low. 0: No modification. 1: Invert behavior (increase -> decrease, decrease -> increase). 2, 3: Inhibit counter modification.
func (r *RegisterUconf0Type) SetCh1lctrlmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUconf0FieldCh1lctrlmodeMask)|(uint32(value)<<RegisterUconf0FieldCh1lctrlmodeShift))
}

// RegisterUconf1Type Configuration register 1 for unit %s
type RegisterUconf1Type uint32

func (r *RegisterUconf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUconf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUconf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUconf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUconf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUconf1FieldCntthres0Shift = 0
	RegisterUconf1FieldCntthres0Mask  = 0xffff
)

// GetCntthres0 This register is used to configure the thres0 value for unit %s.
func (r *RegisterUconf1Type) GetCntthres0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterUconf1FieldCntthres0Mask) >> RegisterUconf1FieldCntthres0Shift)
}

// SetCntthres0 This register is used to configure the thres0 value for unit %s.
func (r *RegisterUconf1Type) SetCntthres0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUconf1FieldCntthres0Mask)|(uint32(value)<<RegisterUconf1FieldCntthres0Shift))
}

const (
	RegisterUconf1FieldCntthres1Shift = 16
	RegisterUconf1FieldCntthres1Mask  = 0xffff0000
)

// GetCntthres1 This register is used to configure the thres1 value for unit %s.
func (r *RegisterUconf1Type) GetCntthres1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterUconf1FieldCntthres1Mask) >> RegisterUconf1FieldCntthres1Shift)
}

// SetCntthres1 This register is used to configure the thres1 value for unit %s.
func (r *RegisterUconf1Type) SetCntthres1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUconf1FieldCntthres1Mask)|(uint32(value)<<RegisterUconf1FieldCntthres1Shift))
}

// RegisterUconf2Type Configuration register 2 for unit %s
type RegisterUconf2Type uint32

func (r *RegisterUconf2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUconf2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUconf2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUconf2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUconf2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUconf2FieldCnthlimShift = 0
	RegisterUconf2FieldCnthlimMask  = 0xffff
)

// GetCnthlim This register is used to configure the thr_h_lim value for unit %s.
func (r *RegisterUconf2Type) GetCnthlim() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterUconf2FieldCnthlimMask) >> RegisterUconf2FieldCnthlimShift)
}

// SetCnthlim This register is used to configure the thr_h_lim value for unit %s.
func (r *RegisterUconf2Type) SetCnthlim(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUconf2FieldCnthlimMask)|(uint32(value)<<RegisterUconf2FieldCnthlimShift))
}

const (
	RegisterUconf2FieldCntllimShift = 16
	RegisterUconf2FieldCntllimMask  = 0xffff0000
)

// GetCntllim This register is used to configure the thr_l_lim value for unit %s.
func (r *RegisterUconf2Type) GetCntllim() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterUconf2FieldCntllimMask) >> RegisterUconf2FieldCntllimShift)
}

// SetCntllim This register is used to configure the thr_l_lim value for unit %s.
func (r *RegisterUconf2Type) SetCntllim(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUconf2FieldCntllimMask)|(uint32(value)<<RegisterUconf2FieldCntllimShift))
}

// RegisterUcntType Counter value for unit %s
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

// GetCnt This register stores the current pulse count value for unit %s.
func (r *RegisterUcntType) GetCnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterUcntFieldCntMask) >> RegisterUcntFieldCntShift)
}

// RegisterIntrawType Interrupt raw status register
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

// GetCntthreventu0 The raw interrupt status bit for the PCNT_CNT_THR_EVENT_U0_INT interrupt.
func (r *RegisterIntrawType) GetCntthreventu0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldCntthreventu0Mask) != 0
}

const (
	RegisterIntrawFieldCntthreventu1Shift = 1
	RegisterIntrawFieldCntthreventu1Mask  = 0x2
)

// GetCntthreventu1 The raw interrupt status bit for the PCNT_CNT_THR_EVENT_U1_INT interrupt.
func (r *RegisterIntrawType) GetCntthreventu1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldCntthreventu1Mask) != 0
}

const (
	RegisterIntrawFieldCntthreventu2Shift = 2
	RegisterIntrawFieldCntthreventu2Mask  = 0x4
)

// GetCntthreventu2 The raw interrupt status bit for the PCNT_CNT_THR_EVENT_U2_INT interrupt.
func (r *RegisterIntrawType) GetCntthreventu2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldCntthreventu2Mask) != 0
}

const (
	RegisterIntrawFieldCntthreventu3Shift = 3
	RegisterIntrawFieldCntthreventu3Mask  = 0x8
)

// GetCntthreventu3 The raw interrupt status bit for the PCNT_CNT_THR_EVENT_U3_INT interrupt.
func (r *RegisterIntrawType) GetCntthreventu3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldCntthreventu3Mask) != 0
}

// RegisterIntstType Interrupt status register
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

// GetCntthreventu0 The masked interrupt status bit for the PCNT_CNT_THR_EVENT_U0_INT interrupt.
func (r *RegisterIntstType) GetCntthreventu0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldCntthreventu0Mask) != 0
}

const (
	RegisterIntstFieldCntthreventu1Shift = 1
	RegisterIntstFieldCntthreventu1Mask  = 0x2
)

// GetCntthreventu1 The masked interrupt status bit for the PCNT_CNT_THR_EVENT_U1_INT interrupt.
func (r *RegisterIntstType) GetCntthreventu1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldCntthreventu1Mask) != 0
}

const (
	RegisterIntstFieldCntthreventu2Shift = 2
	RegisterIntstFieldCntthreventu2Mask  = 0x4
)

// GetCntthreventu2 The masked interrupt status bit for the PCNT_CNT_THR_EVENT_U2_INT interrupt.
func (r *RegisterIntstType) GetCntthreventu2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldCntthreventu2Mask) != 0
}

const (
	RegisterIntstFieldCntthreventu3Shift = 3
	RegisterIntstFieldCntthreventu3Mask  = 0x8
)

// GetCntthreventu3 The masked interrupt status bit for the PCNT_CNT_THR_EVENT_U3_INT interrupt.
func (r *RegisterIntstType) GetCntthreventu3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldCntthreventu3Mask) != 0
}

// RegisterIntenaType Interrupt enable register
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

// GetCntthreventu0 The interrupt enable bit for the PCNT_CNT_THR_EVENT_U0_INT interrupt.
func (r *RegisterIntenaType) GetCntthreventu0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldCntthreventu0Mask) != 0
}

// SetCntthreventu0 The interrupt enable bit for the PCNT_CNT_THR_EVENT_U0_INT interrupt.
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

// GetCntthreventu1 The interrupt enable bit for the PCNT_CNT_THR_EVENT_U1_INT interrupt.
func (r *RegisterIntenaType) GetCntthreventu1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldCntthreventu1Mask) != 0
}

// SetCntthreventu1 The interrupt enable bit for the PCNT_CNT_THR_EVENT_U1_INT interrupt.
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

// GetCntthreventu2 The interrupt enable bit for the PCNT_CNT_THR_EVENT_U2_INT interrupt.
func (r *RegisterIntenaType) GetCntthreventu2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldCntthreventu2Mask) != 0
}

// SetCntthreventu2 The interrupt enable bit for the PCNT_CNT_THR_EVENT_U2_INT interrupt.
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

// GetCntthreventu3 The interrupt enable bit for the PCNT_CNT_THR_EVENT_U3_INT interrupt.
func (r *RegisterIntenaType) GetCntthreventu3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldCntthreventu3Mask) != 0
}

// SetCntthreventu3 The interrupt enable bit for the PCNT_CNT_THR_EVENT_U3_INT interrupt.
func (r *RegisterIntenaType) SetCntthreventu3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldCntthreventu3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldCntthreventu3Mask)
	}
}

// RegisterIntclrType Interrupt clear register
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

// SetCntthreventu0 Set this bit to clear the PCNT_CNT_THR_EVENT_U0_INT interrupt.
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

// SetCntthreventu1 Set this bit to clear the PCNT_CNT_THR_EVENT_U1_INT interrupt.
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

// SetCntthreventu2 Set this bit to clear the PCNT_CNT_THR_EVENT_U2_INT interrupt.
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

// SetCntthreventu3 Set this bit to clear the PCNT_CNT_THR_EVENT_U3_INT interrupt.
func (r *RegisterIntclrType) SetCntthreventu3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldCntthreventu3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldCntthreventu3Mask)
	}
}

// RegisterUstatusType PNCT UNIT%s status register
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
	RegisterUstatusFieldZeromodeShift = 0
	RegisterUstatusFieldZeromodeMask  = 0x3
)

// GetZeromode The pulse counter status of PCNT_U%s corresponding to 0. 0: pulse counter decreases from positive to 0. 1: pulse counter increases from negative to 0. 2: pulse counter is negative. 3: pulse counter is positive.
func (r *RegisterUstatusType) GetZeromode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUstatusFieldZeromodeMask) >> RegisterUstatusFieldZeromodeShift)
}

const (
	RegisterUstatusFieldThres1Shift = 2
	RegisterUstatusFieldThres1Mask  = 0x4
)

// GetThres1 The latched value of thres1 event of PCNT_U%s when threshold event interrupt is valid. 1: the current pulse counter equals to thres1 and thres1 event is valid. 0: others.
func (r *RegisterUstatusType) GetThres1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUstatusFieldThres1Mask) != 0
}

const (
	RegisterUstatusFieldThres0Shift = 3
	RegisterUstatusFieldThres0Mask  = 0x8
)

// GetThres0 The latched value of thres0 event of PCNT_U%s when threshold event interrupt is valid. 1: the current pulse counter equals to thres0 and thres0 event is valid. 0: others.
func (r *RegisterUstatusType) GetThres0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUstatusFieldThres0Mask) != 0
}

const (
	RegisterUstatusFieldLlimShift = 4
	RegisterUstatusFieldLlimMask  = 0x10
)

// GetLlim The latched value of low limit event of PCNT_U%s when threshold event interrupt is valid. 1: the current pulse counter equals to thr_l_lim and low limit event is valid. 0: others.
func (r *RegisterUstatusType) GetLlim() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUstatusFieldLlimMask) != 0
}

const (
	RegisterUstatusFieldHlimShift = 5
	RegisterUstatusFieldHlimMask  = 0x20
)

// GetHlim The latched value of high limit event of PCNT_U%s when threshold event interrupt is valid. 1: the current pulse counter equals to thr_h_lim and high limit event is valid. 0: others.
func (r *RegisterUstatusType) GetHlim() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUstatusFieldHlimMask) != 0
}

const (
	RegisterUstatusFieldZeroShift = 6
	RegisterUstatusFieldZeroMask  = 0x40
)

// GetZero The latched value of zero threshold event of PCNT_U%s when threshold event interrupt is valid. 1: the current pulse counter equals to 0 and zero threshold event is valid. 0: others.
func (r *RegisterUstatusType) GetZero() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUstatusFieldZeroMask) != 0
}

// RegisterCtrlType Control register for all counters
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

// GetCntrstu0 Set this bit to clear unit 0's counter.
func (r *RegisterCtrlType) GetCntrstu0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldCntrstu0Mask) != 0
}

// SetCntrstu0 Set this bit to clear unit 0's counter.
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

// GetCntpauseu0 Set this bit to freeze unit 1's counter.
func (r *RegisterCtrlType) GetCntpauseu0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldCntpauseu0Mask) != 0
}

// SetCntpauseu0 Set this bit to freeze unit 1's counter.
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

// GetCntrstu1 Set this bit to clear unit 2's counter.
func (r *RegisterCtrlType) GetCntrstu1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldCntrstu1Mask) != 0
}

// SetCntrstu1 Set this bit to clear unit 2's counter.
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

// GetCntpauseu1 Set this bit to freeze unit 3's counter.
func (r *RegisterCtrlType) GetCntpauseu1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldCntpauseu1Mask) != 0
}

// SetCntpauseu1 Set this bit to freeze unit 3's counter.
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

// GetCntrstu2 Set this bit to clear unit 4's counter.
func (r *RegisterCtrlType) GetCntrstu2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldCntrstu2Mask) != 0
}

// SetCntrstu2 Set this bit to clear unit 4's counter.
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

// GetCntpauseu2 Set this bit to freeze unit 5's counter.
func (r *RegisterCtrlType) GetCntpauseu2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldCntpauseu2Mask) != 0
}

// SetCntpauseu2 Set this bit to freeze unit 5's counter.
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

// GetCntrstu3 Set this bit to clear unit 6's counter.
func (r *RegisterCtrlType) GetCntrstu3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldCntrstu3Mask) != 0
}

// SetCntrstu3 Set this bit to clear unit 6's counter.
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

// GetCntpauseu3 Set this bit to freeze unit 7's counter.
func (r *RegisterCtrlType) GetCntpauseu3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldCntpauseu3Mask) != 0
}

// SetCntpauseu3 Set this bit to freeze unit 7's counter.
func (r *RegisterCtrlType) SetCntpauseu3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldCntpauseu3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldCntpauseu3Mask)
	}
}

const (
	RegisterCtrlFieldClkenShift = 16
	RegisterCtrlFieldClkenMask  = 0x10000
)

// GetClken The registers clock gate enable signal of PCNT module. 1: the registers can be read and written by application. 0: the registers can not be read or written by application
func (r *RegisterCtrlType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldClkenMask) != 0
}

// SetClken The registers clock gate enable signal of PCNT module. 1: the registers can be read and written by application. 0: the registers can not be read or written by application
func (r *RegisterCtrlType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldClkenMask)
	}
}

// RegisterDateType PCNT version control register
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

// GetDate This is the PCNT version control register.
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate This is the PCNT version control register.
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
