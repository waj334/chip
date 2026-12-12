//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && (atsamd21j18a || atsamd21e15a || atsamd21e15b || atsamd21e15bu || atsamd21e15cu || atsamd21e15l || atsamd21e16a || atsamd21e16b || atsamd21e16bu || atsamd21e16cu || atsamd21e16l || atsamd21e17a || atsamd21e17d || atsamd21e17du || atsamd21e17l || atsamd21e18a || atsamd21g15a || atsamd21g15b || atsamd21g15l || atsamd21g16a || atsamd21g16b || atsamd21g16l || atsamd21g17a || atsamd21g17au || atsamd21g17d || atsamd21g17l || atsamd21g18a || atsamd21g18au || atsamd21j15a || atsamd21j15b || atsamd21j16a || atsamd21j16b || atsamd21j17a || atsamd21j17d)

package pm

import (
	"unsafe"
	"volatile"
)

var (
	Pm = (*_pm)(unsafe.Pointer(uintptr(0x40000400)))
)

type _pm struct {
	Ctrl     RegisterCtrlType
	Sleep    RegisterSleepType
	_        [6]byte
	Cpusel   RegisterCpuselType
	Apbasel  RegisterApbaselType
	Apbbsel  RegisterApbbselType
	Apbcsel  RegisterApbcselType
	_        [8]byte
	Ahbmask  RegisterAhbmaskType
	Apbamask RegisterApbamaskType
	Apbbmask RegisterApbbmaskType
	Apbcmask RegisterApbcmaskType
	_        [16]byte
	Intenclr RegisterIntenclrType
	Intenset RegisterIntensetType
	Intflag  RegisterIntflagType
	_        [1]byte
	Rcause   RegisterRcauseType
}

// RegisterCtrlType Control
type RegisterCtrlType uint8

func (r *RegisterCtrlType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterCtrlType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterCtrlType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterCtrlType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterCtrlType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

// RegisterSleepType Sleep Mode
type RegisterSleepType uint8

func (r *RegisterSleepType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterSleepType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterSleepType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterSleepType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterSleepType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterSleepFieldIdleEnumType uint8

const (
	// RegisterSleepFieldIdleEnumCpu The CPU clock domain is stopped
	RegisterSleepFieldIdleEnumCpu RegisterSleepFieldIdleEnumType = 0x0

	// RegisterSleepFieldIdleEnumAhb The CPU and AHB clock domains are stopped
	RegisterSleepFieldIdleEnumAhb RegisterSleepFieldIdleEnumType = 0x1

	// RegisterSleepFieldIdleEnumApb The CPU, AHB and APB clock domains are stopped
	RegisterSleepFieldIdleEnumApb RegisterSleepFieldIdleEnumType = 0x2

	RegisterSleepFieldIdleShift = 0
	RegisterSleepFieldIdleMask  = 0x3
)

// GetIdle Idle Mode Configuration
func (r *RegisterSleepType) GetIdle() RegisterSleepFieldIdleEnumType {
	return RegisterSleepFieldIdleEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterSleepFieldIdleMask) >> RegisterSleepFieldIdleShift)
}

// SetIdle Idle Mode Configuration
func (r *RegisterSleepType) SetIdle(value RegisterSleepFieldIdleEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterSleepFieldIdleMask)|(uint8(value)<<RegisterSleepFieldIdleShift))
}

// RegisterCpuselType CPU Clock Select
type RegisterCpuselType uint8

func (r *RegisterCpuselType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterCpuselType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterCpuselType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterCpuselType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterCpuselType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterCpuselFieldCpudivEnumType uint8

const (
	// RegisterCpuselFieldCpudivEnumDiv1 Divide by 1
	RegisterCpuselFieldCpudivEnumDiv1 RegisterCpuselFieldCpudivEnumType = 0x0

	// RegisterCpuselFieldCpudivEnumDiv2 Divide by 2
	RegisterCpuselFieldCpudivEnumDiv2 RegisterCpuselFieldCpudivEnumType = 0x1

	// RegisterCpuselFieldCpudivEnumDiv4 Divide by 4
	RegisterCpuselFieldCpudivEnumDiv4 RegisterCpuselFieldCpudivEnumType = 0x2

	// RegisterCpuselFieldCpudivEnumDiv8 Divide by 8
	RegisterCpuselFieldCpudivEnumDiv8 RegisterCpuselFieldCpudivEnumType = 0x3

	// RegisterCpuselFieldCpudivEnumDiv16 Divide by 16
	RegisterCpuselFieldCpudivEnumDiv16 RegisterCpuselFieldCpudivEnumType = 0x4

	// RegisterCpuselFieldCpudivEnumDiv32 Divide by 32
	RegisterCpuselFieldCpudivEnumDiv32 RegisterCpuselFieldCpudivEnumType = 0x5

	// RegisterCpuselFieldCpudivEnumDiv64 Divide by 64
	RegisterCpuselFieldCpudivEnumDiv64 RegisterCpuselFieldCpudivEnumType = 0x6

	// RegisterCpuselFieldCpudivEnumDiv128 Divide by 128
	RegisterCpuselFieldCpudivEnumDiv128 RegisterCpuselFieldCpudivEnumType = 0x7

	RegisterCpuselFieldCpudivShift = 0
	RegisterCpuselFieldCpudivMask  = 0x7
)

// GetCpudiv CPU Prescaler Selection
func (r *RegisterCpuselType) GetCpudiv() RegisterCpuselFieldCpudivEnumType {
	return RegisterCpuselFieldCpudivEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterCpuselFieldCpudivMask) >> RegisterCpuselFieldCpudivShift)
}

