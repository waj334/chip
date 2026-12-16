//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package src

import (
	"unsafe"
	"volatile"
)

var (
	Src = (*_src)(unsafe.Pointer(uintptr(0x400f8000)))
)

type _src struct {
	Scr   RegisterScrType
	Sbmr1 RegisterSbmr1Type
	Srsr  RegisterSrsrType
	_     [16]byte
	Sbmr2 RegisterSbmr2Type
	Gpr1  RegisterGpr1Type
	Gpr2  RegisterGpr2Type
	Gpr3  RegisterGpr3Type
	Gpr4  RegisterGpr4Type
	Gpr5  RegisterGpr5Type
	Gpr6  RegisterGpr6Type
	Gpr7  RegisterGpr7Type
	Gpr8  RegisterGpr8Type
	Gpr9  RegisterGpr9Type
	Gpr10 RegisterGpr10Type
}

// RegisterScrType SRC Control Register
type RegisterScrType uint32

func (r *RegisterScrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterScrFieldMask_wdog_rstEnumType uint8

const (
	// RegisterScrFieldMaskwdogrstEnumMask_wdog_rst_5 wdog_rst_b is masked
	RegisterScrFieldMaskwdogrstEnumMask_wdog_rst_5 RegisterScrFieldMask_wdog_rstEnumType = 0x5

	// RegisterScrFieldMaskwdogrstEnumMask_wdog_rst_10 wdog_rst_b is not masked (default)
	RegisterScrFieldMaskwdogrstEnumMask_wdog_rst_10 RegisterScrFieldMask_wdog_rstEnumType = 0xa

	RegisterScrFieldMaskwdogrstShift = 7
	RegisterScrFieldMaskwdogrstMask  = 0x780
)

// GetMaskwdogrst Mask wdog_rst_b source
func (r *RegisterScrType) GetMaskwdogrst() RegisterScrFieldMask_wdog_rstEnumType {
	return RegisterScrFieldMask_wdog_rstEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterScrFieldMaskwdogrstMask) >> RegisterScrFieldMaskwdogrstShift)
}

// SetMaskwdogrst Mask wdog_rst_b source
func (r *RegisterScrType) SetMaskwdogrst(value RegisterScrFieldMask_wdog_rstEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScrFieldMaskwdogrstMask)|(uint32(value)<<RegisterScrFieldMaskwdogrstShift))
}

type RegisterScrFieldCore0_rstEnumType bool

const (
	// RegisterScrFieldCore0rstEnumCore0_rst_0 do not assert core0 reset
	RegisterScrFieldCore0rstEnumCore0_rst_0 RegisterScrFieldCore0_rstEnumType = false

	// RegisterScrFieldCore0rstEnumCore0_rst_1 assert core0 reset
	RegisterScrFieldCore0rstEnumCore0_rst_1 RegisterScrFieldCore0_rstEnumType = true

	RegisterScrFieldCore0rstShift = 13
	RegisterScrFieldCore0rstMask  = 0x2000
)

// GetCore0rst Software reset for core0 only
func (r *RegisterScrType) GetCore0rst() RegisterScrFieldCore0_rstEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScrFieldCore0rstMask) != 0
}

// SetCore0rst Software reset for core0 only
func (r *RegisterScrType) SetCore0rst(value RegisterScrFieldCore0_rstEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScrFieldCore0rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScrFieldCore0rstMask)
	}
}

type RegisterScrFieldCore0_dbg_rstEnumType bool

const (
	// RegisterScrFieldCore0dbgrstEnumCore0_dbg_rst_0 do not assert core0 debug reset
	RegisterScrFieldCore0dbgrstEnumCore0_dbg_rst_0 RegisterScrFieldCore0_dbg_rstEnumType = false

	// RegisterScrFieldCore0dbgrstEnumCore0_dbg_rst_1 assert core0 debug reset
	RegisterScrFieldCore0dbgrstEnumCore0_dbg_rst_1 RegisterScrFieldCore0_dbg_rstEnumType = true

	RegisterScrFieldCore0dbgrstShift = 17
	RegisterScrFieldCore0dbgrstMask  = 0x20000
)

// GetCore0dbgrst Software reset for core0 debug only
func (r *RegisterScrType) GetCore0dbgrst() RegisterScrFieldCore0_dbg_rstEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScrFieldCore0dbgrstMask) != 0
}

