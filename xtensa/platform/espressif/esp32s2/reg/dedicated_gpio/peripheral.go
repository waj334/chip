//go:build xtensa && lx7 && esp32s2

package dedicated_gpio

import (
	"unsafe"
	"volatile"
)

var (
	DedicatedGpio = (*_dedicatedGpio)(unsafe.Pointer(uintptr(0x3f4cf000)))
)

type _dedicatedGpio struct {
	Outdrt   RegisterOutdrtType
	Outmsk   RegisterOutmskType
	Outidv   RegisterOutidvType
	Outscan  RegisterOutscanType
	Outcpu   RegisterOutcpuType
	Indly    RegisterIndlyType
	Inscan   RegisterInscanType
	Intrrcgn RegisterIntrrcgnType
	Intrraw  RegisterIntrrawType
	Intrrls  RegisterIntrrlsType
	Intrst   RegisterIntrstType
	Intrclr  RegisterIntrclrType
}

// RegisterOutdrtType Dedicated GPIO directive output register
type RegisterOutdrtType uint32

func (r *RegisterOutdrtType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutdrtType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutdrtType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutdrtType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutdrtType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutdrtFieldVlaueShift = 0
	RegisterOutdrtFieldVlaueMask  = 0xff
)

// SetVlaue This register is used to configure directive output value of 8-channel dedicated GPIO.
func (r *RegisterOutdrtType) SetVlaue(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutdrtFieldVlaueMask)|(uint32(value)<<RegisterOutdrtFieldVlaueShift))
}

// RegisterOutmskType Dedicated GPIO mask output register
type RegisterOutmskType uint32

func (r *RegisterOutmskType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutmskType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutmskType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutmskType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutmskType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutmskFieldOutvalueShift = 0
	RegisterOutmskFieldOutvalueMask  = 0xff
)

// SetOutvalue This register is used to configure updated output value of 8-channel dedicated GPIO.
func (r *RegisterOutmskType) SetOutvalue(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutmskFieldOutvalueMask)|(uint32(value)<<RegisterOutmskFieldOutvalueShift))
}

const (
	RegisterOutmskFieldOutmskShift = 8
	RegisterOutmskFieldOutmskMask  = 0xff00
)

// SetOutmsk This register is used to configure channels which would be updated. 1: corresponding channel's output would be updated.
func (r *RegisterOutmskType) SetOutmsk(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutmskFieldOutmskMask)|(uint32(value)<<RegisterOutmskFieldOutmskShift))
}

// RegisterOutidvType Dedicated GPIO individual output register
type RegisterOutidvType uint32

func (r *RegisterOutidvType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutidvType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutidvType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutidvType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutidvType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutidvFieldCh0Shift = 0
	RegisterOutidvFieldCh0Mask  = 0x3
)

// SetCh0 Configure channel 0 output value. 0: hold output value. 1: set output value. 2: clear output value. 3: inverse output value.
func (r *RegisterOutidvType) SetCh0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutidvFieldCh0Mask)|(uint32(value)<<RegisterOutidvFieldCh0Shift))
}

const (
	RegisterOutidvFieldCh1Shift = 2
	RegisterOutidvFieldCh1Mask  = 0xc
)

// SetCh1 Configure channel 1 output value. 0: hold output value. 1: set output value. 2: clear output value. 3: inverse output value.
func (r *RegisterOutidvType) SetCh1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutidvFieldCh1Mask)|(uint32(value)<<RegisterOutidvFieldCh1Shift))
}

const (
	RegisterOutidvFieldCh2Shift = 4
	RegisterOutidvFieldCh2Mask  = 0x30
)

// SetCh2 Configure channel 2 output value. 0: hold output value. 1: set output value. 2: clear output value. 3: inverse output value.
func (r *RegisterOutidvType) SetCh2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutidvFieldCh2Mask)|(uint32(value)<<RegisterOutidvFieldCh2Shift))
}

const (
	RegisterOutidvFieldCh3Shift = 6
	RegisterOutidvFieldCh3Mask  = 0xc0
)

// SetCh3 Configure channel 3 output value. 0: hold output value. 1: set output value. 2: clear output value. 3: inverse output value.
func (r *RegisterOutidvType) SetCh3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutidvFieldCh3Mask)|(uint32(value)<<RegisterOutidvFieldCh3Shift))
}

const (
	RegisterOutidvFieldCh4Shift = 8
	RegisterOutidvFieldCh4Mask  = 0x300
)

// SetCh4 Configure channel 4 output value. 0: hold output value. 1: set output value. 2: clear output value. 3: inverse output value.
func (r *RegisterOutidvType) SetCh4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutidvFieldCh4Mask)|(uint32(value)<<RegisterOutidvFieldCh4Shift))
}

const (
	RegisterOutidvFieldCh5Shift = 10
	RegisterOutidvFieldCh5Mask  = 0xc00
)

// SetCh5 Configure channel 5 output value. 0: hold output value. 1: set output value. 2: clear output value. 3: inverse output value.
func (r *RegisterOutidvType) SetCh5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutidvFieldCh5Mask)|(uint32(value)<<RegisterOutidvFieldCh5Shift))
}

const (
	RegisterOutidvFieldCh6Shift = 12
	RegisterOutidvFieldCh6Mask  = 0x3000
)