// SetCpudiv CPU Prescaler Selection
func (r *RegisterCpuselType) SetCpudiv(value RegisterCpuselFieldCpudivEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterCpuselFieldCpudivMask)|(uint8(value)<<RegisterCpuselFieldCpudivShift))
}

// RegisterApbaselType APBA Clock Select
type RegisterApbaselType uint8

func (r *RegisterApbaselType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterApbaselType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterApbaselType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterApbaselType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterApbaselType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterApbaselFieldApbadivEnumType uint8

const (
	// RegisterApbaselFieldApbadivEnumDiv1 Divide by 1
	RegisterApbaselFieldApbadivEnumDiv1 RegisterApbaselFieldApbadivEnumType = 0x0

	// RegisterApbaselFieldApbadivEnumDiv2 Divide by 2
	RegisterApbaselFieldApbadivEnumDiv2 RegisterApbaselFieldApbadivEnumType = 0x1

	// RegisterApbaselFieldApbadivEnumDiv4 Divide by 4
	RegisterApbaselFieldApbadivEnumDiv4 RegisterApbaselFieldApbadivEnumType = 0x2

	// RegisterApbaselFieldApbadivEnumDiv8 Divide by 8
	RegisterApbaselFieldApbadivEnumDiv8 RegisterApbaselFieldApbadivEnumType = 0x3

	// RegisterApbaselFieldApbadivEnumDiv16 Divide by 16
	RegisterApbaselFieldApbadivEnumDiv16 RegisterApbaselFieldApbadivEnumType = 0x4

	// RegisterApbaselFieldApbadivEnumDiv32 Divide by 32
	RegisterApbaselFieldApbadivEnumDiv32 RegisterApbaselFieldApbadivEnumType = 0x5

	// RegisterApbaselFieldApbadivEnumDiv64 Divide by 64
	RegisterApbaselFieldApbadivEnumDiv64 RegisterApbaselFieldApbadivEnumType = 0x6

	// RegisterApbaselFieldApbadivEnumDiv128 Divide by 128
	RegisterApbaselFieldApbadivEnumDiv128 RegisterApbaselFieldApbadivEnumType = 0x7

	RegisterApbaselFieldApbadivShift = 0
	RegisterApbaselFieldApbadivMask  = 0x7
)

// GetApbadiv APBA Prescaler Selection
func (r *RegisterApbaselType) GetApbadiv() RegisterApbaselFieldApbadivEnumType {
	return RegisterApbaselFieldApbadivEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterApbaselFieldApbadivMask) >> RegisterApbaselFieldApbadivShift)
}

// SetApbadiv APBA Prescaler Selection
func (r *RegisterApbaselType) SetApbadiv(value RegisterApbaselFieldApbadivEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterApbaselFieldApbadivMask)|(uint8(value)<<RegisterApbaselFieldApbadivShift))
}

// RegisterApbbselType APBB Clock Select
type RegisterApbbselType uint8

