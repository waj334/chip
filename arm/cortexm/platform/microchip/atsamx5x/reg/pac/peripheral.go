//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package pac

import (
	"unsafe"
	"volatile"
)

var (
	Pac = (*_pac)(unsafe.Pointer(uintptr(0x40000000)))
)

type _pac struct {
	Wrctrl     RegisterWrctrlType
	Evctrl     RegisterEvctrlType
	_          [3]byte
	Intenclr   RegisterIntenclrType
	Intenset   RegisterIntensetType
	_          [6]byte
	Intflagahb RegisterIntflagahbType
	Intflaga   RegisterIntflagaType
	Intflagb   RegisterIntflagbType
	Intflagc   RegisterIntflagcType
	Intflagd   RegisterIntflagdType
	_          [16]byte
	Statusa    RegisterStatusaType
	Statusb    RegisterStatusbType
	Statusc    RegisterStatuscType
	Statusd    RegisterStatusdType
}

// RegisterWrctrlType Write control
type RegisterWrctrlType uint32

func (r *RegisterWrctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWrctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWrctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWrctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWrctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWrctrlFieldPeridShift = 0
	RegisterWrctrlFieldPeridMask  = 0xffff
)

// GetPerid Peripheral identifier
func (r *RegisterWrctrlType) GetPerid() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterWrctrlFieldPeridMask) >> RegisterWrctrlFieldPeridShift)
}

// SetPerid Peripheral identifier
func (r *RegisterWrctrlType) SetPerid(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWrctrlFieldPeridMask)|(uint32(value)<<RegisterWrctrlFieldPeridShift))
}

type RegisterWrctrlFieldKeyEnumType uint8

const (
	// RegisterWrctrlFieldKeyEnumOff No action
	RegisterWrctrlFieldKeyEnumOff RegisterWrctrlFieldKeyEnumType = 0x0

	// RegisterWrctrlFieldKeyEnumClr Clear protection
	RegisterWrctrlFieldKeyEnumClr RegisterWrctrlFieldKeyEnumType = 0x1

	// RegisterWrctrlFieldKeyEnumSet Set protection
	RegisterWrctrlFieldKeyEnumSet RegisterWrctrlFieldKeyEnumType = 0x2

	// RegisterWrctrlFieldKeyEnumSetlck Set and lock protection
	RegisterWrctrlFieldKeyEnumSetlck RegisterWrctrlFieldKeyEnumType = 0x3

	RegisterWrctrlFieldKeyShift = 16
	RegisterWrctrlFieldKeyMask  = 0xff0000
)

// GetKey Peripheral access control key
func (r *RegisterWrctrlType) GetKey() RegisterWrctrlFieldKeyEnumType {
	return RegisterWrctrlFieldKeyEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterWrctrlFieldKeyMask) >> RegisterWrctrlFieldKeyShift)
}

// SetKey Peripheral access control key
func (r *RegisterWrctrlType) SetKey(value RegisterWrctrlFieldKeyEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWrctrlFieldKeyMask)|(uint32(value)<<RegisterWrctrlFieldKeyShift))
}

// RegisterEvctrlType Event control
type RegisterEvctrlType uint8

func (r *RegisterEvctrlType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterEvctrlType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterEvctrlType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterEvctrlType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterEvctrlType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterEvctrlFieldErreoShift = 0
	RegisterEvctrlFieldErreoMask  = 0x1
)

// GetErreo Peripheral acess error event output
func (r *RegisterEvctrlType) GetErreo() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEvctrlFieldErreoMask) != 0
}

// SetErreo Peripheral acess error event output
func (r *RegisterEvctrlType) SetErreo(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterEvctrlFieldErreoMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterEvctrlFieldErreoMask)
	}
}

// RegisterIntenclrType Interrupt enable clear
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
	RegisterIntenclrFieldErrShift = 0
	RegisterIntenclrFieldErrMask  = 0x1
)

// GetErr Peripheral access error interrupt disable
func (r *RegisterIntenclrType) GetErr() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldErrMask) != 0
}

// ClearErr Peripheral access error interrupt disable
//
// ClearErr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearErr() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldErrMask)
}

// RegisterIntensetType Interrupt enable set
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
	RegisterIntensetFieldErrShift = 0
	RegisterIntensetFieldErrMask  = 0x1
)

// GetErr Peripheral access error interrupt enable
func (r *RegisterIntensetType) GetErr() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldErrMask) != 0
}

// SetErr Peripheral access error interrupt enable
//
// SetErr sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetErr() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldErrMask)
}

// RegisterIntflagahbType Bridge interrupt flag status
type RegisterIntflagahbType uint32

func (r *RegisterIntflagahbType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntflagahbType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntflagahbType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntflagahbType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntflagahbType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntflagahbFieldFlashShift = 0
	RegisterIntflagahbFieldFlashMask  = 0x1
)

// GetFlash FLASH
func (r *RegisterIntflagahbType) GetFlash() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagahbFieldFlashMask) != 0
}

// ClearFlash FLASH
//
// ClearFlash clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagahbType) ClearFlash() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagahbFieldFlashMask)
}

const (
	RegisterIntflagahbFieldFlashaltShift = 1
	RegisterIntflagahbFieldFlashaltMask  = 0x2
)

// GetFlashalt FLASH_ALT
func (r *RegisterIntflagahbType) GetFlashalt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagahbFieldFlashaltMask) != 0
}

// ClearFlashalt FLASH_ALT
//
// ClearFlashalt clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagahbType) ClearFlashalt() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagahbFieldFlashaltMask)
}

const (
	RegisterIntflagahbFieldSeepromShift = 2
	RegisterIntflagahbFieldSeepromMask  = 0x4
)

// GetSeeprom SEEPROM
func (r *RegisterIntflagahbType) GetSeeprom() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagahbFieldSeepromMask) != 0
}

// ClearSeeprom SEEPROM
//
// ClearSeeprom clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagahbType) ClearSeeprom() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagahbFieldSeepromMask)
}

const (
	RegisterIntflagahbFieldRamcm4sShift = 3
	RegisterIntflagahbFieldRamcm4sMask  = 0x8
)

// GetRamcm4s RAMCM4S
func (r *RegisterIntflagahbType) GetRamcm4s() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagahbFieldRamcm4sMask) != 0
}

// ClearRamcm4s RAMCM4S
//
// ClearRamcm4s clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagahbType) ClearRamcm4s() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagahbFieldRamcm4sMask)
}