// SetCore0dbgrst Software reset for core0 debug only
func (r *RegisterScrType) SetCore0dbgrst(value RegisterScrFieldCore0_dbg_rstEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScrFieldCore0dbgrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScrFieldCore0dbgrstMask)
	}
}

type RegisterScrFieldDbg_rst_msk_pgEnumType bool

const (
	// RegisterScrFieldDbgrstmskpgEnumDbg_rst_msk_pg_0 do not mask core debug resets (debug resets will be asserted after power gating event)
	RegisterScrFieldDbgrstmskpgEnumDbg_rst_msk_pg_0 RegisterScrFieldDbg_rst_msk_pgEnumType = false

	// RegisterScrFieldDbgrstmskpgEnumDbg_rst_msk_pg_1 mask core debug resets (debug resets won't be asserted after power gating event)
	RegisterScrFieldDbgrstmskpgEnumDbg_rst_msk_pg_1 RegisterScrFieldDbg_rst_msk_pgEnumType = true

	RegisterScrFieldDbgrstmskpgShift = 25
	RegisterScrFieldDbgrstmskpgMask  = 0x2000000
)

// GetDbgrstmskpg Do not assert debug resets after power gating event of core
func (r *RegisterScrType) GetDbgrstmskpg() RegisterScrFieldDbg_rst_msk_pgEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScrFieldDbgrstmskpgMask) != 0
}

// SetDbgrstmskpg Do not assert debug resets after power gating event of core
func (r *RegisterScrType) SetDbgrstmskpg(value RegisterScrFieldDbg_rst_msk_pgEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScrFieldDbgrstmskpgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScrFieldDbgrstmskpgMask)
	}
}

type RegisterScrFieldMask_wdog3_rstEnumType uint8

const (
	// RegisterScrFieldMaskwdog3rstEnumMask_wdog3_rst_5 wdog3_rst_b is masked
	RegisterScrFieldMaskwdog3rstEnumMask_wdog3_rst_5 RegisterScrFieldMask_wdog3_rstEnumType = 0x5

	// RegisterScrFieldMaskwdog3rstEnumMask_wdog3_rst_10 wdog3_rst_b is not masked
	RegisterScrFieldMaskwdog3rstEnumMask_wdog3_rst_10 RegisterScrFieldMask_wdog3_rstEnumType = 0xa

	RegisterScrFieldMaskwdog3rstShift = 28
	RegisterScrFieldMaskwdog3rstMask  = 0xf0000000
)

// GetMaskwdog3rst Mask wdog3_rst_b source
func (r *RegisterScrType) GetMaskwdog3rst() RegisterScrFieldMask_wdog3_rstEnumType {
	return RegisterScrFieldMask_wdog3_rstEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterScrFieldMaskwdog3rstMask) >> RegisterScrFieldMaskwdog3rstShift)
}

// SetMaskwdog3rst Mask wdog3_rst_b source
func (r *RegisterScrType) SetMaskwdog3rst(value RegisterScrFieldMask_wdog3_rstEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScrFieldMaskwdog3rstMask)|(uint32(value)<<RegisterScrFieldMaskwdog3rstShift))
}

// RegisterSbmr1Type SRC Boot Mode Register 1
type RegisterSbmr1Type uint32

func (r *RegisterSbmr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSbmr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSbmr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSbmr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSbmr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSbmr1FieldBootcfg1Shift = 0
	RegisterSbmr1FieldBootcfg1Mask  = 0xff
)

// GetBootcfg1 Refer to fusemap.
func (r *RegisterSbmr1Type) GetBootcfg1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSbmr1FieldBootcfg1Mask) >> RegisterSbmr1FieldBootcfg1Shift)
}

const (
	RegisterSbmr1FieldBootcfg2Shift = 8
	RegisterSbmr1FieldBootcfg2Mask  = 0xff00
)

// GetBootcfg2 Refer to fusemap.
func (r *RegisterSbmr1Type) GetBootcfg2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSbmr1FieldBootcfg2Mask) >> RegisterSbmr1FieldBootcfg2Shift)
}

const (
	RegisterSbmr1FieldBootcfg3Shift = 16
	RegisterSbmr1FieldBootcfg3Mask  = 0xff0000
)

