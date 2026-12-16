//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package wdog1

import (
	"unsafe"
	"volatile"
)

var (
	Wdog1 = (*_wdog1)(unsafe.Pointer(uintptr(0x400b8000)))
	Wdog2 = (*_wdog1)(unsafe.Pointer(uintptr(0x400d0000)))
)

type _wdog1 struct {
	Wcr  RegisterWcrType
	Wsr  RegisterWsrType
	Wrsr RegisterWrsrType
	Wicr RegisterWicrType
	Wmcr RegisterWmcrType
}

// RegisterWcrType Watchdog Control Register
type RegisterWcrType uint16

func (r *RegisterWcrType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterWcrType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterWcrType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterWcrType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterWcrType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterWcrFieldWdzstEnumType bool

const (
	// RegisterWcrFieldWdzstEnumWdzst_0 Continue timer operation (Default).
	RegisterWcrFieldWdzstEnumWdzst_0 RegisterWcrFieldWdzstEnumType = false

	// RegisterWcrFieldWdzstEnumWdzst_1 Suspend the watchdog timer.
	RegisterWcrFieldWdzstEnumWdzst_1 RegisterWcrFieldWdzstEnumType = true

	RegisterWcrFieldWdzstShift = 0
	RegisterWcrFieldWdzstMask  = 0x1
)

// GetWdzst WDZST
func (r *RegisterWcrType) GetWdzst() RegisterWcrFieldWdzstEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterWcrFieldWdzstMask) != 0
}

// SetWdzst WDZST
func (r *RegisterWcrType) SetWdzst(value RegisterWcrFieldWdzstEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterWcrFieldWdzstMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterWcrFieldWdzstMask)
	}
}

type RegisterWcrFieldWdbgEnumType bool

const (
	// RegisterWcrFieldWdbgEnumWdbg_0 Continue WDOG timer operation (Default).
	RegisterWcrFieldWdbgEnumWdbg_0 RegisterWcrFieldWdbgEnumType = false

	// RegisterWcrFieldWdbgEnumWdbg_1 Suspend the watchdog timer.
	RegisterWcrFieldWdbgEnumWdbg_1 RegisterWcrFieldWdbgEnumType = true

	RegisterWcrFieldWdbgShift = 1
	RegisterWcrFieldWdbgMask  = 0x2
)

// GetWdbg WDBG
func (r *RegisterWcrType) GetWdbg() RegisterWcrFieldWdbgEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterWcrFieldWdbgMask) != 0
}

// SetWdbg WDBG
func (r *RegisterWcrType) SetWdbg(value RegisterWcrFieldWdbgEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterWcrFieldWdbgMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterWcrFieldWdbgMask)
	}
}

type RegisterWcrFieldWdeEnumType bool

const (
	// RegisterWcrFieldWdeEnumWde_0 Disable the Watchdog (Default).
	RegisterWcrFieldWdeEnumWde_0 RegisterWcrFieldWdeEnumType = false

	// RegisterWcrFieldWdeEnumWde_1 Enable the Watchdog.
	RegisterWcrFieldWdeEnumWde_1 RegisterWcrFieldWdeEnumType = true

	RegisterWcrFieldWdeShift = 2
	RegisterWcrFieldWdeMask  = 0x4
)

// GetWde WDE
func (r *RegisterWcrType) GetWde() RegisterWcrFieldWdeEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterWcrFieldWdeMask) != 0
}

// SetWde WDE
func (r *RegisterWcrType) SetWde(value RegisterWcrFieldWdeEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterWcrFieldWdeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterWcrFieldWdeMask)
	}
}

type RegisterWcrFieldWdtEnumType bool

const (
	// RegisterWcrFieldWdtEnumWdt_0 No effect on WDOG_B (Default).
	RegisterWcrFieldWdtEnumWdt_0 RegisterWcrFieldWdtEnumType = false

	// RegisterWcrFieldWdtEnumWdt_1 Assert WDOG_B upon a Watchdog Time-out event.
	RegisterWcrFieldWdtEnumWdt_1 RegisterWcrFieldWdtEnumType = true

	RegisterWcrFieldWdtShift = 3
	RegisterWcrFieldWdtMask  = 0x8
)

// GetWdt WDT
func (r *RegisterWcrType) GetWdt() RegisterWcrFieldWdtEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterWcrFieldWdtMask) != 0
}

// SetWdt WDT
func (r *RegisterWcrType) SetWdt(value RegisterWcrFieldWdtEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterWcrFieldWdtMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterWcrFieldWdtMask)
	}
}

type RegisterWcrFieldSrsEnumType bool