const (
	RegisterIntflagahbFieldRampppdsuShift = 4
	RegisterIntflagahbFieldRampppdsuMask  = 0x10
)

// GetRampppdsu RAMPPPDSU
func (r *RegisterIntflagahbType) GetRampppdsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagahbFieldRampppdsuMask) != 0
}

// ClearRampppdsu RAMPPPDSU
//
// ClearRampppdsu clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagahbType) ClearRampppdsu() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagahbFieldRampppdsuMask)
}

const (
	RegisterIntflagahbFieldRamdmawrShift = 5
	RegisterIntflagahbFieldRamdmawrMask  = 0x20
)

// GetRamdmawr RAMDMAWR
func (r *RegisterIntflagahbType) GetRamdmawr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagahbFieldRamdmawrMask) != 0
}

// ClearRamdmawr RAMDMAWR
//
// ClearRamdmawr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagahbType) ClearRamdmawr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagahbFieldRamdmawrMask)
}

const (
	RegisterIntflagahbFieldRamdmacicmShift = 6
	RegisterIntflagahbFieldRamdmacicmMask  = 0x40
)

// GetRamdmacicm RAMDMACICM
func (r *RegisterIntflagahbType) GetRamdmacicm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagahbFieldRamdmacicmMask) != 0
}

// ClearRamdmacicm RAMDMACICM
//
// ClearRamdmacicm clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagahbType) ClearRamdmacicm() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagahbFieldRamdmacicmMask)
}

const (
	RegisterIntflagahbFieldHpb0Shift = 7
	RegisterIntflagahbFieldHpb0Mask  = 0x80
)

// GetHpb0 HPB0
func (r *RegisterIntflagahbType) GetHpb0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagahbFieldHpb0Mask) != 0
}

// ClearHpb0 HPB0
//
// ClearHpb0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagahbType) ClearHpb0() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagahbFieldHpb0Mask)
}

const (
	RegisterIntflagahbFieldHpb1Shift = 8
	RegisterIntflagahbFieldHpb1Mask  = 0x100
)

// GetHpb1 HPB1
func (r *RegisterIntflagahbType) GetHpb1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagahbFieldHpb1Mask) != 0
}

// ClearHpb1 HPB1
//
// ClearHpb1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagahbType) ClearHpb1() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagahbFieldHpb1Mask)
}

const (
	RegisterIntflagahbFieldHpb2Shift = 9
	RegisterIntflagahbFieldHpb2Mask  = 0x200
)

// GetHpb2 HPB2
func (r *RegisterIntflagahbType) GetHpb2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagahbFieldHpb2Mask) != 0
}

// ClearHpb2 HPB2
//
// ClearHpb2 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagahbType) ClearHpb2() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagahbFieldHpb2Mask)
}

const (
	RegisterIntflagahbFieldHpb3Shift = 10
	RegisterIntflagahbFieldHpb3Mask  = 0x400
)

// GetHpb3 HPB3
func (r *RegisterIntflagahbType) GetHpb3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagahbFieldHpb3Mask) != 0
}

// ClearHpb3 HPB3
//
// ClearHpb3 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagahbType) ClearHpb3() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagahbFieldHpb3Mask)
}

const (
	RegisterIntflagahbFieldPukccShift = 11
	RegisterIntflagahbFieldPukccMask  = 0x800
)

// GetPukcc PUKCC
func (r *RegisterIntflagahbType) GetPukcc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagahbFieldPukccMask) != 0
}

// ClearPukcc PUKCC
//
// ClearPukcc clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagahbType) ClearPukcc() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagahbFieldPukccMask)
}

const (
	RegisterIntflagahbFieldSdhc0Shift = 12
	RegisterIntflagahbFieldSdhc0Mask  = 0x1000
)

// GetSdhc0 SDHC0
func (r *RegisterIntflagahbType) GetSdhc0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagahbFieldSdhc0Mask) != 0
}

// ClearSdhc0 SDHC0
//
// ClearSdhc0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagahbType) ClearSdhc0() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagahbFieldSdhc0Mask)
}

const (
	RegisterIntflagahbFieldSdhc1Shift = 13
	RegisterIntflagahbFieldSdhc1Mask  = 0x2000
)

// GetSdhc1 SDHC1
func (r *RegisterIntflagahbType) GetSdhc1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagahbFieldSdhc1Mask) != 0
}

// ClearSdhc1 SDHC1
//
// ClearSdhc1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagahbType) ClearSdhc1() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagahbFieldSdhc1Mask)
}

const (
	RegisterIntflagahbFieldQspiShift = 14
	RegisterIntflagahbFieldQspiMask  = 0x4000
)

// GetQspi QSPI
func (r *RegisterIntflagahbType) GetQspi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagahbFieldQspiMask) != 0
}

// ClearQspi QSPI
//
// ClearQspi clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagahbType) ClearQspi() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagahbFieldQspiMask)
}

const (
	RegisterIntflagahbFieldBkupramShift = 15
	RegisterIntflagahbFieldBkupramMask  = 0x8000
)

// GetBkupram BKUPRAM
func (r *RegisterIntflagahbType) GetBkupram() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagahbFieldBkupramMask) != 0
}

// ClearBkupram BKUPRAM
//
// ClearBkupram clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagahbType) ClearBkupram() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagahbFieldBkupramMask)
}

// RegisterIntflagaType Peripheral interrupt flag status - Bridge A
type RegisterIntflagaType uint32

func (r *RegisterIntflagaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntflagaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntflagaType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntflagaType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntflagaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntflagaFieldPacShift = 0
	RegisterIntflagaFieldPacMask  = 0x1
)

// GetPac PAC
func (r *RegisterIntflagaType) GetPac() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagaFieldPacMask) != 0
}

// ClearPac PAC
//
// ClearPac clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagaType) ClearPac() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagaFieldPacMask)
}

const (
	RegisterIntflagaFieldPmShift = 1
	RegisterIntflagaFieldPmMask  = 0x2
)

// GetPm PM
func (r *RegisterIntflagaType) GetPm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagaFieldPmMask) != 0
}

// ClearPm PM
//
// ClearPm clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagaType) ClearPm() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagaFieldPmMask)
}

const (
	RegisterIntflagaFieldMclkShift = 2
	RegisterIntflagaFieldMclkMask  = 0x4
)

// GetMclk MCLK
func (r *RegisterIntflagaType) GetMclk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagaFieldMclkMask) != 0
}

// ClearMclk MCLK
//
// ClearMclk clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagaType) ClearMclk() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagaFieldMclkMask)
}

