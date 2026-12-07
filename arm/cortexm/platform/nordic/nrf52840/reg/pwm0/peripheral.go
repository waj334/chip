//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package pwm0

import (
	"unsafe"
	"volatile"
)

var (
	Pwm0 = (*_pwm0)(unsafe.Pointer(uintptr(0x4001c000)))
	Pwm1 = (*_pwm0)(unsafe.Pointer(uintptr(0x40021000)))
	Pwm2 = (*_pwm0)(unsafe.Pointer(uintptr(0x40022000)))
	Pwm3 = (*_pwm0)(unsafe.Pointer(uintptr(0x4002d000)))

	Instances = [4]*_pwm0{
		Pwm0,
		Pwm1,
		Pwm2,
		Pwm3,
	}
)

type _pwm0 struct {
	_                  [4]byte
	Tasksstop          RegisterTasksstopType
	Tasksseqstart      [2]RegisterTasksseqstartType
	Tasksnextstep      RegisterTasksnextstepType
	_                  [240]byte
	Eventsstopped      RegisterEventsstoppedType
	Eventsseqstarted   [2]RegisterEventsseqstartedType
	Eventsseqend       [2]RegisterEventsseqendType
	Eventspwmperiodend RegisterEventspwmperiodendType
	Eventsloopsdone    RegisterEventsloopsdoneType
	_                  [224]byte
	Shorts             RegisterShortsType
	_                  [252]byte
	Inten              RegisterIntenType
	Intenset           RegisterIntensetType
	Intenclr           RegisterIntenclrType
	_                  [500]byte
	Enable             RegisterEnableType
	Mode               RegisterModeType
	Countertop         RegisterCountertopType
	Prescaler          RegisterPrescalerType
	Decoder            RegisterDecoderType
	Loop               RegisterLoopType
	_                  [8]byte
	Seq                [2]_subSeq
	Psel               _subPsel
}

type _subSeq struct {
	Ptr      RegisterPtrType
	Cnt      RegisterCntType
	Refresh  RegisterRefreshType
	Enddelay RegisterEnddelayType
	_        [16]byte
}

type _subPsel struct {
	Out [4]RegisterOutType
}

// RegisterTasksstopType Stops PWM pulse generation on all channels at the end of current PWM period, and stops sequence playback
type RegisterTasksstopType uint32

func (r *RegisterTasksstopType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksstopType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksstopType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksstopType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksstopType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksstopFieldTasks_stopEnumType bool

const (
	// RegisterTasksstopFieldTasksstopEnumTrigger Trigger task
	RegisterTasksstopFieldTasksstopEnumTrigger RegisterTasksstopFieldTasks_stopEnumType = true

	RegisterTasksstopFieldTasksstopShift = 0
	RegisterTasksstopFieldTasksstopMask  = 0x1
)

// SetTasksstop Stops PWM pulse generation on all channels at the end of current PWM period, and stops sequence playback
func (r *RegisterTasksstopType) SetTasksstop(value RegisterTasksstopFieldTasks_stopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstopFieldTasksstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstopFieldTasksstopMask)
	}
}

// RegisterTasksseqstartType Description collection: Loads the first PWM value on all enabled channels from sequence n, and starts playing that sequence at the rate defined in SEQ[n]REFRESH and/or DECODER.MODE. Causes PWM generation to start if not running.
type RegisterTasksseqstartType uint32

func (r *RegisterTasksseqstartType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksseqstartType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksseqstartType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksseqstartType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksseqstartType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksseqstartFieldTasks_seqstartEnumType bool

const (
	// RegisterTasksseqstartFieldTasksseqstartEnumTrigger Trigger task
	RegisterTasksseqstartFieldTasksseqstartEnumTrigger RegisterTasksseqstartFieldTasks_seqstartEnumType = true

	RegisterTasksseqstartFieldTasksseqstartShift = 0
	RegisterTasksseqstartFieldTasksseqstartMask  = 0x1
)

// SetTasksseqstart Loads the first PWM value on all enabled channels from sequence n, and starts playing that sequence at the rate defined in SEQ[n]REFRESH and/or DECODER.MODE. Causes PWM generation to start if not running.
func (r *RegisterTasksseqstartType) SetTasksseqstart(value RegisterTasksseqstartFieldTasks_seqstartEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksseqstartFieldTasksseqstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksseqstartFieldTasksseqstartMask)
	}
}

// RegisterTasksnextstepType Steps by one value in the current sequence on all enabled channels if DECODER.MODE=NextStep. Does not cause PWM generation to start if not running.
type RegisterTasksnextstepType uint32

func (r *RegisterTasksnextstepType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksnextstepType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksnextstepType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksnextstepType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksnextstepType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksnextstepFieldTasks_nextstepEnumType bool

const (
	// RegisterTasksnextstepFieldTasksnextstepEnumTrigger Trigger task
	RegisterTasksnextstepFieldTasksnextstepEnumTrigger RegisterTasksnextstepFieldTasks_nextstepEnumType = true

	RegisterTasksnextstepFieldTasksnextstepShift = 0
	RegisterTasksnextstepFieldTasksnextstepMask  = 0x1
)

// SetTasksnextstep Steps by one value in the current sequence on all enabled channels if DECODER.MODE=NextStep. Does not cause PWM generation to start if not running.
func (r *RegisterTasksnextstepType) SetTasksnextstep(value RegisterTasksnextstepFieldTasks_nextstepEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksnextstepFieldTasksnextstepMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksnextstepFieldTasksnextstepMask)
	}
}

// RegisterEventsstoppedType Response to STOP task, emitted when PWM pulses are no longer generated
type RegisterEventsstoppedType uint32

func (r *RegisterEventsstoppedType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsstoppedType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsstoppedType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsstoppedType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsstoppedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsstoppedFieldEvents_stoppedEnumType bool

const (
	// RegisterEventsstoppedFieldEventsstoppedEnumNotgenerated Event not generated
	RegisterEventsstoppedFieldEventsstoppedEnumNotgenerated RegisterEventsstoppedFieldEvents_stoppedEnumType = false

	// RegisterEventsstoppedFieldEventsstoppedEnumGenerated Event generated
	RegisterEventsstoppedFieldEventsstoppedEnumGenerated RegisterEventsstoppedFieldEvents_stoppedEnumType = true

	RegisterEventsstoppedFieldEventsstoppedShift = 0
	RegisterEventsstoppedFieldEventsstoppedMask  = 0x1
)

// GetEventsstopped Response to STOP task, emitted when PWM pulses are no longer generated
func (r *RegisterEventsstoppedType) GetEventsstopped() RegisterEventsstoppedFieldEvents_stoppedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsstoppedFieldEventsstoppedMask) != 0
}

// SetEventsstopped Response to STOP task, emitted when PWM pulses are no longer generated
func (r *RegisterEventsstoppedType) SetEventsstopped(value RegisterEventsstoppedFieldEvents_stoppedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsstoppedFieldEventsstoppedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsstoppedFieldEventsstoppedMask)
	}
}

// RegisterEventsseqstartedType Description collection: First PWM period started on sequence n
type RegisterEventsseqstartedType uint32

