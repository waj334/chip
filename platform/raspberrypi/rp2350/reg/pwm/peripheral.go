//go:build rp2350 || rp2350_riscv

package pwm

import (
	"unsafe"
	"volatile"
)

var (
	Pwm = (*_pwm)(unsafe.Pointer(uintptr(0x400a8000)))
)

type _pwm struct {
	Ch0csr   RegisterCh0csrType
	Ch0div   RegisterCh0divType
	Ch0ctr   RegisterCh0ctrType
	Ch0cc    RegisterCh0ccType
	Ch0top   RegisterCh0topType
	Ch1csr   RegisterCh1csrType
	Ch1div   RegisterCh1divType
	Ch1ctr   RegisterCh1ctrType
	Ch1cc    RegisterCh1ccType
	Ch1top   RegisterCh1topType
	Ch2csr   RegisterCh2csrType
	Ch2div   RegisterCh2divType
	Ch2ctr   RegisterCh2ctrType
	Ch2cc    RegisterCh2ccType
	Ch2top   RegisterCh2topType
	Ch3csr   RegisterCh3csrType
	Ch3div   RegisterCh3divType
	Ch3ctr   RegisterCh3ctrType
	Ch3cc    RegisterCh3ccType
	Ch3top   RegisterCh3topType
	Ch4csr   RegisterCh4csrType
	Ch4div   RegisterCh4divType
	Ch4ctr   RegisterCh4ctrType
	Ch4cc    RegisterCh4ccType
	Ch4top   RegisterCh4topType
	Ch5csr   RegisterCh5csrType
	Ch5div   RegisterCh5divType
	Ch5ctr   RegisterCh5ctrType
	Ch5cc    RegisterCh5ccType
	Ch5top   RegisterCh5topType
	Ch6csr   RegisterCh6csrType
	Ch6div   RegisterCh6divType
	Ch6ctr   RegisterCh6ctrType
	Ch6cc    RegisterCh6ccType
	Ch6top   RegisterCh6topType
	Ch7csr   RegisterCh7csrType
	Ch7div   RegisterCh7divType
	Ch7ctr   RegisterCh7ctrType
	Ch7cc    RegisterCh7ccType
	Ch7top   RegisterCh7topType
	Ch8csr   RegisterCh8csrType
	Ch8div   RegisterCh8divType
	Ch8ctr   RegisterCh8ctrType
	Ch8cc    RegisterCh8ccType
	Ch8top   RegisterCh8topType
	Ch9csr   RegisterCh9csrType
	Ch9div   RegisterCh9divType
	Ch9ctr   RegisterCh9ctrType
	Ch9cc    RegisterCh9ccType
	Ch9top   RegisterCh9topType
	Ch10csr  RegisterCh10csrType
	Ch10div  RegisterCh10divType
	Ch10ctr  RegisterCh10ctrType
	Ch10cc   RegisterCh10ccType
	Ch10top  RegisterCh10topType
	Ch11csr  RegisterCh11csrType
	Ch11div  RegisterCh11divType
	Ch11ctr  RegisterCh11ctrType
	Ch11cc   RegisterCh11ccType
	Ch11top  RegisterCh11topType
	En       RegisterEnType
	Intr     RegisterIntrType
	Irq0inte RegisterIrq0inteType
	Irq0intf RegisterIrq0intfType
	Irq0ints RegisterIrq0intsType
	Irq1inte RegisterIrq1inteType
	Irq1intf RegisterIrq1intfType
	Irq1ints RegisterIrq1intsType
}

// RegisterCh0csrType Control and status register
type RegisterCh0csrType uint32

func (r *RegisterCh0csrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh0csrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCh0csrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCh0csrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)&^mask)
}

func (r *RegisterCh0csrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh0csrFieldEnShift = 0
	RegisterCh0csrFieldEnMask  = 0x1
)

// GetEn Enable the PWM channel.
func (r *RegisterCh0csrType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0csrFieldEnMask) != 0
}

// SetEn Enable the PWM channel.
func (r *RegisterCh0csrType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3e)|RegisterCh0csrFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3e)&^RegisterCh0csrFieldEnMask)
	}
}

const (
	RegisterCh0csrFieldPhcorrectShift = 1
	RegisterCh0csrFieldPhcorrectMask  = 0x2
)

// GetPhcorrect 1: Enable phase-correct modulation. 0: Trailing-edge
func (r *RegisterCh0csrType) GetPhcorrect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0csrFieldPhcorrectMask) != 0
}

// SetPhcorrect 1: Enable phase-correct modulation. 0: Trailing-edge
func (r *RegisterCh0csrType) SetPhcorrect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3d)|RegisterCh0csrFieldPhcorrectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3d)&^RegisterCh0csrFieldPhcorrectMask)
	}
}

const (
	RegisterCh0csrFieldAinvShift = 2
	RegisterCh0csrFieldAinvMask  = 0x4
)

// GetAinv Invert output A
func (r *RegisterCh0csrType) GetAinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0csrFieldAinvMask) != 0
}

// SetAinv Invert output A
func (r *RegisterCh0csrType) SetAinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3b)|RegisterCh0csrFieldAinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3b)&^RegisterCh0csrFieldAinvMask)
	}
}

const (
	RegisterCh0csrFieldBinvShift = 3
	RegisterCh0csrFieldBinvMask  = 0x8
)

// GetBinv Invert output B
func (r *RegisterCh0csrType) GetBinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0csrFieldBinvMask) != 0
}

// SetBinv Invert output B
func (r *RegisterCh0csrType) SetBinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x37)|RegisterCh0csrFieldBinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x37)&^RegisterCh0csrFieldBinvMask)
	}
}

type RegisterCh0csrFieldDivmodeEnumType uint8

const (
	// RegisterCh0csrFieldDivmodeEnumDiv Free-running counting at rate dictated by fractional divider
	RegisterCh0csrFieldDivmodeEnumDiv RegisterCh0csrFieldDivmodeEnumType = 0x0

	// RegisterCh0csrFieldDivmodeEnumLevel Fractional divider operation is gated by the PWM B pin.
	RegisterCh0csrFieldDivmodeEnumLevel RegisterCh0csrFieldDivmodeEnumType = 0x1

	// RegisterCh0csrFieldDivmodeEnumRise Counter advances with each rising edge of the PWM B pin.
	RegisterCh0csrFieldDivmodeEnumRise RegisterCh0csrFieldDivmodeEnumType = 0x2

	// RegisterCh0csrFieldDivmodeEnumFall Counter advances with each falling edge of the PWM B pin.
	RegisterCh0csrFieldDivmodeEnumFall RegisterCh0csrFieldDivmodeEnumType = 0x3

	RegisterCh0csrFieldDivmodeShift = 4
	RegisterCh0csrFieldDivmodeMask  = 0x30
)

func (r *RegisterCh0csrType) GetDivmode() RegisterCh0csrFieldDivmodeEnumType {
	return RegisterCh0csrFieldDivmodeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh0csrFieldDivmodeMask) >> RegisterCh0csrFieldDivmodeShift)
}

func (r *RegisterCh0csrType) SetDivmode(value RegisterCh0csrFieldDivmodeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf)|(uint32(value)<<RegisterCh0csrFieldDivmodeShift))
}

const (
	RegisterCh0csrFieldPhretShift = 6
	RegisterCh0csrFieldPhretMask  = 0x40
)

// GetPhret Retard the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running.
func (r *RegisterCh0csrType) GetPhret() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0csrFieldPhretMask) != 0
}

// SetPhret Retard the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running.
//
// SetPhret sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCh0csrType) SetPhret() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)|RegisterCh0csrFieldPhretMask)
}

const (
	RegisterCh0csrFieldPhadvShift = 7
	RegisterCh0csrFieldPhadvMask  = 0x80
)

// GetPhadv Advance the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running at less than full speed (div_int + div_frac / 16 > 1)
func (r *RegisterCh0csrType) GetPhadv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0csrFieldPhadvMask) != 0
}

// SetPhadv Advance the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running at less than full speed (div_int + div_frac / 16 > 1)
//
// SetPhadv sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCh0csrType) SetPhadv() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)|RegisterCh0csrFieldPhadvMask)
}

// RegisterCh0divType INT and FRAC form a fixed-point fractional number. Counting rate is system clock frequency divided by this number. Fractional division uses simple 1st-order sigma-delta.
type RegisterCh0divType uint32

func (r *RegisterCh0divType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh0divType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh0divType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh0divType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh0divType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh0divFieldFracShift = 0
	RegisterCh0divFieldFracMask  = 0xf
)

func (r *RegisterCh0divType) GetFrac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh0divFieldFracMask) >> RegisterCh0divFieldFracShift)
}

func (r *RegisterCh0divType) SetFrac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh0divFieldFracMask)|(uint32(value)<<RegisterCh0divFieldFracShift))
}

const (
	RegisterCh0divFieldIntShift = 4
	RegisterCh0divFieldIntMask  = 0xff0
)

func (r *RegisterCh0divType) GetInt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh0divFieldIntMask) >> RegisterCh0divFieldIntShift)
}

func (r *RegisterCh0divType) SetInt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh0divFieldIntMask)|(uint32(value)<<RegisterCh0divFieldIntShift))
}

// RegisterCh0ctrType Direct access to the PWM counter
type RegisterCh0ctrType uint32

func (r *RegisterCh0ctrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh0ctrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh0ctrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh0ctrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh0ctrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh0ctrFieldCh0ctrShift = 0
	RegisterCh0ctrFieldCh0ctrMask  = 0xffff
)

func (r *RegisterCh0ctrType) GetCh0ctr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh0ctrFieldCh0ctrMask) >> RegisterCh0ctrFieldCh0ctrShift)
}

func (r *RegisterCh0ctrType) SetCh0ctr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh0ctrFieldCh0ctrMask)|(uint32(value)<<RegisterCh0ctrFieldCh0ctrShift))
}

// RegisterCh0ccType Counter compare values
type RegisterCh0ccType uint32

func (r *RegisterCh0ccType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh0ccType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh0ccType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh0ccType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh0ccType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh0ccFieldAShift = 0
	RegisterCh0ccFieldAMask  = 0xffff
)

func (r *RegisterCh0ccType) GetA() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh0ccFieldAMask) >> RegisterCh0ccFieldAShift)
}

func (r *RegisterCh0ccType) SetA(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh0ccFieldAMask)|(uint32(value)<<RegisterCh0ccFieldAShift))
}

const (
	RegisterCh0ccFieldBShift = 16
	RegisterCh0ccFieldBMask  = 0xffff0000
)

func (r *RegisterCh0ccType) GetB() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh0ccFieldBMask) >> RegisterCh0ccFieldBShift)
}

func (r *RegisterCh0ccType) SetB(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh0ccFieldBMask)|(uint32(value)<<RegisterCh0ccFieldBShift))
}

// RegisterCh0topType Counter wrap value
type RegisterCh0topType uint32

func (r *RegisterCh0topType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh0topType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh0topType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh0topType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh0topType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh0topFieldCh0topShift = 0
	RegisterCh0topFieldCh0topMask  = 0xffff
)

func (r *RegisterCh0topType) GetCh0top() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh0topFieldCh0topMask) >> RegisterCh0topFieldCh0topShift)
}

func (r *RegisterCh0topType) SetCh0top(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh0topFieldCh0topMask)|(uint32(value)<<RegisterCh0topFieldCh0topShift))
}

// RegisterCh1csrType Control and status register
type RegisterCh1csrType uint32

func (r *RegisterCh1csrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh1csrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCh1csrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCh1csrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)&^mask)
}

func (r *RegisterCh1csrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh1csrFieldEnShift = 0
	RegisterCh1csrFieldEnMask  = 0x1
)

// GetEn Enable the PWM channel.
func (r *RegisterCh1csrType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1csrFieldEnMask) != 0
}

// SetEn Enable the PWM channel.
func (r *RegisterCh1csrType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3e)|RegisterCh1csrFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3e)&^RegisterCh1csrFieldEnMask)
	}
}

const (
	RegisterCh1csrFieldPhcorrectShift = 1
	RegisterCh1csrFieldPhcorrectMask  = 0x2
)

// GetPhcorrect 1: Enable phase-correct modulation. 0: Trailing-edge
func (r *RegisterCh1csrType) GetPhcorrect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1csrFieldPhcorrectMask) != 0
}

// SetPhcorrect 1: Enable phase-correct modulation. 0: Trailing-edge
func (r *RegisterCh1csrType) SetPhcorrect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3d)|RegisterCh1csrFieldPhcorrectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3d)&^RegisterCh1csrFieldPhcorrectMask)
	}
}

const (
	RegisterCh1csrFieldAinvShift = 2
	RegisterCh1csrFieldAinvMask  = 0x4
)

// GetAinv Invert output A
func (r *RegisterCh1csrType) GetAinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1csrFieldAinvMask) != 0
}

// SetAinv Invert output A
func (r *RegisterCh1csrType) SetAinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3b)|RegisterCh1csrFieldAinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3b)&^RegisterCh1csrFieldAinvMask)
	}
}

const (
	RegisterCh1csrFieldBinvShift = 3
	RegisterCh1csrFieldBinvMask  = 0x8
)

// GetBinv Invert output B
func (r *RegisterCh1csrType) GetBinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1csrFieldBinvMask) != 0
}

// SetBinv Invert output B
func (r *RegisterCh1csrType) SetBinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x37)|RegisterCh1csrFieldBinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x37)&^RegisterCh1csrFieldBinvMask)
	}
}

type RegisterCh1csrFieldDivmodeEnumType uint8

const (
	// RegisterCh1csrFieldDivmodeEnumDiv Free-running counting at rate dictated by fractional divider
	RegisterCh1csrFieldDivmodeEnumDiv RegisterCh1csrFieldDivmodeEnumType = 0x0

	// RegisterCh1csrFieldDivmodeEnumLevel Fractional divider operation is gated by the PWM B pin.
	RegisterCh1csrFieldDivmodeEnumLevel RegisterCh1csrFieldDivmodeEnumType = 0x1

	// RegisterCh1csrFieldDivmodeEnumRise Counter advances with each rising edge of the PWM B pin.
	RegisterCh1csrFieldDivmodeEnumRise RegisterCh1csrFieldDivmodeEnumType = 0x2

	// RegisterCh1csrFieldDivmodeEnumFall Counter advances with each falling edge of the PWM B pin.
	RegisterCh1csrFieldDivmodeEnumFall RegisterCh1csrFieldDivmodeEnumType = 0x3

	RegisterCh1csrFieldDivmodeShift = 4
	RegisterCh1csrFieldDivmodeMask  = 0x30
)

func (r *RegisterCh1csrType) GetDivmode() RegisterCh1csrFieldDivmodeEnumType {
	return RegisterCh1csrFieldDivmodeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh1csrFieldDivmodeMask) >> RegisterCh1csrFieldDivmodeShift)
}

func (r *RegisterCh1csrType) SetDivmode(value RegisterCh1csrFieldDivmodeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf)|(uint32(value)<<RegisterCh1csrFieldDivmodeShift))
}

const (
	RegisterCh1csrFieldPhretShift = 6
	RegisterCh1csrFieldPhretMask  = 0x40
)

// GetPhret Retard the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running.
func (r *RegisterCh1csrType) GetPhret() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1csrFieldPhretMask) != 0
}

// SetPhret Retard the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running.
//
// SetPhret sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCh1csrType) SetPhret() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)|RegisterCh1csrFieldPhretMask)
}

const (
	RegisterCh1csrFieldPhadvShift = 7
	RegisterCh1csrFieldPhadvMask  = 0x80
)

// GetPhadv Advance the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running at less than full speed (div_int + div_frac / 16 > 1)
func (r *RegisterCh1csrType) GetPhadv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1csrFieldPhadvMask) != 0
}

// SetPhadv Advance the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running at less than full speed (div_int + div_frac / 16 > 1)
//
// SetPhadv sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCh1csrType) SetPhadv() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)|RegisterCh1csrFieldPhadvMask)
}

// RegisterCh1divType INT and FRAC form a fixed-point fractional number. Counting rate is system clock frequency divided by this number. Fractional division uses simple 1st-order sigma-delta.
type RegisterCh1divType uint32

func (r *RegisterCh1divType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh1divType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh1divType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh1divType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh1divType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh1divFieldFracShift = 0
	RegisterCh1divFieldFracMask  = 0xf
)