// GetBootcfg3 Refer to fusemap.
func (r *RegisterSbmr1Type) GetBootcfg3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSbmr1FieldBootcfg3Mask) >> RegisterSbmr1FieldBootcfg3Shift)
}

const (
	RegisterSbmr1FieldBootcfg4Shift = 24
	RegisterSbmr1FieldBootcfg4Mask  = 0xff000000
)

// GetBootcfg4 Refer to fusemap.
func (r *RegisterSbmr1Type) GetBootcfg4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSbmr1FieldBootcfg4Mask) >> RegisterSbmr1FieldBootcfg4Shift)
}

// RegisterSrsrType SRC Reset Status Register
type RegisterSrsrType uint32

func (r *RegisterSrsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSrsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterSrsrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x100)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterSrsrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x100)&^mask)
}

func (r *RegisterSrsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSrsrFieldIpp_reset_bEnumType bool

const (
	// RegisterSrsrFieldIppresetbEnumIpp_reset_b_0 Reset is not a result of ipp_reset_b pin.
	RegisterSrsrFieldIppresetbEnumIpp_reset_b_0 RegisterSrsrFieldIpp_reset_bEnumType = false

	// RegisterSrsrFieldIppresetbEnumIpp_reset_b_1 Reset is a result of ipp_reset_b pin.
	RegisterSrsrFieldIppresetbEnumIpp_reset_b_1 RegisterSrsrFieldIpp_reset_bEnumType = true

	RegisterSrsrFieldIppresetbShift = 0
	RegisterSrsrFieldIppresetbMask  = 0x1
)

// GetIppresetb Indicates whether reset was the result of ipp_reset_b pin (Power-up sequence)
func (r *RegisterSrsrType) GetIppresetb() RegisterSrsrFieldIpp_reset_bEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrsrFieldIppresetbMask) != 0
}

// ClearIppresetb Indicates whether reset was the result of ipp_reset_b pin (Power-up sequence)
//
// ClearIppresetb clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSrsrType) ClearIppresetb() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x100)|RegisterSrsrFieldIppresetbMask)
}

type RegisterSrsrFieldLockup_sysresetreqEnumType bool

const (
	// RegisterSrsrFieldLockupsysresetreqEnumLockup_sysresetreq_0 Reset is not a result of the mentioned case.
	RegisterSrsrFieldLockupsysresetreqEnumLockup_sysresetreq_0 RegisterSrsrFieldLockup_sysresetreqEnumType = false

	// RegisterSrsrFieldLockupsysresetreqEnumLockup_sysresetreq_1 Reset is a result of the mentioned case.
	RegisterSrsrFieldLockupsysresetreqEnumLockup_sysresetreq_1 RegisterSrsrFieldLockup_sysresetreqEnumType = true

	RegisterSrsrFieldLockupsysresetreqShift = 1
	RegisterSrsrFieldLockupsysresetreqMask  = 0x2
)

// GetLockupsysresetreq Indicates a reset has been caused by CPU lockup or software setting of SYSRESETREQ bit in Application Interrupt and Reset Control Register of the ARM core
func (r *RegisterSrsrType) GetLockupsysresetreq() RegisterSrsrFieldLockup_sysresetreqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrsrFieldLockupsysresetreqMask) != 0
}

// ClearLockupsysresetreq Indicates a reset has been caused by CPU lockup or software setting of SYSRESETREQ bit in Application Interrupt and Reset Control Register of the ARM core
//
// ClearLockupsysresetreq clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSrsrType) ClearLockupsysresetreq() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x100)|RegisterSrsrFieldLockupsysresetreqMask)
}

type RegisterSrsrFieldCsu_reset_bEnumType bool

const (
	// RegisterSrsrFieldCsuresetbEnumCsu_reset_b_0 Reset is not a result of the csu_reset_b event.
	RegisterSrsrFieldCsuresetbEnumCsu_reset_b_0 RegisterSrsrFieldCsu_reset_bEnumType = false

	// RegisterSrsrFieldCsuresetbEnumCsu_reset_b_1 Reset is a result of the csu_reset_b event.
	RegisterSrsrFieldCsuresetbEnumCsu_reset_b_1 RegisterSrsrFieldCsu_reset_bEnumType = true

	RegisterSrsrFieldCsuresetbShift = 2
	RegisterSrsrFieldCsuresetbMask  = 0x4
)