func (r *RegisterEventsseqstartedType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsseqstartedType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsseqstartedType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsseqstartedType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsseqstartedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsseqstartedFieldEvents_seqstartedEnumType bool

const (
	// RegisterEventsseqstartedFieldEventsseqstartedEnumNotgenerated Event not generated
	RegisterEventsseqstartedFieldEventsseqstartedEnumNotgenerated RegisterEventsseqstartedFieldEvents_seqstartedEnumType = false

	// RegisterEventsseqstartedFieldEventsseqstartedEnumGenerated Event generated
	RegisterEventsseqstartedFieldEventsseqstartedEnumGenerated RegisterEventsseqstartedFieldEvents_seqstartedEnumType = true

	RegisterEventsseqstartedFieldEventsseqstartedShift = 0
	RegisterEventsseqstartedFieldEventsseqstartedMask  = 0x1
)

// GetEventsseqstarted First PWM period started on sequence n
func (r *RegisterEventsseqstartedType) GetEventsseqstarted() RegisterEventsseqstartedFieldEvents_seqstartedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsseqstartedFieldEventsseqstartedMask) != 0
}

// SetEventsseqstarted First PWM period started on sequence n
func (r *RegisterEventsseqstartedType) SetEventsseqstarted(value RegisterEventsseqstartedFieldEvents_seqstartedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsseqstartedFieldEventsseqstartedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsseqstartedFieldEventsseqstartedMask)
	}
}

// RegisterEventsseqendType Description collection: Emitted at end of every sequence n, when last value from RAM has been applied to wave counter
type RegisterEventsseqendType uint32

func (r *RegisterEventsseqendType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsseqendType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsseqendType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsseqendType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsseqendType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsseqendFieldEvents_seqendEnumType bool

const (
	// RegisterEventsseqendFieldEventsseqendEnumNotgenerated Event not generated
	RegisterEventsseqendFieldEventsseqendEnumNotgenerated RegisterEventsseqendFieldEvents_seqendEnumType = false

	// RegisterEventsseqendFieldEventsseqendEnumGenerated Event generated
	RegisterEventsseqendFieldEventsseqendEnumGenerated RegisterEventsseqendFieldEvents_seqendEnumType = true

	RegisterEventsseqendFieldEventsseqendShift = 0
	RegisterEventsseqendFieldEventsseqendMask  = 0x1
)

// GetEventsseqend Emitted at end of every sequence n, when last value from RAM has been applied to wave counter
func (r *RegisterEventsseqendType) GetEventsseqend() RegisterEventsseqendFieldEvents_seqendEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsseqendFieldEventsseqendMask) != 0
}

// SetEventsseqend Emitted at end of every sequence n, when last value from RAM has been applied to wave counter
func (r *RegisterEventsseqendType) SetEventsseqend(value RegisterEventsseqendFieldEvents_seqendEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsseqendFieldEventsseqendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsseqendFieldEventsseqendMask)
	}
}

// RegisterEventspwmperiodendType Emitted at the end of each PWM period
type RegisterEventspwmperiodendType uint32

func (r *RegisterEventspwmperiodendType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventspwmperiodendType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventspwmperiodendType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventspwmperiodendType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventspwmperiodendType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventspwmperiodendFieldEvents_pwmperiodendEnumType bool

const (
	// RegisterEventspwmperiodendFieldEventspwmperiodendEnumNotgenerated Event not generated
	RegisterEventspwmperiodendFieldEventspwmperiodendEnumNotgenerated RegisterEventspwmperiodendFieldEvents_pwmperiodendEnumType = false

	// RegisterEventspwmperiodendFieldEventspwmperiodendEnumGenerated Event generated
	RegisterEventspwmperiodendFieldEventspwmperiodendEnumGenerated RegisterEventspwmperiodendFieldEvents_pwmperiodendEnumType = true

	RegisterEventspwmperiodendFieldEventspwmperiodendShift = 0
	RegisterEventspwmperiodendFieldEventspwmperiodendMask  = 0x1
)

// GetEventspwmperiodend Emitted at the end of each PWM period
func (r *RegisterEventspwmperiodendType) GetEventspwmperiodend() RegisterEventspwmperiodendFieldEvents_pwmperiodendEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventspwmperiodendFieldEventspwmperiodendMask) != 0
}

// SetEventspwmperiodend Emitted at the end of each PWM period
func (r *RegisterEventspwmperiodendType) SetEventspwmperiodend(value RegisterEventspwmperiodendFieldEvents_pwmperiodendEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventspwmperiodendFieldEventspwmperiodendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventspwmperiodendFieldEventspwmperiodendMask)
	}
}

// RegisterEventsloopsdoneType Concatenated sequences have been played the amount of times defined in LOOP.CNT
type RegisterEventsloopsdoneType uint32

func (r *RegisterEventsloopsdoneType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsloopsdoneType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsloopsdoneType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsloopsdoneType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsloopsdoneType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsloopsdoneFieldEvents_loopsdoneEnumType bool

const (
	// RegisterEventsloopsdoneFieldEventsloopsdoneEnumNotgenerated Event not generated
	RegisterEventsloopsdoneFieldEventsloopsdoneEnumNotgenerated RegisterEventsloopsdoneFieldEvents_loopsdoneEnumType = false

	// RegisterEventsloopsdoneFieldEventsloopsdoneEnumGenerated Event generated
	RegisterEventsloopsdoneFieldEventsloopsdoneEnumGenerated RegisterEventsloopsdoneFieldEvents_loopsdoneEnumType = true

	RegisterEventsloopsdoneFieldEventsloopsdoneShift = 0
	RegisterEventsloopsdoneFieldEventsloopsdoneMask  = 0x1
)

// GetEventsloopsdone Concatenated sequences have been played the amount of times defined in LOOP.CNT
func (r *RegisterEventsloopsdoneType) GetEventsloopsdone() RegisterEventsloopsdoneFieldEvents_loopsdoneEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsloopsdoneFieldEventsloopsdoneMask) != 0
}

// SetEventsloopsdone Concatenated sequences have been played the amount of times defined in LOOP.CNT
func (r *RegisterEventsloopsdoneType) SetEventsloopsdone(value RegisterEventsloopsdoneFieldEvents_loopsdoneEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsloopsdoneFieldEventsloopsdoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsloopsdoneFieldEventsloopsdoneMask)
	}
}

// RegisterShortsType Shortcuts between local events and tasks
type RegisterShortsType uint32

func (r *RegisterShortsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShortsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShortsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShortsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShortsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterShortsFieldSeqend0_stopEnumType bool

const (
	// RegisterShortsFieldSeqend0stopEnumDisabled Disable shortcut
	RegisterShortsFieldSeqend0stopEnumDisabled RegisterShortsFieldSeqend0_stopEnumType = false

	// RegisterShortsFieldSeqend0stopEnumEnabled Enable shortcut
	RegisterShortsFieldSeqend0stopEnumEnabled RegisterShortsFieldSeqend0_stopEnumType = true

	RegisterShortsFieldSeqend0stopShift = 0
	RegisterShortsFieldSeqend0stopMask  = 0x1
)

// GetSeqend0stop Shortcut between event SEQEND[0] and task STOP
func (r *RegisterShortsType) GetSeqend0stop() RegisterShortsFieldSeqend0_stopEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldSeqend0stopMask) != 0
}

// SetSeqend0stop Shortcut between event SEQEND[0] and task STOP
func (r *RegisterShortsType) SetSeqend0stop(value RegisterShortsFieldSeqend0_stopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldSeqend0stopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldSeqend0stopMask)
	}
}

type RegisterShortsFieldSeqend1_stopEnumType bool

const (
	// RegisterShortsFieldSeqend1stopEnumDisabled Disable shortcut
	RegisterShortsFieldSeqend1stopEnumDisabled RegisterShortsFieldSeqend1_stopEnumType = false

	// RegisterShortsFieldSeqend1stopEnumEnabled Enable shortcut
	RegisterShortsFieldSeqend1stopEnumEnabled RegisterShortsFieldSeqend1_stopEnumType = true

	RegisterShortsFieldSeqend1stopShift = 1
	RegisterShortsFieldSeqend1stopMask  = 0x2
)