func (r *RegisterCh1divType) GetFrac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh1divFieldFracMask) >> RegisterCh1divFieldFracShift)
}

func (r *RegisterCh1divType) SetFrac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh1divFieldFracMask)|(uint32(value)<<RegisterCh1divFieldFracShift))
}

const (
	RegisterCh1divFieldIntShift = 4
	RegisterCh1divFieldIntMask  = 0xff0
)

func (r *RegisterCh1divType) GetInt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh1divFieldIntMask) >> RegisterCh1divFieldIntShift)
}

func (r *RegisterCh1divType) SetInt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh1divFieldIntMask)|(uint32(value)<<RegisterCh1divFieldIntShift))
}

// RegisterCh1ctrType Direct access to the PWM counter
type RegisterCh1ctrType uint32

func (r *RegisterCh1ctrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh1ctrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh1ctrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh1ctrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh1ctrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh1ctrFieldCh1ctrShift = 0
	RegisterCh1ctrFieldCh1ctrMask  = 0xffff
)

func (r *RegisterCh1ctrType) GetCh1ctr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh1ctrFieldCh1ctrMask) >> RegisterCh1ctrFieldCh1ctrShift)
}

func (r *RegisterCh1ctrType) SetCh1ctr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh1ctrFieldCh1ctrMask)|(uint32(value)<<RegisterCh1ctrFieldCh1ctrShift))
}

// RegisterCh1ccType Counter compare values
type RegisterCh1ccType uint32

func (r *RegisterCh1ccType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh1ccType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh1ccType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh1ccType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh1ccType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh1ccFieldAShift = 0
	RegisterCh1ccFieldAMask  = 0xffff
)

func (r *RegisterCh1ccType) GetA() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh1ccFieldAMask) >> RegisterCh1ccFieldAShift)
}

func (r *RegisterCh1ccType) SetA(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh1ccFieldAMask)|(uint32(value)<<RegisterCh1ccFieldAShift))
}

const (
	RegisterCh1ccFieldBShift = 16
	RegisterCh1ccFieldBMask  = 0xffff0000
)

func (r *RegisterCh1ccType) GetB() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh1ccFieldBMask) >> RegisterCh1ccFieldBShift)
}

func (r *RegisterCh1ccType) SetB(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh1ccFieldBMask)|(uint32(value)<<RegisterCh1ccFieldBShift))
}

// RegisterCh1topType Counter wrap value
type RegisterCh1topType uint32

func (r *RegisterCh1topType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh1topType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh1topType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh1topType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh1topType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh1topFieldCh1topShift = 0
	RegisterCh1topFieldCh1topMask  = 0xffff
)

func (r *RegisterCh1topType) GetCh1top() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh1topFieldCh1topMask) >> RegisterCh1topFieldCh1topShift)
}

func (r *RegisterCh1topType) SetCh1top(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh1topFieldCh1topMask)|(uint32(value)<<RegisterCh1topFieldCh1topShift))
}

// RegisterCh2csrType Control and status register
type RegisterCh2csrType uint32

func (r *RegisterCh2csrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh2csrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCh2csrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCh2csrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)&^mask)
}

func (r *RegisterCh2csrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh2csrFieldEnShift = 0
	RegisterCh2csrFieldEnMask  = 0x1
)

// GetEn Enable the PWM channel.
func (r *RegisterCh2csrType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2csrFieldEnMask) != 0
}

// SetEn Enable the PWM channel.
func (r *RegisterCh2csrType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3e)|RegisterCh2csrFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3e)&^RegisterCh2csrFieldEnMask)
	}
}

const (
	RegisterCh2csrFieldPhcorrectShift = 1
	RegisterCh2csrFieldPhcorrectMask  = 0x2
)

// GetPhcorrect 1: Enable phase-correct modulation. 0: Trailing-edge
func (r *RegisterCh2csrType) GetPhcorrect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2csrFieldPhcorrectMask) != 0
}

// SetPhcorrect 1: Enable phase-correct modulation. 0: Trailing-edge
func (r *RegisterCh2csrType) SetPhcorrect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3d)|RegisterCh2csrFieldPhcorrectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3d)&^RegisterCh2csrFieldPhcorrectMask)
	}
}

const (
	RegisterCh2csrFieldAinvShift = 2
	RegisterCh2csrFieldAinvMask  = 0x4
)

// GetAinv Invert output A
func (r *RegisterCh2csrType) GetAinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2csrFieldAinvMask) != 0
}

// SetAinv Invert output A
func (r *RegisterCh2csrType) SetAinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3b)|RegisterCh2csrFieldAinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3b)&^RegisterCh2csrFieldAinvMask)
	}
}

const (
	RegisterCh2csrFieldBinvShift = 3
	RegisterCh2csrFieldBinvMask  = 0x8
)

// GetBinv Invert output B
func (r *RegisterCh2csrType) GetBinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2csrFieldBinvMask) != 0
}

// SetBinv Invert output B
func (r *RegisterCh2csrType) SetBinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x37)|RegisterCh2csrFieldBinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x37)&^RegisterCh2csrFieldBinvMask)
	}
}

type RegisterCh2csrFieldDivmodeEnumType uint8

const (
	// RegisterCh2csrFieldDivmodeEnumDiv Free-running counting at rate dictated by fractional divider
	RegisterCh2csrFieldDivmodeEnumDiv RegisterCh2csrFieldDivmodeEnumType = 0x0

	// RegisterCh2csrFieldDivmodeEnumLevel Fractional divider operation is gated by the PWM B pin.
	RegisterCh2csrFieldDivmodeEnumLevel RegisterCh2csrFieldDivmodeEnumType = 0x1

	// RegisterCh2csrFieldDivmodeEnumRise Counter advances with each rising edge of the PWM B pin.
	RegisterCh2csrFieldDivmodeEnumRise RegisterCh2csrFieldDivmodeEnumType = 0x2

	// RegisterCh2csrFieldDivmodeEnumFall Counter advances with each falling edge of the PWM B pin.
	RegisterCh2csrFieldDivmodeEnumFall RegisterCh2csrFieldDivmodeEnumType = 0x3

	RegisterCh2csrFieldDivmodeShift = 4
	RegisterCh2csrFieldDivmodeMask  = 0x30
)

func (r *RegisterCh2csrType) GetDivmode() RegisterCh2csrFieldDivmodeEnumType {
	return RegisterCh2csrFieldDivmodeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh2csrFieldDivmodeMask) >> RegisterCh2csrFieldDivmodeShift)
}

func (r *RegisterCh2csrType) SetDivmode(value RegisterCh2csrFieldDivmodeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf)|(uint32(value)<<RegisterCh2csrFieldDivmodeShift))
}

const (
	RegisterCh2csrFieldPhretShift = 6
	RegisterCh2csrFieldPhretMask  = 0x40
)

// GetPhret Retard the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running.
func (r *RegisterCh2csrType) GetPhret() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2csrFieldPhretMask) != 0
}

// SetPhret Retard the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running.
//
// SetPhret sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCh2csrType) SetPhret() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)|RegisterCh2csrFieldPhretMask)
}

const (
	RegisterCh2csrFieldPhadvShift = 7
	RegisterCh2csrFieldPhadvMask  = 0x80
)

// GetPhadv Advance the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running at less than full speed (div_int + div_frac / 16 > 1)
func (r *RegisterCh2csrType) GetPhadv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2csrFieldPhadvMask) != 0
}

// SetPhadv Advance the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running at less than full speed (div_int + div_frac / 16 > 1)
//
// SetPhadv sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCh2csrType) SetPhadv() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)|RegisterCh2csrFieldPhadvMask)
}

// RegisterCh2divType INT and FRAC form a fixed-point fractional number. Counting rate is system clock frequency divided by this number. Fractional division uses simple 1st-order sigma-delta.
type RegisterCh2divType uint32

func (r *RegisterCh2divType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh2divType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh2divType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh2divType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh2divType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh2divFieldFracShift = 0
	RegisterCh2divFieldFracMask  = 0xf
)

func (r *RegisterCh2divType) GetFrac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh2divFieldFracMask) >> RegisterCh2divFieldFracShift)
}

func (r *RegisterCh2divType) SetFrac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh2divFieldFracMask)|(uint32(value)<<RegisterCh2divFieldFracShift))
}

const (
	RegisterCh2divFieldIntShift = 4
	RegisterCh2divFieldIntMask  = 0xff0
)

func (r *RegisterCh2divType) GetInt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh2divFieldIntMask) >> RegisterCh2divFieldIntShift)
}

func (r *RegisterCh2divType) SetInt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh2divFieldIntMask)|(uint32(value)<<RegisterCh2divFieldIntShift))
}

// RegisterCh2ctrType Direct access to the PWM counter
type RegisterCh2ctrType uint32

func (r *RegisterCh2ctrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh2ctrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh2ctrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh2ctrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh2ctrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh2ctrFieldCh2ctrShift = 0
	RegisterCh2ctrFieldCh2ctrMask  = 0xffff
)

func (r *RegisterCh2ctrType) GetCh2ctr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh2ctrFieldCh2ctrMask) >> RegisterCh2ctrFieldCh2ctrShift)
}

func (r *RegisterCh2ctrType) SetCh2ctr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh2ctrFieldCh2ctrMask)|(uint32(value)<<RegisterCh2ctrFieldCh2ctrShift))
}

// RegisterCh2ccType Counter compare values
type RegisterCh2ccType uint32

func (r *RegisterCh2ccType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh2ccType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh2ccType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh2ccType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh2ccType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh2ccFieldAShift = 0
	RegisterCh2ccFieldAMask  = 0xffff
)

func (r *RegisterCh2ccType) GetA() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh2ccFieldAMask) >> RegisterCh2ccFieldAShift)
}

func (r *RegisterCh2ccType) SetA(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh2ccFieldAMask)|(uint32(value)<<RegisterCh2ccFieldAShift))
}

const (
	RegisterCh2ccFieldBShift = 16
	RegisterCh2ccFieldBMask  = 0xffff0000
)

func (r *RegisterCh2ccType) GetB() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh2ccFieldBMask) >> RegisterCh2ccFieldBShift)
}

func (r *RegisterCh2ccType) SetB(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh2ccFieldBMask)|(uint32(value)<<RegisterCh2ccFieldBShift))
}

// RegisterCh2topType Counter wrap value
type RegisterCh2topType uint32

func (r *RegisterCh2topType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh2topType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh2topType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh2topType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh2topType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh2topFieldCh2topShift = 0
	RegisterCh2topFieldCh2topMask  = 0xffff
)

func (r *RegisterCh2topType) GetCh2top() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh2topFieldCh2topMask) >> RegisterCh2topFieldCh2topShift)
}

func (r *RegisterCh2topType) SetCh2top(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh2topFieldCh2topMask)|(uint32(value)<<RegisterCh2topFieldCh2topShift))
}

// RegisterCh3csrType Control and status register
type RegisterCh3csrType uint32

func (r *RegisterCh3csrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh3csrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCh3csrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCh3csrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)&^mask)
}

func (r *RegisterCh3csrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh3csrFieldEnShift = 0
	RegisterCh3csrFieldEnMask  = 0x1
)

// GetEn Enable the PWM channel.
func (r *RegisterCh3csrType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3csrFieldEnMask) != 0
}

// SetEn Enable the PWM channel.
func (r *RegisterCh3csrType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3e)|RegisterCh3csrFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3e)&^RegisterCh3csrFieldEnMask)
	}
}

const (
	RegisterCh3csrFieldPhcorrectShift = 1
	RegisterCh3csrFieldPhcorrectMask  = 0x2
)

// GetPhcorrect 1: Enable phase-correct modulation. 0: Trailing-edge
func (r *RegisterCh3csrType) GetPhcorrect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3csrFieldPhcorrectMask) != 0
}

// SetPhcorrect 1: Enable phase-correct modulation. 0: Trailing-edge
func (r *RegisterCh3csrType) SetPhcorrect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3d)|RegisterCh3csrFieldPhcorrectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3d)&^RegisterCh3csrFieldPhcorrectMask)
	}
}

const (
	RegisterCh3csrFieldAinvShift = 2
	RegisterCh3csrFieldAinvMask  = 0x4
)

// GetAinv Invert output A
func (r *RegisterCh3csrType) GetAinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3csrFieldAinvMask) != 0
}

// SetAinv Invert output A
func (r *RegisterCh3csrType) SetAinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3b)|RegisterCh3csrFieldAinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3b)&^RegisterCh3csrFieldAinvMask)
	}
}

const (
	RegisterCh3csrFieldBinvShift = 3
	RegisterCh3csrFieldBinvMask  = 0x8
)

// GetBinv Invert output B
func (r *RegisterCh3csrType) GetBinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3csrFieldBinvMask) != 0
}

// SetBinv Invert output B
func (r *RegisterCh3csrType) SetBinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x37)|RegisterCh3csrFieldBinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x37)&^RegisterCh3csrFieldBinvMask)
	}
}

type RegisterCh3csrFieldDivmodeEnumType uint8

const (
	// RegisterCh3csrFieldDivmodeEnumDiv Free-running counting at rate dictated by fractional divider
	RegisterCh3csrFieldDivmodeEnumDiv RegisterCh3csrFieldDivmodeEnumType = 0x0

	// RegisterCh3csrFieldDivmodeEnumLevel Fractional divider operation is gated by the PWM B pin.
	RegisterCh3csrFieldDivmodeEnumLevel RegisterCh3csrFieldDivmodeEnumType = 0x1

	// RegisterCh3csrFieldDivmodeEnumRise Counter advances with each rising edge of the PWM B pin.
	RegisterCh3csrFieldDivmodeEnumRise RegisterCh3csrFieldDivmodeEnumType = 0x2

	// RegisterCh3csrFieldDivmodeEnumFall Counter advances with each falling edge of the PWM B pin.
	RegisterCh3csrFieldDivmodeEnumFall RegisterCh3csrFieldDivmodeEnumType = 0x3

	RegisterCh3csrFieldDivmodeShift = 4
	RegisterCh3csrFieldDivmodeMask  = 0x30
)

func (r *RegisterCh3csrType) GetDivmode() RegisterCh3csrFieldDivmodeEnumType {
	return RegisterCh3csrFieldDivmodeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh3csrFieldDivmodeMask) >> RegisterCh3csrFieldDivmodeShift)
}

func (r *RegisterCh3csrType) SetDivmode(value RegisterCh3csrFieldDivmodeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf)|(uint32(value)<<RegisterCh3csrFieldDivmodeShift))
}

const (
	RegisterCh3csrFieldPhretShift = 6
	RegisterCh3csrFieldPhretMask  = 0x40
)

// GetPhret Retard the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running.
func (r *RegisterCh3csrType) GetPhret() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3csrFieldPhretMask) != 0
}

// SetPhret Retard the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running.
//
// SetPhret sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCh3csrType) SetPhret() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)|RegisterCh3csrFieldPhretMask)
}

const (
	RegisterCh3csrFieldPhadvShift = 7
	RegisterCh3csrFieldPhadvMask  = 0x80
)

// GetPhadv Advance the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running at less than full speed (div_int + div_frac / 16 > 1)
func (r *RegisterCh3csrType) GetPhadv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3csrFieldPhadvMask) != 0
}

// SetPhadv Advance the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running at less than full speed (div_int + div_frac / 16 > 1)
//
// SetPhadv sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCh3csrType) SetPhadv() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)|RegisterCh3csrFieldPhadvMask)
}

// RegisterCh3divType INT and FRAC form a fixed-point fractional number. Counting rate is system clock frequency divided by this number. Fractional division uses simple 1st-order sigma-delta.
type RegisterCh3divType uint32

func (r *RegisterCh3divType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh3divType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh3divType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh3divType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh3divType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh3divFieldFracShift = 0
	RegisterCh3divFieldFracMask  = 0xf
)

func (r *RegisterCh3divType) GetFrac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh3divFieldFracMask) >> RegisterCh3divFieldFracShift)
}

func (r *RegisterCh3divType) SetFrac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh3divFieldFracMask)|(uint32(value)<<RegisterCh3divFieldFracShift))
}

const (
	RegisterCh3divFieldIntShift = 4
	RegisterCh3divFieldIntMask  = 0xff0
)