const (
	// RegisterWcrFieldSrsEnumSrs_0 Assert system reset signal.
	RegisterWcrFieldSrsEnumSrs_0 RegisterWcrFieldSrsEnumType = false

	// RegisterWcrFieldSrsEnumSrs_1 No effect on the system (Default).
	RegisterWcrFieldSrsEnumSrs_1 RegisterWcrFieldSrsEnumType = true

	RegisterWcrFieldSrsShift = 4
	RegisterWcrFieldSrsMask  = 0x10
)

// GetSrs SRS
func (r *RegisterWcrType) GetSrs() RegisterWcrFieldSrsEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterWcrFieldSrsMask) != 0
}

// SetSrs SRS
func (r *RegisterWcrType) SetSrs(value RegisterWcrFieldSrsEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterWcrFieldSrsMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterWcrFieldSrsMask)
	}
}

type RegisterWcrFieldWdaEnumType bool

const (
	// RegisterWcrFieldWdaEnumWda_0 Assert WDOG_B output.
	RegisterWcrFieldWdaEnumWda_0 RegisterWcrFieldWdaEnumType = false

	// RegisterWcrFieldWdaEnumWda_1 No effect on system (Default).
	RegisterWcrFieldWdaEnumWda_1 RegisterWcrFieldWdaEnumType = true

	RegisterWcrFieldWdaShift = 5
	RegisterWcrFieldWdaMask  = 0x20
)

// GetWda WDA
func (r *RegisterWcrType) GetWda() RegisterWcrFieldWdaEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterWcrFieldWdaMask) != 0
}

// SetWda WDA
func (r *RegisterWcrType) SetWda(value RegisterWcrFieldWdaEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterWcrFieldWdaMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterWcrFieldWdaMask)
	}
}

type RegisterWcrFieldSreEnumType bool

const (
	// RegisterWcrFieldSreEnumSre_0 using original way to generate software reset (default)
	RegisterWcrFieldSreEnumSre_0 RegisterWcrFieldSreEnumType = false

	// RegisterWcrFieldSreEnumSre_1 using new way to generate software reset.
	RegisterWcrFieldSreEnumSre_1 RegisterWcrFieldSreEnumType = true

	RegisterWcrFieldSreShift = 6
	RegisterWcrFieldSreMask  = 0x40
)

// GetSre software reset extension, an option way to generate software reset
func (r *RegisterWcrType) GetSre() RegisterWcrFieldSreEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterWcrFieldSreMask) != 0
}

// SetSre software reset extension, an option way to generate software reset
func (r *RegisterWcrType) SetSre(value RegisterWcrFieldSreEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterWcrFieldSreMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterWcrFieldSreMask)
	}
}

type RegisterWcrFieldWdwEnumType bool

const (
	// RegisterWcrFieldWdwEnumWdw_0 Continue WDOG timer operation (Default).
	RegisterWcrFieldWdwEnumWdw_0 RegisterWcrFieldWdwEnumType = false

	// RegisterWcrFieldWdwEnumWdw_1 Suspend WDOG timer operation.
	RegisterWcrFieldWdwEnumWdw_1 RegisterWcrFieldWdwEnumType = true

	RegisterWcrFieldWdwShift = 7
	RegisterWcrFieldWdwMask  = 0x80
)

// GetWdw WDW
func (r *RegisterWcrType) GetWdw() RegisterWcrFieldWdwEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterWcrFieldWdwMask) != 0
}

// SetWdw WDW
func (r *RegisterWcrType) SetWdw(value RegisterWcrFieldWdwEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterWcrFieldWdwMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterWcrFieldWdwMask)
	}
}

type RegisterWcrFieldWtEnumType uint8

const (
	// RegisterWcrFieldWtEnumWt_0 - 0.5 Seconds (Default).
	RegisterWcrFieldWtEnumWt_0 RegisterWcrFieldWtEnumType = 0x0

	// RegisterWcrFieldWtEnumWt_1 - 1.0 Seconds.
	RegisterWcrFieldWtEnumWt_1 RegisterWcrFieldWtEnumType = 0x1

	// RegisterWcrFieldWtEnumWt_2 - 1.5 Seconds.
	RegisterWcrFieldWtEnumWt_2 RegisterWcrFieldWtEnumType = 0x2

	// RegisterWcrFieldWtEnumWt_3 - 2.0 Seconds.
	RegisterWcrFieldWtEnumWt_3 RegisterWcrFieldWtEnumType = 0x3

	// RegisterWcrFieldWtEnumWt_255 - 128 Seconds.
	RegisterWcrFieldWtEnumWt_255 RegisterWcrFieldWtEnumType = 0xff

	RegisterWcrFieldWtShift = 8
	RegisterWcrFieldWtMask  = 0xff00
)

