//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && rp2040

package io_bank0

import (
	"unsafe"
	"volatile"
)

var (
	IoBank0 = (*_ioBank0)(unsafe.Pointer(uintptr(0x40014000)))
)

type _ioBank0 struct {
	Gpio0status      RegisterGpio0statusType
	Gpio0ctrl        RegisterGpio0ctrlType
	Gpio1status      RegisterGpio1statusType
	Gpio1ctrl        RegisterGpio1ctrlType
	Gpio2status      RegisterGpio2statusType
	Gpio2ctrl        RegisterGpio2ctrlType
	Gpio3status      RegisterGpio3statusType
	Gpio3ctrl        RegisterGpio3ctrlType
	Gpio4status      RegisterGpio4statusType
	Gpio4ctrl        RegisterGpio4ctrlType
	Gpio5status      RegisterGpio5statusType
	Gpio5ctrl        RegisterGpio5ctrlType
	Gpio6status      RegisterGpio6statusType
	Gpio6ctrl        RegisterGpio6ctrlType
	Gpio7status      RegisterGpio7statusType
	Gpio7ctrl        RegisterGpio7ctrlType
	Gpio8status      RegisterGpio8statusType
	Gpio8ctrl        RegisterGpio8ctrlType
	Gpio9status      RegisterGpio9statusType
	Gpio9ctrl        RegisterGpio9ctrlType
	Gpio10status     RegisterGpio10statusType
	Gpio10ctrl       RegisterGpio10ctrlType
	Gpio11status     RegisterGpio11statusType
	Gpio11ctrl       RegisterGpio11ctrlType
	Gpio12status     RegisterGpio12statusType
	Gpio12ctrl       RegisterGpio12ctrlType
	Gpio13status     RegisterGpio13statusType
	Gpio13ctrl       RegisterGpio13ctrlType
	Gpio14status     RegisterGpio14statusType
	Gpio14ctrl       RegisterGpio14ctrlType
	Gpio15status     RegisterGpio15statusType
	Gpio15ctrl       RegisterGpio15ctrlType
	Gpio16status     RegisterGpio16statusType
	Gpio16ctrl       RegisterGpio16ctrlType
	Gpio17status     RegisterGpio17statusType
	Gpio17ctrl       RegisterGpio17ctrlType
	Gpio18status     RegisterGpio18statusType
	Gpio18ctrl       RegisterGpio18ctrlType
	Gpio19status     RegisterGpio19statusType
	Gpio19ctrl       RegisterGpio19ctrlType
	Gpio20status     RegisterGpio20statusType
	Gpio20ctrl       RegisterGpio20ctrlType
	Gpio21status     RegisterGpio21statusType
	Gpio21ctrl       RegisterGpio21ctrlType
	Gpio22status     RegisterGpio22statusType
	Gpio22ctrl       RegisterGpio22ctrlType
	Gpio23status     RegisterGpio23statusType
	Gpio23ctrl       RegisterGpio23ctrlType
	Gpio24status     RegisterGpio24statusType
	Gpio24ctrl       RegisterGpio24ctrlType
	Gpio25status     RegisterGpio25statusType
	Gpio25ctrl       RegisterGpio25ctrlType
	Gpio26status     RegisterGpio26statusType
	Gpio26ctrl       RegisterGpio26ctrlType
	Gpio27status     RegisterGpio27statusType
	Gpio27ctrl       RegisterGpio27ctrlType
	Gpio28status     RegisterGpio28statusType
	Gpio28ctrl       RegisterGpio28ctrlType
	Gpio29status     RegisterGpio29statusType
	Gpio29ctrl       RegisterGpio29ctrlType
	Intr0            RegisterIntr0Type
	Intr1            RegisterIntr1Type
	Intr2            RegisterIntr2Type
	Intr3            RegisterIntr3Type
	Proc0inte0       RegisterProc0inte0Type
	Proc0inte1       RegisterProc0inte1Type
	Proc0inte2       RegisterProc0inte2Type
	Proc0inte3       RegisterProc0inte3Type
	Proc0intf0       RegisterProc0intf0Type
	Proc0intf1       RegisterProc0intf1Type
	Proc0intf2       RegisterProc0intf2Type
	Proc0intf3       RegisterProc0intf3Type
	Proc0ints0       RegisterProc0ints0Type
	Proc0ints1       RegisterProc0ints1Type
	Proc0ints2       RegisterProc0ints2Type
	Proc0ints3       RegisterProc0ints3Type
	Proc1inte0       RegisterProc1inte0Type
	Proc1inte1       RegisterProc1inte1Type
	Proc1inte2       RegisterProc1inte2Type
	Proc1inte3       RegisterProc1inte3Type
	Proc1intf0       RegisterProc1intf0Type
	Proc1intf1       RegisterProc1intf1Type
	Proc1intf2       RegisterProc1intf2Type
	Proc1intf3       RegisterProc1intf3Type
	Proc1ints0       RegisterProc1ints0Type
	Proc1ints1       RegisterProc1ints1Type
	Proc1ints2       RegisterProc1ints2Type
	Proc1ints3       RegisterProc1ints3Type
	Dormantwakeinte0 RegisterDormantwakeinte0Type
	Dormantwakeinte1 RegisterDormantwakeinte1Type
	Dormantwakeinte2 RegisterDormantwakeinte2Type
	Dormantwakeinte3 RegisterDormantwakeinte3Type
	Dormantwakeintf0 RegisterDormantwakeintf0Type
	Dormantwakeintf1 RegisterDormantwakeintf1Type
	Dormantwakeintf2 RegisterDormantwakeintf2Type
	Dormantwakeintf3 RegisterDormantwakeintf3Type
	Dormantwakeints0 RegisterDormantwakeints0Type
	Dormantwakeints1 RegisterDormantwakeints1Type
	Dormantwakeints2 RegisterDormantwakeints2Type
	Dormantwakeints3 RegisterDormantwakeints3Type
}

// RegisterGpio0statusType GPIO status
type RegisterGpio0statusType uint32

func (r *RegisterGpio0statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio0statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio0statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio0statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio0statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio0statusFieldOutfromperiShift = 8
	RegisterGpio0statusFieldOutfromperiMask  = 0x100
)

// GetOutfromperi output signal from selected peripheral, before register override is applied
func (r *RegisterGpio0statusType) GetOutfromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio0statusFieldOutfromperiMask) != 0
}

const (
	RegisterGpio0statusFieldOuttopadShift = 9
	RegisterGpio0statusFieldOuttopadMask  = 0x200
)

// GetOuttopad output signal to pad after register override is applied
func (r *RegisterGpio0statusType) GetOuttopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio0statusFieldOuttopadMask) != 0
}

const (
	RegisterGpio0statusFieldOefromperiShift = 12
	RegisterGpio0statusFieldOefromperiMask  = 0x1000
)

// GetOefromperi output enable from selected peripheral, before register override is applied
func (r *RegisterGpio0statusType) GetOefromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio0statusFieldOefromperiMask) != 0
}

const (
	RegisterGpio0statusFieldOetopadShift = 13
	RegisterGpio0statusFieldOetopadMask  = 0x2000
)

// GetOetopad output enable to pad after register override is applied
func (r *RegisterGpio0statusType) GetOetopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio0statusFieldOetopadMask) != 0
}

const (
	RegisterGpio0statusFieldInfrompadShift = 17
	RegisterGpio0statusFieldInfrompadMask  = 0x20000
)

// GetInfrompad input signal from pad, before override is applied
func (r *RegisterGpio0statusType) GetInfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio0statusFieldInfrompadMask) != 0
}

const (
	RegisterGpio0statusFieldIntoperiShift = 19
	RegisterGpio0statusFieldIntoperiMask  = 0x80000
)

// GetIntoperi input signal to peripheral, after override is applied
func (r *RegisterGpio0statusType) GetIntoperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio0statusFieldIntoperiMask) != 0
}

const (
	RegisterGpio0statusFieldIrqfrompadShift = 24
	RegisterGpio0statusFieldIrqfrompadMask  = 0x1000000
)

// GetIrqfrompad interrupt from pad before override is applied
func (r *RegisterGpio0statusType) GetIrqfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio0statusFieldIrqfrompadMask) != 0
}

const (
	RegisterGpio0statusFieldIrqtoprocShift = 26
	RegisterGpio0statusFieldIrqtoprocMask  = 0x4000000
)

// GetIrqtoproc interrupt to processors, after override is applied
func (r *RegisterGpio0statusType) GetIrqtoproc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio0statusFieldIrqtoprocMask) != 0
}

// RegisterGpio0ctrlType GPIO control including function select and overrides.
type RegisterGpio0ctrlType uint32

func (r *RegisterGpio0ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio0ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio0ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio0ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio0ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpio0ctrlFieldFuncselEnumType uint8

const (
	RegisterGpio0ctrlFieldFuncselEnumJtag_tck                   RegisterGpio0ctrlFieldFuncselEnumType = 0x0
	RegisterGpio0ctrlFieldFuncselEnumSpi0_rx                    RegisterGpio0ctrlFieldFuncselEnumType = 0x1
	RegisterGpio0ctrlFieldFuncselEnumUart0_tx                   RegisterGpio0ctrlFieldFuncselEnumType = 0x2
	RegisterGpio0ctrlFieldFuncselEnumI2c0_sda                   RegisterGpio0ctrlFieldFuncselEnumType = 0x3
	RegisterGpio0ctrlFieldFuncselEnumPwm_a_0                    RegisterGpio0ctrlFieldFuncselEnumType = 0x4
	RegisterGpio0ctrlFieldFuncselEnumSio_0                      RegisterGpio0ctrlFieldFuncselEnumType = 0x5
	RegisterGpio0ctrlFieldFuncselEnumPio0_0                     RegisterGpio0ctrlFieldFuncselEnumType = 0x6
	RegisterGpio0ctrlFieldFuncselEnumPio1_0                     RegisterGpio0ctrlFieldFuncselEnumType = 0x7
	RegisterGpio0ctrlFieldFuncselEnumUsb_muxing_overcurr_detect RegisterGpio0ctrlFieldFuncselEnumType = 0x9
	RegisterGpio0ctrlFieldFuncselEnumNull                       RegisterGpio0ctrlFieldFuncselEnumType = 0x1f

	RegisterGpio0ctrlFieldFuncselShift = 0
	RegisterGpio0ctrlFieldFuncselMask  = 0x1f
)

// GetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio0ctrlType) GetFuncsel() RegisterGpio0ctrlFieldFuncselEnumType {
	return RegisterGpio0ctrlFieldFuncselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio0ctrlFieldFuncselMask) >> RegisterGpio0ctrlFieldFuncselShift)
}

// SetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio0ctrlType) SetFuncsel(value RegisterGpio0ctrlFieldFuncselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio0ctrlFieldFuncselMask)|(uint32(value)<<RegisterGpio0ctrlFieldFuncselShift))
}

type RegisterGpio0ctrlFieldOutoverEnumType uint8

const (
	// RegisterGpio0ctrlFieldOutoverEnumNormal drive output from peripheral signal selected by funcsel
	RegisterGpio0ctrlFieldOutoverEnumNormal RegisterGpio0ctrlFieldOutoverEnumType = 0x0

	// RegisterGpio0ctrlFieldOutoverEnumInvert drive output from inverse of peripheral signal selected by funcsel
	RegisterGpio0ctrlFieldOutoverEnumInvert RegisterGpio0ctrlFieldOutoverEnumType = 0x1

	// RegisterGpio0ctrlFieldOutoverEnumLow drive output low
	RegisterGpio0ctrlFieldOutoverEnumLow RegisterGpio0ctrlFieldOutoverEnumType = 0x2

	// RegisterGpio0ctrlFieldOutoverEnumHigh drive output high
	RegisterGpio0ctrlFieldOutoverEnumHigh RegisterGpio0ctrlFieldOutoverEnumType = 0x3

	RegisterGpio0ctrlFieldOutoverShift = 8
	RegisterGpio0ctrlFieldOutoverMask  = 0x300
)

func (r *RegisterGpio0ctrlType) GetOutover() RegisterGpio0ctrlFieldOutoverEnumType {
	return RegisterGpio0ctrlFieldOutoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio0ctrlFieldOutoverMask) >> RegisterGpio0ctrlFieldOutoverShift)
}

func (r *RegisterGpio0ctrlType) SetOutover(value RegisterGpio0ctrlFieldOutoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio0ctrlFieldOutoverMask)|(uint32(value)<<RegisterGpio0ctrlFieldOutoverShift))
}

type RegisterGpio0ctrlFieldOeoverEnumType uint8

const (
	// RegisterGpio0ctrlFieldOeoverEnumNormal drive output enable from peripheral signal selected by funcsel
	RegisterGpio0ctrlFieldOeoverEnumNormal RegisterGpio0ctrlFieldOeoverEnumType = 0x0

	// RegisterGpio0ctrlFieldOeoverEnumInvert drive output enable from inverse of peripheral signal selected by funcsel
	RegisterGpio0ctrlFieldOeoverEnumInvert RegisterGpio0ctrlFieldOeoverEnumType = 0x1

	// RegisterGpio0ctrlFieldOeoverEnumDisable disable output
	RegisterGpio0ctrlFieldOeoverEnumDisable RegisterGpio0ctrlFieldOeoverEnumType = 0x2

	// RegisterGpio0ctrlFieldOeoverEnumEnable enable output
	RegisterGpio0ctrlFieldOeoverEnumEnable RegisterGpio0ctrlFieldOeoverEnumType = 0x3

	RegisterGpio0ctrlFieldOeoverShift = 12
	RegisterGpio0ctrlFieldOeoverMask  = 0x3000
)

func (r *RegisterGpio0ctrlType) GetOeover() RegisterGpio0ctrlFieldOeoverEnumType {
	return RegisterGpio0ctrlFieldOeoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio0ctrlFieldOeoverMask) >> RegisterGpio0ctrlFieldOeoverShift)
}

func (r *RegisterGpio0ctrlType) SetOeover(value RegisterGpio0ctrlFieldOeoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio0ctrlFieldOeoverMask)|(uint32(value)<<RegisterGpio0ctrlFieldOeoverShift))
}

type RegisterGpio0ctrlFieldInoverEnumType uint8

const (
	// RegisterGpio0ctrlFieldInoverEnumNormal don't invert the peri input
	RegisterGpio0ctrlFieldInoverEnumNormal RegisterGpio0ctrlFieldInoverEnumType = 0x0

	// RegisterGpio0ctrlFieldInoverEnumInvert invert the peri input
	RegisterGpio0ctrlFieldInoverEnumInvert RegisterGpio0ctrlFieldInoverEnumType = 0x1

	// RegisterGpio0ctrlFieldInoverEnumLow drive peri input low
	RegisterGpio0ctrlFieldInoverEnumLow RegisterGpio0ctrlFieldInoverEnumType = 0x2

	// RegisterGpio0ctrlFieldInoverEnumHigh drive peri input high
	RegisterGpio0ctrlFieldInoverEnumHigh RegisterGpio0ctrlFieldInoverEnumType = 0x3

	RegisterGpio0ctrlFieldInoverShift = 16
	RegisterGpio0ctrlFieldInoverMask  = 0x30000
)

func (r *RegisterGpio0ctrlType) GetInover() RegisterGpio0ctrlFieldInoverEnumType {
	return RegisterGpio0ctrlFieldInoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio0ctrlFieldInoverMask) >> RegisterGpio0ctrlFieldInoverShift)
}

func (r *RegisterGpio0ctrlType) SetInover(value RegisterGpio0ctrlFieldInoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio0ctrlFieldInoverMask)|(uint32(value)<<RegisterGpio0ctrlFieldInoverShift))
}

type RegisterGpio0ctrlFieldIrqoverEnumType uint8

const (
	// RegisterGpio0ctrlFieldIrqoverEnumNormal don't invert the interrupt
	RegisterGpio0ctrlFieldIrqoverEnumNormal RegisterGpio0ctrlFieldIrqoverEnumType = 0x0

	// RegisterGpio0ctrlFieldIrqoverEnumInvert invert the interrupt
	RegisterGpio0ctrlFieldIrqoverEnumInvert RegisterGpio0ctrlFieldIrqoverEnumType = 0x1

	// RegisterGpio0ctrlFieldIrqoverEnumLow drive interrupt low
	RegisterGpio0ctrlFieldIrqoverEnumLow RegisterGpio0ctrlFieldIrqoverEnumType = 0x2

	// RegisterGpio0ctrlFieldIrqoverEnumHigh drive interrupt high
	RegisterGpio0ctrlFieldIrqoverEnumHigh RegisterGpio0ctrlFieldIrqoverEnumType = 0x3

	RegisterGpio0ctrlFieldIrqoverShift = 28
	RegisterGpio0ctrlFieldIrqoverMask  = 0x30000000
)

func (r *RegisterGpio0ctrlType) GetIrqover() RegisterGpio0ctrlFieldIrqoverEnumType {
	return RegisterGpio0ctrlFieldIrqoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio0ctrlFieldIrqoverMask) >> RegisterGpio0ctrlFieldIrqoverShift)
}

func (r *RegisterGpio0ctrlType) SetIrqover(value RegisterGpio0ctrlFieldIrqoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio0ctrlFieldIrqoverMask)|(uint32(value)<<RegisterGpio0ctrlFieldIrqoverShift))
}

// RegisterGpio1statusType GPIO status
type RegisterGpio1statusType uint32

func (r *RegisterGpio1statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio1statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio1statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio1statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio1statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio1statusFieldOutfromperiShift = 8
	RegisterGpio1statusFieldOutfromperiMask  = 0x100
)

// GetOutfromperi output signal from selected peripheral, before register override is applied
func (r *RegisterGpio1statusType) GetOutfromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio1statusFieldOutfromperiMask) != 0
}

const (
	RegisterGpio1statusFieldOuttopadShift = 9
	RegisterGpio1statusFieldOuttopadMask  = 0x200
)

// GetOuttopad output signal to pad after register override is applied
func (r *RegisterGpio1statusType) GetOuttopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio1statusFieldOuttopadMask) != 0
}

const (
	RegisterGpio1statusFieldOefromperiShift = 12
	RegisterGpio1statusFieldOefromperiMask  = 0x1000
)

// GetOefromperi output enable from selected peripheral, before register override is applied
func (r *RegisterGpio1statusType) GetOefromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio1statusFieldOefromperiMask) != 0
}

const (
	RegisterGpio1statusFieldOetopadShift = 13
	RegisterGpio1statusFieldOetopadMask  = 0x2000
)

// GetOetopad output enable to pad after register override is applied
func (r *RegisterGpio1statusType) GetOetopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio1statusFieldOetopadMask) != 0
}

const (
	RegisterGpio1statusFieldInfrompadShift = 17
	RegisterGpio1statusFieldInfrompadMask  = 0x20000
)

// GetInfrompad input signal from pad, before override is applied
func (r *RegisterGpio1statusType) GetInfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio1statusFieldInfrompadMask) != 0
}

const (
	RegisterGpio1statusFieldIntoperiShift = 19
	RegisterGpio1statusFieldIntoperiMask  = 0x80000
)

// GetIntoperi input signal to peripheral, after override is applied
func (r *RegisterGpio1statusType) GetIntoperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio1statusFieldIntoperiMask) != 0
}

const (
	RegisterGpio1statusFieldIrqfrompadShift = 24
	RegisterGpio1statusFieldIrqfrompadMask  = 0x1000000
)

// GetIrqfrompad interrupt from pad before override is applied
func (r *RegisterGpio1statusType) GetIrqfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio1statusFieldIrqfrompadMask) != 0
}

const (
	RegisterGpio1statusFieldIrqtoprocShift = 26
	RegisterGpio1statusFieldIrqtoprocMask  = 0x4000000
)

// GetIrqtoproc interrupt to processors, after override is applied
func (r *RegisterGpio1statusType) GetIrqtoproc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio1statusFieldIrqtoprocMask) != 0
}

// RegisterGpio1ctrlType GPIO control including function select and overrides.
type RegisterGpio1ctrlType uint32

func (r *RegisterGpio1ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio1ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio1ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio1ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio1ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpio1ctrlFieldFuncselEnumType uint8

const (
	RegisterGpio1ctrlFieldFuncselEnumJtag_tms               RegisterGpio1ctrlFieldFuncselEnumType = 0x0
	RegisterGpio1ctrlFieldFuncselEnumSpi0_ss_n              RegisterGpio1ctrlFieldFuncselEnumType = 0x1
	RegisterGpio1ctrlFieldFuncselEnumUart0_rx               RegisterGpio1ctrlFieldFuncselEnumType = 0x2
	RegisterGpio1ctrlFieldFuncselEnumI2c0_scl               RegisterGpio1ctrlFieldFuncselEnumType = 0x3
	RegisterGpio1ctrlFieldFuncselEnumPwm_b_0                RegisterGpio1ctrlFieldFuncselEnumType = 0x4
	RegisterGpio1ctrlFieldFuncselEnumSio_1                  RegisterGpio1ctrlFieldFuncselEnumType = 0x5
	RegisterGpio1ctrlFieldFuncselEnumPio0_1                 RegisterGpio1ctrlFieldFuncselEnumType = 0x6
	RegisterGpio1ctrlFieldFuncselEnumPio1_1                 RegisterGpio1ctrlFieldFuncselEnumType = 0x7
	RegisterGpio1ctrlFieldFuncselEnumUsb_muxing_vbus_detect RegisterGpio1ctrlFieldFuncselEnumType = 0x9
	RegisterGpio1ctrlFieldFuncselEnumNull                   RegisterGpio1ctrlFieldFuncselEnumType = 0x1f

	RegisterGpio1ctrlFieldFuncselShift = 0
	RegisterGpio1ctrlFieldFuncselMask  = 0x1f
)

// GetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio1ctrlType) GetFuncsel() RegisterGpio1ctrlFieldFuncselEnumType {
	return RegisterGpio1ctrlFieldFuncselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio1ctrlFieldFuncselMask) >> RegisterGpio1ctrlFieldFuncselShift)
}

// SetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio1ctrlType) SetFuncsel(value RegisterGpio1ctrlFieldFuncselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio1ctrlFieldFuncselMask)|(uint32(value)<<RegisterGpio1ctrlFieldFuncselShift))
}

type RegisterGpio1ctrlFieldOutoverEnumType uint8

const (
	// RegisterGpio1ctrlFieldOutoverEnumNormal drive output from peripheral signal selected by funcsel
	RegisterGpio1ctrlFieldOutoverEnumNormal RegisterGpio1ctrlFieldOutoverEnumType = 0x0

	// RegisterGpio1ctrlFieldOutoverEnumInvert drive output from inverse of peripheral signal selected by funcsel
	RegisterGpio1ctrlFieldOutoverEnumInvert RegisterGpio1ctrlFieldOutoverEnumType = 0x1

	// RegisterGpio1ctrlFieldOutoverEnumLow drive output low
	RegisterGpio1ctrlFieldOutoverEnumLow RegisterGpio1ctrlFieldOutoverEnumType = 0x2

	// RegisterGpio1ctrlFieldOutoverEnumHigh drive output high
	RegisterGpio1ctrlFieldOutoverEnumHigh RegisterGpio1ctrlFieldOutoverEnumType = 0x3

	RegisterGpio1ctrlFieldOutoverShift = 8
	RegisterGpio1ctrlFieldOutoverMask  = 0x300
)

func (r *RegisterGpio1ctrlType) GetOutover() RegisterGpio1ctrlFieldOutoverEnumType {
	return RegisterGpio1ctrlFieldOutoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio1ctrlFieldOutoverMask) >> RegisterGpio1ctrlFieldOutoverShift)
}

func (r *RegisterGpio1ctrlType) SetOutover(value RegisterGpio1ctrlFieldOutoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio1ctrlFieldOutoverMask)|(uint32(value)<<RegisterGpio1ctrlFieldOutoverShift))
}

type RegisterGpio1ctrlFieldOeoverEnumType uint8

const (
	// RegisterGpio1ctrlFieldOeoverEnumNormal drive output enable from peripheral signal selected by funcsel
	RegisterGpio1ctrlFieldOeoverEnumNormal RegisterGpio1ctrlFieldOeoverEnumType = 0x0

	// RegisterGpio1ctrlFieldOeoverEnumInvert drive output enable from inverse of peripheral signal selected by funcsel
	RegisterGpio1ctrlFieldOeoverEnumInvert RegisterGpio1ctrlFieldOeoverEnumType = 0x1

	// RegisterGpio1ctrlFieldOeoverEnumDisable disable output
	RegisterGpio1ctrlFieldOeoverEnumDisable RegisterGpio1ctrlFieldOeoverEnumType = 0x2

	// RegisterGpio1ctrlFieldOeoverEnumEnable enable output
	RegisterGpio1ctrlFieldOeoverEnumEnable RegisterGpio1ctrlFieldOeoverEnumType = 0x3

	RegisterGpio1ctrlFieldOeoverShift = 12
	RegisterGpio1ctrlFieldOeoverMask  = 0x3000
)

func (r *RegisterGpio1ctrlType) GetOeover() RegisterGpio1ctrlFieldOeoverEnumType {
	return RegisterGpio1ctrlFieldOeoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio1ctrlFieldOeoverMask) >> RegisterGpio1ctrlFieldOeoverShift)
}

func (r *RegisterGpio1ctrlType) SetOeover(value RegisterGpio1ctrlFieldOeoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio1ctrlFieldOeoverMask)|(uint32(value)<<RegisterGpio1ctrlFieldOeoverShift))
}

type RegisterGpio1ctrlFieldInoverEnumType uint8

const (
	// RegisterGpio1ctrlFieldInoverEnumNormal don't invert the peri input
	RegisterGpio1ctrlFieldInoverEnumNormal RegisterGpio1ctrlFieldInoverEnumType = 0x0

	// RegisterGpio1ctrlFieldInoverEnumInvert invert the peri input
	RegisterGpio1ctrlFieldInoverEnumInvert RegisterGpio1ctrlFieldInoverEnumType = 0x1

	// RegisterGpio1ctrlFieldInoverEnumLow drive peri input low
	RegisterGpio1ctrlFieldInoverEnumLow RegisterGpio1ctrlFieldInoverEnumType = 0x2

	// RegisterGpio1ctrlFieldInoverEnumHigh drive peri input high
	RegisterGpio1ctrlFieldInoverEnumHigh RegisterGpio1ctrlFieldInoverEnumType = 0x3

	RegisterGpio1ctrlFieldInoverShift = 16
	RegisterGpio1ctrlFieldInoverMask  = 0x30000
)

func (r *RegisterGpio1ctrlType) GetInover() RegisterGpio1ctrlFieldInoverEnumType {
	return RegisterGpio1ctrlFieldInoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio1ctrlFieldInoverMask) >> RegisterGpio1ctrlFieldInoverShift)
}

func (r *RegisterGpio1ctrlType) SetInover(value RegisterGpio1ctrlFieldInoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio1ctrlFieldInoverMask)|(uint32(value)<<RegisterGpio1ctrlFieldInoverShift))
}

type RegisterGpio1ctrlFieldIrqoverEnumType uint8

const (
	// RegisterGpio1ctrlFieldIrqoverEnumNormal don't invert the interrupt
	RegisterGpio1ctrlFieldIrqoverEnumNormal RegisterGpio1ctrlFieldIrqoverEnumType = 0x0

	// RegisterGpio1ctrlFieldIrqoverEnumInvert invert the interrupt
	RegisterGpio1ctrlFieldIrqoverEnumInvert RegisterGpio1ctrlFieldIrqoverEnumType = 0x1

	// RegisterGpio1ctrlFieldIrqoverEnumLow drive interrupt low
	RegisterGpio1ctrlFieldIrqoverEnumLow RegisterGpio1ctrlFieldIrqoverEnumType = 0x2

	// RegisterGpio1ctrlFieldIrqoverEnumHigh drive interrupt high
	RegisterGpio1ctrlFieldIrqoverEnumHigh RegisterGpio1ctrlFieldIrqoverEnumType = 0x3

	RegisterGpio1ctrlFieldIrqoverShift = 28
	RegisterGpio1ctrlFieldIrqoverMask  = 0x30000000
)

func (r *RegisterGpio1ctrlType) GetIrqover() RegisterGpio1ctrlFieldIrqoverEnumType {
	return RegisterGpio1ctrlFieldIrqoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio1ctrlFieldIrqoverMask) >> RegisterGpio1ctrlFieldIrqoverShift)
}

func (r *RegisterGpio1ctrlType) SetIrqover(value RegisterGpio1ctrlFieldIrqoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio1ctrlFieldIrqoverMask)|(uint32(value)<<RegisterGpio1ctrlFieldIrqoverShift))
}

// RegisterGpio2statusType GPIO status
type RegisterGpio2statusType uint32

func (r *RegisterGpio2statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio2statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio2statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio2statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio2statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio2statusFieldOutfromperiShift = 8
	RegisterGpio2statusFieldOutfromperiMask  = 0x100
)

// GetOutfromperi output signal from selected peripheral, before register override is applied
func (r *RegisterGpio2statusType) GetOutfromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio2statusFieldOutfromperiMask) != 0
}

const (
	RegisterGpio2statusFieldOuttopadShift = 9
	RegisterGpio2statusFieldOuttopadMask  = 0x200
)

// GetOuttopad output signal to pad after register override is applied
func (r *RegisterGpio2statusType) GetOuttopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio2statusFieldOuttopadMask) != 0
}

const (
	RegisterGpio2statusFieldOefromperiShift = 12
	RegisterGpio2statusFieldOefromperiMask  = 0x1000
)

// GetOefromperi output enable from selected peripheral, before register override is applied
func (r *RegisterGpio2statusType) GetOefromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio2statusFieldOefromperiMask) != 0
}

const (
	RegisterGpio2statusFieldOetopadShift = 13
	RegisterGpio2statusFieldOetopadMask  = 0x2000
)

// GetOetopad output enable to pad after register override is applied
func (r *RegisterGpio2statusType) GetOetopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio2statusFieldOetopadMask) != 0
}

const (
	RegisterGpio2statusFieldInfrompadShift = 17
	RegisterGpio2statusFieldInfrompadMask  = 0x20000
)

// GetInfrompad input signal from pad, before override is applied
func (r *RegisterGpio2statusType) GetInfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio2statusFieldInfrompadMask) != 0
}

const (
	RegisterGpio2statusFieldIntoperiShift = 19
	RegisterGpio2statusFieldIntoperiMask  = 0x80000
)

// GetIntoperi input signal to peripheral, after override is applied
func (r *RegisterGpio2statusType) GetIntoperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio2statusFieldIntoperiMask) != 0
}

const (
	RegisterGpio2statusFieldIrqfrompadShift = 24
	RegisterGpio2statusFieldIrqfrompadMask  = 0x1000000
)

// GetIrqfrompad interrupt from pad before override is applied
func (r *RegisterGpio2statusType) GetIrqfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio2statusFieldIrqfrompadMask) != 0
}

const (
	RegisterGpio2statusFieldIrqtoprocShift = 26
	RegisterGpio2statusFieldIrqtoprocMask  = 0x4000000
)

// GetIrqtoproc interrupt to processors, after override is applied
func (r *RegisterGpio2statusType) GetIrqtoproc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio2statusFieldIrqtoprocMask) != 0
}

// RegisterGpio2ctrlType GPIO control including function select and overrides.
type RegisterGpio2ctrlType uint32

func (r *RegisterGpio2ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio2ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio2ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio2ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio2ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpio2ctrlFieldFuncselEnumType uint8

const (
	RegisterGpio2ctrlFieldFuncselEnumJtag_tdi           RegisterGpio2ctrlFieldFuncselEnumType = 0x0
	RegisterGpio2ctrlFieldFuncselEnumSpi0_sclk          RegisterGpio2ctrlFieldFuncselEnumType = 0x1
	RegisterGpio2ctrlFieldFuncselEnumUart0_cts          RegisterGpio2ctrlFieldFuncselEnumType = 0x2
	RegisterGpio2ctrlFieldFuncselEnumI2c1_sda           RegisterGpio2ctrlFieldFuncselEnumType = 0x3
	RegisterGpio2ctrlFieldFuncselEnumPwm_a_1            RegisterGpio2ctrlFieldFuncselEnumType = 0x4
	RegisterGpio2ctrlFieldFuncselEnumSio_2              RegisterGpio2ctrlFieldFuncselEnumType = 0x5
	RegisterGpio2ctrlFieldFuncselEnumPio0_2             RegisterGpio2ctrlFieldFuncselEnumType = 0x6
	RegisterGpio2ctrlFieldFuncselEnumPio1_2             RegisterGpio2ctrlFieldFuncselEnumType = 0x7
	RegisterGpio2ctrlFieldFuncselEnumUsb_muxing_vbus_en RegisterGpio2ctrlFieldFuncselEnumType = 0x9
	RegisterGpio2ctrlFieldFuncselEnumNull               RegisterGpio2ctrlFieldFuncselEnumType = 0x1f

	RegisterGpio2ctrlFieldFuncselShift = 0
	RegisterGpio2ctrlFieldFuncselMask  = 0x1f
)

// GetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio2ctrlType) GetFuncsel() RegisterGpio2ctrlFieldFuncselEnumType {
	return RegisterGpio2ctrlFieldFuncselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio2ctrlFieldFuncselMask) >> RegisterGpio2ctrlFieldFuncselShift)
}

// SetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio2ctrlType) SetFuncsel(value RegisterGpio2ctrlFieldFuncselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio2ctrlFieldFuncselMask)|(uint32(value)<<RegisterGpio2ctrlFieldFuncselShift))
}

type RegisterGpio2ctrlFieldOutoverEnumType uint8

const (
	// RegisterGpio2ctrlFieldOutoverEnumNormal drive output from peripheral signal selected by funcsel
	RegisterGpio2ctrlFieldOutoverEnumNormal RegisterGpio2ctrlFieldOutoverEnumType = 0x0

	// RegisterGpio2ctrlFieldOutoverEnumInvert drive output from inverse of peripheral signal selected by funcsel
	RegisterGpio2ctrlFieldOutoverEnumInvert RegisterGpio2ctrlFieldOutoverEnumType = 0x1

	// RegisterGpio2ctrlFieldOutoverEnumLow drive output low
	RegisterGpio2ctrlFieldOutoverEnumLow RegisterGpio2ctrlFieldOutoverEnumType = 0x2

	// RegisterGpio2ctrlFieldOutoverEnumHigh drive output high
	RegisterGpio2ctrlFieldOutoverEnumHigh RegisterGpio2ctrlFieldOutoverEnumType = 0x3

	RegisterGpio2ctrlFieldOutoverShift = 8
	RegisterGpio2ctrlFieldOutoverMask  = 0x300
)

func (r *RegisterGpio2ctrlType) GetOutover() RegisterGpio2ctrlFieldOutoverEnumType {
	return RegisterGpio2ctrlFieldOutoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio2ctrlFieldOutoverMask) >> RegisterGpio2ctrlFieldOutoverShift)
}

func (r *RegisterGpio2ctrlType) SetOutover(value RegisterGpio2ctrlFieldOutoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio2ctrlFieldOutoverMask)|(uint32(value)<<RegisterGpio2ctrlFieldOutoverShift))
}

type RegisterGpio2ctrlFieldOeoverEnumType uint8

const (
	// RegisterGpio2ctrlFieldOeoverEnumNormal drive output enable from peripheral signal selected by funcsel
	RegisterGpio2ctrlFieldOeoverEnumNormal RegisterGpio2ctrlFieldOeoverEnumType = 0x0

	// RegisterGpio2ctrlFieldOeoverEnumInvert drive output enable from inverse of peripheral signal selected by funcsel
	RegisterGpio2ctrlFieldOeoverEnumInvert RegisterGpio2ctrlFieldOeoverEnumType = 0x1

	// RegisterGpio2ctrlFieldOeoverEnumDisable disable output
	RegisterGpio2ctrlFieldOeoverEnumDisable RegisterGpio2ctrlFieldOeoverEnumType = 0x2

	// RegisterGpio2ctrlFieldOeoverEnumEnable enable output
	RegisterGpio2ctrlFieldOeoverEnumEnable RegisterGpio2ctrlFieldOeoverEnumType = 0x3

	RegisterGpio2ctrlFieldOeoverShift = 12
	RegisterGpio2ctrlFieldOeoverMask  = 0x3000
)

func (r *RegisterGpio2ctrlType) GetOeover() RegisterGpio2ctrlFieldOeoverEnumType {
	return RegisterGpio2ctrlFieldOeoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio2ctrlFieldOeoverMask) >> RegisterGpio2ctrlFieldOeoverShift)
}

func (r *RegisterGpio2ctrlType) SetOeover(value RegisterGpio2ctrlFieldOeoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio2ctrlFieldOeoverMask)|(uint32(value)<<RegisterGpio2ctrlFieldOeoverShift))
}

type RegisterGpio2ctrlFieldInoverEnumType uint8

const (
	// RegisterGpio2ctrlFieldInoverEnumNormal don't invert the peri input
	RegisterGpio2ctrlFieldInoverEnumNormal RegisterGpio2ctrlFieldInoverEnumType = 0x0

	// RegisterGpio2ctrlFieldInoverEnumInvert invert the peri input
	RegisterGpio2ctrlFieldInoverEnumInvert RegisterGpio2ctrlFieldInoverEnumType = 0x1

	// RegisterGpio2ctrlFieldInoverEnumLow drive peri input low
	RegisterGpio2ctrlFieldInoverEnumLow RegisterGpio2ctrlFieldInoverEnumType = 0x2

	// RegisterGpio2ctrlFieldInoverEnumHigh drive peri input high
	RegisterGpio2ctrlFieldInoverEnumHigh RegisterGpio2ctrlFieldInoverEnumType = 0x3

	RegisterGpio2ctrlFieldInoverShift = 16
	RegisterGpio2ctrlFieldInoverMask  = 0x30000
)

func (r *RegisterGpio2ctrlType) GetInover() RegisterGpio2ctrlFieldInoverEnumType {
	return RegisterGpio2ctrlFieldInoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio2ctrlFieldInoverMask) >> RegisterGpio2ctrlFieldInoverShift)
}

func (r *RegisterGpio2ctrlType) SetInover(value RegisterGpio2ctrlFieldInoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio2ctrlFieldInoverMask)|(uint32(value)<<RegisterGpio2ctrlFieldInoverShift))
}

type RegisterGpio2ctrlFieldIrqoverEnumType uint8

const (
	// RegisterGpio2ctrlFieldIrqoverEnumNormal don't invert the interrupt
	RegisterGpio2ctrlFieldIrqoverEnumNormal RegisterGpio2ctrlFieldIrqoverEnumType = 0x0

	// RegisterGpio2ctrlFieldIrqoverEnumInvert invert the interrupt
	RegisterGpio2ctrlFieldIrqoverEnumInvert RegisterGpio2ctrlFieldIrqoverEnumType = 0x1

	// RegisterGpio2ctrlFieldIrqoverEnumLow drive interrupt low
	RegisterGpio2ctrlFieldIrqoverEnumLow RegisterGpio2ctrlFieldIrqoverEnumType = 0x2

	// RegisterGpio2ctrlFieldIrqoverEnumHigh drive interrupt high
	RegisterGpio2ctrlFieldIrqoverEnumHigh RegisterGpio2ctrlFieldIrqoverEnumType = 0x3

	RegisterGpio2ctrlFieldIrqoverShift = 28
	RegisterGpio2ctrlFieldIrqoverMask  = 0x30000000
)

func (r *RegisterGpio2ctrlType) GetIrqover() RegisterGpio2ctrlFieldIrqoverEnumType {
	return RegisterGpio2ctrlFieldIrqoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio2ctrlFieldIrqoverMask) >> RegisterGpio2ctrlFieldIrqoverShift)
}

func (r *RegisterGpio2ctrlType) SetIrqover(value RegisterGpio2ctrlFieldIrqoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio2ctrlFieldIrqoverMask)|(uint32(value)<<RegisterGpio2ctrlFieldIrqoverShift))
}

// RegisterGpio3statusType GPIO status
type RegisterGpio3statusType uint32

func (r *RegisterGpio3statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio3statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio3statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio3statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio3statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio3statusFieldOutfromperiShift = 8
	RegisterGpio3statusFieldOutfromperiMask  = 0x100
)

// GetOutfromperi output signal from selected peripheral, before register override is applied
func (r *RegisterGpio3statusType) GetOutfromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio3statusFieldOutfromperiMask) != 0
}

const (
	RegisterGpio3statusFieldOuttopadShift = 9
	RegisterGpio3statusFieldOuttopadMask  = 0x200
)

// GetOuttopad output signal to pad after register override is applied
func (r *RegisterGpio3statusType) GetOuttopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio3statusFieldOuttopadMask) != 0
}

const (
	RegisterGpio3statusFieldOefromperiShift = 12
	RegisterGpio3statusFieldOefromperiMask  = 0x1000
)

// GetOefromperi output enable from selected peripheral, before register override is applied
func (r *RegisterGpio3statusType) GetOefromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio3statusFieldOefromperiMask) != 0
}

const (
	RegisterGpio3statusFieldOetopadShift = 13
	RegisterGpio3statusFieldOetopadMask  = 0x2000
)

// GetOetopad output enable to pad after register override is applied
func (r *RegisterGpio3statusType) GetOetopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio3statusFieldOetopadMask) != 0
}

const (
	RegisterGpio3statusFieldInfrompadShift = 17
	RegisterGpio3statusFieldInfrompadMask  = 0x20000
)

// GetInfrompad input signal from pad, before override is applied
func (r *RegisterGpio3statusType) GetInfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio3statusFieldInfrompadMask) != 0
}

const (
	RegisterGpio3statusFieldIntoperiShift = 19
	RegisterGpio3statusFieldIntoperiMask  = 0x80000
)

// GetIntoperi input signal to peripheral, after override is applied
func (r *RegisterGpio3statusType) GetIntoperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio3statusFieldIntoperiMask) != 0
}

const (
	RegisterGpio3statusFieldIrqfrompadShift = 24
	RegisterGpio3statusFieldIrqfrompadMask  = 0x1000000
)

// GetIrqfrompad interrupt from pad before override is applied
func (r *RegisterGpio3statusType) GetIrqfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio3statusFieldIrqfrompadMask) != 0
}

const (
	RegisterGpio3statusFieldIrqtoprocShift = 26
	RegisterGpio3statusFieldIrqtoprocMask  = 0x4000000
)

// GetIrqtoproc interrupt to processors, after override is applied
func (r *RegisterGpio3statusType) GetIrqtoproc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio3statusFieldIrqtoprocMask) != 0
}

// RegisterGpio3ctrlType GPIO control including function select and overrides.
type RegisterGpio3ctrlType uint32

func (r *RegisterGpio3ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio3ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio3ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio3ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio3ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpio3ctrlFieldFuncselEnumType uint8

const (
	RegisterGpio3ctrlFieldFuncselEnumJtag_tdo                   RegisterGpio3ctrlFieldFuncselEnumType = 0x0
	RegisterGpio3ctrlFieldFuncselEnumSpi0_tx                    RegisterGpio3ctrlFieldFuncselEnumType = 0x1
	RegisterGpio3ctrlFieldFuncselEnumUart0_rts                  RegisterGpio3ctrlFieldFuncselEnumType = 0x2
	RegisterGpio3ctrlFieldFuncselEnumI2c1_scl                   RegisterGpio3ctrlFieldFuncselEnumType = 0x3
	RegisterGpio3ctrlFieldFuncselEnumPwm_b_1                    RegisterGpio3ctrlFieldFuncselEnumType = 0x4
	RegisterGpio3ctrlFieldFuncselEnumSio_3                      RegisterGpio3ctrlFieldFuncselEnumType = 0x5
	RegisterGpio3ctrlFieldFuncselEnumPio0_3                     RegisterGpio3ctrlFieldFuncselEnumType = 0x6
	RegisterGpio3ctrlFieldFuncselEnumPio1_3                     RegisterGpio3ctrlFieldFuncselEnumType = 0x7
	RegisterGpio3ctrlFieldFuncselEnumUsb_muxing_overcurr_detect RegisterGpio3ctrlFieldFuncselEnumType = 0x9
	RegisterGpio3ctrlFieldFuncselEnumNull                       RegisterGpio3ctrlFieldFuncselEnumType = 0x1f

	RegisterGpio3ctrlFieldFuncselShift = 0
	RegisterGpio3ctrlFieldFuncselMask  = 0x1f
)

// GetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio3ctrlType) GetFuncsel() RegisterGpio3ctrlFieldFuncselEnumType {
	return RegisterGpio3ctrlFieldFuncselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio3ctrlFieldFuncselMask) >> RegisterGpio3ctrlFieldFuncselShift)
}

// SetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio3ctrlType) SetFuncsel(value RegisterGpio3ctrlFieldFuncselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio3ctrlFieldFuncselMask)|(uint32(value)<<RegisterGpio3ctrlFieldFuncselShift))
}

type RegisterGpio3ctrlFieldOutoverEnumType uint8

const (
	// RegisterGpio3ctrlFieldOutoverEnumNormal drive output from peripheral signal selected by funcsel
	RegisterGpio3ctrlFieldOutoverEnumNormal RegisterGpio3ctrlFieldOutoverEnumType = 0x0

	// RegisterGpio3ctrlFieldOutoverEnumInvert drive output from inverse of peripheral signal selected by funcsel
	RegisterGpio3ctrlFieldOutoverEnumInvert RegisterGpio3ctrlFieldOutoverEnumType = 0x1

	// RegisterGpio3ctrlFieldOutoverEnumLow drive output low
	RegisterGpio3ctrlFieldOutoverEnumLow RegisterGpio3ctrlFieldOutoverEnumType = 0x2

	// RegisterGpio3ctrlFieldOutoverEnumHigh drive output high
	RegisterGpio3ctrlFieldOutoverEnumHigh RegisterGpio3ctrlFieldOutoverEnumType = 0x3

	RegisterGpio3ctrlFieldOutoverShift = 8
	RegisterGpio3ctrlFieldOutoverMask  = 0x300
)

func (r *RegisterGpio3ctrlType) GetOutover() RegisterGpio3ctrlFieldOutoverEnumType {
	return RegisterGpio3ctrlFieldOutoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio3ctrlFieldOutoverMask) >> RegisterGpio3ctrlFieldOutoverShift)
}

func (r *RegisterGpio3ctrlType) SetOutover(value RegisterGpio3ctrlFieldOutoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio3ctrlFieldOutoverMask)|(uint32(value)<<RegisterGpio3ctrlFieldOutoverShift))
}

type RegisterGpio3ctrlFieldOeoverEnumType uint8

const (
	// RegisterGpio3ctrlFieldOeoverEnumNormal drive output enable from peripheral signal selected by funcsel
	RegisterGpio3ctrlFieldOeoverEnumNormal RegisterGpio3ctrlFieldOeoverEnumType = 0x0

	// RegisterGpio3ctrlFieldOeoverEnumInvert drive output enable from inverse of peripheral signal selected by funcsel
	RegisterGpio3ctrlFieldOeoverEnumInvert RegisterGpio3ctrlFieldOeoverEnumType = 0x1

	// RegisterGpio3ctrlFieldOeoverEnumDisable disable output
	RegisterGpio3ctrlFieldOeoverEnumDisable RegisterGpio3ctrlFieldOeoverEnumType = 0x2

	// RegisterGpio3ctrlFieldOeoverEnumEnable enable output
	RegisterGpio3ctrlFieldOeoverEnumEnable RegisterGpio3ctrlFieldOeoverEnumType = 0x3

	RegisterGpio3ctrlFieldOeoverShift = 12
	RegisterGpio3ctrlFieldOeoverMask  = 0x3000
)

func (r *RegisterGpio3ctrlType) GetOeover() RegisterGpio3ctrlFieldOeoverEnumType {
	return RegisterGpio3ctrlFieldOeoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio3ctrlFieldOeoverMask) >> RegisterGpio3ctrlFieldOeoverShift)
}

func (r *RegisterGpio3ctrlType) SetOeover(value RegisterGpio3ctrlFieldOeoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio3ctrlFieldOeoverMask)|(uint32(value)<<RegisterGpio3ctrlFieldOeoverShift))
}

type RegisterGpio3ctrlFieldInoverEnumType uint8

const (
	// RegisterGpio3ctrlFieldInoverEnumNormal don't invert the peri input
	RegisterGpio3ctrlFieldInoverEnumNormal RegisterGpio3ctrlFieldInoverEnumType = 0x0

	// RegisterGpio3ctrlFieldInoverEnumInvert invert the peri input
	RegisterGpio3ctrlFieldInoverEnumInvert RegisterGpio3ctrlFieldInoverEnumType = 0x1

	// RegisterGpio3ctrlFieldInoverEnumLow drive peri input low
	RegisterGpio3ctrlFieldInoverEnumLow RegisterGpio3ctrlFieldInoverEnumType = 0x2

	// RegisterGpio3ctrlFieldInoverEnumHigh drive peri input high
	RegisterGpio3ctrlFieldInoverEnumHigh RegisterGpio3ctrlFieldInoverEnumType = 0x3

	RegisterGpio3ctrlFieldInoverShift = 16
	RegisterGpio3ctrlFieldInoverMask  = 0x30000
)

func (r *RegisterGpio3ctrlType) GetInover() RegisterGpio3ctrlFieldInoverEnumType {
	return RegisterGpio3ctrlFieldInoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio3ctrlFieldInoverMask) >> RegisterGpio3ctrlFieldInoverShift)
}

func (r *RegisterGpio3ctrlType) SetInover(value RegisterGpio3ctrlFieldInoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio3ctrlFieldInoverMask)|(uint32(value)<<RegisterGpio3ctrlFieldInoverShift))
}

type RegisterGpio3ctrlFieldIrqoverEnumType uint8

const (
	// RegisterGpio3ctrlFieldIrqoverEnumNormal don't invert the interrupt
	RegisterGpio3ctrlFieldIrqoverEnumNormal RegisterGpio3ctrlFieldIrqoverEnumType = 0x0

	// RegisterGpio3ctrlFieldIrqoverEnumInvert invert the interrupt
	RegisterGpio3ctrlFieldIrqoverEnumInvert RegisterGpio3ctrlFieldIrqoverEnumType = 0x1

	// RegisterGpio3ctrlFieldIrqoverEnumLow drive interrupt low
	RegisterGpio3ctrlFieldIrqoverEnumLow RegisterGpio3ctrlFieldIrqoverEnumType = 0x2

	// RegisterGpio3ctrlFieldIrqoverEnumHigh drive interrupt high
	RegisterGpio3ctrlFieldIrqoverEnumHigh RegisterGpio3ctrlFieldIrqoverEnumType = 0x3

	RegisterGpio3ctrlFieldIrqoverShift = 28
	RegisterGpio3ctrlFieldIrqoverMask  = 0x30000000
)

func (r *RegisterGpio3ctrlType) GetIrqover() RegisterGpio3ctrlFieldIrqoverEnumType {
	return RegisterGpio3ctrlFieldIrqoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio3ctrlFieldIrqoverMask) >> RegisterGpio3ctrlFieldIrqoverShift)
}

func (r *RegisterGpio3ctrlType) SetIrqover(value RegisterGpio3ctrlFieldIrqoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio3ctrlFieldIrqoverMask)|(uint32(value)<<RegisterGpio3ctrlFieldIrqoverShift))
}

// RegisterGpio4statusType GPIO status
type RegisterGpio4statusType uint32

func (r *RegisterGpio4statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio4statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio4statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio4statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio4statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio4statusFieldOutfromperiShift = 8
	RegisterGpio4statusFieldOutfromperiMask  = 0x100
)

// GetOutfromperi output signal from selected peripheral, before register override is applied
func (r *RegisterGpio4statusType) GetOutfromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio4statusFieldOutfromperiMask) != 0
}

const (
	RegisterGpio4statusFieldOuttopadShift = 9
	RegisterGpio4statusFieldOuttopadMask  = 0x200
)

// GetOuttopad output signal to pad after register override is applied
func (r *RegisterGpio4statusType) GetOuttopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio4statusFieldOuttopadMask) != 0
}

const (
	RegisterGpio4statusFieldOefromperiShift = 12
	RegisterGpio4statusFieldOefromperiMask  = 0x1000
)

// GetOefromperi output enable from selected peripheral, before register override is applied
func (r *RegisterGpio4statusType) GetOefromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio4statusFieldOefromperiMask) != 0
}

const (
	RegisterGpio4statusFieldOetopadShift = 13
	RegisterGpio4statusFieldOetopadMask  = 0x2000
)

// GetOetopad output enable to pad after register override is applied
func (r *RegisterGpio4statusType) GetOetopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio4statusFieldOetopadMask) != 0
}

const (
	RegisterGpio4statusFieldInfrompadShift = 17
	RegisterGpio4statusFieldInfrompadMask  = 0x20000
)

// GetInfrompad input signal from pad, before override is applied
func (r *RegisterGpio4statusType) GetInfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio4statusFieldInfrompadMask) != 0
}

const (
	RegisterGpio4statusFieldIntoperiShift = 19
	RegisterGpio4statusFieldIntoperiMask  = 0x80000
)

// GetIntoperi input signal to peripheral, after override is applied
func (r *RegisterGpio4statusType) GetIntoperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio4statusFieldIntoperiMask) != 0
}

const (
	RegisterGpio4statusFieldIrqfrompadShift = 24
	RegisterGpio4statusFieldIrqfrompadMask  = 0x1000000
)

// GetIrqfrompad interrupt from pad before override is applied
func (r *RegisterGpio4statusType) GetIrqfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio4statusFieldIrqfrompadMask) != 0
}

const (
	RegisterGpio4statusFieldIrqtoprocShift = 26
	RegisterGpio4statusFieldIrqtoprocMask  = 0x4000000
)

// GetIrqtoproc interrupt to processors, after override is applied
func (r *RegisterGpio4statusType) GetIrqtoproc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio4statusFieldIrqtoprocMask) != 0
}

// RegisterGpio4ctrlType GPIO control including function select and overrides.
type RegisterGpio4ctrlType uint32

func (r *RegisterGpio4ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio4ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio4ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio4ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio4ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpio4ctrlFieldFuncselEnumType uint8

const (
	RegisterGpio4ctrlFieldFuncselEnumSpi0_rx                RegisterGpio4ctrlFieldFuncselEnumType = 0x1
	RegisterGpio4ctrlFieldFuncselEnumUart1_tx               RegisterGpio4ctrlFieldFuncselEnumType = 0x2
	RegisterGpio4ctrlFieldFuncselEnumI2c0_sda               RegisterGpio4ctrlFieldFuncselEnumType = 0x3
	RegisterGpio4ctrlFieldFuncselEnumPwm_a_2                RegisterGpio4ctrlFieldFuncselEnumType = 0x4
	RegisterGpio4ctrlFieldFuncselEnumSio_4                  RegisterGpio4ctrlFieldFuncselEnumType = 0x5
	RegisterGpio4ctrlFieldFuncselEnumPio0_4                 RegisterGpio4ctrlFieldFuncselEnumType = 0x6
	RegisterGpio4ctrlFieldFuncselEnumPio1_4                 RegisterGpio4ctrlFieldFuncselEnumType = 0x7
	RegisterGpio4ctrlFieldFuncselEnumUsb_muxing_vbus_detect RegisterGpio4ctrlFieldFuncselEnumType = 0x9
	RegisterGpio4ctrlFieldFuncselEnumNull                   RegisterGpio4ctrlFieldFuncselEnumType = 0x1f

	RegisterGpio4ctrlFieldFuncselShift = 0
	RegisterGpio4ctrlFieldFuncselMask  = 0x1f
)

// GetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio4ctrlType) GetFuncsel() RegisterGpio4ctrlFieldFuncselEnumType {
	return RegisterGpio4ctrlFieldFuncselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio4ctrlFieldFuncselMask) >> RegisterGpio4ctrlFieldFuncselShift)
}

// SetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio4ctrlType) SetFuncsel(value RegisterGpio4ctrlFieldFuncselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio4ctrlFieldFuncselMask)|(uint32(value)<<RegisterGpio4ctrlFieldFuncselShift))
}

type RegisterGpio4ctrlFieldOutoverEnumType uint8

const (
	// RegisterGpio4ctrlFieldOutoverEnumNormal drive output from peripheral signal selected by funcsel
	RegisterGpio4ctrlFieldOutoverEnumNormal RegisterGpio4ctrlFieldOutoverEnumType = 0x0

	// RegisterGpio4ctrlFieldOutoverEnumInvert drive output from inverse of peripheral signal selected by funcsel
	RegisterGpio4ctrlFieldOutoverEnumInvert RegisterGpio4ctrlFieldOutoverEnumType = 0x1

	// RegisterGpio4ctrlFieldOutoverEnumLow drive output low
	RegisterGpio4ctrlFieldOutoverEnumLow RegisterGpio4ctrlFieldOutoverEnumType = 0x2

	// RegisterGpio4ctrlFieldOutoverEnumHigh drive output high
	RegisterGpio4ctrlFieldOutoverEnumHigh RegisterGpio4ctrlFieldOutoverEnumType = 0x3

	RegisterGpio4ctrlFieldOutoverShift = 8
	RegisterGpio4ctrlFieldOutoverMask  = 0x300
)

func (r *RegisterGpio4ctrlType) GetOutover() RegisterGpio4ctrlFieldOutoverEnumType {
	return RegisterGpio4ctrlFieldOutoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio4ctrlFieldOutoverMask) >> RegisterGpio4ctrlFieldOutoverShift)
}

func (r *RegisterGpio4ctrlType) SetOutover(value RegisterGpio4ctrlFieldOutoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio4ctrlFieldOutoverMask)|(uint32(value)<<RegisterGpio4ctrlFieldOutoverShift))
}

type RegisterGpio4ctrlFieldOeoverEnumType uint8

const (
	// RegisterGpio4ctrlFieldOeoverEnumNormal drive output enable from peripheral signal selected by funcsel
	RegisterGpio4ctrlFieldOeoverEnumNormal RegisterGpio4ctrlFieldOeoverEnumType = 0x0

	// RegisterGpio4ctrlFieldOeoverEnumInvert drive output enable from inverse of peripheral signal selected by funcsel
	RegisterGpio4ctrlFieldOeoverEnumInvert RegisterGpio4ctrlFieldOeoverEnumType = 0x1

	// RegisterGpio4ctrlFieldOeoverEnumDisable disable output
	RegisterGpio4ctrlFieldOeoverEnumDisable RegisterGpio4ctrlFieldOeoverEnumType = 0x2

	// RegisterGpio4ctrlFieldOeoverEnumEnable enable output
	RegisterGpio4ctrlFieldOeoverEnumEnable RegisterGpio4ctrlFieldOeoverEnumType = 0x3

	RegisterGpio4ctrlFieldOeoverShift = 12
	RegisterGpio4ctrlFieldOeoverMask  = 0x3000
)

func (r *RegisterGpio4ctrlType) GetOeover() RegisterGpio4ctrlFieldOeoverEnumType {
	return RegisterGpio4ctrlFieldOeoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio4ctrlFieldOeoverMask) >> RegisterGpio4ctrlFieldOeoverShift)
}

func (r *RegisterGpio4ctrlType) SetOeover(value RegisterGpio4ctrlFieldOeoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio4ctrlFieldOeoverMask)|(uint32(value)<<RegisterGpio4ctrlFieldOeoverShift))
}

type RegisterGpio4ctrlFieldInoverEnumType uint8

const (
	// RegisterGpio4ctrlFieldInoverEnumNormal don't invert the peri input
	RegisterGpio4ctrlFieldInoverEnumNormal RegisterGpio4ctrlFieldInoverEnumType = 0x0

	// RegisterGpio4ctrlFieldInoverEnumInvert invert the peri input
	RegisterGpio4ctrlFieldInoverEnumInvert RegisterGpio4ctrlFieldInoverEnumType = 0x1

	// RegisterGpio4ctrlFieldInoverEnumLow drive peri input low
	RegisterGpio4ctrlFieldInoverEnumLow RegisterGpio4ctrlFieldInoverEnumType = 0x2

	// RegisterGpio4ctrlFieldInoverEnumHigh drive peri input high
	RegisterGpio4ctrlFieldInoverEnumHigh RegisterGpio4ctrlFieldInoverEnumType = 0x3

	RegisterGpio4ctrlFieldInoverShift = 16
	RegisterGpio4ctrlFieldInoverMask  = 0x30000
)

func (r *RegisterGpio4ctrlType) GetInover() RegisterGpio4ctrlFieldInoverEnumType {
	return RegisterGpio4ctrlFieldInoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio4ctrlFieldInoverMask) >> RegisterGpio4ctrlFieldInoverShift)
}

func (r *RegisterGpio4ctrlType) SetInover(value RegisterGpio4ctrlFieldInoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio4ctrlFieldInoverMask)|(uint32(value)<<RegisterGpio4ctrlFieldInoverShift))
}

type RegisterGpio4ctrlFieldIrqoverEnumType uint8

const (
	// RegisterGpio4ctrlFieldIrqoverEnumNormal don't invert the interrupt
	RegisterGpio4ctrlFieldIrqoverEnumNormal RegisterGpio4ctrlFieldIrqoverEnumType = 0x0

	// RegisterGpio4ctrlFieldIrqoverEnumInvert invert the interrupt
	RegisterGpio4ctrlFieldIrqoverEnumInvert RegisterGpio4ctrlFieldIrqoverEnumType = 0x1

	// RegisterGpio4ctrlFieldIrqoverEnumLow drive interrupt low
	RegisterGpio4ctrlFieldIrqoverEnumLow RegisterGpio4ctrlFieldIrqoverEnumType = 0x2

	// RegisterGpio4ctrlFieldIrqoverEnumHigh drive interrupt high
	RegisterGpio4ctrlFieldIrqoverEnumHigh RegisterGpio4ctrlFieldIrqoverEnumType = 0x3

	RegisterGpio4ctrlFieldIrqoverShift = 28
	RegisterGpio4ctrlFieldIrqoverMask  = 0x30000000
)

func (r *RegisterGpio4ctrlType) GetIrqover() RegisterGpio4ctrlFieldIrqoverEnumType {
	return RegisterGpio4ctrlFieldIrqoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio4ctrlFieldIrqoverMask) >> RegisterGpio4ctrlFieldIrqoverShift)
}

func (r *RegisterGpio4ctrlType) SetIrqover(value RegisterGpio4ctrlFieldIrqoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio4ctrlFieldIrqoverMask)|(uint32(value)<<RegisterGpio4ctrlFieldIrqoverShift))
}

// RegisterGpio5statusType GPIO status
type RegisterGpio5statusType uint32

func (r *RegisterGpio5statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio5statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio5statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio5statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio5statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio5statusFieldOutfromperiShift = 8
	RegisterGpio5statusFieldOutfromperiMask  = 0x100
)

// GetOutfromperi output signal from selected peripheral, before register override is applied
func (r *RegisterGpio5statusType) GetOutfromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio5statusFieldOutfromperiMask) != 0
}

const (
	RegisterGpio5statusFieldOuttopadShift = 9
	RegisterGpio5statusFieldOuttopadMask  = 0x200
)

// GetOuttopad output signal to pad after register override is applied
func (r *RegisterGpio5statusType) GetOuttopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio5statusFieldOuttopadMask) != 0
}

const (
	RegisterGpio5statusFieldOefromperiShift = 12
	RegisterGpio5statusFieldOefromperiMask  = 0x1000
)

// GetOefromperi output enable from selected peripheral, before register override is applied
func (r *RegisterGpio5statusType) GetOefromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio5statusFieldOefromperiMask) != 0
}

const (
	RegisterGpio5statusFieldOetopadShift = 13
	RegisterGpio5statusFieldOetopadMask  = 0x2000
)

// GetOetopad output enable to pad after register override is applied
func (r *RegisterGpio5statusType) GetOetopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio5statusFieldOetopadMask) != 0
}

const (
	RegisterGpio5statusFieldInfrompadShift = 17
	RegisterGpio5statusFieldInfrompadMask  = 0x20000
)

// GetInfrompad input signal from pad, before override is applied
func (r *RegisterGpio5statusType) GetInfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio5statusFieldInfrompadMask) != 0
}

const (
	RegisterGpio5statusFieldIntoperiShift = 19
	RegisterGpio5statusFieldIntoperiMask  = 0x80000
)

// GetIntoperi input signal to peripheral, after override is applied
func (r *RegisterGpio5statusType) GetIntoperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio5statusFieldIntoperiMask) != 0
}

const (
	RegisterGpio5statusFieldIrqfrompadShift = 24
	RegisterGpio5statusFieldIrqfrompadMask  = 0x1000000
)

// GetIrqfrompad interrupt from pad before override is applied
func (r *RegisterGpio5statusType) GetIrqfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio5statusFieldIrqfrompadMask) != 0
}

const (
	RegisterGpio5statusFieldIrqtoprocShift = 26
	RegisterGpio5statusFieldIrqtoprocMask  = 0x4000000
)

// GetIrqtoproc interrupt to processors, after override is applied
func (r *RegisterGpio5statusType) GetIrqtoproc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio5statusFieldIrqtoprocMask) != 0
}

// RegisterGpio5ctrlType GPIO control including function select and overrides.
type RegisterGpio5ctrlType uint32

func (r *RegisterGpio5ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio5ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio5ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio5ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio5ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpio5ctrlFieldFuncselEnumType uint8

const (
	RegisterGpio5ctrlFieldFuncselEnumSpi0_ss_n          RegisterGpio5ctrlFieldFuncselEnumType = 0x1
	RegisterGpio5ctrlFieldFuncselEnumUart1_rx           RegisterGpio5ctrlFieldFuncselEnumType = 0x2
	RegisterGpio5ctrlFieldFuncselEnumI2c0_scl           RegisterGpio5ctrlFieldFuncselEnumType = 0x3
	RegisterGpio5ctrlFieldFuncselEnumPwm_b_2            RegisterGpio5ctrlFieldFuncselEnumType = 0x4
	RegisterGpio5ctrlFieldFuncselEnumSio_5              RegisterGpio5ctrlFieldFuncselEnumType = 0x5
	RegisterGpio5ctrlFieldFuncselEnumPio0_5             RegisterGpio5ctrlFieldFuncselEnumType = 0x6
	RegisterGpio5ctrlFieldFuncselEnumPio1_5             RegisterGpio5ctrlFieldFuncselEnumType = 0x7
	RegisterGpio5ctrlFieldFuncselEnumUsb_muxing_vbus_en RegisterGpio5ctrlFieldFuncselEnumType = 0x9
	RegisterGpio5ctrlFieldFuncselEnumNull               RegisterGpio5ctrlFieldFuncselEnumType = 0x1f

	RegisterGpio5ctrlFieldFuncselShift = 0
	RegisterGpio5ctrlFieldFuncselMask  = 0x1f
)

// GetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio5ctrlType) GetFuncsel() RegisterGpio5ctrlFieldFuncselEnumType {
	return RegisterGpio5ctrlFieldFuncselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio5ctrlFieldFuncselMask) >> RegisterGpio5ctrlFieldFuncselShift)
}

// SetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio5ctrlType) SetFuncsel(value RegisterGpio5ctrlFieldFuncselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio5ctrlFieldFuncselMask)|(uint32(value)<<RegisterGpio5ctrlFieldFuncselShift))
}

type RegisterGpio5ctrlFieldOutoverEnumType uint8

const (
	// RegisterGpio5ctrlFieldOutoverEnumNormal drive output from peripheral signal selected by funcsel
	RegisterGpio5ctrlFieldOutoverEnumNormal RegisterGpio5ctrlFieldOutoverEnumType = 0x0

	// RegisterGpio5ctrlFieldOutoverEnumInvert drive output from inverse of peripheral signal selected by funcsel
	RegisterGpio5ctrlFieldOutoverEnumInvert RegisterGpio5ctrlFieldOutoverEnumType = 0x1

	// RegisterGpio5ctrlFieldOutoverEnumLow drive output low
	RegisterGpio5ctrlFieldOutoverEnumLow RegisterGpio5ctrlFieldOutoverEnumType = 0x2

	// RegisterGpio5ctrlFieldOutoverEnumHigh drive output high
	RegisterGpio5ctrlFieldOutoverEnumHigh RegisterGpio5ctrlFieldOutoverEnumType = 0x3

	RegisterGpio5ctrlFieldOutoverShift = 8
	RegisterGpio5ctrlFieldOutoverMask  = 0x300
)

func (r *RegisterGpio5ctrlType) GetOutover() RegisterGpio5ctrlFieldOutoverEnumType {
	return RegisterGpio5ctrlFieldOutoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio5ctrlFieldOutoverMask) >> RegisterGpio5ctrlFieldOutoverShift)
}

func (r *RegisterGpio5ctrlType) SetOutover(value RegisterGpio5ctrlFieldOutoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio5ctrlFieldOutoverMask)|(uint32(value)<<RegisterGpio5ctrlFieldOutoverShift))
}

type RegisterGpio5ctrlFieldOeoverEnumType uint8

const (
	// RegisterGpio5ctrlFieldOeoverEnumNormal drive output enable from peripheral signal selected by funcsel
	RegisterGpio5ctrlFieldOeoverEnumNormal RegisterGpio5ctrlFieldOeoverEnumType = 0x0

	// RegisterGpio5ctrlFieldOeoverEnumInvert drive output enable from inverse of peripheral signal selected by funcsel
	RegisterGpio5ctrlFieldOeoverEnumInvert RegisterGpio5ctrlFieldOeoverEnumType = 0x1

	// RegisterGpio5ctrlFieldOeoverEnumDisable disable output
	RegisterGpio5ctrlFieldOeoverEnumDisable RegisterGpio5ctrlFieldOeoverEnumType = 0x2

	// RegisterGpio5ctrlFieldOeoverEnumEnable enable output
	RegisterGpio5ctrlFieldOeoverEnumEnable RegisterGpio5ctrlFieldOeoverEnumType = 0x3

	RegisterGpio5ctrlFieldOeoverShift = 12
	RegisterGpio5ctrlFieldOeoverMask  = 0x3000
)

func (r *RegisterGpio5ctrlType) GetOeover() RegisterGpio5ctrlFieldOeoverEnumType {
	return RegisterGpio5ctrlFieldOeoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio5ctrlFieldOeoverMask) >> RegisterGpio5ctrlFieldOeoverShift)
}

func (r *RegisterGpio5ctrlType) SetOeover(value RegisterGpio5ctrlFieldOeoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio5ctrlFieldOeoverMask)|(uint32(value)<<RegisterGpio5ctrlFieldOeoverShift))
}

type RegisterGpio5ctrlFieldInoverEnumType uint8

const (
	// RegisterGpio5ctrlFieldInoverEnumNormal don't invert the peri input
	RegisterGpio5ctrlFieldInoverEnumNormal RegisterGpio5ctrlFieldInoverEnumType = 0x0

	// RegisterGpio5ctrlFieldInoverEnumInvert invert the peri input
	RegisterGpio5ctrlFieldInoverEnumInvert RegisterGpio5ctrlFieldInoverEnumType = 0x1

	// RegisterGpio5ctrlFieldInoverEnumLow drive peri input low
	RegisterGpio5ctrlFieldInoverEnumLow RegisterGpio5ctrlFieldInoverEnumType = 0x2

	// RegisterGpio5ctrlFieldInoverEnumHigh drive peri input high
	RegisterGpio5ctrlFieldInoverEnumHigh RegisterGpio5ctrlFieldInoverEnumType = 0x3

	RegisterGpio5ctrlFieldInoverShift = 16
	RegisterGpio5ctrlFieldInoverMask  = 0x30000
)

func (r *RegisterGpio5ctrlType) GetInover() RegisterGpio5ctrlFieldInoverEnumType {
	return RegisterGpio5ctrlFieldInoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio5ctrlFieldInoverMask) >> RegisterGpio5ctrlFieldInoverShift)
}

func (r *RegisterGpio5ctrlType) SetInover(value RegisterGpio5ctrlFieldInoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio5ctrlFieldInoverMask)|(uint32(value)<<RegisterGpio5ctrlFieldInoverShift))
}

type RegisterGpio5ctrlFieldIrqoverEnumType uint8

const (
	// RegisterGpio5ctrlFieldIrqoverEnumNormal don't invert the interrupt
	RegisterGpio5ctrlFieldIrqoverEnumNormal RegisterGpio5ctrlFieldIrqoverEnumType = 0x0

	// RegisterGpio5ctrlFieldIrqoverEnumInvert invert the interrupt
	RegisterGpio5ctrlFieldIrqoverEnumInvert RegisterGpio5ctrlFieldIrqoverEnumType = 0x1

	// RegisterGpio5ctrlFieldIrqoverEnumLow drive interrupt low
	RegisterGpio5ctrlFieldIrqoverEnumLow RegisterGpio5ctrlFieldIrqoverEnumType = 0x2

	// RegisterGpio5ctrlFieldIrqoverEnumHigh drive interrupt high
	RegisterGpio5ctrlFieldIrqoverEnumHigh RegisterGpio5ctrlFieldIrqoverEnumType = 0x3

	RegisterGpio5ctrlFieldIrqoverShift = 28
	RegisterGpio5ctrlFieldIrqoverMask  = 0x30000000
)

func (r *RegisterGpio5ctrlType) GetIrqover() RegisterGpio5ctrlFieldIrqoverEnumType {
	return RegisterGpio5ctrlFieldIrqoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio5ctrlFieldIrqoverMask) >> RegisterGpio5ctrlFieldIrqoverShift)
}

func (r *RegisterGpio5ctrlType) SetIrqover(value RegisterGpio5ctrlFieldIrqoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio5ctrlFieldIrqoverMask)|(uint32(value)<<RegisterGpio5ctrlFieldIrqoverShift))
}

// RegisterGpio6statusType GPIO status
type RegisterGpio6statusType uint32

func (r *RegisterGpio6statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio6statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio6statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio6statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio6statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio6statusFieldOutfromperiShift = 8
	RegisterGpio6statusFieldOutfromperiMask  = 0x100
)

// GetOutfromperi output signal from selected peripheral, before register override is applied
func (r *RegisterGpio6statusType) GetOutfromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio6statusFieldOutfromperiMask) != 0
}

const (
	RegisterGpio6statusFieldOuttopadShift = 9
	RegisterGpio6statusFieldOuttopadMask  = 0x200
)

// GetOuttopad output signal to pad after register override is applied
func (r *RegisterGpio6statusType) GetOuttopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio6statusFieldOuttopadMask) != 0
}

const (
	RegisterGpio6statusFieldOefromperiShift = 12
	RegisterGpio6statusFieldOefromperiMask  = 0x1000
)

// GetOefromperi output enable from selected peripheral, before register override is applied
func (r *RegisterGpio6statusType) GetOefromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio6statusFieldOefromperiMask) != 0
}

const (
	RegisterGpio6statusFieldOetopadShift = 13
	RegisterGpio6statusFieldOetopadMask  = 0x2000
)

// GetOetopad output enable to pad after register override is applied
func (r *RegisterGpio6statusType) GetOetopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio6statusFieldOetopadMask) != 0
}

const (
	RegisterGpio6statusFieldInfrompadShift = 17
	RegisterGpio6statusFieldInfrompadMask  = 0x20000
)

// GetInfrompad input signal from pad, before override is applied
func (r *RegisterGpio6statusType) GetInfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio6statusFieldInfrompadMask) != 0
}

const (
	RegisterGpio6statusFieldIntoperiShift = 19
	RegisterGpio6statusFieldIntoperiMask  = 0x80000
)

// GetIntoperi input signal to peripheral, after override is applied
func (r *RegisterGpio6statusType) GetIntoperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio6statusFieldIntoperiMask) != 0
}

const (
	RegisterGpio6statusFieldIrqfrompadShift = 24
	RegisterGpio6statusFieldIrqfrompadMask  = 0x1000000
)

// GetIrqfrompad interrupt from pad before override is applied
func (r *RegisterGpio6statusType) GetIrqfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio6statusFieldIrqfrompadMask) != 0
}

const (
	RegisterGpio6statusFieldIrqtoprocShift = 26
	RegisterGpio6statusFieldIrqtoprocMask  = 0x4000000
)

// GetIrqtoproc interrupt to processors, after override is applied
func (r *RegisterGpio6statusType) GetIrqtoproc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio6statusFieldIrqtoprocMask) != 0
}

// RegisterGpio6ctrlType GPIO control including function select and overrides.
type RegisterGpio6ctrlType uint32

func (r *RegisterGpio6ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio6ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio6ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio6ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio6ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpio6ctrlFieldFuncselEnumType uint8

const (
	RegisterGpio6ctrlFieldFuncselEnumSpi0_sclk                  RegisterGpio6ctrlFieldFuncselEnumType = 0x1
	RegisterGpio6ctrlFieldFuncselEnumUart1_cts                  RegisterGpio6ctrlFieldFuncselEnumType = 0x2
	RegisterGpio6ctrlFieldFuncselEnumI2c1_sda                   RegisterGpio6ctrlFieldFuncselEnumType = 0x3
	RegisterGpio6ctrlFieldFuncselEnumPwm_a_3                    RegisterGpio6ctrlFieldFuncselEnumType = 0x4
	RegisterGpio6ctrlFieldFuncselEnumSio_6                      RegisterGpio6ctrlFieldFuncselEnumType = 0x5
	RegisterGpio6ctrlFieldFuncselEnumPio0_6                     RegisterGpio6ctrlFieldFuncselEnumType = 0x6
	RegisterGpio6ctrlFieldFuncselEnumPio1_6                     RegisterGpio6ctrlFieldFuncselEnumType = 0x7
	RegisterGpio6ctrlFieldFuncselEnumUsb_muxing_extphy_softcon  RegisterGpio6ctrlFieldFuncselEnumType = 0x8
	RegisterGpio6ctrlFieldFuncselEnumUsb_muxing_overcurr_detect RegisterGpio6ctrlFieldFuncselEnumType = 0x9
	RegisterGpio6ctrlFieldFuncselEnumNull                       RegisterGpio6ctrlFieldFuncselEnumType = 0x1f

	RegisterGpio6ctrlFieldFuncselShift = 0
	RegisterGpio6ctrlFieldFuncselMask  = 0x1f
)

// GetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio6ctrlType) GetFuncsel() RegisterGpio6ctrlFieldFuncselEnumType {
	return RegisterGpio6ctrlFieldFuncselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio6ctrlFieldFuncselMask) >> RegisterGpio6ctrlFieldFuncselShift)
}

// SetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio6ctrlType) SetFuncsel(value RegisterGpio6ctrlFieldFuncselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio6ctrlFieldFuncselMask)|(uint32(value)<<RegisterGpio6ctrlFieldFuncselShift))
}

type RegisterGpio6ctrlFieldOutoverEnumType uint8

const (
	// RegisterGpio6ctrlFieldOutoverEnumNormal drive output from peripheral signal selected by funcsel
	RegisterGpio6ctrlFieldOutoverEnumNormal RegisterGpio6ctrlFieldOutoverEnumType = 0x0

	// RegisterGpio6ctrlFieldOutoverEnumInvert drive output from inverse of peripheral signal selected by funcsel
	RegisterGpio6ctrlFieldOutoverEnumInvert RegisterGpio6ctrlFieldOutoverEnumType = 0x1

	// RegisterGpio6ctrlFieldOutoverEnumLow drive output low
	RegisterGpio6ctrlFieldOutoverEnumLow RegisterGpio6ctrlFieldOutoverEnumType = 0x2

	// RegisterGpio6ctrlFieldOutoverEnumHigh drive output high
	RegisterGpio6ctrlFieldOutoverEnumHigh RegisterGpio6ctrlFieldOutoverEnumType = 0x3

	RegisterGpio6ctrlFieldOutoverShift = 8
	RegisterGpio6ctrlFieldOutoverMask  = 0x300
)

func (r *RegisterGpio6ctrlType) GetOutover() RegisterGpio6ctrlFieldOutoverEnumType {
	return RegisterGpio6ctrlFieldOutoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio6ctrlFieldOutoverMask) >> RegisterGpio6ctrlFieldOutoverShift)
}

func (r *RegisterGpio6ctrlType) SetOutover(value RegisterGpio6ctrlFieldOutoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio6ctrlFieldOutoverMask)|(uint32(value)<<RegisterGpio6ctrlFieldOutoverShift))
}

type RegisterGpio6ctrlFieldOeoverEnumType uint8

const (
	// RegisterGpio6ctrlFieldOeoverEnumNormal drive output enable from peripheral signal selected by funcsel
	RegisterGpio6ctrlFieldOeoverEnumNormal RegisterGpio6ctrlFieldOeoverEnumType = 0x0

	// RegisterGpio6ctrlFieldOeoverEnumInvert drive output enable from inverse of peripheral signal selected by funcsel
	RegisterGpio6ctrlFieldOeoverEnumInvert RegisterGpio6ctrlFieldOeoverEnumType = 0x1

	// RegisterGpio6ctrlFieldOeoverEnumDisable disable output
	RegisterGpio6ctrlFieldOeoverEnumDisable RegisterGpio6ctrlFieldOeoverEnumType = 0x2

	// RegisterGpio6ctrlFieldOeoverEnumEnable enable output
	RegisterGpio6ctrlFieldOeoverEnumEnable RegisterGpio6ctrlFieldOeoverEnumType = 0x3

	RegisterGpio6ctrlFieldOeoverShift = 12
	RegisterGpio6ctrlFieldOeoverMask  = 0x3000
)

func (r *RegisterGpio6ctrlType) GetOeover() RegisterGpio6ctrlFieldOeoverEnumType {
	return RegisterGpio6ctrlFieldOeoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio6ctrlFieldOeoverMask) >> RegisterGpio6ctrlFieldOeoverShift)
}

func (r *RegisterGpio6ctrlType) SetOeover(value RegisterGpio6ctrlFieldOeoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio6ctrlFieldOeoverMask)|(uint32(value)<<RegisterGpio6ctrlFieldOeoverShift))
}

type RegisterGpio6ctrlFieldInoverEnumType uint8

const (
	// RegisterGpio6ctrlFieldInoverEnumNormal don't invert the peri input
	RegisterGpio6ctrlFieldInoverEnumNormal RegisterGpio6ctrlFieldInoverEnumType = 0x0

	// RegisterGpio6ctrlFieldInoverEnumInvert invert the peri input
	RegisterGpio6ctrlFieldInoverEnumInvert RegisterGpio6ctrlFieldInoverEnumType = 0x1

	// RegisterGpio6ctrlFieldInoverEnumLow drive peri input low
	RegisterGpio6ctrlFieldInoverEnumLow RegisterGpio6ctrlFieldInoverEnumType = 0x2

	// RegisterGpio6ctrlFieldInoverEnumHigh drive peri input high
	RegisterGpio6ctrlFieldInoverEnumHigh RegisterGpio6ctrlFieldInoverEnumType = 0x3

	RegisterGpio6ctrlFieldInoverShift = 16
	RegisterGpio6ctrlFieldInoverMask  = 0x30000
)

func (r *RegisterGpio6ctrlType) GetInover() RegisterGpio6ctrlFieldInoverEnumType {
	return RegisterGpio6ctrlFieldInoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio6ctrlFieldInoverMask) >> RegisterGpio6ctrlFieldInoverShift)
}

func (r *RegisterGpio6ctrlType) SetInover(value RegisterGpio6ctrlFieldInoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio6ctrlFieldInoverMask)|(uint32(value)<<RegisterGpio6ctrlFieldInoverShift))
}

type RegisterGpio6ctrlFieldIrqoverEnumType uint8

const (
	// RegisterGpio6ctrlFieldIrqoverEnumNormal don't invert the interrupt
	RegisterGpio6ctrlFieldIrqoverEnumNormal RegisterGpio6ctrlFieldIrqoverEnumType = 0x0

	// RegisterGpio6ctrlFieldIrqoverEnumInvert invert the interrupt
	RegisterGpio6ctrlFieldIrqoverEnumInvert RegisterGpio6ctrlFieldIrqoverEnumType = 0x1

	// RegisterGpio6ctrlFieldIrqoverEnumLow drive interrupt low
	RegisterGpio6ctrlFieldIrqoverEnumLow RegisterGpio6ctrlFieldIrqoverEnumType = 0x2

	// RegisterGpio6ctrlFieldIrqoverEnumHigh drive interrupt high
	RegisterGpio6ctrlFieldIrqoverEnumHigh RegisterGpio6ctrlFieldIrqoverEnumType = 0x3

	RegisterGpio6ctrlFieldIrqoverShift = 28
	RegisterGpio6ctrlFieldIrqoverMask  = 0x30000000
)

func (r *RegisterGpio6ctrlType) GetIrqover() RegisterGpio6ctrlFieldIrqoverEnumType {
	return RegisterGpio6ctrlFieldIrqoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio6ctrlFieldIrqoverMask) >> RegisterGpio6ctrlFieldIrqoverShift)
}

func (r *RegisterGpio6ctrlType) SetIrqover(value RegisterGpio6ctrlFieldIrqoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio6ctrlFieldIrqoverMask)|(uint32(value)<<RegisterGpio6ctrlFieldIrqoverShift))
}

// RegisterGpio7statusType GPIO status
type RegisterGpio7statusType uint32

func (r *RegisterGpio7statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio7statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio7statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio7statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio7statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio7statusFieldOutfromperiShift = 8
	RegisterGpio7statusFieldOutfromperiMask  = 0x100
)

// GetOutfromperi output signal from selected peripheral, before register override is applied
func (r *RegisterGpio7statusType) GetOutfromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio7statusFieldOutfromperiMask) != 0
}

const (
	RegisterGpio7statusFieldOuttopadShift = 9
	RegisterGpio7statusFieldOuttopadMask  = 0x200
)

// GetOuttopad output signal to pad after register override is applied
func (r *RegisterGpio7statusType) GetOuttopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio7statusFieldOuttopadMask) != 0
}

const (
	RegisterGpio7statusFieldOefromperiShift = 12
	RegisterGpio7statusFieldOefromperiMask  = 0x1000
)

// GetOefromperi output enable from selected peripheral, before register override is applied
func (r *RegisterGpio7statusType) GetOefromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio7statusFieldOefromperiMask) != 0
}

const (
	RegisterGpio7statusFieldOetopadShift = 13
	RegisterGpio7statusFieldOetopadMask  = 0x2000
)

// GetOetopad output enable to pad after register override is applied
func (r *RegisterGpio7statusType) GetOetopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio7statusFieldOetopadMask) != 0
}

const (
	RegisterGpio7statusFieldInfrompadShift = 17
	RegisterGpio7statusFieldInfrompadMask  = 0x20000
)

// GetInfrompad input signal from pad, before override is applied
func (r *RegisterGpio7statusType) GetInfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio7statusFieldInfrompadMask) != 0
}

const (
	RegisterGpio7statusFieldIntoperiShift = 19
	RegisterGpio7statusFieldIntoperiMask  = 0x80000
)

// GetIntoperi input signal to peripheral, after override is applied
func (r *RegisterGpio7statusType) GetIntoperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio7statusFieldIntoperiMask) != 0
}

const (
	RegisterGpio7statusFieldIrqfrompadShift = 24
	RegisterGpio7statusFieldIrqfrompadMask  = 0x1000000
)

// GetIrqfrompad interrupt from pad before override is applied
func (r *RegisterGpio7statusType) GetIrqfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio7statusFieldIrqfrompadMask) != 0
}

const (
	RegisterGpio7statusFieldIrqtoprocShift = 26
	RegisterGpio7statusFieldIrqtoprocMask  = 0x4000000
)

// GetIrqtoproc interrupt to processors, after override is applied
func (r *RegisterGpio7statusType) GetIrqtoproc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio7statusFieldIrqtoprocMask) != 0
}

// RegisterGpio7ctrlType GPIO control including function select and overrides.
type RegisterGpio7ctrlType uint32

func (r *RegisterGpio7ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio7ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio7ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio7ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio7ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpio7ctrlFieldFuncselEnumType uint8

const (
	RegisterGpio7ctrlFieldFuncselEnumSpi0_tx                RegisterGpio7ctrlFieldFuncselEnumType = 0x1
	RegisterGpio7ctrlFieldFuncselEnumUart1_rts              RegisterGpio7ctrlFieldFuncselEnumType = 0x2
	RegisterGpio7ctrlFieldFuncselEnumI2c1_scl               RegisterGpio7ctrlFieldFuncselEnumType = 0x3
	RegisterGpio7ctrlFieldFuncselEnumPwm_b_3                RegisterGpio7ctrlFieldFuncselEnumType = 0x4
	RegisterGpio7ctrlFieldFuncselEnumSio_7                  RegisterGpio7ctrlFieldFuncselEnumType = 0x5
	RegisterGpio7ctrlFieldFuncselEnumPio0_7                 RegisterGpio7ctrlFieldFuncselEnumType = 0x6
	RegisterGpio7ctrlFieldFuncselEnumPio1_7                 RegisterGpio7ctrlFieldFuncselEnumType = 0x7
	RegisterGpio7ctrlFieldFuncselEnumUsb_muxing_extphy_oe_n RegisterGpio7ctrlFieldFuncselEnumType = 0x8
	RegisterGpio7ctrlFieldFuncselEnumUsb_muxing_vbus_detect RegisterGpio7ctrlFieldFuncselEnumType = 0x9
	RegisterGpio7ctrlFieldFuncselEnumNull                   RegisterGpio7ctrlFieldFuncselEnumType = 0x1f

	RegisterGpio7ctrlFieldFuncselShift = 0
	RegisterGpio7ctrlFieldFuncselMask  = 0x1f
)

// GetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio7ctrlType) GetFuncsel() RegisterGpio7ctrlFieldFuncselEnumType {
	return RegisterGpio7ctrlFieldFuncselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio7ctrlFieldFuncselMask) >> RegisterGpio7ctrlFieldFuncselShift)
}

// SetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio7ctrlType) SetFuncsel(value RegisterGpio7ctrlFieldFuncselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio7ctrlFieldFuncselMask)|(uint32(value)<<RegisterGpio7ctrlFieldFuncselShift))
}

type RegisterGpio7ctrlFieldOutoverEnumType uint8

const (
	// RegisterGpio7ctrlFieldOutoverEnumNormal drive output from peripheral signal selected by funcsel
	RegisterGpio7ctrlFieldOutoverEnumNormal RegisterGpio7ctrlFieldOutoverEnumType = 0x0

	// RegisterGpio7ctrlFieldOutoverEnumInvert drive output from inverse of peripheral signal selected by funcsel
	RegisterGpio7ctrlFieldOutoverEnumInvert RegisterGpio7ctrlFieldOutoverEnumType = 0x1

	// RegisterGpio7ctrlFieldOutoverEnumLow drive output low
	RegisterGpio7ctrlFieldOutoverEnumLow RegisterGpio7ctrlFieldOutoverEnumType = 0x2

	// RegisterGpio7ctrlFieldOutoverEnumHigh drive output high
	RegisterGpio7ctrlFieldOutoverEnumHigh RegisterGpio7ctrlFieldOutoverEnumType = 0x3

	RegisterGpio7ctrlFieldOutoverShift = 8
	RegisterGpio7ctrlFieldOutoverMask  = 0x300
)

func (r *RegisterGpio7ctrlType) GetOutover() RegisterGpio7ctrlFieldOutoverEnumType {
	return RegisterGpio7ctrlFieldOutoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio7ctrlFieldOutoverMask) >> RegisterGpio7ctrlFieldOutoverShift)
}

func (r *RegisterGpio7ctrlType) SetOutover(value RegisterGpio7ctrlFieldOutoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio7ctrlFieldOutoverMask)|(uint32(value)<<RegisterGpio7ctrlFieldOutoverShift))
}

type RegisterGpio7ctrlFieldOeoverEnumType uint8

const (
	// RegisterGpio7ctrlFieldOeoverEnumNormal drive output enable from peripheral signal selected by funcsel
	RegisterGpio7ctrlFieldOeoverEnumNormal RegisterGpio7ctrlFieldOeoverEnumType = 0x0

	// RegisterGpio7ctrlFieldOeoverEnumInvert drive output enable from inverse of peripheral signal selected by funcsel
	RegisterGpio7ctrlFieldOeoverEnumInvert RegisterGpio7ctrlFieldOeoverEnumType = 0x1

	// RegisterGpio7ctrlFieldOeoverEnumDisable disable output
	RegisterGpio7ctrlFieldOeoverEnumDisable RegisterGpio7ctrlFieldOeoverEnumType = 0x2

	// RegisterGpio7ctrlFieldOeoverEnumEnable enable output
	RegisterGpio7ctrlFieldOeoverEnumEnable RegisterGpio7ctrlFieldOeoverEnumType = 0x3

	RegisterGpio7ctrlFieldOeoverShift = 12
	RegisterGpio7ctrlFieldOeoverMask  = 0x3000
)

func (r *RegisterGpio7ctrlType) GetOeover() RegisterGpio7ctrlFieldOeoverEnumType {
	return RegisterGpio7ctrlFieldOeoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio7ctrlFieldOeoverMask) >> RegisterGpio7ctrlFieldOeoverShift)
}

func (r *RegisterGpio7ctrlType) SetOeover(value RegisterGpio7ctrlFieldOeoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio7ctrlFieldOeoverMask)|(uint32(value)<<RegisterGpio7ctrlFieldOeoverShift))
}

type RegisterGpio7ctrlFieldInoverEnumType uint8

const (
	// RegisterGpio7ctrlFieldInoverEnumNormal don't invert the peri input
	RegisterGpio7ctrlFieldInoverEnumNormal RegisterGpio7ctrlFieldInoverEnumType = 0x0

	// RegisterGpio7ctrlFieldInoverEnumInvert invert the peri input
	RegisterGpio7ctrlFieldInoverEnumInvert RegisterGpio7ctrlFieldInoverEnumType = 0x1

	// RegisterGpio7ctrlFieldInoverEnumLow drive peri input low
	RegisterGpio7ctrlFieldInoverEnumLow RegisterGpio7ctrlFieldInoverEnumType = 0x2

	// RegisterGpio7ctrlFieldInoverEnumHigh drive peri input high
	RegisterGpio7ctrlFieldInoverEnumHigh RegisterGpio7ctrlFieldInoverEnumType = 0x3

	RegisterGpio7ctrlFieldInoverShift = 16
	RegisterGpio7ctrlFieldInoverMask  = 0x30000
)

func (r *RegisterGpio7ctrlType) GetInover() RegisterGpio7ctrlFieldInoverEnumType {
	return RegisterGpio7ctrlFieldInoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio7ctrlFieldInoverMask) >> RegisterGpio7ctrlFieldInoverShift)
}

func (r *RegisterGpio7ctrlType) SetInover(value RegisterGpio7ctrlFieldInoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio7ctrlFieldInoverMask)|(uint32(value)<<RegisterGpio7ctrlFieldInoverShift))
}

type RegisterGpio7ctrlFieldIrqoverEnumType uint8

const (
	// RegisterGpio7ctrlFieldIrqoverEnumNormal don't invert the interrupt
	RegisterGpio7ctrlFieldIrqoverEnumNormal RegisterGpio7ctrlFieldIrqoverEnumType = 0x0

	// RegisterGpio7ctrlFieldIrqoverEnumInvert invert the interrupt
	RegisterGpio7ctrlFieldIrqoverEnumInvert RegisterGpio7ctrlFieldIrqoverEnumType = 0x1

	// RegisterGpio7ctrlFieldIrqoverEnumLow drive interrupt low
	RegisterGpio7ctrlFieldIrqoverEnumLow RegisterGpio7ctrlFieldIrqoverEnumType = 0x2

	// RegisterGpio7ctrlFieldIrqoverEnumHigh drive interrupt high
	RegisterGpio7ctrlFieldIrqoverEnumHigh RegisterGpio7ctrlFieldIrqoverEnumType = 0x3

	RegisterGpio7ctrlFieldIrqoverShift = 28
	RegisterGpio7ctrlFieldIrqoverMask  = 0x30000000
)

func (r *RegisterGpio7ctrlType) GetIrqover() RegisterGpio7ctrlFieldIrqoverEnumType {
	return RegisterGpio7ctrlFieldIrqoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio7ctrlFieldIrqoverMask) >> RegisterGpio7ctrlFieldIrqoverShift)
}

func (r *RegisterGpio7ctrlType) SetIrqover(value RegisterGpio7ctrlFieldIrqoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio7ctrlFieldIrqoverMask)|(uint32(value)<<RegisterGpio7ctrlFieldIrqoverShift))
}

// RegisterGpio8statusType GPIO status
type RegisterGpio8statusType uint32

func (r *RegisterGpio8statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio8statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio8statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio8statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio8statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio8statusFieldOutfromperiShift = 8
	RegisterGpio8statusFieldOutfromperiMask  = 0x100
)

// GetOutfromperi output signal from selected peripheral, before register override is applied
func (r *RegisterGpio8statusType) GetOutfromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio8statusFieldOutfromperiMask) != 0
}

const (
	RegisterGpio8statusFieldOuttopadShift = 9
	RegisterGpio8statusFieldOuttopadMask  = 0x200
)

// GetOuttopad output signal to pad after register override is applied
func (r *RegisterGpio8statusType) GetOuttopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio8statusFieldOuttopadMask) != 0
}

const (
	RegisterGpio8statusFieldOefromperiShift = 12
	RegisterGpio8statusFieldOefromperiMask  = 0x1000
)

// GetOefromperi output enable from selected peripheral, before register override is applied
func (r *RegisterGpio8statusType) GetOefromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio8statusFieldOefromperiMask) != 0
}

const (
	RegisterGpio8statusFieldOetopadShift = 13
	RegisterGpio8statusFieldOetopadMask  = 0x2000
)

// GetOetopad output enable to pad after register override is applied
func (r *RegisterGpio8statusType) GetOetopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio8statusFieldOetopadMask) != 0
}

const (
	RegisterGpio8statusFieldInfrompadShift = 17
	RegisterGpio8statusFieldInfrompadMask  = 0x20000
)

// GetInfrompad input signal from pad, before override is applied
func (r *RegisterGpio8statusType) GetInfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio8statusFieldInfrompadMask) != 0
}

const (
	RegisterGpio8statusFieldIntoperiShift = 19
	RegisterGpio8statusFieldIntoperiMask  = 0x80000
)

// GetIntoperi input signal to peripheral, after override is applied
func (r *RegisterGpio8statusType) GetIntoperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio8statusFieldIntoperiMask) != 0
}

const (
	RegisterGpio8statusFieldIrqfrompadShift = 24
	RegisterGpio8statusFieldIrqfrompadMask  = 0x1000000
)

// GetIrqfrompad interrupt from pad before override is applied
func (r *RegisterGpio8statusType) GetIrqfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio8statusFieldIrqfrompadMask) != 0
}

const (
	RegisterGpio8statusFieldIrqtoprocShift = 26
	RegisterGpio8statusFieldIrqtoprocMask  = 0x4000000
)

// GetIrqtoproc interrupt to processors, after override is applied
func (r *RegisterGpio8statusType) GetIrqtoproc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio8statusFieldIrqtoprocMask) != 0
}

// RegisterGpio8ctrlType GPIO control including function select and overrides.
type RegisterGpio8ctrlType uint32

func (r *RegisterGpio8ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio8ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio8ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio8ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio8ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpio8ctrlFieldFuncselEnumType uint8

const (
	RegisterGpio8ctrlFieldFuncselEnumSpi1_rx               RegisterGpio8ctrlFieldFuncselEnumType = 0x1
	RegisterGpio8ctrlFieldFuncselEnumUart1_tx              RegisterGpio8ctrlFieldFuncselEnumType = 0x2
	RegisterGpio8ctrlFieldFuncselEnumI2c0_sda              RegisterGpio8ctrlFieldFuncselEnumType = 0x3
	RegisterGpio8ctrlFieldFuncselEnumPwm_a_4               RegisterGpio8ctrlFieldFuncselEnumType = 0x4
	RegisterGpio8ctrlFieldFuncselEnumSio_8                 RegisterGpio8ctrlFieldFuncselEnumType = 0x5
	RegisterGpio8ctrlFieldFuncselEnumPio0_8                RegisterGpio8ctrlFieldFuncselEnumType = 0x6
	RegisterGpio8ctrlFieldFuncselEnumPio1_8                RegisterGpio8ctrlFieldFuncselEnumType = 0x7
	RegisterGpio8ctrlFieldFuncselEnumUsb_muxing_extphy_rcv RegisterGpio8ctrlFieldFuncselEnumType = 0x8
	RegisterGpio8ctrlFieldFuncselEnumUsb_muxing_vbus_en    RegisterGpio8ctrlFieldFuncselEnumType = 0x9
	RegisterGpio8ctrlFieldFuncselEnumNull                  RegisterGpio8ctrlFieldFuncselEnumType = 0x1f

	RegisterGpio8ctrlFieldFuncselShift = 0
	RegisterGpio8ctrlFieldFuncselMask  = 0x1f
)

// GetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio8ctrlType) GetFuncsel() RegisterGpio8ctrlFieldFuncselEnumType {
	return RegisterGpio8ctrlFieldFuncselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio8ctrlFieldFuncselMask) >> RegisterGpio8ctrlFieldFuncselShift)
}

// SetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio8ctrlType) SetFuncsel(value RegisterGpio8ctrlFieldFuncselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio8ctrlFieldFuncselMask)|(uint32(value)<<RegisterGpio8ctrlFieldFuncselShift))
}

type RegisterGpio8ctrlFieldOutoverEnumType uint8

const (
	// RegisterGpio8ctrlFieldOutoverEnumNormal drive output from peripheral signal selected by funcsel
	RegisterGpio8ctrlFieldOutoverEnumNormal RegisterGpio8ctrlFieldOutoverEnumType = 0x0

	// RegisterGpio8ctrlFieldOutoverEnumInvert drive output from inverse of peripheral signal selected by funcsel
	RegisterGpio8ctrlFieldOutoverEnumInvert RegisterGpio8ctrlFieldOutoverEnumType = 0x1

	// RegisterGpio8ctrlFieldOutoverEnumLow drive output low
	RegisterGpio8ctrlFieldOutoverEnumLow RegisterGpio8ctrlFieldOutoverEnumType = 0x2

	// RegisterGpio8ctrlFieldOutoverEnumHigh drive output high
	RegisterGpio8ctrlFieldOutoverEnumHigh RegisterGpio8ctrlFieldOutoverEnumType = 0x3

	RegisterGpio8ctrlFieldOutoverShift = 8
	RegisterGpio8ctrlFieldOutoverMask  = 0x300
)

func (r *RegisterGpio8ctrlType) GetOutover() RegisterGpio8ctrlFieldOutoverEnumType {
	return RegisterGpio8ctrlFieldOutoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio8ctrlFieldOutoverMask) >> RegisterGpio8ctrlFieldOutoverShift)
}

func (r *RegisterGpio8ctrlType) SetOutover(value RegisterGpio8ctrlFieldOutoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio8ctrlFieldOutoverMask)|(uint32(value)<<RegisterGpio8ctrlFieldOutoverShift))
}

type RegisterGpio8ctrlFieldOeoverEnumType uint8

const (
	// RegisterGpio8ctrlFieldOeoverEnumNormal drive output enable from peripheral signal selected by funcsel
	RegisterGpio8ctrlFieldOeoverEnumNormal RegisterGpio8ctrlFieldOeoverEnumType = 0x0

	// RegisterGpio8ctrlFieldOeoverEnumInvert drive output enable from inverse of peripheral signal selected by funcsel
	RegisterGpio8ctrlFieldOeoverEnumInvert RegisterGpio8ctrlFieldOeoverEnumType = 0x1

	// RegisterGpio8ctrlFieldOeoverEnumDisable disable output
	RegisterGpio8ctrlFieldOeoverEnumDisable RegisterGpio8ctrlFieldOeoverEnumType = 0x2

	// RegisterGpio8ctrlFieldOeoverEnumEnable enable output
	RegisterGpio8ctrlFieldOeoverEnumEnable RegisterGpio8ctrlFieldOeoverEnumType = 0x3

	RegisterGpio8ctrlFieldOeoverShift = 12
	RegisterGpio8ctrlFieldOeoverMask  = 0x3000
)

func (r *RegisterGpio8ctrlType) GetOeover() RegisterGpio8ctrlFieldOeoverEnumType {
	return RegisterGpio8ctrlFieldOeoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio8ctrlFieldOeoverMask) >> RegisterGpio8ctrlFieldOeoverShift)
}

func (r *RegisterGpio8ctrlType) SetOeover(value RegisterGpio8ctrlFieldOeoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio8ctrlFieldOeoverMask)|(uint32(value)<<RegisterGpio8ctrlFieldOeoverShift))
}

type RegisterGpio8ctrlFieldInoverEnumType uint8

const (
	// RegisterGpio8ctrlFieldInoverEnumNormal don't invert the peri input
	RegisterGpio8ctrlFieldInoverEnumNormal RegisterGpio8ctrlFieldInoverEnumType = 0x0

	// RegisterGpio8ctrlFieldInoverEnumInvert invert the peri input
	RegisterGpio8ctrlFieldInoverEnumInvert RegisterGpio8ctrlFieldInoverEnumType = 0x1

	// RegisterGpio8ctrlFieldInoverEnumLow drive peri input low
	RegisterGpio8ctrlFieldInoverEnumLow RegisterGpio8ctrlFieldInoverEnumType = 0x2

	// RegisterGpio8ctrlFieldInoverEnumHigh drive peri input high
	RegisterGpio8ctrlFieldInoverEnumHigh RegisterGpio8ctrlFieldInoverEnumType = 0x3

	RegisterGpio8ctrlFieldInoverShift = 16
	RegisterGpio8ctrlFieldInoverMask  = 0x30000
)

func (r *RegisterGpio8ctrlType) GetInover() RegisterGpio8ctrlFieldInoverEnumType {
	return RegisterGpio8ctrlFieldInoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio8ctrlFieldInoverMask) >> RegisterGpio8ctrlFieldInoverShift)
}

func (r *RegisterGpio8ctrlType) SetInover(value RegisterGpio8ctrlFieldInoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio8ctrlFieldInoverMask)|(uint32(value)<<RegisterGpio8ctrlFieldInoverShift))
}

type RegisterGpio8ctrlFieldIrqoverEnumType uint8

const (
	// RegisterGpio8ctrlFieldIrqoverEnumNormal don't invert the interrupt
	RegisterGpio8ctrlFieldIrqoverEnumNormal RegisterGpio8ctrlFieldIrqoverEnumType = 0x0

	// RegisterGpio8ctrlFieldIrqoverEnumInvert invert the interrupt
	RegisterGpio8ctrlFieldIrqoverEnumInvert RegisterGpio8ctrlFieldIrqoverEnumType = 0x1

	// RegisterGpio8ctrlFieldIrqoverEnumLow drive interrupt low
	RegisterGpio8ctrlFieldIrqoverEnumLow RegisterGpio8ctrlFieldIrqoverEnumType = 0x2

	// RegisterGpio8ctrlFieldIrqoverEnumHigh drive interrupt high
	RegisterGpio8ctrlFieldIrqoverEnumHigh RegisterGpio8ctrlFieldIrqoverEnumType = 0x3

	RegisterGpio8ctrlFieldIrqoverShift = 28
	RegisterGpio8ctrlFieldIrqoverMask  = 0x30000000
)

func (r *RegisterGpio8ctrlType) GetIrqover() RegisterGpio8ctrlFieldIrqoverEnumType {
	return RegisterGpio8ctrlFieldIrqoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio8ctrlFieldIrqoverMask) >> RegisterGpio8ctrlFieldIrqoverShift)
}

func (r *RegisterGpio8ctrlType) SetIrqover(value RegisterGpio8ctrlFieldIrqoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio8ctrlFieldIrqoverMask)|(uint32(value)<<RegisterGpio8ctrlFieldIrqoverShift))
}

// RegisterGpio9statusType GPIO status
type RegisterGpio9statusType uint32

func (r *RegisterGpio9statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio9statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio9statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio9statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio9statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio9statusFieldOutfromperiShift = 8
	RegisterGpio9statusFieldOutfromperiMask  = 0x100
)

// GetOutfromperi output signal from selected peripheral, before register override is applied
func (r *RegisterGpio9statusType) GetOutfromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio9statusFieldOutfromperiMask) != 0
}

const (
	RegisterGpio9statusFieldOuttopadShift = 9
	RegisterGpio9statusFieldOuttopadMask  = 0x200
)

// GetOuttopad output signal to pad after register override is applied
func (r *RegisterGpio9statusType) GetOuttopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio9statusFieldOuttopadMask) != 0
}

const (
	RegisterGpio9statusFieldOefromperiShift = 12
	RegisterGpio9statusFieldOefromperiMask  = 0x1000
)

// GetOefromperi output enable from selected peripheral, before register override is applied
func (r *RegisterGpio9statusType) GetOefromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio9statusFieldOefromperiMask) != 0
}

const (
	RegisterGpio9statusFieldOetopadShift = 13
	RegisterGpio9statusFieldOetopadMask  = 0x2000
)

// GetOetopad output enable to pad after register override is applied
func (r *RegisterGpio9statusType) GetOetopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio9statusFieldOetopadMask) != 0
}

const (
	RegisterGpio9statusFieldInfrompadShift = 17
	RegisterGpio9statusFieldInfrompadMask  = 0x20000
)

// GetInfrompad input signal from pad, before override is applied
func (r *RegisterGpio9statusType) GetInfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio9statusFieldInfrompadMask) != 0
}

const (
	RegisterGpio9statusFieldIntoperiShift = 19
	RegisterGpio9statusFieldIntoperiMask  = 0x80000
)

// GetIntoperi input signal to peripheral, after override is applied
func (r *RegisterGpio9statusType) GetIntoperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio9statusFieldIntoperiMask) != 0
}

const (
	RegisterGpio9statusFieldIrqfrompadShift = 24
	RegisterGpio9statusFieldIrqfrompadMask  = 0x1000000
)

// GetIrqfrompad interrupt from pad before override is applied
func (r *RegisterGpio9statusType) GetIrqfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio9statusFieldIrqfrompadMask) != 0
}

const (
	RegisterGpio9statusFieldIrqtoprocShift = 26
	RegisterGpio9statusFieldIrqtoprocMask  = 0x4000000
)

// GetIrqtoproc interrupt to processors, after override is applied
func (r *RegisterGpio9statusType) GetIrqtoproc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio9statusFieldIrqtoprocMask) != 0
}

// RegisterGpio9ctrlType GPIO control including function select and overrides.
type RegisterGpio9ctrlType uint32

func (r *RegisterGpio9ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio9ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio9ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio9ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio9ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpio9ctrlFieldFuncselEnumType uint8

const (
	RegisterGpio9ctrlFieldFuncselEnumSpi1_ss_n                  RegisterGpio9ctrlFieldFuncselEnumType = 0x1
	RegisterGpio9ctrlFieldFuncselEnumUart1_rx                   RegisterGpio9ctrlFieldFuncselEnumType = 0x2
	RegisterGpio9ctrlFieldFuncselEnumI2c0_scl                   RegisterGpio9ctrlFieldFuncselEnumType = 0x3
	RegisterGpio9ctrlFieldFuncselEnumPwm_b_4                    RegisterGpio9ctrlFieldFuncselEnumType = 0x4
	RegisterGpio9ctrlFieldFuncselEnumSio_9                      RegisterGpio9ctrlFieldFuncselEnumType = 0x5
	RegisterGpio9ctrlFieldFuncselEnumPio0_9                     RegisterGpio9ctrlFieldFuncselEnumType = 0x6
	RegisterGpio9ctrlFieldFuncselEnumPio1_9                     RegisterGpio9ctrlFieldFuncselEnumType = 0x7
	RegisterGpio9ctrlFieldFuncselEnumUsb_muxing_extphy_vp       RegisterGpio9ctrlFieldFuncselEnumType = 0x8
	RegisterGpio9ctrlFieldFuncselEnumUsb_muxing_overcurr_detect RegisterGpio9ctrlFieldFuncselEnumType = 0x9
	RegisterGpio9ctrlFieldFuncselEnumNull                       RegisterGpio9ctrlFieldFuncselEnumType = 0x1f

	RegisterGpio9ctrlFieldFuncselShift = 0
	RegisterGpio9ctrlFieldFuncselMask  = 0x1f
)

// GetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio9ctrlType) GetFuncsel() RegisterGpio9ctrlFieldFuncselEnumType {
	return RegisterGpio9ctrlFieldFuncselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio9ctrlFieldFuncselMask) >> RegisterGpio9ctrlFieldFuncselShift)
}

// SetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio9ctrlType) SetFuncsel(value RegisterGpio9ctrlFieldFuncselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio9ctrlFieldFuncselMask)|(uint32(value)<<RegisterGpio9ctrlFieldFuncselShift))
}

type RegisterGpio9ctrlFieldOutoverEnumType uint8

const (
	// RegisterGpio9ctrlFieldOutoverEnumNormal drive output from peripheral signal selected by funcsel
	RegisterGpio9ctrlFieldOutoverEnumNormal RegisterGpio9ctrlFieldOutoverEnumType = 0x0

	// RegisterGpio9ctrlFieldOutoverEnumInvert drive output from inverse of peripheral signal selected by funcsel
	RegisterGpio9ctrlFieldOutoverEnumInvert RegisterGpio9ctrlFieldOutoverEnumType = 0x1

	// RegisterGpio9ctrlFieldOutoverEnumLow drive output low
	RegisterGpio9ctrlFieldOutoverEnumLow RegisterGpio9ctrlFieldOutoverEnumType = 0x2

	// RegisterGpio9ctrlFieldOutoverEnumHigh drive output high
	RegisterGpio9ctrlFieldOutoverEnumHigh RegisterGpio9ctrlFieldOutoverEnumType = 0x3

	RegisterGpio9ctrlFieldOutoverShift = 8
	RegisterGpio9ctrlFieldOutoverMask  = 0x300
)

func (r *RegisterGpio9ctrlType) GetOutover() RegisterGpio9ctrlFieldOutoverEnumType {
	return RegisterGpio9ctrlFieldOutoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio9ctrlFieldOutoverMask) >> RegisterGpio9ctrlFieldOutoverShift)
}

func (r *RegisterGpio9ctrlType) SetOutover(value RegisterGpio9ctrlFieldOutoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio9ctrlFieldOutoverMask)|(uint32(value)<<RegisterGpio9ctrlFieldOutoverShift))
}

type RegisterGpio9ctrlFieldOeoverEnumType uint8

const (
	// RegisterGpio9ctrlFieldOeoverEnumNormal drive output enable from peripheral signal selected by funcsel
	RegisterGpio9ctrlFieldOeoverEnumNormal RegisterGpio9ctrlFieldOeoverEnumType = 0x0

	// RegisterGpio9ctrlFieldOeoverEnumInvert drive output enable from inverse of peripheral signal selected by funcsel
	RegisterGpio9ctrlFieldOeoverEnumInvert RegisterGpio9ctrlFieldOeoverEnumType = 0x1

	// RegisterGpio9ctrlFieldOeoverEnumDisable disable output
	RegisterGpio9ctrlFieldOeoverEnumDisable RegisterGpio9ctrlFieldOeoverEnumType = 0x2

	// RegisterGpio9ctrlFieldOeoverEnumEnable enable output
	RegisterGpio9ctrlFieldOeoverEnumEnable RegisterGpio9ctrlFieldOeoverEnumType = 0x3

	RegisterGpio9ctrlFieldOeoverShift = 12
	RegisterGpio9ctrlFieldOeoverMask  = 0x3000
)

func (r *RegisterGpio9ctrlType) GetOeover() RegisterGpio9ctrlFieldOeoverEnumType {
	return RegisterGpio9ctrlFieldOeoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio9ctrlFieldOeoverMask) >> RegisterGpio9ctrlFieldOeoverShift)
}

func (r *RegisterGpio9ctrlType) SetOeover(value RegisterGpio9ctrlFieldOeoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio9ctrlFieldOeoverMask)|(uint32(value)<<RegisterGpio9ctrlFieldOeoverShift))
}

type RegisterGpio9ctrlFieldInoverEnumType uint8

const (
	// RegisterGpio9ctrlFieldInoverEnumNormal don't invert the peri input
	RegisterGpio9ctrlFieldInoverEnumNormal RegisterGpio9ctrlFieldInoverEnumType = 0x0

	// RegisterGpio9ctrlFieldInoverEnumInvert invert the peri input
	RegisterGpio9ctrlFieldInoverEnumInvert RegisterGpio9ctrlFieldInoverEnumType = 0x1

	// RegisterGpio9ctrlFieldInoverEnumLow drive peri input low
	RegisterGpio9ctrlFieldInoverEnumLow RegisterGpio9ctrlFieldInoverEnumType = 0x2

	// RegisterGpio9ctrlFieldInoverEnumHigh drive peri input high
	RegisterGpio9ctrlFieldInoverEnumHigh RegisterGpio9ctrlFieldInoverEnumType = 0x3

	RegisterGpio9ctrlFieldInoverShift = 16
	RegisterGpio9ctrlFieldInoverMask  = 0x30000
)

func (r *RegisterGpio9ctrlType) GetInover() RegisterGpio9ctrlFieldInoverEnumType {
	return RegisterGpio9ctrlFieldInoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio9ctrlFieldInoverMask) >> RegisterGpio9ctrlFieldInoverShift)
}

func (r *RegisterGpio9ctrlType) SetInover(value RegisterGpio9ctrlFieldInoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio9ctrlFieldInoverMask)|(uint32(value)<<RegisterGpio9ctrlFieldInoverShift))
}

type RegisterGpio9ctrlFieldIrqoverEnumType uint8

const (
	// RegisterGpio9ctrlFieldIrqoverEnumNormal don't invert the interrupt
	RegisterGpio9ctrlFieldIrqoverEnumNormal RegisterGpio9ctrlFieldIrqoverEnumType = 0x0

	// RegisterGpio9ctrlFieldIrqoverEnumInvert invert the interrupt
	RegisterGpio9ctrlFieldIrqoverEnumInvert RegisterGpio9ctrlFieldIrqoverEnumType = 0x1

	// RegisterGpio9ctrlFieldIrqoverEnumLow drive interrupt low
	RegisterGpio9ctrlFieldIrqoverEnumLow RegisterGpio9ctrlFieldIrqoverEnumType = 0x2

	// RegisterGpio9ctrlFieldIrqoverEnumHigh drive interrupt high
	RegisterGpio9ctrlFieldIrqoverEnumHigh RegisterGpio9ctrlFieldIrqoverEnumType = 0x3

	RegisterGpio9ctrlFieldIrqoverShift = 28
	RegisterGpio9ctrlFieldIrqoverMask  = 0x30000000
)

func (r *RegisterGpio9ctrlType) GetIrqover() RegisterGpio9ctrlFieldIrqoverEnumType {
	return RegisterGpio9ctrlFieldIrqoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio9ctrlFieldIrqoverMask) >> RegisterGpio9ctrlFieldIrqoverShift)
}

func (r *RegisterGpio9ctrlType) SetIrqover(value RegisterGpio9ctrlFieldIrqoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio9ctrlFieldIrqoverMask)|(uint32(value)<<RegisterGpio9ctrlFieldIrqoverShift))
}

// RegisterGpio10statusType GPIO status
type RegisterGpio10statusType uint32

func (r *RegisterGpio10statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio10statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio10statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio10statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio10statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio10statusFieldOutfromperiShift = 8
	RegisterGpio10statusFieldOutfromperiMask  = 0x100
)

// GetOutfromperi output signal from selected peripheral, before register override is applied
func (r *RegisterGpio10statusType) GetOutfromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio10statusFieldOutfromperiMask) != 0
}

const (
	RegisterGpio10statusFieldOuttopadShift = 9
	RegisterGpio10statusFieldOuttopadMask  = 0x200
)

// GetOuttopad output signal to pad after register override is applied
func (r *RegisterGpio10statusType) GetOuttopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio10statusFieldOuttopadMask) != 0
}

const (
	RegisterGpio10statusFieldOefromperiShift = 12
	RegisterGpio10statusFieldOefromperiMask  = 0x1000
)

// GetOefromperi output enable from selected peripheral, before register override is applied
func (r *RegisterGpio10statusType) GetOefromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio10statusFieldOefromperiMask) != 0
}

const (
	RegisterGpio10statusFieldOetopadShift = 13
	RegisterGpio10statusFieldOetopadMask  = 0x2000
)

// GetOetopad output enable to pad after register override is applied
func (r *RegisterGpio10statusType) GetOetopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio10statusFieldOetopadMask) != 0
}

const (
	RegisterGpio10statusFieldInfrompadShift = 17
	RegisterGpio10statusFieldInfrompadMask  = 0x20000
)

// GetInfrompad input signal from pad, before override is applied
func (r *RegisterGpio10statusType) GetInfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio10statusFieldInfrompadMask) != 0
}

const (
	RegisterGpio10statusFieldIntoperiShift = 19
	RegisterGpio10statusFieldIntoperiMask  = 0x80000
)

// GetIntoperi input signal to peripheral, after override is applied
func (r *RegisterGpio10statusType) GetIntoperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio10statusFieldIntoperiMask) != 0
}

const (
	RegisterGpio10statusFieldIrqfrompadShift = 24
	RegisterGpio10statusFieldIrqfrompadMask  = 0x1000000
)

// GetIrqfrompad interrupt from pad before override is applied
func (r *RegisterGpio10statusType) GetIrqfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio10statusFieldIrqfrompadMask) != 0
}

const (
	RegisterGpio10statusFieldIrqtoprocShift = 26
	RegisterGpio10statusFieldIrqtoprocMask  = 0x4000000
)

// GetIrqtoproc interrupt to processors, after override is applied
func (r *RegisterGpio10statusType) GetIrqtoproc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio10statusFieldIrqtoprocMask) != 0
}

// RegisterGpio10ctrlType GPIO control including function select and overrides.
type RegisterGpio10ctrlType uint32

func (r *RegisterGpio10ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio10ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio10ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio10ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio10ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpio10ctrlFieldFuncselEnumType uint8

const (
	RegisterGpio10ctrlFieldFuncselEnumSpi1_sclk              RegisterGpio10ctrlFieldFuncselEnumType = 0x1
	RegisterGpio10ctrlFieldFuncselEnumUart1_cts              RegisterGpio10ctrlFieldFuncselEnumType = 0x2
	RegisterGpio10ctrlFieldFuncselEnumI2c1_sda               RegisterGpio10ctrlFieldFuncselEnumType = 0x3
	RegisterGpio10ctrlFieldFuncselEnumPwm_a_5                RegisterGpio10ctrlFieldFuncselEnumType = 0x4
	RegisterGpio10ctrlFieldFuncselEnumSio_10                 RegisterGpio10ctrlFieldFuncselEnumType = 0x5
	RegisterGpio10ctrlFieldFuncselEnumPio0_10                RegisterGpio10ctrlFieldFuncselEnumType = 0x6
	RegisterGpio10ctrlFieldFuncselEnumPio1_10                RegisterGpio10ctrlFieldFuncselEnumType = 0x7
	RegisterGpio10ctrlFieldFuncselEnumUsb_muxing_extphy_vm   RegisterGpio10ctrlFieldFuncselEnumType = 0x8
	RegisterGpio10ctrlFieldFuncselEnumUsb_muxing_vbus_detect RegisterGpio10ctrlFieldFuncselEnumType = 0x9
	RegisterGpio10ctrlFieldFuncselEnumNull                   RegisterGpio10ctrlFieldFuncselEnumType = 0x1f

	RegisterGpio10ctrlFieldFuncselShift = 0
	RegisterGpio10ctrlFieldFuncselMask  = 0x1f
)

// GetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio10ctrlType) GetFuncsel() RegisterGpio10ctrlFieldFuncselEnumType {
	return RegisterGpio10ctrlFieldFuncselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio10ctrlFieldFuncselMask) >> RegisterGpio10ctrlFieldFuncselShift)
}

// SetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio10ctrlType) SetFuncsel(value RegisterGpio10ctrlFieldFuncselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio10ctrlFieldFuncselMask)|(uint32(value)<<RegisterGpio10ctrlFieldFuncselShift))
}

type RegisterGpio10ctrlFieldOutoverEnumType uint8

const (
	// RegisterGpio10ctrlFieldOutoverEnumNormal drive output from peripheral signal selected by funcsel
	RegisterGpio10ctrlFieldOutoverEnumNormal RegisterGpio10ctrlFieldOutoverEnumType = 0x0

	// RegisterGpio10ctrlFieldOutoverEnumInvert drive output from inverse of peripheral signal selected by funcsel
	RegisterGpio10ctrlFieldOutoverEnumInvert RegisterGpio10ctrlFieldOutoverEnumType = 0x1

	// RegisterGpio10ctrlFieldOutoverEnumLow drive output low
	RegisterGpio10ctrlFieldOutoverEnumLow RegisterGpio10ctrlFieldOutoverEnumType = 0x2

	// RegisterGpio10ctrlFieldOutoverEnumHigh drive output high
	RegisterGpio10ctrlFieldOutoverEnumHigh RegisterGpio10ctrlFieldOutoverEnumType = 0x3

	RegisterGpio10ctrlFieldOutoverShift = 8
	RegisterGpio10ctrlFieldOutoverMask  = 0x300
)

func (r *RegisterGpio10ctrlType) GetOutover() RegisterGpio10ctrlFieldOutoverEnumType {
	return RegisterGpio10ctrlFieldOutoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio10ctrlFieldOutoverMask) >> RegisterGpio10ctrlFieldOutoverShift)
}

func (r *RegisterGpio10ctrlType) SetOutover(value RegisterGpio10ctrlFieldOutoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio10ctrlFieldOutoverMask)|(uint32(value)<<RegisterGpio10ctrlFieldOutoverShift))
}

type RegisterGpio10ctrlFieldOeoverEnumType uint8

const (
	// RegisterGpio10ctrlFieldOeoverEnumNormal drive output enable from peripheral signal selected by funcsel
	RegisterGpio10ctrlFieldOeoverEnumNormal RegisterGpio10ctrlFieldOeoverEnumType = 0x0

	// RegisterGpio10ctrlFieldOeoverEnumInvert drive output enable from inverse of peripheral signal selected by funcsel
	RegisterGpio10ctrlFieldOeoverEnumInvert RegisterGpio10ctrlFieldOeoverEnumType = 0x1

	// RegisterGpio10ctrlFieldOeoverEnumDisable disable output
	RegisterGpio10ctrlFieldOeoverEnumDisable RegisterGpio10ctrlFieldOeoverEnumType = 0x2

	// RegisterGpio10ctrlFieldOeoverEnumEnable enable output
	RegisterGpio10ctrlFieldOeoverEnumEnable RegisterGpio10ctrlFieldOeoverEnumType = 0x3

	RegisterGpio10ctrlFieldOeoverShift = 12
	RegisterGpio10ctrlFieldOeoverMask  = 0x3000
)

func (r *RegisterGpio10ctrlType) GetOeover() RegisterGpio10ctrlFieldOeoverEnumType {
	return RegisterGpio10ctrlFieldOeoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio10ctrlFieldOeoverMask) >> RegisterGpio10ctrlFieldOeoverShift)
}

func (r *RegisterGpio10ctrlType) SetOeover(value RegisterGpio10ctrlFieldOeoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio10ctrlFieldOeoverMask)|(uint32(value)<<RegisterGpio10ctrlFieldOeoverShift))
}

type RegisterGpio10ctrlFieldInoverEnumType uint8

const (
	// RegisterGpio10ctrlFieldInoverEnumNormal don't invert the peri input
	RegisterGpio10ctrlFieldInoverEnumNormal RegisterGpio10ctrlFieldInoverEnumType = 0x0

	// RegisterGpio10ctrlFieldInoverEnumInvert invert the peri input
	RegisterGpio10ctrlFieldInoverEnumInvert RegisterGpio10ctrlFieldInoverEnumType = 0x1

	// RegisterGpio10ctrlFieldInoverEnumLow drive peri input low
	RegisterGpio10ctrlFieldInoverEnumLow RegisterGpio10ctrlFieldInoverEnumType = 0x2

	// RegisterGpio10ctrlFieldInoverEnumHigh drive peri input high
	RegisterGpio10ctrlFieldInoverEnumHigh RegisterGpio10ctrlFieldInoverEnumType = 0x3

	RegisterGpio10ctrlFieldInoverShift = 16
	RegisterGpio10ctrlFieldInoverMask  = 0x30000
)

func (r *RegisterGpio10ctrlType) GetInover() RegisterGpio10ctrlFieldInoverEnumType {
	return RegisterGpio10ctrlFieldInoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio10ctrlFieldInoverMask) >> RegisterGpio10ctrlFieldInoverShift)
}

func (r *RegisterGpio10ctrlType) SetInover(value RegisterGpio10ctrlFieldInoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio10ctrlFieldInoverMask)|(uint32(value)<<RegisterGpio10ctrlFieldInoverShift))
}

type RegisterGpio10ctrlFieldIrqoverEnumType uint8

const (
	// RegisterGpio10ctrlFieldIrqoverEnumNormal don't invert the interrupt
	RegisterGpio10ctrlFieldIrqoverEnumNormal RegisterGpio10ctrlFieldIrqoverEnumType = 0x0

	// RegisterGpio10ctrlFieldIrqoverEnumInvert invert the interrupt
	RegisterGpio10ctrlFieldIrqoverEnumInvert RegisterGpio10ctrlFieldIrqoverEnumType = 0x1

	// RegisterGpio10ctrlFieldIrqoverEnumLow drive interrupt low
	RegisterGpio10ctrlFieldIrqoverEnumLow RegisterGpio10ctrlFieldIrqoverEnumType = 0x2

	// RegisterGpio10ctrlFieldIrqoverEnumHigh drive interrupt high
	RegisterGpio10ctrlFieldIrqoverEnumHigh RegisterGpio10ctrlFieldIrqoverEnumType = 0x3

	RegisterGpio10ctrlFieldIrqoverShift = 28
	RegisterGpio10ctrlFieldIrqoverMask  = 0x30000000
)

func (r *RegisterGpio10ctrlType) GetIrqover() RegisterGpio10ctrlFieldIrqoverEnumType {
	return RegisterGpio10ctrlFieldIrqoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio10ctrlFieldIrqoverMask) >> RegisterGpio10ctrlFieldIrqoverShift)
}

func (r *RegisterGpio10ctrlType) SetIrqover(value RegisterGpio10ctrlFieldIrqoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio10ctrlFieldIrqoverMask)|(uint32(value)<<RegisterGpio10ctrlFieldIrqoverShift))
}

// RegisterGpio11statusType GPIO status
type RegisterGpio11statusType uint32

func (r *RegisterGpio11statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio11statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio11statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio11statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio11statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio11statusFieldOutfromperiShift = 8
	RegisterGpio11statusFieldOutfromperiMask  = 0x100
)

// GetOutfromperi output signal from selected peripheral, before register override is applied
func (r *RegisterGpio11statusType) GetOutfromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio11statusFieldOutfromperiMask) != 0
}

const (
	RegisterGpio11statusFieldOuttopadShift = 9
	RegisterGpio11statusFieldOuttopadMask  = 0x200
)

// GetOuttopad output signal to pad after register override is applied
func (r *RegisterGpio11statusType) GetOuttopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio11statusFieldOuttopadMask) != 0
}

const (
	RegisterGpio11statusFieldOefromperiShift = 12
	RegisterGpio11statusFieldOefromperiMask  = 0x1000
)

// GetOefromperi output enable from selected peripheral, before register override is applied
func (r *RegisterGpio11statusType) GetOefromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio11statusFieldOefromperiMask) != 0
}

const (
	RegisterGpio11statusFieldOetopadShift = 13
	RegisterGpio11statusFieldOetopadMask  = 0x2000
)

// GetOetopad output enable to pad after register override is applied
func (r *RegisterGpio11statusType) GetOetopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio11statusFieldOetopadMask) != 0
}

const (
	RegisterGpio11statusFieldInfrompadShift = 17
	RegisterGpio11statusFieldInfrompadMask  = 0x20000
)

// GetInfrompad input signal from pad, before override is applied
func (r *RegisterGpio11statusType) GetInfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio11statusFieldInfrompadMask) != 0
}

const (
	RegisterGpio11statusFieldIntoperiShift = 19
	RegisterGpio11statusFieldIntoperiMask  = 0x80000
)

// GetIntoperi input signal to peripheral, after override is applied
func (r *RegisterGpio11statusType) GetIntoperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio11statusFieldIntoperiMask) != 0
}

const (
	RegisterGpio11statusFieldIrqfrompadShift = 24
	RegisterGpio11statusFieldIrqfrompadMask  = 0x1000000
)

// GetIrqfrompad interrupt from pad before override is applied
func (r *RegisterGpio11statusType) GetIrqfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio11statusFieldIrqfrompadMask) != 0
}

const (
	RegisterGpio11statusFieldIrqtoprocShift = 26
	RegisterGpio11statusFieldIrqtoprocMask  = 0x4000000
)

// GetIrqtoproc interrupt to processors, after override is applied
func (r *RegisterGpio11statusType) GetIrqtoproc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio11statusFieldIrqtoprocMask) != 0
}

// RegisterGpio11ctrlType GPIO control including function select and overrides.
type RegisterGpio11ctrlType uint32

func (r *RegisterGpio11ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio11ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio11ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio11ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio11ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpio11ctrlFieldFuncselEnumType uint8

const (
	RegisterGpio11ctrlFieldFuncselEnumSpi1_tx                  RegisterGpio11ctrlFieldFuncselEnumType = 0x1
	RegisterGpio11ctrlFieldFuncselEnumUart1_rts                RegisterGpio11ctrlFieldFuncselEnumType = 0x2
	RegisterGpio11ctrlFieldFuncselEnumI2c1_scl                 RegisterGpio11ctrlFieldFuncselEnumType = 0x3
	RegisterGpio11ctrlFieldFuncselEnumPwm_b_5                  RegisterGpio11ctrlFieldFuncselEnumType = 0x4
	RegisterGpio11ctrlFieldFuncselEnumSio_11                   RegisterGpio11ctrlFieldFuncselEnumType = 0x5
	RegisterGpio11ctrlFieldFuncselEnumPio0_11                  RegisterGpio11ctrlFieldFuncselEnumType = 0x6
	RegisterGpio11ctrlFieldFuncselEnumPio1_11                  RegisterGpio11ctrlFieldFuncselEnumType = 0x7
	RegisterGpio11ctrlFieldFuncselEnumUsb_muxing_extphy_suspnd RegisterGpio11ctrlFieldFuncselEnumType = 0x8
	RegisterGpio11ctrlFieldFuncselEnumUsb_muxing_vbus_en       RegisterGpio11ctrlFieldFuncselEnumType = 0x9
	RegisterGpio11ctrlFieldFuncselEnumNull                     RegisterGpio11ctrlFieldFuncselEnumType = 0x1f

	RegisterGpio11ctrlFieldFuncselShift = 0
	RegisterGpio11ctrlFieldFuncselMask  = 0x1f
)

// GetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio11ctrlType) GetFuncsel() RegisterGpio11ctrlFieldFuncselEnumType {
	return RegisterGpio11ctrlFieldFuncselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio11ctrlFieldFuncselMask) >> RegisterGpio11ctrlFieldFuncselShift)
}

// SetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio11ctrlType) SetFuncsel(value RegisterGpio11ctrlFieldFuncselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio11ctrlFieldFuncselMask)|(uint32(value)<<RegisterGpio11ctrlFieldFuncselShift))
}

type RegisterGpio11ctrlFieldOutoverEnumType uint8

const (
	// RegisterGpio11ctrlFieldOutoverEnumNormal drive output from peripheral signal selected by funcsel
	RegisterGpio11ctrlFieldOutoverEnumNormal RegisterGpio11ctrlFieldOutoverEnumType = 0x0

	// RegisterGpio11ctrlFieldOutoverEnumInvert drive output from inverse of peripheral signal selected by funcsel
	RegisterGpio11ctrlFieldOutoverEnumInvert RegisterGpio11ctrlFieldOutoverEnumType = 0x1

	// RegisterGpio11ctrlFieldOutoverEnumLow drive output low
	RegisterGpio11ctrlFieldOutoverEnumLow RegisterGpio11ctrlFieldOutoverEnumType = 0x2

	// RegisterGpio11ctrlFieldOutoverEnumHigh drive output high
	RegisterGpio11ctrlFieldOutoverEnumHigh RegisterGpio11ctrlFieldOutoverEnumType = 0x3

	RegisterGpio11ctrlFieldOutoverShift = 8
	RegisterGpio11ctrlFieldOutoverMask  = 0x300
)

func (r *RegisterGpio11ctrlType) GetOutover() RegisterGpio11ctrlFieldOutoverEnumType {
	return RegisterGpio11ctrlFieldOutoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio11ctrlFieldOutoverMask) >> RegisterGpio11ctrlFieldOutoverShift)
}

func (r *RegisterGpio11ctrlType) SetOutover(value RegisterGpio11ctrlFieldOutoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio11ctrlFieldOutoverMask)|(uint32(value)<<RegisterGpio11ctrlFieldOutoverShift))
}

type RegisterGpio11ctrlFieldOeoverEnumType uint8

const (
	// RegisterGpio11ctrlFieldOeoverEnumNormal drive output enable from peripheral signal selected by funcsel
	RegisterGpio11ctrlFieldOeoverEnumNormal RegisterGpio11ctrlFieldOeoverEnumType = 0x0

	// RegisterGpio11ctrlFieldOeoverEnumInvert drive output enable from inverse of peripheral signal selected by funcsel
	RegisterGpio11ctrlFieldOeoverEnumInvert RegisterGpio11ctrlFieldOeoverEnumType = 0x1

	// RegisterGpio11ctrlFieldOeoverEnumDisable disable output
	RegisterGpio11ctrlFieldOeoverEnumDisable RegisterGpio11ctrlFieldOeoverEnumType = 0x2

	// RegisterGpio11ctrlFieldOeoverEnumEnable enable output
	RegisterGpio11ctrlFieldOeoverEnumEnable RegisterGpio11ctrlFieldOeoverEnumType = 0x3

	RegisterGpio11ctrlFieldOeoverShift = 12
	RegisterGpio11ctrlFieldOeoverMask  = 0x3000
)

func (r *RegisterGpio11ctrlType) GetOeover() RegisterGpio11ctrlFieldOeoverEnumType {
	return RegisterGpio11ctrlFieldOeoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio11ctrlFieldOeoverMask) >> RegisterGpio11ctrlFieldOeoverShift)
}

func (r *RegisterGpio11ctrlType) SetOeover(value RegisterGpio11ctrlFieldOeoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio11ctrlFieldOeoverMask)|(uint32(value)<<RegisterGpio11ctrlFieldOeoverShift))
}

type RegisterGpio11ctrlFieldInoverEnumType uint8

const (
	// RegisterGpio11ctrlFieldInoverEnumNormal don't invert the peri input
	RegisterGpio11ctrlFieldInoverEnumNormal RegisterGpio11ctrlFieldInoverEnumType = 0x0

	// RegisterGpio11ctrlFieldInoverEnumInvert invert the peri input
	RegisterGpio11ctrlFieldInoverEnumInvert RegisterGpio11ctrlFieldInoverEnumType = 0x1

	// RegisterGpio11ctrlFieldInoverEnumLow drive peri input low
	RegisterGpio11ctrlFieldInoverEnumLow RegisterGpio11ctrlFieldInoverEnumType = 0x2

	// RegisterGpio11ctrlFieldInoverEnumHigh drive peri input high
	RegisterGpio11ctrlFieldInoverEnumHigh RegisterGpio11ctrlFieldInoverEnumType = 0x3

	RegisterGpio11ctrlFieldInoverShift = 16
	RegisterGpio11ctrlFieldInoverMask  = 0x30000
)

func (r *RegisterGpio11ctrlType) GetInover() RegisterGpio11ctrlFieldInoverEnumType {
	return RegisterGpio11ctrlFieldInoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio11ctrlFieldInoverMask) >> RegisterGpio11ctrlFieldInoverShift)
}

func (r *RegisterGpio11ctrlType) SetInover(value RegisterGpio11ctrlFieldInoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio11ctrlFieldInoverMask)|(uint32(value)<<RegisterGpio11ctrlFieldInoverShift))
}

type RegisterGpio11ctrlFieldIrqoverEnumType uint8

const (
	// RegisterGpio11ctrlFieldIrqoverEnumNormal don't invert the interrupt
	RegisterGpio11ctrlFieldIrqoverEnumNormal RegisterGpio11ctrlFieldIrqoverEnumType = 0x0

	// RegisterGpio11ctrlFieldIrqoverEnumInvert invert the interrupt
	RegisterGpio11ctrlFieldIrqoverEnumInvert RegisterGpio11ctrlFieldIrqoverEnumType = 0x1

	// RegisterGpio11ctrlFieldIrqoverEnumLow drive interrupt low
	RegisterGpio11ctrlFieldIrqoverEnumLow RegisterGpio11ctrlFieldIrqoverEnumType = 0x2

	// RegisterGpio11ctrlFieldIrqoverEnumHigh drive interrupt high
	RegisterGpio11ctrlFieldIrqoverEnumHigh RegisterGpio11ctrlFieldIrqoverEnumType = 0x3

	RegisterGpio11ctrlFieldIrqoverShift = 28
	RegisterGpio11ctrlFieldIrqoverMask  = 0x30000000
)

func (r *RegisterGpio11ctrlType) GetIrqover() RegisterGpio11ctrlFieldIrqoverEnumType {
	return RegisterGpio11ctrlFieldIrqoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio11ctrlFieldIrqoverMask) >> RegisterGpio11ctrlFieldIrqoverShift)
}

func (r *RegisterGpio11ctrlType) SetIrqover(value RegisterGpio11ctrlFieldIrqoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio11ctrlFieldIrqoverMask)|(uint32(value)<<RegisterGpio11ctrlFieldIrqoverShift))
}

// RegisterGpio12statusType GPIO status
type RegisterGpio12statusType uint32

func (r *RegisterGpio12statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio12statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio12statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio12statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio12statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio12statusFieldOutfromperiShift = 8
	RegisterGpio12statusFieldOutfromperiMask  = 0x100
)

// GetOutfromperi output signal from selected peripheral, before register override is applied
func (r *RegisterGpio12statusType) GetOutfromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio12statusFieldOutfromperiMask) != 0
}

const (
	RegisterGpio12statusFieldOuttopadShift = 9
	RegisterGpio12statusFieldOuttopadMask  = 0x200
)

// GetOuttopad output signal to pad after register override is applied
func (r *RegisterGpio12statusType) GetOuttopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio12statusFieldOuttopadMask) != 0
}

const (
	RegisterGpio12statusFieldOefromperiShift = 12
	RegisterGpio12statusFieldOefromperiMask  = 0x1000
)

// GetOefromperi output enable from selected peripheral, before register override is applied
func (r *RegisterGpio12statusType) GetOefromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio12statusFieldOefromperiMask) != 0
}

const (
	RegisterGpio12statusFieldOetopadShift = 13
	RegisterGpio12statusFieldOetopadMask  = 0x2000
)

// GetOetopad output enable to pad after register override is applied
func (r *RegisterGpio12statusType) GetOetopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio12statusFieldOetopadMask) != 0
}

const (
	RegisterGpio12statusFieldInfrompadShift = 17
	RegisterGpio12statusFieldInfrompadMask  = 0x20000
)

// GetInfrompad input signal from pad, before override is applied
func (r *RegisterGpio12statusType) GetInfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio12statusFieldInfrompadMask) != 0
}

const (
	RegisterGpio12statusFieldIntoperiShift = 19
	RegisterGpio12statusFieldIntoperiMask  = 0x80000
)

// GetIntoperi input signal to peripheral, after override is applied
func (r *RegisterGpio12statusType) GetIntoperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio12statusFieldIntoperiMask) != 0
}

const (
	RegisterGpio12statusFieldIrqfrompadShift = 24
	RegisterGpio12statusFieldIrqfrompadMask  = 0x1000000
)

// GetIrqfrompad interrupt from pad before override is applied
func (r *RegisterGpio12statusType) GetIrqfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio12statusFieldIrqfrompadMask) != 0
}

const (
	RegisterGpio12statusFieldIrqtoprocShift = 26
	RegisterGpio12statusFieldIrqtoprocMask  = 0x4000000
)

// GetIrqtoproc interrupt to processors, after override is applied
func (r *RegisterGpio12statusType) GetIrqtoproc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio12statusFieldIrqtoprocMask) != 0
}

// RegisterGpio12ctrlType GPIO control including function select and overrides.
type RegisterGpio12ctrlType uint32

func (r *RegisterGpio12ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio12ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio12ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio12ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio12ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpio12ctrlFieldFuncselEnumType uint8

const (
	RegisterGpio12ctrlFieldFuncselEnumSpi1_rx                    RegisterGpio12ctrlFieldFuncselEnumType = 0x1
	RegisterGpio12ctrlFieldFuncselEnumUart0_tx                   RegisterGpio12ctrlFieldFuncselEnumType = 0x2
	RegisterGpio12ctrlFieldFuncselEnumI2c0_sda                   RegisterGpio12ctrlFieldFuncselEnumType = 0x3
	RegisterGpio12ctrlFieldFuncselEnumPwm_a_6                    RegisterGpio12ctrlFieldFuncselEnumType = 0x4
	RegisterGpio12ctrlFieldFuncselEnumSio_12                     RegisterGpio12ctrlFieldFuncselEnumType = 0x5
	RegisterGpio12ctrlFieldFuncselEnumPio0_12                    RegisterGpio12ctrlFieldFuncselEnumType = 0x6
	RegisterGpio12ctrlFieldFuncselEnumPio1_12                    RegisterGpio12ctrlFieldFuncselEnumType = 0x7
	RegisterGpio12ctrlFieldFuncselEnumUsb_muxing_extphy_speed    RegisterGpio12ctrlFieldFuncselEnumType = 0x8
	RegisterGpio12ctrlFieldFuncselEnumUsb_muxing_overcurr_detect RegisterGpio12ctrlFieldFuncselEnumType = 0x9
	RegisterGpio12ctrlFieldFuncselEnumNull                       RegisterGpio12ctrlFieldFuncselEnumType = 0x1f

	RegisterGpio12ctrlFieldFuncselShift = 0
	RegisterGpio12ctrlFieldFuncselMask  = 0x1f
)

// GetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio12ctrlType) GetFuncsel() RegisterGpio12ctrlFieldFuncselEnumType {
	return RegisterGpio12ctrlFieldFuncselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio12ctrlFieldFuncselMask) >> RegisterGpio12ctrlFieldFuncselShift)
}

// SetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio12ctrlType) SetFuncsel(value RegisterGpio12ctrlFieldFuncselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio12ctrlFieldFuncselMask)|(uint32(value)<<RegisterGpio12ctrlFieldFuncselShift))
}

type RegisterGpio12ctrlFieldOutoverEnumType uint8

const (
	// RegisterGpio12ctrlFieldOutoverEnumNormal drive output from peripheral signal selected by funcsel
	RegisterGpio12ctrlFieldOutoverEnumNormal RegisterGpio12ctrlFieldOutoverEnumType = 0x0

	// RegisterGpio12ctrlFieldOutoverEnumInvert drive output from inverse of peripheral signal selected by funcsel
	RegisterGpio12ctrlFieldOutoverEnumInvert RegisterGpio12ctrlFieldOutoverEnumType = 0x1

	// RegisterGpio12ctrlFieldOutoverEnumLow drive output low
	RegisterGpio12ctrlFieldOutoverEnumLow RegisterGpio12ctrlFieldOutoverEnumType = 0x2

	// RegisterGpio12ctrlFieldOutoverEnumHigh drive output high
	RegisterGpio12ctrlFieldOutoverEnumHigh RegisterGpio12ctrlFieldOutoverEnumType = 0x3

	RegisterGpio12ctrlFieldOutoverShift = 8
	RegisterGpio12ctrlFieldOutoverMask  = 0x300
)

func (r *RegisterGpio12ctrlType) GetOutover() RegisterGpio12ctrlFieldOutoverEnumType {
	return RegisterGpio12ctrlFieldOutoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio12ctrlFieldOutoverMask) >> RegisterGpio12ctrlFieldOutoverShift)
}

func (r *RegisterGpio12ctrlType) SetOutover(value RegisterGpio12ctrlFieldOutoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio12ctrlFieldOutoverMask)|(uint32(value)<<RegisterGpio12ctrlFieldOutoverShift))
}

type RegisterGpio12ctrlFieldOeoverEnumType uint8

const (
	// RegisterGpio12ctrlFieldOeoverEnumNormal drive output enable from peripheral signal selected by funcsel
	RegisterGpio12ctrlFieldOeoverEnumNormal RegisterGpio12ctrlFieldOeoverEnumType = 0x0

	// RegisterGpio12ctrlFieldOeoverEnumInvert drive output enable from inverse of peripheral signal selected by funcsel
	RegisterGpio12ctrlFieldOeoverEnumInvert RegisterGpio12ctrlFieldOeoverEnumType = 0x1

	// RegisterGpio12ctrlFieldOeoverEnumDisable disable output
	RegisterGpio12ctrlFieldOeoverEnumDisable RegisterGpio12ctrlFieldOeoverEnumType = 0x2

	// RegisterGpio12ctrlFieldOeoverEnumEnable enable output
	RegisterGpio12ctrlFieldOeoverEnumEnable RegisterGpio12ctrlFieldOeoverEnumType = 0x3

	RegisterGpio12ctrlFieldOeoverShift = 12
	RegisterGpio12ctrlFieldOeoverMask  = 0x3000
)

func (r *RegisterGpio12ctrlType) GetOeover() RegisterGpio12ctrlFieldOeoverEnumType {
	return RegisterGpio12ctrlFieldOeoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio12ctrlFieldOeoverMask) >> RegisterGpio12ctrlFieldOeoverShift)
}

func (r *RegisterGpio12ctrlType) SetOeover(value RegisterGpio12ctrlFieldOeoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio12ctrlFieldOeoverMask)|(uint32(value)<<RegisterGpio12ctrlFieldOeoverShift))
}

type RegisterGpio12ctrlFieldInoverEnumType uint8

const (
	// RegisterGpio12ctrlFieldInoverEnumNormal don't invert the peri input
	RegisterGpio12ctrlFieldInoverEnumNormal RegisterGpio12ctrlFieldInoverEnumType = 0x0

	// RegisterGpio12ctrlFieldInoverEnumInvert invert the peri input
	RegisterGpio12ctrlFieldInoverEnumInvert RegisterGpio12ctrlFieldInoverEnumType = 0x1

	// RegisterGpio12ctrlFieldInoverEnumLow drive peri input low
	RegisterGpio12ctrlFieldInoverEnumLow RegisterGpio12ctrlFieldInoverEnumType = 0x2

	// RegisterGpio12ctrlFieldInoverEnumHigh drive peri input high
	RegisterGpio12ctrlFieldInoverEnumHigh RegisterGpio12ctrlFieldInoverEnumType = 0x3

	RegisterGpio12ctrlFieldInoverShift = 16
	RegisterGpio12ctrlFieldInoverMask  = 0x30000
)

func (r *RegisterGpio12ctrlType) GetInover() RegisterGpio12ctrlFieldInoverEnumType {
	return RegisterGpio12ctrlFieldInoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio12ctrlFieldInoverMask) >> RegisterGpio12ctrlFieldInoverShift)
}

func (r *RegisterGpio12ctrlType) SetInover(value RegisterGpio12ctrlFieldInoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio12ctrlFieldInoverMask)|(uint32(value)<<RegisterGpio12ctrlFieldInoverShift))
}

type RegisterGpio12ctrlFieldIrqoverEnumType uint8

const (
	// RegisterGpio12ctrlFieldIrqoverEnumNormal don't invert the interrupt
	RegisterGpio12ctrlFieldIrqoverEnumNormal RegisterGpio12ctrlFieldIrqoverEnumType = 0x0

	// RegisterGpio12ctrlFieldIrqoverEnumInvert invert the interrupt
	RegisterGpio12ctrlFieldIrqoverEnumInvert RegisterGpio12ctrlFieldIrqoverEnumType = 0x1

	// RegisterGpio12ctrlFieldIrqoverEnumLow drive interrupt low
	RegisterGpio12ctrlFieldIrqoverEnumLow RegisterGpio12ctrlFieldIrqoverEnumType = 0x2

	// RegisterGpio12ctrlFieldIrqoverEnumHigh drive interrupt high
	RegisterGpio12ctrlFieldIrqoverEnumHigh RegisterGpio12ctrlFieldIrqoverEnumType = 0x3

	RegisterGpio12ctrlFieldIrqoverShift = 28
	RegisterGpio12ctrlFieldIrqoverMask  = 0x30000000
)

func (r *RegisterGpio12ctrlType) GetIrqover() RegisterGpio12ctrlFieldIrqoverEnumType {
	return RegisterGpio12ctrlFieldIrqoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio12ctrlFieldIrqoverMask) >> RegisterGpio12ctrlFieldIrqoverShift)
}

func (r *RegisterGpio12ctrlType) SetIrqover(value RegisterGpio12ctrlFieldIrqoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio12ctrlFieldIrqoverMask)|(uint32(value)<<RegisterGpio12ctrlFieldIrqoverShift))
}

// RegisterGpio13statusType GPIO status
type RegisterGpio13statusType uint32

func (r *RegisterGpio13statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio13statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio13statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio13statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio13statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio13statusFieldOutfromperiShift = 8
	RegisterGpio13statusFieldOutfromperiMask  = 0x100
)

// GetOutfromperi output signal from selected peripheral, before register override is applied
func (r *RegisterGpio13statusType) GetOutfromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio13statusFieldOutfromperiMask) != 0
}

const (
	RegisterGpio13statusFieldOuttopadShift = 9
	RegisterGpio13statusFieldOuttopadMask  = 0x200
)

// GetOuttopad output signal to pad after register override is applied
func (r *RegisterGpio13statusType) GetOuttopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio13statusFieldOuttopadMask) != 0
}

const (
	RegisterGpio13statusFieldOefromperiShift = 12
	RegisterGpio13statusFieldOefromperiMask  = 0x1000
)

// GetOefromperi output enable from selected peripheral, before register override is applied
func (r *RegisterGpio13statusType) GetOefromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio13statusFieldOefromperiMask) != 0
}

const (
	RegisterGpio13statusFieldOetopadShift = 13
	RegisterGpio13statusFieldOetopadMask  = 0x2000
)

// GetOetopad output enable to pad after register override is applied
func (r *RegisterGpio13statusType) GetOetopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio13statusFieldOetopadMask) != 0
}

const (
	RegisterGpio13statusFieldInfrompadShift = 17
	RegisterGpio13statusFieldInfrompadMask  = 0x20000
)

// GetInfrompad input signal from pad, before override is applied
func (r *RegisterGpio13statusType) GetInfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio13statusFieldInfrompadMask) != 0
}

const (
	RegisterGpio13statusFieldIntoperiShift = 19
	RegisterGpio13statusFieldIntoperiMask  = 0x80000
)

// GetIntoperi input signal to peripheral, after override is applied
func (r *RegisterGpio13statusType) GetIntoperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio13statusFieldIntoperiMask) != 0
}

const (
	RegisterGpio13statusFieldIrqfrompadShift = 24
	RegisterGpio13statusFieldIrqfrompadMask  = 0x1000000
)

// GetIrqfrompad interrupt from pad before override is applied
func (r *RegisterGpio13statusType) GetIrqfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio13statusFieldIrqfrompadMask) != 0
}

const (
	RegisterGpio13statusFieldIrqtoprocShift = 26
	RegisterGpio13statusFieldIrqtoprocMask  = 0x4000000
)

// GetIrqtoproc interrupt to processors, after override is applied
func (r *RegisterGpio13statusType) GetIrqtoproc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio13statusFieldIrqtoprocMask) != 0
}

// RegisterGpio13ctrlType GPIO control including function select and overrides.
type RegisterGpio13ctrlType uint32

func (r *RegisterGpio13ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio13ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio13ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio13ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio13ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpio13ctrlFieldFuncselEnumType uint8

const (
	RegisterGpio13ctrlFieldFuncselEnumSpi1_ss_n              RegisterGpio13ctrlFieldFuncselEnumType = 0x1
	RegisterGpio13ctrlFieldFuncselEnumUart0_rx               RegisterGpio13ctrlFieldFuncselEnumType = 0x2
	RegisterGpio13ctrlFieldFuncselEnumI2c0_scl               RegisterGpio13ctrlFieldFuncselEnumType = 0x3
	RegisterGpio13ctrlFieldFuncselEnumPwm_b_6                RegisterGpio13ctrlFieldFuncselEnumType = 0x4
	RegisterGpio13ctrlFieldFuncselEnumSio_13                 RegisterGpio13ctrlFieldFuncselEnumType = 0x5
	RegisterGpio13ctrlFieldFuncselEnumPio0_13                RegisterGpio13ctrlFieldFuncselEnumType = 0x6
	RegisterGpio13ctrlFieldFuncselEnumPio1_13                RegisterGpio13ctrlFieldFuncselEnumType = 0x7
	RegisterGpio13ctrlFieldFuncselEnumUsb_muxing_extphy_vpo  RegisterGpio13ctrlFieldFuncselEnumType = 0x8
	RegisterGpio13ctrlFieldFuncselEnumUsb_muxing_vbus_detect RegisterGpio13ctrlFieldFuncselEnumType = 0x9
	RegisterGpio13ctrlFieldFuncselEnumNull                   RegisterGpio13ctrlFieldFuncselEnumType = 0x1f

	RegisterGpio13ctrlFieldFuncselShift = 0
	RegisterGpio13ctrlFieldFuncselMask  = 0x1f
)

// GetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio13ctrlType) GetFuncsel() RegisterGpio13ctrlFieldFuncselEnumType {
	return RegisterGpio13ctrlFieldFuncselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio13ctrlFieldFuncselMask) >> RegisterGpio13ctrlFieldFuncselShift)
}

// SetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio13ctrlType) SetFuncsel(value RegisterGpio13ctrlFieldFuncselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio13ctrlFieldFuncselMask)|(uint32(value)<<RegisterGpio13ctrlFieldFuncselShift))
}

type RegisterGpio13ctrlFieldOutoverEnumType uint8

const (
	// RegisterGpio13ctrlFieldOutoverEnumNormal drive output from peripheral signal selected by funcsel
	RegisterGpio13ctrlFieldOutoverEnumNormal RegisterGpio13ctrlFieldOutoverEnumType = 0x0

	// RegisterGpio13ctrlFieldOutoverEnumInvert drive output from inverse of peripheral signal selected by funcsel
	RegisterGpio13ctrlFieldOutoverEnumInvert RegisterGpio13ctrlFieldOutoverEnumType = 0x1

	// RegisterGpio13ctrlFieldOutoverEnumLow drive output low
	RegisterGpio13ctrlFieldOutoverEnumLow RegisterGpio13ctrlFieldOutoverEnumType = 0x2

	// RegisterGpio13ctrlFieldOutoverEnumHigh drive output high
	RegisterGpio13ctrlFieldOutoverEnumHigh RegisterGpio13ctrlFieldOutoverEnumType = 0x3

	RegisterGpio13ctrlFieldOutoverShift = 8
	RegisterGpio13ctrlFieldOutoverMask  = 0x300
)

func (r *RegisterGpio13ctrlType) GetOutover() RegisterGpio13ctrlFieldOutoverEnumType {
	return RegisterGpio13ctrlFieldOutoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio13ctrlFieldOutoverMask) >> RegisterGpio13ctrlFieldOutoverShift)
}

func (r *RegisterGpio13ctrlType) SetOutover(value RegisterGpio13ctrlFieldOutoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio13ctrlFieldOutoverMask)|(uint32(value)<<RegisterGpio13ctrlFieldOutoverShift))
}

type RegisterGpio13ctrlFieldOeoverEnumType uint8

const (
	// RegisterGpio13ctrlFieldOeoverEnumNormal drive output enable from peripheral signal selected by funcsel
	RegisterGpio13ctrlFieldOeoverEnumNormal RegisterGpio13ctrlFieldOeoverEnumType = 0x0

	// RegisterGpio13ctrlFieldOeoverEnumInvert drive output enable from inverse of peripheral signal selected by funcsel
	RegisterGpio13ctrlFieldOeoverEnumInvert RegisterGpio13ctrlFieldOeoverEnumType = 0x1

	// RegisterGpio13ctrlFieldOeoverEnumDisable disable output
	RegisterGpio13ctrlFieldOeoverEnumDisable RegisterGpio13ctrlFieldOeoverEnumType = 0x2

	// RegisterGpio13ctrlFieldOeoverEnumEnable enable output
	RegisterGpio13ctrlFieldOeoverEnumEnable RegisterGpio13ctrlFieldOeoverEnumType = 0x3

	RegisterGpio13ctrlFieldOeoverShift = 12
	RegisterGpio13ctrlFieldOeoverMask  = 0x3000
)

func (r *RegisterGpio13ctrlType) GetOeover() RegisterGpio13ctrlFieldOeoverEnumType {
	return RegisterGpio13ctrlFieldOeoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio13ctrlFieldOeoverMask) >> RegisterGpio13ctrlFieldOeoverShift)
}

func (r *RegisterGpio13ctrlType) SetOeover(value RegisterGpio13ctrlFieldOeoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio13ctrlFieldOeoverMask)|(uint32(value)<<RegisterGpio13ctrlFieldOeoverShift))
}

type RegisterGpio13ctrlFieldInoverEnumType uint8

const (
	// RegisterGpio13ctrlFieldInoverEnumNormal don't invert the peri input
	RegisterGpio13ctrlFieldInoverEnumNormal RegisterGpio13ctrlFieldInoverEnumType = 0x0

	// RegisterGpio13ctrlFieldInoverEnumInvert invert the peri input
	RegisterGpio13ctrlFieldInoverEnumInvert RegisterGpio13ctrlFieldInoverEnumType = 0x1

	// RegisterGpio13ctrlFieldInoverEnumLow drive peri input low
	RegisterGpio13ctrlFieldInoverEnumLow RegisterGpio13ctrlFieldInoverEnumType = 0x2

	// RegisterGpio13ctrlFieldInoverEnumHigh drive peri input high
	RegisterGpio13ctrlFieldInoverEnumHigh RegisterGpio13ctrlFieldInoverEnumType = 0x3

	RegisterGpio13ctrlFieldInoverShift = 16
	RegisterGpio13ctrlFieldInoverMask  = 0x30000
)

func (r *RegisterGpio13ctrlType) GetInover() RegisterGpio13ctrlFieldInoverEnumType {
	return RegisterGpio13ctrlFieldInoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio13ctrlFieldInoverMask) >> RegisterGpio13ctrlFieldInoverShift)
}

func (r *RegisterGpio13ctrlType) SetInover(value RegisterGpio13ctrlFieldInoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio13ctrlFieldInoverMask)|(uint32(value)<<RegisterGpio13ctrlFieldInoverShift))
}

type RegisterGpio13ctrlFieldIrqoverEnumType uint8

const (
	// RegisterGpio13ctrlFieldIrqoverEnumNormal don't invert the interrupt
	RegisterGpio13ctrlFieldIrqoverEnumNormal RegisterGpio13ctrlFieldIrqoverEnumType = 0x0

	// RegisterGpio13ctrlFieldIrqoverEnumInvert invert the interrupt
	RegisterGpio13ctrlFieldIrqoverEnumInvert RegisterGpio13ctrlFieldIrqoverEnumType = 0x1

	// RegisterGpio13ctrlFieldIrqoverEnumLow drive interrupt low
	RegisterGpio13ctrlFieldIrqoverEnumLow RegisterGpio13ctrlFieldIrqoverEnumType = 0x2

	// RegisterGpio13ctrlFieldIrqoverEnumHigh drive interrupt high
	RegisterGpio13ctrlFieldIrqoverEnumHigh RegisterGpio13ctrlFieldIrqoverEnumType = 0x3

	RegisterGpio13ctrlFieldIrqoverShift = 28
	RegisterGpio13ctrlFieldIrqoverMask  = 0x30000000
)

func (r *RegisterGpio13ctrlType) GetIrqover() RegisterGpio13ctrlFieldIrqoverEnumType {
	return RegisterGpio13ctrlFieldIrqoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio13ctrlFieldIrqoverMask) >> RegisterGpio13ctrlFieldIrqoverShift)
}

func (r *RegisterGpio13ctrlType) SetIrqover(value RegisterGpio13ctrlFieldIrqoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio13ctrlFieldIrqoverMask)|(uint32(value)<<RegisterGpio13ctrlFieldIrqoverShift))
}

// RegisterGpio14statusType GPIO status
type RegisterGpio14statusType uint32

func (r *RegisterGpio14statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio14statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio14statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio14statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio14statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio14statusFieldOutfromperiShift = 8
	RegisterGpio14statusFieldOutfromperiMask  = 0x100
)

// GetOutfromperi output signal from selected peripheral, before register override is applied
func (r *RegisterGpio14statusType) GetOutfromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio14statusFieldOutfromperiMask) != 0
}

const (
	RegisterGpio14statusFieldOuttopadShift = 9
	RegisterGpio14statusFieldOuttopadMask  = 0x200
)

// GetOuttopad output signal to pad after register override is applied
func (r *RegisterGpio14statusType) GetOuttopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio14statusFieldOuttopadMask) != 0
}

const (
	RegisterGpio14statusFieldOefromperiShift = 12
	RegisterGpio14statusFieldOefromperiMask  = 0x1000
)

// GetOefromperi output enable from selected peripheral, before register override is applied
func (r *RegisterGpio14statusType) GetOefromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio14statusFieldOefromperiMask) != 0
}

const (
	RegisterGpio14statusFieldOetopadShift = 13
	RegisterGpio14statusFieldOetopadMask  = 0x2000
)

// GetOetopad output enable to pad after register override is applied
func (r *RegisterGpio14statusType) GetOetopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio14statusFieldOetopadMask) != 0
}

const (
	RegisterGpio14statusFieldInfrompadShift = 17
	RegisterGpio14statusFieldInfrompadMask  = 0x20000
)

// GetInfrompad input signal from pad, before override is applied
func (r *RegisterGpio14statusType) GetInfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio14statusFieldInfrompadMask) != 0
}

const (
	RegisterGpio14statusFieldIntoperiShift = 19
	RegisterGpio14statusFieldIntoperiMask  = 0x80000
)

// GetIntoperi input signal to peripheral, after override is applied
func (r *RegisterGpio14statusType) GetIntoperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio14statusFieldIntoperiMask) != 0
}

const (
	RegisterGpio14statusFieldIrqfrompadShift = 24
	RegisterGpio14statusFieldIrqfrompadMask  = 0x1000000
)

// GetIrqfrompad interrupt from pad before override is applied
func (r *RegisterGpio14statusType) GetIrqfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio14statusFieldIrqfrompadMask) != 0
}

const (
	RegisterGpio14statusFieldIrqtoprocShift = 26
	RegisterGpio14statusFieldIrqtoprocMask  = 0x4000000
)

// GetIrqtoproc interrupt to processors, after override is applied
func (r *RegisterGpio14statusType) GetIrqtoproc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio14statusFieldIrqtoprocMask) != 0
}

// RegisterGpio14ctrlType GPIO control including function select and overrides.
type RegisterGpio14ctrlType uint32

func (r *RegisterGpio14ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio14ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio14ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio14ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio14ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpio14ctrlFieldFuncselEnumType uint8

const (
	RegisterGpio14ctrlFieldFuncselEnumSpi1_sclk             RegisterGpio14ctrlFieldFuncselEnumType = 0x1
	RegisterGpio14ctrlFieldFuncselEnumUart0_cts             RegisterGpio14ctrlFieldFuncselEnumType = 0x2
	RegisterGpio14ctrlFieldFuncselEnumI2c1_sda              RegisterGpio14ctrlFieldFuncselEnumType = 0x3
	RegisterGpio14ctrlFieldFuncselEnumPwm_a_7               RegisterGpio14ctrlFieldFuncselEnumType = 0x4
	RegisterGpio14ctrlFieldFuncselEnumSio_14                RegisterGpio14ctrlFieldFuncselEnumType = 0x5
	RegisterGpio14ctrlFieldFuncselEnumPio0_14               RegisterGpio14ctrlFieldFuncselEnumType = 0x6
	RegisterGpio14ctrlFieldFuncselEnumPio1_14               RegisterGpio14ctrlFieldFuncselEnumType = 0x7
	RegisterGpio14ctrlFieldFuncselEnumUsb_muxing_extphy_vmo RegisterGpio14ctrlFieldFuncselEnumType = 0x8
	RegisterGpio14ctrlFieldFuncselEnumUsb_muxing_vbus_en    RegisterGpio14ctrlFieldFuncselEnumType = 0x9
	RegisterGpio14ctrlFieldFuncselEnumNull                  RegisterGpio14ctrlFieldFuncselEnumType = 0x1f

	RegisterGpio14ctrlFieldFuncselShift = 0
	RegisterGpio14ctrlFieldFuncselMask  = 0x1f
)

// GetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio14ctrlType) GetFuncsel() RegisterGpio14ctrlFieldFuncselEnumType {
	return RegisterGpio14ctrlFieldFuncselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio14ctrlFieldFuncselMask) >> RegisterGpio14ctrlFieldFuncselShift)
}

// SetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio14ctrlType) SetFuncsel(value RegisterGpio14ctrlFieldFuncselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio14ctrlFieldFuncselMask)|(uint32(value)<<RegisterGpio14ctrlFieldFuncselShift))
}

type RegisterGpio14ctrlFieldOutoverEnumType uint8

const (
	// RegisterGpio14ctrlFieldOutoverEnumNormal drive output from peripheral signal selected by funcsel
	RegisterGpio14ctrlFieldOutoverEnumNormal RegisterGpio14ctrlFieldOutoverEnumType = 0x0

	// RegisterGpio14ctrlFieldOutoverEnumInvert drive output from inverse of peripheral signal selected by funcsel
	RegisterGpio14ctrlFieldOutoverEnumInvert RegisterGpio14ctrlFieldOutoverEnumType = 0x1

	// RegisterGpio14ctrlFieldOutoverEnumLow drive output low
	RegisterGpio14ctrlFieldOutoverEnumLow RegisterGpio14ctrlFieldOutoverEnumType = 0x2

	// RegisterGpio14ctrlFieldOutoverEnumHigh drive output high
	RegisterGpio14ctrlFieldOutoverEnumHigh RegisterGpio14ctrlFieldOutoverEnumType = 0x3

	RegisterGpio14ctrlFieldOutoverShift = 8
	RegisterGpio14ctrlFieldOutoverMask  = 0x300
)

func (r *RegisterGpio14ctrlType) GetOutover() RegisterGpio14ctrlFieldOutoverEnumType {
	return RegisterGpio14ctrlFieldOutoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio14ctrlFieldOutoverMask) >> RegisterGpio14ctrlFieldOutoverShift)
}

func (r *RegisterGpio14ctrlType) SetOutover(value RegisterGpio14ctrlFieldOutoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio14ctrlFieldOutoverMask)|(uint32(value)<<RegisterGpio14ctrlFieldOutoverShift))
}

type RegisterGpio14ctrlFieldOeoverEnumType uint8

const (
	// RegisterGpio14ctrlFieldOeoverEnumNormal drive output enable from peripheral signal selected by funcsel
	RegisterGpio14ctrlFieldOeoverEnumNormal RegisterGpio14ctrlFieldOeoverEnumType = 0x0

	// RegisterGpio14ctrlFieldOeoverEnumInvert drive output enable from inverse of peripheral signal selected by funcsel
	RegisterGpio14ctrlFieldOeoverEnumInvert RegisterGpio14ctrlFieldOeoverEnumType = 0x1

	// RegisterGpio14ctrlFieldOeoverEnumDisable disable output
	RegisterGpio14ctrlFieldOeoverEnumDisable RegisterGpio14ctrlFieldOeoverEnumType = 0x2

	// RegisterGpio14ctrlFieldOeoverEnumEnable enable output
	RegisterGpio14ctrlFieldOeoverEnumEnable RegisterGpio14ctrlFieldOeoverEnumType = 0x3

	RegisterGpio14ctrlFieldOeoverShift = 12
	RegisterGpio14ctrlFieldOeoverMask  = 0x3000
)

func (r *RegisterGpio14ctrlType) GetOeover() RegisterGpio14ctrlFieldOeoverEnumType {
	return RegisterGpio14ctrlFieldOeoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio14ctrlFieldOeoverMask) >> RegisterGpio14ctrlFieldOeoverShift)
}

func (r *RegisterGpio14ctrlType) SetOeover(value RegisterGpio14ctrlFieldOeoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio14ctrlFieldOeoverMask)|(uint32(value)<<RegisterGpio14ctrlFieldOeoverShift))
}

type RegisterGpio14ctrlFieldInoverEnumType uint8

const (
	// RegisterGpio14ctrlFieldInoverEnumNormal don't invert the peri input
	RegisterGpio14ctrlFieldInoverEnumNormal RegisterGpio14ctrlFieldInoverEnumType = 0x0

	// RegisterGpio14ctrlFieldInoverEnumInvert invert the peri input
	RegisterGpio14ctrlFieldInoverEnumInvert RegisterGpio14ctrlFieldInoverEnumType = 0x1

	// RegisterGpio14ctrlFieldInoverEnumLow drive peri input low
	RegisterGpio14ctrlFieldInoverEnumLow RegisterGpio14ctrlFieldInoverEnumType = 0x2

	// RegisterGpio14ctrlFieldInoverEnumHigh drive peri input high
	RegisterGpio14ctrlFieldInoverEnumHigh RegisterGpio14ctrlFieldInoverEnumType = 0x3

	RegisterGpio14ctrlFieldInoverShift = 16
	RegisterGpio14ctrlFieldInoverMask  = 0x30000
)

func (r *RegisterGpio14ctrlType) GetInover() RegisterGpio14ctrlFieldInoverEnumType {
	return RegisterGpio14ctrlFieldInoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio14ctrlFieldInoverMask) >> RegisterGpio14ctrlFieldInoverShift)
}

func (r *RegisterGpio14ctrlType) SetInover(value RegisterGpio14ctrlFieldInoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio14ctrlFieldInoverMask)|(uint32(value)<<RegisterGpio14ctrlFieldInoverShift))
}

type RegisterGpio14ctrlFieldIrqoverEnumType uint8

const (
	// RegisterGpio14ctrlFieldIrqoverEnumNormal don't invert the interrupt
	RegisterGpio14ctrlFieldIrqoverEnumNormal RegisterGpio14ctrlFieldIrqoverEnumType = 0x0

	// RegisterGpio14ctrlFieldIrqoverEnumInvert invert the interrupt
	RegisterGpio14ctrlFieldIrqoverEnumInvert RegisterGpio14ctrlFieldIrqoverEnumType = 0x1

	// RegisterGpio14ctrlFieldIrqoverEnumLow drive interrupt low
	RegisterGpio14ctrlFieldIrqoverEnumLow RegisterGpio14ctrlFieldIrqoverEnumType = 0x2

	// RegisterGpio14ctrlFieldIrqoverEnumHigh drive interrupt high
	RegisterGpio14ctrlFieldIrqoverEnumHigh RegisterGpio14ctrlFieldIrqoverEnumType = 0x3

	RegisterGpio14ctrlFieldIrqoverShift = 28
	RegisterGpio14ctrlFieldIrqoverMask  = 0x30000000
)

func (r *RegisterGpio14ctrlType) GetIrqover() RegisterGpio14ctrlFieldIrqoverEnumType {
	return RegisterGpio14ctrlFieldIrqoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio14ctrlFieldIrqoverMask) >> RegisterGpio14ctrlFieldIrqoverShift)
}

func (r *RegisterGpio14ctrlType) SetIrqover(value RegisterGpio14ctrlFieldIrqoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio14ctrlFieldIrqoverMask)|(uint32(value)<<RegisterGpio14ctrlFieldIrqoverShift))
}

// RegisterGpio15statusType GPIO status
type RegisterGpio15statusType uint32

func (r *RegisterGpio15statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio15statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio15statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio15statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio15statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio15statusFieldOutfromperiShift = 8
	RegisterGpio15statusFieldOutfromperiMask  = 0x100
)

// GetOutfromperi output signal from selected peripheral, before register override is applied
func (r *RegisterGpio15statusType) GetOutfromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio15statusFieldOutfromperiMask) != 0
}

const (
	RegisterGpio15statusFieldOuttopadShift = 9
	RegisterGpio15statusFieldOuttopadMask  = 0x200
)

// GetOuttopad output signal to pad after register override is applied
func (r *RegisterGpio15statusType) GetOuttopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio15statusFieldOuttopadMask) != 0
}

const (
	RegisterGpio15statusFieldOefromperiShift = 12
	RegisterGpio15statusFieldOefromperiMask  = 0x1000
)

// GetOefromperi output enable from selected peripheral, before register override is applied
func (r *RegisterGpio15statusType) GetOefromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio15statusFieldOefromperiMask) != 0
}

const (
	RegisterGpio15statusFieldOetopadShift = 13
	RegisterGpio15statusFieldOetopadMask  = 0x2000
)

// GetOetopad output enable to pad after register override is applied
func (r *RegisterGpio15statusType) GetOetopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio15statusFieldOetopadMask) != 0
}

const (
	RegisterGpio15statusFieldInfrompadShift = 17
	RegisterGpio15statusFieldInfrompadMask  = 0x20000
)

// GetInfrompad input signal from pad, before override is applied
func (r *RegisterGpio15statusType) GetInfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio15statusFieldInfrompadMask) != 0
}

const (
	RegisterGpio15statusFieldIntoperiShift = 19
	RegisterGpio15statusFieldIntoperiMask  = 0x80000
)

// GetIntoperi input signal to peripheral, after override is applied
func (r *RegisterGpio15statusType) GetIntoperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio15statusFieldIntoperiMask) != 0
}

const (
	RegisterGpio15statusFieldIrqfrompadShift = 24
	RegisterGpio15statusFieldIrqfrompadMask  = 0x1000000
)

// GetIrqfrompad interrupt from pad before override is applied
func (r *RegisterGpio15statusType) GetIrqfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio15statusFieldIrqfrompadMask) != 0
}

const (
	RegisterGpio15statusFieldIrqtoprocShift = 26
	RegisterGpio15statusFieldIrqtoprocMask  = 0x4000000
)

// GetIrqtoproc interrupt to processors, after override is applied
func (r *RegisterGpio15statusType) GetIrqtoproc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio15statusFieldIrqtoprocMask) != 0
}

// RegisterGpio15ctrlType GPIO control including function select and overrides.
type RegisterGpio15ctrlType uint32

func (r *RegisterGpio15ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio15ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio15ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio15ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio15ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpio15ctrlFieldFuncselEnumType uint8

const (
	RegisterGpio15ctrlFieldFuncselEnumSpi1_tx                    RegisterGpio15ctrlFieldFuncselEnumType = 0x1
	RegisterGpio15ctrlFieldFuncselEnumUart0_rts                  RegisterGpio15ctrlFieldFuncselEnumType = 0x2
	RegisterGpio15ctrlFieldFuncselEnumI2c1_scl                   RegisterGpio15ctrlFieldFuncselEnumType = 0x3
	RegisterGpio15ctrlFieldFuncselEnumPwm_b_7                    RegisterGpio15ctrlFieldFuncselEnumType = 0x4
	RegisterGpio15ctrlFieldFuncselEnumSio_15                     RegisterGpio15ctrlFieldFuncselEnumType = 0x5
	RegisterGpio15ctrlFieldFuncselEnumPio0_15                    RegisterGpio15ctrlFieldFuncselEnumType = 0x6
	RegisterGpio15ctrlFieldFuncselEnumPio1_15                    RegisterGpio15ctrlFieldFuncselEnumType = 0x7
	RegisterGpio15ctrlFieldFuncselEnumUsb_muxing_digital_dp      RegisterGpio15ctrlFieldFuncselEnumType = 0x8
	RegisterGpio15ctrlFieldFuncselEnumUsb_muxing_overcurr_detect RegisterGpio15ctrlFieldFuncselEnumType = 0x9
	RegisterGpio15ctrlFieldFuncselEnumNull                       RegisterGpio15ctrlFieldFuncselEnumType = 0x1f

	RegisterGpio15ctrlFieldFuncselShift = 0
	RegisterGpio15ctrlFieldFuncselMask  = 0x1f
)

// GetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio15ctrlType) GetFuncsel() RegisterGpio15ctrlFieldFuncselEnumType {
	return RegisterGpio15ctrlFieldFuncselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio15ctrlFieldFuncselMask) >> RegisterGpio15ctrlFieldFuncselShift)
}

// SetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio15ctrlType) SetFuncsel(value RegisterGpio15ctrlFieldFuncselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio15ctrlFieldFuncselMask)|(uint32(value)<<RegisterGpio15ctrlFieldFuncselShift))
}

type RegisterGpio15ctrlFieldOutoverEnumType uint8

const (
	// RegisterGpio15ctrlFieldOutoverEnumNormal drive output from peripheral signal selected by funcsel
	RegisterGpio15ctrlFieldOutoverEnumNormal RegisterGpio15ctrlFieldOutoverEnumType = 0x0

	// RegisterGpio15ctrlFieldOutoverEnumInvert drive output from inverse of peripheral signal selected by funcsel
	RegisterGpio15ctrlFieldOutoverEnumInvert RegisterGpio15ctrlFieldOutoverEnumType = 0x1

	// RegisterGpio15ctrlFieldOutoverEnumLow drive output low
	RegisterGpio15ctrlFieldOutoverEnumLow RegisterGpio15ctrlFieldOutoverEnumType = 0x2

	// RegisterGpio15ctrlFieldOutoverEnumHigh drive output high
	RegisterGpio15ctrlFieldOutoverEnumHigh RegisterGpio15ctrlFieldOutoverEnumType = 0x3

	RegisterGpio15ctrlFieldOutoverShift = 8
	RegisterGpio15ctrlFieldOutoverMask  = 0x300
)

func (r *RegisterGpio15ctrlType) GetOutover() RegisterGpio15ctrlFieldOutoverEnumType {
	return RegisterGpio15ctrlFieldOutoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio15ctrlFieldOutoverMask) >> RegisterGpio15ctrlFieldOutoverShift)
}

func (r *RegisterGpio15ctrlType) SetOutover(value RegisterGpio15ctrlFieldOutoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio15ctrlFieldOutoverMask)|(uint32(value)<<RegisterGpio15ctrlFieldOutoverShift))
}

type RegisterGpio15ctrlFieldOeoverEnumType uint8

const (
	// RegisterGpio15ctrlFieldOeoverEnumNormal drive output enable from peripheral signal selected by funcsel
	RegisterGpio15ctrlFieldOeoverEnumNormal RegisterGpio15ctrlFieldOeoverEnumType = 0x0

	// RegisterGpio15ctrlFieldOeoverEnumInvert drive output enable from inverse of peripheral signal selected by funcsel
	RegisterGpio15ctrlFieldOeoverEnumInvert RegisterGpio15ctrlFieldOeoverEnumType = 0x1

	// RegisterGpio15ctrlFieldOeoverEnumDisable disable output
	RegisterGpio15ctrlFieldOeoverEnumDisable RegisterGpio15ctrlFieldOeoverEnumType = 0x2

	// RegisterGpio15ctrlFieldOeoverEnumEnable enable output
	RegisterGpio15ctrlFieldOeoverEnumEnable RegisterGpio15ctrlFieldOeoverEnumType = 0x3

	RegisterGpio15ctrlFieldOeoverShift = 12
	RegisterGpio15ctrlFieldOeoverMask  = 0x3000
)

func (r *RegisterGpio15ctrlType) GetOeover() RegisterGpio15ctrlFieldOeoverEnumType {
	return RegisterGpio15ctrlFieldOeoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio15ctrlFieldOeoverMask) >> RegisterGpio15ctrlFieldOeoverShift)
}

func (r *RegisterGpio15ctrlType) SetOeover(value RegisterGpio15ctrlFieldOeoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio15ctrlFieldOeoverMask)|(uint32(value)<<RegisterGpio15ctrlFieldOeoverShift))
}

type RegisterGpio15ctrlFieldInoverEnumType uint8

const (
	// RegisterGpio15ctrlFieldInoverEnumNormal don't invert the peri input
	RegisterGpio15ctrlFieldInoverEnumNormal RegisterGpio15ctrlFieldInoverEnumType = 0x0

	// RegisterGpio15ctrlFieldInoverEnumInvert invert the peri input
	RegisterGpio15ctrlFieldInoverEnumInvert RegisterGpio15ctrlFieldInoverEnumType = 0x1

	// RegisterGpio15ctrlFieldInoverEnumLow drive peri input low
	RegisterGpio15ctrlFieldInoverEnumLow RegisterGpio15ctrlFieldInoverEnumType = 0x2

	// RegisterGpio15ctrlFieldInoverEnumHigh drive peri input high
	RegisterGpio15ctrlFieldInoverEnumHigh RegisterGpio15ctrlFieldInoverEnumType = 0x3

	RegisterGpio15ctrlFieldInoverShift = 16
	RegisterGpio15ctrlFieldInoverMask  = 0x30000
)

func (r *RegisterGpio15ctrlType) GetInover() RegisterGpio15ctrlFieldInoverEnumType {
	return RegisterGpio15ctrlFieldInoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio15ctrlFieldInoverMask) >> RegisterGpio15ctrlFieldInoverShift)
}

func (r *RegisterGpio15ctrlType) SetInover(value RegisterGpio15ctrlFieldInoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio15ctrlFieldInoverMask)|(uint32(value)<<RegisterGpio15ctrlFieldInoverShift))
}

type RegisterGpio15ctrlFieldIrqoverEnumType uint8

const (
	// RegisterGpio15ctrlFieldIrqoverEnumNormal don't invert the interrupt
	RegisterGpio15ctrlFieldIrqoverEnumNormal RegisterGpio15ctrlFieldIrqoverEnumType = 0x0

	// RegisterGpio15ctrlFieldIrqoverEnumInvert invert the interrupt
	RegisterGpio15ctrlFieldIrqoverEnumInvert RegisterGpio15ctrlFieldIrqoverEnumType = 0x1

	// RegisterGpio15ctrlFieldIrqoverEnumLow drive interrupt low
	RegisterGpio15ctrlFieldIrqoverEnumLow RegisterGpio15ctrlFieldIrqoverEnumType = 0x2

	// RegisterGpio15ctrlFieldIrqoverEnumHigh drive interrupt high
	RegisterGpio15ctrlFieldIrqoverEnumHigh RegisterGpio15ctrlFieldIrqoverEnumType = 0x3

	RegisterGpio15ctrlFieldIrqoverShift = 28
	RegisterGpio15ctrlFieldIrqoverMask  = 0x30000000
)

func (r *RegisterGpio15ctrlType) GetIrqover() RegisterGpio15ctrlFieldIrqoverEnumType {
	return RegisterGpio15ctrlFieldIrqoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio15ctrlFieldIrqoverMask) >> RegisterGpio15ctrlFieldIrqoverShift)
}

func (r *RegisterGpio15ctrlType) SetIrqover(value RegisterGpio15ctrlFieldIrqoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio15ctrlFieldIrqoverMask)|(uint32(value)<<RegisterGpio15ctrlFieldIrqoverShift))
}

// RegisterGpio16statusType GPIO status
type RegisterGpio16statusType uint32

func (r *RegisterGpio16statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio16statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio16statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio16statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio16statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio16statusFieldOutfromperiShift = 8
	RegisterGpio16statusFieldOutfromperiMask  = 0x100
)

// GetOutfromperi output signal from selected peripheral, before register override is applied
func (r *RegisterGpio16statusType) GetOutfromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio16statusFieldOutfromperiMask) != 0
}

const (
	RegisterGpio16statusFieldOuttopadShift = 9
	RegisterGpio16statusFieldOuttopadMask  = 0x200
)

// GetOuttopad output signal to pad after register override is applied
func (r *RegisterGpio16statusType) GetOuttopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio16statusFieldOuttopadMask) != 0
}

const (
	RegisterGpio16statusFieldOefromperiShift = 12
	RegisterGpio16statusFieldOefromperiMask  = 0x1000
)

// GetOefromperi output enable from selected peripheral, before register override is applied
func (r *RegisterGpio16statusType) GetOefromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio16statusFieldOefromperiMask) != 0
}

const (
	RegisterGpio16statusFieldOetopadShift = 13
	RegisterGpio16statusFieldOetopadMask  = 0x2000
)

// GetOetopad output enable to pad after register override is applied
func (r *RegisterGpio16statusType) GetOetopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio16statusFieldOetopadMask) != 0
}

const (
	RegisterGpio16statusFieldInfrompadShift = 17
	RegisterGpio16statusFieldInfrompadMask  = 0x20000
)

// GetInfrompad input signal from pad, before override is applied
func (r *RegisterGpio16statusType) GetInfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio16statusFieldInfrompadMask) != 0
}

const (
	RegisterGpio16statusFieldIntoperiShift = 19
	RegisterGpio16statusFieldIntoperiMask  = 0x80000
)

// GetIntoperi input signal to peripheral, after override is applied
func (r *RegisterGpio16statusType) GetIntoperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio16statusFieldIntoperiMask) != 0
}

const (
	RegisterGpio16statusFieldIrqfrompadShift = 24
	RegisterGpio16statusFieldIrqfrompadMask  = 0x1000000
)

// GetIrqfrompad interrupt from pad before override is applied
func (r *RegisterGpio16statusType) GetIrqfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio16statusFieldIrqfrompadMask) != 0
}

const (
	RegisterGpio16statusFieldIrqtoprocShift = 26
	RegisterGpio16statusFieldIrqtoprocMask  = 0x4000000
)

// GetIrqtoproc interrupt to processors, after override is applied
func (r *RegisterGpio16statusType) GetIrqtoproc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio16statusFieldIrqtoprocMask) != 0
}

// RegisterGpio16ctrlType GPIO control including function select and overrides.
type RegisterGpio16ctrlType uint32

func (r *RegisterGpio16ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio16ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio16ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio16ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio16ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpio16ctrlFieldFuncselEnumType uint8

const (
	RegisterGpio16ctrlFieldFuncselEnumSpi0_rx                RegisterGpio16ctrlFieldFuncselEnumType = 0x1
	RegisterGpio16ctrlFieldFuncselEnumUart0_tx               RegisterGpio16ctrlFieldFuncselEnumType = 0x2
	RegisterGpio16ctrlFieldFuncselEnumI2c0_sda               RegisterGpio16ctrlFieldFuncselEnumType = 0x3
	RegisterGpio16ctrlFieldFuncselEnumPwm_a_0                RegisterGpio16ctrlFieldFuncselEnumType = 0x4
	RegisterGpio16ctrlFieldFuncselEnumSio_16                 RegisterGpio16ctrlFieldFuncselEnumType = 0x5
	RegisterGpio16ctrlFieldFuncselEnumPio0_16                RegisterGpio16ctrlFieldFuncselEnumType = 0x6
	RegisterGpio16ctrlFieldFuncselEnumPio1_16                RegisterGpio16ctrlFieldFuncselEnumType = 0x7
	RegisterGpio16ctrlFieldFuncselEnumUsb_muxing_digital_dm  RegisterGpio16ctrlFieldFuncselEnumType = 0x8
	RegisterGpio16ctrlFieldFuncselEnumUsb_muxing_vbus_detect RegisterGpio16ctrlFieldFuncselEnumType = 0x9
	RegisterGpio16ctrlFieldFuncselEnumNull                   RegisterGpio16ctrlFieldFuncselEnumType = 0x1f

	RegisterGpio16ctrlFieldFuncselShift = 0
	RegisterGpio16ctrlFieldFuncselMask  = 0x1f
)

// GetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio16ctrlType) GetFuncsel() RegisterGpio16ctrlFieldFuncselEnumType {
	return RegisterGpio16ctrlFieldFuncselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio16ctrlFieldFuncselMask) >> RegisterGpio16ctrlFieldFuncselShift)
}

// SetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio16ctrlType) SetFuncsel(value RegisterGpio16ctrlFieldFuncselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio16ctrlFieldFuncselMask)|(uint32(value)<<RegisterGpio16ctrlFieldFuncselShift))
}

type RegisterGpio16ctrlFieldOutoverEnumType uint8

const (
	// RegisterGpio16ctrlFieldOutoverEnumNormal drive output from peripheral signal selected by funcsel
	RegisterGpio16ctrlFieldOutoverEnumNormal RegisterGpio16ctrlFieldOutoverEnumType = 0x0

	// RegisterGpio16ctrlFieldOutoverEnumInvert drive output from inverse of peripheral signal selected by funcsel
	RegisterGpio16ctrlFieldOutoverEnumInvert RegisterGpio16ctrlFieldOutoverEnumType = 0x1

	// RegisterGpio16ctrlFieldOutoverEnumLow drive output low
	RegisterGpio16ctrlFieldOutoverEnumLow RegisterGpio16ctrlFieldOutoverEnumType = 0x2

	// RegisterGpio16ctrlFieldOutoverEnumHigh drive output high
	RegisterGpio16ctrlFieldOutoverEnumHigh RegisterGpio16ctrlFieldOutoverEnumType = 0x3

	RegisterGpio16ctrlFieldOutoverShift = 8
	RegisterGpio16ctrlFieldOutoverMask  = 0x300
)

func (r *RegisterGpio16ctrlType) GetOutover() RegisterGpio16ctrlFieldOutoverEnumType {
	return RegisterGpio16ctrlFieldOutoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio16ctrlFieldOutoverMask) >> RegisterGpio16ctrlFieldOutoverShift)
}

func (r *RegisterGpio16ctrlType) SetOutover(value RegisterGpio16ctrlFieldOutoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio16ctrlFieldOutoverMask)|(uint32(value)<<RegisterGpio16ctrlFieldOutoverShift))
}

type RegisterGpio16ctrlFieldOeoverEnumType uint8

const (
	// RegisterGpio16ctrlFieldOeoverEnumNormal drive output enable from peripheral signal selected by funcsel
	RegisterGpio16ctrlFieldOeoverEnumNormal RegisterGpio16ctrlFieldOeoverEnumType = 0x0

	// RegisterGpio16ctrlFieldOeoverEnumInvert drive output enable from inverse of peripheral signal selected by funcsel
	RegisterGpio16ctrlFieldOeoverEnumInvert RegisterGpio16ctrlFieldOeoverEnumType = 0x1

	// RegisterGpio16ctrlFieldOeoverEnumDisable disable output
	RegisterGpio16ctrlFieldOeoverEnumDisable RegisterGpio16ctrlFieldOeoverEnumType = 0x2

	// RegisterGpio16ctrlFieldOeoverEnumEnable enable output
	RegisterGpio16ctrlFieldOeoverEnumEnable RegisterGpio16ctrlFieldOeoverEnumType = 0x3

	RegisterGpio16ctrlFieldOeoverShift = 12
	RegisterGpio16ctrlFieldOeoverMask  = 0x3000
)

func (r *RegisterGpio16ctrlType) GetOeover() RegisterGpio16ctrlFieldOeoverEnumType {
	return RegisterGpio16ctrlFieldOeoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio16ctrlFieldOeoverMask) >> RegisterGpio16ctrlFieldOeoverShift)
}

func (r *RegisterGpio16ctrlType) SetOeover(value RegisterGpio16ctrlFieldOeoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio16ctrlFieldOeoverMask)|(uint32(value)<<RegisterGpio16ctrlFieldOeoverShift))
}

type RegisterGpio16ctrlFieldInoverEnumType uint8

const (
	// RegisterGpio16ctrlFieldInoverEnumNormal don't invert the peri input
	RegisterGpio16ctrlFieldInoverEnumNormal RegisterGpio16ctrlFieldInoverEnumType = 0x0

	// RegisterGpio16ctrlFieldInoverEnumInvert invert the peri input
	RegisterGpio16ctrlFieldInoverEnumInvert RegisterGpio16ctrlFieldInoverEnumType = 0x1

	// RegisterGpio16ctrlFieldInoverEnumLow drive peri input low
	RegisterGpio16ctrlFieldInoverEnumLow RegisterGpio16ctrlFieldInoverEnumType = 0x2

	// RegisterGpio16ctrlFieldInoverEnumHigh drive peri input high
	RegisterGpio16ctrlFieldInoverEnumHigh RegisterGpio16ctrlFieldInoverEnumType = 0x3

	RegisterGpio16ctrlFieldInoverShift = 16
	RegisterGpio16ctrlFieldInoverMask  = 0x30000
)

func (r *RegisterGpio16ctrlType) GetInover() RegisterGpio16ctrlFieldInoverEnumType {
	return RegisterGpio16ctrlFieldInoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio16ctrlFieldInoverMask) >> RegisterGpio16ctrlFieldInoverShift)
}

func (r *RegisterGpio16ctrlType) SetInover(value RegisterGpio16ctrlFieldInoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio16ctrlFieldInoverMask)|(uint32(value)<<RegisterGpio16ctrlFieldInoverShift))
}

type RegisterGpio16ctrlFieldIrqoverEnumType uint8

const (
	// RegisterGpio16ctrlFieldIrqoverEnumNormal don't invert the interrupt
	RegisterGpio16ctrlFieldIrqoverEnumNormal RegisterGpio16ctrlFieldIrqoverEnumType = 0x0

	// RegisterGpio16ctrlFieldIrqoverEnumInvert invert the interrupt
	RegisterGpio16ctrlFieldIrqoverEnumInvert RegisterGpio16ctrlFieldIrqoverEnumType = 0x1

	// RegisterGpio16ctrlFieldIrqoverEnumLow drive interrupt low
	RegisterGpio16ctrlFieldIrqoverEnumLow RegisterGpio16ctrlFieldIrqoverEnumType = 0x2

	// RegisterGpio16ctrlFieldIrqoverEnumHigh drive interrupt high
	RegisterGpio16ctrlFieldIrqoverEnumHigh RegisterGpio16ctrlFieldIrqoverEnumType = 0x3

	RegisterGpio16ctrlFieldIrqoverShift = 28
	RegisterGpio16ctrlFieldIrqoverMask  = 0x30000000
)

func (r *RegisterGpio16ctrlType) GetIrqover() RegisterGpio16ctrlFieldIrqoverEnumType {
	return RegisterGpio16ctrlFieldIrqoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio16ctrlFieldIrqoverMask) >> RegisterGpio16ctrlFieldIrqoverShift)
}

func (r *RegisterGpio16ctrlType) SetIrqover(value RegisterGpio16ctrlFieldIrqoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio16ctrlFieldIrqoverMask)|(uint32(value)<<RegisterGpio16ctrlFieldIrqoverShift))
}

// RegisterGpio17statusType GPIO status
type RegisterGpio17statusType uint32

func (r *RegisterGpio17statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio17statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio17statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio17statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio17statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio17statusFieldOutfromperiShift = 8
	RegisterGpio17statusFieldOutfromperiMask  = 0x100
)

// GetOutfromperi output signal from selected peripheral, before register override is applied
func (r *RegisterGpio17statusType) GetOutfromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio17statusFieldOutfromperiMask) != 0
}

const (
	RegisterGpio17statusFieldOuttopadShift = 9
	RegisterGpio17statusFieldOuttopadMask  = 0x200
)

// GetOuttopad output signal to pad after register override is applied
func (r *RegisterGpio17statusType) GetOuttopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio17statusFieldOuttopadMask) != 0
}

const (
	RegisterGpio17statusFieldOefromperiShift = 12
	RegisterGpio17statusFieldOefromperiMask  = 0x1000
)

// GetOefromperi output enable from selected peripheral, before register override is applied
func (r *RegisterGpio17statusType) GetOefromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio17statusFieldOefromperiMask) != 0
}

const (
	RegisterGpio17statusFieldOetopadShift = 13
	RegisterGpio17statusFieldOetopadMask  = 0x2000
)

// GetOetopad output enable to pad after register override is applied
func (r *RegisterGpio17statusType) GetOetopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio17statusFieldOetopadMask) != 0
}

const (
	RegisterGpio17statusFieldInfrompadShift = 17
	RegisterGpio17statusFieldInfrompadMask  = 0x20000
)

// GetInfrompad input signal from pad, before override is applied
func (r *RegisterGpio17statusType) GetInfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio17statusFieldInfrompadMask) != 0
}

const (
	RegisterGpio17statusFieldIntoperiShift = 19
	RegisterGpio17statusFieldIntoperiMask  = 0x80000
)

// GetIntoperi input signal to peripheral, after override is applied
func (r *RegisterGpio17statusType) GetIntoperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio17statusFieldIntoperiMask) != 0
}

const (
	RegisterGpio17statusFieldIrqfrompadShift = 24
	RegisterGpio17statusFieldIrqfrompadMask  = 0x1000000
)

// GetIrqfrompad interrupt from pad before override is applied
func (r *RegisterGpio17statusType) GetIrqfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio17statusFieldIrqfrompadMask) != 0
}

const (
	RegisterGpio17statusFieldIrqtoprocShift = 26
	RegisterGpio17statusFieldIrqtoprocMask  = 0x4000000
)

// GetIrqtoproc interrupt to processors, after override is applied
func (r *RegisterGpio17statusType) GetIrqtoproc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio17statusFieldIrqtoprocMask) != 0
}

// RegisterGpio17ctrlType GPIO control including function select and overrides.
type RegisterGpio17ctrlType uint32

func (r *RegisterGpio17ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio17ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio17ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio17ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio17ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpio17ctrlFieldFuncselEnumType uint8

const (
	RegisterGpio17ctrlFieldFuncselEnumSpi0_ss_n          RegisterGpio17ctrlFieldFuncselEnumType = 0x1
	RegisterGpio17ctrlFieldFuncselEnumUart0_rx           RegisterGpio17ctrlFieldFuncselEnumType = 0x2
	RegisterGpio17ctrlFieldFuncselEnumI2c0_scl           RegisterGpio17ctrlFieldFuncselEnumType = 0x3
	RegisterGpio17ctrlFieldFuncselEnumPwm_b_0            RegisterGpio17ctrlFieldFuncselEnumType = 0x4
	RegisterGpio17ctrlFieldFuncselEnumSio_17             RegisterGpio17ctrlFieldFuncselEnumType = 0x5
	RegisterGpio17ctrlFieldFuncselEnumPio0_17            RegisterGpio17ctrlFieldFuncselEnumType = 0x6
	RegisterGpio17ctrlFieldFuncselEnumPio1_17            RegisterGpio17ctrlFieldFuncselEnumType = 0x7
	RegisterGpio17ctrlFieldFuncselEnumUsb_muxing_vbus_en RegisterGpio17ctrlFieldFuncselEnumType = 0x9
	RegisterGpio17ctrlFieldFuncselEnumNull               RegisterGpio17ctrlFieldFuncselEnumType = 0x1f

	RegisterGpio17ctrlFieldFuncselShift = 0
	RegisterGpio17ctrlFieldFuncselMask  = 0x1f
)

// GetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio17ctrlType) GetFuncsel() RegisterGpio17ctrlFieldFuncselEnumType {
	return RegisterGpio17ctrlFieldFuncselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio17ctrlFieldFuncselMask) >> RegisterGpio17ctrlFieldFuncselShift)
}

// SetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio17ctrlType) SetFuncsel(value RegisterGpio17ctrlFieldFuncselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio17ctrlFieldFuncselMask)|(uint32(value)<<RegisterGpio17ctrlFieldFuncselShift))
}

type RegisterGpio17ctrlFieldOutoverEnumType uint8

const (
	// RegisterGpio17ctrlFieldOutoverEnumNormal drive output from peripheral signal selected by funcsel
	RegisterGpio17ctrlFieldOutoverEnumNormal RegisterGpio17ctrlFieldOutoverEnumType = 0x0

	// RegisterGpio17ctrlFieldOutoverEnumInvert drive output from inverse of peripheral signal selected by funcsel
	RegisterGpio17ctrlFieldOutoverEnumInvert RegisterGpio17ctrlFieldOutoverEnumType = 0x1

	// RegisterGpio17ctrlFieldOutoverEnumLow drive output low
	RegisterGpio17ctrlFieldOutoverEnumLow RegisterGpio17ctrlFieldOutoverEnumType = 0x2

	// RegisterGpio17ctrlFieldOutoverEnumHigh drive output high
	RegisterGpio17ctrlFieldOutoverEnumHigh RegisterGpio17ctrlFieldOutoverEnumType = 0x3

	RegisterGpio17ctrlFieldOutoverShift = 8
	RegisterGpio17ctrlFieldOutoverMask  = 0x300
)

func (r *RegisterGpio17ctrlType) GetOutover() RegisterGpio17ctrlFieldOutoverEnumType {
	return RegisterGpio17ctrlFieldOutoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio17ctrlFieldOutoverMask) >> RegisterGpio17ctrlFieldOutoverShift)
}

func (r *RegisterGpio17ctrlType) SetOutover(value RegisterGpio17ctrlFieldOutoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio17ctrlFieldOutoverMask)|(uint32(value)<<RegisterGpio17ctrlFieldOutoverShift))
}

type RegisterGpio17ctrlFieldOeoverEnumType uint8

const (
	// RegisterGpio17ctrlFieldOeoverEnumNormal drive output enable from peripheral signal selected by funcsel
	RegisterGpio17ctrlFieldOeoverEnumNormal RegisterGpio17ctrlFieldOeoverEnumType = 0x0

	// RegisterGpio17ctrlFieldOeoverEnumInvert drive output enable from inverse of peripheral signal selected by funcsel
	RegisterGpio17ctrlFieldOeoverEnumInvert RegisterGpio17ctrlFieldOeoverEnumType = 0x1

	// RegisterGpio17ctrlFieldOeoverEnumDisable disable output
	RegisterGpio17ctrlFieldOeoverEnumDisable RegisterGpio17ctrlFieldOeoverEnumType = 0x2

	// RegisterGpio17ctrlFieldOeoverEnumEnable enable output
	RegisterGpio17ctrlFieldOeoverEnumEnable RegisterGpio17ctrlFieldOeoverEnumType = 0x3

	RegisterGpio17ctrlFieldOeoverShift = 12
	RegisterGpio17ctrlFieldOeoverMask  = 0x3000
)

func (r *RegisterGpio17ctrlType) GetOeover() RegisterGpio17ctrlFieldOeoverEnumType {
	return RegisterGpio17ctrlFieldOeoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio17ctrlFieldOeoverMask) >> RegisterGpio17ctrlFieldOeoverShift)
}

func (r *RegisterGpio17ctrlType) SetOeover(value RegisterGpio17ctrlFieldOeoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio17ctrlFieldOeoverMask)|(uint32(value)<<RegisterGpio17ctrlFieldOeoverShift))
}

type RegisterGpio17ctrlFieldInoverEnumType uint8

const (
	// RegisterGpio17ctrlFieldInoverEnumNormal don't invert the peri input
	RegisterGpio17ctrlFieldInoverEnumNormal RegisterGpio17ctrlFieldInoverEnumType = 0x0

	// RegisterGpio17ctrlFieldInoverEnumInvert invert the peri input
	RegisterGpio17ctrlFieldInoverEnumInvert RegisterGpio17ctrlFieldInoverEnumType = 0x1

	// RegisterGpio17ctrlFieldInoverEnumLow drive peri input low
	RegisterGpio17ctrlFieldInoverEnumLow RegisterGpio17ctrlFieldInoverEnumType = 0x2

	// RegisterGpio17ctrlFieldInoverEnumHigh drive peri input high
	RegisterGpio17ctrlFieldInoverEnumHigh RegisterGpio17ctrlFieldInoverEnumType = 0x3

	RegisterGpio17ctrlFieldInoverShift = 16
	RegisterGpio17ctrlFieldInoverMask  = 0x30000
)

func (r *RegisterGpio17ctrlType) GetInover() RegisterGpio17ctrlFieldInoverEnumType {
	return RegisterGpio17ctrlFieldInoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio17ctrlFieldInoverMask) >> RegisterGpio17ctrlFieldInoverShift)
}

func (r *RegisterGpio17ctrlType) SetInover(value RegisterGpio17ctrlFieldInoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio17ctrlFieldInoverMask)|(uint32(value)<<RegisterGpio17ctrlFieldInoverShift))
}

type RegisterGpio17ctrlFieldIrqoverEnumType uint8

const (
	// RegisterGpio17ctrlFieldIrqoverEnumNormal don't invert the interrupt
	RegisterGpio17ctrlFieldIrqoverEnumNormal RegisterGpio17ctrlFieldIrqoverEnumType = 0x0

	// RegisterGpio17ctrlFieldIrqoverEnumInvert invert the interrupt
	RegisterGpio17ctrlFieldIrqoverEnumInvert RegisterGpio17ctrlFieldIrqoverEnumType = 0x1

	// RegisterGpio17ctrlFieldIrqoverEnumLow drive interrupt low
	RegisterGpio17ctrlFieldIrqoverEnumLow RegisterGpio17ctrlFieldIrqoverEnumType = 0x2

	// RegisterGpio17ctrlFieldIrqoverEnumHigh drive interrupt high
	RegisterGpio17ctrlFieldIrqoverEnumHigh RegisterGpio17ctrlFieldIrqoverEnumType = 0x3

	RegisterGpio17ctrlFieldIrqoverShift = 28
	RegisterGpio17ctrlFieldIrqoverMask  = 0x30000000
)

func (r *RegisterGpio17ctrlType) GetIrqover() RegisterGpio17ctrlFieldIrqoverEnumType {
	return RegisterGpio17ctrlFieldIrqoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio17ctrlFieldIrqoverMask) >> RegisterGpio17ctrlFieldIrqoverShift)
}

func (r *RegisterGpio17ctrlType) SetIrqover(value RegisterGpio17ctrlFieldIrqoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio17ctrlFieldIrqoverMask)|(uint32(value)<<RegisterGpio17ctrlFieldIrqoverShift))
}

// RegisterGpio18statusType GPIO status
type RegisterGpio18statusType uint32

func (r *RegisterGpio18statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio18statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio18statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio18statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio18statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio18statusFieldOutfromperiShift = 8
	RegisterGpio18statusFieldOutfromperiMask  = 0x100
)

// GetOutfromperi output signal from selected peripheral, before register override is applied
func (r *RegisterGpio18statusType) GetOutfromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio18statusFieldOutfromperiMask) != 0
}

const (
	RegisterGpio18statusFieldOuttopadShift = 9
	RegisterGpio18statusFieldOuttopadMask  = 0x200
)

// GetOuttopad output signal to pad after register override is applied
func (r *RegisterGpio18statusType) GetOuttopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio18statusFieldOuttopadMask) != 0
}

const (
	RegisterGpio18statusFieldOefromperiShift = 12
	RegisterGpio18statusFieldOefromperiMask  = 0x1000
)

// GetOefromperi output enable from selected peripheral, before register override is applied
func (r *RegisterGpio18statusType) GetOefromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio18statusFieldOefromperiMask) != 0
}

const (
	RegisterGpio18statusFieldOetopadShift = 13
	RegisterGpio18statusFieldOetopadMask  = 0x2000
)

// GetOetopad output enable to pad after register override is applied
func (r *RegisterGpio18statusType) GetOetopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio18statusFieldOetopadMask) != 0
}

const (
	RegisterGpio18statusFieldInfrompadShift = 17
	RegisterGpio18statusFieldInfrompadMask  = 0x20000
)

// GetInfrompad input signal from pad, before override is applied
func (r *RegisterGpio18statusType) GetInfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio18statusFieldInfrompadMask) != 0
}

const (
	RegisterGpio18statusFieldIntoperiShift = 19
	RegisterGpio18statusFieldIntoperiMask  = 0x80000
)

// GetIntoperi input signal to peripheral, after override is applied
func (r *RegisterGpio18statusType) GetIntoperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio18statusFieldIntoperiMask) != 0
}

const (
	RegisterGpio18statusFieldIrqfrompadShift = 24
	RegisterGpio18statusFieldIrqfrompadMask  = 0x1000000
)

// GetIrqfrompad interrupt from pad before override is applied
func (r *RegisterGpio18statusType) GetIrqfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio18statusFieldIrqfrompadMask) != 0
}

const (
	RegisterGpio18statusFieldIrqtoprocShift = 26
	RegisterGpio18statusFieldIrqtoprocMask  = 0x4000000
)

// GetIrqtoproc interrupt to processors, after override is applied
func (r *RegisterGpio18statusType) GetIrqtoproc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio18statusFieldIrqtoprocMask) != 0
}

// RegisterGpio18ctrlType GPIO control including function select and overrides.
type RegisterGpio18ctrlType uint32

func (r *RegisterGpio18ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio18ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio18ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio18ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio18ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpio18ctrlFieldFuncselEnumType uint8

const (
	RegisterGpio18ctrlFieldFuncselEnumSpi0_sclk                  RegisterGpio18ctrlFieldFuncselEnumType = 0x1
	RegisterGpio18ctrlFieldFuncselEnumUart0_cts                  RegisterGpio18ctrlFieldFuncselEnumType = 0x2
	RegisterGpio18ctrlFieldFuncselEnumI2c1_sda                   RegisterGpio18ctrlFieldFuncselEnumType = 0x3
	RegisterGpio18ctrlFieldFuncselEnumPwm_a_1                    RegisterGpio18ctrlFieldFuncselEnumType = 0x4
	RegisterGpio18ctrlFieldFuncselEnumSio_18                     RegisterGpio18ctrlFieldFuncselEnumType = 0x5
	RegisterGpio18ctrlFieldFuncselEnumPio0_18                    RegisterGpio18ctrlFieldFuncselEnumType = 0x6
	RegisterGpio18ctrlFieldFuncselEnumPio1_18                    RegisterGpio18ctrlFieldFuncselEnumType = 0x7
	RegisterGpio18ctrlFieldFuncselEnumUsb_muxing_overcurr_detect RegisterGpio18ctrlFieldFuncselEnumType = 0x9
	RegisterGpio18ctrlFieldFuncselEnumNull                       RegisterGpio18ctrlFieldFuncselEnumType = 0x1f

	RegisterGpio18ctrlFieldFuncselShift = 0
	RegisterGpio18ctrlFieldFuncselMask  = 0x1f
)

// GetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio18ctrlType) GetFuncsel() RegisterGpio18ctrlFieldFuncselEnumType {
	return RegisterGpio18ctrlFieldFuncselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio18ctrlFieldFuncselMask) >> RegisterGpio18ctrlFieldFuncselShift)
}

// SetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio18ctrlType) SetFuncsel(value RegisterGpio18ctrlFieldFuncselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio18ctrlFieldFuncselMask)|(uint32(value)<<RegisterGpio18ctrlFieldFuncselShift))
}

type RegisterGpio18ctrlFieldOutoverEnumType uint8

const (
	// RegisterGpio18ctrlFieldOutoverEnumNormal drive output from peripheral signal selected by funcsel
	RegisterGpio18ctrlFieldOutoverEnumNormal RegisterGpio18ctrlFieldOutoverEnumType = 0x0

	// RegisterGpio18ctrlFieldOutoverEnumInvert drive output from inverse of peripheral signal selected by funcsel
	RegisterGpio18ctrlFieldOutoverEnumInvert RegisterGpio18ctrlFieldOutoverEnumType = 0x1

	// RegisterGpio18ctrlFieldOutoverEnumLow drive output low
	RegisterGpio18ctrlFieldOutoverEnumLow RegisterGpio18ctrlFieldOutoverEnumType = 0x2

	// RegisterGpio18ctrlFieldOutoverEnumHigh drive output high
	RegisterGpio18ctrlFieldOutoverEnumHigh RegisterGpio18ctrlFieldOutoverEnumType = 0x3

	RegisterGpio18ctrlFieldOutoverShift = 8
	RegisterGpio18ctrlFieldOutoverMask  = 0x300
)

func (r *RegisterGpio18ctrlType) GetOutover() RegisterGpio18ctrlFieldOutoverEnumType {
	return RegisterGpio18ctrlFieldOutoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio18ctrlFieldOutoverMask) >> RegisterGpio18ctrlFieldOutoverShift)
}

func (r *RegisterGpio18ctrlType) SetOutover(value RegisterGpio18ctrlFieldOutoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio18ctrlFieldOutoverMask)|(uint32(value)<<RegisterGpio18ctrlFieldOutoverShift))
}

type RegisterGpio18ctrlFieldOeoverEnumType uint8

const (
	// RegisterGpio18ctrlFieldOeoverEnumNormal drive output enable from peripheral signal selected by funcsel
	RegisterGpio18ctrlFieldOeoverEnumNormal RegisterGpio18ctrlFieldOeoverEnumType = 0x0

	// RegisterGpio18ctrlFieldOeoverEnumInvert drive output enable from inverse of peripheral signal selected by funcsel
	RegisterGpio18ctrlFieldOeoverEnumInvert RegisterGpio18ctrlFieldOeoverEnumType = 0x1

	// RegisterGpio18ctrlFieldOeoverEnumDisable disable output
	RegisterGpio18ctrlFieldOeoverEnumDisable RegisterGpio18ctrlFieldOeoverEnumType = 0x2

	// RegisterGpio18ctrlFieldOeoverEnumEnable enable output
	RegisterGpio18ctrlFieldOeoverEnumEnable RegisterGpio18ctrlFieldOeoverEnumType = 0x3

	RegisterGpio18ctrlFieldOeoverShift = 12
	RegisterGpio18ctrlFieldOeoverMask  = 0x3000
)

func (r *RegisterGpio18ctrlType) GetOeover() RegisterGpio18ctrlFieldOeoverEnumType {
	return RegisterGpio18ctrlFieldOeoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio18ctrlFieldOeoverMask) >> RegisterGpio18ctrlFieldOeoverShift)
}

func (r *RegisterGpio18ctrlType) SetOeover(value RegisterGpio18ctrlFieldOeoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio18ctrlFieldOeoverMask)|(uint32(value)<<RegisterGpio18ctrlFieldOeoverShift))
}

type RegisterGpio18ctrlFieldInoverEnumType uint8

const (
	// RegisterGpio18ctrlFieldInoverEnumNormal don't invert the peri input
	RegisterGpio18ctrlFieldInoverEnumNormal RegisterGpio18ctrlFieldInoverEnumType = 0x0

	// RegisterGpio18ctrlFieldInoverEnumInvert invert the peri input
	RegisterGpio18ctrlFieldInoverEnumInvert RegisterGpio18ctrlFieldInoverEnumType = 0x1

	// RegisterGpio18ctrlFieldInoverEnumLow drive peri input low
	RegisterGpio18ctrlFieldInoverEnumLow RegisterGpio18ctrlFieldInoverEnumType = 0x2

	// RegisterGpio18ctrlFieldInoverEnumHigh drive peri input high
	RegisterGpio18ctrlFieldInoverEnumHigh RegisterGpio18ctrlFieldInoverEnumType = 0x3

	RegisterGpio18ctrlFieldInoverShift = 16
	RegisterGpio18ctrlFieldInoverMask  = 0x30000
)

func (r *RegisterGpio18ctrlType) GetInover() RegisterGpio18ctrlFieldInoverEnumType {
	return RegisterGpio18ctrlFieldInoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio18ctrlFieldInoverMask) >> RegisterGpio18ctrlFieldInoverShift)
}

func (r *RegisterGpio18ctrlType) SetInover(value RegisterGpio18ctrlFieldInoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio18ctrlFieldInoverMask)|(uint32(value)<<RegisterGpio18ctrlFieldInoverShift))
}

type RegisterGpio18ctrlFieldIrqoverEnumType uint8

const (
	// RegisterGpio18ctrlFieldIrqoverEnumNormal don't invert the interrupt
	RegisterGpio18ctrlFieldIrqoverEnumNormal RegisterGpio18ctrlFieldIrqoverEnumType = 0x0

	// RegisterGpio18ctrlFieldIrqoverEnumInvert invert the interrupt
	RegisterGpio18ctrlFieldIrqoverEnumInvert RegisterGpio18ctrlFieldIrqoverEnumType = 0x1

	// RegisterGpio18ctrlFieldIrqoverEnumLow drive interrupt low
	RegisterGpio18ctrlFieldIrqoverEnumLow RegisterGpio18ctrlFieldIrqoverEnumType = 0x2

	// RegisterGpio18ctrlFieldIrqoverEnumHigh drive interrupt high
	RegisterGpio18ctrlFieldIrqoverEnumHigh RegisterGpio18ctrlFieldIrqoverEnumType = 0x3

	RegisterGpio18ctrlFieldIrqoverShift = 28
	RegisterGpio18ctrlFieldIrqoverMask  = 0x30000000
)

func (r *RegisterGpio18ctrlType) GetIrqover() RegisterGpio18ctrlFieldIrqoverEnumType {
	return RegisterGpio18ctrlFieldIrqoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio18ctrlFieldIrqoverMask) >> RegisterGpio18ctrlFieldIrqoverShift)
}

func (r *RegisterGpio18ctrlType) SetIrqover(value RegisterGpio18ctrlFieldIrqoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio18ctrlFieldIrqoverMask)|(uint32(value)<<RegisterGpio18ctrlFieldIrqoverShift))
}

// RegisterGpio19statusType GPIO status
type RegisterGpio19statusType uint32

func (r *RegisterGpio19statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio19statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio19statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio19statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio19statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio19statusFieldOutfromperiShift = 8
	RegisterGpio19statusFieldOutfromperiMask  = 0x100
)

// GetOutfromperi output signal from selected peripheral, before register override is applied
func (r *RegisterGpio19statusType) GetOutfromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio19statusFieldOutfromperiMask) != 0
}

const (
	RegisterGpio19statusFieldOuttopadShift = 9
	RegisterGpio19statusFieldOuttopadMask  = 0x200
)

// GetOuttopad output signal to pad after register override is applied
func (r *RegisterGpio19statusType) GetOuttopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio19statusFieldOuttopadMask) != 0
}

const (
	RegisterGpio19statusFieldOefromperiShift = 12
	RegisterGpio19statusFieldOefromperiMask  = 0x1000
)

// GetOefromperi output enable from selected peripheral, before register override is applied
func (r *RegisterGpio19statusType) GetOefromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio19statusFieldOefromperiMask) != 0
}

const (
	RegisterGpio19statusFieldOetopadShift = 13
	RegisterGpio19statusFieldOetopadMask  = 0x2000
)

// GetOetopad output enable to pad after register override is applied
func (r *RegisterGpio19statusType) GetOetopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio19statusFieldOetopadMask) != 0
}

const (
	RegisterGpio19statusFieldInfrompadShift = 17
	RegisterGpio19statusFieldInfrompadMask  = 0x20000
)

// GetInfrompad input signal from pad, before override is applied
func (r *RegisterGpio19statusType) GetInfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio19statusFieldInfrompadMask) != 0
}

const (
	RegisterGpio19statusFieldIntoperiShift = 19
	RegisterGpio19statusFieldIntoperiMask  = 0x80000
)

// GetIntoperi input signal to peripheral, after override is applied
func (r *RegisterGpio19statusType) GetIntoperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio19statusFieldIntoperiMask) != 0
}

const (
	RegisterGpio19statusFieldIrqfrompadShift = 24
	RegisterGpio19statusFieldIrqfrompadMask  = 0x1000000
)

// GetIrqfrompad interrupt from pad before override is applied
func (r *RegisterGpio19statusType) GetIrqfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio19statusFieldIrqfrompadMask) != 0
}

const (
	RegisterGpio19statusFieldIrqtoprocShift = 26
	RegisterGpio19statusFieldIrqtoprocMask  = 0x4000000
)

// GetIrqtoproc interrupt to processors, after override is applied
func (r *RegisterGpio19statusType) GetIrqtoproc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio19statusFieldIrqtoprocMask) != 0
}

// RegisterGpio19ctrlType GPIO control including function select and overrides.
type RegisterGpio19ctrlType uint32

func (r *RegisterGpio19ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio19ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio19ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio19ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio19ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpio19ctrlFieldFuncselEnumType uint8

const (
	RegisterGpio19ctrlFieldFuncselEnumSpi0_tx                RegisterGpio19ctrlFieldFuncselEnumType = 0x1
	RegisterGpio19ctrlFieldFuncselEnumUart0_rts              RegisterGpio19ctrlFieldFuncselEnumType = 0x2
	RegisterGpio19ctrlFieldFuncselEnumI2c1_scl               RegisterGpio19ctrlFieldFuncselEnumType = 0x3
	RegisterGpio19ctrlFieldFuncselEnumPwm_b_1                RegisterGpio19ctrlFieldFuncselEnumType = 0x4
	RegisterGpio19ctrlFieldFuncselEnumSio_19                 RegisterGpio19ctrlFieldFuncselEnumType = 0x5
	RegisterGpio19ctrlFieldFuncselEnumPio0_19                RegisterGpio19ctrlFieldFuncselEnumType = 0x6
	RegisterGpio19ctrlFieldFuncselEnumPio1_19                RegisterGpio19ctrlFieldFuncselEnumType = 0x7
	RegisterGpio19ctrlFieldFuncselEnumUsb_muxing_vbus_detect RegisterGpio19ctrlFieldFuncselEnumType = 0x9
	RegisterGpio19ctrlFieldFuncselEnumNull                   RegisterGpio19ctrlFieldFuncselEnumType = 0x1f

	RegisterGpio19ctrlFieldFuncselShift = 0
	RegisterGpio19ctrlFieldFuncselMask  = 0x1f
)

// GetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio19ctrlType) GetFuncsel() RegisterGpio19ctrlFieldFuncselEnumType {
	return RegisterGpio19ctrlFieldFuncselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio19ctrlFieldFuncselMask) >> RegisterGpio19ctrlFieldFuncselShift)
}

// SetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio19ctrlType) SetFuncsel(value RegisterGpio19ctrlFieldFuncselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio19ctrlFieldFuncselMask)|(uint32(value)<<RegisterGpio19ctrlFieldFuncselShift))
}

type RegisterGpio19ctrlFieldOutoverEnumType uint8

const (
	// RegisterGpio19ctrlFieldOutoverEnumNormal drive output from peripheral signal selected by funcsel
	RegisterGpio19ctrlFieldOutoverEnumNormal RegisterGpio19ctrlFieldOutoverEnumType = 0x0

	// RegisterGpio19ctrlFieldOutoverEnumInvert drive output from inverse of peripheral signal selected by funcsel
	RegisterGpio19ctrlFieldOutoverEnumInvert RegisterGpio19ctrlFieldOutoverEnumType = 0x1

	// RegisterGpio19ctrlFieldOutoverEnumLow drive output low
	RegisterGpio19ctrlFieldOutoverEnumLow RegisterGpio19ctrlFieldOutoverEnumType = 0x2

	// RegisterGpio19ctrlFieldOutoverEnumHigh drive output high
	RegisterGpio19ctrlFieldOutoverEnumHigh RegisterGpio19ctrlFieldOutoverEnumType = 0x3

	RegisterGpio19ctrlFieldOutoverShift = 8
	RegisterGpio19ctrlFieldOutoverMask  = 0x300
)

func (r *RegisterGpio19ctrlType) GetOutover() RegisterGpio19ctrlFieldOutoverEnumType {
	return RegisterGpio19ctrlFieldOutoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio19ctrlFieldOutoverMask) >> RegisterGpio19ctrlFieldOutoverShift)
}

func (r *RegisterGpio19ctrlType) SetOutover(value RegisterGpio19ctrlFieldOutoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio19ctrlFieldOutoverMask)|(uint32(value)<<RegisterGpio19ctrlFieldOutoverShift))
}

type RegisterGpio19ctrlFieldOeoverEnumType uint8

const (
	// RegisterGpio19ctrlFieldOeoverEnumNormal drive output enable from peripheral signal selected by funcsel
	RegisterGpio19ctrlFieldOeoverEnumNormal RegisterGpio19ctrlFieldOeoverEnumType = 0x0

	// RegisterGpio19ctrlFieldOeoverEnumInvert drive output enable from inverse of peripheral signal selected by funcsel
	RegisterGpio19ctrlFieldOeoverEnumInvert RegisterGpio19ctrlFieldOeoverEnumType = 0x1

	// RegisterGpio19ctrlFieldOeoverEnumDisable disable output
	RegisterGpio19ctrlFieldOeoverEnumDisable RegisterGpio19ctrlFieldOeoverEnumType = 0x2

	// RegisterGpio19ctrlFieldOeoverEnumEnable enable output
	RegisterGpio19ctrlFieldOeoverEnumEnable RegisterGpio19ctrlFieldOeoverEnumType = 0x3

	RegisterGpio19ctrlFieldOeoverShift = 12
	RegisterGpio19ctrlFieldOeoverMask  = 0x3000
)

func (r *RegisterGpio19ctrlType) GetOeover() RegisterGpio19ctrlFieldOeoverEnumType {
	return RegisterGpio19ctrlFieldOeoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio19ctrlFieldOeoverMask) >> RegisterGpio19ctrlFieldOeoverShift)
}

func (r *RegisterGpio19ctrlType) SetOeover(value RegisterGpio19ctrlFieldOeoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio19ctrlFieldOeoverMask)|(uint32(value)<<RegisterGpio19ctrlFieldOeoverShift))
}

type RegisterGpio19ctrlFieldInoverEnumType uint8

const (
	// RegisterGpio19ctrlFieldInoverEnumNormal don't invert the peri input
	RegisterGpio19ctrlFieldInoverEnumNormal RegisterGpio19ctrlFieldInoverEnumType = 0x0

	// RegisterGpio19ctrlFieldInoverEnumInvert invert the peri input
	RegisterGpio19ctrlFieldInoverEnumInvert RegisterGpio19ctrlFieldInoverEnumType = 0x1

	// RegisterGpio19ctrlFieldInoverEnumLow drive peri input low
	RegisterGpio19ctrlFieldInoverEnumLow RegisterGpio19ctrlFieldInoverEnumType = 0x2

	// RegisterGpio19ctrlFieldInoverEnumHigh drive peri input high
	RegisterGpio19ctrlFieldInoverEnumHigh RegisterGpio19ctrlFieldInoverEnumType = 0x3

	RegisterGpio19ctrlFieldInoverShift = 16
	RegisterGpio19ctrlFieldInoverMask  = 0x30000
)

func (r *RegisterGpio19ctrlType) GetInover() RegisterGpio19ctrlFieldInoverEnumType {
	return RegisterGpio19ctrlFieldInoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio19ctrlFieldInoverMask) >> RegisterGpio19ctrlFieldInoverShift)
}

func (r *RegisterGpio19ctrlType) SetInover(value RegisterGpio19ctrlFieldInoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio19ctrlFieldInoverMask)|(uint32(value)<<RegisterGpio19ctrlFieldInoverShift))
}

type RegisterGpio19ctrlFieldIrqoverEnumType uint8

const (
	// RegisterGpio19ctrlFieldIrqoverEnumNormal don't invert the interrupt
	RegisterGpio19ctrlFieldIrqoverEnumNormal RegisterGpio19ctrlFieldIrqoverEnumType = 0x0

	// RegisterGpio19ctrlFieldIrqoverEnumInvert invert the interrupt
	RegisterGpio19ctrlFieldIrqoverEnumInvert RegisterGpio19ctrlFieldIrqoverEnumType = 0x1

	// RegisterGpio19ctrlFieldIrqoverEnumLow drive interrupt low
	RegisterGpio19ctrlFieldIrqoverEnumLow RegisterGpio19ctrlFieldIrqoverEnumType = 0x2

	// RegisterGpio19ctrlFieldIrqoverEnumHigh drive interrupt high
	RegisterGpio19ctrlFieldIrqoverEnumHigh RegisterGpio19ctrlFieldIrqoverEnumType = 0x3

	RegisterGpio19ctrlFieldIrqoverShift = 28
	RegisterGpio19ctrlFieldIrqoverMask  = 0x30000000
)

func (r *RegisterGpio19ctrlType) GetIrqover() RegisterGpio19ctrlFieldIrqoverEnumType {
	return RegisterGpio19ctrlFieldIrqoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio19ctrlFieldIrqoverMask) >> RegisterGpio19ctrlFieldIrqoverShift)
}

func (r *RegisterGpio19ctrlType) SetIrqover(value RegisterGpio19ctrlFieldIrqoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio19ctrlFieldIrqoverMask)|(uint32(value)<<RegisterGpio19ctrlFieldIrqoverShift))
}

// RegisterGpio20statusType GPIO status
type RegisterGpio20statusType uint32

func (r *RegisterGpio20statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio20statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio20statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio20statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio20statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio20statusFieldOutfromperiShift = 8
	RegisterGpio20statusFieldOutfromperiMask  = 0x100
)

// GetOutfromperi output signal from selected peripheral, before register override is applied
func (r *RegisterGpio20statusType) GetOutfromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio20statusFieldOutfromperiMask) != 0
}

const (
	RegisterGpio20statusFieldOuttopadShift = 9
	RegisterGpio20statusFieldOuttopadMask  = 0x200
)

// GetOuttopad output signal to pad after register override is applied
func (r *RegisterGpio20statusType) GetOuttopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio20statusFieldOuttopadMask) != 0
}

const (
	RegisterGpio20statusFieldOefromperiShift = 12
	RegisterGpio20statusFieldOefromperiMask  = 0x1000
)

// GetOefromperi output enable from selected peripheral, before register override is applied
func (r *RegisterGpio20statusType) GetOefromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio20statusFieldOefromperiMask) != 0
}

const (
	RegisterGpio20statusFieldOetopadShift = 13
	RegisterGpio20statusFieldOetopadMask  = 0x2000
)

// GetOetopad output enable to pad after register override is applied
func (r *RegisterGpio20statusType) GetOetopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio20statusFieldOetopadMask) != 0
}

const (
	RegisterGpio20statusFieldInfrompadShift = 17
	RegisterGpio20statusFieldInfrompadMask  = 0x20000
)

// GetInfrompad input signal from pad, before override is applied
func (r *RegisterGpio20statusType) GetInfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio20statusFieldInfrompadMask) != 0
}

const (
	RegisterGpio20statusFieldIntoperiShift = 19
	RegisterGpio20statusFieldIntoperiMask  = 0x80000
)

// GetIntoperi input signal to peripheral, after override is applied
func (r *RegisterGpio20statusType) GetIntoperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio20statusFieldIntoperiMask) != 0
}

const (
	RegisterGpio20statusFieldIrqfrompadShift = 24
	RegisterGpio20statusFieldIrqfrompadMask  = 0x1000000
)

// GetIrqfrompad interrupt from pad before override is applied
func (r *RegisterGpio20statusType) GetIrqfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio20statusFieldIrqfrompadMask) != 0
}

const (
	RegisterGpio20statusFieldIrqtoprocShift = 26
	RegisterGpio20statusFieldIrqtoprocMask  = 0x4000000
)

// GetIrqtoproc interrupt to processors, after override is applied
func (r *RegisterGpio20statusType) GetIrqtoproc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio20statusFieldIrqtoprocMask) != 0
}

// RegisterGpio20ctrlType GPIO control including function select and overrides.
type RegisterGpio20ctrlType uint32

func (r *RegisterGpio20ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio20ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio20ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio20ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio20ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpio20ctrlFieldFuncselEnumType uint8

const (
	RegisterGpio20ctrlFieldFuncselEnumSpi0_rx            RegisterGpio20ctrlFieldFuncselEnumType = 0x1
	RegisterGpio20ctrlFieldFuncselEnumUart1_tx           RegisterGpio20ctrlFieldFuncselEnumType = 0x2
	RegisterGpio20ctrlFieldFuncselEnumI2c0_sda           RegisterGpio20ctrlFieldFuncselEnumType = 0x3
	RegisterGpio20ctrlFieldFuncselEnumPwm_a_2            RegisterGpio20ctrlFieldFuncselEnumType = 0x4
	RegisterGpio20ctrlFieldFuncselEnumSio_20             RegisterGpio20ctrlFieldFuncselEnumType = 0x5
	RegisterGpio20ctrlFieldFuncselEnumPio0_20            RegisterGpio20ctrlFieldFuncselEnumType = 0x6
	RegisterGpio20ctrlFieldFuncselEnumPio1_20            RegisterGpio20ctrlFieldFuncselEnumType = 0x7
	RegisterGpio20ctrlFieldFuncselEnumClocks_gpin_0      RegisterGpio20ctrlFieldFuncselEnumType = 0x8
	RegisterGpio20ctrlFieldFuncselEnumUsb_muxing_vbus_en RegisterGpio20ctrlFieldFuncselEnumType = 0x9
	RegisterGpio20ctrlFieldFuncselEnumNull               RegisterGpio20ctrlFieldFuncselEnumType = 0x1f

	RegisterGpio20ctrlFieldFuncselShift = 0
	RegisterGpio20ctrlFieldFuncselMask  = 0x1f
)

// GetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio20ctrlType) GetFuncsel() RegisterGpio20ctrlFieldFuncselEnumType {
	return RegisterGpio20ctrlFieldFuncselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio20ctrlFieldFuncselMask) >> RegisterGpio20ctrlFieldFuncselShift)
}

// SetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio20ctrlType) SetFuncsel(value RegisterGpio20ctrlFieldFuncselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio20ctrlFieldFuncselMask)|(uint32(value)<<RegisterGpio20ctrlFieldFuncselShift))
}

type RegisterGpio20ctrlFieldOutoverEnumType uint8

const (
	// RegisterGpio20ctrlFieldOutoverEnumNormal drive output from peripheral signal selected by funcsel
	RegisterGpio20ctrlFieldOutoverEnumNormal RegisterGpio20ctrlFieldOutoverEnumType = 0x0

	// RegisterGpio20ctrlFieldOutoverEnumInvert drive output from inverse of peripheral signal selected by funcsel
	RegisterGpio20ctrlFieldOutoverEnumInvert RegisterGpio20ctrlFieldOutoverEnumType = 0x1

	// RegisterGpio20ctrlFieldOutoverEnumLow drive output low
	RegisterGpio20ctrlFieldOutoverEnumLow RegisterGpio20ctrlFieldOutoverEnumType = 0x2

	// RegisterGpio20ctrlFieldOutoverEnumHigh drive output high
	RegisterGpio20ctrlFieldOutoverEnumHigh RegisterGpio20ctrlFieldOutoverEnumType = 0x3

	RegisterGpio20ctrlFieldOutoverShift = 8
	RegisterGpio20ctrlFieldOutoverMask  = 0x300
)

func (r *RegisterGpio20ctrlType) GetOutover() RegisterGpio20ctrlFieldOutoverEnumType {
	return RegisterGpio20ctrlFieldOutoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio20ctrlFieldOutoverMask) >> RegisterGpio20ctrlFieldOutoverShift)
}

func (r *RegisterGpio20ctrlType) SetOutover(value RegisterGpio20ctrlFieldOutoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio20ctrlFieldOutoverMask)|(uint32(value)<<RegisterGpio20ctrlFieldOutoverShift))
}

type RegisterGpio20ctrlFieldOeoverEnumType uint8

const (
	// RegisterGpio20ctrlFieldOeoverEnumNormal drive output enable from peripheral signal selected by funcsel
	RegisterGpio20ctrlFieldOeoverEnumNormal RegisterGpio20ctrlFieldOeoverEnumType = 0x0

	// RegisterGpio20ctrlFieldOeoverEnumInvert drive output enable from inverse of peripheral signal selected by funcsel
	RegisterGpio20ctrlFieldOeoverEnumInvert RegisterGpio20ctrlFieldOeoverEnumType = 0x1

	// RegisterGpio20ctrlFieldOeoverEnumDisable disable output
	RegisterGpio20ctrlFieldOeoverEnumDisable RegisterGpio20ctrlFieldOeoverEnumType = 0x2

	// RegisterGpio20ctrlFieldOeoverEnumEnable enable output
	RegisterGpio20ctrlFieldOeoverEnumEnable RegisterGpio20ctrlFieldOeoverEnumType = 0x3

	RegisterGpio20ctrlFieldOeoverShift = 12
	RegisterGpio20ctrlFieldOeoverMask  = 0x3000
)

func (r *RegisterGpio20ctrlType) GetOeover() RegisterGpio20ctrlFieldOeoverEnumType {
	return RegisterGpio20ctrlFieldOeoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio20ctrlFieldOeoverMask) >> RegisterGpio20ctrlFieldOeoverShift)
}

func (r *RegisterGpio20ctrlType) SetOeover(value RegisterGpio20ctrlFieldOeoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio20ctrlFieldOeoverMask)|(uint32(value)<<RegisterGpio20ctrlFieldOeoverShift))
}

type RegisterGpio20ctrlFieldInoverEnumType uint8

const (
	// RegisterGpio20ctrlFieldInoverEnumNormal don't invert the peri input
	RegisterGpio20ctrlFieldInoverEnumNormal RegisterGpio20ctrlFieldInoverEnumType = 0x0

	// RegisterGpio20ctrlFieldInoverEnumInvert invert the peri input
	RegisterGpio20ctrlFieldInoverEnumInvert RegisterGpio20ctrlFieldInoverEnumType = 0x1

	// RegisterGpio20ctrlFieldInoverEnumLow drive peri input low
	RegisterGpio20ctrlFieldInoverEnumLow RegisterGpio20ctrlFieldInoverEnumType = 0x2

	// RegisterGpio20ctrlFieldInoverEnumHigh drive peri input high
	RegisterGpio20ctrlFieldInoverEnumHigh RegisterGpio20ctrlFieldInoverEnumType = 0x3

	RegisterGpio20ctrlFieldInoverShift = 16
	RegisterGpio20ctrlFieldInoverMask  = 0x30000
)

func (r *RegisterGpio20ctrlType) GetInover() RegisterGpio20ctrlFieldInoverEnumType {
	return RegisterGpio20ctrlFieldInoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio20ctrlFieldInoverMask) >> RegisterGpio20ctrlFieldInoverShift)
}

func (r *RegisterGpio20ctrlType) SetInover(value RegisterGpio20ctrlFieldInoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio20ctrlFieldInoverMask)|(uint32(value)<<RegisterGpio20ctrlFieldInoverShift))
}

type RegisterGpio20ctrlFieldIrqoverEnumType uint8

const (
	// RegisterGpio20ctrlFieldIrqoverEnumNormal don't invert the interrupt
	RegisterGpio20ctrlFieldIrqoverEnumNormal RegisterGpio20ctrlFieldIrqoverEnumType = 0x0

	// RegisterGpio20ctrlFieldIrqoverEnumInvert invert the interrupt
	RegisterGpio20ctrlFieldIrqoverEnumInvert RegisterGpio20ctrlFieldIrqoverEnumType = 0x1

	// RegisterGpio20ctrlFieldIrqoverEnumLow drive interrupt low
	RegisterGpio20ctrlFieldIrqoverEnumLow RegisterGpio20ctrlFieldIrqoverEnumType = 0x2

	// RegisterGpio20ctrlFieldIrqoverEnumHigh drive interrupt high
	RegisterGpio20ctrlFieldIrqoverEnumHigh RegisterGpio20ctrlFieldIrqoverEnumType = 0x3

	RegisterGpio20ctrlFieldIrqoverShift = 28
	RegisterGpio20ctrlFieldIrqoverMask  = 0x30000000
)

func (r *RegisterGpio20ctrlType) GetIrqover() RegisterGpio20ctrlFieldIrqoverEnumType {
	return RegisterGpio20ctrlFieldIrqoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio20ctrlFieldIrqoverMask) >> RegisterGpio20ctrlFieldIrqoverShift)
}

func (r *RegisterGpio20ctrlType) SetIrqover(value RegisterGpio20ctrlFieldIrqoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio20ctrlFieldIrqoverMask)|(uint32(value)<<RegisterGpio20ctrlFieldIrqoverShift))
}

// RegisterGpio21statusType GPIO status
type RegisterGpio21statusType uint32

func (r *RegisterGpio21statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio21statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio21statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio21statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio21statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio21statusFieldOutfromperiShift = 8
	RegisterGpio21statusFieldOutfromperiMask  = 0x100
)

// GetOutfromperi output signal from selected peripheral, before register override is applied
func (r *RegisterGpio21statusType) GetOutfromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio21statusFieldOutfromperiMask) != 0
}

const (
	RegisterGpio21statusFieldOuttopadShift = 9
	RegisterGpio21statusFieldOuttopadMask  = 0x200
)

// GetOuttopad output signal to pad after register override is applied
func (r *RegisterGpio21statusType) GetOuttopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio21statusFieldOuttopadMask) != 0
}

const (
	RegisterGpio21statusFieldOefromperiShift = 12
	RegisterGpio21statusFieldOefromperiMask  = 0x1000
)

// GetOefromperi output enable from selected peripheral, before register override is applied
func (r *RegisterGpio21statusType) GetOefromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio21statusFieldOefromperiMask) != 0
}

const (
	RegisterGpio21statusFieldOetopadShift = 13
	RegisterGpio21statusFieldOetopadMask  = 0x2000
)

// GetOetopad output enable to pad after register override is applied
func (r *RegisterGpio21statusType) GetOetopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio21statusFieldOetopadMask) != 0
}

const (
	RegisterGpio21statusFieldInfrompadShift = 17
	RegisterGpio21statusFieldInfrompadMask  = 0x20000
)

// GetInfrompad input signal from pad, before override is applied
func (r *RegisterGpio21statusType) GetInfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio21statusFieldInfrompadMask) != 0
}

const (
	RegisterGpio21statusFieldIntoperiShift = 19
	RegisterGpio21statusFieldIntoperiMask  = 0x80000
)

// GetIntoperi input signal to peripheral, after override is applied
func (r *RegisterGpio21statusType) GetIntoperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio21statusFieldIntoperiMask) != 0
}

const (
	RegisterGpio21statusFieldIrqfrompadShift = 24
	RegisterGpio21statusFieldIrqfrompadMask  = 0x1000000
)

// GetIrqfrompad interrupt from pad before override is applied
func (r *RegisterGpio21statusType) GetIrqfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio21statusFieldIrqfrompadMask) != 0
}

const (
	RegisterGpio21statusFieldIrqtoprocShift = 26
	RegisterGpio21statusFieldIrqtoprocMask  = 0x4000000
)

// GetIrqtoproc interrupt to processors, after override is applied
func (r *RegisterGpio21statusType) GetIrqtoproc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio21statusFieldIrqtoprocMask) != 0
}

// RegisterGpio21ctrlType GPIO control including function select and overrides.
type RegisterGpio21ctrlType uint32

func (r *RegisterGpio21ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio21ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio21ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio21ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio21ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpio21ctrlFieldFuncselEnumType uint8

const (
	RegisterGpio21ctrlFieldFuncselEnumSpi0_ss_n                  RegisterGpio21ctrlFieldFuncselEnumType = 0x1
	RegisterGpio21ctrlFieldFuncselEnumUart1_rx                   RegisterGpio21ctrlFieldFuncselEnumType = 0x2
	RegisterGpio21ctrlFieldFuncselEnumI2c0_scl                   RegisterGpio21ctrlFieldFuncselEnumType = 0x3
	RegisterGpio21ctrlFieldFuncselEnumPwm_b_2                    RegisterGpio21ctrlFieldFuncselEnumType = 0x4
	RegisterGpio21ctrlFieldFuncselEnumSio_21                     RegisterGpio21ctrlFieldFuncselEnumType = 0x5
	RegisterGpio21ctrlFieldFuncselEnumPio0_21                    RegisterGpio21ctrlFieldFuncselEnumType = 0x6
	RegisterGpio21ctrlFieldFuncselEnumPio1_21                    RegisterGpio21ctrlFieldFuncselEnumType = 0x7
	RegisterGpio21ctrlFieldFuncselEnumClocks_gpout_0             RegisterGpio21ctrlFieldFuncselEnumType = 0x8
	RegisterGpio21ctrlFieldFuncselEnumUsb_muxing_overcurr_detect RegisterGpio21ctrlFieldFuncselEnumType = 0x9
	RegisterGpio21ctrlFieldFuncselEnumNull                       RegisterGpio21ctrlFieldFuncselEnumType = 0x1f

	RegisterGpio21ctrlFieldFuncselShift = 0
	RegisterGpio21ctrlFieldFuncselMask  = 0x1f
)

// GetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio21ctrlType) GetFuncsel() RegisterGpio21ctrlFieldFuncselEnumType {
	return RegisterGpio21ctrlFieldFuncselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio21ctrlFieldFuncselMask) >> RegisterGpio21ctrlFieldFuncselShift)
}

// SetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio21ctrlType) SetFuncsel(value RegisterGpio21ctrlFieldFuncselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio21ctrlFieldFuncselMask)|(uint32(value)<<RegisterGpio21ctrlFieldFuncselShift))
}

type RegisterGpio21ctrlFieldOutoverEnumType uint8

const (
	// RegisterGpio21ctrlFieldOutoverEnumNormal drive output from peripheral signal selected by funcsel
	RegisterGpio21ctrlFieldOutoverEnumNormal RegisterGpio21ctrlFieldOutoverEnumType = 0x0

	// RegisterGpio21ctrlFieldOutoverEnumInvert drive output from inverse of peripheral signal selected by funcsel
	RegisterGpio21ctrlFieldOutoverEnumInvert RegisterGpio21ctrlFieldOutoverEnumType = 0x1

	// RegisterGpio21ctrlFieldOutoverEnumLow drive output low
	RegisterGpio21ctrlFieldOutoverEnumLow RegisterGpio21ctrlFieldOutoverEnumType = 0x2

	// RegisterGpio21ctrlFieldOutoverEnumHigh drive output high
	RegisterGpio21ctrlFieldOutoverEnumHigh RegisterGpio21ctrlFieldOutoverEnumType = 0x3

	RegisterGpio21ctrlFieldOutoverShift = 8
	RegisterGpio21ctrlFieldOutoverMask  = 0x300
)

func (r *RegisterGpio21ctrlType) GetOutover() RegisterGpio21ctrlFieldOutoverEnumType {
	return RegisterGpio21ctrlFieldOutoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio21ctrlFieldOutoverMask) >> RegisterGpio21ctrlFieldOutoverShift)
}

func (r *RegisterGpio21ctrlType) SetOutover(value RegisterGpio21ctrlFieldOutoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio21ctrlFieldOutoverMask)|(uint32(value)<<RegisterGpio21ctrlFieldOutoverShift))
}

type RegisterGpio21ctrlFieldOeoverEnumType uint8

const (
	// RegisterGpio21ctrlFieldOeoverEnumNormal drive output enable from peripheral signal selected by funcsel
	RegisterGpio21ctrlFieldOeoverEnumNormal RegisterGpio21ctrlFieldOeoverEnumType = 0x0

	// RegisterGpio21ctrlFieldOeoverEnumInvert drive output enable from inverse of peripheral signal selected by funcsel
	RegisterGpio21ctrlFieldOeoverEnumInvert RegisterGpio21ctrlFieldOeoverEnumType = 0x1

	// RegisterGpio21ctrlFieldOeoverEnumDisable disable output
	RegisterGpio21ctrlFieldOeoverEnumDisable RegisterGpio21ctrlFieldOeoverEnumType = 0x2

	// RegisterGpio21ctrlFieldOeoverEnumEnable enable output
	RegisterGpio21ctrlFieldOeoverEnumEnable RegisterGpio21ctrlFieldOeoverEnumType = 0x3

	RegisterGpio21ctrlFieldOeoverShift = 12
	RegisterGpio21ctrlFieldOeoverMask  = 0x3000
)

func (r *RegisterGpio21ctrlType) GetOeover() RegisterGpio21ctrlFieldOeoverEnumType {
	return RegisterGpio21ctrlFieldOeoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio21ctrlFieldOeoverMask) >> RegisterGpio21ctrlFieldOeoverShift)
}

func (r *RegisterGpio21ctrlType) SetOeover(value RegisterGpio21ctrlFieldOeoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio21ctrlFieldOeoverMask)|(uint32(value)<<RegisterGpio21ctrlFieldOeoverShift))
}

type RegisterGpio21ctrlFieldInoverEnumType uint8

const (
	// RegisterGpio21ctrlFieldInoverEnumNormal don't invert the peri input
	RegisterGpio21ctrlFieldInoverEnumNormal RegisterGpio21ctrlFieldInoverEnumType = 0x0

	// RegisterGpio21ctrlFieldInoverEnumInvert invert the peri input
	RegisterGpio21ctrlFieldInoverEnumInvert RegisterGpio21ctrlFieldInoverEnumType = 0x1

	// RegisterGpio21ctrlFieldInoverEnumLow drive peri input low
	RegisterGpio21ctrlFieldInoverEnumLow RegisterGpio21ctrlFieldInoverEnumType = 0x2

	// RegisterGpio21ctrlFieldInoverEnumHigh drive peri input high
	RegisterGpio21ctrlFieldInoverEnumHigh RegisterGpio21ctrlFieldInoverEnumType = 0x3

	RegisterGpio21ctrlFieldInoverShift = 16
	RegisterGpio21ctrlFieldInoverMask  = 0x30000
)

func (r *RegisterGpio21ctrlType) GetInover() RegisterGpio21ctrlFieldInoverEnumType {
	return RegisterGpio21ctrlFieldInoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio21ctrlFieldInoverMask) >> RegisterGpio21ctrlFieldInoverShift)
}

func (r *RegisterGpio21ctrlType) SetInover(value RegisterGpio21ctrlFieldInoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio21ctrlFieldInoverMask)|(uint32(value)<<RegisterGpio21ctrlFieldInoverShift))
}

type RegisterGpio21ctrlFieldIrqoverEnumType uint8

const (
	// RegisterGpio21ctrlFieldIrqoverEnumNormal don't invert the interrupt
	RegisterGpio21ctrlFieldIrqoverEnumNormal RegisterGpio21ctrlFieldIrqoverEnumType = 0x0

	// RegisterGpio21ctrlFieldIrqoverEnumInvert invert the interrupt
	RegisterGpio21ctrlFieldIrqoverEnumInvert RegisterGpio21ctrlFieldIrqoverEnumType = 0x1

	// RegisterGpio21ctrlFieldIrqoverEnumLow drive interrupt low
	RegisterGpio21ctrlFieldIrqoverEnumLow RegisterGpio21ctrlFieldIrqoverEnumType = 0x2

	// RegisterGpio21ctrlFieldIrqoverEnumHigh drive interrupt high
	RegisterGpio21ctrlFieldIrqoverEnumHigh RegisterGpio21ctrlFieldIrqoverEnumType = 0x3

	RegisterGpio21ctrlFieldIrqoverShift = 28
	RegisterGpio21ctrlFieldIrqoverMask  = 0x30000000
)

func (r *RegisterGpio21ctrlType) GetIrqover() RegisterGpio21ctrlFieldIrqoverEnumType {
	return RegisterGpio21ctrlFieldIrqoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio21ctrlFieldIrqoverMask) >> RegisterGpio21ctrlFieldIrqoverShift)
}

func (r *RegisterGpio21ctrlType) SetIrqover(value RegisterGpio21ctrlFieldIrqoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio21ctrlFieldIrqoverMask)|(uint32(value)<<RegisterGpio21ctrlFieldIrqoverShift))
}

// RegisterGpio22statusType GPIO status
type RegisterGpio22statusType uint32

func (r *RegisterGpio22statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio22statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio22statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio22statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio22statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio22statusFieldOutfromperiShift = 8
	RegisterGpio22statusFieldOutfromperiMask  = 0x100
)

// GetOutfromperi output signal from selected peripheral, before register override is applied
func (r *RegisterGpio22statusType) GetOutfromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio22statusFieldOutfromperiMask) != 0
}

const (
	RegisterGpio22statusFieldOuttopadShift = 9
	RegisterGpio22statusFieldOuttopadMask  = 0x200
)

// GetOuttopad output signal to pad after register override is applied
func (r *RegisterGpio22statusType) GetOuttopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio22statusFieldOuttopadMask) != 0
}

const (
	RegisterGpio22statusFieldOefromperiShift = 12
	RegisterGpio22statusFieldOefromperiMask  = 0x1000
)

// GetOefromperi output enable from selected peripheral, before register override is applied
func (r *RegisterGpio22statusType) GetOefromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio22statusFieldOefromperiMask) != 0
}

const (
	RegisterGpio22statusFieldOetopadShift = 13
	RegisterGpio22statusFieldOetopadMask  = 0x2000
)

// GetOetopad output enable to pad after register override is applied
func (r *RegisterGpio22statusType) GetOetopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio22statusFieldOetopadMask) != 0
}

const (
	RegisterGpio22statusFieldInfrompadShift = 17
	RegisterGpio22statusFieldInfrompadMask  = 0x20000
)

// GetInfrompad input signal from pad, before override is applied
func (r *RegisterGpio22statusType) GetInfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio22statusFieldInfrompadMask) != 0
}

const (
	RegisterGpio22statusFieldIntoperiShift = 19
	RegisterGpio22statusFieldIntoperiMask  = 0x80000
)

// GetIntoperi input signal to peripheral, after override is applied
func (r *RegisterGpio22statusType) GetIntoperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio22statusFieldIntoperiMask) != 0
}

const (
	RegisterGpio22statusFieldIrqfrompadShift = 24
	RegisterGpio22statusFieldIrqfrompadMask  = 0x1000000
)

// GetIrqfrompad interrupt from pad before override is applied
func (r *RegisterGpio22statusType) GetIrqfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio22statusFieldIrqfrompadMask) != 0
}

const (
	RegisterGpio22statusFieldIrqtoprocShift = 26
	RegisterGpio22statusFieldIrqtoprocMask  = 0x4000000
)

// GetIrqtoproc interrupt to processors, after override is applied
func (r *RegisterGpio22statusType) GetIrqtoproc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio22statusFieldIrqtoprocMask) != 0
}

// RegisterGpio22ctrlType GPIO control including function select and overrides.
type RegisterGpio22ctrlType uint32

func (r *RegisterGpio22ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio22ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio22ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio22ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio22ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpio22ctrlFieldFuncselEnumType uint8

const (
	RegisterGpio22ctrlFieldFuncselEnumSpi0_sclk              RegisterGpio22ctrlFieldFuncselEnumType = 0x1
	RegisterGpio22ctrlFieldFuncselEnumUart1_cts              RegisterGpio22ctrlFieldFuncselEnumType = 0x2
	RegisterGpio22ctrlFieldFuncselEnumI2c1_sda               RegisterGpio22ctrlFieldFuncselEnumType = 0x3
	RegisterGpio22ctrlFieldFuncselEnumPwm_a_3                RegisterGpio22ctrlFieldFuncselEnumType = 0x4
	RegisterGpio22ctrlFieldFuncselEnumSio_22                 RegisterGpio22ctrlFieldFuncselEnumType = 0x5
	RegisterGpio22ctrlFieldFuncselEnumPio0_22                RegisterGpio22ctrlFieldFuncselEnumType = 0x6
	RegisterGpio22ctrlFieldFuncselEnumPio1_22                RegisterGpio22ctrlFieldFuncselEnumType = 0x7
	RegisterGpio22ctrlFieldFuncselEnumClocks_gpin_1          RegisterGpio22ctrlFieldFuncselEnumType = 0x8
	RegisterGpio22ctrlFieldFuncselEnumUsb_muxing_vbus_detect RegisterGpio22ctrlFieldFuncselEnumType = 0x9
	RegisterGpio22ctrlFieldFuncselEnumNull                   RegisterGpio22ctrlFieldFuncselEnumType = 0x1f

	RegisterGpio22ctrlFieldFuncselShift = 0
	RegisterGpio22ctrlFieldFuncselMask  = 0x1f
)

// GetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio22ctrlType) GetFuncsel() RegisterGpio22ctrlFieldFuncselEnumType {
	return RegisterGpio22ctrlFieldFuncselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio22ctrlFieldFuncselMask) >> RegisterGpio22ctrlFieldFuncselShift)
}

// SetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio22ctrlType) SetFuncsel(value RegisterGpio22ctrlFieldFuncselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio22ctrlFieldFuncselMask)|(uint32(value)<<RegisterGpio22ctrlFieldFuncselShift))
}

type RegisterGpio22ctrlFieldOutoverEnumType uint8

const (
	// RegisterGpio22ctrlFieldOutoverEnumNormal drive output from peripheral signal selected by funcsel
	RegisterGpio22ctrlFieldOutoverEnumNormal RegisterGpio22ctrlFieldOutoverEnumType = 0x0

	// RegisterGpio22ctrlFieldOutoverEnumInvert drive output from inverse of peripheral signal selected by funcsel
	RegisterGpio22ctrlFieldOutoverEnumInvert RegisterGpio22ctrlFieldOutoverEnumType = 0x1

	// RegisterGpio22ctrlFieldOutoverEnumLow drive output low
	RegisterGpio22ctrlFieldOutoverEnumLow RegisterGpio22ctrlFieldOutoverEnumType = 0x2

	// RegisterGpio22ctrlFieldOutoverEnumHigh drive output high
	RegisterGpio22ctrlFieldOutoverEnumHigh RegisterGpio22ctrlFieldOutoverEnumType = 0x3

	RegisterGpio22ctrlFieldOutoverShift = 8
	RegisterGpio22ctrlFieldOutoverMask  = 0x300
)

func (r *RegisterGpio22ctrlType) GetOutover() RegisterGpio22ctrlFieldOutoverEnumType {
	return RegisterGpio22ctrlFieldOutoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio22ctrlFieldOutoverMask) >> RegisterGpio22ctrlFieldOutoverShift)
}

func (r *RegisterGpio22ctrlType) SetOutover(value RegisterGpio22ctrlFieldOutoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio22ctrlFieldOutoverMask)|(uint32(value)<<RegisterGpio22ctrlFieldOutoverShift))
}

type RegisterGpio22ctrlFieldOeoverEnumType uint8

const (
	// RegisterGpio22ctrlFieldOeoverEnumNormal drive output enable from peripheral signal selected by funcsel
	RegisterGpio22ctrlFieldOeoverEnumNormal RegisterGpio22ctrlFieldOeoverEnumType = 0x0

	// RegisterGpio22ctrlFieldOeoverEnumInvert drive output enable from inverse of peripheral signal selected by funcsel
	RegisterGpio22ctrlFieldOeoverEnumInvert RegisterGpio22ctrlFieldOeoverEnumType = 0x1

	// RegisterGpio22ctrlFieldOeoverEnumDisable disable output
	RegisterGpio22ctrlFieldOeoverEnumDisable RegisterGpio22ctrlFieldOeoverEnumType = 0x2

	// RegisterGpio22ctrlFieldOeoverEnumEnable enable output
	RegisterGpio22ctrlFieldOeoverEnumEnable RegisterGpio22ctrlFieldOeoverEnumType = 0x3

	RegisterGpio22ctrlFieldOeoverShift = 12
	RegisterGpio22ctrlFieldOeoverMask  = 0x3000
)

func (r *RegisterGpio22ctrlType) GetOeover() RegisterGpio22ctrlFieldOeoverEnumType {
	return RegisterGpio22ctrlFieldOeoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio22ctrlFieldOeoverMask) >> RegisterGpio22ctrlFieldOeoverShift)
}

func (r *RegisterGpio22ctrlType) SetOeover(value RegisterGpio22ctrlFieldOeoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio22ctrlFieldOeoverMask)|(uint32(value)<<RegisterGpio22ctrlFieldOeoverShift))
}

type RegisterGpio22ctrlFieldInoverEnumType uint8

const (
	// RegisterGpio22ctrlFieldInoverEnumNormal don't invert the peri input
	RegisterGpio22ctrlFieldInoverEnumNormal RegisterGpio22ctrlFieldInoverEnumType = 0x0

	// RegisterGpio22ctrlFieldInoverEnumInvert invert the peri input
	RegisterGpio22ctrlFieldInoverEnumInvert RegisterGpio22ctrlFieldInoverEnumType = 0x1

	// RegisterGpio22ctrlFieldInoverEnumLow drive peri input low
	RegisterGpio22ctrlFieldInoverEnumLow RegisterGpio22ctrlFieldInoverEnumType = 0x2

	// RegisterGpio22ctrlFieldInoverEnumHigh drive peri input high
	RegisterGpio22ctrlFieldInoverEnumHigh RegisterGpio22ctrlFieldInoverEnumType = 0x3

	RegisterGpio22ctrlFieldInoverShift = 16
	RegisterGpio22ctrlFieldInoverMask  = 0x30000
)

func (r *RegisterGpio22ctrlType) GetInover() RegisterGpio22ctrlFieldInoverEnumType {
	return RegisterGpio22ctrlFieldInoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio22ctrlFieldInoverMask) >> RegisterGpio22ctrlFieldInoverShift)
}

func (r *RegisterGpio22ctrlType) SetInover(value RegisterGpio22ctrlFieldInoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio22ctrlFieldInoverMask)|(uint32(value)<<RegisterGpio22ctrlFieldInoverShift))
}

type RegisterGpio22ctrlFieldIrqoverEnumType uint8

const (
	// RegisterGpio22ctrlFieldIrqoverEnumNormal don't invert the interrupt
	RegisterGpio22ctrlFieldIrqoverEnumNormal RegisterGpio22ctrlFieldIrqoverEnumType = 0x0

	// RegisterGpio22ctrlFieldIrqoverEnumInvert invert the interrupt
	RegisterGpio22ctrlFieldIrqoverEnumInvert RegisterGpio22ctrlFieldIrqoverEnumType = 0x1

	// RegisterGpio22ctrlFieldIrqoverEnumLow drive interrupt low
	RegisterGpio22ctrlFieldIrqoverEnumLow RegisterGpio22ctrlFieldIrqoverEnumType = 0x2

	// RegisterGpio22ctrlFieldIrqoverEnumHigh drive interrupt high
	RegisterGpio22ctrlFieldIrqoverEnumHigh RegisterGpio22ctrlFieldIrqoverEnumType = 0x3

	RegisterGpio22ctrlFieldIrqoverShift = 28
	RegisterGpio22ctrlFieldIrqoverMask  = 0x30000000
)

func (r *RegisterGpio22ctrlType) GetIrqover() RegisterGpio22ctrlFieldIrqoverEnumType {
	return RegisterGpio22ctrlFieldIrqoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio22ctrlFieldIrqoverMask) >> RegisterGpio22ctrlFieldIrqoverShift)
}

func (r *RegisterGpio22ctrlType) SetIrqover(value RegisterGpio22ctrlFieldIrqoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio22ctrlFieldIrqoverMask)|(uint32(value)<<RegisterGpio22ctrlFieldIrqoverShift))
}

// RegisterGpio23statusType GPIO status
type RegisterGpio23statusType uint32

func (r *RegisterGpio23statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio23statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio23statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio23statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio23statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio23statusFieldOutfromperiShift = 8
	RegisterGpio23statusFieldOutfromperiMask  = 0x100
)

// GetOutfromperi output signal from selected peripheral, before register override is applied
func (r *RegisterGpio23statusType) GetOutfromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio23statusFieldOutfromperiMask) != 0
}

const (
	RegisterGpio23statusFieldOuttopadShift = 9
	RegisterGpio23statusFieldOuttopadMask  = 0x200
)

// GetOuttopad output signal to pad after register override is applied
func (r *RegisterGpio23statusType) GetOuttopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio23statusFieldOuttopadMask) != 0
}

const (
	RegisterGpio23statusFieldOefromperiShift = 12
	RegisterGpio23statusFieldOefromperiMask  = 0x1000
)

// GetOefromperi output enable from selected peripheral, before register override is applied
func (r *RegisterGpio23statusType) GetOefromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio23statusFieldOefromperiMask) != 0
}

const (
	RegisterGpio23statusFieldOetopadShift = 13
	RegisterGpio23statusFieldOetopadMask  = 0x2000
)

// GetOetopad output enable to pad after register override is applied
func (r *RegisterGpio23statusType) GetOetopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio23statusFieldOetopadMask) != 0
}

const (
	RegisterGpio23statusFieldInfrompadShift = 17
	RegisterGpio23statusFieldInfrompadMask  = 0x20000
)

// GetInfrompad input signal from pad, before override is applied
func (r *RegisterGpio23statusType) GetInfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio23statusFieldInfrompadMask) != 0
}

const (
	RegisterGpio23statusFieldIntoperiShift = 19
	RegisterGpio23statusFieldIntoperiMask  = 0x80000
)

// GetIntoperi input signal to peripheral, after override is applied
func (r *RegisterGpio23statusType) GetIntoperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio23statusFieldIntoperiMask) != 0
}

const (
	RegisterGpio23statusFieldIrqfrompadShift = 24
	RegisterGpio23statusFieldIrqfrompadMask  = 0x1000000
)

// GetIrqfrompad interrupt from pad before override is applied
func (r *RegisterGpio23statusType) GetIrqfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio23statusFieldIrqfrompadMask) != 0
}

const (
	RegisterGpio23statusFieldIrqtoprocShift = 26
	RegisterGpio23statusFieldIrqtoprocMask  = 0x4000000
)

// GetIrqtoproc interrupt to processors, after override is applied
func (r *RegisterGpio23statusType) GetIrqtoproc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio23statusFieldIrqtoprocMask) != 0
}

// RegisterGpio23ctrlType GPIO control including function select and overrides.
type RegisterGpio23ctrlType uint32

func (r *RegisterGpio23ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio23ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio23ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio23ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio23ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpio23ctrlFieldFuncselEnumType uint8

const (
	RegisterGpio23ctrlFieldFuncselEnumSpi0_tx            RegisterGpio23ctrlFieldFuncselEnumType = 0x1
	RegisterGpio23ctrlFieldFuncselEnumUart1_rts          RegisterGpio23ctrlFieldFuncselEnumType = 0x2
	RegisterGpio23ctrlFieldFuncselEnumI2c1_scl           RegisterGpio23ctrlFieldFuncselEnumType = 0x3
	RegisterGpio23ctrlFieldFuncselEnumPwm_b_3            RegisterGpio23ctrlFieldFuncselEnumType = 0x4
	RegisterGpio23ctrlFieldFuncselEnumSio_23             RegisterGpio23ctrlFieldFuncselEnumType = 0x5
	RegisterGpio23ctrlFieldFuncselEnumPio0_23            RegisterGpio23ctrlFieldFuncselEnumType = 0x6
	RegisterGpio23ctrlFieldFuncselEnumPio1_23            RegisterGpio23ctrlFieldFuncselEnumType = 0x7
	RegisterGpio23ctrlFieldFuncselEnumClocks_gpout_1     RegisterGpio23ctrlFieldFuncselEnumType = 0x8
	RegisterGpio23ctrlFieldFuncselEnumUsb_muxing_vbus_en RegisterGpio23ctrlFieldFuncselEnumType = 0x9
	RegisterGpio23ctrlFieldFuncselEnumNull               RegisterGpio23ctrlFieldFuncselEnumType = 0x1f

	RegisterGpio23ctrlFieldFuncselShift = 0
	RegisterGpio23ctrlFieldFuncselMask  = 0x1f
)

// GetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio23ctrlType) GetFuncsel() RegisterGpio23ctrlFieldFuncselEnumType {
	return RegisterGpio23ctrlFieldFuncselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio23ctrlFieldFuncselMask) >> RegisterGpio23ctrlFieldFuncselShift)
}

// SetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio23ctrlType) SetFuncsel(value RegisterGpio23ctrlFieldFuncselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio23ctrlFieldFuncselMask)|(uint32(value)<<RegisterGpio23ctrlFieldFuncselShift))
}

type RegisterGpio23ctrlFieldOutoverEnumType uint8

const (
	// RegisterGpio23ctrlFieldOutoverEnumNormal drive output from peripheral signal selected by funcsel
	RegisterGpio23ctrlFieldOutoverEnumNormal RegisterGpio23ctrlFieldOutoverEnumType = 0x0

	// RegisterGpio23ctrlFieldOutoverEnumInvert drive output from inverse of peripheral signal selected by funcsel
	RegisterGpio23ctrlFieldOutoverEnumInvert RegisterGpio23ctrlFieldOutoverEnumType = 0x1

	// RegisterGpio23ctrlFieldOutoverEnumLow drive output low
	RegisterGpio23ctrlFieldOutoverEnumLow RegisterGpio23ctrlFieldOutoverEnumType = 0x2

	// RegisterGpio23ctrlFieldOutoverEnumHigh drive output high
	RegisterGpio23ctrlFieldOutoverEnumHigh RegisterGpio23ctrlFieldOutoverEnumType = 0x3

	RegisterGpio23ctrlFieldOutoverShift = 8
	RegisterGpio23ctrlFieldOutoverMask  = 0x300
)

func (r *RegisterGpio23ctrlType) GetOutover() RegisterGpio23ctrlFieldOutoverEnumType {
	return RegisterGpio23ctrlFieldOutoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio23ctrlFieldOutoverMask) >> RegisterGpio23ctrlFieldOutoverShift)
}

func (r *RegisterGpio23ctrlType) SetOutover(value RegisterGpio23ctrlFieldOutoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio23ctrlFieldOutoverMask)|(uint32(value)<<RegisterGpio23ctrlFieldOutoverShift))
}

type RegisterGpio23ctrlFieldOeoverEnumType uint8

const (
	// RegisterGpio23ctrlFieldOeoverEnumNormal drive output enable from peripheral signal selected by funcsel
	RegisterGpio23ctrlFieldOeoverEnumNormal RegisterGpio23ctrlFieldOeoverEnumType = 0x0

	// RegisterGpio23ctrlFieldOeoverEnumInvert drive output enable from inverse of peripheral signal selected by funcsel
	RegisterGpio23ctrlFieldOeoverEnumInvert RegisterGpio23ctrlFieldOeoverEnumType = 0x1

	// RegisterGpio23ctrlFieldOeoverEnumDisable disable output
	RegisterGpio23ctrlFieldOeoverEnumDisable RegisterGpio23ctrlFieldOeoverEnumType = 0x2

	// RegisterGpio23ctrlFieldOeoverEnumEnable enable output
	RegisterGpio23ctrlFieldOeoverEnumEnable RegisterGpio23ctrlFieldOeoverEnumType = 0x3

	RegisterGpio23ctrlFieldOeoverShift = 12
	RegisterGpio23ctrlFieldOeoverMask  = 0x3000
)

func (r *RegisterGpio23ctrlType) GetOeover() RegisterGpio23ctrlFieldOeoverEnumType {
	return RegisterGpio23ctrlFieldOeoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio23ctrlFieldOeoverMask) >> RegisterGpio23ctrlFieldOeoverShift)
}

func (r *RegisterGpio23ctrlType) SetOeover(value RegisterGpio23ctrlFieldOeoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio23ctrlFieldOeoverMask)|(uint32(value)<<RegisterGpio23ctrlFieldOeoverShift))
}

type RegisterGpio23ctrlFieldInoverEnumType uint8

const (
	// RegisterGpio23ctrlFieldInoverEnumNormal don't invert the peri input
	RegisterGpio23ctrlFieldInoverEnumNormal RegisterGpio23ctrlFieldInoverEnumType = 0x0

	// RegisterGpio23ctrlFieldInoverEnumInvert invert the peri input
	RegisterGpio23ctrlFieldInoverEnumInvert RegisterGpio23ctrlFieldInoverEnumType = 0x1

	// RegisterGpio23ctrlFieldInoverEnumLow drive peri input low
	RegisterGpio23ctrlFieldInoverEnumLow RegisterGpio23ctrlFieldInoverEnumType = 0x2

	// RegisterGpio23ctrlFieldInoverEnumHigh drive peri input high
	RegisterGpio23ctrlFieldInoverEnumHigh RegisterGpio23ctrlFieldInoverEnumType = 0x3

	RegisterGpio23ctrlFieldInoverShift = 16
	RegisterGpio23ctrlFieldInoverMask  = 0x30000
)

func (r *RegisterGpio23ctrlType) GetInover() RegisterGpio23ctrlFieldInoverEnumType {
	return RegisterGpio23ctrlFieldInoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio23ctrlFieldInoverMask) >> RegisterGpio23ctrlFieldInoverShift)
}

func (r *RegisterGpio23ctrlType) SetInover(value RegisterGpio23ctrlFieldInoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio23ctrlFieldInoverMask)|(uint32(value)<<RegisterGpio23ctrlFieldInoverShift))
}

type RegisterGpio23ctrlFieldIrqoverEnumType uint8

const (
	// RegisterGpio23ctrlFieldIrqoverEnumNormal don't invert the interrupt
	RegisterGpio23ctrlFieldIrqoverEnumNormal RegisterGpio23ctrlFieldIrqoverEnumType = 0x0

	// RegisterGpio23ctrlFieldIrqoverEnumInvert invert the interrupt
	RegisterGpio23ctrlFieldIrqoverEnumInvert RegisterGpio23ctrlFieldIrqoverEnumType = 0x1

	// RegisterGpio23ctrlFieldIrqoverEnumLow drive interrupt low
	RegisterGpio23ctrlFieldIrqoverEnumLow RegisterGpio23ctrlFieldIrqoverEnumType = 0x2

	// RegisterGpio23ctrlFieldIrqoverEnumHigh drive interrupt high
	RegisterGpio23ctrlFieldIrqoverEnumHigh RegisterGpio23ctrlFieldIrqoverEnumType = 0x3

	RegisterGpio23ctrlFieldIrqoverShift = 28
	RegisterGpio23ctrlFieldIrqoverMask  = 0x30000000
)

func (r *RegisterGpio23ctrlType) GetIrqover() RegisterGpio23ctrlFieldIrqoverEnumType {
	return RegisterGpio23ctrlFieldIrqoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio23ctrlFieldIrqoverMask) >> RegisterGpio23ctrlFieldIrqoverShift)
}

func (r *RegisterGpio23ctrlType) SetIrqover(value RegisterGpio23ctrlFieldIrqoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio23ctrlFieldIrqoverMask)|(uint32(value)<<RegisterGpio23ctrlFieldIrqoverShift))
}

// RegisterGpio24statusType GPIO status
type RegisterGpio24statusType uint32

func (r *RegisterGpio24statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio24statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio24statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio24statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio24statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio24statusFieldOutfromperiShift = 8
	RegisterGpio24statusFieldOutfromperiMask  = 0x100
)

// GetOutfromperi output signal from selected peripheral, before register override is applied
func (r *RegisterGpio24statusType) GetOutfromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio24statusFieldOutfromperiMask) != 0
}

const (
	RegisterGpio24statusFieldOuttopadShift = 9
	RegisterGpio24statusFieldOuttopadMask  = 0x200
)

// GetOuttopad output signal to pad after register override is applied
func (r *RegisterGpio24statusType) GetOuttopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio24statusFieldOuttopadMask) != 0
}

const (
	RegisterGpio24statusFieldOefromperiShift = 12
	RegisterGpio24statusFieldOefromperiMask  = 0x1000
)

// GetOefromperi output enable from selected peripheral, before register override is applied
func (r *RegisterGpio24statusType) GetOefromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio24statusFieldOefromperiMask) != 0
}

const (
	RegisterGpio24statusFieldOetopadShift = 13
	RegisterGpio24statusFieldOetopadMask  = 0x2000
)

// GetOetopad output enable to pad after register override is applied
func (r *RegisterGpio24statusType) GetOetopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio24statusFieldOetopadMask) != 0
}

const (
	RegisterGpio24statusFieldInfrompadShift = 17
	RegisterGpio24statusFieldInfrompadMask  = 0x20000
)

// GetInfrompad input signal from pad, before override is applied
func (r *RegisterGpio24statusType) GetInfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio24statusFieldInfrompadMask) != 0
}

const (
	RegisterGpio24statusFieldIntoperiShift = 19
	RegisterGpio24statusFieldIntoperiMask  = 0x80000
)

// GetIntoperi input signal to peripheral, after override is applied
func (r *RegisterGpio24statusType) GetIntoperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio24statusFieldIntoperiMask) != 0
}

const (
	RegisterGpio24statusFieldIrqfrompadShift = 24
	RegisterGpio24statusFieldIrqfrompadMask  = 0x1000000
)

// GetIrqfrompad interrupt from pad before override is applied
func (r *RegisterGpio24statusType) GetIrqfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio24statusFieldIrqfrompadMask) != 0
}

const (
	RegisterGpio24statusFieldIrqtoprocShift = 26
	RegisterGpio24statusFieldIrqtoprocMask  = 0x4000000
)

// GetIrqtoproc interrupt to processors, after override is applied
func (r *RegisterGpio24statusType) GetIrqtoproc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio24statusFieldIrqtoprocMask) != 0
}

// RegisterGpio24ctrlType GPIO control including function select and overrides.
type RegisterGpio24ctrlType uint32

func (r *RegisterGpio24ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio24ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio24ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio24ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio24ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpio24ctrlFieldFuncselEnumType uint8

const (
	RegisterGpio24ctrlFieldFuncselEnumSpi1_rx                    RegisterGpio24ctrlFieldFuncselEnumType = 0x1
	RegisterGpio24ctrlFieldFuncselEnumUart1_tx                   RegisterGpio24ctrlFieldFuncselEnumType = 0x2
	RegisterGpio24ctrlFieldFuncselEnumI2c0_sda                   RegisterGpio24ctrlFieldFuncselEnumType = 0x3
	RegisterGpio24ctrlFieldFuncselEnumPwm_a_4                    RegisterGpio24ctrlFieldFuncselEnumType = 0x4
	RegisterGpio24ctrlFieldFuncselEnumSio_24                     RegisterGpio24ctrlFieldFuncselEnumType = 0x5
	RegisterGpio24ctrlFieldFuncselEnumPio0_24                    RegisterGpio24ctrlFieldFuncselEnumType = 0x6
	RegisterGpio24ctrlFieldFuncselEnumPio1_24                    RegisterGpio24ctrlFieldFuncselEnumType = 0x7
	RegisterGpio24ctrlFieldFuncselEnumClocks_gpout_2             RegisterGpio24ctrlFieldFuncselEnumType = 0x8
	RegisterGpio24ctrlFieldFuncselEnumUsb_muxing_overcurr_detect RegisterGpio24ctrlFieldFuncselEnumType = 0x9
	RegisterGpio24ctrlFieldFuncselEnumNull                       RegisterGpio24ctrlFieldFuncselEnumType = 0x1f

	RegisterGpio24ctrlFieldFuncselShift = 0
	RegisterGpio24ctrlFieldFuncselMask  = 0x1f
)

// GetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio24ctrlType) GetFuncsel() RegisterGpio24ctrlFieldFuncselEnumType {
	return RegisterGpio24ctrlFieldFuncselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio24ctrlFieldFuncselMask) >> RegisterGpio24ctrlFieldFuncselShift)
}

// SetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio24ctrlType) SetFuncsel(value RegisterGpio24ctrlFieldFuncselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio24ctrlFieldFuncselMask)|(uint32(value)<<RegisterGpio24ctrlFieldFuncselShift))
}

type RegisterGpio24ctrlFieldOutoverEnumType uint8

const (
	// RegisterGpio24ctrlFieldOutoverEnumNormal drive output from peripheral signal selected by funcsel
	RegisterGpio24ctrlFieldOutoverEnumNormal RegisterGpio24ctrlFieldOutoverEnumType = 0x0

	// RegisterGpio24ctrlFieldOutoverEnumInvert drive output from inverse of peripheral signal selected by funcsel
	RegisterGpio24ctrlFieldOutoverEnumInvert RegisterGpio24ctrlFieldOutoverEnumType = 0x1

	// RegisterGpio24ctrlFieldOutoverEnumLow drive output low
	RegisterGpio24ctrlFieldOutoverEnumLow RegisterGpio24ctrlFieldOutoverEnumType = 0x2

	// RegisterGpio24ctrlFieldOutoverEnumHigh drive output high
	RegisterGpio24ctrlFieldOutoverEnumHigh RegisterGpio24ctrlFieldOutoverEnumType = 0x3

	RegisterGpio24ctrlFieldOutoverShift = 8
	RegisterGpio24ctrlFieldOutoverMask  = 0x300
)

func (r *RegisterGpio24ctrlType) GetOutover() RegisterGpio24ctrlFieldOutoverEnumType {
	return RegisterGpio24ctrlFieldOutoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio24ctrlFieldOutoverMask) >> RegisterGpio24ctrlFieldOutoverShift)
}

func (r *RegisterGpio24ctrlType) SetOutover(value RegisterGpio24ctrlFieldOutoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio24ctrlFieldOutoverMask)|(uint32(value)<<RegisterGpio24ctrlFieldOutoverShift))
}

type RegisterGpio24ctrlFieldOeoverEnumType uint8

const (
	// RegisterGpio24ctrlFieldOeoverEnumNormal drive output enable from peripheral signal selected by funcsel
	RegisterGpio24ctrlFieldOeoverEnumNormal RegisterGpio24ctrlFieldOeoverEnumType = 0x0

	// RegisterGpio24ctrlFieldOeoverEnumInvert drive output enable from inverse of peripheral signal selected by funcsel
	RegisterGpio24ctrlFieldOeoverEnumInvert RegisterGpio24ctrlFieldOeoverEnumType = 0x1

	// RegisterGpio24ctrlFieldOeoverEnumDisable disable output
	RegisterGpio24ctrlFieldOeoverEnumDisable RegisterGpio24ctrlFieldOeoverEnumType = 0x2

	// RegisterGpio24ctrlFieldOeoverEnumEnable enable output
	RegisterGpio24ctrlFieldOeoverEnumEnable RegisterGpio24ctrlFieldOeoverEnumType = 0x3

	RegisterGpio24ctrlFieldOeoverShift = 12
	RegisterGpio24ctrlFieldOeoverMask  = 0x3000
)

func (r *RegisterGpio24ctrlType) GetOeover() RegisterGpio24ctrlFieldOeoverEnumType {
	return RegisterGpio24ctrlFieldOeoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio24ctrlFieldOeoverMask) >> RegisterGpio24ctrlFieldOeoverShift)
}

func (r *RegisterGpio24ctrlType) SetOeover(value RegisterGpio24ctrlFieldOeoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio24ctrlFieldOeoverMask)|(uint32(value)<<RegisterGpio24ctrlFieldOeoverShift))
}

type RegisterGpio24ctrlFieldInoverEnumType uint8

const (
	// RegisterGpio24ctrlFieldInoverEnumNormal don't invert the peri input
	RegisterGpio24ctrlFieldInoverEnumNormal RegisterGpio24ctrlFieldInoverEnumType = 0x0

	// RegisterGpio24ctrlFieldInoverEnumInvert invert the peri input
	RegisterGpio24ctrlFieldInoverEnumInvert RegisterGpio24ctrlFieldInoverEnumType = 0x1

	// RegisterGpio24ctrlFieldInoverEnumLow drive peri input low
	RegisterGpio24ctrlFieldInoverEnumLow RegisterGpio24ctrlFieldInoverEnumType = 0x2

	// RegisterGpio24ctrlFieldInoverEnumHigh drive peri input high
	RegisterGpio24ctrlFieldInoverEnumHigh RegisterGpio24ctrlFieldInoverEnumType = 0x3

	RegisterGpio24ctrlFieldInoverShift = 16
	RegisterGpio24ctrlFieldInoverMask  = 0x30000
)

func (r *RegisterGpio24ctrlType) GetInover() RegisterGpio24ctrlFieldInoverEnumType {
	return RegisterGpio24ctrlFieldInoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio24ctrlFieldInoverMask) >> RegisterGpio24ctrlFieldInoverShift)
}

func (r *RegisterGpio24ctrlType) SetInover(value RegisterGpio24ctrlFieldInoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio24ctrlFieldInoverMask)|(uint32(value)<<RegisterGpio24ctrlFieldInoverShift))
}

type RegisterGpio24ctrlFieldIrqoverEnumType uint8

const (
	// RegisterGpio24ctrlFieldIrqoverEnumNormal don't invert the interrupt
	RegisterGpio24ctrlFieldIrqoverEnumNormal RegisterGpio24ctrlFieldIrqoverEnumType = 0x0

	// RegisterGpio24ctrlFieldIrqoverEnumInvert invert the interrupt
	RegisterGpio24ctrlFieldIrqoverEnumInvert RegisterGpio24ctrlFieldIrqoverEnumType = 0x1

	// RegisterGpio24ctrlFieldIrqoverEnumLow drive interrupt low
	RegisterGpio24ctrlFieldIrqoverEnumLow RegisterGpio24ctrlFieldIrqoverEnumType = 0x2

	// RegisterGpio24ctrlFieldIrqoverEnumHigh drive interrupt high
	RegisterGpio24ctrlFieldIrqoverEnumHigh RegisterGpio24ctrlFieldIrqoverEnumType = 0x3

	RegisterGpio24ctrlFieldIrqoverShift = 28
	RegisterGpio24ctrlFieldIrqoverMask  = 0x30000000
)

func (r *RegisterGpio24ctrlType) GetIrqover() RegisterGpio24ctrlFieldIrqoverEnumType {
	return RegisterGpio24ctrlFieldIrqoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio24ctrlFieldIrqoverMask) >> RegisterGpio24ctrlFieldIrqoverShift)
}

func (r *RegisterGpio24ctrlType) SetIrqover(value RegisterGpio24ctrlFieldIrqoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio24ctrlFieldIrqoverMask)|(uint32(value)<<RegisterGpio24ctrlFieldIrqoverShift))
}

// RegisterGpio25statusType GPIO status
type RegisterGpio25statusType uint32

func (r *RegisterGpio25statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio25statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio25statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio25statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio25statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio25statusFieldOutfromperiShift = 8
	RegisterGpio25statusFieldOutfromperiMask  = 0x100
)

// GetOutfromperi output signal from selected peripheral, before register override is applied
func (r *RegisterGpio25statusType) GetOutfromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio25statusFieldOutfromperiMask) != 0
}

const (
	RegisterGpio25statusFieldOuttopadShift = 9
	RegisterGpio25statusFieldOuttopadMask  = 0x200
)

// GetOuttopad output signal to pad after register override is applied
func (r *RegisterGpio25statusType) GetOuttopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio25statusFieldOuttopadMask) != 0
}

const (
	RegisterGpio25statusFieldOefromperiShift = 12
	RegisterGpio25statusFieldOefromperiMask  = 0x1000
)

// GetOefromperi output enable from selected peripheral, before register override is applied
func (r *RegisterGpio25statusType) GetOefromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio25statusFieldOefromperiMask) != 0
}

const (
	RegisterGpio25statusFieldOetopadShift = 13
	RegisterGpio25statusFieldOetopadMask  = 0x2000
)

// GetOetopad output enable to pad after register override is applied
func (r *RegisterGpio25statusType) GetOetopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio25statusFieldOetopadMask) != 0
}

const (
	RegisterGpio25statusFieldInfrompadShift = 17
	RegisterGpio25statusFieldInfrompadMask  = 0x20000
)

// GetInfrompad input signal from pad, before override is applied
func (r *RegisterGpio25statusType) GetInfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio25statusFieldInfrompadMask) != 0
}

const (
	RegisterGpio25statusFieldIntoperiShift = 19
	RegisterGpio25statusFieldIntoperiMask  = 0x80000
)

// GetIntoperi input signal to peripheral, after override is applied
func (r *RegisterGpio25statusType) GetIntoperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio25statusFieldIntoperiMask) != 0
}

const (
	RegisterGpio25statusFieldIrqfrompadShift = 24
	RegisterGpio25statusFieldIrqfrompadMask  = 0x1000000
)

// GetIrqfrompad interrupt from pad before override is applied
func (r *RegisterGpio25statusType) GetIrqfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio25statusFieldIrqfrompadMask) != 0
}

const (
	RegisterGpio25statusFieldIrqtoprocShift = 26
	RegisterGpio25statusFieldIrqtoprocMask  = 0x4000000
)

// GetIrqtoproc interrupt to processors, after override is applied
func (r *RegisterGpio25statusType) GetIrqtoproc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio25statusFieldIrqtoprocMask) != 0
}

// RegisterGpio25ctrlType GPIO control including function select and overrides.
type RegisterGpio25ctrlType uint32

func (r *RegisterGpio25ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio25ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio25ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio25ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio25ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpio25ctrlFieldFuncselEnumType uint8

const (
	RegisterGpio25ctrlFieldFuncselEnumSpi1_ss_n              RegisterGpio25ctrlFieldFuncselEnumType = 0x1
	RegisterGpio25ctrlFieldFuncselEnumUart1_rx               RegisterGpio25ctrlFieldFuncselEnumType = 0x2
	RegisterGpio25ctrlFieldFuncselEnumI2c0_scl               RegisterGpio25ctrlFieldFuncselEnumType = 0x3
	RegisterGpio25ctrlFieldFuncselEnumPwm_b_4                RegisterGpio25ctrlFieldFuncselEnumType = 0x4
	RegisterGpio25ctrlFieldFuncselEnumSio_25                 RegisterGpio25ctrlFieldFuncselEnumType = 0x5
	RegisterGpio25ctrlFieldFuncselEnumPio0_25                RegisterGpio25ctrlFieldFuncselEnumType = 0x6
	RegisterGpio25ctrlFieldFuncselEnumPio1_25                RegisterGpio25ctrlFieldFuncselEnumType = 0x7
	RegisterGpio25ctrlFieldFuncselEnumClocks_gpout_3         RegisterGpio25ctrlFieldFuncselEnumType = 0x8
	RegisterGpio25ctrlFieldFuncselEnumUsb_muxing_vbus_detect RegisterGpio25ctrlFieldFuncselEnumType = 0x9
	RegisterGpio25ctrlFieldFuncselEnumNull                   RegisterGpio25ctrlFieldFuncselEnumType = 0x1f

	RegisterGpio25ctrlFieldFuncselShift = 0
	RegisterGpio25ctrlFieldFuncselMask  = 0x1f
)

// GetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio25ctrlType) GetFuncsel() RegisterGpio25ctrlFieldFuncselEnumType {
	return RegisterGpio25ctrlFieldFuncselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio25ctrlFieldFuncselMask) >> RegisterGpio25ctrlFieldFuncselShift)
}

// SetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio25ctrlType) SetFuncsel(value RegisterGpio25ctrlFieldFuncselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio25ctrlFieldFuncselMask)|(uint32(value)<<RegisterGpio25ctrlFieldFuncselShift))
}

type RegisterGpio25ctrlFieldOutoverEnumType uint8

const (
	// RegisterGpio25ctrlFieldOutoverEnumNormal drive output from peripheral signal selected by funcsel
	RegisterGpio25ctrlFieldOutoverEnumNormal RegisterGpio25ctrlFieldOutoverEnumType = 0x0

	// RegisterGpio25ctrlFieldOutoverEnumInvert drive output from inverse of peripheral signal selected by funcsel
	RegisterGpio25ctrlFieldOutoverEnumInvert RegisterGpio25ctrlFieldOutoverEnumType = 0x1

	// RegisterGpio25ctrlFieldOutoverEnumLow drive output low
	RegisterGpio25ctrlFieldOutoverEnumLow RegisterGpio25ctrlFieldOutoverEnumType = 0x2

	// RegisterGpio25ctrlFieldOutoverEnumHigh drive output high
	RegisterGpio25ctrlFieldOutoverEnumHigh RegisterGpio25ctrlFieldOutoverEnumType = 0x3

	RegisterGpio25ctrlFieldOutoverShift = 8
	RegisterGpio25ctrlFieldOutoverMask  = 0x300
)

func (r *RegisterGpio25ctrlType) GetOutover() RegisterGpio25ctrlFieldOutoverEnumType {
	return RegisterGpio25ctrlFieldOutoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio25ctrlFieldOutoverMask) >> RegisterGpio25ctrlFieldOutoverShift)
}

func (r *RegisterGpio25ctrlType) SetOutover(value RegisterGpio25ctrlFieldOutoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio25ctrlFieldOutoverMask)|(uint32(value)<<RegisterGpio25ctrlFieldOutoverShift))
}

type RegisterGpio25ctrlFieldOeoverEnumType uint8

const (
	// RegisterGpio25ctrlFieldOeoverEnumNormal drive output enable from peripheral signal selected by funcsel
	RegisterGpio25ctrlFieldOeoverEnumNormal RegisterGpio25ctrlFieldOeoverEnumType = 0x0

	// RegisterGpio25ctrlFieldOeoverEnumInvert drive output enable from inverse of peripheral signal selected by funcsel
	RegisterGpio25ctrlFieldOeoverEnumInvert RegisterGpio25ctrlFieldOeoverEnumType = 0x1

	// RegisterGpio25ctrlFieldOeoverEnumDisable disable output
	RegisterGpio25ctrlFieldOeoverEnumDisable RegisterGpio25ctrlFieldOeoverEnumType = 0x2

	// RegisterGpio25ctrlFieldOeoverEnumEnable enable output
	RegisterGpio25ctrlFieldOeoverEnumEnable RegisterGpio25ctrlFieldOeoverEnumType = 0x3

	RegisterGpio25ctrlFieldOeoverShift = 12
	RegisterGpio25ctrlFieldOeoverMask  = 0x3000
)

func (r *RegisterGpio25ctrlType) GetOeover() RegisterGpio25ctrlFieldOeoverEnumType {
	return RegisterGpio25ctrlFieldOeoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio25ctrlFieldOeoverMask) >> RegisterGpio25ctrlFieldOeoverShift)
}

func (r *RegisterGpio25ctrlType) SetOeover(value RegisterGpio25ctrlFieldOeoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio25ctrlFieldOeoverMask)|(uint32(value)<<RegisterGpio25ctrlFieldOeoverShift))
}

type RegisterGpio25ctrlFieldInoverEnumType uint8

const (
	// RegisterGpio25ctrlFieldInoverEnumNormal don't invert the peri input
	RegisterGpio25ctrlFieldInoverEnumNormal RegisterGpio25ctrlFieldInoverEnumType = 0x0

	// RegisterGpio25ctrlFieldInoverEnumInvert invert the peri input
	RegisterGpio25ctrlFieldInoverEnumInvert RegisterGpio25ctrlFieldInoverEnumType = 0x1

	// RegisterGpio25ctrlFieldInoverEnumLow drive peri input low
	RegisterGpio25ctrlFieldInoverEnumLow RegisterGpio25ctrlFieldInoverEnumType = 0x2

	// RegisterGpio25ctrlFieldInoverEnumHigh drive peri input high
	RegisterGpio25ctrlFieldInoverEnumHigh RegisterGpio25ctrlFieldInoverEnumType = 0x3

	RegisterGpio25ctrlFieldInoverShift = 16
	RegisterGpio25ctrlFieldInoverMask  = 0x30000
)

func (r *RegisterGpio25ctrlType) GetInover() RegisterGpio25ctrlFieldInoverEnumType {
	return RegisterGpio25ctrlFieldInoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio25ctrlFieldInoverMask) >> RegisterGpio25ctrlFieldInoverShift)
}

func (r *RegisterGpio25ctrlType) SetInover(value RegisterGpio25ctrlFieldInoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio25ctrlFieldInoverMask)|(uint32(value)<<RegisterGpio25ctrlFieldInoverShift))
}

type RegisterGpio25ctrlFieldIrqoverEnumType uint8

const (
	// RegisterGpio25ctrlFieldIrqoverEnumNormal don't invert the interrupt
	RegisterGpio25ctrlFieldIrqoverEnumNormal RegisterGpio25ctrlFieldIrqoverEnumType = 0x0

	// RegisterGpio25ctrlFieldIrqoverEnumInvert invert the interrupt
	RegisterGpio25ctrlFieldIrqoverEnumInvert RegisterGpio25ctrlFieldIrqoverEnumType = 0x1

	// RegisterGpio25ctrlFieldIrqoverEnumLow drive interrupt low
	RegisterGpio25ctrlFieldIrqoverEnumLow RegisterGpio25ctrlFieldIrqoverEnumType = 0x2

	// RegisterGpio25ctrlFieldIrqoverEnumHigh drive interrupt high
	RegisterGpio25ctrlFieldIrqoverEnumHigh RegisterGpio25ctrlFieldIrqoverEnumType = 0x3

	RegisterGpio25ctrlFieldIrqoverShift = 28
	RegisterGpio25ctrlFieldIrqoverMask  = 0x30000000
)

func (r *RegisterGpio25ctrlType) GetIrqover() RegisterGpio25ctrlFieldIrqoverEnumType {
	return RegisterGpio25ctrlFieldIrqoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio25ctrlFieldIrqoverMask) >> RegisterGpio25ctrlFieldIrqoverShift)
}

func (r *RegisterGpio25ctrlType) SetIrqover(value RegisterGpio25ctrlFieldIrqoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio25ctrlFieldIrqoverMask)|(uint32(value)<<RegisterGpio25ctrlFieldIrqoverShift))
}

// RegisterGpio26statusType GPIO status
type RegisterGpio26statusType uint32

func (r *RegisterGpio26statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio26statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio26statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio26statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio26statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio26statusFieldOutfromperiShift = 8
	RegisterGpio26statusFieldOutfromperiMask  = 0x100
)

// GetOutfromperi output signal from selected peripheral, before register override is applied
func (r *RegisterGpio26statusType) GetOutfromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio26statusFieldOutfromperiMask) != 0
}

const (
	RegisterGpio26statusFieldOuttopadShift = 9
	RegisterGpio26statusFieldOuttopadMask  = 0x200
)

// GetOuttopad output signal to pad after register override is applied
func (r *RegisterGpio26statusType) GetOuttopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio26statusFieldOuttopadMask) != 0
}

const (
	RegisterGpio26statusFieldOefromperiShift = 12
	RegisterGpio26statusFieldOefromperiMask  = 0x1000
)

// GetOefromperi output enable from selected peripheral, before register override is applied
func (r *RegisterGpio26statusType) GetOefromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio26statusFieldOefromperiMask) != 0
}

const (
	RegisterGpio26statusFieldOetopadShift = 13
	RegisterGpio26statusFieldOetopadMask  = 0x2000
)

// GetOetopad output enable to pad after register override is applied
func (r *RegisterGpio26statusType) GetOetopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio26statusFieldOetopadMask) != 0
}

const (
	RegisterGpio26statusFieldInfrompadShift = 17
	RegisterGpio26statusFieldInfrompadMask  = 0x20000
)

// GetInfrompad input signal from pad, before override is applied
func (r *RegisterGpio26statusType) GetInfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio26statusFieldInfrompadMask) != 0
}

const (
	RegisterGpio26statusFieldIntoperiShift = 19
	RegisterGpio26statusFieldIntoperiMask  = 0x80000
)

// GetIntoperi input signal to peripheral, after override is applied
func (r *RegisterGpio26statusType) GetIntoperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio26statusFieldIntoperiMask) != 0
}

const (
	RegisterGpio26statusFieldIrqfrompadShift = 24
	RegisterGpio26statusFieldIrqfrompadMask  = 0x1000000
)

// GetIrqfrompad interrupt from pad before override is applied
func (r *RegisterGpio26statusType) GetIrqfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio26statusFieldIrqfrompadMask) != 0
}

const (
	RegisterGpio26statusFieldIrqtoprocShift = 26
	RegisterGpio26statusFieldIrqtoprocMask  = 0x4000000
)

// GetIrqtoproc interrupt to processors, after override is applied
func (r *RegisterGpio26statusType) GetIrqtoproc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio26statusFieldIrqtoprocMask) != 0
}

// RegisterGpio26ctrlType GPIO control including function select and overrides.
type RegisterGpio26ctrlType uint32

func (r *RegisterGpio26ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio26ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio26ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio26ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio26ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpio26ctrlFieldFuncselEnumType uint8

const (
	RegisterGpio26ctrlFieldFuncselEnumSpi1_sclk          RegisterGpio26ctrlFieldFuncselEnumType = 0x1
	RegisterGpio26ctrlFieldFuncselEnumUart1_cts          RegisterGpio26ctrlFieldFuncselEnumType = 0x2
	RegisterGpio26ctrlFieldFuncselEnumI2c1_sda           RegisterGpio26ctrlFieldFuncselEnumType = 0x3
	RegisterGpio26ctrlFieldFuncselEnumPwm_a_5            RegisterGpio26ctrlFieldFuncselEnumType = 0x4
	RegisterGpio26ctrlFieldFuncselEnumSio_26             RegisterGpio26ctrlFieldFuncselEnumType = 0x5
	RegisterGpio26ctrlFieldFuncselEnumPio0_26            RegisterGpio26ctrlFieldFuncselEnumType = 0x6
	RegisterGpio26ctrlFieldFuncselEnumPio1_26            RegisterGpio26ctrlFieldFuncselEnumType = 0x7
	RegisterGpio26ctrlFieldFuncselEnumUsb_muxing_vbus_en RegisterGpio26ctrlFieldFuncselEnumType = 0x9
	RegisterGpio26ctrlFieldFuncselEnumNull               RegisterGpio26ctrlFieldFuncselEnumType = 0x1f

	RegisterGpio26ctrlFieldFuncselShift = 0
	RegisterGpio26ctrlFieldFuncselMask  = 0x1f
)

// GetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio26ctrlType) GetFuncsel() RegisterGpio26ctrlFieldFuncselEnumType {
	return RegisterGpio26ctrlFieldFuncselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio26ctrlFieldFuncselMask) >> RegisterGpio26ctrlFieldFuncselShift)
}

// SetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio26ctrlType) SetFuncsel(value RegisterGpio26ctrlFieldFuncselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio26ctrlFieldFuncselMask)|(uint32(value)<<RegisterGpio26ctrlFieldFuncselShift))
}

type RegisterGpio26ctrlFieldOutoverEnumType uint8

const (
	// RegisterGpio26ctrlFieldOutoverEnumNormal drive output from peripheral signal selected by funcsel
	RegisterGpio26ctrlFieldOutoverEnumNormal RegisterGpio26ctrlFieldOutoverEnumType = 0x0

	// RegisterGpio26ctrlFieldOutoverEnumInvert drive output from inverse of peripheral signal selected by funcsel
	RegisterGpio26ctrlFieldOutoverEnumInvert RegisterGpio26ctrlFieldOutoverEnumType = 0x1

	// RegisterGpio26ctrlFieldOutoverEnumLow drive output low
	RegisterGpio26ctrlFieldOutoverEnumLow RegisterGpio26ctrlFieldOutoverEnumType = 0x2

	// RegisterGpio26ctrlFieldOutoverEnumHigh drive output high
	RegisterGpio26ctrlFieldOutoverEnumHigh RegisterGpio26ctrlFieldOutoverEnumType = 0x3

	RegisterGpio26ctrlFieldOutoverShift = 8
	RegisterGpio26ctrlFieldOutoverMask  = 0x300
)

func (r *RegisterGpio26ctrlType) GetOutover() RegisterGpio26ctrlFieldOutoverEnumType {
	return RegisterGpio26ctrlFieldOutoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio26ctrlFieldOutoverMask) >> RegisterGpio26ctrlFieldOutoverShift)
}

func (r *RegisterGpio26ctrlType) SetOutover(value RegisterGpio26ctrlFieldOutoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio26ctrlFieldOutoverMask)|(uint32(value)<<RegisterGpio26ctrlFieldOutoverShift))
}

type RegisterGpio26ctrlFieldOeoverEnumType uint8

const (
	// RegisterGpio26ctrlFieldOeoverEnumNormal drive output enable from peripheral signal selected by funcsel
	RegisterGpio26ctrlFieldOeoverEnumNormal RegisterGpio26ctrlFieldOeoverEnumType = 0x0

	// RegisterGpio26ctrlFieldOeoverEnumInvert drive output enable from inverse of peripheral signal selected by funcsel
	RegisterGpio26ctrlFieldOeoverEnumInvert RegisterGpio26ctrlFieldOeoverEnumType = 0x1

	// RegisterGpio26ctrlFieldOeoverEnumDisable disable output
	RegisterGpio26ctrlFieldOeoverEnumDisable RegisterGpio26ctrlFieldOeoverEnumType = 0x2

	// RegisterGpio26ctrlFieldOeoverEnumEnable enable output
	RegisterGpio26ctrlFieldOeoverEnumEnable RegisterGpio26ctrlFieldOeoverEnumType = 0x3

	RegisterGpio26ctrlFieldOeoverShift = 12
	RegisterGpio26ctrlFieldOeoverMask  = 0x3000
)

func (r *RegisterGpio26ctrlType) GetOeover() RegisterGpio26ctrlFieldOeoverEnumType {
	return RegisterGpio26ctrlFieldOeoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio26ctrlFieldOeoverMask) >> RegisterGpio26ctrlFieldOeoverShift)
}

func (r *RegisterGpio26ctrlType) SetOeover(value RegisterGpio26ctrlFieldOeoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio26ctrlFieldOeoverMask)|(uint32(value)<<RegisterGpio26ctrlFieldOeoverShift))
}

type RegisterGpio26ctrlFieldInoverEnumType uint8

const (
	// RegisterGpio26ctrlFieldInoverEnumNormal don't invert the peri input
	RegisterGpio26ctrlFieldInoverEnumNormal RegisterGpio26ctrlFieldInoverEnumType = 0x0

	// RegisterGpio26ctrlFieldInoverEnumInvert invert the peri input
	RegisterGpio26ctrlFieldInoverEnumInvert RegisterGpio26ctrlFieldInoverEnumType = 0x1

	// RegisterGpio26ctrlFieldInoverEnumLow drive peri input low
	RegisterGpio26ctrlFieldInoverEnumLow RegisterGpio26ctrlFieldInoverEnumType = 0x2

	// RegisterGpio26ctrlFieldInoverEnumHigh drive peri input high
	RegisterGpio26ctrlFieldInoverEnumHigh RegisterGpio26ctrlFieldInoverEnumType = 0x3

	RegisterGpio26ctrlFieldInoverShift = 16
	RegisterGpio26ctrlFieldInoverMask  = 0x30000
)

func (r *RegisterGpio26ctrlType) GetInover() RegisterGpio26ctrlFieldInoverEnumType {
	return RegisterGpio26ctrlFieldInoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio26ctrlFieldInoverMask) >> RegisterGpio26ctrlFieldInoverShift)
}

func (r *RegisterGpio26ctrlType) SetInover(value RegisterGpio26ctrlFieldInoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio26ctrlFieldInoverMask)|(uint32(value)<<RegisterGpio26ctrlFieldInoverShift))
}

type RegisterGpio26ctrlFieldIrqoverEnumType uint8

const (
	// RegisterGpio26ctrlFieldIrqoverEnumNormal don't invert the interrupt
	RegisterGpio26ctrlFieldIrqoverEnumNormal RegisterGpio26ctrlFieldIrqoverEnumType = 0x0

	// RegisterGpio26ctrlFieldIrqoverEnumInvert invert the interrupt
	RegisterGpio26ctrlFieldIrqoverEnumInvert RegisterGpio26ctrlFieldIrqoverEnumType = 0x1

	// RegisterGpio26ctrlFieldIrqoverEnumLow drive interrupt low
	RegisterGpio26ctrlFieldIrqoverEnumLow RegisterGpio26ctrlFieldIrqoverEnumType = 0x2

	// RegisterGpio26ctrlFieldIrqoverEnumHigh drive interrupt high
	RegisterGpio26ctrlFieldIrqoverEnumHigh RegisterGpio26ctrlFieldIrqoverEnumType = 0x3

	RegisterGpio26ctrlFieldIrqoverShift = 28
	RegisterGpio26ctrlFieldIrqoverMask  = 0x30000000
)

func (r *RegisterGpio26ctrlType) GetIrqover() RegisterGpio26ctrlFieldIrqoverEnumType {
	return RegisterGpio26ctrlFieldIrqoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio26ctrlFieldIrqoverMask) >> RegisterGpio26ctrlFieldIrqoverShift)
}

func (r *RegisterGpio26ctrlType) SetIrqover(value RegisterGpio26ctrlFieldIrqoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio26ctrlFieldIrqoverMask)|(uint32(value)<<RegisterGpio26ctrlFieldIrqoverShift))
}

// RegisterGpio27statusType GPIO status
type RegisterGpio27statusType uint32

func (r *RegisterGpio27statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio27statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio27statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio27statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio27statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio27statusFieldOutfromperiShift = 8
	RegisterGpio27statusFieldOutfromperiMask  = 0x100
)

// GetOutfromperi output signal from selected peripheral, before register override is applied
func (r *RegisterGpio27statusType) GetOutfromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio27statusFieldOutfromperiMask) != 0
}

const (
	RegisterGpio27statusFieldOuttopadShift = 9
	RegisterGpio27statusFieldOuttopadMask  = 0x200
)

// GetOuttopad output signal to pad after register override is applied
func (r *RegisterGpio27statusType) GetOuttopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio27statusFieldOuttopadMask) != 0
}

const (
	RegisterGpio27statusFieldOefromperiShift = 12
	RegisterGpio27statusFieldOefromperiMask  = 0x1000
)

// GetOefromperi output enable from selected peripheral, before register override is applied
func (r *RegisterGpio27statusType) GetOefromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio27statusFieldOefromperiMask) != 0
}

const (
	RegisterGpio27statusFieldOetopadShift = 13
	RegisterGpio27statusFieldOetopadMask  = 0x2000
)

// GetOetopad output enable to pad after register override is applied
func (r *RegisterGpio27statusType) GetOetopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio27statusFieldOetopadMask) != 0
}

const (
	RegisterGpio27statusFieldInfrompadShift = 17
	RegisterGpio27statusFieldInfrompadMask  = 0x20000
)

// GetInfrompad input signal from pad, before override is applied
func (r *RegisterGpio27statusType) GetInfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio27statusFieldInfrompadMask) != 0
}

const (
	RegisterGpio27statusFieldIntoperiShift = 19
	RegisterGpio27statusFieldIntoperiMask  = 0x80000
)

// GetIntoperi input signal to peripheral, after override is applied
func (r *RegisterGpio27statusType) GetIntoperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio27statusFieldIntoperiMask) != 0
}

const (
	RegisterGpio27statusFieldIrqfrompadShift = 24
	RegisterGpio27statusFieldIrqfrompadMask  = 0x1000000
)

// GetIrqfrompad interrupt from pad before override is applied
func (r *RegisterGpio27statusType) GetIrqfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio27statusFieldIrqfrompadMask) != 0
}

const (
	RegisterGpio27statusFieldIrqtoprocShift = 26
	RegisterGpio27statusFieldIrqtoprocMask  = 0x4000000
)

// GetIrqtoproc interrupt to processors, after override is applied
func (r *RegisterGpio27statusType) GetIrqtoproc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio27statusFieldIrqtoprocMask) != 0
}

// RegisterGpio27ctrlType GPIO control including function select and overrides.
type RegisterGpio27ctrlType uint32

func (r *RegisterGpio27ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio27ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio27ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio27ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio27ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpio27ctrlFieldFuncselEnumType uint8

const (
	RegisterGpio27ctrlFieldFuncselEnumSpi1_tx                    RegisterGpio27ctrlFieldFuncselEnumType = 0x1
	RegisterGpio27ctrlFieldFuncselEnumUart1_rts                  RegisterGpio27ctrlFieldFuncselEnumType = 0x2
	RegisterGpio27ctrlFieldFuncselEnumI2c1_scl                   RegisterGpio27ctrlFieldFuncselEnumType = 0x3
	RegisterGpio27ctrlFieldFuncselEnumPwm_b_5                    RegisterGpio27ctrlFieldFuncselEnumType = 0x4
	RegisterGpio27ctrlFieldFuncselEnumSio_27                     RegisterGpio27ctrlFieldFuncselEnumType = 0x5
	RegisterGpio27ctrlFieldFuncselEnumPio0_27                    RegisterGpio27ctrlFieldFuncselEnumType = 0x6
	RegisterGpio27ctrlFieldFuncselEnumPio1_27                    RegisterGpio27ctrlFieldFuncselEnumType = 0x7
	RegisterGpio27ctrlFieldFuncselEnumUsb_muxing_overcurr_detect RegisterGpio27ctrlFieldFuncselEnumType = 0x9
	RegisterGpio27ctrlFieldFuncselEnumNull                       RegisterGpio27ctrlFieldFuncselEnumType = 0x1f

	RegisterGpio27ctrlFieldFuncselShift = 0
	RegisterGpio27ctrlFieldFuncselMask  = 0x1f
)

// GetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio27ctrlType) GetFuncsel() RegisterGpio27ctrlFieldFuncselEnumType {
	return RegisterGpio27ctrlFieldFuncselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio27ctrlFieldFuncselMask) >> RegisterGpio27ctrlFieldFuncselShift)
}

// SetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio27ctrlType) SetFuncsel(value RegisterGpio27ctrlFieldFuncselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio27ctrlFieldFuncselMask)|(uint32(value)<<RegisterGpio27ctrlFieldFuncselShift))
}

type RegisterGpio27ctrlFieldOutoverEnumType uint8

const (
	// RegisterGpio27ctrlFieldOutoverEnumNormal drive output from peripheral signal selected by funcsel
	RegisterGpio27ctrlFieldOutoverEnumNormal RegisterGpio27ctrlFieldOutoverEnumType = 0x0

	// RegisterGpio27ctrlFieldOutoverEnumInvert drive output from inverse of peripheral signal selected by funcsel
	RegisterGpio27ctrlFieldOutoverEnumInvert RegisterGpio27ctrlFieldOutoverEnumType = 0x1

	// RegisterGpio27ctrlFieldOutoverEnumLow drive output low
	RegisterGpio27ctrlFieldOutoverEnumLow RegisterGpio27ctrlFieldOutoverEnumType = 0x2

	// RegisterGpio27ctrlFieldOutoverEnumHigh drive output high
	RegisterGpio27ctrlFieldOutoverEnumHigh RegisterGpio27ctrlFieldOutoverEnumType = 0x3

	RegisterGpio27ctrlFieldOutoverShift = 8
	RegisterGpio27ctrlFieldOutoverMask  = 0x300
)

func (r *RegisterGpio27ctrlType) GetOutover() RegisterGpio27ctrlFieldOutoverEnumType {
	return RegisterGpio27ctrlFieldOutoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio27ctrlFieldOutoverMask) >> RegisterGpio27ctrlFieldOutoverShift)
}

func (r *RegisterGpio27ctrlType) SetOutover(value RegisterGpio27ctrlFieldOutoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio27ctrlFieldOutoverMask)|(uint32(value)<<RegisterGpio27ctrlFieldOutoverShift))
}

type RegisterGpio27ctrlFieldOeoverEnumType uint8

const (
	// RegisterGpio27ctrlFieldOeoverEnumNormal drive output enable from peripheral signal selected by funcsel
	RegisterGpio27ctrlFieldOeoverEnumNormal RegisterGpio27ctrlFieldOeoverEnumType = 0x0

	// RegisterGpio27ctrlFieldOeoverEnumInvert drive output enable from inverse of peripheral signal selected by funcsel
	RegisterGpio27ctrlFieldOeoverEnumInvert RegisterGpio27ctrlFieldOeoverEnumType = 0x1

	// RegisterGpio27ctrlFieldOeoverEnumDisable disable output
	RegisterGpio27ctrlFieldOeoverEnumDisable RegisterGpio27ctrlFieldOeoverEnumType = 0x2

	// RegisterGpio27ctrlFieldOeoverEnumEnable enable output
	RegisterGpio27ctrlFieldOeoverEnumEnable RegisterGpio27ctrlFieldOeoverEnumType = 0x3

	RegisterGpio27ctrlFieldOeoverShift = 12
	RegisterGpio27ctrlFieldOeoverMask  = 0x3000
)

func (r *RegisterGpio27ctrlType) GetOeover() RegisterGpio27ctrlFieldOeoverEnumType {
	return RegisterGpio27ctrlFieldOeoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio27ctrlFieldOeoverMask) >> RegisterGpio27ctrlFieldOeoverShift)
}

func (r *RegisterGpio27ctrlType) SetOeover(value RegisterGpio27ctrlFieldOeoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio27ctrlFieldOeoverMask)|(uint32(value)<<RegisterGpio27ctrlFieldOeoverShift))
}

type RegisterGpio27ctrlFieldInoverEnumType uint8

const (
	// RegisterGpio27ctrlFieldInoverEnumNormal don't invert the peri input
	RegisterGpio27ctrlFieldInoverEnumNormal RegisterGpio27ctrlFieldInoverEnumType = 0x0

	// RegisterGpio27ctrlFieldInoverEnumInvert invert the peri input
	RegisterGpio27ctrlFieldInoverEnumInvert RegisterGpio27ctrlFieldInoverEnumType = 0x1

	// RegisterGpio27ctrlFieldInoverEnumLow drive peri input low
	RegisterGpio27ctrlFieldInoverEnumLow RegisterGpio27ctrlFieldInoverEnumType = 0x2

	// RegisterGpio27ctrlFieldInoverEnumHigh drive peri input high
	RegisterGpio27ctrlFieldInoverEnumHigh RegisterGpio27ctrlFieldInoverEnumType = 0x3

	RegisterGpio27ctrlFieldInoverShift = 16
	RegisterGpio27ctrlFieldInoverMask  = 0x30000
)

func (r *RegisterGpio27ctrlType) GetInover() RegisterGpio27ctrlFieldInoverEnumType {
	return RegisterGpio27ctrlFieldInoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio27ctrlFieldInoverMask) >> RegisterGpio27ctrlFieldInoverShift)
}

func (r *RegisterGpio27ctrlType) SetInover(value RegisterGpio27ctrlFieldInoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio27ctrlFieldInoverMask)|(uint32(value)<<RegisterGpio27ctrlFieldInoverShift))
}

type RegisterGpio27ctrlFieldIrqoverEnumType uint8

const (
	// RegisterGpio27ctrlFieldIrqoverEnumNormal don't invert the interrupt
	RegisterGpio27ctrlFieldIrqoverEnumNormal RegisterGpio27ctrlFieldIrqoverEnumType = 0x0

	// RegisterGpio27ctrlFieldIrqoverEnumInvert invert the interrupt
	RegisterGpio27ctrlFieldIrqoverEnumInvert RegisterGpio27ctrlFieldIrqoverEnumType = 0x1

	// RegisterGpio27ctrlFieldIrqoverEnumLow drive interrupt low
	RegisterGpio27ctrlFieldIrqoverEnumLow RegisterGpio27ctrlFieldIrqoverEnumType = 0x2

	// RegisterGpio27ctrlFieldIrqoverEnumHigh drive interrupt high
	RegisterGpio27ctrlFieldIrqoverEnumHigh RegisterGpio27ctrlFieldIrqoverEnumType = 0x3

	RegisterGpio27ctrlFieldIrqoverShift = 28
	RegisterGpio27ctrlFieldIrqoverMask  = 0x30000000
)

func (r *RegisterGpio27ctrlType) GetIrqover() RegisterGpio27ctrlFieldIrqoverEnumType {
	return RegisterGpio27ctrlFieldIrqoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio27ctrlFieldIrqoverMask) >> RegisterGpio27ctrlFieldIrqoverShift)
}

func (r *RegisterGpio27ctrlType) SetIrqover(value RegisterGpio27ctrlFieldIrqoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio27ctrlFieldIrqoverMask)|(uint32(value)<<RegisterGpio27ctrlFieldIrqoverShift))
}

// RegisterGpio28statusType GPIO status
type RegisterGpio28statusType uint32

func (r *RegisterGpio28statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio28statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio28statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio28statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio28statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio28statusFieldOutfromperiShift = 8
	RegisterGpio28statusFieldOutfromperiMask  = 0x100
)

// GetOutfromperi output signal from selected peripheral, before register override is applied
func (r *RegisterGpio28statusType) GetOutfromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio28statusFieldOutfromperiMask) != 0
}

const (
	RegisterGpio28statusFieldOuttopadShift = 9
	RegisterGpio28statusFieldOuttopadMask  = 0x200
)

// GetOuttopad output signal to pad after register override is applied
func (r *RegisterGpio28statusType) GetOuttopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio28statusFieldOuttopadMask) != 0
}

const (
	RegisterGpio28statusFieldOefromperiShift = 12
	RegisterGpio28statusFieldOefromperiMask  = 0x1000
)

// GetOefromperi output enable from selected peripheral, before register override is applied
func (r *RegisterGpio28statusType) GetOefromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio28statusFieldOefromperiMask) != 0
}

const (
	RegisterGpio28statusFieldOetopadShift = 13
	RegisterGpio28statusFieldOetopadMask  = 0x2000
)

// GetOetopad output enable to pad after register override is applied
func (r *RegisterGpio28statusType) GetOetopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio28statusFieldOetopadMask) != 0
}

const (
	RegisterGpio28statusFieldInfrompadShift = 17
	RegisterGpio28statusFieldInfrompadMask  = 0x20000
)

// GetInfrompad input signal from pad, before override is applied
func (r *RegisterGpio28statusType) GetInfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio28statusFieldInfrompadMask) != 0
}

const (
	RegisterGpio28statusFieldIntoperiShift = 19
	RegisterGpio28statusFieldIntoperiMask  = 0x80000
)

// GetIntoperi input signal to peripheral, after override is applied
func (r *RegisterGpio28statusType) GetIntoperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio28statusFieldIntoperiMask) != 0
}

const (
	RegisterGpio28statusFieldIrqfrompadShift = 24
	RegisterGpio28statusFieldIrqfrompadMask  = 0x1000000
)

// GetIrqfrompad interrupt from pad before override is applied
func (r *RegisterGpio28statusType) GetIrqfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio28statusFieldIrqfrompadMask) != 0
}

const (
	RegisterGpio28statusFieldIrqtoprocShift = 26
	RegisterGpio28statusFieldIrqtoprocMask  = 0x4000000
)

// GetIrqtoproc interrupt to processors, after override is applied
func (r *RegisterGpio28statusType) GetIrqtoproc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio28statusFieldIrqtoprocMask) != 0
}

// RegisterGpio28ctrlType GPIO control including function select and overrides.
type RegisterGpio28ctrlType uint32

func (r *RegisterGpio28ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio28ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio28ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio28ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio28ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpio28ctrlFieldFuncselEnumType uint8

const (
	RegisterGpio28ctrlFieldFuncselEnumSpi1_rx                RegisterGpio28ctrlFieldFuncselEnumType = 0x1
	RegisterGpio28ctrlFieldFuncselEnumUart0_tx               RegisterGpio28ctrlFieldFuncselEnumType = 0x2
	RegisterGpio28ctrlFieldFuncselEnumI2c0_sda               RegisterGpio28ctrlFieldFuncselEnumType = 0x3
	RegisterGpio28ctrlFieldFuncselEnumPwm_a_6                RegisterGpio28ctrlFieldFuncselEnumType = 0x4
	RegisterGpio28ctrlFieldFuncselEnumSio_28                 RegisterGpio28ctrlFieldFuncselEnumType = 0x5
	RegisterGpio28ctrlFieldFuncselEnumPio0_28                RegisterGpio28ctrlFieldFuncselEnumType = 0x6
	RegisterGpio28ctrlFieldFuncselEnumPio1_28                RegisterGpio28ctrlFieldFuncselEnumType = 0x7
	RegisterGpio28ctrlFieldFuncselEnumUsb_muxing_vbus_detect RegisterGpio28ctrlFieldFuncselEnumType = 0x9
	RegisterGpio28ctrlFieldFuncselEnumNull                   RegisterGpio28ctrlFieldFuncselEnumType = 0x1f

	RegisterGpio28ctrlFieldFuncselShift = 0
	RegisterGpio28ctrlFieldFuncselMask  = 0x1f
)

// GetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio28ctrlType) GetFuncsel() RegisterGpio28ctrlFieldFuncselEnumType {
	return RegisterGpio28ctrlFieldFuncselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio28ctrlFieldFuncselMask) >> RegisterGpio28ctrlFieldFuncselShift)
}

// SetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio28ctrlType) SetFuncsel(value RegisterGpio28ctrlFieldFuncselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio28ctrlFieldFuncselMask)|(uint32(value)<<RegisterGpio28ctrlFieldFuncselShift))
}

type RegisterGpio28ctrlFieldOutoverEnumType uint8

const (
	// RegisterGpio28ctrlFieldOutoverEnumNormal drive output from peripheral signal selected by funcsel
	RegisterGpio28ctrlFieldOutoverEnumNormal RegisterGpio28ctrlFieldOutoverEnumType = 0x0

	// RegisterGpio28ctrlFieldOutoverEnumInvert drive output from inverse of peripheral signal selected by funcsel
	RegisterGpio28ctrlFieldOutoverEnumInvert RegisterGpio28ctrlFieldOutoverEnumType = 0x1

	// RegisterGpio28ctrlFieldOutoverEnumLow drive output low
	RegisterGpio28ctrlFieldOutoverEnumLow RegisterGpio28ctrlFieldOutoverEnumType = 0x2

	// RegisterGpio28ctrlFieldOutoverEnumHigh drive output high
	RegisterGpio28ctrlFieldOutoverEnumHigh RegisterGpio28ctrlFieldOutoverEnumType = 0x3

	RegisterGpio28ctrlFieldOutoverShift = 8
	RegisterGpio28ctrlFieldOutoverMask  = 0x300
)

func (r *RegisterGpio28ctrlType) GetOutover() RegisterGpio28ctrlFieldOutoverEnumType {
	return RegisterGpio28ctrlFieldOutoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio28ctrlFieldOutoverMask) >> RegisterGpio28ctrlFieldOutoverShift)
}

func (r *RegisterGpio28ctrlType) SetOutover(value RegisterGpio28ctrlFieldOutoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio28ctrlFieldOutoverMask)|(uint32(value)<<RegisterGpio28ctrlFieldOutoverShift))
}

type RegisterGpio28ctrlFieldOeoverEnumType uint8

const (
	// RegisterGpio28ctrlFieldOeoverEnumNormal drive output enable from peripheral signal selected by funcsel
	RegisterGpio28ctrlFieldOeoverEnumNormal RegisterGpio28ctrlFieldOeoverEnumType = 0x0

	// RegisterGpio28ctrlFieldOeoverEnumInvert drive output enable from inverse of peripheral signal selected by funcsel
	RegisterGpio28ctrlFieldOeoverEnumInvert RegisterGpio28ctrlFieldOeoverEnumType = 0x1

	// RegisterGpio28ctrlFieldOeoverEnumDisable disable output
	RegisterGpio28ctrlFieldOeoverEnumDisable RegisterGpio28ctrlFieldOeoverEnumType = 0x2

	// RegisterGpio28ctrlFieldOeoverEnumEnable enable output
	RegisterGpio28ctrlFieldOeoverEnumEnable RegisterGpio28ctrlFieldOeoverEnumType = 0x3

	RegisterGpio28ctrlFieldOeoverShift = 12
	RegisterGpio28ctrlFieldOeoverMask  = 0x3000
)

func (r *RegisterGpio28ctrlType) GetOeover() RegisterGpio28ctrlFieldOeoverEnumType {
	return RegisterGpio28ctrlFieldOeoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio28ctrlFieldOeoverMask) >> RegisterGpio28ctrlFieldOeoverShift)
}

func (r *RegisterGpio28ctrlType) SetOeover(value RegisterGpio28ctrlFieldOeoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio28ctrlFieldOeoverMask)|(uint32(value)<<RegisterGpio28ctrlFieldOeoverShift))
}

type RegisterGpio28ctrlFieldInoverEnumType uint8

const (
	// RegisterGpio28ctrlFieldInoverEnumNormal don't invert the peri input
	RegisterGpio28ctrlFieldInoverEnumNormal RegisterGpio28ctrlFieldInoverEnumType = 0x0

	// RegisterGpio28ctrlFieldInoverEnumInvert invert the peri input
	RegisterGpio28ctrlFieldInoverEnumInvert RegisterGpio28ctrlFieldInoverEnumType = 0x1

	// RegisterGpio28ctrlFieldInoverEnumLow drive peri input low
	RegisterGpio28ctrlFieldInoverEnumLow RegisterGpio28ctrlFieldInoverEnumType = 0x2

	// RegisterGpio28ctrlFieldInoverEnumHigh drive peri input high
	RegisterGpio28ctrlFieldInoverEnumHigh RegisterGpio28ctrlFieldInoverEnumType = 0x3

	RegisterGpio28ctrlFieldInoverShift = 16
	RegisterGpio28ctrlFieldInoverMask  = 0x30000
)

func (r *RegisterGpio28ctrlType) GetInover() RegisterGpio28ctrlFieldInoverEnumType {
	return RegisterGpio28ctrlFieldInoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio28ctrlFieldInoverMask) >> RegisterGpio28ctrlFieldInoverShift)
}

func (r *RegisterGpio28ctrlType) SetInover(value RegisterGpio28ctrlFieldInoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio28ctrlFieldInoverMask)|(uint32(value)<<RegisterGpio28ctrlFieldInoverShift))
}

type RegisterGpio28ctrlFieldIrqoverEnumType uint8

const (
	// RegisterGpio28ctrlFieldIrqoverEnumNormal don't invert the interrupt
	RegisterGpio28ctrlFieldIrqoverEnumNormal RegisterGpio28ctrlFieldIrqoverEnumType = 0x0

	// RegisterGpio28ctrlFieldIrqoverEnumInvert invert the interrupt
	RegisterGpio28ctrlFieldIrqoverEnumInvert RegisterGpio28ctrlFieldIrqoverEnumType = 0x1

	// RegisterGpio28ctrlFieldIrqoverEnumLow drive interrupt low
	RegisterGpio28ctrlFieldIrqoverEnumLow RegisterGpio28ctrlFieldIrqoverEnumType = 0x2

	// RegisterGpio28ctrlFieldIrqoverEnumHigh drive interrupt high
	RegisterGpio28ctrlFieldIrqoverEnumHigh RegisterGpio28ctrlFieldIrqoverEnumType = 0x3

	RegisterGpio28ctrlFieldIrqoverShift = 28
	RegisterGpio28ctrlFieldIrqoverMask  = 0x30000000
)

func (r *RegisterGpio28ctrlType) GetIrqover() RegisterGpio28ctrlFieldIrqoverEnumType {
	return RegisterGpio28ctrlFieldIrqoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio28ctrlFieldIrqoverMask) >> RegisterGpio28ctrlFieldIrqoverShift)
}

func (r *RegisterGpio28ctrlType) SetIrqover(value RegisterGpio28ctrlFieldIrqoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio28ctrlFieldIrqoverMask)|(uint32(value)<<RegisterGpio28ctrlFieldIrqoverShift))
}

// RegisterGpio29statusType GPIO status
type RegisterGpio29statusType uint32

func (r *RegisterGpio29statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio29statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio29statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio29statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio29statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio29statusFieldOutfromperiShift = 8
	RegisterGpio29statusFieldOutfromperiMask  = 0x100
)

// GetOutfromperi output signal from selected peripheral, before register override is applied
func (r *RegisterGpio29statusType) GetOutfromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio29statusFieldOutfromperiMask) != 0
}

const (
	RegisterGpio29statusFieldOuttopadShift = 9
	RegisterGpio29statusFieldOuttopadMask  = 0x200
)

// GetOuttopad output signal to pad after register override is applied
func (r *RegisterGpio29statusType) GetOuttopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio29statusFieldOuttopadMask) != 0
}

const (
	RegisterGpio29statusFieldOefromperiShift = 12
	RegisterGpio29statusFieldOefromperiMask  = 0x1000
)

// GetOefromperi output enable from selected peripheral, before register override is applied
func (r *RegisterGpio29statusType) GetOefromperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio29statusFieldOefromperiMask) != 0
}

const (
	RegisterGpio29statusFieldOetopadShift = 13
	RegisterGpio29statusFieldOetopadMask  = 0x2000
)

// GetOetopad output enable to pad after register override is applied
func (r *RegisterGpio29statusType) GetOetopad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio29statusFieldOetopadMask) != 0
}

const (
	RegisterGpio29statusFieldInfrompadShift = 17
	RegisterGpio29statusFieldInfrompadMask  = 0x20000
)

// GetInfrompad input signal from pad, before override is applied
func (r *RegisterGpio29statusType) GetInfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio29statusFieldInfrompadMask) != 0
}

const (
	RegisterGpio29statusFieldIntoperiShift = 19
	RegisterGpio29statusFieldIntoperiMask  = 0x80000
)

// GetIntoperi input signal to peripheral, after override is applied
func (r *RegisterGpio29statusType) GetIntoperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio29statusFieldIntoperiMask) != 0
}

const (
	RegisterGpio29statusFieldIrqfrompadShift = 24
	RegisterGpio29statusFieldIrqfrompadMask  = 0x1000000
)

// GetIrqfrompad interrupt from pad before override is applied
func (r *RegisterGpio29statusType) GetIrqfrompad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio29statusFieldIrqfrompadMask) != 0
}

const (
	RegisterGpio29statusFieldIrqtoprocShift = 26
	RegisterGpio29statusFieldIrqtoprocMask  = 0x4000000
)

// GetIrqtoproc interrupt to processors, after override is applied
func (r *RegisterGpio29statusType) GetIrqtoproc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio29statusFieldIrqtoprocMask) != 0
}

// RegisterGpio29ctrlType GPIO control including function select and overrides.
type RegisterGpio29ctrlType uint32

func (r *RegisterGpio29ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio29ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio29ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio29ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio29ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpio29ctrlFieldFuncselEnumType uint8

const (
	RegisterGpio29ctrlFieldFuncselEnumSpi1_ss_n          RegisterGpio29ctrlFieldFuncselEnumType = 0x1
	RegisterGpio29ctrlFieldFuncselEnumUart0_rx           RegisterGpio29ctrlFieldFuncselEnumType = 0x2
	RegisterGpio29ctrlFieldFuncselEnumI2c0_scl           RegisterGpio29ctrlFieldFuncselEnumType = 0x3
	RegisterGpio29ctrlFieldFuncselEnumPwm_b_6            RegisterGpio29ctrlFieldFuncselEnumType = 0x4
	RegisterGpio29ctrlFieldFuncselEnumSio_29             RegisterGpio29ctrlFieldFuncselEnumType = 0x5
	RegisterGpio29ctrlFieldFuncselEnumPio0_29            RegisterGpio29ctrlFieldFuncselEnumType = 0x6
	RegisterGpio29ctrlFieldFuncselEnumPio1_29            RegisterGpio29ctrlFieldFuncselEnumType = 0x7
	RegisterGpio29ctrlFieldFuncselEnumUsb_muxing_vbus_en RegisterGpio29ctrlFieldFuncselEnumType = 0x9
	RegisterGpio29ctrlFieldFuncselEnumNull               RegisterGpio29ctrlFieldFuncselEnumType = 0x1f

	RegisterGpio29ctrlFieldFuncselShift = 0
	RegisterGpio29ctrlFieldFuncselMask  = 0x1f
)

// GetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio29ctrlType) GetFuncsel() RegisterGpio29ctrlFieldFuncselEnumType {
	return RegisterGpio29ctrlFieldFuncselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio29ctrlFieldFuncselMask) >> RegisterGpio29ctrlFieldFuncselShift)
}

// SetFuncsel 0-31 -> selects pin function according to the gpio table 31 == NULL
func (r *RegisterGpio29ctrlType) SetFuncsel(value RegisterGpio29ctrlFieldFuncselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio29ctrlFieldFuncselMask)|(uint32(value)<<RegisterGpio29ctrlFieldFuncselShift))
}

type RegisterGpio29ctrlFieldOutoverEnumType uint8

const (
	// RegisterGpio29ctrlFieldOutoverEnumNormal drive output from peripheral signal selected by funcsel
	RegisterGpio29ctrlFieldOutoverEnumNormal RegisterGpio29ctrlFieldOutoverEnumType = 0x0

	// RegisterGpio29ctrlFieldOutoverEnumInvert drive output from inverse of peripheral signal selected by funcsel
	RegisterGpio29ctrlFieldOutoverEnumInvert RegisterGpio29ctrlFieldOutoverEnumType = 0x1

	// RegisterGpio29ctrlFieldOutoverEnumLow drive output low
	RegisterGpio29ctrlFieldOutoverEnumLow RegisterGpio29ctrlFieldOutoverEnumType = 0x2

	// RegisterGpio29ctrlFieldOutoverEnumHigh drive output high
	RegisterGpio29ctrlFieldOutoverEnumHigh RegisterGpio29ctrlFieldOutoverEnumType = 0x3

	RegisterGpio29ctrlFieldOutoverShift = 8
	RegisterGpio29ctrlFieldOutoverMask  = 0x300
)

func (r *RegisterGpio29ctrlType) GetOutover() RegisterGpio29ctrlFieldOutoverEnumType {
	return RegisterGpio29ctrlFieldOutoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio29ctrlFieldOutoverMask) >> RegisterGpio29ctrlFieldOutoverShift)
}

func (r *RegisterGpio29ctrlType) SetOutover(value RegisterGpio29ctrlFieldOutoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio29ctrlFieldOutoverMask)|(uint32(value)<<RegisterGpio29ctrlFieldOutoverShift))
}

type RegisterGpio29ctrlFieldOeoverEnumType uint8

const (
	// RegisterGpio29ctrlFieldOeoverEnumNormal drive output enable from peripheral signal selected by funcsel
	RegisterGpio29ctrlFieldOeoverEnumNormal RegisterGpio29ctrlFieldOeoverEnumType = 0x0

	// RegisterGpio29ctrlFieldOeoverEnumInvert drive output enable from inverse of peripheral signal selected by funcsel
	RegisterGpio29ctrlFieldOeoverEnumInvert RegisterGpio29ctrlFieldOeoverEnumType = 0x1

	// RegisterGpio29ctrlFieldOeoverEnumDisable disable output
	RegisterGpio29ctrlFieldOeoverEnumDisable RegisterGpio29ctrlFieldOeoverEnumType = 0x2

	// RegisterGpio29ctrlFieldOeoverEnumEnable enable output
	RegisterGpio29ctrlFieldOeoverEnumEnable RegisterGpio29ctrlFieldOeoverEnumType = 0x3

	RegisterGpio29ctrlFieldOeoverShift = 12
	RegisterGpio29ctrlFieldOeoverMask  = 0x3000
)

func (r *RegisterGpio29ctrlType) GetOeover() RegisterGpio29ctrlFieldOeoverEnumType {
	return RegisterGpio29ctrlFieldOeoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio29ctrlFieldOeoverMask) >> RegisterGpio29ctrlFieldOeoverShift)
}

func (r *RegisterGpio29ctrlType) SetOeover(value RegisterGpio29ctrlFieldOeoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio29ctrlFieldOeoverMask)|(uint32(value)<<RegisterGpio29ctrlFieldOeoverShift))
}

type RegisterGpio29ctrlFieldInoverEnumType uint8

const (
	// RegisterGpio29ctrlFieldInoverEnumNormal don't invert the peri input
	RegisterGpio29ctrlFieldInoverEnumNormal RegisterGpio29ctrlFieldInoverEnumType = 0x0

	// RegisterGpio29ctrlFieldInoverEnumInvert invert the peri input
	RegisterGpio29ctrlFieldInoverEnumInvert RegisterGpio29ctrlFieldInoverEnumType = 0x1

	// RegisterGpio29ctrlFieldInoverEnumLow drive peri input low
	RegisterGpio29ctrlFieldInoverEnumLow RegisterGpio29ctrlFieldInoverEnumType = 0x2

	// RegisterGpio29ctrlFieldInoverEnumHigh drive peri input high
	RegisterGpio29ctrlFieldInoverEnumHigh RegisterGpio29ctrlFieldInoverEnumType = 0x3

	RegisterGpio29ctrlFieldInoverShift = 16
	RegisterGpio29ctrlFieldInoverMask  = 0x30000
)

func (r *RegisterGpio29ctrlType) GetInover() RegisterGpio29ctrlFieldInoverEnumType {
	return RegisterGpio29ctrlFieldInoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio29ctrlFieldInoverMask) >> RegisterGpio29ctrlFieldInoverShift)
}

func (r *RegisterGpio29ctrlType) SetInover(value RegisterGpio29ctrlFieldInoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio29ctrlFieldInoverMask)|(uint32(value)<<RegisterGpio29ctrlFieldInoverShift))
}

type RegisterGpio29ctrlFieldIrqoverEnumType uint8

const (
	// RegisterGpio29ctrlFieldIrqoverEnumNormal don't invert the interrupt
	RegisterGpio29ctrlFieldIrqoverEnumNormal RegisterGpio29ctrlFieldIrqoverEnumType = 0x0

	// RegisterGpio29ctrlFieldIrqoverEnumInvert invert the interrupt
	RegisterGpio29ctrlFieldIrqoverEnumInvert RegisterGpio29ctrlFieldIrqoverEnumType = 0x1

	// RegisterGpio29ctrlFieldIrqoverEnumLow drive interrupt low
	RegisterGpio29ctrlFieldIrqoverEnumLow RegisterGpio29ctrlFieldIrqoverEnumType = 0x2

	// RegisterGpio29ctrlFieldIrqoverEnumHigh drive interrupt high
	RegisterGpio29ctrlFieldIrqoverEnumHigh RegisterGpio29ctrlFieldIrqoverEnumType = 0x3

	RegisterGpio29ctrlFieldIrqoverShift = 28
	RegisterGpio29ctrlFieldIrqoverMask  = 0x30000000
)

func (r *RegisterGpio29ctrlType) GetIrqover() RegisterGpio29ctrlFieldIrqoverEnumType {
	return RegisterGpio29ctrlFieldIrqoverEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio29ctrlFieldIrqoverMask) >> RegisterGpio29ctrlFieldIrqoverShift)
}

func (r *RegisterGpio29ctrlType) SetIrqover(value RegisterGpio29ctrlFieldIrqoverEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio29ctrlFieldIrqoverMask)|(uint32(value)<<RegisterGpio29ctrlFieldIrqoverShift))
}

// RegisterIntr0Type Raw Interrupts
type RegisterIntr0Type uint32

func (r *RegisterIntr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntr0FieldGpio0levellowShift = 0
	RegisterIntr0FieldGpio0levellowMask  = 0x1
)

func (r *RegisterIntr0Type) GetGpio0levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr0FieldGpio0levellowMask) != 0
}

const (
	RegisterIntr0FieldGpio0levelhighShift = 1
	RegisterIntr0FieldGpio0levelhighMask  = 0x2
)

func (r *RegisterIntr0Type) GetGpio0levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr0FieldGpio0levelhighMask) != 0
}

const (
	RegisterIntr0FieldGpio0edgelowShift = 2
	RegisterIntr0FieldGpio0edgelowMask  = 0x4
)

func (r *RegisterIntr0Type) GetGpio0edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr0FieldGpio0edgelowMask) != 0
}

func (r *RegisterIntr0Type) SetGpio0edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr0FieldGpio0edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr0FieldGpio0edgelowMask)
	}
}

const (
	RegisterIntr0FieldGpio0edgehighShift = 3
	RegisterIntr0FieldGpio0edgehighMask  = 0x8
)

func (r *RegisterIntr0Type) GetGpio0edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr0FieldGpio0edgehighMask) != 0
}

func (r *RegisterIntr0Type) SetGpio0edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr0FieldGpio0edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr0FieldGpio0edgehighMask)
	}
}

const (
	RegisterIntr0FieldGpio1levellowShift = 4
	RegisterIntr0FieldGpio1levellowMask  = 0x10
)

func (r *RegisterIntr0Type) GetGpio1levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr0FieldGpio1levellowMask) != 0
}

const (
	RegisterIntr0FieldGpio1levelhighShift = 5
	RegisterIntr0FieldGpio1levelhighMask  = 0x20
)

func (r *RegisterIntr0Type) GetGpio1levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr0FieldGpio1levelhighMask) != 0
}

const (
	RegisterIntr0FieldGpio1edgelowShift = 6
	RegisterIntr0FieldGpio1edgelowMask  = 0x40
)

func (r *RegisterIntr0Type) GetGpio1edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr0FieldGpio1edgelowMask) != 0
}

func (r *RegisterIntr0Type) SetGpio1edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr0FieldGpio1edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr0FieldGpio1edgelowMask)
	}
}

const (
	RegisterIntr0FieldGpio1edgehighShift = 7
	RegisterIntr0FieldGpio1edgehighMask  = 0x80
)

func (r *RegisterIntr0Type) GetGpio1edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr0FieldGpio1edgehighMask) != 0
}

func (r *RegisterIntr0Type) SetGpio1edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr0FieldGpio1edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr0FieldGpio1edgehighMask)
	}
}

const (
	RegisterIntr0FieldGpio2levellowShift = 8
	RegisterIntr0FieldGpio2levellowMask  = 0x100
)

func (r *RegisterIntr0Type) GetGpio2levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr0FieldGpio2levellowMask) != 0
}

const (
	RegisterIntr0FieldGpio2levelhighShift = 9
	RegisterIntr0FieldGpio2levelhighMask  = 0x200
)

func (r *RegisterIntr0Type) GetGpio2levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr0FieldGpio2levelhighMask) != 0
}

const (
	RegisterIntr0FieldGpio2edgelowShift = 10
	RegisterIntr0FieldGpio2edgelowMask  = 0x400
)

func (r *RegisterIntr0Type) GetGpio2edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr0FieldGpio2edgelowMask) != 0
}

func (r *RegisterIntr0Type) SetGpio2edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr0FieldGpio2edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr0FieldGpio2edgelowMask)
	}
}

const (
	RegisterIntr0FieldGpio2edgehighShift = 11
	RegisterIntr0FieldGpio2edgehighMask  = 0x800
)

func (r *RegisterIntr0Type) GetGpio2edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr0FieldGpio2edgehighMask) != 0
}

func (r *RegisterIntr0Type) SetGpio2edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr0FieldGpio2edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr0FieldGpio2edgehighMask)
	}
}

const (
	RegisterIntr0FieldGpio3levellowShift = 12
	RegisterIntr0FieldGpio3levellowMask  = 0x1000
)

func (r *RegisterIntr0Type) GetGpio3levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr0FieldGpio3levellowMask) != 0
}

const (
	RegisterIntr0FieldGpio3levelhighShift = 13
	RegisterIntr0FieldGpio3levelhighMask  = 0x2000
)

func (r *RegisterIntr0Type) GetGpio3levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr0FieldGpio3levelhighMask) != 0
}

const (
	RegisterIntr0FieldGpio3edgelowShift = 14
	RegisterIntr0FieldGpio3edgelowMask  = 0x4000
)

func (r *RegisterIntr0Type) GetGpio3edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr0FieldGpio3edgelowMask) != 0
}

func (r *RegisterIntr0Type) SetGpio3edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr0FieldGpio3edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr0FieldGpio3edgelowMask)
	}
}

const (
	RegisterIntr0FieldGpio3edgehighShift = 15
	RegisterIntr0FieldGpio3edgehighMask  = 0x8000
)

func (r *RegisterIntr0Type) GetGpio3edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr0FieldGpio3edgehighMask) != 0
}

func (r *RegisterIntr0Type) SetGpio3edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr0FieldGpio3edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr0FieldGpio3edgehighMask)
	}
}

const (
	RegisterIntr0FieldGpio4levellowShift = 16
	RegisterIntr0FieldGpio4levellowMask  = 0x10000
)

func (r *RegisterIntr0Type) GetGpio4levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr0FieldGpio4levellowMask) != 0
}

const (
	RegisterIntr0FieldGpio4levelhighShift = 17
	RegisterIntr0FieldGpio4levelhighMask  = 0x20000
)

func (r *RegisterIntr0Type) GetGpio4levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr0FieldGpio4levelhighMask) != 0
}

const (
	RegisterIntr0FieldGpio4edgelowShift = 18
	RegisterIntr0FieldGpio4edgelowMask  = 0x40000
)

func (r *RegisterIntr0Type) GetGpio4edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr0FieldGpio4edgelowMask) != 0
}

func (r *RegisterIntr0Type) SetGpio4edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr0FieldGpio4edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr0FieldGpio4edgelowMask)
	}
}

const (
	RegisterIntr0FieldGpio4edgehighShift = 19
	RegisterIntr0FieldGpio4edgehighMask  = 0x80000
)

func (r *RegisterIntr0Type) GetGpio4edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr0FieldGpio4edgehighMask) != 0
}

func (r *RegisterIntr0Type) SetGpio4edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr0FieldGpio4edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr0FieldGpio4edgehighMask)
	}
}

const (
	RegisterIntr0FieldGpio5levellowShift = 20
	RegisterIntr0FieldGpio5levellowMask  = 0x100000
)

func (r *RegisterIntr0Type) GetGpio5levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr0FieldGpio5levellowMask) != 0
}

const (
	RegisterIntr0FieldGpio5levelhighShift = 21
	RegisterIntr0FieldGpio5levelhighMask  = 0x200000
)

func (r *RegisterIntr0Type) GetGpio5levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr0FieldGpio5levelhighMask) != 0
}

const (
	RegisterIntr0FieldGpio5edgelowShift = 22
	RegisterIntr0FieldGpio5edgelowMask  = 0x400000
)

func (r *RegisterIntr0Type) GetGpio5edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr0FieldGpio5edgelowMask) != 0
}

func (r *RegisterIntr0Type) SetGpio5edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr0FieldGpio5edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr0FieldGpio5edgelowMask)
	}
}

const (
	RegisterIntr0FieldGpio5edgehighShift = 23
	RegisterIntr0FieldGpio5edgehighMask  = 0x800000
)

func (r *RegisterIntr0Type) GetGpio5edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr0FieldGpio5edgehighMask) != 0
}

func (r *RegisterIntr0Type) SetGpio5edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr0FieldGpio5edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr0FieldGpio5edgehighMask)
	}
}

const (
	RegisterIntr0FieldGpio6levellowShift = 24
	RegisterIntr0FieldGpio6levellowMask  = 0x1000000
)

func (r *RegisterIntr0Type) GetGpio6levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr0FieldGpio6levellowMask) != 0
}

const (
	RegisterIntr0FieldGpio6levelhighShift = 25
	RegisterIntr0FieldGpio6levelhighMask  = 0x2000000
)

func (r *RegisterIntr0Type) GetGpio6levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr0FieldGpio6levelhighMask) != 0
}

const (
	RegisterIntr0FieldGpio6edgelowShift = 26
	RegisterIntr0FieldGpio6edgelowMask  = 0x4000000
)

func (r *RegisterIntr0Type) GetGpio6edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr0FieldGpio6edgelowMask) != 0
}

func (r *RegisterIntr0Type) SetGpio6edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr0FieldGpio6edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr0FieldGpio6edgelowMask)
	}
}

const (
	RegisterIntr0FieldGpio6edgehighShift = 27
	RegisterIntr0FieldGpio6edgehighMask  = 0x8000000
)

func (r *RegisterIntr0Type) GetGpio6edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr0FieldGpio6edgehighMask) != 0
}

func (r *RegisterIntr0Type) SetGpio6edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr0FieldGpio6edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr0FieldGpio6edgehighMask)
	}
}

const (
	RegisterIntr0FieldGpio7levellowShift = 28
	RegisterIntr0FieldGpio7levellowMask  = 0x10000000
)

func (r *RegisterIntr0Type) GetGpio7levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr0FieldGpio7levellowMask) != 0
}

const (
	RegisterIntr0FieldGpio7levelhighShift = 29
	RegisterIntr0FieldGpio7levelhighMask  = 0x20000000
)

func (r *RegisterIntr0Type) GetGpio7levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr0FieldGpio7levelhighMask) != 0
}

const (
	RegisterIntr0FieldGpio7edgelowShift = 30
	RegisterIntr0FieldGpio7edgelowMask  = 0x40000000
)

func (r *RegisterIntr0Type) GetGpio7edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr0FieldGpio7edgelowMask) != 0
}

func (r *RegisterIntr0Type) SetGpio7edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr0FieldGpio7edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr0FieldGpio7edgelowMask)
	}
}

const (
	RegisterIntr0FieldGpio7edgehighShift = 31
	RegisterIntr0FieldGpio7edgehighMask  = 0x80000000
)

func (r *RegisterIntr0Type) GetGpio7edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr0FieldGpio7edgehighMask) != 0
}

func (r *RegisterIntr0Type) SetGpio7edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr0FieldGpio7edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr0FieldGpio7edgehighMask)
	}
}

// RegisterIntr1Type Raw Interrupts
type RegisterIntr1Type uint32

func (r *RegisterIntr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntr1FieldGpio8levellowShift = 0
	RegisterIntr1FieldGpio8levellowMask  = 0x1
)

func (r *RegisterIntr1Type) GetGpio8levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr1FieldGpio8levellowMask) != 0
}

const (
	RegisterIntr1FieldGpio8levelhighShift = 1
	RegisterIntr1FieldGpio8levelhighMask  = 0x2
)

func (r *RegisterIntr1Type) GetGpio8levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr1FieldGpio8levelhighMask) != 0
}

const (
	RegisterIntr1FieldGpio8edgelowShift = 2
	RegisterIntr1FieldGpio8edgelowMask  = 0x4
)

func (r *RegisterIntr1Type) GetGpio8edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr1FieldGpio8edgelowMask) != 0
}

func (r *RegisterIntr1Type) SetGpio8edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr1FieldGpio8edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr1FieldGpio8edgelowMask)
	}
}

const (
	RegisterIntr1FieldGpio8edgehighShift = 3
	RegisterIntr1FieldGpio8edgehighMask  = 0x8
)

func (r *RegisterIntr1Type) GetGpio8edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr1FieldGpio8edgehighMask) != 0
}

func (r *RegisterIntr1Type) SetGpio8edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr1FieldGpio8edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr1FieldGpio8edgehighMask)
	}
}

const (
	RegisterIntr1FieldGpio9levellowShift = 4
	RegisterIntr1FieldGpio9levellowMask  = 0x10
)

func (r *RegisterIntr1Type) GetGpio9levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr1FieldGpio9levellowMask) != 0
}

const (
	RegisterIntr1FieldGpio9levelhighShift = 5
	RegisterIntr1FieldGpio9levelhighMask  = 0x20
)

func (r *RegisterIntr1Type) GetGpio9levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr1FieldGpio9levelhighMask) != 0
}

const (
	RegisterIntr1FieldGpio9edgelowShift = 6
	RegisterIntr1FieldGpio9edgelowMask  = 0x40
)

func (r *RegisterIntr1Type) GetGpio9edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr1FieldGpio9edgelowMask) != 0
}

func (r *RegisterIntr1Type) SetGpio9edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr1FieldGpio9edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr1FieldGpio9edgelowMask)
	}
}

const (
	RegisterIntr1FieldGpio9edgehighShift = 7
	RegisterIntr1FieldGpio9edgehighMask  = 0x80
)

func (r *RegisterIntr1Type) GetGpio9edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr1FieldGpio9edgehighMask) != 0
}

func (r *RegisterIntr1Type) SetGpio9edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr1FieldGpio9edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr1FieldGpio9edgehighMask)
	}
}

const (
	RegisterIntr1FieldGpio10levellowShift = 8
	RegisterIntr1FieldGpio10levellowMask  = 0x100
)

func (r *RegisterIntr1Type) GetGpio10levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr1FieldGpio10levellowMask) != 0
}

const (
	RegisterIntr1FieldGpio10levelhighShift = 9
	RegisterIntr1FieldGpio10levelhighMask  = 0x200
)

func (r *RegisterIntr1Type) GetGpio10levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr1FieldGpio10levelhighMask) != 0
}

const (
	RegisterIntr1FieldGpio10edgelowShift = 10
	RegisterIntr1FieldGpio10edgelowMask  = 0x400
)

func (r *RegisterIntr1Type) GetGpio10edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr1FieldGpio10edgelowMask) != 0
}

func (r *RegisterIntr1Type) SetGpio10edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr1FieldGpio10edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr1FieldGpio10edgelowMask)
	}
}

const (
	RegisterIntr1FieldGpio10edgehighShift = 11
	RegisterIntr1FieldGpio10edgehighMask  = 0x800
)

func (r *RegisterIntr1Type) GetGpio10edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr1FieldGpio10edgehighMask) != 0
}

func (r *RegisterIntr1Type) SetGpio10edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr1FieldGpio10edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr1FieldGpio10edgehighMask)
	}
}

const (
	RegisterIntr1FieldGpio11levellowShift = 12
	RegisterIntr1FieldGpio11levellowMask  = 0x1000
)

func (r *RegisterIntr1Type) GetGpio11levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr1FieldGpio11levellowMask) != 0
}

const (
	RegisterIntr1FieldGpio11levelhighShift = 13
	RegisterIntr1FieldGpio11levelhighMask  = 0x2000
)

func (r *RegisterIntr1Type) GetGpio11levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr1FieldGpio11levelhighMask) != 0
}

const (
	RegisterIntr1FieldGpio11edgelowShift = 14
	RegisterIntr1FieldGpio11edgelowMask  = 0x4000
)

func (r *RegisterIntr1Type) GetGpio11edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr1FieldGpio11edgelowMask) != 0
}

func (r *RegisterIntr1Type) SetGpio11edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr1FieldGpio11edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr1FieldGpio11edgelowMask)
	}
}

const (
	RegisterIntr1FieldGpio11edgehighShift = 15
	RegisterIntr1FieldGpio11edgehighMask  = 0x8000
)

func (r *RegisterIntr1Type) GetGpio11edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr1FieldGpio11edgehighMask) != 0
}

func (r *RegisterIntr1Type) SetGpio11edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr1FieldGpio11edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr1FieldGpio11edgehighMask)
	}
}

const (
	RegisterIntr1FieldGpio12levellowShift = 16
	RegisterIntr1FieldGpio12levellowMask  = 0x10000
)

func (r *RegisterIntr1Type) GetGpio12levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr1FieldGpio12levellowMask) != 0
}

const (
	RegisterIntr1FieldGpio12levelhighShift = 17
	RegisterIntr1FieldGpio12levelhighMask  = 0x20000
)

func (r *RegisterIntr1Type) GetGpio12levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr1FieldGpio12levelhighMask) != 0
}

const (
	RegisterIntr1FieldGpio12edgelowShift = 18
	RegisterIntr1FieldGpio12edgelowMask  = 0x40000
)

func (r *RegisterIntr1Type) GetGpio12edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr1FieldGpio12edgelowMask) != 0
}

func (r *RegisterIntr1Type) SetGpio12edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr1FieldGpio12edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr1FieldGpio12edgelowMask)
	}
}

const (
	RegisterIntr1FieldGpio12edgehighShift = 19
	RegisterIntr1FieldGpio12edgehighMask  = 0x80000
)

func (r *RegisterIntr1Type) GetGpio12edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr1FieldGpio12edgehighMask) != 0
}

func (r *RegisterIntr1Type) SetGpio12edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr1FieldGpio12edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr1FieldGpio12edgehighMask)
	}
}

const (
	RegisterIntr1FieldGpio13levellowShift = 20
	RegisterIntr1FieldGpio13levellowMask  = 0x100000
)

func (r *RegisterIntr1Type) GetGpio13levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr1FieldGpio13levellowMask) != 0
}

const (
	RegisterIntr1FieldGpio13levelhighShift = 21
	RegisterIntr1FieldGpio13levelhighMask  = 0x200000
)

func (r *RegisterIntr1Type) GetGpio13levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr1FieldGpio13levelhighMask) != 0
}

const (
	RegisterIntr1FieldGpio13edgelowShift = 22
	RegisterIntr1FieldGpio13edgelowMask  = 0x400000
)

func (r *RegisterIntr1Type) GetGpio13edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr1FieldGpio13edgelowMask) != 0
}

func (r *RegisterIntr1Type) SetGpio13edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr1FieldGpio13edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr1FieldGpio13edgelowMask)
	}
}

const (
	RegisterIntr1FieldGpio13edgehighShift = 23
	RegisterIntr1FieldGpio13edgehighMask  = 0x800000
)

func (r *RegisterIntr1Type) GetGpio13edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr1FieldGpio13edgehighMask) != 0
}

func (r *RegisterIntr1Type) SetGpio13edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr1FieldGpio13edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr1FieldGpio13edgehighMask)
	}
}

const (
	RegisterIntr1FieldGpio14levellowShift = 24
	RegisterIntr1FieldGpio14levellowMask  = 0x1000000
)

func (r *RegisterIntr1Type) GetGpio14levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr1FieldGpio14levellowMask) != 0
}

const (
	RegisterIntr1FieldGpio14levelhighShift = 25
	RegisterIntr1FieldGpio14levelhighMask  = 0x2000000
)

func (r *RegisterIntr1Type) GetGpio14levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr1FieldGpio14levelhighMask) != 0
}

const (
	RegisterIntr1FieldGpio14edgelowShift = 26
	RegisterIntr1FieldGpio14edgelowMask  = 0x4000000
)

func (r *RegisterIntr1Type) GetGpio14edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr1FieldGpio14edgelowMask) != 0
}

func (r *RegisterIntr1Type) SetGpio14edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr1FieldGpio14edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr1FieldGpio14edgelowMask)
	}
}

const (
	RegisterIntr1FieldGpio14edgehighShift = 27
	RegisterIntr1FieldGpio14edgehighMask  = 0x8000000
)

func (r *RegisterIntr1Type) GetGpio14edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr1FieldGpio14edgehighMask) != 0
}

func (r *RegisterIntr1Type) SetGpio14edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr1FieldGpio14edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr1FieldGpio14edgehighMask)
	}
}

const (
	RegisterIntr1FieldGpio15levellowShift = 28
	RegisterIntr1FieldGpio15levellowMask  = 0x10000000
)

func (r *RegisterIntr1Type) GetGpio15levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr1FieldGpio15levellowMask) != 0
}

const (
	RegisterIntr1FieldGpio15levelhighShift = 29
	RegisterIntr1FieldGpio15levelhighMask  = 0x20000000
)

func (r *RegisterIntr1Type) GetGpio15levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr1FieldGpio15levelhighMask) != 0
}

const (
	RegisterIntr1FieldGpio15edgelowShift = 30
	RegisterIntr1FieldGpio15edgelowMask  = 0x40000000
)

func (r *RegisterIntr1Type) GetGpio15edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr1FieldGpio15edgelowMask) != 0
}

func (r *RegisterIntr1Type) SetGpio15edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr1FieldGpio15edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr1FieldGpio15edgelowMask)
	}
}

const (
	RegisterIntr1FieldGpio15edgehighShift = 31
	RegisterIntr1FieldGpio15edgehighMask  = 0x80000000
)

func (r *RegisterIntr1Type) GetGpio15edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr1FieldGpio15edgehighMask) != 0
}

func (r *RegisterIntr1Type) SetGpio15edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr1FieldGpio15edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr1FieldGpio15edgehighMask)
	}
}

// RegisterIntr2Type Raw Interrupts
type RegisterIntr2Type uint32

func (r *RegisterIntr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntr2FieldGpio16levellowShift = 0
	RegisterIntr2FieldGpio16levellowMask  = 0x1
)

func (r *RegisterIntr2Type) GetGpio16levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr2FieldGpio16levellowMask) != 0
}

const (
	RegisterIntr2FieldGpio16levelhighShift = 1
	RegisterIntr2FieldGpio16levelhighMask  = 0x2
)

func (r *RegisterIntr2Type) GetGpio16levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr2FieldGpio16levelhighMask) != 0
}

const (
	RegisterIntr2FieldGpio16edgelowShift = 2
	RegisterIntr2FieldGpio16edgelowMask  = 0x4
)

func (r *RegisterIntr2Type) GetGpio16edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr2FieldGpio16edgelowMask) != 0
}

func (r *RegisterIntr2Type) SetGpio16edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr2FieldGpio16edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr2FieldGpio16edgelowMask)
	}
}

const (
	RegisterIntr2FieldGpio16edgehighShift = 3
	RegisterIntr2FieldGpio16edgehighMask  = 0x8
)

func (r *RegisterIntr2Type) GetGpio16edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr2FieldGpio16edgehighMask) != 0
}

func (r *RegisterIntr2Type) SetGpio16edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr2FieldGpio16edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr2FieldGpio16edgehighMask)
	}
}

const (
	RegisterIntr2FieldGpio17levellowShift = 4
	RegisterIntr2FieldGpio17levellowMask  = 0x10
)

func (r *RegisterIntr2Type) GetGpio17levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr2FieldGpio17levellowMask) != 0
}

const (
	RegisterIntr2FieldGpio17levelhighShift = 5
	RegisterIntr2FieldGpio17levelhighMask  = 0x20
)

func (r *RegisterIntr2Type) GetGpio17levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr2FieldGpio17levelhighMask) != 0
}

const (
	RegisterIntr2FieldGpio17edgelowShift = 6
	RegisterIntr2FieldGpio17edgelowMask  = 0x40
)

func (r *RegisterIntr2Type) GetGpio17edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr2FieldGpio17edgelowMask) != 0
}

func (r *RegisterIntr2Type) SetGpio17edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr2FieldGpio17edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr2FieldGpio17edgelowMask)
	}
}

const (
	RegisterIntr2FieldGpio17edgehighShift = 7
	RegisterIntr2FieldGpio17edgehighMask  = 0x80
)

func (r *RegisterIntr2Type) GetGpio17edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr2FieldGpio17edgehighMask) != 0
}

func (r *RegisterIntr2Type) SetGpio17edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr2FieldGpio17edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr2FieldGpio17edgehighMask)
	}
}

const (
	RegisterIntr2FieldGpio18levellowShift = 8
	RegisterIntr2FieldGpio18levellowMask  = 0x100
)

func (r *RegisterIntr2Type) GetGpio18levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr2FieldGpio18levellowMask) != 0
}

const (
	RegisterIntr2FieldGpio18levelhighShift = 9
	RegisterIntr2FieldGpio18levelhighMask  = 0x200
)

func (r *RegisterIntr2Type) GetGpio18levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr2FieldGpio18levelhighMask) != 0
}

const (
	RegisterIntr2FieldGpio18edgelowShift = 10
	RegisterIntr2FieldGpio18edgelowMask  = 0x400
)

func (r *RegisterIntr2Type) GetGpio18edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr2FieldGpio18edgelowMask) != 0
}

func (r *RegisterIntr2Type) SetGpio18edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr2FieldGpio18edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr2FieldGpio18edgelowMask)
	}
}

const (
	RegisterIntr2FieldGpio18edgehighShift = 11
	RegisterIntr2FieldGpio18edgehighMask  = 0x800
)

func (r *RegisterIntr2Type) GetGpio18edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr2FieldGpio18edgehighMask) != 0
}

func (r *RegisterIntr2Type) SetGpio18edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr2FieldGpio18edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr2FieldGpio18edgehighMask)
	}
}

const (
	RegisterIntr2FieldGpio19levellowShift = 12
	RegisterIntr2FieldGpio19levellowMask  = 0x1000
)

func (r *RegisterIntr2Type) GetGpio19levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr2FieldGpio19levellowMask) != 0
}

const (
	RegisterIntr2FieldGpio19levelhighShift = 13
	RegisterIntr2FieldGpio19levelhighMask  = 0x2000
)

func (r *RegisterIntr2Type) GetGpio19levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr2FieldGpio19levelhighMask) != 0
}

const (
	RegisterIntr2FieldGpio19edgelowShift = 14
	RegisterIntr2FieldGpio19edgelowMask  = 0x4000
)

func (r *RegisterIntr2Type) GetGpio19edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr2FieldGpio19edgelowMask) != 0
}

func (r *RegisterIntr2Type) SetGpio19edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr2FieldGpio19edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr2FieldGpio19edgelowMask)
	}
}

const (
	RegisterIntr2FieldGpio19edgehighShift = 15
	RegisterIntr2FieldGpio19edgehighMask  = 0x8000
)

func (r *RegisterIntr2Type) GetGpio19edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr2FieldGpio19edgehighMask) != 0
}

func (r *RegisterIntr2Type) SetGpio19edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr2FieldGpio19edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr2FieldGpio19edgehighMask)
	}
}

const (
	RegisterIntr2FieldGpio20levellowShift = 16
	RegisterIntr2FieldGpio20levellowMask  = 0x10000
)

func (r *RegisterIntr2Type) GetGpio20levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr2FieldGpio20levellowMask) != 0
}

const (
	RegisterIntr2FieldGpio20levelhighShift = 17
	RegisterIntr2FieldGpio20levelhighMask  = 0x20000
)

func (r *RegisterIntr2Type) GetGpio20levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr2FieldGpio20levelhighMask) != 0
}

const (
	RegisterIntr2FieldGpio20edgelowShift = 18
	RegisterIntr2FieldGpio20edgelowMask  = 0x40000
)

func (r *RegisterIntr2Type) GetGpio20edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr2FieldGpio20edgelowMask) != 0
}

func (r *RegisterIntr2Type) SetGpio20edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr2FieldGpio20edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr2FieldGpio20edgelowMask)
	}
}

const (
	RegisterIntr2FieldGpio20edgehighShift = 19
	RegisterIntr2FieldGpio20edgehighMask  = 0x80000
)

func (r *RegisterIntr2Type) GetGpio20edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr2FieldGpio20edgehighMask) != 0
}

func (r *RegisterIntr2Type) SetGpio20edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr2FieldGpio20edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr2FieldGpio20edgehighMask)
	}
}

const (
	RegisterIntr2FieldGpio21levellowShift = 20
	RegisterIntr2FieldGpio21levellowMask  = 0x100000
)

func (r *RegisterIntr2Type) GetGpio21levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr2FieldGpio21levellowMask) != 0
}

const (
	RegisterIntr2FieldGpio21levelhighShift = 21
	RegisterIntr2FieldGpio21levelhighMask  = 0x200000
)

func (r *RegisterIntr2Type) GetGpio21levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr2FieldGpio21levelhighMask) != 0
}

const (
	RegisterIntr2FieldGpio21edgelowShift = 22
	RegisterIntr2FieldGpio21edgelowMask  = 0x400000
)

func (r *RegisterIntr2Type) GetGpio21edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr2FieldGpio21edgelowMask) != 0
}

func (r *RegisterIntr2Type) SetGpio21edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr2FieldGpio21edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr2FieldGpio21edgelowMask)
	}
}

const (
	RegisterIntr2FieldGpio21edgehighShift = 23
	RegisterIntr2FieldGpio21edgehighMask  = 0x800000
)

func (r *RegisterIntr2Type) GetGpio21edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr2FieldGpio21edgehighMask) != 0
}

func (r *RegisterIntr2Type) SetGpio21edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr2FieldGpio21edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr2FieldGpio21edgehighMask)
	}
}

const (
	RegisterIntr2FieldGpio22levellowShift = 24
	RegisterIntr2FieldGpio22levellowMask  = 0x1000000
)

func (r *RegisterIntr2Type) GetGpio22levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr2FieldGpio22levellowMask) != 0
}

const (
	RegisterIntr2FieldGpio22levelhighShift = 25
	RegisterIntr2FieldGpio22levelhighMask  = 0x2000000
)

func (r *RegisterIntr2Type) GetGpio22levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr2FieldGpio22levelhighMask) != 0
}

const (
	RegisterIntr2FieldGpio22edgelowShift = 26
	RegisterIntr2FieldGpio22edgelowMask  = 0x4000000
)

func (r *RegisterIntr2Type) GetGpio22edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr2FieldGpio22edgelowMask) != 0
}

func (r *RegisterIntr2Type) SetGpio22edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr2FieldGpio22edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr2FieldGpio22edgelowMask)
	}
}

const (
	RegisterIntr2FieldGpio22edgehighShift = 27
	RegisterIntr2FieldGpio22edgehighMask  = 0x8000000
)

func (r *RegisterIntr2Type) GetGpio22edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr2FieldGpio22edgehighMask) != 0
}

func (r *RegisterIntr2Type) SetGpio22edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr2FieldGpio22edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr2FieldGpio22edgehighMask)
	}
}

const (
	RegisterIntr2FieldGpio23levellowShift = 28
	RegisterIntr2FieldGpio23levellowMask  = 0x10000000
)

func (r *RegisterIntr2Type) GetGpio23levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr2FieldGpio23levellowMask) != 0
}

const (
	RegisterIntr2FieldGpio23levelhighShift = 29
	RegisterIntr2FieldGpio23levelhighMask  = 0x20000000
)

func (r *RegisterIntr2Type) GetGpio23levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr2FieldGpio23levelhighMask) != 0
}

const (
	RegisterIntr2FieldGpio23edgelowShift = 30
	RegisterIntr2FieldGpio23edgelowMask  = 0x40000000
)

func (r *RegisterIntr2Type) GetGpio23edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr2FieldGpio23edgelowMask) != 0
}

func (r *RegisterIntr2Type) SetGpio23edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr2FieldGpio23edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr2FieldGpio23edgelowMask)
	}
}

const (
	RegisterIntr2FieldGpio23edgehighShift = 31
	RegisterIntr2FieldGpio23edgehighMask  = 0x80000000
)

func (r *RegisterIntr2Type) GetGpio23edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr2FieldGpio23edgehighMask) != 0
}

func (r *RegisterIntr2Type) SetGpio23edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr2FieldGpio23edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr2FieldGpio23edgehighMask)
	}
}

// RegisterIntr3Type Raw Interrupts
type RegisterIntr3Type uint32

func (r *RegisterIntr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntr3FieldGpio24levellowShift = 0
	RegisterIntr3FieldGpio24levellowMask  = 0x1
)

func (r *RegisterIntr3Type) GetGpio24levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr3FieldGpio24levellowMask) != 0
}

const (
	RegisterIntr3FieldGpio24levelhighShift = 1
	RegisterIntr3FieldGpio24levelhighMask  = 0x2
)

func (r *RegisterIntr3Type) GetGpio24levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr3FieldGpio24levelhighMask) != 0
}

const (
	RegisterIntr3FieldGpio24edgelowShift = 2
	RegisterIntr3FieldGpio24edgelowMask  = 0x4
)

func (r *RegisterIntr3Type) GetGpio24edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr3FieldGpio24edgelowMask) != 0
}

func (r *RegisterIntr3Type) SetGpio24edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr3FieldGpio24edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr3FieldGpio24edgelowMask)
	}
}

const (
	RegisterIntr3FieldGpio24edgehighShift = 3
	RegisterIntr3FieldGpio24edgehighMask  = 0x8
)

func (r *RegisterIntr3Type) GetGpio24edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr3FieldGpio24edgehighMask) != 0
}

func (r *RegisterIntr3Type) SetGpio24edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr3FieldGpio24edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr3FieldGpio24edgehighMask)
	}
}

const (
	RegisterIntr3FieldGpio25levellowShift = 4
	RegisterIntr3FieldGpio25levellowMask  = 0x10
)

func (r *RegisterIntr3Type) GetGpio25levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr3FieldGpio25levellowMask) != 0
}

const (
	RegisterIntr3FieldGpio25levelhighShift = 5
	RegisterIntr3FieldGpio25levelhighMask  = 0x20
)

func (r *RegisterIntr3Type) GetGpio25levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr3FieldGpio25levelhighMask) != 0
}

const (
	RegisterIntr3FieldGpio25edgelowShift = 6
	RegisterIntr3FieldGpio25edgelowMask  = 0x40
)

func (r *RegisterIntr3Type) GetGpio25edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr3FieldGpio25edgelowMask) != 0
}

func (r *RegisterIntr3Type) SetGpio25edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr3FieldGpio25edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr3FieldGpio25edgelowMask)
	}
}

const (
	RegisterIntr3FieldGpio25edgehighShift = 7
	RegisterIntr3FieldGpio25edgehighMask  = 0x80
)

func (r *RegisterIntr3Type) GetGpio25edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr3FieldGpio25edgehighMask) != 0
}

func (r *RegisterIntr3Type) SetGpio25edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr3FieldGpio25edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr3FieldGpio25edgehighMask)
	}
}

const (
	RegisterIntr3FieldGpio26levellowShift = 8
	RegisterIntr3FieldGpio26levellowMask  = 0x100
)

func (r *RegisterIntr3Type) GetGpio26levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr3FieldGpio26levellowMask) != 0
}

const (
	RegisterIntr3FieldGpio26levelhighShift = 9
	RegisterIntr3FieldGpio26levelhighMask  = 0x200
)

func (r *RegisterIntr3Type) GetGpio26levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr3FieldGpio26levelhighMask) != 0
}

const (
	RegisterIntr3FieldGpio26edgelowShift = 10
	RegisterIntr3FieldGpio26edgelowMask  = 0x400
)

func (r *RegisterIntr3Type) GetGpio26edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr3FieldGpio26edgelowMask) != 0
}

func (r *RegisterIntr3Type) SetGpio26edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr3FieldGpio26edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr3FieldGpio26edgelowMask)
	}
}

const (
	RegisterIntr3FieldGpio26edgehighShift = 11
	RegisterIntr3FieldGpio26edgehighMask  = 0x800
)

func (r *RegisterIntr3Type) GetGpio26edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr3FieldGpio26edgehighMask) != 0
}

func (r *RegisterIntr3Type) SetGpio26edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr3FieldGpio26edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr3FieldGpio26edgehighMask)
	}
}

const (
	RegisterIntr3FieldGpio27levellowShift = 12
	RegisterIntr3FieldGpio27levellowMask  = 0x1000
)

func (r *RegisterIntr3Type) GetGpio27levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr3FieldGpio27levellowMask) != 0
}

const (
	RegisterIntr3FieldGpio27levelhighShift = 13
	RegisterIntr3FieldGpio27levelhighMask  = 0x2000
)

func (r *RegisterIntr3Type) GetGpio27levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr3FieldGpio27levelhighMask) != 0
}

const (
	RegisterIntr3FieldGpio27edgelowShift = 14
	RegisterIntr3FieldGpio27edgelowMask  = 0x4000
)

func (r *RegisterIntr3Type) GetGpio27edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr3FieldGpio27edgelowMask) != 0
}

func (r *RegisterIntr3Type) SetGpio27edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr3FieldGpio27edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr3FieldGpio27edgelowMask)
	}
}

const (
	RegisterIntr3FieldGpio27edgehighShift = 15
	RegisterIntr3FieldGpio27edgehighMask  = 0x8000
)

func (r *RegisterIntr3Type) GetGpio27edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr3FieldGpio27edgehighMask) != 0
}

func (r *RegisterIntr3Type) SetGpio27edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr3FieldGpio27edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr3FieldGpio27edgehighMask)
	}
}

const (
	RegisterIntr3FieldGpio28levellowShift = 16
	RegisterIntr3FieldGpio28levellowMask  = 0x10000
)

func (r *RegisterIntr3Type) GetGpio28levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr3FieldGpio28levellowMask) != 0
}

const (
	RegisterIntr3FieldGpio28levelhighShift = 17
	RegisterIntr3FieldGpio28levelhighMask  = 0x20000
)

func (r *RegisterIntr3Type) GetGpio28levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr3FieldGpio28levelhighMask) != 0
}

const (
	RegisterIntr3FieldGpio28edgelowShift = 18
	RegisterIntr3FieldGpio28edgelowMask  = 0x40000
)

func (r *RegisterIntr3Type) GetGpio28edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr3FieldGpio28edgelowMask) != 0
}

func (r *RegisterIntr3Type) SetGpio28edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr3FieldGpio28edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr3FieldGpio28edgelowMask)
	}
}

const (
	RegisterIntr3FieldGpio28edgehighShift = 19
	RegisterIntr3FieldGpio28edgehighMask  = 0x80000
)

func (r *RegisterIntr3Type) GetGpio28edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr3FieldGpio28edgehighMask) != 0
}

func (r *RegisterIntr3Type) SetGpio28edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr3FieldGpio28edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr3FieldGpio28edgehighMask)
	}
}

const (
	RegisterIntr3FieldGpio29levellowShift = 20
	RegisterIntr3FieldGpio29levellowMask  = 0x100000
)

func (r *RegisterIntr3Type) GetGpio29levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr3FieldGpio29levellowMask) != 0
}

const (
	RegisterIntr3FieldGpio29levelhighShift = 21
	RegisterIntr3FieldGpio29levelhighMask  = 0x200000
)

func (r *RegisterIntr3Type) GetGpio29levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr3FieldGpio29levelhighMask) != 0
}

const (
	RegisterIntr3FieldGpio29edgelowShift = 22
	RegisterIntr3FieldGpio29edgelowMask  = 0x400000
)

func (r *RegisterIntr3Type) GetGpio29edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr3FieldGpio29edgelowMask) != 0
}

func (r *RegisterIntr3Type) SetGpio29edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr3FieldGpio29edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr3FieldGpio29edgelowMask)
	}
}

const (
	RegisterIntr3FieldGpio29edgehighShift = 23
	RegisterIntr3FieldGpio29edgehighMask  = 0x800000
)

func (r *RegisterIntr3Type) GetGpio29edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntr3FieldGpio29edgehighMask) != 0
}

func (r *RegisterIntr3Type) SetGpio29edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntr3FieldGpio29edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntr3FieldGpio29edgehighMask)
	}
}

// RegisterProc0inte0Type Interrupt Enable for proc0
type RegisterProc0inte0Type uint32

func (r *RegisterProc0inte0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProc0inte0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProc0inte0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProc0inte0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProc0inte0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProc0inte0FieldGpio0levellowShift = 0
	RegisterProc0inte0FieldGpio0levellowMask  = 0x1
)

func (r *RegisterProc0inte0Type) GetGpio0levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte0FieldGpio0levellowMask) != 0
}

func (r *RegisterProc0inte0Type) SetGpio0levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte0FieldGpio0levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte0FieldGpio0levellowMask)
	}
}

const (
	RegisterProc0inte0FieldGpio0levelhighShift = 1
	RegisterProc0inte0FieldGpio0levelhighMask  = 0x2
)

func (r *RegisterProc0inte0Type) GetGpio0levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte0FieldGpio0levelhighMask) != 0
}

func (r *RegisterProc0inte0Type) SetGpio0levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte0FieldGpio0levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte0FieldGpio0levelhighMask)
	}
}

const (
	RegisterProc0inte0FieldGpio0edgelowShift = 2
	RegisterProc0inte0FieldGpio0edgelowMask  = 0x4
)

func (r *RegisterProc0inte0Type) GetGpio0edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte0FieldGpio0edgelowMask) != 0
}

func (r *RegisterProc0inte0Type) SetGpio0edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte0FieldGpio0edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte0FieldGpio0edgelowMask)
	}
}

const (
	RegisterProc0inte0FieldGpio0edgehighShift = 3
	RegisterProc0inte0FieldGpio0edgehighMask  = 0x8
)

func (r *RegisterProc0inte0Type) GetGpio0edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte0FieldGpio0edgehighMask) != 0
}

func (r *RegisterProc0inte0Type) SetGpio0edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte0FieldGpio0edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte0FieldGpio0edgehighMask)
	}
}

const (
	RegisterProc0inte0FieldGpio1levellowShift = 4
	RegisterProc0inte0FieldGpio1levellowMask  = 0x10
)

func (r *RegisterProc0inte0Type) GetGpio1levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte0FieldGpio1levellowMask) != 0
}

func (r *RegisterProc0inte0Type) SetGpio1levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte0FieldGpio1levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte0FieldGpio1levellowMask)
	}
}

const (
	RegisterProc0inte0FieldGpio1levelhighShift = 5
	RegisterProc0inte0FieldGpio1levelhighMask  = 0x20
)

func (r *RegisterProc0inte0Type) GetGpio1levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte0FieldGpio1levelhighMask) != 0
}

func (r *RegisterProc0inte0Type) SetGpio1levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte0FieldGpio1levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte0FieldGpio1levelhighMask)
	}
}

const (
	RegisterProc0inte0FieldGpio1edgelowShift = 6
	RegisterProc0inte0FieldGpio1edgelowMask  = 0x40
)

func (r *RegisterProc0inte0Type) GetGpio1edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte0FieldGpio1edgelowMask) != 0
}

func (r *RegisterProc0inte0Type) SetGpio1edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte0FieldGpio1edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte0FieldGpio1edgelowMask)
	}
}

const (
	RegisterProc0inte0FieldGpio1edgehighShift = 7
	RegisterProc0inte0FieldGpio1edgehighMask  = 0x80
)

func (r *RegisterProc0inte0Type) GetGpio1edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte0FieldGpio1edgehighMask) != 0
}

func (r *RegisterProc0inte0Type) SetGpio1edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte0FieldGpio1edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte0FieldGpio1edgehighMask)
	}
}

const (
	RegisterProc0inte0FieldGpio2levellowShift = 8
	RegisterProc0inte0FieldGpio2levellowMask  = 0x100
)

func (r *RegisterProc0inte0Type) GetGpio2levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte0FieldGpio2levellowMask) != 0
}

func (r *RegisterProc0inte0Type) SetGpio2levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte0FieldGpio2levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte0FieldGpio2levellowMask)
	}
}

const (
	RegisterProc0inte0FieldGpio2levelhighShift = 9
	RegisterProc0inte0FieldGpio2levelhighMask  = 0x200
)

func (r *RegisterProc0inte0Type) GetGpio2levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte0FieldGpio2levelhighMask) != 0
}

func (r *RegisterProc0inte0Type) SetGpio2levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte0FieldGpio2levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte0FieldGpio2levelhighMask)
	}
}

const (
	RegisterProc0inte0FieldGpio2edgelowShift = 10
	RegisterProc0inte0FieldGpio2edgelowMask  = 0x400
)

func (r *RegisterProc0inte0Type) GetGpio2edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte0FieldGpio2edgelowMask) != 0
}

func (r *RegisterProc0inte0Type) SetGpio2edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte0FieldGpio2edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte0FieldGpio2edgelowMask)
	}
}

const (
	RegisterProc0inte0FieldGpio2edgehighShift = 11
	RegisterProc0inte0FieldGpio2edgehighMask  = 0x800
)

func (r *RegisterProc0inte0Type) GetGpio2edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte0FieldGpio2edgehighMask) != 0
}

func (r *RegisterProc0inte0Type) SetGpio2edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte0FieldGpio2edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte0FieldGpio2edgehighMask)
	}
}

const (
	RegisterProc0inte0FieldGpio3levellowShift = 12
	RegisterProc0inte0FieldGpio3levellowMask  = 0x1000
)

func (r *RegisterProc0inte0Type) GetGpio3levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte0FieldGpio3levellowMask) != 0
}

func (r *RegisterProc0inte0Type) SetGpio3levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte0FieldGpio3levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte0FieldGpio3levellowMask)
	}
}

const (
	RegisterProc0inte0FieldGpio3levelhighShift = 13
	RegisterProc0inte0FieldGpio3levelhighMask  = 0x2000
)

func (r *RegisterProc0inte0Type) GetGpio3levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte0FieldGpio3levelhighMask) != 0
}

func (r *RegisterProc0inte0Type) SetGpio3levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte0FieldGpio3levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte0FieldGpio3levelhighMask)
	}
}

const (
	RegisterProc0inte0FieldGpio3edgelowShift = 14
	RegisterProc0inte0FieldGpio3edgelowMask  = 0x4000
)

func (r *RegisterProc0inte0Type) GetGpio3edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte0FieldGpio3edgelowMask) != 0
}

func (r *RegisterProc0inte0Type) SetGpio3edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte0FieldGpio3edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte0FieldGpio3edgelowMask)
	}
}

const (
	RegisterProc0inte0FieldGpio3edgehighShift = 15
	RegisterProc0inte0FieldGpio3edgehighMask  = 0x8000
)

func (r *RegisterProc0inte0Type) GetGpio3edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte0FieldGpio3edgehighMask) != 0
}

func (r *RegisterProc0inte0Type) SetGpio3edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte0FieldGpio3edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte0FieldGpio3edgehighMask)
	}
}

const (
	RegisterProc0inte0FieldGpio4levellowShift = 16
	RegisterProc0inte0FieldGpio4levellowMask  = 0x10000
)

func (r *RegisterProc0inte0Type) GetGpio4levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte0FieldGpio4levellowMask) != 0
}

func (r *RegisterProc0inte0Type) SetGpio4levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte0FieldGpio4levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte0FieldGpio4levellowMask)
	}
}

const (
	RegisterProc0inte0FieldGpio4levelhighShift = 17
	RegisterProc0inte0FieldGpio4levelhighMask  = 0x20000
)

func (r *RegisterProc0inte0Type) GetGpio4levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte0FieldGpio4levelhighMask) != 0
}

func (r *RegisterProc0inte0Type) SetGpio4levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte0FieldGpio4levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte0FieldGpio4levelhighMask)
	}
}

const (
	RegisterProc0inte0FieldGpio4edgelowShift = 18
	RegisterProc0inte0FieldGpio4edgelowMask  = 0x40000
)

func (r *RegisterProc0inte0Type) GetGpio4edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte0FieldGpio4edgelowMask) != 0
}

func (r *RegisterProc0inte0Type) SetGpio4edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte0FieldGpio4edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte0FieldGpio4edgelowMask)
	}
}

const (
	RegisterProc0inte0FieldGpio4edgehighShift = 19
	RegisterProc0inte0FieldGpio4edgehighMask  = 0x80000
)

func (r *RegisterProc0inte0Type) GetGpio4edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte0FieldGpio4edgehighMask) != 0
}

func (r *RegisterProc0inte0Type) SetGpio4edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte0FieldGpio4edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte0FieldGpio4edgehighMask)
	}
}

const (
	RegisterProc0inte0FieldGpio5levellowShift = 20
	RegisterProc0inte0FieldGpio5levellowMask  = 0x100000
)

func (r *RegisterProc0inte0Type) GetGpio5levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte0FieldGpio5levellowMask) != 0
}

func (r *RegisterProc0inte0Type) SetGpio5levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte0FieldGpio5levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte0FieldGpio5levellowMask)
	}
}

const (
	RegisterProc0inte0FieldGpio5levelhighShift = 21
	RegisterProc0inte0FieldGpio5levelhighMask  = 0x200000
)

func (r *RegisterProc0inte0Type) GetGpio5levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte0FieldGpio5levelhighMask) != 0
}

func (r *RegisterProc0inte0Type) SetGpio5levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte0FieldGpio5levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte0FieldGpio5levelhighMask)
	}
}

const (
	RegisterProc0inte0FieldGpio5edgelowShift = 22
	RegisterProc0inte0FieldGpio5edgelowMask  = 0x400000
)

func (r *RegisterProc0inte0Type) GetGpio5edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte0FieldGpio5edgelowMask) != 0
}

func (r *RegisterProc0inte0Type) SetGpio5edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte0FieldGpio5edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte0FieldGpio5edgelowMask)
	}
}

const (
	RegisterProc0inte0FieldGpio5edgehighShift = 23
	RegisterProc0inte0FieldGpio5edgehighMask  = 0x800000
)

func (r *RegisterProc0inte0Type) GetGpio5edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte0FieldGpio5edgehighMask) != 0
}

func (r *RegisterProc0inte0Type) SetGpio5edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte0FieldGpio5edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte0FieldGpio5edgehighMask)
	}
}

const (
	RegisterProc0inte0FieldGpio6levellowShift = 24
	RegisterProc0inte0FieldGpio6levellowMask  = 0x1000000
)

func (r *RegisterProc0inte0Type) GetGpio6levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte0FieldGpio6levellowMask) != 0
}

func (r *RegisterProc0inte0Type) SetGpio6levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte0FieldGpio6levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte0FieldGpio6levellowMask)
	}
}

const (
	RegisterProc0inte0FieldGpio6levelhighShift = 25
	RegisterProc0inte0FieldGpio6levelhighMask  = 0x2000000
)

func (r *RegisterProc0inte0Type) GetGpio6levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte0FieldGpio6levelhighMask) != 0
}

func (r *RegisterProc0inte0Type) SetGpio6levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte0FieldGpio6levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte0FieldGpio6levelhighMask)
	}
}

const (
	RegisterProc0inte0FieldGpio6edgelowShift = 26
	RegisterProc0inte0FieldGpio6edgelowMask  = 0x4000000
)

func (r *RegisterProc0inte0Type) GetGpio6edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte0FieldGpio6edgelowMask) != 0
}

func (r *RegisterProc0inte0Type) SetGpio6edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte0FieldGpio6edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte0FieldGpio6edgelowMask)
	}
}

const (
	RegisterProc0inte0FieldGpio6edgehighShift = 27
	RegisterProc0inte0FieldGpio6edgehighMask  = 0x8000000
)

func (r *RegisterProc0inte0Type) GetGpio6edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte0FieldGpio6edgehighMask) != 0
}

func (r *RegisterProc0inte0Type) SetGpio6edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte0FieldGpio6edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte0FieldGpio6edgehighMask)
	}
}

const (
	RegisterProc0inte0FieldGpio7levellowShift = 28
	RegisterProc0inte0FieldGpio7levellowMask  = 0x10000000
)

func (r *RegisterProc0inte0Type) GetGpio7levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte0FieldGpio7levellowMask) != 0
}

func (r *RegisterProc0inte0Type) SetGpio7levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte0FieldGpio7levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte0FieldGpio7levellowMask)
	}
}

const (
	RegisterProc0inte0FieldGpio7levelhighShift = 29
	RegisterProc0inte0FieldGpio7levelhighMask  = 0x20000000
)

func (r *RegisterProc0inte0Type) GetGpio7levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte0FieldGpio7levelhighMask) != 0
}

func (r *RegisterProc0inte0Type) SetGpio7levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte0FieldGpio7levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte0FieldGpio7levelhighMask)
	}
}

const (
	RegisterProc0inte0FieldGpio7edgelowShift = 30
	RegisterProc0inte0FieldGpio7edgelowMask  = 0x40000000
)

func (r *RegisterProc0inte0Type) GetGpio7edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte0FieldGpio7edgelowMask) != 0
}

func (r *RegisterProc0inte0Type) SetGpio7edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte0FieldGpio7edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte0FieldGpio7edgelowMask)
	}
}

const (
	RegisterProc0inte0FieldGpio7edgehighShift = 31
	RegisterProc0inte0FieldGpio7edgehighMask  = 0x80000000
)

func (r *RegisterProc0inte0Type) GetGpio7edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte0FieldGpio7edgehighMask) != 0
}

func (r *RegisterProc0inte0Type) SetGpio7edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte0FieldGpio7edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte0FieldGpio7edgehighMask)
	}
}

// RegisterProc0inte1Type Interrupt Enable for proc0
type RegisterProc0inte1Type uint32

func (r *RegisterProc0inte1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProc0inte1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProc0inte1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProc0inte1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProc0inte1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProc0inte1FieldGpio8levellowShift = 0
	RegisterProc0inte1FieldGpio8levellowMask  = 0x1
)

func (r *RegisterProc0inte1Type) GetGpio8levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte1FieldGpio8levellowMask) != 0
}

func (r *RegisterProc0inte1Type) SetGpio8levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte1FieldGpio8levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte1FieldGpio8levellowMask)
	}
}

const (
	RegisterProc0inte1FieldGpio8levelhighShift = 1
	RegisterProc0inte1FieldGpio8levelhighMask  = 0x2
)

func (r *RegisterProc0inte1Type) GetGpio8levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte1FieldGpio8levelhighMask) != 0
}

func (r *RegisterProc0inte1Type) SetGpio8levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte1FieldGpio8levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte1FieldGpio8levelhighMask)
	}
}

const (
	RegisterProc0inte1FieldGpio8edgelowShift = 2
	RegisterProc0inte1FieldGpio8edgelowMask  = 0x4
)

func (r *RegisterProc0inte1Type) GetGpio8edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte1FieldGpio8edgelowMask) != 0
}

func (r *RegisterProc0inte1Type) SetGpio8edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte1FieldGpio8edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte1FieldGpio8edgelowMask)
	}
}

const (
	RegisterProc0inte1FieldGpio8edgehighShift = 3
	RegisterProc0inte1FieldGpio8edgehighMask  = 0x8
)

func (r *RegisterProc0inte1Type) GetGpio8edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte1FieldGpio8edgehighMask) != 0
}

func (r *RegisterProc0inte1Type) SetGpio8edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte1FieldGpio8edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte1FieldGpio8edgehighMask)
	}
}

const (
	RegisterProc0inte1FieldGpio9levellowShift = 4
	RegisterProc0inte1FieldGpio9levellowMask  = 0x10
)

func (r *RegisterProc0inte1Type) GetGpio9levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte1FieldGpio9levellowMask) != 0
}

func (r *RegisterProc0inte1Type) SetGpio9levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte1FieldGpio9levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte1FieldGpio9levellowMask)
	}
}

const (
	RegisterProc0inte1FieldGpio9levelhighShift = 5
	RegisterProc0inte1FieldGpio9levelhighMask  = 0x20
)

func (r *RegisterProc0inte1Type) GetGpio9levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte1FieldGpio9levelhighMask) != 0
}

func (r *RegisterProc0inte1Type) SetGpio9levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte1FieldGpio9levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte1FieldGpio9levelhighMask)
	}
}

const (
	RegisterProc0inte1FieldGpio9edgelowShift = 6
	RegisterProc0inte1FieldGpio9edgelowMask  = 0x40
)

func (r *RegisterProc0inte1Type) GetGpio9edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte1FieldGpio9edgelowMask) != 0
}

func (r *RegisterProc0inte1Type) SetGpio9edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte1FieldGpio9edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte1FieldGpio9edgelowMask)
	}
}

const (
	RegisterProc0inte1FieldGpio9edgehighShift = 7
	RegisterProc0inte1FieldGpio9edgehighMask  = 0x80
)

func (r *RegisterProc0inte1Type) GetGpio9edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte1FieldGpio9edgehighMask) != 0
}

func (r *RegisterProc0inte1Type) SetGpio9edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte1FieldGpio9edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte1FieldGpio9edgehighMask)
	}
}

const (
	RegisterProc0inte1FieldGpio10levellowShift = 8
	RegisterProc0inte1FieldGpio10levellowMask  = 0x100
)

func (r *RegisterProc0inte1Type) GetGpio10levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte1FieldGpio10levellowMask) != 0
}

func (r *RegisterProc0inte1Type) SetGpio10levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte1FieldGpio10levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte1FieldGpio10levellowMask)
	}
}

const (
	RegisterProc0inte1FieldGpio10levelhighShift = 9
	RegisterProc0inte1FieldGpio10levelhighMask  = 0x200
)

func (r *RegisterProc0inte1Type) GetGpio10levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte1FieldGpio10levelhighMask) != 0
}

func (r *RegisterProc0inte1Type) SetGpio10levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte1FieldGpio10levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte1FieldGpio10levelhighMask)
	}
}

const (
	RegisterProc0inte1FieldGpio10edgelowShift = 10
	RegisterProc0inte1FieldGpio10edgelowMask  = 0x400
)

func (r *RegisterProc0inte1Type) GetGpio10edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte1FieldGpio10edgelowMask) != 0
}

func (r *RegisterProc0inte1Type) SetGpio10edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte1FieldGpio10edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte1FieldGpio10edgelowMask)
	}
}

const (
	RegisterProc0inte1FieldGpio10edgehighShift = 11
	RegisterProc0inte1FieldGpio10edgehighMask  = 0x800
)

func (r *RegisterProc0inte1Type) GetGpio10edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte1FieldGpio10edgehighMask) != 0
}

func (r *RegisterProc0inte1Type) SetGpio10edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte1FieldGpio10edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte1FieldGpio10edgehighMask)
	}
}

const (
	RegisterProc0inte1FieldGpio11levellowShift = 12
	RegisterProc0inte1FieldGpio11levellowMask  = 0x1000
)

func (r *RegisterProc0inte1Type) GetGpio11levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte1FieldGpio11levellowMask) != 0
}

func (r *RegisterProc0inte1Type) SetGpio11levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte1FieldGpio11levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte1FieldGpio11levellowMask)
	}
}

const (
	RegisterProc0inte1FieldGpio11levelhighShift = 13
	RegisterProc0inte1FieldGpio11levelhighMask  = 0x2000
)

func (r *RegisterProc0inte1Type) GetGpio11levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte1FieldGpio11levelhighMask) != 0
}

func (r *RegisterProc0inte1Type) SetGpio11levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte1FieldGpio11levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte1FieldGpio11levelhighMask)
	}
}

const (
	RegisterProc0inte1FieldGpio11edgelowShift = 14
	RegisterProc0inte1FieldGpio11edgelowMask  = 0x4000
)

func (r *RegisterProc0inte1Type) GetGpio11edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte1FieldGpio11edgelowMask) != 0
}

func (r *RegisterProc0inte1Type) SetGpio11edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte1FieldGpio11edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte1FieldGpio11edgelowMask)
	}
}

const (
	RegisterProc0inte1FieldGpio11edgehighShift = 15
	RegisterProc0inte1FieldGpio11edgehighMask  = 0x8000
)

func (r *RegisterProc0inte1Type) GetGpio11edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte1FieldGpio11edgehighMask) != 0
}

func (r *RegisterProc0inte1Type) SetGpio11edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte1FieldGpio11edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte1FieldGpio11edgehighMask)
	}
}

const (
	RegisterProc0inte1FieldGpio12levellowShift = 16
	RegisterProc0inte1FieldGpio12levellowMask  = 0x10000
)

func (r *RegisterProc0inte1Type) GetGpio12levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte1FieldGpio12levellowMask) != 0
}

func (r *RegisterProc0inte1Type) SetGpio12levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte1FieldGpio12levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte1FieldGpio12levellowMask)
	}
}

const (
	RegisterProc0inte1FieldGpio12levelhighShift = 17
	RegisterProc0inte1FieldGpio12levelhighMask  = 0x20000
)

func (r *RegisterProc0inte1Type) GetGpio12levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte1FieldGpio12levelhighMask) != 0
}

func (r *RegisterProc0inte1Type) SetGpio12levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte1FieldGpio12levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte1FieldGpio12levelhighMask)
	}
}

const (
	RegisterProc0inte1FieldGpio12edgelowShift = 18
	RegisterProc0inte1FieldGpio12edgelowMask  = 0x40000
)

func (r *RegisterProc0inte1Type) GetGpio12edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte1FieldGpio12edgelowMask) != 0
}

func (r *RegisterProc0inte1Type) SetGpio12edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte1FieldGpio12edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte1FieldGpio12edgelowMask)
	}
}

const (
	RegisterProc0inte1FieldGpio12edgehighShift = 19
	RegisterProc0inte1FieldGpio12edgehighMask  = 0x80000
)

func (r *RegisterProc0inte1Type) GetGpio12edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte1FieldGpio12edgehighMask) != 0
}

func (r *RegisterProc0inte1Type) SetGpio12edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte1FieldGpio12edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte1FieldGpio12edgehighMask)
	}
}

const (
	RegisterProc0inte1FieldGpio13levellowShift = 20
	RegisterProc0inte1FieldGpio13levellowMask  = 0x100000
)

func (r *RegisterProc0inte1Type) GetGpio13levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte1FieldGpio13levellowMask) != 0
}

func (r *RegisterProc0inte1Type) SetGpio13levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte1FieldGpio13levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte1FieldGpio13levellowMask)
	}
}

const (
	RegisterProc0inte1FieldGpio13levelhighShift = 21
	RegisterProc0inte1FieldGpio13levelhighMask  = 0x200000
)

func (r *RegisterProc0inte1Type) GetGpio13levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte1FieldGpio13levelhighMask) != 0
}

func (r *RegisterProc0inte1Type) SetGpio13levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte1FieldGpio13levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte1FieldGpio13levelhighMask)
	}
}

const (
	RegisterProc0inte1FieldGpio13edgelowShift = 22
	RegisterProc0inte1FieldGpio13edgelowMask  = 0x400000
)

func (r *RegisterProc0inte1Type) GetGpio13edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte1FieldGpio13edgelowMask) != 0
}

func (r *RegisterProc0inte1Type) SetGpio13edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte1FieldGpio13edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte1FieldGpio13edgelowMask)
	}
}

const (
	RegisterProc0inte1FieldGpio13edgehighShift = 23
	RegisterProc0inte1FieldGpio13edgehighMask  = 0x800000
)

func (r *RegisterProc0inte1Type) GetGpio13edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte1FieldGpio13edgehighMask) != 0
}

func (r *RegisterProc0inte1Type) SetGpio13edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte1FieldGpio13edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte1FieldGpio13edgehighMask)
	}
}

const (
	RegisterProc0inte1FieldGpio14levellowShift = 24
	RegisterProc0inte1FieldGpio14levellowMask  = 0x1000000
)

func (r *RegisterProc0inte1Type) GetGpio14levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte1FieldGpio14levellowMask) != 0
}

func (r *RegisterProc0inte1Type) SetGpio14levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte1FieldGpio14levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte1FieldGpio14levellowMask)
	}
}

const (
	RegisterProc0inte1FieldGpio14levelhighShift = 25
	RegisterProc0inte1FieldGpio14levelhighMask  = 0x2000000
)

func (r *RegisterProc0inte1Type) GetGpio14levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte1FieldGpio14levelhighMask) != 0
}

func (r *RegisterProc0inte1Type) SetGpio14levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte1FieldGpio14levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte1FieldGpio14levelhighMask)
	}
}

const (
	RegisterProc0inte1FieldGpio14edgelowShift = 26
	RegisterProc0inte1FieldGpio14edgelowMask  = 0x4000000
)

func (r *RegisterProc0inte1Type) GetGpio14edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte1FieldGpio14edgelowMask) != 0
}

func (r *RegisterProc0inte1Type) SetGpio14edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte1FieldGpio14edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte1FieldGpio14edgelowMask)
	}
}

const (
	RegisterProc0inte1FieldGpio14edgehighShift = 27
	RegisterProc0inte1FieldGpio14edgehighMask  = 0x8000000
)

func (r *RegisterProc0inte1Type) GetGpio14edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte1FieldGpio14edgehighMask) != 0
}

func (r *RegisterProc0inte1Type) SetGpio14edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte1FieldGpio14edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte1FieldGpio14edgehighMask)
	}
}

const (
	RegisterProc0inte1FieldGpio15levellowShift = 28
	RegisterProc0inte1FieldGpio15levellowMask  = 0x10000000
)

func (r *RegisterProc0inte1Type) GetGpio15levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte1FieldGpio15levellowMask) != 0
}

func (r *RegisterProc0inte1Type) SetGpio15levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte1FieldGpio15levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte1FieldGpio15levellowMask)
	}
}

const (
	RegisterProc0inte1FieldGpio15levelhighShift = 29
	RegisterProc0inte1FieldGpio15levelhighMask  = 0x20000000
)

func (r *RegisterProc0inte1Type) GetGpio15levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte1FieldGpio15levelhighMask) != 0
}

func (r *RegisterProc0inte1Type) SetGpio15levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte1FieldGpio15levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte1FieldGpio15levelhighMask)
	}
}

const (
	RegisterProc0inte1FieldGpio15edgelowShift = 30
	RegisterProc0inte1FieldGpio15edgelowMask  = 0x40000000
)

func (r *RegisterProc0inte1Type) GetGpio15edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte1FieldGpio15edgelowMask) != 0
}

func (r *RegisterProc0inte1Type) SetGpio15edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte1FieldGpio15edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte1FieldGpio15edgelowMask)
	}
}

const (
	RegisterProc0inte1FieldGpio15edgehighShift = 31
	RegisterProc0inte1FieldGpio15edgehighMask  = 0x80000000
)

func (r *RegisterProc0inte1Type) GetGpio15edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte1FieldGpio15edgehighMask) != 0
}

func (r *RegisterProc0inte1Type) SetGpio15edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte1FieldGpio15edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte1FieldGpio15edgehighMask)
	}
}

// RegisterProc0inte2Type Interrupt Enable for proc0
type RegisterProc0inte2Type uint32

func (r *RegisterProc0inte2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProc0inte2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProc0inte2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProc0inte2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProc0inte2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProc0inte2FieldGpio16levellowShift = 0
	RegisterProc0inte2FieldGpio16levellowMask  = 0x1
)

func (r *RegisterProc0inte2Type) GetGpio16levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte2FieldGpio16levellowMask) != 0
}

func (r *RegisterProc0inte2Type) SetGpio16levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte2FieldGpio16levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte2FieldGpio16levellowMask)
	}
}

const (
	RegisterProc0inte2FieldGpio16levelhighShift = 1
	RegisterProc0inte2FieldGpio16levelhighMask  = 0x2
)

func (r *RegisterProc0inte2Type) GetGpio16levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte2FieldGpio16levelhighMask) != 0
}

func (r *RegisterProc0inte2Type) SetGpio16levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte2FieldGpio16levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte2FieldGpio16levelhighMask)
	}
}

const (
	RegisterProc0inte2FieldGpio16edgelowShift = 2
	RegisterProc0inte2FieldGpio16edgelowMask  = 0x4
)

func (r *RegisterProc0inte2Type) GetGpio16edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte2FieldGpio16edgelowMask) != 0
}

func (r *RegisterProc0inte2Type) SetGpio16edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte2FieldGpio16edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte2FieldGpio16edgelowMask)
	}
}

const (
	RegisterProc0inte2FieldGpio16edgehighShift = 3
	RegisterProc0inte2FieldGpio16edgehighMask  = 0x8
)

func (r *RegisterProc0inte2Type) GetGpio16edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte2FieldGpio16edgehighMask) != 0
}

func (r *RegisterProc0inte2Type) SetGpio16edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte2FieldGpio16edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte2FieldGpio16edgehighMask)
	}
}

const (
	RegisterProc0inte2FieldGpio17levellowShift = 4
	RegisterProc0inte2FieldGpio17levellowMask  = 0x10
)

func (r *RegisterProc0inte2Type) GetGpio17levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte2FieldGpio17levellowMask) != 0
}

func (r *RegisterProc0inte2Type) SetGpio17levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte2FieldGpio17levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte2FieldGpio17levellowMask)
	}
}

const (
	RegisterProc0inte2FieldGpio17levelhighShift = 5
	RegisterProc0inte2FieldGpio17levelhighMask  = 0x20
)

func (r *RegisterProc0inte2Type) GetGpio17levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte2FieldGpio17levelhighMask) != 0
}

func (r *RegisterProc0inte2Type) SetGpio17levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte2FieldGpio17levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte2FieldGpio17levelhighMask)
	}
}

const (
	RegisterProc0inte2FieldGpio17edgelowShift = 6
	RegisterProc0inte2FieldGpio17edgelowMask  = 0x40
)

func (r *RegisterProc0inte2Type) GetGpio17edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte2FieldGpio17edgelowMask) != 0
}

func (r *RegisterProc0inte2Type) SetGpio17edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte2FieldGpio17edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte2FieldGpio17edgelowMask)
	}
}

const (
	RegisterProc0inte2FieldGpio17edgehighShift = 7
	RegisterProc0inte2FieldGpio17edgehighMask  = 0x80
)

func (r *RegisterProc0inte2Type) GetGpio17edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte2FieldGpio17edgehighMask) != 0
}

func (r *RegisterProc0inte2Type) SetGpio17edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte2FieldGpio17edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte2FieldGpio17edgehighMask)
	}
}

const (
	RegisterProc0inte2FieldGpio18levellowShift = 8
	RegisterProc0inte2FieldGpio18levellowMask  = 0x100
)

func (r *RegisterProc0inte2Type) GetGpio18levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte2FieldGpio18levellowMask) != 0
}

func (r *RegisterProc0inte2Type) SetGpio18levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte2FieldGpio18levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte2FieldGpio18levellowMask)
	}
}

const (
	RegisterProc0inte2FieldGpio18levelhighShift = 9
	RegisterProc0inte2FieldGpio18levelhighMask  = 0x200
)

func (r *RegisterProc0inte2Type) GetGpio18levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte2FieldGpio18levelhighMask) != 0
}

func (r *RegisterProc0inte2Type) SetGpio18levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte2FieldGpio18levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte2FieldGpio18levelhighMask)
	}
}

const (
	RegisterProc0inte2FieldGpio18edgelowShift = 10
	RegisterProc0inte2FieldGpio18edgelowMask  = 0x400
)

func (r *RegisterProc0inte2Type) GetGpio18edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte2FieldGpio18edgelowMask) != 0
}

func (r *RegisterProc0inte2Type) SetGpio18edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte2FieldGpio18edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte2FieldGpio18edgelowMask)
	}
}

const (
	RegisterProc0inte2FieldGpio18edgehighShift = 11
	RegisterProc0inte2FieldGpio18edgehighMask  = 0x800
)

func (r *RegisterProc0inte2Type) GetGpio18edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte2FieldGpio18edgehighMask) != 0
}

func (r *RegisterProc0inte2Type) SetGpio18edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte2FieldGpio18edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte2FieldGpio18edgehighMask)
	}
}

const (
	RegisterProc0inte2FieldGpio19levellowShift = 12
	RegisterProc0inte2FieldGpio19levellowMask  = 0x1000
)

func (r *RegisterProc0inte2Type) GetGpio19levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte2FieldGpio19levellowMask) != 0
}

func (r *RegisterProc0inte2Type) SetGpio19levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte2FieldGpio19levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte2FieldGpio19levellowMask)
	}
}

const (
	RegisterProc0inte2FieldGpio19levelhighShift = 13
	RegisterProc0inte2FieldGpio19levelhighMask  = 0x2000
)

func (r *RegisterProc0inte2Type) GetGpio19levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte2FieldGpio19levelhighMask) != 0
}

func (r *RegisterProc0inte2Type) SetGpio19levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte2FieldGpio19levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte2FieldGpio19levelhighMask)
	}
}

const (
	RegisterProc0inte2FieldGpio19edgelowShift = 14
	RegisterProc0inte2FieldGpio19edgelowMask  = 0x4000
)

func (r *RegisterProc0inte2Type) GetGpio19edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte2FieldGpio19edgelowMask) != 0
}

func (r *RegisterProc0inte2Type) SetGpio19edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte2FieldGpio19edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte2FieldGpio19edgelowMask)
	}
}

const (
	RegisterProc0inte2FieldGpio19edgehighShift = 15
	RegisterProc0inte2FieldGpio19edgehighMask  = 0x8000
)

func (r *RegisterProc0inte2Type) GetGpio19edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte2FieldGpio19edgehighMask) != 0
}

func (r *RegisterProc0inte2Type) SetGpio19edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte2FieldGpio19edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte2FieldGpio19edgehighMask)
	}
}

const (
	RegisterProc0inte2FieldGpio20levellowShift = 16
	RegisterProc0inte2FieldGpio20levellowMask  = 0x10000
)

func (r *RegisterProc0inte2Type) GetGpio20levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte2FieldGpio20levellowMask) != 0
}

func (r *RegisterProc0inte2Type) SetGpio20levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte2FieldGpio20levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte2FieldGpio20levellowMask)
	}
}

const (
	RegisterProc0inte2FieldGpio20levelhighShift = 17
	RegisterProc0inte2FieldGpio20levelhighMask  = 0x20000
)

func (r *RegisterProc0inte2Type) GetGpio20levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte2FieldGpio20levelhighMask) != 0
}

func (r *RegisterProc0inte2Type) SetGpio20levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte2FieldGpio20levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte2FieldGpio20levelhighMask)
	}
}

const (
	RegisterProc0inte2FieldGpio20edgelowShift = 18
	RegisterProc0inte2FieldGpio20edgelowMask  = 0x40000
)

func (r *RegisterProc0inte2Type) GetGpio20edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte2FieldGpio20edgelowMask) != 0
}

func (r *RegisterProc0inte2Type) SetGpio20edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte2FieldGpio20edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte2FieldGpio20edgelowMask)
	}
}

const (
	RegisterProc0inte2FieldGpio20edgehighShift = 19
	RegisterProc0inte2FieldGpio20edgehighMask  = 0x80000
)

func (r *RegisterProc0inte2Type) GetGpio20edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte2FieldGpio20edgehighMask) != 0
}

func (r *RegisterProc0inte2Type) SetGpio20edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte2FieldGpio20edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte2FieldGpio20edgehighMask)
	}
}

const (
	RegisterProc0inte2FieldGpio21levellowShift = 20
	RegisterProc0inte2FieldGpio21levellowMask  = 0x100000
)

func (r *RegisterProc0inte2Type) GetGpio21levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte2FieldGpio21levellowMask) != 0
}

func (r *RegisterProc0inte2Type) SetGpio21levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte2FieldGpio21levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte2FieldGpio21levellowMask)
	}
}

const (
	RegisterProc0inte2FieldGpio21levelhighShift = 21
	RegisterProc0inte2FieldGpio21levelhighMask  = 0x200000
)

func (r *RegisterProc0inte2Type) GetGpio21levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte2FieldGpio21levelhighMask) != 0
}

func (r *RegisterProc0inte2Type) SetGpio21levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte2FieldGpio21levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte2FieldGpio21levelhighMask)
	}
}

const (
	RegisterProc0inte2FieldGpio21edgelowShift = 22
	RegisterProc0inte2FieldGpio21edgelowMask  = 0x400000
)

func (r *RegisterProc0inte2Type) GetGpio21edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte2FieldGpio21edgelowMask) != 0
}

func (r *RegisterProc0inte2Type) SetGpio21edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte2FieldGpio21edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte2FieldGpio21edgelowMask)
	}
}

const (
	RegisterProc0inte2FieldGpio21edgehighShift = 23
	RegisterProc0inte2FieldGpio21edgehighMask  = 0x800000
)

func (r *RegisterProc0inte2Type) GetGpio21edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte2FieldGpio21edgehighMask) != 0
}

func (r *RegisterProc0inte2Type) SetGpio21edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte2FieldGpio21edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte2FieldGpio21edgehighMask)
	}
}

const (
	RegisterProc0inte2FieldGpio22levellowShift = 24
	RegisterProc0inte2FieldGpio22levellowMask  = 0x1000000
)

func (r *RegisterProc0inte2Type) GetGpio22levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte2FieldGpio22levellowMask) != 0
}

func (r *RegisterProc0inte2Type) SetGpio22levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte2FieldGpio22levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte2FieldGpio22levellowMask)
	}
}

const (
	RegisterProc0inte2FieldGpio22levelhighShift = 25
	RegisterProc0inte2FieldGpio22levelhighMask  = 0x2000000
)

func (r *RegisterProc0inte2Type) GetGpio22levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte2FieldGpio22levelhighMask) != 0
}

func (r *RegisterProc0inte2Type) SetGpio22levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte2FieldGpio22levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte2FieldGpio22levelhighMask)
	}
}

const (
	RegisterProc0inte2FieldGpio22edgelowShift = 26
	RegisterProc0inte2FieldGpio22edgelowMask  = 0x4000000
)

func (r *RegisterProc0inte2Type) GetGpio22edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte2FieldGpio22edgelowMask) != 0
}

func (r *RegisterProc0inte2Type) SetGpio22edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte2FieldGpio22edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte2FieldGpio22edgelowMask)
	}
}

const (
	RegisterProc0inte2FieldGpio22edgehighShift = 27
	RegisterProc0inte2FieldGpio22edgehighMask  = 0x8000000
)

func (r *RegisterProc0inte2Type) GetGpio22edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte2FieldGpio22edgehighMask) != 0
}

func (r *RegisterProc0inte2Type) SetGpio22edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte2FieldGpio22edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte2FieldGpio22edgehighMask)
	}
}

const (
	RegisterProc0inte2FieldGpio23levellowShift = 28
	RegisterProc0inte2FieldGpio23levellowMask  = 0x10000000
)

func (r *RegisterProc0inte2Type) GetGpio23levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte2FieldGpio23levellowMask) != 0
}

func (r *RegisterProc0inte2Type) SetGpio23levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte2FieldGpio23levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte2FieldGpio23levellowMask)
	}
}

const (
	RegisterProc0inte2FieldGpio23levelhighShift = 29
	RegisterProc0inte2FieldGpio23levelhighMask  = 0x20000000
)

func (r *RegisterProc0inte2Type) GetGpio23levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte2FieldGpio23levelhighMask) != 0
}

func (r *RegisterProc0inte2Type) SetGpio23levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte2FieldGpio23levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte2FieldGpio23levelhighMask)
	}
}

const (
	RegisterProc0inte2FieldGpio23edgelowShift = 30
	RegisterProc0inte2FieldGpio23edgelowMask  = 0x40000000
)

func (r *RegisterProc0inte2Type) GetGpio23edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte2FieldGpio23edgelowMask) != 0
}

func (r *RegisterProc0inte2Type) SetGpio23edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte2FieldGpio23edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte2FieldGpio23edgelowMask)
	}
}

const (
	RegisterProc0inte2FieldGpio23edgehighShift = 31
	RegisterProc0inte2FieldGpio23edgehighMask  = 0x80000000
)

func (r *RegisterProc0inte2Type) GetGpio23edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte2FieldGpio23edgehighMask) != 0
}

func (r *RegisterProc0inte2Type) SetGpio23edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte2FieldGpio23edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte2FieldGpio23edgehighMask)
	}
}

// RegisterProc0inte3Type Interrupt Enable for proc0
type RegisterProc0inte3Type uint32

func (r *RegisterProc0inte3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProc0inte3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProc0inte3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProc0inte3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProc0inte3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProc0inte3FieldGpio24levellowShift = 0
	RegisterProc0inte3FieldGpio24levellowMask  = 0x1
)

func (r *RegisterProc0inte3Type) GetGpio24levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte3FieldGpio24levellowMask) != 0
}

func (r *RegisterProc0inte3Type) SetGpio24levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte3FieldGpio24levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte3FieldGpio24levellowMask)
	}
}

const (
	RegisterProc0inte3FieldGpio24levelhighShift = 1
	RegisterProc0inte3FieldGpio24levelhighMask  = 0x2
)

func (r *RegisterProc0inte3Type) GetGpio24levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte3FieldGpio24levelhighMask) != 0
}

func (r *RegisterProc0inte3Type) SetGpio24levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte3FieldGpio24levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte3FieldGpio24levelhighMask)
	}
}

const (
	RegisterProc0inte3FieldGpio24edgelowShift = 2
	RegisterProc0inte3FieldGpio24edgelowMask  = 0x4
)

func (r *RegisterProc0inte3Type) GetGpio24edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte3FieldGpio24edgelowMask) != 0
}

func (r *RegisterProc0inte3Type) SetGpio24edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte3FieldGpio24edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte3FieldGpio24edgelowMask)
	}
}

const (
	RegisterProc0inte3FieldGpio24edgehighShift = 3
	RegisterProc0inte3FieldGpio24edgehighMask  = 0x8
)

func (r *RegisterProc0inte3Type) GetGpio24edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte3FieldGpio24edgehighMask) != 0
}

func (r *RegisterProc0inte3Type) SetGpio24edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte3FieldGpio24edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte3FieldGpio24edgehighMask)
	}
}

const (
	RegisterProc0inte3FieldGpio25levellowShift = 4
	RegisterProc0inte3FieldGpio25levellowMask  = 0x10
)

func (r *RegisterProc0inte3Type) GetGpio25levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte3FieldGpio25levellowMask) != 0
}

func (r *RegisterProc0inte3Type) SetGpio25levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte3FieldGpio25levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte3FieldGpio25levellowMask)
	}
}

const (
	RegisterProc0inte3FieldGpio25levelhighShift = 5
	RegisterProc0inte3FieldGpio25levelhighMask  = 0x20
)

func (r *RegisterProc0inte3Type) GetGpio25levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte3FieldGpio25levelhighMask) != 0
}

func (r *RegisterProc0inte3Type) SetGpio25levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte3FieldGpio25levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte3FieldGpio25levelhighMask)
	}
}

const (
	RegisterProc0inte3FieldGpio25edgelowShift = 6
	RegisterProc0inte3FieldGpio25edgelowMask  = 0x40
)

func (r *RegisterProc0inte3Type) GetGpio25edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte3FieldGpio25edgelowMask) != 0
}

func (r *RegisterProc0inte3Type) SetGpio25edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte3FieldGpio25edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte3FieldGpio25edgelowMask)
	}
}

const (
	RegisterProc0inte3FieldGpio25edgehighShift = 7
	RegisterProc0inte3FieldGpio25edgehighMask  = 0x80
)

func (r *RegisterProc0inte3Type) GetGpio25edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte3FieldGpio25edgehighMask) != 0
}

func (r *RegisterProc0inte3Type) SetGpio25edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte3FieldGpio25edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte3FieldGpio25edgehighMask)
	}
}

const (
	RegisterProc0inte3FieldGpio26levellowShift = 8
	RegisterProc0inte3FieldGpio26levellowMask  = 0x100
)

func (r *RegisterProc0inte3Type) GetGpio26levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte3FieldGpio26levellowMask) != 0
}

func (r *RegisterProc0inte3Type) SetGpio26levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte3FieldGpio26levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte3FieldGpio26levellowMask)
	}
}

const (
	RegisterProc0inte3FieldGpio26levelhighShift = 9
	RegisterProc0inte3FieldGpio26levelhighMask  = 0x200
)

func (r *RegisterProc0inte3Type) GetGpio26levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte3FieldGpio26levelhighMask) != 0
}

func (r *RegisterProc0inte3Type) SetGpio26levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte3FieldGpio26levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte3FieldGpio26levelhighMask)
	}
}

const (
	RegisterProc0inte3FieldGpio26edgelowShift = 10
	RegisterProc0inte3FieldGpio26edgelowMask  = 0x400
)

func (r *RegisterProc0inte3Type) GetGpio26edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte3FieldGpio26edgelowMask) != 0
}

func (r *RegisterProc0inte3Type) SetGpio26edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte3FieldGpio26edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte3FieldGpio26edgelowMask)
	}
}

const (
	RegisterProc0inte3FieldGpio26edgehighShift = 11
	RegisterProc0inte3FieldGpio26edgehighMask  = 0x800
)

func (r *RegisterProc0inte3Type) GetGpio26edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte3FieldGpio26edgehighMask) != 0
}

func (r *RegisterProc0inte3Type) SetGpio26edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte3FieldGpio26edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte3FieldGpio26edgehighMask)
	}
}

const (
	RegisterProc0inte3FieldGpio27levellowShift = 12
	RegisterProc0inte3FieldGpio27levellowMask  = 0x1000
)

func (r *RegisterProc0inte3Type) GetGpio27levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte3FieldGpio27levellowMask) != 0
}

func (r *RegisterProc0inte3Type) SetGpio27levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte3FieldGpio27levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte3FieldGpio27levellowMask)
	}
}

const (
	RegisterProc0inte3FieldGpio27levelhighShift = 13
	RegisterProc0inte3FieldGpio27levelhighMask  = 0x2000
)

func (r *RegisterProc0inte3Type) GetGpio27levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte3FieldGpio27levelhighMask) != 0
}

func (r *RegisterProc0inte3Type) SetGpio27levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte3FieldGpio27levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte3FieldGpio27levelhighMask)
	}
}

const (
	RegisterProc0inte3FieldGpio27edgelowShift = 14
	RegisterProc0inte3FieldGpio27edgelowMask  = 0x4000
)

func (r *RegisterProc0inte3Type) GetGpio27edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte3FieldGpio27edgelowMask) != 0
}

func (r *RegisterProc0inte3Type) SetGpio27edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte3FieldGpio27edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte3FieldGpio27edgelowMask)
	}
}

const (
	RegisterProc0inte3FieldGpio27edgehighShift = 15
	RegisterProc0inte3FieldGpio27edgehighMask  = 0x8000
)

func (r *RegisterProc0inte3Type) GetGpio27edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte3FieldGpio27edgehighMask) != 0
}

func (r *RegisterProc0inte3Type) SetGpio27edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte3FieldGpio27edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte3FieldGpio27edgehighMask)
	}
}

const (
	RegisterProc0inte3FieldGpio28levellowShift = 16
	RegisterProc0inte3FieldGpio28levellowMask  = 0x10000
)

func (r *RegisterProc0inte3Type) GetGpio28levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte3FieldGpio28levellowMask) != 0
}

func (r *RegisterProc0inte3Type) SetGpio28levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte3FieldGpio28levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte3FieldGpio28levellowMask)
	}
}

const (
	RegisterProc0inte3FieldGpio28levelhighShift = 17
	RegisterProc0inte3FieldGpio28levelhighMask  = 0x20000
)

func (r *RegisterProc0inte3Type) GetGpio28levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte3FieldGpio28levelhighMask) != 0
}

func (r *RegisterProc0inte3Type) SetGpio28levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte3FieldGpio28levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte3FieldGpio28levelhighMask)
	}
}

const (
	RegisterProc0inte3FieldGpio28edgelowShift = 18
	RegisterProc0inte3FieldGpio28edgelowMask  = 0x40000
)

func (r *RegisterProc0inte3Type) GetGpio28edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte3FieldGpio28edgelowMask) != 0
}

func (r *RegisterProc0inte3Type) SetGpio28edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte3FieldGpio28edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte3FieldGpio28edgelowMask)
	}
}

const (
	RegisterProc0inte3FieldGpio28edgehighShift = 19
	RegisterProc0inte3FieldGpio28edgehighMask  = 0x80000
)

func (r *RegisterProc0inte3Type) GetGpio28edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte3FieldGpio28edgehighMask) != 0
}

func (r *RegisterProc0inte3Type) SetGpio28edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte3FieldGpio28edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte3FieldGpio28edgehighMask)
	}
}

const (
	RegisterProc0inte3FieldGpio29levellowShift = 20
	RegisterProc0inte3FieldGpio29levellowMask  = 0x100000
)

func (r *RegisterProc0inte3Type) GetGpio29levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte3FieldGpio29levellowMask) != 0
}

func (r *RegisterProc0inte3Type) SetGpio29levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte3FieldGpio29levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte3FieldGpio29levellowMask)
	}
}

const (
	RegisterProc0inte3FieldGpio29levelhighShift = 21
	RegisterProc0inte3FieldGpio29levelhighMask  = 0x200000
)

func (r *RegisterProc0inte3Type) GetGpio29levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte3FieldGpio29levelhighMask) != 0
}

func (r *RegisterProc0inte3Type) SetGpio29levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte3FieldGpio29levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte3FieldGpio29levelhighMask)
	}
}

const (
	RegisterProc0inte3FieldGpio29edgelowShift = 22
	RegisterProc0inte3FieldGpio29edgelowMask  = 0x400000
)

func (r *RegisterProc0inte3Type) GetGpio29edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte3FieldGpio29edgelowMask) != 0
}

func (r *RegisterProc0inte3Type) SetGpio29edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte3FieldGpio29edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte3FieldGpio29edgelowMask)
	}
}

const (
	RegisterProc0inte3FieldGpio29edgehighShift = 23
	RegisterProc0inte3FieldGpio29edgehighMask  = 0x800000
)

func (r *RegisterProc0inte3Type) GetGpio29edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0inte3FieldGpio29edgehighMask) != 0
}

func (r *RegisterProc0inte3Type) SetGpio29edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0inte3FieldGpio29edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0inte3FieldGpio29edgehighMask)
	}
}

// RegisterProc0intf0Type Interrupt Force for proc0
type RegisterProc0intf0Type uint32

func (r *RegisterProc0intf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProc0intf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProc0intf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProc0intf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProc0intf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProc0intf0FieldGpio0levellowShift = 0
	RegisterProc0intf0FieldGpio0levellowMask  = 0x1
)

func (r *RegisterProc0intf0Type) GetGpio0levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf0FieldGpio0levellowMask) != 0
}

func (r *RegisterProc0intf0Type) SetGpio0levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf0FieldGpio0levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf0FieldGpio0levellowMask)
	}
}

const (
	RegisterProc0intf0FieldGpio0levelhighShift = 1
	RegisterProc0intf0FieldGpio0levelhighMask  = 0x2
)

func (r *RegisterProc0intf0Type) GetGpio0levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf0FieldGpio0levelhighMask) != 0
}

func (r *RegisterProc0intf0Type) SetGpio0levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf0FieldGpio0levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf0FieldGpio0levelhighMask)
	}
}

const (
	RegisterProc0intf0FieldGpio0edgelowShift = 2
	RegisterProc0intf0FieldGpio0edgelowMask  = 0x4
)

func (r *RegisterProc0intf0Type) GetGpio0edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf0FieldGpio0edgelowMask) != 0
}

func (r *RegisterProc0intf0Type) SetGpio0edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf0FieldGpio0edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf0FieldGpio0edgelowMask)
	}
}

const (
	RegisterProc0intf0FieldGpio0edgehighShift = 3
	RegisterProc0intf0FieldGpio0edgehighMask  = 0x8
)

func (r *RegisterProc0intf0Type) GetGpio0edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf0FieldGpio0edgehighMask) != 0
}

func (r *RegisterProc0intf0Type) SetGpio0edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf0FieldGpio0edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf0FieldGpio0edgehighMask)
	}
}

const (
	RegisterProc0intf0FieldGpio1levellowShift = 4
	RegisterProc0intf0FieldGpio1levellowMask  = 0x10
)

func (r *RegisterProc0intf0Type) GetGpio1levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf0FieldGpio1levellowMask) != 0
}

func (r *RegisterProc0intf0Type) SetGpio1levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf0FieldGpio1levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf0FieldGpio1levellowMask)
	}
}

const (
	RegisterProc0intf0FieldGpio1levelhighShift = 5
	RegisterProc0intf0FieldGpio1levelhighMask  = 0x20
)

func (r *RegisterProc0intf0Type) GetGpio1levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf0FieldGpio1levelhighMask) != 0
}

func (r *RegisterProc0intf0Type) SetGpio1levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf0FieldGpio1levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf0FieldGpio1levelhighMask)
	}
}

const (
	RegisterProc0intf0FieldGpio1edgelowShift = 6
	RegisterProc0intf0FieldGpio1edgelowMask  = 0x40
)

func (r *RegisterProc0intf0Type) GetGpio1edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf0FieldGpio1edgelowMask) != 0
}

func (r *RegisterProc0intf0Type) SetGpio1edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf0FieldGpio1edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf0FieldGpio1edgelowMask)
	}
}

const (
	RegisterProc0intf0FieldGpio1edgehighShift = 7
	RegisterProc0intf0FieldGpio1edgehighMask  = 0x80
)

func (r *RegisterProc0intf0Type) GetGpio1edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf0FieldGpio1edgehighMask) != 0
}

func (r *RegisterProc0intf0Type) SetGpio1edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf0FieldGpio1edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf0FieldGpio1edgehighMask)
	}
}

const (
	RegisterProc0intf0FieldGpio2levellowShift = 8
	RegisterProc0intf0FieldGpio2levellowMask  = 0x100
)

func (r *RegisterProc0intf0Type) GetGpio2levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf0FieldGpio2levellowMask) != 0
}

func (r *RegisterProc0intf0Type) SetGpio2levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf0FieldGpio2levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf0FieldGpio2levellowMask)
	}
}

const (
	RegisterProc0intf0FieldGpio2levelhighShift = 9
	RegisterProc0intf0FieldGpio2levelhighMask  = 0x200
)

func (r *RegisterProc0intf0Type) GetGpio2levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf0FieldGpio2levelhighMask) != 0
}

func (r *RegisterProc0intf0Type) SetGpio2levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf0FieldGpio2levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf0FieldGpio2levelhighMask)
	}
}

const (
	RegisterProc0intf0FieldGpio2edgelowShift = 10
	RegisterProc0intf0FieldGpio2edgelowMask  = 0x400
)

func (r *RegisterProc0intf0Type) GetGpio2edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf0FieldGpio2edgelowMask) != 0
}

func (r *RegisterProc0intf0Type) SetGpio2edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf0FieldGpio2edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf0FieldGpio2edgelowMask)
	}
}

const (
	RegisterProc0intf0FieldGpio2edgehighShift = 11
	RegisterProc0intf0FieldGpio2edgehighMask  = 0x800
)

func (r *RegisterProc0intf0Type) GetGpio2edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf0FieldGpio2edgehighMask) != 0
}

func (r *RegisterProc0intf0Type) SetGpio2edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf0FieldGpio2edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf0FieldGpio2edgehighMask)
	}
}

const (
	RegisterProc0intf0FieldGpio3levellowShift = 12
	RegisterProc0intf0FieldGpio3levellowMask  = 0x1000
)

func (r *RegisterProc0intf0Type) GetGpio3levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf0FieldGpio3levellowMask) != 0
}

func (r *RegisterProc0intf0Type) SetGpio3levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf0FieldGpio3levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf0FieldGpio3levellowMask)
	}
}

const (
	RegisterProc0intf0FieldGpio3levelhighShift = 13
	RegisterProc0intf0FieldGpio3levelhighMask  = 0x2000
)

func (r *RegisterProc0intf0Type) GetGpio3levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf0FieldGpio3levelhighMask) != 0
}

func (r *RegisterProc0intf0Type) SetGpio3levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf0FieldGpio3levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf0FieldGpio3levelhighMask)
	}
}

const (
	RegisterProc0intf0FieldGpio3edgelowShift = 14
	RegisterProc0intf0FieldGpio3edgelowMask  = 0x4000
)

func (r *RegisterProc0intf0Type) GetGpio3edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf0FieldGpio3edgelowMask) != 0
}

func (r *RegisterProc0intf0Type) SetGpio3edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf0FieldGpio3edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf0FieldGpio3edgelowMask)
	}
}

const (
	RegisterProc0intf0FieldGpio3edgehighShift = 15
	RegisterProc0intf0FieldGpio3edgehighMask  = 0x8000
)

func (r *RegisterProc0intf0Type) GetGpio3edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf0FieldGpio3edgehighMask) != 0
}

func (r *RegisterProc0intf0Type) SetGpio3edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf0FieldGpio3edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf0FieldGpio3edgehighMask)
	}
}

const (
	RegisterProc0intf0FieldGpio4levellowShift = 16
	RegisterProc0intf0FieldGpio4levellowMask  = 0x10000
)

func (r *RegisterProc0intf0Type) GetGpio4levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf0FieldGpio4levellowMask) != 0
}

func (r *RegisterProc0intf0Type) SetGpio4levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf0FieldGpio4levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf0FieldGpio4levellowMask)
	}
}

const (
	RegisterProc0intf0FieldGpio4levelhighShift = 17
	RegisterProc0intf0FieldGpio4levelhighMask  = 0x20000
)

func (r *RegisterProc0intf0Type) GetGpio4levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf0FieldGpio4levelhighMask) != 0
}

func (r *RegisterProc0intf0Type) SetGpio4levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf0FieldGpio4levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf0FieldGpio4levelhighMask)
	}
}

const (
	RegisterProc0intf0FieldGpio4edgelowShift = 18
	RegisterProc0intf0FieldGpio4edgelowMask  = 0x40000
)

func (r *RegisterProc0intf0Type) GetGpio4edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf0FieldGpio4edgelowMask) != 0
}

func (r *RegisterProc0intf0Type) SetGpio4edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf0FieldGpio4edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf0FieldGpio4edgelowMask)
	}
}

const (
	RegisterProc0intf0FieldGpio4edgehighShift = 19
	RegisterProc0intf0FieldGpio4edgehighMask  = 0x80000
)

func (r *RegisterProc0intf0Type) GetGpio4edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf0FieldGpio4edgehighMask) != 0
}

func (r *RegisterProc0intf0Type) SetGpio4edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf0FieldGpio4edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf0FieldGpio4edgehighMask)
	}
}

const (
	RegisterProc0intf0FieldGpio5levellowShift = 20
	RegisterProc0intf0FieldGpio5levellowMask  = 0x100000
)

func (r *RegisterProc0intf0Type) GetGpio5levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf0FieldGpio5levellowMask) != 0
}

func (r *RegisterProc0intf0Type) SetGpio5levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf0FieldGpio5levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf0FieldGpio5levellowMask)
	}
}

const (
	RegisterProc0intf0FieldGpio5levelhighShift = 21
	RegisterProc0intf0FieldGpio5levelhighMask  = 0x200000
)

func (r *RegisterProc0intf0Type) GetGpio5levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf0FieldGpio5levelhighMask) != 0
}

func (r *RegisterProc0intf0Type) SetGpio5levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf0FieldGpio5levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf0FieldGpio5levelhighMask)
	}
}

const (
	RegisterProc0intf0FieldGpio5edgelowShift = 22
	RegisterProc0intf0FieldGpio5edgelowMask  = 0x400000
)

func (r *RegisterProc0intf0Type) GetGpio5edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf0FieldGpio5edgelowMask) != 0
}

func (r *RegisterProc0intf0Type) SetGpio5edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf0FieldGpio5edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf0FieldGpio5edgelowMask)
	}
}

const (
	RegisterProc0intf0FieldGpio5edgehighShift = 23
	RegisterProc0intf0FieldGpio5edgehighMask  = 0x800000
)

func (r *RegisterProc0intf0Type) GetGpio5edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf0FieldGpio5edgehighMask) != 0
}

func (r *RegisterProc0intf0Type) SetGpio5edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf0FieldGpio5edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf0FieldGpio5edgehighMask)
	}
}

const (
	RegisterProc0intf0FieldGpio6levellowShift = 24
	RegisterProc0intf0FieldGpio6levellowMask  = 0x1000000
)

func (r *RegisterProc0intf0Type) GetGpio6levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf0FieldGpio6levellowMask) != 0
}

func (r *RegisterProc0intf0Type) SetGpio6levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf0FieldGpio6levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf0FieldGpio6levellowMask)
	}
}

const (
	RegisterProc0intf0FieldGpio6levelhighShift = 25
	RegisterProc0intf0FieldGpio6levelhighMask  = 0x2000000
)

func (r *RegisterProc0intf0Type) GetGpio6levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf0FieldGpio6levelhighMask) != 0
}

func (r *RegisterProc0intf0Type) SetGpio6levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf0FieldGpio6levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf0FieldGpio6levelhighMask)
	}
}

const (
	RegisterProc0intf0FieldGpio6edgelowShift = 26
	RegisterProc0intf0FieldGpio6edgelowMask  = 0x4000000
)

func (r *RegisterProc0intf0Type) GetGpio6edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf0FieldGpio6edgelowMask) != 0
}

func (r *RegisterProc0intf0Type) SetGpio6edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf0FieldGpio6edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf0FieldGpio6edgelowMask)
	}
}

const (
	RegisterProc0intf0FieldGpio6edgehighShift = 27
	RegisterProc0intf0FieldGpio6edgehighMask  = 0x8000000
)

func (r *RegisterProc0intf0Type) GetGpio6edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf0FieldGpio6edgehighMask) != 0
}

func (r *RegisterProc0intf0Type) SetGpio6edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf0FieldGpio6edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf0FieldGpio6edgehighMask)
	}
}

const (
	RegisterProc0intf0FieldGpio7levellowShift = 28
	RegisterProc0intf0FieldGpio7levellowMask  = 0x10000000
)

func (r *RegisterProc0intf0Type) GetGpio7levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf0FieldGpio7levellowMask) != 0
}

func (r *RegisterProc0intf0Type) SetGpio7levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf0FieldGpio7levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf0FieldGpio7levellowMask)
	}
}

const (
	RegisterProc0intf0FieldGpio7levelhighShift = 29
	RegisterProc0intf0FieldGpio7levelhighMask  = 0x20000000
)

func (r *RegisterProc0intf0Type) GetGpio7levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf0FieldGpio7levelhighMask) != 0
}

func (r *RegisterProc0intf0Type) SetGpio7levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf0FieldGpio7levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf0FieldGpio7levelhighMask)
	}
}

const (
	RegisterProc0intf0FieldGpio7edgelowShift = 30
	RegisterProc0intf0FieldGpio7edgelowMask  = 0x40000000
)

func (r *RegisterProc0intf0Type) GetGpio7edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf0FieldGpio7edgelowMask) != 0
}

func (r *RegisterProc0intf0Type) SetGpio7edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf0FieldGpio7edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf0FieldGpio7edgelowMask)
	}
}

const (
	RegisterProc0intf0FieldGpio7edgehighShift = 31
	RegisterProc0intf0FieldGpio7edgehighMask  = 0x80000000
)

func (r *RegisterProc0intf0Type) GetGpio7edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf0FieldGpio7edgehighMask) != 0
}

func (r *RegisterProc0intf0Type) SetGpio7edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf0FieldGpio7edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf0FieldGpio7edgehighMask)
	}
}

// RegisterProc0intf1Type Interrupt Force for proc0
type RegisterProc0intf1Type uint32

func (r *RegisterProc0intf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProc0intf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProc0intf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProc0intf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProc0intf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProc0intf1FieldGpio8levellowShift = 0
	RegisterProc0intf1FieldGpio8levellowMask  = 0x1
)

func (r *RegisterProc0intf1Type) GetGpio8levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf1FieldGpio8levellowMask) != 0
}

func (r *RegisterProc0intf1Type) SetGpio8levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf1FieldGpio8levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf1FieldGpio8levellowMask)
	}
}

const (
	RegisterProc0intf1FieldGpio8levelhighShift = 1
	RegisterProc0intf1FieldGpio8levelhighMask  = 0x2
)

func (r *RegisterProc0intf1Type) GetGpio8levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf1FieldGpio8levelhighMask) != 0
}

func (r *RegisterProc0intf1Type) SetGpio8levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf1FieldGpio8levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf1FieldGpio8levelhighMask)
	}
}

const (
	RegisterProc0intf1FieldGpio8edgelowShift = 2
	RegisterProc0intf1FieldGpio8edgelowMask  = 0x4
)

func (r *RegisterProc0intf1Type) GetGpio8edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf1FieldGpio8edgelowMask) != 0
}

func (r *RegisterProc0intf1Type) SetGpio8edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf1FieldGpio8edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf1FieldGpio8edgelowMask)
	}
}

const (
	RegisterProc0intf1FieldGpio8edgehighShift = 3
	RegisterProc0intf1FieldGpio8edgehighMask  = 0x8
)

func (r *RegisterProc0intf1Type) GetGpio8edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf1FieldGpio8edgehighMask) != 0
}

func (r *RegisterProc0intf1Type) SetGpio8edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf1FieldGpio8edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf1FieldGpio8edgehighMask)
	}
}

const (
	RegisterProc0intf1FieldGpio9levellowShift = 4
	RegisterProc0intf1FieldGpio9levellowMask  = 0x10
)

func (r *RegisterProc0intf1Type) GetGpio9levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf1FieldGpio9levellowMask) != 0
}

func (r *RegisterProc0intf1Type) SetGpio9levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf1FieldGpio9levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf1FieldGpio9levellowMask)
	}
}

const (
	RegisterProc0intf1FieldGpio9levelhighShift = 5
	RegisterProc0intf1FieldGpio9levelhighMask  = 0x20
)

func (r *RegisterProc0intf1Type) GetGpio9levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf1FieldGpio9levelhighMask) != 0
}

func (r *RegisterProc0intf1Type) SetGpio9levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf1FieldGpio9levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf1FieldGpio9levelhighMask)
	}
}

const (
	RegisterProc0intf1FieldGpio9edgelowShift = 6
	RegisterProc0intf1FieldGpio9edgelowMask  = 0x40
)

func (r *RegisterProc0intf1Type) GetGpio9edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf1FieldGpio9edgelowMask) != 0
}

func (r *RegisterProc0intf1Type) SetGpio9edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf1FieldGpio9edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf1FieldGpio9edgelowMask)
	}
}

const (
	RegisterProc0intf1FieldGpio9edgehighShift = 7
	RegisterProc0intf1FieldGpio9edgehighMask  = 0x80
)

func (r *RegisterProc0intf1Type) GetGpio9edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf1FieldGpio9edgehighMask) != 0
}

func (r *RegisterProc0intf1Type) SetGpio9edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf1FieldGpio9edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf1FieldGpio9edgehighMask)
	}
}

const (
	RegisterProc0intf1FieldGpio10levellowShift = 8
	RegisterProc0intf1FieldGpio10levellowMask  = 0x100
)

func (r *RegisterProc0intf1Type) GetGpio10levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf1FieldGpio10levellowMask) != 0
}

func (r *RegisterProc0intf1Type) SetGpio10levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf1FieldGpio10levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf1FieldGpio10levellowMask)
	}
}

const (
	RegisterProc0intf1FieldGpio10levelhighShift = 9
	RegisterProc0intf1FieldGpio10levelhighMask  = 0x200
)

func (r *RegisterProc0intf1Type) GetGpio10levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf1FieldGpio10levelhighMask) != 0
}

func (r *RegisterProc0intf1Type) SetGpio10levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf1FieldGpio10levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf1FieldGpio10levelhighMask)
	}
}

const (
	RegisterProc0intf1FieldGpio10edgelowShift = 10
	RegisterProc0intf1FieldGpio10edgelowMask  = 0x400
)

func (r *RegisterProc0intf1Type) GetGpio10edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf1FieldGpio10edgelowMask) != 0
}

func (r *RegisterProc0intf1Type) SetGpio10edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf1FieldGpio10edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf1FieldGpio10edgelowMask)
	}
}

const (
	RegisterProc0intf1FieldGpio10edgehighShift = 11
	RegisterProc0intf1FieldGpio10edgehighMask  = 0x800
)

func (r *RegisterProc0intf1Type) GetGpio10edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf1FieldGpio10edgehighMask) != 0
}

func (r *RegisterProc0intf1Type) SetGpio10edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf1FieldGpio10edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf1FieldGpio10edgehighMask)
	}
}

const (
	RegisterProc0intf1FieldGpio11levellowShift = 12
	RegisterProc0intf1FieldGpio11levellowMask  = 0x1000
)

func (r *RegisterProc0intf1Type) GetGpio11levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf1FieldGpio11levellowMask) != 0
}

func (r *RegisterProc0intf1Type) SetGpio11levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf1FieldGpio11levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf1FieldGpio11levellowMask)
	}
}

const (
	RegisterProc0intf1FieldGpio11levelhighShift = 13
	RegisterProc0intf1FieldGpio11levelhighMask  = 0x2000
)

func (r *RegisterProc0intf1Type) GetGpio11levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf1FieldGpio11levelhighMask) != 0
}

func (r *RegisterProc0intf1Type) SetGpio11levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf1FieldGpio11levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf1FieldGpio11levelhighMask)
	}
}

const (
	RegisterProc0intf1FieldGpio11edgelowShift = 14
	RegisterProc0intf1FieldGpio11edgelowMask  = 0x4000
)

func (r *RegisterProc0intf1Type) GetGpio11edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf1FieldGpio11edgelowMask) != 0
}

func (r *RegisterProc0intf1Type) SetGpio11edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf1FieldGpio11edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf1FieldGpio11edgelowMask)
	}
}

const (
	RegisterProc0intf1FieldGpio11edgehighShift = 15
	RegisterProc0intf1FieldGpio11edgehighMask  = 0x8000
)

func (r *RegisterProc0intf1Type) GetGpio11edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf1FieldGpio11edgehighMask) != 0
}

func (r *RegisterProc0intf1Type) SetGpio11edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf1FieldGpio11edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf1FieldGpio11edgehighMask)
	}
}

const (
	RegisterProc0intf1FieldGpio12levellowShift = 16
	RegisterProc0intf1FieldGpio12levellowMask  = 0x10000
)

func (r *RegisterProc0intf1Type) GetGpio12levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf1FieldGpio12levellowMask) != 0
}

func (r *RegisterProc0intf1Type) SetGpio12levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf1FieldGpio12levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf1FieldGpio12levellowMask)
	}
}

const (
	RegisterProc0intf1FieldGpio12levelhighShift = 17
	RegisterProc0intf1FieldGpio12levelhighMask  = 0x20000
)

func (r *RegisterProc0intf1Type) GetGpio12levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf1FieldGpio12levelhighMask) != 0
}

func (r *RegisterProc0intf1Type) SetGpio12levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf1FieldGpio12levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf1FieldGpio12levelhighMask)
	}
}

const (
	RegisterProc0intf1FieldGpio12edgelowShift = 18
	RegisterProc0intf1FieldGpio12edgelowMask  = 0x40000
)

func (r *RegisterProc0intf1Type) GetGpio12edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf1FieldGpio12edgelowMask) != 0
}

func (r *RegisterProc0intf1Type) SetGpio12edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf1FieldGpio12edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf1FieldGpio12edgelowMask)
	}
}

const (
	RegisterProc0intf1FieldGpio12edgehighShift = 19
	RegisterProc0intf1FieldGpio12edgehighMask  = 0x80000
)

func (r *RegisterProc0intf1Type) GetGpio12edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf1FieldGpio12edgehighMask) != 0
}

func (r *RegisterProc0intf1Type) SetGpio12edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf1FieldGpio12edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf1FieldGpio12edgehighMask)
	}
}

const (
	RegisterProc0intf1FieldGpio13levellowShift = 20
	RegisterProc0intf1FieldGpio13levellowMask  = 0x100000
)

func (r *RegisterProc0intf1Type) GetGpio13levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf1FieldGpio13levellowMask) != 0
}

func (r *RegisterProc0intf1Type) SetGpio13levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf1FieldGpio13levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf1FieldGpio13levellowMask)
	}
}

const (
	RegisterProc0intf1FieldGpio13levelhighShift = 21
	RegisterProc0intf1FieldGpio13levelhighMask  = 0x200000
)

func (r *RegisterProc0intf1Type) GetGpio13levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf1FieldGpio13levelhighMask) != 0
}

func (r *RegisterProc0intf1Type) SetGpio13levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf1FieldGpio13levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf1FieldGpio13levelhighMask)
	}
}

const (
	RegisterProc0intf1FieldGpio13edgelowShift = 22
	RegisterProc0intf1FieldGpio13edgelowMask  = 0x400000
)

func (r *RegisterProc0intf1Type) GetGpio13edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf1FieldGpio13edgelowMask) != 0
}

func (r *RegisterProc0intf1Type) SetGpio13edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf1FieldGpio13edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf1FieldGpio13edgelowMask)
	}
}

const (
	RegisterProc0intf1FieldGpio13edgehighShift = 23
	RegisterProc0intf1FieldGpio13edgehighMask  = 0x800000
)

func (r *RegisterProc0intf1Type) GetGpio13edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf1FieldGpio13edgehighMask) != 0
}

func (r *RegisterProc0intf1Type) SetGpio13edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf1FieldGpio13edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf1FieldGpio13edgehighMask)
	}
}

const (
	RegisterProc0intf1FieldGpio14levellowShift = 24
	RegisterProc0intf1FieldGpio14levellowMask  = 0x1000000
)

func (r *RegisterProc0intf1Type) GetGpio14levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf1FieldGpio14levellowMask) != 0
}

func (r *RegisterProc0intf1Type) SetGpio14levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf1FieldGpio14levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf1FieldGpio14levellowMask)
	}
}

const (
	RegisterProc0intf1FieldGpio14levelhighShift = 25
	RegisterProc0intf1FieldGpio14levelhighMask  = 0x2000000
)

func (r *RegisterProc0intf1Type) GetGpio14levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf1FieldGpio14levelhighMask) != 0
}

func (r *RegisterProc0intf1Type) SetGpio14levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf1FieldGpio14levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf1FieldGpio14levelhighMask)
	}
}

const (
	RegisterProc0intf1FieldGpio14edgelowShift = 26
	RegisterProc0intf1FieldGpio14edgelowMask  = 0x4000000
)

func (r *RegisterProc0intf1Type) GetGpio14edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf1FieldGpio14edgelowMask) != 0
}

func (r *RegisterProc0intf1Type) SetGpio14edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf1FieldGpio14edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf1FieldGpio14edgelowMask)
	}
}

const (
	RegisterProc0intf1FieldGpio14edgehighShift = 27
	RegisterProc0intf1FieldGpio14edgehighMask  = 0x8000000
)

func (r *RegisterProc0intf1Type) GetGpio14edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf1FieldGpio14edgehighMask) != 0
}

func (r *RegisterProc0intf1Type) SetGpio14edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf1FieldGpio14edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf1FieldGpio14edgehighMask)
	}
}

const (
	RegisterProc0intf1FieldGpio15levellowShift = 28
	RegisterProc0intf1FieldGpio15levellowMask  = 0x10000000
)

func (r *RegisterProc0intf1Type) GetGpio15levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf1FieldGpio15levellowMask) != 0
}

func (r *RegisterProc0intf1Type) SetGpio15levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf1FieldGpio15levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf1FieldGpio15levellowMask)
	}
}

const (
	RegisterProc0intf1FieldGpio15levelhighShift = 29
	RegisterProc0intf1FieldGpio15levelhighMask  = 0x20000000
)

func (r *RegisterProc0intf1Type) GetGpio15levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf1FieldGpio15levelhighMask) != 0
}

func (r *RegisterProc0intf1Type) SetGpio15levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf1FieldGpio15levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf1FieldGpio15levelhighMask)
	}
}

const (
	RegisterProc0intf1FieldGpio15edgelowShift = 30
	RegisterProc0intf1FieldGpio15edgelowMask  = 0x40000000
)

func (r *RegisterProc0intf1Type) GetGpio15edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf1FieldGpio15edgelowMask) != 0
}

func (r *RegisterProc0intf1Type) SetGpio15edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf1FieldGpio15edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf1FieldGpio15edgelowMask)
	}
}

const (
	RegisterProc0intf1FieldGpio15edgehighShift = 31
	RegisterProc0intf1FieldGpio15edgehighMask  = 0x80000000
)

func (r *RegisterProc0intf1Type) GetGpio15edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf1FieldGpio15edgehighMask) != 0
}

func (r *RegisterProc0intf1Type) SetGpio15edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf1FieldGpio15edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf1FieldGpio15edgehighMask)
	}
}

// RegisterProc0intf2Type Interrupt Force for proc0
type RegisterProc0intf2Type uint32

func (r *RegisterProc0intf2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProc0intf2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProc0intf2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProc0intf2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProc0intf2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProc0intf2FieldGpio16levellowShift = 0
	RegisterProc0intf2FieldGpio16levellowMask  = 0x1
)

func (r *RegisterProc0intf2Type) GetGpio16levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf2FieldGpio16levellowMask) != 0
}

func (r *RegisterProc0intf2Type) SetGpio16levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf2FieldGpio16levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf2FieldGpio16levellowMask)
	}
}

const (
	RegisterProc0intf2FieldGpio16levelhighShift = 1
	RegisterProc0intf2FieldGpio16levelhighMask  = 0x2
)

func (r *RegisterProc0intf2Type) GetGpio16levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf2FieldGpio16levelhighMask) != 0
}

func (r *RegisterProc0intf2Type) SetGpio16levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf2FieldGpio16levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf2FieldGpio16levelhighMask)
	}
}

const (
	RegisterProc0intf2FieldGpio16edgelowShift = 2
	RegisterProc0intf2FieldGpio16edgelowMask  = 0x4
)

func (r *RegisterProc0intf2Type) GetGpio16edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf2FieldGpio16edgelowMask) != 0
}

func (r *RegisterProc0intf2Type) SetGpio16edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf2FieldGpio16edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf2FieldGpio16edgelowMask)
	}
}

const (
	RegisterProc0intf2FieldGpio16edgehighShift = 3
	RegisterProc0intf2FieldGpio16edgehighMask  = 0x8
)

func (r *RegisterProc0intf2Type) GetGpio16edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf2FieldGpio16edgehighMask) != 0
}

func (r *RegisterProc0intf2Type) SetGpio16edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf2FieldGpio16edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf2FieldGpio16edgehighMask)
	}
}

const (
	RegisterProc0intf2FieldGpio17levellowShift = 4
	RegisterProc0intf2FieldGpio17levellowMask  = 0x10
)

func (r *RegisterProc0intf2Type) GetGpio17levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf2FieldGpio17levellowMask) != 0
}

func (r *RegisterProc0intf2Type) SetGpio17levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf2FieldGpio17levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf2FieldGpio17levellowMask)
	}
}

const (
	RegisterProc0intf2FieldGpio17levelhighShift = 5
	RegisterProc0intf2FieldGpio17levelhighMask  = 0x20
)

func (r *RegisterProc0intf2Type) GetGpio17levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf2FieldGpio17levelhighMask) != 0
}

func (r *RegisterProc0intf2Type) SetGpio17levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf2FieldGpio17levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf2FieldGpio17levelhighMask)
	}
}

const (
	RegisterProc0intf2FieldGpio17edgelowShift = 6
	RegisterProc0intf2FieldGpio17edgelowMask  = 0x40
)

func (r *RegisterProc0intf2Type) GetGpio17edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf2FieldGpio17edgelowMask) != 0
}

func (r *RegisterProc0intf2Type) SetGpio17edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf2FieldGpio17edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf2FieldGpio17edgelowMask)
	}
}

const (
	RegisterProc0intf2FieldGpio17edgehighShift = 7
	RegisterProc0intf2FieldGpio17edgehighMask  = 0x80
)

func (r *RegisterProc0intf2Type) GetGpio17edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf2FieldGpio17edgehighMask) != 0
}

func (r *RegisterProc0intf2Type) SetGpio17edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf2FieldGpio17edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf2FieldGpio17edgehighMask)
	}
}

const (
	RegisterProc0intf2FieldGpio18levellowShift = 8
	RegisterProc0intf2FieldGpio18levellowMask  = 0x100
)

func (r *RegisterProc0intf2Type) GetGpio18levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf2FieldGpio18levellowMask) != 0
}

func (r *RegisterProc0intf2Type) SetGpio18levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf2FieldGpio18levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf2FieldGpio18levellowMask)
	}
}

const (
	RegisterProc0intf2FieldGpio18levelhighShift = 9
	RegisterProc0intf2FieldGpio18levelhighMask  = 0x200
)

func (r *RegisterProc0intf2Type) GetGpio18levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf2FieldGpio18levelhighMask) != 0
}

func (r *RegisterProc0intf2Type) SetGpio18levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf2FieldGpio18levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf2FieldGpio18levelhighMask)
	}
}

const (
	RegisterProc0intf2FieldGpio18edgelowShift = 10
	RegisterProc0intf2FieldGpio18edgelowMask  = 0x400
)

func (r *RegisterProc0intf2Type) GetGpio18edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf2FieldGpio18edgelowMask) != 0
}

func (r *RegisterProc0intf2Type) SetGpio18edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf2FieldGpio18edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf2FieldGpio18edgelowMask)
	}
}

const (
	RegisterProc0intf2FieldGpio18edgehighShift = 11
	RegisterProc0intf2FieldGpio18edgehighMask  = 0x800
)

func (r *RegisterProc0intf2Type) GetGpio18edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf2FieldGpio18edgehighMask) != 0
}

func (r *RegisterProc0intf2Type) SetGpio18edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf2FieldGpio18edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf2FieldGpio18edgehighMask)
	}
}

const (
	RegisterProc0intf2FieldGpio19levellowShift = 12
	RegisterProc0intf2FieldGpio19levellowMask  = 0x1000
)

func (r *RegisterProc0intf2Type) GetGpio19levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf2FieldGpio19levellowMask) != 0
}

func (r *RegisterProc0intf2Type) SetGpio19levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf2FieldGpio19levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf2FieldGpio19levellowMask)
	}
}

const (
	RegisterProc0intf2FieldGpio19levelhighShift = 13
	RegisterProc0intf2FieldGpio19levelhighMask  = 0x2000
)

func (r *RegisterProc0intf2Type) GetGpio19levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf2FieldGpio19levelhighMask) != 0
}

func (r *RegisterProc0intf2Type) SetGpio19levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf2FieldGpio19levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf2FieldGpio19levelhighMask)
	}
}

const (
	RegisterProc0intf2FieldGpio19edgelowShift = 14
	RegisterProc0intf2FieldGpio19edgelowMask  = 0x4000
)

func (r *RegisterProc0intf2Type) GetGpio19edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf2FieldGpio19edgelowMask) != 0
}

func (r *RegisterProc0intf2Type) SetGpio19edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf2FieldGpio19edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf2FieldGpio19edgelowMask)
	}
}

const (
	RegisterProc0intf2FieldGpio19edgehighShift = 15
	RegisterProc0intf2FieldGpio19edgehighMask  = 0x8000
)

func (r *RegisterProc0intf2Type) GetGpio19edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf2FieldGpio19edgehighMask) != 0
}

func (r *RegisterProc0intf2Type) SetGpio19edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf2FieldGpio19edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf2FieldGpio19edgehighMask)
	}
}

const (
	RegisterProc0intf2FieldGpio20levellowShift = 16
	RegisterProc0intf2FieldGpio20levellowMask  = 0x10000
)

func (r *RegisterProc0intf2Type) GetGpio20levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf2FieldGpio20levellowMask) != 0
}

func (r *RegisterProc0intf2Type) SetGpio20levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf2FieldGpio20levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf2FieldGpio20levellowMask)
	}
}

const (
	RegisterProc0intf2FieldGpio20levelhighShift = 17
	RegisterProc0intf2FieldGpio20levelhighMask  = 0x20000
)

func (r *RegisterProc0intf2Type) GetGpio20levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf2FieldGpio20levelhighMask) != 0
}

func (r *RegisterProc0intf2Type) SetGpio20levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf2FieldGpio20levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf2FieldGpio20levelhighMask)
	}
}

const (
	RegisterProc0intf2FieldGpio20edgelowShift = 18
	RegisterProc0intf2FieldGpio20edgelowMask  = 0x40000
)

func (r *RegisterProc0intf2Type) GetGpio20edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf2FieldGpio20edgelowMask) != 0
}

func (r *RegisterProc0intf2Type) SetGpio20edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf2FieldGpio20edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf2FieldGpio20edgelowMask)
	}
}

const (
	RegisterProc0intf2FieldGpio20edgehighShift = 19
	RegisterProc0intf2FieldGpio20edgehighMask  = 0x80000
)

func (r *RegisterProc0intf2Type) GetGpio20edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf2FieldGpio20edgehighMask) != 0
}

func (r *RegisterProc0intf2Type) SetGpio20edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf2FieldGpio20edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf2FieldGpio20edgehighMask)
	}
}

const (
	RegisterProc0intf2FieldGpio21levellowShift = 20
	RegisterProc0intf2FieldGpio21levellowMask  = 0x100000
)

func (r *RegisterProc0intf2Type) GetGpio21levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf2FieldGpio21levellowMask) != 0
}

func (r *RegisterProc0intf2Type) SetGpio21levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf2FieldGpio21levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf2FieldGpio21levellowMask)
	}
}

const (
	RegisterProc0intf2FieldGpio21levelhighShift = 21
	RegisterProc0intf2FieldGpio21levelhighMask  = 0x200000
)

func (r *RegisterProc0intf2Type) GetGpio21levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf2FieldGpio21levelhighMask) != 0
}

func (r *RegisterProc0intf2Type) SetGpio21levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf2FieldGpio21levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf2FieldGpio21levelhighMask)
	}
}

const (
	RegisterProc0intf2FieldGpio21edgelowShift = 22
	RegisterProc0intf2FieldGpio21edgelowMask  = 0x400000
)

func (r *RegisterProc0intf2Type) GetGpio21edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf2FieldGpio21edgelowMask) != 0
}

func (r *RegisterProc0intf2Type) SetGpio21edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf2FieldGpio21edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf2FieldGpio21edgelowMask)
	}
}

const (
	RegisterProc0intf2FieldGpio21edgehighShift = 23
	RegisterProc0intf2FieldGpio21edgehighMask  = 0x800000
)

func (r *RegisterProc0intf2Type) GetGpio21edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf2FieldGpio21edgehighMask) != 0
}

func (r *RegisterProc0intf2Type) SetGpio21edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf2FieldGpio21edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf2FieldGpio21edgehighMask)
	}
}

const (
	RegisterProc0intf2FieldGpio22levellowShift = 24
	RegisterProc0intf2FieldGpio22levellowMask  = 0x1000000
)

func (r *RegisterProc0intf2Type) GetGpio22levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf2FieldGpio22levellowMask) != 0
}

func (r *RegisterProc0intf2Type) SetGpio22levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf2FieldGpio22levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf2FieldGpio22levellowMask)
	}
}

const (
	RegisterProc0intf2FieldGpio22levelhighShift = 25
	RegisterProc0intf2FieldGpio22levelhighMask  = 0x2000000
)

func (r *RegisterProc0intf2Type) GetGpio22levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf2FieldGpio22levelhighMask) != 0
}

func (r *RegisterProc0intf2Type) SetGpio22levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf2FieldGpio22levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf2FieldGpio22levelhighMask)
	}
}

const (
	RegisterProc0intf2FieldGpio22edgelowShift = 26
	RegisterProc0intf2FieldGpio22edgelowMask  = 0x4000000
)

func (r *RegisterProc0intf2Type) GetGpio22edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf2FieldGpio22edgelowMask) != 0
}

func (r *RegisterProc0intf2Type) SetGpio22edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf2FieldGpio22edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf2FieldGpio22edgelowMask)
	}
}

const (
	RegisterProc0intf2FieldGpio22edgehighShift = 27
	RegisterProc0intf2FieldGpio22edgehighMask  = 0x8000000
)

func (r *RegisterProc0intf2Type) GetGpio22edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf2FieldGpio22edgehighMask) != 0
}

func (r *RegisterProc0intf2Type) SetGpio22edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf2FieldGpio22edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf2FieldGpio22edgehighMask)
	}
}

const (
	RegisterProc0intf2FieldGpio23levellowShift = 28
	RegisterProc0intf2FieldGpio23levellowMask  = 0x10000000
)

func (r *RegisterProc0intf2Type) GetGpio23levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf2FieldGpio23levellowMask) != 0
}

func (r *RegisterProc0intf2Type) SetGpio23levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf2FieldGpio23levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf2FieldGpio23levellowMask)
	}
}

const (
	RegisterProc0intf2FieldGpio23levelhighShift = 29
	RegisterProc0intf2FieldGpio23levelhighMask  = 0x20000000
)

func (r *RegisterProc0intf2Type) GetGpio23levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf2FieldGpio23levelhighMask) != 0
}

func (r *RegisterProc0intf2Type) SetGpio23levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf2FieldGpio23levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf2FieldGpio23levelhighMask)
	}
}

const (
	RegisterProc0intf2FieldGpio23edgelowShift = 30
	RegisterProc0intf2FieldGpio23edgelowMask  = 0x40000000
)

func (r *RegisterProc0intf2Type) GetGpio23edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf2FieldGpio23edgelowMask) != 0
}

func (r *RegisterProc0intf2Type) SetGpio23edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf2FieldGpio23edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf2FieldGpio23edgelowMask)
	}
}

const (
	RegisterProc0intf2FieldGpio23edgehighShift = 31
	RegisterProc0intf2FieldGpio23edgehighMask  = 0x80000000
)

func (r *RegisterProc0intf2Type) GetGpio23edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf2FieldGpio23edgehighMask) != 0
}

func (r *RegisterProc0intf2Type) SetGpio23edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf2FieldGpio23edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf2FieldGpio23edgehighMask)
	}
}

// RegisterProc0intf3Type Interrupt Force for proc0
type RegisterProc0intf3Type uint32

func (r *RegisterProc0intf3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProc0intf3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProc0intf3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProc0intf3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProc0intf3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProc0intf3FieldGpio24levellowShift = 0
	RegisterProc0intf3FieldGpio24levellowMask  = 0x1
)

func (r *RegisterProc0intf3Type) GetGpio24levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf3FieldGpio24levellowMask) != 0
}

func (r *RegisterProc0intf3Type) SetGpio24levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf3FieldGpio24levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf3FieldGpio24levellowMask)
	}
}

const (
	RegisterProc0intf3FieldGpio24levelhighShift = 1
	RegisterProc0intf3FieldGpio24levelhighMask  = 0x2
)

func (r *RegisterProc0intf3Type) GetGpio24levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf3FieldGpio24levelhighMask) != 0
}

func (r *RegisterProc0intf3Type) SetGpio24levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf3FieldGpio24levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf3FieldGpio24levelhighMask)
	}
}

const (
	RegisterProc0intf3FieldGpio24edgelowShift = 2
	RegisterProc0intf3FieldGpio24edgelowMask  = 0x4
)

func (r *RegisterProc0intf3Type) GetGpio24edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf3FieldGpio24edgelowMask) != 0
}

func (r *RegisterProc0intf3Type) SetGpio24edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf3FieldGpio24edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf3FieldGpio24edgelowMask)
	}
}

const (
	RegisterProc0intf3FieldGpio24edgehighShift = 3
	RegisterProc0intf3FieldGpio24edgehighMask  = 0x8
)

func (r *RegisterProc0intf3Type) GetGpio24edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf3FieldGpio24edgehighMask) != 0
}

func (r *RegisterProc0intf3Type) SetGpio24edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf3FieldGpio24edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf3FieldGpio24edgehighMask)
	}
}

const (
	RegisterProc0intf3FieldGpio25levellowShift = 4
	RegisterProc0intf3FieldGpio25levellowMask  = 0x10
)

func (r *RegisterProc0intf3Type) GetGpio25levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf3FieldGpio25levellowMask) != 0
}

func (r *RegisterProc0intf3Type) SetGpio25levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf3FieldGpio25levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf3FieldGpio25levellowMask)
	}
}

const (
	RegisterProc0intf3FieldGpio25levelhighShift = 5
	RegisterProc0intf3FieldGpio25levelhighMask  = 0x20
)

func (r *RegisterProc0intf3Type) GetGpio25levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf3FieldGpio25levelhighMask) != 0
}

func (r *RegisterProc0intf3Type) SetGpio25levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf3FieldGpio25levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf3FieldGpio25levelhighMask)
	}
}

const (
	RegisterProc0intf3FieldGpio25edgelowShift = 6
	RegisterProc0intf3FieldGpio25edgelowMask  = 0x40
)

func (r *RegisterProc0intf3Type) GetGpio25edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf3FieldGpio25edgelowMask) != 0
}

func (r *RegisterProc0intf3Type) SetGpio25edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf3FieldGpio25edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf3FieldGpio25edgelowMask)
	}
}

const (
	RegisterProc0intf3FieldGpio25edgehighShift = 7
	RegisterProc0intf3FieldGpio25edgehighMask  = 0x80
)

func (r *RegisterProc0intf3Type) GetGpio25edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf3FieldGpio25edgehighMask) != 0
}

func (r *RegisterProc0intf3Type) SetGpio25edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf3FieldGpio25edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf3FieldGpio25edgehighMask)
	}
}

const (
	RegisterProc0intf3FieldGpio26levellowShift = 8
	RegisterProc0intf3FieldGpio26levellowMask  = 0x100
)

func (r *RegisterProc0intf3Type) GetGpio26levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf3FieldGpio26levellowMask) != 0
}

func (r *RegisterProc0intf3Type) SetGpio26levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf3FieldGpio26levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf3FieldGpio26levellowMask)
	}
}

const (
	RegisterProc0intf3FieldGpio26levelhighShift = 9
	RegisterProc0intf3FieldGpio26levelhighMask  = 0x200
)

func (r *RegisterProc0intf3Type) GetGpio26levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf3FieldGpio26levelhighMask) != 0
}

func (r *RegisterProc0intf3Type) SetGpio26levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf3FieldGpio26levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf3FieldGpio26levelhighMask)
	}
}

const (
	RegisterProc0intf3FieldGpio26edgelowShift = 10
	RegisterProc0intf3FieldGpio26edgelowMask  = 0x400
)

func (r *RegisterProc0intf3Type) GetGpio26edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf3FieldGpio26edgelowMask) != 0
}

func (r *RegisterProc0intf3Type) SetGpio26edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf3FieldGpio26edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf3FieldGpio26edgelowMask)
	}
}

const (
	RegisterProc0intf3FieldGpio26edgehighShift = 11
	RegisterProc0intf3FieldGpio26edgehighMask  = 0x800
)

func (r *RegisterProc0intf3Type) GetGpio26edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf3FieldGpio26edgehighMask) != 0
}

func (r *RegisterProc0intf3Type) SetGpio26edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf3FieldGpio26edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf3FieldGpio26edgehighMask)
	}
}

const (
	RegisterProc0intf3FieldGpio27levellowShift = 12
	RegisterProc0intf3FieldGpio27levellowMask  = 0x1000
)

func (r *RegisterProc0intf3Type) GetGpio27levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf3FieldGpio27levellowMask) != 0
}

func (r *RegisterProc0intf3Type) SetGpio27levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf3FieldGpio27levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf3FieldGpio27levellowMask)
	}
}

const (
	RegisterProc0intf3FieldGpio27levelhighShift = 13
	RegisterProc0intf3FieldGpio27levelhighMask  = 0x2000
)

func (r *RegisterProc0intf3Type) GetGpio27levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf3FieldGpio27levelhighMask) != 0
}

func (r *RegisterProc0intf3Type) SetGpio27levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf3FieldGpio27levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf3FieldGpio27levelhighMask)
	}
}

const (
	RegisterProc0intf3FieldGpio27edgelowShift = 14
	RegisterProc0intf3FieldGpio27edgelowMask  = 0x4000
)

func (r *RegisterProc0intf3Type) GetGpio27edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf3FieldGpio27edgelowMask) != 0
}

func (r *RegisterProc0intf3Type) SetGpio27edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf3FieldGpio27edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf3FieldGpio27edgelowMask)
	}
}

const (
	RegisterProc0intf3FieldGpio27edgehighShift = 15
	RegisterProc0intf3FieldGpio27edgehighMask  = 0x8000
)

func (r *RegisterProc0intf3Type) GetGpio27edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf3FieldGpio27edgehighMask) != 0
}

func (r *RegisterProc0intf3Type) SetGpio27edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf3FieldGpio27edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf3FieldGpio27edgehighMask)
	}
}

const (
	RegisterProc0intf3FieldGpio28levellowShift = 16
	RegisterProc0intf3FieldGpio28levellowMask  = 0x10000
)

func (r *RegisterProc0intf3Type) GetGpio28levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf3FieldGpio28levellowMask) != 0
}

func (r *RegisterProc0intf3Type) SetGpio28levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf3FieldGpio28levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf3FieldGpio28levellowMask)
	}
}

const (
	RegisterProc0intf3FieldGpio28levelhighShift = 17
	RegisterProc0intf3FieldGpio28levelhighMask  = 0x20000
)

func (r *RegisterProc0intf3Type) GetGpio28levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf3FieldGpio28levelhighMask) != 0
}

func (r *RegisterProc0intf3Type) SetGpio28levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf3FieldGpio28levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf3FieldGpio28levelhighMask)
	}
}

const (
	RegisterProc0intf3FieldGpio28edgelowShift = 18
	RegisterProc0intf3FieldGpio28edgelowMask  = 0x40000
)

func (r *RegisterProc0intf3Type) GetGpio28edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf3FieldGpio28edgelowMask) != 0
}

func (r *RegisterProc0intf3Type) SetGpio28edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf3FieldGpio28edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf3FieldGpio28edgelowMask)
	}
}

const (
	RegisterProc0intf3FieldGpio28edgehighShift = 19
	RegisterProc0intf3FieldGpio28edgehighMask  = 0x80000
)

func (r *RegisterProc0intf3Type) GetGpio28edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf3FieldGpio28edgehighMask) != 0
}

func (r *RegisterProc0intf3Type) SetGpio28edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf3FieldGpio28edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf3FieldGpio28edgehighMask)
	}
}

const (
	RegisterProc0intf3FieldGpio29levellowShift = 20
	RegisterProc0intf3FieldGpio29levellowMask  = 0x100000
)

func (r *RegisterProc0intf3Type) GetGpio29levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf3FieldGpio29levellowMask) != 0
}

func (r *RegisterProc0intf3Type) SetGpio29levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf3FieldGpio29levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf3FieldGpio29levellowMask)
	}
}

const (
	RegisterProc0intf3FieldGpio29levelhighShift = 21
	RegisterProc0intf3FieldGpio29levelhighMask  = 0x200000
)

func (r *RegisterProc0intf3Type) GetGpio29levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf3FieldGpio29levelhighMask) != 0
}

func (r *RegisterProc0intf3Type) SetGpio29levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf3FieldGpio29levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf3FieldGpio29levelhighMask)
	}
}

const (
	RegisterProc0intf3FieldGpio29edgelowShift = 22
	RegisterProc0intf3FieldGpio29edgelowMask  = 0x400000
)

func (r *RegisterProc0intf3Type) GetGpio29edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf3FieldGpio29edgelowMask) != 0
}

func (r *RegisterProc0intf3Type) SetGpio29edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf3FieldGpio29edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf3FieldGpio29edgelowMask)
	}
}

const (
	RegisterProc0intf3FieldGpio29edgehighShift = 23
	RegisterProc0intf3FieldGpio29edgehighMask  = 0x800000
)

func (r *RegisterProc0intf3Type) GetGpio29edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0intf3FieldGpio29edgehighMask) != 0
}

func (r *RegisterProc0intf3Type) SetGpio29edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc0intf3FieldGpio29edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc0intf3FieldGpio29edgehighMask)
	}
}

// RegisterProc0ints0Type Interrupt status after masking & forcing for proc0
type RegisterProc0ints0Type uint32

func (r *RegisterProc0ints0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProc0ints0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProc0ints0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProc0ints0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProc0ints0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProc0ints0FieldGpio0levellowShift = 0
	RegisterProc0ints0FieldGpio0levellowMask  = 0x1
)

func (r *RegisterProc0ints0Type) GetGpio0levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints0FieldGpio0levellowMask) != 0
}

const (
	RegisterProc0ints0FieldGpio0levelhighShift = 1
	RegisterProc0ints0FieldGpio0levelhighMask  = 0x2
)

func (r *RegisterProc0ints0Type) GetGpio0levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints0FieldGpio0levelhighMask) != 0
}

const (
	RegisterProc0ints0FieldGpio0edgelowShift = 2
	RegisterProc0ints0FieldGpio0edgelowMask  = 0x4
)

func (r *RegisterProc0ints0Type) GetGpio0edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints0FieldGpio0edgelowMask) != 0
}

const (
	RegisterProc0ints0FieldGpio0edgehighShift = 3
	RegisterProc0ints0FieldGpio0edgehighMask  = 0x8
)

func (r *RegisterProc0ints0Type) GetGpio0edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints0FieldGpio0edgehighMask) != 0
}

const (
	RegisterProc0ints0FieldGpio1levellowShift = 4
	RegisterProc0ints0FieldGpio1levellowMask  = 0x10
)

func (r *RegisterProc0ints0Type) GetGpio1levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints0FieldGpio1levellowMask) != 0
}

const (
	RegisterProc0ints0FieldGpio1levelhighShift = 5
	RegisterProc0ints0FieldGpio1levelhighMask  = 0x20
)

func (r *RegisterProc0ints0Type) GetGpio1levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints0FieldGpio1levelhighMask) != 0
}

const (
	RegisterProc0ints0FieldGpio1edgelowShift = 6
	RegisterProc0ints0FieldGpio1edgelowMask  = 0x40
)

func (r *RegisterProc0ints0Type) GetGpio1edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints0FieldGpio1edgelowMask) != 0
}

const (
	RegisterProc0ints0FieldGpio1edgehighShift = 7
	RegisterProc0ints0FieldGpio1edgehighMask  = 0x80
)

func (r *RegisterProc0ints0Type) GetGpio1edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints0FieldGpio1edgehighMask) != 0
}

const (
	RegisterProc0ints0FieldGpio2levellowShift = 8
	RegisterProc0ints0FieldGpio2levellowMask  = 0x100
)

func (r *RegisterProc0ints0Type) GetGpio2levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints0FieldGpio2levellowMask) != 0
}

const (
	RegisterProc0ints0FieldGpio2levelhighShift = 9
	RegisterProc0ints0FieldGpio2levelhighMask  = 0x200
)

func (r *RegisterProc0ints0Type) GetGpio2levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints0FieldGpio2levelhighMask) != 0
}

const (
	RegisterProc0ints0FieldGpio2edgelowShift = 10
	RegisterProc0ints0FieldGpio2edgelowMask  = 0x400
)

func (r *RegisterProc0ints0Type) GetGpio2edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints0FieldGpio2edgelowMask) != 0
}

const (
	RegisterProc0ints0FieldGpio2edgehighShift = 11
	RegisterProc0ints0FieldGpio2edgehighMask  = 0x800
)

func (r *RegisterProc0ints0Type) GetGpio2edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints0FieldGpio2edgehighMask) != 0
}

const (
	RegisterProc0ints0FieldGpio3levellowShift = 12
	RegisterProc0ints0FieldGpio3levellowMask  = 0x1000
)

func (r *RegisterProc0ints0Type) GetGpio3levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints0FieldGpio3levellowMask) != 0
}

const (
	RegisterProc0ints0FieldGpio3levelhighShift = 13
	RegisterProc0ints0FieldGpio3levelhighMask  = 0x2000
)

func (r *RegisterProc0ints0Type) GetGpio3levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints0FieldGpio3levelhighMask) != 0
}

const (
	RegisterProc0ints0FieldGpio3edgelowShift = 14
	RegisterProc0ints0FieldGpio3edgelowMask  = 0x4000
)

func (r *RegisterProc0ints0Type) GetGpio3edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints0FieldGpio3edgelowMask) != 0
}

const (
	RegisterProc0ints0FieldGpio3edgehighShift = 15
	RegisterProc0ints0FieldGpio3edgehighMask  = 0x8000
)

func (r *RegisterProc0ints0Type) GetGpio3edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints0FieldGpio3edgehighMask) != 0
}

const (
	RegisterProc0ints0FieldGpio4levellowShift = 16
	RegisterProc0ints0FieldGpio4levellowMask  = 0x10000
)

func (r *RegisterProc0ints0Type) GetGpio4levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints0FieldGpio4levellowMask) != 0
}

const (
	RegisterProc0ints0FieldGpio4levelhighShift = 17
	RegisterProc0ints0FieldGpio4levelhighMask  = 0x20000
)

func (r *RegisterProc0ints0Type) GetGpio4levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints0FieldGpio4levelhighMask) != 0
}

const (
	RegisterProc0ints0FieldGpio4edgelowShift = 18
	RegisterProc0ints0FieldGpio4edgelowMask  = 0x40000
)

func (r *RegisterProc0ints0Type) GetGpio4edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints0FieldGpio4edgelowMask) != 0
}

const (
	RegisterProc0ints0FieldGpio4edgehighShift = 19
	RegisterProc0ints0FieldGpio4edgehighMask  = 0x80000
)

func (r *RegisterProc0ints0Type) GetGpio4edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints0FieldGpio4edgehighMask) != 0
}

const (
	RegisterProc0ints0FieldGpio5levellowShift = 20
	RegisterProc0ints0FieldGpio5levellowMask  = 0x100000
)

func (r *RegisterProc0ints0Type) GetGpio5levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints0FieldGpio5levellowMask) != 0
}

const (
	RegisterProc0ints0FieldGpio5levelhighShift = 21
	RegisterProc0ints0FieldGpio5levelhighMask  = 0x200000
)

func (r *RegisterProc0ints0Type) GetGpio5levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints0FieldGpio5levelhighMask) != 0
}

const (
	RegisterProc0ints0FieldGpio5edgelowShift = 22
	RegisterProc0ints0FieldGpio5edgelowMask  = 0x400000
)

func (r *RegisterProc0ints0Type) GetGpio5edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints0FieldGpio5edgelowMask) != 0
}

const (
	RegisterProc0ints0FieldGpio5edgehighShift = 23
	RegisterProc0ints0FieldGpio5edgehighMask  = 0x800000
)

func (r *RegisterProc0ints0Type) GetGpio5edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints0FieldGpio5edgehighMask) != 0
}

const (
	RegisterProc0ints0FieldGpio6levellowShift = 24
	RegisterProc0ints0FieldGpio6levellowMask  = 0x1000000
)

func (r *RegisterProc0ints0Type) GetGpio6levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints0FieldGpio6levellowMask) != 0
}

const (
	RegisterProc0ints0FieldGpio6levelhighShift = 25
	RegisterProc0ints0FieldGpio6levelhighMask  = 0x2000000
)

func (r *RegisterProc0ints0Type) GetGpio6levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints0FieldGpio6levelhighMask) != 0
}

const (
	RegisterProc0ints0FieldGpio6edgelowShift = 26
	RegisterProc0ints0FieldGpio6edgelowMask  = 0x4000000
)

func (r *RegisterProc0ints0Type) GetGpio6edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints0FieldGpio6edgelowMask) != 0
}

const (
	RegisterProc0ints0FieldGpio6edgehighShift = 27
	RegisterProc0ints0FieldGpio6edgehighMask  = 0x8000000
)

func (r *RegisterProc0ints0Type) GetGpio6edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints0FieldGpio6edgehighMask) != 0
}

const (
	RegisterProc0ints0FieldGpio7levellowShift = 28
	RegisterProc0ints0FieldGpio7levellowMask  = 0x10000000
)

func (r *RegisterProc0ints0Type) GetGpio7levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints0FieldGpio7levellowMask) != 0
}

const (
	RegisterProc0ints0FieldGpio7levelhighShift = 29
	RegisterProc0ints0FieldGpio7levelhighMask  = 0x20000000
)

func (r *RegisterProc0ints0Type) GetGpio7levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints0FieldGpio7levelhighMask) != 0
}

const (
	RegisterProc0ints0FieldGpio7edgelowShift = 30
	RegisterProc0ints0FieldGpio7edgelowMask  = 0x40000000
)

func (r *RegisterProc0ints0Type) GetGpio7edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints0FieldGpio7edgelowMask) != 0
}

const (
	RegisterProc0ints0FieldGpio7edgehighShift = 31
	RegisterProc0ints0FieldGpio7edgehighMask  = 0x80000000
)

func (r *RegisterProc0ints0Type) GetGpio7edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints0FieldGpio7edgehighMask) != 0
}

// RegisterProc0ints1Type Interrupt status after masking & forcing for proc0
type RegisterProc0ints1Type uint32

func (r *RegisterProc0ints1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProc0ints1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProc0ints1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProc0ints1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProc0ints1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProc0ints1FieldGpio8levellowShift = 0
	RegisterProc0ints1FieldGpio8levellowMask  = 0x1
)

func (r *RegisterProc0ints1Type) GetGpio8levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints1FieldGpio8levellowMask) != 0
}

const (
	RegisterProc0ints1FieldGpio8levelhighShift = 1
	RegisterProc0ints1FieldGpio8levelhighMask  = 0x2
)

func (r *RegisterProc0ints1Type) GetGpio8levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints1FieldGpio8levelhighMask) != 0
}

const (
	RegisterProc0ints1FieldGpio8edgelowShift = 2
	RegisterProc0ints1FieldGpio8edgelowMask  = 0x4
)

func (r *RegisterProc0ints1Type) GetGpio8edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints1FieldGpio8edgelowMask) != 0
}

const (
	RegisterProc0ints1FieldGpio8edgehighShift = 3
	RegisterProc0ints1FieldGpio8edgehighMask  = 0x8
)

func (r *RegisterProc0ints1Type) GetGpio8edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints1FieldGpio8edgehighMask) != 0
}

const (
	RegisterProc0ints1FieldGpio9levellowShift = 4
	RegisterProc0ints1FieldGpio9levellowMask  = 0x10
)

func (r *RegisterProc0ints1Type) GetGpio9levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints1FieldGpio9levellowMask) != 0
}

const (
	RegisterProc0ints1FieldGpio9levelhighShift = 5
	RegisterProc0ints1FieldGpio9levelhighMask  = 0x20
)

func (r *RegisterProc0ints1Type) GetGpio9levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints1FieldGpio9levelhighMask) != 0
}

const (
	RegisterProc0ints1FieldGpio9edgelowShift = 6
	RegisterProc0ints1FieldGpio9edgelowMask  = 0x40
)

func (r *RegisterProc0ints1Type) GetGpio9edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints1FieldGpio9edgelowMask) != 0
}

const (
	RegisterProc0ints1FieldGpio9edgehighShift = 7
	RegisterProc0ints1FieldGpio9edgehighMask  = 0x80
)

func (r *RegisterProc0ints1Type) GetGpio9edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints1FieldGpio9edgehighMask) != 0
}

const (
	RegisterProc0ints1FieldGpio10levellowShift = 8
	RegisterProc0ints1FieldGpio10levellowMask  = 0x100
)

func (r *RegisterProc0ints1Type) GetGpio10levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints1FieldGpio10levellowMask) != 0
}

const (
	RegisterProc0ints1FieldGpio10levelhighShift = 9
	RegisterProc0ints1FieldGpio10levelhighMask  = 0x200
)

func (r *RegisterProc0ints1Type) GetGpio10levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints1FieldGpio10levelhighMask) != 0
}

const (
	RegisterProc0ints1FieldGpio10edgelowShift = 10
	RegisterProc0ints1FieldGpio10edgelowMask  = 0x400
)

func (r *RegisterProc0ints1Type) GetGpio10edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints1FieldGpio10edgelowMask) != 0
}

const (
	RegisterProc0ints1FieldGpio10edgehighShift = 11
	RegisterProc0ints1FieldGpio10edgehighMask  = 0x800
)

func (r *RegisterProc0ints1Type) GetGpio10edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints1FieldGpio10edgehighMask) != 0
}

const (
	RegisterProc0ints1FieldGpio11levellowShift = 12
	RegisterProc0ints1FieldGpio11levellowMask  = 0x1000
)

func (r *RegisterProc0ints1Type) GetGpio11levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints1FieldGpio11levellowMask) != 0
}

const (
	RegisterProc0ints1FieldGpio11levelhighShift = 13
	RegisterProc0ints1FieldGpio11levelhighMask  = 0x2000
)

func (r *RegisterProc0ints1Type) GetGpio11levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints1FieldGpio11levelhighMask) != 0
}

const (
	RegisterProc0ints1FieldGpio11edgelowShift = 14
	RegisterProc0ints1FieldGpio11edgelowMask  = 0x4000
)

func (r *RegisterProc0ints1Type) GetGpio11edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints1FieldGpio11edgelowMask) != 0
}

const (
	RegisterProc0ints1FieldGpio11edgehighShift = 15
	RegisterProc0ints1FieldGpio11edgehighMask  = 0x8000
)

func (r *RegisterProc0ints1Type) GetGpio11edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints1FieldGpio11edgehighMask) != 0
}

const (
	RegisterProc0ints1FieldGpio12levellowShift = 16
	RegisterProc0ints1FieldGpio12levellowMask  = 0x10000
)

func (r *RegisterProc0ints1Type) GetGpio12levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints1FieldGpio12levellowMask) != 0
}

const (
	RegisterProc0ints1FieldGpio12levelhighShift = 17
	RegisterProc0ints1FieldGpio12levelhighMask  = 0x20000
)

func (r *RegisterProc0ints1Type) GetGpio12levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints1FieldGpio12levelhighMask) != 0
}

const (
	RegisterProc0ints1FieldGpio12edgelowShift = 18
	RegisterProc0ints1FieldGpio12edgelowMask  = 0x40000
)

func (r *RegisterProc0ints1Type) GetGpio12edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints1FieldGpio12edgelowMask) != 0
}

const (
	RegisterProc0ints1FieldGpio12edgehighShift = 19
	RegisterProc0ints1FieldGpio12edgehighMask  = 0x80000
)

func (r *RegisterProc0ints1Type) GetGpio12edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints1FieldGpio12edgehighMask) != 0
}

const (
	RegisterProc0ints1FieldGpio13levellowShift = 20
	RegisterProc0ints1FieldGpio13levellowMask  = 0x100000
)

func (r *RegisterProc0ints1Type) GetGpio13levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints1FieldGpio13levellowMask) != 0
}

const (
	RegisterProc0ints1FieldGpio13levelhighShift = 21
	RegisterProc0ints1FieldGpio13levelhighMask  = 0x200000
)

func (r *RegisterProc0ints1Type) GetGpio13levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints1FieldGpio13levelhighMask) != 0
}

const (
	RegisterProc0ints1FieldGpio13edgelowShift = 22
	RegisterProc0ints1FieldGpio13edgelowMask  = 0x400000
)

func (r *RegisterProc0ints1Type) GetGpio13edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints1FieldGpio13edgelowMask) != 0
}

const (
	RegisterProc0ints1FieldGpio13edgehighShift = 23
	RegisterProc0ints1FieldGpio13edgehighMask  = 0x800000
)

func (r *RegisterProc0ints1Type) GetGpio13edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints1FieldGpio13edgehighMask) != 0
}

const (
	RegisterProc0ints1FieldGpio14levellowShift = 24
	RegisterProc0ints1FieldGpio14levellowMask  = 0x1000000
)

func (r *RegisterProc0ints1Type) GetGpio14levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints1FieldGpio14levellowMask) != 0
}

const (
	RegisterProc0ints1FieldGpio14levelhighShift = 25
	RegisterProc0ints1FieldGpio14levelhighMask  = 0x2000000
)

func (r *RegisterProc0ints1Type) GetGpio14levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints1FieldGpio14levelhighMask) != 0
}

const (
	RegisterProc0ints1FieldGpio14edgelowShift = 26
	RegisterProc0ints1FieldGpio14edgelowMask  = 0x4000000
)

func (r *RegisterProc0ints1Type) GetGpio14edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints1FieldGpio14edgelowMask) != 0
}

const (
	RegisterProc0ints1FieldGpio14edgehighShift = 27
	RegisterProc0ints1FieldGpio14edgehighMask  = 0x8000000
)

func (r *RegisterProc0ints1Type) GetGpio14edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints1FieldGpio14edgehighMask) != 0
}

const (
	RegisterProc0ints1FieldGpio15levellowShift = 28
	RegisterProc0ints1FieldGpio15levellowMask  = 0x10000000
)

func (r *RegisterProc0ints1Type) GetGpio15levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints1FieldGpio15levellowMask) != 0
}

const (
	RegisterProc0ints1FieldGpio15levelhighShift = 29
	RegisterProc0ints1FieldGpio15levelhighMask  = 0x20000000
)

func (r *RegisterProc0ints1Type) GetGpio15levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints1FieldGpio15levelhighMask) != 0
}

const (
	RegisterProc0ints1FieldGpio15edgelowShift = 30
	RegisterProc0ints1FieldGpio15edgelowMask  = 0x40000000
)

func (r *RegisterProc0ints1Type) GetGpio15edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints1FieldGpio15edgelowMask) != 0
}

const (
	RegisterProc0ints1FieldGpio15edgehighShift = 31
	RegisterProc0ints1FieldGpio15edgehighMask  = 0x80000000
)

func (r *RegisterProc0ints1Type) GetGpio15edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints1FieldGpio15edgehighMask) != 0
}

// RegisterProc0ints2Type Interrupt status after masking & forcing for proc0
type RegisterProc0ints2Type uint32

func (r *RegisterProc0ints2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProc0ints2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProc0ints2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProc0ints2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProc0ints2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProc0ints2FieldGpio16levellowShift = 0
	RegisterProc0ints2FieldGpio16levellowMask  = 0x1
)

func (r *RegisterProc0ints2Type) GetGpio16levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints2FieldGpio16levellowMask) != 0
}

const (
	RegisterProc0ints2FieldGpio16levelhighShift = 1
	RegisterProc0ints2FieldGpio16levelhighMask  = 0x2
)

func (r *RegisterProc0ints2Type) GetGpio16levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints2FieldGpio16levelhighMask) != 0
}

const (
	RegisterProc0ints2FieldGpio16edgelowShift = 2
	RegisterProc0ints2FieldGpio16edgelowMask  = 0x4
)

func (r *RegisterProc0ints2Type) GetGpio16edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints2FieldGpio16edgelowMask) != 0
}

const (
	RegisterProc0ints2FieldGpio16edgehighShift = 3
	RegisterProc0ints2FieldGpio16edgehighMask  = 0x8
)

func (r *RegisterProc0ints2Type) GetGpio16edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints2FieldGpio16edgehighMask) != 0
}

const (
	RegisterProc0ints2FieldGpio17levellowShift = 4
	RegisterProc0ints2FieldGpio17levellowMask  = 0x10
)

func (r *RegisterProc0ints2Type) GetGpio17levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints2FieldGpio17levellowMask) != 0
}

const (
	RegisterProc0ints2FieldGpio17levelhighShift = 5
	RegisterProc0ints2FieldGpio17levelhighMask  = 0x20
)

func (r *RegisterProc0ints2Type) GetGpio17levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints2FieldGpio17levelhighMask) != 0
}

const (
	RegisterProc0ints2FieldGpio17edgelowShift = 6
	RegisterProc0ints2FieldGpio17edgelowMask  = 0x40
)

func (r *RegisterProc0ints2Type) GetGpio17edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints2FieldGpio17edgelowMask) != 0
}

const (
	RegisterProc0ints2FieldGpio17edgehighShift = 7
	RegisterProc0ints2FieldGpio17edgehighMask  = 0x80
)

func (r *RegisterProc0ints2Type) GetGpio17edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints2FieldGpio17edgehighMask) != 0
}

const (
	RegisterProc0ints2FieldGpio18levellowShift = 8
	RegisterProc0ints2FieldGpio18levellowMask  = 0x100
)

func (r *RegisterProc0ints2Type) GetGpio18levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints2FieldGpio18levellowMask) != 0
}

const (
	RegisterProc0ints2FieldGpio18levelhighShift = 9
	RegisterProc0ints2FieldGpio18levelhighMask  = 0x200
)

func (r *RegisterProc0ints2Type) GetGpio18levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints2FieldGpio18levelhighMask) != 0
}

const (
	RegisterProc0ints2FieldGpio18edgelowShift = 10
	RegisterProc0ints2FieldGpio18edgelowMask  = 0x400
)

func (r *RegisterProc0ints2Type) GetGpio18edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints2FieldGpio18edgelowMask) != 0
}

const (
	RegisterProc0ints2FieldGpio18edgehighShift = 11
	RegisterProc0ints2FieldGpio18edgehighMask  = 0x800
)

func (r *RegisterProc0ints2Type) GetGpio18edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints2FieldGpio18edgehighMask) != 0
}

const (
	RegisterProc0ints2FieldGpio19levellowShift = 12
	RegisterProc0ints2FieldGpio19levellowMask  = 0x1000
)

func (r *RegisterProc0ints2Type) GetGpio19levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints2FieldGpio19levellowMask) != 0
}

const (
	RegisterProc0ints2FieldGpio19levelhighShift = 13
	RegisterProc0ints2FieldGpio19levelhighMask  = 0x2000
)

func (r *RegisterProc0ints2Type) GetGpio19levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints2FieldGpio19levelhighMask) != 0
}

const (
	RegisterProc0ints2FieldGpio19edgelowShift = 14
	RegisterProc0ints2FieldGpio19edgelowMask  = 0x4000
)

func (r *RegisterProc0ints2Type) GetGpio19edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints2FieldGpio19edgelowMask) != 0
}

const (
	RegisterProc0ints2FieldGpio19edgehighShift = 15
	RegisterProc0ints2FieldGpio19edgehighMask  = 0x8000
)

func (r *RegisterProc0ints2Type) GetGpio19edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints2FieldGpio19edgehighMask) != 0
}

const (
	RegisterProc0ints2FieldGpio20levellowShift = 16
	RegisterProc0ints2FieldGpio20levellowMask  = 0x10000
)

func (r *RegisterProc0ints2Type) GetGpio20levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints2FieldGpio20levellowMask) != 0
}

const (
	RegisterProc0ints2FieldGpio20levelhighShift = 17
	RegisterProc0ints2FieldGpio20levelhighMask  = 0x20000
)

func (r *RegisterProc0ints2Type) GetGpio20levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints2FieldGpio20levelhighMask) != 0
}

const (
	RegisterProc0ints2FieldGpio20edgelowShift = 18
	RegisterProc0ints2FieldGpio20edgelowMask  = 0x40000
)

func (r *RegisterProc0ints2Type) GetGpio20edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints2FieldGpio20edgelowMask) != 0
}

const (
	RegisterProc0ints2FieldGpio20edgehighShift = 19
	RegisterProc0ints2FieldGpio20edgehighMask  = 0x80000
)

func (r *RegisterProc0ints2Type) GetGpio20edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints2FieldGpio20edgehighMask) != 0
}

const (
	RegisterProc0ints2FieldGpio21levellowShift = 20
	RegisterProc0ints2FieldGpio21levellowMask  = 0x100000
)

func (r *RegisterProc0ints2Type) GetGpio21levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints2FieldGpio21levellowMask) != 0
}

const (
	RegisterProc0ints2FieldGpio21levelhighShift = 21
	RegisterProc0ints2FieldGpio21levelhighMask  = 0x200000
)

func (r *RegisterProc0ints2Type) GetGpio21levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints2FieldGpio21levelhighMask) != 0
}

const (
	RegisterProc0ints2FieldGpio21edgelowShift = 22
	RegisterProc0ints2FieldGpio21edgelowMask  = 0x400000
)

func (r *RegisterProc0ints2Type) GetGpio21edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints2FieldGpio21edgelowMask) != 0
}

const (
	RegisterProc0ints2FieldGpio21edgehighShift = 23
	RegisterProc0ints2FieldGpio21edgehighMask  = 0x800000
)

func (r *RegisterProc0ints2Type) GetGpio21edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints2FieldGpio21edgehighMask) != 0
}

const (
	RegisterProc0ints2FieldGpio22levellowShift = 24
	RegisterProc0ints2FieldGpio22levellowMask  = 0x1000000
)

func (r *RegisterProc0ints2Type) GetGpio22levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints2FieldGpio22levellowMask) != 0
}

const (
	RegisterProc0ints2FieldGpio22levelhighShift = 25
	RegisterProc0ints2FieldGpio22levelhighMask  = 0x2000000
)

func (r *RegisterProc0ints2Type) GetGpio22levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints2FieldGpio22levelhighMask) != 0
}

const (
	RegisterProc0ints2FieldGpio22edgelowShift = 26
	RegisterProc0ints2FieldGpio22edgelowMask  = 0x4000000
)

func (r *RegisterProc0ints2Type) GetGpio22edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints2FieldGpio22edgelowMask) != 0
}

const (
	RegisterProc0ints2FieldGpio22edgehighShift = 27
	RegisterProc0ints2FieldGpio22edgehighMask  = 0x8000000
)

func (r *RegisterProc0ints2Type) GetGpio22edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints2FieldGpio22edgehighMask) != 0
}

const (
	RegisterProc0ints2FieldGpio23levellowShift = 28
	RegisterProc0ints2FieldGpio23levellowMask  = 0x10000000
)

func (r *RegisterProc0ints2Type) GetGpio23levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints2FieldGpio23levellowMask) != 0
}

const (
	RegisterProc0ints2FieldGpio23levelhighShift = 29
	RegisterProc0ints2FieldGpio23levelhighMask  = 0x20000000
)

func (r *RegisterProc0ints2Type) GetGpio23levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints2FieldGpio23levelhighMask) != 0
}

const (
	RegisterProc0ints2FieldGpio23edgelowShift = 30
	RegisterProc0ints2FieldGpio23edgelowMask  = 0x40000000
)

func (r *RegisterProc0ints2Type) GetGpio23edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints2FieldGpio23edgelowMask) != 0
}

const (
	RegisterProc0ints2FieldGpio23edgehighShift = 31
	RegisterProc0ints2FieldGpio23edgehighMask  = 0x80000000
)

func (r *RegisterProc0ints2Type) GetGpio23edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints2FieldGpio23edgehighMask) != 0
}

// RegisterProc0ints3Type Interrupt status after masking & forcing for proc0
type RegisterProc0ints3Type uint32

func (r *RegisterProc0ints3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProc0ints3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProc0ints3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProc0ints3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProc0ints3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProc0ints3FieldGpio24levellowShift = 0
	RegisterProc0ints3FieldGpio24levellowMask  = 0x1
)

func (r *RegisterProc0ints3Type) GetGpio24levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints3FieldGpio24levellowMask) != 0
}

const (
	RegisterProc0ints3FieldGpio24levelhighShift = 1
	RegisterProc0ints3FieldGpio24levelhighMask  = 0x2
)

func (r *RegisterProc0ints3Type) GetGpio24levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints3FieldGpio24levelhighMask) != 0
}

const (
	RegisterProc0ints3FieldGpio24edgelowShift = 2
	RegisterProc0ints3FieldGpio24edgelowMask  = 0x4
)

func (r *RegisterProc0ints3Type) GetGpio24edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints3FieldGpio24edgelowMask) != 0
}

const (
	RegisterProc0ints3FieldGpio24edgehighShift = 3
	RegisterProc0ints3FieldGpio24edgehighMask  = 0x8
)

func (r *RegisterProc0ints3Type) GetGpio24edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints3FieldGpio24edgehighMask) != 0
}

const (
	RegisterProc0ints3FieldGpio25levellowShift = 4
	RegisterProc0ints3FieldGpio25levellowMask  = 0x10
)

func (r *RegisterProc0ints3Type) GetGpio25levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints3FieldGpio25levellowMask) != 0
}

const (
	RegisterProc0ints3FieldGpio25levelhighShift = 5
	RegisterProc0ints3FieldGpio25levelhighMask  = 0x20
)

func (r *RegisterProc0ints3Type) GetGpio25levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints3FieldGpio25levelhighMask) != 0
}

const (
	RegisterProc0ints3FieldGpio25edgelowShift = 6
	RegisterProc0ints3FieldGpio25edgelowMask  = 0x40
)

func (r *RegisterProc0ints3Type) GetGpio25edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints3FieldGpio25edgelowMask) != 0
}

const (
	RegisterProc0ints3FieldGpio25edgehighShift = 7
	RegisterProc0ints3FieldGpio25edgehighMask  = 0x80
)

func (r *RegisterProc0ints3Type) GetGpio25edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints3FieldGpio25edgehighMask) != 0
}

const (
	RegisterProc0ints3FieldGpio26levellowShift = 8
	RegisterProc0ints3FieldGpio26levellowMask  = 0x100
)

func (r *RegisterProc0ints3Type) GetGpio26levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints3FieldGpio26levellowMask) != 0
}

const (
	RegisterProc0ints3FieldGpio26levelhighShift = 9
	RegisterProc0ints3FieldGpio26levelhighMask  = 0x200
)

func (r *RegisterProc0ints3Type) GetGpio26levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints3FieldGpio26levelhighMask) != 0
}

const (
	RegisterProc0ints3FieldGpio26edgelowShift = 10
	RegisterProc0ints3FieldGpio26edgelowMask  = 0x400
)

func (r *RegisterProc0ints3Type) GetGpio26edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints3FieldGpio26edgelowMask) != 0
}

const (
	RegisterProc0ints3FieldGpio26edgehighShift = 11
	RegisterProc0ints3FieldGpio26edgehighMask  = 0x800
)

func (r *RegisterProc0ints3Type) GetGpio26edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints3FieldGpio26edgehighMask) != 0
}

const (
	RegisterProc0ints3FieldGpio27levellowShift = 12
	RegisterProc0ints3FieldGpio27levellowMask  = 0x1000
)

func (r *RegisterProc0ints3Type) GetGpio27levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints3FieldGpio27levellowMask) != 0
}

const (
	RegisterProc0ints3FieldGpio27levelhighShift = 13
	RegisterProc0ints3FieldGpio27levelhighMask  = 0x2000
)

func (r *RegisterProc0ints3Type) GetGpio27levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints3FieldGpio27levelhighMask) != 0
}

const (
	RegisterProc0ints3FieldGpio27edgelowShift = 14
	RegisterProc0ints3FieldGpio27edgelowMask  = 0x4000
)

func (r *RegisterProc0ints3Type) GetGpio27edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints3FieldGpio27edgelowMask) != 0
}

const (
	RegisterProc0ints3FieldGpio27edgehighShift = 15
	RegisterProc0ints3FieldGpio27edgehighMask  = 0x8000
)

func (r *RegisterProc0ints3Type) GetGpio27edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints3FieldGpio27edgehighMask) != 0
}

const (
	RegisterProc0ints3FieldGpio28levellowShift = 16
	RegisterProc0ints3FieldGpio28levellowMask  = 0x10000
)

func (r *RegisterProc0ints3Type) GetGpio28levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints3FieldGpio28levellowMask) != 0
}

const (
	RegisterProc0ints3FieldGpio28levelhighShift = 17
	RegisterProc0ints3FieldGpio28levelhighMask  = 0x20000
)

func (r *RegisterProc0ints3Type) GetGpio28levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints3FieldGpio28levelhighMask) != 0
}

const (
	RegisterProc0ints3FieldGpio28edgelowShift = 18
	RegisterProc0ints3FieldGpio28edgelowMask  = 0x40000
)

func (r *RegisterProc0ints3Type) GetGpio28edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints3FieldGpio28edgelowMask) != 0
}

const (
	RegisterProc0ints3FieldGpio28edgehighShift = 19
	RegisterProc0ints3FieldGpio28edgehighMask  = 0x80000
)

func (r *RegisterProc0ints3Type) GetGpio28edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints3FieldGpio28edgehighMask) != 0
}

const (
	RegisterProc0ints3FieldGpio29levellowShift = 20
	RegisterProc0ints3FieldGpio29levellowMask  = 0x100000
)

func (r *RegisterProc0ints3Type) GetGpio29levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints3FieldGpio29levellowMask) != 0
}

const (
	RegisterProc0ints3FieldGpio29levelhighShift = 21
	RegisterProc0ints3FieldGpio29levelhighMask  = 0x200000
)

func (r *RegisterProc0ints3Type) GetGpio29levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints3FieldGpio29levelhighMask) != 0
}

const (
	RegisterProc0ints3FieldGpio29edgelowShift = 22
	RegisterProc0ints3FieldGpio29edgelowMask  = 0x400000
)

func (r *RegisterProc0ints3Type) GetGpio29edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints3FieldGpio29edgelowMask) != 0
}

const (
	RegisterProc0ints3FieldGpio29edgehighShift = 23
	RegisterProc0ints3FieldGpio29edgehighMask  = 0x800000
)

func (r *RegisterProc0ints3Type) GetGpio29edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc0ints3FieldGpio29edgehighMask) != 0
}

// RegisterProc1inte0Type Interrupt Enable for proc1
type RegisterProc1inte0Type uint32

func (r *RegisterProc1inte0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProc1inte0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProc1inte0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProc1inte0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProc1inte0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProc1inte0FieldGpio0levellowShift = 0
	RegisterProc1inte0FieldGpio0levellowMask  = 0x1
)

func (r *RegisterProc1inte0Type) GetGpio0levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte0FieldGpio0levellowMask) != 0
}

func (r *RegisterProc1inte0Type) SetGpio0levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte0FieldGpio0levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte0FieldGpio0levellowMask)
	}
}

const (
	RegisterProc1inte0FieldGpio0levelhighShift = 1
	RegisterProc1inte0FieldGpio0levelhighMask  = 0x2
)

func (r *RegisterProc1inte0Type) GetGpio0levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte0FieldGpio0levelhighMask) != 0
}

func (r *RegisterProc1inte0Type) SetGpio0levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte0FieldGpio0levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte0FieldGpio0levelhighMask)
	}
}

const (
	RegisterProc1inte0FieldGpio0edgelowShift = 2
	RegisterProc1inte0FieldGpio0edgelowMask  = 0x4
)

func (r *RegisterProc1inte0Type) GetGpio0edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte0FieldGpio0edgelowMask) != 0
}

func (r *RegisterProc1inte0Type) SetGpio0edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte0FieldGpio0edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte0FieldGpio0edgelowMask)
	}
}

const (
	RegisterProc1inte0FieldGpio0edgehighShift = 3
	RegisterProc1inte0FieldGpio0edgehighMask  = 0x8
)

func (r *RegisterProc1inte0Type) GetGpio0edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte0FieldGpio0edgehighMask) != 0
}

func (r *RegisterProc1inte0Type) SetGpio0edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte0FieldGpio0edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte0FieldGpio0edgehighMask)
	}
}

const (
	RegisterProc1inte0FieldGpio1levellowShift = 4
	RegisterProc1inte0FieldGpio1levellowMask  = 0x10
)

func (r *RegisterProc1inte0Type) GetGpio1levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte0FieldGpio1levellowMask) != 0
}

func (r *RegisterProc1inte0Type) SetGpio1levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte0FieldGpio1levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte0FieldGpio1levellowMask)
	}
}

const (
	RegisterProc1inte0FieldGpio1levelhighShift = 5
	RegisterProc1inte0FieldGpio1levelhighMask  = 0x20
)

func (r *RegisterProc1inte0Type) GetGpio1levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte0FieldGpio1levelhighMask) != 0
}

func (r *RegisterProc1inte0Type) SetGpio1levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte0FieldGpio1levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte0FieldGpio1levelhighMask)
	}
}

const (
	RegisterProc1inte0FieldGpio1edgelowShift = 6
	RegisterProc1inte0FieldGpio1edgelowMask  = 0x40
)

func (r *RegisterProc1inte0Type) GetGpio1edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte0FieldGpio1edgelowMask) != 0
}

func (r *RegisterProc1inte0Type) SetGpio1edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte0FieldGpio1edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte0FieldGpio1edgelowMask)
	}
}

const (
	RegisterProc1inte0FieldGpio1edgehighShift = 7
	RegisterProc1inte0FieldGpio1edgehighMask  = 0x80
)

func (r *RegisterProc1inte0Type) GetGpio1edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte0FieldGpio1edgehighMask) != 0
}

func (r *RegisterProc1inte0Type) SetGpio1edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte0FieldGpio1edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte0FieldGpio1edgehighMask)
	}
}

const (
	RegisterProc1inte0FieldGpio2levellowShift = 8
	RegisterProc1inte0FieldGpio2levellowMask  = 0x100
)

func (r *RegisterProc1inte0Type) GetGpio2levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte0FieldGpio2levellowMask) != 0
}

func (r *RegisterProc1inte0Type) SetGpio2levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte0FieldGpio2levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte0FieldGpio2levellowMask)
	}
}

const (
	RegisterProc1inte0FieldGpio2levelhighShift = 9
	RegisterProc1inte0FieldGpio2levelhighMask  = 0x200
)

func (r *RegisterProc1inte0Type) GetGpio2levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte0FieldGpio2levelhighMask) != 0
}

func (r *RegisterProc1inte0Type) SetGpio2levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte0FieldGpio2levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte0FieldGpio2levelhighMask)
	}
}

const (
	RegisterProc1inte0FieldGpio2edgelowShift = 10
	RegisterProc1inte0FieldGpio2edgelowMask  = 0x400
)

func (r *RegisterProc1inte0Type) GetGpio2edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte0FieldGpio2edgelowMask) != 0
}

func (r *RegisterProc1inte0Type) SetGpio2edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte0FieldGpio2edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte0FieldGpio2edgelowMask)
	}
}

const (
	RegisterProc1inte0FieldGpio2edgehighShift = 11
	RegisterProc1inte0FieldGpio2edgehighMask  = 0x800
)

func (r *RegisterProc1inte0Type) GetGpio2edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte0FieldGpio2edgehighMask) != 0
}

func (r *RegisterProc1inte0Type) SetGpio2edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte0FieldGpio2edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte0FieldGpio2edgehighMask)
	}
}

const (
	RegisterProc1inte0FieldGpio3levellowShift = 12
	RegisterProc1inte0FieldGpio3levellowMask  = 0x1000
)

func (r *RegisterProc1inte0Type) GetGpio3levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte0FieldGpio3levellowMask) != 0
}

func (r *RegisterProc1inte0Type) SetGpio3levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte0FieldGpio3levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte0FieldGpio3levellowMask)
	}
}

const (
	RegisterProc1inte0FieldGpio3levelhighShift = 13
	RegisterProc1inte0FieldGpio3levelhighMask  = 0x2000
)

func (r *RegisterProc1inte0Type) GetGpio3levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte0FieldGpio3levelhighMask) != 0
}

func (r *RegisterProc1inte0Type) SetGpio3levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte0FieldGpio3levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte0FieldGpio3levelhighMask)
	}
}

const (
	RegisterProc1inte0FieldGpio3edgelowShift = 14
	RegisterProc1inte0FieldGpio3edgelowMask  = 0x4000
)

func (r *RegisterProc1inte0Type) GetGpio3edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte0FieldGpio3edgelowMask) != 0
}

func (r *RegisterProc1inte0Type) SetGpio3edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte0FieldGpio3edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte0FieldGpio3edgelowMask)
	}
}

const (
	RegisterProc1inte0FieldGpio3edgehighShift = 15
	RegisterProc1inte0FieldGpio3edgehighMask  = 0x8000
)

func (r *RegisterProc1inte0Type) GetGpio3edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte0FieldGpio3edgehighMask) != 0
}

func (r *RegisterProc1inte0Type) SetGpio3edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte0FieldGpio3edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte0FieldGpio3edgehighMask)
	}
}

const (
	RegisterProc1inte0FieldGpio4levellowShift = 16
	RegisterProc1inte0FieldGpio4levellowMask  = 0x10000
)

func (r *RegisterProc1inte0Type) GetGpio4levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte0FieldGpio4levellowMask) != 0
}

func (r *RegisterProc1inte0Type) SetGpio4levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte0FieldGpio4levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte0FieldGpio4levellowMask)
	}
}

const (
	RegisterProc1inte0FieldGpio4levelhighShift = 17
	RegisterProc1inte0FieldGpio4levelhighMask  = 0x20000
)

func (r *RegisterProc1inte0Type) GetGpio4levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte0FieldGpio4levelhighMask) != 0
}

func (r *RegisterProc1inte0Type) SetGpio4levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte0FieldGpio4levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte0FieldGpio4levelhighMask)
	}
}

const (
	RegisterProc1inte0FieldGpio4edgelowShift = 18
	RegisterProc1inte0FieldGpio4edgelowMask  = 0x40000
)

func (r *RegisterProc1inte0Type) GetGpio4edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte0FieldGpio4edgelowMask) != 0
}

func (r *RegisterProc1inte0Type) SetGpio4edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte0FieldGpio4edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte0FieldGpio4edgelowMask)
	}
}

const (
	RegisterProc1inte0FieldGpio4edgehighShift = 19
	RegisterProc1inte0FieldGpio4edgehighMask  = 0x80000
)

func (r *RegisterProc1inte0Type) GetGpio4edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte0FieldGpio4edgehighMask) != 0
}

func (r *RegisterProc1inte0Type) SetGpio4edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte0FieldGpio4edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte0FieldGpio4edgehighMask)
	}
}

const (
	RegisterProc1inte0FieldGpio5levellowShift = 20
	RegisterProc1inte0FieldGpio5levellowMask  = 0x100000
)

func (r *RegisterProc1inte0Type) GetGpio5levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte0FieldGpio5levellowMask) != 0
}

func (r *RegisterProc1inte0Type) SetGpio5levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte0FieldGpio5levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte0FieldGpio5levellowMask)
	}
}

const (
	RegisterProc1inte0FieldGpio5levelhighShift = 21
	RegisterProc1inte0FieldGpio5levelhighMask  = 0x200000
)

func (r *RegisterProc1inte0Type) GetGpio5levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte0FieldGpio5levelhighMask) != 0
}

func (r *RegisterProc1inte0Type) SetGpio5levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte0FieldGpio5levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte0FieldGpio5levelhighMask)
	}
}

const (
	RegisterProc1inte0FieldGpio5edgelowShift = 22
	RegisterProc1inte0FieldGpio5edgelowMask  = 0x400000
)

func (r *RegisterProc1inte0Type) GetGpio5edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte0FieldGpio5edgelowMask) != 0
}

func (r *RegisterProc1inte0Type) SetGpio5edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte0FieldGpio5edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte0FieldGpio5edgelowMask)
	}
}

const (
	RegisterProc1inte0FieldGpio5edgehighShift = 23
	RegisterProc1inte0FieldGpio5edgehighMask  = 0x800000
)

func (r *RegisterProc1inte0Type) GetGpio5edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte0FieldGpio5edgehighMask) != 0
}

func (r *RegisterProc1inte0Type) SetGpio5edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte0FieldGpio5edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte0FieldGpio5edgehighMask)
	}
}

const (
	RegisterProc1inte0FieldGpio6levellowShift = 24
	RegisterProc1inte0FieldGpio6levellowMask  = 0x1000000
)

func (r *RegisterProc1inte0Type) GetGpio6levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte0FieldGpio6levellowMask) != 0
}

func (r *RegisterProc1inte0Type) SetGpio6levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte0FieldGpio6levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte0FieldGpio6levellowMask)
	}
}

const (
	RegisterProc1inte0FieldGpio6levelhighShift = 25
	RegisterProc1inte0FieldGpio6levelhighMask  = 0x2000000
)

func (r *RegisterProc1inte0Type) GetGpio6levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte0FieldGpio6levelhighMask) != 0
}

func (r *RegisterProc1inte0Type) SetGpio6levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte0FieldGpio6levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte0FieldGpio6levelhighMask)
	}
}

const (
	RegisterProc1inte0FieldGpio6edgelowShift = 26
	RegisterProc1inte0FieldGpio6edgelowMask  = 0x4000000
)

func (r *RegisterProc1inte0Type) GetGpio6edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte0FieldGpio6edgelowMask) != 0
}

func (r *RegisterProc1inte0Type) SetGpio6edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte0FieldGpio6edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte0FieldGpio6edgelowMask)
	}
}

const (
	RegisterProc1inte0FieldGpio6edgehighShift = 27
	RegisterProc1inte0FieldGpio6edgehighMask  = 0x8000000
)

func (r *RegisterProc1inte0Type) GetGpio6edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte0FieldGpio6edgehighMask) != 0
}

func (r *RegisterProc1inte0Type) SetGpio6edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte0FieldGpio6edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte0FieldGpio6edgehighMask)
	}
}

const (
	RegisterProc1inte0FieldGpio7levellowShift = 28
	RegisterProc1inte0FieldGpio7levellowMask  = 0x10000000
)

func (r *RegisterProc1inte0Type) GetGpio7levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte0FieldGpio7levellowMask) != 0
}

func (r *RegisterProc1inte0Type) SetGpio7levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte0FieldGpio7levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte0FieldGpio7levellowMask)
	}
}

const (
	RegisterProc1inte0FieldGpio7levelhighShift = 29
	RegisterProc1inte0FieldGpio7levelhighMask  = 0x20000000
)

func (r *RegisterProc1inte0Type) GetGpio7levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte0FieldGpio7levelhighMask) != 0
}

func (r *RegisterProc1inte0Type) SetGpio7levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte0FieldGpio7levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte0FieldGpio7levelhighMask)
	}
}

const (
	RegisterProc1inte0FieldGpio7edgelowShift = 30
	RegisterProc1inte0FieldGpio7edgelowMask  = 0x40000000
)

func (r *RegisterProc1inte0Type) GetGpio7edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte0FieldGpio7edgelowMask) != 0
}

func (r *RegisterProc1inte0Type) SetGpio7edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte0FieldGpio7edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte0FieldGpio7edgelowMask)
	}
}

const (
	RegisterProc1inte0FieldGpio7edgehighShift = 31
	RegisterProc1inte0FieldGpio7edgehighMask  = 0x80000000
)

func (r *RegisterProc1inte0Type) GetGpio7edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte0FieldGpio7edgehighMask) != 0
}

func (r *RegisterProc1inte0Type) SetGpio7edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte0FieldGpio7edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte0FieldGpio7edgehighMask)
	}
}

// RegisterProc1inte1Type Interrupt Enable for proc1
type RegisterProc1inte1Type uint32

func (r *RegisterProc1inte1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProc1inte1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProc1inte1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProc1inte1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProc1inte1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProc1inte1FieldGpio8levellowShift = 0
	RegisterProc1inte1FieldGpio8levellowMask  = 0x1
)

func (r *RegisterProc1inte1Type) GetGpio8levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte1FieldGpio8levellowMask) != 0
}

func (r *RegisterProc1inte1Type) SetGpio8levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte1FieldGpio8levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte1FieldGpio8levellowMask)
	}
}

const (
	RegisterProc1inte1FieldGpio8levelhighShift = 1
	RegisterProc1inte1FieldGpio8levelhighMask  = 0x2
)

func (r *RegisterProc1inte1Type) GetGpio8levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte1FieldGpio8levelhighMask) != 0
}

func (r *RegisterProc1inte1Type) SetGpio8levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte1FieldGpio8levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte1FieldGpio8levelhighMask)
	}
}

const (
	RegisterProc1inte1FieldGpio8edgelowShift = 2
	RegisterProc1inte1FieldGpio8edgelowMask  = 0x4
)

func (r *RegisterProc1inte1Type) GetGpio8edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte1FieldGpio8edgelowMask) != 0
}

func (r *RegisterProc1inte1Type) SetGpio8edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte1FieldGpio8edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte1FieldGpio8edgelowMask)
	}
}

const (
	RegisterProc1inte1FieldGpio8edgehighShift = 3
	RegisterProc1inte1FieldGpio8edgehighMask  = 0x8
)

func (r *RegisterProc1inte1Type) GetGpio8edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte1FieldGpio8edgehighMask) != 0
}

func (r *RegisterProc1inte1Type) SetGpio8edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte1FieldGpio8edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte1FieldGpio8edgehighMask)
	}
}

const (
	RegisterProc1inte1FieldGpio9levellowShift = 4
	RegisterProc1inte1FieldGpio9levellowMask  = 0x10
)

func (r *RegisterProc1inte1Type) GetGpio9levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte1FieldGpio9levellowMask) != 0
}

func (r *RegisterProc1inte1Type) SetGpio9levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte1FieldGpio9levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte1FieldGpio9levellowMask)
	}
}

const (
	RegisterProc1inte1FieldGpio9levelhighShift = 5
	RegisterProc1inte1FieldGpio9levelhighMask  = 0x20
)

func (r *RegisterProc1inte1Type) GetGpio9levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte1FieldGpio9levelhighMask) != 0
}

func (r *RegisterProc1inte1Type) SetGpio9levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte1FieldGpio9levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte1FieldGpio9levelhighMask)
	}
}

const (
	RegisterProc1inte1FieldGpio9edgelowShift = 6
	RegisterProc1inte1FieldGpio9edgelowMask  = 0x40
)

func (r *RegisterProc1inte1Type) GetGpio9edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte1FieldGpio9edgelowMask) != 0
}

func (r *RegisterProc1inte1Type) SetGpio9edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte1FieldGpio9edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte1FieldGpio9edgelowMask)
	}
}

const (
	RegisterProc1inte1FieldGpio9edgehighShift = 7
	RegisterProc1inte1FieldGpio9edgehighMask  = 0x80
)

func (r *RegisterProc1inte1Type) GetGpio9edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte1FieldGpio9edgehighMask) != 0
}

func (r *RegisterProc1inte1Type) SetGpio9edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte1FieldGpio9edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte1FieldGpio9edgehighMask)
	}
}

const (
	RegisterProc1inte1FieldGpio10levellowShift = 8
	RegisterProc1inte1FieldGpio10levellowMask  = 0x100
)

func (r *RegisterProc1inte1Type) GetGpio10levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte1FieldGpio10levellowMask) != 0
}

func (r *RegisterProc1inte1Type) SetGpio10levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte1FieldGpio10levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte1FieldGpio10levellowMask)
	}
}

const (
	RegisterProc1inte1FieldGpio10levelhighShift = 9
	RegisterProc1inte1FieldGpio10levelhighMask  = 0x200
)

func (r *RegisterProc1inte1Type) GetGpio10levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte1FieldGpio10levelhighMask) != 0
}

func (r *RegisterProc1inte1Type) SetGpio10levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte1FieldGpio10levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte1FieldGpio10levelhighMask)
	}
}

const (
	RegisterProc1inte1FieldGpio10edgelowShift = 10
	RegisterProc1inte1FieldGpio10edgelowMask  = 0x400
)

func (r *RegisterProc1inte1Type) GetGpio10edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte1FieldGpio10edgelowMask) != 0
}

func (r *RegisterProc1inte1Type) SetGpio10edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte1FieldGpio10edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte1FieldGpio10edgelowMask)
	}
}

const (
	RegisterProc1inte1FieldGpio10edgehighShift = 11
	RegisterProc1inte1FieldGpio10edgehighMask  = 0x800
)

func (r *RegisterProc1inte1Type) GetGpio10edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte1FieldGpio10edgehighMask) != 0
}

func (r *RegisterProc1inte1Type) SetGpio10edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte1FieldGpio10edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte1FieldGpio10edgehighMask)
	}
}

const (
	RegisterProc1inte1FieldGpio11levellowShift = 12
	RegisterProc1inte1FieldGpio11levellowMask  = 0x1000
)

func (r *RegisterProc1inte1Type) GetGpio11levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte1FieldGpio11levellowMask) != 0
}

func (r *RegisterProc1inte1Type) SetGpio11levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte1FieldGpio11levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte1FieldGpio11levellowMask)
	}
}

const (
	RegisterProc1inte1FieldGpio11levelhighShift = 13
	RegisterProc1inte1FieldGpio11levelhighMask  = 0x2000
)

func (r *RegisterProc1inte1Type) GetGpio11levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte1FieldGpio11levelhighMask) != 0
}

func (r *RegisterProc1inte1Type) SetGpio11levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte1FieldGpio11levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte1FieldGpio11levelhighMask)
	}
}

const (
	RegisterProc1inte1FieldGpio11edgelowShift = 14
	RegisterProc1inte1FieldGpio11edgelowMask  = 0x4000
)

func (r *RegisterProc1inte1Type) GetGpio11edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte1FieldGpio11edgelowMask) != 0
}

func (r *RegisterProc1inte1Type) SetGpio11edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte1FieldGpio11edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte1FieldGpio11edgelowMask)
	}
}

const (
	RegisterProc1inte1FieldGpio11edgehighShift = 15
	RegisterProc1inte1FieldGpio11edgehighMask  = 0x8000
)

func (r *RegisterProc1inte1Type) GetGpio11edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte1FieldGpio11edgehighMask) != 0
}

func (r *RegisterProc1inte1Type) SetGpio11edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte1FieldGpio11edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte1FieldGpio11edgehighMask)
	}
}

const (
	RegisterProc1inte1FieldGpio12levellowShift = 16
	RegisterProc1inte1FieldGpio12levellowMask  = 0x10000
)

func (r *RegisterProc1inte1Type) GetGpio12levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte1FieldGpio12levellowMask) != 0
}

func (r *RegisterProc1inte1Type) SetGpio12levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte1FieldGpio12levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte1FieldGpio12levellowMask)
	}
}

const (
	RegisterProc1inte1FieldGpio12levelhighShift = 17
	RegisterProc1inte1FieldGpio12levelhighMask  = 0x20000
)

func (r *RegisterProc1inte1Type) GetGpio12levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte1FieldGpio12levelhighMask) != 0
}

func (r *RegisterProc1inte1Type) SetGpio12levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte1FieldGpio12levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte1FieldGpio12levelhighMask)
	}
}

const (
	RegisterProc1inte1FieldGpio12edgelowShift = 18
	RegisterProc1inte1FieldGpio12edgelowMask  = 0x40000
)

func (r *RegisterProc1inte1Type) GetGpio12edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte1FieldGpio12edgelowMask) != 0
}

func (r *RegisterProc1inte1Type) SetGpio12edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte1FieldGpio12edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte1FieldGpio12edgelowMask)
	}
}

const (
	RegisterProc1inte1FieldGpio12edgehighShift = 19
	RegisterProc1inte1FieldGpio12edgehighMask  = 0x80000
)

func (r *RegisterProc1inte1Type) GetGpio12edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte1FieldGpio12edgehighMask) != 0
}

func (r *RegisterProc1inte1Type) SetGpio12edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte1FieldGpio12edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte1FieldGpio12edgehighMask)
	}
}

const (
	RegisterProc1inte1FieldGpio13levellowShift = 20
	RegisterProc1inte1FieldGpio13levellowMask  = 0x100000
)

func (r *RegisterProc1inte1Type) GetGpio13levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte1FieldGpio13levellowMask) != 0
}

func (r *RegisterProc1inte1Type) SetGpio13levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte1FieldGpio13levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte1FieldGpio13levellowMask)
	}
}

const (
	RegisterProc1inte1FieldGpio13levelhighShift = 21
	RegisterProc1inte1FieldGpio13levelhighMask  = 0x200000
)

func (r *RegisterProc1inte1Type) GetGpio13levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte1FieldGpio13levelhighMask) != 0
}

func (r *RegisterProc1inte1Type) SetGpio13levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte1FieldGpio13levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte1FieldGpio13levelhighMask)
	}
}

const (
	RegisterProc1inte1FieldGpio13edgelowShift = 22
	RegisterProc1inte1FieldGpio13edgelowMask  = 0x400000
)

func (r *RegisterProc1inte1Type) GetGpio13edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte1FieldGpio13edgelowMask) != 0
}

func (r *RegisterProc1inte1Type) SetGpio13edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte1FieldGpio13edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte1FieldGpio13edgelowMask)
	}
}

const (
	RegisterProc1inte1FieldGpio13edgehighShift = 23
	RegisterProc1inte1FieldGpio13edgehighMask  = 0x800000
)

func (r *RegisterProc1inte1Type) GetGpio13edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte1FieldGpio13edgehighMask) != 0
}

func (r *RegisterProc1inte1Type) SetGpio13edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte1FieldGpio13edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte1FieldGpio13edgehighMask)
	}
}

const (
	RegisterProc1inte1FieldGpio14levellowShift = 24
	RegisterProc1inte1FieldGpio14levellowMask  = 0x1000000
)

func (r *RegisterProc1inte1Type) GetGpio14levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte1FieldGpio14levellowMask) != 0
}

func (r *RegisterProc1inte1Type) SetGpio14levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte1FieldGpio14levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte1FieldGpio14levellowMask)
	}
}

const (
	RegisterProc1inte1FieldGpio14levelhighShift = 25
	RegisterProc1inte1FieldGpio14levelhighMask  = 0x2000000
)

func (r *RegisterProc1inte1Type) GetGpio14levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte1FieldGpio14levelhighMask) != 0
}

func (r *RegisterProc1inte1Type) SetGpio14levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte1FieldGpio14levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte1FieldGpio14levelhighMask)
	}
}

const (
	RegisterProc1inte1FieldGpio14edgelowShift = 26
	RegisterProc1inte1FieldGpio14edgelowMask  = 0x4000000
)

func (r *RegisterProc1inte1Type) GetGpio14edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte1FieldGpio14edgelowMask) != 0
}

func (r *RegisterProc1inte1Type) SetGpio14edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte1FieldGpio14edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte1FieldGpio14edgelowMask)
	}
}

const (
	RegisterProc1inte1FieldGpio14edgehighShift = 27
	RegisterProc1inte1FieldGpio14edgehighMask  = 0x8000000
)

func (r *RegisterProc1inte1Type) GetGpio14edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte1FieldGpio14edgehighMask) != 0
}

func (r *RegisterProc1inte1Type) SetGpio14edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte1FieldGpio14edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte1FieldGpio14edgehighMask)
	}
}

const (
	RegisterProc1inte1FieldGpio15levellowShift = 28
	RegisterProc1inte1FieldGpio15levellowMask  = 0x10000000
)

func (r *RegisterProc1inte1Type) GetGpio15levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte1FieldGpio15levellowMask) != 0
}

func (r *RegisterProc1inte1Type) SetGpio15levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte1FieldGpio15levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte1FieldGpio15levellowMask)
	}
}

const (
	RegisterProc1inte1FieldGpio15levelhighShift = 29
	RegisterProc1inte1FieldGpio15levelhighMask  = 0x20000000
)

func (r *RegisterProc1inte1Type) GetGpio15levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte1FieldGpio15levelhighMask) != 0
}

func (r *RegisterProc1inte1Type) SetGpio15levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte1FieldGpio15levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte1FieldGpio15levelhighMask)
	}
}

const (
	RegisterProc1inte1FieldGpio15edgelowShift = 30
	RegisterProc1inte1FieldGpio15edgelowMask  = 0x40000000
)

func (r *RegisterProc1inte1Type) GetGpio15edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte1FieldGpio15edgelowMask) != 0
}

func (r *RegisterProc1inte1Type) SetGpio15edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte1FieldGpio15edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte1FieldGpio15edgelowMask)
	}
}

const (
	RegisterProc1inte1FieldGpio15edgehighShift = 31
	RegisterProc1inte1FieldGpio15edgehighMask  = 0x80000000
)

func (r *RegisterProc1inte1Type) GetGpio15edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte1FieldGpio15edgehighMask) != 0
}

func (r *RegisterProc1inte1Type) SetGpio15edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte1FieldGpio15edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte1FieldGpio15edgehighMask)
	}
}

// RegisterProc1inte2Type Interrupt Enable for proc1
type RegisterProc1inte2Type uint32

func (r *RegisterProc1inte2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProc1inte2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProc1inte2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProc1inte2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProc1inte2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProc1inte2FieldGpio16levellowShift = 0
	RegisterProc1inte2FieldGpio16levellowMask  = 0x1
)

func (r *RegisterProc1inte2Type) GetGpio16levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte2FieldGpio16levellowMask) != 0
}

func (r *RegisterProc1inte2Type) SetGpio16levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte2FieldGpio16levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte2FieldGpio16levellowMask)
	}
}

const (
	RegisterProc1inte2FieldGpio16levelhighShift = 1
	RegisterProc1inte2FieldGpio16levelhighMask  = 0x2
)

func (r *RegisterProc1inte2Type) GetGpio16levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte2FieldGpio16levelhighMask) != 0
}

func (r *RegisterProc1inte2Type) SetGpio16levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte2FieldGpio16levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte2FieldGpio16levelhighMask)
	}
}

const (
	RegisterProc1inte2FieldGpio16edgelowShift = 2
	RegisterProc1inte2FieldGpio16edgelowMask  = 0x4
)

func (r *RegisterProc1inte2Type) GetGpio16edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte2FieldGpio16edgelowMask) != 0
}

func (r *RegisterProc1inte2Type) SetGpio16edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte2FieldGpio16edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte2FieldGpio16edgelowMask)
	}
}

const (
	RegisterProc1inte2FieldGpio16edgehighShift = 3
	RegisterProc1inte2FieldGpio16edgehighMask  = 0x8
)

func (r *RegisterProc1inte2Type) GetGpio16edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte2FieldGpio16edgehighMask) != 0
}

func (r *RegisterProc1inte2Type) SetGpio16edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte2FieldGpio16edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte2FieldGpio16edgehighMask)
	}
}

const (
	RegisterProc1inte2FieldGpio17levellowShift = 4
	RegisterProc1inte2FieldGpio17levellowMask  = 0x10
)

func (r *RegisterProc1inte2Type) GetGpio17levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte2FieldGpio17levellowMask) != 0
}

func (r *RegisterProc1inte2Type) SetGpio17levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte2FieldGpio17levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte2FieldGpio17levellowMask)
	}
}

const (
	RegisterProc1inte2FieldGpio17levelhighShift = 5
	RegisterProc1inte2FieldGpio17levelhighMask  = 0x20
)

func (r *RegisterProc1inte2Type) GetGpio17levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte2FieldGpio17levelhighMask) != 0
}

func (r *RegisterProc1inte2Type) SetGpio17levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte2FieldGpio17levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte2FieldGpio17levelhighMask)
	}
}

const (
	RegisterProc1inte2FieldGpio17edgelowShift = 6
	RegisterProc1inte2FieldGpio17edgelowMask  = 0x40
)

func (r *RegisterProc1inte2Type) GetGpio17edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte2FieldGpio17edgelowMask) != 0
}

func (r *RegisterProc1inte2Type) SetGpio17edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte2FieldGpio17edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte2FieldGpio17edgelowMask)
	}
}

const (
	RegisterProc1inte2FieldGpio17edgehighShift = 7
	RegisterProc1inte2FieldGpio17edgehighMask  = 0x80
)

func (r *RegisterProc1inte2Type) GetGpio17edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte2FieldGpio17edgehighMask) != 0
}

func (r *RegisterProc1inte2Type) SetGpio17edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte2FieldGpio17edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte2FieldGpio17edgehighMask)
	}
}

const (
	RegisterProc1inte2FieldGpio18levellowShift = 8
	RegisterProc1inte2FieldGpio18levellowMask  = 0x100
)

func (r *RegisterProc1inte2Type) GetGpio18levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte2FieldGpio18levellowMask) != 0
}

func (r *RegisterProc1inte2Type) SetGpio18levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte2FieldGpio18levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte2FieldGpio18levellowMask)
	}
}

const (
	RegisterProc1inte2FieldGpio18levelhighShift = 9
	RegisterProc1inte2FieldGpio18levelhighMask  = 0x200
)

func (r *RegisterProc1inte2Type) GetGpio18levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte2FieldGpio18levelhighMask) != 0
}

func (r *RegisterProc1inte2Type) SetGpio18levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte2FieldGpio18levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte2FieldGpio18levelhighMask)
	}
}

const (
	RegisterProc1inte2FieldGpio18edgelowShift = 10
	RegisterProc1inte2FieldGpio18edgelowMask  = 0x400
)

func (r *RegisterProc1inte2Type) GetGpio18edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte2FieldGpio18edgelowMask) != 0
}

func (r *RegisterProc1inte2Type) SetGpio18edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte2FieldGpio18edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte2FieldGpio18edgelowMask)
	}
}

const (
	RegisterProc1inte2FieldGpio18edgehighShift = 11
	RegisterProc1inte2FieldGpio18edgehighMask  = 0x800
)

func (r *RegisterProc1inte2Type) GetGpio18edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte2FieldGpio18edgehighMask) != 0
}

func (r *RegisterProc1inte2Type) SetGpio18edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte2FieldGpio18edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte2FieldGpio18edgehighMask)
	}
}

const (
	RegisterProc1inte2FieldGpio19levellowShift = 12
	RegisterProc1inte2FieldGpio19levellowMask  = 0x1000
)

func (r *RegisterProc1inte2Type) GetGpio19levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte2FieldGpio19levellowMask) != 0
}

func (r *RegisterProc1inte2Type) SetGpio19levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte2FieldGpio19levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte2FieldGpio19levellowMask)
	}
}

const (
	RegisterProc1inte2FieldGpio19levelhighShift = 13
	RegisterProc1inte2FieldGpio19levelhighMask  = 0x2000
)

func (r *RegisterProc1inte2Type) GetGpio19levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte2FieldGpio19levelhighMask) != 0
}

func (r *RegisterProc1inte2Type) SetGpio19levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte2FieldGpio19levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte2FieldGpio19levelhighMask)
	}
}

const (
	RegisterProc1inte2FieldGpio19edgelowShift = 14
	RegisterProc1inte2FieldGpio19edgelowMask  = 0x4000
)

func (r *RegisterProc1inte2Type) GetGpio19edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte2FieldGpio19edgelowMask) != 0
}

func (r *RegisterProc1inte2Type) SetGpio19edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte2FieldGpio19edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte2FieldGpio19edgelowMask)
	}
}

const (
	RegisterProc1inte2FieldGpio19edgehighShift = 15
	RegisterProc1inte2FieldGpio19edgehighMask  = 0x8000
)

func (r *RegisterProc1inte2Type) GetGpio19edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte2FieldGpio19edgehighMask) != 0
}

func (r *RegisterProc1inte2Type) SetGpio19edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte2FieldGpio19edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte2FieldGpio19edgehighMask)
	}
}

const (
	RegisterProc1inte2FieldGpio20levellowShift = 16
	RegisterProc1inte2FieldGpio20levellowMask  = 0x10000
)

func (r *RegisterProc1inte2Type) GetGpio20levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte2FieldGpio20levellowMask) != 0
}

func (r *RegisterProc1inte2Type) SetGpio20levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte2FieldGpio20levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte2FieldGpio20levellowMask)
	}
}

const (
	RegisterProc1inte2FieldGpio20levelhighShift = 17
	RegisterProc1inte2FieldGpio20levelhighMask  = 0x20000
)

func (r *RegisterProc1inte2Type) GetGpio20levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte2FieldGpio20levelhighMask) != 0
}

func (r *RegisterProc1inte2Type) SetGpio20levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte2FieldGpio20levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte2FieldGpio20levelhighMask)
	}
}

const (
	RegisterProc1inte2FieldGpio20edgelowShift = 18
	RegisterProc1inte2FieldGpio20edgelowMask  = 0x40000
)

func (r *RegisterProc1inte2Type) GetGpio20edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte2FieldGpio20edgelowMask) != 0
}

func (r *RegisterProc1inte2Type) SetGpio20edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte2FieldGpio20edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte2FieldGpio20edgelowMask)
	}
}

const (
	RegisterProc1inte2FieldGpio20edgehighShift = 19
	RegisterProc1inte2FieldGpio20edgehighMask  = 0x80000
)

func (r *RegisterProc1inte2Type) GetGpio20edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte2FieldGpio20edgehighMask) != 0
}

func (r *RegisterProc1inte2Type) SetGpio20edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte2FieldGpio20edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte2FieldGpio20edgehighMask)
	}
}

const (
	RegisterProc1inte2FieldGpio21levellowShift = 20
	RegisterProc1inte2FieldGpio21levellowMask  = 0x100000
)

func (r *RegisterProc1inte2Type) GetGpio21levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte2FieldGpio21levellowMask) != 0
}

func (r *RegisterProc1inte2Type) SetGpio21levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte2FieldGpio21levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte2FieldGpio21levellowMask)
	}
}

const (
	RegisterProc1inte2FieldGpio21levelhighShift = 21
	RegisterProc1inte2FieldGpio21levelhighMask  = 0x200000
)

func (r *RegisterProc1inte2Type) GetGpio21levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte2FieldGpio21levelhighMask) != 0
}

func (r *RegisterProc1inte2Type) SetGpio21levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte2FieldGpio21levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte2FieldGpio21levelhighMask)
	}
}

const (
	RegisterProc1inte2FieldGpio21edgelowShift = 22
	RegisterProc1inte2FieldGpio21edgelowMask  = 0x400000
)

func (r *RegisterProc1inte2Type) GetGpio21edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte2FieldGpio21edgelowMask) != 0
}

func (r *RegisterProc1inte2Type) SetGpio21edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte2FieldGpio21edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte2FieldGpio21edgelowMask)
	}
}

const (
	RegisterProc1inte2FieldGpio21edgehighShift = 23
	RegisterProc1inte2FieldGpio21edgehighMask  = 0x800000
)

func (r *RegisterProc1inte2Type) GetGpio21edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte2FieldGpio21edgehighMask) != 0
}

func (r *RegisterProc1inte2Type) SetGpio21edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte2FieldGpio21edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte2FieldGpio21edgehighMask)
	}
}

const (
	RegisterProc1inte2FieldGpio22levellowShift = 24
	RegisterProc1inte2FieldGpio22levellowMask  = 0x1000000
)

func (r *RegisterProc1inte2Type) GetGpio22levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte2FieldGpio22levellowMask) != 0
}

func (r *RegisterProc1inte2Type) SetGpio22levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte2FieldGpio22levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte2FieldGpio22levellowMask)
	}
}

const (
	RegisterProc1inte2FieldGpio22levelhighShift = 25
	RegisterProc1inte2FieldGpio22levelhighMask  = 0x2000000
)

func (r *RegisterProc1inte2Type) GetGpio22levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte2FieldGpio22levelhighMask) != 0
}

func (r *RegisterProc1inte2Type) SetGpio22levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte2FieldGpio22levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte2FieldGpio22levelhighMask)
	}
}

const (
	RegisterProc1inte2FieldGpio22edgelowShift = 26
	RegisterProc1inte2FieldGpio22edgelowMask  = 0x4000000
)

func (r *RegisterProc1inte2Type) GetGpio22edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte2FieldGpio22edgelowMask) != 0
}

func (r *RegisterProc1inte2Type) SetGpio22edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte2FieldGpio22edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte2FieldGpio22edgelowMask)
	}
}

const (
	RegisterProc1inte2FieldGpio22edgehighShift = 27
	RegisterProc1inte2FieldGpio22edgehighMask  = 0x8000000
)

func (r *RegisterProc1inte2Type) GetGpio22edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte2FieldGpio22edgehighMask) != 0
}

func (r *RegisterProc1inte2Type) SetGpio22edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte2FieldGpio22edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte2FieldGpio22edgehighMask)
	}
}

const (
	RegisterProc1inte2FieldGpio23levellowShift = 28
	RegisterProc1inte2FieldGpio23levellowMask  = 0x10000000
)

func (r *RegisterProc1inte2Type) GetGpio23levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte2FieldGpio23levellowMask) != 0
}

func (r *RegisterProc1inte2Type) SetGpio23levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte2FieldGpio23levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte2FieldGpio23levellowMask)
	}
}

const (
	RegisterProc1inte2FieldGpio23levelhighShift = 29
	RegisterProc1inte2FieldGpio23levelhighMask  = 0x20000000
)

func (r *RegisterProc1inte2Type) GetGpio23levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte2FieldGpio23levelhighMask) != 0
}

func (r *RegisterProc1inte2Type) SetGpio23levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte2FieldGpio23levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte2FieldGpio23levelhighMask)
	}
}

const (
	RegisterProc1inte2FieldGpio23edgelowShift = 30
	RegisterProc1inte2FieldGpio23edgelowMask  = 0x40000000
)

func (r *RegisterProc1inte2Type) GetGpio23edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte2FieldGpio23edgelowMask) != 0
}

func (r *RegisterProc1inte2Type) SetGpio23edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte2FieldGpio23edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte2FieldGpio23edgelowMask)
	}
}

const (
	RegisterProc1inte2FieldGpio23edgehighShift = 31
	RegisterProc1inte2FieldGpio23edgehighMask  = 0x80000000
)

func (r *RegisterProc1inte2Type) GetGpio23edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte2FieldGpio23edgehighMask) != 0
}

func (r *RegisterProc1inte2Type) SetGpio23edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte2FieldGpio23edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte2FieldGpio23edgehighMask)
	}
}

// RegisterProc1inte3Type Interrupt Enable for proc1
type RegisterProc1inte3Type uint32

func (r *RegisterProc1inte3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProc1inte3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProc1inte3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProc1inte3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProc1inte3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProc1inte3FieldGpio24levellowShift = 0
	RegisterProc1inte3FieldGpio24levellowMask  = 0x1
)

func (r *RegisterProc1inte3Type) GetGpio24levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte3FieldGpio24levellowMask) != 0
}

func (r *RegisterProc1inte3Type) SetGpio24levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte3FieldGpio24levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte3FieldGpio24levellowMask)
	}
}

const (
	RegisterProc1inte3FieldGpio24levelhighShift = 1
	RegisterProc1inte3FieldGpio24levelhighMask  = 0x2
)

func (r *RegisterProc1inte3Type) GetGpio24levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte3FieldGpio24levelhighMask) != 0
}

func (r *RegisterProc1inte3Type) SetGpio24levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte3FieldGpio24levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte3FieldGpio24levelhighMask)
	}
}

const (
	RegisterProc1inte3FieldGpio24edgelowShift = 2
	RegisterProc1inte3FieldGpio24edgelowMask  = 0x4
)

func (r *RegisterProc1inte3Type) GetGpio24edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte3FieldGpio24edgelowMask) != 0
}

func (r *RegisterProc1inte3Type) SetGpio24edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte3FieldGpio24edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte3FieldGpio24edgelowMask)
	}
}

const (
	RegisterProc1inte3FieldGpio24edgehighShift = 3
	RegisterProc1inte3FieldGpio24edgehighMask  = 0x8
)

func (r *RegisterProc1inte3Type) GetGpio24edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte3FieldGpio24edgehighMask) != 0
}

func (r *RegisterProc1inte3Type) SetGpio24edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte3FieldGpio24edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte3FieldGpio24edgehighMask)
	}
}

const (
	RegisterProc1inte3FieldGpio25levellowShift = 4
	RegisterProc1inte3FieldGpio25levellowMask  = 0x10
)

func (r *RegisterProc1inte3Type) GetGpio25levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte3FieldGpio25levellowMask) != 0
}

func (r *RegisterProc1inte3Type) SetGpio25levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte3FieldGpio25levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte3FieldGpio25levellowMask)
	}
}

const (
	RegisterProc1inte3FieldGpio25levelhighShift = 5
	RegisterProc1inte3FieldGpio25levelhighMask  = 0x20
)

func (r *RegisterProc1inte3Type) GetGpio25levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte3FieldGpio25levelhighMask) != 0
}

func (r *RegisterProc1inte3Type) SetGpio25levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte3FieldGpio25levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte3FieldGpio25levelhighMask)
	}
}

const (
	RegisterProc1inte3FieldGpio25edgelowShift = 6
	RegisterProc1inte3FieldGpio25edgelowMask  = 0x40
)

func (r *RegisterProc1inte3Type) GetGpio25edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte3FieldGpio25edgelowMask) != 0
}

func (r *RegisterProc1inte3Type) SetGpio25edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte3FieldGpio25edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte3FieldGpio25edgelowMask)
	}
}

const (
	RegisterProc1inte3FieldGpio25edgehighShift = 7
	RegisterProc1inte3FieldGpio25edgehighMask  = 0x80
)

func (r *RegisterProc1inte3Type) GetGpio25edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte3FieldGpio25edgehighMask) != 0
}

func (r *RegisterProc1inte3Type) SetGpio25edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte3FieldGpio25edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte3FieldGpio25edgehighMask)
	}
}

const (
	RegisterProc1inte3FieldGpio26levellowShift = 8
	RegisterProc1inte3FieldGpio26levellowMask  = 0x100
)

func (r *RegisterProc1inte3Type) GetGpio26levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte3FieldGpio26levellowMask) != 0
}

func (r *RegisterProc1inte3Type) SetGpio26levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte3FieldGpio26levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte3FieldGpio26levellowMask)
	}
}

const (
	RegisterProc1inte3FieldGpio26levelhighShift = 9
	RegisterProc1inte3FieldGpio26levelhighMask  = 0x200
)

func (r *RegisterProc1inte3Type) GetGpio26levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte3FieldGpio26levelhighMask) != 0
}

func (r *RegisterProc1inte3Type) SetGpio26levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte3FieldGpio26levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte3FieldGpio26levelhighMask)
	}
}

const (
	RegisterProc1inte3FieldGpio26edgelowShift = 10
	RegisterProc1inte3FieldGpio26edgelowMask  = 0x400
)

func (r *RegisterProc1inte3Type) GetGpio26edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte3FieldGpio26edgelowMask) != 0
}

func (r *RegisterProc1inte3Type) SetGpio26edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte3FieldGpio26edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte3FieldGpio26edgelowMask)
	}
}

const (
	RegisterProc1inte3FieldGpio26edgehighShift = 11
	RegisterProc1inte3FieldGpio26edgehighMask  = 0x800
)

func (r *RegisterProc1inte3Type) GetGpio26edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte3FieldGpio26edgehighMask) != 0
}

func (r *RegisterProc1inte3Type) SetGpio26edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte3FieldGpio26edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte3FieldGpio26edgehighMask)
	}
}

const (
	RegisterProc1inte3FieldGpio27levellowShift = 12
	RegisterProc1inte3FieldGpio27levellowMask  = 0x1000
)

func (r *RegisterProc1inte3Type) GetGpio27levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte3FieldGpio27levellowMask) != 0
}

func (r *RegisterProc1inte3Type) SetGpio27levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte3FieldGpio27levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte3FieldGpio27levellowMask)
	}
}

const (
	RegisterProc1inte3FieldGpio27levelhighShift = 13
	RegisterProc1inte3FieldGpio27levelhighMask  = 0x2000
)

func (r *RegisterProc1inte3Type) GetGpio27levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte3FieldGpio27levelhighMask) != 0
}

func (r *RegisterProc1inte3Type) SetGpio27levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte3FieldGpio27levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte3FieldGpio27levelhighMask)
	}
}

const (
	RegisterProc1inte3FieldGpio27edgelowShift = 14
	RegisterProc1inte3FieldGpio27edgelowMask  = 0x4000
)

func (r *RegisterProc1inte3Type) GetGpio27edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte3FieldGpio27edgelowMask) != 0
}

func (r *RegisterProc1inte3Type) SetGpio27edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte3FieldGpio27edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte3FieldGpio27edgelowMask)
	}
}

const (
	RegisterProc1inte3FieldGpio27edgehighShift = 15
	RegisterProc1inte3FieldGpio27edgehighMask  = 0x8000
)

func (r *RegisterProc1inte3Type) GetGpio27edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte3FieldGpio27edgehighMask) != 0
}

func (r *RegisterProc1inte3Type) SetGpio27edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte3FieldGpio27edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte3FieldGpio27edgehighMask)
	}
}

const (
	RegisterProc1inte3FieldGpio28levellowShift = 16
	RegisterProc1inte3FieldGpio28levellowMask  = 0x10000
)

func (r *RegisterProc1inte3Type) GetGpio28levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte3FieldGpio28levellowMask) != 0
}

func (r *RegisterProc1inte3Type) SetGpio28levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte3FieldGpio28levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte3FieldGpio28levellowMask)
	}
}

const (
	RegisterProc1inte3FieldGpio28levelhighShift = 17
	RegisterProc1inte3FieldGpio28levelhighMask  = 0x20000
)

func (r *RegisterProc1inte3Type) GetGpio28levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte3FieldGpio28levelhighMask) != 0
}

func (r *RegisterProc1inte3Type) SetGpio28levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte3FieldGpio28levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte3FieldGpio28levelhighMask)
	}
}

const (
	RegisterProc1inte3FieldGpio28edgelowShift = 18
	RegisterProc1inte3FieldGpio28edgelowMask  = 0x40000
)

func (r *RegisterProc1inte3Type) GetGpio28edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte3FieldGpio28edgelowMask) != 0
}

func (r *RegisterProc1inte3Type) SetGpio28edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte3FieldGpio28edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte3FieldGpio28edgelowMask)
	}
}

const (
	RegisterProc1inte3FieldGpio28edgehighShift = 19
	RegisterProc1inte3FieldGpio28edgehighMask  = 0x80000
)

func (r *RegisterProc1inte3Type) GetGpio28edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte3FieldGpio28edgehighMask) != 0
}

func (r *RegisterProc1inte3Type) SetGpio28edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte3FieldGpio28edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte3FieldGpio28edgehighMask)
	}
}

const (
	RegisterProc1inte3FieldGpio29levellowShift = 20
	RegisterProc1inte3FieldGpio29levellowMask  = 0x100000
)

func (r *RegisterProc1inte3Type) GetGpio29levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte3FieldGpio29levellowMask) != 0
}

func (r *RegisterProc1inte3Type) SetGpio29levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte3FieldGpio29levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte3FieldGpio29levellowMask)
	}
}

const (
	RegisterProc1inte3FieldGpio29levelhighShift = 21
	RegisterProc1inte3FieldGpio29levelhighMask  = 0x200000
)

func (r *RegisterProc1inte3Type) GetGpio29levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte3FieldGpio29levelhighMask) != 0
}

func (r *RegisterProc1inte3Type) SetGpio29levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte3FieldGpio29levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte3FieldGpio29levelhighMask)
	}
}

const (
	RegisterProc1inte3FieldGpio29edgelowShift = 22
	RegisterProc1inte3FieldGpio29edgelowMask  = 0x400000
)

func (r *RegisterProc1inte3Type) GetGpio29edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte3FieldGpio29edgelowMask) != 0
}

func (r *RegisterProc1inte3Type) SetGpio29edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte3FieldGpio29edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte3FieldGpio29edgelowMask)
	}
}

const (
	RegisterProc1inte3FieldGpio29edgehighShift = 23
	RegisterProc1inte3FieldGpio29edgehighMask  = 0x800000
)

func (r *RegisterProc1inte3Type) GetGpio29edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1inte3FieldGpio29edgehighMask) != 0
}

func (r *RegisterProc1inte3Type) SetGpio29edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1inte3FieldGpio29edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1inte3FieldGpio29edgehighMask)
	}
}

// RegisterProc1intf0Type Interrupt Force for proc1
type RegisterProc1intf0Type uint32

func (r *RegisterProc1intf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProc1intf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProc1intf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProc1intf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProc1intf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProc1intf0FieldGpio0levellowShift = 0
	RegisterProc1intf0FieldGpio0levellowMask  = 0x1
)

func (r *RegisterProc1intf0Type) GetGpio0levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf0FieldGpio0levellowMask) != 0
}

func (r *RegisterProc1intf0Type) SetGpio0levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf0FieldGpio0levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf0FieldGpio0levellowMask)
	}
}

const (
	RegisterProc1intf0FieldGpio0levelhighShift = 1
	RegisterProc1intf0FieldGpio0levelhighMask  = 0x2
)

func (r *RegisterProc1intf0Type) GetGpio0levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf0FieldGpio0levelhighMask) != 0
}

func (r *RegisterProc1intf0Type) SetGpio0levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf0FieldGpio0levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf0FieldGpio0levelhighMask)
	}
}

const (
	RegisterProc1intf0FieldGpio0edgelowShift = 2
	RegisterProc1intf0FieldGpio0edgelowMask  = 0x4
)

func (r *RegisterProc1intf0Type) GetGpio0edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf0FieldGpio0edgelowMask) != 0
}

func (r *RegisterProc1intf0Type) SetGpio0edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf0FieldGpio0edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf0FieldGpio0edgelowMask)
	}
}

const (
	RegisterProc1intf0FieldGpio0edgehighShift = 3
	RegisterProc1intf0FieldGpio0edgehighMask  = 0x8
)

func (r *RegisterProc1intf0Type) GetGpio0edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf0FieldGpio0edgehighMask) != 0
}

func (r *RegisterProc1intf0Type) SetGpio0edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf0FieldGpio0edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf0FieldGpio0edgehighMask)
	}
}

const (
	RegisterProc1intf0FieldGpio1levellowShift = 4
	RegisterProc1intf0FieldGpio1levellowMask  = 0x10
)

func (r *RegisterProc1intf0Type) GetGpio1levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf0FieldGpio1levellowMask) != 0
}

func (r *RegisterProc1intf0Type) SetGpio1levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf0FieldGpio1levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf0FieldGpio1levellowMask)
	}
}

const (
	RegisterProc1intf0FieldGpio1levelhighShift = 5
	RegisterProc1intf0FieldGpio1levelhighMask  = 0x20
)

func (r *RegisterProc1intf0Type) GetGpio1levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf0FieldGpio1levelhighMask) != 0
}

func (r *RegisterProc1intf0Type) SetGpio1levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf0FieldGpio1levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf0FieldGpio1levelhighMask)
	}
}

const (
	RegisterProc1intf0FieldGpio1edgelowShift = 6
	RegisterProc1intf0FieldGpio1edgelowMask  = 0x40
)

func (r *RegisterProc1intf0Type) GetGpio1edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf0FieldGpio1edgelowMask) != 0
}

func (r *RegisterProc1intf0Type) SetGpio1edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf0FieldGpio1edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf0FieldGpio1edgelowMask)
	}
}

const (
	RegisterProc1intf0FieldGpio1edgehighShift = 7
	RegisterProc1intf0FieldGpio1edgehighMask  = 0x80
)

func (r *RegisterProc1intf0Type) GetGpio1edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf0FieldGpio1edgehighMask) != 0
}

func (r *RegisterProc1intf0Type) SetGpio1edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf0FieldGpio1edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf0FieldGpio1edgehighMask)
	}
}

const (
	RegisterProc1intf0FieldGpio2levellowShift = 8
	RegisterProc1intf0FieldGpio2levellowMask  = 0x100
)

func (r *RegisterProc1intf0Type) GetGpio2levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf0FieldGpio2levellowMask) != 0
}

func (r *RegisterProc1intf0Type) SetGpio2levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf0FieldGpio2levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf0FieldGpio2levellowMask)
	}
}

const (
	RegisterProc1intf0FieldGpio2levelhighShift = 9
	RegisterProc1intf0FieldGpio2levelhighMask  = 0x200
)

func (r *RegisterProc1intf0Type) GetGpio2levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf0FieldGpio2levelhighMask) != 0
}

func (r *RegisterProc1intf0Type) SetGpio2levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf0FieldGpio2levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf0FieldGpio2levelhighMask)
	}
}

const (
	RegisterProc1intf0FieldGpio2edgelowShift = 10
	RegisterProc1intf0FieldGpio2edgelowMask  = 0x400
)

func (r *RegisterProc1intf0Type) GetGpio2edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf0FieldGpio2edgelowMask) != 0
}

func (r *RegisterProc1intf0Type) SetGpio2edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf0FieldGpio2edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf0FieldGpio2edgelowMask)
	}
}

const (
	RegisterProc1intf0FieldGpio2edgehighShift = 11
	RegisterProc1intf0FieldGpio2edgehighMask  = 0x800
)

func (r *RegisterProc1intf0Type) GetGpio2edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf0FieldGpio2edgehighMask) != 0
}

func (r *RegisterProc1intf0Type) SetGpio2edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf0FieldGpio2edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf0FieldGpio2edgehighMask)
	}
}

const (
	RegisterProc1intf0FieldGpio3levellowShift = 12
	RegisterProc1intf0FieldGpio3levellowMask  = 0x1000
)

func (r *RegisterProc1intf0Type) GetGpio3levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf0FieldGpio3levellowMask) != 0
}

func (r *RegisterProc1intf0Type) SetGpio3levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf0FieldGpio3levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf0FieldGpio3levellowMask)
	}
}

const (
	RegisterProc1intf0FieldGpio3levelhighShift = 13
	RegisterProc1intf0FieldGpio3levelhighMask  = 0x2000
)

func (r *RegisterProc1intf0Type) GetGpio3levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf0FieldGpio3levelhighMask) != 0
}

func (r *RegisterProc1intf0Type) SetGpio3levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf0FieldGpio3levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf0FieldGpio3levelhighMask)
	}
}

const (
	RegisterProc1intf0FieldGpio3edgelowShift = 14
	RegisterProc1intf0FieldGpio3edgelowMask  = 0x4000
)

func (r *RegisterProc1intf0Type) GetGpio3edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf0FieldGpio3edgelowMask) != 0
}

func (r *RegisterProc1intf0Type) SetGpio3edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf0FieldGpio3edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf0FieldGpio3edgelowMask)
	}
}

const (
	RegisterProc1intf0FieldGpio3edgehighShift = 15
	RegisterProc1intf0FieldGpio3edgehighMask  = 0x8000
)

func (r *RegisterProc1intf0Type) GetGpio3edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf0FieldGpio3edgehighMask) != 0
}

func (r *RegisterProc1intf0Type) SetGpio3edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf0FieldGpio3edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf0FieldGpio3edgehighMask)
	}
}

const (
	RegisterProc1intf0FieldGpio4levellowShift = 16
	RegisterProc1intf0FieldGpio4levellowMask  = 0x10000
)

func (r *RegisterProc1intf0Type) GetGpio4levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf0FieldGpio4levellowMask) != 0
}

func (r *RegisterProc1intf0Type) SetGpio4levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf0FieldGpio4levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf0FieldGpio4levellowMask)
	}
}

const (
	RegisterProc1intf0FieldGpio4levelhighShift = 17
	RegisterProc1intf0FieldGpio4levelhighMask  = 0x20000
)

func (r *RegisterProc1intf0Type) GetGpio4levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf0FieldGpio4levelhighMask) != 0
}

func (r *RegisterProc1intf0Type) SetGpio4levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf0FieldGpio4levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf0FieldGpio4levelhighMask)
	}
}

const (
	RegisterProc1intf0FieldGpio4edgelowShift = 18
	RegisterProc1intf0FieldGpio4edgelowMask  = 0x40000
)

func (r *RegisterProc1intf0Type) GetGpio4edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf0FieldGpio4edgelowMask) != 0
}

func (r *RegisterProc1intf0Type) SetGpio4edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf0FieldGpio4edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf0FieldGpio4edgelowMask)
	}
}

const (
	RegisterProc1intf0FieldGpio4edgehighShift = 19
	RegisterProc1intf0FieldGpio4edgehighMask  = 0x80000
)

func (r *RegisterProc1intf0Type) GetGpio4edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf0FieldGpio4edgehighMask) != 0
}

func (r *RegisterProc1intf0Type) SetGpio4edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf0FieldGpio4edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf0FieldGpio4edgehighMask)
	}
}

const (
	RegisterProc1intf0FieldGpio5levellowShift = 20
	RegisterProc1intf0FieldGpio5levellowMask  = 0x100000
)

func (r *RegisterProc1intf0Type) GetGpio5levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf0FieldGpio5levellowMask) != 0
}

func (r *RegisterProc1intf0Type) SetGpio5levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf0FieldGpio5levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf0FieldGpio5levellowMask)
	}
}

const (
	RegisterProc1intf0FieldGpio5levelhighShift = 21
	RegisterProc1intf0FieldGpio5levelhighMask  = 0x200000
)

func (r *RegisterProc1intf0Type) GetGpio5levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf0FieldGpio5levelhighMask) != 0
}

func (r *RegisterProc1intf0Type) SetGpio5levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf0FieldGpio5levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf0FieldGpio5levelhighMask)
	}
}

const (
	RegisterProc1intf0FieldGpio5edgelowShift = 22
	RegisterProc1intf0FieldGpio5edgelowMask  = 0x400000
)

func (r *RegisterProc1intf0Type) GetGpio5edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf0FieldGpio5edgelowMask) != 0
}

func (r *RegisterProc1intf0Type) SetGpio5edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf0FieldGpio5edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf0FieldGpio5edgelowMask)
	}
}

const (
	RegisterProc1intf0FieldGpio5edgehighShift = 23
	RegisterProc1intf0FieldGpio5edgehighMask  = 0x800000
)

func (r *RegisterProc1intf0Type) GetGpio5edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf0FieldGpio5edgehighMask) != 0
}

func (r *RegisterProc1intf0Type) SetGpio5edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf0FieldGpio5edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf0FieldGpio5edgehighMask)
	}
}

const (
	RegisterProc1intf0FieldGpio6levellowShift = 24
	RegisterProc1intf0FieldGpio6levellowMask  = 0x1000000
)

func (r *RegisterProc1intf0Type) GetGpio6levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf0FieldGpio6levellowMask) != 0
}

func (r *RegisterProc1intf0Type) SetGpio6levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf0FieldGpio6levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf0FieldGpio6levellowMask)
	}
}

const (
	RegisterProc1intf0FieldGpio6levelhighShift = 25
	RegisterProc1intf0FieldGpio6levelhighMask  = 0x2000000
)

func (r *RegisterProc1intf0Type) GetGpio6levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf0FieldGpio6levelhighMask) != 0
}

func (r *RegisterProc1intf0Type) SetGpio6levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf0FieldGpio6levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf0FieldGpio6levelhighMask)
	}
}

const (
	RegisterProc1intf0FieldGpio6edgelowShift = 26
	RegisterProc1intf0FieldGpio6edgelowMask  = 0x4000000
)

func (r *RegisterProc1intf0Type) GetGpio6edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf0FieldGpio6edgelowMask) != 0
}

func (r *RegisterProc1intf0Type) SetGpio6edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf0FieldGpio6edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf0FieldGpio6edgelowMask)
	}
}

const (
	RegisterProc1intf0FieldGpio6edgehighShift = 27
	RegisterProc1intf0FieldGpio6edgehighMask  = 0x8000000
)

func (r *RegisterProc1intf0Type) GetGpio6edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf0FieldGpio6edgehighMask) != 0
}

func (r *RegisterProc1intf0Type) SetGpio6edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf0FieldGpio6edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf0FieldGpio6edgehighMask)
	}
}

const (
	RegisterProc1intf0FieldGpio7levellowShift = 28
	RegisterProc1intf0FieldGpio7levellowMask  = 0x10000000
)

func (r *RegisterProc1intf0Type) GetGpio7levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf0FieldGpio7levellowMask) != 0
}

func (r *RegisterProc1intf0Type) SetGpio7levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf0FieldGpio7levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf0FieldGpio7levellowMask)
	}
}

const (
	RegisterProc1intf0FieldGpio7levelhighShift = 29
	RegisterProc1intf0FieldGpio7levelhighMask  = 0x20000000
)

func (r *RegisterProc1intf0Type) GetGpio7levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf0FieldGpio7levelhighMask) != 0
}

func (r *RegisterProc1intf0Type) SetGpio7levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf0FieldGpio7levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf0FieldGpio7levelhighMask)
	}
}

const (
	RegisterProc1intf0FieldGpio7edgelowShift = 30
	RegisterProc1intf0FieldGpio7edgelowMask  = 0x40000000
)

func (r *RegisterProc1intf0Type) GetGpio7edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf0FieldGpio7edgelowMask) != 0
}

func (r *RegisterProc1intf0Type) SetGpio7edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf0FieldGpio7edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf0FieldGpio7edgelowMask)
	}
}

const (
	RegisterProc1intf0FieldGpio7edgehighShift = 31
	RegisterProc1intf0FieldGpio7edgehighMask  = 0x80000000
)

func (r *RegisterProc1intf0Type) GetGpio7edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf0FieldGpio7edgehighMask) != 0
}

func (r *RegisterProc1intf0Type) SetGpio7edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf0FieldGpio7edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf0FieldGpio7edgehighMask)
	}
}

// RegisterProc1intf1Type Interrupt Force for proc1
type RegisterProc1intf1Type uint32

func (r *RegisterProc1intf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProc1intf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProc1intf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProc1intf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProc1intf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProc1intf1FieldGpio8levellowShift = 0
	RegisterProc1intf1FieldGpio8levellowMask  = 0x1
)

func (r *RegisterProc1intf1Type) GetGpio8levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf1FieldGpio8levellowMask) != 0
}

func (r *RegisterProc1intf1Type) SetGpio8levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf1FieldGpio8levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf1FieldGpio8levellowMask)
	}
}

const (
	RegisterProc1intf1FieldGpio8levelhighShift = 1
	RegisterProc1intf1FieldGpio8levelhighMask  = 0x2
)

func (r *RegisterProc1intf1Type) GetGpio8levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf1FieldGpio8levelhighMask) != 0
}

func (r *RegisterProc1intf1Type) SetGpio8levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf1FieldGpio8levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf1FieldGpio8levelhighMask)
	}
}

const (
	RegisterProc1intf1FieldGpio8edgelowShift = 2
	RegisterProc1intf1FieldGpio8edgelowMask  = 0x4
)

func (r *RegisterProc1intf1Type) GetGpio8edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf1FieldGpio8edgelowMask) != 0
}

func (r *RegisterProc1intf1Type) SetGpio8edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf1FieldGpio8edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf1FieldGpio8edgelowMask)
	}
}

const (
	RegisterProc1intf1FieldGpio8edgehighShift = 3
	RegisterProc1intf1FieldGpio8edgehighMask  = 0x8
)

func (r *RegisterProc1intf1Type) GetGpio8edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf1FieldGpio8edgehighMask) != 0
}

func (r *RegisterProc1intf1Type) SetGpio8edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf1FieldGpio8edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf1FieldGpio8edgehighMask)
	}
}

const (
	RegisterProc1intf1FieldGpio9levellowShift = 4
	RegisterProc1intf1FieldGpio9levellowMask  = 0x10
)

func (r *RegisterProc1intf1Type) GetGpio9levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf1FieldGpio9levellowMask) != 0
}

func (r *RegisterProc1intf1Type) SetGpio9levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf1FieldGpio9levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf1FieldGpio9levellowMask)
	}
}

const (
	RegisterProc1intf1FieldGpio9levelhighShift = 5
	RegisterProc1intf1FieldGpio9levelhighMask  = 0x20
)

func (r *RegisterProc1intf1Type) GetGpio9levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf1FieldGpio9levelhighMask) != 0
}

func (r *RegisterProc1intf1Type) SetGpio9levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf1FieldGpio9levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf1FieldGpio9levelhighMask)
	}
}

const (
	RegisterProc1intf1FieldGpio9edgelowShift = 6
	RegisterProc1intf1FieldGpio9edgelowMask  = 0x40
)

func (r *RegisterProc1intf1Type) GetGpio9edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf1FieldGpio9edgelowMask) != 0
}

func (r *RegisterProc1intf1Type) SetGpio9edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf1FieldGpio9edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf1FieldGpio9edgelowMask)
	}
}

const (
	RegisterProc1intf1FieldGpio9edgehighShift = 7
	RegisterProc1intf1FieldGpio9edgehighMask  = 0x80
)

func (r *RegisterProc1intf1Type) GetGpio9edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf1FieldGpio9edgehighMask) != 0
}

func (r *RegisterProc1intf1Type) SetGpio9edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf1FieldGpio9edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf1FieldGpio9edgehighMask)
	}
}

const (
	RegisterProc1intf1FieldGpio10levellowShift = 8
	RegisterProc1intf1FieldGpio10levellowMask  = 0x100
)

func (r *RegisterProc1intf1Type) GetGpio10levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf1FieldGpio10levellowMask) != 0
}

func (r *RegisterProc1intf1Type) SetGpio10levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf1FieldGpio10levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf1FieldGpio10levellowMask)
	}
}

const (
	RegisterProc1intf1FieldGpio10levelhighShift = 9
	RegisterProc1intf1FieldGpio10levelhighMask  = 0x200
)

func (r *RegisterProc1intf1Type) GetGpio10levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf1FieldGpio10levelhighMask) != 0
}

func (r *RegisterProc1intf1Type) SetGpio10levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf1FieldGpio10levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf1FieldGpio10levelhighMask)
	}
}

const (
	RegisterProc1intf1FieldGpio10edgelowShift = 10
	RegisterProc1intf1FieldGpio10edgelowMask  = 0x400
)

func (r *RegisterProc1intf1Type) GetGpio10edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf1FieldGpio10edgelowMask) != 0
}

func (r *RegisterProc1intf1Type) SetGpio10edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf1FieldGpio10edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf1FieldGpio10edgelowMask)
	}
}

const (
	RegisterProc1intf1FieldGpio10edgehighShift = 11
	RegisterProc1intf1FieldGpio10edgehighMask  = 0x800
)

func (r *RegisterProc1intf1Type) GetGpio10edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf1FieldGpio10edgehighMask) != 0
}

func (r *RegisterProc1intf1Type) SetGpio10edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf1FieldGpio10edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf1FieldGpio10edgehighMask)
	}
}

const (
	RegisterProc1intf1FieldGpio11levellowShift = 12
	RegisterProc1intf1FieldGpio11levellowMask  = 0x1000
)

func (r *RegisterProc1intf1Type) GetGpio11levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf1FieldGpio11levellowMask) != 0
}

func (r *RegisterProc1intf1Type) SetGpio11levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf1FieldGpio11levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf1FieldGpio11levellowMask)
	}
}

const (
	RegisterProc1intf1FieldGpio11levelhighShift = 13
	RegisterProc1intf1FieldGpio11levelhighMask  = 0x2000
)

func (r *RegisterProc1intf1Type) GetGpio11levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf1FieldGpio11levelhighMask) != 0
}

func (r *RegisterProc1intf1Type) SetGpio11levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf1FieldGpio11levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf1FieldGpio11levelhighMask)
	}
}

const (
	RegisterProc1intf1FieldGpio11edgelowShift = 14
	RegisterProc1intf1FieldGpio11edgelowMask  = 0x4000
)

func (r *RegisterProc1intf1Type) GetGpio11edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf1FieldGpio11edgelowMask) != 0
}

func (r *RegisterProc1intf1Type) SetGpio11edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf1FieldGpio11edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf1FieldGpio11edgelowMask)
	}
}

const (
	RegisterProc1intf1FieldGpio11edgehighShift = 15
	RegisterProc1intf1FieldGpio11edgehighMask  = 0x8000
)

func (r *RegisterProc1intf1Type) GetGpio11edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf1FieldGpio11edgehighMask) != 0
}

func (r *RegisterProc1intf1Type) SetGpio11edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf1FieldGpio11edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf1FieldGpio11edgehighMask)
	}
}

const (
	RegisterProc1intf1FieldGpio12levellowShift = 16
	RegisterProc1intf1FieldGpio12levellowMask  = 0x10000
)

func (r *RegisterProc1intf1Type) GetGpio12levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf1FieldGpio12levellowMask) != 0
}

func (r *RegisterProc1intf1Type) SetGpio12levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf1FieldGpio12levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf1FieldGpio12levellowMask)
	}
}

const (
	RegisterProc1intf1FieldGpio12levelhighShift = 17
	RegisterProc1intf1FieldGpio12levelhighMask  = 0x20000
)

func (r *RegisterProc1intf1Type) GetGpio12levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf1FieldGpio12levelhighMask) != 0
}

func (r *RegisterProc1intf1Type) SetGpio12levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf1FieldGpio12levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf1FieldGpio12levelhighMask)
	}
}

const (
	RegisterProc1intf1FieldGpio12edgelowShift = 18
	RegisterProc1intf1FieldGpio12edgelowMask  = 0x40000
)

func (r *RegisterProc1intf1Type) GetGpio12edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf1FieldGpio12edgelowMask) != 0
}

func (r *RegisterProc1intf1Type) SetGpio12edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf1FieldGpio12edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf1FieldGpio12edgelowMask)
	}
}

const (
	RegisterProc1intf1FieldGpio12edgehighShift = 19
	RegisterProc1intf1FieldGpio12edgehighMask  = 0x80000
)

func (r *RegisterProc1intf1Type) GetGpio12edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf1FieldGpio12edgehighMask) != 0
}

func (r *RegisterProc1intf1Type) SetGpio12edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf1FieldGpio12edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf1FieldGpio12edgehighMask)
	}
}

const (
	RegisterProc1intf1FieldGpio13levellowShift = 20
	RegisterProc1intf1FieldGpio13levellowMask  = 0x100000
)

func (r *RegisterProc1intf1Type) GetGpio13levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf1FieldGpio13levellowMask) != 0
}

func (r *RegisterProc1intf1Type) SetGpio13levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf1FieldGpio13levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf1FieldGpio13levellowMask)
	}
}

const (
	RegisterProc1intf1FieldGpio13levelhighShift = 21
	RegisterProc1intf1FieldGpio13levelhighMask  = 0x200000
)

func (r *RegisterProc1intf1Type) GetGpio13levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf1FieldGpio13levelhighMask) != 0
}

func (r *RegisterProc1intf1Type) SetGpio13levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf1FieldGpio13levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf1FieldGpio13levelhighMask)
	}
}

const (
	RegisterProc1intf1FieldGpio13edgelowShift = 22
	RegisterProc1intf1FieldGpio13edgelowMask  = 0x400000
)

func (r *RegisterProc1intf1Type) GetGpio13edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf1FieldGpio13edgelowMask) != 0
}

func (r *RegisterProc1intf1Type) SetGpio13edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf1FieldGpio13edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf1FieldGpio13edgelowMask)
	}
}

const (
	RegisterProc1intf1FieldGpio13edgehighShift = 23
	RegisterProc1intf1FieldGpio13edgehighMask  = 0x800000
)

func (r *RegisterProc1intf1Type) GetGpio13edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf1FieldGpio13edgehighMask) != 0
}

func (r *RegisterProc1intf1Type) SetGpio13edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf1FieldGpio13edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf1FieldGpio13edgehighMask)
	}
}

const (
	RegisterProc1intf1FieldGpio14levellowShift = 24
	RegisterProc1intf1FieldGpio14levellowMask  = 0x1000000
)

func (r *RegisterProc1intf1Type) GetGpio14levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf1FieldGpio14levellowMask) != 0
}

func (r *RegisterProc1intf1Type) SetGpio14levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf1FieldGpio14levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf1FieldGpio14levellowMask)
	}
}

const (
	RegisterProc1intf1FieldGpio14levelhighShift = 25
	RegisterProc1intf1FieldGpio14levelhighMask  = 0x2000000
)

func (r *RegisterProc1intf1Type) GetGpio14levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf1FieldGpio14levelhighMask) != 0
}

func (r *RegisterProc1intf1Type) SetGpio14levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf1FieldGpio14levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf1FieldGpio14levelhighMask)
	}
}

const (
	RegisterProc1intf1FieldGpio14edgelowShift = 26
	RegisterProc1intf1FieldGpio14edgelowMask  = 0x4000000
)

func (r *RegisterProc1intf1Type) GetGpio14edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf1FieldGpio14edgelowMask) != 0
}

func (r *RegisterProc1intf1Type) SetGpio14edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf1FieldGpio14edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf1FieldGpio14edgelowMask)
	}
}

const (
	RegisterProc1intf1FieldGpio14edgehighShift = 27
	RegisterProc1intf1FieldGpio14edgehighMask  = 0x8000000
)

func (r *RegisterProc1intf1Type) GetGpio14edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf1FieldGpio14edgehighMask) != 0
}

func (r *RegisterProc1intf1Type) SetGpio14edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf1FieldGpio14edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf1FieldGpio14edgehighMask)
	}
}

const (
	RegisterProc1intf1FieldGpio15levellowShift = 28
	RegisterProc1intf1FieldGpio15levellowMask  = 0x10000000
)

func (r *RegisterProc1intf1Type) GetGpio15levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf1FieldGpio15levellowMask) != 0
}

func (r *RegisterProc1intf1Type) SetGpio15levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf1FieldGpio15levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf1FieldGpio15levellowMask)
	}
}

const (
	RegisterProc1intf1FieldGpio15levelhighShift = 29
	RegisterProc1intf1FieldGpio15levelhighMask  = 0x20000000
)

func (r *RegisterProc1intf1Type) GetGpio15levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf1FieldGpio15levelhighMask) != 0
}

func (r *RegisterProc1intf1Type) SetGpio15levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf1FieldGpio15levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf1FieldGpio15levelhighMask)
	}
}

const (
	RegisterProc1intf1FieldGpio15edgelowShift = 30
	RegisterProc1intf1FieldGpio15edgelowMask  = 0x40000000
)

func (r *RegisterProc1intf1Type) GetGpio15edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf1FieldGpio15edgelowMask) != 0
}

func (r *RegisterProc1intf1Type) SetGpio15edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf1FieldGpio15edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf1FieldGpio15edgelowMask)
	}
}

const (
	RegisterProc1intf1FieldGpio15edgehighShift = 31
	RegisterProc1intf1FieldGpio15edgehighMask  = 0x80000000
)

func (r *RegisterProc1intf1Type) GetGpio15edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf1FieldGpio15edgehighMask) != 0
}

func (r *RegisterProc1intf1Type) SetGpio15edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf1FieldGpio15edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf1FieldGpio15edgehighMask)
	}
}

// RegisterProc1intf2Type Interrupt Force for proc1
type RegisterProc1intf2Type uint32

func (r *RegisterProc1intf2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProc1intf2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProc1intf2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProc1intf2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProc1intf2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProc1intf2FieldGpio16levellowShift = 0
	RegisterProc1intf2FieldGpio16levellowMask  = 0x1
)

func (r *RegisterProc1intf2Type) GetGpio16levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf2FieldGpio16levellowMask) != 0
}

func (r *RegisterProc1intf2Type) SetGpio16levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf2FieldGpio16levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf2FieldGpio16levellowMask)
	}
}

const (
	RegisterProc1intf2FieldGpio16levelhighShift = 1
	RegisterProc1intf2FieldGpio16levelhighMask  = 0x2
)

func (r *RegisterProc1intf2Type) GetGpio16levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf2FieldGpio16levelhighMask) != 0
}

func (r *RegisterProc1intf2Type) SetGpio16levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf2FieldGpio16levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf2FieldGpio16levelhighMask)
	}
}

const (
	RegisterProc1intf2FieldGpio16edgelowShift = 2
	RegisterProc1intf2FieldGpio16edgelowMask  = 0x4
)

func (r *RegisterProc1intf2Type) GetGpio16edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf2FieldGpio16edgelowMask) != 0
}

func (r *RegisterProc1intf2Type) SetGpio16edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf2FieldGpio16edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf2FieldGpio16edgelowMask)
	}
}

const (
	RegisterProc1intf2FieldGpio16edgehighShift = 3
	RegisterProc1intf2FieldGpio16edgehighMask  = 0x8
)

func (r *RegisterProc1intf2Type) GetGpio16edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf2FieldGpio16edgehighMask) != 0
}

func (r *RegisterProc1intf2Type) SetGpio16edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf2FieldGpio16edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf2FieldGpio16edgehighMask)
	}
}

const (
	RegisterProc1intf2FieldGpio17levellowShift = 4
	RegisterProc1intf2FieldGpio17levellowMask  = 0x10
)

func (r *RegisterProc1intf2Type) GetGpio17levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf2FieldGpio17levellowMask) != 0
}

func (r *RegisterProc1intf2Type) SetGpio17levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf2FieldGpio17levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf2FieldGpio17levellowMask)
	}
}

const (
	RegisterProc1intf2FieldGpio17levelhighShift = 5
	RegisterProc1intf2FieldGpio17levelhighMask  = 0x20
)

func (r *RegisterProc1intf2Type) GetGpio17levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf2FieldGpio17levelhighMask) != 0
}

func (r *RegisterProc1intf2Type) SetGpio17levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf2FieldGpio17levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf2FieldGpio17levelhighMask)
	}
}

const (
	RegisterProc1intf2FieldGpio17edgelowShift = 6
	RegisterProc1intf2FieldGpio17edgelowMask  = 0x40
)

func (r *RegisterProc1intf2Type) GetGpio17edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf2FieldGpio17edgelowMask) != 0
}

func (r *RegisterProc1intf2Type) SetGpio17edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf2FieldGpio17edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf2FieldGpio17edgelowMask)
	}
}

const (
	RegisterProc1intf2FieldGpio17edgehighShift = 7
	RegisterProc1intf2FieldGpio17edgehighMask  = 0x80
)

func (r *RegisterProc1intf2Type) GetGpio17edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf2FieldGpio17edgehighMask) != 0
}

func (r *RegisterProc1intf2Type) SetGpio17edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf2FieldGpio17edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf2FieldGpio17edgehighMask)
	}
}

const (
	RegisterProc1intf2FieldGpio18levellowShift = 8
	RegisterProc1intf2FieldGpio18levellowMask  = 0x100
)

func (r *RegisterProc1intf2Type) GetGpio18levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf2FieldGpio18levellowMask) != 0
}

func (r *RegisterProc1intf2Type) SetGpio18levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf2FieldGpio18levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf2FieldGpio18levellowMask)
	}
}

const (
	RegisterProc1intf2FieldGpio18levelhighShift = 9
	RegisterProc1intf2FieldGpio18levelhighMask  = 0x200
)

func (r *RegisterProc1intf2Type) GetGpio18levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf2FieldGpio18levelhighMask) != 0
}

func (r *RegisterProc1intf2Type) SetGpio18levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf2FieldGpio18levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf2FieldGpio18levelhighMask)
	}
}

const (
	RegisterProc1intf2FieldGpio18edgelowShift = 10
	RegisterProc1intf2FieldGpio18edgelowMask  = 0x400
)

func (r *RegisterProc1intf2Type) GetGpio18edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf2FieldGpio18edgelowMask) != 0
}

func (r *RegisterProc1intf2Type) SetGpio18edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf2FieldGpio18edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf2FieldGpio18edgelowMask)
	}
}

const (
	RegisterProc1intf2FieldGpio18edgehighShift = 11
	RegisterProc1intf2FieldGpio18edgehighMask  = 0x800
)

func (r *RegisterProc1intf2Type) GetGpio18edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf2FieldGpio18edgehighMask) != 0
}

func (r *RegisterProc1intf2Type) SetGpio18edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf2FieldGpio18edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf2FieldGpio18edgehighMask)
	}
}

const (
	RegisterProc1intf2FieldGpio19levellowShift = 12
	RegisterProc1intf2FieldGpio19levellowMask  = 0x1000
)

func (r *RegisterProc1intf2Type) GetGpio19levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf2FieldGpio19levellowMask) != 0
}

func (r *RegisterProc1intf2Type) SetGpio19levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf2FieldGpio19levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf2FieldGpio19levellowMask)
	}
}

const (
	RegisterProc1intf2FieldGpio19levelhighShift = 13
	RegisterProc1intf2FieldGpio19levelhighMask  = 0x2000
)

func (r *RegisterProc1intf2Type) GetGpio19levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf2FieldGpio19levelhighMask) != 0
}

func (r *RegisterProc1intf2Type) SetGpio19levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf2FieldGpio19levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf2FieldGpio19levelhighMask)
	}
}

const (
	RegisterProc1intf2FieldGpio19edgelowShift = 14
	RegisterProc1intf2FieldGpio19edgelowMask  = 0x4000
)

func (r *RegisterProc1intf2Type) GetGpio19edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf2FieldGpio19edgelowMask) != 0
}

func (r *RegisterProc1intf2Type) SetGpio19edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf2FieldGpio19edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf2FieldGpio19edgelowMask)
	}
}

const (
	RegisterProc1intf2FieldGpio19edgehighShift = 15
	RegisterProc1intf2FieldGpio19edgehighMask  = 0x8000
)

func (r *RegisterProc1intf2Type) GetGpio19edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf2FieldGpio19edgehighMask) != 0
}

func (r *RegisterProc1intf2Type) SetGpio19edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf2FieldGpio19edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf2FieldGpio19edgehighMask)
	}
}

const (
	RegisterProc1intf2FieldGpio20levellowShift = 16
	RegisterProc1intf2FieldGpio20levellowMask  = 0x10000
)

func (r *RegisterProc1intf2Type) GetGpio20levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf2FieldGpio20levellowMask) != 0
}

func (r *RegisterProc1intf2Type) SetGpio20levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf2FieldGpio20levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf2FieldGpio20levellowMask)
	}
}

const (
	RegisterProc1intf2FieldGpio20levelhighShift = 17
	RegisterProc1intf2FieldGpio20levelhighMask  = 0x20000
)

func (r *RegisterProc1intf2Type) GetGpio20levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf2FieldGpio20levelhighMask) != 0
}

func (r *RegisterProc1intf2Type) SetGpio20levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf2FieldGpio20levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf2FieldGpio20levelhighMask)
	}
}

const (
	RegisterProc1intf2FieldGpio20edgelowShift = 18
	RegisterProc1intf2FieldGpio20edgelowMask  = 0x40000
)

func (r *RegisterProc1intf2Type) GetGpio20edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf2FieldGpio20edgelowMask) != 0
}

func (r *RegisterProc1intf2Type) SetGpio20edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf2FieldGpio20edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf2FieldGpio20edgelowMask)
	}
}

const (
	RegisterProc1intf2FieldGpio20edgehighShift = 19
	RegisterProc1intf2FieldGpio20edgehighMask  = 0x80000
)

func (r *RegisterProc1intf2Type) GetGpio20edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf2FieldGpio20edgehighMask) != 0
}

func (r *RegisterProc1intf2Type) SetGpio20edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf2FieldGpio20edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf2FieldGpio20edgehighMask)
	}
}

const (
	RegisterProc1intf2FieldGpio21levellowShift = 20
	RegisterProc1intf2FieldGpio21levellowMask  = 0x100000
)

func (r *RegisterProc1intf2Type) GetGpio21levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf2FieldGpio21levellowMask) != 0
}

func (r *RegisterProc1intf2Type) SetGpio21levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf2FieldGpio21levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf2FieldGpio21levellowMask)
	}
}

const (
	RegisterProc1intf2FieldGpio21levelhighShift = 21
	RegisterProc1intf2FieldGpio21levelhighMask  = 0x200000
)

func (r *RegisterProc1intf2Type) GetGpio21levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf2FieldGpio21levelhighMask) != 0
}

func (r *RegisterProc1intf2Type) SetGpio21levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf2FieldGpio21levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf2FieldGpio21levelhighMask)
	}
}

const (
	RegisterProc1intf2FieldGpio21edgelowShift = 22
	RegisterProc1intf2FieldGpio21edgelowMask  = 0x400000
)

func (r *RegisterProc1intf2Type) GetGpio21edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf2FieldGpio21edgelowMask) != 0
}

func (r *RegisterProc1intf2Type) SetGpio21edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf2FieldGpio21edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf2FieldGpio21edgelowMask)
	}
}

const (
	RegisterProc1intf2FieldGpio21edgehighShift = 23
	RegisterProc1intf2FieldGpio21edgehighMask  = 0x800000
)

func (r *RegisterProc1intf2Type) GetGpio21edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf2FieldGpio21edgehighMask) != 0
}

func (r *RegisterProc1intf2Type) SetGpio21edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf2FieldGpio21edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf2FieldGpio21edgehighMask)
	}
}

const (
	RegisterProc1intf2FieldGpio22levellowShift = 24
	RegisterProc1intf2FieldGpio22levellowMask  = 0x1000000
)

func (r *RegisterProc1intf2Type) GetGpio22levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf2FieldGpio22levellowMask) != 0
}

func (r *RegisterProc1intf2Type) SetGpio22levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf2FieldGpio22levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf2FieldGpio22levellowMask)
	}
}

const (
	RegisterProc1intf2FieldGpio22levelhighShift = 25
	RegisterProc1intf2FieldGpio22levelhighMask  = 0x2000000
)

func (r *RegisterProc1intf2Type) GetGpio22levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf2FieldGpio22levelhighMask) != 0
}

func (r *RegisterProc1intf2Type) SetGpio22levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf2FieldGpio22levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf2FieldGpio22levelhighMask)
	}
}

const (
	RegisterProc1intf2FieldGpio22edgelowShift = 26
	RegisterProc1intf2FieldGpio22edgelowMask  = 0x4000000
)

func (r *RegisterProc1intf2Type) GetGpio22edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf2FieldGpio22edgelowMask) != 0
}

func (r *RegisterProc1intf2Type) SetGpio22edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf2FieldGpio22edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf2FieldGpio22edgelowMask)
	}
}

const (
	RegisterProc1intf2FieldGpio22edgehighShift = 27
	RegisterProc1intf2FieldGpio22edgehighMask  = 0x8000000
)

func (r *RegisterProc1intf2Type) GetGpio22edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf2FieldGpio22edgehighMask) != 0
}

func (r *RegisterProc1intf2Type) SetGpio22edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf2FieldGpio22edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf2FieldGpio22edgehighMask)
	}
}

const (
	RegisterProc1intf2FieldGpio23levellowShift = 28
	RegisterProc1intf2FieldGpio23levellowMask  = 0x10000000
)

func (r *RegisterProc1intf2Type) GetGpio23levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf2FieldGpio23levellowMask) != 0
}

func (r *RegisterProc1intf2Type) SetGpio23levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf2FieldGpio23levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf2FieldGpio23levellowMask)
	}
}

const (
	RegisterProc1intf2FieldGpio23levelhighShift = 29
	RegisterProc1intf2FieldGpio23levelhighMask  = 0x20000000
)

func (r *RegisterProc1intf2Type) GetGpio23levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf2FieldGpio23levelhighMask) != 0
}

func (r *RegisterProc1intf2Type) SetGpio23levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf2FieldGpio23levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf2FieldGpio23levelhighMask)
	}
}

const (
	RegisterProc1intf2FieldGpio23edgelowShift = 30
	RegisterProc1intf2FieldGpio23edgelowMask  = 0x40000000
)

func (r *RegisterProc1intf2Type) GetGpio23edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf2FieldGpio23edgelowMask) != 0
}

func (r *RegisterProc1intf2Type) SetGpio23edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf2FieldGpio23edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf2FieldGpio23edgelowMask)
	}
}

const (
	RegisterProc1intf2FieldGpio23edgehighShift = 31
	RegisterProc1intf2FieldGpio23edgehighMask  = 0x80000000
)

func (r *RegisterProc1intf2Type) GetGpio23edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf2FieldGpio23edgehighMask) != 0
}

func (r *RegisterProc1intf2Type) SetGpio23edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf2FieldGpio23edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf2FieldGpio23edgehighMask)
	}
}

// RegisterProc1intf3Type Interrupt Force for proc1
type RegisterProc1intf3Type uint32

func (r *RegisterProc1intf3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProc1intf3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProc1intf3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProc1intf3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProc1intf3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProc1intf3FieldGpio24levellowShift = 0
	RegisterProc1intf3FieldGpio24levellowMask  = 0x1
)

func (r *RegisterProc1intf3Type) GetGpio24levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf3FieldGpio24levellowMask) != 0
}

func (r *RegisterProc1intf3Type) SetGpio24levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf3FieldGpio24levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf3FieldGpio24levellowMask)
	}
}

const (
	RegisterProc1intf3FieldGpio24levelhighShift = 1
	RegisterProc1intf3FieldGpio24levelhighMask  = 0x2
)

func (r *RegisterProc1intf3Type) GetGpio24levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf3FieldGpio24levelhighMask) != 0
}

func (r *RegisterProc1intf3Type) SetGpio24levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf3FieldGpio24levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf3FieldGpio24levelhighMask)
	}
}

const (
	RegisterProc1intf3FieldGpio24edgelowShift = 2
	RegisterProc1intf3FieldGpio24edgelowMask  = 0x4
)

func (r *RegisterProc1intf3Type) GetGpio24edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf3FieldGpio24edgelowMask) != 0
}

func (r *RegisterProc1intf3Type) SetGpio24edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf3FieldGpio24edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf3FieldGpio24edgelowMask)
	}
}

const (
	RegisterProc1intf3FieldGpio24edgehighShift = 3
	RegisterProc1intf3FieldGpio24edgehighMask  = 0x8
)

func (r *RegisterProc1intf3Type) GetGpio24edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf3FieldGpio24edgehighMask) != 0
}

func (r *RegisterProc1intf3Type) SetGpio24edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf3FieldGpio24edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf3FieldGpio24edgehighMask)
	}
}

const (
	RegisterProc1intf3FieldGpio25levellowShift = 4
	RegisterProc1intf3FieldGpio25levellowMask  = 0x10
)

func (r *RegisterProc1intf3Type) GetGpio25levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf3FieldGpio25levellowMask) != 0
}

func (r *RegisterProc1intf3Type) SetGpio25levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf3FieldGpio25levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf3FieldGpio25levellowMask)
	}
}

const (
	RegisterProc1intf3FieldGpio25levelhighShift = 5
	RegisterProc1intf3FieldGpio25levelhighMask  = 0x20
)

func (r *RegisterProc1intf3Type) GetGpio25levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf3FieldGpio25levelhighMask) != 0
}

func (r *RegisterProc1intf3Type) SetGpio25levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf3FieldGpio25levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf3FieldGpio25levelhighMask)
	}
}

const (
	RegisterProc1intf3FieldGpio25edgelowShift = 6
	RegisterProc1intf3FieldGpio25edgelowMask  = 0x40
)

func (r *RegisterProc1intf3Type) GetGpio25edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf3FieldGpio25edgelowMask) != 0
}

func (r *RegisterProc1intf3Type) SetGpio25edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf3FieldGpio25edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf3FieldGpio25edgelowMask)
	}
}

const (
	RegisterProc1intf3FieldGpio25edgehighShift = 7
	RegisterProc1intf3FieldGpio25edgehighMask  = 0x80
)

func (r *RegisterProc1intf3Type) GetGpio25edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf3FieldGpio25edgehighMask) != 0
}

func (r *RegisterProc1intf3Type) SetGpio25edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf3FieldGpio25edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf3FieldGpio25edgehighMask)
	}
}

const (
	RegisterProc1intf3FieldGpio26levellowShift = 8
	RegisterProc1intf3FieldGpio26levellowMask  = 0x100
)

func (r *RegisterProc1intf3Type) GetGpio26levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf3FieldGpio26levellowMask) != 0
}

func (r *RegisterProc1intf3Type) SetGpio26levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf3FieldGpio26levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf3FieldGpio26levellowMask)
	}
}

const (
	RegisterProc1intf3FieldGpio26levelhighShift = 9
	RegisterProc1intf3FieldGpio26levelhighMask  = 0x200
)

func (r *RegisterProc1intf3Type) GetGpio26levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf3FieldGpio26levelhighMask) != 0
}

func (r *RegisterProc1intf3Type) SetGpio26levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf3FieldGpio26levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf3FieldGpio26levelhighMask)
	}
}

const (
	RegisterProc1intf3FieldGpio26edgelowShift = 10
	RegisterProc1intf3FieldGpio26edgelowMask  = 0x400
)

func (r *RegisterProc1intf3Type) GetGpio26edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf3FieldGpio26edgelowMask) != 0
}

func (r *RegisterProc1intf3Type) SetGpio26edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf3FieldGpio26edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf3FieldGpio26edgelowMask)
	}
}

const (
	RegisterProc1intf3FieldGpio26edgehighShift = 11
	RegisterProc1intf3FieldGpio26edgehighMask  = 0x800
)

func (r *RegisterProc1intf3Type) GetGpio26edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf3FieldGpio26edgehighMask) != 0
}

func (r *RegisterProc1intf3Type) SetGpio26edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf3FieldGpio26edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf3FieldGpio26edgehighMask)
	}
}

const (
	RegisterProc1intf3FieldGpio27levellowShift = 12
	RegisterProc1intf3FieldGpio27levellowMask  = 0x1000
)

func (r *RegisterProc1intf3Type) GetGpio27levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf3FieldGpio27levellowMask) != 0
}

func (r *RegisterProc1intf3Type) SetGpio27levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf3FieldGpio27levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf3FieldGpio27levellowMask)
	}
}

const (
	RegisterProc1intf3FieldGpio27levelhighShift = 13
	RegisterProc1intf3FieldGpio27levelhighMask  = 0x2000
)

func (r *RegisterProc1intf3Type) GetGpio27levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf3FieldGpio27levelhighMask) != 0
}

func (r *RegisterProc1intf3Type) SetGpio27levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf3FieldGpio27levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf3FieldGpio27levelhighMask)
	}
}

const (
	RegisterProc1intf3FieldGpio27edgelowShift = 14
	RegisterProc1intf3FieldGpio27edgelowMask  = 0x4000
)

func (r *RegisterProc1intf3Type) GetGpio27edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf3FieldGpio27edgelowMask) != 0
}

func (r *RegisterProc1intf3Type) SetGpio27edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf3FieldGpio27edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf3FieldGpio27edgelowMask)
	}
}

const (
	RegisterProc1intf3FieldGpio27edgehighShift = 15
	RegisterProc1intf3FieldGpio27edgehighMask  = 0x8000
)

func (r *RegisterProc1intf3Type) GetGpio27edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf3FieldGpio27edgehighMask) != 0
}

func (r *RegisterProc1intf3Type) SetGpio27edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf3FieldGpio27edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf3FieldGpio27edgehighMask)
	}
}

const (
	RegisterProc1intf3FieldGpio28levellowShift = 16
	RegisterProc1intf3FieldGpio28levellowMask  = 0x10000
)

func (r *RegisterProc1intf3Type) GetGpio28levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf3FieldGpio28levellowMask) != 0
}

func (r *RegisterProc1intf3Type) SetGpio28levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf3FieldGpio28levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf3FieldGpio28levellowMask)
	}
}

const (
	RegisterProc1intf3FieldGpio28levelhighShift = 17
	RegisterProc1intf3FieldGpio28levelhighMask  = 0x20000
)

func (r *RegisterProc1intf3Type) GetGpio28levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf3FieldGpio28levelhighMask) != 0
}

func (r *RegisterProc1intf3Type) SetGpio28levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf3FieldGpio28levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf3FieldGpio28levelhighMask)
	}
}

const (
	RegisterProc1intf3FieldGpio28edgelowShift = 18
	RegisterProc1intf3FieldGpio28edgelowMask  = 0x40000
)

func (r *RegisterProc1intf3Type) GetGpio28edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf3FieldGpio28edgelowMask) != 0
}

func (r *RegisterProc1intf3Type) SetGpio28edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf3FieldGpio28edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf3FieldGpio28edgelowMask)
	}
}

const (
	RegisterProc1intf3FieldGpio28edgehighShift = 19
	RegisterProc1intf3FieldGpio28edgehighMask  = 0x80000
)

func (r *RegisterProc1intf3Type) GetGpio28edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf3FieldGpio28edgehighMask) != 0
}

func (r *RegisterProc1intf3Type) SetGpio28edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf3FieldGpio28edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf3FieldGpio28edgehighMask)
	}
}

const (
	RegisterProc1intf3FieldGpio29levellowShift = 20
	RegisterProc1intf3FieldGpio29levellowMask  = 0x100000
)

func (r *RegisterProc1intf3Type) GetGpio29levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf3FieldGpio29levellowMask) != 0
}

func (r *RegisterProc1intf3Type) SetGpio29levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf3FieldGpio29levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf3FieldGpio29levellowMask)
	}
}

const (
	RegisterProc1intf3FieldGpio29levelhighShift = 21
	RegisterProc1intf3FieldGpio29levelhighMask  = 0x200000
)

func (r *RegisterProc1intf3Type) GetGpio29levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf3FieldGpio29levelhighMask) != 0
}

func (r *RegisterProc1intf3Type) SetGpio29levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf3FieldGpio29levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf3FieldGpio29levelhighMask)
	}
}

const (
	RegisterProc1intf3FieldGpio29edgelowShift = 22
	RegisterProc1intf3FieldGpio29edgelowMask  = 0x400000
)

func (r *RegisterProc1intf3Type) GetGpio29edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf3FieldGpio29edgelowMask) != 0
}

func (r *RegisterProc1intf3Type) SetGpio29edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf3FieldGpio29edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf3FieldGpio29edgelowMask)
	}
}

const (
	RegisterProc1intf3FieldGpio29edgehighShift = 23
	RegisterProc1intf3FieldGpio29edgehighMask  = 0x800000
)

func (r *RegisterProc1intf3Type) GetGpio29edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1intf3FieldGpio29edgehighMask) != 0
}

func (r *RegisterProc1intf3Type) SetGpio29edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProc1intf3FieldGpio29edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProc1intf3FieldGpio29edgehighMask)
	}
}

// RegisterProc1ints0Type Interrupt status after masking & forcing for proc1
type RegisterProc1ints0Type uint32

func (r *RegisterProc1ints0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProc1ints0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProc1ints0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProc1ints0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProc1ints0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProc1ints0FieldGpio0levellowShift = 0
	RegisterProc1ints0FieldGpio0levellowMask  = 0x1
)

func (r *RegisterProc1ints0Type) GetGpio0levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints0FieldGpio0levellowMask) != 0
}

const (
	RegisterProc1ints0FieldGpio0levelhighShift = 1
	RegisterProc1ints0FieldGpio0levelhighMask  = 0x2
)

func (r *RegisterProc1ints0Type) GetGpio0levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints0FieldGpio0levelhighMask) != 0
}

const (
	RegisterProc1ints0FieldGpio0edgelowShift = 2
	RegisterProc1ints0FieldGpio0edgelowMask  = 0x4
)

func (r *RegisterProc1ints0Type) GetGpio0edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints0FieldGpio0edgelowMask) != 0
}

const (
	RegisterProc1ints0FieldGpio0edgehighShift = 3
	RegisterProc1ints0FieldGpio0edgehighMask  = 0x8
)

func (r *RegisterProc1ints0Type) GetGpio0edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints0FieldGpio0edgehighMask) != 0
}

const (
	RegisterProc1ints0FieldGpio1levellowShift = 4
	RegisterProc1ints0FieldGpio1levellowMask  = 0x10
)

func (r *RegisterProc1ints0Type) GetGpio1levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints0FieldGpio1levellowMask) != 0
}

const (
	RegisterProc1ints0FieldGpio1levelhighShift = 5
	RegisterProc1ints0FieldGpio1levelhighMask  = 0x20
)

func (r *RegisterProc1ints0Type) GetGpio1levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints0FieldGpio1levelhighMask) != 0
}

const (
	RegisterProc1ints0FieldGpio1edgelowShift = 6
	RegisterProc1ints0FieldGpio1edgelowMask  = 0x40
)

func (r *RegisterProc1ints0Type) GetGpio1edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints0FieldGpio1edgelowMask) != 0
}

const (
	RegisterProc1ints0FieldGpio1edgehighShift = 7
	RegisterProc1ints0FieldGpio1edgehighMask  = 0x80
)

func (r *RegisterProc1ints0Type) GetGpio1edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints0FieldGpio1edgehighMask) != 0
}

const (
	RegisterProc1ints0FieldGpio2levellowShift = 8
	RegisterProc1ints0FieldGpio2levellowMask  = 0x100
)

func (r *RegisterProc1ints0Type) GetGpio2levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints0FieldGpio2levellowMask) != 0
}

const (
	RegisterProc1ints0FieldGpio2levelhighShift = 9
	RegisterProc1ints0FieldGpio2levelhighMask  = 0x200
)

func (r *RegisterProc1ints0Type) GetGpio2levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints0FieldGpio2levelhighMask) != 0
}

const (
	RegisterProc1ints0FieldGpio2edgelowShift = 10
	RegisterProc1ints0FieldGpio2edgelowMask  = 0x400
)

func (r *RegisterProc1ints0Type) GetGpio2edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints0FieldGpio2edgelowMask) != 0
}

const (
	RegisterProc1ints0FieldGpio2edgehighShift = 11
	RegisterProc1ints0FieldGpio2edgehighMask  = 0x800
)

func (r *RegisterProc1ints0Type) GetGpio2edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints0FieldGpio2edgehighMask) != 0
}

const (
	RegisterProc1ints0FieldGpio3levellowShift = 12
	RegisterProc1ints0FieldGpio3levellowMask  = 0x1000
)

func (r *RegisterProc1ints0Type) GetGpio3levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints0FieldGpio3levellowMask) != 0
}

const (
	RegisterProc1ints0FieldGpio3levelhighShift = 13
	RegisterProc1ints0FieldGpio3levelhighMask  = 0x2000
)

func (r *RegisterProc1ints0Type) GetGpio3levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints0FieldGpio3levelhighMask) != 0
}

const (
	RegisterProc1ints0FieldGpio3edgelowShift = 14
	RegisterProc1ints0FieldGpio3edgelowMask  = 0x4000
)

func (r *RegisterProc1ints0Type) GetGpio3edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints0FieldGpio3edgelowMask) != 0
}

const (
	RegisterProc1ints0FieldGpio3edgehighShift = 15
	RegisterProc1ints0FieldGpio3edgehighMask  = 0x8000
)

func (r *RegisterProc1ints0Type) GetGpio3edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints0FieldGpio3edgehighMask) != 0
}

const (
	RegisterProc1ints0FieldGpio4levellowShift = 16
	RegisterProc1ints0FieldGpio4levellowMask  = 0x10000
)

func (r *RegisterProc1ints0Type) GetGpio4levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints0FieldGpio4levellowMask) != 0
}

const (
	RegisterProc1ints0FieldGpio4levelhighShift = 17
	RegisterProc1ints0FieldGpio4levelhighMask  = 0x20000
)

func (r *RegisterProc1ints0Type) GetGpio4levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints0FieldGpio4levelhighMask) != 0
}

const (
	RegisterProc1ints0FieldGpio4edgelowShift = 18
	RegisterProc1ints0FieldGpio4edgelowMask  = 0x40000
)

func (r *RegisterProc1ints0Type) GetGpio4edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints0FieldGpio4edgelowMask) != 0
}

const (
	RegisterProc1ints0FieldGpio4edgehighShift = 19
	RegisterProc1ints0FieldGpio4edgehighMask  = 0x80000
)

func (r *RegisterProc1ints0Type) GetGpio4edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints0FieldGpio4edgehighMask) != 0
}

const (
	RegisterProc1ints0FieldGpio5levellowShift = 20
	RegisterProc1ints0FieldGpio5levellowMask  = 0x100000
)

func (r *RegisterProc1ints0Type) GetGpio5levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints0FieldGpio5levellowMask) != 0
}

const (
	RegisterProc1ints0FieldGpio5levelhighShift = 21
	RegisterProc1ints0FieldGpio5levelhighMask  = 0x200000
)

func (r *RegisterProc1ints0Type) GetGpio5levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints0FieldGpio5levelhighMask) != 0
}

const (
	RegisterProc1ints0FieldGpio5edgelowShift = 22
	RegisterProc1ints0FieldGpio5edgelowMask  = 0x400000
)

func (r *RegisterProc1ints0Type) GetGpio5edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints0FieldGpio5edgelowMask) != 0
}

const (
	RegisterProc1ints0FieldGpio5edgehighShift = 23
	RegisterProc1ints0FieldGpio5edgehighMask  = 0x800000
)

func (r *RegisterProc1ints0Type) GetGpio5edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints0FieldGpio5edgehighMask) != 0
}

const (
	RegisterProc1ints0FieldGpio6levellowShift = 24
	RegisterProc1ints0FieldGpio6levellowMask  = 0x1000000
)

func (r *RegisterProc1ints0Type) GetGpio6levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints0FieldGpio6levellowMask) != 0
}

const (
	RegisterProc1ints0FieldGpio6levelhighShift = 25
	RegisterProc1ints0FieldGpio6levelhighMask  = 0x2000000
)

func (r *RegisterProc1ints0Type) GetGpio6levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints0FieldGpio6levelhighMask) != 0
}

const (
	RegisterProc1ints0FieldGpio6edgelowShift = 26
	RegisterProc1ints0FieldGpio6edgelowMask  = 0x4000000
)

func (r *RegisterProc1ints0Type) GetGpio6edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints0FieldGpio6edgelowMask) != 0
}

const (
	RegisterProc1ints0FieldGpio6edgehighShift = 27
	RegisterProc1ints0FieldGpio6edgehighMask  = 0x8000000
)

func (r *RegisterProc1ints0Type) GetGpio6edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints0FieldGpio6edgehighMask) != 0
}

const (
	RegisterProc1ints0FieldGpio7levellowShift = 28
	RegisterProc1ints0FieldGpio7levellowMask  = 0x10000000
)

func (r *RegisterProc1ints0Type) GetGpio7levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints0FieldGpio7levellowMask) != 0
}

const (
	RegisterProc1ints0FieldGpio7levelhighShift = 29
	RegisterProc1ints0FieldGpio7levelhighMask  = 0x20000000
)

func (r *RegisterProc1ints0Type) GetGpio7levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints0FieldGpio7levelhighMask) != 0
}

const (
	RegisterProc1ints0FieldGpio7edgelowShift = 30
	RegisterProc1ints0FieldGpio7edgelowMask  = 0x40000000
)

func (r *RegisterProc1ints0Type) GetGpio7edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints0FieldGpio7edgelowMask) != 0
}

const (
	RegisterProc1ints0FieldGpio7edgehighShift = 31
	RegisterProc1ints0FieldGpio7edgehighMask  = 0x80000000
)

func (r *RegisterProc1ints0Type) GetGpio7edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints0FieldGpio7edgehighMask) != 0
}

// RegisterProc1ints1Type Interrupt status after masking & forcing for proc1
type RegisterProc1ints1Type uint32

func (r *RegisterProc1ints1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProc1ints1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProc1ints1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProc1ints1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProc1ints1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProc1ints1FieldGpio8levellowShift = 0
	RegisterProc1ints1FieldGpio8levellowMask  = 0x1
)

func (r *RegisterProc1ints1Type) GetGpio8levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints1FieldGpio8levellowMask) != 0
}

const (
	RegisterProc1ints1FieldGpio8levelhighShift = 1
	RegisterProc1ints1FieldGpio8levelhighMask  = 0x2
)

func (r *RegisterProc1ints1Type) GetGpio8levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints1FieldGpio8levelhighMask) != 0
}

const (
	RegisterProc1ints1FieldGpio8edgelowShift = 2
	RegisterProc1ints1FieldGpio8edgelowMask  = 0x4
)

func (r *RegisterProc1ints1Type) GetGpio8edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints1FieldGpio8edgelowMask) != 0
}

const (
	RegisterProc1ints1FieldGpio8edgehighShift = 3
	RegisterProc1ints1FieldGpio8edgehighMask  = 0x8
)

func (r *RegisterProc1ints1Type) GetGpio8edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints1FieldGpio8edgehighMask) != 0
}

const (
	RegisterProc1ints1FieldGpio9levellowShift = 4
	RegisterProc1ints1FieldGpio9levellowMask  = 0x10
)

func (r *RegisterProc1ints1Type) GetGpio9levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints1FieldGpio9levellowMask) != 0
}

const (
	RegisterProc1ints1FieldGpio9levelhighShift = 5
	RegisterProc1ints1FieldGpio9levelhighMask  = 0x20
)

func (r *RegisterProc1ints1Type) GetGpio9levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints1FieldGpio9levelhighMask) != 0
}

const (
	RegisterProc1ints1FieldGpio9edgelowShift = 6
	RegisterProc1ints1FieldGpio9edgelowMask  = 0x40
)

func (r *RegisterProc1ints1Type) GetGpio9edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints1FieldGpio9edgelowMask) != 0
}

const (
	RegisterProc1ints1FieldGpio9edgehighShift = 7
	RegisterProc1ints1FieldGpio9edgehighMask  = 0x80
)

func (r *RegisterProc1ints1Type) GetGpio9edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints1FieldGpio9edgehighMask) != 0
}

const (
	RegisterProc1ints1FieldGpio10levellowShift = 8
	RegisterProc1ints1FieldGpio10levellowMask  = 0x100
)

func (r *RegisterProc1ints1Type) GetGpio10levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints1FieldGpio10levellowMask) != 0
}

const (
	RegisterProc1ints1FieldGpio10levelhighShift = 9
	RegisterProc1ints1FieldGpio10levelhighMask  = 0x200
)

func (r *RegisterProc1ints1Type) GetGpio10levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints1FieldGpio10levelhighMask) != 0
}

const (
	RegisterProc1ints1FieldGpio10edgelowShift = 10
	RegisterProc1ints1FieldGpio10edgelowMask  = 0x400
)

func (r *RegisterProc1ints1Type) GetGpio10edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints1FieldGpio10edgelowMask) != 0
}

const (
	RegisterProc1ints1FieldGpio10edgehighShift = 11
	RegisterProc1ints1FieldGpio10edgehighMask  = 0x800
)

func (r *RegisterProc1ints1Type) GetGpio10edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints1FieldGpio10edgehighMask) != 0
}

const (
	RegisterProc1ints1FieldGpio11levellowShift = 12
	RegisterProc1ints1FieldGpio11levellowMask  = 0x1000
)

func (r *RegisterProc1ints1Type) GetGpio11levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints1FieldGpio11levellowMask) != 0
}

const (
	RegisterProc1ints1FieldGpio11levelhighShift = 13
	RegisterProc1ints1FieldGpio11levelhighMask  = 0x2000
)

func (r *RegisterProc1ints1Type) GetGpio11levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints1FieldGpio11levelhighMask) != 0
}

const (
	RegisterProc1ints1FieldGpio11edgelowShift = 14
	RegisterProc1ints1FieldGpio11edgelowMask  = 0x4000
)

func (r *RegisterProc1ints1Type) GetGpio11edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints1FieldGpio11edgelowMask) != 0
}

const (
	RegisterProc1ints1FieldGpio11edgehighShift = 15
	RegisterProc1ints1FieldGpio11edgehighMask  = 0x8000
)

func (r *RegisterProc1ints1Type) GetGpio11edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints1FieldGpio11edgehighMask) != 0
}

const (
	RegisterProc1ints1FieldGpio12levellowShift = 16
	RegisterProc1ints1FieldGpio12levellowMask  = 0x10000
)

func (r *RegisterProc1ints1Type) GetGpio12levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints1FieldGpio12levellowMask) != 0
}

const (
	RegisterProc1ints1FieldGpio12levelhighShift = 17
	RegisterProc1ints1FieldGpio12levelhighMask  = 0x20000
)

func (r *RegisterProc1ints1Type) GetGpio12levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints1FieldGpio12levelhighMask) != 0
}

const (
	RegisterProc1ints1FieldGpio12edgelowShift = 18
	RegisterProc1ints1FieldGpio12edgelowMask  = 0x40000
)

func (r *RegisterProc1ints1Type) GetGpio12edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints1FieldGpio12edgelowMask) != 0
}

const (
	RegisterProc1ints1FieldGpio12edgehighShift = 19
	RegisterProc1ints1FieldGpio12edgehighMask  = 0x80000
)

func (r *RegisterProc1ints1Type) GetGpio12edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints1FieldGpio12edgehighMask) != 0
}

const (
	RegisterProc1ints1FieldGpio13levellowShift = 20
	RegisterProc1ints1FieldGpio13levellowMask  = 0x100000
)

func (r *RegisterProc1ints1Type) GetGpio13levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints1FieldGpio13levellowMask) != 0
}

const (
	RegisterProc1ints1FieldGpio13levelhighShift = 21
	RegisterProc1ints1FieldGpio13levelhighMask  = 0x200000
)

func (r *RegisterProc1ints1Type) GetGpio13levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints1FieldGpio13levelhighMask) != 0
}

const (
	RegisterProc1ints1FieldGpio13edgelowShift = 22
	RegisterProc1ints1FieldGpio13edgelowMask  = 0x400000
)

func (r *RegisterProc1ints1Type) GetGpio13edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints1FieldGpio13edgelowMask) != 0
}

const (
	RegisterProc1ints1FieldGpio13edgehighShift = 23
	RegisterProc1ints1FieldGpio13edgehighMask  = 0x800000
)

func (r *RegisterProc1ints1Type) GetGpio13edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints1FieldGpio13edgehighMask) != 0
}

const (
	RegisterProc1ints1FieldGpio14levellowShift = 24
	RegisterProc1ints1FieldGpio14levellowMask  = 0x1000000
)

func (r *RegisterProc1ints1Type) GetGpio14levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints1FieldGpio14levellowMask) != 0
}

const (
	RegisterProc1ints1FieldGpio14levelhighShift = 25
	RegisterProc1ints1FieldGpio14levelhighMask  = 0x2000000
)

func (r *RegisterProc1ints1Type) GetGpio14levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints1FieldGpio14levelhighMask) != 0
}

const (
	RegisterProc1ints1FieldGpio14edgelowShift = 26
	RegisterProc1ints1FieldGpio14edgelowMask  = 0x4000000
)

func (r *RegisterProc1ints1Type) GetGpio14edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints1FieldGpio14edgelowMask) != 0
}

const (
	RegisterProc1ints1FieldGpio14edgehighShift = 27
	RegisterProc1ints1FieldGpio14edgehighMask  = 0x8000000
)

func (r *RegisterProc1ints1Type) GetGpio14edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints1FieldGpio14edgehighMask) != 0
}

const (
	RegisterProc1ints1FieldGpio15levellowShift = 28
	RegisterProc1ints1FieldGpio15levellowMask  = 0x10000000
)

func (r *RegisterProc1ints1Type) GetGpio15levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints1FieldGpio15levellowMask) != 0
}

const (
	RegisterProc1ints1FieldGpio15levelhighShift = 29
	RegisterProc1ints1FieldGpio15levelhighMask  = 0x20000000
)

func (r *RegisterProc1ints1Type) GetGpio15levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints1FieldGpio15levelhighMask) != 0
}

const (
	RegisterProc1ints1FieldGpio15edgelowShift = 30
	RegisterProc1ints1FieldGpio15edgelowMask  = 0x40000000
)

func (r *RegisterProc1ints1Type) GetGpio15edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints1FieldGpio15edgelowMask) != 0
}

const (
	RegisterProc1ints1FieldGpio15edgehighShift = 31
	RegisterProc1ints1FieldGpio15edgehighMask  = 0x80000000
)

func (r *RegisterProc1ints1Type) GetGpio15edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints1FieldGpio15edgehighMask) != 0
}

// RegisterProc1ints2Type Interrupt status after masking & forcing for proc1
type RegisterProc1ints2Type uint32

func (r *RegisterProc1ints2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProc1ints2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProc1ints2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProc1ints2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProc1ints2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProc1ints2FieldGpio16levellowShift = 0
	RegisterProc1ints2FieldGpio16levellowMask  = 0x1
)

func (r *RegisterProc1ints2Type) GetGpio16levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints2FieldGpio16levellowMask) != 0
}

const (
	RegisterProc1ints2FieldGpio16levelhighShift = 1
	RegisterProc1ints2FieldGpio16levelhighMask  = 0x2
)

func (r *RegisterProc1ints2Type) GetGpio16levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints2FieldGpio16levelhighMask) != 0
}

const (
	RegisterProc1ints2FieldGpio16edgelowShift = 2
	RegisterProc1ints2FieldGpio16edgelowMask  = 0x4
)

func (r *RegisterProc1ints2Type) GetGpio16edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints2FieldGpio16edgelowMask) != 0
}

const (
	RegisterProc1ints2FieldGpio16edgehighShift = 3
	RegisterProc1ints2FieldGpio16edgehighMask  = 0x8
)

func (r *RegisterProc1ints2Type) GetGpio16edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints2FieldGpio16edgehighMask) != 0
}

const (
	RegisterProc1ints2FieldGpio17levellowShift = 4
	RegisterProc1ints2FieldGpio17levellowMask  = 0x10
)

func (r *RegisterProc1ints2Type) GetGpio17levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints2FieldGpio17levellowMask) != 0
}

const (
	RegisterProc1ints2FieldGpio17levelhighShift = 5
	RegisterProc1ints2FieldGpio17levelhighMask  = 0x20
)

func (r *RegisterProc1ints2Type) GetGpio17levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints2FieldGpio17levelhighMask) != 0
}

const (
	RegisterProc1ints2FieldGpio17edgelowShift = 6
	RegisterProc1ints2FieldGpio17edgelowMask  = 0x40
)

func (r *RegisterProc1ints2Type) GetGpio17edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints2FieldGpio17edgelowMask) != 0
}

const (
	RegisterProc1ints2FieldGpio17edgehighShift = 7
	RegisterProc1ints2FieldGpio17edgehighMask  = 0x80
)

func (r *RegisterProc1ints2Type) GetGpio17edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints2FieldGpio17edgehighMask) != 0
}

const (
	RegisterProc1ints2FieldGpio18levellowShift = 8
	RegisterProc1ints2FieldGpio18levellowMask  = 0x100
)

func (r *RegisterProc1ints2Type) GetGpio18levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints2FieldGpio18levellowMask) != 0
}

const (
	RegisterProc1ints2FieldGpio18levelhighShift = 9
	RegisterProc1ints2FieldGpio18levelhighMask  = 0x200
)

func (r *RegisterProc1ints2Type) GetGpio18levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints2FieldGpio18levelhighMask) != 0
}

const (
	RegisterProc1ints2FieldGpio18edgelowShift = 10
	RegisterProc1ints2FieldGpio18edgelowMask  = 0x400
)

func (r *RegisterProc1ints2Type) GetGpio18edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints2FieldGpio18edgelowMask) != 0
}

const (
	RegisterProc1ints2FieldGpio18edgehighShift = 11
	RegisterProc1ints2FieldGpio18edgehighMask  = 0x800
)

func (r *RegisterProc1ints2Type) GetGpio18edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints2FieldGpio18edgehighMask) != 0
}

const (
	RegisterProc1ints2FieldGpio19levellowShift = 12
	RegisterProc1ints2FieldGpio19levellowMask  = 0x1000
)

func (r *RegisterProc1ints2Type) GetGpio19levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints2FieldGpio19levellowMask) != 0
}

const (
	RegisterProc1ints2FieldGpio19levelhighShift = 13
	RegisterProc1ints2FieldGpio19levelhighMask  = 0x2000
)

func (r *RegisterProc1ints2Type) GetGpio19levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints2FieldGpio19levelhighMask) != 0
}

const (
	RegisterProc1ints2FieldGpio19edgelowShift = 14
	RegisterProc1ints2FieldGpio19edgelowMask  = 0x4000
)

func (r *RegisterProc1ints2Type) GetGpio19edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints2FieldGpio19edgelowMask) != 0
}

const (
	RegisterProc1ints2FieldGpio19edgehighShift = 15
	RegisterProc1ints2FieldGpio19edgehighMask  = 0x8000
)

func (r *RegisterProc1ints2Type) GetGpio19edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints2FieldGpio19edgehighMask) != 0
}

const (
	RegisterProc1ints2FieldGpio20levellowShift = 16
	RegisterProc1ints2FieldGpio20levellowMask  = 0x10000
)

func (r *RegisterProc1ints2Type) GetGpio20levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints2FieldGpio20levellowMask) != 0
}

const (
	RegisterProc1ints2FieldGpio20levelhighShift = 17
	RegisterProc1ints2FieldGpio20levelhighMask  = 0x20000
)

func (r *RegisterProc1ints2Type) GetGpio20levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints2FieldGpio20levelhighMask) != 0
}

const (
	RegisterProc1ints2FieldGpio20edgelowShift = 18
	RegisterProc1ints2FieldGpio20edgelowMask  = 0x40000
)

func (r *RegisterProc1ints2Type) GetGpio20edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints2FieldGpio20edgelowMask) != 0
}

const (
	RegisterProc1ints2FieldGpio20edgehighShift = 19
	RegisterProc1ints2FieldGpio20edgehighMask  = 0x80000
)

func (r *RegisterProc1ints2Type) GetGpio20edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints2FieldGpio20edgehighMask) != 0
}

const (
	RegisterProc1ints2FieldGpio21levellowShift = 20
	RegisterProc1ints2FieldGpio21levellowMask  = 0x100000
)

func (r *RegisterProc1ints2Type) GetGpio21levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints2FieldGpio21levellowMask) != 0
}

const (
	RegisterProc1ints2FieldGpio21levelhighShift = 21
	RegisterProc1ints2FieldGpio21levelhighMask  = 0x200000
)

func (r *RegisterProc1ints2Type) GetGpio21levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints2FieldGpio21levelhighMask) != 0
}

const (
	RegisterProc1ints2FieldGpio21edgelowShift = 22
	RegisterProc1ints2FieldGpio21edgelowMask  = 0x400000
)

func (r *RegisterProc1ints2Type) GetGpio21edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints2FieldGpio21edgelowMask) != 0
}

const (
	RegisterProc1ints2FieldGpio21edgehighShift = 23
	RegisterProc1ints2FieldGpio21edgehighMask  = 0x800000
)

func (r *RegisterProc1ints2Type) GetGpio21edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints2FieldGpio21edgehighMask) != 0
}

const (
	RegisterProc1ints2FieldGpio22levellowShift = 24
	RegisterProc1ints2FieldGpio22levellowMask  = 0x1000000
)

func (r *RegisterProc1ints2Type) GetGpio22levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints2FieldGpio22levellowMask) != 0
}

const (
	RegisterProc1ints2FieldGpio22levelhighShift = 25
	RegisterProc1ints2FieldGpio22levelhighMask  = 0x2000000
)

func (r *RegisterProc1ints2Type) GetGpio22levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints2FieldGpio22levelhighMask) != 0
}

const (
	RegisterProc1ints2FieldGpio22edgelowShift = 26
	RegisterProc1ints2FieldGpio22edgelowMask  = 0x4000000
)

func (r *RegisterProc1ints2Type) GetGpio22edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints2FieldGpio22edgelowMask) != 0
}

const (
	RegisterProc1ints2FieldGpio22edgehighShift = 27
	RegisterProc1ints2FieldGpio22edgehighMask  = 0x8000000
)

func (r *RegisterProc1ints2Type) GetGpio22edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints2FieldGpio22edgehighMask) != 0
}

const (
	RegisterProc1ints2FieldGpio23levellowShift = 28
	RegisterProc1ints2FieldGpio23levellowMask  = 0x10000000
)

func (r *RegisterProc1ints2Type) GetGpio23levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints2FieldGpio23levellowMask) != 0
}

const (
	RegisterProc1ints2FieldGpio23levelhighShift = 29
	RegisterProc1ints2FieldGpio23levelhighMask  = 0x20000000
)

func (r *RegisterProc1ints2Type) GetGpio23levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints2FieldGpio23levelhighMask) != 0
}

const (
	RegisterProc1ints2FieldGpio23edgelowShift = 30
	RegisterProc1ints2FieldGpio23edgelowMask  = 0x40000000
)

func (r *RegisterProc1ints2Type) GetGpio23edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints2FieldGpio23edgelowMask) != 0
}

const (
	RegisterProc1ints2FieldGpio23edgehighShift = 31
	RegisterProc1ints2FieldGpio23edgehighMask  = 0x80000000
)

func (r *RegisterProc1ints2Type) GetGpio23edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints2FieldGpio23edgehighMask) != 0
}

// RegisterProc1ints3Type Interrupt status after masking & forcing for proc1
type RegisterProc1ints3Type uint32

func (r *RegisterProc1ints3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProc1ints3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProc1ints3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProc1ints3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProc1ints3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProc1ints3FieldGpio24levellowShift = 0
	RegisterProc1ints3FieldGpio24levellowMask  = 0x1
)

func (r *RegisterProc1ints3Type) GetGpio24levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints3FieldGpio24levellowMask) != 0
}

const (
	RegisterProc1ints3FieldGpio24levelhighShift = 1
	RegisterProc1ints3FieldGpio24levelhighMask  = 0x2
)

func (r *RegisterProc1ints3Type) GetGpio24levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints3FieldGpio24levelhighMask) != 0
}

const (
	RegisterProc1ints3FieldGpio24edgelowShift = 2
	RegisterProc1ints3FieldGpio24edgelowMask  = 0x4
)

func (r *RegisterProc1ints3Type) GetGpio24edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints3FieldGpio24edgelowMask) != 0
}

const (
	RegisterProc1ints3FieldGpio24edgehighShift = 3
	RegisterProc1ints3FieldGpio24edgehighMask  = 0x8
)

func (r *RegisterProc1ints3Type) GetGpio24edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints3FieldGpio24edgehighMask) != 0
}

const (
	RegisterProc1ints3FieldGpio25levellowShift = 4
	RegisterProc1ints3FieldGpio25levellowMask  = 0x10
)

func (r *RegisterProc1ints3Type) GetGpio25levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints3FieldGpio25levellowMask) != 0
}

const (
	RegisterProc1ints3FieldGpio25levelhighShift = 5
	RegisterProc1ints3FieldGpio25levelhighMask  = 0x20
)

func (r *RegisterProc1ints3Type) GetGpio25levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints3FieldGpio25levelhighMask) != 0
}

const (
	RegisterProc1ints3FieldGpio25edgelowShift = 6
	RegisterProc1ints3FieldGpio25edgelowMask  = 0x40
)

func (r *RegisterProc1ints3Type) GetGpio25edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints3FieldGpio25edgelowMask) != 0
}

const (
	RegisterProc1ints3FieldGpio25edgehighShift = 7
	RegisterProc1ints3FieldGpio25edgehighMask  = 0x80
)

func (r *RegisterProc1ints3Type) GetGpio25edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints3FieldGpio25edgehighMask) != 0
}

const (
	RegisterProc1ints3FieldGpio26levellowShift = 8
	RegisterProc1ints3FieldGpio26levellowMask  = 0x100
)

func (r *RegisterProc1ints3Type) GetGpio26levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints3FieldGpio26levellowMask) != 0
}

const (
	RegisterProc1ints3FieldGpio26levelhighShift = 9
	RegisterProc1ints3FieldGpio26levelhighMask  = 0x200
)

func (r *RegisterProc1ints3Type) GetGpio26levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints3FieldGpio26levelhighMask) != 0
}

const (
	RegisterProc1ints3FieldGpio26edgelowShift = 10
	RegisterProc1ints3FieldGpio26edgelowMask  = 0x400
)

func (r *RegisterProc1ints3Type) GetGpio26edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints3FieldGpio26edgelowMask) != 0
}

const (
	RegisterProc1ints3FieldGpio26edgehighShift = 11
	RegisterProc1ints3FieldGpio26edgehighMask  = 0x800
)

func (r *RegisterProc1ints3Type) GetGpio26edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints3FieldGpio26edgehighMask) != 0
}

const (
	RegisterProc1ints3FieldGpio27levellowShift = 12
	RegisterProc1ints3FieldGpio27levellowMask  = 0x1000
)

func (r *RegisterProc1ints3Type) GetGpio27levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints3FieldGpio27levellowMask) != 0
}

const (
	RegisterProc1ints3FieldGpio27levelhighShift = 13
	RegisterProc1ints3FieldGpio27levelhighMask  = 0x2000
)

func (r *RegisterProc1ints3Type) GetGpio27levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints3FieldGpio27levelhighMask) != 0
}

const (
	RegisterProc1ints3FieldGpio27edgelowShift = 14
	RegisterProc1ints3FieldGpio27edgelowMask  = 0x4000
)

func (r *RegisterProc1ints3Type) GetGpio27edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints3FieldGpio27edgelowMask) != 0
}

const (
	RegisterProc1ints3FieldGpio27edgehighShift = 15
	RegisterProc1ints3FieldGpio27edgehighMask  = 0x8000
)

func (r *RegisterProc1ints3Type) GetGpio27edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints3FieldGpio27edgehighMask) != 0
}

const (
	RegisterProc1ints3FieldGpio28levellowShift = 16
	RegisterProc1ints3FieldGpio28levellowMask  = 0x10000
)

func (r *RegisterProc1ints3Type) GetGpio28levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints3FieldGpio28levellowMask) != 0
}

const (
	RegisterProc1ints3FieldGpio28levelhighShift = 17
	RegisterProc1ints3FieldGpio28levelhighMask  = 0x20000
)

func (r *RegisterProc1ints3Type) GetGpio28levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints3FieldGpio28levelhighMask) != 0
}

const (
	RegisterProc1ints3FieldGpio28edgelowShift = 18
	RegisterProc1ints3FieldGpio28edgelowMask  = 0x40000
)

func (r *RegisterProc1ints3Type) GetGpio28edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints3FieldGpio28edgelowMask) != 0
}

const (
	RegisterProc1ints3FieldGpio28edgehighShift = 19
	RegisterProc1ints3FieldGpio28edgehighMask  = 0x80000
)

func (r *RegisterProc1ints3Type) GetGpio28edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints3FieldGpio28edgehighMask) != 0
}

const (
	RegisterProc1ints3FieldGpio29levellowShift = 20
	RegisterProc1ints3FieldGpio29levellowMask  = 0x100000
)

func (r *RegisterProc1ints3Type) GetGpio29levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints3FieldGpio29levellowMask) != 0
}

const (
	RegisterProc1ints3FieldGpio29levelhighShift = 21
	RegisterProc1ints3FieldGpio29levelhighMask  = 0x200000
)

func (r *RegisterProc1ints3Type) GetGpio29levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints3FieldGpio29levelhighMask) != 0
}

const (
	RegisterProc1ints3FieldGpio29edgelowShift = 22
	RegisterProc1ints3FieldGpio29edgelowMask  = 0x400000
)

func (r *RegisterProc1ints3Type) GetGpio29edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints3FieldGpio29edgelowMask) != 0
}

const (
	RegisterProc1ints3FieldGpio29edgehighShift = 23
	RegisterProc1ints3FieldGpio29edgehighMask  = 0x800000
)

func (r *RegisterProc1ints3Type) GetGpio29edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProc1ints3FieldGpio29edgehighMask) != 0
}

// RegisterDormantwakeinte0Type Interrupt Enable for dormant_wake
type RegisterDormantwakeinte0Type uint32

func (r *RegisterDormantwakeinte0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDormantwakeinte0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDormantwakeinte0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDormantwakeinte0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDormantwakeinte0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDormantwakeinte0FieldGpio0levellowShift = 0
	RegisterDormantwakeinte0FieldGpio0levellowMask  = 0x1
)

func (r *RegisterDormantwakeinte0Type) GetGpio0levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte0FieldGpio0levellowMask) != 0
}

func (r *RegisterDormantwakeinte0Type) SetGpio0levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte0FieldGpio0levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte0FieldGpio0levellowMask)
	}
}

const (
	RegisterDormantwakeinte0FieldGpio0levelhighShift = 1
	RegisterDormantwakeinte0FieldGpio0levelhighMask  = 0x2
)

func (r *RegisterDormantwakeinte0Type) GetGpio0levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte0FieldGpio0levelhighMask) != 0
}

func (r *RegisterDormantwakeinte0Type) SetGpio0levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte0FieldGpio0levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte0FieldGpio0levelhighMask)
	}
}

const (
	RegisterDormantwakeinte0FieldGpio0edgelowShift = 2
	RegisterDormantwakeinte0FieldGpio0edgelowMask  = 0x4
)

func (r *RegisterDormantwakeinte0Type) GetGpio0edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte0FieldGpio0edgelowMask) != 0
}

func (r *RegisterDormantwakeinte0Type) SetGpio0edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte0FieldGpio0edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte0FieldGpio0edgelowMask)
	}
}

const (
	RegisterDormantwakeinte0FieldGpio0edgehighShift = 3
	RegisterDormantwakeinte0FieldGpio0edgehighMask  = 0x8
)

func (r *RegisterDormantwakeinte0Type) GetGpio0edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte0FieldGpio0edgehighMask) != 0
}

func (r *RegisterDormantwakeinte0Type) SetGpio0edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte0FieldGpio0edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte0FieldGpio0edgehighMask)
	}
}

const (
	RegisterDormantwakeinte0FieldGpio1levellowShift = 4
	RegisterDormantwakeinte0FieldGpio1levellowMask  = 0x10
)

func (r *RegisterDormantwakeinte0Type) GetGpio1levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte0FieldGpio1levellowMask) != 0
}

func (r *RegisterDormantwakeinte0Type) SetGpio1levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte0FieldGpio1levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte0FieldGpio1levellowMask)
	}
}

const (
	RegisterDormantwakeinte0FieldGpio1levelhighShift = 5
	RegisterDormantwakeinte0FieldGpio1levelhighMask  = 0x20
)

func (r *RegisterDormantwakeinte0Type) GetGpio1levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte0FieldGpio1levelhighMask) != 0
}

func (r *RegisterDormantwakeinte0Type) SetGpio1levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte0FieldGpio1levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte0FieldGpio1levelhighMask)
	}
}

const (
	RegisterDormantwakeinte0FieldGpio1edgelowShift = 6
	RegisterDormantwakeinte0FieldGpio1edgelowMask  = 0x40
)

func (r *RegisterDormantwakeinte0Type) GetGpio1edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte0FieldGpio1edgelowMask) != 0
}

func (r *RegisterDormantwakeinte0Type) SetGpio1edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte0FieldGpio1edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte0FieldGpio1edgelowMask)
	}
}

const (
	RegisterDormantwakeinte0FieldGpio1edgehighShift = 7
	RegisterDormantwakeinte0FieldGpio1edgehighMask  = 0x80
)

func (r *RegisterDormantwakeinte0Type) GetGpio1edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte0FieldGpio1edgehighMask) != 0
}

func (r *RegisterDormantwakeinte0Type) SetGpio1edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte0FieldGpio1edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte0FieldGpio1edgehighMask)
	}
}

const (
	RegisterDormantwakeinte0FieldGpio2levellowShift = 8
	RegisterDormantwakeinte0FieldGpio2levellowMask  = 0x100
)

func (r *RegisterDormantwakeinte0Type) GetGpio2levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte0FieldGpio2levellowMask) != 0
}

func (r *RegisterDormantwakeinte0Type) SetGpio2levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte0FieldGpio2levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte0FieldGpio2levellowMask)
	}
}

const (
	RegisterDormantwakeinte0FieldGpio2levelhighShift = 9
	RegisterDormantwakeinte0FieldGpio2levelhighMask  = 0x200
)

func (r *RegisterDormantwakeinte0Type) GetGpio2levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte0FieldGpio2levelhighMask) != 0
}

func (r *RegisterDormantwakeinte0Type) SetGpio2levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte0FieldGpio2levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte0FieldGpio2levelhighMask)
	}
}

const (
	RegisterDormantwakeinte0FieldGpio2edgelowShift = 10
	RegisterDormantwakeinte0FieldGpio2edgelowMask  = 0x400
)

func (r *RegisterDormantwakeinte0Type) GetGpio2edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte0FieldGpio2edgelowMask) != 0
}

func (r *RegisterDormantwakeinte0Type) SetGpio2edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte0FieldGpio2edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte0FieldGpio2edgelowMask)
	}
}

const (
	RegisterDormantwakeinte0FieldGpio2edgehighShift = 11
	RegisterDormantwakeinte0FieldGpio2edgehighMask  = 0x800
)

func (r *RegisterDormantwakeinte0Type) GetGpio2edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte0FieldGpio2edgehighMask) != 0
}

func (r *RegisterDormantwakeinte0Type) SetGpio2edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte0FieldGpio2edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte0FieldGpio2edgehighMask)
	}
}

const (
	RegisterDormantwakeinte0FieldGpio3levellowShift = 12
	RegisterDormantwakeinte0FieldGpio3levellowMask  = 0x1000
)

func (r *RegisterDormantwakeinte0Type) GetGpio3levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte0FieldGpio3levellowMask) != 0
}

func (r *RegisterDormantwakeinte0Type) SetGpio3levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte0FieldGpio3levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte0FieldGpio3levellowMask)
	}
}

const (
	RegisterDormantwakeinte0FieldGpio3levelhighShift = 13
	RegisterDormantwakeinte0FieldGpio3levelhighMask  = 0x2000
)

func (r *RegisterDormantwakeinte0Type) GetGpio3levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte0FieldGpio3levelhighMask) != 0
}

func (r *RegisterDormantwakeinte0Type) SetGpio3levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte0FieldGpio3levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte0FieldGpio3levelhighMask)
	}
}

const (
	RegisterDormantwakeinte0FieldGpio3edgelowShift = 14
	RegisterDormantwakeinte0FieldGpio3edgelowMask  = 0x4000
)

func (r *RegisterDormantwakeinte0Type) GetGpio3edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte0FieldGpio3edgelowMask) != 0
}

func (r *RegisterDormantwakeinte0Type) SetGpio3edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte0FieldGpio3edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte0FieldGpio3edgelowMask)
	}
}

const (
	RegisterDormantwakeinte0FieldGpio3edgehighShift = 15
	RegisterDormantwakeinte0FieldGpio3edgehighMask  = 0x8000
)

func (r *RegisterDormantwakeinte0Type) GetGpio3edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte0FieldGpio3edgehighMask) != 0
}

func (r *RegisterDormantwakeinte0Type) SetGpio3edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte0FieldGpio3edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte0FieldGpio3edgehighMask)
	}
}

const (
	RegisterDormantwakeinte0FieldGpio4levellowShift = 16
	RegisterDormantwakeinte0FieldGpio4levellowMask  = 0x10000
)

func (r *RegisterDormantwakeinte0Type) GetGpio4levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte0FieldGpio4levellowMask) != 0
}

func (r *RegisterDormantwakeinte0Type) SetGpio4levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte0FieldGpio4levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte0FieldGpio4levellowMask)
	}
}

const (
	RegisterDormantwakeinte0FieldGpio4levelhighShift = 17
	RegisterDormantwakeinte0FieldGpio4levelhighMask  = 0x20000
)

func (r *RegisterDormantwakeinte0Type) GetGpio4levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte0FieldGpio4levelhighMask) != 0
}

func (r *RegisterDormantwakeinte0Type) SetGpio4levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte0FieldGpio4levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte0FieldGpio4levelhighMask)
	}
}

const (
	RegisterDormantwakeinte0FieldGpio4edgelowShift = 18
	RegisterDormantwakeinte0FieldGpio4edgelowMask  = 0x40000
)

func (r *RegisterDormantwakeinte0Type) GetGpio4edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte0FieldGpio4edgelowMask) != 0
}

func (r *RegisterDormantwakeinte0Type) SetGpio4edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte0FieldGpio4edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte0FieldGpio4edgelowMask)
	}
}

const (
	RegisterDormantwakeinte0FieldGpio4edgehighShift = 19
	RegisterDormantwakeinte0FieldGpio4edgehighMask  = 0x80000
)

func (r *RegisterDormantwakeinte0Type) GetGpio4edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte0FieldGpio4edgehighMask) != 0
}

func (r *RegisterDormantwakeinte0Type) SetGpio4edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte0FieldGpio4edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte0FieldGpio4edgehighMask)
	}
}

const (
	RegisterDormantwakeinte0FieldGpio5levellowShift = 20
	RegisterDormantwakeinte0FieldGpio5levellowMask  = 0x100000
)

func (r *RegisterDormantwakeinte0Type) GetGpio5levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte0FieldGpio5levellowMask) != 0
}

func (r *RegisterDormantwakeinte0Type) SetGpio5levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte0FieldGpio5levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte0FieldGpio5levellowMask)
	}
}

const (
	RegisterDormantwakeinte0FieldGpio5levelhighShift = 21
	RegisterDormantwakeinte0FieldGpio5levelhighMask  = 0x200000
)

func (r *RegisterDormantwakeinte0Type) GetGpio5levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte0FieldGpio5levelhighMask) != 0
}

func (r *RegisterDormantwakeinte0Type) SetGpio5levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte0FieldGpio5levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte0FieldGpio5levelhighMask)
	}
}

const (
	RegisterDormantwakeinte0FieldGpio5edgelowShift = 22
	RegisterDormantwakeinte0FieldGpio5edgelowMask  = 0x400000
)

func (r *RegisterDormantwakeinte0Type) GetGpio5edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte0FieldGpio5edgelowMask) != 0
}

func (r *RegisterDormantwakeinte0Type) SetGpio5edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte0FieldGpio5edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte0FieldGpio5edgelowMask)
	}
}

const (
	RegisterDormantwakeinte0FieldGpio5edgehighShift = 23
	RegisterDormantwakeinte0FieldGpio5edgehighMask  = 0x800000
)

func (r *RegisterDormantwakeinte0Type) GetGpio5edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte0FieldGpio5edgehighMask) != 0
}

func (r *RegisterDormantwakeinte0Type) SetGpio5edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte0FieldGpio5edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte0FieldGpio5edgehighMask)
	}
}

const (
	RegisterDormantwakeinte0FieldGpio6levellowShift = 24
	RegisterDormantwakeinte0FieldGpio6levellowMask  = 0x1000000
)

func (r *RegisterDormantwakeinte0Type) GetGpio6levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte0FieldGpio6levellowMask) != 0
}

func (r *RegisterDormantwakeinte0Type) SetGpio6levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte0FieldGpio6levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte0FieldGpio6levellowMask)
	}
}

const (
	RegisterDormantwakeinte0FieldGpio6levelhighShift = 25
	RegisterDormantwakeinte0FieldGpio6levelhighMask  = 0x2000000
)

func (r *RegisterDormantwakeinte0Type) GetGpio6levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte0FieldGpio6levelhighMask) != 0
}

func (r *RegisterDormantwakeinte0Type) SetGpio6levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte0FieldGpio6levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte0FieldGpio6levelhighMask)
	}
}

const (
	RegisterDormantwakeinte0FieldGpio6edgelowShift = 26
	RegisterDormantwakeinte0FieldGpio6edgelowMask  = 0x4000000
)

func (r *RegisterDormantwakeinte0Type) GetGpio6edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte0FieldGpio6edgelowMask) != 0
}

func (r *RegisterDormantwakeinte0Type) SetGpio6edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte0FieldGpio6edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte0FieldGpio6edgelowMask)
	}
}

const (
	RegisterDormantwakeinte0FieldGpio6edgehighShift = 27
	RegisterDormantwakeinte0FieldGpio6edgehighMask  = 0x8000000
)

func (r *RegisterDormantwakeinte0Type) GetGpio6edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte0FieldGpio6edgehighMask) != 0
}

func (r *RegisterDormantwakeinte0Type) SetGpio6edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte0FieldGpio6edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte0FieldGpio6edgehighMask)
	}
}

const (
	RegisterDormantwakeinte0FieldGpio7levellowShift = 28
	RegisterDormantwakeinte0FieldGpio7levellowMask  = 0x10000000
)

func (r *RegisterDormantwakeinte0Type) GetGpio7levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte0FieldGpio7levellowMask) != 0
}

func (r *RegisterDormantwakeinte0Type) SetGpio7levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte0FieldGpio7levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte0FieldGpio7levellowMask)
	}
}

const (
	RegisterDormantwakeinte0FieldGpio7levelhighShift = 29
	RegisterDormantwakeinte0FieldGpio7levelhighMask  = 0x20000000
)

func (r *RegisterDormantwakeinte0Type) GetGpio7levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte0FieldGpio7levelhighMask) != 0
}

func (r *RegisterDormantwakeinte0Type) SetGpio7levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte0FieldGpio7levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte0FieldGpio7levelhighMask)
	}
}

const (
	RegisterDormantwakeinte0FieldGpio7edgelowShift = 30
	RegisterDormantwakeinte0FieldGpio7edgelowMask  = 0x40000000
)

func (r *RegisterDormantwakeinte0Type) GetGpio7edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte0FieldGpio7edgelowMask) != 0
}

func (r *RegisterDormantwakeinte0Type) SetGpio7edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte0FieldGpio7edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte0FieldGpio7edgelowMask)
	}
}

const (
	RegisterDormantwakeinte0FieldGpio7edgehighShift = 31
	RegisterDormantwakeinte0FieldGpio7edgehighMask  = 0x80000000
)

func (r *RegisterDormantwakeinte0Type) GetGpio7edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte0FieldGpio7edgehighMask) != 0
}

func (r *RegisterDormantwakeinte0Type) SetGpio7edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte0FieldGpio7edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte0FieldGpio7edgehighMask)
	}
}

// RegisterDormantwakeinte1Type Interrupt Enable for dormant_wake
type RegisterDormantwakeinte1Type uint32

func (r *RegisterDormantwakeinte1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDormantwakeinte1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDormantwakeinte1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDormantwakeinte1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDormantwakeinte1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDormantwakeinte1FieldGpio8levellowShift = 0
	RegisterDormantwakeinte1FieldGpio8levellowMask  = 0x1
)

func (r *RegisterDormantwakeinte1Type) GetGpio8levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte1FieldGpio8levellowMask) != 0
}

func (r *RegisterDormantwakeinte1Type) SetGpio8levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte1FieldGpio8levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte1FieldGpio8levellowMask)
	}
}

const (
	RegisterDormantwakeinte1FieldGpio8levelhighShift = 1
	RegisterDormantwakeinte1FieldGpio8levelhighMask  = 0x2
)

func (r *RegisterDormantwakeinte1Type) GetGpio8levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte1FieldGpio8levelhighMask) != 0
}

func (r *RegisterDormantwakeinte1Type) SetGpio8levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte1FieldGpio8levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte1FieldGpio8levelhighMask)
	}
}

const (
	RegisterDormantwakeinte1FieldGpio8edgelowShift = 2
	RegisterDormantwakeinte1FieldGpio8edgelowMask  = 0x4
)

func (r *RegisterDormantwakeinte1Type) GetGpio8edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte1FieldGpio8edgelowMask) != 0
}

func (r *RegisterDormantwakeinte1Type) SetGpio8edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte1FieldGpio8edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte1FieldGpio8edgelowMask)
	}
}

const (
	RegisterDormantwakeinte1FieldGpio8edgehighShift = 3
	RegisterDormantwakeinte1FieldGpio8edgehighMask  = 0x8
)

func (r *RegisterDormantwakeinte1Type) GetGpio8edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte1FieldGpio8edgehighMask) != 0
}

func (r *RegisterDormantwakeinte1Type) SetGpio8edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte1FieldGpio8edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte1FieldGpio8edgehighMask)
	}
}

const (
	RegisterDormantwakeinte1FieldGpio9levellowShift = 4
	RegisterDormantwakeinte1FieldGpio9levellowMask  = 0x10
)

func (r *RegisterDormantwakeinte1Type) GetGpio9levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte1FieldGpio9levellowMask) != 0
}

func (r *RegisterDormantwakeinte1Type) SetGpio9levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte1FieldGpio9levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte1FieldGpio9levellowMask)
	}
}

const (
	RegisterDormantwakeinte1FieldGpio9levelhighShift = 5
	RegisterDormantwakeinte1FieldGpio9levelhighMask  = 0x20
)

func (r *RegisterDormantwakeinte1Type) GetGpio9levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte1FieldGpio9levelhighMask) != 0
}

func (r *RegisterDormantwakeinte1Type) SetGpio9levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte1FieldGpio9levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte1FieldGpio9levelhighMask)
	}
}

const (
	RegisterDormantwakeinte1FieldGpio9edgelowShift = 6
	RegisterDormantwakeinte1FieldGpio9edgelowMask  = 0x40
)

func (r *RegisterDormantwakeinte1Type) GetGpio9edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte1FieldGpio9edgelowMask) != 0
}

func (r *RegisterDormantwakeinte1Type) SetGpio9edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte1FieldGpio9edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte1FieldGpio9edgelowMask)
	}
}

const (
	RegisterDormantwakeinte1FieldGpio9edgehighShift = 7
	RegisterDormantwakeinte1FieldGpio9edgehighMask  = 0x80
)

func (r *RegisterDormantwakeinte1Type) GetGpio9edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte1FieldGpio9edgehighMask) != 0
}

func (r *RegisterDormantwakeinte1Type) SetGpio9edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte1FieldGpio9edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte1FieldGpio9edgehighMask)
	}
}

const (
	RegisterDormantwakeinte1FieldGpio10levellowShift = 8
	RegisterDormantwakeinte1FieldGpio10levellowMask  = 0x100
)

func (r *RegisterDormantwakeinte1Type) GetGpio10levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte1FieldGpio10levellowMask) != 0
}

func (r *RegisterDormantwakeinte1Type) SetGpio10levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte1FieldGpio10levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte1FieldGpio10levellowMask)
	}
}

const (
	RegisterDormantwakeinte1FieldGpio10levelhighShift = 9
	RegisterDormantwakeinte1FieldGpio10levelhighMask  = 0x200
)

func (r *RegisterDormantwakeinte1Type) GetGpio10levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte1FieldGpio10levelhighMask) != 0
}

func (r *RegisterDormantwakeinte1Type) SetGpio10levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte1FieldGpio10levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte1FieldGpio10levelhighMask)
	}
}

const (
	RegisterDormantwakeinte1FieldGpio10edgelowShift = 10
	RegisterDormantwakeinte1FieldGpio10edgelowMask  = 0x400
)

func (r *RegisterDormantwakeinte1Type) GetGpio10edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte1FieldGpio10edgelowMask) != 0
}

func (r *RegisterDormantwakeinte1Type) SetGpio10edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte1FieldGpio10edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte1FieldGpio10edgelowMask)
	}
}

const (
	RegisterDormantwakeinte1FieldGpio10edgehighShift = 11
	RegisterDormantwakeinte1FieldGpio10edgehighMask  = 0x800
)

func (r *RegisterDormantwakeinte1Type) GetGpio10edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte1FieldGpio10edgehighMask) != 0
}

func (r *RegisterDormantwakeinte1Type) SetGpio10edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte1FieldGpio10edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte1FieldGpio10edgehighMask)
	}
}

const (
	RegisterDormantwakeinte1FieldGpio11levellowShift = 12
	RegisterDormantwakeinte1FieldGpio11levellowMask  = 0x1000
)

func (r *RegisterDormantwakeinte1Type) GetGpio11levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte1FieldGpio11levellowMask) != 0
}

func (r *RegisterDormantwakeinte1Type) SetGpio11levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte1FieldGpio11levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte1FieldGpio11levellowMask)
	}
}

const (
	RegisterDormantwakeinte1FieldGpio11levelhighShift = 13
	RegisterDormantwakeinte1FieldGpio11levelhighMask  = 0x2000
)

func (r *RegisterDormantwakeinte1Type) GetGpio11levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte1FieldGpio11levelhighMask) != 0
}

func (r *RegisterDormantwakeinte1Type) SetGpio11levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte1FieldGpio11levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte1FieldGpio11levelhighMask)
	}
}

const (
	RegisterDormantwakeinte1FieldGpio11edgelowShift = 14
	RegisterDormantwakeinte1FieldGpio11edgelowMask  = 0x4000
)

func (r *RegisterDormantwakeinte1Type) GetGpio11edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte1FieldGpio11edgelowMask) != 0
}

func (r *RegisterDormantwakeinte1Type) SetGpio11edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte1FieldGpio11edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte1FieldGpio11edgelowMask)
	}
}

const (
	RegisterDormantwakeinte1FieldGpio11edgehighShift = 15
	RegisterDormantwakeinte1FieldGpio11edgehighMask  = 0x8000
)

func (r *RegisterDormantwakeinte1Type) GetGpio11edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte1FieldGpio11edgehighMask) != 0
}

func (r *RegisterDormantwakeinte1Type) SetGpio11edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte1FieldGpio11edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte1FieldGpio11edgehighMask)
	}
}

const (
	RegisterDormantwakeinte1FieldGpio12levellowShift = 16
	RegisterDormantwakeinte1FieldGpio12levellowMask  = 0x10000
)

func (r *RegisterDormantwakeinte1Type) GetGpio12levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte1FieldGpio12levellowMask) != 0
}

func (r *RegisterDormantwakeinte1Type) SetGpio12levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte1FieldGpio12levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte1FieldGpio12levellowMask)
	}
}

const (
	RegisterDormantwakeinte1FieldGpio12levelhighShift = 17
	RegisterDormantwakeinte1FieldGpio12levelhighMask  = 0x20000
)

func (r *RegisterDormantwakeinte1Type) GetGpio12levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte1FieldGpio12levelhighMask) != 0
}

func (r *RegisterDormantwakeinte1Type) SetGpio12levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte1FieldGpio12levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte1FieldGpio12levelhighMask)
	}
}

const (
	RegisterDormantwakeinte1FieldGpio12edgelowShift = 18
	RegisterDormantwakeinte1FieldGpio12edgelowMask  = 0x40000
)

func (r *RegisterDormantwakeinte1Type) GetGpio12edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte1FieldGpio12edgelowMask) != 0
}

func (r *RegisterDormantwakeinte1Type) SetGpio12edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte1FieldGpio12edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte1FieldGpio12edgelowMask)
	}
}

const (
	RegisterDormantwakeinte1FieldGpio12edgehighShift = 19
	RegisterDormantwakeinte1FieldGpio12edgehighMask  = 0x80000
)

func (r *RegisterDormantwakeinte1Type) GetGpio12edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte1FieldGpio12edgehighMask) != 0
}

func (r *RegisterDormantwakeinte1Type) SetGpio12edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte1FieldGpio12edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte1FieldGpio12edgehighMask)
	}
}

const (
	RegisterDormantwakeinte1FieldGpio13levellowShift = 20
	RegisterDormantwakeinte1FieldGpio13levellowMask  = 0x100000
)

func (r *RegisterDormantwakeinte1Type) GetGpio13levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte1FieldGpio13levellowMask) != 0
}

func (r *RegisterDormantwakeinte1Type) SetGpio13levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte1FieldGpio13levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte1FieldGpio13levellowMask)
	}
}

const (
	RegisterDormantwakeinte1FieldGpio13levelhighShift = 21
	RegisterDormantwakeinte1FieldGpio13levelhighMask  = 0x200000
)

func (r *RegisterDormantwakeinte1Type) GetGpio13levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte1FieldGpio13levelhighMask) != 0
}

func (r *RegisterDormantwakeinte1Type) SetGpio13levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte1FieldGpio13levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte1FieldGpio13levelhighMask)
	}
}

const (
	RegisterDormantwakeinte1FieldGpio13edgelowShift = 22
	RegisterDormantwakeinte1FieldGpio13edgelowMask  = 0x400000
)

func (r *RegisterDormantwakeinte1Type) GetGpio13edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte1FieldGpio13edgelowMask) != 0
}

func (r *RegisterDormantwakeinte1Type) SetGpio13edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte1FieldGpio13edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte1FieldGpio13edgelowMask)
	}
}

const (
	RegisterDormantwakeinte1FieldGpio13edgehighShift = 23
	RegisterDormantwakeinte1FieldGpio13edgehighMask  = 0x800000
)

func (r *RegisterDormantwakeinte1Type) GetGpio13edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte1FieldGpio13edgehighMask) != 0
}

func (r *RegisterDormantwakeinte1Type) SetGpio13edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte1FieldGpio13edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte1FieldGpio13edgehighMask)
	}
}

const (
	RegisterDormantwakeinte1FieldGpio14levellowShift = 24
	RegisterDormantwakeinte1FieldGpio14levellowMask  = 0x1000000
)

func (r *RegisterDormantwakeinte1Type) GetGpio14levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte1FieldGpio14levellowMask) != 0
}

func (r *RegisterDormantwakeinte1Type) SetGpio14levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte1FieldGpio14levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte1FieldGpio14levellowMask)
	}
}

const (
	RegisterDormantwakeinte1FieldGpio14levelhighShift = 25
	RegisterDormantwakeinte1FieldGpio14levelhighMask  = 0x2000000
)

func (r *RegisterDormantwakeinte1Type) GetGpio14levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte1FieldGpio14levelhighMask) != 0
}

func (r *RegisterDormantwakeinte1Type) SetGpio14levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte1FieldGpio14levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte1FieldGpio14levelhighMask)
	}
}

const (
	RegisterDormantwakeinte1FieldGpio14edgelowShift = 26
	RegisterDormantwakeinte1FieldGpio14edgelowMask  = 0x4000000
)

func (r *RegisterDormantwakeinte1Type) GetGpio14edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte1FieldGpio14edgelowMask) != 0
}

func (r *RegisterDormantwakeinte1Type) SetGpio14edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte1FieldGpio14edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte1FieldGpio14edgelowMask)
	}
}

const (
	RegisterDormantwakeinte1FieldGpio14edgehighShift = 27
	RegisterDormantwakeinte1FieldGpio14edgehighMask  = 0x8000000
)

func (r *RegisterDormantwakeinte1Type) GetGpio14edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte1FieldGpio14edgehighMask) != 0
}

func (r *RegisterDormantwakeinte1Type) SetGpio14edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte1FieldGpio14edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte1FieldGpio14edgehighMask)
	}
}

const (
	RegisterDormantwakeinte1FieldGpio15levellowShift = 28
	RegisterDormantwakeinte1FieldGpio15levellowMask  = 0x10000000
)

func (r *RegisterDormantwakeinte1Type) GetGpio15levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte1FieldGpio15levellowMask) != 0
}

func (r *RegisterDormantwakeinte1Type) SetGpio15levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte1FieldGpio15levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte1FieldGpio15levellowMask)
	}
}

const (
	RegisterDormantwakeinte1FieldGpio15levelhighShift = 29
	RegisterDormantwakeinte1FieldGpio15levelhighMask  = 0x20000000
)

func (r *RegisterDormantwakeinte1Type) GetGpio15levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte1FieldGpio15levelhighMask) != 0
}

func (r *RegisterDormantwakeinte1Type) SetGpio15levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte1FieldGpio15levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte1FieldGpio15levelhighMask)
	}
}

const (
	RegisterDormantwakeinte1FieldGpio15edgelowShift = 30
	RegisterDormantwakeinte1FieldGpio15edgelowMask  = 0x40000000
)

func (r *RegisterDormantwakeinte1Type) GetGpio15edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte1FieldGpio15edgelowMask) != 0
}

func (r *RegisterDormantwakeinte1Type) SetGpio15edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte1FieldGpio15edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte1FieldGpio15edgelowMask)
	}
}

const (
	RegisterDormantwakeinte1FieldGpio15edgehighShift = 31
	RegisterDormantwakeinte1FieldGpio15edgehighMask  = 0x80000000
)

func (r *RegisterDormantwakeinte1Type) GetGpio15edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte1FieldGpio15edgehighMask) != 0
}

func (r *RegisterDormantwakeinte1Type) SetGpio15edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte1FieldGpio15edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte1FieldGpio15edgehighMask)
	}
}

// RegisterDormantwakeinte2Type Interrupt Enable for dormant_wake
type RegisterDormantwakeinte2Type uint32

func (r *RegisterDormantwakeinte2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDormantwakeinte2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDormantwakeinte2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDormantwakeinte2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDormantwakeinte2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDormantwakeinte2FieldGpio16levellowShift = 0
	RegisterDormantwakeinte2FieldGpio16levellowMask  = 0x1
)

func (r *RegisterDormantwakeinte2Type) GetGpio16levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte2FieldGpio16levellowMask) != 0
}

func (r *RegisterDormantwakeinte2Type) SetGpio16levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte2FieldGpio16levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte2FieldGpio16levellowMask)
	}
}

const (
	RegisterDormantwakeinte2FieldGpio16levelhighShift = 1
	RegisterDormantwakeinte2FieldGpio16levelhighMask  = 0x2
)

func (r *RegisterDormantwakeinte2Type) GetGpio16levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte2FieldGpio16levelhighMask) != 0
}

func (r *RegisterDormantwakeinte2Type) SetGpio16levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte2FieldGpio16levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte2FieldGpio16levelhighMask)
	}
}

const (
	RegisterDormantwakeinte2FieldGpio16edgelowShift = 2
	RegisterDormantwakeinte2FieldGpio16edgelowMask  = 0x4
)

func (r *RegisterDormantwakeinte2Type) GetGpio16edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte2FieldGpio16edgelowMask) != 0
}

func (r *RegisterDormantwakeinte2Type) SetGpio16edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte2FieldGpio16edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte2FieldGpio16edgelowMask)
	}
}

const (
	RegisterDormantwakeinte2FieldGpio16edgehighShift = 3
	RegisterDormantwakeinte2FieldGpio16edgehighMask  = 0x8
)

func (r *RegisterDormantwakeinte2Type) GetGpio16edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte2FieldGpio16edgehighMask) != 0
}

func (r *RegisterDormantwakeinte2Type) SetGpio16edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte2FieldGpio16edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte2FieldGpio16edgehighMask)
	}
}

const (
	RegisterDormantwakeinte2FieldGpio17levellowShift = 4
	RegisterDormantwakeinte2FieldGpio17levellowMask  = 0x10
)

func (r *RegisterDormantwakeinte2Type) GetGpio17levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte2FieldGpio17levellowMask) != 0
}

func (r *RegisterDormantwakeinte2Type) SetGpio17levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte2FieldGpio17levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte2FieldGpio17levellowMask)
	}
}

const (
	RegisterDormantwakeinte2FieldGpio17levelhighShift = 5
	RegisterDormantwakeinte2FieldGpio17levelhighMask  = 0x20
)

func (r *RegisterDormantwakeinte2Type) GetGpio17levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte2FieldGpio17levelhighMask) != 0
}

func (r *RegisterDormantwakeinte2Type) SetGpio17levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte2FieldGpio17levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte2FieldGpio17levelhighMask)
	}
}

const (
	RegisterDormantwakeinte2FieldGpio17edgelowShift = 6
	RegisterDormantwakeinte2FieldGpio17edgelowMask  = 0x40
)

func (r *RegisterDormantwakeinte2Type) GetGpio17edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte2FieldGpio17edgelowMask) != 0
}

func (r *RegisterDormantwakeinte2Type) SetGpio17edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte2FieldGpio17edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte2FieldGpio17edgelowMask)
	}
}

const (
	RegisterDormantwakeinte2FieldGpio17edgehighShift = 7
	RegisterDormantwakeinte2FieldGpio17edgehighMask  = 0x80
)

func (r *RegisterDormantwakeinte2Type) GetGpio17edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte2FieldGpio17edgehighMask) != 0
}

func (r *RegisterDormantwakeinte2Type) SetGpio17edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte2FieldGpio17edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte2FieldGpio17edgehighMask)
	}
}

const (
	RegisterDormantwakeinte2FieldGpio18levellowShift = 8
	RegisterDormantwakeinte2FieldGpio18levellowMask  = 0x100
)

func (r *RegisterDormantwakeinte2Type) GetGpio18levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte2FieldGpio18levellowMask) != 0
}

func (r *RegisterDormantwakeinte2Type) SetGpio18levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte2FieldGpio18levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte2FieldGpio18levellowMask)
	}
}

const (
	RegisterDormantwakeinte2FieldGpio18levelhighShift = 9
	RegisterDormantwakeinte2FieldGpio18levelhighMask  = 0x200
)

func (r *RegisterDormantwakeinte2Type) GetGpio18levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte2FieldGpio18levelhighMask) != 0
}

func (r *RegisterDormantwakeinte2Type) SetGpio18levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte2FieldGpio18levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte2FieldGpio18levelhighMask)
	}
}

const (
	RegisterDormantwakeinte2FieldGpio18edgelowShift = 10
	RegisterDormantwakeinte2FieldGpio18edgelowMask  = 0x400
)

func (r *RegisterDormantwakeinte2Type) GetGpio18edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte2FieldGpio18edgelowMask) != 0
}

func (r *RegisterDormantwakeinte2Type) SetGpio18edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte2FieldGpio18edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte2FieldGpio18edgelowMask)
	}
}

const (
	RegisterDormantwakeinte2FieldGpio18edgehighShift = 11
	RegisterDormantwakeinte2FieldGpio18edgehighMask  = 0x800
)

func (r *RegisterDormantwakeinte2Type) GetGpio18edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte2FieldGpio18edgehighMask) != 0
}

func (r *RegisterDormantwakeinte2Type) SetGpio18edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte2FieldGpio18edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte2FieldGpio18edgehighMask)
	}
}

const (
	RegisterDormantwakeinte2FieldGpio19levellowShift = 12
	RegisterDormantwakeinte2FieldGpio19levellowMask  = 0x1000
)

func (r *RegisterDormantwakeinte2Type) GetGpio19levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte2FieldGpio19levellowMask) != 0
}

func (r *RegisterDormantwakeinte2Type) SetGpio19levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte2FieldGpio19levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte2FieldGpio19levellowMask)
	}
}

const (
	RegisterDormantwakeinte2FieldGpio19levelhighShift = 13
	RegisterDormantwakeinte2FieldGpio19levelhighMask  = 0x2000
)

func (r *RegisterDormantwakeinte2Type) GetGpio19levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte2FieldGpio19levelhighMask) != 0
}

func (r *RegisterDormantwakeinte2Type) SetGpio19levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte2FieldGpio19levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte2FieldGpio19levelhighMask)
	}
}

const (
	RegisterDormantwakeinte2FieldGpio19edgelowShift = 14
	RegisterDormantwakeinte2FieldGpio19edgelowMask  = 0x4000
)

func (r *RegisterDormantwakeinte2Type) GetGpio19edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte2FieldGpio19edgelowMask) != 0
}

func (r *RegisterDormantwakeinte2Type) SetGpio19edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte2FieldGpio19edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte2FieldGpio19edgelowMask)
	}
}

const (
	RegisterDormantwakeinte2FieldGpio19edgehighShift = 15
	RegisterDormantwakeinte2FieldGpio19edgehighMask  = 0x8000
)

func (r *RegisterDormantwakeinte2Type) GetGpio19edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte2FieldGpio19edgehighMask) != 0
}

func (r *RegisterDormantwakeinte2Type) SetGpio19edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte2FieldGpio19edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte2FieldGpio19edgehighMask)
	}
}

const (
	RegisterDormantwakeinte2FieldGpio20levellowShift = 16
	RegisterDormantwakeinte2FieldGpio20levellowMask  = 0x10000
)

func (r *RegisterDormantwakeinte2Type) GetGpio20levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte2FieldGpio20levellowMask) != 0
}

func (r *RegisterDormantwakeinte2Type) SetGpio20levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte2FieldGpio20levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte2FieldGpio20levellowMask)
	}
}

const (
	RegisterDormantwakeinte2FieldGpio20levelhighShift = 17
	RegisterDormantwakeinte2FieldGpio20levelhighMask  = 0x20000
)

func (r *RegisterDormantwakeinte2Type) GetGpio20levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte2FieldGpio20levelhighMask) != 0
}

func (r *RegisterDormantwakeinte2Type) SetGpio20levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte2FieldGpio20levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte2FieldGpio20levelhighMask)
	}
}

const (
	RegisterDormantwakeinte2FieldGpio20edgelowShift = 18
	RegisterDormantwakeinte2FieldGpio20edgelowMask  = 0x40000
)

func (r *RegisterDormantwakeinte2Type) GetGpio20edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte2FieldGpio20edgelowMask) != 0
}

func (r *RegisterDormantwakeinte2Type) SetGpio20edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte2FieldGpio20edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte2FieldGpio20edgelowMask)
	}
}

const (
	RegisterDormantwakeinte2FieldGpio20edgehighShift = 19
	RegisterDormantwakeinte2FieldGpio20edgehighMask  = 0x80000
)

func (r *RegisterDormantwakeinte2Type) GetGpio20edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte2FieldGpio20edgehighMask) != 0
}

func (r *RegisterDormantwakeinte2Type) SetGpio20edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte2FieldGpio20edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte2FieldGpio20edgehighMask)
	}
}

const (
	RegisterDormantwakeinte2FieldGpio21levellowShift = 20
	RegisterDormantwakeinte2FieldGpio21levellowMask  = 0x100000
)

func (r *RegisterDormantwakeinte2Type) GetGpio21levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte2FieldGpio21levellowMask) != 0
}

func (r *RegisterDormantwakeinte2Type) SetGpio21levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte2FieldGpio21levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte2FieldGpio21levellowMask)
	}
}

const (
	RegisterDormantwakeinte2FieldGpio21levelhighShift = 21
	RegisterDormantwakeinte2FieldGpio21levelhighMask  = 0x200000
)

func (r *RegisterDormantwakeinte2Type) GetGpio21levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte2FieldGpio21levelhighMask) != 0
}

func (r *RegisterDormantwakeinte2Type) SetGpio21levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte2FieldGpio21levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte2FieldGpio21levelhighMask)
	}
}

const (
	RegisterDormantwakeinte2FieldGpio21edgelowShift = 22
	RegisterDormantwakeinte2FieldGpio21edgelowMask  = 0x400000
)

func (r *RegisterDormantwakeinte2Type) GetGpio21edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte2FieldGpio21edgelowMask) != 0
}

func (r *RegisterDormantwakeinte2Type) SetGpio21edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte2FieldGpio21edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte2FieldGpio21edgelowMask)
	}
}

const (
	RegisterDormantwakeinte2FieldGpio21edgehighShift = 23
	RegisterDormantwakeinte2FieldGpio21edgehighMask  = 0x800000
)

func (r *RegisterDormantwakeinte2Type) GetGpio21edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte2FieldGpio21edgehighMask) != 0
}

func (r *RegisterDormantwakeinte2Type) SetGpio21edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte2FieldGpio21edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte2FieldGpio21edgehighMask)
	}
}

const (
	RegisterDormantwakeinte2FieldGpio22levellowShift = 24
	RegisterDormantwakeinte2FieldGpio22levellowMask  = 0x1000000
)

func (r *RegisterDormantwakeinte2Type) GetGpio22levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte2FieldGpio22levellowMask) != 0
}

func (r *RegisterDormantwakeinte2Type) SetGpio22levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte2FieldGpio22levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte2FieldGpio22levellowMask)
	}
}

const (
	RegisterDormantwakeinte2FieldGpio22levelhighShift = 25
	RegisterDormantwakeinte2FieldGpio22levelhighMask  = 0x2000000
)

func (r *RegisterDormantwakeinte2Type) GetGpio22levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte2FieldGpio22levelhighMask) != 0
}

func (r *RegisterDormantwakeinte2Type) SetGpio22levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte2FieldGpio22levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte2FieldGpio22levelhighMask)
	}
}

const (
	RegisterDormantwakeinte2FieldGpio22edgelowShift = 26
	RegisterDormantwakeinte2FieldGpio22edgelowMask  = 0x4000000
)

func (r *RegisterDormantwakeinte2Type) GetGpio22edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte2FieldGpio22edgelowMask) != 0
}

func (r *RegisterDormantwakeinte2Type) SetGpio22edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte2FieldGpio22edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte2FieldGpio22edgelowMask)
	}
}

const (
	RegisterDormantwakeinte2FieldGpio22edgehighShift = 27
	RegisterDormantwakeinte2FieldGpio22edgehighMask  = 0x8000000
)

func (r *RegisterDormantwakeinte2Type) GetGpio22edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte2FieldGpio22edgehighMask) != 0
}

func (r *RegisterDormantwakeinte2Type) SetGpio22edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte2FieldGpio22edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte2FieldGpio22edgehighMask)
	}
}

const (
	RegisterDormantwakeinte2FieldGpio23levellowShift = 28
	RegisterDormantwakeinte2FieldGpio23levellowMask  = 0x10000000
)

func (r *RegisterDormantwakeinte2Type) GetGpio23levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte2FieldGpio23levellowMask) != 0
}

func (r *RegisterDormantwakeinte2Type) SetGpio23levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte2FieldGpio23levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte2FieldGpio23levellowMask)
	}
}

const (
	RegisterDormantwakeinte2FieldGpio23levelhighShift = 29
	RegisterDormantwakeinte2FieldGpio23levelhighMask  = 0x20000000
)

func (r *RegisterDormantwakeinte2Type) GetGpio23levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte2FieldGpio23levelhighMask) != 0
}

func (r *RegisterDormantwakeinte2Type) SetGpio23levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte2FieldGpio23levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte2FieldGpio23levelhighMask)
	}
}

const (
	RegisterDormantwakeinte2FieldGpio23edgelowShift = 30
	RegisterDormantwakeinte2FieldGpio23edgelowMask  = 0x40000000
)

func (r *RegisterDormantwakeinte2Type) GetGpio23edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte2FieldGpio23edgelowMask) != 0
}

func (r *RegisterDormantwakeinte2Type) SetGpio23edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte2FieldGpio23edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte2FieldGpio23edgelowMask)
	}
}

const (
	RegisterDormantwakeinte2FieldGpio23edgehighShift = 31
	RegisterDormantwakeinte2FieldGpio23edgehighMask  = 0x80000000
)

func (r *RegisterDormantwakeinte2Type) GetGpio23edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte2FieldGpio23edgehighMask) != 0
}

func (r *RegisterDormantwakeinte2Type) SetGpio23edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte2FieldGpio23edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte2FieldGpio23edgehighMask)
	}
}

// RegisterDormantwakeinte3Type Interrupt Enable for dormant_wake
type RegisterDormantwakeinte3Type uint32

func (r *RegisterDormantwakeinte3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDormantwakeinte3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDormantwakeinte3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDormantwakeinte3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDormantwakeinte3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDormantwakeinte3FieldGpio24levellowShift = 0
	RegisterDormantwakeinte3FieldGpio24levellowMask  = 0x1
)

func (r *RegisterDormantwakeinte3Type) GetGpio24levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte3FieldGpio24levellowMask) != 0
}

func (r *RegisterDormantwakeinte3Type) SetGpio24levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte3FieldGpio24levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte3FieldGpio24levellowMask)
	}
}

const (
	RegisterDormantwakeinte3FieldGpio24levelhighShift = 1
	RegisterDormantwakeinte3FieldGpio24levelhighMask  = 0x2
)

func (r *RegisterDormantwakeinte3Type) GetGpio24levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte3FieldGpio24levelhighMask) != 0
}

func (r *RegisterDormantwakeinte3Type) SetGpio24levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte3FieldGpio24levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte3FieldGpio24levelhighMask)
	}
}

const (
	RegisterDormantwakeinte3FieldGpio24edgelowShift = 2
	RegisterDormantwakeinte3FieldGpio24edgelowMask  = 0x4
)

func (r *RegisterDormantwakeinte3Type) GetGpio24edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte3FieldGpio24edgelowMask) != 0
}

func (r *RegisterDormantwakeinte3Type) SetGpio24edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte3FieldGpio24edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte3FieldGpio24edgelowMask)
	}
}

const (
	RegisterDormantwakeinte3FieldGpio24edgehighShift = 3
	RegisterDormantwakeinte3FieldGpio24edgehighMask  = 0x8
)

func (r *RegisterDormantwakeinte3Type) GetGpio24edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte3FieldGpio24edgehighMask) != 0
}

func (r *RegisterDormantwakeinte3Type) SetGpio24edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte3FieldGpio24edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte3FieldGpio24edgehighMask)
	}
}

const (
	RegisterDormantwakeinte3FieldGpio25levellowShift = 4
	RegisterDormantwakeinte3FieldGpio25levellowMask  = 0x10
)

func (r *RegisterDormantwakeinte3Type) GetGpio25levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte3FieldGpio25levellowMask) != 0
}

func (r *RegisterDormantwakeinte3Type) SetGpio25levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte3FieldGpio25levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte3FieldGpio25levellowMask)
	}
}

const (
	RegisterDormantwakeinte3FieldGpio25levelhighShift = 5
	RegisterDormantwakeinte3FieldGpio25levelhighMask  = 0x20
)

func (r *RegisterDormantwakeinte3Type) GetGpio25levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte3FieldGpio25levelhighMask) != 0
}

func (r *RegisterDormantwakeinte3Type) SetGpio25levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte3FieldGpio25levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte3FieldGpio25levelhighMask)
	}
}

const (
	RegisterDormantwakeinte3FieldGpio25edgelowShift = 6
	RegisterDormantwakeinte3FieldGpio25edgelowMask  = 0x40
)

func (r *RegisterDormantwakeinte3Type) GetGpio25edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte3FieldGpio25edgelowMask) != 0
}

func (r *RegisterDormantwakeinte3Type) SetGpio25edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte3FieldGpio25edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte3FieldGpio25edgelowMask)
	}
}

const (
	RegisterDormantwakeinte3FieldGpio25edgehighShift = 7
	RegisterDormantwakeinte3FieldGpio25edgehighMask  = 0x80
)

func (r *RegisterDormantwakeinte3Type) GetGpio25edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte3FieldGpio25edgehighMask) != 0
}

func (r *RegisterDormantwakeinte3Type) SetGpio25edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte3FieldGpio25edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte3FieldGpio25edgehighMask)
	}
}

const (
	RegisterDormantwakeinte3FieldGpio26levellowShift = 8
	RegisterDormantwakeinte3FieldGpio26levellowMask  = 0x100
)

func (r *RegisterDormantwakeinte3Type) GetGpio26levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte3FieldGpio26levellowMask) != 0
}

func (r *RegisterDormantwakeinte3Type) SetGpio26levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte3FieldGpio26levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte3FieldGpio26levellowMask)
	}
}

const (
	RegisterDormantwakeinte3FieldGpio26levelhighShift = 9
	RegisterDormantwakeinte3FieldGpio26levelhighMask  = 0x200
)

func (r *RegisterDormantwakeinte3Type) GetGpio26levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte3FieldGpio26levelhighMask) != 0
}

func (r *RegisterDormantwakeinte3Type) SetGpio26levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte3FieldGpio26levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte3FieldGpio26levelhighMask)
	}
}

const (
	RegisterDormantwakeinte3FieldGpio26edgelowShift = 10
	RegisterDormantwakeinte3FieldGpio26edgelowMask  = 0x400
)

func (r *RegisterDormantwakeinte3Type) GetGpio26edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte3FieldGpio26edgelowMask) != 0
}

func (r *RegisterDormantwakeinte3Type) SetGpio26edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte3FieldGpio26edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte3FieldGpio26edgelowMask)
	}
}

const (
	RegisterDormantwakeinte3FieldGpio26edgehighShift = 11
	RegisterDormantwakeinte3FieldGpio26edgehighMask  = 0x800
)

func (r *RegisterDormantwakeinte3Type) GetGpio26edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte3FieldGpio26edgehighMask) != 0
}

func (r *RegisterDormantwakeinte3Type) SetGpio26edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte3FieldGpio26edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte3FieldGpio26edgehighMask)
	}
}

const (
	RegisterDormantwakeinte3FieldGpio27levellowShift = 12
	RegisterDormantwakeinte3FieldGpio27levellowMask  = 0x1000
)

func (r *RegisterDormantwakeinte3Type) GetGpio27levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte3FieldGpio27levellowMask) != 0
}

func (r *RegisterDormantwakeinte3Type) SetGpio27levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte3FieldGpio27levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte3FieldGpio27levellowMask)
	}
}

const (
	RegisterDormantwakeinte3FieldGpio27levelhighShift = 13
	RegisterDormantwakeinte3FieldGpio27levelhighMask  = 0x2000
)

func (r *RegisterDormantwakeinte3Type) GetGpio27levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte3FieldGpio27levelhighMask) != 0
}

func (r *RegisterDormantwakeinte3Type) SetGpio27levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte3FieldGpio27levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte3FieldGpio27levelhighMask)
	}
}

const (
	RegisterDormantwakeinte3FieldGpio27edgelowShift = 14
	RegisterDormantwakeinte3FieldGpio27edgelowMask  = 0x4000
)

func (r *RegisterDormantwakeinte3Type) GetGpio27edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte3FieldGpio27edgelowMask) != 0
}

func (r *RegisterDormantwakeinte3Type) SetGpio27edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte3FieldGpio27edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte3FieldGpio27edgelowMask)
	}
}

const (
	RegisterDormantwakeinte3FieldGpio27edgehighShift = 15
	RegisterDormantwakeinte3FieldGpio27edgehighMask  = 0x8000
)

func (r *RegisterDormantwakeinte3Type) GetGpio27edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte3FieldGpio27edgehighMask) != 0
}

func (r *RegisterDormantwakeinte3Type) SetGpio27edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte3FieldGpio27edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte3FieldGpio27edgehighMask)
	}
}

const (
	RegisterDormantwakeinte3FieldGpio28levellowShift = 16
	RegisterDormantwakeinte3FieldGpio28levellowMask  = 0x10000
)

func (r *RegisterDormantwakeinte3Type) GetGpio28levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte3FieldGpio28levellowMask) != 0
}

func (r *RegisterDormantwakeinte3Type) SetGpio28levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte3FieldGpio28levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte3FieldGpio28levellowMask)
	}
}

const (
	RegisterDormantwakeinte3FieldGpio28levelhighShift = 17
	RegisterDormantwakeinte3FieldGpio28levelhighMask  = 0x20000
)

func (r *RegisterDormantwakeinte3Type) GetGpio28levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte3FieldGpio28levelhighMask) != 0
}

func (r *RegisterDormantwakeinte3Type) SetGpio28levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte3FieldGpio28levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte3FieldGpio28levelhighMask)
	}
}

const (
	RegisterDormantwakeinte3FieldGpio28edgelowShift = 18
	RegisterDormantwakeinte3FieldGpio28edgelowMask  = 0x40000
)

func (r *RegisterDormantwakeinte3Type) GetGpio28edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte3FieldGpio28edgelowMask) != 0
}

func (r *RegisterDormantwakeinte3Type) SetGpio28edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte3FieldGpio28edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte3FieldGpio28edgelowMask)
	}
}

const (
	RegisterDormantwakeinte3FieldGpio28edgehighShift = 19
	RegisterDormantwakeinte3FieldGpio28edgehighMask  = 0x80000
)

func (r *RegisterDormantwakeinte3Type) GetGpio28edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte3FieldGpio28edgehighMask) != 0
}

func (r *RegisterDormantwakeinte3Type) SetGpio28edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte3FieldGpio28edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte3FieldGpio28edgehighMask)
	}
}

const (
	RegisterDormantwakeinte3FieldGpio29levellowShift = 20
	RegisterDormantwakeinte3FieldGpio29levellowMask  = 0x100000
)

func (r *RegisterDormantwakeinte3Type) GetGpio29levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte3FieldGpio29levellowMask) != 0
}

func (r *RegisterDormantwakeinte3Type) SetGpio29levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte3FieldGpio29levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte3FieldGpio29levellowMask)
	}
}

const (
	RegisterDormantwakeinte3FieldGpio29levelhighShift = 21
	RegisterDormantwakeinte3FieldGpio29levelhighMask  = 0x200000
)

func (r *RegisterDormantwakeinte3Type) GetGpio29levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte3FieldGpio29levelhighMask) != 0
}

func (r *RegisterDormantwakeinte3Type) SetGpio29levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte3FieldGpio29levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte3FieldGpio29levelhighMask)
	}
}

const (
	RegisterDormantwakeinte3FieldGpio29edgelowShift = 22
	RegisterDormantwakeinte3FieldGpio29edgelowMask  = 0x400000
)

func (r *RegisterDormantwakeinte3Type) GetGpio29edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte3FieldGpio29edgelowMask) != 0
}

func (r *RegisterDormantwakeinte3Type) SetGpio29edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte3FieldGpio29edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte3FieldGpio29edgelowMask)
	}
}

const (
	RegisterDormantwakeinte3FieldGpio29edgehighShift = 23
	RegisterDormantwakeinte3FieldGpio29edgehighMask  = 0x800000
)

func (r *RegisterDormantwakeinte3Type) GetGpio29edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeinte3FieldGpio29edgehighMask) != 0
}

func (r *RegisterDormantwakeinte3Type) SetGpio29edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeinte3FieldGpio29edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeinte3FieldGpio29edgehighMask)
	}
}

// RegisterDormantwakeintf0Type Interrupt Force for dormant_wake
type RegisterDormantwakeintf0Type uint32

func (r *RegisterDormantwakeintf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDormantwakeintf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDormantwakeintf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDormantwakeintf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDormantwakeintf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDormantwakeintf0FieldGpio0levellowShift = 0
	RegisterDormantwakeintf0FieldGpio0levellowMask  = 0x1
)

func (r *RegisterDormantwakeintf0Type) GetGpio0levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf0FieldGpio0levellowMask) != 0
}

func (r *RegisterDormantwakeintf0Type) SetGpio0levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf0FieldGpio0levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf0FieldGpio0levellowMask)
	}
}

const (
	RegisterDormantwakeintf0FieldGpio0levelhighShift = 1
	RegisterDormantwakeintf0FieldGpio0levelhighMask  = 0x2
)

func (r *RegisterDormantwakeintf0Type) GetGpio0levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf0FieldGpio0levelhighMask) != 0
}

func (r *RegisterDormantwakeintf0Type) SetGpio0levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf0FieldGpio0levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf0FieldGpio0levelhighMask)
	}
}

const (
	RegisterDormantwakeintf0FieldGpio0edgelowShift = 2
	RegisterDormantwakeintf0FieldGpio0edgelowMask  = 0x4
)

func (r *RegisterDormantwakeintf0Type) GetGpio0edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf0FieldGpio0edgelowMask) != 0
}

func (r *RegisterDormantwakeintf0Type) SetGpio0edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf0FieldGpio0edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf0FieldGpio0edgelowMask)
	}
}

const (
	RegisterDormantwakeintf0FieldGpio0edgehighShift = 3
	RegisterDormantwakeintf0FieldGpio0edgehighMask  = 0x8
)

func (r *RegisterDormantwakeintf0Type) GetGpio0edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf0FieldGpio0edgehighMask) != 0
}

func (r *RegisterDormantwakeintf0Type) SetGpio0edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf0FieldGpio0edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf0FieldGpio0edgehighMask)
	}
}

const (
	RegisterDormantwakeintf0FieldGpio1levellowShift = 4
	RegisterDormantwakeintf0FieldGpio1levellowMask  = 0x10
)

func (r *RegisterDormantwakeintf0Type) GetGpio1levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf0FieldGpio1levellowMask) != 0
}

func (r *RegisterDormantwakeintf0Type) SetGpio1levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf0FieldGpio1levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf0FieldGpio1levellowMask)
	}
}

const (
	RegisterDormantwakeintf0FieldGpio1levelhighShift = 5
	RegisterDormantwakeintf0FieldGpio1levelhighMask  = 0x20
)

func (r *RegisterDormantwakeintf0Type) GetGpio1levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf0FieldGpio1levelhighMask) != 0
}

func (r *RegisterDormantwakeintf0Type) SetGpio1levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf0FieldGpio1levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf0FieldGpio1levelhighMask)
	}
}

const (
	RegisterDormantwakeintf0FieldGpio1edgelowShift = 6
	RegisterDormantwakeintf0FieldGpio1edgelowMask  = 0x40
)

func (r *RegisterDormantwakeintf0Type) GetGpio1edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf0FieldGpio1edgelowMask) != 0
}

func (r *RegisterDormantwakeintf0Type) SetGpio1edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf0FieldGpio1edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf0FieldGpio1edgelowMask)
	}
}

const (
	RegisterDormantwakeintf0FieldGpio1edgehighShift = 7
	RegisterDormantwakeintf0FieldGpio1edgehighMask  = 0x80
)

func (r *RegisterDormantwakeintf0Type) GetGpio1edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf0FieldGpio1edgehighMask) != 0
}

func (r *RegisterDormantwakeintf0Type) SetGpio1edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf0FieldGpio1edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf0FieldGpio1edgehighMask)
	}
}

const (
	RegisterDormantwakeintf0FieldGpio2levellowShift = 8
	RegisterDormantwakeintf0FieldGpio2levellowMask  = 0x100
)

func (r *RegisterDormantwakeintf0Type) GetGpio2levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf0FieldGpio2levellowMask) != 0
}

func (r *RegisterDormantwakeintf0Type) SetGpio2levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf0FieldGpio2levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf0FieldGpio2levellowMask)
	}
}

const (
	RegisterDormantwakeintf0FieldGpio2levelhighShift = 9
	RegisterDormantwakeintf0FieldGpio2levelhighMask  = 0x200
)

func (r *RegisterDormantwakeintf0Type) GetGpio2levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf0FieldGpio2levelhighMask) != 0
}

func (r *RegisterDormantwakeintf0Type) SetGpio2levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf0FieldGpio2levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf0FieldGpio2levelhighMask)
	}
}

const (
	RegisterDormantwakeintf0FieldGpio2edgelowShift = 10
	RegisterDormantwakeintf0FieldGpio2edgelowMask  = 0x400
)

func (r *RegisterDormantwakeintf0Type) GetGpio2edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf0FieldGpio2edgelowMask) != 0
}

func (r *RegisterDormantwakeintf0Type) SetGpio2edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf0FieldGpio2edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf0FieldGpio2edgelowMask)
	}
}

const (
	RegisterDormantwakeintf0FieldGpio2edgehighShift = 11
	RegisterDormantwakeintf0FieldGpio2edgehighMask  = 0x800
)

func (r *RegisterDormantwakeintf0Type) GetGpio2edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf0FieldGpio2edgehighMask) != 0
}

func (r *RegisterDormantwakeintf0Type) SetGpio2edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf0FieldGpio2edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf0FieldGpio2edgehighMask)
	}
}

const (
	RegisterDormantwakeintf0FieldGpio3levellowShift = 12
	RegisterDormantwakeintf0FieldGpio3levellowMask  = 0x1000
)

func (r *RegisterDormantwakeintf0Type) GetGpio3levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf0FieldGpio3levellowMask) != 0
}

func (r *RegisterDormantwakeintf0Type) SetGpio3levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf0FieldGpio3levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf0FieldGpio3levellowMask)
	}
}

const (
	RegisterDormantwakeintf0FieldGpio3levelhighShift = 13
	RegisterDormantwakeintf0FieldGpio3levelhighMask  = 0x2000
)

func (r *RegisterDormantwakeintf0Type) GetGpio3levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf0FieldGpio3levelhighMask) != 0
}

func (r *RegisterDormantwakeintf0Type) SetGpio3levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf0FieldGpio3levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf0FieldGpio3levelhighMask)
	}
}

const (
	RegisterDormantwakeintf0FieldGpio3edgelowShift = 14
	RegisterDormantwakeintf0FieldGpio3edgelowMask  = 0x4000
)

func (r *RegisterDormantwakeintf0Type) GetGpio3edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf0FieldGpio3edgelowMask) != 0
}

func (r *RegisterDormantwakeintf0Type) SetGpio3edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf0FieldGpio3edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf0FieldGpio3edgelowMask)
	}
}

const (
	RegisterDormantwakeintf0FieldGpio3edgehighShift = 15
	RegisterDormantwakeintf0FieldGpio3edgehighMask  = 0x8000
)

func (r *RegisterDormantwakeintf0Type) GetGpio3edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf0FieldGpio3edgehighMask) != 0
}

func (r *RegisterDormantwakeintf0Type) SetGpio3edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf0FieldGpio3edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf0FieldGpio3edgehighMask)
	}
}

const (
	RegisterDormantwakeintf0FieldGpio4levellowShift = 16
	RegisterDormantwakeintf0FieldGpio4levellowMask  = 0x10000
)

func (r *RegisterDormantwakeintf0Type) GetGpio4levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf0FieldGpio4levellowMask) != 0
}

func (r *RegisterDormantwakeintf0Type) SetGpio4levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf0FieldGpio4levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf0FieldGpio4levellowMask)
	}
}

const (
	RegisterDormantwakeintf0FieldGpio4levelhighShift = 17
	RegisterDormantwakeintf0FieldGpio4levelhighMask  = 0x20000
)

func (r *RegisterDormantwakeintf0Type) GetGpio4levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf0FieldGpio4levelhighMask) != 0
}

func (r *RegisterDormantwakeintf0Type) SetGpio4levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf0FieldGpio4levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf0FieldGpio4levelhighMask)
	}
}

const (
	RegisterDormantwakeintf0FieldGpio4edgelowShift = 18
	RegisterDormantwakeintf0FieldGpio4edgelowMask  = 0x40000
)

func (r *RegisterDormantwakeintf0Type) GetGpio4edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf0FieldGpio4edgelowMask) != 0
}

func (r *RegisterDormantwakeintf0Type) SetGpio4edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf0FieldGpio4edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf0FieldGpio4edgelowMask)
	}
}

const (
	RegisterDormantwakeintf0FieldGpio4edgehighShift = 19
	RegisterDormantwakeintf0FieldGpio4edgehighMask  = 0x80000
)

func (r *RegisterDormantwakeintf0Type) GetGpio4edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf0FieldGpio4edgehighMask) != 0
}

func (r *RegisterDormantwakeintf0Type) SetGpio4edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf0FieldGpio4edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf0FieldGpio4edgehighMask)
	}
}

const (
	RegisterDormantwakeintf0FieldGpio5levellowShift = 20
	RegisterDormantwakeintf0FieldGpio5levellowMask  = 0x100000
)

func (r *RegisterDormantwakeintf0Type) GetGpio5levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf0FieldGpio5levellowMask) != 0
}

func (r *RegisterDormantwakeintf0Type) SetGpio5levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf0FieldGpio5levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf0FieldGpio5levellowMask)
	}
}

const (
	RegisterDormantwakeintf0FieldGpio5levelhighShift = 21
	RegisterDormantwakeintf0FieldGpio5levelhighMask  = 0x200000
)

func (r *RegisterDormantwakeintf0Type) GetGpio5levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf0FieldGpio5levelhighMask) != 0
}

func (r *RegisterDormantwakeintf0Type) SetGpio5levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf0FieldGpio5levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf0FieldGpio5levelhighMask)
	}
}

const (
	RegisterDormantwakeintf0FieldGpio5edgelowShift = 22
	RegisterDormantwakeintf0FieldGpio5edgelowMask  = 0x400000
)

func (r *RegisterDormantwakeintf0Type) GetGpio5edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf0FieldGpio5edgelowMask) != 0
}

func (r *RegisterDormantwakeintf0Type) SetGpio5edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf0FieldGpio5edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf0FieldGpio5edgelowMask)
	}
}

const (
	RegisterDormantwakeintf0FieldGpio5edgehighShift = 23
	RegisterDormantwakeintf0FieldGpio5edgehighMask  = 0x800000
)

func (r *RegisterDormantwakeintf0Type) GetGpio5edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf0FieldGpio5edgehighMask) != 0
}

func (r *RegisterDormantwakeintf0Type) SetGpio5edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf0FieldGpio5edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf0FieldGpio5edgehighMask)
	}
}

const (
	RegisterDormantwakeintf0FieldGpio6levellowShift = 24
	RegisterDormantwakeintf0FieldGpio6levellowMask  = 0x1000000
)

func (r *RegisterDormantwakeintf0Type) GetGpio6levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf0FieldGpio6levellowMask) != 0
}

func (r *RegisterDormantwakeintf0Type) SetGpio6levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf0FieldGpio6levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf0FieldGpio6levellowMask)
	}
}

const (
	RegisterDormantwakeintf0FieldGpio6levelhighShift = 25
	RegisterDormantwakeintf0FieldGpio6levelhighMask  = 0x2000000
)

func (r *RegisterDormantwakeintf0Type) GetGpio6levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf0FieldGpio6levelhighMask) != 0
}

func (r *RegisterDormantwakeintf0Type) SetGpio6levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf0FieldGpio6levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf0FieldGpio6levelhighMask)
	}
}

const (
	RegisterDormantwakeintf0FieldGpio6edgelowShift = 26
	RegisterDormantwakeintf0FieldGpio6edgelowMask  = 0x4000000
)

func (r *RegisterDormantwakeintf0Type) GetGpio6edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf0FieldGpio6edgelowMask) != 0
}

func (r *RegisterDormantwakeintf0Type) SetGpio6edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf0FieldGpio6edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf0FieldGpio6edgelowMask)
	}
}

const (
	RegisterDormantwakeintf0FieldGpio6edgehighShift = 27
	RegisterDormantwakeintf0FieldGpio6edgehighMask  = 0x8000000
)

func (r *RegisterDormantwakeintf0Type) GetGpio6edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf0FieldGpio6edgehighMask) != 0
}

func (r *RegisterDormantwakeintf0Type) SetGpio6edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf0FieldGpio6edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf0FieldGpio6edgehighMask)
	}
}

const (
	RegisterDormantwakeintf0FieldGpio7levellowShift = 28
	RegisterDormantwakeintf0FieldGpio7levellowMask  = 0x10000000
)

func (r *RegisterDormantwakeintf0Type) GetGpio7levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf0FieldGpio7levellowMask) != 0
}

func (r *RegisterDormantwakeintf0Type) SetGpio7levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf0FieldGpio7levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf0FieldGpio7levellowMask)
	}
}

const (
	RegisterDormantwakeintf0FieldGpio7levelhighShift = 29
	RegisterDormantwakeintf0FieldGpio7levelhighMask  = 0x20000000
)

func (r *RegisterDormantwakeintf0Type) GetGpio7levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf0FieldGpio7levelhighMask) != 0
}

func (r *RegisterDormantwakeintf0Type) SetGpio7levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf0FieldGpio7levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf0FieldGpio7levelhighMask)
	}
}

const (
	RegisterDormantwakeintf0FieldGpio7edgelowShift = 30
	RegisterDormantwakeintf0FieldGpio7edgelowMask  = 0x40000000
)

func (r *RegisterDormantwakeintf0Type) GetGpio7edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf0FieldGpio7edgelowMask) != 0
}

func (r *RegisterDormantwakeintf0Type) SetGpio7edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf0FieldGpio7edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf0FieldGpio7edgelowMask)
	}
}

const (
	RegisterDormantwakeintf0FieldGpio7edgehighShift = 31
	RegisterDormantwakeintf0FieldGpio7edgehighMask  = 0x80000000
)

func (r *RegisterDormantwakeintf0Type) GetGpio7edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf0FieldGpio7edgehighMask) != 0
}

func (r *RegisterDormantwakeintf0Type) SetGpio7edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf0FieldGpio7edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf0FieldGpio7edgehighMask)
	}
}

// RegisterDormantwakeintf1Type Interrupt Force for dormant_wake
type RegisterDormantwakeintf1Type uint32

func (r *RegisterDormantwakeintf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDormantwakeintf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDormantwakeintf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDormantwakeintf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDormantwakeintf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDormantwakeintf1FieldGpio8levellowShift = 0
	RegisterDormantwakeintf1FieldGpio8levellowMask  = 0x1
)

func (r *RegisterDormantwakeintf1Type) GetGpio8levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf1FieldGpio8levellowMask) != 0
}

func (r *RegisterDormantwakeintf1Type) SetGpio8levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf1FieldGpio8levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf1FieldGpio8levellowMask)
	}
}

const (
	RegisterDormantwakeintf1FieldGpio8levelhighShift = 1
	RegisterDormantwakeintf1FieldGpio8levelhighMask  = 0x2
)

func (r *RegisterDormantwakeintf1Type) GetGpio8levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf1FieldGpio8levelhighMask) != 0
}

func (r *RegisterDormantwakeintf1Type) SetGpio8levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf1FieldGpio8levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf1FieldGpio8levelhighMask)
	}
}

const (
	RegisterDormantwakeintf1FieldGpio8edgelowShift = 2
	RegisterDormantwakeintf1FieldGpio8edgelowMask  = 0x4
)

func (r *RegisterDormantwakeintf1Type) GetGpio8edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf1FieldGpio8edgelowMask) != 0
}

func (r *RegisterDormantwakeintf1Type) SetGpio8edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf1FieldGpio8edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf1FieldGpio8edgelowMask)
	}
}

const (
	RegisterDormantwakeintf1FieldGpio8edgehighShift = 3
	RegisterDormantwakeintf1FieldGpio8edgehighMask  = 0x8
)

func (r *RegisterDormantwakeintf1Type) GetGpio8edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf1FieldGpio8edgehighMask) != 0
}

func (r *RegisterDormantwakeintf1Type) SetGpio8edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf1FieldGpio8edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf1FieldGpio8edgehighMask)
	}
}

const (
	RegisterDormantwakeintf1FieldGpio9levellowShift = 4
	RegisterDormantwakeintf1FieldGpio9levellowMask  = 0x10
)

func (r *RegisterDormantwakeintf1Type) GetGpio9levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf1FieldGpio9levellowMask) != 0
}

func (r *RegisterDormantwakeintf1Type) SetGpio9levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf1FieldGpio9levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf1FieldGpio9levellowMask)
	}
}

const (
	RegisterDormantwakeintf1FieldGpio9levelhighShift = 5
	RegisterDormantwakeintf1FieldGpio9levelhighMask  = 0x20
)

func (r *RegisterDormantwakeintf1Type) GetGpio9levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf1FieldGpio9levelhighMask) != 0
}

func (r *RegisterDormantwakeintf1Type) SetGpio9levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf1FieldGpio9levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf1FieldGpio9levelhighMask)
	}
}

const (
	RegisterDormantwakeintf1FieldGpio9edgelowShift = 6
	RegisterDormantwakeintf1FieldGpio9edgelowMask  = 0x40
)

func (r *RegisterDormantwakeintf1Type) GetGpio9edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf1FieldGpio9edgelowMask) != 0
}

func (r *RegisterDormantwakeintf1Type) SetGpio9edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf1FieldGpio9edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf1FieldGpio9edgelowMask)
	}
}

const (
	RegisterDormantwakeintf1FieldGpio9edgehighShift = 7
	RegisterDormantwakeintf1FieldGpio9edgehighMask  = 0x80
)

func (r *RegisterDormantwakeintf1Type) GetGpio9edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf1FieldGpio9edgehighMask) != 0
}

func (r *RegisterDormantwakeintf1Type) SetGpio9edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf1FieldGpio9edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf1FieldGpio9edgehighMask)
	}
}

const (
	RegisterDormantwakeintf1FieldGpio10levellowShift = 8
	RegisterDormantwakeintf1FieldGpio10levellowMask  = 0x100
)

func (r *RegisterDormantwakeintf1Type) GetGpio10levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf1FieldGpio10levellowMask) != 0
}

func (r *RegisterDormantwakeintf1Type) SetGpio10levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf1FieldGpio10levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf1FieldGpio10levellowMask)
	}
}

const (
	RegisterDormantwakeintf1FieldGpio10levelhighShift = 9
	RegisterDormantwakeintf1FieldGpio10levelhighMask  = 0x200
)

func (r *RegisterDormantwakeintf1Type) GetGpio10levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf1FieldGpio10levelhighMask) != 0
}

func (r *RegisterDormantwakeintf1Type) SetGpio10levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf1FieldGpio10levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf1FieldGpio10levelhighMask)
	}
}

const (
	RegisterDormantwakeintf1FieldGpio10edgelowShift = 10
	RegisterDormantwakeintf1FieldGpio10edgelowMask  = 0x400
)

func (r *RegisterDormantwakeintf1Type) GetGpio10edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf1FieldGpio10edgelowMask) != 0
}

func (r *RegisterDormantwakeintf1Type) SetGpio10edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf1FieldGpio10edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf1FieldGpio10edgelowMask)
	}
}

const (
	RegisterDormantwakeintf1FieldGpio10edgehighShift = 11
	RegisterDormantwakeintf1FieldGpio10edgehighMask  = 0x800
)

func (r *RegisterDormantwakeintf1Type) GetGpio10edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf1FieldGpio10edgehighMask) != 0
}

func (r *RegisterDormantwakeintf1Type) SetGpio10edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf1FieldGpio10edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf1FieldGpio10edgehighMask)
	}
}

const (
	RegisterDormantwakeintf1FieldGpio11levellowShift = 12
	RegisterDormantwakeintf1FieldGpio11levellowMask  = 0x1000
)

func (r *RegisterDormantwakeintf1Type) GetGpio11levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf1FieldGpio11levellowMask) != 0
}

func (r *RegisterDormantwakeintf1Type) SetGpio11levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf1FieldGpio11levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf1FieldGpio11levellowMask)
	}
}

const (
	RegisterDormantwakeintf1FieldGpio11levelhighShift = 13
	RegisterDormantwakeintf1FieldGpio11levelhighMask  = 0x2000
)

func (r *RegisterDormantwakeintf1Type) GetGpio11levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf1FieldGpio11levelhighMask) != 0
}

func (r *RegisterDormantwakeintf1Type) SetGpio11levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf1FieldGpio11levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf1FieldGpio11levelhighMask)
	}
}

const (
	RegisterDormantwakeintf1FieldGpio11edgelowShift = 14
	RegisterDormantwakeintf1FieldGpio11edgelowMask  = 0x4000
)

func (r *RegisterDormantwakeintf1Type) GetGpio11edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf1FieldGpio11edgelowMask) != 0
}

func (r *RegisterDormantwakeintf1Type) SetGpio11edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf1FieldGpio11edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf1FieldGpio11edgelowMask)
	}
}

const (
	RegisterDormantwakeintf1FieldGpio11edgehighShift = 15
	RegisterDormantwakeintf1FieldGpio11edgehighMask  = 0x8000
)

func (r *RegisterDormantwakeintf1Type) GetGpio11edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf1FieldGpio11edgehighMask) != 0
}

func (r *RegisterDormantwakeintf1Type) SetGpio11edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf1FieldGpio11edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf1FieldGpio11edgehighMask)
	}
}

const (
	RegisterDormantwakeintf1FieldGpio12levellowShift = 16
	RegisterDormantwakeintf1FieldGpio12levellowMask  = 0x10000
)

func (r *RegisterDormantwakeintf1Type) GetGpio12levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf1FieldGpio12levellowMask) != 0
}

func (r *RegisterDormantwakeintf1Type) SetGpio12levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf1FieldGpio12levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf1FieldGpio12levellowMask)
	}
}

const (
	RegisterDormantwakeintf1FieldGpio12levelhighShift = 17
	RegisterDormantwakeintf1FieldGpio12levelhighMask  = 0x20000
)

func (r *RegisterDormantwakeintf1Type) GetGpio12levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf1FieldGpio12levelhighMask) != 0
}

func (r *RegisterDormantwakeintf1Type) SetGpio12levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf1FieldGpio12levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf1FieldGpio12levelhighMask)
	}
}

const (
	RegisterDormantwakeintf1FieldGpio12edgelowShift = 18
	RegisterDormantwakeintf1FieldGpio12edgelowMask  = 0x40000
)

func (r *RegisterDormantwakeintf1Type) GetGpio12edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf1FieldGpio12edgelowMask) != 0
}

func (r *RegisterDormantwakeintf1Type) SetGpio12edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf1FieldGpio12edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf1FieldGpio12edgelowMask)
	}
}

const (
	RegisterDormantwakeintf1FieldGpio12edgehighShift = 19
	RegisterDormantwakeintf1FieldGpio12edgehighMask  = 0x80000
)

func (r *RegisterDormantwakeintf1Type) GetGpio12edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf1FieldGpio12edgehighMask) != 0
}

func (r *RegisterDormantwakeintf1Type) SetGpio12edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf1FieldGpio12edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf1FieldGpio12edgehighMask)
	}
}

const (
	RegisterDormantwakeintf1FieldGpio13levellowShift = 20
	RegisterDormantwakeintf1FieldGpio13levellowMask  = 0x100000
)

func (r *RegisterDormantwakeintf1Type) GetGpio13levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf1FieldGpio13levellowMask) != 0
}

func (r *RegisterDormantwakeintf1Type) SetGpio13levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf1FieldGpio13levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf1FieldGpio13levellowMask)
	}
}

const (
	RegisterDormantwakeintf1FieldGpio13levelhighShift = 21
	RegisterDormantwakeintf1FieldGpio13levelhighMask  = 0x200000
)

func (r *RegisterDormantwakeintf1Type) GetGpio13levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf1FieldGpio13levelhighMask) != 0
}

func (r *RegisterDormantwakeintf1Type) SetGpio13levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf1FieldGpio13levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf1FieldGpio13levelhighMask)
	}
}

const (
	RegisterDormantwakeintf1FieldGpio13edgelowShift = 22
	RegisterDormantwakeintf1FieldGpio13edgelowMask  = 0x400000
)

func (r *RegisterDormantwakeintf1Type) GetGpio13edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf1FieldGpio13edgelowMask) != 0
}

func (r *RegisterDormantwakeintf1Type) SetGpio13edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf1FieldGpio13edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf1FieldGpio13edgelowMask)
	}
}

const (
	RegisterDormantwakeintf1FieldGpio13edgehighShift = 23
	RegisterDormantwakeintf1FieldGpio13edgehighMask  = 0x800000
)

func (r *RegisterDormantwakeintf1Type) GetGpio13edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf1FieldGpio13edgehighMask) != 0
}

func (r *RegisterDormantwakeintf1Type) SetGpio13edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf1FieldGpio13edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf1FieldGpio13edgehighMask)
	}
}

const (
	RegisterDormantwakeintf1FieldGpio14levellowShift = 24
	RegisterDormantwakeintf1FieldGpio14levellowMask  = 0x1000000
)

func (r *RegisterDormantwakeintf1Type) GetGpio14levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf1FieldGpio14levellowMask) != 0
}

func (r *RegisterDormantwakeintf1Type) SetGpio14levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf1FieldGpio14levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf1FieldGpio14levellowMask)
	}
}

const (
	RegisterDormantwakeintf1FieldGpio14levelhighShift = 25
	RegisterDormantwakeintf1FieldGpio14levelhighMask  = 0x2000000
)

func (r *RegisterDormantwakeintf1Type) GetGpio14levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf1FieldGpio14levelhighMask) != 0
}

func (r *RegisterDormantwakeintf1Type) SetGpio14levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf1FieldGpio14levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf1FieldGpio14levelhighMask)
	}
}

const (
	RegisterDormantwakeintf1FieldGpio14edgelowShift = 26
	RegisterDormantwakeintf1FieldGpio14edgelowMask  = 0x4000000
)

func (r *RegisterDormantwakeintf1Type) GetGpio14edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf1FieldGpio14edgelowMask) != 0
}

func (r *RegisterDormantwakeintf1Type) SetGpio14edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf1FieldGpio14edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf1FieldGpio14edgelowMask)
	}
}

const (
	RegisterDormantwakeintf1FieldGpio14edgehighShift = 27
	RegisterDormantwakeintf1FieldGpio14edgehighMask  = 0x8000000
)

func (r *RegisterDormantwakeintf1Type) GetGpio14edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf1FieldGpio14edgehighMask) != 0
}

func (r *RegisterDormantwakeintf1Type) SetGpio14edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf1FieldGpio14edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf1FieldGpio14edgehighMask)
	}
}

const (
	RegisterDormantwakeintf1FieldGpio15levellowShift = 28
	RegisterDormantwakeintf1FieldGpio15levellowMask  = 0x10000000
)

func (r *RegisterDormantwakeintf1Type) GetGpio15levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf1FieldGpio15levellowMask) != 0
}

func (r *RegisterDormantwakeintf1Type) SetGpio15levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf1FieldGpio15levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf1FieldGpio15levellowMask)
	}
}

const (
	RegisterDormantwakeintf1FieldGpio15levelhighShift = 29
	RegisterDormantwakeintf1FieldGpio15levelhighMask  = 0x20000000
)

func (r *RegisterDormantwakeintf1Type) GetGpio15levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf1FieldGpio15levelhighMask) != 0
}

func (r *RegisterDormantwakeintf1Type) SetGpio15levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf1FieldGpio15levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf1FieldGpio15levelhighMask)
	}
}

const (
	RegisterDormantwakeintf1FieldGpio15edgelowShift = 30
	RegisterDormantwakeintf1FieldGpio15edgelowMask  = 0x40000000
)

func (r *RegisterDormantwakeintf1Type) GetGpio15edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf1FieldGpio15edgelowMask) != 0
}

func (r *RegisterDormantwakeintf1Type) SetGpio15edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf1FieldGpio15edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf1FieldGpio15edgelowMask)
	}
}

const (
	RegisterDormantwakeintf1FieldGpio15edgehighShift = 31
	RegisterDormantwakeintf1FieldGpio15edgehighMask  = 0x80000000
)

func (r *RegisterDormantwakeintf1Type) GetGpio15edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf1FieldGpio15edgehighMask) != 0
}

func (r *RegisterDormantwakeintf1Type) SetGpio15edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf1FieldGpio15edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf1FieldGpio15edgehighMask)
	}
}

// RegisterDormantwakeintf2Type Interrupt Force for dormant_wake
type RegisterDormantwakeintf2Type uint32

func (r *RegisterDormantwakeintf2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDormantwakeintf2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDormantwakeintf2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDormantwakeintf2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDormantwakeintf2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDormantwakeintf2FieldGpio16levellowShift = 0
	RegisterDormantwakeintf2FieldGpio16levellowMask  = 0x1
)

func (r *RegisterDormantwakeintf2Type) GetGpio16levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf2FieldGpio16levellowMask) != 0
}

func (r *RegisterDormantwakeintf2Type) SetGpio16levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf2FieldGpio16levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf2FieldGpio16levellowMask)
	}
}

const (
	RegisterDormantwakeintf2FieldGpio16levelhighShift = 1
	RegisterDormantwakeintf2FieldGpio16levelhighMask  = 0x2
)

func (r *RegisterDormantwakeintf2Type) GetGpio16levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf2FieldGpio16levelhighMask) != 0
}

func (r *RegisterDormantwakeintf2Type) SetGpio16levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf2FieldGpio16levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf2FieldGpio16levelhighMask)
	}
}

const (
	RegisterDormantwakeintf2FieldGpio16edgelowShift = 2
	RegisterDormantwakeintf2FieldGpio16edgelowMask  = 0x4
)

func (r *RegisterDormantwakeintf2Type) GetGpio16edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf2FieldGpio16edgelowMask) != 0
}

func (r *RegisterDormantwakeintf2Type) SetGpio16edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf2FieldGpio16edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf2FieldGpio16edgelowMask)
	}
}

const (
	RegisterDormantwakeintf2FieldGpio16edgehighShift = 3
	RegisterDormantwakeintf2FieldGpio16edgehighMask  = 0x8
)

func (r *RegisterDormantwakeintf2Type) GetGpio16edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf2FieldGpio16edgehighMask) != 0
}

func (r *RegisterDormantwakeintf2Type) SetGpio16edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf2FieldGpio16edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf2FieldGpio16edgehighMask)
	}
}

const (
	RegisterDormantwakeintf2FieldGpio17levellowShift = 4
	RegisterDormantwakeintf2FieldGpio17levellowMask  = 0x10
)

func (r *RegisterDormantwakeintf2Type) GetGpio17levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf2FieldGpio17levellowMask) != 0
}

func (r *RegisterDormantwakeintf2Type) SetGpio17levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf2FieldGpio17levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf2FieldGpio17levellowMask)
	}
}

const (
	RegisterDormantwakeintf2FieldGpio17levelhighShift = 5
	RegisterDormantwakeintf2FieldGpio17levelhighMask  = 0x20
)

func (r *RegisterDormantwakeintf2Type) GetGpio17levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf2FieldGpio17levelhighMask) != 0
}

func (r *RegisterDormantwakeintf2Type) SetGpio17levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf2FieldGpio17levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf2FieldGpio17levelhighMask)
	}
}

const (
	RegisterDormantwakeintf2FieldGpio17edgelowShift = 6
	RegisterDormantwakeintf2FieldGpio17edgelowMask  = 0x40
)

func (r *RegisterDormantwakeintf2Type) GetGpio17edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf2FieldGpio17edgelowMask) != 0
}

func (r *RegisterDormantwakeintf2Type) SetGpio17edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf2FieldGpio17edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf2FieldGpio17edgelowMask)
	}
}

const (
	RegisterDormantwakeintf2FieldGpio17edgehighShift = 7
	RegisterDormantwakeintf2FieldGpio17edgehighMask  = 0x80
)

func (r *RegisterDormantwakeintf2Type) GetGpio17edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf2FieldGpio17edgehighMask) != 0
}

func (r *RegisterDormantwakeintf2Type) SetGpio17edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf2FieldGpio17edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf2FieldGpio17edgehighMask)
	}
}

const (
	RegisterDormantwakeintf2FieldGpio18levellowShift = 8
	RegisterDormantwakeintf2FieldGpio18levellowMask  = 0x100
)

func (r *RegisterDormantwakeintf2Type) GetGpio18levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf2FieldGpio18levellowMask) != 0
}

func (r *RegisterDormantwakeintf2Type) SetGpio18levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf2FieldGpio18levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf2FieldGpio18levellowMask)
	}
}

const (
	RegisterDormantwakeintf2FieldGpio18levelhighShift = 9
	RegisterDormantwakeintf2FieldGpio18levelhighMask  = 0x200
)

func (r *RegisterDormantwakeintf2Type) GetGpio18levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf2FieldGpio18levelhighMask) != 0
}

func (r *RegisterDormantwakeintf2Type) SetGpio18levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf2FieldGpio18levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf2FieldGpio18levelhighMask)
	}
}

const (
	RegisterDormantwakeintf2FieldGpio18edgelowShift = 10
	RegisterDormantwakeintf2FieldGpio18edgelowMask  = 0x400
)

func (r *RegisterDormantwakeintf2Type) GetGpio18edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf2FieldGpio18edgelowMask) != 0
}

func (r *RegisterDormantwakeintf2Type) SetGpio18edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf2FieldGpio18edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf2FieldGpio18edgelowMask)
	}
}

const (
	RegisterDormantwakeintf2FieldGpio18edgehighShift = 11
	RegisterDormantwakeintf2FieldGpio18edgehighMask  = 0x800
)

func (r *RegisterDormantwakeintf2Type) GetGpio18edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf2FieldGpio18edgehighMask) != 0
}

func (r *RegisterDormantwakeintf2Type) SetGpio18edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf2FieldGpio18edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf2FieldGpio18edgehighMask)
	}
}

const (
	RegisterDormantwakeintf2FieldGpio19levellowShift = 12
	RegisterDormantwakeintf2FieldGpio19levellowMask  = 0x1000
)

func (r *RegisterDormantwakeintf2Type) GetGpio19levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf2FieldGpio19levellowMask) != 0
}

func (r *RegisterDormantwakeintf2Type) SetGpio19levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf2FieldGpio19levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf2FieldGpio19levellowMask)
	}
}

const (
	RegisterDormantwakeintf2FieldGpio19levelhighShift = 13
	RegisterDormantwakeintf2FieldGpio19levelhighMask  = 0x2000
)

func (r *RegisterDormantwakeintf2Type) GetGpio19levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf2FieldGpio19levelhighMask) != 0
}

func (r *RegisterDormantwakeintf2Type) SetGpio19levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf2FieldGpio19levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf2FieldGpio19levelhighMask)
	}
}

const (
	RegisterDormantwakeintf2FieldGpio19edgelowShift = 14
	RegisterDormantwakeintf2FieldGpio19edgelowMask  = 0x4000
)

func (r *RegisterDormantwakeintf2Type) GetGpio19edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf2FieldGpio19edgelowMask) != 0
}

func (r *RegisterDormantwakeintf2Type) SetGpio19edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf2FieldGpio19edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf2FieldGpio19edgelowMask)
	}
}

const (
	RegisterDormantwakeintf2FieldGpio19edgehighShift = 15
	RegisterDormantwakeintf2FieldGpio19edgehighMask  = 0x8000
)

func (r *RegisterDormantwakeintf2Type) GetGpio19edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf2FieldGpio19edgehighMask) != 0
}

func (r *RegisterDormantwakeintf2Type) SetGpio19edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf2FieldGpio19edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf2FieldGpio19edgehighMask)
	}
}

const (
	RegisterDormantwakeintf2FieldGpio20levellowShift = 16
	RegisterDormantwakeintf2FieldGpio20levellowMask  = 0x10000
)

func (r *RegisterDormantwakeintf2Type) GetGpio20levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf2FieldGpio20levellowMask) != 0
}

func (r *RegisterDormantwakeintf2Type) SetGpio20levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf2FieldGpio20levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf2FieldGpio20levellowMask)
	}
}

const (
	RegisterDormantwakeintf2FieldGpio20levelhighShift = 17
	RegisterDormantwakeintf2FieldGpio20levelhighMask  = 0x20000
)

func (r *RegisterDormantwakeintf2Type) GetGpio20levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf2FieldGpio20levelhighMask) != 0
}

func (r *RegisterDormantwakeintf2Type) SetGpio20levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf2FieldGpio20levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf2FieldGpio20levelhighMask)
	}
}

const (
	RegisterDormantwakeintf2FieldGpio20edgelowShift = 18
	RegisterDormantwakeintf2FieldGpio20edgelowMask  = 0x40000
)

func (r *RegisterDormantwakeintf2Type) GetGpio20edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf2FieldGpio20edgelowMask) != 0
}

func (r *RegisterDormantwakeintf2Type) SetGpio20edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf2FieldGpio20edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf2FieldGpio20edgelowMask)
	}
}

const (
	RegisterDormantwakeintf2FieldGpio20edgehighShift = 19
	RegisterDormantwakeintf2FieldGpio20edgehighMask  = 0x80000
)

func (r *RegisterDormantwakeintf2Type) GetGpio20edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf2FieldGpio20edgehighMask) != 0
}

func (r *RegisterDormantwakeintf2Type) SetGpio20edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf2FieldGpio20edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf2FieldGpio20edgehighMask)
	}
}

const (
	RegisterDormantwakeintf2FieldGpio21levellowShift = 20
	RegisterDormantwakeintf2FieldGpio21levellowMask  = 0x100000
)

func (r *RegisterDormantwakeintf2Type) GetGpio21levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf2FieldGpio21levellowMask) != 0
}

func (r *RegisterDormantwakeintf2Type) SetGpio21levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf2FieldGpio21levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf2FieldGpio21levellowMask)
	}
}

const (
	RegisterDormantwakeintf2FieldGpio21levelhighShift = 21
	RegisterDormantwakeintf2FieldGpio21levelhighMask  = 0x200000
)

func (r *RegisterDormantwakeintf2Type) GetGpio21levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf2FieldGpio21levelhighMask) != 0
}

func (r *RegisterDormantwakeintf2Type) SetGpio21levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf2FieldGpio21levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf2FieldGpio21levelhighMask)
	}
}

const (
	RegisterDormantwakeintf2FieldGpio21edgelowShift = 22
	RegisterDormantwakeintf2FieldGpio21edgelowMask  = 0x400000
)

func (r *RegisterDormantwakeintf2Type) GetGpio21edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf2FieldGpio21edgelowMask) != 0
}

func (r *RegisterDormantwakeintf2Type) SetGpio21edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf2FieldGpio21edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf2FieldGpio21edgelowMask)
	}
}

const (
	RegisterDormantwakeintf2FieldGpio21edgehighShift = 23
	RegisterDormantwakeintf2FieldGpio21edgehighMask  = 0x800000
)

func (r *RegisterDormantwakeintf2Type) GetGpio21edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf2FieldGpio21edgehighMask) != 0
}

func (r *RegisterDormantwakeintf2Type) SetGpio21edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf2FieldGpio21edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf2FieldGpio21edgehighMask)
	}
}

const (
	RegisterDormantwakeintf2FieldGpio22levellowShift = 24
	RegisterDormantwakeintf2FieldGpio22levellowMask  = 0x1000000
)

func (r *RegisterDormantwakeintf2Type) GetGpio22levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf2FieldGpio22levellowMask) != 0
}

func (r *RegisterDormantwakeintf2Type) SetGpio22levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf2FieldGpio22levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf2FieldGpio22levellowMask)
	}
}

const (
	RegisterDormantwakeintf2FieldGpio22levelhighShift = 25
	RegisterDormantwakeintf2FieldGpio22levelhighMask  = 0x2000000
)

func (r *RegisterDormantwakeintf2Type) GetGpio22levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf2FieldGpio22levelhighMask) != 0
}

func (r *RegisterDormantwakeintf2Type) SetGpio22levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf2FieldGpio22levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf2FieldGpio22levelhighMask)
	}
}

const (
	RegisterDormantwakeintf2FieldGpio22edgelowShift = 26
	RegisterDormantwakeintf2FieldGpio22edgelowMask  = 0x4000000
)

func (r *RegisterDormantwakeintf2Type) GetGpio22edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf2FieldGpio22edgelowMask) != 0
}

func (r *RegisterDormantwakeintf2Type) SetGpio22edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf2FieldGpio22edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf2FieldGpio22edgelowMask)
	}
}

const (
	RegisterDormantwakeintf2FieldGpio22edgehighShift = 27
	RegisterDormantwakeintf2FieldGpio22edgehighMask  = 0x8000000
)

func (r *RegisterDormantwakeintf2Type) GetGpio22edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf2FieldGpio22edgehighMask) != 0
}

func (r *RegisterDormantwakeintf2Type) SetGpio22edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf2FieldGpio22edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf2FieldGpio22edgehighMask)
	}
}

const (
	RegisterDormantwakeintf2FieldGpio23levellowShift = 28
	RegisterDormantwakeintf2FieldGpio23levellowMask  = 0x10000000
)

func (r *RegisterDormantwakeintf2Type) GetGpio23levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf2FieldGpio23levellowMask) != 0
}

func (r *RegisterDormantwakeintf2Type) SetGpio23levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf2FieldGpio23levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf2FieldGpio23levellowMask)
	}
}

const (
	RegisterDormantwakeintf2FieldGpio23levelhighShift = 29
	RegisterDormantwakeintf2FieldGpio23levelhighMask  = 0x20000000
)

func (r *RegisterDormantwakeintf2Type) GetGpio23levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf2FieldGpio23levelhighMask) != 0
}

func (r *RegisterDormantwakeintf2Type) SetGpio23levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf2FieldGpio23levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf2FieldGpio23levelhighMask)
	}
}

const (
	RegisterDormantwakeintf2FieldGpio23edgelowShift = 30
	RegisterDormantwakeintf2FieldGpio23edgelowMask  = 0x40000000
)

func (r *RegisterDormantwakeintf2Type) GetGpio23edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf2FieldGpio23edgelowMask) != 0
}

func (r *RegisterDormantwakeintf2Type) SetGpio23edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf2FieldGpio23edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf2FieldGpio23edgelowMask)
	}
}

const (
	RegisterDormantwakeintf2FieldGpio23edgehighShift = 31
	RegisterDormantwakeintf2FieldGpio23edgehighMask  = 0x80000000
)

func (r *RegisterDormantwakeintf2Type) GetGpio23edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf2FieldGpio23edgehighMask) != 0
}

func (r *RegisterDormantwakeintf2Type) SetGpio23edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf2FieldGpio23edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf2FieldGpio23edgehighMask)
	}
}

// RegisterDormantwakeintf3Type Interrupt Force for dormant_wake
type RegisterDormantwakeintf3Type uint32

func (r *RegisterDormantwakeintf3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDormantwakeintf3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDormantwakeintf3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDormantwakeintf3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDormantwakeintf3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDormantwakeintf3FieldGpio24levellowShift = 0
	RegisterDormantwakeintf3FieldGpio24levellowMask  = 0x1
)

func (r *RegisterDormantwakeintf3Type) GetGpio24levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf3FieldGpio24levellowMask) != 0
}

func (r *RegisterDormantwakeintf3Type) SetGpio24levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf3FieldGpio24levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf3FieldGpio24levellowMask)
	}
}

const (
	RegisterDormantwakeintf3FieldGpio24levelhighShift = 1
	RegisterDormantwakeintf3FieldGpio24levelhighMask  = 0x2
)

func (r *RegisterDormantwakeintf3Type) GetGpio24levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf3FieldGpio24levelhighMask) != 0
}

func (r *RegisterDormantwakeintf3Type) SetGpio24levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf3FieldGpio24levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf3FieldGpio24levelhighMask)
	}
}

const (
	RegisterDormantwakeintf3FieldGpio24edgelowShift = 2
	RegisterDormantwakeintf3FieldGpio24edgelowMask  = 0x4
)

func (r *RegisterDormantwakeintf3Type) GetGpio24edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf3FieldGpio24edgelowMask) != 0
}

func (r *RegisterDormantwakeintf3Type) SetGpio24edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf3FieldGpio24edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf3FieldGpio24edgelowMask)
	}
}

const (
	RegisterDormantwakeintf3FieldGpio24edgehighShift = 3
	RegisterDormantwakeintf3FieldGpio24edgehighMask  = 0x8
)

func (r *RegisterDormantwakeintf3Type) GetGpio24edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf3FieldGpio24edgehighMask) != 0
}

func (r *RegisterDormantwakeintf3Type) SetGpio24edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf3FieldGpio24edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf3FieldGpio24edgehighMask)
	}
}

const (
	RegisterDormantwakeintf3FieldGpio25levellowShift = 4
	RegisterDormantwakeintf3FieldGpio25levellowMask  = 0x10
)

func (r *RegisterDormantwakeintf3Type) GetGpio25levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf3FieldGpio25levellowMask) != 0
}

func (r *RegisterDormantwakeintf3Type) SetGpio25levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf3FieldGpio25levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf3FieldGpio25levellowMask)
	}
}

const (
	RegisterDormantwakeintf3FieldGpio25levelhighShift = 5
	RegisterDormantwakeintf3FieldGpio25levelhighMask  = 0x20
)

func (r *RegisterDormantwakeintf3Type) GetGpio25levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf3FieldGpio25levelhighMask) != 0
}

func (r *RegisterDormantwakeintf3Type) SetGpio25levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf3FieldGpio25levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf3FieldGpio25levelhighMask)
	}
}

const (
	RegisterDormantwakeintf3FieldGpio25edgelowShift = 6
	RegisterDormantwakeintf3FieldGpio25edgelowMask  = 0x40
)

func (r *RegisterDormantwakeintf3Type) GetGpio25edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf3FieldGpio25edgelowMask) != 0
}

func (r *RegisterDormantwakeintf3Type) SetGpio25edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf3FieldGpio25edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf3FieldGpio25edgelowMask)
	}
}

const (
	RegisterDormantwakeintf3FieldGpio25edgehighShift = 7
	RegisterDormantwakeintf3FieldGpio25edgehighMask  = 0x80
)

func (r *RegisterDormantwakeintf3Type) GetGpio25edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf3FieldGpio25edgehighMask) != 0
}

func (r *RegisterDormantwakeintf3Type) SetGpio25edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf3FieldGpio25edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf3FieldGpio25edgehighMask)
	}
}

const (
	RegisterDormantwakeintf3FieldGpio26levellowShift = 8
	RegisterDormantwakeintf3FieldGpio26levellowMask  = 0x100
)

func (r *RegisterDormantwakeintf3Type) GetGpio26levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf3FieldGpio26levellowMask) != 0
}

func (r *RegisterDormantwakeintf3Type) SetGpio26levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf3FieldGpio26levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf3FieldGpio26levellowMask)
	}
}

const (
	RegisterDormantwakeintf3FieldGpio26levelhighShift = 9
	RegisterDormantwakeintf3FieldGpio26levelhighMask  = 0x200
)

func (r *RegisterDormantwakeintf3Type) GetGpio26levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf3FieldGpio26levelhighMask) != 0
}

func (r *RegisterDormantwakeintf3Type) SetGpio26levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf3FieldGpio26levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf3FieldGpio26levelhighMask)
	}
}

const (
	RegisterDormantwakeintf3FieldGpio26edgelowShift = 10
	RegisterDormantwakeintf3FieldGpio26edgelowMask  = 0x400
)

func (r *RegisterDormantwakeintf3Type) GetGpio26edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf3FieldGpio26edgelowMask) != 0
}

func (r *RegisterDormantwakeintf3Type) SetGpio26edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf3FieldGpio26edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf3FieldGpio26edgelowMask)
	}
}

const (
	RegisterDormantwakeintf3FieldGpio26edgehighShift = 11
	RegisterDormantwakeintf3FieldGpio26edgehighMask  = 0x800
)

func (r *RegisterDormantwakeintf3Type) GetGpio26edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf3FieldGpio26edgehighMask) != 0
}

func (r *RegisterDormantwakeintf3Type) SetGpio26edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf3FieldGpio26edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf3FieldGpio26edgehighMask)
	}
}

const (
	RegisterDormantwakeintf3FieldGpio27levellowShift = 12
	RegisterDormantwakeintf3FieldGpio27levellowMask  = 0x1000
)

func (r *RegisterDormantwakeintf3Type) GetGpio27levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf3FieldGpio27levellowMask) != 0
}

func (r *RegisterDormantwakeintf3Type) SetGpio27levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf3FieldGpio27levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf3FieldGpio27levellowMask)
	}
}

const (
	RegisterDormantwakeintf3FieldGpio27levelhighShift = 13
	RegisterDormantwakeintf3FieldGpio27levelhighMask  = 0x2000
)

func (r *RegisterDormantwakeintf3Type) GetGpio27levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf3FieldGpio27levelhighMask) != 0
}

func (r *RegisterDormantwakeintf3Type) SetGpio27levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf3FieldGpio27levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf3FieldGpio27levelhighMask)
	}
}

const (
	RegisterDormantwakeintf3FieldGpio27edgelowShift = 14
	RegisterDormantwakeintf3FieldGpio27edgelowMask  = 0x4000
)

func (r *RegisterDormantwakeintf3Type) GetGpio27edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf3FieldGpio27edgelowMask) != 0
}

func (r *RegisterDormantwakeintf3Type) SetGpio27edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf3FieldGpio27edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf3FieldGpio27edgelowMask)
	}
}

const (
	RegisterDormantwakeintf3FieldGpio27edgehighShift = 15
	RegisterDormantwakeintf3FieldGpio27edgehighMask  = 0x8000
)

func (r *RegisterDormantwakeintf3Type) GetGpio27edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf3FieldGpio27edgehighMask) != 0
}

func (r *RegisterDormantwakeintf3Type) SetGpio27edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf3FieldGpio27edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf3FieldGpio27edgehighMask)
	}
}

const (
	RegisterDormantwakeintf3FieldGpio28levellowShift = 16
	RegisterDormantwakeintf3FieldGpio28levellowMask  = 0x10000
)

func (r *RegisterDormantwakeintf3Type) GetGpio28levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf3FieldGpio28levellowMask) != 0
}

func (r *RegisterDormantwakeintf3Type) SetGpio28levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf3FieldGpio28levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf3FieldGpio28levellowMask)
	}
}

const (
	RegisterDormantwakeintf3FieldGpio28levelhighShift = 17
	RegisterDormantwakeintf3FieldGpio28levelhighMask  = 0x20000
)

func (r *RegisterDormantwakeintf3Type) GetGpio28levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf3FieldGpio28levelhighMask) != 0
}

func (r *RegisterDormantwakeintf3Type) SetGpio28levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf3FieldGpio28levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf3FieldGpio28levelhighMask)
	}
}

const (
	RegisterDormantwakeintf3FieldGpio28edgelowShift = 18
	RegisterDormantwakeintf3FieldGpio28edgelowMask  = 0x40000
)

func (r *RegisterDormantwakeintf3Type) GetGpio28edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf3FieldGpio28edgelowMask) != 0
}

func (r *RegisterDormantwakeintf3Type) SetGpio28edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf3FieldGpio28edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf3FieldGpio28edgelowMask)
	}
}

const (
	RegisterDormantwakeintf3FieldGpio28edgehighShift = 19
	RegisterDormantwakeintf3FieldGpio28edgehighMask  = 0x80000
)

func (r *RegisterDormantwakeintf3Type) GetGpio28edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf3FieldGpio28edgehighMask) != 0
}

func (r *RegisterDormantwakeintf3Type) SetGpio28edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf3FieldGpio28edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf3FieldGpio28edgehighMask)
	}
}

const (
	RegisterDormantwakeintf3FieldGpio29levellowShift = 20
	RegisterDormantwakeintf3FieldGpio29levellowMask  = 0x100000
)

func (r *RegisterDormantwakeintf3Type) GetGpio29levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf3FieldGpio29levellowMask) != 0
}

func (r *RegisterDormantwakeintf3Type) SetGpio29levellow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf3FieldGpio29levellowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf3FieldGpio29levellowMask)
	}
}

const (
	RegisterDormantwakeintf3FieldGpio29levelhighShift = 21
	RegisterDormantwakeintf3FieldGpio29levelhighMask  = 0x200000
)

func (r *RegisterDormantwakeintf3Type) GetGpio29levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf3FieldGpio29levelhighMask) != 0
}

func (r *RegisterDormantwakeintf3Type) SetGpio29levelhigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf3FieldGpio29levelhighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf3FieldGpio29levelhighMask)
	}
}

const (
	RegisterDormantwakeintf3FieldGpio29edgelowShift = 22
	RegisterDormantwakeintf3FieldGpio29edgelowMask  = 0x400000
)

func (r *RegisterDormantwakeintf3Type) GetGpio29edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf3FieldGpio29edgelowMask) != 0
}

func (r *RegisterDormantwakeintf3Type) SetGpio29edgelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf3FieldGpio29edgelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf3FieldGpio29edgelowMask)
	}
}

const (
	RegisterDormantwakeintf3FieldGpio29edgehighShift = 23
	RegisterDormantwakeintf3FieldGpio29edgehighMask  = 0x800000
)

func (r *RegisterDormantwakeintf3Type) GetGpio29edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeintf3FieldGpio29edgehighMask) != 0
}

func (r *RegisterDormantwakeintf3Type) SetGpio29edgehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDormantwakeintf3FieldGpio29edgehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDormantwakeintf3FieldGpio29edgehighMask)
	}
}

// RegisterDormantwakeints0Type Interrupt status after masking & forcing for dormant_wake
type RegisterDormantwakeints0Type uint32

func (r *RegisterDormantwakeints0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDormantwakeints0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDormantwakeints0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDormantwakeints0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDormantwakeints0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDormantwakeints0FieldGpio0levellowShift = 0
	RegisterDormantwakeints0FieldGpio0levellowMask  = 0x1
)

func (r *RegisterDormantwakeints0Type) GetGpio0levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints0FieldGpio0levellowMask) != 0
}

const (
	RegisterDormantwakeints0FieldGpio0levelhighShift = 1
	RegisterDormantwakeints0FieldGpio0levelhighMask  = 0x2
)

func (r *RegisterDormantwakeints0Type) GetGpio0levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints0FieldGpio0levelhighMask) != 0
}

const (
	RegisterDormantwakeints0FieldGpio0edgelowShift = 2
	RegisterDormantwakeints0FieldGpio0edgelowMask  = 0x4
)

func (r *RegisterDormantwakeints0Type) GetGpio0edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints0FieldGpio0edgelowMask) != 0
}

const (
	RegisterDormantwakeints0FieldGpio0edgehighShift = 3
	RegisterDormantwakeints0FieldGpio0edgehighMask  = 0x8
)

func (r *RegisterDormantwakeints0Type) GetGpio0edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints0FieldGpio0edgehighMask) != 0
}

const (
	RegisterDormantwakeints0FieldGpio1levellowShift = 4
	RegisterDormantwakeints0FieldGpio1levellowMask  = 0x10
)

func (r *RegisterDormantwakeints0Type) GetGpio1levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints0FieldGpio1levellowMask) != 0
}

const (
	RegisterDormantwakeints0FieldGpio1levelhighShift = 5
	RegisterDormantwakeints0FieldGpio1levelhighMask  = 0x20
)

func (r *RegisterDormantwakeints0Type) GetGpio1levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints0FieldGpio1levelhighMask) != 0
}

const (
	RegisterDormantwakeints0FieldGpio1edgelowShift = 6
	RegisterDormantwakeints0FieldGpio1edgelowMask  = 0x40
)

func (r *RegisterDormantwakeints0Type) GetGpio1edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints0FieldGpio1edgelowMask) != 0
}

const (
	RegisterDormantwakeints0FieldGpio1edgehighShift = 7
	RegisterDormantwakeints0FieldGpio1edgehighMask  = 0x80
)

func (r *RegisterDormantwakeints0Type) GetGpio1edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints0FieldGpio1edgehighMask) != 0
}

const (
	RegisterDormantwakeints0FieldGpio2levellowShift = 8
	RegisterDormantwakeints0FieldGpio2levellowMask  = 0x100
)

func (r *RegisterDormantwakeints0Type) GetGpio2levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints0FieldGpio2levellowMask) != 0
}

const (
	RegisterDormantwakeints0FieldGpio2levelhighShift = 9
	RegisterDormantwakeints0FieldGpio2levelhighMask  = 0x200
)

func (r *RegisterDormantwakeints0Type) GetGpio2levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints0FieldGpio2levelhighMask) != 0
}

const (
	RegisterDormantwakeints0FieldGpio2edgelowShift = 10
	RegisterDormantwakeints0FieldGpio2edgelowMask  = 0x400
)

func (r *RegisterDormantwakeints0Type) GetGpio2edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints0FieldGpio2edgelowMask) != 0
}

const (
	RegisterDormantwakeints0FieldGpio2edgehighShift = 11
	RegisterDormantwakeints0FieldGpio2edgehighMask  = 0x800
)

func (r *RegisterDormantwakeints0Type) GetGpio2edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints0FieldGpio2edgehighMask) != 0
}

const (
	RegisterDormantwakeints0FieldGpio3levellowShift = 12
	RegisterDormantwakeints0FieldGpio3levellowMask  = 0x1000
)

func (r *RegisterDormantwakeints0Type) GetGpio3levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints0FieldGpio3levellowMask) != 0
}

const (
	RegisterDormantwakeints0FieldGpio3levelhighShift = 13
	RegisterDormantwakeints0FieldGpio3levelhighMask  = 0x2000
)

func (r *RegisterDormantwakeints0Type) GetGpio3levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints0FieldGpio3levelhighMask) != 0
}

const (
	RegisterDormantwakeints0FieldGpio3edgelowShift = 14
	RegisterDormantwakeints0FieldGpio3edgelowMask  = 0x4000
)

func (r *RegisterDormantwakeints0Type) GetGpio3edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints0FieldGpio3edgelowMask) != 0
}

const (
	RegisterDormantwakeints0FieldGpio3edgehighShift = 15
	RegisterDormantwakeints0FieldGpio3edgehighMask  = 0x8000
)

func (r *RegisterDormantwakeints0Type) GetGpio3edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints0FieldGpio3edgehighMask) != 0
}

const (
	RegisterDormantwakeints0FieldGpio4levellowShift = 16
	RegisterDormantwakeints0FieldGpio4levellowMask  = 0x10000
)

func (r *RegisterDormantwakeints0Type) GetGpio4levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints0FieldGpio4levellowMask) != 0
}

const (
	RegisterDormantwakeints0FieldGpio4levelhighShift = 17
	RegisterDormantwakeints0FieldGpio4levelhighMask  = 0x20000
)

func (r *RegisterDormantwakeints0Type) GetGpio4levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints0FieldGpio4levelhighMask) != 0
}

const (
	RegisterDormantwakeints0FieldGpio4edgelowShift = 18
	RegisterDormantwakeints0FieldGpio4edgelowMask  = 0x40000
)

func (r *RegisterDormantwakeints0Type) GetGpio4edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints0FieldGpio4edgelowMask) != 0
}

const (
	RegisterDormantwakeints0FieldGpio4edgehighShift = 19
	RegisterDormantwakeints0FieldGpio4edgehighMask  = 0x80000
)

func (r *RegisterDormantwakeints0Type) GetGpio4edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints0FieldGpio4edgehighMask) != 0
}

const (
	RegisterDormantwakeints0FieldGpio5levellowShift = 20
	RegisterDormantwakeints0FieldGpio5levellowMask  = 0x100000
)

func (r *RegisterDormantwakeints0Type) GetGpio5levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints0FieldGpio5levellowMask) != 0
}

const (
	RegisterDormantwakeints0FieldGpio5levelhighShift = 21
	RegisterDormantwakeints0FieldGpio5levelhighMask  = 0x200000
)

func (r *RegisterDormantwakeints0Type) GetGpio5levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints0FieldGpio5levelhighMask) != 0
}

const (
	RegisterDormantwakeints0FieldGpio5edgelowShift = 22
	RegisterDormantwakeints0FieldGpio5edgelowMask  = 0x400000
)

func (r *RegisterDormantwakeints0Type) GetGpio5edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints0FieldGpio5edgelowMask) != 0
}

const (
	RegisterDormantwakeints0FieldGpio5edgehighShift = 23
	RegisterDormantwakeints0FieldGpio5edgehighMask  = 0x800000
)

func (r *RegisterDormantwakeints0Type) GetGpio5edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints0FieldGpio5edgehighMask) != 0
}

const (
	RegisterDormantwakeints0FieldGpio6levellowShift = 24
	RegisterDormantwakeints0FieldGpio6levellowMask  = 0x1000000
)

func (r *RegisterDormantwakeints0Type) GetGpio6levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints0FieldGpio6levellowMask) != 0
}

const (
	RegisterDormantwakeints0FieldGpio6levelhighShift = 25
	RegisterDormantwakeints0FieldGpio6levelhighMask  = 0x2000000
)

func (r *RegisterDormantwakeints0Type) GetGpio6levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints0FieldGpio6levelhighMask) != 0
}

const (
	RegisterDormantwakeints0FieldGpio6edgelowShift = 26
	RegisterDormantwakeints0FieldGpio6edgelowMask  = 0x4000000
)

func (r *RegisterDormantwakeints0Type) GetGpio6edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints0FieldGpio6edgelowMask) != 0
}

const (
	RegisterDormantwakeints0FieldGpio6edgehighShift = 27
	RegisterDormantwakeints0FieldGpio6edgehighMask  = 0x8000000
)

func (r *RegisterDormantwakeints0Type) GetGpio6edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints0FieldGpio6edgehighMask) != 0
}

const (
	RegisterDormantwakeints0FieldGpio7levellowShift = 28
	RegisterDormantwakeints0FieldGpio7levellowMask  = 0x10000000
)

func (r *RegisterDormantwakeints0Type) GetGpio7levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints0FieldGpio7levellowMask) != 0
}

const (
	RegisterDormantwakeints0FieldGpio7levelhighShift = 29
	RegisterDormantwakeints0FieldGpio7levelhighMask  = 0x20000000
)

func (r *RegisterDormantwakeints0Type) GetGpio7levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints0FieldGpio7levelhighMask) != 0
}

const (
	RegisterDormantwakeints0FieldGpio7edgelowShift = 30
	RegisterDormantwakeints0FieldGpio7edgelowMask  = 0x40000000
)

func (r *RegisterDormantwakeints0Type) GetGpio7edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints0FieldGpio7edgelowMask) != 0
}

const (
	RegisterDormantwakeints0FieldGpio7edgehighShift = 31
	RegisterDormantwakeints0FieldGpio7edgehighMask  = 0x80000000
)

func (r *RegisterDormantwakeints0Type) GetGpio7edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints0FieldGpio7edgehighMask) != 0
}

// RegisterDormantwakeints1Type Interrupt status after masking & forcing for dormant_wake
type RegisterDormantwakeints1Type uint32

func (r *RegisterDormantwakeints1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDormantwakeints1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDormantwakeints1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDormantwakeints1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDormantwakeints1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDormantwakeints1FieldGpio8levellowShift = 0
	RegisterDormantwakeints1FieldGpio8levellowMask  = 0x1
)

func (r *RegisterDormantwakeints1Type) GetGpio8levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints1FieldGpio8levellowMask) != 0
}

const (
	RegisterDormantwakeints1FieldGpio8levelhighShift = 1
	RegisterDormantwakeints1FieldGpio8levelhighMask  = 0x2
)

func (r *RegisterDormantwakeints1Type) GetGpio8levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints1FieldGpio8levelhighMask) != 0
}

const (
	RegisterDormantwakeints1FieldGpio8edgelowShift = 2
	RegisterDormantwakeints1FieldGpio8edgelowMask  = 0x4
)

func (r *RegisterDormantwakeints1Type) GetGpio8edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints1FieldGpio8edgelowMask) != 0
}

const (
	RegisterDormantwakeints1FieldGpio8edgehighShift = 3
	RegisterDormantwakeints1FieldGpio8edgehighMask  = 0x8
)

func (r *RegisterDormantwakeints1Type) GetGpio8edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints1FieldGpio8edgehighMask) != 0
}

const (
	RegisterDormantwakeints1FieldGpio9levellowShift = 4
	RegisterDormantwakeints1FieldGpio9levellowMask  = 0x10
)

func (r *RegisterDormantwakeints1Type) GetGpio9levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints1FieldGpio9levellowMask) != 0
}

const (
	RegisterDormantwakeints1FieldGpio9levelhighShift = 5
	RegisterDormantwakeints1FieldGpio9levelhighMask  = 0x20
)

func (r *RegisterDormantwakeints1Type) GetGpio9levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints1FieldGpio9levelhighMask) != 0
}

const (
	RegisterDormantwakeints1FieldGpio9edgelowShift = 6
	RegisterDormantwakeints1FieldGpio9edgelowMask  = 0x40
)

func (r *RegisterDormantwakeints1Type) GetGpio9edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints1FieldGpio9edgelowMask) != 0
}

const (
	RegisterDormantwakeints1FieldGpio9edgehighShift = 7
	RegisterDormantwakeints1FieldGpio9edgehighMask  = 0x80
)

func (r *RegisterDormantwakeints1Type) GetGpio9edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints1FieldGpio9edgehighMask) != 0
}

const (
	RegisterDormantwakeints1FieldGpio10levellowShift = 8
	RegisterDormantwakeints1FieldGpio10levellowMask  = 0x100
)

func (r *RegisterDormantwakeints1Type) GetGpio10levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints1FieldGpio10levellowMask) != 0
}

const (
	RegisterDormantwakeints1FieldGpio10levelhighShift = 9
	RegisterDormantwakeints1FieldGpio10levelhighMask  = 0x200
)

func (r *RegisterDormantwakeints1Type) GetGpio10levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints1FieldGpio10levelhighMask) != 0
}

const (
	RegisterDormantwakeints1FieldGpio10edgelowShift = 10
	RegisterDormantwakeints1FieldGpio10edgelowMask  = 0x400
)

func (r *RegisterDormantwakeints1Type) GetGpio10edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints1FieldGpio10edgelowMask) != 0
}

const (
	RegisterDormantwakeints1FieldGpio10edgehighShift = 11
	RegisterDormantwakeints1FieldGpio10edgehighMask  = 0x800
)

func (r *RegisterDormantwakeints1Type) GetGpio10edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints1FieldGpio10edgehighMask) != 0
}

const (
	RegisterDormantwakeints1FieldGpio11levellowShift = 12
	RegisterDormantwakeints1FieldGpio11levellowMask  = 0x1000
)

func (r *RegisterDormantwakeints1Type) GetGpio11levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints1FieldGpio11levellowMask) != 0
}

const (
	RegisterDormantwakeints1FieldGpio11levelhighShift = 13
	RegisterDormantwakeints1FieldGpio11levelhighMask  = 0x2000
)

func (r *RegisterDormantwakeints1Type) GetGpio11levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints1FieldGpio11levelhighMask) != 0
}

const (
	RegisterDormantwakeints1FieldGpio11edgelowShift = 14
	RegisterDormantwakeints1FieldGpio11edgelowMask  = 0x4000
)

func (r *RegisterDormantwakeints1Type) GetGpio11edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints1FieldGpio11edgelowMask) != 0
}

const (
	RegisterDormantwakeints1FieldGpio11edgehighShift = 15
	RegisterDormantwakeints1FieldGpio11edgehighMask  = 0x8000
)

func (r *RegisterDormantwakeints1Type) GetGpio11edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints1FieldGpio11edgehighMask) != 0
}

const (
	RegisterDormantwakeints1FieldGpio12levellowShift = 16
	RegisterDormantwakeints1FieldGpio12levellowMask  = 0x10000
)

func (r *RegisterDormantwakeints1Type) GetGpio12levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints1FieldGpio12levellowMask) != 0
}

const (
	RegisterDormantwakeints1FieldGpio12levelhighShift = 17
	RegisterDormantwakeints1FieldGpio12levelhighMask  = 0x20000
)

func (r *RegisterDormantwakeints1Type) GetGpio12levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints1FieldGpio12levelhighMask) != 0
}

const (
	RegisterDormantwakeints1FieldGpio12edgelowShift = 18
	RegisterDormantwakeints1FieldGpio12edgelowMask  = 0x40000
)

func (r *RegisterDormantwakeints1Type) GetGpio12edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints1FieldGpio12edgelowMask) != 0
}

const (
	RegisterDormantwakeints1FieldGpio12edgehighShift = 19
	RegisterDormantwakeints1FieldGpio12edgehighMask  = 0x80000
)

func (r *RegisterDormantwakeints1Type) GetGpio12edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints1FieldGpio12edgehighMask) != 0
}

const (
	RegisterDormantwakeints1FieldGpio13levellowShift = 20
	RegisterDormantwakeints1FieldGpio13levellowMask  = 0x100000
)

func (r *RegisterDormantwakeints1Type) GetGpio13levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints1FieldGpio13levellowMask) != 0
}

const (
	RegisterDormantwakeints1FieldGpio13levelhighShift = 21
	RegisterDormantwakeints1FieldGpio13levelhighMask  = 0x200000
)

func (r *RegisterDormantwakeints1Type) GetGpio13levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints1FieldGpio13levelhighMask) != 0
}

const (
	RegisterDormantwakeints1FieldGpio13edgelowShift = 22
	RegisterDormantwakeints1FieldGpio13edgelowMask  = 0x400000
)

func (r *RegisterDormantwakeints1Type) GetGpio13edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints1FieldGpio13edgelowMask) != 0
}

const (
	RegisterDormantwakeints1FieldGpio13edgehighShift = 23
	RegisterDormantwakeints1FieldGpio13edgehighMask  = 0x800000
)

func (r *RegisterDormantwakeints1Type) GetGpio13edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints1FieldGpio13edgehighMask) != 0
}

const (
	RegisterDormantwakeints1FieldGpio14levellowShift = 24
	RegisterDormantwakeints1FieldGpio14levellowMask  = 0x1000000
)

func (r *RegisterDormantwakeints1Type) GetGpio14levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints1FieldGpio14levellowMask) != 0
}

const (
	RegisterDormantwakeints1FieldGpio14levelhighShift = 25
	RegisterDormantwakeints1FieldGpio14levelhighMask  = 0x2000000
)

func (r *RegisterDormantwakeints1Type) GetGpio14levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints1FieldGpio14levelhighMask) != 0
}

const (
	RegisterDormantwakeints1FieldGpio14edgelowShift = 26
	RegisterDormantwakeints1FieldGpio14edgelowMask  = 0x4000000
)

func (r *RegisterDormantwakeints1Type) GetGpio14edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints1FieldGpio14edgelowMask) != 0
}

const (
	RegisterDormantwakeints1FieldGpio14edgehighShift = 27
	RegisterDormantwakeints1FieldGpio14edgehighMask  = 0x8000000
)

func (r *RegisterDormantwakeints1Type) GetGpio14edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints1FieldGpio14edgehighMask) != 0
}

const (
	RegisterDormantwakeints1FieldGpio15levellowShift = 28
	RegisterDormantwakeints1FieldGpio15levellowMask  = 0x10000000
)

func (r *RegisterDormantwakeints1Type) GetGpio15levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints1FieldGpio15levellowMask) != 0
}

const (
	RegisterDormantwakeints1FieldGpio15levelhighShift = 29
	RegisterDormantwakeints1FieldGpio15levelhighMask  = 0x20000000
)

func (r *RegisterDormantwakeints1Type) GetGpio15levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints1FieldGpio15levelhighMask) != 0
}

const (
	RegisterDormantwakeints1FieldGpio15edgelowShift = 30
	RegisterDormantwakeints1FieldGpio15edgelowMask  = 0x40000000
)

func (r *RegisterDormantwakeints1Type) GetGpio15edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints1FieldGpio15edgelowMask) != 0
}

const (
	RegisterDormantwakeints1FieldGpio15edgehighShift = 31
	RegisterDormantwakeints1FieldGpio15edgehighMask  = 0x80000000
)

func (r *RegisterDormantwakeints1Type) GetGpio15edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints1FieldGpio15edgehighMask) != 0
}

// RegisterDormantwakeints2Type Interrupt status after masking & forcing for dormant_wake
type RegisterDormantwakeints2Type uint32

func (r *RegisterDormantwakeints2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDormantwakeints2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDormantwakeints2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDormantwakeints2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDormantwakeints2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDormantwakeints2FieldGpio16levellowShift = 0
	RegisterDormantwakeints2FieldGpio16levellowMask  = 0x1
)

func (r *RegisterDormantwakeints2Type) GetGpio16levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints2FieldGpio16levellowMask) != 0
}

const (
	RegisterDormantwakeints2FieldGpio16levelhighShift = 1
	RegisterDormantwakeints2FieldGpio16levelhighMask  = 0x2
)

func (r *RegisterDormantwakeints2Type) GetGpio16levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints2FieldGpio16levelhighMask) != 0
}

const (
	RegisterDormantwakeints2FieldGpio16edgelowShift = 2
	RegisterDormantwakeints2FieldGpio16edgelowMask  = 0x4
)

func (r *RegisterDormantwakeints2Type) GetGpio16edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints2FieldGpio16edgelowMask) != 0
}

const (
	RegisterDormantwakeints2FieldGpio16edgehighShift = 3
	RegisterDormantwakeints2FieldGpio16edgehighMask  = 0x8
)

func (r *RegisterDormantwakeints2Type) GetGpio16edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints2FieldGpio16edgehighMask) != 0
}

const (
	RegisterDormantwakeints2FieldGpio17levellowShift = 4
	RegisterDormantwakeints2FieldGpio17levellowMask  = 0x10
)

func (r *RegisterDormantwakeints2Type) GetGpio17levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints2FieldGpio17levellowMask) != 0
}

const (
	RegisterDormantwakeints2FieldGpio17levelhighShift = 5
	RegisterDormantwakeints2FieldGpio17levelhighMask  = 0x20
)

func (r *RegisterDormantwakeints2Type) GetGpio17levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints2FieldGpio17levelhighMask) != 0
}

const (
	RegisterDormantwakeints2FieldGpio17edgelowShift = 6
	RegisterDormantwakeints2FieldGpio17edgelowMask  = 0x40
)

func (r *RegisterDormantwakeints2Type) GetGpio17edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints2FieldGpio17edgelowMask) != 0
}

const (
	RegisterDormantwakeints2FieldGpio17edgehighShift = 7
	RegisterDormantwakeints2FieldGpio17edgehighMask  = 0x80
)

func (r *RegisterDormantwakeints2Type) GetGpio17edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints2FieldGpio17edgehighMask) != 0
}

const (
	RegisterDormantwakeints2FieldGpio18levellowShift = 8
	RegisterDormantwakeints2FieldGpio18levellowMask  = 0x100
)

func (r *RegisterDormantwakeints2Type) GetGpio18levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints2FieldGpio18levellowMask) != 0
}

const (
	RegisterDormantwakeints2FieldGpio18levelhighShift = 9
	RegisterDormantwakeints2FieldGpio18levelhighMask  = 0x200
)

func (r *RegisterDormantwakeints2Type) GetGpio18levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints2FieldGpio18levelhighMask) != 0
}

const (
	RegisterDormantwakeints2FieldGpio18edgelowShift = 10
	RegisterDormantwakeints2FieldGpio18edgelowMask  = 0x400
)

func (r *RegisterDormantwakeints2Type) GetGpio18edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints2FieldGpio18edgelowMask) != 0
}

const (
	RegisterDormantwakeints2FieldGpio18edgehighShift = 11
	RegisterDormantwakeints2FieldGpio18edgehighMask  = 0x800
)

func (r *RegisterDormantwakeints2Type) GetGpio18edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints2FieldGpio18edgehighMask) != 0
}

const (
	RegisterDormantwakeints2FieldGpio19levellowShift = 12
	RegisterDormantwakeints2FieldGpio19levellowMask  = 0x1000
)

func (r *RegisterDormantwakeints2Type) GetGpio19levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints2FieldGpio19levellowMask) != 0
}

const (
	RegisterDormantwakeints2FieldGpio19levelhighShift = 13
	RegisterDormantwakeints2FieldGpio19levelhighMask  = 0x2000
)

func (r *RegisterDormantwakeints2Type) GetGpio19levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints2FieldGpio19levelhighMask) != 0
}

const (
	RegisterDormantwakeints2FieldGpio19edgelowShift = 14
	RegisterDormantwakeints2FieldGpio19edgelowMask  = 0x4000
)

func (r *RegisterDormantwakeints2Type) GetGpio19edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints2FieldGpio19edgelowMask) != 0
}

const (
	RegisterDormantwakeints2FieldGpio19edgehighShift = 15
	RegisterDormantwakeints2FieldGpio19edgehighMask  = 0x8000
)

func (r *RegisterDormantwakeints2Type) GetGpio19edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints2FieldGpio19edgehighMask) != 0
}

const (
	RegisterDormantwakeints2FieldGpio20levellowShift = 16
	RegisterDormantwakeints2FieldGpio20levellowMask  = 0x10000
)

func (r *RegisterDormantwakeints2Type) GetGpio20levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints2FieldGpio20levellowMask) != 0
}

const (
	RegisterDormantwakeints2FieldGpio20levelhighShift = 17
	RegisterDormantwakeints2FieldGpio20levelhighMask  = 0x20000
)

func (r *RegisterDormantwakeints2Type) GetGpio20levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints2FieldGpio20levelhighMask) != 0
}

const (
	RegisterDormantwakeints2FieldGpio20edgelowShift = 18
	RegisterDormantwakeints2FieldGpio20edgelowMask  = 0x40000
)

func (r *RegisterDormantwakeints2Type) GetGpio20edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints2FieldGpio20edgelowMask) != 0
}

const (
	RegisterDormantwakeints2FieldGpio20edgehighShift = 19
	RegisterDormantwakeints2FieldGpio20edgehighMask  = 0x80000
)

func (r *RegisterDormantwakeints2Type) GetGpio20edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints2FieldGpio20edgehighMask) != 0
}

const (
	RegisterDormantwakeints2FieldGpio21levellowShift = 20
	RegisterDormantwakeints2FieldGpio21levellowMask  = 0x100000
)

func (r *RegisterDormantwakeints2Type) GetGpio21levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints2FieldGpio21levellowMask) != 0
}

const (
	RegisterDormantwakeints2FieldGpio21levelhighShift = 21
	RegisterDormantwakeints2FieldGpio21levelhighMask  = 0x200000
)

func (r *RegisterDormantwakeints2Type) GetGpio21levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints2FieldGpio21levelhighMask) != 0
}

const (
	RegisterDormantwakeints2FieldGpio21edgelowShift = 22
	RegisterDormantwakeints2FieldGpio21edgelowMask  = 0x400000
)

func (r *RegisterDormantwakeints2Type) GetGpio21edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints2FieldGpio21edgelowMask) != 0
}

const (
	RegisterDormantwakeints2FieldGpio21edgehighShift = 23
	RegisterDormantwakeints2FieldGpio21edgehighMask  = 0x800000
)

func (r *RegisterDormantwakeints2Type) GetGpio21edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints2FieldGpio21edgehighMask) != 0
}

const (
	RegisterDormantwakeints2FieldGpio22levellowShift = 24
	RegisterDormantwakeints2FieldGpio22levellowMask  = 0x1000000
)

func (r *RegisterDormantwakeints2Type) GetGpio22levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints2FieldGpio22levellowMask) != 0
}

const (
	RegisterDormantwakeints2FieldGpio22levelhighShift = 25
	RegisterDormantwakeints2FieldGpio22levelhighMask  = 0x2000000
)

func (r *RegisterDormantwakeints2Type) GetGpio22levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints2FieldGpio22levelhighMask) != 0
}

const (
	RegisterDormantwakeints2FieldGpio22edgelowShift = 26
	RegisterDormantwakeints2FieldGpio22edgelowMask  = 0x4000000
)

func (r *RegisterDormantwakeints2Type) GetGpio22edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints2FieldGpio22edgelowMask) != 0
}

const (
	RegisterDormantwakeints2FieldGpio22edgehighShift = 27
	RegisterDormantwakeints2FieldGpio22edgehighMask  = 0x8000000
)

func (r *RegisterDormantwakeints2Type) GetGpio22edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints2FieldGpio22edgehighMask) != 0
}

const (
	RegisterDormantwakeints2FieldGpio23levellowShift = 28
	RegisterDormantwakeints2FieldGpio23levellowMask  = 0x10000000
)

func (r *RegisterDormantwakeints2Type) GetGpio23levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints2FieldGpio23levellowMask) != 0
}

const (
	RegisterDormantwakeints2FieldGpio23levelhighShift = 29
	RegisterDormantwakeints2FieldGpio23levelhighMask  = 0x20000000
)

func (r *RegisterDormantwakeints2Type) GetGpio23levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints2FieldGpio23levelhighMask) != 0
}

const (
	RegisterDormantwakeints2FieldGpio23edgelowShift = 30
	RegisterDormantwakeints2FieldGpio23edgelowMask  = 0x40000000
)

func (r *RegisterDormantwakeints2Type) GetGpio23edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints2FieldGpio23edgelowMask) != 0
}

const (
	RegisterDormantwakeints2FieldGpio23edgehighShift = 31
	RegisterDormantwakeints2FieldGpio23edgehighMask  = 0x80000000
)

func (r *RegisterDormantwakeints2Type) GetGpio23edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints2FieldGpio23edgehighMask) != 0
}

// RegisterDormantwakeints3Type Interrupt status after masking & forcing for dormant_wake
type RegisterDormantwakeints3Type uint32

func (r *RegisterDormantwakeints3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDormantwakeints3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDormantwakeints3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDormantwakeints3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDormantwakeints3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDormantwakeints3FieldGpio24levellowShift = 0
	RegisterDormantwakeints3FieldGpio24levellowMask  = 0x1
)

func (r *RegisterDormantwakeints3Type) GetGpio24levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints3FieldGpio24levellowMask) != 0
}

const (
	RegisterDormantwakeints3FieldGpio24levelhighShift = 1
	RegisterDormantwakeints3FieldGpio24levelhighMask  = 0x2
)

func (r *RegisterDormantwakeints3Type) GetGpio24levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints3FieldGpio24levelhighMask) != 0
}

const (
	RegisterDormantwakeints3FieldGpio24edgelowShift = 2
	RegisterDormantwakeints3FieldGpio24edgelowMask  = 0x4
)

func (r *RegisterDormantwakeints3Type) GetGpio24edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints3FieldGpio24edgelowMask) != 0
}

const (
	RegisterDormantwakeints3FieldGpio24edgehighShift = 3
	RegisterDormantwakeints3FieldGpio24edgehighMask  = 0x8
)

func (r *RegisterDormantwakeints3Type) GetGpio24edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints3FieldGpio24edgehighMask) != 0
}

const (
	RegisterDormantwakeints3FieldGpio25levellowShift = 4
	RegisterDormantwakeints3FieldGpio25levellowMask  = 0x10
)

func (r *RegisterDormantwakeints3Type) GetGpio25levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints3FieldGpio25levellowMask) != 0
}

const (
	RegisterDormantwakeints3FieldGpio25levelhighShift = 5
	RegisterDormantwakeints3FieldGpio25levelhighMask  = 0x20
)

func (r *RegisterDormantwakeints3Type) GetGpio25levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints3FieldGpio25levelhighMask) != 0
}

const (
	RegisterDormantwakeints3FieldGpio25edgelowShift = 6
	RegisterDormantwakeints3FieldGpio25edgelowMask  = 0x40
)

func (r *RegisterDormantwakeints3Type) GetGpio25edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints3FieldGpio25edgelowMask) != 0
}

const (
	RegisterDormantwakeints3FieldGpio25edgehighShift = 7
	RegisterDormantwakeints3FieldGpio25edgehighMask  = 0x80
)

func (r *RegisterDormantwakeints3Type) GetGpio25edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints3FieldGpio25edgehighMask) != 0
}

const (
	RegisterDormantwakeints3FieldGpio26levellowShift = 8
	RegisterDormantwakeints3FieldGpio26levellowMask  = 0x100
)

func (r *RegisterDormantwakeints3Type) GetGpio26levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints3FieldGpio26levellowMask) != 0
}

const (
	RegisterDormantwakeints3FieldGpio26levelhighShift = 9
	RegisterDormantwakeints3FieldGpio26levelhighMask  = 0x200
)

func (r *RegisterDormantwakeints3Type) GetGpio26levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints3FieldGpio26levelhighMask) != 0
}

const (
	RegisterDormantwakeints3FieldGpio26edgelowShift = 10
	RegisterDormantwakeints3FieldGpio26edgelowMask  = 0x400
)

func (r *RegisterDormantwakeints3Type) GetGpio26edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints3FieldGpio26edgelowMask) != 0
}

const (
	RegisterDormantwakeints3FieldGpio26edgehighShift = 11
	RegisterDormantwakeints3FieldGpio26edgehighMask  = 0x800
)

func (r *RegisterDormantwakeints3Type) GetGpio26edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints3FieldGpio26edgehighMask) != 0
}

const (
	RegisterDormantwakeints3FieldGpio27levellowShift = 12
	RegisterDormantwakeints3FieldGpio27levellowMask  = 0x1000
)

func (r *RegisterDormantwakeints3Type) GetGpio27levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints3FieldGpio27levellowMask) != 0
}

const (
	RegisterDormantwakeints3FieldGpio27levelhighShift = 13
	RegisterDormantwakeints3FieldGpio27levelhighMask  = 0x2000
)

func (r *RegisterDormantwakeints3Type) GetGpio27levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints3FieldGpio27levelhighMask) != 0
}

const (
	RegisterDormantwakeints3FieldGpio27edgelowShift = 14
	RegisterDormantwakeints3FieldGpio27edgelowMask  = 0x4000
)

func (r *RegisterDormantwakeints3Type) GetGpio27edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints3FieldGpio27edgelowMask) != 0
}

const (
	RegisterDormantwakeints3FieldGpio27edgehighShift = 15
	RegisterDormantwakeints3FieldGpio27edgehighMask  = 0x8000
)

func (r *RegisterDormantwakeints3Type) GetGpio27edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints3FieldGpio27edgehighMask) != 0
}

const (
	RegisterDormantwakeints3FieldGpio28levellowShift = 16
	RegisterDormantwakeints3FieldGpio28levellowMask  = 0x10000
)

func (r *RegisterDormantwakeints3Type) GetGpio28levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints3FieldGpio28levellowMask) != 0
}

const (
	RegisterDormantwakeints3FieldGpio28levelhighShift = 17
	RegisterDormantwakeints3FieldGpio28levelhighMask  = 0x20000
)

func (r *RegisterDormantwakeints3Type) GetGpio28levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints3FieldGpio28levelhighMask) != 0
}

const (
	RegisterDormantwakeints3FieldGpio28edgelowShift = 18
	RegisterDormantwakeints3FieldGpio28edgelowMask  = 0x40000
)

func (r *RegisterDormantwakeints3Type) GetGpio28edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints3FieldGpio28edgelowMask) != 0
}

const (
	RegisterDormantwakeints3FieldGpio28edgehighShift = 19
	RegisterDormantwakeints3FieldGpio28edgehighMask  = 0x80000
)

func (r *RegisterDormantwakeints3Type) GetGpio28edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints3FieldGpio28edgehighMask) != 0
}

const (
	RegisterDormantwakeints3FieldGpio29levellowShift = 20
	RegisterDormantwakeints3FieldGpio29levellowMask  = 0x100000
)

func (r *RegisterDormantwakeints3Type) GetGpio29levellow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints3FieldGpio29levellowMask) != 0
}

const (
	RegisterDormantwakeints3FieldGpio29levelhighShift = 21
	RegisterDormantwakeints3FieldGpio29levelhighMask  = 0x200000
)

func (r *RegisterDormantwakeints3Type) GetGpio29levelhigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints3FieldGpio29levelhighMask) != 0
}

const (
	RegisterDormantwakeints3FieldGpio29edgelowShift = 22
	RegisterDormantwakeints3FieldGpio29edgelowMask  = 0x400000
)

func (r *RegisterDormantwakeints3Type) GetGpio29edgelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints3FieldGpio29edgelowMask) != 0
}

const (
	RegisterDormantwakeints3FieldGpio29edgehighShift = 23
	RegisterDormantwakeints3FieldGpio29edgehighMask  = 0x800000
)

func (r *RegisterDormantwakeints3Type) GetGpio29edgehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDormantwakeints3FieldGpio29edgehighMask) != 0
}