func (r *RegisterApbbselType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterApbbselType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterApbbselType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterApbbselType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterApbbselType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterApbbselFieldApbbdivEnumType uint8

const (
	// RegisterApbbselFieldApbbdivEnumDiv1 Divide by 1
	RegisterApbbselFieldApbbdivEnumDiv1 RegisterApbbselFieldApbbdivEnumType = 0x0

	// RegisterApbbselFieldApbbdivEnumDiv2 Divide by 2
	RegisterApbbselFieldApbbdivEnumDiv2 RegisterApbbselFieldApbbdivEnumType = 0x1

	// RegisterApbbselFieldApbbdivEnumDiv4 Divide by 4
	RegisterApbbselFieldApbbdivEnumDiv4 RegisterApbbselFieldApbbdivEnumType = 0x2

	// RegisterApbbselFieldApbbdivEnumDiv8 Divide by 8
	RegisterApbbselFieldApbbdivEnumDiv8 RegisterApbbselFieldApbbdivEnumType = 0x3

	// RegisterApbbselFieldApbbdivEnumDiv16 Divide by 16
	RegisterApbbselFieldApbbdivEnumDiv16 RegisterApbbselFieldApbbdivEnumType = 0x4

	// RegisterApbbselFieldApbbdivEnumDiv32 Divide by 32
	RegisterApbbselFieldApbbdivEnumDiv32 RegisterApbbselFieldApbbdivEnumType = 0x5

	// RegisterApbbselFieldApbbdivEnumDiv64 Divide by 64
	RegisterApbbselFieldApbbdivEnumDiv64 RegisterApbbselFieldApbbdivEnumType = 0x6

	// RegisterApbbselFieldApbbdivEnumDiv128 Divide by 128
	RegisterApbbselFieldApbbdivEnumDiv128 RegisterApbbselFieldApbbdivEnumType = 0x7

	RegisterApbbselFieldApbbdivShift = 0
	RegisterApbbselFieldApbbdivMask  = 0x7
)

// GetApbbdiv APBB Prescaler Selection
func (r *RegisterApbbselType) GetApbbdiv() RegisterApbbselFieldApbbdivEnumType {
	return RegisterApbbselFieldApbbdivEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterApbbselFieldApbbdivMask) >> RegisterApbbselFieldApbbdivShift)
}

// SetApbbdiv APBB Prescaler Selection
func (r *RegisterApbbselType) SetApbbdiv(value RegisterApbbselFieldApbbdivEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterApbbselFieldApbbdivMask)|(uint8(value)<<RegisterApbbselFieldApbbdivShift))
}

// RegisterApbcselType APBC Clock Select
type RegisterApbcselType uint8

func (r *RegisterApbcselType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterApbcselType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterApbcselType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterApbcselType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterApbcselType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterApbcselFieldApbcdivEnumType uint8

const (
	// RegisterApbcselFieldApbcdivEnumDiv1 Divide by 1
	RegisterApbcselFieldApbcdivEnumDiv1 RegisterApbcselFieldApbcdivEnumType = 0x0

	// RegisterApbcselFieldApbcdivEnumDiv2 Divide by 2
	RegisterApbcselFieldApbcdivEnumDiv2 RegisterApbcselFieldApbcdivEnumType = 0x1

	// RegisterApbcselFieldApbcdivEnumDiv4 Divide by 4
	RegisterApbcselFieldApbcdivEnumDiv4 RegisterApbcselFieldApbcdivEnumType = 0x2

	// RegisterApbcselFieldApbcdivEnumDiv8 Divide by 8
	RegisterApbcselFieldApbcdivEnumDiv8 RegisterApbcselFieldApbcdivEnumType = 0x3

	// RegisterApbcselFieldApbcdivEnumDiv16 Divide by 16
	RegisterApbcselFieldApbcdivEnumDiv16 RegisterApbcselFieldApbcdivEnumType = 0x4

	// RegisterApbcselFieldApbcdivEnumDiv32 Divide by 32
	RegisterApbcselFieldApbcdivEnumDiv32 RegisterApbcselFieldApbcdivEnumType = 0x5

	// RegisterApbcselFieldApbcdivEnumDiv64 Divide by 64
	RegisterApbcselFieldApbcdivEnumDiv64 RegisterApbcselFieldApbcdivEnumType = 0x6

	// RegisterApbcselFieldApbcdivEnumDiv128 Divide by 128
	RegisterApbcselFieldApbcdivEnumDiv128 RegisterApbcselFieldApbcdivEnumType = 0x7

	RegisterApbcselFieldApbcdivShift = 0
	RegisterApbcselFieldApbcdivMask  = 0x7
)

// GetApbcdiv APBC Prescaler Selection
func (r *RegisterApbcselType) GetApbcdiv() RegisterApbcselFieldApbcdivEnumType {
	return RegisterApbcselFieldApbcdivEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterApbcselFieldApbcdivMask) >> RegisterApbcselFieldApbcdivShift)
}

// SetApbcdiv APBC Prescaler Selection
func (r *RegisterApbcselType) SetApbcdiv(value RegisterApbcselFieldApbcdivEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterApbcselFieldApbcdivMask)|(uint8(value)<<RegisterApbcselFieldApbcdivShift))
}

// RegisterAhbmaskType AHB Mask
type RegisterAhbmaskType uint32

func (r *RegisterAhbmaskType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhbmaskType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhbmaskType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhbmaskType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhbmaskType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhbmaskFieldHpb0Shift = 0
	RegisterAhbmaskFieldHpb0Mask  = 0x1
)