func (r *RegisterCh3divType) GetInt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh3divFieldIntMask) >> RegisterCh3divFieldIntShift)
}

func (r *RegisterCh3divType) SetInt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh3divFieldIntMask)|(uint32(value)<<RegisterCh3divFieldIntShift))
}

// RegisterCh3ctrType Direct access to the PWM counter
type RegisterCh3ctrType uint32

func (r *RegisterCh3ctrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh3ctrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh3ctrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh3ctrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh3ctrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh3ctrFieldCh3ctrShift = 0
	RegisterCh3ctrFieldCh3ctrMask  = 0xffff
)

func (r *RegisterCh3ctrType) GetCh3ctr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh3ctrFieldCh3ctrMask) >> RegisterCh3ctrFieldCh3ctrShift)
}

func (r *RegisterCh3ctrType) SetCh3ctr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh3ctrFieldCh3ctrMask)|(uint32(value)<<RegisterCh3ctrFieldCh3ctrShift))
}

// RegisterCh3ccType Counter compare values
type RegisterCh3ccType uint32

func (r *RegisterCh3ccType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh3ccType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh3ccType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh3ccType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh3ccType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh3ccFieldAShift = 0
	RegisterCh3ccFieldAMask  = 0xffff
)

func (r *RegisterCh3ccType) GetA() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh3ccFieldAMask) >> RegisterCh3ccFieldAShift)
}

func (r *RegisterCh3ccType) SetA(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh3ccFieldAMask)|(uint32(value)<<RegisterCh3ccFieldAShift))
}

const (
	RegisterCh3ccFieldBShift = 16
	RegisterCh3ccFieldBMask  = 0xffff0000
)

func (r *RegisterCh3ccType) GetB() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh3ccFieldBMask) >> RegisterCh3ccFieldBShift)
}

func (r *RegisterCh3ccType) SetB(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh3ccFieldBMask)|(uint32(value)<<RegisterCh3ccFieldBShift))
}

// RegisterCh3topType Counter wrap value
type RegisterCh3topType uint32

func (r *RegisterCh3topType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh3topType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh3topType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh3topType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh3topType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh3topFieldCh3topShift = 0
	RegisterCh3topFieldCh3topMask  = 0xffff
)

func (r *RegisterCh3topType) GetCh3top() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh3topFieldCh3topMask) >> RegisterCh3topFieldCh3topShift)
}

func (r *RegisterCh3topType) SetCh3top(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh3topFieldCh3topMask)|(uint32(value)<<RegisterCh3topFieldCh3topShift))
}

// RegisterCh4csrType Control and status register
type RegisterCh4csrType uint32

func (r *RegisterCh4csrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh4csrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCh4csrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCh4csrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)&^mask)
}

func (r *RegisterCh4csrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh4csrFieldEnShift = 0
	RegisterCh4csrFieldEnMask  = 0x1
)

// GetEn Enable the PWM channel.
func (r *RegisterCh4csrType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh4csrFieldEnMask) != 0
}

// SetEn Enable the PWM channel.
func (r *RegisterCh4csrType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3e)|RegisterCh4csrFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3e)&^RegisterCh4csrFieldEnMask)
	}
}

const (
	RegisterCh4csrFieldPhcorrectShift = 1
	RegisterCh4csrFieldPhcorrectMask  = 0x2
)

// GetPhcorrect 1: Enable phase-correct modulation. 0: Trailing-edge
func (r *RegisterCh4csrType) GetPhcorrect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh4csrFieldPhcorrectMask) != 0
}

// SetPhcorrect 1: Enable phase-correct modulation. 0: Trailing-edge
func (r *RegisterCh4csrType) SetPhcorrect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3d)|RegisterCh4csrFieldPhcorrectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3d)&^RegisterCh4csrFieldPhcorrectMask)
	}
}

const (
	RegisterCh4csrFieldAinvShift = 2
	RegisterCh4csrFieldAinvMask  = 0x4
)

// GetAinv Invert output A
func (r *RegisterCh4csrType) GetAinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh4csrFieldAinvMask) != 0
}

// SetAinv Invert output A
func (r *RegisterCh4csrType) SetAinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3b)|RegisterCh4csrFieldAinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3b)&^RegisterCh4csrFieldAinvMask)
	}
}

const (
	RegisterCh4csrFieldBinvShift = 3
	RegisterCh4csrFieldBinvMask  = 0x8
)

// GetBinv Invert output B
func (r *RegisterCh4csrType) GetBinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh4csrFieldBinvMask) != 0
}

// SetBinv Invert output B
func (r *RegisterCh4csrType) SetBinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x37)|RegisterCh4csrFieldBinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x37)&^RegisterCh4csrFieldBinvMask)
	}
}

type RegisterCh4csrFieldDivmodeEnumType uint8

const (
	// RegisterCh4csrFieldDivmodeEnumDiv Free-running counting at rate dictated by fractional divider
	RegisterCh4csrFieldDivmodeEnumDiv RegisterCh4csrFieldDivmodeEnumType = 0x0

	// RegisterCh4csrFieldDivmodeEnumLevel Fractional divider operation is gated by the PWM B pin.
	RegisterCh4csrFieldDivmodeEnumLevel RegisterCh4csrFieldDivmodeEnumType = 0x1

	// RegisterCh4csrFieldDivmodeEnumRise Counter advances with each rising edge of the PWM B pin.
	RegisterCh4csrFieldDivmodeEnumRise RegisterCh4csrFieldDivmodeEnumType = 0x2

	// RegisterCh4csrFieldDivmodeEnumFall Counter advances with each falling edge of the PWM B pin.
	RegisterCh4csrFieldDivmodeEnumFall RegisterCh4csrFieldDivmodeEnumType = 0x3

	RegisterCh4csrFieldDivmodeShift = 4
	RegisterCh4csrFieldDivmodeMask  = 0x30
)

func (r *RegisterCh4csrType) GetDivmode() RegisterCh4csrFieldDivmodeEnumType {
	return RegisterCh4csrFieldDivmodeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh4csrFieldDivmodeMask) >> RegisterCh4csrFieldDivmodeShift)
}

func (r *RegisterCh4csrType) SetDivmode(value RegisterCh4csrFieldDivmodeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf)|(uint32(value)<<RegisterCh4csrFieldDivmodeShift))
}

const (
	RegisterCh4csrFieldPhretShift = 6
	RegisterCh4csrFieldPhretMask  = 0x40
)

// GetPhret Retard the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running.
func (r *RegisterCh4csrType) GetPhret() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh4csrFieldPhretMask) != 0
}

// SetPhret Retard the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running.
//
// SetPhret sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCh4csrType) SetPhret() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)|RegisterCh4csrFieldPhretMask)
}

const (
	RegisterCh4csrFieldPhadvShift = 7
	RegisterCh4csrFieldPhadvMask  = 0x80
)

// GetPhadv Advance the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running at less than full speed (div_int + div_frac / 16 > 1)
func (r *RegisterCh4csrType) GetPhadv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh4csrFieldPhadvMask) != 0
}

// SetPhadv Advance the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running at less than full speed (div_int + div_frac / 16 > 1)
//
// SetPhadv sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCh4csrType) SetPhadv() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)|RegisterCh4csrFieldPhadvMask)
}

// RegisterCh4divType INT and FRAC form a fixed-point fractional number. Counting rate is system clock frequency divided by this number. Fractional division uses simple 1st-order sigma-delta.
type RegisterCh4divType uint32

func (r *RegisterCh4divType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh4divType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh4divType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh4divType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh4divType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh4divFieldFracShift = 0
	RegisterCh4divFieldFracMask  = 0xf
)

func (r *RegisterCh4divType) GetFrac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh4divFieldFracMask) >> RegisterCh4divFieldFracShift)
}

func (r *RegisterCh4divType) SetFrac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh4divFieldFracMask)|(uint32(value)<<RegisterCh4divFieldFracShift))
}

const (
	RegisterCh4divFieldIntShift = 4
	RegisterCh4divFieldIntMask  = 0xff0
)

func (r *RegisterCh4divType) GetInt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh4divFieldIntMask) >> RegisterCh4divFieldIntShift)
}

func (r *RegisterCh4divType) SetInt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh4divFieldIntMask)|(uint32(value)<<RegisterCh4divFieldIntShift))
}

// RegisterCh4ctrType Direct access to the PWM counter
type RegisterCh4ctrType uint32

func (r *RegisterCh4ctrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh4ctrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh4ctrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh4ctrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh4ctrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh4ctrFieldCh4ctrShift = 0
	RegisterCh4ctrFieldCh4ctrMask  = 0xffff
)

func (r *RegisterCh4ctrType) GetCh4ctr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh4ctrFieldCh4ctrMask) >> RegisterCh4ctrFieldCh4ctrShift)
}

func (r *RegisterCh4ctrType) SetCh4ctr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh4ctrFieldCh4ctrMask)|(uint32(value)<<RegisterCh4ctrFieldCh4ctrShift))
}

// RegisterCh4ccType Counter compare values
type RegisterCh4ccType uint32

func (r *RegisterCh4ccType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh4ccType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh4ccType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh4ccType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh4ccType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh4ccFieldAShift = 0
	RegisterCh4ccFieldAMask  = 0xffff
)

func (r *RegisterCh4ccType) GetA() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh4ccFieldAMask) >> RegisterCh4ccFieldAShift)
}

func (r *RegisterCh4ccType) SetA(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh4ccFieldAMask)|(uint32(value)<<RegisterCh4ccFieldAShift))
}

const (
	RegisterCh4ccFieldBShift = 16
	RegisterCh4ccFieldBMask  = 0xffff0000
)

func (r *RegisterCh4ccType) GetB() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh4ccFieldBMask) >> RegisterCh4ccFieldBShift)
}

func (r *RegisterCh4ccType) SetB(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh4ccFieldBMask)|(uint32(value)<<RegisterCh4ccFieldBShift))
}

// RegisterCh4topType Counter wrap value
type RegisterCh4topType uint32

func (r *RegisterCh4topType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh4topType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh4topType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh4topType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh4topType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh4topFieldCh4topShift = 0
	RegisterCh4topFieldCh4topMask  = 0xffff
)

func (r *RegisterCh4topType) GetCh4top() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh4topFieldCh4topMask) >> RegisterCh4topFieldCh4topShift)
}

func (r *RegisterCh4topType) SetCh4top(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh4topFieldCh4topMask)|(uint32(value)<<RegisterCh4topFieldCh4topShift))
}

// RegisterCh5csrType Control and status register
type RegisterCh5csrType uint32

func (r *RegisterCh5csrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh5csrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCh5csrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCh5csrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)&^mask)
}

func (r *RegisterCh5csrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh5csrFieldEnShift = 0
	RegisterCh5csrFieldEnMask  = 0x1
)

// GetEn Enable the PWM channel.
func (r *RegisterCh5csrType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh5csrFieldEnMask) != 0
}

// SetEn Enable the PWM channel.
func (r *RegisterCh5csrType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3e)|RegisterCh5csrFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3e)&^RegisterCh5csrFieldEnMask)
	}
}

const (
	RegisterCh5csrFieldPhcorrectShift = 1
	RegisterCh5csrFieldPhcorrectMask  = 0x2
)

// GetPhcorrect 1: Enable phase-correct modulation. 0: Trailing-edge
func (r *RegisterCh5csrType) GetPhcorrect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh5csrFieldPhcorrectMask) != 0
}

// SetPhcorrect 1: Enable phase-correct modulation. 0: Trailing-edge
func (r *RegisterCh5csrType) SetPhcorrect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3d)|RegisterCh5csrFieldPhcorrectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3d)&^RegisterCh5csrFieldPhcorrectMask)
	}
}

const (
	RegisterCh5csrFieldAinvShift = 2
	RegisterCh5csrFieldAinvMask  = 0x4
)

// GetAinv Invert output A
func (r *RegisterCh5csrType) GetAinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh5csrFieldAinvMask) != 0
}

// SetAinv Invert output A
func (r *RegisterCh5csrType) SetAinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3b)|RegisterCh5csrFieldAinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3b)&^RegisterCh5csrFieldAinvMask)
	}
}

const (
	RegisterCh5csrFieldBinvShift = 3
	RegisterCh5csrFieldBinvMask  = 0x8
)

// GetBinv Invert output B
func (r *RegisterCh5csrType) GetBinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh5csrFieldBinvMask) != 0
}

// SetBinv Invert output B
func (r *RegisterCh5csrType) SetBinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x37)|RegisterCh5csrFieldBinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x37)&^RegisterCh5csrFieldBinvMask)
	}
}

type RegisterCh5csrFieldDivmodeEnumType uint8

const (
	// RegisterCh5csrFieldDivmodeEnumDiv Free-running counting at rate dictated by fractional divider
	RegisterCh5csrFieldDivmodeEnumDiv RegisterCh5csrFieldDivmodeEnumType = 0x0

	// RegisterCh5csrFieldDivmodeEnumLevel Fractional divider operation is gated by the PWM B pin.
	RegisterCh5csrFieldDivmodeEnumLevel RegisterCh5csrFieldDivmodeEnumType = 0x1

	// RegisterCh5csrFieldDivmodeEnumRise Counter advances with each rising edge of the PWM B pin.
	RegisterCh5csrFieldDivmodeEnumRise RegisterCh5csrFieldDivmodeEnumType = 0x2

	// RegisterCh5csrFieldDivmodeEnumFall Counter advances with each falling edge of the PWM B pin.
	RegisterCh5csrFieldDivmodeEnumFall RegisterCh5csrFieldDivmodeEnumType = 0x3

	RegisterCh5csrFieldDivmodeShift = 4
	RegisterCh5csrFieldDivmodeMask  = 0x30
)

func (r *RegisterCh5csrType) GetDivmode() RegisterCh5csrFieldDivmodeEnumType {
	return RegisterCh5csrFieldDivmodeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh5csrFieldDivmodeMask) >> RegisterCh5csrFieldDivmodeShift)
}

func (r *RegisterCh5csrType) SetDivmode(value RegisterCh5csrFieldDivmodeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf)|(uint32(value)<<RegisterCh5csrFieldDivmodeShift))
}

const (
	RegisterCh5csrFieldPhretShift = 6
	RegisterCh5csrFieldPhretMask  = 0x40
)

// GetPhret Retard the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running.
func (r *RegisterCh5csrType) GetPhret() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh5csrFieldPhretMask) != 0
}

// SetPhret Retard the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running.
//
// SetPhret sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCh5csrType) SetPhret() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)|RegisterCh5csrFieldPhretMask)
}

const (
	RegisterCh5csrFieldPhadvShift = 7
	RegisterCh5csrFieldPhadvMask  = 0x80
)

// GetPhadv Advance the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running at less than full speed (div_int + div_frac / 16 > 1)
func (r *RegisterCh5csrType) GetPhadv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh5csrFieldPhadvMask) != 0
}

// SetPhadv Advance the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running at less than full speed (div_int + div_frac / 16 > 1)
//
// SetPhadv sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCh5csrType) SetPhadv() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)|RegisterCh5csrFieldPhadvMask)
}

// RegisterCh5divType INT and FRAC form a fixed-point fractional number. Counting rate is system clock frequency divided by this number. Fractional division uses simple 1st-order sigma-delta.
type RegisterCh5divType uint32

func (r *RegisterCh5divType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh5divType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh5divType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh5divType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh5divType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh5divFieldFracShift = 0
	RegisterCh5divFieldFracMask  = 0xf
)

func (r *RegisterCh5divType) GetFrac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh5divFieldFracMask) >> RegisterCh5divFieldFracShift)
}

func (r *RegisterCh5divType) SetFrac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh5divFieldFracMask)|(uint32(value)<<RegisterCh5divFieldFracShift))
}

const (
	RegisterCh5divFieldIntShift = 4
	RegisterCh5divFieldIntMask  = 0xff0
)

func (r *RegisterCh5divType) GetInt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh5divFieldIntMask) >> RegisterCh5divFieldIntShift)
}

func (r *RegisterCh5divType) SetInt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh5divFieldIntMask)|(uint32(value)<<RegisterCh5divFieldIntShift))
}

// RegisterCh5ctrType Direct access to the PWM counter
type RegisterCh5ctrType uint32

