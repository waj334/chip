//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && rp2040

package io_qspi

import (
	"unsafe"
	"volatile"
)

var (
	IoQspi = (*_ioQspi)(unsafe.Pointer(uintptr(0x40018000)))
)

type _ioQspi struct {
	Gpioqspisclkstatus RegisterGpioqspisclkstatusType
	Gpioqspisclkctrl   RegisterGpioqspisclkctrlType
	Gpioqspissstatus   RegisterGpioqspissstatusType
	Gpioqspissctrl     RegisterGpioqspissctrlType
	Gpioqspisd0status  RegisterGpioqspisd0statusType
	Gpioqspisd0ctrl    RegisterGpioqspisd0ctrlType
	Gpioqspisd1status  RegisterGpioqspisd1statusType
	Gpioqspisd1ctrl    RegisterGpioqspisd1ctrlType
	Gpioqspisd2status  RegisterGpioqspisd2statusType
	Gpioqspisd2ctrl    RegisterGpioqspisd2ctrlType
	Gpioqspisd3status  RegisterGpioqspisd3statusType
	Gpioqspisd3ctrl    RegisterGpioqspisd3ctrlType
	Intr               RegisterIntrType
	Proc0inte          RegisterProc0inteType
	Proc0intf          RegisterProc0intfType
	Proc0ints          RegisterProc0intsType
	Proc1inte          RegisterProc1inteType
	Proc1intf          RegisterProc1intfType
	Proc1ints          RegisterProc1intsType
	Dormantwakeinte    RegisterDormantwakeinteType
	Dormantwakeintf    RegisterDormantwakeintfType
	Dormantwakeints    RegisterDormantwakeintsType
}

// RegisterGpioqspisclkstatusType GPIO status
type RegisterGpioqspisclkstatusType uint32

func (r *RegisterGpioqspisclkstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpioqspisclkstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpioqspisclkstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpioqspisclkstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpioqspisclkstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpioqspisclkstatusFieldOutfromperiShift = 8
	RegisterGpioqspisclkstatusFieldOutfromperiMask  = 0x100
)

// GetOutfromperi output signal from selected peripheral, before register override is applied
func (r *RegisterGpioqspisclkstatusType) GetOutfromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisclkstatusFieldOutfromperiMask) != 0
}

const (
	RegisterGpioqspisclkstatusFieldOuttopadShift = 9
	RegisterGpioqspisclkstatusFieldOuttopadMask  = 0x200
)

// GetOuttopad output signal to pad after register override is applied
func (r *RegisterGpioqspisclkstatusType) GetOuttopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisclkstatusFieldOuttopadMask) != 0
}

const (
	RegisterGpioqspisclkstatusFieldOefromperiShift = 12
	RegisterGpioqspisclkstatusFieldOefromperiMask  = 0x1000
)

// GetOefromperi output enable from selected peripheral, before register override is applied
func (r *RegisterGpioqspisclkstatusType) GetOefromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisclkstatusFieldOefromperiMask) != 0
}

const (
	RegisterGpioqspisclkstatusFieldOetopadShift = 13
	RegisterGpioqspisclkstatusFieldOetopadMask  = 0x2000
)

// GetOetopad output enable to pad after register override is applied
func (r *RegisterGpioqspisclkstatusType) GetOetopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisclkstatusFieldOetopadMask) != 0
}

const (
	RegisterGpioqspisclkstatusFieldInfrompadShift = 17
	RegisterGpioqspisclkstatusFieldInfrompadMask  = 0x20000
)

// GetInfrompad input signal from pad, before override is applied
func (r *RegisterGpioqspisclkstatusType) GetInfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisclkstatusFieldInfrompadMask) != 0
}

const (
	RegisterGpioqspisclkstatusFieldIntoperiShift = 19
	RegisterGpioqspisclkstatusFieldIntoperiMask  = 0x80000
)

// GetIntoperi input signal to peripheral, after override is applied
func (r *RegisterGpioqspisclkstatusType) GetIntoperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisclkstatusFieldIntoperiMask) != 0
}

const (
	RegisterGpioqspisclkstatusFieldIrqfrompadShift = 24
	RegisterGpioqspisclkstatusFieldIrqfrompadMask  = 0x1000000
)

// GetIrqfrompad interrupt from pad before override is applied
func (r *RegisterGpioqspisclkstatusType) GetIrqfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisclkstatusFieldIrqfrompadMask) != 0
}

const (
	RegisterGpioqspisclkstatusFieldIrqtoprocShift = 26
	RegisterGpioqspisclkstatusFieldIrqtoprocMask  = 0x4000000
)

// GetIrqtoproc interrupt to processors, after override is applied
func (r *RegisterGpioqspisclkstatusType) GetIrqtoproc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisclkstatusFieldIrqtoprocMask) != 0
}

// RegisterGpioqspisclkctrlType GPIO control including function select and overrides.
type RegisterGpioqspisclkctrlType uint32

func (r *RegisterGpioqspisclkctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpioqspisclkctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpioqspisclkctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpioqspisclkctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpioqspisclkctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpioqspisclkctrlFieldFuncselEnumType uint8

const (
	RegisterGpioqspisclkctrlFieldFuncselEnumXip_sclk RegisterGpioqspisclkctrlFieldFuncselEnumType = 0x0
	RegisterGpioqspisclkctrlFieldFuncselEnumSio_30   RegisterGpioqspisclkctrlFieldFuncselEnumType = 0x5
	RegisterGpioqspisclkctrlFieldFuncselEnumNull     RegisterGpioqspisclkctrlFieldFuncselEnumType = 0x1f

	RegisterGpioqspisclkctrlFieldFuncselShift = 0
	RegisterGpioqspisclkctrlFieldFuncselMask  = 0x1f
)

// GetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpioqspisclkctrlType) GetFuncsel() RegisterGpioqspisclkctrlFieldFuncselEnumType {
	return RegisterGpioqspisclkctrlFieldFuncselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisclkctrlFieldFuncselMask) >> RegisterGpioqspisclkctrlFieldFuncselShift)
}

// SetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpioqspisclkctrlType) SetFuncsel(value RegisterGpioqspisclkctrlFieldFuncselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisclkctrlFieldFuncselMask)|(uint32(value)<<RegisterGpioqspisclkctrlFieldFuncselShift))
}

type RegisterGpioqspisclkctrlFieldOutoverEnumType uint8

const (
	// RegisterGpioqspisclkctrlFieldOutoverEnumNormal drive output from peripheral signal selected by funcsel
	RegisterGpioqspisclkctrlFieldOutoverEnumNormal RegisterGpioqspisclkctrlFieldOutoverEnumType = 0x0

	// RegisterGpioqspisclkctrlFieldOutoverEnumInvert drive output from inverse of peripheral signal selected by funcsel
	RegisterGpioqspisclkctrlFieldOutoverEnumInvert RegisterGpioqspisclkctrlFieldOutoverEnumType = 0x1

	// RegisterGpioqspisclkctrlFieldOutoverEnumLow drive output low
	RegisterGpioqspisclkctrlFieldOutoverEnumLow RegisterGpioqspisclkctrlFieldOutoverEnumType = 0x2

	// RegisterGpioqspisclkctrlFieldOutoverEnumHigh drive output high
	RegisterGpioqspisclkctrlFieldOutoverEnumHigh RegisterGpioqspisclkctrlFieldOutoverEnumType = 0x3

	RegisterGpioqspisclkctrlFieldOutoverShift = 8
	RegisterGpioqspisclkctrlFieldOutoverMask  = 0x300
)

func (r *RegisterGpioqspisclkctrlType) GetOutover() RegisterGpioqspisclkctrlFieldOutoverEnumType {
	return RegisterGpioqspisclkctrlFieldOutoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisclkctrlFieldOutoverMask) >> RegisterGpioqspisclkctrlFieldOutoverShift)
}

func (r *RegisterGpioqspisclkctrlType) SetOutover(value RegisterGpioqspisclkctrlFieldOutoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisclkctrlFieldOutoverMask)|(uint32(value)<<RegisterGpioqspisclkctrlFieldOutoverShift))
}

type RegisterGpioqspisclkctrlFieldOeoverEnumType uint8

const (
	// RegisterGpioqspisclkctrlFieldOeoverEnumNormal drive output enable from peripheral signal selected by funcsel
	RegisterGpioqspisclkctrlFieldOeoverEnumNormal RegisterGpioqspisclkctrlFieldOeoverEnumType = 0x0

	// RegisterGpioqspisclkctrlFieldOeoverEnumInvert drive output enable from inverse of peripheral signal selected by funcsel
	RegisterGpioqspisclkctrlFieldOeoverEnumInvert RegisterGpioqspisclkctrlFieldOeoverEnumType = 0x1

	// RegisterGpioqspisclkctrlFieldOeoverEnumDisable disable output
	RegisterGpioqspisclkctrlFieldOeoverEnumDisable RegisterGpioqspisclkctrlFieldOeoverEnumType = 0x2

	// RegisterGpioqspisclkctrlFieldOeoverEnumEnable enable output
	RegisterGpioqspisclkctrlFieldOeoverEnumEnable RegisterGpioqspisclkctrlFieldOeoverEnumType = 0x3

	RegisterGpioqspisclkctrlFieldOeoverShift = 12
	RegisterGpioqspisclkctrlFieldOeoverMask  = 0x3000
)

func (r *RegisterGpioqspisclkctrlType) GetOeover() RegisterGpioqspisclkctrlFieldOeoverEnumType {
	return RegisterGpioqspisclkctrlFieldOeoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisclkctrlFieldOeoverMask) >> RegisterGpioqspisclkctrlFieldOeoverShift)
}

func (r *RegisterGpioqspisclkctrlType) SetOeover(value RegisterGpioqspisclkctrlFieldOeoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisclkctrlFieldOeoverMask)|(uint32(value)<<RegisterGpioqspisclkctrlFieldOeoverShift))
}

type RegisterGpioqspisclkctrlFieldInoverEnumType uint8

const (
	// RegisterGpioqspisclkctrlFieldInoverEnumNormal don't invert the peri input
	RegisterGpioqspisclkctrlFieldInoverEnumNormal RegisterGpioqspisclkctrlFieldInoverEnumType = 0x0

	// RegisterGpioqspisclkctrlFieldInoverEnumInvert invert the peri input
	RegisterGpioqspisclkctrlFieldInoverEnumInvert RegisterGpioqspisclkctrlFieldInoverEnumType = 0x1

	// RegisterGpioqspisclkctrlFieldInoverEnumLow drive peri input low
	RegisterGpioqspisclkctrlFieldInoverEnumLow RegisterGpioqspisclkctrlFieldInoverEnumType = 0x2

	// RegisterGpioqspisclkctrlFieldInoverEnumHigh drive peri input high
	RegisterGpioqspisclkctrlFieldInoverEnumHigh RegisterGpioqspisclkctrlFieldInoverEnumType = 0x3

	RegisterGpioqspisclkctrlFieldInoverShift = 16
	RegisterGpioqspisclkctrlFieldInoverMask  = 0x30000
)

func (r *RegisterGpioqspisclkctrlType) GetInover() RegisterGpioqspisclkctrlFieldInoverEnumType {
	return RegisterGpioqspisclkctrlFieldInoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisclkctrlFieldInoverMask) >> RegisterGpioqspisclkctrlFieldInoverShift)
}

func (r *RegisterGpioqspisclkctrlType) SetInover(value RegisterGpioqspisclkctrlFieldInoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisclkctrlFieldInoverMask)|(uint32(value)<<RegisterGpioqspisclkctrlFieldInoverShift))
}

type RegisterGpioqspisclkctrlFieldIrqoverEnumType uint8

const (
	// RegisterGpioqspisclkctrlFieldIrqoverEnumNormal don't invert the interrupt
	RegisterGpioqspisclkctrlFieldIrqoverEnumNormal RegisterGpioqspisclkctrlFieldIrqoverEnumType = 0x0

	// RegisterGpioqspisclkctrlFieldIrqoverEnumInvert invert the interrupt
	RegisterGpioqspisclkctrlFieldIrqoverEnumInvert RegisterGpioqspisclkctrlFieldIrqoverEnumType = 0x1

	// RegisterGpioqspisclkctrlFieldIrqoverEnumLow drive interrupt low
	RegisterGpioqspisclkctrlFieldIrqoverEnumLow RegisterGpioqspisclkctrlFieldIrqoverEnumType = 0x2

	// RegisterGpioqspisclkctrlFieldIrqoverEnumHigh drive interrupt high
	RegisterGpioqspisclkctrlFieldIrqoverEnumHigh RegisterGpioqspisclkctrlFieldIrqoverEnumType = 0x3

	RegisterGpioqspisclkctrlFieldIrqoverShift = 28
	RegisterGpioqspisclkctrlFieldIrqoverMask  = 0x30000000
)

func (r *RegisterGpioqspisclkctrlType) GetIrqover() RegisterGpioqspisclkctrlFieldIrqoverEnumType {
	return RegisterGpioqspisclkctrlFieldIrqoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisclkctrlFieldIrqoverMask) >> RegisterGpioqspisclkctrlFieldIrqoverShift)
}

func (r *RegisterGpioqspisclkctrlType) SetIrqover(value RegisterGpioqspisclkctrlFieldIrqoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisclkctrlFieldIrqoverMask)|(uint32(value)<<RegisterGpioqspisclkctrlFieldIrqoverShift))
}

// RegisterGpioqspissstatusType GPIO status
type RegisterGpioqspissstatusType uint32

func (r *RegisterGpioqspissstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpioqspissstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpioqspissstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpioqspissstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpioqspissstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpioqspissstatusFieldOutfromperiShift = 8
	RegisterGpioqspissstatusFieldOutfromperiMask  = 0x100
)

// GetOutfromperi output signal from selected peripheral, before register override is applied
func (r *RegisterGpioqspissstatusType) GetOutfromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspissstatusFieldOutfromperiMask) != 0
}

const (
	RegisterGpioqspissstatusFieldOuttopadShift = 9
	RegisterGpioqspissstatusFieldOuttopadMask  = 0x200
)

// GetOuttopad output signal to pad after register override is applied
func (r *RegisterGpioqspissstatusType) GetOuttopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspissstatusFieldOuttopadMask) != 0
}

const (
	RegisterGpioqspissstatusFieldOefromperiShift = 12
	RegisterGpioqspissstatusFieldOefromperiMask  = 0x1000
)

// GetOefromperi output enable from selected peripheral, before register override is applied
func (r *RegisterGpioqspissstatusType) GetOefromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspissstatusFieldOefromperiMask) != 0
}

const (
	RegisterGpioqspissstatusFieldOetopadShift = 13
	RegisterGpioqspissstatusFieldOetopadMask  = 0x2000
)

// GetOetopad output enable to pad after register override is applied
func (r *RegisterGpioqspissstatusType) GetOetopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspissstatusFieldOetopadMask) != 0
}

const (
	RegisterGpioqspissstatusFieldInfrompadShift = 17
	RegisterGpioqspissstatusFieldInfrompadMask  = 0x20000
)

// GetInfrompad input signal from pad, before override is applied
func (r *RegisterGpioqspissstatusType) GetInfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspissstatusFieldInfrompadMask) != 0
}

const (
	RegisterGpioqspissstatusFieldIntoperiShift = 19
	RegisterGpioqspissstatusFieldIntoperiMask  = 0x80000
)

// GetIntoperi input signal to peripheral, after override is applied
func (r *RegisterGpioqspissstatusType) GetIntoperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspissstatusFieldIntoperiMask) != 0
}

const (
	RegisterGpioqspissstatusFieldIrqfrompadShift = 24
	RegisterGpioqspissstatusFieldIrqfrompadMask  = 0x1000000
)

// GetIrqfrompad interrupt from pad before override is applied
func (r *RegisterGpioqspissstatusType) GetIrqfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspissstatusFieldIrqfrompadMask) != 0
}

const (
	RegisterGpioqspissstatusFieldIrqtoprocShift = 26
	RegisterGpioqspissstatusFieldIrqtoprocMask  = 0x4000000
)

// GetIrqtoproc interrupt to processors, after override is applied
func (r *RegisterGpioqspissstatusType) GetIrqtoproc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspissstatusFieldIrqtoprocMask) != 0
}

// RegisterGpioqspissctrlType GPIO control including function select and overrides.
type RegisterGpioqspissctrlType uint32

func (r *RegisterGpioqspissctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpioqspissctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpioqspissctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpioqspissctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpioqspissctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpioqspissctrlFieldFuncselEnumType uint8

const (
	RegisterGpioqspissctrlFieldFuncselEnumXip_ss_n RegisterGpioqspissctrlFieldFuncselEnumType = 0x0
	RegisterGpioqspissctrlFieldFuncselEnumSio_31   RegisterGpioqspissctrlFieldFuncselEnumType = 0x5
	RegisterGpioqspissctrlFieldFuncselEnumNull     RegisterGpioqspissctrlFieldFuncselEnumType = 0x1f

	RegisterGpioqspissctrlFieldFuncselShift = 0
	RegisterGpioqspissctrlFieldFuncselMask  = 0x1f
)

// GetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpioqspissctrlType) GetFuncsel() RegisterGpioqspissctrlFieldFuncselEnumType {
	return RegisterGpioqspissctrlFieldFuncselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspissctrlFieldFuncselMask) >> RegisterGpioqspissctrlFieldFuncselShift)
}

// SetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpioqspissctrlType) SetFuncsel(value RegisterGpioqspissctrlFieldFuncselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspissctrlFieldFuncselMask)|(uint32(value)<<RegisterGpioqspissctrlFieldFuncselShift))
}

type RegisterGpioqspissctrlFieldOutoverEnumType uint8

const (
	// RegisterGpioqspissctrlFieldOutoverEnumNormal drive output from peripheral signal selected by funcsel
	RegisterGpioqspissctrlFieldOutoverEnumNormal RegisterGpioqspissctrlFieldOutoverEnumType = 0x0

	// RegisterGpioqspissctrlFieldOutoverEnumInvert drive output from inverse of peripheral signal selected by funcsel
	RegisterGpioqspissctrlFieldOutoverEnumInvert RegisterGpioqspissctrlFieldOutoverEnumType = 0x1

	// RegisterGpioqspissctrlFieldOutoverEnumLow drive output low
	RegisterGpioqspissctrlFieldOutoverEnumLow RegisterGpioqspissctrlFieldOutoverEnumType = 0x2

	// RegisterGpioqspissctrlFieldOutoverEnumHigh drive output high
	RegisterGpioqspissctrlFieldOutoverEnumHigh RegisterGpioqspissctrlFieldOutoverEnumType = 0x3

	RegisterGpioqspissctrlFieldOutoverShift = 8
	RegisterGpioqspissctrlFieldOutoverMask  = 0x300
)

func (r *RegisterGpioqspissctrlType) GetOutover() RegisterGpioqspissctrlFieldOutoverEnumType {
	return RegisterGpioqspissctrlFieldOutoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspissctrlFieldOutoverMask) >> RegisterGpioqspissctrlFieldOutoverShift)
}

func (r *RegisterGpioqspissctrlType) SetOutover(value RegisterGpioqspissctrlFieldOutoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspissctrlFieldOutoverMask)|(uint32(value)<<RegisterGpioqspissctrlFieldOutoverShift))
}

type RegisterGpioqspissctrlFieldOeoverEnumType uint8

const (
	// RegisterGpioqspissctrlFieldOeoverEnumNormal drive output enable from peripheral signal selected by funcsel
	RegisterGpioqspissctrlFieldOeoverEnumNormal RegisterGpioqspissctrlFieldOeoverEnumType = 0x0

	// RegisterGpioqspissctrlFieldOeoverEnumInvert drive output enable from inverse of peripheral signal selected by funcsel
	RegisterGpioqspissctrlFieldOeoverEnumInvert RegisterGpioqspissctrlFieldOeoverEnumType = 0x1

	// RegisterGpioqspissctrlFieldOeoverEnumDisable disable output
	RegisterGpioqspissctrlFieldOeoverEnumDisable RegisterGpioqspissctrlFieldOeoverEnumType = 0x2

	// RegisterGpioqspissctrlFieldOeoverEnumEnable enable output
	RegisterGpioqspissctrlFieldOeoverEnumEnable RegisterGpioqspissctrlFieldOeoverEnumType = 0x3

	RegisterGpioqspissctrlFieldOeoverShift = 12
	RegisterGpioqspissctrlFieldOeoverMask  = 0x3000
)

func (r *RegisterGpioqspissctrlType) GetOeover() RegisterGpioqspissctrlFieldOeoverEnumType {
	return RegisterGpioqspissctrlFieldOeoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspissctrlFieldOeoverMask) >> RegisterGpioqspissctrlFieldOeoverShift)
}

func (r *RegisterGpioqspissctrlType) SetOeover(value RegisterGpioqspissctrlFieldOeoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspissctrlFieldOeoverMask)|(uint32(value)<<RegisterGpioqspissctrlFieldOeoverShift))
}

type RegisterGpioqspissctrlFieldInoverEnumType uint8

const (
	// RegisterGpioqspissctrlFieldInoverEnumNormal don't invert the peri input
	RegisterGpioqspissctrlFieldInoverEnumNormal RegisterGpioqspissctrlFieldInoverEnumType = 0x0

	// RegisterGpioqspissctrlFieldInoverEnumInvert invert the peri input
	RegisterGpioqspissctrlFieldInoverEnumInvert RegisterGpioqspissctrlFieldInoverEnumType = 0x1

	// RegisterGpioqspissctrlFieldInoverEnumLow drive peri input low
	RegisterGpioqspissctrlFieldInoverEnumLow RegisterGpioqspissctrlFieldInoverEnumType = 0x2

	// RegisterGpioqspissctrlFieldInoverEnumHigh drive peri input high
	RegisterGpioqspissctrlFieldInoverEnumHigh RegisterGpioqspissctrlFieldInoverEnumType = 0x3

	RegisterGpioqspissctrlFieldInoverShift = 16
	RegisterGpioqspissctrlFieldInoverMask  = 0x30000
)