// GetHpb0 HPB0 AHB Clock Mask
func (r *RegisterAhbmaskType) GetHpb0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAhbmaskFieldHpb0Mask) != 0
}

// SetHpb0 HPB0 AHB Clock Mask
func (r *RegisterAhbmaskType) SetHpb0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAhbmaskFieldHpb0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAhbmaskFieldHpb0Mask)
	}
}

const (
	RegisterAhbmaskFieldHpb1Shift = 1
	RegisterAhbmaskFieldHpb1Mask  = 0x2
)

// GetHpb1 HPB1 AHB Clock Mask
func (r *RegisterAhbmaskType) GetHpb1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAhbmaskFieldHpb1Mask) != 0
}

// SetHpb1 HPB1 AHB Clock Mask
func (r *RegisterAhbmaskType) SetHpb1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAhbmaskFieldHpb1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAhbmaskFieldHpb1Mask)
	}
}

const (
	RegisterAhbmaskFieldHpb2Shift = 2
	RegisterAhbmaskFieldHpb2Mask  = 0x4
)

// GetHpb2 HPB2 AHB Clock Mask
func (r *RegisterAhbmaskType) GetHpb2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAhbmaskFieldHpb2Mask) != 0
}

// SetHpb2 HPB2 AHB Clock Mask
func (r *RegisterAhbmaskType) SetHpb2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAhbmaskFieldHpb2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAhbmaskFieldHpb2Mask)
	}
}

const (
	RegisterAhbmaskFieldDsuShift = 3
	RegisterAhbmaskFieldDsuMask  = 0x8
)

// GetDsu DSU AHB Clock Mask
func (r *RegisterAhbmaskType) GetDsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAhbmaskFieldDsuMask) != 0
}

// SetDsu DSU AHB Clock Mask
func (r *RegisterAhbmaskType) SetDsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAhbmaskFieldDsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAhbmaskFieldDsuMask)
	}
}

const (
	RegisterAhbmaskFieldNvmctrlShift = 4
	RegisterAhbmaskFieldNvmctrlMask  = 0x10
)

// GetNvmctrl NVMCTRL AHB Clock Mask
func (r *RegisterAhbmaskType) GetNvmctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAhbmaskFieldNvmctrlMask) != 0
}

// SetNvmctrl NVMCTRL AHB Clock Mask
func (r *RegisterAhbmaskType) SetNvmctrl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAhbmaskFieldNvmctrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAhbmaskFieldNvmctrlMask)
	}
}

const (
	RegisterAhbmaskFieldDmacShift = 5
	RegisterAhbmaskFieldDmacMask  = 0x20
)

// GetDmac DMAC AHB Clock Mask
func (r *RegisterAhbmaskType) GetDmac() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAhbmaskFieldDmacMask) != 0
}

// SetDmac DMAC AHB Clock Mask
func (r *RegisterAhbmaskType) SetDmac(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAhbmaskFieldDmacMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAhbmaskFieldDmacMask)
	}
}

const (
	RegisterAhbmaskFieldUsbShift = 6
	RegisterAhbmaskFieldUsbMask  = 0x40
)

// GetUsb USB AHB Clock Mask
func (r *RegisterAhbmaskType) GetUsb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAhbmaskFieldUsbMask) != 0
}

// SetUsb USB AHB Clock Mask
func (r *RegisterAhbmaskType) SetUsb(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAhbmaskFieldUsbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAhbmaskFieldUsbMask)
	}
}

// RegisterApbamaskType APBA Mask
type RegisterApbamaskType uint32

func (r *RegisterApbamaskType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApbamaskType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApbamaskType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApbamaskType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApbamaskType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApbamaskFieldPac0Shift = 0
	RegisterApbamaskFieldPac0Mask  = 0x1
)

// GetPac0 PAC0 APB Clock Enable
func (r *RegisterApbamaskType) GetPac0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbamaskFieldPac0Mask) != 0
}

// SetPac0 PAC0 APB Clock Enable
func (r *RegisterApbamaskType) SetPac0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbamaskFieldPac0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbamaskFieldPac0Mask)
	}
}

const (
	RegisterApbamaskFieldPmShift = 1
	RegisterApbamaskFieldPmMask  = 0x2
)

// GetPm PM APB Clock Enable
func (r *RegisterApbamaskType) GetPm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbamaskFieldPmMask) != 0
}

// SetPm PM APB Clock Enable
func (r *RegisterApbamaskType) SetPm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbamaskFieldPmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbamaskFieldPmMask)
	}
}

const (
	RegisterApbamaskFieldSysctrlShift = 2
	RegisterApbamaskFieldSysctrlMask  = 0x4
)