// SetCh6 Configure channel 6 output value. 0: hold output value. 1: set output value. 2: clear output value. 3: inverse output value.
func (r *RegisterOutidvType) SetCh6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutidvFieldCh6Mask)|(uint32(value)<<RegisterOutidvFieldCh6Shift))
}

const (
	RegisterOutidvFieldCh7Shift = 14
	RegisterOutidvFieldCh7Mask  = 0xc000
)

// SetCh7 Configure channel 7 output value. 0: hold output value. 1: set output value. 2: clear output value. 3: inverse output value.
func (r *RegisterOutidvType) SetCh7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutidvFieldCh7Mask)|(uint32(value)<<RegisterOutidvFieldCh7Shift))
}

// RegisterOutscanType Dedicated GPIO output status register
type RegisterOutscanType uint32

func (r *RegisterOutscanType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutscanType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutscanType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutscanType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutscanType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutscanFieldOutstatusShift = 0
	RegisterOutscanFieldOutstatusMask  = 0xff
)

// GetOutstatus GPIO out value configured by DEDIC_GPIO_OUT_DRT_REG, DEDIC_GPIO_OUT_MSK_REG, DEDIC_GPIO_OUT_IDV_REG.
func (r *RegisterOutscanType) GetOutstatus() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutscanFieldOutstatusMask) >> RegisterOutscanFieldOutstatusShift)
}

// RegisterOutcpuType Dedicated GPIO output mode selection register
type RegisterOutcpuType uint32

func (r *RegisterOutcpuType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutcpuType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutcpuType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutcpuType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutcpuType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutcpuFieldSel0Shift = 0
	RegisterOutcpuFieldSel0Mask  = 0x1
)

// GetSel0 Select GPIO out value configured by registers or CPU instructions for channel 0. 0: Configured by registers. 1: configured by CPU instructions.
func (r *RegisterOutcpuType) GetSel0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutcpuFieldSel0Mask) != 0
}

// SetSel0 Select GPIO out value configured by registers or CPU instructions for channel 0. 0: Configured by registers. 1: configured by CPU instructions.
func (r *RegisterOutcpuType) SetSel0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutcpuFieldSel0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutcpuFieldSel0Mask)
	}
}

const (
	RegisterOutcpuFieldSel1Shift = 1
	RegisterOutcpuFieldSel1Mask  = 0x2
)

// GetSel1 Select GPIO out value configured by registers or CPU instructions for channel 1. 0: Configured by registers. 1: configured by CPU instructions.
func (r *RegisterOutcpuType) GetSel1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutcpuFieldSel1Mask) != 0
}

// SetSel1 Select GPIO out value configured by registers or CPU instructions for channel 1. 0: Configured by registers. 1: configured by CPU instructions.
func (r *RegisterOutcpuType) SetSel1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutcpuFieldSel1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutcpuFieldSel1Mask)
	}
}

const (
	RegisterOutcpuFieldSel2Shift = 2
	RegisterOutcpuFieldSel2Mask  = 0x4
)

// GetSel2 Select GPIO out value configured by registers or CPU instructions for channel 2. 0: Configured by registers. 1: configured by CPU instructions.
func (r *RegisterOutcpuType) GetSel2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutcpuFieldSel2Mask) != 0
}

// SetSel2 Select GPIO out value configured by registers or CPU instructions for channel 2. 0: Configured by registers. 1: configured by CPU instructions.
func (r *RegisterOutcpuType) SetSel2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutcpuFieldSel2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutcpuFieldSel2Mask)
	}
}

const (
	RegisterOutcpuFieldSel3Shift = 3
	RegisterOutcpuFieldSel3Mask  = 0x8
)

// GetSel3 Select GPIO out value configured by registers or CPU instructions for channel 3. 0: Configured by registers. 1: configured by CPU instructions.
func (r *RegisterOutcpuType) GetSel3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutcpuFieldSel3Mask) != 0
}

// SetSel3 Select GPIO out value configured by registers or CPU instructions for channel 3. 0: Configured by registers. 1: configured by CPU instructions.
func (r *RegisterOutcpuType) SetSel3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutcpuFieldSel3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutcpuFieldSel3Mask)
	}
}

const (
	RegisterOutcpuFieldSel4Shift = 4
	RegisterOutcpuFieldSel4Mask  = 0x10
)

// GetSel4 Select GPIO out value configured by registers or CPU instructions for channel 4. 0: Configured by registers. 1: configured by CPU instructions.
func (r *RegisterOutcpuType) GetSel4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutcpuFieldSel4Mask) != 0
}

// SetSel4 Select GPIO out value configured by registers or CPU instructions for channel 4. 0: Configured by registers. 1: configured by CPU instructions.
func (r *RegisterOutcpuType) SetSel4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutcpuFieldSel4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutcpuFieldSel4Mask)
	}
}

const (
	RegisterOutcpuFieldSel5Shift = 5
	RegisterOutcpuFieldSel5Mask  = 0x20
)

// GetSel5 Select GPIO out value configured by registers or CPU instructions for channel 5. 0: Configured by registers. 1: configured by CPU instructions.
func (r *RegisterOutcpuType) GetSel5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutcpuFieldSel5Mask) != 0
}