func (r *RegisterCh5ctrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh5ctrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh5ctrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh5ctrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh5ctrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh5ctrFieldCh5ctrShift = 0
	RegisterCh5ctrFieldCh5ctrMask  = 0xffff
)

func (r *RegisterCh5ctrType) GetCh5ctr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh5ctrFieldCh5ctrMask) >> RegisterCh5ctrFieldCh5ctrShift)
}

func (r *RegisterCh5ctrType) SetCh5ctr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh5ctrFieldCh5ctrMask)|(uint32(value)<<RegisterCh5ctrFieldCh5ctrShift))
}

// RegisterCh5ccType Counter compare values
type RegisterCh5ccType uint32

func (r *RegisterCh5ccType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh5ccType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh5ccType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh5ccType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh5ccType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh5ccFieldAShift = 0
	RegisterCh5ccFieldAMask  = 0xffff
)

func (r *RegisterCh5ccType) GetA() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh5ccFieldAMask) >> RegisterCh5ccFieldAShift)
}

func (r *RegisterCh5ccType) SetA(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh5ccFieldAMask)|(uint32(value)<<RegisterCh5ccFieldAShift))
}

const (
	RegisterCh5ccFieldBShift = 16
	RegisterCh5ccFieldBMask  = 0xffff0000
)

func (r *RegisterCh5ccType) GetB() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh5ccFieldBMask) >> RegisterCh5ccFieldBShift)
}

func (r *RegisterCh5ccType) SetB(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh5ccFieldBMask)|(uint32(value)<<RegisterCh5ccFieldBShift))
}

// RegisterCh5topType Counter wrap value
type RegisterCh5topType uint32

func (r *RegisterCh5topType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh5topType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh5topType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh5topType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh5topType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh5topFieldCh5topShift = 0
	RegisterCh5topFieldCh5topMask  = 0xffff
)

func (r *RegisterCh5topType) GetCh5top() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh5topFieldCh5topMask) >> RegisterCh5topFieldCh5topShift)
}

func (r *RegisterCh5topType) SetCh5top(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh5topFieldCh5topMask)|(uint32(value)<<RegisterCh5topFieldCh5topShift))
}

// RegisterCh6csrType Control and status register
type RegisterCh6csrType uint32

func (r *RegisterCh6csrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh6csrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCh6csrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCh6csrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)&^mask)
}

func (r *RegisterCh6csrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh6csrFieldEnShift = 0
	RegisterCh6csrFieldEnMask  = 0x1
)

// GetEn Enable the PWM channel.
func (r *RegisterCh6csrType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh6csrFieldEnMask) != 0
}

// SetEn Enable the PWM channel.
func (r *RegisterCh6csrType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3e)|RegisterCh6csrFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3e)&^RegisterCh6csrFieldEnMask)
	}
}

const (
	RegisterCh6csrFieldPhcorrectShift = 1
	RegisterCh6csrFieldPhcorrectMask  = 0x2
)

// GetPhcorrect 1: Enable phase-correct modulation. 0: Trailing-edge
func (r *RegisterCh6csrType) GetPhcorrect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh6csrFieldPhcorrectMask) != 0
}

// SetPhcorrect 1: Enable phase-correct modulation. 0: Trailing-edge
func (r *RegisterCh6csrType) SetPhcorrect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3d)|RegisterCh6csrFieldPhcorrectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3d)&^RegisterCh6csrFieldPhcorrectMask)
	}
}

const (
	RegisterCh6csrFieldAinvShift = 2
	RegisterCh6csrFieldAinvMask  = 0x4
)

// GetAinv Invert output A
func (r *RegisterCh6csrType) GetAinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh6csrFieldAinvMask) != 0
}

// SetAinv Invert output A
func (r *RegisterCh6csrType) SetAinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3b)|RegisterCh6csrFieldAinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3b)&^RegisterCh6csrFieldAinvMask)
	}
}

const (
	RegisterCh6csrFieldBinvShift = 3
	RegisterCh6csrFieldBinvMask  = 0x8
)

// GetBinv Invert output B
func (r *RegisterCh6csrType) GetBinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh6csrFieldBinvMask) != 0
}

// SetBinv Invert output B
func (r *RegisterCh6csrType) SetBinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x37)|RegisterCh6csrFieldBinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x37)&^RegisterCh6csrFieldBinvMask)
	}
}

type RegisterCh6csrFieldDivmodeEnumType uint8

const (
	// RegisterCh6csrFieldDivmodeEnumDiv Free-running counting at rate dictated by fractional divider
	RegisterCh6csrFieldDivmodeEnumDiv RegisterCh6csrFieldDivmodeEnumType = 0x0

	// RegisterCh6csrFieldDivmodeEnumLevel Fractional divider operation is gated by the PWM B pin.
	RegisterCh6csrFieldDivmodeEnumLevel RegisterCh6csrFieldDivmodeEnumType = 0x1

	// RegisterCh6csrFieldDivmodeEnumRise Counter advances with each rising edge of the PWM B pin.
	RegisterCh6csrFieldDivmodeEnumRise RegisterCh6csrFieldDivmodeEnumType = 0x2

	// RegisterCh6csrFieldDivmodeEnumFall Counter advances with each falling edge of the PWM B pin.
	RegisterCh6csrFieldDivmodeEnumFall RegisterCh6csrFieldDivmodeEnumType = 0x3

	RegisterCh6csrFieldDivmodeShift = 4
	RegisterCh6csrFieldDivmodeMask  = 0x30
)

func (r *RegisterCh6csrType) GetDivmode() RegisterCh6csrFieldDivmodeEnumType {
	return RegisterCh6csrFieldDivmodeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh6csrFieldDivmodeMask) >> RegisterCh6csrFieldDivmodeShift)
}

func (r *RegisterCh6csrType) SetDivmode(value RegisterCh6csrFieldDivmodeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf)|(uint32(value)<<RegisterCh6csrFieldDivmodeShift))
}

const (
	RegisterCh6csrFieldPhretShift = 6
	RegisterCh6csrFieldPhretMask  = 0x40
)

// GetPhret Retard the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running.
func (r *RegisterCh6csrType) GetPhret() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh6csrFieldPhretMask) != 0
}

// SetPhret Retard the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running.
//
// SetPhret sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCh6csrType) SetPhret() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)|RegisterCh6csrFieldPhretMask)
}

const (
	RegisterCh6csrFieldPhadvShift = 7
	RegisterCh6csrFieldPhadvMask  = 0x80
)

// GetPhadv Advance the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running at less than full speed (div_int + div_frac / 16 > 1)
func (r *RegisterCh6csrType) GetPhadv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh6csrFieldPhadvMask) != 0
}

// SetPhadv Advance the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running at less than full speed (div_int + div_frac / 16 > 1)
//
// SetPhadv sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCh6csrType) SetPhadv() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)|RegisterCh6csrFieldPhadvMask)
}

// RegisterCh6divType INT and FRAC form a fixed-point fractional number. Counting rate is system clock frequency divided by this number. Fractional division uses simple 1st-order sigma-delta.
type RegisterCh6divType uint32

func (r *RegisterCh6divType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh6divType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh6divType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh6divType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh6divType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh6divFieldFracShift = 0
	RegisterCh6divFieldFracMask  = 0xf
)

func (r *RegisterCh6divType) GetFrac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh6divFieldFracMask) >> RegisterCh6divFieldFracShift)
}

func (r *RegisterCh6divType) SetFrac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh6divFieldFracMask)|(uint32(value)<<RegisterCh6divFieldFracShift))
}

const (
	RegisterCh6divFieldIntShift = 4
	RegisterCh6divFieldIntMask  = 0xff0
)

func (r *RegisterCh6divType) GetInt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh6divFieldIntMask) >> RegisterCh6divFieldIntShift)
}

func (r *RegisterCh6divType) SetInt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh6divFieldIntMask)|(uint32(value)<<RegisterCh6divFieldIntShift))
}

// RegisterCh6ctrType Direct access to the PWM counter
type RegisterCh6ctrType uint32

func (r *RegisterCh6ctrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh6ctrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh6ctrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh6ctrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh6ctrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh6ctrFieldCh6ctrShift = 0
	RegisterCh6ctrFieldCh6ctrMask  = 0xffff
)

func (r *RegisterCh6ctrType) GetCh6ctr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh6ctrFieldCh6ctrMask) >> RegisterCh6ctrFieldCh6ctrShift)
}

func (r *RegisterCh6ctrType) SetCh6ctr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh6ctrFieldCh6ctrMask)|(uint32(value)<<RegisterCh6ctrFieldCh6ctrShift))
}

// RegisterCh6ccType Counter compare values
type RegisterCh6ccType uint32

func (r *RegisterCh6ccType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh6ccType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh6ccType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh6ccType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh6ccType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh6ccFieldAShift = 0
	RegisterCh6ccFieldAMask  = 0xffff
)

func (r *RegisterCh6ccType) GetA() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh6ccFieldAMask) >> RegisterCh6ccFieldAShift)
}

func (r *RegisterCh6ccType) SetA(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh6ccFieldAMask)|(uint32(value)<<RegisterCh6ccFieldAShift))
}

const (
	RegisterCh6ccFieldBShift = 16
	RegisterCh6ccFieldBMask  = 0xffff0000
)

func (r *RegisterCh6ccType) GetB() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh6ccFieldBMask) >> RegisterCh6ccFieldBShift)
}

func (r *RegisterCh6ccType) SetB(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh6ccFieldBMask)|(uint32(value)<<RegisterCh6ccFieldBShift))
}

// RegisterCh6topType Counter wrap value
type RegisterCh6topType uint32

func (r *RegisterCh6topType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh6topType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh6topType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh6topType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh6topType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh6topFieldCh6topShift = 0
	RegisterCh6topFieldCh6topMask  = 0xffff
)

func (r *RegisterCh6topType) GetCh6top() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh6topFieldCh6topMask) >> RegisterCh6topFieldCh6topShift)
}

func (r *RegisterCh6topType) SetCh6top(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh6topFieldCh6topMask)|(uint32(value)<<RegisterCh6topFieldCh6topShift))
}

// RegisterCh7csrType Control and status register
type RegisterCh7csrType uint32

func (r *RegisterCh7csrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh7csrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCh7csrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCh7csrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)&^mask)
}

func (r *RegisterCh7csrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh7csrFieldEnShift = 0
	RegisterCh7csrFieldEnMask  = 0x1
)

// GetEn Enable the PWM channel.
func (r *RegisterCh7csrType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh7csrFieldEnMask) != 0
}

// SetEn Enable the PWM channel.
func (r *RegisterCh7csrType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3e)|RegisterCh7csrFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3e)&^RegisterCh7csrFieldEnMask)
	}
}

const (
	RegisterCh7csrFieldPhcorrectShift = 1
	RegisterCh7csrFieldPhcorrectMask  = 0x2
)

// GetPhcorrect 1: Enable phase-correct modulation. 0: Trailing-edge
func (r *RegisterCh7csrType) GetPhcorrect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh7csrFieldPhcorrectMask) != 0
}

// SetPhcorrect 1: Enable phase-correct modulation. 0: Trailing-edge
func (r *RegisterCh7csrType) SetPhcorrect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3d)|RegisterCh7csrFieldPhcorrectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3d)&^RegisterCh7csrFieldPhcorrectMask)
	}
}

const (
	RegisterCh7csrFieldAinvShift = 2
	RegisterCh7csrFieldAinvMask  = 0x4
)

// GetAinv Invert output A
func (r *RegisterCh7csrType) GetAinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh7csrFieldAinvMask) != 0
}

// SetAinv Invert output A
func (r *RegisterCh7csrType) SetAinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3b)|RegisterCh7csrFieldAinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3b)&^RegisterCh7csrFieldAinvMask)
	}
}

const (
	RegisterCh7csrFieldBinvShift = 3
	RegisterCh7csrFieldBinvMask  = 0x8
)

// GetBinv Invert output B
func (r *RegisterCh7csrType) GetBinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh7csrFieldBinvMask) != 0
}

// SetBinv Invert output B
func (r *RegisterCh7csrType) SetBinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x37)|RegisterCh7csrFieldBinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x37)&^RegisterCh7csrFieldBinvMask)
	}
}

type RegisterCh7csrFieldDivmodeEnumType uint8

const (
	// RegisterCh7csrFieldDivmodeEnumDiv Free-running counting at rate dictated by fractional divider
	RegisterCh7csrFieldDivmodeEnumDiv RegisterCh7csrFieldDivmodeEnumType = 0x0

	// RegisterCh7csrFieldDivmodeEnumLevel Fractional divider operation is gated by the PWM B pin.
	RegisterCh7csrFieldDivmodeEnumLevel RegisterCh7csrFieldDivmodeEnumType = 0x1

	// RegisterCh7csrFieldDivmodeEnumRise Counter advances with each rising edge of the PWM B pin.
	RegisterCh7csrFieldDivmodeEnumRise RegisterCh7csrFieldDivmodeEnumType = 0x2

	// RegisterCh7csrFieldDivmodeEnumFall Counter advances with each falling edge of the PWM B pin.
	RegisterCh7csrFieldDivmodeEnumFall RegisterCh7csrFieldDivmodeEnumType = 0x3

	RegisterCh7csrFieldDivmodeShift = 4
	RegisterCh7csrFieldDivmodeMask  = 0x30
)

func (r *RegisterCh7csrType) GetDivmode() RegisterCh7csrFieldDivmodeEnumType {
	return RegisterCh7csrFieldDivmodeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh7csrFieldDivmodeMask) >> RegisterCh7csrFieldDivmodeShift)
}

func (r *RegisterCh7csrType) SetDivmode(value RegisterCh7csrFieldDivmodeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf)|(uint32(value)<<RegisterCh7csrFieldDivmodeShift))
}

const (
	RegisterCh7csrFieldPhretShift = 6
	RegisterCh7csrFieldPhretMask  = 0x40
)

// GetPhret Retard the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running.
func (r *RegisterCh7csrType) GetPhret() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh7csrFieldPhretMask) != 0
}

// SetPhret Retard the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running.
//
// SetPhret sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCh7csrType) SetPhret() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)|RegisterCh7csrFieldPhretMask)
}

const (
	RegisterCh7csrFieldPhadvShift = 7
	RegisterCh7csrFieldPhadvMask  = 0x80
)

// GetPhadv Advance the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running at less than full speed (div_int + div_frac / 16 > 1)
func (r *RegisterCh7csrType) GetPhadv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh7csrFieldPhadvMask) != 0
}

// SetPhadv Advance the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running at less than full speed (div_int + div_frac / 16 > 1)
//
// SetPhadv sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCh7csrType) SetPhadv() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)|RegisterCh7csrFieldPhadvMask)
}

// RegisterCh7divType INT and FRAC form a fixed-point fractional number. Counting rate is system clock frequency divided by this number. Fractional division uses simple 1st-order sigma-delta.
type RegisterCh7divType uint32

func (r *RegisterCh7divType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh7divType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh7divType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh7divType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh7divType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh7divFieldFracShift = 0
	RegisterCh7divFieldFracMask  = 0xf
)

func (r *RegisterCh7divType) GetFrac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh7divFieldFracMask) >> RegisterCh7divFieldFracShift)
}

func (r *RegisterCh7divType) SetFrac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh7divFieldFracMask)|(uint32(value)<<RegisterCh7divFieldFracShift))
}

const (
	RegisterCh7divFieldIntShift = 4
	RegisterCh7divFieldIntMask  = 0xff0
)

func (r *RegisterCh7divType) GetInt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh7divFieldIntMask) >> RegisterCh7divFieldIntShift)
}

func (r *RegisterCh7divType) SetInt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh7divFieldIntMask)|(uint32(value)<<RegisterCh7divFieldIntShift))
}

// RegisterCh7ctrType Direct access to the PWM counter
type RegisterCh7ctrType uint32

func (r *RegisterCh7ctrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh7ctrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh7ctrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh7ctrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh7ctrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh7ctrFieldCh7ctrShift = 0
	RegisterCh7ctrFieldCh7ctrMask  = 0xffff
)

func (r *RegisterCh7ctrType) GetCh7ctr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh7ctrFieldCh7ctrMask) >> RegisterCh7ctrFieldCh7ctrShift)
}

func (r *RegisterCh7ctrType) SetCh7ctr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh7ctrFieldCh7ctrMask)|(uint32(value)<<RegisterCh7ctrFieldCh7ctrShift))
}