// GetSysctrl SYSCTRL APB Clock Enable
func (r *RegisterApbamaskType) GetSysctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbamaskFieldSysctrlMask) != 0
}

// SetSysctrl SYSCTRL APB Clock Enable
func (r *RegisterApbamaskType) SetSysctrl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbamaskFieldSysctrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbamaskFieldSysctrlMask)
	}
}

const (
	RegisterApbamaskFieldGclkShift = 3
	RegisterApbamaskFieldGclkMask  = 0x8
)

// GetGclk GCLK APB Clock Enable
func (r *RegisterApbamaskType) GetGclk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbamaskFieldGclkMask) != 0
}

// SetGclk GCLK APB Clock Enable
func (r *RegisterApbamaskType) SetGclk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbamaskFieldGclkMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbamaskFieldGclkMask)
	}
}

const (
	RegisterApbamaskFieldWdtShift = 4
	RegisterApbamaskFieldWdtMask  = 0x10
)

// GetWdt WDT APB Clock Enable
func (r *RegisterApbamaskType) GetWdt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbamaskFieldWdtMask) != 0
}

// SetWdt WDT APB Clock Enable
func (r *RegisterApbamaskType) SetWdt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbamaskFieldWdtMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbamaskFieldWdtMask)
	}
}

const (
	RegisterApbamaskFieldRtcShift = 5
	RegisterApbamaskFieldRtcMask  = 0x20
)

// GetRtc RTC APB Clock Enable
func (r *RegisterApbamaskType) GetRtc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbamaskFieldRtcMask) != 0
}

// SetRtc RTC APB Clock Enable
func (r *RegisterApbamaskType) SetRtc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbamaskFieldRtcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbamaskFieldRtcMask)
	}
}

const (
	RegisterApbamaskFieldEicShift = 6
	RegisterApbamaskFieldEicMask  = 0x40
)

// GetEic EIC APB Clock Enable
func (r *RegisterApbamaskType) GetEic() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbamaskFieldEicMask) != 0
}

// SetEic EIC APB Clock Enable
func (r *RegisterApbamaskType) SetEic(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbamaskFieldEicMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbamaskFieldEicMask)
	}
}

// RegisterApbbmaskType APBB Mask
type RegisterApbbmaskType uint32

func (r *RegisterApbbmaskType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApbbmaskType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApbbmaskType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApbbmaskType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApbbmaskType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApbbmaskFieldPac1Shift = 0
	RegisterApbbmaskFieldPac1Mask  = 0x1
)

// GetPac1 PAC1 APB Clock Enable
func (r *RegisterApbbmaskType) GetPac1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbbmaskFieldPac1Mask) != 0
}

// SetPac1 PAC1 APB Clock Enable
func (r *RegisterApbbmaskType) SetPac1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbbmaskFieldPac1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbbmaskFieldPac1Mask)
	}
}

const (
	RegisterApbbmaskFieldDsuShift = 1
	RegisterApbbmaskFieldDsuMask  = 0x2
)

// GetDsu DSU APB Clock Enable
func (r *RegisterApbbmaskType) GetDsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbbmaskFieldDsuMask) != 0
}

// SetDsu DSU APB Clock Enable
func (r *RegisterApbbmaskType) SetDsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbbmaskFieldDsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbbmaskFieldDsuMask)
	}
}

const (
	RegisterApbbmaskFieldNvmctrlShift = 2
	RegisterApbbmaskFieldNvmctrlMask  = 0x4
)

// GetNvmctrl NVMCTRL APB Clock Enable
func (r *RegisterApbbmaskType) GetNvmctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbbmaskFieldNvmctrlMask) != 0
}

// SetNvmctrl NVMCTRL APB Clock Enable
func (r *RegisterApbbmaskType) SetNvmctrl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbbmaskFieldNvmctrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbbmaskFieldNvmctrlMask)
	}
}

const (
	RegisterApbbmaskFieldPortShift = 3
	RegisterApbbmaskFieldPortMask  = 0x8
)

// GetPort PORT APB Clock Enable
func (r *RegisterApbbmaskType) GetPort() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbbmaskFieldPortMask) != 0
}

// SetPort PORT APB Clock Enable
func (r *RegisterApbbmaskType) SetPort(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbbmaskFieldPortMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbbmaskFieldPortMask)
	}
}

const (
	RegisterApbbmaskFieldDmacShift = 4
	RegisterApbbmaskFieldDmacMask  = 0x10
)

// GetDmac DMAC APB Clock Enable
func (r *RegisterApbbmaskType) GetDmac() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbbmaskFieldDmacMask) != 0
}

// SetDmac DMAC APB Clock Enable
func (r *RegisterApbbmaskType) SetDmac(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbbmaskFieldDmacMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbbmaskFieldDmacMask)
	}
}