// GetSeqend1stop Shortcut between event SEQEND[1] and task STOP
func (r *RegisterShortsType) GetSeqend1stop() RegisterShortsFieldSeqend1_stopEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldSeqend1stopMask) != 0
}

// SetSeqend1stop Shortcut between event SEQEND[1] and task STOP
func (r *RegisterShortsType) SetSeqend1stop(value RegisterShortsFieldSeqend1_stopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldSeqend1stopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldSeqend1stopMask)
	}
}

type RegisterShortsFieldLoopsdone_seqstart0EnumType bool

const (
	// RegisterShortsFieldLoopsdoneseqstart0EnumDisabled Disable shortcut
	RegisterShortsFieldLoopsdoneseqstart0EnumDisabled RegisterShortsFieldLoopsdone_seqstart0EnumType = false

	// RegisterShortsFieldLoopsdoneseqstart0EnumEnabled Enable shortcut
	RegisterShortsFieldLoopsdoneseqstart0EnumEnabled RegisterShortsFieldLoopsdone_seqstart0EnumType = true

	RegisterShortsFieldLoopsdoneseqstart0Shift = 2
	RegisterShortsFieldLoopsdoneseqstart0Mask  = 0x4
)

// GetLoopsdoneseqstart0 Shortcut between event LOOPSDONE and task SEQSTART[0]
func (r *RegisterShortsType) GetLoopsdoneseqstart0() RegisterShortsFieldLoopsdone_seqstart0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldLoopsdoneseqstart0Mask) != 0
}

// SetLoopsdoneseqstart0 Shortcut between event LOOPSDONE and task SEQSTART[0]
func (r *RegisterShortsType) SetLoopsdoneseqstart0(value RegisterShortsFieldLoopsdone_seqstart0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldLoopsdoneseqstart0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldLoopsdoneseqstart0Mask)
	}
}

type RegisterShortsFieldLoopsdone_seqstart1EnumType bool

const (
	// RegisterShortsFieldLoopsdoneseqstart1EnumDisabled Disable shortcut
	RegisterShortsFieldLoopsdoneseqstart1EnumDisabled RegisterShortsFieldLoopsdone_seqstart1EnumType = false

	// RegisterShortsFieldLoopsdoneseqstart1EnumEnabled Enable shortcut
	RegisterShortsFieldLoopsdoneseqstart1EnumEnabled RegisterShortsFieldLoopsdone_seqstart1EnumType = true

	RegisterShortsFieldLoopsdoneseqstart1Shift = 3
	RegisterShortsFieldLoopsdoneseqstart1Mask  = 0x8
)

// GetLoopsdoneseqstart1 Shortcut between event LOOPSDONE and task SEQSTART[1]
func (r *RegisterShortsType) GetLoopsdoneseqstart1() RegisterShortsFieldLoopsdone_seqstart1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldLoopsdoneseqstart1Mask) != 0
}

// SetLoopsdoneseqstart1 Shortcut between event LOOPSDONE and task SEQSTART[1]
func (r *RegisterShortsType) SetLoopsdoneseqstart1(value RegisterShortsFieldLoopsdone_seqstart1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldLoopsdoneseqstart1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldLoopsdoneseqstart1Mask)
	}
}

type RegisterShortsFieldLoopsdone_stopEnumType bool

const (
	// RegisterShortsFieldLoopsdonestopEnumDisabled Disable shortcut
	RegisterShortsFieldLoopsdonestopEnumDisabled RegisterShortsFieldLoopsdone_stopEnumType = false

	// RegisterShortsFieldLoopsdonestopEnumEnabled Enable shortcut
	RegisterShortsFieldLoopsdonestopEnumEnabled RegisterShortsFieldLoopsdone_stopEnumType = true

	RegisterShortsFieldLoopsdonestopShift = 4
	RegisterShortsFieldLoopsdonestopMask  = 0x10
)

// GetLoopsdonestop Shortcut between event LOOPSDONE and task STOP
func (r *RegisterShortsType) GetLoopsdonestop() RegisterShortsFieldLoopsdone_stopEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldLoopsdonestopMask) != 0
}

// SetLoopsdonestop Shortcut between event LOOPSDONE and task STOP
func (r *RegisterShortsType) SetLoopsdonestop(value RegisterShortsFieldLoopsdone_stopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldLoopsdonestopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldLoopsdonestopMask)
	}
}

// RegisterIntenType Enable or disable interrupt
type RegisterIntenType uint32

func (r *RegisterIntenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIntenFieldStoppedEnumType bool

const (
	// RegisterIntenFieldStoppedEnumDisabled Disable
	RegisterIntenFieldStoppedEnumDisabled RegisterIntenFieldStoppedEnumType = false

	// RegisterIntenFieldStoppedEnumEnabled Enable
	RegisterIntenFieldStoppedEnumEnabled RegisterIntenFieldStoppedEnumType = true

	RegisterIntenFieldStoppedShift = 1
	RegisterIntenFieldStoppedMask  = 0x2
)

// GetStopped Enable or disable interrupt for event STOPPED
func (r *RegisterIntenType) GetStopped() RegisterIntenFieldStoppedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldStoppedMask) != 0
}

// SetStopped Enable or disable interrupt for event STOPPED
func (r *RegisterIntenType) SetStopped(value RegisterIntenFieldStoppedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldStoppedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldStoppedMask)
	}
}

type RegisterIntenFieldSeqstarted0EnumType bool

const (
	// RegisterIntenFieldSeqstarted0EnumDisabled Disable
	RegisterIntenFieldSeqstarted0EnumDisabled RegisterIntenFieldSeqstarted0EnumType = false

	// RegisterIntenFieldSeqstarted0EnumEnabled Enable
	RegisterIntenFieldSeqstarted0EnumEnabled RegisterIntenFieldSeqstarted0EnumType = true

	RegisterIntenFieldSeqstarted0Shift = 2
	RegisterIntenFieldSeqstarted0Mask  = 0x4
)

// GetSeqstarted0 Enable or disable interrupt for event SEQSTARTED[0]
func (r *RegisterIntenType) GetSeqstarted0() RegisterIntenFieldSeqstarted0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldSeqstarted0Mask) != 0
}

// SetSeqstarted0 Enable or disable interrupt for event SEQSTARTED[0]
func (r *RegisterIntenType) SetSeqstarted0(value RegisterIntenFieldSeqstarted0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldSeqstarted0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldSeqstarted0Mask)
	}
}

type RegisterIntenFieldSeqstarted1EnumType bool

const (
	// RegisterIntenFieldSeqstarted1EnumDisabled Disable
	RegisterIntenFieldSeqstarted1EnumDisabled RegisterIntenFieldSeqstarted1EnumType = false

	// RegisterIntenFieldSeqstarted1EnumEnabled Enable
	RegisterIntenFieldSeqstarted1EnumEnabled RegisterIntenFieldSeqstarted1EnumType = true

	RegisterIntenFieldSeqstarted1Shift = 3
	RegisterIntenFieldSeqstarted1Mask  = 0x8
)

// GetSeqstarted1 Enable or disable interrupt for event SEQSTARTED[1]
func (r *RegisterIntenType) GetSeqstarted1() RegisterIntenFieldSeqstarted1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldSeqstarted1Mask) != 0
}