const (
	RegisterIntflagaFieldRstcShift = 3
	RegisterIntflagaFieldRstcMask  = 0x8
)

// GetRstc RSTC
func (r *RegisterIntflagaType) GetRstc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagaFieldRstcMask) != 0
}

// ClearRstc RSTC
//
// ClearRstc clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagaType) ClearRstc() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagaFieldRstcMask)
}

const (
	RegisterIntflagaFieldOscctrlShift = 4
	RegisterIntflagaFieldOscctrlMask  = 0x10
)

// GetOscctrl OSCCTRL
func (r *RegisterIntflagaType) GetOscctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagaFieldOscctrlMask) != 0
}

// ClearOscctrl OSCCTRL
//
// ClearOscctrl clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagaType) ClearOscctrl() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagaFieldOscctrlMask)
}

const (
	RegisterIntflagaFieldOsc32kctrlShift = 5
	RegisterIntflagaFieldOsc32kctrlMask  = 0x20
)

// GetOsc32kctrl OSC32KCTRL
func (r *RegisterIntflagaType) GetOsc32kctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagaFieldOsc32kctrlMask) != 0
}

// ClearOsc32kctrl OSC32KCTRL
//
// ClearOsc32kctrl clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagaType) ClearOsc32kctrl() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagaFieldOsc32kctrlMask)
}

const (
	RegisterIntflagaFieldSupcShift = 6
	RegisterIntflagaFieldSupcMask  = 0x40
)

// GetSupc SUPC
func (r *RegisterIntflagaType) GetSupc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagaFieldSupcMask) != 0
}

// ClearSupc SUPC
//
// ClearSupc clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagaType) ClearSupc() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagaFieldSupcMask)
}

const (
	RegisterIntflagaFieldGclkShift = 7
	RegisterIntflagaFieldGclkMask  = 0x80
)

// GetGclk GCLK
func (r *RegisterIntflagaType) GetGclk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagaFieldGclkMask) != 0
}

// ClearGclk GCLK
//
// ClearGclk clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagaType) ClearGclk() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagaFieldGclkMask)
}

const (
	RegisterIntflagaFieldWdtShift = 8
	RegisterIntflagaFieldWdtMask  = 0x100
)

// GetWdt WDT
func (r *RegisterIntflagaType) GetWdt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagaFieldWdtMask) != 0
}

// ClearWdt WDT
//
// ClearWdt clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagaType) ClearWdt() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagaFieldWdtMask)
}

const (
	RegisterIntflagaFieldRtcShift = 9
	RegisterIntflagaFieldRtcMask  = 0x200
)

// GetRtc RTC
func (r *RegisterIntflagaType) GetRtc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagaFieldRtcMask) != 0
}

// ClearRtc RTC
//
// ClearRtc clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagaType) ClearRtc() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagaFieldRtcMask)
}

const (
	RegisterIntflagaFieldEicShift = 10
	RegisterIntflagaFieldEicMask  = 0x400
)

// GetEic EIC
func (r *RegisterIntflagaType) GetEic() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagaFieldEicMask) != 0
}

// ClearEic EIC
//
// ClearEic clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagaType) ClearEic() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagaFieldEicMask)
}

const (
	RegisterIntflagaFieldFreqmShift = 11
	RegisterIntflagaFieldFreqmMask  = 0x800
)

// GetFreqm FREQM
func (r *RegisterIntflagaType) GetFreqm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagaFieldFreqmMask) != 0
}

// ClearFreqm FREQM
//
// ClearFreqm clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagaType) ClearFreqm() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagaFieldFreqmMask)
}

const (
	RegisterIntflagaFieldSercom0Shift = 12
	RegisterIntflagaFieldSercom0Mask  = 0x1000
)

// GetSercom0 SERCOM0
func (r *RegisterIntflagaType) GetSercom0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagaFieldSercom0Mask) != 0
}

// ClearSercom0 SERCOM0
//
// ClearSercom0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagaType) ClearSercom0() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagaFieldSercom0Mask)
}

const (
	RegisterIntflagaFieldSercom1Shift = 13
	RegisterIntflagaFieldSercom1Mask  = 0x2000
)

// GetSercom1 SERCOM1
func (r *RegisterIntflagaType) GetSercom1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagaFieldSercom1Mask) != 0
}

// ClearSercom1 SERCOM1
//
// ClearSercom1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagaType) ClearSercom1() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagaFieldSercom1Mask)
}

const (
	RegisterIntflagaFieldTc0Shift = 14
	RegisterIntflagaFieldTc0Mask  = 0x4000
)

// GetTc0 TC0
func (r *RegisterIntflagaType) GetTc0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagaFieldTc0Mask) != 0
}

// ClearTc0 TC0
//
// ClearTc0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagaType) ClearTc0() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagaFieldTc0Mask)
}

const (
	RegisterIntflagaFieldTc1Shift = 15
	RegisterIntflagaFieldTc1Mask  = 0x8000
)

// GetTc1 TC1
func (r *RegisterIntflagaType) GetTc1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagaFieldTc1Mask) != 0
}

// ClearTc1 TC1
//
// ClearTc1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagaType) ClearTc1() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagaFieldTc1Mask)
}

// RegisterIntflagbType Peripheral interrupt flag status - Bridge B
type RegisterIntflagbType uint32

func (r *RegisterIntflagbType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntflagbType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntflagbType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntflagbType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntflagbType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntflagbFieldUsbShift = 0
	RegisterIntflagbFieldUsbMask  = 0x1
)

// GetUsb USB
func (r *RegisterIntflagbType) GetUsb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagbFieldUsbMask) != 0
}

// ClearUsb USB
//
// ClearUsb clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagbType) ClearUsb() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagbFieldUsbMask)
}

const (
	RegisterIntflagbFieldDsuShift = 1
	RegisterIntflagbFieldDsuMask  = 0x2
)

// GetDsu DSU
func (r *RegisterIntflagbType) GetDsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagbFieldDsuMask) != 0
}

// ClearDsu DSU
//
// ClearDsu clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagbType) ClearDsu() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagbFieldDsuMask)
}

const (
	RegisterIntflagbFieldNvmctrlShift = 2
	RegisterIntflagbFieldNvmctrlMask  = 0x4
)

// GetNvmctrl NVMCTRL
func (r *RegisterIntflagbType) GetNvmctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagbFieldNvmctrlMask) != 0
}