const (
	RegisterApbbmaskFieldUsbShift = 5
	RegisterApbbmaskFieldUsbMask  = 0x20
)

// GetUsb USB APB Clock Enable
func (r *RegisterApbbmaskType) GetUsb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbbmaskFieldUsbMask) != 0
}

// SetUsb USB APB Clock Enable
func (r *RegisterApbbmaskType) SetUsb(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbbmaskFieldUsbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbbmaskFieldUsbMask)
	}
}

const (
	RegisterApbbmaskFieldHmatrixShift = 6
	RegisterApbbmaskFieldHmatrixMask  = 0x40
)

// GetHmatrix HMATRIX APB Clock Enable
func (r *RegisterApbbmaskType) GetHmatrix() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbbmaskFieldHmatrixMask) != 0
}

// SetHmatrix HMATRIX APB Clock Enable
func (r *RegisterApbbmaskType) SetHmatrix(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbbmaskFieldHmatrixMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbbmaskFieldHmatrixMask)
	}
}

// RegisterApbcmaskType APBC Mask
type RegisterApbcmaskType uint32

func (r *RegisterApbcmaskType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApbcmaskType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApbcmaskType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApbcmaskType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApbcmaskType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApbcmaskFieldPac2Shift = 0
	RegisterApbcmaskFieldPac2Mask  = 0x1
)

// GetPac2 PAC2 APB Clock Enable
func (r *RegisterApbcmaskType) GetPac2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbcmaskFieldPac2Mask) != 0
}

// SetPac2 PAC2 APB Clock Enable
func (r *RegisterApbcmaskType) SetPac2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbcmaskFieldPac2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbcmaskFieldPac2Mask)
	}
}

const (
	RegisterApbcmaskFieldEvsysShift = 1
	RegisterApbcmaskFieldEvsysMask  = 0x2
)

// GetEvsys EVSYS APB Clock Enable
func (r *RegisterApbcmaskType) GetEvsys() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbcmaskFieldEvsysMask) != 0
}

// SetEvsys EVSYS APB Clock Enable
func (r *RegisterApbcmaskType) SetEvsys(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbcmaskFieldEvsysMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbcmaskFieldEvsysMask)
	}
}

const (
	RegisterApbcmaskFieldSercom0Shift = 2
	RegisterApbcmaskFieldSercom0Mask  = 0x4
)

// GetSercom0 SERCOM0 APB Clock Enable
func (r *RegisterApbcmaskType) GetSercom0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbcmaskFieldSercom0Mask) != 0
}

// SetSercom0 SERCOM0 APB Clock Enable
func (r *RegisterApbcmaskType) SetSercom0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbcmaskFieldSercom0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbcmaskFieldSercom0Mask)
	}
}

const (
	RegisterApbcmaskFieldSercom1Shift = 3
	RegisterApbcmaskFieldSercom1Mask  = 0x8
)

// GetSercom1 SERCOM1 APB Clock Enable
func (r *RegisterApbcmaskType) GetSercom1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbcmaskFieldSercom1Mask) != 0
}

// SetSercom1 SERCOM1 APB Clock Enable
func (r *RegisterApbcmaskType) SetSercom1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbcmaskFieldSercom1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbcmaskFieldSercom1Mask)
	}
}

const (
	RegisterApbcmaskFieldSercom2Shift = 4
	RegisterApbcmaskFieldSercom2Mask  = 0x10
)

// GetSercom2 SERCOM2 APB Clock Enable
func (r *RegisterApbcmaskType) GetSercom2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbcmaskFieldSercom2Mask) != 0
}

// SetSercom2 SERCOM2 APB Clock Enable
func (r *RegisterApbcmaskType) SetSercom2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbcmaskFieldSercom2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbcmaskFieldSercom2Mask)
	}
}

const (
	RegisterApbcmaskFieldSercom3Shift = 5
	RegisterApbcmaskFieldSercom3Mask  = 0x20
)

// GetSercom3 SERCOM3 APB Clock Enable
func (r *RegisterApbcmaskType) GetSercom3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbcmaskFieldSercom3Mask) != 0
}

// SetSercom3 SERCOM3 APB Clock Enable
func (r *RegisterApbcmaskType) SetSercom3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbcmaskFieldSercom3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbcmaskFieldSercom3Mask)
	}
}

const (
	RegisterApbcmaskFieldSercom4Shift = 6
	RegisterApbcmaskFieldSercom4Mask  = 0x40
)

// GetSercom4 SERCOM4 APB Clock Enable
func (r *RegisterApbcmaskType) GetSercom4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbcmaskFieldSercom4Mask) != 0
}