// GetCsuresetb Indicates whether the reset was the result of the csu_reset_b input.
func (r *RegisterSrsrType) GetCsuresetb() RegisterSrsrFieldCsu_reset_bEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrsrFieldCsuresetbMask) != 0
}

// ClearCsuresetb Indicates whether the reset was the result of the csu_reset_b input.
//
// ClearCsuresetb clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSrsrType) ClearCsuresetb() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x100)|RegisterSrsrFieldCsuresetbMask)
}

type RegisterSrsrFieldIpp_user_reset_bEnumType bool

const (
	// RegisterSrsrFieldIppuserresetbEnumIpp_user_reset_b_0 Reset is not a result of the ipp_user_reset_b qualified as COLD reset event.
	RegisterSrsrFieldIppuserresetbEnumIpp_user_reset_b_0 RegisterSrsrFieldIpp_user_reset_bEnumType = false

	// RegisterSrsrFieldIppuserresetbEnumIpp_user_reset_b_1 Reset is a result of the ipp_user_reset_b qualified as COLD reset event.
	RegisterSrsrFieldIppuserresetbEnumIpp_user_reset_b_1 RegisterSrsrFieldIpp_user_reset_bEnumType = true

	RegisterSrsrFieldIppuserresetbShift = 3
	RegisterSrsrFieldIppuserresetbMask  = 0x8
)

// GetIppuserresetb Indicates whether the reset was the result of the ipp_user_reset_b qualified reset.
func (r *RegisterSrsrType) GetIppuserresetb() RegisterSrsrFieldIpp_user_reset_bEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrsrFieldIppuserresetbMask) != 0
}

// ClearIppuserresetb Indicates whether the reset was the result of the ipp_user_reset_b qualified reset.
//
// ClearIppuserresetb clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSrsrType) ClearIppuserresetb() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x100)|RegisterSrsrFieldIppuserresetbMask)
}

type RegisterSrsrFieldWdog_rst_bEnumType bool

const (
	// RegisterSrsrFieldWdogrstbEnumWdog_rst_b_0 Reset is not a result of the watchdog time-out event.
	RegisterSrsrFieldWdogrstbEnumWdog_rst_b_0 RegisterSrsrFieldWdog_rst_bEnumType = false

	// RegisterSrsrFieldWdogrstbEnumWdog_rst_b_1 Reset is a result of the watchdog time-out event.
	RegisterSrsrFieldWdogrstbEnumWdog_rst_b_1 RegisterSrsrFieldWdog_rst_bEnumType = true

	RegisterSrsrFieldWdogrstbShift = 4
	RegisterSrsrFieldWdogrstbMask  = 0x10
)

// GetWdogrstb IC Watchdog Time-out reset
func (r *RegisterSrsrType) GetWdogrstb() RegisterSrsrFieldWdog_rst_bEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrsrFieldWdogrstbMask) != 0
}

// ClearWdogrstb IC Watchdog Time-out reset
//
// ClearWdogrstb clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSrsrType) ClearWdogrstb() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x100)|RegisterSrsrFieldWdogrstbMask)
}

type RegisterSrsrFieldJtag_rst_bEnumType bool

const (
	// RegisterSrsrFieldJtagrstbEnumJtag_rst_b_0 Reset is not a result of HIGH-Z reset from JTAG.
	RegisterSrsrFieldJtagrstbEnumJtag_rst_b_0 RegisterSrsrFieldJtag_rst_bEnumType = false

	// RegisterSrsrFieldJtagrstbEnumJtag_rst_b_1 Reset is a result of HIGH-Z reset from JTAG.
	RegisterSrsrFieldJtagrstbEnumJtag_rst_b_1 RegisterSrsrFieldJtag_rst_bEnumType = true

	RegisterSrsrFieldJtagrstbShift = 5
	RegisterSrsrFieldJtagrstbMask  = 0x20
)

// GetJtagrstb HIGH - Z JTAG reset. Indicates whether the reset was the result of HIGH-Z reset from JTAG.
func (r *RegisterSrsrType) GetJtagrstb() RegisterSrsrFieldJtag_rst_bEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrsrFieldJtagrstbMask) != 0
}