// ClearNvmctrl NVMCTRL
//
// ClearNvmctrl clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagbType) ClearNvmctrl() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagbFieldNvmctrlMask)
}

const (
	RegisterIntflagbFieldCmccShift = 3
	RegisterIntflagbFieldCmccMask  = 0x8
)

// GetCmcc CMCC
func (r *RegisterIntflagbType) GetCmcc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagbFieldCmccMask) != 0
}

// ClearCmcc CMCC
//
// ClearCmcc clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagbType) ClearCmcc() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagbFieldCmccMask)
}

const (
	RegisterIntflagbFieldPortShift = 4
	RegisterIntflagbFieldPortMask  = 0x10
)

// GetPort PORT
func (r *RegisterIntflagbType) GetPort() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagbFieldPortMask) != 0
}

// ClearPort PORT
//
// ClearPort clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagbType) ClearPort() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagbFieldPortMask)
}

const (
	RegisterIntflagbFieldDmacShift = 5
	RegisterIntflagbFieldDmacMask  = 0x20
)

// GetDmac DMAC
func (r *RegisterIntflagbType) GetDmac() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagbFieldDmacMask) != 0
}

// ClearDmac DMAC
//
// ClearDmac clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagbType) ClearDmac() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagbFieldDmacMask)
}

const (
	RegisterIntflagbFieldHmatrixShift = 6
	RegisterIntflagbFieldHmatrixMask  = 0x40
)

// GetHmatrix HMATRIX
func (r *RegisterIntflagbType) GetHmatrix() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagbFieldHmatrixMask) != 0
}

// ClearHmatrix HMATRIX
//
// ClearHmatrix clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagbType) ClearHmatrix() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagbFieldHmatrixMask)
}

const (
	RegisterIntflagbFieldEvsysShift = 7
	RegisterIntflagbFieldEvsysMask  = 0x80
)

// GetEvsys EVSYS
func (r *RegisterIntflagbType) GetEvsys() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagbFieldEvsysMask) != 0
}

// ClearEvsys EVSYS
//
// ClearEvsys clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagbType) ClearEvsys() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagbFieldEvsysMask)
}

const (
	RegisterIntflagbFieldSercom2Shift = 9
	RegisterIntflagbFieldSercom2Mask  = 0x200
)

// GetSercom2 SERCOM2
func (r *RegisterIntflagbType) GetSercom2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagbFieldSercom2Mask) != 0
}

// ClearSercom2 SERCOM2
//
// ClearSercom2 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagbType) ClearSercom2() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagbFieldSercom2Mask)
}

const (
	RegisterIntflagbFieldSercom3Shift = 10
	RegisterIntflagbFieldSercom3Mask  = 0x400
)

// GetSercom3 SERCOM3
func (r *RegisterIntflagbType) GetSercom3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagbFieldSercom3Mask) != 0
}

// ClearSercom3 SERCOM3
//
// ClearSercom3 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagbType) ClearSercom3() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagbFieldSercom3Mask)
}

const (
	RegisterIntflagbFieldTcc0Shift = 11
	RegisterIntflagbFieldTcc0Mask  = 0x800
)

// GetTcc0 TCC0
func (r *RegisterIntflagbType) GetTcc0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagbFieldTcc0Mask) != 0
}

// ClearTcc0 TCC0
//
// ClearTcc0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagbType) ClearTcc0() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagbFieldTcc0Mask)
}

const (
	RegisterIntflagbFieldTcc1Shift = 12
	RegisterIntflagbFieldTcc1Mask  = 0x1000
)

// GetTcc1 TCC1
func (r *RegisterIntflagbType) GetTcc1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagbFieldTcc1Mask) != 0
}

// ClearTcc1 TCC1
//
// ClearTcc1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagbType) ClearTcc1() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagbFieldTcc1Mask)
}

const (
	RegisterIntflagbFieldTc2Shift = 13
	RegisterIntflagbFieldTc2Mask  = 0x2000
)

// GetTc2 TC2
func (r *RegisterIntflagbType) GetTc2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagbFieldTc2Mask) != 0
}

// ClearTc2 TC2
//
// ClearTc2 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagbType) ClearTc2() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagbFieldTc2Mask)
}

const (
	RegisterIntflagbFieldTc3Shift = 14
	RegisterIntflagbFieldTc3Mask  = 0x4000
)

// GetTc3 TC3
func (r *RegisterIntflagbType) GetTc3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagbFieldTc3Mask) != 0
}

// ClearTc3 TC3
//
// ClearTc3 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagbType) ClearTc3() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagbFieldTc3Mask)
}

const (
	RegisterIntflagbFieldRameccShift = 16
	RegisterIntflagbFieldRameccMask  = 0x10000
)

// GetRamecc RAMECC
func (r *RegisterIntflagbType) GetRamecc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagbFieldRameccMask) != 0
}

// ClearRamecc RAMECC
//
// ClearRamecc clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagbType) ClearRamecc() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagbFieldRameccMask)
}

// RegisterIntflagcType Peripheral interrupt flag status - Bridge C
type RegisterIntflagcType uint32

func (r *RegisterIntflagcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntflagcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntflagcType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntflagcType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntflagcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntflagcFieldCan0Shift = 0
	RegisterIntflagcFieldCan0Mask  = 0x1
)

// GetCan0 CAN0
func (r *RegisterIntflagcType) GetCan0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagcFieldCan0Mask) != 0
}

// ClearCan0 CAN0
//
// ClearCan0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagcType) ClearCan0() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagcFieldCan0Mask)
}

const (
	RegisterIntflagcFieldCan1Shift = 1
	RegisterIntflagcFieldCan1Mask  = 0x2
)

// GetCan1 CAN1
func (r *RegisterIntflagcType) GetCan1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagcFieldCan1Mask) != 0
}

// ClearCan1 CAN1
//
// ClearCan1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagcType) ClearCan1() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagcFieldCan1Mask)
}

const (
	RegisterIntflagcFieldGmacShift = 2
	RegisterIntflagcFieldGmacMask  = 0x4
)

// GetGmac GMAC
func (r *RegisterIntflagcType) GetGmac() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagcFieldGmacMask) != 0
}

// ClearGmac GMAC
//
// ClearGmac clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagcType) ClearGmac() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagcFieldGmacMask)
}

const (
	RegisterIntflagcFieldTcc2Shift = 3
	RegisterIntflagcFieldTcc2Mask  = 0x8
)

// GetTcc2 TCC2
func (r *RegisterIntflagcType) GetTcc2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagcFieldTcc2Mask) != 0
}