// SetSeqstarted1 Enable or disable interrupt for event SEQSTARTED[1]
func (r *RegisterIntenType) SetSeqstarted1(value RegisterIntenFieldSeqstarted1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldSeqstarted1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldSeqstarted1Mask)
	}
}

type RegisterIntenFieldSeqend0EnumType bool

const (
	// RegisterIntenFieldSeqend0EnumDisabled Disable
	RegisterIntenFieldSeqend0EnumDisabled RegisterIntenFieldSeqend0EnumType = false

	// RegisterIntenFieldSeqend0EnumEnabled Enable
	RegisterIntenFieldSeqend0EnumEnabled RegisterIntenFieldSeqend0EnumType = true

	RegisterIntenFieldSeqend0Shift = 4
	RegisterIntenFieldSeqend0Mask  = 0x10
)

// GetSeqend0 Enable or disable interrupt for event SEQEND[0]
func (r *RegisterIntenType) GetSeqend0() RegisterIntenFieldSeqend0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldSeqend0Mask) != 0
}

// SetSeqend0 Enable or disable interrupt for event SEQEND[0]
func (r *RegisterIntenType) SetSeqend0(value RegisterIntenFieldSeqend0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldSeqend0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldSeqend0Mask)
	}
}

type RegisterIntenFieldSeqend1EnumType bool

const (
	// RegisterIntenFieldSeqend1EnumDisabled Disable
	RegisterIntenFieldSeqend1EnumDisabled RegisterIntenFieldSeqend1EnumType = false

	// RegisterIntenFieldSeqend1EnumEnabled Enable
	RegisterIntenFieldSeqend1EnumEnabled RegisterIntenFieldSeqend1EnumType = true

	RegisterIntenFieldSeqend1Shift = 5
	RegisterIntenFieldSeqend1Mask  = 0x20
)

// GetSeqend1 Enable or disable interrupt for event SEQEND[1]
func (r *RegisterIntenType) GetSeqend1() RegisterIntenFieldSeqend1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldSeqend1Mask) != 0
}

// SetSeqend1 Enable or disable interrupt for event SEQEND[1]
func (r *RegisterIntenType) SetSeqend1(value RegisterIntenFieldSeqend1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldSeqend1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldSeqend1Mask)
	}
}

type RegisterIntenFieldPwmperiodendEnumType bool

const (
	// RegisterIntenFieldPwmperiodendEnumDisabled Disable
	RegisterIntenFieldPwmperiodendEnumDisabled RegisterIntenFieldPwmperiodendEnumType = false

	// RegisterIntenFieldPwmperiodendEnumEnabled Enable
	RegisterIntenFieldPwmperiodendEnumEnabled RegisterIntenFieldPwmperiodendEnumType = true

	RegisterIntenFieldPwmperiodendShift = 6
	RegisterIntenFieldPwmperiodendMask  = 0x40
)

// GetPwmperiodend Enable or disable interrupt for event PWMPERIODEND
func (r *RegisterIntenType) GetPwmperiodend() RegisterIntenFieldPwmperiodendEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldPwmperiodendMask) != 0
}

// SetPwmperiodend Enable or disable interrupt for event PWMPERIODEND
func (r *RegisterIntenType) SetPwmperiodend(value RegisterIntenFieldPwmperiodendEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldPwmperiodendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldPwmperiodendMask)
	}
}

type RegisterIntenFieldLoopsdoneEnumType bool

const (
	// RegisterIntenFieldLoopsdoneEnumDisabled Disable
	RegisterIntenFieldLoopsdoneEnumDisabled RegisterIntenFieldLoopsdoneEnumType = false

	// RegisterIntenFieldLoopsdoneEnumEnabled Enable
	RegisterIntenFieldLoopsdoneEnumEnabled RegisterIntenFieldLoopsdoneEnumType = true

	RegisterIntenFieldLoopsdoneShift = 7
	RegisterIntenFieldLoopsdoneMask  = 0x80
)

// GetLoopsdone Enable or disable interrupt for event LOOPSDONE
func (r *RegisterIntenType) GetLoopsdone() RegisterIntenFieldLoopsdoneEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldLoopsdoneMask) != 0
}

// SetLoopsdone Enable or disable interrupt for event LOOPSDONE
func (r *RegisterIntenType) SetLoopsdone(value RegisterIntenFieldLoopsdoneEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldLoopsdoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldLoopsdoneMask)
	}
}

// RegisterIntensetType Enable interrupt
type RegisterIntensetType uint32

func (r *RegisterIntensetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntensetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntensetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntensetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntensetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIntensetFieldStoppedEnumType bool

const (
	// RegisterIntensetFieldStoppedEnumDisabled Read: Disabled
	RegisterIntensetFieldStoppedEnumDisabled RegisterIntensetFieldStoppedEnumType = false

	// RegisterIntensetFieldStoppedEnumEnabled Read: Enabled
	RegisterIntensetFieldStoppedEnumEnabled RegisterIntensetFieldStoppedEnumType = true

	// RegisterIntensetFieldStoppedEnumSet Enable
	RegisterIntensetFieldStoppedEnumSet RegisterIntensetFieldStoppedEnumType = true

	RegisterIntensetFieldStoppedShift = 1
	RegisterIntensetFieldStoppedMask  = 0x2
)

// GetStopped Write '1' to enable interrupt for event STOPPED
func (r *RegisterIntensetType) GetStopped() RegisterIntensetFieldStoppedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldStoppedMask) != 0
}

// SetStopped Write '1' to enable interrupt for event STOPPED
func (r *RegisterIntensetType) SetStopped(value RegisterIntensetFieldStoppedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldStoppedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldStoppedMask)
	}
}

type RegisterIntensetFieldSeqstarted0EnumType bool

const (
	// RegisterIntensetFieldSeqstarted0EnumDisabled Read: Disabled
	RegisterIntensetFieldSeqstarted0EnumDisabled RegisterIntensetFieldSeqstarted0EnumType = false

	// RegisterIntensetFieldSeqstarted0EnumEnabled Read: Enabled
	RegisterIntensetFieldSeqstarted0EnumEnabled RegisterIntensetFieldSeqstarted0EnumType = true

	// RegisterIntensetFieldSeqstarted0EnumSet Enable
	RegisterIntensetFieldSeqstarted0EnumSet RegisterIntensetFieldSeqstarted0EnumType = true

	RegisterIntensetFieldSeqstarted0Shift = 2
	RegisterIntensetFieldSeqstarted0Mask  = 0x4
)

// GetSeqstarted0 Write '1' to enable interrupt for event SEQSTARTED[0]
func (r *RegisterIntensetType) GetSeqstarted0() RegisterIntensetFieldSeqstarted0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldSeqstarted0Mask) != 0
}

// SetSeqstarted0 Write '1' to enable interrupt for event SEQSTARTED[0]
func (r *RegisterIntensetType) SetSeqstarted0(value RegisterIntensetFieldSeqstarted0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldSeqstarted0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldSeqstarted0Mask)
	}
}

type RegisterIntensetFieldSeqstarted1EnumType bool

const (
	// RegisterIntensetFieldSeqstarted1EnumDisabled Read: Disabled
	RegisterIntensetFieldSeqstarted1EnumDisabled RegisterIntensetFieldSeqstarted1EnumType = false

	// RegisterIntensetFieldSeqstarted1EnumEnabled Read: Enabled
	RegisterIntensetFieldSeqstarted1EnumEnabled RegisterIntensetFieldSeqstarted1EnumType = true

	// RegisterIntensetFieldSeqstarted1EnumSet Enable
	RegisterIntensetFieldSeqstarted1EnumSet RegisterIntensetFieldSeqstarted1EnumType = true

	RegisterIntensetFieldSeqstarted1Shift = 3
	RegisterIntensetFieldSeqstarted1Mask  = 0x8
)