// SetSercom4 SERCOM4 APB Clock Enable
func (r *RegisterApbcmaskType) SetSercom4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbcmaskFieldSercom4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbcmaskFieldSercom4Mask)
	}
}

const (
	RegisterApbcmaskFieldSercom5Shift = 7
	RegisterApbcmaskFieldSercom5Mask  = 0x80
)

// GetSercom5 SERCOM5 APB Clock Enable
func (r *RegisterApbcmaskType) GetSercom5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbcmaskFieldSercom5Mask) != 0
}

// SetSercom5 SERCOM5 APB Clock Enable
func (r *RegisterApbcmaskType) SetSercom5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbcmaskFieldSercom5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbcmaskFieldSercom5Mask)
	}
}

const (
	RegisterApbcmaskFieldTcc0Shift = 8
	RegisterApbcmaskFieldTcc0Mask  = 0x100
)

// GetTcc0 TCC0 APB Clock Enable
func (r *RegisterApbcmaskType) GetTcc0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbcmaskFieldTcc0Mask) != 0
}

// SetTcc0 TCC0 APB Clock Enable
func (r *RegisterApbcmaskType) SetTcc0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbcmaskFieldTcc0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbcmaskFieldTcc0Mask)
	}
}

const (
	RegisterApbcmaskFieldTcc1Shift = 9
	RegisterApbcmaskFieldTcc1Mask  = 0x200
)

// GetTcc1 TCC1 APB Clock Enable
func (r *RegisterApbcmaskType) GetTcc1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbcmaskFieldTcc1Mask) != 0
}

// SetTcc1 TCC1 APB Clock Enable
func (r *RegisterApbcmaskType) SetTcc1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbcmaskFieldTcc1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbcmaskFieldTcc1Mask)
	}
}

const (
	RegisterApbcmaskFieldTcc2Shift = 10
	RegisterApbcmaskFieldTcc2Mask  = 0x400
)

// GetTcc2 TCC2 APB Clock Enable
func (r *RegisterApbcmaskType) GetTcc2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbcmaskFieldTcc2Mask) != 0
}

// SetTcc2 TCC2 APB Clock Enable
func (r *RegisterApbcmaskType) SetTcc2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbcmaskFieldTcc2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbcmaskFieldTcc2Mask)
	}
}

const (
	RegisterApbcmaskFieldTc3Shift = 11
	RegisterApbcmaskFieldTc3Mask  = 0x800
)

// GetTc3 TC3 APB Clock Enable
func (r *RegisterApbcmaskType) GetTc3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbcmaskFieldTc3Mask) != 0
}

// SetTc3 TC3 APB Clock Enable
func (r *RegisterApbcmaskType) SetTc3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbcmaskFieldTc3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbcmaskFieldTc3Mask)
	}
}

const (
	RegisterApbcmaskFieldTc4Shift = 12
	RegisterApbcmaskFieldTc4Mask  = 0x1000
)

// GetTc4 TC4 APB Clock Enable
func (r *RegisterApbcmaskType) GetTc4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbcmaskFieldTc4Mask) != 0
}

// SetTc4 TC4 APB Clock Enable
func (r *RegisterApbcmaskType) SetTc4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbcmaskFieldTc4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbcmaskFieldTc4Mask)
	}
}

const (
	RegisterApbcmaskFieldTc5Shift = 13
	RegisterApbcmaskFieldTc5Mask  = 0x2000
)

// GetTc5 TC5 APB Clock Enable
func (r *RegisterApbcmaskType) GetTc5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbcmaskFieldTc5Mask) != 0
}

// SetTc5 TC5 APB Clock Enable
func (r *RegisterApbcmaskType) SetTc5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbcmaskFieldTc5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbcmaskFieldTc5Mask)
	}
}

const (
	RegisterApbcmaskFieldTc6Shift = 14
	RegisterApbcmaskFieldTc6Mask  = 0x4000
)

// GetTc6 TC6 APB Clock Enable
func (r *RegisterApbcmaskType) GetTc6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbcmaskFieldTc6Mask) != 0
}

// SetTc6 TC6 APB Clock Enable
func (r *RegisterApbcmaskType) SetTc6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbcmaskFieldTc6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbcmaskFieldTc6Mask)
	}
}

const (
	RegisterApbcmaskFieldTc7Shift = 15
	RegisterApbcmaskFieldTc7Mask  = 0x8000
)

// GetTc7 TC7 APB Clock Enable
func (r *RegisterApbcmaskType) GetTc7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbcmaskFieldTc7Mask) != 0
}

// SetTc7 TC7 APB Clock Enable
func (r *RegisterApbcmaskType) SetTc7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbcmaskFieldTc7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbcmaskFieldTc7Mask)
	}
}