// ClearTcc2 TCC2
//
// ClearTcc2 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagcType) ClearTcc2() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagcFieldTcc2Mask)
}

const (
	RegisterIntflagcFieldTcc3Shift = 4
	RegisterIntflagcFieldTcc3Mask  = 0x10
)

// GetTcc3 TCC3
func (r *RegisterIntflagcType) GetTcc3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagcFieldTcc3Mask) != 0
}

// ClearTcc3 TCC3
//
// ClearTcc3 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagcType) ClearTcc3() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagcFieldTcc3Mask)
}

const (
	RegisterIntflagcFieldTc4Shift = 5
	RegisterIntflagcFieldTc4Mask  = 0x20
)

// GetTc4 TC4
func (r *RegisterIntflagcType) GetTc4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagcFieldTc4Mask) != 0
}

// ClearTc4 TC4
//
// ClearTc4 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagcType) ClearTc4() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagcFieldTc4Mask)
}

const (
	RegisterIntflagcFieldTc5Shift = 6
	RegisterIntflagcFieldTc5Mask  = 0x40
)

// GetTc5 TC5
func (r *RegisterIntflagcType) GetTc5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagcFieldTc5Mask) != 0
}

// ClearTc5 TC5
//
// ClearTc5 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagcType) ClearTc5() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagcFieldTc5Mask)
}

const (
	RegisterIntflagcFieldPdecShift = 7
	RegisterIntflagcFieldPdecMask  = 0x80
)

// GetPdec PDEC
func (r *RegisterIntflagcType) GetPdec() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagcFieldPdecMask) != 0
}

// ClearPdec PDEC
//
// ClearPdec clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagcType) ClearPdec() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagcFieldPdecMask)
}

const (
	RegisterIntflagcFieldAcShift = 8
	RegisterIntflagcFieldAcMask  = 0x100
)

// GetAc AC
func (r *RegisterIntflagcType) GetAc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagcFieldAcMask) != 0
}

// ClearAc AC
//
// ClearAc clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagcType) ClearAc() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagcFieldAcMask)
}

const (
	RegisterIntflagcFieldAesShift = 9
	RegisterIntflagcFieldAesMask  = 0x200
)

// GetAes AES
func (r *RegisterIntflagcType) GetAes() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagcFieldAesMask) != 0
}

// ClearAes AES
//
// ClearAes clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagcType) ClearAes() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagcFieldAesMask)
}

const (
	RegisterIntflagcFieldTrngShift = 10
	RegisterIntflagcFieldTrngMask  = 0x400
)

// GetTrng TRNG
func (r *RegisterIntflagcType) GetTrng() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagcFieldTrngMask) != 0
}

// ClearTrng TRNG
//
// ClearTrng clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagcType) ClearTrng() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagcFieldTrngMask)
}

const (
	RegisterIntflagcFieldIcmShift = 11
	RegisterIntflagcFieldIcmMask  = 0x800
)

// GetIcm ICM
func (r *RegisterIntflagcType) GetIcm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagcFieldIcmMask) != 0
}

// ClearIcm ICM
//
// ClearIcm clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagcType) ClearIcm() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagcFieldIcmMask)
}

const (
	RegisterIntflagcFieldPukccShift = 12
	RegisterIntflagcFieldPukccMask  = 0x1000
)

// GetPukcc PUKCC
func (r *RegisterIntflagcType) GetPukcc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagcFieldPukccMask) != 0
}

// ClearPukcc PUKCC
//
// ClearPukcc clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagcType) ClearPukcc() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagcFieldPukccMask)
}

const (
	RegisterIntflagcFieldQspiShift = 13
	RegisterIntflagcFieldQspiMask  = 0x2000
)

// GetQspi QSPI
func (r *RegisterIntflagcType) GetQspi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagcFieldQspiMask) != 0
}

// ClearQspi QSPI
//
// ClearQspi clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagcType) ClearQspi() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagcFieldQspiMask)
}

const (
	RegisterIntflagcFieldCclShift = 14
	RegisterIntflagcFieldCclMask  = 0x4000
)

// GetCcl CCL
func (r *RegisterIntflagcType) GetCcl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagcFieldCclMask) != 0
}

// ClearCcl CCL
//
// ClearCcl clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagcType) ClearCcl() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagcFieldCclMask)
}

// RegisterIntflagdType Peripheral interrupt flag status - Bridge D
type RegisterIntflagdType uint32

func (r *RegisterIntflagdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntflagdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntflagdType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntflagdType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntflagdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntflagdFieldSercom4Shift = 0
	RegisterIntflagdFieldSercom4Mask  = 0x1
)

// GetSercom4 SERCOM4
func (r *RegisterIntflagdType) GetSercom4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagdFieldSercom4Mask) != 0
}

// ClearSercom4 SERCOM4
//
// ClearSercom4 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagdType) ClearSercom4() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagdFieldSercom4Mask)
}

const (
	RegisterIntflagdFieldSercom5Shift = 1
	RegisterIntflagdFieldSercom5Mask  = 0x2
)

// GetSercom5 SERCOM5
func (r *RegisterIntflagdType) GetSercom5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagdFieldSercom5Mask) != 0
}

// ClearSercom5 SERCOM5
//
// ClearSercom5 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagdType) ClearSercom5() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagdFieldSercom5Mask)
}

const (
	RegisterIntflagdFieldSercom6Shift = 2
	RegisterIntflagdFieldSercom6Mask  = 0x4
)

// GetSercom6 SERCOM6
func (r *RegisterIntflagdType) GetSercom6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagdFieldSercom6Mask) != 0
}

// ClearSercom6 SERCOM6
//
// ClearSercom6 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagdType) ClearSercom6() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagdFieldSercom6Mask)
}

const (
	RegisterIntflagdFieldSercom7Shift = 3
	RegisterIntflagdFieldSercom7Mask  = 0x8
)

// GetSercom7 SERCOM7
func (r *RegisterIntflagdType) GetSercom7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagdFieldSercom7Mask) != 0
}

// ClearSercom7 SERCOM7
//
// ClearSercom7 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagdType) ClearSercom7() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagdFieldSercom7Mask)
}

const (
	RegisterIntflagdFieldTcc4Shift = 4
	RegisterIntflagdFieldTcc4Mask  = 0x10
)

// GetTcc4 TCC4
func (r *RegisterIntflagdType) GetTcc4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagdFieldTcc4Mask) != 0
}