// RegisterCh7ccType Counter compare values
type RegisterCh7ccType uint32

func (r *RegisterCh7ccType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh7ccType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh7ccType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh7ccType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh7ccType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh7ccFieldAShift = 0
	RegisterCh7ccFieldAMask  = 0xffff
)

func (r *RegisterCh7ccType) GetA() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh7ccFieldAMask) >> RegisterCh7ccFieldAShift)
}

func (r *RegisterCh7ccType) SetA(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh7ccFieldAMask)|(uint32(value)<<RegisterCh7ccFieldAShift))
}

const (
	RegisterCh7ccFieldBShift = 16
	RegisterCh7ccFieldBMask  = 0xffff0000
)

func (r *RegisterCh7ccType) GetB() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh7ccFieldBMask) >> RegisterCh7ccFieldBShift)
}

func (r *RegisterCh7ccType) SetB(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh7ccFieldBMask)|(uint32(value)<<RegisterCh7ccFieldBShift))
}

// RegisterCh7topType Counter wrap value
type RegisterCh7topType uint32

func (r *RegisterCh7topType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh7topType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh7topType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh7topType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh7topType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh7topFieldCh7topShift = 0
	RegisterCh7topFieldCh7topMask  = 0xffff
)

func (r *RegisterCh7topType) GetCh7top() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh7topFieldCh7topMask) >> RegisterCh7topFieldCh7topShift)
}

func (r *RegisterCh7topType) SetCh7top(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh7topFieldCh7topMask)|(uint32(value)<<RegisterCh7topFieldCh7topShift))
}

// RegisterCh8csrType Control and status register
type RegisterCh8csrType uint32

func (r *RegisterCh8csrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh8csrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCh8csrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCh8csrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)&^mask)
}

func (r *RegisterCh8csrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh8csrFieldEnShift = 0
	RegisterCh8csrFieldEnMask  = 0x1
)

// GetEn Enable the PWM channel.
func (r *RegisterCh8csrType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh8csrFieldEnMask) != 0
}

// SetEn Enable the PWM channel.
func (r *RegisterCh8csrType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3e)|RegisterCh8csrFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3e)&^RegisterCh8csrFieldEnMask)
	}
}

const (
	RegisterCh8csrFieldPhcorrectShift = 1
	RegisterCh8csrFieldPhcorrectMask  = 0x2
)

// GetPhcorrect 1: Enable phase-correct modulation. 0: Trailing-edge
func (r *RegisterCh8csrType) GetPhcorrect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh8csrFieldPhcorrectMask) != 0
}

// SetPhcorrect 1: Enable phase-correct modulation. 0: Trailing-edge
func (r *RegisterCh8csrType) SetPhcorrect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3d)|RegisterCh8csrFieldPhcorrectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3d)&^RegisterCh8csrFieldPhcorrectMask)
	}
}

const (
	RegisterCh8csrFieldAinvShift = 2
	RegisterCh8csrFieldAinvMask  = 0x4
)

// GetAinv Invert output A
func (r *RegisterCh8csrType) GetAinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh8csrFieldAinvMask) != 0
}

// SetAinv Invert output A
func (r *RegisterCh8csrType) SetAinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3b)|RegisterCh8csrFieldAinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3b)&^RegisterCh8csrFieldAinvMask)
	}
}

const (
	RegisterCh8csrFieldBinvShift = 3
	RegisterCh8csrFieldBinvMask  = 0x8
)

// GetBinv Invert output B
func (r *RegisterCh8csrType) GetBinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh8csrFieldBinvMask) != 0
}

// SetBinv Invert output B
func (r *RegisterCh8csrType) SetBinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x37)|RegisterCh8csrFieldBinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x37)&^RegisterCh8csrFieldBinvMask)
	}
}

type RegisterCh8csrFieldDivmodeEnumType uint8

const (
	// RegisterCh8csrFieldDivmodeEnumDiv Free-running counting at rate dictated by fractional divider
	RegisterCh8csrFieldDivmodeEnumDiv RegisterCh8csrFieldDivmodeEnumType = 0x0

	// RegisterCh8csrFieldDivmodeEnumLevel Fractional divider operation is gated by the PWM B pin.
	RegisterCh8csrFieldDivmodeEnumLevel RegisterCh8csrFieldDivmodeEnumType = 0x1

	// RegisterCh8csrFieldDivmodeEnumRise Counter advances with each rising edge of the PWM B pin.
	RegisterCh8csrFieldDivmodeEnumRise RegisterCh8csrFieldDivmodeEnumType = 0x2

	// RegisterCh8csrFieldDivmodeEnumFall Counter advances with each falling edge of the PWM B pin.
	RegisterCh8csrFieldDivmodeEnumFall RegisterCh8csrFieldDivmodeEnumType = 0x3

	RegisterCh8csrFieldDivmodeShift = 4
	RegisterCh8csrFieldDivmodeMask  = 0x30
)

func (r *RegisterCh8csrType) GetDivmode() RegisterCh8csrFieldDivmodeEnumType {
	return RegisterCh8csrFieldDivmodeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh8csrFieldDivmodeMask) >> RegisterCh8csrFieldDivmodeShift)
}

func (r *RegisterCh8csrType) SetDivmode(value RegisterCh8csrFieldDivmodeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf)|(uint32(value)<<RegisterCh8csrFieldDivmodeShift))
}

const (
	RegisterCh8csrFieldPhretShift = 6
	RegisterCh8csrFieldPhretMask  = 0x40
)

// GetPhret Retard the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running.
func (r *RegisterCh8csrType) GetPhret() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh8csrFieldPhretMask) != 0
}

// SetPhret Retard the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running.
//
// SetPhret sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCh8csrType) SetPhret() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)|RegisterCh8csrFieldPhretMask)
}

const (
	RegisterCh8csrFieldPhadvShift = 7
	RegisterCh8csrFieldPhadvMask  = 0x80
)

// GetPhadv Advance the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running at less than full speed (div_int + div_frac / 16 > 1)
func (r *RegisterCh8csrType) GetPhadv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh8csrFieldPhadvMask) != 0
}

// SetPhadv Advance the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running at less than full speed (div_int + div_frac / 16 > 1)
//
// SetPhadv sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCh8csrType) SetPhadv() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)|RegisterCh8csrFieldPhadvMask)
}

// RegisterCh8divType INT and FRAC form a fixed-point fractional number. Counting rate is system clock frequency divided by this number. Fractional division uses simple 1st-order sigma-delta.
type RegisterCh8divType uint32

func (r *RegisterCh8divType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh8divType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh8divType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh8divType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh8divType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh8divFieldFracShift = 0
	RegisterCh8divFieldFracMask  = 0xf
)

func (r *RegisterCh8divType) GetFrac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh8divFieldFracMask) >> RegisterCh8divFieldFracShift)
}

func (r *RegisterCh8divType) SetFrac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh8divFieldFracMask)|(uint32(value)<<RegisterCh8divFieldFracShift))
}

const (
	RegisterCh8divFieldIntShift = 4
	RegisterCh8divFieldIntMask  = 0xff0
)

func (r *RegisterCh8divType) GetInt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh8divFieldIntMask) >> RegisterCh8divFieldIntShift)
}

func (r *RegisterCh8divType) SetInt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh8divFieldIntMask)|(uint32(value)<<RegisterCh8divFieldIntShift))
}

// RegisterCh8ctrType Direct access to the PWM counter
type RegisterCh8ctrType uint32

func (r *RegisterCh8ctrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh8ctrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh8ctrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh8ctrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh8ctrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh8ctrFieldCh8ctrShift = 0
	RegisterCh8ctrFieldCh8ctrMask  = 0xffff
)

func (r *RegisterCh8ctrType) GetCh8ctr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh8ctrFieldCh8ctrMask) >> RegisterCh8ctrFieldCh8ctrShift)
}

func (r *RegisterCh8ctrType) SetCh8ctr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh8ctrFieldCh8ctrMask)|(uint32(value)<<RegisterCh8ctrFieldCh8ctrShift))
}

// RegisterCh8ccType Counter compare values
type RegisterCh8ccType uint32

func (r *RegisterCh8ccType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh8ccType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh8ccType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh8ccType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh8ccType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh8ccFieldAShift = 0
	RegisterCh8ccFieldAMask  = 0xffff
)

func (r *RegisterCh8ccType) GetA() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh8ccFieldAMask) >> RegisterCh8ccFieldAShift)
}

func (r *RegisterCh8ccType) SetA(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh8ccFieldAMask)|(uint32(value)<<RegisterCh8ccFieldAShift))
}

const (
	RegisterCh8ccFieldBShift = 16
	RegisterCh8ccFieldBMask  = 0xffff0000
)

func (r *RegisterCh8ccType) GetB() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh8ccFieldBMask) >> RegisterCh8ccFieldBShift)
}

func (r *RegisterCh8ccType) SetB(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh8ccFieldBMask)|(uint32(value)<<RegisterCh8ccFieldBShift))
}

// RegisterCh8topType Counter wrap value
type RegisterCh8topType uint32

func (r *RegisterCh8topType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh8topType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh8topType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh8topType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh8topType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh8topFieldCh8topShift = 0
	RegisterCh8topFieldCh8topMask  = 0xffff
)

func (r *RegisterCh8topType) GetCh8top() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh8topFieldCh8topMask) >> RegisterCh8topFieldCh8topShift)
}

func (r *RegisterCh8topType) SetCh8top(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh8topFieldCh8topMask)|(uint32(value)<<RegisterCh8topFieldCh8topShift))
}

// RegisterCh9csrType Control and status register
type RegisterCh9csrType uint32

func (r *RegisterCh9csrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh9csrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCh9csrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCh9csrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)&^mask)
}

func (r *RegisterCh9csrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh9csrFieldEnShift = 0
	RegisterCh9csrFieldEnMask  = 0x1
)

// GetEn Enable the PWM channel.
func (r *RegisterCh9csrType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh9csrFieldEnMask) != 0
}

// SetEn Enable the PWM channel.
func (r *RegisterCh9csrType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3e)|RegisterCh9csrFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3e)&^RegisterCh9csrFieldEnMask)
	}
}

const (
	RegisterCh9csrFieldPhcorrectShift = 1
	RegisterCh9csrFieldPhcorrectMask  = 0x2
)

// GetPhcorrect 1: Enable phase-correct modulation. 0: Trailing-edge
func (r *RegisterCh9csrType) GetPhcorrect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh9csrFieldPhcorrectMask) != 0
}

// SetPhcorrect 1: Enable phase-correct modulation. 0: Trailing-edge
func (r *RegisterCh9csrType) SetPhcorrect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3d)|RegisterCh9csrFieldPhcorrectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3d)&^RegisterCh9csrFieldPhcorrectMask)
	}
}

const (
	RegisterCh9csrFieldAinvShift = 2
	RegisterCh9csrFieldAinvMask  = 0x4
)

// GetAinv Invert output A
func (r *RegisterCh9csrType) GetAinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh9csrFieldAinvMask) != 0
}

// SetAinv Invert output A
func (r *RegisterCh9csrType) SetAinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3b)|RegisterCh9csrFieldAinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3b)&^RegisterCh9csrFieldAinvMask)
	}
}

const (
	RegisterCh9csrFieldBinvShift = 3
	RegisterCh9csrFieldBinvMask  = 0x8
)

// GetBinv Invert output B
func (r *RegisterCh9csrType) GetBinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh9csrFieldBinvMask) != 0
}

// SetBinv Invert output B
func (r *RegisterCh9csrType) SetBinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x37)|RegisterCh9csrFieldBinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x37)&^RegisterCh9csrFieldBinvMask)
	}
}

type RegisterCh9csrFieldDivmodeEnumType uint8

const (
	// RegisterCh9csrFieldDivmodeEnumDiv Free-running counting at rate dictated by fractional divider
	RegisterCh9csrFieldDivmodeEnumDiv RegisterCh9csrFieldDivmodeEnumType = 0x0

	// RegisterCh9csrFieldDivmodeEnumLevel Fractional divider operation is gated by the PWM B pin.
	RegisterCh9csrFieldDivmodeEnumLevel RegisterCh9csrFieldDivmodeEnumType = 0x1

	// RegisterCh9csrFieldDivmodeEnumRise Counter advances with each rising edge of the PWM B pin.
	RegisterCh9csrFieldDivmodeEnumRise RegisterCh9csrFieldDivmodeEnumType = 0x2

	// RegisterCh9csrFieldDivmodeEnumFall Counter advances with each falling edge of the PWM B pin.
	RegisterCh9csrFieldDivmodeEnumFall RegisterCh9csrFieldDivmodeEnumType = 0x3

	RegisterCh9csrFieldDivmodeShift = 4
	RegisterCh9csrFieldDivmodeMask  = 0x30
)

func (r *RegisterCh9csrType) GetDivmode() RegisterCh9csrFieldDivmodeEnumType {
	return RegisterCh9csrFieldDivmodeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh9csrFieldDivmodeMask) >> RegisterCh9csrFieldDivmodeShift)
}

func (r *RegisterCh9csrType) SetDivmode(value RegisterCh9csrFieldDivmodeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf)|(uint32(value)<<RegisterCh9csrFieldDivmodeShift))
}

const (
	RegisterCh9csrFieldPhretShift = 6
	RegisterCh9csrFieldPhretMask  = 0x40
)

// GetPhret Retard the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running.
func (r *RegisterCh9csrType) GetPhret() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh9csrFieldPhretMask) != 0
}

// SetPhret Retard the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running.
//
// SetPhret sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCh9csrType) SetPhret() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)|RegisterCh9csrFieldPhretMask)
}

const (
	RegisterCh9csrFieldPhadvShift = 7
	RegisterCh9csrFieldPhadvMask  = 0x80
)

// GetPhadv Advance the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running at less than full speed (div_int + div_frac / 16 > 1)
func (r *RegisterCh9csrType) GetPhadv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh9csrFieldPhadvMask) != 0
}

// SetPhadv Advance the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running at less than full speed (div_int + div_frac / 16 > 1)
//
// SetPhadv sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCh9csrType) SetPhadv() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)|RegisterCh9csrFieldPhadvMask)
}

// RegisterCh9divType INT and FRAC form a fixed-point fractional number. Counting rate is system clock frequency divided by this number. Fractional division uses simple 1st-order sigma-delta.
type RegisterCh9divType uint32

func (r *RegisterCh9divType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh9divType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh9divType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh9divType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh9divType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh9divFieldFracShift = 0
	RegisterCh9divFieldFracMask  = 0xf
)

func (r *RegisterCh9divType) GetFrac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh9divFieldFracMask) >> RegisterCh9divFieldFracShift)
}

func (r *RegisterCh9divType) SetFrac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh9divFieldFracMask)|(uint32(value)<<RegisterCh9divFieldFracShift))
}

const (
	RegisterCh9divFieldIntShift = 4
	RegisterCh9divFieldIntMask  = 0xff0
)

func (r *RegisterCh9divType) GetInt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh9divFieldIntMask) >> RegisterCh9divFieldIntShift)
}

func (r *RegisterCh9divType) SetInt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh9divFieldIntMask)|(uint32(value)<<RegisterCh9divFieldIntShift))
}

// RegisterCh9ctrType Direct access to the PWM counter
type RegisterCh9ctrType uint32

func (r *RegisterCh9ctrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh9ctrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh9ctrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh9ctrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh9ctrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh9ctrFieldCh9ctrShift = 0
	RegisterCh9ctrFieldCh9ctrMask  = 0xffff
)

func (r *RegisterCh9ctrType) GetCh9ctr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh9ctrFieldCh9ctrMask) >> RegisterCh9ctrFieldCh9ctrShift)
}

func (r *RegisterCh9ctrType) SetCh9ctr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh9ctrFieldCh9ctrMask)|(uint32(value)<<RegisterCh9ctrFieldCh9ctrShift))
}

// RegisterCh9ccType Counter compare values
type RegisterCh9ccType uint32

func (r *RegisterCh9ccType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh9ccType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh9ccType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh9ccType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh9ccType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh9ccFieldAShift = 0
	RegisterCh9ccFieldAMask  = 0xffff
)

func (r *RegisterCh9ccType) GetA() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh9ccFieldAMask) >> RegisterCh9ccFieldAShift)
}