// GetWt WT
func (r *RegisterWcrType) GetWt() RegisterWcrFieldWtEnumType {
	return RegisterWcrFieldWtEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterWcrFieldWtMask) >> RegisterWcrFieldWtShift)
}

// SetWt WT
func (r *RegisterWcrType) SetWt(value RegisterWcrFieldWtEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterWcrFieldWtMask)|(uint16(value)<<RegisterWcrFieldWtShift))
}

// RegisterWsrType Watchdog Service Register
type RegisterWsrType uint16

func (r *RegisterWsrType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterWsrType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterWsrType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterWsrType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterWsrType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterWsrFieldWsrEnumType uint16

const (
	// RegisterWsrFieldWsrEnumWsr_21845 Write to the Watchdog Service Register (WDOG_WSR).
	RegisterWsrFieldWsrEnumWsr_21845 RegisterWsrFieldWsrEnumType = 0x5555

	// RegisterWsrFieldWsrEnumWsr_43690 Write to the Watchdog Service Register (WDOG_WSR).
	RegisterWsrFieldWsrEnumWsr_43690 RegisterWsrFieldWsrEnumType = 0xaaaa

	RegisterWsrFieldWsrShift = 0
	RegisterWsrFieldWsrMask  = 0xffff
)

// GetWsr WSR
func (r *RegisterWsrType) GetWsr() RegisterWsrFieldWsrEnumType {
	return RegisterWsrFieldWsrEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterWsrFieldWsrMask) >> RegisterWsrFieldWsrShift)
}

// SetWsr WSR
func (r *RegisterWsrType) SetWsr(value RegisterWsrFieldWsrEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterWsrFieldWsrMask)|(uint16(value)<<RegisterWsrFieldWsrShift))
}

// RegisterWrsrType Watchdog Reset Status Register
type RegisterWrsrType uint16

func (r *RegisterWrsrType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterWrsrType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterWrsrType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterWrsrType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterWrsrType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterWrsrFieldSftwEnumType bool

const (
	// RegisterWrsrFieldSftwEnumSftw_0 Reset is not the result of a software reset.
	RegisterWrsrFieldSftwEnumSftw_0 RegisterWrsrFieldSftwEnumType = false

	// RegisterWrsrFieldSftwEnumSftw_1 Reset is the result of a software reset.
	RegisterWrsrFieldSftwEnumSftw_1 RegisterWrsrFieldSftwEnumType = true

	RegisterWrsrFieldSftwShift = 0
	RegisterWrsrFieldSftwMask  = 0x1
)

// GetSftw SFTW
func (r *RegisterWrsrType) GetSftw() RegisterWrsrFieldSftwEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterWrsrFieldSftwMask) != 0
}

type RegisterWrsrFieldToutEnumType bool

const (
	// RegisterWrsrFieldToutEnumTout_0 Reset is not the result of a WDOG timeout.
	RegisterWrsrFieldToutEnumTout_0 RegisterWrsrFieldToutEnumType = false

	// RegisterWrsrFieldToutEnumTout_1 Reset is the result of a WDOG timeout.
	RegisterWrsrFieldToutEnumTout_1 RegisterWrsrFieldToutEnumType = true

	RegisterWrsrFieldToutShift = 1
	RegisterWrsrFieldToutMask  = 0x2
)

// GetTout TOUT
func (r *RegisterWrsrType) GetTout() RegisterWrsrFieldToutEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterWrsrFieldToutMask) != 0
}

type RegisterWrsrFieldPorEnumType bool

const (
	// RegisterWrsrFieldPorEnumPor_0 Reset is not the result of a power on reset.
	RegisterWrsrFieldPorEnumPor_0 RegisterWrsrFieldPorEnumType = false

	// RegisterWrsrFieldPorEnumPor_1 Reset is the result of a power on reset.
	RegisterWrsrFieldPorEnumPor_1 RegisterWrsrFieldPorEnumType = true

	RegisterWrsrFieldPorShift = 4
	RegisterWrsrFieldPorMask  = 0x10
)

// GetPor POR
func (r *RegisterWrsrType) GetPor() RegisterWrsrFieldPorEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterWrsrFieldPorMask) != 0
}

// RegisterWicrType Watchdog Interrupt Control Register
type RegisterWicrType uint16

func (r *RegisterWicrType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterWicrType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterWicrType) StoreBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x80ff)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterWicrType) ClearBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x80ff)&^mask)
}