// ClearTcc4 TCC4
//
// ClearTcc4 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagdType) ClearTcc4() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagdFieldTcc4Mask)
}

const (
	RegisterIntflagdFieldTc6Shift = 5
	RegisterIntflagdFieldTc6Mask  = 0x20
)

// GetTc6 TC6
func (r *RegisterIntflagdType) GetTc6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagdFieldTc6Mask) != 0
}

// ClearTc6 TC6
//
// ClearTc6 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagdType) ClearTc6() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagdFieldTc6Mask)
}

const (
	RegisterIntflagdFieldTc7Shift = 6
	RegisterIntflagdFieldTc7Mask  = 0x40
)

// GetTc7 TC7
func (r *RegisterIntflagdType) GetTc7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagdFieldTc7Mask) != 0
}

// ClearTc7 TC7
//
// ClearTc7 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagdType) ClearTc7() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagdFieldTc7Mask)
}

const (
	RegisterIntflagdFieldAdc0Shift = 7
	RegisterIntflagdFieldAdc0Mask  = 0x80
)

// GetAdc0 ADC0
func (r *RegisterIntflagdType) GetAdc0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagdFieldAdc0Mask) != 0
}

// ClearAdc0 ADC0
//
// ClearAdc0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagdType) ClearAdc0() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagdFieldAdc0Mask)
}

const (
	RegisterIntflagdFieldAdc1Shift = 8
	RegisterIntflagdFieldAdc1Mask  = 0x100
)

// GetAdc1 ADC1
func (r *RegisterIntflagdType) GetAdc1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagdFieldAdc1Mask) != 0
}

// ClearAdc1 ADC1
//
// ClearAdc1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagdType) ClearAdc1() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagdFieldAdc1Mask)
}

const (
	RegisterIntflagdFieldDacShift = 9
	RegisterIntflagdFieldDacMask  = 0x200
)

// GetDac DAC
func (r *RegisterIntflagdType) GetDac() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagdFieldDacMask) != 0
}

// ClearDac DAC
//
// ClearDac clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagdType) ClearDac() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagdFieldDacMask)
}

const (
	RegisterIntflagdFieldI2sShift = 10
	RegisterIntflagdFieldI2sMask  = 0x400
)

// GetI2s I2S
func (r *RegisterIntflagdType) GetI2s() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagdFieldI2sMask) != 0
}

// ClearI2s I2S
//
// ClearI2s clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagdType) ClearI2s() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagdFieldI2sMask)
}

const (
	RegisterIntflagdFieldPccShift = 11
	RegisterIntflagdFieldPccMask  = 0x800
)

// GetPcc PCC
func (r *RegisterIntflagdType) GetPcc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagdFieldPccMask) != 0
}

// ClearPcc PCC
//
// ClearPcc clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagdType) ClearPcc() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagdFieldPccMask)
}

// RegisterStatusaType Peripheral write protection status - Bridge A
type RegisterStatusaType uint32

func (r *RegisterStatusaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStatusaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStatusaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStatusaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStatusaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStatusaFieldPacShift = 0
	RegisterStatusaFieldPacMask  = 0x1
)

// GetPac PAC APB Protect Enable
func (r *RegisterStatusaType) GetPac() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusaFieldPacMask) != 0
}

const (
	RegisterStatusaFieldPmShift = 1
	RegisterStatusaFieldPmMask  = 0x2
)

// GetPm PM APB Protect Enable
func (r *RegisterStatusaType) GetPm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusaFieldPmMask) != 0
}

const (
	RegisterStatusaFieldMclkShift = 2
	RegisterStatusaFieldMclkMask  = 0x4
)

// GetMclk MCLK APB Protect Enable
func (r *RegisterStatusaType) GetMclk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusaFieldMclkMask) != 0
}

const (
	RegisterStatusaFieldRstcShift = 3
	RegisterStatusaFieldRstcMask  = 0x8
)

// GetRstc RSTC APB Protect Enable
func (r *RegisterStatusaType) GetRstc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusaFieldRstcMask) != 0
}

const (
	RegisterStatusaFieldOscctrlShift = 4
	RegisterStatusaFieldOscctrlMask  = 0x10
)

// GetOscctrl OSCCTRL APB Protect Enable
func (r *RegisterStatusaType) GetOscctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusaFieldOscctrlMask) != 0
}

const (
	RegisterStatusaFieldOsc32kctrlShift = 5
	RegisterStatusaFieldOsc32kctrlMask  = 0x20
)

// GetOsc32kctrl OSC32KCTRL APB Protect Enable
func (r *RegisterStatusaType) GetOsc32kctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusaFieldOsc32kctrlMask) != 0
}

const (
	RegisterStatusaFieldSupcShift = 6
	RegisterStatusaFieldSupcMask  = 0x40
)

// GetSupc SUPC APB Protect Enable
func (r *RegisterStatusaType) GetSupc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusaFieldSupcMask) != 0
}

const (
	RegisterStatusaFieldGclkShift = 7
	RegisterStatusaFieldGclkMask  = 0x80
)

// GetGclk GCLK APB Protect Enable
func (r *RegisterStatusaType) GetGclk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusaFieldGclkMask) != 0
}

const (
	RegisterStatusaFieldWdtShift = 8
	RegisterStatusaFieldWdtMask  = 0x100
)

// GetWdt WDT APB Protect Enable
func (r *RegisterStatusaType) GetWdt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusaFieldWdtMask) != 0
}

const (
	RegisterStatusaFieldRtcShift = 9
	RegisterStatusaFieldRtcMask  = 0x200
)

// GetRtc RTC APB Protect Enable
func (r *RegisterStatusaType) GetRtc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusaFieldRtcMask) != 0
}

const (
	RegisterStatusaFieldEicShift = 10
	RegisterStatusaFieldEicMask  = 0x400
)

// GetEic EIC APB Protect Enable
func (r *RegisterStatusaType) GetEic() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusaFieldEicMask) != 0
}

const (
	RegisterStatusaFieldFreqmShift = 11
	RegisterStatusaFieldFreqmMask  = 0x800
)

// GetFreqm FREQM APB Protect Enable
func (r *RegisterStatusaType) GetFreqm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusaFieldFreqmMask) != 0
}

const (
	RegisterStatusaFieldSercom0Shift = 12
	RegisterStatusaFieldSercom0Mask  = 0x1000
)

// GetSercom0 SERCOM0 APB Protect Enable
func (r *RegisterStatusaType) GetSercom0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusaFieldSercom0Mask) != 0
}