// SetSel5 Select GPIO out value configured by registers or CPU instructions for channel 5. 0: Configured by registers. 1: configured by CPU instructions.
func (r *RegisterOutcpuType) SetSel5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutcpuFieldSel5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutcpuFieldSel5Mask)
	}
}

const (
	RegisterOutcpuFieldSel6Shift = 6
	RegisterOutcpuFieldSel6Mask  = 0x40
)

// GetSel6 Select GPIO out value configured by registers or CPU instructions for channel 6. 0: Configured by registers. 1: configured by CPU instructions.
func (r *RegisterOutcpuType) GetSel6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutcpuFieldSel6Mask) != 0
}

// SetSel6 Select GPIO out value configured by registers or CPU instructions for channel 6. 0: Configured by registers. 1: configured by CPU instructions.
func (r *RegisterOutcpuType) SetSel6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutcpuFieldSel6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutcpuFieldSel6Mask)
	}
}

const (
	RegisterOutcpuFieldSel7Shift = 7
	RegisterOutcpuFieldSel7Mask  = 0x80
)

// GetSel7 Select GPIO out value configured by registers or CPU instructions for channel 7. 0: Configured by registers. 1: configured by CPU instructions.
func (r *RegisterOutcpuType) GetSel7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutcpuFieldSel7Mask) != 0
}

// SetSel7 Select GPIO out value configured by registers or CPU instructions for channel 7. 0: Configured by registers. 1: configured by CPU instructions.
func (r *RegisterOutcpuType) SetSel7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutcpuFieldSel7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutcpuFieldSel7Mask)
	}
}

// RegisterIndlyType Dedicated GPIO input delay configuration register
type RegisterIndlyType uint32

func (r *RegisterIndlyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIndlyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIndlyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIndlyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIndlyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIndlyFieldCh0Shift = 0
	RegisterIndlyFieldCh0Mask  = 0x3
)

// GetCh0 Configure GPIO0 input delay. 0: no delay. 1: one clock delay. 2: two clock delay. 3: three clock delay.
func (r *RegisterIndlyType) GetCh0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIndlyFieldCh0Mask) >> RegisterIndlyFieldCh0Shift)
}

// SetCh0 Configure GPIO0 input delay. 0: no delay. 1: one clock delay. 2: two clock delay. 3: three clock delay.
func (r *RegisterIndlyType) SetCh0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIndlyFieldCh0Mask)|(uint32(value)<<RegisterIndlyFieldCh0Shift))
}

const (
	RegisterIndlyFieldCh1Shift = 2
	RegisterIndlyFieldCh1Mask  = 0xc
)

// GetCh1 Configure GPIO1 input delay. 0: no delay. 1: one clock delay. 2: two clock delay. 3: three clock delay.
func (r *RegisterIndlyType) GetCh1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIndlyFieldCh1Mask) >> RegisterIndlyFieldCh1Shift)
}

// SetCh1 Configure GPIO1 input delay. 0: no delay. 1: one clock delay. 2: two clock delay. 3: three clock delay.
func (r *RegisterIndlyType) SetCh1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIndlyFieldCh1Mask)|(uint32(value)<<RegisterIndlyFieldCh1Shift))
}

const (
	RegisterIndlyFieldCh2Shift = 4
	RegisterIndlyFieldCh2Mask  = 0x30
)

// GetCh2 Configure GPIO2 input delay. 0: no delay. 1: one clock delay. 2: two clock delay. 3: three clock delay.
func (r *RegisterIndlyType) GetCh2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIndlyFieldCh2Mask) >> RegisterIndlyFieldCh2Shift)
}

// SetCh2 Configure GPIO2 input delay. 0: no delay. 1: one clock delay. 2: two clock delay. 3: three clock delay.
func (r *RegisterIndlyType) SetCh2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIndlyFieldCh2Mask)|(uint32(value)<<RegisterIndlyFieldCh2Shift))
}

const (
	RegisterIndlyFieldCh3Shift = 6
	RegisterIndlyFieldCh3Mask  = 0xc0
)

// GetCh3 Configure GPIO3 input delay. 0: no delay. 1: one clock delay. 2: two clock delay. 3: three clock delay.
func (r *RegisterIndlyType) GetCh3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIndlyFieldCh3Mask) >> RegisterIndlyFieldCh3Shift)
}

// SetCh3 Configure GPIO3 input delay. 0: no delay. 1: one clock delay. 2: two clock delay. 3: three clock delay.
func (r *RegisterIndlyType) SetCh3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIndlyFieldCh3Mask)|(uint32(value)<<RegisterIndlyFieldCh3Shift))
}

const (
	RegisterIndlyFieldCh4Shift = 8
	RegisterIndlyFieldCh4Mask  = 0x300
)

// GetCh4 Configure GPIO4 input delay. 0: no delay. 1: one clock delay. 2: two clock delay. 3: three clock delay.
func (r *RegisterIndlyType) GetCh4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIndlyFieldCh4Mask) >> RegisterIndlyFieldCh4Shift)
}

// SetCh4 Configure GPIO4 input delay. 0: no delay. 1: one clock delay. 2: two clock delay. 3: three clock delay.
func (r *RegisterIndlyType) SetCh4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIndlyFieldCh4Mask)|(uint32(value)<<RegisterIndlyFieldCh4Shift))
}

const (
	RegisterIndlyFieldCh5Shift = 10
	RegisterIndlyFieldCh5Mask  = 0xc00
)