// GetSeqstarted1 Write '1' to enable interrupt for event SEQSTARTED[1]
func (r *RegisterIntensetType) GetSeqstarted1() RegisterIntensetFieldSeqstarted1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldSeqstarted1Mask) != 0
}

// SetSeqstarted1 Write '1' to enable interrupt for event SEQSTARTED[1]
func (r *RegisterIntensetType) SetSeqstarted1(value RegisterIntensetFieldSeqstarted1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldSeqstarted1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldSeqstarted1Mask)
	}
}

type RegisterIntensetFieldSeqend0EnumType bool

const (
	// RegisterIntensetFieldSeqend0EnumDisabled Read: Disabled
	RegisterIntensetFieldSeqend0EnumDisabled RegisterIntensetFieldSeqend0EnumType = false

	// RegisterIntensetFieldSeqend0EnumEnabled Read: Enabled
	RegisterIntensetFieldSeqend0EnumEnabled RegisterIntensetFieldSeqend0EnumType = true

	// RegisterIntensetFieldSeqend0EnumSet Enable
	RegisterIntensetFieldSeqend0EnumSet RegisterIntensetFieldSeqend0EnumType = true

	RegisterIntensetFieldSeqend0Shift = 4
	RegisterIntensetFieldSeqend0Mask  = 0x10
)

// GetSeqend0 Write '1' to enable interrupt for event SEQEND[0]
func (r *RegisterIntensetType) GetSeqend0() RegisterIntensetFieldSeqend0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldSeqend0Mask) != 0
}

// SetSeqend0 Write '1' to enable interrupt for event SEQEND[0]
func (r *RegisterIntensetType) SetSeqend0(value RegisterIntensetFieldSeqend0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldSeqend0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldSeqend0Mask)
	}
}

type RegisterIntensetFieldSeqend1EnumType bool

const (
	// RegisterIntensetFieldSeqend1EnumDisabled Read: Disabled
	RegisterIntensetFieldSeqend1EnumDisabled RegisterIntensetFieldSeqend1EnumType = false

	// RegisterIntensetFieldSeqend1EnumEnabled Read: Enabled
	RegisterIntensetFieldSeqend1EnumEnabled RegisterIntensetFieldSeqend1EnumType = true

	// RegisterIntensetFieldSeqend1EnumSet Enable
	RegisterIntensetFieldSeqend1EnumSet RegisterIntensetFieldSeqend1EnumType = true

	RegisterIntensetFieldSeqend1Shift = 5
	RegisterIntensetFieldSeqend1Mask  = 0x20
)

// GetSeqend1 Write '1' to enable interrupt for event SEQEND[1]
func (r *RegisterIntensetType) GetSeqend1() RegisterIntensetFieldSeqend1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldSeqend1Mask) != 0
}

// SetSeqend1 Write '1' to enable interrupt for event SEQEND[1]
func (r *RegisterIntensetType) SetSeqend1(value RegisterIntensetFieldSeqend1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldSeqend1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldSeqend1Mask)
	}
}

type RegisterIntensetFieldPwmperiodendEnumType bool

const (
	// RegisterIntensetFieldPwmperiodendEnumDisabled Read: Disabled
	RegisterIntensetFieldPwmperiodendEnumDisabled RegisterIntensetFieldPwmperiodendEnumType = false

	// RegisterIntensetFieldPwmperiodendEnumEnabled Read: Enabled
	RegisterIntensetFieldPwmperiodendEnumEnabled RegisterIntensetFieldPwmperiodendEnumType = true

	// RegisterIntensetFieldPwmperiodendEnumSet Enable
	RegisterIntensetFieldPwmperiodendEnumSet RegisterIntensetFieldPwmperiodendEnumType = true

	RegisterIntensetFieldPwmperiodendShift = 6
	RegisterIntensetFieldPwmperiodendMask  = 0x40
)

// GetPwmperiodend Write '1' to enable interrupt for event PWMPERIODEND
func (r *RegisterIntensetType) GetPwmperiodend() RegisterIntensetFieldPwmperiodendEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldPwmperiodendMask) != 0
}

// SetPwmperiodend Write '1' to enable interrupt for event PWMPERIODEND
func (r *RegisterIntensetType) SetPwmperiodend(value RegisterIntensetFieldPwmperiodendEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldPwmperiodendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldPwmperiodendMask)
	}
}

type RegisterIntensetFieldLoopsdoneEnumType bool

const (
	// RegisterIntensetFieldLoopsdoneEnumDisabled Read: Disabled
	RegisterIntensetFieldLoopsdoneEnumDisabled RegisterIntensetFieldLoopsdoneEnumType = false

	// RegisterIntensetFieldLoopsdoneEnumEnabled Read: Enabled
	RegisterIntensetFieldLoopsdoneEnumEnabled RegisterIntensetFieldLoopsdoneEnumType = true

	// RegisterIntensetFieldLoopsdoneEnumSet Enable
	RegisterIntensetFieldLoopsdoneEnumSet RegisterIntensetFieldLoopsdoneEnumType = true

	RegisterIntensetFieldLoopsdoneShift = 7
	RegisterIntensetFieldLoopsdoneMask  = 0x80
)

// GetLoopsdone Write '1' to enable interrupt for event LOOPSDONE
func (r *RegisterIntensetType) GetLoopsdone() RegisterIntensetFieldLoopsdoneEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldLoopsdoneMask) != 0
}

// SetLoopsdone Write '1' to enable interrupt for event LOOPSDONE
func (r *RegisterIntensetType) SetLoopsdone(value RegisterIntensetFieldLoopsdoneEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldLoopsdoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldLoopsdoneMask)
	}
}

// RegisterIntenclrType Disable interrupt
type RegisterIntenclrType uint32

func (r *RegisterIntenclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntenclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntenclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntenclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntenclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIntenclrFieldStoppedEnumType bool

const (
	// RegisterIntenclrFieldStoppedEnumDisabled Read: Disabled
	RegisterIntenclrFieldStoppedEnumDisabled RegisterIntenclrFieldStoppedEnumType = false

	// RegisterIntenclrFieldStoppedEnumEnabled Read: Enabled
	RegisterIntenclrFieldStoppedEnumEnabled RegisterIntenclrFieldStoppedEnumType = true

	// RegisterIntenclrFieldStoppedEnumClear Disable
	RegisterIntenclrFieldStoppedEnumClear RegisterIntenclrFieldStoppedEnumType = true

	RegisterIntenclrFieldStoppedShift = 1
	RegisterIntenclrFieldStoppedMask  = 0x2
)

// GetStopped Write '1' to disable interrupt for event STOPPED
func (r *RegisterIntenclrType) GetStopped() RegisterIntenclrFieldStoppedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldStoppedMask) != 0
}

// SetStopped Write '1' to disable interrupt for event STOPPED
func (r *RegisterIntenclrType) SetStopped(value RegisterIntenclrFieldStoppedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldStoppedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldStoppedMask)
	}
}

type RegisterIntenclrFieldSeqstarted0EnumType bool