const (
	RegisterApbcmaskFieldAdcShift = 16
	RegisterApbcmaskFieldAdcMask  = 0x10000
)

// GetAdc ADC APB Clock Enable
func (r *RegisterApbcmaskType) GetAdc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbcmaskFieldAdcMask) != 0
}

// SetAdc ADC APB Clock Enable
func (r *RegisterApbcmaskType) SetAdc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbcmaskFieldAdcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbcmaskFieldAdcMask)
	}
}

const (
	RegisterApbcmaskFieldAcShift = 17
	RegisterApbcmaskFieldAcMask  = 0x20000
)

// GetAc AC APB Clock Enable
func (r *RegisterApbcmaskType) GetAc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbcmaskFieldAcMask) != 0
}

// SetAc AC APB Clock Enable
func (r *RegisterApbcmaskType) SetAc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbcmaskFieldAcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbcmaskFieldAcMask)
	}
}

const (
	RegisterApbcmaskFieldDacShift = 18
	RegisterApbcmaskFieldDacMask  = 0x40000
)

// GetDac DAC APB Clock Enable
func (r *RegisterApbcmaskType) GetDac() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbcmaskFieldDacMask) != 0
}

// SetDac DAC APB Clock Enable
func (r *RegisterApbcmaskType) SetDac(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbcmaskFieldDacMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbcmaskFieldDacMask)
	}
}

const (
	RegisterApbcmaskFieldPtcShift = 19
	RegisterApbcmaskFieldPtcMask  = 0x80000
)

// GetPtc PTC APB Clock Enable
func (r *RegisterApbcmaskType) GetPtc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbcmaskFieldPtcMask) != 0
}

// SetPtc PTC APB Clock Enable
func (r *RegisterApbcmaskType) SetPtc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbcmaskFieldPtcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbcmaskFieldPtcMask)
	}
}

const (
	RegisterApbcmaskFieldI2sShift = 20
	RegisterApbcmaskFieldI2sMask  = 0x100000
)

// GetI2s I2S APB Clock Enable
func (r *RegisterApbcmaskType) GetI2s() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbcmaskFieldI2sMask) != 0
}

// SetI2s I2S APB Clock Enable
func (r *RegisterApbcmaskType) SetI2s(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbcmaskFieldI2sMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbcmaskFieldI2sMask)
	}
}

// RegisterIntenclrType Interrupt Enable Clear
type RegisterIntenclrType uint8

func (r *RegisterIntenclrType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterIntenclrType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntenclrType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntenclrType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterIntenclrType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterIntenclrFieldCkrdyShift = 0
	RegisterIntenclrFieldCkrdyMask  = 0x1
)

// GetCkrdy Clock Ready Interrupt Enable
func (r *RegisterIntenclrType) GetCkrdy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldCkrdyMask) != 0
}

// ClearCkrdy Clock Ready Interrupt Enable
//
// ClearCkrdy clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearCkrdy() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldCkrdyMask)
}

// RegisterIntensetType Interrupt Enable Set
type RegisterIntensetType uint8

func (r *RegisterIntensetType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterIntensetType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntensetType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntensetType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterIntensetType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterIntensetFieldCkrdyShift = 0
	RegisterIntensetFieldCkrdyMask  = 0x1
)

// GetCkrdy Clock Ready Interrupt Enable
func (r *RegisterIntensetType) GetCkrdy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldCkrdyMask) != 0
}

// SetCkrdy Clock Ready Interrupt Enable
//
// SetCkrdy sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetCkrdy() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldCkrdyMask)
}

// RegisterIntflagType Interrupt Flag Status and Clear
type RegisterIntflagType uint8

func (r *RegisterIntflagType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterIntflagType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntflagType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntflagType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterIntflagType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterIntflagFieldCkrdyShift = 0
	RegisterIntflagFieldCkrdyMask  = 0x1
)

// GetCkrdy Clock Ready
func (r *RegisterIntflagType) GetCkrdy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldCkrdyMask) != 0
}

// ClearCkrdy Clock Ready
//
// ClearCkrdy clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearCkrdy() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldCkrdyMask)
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
	RegisterRcauseFieldBod12Shift = 1
	RegisterRcauseFieldBod12Mask  = 0x2
)

// GetBod12 Brown Out 12 Detector Reset
func (r *RegisterRcauseType) GetBod12() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterRcauseFieldBod12Mask) != 0
}

const (
	RegisterRcauseFieldBod33Shift = 2
	RegisterRcauseFieldBod33Mask  = 0x4
)

// GetBod33 Brown Out 33 Detector Reset
func (r *RegisterRcauseType) GetBod33() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterRcauseFieldBod33Mask) != 0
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