// GetCh5 Configure GPIO5 input delay. 0: no delay. 1: one clock delay. 2: two clock delay. 3: three clock delay.
func (r *RegisterIndlyType) GetCh5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIndlyFieldCh5Mask) >> RegisterIndlyFieldCh5Shift)
}

// SetCh5 Configure GPIO5 input delay. 0: no delay. 1: one clock delay. 2: two clock delay. 3: three clock delay.
func (r *RegisterIndlyType) SetCh5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIndlyFieldCh5Mask)|(uint32(value)<<RegisterIndlyFieldCh5Shift))
}

const (
	RegisterIndlyFieldCh6Shift = 12
	RegisterIndlyFieldCh6Mask  = 0x3000
)

// GetCh6 Configure GPIO6 input delay. 0: no delay. 1: one clock delay. 2: two clock delay. 3: three clock delay.
func (r *RegisterIndlyType) GetCh6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIndlyFieldCh6Mask) >> RegisterIndlyFieldCh6Shift)
}

// SetCh6 Configure GPIO6 input delay. 0: no delay. 1: one clock delay. 2: two clock delay. 3: three clock delay.
func (r *RegisterIndlyType) SetCh6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIndlyFieldCh6Mask)|(uint32(value)<<RegisterIndlyFieldCh6Shift))
}

const (
	RegisterIndlyFieldCh7Shift = 14
	RegisterIndlyFieldCh7Mask  = 0xc000
)

// GetCh7 Configure GPIO7 input delay. 0: no delay. 1: one clock delay. 2: two clock delay. 3: three clock delay.
func (r *RegisterIndlyType) GetCh7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIndlyFieldCh7Mask) >> RegisterIndlyFieldCh7Shift)
}

// SetCh7 Configure GPIO7 input delay. 0: no delay. 1: one clock delay. 2: two clock delay. 3: three clock delay.
func (r *RegisterIndlyType) SetCh7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIndlyFieldCh7Mask)|(uint32(value)<<RegisterIndlyFieldCh7Shift))
}

// RegisterInscanType Dedicated GPIO input status register
type RegisterInscanType uint32

func (r *RegisterInscanType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInscanType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInscanType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInscanType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInscanType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInscanFieldInstatusShift = 0
	RegisterInscanFieldInstatusMask  = 0xff
)

// GetInstatus GPIO input value after configured by DEDIC_GPIO_IN_DLY_REG.
func (r *RegisterInscanType) GetInstatus() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInscanFieldInstatusMask) >> RegisterInscanFieldInstatusShift)
}

// RegisterIntrrcgnType Dedicated GPIO interrupts generation mode register
type RegisterIntrrcgnType uint32

func (r *RegisterIntrrcgnType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntrrcgnType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntrrcgnType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntrrcgnType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntrrcgnType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntrrcgnFieldIntrmodech0Shift = 0
	RegisterIntrrcgnFieldIntrmodech0Mask  = 0x7
)

// GetIntrmodech0 Configure channel 0 interrupt generate mode. 0/1: do not generate interrupt. 2: low level trigger. 3: high level trigger. 4: falling edge trigger. 5: raising edge trigger. 6/7: falling and raising edge trigger.
func (r *RegisterIntrrcgnType) GetIntrmodech0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIntrrcgnFieldIntrmodech0Mask) >> RegisterIntrrcgnFieldIntrmodech0Shift)
}

// SetIntrmodech0 Configure channel 0 interrupt generate mode. 0/1: do not generate interrupt. 2: low level trigger. 3: high level trigger. 4: falling edge trigger. 5: raising edge trigger. 6/7: falling and raising edge trigger.
func (r *RegisterIntrrcgnType) SetIntrmodech0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIntrrcgnFieldIntrmodech0Mask)|(uint32(value)<<RegisterIntrrcgnFieldIntrmodech0Shift))
}

const (
	RegisterIntrrcgnFieldIntrmodech1Shift = 3
	RegisterIntrrcgnFieldIntrmodech1Mask  = 0x38
)

// GetIntrmodech1 Configure channel 1 interrupt generate mode. 0/1: do not generate interrupt. 2: low level trigger. 3: high level trigger. 4: falling edge trigger. 5: raising edge trigger. 6/7: falling and raising edge trigger.
func (r *RegisterIntrrcgnType) GetIntrmodech1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIntrrcgnFieldIntrmodech1Mask) >> RegisterIntrrcgnFieldIntrmodech1Shift)
}

// SetIntrmodech1 Configure channel 1 interrupt generate mode. 0/1: do not generate interrupt. 2: low level trigger. 3: high level trigger. 4: falling edge trigger. 5: raising edge trigger. 6/7: falling and raising edge trigger.
func (r *RegisterIntrrcgnType) SetIntrmodech1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIntrrcgnFieldIntrmodech1Mask)|(uint32(value)<<RegisterIntrrcgnFieldIntrmodech1Shift))
}

const (
	RegisterIntrrcgnFieldIntrmodech2Shift = 6
	RegisterIntrrcgnFieldIntrmodech2Mask  = 0x1c0
)