const (
	RegisterStatusaFieldSercom1Shift = 13
	RegisterStatusaFieldSercom1Mask  = 0x2000
)

// GetSercom1 SERCOM1 APB Protect Enable
func (r *RegisterStatusaType) GetSercom1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusaFieldSercom1Mask) != 0
}

const (
	RegisterStatusaFieldTc0Shift = 14
	RegisterStatusaFieldTc0Mask  = 0x4000
)

// GetTc0 TC0 APB Protect Enable
func (r *RegisterStatusaType) GetTc0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusaFieldTc0Mask) != 0
}

const (
	RegisterStatusaFieldTc1Shift = 15
	RegisterStatusaFieldTc1Mask  = 0x8000
)

// GetTc1 TC1 APB Protect Enable
func (r *RegisterStatusaType) GetTc1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusaFieldTc1Mask) != 0
}

// RegisterStatusbType Peripheral write protection status - Bridge B
type RegisterStatusbType uint32

func (r *RegisterStatusbType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStatusbType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStatusbType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStatusbType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStatusbType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStatusbFieldUsbShift = 0
	RegisterStatusbFieldUsbMask  = 0x1
)

// GetUsb USB APB Protect Enable
func (r *RegisterStatusbType) GetUsb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusbFieldUsbMask) != 0
}

const (
	RegisterStatusbFieldDsuShift = 1
	RegisterStatusbFieldDsuMask  = 0x2
)

// GetDsu DSU APB Protect Enable
func (r *RegisterStatusbType) GetDsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusbFieldDsuMask) != 0
}

const (
	RegisterStatusbFieldNvmctrlShift = 2
	RegisterStatusbFieldNvmctrlMask  = 0x4
)

// GetNvmctrl NVMCTRL APB Protect Enable
func (r *RegisterStatusbType) GetNvmctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusbFieldNvmctrlMask) != 0
}

const (
	RegisterStatusbFieldCmccShift = 3
	RegisterStatusbFieldCmccMask  = 0x8
)

// GetCmcc CMCC APB Protect Enable
func (r *RegisterStatusbType) GetCmcc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusbFieldCmccMask) != 0
}

const (
	RegisterStatusbFieldPortShift = 4
	RegisterStatusbFieldPortMask  = 0x10
)

// GetPort PORT APB Protect Enable
func (r *RegisterStatusbType) GetPort() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusbFieldPortMask) != 0
}

const (
	RegisterStatusbFieldDmacShift = 5
	RegisterStatusbFieldDmacMask  = 0x20
)

// GetDmac DMAC APB Protect Enable
func (r *RegisterStatusbType) GetDmac() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusbFieldDmacMask) != 0
}

const (
	RegisterStatusbFieldHmatrixShift = 6
	RegisterStatusbFieldHmatrixMask  = 0x40
)

// GetHmatrix HMATRIX APB Protect Enable
func (r *RegisterStatusbType) GetHmatrix() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusbFieldHmatrixMask) != 0
}

const (
	RegisterStatusbFieldEvsysShift = 7
	RegisterStatusbFieldEvsysMask  = 0x80
)

// GetEvsys EVSYS APB Protect Enable
func (r *RegisterStatusbType) GetEvsys() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusbFieldEvsysMask) != 0
}

const (
	RegisterStatusbFieldSercom2Shift = 9
	RegisterStatusbFieldSercom2Mask  = 0x200
)

// GetSercom2 SERCOM2 APB Protect Enable
func (r *RegisterStatusbType) GetSercom2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusbFieldSercom2Mask) != 0
}

const (
	RegisterStatusbFieldSercom3Shift = 10
	RegisterStatusbFieldSercom3Mask  = 0x400
)

// GetSercom3 SERCOM3 APB Protect Enable
func (r *RegisterStatusbType) GetSercom3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusbFieldSercom3Mask) != 0
}

const (
	RegisterStatusbFieldTcc0Shift = 11
	RegisterStatusbFieldTcc0Mask  = 0x800
)

// GetTcc0 TCC0 APB Protect Enable
func (r *RegisterStatusbType) GetTcc0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusbFieldTcc0Mask) != 0
}

const (
	RegisterStatusbFieldTcc1Shift = 12
	RegisterStatusbFieldTcc1Mask  = 0x1000
)

// GetTcc1 TCC1 APB Protect Enable
func (r *RegisterStatusbType) GetTcc1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusbFieldTcc1Mask) != 0
}

const (
	RegisterStatusbFieldTc2Shift = 13
	RegisterStatusbFieldTc2Mask  = 0x2000
)

// GetTc2 TC2 APB Protect Enable
func (r *RegisterStatusbType) GetTc2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusbFieldTc2Mask) != 0
}

const (
	RegisterStatusbFieldTc3Shift = 14
	RegisterStatusbFieldTc3Mask  = 0x4000
)

// GetTc3 TC3 APB Protect Enable
func (r *RegisterStatusbType) GetTc3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusbFieldTc3Mask) != 0
}

const (
	RegisterStatusbFieldRameccShift = 16
	RegisterStatusbFieldRameccMask  = 0x10000
)

// GetRamecc RAMECC APB Protect Enable
func (r *RegisterStatusbType) GetRamecc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusbFieldRameccMask) != 0
}

// RegisterStatuscType Peripheral write protection status - Bridge C
type RegisterStatuscType uint32

func (r *RegisterStatuscType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStatuscType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStatuscType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStatuscType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStatuscType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStatuscFieldCan0Shift = 0
	RegisterStatuscFieldCan0Mask  = 0x1
)

// GetCan0 CAN0 APB Protect Enable
func (r *RegisterStatuscType) GetCan0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatuscFieldCan0Mask) != 0
}

const (
	RegisterStatuscFieldCan1Shift = 1
	RegisterStatuscFieldCan1Mask  = 0x2
)

// GetCan1 CAN1 APB Protect Enable
func (r *RegisterStatuscType) GetCan1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatuscFieldCan1Mask) != 0
}

const (
	RegisterStatuscFieldGmacShift = 2
	RegisterStatuscFieldGmacMask  = 0x4
)

// GetGmac GMAC APB Protect Enable
func (r *RegisterStatuscType) GetGmac() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatuscFieldGmacMask) != 0
}

const (
	RegisterStatuscFieldTcc2Shift = 3
	RegisterStatuscFieldTcc2Mask  = 0x8
)

// GetTcc2 TCC2 APB Protect Enable
func (r *RegisterStatuscType) GetTcc2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatuscFieldTcc2Mask) != 0
}