func (r *RegisterGpioqspissctrlType) GetInover() RegisterGpioqspissctrlFieldInoverEnumType {
	return RegisterGpioqspissctrlFieldInoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspissctrlFieldInoverMask) >> RegisterGpioqspissctrlFieldInoverShift)
}

func (r *RegisterGpioqspissctrlType) SetInover(value RegisterGpioqspissctrlFieldInoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspissctrlFieldInoverMask)|(uint32(value)<<RegisterGpioqspissctrlFieldInoverShift))
}

type RegisterGpioqspissctrlFieldIrqoverEnumType uint8

const (
	// RegisterGpioqspissctrlFieldIrqoverEnumNormal don't invert the interrupt
	RegisterGpioqspissctrlFieldIrqoverEnumNormal RegisterGpioqspissctrlFieldIrqoverEnumType = 0x0

	// RegisterGpioqspissctrlFieldIrqoverEnumInvert invert the interrupt
	RegisterGpioqspissctrlFieldIrqoverEnumInvert RegisterGpioqspissctrlFieldIrqoverEnumType = 0x1

	// RegisterGpioqspissctrlFieldIrqoverEnumLow drive interrupt low
	RegisterGpioqspissctrlFieldIrqoverEnumLow RegisterGpioqspissctrlFieldIrqoverEnumType = 0x2

	// RegisterGpioqspissctrlFieldIrqoverEnumHigh drive interrupt high
	RegisterGpioqspissctrlFieldIrqoverEnumHigh RegisterGpioqspissctrlFieldIrqoverEnumType = 0x3

	RegisterGpioqspissctrlFieldIrqoverShift = 28
	RegisterGpioqspissctrlFieldIrqoverMask  = 0x30000000
)

func (r *RegisterGpioqspissctrlType) GetIrqover() RegisterGpioqspissctrlFieldIrqoverEnumType {
	return RegisterGpioqspissctrlFieldIrqoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspissctrlFieldIrqoverMask) >> RegisterGpioqspissctrlFieldIrqoverShift)
}

func (r *RegisterGpioqspissctrlType) SetIrqover(value RegisterGpioqspissctrlFieldIrqoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspissctrlFieldIrqoverMask)|(uint32(value)<<RegisterGpioqspissctrlFieldIrqoverShift))
}

// RegisterGpioqspisd0statusType GPIO status
type RegisterGpioqspisd0statusType uint32

func (r *RegisterGpioqspisd0statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpioqspisd0statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpioqspisd0statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpioqspisd0statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpioqspisd0statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpioqspisd0statusFieldOutfromperiShift = 8
	RegisterGpioqspisd0statusFieldOutfromperiMask  = 0x100
)

// GetOutfromperi output signal from selected peripheral, before register override is applied
func (r *RegisterGpioqspisd0statusType) GetOutfromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd0statusFieldOutfromperiMask) != 0
}

const (
	RegisterGpioqspisd0statusFieldOuttopadShift = 9
	RegisterGpioqspisd0statusFieldOuttopadMask  = 0x200
)

// GetOuttopad output signal to pad after register override is applied
func (r *RegisterGpioqspisd0statusType) GetOuttopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd0statusFieldOuttopadMask) != 0
}

const (
	RegisterGpioqspisd0statusFieldOefromperiShift = 12
	RegisterGpioqspisd0statusFieldOefromperiMask  = 0x1000
)

// GetOefromperi output enable from selected peripheral, before register override is applied
func (r *RegisterGpioqspisd0statusType) GetOefromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd0statusFieldOefromperiMask) != 0
}

const (
	RegisterGpioqspisd0statusFieldOetopadShift = 13
	RegisterGpioqspisd0statusFieldOetopadMask  = 0x2000
)

// GetOetopad output enable to pad after register override is applied
func (r *RegisterGpioqspisd0statusType) GetOetopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd0statusFieldOetopadMask) != 0
}

const (
	RegisterGpioqspisd0statusFieldInfrompadShift = 17
	RegisterGpioqspisd0statusFieldInfrompadMask  = 0x20000
)

// GetInfrompad input signal from pad, before override is applied
func (r *RegisterGpioqspisd0statusType) GetInfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd0statusFieldInfrompadMask) != 0
}

const (
	RegisterGpioqspisd0statusFieldIntoperiShift = 19
	RegisterGpioqspisd0statusFieldIntoperiMask  = 0x80000
)

// GetIntoperi input signal to peripheral, after override is applied
func (r *RegisterGpioqspisd0statusType) GetIntoperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd0statusFieldIntoperiMask) != 0
}

const (
	RegisterGpioqspisd0statusFieldIrqfrompadShift = 24
	RegisterGpioqspisd0statusFieldIrqfrompadMask  = 0x1000000
)

// GetIrqfrompad interrupt from pad before override is applied
func (r *RegisterGpioqspisd0statusType) GetIrqfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd0statusFieldIrqfrompadMask) != 0
}

const (
	RegisterGpioqspisd0statusFieldIrqtoprocShift = 26
	RegisterGpioqspisd0statusFieldIrqtoprocMask  = 0x4000000
)

// GetIrqtoproc interrupt to processors, after override is applied
func (r *RegisterGpioqspisd0statusType) GetIrqtoproc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd0statusFieldIrqtoprocMask) != 0
}

// RegisterGpioqspisd0ctrlType GPIO control including function select and overrides.
type RegisterGpioqspisd0ctrlType uint32

func (r *RegisterGpioqspisd0ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpioqspisd0ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpioqspisd0ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpioqspisd0ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpioqspisd0ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpioqspisd0ctrlFieldFuncselEnumType uint8

const (
	RegisterGpioqspisd0ctrlFieldFuncselEnumXip_sd0 RegisterGpioqspisd0ctrlFieldFuncselEnumType = 0x0
	RegisterGpioqspisd0ctrlFieldFuncselEnumSio_32  RegisterGpioqspisd0ctrlFieldFuncselEnumType = 0x5
	RegisterGpioqspisd0ctrlFieldFuncselEnumNull    RegisterGpioqspisd0ctrlFieldFuncselEnumType = 0x1f

	RegisterGpioqspisd0ctrlFieldFuncselShift = 0
	RegisterGpioqspisd0ctrlFieldFuncselMask  = 0x1f
)

// GetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpioqspisd0ctrlType) GetFuncsel() RegisterGpioqspisd0ctrlFieldFuncselEnumType {
	return RegisterGpioqspisd0ctrlFieldFuncselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd0ctrlFieldFuncselMask) >> RegisterGpioqspisd0ctrlFieldFuncselShift)
}

// SetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpioqspisd0ctrlType) SetFuncsel(value RegisterGpioqspisd0ctrlFieldFuncselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd0ctrlFieldFuncselMask)|(uint32(value)<<RegisterGpioqspisd0ctrlFieldFuncselShift))
}

type RegisterGpioqspisd0ctrlFieldOutoverEnumType uint8

const (
	// RegisterGpioqspisd0ctrlFieldOutoverEnumNormal drive output from peripheral signal selected by funcsel
	RegisterGpioqspisd0ctrlFieldOutoverEnumNormal RegisterGpioqspisd0ctrlFieldOutoverEnumType = 0x0

	// RegisterGpioqspisd0ctrlFieldOutoverEnumInvert drive output from inverse of peripheral signal selected by funcsel
	RegisterGpioqspisd0ctrlFieldOutoverEnumInvert RegisterGpioqspisd0ctrlFieldOutoverEnumType = 0x1

	// RegisterGpioqspisd0ctrlFieldOutoverEnumLow drive output low
	RegisterGpioqspisd0ctrlFieldOutoverEnumLow RegisterGpioqspisd0ctrlFieldOutoverEnumType = 0x2

	// RegisterGpioqspisd0ctrlFieldOutoverEnumHigh drive output high
	RegisterGpioqspisd0ctrlFieldOutoverEnumHigh RegisterGpioqspisd0ctrlFieldOutoverEnumType = 0x3

	RegisterGpioqspisd0ctrlFieldOutoverShift = 8
	RegisterGpioqspisd0ctrlFieldOutoverMask  = 0x300
)

func (r *RegisterGpioqspisd0ctrlType) GetOutover() RegisterGpioqspisd0ctrlFieldOutoverEnumType {
	return RegisterGpioqspisd0ctrlFieldOutoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd0ctrlFieldOutoverMask) >> RegisterGpioqspisd0ctrlFieldOutoverShift)
}

func (r *RegisterGpioqspisd0ctrlType) SetOutover(value RegisterGpioqspisd0ctrlFieldOutoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd0ctrlFieldOutoverMask)|(uint32(value)<<RegisterGpioqspisd0ctrlFieldOutoverShift))
}

type RegisterGpioqspisd0ctrlFieldOeoverEnumType uint8

const (
	// RegisterGpioqspisd0ctrlFieldOeoverEnumNormal drive output enable from peripheral signal selected by funcsel
	RegisterGpioqspisd0ctrlFieldOeoverEnumNormal RegisterGpioqspisd0ctrlFieldOeoverEnumType = 0x0

	// RegisterGpioqspisd0ctrlFieldOeoverEnumInvert drive output enable from inverse of peripheral signal selected by funcsel
	RegisterGpioqspisd0ctrlFieldOeoverEnumInvert RegisterGpioqspisd0ctrlFieldOeoverEnumType = 0x1

	// RegisterGpioqspisd0ctrlFieldOeoverEnumDisable disable output
	RegisterGpioqspisd0ctrlFieldOeoverEnumDisable RegisterGpioqspisd0ctrlFieldOeoverEnumType = 0x2

	// RegisterGpioqspisd0ctrlFieldOeoverEnumEnable enable output
	RegisterGpioqspisd0ctrlFieldOeoverEnumEnable RegisterGpioqspisd0ctrlFieldOeoverEnumType = 0x3

	RegisterGpioqspisd0ctrlFieldOeoverShift = 12
	RegisterGpioqspisd0ctrlFieldOeoverMask  = 0x3000
)

func (r *RegisterGpioqspisd0ctrlType) GetOeover() RegisterGpioqspisd0ctrlFieldOeoverEnumType {
	return RegisterGpioqspisd0ctrlFieldOeoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd0ctrlFieldOeoverMask) >> RegisterGpioqspisd0ctrlFieldOeoverShift)
}

func (r *RegisterGpioqspisd0ctrlType) SetOeover(value RegisterGpioqspisd0ctrlFieldOeoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd0ctrlFieldOeoverMask)|(uint32(value)<<RegisterGpioqspisd0ctrlFieldOeoverShift))
}

type RegisterGpioqspisd0ctrlFieldInoverEnumType uint8

const (
	// RegisterGpioqspisd0ctrlFieldInoverEnumNormal don't invert the peri input
	RegisterGpioqspisd0ctrlFieldInoverEnumNormal RegisterGpioqspisd0ctrlFieldInoverEnumType = 0x0

	// RegisterGpioqspisd0ctrlFieldInoverEnumInvert invert the peri input
	RegisterGpioqspisd0ctrlFieldInoverEnumInvert RegisterGpioqspisd0ctrlFieldInoverEnumType = 0x1

	// RegisterGpioqspisd0ctrlFieldInoverEnumLow drive peri input low
	RegisterGpioqspisd0ctrlFieldInoverEnumLow RegisterGpioqspisd0ctrlFieldInoverEnumType = 0x2

	// RegisterGpioqspisd0ctrlFieldInoverEnumHigh drive peri input high
	RegisterGpioqspisd0ctrlFieldInoverEnumHigh RegisterGpioqspisd0ctrlFieldInoverEnumType = 0x3

	RegisterGpioqspisd0ctrlFieldInoverShift = 16
	RegisterGpioqspisd0ctrlFieldInoverMask  = 0x30000
)

func (r *RegisterGpioqspisd0ctrlType) GetInover() RegisterGpioqspisd0ctrlFieldInoverEnumType {
	return RegisterGpioqspisd0ctrlFieldInoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd0ctrlFieldInoverMask) >> RegisterGpioqspisd0ctrlFieldInoverShift)
}

func (r *RegisterGpioqspisd0ctrlType) SetInover(value RegisterGpioqspisd0ctrlFieldInoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd0ctrlFieldInoverMask)|(uint32(value)<<RegisterGpioqspisd0ctrlFieldInoverShift))
}

type RegisterGpioqspisd0ctrlFieldIrqoverEnumType uint8

const (
	// RegisterGpioqspisd0ctrlFieldIrqoverEnumNormal don't invert the interrupt
	RegisterGpioqspisd0ctrlFieldIrqoverEnumNormal RegisterGpioqspisd0ctrlFieldIrqoverEnumType = 0x0

	// RegisterGpioqspisd0ctrlFieldIrqoverEnumInvert invert the interrupt
	RegisterGpioqspisd0ctrlFieldIrqoverEnumInvert RegisterGpioqspisd0ctrlFieldIrqoverEnumType = 0x1

	// RegisterGpioqspisd0ctrlFieldIrqoverEnumLow drive interrupt low
	RegisterGpioqspisd0ctrlFieldIrqoverEnumLow RegisterGpioqspisd0ctrlFieldIrqoverEnumType = 0x2

	// RegisterGpioqspisd0ctrlFieldIrqoverEnumHigh drive interrupt high
	RegisterGpioqspisd0ctrlFieldIrqoverEnumHigh RegisterGpioqspisd0ctrlFieldIrqoverEnumType = 0x3

	RegisterGpioqspisd0ctrlFieldIrqoverShift = 28
	RegisterGpioqspisd0ctrlFieldIrqoverMask  = 0x30000000
)

func (r *RegisterGpioqspisd0ctrlType) GetIrqover() RegisterGpioqspisd0ctrlFieldIrqoverEnumType {
	return RegisterGpioqspisd0ctrlFieldIrqoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd0ctrlFieldIrqoverMask) >> RegisterGpioqspisd0ctrlFieldIrqoverShift)
}

func (r *RegisterGpioqspisd0ctrlType) SetIrqover(value RegisterGpioqspisd0ctrlFieldIrqoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd0ctrlFieldIrqoverMask)|(uint32(value)<<RegisterGpioqspisd0ctrlFieldIrqoverShift))
}

// RegisterGpioqspisd1statusType GPIO status
type RegisterGpioqspisd1statusType uint32

func (r *RegisterGpioqspisd1statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpioqspisd1statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpioqspisd1statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpioqspisd1statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpioqspisd1statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpioqspisd1statusFieldOutfromperiShift = 8
	RegisterGpioqspisd1statusFieldOutfromperiMask  = 0x100
)

// GetOutfromperi output signal from selected peripheral, before register override is applied
func (r *RegisterGpioqspisd1statusType) GetOutfromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd1statusFieldOutfromperiMask) != 0
}

const (
	RegisterGpioqspisd1statusFieldOuttopadShift = 9
	RegisterGpioqspisd1statusFieldOuttopadMask  = 0x200
)

// GetOuttopad output signal to pad after register override is applied
func (r *RegisterGpioqspisd1statusType) GetOuttopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd1statusFieldOuttopadMask) != 0
}

const (
	RegisterGpioqspisd1statusFieldOefromperiShift = 12
	RegisterGpioqspisd1statusFieldOefromperiMask  = 0x1000
)

// GetOefromperi output enable from selected peripheral, before register override is applied
func (r *RegisterGpioqspisd1statusType) GetOefromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd1statusFieldOefromperiMask) != 0
}

const (
	RegisterGpioqspisd1statusFieldOetopadShift = 13
	RegisterGpioqspisd1statusFieldOetopadMask  = 0x2000
)

// GetOetopad output enable to pad after register override is applied
func (r *RegisterGpioqspisd1statusType) GetOetopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd1statusFieldOetopadMask) != 0
}

const (
	RegisterGpioqspisd1statusFieldInfrompadShift = 17
	RegisterGpioqspisd1statusFieldInfrompadMask  = 0x20000
)

// GetInfrompad input signal from pad, before override is applied
func (r *RegisterGpioqspisd1statusType) GetInfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd1statusFieldInfrompadMask) != 0
}

const (
	RegisterGpioqspisd1statusFieldIntoperiShift = 19
	RegisterGpioqspisd1statusFieldIntoperiMask  = 0x80000
)

// GetIntoperi input signal to peripheral, after override is applied
func (r *RegisterGpioqspisd1statusType) GetIntoperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd1statusFieldIntoperiMask) != 0
}

const (
	RegisterGpioqspisd1statusFieldIrqfrompadShift = 24
	RegisterGpioqspisd1statusFieldIrqfrompadMask  = 0x1000000
)

// GetIrqfrompad interrupt from pad before override is applied
func (r *RegisterGpioqspisd1statusType) GetIrqfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd1statusFieldIrqfrompadMask) != 0
}

const (
	RegisterGpioqspisd1statusFieldIrqtoprocShift = 26
	RegisterGpioqspisd1statusFieldIrqtoprocMask  = 0x4000000
)

// GetIrqtoproc interrupt to processors, after override is applied
func (r *RegisterGpioqspisd1statusType) GetIrqtoproc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd1statusFieldIrqtoprocMask) != 0
}

// RegisterGpioqspisd1ctrlType GPIO control including function select and overrides.
type RegisterGpioqspisd1ctrlType uint32

func (r *RegisterGpioqspisd1ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpioqspisd1ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpioqspisd1ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpioqspisd1ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpioqspisd1ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpioqspisd1ctrlFieldFuncselEnumType uint8

const (
	RegisterGpioqspisd1ctrlFieldFuncselEnumXip_sd1 RegisterGpioqspisd1ctrlFieldFuncselEnumType = 0x0
	RegisterGpioqspisd1ctrlFieldFuncselEnumSio_33  RegisterGpioqspisd1ctrlFieldFuncselEnumType = 0x5
	RegisterGpioqspisd1ctrlFieldFuncselEnumNull    RegisterGpioqspisd1ctrlFieldFuncselEnumType = 0x1f

	RegisterGpioqspisd1ctrlFieldFuncselShift = 0
	RegisterGpioqspisd1ctrlFieldFuncselMask  = 0x1f
)

// GetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpioqspisd1ctrlType) GetFuncsel() RegisterGpioqspisd1ctrlFieldFuncselEnumType {
	return RegisterGpioqspisd1ctrlFieldFuncselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd1ctrlFieldFuncselMask) >> RegisterGpioqspisd1ctrlFieldFuncselShift)
}

// SetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpioqspisd1ctrlType) SetFuncsel(value RegisterGpioqspisd1ctrlFieldFuncselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd1ctrlFieldFuncselMask)|(uint32(value)<<RegisterGpioqspisd1ctrlFieldFuncselShift))
}

type RegisterGpioqspisd1ctrlFieldOutoverEnumType uint8

const (
	// RegisterGpioqspisd1ctrlFieldOutoverEnumNormal drive output from peripheral signal selected by funcsel
	RegisterGpioqspisd1ctrlFieldOutoverEnumNormal RegisterGpioqspisd1ctrlFieldOutoverEnumType = 0x0

	// RegisterGpioqspisd1ctrlFieldOutoverEnumInvert drive output from inverse of peripheral signal selected by funcsel
	RegisterGpioqspisd1ctrlFieldOutoverEnumInvert RegisterGpioqspisd1ctrlFieldOutoverEnumType = 0x1

	// RegisterGpioqspisd1ctrlFieldOutoverEnumLow drive output low
	RegisterGpioqspisd1ctrlFieldOutoverEnumLow RegisterGpioqspisd1ctrlFieldOutoverEnumType = 0x2

	// RegisterGpioqspisd1ctrlFieldOutoverEnumHigh drive output high
	RegisterGpioqspisd1ctrlFieldOutoverEnumHigh RegisterGpioqspisd1ctrlFieldOutoverEnumType = 0x3

	RegisterGpioqspisd1ctrlFieldOutoverShift = 8
	RegisterGpioqspisd1ctrlFieldOutoverMask  = 0x300
)

func (r *RegisterGpioqspisd1ctrlType) GetOutover() RegisterGpioqspisd1ctrlFieldOutoverEnumType {
	return RegisterGpioqspisd1ctrlFieldOutoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd1ctrlFieldOutoverMask) >> RegisterGpioqspisd1ctrlFieldOutoverShift)
}

func (r *RegisterGpioqspisd1ctrlType) SetOutover(value RegisterGpioqspisd1ctrlFieldOutoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd1ctrlFieldOutoverMask)|(uint32(value)<<RegisterGpioqspisd1ctrlFieldOutoverShift))
}

type RegisterGpioqspisd1ctrlFieldOeoverEnumType uint8

const (
	// RegisterGpioqspisd1ctrlFieldOeoverEnumNormal drive output enable from peripheral signal selected by funcsel
	RegisterGpioqspisd1ctrlFieldOeoverEnumNormal RegisterGpioqspisd1ctrlFieldOeoverEnumType = 0x0

	// RegisterGpioqspisd1ctrlFieldOeoverEnumInvert drive output enable from inverse of peripheral signal selected by funcsel
	RegisterGpioqspisd1ctrlFieldOeoverEnumInvert RegisterGpioqspisd1ctrlFieldOeoverEnumType = 0x1

	// RegisterGpioqspisd1ctrlFieldOeoverEnumDisable disable output
	RegisterGpioqspisd1ctrlFieldOeoverEnumDisable RegisterGpioqspisd1ctrlFieldOeoverEnumType = 0x2

	// RegisterGpioqspisd1ctrlFieldOeoverEnumEnable enable output
	RegisterGpioqspisd1ctrlFieldOeoverEnumEnable RegisterGpioqspisd1ctrlFieldOeoverEnumType = 0x3

	RegisterGpioqspisd1ctrlFieldOeoverShift = 12
	RegisterGpioqspisd1ctrlFieldOeoverMask  = 0x3000
)