// GetIntrmodech2 Configure channel 2 interrupt generate mode. 0/1: do not generate interrupt. 2: low level trigger. 3: high level trigger. 4: falling edge trigger. 5: raising edge trigger. 6/7: falling and raising edge trigger.
func (r *RegisterIntrrcgnType) GetIntrmodech2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIntrrcgnFieldIntrmodech2Mask) >> RegisterIntrrcgnFieldIntrmodech2Shift)
}

// SetIntrmodech2 Configure channel 2 interrupt generate mode. 0/1: do not generate interrupt. 2: low level trigger. 3: high level trigger. 4: falling edge trigger. 5: raising edge trigger. 6/7: falling and raising edge trigger.
func (r *RegisterIntrrcgnType) SetIntrmodech2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIntrrcgnFieldIntrmodech2Mask)|(uint32(value)<<RegisterIntrrcgnFieldIntrmodech2Shift))
}

const (
	RegisterIntrrcgnFieldIntrmodech3Shift = 9
	RegisterIntrrcgnFieldIntrmodech3Mask  = 0xe00
)

// GetIntrmodech3 Configure channel 3 interrupt generate mode. 0/1: do not generate interrupt. 2: low level trigger. 3: high level trigger. 4: falling edge trigger. 5: raising edge trigger. 6/7: falling and raising edge trigger.
func (r *RegisterIntrrcgnType) GetIntrmodech3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIntrrcgnFieldIntrmodech3Mask) >> RegisterIntrrcgnFieldIntrmodech3Shift)
}

// SetIntrmodech3 Configure channel 3 interrupt generate mode. 0/1: do not generate interrupt. 2: low level trigger. 3: high level trigger. 4: falling edge trigger. 5: raising edge trigger. 6/7: falling and raising edge trigger.
func (r *RegisterIntrrcgnType) SetIntrmodech3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIntrrcgnFieldIntrmodech3Mask)|(uint32(value)<<RegisterIntrrcgnFieldIntrmodech3Shift))
}

const (
	RegisterIntrrcgnFieldIntrmodech4Shift = 12
	RegisterIntrrcgnFieldIntrmodech4Mask  = 0x7000
)

// GetIntrmodech4 Configure channel 4 interrupt generate mode. 0/1: do not generate interrupt. 2: low level trigger. 3: high level trigger. 4: falling edge trigger. 5: raising edge trigger. 6/7: falling and raising edge trigger.
func (r *RegisterIntrrcgnType) GetIntrmodech4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIntrrcgnFieldIntrmodech4Mask) >> RegisterIntrrcgnFieldIntrmodech4Shift)
}

// SetIntrmodech4 Configure channel 4 interrupt generate mode. 0/1: do not generate interrupt. 2: low level trigger. 3: high level trigger. 4: falling edge trigger. 5: raising edge trigger. 6/7: falling and raising edge trigger.
func (r *RegisterIntrrcgnType) SetIntrmodech4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIntrrcgnFieldIntrmodech4Mask)|(uint32(value)<<RegisterIntrrcgnFieldIntrmodech4Shift))
}

const (
	RegisterIntrrcgnFieldIntrmodech5Shift = 15
	RegisterIntrrcgnFieldIntrmodech5Mask  = 0x38000
)

// GetIntrmodech5 Configure channel 5 interrupt generate mode. 0/1: do not generate interrupt. 2: low level trigger. 3: high level trigger. 4: falling edge trigger. 5: raising edge trigger. 6/7: falling and raising edge trigger.
func (r *RegisterIntrrcgnType) GetIntrmodech5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIntrrcgnFieldIntrmodech5Mask) >> RegisterIntrrcgnFieldIntrmodech5Shift)
}

// SetIntrmodech5 Configure channel 5 interrupt generate mode. 0/1: do not generate interrupt. 2: low level trigger. 3: high level trigger. 4: falling edge trigger. 5: raising edge trigger. 6/7: falling and raising edge trigger.
func (r *RegisterIntrrcgnType) SetIntrmodech5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIntrrcgnFieldIntrmodech5Mask)|(uint32(value)<<RegisterIntrrcgnFieldIntrmodech5Shift))
}

const (
	RegisterIntrrcgnFieldIntrmodech6Shift = 18
	RegisterIntrrcgnFieldIntrmodech6Mask  = 0x1c0000
)

// GetIntrmodech6 Configure channel 6 interrupt generate mode. 0/1: do not generate interrupt. 2: low level trigger. 3: high level trigger. 4: falling edge trigger. 5: raising edge trigger. 6/7: falling and raising edge trigger.
func (r *RegisterIntrrcgnType) GetIntrmodech6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIntrrcgnFieldIntrmodech6Mask) >> RegisterIntrrcgnFieldIntrmodech6Shift)
}

// SetIntrmodech6 Configure channel 6 interrupt generate mode. 0/1: do not generate interrupt. 2: low level trigger. 3: high level trigger. 4: falling edge trigger. 5: raising edge trigger. 6/7: falling and raising edge trigger.
func (r *RegisterIntrrcgnType) SetIntrmodech6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIntrrcgnFieldIntrmodech6Mask)|(uint32(value)<<RegisterIntrrcgnFieldIntrmodech6Shift))
}

const (
	RegisterIntrrcgnFieldIntrmodech7Shift = 21
	RegisterIntrrcgnFieldIntrmodech7Mask  = 0xe00000
)