func (r *RegisterCh9ccType) SetA(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh9ccFieldAMask)|(uint32(value)<<RegisterCh9ccFieldAShift))
}

const (
	RegisterCh9ccFieldBShift = 16
	RegisterCh9ccFieldBMask  = 0xffff0000
)

func (r *RegisterCh9ccType) GetB() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh9ccFieldBMask) >> RegisterCh9ccFieldBShift)
}

func (r *RegisterCh9ccType) SetB(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh9ccFieldBMask)|(uint32(value)<<RegisterCh9ccFieldBShift))
}

// RegisterCh9topType Counter wrap value
type RegisterCh9topType uint32

func (r *RegisterCh9topType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh9topType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh9topType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh9topType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh9topType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh9topFieldCh9topShift = 0
	RegisterCh9topFieldCh9topMask  = 0xffff
)

func (r *RegisterCh9topType) GetCh9top() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh9topFieldCh9topMask) >> RegisterCh9topFieldCh9topShift)
}

func (r *RegisterCh9topType) SetCh9top(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh9topFieldCh9topMask)|(uint32(value)<<RegisterCh9topFieldCh9topShift))
}

// RegisterCh10csrType Control and status register
type RegisterCh10csrType uint32

func (r *RegisterCh10csrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh10csrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCh10csrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCh10csrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)&^mask)
}

func (r *RegisterCh10csrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh10csrFieldEnShift = 0
	RegisterCh10csrFieldEnMask  = 0x1
)

// GetEn Enable the PWM channel.
func (r *RegisterCh10csrType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh10csrFieldEnMask) != 0
}

// SetEn Enable the PWM channel.
func (r *RegisterCh10csrType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3e)|RegisterCh10csrFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3e)&^RegisterCh10csrFieldEnMask)
	}
}

const (
	RegisterCh10csrFieldPhcorrectShift = 1
	RegisterCh10csrFieldPhcorrectMask  = 0x2
)

// GetPhcorrect 1: Enable phase-correct modulation. 0: Trailing-edge
func (r *RegisterCh10csrType) GetPhcorrect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh10csrFieldPhcorrectMask) != 0
}

// SetPhcorrect 1: Enable phase-correct modulation. 0: Trailing-edge
func (r *RegisterCh10csrType) SetPhcorrect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3d)|RegisterCh10csrFieldPhcorrectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3d)&^RegisterCh10csrFieldPhcorrectMask)
	}
}

const (
	RegisterCh10csrFieldAinvShift = 2
	RegisterCh10csrFieldAinvMask  = 0x4
)

// GetAinv Invert output A
func (r *RegisterCh10csrType) GetAinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh10csrFieldAinvMask) != 0
}

// SetAinv Invert output A
func (r *RegisterCh10csrType) SetAinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3b)|RegisterCh10csrFieldAinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3b)&^RegisterCh10csrFieldAinvMask)
	}
}

const (
	RegisterCh10csrFieldBinvShift = 3
	RegisterCh10csrFieldBinvMask  = 0x8
)

// GetBinv Invert output B
func (r *RegisterCh10csrType) GetBinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh10csrFieldBinvMask) != 0
}

// SetBinv Invert output B
func (r *RegisterCh10csrType) SetBinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x37)|RegisterCh10csrFieldBinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x37)&^RegisterCh10csrFieldBinvMask)
	}
}

type RegisterCh10csrFieldDivmodeEnumType uint8

const (
	// RegisterCh10csrFieldDivmodeEnumDiv Free-running counting at rate dictated by fractional divider
	RegisterCh10csrFieldDivmodeEnumDiv RegisterCh10csrFieldDivmodeEnumType = 0x0

	// RegisterCh10csrFieldDivmodeEnumLevel Fractional divider operation is gated by the PWM B pin.
	RegisterCh10csrFieldDivmodeEnumLevel RegisterCh10csrFieldDivmodeEnumType = 0x1

	// RegisterCh10csrFieldDivmodeEnumRise Counter advances with each rising edge of the PWM B pin.
	RegisterCh10csrFieldDivmodeEnumRise RegisterCh10csrFieldDivmodeEnumType = 0x2

	// RegisterCh10csrFieldDivmodeEnumFall Counter advances with each falling edge of the PWM B pin.
	RegisterCh10csrFieldDivmodeEnumFall RegisterCh10csrFieldDivmodeEnumType = 0x3

	RegisterCh10csrFieldDivmodeShift = 4
	RegisterCh10csrFieldDivmodeMask  = 0x30
)

func (r *RegisterCh10csrType) GetDivmode() RegisterCh10csrFieldDivmodeEnumType {
	return RegisterCh10csrFieldDivmodeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh10csrFieldDivmodeMask) >> RegisterCh10csrFieldDivmodeShift)
}

func (r *RegisterCh10csrType) SetDivmode(value RegisterCh10csrFieldDivmodeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf)|(uint32(value)<<RegisterCh10csrFieldDivmodeShift))
}

const (
	RegisterCh10csrFieldPhretShift = 6
	RegisterCh10csrFieldPhretMask  = 0x40
)

// GetPhret Retard the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running.
func (r *RegisterCh10csrType) GetPhret() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh10csrFieldPhretMask) != 0
}

// SetPhret Retard the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running.
//
// SetPhret sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCh10csrType) SetPhret() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)|RegisterCh10csrFieldPhretMask)
}

const (
	RegisterCh10csrFieldPhadvShift = 7
	RegisterCh10csrFieldPhadvMask  = 0x80
)

// GetPhadv Advance the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running at less than full speed (div_int + div_frac / 16 > 1)
func (r *RegisterCh10csrType) GetPhadv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh10csrFieldPhadvMask) != 0
}

// SetPhadv Advance the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running at less than full speed (div_int + div_frac / 16 > 1)
//
// SetPhadv sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCh10csrType) SetPhadv() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)|RegisterCh10csrFieldPhadvMask)
}

// RegisterCh10divType INT and FRAC form a fixed-point fractional number. Counting rate is system clock frequency divided by this number. Fractional division uses simple 1st-order sigma-delta.
type RegisterCh10divType uint32

func (r *RegisterCh10divType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh10divType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh10divType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh10divType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh10divType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh10divFieldFracShift = 0
	RegisterCh10divFieldFracMask  = 0xf
)

func (r *RegisterCh10divType) GetFrac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh10divFieldFracMask) >> RegisterCh10divFieldFracShift)
}

func (r *RegisterCh10divType) SetFrac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh10divFieldFracMask)|(uint32(value)<<RegisterCh10divFieldFracShift))
}

const (
	RegisterCh10divFieldIntShift = 4
	RegisterCh10divFieldIntMask  = 0xff0
)

func (r *RegisterCh10divType) GetInt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh10divFieldIntMask) >> RegisterCh10divFieldIntShift)
}

func (r *RegisterCh10divType) SetInt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh10divFieldIntMask)|(uint32(value)<<RegisterCh10divFieldIntShift))
}

// RegisterCh10ctrType Direct access to the PWM counter
type RegisterCh10ctrType uint32

func (r *RegisterCh10ctrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh10ctrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh10ctrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh10ctrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh10ctrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh10ctrFieldCh10ctrShift = 0
	RegisterCh10ctrFieldCh10ctrMask  = 0xffff
)

func (r *RegisterCh10ctrType) GetCh10ctr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh10ctrFieldCh10ctrMask) >> RegisterCh10ctrFieldCh10ctrShift)
}

func (r *RegisterCh10ctrType) SetCh10ctr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh10ctrFieldCh10ctrMask)|(uint32(value)<<RegisterCh10ctrFieldCh10ctrShift))
}

// RegisterCh10ccType Counter compare values
type RegisterCh10ccType uint32

func (r *RegisterCh10ccType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh10ccType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh10ccType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh10ccType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh10ccType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh10ccFieldAShift = 0
	RegisterCh10ccFieldAMask  = 0xffff
)

func (r *RegisterCh10ccType) GetA() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh10ccFieldAMask) >> RegisterCh10ccFieldAShift)
}

func (r *RegisterCh10ccType) SetA(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh10ccFieldAMask)|(uint32(value)<<RegisterCh10ccFieldAShift))
}

const (
	RegisterCh10ccFieldBShift = 16
	RegisterCh10ccFieldBMask  = 0xffff0000
)

func (r *RegisterCh10ccType) GetB() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh10ccFieldBMask) >> RegisterCh10ccFieldBShift)
}

func (r *RegisterCh10ccType) SetB(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh10ccFieldBMask)|(uint32(value)<<RegisterCh10ccFieldBShift))
}

// RegisterCh10topType Counter wrap value
type RegisterCh10topType uint32

func (r *RegisterCh10topType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh10topType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh10topType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh10topType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh10topType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh10topFieldCh10topShift = 0
	RegisterCh10topFieldCh10topMask  = 0xffff
)

func (r *RegisterCh10topType) GetCh10top() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh10topFieldCh10topMask) >> RegisterCh10topFieldCh10topShift)
}

func (r *RegisterCh10topType) SetCh10top(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh10topFieldCh10topMask)|(uint32(value)<<RegisterCh10topFieldCh10topShift))
}

// RegisterCh11csrType Control and status register
type RegisterCh11csrType uint32

func (r *RegisterCh11csrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh11csrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCh11csrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCh11csrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)&^mask)
}

func (r *RegisterCh11csrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh11csrFieldEnShift = 0
	RegisterCh11csrFieldEnMask  = 0x1
)

// GetEn Enable the PWM channel.
func (r *RegisterCh11csrType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh11csrFieldEnMask) != 0
}

// SetEn Enable the PWM channel.
func (r *RegisterCh11csrType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3e)|RegisterCh11csrFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3e)&^RegisterCh11csrFieldEnMask)
	}
}

const (
	RegisterCh11csrFieldPhcorrectShift = 1
	RegisterCh11csrFieldPhcorrectMask  = 0x2
)

// GetPhcorrect 1: Enable phase-correct modulation. 0: Trailing-edge
func (r *RegisterCh11csrType) GetPhcorrect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh11csrFieldPhcorrectMask) != 0
}

// SetPhcorrect 1: Enable phase-correct modulation. 0: Trailing-edge
func (r *RegisterCh11csrType) SetPhcorrect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3d)|RegisterCh11csrFieldPhcorrectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3d)&^RegisterCh11csrFieldPhcorrectMask)
	}
}

const (
	RegisterCh11csrFieldAinvShift = 2
	RegisterCh11csrFieldAinvMask  = 0x4
)

// GetAinv Invert output A
func (r *RegisterCh11csrType) GetAinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh11csrFieldAinvMask) != 0
}

// SetAinv Invert output A
func (r *RegisterCh11csrType) SetAinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3b)|RegisterCh11csrFieldAinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3b)&^RegisterCh11csrFieldAinvMask)
	}
}

const (
	RegisterCh11csrFieldBinvShift = 3
	RegisterCh11csrFieldBinvMask  = 0x8
)

// GetBinv Invert output B
func (r *RegisterCh11csrType) GetBinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh11csrFieldBinvMask) != 0
}

// SetBinv Invert output B
func (r *RegisterCh11csrType) SetBinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x37)|RegisterCh11csrFieldBinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x37)&^RegisterCh11csrFieldBinvMask)
	}
}

type RegisterCh11csrFieldDivmodeEnumType uint8

const (
	// RegisterCh11csrFieldDivmodeEnumDiv Free-running counting at rate dictated by fractional divider
	RegisterCh11csrFieldDivmodeEnumDiv RegisterCh11csrFieldDivmodeEnumType = 0x0

	// RegisterCh11csrFieldDivmodeEnumLevel Fractional divider operation is gated by the PWM B pin.
	RegisterCh11csrFieldDivmodeEnumLevel RegisterCh11csrFieldDivmodeEnumType = 0x1

	// RegisterCh11csrFieldDivmodeEnumRise Counter advances with each rising edge of the PWM B pin.
	RegisterCh11csrFieldDivmodeEnumRise RegisterCh11csrFieldDivmodeEnumType = 0x2

	// RegisterCh11csrFieldDivmodeEnumFall Counter advances with each falling edge of the PWM B pin.
	RegisterCh11csrFieldDivmodeEnumFall RegisterCh11csrFieldDivmodeEnumType = 0x3

	RegisterCh11csrFieldDivmodeShift = 4
	RegisterCh11csrFieldDivmodeMask  = 0x30
)

func (r *RegisterCh11csrType) GetDivmode() RegisterCh11csrFieldDivmodeEnumType {
	return RegisterCh11csrFieldDivmodeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh11csrFieldDivmodeMask) >> RegisterCh11csrFieldDivmodeShift)
}

func (r *RegisterCh11csrType) SetDivmode(value RegisterCh11csrFieldDivmodeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf)|(uint32(value)<<RegisterCh11csrFieldDivmodeShift))
}

const (
	RegisterCh11csrFieldPhretShift = 6
	RegisterCh11csrFieldPhretMask  = 0x40
)

// GetPhret Retard the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running.
func (r *RegisterCh11csrType) GetPhret() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh11csrFieldPhretMask) != 0
}

// SetPhret Retard the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running.
//
// SetPhret sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCh11csrType) SetPhret() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)|RegisterCh11csrFieldPhretMask)
}

const (
	RegisterCh11csrFieldPhadvShift = 7
	RegisterCh11csrFieldPhadvMask  = 0x80
)

// GetPhadv Advance the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running at less than full speed (div_int + div_frac / 16 > 1)
func (r *RegisterCh11csrType) GetPhadv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh11csrFieldPhadvMask) != 0
}

// SetPhadv Advance the phase of the counter by 1 count, while it is running. Self-clearing. Write a 1, and poll until low. Counter must be running at less than full speed (div_int + div_frac / 16 > 1)
//
// SetPhadv sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCh11csrType) SetPhadv() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)|RegisterCh11csrFieldPhadvMask)
}

// RegisterCh11divType INT and FRAC form a fixed-point fractional number. Counting rate is system clock frequency divided by this number. Fractional division uses simple 1st-order sigma-delta.
type RegisterCh11divType uint32

func (r *RegisterCh11divType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh11divType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh11divType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh11divType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh11divType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh11divFieldFracShift = 0
	RegisterCh11divFieldFracMask  = 0xf
)

func (r *RegisterCh11divType) GetFrac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh11divFieldFracMask) >> RegisterCh11divFieldFracShift)
}

func (r *RegisterCh11divType) SetFrac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh11divFieldFracMask)|(uint32(value)<<RegisterCh11divFieldFracShift))
}

const (
	RegisterCh11divFieldIntShift = 4
	RegisterCh11divFieldIntMask  = 0xff0
)

func (r *RegisterCh11divType) GetInt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh11divFieldIntMask) >> RegisterCh11divFieldIntShift)
}

func (r *RegisterCh11divType) SetInt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh11divFieldIntMask)|(uint32(value)<<RegisterCh11divFieldIntShift))
}

// RegisterCh11ctrType Direct access to the PWM counter
type RegisterCh11ctrType uint32

func (r *RegisterCh11ctrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh11ctrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh11ctrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh11ctrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh11ctrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh11ctrFieldCh11ctrShift = 0
	RegisterCh11ctrFieldCh11ctrMask  = 0xffff
)

func (r *RegisterCh11ctrType) GetCh11ctr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh11ctrFieldCh11ctrMask) >> RegisterCh11ctrFieldCh11ctrShift)
}

func (r *RegisterCh11ctrType) SetCh11ctr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh11ctrFieldCh11ctrMask)|(uint32(value)<<RegisterCh11ctrFieldCh11ctrShift))
}

// RegisterCh11ccType Counter compare values
type RegisterCh11ccType uint32

func (r *RegisterCh11ccType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh11ccType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh11ccType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh11ccType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh11ccType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh11ccFieldAShift = 0
	RegisterCh11ccFieldAMask  = 0xffff
)

func (r *RegisterCh11ccType) GetA() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh11ccFieldAMask) >> RegisterCh11ccFieldAShift)
}

func (r *RegisterCh11ccType) SetA(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh11ccFieldAMask)|(uint32(value)<<RegisterCh11ccFieldAShift))
}

const (
	RegisterCh11ccFieldBShift = 16
	RegisterCh11ccFieldBMask  = 0xffff0000
)

func (r *RegisterCh11ccType) GetB() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh11ccFieldBMask) >> RegisterCh11ccFieldBShift)
}