// ClearJtagrstb HIGH - Z JTAG reset. Indicates whether the reset was the result of HIGH-Z reset from JTAG.
//
// ClearJtagrstb clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSrsrType) ClearJtagrstb() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x100)|RegisterSrsrFieldJtagrstbMask)
}

type RegisterSrsrFieldJtag_sw_rstEnumType bool

const (
	// RegisterSrsrFieldJtagswrstEnumJtag_sw_rst_0 Reset is not a result of software reset from JTAG.
	RegisterSrsrFieldJtagswrstEnumJtag_sw_rst_0 RegisterSrsrFieldJtag_sw_rstEnumType = false

	// RegisterSrsrFieldJtagswrstEnumJtag_sw_rst_1 Reset is a result of software reset from JTAG.
	RegisterSrsrFieldJtagswrstEnumJtag_sw_rst_1 RegisterSrsrFieldJtag_sw_rstEnumType = true

	RegisterSrsrFieldJtagswrstShift = 6
	RegisterSrsrFieldJtagswrstMask  = 0x40
)

// GetJtagswrst JTAG software reset. Indicates whether the reset was the result of software reset from JTAG.
func (r *RegisterSrsrType) GetJtagswrst() RegisterSrsrFieldJtag_sw_rstEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrsrFieldJtagswrstMask) != 0
}

// ClearJtagswrst JTAG software reset. Indicates whether the reset was the result of software reset from JTAG.
//
// ClearJtagswrst clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSrsrType) ClearJtagswrst() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x100)|RegisterSrsrFieldJtagswrstMask)
}

type RegisterSrsrFieldWdog3_rst_bEnumType bool

const (
	// RegisterSrsrFieldWdog3rstbEnumWdog3_rst_b_0 Reset is not a result of the watchdog3 time-out event.
	RegisterSrsrFieldWdog3rstbEnumWdog3_rst_b_0 RegisterSrsrFieldWdog3_rst_bEnumType = false

	// RegisterSrsrFieldWdog3rstbEnumWdog3_rst_b_1 Reset is a result of the watchdog3 time-out event.
	RegisterSrsrFieldWdog3rstbEnumWdog3_rst_b_1 RegisterSrsrFieldWdog3_rst_bEnumType = true

	RegisterSrsrFieldWdog3rstbShift = 7
	RegisterSrsrFieldWdog3rstbMask  = 0x80
)

// GetWdog3rstb IC Watchdog3 Time-out reset
func (r *RegisterSrsrType) GetWdog3rstb() RegisterSrsrFieldWdog3_rst_bEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrsrFieldWdog3rstbMask) != 0
}

// ClearWdog3rstb IC Watchdog3 Time-out reset
//
// ClearWdog3rstb clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSrsrType) ClearWdog3rstb() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x100)|RegisterSrsrFieldWdog3rstbMask)
}

type RegisterSrsrFieldTempsense_rst_bEnumType bool

const (
	// RegisterSrsrFieldTempsenserstbEnumTempsense_rst_b_0 Reset is not a result of software reset from Temperature Sensor.
	RegisterSrsrFieldTempsenserstbEnumTempsense_rst_b_0 RegisterSrsrFieldTempsense_rst_bEnumType = false

	// RegisterSrsrFieldTempsenserstbEnumTempsense_rst_b_1 Reset is a result of software reset from Temperature Sensor.
	RegisterSrsrFieldTempsenserstbEnumTempsense_rst_b_1 RegisterSrsrFieldTempsense_rst_bEnumType = true

	RegisterSrsrFieldTempsenserstbShift = 8
	RegisterSrsrFieldTempsenserstbMask  = 0x100
)

// GetTempsenserstb Temper Sensor software reset
func (r *RegisterSrsrType) GetTempsenserstb() RegisterSrsrFieldTempsense_rst_bEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrsrFieldTempsenserstbMask) != 0
}

// SetTempsenserstb Temper Sensor software reset
func (r *RegisterSrsrType) SetTempsenserstb(value RegisterSrsrFieldTempsense_rst_bEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), RegisterSrsrFieldTempsenserstbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), 0)
	}
}

// RegisterSbmr2Type SRC Boot Mode Register 2
type RegisterSbmr2Type uint32