const (
	// RegisterIntenclrFieldSeqstarted0EnumDisabled Read: Disabled
	RegisterIntenclrFieldSeqstarted0EnumDisabled RegisterIntenclrFieldSeqstarted0EnumType = false

	// RegisterIntenclrFieldSeqstarted0EnumEnabled Read: Enabled
	RegisterIntenclrFieldSeqstarted0EnumEnabled RegisterIntenclrFieldSeqstarted0EnumType = true

	// RegisterIntenclrFieldSeqstarted0EnumClear Disable
	RegisterIntenclrFieldSeqstarted0EnumClear RegisterIntenclrFieldSeqstarted0EnumType = true

	RegisterIntenclrFieldSeqstarted0Shift = 2
	RegisterIntenclrFieldSeqstarted0Mask  = 0x4
)

// GetSeqstarted0 Write '1' to disable interrupt for event SEQSTARTED[0]
func (r *RegisterIntenclrType) GetSeqstarted0() RegisterIntenclrFieldSeqstarted0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldSeqstarted0Mask) != 0
}

// SetSeqstarted0 Write '1' to disable interrupt for event SEQSTARTED[0]
func (r *RegisterIntenclrType) SetSeqstarted0(value RegisterIntenclrFieldSeqstarted0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldSeqstarted0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldSeqstarted0Mask)
	}
}

type RegisterIntenclrFieldSeqstarted1EnumType bool

const (
	// RegisterIntenclrFieldSeqstarted1EnumDisabled Read: Disabled
	RegisterIntenclrFieldSeqstarted1EnumDisabled RegisterIntenclrFieldSeqstarted1EnumType = false

	// RegisterIntenclrFieldSeqstarted1EnumEnabled Read: Enabled
	RegisterIntenclrFieldSeqstarted1EnumEnabled RegisterIntenclrFieldSeqstarted1EnumType = true

	// RegisterIntenclrFieldSeqstarted1EnumClear Disable
	RegisterIntenclrFieldSeqstarted1EnumClear RegisterIntenclrFieldSeqstarted1EnumType = true

	RegisterIntenclrFieldSeqstarted1Shift = 3
	RegisterIntenclrFieldSeqstarted1Mask  = 0x8
)

// GetSeqstarted1 Write '1' to disable interrupt for event SEQSTARTED[1]
func (r *RegisterIntenclrType) GetSeqstarted1() RegisterIntenclrFieldSeqstarted1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldSeqstarted1Mask) != 0
}

// SetSeqstarted1 Write '1' to disable interrupt for event SEQSTARTED[1]
func (r *RegisterIntenclrType) SetSeqstarted1(value RegisterIntenclrFieldSeqstarted1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldSeqstarted1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldSeqstarted1Mask)
	}
}

type RegisterIntenclrFieldSeqend0EnumType bool

const (
	// RegisterIntenclrFieldSeqend0EnumDisabled Read: Disabled
	RegisterIntenclrFieldSeqend0EnumDisabled RegisterIntenclrFieldSeqend0EnumType = false

	// RegisterIntenclrFieldSeqend0EnumEnabled Read: Enabled
	RegisterIntenclrFieldSeqend0EnumEnabled RegisterIntenclrFieldSeqend0EnumType = true

	// RegisterIntenclrFieldSeqend0EnumClear Disable
	RegisterIntenclrFieldSeqend0EnumClear RegisterIntenclrFieldSeqend0EnumType = true

	RegisterIntenclrFieldSeqend0Shift = 4
	RegisterIntenclrFieldSeqend0Mask  = 0x10
)

// GetSeqend0 Write '1' to disable interrupt for event SEQEND[0]
func (r *RegisterIntenclrType) GetSeqend0() RegisterIntenclrFieldSeqend0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldSeqend0Mask) != 0
}

// SetSeqend0 Write '1' to disable interrupt for event SEQEND[0]
func (r *RegisterIntenclrType) SetSeqend0(value RegisterIntenclrFieldSeqend0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldSeqend0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldSeqend0Mask)
	}
}

type RegisterIntenclrFieldSeqend1EnumType bool

const (
	// RegisterIntenclrFieldSeqend1EnumDisabled Read: Disabled
	RegisterIntenclrFieldSeqend1EnumDisabled RegisterIntenclrFieldSeqend1EnumType = false

	// RegisterIntenclrFieldSeqend1EnumEnabled Read: Enabled
	RegisterIntenclrFieldSeqend1EnumEnabled RegisterIntenclrFieldSeqend1EnumType = true

	// RegisterIntenclrFieldSeqend1EnumClear Disable
	RegisterIntenclrFieldSeqend1EnumClear RegisterIntenclrFieldSeqend1EnumType = true

	RegisterIntenclrFieldSeqend1Shift = 5
	RegisterIntenclrFieldSeqend1Mask  = 0x20
)

// GetSeqend1 Write '1' to disable interrupt for event SEQEND[1]
func (r *RegisterIntenclrType) GetSeqend1() RegisterIntenclrFieldSeqend1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldSeqend1Mask) != 0
}

// SetSeqend1 Write '1' to disable interrupt for event SEQEND[1]
func (r *RegisterIntenclrType) SetSeqend1(value RegisterIntenclrFieldSeqend1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldSeqend1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldSeqend1Mask)
	}
}

type RegisterIntenclrFieldPwmperiodendEnumType bool

const (
	// RegisterIntenclrFieldPwmperiodendEnumDisabled Read: Disabled
	RegisterIntenclrFieldPwmperiodendEnumDisabled RegisterIntenclrFieldPwmperiodendEnumType = false

	// RegisterIntenclrFieldPwmperiodendEnumEnabled Read: Enabled
	RegisterIntenclrFieldPwmperiodendEnumEnabled RegisterIntenclrFieldPwmperiodendEnumType = true

	// RegisterIntenclrFieldPwmperiodendEnumClear Disable
	RegisterIntenclrFieldPwmperiodendEnumClear RegisterIntenclrFieldPwmperiodendEnumType = true

	RegisterIntenclrFieldPwmperiodendShift = 6
	RegisterIntenclrFieldPwmperiodendMask  = 0x40
)

// GetPwmperiodend Write '1' to disable interrupt for event PWMPERIODEND
func (r *RegisterIntenclrType) GetPwmperiodend() RegisterIntenclrFieldPwmperiodendEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldPwmperiodendMask) != 0
}

// SetPwmperiodend Write '1' to disable interrupt for event PWMPERIODEND
func (r *RegisterIntenclrType) SetPwmperiodend(value RegisterIntenclrFieldPwmperiodendEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldPwmperiodendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldPwmperiodendMask)
	}
}

type RegisterIntenclrFieldLoopsdoneEnumType bool

const (
	// RegisterIntenclrFieldLoopsdoneEnumDisabled Read: Disabled
	RegisterIntenclrFieldLoopsdoneEnumDisabled RegisterIntenclrFieldLoopsdoneEnumType = false

	// RegisterIntenclrFieldLoopsdoneEnumEnabled Read: Enabled
	RegisterIntenclrFieldLoopsdoneEnumEnabled RegisterIntenclrFieldLoopsdoneEnumType = true

	// RegisterIntenclrFieldLoopsdoneEnumClear Disable
	RegisterIntenclrFieldLoopsdoneEnumClear RegisterIntenclrFieldLoopsdoneEnumType = true

	RegisterIntenclrFieldLoopsdoneShift = 7
	RegisterIntenclrFieldLoopsdoneMask  = 0x80
)

// GetLoopsdone Write '1' to disable interrupt for event LOOPSDONE
func (r *RegisterIntenclrType) GetLoopsdone() RegisterIntenclrFieldLoopsdoneEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldLoopsdoneMask) != 0
}

// SetLoopsdone Write '1' to disable interrupt for event LOOPSDONE
func (r *RegisterIntenclrType) SetLoopsdone(value RegisterIntenclrFieldLoopsdoneEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldLoopsdoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldLoopsdoneMask)
	}
}