func (r *RegisterCh11ccType) SetB(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh11ccFieldBMask)|(uint32(value)<<RegisterCh11ccFieldBShift))
}

// RegisterCh11topType Counter wrap value
type RegisterCh11topType uint32

func (r *RegisterCh11topType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh11topType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh11topType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh11topType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh11topType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh11topFieldCh11topShift = 0
	RegisterCh11topFieldCh11topMask  = 0xffff
)

func (r *RegisterCh11topType) GetCh11top() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh11topFieldCh11topMask) >> RegisterCh11topFieldCh11topShift)
}

func (r *RegisterCh11topType) SetCh11top(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh11topFieldCh11topMask)|(uint32(value)<<RegisterCh11topFieldCh11topShift))
}

// RegisterEnType This register aliases the CSR_EN bits for all channels. Writing to this register allows multiple channels to be enabled or disabled simultaneously, so they can run in perfect sync. For each channel, there is only one physical EN register bit, which can be accessed through here or CHx_CSR.
type RegisterEnType uint32

func (r *RegisterEnType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEnType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEnType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEnType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEnType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEnFieldCh0Shift = 0
	RegisterEnFieldCh0Mask  = 0x1
)

func (r *RegisterEnType) GetCh0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnFieldCh0Mask) != 0
}

func (r *RegisterEnType) SetCh0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEnFieldCh0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEnFieldCh0Mask)
	}
}

const (
	RegisterEnFieldCh1Shift = 1
	RegisterEnFieldCh1Mask  = 0x2
)

func (r *RegisterEnType) GetCh1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnFieldCh1Mask) != 0
}

func (r *RegisterEnType) SetCh1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEnFieldCh1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEnFieldCh1Mask)
	}
}

const (
	RegisterEnFieldCh2Shift = 2
	RegisterEnFieldCh2Mask  = 0x4
)

func (r *RegisterEnType) GetCh2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnFieldCh2Mask) != 0
}

func (r *RegisterEnType) SetCh2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEnFieldCh2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEnFieldCh2Mask)
	}
}

const (
	RegisterEnFieldCh3Shift = 3
	RegisterEnFieldCh3Mask  = 0x8
)

func (r *RegisterEnType) GetCh3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnFieldCh3Mask) != 0
}

func (r *RegisterEnType) SetCh3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEnFieldCh3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEnFieldCh3Mask)
	}
}

const (
	RegisterEnFieldCh4Shift = 4
	RegisterEnFieldCh4Mask  = 0x10
)

func (r *RegisterEnType) GetCh4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnFieldCh4Mask) != 0
}

func (r *RegisterEnType) SetCh4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEnFieldCh4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEnFieldCh4Mask)
	}
}

const (
	RegisterEnFieldCh5Shift = 5
	RegisterEnFieldCh5Mask  = 0x20
)

func (r *RegisterEnType) GetCh5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnFieldCh5Mask) != 0
}

func (r *RegisterEnType) SetCh5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEnFieldCh5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEnFieldCh5Mask)
	}
}

const (
	RegisterEnFieldCh6Shift = 6
	RegisterEnFieldCh6Mask  = 0x40
)

func (r *RegisterEnType) GetCh6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnFieldCh6Mask) != 0
}

func (r *RegisterEnType) SetCh6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEnFieldCh6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEnFieldCh6Mask)
	}
}

const (
	RegisterEnFieldCh7Shift = 7
	RegisterEnFieldCh7Mask  = 0x80
)

func (r *RegisterEnType) GetCh7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnFieldCh7Mask) != 0
}

func (r *RegisterEnType) SetCh7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEnFieldCh7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEnFieldCh7Mask)
	}
}

const (
	RegisterEnFieldCh8Shift = 8
	RegisterEnFieldCh8Mask  = 0x100
)

func (r *RegisterEnType) GetCh8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnFieldCh8Mask) != 0
}

func (r *RegisterEnType) SetCh8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEnFieldCh8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEnFieldCh8Mask)
	}
}

const (
	RegisterEnFieldCh9Shift = 9
	RegisterEnFieldCh9Mask  = 0x200
)

func (r *RegisterEnType) GetCh9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnFieldCh9Mask) != 0
}

func (r *RegisterEnType) SetCh9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEnFieldCh9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEnFieldCh9Mask)
	}
}

const (
	RegisterEnFieldCh10Shift = 10
	RegisterEnFieldCh10Mask  = 0x400
)

func (r *RegisterEnType) GetCh10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnFieldCh10Mask) != 0
}

func (r *RegisterEnType) SetCh10(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEnFieldCh10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEnFieldCh10Mask)
	}
}

const (
	RegisterEnFieldCh11Shift = 11
	RegisterEnFieldCh11Mask  = 0x800
)

func (r *RegisterEnType) GetCh11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnFieldCh11Mask) != 0
}

func (r *RegisterEnType) SetCh11(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEnFieldCh11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEnFieldCh11Mask)
	}
}

// RegisterIntrType Raw Interrupts
type RegisterIntrType uint32

func (r *RegisterIntrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntrFieldCh0Shift = 0
	RegisterIntrFieldCh0Mask  = 0x1
)

func (r *RegisterIntrType) GetCh0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldCh0Mask) != 0
}

// ClearCh0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrType) ClearCh0() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrFieldCh0Mask)
}

const (
	RegisterIntrFieldCh1Shift = 1
	RegisterIntrFieldCh1Mask  = 0x2
)

func (r *RegisterIntrType) GetCh1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldCh1Mask) != 0
}

// ClearCh1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrType) ClearCh1() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrFieldCh1Mask)
}

const (
	RegisterIntrFieldCh2Shift = 2
	RegisterIntrFieldCh2Mask  = 0x4
)

func (r *RegisterIntrType) GetCh2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldCh2Mask) != 0
}

// ClearCh2 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrType) ClearCh2() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrFieldCh2Mask)
}

const (
	RegisterIntrFieldCh3Shift = 3
	RegisterIntrFieldCh3Mask  = 0x8
)

func (r *RegisterIntrType) GetCh3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldCh3Mask) != 0
}

// ClearCh3 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrType) ClearCh3() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrFieldCh3Mask)
}

const (
	RegisterIntrFieldCh4Shift = 4
	RegisterIntrFieldCh4Mask  = 0x10
)

func (r *RegisterIntrType) GetCh4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldCh4Mask) != 0
}

// ClearCh4 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrType) ClearCh4() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrFieldCh4Mask)
}

const (
	RegisterIntrFieldCh5Shift = 5
	RegisterIntrFieldCh5Mask  = 0x20
)

func (r *RegisterIntrType) GetCh5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldCh5Mask) != 0
}

// ClearCh5 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrType) ClearCh5() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrFieldCh5Mask)
}

const (
	RegisterIntrFieldCh6Shift = 6
	RegisterIntrFieldCh6Mask  = 0x40
)

func (r *RegisterIntrType) GetCh6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldCh6Mask) != 0
}

// ClearCh6 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrType) ClearCh6() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrFieldCh6Mask)
}

const (
	RegisterIntrFieldCh7Shift = 7
	RegisterIntrFieldCh7Mask  = 0x80
)

func (r *RegisterIntrType) GetCh7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldCh7Mask) != 0
}

// ClearCh7 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrType) ClearCh7() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrFieldCh7Mask)
}

const (
	RegisterIntrFieldCh8Shift = 8
	RegisterIntrFieldCh8Mask  = 0x100
)

func (r *RegisterIntrType) GetCh8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldCh8Mask) != 0
}

// ClearCh8 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrType) ClearCh8() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrFieldCh8Mask)
}

const (
	RegisterIntrFieldCh9Shift = 9
	RegisterIntrFieldCh9Mask  = 0x200
)

func (r *RegisterIntrType) GetCh9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldCh9Mask) != 0
}

// ClearCh9 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrType) ClearCh9() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrFieldCh9Mask)
}

const (
	RegisterIntrFieldCh10Shift = 10
	RegisterIntrFieldCh10Mask  = 0x400
)

func (r *RegisterIntrType) GetCh10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldCh10Mask) != 0
}

// ClearCh10 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrType) ClearCh10() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrFieldCh10Mask)
}

const (
	RegisterIntrFieldCh11Shift = 11
	RegisterIntrFieldCh11Mask  = 0x800
)

func (r *RegisterIntrType) GetCh11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldCh11Mask) != 0
}

// ClearCh11 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrType) ClearCh11() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrFieldCh11Mask)
}

// RegisterIrq0inteType Interrupt Enable for irq0
type RegisterIrq0inteType uint32

func (r *RegisterIrq0inteType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIrq0inteType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIrq0inteType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIrq0inteType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIrq0inteType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIrq0inteFieldCh0Shift = 0
	RegisterIrq0inteFieldCh0Mask  = 0x1
)

func (r *RegisterIrq0inteType) GetCh0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0inteFieldCh0Mask) != 0
}

func (r *RegisterIrq0inteType) SetCh0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0inteFieldCh0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0inteFieldCh0Mask)
	}
}

const (
	RegisterIrq0inteFieldCh1Shift = 1
	RegisterIrq0inteFieldCh1Mask  = 0x2
)

func (r *RegisterIrq0inteType) GetCh1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0inteFieldCh1Mask) != 0
}

func (r *RegisterIrq0inteType) SetCh1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0inteFieldCh1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0inteFieldCh1Mask)
	}
}

const (
	RegisterIrq0inteFieldCh2Shift = 2
	RegisterIrq0inteFieldCh2Mask  = 0x4
)

func (r *RegisterIrq0inteType) GetCh2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0inteFieldCh2Mask) != 0
}

func (r *RegisterIrq0inteType) SetCh2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0inteFieldCh2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0inteFieldCh2Mask)
	}
}

const (
	RegisterIrq0inteFieldCh3Shift = 3
	RegisterIrq0inteFieldCh3Mask  = 0x8
)

func (r *RegisterIrq0inteType) GetCh3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0inteFieldCh3Mask) != 0
}

func (r *RegisterIrq0inteType) SetCh3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0inteFieldCh3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0inteFieldCh3Mask)
	}
}

const (
	RegisterIrq0inteFieldCh4Shift = 4
	RegisterIrq0inteFieldCh4Mask  = 0x10
)

func (r *RegisterIrq0inteType) GetCh4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0inteFieldCh4Mask) != 0
}

func (r *RegisterIrq0inteType) SetCh4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0inteFieldCh4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0inteFieldCh4Mask)
	}
}

const (
	RegisterIrq0inteFieldCh5Shift = 5
	RegisterIrq0inteFieldCh5Mask  = 0x20
)

func (r *RegisterIrq0inteType) GetCh5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0inteFieldCh5Mask) != 0
}

func (r *RegisterIrq0inteType) SetCh5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0inteFieldCh5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0inteFieldCh5Mask)
	}
}

const (
	RegisterIrq0inteFieldCh6Shift = 6
	RegisterIrq0inteFieldCh6Mask  = 0x40
)

func (r *RegisterIrq0inteType) GetCh6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0inteFieldCh6Mask) != 0
}

func (r *RegisterIrq0inteType) SetCh6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0inteFieldCh6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0inteFieldCh6Mask)
	}
}

const (
	RegisterIrq0inteFieldCh7Shift = 7
	RegisterIrq0inteFieldCh7Mask  = 0x80
)

func (r *RegisterIrq0inteType) GetCh7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0inteFieldCh7Mask) != 0
}

func (r *RegisterIrq0inteType) SetCh7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0inteFieldCh7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0inteFieldCh7Mask)
	}
}

const (
	RegisterIrq0inteFieldCh8Shift = 8
	RegisterIrq0inteFieldCh8Mask  = 0x100
)

func (r *RegisterIrq0inteType) GetCh8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0inteFieldCh8Mask) != 0
}

func (r *RegisterIrq0inteType) SetCh8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0inteFieldCh8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0inteFieldCh8Mask)
	}
}

const (
	RegisterIrq0inteFieldCh9Shift = 9
	RegisterIrq0inteFieldCh9Mask  = 0x200
)

func (r *RegisterIrq0inteType) GetCh9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0inteFieldCh9Mask) != 0
}

func (r *RegisterIrq0inteType) SetCh9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0inteFieldCh9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0inteFieldCh9Mask)
	}
}

const (
	RegisterIrq0inteFieldCh10Shift = 10
	RegisterIrq0inteFieldCh10Mask  = 0x400
)

func (r *RegisterIrq0inteType) GetCh10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0inteFieldCh10Mask) != 0
}

func (r *RegisterIrq0inteType) SetCh10(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0inteFieldCh10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0inteFieldCh10Mask)
	}
}

const (
	RegisterIrq0inteFieldCh11Shift = 11
	RegisterIrq0inteFieldCh11Mask  = 0x800
)

func (r *RegisterIrq0inteType) GetCh11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0inteFieldCh11Mask) != 0
}

func (r *RegisterIrq0inteType) SetCh11(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0inteFieldCh11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0inteFieldCh11Mask)
	}
}

// RegisterIrq0intfType Interrupt Force for irq0
type RegisterIrq0intfType uint32

func (r *RegisterIrq0intfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIrq0intfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIrq0intfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIrq0intfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIrq0intfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIrq0intfFieldCh0Shift = 0
	RegisterIrq0intfFieldCh0Mask  = 0x1
)

func (r *RegisterIrq0intfType) GetCh0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intfFieldCh0Mask) != 0
}

func (r *RegisterIrq0intfType) SetCh0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0intfFieldCh0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0intfFieldCh0Mask)
	}
}

const (
	RegisterIrq0intfFieldCh1Shift = 1
	RegisterIrq0intfFieldCh1Mask  = 0x2
)

func (r *RegisterIrq0intfType) GetCh1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intfFieldCh1Mask) != 0
}

func (r *RegisterIrq0intfType) SetCh1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0intfFieldCh1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0intfFieldCh1Mask)
	}
}

const (
	RegisterIrq0intfFieldCh2Shift = 2
	RegisterIrq0intfFieldCh2Mask  = 0x4
)

func (r *RegisterIrq0intfType) GetCh2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intfFieldCh2Mask) != 0
}

func (r *RegisterIrq0intfType) SetCh2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0intfFieldCh2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0intfFieldCh2Mask)
	}
}

const (
	RegisterIrq0intfFieldCh3Shift = 3
	RegisterIrq0intfFieldCh3Mask  = 0x8
)

func (r *RegisterIrq0intfType) GetCh3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intfFieldCh3Mask) != 0
}

func (r *RegisterIrq0intfType) SetCh3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0intfFieldCh3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0intfFieldCh3Mask)
	}
}

const (
	RegisterIrq0intfFieldCh4Shift = 4
	RegisterIrq0intfFieldCh4Mask  = 0x10
)

func (r *RegisterIrq0intfType) GetCh4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intfFieldCh4Mask) != 0
}

func (r *RegisterIrq0intfType) SetCh4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0intfFieldCh4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0intfFieldCh4Mask)
	}
}

const (
	RegisterIrq0intfFieldCh5Shift = 5
	RegisterIrq0intfFieldCh5Mask  = 0x20
)

func (r *RegisterIrq0intfType) GetCh5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intfFieldCh5Mask) != 0
}

func (r *RegisterIrq0intfType) SetCh5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0intfFieldCh5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0intfFieldCh5Mask)
	}
}

const (
	RegisterIrq0intfFieldCh6Shift = 6
	RegisterIrq0intfFieldCh6Mask  = 0x40
)

func (r *RegisterIrq0intfType) GetCh6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intfFieldCh6Mask) != 0
}

func (r *RegisterIrq0intfType) SetCh6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0intfFieldCh6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0intfFieldCh6Mask)
	}
}

const (
	RegisterIrq0intfFieldCh7Shift = 7
	RegisterIrq0intfFieldCh7Mask  = 0x80
)

func (r *RegisterIrq0intfType) GetCh7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intfFieldCh7Mask) != 0
}

func (r *RegisterIrq0intfType) SetCh7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0intfFieldCh7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0intfFieldCh7Mask)
	}
}

const (
	RegisterIrq0intfFieldCh8Shift = 8
	RegisterIrq0intfFieldCh8Mask  = 0x100
)

func (r *RegisterIrq0intfType) GetCh8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intfFieldCh8Mask) != 0
}