func (r *RegisterGpioqspisd1ctrlType) GetOeover() RegisterGpioqspisd1ctrlFieldOeoverEnumType {
	return RegisterGpioqspisd1ctrlFieldOeoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd1ctrlFieldOeoverMask) >> RegisterGpioqspisd1ctrlFieldOeoverShift)
}

func (r *RegisterGpioqspisd1ctrlType) SetOeover(value RegisterGpioqspisd1ctrlFieldOeoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd1ctrlFieldOeoverMask)|(uint32(value)<<RegisterGpioqspisd1ctrlFieldOeoverShift))
}

type RegisterGpioqspisd1ctrlFieldInoverEnumType uint8

const (
	// RegisterGpioqspisd1ctrlFieldInoverEnumNormal don't invert the peri input
	RegisterGpioqspisd1ctrlFieldInoverEnumNormal RegisterGpioqspisd1ctrlFieldInoverEnumType = 0x0

	// RegisterGpioqspisd1ctrlFieldInoverEnumInvert invert the peri input
	RegisterGpioqspisd1ctrlFieldInoverEnumInvert RegisterGpioqspisd1ctrlFieldInoverEnumType = 0x1

	// RegisterGpioqspisd1ctrlFieldInoverEnumLow drive peri input low
	RegisterGpioqspisd1ctrlFieldInoverEnumLow RegisterGpioqspisd1ctrlFieldInoverEnumType = 0x2

	// RegisterGpioqspisd1ctrlFieldInoverEnumHigh drive peri input high
	RegisterGpioqspisd1ctrlFieldInoverEnumHigh RegisterGpioqspisd1ctrlFieldInoverEnumType = 0x3

	RegisterGpioqspisd1ctrlFieldInoverShift = 16
	RegisterGpioqspisd1ctrlFieldInoverMask  = 0x30000
)

func (r *RegisterGpioqspisd1ctrlType) GetInover() RegisterGpioqspisd1ctrlFieldInoverEnumType {
	return RegisterGpioqspisd1ctrlFieldInoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd1ctrlFieldInoverMask) >> RegisterGpioqspisd1ctrlFieldInoverShift)
}

func (r *RegisterGpioqspisd1ctrlType) SetInover(value RegisterGpioqspisd1ctrlFieldInoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd1ctrlFieldInoverMask)|(uint32(value)<<RegisterGpioqspisd1ctrlFieldInoverShift))
}

type RegisterGpioqspisd1ctrlFieldIrqoverEnumType uint8

const (
	// RegisterGpioqspisd1ctrlFieldIrqoverEnumNormal don't invert the interrupt
	RegisterGpioqspisd1ctrlFieldIrqoverEnumNormal RegisterGpioqspisd1ctrlFieldIrqoverEnumType = 0x0

	// RegisterGpioqspisd1ctrlFieldIrqoverEnumInvert invert the interrupt
	RegisterGpioqspisd1ctrlFieldIrqoverEnumInvert RegisterGpioqspisd1ctrlFieldIrqoverEnumType = 0x1

	// RegisterGpioqspisd1ctrlFieldIrqoverEnumLow drive interrupt low
	RegisterGpioqspisd1ctrlFieldIrqoverEnumLow RegisterGpioqspisd1ctrlFieldIrqoverEnumType = 0x2

	// RegisterGpioqspisd1ctrlFieldIrqoverEnumHigh drive interrupt high
	RegisterGpioqspisd1ctrlFieldIrqoverEnumHigh RegisterGpioqspisd1ctrlFieldIrqoverEnumType = 0x3

	RegisterGpioqspisd1ctrlFieldIrqoverShift = 28
	RegisterGpioqspisd1ctrlFieldIrqoverMask  = 0x30000000
)

func (r *RegisterGpioqspisd1ctrlType) GetIrqover() RegisterGpioqspisd1ctrlFieldIrqoverEnumType {
	return RegisterGpioqspisd1ctrlFieldIrqoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd1ctrlFieldIrqoverMask) >> RegisterGpioqspisd1ctrlFieldIrqoverShift)
}

func (r *RegisterGpioqspisd1ctrlType) SetIrqover(value RegisterGpioqspisd1ctrlFieldIrqoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd1ctrlFieldIrqoverMask)|(uint32(value)<<RegisterGpioqspisd1ctrlFieldIrqoverShift))
}

// RegisterGpioqspisd2statusType GPIO status
type RegisterGpioqspisd2statusType uint32

func (r *RegisterGpioqspisd2statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpioqspisd2statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpioqspisd2statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpioqspisd2statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpioqspisd2statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpioqspisd2statusFieldOutfromperiShift = 8
	RegisterGpioqspisd2statusFieldOutfromperiMask  = 0x100
)

// GetOutfromperi output signal from selected peripheral, before register override is applied
func (r *RegisterGpioqspisd2statusType) GetOutfromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd2statusFieldOutfromperiMask) != 0
}

const (
	RegisterGpioqspisd2statusFieldOuttopadShift = 9
	RegisterGpioqspisd2statusFieldOuttopadMask  = 0x200
)

// GetOuttopad output signal to pad after register override is applied
func (r *RegisterGpioqspisd2statusType) GetOuttopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd2statusFieldOuttopadMask) != 0
}

const (
	RegisterGpioqspisd2statusFieldOefromperiShift = 12
	RegisterGpioqspisd2statusFieldOefromperiMask  = 0x1000
)

// GetOefromperi output enable from selected peripheral, before register override is applied
func (r *RegisterGpioqspisd2statusType) GetOefromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd2statusFieldOefromperiMask) != 0
}

const (
	RegisterGpioqspisd2statusFieldOetopadShift = 13
	RegisterGpioqspisd2statusFieldOetopadMask  = 0x2000
)

// GetOetopad output enable to pad after register override is applied
func (r *RegisterGpioqspisd2statusType) GetOetopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd2statusFieldOetopadMask) != 0
}

const (
	RegisterGpioqspisd2statusFieldInfrompadShift = 17
	RegisterGpioqspisd2statusFieldInfrompadMask  = 0x20000
)

// GetInfrompad input signal from pad, before override is applied
func (r *RegisterGpioqspisd2statusType) GetInfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd2statusFieldInfrompadMask) != 0
}

const (
	RegisterGpioqspisd2statusFieldIntoperiShift = 19
	RegisterGpioqspisd2statusFieldIntoperiMask  = 0x80000
)

// GetIntoperi input signal to peripheral, after override is applied
func (r *RegisterGpioqspisd2statusType) GetIntoperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd2statusFieldIntoperiMask) != 0
}

const (
	RegisterGpioqspisd2statusFieldIrqfrompadShift = 24
	RegisterGpioqspisd2statusFieldIrqfrompadMask  = 0x1000000
)

// GetIrqfrompad interrupt from pad before override is applied
func (r *RegisterGpioqspisd2statusType) GetIrqfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd2statusFieldIrqfrompadMask) != 0
}

const (
	RegisterGpioqspisd2statusFieldIrqtoprocShift = 26
	RegisterGpioqspisd2statusFieldIrqtoprocMask  = 0x4000000
)

// GetIrqtoproc interrupt to processors, after override is applied
func (r *RegisterGpioqspisd2statusType) GetIrqtoproc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd2statusFieldIrqtoprocMask) != 0
}

// RegisterGpioqspisd2ctrlType GPIO control including function select and overrides.
type RegisterGpioqspisd2ctrlType uint32

func (r *RegisterGpioqspisd2ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpioqspisd2ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpioqspisd2ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpioqspisd2ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpioqspisd2ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpioqspisd2ctrlFieldFuncselEnumType uint8

const (
	RegisterGpioqspisd2ctrlFieldFuncselEnumXip_sd2 RegisterGpioqspisd2ctrlFieldFuncselEnumType = 0x0
	RegisterGpioqspisd2ctrlFieldFuncselEnumSio_34  RegisterGpioqspisd2ctrlFieldFuncselEnumType = 0x5
	RegisterGpioqspisd2ctrlFieldFuncselEnumNull    RegisterGpioqspisd2ctrlFieldFuncselEnumType = 0x1f

	RegisterGpioqspisd2ctrlFieldFuncselShift = 0
	RegisterGpioqspisd2ctrlFieldFuncselMask  = 0x1f
)

// GetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpioqspisd2ctrlType) GetFuncsel() RegisterGpioqspisd2ctrlFieldFuncselEnumType {
	return RegisterGpioqspisd2ctrlFieldFuncselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd2ctrlFieldFuncselMask) >> RegisterGpioqspisd2ctrlFieldFuncselShift)
}

// SetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpioqspisd2ctrlType) SetFuncsel(value RegisterGpioqspisd2ctrlFieldFuncselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd2ctrlFieldFuncselMask)|(uint32(value)<<RegisterGpioqspisd2ctrlFieldFuncselShift))
}

type RegisterGpioqspisd2ctrlFieldOutoverEnumType uint8

const (
	// RegisterGpioqspisd2ctrlFieldOutoverEnumNormal drive output from peripheral signal selected by funcsel
	RegisterGpioqspisd2ctrlFieldOutoverEnumNormal RegisterGpioqspisd2ctrlFieldOutoverEnumType = 0x0

	// RegisterGpioqspisd2ctrlFieldOutoverEnumInvert drive output from inverse of peripheral signal selected by funcsel
	RegisterGpioqspisd2ctrlFieldOutoverEnumInvert RegisterGpioqspisd2ctrlFieldOutoverEnumType = 0x1

	// RegisterGpioqspisd2ctrlFieldOutoverEnumLow drive output low
	RegisterGpioqspisd2ctrlFieldOutoverEnumLow RegisterGpioqspisd2ctrlFieldOutoverEnumType = 0x2

	// RegisterGpioqspisd2ctrlFieldOutoverEnumHigh drive output high
	RegisterGpioqspisd2ctrlFieldOutoverEnumHigh RegisterGpioqspisd2ctrlFieldOutoverEnumType = 0x3

	RegisterGpioqspisd2ctrlFieldOutoverShift = 8
	RegisterGpioqspisd2ctrlFieldOutoverMask  = 0x300
)

func (r *RegisterGpioqspisd2ctrlType) GetOutover() RegisterGpioqspisd2ctrlFieldOutoverEnumType {
	return RegisterGpioqspisd2ctrlFieldOutoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd2ctrlFieldOutoverMask) >> RegisterGpioqspisd2ctrlFieldOutoverShift)
}

func (r *RegisterGpioqspisd2ctrlType) SetOutover(value RegisterGpioqspisd2ctrlFieldOutoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd2ctrlFieldOutoverMask)|(uint32(value)<<RegisterGpioqspisd2ctrlFieldOutoverShift))
}

type RegisterGpioqspisd2ctrlFieldOeoverEnumType uint8

const (
	// RegisterGpioqspisd2ctrlFieldOeoverEnumNormal drive output enable from peripheral signal selected by funcsel
	RegisterGpioqspisd2ctrlFieldOeoverEnumNormal RegisterGpioqspisd2ctrlFieldOeoverEnumType = 0x0

	// RegisterGpioqspisd2ctrlFieldOeoverEnumInvert drive output enable from inverse of peripheral signal selected by funcsel
	RegisterGpioqspisd2ctrlFieldOeoverEnumInvert RegisterGpioqspisd2ctrlFieldOeoverEnumType = 0x1

	// RegisterGpioqspisd2ctrlFieldOeoverEnumDisable disable output
	RegisterGpioqspisd2ctrlFieldOeoverEnumDisable RegisterGpioqspisd2ctrlFieldOeoverEnumType = 0x2

	// RegisterGpioqspisd2ctrlFieldOeoverEnumEnable enable output
	RegisterGpioqspisd2ctrlFieldOeoverEnumEnable RegisterGpioqspisd2ctrlFieldOeoverEnumType = 0x3

	RegisterGpioqspisd2ctrlFieldOeoverShift = 12
	RegisterGpioqspisd2ctrlFieldOeoverMask  = 0x3000
)

func (r *RegisterGpioqspisd2ctrlType) GetOeover() RegisterGpioqspisd2ctrlFieldOeoverEnumType {
	return RegisterGpioqspisd2ctrlFieldOeoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd2ctrlFieldOeoverMask) >> RegisterGpioqspisd2ctrlFieldOeoverShift)
}

func (r *RegisterGpioqspisd2ctrlType) SetOeover(value RegisterGpioqspisd2ctrlFieldOeoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd2ctrlFieldOeoverMask)|(uint32(value)<<RegisterGpioqspisd2ctrlFieldOeoverShift))
}

type RegisterGpioqspisd2ctrlFieldInoverEnumType uint8

const (
	// RegisterGpioqspisd2ctrlFieldInoverEnumNormal don't invert the peri input
	RegisterGpioqspisd2ctrlFieldInoverEnumNormal RegisterGpioqspisd2ctrlFieldInoverEnumType = 0x0

	// RegisterGpioqspisd2ctrlFieldInoverEnumInvert invert the peri input
	RegisterGpioqspisd2ctrlFieldInoverEnumInvert RegisterGpioqspisd2ctrlFieldInoverEnumType = 0x1

	// RegisterGpioqspisd2ctrlFieldInoverEnumLow drive peri input low
	RegisterGpioqspisd2ctrlFieldInoverEnumLow RegisterGpioqspisd2ctrlFieldInoverEnumType = 0x2

	// RegisterGpioqspisd2ctrlFieldInoverEnumHigh drive peri input high
	RegisterGpioqspisd2ctrlFieldInoverEnumHigh RegisterGpioqspisd2ctrlFieldInoverEnumType = 0x3

	RegisterGpioqspisd2ctrlFieldInoverShift = 16
	RegisterGpioqspisd2ctrlFieldInoverMask  = 0x30000
)

func (r *RegisterGpioqspisd2ctrlType) GetInover() RegisterGpioqspisd2ctrlFieldInoverEnumType {
	return RegisterGpioqspisd2ctrlFieldInoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd2ctrlFieldInoverMask) >> RegisterGpioqspisd2ctrlFieldInoverShift)
}

func (r *RegisterGpioqspisd2ctrlType) SetInover(value RegisterGpioqspisd2ctrlFieldInoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd2ctrlFieldInoverMask)|(uint32(value)<<RegisterGpioqspisd2ctrlFieldInoverShift))
}

type RegisterGpioqspisd2ctrlFieldIrqoverEnumType uint8

const (
	// RegisterGpioqspisd2ctrlFieldIrqoverEnumNormal don't invert the interrupt
	RegisterGpioqspisd2ctrlFieldIrqoverEnumNormal RegisterGpioqspisd2ctrlFieldIrqoverEnumType = 0x0

	// RegisterGpioqspisd2ctrlFieldIrqoverEnumInvert invert the interrupt
	RegisterGpioqspisd2ctrlFieldIrqoverEnumInvert RegisterGpioqspisd2ctrlFieldIrqoverEnumType = 0x1

	// RegisterGpioqspisd2ctrlFieldIrqoverEnumLow drive interrupt low
	RegisterGpioqspisd2ctrlFieldIrqoverEnumLow RegisterGpioqspisd2ctrlFieldIrqoverEnumType = 0x2

	// RegisterGpioqspisd2ctrlFieldIrqoverEnumHigh drive interrupt high
	RegisterGpioqspisd2ctrlFieldIrqoverEnumHigh RegisterGpioqspisd2ctrlFieldIrqoverEnumType = 0x3

	RegisterGpioqspisd2ctrlFieldIrqoverShift = 28
	RegisterGpioqspisd2ctrlFieldIrqoverMask  = 0x30000000
)

func (r *RegisterGpioqspisd2ctrlType) GetIrqover() RegisterGpioqspisd2ctrlFieldIrqoverEnumType {
	return RegisterGpioqspisd2ctrlFieldIrqoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd2ctrlFieldIrqoverMask) >> RegisterGpioqspisd2ctrlFieldIrqoverShift)
}

func (r *RegisterGpioqspisd2ctrlType) SetIrqover(value RegisterGpioqspisd2ctrlFieldIrqoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd2ctrlFieldIrqoverMask)|(uint32(value)<<RegisterGpioqspisd2ctrlFieldIrqoverShift))
}

// RegisterGpioqspisd3statusType GPIO status
type RegisterGpioqspisd3statusType uint32

func (r *RegisterGpioqspisd3statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpioqspisd3statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpioqspisd3statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpioqspisd3statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpioqspisd3statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpioqspisd3statusFieldOutfromperiShift = 8
	RegisterGpioqspisd3statusFieldOutfromperiMask  = 0x100
)

// GetOutfromperi output signal from selected peripheral, before register override is applied
func (r *RegisterGpioqspisd3statusType) GetOutfromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd3statusFieldOutfromperiMask) != 0
}

const (
	RegisterGpioqspisd3statusFieldOuttopadShift = 9
	RegisterGpioqspisd3statusFieldOuttopadMask  = 0x200
)

// GetOuttopad output signal to pad after register override is applied
func (r *RegisterGpioqspisd3statusType) GetOuttopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd3statusFieldOuttopadMask) != 0
}

const (
	RegisterGpioqspisd3statusFieldOefromperiShift = 12
	RegisterGpioqspisd3statusFieldOefromperiMask  = 0x1000
)

// GetOefromperi output enable from selected peripheral, before register override is applied
func (r *RegisterGpioqspisd3statusType) GetOefromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd3statusFieldOefromperiMask) != 0
}

const (
	RegisterGpioqspisd3statusFieldOetopadShift = 13
	RegisterGpioqspisd3statusFieldOetopadMask  = 0x2000
)

// GetOetopad output enable to pad after register override is applied
func (r *RegisterGpioqspisd3statusType) GetOetopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd3statusFieldOetopadMask) != 0
}

const (
	RegisterGpioqspisd3statusFieldInfrompadShift = 17
	RegisterGpioqspisd3statusFieldInfrompadMask  = 0x20000
)

// GetInfrompad input signal from pad, before override is applied
func (r *RegisterGpioqspisd3statusType) GetInfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd3statusFieldInfrompadMask) != 0
}

const (
	RegisterGpioqspisd3statusFieldIntoperiShift = 19
	RegisterGpioqspisd3statusFieldIntoperiMask  = 0x80000
)

// GetIntoperi input signal to peripheral, after override is applied
func (r *RegisterGpioqspisd3statusType) GetIntoperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd3statusFieldIntoperiMask) != 0
}

const (
	RegisterGpioqspisd3statusFieldIrqfrompadShift = 24
	RegisterGpioqspisd3statusFieldIrqfrompadMask  = 0x1000000
)

// GetIrqfrompad interrupt from pad before override is applied
func (r *RegisterGpioqspisd3statusType) GetIrqfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd3statusFieldIrqfrompadMask) != 0
}

const (
	RegisterGpioqspisd3statusFieldIrqtoprocShift = 26
	RegisterGpioqspisd3statusFieldIrqtoprocMask  = 0x4000000
)

// GetIrqtoproc interrupt to processors, after override is applied
func (r *RegisterGpioqspisd3statusType) GetIrqtoproc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd3statusFieldIrqtoprocMask) != 0
}

// RegisterGpioqspisd3ctrlType GPIO control including function select and overrides.
type RegisterGpioqspisd3ctrlType uint32

func (r *RegisterGpioqspisd3ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpioqspisd3ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpioqspisd3ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpioqspisd3ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpioqspisd3ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpioqspisd3ctrlFieldFuncselEnumType uint8

const (
	RegisterGpioqspisd3ctrlFieldFuncselEnumXip_sd3 RegisterGpioqspisd3ctrlFieldFuncselEnumType = 0x0
	RegisterGpioqspisd3ctrlFieldFuncselEnumSio_35  RegisterGpioqspisd3ctrlFieldFuncselEnumType = 0x5
	RegisterGpioqspisd3ctrlFieldFuncselEnumNull    RegisterGpioqspisd3ctrlFieldFuncselEnumType = 0x1f

	RegisterGpioqspisd3ctrlFieldFuncselShift = 0
	RegisterGpioqspisd3ctrlFieldFuncselMask  = 0x1f
)

// GetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpioqspisd3ctrlType) GetFuncsel() RegisterGpioqspisd3ctrlFieldFuncselEnumType {
	return RegisterGpioqspisd3ctrlFieldFuncselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd3ctrlFieldFuncselMask) >> RegisterGpioqspisd3ctrlFieldFuncselShift)
}

// SetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpioqspisd3ctrlType) SetFuncsel(value RegisterGpioqspisd3ctrlFieldFuncselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd3ctrlFieldFuncselMask)|(uint32(value)<<RegisterGpioqspisd3ctrlFieldFuncselShift))
}

type RegisterGpioqspisd3ctrlFieldOutoverEnumType uint8