// RegisterEnableType PWM module enable register
type RegisterEnableType uint32

func (r *RegisterEnableType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEnableType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEnableType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEnableType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEnableType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEnableFieldEnableEnumType bool

const (
	// RegisterEnableFieldEnableEnumDisabled Disabled
	RegisterEnableFieldEnableEnumDisabled RegisterEnableFieldEnableEnumType = false

	// RegisterEnableFieldEnableEnumEnabled Enable
	RegisterEnableFieldEnableEnumEnabled RegisterEnableFieldEnableEnumType = true

	RegisterEnableFieldEnableShift = 0
	RegisterEnableFieldEnableMask  = 0x1
)

// GetEnable Enable or disable PWM module
func (r *RegisterEnableType) GetEnable() RegisterEnableFieldEnableEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnableFieldEnableMask) != 0
}

// SetEnable Enable or disable PWM module
func (r *RegisterEnableType) SetEnable(value RegisterEnableFieldEnableEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEnableFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEnableFieldEnableMask)
	}
}

// RegisterModeType Selects operating mode of the wave counter
type RegisterModeType uint32

func (r *RegisterModeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterModeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterModeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterModeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterModeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterModeFieldUpdownEnumType bool

const (
	// RegisterModeFieldUpdownEnumUp Up counter, edge-aligned PWM duty cycle
	RegisterModeFieldUpdownEnumUp RegisterModeFieldUpdownEnumType = false

	// RegisterModeFieldUpdownEnumUpanddown Up and down counter, center-aligned PWM duty cycle
	RegisterModeFieldUpdownEnumUpanddown RegisterModeFieldUpdownEnumType = true

	RegisterModeFieldUpdownShift = 0
	RegisterModeFieldUpdownMask  = 0x1
)

// GetUpdown Selects up mode or up-and-down mode for the counter
func (r *RegisterModeType) GetUpdown() RegisterModeFieldUpdownEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterModeFieldUpdownMask) != 0
}

// SetUpdown Selects up mode or up-and-down mode for the counter
func (r *RegisterModeType) SetUpdown(value RegisterModeFieldUpdownEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterModeFieldUpdownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterModeFieldUpdownMask)
	}
}

// RegisterCountertopType Value up to which the pulse generator counter counts
type RegisterCountertopType uint32

func (r *RegisterCountertopType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCountertopType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCountertopType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCountertopType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCountertopType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCountertopFieldCountertopShift = 0
	RegisterCountertopFieldCountertopMask  = 0x7fff
)

// GetCountertop Value up to which the pulse generator counter counts. This register is ignored when DECODER.MODE=WaveForm and only values from RAM are used.
func (r *RegisterCountertopType) GetCountertop() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCountertopFieldCountertopMask) >> RegisterCountertopFieldCountertopShift)
}

// SetCountertop Value up to which the pulse generator counter counts. This register is ignored when DECODER.MODE=WaveForm and only values from RAM are used.
func (r *RegisterCountertopType) SetCountertop(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCountertopFieldCountertopMask)|(uint32(value)<<RegisterCountertopFieldCountertopShift))
}

// RegisterPrescalerType Configuration for PWM_CLK
type RegisterPrescalerType uint32

func (r *RegisterPrescalerType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPrescalerType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPrescalerType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPrescalerType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPrescalerType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPrescalerFieldPrescalerEnumType uint8

const (
	// RegisterPrescalerFieldPrescalerEnumDiv_1 Divide by 1 (16 MHz)
	RegisterPrescalerFieldPrescalerEnumDiv_1 RegisterPrescalerFieldPrescalerEnumType = 0x0

	// RegisterPrescalerFieldPrescalerEnumDiv_2 Divide by 2 (8 MHz)
	RegisterPrescalerFieldPrescalerEnumDiv_2 RegisterPrescalerFieldPrescalerEnumType = 0x1

	// RegisterPrescalerFieldPrescalerEnumDiv_4 Divide by 4 (4 MHz)
	RegisterPrescalerFieldPrescalerEnumDiv_4 RegisterPrescalerFieldPrescalerEnumType = 0x2

	// RegisterPrescalerFieldPrescalerEnumDiv_8 Divide by 8 (2 MHz)
	RegisterPrescalerFieldPrescalerEnumDiv_8 RegisterPrescalerFieldPrescalerEnumType = 0x3

	// RegisterPrescalerFieldPrescalerEnumDiv_16 Divide by 16 (1 MHz)
	RegisterPrescalerFieldPrescalerEnumDiv_16 RegisterPrescalerFieldPrescalerEnumType = 0x4

	// RegisterPrescalerFieldPrescalerEnumDiv_32 Divide by 32 (500 kHz)
	RegisterPrescalerFieldPrescalerEnumDiv_32 RegisterPrescalerFieldPrescalerEnumType = 0x5

	// RegisterPrescalerFieldPrescalerEnumDiv_64 Divide by 64 (250 kHz)
	RegisterPrescalerFieldPrescalerEnumDiv_64 RegisterPrescalerFieldPrescalerEnumType = 0x6

	// RegisterPrescalerFieldPrescalerEnumDiv_128 Divide by 128 (125 kHz)
	RegisterPrescalerFieldPrescalerEnumDiv_128 RegisterPrescalerFieldPrescalerEnumType = 0x7

	RegisterPrescalerFieldPrescalerShift = 0
	RegisterPrescalerFieldPrescalerMask  = 0x7
)

// GetPrescaler Prescaler of PWM_CLK
func (r *RegisterPrescalerType) GetPrescaler() RegisterPrescalerFieldPrescalerEnumType {
	return RegisterPrescalerFieldPrescalerEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPrescalerFieldPrescalerMask) >> RegisterPrescalerFieldPrescalerShift)
}

// SetPrescaler Prescaler of PWM_CLK
func (r *RegisterPrescalerType) SetPrescaler(value RegisterPrescalerFieldPrescalerEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPrescalerFieldPrescalerMask)|(uint32(value)<<RegisterPrescalerFieldPrescalerShift))
}

// RegisterDecoderType Configuration of the decoder
type RegisterDecoderType uint32

func (r *RegisterDecoderType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDecoderType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDecoderType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDecoderType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDecoderType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterDecoderFieldLoadEnumType uint8

const (
	// RegisterDecoderFieldLoadEnumCommon 1st half word (16-bit) used in all PWM channels 0..3
	RegisterDecoderFieldLoadEnumCommon RegisterDecoderFieldLoadEnumType = 0x0

	// RegisterDecoderFieldLoadEnumGrouped 1st half word (16-bit) used in channel 0..1; 2nd word in channel 2..3
	RegisterDecoderFieldLoadEnumGrouped RegisterDecoderFieldLoadEnumType = 0x1

	// RegisterDecoderFieldLoadEnumIndividual 1st half word (16-bit) in ch.0; 2nd in ch.1; ...; 4th in ch.3
	RegisterDecoderFieldLoadEnumIndividual RegisterDecoderFieldLoadEnumType = 0x2

	// RegisterDecoderFieldLoadEnumWaveform 1st half word (16-bit) in ch.0; 2nd in ch.1; ...; 4th in COUNTERTOP
	RegisterDecoderFieldLoadEnumWaveform RegisterDecoderFieldLoadEnumType = 0x3

	RegisterDecoderFieldLoadShift = 0
	RegisterDecoderFieldLoadMask  = 0x3
)

// GetLoad How a sequence is read from RAM and spread to the compare register
func (r *RegisterDecoderType) GetLoad() RegisterDecoderFieldLoadEnumType {
	return RegisterDecoderFieldLoadEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterDecoderFieldLoadMask) >> RegisterDecoderFieldLoadShift)
}