// GetIntrmodech7 Configure channel 7 interrupt generate mode. 0/1: do not generate interrupt. 2: low level trigger. 3: high level trigger. 4: falling edge trigger. 5: raising edge trigger. 6/7: falling and raising edge trigger.
func (r *RegisterIntrrcgnType) GetIntrmodech7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIntrrcgnFieldIntrmodech7Mask) >> RegisterIntrrcgnFieldIntrmodech7Shift)
}

// SetIntrmodech7 Configure channel 7 interrupt generate mode. 0/1: do not generate interrupt. 2: low level trigger. 3: high level trigger. 4: falling edge trigger. 5: raising edge trigger. 6/7: falling and raising edge trigger.
func (r *RegisterIntrrcgnType) SetIntrmodech7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIntrrcgnFieldIntrmodech7Mask)|(uint32(value)<<RegisterIntrrcgnFieldIntrmodech7Shift))
}

// RegisterIntrrawType Raw interrupt status
type RegisterIntrrawType uint32

func (r *RegisterIntrrawType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntrrawType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntrrawType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntrrawType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntrrawType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntrrawFieldGpio0Shift = 0
	RegisterIntrrawFieldGpio0Mask  = 0x1
)

// GetGpio0 This interrupt raw bit turns to high level when dedicated GPIO0 has level/edge change configured by DEDIC_GPIO_INTR_RCGN_REG.
func (r *RegisterIntrrawType) GetGpio0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrrawFieldGpio0Mask) != 0
}

const (
	RegisterIntrrawFieldGpio1Shift = 1
	RegisterIntrrawFieldGpio1Mask  = 0x2
)

// GetGpio1 This interrupt raw bit turns to high level when dedicated GPIO1 has level/edge change configured by DEDIC_GPIO_INTR_RCGN_REG.
func (r *RegisterIntrrawType) GetGpio1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrrawFieldGpio1Mask) != 0
}

const (
	RegisterIntrrawFieldGpio2Shift = 2
	RegisterIntrrawFieldGpio2Mask  = 0x4
)

// GetGpio2 This interrupt raw bit turns to high level when dedicated GPIO2 has level/edge change configured by DEDIC_GPIO_INTR_RCGN_REG.
func (r *RegisterIntrrawType) GetGpio2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrrawFieldGpio2Mask) != 0
}

const (
	RegisterIntrrawFieldGpio3Shift = 3
	RegisterIntrrawFieldGpio3Mask  = 0x8
)

// GetGpio3 This interrupt raw bit turns to high level when dedicated GPIO3 has level/edge change configured by DEDIC_GPIO_INTR_RCGN_REG.
func (r *RegisterIntrrawType) GetGpio3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrrawFieldGpio3Mask) != 0
}

const (
	RegisterIntrrawFieldGpio4Shift = 4
	RegisterIntrrawFieldGpio4Mask  = 0x10
)

// GetGpio4 This interrupt raw bit turns to high level when dedicated GPIO4 has level/edge change configured by DEDIC_GPIO_INTR_RCGN_REG.
func (r *RegisterIntrrawType) GetGpio4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrrawFieldGpio4Mask) != 0
}

const (
	RegisterIntrrawFieldGpio5Shift = 5
	RegisterIntrrawFieldGpio5Mask  = 0x20
)

// GetGpio5 This interrupt raw bit turns to high level when dedicated GPIO5 has level/edge change configured by DEDIC_GPIO_INTR_RCGN_REG.
func (r *RegisterIntrrawType) GetGpio5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrrawFieldGpio5Mask) != 0
}

const (
	RegisterIntrrawFieldGpio6Shift = 6
	RegisterIntrrawFieldGpio6Mask  = 0x40
)

// GetGpio6 This interrupt raw bit turns to high level when dedicated GPIO6 has level/edge change configured by DEDIC_GPIO_INTR_RCGN_REG.
func (r *RegisterIntrrawType) GetGpio6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrrawFieldGpio6Mask) != 0
}

const (
	RegisterIntrrawFieldGpio7Shift = 7
	RegisterIntrrawFieldGpio7Mask  = 0x80
)

// GetGpio7 This interrupt raw bit turns to high level when dedicated GPIO7 has level/edge change configured by DEDIC_GPIO_INTR_RCGN_REG.
func (r *RegisterIntrrawType) GetGpio7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrrawFieldGpio7Mask) != 0
}

// RegisterIntrrlsType Interrupt enable bits
type RegisterIntrrlsType uint32

func (r *RegisterIntrrlsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntrrlsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntrrlsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntrrlsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntrrlsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntrrlsFieldGpio0intenaShift = 0
	RegisterIntrrlsFieldGpio0intenaMask  = 0x1
)

// GetGpio0intena The enable bit for DEDIC_GPIO0_INT_ST register.
func (r *RegisterIntrrlsType) GetGpio0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrrlsFieldGpio0intenaMask) != 0
}

// SetGpio0intena The enable bit for DEDIC_GPIO0_INT_ST register.
func (r *RegisterIntrrlsType) SetGpio0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrrlsFieldGpio0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrrlsFieldGpio0intenaMask)
	}
}

const (
	RegisterIntrrlsFieldGpio1intenaShift = 1
	RegisterIntrrlsFieldGpio1intenaMask  = 0x2
)

// GetGpio1intena The enable bit for DEDIC_GPIO1_INT_ST register.
func (r *RegisterIntrrlsType) GetGpio1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrrlsFieldGpio1intenaMask) != 0
}