func (r *RegisterSbmr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSbmr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSbmr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSbmr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSbmr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSbmr2FieldSecconfigShift = 0
	RegisterSbmr2FieldSecconfigMask  = 0x3
)

// GetSecconfig SECONFIG[1] shows the state of the SECONFIG[1] fuse
func (r *RegisterSbmr2Type) GetSecconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSbmr2FieldSecconfigMask) >> RegisterSbmr2FieldSecconfigShift)
}

const (
	RegisterSbmr2FieldDirbtdisShift = 3
	RegisterSbmr2FieldDirbtdisMask  = 0x8
)

// GetDirbtdis DIR_BT_DIS shows the state of the DIR_BT_DIS fuse
func (r *RegisterSbmr2Type) GetDirbtdis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSbmr2FieldDirbtdisMask) != 0
}

const (
	RegisterSbmr2FieldBtfuseselShift = 4
	RegisterSbmr2FieldBtfuseselMask  = 0x10
)

// GetBtfusesel BT_FUSE_SEL (connected to gpio bt_fuse_sel) shows the state of the BT_FUSE_SEL fuse
func (r *RegisterSbmr2Type) GetBtfusesel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSbmr2FieldBtfuseselMask) != 0
}

const (
	RegisterSbmr2FieldBmodShift = 24
	RegisterSbmr2FieldBmodMask  = 0x3000000
)

// GetBmod BMOD[1:0] shows the latched state of the BOOT_MODE1 and BOOT_MODE0 signals on the rising edge of POR_B
func (r *RegisterSbmr2Type) GetBmod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSbmr2FieldBmodMask) >> RegisterSbmr2FieldBmodShift)
}

// RegisterGpr1Type SRC General Purpose Register 1
type RegisterGpr1Type uint32

func (r *RegisterGpr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpr1FieldPersistententry0Shift = 0
	RegisterGpr1FieldPersistententry0Mask  = 0xffffffff
)

// GetPersistententry0 Holds entry function for core0 for waking-up from low power mode
func (r *RegisterGpr1Type) GetPersistententry0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGpr1FieldPersistententry0Mask) >> RegisterGpr1FieldPersistententry0Shift)
}

// SetPersistententry0 Holds entry function for core0 for waking-up from low power mode
func (r *RegisterGpr1Type) SetPersistententry0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpr1FieldPersistententry0Mask)|(uint32(value)<<RegisterGpr1FieldPersistententry0Shift))
}

// RegisterGpr2Type SRC General Purpose Register 2
type RegisterGpr2Type uint32

func (r *RegisterGpr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpr2FieldPersistentarg0Shift = 0
	RegisterGpr2FieldPersistentarg0Mask  = 0xffffffff
)

// GetPersistentarg0 Holds argument of entry function for core0 for waking-up from low power mode
func (r *RegisterGpr2Type) GetPersistentarg0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGpr2FieldPersistentarg0Mask) >> RegisterGpr2FieldPersistentarg0Shift)
}

// SetPersistentarg0 Holds argument of entry function for core0 for waking-up from low power mode
func (r *RegisterGpr2Type) SetPersistentarg0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpr2FieldPersistentarg0Mask)|(uint32(value)<<RegisterGpr2FieldPersistentarg0Shift))
}

// RegisterGpr3Type SRC General Purpose Register 3
type RegisterGpr3Type uint32

func (r *RegisterGpr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterGpr4Type SRC General Purpose Register 4
type RegisterGpr4Type uint32

func (r *RegisterGpr4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterGpr5Type SRC General Purpose Register 5
type RegisterGpr5Type uint32

func (r *RegisterGpr5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterGpr6Type SRC General Purpose Register 6
type RegisterGpr6Type uint32

func (r *RegisterGpr6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterGpr7Type SRC General Purpose Register 7
type RegisterGpr7Type uint32

func (r *RegisterGpr7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterGpr8Type SRC General Purpose Register 8
type RegisterGpr8Type uint32

func (r *RegisterGpr8Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr8Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr8Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr8Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr8Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterGpr9Type SRC General Purpose Register 9
type RegisterGpr9Type uint32

func (r *RegisterGpr9Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr9Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr9Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr9Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr9Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterGpr10Type SRC General Purpose Register 10
type RegisterGpr10Type uint32

func (r *RegisterGpr10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}