// SetLoad How a sequence is read from RAM and spread to the compare register
func (r *RegisterDecoderType) SetLoad(value RegisterDecoderFieldLoadEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDecoderFieldLoadMask)|(uint32(value)<<RegisterDecoderFieldLoadShift))
}

type RegisterDecoderFieldModeEnumType bool

const (
	// RegisterDecoderFieldModeEnumRefreshcount SEQ[n].REFRESH is used to determine loading internal compare registers
	RegisterDecoderFieldModeEnumRefreshcount RegisterDecoderFieldModeEnumType = false

	// RegisterDecoderFieldModeEnumNextstep NEXTSTEP task causes a new value to be loaded to internal compare registers
	RegisterDecoderFieldModeEnumNextstep RegisterDecoderFieldModeEnumType = true

	RegisterDecoderFieldModeShift = 8
	RegisterDecoderFieldModeMask  = 0x100
)

// GetMode Selects source for advancing the active sequence
func (r *RegisterDecoderType) GetMode() RegisterDecoderFieldModeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDecoderFieldModeMask) != 0
}

// SetMode Selects source for advancing the active sequence
func (r *RegisterDecoderType) SetMode(value RegisterDecoderFieldModeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDecoderFieldModeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDecoderFieldModeMask)
	}
}

// RegisterLoopType Number of playbacks of a loop
type RegisterLoopType uint32

func (r *RegisterLoopType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLoopType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLoopType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLoopType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLoopType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterLoopFieldCntEnumType uint16

const (
	// RegisterLoopFieldCntEnumDisabled Looping disabled (stop at the end of the sequence)
	RegisterLoopFieldCntEnumDisabled RegisterLoopFieldCntEnumType = 0x0

	RegisterLoopFieldCntShift = 0
	RegisterLoopFieldCntMask  = 0xffff
)

// GetCnt Number of playbacks of pattern cycles
func (r *RegisterLoopType) GetCnt() RegisterLoopFieldCntEnumType {
	return RegisterLoopFieldCntEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterLoopFieldCntMask) >> RegisterLoopFieldCntShift)
}

// SetCnt Number of playbacks of pattern cycles
func (r *RegisterLoopType) SetCnt(value RegisterLoopFieldCntEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLoopFieldCntMask)|(uint32(value)<<RegisterLoopFieldCntShift))
}

// RegisterPtrType Description cluster: Beginning address in RAM of this sequence
type RegisterPtrType uint32

func (r *RegisterPtrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPtrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPtrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPtrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPtrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPtrFieldPtrShift = 0
	RegisterPtrFieldPtrMask  = 0xffffffff
)

// GetPtr Beginning address in RAM of this sequence
func (r *RegisterPtrType) GetPtr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPtrFieldPtrMask) >> RegisterPtrFieldPtrShift)
}

// SetPtr Beginning address in RAM of this sequence
func (r *RegisterPtrType) SetPtr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPtrFieldPtrMask)|(uint32(value)<<RegisterPtrFieldPtrShift))
}

// RegisterCntType Description cluster: Number of values (duty cycles) in this sequence
type RegisterCntType uint32

func (r *RegisterCntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCntFieldCntEnumType uint16

const (
	// RegisterCntFieldCntEnumDisabled Sequence is disabled, and shall not be started as it is empty
	RegisterCntFieldCntEnumDisabled RegisterCntFieldCntEnumType = 0x0

	RegisterCntFieldCntShift = 0
	RegisterCntFieldCntMask  = 0x7fff
)

// GetCnt Number of values (duty cycles) in this sequence
func (r *RegisterCntType) GetCnt() RegisterCntFieldCntEnumType {
	return RegisterCntFieldCntEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCntFieldCntMask) >> RegisterCntFieldCntShift)
}

// SetCnt Number of values (duty cycles) in this sequence
func (r *RegisterCntType) SetCnt(value RegisterCntFieldCntEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCntFieldCntMask)|(uint32(value)<<RegisterCntFieldCntShift))
}

// RegisterRefreshType Description cluster: Number of additional PWM periods between samples loaded into compare register
type RegisterRefreshType uint32

func (r *RegisterRefreshType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRefreshType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRefreshType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRefreshType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRefreshType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRefreshFieldCntEnumType uint32

const (
	// RegisterRefreshFieldCntEnumContinuous Update every PWM period
	RegisterRefreshFieldCntEnumContinuous RegisterRefreshFieldCntEnumType = 0x0

	RegisterRefreshFieldCntShift = 0
	RegisterRefreshFieldCntMask  = 0xffffff
)

// GetCnt Number of additional PWM periods between samples loaded into compare register (load every REFRESH.CNT+1 PWM periods)
func (r *RegisterRefreshType) GetCnt() RegisterRefreshFieldCntEnumType {
	return RegisterRefreshFieldCntEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRefreshFieldCntMask) >> RegisterRefreshFieldCntShift)
}

// SetCnt Number of additional PWM periods between samples loaded into compare register (load every REFRESH.CNT+1 PWM periods)
func (r *RegisterRefreshType) SetCnt(value RegisterRefreshFieldCntEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRefreshFieldCntMask)|(uint32(value)<<RegisterRefreshFieldCntShift))
}

// RegisterEnddelayType Description cluster: Time added after the sequence
type RegisterEnddelayType uint32

func (r *RegisterEnddelayType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEnddelayType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEnddelayType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEnddelayType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEnddelayType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEnddelayFieldCntShift = 0
	RegisterEnddelayFieldCntMask  = 0xffffff
)

// GetCnt Time added after the sequence in PWM periods
func (r *RegisterEnddelayType) GetCnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterEnddelayFieldCntMask) >> RegisterEnddelayFieldCntShift)
}

// SetCnt Time added after the sequence in PWM periods
func (r *RegisterEnddelayType) SetCnt(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEnddelayFieldCntMask)|(uint32(value)<<RegisterEnddelayFieldCntShift))
}

// RegisterOutType Description collection: Output pin select for PWM channel n
type RegisterOutType uint32

func (r *RegisterOutType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutFieldPinShift = 0
	RegisterOutFieldPinMask  = 0x1f
)

// GetPin Pin number
func (r *RegisterOutType) GetPin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldPinMask) >> RegisterOutFieldPinShift)
}

// SetPin Pin number
func (r *RegisterOutType) SetPin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldPinMask)|(uint32(value)<<RegisterOutFieldPinShift))
}

const (
	RegisterOutFieldPortShift = 5
	RegisterOutFieldPortMask  = 0x20
)

// GetPort Port number
func (r *RegisterOutType) GetPort() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldPortMask) != 0
}

// SetPort Port number
func (r *RegisterOutType) SetPort(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutFieldPortMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldPortMask)
	}
}

type RegisterOutFieldConnectEnumType bool

const (
	// RegisterOutFieldConnectEnumDisconnected Disconnect
	RegisterOutFieldConnectEnumDisconnected RegisterOutFieldConnectEnumType = true

	// RegisterOutFieldConnectEnumConnected Connect
	RegisterOutFieldConnectEnumConnected RegisterOutFieldConnectEnumType = false

	RegisterOutFieldConnectShift = 31
	RegisterOutFieldConnectMask  = 0x80000000
)

// GetConnect Connection
func (r *RegisterOutType) GetConnect() RegisterOutFieldConnectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldConnectMask) != 0
}

// SetConnect Connection
func (r *RegisterOutType) SetConnect(value RegisterOutFieldConnectEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutFieldConnectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldConnectMask)
	}
}