const (
	// RegisterGpioqspisd3ctrlFieldOutoverEnumNormal drive output from peripheral signal selected by funcsel
	RegisterGpioqspisd3ctrlFieldOutoverEnumNormal RegisterGpioqspisd3ctrlFieldOutoverEnumType = 0x0

	// RegisterGpioqspisd3ctrlFieldOutoverEnumInvert drive output from inverse of peripheral signal selected by funcsel
	RegisterGpioqspisd3ctrlFieldOutoverEnumInvert RegisterGpioqspisd3ctrlFieldOutoverEnumType = 0x1

	// RegisterGpioqspisd3ctrlFieldOutoverEnumLow drive output low
	RegisterGpioqspisd3ctrlFieldOutoverEnumLow RegisterGpioqspisd3ctrlFieldOutoverEnumType = 0x2

	// RegisterGpioqspisd3ctrlFieldOutoverEnumHigh drive output high
	RegisterGpioqspisd3ctrlFieldOutoverEnumHigh RegisterGpioqspisd3ctrlFieldOutoverEnumType = 0x3

	RegisterGpioqspisd3ctrlFieldOutoverShift = 8
	RegisterGpioqspisd3ctrlFieldOutoverMask  = 0x300
)

func (r *RegisterGpioqspisd3ctrlType) GetOutover() RegisterGpioqspisd3ctrlFieldOutoverEnumType {
	return RegisterGpioqspisd3ctrlFieldOutoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd3ctrlFieldOutoverMask) >> RegisterGpioqspisd3ctrlFieldOutoverShift)
}

func (r *RegisterGpioqspisd3ctrlType) SetOutover(value RegisterGpioqspisd3ctrlFieldOutoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd3ctrlFieldOutoverMask)|(uint32(value)<<RegisterGpioqspisd3ctrlFieldOutoverShift))
}

type RegisterGpioqspisd3ctrlFieldOeoverEnumType uint8

const (
	// RegisterGpioqspisd3ctrlFieldOeoverEnumNormal drive output enable from peripheral signal selected by funcsel
	RegisterGpioqspisd3ctrlFieldOeoverEnumNormal RegisterGpioqspisd3ctrlFieldOeoverEnumType = 0x0

	// RegisterGpioqspisd3ctrlFieldOeoverEnumInvert drive output enable from inverse of peripheral signal selected by funcsel
	RegisterGpioqspisd3ctrlFieldOeoverEnumInvert RegisterGpioqspisd3ctrlFieldOeoverEnumType = 0x1

	// RegisterGpioqspisd3ctrlFieldOeoverEnumDisable disable output
	RegisterGpioqspisd3ctrlFieldOeoverEnumDisable RegisterGpioqspisd3ctrlFieldOeoverEnumType = 0x2

	// RegisterGpioqspisd3ctrlFieldOeoverEnumEnable enable output
	RegisterGpioqspisd3ctrlFieldOeoverEnumEnable RegisterGpioqspisd3ctrlFieldOeoverEnumType = 0x3

	RegisterGpioqspisd3ctrlFieldOeoverShift = 12
	RegisterGpioqspisd3ctrlFieldOeoverMask  = 0x3000
)

func (r *RegisterGpioqspisd3ctrlType) GetOeover() RegisterGpioqspisd3ctrlFieldOeoverEnumType {
	return RegisterGpioqspisd3ctrlFieldOeoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd3ctrlFieldOeoverMask) >> RegisterGpioqspisd3ctrlFieldOeoverShift)
}

func (r *RegisterGpioqspisd3ctrlType) SetOeover(value RegisterGpioqspisd3ctrlFieldOeoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd3ctrlFieldOeoverMask)|(uint32(value)<<RegisterGpioqspisd3ctrlFieldOeoverShift))
}

type RegisterGpioqspisd3ctrlFieldInoverEnumType uint8

const (
	// RegisterGpioqspisd3ctrlFieldInoverEnumNormal don't invert the peri input
	RegisterGpioqspisd3ctrlFieldInoverEnumNormal RegisterGpioqspisd3ctrlFieldInoverEnumType = 0x0

	// RegisterGpioqspisd3ctrlFieldInoverEnumInvert invert the peri input
	RegisterGpioqspisd3ctrlFieldInoverEnumInvert RegisterGpioqspisd3ctrlFieldInoverEnumType = 0x1

	// RegisterGpioqspisd3ctrlFieldInoverEnumLow drive peri input low
	RegisterGpioqspisd3ctrlFieldInoverEnumLow RegisterGpioqspisd3ctrlFieldInoverEnumType = 0x2

	// RegisterGpioqspisd3ctrlFieldInoverEnumHigh drive peri input high
	RegisterGpioqspisd3ctrlFieldInoverEnumHigh RegisterGpioqspisd3ctrlFieldInoverEnumType = 0x3

	RegisterGpioqspisd3ctrlFieldInoverShift = 16
	RegisterGpioqspisd3ctrlFieldInoverMask  = 0x30000
)

func (r *RegisterGpioqspisd3ctrlType) GetInover() RegisterGpioqspisd3ctrlFieldInoverEnumType {
	return RegisterGpioqspisd3ctrlFieldInoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd3ctrlFieldInoverMask) >> RegisterGpioqspisd3ctrlFieldInoverShift)
}

func (r *RegisterGpioqspisd3ctrlType) SetInover(value RegisterGpioqspisd3ctrlFieldInoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd3ctrlFieldInoverMask)|(uint32(value)<<RegisterGpioqspisd3ctrlFieldInoverShift))
}

type RegisterGpioqspisd3ctrlFieldIrqoverEnumType uint8

const (
	// RegisterGpioqspisd3ctrlFieldIrqoverEnumNormal don't invert the interrupt
	RegisterGpioqspisd3ctrlFieldIrqoverEnumNormal RegisterGpioqspisd3ctrlFieldIrqoverEnumType = 0x0

	// RegisterGpioqspisd3ctrlFieldIrqoverEnumInvert invert the interrupt
	RegisterGpioqspisd3ctrlFieldIrqoverEnumInvert RegisterGpioqspisd3ctrlFieldIrqoverEnumType = 0x1

	// RegisterGpioqspisd3ctrlFieldIrqoverEnumLow drive interrupt low
	RegisterGpioqspisd3ctrlFieldIrqoverEnumLow RegisterGpioqspisd3ctrlFieldIrqoverEnumType = 0x2

	// RegisterGpioqspisd3ctrlFieldIrqoverEnumHigh drive interrupt high
	RegisterGpioqspisd3ctrlFieldIrqoverEnumHigh RegisterGpioqspisd3ctrlFieldIrqoverEnumType = 0x3

	RegisterGpioqspisd3ctrlFieldIrqoverShift = 28
	RegisterGpioqspisd3ctrlFieldIrqoverMask  = 0x30000000
)

func (r *RegisterGpioqspisd3ctrlType) GetIrqover() RegisterGpioqspisd3ctrlFieldIrqoverEnumType {
	return RegisterGpioqspisd3ctrlFieldIrqoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd3ctrlFieldIrqoverMask) >> RegisterGpioqspisd3ctrlFieldIrqoverShift)
}

func (r *RegisterGpioqspisd3ctrlType) SetIrqover(value RegisterGpioqspisd3ctrlFieldIrqoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd3ctrlFieldIrqoverMask)|(uint32(value)<<RegisterGpioqspisd3ctrlFieldIrqoverShift))
}

// RegisterIntrType Raw Interrupts
type RegisterIntrType uint32

func (r *RegisterIntrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntrFieldGpioqspisclklevellowShift = 0
	RegisterIntrFieldGpioqspisclklevellowMask  = 0x1
)

func (r *RegisterIntrType) GetGpioqspisclklevellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldGpioqspisclklevellowMask) != 0
}

const (
	RegisterIntrFieldGpioqspisclklevelhighShift = 1
	RegisterIntrFieldGpioqspisclklevelhighMask  = 0x2
)

func (r *RegisterIntrType) GetGpioqspisclklevelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldGpioqspisclklevelhighMask) != 0
}

const (
	RegisterIntrFieldGpioqspisclkedgelowShift = 2
	RegisterIntrFieldGpioqspisclkedgelowMask  = 0x4
)

func (r *RegisterIntrType) GetGpioqspisclkedgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldGpioqspisclkedgelowMask) != 0
}

func (r *RegisterIntrType) SetGpioqspisclkedgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrFieldGpioqspisclkedgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrFieldGpioqspisclkedgelowMask)
	}
}

const (
	RegisterIntrFieldGpioqspisclkedgehighShift = 3
	RegisterIntrFieldGpioqspisclkedgehighMask  = 0x8
)

func (r *RegisterIntrType) GetGpioqspisclkedgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldGpioqspisclkedgehighMask) != 0
}

func (r *RegisterIntrType) SetGpioqspisclkedgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrFieldGpioqspisclkedgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrFieldGpioqspisclkedgehighMask)
	}
}

const (
	RegisterIntrFieldGpioqspisslevellowShift = 4
	RegisterIntrFieldGpioqspisslevellowMask  = 0x10
)

func (r *RegisterIntrType) GetGpioqspisslevellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldGpioqspisslevellowMask) != 0
}

const (
	RegisterIntrFieldGpioqspisslevelhighShift = 5
	RegisterIntrFieldGpioqspisslevelhighMask  = 0x20
)

func (r *RegisterIntrType) GetGpioqspisslevelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldGpioqspisslevelhighMask) != 0
}

const (
	RegisterIntrFieldGpioqspissedgelowShift = 6
	RegisterIntrFieldGpioqspissedgelowMask  = 0x40
)

func (r *RegisterIntrType) GetGpioqspissedgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldGpioqspissedgelowMask) != 0
}

func (r *RegisterIntrType) SetGpioqspissedgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrFieldGpioqspissedgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrFieldGpioqspissedgelowMask)
	}
}

const (
	RegisterIntrFieldGpioqspissedgehighShift = 7
	RegisterIntrFieldGpioqspissedgehighMask  = 0x80
)

func (r *RegisterIntrType) GetGpioqspissedgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldGpioqspissedgehighMask) != 0
}

func (r *RegisterIntrType) SetGpioqspissedgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrFieldGpioqspissedgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrFieldGpioqspissedgehighMask)
	}
}

const (
	RegisterIntrFieldGpioqspisd0levellowShift = 8
	RegisterIntrFieldGpioqspisd0levellowMask  = 0x100
)

func (r *RegisterIntrType) GetGpioqspisd0levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldGpioqspisd0levellowMask) != 0
}

const (
	RegisterIntrFieldGpioqspisd0levelhighShift = 9
	RegisterIntrFieldGpioqspisd0levelhighMask  = 0x200
)

func (r *RegisterIntrType) GetGpioqspisd0levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldGpioqspisd0levelhighMask) != 0
}

const (
	RegisterIntrFieldGpioqspisd0edgelowShift = 10
	RegisterIntrFieldGpioqspisd0edgelowMask  = 0x400
)

func (r *RegisterIntrType) GetGpioqspisd0edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldGpioqspisd0edgelowMask) != 0
}

func (r *RegisterIntrType) SetGpioqspisd0edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrFieldGpioqspisd0edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrFieldGpioqspisd0edgelowMask)
	}
}

const (
	RegisterIntrFieldGpioqspisd0edgehighShift = 11
	RegisterIntrFieldGpioqspisd0edgehighMask  = 0x800
)

func (r *RegisterIntrType) GetGpioqspisd0edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldGpioqspisd0edgehighMask) != 0
}

func (r *RegisterIntrType) SetGpioqspisd0edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrFieldGpioqspisd0edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrFieldGpioqspisd0edgehighMask)
	}
}

const (
	RegisterIntrFieldGpioqspisd1levellowShift = 12
	RegisterIntrFieldGpioqspisd1levellowMask  = 0x1000
)

func (r *RegisterIntrType) GetGpioqspisd1levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldGpioqspisd1levellowMask) != 0
}

const (
	RegisterIntrFieldGpioqspisd1levelhighShift = 13
	RegisterIntrFieldGpioqspisd1levelhighMask  = 0x2000
)

func (r *RegisterIntrType) GetGpioqspisd1levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldGpioqspisd1levelhighMask) != 0
}

const (
	RegisterIntrFieldGpioqspisd1edgelowShift = 14
	RegisterIntrFieldGpioqspisd1edgelowMask  = 0x4000
)

func (r *RegisterIntrType) GetGpioqspisd1edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldGpioqspisd1edgelowMask) != 0
}

func (r *RegisterIntrType) SetGpioqspisd1edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrFieldGpioqspisd1edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrFieldGpioqspisd1edgelowMask)
	}
}

const (
	RegisterIntrFieldGpioqspisd1edgehighShift = 15
	RegisterIntrFieldGpioqspisd1edgehighMask  = 0x8000
)

func (r *RegisterIntrType) GetGpioqspisd1edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldGpioqspisd1edgehighMask) != 0
}

func (r *RegisterIntrType) SetGpioqspisd1edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrFieldGpioqspisd1edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrFieldGpioqspisd1edgehighMask)
	}
}

const (
	RegisterIntrFieldGpioqspisd2levellowShift = 16
	RegisterIntrFieldGpioqspisd2levellowMask  = 0x10000
)

func (r *RegisterIntrType) GetGpioqspisd2levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldGpioqspisd2levellowMask) != 0
}

const (
	RegisterIntrFieldGpioqspisd2levelhighShift = 17
	RegisterIntrFieldGpioqspisd2levelhighMask  = 0x20000
)

func (r *RegisterIntrType) GetGpioqspisd2levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldGpioqspisd2levelhighMask) != 0
}

const (
	RegisterIntrFieldGpioqspisd2edgelowShift = 18
	RegisterIntrFieldGpioqspisd2edgelowMask  = 0x40000
)

func (r *RegisterIntrType) GetGpioqspisd2edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldGpioqspisd2edgelowMask) != 0
}

func (r *RegisterIntrType) SetGpioqspisd2edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrFieldGpioqspisd2edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrFieldGpioqspisd2edgelowMask)
	}
}

const (
	RegisterIntrFieldGpioqspisd2edgehighShift = 19
	RegisterIntrFieldGpioqspisd2edgehighMask  = 0x80000
)

func (r *RegisterIntrType) GetGpioqspisd2edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldGpioqspisd2edgehighMask) != 0
}

func (r *RegisterIntrType) SetGpioqspisd2edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrFieldGpioqspisd2edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrFieldGpioqspisd2edgehighMask)
	}
}

const (
	RegisterIntrFieldGpioqspisd3levellowShift = 20
	RegisterIntrFieldGpioqspisd3levellowMask  = 0x100000
)

func (r *RegisterIntrType) GetGpioqspisd3levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldGpioqspisd3levellowMask) != 0
}

const (
	RegisterIntrFieldGpioqspisd3levelhighShift = 21
	RegisterIntrFieldGpioqspisd3levelhighMask  = 0x200000
)

func (r *RegisterIntrType) GetGpioqspisd3levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldGpioqspisd3levelhighMask) != 0
}

const (
	RegisterIntrFieldGpioqspisd3edgelowShift = 22
	RegisterIntrFieldGpioqspisd3edgelowMask  = 0x400000
)

func (r *RegisterIntrType) GetGpioqspisd3edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldGpioqspisd3edgelowMask) != 0
}

func (r *RegisterIntrType) SetGpioqspisd3edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrFieldGpioqspisd3edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrFieldGpioqspisd3edgelowMask)
	}
}

const (
	RegisterIntrFieldGpioqspisd3edgehighShift = 23
	RegisterIntrFieldGpioqspisd3edgehighMask  = 0x800000
)

func (r *RegisterIntrType) GetGpioqspisd3edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldGpioqspisd3edgehighMask) != 0
}

func (r *RegisterIntrType) SetGpioqspisd3edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrFieldGpioqspisd3edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrFieldGpioqspisd3edgehighMask)
	}
}

// RegisterProc0inteType Interrupt Enable for proc0
type RegisterProc0inteType uint32

func (r *RegisterProc0inteType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProc0inteType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProc0inteType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProc0inteType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProc0inteType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProc0inteFieldGpioqspisclklevellowShift = 0
	RegisterProc0inteFieldGpioqspisclklevellowMask  = 0x1
)

func (r *RegisterProc0inteType) GetGpioqspisclklevellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inteFieldGpioqspisclklevellowMask) != 0
}

func (r *RegisterProc0inteType) SetGpioqspisclklevellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inteFieldGpioqspisclklevellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inteFieldGpioqspisclklevellowMask)
	}
}

const (
	RegisterProc0inteFieldGpioqspisclklevelhighShift = 1
	RegisterProc0inteFieldGpioqspisclklevelhighMask  = 0x2
)

func (r *RegisterProc0inteType) GetGpioqspisclklevelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inteFieldGpioqspisclklevelhighMask) != 0
}

func (r *RegisterProc0inteType) SetGpioqspisclklevelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inteFieldGpioqspisclklevelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inteFieldGpioqspisclklevelhighMask)
	}
}

const (
	RegisterProc0inteFieldGpioqspisclkedgelowShift = 2
	RegisterProc0inteFieldGpioqspisclkedgelowMask  = 0x4
)

func (r *RegisterProc0inteType) GetGpioqspisclkedgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inteFieldGpioqspisclkedgelowMask) != 0
}

func (r *RegisterProc0inteType) SetGpioqspisclkedgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inteFieldGpioqspisclkedgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inteFieldGpioqspisclkedgelowMask)
	}
}

const (
	RegisterProc0inteFieldGpioqspisclkedgehighShift = 3
	RegisterProc0inteFieldGpioqspisclkedgehighMask  = 0x8
)

func (r *RegisterProc0inteType) GetGpioqspisclkedgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inteFieldGpioqspisclkedgehighMask) != 0
}

func (r *RegisterProc0inteType) SetGpioqspisclkedgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inteFieldGpioqspisclkedgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inteFieldGpioqspisclkedgehighMask)
	}
}

const (
	RegisterProc0inteFieldGpioqspisslevellowShift = 4
	RegisterProc0inteFieldGpioqspisslevellowMask  = 0x10
)

func (r *RegisterProc0inteType) GetGpioqspisslevellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inteFieldGpioqspisslevellowMask) != 0
}

func (r *RegisterProc0inteType) SetGpioqspisslevellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inteFieldGpioqspisslevellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inteFieldGpioqspisslevellowMask)
	}
}

const (
	RegisterProc0inteFieldGpioqspisslevelhighShift = 5
	RegisterProc0inteFieldGpioqspisslevelhighMask  = 0x20
)

func (r *RegisterProc0inteType) GetGpioqspisslevelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inteFieldGpioqspisslevelhighMask) != 0
}

func (r *RegisterProc0inteType) SetGpioqspisslevelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inteFieldGpioqspisslevelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inteFieldGpioqspisslevelhighMask)
	}
}

const (
	RegisterProc0inteFieldGpioqspissedgelowShift = 6
	RegisterProc0inteFieldGpioqspissedgelowMask  = 0x40
)

func (r *RegisterProc0inteType) GetGpioqspissedgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inteFieldGpioqspissedgelowMask) != 0
}

func (r *RegisterProc0inteType) SetGpioqspissedgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inteFieldGpioqspissedgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inteFieldGpioqspissedgelowMask)
	}
}

const (
	RegisterProc0inteFieldGpioqspissedgehighShift = 7
	RegisterProc0inteFieldGpioqspissedgehighMask  = 0x80
)

func (r *RegisterProc0inteType) GetGpioqspissedgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inteFieldGpioqspissedgehighMask) != 0
}

func (r *RegisterProc0inteType) SetGpioqspissedgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inteFieldGpioqspissedgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inteFieldGpioqspissedgehighMask)
	}
}

const (
	RegisterProc0inteFieldGpioqspisd0levellowShift = 8
	RegisterProc0inteFieldGpioqspisd0levellowMask  = 0x100
)

func (r *RegisterProc0inteType) GetGpioqspisd0levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inteFieldGpioqspisd0levellowMask) != 0
}

func (r *RegisterProc0inteType) SetGpioqspisd0levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inteFieldGpioqspisd0levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inteFieldGpioqspisd0levellowMask)
	}
}

const (
	RegisterProc0inteFieldGpioqspisd0levelhighShift = 9
	RegisterProc0inteFieldGpioqspisd0levelhighMask  = 0x200
)

func (r *RegisterProc0inteType) GetGpioqspisd0levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inteFieldGpioqspisd0levelhighMask) != 0
}

func (r *RegisterProc0inteType) SetGpioqspisd0levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inteFieldGpioqspisd0levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inteFieldGpioqspisd0levelhighMask)
	}
}

const (
	RegisterProc0inteFieldGpioqspisd0edgelowShift = 10
	RegisterProc0inteFieldGpioqspisd0edgelowMask  = 0x400
)

func (r *RegisterProc0inteType) GetGpioqspisd0edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inteFieldGpioqspisd0edgelowMask) != 0
}

func (r *RegisterProc0inteType) SetGpioqspisd0edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inteFieldGpioqspisd0edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inteFieldGpioqspisd0edgelowMask)
	}
}

const (
	RegisterProc0inteFieldGpioqspisd0edgehighShift = 11
	RegisterProc0inteFieldGpioqspisd0edgehighMask  = 0x800
)

func (r *RegisterProc0inteType) GetGpioqspisd0edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inteFieldGpioqspisd0edgehighMask) != 0
}

func (r *RegisterProc0inteType) SetGpioqspisd0edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inteFieldGpioqspisd0edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inteFieldGpioqspisd0edgehighMask)
	}
}

const (
	RegisterProc0inteFieldGpioqspisd1levellowShift = 12
	RegisterProc0inteFieldGpioqspisd1levellowMask  = 0x1000
)

func (r *RegisterProc0inteType) GetGpioqspisd1levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inteFieldGpioqspisd1levellowMask) != 0
}

func (r *RegisterProc0inteType) SetGpioqspisd1levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inteFieldGpioqspisd1levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inteFieldGpioqspisd1levellowMask)
	}
}