// SetGpio1intena The enable bit for DEDIC_GPIO1_INT_ST register.
func (r *RegisterIntrrlsType) SetGpio1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrrlsFieldGpio1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrrlsFieldGpio1intenaMask)
	}
}

const (
	RegisterIntrrlsFieldGpio2intenaShift = 2
	RegisterIntrrlsFieldGpio2intenaMask  = 0x4
)

// GetGpio2intena The enable bit for DEDIC_GPIO2_INT_ST register.
func (r *RegisterIntrrlsType) GetGpio2intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrrlsFieldGpio2intenaMask) != 0
}

// SetGpio2intena The enable bit for DEDIC_GPIO2_INT_ST register.
func (r *RegisterIntrrlsType) SetGpio2intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrrlsFieldGpio2intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrrlsFieldGpio2intenaMask)
	}
}

const (
	RegisterIntrrlsFieldGpio3intenaShift = 3
	RegisterIntrrlsFieldGpio3intenaMask  = 0x8
)

// GetGpio3intena The enable bit for DEDIC_GPIO3_INT_ST register.
func (r *RegisterIntrrlsType) GetGpio3intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrrlsFieldGpio3intenaMask) != 0
}

// SetGpio3intena The enable bit for DEDIC_GPIO3_INT_ST register.
func (r *RegisterIntrrlsType) SetGpio3intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrrlsFieldGpio3intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrrlsFieldGpio3intenaMask)
	}
}

const (
	RegisterIntrrlsFieldGpio4intenaShift = 4
	RegisterIntrrlsFieldGpio4intenaMask  = 0x10
)

// GetGpio4intena The enable bit for DEDIC_GPIO4_INT_ST register.
func (r *RegisterIntrrlsType) GetGpio4intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrrlsFieldGpio4intenaMask) != 0
}

// SetGpio4intena The enable bit for DEDIC_GPIO4_INT_ST register.
func (r *RegisterIntrrlsType) SetGpio4intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrrlsFieldGpio4intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrrlsFieldGpio4intenaMask)
	}
}

const (
	RegisterIntrrlsFieldGpio5intenaShift = 5
	RegisterIntrrlsFieldGpio5intenaMask  = 0x20
)

// GetGpio5intena The enable bit for DEDIC_GPIO5_INT_ST register.
func (r *RegisterIntrrlsType) GetGpio5intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrrlsFieldGpio5intenaMask) != 0
}

// SetGpio5intena The enable bit for DEDIC_GPIO5_INT_ST register.
func (r *RegisterIntrrlsType) SetGpio5intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrrlsFieldGpio5intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrrlsFieldGpio5intenaMask)
	}
}

const (
	RegisterIntrrlsFieldGpio6intenaShift = 6
	RegisterIntrrlsFieldGpio6intenaMask  = 0x40
)

// GetGpio6intena The enable bit for DEDIC_GPIO6_INT_ST register.
func (r *RegisterIntrrlsType) GetGpio6intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrrlsFieldGpio6intenaMask) != 0
}

// SetGpio6intena The enable bit for DEDIC_GPIO6_INT_ST register.
func (r *RegisterIntrrlsType) SetGpio6intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrrlsFieldGpio6intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrrlsFieldGpio6intenaMask)
	}
}

const (
	RegisterIntrrlsFieldGpio7intenaShift = 7
	RegisterIntrrlsFieldGpio7intenaMask  = 0x80
)

// GetGpio7intena The enable bit for DEDIC_GPIO7_INT_ST register.
func (r *RegisterIntrrlsType) GetGpio7intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrrlsFieldGpio7intenaMask) != 0
}

// SetGpio7intena The enable bit for DEDIC_GPIO7_INT_ST register.
func (r *RegisterIntrrlsType) SetGpio7intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrrlsFieldGpio7intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrrlsFieldGpio7intenaMask)
	}
}

// RegisterIntrstType Masked interrupt status
type RegisterIntrstType uint32

func (r *RegisterIntrstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntrstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntrstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntrstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntrstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntrstFieldGpio0intstShift = 0
	RegisterIntrstFieldGpio0intstMask  = 0x1
)

// GetGpio0intst This is the status bit for DEDIC_GPIO0_INT_RAW when DEDIC_GPIO7_INT_ENA is set to 1.
func (r *RegisterIntrstType) GetGpio0intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrstFieldGpio0intstMask) != 0
}

const (
	RegisterIntrstFieldGpio1intstShift = 1
	RegisterIntrstFieldGpio1intstMask  = 0x2
)

// GetGpio1intst This is the status bit for DEDIC_GPIO1_INT_RAW when DEDIC_GPIO7_INT_ENA is set to 1.
func (r *RegisterIntrstType) GetGpio1intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrstFieldGpio1intstMask) != 0
}

const (
	RegisterIntrstFieldGpio2intstShift = 2
	RegisterIntrstFieldGpio2intstMask  = 0x4
)

// GetGpio2intst This is the status bit for DEDIC_GPIO2_INT_RAW when DEDIC_GPIO7_INT_ENA is set to 1.
func (r *RegisterIntrstType) GetGpio2intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrstFieldGpio2intstMask) != 0
}