const (
	RegisterStatuscFieldTcc3Shift = 4
	RegisterStatuscFieldTcc3Mask  = 0x10
)

// GetTcc3 TCC3 APB Protect Enable
func (r *RegisterStatuscType) GetTcc3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatuscFieldTcc3Mask) != 0
}

const (
	RegisterStatuscFieldTc4Shift = 5
	RegisterStatuscFieldTc4Mask  = 0x20
)

// GetTc4 TC4 APB Protect Enable
func (r *RegisterStatuscType) GetTc4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatuscFieldTc4Mask) != 0
}

const (
	RegisterStatuscFieldTc5Shift = 6
	RegisterStatuscFieldTc5Mask  = 0x40
)

// GetTc5 TC5 APB Protect Enable
func (r *RegisterStatuscType) GetTc5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatuscFieldTc5Mask) != 0
}

const (
	RegisterStatuscFieldPdecShift = 7
	RegisterStatuscFieldPdecMask  = 0x80
)

// GetPdec PDEC APB Protect Enable
func (r *RegisterStatuscType) GetPdec() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatuscFieldPdecMask) != 0
}

const (
	RegisterStatuscFieldAcShift = 8
	RegisterStatuscFieldAcMask  = 0x100
)

// GetAc AC APB Protect Enable
func (r *RegisterStatuscType) GetAc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatuscFieldAcMask) != 0
}

const (
	RegisterStatuscFieldAesShift = 9
	RegisterStatuscFieldAesMask  = 0x200
)

// GetAes AES APB Protect Enable
func (r *RegisterStatuscType) GetAes() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatuscFieldAesMask) != 0
}

const (
	RegisterStatuscFieldTrngShift = 10
	RegisterStatuscFieldTrngMask  = 0x400
)

// GetTrng TRNG APB Protect Enable
func (r *RegisterStatuscType) GetTrng() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatuscFieldTrngMask) != 0
}

const (
	RegisterStatuscFieldIcmShift = 11
	RegisterStatuscFieldIcmMask  = 0x800
)

// GetIcm ICM APB Protect Enable
func (r *RegisterStatuscType) GetIcm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatuscFieldIcmMask) != 0
}

const (
	RegisterStatuscFieldPukccShift = 12
	RegisterStatuscFieldPukccMask  = 0x1000
)

// GetPukcc PUKCC APB Protect Enable
func (r *RegisterStatuscType) GetPukcc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatuscFieldPukccMask) != 0
}

const (
	RegisterStatuscFieldQspiShift = 13
	RegisterStatuscFieldQspiMask  = 0x2000
)

// GetQspi QSPI APB Protect Enable
func (r *RegisterStatuscType) GetQspi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatuscFieldQspiMask) != 0
}

const (
	RegisterStatuscFieldCclShift = 14
	RegisterStatuscFieldCclMask  = 0x4000
)

// GetCcl CCL APB Protect Enable
func (r *RegisterStatuscType) GetCcl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatuscFieldCclMask) != 0
}

// RegisterStatusdType Peripheral write protection status - Bridge D
type RegisterStatusdType uint32

func (r *RegisterStatusdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStatusdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStatusdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStatusdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStatusdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStatusdFieldSercom4Shift = 0
	RegisterStatusdFieldSercom4Mask  = 0x1
)

// GetSercom4 SERCOM4 APB Protect Enable
func (r *RegisterStatusdType) GetSercom4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusdFieldSercom4Mask) != 0
}

const (
	RegisterStatusdFieldSercom5Shift = 1
	RegisterStatusdFieldSercom5Mask  = 0x2
)

// GetSercom5 SERCOM5 APB Protect Enable
func (r *RegisterStatusdType) GetSercom5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusdFieldSercom5Mask) != 0
}

const (
	RegisterStatusdFieldSercom6Shift = 2
	RegisterStatusdFieldSercom6Mask  = 0x4
)

// GetSercom6 SERCOM6 APB Protect Enable
func (r *RegisterStatusdType) GetSercom6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusdFieldSercom6Mask) != 0
}

const (
	RegisterStatusdFieldSercom7Shift = 3
	RegisterStatusdFieldSercom7Mask  = 0x8
)

// GetSercom7 SERCOM7 APB Protect Enable
func (r *RegisterStatusdType) GetSercom7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusdFieldSercom7Mask) != 0
}

const (
	RegisterStatusdFieldTcc4Shift = 4
	RegisterStatusdFieldTcc4Mask  = 0x10
)

// GetTcc4 TCC4 APB Protect Enable
func (r *RegisterStatusdType) GetTcc4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusdFieldTcc4Mask) != 0
}

const (
	RegisterStatusdFieldTc6Shift = 5
	RegisterStatusdFieldTc6Mask  = 0x20
)

// GetTc6 TC6 APB Protect Enable
func (r *RegisterStatusdType) GetTc6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusdFieldTc6Mask) != 0
}

const (
	RegisterStatusdFieldTc7Shift = 6
	RegisterStatusdFieldTc7Mask  = 0x40
)

// GetTc7 TC7 APB Protect Enable
func (r *RegisterStatusdType) GetTc7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusdFieldTc7Mask) != 0
}

const (
	RegisterStatusdFieldAdc0Shift = 7
	RegisterStatusdFieldAdc0Mask  = 0x80
)

// GetAdc0 ADC0 APB Protect Enable
func (r *RegisterStatusdType) GetAdc0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusdFieldAdc0Mask) != 0
}

const (
	RegisterStatusdFieldAdc1Shift = 8
	RegisterStatusdFieldAdc1Mask  = 0x100
)

// GetAdc1 ADC1 APB Protect Enable
func (r *RegisterStatusdType) GetAdc1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusdFieldAdc1Mask) != 0
}

const (
	RegisterStatusdFieldDacShift = 9
	RegisterStatusdFieldDacMask  = 0x200
)

// GetDac DAC APB Protect Enable
func (r *RegisterStatusdType) GetDac() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusdFieldDacMask) != 0
}

const (
	RegisterStatusdFieldI2sShift = 10
	RegisterStatusdFieldI2sMask  = 0x400
)

// GetI2s I2S APB Protect Enable
func (r *RegisterStatusdType) GetI2s() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusdFieldI2sMask) != 0
}

const (
	RegisterStatusdFieldPccShift = 11
	RegisterStatusdFieldPccMask  = 0x800
)

// GetPcc PCC APB Protect Enable
func (r *RegisterStatusdType) GetPcc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusdFieldPccMask) != 0
}