const (
	RegisterProc0inteFieldGpioqspisd1levelhighShift = 13
	RegisterProc0inteFieldGpioqspisd1levelhighMask  = 0x2000
)

func (r *RegisterProc0inteType) GetGpioqspisd1levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inteFieldGpioqspisd1levelhighMask) != 0
}

func (r *RegisterProc0inteType) SetGpioqspisd1levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inteFieldGpioqspisd1levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inteFieldGpioqspisd1levelhighMask)
	}
}

const (
	RegisterProc0inteFieldGpioqspisd1edgelowShift = 14
	RegisterProc0inteFieldGpioqspisd1edgelowMask  = 0x4000
)

func (r *RegisterProc0inteType) GetGpioqspisd1edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inteFieldGpioqspisd1edgelowMask) != 0
}

func (r *RegisterProc0inteType) SetGpioqspisd1edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inteFieldGpioqspisd1edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inteFieldGpioqspisd1edgelowMask)
	}
}

const (
	RegisterProc0inteFieldGpioqspisd1edgehighShift = 15
	RegisterProc0inteFieldGpioqspisd1edgehighMask  = 0x8000
)

func (r *RegisterProc0inteType) GetGpioqspisd1edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inteFieldGpioqspisd1edgehighMask) != 0
}

func (r *RegisterProc0inteType) SetGpioqspisd1edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inteFieldGpioqspisd1edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inteFieldGpioqspisd1edgehighMask)
	}
}

const (
	RegisterProc0inteFieldGpioqspisd2levellowShift = 16
	RegisterProc0inteFieldGpioqspisd2levellowMask  = 0x10000
)

func (r *RegisterProc0inteType) GetGpioqspisd2levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inteFieldGpioqspisd2levellowMask) != 0
}

func (r *RegisterProc0inteType) SetGpioqspisd2levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inteFieldGpioqspisd2levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inteFieldGpioqspisd2levellowMask)
	}
}

const (
	RegisterProc0inteFieldGpioqspisd2levelhighShift = 17
	RegisterProc0inteFieldGpioqspisd2levelhighMask  = 0x20000
)

func (r *RegisterProc0inteType) GetGpioqspisd2levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inteFieldGpioqspisd2levelhighMask) != 0
}

func (r *RegisterProc0inteType) SetGpioqspisd2levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inteFieldGpioqspisd2levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inteFieldGpioqspisd2levelhighMask)
	}
}

const (
	RegisterProc0inteFieldGpioqspisd2edgelowShift = 18
	RegisterProc0inteFieldGpioqspisd2edgelowMask  = 0x40000
)

func (r *RegisterProc0inteType) GetGpioqspisd2edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inteFieldGpioqspisd2edgelowMask) != 0
}

func (r *RegisterProc0inteType) SetGpioqspisd2edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inteFieldGpioqspisd2edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inteFieldGpioqspisd2edgelowMask)
	}
}

const (
	RegisterProc0inteFieldGpioqspisd2edgehighShift = 19
	RegisterProc0inteFieldGpioqspisd2edgehighMask  = 0x80000
)

func (r *RegisterProc0inteType) GetGpioqspisd2edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inteFieldGpioqspisd2edgehighMask) != 0
}

func (r *RegisterProc0inteType) SetGpioqspisd2edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inteFieldGpioqspisd2edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inteFieldGpioqspisd2edgehighMask)
	}
}

const (
	RegisterProc0inteFieldGpioqspisd3levellowShift = 20
	RegisterProc0inteFieldGpioqspisd3levellowMask  = 0x100000
)

func (r *RegisterProc0inteType) GetGpioqspisd3levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inteFieldGpioqspisd3levellowMask) != 0
}

func (r *RegisterProc0inteType) SetGpioqspisd3levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inteFieldGpioqspisd3levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inteFieldGpioqspisd3levellowMask)
	}
}

const (
	RegisterProc0inteFieldGpioqspisd3levelhighShift = 21
	RegisterProc0inteFieldGpioqspisd3levelhighMask  = 0x200000
)

func (r *RegisterProc0inteType) GetGpioqspisd3levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inteFieldGpioqspisd3levelhighMask) != 0
}

func (r *RegisterProc0inteType) SetGpioqspisd3levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inteFieldGpioqspisd3levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inteFieldGpioqspisd3levelhighMask)
	}
}

const (
	RegisterProc0inteFieldGpioqspisd3edgelowShift = 22
	RegisterProc0inteFieldGpioqspisd3edgelowMask  = 0x400000
)

func (r *RegisterProc0inteType) GetGpioqspisd3edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inteFieldGpioqspisd3edgelowMask) != 0
}

func (r *RegisterProc0inteType) SetGpioqspisd3edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inteFieldGpioqspisd3edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inteFieldGpioqspisd3edgelowMask)
	}
}

const (
	RegisterProc0inteFieldGpioqspisd3edgehighShift = 23
	RegisterProc0inteFieldGpioqspisd3edgehighMask  = 0x800000
)

func (r *RegisterProc0inteType) GetGpioqspisd3edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inteFieldGpioqspisd3edgehighMask) != 0
}

func (r *RegisterProc0inteType) SetGpioqspisd3edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inteFieldGpioqspisd3edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inteFieldGpioqspisd3edgehighMask)
	}
}

// RegisterProc0intfType Interrupt Force for proc0
type RegisterProc0intfType uint32

func (r *RegisterProc0intfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProc0intfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProc0intfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProc0intfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProc0intfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProc0intfFieldGpioqspisclklevellowShift = 0
	RegisterProc0intfFieldGpioqspisclklevellowMask  = 0x1
)

func (r *RegisterProc0intfType) GetGpioqspisclklevellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intfFieldGpioqspisclklevellowMask) != 0
}

func (r *RegisterProc0intfType) SetGpioqspisclklevellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intfFieldGpioqspisclklevellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intfFieldGpioqspisclklevellowMask)
	}
}

const (
	RegisterProc0intfFieldGpioqspisclklevelhighShift = 1
	RegisterProc0intfFieldGpioqspisclklevelhighMask  = 0x2
)

func (r *RegisterProc0intfType) GetGpioqspisclklevelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intfFieldGpioqspisclklevelhighMask) != 0
}

func (r *RegisterProc0intfType) SetGpioqspisclklevelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intfFieldGpioqspisclklevelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intfFieldGpioqspisclklevelhighMask)
	}
}

const (
	RegisterProc0intfFieldGpioqspisclkedgelowShift = 2
	RegisterProc0intfFieldGpioqspisclkedgelowMask  = 0x4
)

func (r *RegisterProc0intfType) GetGpioqspisclkedgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intfFieldGpioqspisclkedgelowMask) != 0
}

func (r *RegisterProc0intfType) SetGpioqspisclkedgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intfFieldGpioqspisclkedgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intfFieldGpioqspisclkedgelowMask)
	}
}

const (
	RegisterProc0intfFieldGpioqspisclkedgehighShift = 3
	RegisterProc0intfFieldGpioqspisclkedgehighMask  = 0x8
)

func (r *RegisterProc0intfType) GetGpioqspisclkedgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intfFieldGpioqspisclkedgehighMask) != 0
}

func (r *RegisterProc0intfType) SetGpioqspisclkedgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intfFieldGpioqspisclkedgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intfFieldGpioqspisclkedgehighMask)
	}
}

const (
	RegisterProc0intfFieldGpioqspisslevellowShift = 4
	RegisterProc0intfFieldGpioqspisslevellowMask  = 0x10
)

func (r *RegisterProc0intfType) GetGpioqspisslevellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intfFieldGpioqspisslevellowMask) != 0
}

func (r *RegisterProc0intfType) SetGpioqspisslevellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intfFieldGpioqspisslevellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intfFieldGpioqspisslevellowMask)
	}
}

const (
	RegisterProc0intfFieldGpioqspisslevelhighShift = 5
	RegisterProc0intfFieldGpioqspisslevelhighMask  = 0x20
)

func (r *RegisterProc0intfType) GetGpioqspisslevelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intfFieldGpioqspisslevelhighMask) != 0
}

func (r *RegisterProc0intfType) SetGpioqspisslevelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intfFieldGpioqspisslevelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intfFieldGpioqspisslevelhighMask)
	}
}

const (
	RegisterProc0intfFieldGpioqspissedgelowShift = 6
	RegisterProc0intfFieldGpioqspissedgelowMask  = 0x40
)

func (r *RegisterProc0intfType) GetGpioqspissedgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intfFieldGpioqspissedgelowMask) != 0
}

func (r *RegisterProc0intfType) SetGpioqspissedgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intfFieldGpioqspissedgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intfFieldGpioqspissedgelowMask)
	}
}

const (
	RegisterProc0intfFieldGpioqspissedgehighShift = 7
	RegisterProc0intfFieldGpioqspissedgehighMask  = 0x80
)

func (r *RegisterProc0intfType) GetGpioqspissedgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intfFieldGpioqspissedgehighMask) != 0
}

func (r *RegisterProc0intfType) SetGpioqspissedgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intfFieldGpioqspissedgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intfFieldGpioqspissedgehighMask)
	}
}

const (
	RegisterProc0intfFieldGpioqspisd0levellowShift = 8
	RegisterProc0intfFieldGpioqspisd0levellowMask  = 0x100
)

func (r *RegisterProc0intfType) GetGpioqspisd0levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intfFieldGpioqspisd0levellowMask) != 0
}

func (r *RegisterProc0intfType) SetGpioqspisd0levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intfFieldGpioqspisd0levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intfFieldGpioqspisd0levellowMask)
	}
}

const (
	RegisterProc0intfFieldGpioqspisd0levelhighShift = 9
	RegisterProc0intfFieldGpioqspisd0levelhighMask  = 0x200
)

func (r *RegisterProc0intfType) GetGpioqspisd0levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intfFieldGpioqspisd0levelhighMask) != 0
}

func (r *RegisterProc0intfType) SetGpioqspisd0levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intfFieldGpioqspisd0levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intfFieldGpioqspisd0levelhighMask)
	}
}

const (
	RegisterProc0intfFieldGpioqspisd0edgelowShift = 10
	RegisterProc0intfFieldGpioqspisd0edgelowMask  = 0x400
)

func (r *RegisterProc0intfType) GetGpioqspisd0edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intfFieldGpioqspisd0edgelowMask) != 0
}

func (r *RegisterProc0intfType) SetGpioqspisd0edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intfFieldGpioqspisd0edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intfFieldGpioqspisd0edgelowMask)
	}
}

const (
	RegisterProc0intfFieldGpioqspisd0edgehighShift = 11
	RegisterProc0intfFieldGpioqspisd0edgehighMask  = 0x800
)

func (r *RegisterProc0intfType) GetGpioqspisd0edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intfFieldGpioqspisd0edgehighMask) != 0
}

func (r *RegisterProc0intfType) SetGpioqspisd0edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intfFieldGpioqspisd0edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intfFieldGpioqspisd0edgehighMask)
	}
}

const (
	RegisterProc0intfFieldGpioqspisd1levellowShift = 12
	RegisterProc0intfFieldGpioqspisd1levellowMask  = 0x1000
)

func (r *RegisterProc0intfType) GetGpioqspisd1levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intfFieldGpioqspisd1levellowMask) != 0
}

func (r *RegisterProc0intfType) SetGpioqspisd1levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intfFieldGpioqspisd1levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intfFieldGpioqspisd1levellowMask)
	}
}

const (
	RegisterProc0intfFieldGpioqspisd1levelhighShift = 13
	RegisterProc0intfFieldGpioqspisd1levelhighMask  = 0x2000
)

func (r *RegisterProc0intfType) GetGpioqspisd1levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intfFieldGpioqspisd1levelhighMask) != 0
}

func (r *RegisterProc0intfType) SetGpioqspisd1levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intfFieldGpioqspisd1levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intfFieldGpioqspisd1levelhighMask)
	}
}

const (
	RegisterProc0intfFieldGpioqspisd1edgelowShift = 14
	RegisterProc0intfFieldGpioqspisd1edgelowMask  = 0x4000
)

func (r *RegisterProc0intfType) GetGpioqspisd1edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intfFieldGpioqspisd1edgelowMask) != 0
}

func (r *RegisterProc0intfType) SetGpioqspisd1edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intfFieldGpioqspisd1edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intfFieldGpioqspisd1edgelowMask)
	}
}

const (
	RegisterProc0intfFieldGpioqspisd1edgehighShift = 15
	RegisterProc0intfFieldGpioqspisd1edgehighMask  = 0x8000
)

func (r *RegisterProc0intfType) GetGpioqspisd1edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intfFieldGpioqspisd1edgehighMask) != 0
}

func (r *RegisterProc0intfType) SetGpioqspisd1edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intfFieldGpioqspisd1edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intfFieldGpioqspisd1edgehighMask)
	}
}

const (
	RegisterProc0intfFieldGpioqspisd2levellowShift = 16
	RegisterProc0intfFieldGpioqspisd2levellowMask  = 0x10000
)

func (r *RegisterProc0intfType) GetGpioqspisd2levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intfFieldGpioqspisd2levellowMask) != 0
}

func (r *RegisterProc0intfType) SetGpioqspisd2levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intfFieldGpioqspisd2levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intfFieldGpioqspisd2levellowMask)
	}
}

const (
	RegisterProc0intfFieldGpioqspisd2levelhighShift = 17
	RegisterProc0intfFieldGpioqspisd2levelhighMask  = 0x20000
)

func (r *RegisterProc0intfType) GetGpioqspisd2levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intfFieldGpioqspisd2levelhighMask) != 0
}

func (r *RegisterProc0intfType) SetGpioqspisd2levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intfFieldGpioqspisd2levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intfFieldGpioqspisd2levelhighMask)
	}
}

const (
	RegisterProc0intfFieldGpioqspisd2edgelowShift = 18
	RegisterProc0intfFieldGpioqspisd2edgelowMask  = 0x40000
)

func (r *RegisterProc0intfType) GetGpioqspisd2edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intfFieldGpioqspisd2edgelowMask) != 0
}

func (r *RegisterProc0intfType) SetGpioqspisd2edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intfFieldGpioqspisd2edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intfFieldGpioqspisd2edgelowMask)
	}
}

const (
	RegisterProc0intfFieldGpioqspisd2edgehighShift = 19
	RegisterProc0intfFieldGpioqspisd2edgehighMask  = 0x80000
)

func (r *RegisterProc0intfType) GetGpioqspisd2edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intfFieldGpioqspisd2edgehighMask) != 0
}

func (r *RegisterProc0intfType) SetGpioqspisd2edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intfFieldGpioqspisd2edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intfFieldGpioqspisd2edgehighMask)
	}
}

const (
	RegisterProc0intfFieldGpioqspisd3levellowShift = 20
	RegisterProc0intfFieldGpioqspisd3levellowMask  = 0x100000
)

func (r *RegisterProc0intfType) GetGpioqspisd3levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intfFieldGpioqspisd3levellowMask) != 0
}

func (r *RegisterProc0intfType) SetGpioqspisd3levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intfFieldGpioqspisd3levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intfFieldGpioqspisd3levellowMask)
	}
}

const (
	RegisterProc0intfFieldGpioqspisd3levelhighShift = 21
	RegisterProc0intfFieldGpioqspisd3levelhighMask  = 0x200000
)

func (r *RegisterProc0intfType) GetGpioqspisd3levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intfFieldGpioqspisd3levelhighMask) != 0
}

func (r *RegisterProc0intfType) SetGpioqspisd3levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intfFieldGpioqspisd3levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intfFieldGpioqspisd3levelhighMask)
	}
}

const (
	RegisterProc0intfFieldGpioqspisd3edgelowShift = 22
	RegisterProc0intfFieldGpioqspisd3edgelowMask  = 0x400000
)

func (r *RegisterProc0intfType) GetGpioqspisd3edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intfFieldGpioqspisd3edgelowMask) != 0
}

func (r *RegisterProc0intfType) SetGpioqspisd3edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intfFieldGpioqspisd3edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intfFieldGpioqspisd3edgelowMask)
	}
}

const (
	RegisterProc0intfFieldGpioqspisd3edgehighShift = 23
	RegisterProc0intfFieldGpioqspisd3edgehighMask  = 0x800000
)

func (r *RegisterProc0intfType) GetGpioqspisd3edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intfFieldGpioqspisd3edgehighMask) != 0
}

func (r *RegisterProc0intfType) SetGpioqspisd3edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intfFieldGpioqspisd3edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intfFieldGpioqspisd3edgehighMask)
	}
}

// RegisterProc0intsType Interrupt status after masking & forcing for proc0
type RegisterProc0intsType uint32

func (r *RegisterProc0intsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProc0intsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProc0intsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProc0intsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProc0intsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProc0intsFieldGpioqspisclklevellowShift = 0
	RegisterProc0intsFieldGpioqspisclklevellowMask  = 0x1
)

func (r *RegisterProc0intsType) GetGpioqspisclklevellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intsFieldGpioqspisclklevellowMask) != 0
}

const (
	RegisterProc0intsFieldGpioqspisclklevelhighShift = 1
	RegisterProc0intsFieldGpioqspisclklevelhighMask  = 0x2
)

func (r *RegisterProc0intsType) GetGpioqspisclklevelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intsFieldGpioqspisclklevelhighMask) != 0
}

const (
	RegisterProc0intsFieldGpioqspisclkedgelowShift = 2
	RegisterProc0intsFieldGpioqspisclkedgelowMask  = 0x4
)

func (r *RegisterProc0intsType) GetGpioqspisclkedgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intsFieldGpioqspisclkedgelowMask) != 0
}

const (
	RegisterProc0intsFieldGpioqspisclkedgehighShift = 3
	RegisterProc0intsFieldGpioqspisclkedgehighMask  = 0x8
)

func (r *RegisterProc0intsType) GetGpioqspisclkedgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intsFieldGpioqspisclkedgehighMask) != 0
}

const (
	RegisterProc0intsFieldGpioqspisslevellowShift = 4
	RegisterProc0intsFieldGpioqspisslevellowMask  = 0x10
)

func (r *RegisterProc0intsType) GetGpioqspisslevellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intsFieldGpioqspisslevellowMask) != 0
}

const (
	RegisterProc0intsFieldGpioqspisslevelhighShift = 5
	RegisterProc0intsFieldGpioqspisslevelhighMask  = 0x20
)

func (r *RegisterProc0intsType) GetGpioqspisslevelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intsFieldGpioqspisslevelhighMask) != 0
}

const (
	RegisterProc0intsFieldGpioqspissedgelowShift = 6
	RegisterProc0intsFieldGpioqspissedgelowMask  = 0x40
)

func (r *RegisterProc0intsType) GetGpioqspissedgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intsFieldGpioqspissedgelowMask) != 0
}

const (
	RegisterProc0intsFieldGpioqspissedgehighShift = 7
	RegisterProc0intsFieldGpioqspissedgehighMask  = 0x80
)

func (r *RegisterProc0intsType) GetGpioqspissedgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intsFieldGpioqspissedgehighMask) != 0
}

const (
	RegisterProc0intsFieldGpioqspisd0levellowShift = 8
	RegisterProc0intsFieldGpioqspisd0levellowMask  = 0x100
)

func (r *RegisterProc0intsType) GetGpioqspisd0levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intsFieldGpioqspisd0levellowMask) != 0
}

const (
	RegisterProc0intsFieldGpioqspisd0levelhighShift = 9
	RegisterProc0intsFieldGpioqspisd0levelhighMask  = 0x200
)

func (r *RegisterProc0intsType) GetGpioqspisd0levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intsFieldGpioqspisd0levelhighMask) != 0
}

const (
	RegisterProc0intsFieldGpioqspisd0edgelowShift = 10
	RegisterProc0intsFieldGpioqspisd0edgelowMask  = 0x400
)

func (r *RegisterProc0intsType) GetGpioqspisd0edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intsFieldGpioqspisd0edgelowMask) != 0
}

const (
	RegisterProc0intsFieldGpioqspisd0edgehighShift = 11
	RegisterProc0intsFieldGpioqspisd0edgehighMask  = 0x800
)

func (r *RegisterProc0intsType) GetGpioqspisd0edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intsFieldGpioqspisd0edgehighMask) != 0
}

const (
	RegisterProc0intsFieldGpioqspisd1levellowShift = 12
	RegisterProc0intsFieldGpioqspisd1levellowMask  = 0x1000
)

func (r *RegisterProc0intsType) GetGpioqspisd1levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intsFieldGpioqspisd1levellowMask) != 0
}

const (
	RegisterProc0intsFieldGpioqspisd1levelhighShift = 13
	RegisterProc0intsFieldGpioqspisd1levelhighMask  = 0x2000
)

func (r *RegisterProc0intsType) GetGpioqspisd1levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intsFieldGpioqspisd1levelhighMask) != 0
}

const (
	RegisterProc0intsFieldGpioqspisd1edgelowShift = 14
	RegisterProc0intsFieldGpioqspisd1edgelowMask  = 0x4000
)

func (r *RegisterProc0intsType) GetGpioqspisd1edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intsFieldGpioqspisd1edgelowMask) != 0
}

const (
	RegisterProc0intsFieldGpioqspisd1edgehighShift = 15
	RegisterProc0intsFieldGpioqspisd1edgehighMask  = 0x8000
)

func (r *RegisterProc0intsType) GetGpioqspisd1edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intsFieldGpioqspisd1edgehighMask) != 0
}