func (r *RegisterWicrType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterWicrFieldWictEnumType uint8

const (
	// RegisterWicrFieldWictEnumWict_0 WICT[7:0] = Time duration between interrupt and time-out is 0 seconds.
	RegisterWicrFieldWictEnumWict_0 RegisterWicrFieldWictEnumType = 0x0

	// RegisterWicrFieldWictEnumWict_1 WICT[7:0] = Time duration between interrupt and time-out is 0.5 seconds.
	RegisterWicrFieldWictEnumWict_1 RegisterWicrFieldWictEnumType = 0x1

	// RegisterWicrFieldWictEnumWict_4 WICT[7:0] = Time duration between interrupt and time-out is 2 seconds (Default).
	RegisterWicrFieldWictEnumWict_4 RegisterWicrFieldWictEnumType = 0x4

	// RegisterWicrFieldWictEnumWict_255 WICT[7:0] = Time duration between interrupt and time-out is 127.5 seconds.
	RegisterWicrFieldWictEnumWict_255 RegisterWicrFieldWictEnumType = 0xff

	RegisterWicrFieldWictShift = 0
	RegisterWicrFieldWictMask  = 0xff
)

// GetWict WICT
func (r *RegisterWicrType) GetWict() RegisterWicrFieldWictEnumType {
	return RegisterWicrFieldWictEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterWicrFieldWictMask) >> RegisterWicrFieldWictShift)
}

// SetWict WICT
func (r *RegisterWicrType) SetWict(value RegisterWicrFieldWictEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x8000)|(uint16(value)<<RegisterWicrFieldWictShift))
}

type RegisterWicrFieldWtisEnumType bool

const (
	// RegisterWicrFieldWtisEnumWtis_0 No interrupt has occurred (Default).
	RegisterWicrFieldWtisEnumWtis_0 RegisterWicrFieldWtisEnumType = false

	// RegisterWicrFieldWtisEnumWtis_1 Interrupt has occurred
	RegisterWicrFieldWtisEnumWtis_1 RegisterWicrFieldWtisEnumType = true

	RegisterWicrFieldWtisShift = 14
	RegisterWicrFieldWtisMask  = 0x4000
)

// GetWtis WTIS
func (r *RegisterWicrType) GetWtis() RegisterWicrFieldWtisEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterWicrFieldWtisMask) != 0
}

// ClearWtis WTIS
//
// ClearWtis clears the field, leaving the other action fields of the register as they are.
func (r *RegisterWicrType) ClearWtis() {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x80ff)|RegisterWicrFieldWtisMask)
}

type RegisterWicrFieldWieEnumType bool

const (
	// RegisterWicrFieldWieEnumWie_0 Disable Interrupt (Default).
	RegisterWicrFieldWieEnumWie_0 RegisterWicrFieldWieEnumType = false

	// RegisterWicrFieldWieEnumWie_1 Enable Interrupt.
	RegisterWicrFieldWieEnumWie_1 RegisterWicrFieldWieEnumType = true

	RegisterWicrFieldWieShift = 15
	RegisterWicrFieldWieMask  = 0x8000
)

// GetWie WIE
func (r *RegisterWicrType) GetWie() RegisterWicrFieldWieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterWicrFieldWieMask) != 0
}

// SetWie WIE
func (r *RegisterWicrType) SetWie(value RegisterWicrFieldWieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xff)|RegisterWicrFieldWieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xff)&^RegisterWicrFieldWieMask)
	}
}

// RegisterWmcrType Watchdog Miscellaneous Control Register
type RegisterWmcrType uint16

func (r *RegisterWmcrType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterWmcrType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterWmcrType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterWmcrType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterWmcrType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterWmcrFieldPdeEnumType bool

const (
	// RegisterWmcrFieldPdeEnumPde_0 Power Down Counter of WDOG is disabled.
	RegisterWmcrFieldPdeEnumPde_0 RegisterWmcrFieldPdeEnumType = false

	// RegisterWmcrFieldPdeEnumPde_1 Power Down Counter of WDOG is enabled (Default).
	RegisterWmcrFieldPdeEnumPde_1 RegisterWmcrFieldPdeEnumType = true

	RegisterWmcrFieldPdeShift = 0
	RegisterWmcrFieldPdeMask  = 0x1
)

// GetPde PDE
func (r *RegisterWmcrType) GetPde() RegisterWmcrFieldPdeEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterWmcrFieldPdeMask) != 0
}

// SetPde PDE
func (r *RegisterWmcrType) SetPde(value RegisterWmcrFieldPdeEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterWmcrFieldPdeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterWmcrFieldPdeMask)
	}
}