const (
	RegisterIntrstFieldGpio3intstShift = 3
	RegisterIntrstFieldGpio3intstMask  = 0x8
)

// GetGpio3intst This is the status bit for DEDIC_GPIO3_INT_RAW when DEDIC_GPIO7_INT_ENA is set to 1.
func (r *RegisterIntrstType) GetGpio3intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrstFieldGpio3intstMask) != 0
}

const (
	RegisterIntrstFieldGpio4intstShift = 4
	RegisterIntrstFieldGpio4intstMask  = 0x10
)

// GetGpio4intst This is the status bit for DEDIC_GPIO4_INT_RAW when DEDIC_GPIO7_INT_ENA is set to 1.
func (r *RegisterIntrstType) GetGpio4intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrstFieldGpio4intstMask) != 0
}

const (
	RegisterIntrstFieldGpio5intstShift = 5
	RegisterIntrstFieldGpio5intstMask  = 0x20
)

// GetGpio5intst This is the status bit for DEDIC_GPIO5_INT_RAW when DEDIC_GPIO7_INT_ENA is set to 1.
func (r *RegisterIntrstType) GetGpio5intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrstFieldGpio5intstMask) != 0
}

const (
	RegisterIntrstFieldGpio6intstShift = 6
	RegisterIntrstFieldGpio6intstMask  = 0x40
)

// GetGpio6intst This is the status bit for DEDIC_GPIO6_INT_RAW when DEDIC_GPIO7_INT_ENA is set to 1.
func (r *RegisterIntrstType) GetGpio6intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrstFieldGpio6intstMask) != 0
}

const (
	RegisterIntrstFieldGpio7intstShift = 7
	RegisterIntrstFieldGpio7intstMask  = 0x80
)

// GetGpio7intst This is the status bit for DEDIC_GPIO7_INT_RAW when DEDIC_GPIO7_INT_ENA is set to 1.
func (r *RegisterIntrstType) GetGpio7intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrstFieldGpio7intstMask) != 0
}

// RegisterIntrclrType Interrupt clear bits
type RegisterIntrclrType uint32

func (r *RegisterIntrclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntrclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntrclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntrclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntrclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntrclrFieldGpio0intclrShift = 0
	RegisterIntrclrFieldGpio0intclrMask  = 0x1
)

// SetGpio0intclr Set this bit to clear the DEDIC_GPIO0_INT_RAW interrupt.
func (r *RegisterIntrclrType) SetGpio0intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrclrFieldGpio0intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrclrFieldGpio0intclrMask)
	}
}

const (
	RegisterIntrclrFieldGpio1intclrShift = 1
	RegisterIntrclrFieldGpio1intclrMask  = 0x2
)

// SetGpio1intclr Set this bit to clear the DEDIC_GPIO1_INT_RAW interrupt.
func (r *RegisterIntrclrType) SetGpio1intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrclrFieldGpio1intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrclrFieldGpio1intclrMask)
	}
}

const (
	RegisterIntrclrFieldGpio2intclrShift = 2
	RegisterIntrclrFieldGpio2intclrMask  = 0x4
)

// SetGpio2intclr Set this bit to clear the DEDIC_GPIO2_INT_RAW interrupt.
func (r *RegisterIntrclrType) SetGpio2intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrclrFieldGpio2intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrclrFieldGpio2intclrMask)
	}
}

const (
	RegisterIntrclrFieldGpio3intclrShift = 3
	RegisterIntrclrFieldGpio3intclrMask  = 0x8
)

// SetGpio3intclr Set this bit to clear the DEDIC_GPIO3_INT_RAW interrupt.
func (r *RegisterIntrclrType) SetGpio3intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrclrFieldGpio3intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrclrFieldGpio3intclrMask)
	}
}

const (
	RegisterIntrclrFieldGpio4intclrShift = 4
	RegisterIntrclrFieldGpio4intclrMask  = 0x10
)

// SetGpio4intclr Set this bit to clear the DEDIC_GPIO4_INT_RAW interrupt.
func (r *RegisterIntrclrType) SetGpio4intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrclrFieldGpio4intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrclrFieldGpio4intclrMask)
	}
}

const (
	RegisterIntrclrFieldGpio5intclrShift = 5
	RegisterIntrclrFieldGpio5intclrMask  = 0x20
)

// SetGpio5intclr Set this bit to clear the DEDIC_GPIO5_INT_RAW interrupt.
func (r *RegisterIntrclrType) SetGpio5intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrclrFieldGpio5intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrclrFieldGpio5intclrMask)
	}
}

const (
	RegisterIntrclrFieldGpio6intclrShift = 6
	RegisterIntrclrFieldGpio6intclrMask  = 0x40
)

// SetGpio6intclr Set this bit to clear the DEDIC_GPIO6_INT_RAW interrupt.
func (r *RegisterIntrclrType) SetGpio6intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrclrFieldGpio6intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrclrFieldGpio6intclrMask)
	}
}

const (
	RegisterIntrclrFieldGpio7intclrShift = 7
	RegisterIntrclrFieldGpio7intclrMask  = 0x80
)

// SetGpio7intclr Set this bit to clear the DEDIC_GPIO7_INT_RAW interrupt.
func (r *RegisterIntrclrType) SetGpio7intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrclrFieldGpio7intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrclrFieldGpio7intclrMask)
	}
}