const (
	RegisterProc0intsFieldGpioqspisd2levellowShift = 16
	RegisterProc0intsFieldGpioqspisd2levellowMask  = 0x10000
)

func (r *RegisterProc0intsType) GetGpioqspisd2levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intsFieldGpioqspisd2levellowMask) != 0
}

const (
	RegisterProc0intsFieldGpioqspisd2levelhighShift = 17
	RegisterProc0intsFieldGpioqspisd2levelhighMask  = 0x20000
)

func (r *RegisterProc0intsType) GetGpioqspisd2levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intsFieldGpioqspisd2levelhighMask) != 0
}

const (
	RegisterProc0intsFieldGpioqspisd2edgelowShift = 18
	RegisterProc0intsFieldGpioqspisd2edgelowMask  = 0x40000
)

func (r *RegisterProc0intsType) GetGpioqspisd2edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intsFieldGpioqspisd2edgelowMask) != 0
}

const (
	RegisterProc0intsFieldGpioqspisd2edgehighShift = 19
	RegisterProc0intsFieldGpioqspisd2edgehighMask  = 0x80000
)

func (r *RegisterProc0intsType) GetGpioqspisd2edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intsFieldGpioqspisd2edgehighMask) != 0
}

const (
	RegisterProc0intsFieldGpioqspisd3levellowShift = 20
	RegisterProc0intsFieldGpioqspisd3levellowMask  = 0x100000
)

func (r *RegisterProc0intsType) GetGpioqspisd3levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intsFieldGpioqspisd3levellowMask) != 0
}

const (
	RegisterProc0intsFieldGpioqspisd3levelhighShift = 21
	RegisterProc0intsFieldGpioqspisd3levelhighMask  = 0x200000
)

func (r *RegisterProc0intsType) GetGpioqspisd3levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intsFieldGpioqspisd3levelhighMask) != 0
}

const (
	RegisterProc0intsFieldGpioqspisd3edgelowShift = 22
	RegisterProc0intsFieldGpioqspisd3edgelowMask  = 0x400000
)

func (r *RegisterProc0intsType) GetGpioqspisd3edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intsFieldGpioqspisd3edgelowMask) != 0
}

const (
	RegisterProc0intsFieldGpioqspisd3edgehighShift = 23
	RegisterProc0intsFieldGpioqspisd3edgehighMask  = 0x800000
)

func (r *RegisterProc0intsType) GetGpioqspisd3edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intsFieldGpioqspisd3edgehighMask) != 0
}

// RegisterProc1inteType Interrupt Enable for proc1
type RegisterProc1inteType uint32

func (r *RegisterProc1inteType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProc1inteType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProc1inteType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProc1inteType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProc1inteType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProc1inteFieldGpioqspisclklevellowShift = 0
	RegisterProc1inteFieldGpioqspisclklevellowMask  = 0x1
)

func (r *RegisterProc1inteType) GetGpioqspisclklevellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inteFieldGpioqspisclklevellowMask) != 0
}

func (r *RegisterProc1inteType) SetGpioqspisclklevellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inteFieldGpioqspisclklevellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inteFieldGpioqspisclklevellowMask)
	}
}

const (
	RegisterProc1inteFieldGpioqspisclklevelhighShift = 1
	RegisterProc1inteFieldGpioqspisclklevelhighMask  = 0x2
)

func (r *RegisterProc1inteType) GetGpioqspisclklevelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inteFieldGpioqspisclklevelhighMask) != 0
}

func (r *RegisterProc1inteType) SetGpioqspisclklevelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inteFieldGpioqspisclklevelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inteFieldGpioqspisclklevelhighMask)
	}
}

const (
	RegisterProc1inteFieldGpioqspisclkedgelowShift = 2
	RegisterProc1inteFieldGpioqspisclkedgelowMask  = 0x4
)

func (r *RegisterProc1inteType) GetGpioqspisclkedgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inteFieldGpioqspisclkedgelowMask) != 0
}

func (r *RegisterProc1inteType) SetGpioqspisclkedgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inteFieldGpioqspisclkedgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inteFieldGpioqspisclkedgelowMask)
	}
}

const (
	RegisterProc1inteFieldGpioqspisclkedgehighShift = 3
	RegisterProc1inteFieldGpioqspisclkedgehighMask  = 0x8
)

func (r *RegisterProc1inteType) GetGpioqspisclkedgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inteFieldGpioqspisclkedgehighMask) != 0
}

func (r *RegisterProc1inteType) SetGpioqspisclkedgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inteFieldGpioqspisclkedgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inteFieldGpioqspisclkedgehighMask)
	}
}

const (
	RegisterProc1inteFieldGpioqspisslevellowShift = 4
	RegisterProc1inteFieldGpioqspisslevellowMask  = 0x10
)

func (r *RegisterProc1inteType) GetGpioqspisslevellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inteFieldGpioqspisslevellowMask) != 0
}

func (r *RegisterProc1inteType) SetGpioqspisslevellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inteFieldGpioqspisslevellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inteFieldGpioqspisslevellowMask)
	}
}

const (
	RegisterProc1inteFieldGpioqspisslevelhighShift = 5
	RegisterProc1inteFieldGpioqspisslevelhighMask  = 0x20
)

func (r *RegisterProc1inteType) GetGpioqspisslevelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inteFieldGpioqspisslevelhighMask) != 0
}

func (r *RegisterProc1inteType) SetGpioqspisslevelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inteFieldGpioqspisslevelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inteFieldGpioqspisslevelhighMask)
	}
}

const (
	RegisterProc1inteFieldGpioqspissedgelowShift = 6
	RegisterProc1inteFieldGpioqspissedgelowMask  = 0x40
)

func (r *RegisterProc1inteType) GetGpioqspissedgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inteFieldGpioqspissedgelowMask) != 0
}

func (r *RegisterProc1inteType) SetGpioqspissedgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inteFieldGpioqspissedgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inteFieldGpioqspissedgelowMask)
	}
}

const (
	RegisterProc1inteFieldGpioqspissedgehighShift = 7
	RegisterProc1inteFieldGpioqspissedgehighMask  = 0x80
)

func (r *RegisterProc1inteType) GetGpioqspissedgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inteFieldGpioqspissedgehighMask) != 0
}

func (r *RegisterProc1inteType) SetGpioqspissedgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inteFieldGpioqspissedgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inteFieldGpioqspissedgehighMask)
	}
}

const (
	RegisterProc1inteFieldGpioqspisd0levellowShift = 8
	RegisterProc1inteFieldGpioqspisd0levellowMask  = 0x100
)

func (r *RegisterProc1inteType) GetGpioqspisd0levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inteFieldGpioqspisd0levellowMask) != 0
}

func (r *RegisterProc1inteType) SetGpioqspisd0levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inteFieldGpioqspisd0levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inteFieldGpioqspisd0levellowMask)
	}
}

const (
	RegisterProc1inteFieldGpioqspisd0levelhighShift = 9
	RegisterProc1inteFieldGpioqspisd0levelhighMask  = 0x200
)

func (r *RegisterProc1inteType) GetGpioqspisd0levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inteFieldGpioqspisd0levelhighMask) != 0
}

func (r *RegisterProc1inteType) SetGpioqspisd0levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inteFieldGpioqspisd0levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inteFieldGpioqspisd0levelhighMask)
	}
}

const (
	RegisterProc1inteFieldGpioqspisd0edgelowShift = 10
	RegisterProc1inteFieldGpioqspisd0edgelowMask  = 0x400
)

func (r *RegisterProc1inteType) GetGpioqspisd0edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inteFieldGpioqspisd0edgelowMask) != 0
}

func (r *RegisterProc1inteType) SetGpioqspisd0edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inteFieldGpioqspisd0edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inteFieldGpioqspisd0edgelowMask)
	}
}

const (
	RegisterProc1inteFieldGpioqspisd0edgehighShift = 11
	RegisterProc1inteFieldGpioqspisd0edgehighMask  = 0x800
)

func (r *RegisterProc1inteType) GetGpioqspisd0edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inteFieldGpioqspisd0edgehighMask) != 0
}

func (r *RegisterProc1inteType) SetGpioqspisd0edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inteFieldGpioqspisd0edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inteFieldGpioqspisd0edgehighMask)
	}
}

const (
	RegisterProc1inteFieldGpioqspisd1levellowShift = 12
	RegisterProc1inteFieldGpioqspisd1levellowMask  = 0x1000
)

func (r *RegisterProc1inteType) GetGpioqspisd1levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inteFieldGpioqspisd1levellowMask) != 0
}

func (r *RegisterProc1inteType) SetGpioqspisd1levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inteFieldGpioqspisd1levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inteFieldGpioqspisd1levellowMask)
	}
}

const (
	RegisterProc1inteFieldGpioqspisd1levelhighShift = 13
	RegisterProc1inteFieldGpioqspisd1levelhighMask  = 0x2000
)

func (r *RegisterProc1inteType) GetGpioqspisd1levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inteFieldGpioqspisd1levelhighMask) != 0
}

func (r *RegisterProc1inteType) SetGpioqspisd1levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inteFieldGpioqspisd1levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inteFieldGpioqspisd1levelhighMask)
	}
}

const (
	RegisterProc1inteFieldGpioqspisd1edgelowShift = 14
	RegisterProc1inteFieldGpioqspisd1edgelowMask  = 0x4000
)

func (r *RegisterProc1inteType) GetGpioqspisd1edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inteFieldGpioqspisd1edgelowMask) != 0
}

func (r *RegisterProc1inteType) SetGpioqspisd1edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inteFieldGpioqspisd1edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inteFieldGpioqspisd1edgelowMask)
	}
}

const (
	RegisterProc1inteFieldGpioqspisd1edgehighShift = 15
	RegisterProc1inteFieldGpioqspisd1edgehighMask  = 0x8000
)

func (r *RegisterProc1inteType) GetGpioqspisd1edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inteFieldGpioqspisd1edgehighMask) != 0
}

func (r *RegisterProc1inteType) SetGpioqspisd1edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inteFieldGpioqspisd1edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inteFieldGpioqspisd1edgehighMask)
	}
}

const (
	RegisterProc1inteFieldGpioqspisd2levellowShift = 16
	RegisterProc1inteFieldGpioqspisd2levellowMask  = 0x10000
)

func (r *RegisterProc1inteType) GetGpioqspisd2levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inteFieldGpioqspisd2levellowMask) != 0
}

func (r *RegisterProc1inteType) SetGpioqspisd2levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inteFieldGpioqspisd2levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inteFieldGpioqspisd2levellowMask)
	}
}

const (
	RegisterProc1inteFieldGpioqspisd2levelhighShift = 17
	RegisterProc1inteFieldGpioqspisd2levelhighMask  = 0x20000
)

func (r *RegisterProc1inteType) GetGpioqspisd2levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inteFieldGpioqspisd2levelhighMask) != 0
}

func (r *RegisterProc1inteType) SetGpioqspisd2levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inteFieldGpioqspisd2levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inteFieldGpioqspisd2levelhighMask)
	}
}

const (
	RegisterProc1inteFieldGpioqspisd2edgelowShift = 18
	RegisterProc1inteFieldGpioqspisd2edgelowMask  = 0x40000
)

func (r *RegisterProc1inteType) GetGpioqspisd2edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inteFieldGpioqspisd2edgelowMask) != 0
}

func (r *RegisterProc1inteType) SetGpioqspisd2edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inteFieldGpioqspisd2edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inteFieldGpioqspisd2edgelowMask)
	}
}

const (
	RegisterProc1inteFieldGpioqspisd2edgehighShift = 19
	RegisterProc1inteFieldGpioqspisd2edgehighMask  = 0x80000
)

func (r *RegisterProc1inteType) GetGpioqspisd2edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inteFieldGpioqspisd2edgehighMask) != 0
}

func (r *RegisterProc1inteType) SetGpioqspisd2edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inteFieldGpioqspisd2edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inteFieldGpioqspisd2edgehighMask)
	}
}

const (
	RegisterProc1inteFieldGpioqspisd3levellowShift = 20
	RegisterProc1inteFieldGpioqspisd3levellowMask  = 0x100000
)

func (r *RegisterProc1inteType) GetGpioqspisd3levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inteFieldGpioqspisd3levellowMask) != 0
}

func (r *RegisterProc1inteType) SetGpioqspisd3levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inteFieldGpioqspisd3levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inteFieldGpioqspisd3levellowMask)
	}
}

const (
	RegisterProc1inteFieldGpioqspisd3levelhighShift = 21
	RegisterProc1inteFieldGpioqspisd3levelhighMask  = 0x200000
)

func (r *RegisterProc1inteType) GetGpioqspisd3levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inteFieldGpioqspisd3levelhighMask) != 0
}

func (r *RegisterProc1inteType) SetGpioqspisd3levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inteFieldGpioqspisd3levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inteFieldGpioqspisd3levelhighMask)
	}
}

const (
	RegisterProc1inteFieldGpioqspisd3edgelowShift = 22
	RegisterProc1inteFieldGpioqspisd3edgelowMask  = 0x400000
)

func (r *RegisterProc1inteType) GetGpioqspisd3edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inteFieldGpioqspisd3edgelowMask) != 0
}

func (r *RegisterProc1inteType) SetGpioqspisd3edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inteFieldGpioqspisd3edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inteFieldGpioqspisd3edgelowMask)
	}
}

const (
	RegisterProc1inteFieldGpioqspisd3edgehighShift = 23
	RegisterProc1inteFieldGpioqspisd3edgehighMask  = 0x800000
)

func (r *RegisterProc1inteType) GetGpioqspisd3edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inteFieldGpioqspisd3edgehighMask) != 0
}

func (r *RegisterProc1inteType) SetGpioqspisd3edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inteFieldGpioqspisd3edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inteFieldGpioqspisd3edgehighMask)
	}
}

// RegisterProc1intfType Interrupt Force for proc1
type RegisterProc1intfType uint32

func (r *RegisterProc1intfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProc1intfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProc1intfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProc1intfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProc1intfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProc1intfFieldGpioqspisclklevellowShift = 0
	RegisterProc1intfFieldGpioqspisclklevellowMask  = 0x1
)

func (r *RegisterProc1intfType) GetGpioqspisclklevellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intfFieldGpioqspisclklevellowMask) != 0
}

func (r *RegisterProc1intfType) SetGpioqspisclklevellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intfFieldGpioqspisclklevellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intfFieldGpioqspisclklevellowMask)
	}
}

const (
	RegisterProc1intfFieldGpioqspisclklevelhighShift = 1
	RegisterProc1intfFieldGpioqspisclklevelhighMask  = 0x2
)

func (r *RegisterProc1intfType) GetGpioqspisclklevelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intfFieldGpioqspisclklevelhighMask) != 0
}

func (r *RegisterProc1intfType) SetGpioqspisclklevelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intfFieldGpioqspisclklevelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intfFieldGpioqspisclklevelhighMask)
	}
}

const (
	RegisterProc1intfFieldGpioqspisclkedgelowShift = 2
	RegisterProc1intfFieldGpioqspisclkedgelowMask  = 0x4
)

func (r *RegisterProc1intfType) GetGpioqspisclkedgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intfFieldGpioqspisclkedgelowMask) != 0
}

func (r *RegisterProc1intfType) SetGpioqspisclkedgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intfFieldGpioqspisclkedgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intfFieldGpioqspisclkedgelowMask)
	}
}

const (
	RegisterProc1intfFieldGpioqspisclkedgehighShift = 3
	RegisterProc1intfFieldGpioqspisclkedgehighMask  = 0x8
)

func (r *RegisterProc1intfType) GetGpioqspisclkedgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intfFieldGpioqspisclkedgehighMask) != 0
}

func (r *RegisterProc1intfType) SetGpioqspisclkedgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intfFieldGpioqspisclkedgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intfFieldGpioqspisclkedgehighMask)
	}
}

const (
	RegisterProc1intfFieldGpioqspisslevellowShift = 4
	RegisterProc1intfFieldGpioqspisslevellowMask  = 0x10
)

func (r *RegisterProc1intfType) GetGpioqspisslevellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intfFieldGpioqspisslevellowMask) != 0
}

func (r *RegisterProc1intfType) SetGpioqspisslevellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intfFieldGpioqspisslevellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intfFieldGpioqspisslevellowMask)
	}
}

const (
	RegisterProc1intfFieldGpioqspisslevelhighShift = 5
	RegisterProc1intfFieldGpioqspisslevelhighMask  = 0x20
)

func (r *RegisterProc1intfType) GetGpioqspisslevelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intfFieldGpioqspisslevelhighMask) != 0
}

func (r *RegisterProc1intfType) SetGpioqspisslevelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intfFieldGpioqspisslevelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intfFieldGpioqspisslevelhighMask)
	}
}

const (
	RegisterProc1intfFieldGpioqspissedgelowShift = 6
	RegisterProc1intfFieldGpioqspissedgelowMask  = 0x40
)

func (r *RegisterProc1intfType) GetGpioqspissedgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intfFieldGpioqspissedgelowMask) != 0
}

func (r *RegisterProc1intfType) SetGpioqspissedgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intfFieldGpioqspissedgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intfFieldGpioqspissedgelowMask)
	}
}

const (
	RegisterProc1intfFieldGpioqspissedgehighShift = 7
	RegisterProc1intfFieldGpioqspissedgehighMask  = 0x80
)

func (r *RegisterProc1intfType) GetGpioqspissedgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intfFieldGpioqspissedgehighMask) != 0
}

func (r *RegisterProc1intfType) SetGpioqspissedgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intfFieldGpioqspissedgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intfFieldGpioqspissedgehighMask)
	}
}

const (
	RegisterProc1intfFieldGpioqspisd0levellowShift = 8
	RegisterProc1intfFieldGpioqspisd0levellowMask  = 0x100
)

func (r *RegisterProc1intfType) GetGpioqspisd0levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intfFieldGpioqspisd0levellowMask) != 0
}

func (r *RegisterProc1intfType) SetGpioqspisd0levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intfFieldGpioqspisd0levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intfFieldGpioqspisd0levellowMask)
	}
}

const (
	RegisterProc1intfFieldGpioqspisd0levelhighShift = 9
	RegisterProc1intfFieldGpioqspisd0levelhighMask  = 0x200
)

func (r *RegisterProc1intfType) GetGpioqspisd0levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intfFieldGpioqspisd0levelhighMask) != 0
}

func (r *RegisterProc1intfType) SetGpioqspisd0levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intfFieldGpioqspisd0levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intfFieldGpioqspisd0levelhighMask)
	}
}

const (
	RegisterProc1intfFieldGpioqspisd0edgelowShift = 10
	RegisterProc1intfFieldGpioqspisd0edgelowMask  = 0x400
)

func (r *RegisterProc1intfType) GetGpioqspisd0edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intfFieldGpioqspisd0edgelowMask) != 0
}

func (r *RegisterProc1intfType) SetGpioqspisd0edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intfFieldGpioqspisd0edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intfFieldGpioqspisd0edgelowMask)
	}
}

const (
	RegisterProc1intfFieldGpioqspisd0edgehighShift = 11
	RegisterProc1intfFieldGpioqspisd0edgehighMask  = 0x800
)

func (r *RegisterProc1intfType) GetGpioqspisd0edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intfFieldGpioqspisd0edgehighMask) != 0
}

func (r *RegisterProc1intfType) SetGpioqspisd0edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intfFieldGpioqspisd0edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intfFieldGpioqspisd0edgehighMask)
	}
}

const (
	RegisterProc1intfFieldGpioqspisd1levellowShift = 12
	RegisterProc1intfFieldGpioqspisd1levellowMask  = 0x1000
)

func (r *RegisterProc1intfType) GetGpioqspisd1levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intfFieldGpioqspisd1levellowMask) != 0
}

func (r *RegisterProc1intfType) SetGpioqspisd1levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intfFieldGpioqspisd1levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intfFieldGpioqspisd1levellowMask)
	}
}

const (
	RegisterProc1intfFieldGpioqspisd1levelhighShift = 13
	RegisterProc1intfFieldGpioqspisd1levelhighMask  = 0x2000
)

func (r *RegisterProc1intfType) GetGpioqspisd1levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intfFieldGpioqspisd1levelhighMask) != 0
}

func (r *RegisterProc1intfType) SetGpioqspisd1levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intfFieldGpioqspisd1levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intfFieldGpioqspisd1levelhighMask)
	}
}

const (
	RegisterProc1intfFieldGpioqspisd1edgelowShift = 14
	RegisterProc1intfFieldGpioqspisd1edgelowMask  = 0x4000
)

func (r *RegisterProc1intfType) GetGpioqspisd1edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intfFieldGpioqspisd1edgelowMask) != 0
}

func (r *RegisterProc1intfType) SetGpioqspisd1edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intfFieldGpioqspisd1edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intfFieldGpioqspisd1edgelowMask)
	}
}

const (
	RegisterProc1intfFieldGpioqspisd1edgehighShift = 15
	RegisterProc1intfFieldGpioqspisd1edgehighMask  = 0x8000
)

func (r *RegisterProc1intfType) GetGpioqspisd1edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intfFieldGpioqspisd1edgehighMask) != 0
}

func (r *RegisterProc1intfType) SetGpioqspisd1edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intfFieldGpioqspisd1edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intfFieldGpioqspisd1edgehighMask)
	}
}

const (
	RegisterProc1intfFieldGpioqspisd2levellowShift = 16
	RegisterProc1intfFieldGpioqspisd2levellowMask  = 0x10000
)