func (r *RegisterIrq0intfType) SetCh8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0intfFieldCh8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0intfFieldCh8Mask)
	}
}

const (
	RegisterIrq0intfFieldCh9Shift = 9
	RegisterIrq0intfFieldCh9Mask  = 0x200
)

func (r *RegisterIrq0intfType) GetCh9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intfFieldCh9Mask) != 0
}

func (r *RegisterIrq0intfType) SetCh9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0intfFieldCh9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0intfFieldCh9Mask)
	}
}

const (
	RegisterIrq0intfFieldCh10Shift = 10
	RegisterIrq0intfFieldCh10Mask  = 0x400
)

func (r *RegisterIrq0intfType) GetCh10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intfFieldCh10Mask) != 0
}

func (r *RegisterIrq0intfType) SetCh10(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0intfFieldCh10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0intfFieldCh10Mask)
	}
}

const (
	RegisterIrq0intfFieldCh11Shift = 11
	RegisterIrq0intfFieldCh11Mask  = 0x800
)

func (r *RegisterIrq0intfType) GetCh11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intfFieldCh11Mask) != 0
}

func (r *RegisterIrq0intfType) SetCh11(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0intfFieldCh11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0intfFieldCh11Mask)
	}
}

// RegisterIrq0intsType Interrupt status after masking & forcing for irq0
type RegisterIrq0intsType uint32

func (r *RegisterIrq0intsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIrq0intsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIrq0intsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIrq0intsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIrq0intsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIrq0intsFieldCh0Shift = 0
	RegisterIrq0intsFieldCh0Mask  = 0x1
)

func (r *RegisterIrq0intsType) GetCh0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intsFieldCh0Mask) != 0
}

const (
	RegisterIrq0intsFieldCh1Shift = 1
	RegisterIrq0intsFieldCh1Mask  = 0x2
)

func (r *RegisterIrq0intsType) GetCh1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intsFieldCh1Mask) != 0
}

const (
	RegisterIrq0intsFieldCh2Shift = 2
	RegisterIrq0intsFieldCh2Mask  = 0x4
)

func (r *RegisterIrq0intsType) GetCh2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intsFieldCh2Mask) != 0
}

const (
	RegisterIrq0intsFieldCh3Shift = 3
	RegisterIrq0intsFieldCh3Mask  = 0x8
)

func (r *RegisterIrq0intsType) GetCh3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intsFieldCh3Mask) != 0
}

const (
	RegisterIrq0intsFieldCh4Shift = 4
	RegisterIrq0intsFieldCh4Mask  = 0x10
)

func (r *RegisterIrq0intsType) GetCh4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intsFieldCh4Mask) != 0
}

const (
	RegisterIrq0intsFieldCh5Shift = 5
	RegisterIrq0intsFieldCh5Mask  = 0x20
)

func (r *RegisterIrq0intsType) GetCh5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intsFieldCh5Mask) != 0
}

const (
	RegisterIrq0intsFieldCh6Shift = 6
	RegisterIrq0intsFieldCh6Mask  = 0x40
)

func (r *RegisterIrq0intsType) GetCh6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intsFieldCh6Mask) != 0
}

const (
	RegisterIrq0intsFieldCh7Shift = 7
	RegisterIrq0intsFieldCh7Mask  = 0x80
)

func (r *RegisterIrq0intsType) GetCh7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intsFieldCh7Mask) != 0
}

const (
	RegisterIrq0intsFieldCh8Shift = 8
	RegisterIrq0intsFieldCh8Mask  = 0x100
)

func (r *RegisterIrq0intsType) GetCh8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intsFieldCh8Mask) != 0
}

const (
	RegisterIrq0intsFieldCh9Shift = 9
	RegisterIrq0intsFieldCh9Mask  = 0x200
)

func (r *RegisterIrq0intsType) GetCh9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intsFieldCh9Mask) != 0
}

const (
	RegisterIrq0intsFieldCh10Shift = 10
	RegisterIrq0intsFieldCh10Mask  = 0x400
)

func (r *RegisterIrq0intsType) GetCh10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intsFieldCh10Mask) != 0
}

const (
	RegisterIrq0intsFieldCh11Shift = 11
	RegisterIrq0intsFieldCh11Mask  = 0x800
)

func (r *RegisterIrq0intsType) GetCh11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intsFieldCh11Mask) != 0
}

// RegisterIrq1inteType Interrupt Enable for irq1
type RegisterIrq1inteType uint32

func (r *RegisterIrq1inteType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIrq1inteType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIrq1inteType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIrq1inteType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIrq1inteType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIrq1inteFieldCh0Shift = 0
	RegisterIrq1inteFieldCh0Mask  = 0x1
)

func (r *RegisterIrq1inteType) GetCh0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1inteFieldCh0Mask) != 0
}

func (r *RegisterIrq1inteType) SetCh0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1inteFieldCh0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1inteFieldCh0Mask)
	}
}

const (
	RegisterIrq1inteFieldCh1Shift = 1
	RegisterIrq1inteFieldCh1Mask  = 0x2
)

func (r *RegisterIrq1inteType) GetCh1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1inteFieldCh1Mask) != 0
}

func (r *RegisterIrq1inteType) SetCh1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1inteFieldCh1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1inteFieldCh1Mask)
	}
}

const (
	RegisterIrq1inteFieldCh2Shift = 2
	RegisterIrq1inteFieldCh2Mask  = 0x4
)

func (r *RegisterIrq1inteType) GetCh2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1inteFieldCh2Mask) != 0
}

func (r *RegisterIrq1inteType) SetCh2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1inteFieldCh2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1inteFieldCh2Mask)
	}
}

const (
	RegisterIrq1inteFieldCh3Shift = 3
	RegisterIrq1inteFieldCh3Mask  = 0x8
)

func (r *RegisterIrq1inteType) GetCh3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1inteFieldCh3Mask) != 0
}

func (r *RegisterIrq1inteType) SetCh3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1inteFieldCh3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1inteFieldCh3Mask)
	}
}

const (
	RegisterIrq1inteFieldCh4Shift = 4
	RegisterIrq1inteFieldCh4Mask  = 0x10
)

func (r *RegisterIrq1inteType) GetCh4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1inteFieldCh4Mask) != 0
}

func (r *RegisterIrq1inteType) SetCh4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1inteFieldCh4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1inteFieldCh4Mask)
	}
}

const (
	RegisterIrq1inteFieldCh5Shift = 5
	RegisterIrq1inteFieldCh5Mask  = 0x20
)

func (r *RegisterIrq1inteType) GetCh5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1inteFieldCh5Mask) != 0
}

func (r *RegisterIrq1inteType) SetCh5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1inteFieldCh5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1inteFieldCh5Mask)
	}
}

const (
	RegisterIrq1inteFieldCh6Shift = 6
	RegisterIrq1inteFieldCh6Mask  = 0x40
)

func (r *RegisterIrq1inteType) GetCh6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1inteFieldCh6Mask) != 0
}

func (r *RegisterIrq1inteType) SetCh6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1inteFieldCh6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1inteFieldCh6Mask)
	}
}

const (
	RegisterIrq1inteFieldCh7Shift = 7
	RegisterIrq1inteFieldCh7Mask  = 0x80
)

func (r *RegisterIrq1inteType) GetCh7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1inteFieldCh7Mask) != 0
}

func (r *RegisterIrq1inteType) SetCh7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1inteFieldCh7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1inteFieldCh7Mask)
	}
}

const (
	RegisterIrq1inteFieldCh8Shift = 8
	RegisterIrq1inteFieldCh8Mask  = 0x100
)

func (r *RegisterIrq1inteType) GetCh8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1inteFieldCh8Mask) != 0
}

func (r *RegisterIrq1inteType) SetCh8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1inteFieldCh8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1inteFieldCh8Mask)
	}
}

const (
	RegisterIrq1inteFieldCh9Shift = 9
	RegisterIrq1inteFieldCh9Mask  = 0x200
)

func (r *RegisterIrq1inteType) GetCh9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1inteFieldCh9Mask) != 0
}

func (r *RegisterIrq1inteType) SetCh9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1inteFieldCh9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1inteFieldCh9Mask)
	}
}

const (
	RegisterIrq1inteFieldCh10Shift = 10
	RegisterIrq1inteFieldCh10Mask  = 0x400
)

func (r *RegisterIrq1inteType) GetCh10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1inteFieldCh10Mask) != 0
}

func (r *RegisterIrq1inteType) SetCh10(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1inteFieldCh10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1inteFieldCh10Mask)
	}
}

const (
	RegisterIrq1inteFieldCh11Shift = 11
	RegisterIrq1inteFieldCh11Mask  = 0x800
)

func (r *RegisterIrq1inteType) GetCh11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1inteFieldCh11Mask) != 0
}

func (r *RegisterIrq1inteType) SetCh11(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1inteFieldCh11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1inteFieldCh11Mask)
	}
}

// RegisterIrq1intfType Interrupt Force for irq1
type RegisterIrq1intfType uint32

func (r *RegisterIrq1intfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIrq1intfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIrq1intfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIrq1intfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIrq1intfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIrq1intfFieldCh0Shift = 0
	RegisterIrq1intfFieldCh0Mask  = 0x1
)

func (r *RegisterIrq1intfType) GetCh0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intfFieldCh0Mask) != 0
}

func (r *RegisterIrq1intfType) SetCh0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1intfFieldCh0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1intfFieldCh0Mask)
	}
}

const (
	RegisterIrq1intfFieldCh1Shift = 1
	RegisterIrq1intfFieldCh1Mask  = 0x2
)

func (r *RegisterIrq1intfType) GetCh1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intfFieldCh1Mask) != 0
}

func (r *RegisterIrq1intfType) SetCh1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1intfFieldCh1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1intfFieldCh1Mask)
	}
}

const (
	RegisterIrq1intfFieldCh2Shift = 2
	RegisterIrq1intfFieldCh2Mask  = 0x4
)

func (r *RegisterIrq1intfType) GetCh2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intfFieldCh2Mask) != 0
}

func (r *RegisterIrq1intfType) SetCh2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1intfFieldCh2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1intfFieldCh2Mask)
	}
}

const (
	RegisterIrq1intfFieldCh3Shift = 3
	RegisterIrq1intfFieldCh3Mask  = 0x8
)

func (r *RegisterIrq1intfType) GetCh3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intfFieldCh3Mask) != 0
}

func (r *RegisterIrq1intfType) SetCh3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1intfFieldCh3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1intfFieldCh3Mask)
	}
}

const (
	RegisterIrq1intfFieldCh4Shift = 4
	RegisterIrq1intfFieldCh4Mask  = 0x10
)

func (r *RegisterIrq1intfType) GetCh4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intfFieldCh4Mask) != 0
}

func (r *RegisterIrq1intfType) SetCh4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1intfFieldCh4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1intfFieldCh4Mask)
	}
}

const (
	RegisterIrq1intfFieldCh5Shift = 5
	RegisterIrq1intfFieldCh5Mask  = 0x20
)

func (r *RegisterIrq1intfType) GetCh5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intfFieldCh5Mask) != 0
}

func (r *RegisterIrq1intfType) SetCh5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1intfFieldCh5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1intfFieldCh5Mask)
	}
}

const (
	RegisterIrq1intfFieldCh6Shift = 6
	RegisterIrq1intfFieldCh6Mask  = 0x40
)

func (r *RegisterIrq1intfType) GetCh6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intfFieldCh6Mask) != 0
}

func (r *RegisterIrq1intfType) SetCh6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1intfFieldCh6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1intfFieldCh6Mask)
	}
}

const (
	RegisterIrq1intfFieldCh7Shift = 7
	RegisterIrq1intfFieldCh7Mask  = 0x80
)

func (r *RegisterIrq1intfType) GetCh7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intfFieldCh7Mask) != 0
}

func (r *RegisterIrq1intfType) SetCh7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1intfFieldCh7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1intfFieldCh7Mask)
	}
}

const (
	RegisterIrq1intfFieldCh8Shift = 8
	RegisterIrq1intfFieldCh8Mask  = 0x100
)

func (r *RegisterIrq1intfType) GetCh8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intfFieldCh8Mask) != 0
}

func (r *RegisterIrq1intfType) SetCh8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1intfFieldCh8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1intfFieldCh8Mask)
	}
}

const (
	RegisterIrq1intfFieldCh9Shift = 9
	RegisterIrq1intfFieldCh9Mask  = 0x200
)

func (r *RegisterIrq1intfType) GetCh9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intfFieldCh9Mask) != 0
}

func (r *RegisterIrq1intfType) SetCh9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1intfFieldCh9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1intfFieldCh9Mask)
	}
}

const (
	RegisterIrq1intfFieldCh10Shift = 10
	RegisterIrq1intfFieldCh10Mask  = 0x400
)

func (r *RegisterIrq1intfType) GetCh10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intfFieldCh10Mask) != 0
}

func (r *RegisterIrq1intfType) SetCh10(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1intfFieldCh10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1intfFieldCh10Mask)
	}
}

const (
	RegisterIrq1intfFieldCh11Shift = 11
	RegisterIrq1intfFieldCh11Mask  = 0x800
)

func (r *RegisterIrq1intfType) GetCh11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intfFieldCh11Mask) != 0
}

func (r *RegisterIrq1intfType) SetCh11(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1intfFieldCh11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1intfFieldCh11Mask)
	}
}

// RegisterIrq1intsType Interrupt status after masking & forcing for irq1
type RegisterIrq1intsType uint32

func (r *RegisterIrq1intsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIrq1intsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIrq1intsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIrq1intsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIrq1intsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIrq1intsFieldCh0Shift = 0
	RegisterIrq1intsFieldCh0Mask  = 0x1
)

func (r *RegisterIrq1intsType) GetCh0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intsFieldCh0Mask) != 0
}

const (
	RegisterIrq1intsFieldCh1Shift = 1
	RegisterIrq1intsFieldCh1Mask  = 0x2
)

func (r *RegisterIrq1intsType) GetCh1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intsFieldCh1Mask) != 0
}

const (
	RegisterIrq1intsFieldCh2Shift = 2
	RegisterIrq1intsFieldCh2Mask  = 0x4
)

func (r *RegisterIrq1intsType) GetCh2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intsFieldCh2Mask) != 0
}

const (
	RegisterIrq1intsFieldCh3Shift = 3
	RegisterIrq1intsFieldCh3Mask  = 0x8
)

func (r *RegisterIrq1intsType) GetCh3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intsFieldCh3Mask) != 0
}

const (
	RegisterIrq1intsFieldCh4Shift = 4
	RegisterIrq1intsFieldCh4Mask  = 0x10
)

func (r *RegisterIrq1intsType) GetCh4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intsFieldCh4Mask) != 0
}

const (
	RegisterIrq1intsFieldCh5Shift = 5
	RegisterIrq1intsFieldCh5Mask  = 0x20
)

func (r *RegisterIrq1intsType) GetCh5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intsFieldCh5Mask) != 0
}

const (
	RegisterIrq1intsFieldCh6Shift = 6
	RegisterIrq1intsFieldCh6Mask  = 0x40
)

func (r *RegisterIrq1intsType) GetCh6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intsFieldCh6Mask) != 0
}

const (
	RegisterIrq1intsFieldCh7Shift = 7
	RegisterIrq1intsFieldCh7Mask  = 0x80
)

func (r *RegisterIrq1intsType) GetCh7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intsFieldCh7Mask) != 0
}

const (
	RegisterIrq1intsFieldCh8Shift = 8
	RegisterIrq1intsFieldCh8Mask  = 0x100
)

func (r *RegisterIrq1intsType) GetCh8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intsFieldCh8Mask) != 0
}

const (
	RegisterIrq1intsFieldCh9Shift = 9
	RegisterIrq1intsFieldCh9Mask  = 0x200
)

func (r *RegisterIrq1intsType) GetCh9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intsFieldCh9Mask) != 0
}

const (
	RegisterIrq1intsFieldCh10Shift = 10
	RegisterIrq1intsFieldCh10Mask  = 0x400
)

func (r *RegisterIrq1intsType) GetCh10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intsFieldCh10Mask) != 0
}

const (
	RegisterIrq1intsFieldCh11Shift = 11
	RegisterIrq1intsFieldCh11Mask  = 0x800
)

func (r *RegisterIrq1intsType) GetCh11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intsFieldCh11Mask) != 0
}