func (r *RegisterProc1intfType) GetGpioqspisd2levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intfFieldGpioqspisd2levellowMask) != 0
}

func (r *RegisterProc1intfType) SetGpioqspisd2levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intfFieldGpioqspisd2levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intfFieldGpioqspisd2levellowMask)
	}
}

const (
	RegisterProc1intfFieldGpioqspisd2levelhighShift = 17
	RegisterProc1intfFieldGpioqspisd2levelhighMask  = 0x20000
)

func (r *RegisterProc1intfType) GetGpioqspisd2levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intfFieldGpioqspisd2levelhighMask) != 0
}

func (r *RegisterProc1intfType) SetGpioqspisd2levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intfFieldGpioqspisd2levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intfFieldGpioqspisd2levelhighMask)
	}
}

const (
	RegisterProc1intfFieldGpioqspisd2edgelowShift = 18
	RegisterProc1intfFieldGpioqspisd2edgelowMask  = 0x40000
)

func (r *RegisterProc1intfType) GetGpioqspisd2edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intfFieldGpioqspisd2edgelowMask) != 0
}

func (r *RegisterProc1intfType) SetGpioqspisd2edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intfFieldGpioqspisd2edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intfFieldGpioqspisd2edgelowMask)
	}
}

const (
	RegisterProc1intfFieldGpioqspisd2edgehighShift = 19
	RegisterProc1intfFieldGpioqspisd2edgehighMask  = 0x80000
)

func (r *RegisterProc1intfType) GetGpioqspisd2edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intfFieldGpioqspisd2edgehighMask) != 0
}

func (r *RegisterProc1intfType) SetGpioqspisd2edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intfFieldGpioqspisd2edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intfFieldGpioqspisd2edgehighMask)
	}
}

const (
	RegisterProc1intfFieldGpioqspisd3levellowShift = 20
	RegisterProc1intfFieldGpioqspisd3levellowMask  = 0x100000
)

func (r *RegisterProc1intfType) GetGpioqspisd3levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intfFieldGpioqspisd3levellowMask) != 0
}

func (r *RegisterProc1intfType) SetGpioqspisd3levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intfFieldGpioqspisd3levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intfFieldGpioqspisd3levellowMask)
	}
}

const (
	RegisterProc1intfFieldGpioqspisd3levelhighShift = 21
	RegisterProc1intfFieldGpioqspisd3levelhighMask  = 0x200000
)

func (r *RegisterProc1intfType) GetGpioqspisd3levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intfFieldGpioqspisd3levelhighMask) != 0
}

func (r *RegisterProc1intfType) SetGpioqspisd3levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intfFieldGpioqspisd3levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intfFieldGpioqspisd3levelhighMask)
	}
}

const (
	RegisterProc1intfFieldGpioqspisd3edgelowShift = 22
	RegisterProc1intfFieldGpioqspisd3edgelowMask  = 0x400000
)

func (r *RegisterProc1intfType) GetGpioqspisd3edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intfFieldGpioqspisd3edgelowMask) != 0
}

func (r *RegisterProc1intfType) SetGpioqspisd3edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intfFieldGpioqspisd3edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intfFieldGpioqspisd3edgelowMask)
	}
}

const (
	RegisterProc1intfFieldGpioqspisd3edgehighShift = 23
	RegisterProc1intfFieldGpioqspisd3edgehighMask  = 0x800000
)

func (r *RegisterProc1intfType) GetGpioqspisd3edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intfFieldGpioqspisd3edgehighMask) != 0
}

func (r *RegisterProc1intfType) SetGpioqspisd3edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intfFieldGpioqspisd3edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intfFieldGpioqspisd3edgehighMask)
	}
}

// RegisterProc1intsType Interrupt status after masking & forcing for proc1
type RegisterProc1intsType uint32

func (r *RegisterProc1intsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProc1intsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProc1intsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProc1intsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProc1intsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProc1intsFieldGpioqspisclklevellowShift = 0
	RegisterProc1intsFieldGpioqspisclklevellowMask  = 0x1
)

func (r *RegisterProc1intsType) GetGpioqspisclklevellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intsFieldGpioqspisclklevellowMask) != 0
}

const (
	RegisterProc1intsFieldGpioqspisclklevelhighShift = 1
	RegisterProc1intsFieldGpioqspisclklevelhighMask  = 0x2
)

func (r *RegisterProc1intsType) GetGpioqspisclklevelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intsFieldGpioqspisclklevelhighMask) != 0
}

const (
	RegisterProc1intsFieldGpioqspisclkedgelowShift = 2
	RegisterProc1intsFieldGpioqspisclkedgelowMask  = 0x4
)

func (r *RegisterProc1intsType) GetGpioqspisclkedgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intsFieldGpioqspisclkedgelowMask) != 0
}

const (
	RegisterProc1intsFieldGpioqspisclkedgehighShift = 3
	RegisterProc1intsFieldGpioqspisclkedgehighMask  = 0x8
)

func (r *RegisterProc1intsType) GetGpioqspisclkedgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intsFieldGpioqspisclkedgehighMask) != 0
}

const (
	RegisterProc1intsFieldGpioqspisslevellowShift = 4
	RegisterProc1intsFieldGpioqspisslevellowMask  = 0x10
)

func (r *RegisterProc1intsType) GetGpioqspisslevellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intsFieldGpioqspisslevellowMask) != 0
}

const (
	RegisterProc1intsFieldGpioqspisslevelhighShift = 5
	RegisterProc1intsFieldGpioqspisslevelhighMask  = 0x20
)

func (r *RegisterProc1intsType) GetGpioqspisslevelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intsFieldGpioqspisslevelhighMask) != 0
}

const (
	RegisterProc1intsFieldGpioqspissedgelowShift = 6
	RegisterProc1intsFieldGpioqspissedgelowMask  = 0x40
)

func (r *RegisterProc1intsType) GetGpioqspissedgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intsFieldGpioqspissedgelowMask) != 0
}

const (
	RegisterProc1intsFieldGpioqspissedgehighShift = 7
	RegisterProc1intsFieldGpioqspissedgehighMask  = 0x80
)

func (r *RegisterProc1intsType) GetGpioqspissedgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intsFieldGpioqspissedgehighMask) != 0
}

const (
	RegisterProc1intsFieldGpioqspisd0levellowShift = 8
	RegisterProc1intsFieldGpioqspisd0levellowMask  = 0x100
)

func (r *RegisterProc1intsType) GetGpioqspisd0levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intsFieldGpioqspisd0levellowMask) != 0
}

const (
	RegisterProc1intsFieldGpioqspisd0levelhighShift = 9
	RegisterProc1intsFieldGpioqspisd0levelhighMask  = 0x200
)

func (r *RegisterProc1intsType) GetGpioqspisd0levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intsFieldGpioqspisd0levelhighMask) != 0
}

const (
	RegisterProc1intsFieldGpioqspisd0edgelowShift = 10
	RegisterProc1intsFieldGpioqspisd0edgelowMask  = 0x400
)

func (r *RegisterProc1intsType) GetGpioqspisd0edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intsFieldGpioqspisd0edgelowMask) != 0
}

const (
	RegisterProc1intsFieldGpioqspisd0edgehighShift = 11
	RegisterProc1intsFieldGpioqspisd0edgehighMask  = 0x800
)

func (r *RegisterProc1intsType) GetGpioqspisd0edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intsFieldGpioqspisd0edgehighMask) != 0
}

const (
	RegisterProc1intsFieldGpioqspisd1levellowShift = 12
	RegisterProc1intsFieldGpioqspisd1levellowMask  = 0x1000
)

func (r *RegisterProc1intsType) GetGpioqspisd1levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intsFieldGpioqspisd1levellowMask) != 0
}

const (
	RegisterProc1intsFieldGpioqspisd1levelhighShift = 13
	RegisterProc1intsFieldGpioqspisd1levelhighMask  = 0x2000
)

func (r *RegisterProc1intsType) GetGpioqspisd1levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intsFieldGpioqspisd1levelhighMask) != 0
}

const (
	RegisterProc1intsFieldGpioqspisd1edgelowShift = 14
	RegisterProc1intsFieldGpioqspisd1edgelowMask  = 0x4000
)

func (r *RegisterProc1intsType) GetGpioqspisd1edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intsFieldGpioqspisd1edgelowMask) != 0
}

const (
	RegisterProc1intsFieldGpioqspisd1edgehighShift = 15
	RegisterProc1intsFieldGpioqspisd1edgehighMask  = 0x8000
)

func (r *RegisterProc1intsType) GetGpioqspisd1edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intsFieldGpioqspisd1edgehighMask) != 0
}

const (
	RegisterProc1intsFieldGpioqspisd2levellowShift = 16
	RegisterProc1intsFieldGpioqspisd2levellowMask  = 0x10000
)

func (r *RegisterProc1intsType) GetGpioqspisd2levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intsFieldGpioqspisd2levellowMask) != 0
}

const (
	RegisterProc1intsFieldGpioqspisd2levelhighShift = 17
	RegisterProc1intsFieldGpioqspisd2levelhighMask  = 0x20000
)

func (r *RegisterProc1intsType) GetGpioqspisd2levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intsFieldGpioqspisd2levelhighMask) != 0
}

const (
	RegisterProc1intsFieldGpioqspisd2edgelowShift = 18
	RegisterProc1intsFieldGpioqspisd2edgelowMask  = 0x40000
)

func (r *RegisterProc1intsType) GetGpioqspisd2edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intsFieldGpioqspisd2edgelowMask) != 0
}

const (
	RegisterProc1intsFieldGpioqspisd2edgehighShift = 19
	RegisterProc1intsFieldGpioqspisd2edgehighMask  = 0x80000
)

func (r *RegisterProc1intsType) GetGpioqspisd2edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intsFieldGpioqspisd2edgehighMask) != 0
}

const (
	RegisterProc1intsFieldGpioqspisd3levellowShift = 20
	RegisterProc1intsFieldGpioqspisd3levellowMask  = 0x100000
)

func (r *RegisterProc1intsType) GetGpioqspisd3levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intsFieldGpioqspisd3levellowMask) != 0
}

const (
	RegisterProc1intsFieldGpioqspisd3levelhighShift = 21
	RegisterProc1intsFieldGpioqspisd3levelhighMask  = 0x200000
)

func (r *RegisterProc1intsType) GetGpioqspisd3levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intsFieldGpioqspisd3levelhighMask) != 0
}

const (
	RegisterProc1intsFieldGpioqspisd3edgelowShift = 22
	RegisterProc1intsFieldGpioqspisd3edgelowMask  = 0x400000
)

func (r *RegisterProc1intsType) GetGpioqspisd3edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intsFieldGpioqspisd3edgelowMask) != 0
}

const (
	RegisterProc1intsFieldGpioqspisd3edgehighShift = 23
	RegisterProc1intsFieldGpioqspisd3edgehighMask  = 0x800000
)

func (r *RegisterProc1intsType) GetGpioqspisd3edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intsFieldGpioqspisd3edgehighMask) != 0
}

// RegisterDormantwakeinteType Interrupt Enable for dormant_wake
type RegisterDormantwakeinteType uint32

func (r *RegisterDormantwakeinteType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDormantwakeinteType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDormantwakeinteType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDormantwakeinteType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDormantwakeinteType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDormantwakeinteFieldGpioqspisclklevellowShift = 0
	RegisterDormantwakeinteFieldGpioqspisclklevellowMask  = 0x1
)

func (r *RegisterDormantwakeinteType) GetGpioqspisclklevellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinteFieldGpioqspisclklevellowMask) != 0
}

func (r *RegisterDormantwakeinteType) SetGpioqspisclklevellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinteFieldGpioqspisclklevellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinteFieldGpioqspisclklevellowMask)
	}
}

const (
	RegisterDormantwakeinteFieldGpioqspisclklevelhighShift = 1
	RegisterDormantwakeinteFieldGpioqspisclklevelhighMask  = 0x2
)

func (r *RegisterDormantwakeinteType) GetGpioqspisclklevelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinteFieldGpioqspisclklevelhighMask) != 0
}

func (r *RegisterDormantwakeinteType) SetGpioqspisclklevelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinteFieldGpioqspisclklevelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinteFieldGpioqspisclklevelhighMask)
	}
}

const (
	RegisterDormantwakeinteFieldGpioqspisclkedgelowShift = 2
	RegisterDormantwakeinteFieldGpioqspisclkedgelowMask  = 0x4
)

func (r *RegisterDormantwakeinteType) GetGpioqspisclkedgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinteFieldGpioqspisclkedgelowMask) != 0
}

func (r *RegisterDormantwakeinteType) SetGpioqspisclkedgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinteFieldGpioqspisclkedgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinteFieldGpioqspisclkedgelowMask)
	}
}

const (
	RegisterDormantwakeinteFieldGpioqspisclkedgehighShift = 3
	RegisterDormantwakeinteFieldGpioqspisclkedgehighMask  = 0x8
)

func (r *RegisterDormantwakeinteType) GetGpioqspisclkedgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinteFieldGpioqspisclkedgehighMask) != 0
}

func (r *RegisterDormantwakeinteType) SetGpioqspisclkedgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinteFieldGpioqspisclkedgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinteFieldGpioqspisclkedgehighMask)
	}
}

const (
	RegisterDormantwakeinteFieldGpioqspisslevellowShift = 4
	RegisterDormantwakeinteFieldGpioqspisslevellowMask  = 0x10
)

func (r *RegisterDormantwakeinteType) GetGpioqspisslevellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinteFieldGpioqspisslevellowMask) != 0
}

func (r *RegisterDormantwakeinteType) SetGpioqspisslevellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinteFieldGpioqspisslevellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinteFieldGpioqspisslevellowMask)
	}
}

const (
	RegisterDormantwakeinteFieldGpioqspisslevelhighShift = 5
	RegisterDormantwakeinteFieldGpioqspisslevelhighMask  = 0x20
)

func (r *RegisterDormantwakeinteType) GetGpioqspisslevelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinteFieldGpioqspisslevelhighMask) != 0
}

func (r *RegisterDormantwakeinteType) SetGpioqspisslevelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinteFieldGpioqspisslevelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinteFieldGpioqspisslevelhighMask)
	}
}

const (
	RegisterDormantwakeinteFieldGpioqspissedgelowShift = 6
	RegisterDormantwakeinteFieldGpioqspissedgelowMask  = 0x40
)

func (r *RegisterDormantwakeinteType) GetGpioqspissedgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinteFieldGpioqspissedgelowMask) != 0
}

func (r *RegisterDormantwakeinteType) SetGpioqspissedgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinteFieldGpioqspissedgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinteFieldGpioqspissedgelowMask)
	}
}

const (
	RegisterDormantwakeinteFieldGpioqspissedgehighShift = 7
	RegisterDormantwakeinteFieldGpioqspissedgehighMask  = 0x80
)

func (r *RegisterDormantwakeinteType) GetGpioqspissedgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinteFieldGpioqspissedgehighMask) != 0
}

func (r *RegisterDormantwakeinteType) SetGpioqspissedgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinteFieldGpioqspissedgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinteFieldGpioqspissedgehighMask)
	}
}

const (
	RegisterDormantwakeinteFieldGpioqspisd0levellowShift = 8
	RegisterDormantwakeinteFieldGpioqspisd0levellowMask  = 0x100
)

func (r *RegisterDormantwakeinteType) GetGpioqspisd0levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinteFieldGpioqspisd0levellowMask) != 0
}

func (r *RegisterDormantwakeinteType) SetGpioqspisd0levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinteFieldGpioqspisd0levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinteFieldGpioqspisd0levellowMask)
	}
}

const (
	RegisterDormantwakeinteFieldGpioqspisd0levelhighShift = 9
	RegisterDormantwakeinteFieldGpioqspisd0levelhighMask  = 0x200
)

func (r *RegisterDormantwakeinteType) GetGpioqspisd0levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinteFieldGpioqspisd0levelhighMask) != 0
}

func (r *RegisterDormantwakeinteType) SetGpioqspisd0levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinteFieldGpioqspisd0levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinteFieldGpioqspisd0levelhighMask)
	}
}

const (
	RegisterDormantwakeinteFieldGpioqspisd0edgelowShift = 10
	RegisterDormantwakeinteFieldGpioqspisd0edgelowMask  = 0x400
)

func (r *RegisterDormantwakeinteType) GetGpioqspisd0edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinteFieldGpioqspisd0edgelowMask) != 0
}

func (r *RegisterDormantwakeinteType) SetGpioqspisd0edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinteFieldGpioqspisd0edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinteFieldGpioqspisd0edgelowMask)
	}
}

const (
	RegisterDormantwakeinteFieldGpioqspisd0edgehighShift = 11
	RegisterDormantwakeinteFieldGpioqspisd0edgehighMask  = 0x800
)

func (r *RegisterDormantwakeinteType) GetGpioqspisd0edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinteFieldGpioqspisd0edgehighMask) != 0
}

func (r *RegisterDormantwakeinteType) SetGpioqspisd0edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinteFieldGpioqspisd0edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinteFieldGpioqspisd0edgehighMask)
	}
}

const (
	RegisterDormantwakeinteFieldGpioqspisd1levellowShift = 12
	RegisterDormantwakeinteFieldGpioqspisd1levellowMask  = 0x1000
)

func (r *RegisterDormantwakeinteType) GetGpioqspisd1levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinteFieldGpioqspisd1levellowMask) != 0
}

func (r *RegisterDormantwakeinteType) SetGpioqspisd1levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinteFieldGpioqspisd1levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinteFieldGpioqspisd1levellowMask)
	}
}

const (
	RegisterDormantwakeinteFieldGpioqspisd1levelhighShift = 13
	RegisterDormantwakeinteFieldGpioqspisd1levelhighMask  = 0x2000
)

func (r *RegisterDormantwakeinteType) GetGpioqspisd1levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinteFieldGpioqspisd1levelhighMask) != 0
}

func (r *RegisterDormantwakeinteType) SetGpioqspisd1levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinteFieldGpioqspisd1levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinteFieldGpioqspisd1levelhighMask)
	}
}

const (
	RegisterDormantwakeinteFieldGpioqspisd1edgelowShift = 14
	RegisterDormantwakeinteFieldGpioqspisd1edgelowMask  = 0x4000
)

func (r *RegisterDormantwakeinteType) GetGpioqspisd1edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinteFieldGpioqspisd1edgelowMask) != 0
}

func (r *RegisterDormantwakeinteType) SetGpioqspisd1edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinteFieldGpioqspisd1edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinteFieldGpioqspisd1edgelowMask)
	}
}

const (
	RegisterDormantwakeinteFieldGpioqspisd1edgehighShift = 15
	RegisterDormantwakeinteFieldGpioqspisd1edgehighMask  = 0x8000
)

func (r *RegisterDormantwakeinteType) GetGpioqspisd1edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinteFieldGpioqspisd1edgehighMask) != 0
}

func (r *RegisterDormantwakeinteType) SetGpioqspisd1edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinteFieldGpioqspisd1edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinteFieldGpioqspisd1edgehighMask)
	}
}

const (
	RegisterDormantwakeinteFieldGpioqspisd2levellowShift = 16
	RegisterDormantwakeinteFieldGpioqspisd2levellowMask  = 0x10000
)

func (r *RegisterDormantwakeinteType) GetGpioqspisd2levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinteFieldGpioqspisd2levellowMask) != 0
}

func (r *RegisterDormantwakeinteType) SetGpioqspisd2levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinteFieldGpioqspisd2levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinteFieldGpioqspisd2levellowMask)
	}
}

const (
	RegisterDormantwakeinteFieldGpioqspisd2levelhighShift = 17
	RegisterDormantwakeinteFieldGpioqspisd2levelhighMask  = 0x20000
)

func (r *RegisterDormantwakeinteType) GetGpioqspisd2levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinteFieldGpioqspisd2levelhighMask) != 0
}

func (r *RegisterDormantwakeinteType) SetGpioqspisd2levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinteFieldGpioqspisd2levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinteFieldGpioqspisd2levelhighMask)
	}
}

const (
	RegisterDormantwakeinteFieldGpioqspisd2edgelowShift = 18
	RegisterDormantwakeinteFieldGpioqspisd2edgelowMask  = 0x40000
)

func (r *RegisterDormantwakeinteType) GetGpioqspisd2edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinteFieldGpioqspisd2edgelowMask) != 0
}

func (r *RegisterDormantwakeinteType) SetGpioqspisd2edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinteFieldGpioqspisd2edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinteFieldGpioqspisd2edgelowMask)
	}
}

const (
	RegisterDormantwakeinteFieldGpioqspisd2edgehighShift = 19
	RegisterDormantwakeinteFieldGpioqspisd2edgehighMask  = 0x80000
)

func (r *RegisterDormantwakeinteType) GetGpioqspisd2edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinteFieldGpioqspisd2edgehighMask) != 0
}

func (r *RegisterDormantwakeinteType) SetGpioqspisd2edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinteFieldGpioqspisd2edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinteFieldGpioqspisd2edgehighMask)
	}
}

const (
	RegisterDormantwakeinteFieldGpioqspisd3levellowShift = 20
	RegisterDormantwakeinteFieldGpioqspisd3levellowMask  = 0x100000
)

func (r *RegisterDormantwakeinteType) GetGpioqspisd3levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinteFieldGpioqspisd3levellowMask) != 0
}

func (r *RegisterDormantwakeinteType) SetGpioqspisd3levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinteFieldGpioqspisd3levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinteFieldGpioqspisd3levellowMask)
	}
}

const (
	RegisterDormantwakeinteFieldGpioqspisd3levelhighShift = 21
	RegisterDormantwakeinteFieldGpioqspisd3levelhighMask  = 0x200000
)

func (r *RegisterDormantwakeinteType) GetGpioqspisd3levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinteFieldGpioqspisd3levelhighMask) != 0
}

func (r *RegisterDormantwakeinteType) SetGpioqspisd3levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinteFieldGpioqspisd3levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinteFieldGpioqspisd3levelhighMask)
	}
}

const (
	RegisterDormantwakeinteFieldGpioqspisd3edgelowShift = 22
	RegisterDormantwakeinteFieldGpioqspisd3edgelowMask  = 0x400000
)

func (r *RegisterDormantwakeinteType) GetGpioqspisd3edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinteFieldGpioqspisd3edgelowMask) != 0
}

func (r *RegisterDormantwakeinteType) SetGpioqspisd3edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinteFieldGpioqspisd3edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinteFieldGpioqspisd3edgelowMask)
	}
}

const (
	RegisterDormantwakeinteFieldGpioqspisd3edgehighShift = 23
	RegisterDormantwakeinteFieldGpioqspisd3edgehighMask  = 0x800000
)

func (r *RegisterDormantwakeinteType) GetGpioqspisd3edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinteFieldGpioqspisd3edgehighMask) != 0
}

func (r *RegisterDormantwakeinteType) SetGpioqspisd3edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinteFieldGpioqspisd3edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinteFieldGpioqspisd3edgehighMask)
	}
}

// RegisterDormantwakeintfType Interrupt Force for dormant_wake
type RegisterDormantwakeintfType uint32

func (r *RegisterDormantwakeintfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDormantwakeintfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDormantwakeintfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDormantwakeintfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDormantwakeintfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDormantwakeintfFieldGpioqspisclklevellowShift = 0
	RegisterDormantwakeintfFieldGpioqspisclklevellowMask  = 0x1
)

func (r *RegisterDormantwakeintfType) GetGpioqspisclklevellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintfFieldGpioqspisclklevellowMask) != 0
}

func (r *RegisterDormantwakeintfType) SetGpioqspisclklevellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintfFieldGpioqspisclklevellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintfFieldGpioqspisclklevellowMask)
	}
}

const (
	RegisterDormantwakeintfFieldGpioqspisclklevelhighShift = 1
	RegisterDormantwakeintfFieldGpioqspisclklevelhighMask  = 0x2
)

func (r *RegisterDormantwakeintfType) GetGpioqspisclklevelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintfFieldGpioqspisclklevelhighMask) != 0
}

func (r *RegisterDormantwakeintfType) SetGpioqspisclklevelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintfFieldGpioqspisclklevelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintfFieldGpioqspisclklevelhighMask)
	}
}

const (
	RegisterDormantwakeintfFieldGpioqspisclkedgelowShift = 2
	RegisterDormantwakeintfFieldGpioqspisclkedgelowMask  = 0x4
)

func (r *RegisterDormantwakeintfType) GetGpioqspisclkedgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintfFieldGpioqspisclkedgelowMask) != 0
}

func (r *RegisterDormantwakeintfType) SetGpioqspisclkedgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintfFieldGpioqspisclkedgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintfFieldGpioqspisclkedgelowMask)
	}
}

const (
	RegisterDormantwakeintfFieldGpioqspisclkedgehighShift = 3
	RegisterDormantwakeintfFieldGpioqspisclkedgehighMask  = 0x8
)

func (r *RegisterDormantwakeintfType) GetGpioqspisclkedgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintfFieldGpioqspisclkedgehighMask) != 0
}

func (r *RegisterDormantwakeintfType) SetGpioqspisclkedgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintfFieldGpioqspisclkedgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintfFieldGpioqspisclkedgehighMask)
	}
}

const (
	RegisterDormantwakeintfFieldGpioqspisslevellowShift = 4
	RegisterDormantwakeintfFieldGpioqspisslevellowMask  = 0x10
)

func (r *RegisterDormantwakeintfType) GetGpioqspisslevellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintfFieldGpioqspisslevellowMask) != 0
}

func (r *RegisterDormantwakeintfType) SetGpioqspisslevellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintfFieldGpioqspisslevellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintfFieldGpioqspisslevellowMask)
	}
}

const (
	RegisterDormantwakeintfFieldGpioqspisslevelhighShift = 5
	RegisterDormantwakeintfFieldGpioqspisslevelhighMask  = 0x20
)

func (r *RegisterDormantwakeintfType) GetGpioqspisslevelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintfFieldGpioqspisslevelhighMask) != 0
}

func (r *RegisterDormantwakeintfType) SetGpioqspisslevelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintfFieldGpioqspisslevelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintfFieldGpioqspisslevelhighMask)
	}
}

const (
	RegisterDormantwakeintfFieldGpioqspissedgelowShift = 6
	RegisterDormantwakeintfFieldGpioqspissedgelowMask  = 0x40
)

func (r *RegisterDormantwakeintfType) GetGpioqspissedgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintfFieldGpioqspissedgelowMask) != 0
}

func (r *RegisterDormantwakeintfType) SetGpioqspissedgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintfFieldGpioqspissedgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintfFieldGpioqspissedgelowMask)
	}
}

const (
	RegisterDormantwakeintfFieldGpioqspissedgehighShift = 7
	RegisterDormantwakeintfFieldGpioqspissedgehighMask  = 0x80
)

func (r *RegisterDormantwakeintfType) GetGpioqspissedgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintfFieldGpioqspissedgehighMask) != 0
}

func (r *RegisterDormantwakeintfType) SetGpioqspissedgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintfFieldGpioqspissedgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintfFieldGpioqspissedgehighMask)
	}
}

const (
	RegisterDormantwakeintfFieldGpioqspisd0levellowShift = 8
	RegisterDormantwakeintfFieldGpioqspisd0levellowMask  = 0x100
)

func (r *RegisterDormantwakeintfType) GetGpioqspisd0levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintfFieldGpioqspisd0levellowMask) != 0
}

func (r *RegisterDormantwakeintfType) SetGpioqspisd0levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintfFieldGpioqspisd0levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintfFieldGpioqspisd0levellowMask)
	}
}

const (
	RegisterDormantwakeintfFieldGpioqspisd0levelhighShift = 9
	RegisterDormantwakeintfFieldGpioqspisd0levelhighMask  = 0x200
)

func (r *RegisterDormantwakeintfType) GetGpioqspisd0levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintfFieldGpioqspisd0levelhighMask) != 0
}

func (r *RegisterDormantwakeintfType) SetGpioqspisd0levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintfFieldGpioqspisd0levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintfFieldGpioqspisd0levelhighMask)
	}
}

const (
	RegisterDormantwakeintfFieldGpioqspisd0edgelowShift = 10
	RegisterDormantwakeintfFieldGpioqspisd0edgelowMask  = 0x400
)

func (r *RegisterDormantwakeintfType) GetGpioqspisd0edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintfFieldGpioqspisd0edgelowMask) != 0
}

func (r *RegisterDormantwakeintfType) SetGpioqspisd0edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintfFieldGpioqspisd0edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintfFieldGpioqspisd0edgelowMask)
	}
}

const (
	RegisterDormantwakeintfFieldGpioqspisd0edgehighShift = 11
	RegisterDormantwakeintfFieldGpioqspisd0edgehighMask  = 0x800
)

func (r *RegisterDormantwakeintfType) GetGpioqspisd0edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintfFieldGpioqspisd0edgehighMask) != 0
}

func (r *RegisterDormantwakeintfType) SetGpioqspisd0edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintfFieldGpioqspisd0edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintfFieldGpioqspisd0edgehighMask)
	}
}

const (
	RegisterDormantwakeintfFieldGpioqspisd1levellowShift = 12
	RegisterDormantwakeintfFieldGpioqspisd1levellowMask  = 0x1000
)

func (r *RegisterDormantwakeintfType) GetGpioqspisd1levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintfFieldGpioqspisd1levellowMask) != 0
}

func (r *RegisterDormantwakeintfType) SetGpioqspisd1levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintfFieldGpioqspisd1levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintfFieldGpioqspisd1levellowMask)
	}
}

const (
	RegisterDormantwakeintfFieldGpioqspisd1levelhighShift = 13
	RegisterDormantwakeintfFieldGpioqspisd1levelhighMask  = 0x2000
)

func (r *RegisterDormantwakeintfType) GetGpioqspisd1levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintfFieldGpioqspisd1levelhighMask) != 0
}

func (r *RegisterDormantwakeintfType) SetGpioqspisd1levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintfFieldGpioqspisd1levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintfFieldGpioqspisd1levelhighMask)
	}
}

const (
	RegisterDormantwakeintfFieldGpioqspisd1edgelowShift = 14
	RegisterDormantwakeintfFieldGpioqspisd1edgelowMask  = 0x4000
)

func (r *RegisterDormantwakeintfType) GetGpioqspisd1edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintfFieldGpioqspisd1edgelowMask) != 0
}

func (r *RegisterDormantwakeintfType) SetGpioqspisd1edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintfFieldGpioqspisd1edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintfFieldGpioqspisd1edgelowMask)
	}
}

const (
	RegisterDormantwakeintfFieldGpioqspisd1edgehighShift = 15
	RegisterDormantwakeintfFieldGpioqspisd1edgehighMask  = 0x8000
)

func (r *RegisterDormantwakeintfType) GetGpioqspisd1edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintfFieldGpioqspisd1edgehighMask) != 0
}

func (r *RegisterDormantwakeintfType) SetGpioqspisd1edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintfFieldGpioqspisd1edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintfFieldGpioqspisd1edgehighMask)
	}
}

const (
	RegisterDormantwakeintfFieldGpioqspisd2levellowShift = 16
	RegisterDormantwakeintfFieldGpioqspisd2levellowMask  = 0x10000
)

func (r *RegisterDormantwakeintfType) GetGpioqspisd2levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintfFieldGpioqspisd2levellowMask) != 0
}

func (r *RegisterDormantwakeintfType) SetGpioqspisd2levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintfFieldGpioqspisd2levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintfFieldGpioqspisd2levellowMask)
	}
}

const (
	RegisterDormantwakeintfFieldGpioqspisd2levelhighShift = 17
	RegisterDormantwakeintfFieldGpioqspisd2levelhighMask  = 0x20000
)

func (r *RegisterDormantwakeintfType) GetGpioqspisd2levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintfFieldGpioqspisd2levelhighMask) != 0
}

func (r *RegisterDormantwakeintfType) SetGpioqspisd2levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintfFieldGpioqspisd2levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintfFieldGpioqspisd2levelhighMask)
	}
}

const (
	RegisterDormantwakeintfFieldGpioqspisd2edgelowShift = 18
	RegisterDormantwakeintfFieldGpioqspisd2edgelowMask  = 0x40000
)

func (r *RegisterDormantwakeintfType) GetGpioqspisd2edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintfFieldGpioqspisd2edgelowMask) != 0
}

func (r *RegisterDormantwakeintfType) SetGpioqspisd2edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintfFieldGpioqspisd2edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintfFieldGpioqspisd2edgelowMask)
	}
}

const (
	RegisterDormantwakeintfFieldGpioqspisd2edgehighShift = 19
	RegisterDormantwakeintfFieldGpioqspisd2edgehighMask  = 0x80000
)

func (r *RegisterDormantwakeintfType) GetGpioqspisd2edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintfFieldGpioqspisd2edgehighMask) != 0
}

func (r *RegisterDormantwakeintfType) SetGpioqspisd2edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintfFieldGpioqspisd2edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintfFieldGpioqspisd2edgehighMask)
	}
}

const (
	RegisterDormantwakeintfFieldGpioqspisd3levellowShift = 20
	RegisterDormantwakeintfFieldGpioqspisd3levellowMask  = 0x100000
)

func (r *RegisterDormantwakeintfType) GetGpioqspisd3levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintfFieldGpioqspisd3levellowMask) != 0
}

func (r *RegisterDormantwakeintfType) SetGpioqspisd3levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintfFieldGpioqspisd3levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintfFieldGpioqspisd3levellowMask)
	}
}

const (
	RegisterDormantwakeintfFieldGpioqspisd3levelhighShift = 21
	RegisterDormantwakeintfFieldGpioqspisd3levelhighMask  = 0x200000
)

func (r *RegisterDormantwakeintfType) GetGpioqspisd3levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintfFieldGpioqspisd3levelhighMask) != 0
}

func (r *RegisterDormantwakeintfType) SetGpioqspisd3levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintfFieldGpioqspisd3levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintfFieldGpioqspisd3levelhighMask)
	}
}

const (
	RegisterDormantwakeintfFieldGpioqspisd3edgelowShift = 22
	RegisterDormantwakeintfFieldGpioqspisd3edgelowMask  = 0x400000
)

func (r *RegisterDormantwakeintfType) GetGpioqspisd3edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintfFieldGpioqspisd3edgelowMask) != 0
}

func (r *RegisterDormantwakeintfType) SetGpioqspisd3edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintfFieldGpioqspisd3edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintfFieldGpioqspisd3edgelowMask)
	}
}

const (
	RegisterDormantwakeintfFieldGpioqspisd3edgehighShift = 23
	RegisterDormantwakeintfFieldGpioqspisd3edgehighMask  = 0x800000
)

func (r *RegisterDormantwakeintfType) GetGpioqspisd3edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintfFieldGpioqspisd3edgehighMask) != 0
}

func (r *RegisterDormantwakeintfType) SetGpioqspisd3edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintfFieldGpioqspisd3edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintfFieldGpioqspisd3edgehighMask)
	}
}

// RegisterDormantwakeintsType Interrupt status after masking & forcing for dormant_wake
type RegisterDormantwakeintsType uint32

func (r *RegisterDormantwakeintsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDormantwakeintsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDormantwakeintsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDormantwakeintsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDormantwakeintsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDormantwakeintsFieldGpioqspisclklevellowShift = 0
	RegisterDormantwakeintsFieldGpioqspisclklevellowMask  = 0x1
)

func (r *RegisterDormantwakeintsType) GetGpioqspisclklevellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintsFieldGpioqspisclklevellowMask) != 0
}

const (
	RegisterDormantwakeintsFieldGpioqspisclklevelhighShift = 1
	RegisterDormantwakeintsFieldGpioqspisclklevelhighMask  = 0x2
)

func (r *RegisterDormantwakeintsType) GetGpioqspisclklevelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintsFieldGpioqspisclklevelhighMask) != 0
}

const (
	RegisterDormantwakeintsFieldGpioqspisclkedgelowShift = 2
	RegisterDormantwakeintsFieldGpioqspisclkedgelowMask  = 0x4
)

func (r *RegisterDormantwakeintsType) GetGpioqspisclkedgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintsFieldGpioqspisclkedgelowMask) != 0
}

const (
	RegisterDormantwakeintsFieldGpioqspisclkedgehighShift = 3
	RegisterDormantwakeintsFieldGpioqspisclkedgehighMask  = 0x8
)

func (r *RegisterDormantwakeintsType) GetGpioqspisclkedgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintsFieldGpioqspisclkedgehighMask) != 0
}

const (
	RegisterDormantwakeintsFieldGpioqspisslevellowShift = 4
	RegisterDormantwakeintsFieldGpioqspisslevellowMask  = 0x10
)

func (r *RegisterDormantwakeintsType) GetGpioqspisslevellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintsFieldGpioqspisslevellowMask) != 0
}

const (
	RegisterDormantwakeintsFieldGpioqspisslevelhighShift = 5
	RegisterDormantwakeintsFieldGpioqspisslevelhighMask  = 0x20
)

func (r *RegisterDormantwakeintsType) GetGpioqspisslevelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintsFieldGpioqspisslevelhighMask) != 0
}

const (
	RegisterDormantwakeintsFieldGpioqspissedgelowShift = 6
	RegisterDormantwakeintsFieldGpioqspissedgelowMask  = 0x40
)

func (r *RegisterDormantwakeintsType) GetGpioqspissedgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintsFieldGpioqspissedgelowMask) != 0
}

const (
	RegisterDormantwakeintsFieldGpioqspissedgehighShift = 7
	RegisterDormantwakeintsFieldGpioqspissedgehighMask  = 0x80
)

func (r *RegisterDormantwakeintsType) GetGpioqspissedgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintsFieldGpioqspissedgehighMask) != 0
}

const (
	RegisterDormantwakeintsFieldGpioqspisd0levellowShift = 8
	RegisterDormantwakeintsFieldGpioqspisd0levellowMask  = 0x100
)

func (r *RegisterDormantwakeintsType) GetGpioqspisd0levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintsFieldGpioqspisd0levellowMask) != 0
}

const (
	RegisterDormantwakeintsFieldGpioqspisd0levelhighShift = 9
	RegisterDormantwakeintsFieldGpioqspisd0levelhighMask  = 0x200
)

func (r *RegisterDormantwakeintsType) GetGpioqspisd0levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintsFieldGpioqspisd0levelhighMask) != 0
}

const (
	RegisterDormantwakeintsFieldGpioqspisd0edgelowShift = 10
	RegisterDormantwakeintsFieldGpioqspisd0edgelowMask  = 0x400
)

func (r *RegisterDormantwakeintsType) GetGpioqspisd0edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintsFieldGpioqspisd0edgelowMask) != 0
}

const (
	RegisterDormantwakeintsFieldGpioqspisd0edgehighShift = 11
	RegisterDormantwakeintsFieldGpioqspisd0edgehighMask  = 0x800
)

func (r *RegisterDormantwakeintsType) GetGpioqspisd0edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintsFieldGpioqspisd0edgehighMask) != 0
}

const (
	RegisterDormantwakeintsFieldGpioqspisd1levellowShift = 12
	RegisterDormantwakeintsFieldGpioqspisd1levellowMask  = 0x1000
)

func (r *RegisterDormantwakeintsType) GetGpioqspisd1levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintsFieldGpioqspisd1levellowMask) != 0
}

const (
	RegisterDormantwakeintsFieldGpioqspisd1levelhighShift = 13
	RegisterDormantwakeintsFieldGpioqspisd1levelhighMask  = 0x2000
)

func (r *RegisterDormantwakeintsType) GetGpioqspisd1levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintsFieldGpioqspisd1levelhighMask) != 0
}

const (
	RegisterDormantwakeintsFieldGpioqspisd1edgelowShift = 14
	RegisterDormantwakeintsFieldGpioqspisd1edgelowMask  = 0x4000
)

func (r *RegisterDormantwakeintsType) GetGpioqspisd1edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintsFieldGpioqspisd1edgelowMask) != 0
}

const (
	RegisterDormantwakeintsFieldGpioqspisd1edgehighShift = 15
	RegisterDormantwakeintsFieldGpioqspisd1edgehighMask  = 0x8000
)

func (r *RegisterDormantwakeintsType) GetGpioqspisd1edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintsFieldGpioqspisd1edgehighMask) != 0
}

const (
	RegisterDormantwakeintsFieldGpioqspisd2levellowShift = 16
	RegisterDormantwakeintsFieldGpioqspisd2levellowMask  = 0x10000
)

func (r *RegisterDormantwakeintsType) GetGpioqspisd2levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintsFieldGpioqspisd2levellowMask) != 0
}

const (
	RegisterDormantwakeintsFieldGpioqspisd2levelhighShift = 17
	RegisterDormantwakeintsFieldGpioqspisd2levelhighMask  = 0x20000
)

func (r *RegisterDormantwakeintsType) GetGpioqspisd2levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintsFieldGpioqspisd2levelhighMask) != 0
}

const (
	RegisterDormantwakeintsFieldGpioqspisd2edgelowShift = 18
	RegisterDormantwakeintsFieldGpioqspisd2edgelowMask  = 0x40000
)

func (r *RegisterDormantwakeintsType) GetGpioqspisd2edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintsFieldGpioqspisd2edgelowMask) != 0
}

const (
	RegisterDormantwakeintsFieldGpioqspisd2edgehighShift = 19
	RegisterDormantwakeintsFieldGpioqspisd2edgehighMask  = 0x80000
)

func (r *RegisterDormantwakeintsType) GetGpioqspisd2edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintsFieldGpioqspisd2edgehighMask) != 0
}

const (
	RegisterDormantwakeintsFieldGpioqspisd3levellowShift = 20
	RegisterDormantwakeintsFieldGpioqspisd3levellowMask  = 0x100000
)

func (r *RegisterDormantwakeintsType) GetGpioqspisd3levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintsFieldGpioqspisd3levellowMask) != 0
}

const (
	RegisterDormantwakeintsFieldGpioqspisd3levelhighShift = 21
	RegisterDormantwakeintsFieldGpioqspisd3levelhighMask  = 0x200000
)

func (r *RegisterDormantwakeintsType) GetGpioqspisd3levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintsFieldGpioqspisd3levelhighMask) != 0
}

const (
	RegisterDormantwakeintsFieldGpioqspisd3edgelowShift = 22
	RegisterDormantwakeintsFieldGpioqspisd3edgelowMask  = 0x400000
)

func (r *RegisterDormantwakeintsType) GetGpioqspisd3edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintsFieldGpioqspisd3edgelowMask) != 0
}

const (
	RegisterDormantwakeintsFieldGpioqspisd3edgehighShift = 23
	RegisterDormantwakeintsFieldGpioqspisd3edgehighMask  = 0x800000
)

func (r *RegisterDormantwakeintsType) GetGpioqspisd3edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintsFieldGpioqspisd3edgehighMask) != 0
}
