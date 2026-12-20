//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package ccm

import (
	"runtime"
	"unsafe"
	"volatile"
)

var (
	Ccm = (*_ccm)(unsafe.Pointer(uintptr(0x400fc000)))
)

type _ccm struct {
	Ccr    RegisterCcrType
	_      [4]byte
	Csr    RegisterCsrType
	Ccsr   RegisterCcsrType
	Cacrr  RegisterCacrrType
	Cbcdr  RegisterCbcdrType
	Cbcmr  RegisterCbcmrType
	Cscmr1 RegisterCscmr1Type
	Cscmr2 RegisterCscmr2Type
	Cscdr1 RegisterCscdr1Type
	Cs1cdr RegisterCs1cdrType
	Cs2cdr RegisterCs2cdrType
	Cdcdr  RegisterCdcdrType
	_      [4]byte
	Cscdr2 RegisterCscdr2Type
	Cscdr3 RegisterCscdr3Type
	_      [8]byte
	Cdhipr RegisterCdhiprType
	_      [8]byte
	Clpcr  RegisterClpcrType
	Cisr   RegisterCisrType
	Cimr   RegisterCimrType
	Ccosr  RegisterCcosrType
	Cgpr   RegisterCgprType
	Ccgr0  RegisterCcgr0Type
	Ccgr1  RegisterCcgr1Type
	Ccgr2  RegisterCcgr2Type
	Ccgr3  RegisterCcgr3Type
	Ccgr4  RegisterCcgr4Type
	Ccgr5  RegisterCcgr5Type
	Ccgr6  RegisterCcgr6Type
	Ccgr7  RegisterCcgr7Type
	Cmeor  RegisterCmeorType
}

// RegisterCcrType CCM Control Register
type RegisterCcrType uint32

func (r *RegisterCcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCcrFieldOscntShift = 0
	RegisterCcrFieldOscntMask  = 0xff
)

// GetOscnt Oscillator ready counter value. These bits define value of 32KHz counter, that serve as counter for oscillator lock time (count to n+1 ckil's). This is used for oscillator lock time. Current estimation is ~5ms. This counter will be used in ignition sequence and in wake from stop sequence if sbyos bit was defined, to notify that on chip oscillator output is ready for the dpll_ip to use and only then the gate in dpll_ip can be opened.
func (r *RegisterCcrType) GetOscnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcrFieldOscntMask) >> RegisterCcrFieldOscntShift)
}

// SetOscnt Oscillator ready counter value. These bits define value of 32KHz counter, that serve as counter for oscillator lock time (count to n+1 ckil's). This is used for oscillator lock time. Current estimation is ~5ms. This counter will be used in ignition sequence and in wake from stop sequence if sbyos bit was defined, to notify that on chip oscillator output is ready for the dpll_ip to use and only then the gate in dpll_ip can be opened.
func (r *RegisterCcrType) SetOscnt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcrFieldOscntMask)|(uint32(value)<<RegisterCcrFieldOscntShift))
}

type RegisterCcrFieldCosc_enEnumType bool

const (
	// RegisterCcrFieldCoscenEnumCosc_en_0 disable on chip oscillator
	RegisterCcrFieldCoscenEnumCosc_en_0 RegisterCcrFieldCosc_enEnumType = false

	// RegisterCcrFieldCoscenEnumCosc_en_1 enable on chip oscillator
	RegisterCcrFieldCoscenEnumCosc_en_1 RegisterCcrFieldCosc_enEnumType = true

	RegisterCcrFieldCoscenShift = 12
	RegisterCcrFieldCoscenMask  = 0x1000
)

// GetCoscen On chip oscillator enable bit - this bit value is reflected on the output cosc_en
func (r *RegisterCcrType) GetCoscen() RegisterCcrFieldCosc_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCcrFieldCoscenMask) != 0
}

// SetCoscen On chip oscillator enable bit - this bit value is reflected on the output cosc_en
func (r *RegisterCcrType) SetCoscen(value RegisterCcrFieldCosc_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCcrFieldCoscenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCcrFieldCoscenMask)
	}
}

type RegisterCcrFieldReg_bypass_countEnumType uint8

const (
	// RegisterCcrFieldRegbypasscountEnumReg_bypass_count_0 no delay
	RegisterCcrFieldRegbypasscountEnumReg_bypass_count_0 RegisterCcrFieldReg_bypass_countEnumType = 0x0

	// RegisterCcrFieldRegbypasscountEnumReg_bypass_count_1 1 CKIL clock period delay
	RegisterCcrFieldRegbypasscountEnumReg_bypass_count_1 RegisterCcrFieldReg_bypass_countEnumType = 0x1

	// RegisterCcrFieldRegbypasscountEnumReg_bypass_count_63 63 CKIL clock periods delay
	RegisterCcrFieldRegbypasscountEnumReg_bypass_count_63 RegisterCcrFieldReg_bypass_countEnumType = 0x3f

	RegisterCcrFieldRegbypasscountShift = 21
	RegisterCcrFieldRegbypasscountMask  = 0x7e00000
)

// GetRegbypasscount Counter for analog_reg_bypass signal assertion after standby voltage request by PMIC_STBY_REQ
func (r *RegisterCcrType) GetRegbypasscount() RegisterCcrFieldReg_bypass_countEnumType {
	return RegisterCcrFieldReg_bypass_countEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCcrFieldRegbypasscountMask) >> RegisterCcrFieldRegbypasscountShift)
}

// SetRegbypasscount Counter for analog_reg_bypass signal assertion after standby voltage request by PMIC_STBY_REQ
func (r *RegisterCcrType) SetRegbypasscount(value RegisterCcrFieldReg_bypass_countEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcrFieldRegbypasscountMask)|(uint32(value)<<RegisterCcrFieldRegbypasscountShift))
}

type RegisterCcrFieldRbc_enEnumType bool

const (
	// RegisterCcrFieldRbcenEnumRbc_en_0 REG_BYPASS_COUNTER disabled
	RegisterCcrFieldRbcenEnumRbc_en_0 RegisterCcrFieldRbc_enEnumType = false

	// RegisterCcrFieldRbcenEnumRbc_en_1 REG_BYPASS_COUNTER enabled.
	RegisterCcrFieldRbcenEnumRbc_en_1 RegisterCcrFieldRbc_enEnumType = true

	RegisterCcrFieldRbcenShift = 27
	RegisterCcrFieldRbcenMask  = 0x8000000
)

// GetRbcen Enable for REG_BYPASS_COUNTER
func (r *RegisterCcrType) GetRbcen() RegisterCcrFieldRbc_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCcrFieldRbcenMask) != 0
}

// SetRbcen Enable for REG_BYPASS_COUNTER
func (r *RegisterCcrType) SetRbcen(value RegisterCcrFieldRbc_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCcrFieldRbcenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCcrFieldRbcenMask)
	}
}

// RegisterCsrType CCM Status Register
type RegisterCsrType uint32

func (r *RegisterCsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCsrFieldRef_en_bEnumType bool

const (
	// RegisterCsrFieldRefenbEnumRef_en_b_0 value of CCM_REF_EN_B is '0'
	RegisterCsrFieldRefenbEnumRef_en_b_0 RegisterCsrFieldRef_en_bEnumType = false

	// RegisterCsrFieldRefenbEnumRef_en_b_1 value of CCM_REF_EN_B is '1'
	RegisterCsrFieldRefenbEnumRef_en_b_1 RegisterCsrFieldRef_en_bEnumType = true

	RegisterCsrFieldRefenbShift = 0
	RegisterCsrFieldRefenbMask  = 0x1
)

// GetRefenb Status of the value of CCM_REF_EN_B output of ccm
func (r *RegisterCsrType) GetRefenb() RegisterCsrFieldRef_en_bEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsrFieldRefenbMask) != 0
}

type RegisterCsrFieldCamp2_readyEnumType bool

const (
	// RegisterCsrFieldCamp2readyEnumCamp2_ready_0 CAMP2 is not ready.
	RegisterCsrFieldCamp2readyEnumCamp2_ready_0 RegisterCsrFieldCamp2_readyEnumType = false

	// RegisterCsrFieldCamp2readyEnumCamp2_ready_1 CAMP2 is ready.
	RegisterCsrFieldCamp2readyEnumCamp2_ready_1 RegisterCsrFieldCamp2_readyEnumType = true

	RegisterCsrFieldCamp2readyShift = 3
	RegisterCsrFieldCamp2readyMask  = 0x8
)

// GetCamp2ready Status indication of CAMP2.
func (r *RegisterCsrType) GetCamp2ready() RegisterCsrFieldCamp2_readyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsrFieldCamp2readyMask) != 0
}

type RegisterCsrFieldCosc_readyEnumType bool

const (
	// RegisterCsrFieldCoscreadyEnumCosc_ready_0 on board oscillator is not ready.
	RegisterCsrFieldCoscreadyEnumCosc_ready_0 RegisterCsrFieldCosc_readyEnumType = false

	// RegisterCsrFieldCoscreadyEnumCosc_ready_1 on board oscillator is ready.
	RegisterCsrFieldCoscreadyEnumCosc_ready_1 RegisterCsrFieldCosc_readyEnumType = true

	RegisterCsrFieldCoscreadyShift = 5
	RegisterCsrFieldCoscreadyMask  = 0x20
)

// GetCoscready Status indication of on board oscillator
func (r *RegisterCsrType) GetCoscready() RegisterCsrFieldCosc_readyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsrFieldCoscreadyMask) != 0
}

// RegisterCcsrType CCM Clock Switcher Register
type RegisterCcsrType uint32

func (r *RegisterCcsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCcsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCcsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCcsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCcsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCcsrFieldPll3_sw_clk_selEnumType bool

const (
	// RegisterCcsrFieldPll3swclkselEnumPll3_sw_clk_sel_0 pll3_main_clk
	RegisterCcsrFieldPll3swclkselEnumPll3_sw_clk_sel_0 RegisterCcsrFieldPll3_sw_clk_selEnumType = false

	// RegisterCcsrFieldPll3swclkselEnumPll3_sw_clk_sel_1 pll3 bypass clock
	RegisterCcsrFieldPll3swclkselEnumPll3_sw_clk_sel_1 RegisterCcsrFieldPll3_sw_clk_selEnumType = true

	RegisterCcsrFieldPll3swclkselShift = 0
	RegisterCcsrFieldPll3swclkselMask  = 0x1
)

// GetPll3swclksel Selects source to generate pll3_sw_clk. This bit should only be used for testing purposes.
func (r *RegisterCcsrType) GetPll3swclksel() RegisterCcsrFieldPll3_sw_clk_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCcsrFieldPll3swclkselMask) != 0
}

// SetPll3swclksel Selects source to generate pll3_sw_clk. This bit should only be used for testing purposes.
func (r *RegisterCcsrType) SetPll3swclksel(value RegisterCcsrFieldPll3_sw_clk_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCcsrFieldPll3swclkselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCcsrFieldPll3swclkselMask)
	}
}

// RegisterCacrrType CCM Arm Clock Root Register
type RegisterCacrrType uint32

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCacrrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterCacrrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits sets the bits in mask and waits for the write to complete.
func (r *RegisterCacrrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
	r.WaitWrite()
}

// ClearBits clears the bits in mask and waits for the write to complete.
func (r *RegisterCacrrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
	r.WaitWrite()
}

func (r *RegisterCacrrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCacrrFieldArm_podfEnumType uint8

const (
	// RegisterCacrrFieldArmpodfEnumArm_podf_0 divide by 1
	RegisterCacrrFieldArmpodfEnumArm_podf_0 RegisterCacrrFieldArm_podfEnumType = 0x0

	// RegisterCacrrFieldArmpodfEnumArm_podf_1 divide by 2
	RegisterCacrrFieldArmpodfEnumArm_podf_1 RegisterCacrrFieldArm_podfEnumType = 0x1

	// RegisterCacrrFieldArmpodfEnumArm_podf_2 divide by 3
	RegisterCacrrFieldArmpodfEnumArm_podf_2 RegisterCacrrFieldArm_podfEnumType = 0x2

	// RegisterCacrrFieldArmpodfEnumArm_podf_3 divide by 4
	RegisterCacrrFieldArmpodfEnumArm_podf_3 RegisterCacrrFieldArm_podfEnumType = 0x3

	// RegisterCacrrFieldArmpodfEnumArm_podf_4 divide by 5
	RegisterCacrrFieldArmpodfEnumArm_podf_4 RegisterCacrrFieldArm_podfEnumType = 0x4

	// RegisterCacrrFieldArmpodfEnumArm_podf_5 divide by 6
	RegisterCacrrFieldArmpodfEnumArm_podf_5 RegisterCacrrFieldArm_podfEnumType = 0x5

	// RegisterCacrrFieldArmpodfEnumArm_podf_6 divide by 7
	RegisterCacrrFieldArmpodfEnumArm_podf_6 RegisterCacrrFieldArm_podfEnumType = 0x6

	// RegisterCacrrFieldArmpodfEnumArm_podf_7 divide by 8
	RegisterCacrrFieldArmpodfEnumArm_podf_7 RegisterCacrrFieldArm_podfEnumType = 0x7

	RegisterCacrrFieldArmpodfShift = 0
	RegisterCacrrFieldArmpodfMask  = 0x7
)

// GetArmpodf Divider for ARM clock root
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCacrrType) GetArmpodf() RegisterCacrrFieldArm_podfEnumType {
	return RegisterCacrrFieldArm_podfEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCacrrFieldArmpodfMask) >> RegisterCacrrFieldArmpodfShift)
}

// SetArmpodf Divider for ARM clock root
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCacrrType) SetArmpodf(value RegisterCacrrFieldArm_podfEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCacrrFieldArmpodfMask)|(uint32(value)<<RegisterCacrrFieldArmpodfShift))
	r.WaitWrite()
}

// RegisterCacrrValue is a whole value of the CACRR register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterCacrrValue uint32

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterCacrrType) LoadValue() RegisterCacrrValue {
	return RegisterCacrrValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterCacrrType) StoreValue(v RegisterCacrrValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
	r.WaitWrite()
}

// GetArmpodf returns the ARM_PODF field of v.
func (v RegisterCacrrValue) GetArmpodf() RegisterCacrrFieldArm_podfEnumType {
	return RegisterCacrrFieldArm_podfEnumType((v & RegisterCacrrFieldArmpodfMask) >> RegisterCacrrFieldArmpodfShift)
}

// WithArmpodf returns v with the ARM_PODF field set to value.
func (v RegisterCacrrValue) WithArmpodf(value RegisterCacrrFieldArm_podfEnumType) RegisterCacrrValue {
	return (v &^ RegisterCacrrFieldArmpodfMask) | ((RegisterCacrrValue(value) << RegisterCacrrFieldArmpodfShift) & RegisterCacrrFieldArmpodfMask)
}

// WriteComplete reports whether the last write to the register has
// completed: CDHIPR.ARM_PODF_BUSY is clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterCacrrType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 56)))&0x10000 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (CDHIPR.ARM_PODF_BUSY is clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterCacrrType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 56)))&0x10000 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterCacrrType) StoreAndWait(value uint32) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterCbcdrType CCM Bus Clock Divider Register
type RegisterCbcdrType uint32

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCbcdrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterCbcdrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits sets the bits in mask and waits for the write to complete.
func (r *RegisterCbcdrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
	r.WaitWrite()
}

// ClearBits clears the bits in mask and waits for the write to complete.
func (r *RegisterCbcdrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
	r.WaitWrite()
}

func (r *RegisterCbcdrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCbcdrFieldSemc_clk_selEnumType bool

const (
	// RegisterCbcdrFieldSemcclkselEnumSemc_clk_sel_0 Periph_clk output will be used as SEMC clock root
	RegisterCbcdrFieldSemcclkselEnumSemc_clk_sel_0 RegisterCbcdrFieldSemc_clk_selEnumType = false

	// RegisterCbcdrFieldSemcclkselEnumSemc_clk_sel_1 SEMC alternative clock will be used as SEMC clock root
	RegisterCbcdrFieldSemcclkselEnumSemc_clk_sel_1 RegisterCbcdrFieldSemc_clk_selEnumType = true

	RegisterCbcdrFieldSemcclkselShift = 6
	RegisterCbcdrFieldSemcclkselMask  = 0x40
)

// GetSemcclksel SEMC clock source select
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCbcdrType) GetSemcclksel() RegisterCbcdrFieldSemc_clk_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCbcdrFieldSemcclkselMask) != 0
}

// SetSemcclksel SEMC clock source select
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCbcdrType) SetSemcclksel(value RegisterCbcdrFieldSemc_clk_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCbcdrFieldSemcclkselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCbcdrFieldSemcclkselMask)
	}
	r.WaitWrite()
}

type RegisterCbcdrFieldSemc_alt_clk_selEnumType bool

const (
	// RegisterCbcdrFieldSemcaltclkselEnumSemc_alt_clk_sel_0 PLL2 PFD2 will be selected as alternative clock for SEMC root clock
	RegisterCbcdrFieldSemcaltclkselEnumSemc_alt_clk_sel_0 RegisterCbcdrFieldSemc_alt_clk_selEnumType = false

	// RegisterCbcdrFieldSemcaltclkselEnumSemc_alt_clk_sel_1 PLL3 PFD1 will be selected as alternative clock for SEMC root clock
	RegisterCbcdrFieldSemcaltclkselEnumSemc_alt_clk_sel_1 RegisterCbcdrFieldSemc_alt_clk_selEnumType = true

	RegisterCbcdrFieldSemcaltclkselShift = 7
	RegisterCbcdrFieldSemcaltclkselMask  = 0x80
)

// GetSemcaltclksel SEMC alternative clock select
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCbcdrType) GetSemcaltclksel() RegisterCbcdrFieldSemc_alt_clk_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCbcdrFieldSemcaltclkselMask) != 0
}

// SetSemcaltclksel SEMC alternative clock select
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCbcdrType) SetSemcaltclksel(value RegisterCbcdrFieldSemc_alt_clk_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCbcdrFieldSemcaltclkselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCbcdrFieldSemcaltclkselMask)
	}
	r.WaitWrite()
}

type RegisterCbcdrFieldIpg_podfEnumType uint8

const (
	// RegisterCbcdrFieldIpgpodfEnumIpg_podf_0 divide by 1
	RegisterCbcdrFieldIpgpodfEnumIpg_podf_0 RegisterCbcdrFieldIpg_podfEnumType = 0x0

	// RegisterCbcdrFieldIpgpodfEnumIpg_podf_1 divide by 2
	RegisterCbcdrFieldIpgpodfEnumIpg_podf_1 RegisterCbcdrFieldIpg_podfEnumType = 0x1

	// RegisterCbcdrFieldIpgpodfEnumIpg_podf_2 divide by 3
	RegisterCbcdrFieldIpgpodfEnumIpg_podf_2 RegisterCbcdrFieldIpg_podfEnumType = 0x2

	// RegisterCbcdrFieldIpgpodfEnumIpg_podf_3 divide by 4
	RegisterCbcdrFieldIpgpodfEnumIpg_podf_3 RegisterCbcdrFieldIpg_podfEnumType = 0x3

	RegisterCbcdrFieldIpgpodfShift = 8
	RegisterCbcdrFieldIpgpodfMask  = 0x300
)

// GetIpgpodf Divider for ipg podf.
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCbcdrType) GetIpgpodf() RegisterCbcdrFieldIpg_podfEnumType {
	return RegisterCbcdrFieldIpg_podfEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCbcdrFieldIpgpodfMask) >> RegisterCbcdrFieldIpgpodfShift)
}

// SetIpgpodf Divider for ipg podf.
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCbcdrType) SetIpgpodf(value RegisterCbcdrFieldIpg_podfEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCbcdrFieldIpgpodfMask)|(uint32(value)<<RegisterCbcdrFieldIpgpodfShift))
	r.WaitWrite()
}

type RegisterCbcdrFieldAhb_podfEnumType uint8

const (
	// RegisterCbcdrFieldAhbpodfEnumAhb_podf_0 divide by 1
	RegisterCbcdrFieldAhbpodfEnumAhb_podf_0 RegisterCbcdrFieldAhb_podfEnumType = 0x0

	// RegisterCbcdrFieldAhbpodfEnumAhb_podf_1 divide by 2
	RegisterCbcdrFieldAhbpodfEnumAhb_podf_1 RegisterCbcdrFieldAhb_podfEnumType = 0x1

	// RegisterCbcdrFieldAhbpodfEnumAhb_podf_2 divide by 3
	RegisterCbcdrFieldAhbpodfEnumAhb_podf_2 RegisterCbcdrFieldAhb_podfEnumType = 0x2

	// RegisterCbcdrFieldAhbpodfEnumAhb_podf_3 divide by 4
	RegisterCbcdrFieldAhbpodfEnumAhb_podf_3 RegisterCbcdrFieldAhb_podfEnumType = 0x3

	// RegisterCbcdrFieldAhbpodfEnumAhb_podf_4 divide by 5
	RegisterCbcdrFieldAhbpodfEnumAhb_podf_4 RegisterCbcdrFieldAhb_podfEnumType = 0x4

	// RegisterCbcdrFieldAhbpodfEnumAhb_podf_5 divide by 6
	RegisterCbcdrFieldAhbpodfEnumAhb_podf_5 RegisterCbcdrFieldAhb_podfEnumType = 0x5

	// RegisterCbcdrFieldAhbpodfEnumAhb_podf_6 divide by 7
	RegisterCbcdrFieldAhbpodfEnumAhb_podf_6 RegisterCbcdrFieldAhb_podfEnumType = 0x6

	// RegisterCbcdrFieldAhbpodfEnumAhb_podf_7 divide by 8
	RegisterCbcdrFieldAhbpodfEnumAhb_podf_7 RegisterCbcdrFieldAhb_podfEnumType = 0x7

	RegisterCbcdrFieldAhbpodfShift = 10
	RegisterCbcdrFieldAhbpodfMask  = 0x1c00
)

// GetAhbpodf Divider for AHB PODF
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCbcdrType) GetAhbpodf() RegisterCbcdrFieldAhb_podfEnumType {
	return RegisterCbcdrFieldAhb_podfEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCbcdrFieldAhbpodfMask) >> RegisterCbcdrFieldAhbpodfShift)
}

// SetAhbpodf Divider for AHB PODF
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCbcdrType) SetAhbpodf(value RegisterCbcdrFieldAhb_podfEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCbcdrFieldAhbpodfMask)|(uint32(value)<<RegisterCbcdrFieldAhbpodfShift))
	r.WaitWrite()
}

type RegisterCbcdrFieldSemc_podfEnumType uint8

const (
	// RegisterCbcdrFieldSemcpodfEnumSemc_podf_0 divide by 1
	RegisterCbcdrFieldSemcpodfEnumSemc_podf_0 RegisterCbcdrFieldSemc_podfEnumType = 0x0

	// RegisterCbcdrFieldSemcpodfEnumSemc_podf_1 divide by 2
	RegisterCbcdrFieldSemcpodfEnumSemc_podf_1 RegisterCbcdrFieldSemc_podfEnumType = 0x1

	// RegisterCbcdrFieldSemcpodfEnumSemc_podf_2 divide by 3
	RegisterCbcdrFieldSemcpodfEnumSemc_podf_2 RegisterCbcdrFieldSemc_podfEnumType = 0x2

	// RegisterCbcdrFieldSemcpodfEnumSemc_podf_3 divide by 4
	RegisterCbcdrFieldSemcpodfEnumSemc_podf_3 RegisterCbcdrFieldSemc_podfEnumType = 0x3

	// RegisterCbcdrFieldSemcpodfEnumSemc_podf_4 divide by 5
	RegisterCbcdrFieldSemcpodfEnumSemc_podf_4 RegisterCbcdrFieldSemc_podfEnumType = 0x4

	// RegisterCbcdrFieldSemcpodfEnumSemc_podf_5 divide by 6
	RegisterCbcdrFieldSemcpodfEnumSemc_podf_5 RegisterCbcdrFieldSemc_podfEnumType = 0x5

	// RegisterCbcdrFieldSemcpodfEnumSemc_podf_6 divide by 7
	RegisterCbcdrFieldSemcpodfEnumSemc_podf_6 RegisterCbcdrFieldSemc_podfEnumType = 0x6

	// RegisterCbcdrFieldSemcpodfEnumSemc_podf_7 divide by 8
	RegisterCbcdrFieldSemcpodfEnumSemc_podf_7 RegisterCbcdrFieldSemc_podfEnumType = 0x7

	RegisterCbcdrFieldSemcpodfShift = 16
	RegisterCbcdrFieldSemcpodfMask  = 0x70000
)

// GetSemcpodf Post divider for SEMC clock
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCbcdrType) GetSemcpodf() RegisterCbcdrFieldSemc_podfEnumType {
	return RegisterCbcdrFieldSemc_podfEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCbcdrFieldSemcpodfMask) >> RegisterCbcdrFieldSemcpodfShift)
}

// SetSemcpodf Post divider for SEMC clock
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCbcdrType) SetSemcpodf(value RegisterCbcdrFieldSemc_podfEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCbcdrFieldSemcpodfMask)|(uint32(value)<<RegisterCbcdrFieldSemcpodfShift))
	r.WaitWrite()
}

type RegisterCbcdrFieldPeriph_clk_selEnumType bool

const (
	// RegisterCbcdrFieldPeriphclkselEnumPeriph_clk_sel_0 derive clock from pre_periph_clk_sel
	RegisterCbcdrFieldPeriphclkselEnumPeriph_clk_sel_0 RegisterCbcdrFieldPeriph_clk_selEnumType = false

	// RegisterCbcdrFieldPeriphclkselEnumPeriph_clk_sel_1 derive clock from periph_clk2_clk_divided
	RegisterCbcdrFieldPeriphclkselEnumPeriph_clk_sel_1 RegisterCbcdrFieldPeriph_clk_selEnumType = true

	RegisterCbcdrFieldPeriphclkselShift = 25
	RegisterCbcdrFieldPeriphclkselMask  = 0x2000000
)

// GetPeriphclksel Selector for peripheral main clock
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCbcdrType) GetPeriphclksel() RegisterCbcdrFieldPeriph_clk_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCbcdrFieldPeriphclkselMask) != 0
}

// SetPeriphclksel Selector for peripheral main clock
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCbcdrType) SetPeriphclksel(value RegisterCbcdrFieldPeriph_clk_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCbcdrFieldPeriphclkselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCbcdrFieldPeriphclkselMask)
	}
	r.WaitWrite()
}

type RegisterCbcdrFieldPeriph_clk2_podfEnumType uint8

const (
	// RegisterCbcdrFieldPeriphclk2podfEnumPeriph_clk2_podf_0 divide by 1
	RegisterCbcdrFieldPeriphclk2podfEnumPeriph_clk2_podf_0 RegisterCbcdrFieldPeriph_clk2_podfEnumType = 0x0

	// RegisterCbcdrFieldPeriphclk2podfEnumPeriph_clk2_podf_1 divide by 2
	RegisterCbcdrFieldPeriphclk2podfEnumPeriph_clk2_podf_1 RegisterCbcdrFieldPeriph_clk2_podfEnumType = 0x1

	// RegisterCbcdrFieldPeriphclk2podfEnumPeriph_clk2_podf_2 divide by 3
	RegisterCbcdrFieldPeriphclk2podfEnumPeriph_clk2_podf_2 RegisterCbcdrFieldPeriph_clk2_podfEnumType = 0x2

	// RegisterCbcdrFieldPeriphclk2podfEnumPeriph_clk2_podf_3 divide by 4
	RegisterCbcdrFieldPeriphclk2podfEnumPeriph_clk2_podf_3 RegisterCbcdrFieldPeriph_clk2_podfEnumType = 0x3

	// RegisterCbcdrFieldPeriphclk2podfEnumPeriph_clk2_podf_4 divide by 5
	RegisterCbcdrFieldPeriphclk2podfEnumPeriph_clk2_podf_4 RegisterCbcdrFieldPeriph_clk2_podfEnumType = 0x4

	// RegisterCbcdrFieldPeriphclk2podfEnumPeriph_clk2_podf_5 divide by 6
	RegisterCbcdrFieldPeriphclk2podfEnumPeriph_clk2_podf_5 RegisterCbcdrFieldPeriph_clk2_podfEnumType = 0x5

	// RegisterCbcdrFieldPeriphclk2podfEnumPeriph_clk2_podf_6 divide by 7
	RegisterCbcdrFieldPeriphclk2podfEnumPeriph_clk2_podf_6 RegisterCbcdrFieldPeriph_clk2_podfEnumType = 0x6

	// RegisterCbcdrFieldPeriphclk2podfEnumPeriph_clk2_podf_7 divide by 8
	RegisterCbcdrFieldPeriphclk2podfEnumPeriph_clk2_podf_7 RegisterCbcdrFieldPeriph_clk2_podfEnumType = 0x7

	RegisterCbcdrFieldPeriphclk2podfShift = 27
	RegisterCbcdrFieldPeriphclk2podfMask  = 0x38000000
)

// GetPeriphclk2podf Divider for periph_clk2_podf.
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCbcdrType) GetPeriphclk2podf() RegisterCbcdrFieldPeriph_clk2_podfEnumType {
	return RegisterCbcdrFieldPeriph_clk2_podfEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCbcdrFieldPeriphclk2podfMask) >> RegisterCbcdrFieldPeriphclk2podfShift)
}

// SetPeriphclk2podf Divider for periph_clk2_podf.
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCbcdrType) SetPeriphclk2podf(value RegisterCbcdrFieldPeriph_clk2_podfEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCbcdrFieldPeriphclk2podfMask)|(uint32(value)<<RegisterCbcdrFieldPeriphclk2podfShift))
	r.WaitWrite()
}

// RegisterCbcdrValue is a whole value of the CBCDR register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterCbcdrValue uint32

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterCbcdrType) LoadValue() RegisterCbcdrValue {
	return RegisterCbcdrValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterCbcdrType) StoreValue(v RegisterCbcdrValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
	r.WaitWrite()
}

// GetSemcclksel returns the SEMC_CLK_SEL field of v.
func (v RegisterCbcdrValue) GetSemcclksel() RegisterCbcdrFieldSemc_clk_selEnumType {
	return RegisterCbcdrFieldSemc_clk_selEnumType(v&RegisterCbcdrFieldSemcclkselMask != 0)
}

// WithSemcclksel returns v with the SEMC_CLK_SEL field set to value.
func (v RegisterCbcdrValue) WithSemcclksel(value RegisterCbcdrFieldSemc_clk_selEnumType) RegisterCbcdrValue {
	if value {
		return v | RegisterCbcdrFieldSemcclkselMask
	}
	return v &^ RegisterCbcdrFieldSemcclkselMask
}

// GetSemcaltclksel returns the SEMC_ALT_CLK_SEL field of v.
func (v RegisterCbcdrValue) GetSemcaltclksel() RegisterCbcdrFieldSemc_alt_clk_selEnumType {
	return RegisterCbcdrFieldSemc_alt_clk_selEnumType(v&RegisterCbcdrFieldSemcaltclkselMask != 0)
}

// WithSemcaltclksel returns v with the SEMC_ALT_CLK_SEL field set to value.
func (v RegisterCbcdrValue) WithSemcaltclksel(value RegisterCbcdrFieldSemc_alt_clk_selEnumType) RegisterCbcdrValue {
	if value {
		return v | RegisterCbcdrFieldSemcaltclkselMask
	}
	return v &^ RegisterCbcdrFieldSemcaltclkselMask
}

// GetIpgpodf returns the IPG_PODF field of v.
func (v RegisterCbcdrValue) GetIpgpodf() RegisterCbcdrFieldIpg_podfEnumType {
	return RegisterCbcdrFieldIpg_podfEnumType((v & RegisterCbcdrFieldIpgpodfMask) >> RegisterCbcdrFieldIpgpodfShift)
}

// WithIpgpodf returns v with the IPG_PODF field set to value.
func (v RegisterCbcdrValue) WithIpgpodf(value RegisterCbcdrFieldIpg_podfEnumType) RegisterCbcdrValue {
	return (v &^ RegisterCbcdrFieldIpgpodfMask) | ((RegisterCbcdrValue(value) << RegisterCbcdrFieldIpgpodfShift) & RegisterCbcdrFieldIpgpodfMask)
}

// GetAhbpodf returns the AHB_PODF field of v.
func (v RegisterCbcdrValue) GetAhbpodf() RegisterCbcdrFieldAhb_podfEnumType {
	return RegisterCbcdrFieldAhb_podfEnumType((v & RegisterCbcdrFieldAhbpodfMask) >> RegisterCbcdrFieldAhbpodfShift)
}

// WithAhbpodf returns v with the AHB_PODF field set to value.
func (v RegisterCbcdrValue) WithAhbpodf(value RegisterCbcdrFieldAhb_podfEnumType) RegisterCbcdrValue {
	return (v &^ RegisterCbcdrFieldAhbpodfMask) | ((RegisterCbcdrValue(value) << RegisterCbcdrFieldAhbpodfShift) & RegisterCbcdrFieldAhbpodfMask)
}

// GetSemcpodf returns the SEMC_PODF field of v.
func (v RegisterCbcdrValue) GetSemcpodf() RegisterCbcdrFieldSemc_podfEnumType {
	return RegisterCbcdrFieldSemc_podfEnumType((v & RegisterCbcdrFieldSemcpodfMask) >> RegisterCbcdrFieldSemcpodfShift)
}

// WithSemcpodf returns v with the SEMC_PODF field set to value.
func (v RegisterCbcdrValue) WithSemcpodf(value RegisterCbcdrFieldSemc_podfEnumType) RegisterCbcdrValue {
	return (v &^ RegisterCbcdrFieldSemcpodfMask) | ((RegisterCbcdrValue(value) << RegisterCbcdrFieldSemcpodfShift) & RegisterCbcdrFieldSemcpodfMask)
}

// GetPeriphclksel returns the PERIPH_CLK_SEL field of v.
func (v RegisterCbcdrValue) GetPeriphclksel() RegisterCbcdrFieldPeriph_clk_selEnumType {
	return RegisterCbcdrFieldPeriph_clk_selEnumType(v&RegisterCbcdrFieldPeriphclkselMask != 0)
}

// WithPeriphclksel returns v with the PERIPH_CLK_SEL field set to value.
func (v RegisterCbcdrValue) WithPeriphclksel(value RegisterCbcdrFieldPeriph_clk_selEnumType) RegisterCbcdrValue {
	if value {
		return v | RegisterCbcdrFieldPeriphclkselMask
	}
	return v &^ RegisterCbcdrFieldPeriphclkselMask
}

// GetPeriphclk2podf returns the PERIPH_CLK2_PODF field of v.
func (v RegisterCbcdrValue) GetPeriphclk2podf() RegisterCbcdrFieldPeriph_clk2_podfEnumType {
	return RegisterCbcdrFieldPeriph_clk2_podfEnumType((v & RegisterCbcdrFieldPeriphclk2podfMask) >> RegisterCbcdrFieldPeriphclk2podfShift)
}

// WithPeriphclk2podf returns v with the PERIPH_CLK2_PODF field set to value.
func (v RegisterCbcdrValue) WithPeriphclk2podf(value RegisterCbcdrFieldPeriph_clk2_podfEnumType) RegisterCbcdrValue {
	return (v &^ RegisterCbcdrFieldPeriphclk2podfMask) | ((RegisterCbcdrValue(value) << RegisterCbcdrFieldPeriphclk2podfShift) & RegisterCbcdrFieldPeriphclk2podfMask)
}

// WriteComplete reports whether the last write to the register has
// completed: CDHIPR.{SEMC_PODF_BUSY, AHB_PODF_BUSY, PERIPH_CLK_SEL_BUSY} are clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterCbcdrType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 52)))&0x23 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (CDHIPR.{SEMC_PODF_BUSY, AHB_PODF_BUSY, PERIPH_CLK_SEL_BUSY} are clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterCbcdrType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 52)))&0x23 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterCbcdrType) StoreAndWait(value uint32) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterCbcmrType CCM Bus Clock Multiplexer Register
type RegisterCbcmrType uint32

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCbcmrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterCbcmrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits sets the bits in mask and waits for the write to complete.
func (r *RegisterCbcmrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
	r.WaitWrite()
}

// ClearBits clears the bits in mask and waits for the write to complete.
func (r *RegisterCbcmrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
	r.WaitWrite()
}

func (r *RegisterCbcmrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCbcmrFieldLpspi_clk_selEnumType uint8

const (
	// RegisterCbcmrFieldLpspiclkselEnumLpspi_clk_sel_0 derive clock from PLL3 PFD1 clk
	RegisterCbcmrFieldLpspiclkselEnumLpspi_clk_sel_0 RegisterCbcmrFieldLpspi_clk_selEnumType = 0x0

	// RegisterCbcmrFieldLpspiclkselEnumLpspi_clk_sel_1 derive clock from PLL3 PFD0
	RegisterCbcmrFieldLpspiclkselEnumLpspi_clk_sel_1 RegisterCbcmrFieldLpspi_clk_selEnumType = 0x1

	// RegisterCbcmrFieldLpspiclkselEnumLpspi_clk_sel_2 derive clock from PLL2
	RegisterCbcmrFieldLpspiclkselEnumLpspi_clk_sel_2 RegisterCbcmrFieldLpspi_clk_selEnumType = 0x2

	// RegisterCbcmrFieldLpspiclkselEnumLpspi_clk_sel_3 derive clock from PLL2 PFD2
	RegisterCbcmrFieldLpspiclkselEnumLpspi_clk_sel_3 RegisterCbcmrFieldLpspi_clk_selEnumType = 0x3

	RegisterCbcmrFieldLpspiclkselShift = 4
	RegisterCbcmrFieldLpspiclkselMask  = 0x30
)

// GetLpspiclksel Selector for lpspi clock multiplexer
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCbcmrType) GetLpspiclksel() RegisterCbcmrFieldLpspi_clk_selEnumType {
	return RegisterCbcmrFieldLpspi_clk_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCbcmrFieldLpspiclkselMask) >> RegisterCbcmrFieldLpspiclkselShift)
}

// SetLpspiclksel Selector for lpspi clock multiplexer
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCbcmrType) SetLpspiclksel(value RegisterCbcmrFieldLpspi_clk_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCbcmrFieldLpspiclkselMask)|(uint32(value)<<RegisterCbcmrFieldLpspiclkselShift))
	r.WaitWrite()
}

type RegisterCbcmrFieldFlexspi2_clk_selEnumType uint8

const (
	// RegisterCbcmrFieldFlexspi2clkselEnumFlexspi2_clk_sel_0 derive clock from PLL2 PFD2
	RegisterCbcmrFieldFlexspi2clkselEnumFlexspi2_clk_sel_0 RegisterCbcmrFieldFlexspi2_clk_selEnumType = 0x0

	// RegisterCbcmrFieldFlexspi2clkselEnumFlexspi2_clk_sel_1 derive clock from PLL3 PFD0
	RegisterCbcmrFieldFlexspi2clkselEnumFlexspi2_clk_sel_1 RegisterCbcmrFieldFlexspi2_clk_selEnumType = 0x1

	// RegisterCbcmrFieldFlexspi2clkselEnumFlexspi2_clk_sel_2 derive clock from PLL3 PFD1
	RegisterCbcmrFieldFlexspi2clkselEnumFlexspi2_clk_sel_2 RegisterCbcmrFieldFlexspi2_clk_selEnumType = 0x2

	// RegisterCbcmrFieldFlexspi2clkselEnumFlexspi2_clk_sel_3 derive clock from PLL2 (pll2_main_clk)
	RegisterCbcmrFieldFlexspi2clkselEnumFlexspi2_clk_sel_3 RegisterCbcmrFieldFlexspi2_clk_selEnumType = 0x3

	RegisterCbcmrFieldFlexspi2clkselShift = 8
	RegisterCbcmrFieldFlexspi2clkselMask  = 0x300
)

// GetFlexspi2clksel Selector for flexspi2 clock multiplexer
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCbcmrType) GetFlexspi2clksel() RegisterCbcmrFieldFlexspi2_clk_selEnumType {
	return RegisterCbcmrFieldFlexspi2_clk_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCbcmrFieldFlexspi2clkselMask) >> RegisterCbcmrFieldFlexspi2clkselShift)
}

// SetFlexspi2clksel Selector for flexspi2 clock multiplexer
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCbcmrType) SetFlexspi2clksel(value RegisterCbcmrFieldFlexspi2_clk_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCbcmrFieldFlexspi2clkselMask)|(uint32(value)<<RegisterCbcmrFieldFlexspi2clkselShift))
	r.WaitWrite()
}

type RegisterCbcmrFieldPeriph_clk2_selEnumType uint8

const (
	// RegisterCbcmrFieldPeriphclk2selEnumPeriph_clk2_sel_0 derive clock from pll3_sw_clk
	RegisterCbcmrFieldPeriphclk2selEnumPeriph_clk2_sel_0 RegisterCbcmrFieldPeriph_clk2_selEnumType = 0x0

	// RegisterCbcmrFieldPeriphclk2selEnumPeriph_clk2_sel_1 derive clock from osc_clk (pll1_ref_clk)
	RegisterCbcmrFieldPeriphclk2selEnumPeriph_clk2_sel_1 RegisterCbcmrFieldPeriph_clk2_selEnumType = 0x1

	// RegisterCbcmrFieldPeriphclk2selEnumPeriph_clk2_sel_2 derive clock from pll2_bypass_clk
	RegisterCbcmrFieldPeriphclk2selEnumPeriph_clk2_sel_2 RegisterCbcmrFieldPeriph_clk2_selEnumType = 0x2

	RegisterCbcmrFieldPeriphclk2selShift = 12
	RegisterCbcmrFieldPeriphclk2selMask  = 0x3000
)

// GetPeriphclk2sel Selector for peripheral clk2 clock multiplexer
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCbcmrType) GetPeriphclk2sel() RegisterCbcmrFieldPeriph_clk2_selEnumType {
	return RegisterCbcmrFieldPeriph_clk2_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCbcmrFieldPeriphclk2selMask) >> RegisterCbcmrFieldPeriphclk2selShift)
}

// SetPeriphclk2sel Selector for peripheral clk2 clock multiplexer
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCbcmrType) SetPeriphclk2sel(value RegisterCbcmrFieldPeriph_clk2_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCbcmrFieldPeriphclk2selMask)|(uint32(value)<<RegisterCbcmrFieldPeriphclk2selShift))
	r.WaitWrite()
}

type RegisterCbcmrFieldTrace_clk_selEnumType uint8

const (
	// RegisterCbcmrFieldTraceclkselEnumTrace_clk_sel_0 derive clock from PLL2
	RegisterCbcmrFieldTraceclkselEnumTrace_clk_sel_0 RegisterCbcmrFieldTrace_clk_selEnumType = 0x0

	// RegisterCbcmrFieldTraceclkselEnumTrace_clk_sel_1 derive clock from PLL2 PFD2
	RegisterCbcmrFieldTraceclkselEnumTrace_clk_sel_1 RegisterCbcmrFieldTrace_clk_selEnumType = 0x1

	// RegisterCbcmrFieldTraceclkselEnumTrace_clk_sel_2 derive clock from PLL2 PFD0
	RegisterCbcmrFieldTraceclkselEnumTrace_clk_sel_2 RegisterCbcmrFieldTrace_clk_selEnumType = 0x2

	// RegisterCbcmrFieldTraceclkselEnumTrace_clk_sel_3 derive clock from PLL2 PFD1
	RegisterCbcmrFieldTraceclkselEnumTrace_clk_sel_3 RegisterCbcmrFieldTrace_clk_selEnumType = 0x3

	RegisterCbcmrFieldTraceclkselShift = 14
	RegisterCbcmrFieldTraceclkselMask  = 0xc000
)

// GetTraceclksel Selector for Trace clock multiplexer
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCbcmrType) GetTraceclksel() RegisterCbcmrFieldTrace_clk_selEnumType {
	return RegisterCbcmrFieldTrace_clk_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCbcmrFieldTraceclkselMask) >> RegisterCbcmrFieldTraceclkselShift)
}

// SetTraceclksel Selector for Trace clock multiplexer
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCbcmrType) SetTraceclksel(value RegisterCbcmrFieldTrace_clk_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCbcmrFieldTraceclkselMask)|(uint32(value)<<RegisterCbcmrFieldTraceclkselShift))
	r.WaitWrite()
}

type RegisterCbcmrFieldPre_periph_clk_selEnumType uint8

const (
	// RegisterCbcmrFieldPreperiphclkselEnumPre_periph_clk_sel_0 derive clock from PLL2
	RegisterCbcmrFieldPreperiphclkselEnumPre_periph_clk_sel_0 RegisterCbcmrFieldPre_periph_clk_selEnumType = 0x0

	// RegisterCbcmrFieldPreperiphclkselEnumPre_periph_clk_sel_1 derive clock from PLL2 PFD2
	RegisterCbcmrFieldPreperiphclkselEnumPre_periph_clk_sel_1 RegisterCbcmrFieldPre_periph_clk_selEnumType = 0x1

	// RegisterCbcmrFieldPreperiphclkselEnumPre_periph_clk_sel_2 derive clock from PLL2 PFD0
	RegisterCbcmrFieldPreperiphclkselEnumPre_periph_clk_sel_2 RegisterCbcmrFieldPre_periph_clk_selEnumType = 0x2

	// RegisterCbcmrFieldPreperiphclkselEnumPre_periph_clk_sel_3 derive clock from divided PLL1
	RegisterCbcmrFieldPreperiphclkselEnumPre_periph_clk_sel_3 RegisterCbcmrFieldPre_periph_clk_selEnumType = 0x3

	RegisterCbcmrFieldPreperiphclkselShift = 18
	RegisterCbcmrFieldPreperiphclkselMask  = 0xc0000
)

// GetPreperiphclksel Selector for pre_periph clock multiplexer
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCbcmrType) GetPreperiphclksel() RegisterCbcmrFieldPre_periph_clk_selEnumType {
	return RegisterCbcmrFieldPre_periph_clk_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCbcmrFieldPreperiphclkselMask) >> RegisterCbcmrFieldPreperiphclkselShift)
}

// SetPreperiphclksel Selector for pre_periph clock multiplexer
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCbcmrType) SetPreperiphclksel(value RegisterCbcmrFieldPre_periph_clk_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCbcmrFieldPreperiphclkselMask)|(uint32(value)<<RegisterCbcmrFieldPreperiphclkselShift))
	r.WaitWrite()
}

type RegisterCbcmrFieldLcdif_podfEnumType uint8

const (
	// RegisterCbcmrFieldLcdifpodfEnumLcdif_podf_0 divide by 1
	RegisterCbcmrFieldLcdifpodfEnumLcdif_podf_0 RegisterCbcmrFieldLcdif_podfEnumType = 0x0

	// RegisterCbcmrFieldLcdifpodfEnumLcdif_podf_1 divide by 2
	RegisterCbcmrFieldLcdifpodfEnumLcdif_podf_1 RegisterCbcmrFieldLcdif_podfEnumType = 0x1

	// RegisterCbcmrFieldLcdifpodfEnumLcdif_podf_2 divide by 3
	RegisterCbcmrFieldLcdifpodfEnumLcdif_podf_2 RegisterCbcmrFieldLcdif_podfEnumType = 0x2

	// RegisterCbcmrFieldLcdifpodfEnumLcdif_podf_3 divide by 4
	RegisterCbcmrFieldLcdifpodfEnumLcdif_podf_3 RegisterCbcmrFieldLcdif_podfEnumType = 0x3

	// RegisterCbcmrFieldLcdifpodfEnumLcdif_podf_4 divide by 5
	RegisterCbcmrFieldLcdifpodfEnumLcdif_podf_4 RegisterCbcmrFieldLcdif_podfEnumType = 0x4

	// RegisterCbcmrFieldLcdifpodfEnumLcdif_podf_5 divide by 6
	RegisterCbcmrFieldLcdifpodfEnumLcdif_podf_5 RegisterCbcmrFieldLcdif_podfEnumType = 0x5

	// RegisterCbcmrFieldLcdifpodfEnumLcdif_podf_6 divide by 7
	RegisterCbcmrFieldLcdifpodfEnumLcdif_podf_6 RegisterCbcmrFieldLcdif_podfEnumType = 0x6

	// RegisterCbcmrFieldLcdifpodfEnumLcdif_podf_7 divide by 8
	RegisterCbcmrFieldLcdifpodfEnumLcdif_podf_7 RegisterCbcmrFieldLcdif_podfEnumType = 0x7

	RegisterCbcmrFieldLcdifpodfShift = 23
	RegisterCbcmrFieldLcdifpodfMask  = 0x3800000
)

// GetLcdifpodf Post-divider for LCDIF clock.
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCbcmrType) GetLcdifpodf() RegisterCbcmrFieldLcdif_podfEnumType {
	return RegisterCbcmrFieldLcdif_podfEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCbcmrFieldLcdifpodfMask) >> RegisterCbcmrFieldLcdifpodfShift)
}

// SetLcdifpodf Post-divider for LCDIF clock.
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCbcmrType) SetLcdifpodf(value RegisterCbcmrFieldLcdif_podfEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCbcmrFieldLcdifpodfMask)|(uint32(value)<<RegisterCbcmrFieldLcdifpodfShift))
	r.WaitWrite()
}

type RegisterCbcmrFieldLpspi_podfEnumType uint8

const (
	// RegisterCbcmrFieldLpspipodfEnumLpspi_podf_0 divide by 1
	RegisterCbcmrFieldLpspipodfEnumLpspi_podf_0 RegisterCbcmrFieldLpspi_podfEnumType = 0x0

	// RegisterCbcmrFieldLpspipodfEnumLpspi_podf_1 divide by 2
	RegisterCbcmrFieldLpspipodfEnumLpspi_podf_1 RegisterCbcmrFieldLpspi_podfEnumType = 0x1

	// RegisterCbcmrFieldLpspipodfEnumLpspi_podf_2 divide by 3
	RegisterCbcmrFieldLpspipodfEnumLpspi_podf_2 RegisterCbcmrFieldLpspi_podfEnumType = 0x2

	// RegisterCbcmrFieldLpspipodfEnumLpspi_podf_3 divide by 4
	RegisterCbcmrFieldLpspipodfEnumLpspi_podf_3 RegisterCbcmrFieldLpspi_podfEnumType = 0x3

	// RegisterCbcmrFieldLpspipodfEnumLpspi_podf_4 divide by 5
	RegisterCbcmrFieldLpspipodfEnumLpspi_podf_4 RegisterCbcmrFieldLpspi_podfEnumType = 0x4

	// RegisterCbcmrFieldLpspipodfEnumLpspi_podf_5 divide by 6
	RegisterCbcmrFieldLpspipodfEnumLpspi_podf_5 RegisterCbcmrFieldLpspi_podfEnumType = 0x5

	// RegisterCbcmrFieldLpspipodfEnumLpspi_podf_6 divide by 7
	RegisterCbcmrFieldLpspipodfEnumLpspi_podf_6 RegisterCbcmrFieldLpspi_podfEnumType = 0x6

	// RegisterCbcmrFieldLpspipodfEnumLpspi_podf_7 divide by 8
	RegisterCbcmrFieldLpspipodfEnumLpspi_podf_7 RegisterCbcmrFieldLpspi_podfEnumType = 0x7

	RegisterCbcmrFieldLpspipodfShift = 26
	RegisterCbcmrFieldLpspipodfMask  = 0x1c000000
)

// GetLpspipodf Divider for LPSPI. Divider should be updated when output clock is gated.
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCbcmrType) GetLpspipodf() RegisterCbcmrFieldLpspi_podfEnumType {
	return RegisterCbcmrFieldLpspi_podfEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCbcmrFieldLpspipodfMask) >> RegisterCbcmrFieldLpspipodfShift)
}

// SetLpspipodf Divider for LPSPI. Divider should be updated when output clock is gated.
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCbcmrType) SetLpspipodf(value RegisterCbcmrFieldLpspi_podfEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCbcmrFieldLpspipodfMask)|(uint32(value)<<RegisterCbcmrFieldLpspipodfShift))
	r.WaitWrite()
}

type RegisterCbcmrFieldFlexspi2_podfEnumType uint8

const (
	// RegisterCbcmrFieldFlexspi2podfEnumFlexspi2_podf_0 divide by 1
	RegisterCbcmrFieldFlexspi2podfEnumFlexspi2_podf_0 RegisterCbcmrFieldFlexspi2_podfEnumType = 0x0

	// RegisterCbcmrFieldFlexspi2podfEnumFlexspi2_podf_1 divide by 2
	RegisterCbcmrFieldFlexspi2podfEnumFlexspi2_podf_1 RegisterCbcmrFieldFlexspi2_podfEnumType = 0x1

	// RegisterCbcmrFieldFlexspi2podfEnumFlexspi2_podf_2 divide by 3
	RegisterCbcmrFieldFlexspi2podfEnumFlexspi2_podf_2 RegisterCbcmrFieldFlexspi2_podfEnumType = 0x2

	// RegisterCbcmrFieldFlexspi2podfEnumFlexspi2_podf_3 divide by 4
	RegisterCbcmrFieldFlexspi2podfEnumFlexspi2_podf_3 RegisterCbcmrFieldFlexspi2_podfEnumType = 0x3

	// RegisterCbcmrFieldFlexspi2podfEnumFlexspi2_podf_4 divide by 5
	RegisterCbcmrFieldFlexspi2podfEnumFlexspi2_podf_4 RegisterCbcmrFieldFlexspi2_podfEnumType = 0x4

	// RegisterCbcmrFieldFlexspi2podfEnumFlexspi2_podf_5 divide by 6
	RegisterCbcmrFieldFlexspi2podfEnumFlexspi2_podf_5 RegisterCbcmrFieldFlexspi2_podfEnumType = 0x5

	// RegisterCbcmrFieldFlexspi2podfEnumFlexspi2_podf_6 divide by 7
	RegisterCbcmrFieldFlexspi2podfEnumFlexspi2_podf_6 RegisterCbcmrFieldFlexspi2_podfEnumType = 0x6

	// RegisterCbcmrFieldFlexspi2podfEnumFlexspi2_podf_7 divide by 8
	RegisterCbcmrFieldFlexspi2podfEnumFlexspi2_podf_7 RegisterCbcmrFieldFlexspi2_podfEnumType = 0x7

	RegisterCbcmrFieldFlexspi2podfShift = 29
	RegisterCbcmrFieldFlexspi2podfMask  = 0xe0000000
)

// GetFlexspi2podf Divider for flexspi2 clock root.
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCbcmrType) GetFlexspi2podf() RegisterCbcmrFieldFlexspi2_podfEnumType {
	return RegisterCbcmrFieldFlexspi2_podfEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCbcmrFieldFlexspi2podfMask) >> RegisterCbcmrFieldFlexspi2podfShift)
}

// SetFlexspi2podf Divider for flexspi2 clock root.
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCbcmrType) SetFlexspi2podf(value RegisterCbcmrFieldFlexspi2_podfEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCbcmrFieldFlexspi2podfMask)|(uint32(value)<<RegisterCbcmrFieldFlexspi2podfShift))
	r.WaitWrite()
}

// RegisterCbcmrValue is a whole value of the CBCMR register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterCbcmrValue uint32

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterCbcmrType) LoadValue() RegisterCbcmrValue {
	return RegisterCbcmrValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterCbcmrType) StoreValue(v RegisterCbcmrValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
	r.WaitWrite()
}

// GetLpspiclksel returns the LPSPI_CLK_SEL field of v.
func (v RegisterCbcmrValue) GetLpspiclksel() RegisterCbcmrFieldLpspi_clk_selEnumType {
	return RegisterCbcmrFieldLpspi_clk_selEnumType((v & RegisterCbcmrFieldLpspiclkselMask) >> RegisterCbcmrFieldLpspiclkselShift)
}

// WithLpspiclksel returns v with the LPSPI_CLK_SEL field set to value.
func (v RegisterCbcmrValue) WithLpspiclksel(value RegisterCbcmrFieldLpspi_clk_selEnumType) RegisterCbcmrValue {
	return (v &^ RegisterCbcmrFieldLpspiclkselMask) | ((RegisterCbcmrValue(value) << RegisterCbcmrFieldLpspiclkselShift) & RegisterCbcmrFieldLpspiclkselMask)
}

// GetFlexspi2clksel returns the FLEXSPI2_CLK_SEL field of v.
func (v RegisterCbcmrValue) GetFlexspi2clksel() RegisterCbcmrFieldFlexspi2_clk_selEnumType {
	return RegisterCbcmrFieldFlexspi2_clk_selEnumType((v & RegisterCbcmrFieldFlexspi2clkselMask) >> RegisterCbcmrFieldFlexspi2clkselShift)
}

// WithFlexspi2clksel returns v with the FLEXSPI2_CLK_SEL field set to value.
func (v RegisterCbcmrValue) WithFlexspi2clksel(value RegisterCbcmrFieldFlexspi2_clk_selEnumType) RegisterCbcmrValue {
	return (v &^ RegisterCbcmrFieldFlexspi2clkselMask) | ((RegisterCbcmrValue(value) << RegisterCbcmrFieldFlexspi2clkselShift) & RegisterCbcmrFieldFlexspi2clkselMask)
}

// GetPeriphclk2sel returns the PERIPH_CLK2_SEL field of v.
func (v RegisterCbcmrValue) GetPeriphclk2sel() RegisterCbcmrFieldPeriph_clk2_selEnumType {
	return RegisterCbcmrFieldPeriph_clk2_selEnumType((v & RegisterCbcmrFieldPeriphclk2selMask) >> RegisterCbcmrFieldPeriphclk2selShift)
}

// WithPeriphclk2sel returns v with the PERIPH_CLK2_SEL field set to value.
func (v RegisterCbcmrValue) WithPeriphclk2sel(value RegisterCbcmrFieldPeriph_clk2_selEnumType) RegisterCbcmrValue {
	return (v &^ RegisterCbcmrFieldPeriphclk2selMask) | ((RegisterCbcmrValue(value) << RegisterCbcmrFieldPeriphclk2selShift) & RegisterCbcmrFieldPeriphclk2selMask)
}

// GetTraceclksel returns the TRACE_CLK_SEL field of v.
func (v RegisterCbcmrValue) GetTraceclksel() RegisterCbcmrFieldTrace_clk_selEnumType {
	return RegisterCbcmrFieldTrace_clk_selEnumType((v & RegisterCbcmrFieldTraceclkselMask) >> RegisterCbcmrFieldTraceclkselShift)
}

// WithTraceclksel returns v with the TRACE_CLK_SEL field set to value.
func (v RegisterCbcmrValue) WithTraceclksel(value RegisterCbcmrFieldTrace_clk_selEnumType) RegisterCbcmrValue {
	return (v &^ RegisterCbcmrFieldTraceclkselMask) | ((RegisterCbcmrValue(value) << RegisterCbcmrFieldTraceclkselShift) & RegisterCbcmrFieldTraceclkselMask)
}

// GetPreperiphclksel returns the PRE_PERIPH_CLK_SEL field of v.
func (v RegisterCbcmrValue) GetPreperiphclksel() RegisterCbcmrFieldPre_periph_clk_selEnumType {
	return RegisterCbcmrFieldPre_periph_clk_selEnumType((v & RegisterCbcmrFieldPreperiphclkselMask) >> RegisterCbcmrFieldPreperiphclkselShift)
}

// WithPreperiphclksel returns v with the PRE_PERIPH_CLK_SEL field set to value.
func (v RegisterCbcmrValue) WithPreperiphclksel(value RegisterCbcmrFieldPre_periph_clk_selEnumType) RegisterCbcmrValue {
	return (v &^ RegisterCbcmrFieldPreperiphclkselMask) | ((RegisterCbcmrValue(value) << RegisterCbcmrFieldPreperiphclkselShift) & RegisterCbcmrFieldPreperiphclkselMask)
}

// GetLcdifpodf returns the LCDIF_PODF field of v.
func (v RegisterCbcmrValue) GetLcdifpodf() RegisterCbcmrFieldLcdif_podfEnumType {
	return RegisterCbcmrFieldLcdif_podfEnumType((v & RegisterCbcmrFieldLcdifpodfMask) >> RegisterCbcmrFieldLcdifpodfShift)
}

// WithLcdifpodf returns v with the LCDIF_PODF field set to value.
func (v RegisterCbcmrValue) WithLcdifpodf(value RegisterCbcmrFieldLcdif_podfEnumType) RegisterCbcmrValue {
	return (v &^ RegisterCbcmrFieldLcdifpodfMask) | ((RegisterCbcmrValue(value) << RegisterCbcmrFieldLcdifpodfShift) & RegisterCbcmrFieldLcdifpodfMask)
}

// GetLpspipodf returns the LPSPI_PODF field of v.
func (v RegisterCbcmrValue) GetLpspipodf() RegisterCbcmrFieldLpspi_podfEnumType {
	return RegisterCbcmrFieldLpspi_podfEnumType((v & RegisterCbcmrFieldLpspipodfMask) >> RegisterCbcmrFieldLpspipodfShift)
}

// WithLpspipodf returns v with the LPSPI_PODF field set to value.
func (v RegisterCbcmrValue) WithLpspipodf(value RegisterCbcmrFieldLpspi_podfEnumType) RegisterCbcmrValue {
	return (v &^ RegisterCbcmrFieldLpspipodfMask) | ((RegisterCbcmrValue(value) << RegisterCbcmrFieldLpspipodfShift) & RegisterCbcmrFieldLpspipodfMask)
}

// GetFlexspi2podf returns the FLEXSPI2_PODF field of v.
func (v RegisterCbcmrValue) GetFlexspi2podf() RegisterCbcmrFieldFlexspi2_podfEnumType {
	return RegisterCbcmrFieldFlexspi2_podfEnumType((v & RegisterCbcmrFieldFlexspi2podfMask) >> RegisterCbcmrFieldFlexspi2podfShift)
}

// WithFlexspi2podf returns v with the FLEXSPI2_PODF field set to value.
func (v RegisterCbcmrValue) WithFlexspi2podf(value RegisterCbcmrFieldFlexspi2_podfEnumType) RegisterCbcmrValue {
	return (v &^ RegisterCbcmrFieldFlexspi2podfMask) | ((RegisterCbcmrValue(value) << RegisterCbcmrFieldFlexspi2podfShift) & RegisterCbcmrFieldFlexspi2podfMask)
}

// WriteComplete reports whether the last write to the register has
// completed: CDHIPR.PERIPH2_CLK_SEL_BUSY is clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterCbcmrType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 48)))&0x8 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (CDHIPR.PERIPH2_CLK_SEL_BUSY is clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterCbcmrType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 48)))&0x8 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterCbcmrType) StoreAndWait(value uint32) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterCscmr1Type CCM Serial Clock Multiplexer Register 1
type RegisterCscmr1Type uint32

func (r *RegisterCscmr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCscmr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCscmr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCscmr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCscmr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCscmr1FieldPerclk_podfEnumType uint8

const (
	// RegisterCscmr1FieldPerclkpodfEnumDivide_1 Divide by 1
	RegisterCscmr1FieldPerclkpodfEnumDivide_1 RegisterCscmr1FieldPerclk_podfEnumType = 0x0

	// RegisterCscmr1FieldPerclkpodfEnumDivide_2 Divide by 2
	RegisterCscmr1FieldPerclkpodfEnumDivide_2 RegisterCscmr1FieldPerclk_podfEnumType = 0x1

	// RegisterCscmr1FieldPerclkpodfEnumDivide_3 Divide by 3
	RegisterCscmr1FieldPerclkpodfEnumDivide_3 RegisterCscmr1FieldPerclk_podfEnumType = 0x2

	// RegisterCscmr1FieldPerclkpodfEnumDivide_4 Divide by 4
	RegisterCscmr1FieldPerclkpodfEnumDivide_4 RegisterCscmr1FieldPerclk_podfEnumType = 0x3

	// RegisterCscmr1FieldPerclkpodfEnumDivide_5 Divide by 5
	RegisterCscmr1FieldPerclkpodfEnumDivide_5 RegisterCscmr1FieldPerclk_podfEnumType = 0x4

	// RegisterCscmr1FieldPerclkpodfEnumDivide_6 Divide by 6
	RegisterCscmr1FieldPerclkpodfEnumDivide_6 RegisterCscmr1FieldPerclk_podfEnumType = 0x5

	// RegisterCscmr1FieldPerclkpodfEnumDivide_7 Divide by 7
	RegisterCscmr1FieldPerclkpodfEnumDivide_7 RegisterCscmr1FieldPerclk_podfEnumType = 0x6

	// RegisterCscmr1FieldPerclkpodfEnumDivide_8 Divide by 8
	RegisterCscmr1FieldPerclkpodfEnumDivide_8 RegisterCscmr1FieldPerclk_podfEnumType = 0x7

	// RegisterCscmr1FieldPerclkpodfEnumDivide_9 Divide by 9
	RegisterCscmr1FieldPerclkpodfEnumDivide_9 RegisterCscmr1FieldPerclk_podfEnumType = 0x8

	// RegisterCscmr1FieldPerclkpodfEnumDivide_10 Divide by 10
	RegisterCscmr1FieldPerclkpodfEnumDivide_10 RegisterCscmr1FieldPerclk_podfEnumType = 0x9

	// RegisterCscmr1FieldPerclkpodfEnumDivide_11 Divide by 11
	RegisterCscmr1FieldPerclkpodfEnumDivide_11 RegisterCscmr1FieldPerclk_podfEnumType = 0xa

	// RegisterCscmr1FieldPerclkpodfEnumDivide_12 Divide by 12
	RegisterCscmr1FieldPerclkpodfEnumDivide_12 RegisterCscmr1FieldPerclk_podfEnumType = 0xb

	// RegisterCscmr1FieldPerclkpodfEnumDivide_13 Divide by 13
	RegisterCscmr1FieldPerclkpodfEnumDivide_13 RegisterCscmr1FieldPerclk_podfEnumType = 0xc

	// RegisterCscmr1FieldPerclkpodfEnumDivide_14 Divide by 14
	RegisterCscmr1FieldPerclkpodfEnumDivide_14 RegisterCscmr1FieldPerclk_podfEnumType = 0xd

	// RegisterCscmr1FieldPerclkpodfEnumDivide_15 Divide by 15
	RegisterCscmr1FieldPerclkpodfEnumDivide_15 RegisterCscmr1FieldPerclk_podfEnumType = 0xe

	// RegisterCscmr1FieldPerclkpodfEnumDivide_16 Divide by 16
	RegisterCscmr1FieldPerclkpodfEnumDivide_16 RegisterCscmr1FieldPerclk_podfEnumType = 0xf

	// RegisterCscmr1FieldPerclkpodfEnumDivide_17 Divide by 17
	RegisterCscmr1FieldPerclkpodfEnumDivide_17 RegisterCscmr1FieldPerclk_podfEnumType = 0x10

	// RegisterCscmr1FieldPerclkpodfEnumDivide_18 Divide by 18
	RegisterCscmr1FieldPerclkpodfEnumDivide_18 RegisterCscmr1FieldPerclk_podfEnumType = 0x11

	// RegisterCscmr1FieldPerclkpodfEnumDivide_19 Divide by 19
	RegisterCscmr1FieldPerclkpodfEnumDivide_19 RegisterCscmr1FieldPerclk_podfEnumType = 0x12

	// RegisterCscmr1FieldPerclkpodfEnumDivide_20 Divide by 20
	RegisterCscmr1FieldPerclkpodfEnumDivide_20 RegisterCscmr1FieldPerclk_podfEnumType = 0x13

	// RegisterCscmr1FieldPerclkpodfEnumDivide_21 Divide by 21
	RegisterCscmr1FieldPerclkpodfEnumDivide_21 RegisterCscmr1FieldPerclk_podfEnumType = 0x14

	// RegisterCscmr1FieldPerclkpodfEnumDivide_22 Divide by 22
	RegisterCscmr1FieldPerclkpodfEnumDivide_22 RegisterCscmr1FieldPerclk_podfEnumType = 0x15

	// RegisterCscmr1FieldPerclkpodfEnumDivide_23 Divide by 23
	RegisterCscmr1FieldPerclkpodfEnumDivide_23 RegisterCscmr1FieldPerclk_podfEnumType = 0x16

	// RegisterCscmr1FieldPerclkpodfEnumDivide_24 Divide by 24
	RegisterCscmr1FieldPerclkpodfEnumDivide_24 RegisterCscmr1FieldPerclk_podfEnumType = 0x17

	// RegisterCscmr1FieldPerclkpodfEnumDivide_25 Divide by 25
	RegisterCscmr1FieldPerclkpodfEnumDivide_25 RegisterCscmr1FieldPerclk_podfEnumType = 0x18

	// RegisterCscmr1FieldPerclkpodfEnumDivide_26 Divide by 26
	RegisterCscmr1FieldPerclkpodfEnumDivide_26 RegisterCscmr1FieldPerclk_podfEnumType = 0x19

	// RegisterCscmr1FieldPerclkpodfEnumDivide_27 Divide by 27
	RegisterCscmr1FieldPerclkpodfEnumDivide_27 RegisterCscmr1FieldPerclk_podfEnumType = 0x1a

	// RegisterCscmr1FieldPerclkpodfEnumDivide_28 Divide by 28
	RegisterCscmr1FieldPerclkpodfEnumDivide_28 RegisterCscmr1FieldPerclk_podfEnumType = 0x1b

	// RegisterCscmr1FieldPerclkpodfEnumDivide_29 Divide by 29
	RegisterCscmr1FieldPerclkpodfEnumDivide_29 RegisterCscmr1FieldPerclk_podfEnumType = 0x1c

	// RegisterCscmr1FieldPerclkpodfEnumDivide_30 Divide by 30
	RegisterCscmr1FieldPerclkpodfEnumDivide_30 RegisterCscmr1FieldPerclk_podfEnumType = 0x1d

	// RegisterCscmr1FieldPerclkpodfEnumDivide_31 Divide by 31
	RegisterCscmr1FieldPerclkpodfEnumDivide_31 RegisterCscmr1FieldPerclk_podfEnumType = 0x1e

	// RegisterCscmr1FieldPerclkpodfEnumDivide_32 Divide by 32
	RegisterCscmr1FieldPerclkpodfEnumDivide_32 RegisterCscmr1FieldPerclk_podfEnumType = 0x1f

	// RegisterCscmr1FieldPerclkpodfEnumDivide_33 Divide by 33
	RegisterCscmr1FieldPerclkpodfEnumDivide_33 RegisterCscmr1FieldPerclk_podfEnumType = 0x20

	// RegisterCscmr1FieldPerclkpodfEnumDivide_34 Divide by 34
	RegisterCscmr1FieldPerclkpodfEnumDivide_34 RegisterCscmr1FieldPerclk_podfEnumType = 0x21

	// RegisterCscmr1FieldPerclkpodfEnumDivide_35 Divide by 35
	RegisterCscmr1FieldPerclkpodfEnumDivide_35 RegisterCscmr1FieldPerclk_podfEnumType = 0x22

	// RegisterCscmr1FieldPerclkpodfEnumDivide_36 Divide by 36
	RegisterCscmr1FieldPerclkpodfEnumDivide_36 RegisterCscmr1FieldPerclk_podfEnumType = 0x23

	// RegisterCscmr1FieldPerclkpodfEnumDivide_37 Divide by 37
	RegisterCscmr1FieldPerclkpodfEnumDivide_37 RegisterCscmr1FieldPerclk_podfEnumType = 0x24

	// RegisterCscmr1FieldPerclkpodfEnumDivide_38 Divide by 38
	RegisterCscmr1FieldPerclkpodfEnumDivide_38 RegisterCscmr1FieldPerclk_podfEnumType = 0x25

	// RegisterCscmr1FieldPerclkpodfEnumDivide_39 Divide by 39
	RegisterCscmr1FieldPerclkpodfEnumDivide_39 RegisterCscmr1FieldPerclk_podfEnumType = 0x26

	// RegisterCscmr1FieldPerclkpodfEnumDivide_40 Divide by 40
	RegisterCscmr1FieldPerclkpodfEnumDivide_40 RegisterCscmr1FieldPerclk_podfEnumType = 0x27

	// RegisterCscmr1FieldPerclkpodfEnumDivide_41 Divide by 41
	RegisterCscmr1FieldPerclkpodfEnumDivide_41 RegisterCscmr1FieldPerclk_podfEnumType = 0x28

	// RegisterCscmr1FieldPerclkpodfEnumDivide_42 Divide by 42
	RegisterCscmr1FieldPerclkpodfEnumDivide_42 RegisterCscmr1FieldPerclk_podfEnumType = 0x29

	// RegisterCscmr1FieldPerclkpodfEnumDivide_43 Divide by 43
	RegisterCscmr1FieldPerclkpodfEnumDivide_43 RegisterCscmr1FieldPerclk_podfEnumType = 0x2a

	// RegisterCscmr1FieldPerclkpodfEnumDivide_44 Divide by 44
	RegisterCscmr1FieldPerclkpodfEnumDivide_44 RegisterCscmr1FieldPerclk_podfEnumType = 0x2b

	// RegisterCscmr1FieldPerclkpodfEnumDivide_45 Divide by 45
	RegisterCscmr1FieldPerclkpodfEnumDivide_45 RegisterCscmr1FieldPerclk_podfEnumType = 0x2c

	// RegisterCscmr1FieldPerclkpodfEnumDivide_46 Divide by 46
	RegisterCscmr1FieldPerclkpodfEnumDivide_46 RegisterCscmr1FieldPerclk_podfEnumType = 0x2d

	// RegisterCscmr1FieldPerclkpodfEnumDivide_47 Divide by 47
	RegisterCscmr1FieldPerclkpodfEnumDivide_47 RegisterCscmr1FieldPerclk_podfEnumType = 0x2e

	// RegisterCscmr1FieldPerclkpodfEnumDivide_48 Divide by 48
	RegisterCscmr1FieldPerclkpodfEnumDivide_48 RegisterCscmr1FieldPerclk_podfEnumType = 0x2f

	// RegisterCscmr1FieldPerclkpodfEnumDivide_49 Divide by 49
	RegisterCscmr1FieldPerclkpodfEnumDivide_49 RegisterCscmr1FieldPerclk_podfEnumType = 0x30

	// RegisterCscmr1FieldPerclkpodfEnumDivide_50 Divide by 50
	RegisterCscmr1FieldPerclkpodfEnumDivide_50 RegisterCscmr1FieldPerclk_podfEnumType = 0x31

	// RegisterCscmr1FieldPerclkpodfEnumDivide_51 Divide by 51
	RegisterCscmr1FieldPerclkpodfEnumDivide_51 RegisterCscmr1FieldPerclk_podfEnumType = 0x32

	// RegisterCscmr1FieldPerclkpodfEnumDivide_52 Divide by 52
	RegisterCscmr1FieldPerclkpodfEnumDivide_52 RegisterCscmr1FieldPerclk_podfEnumType = 0x33

	// RegisterCscmr1FieldPerclkpodfEnumDivide_53 Divide by 53
	RegisterCscmr1FieldPerclkpodfEnumDivide_53 RegisterCscmr1FieldPerclk_podfEnumType = 0x34

	// RegisterCscmr1FieldPerclkpodfEnumDivide_54 Divide by 54
	RegisterCscmr1FieldPerclkpodfEnumDivide_54 RegisterCscmr1FieldPerclk_podfEnumType = 0x35

	// RegisterCscmr1FieldPerclkpodfEnumDivide_55 Divide by 55
	RegisterCscmr1FieldPerclkpodfEnumDivide_55 RegisterCscmr1FieldPerclk_podfEnumType = 0x36

	// RegisterCscmr1FieldPerclkpodfEnumDivide_56 Divide by 56
	RegisterCscmr1FieldPerclkpodfEnumDivide_56 RegisterCscmr1FieldPerclk_podfEnumType = 0x37

	// RegisterCscmr1FieldPerclkpodfEnumDivide_57 Divide by 57
	RegisterCscmr1FieldPerclkpodfEnumDivide_57 RegisterCscmr1FieldPerclk_podfEnumType = 0x38

	// RegisterCscmr1FieldPerclkpodfEnumDivide_58 Divide by 58
	RegisterCscmr1FieldPerclkpodfEnumDivide_58 RegisterCscmr1FieldPerclk_podfEnumType = 0x39

	// RegisterCscmr1FieldPerclkpodfEnumDivide_59 Divide by 59
	RegisterCscmr1FieldPerclkpodfEnumDivide_59 RegisterCscmr1FieldPerclk_podfEnumType = 0x3a

	// RegisterCscmr1FieldPerclkpodfEnumDivide_60 Divide by 60
	RegisterCscmr1FieldPerclkpodfEnumDivide_60 RegisterCscmr1FieldPerclk_podfEnumType = 0x3b

	// RegisterCscmr1FieldPerclkpodfEnumDivide_61 Divide by 61
	RegisterCscmr1FieldPerclkpodfEnumDivide_61 RegisterCscmr1FieldPerclk_podfEnumType = 0x3c

	// RegisterCscmr1FieldPerclkpodfEnumDivide_62 Divide by 62
	RegisterCscmr1FieldPerclkpodfEnumDivide_62 RegisterCscmr1FieldPerclk_podfEnumType = 0x3d

	// RegisterCscmr1FieldPerclkpodfEnumDivide_63 Divide by 63
	RegisterCscmr1FieldPerclkpodfEnumDivide_63 RegisterCscmr1FieldPerclk_podfEnumType = 0x3e

	// RegisterCscmr1FieldPerclkpodfEnumDivide_64 Divide by 64
	RegisterCscmr1FieldPerclkpodfEnumDivide_64 RegisterCscmr1FieldPerclk_podfEnumType = 0x3f

	RegisterCscmr1FieldPerclkpodfShift = 0
	RegisterCscmr1FieldPerclkpodfMask  = 0x3f
)

// GetPerclkpodf Divider for perclk podf.
func (r *RegisterCscmr1Type) GetPerclkpodf() RegisterCscmr1FieldPerclk_podfEnumType {
	return RegisterCscmr1FieldPerclk_podfEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCscmr1FieldPerclkpodfMask) >> RegisterCscmr1FieldPerclkpodfShift)
}

// SetPerclkpodf Divider for perclk podf.
func (r *RegisterCscmr1Type) SetPerclkpodf(value RegisterCscmr1FieldPerclk_podfEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCscmr1FieldPerclkpodfMask)|(uint32(value)<<RegisterCscmr1FieldPerclkpodfShift))
}

type RegisterCscmr1FieldPerclk_clk_selEnumType bool

const (
	// RegisterCscmr1FieldPerclkclkselEnumPerclk_clk_sel_0 derive clock from ipg clk root
	RegisterCscmr1FieldPerclkclkselEnumPerclk_clk_sel_0 RegisterCscmr1FieldPerclk_clk_selEnumType = false

	// RegisterCscmr1FieldPerclkclkselEnumPerclk_clk_sel_1 derive clock from osc_clk
	RegisterCscmr1FieldPerclkclkselEnumPerclk_clk_sel_1 RegisterCscmr1FieldPerclk_clk_selEnumType = true

	RegisterCscmr1FieldPerclkclkselShift = 6
	RegisterCscmr1FieldPerclkclkselMask  = 0x40
)

// GetPerclkclksel Selector for the perclk clock multiplexor
func (r *RegisterCscmr1Type) GetPerclkclksel() RegisterCscmr1FieldPerclk_clk_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCscmr1FieldPerclkclkselMask) != 0
}

// SetPerclkclksel Selector for the perclk clock multiplexor
func (r *RegisterCscmr1Type) SetPerclkclksel(value RegisterCscmr1FieldPerclk_clk_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCscmr1FieldPerclkclkselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCscmr1FieldPerclkclkselMask)
	}
}

type RegisterCscmr1FieldSai1_clk_selEnumType uint8

const (
	// RegisterCscmr1FieldSai1clkselEnumSai1_clk_sel_0 derive clock from PLL3 PFD2
	RegisterCscmr1FieldSai1clkselEnumSai1_clk_sel_0 RegisterCscmr1FieldSai1_clk_selEnumType = 0x0

	// RegisterCscmr1FieldSai1clkselEnumSai1_clk_sel_1 derive clock from PLL5
	RegisterCscmr1FieldSai1clkselEnumSai1_clk_sel_1 RegisterCscmr1FieldSai1_clk_selEnumType = 0x1

	// RegisterCscmr1FieldSai1clkselEnumSai1_clk_sel_2 derive clock from PLL4
	RegisterCscmr1FieldSai1clkselEnumSai1_clk_sel_2 RegisterCscmr1FieldSai1_clk_selEnumType = 0x2

	RegisterCscmr1FieldSai1clkselShift = 10
	RegisterCscmr1FieldSai1clkselMask  = 0xc00
)

// GetSai1clksel Selector for sai1 clock multiplexer
func (r *RegisterCscmr1Type) GetSai1clksel() RegisterCscmr1FieldSai1_clk_selEnumType {
	return RegisterCscmr1FieldSai1_clk_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCscmr1FieldSai1clkselMask) >> RegisterCscmr1FieldSai1clkselShift)
}

// SetSai1clksel Selector for sai1 clock multiplexer
func (r *RegisterCscmr1Type) SetSai1clksel(value RegisterCscmr1FieldSai1_clk_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCscmr1FieldSai1clkselMask)|(uint32(value)<<RegisterCscmr1FieldSai1clkselShift))
}

type RegisterCscmr1FieldSai2_clk_selEnumType uint8

const (
	// RegisterCscmr1FieldSai2clkselEnumSai2_clk_sel_0 derive clock from PLL3 PFD2
	RegisterCscmr1FieldSai2clkselEnumSai2_clk_sel_0 RegisterCscmr1FieldSai2_clk_selEnumType = 0x0

	// RegisterCscmr1FieldSai2clkselEnumSai2_clk_sel_1 derive clock from PLL5
	RegisterCscmr1FieldSai2clkselEnumSai2_clk_sel_1 RegisterCscmr1FieldSai2_clk_selEnumType = 0x1

	// RegisterCscmr1FieldSai2clkselEnumSai2_clk_sel_2 derive clock from PLL4
	RegisterCscmr1FieldSai2clkselEnumSai2_clk_sel_2 RegisterCscmr1FieldSai2_clk_selEnumType = 0x2

	RegisterCscmr1FieldSai2clkselShift = 12
	RegisterCscmr1FieldSai2clkselMask  = 0x3000
)

// GetSai2clksel Selector for sai2 clock multiplexer
func (r *RegisterCscmr1Type) GetSai2clksel() RegisterCscmr1FieldSai2_clk_selEnumType {
	return RegisterCscmr1FieldSai2_clk_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCscmr1FieldSai2clkselMask) >> RegisterCscmr1FieldSai2clkselShift)
}

// SetSai2clksel Selector for sai2 clock multiplexer
func (r *RegisterCscmr1Type) SetSai2clksel(value RegisterCscmr1FieldSai2_clk_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCscmr1FieldSai2clkselMask)|(uint32(value)<<RegisterCscmr1FieldSai2clkselShift))
}

type RegisterCscmr1FieldSai3_clk_selEnumType uint8

const (
	// RegisterCscmr1FieldSai3clkselEnumSai3_clk_sel_0 derive clock from PLL3 PFD2
	RegisterCscmr1FieldSai3clkselEnumSai3_clk_sel_0 RegisterCscmr1FieldSai3_clk_selEnumType = 0x0

	// RegisterCscmr1FieldSai3clkselEnumSai3_clk_sel_1 derive clock from PLL5
	RegisterCscmr1FieldSai3clkselEnumSai3_clk_sel_1 RegisterCscmr1FieldSai3_clk_selEnumType = 0x1

	// RegisterCscmr1FieldSai3clkselEnumSai3_clk_sel_2 derive clock from PLL4
	RegisterCscmr1FieldSai3clkselEnumSai3_clk_sel_2 RegisterCscmr1FieldSai3_clk_selEnumType = 0x2

	RegisterCscmr1FieldSai3clkselShift = 14
	RegisterCscmr1FieldSai3clkselMask  = 0xc000
)

// GetSai3clksel Selector for sai3/adc1/adc2 clock multiplexer
func (r *RegisterCscmr1Type) GetSai3clksel() RegisterCscmr1FieldSai3_clk_selEnumType {
	return RegisterCscmr1FieldSai3_clk_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCscmr1FieldSai3clkselMask) >> RegisterCscmr1FieldSai3clkselShift)
}

// SetSai3clksel Selector for sai3/adc1/adc2 clock multiplexer
func (r *RegisterCscmr1Type) SetSai3clksel(value RegisterCscmr1FieldSai3_clk_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCscmr1FieldSai3clkselMask)|(uint32(value)<<RegisterCscmr1FieldSai3clkselShift))
}

type RegisterCscmr1FieldUsdhc1_clk_selEnumType bool

const (
	// RegisterCscmr1FieldUsdhc1clkselEnumUsdhc1_clk_sel_0 derive clock from PLL2 PFD2
	RegisterCscmr1FieldUsdhc1clkselEnumUsdhc1_clk_sel_0 RegisterCscmr1FieldUsdhc1_clk_selEnumType = false

	// RegisterCscmr1FieldUsdhc1clkselEnumUsdhc1_clk_sel_1 derive clock from PLL2 PFD0
	RegisterCscmr1FieldUsdhc1clkselEnumUsdhc1_clk_sel_1 RegisterCscmr1FieldUsdhc1_clk_selEnumType = true

	RegisterCscmr1FieldUsdhc1clkselShift = 16
	RegisterCscmr1FieldUsdhc1clkselMask  = 0x10000
)

// GetUsdhc1clksel Selector for usdhc1 clock multiplexer
func (r *RegisterCscmr1Type) GetUsdhc1clksel() RegisterCscmr1FieldUsdhc1_clk_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCscmr1FieldUsdhc1clkselMask) != 0
}

// SetUsdhc1clksel Selector for usdhc1 clock multiplexer
func (r *RegisterCscmr1Type) SetUsdhc1clksel(value RegisterCscmr1FieldUsdhc1_clk_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCscmr1FieldUsdhc1clkselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCscmr1FieldUsdhc1clkselMask)
	}
}

type RegisterCscmr1FieldUsdhc2_clk_selEnumType bool

const (
	// RegisterCscmr1FieldUsdhc2clkselEnumUsdhc2_clk_sel_0 derive clock from PLL2 PFD2
	RegisterCscmr1FieldUsdhc2clkselEnumUsdhc2_clk_sel_0 RegisterCscmr1FieldUsdhc2_clk_selEnumType = false

	// RegisterCscmr1FieldUsdhc2clkselEnumUsdhc2_clk_sel_1 derive clock from PLL2 PFD0
	RegisterCscmr1FieldUsdhc2clkselEnumUsdhc2_clk_sel_1 RegisterCscmr1FieldUsdhc2_clk_selEnumType = true

	RegisterCscmr1FieldUsdhc2clkselShift = 17
	RegisterCscmr1FieldUsdhc2clkselMask  = 0x20000
)

// GetUsdhc2clksel Selector for usdhc2 clock multiplexer
func (r *RegisterCscmr1Type) GetUsdhc2clksel() RegisterCscmr1FieldUsdhc2_clk_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCscmr1FieldUsdhc2clkselMask) != 0
}

// SetUsdhc2clksel Selector for usdhc2 clock multiplexer
func (r *RegisterCscmr1Type) SetUsdhc2clksel(value RegisterCscmr1FieldUsdhc2_clk_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCscmr1FieldUsdhc2clkselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCscmr1FieldUsdhc2clkselMask)
	}
}

type RegisterCscmr1FieldFlexspi_podfEnumType uint8

const (
	// RegisterCscmr1FieldFlexspipodfEnumFlexspi_podf_0 divide by 1
	RegisterCscmr1FieldFlexspipodfEnumFlexspi_podf_0 RegisterCscmr1FieldFlexspi_podfEnumType = 0x0

	// RegisterCscmr1FieldFlexspipodfEnumFlexspi_podf_1 divide by 2
	RegisterCscmr1FieldFlexspipodfEnumFlexspi_podf_1 RegisterCscmr1FieldFlexspi_podfEnumType = 0x1

	// RegisterCscmr1FieldFlexspipodfEnumFlexspi_podf_2 divide by 3
	RegisterCscmr1FieldFlexspipodfEnumFlexspi_podf_2 RegisterCscmr1FieldFlexspi_podfEnumType = 0x2

	// RegisterCscmr1FieldFlexspipodfEnumFlexspi_podf_3 divide by 4
	RegisterCscmr1FieldFlexspipodfEnumFlexspi_podf_3 RegisterCscmr1FieldFlexspi_podfEnumType = 0x3

	// RegisterCscmr1FieldFlexspipodfEnumFlexspi_podf_4 divide by 5
	RegisterCscmr1FieldFlexspipodfEnumFlexspi_podf_4 RegisterCscmr1FieldFlexspi_podfEnumType = 0x4

	// RegisterCscmr1FieldFlexspipodfEnumFlexspi_podf_5 divide by 6
	RegisterCscmr1FieldFlexspipodfEnumFlexspi_podf_5 RegisterCscmr1FieldFlexspi_podfEnumType = 0x5

	// RegisterCscmr1FieldFlexspipodfEnumFlexspi_podf_6 divide by 7
	RegisterCscmr1FieldFlexspipodfEnumFlexspi_podf_6 RegisterCscmr1FieldFlexspi_podfEnumType = 0x6

	// RegisterCscmr1FieldFlexspipodfEnumFlexspi_podf_7 divide by 8
	RegisterCscmr1FieldFlexspipodfEnumFlexspi_podf_7 RegisterCscmr1FieldFlexspi_podfEnumType = 0x7

	RegisterCscmr1FieldFlexspipodfShift = 23
	RegisterCscmr1FieldFlexspipodfMask  = 0x3800000
)

// GetFlexspipodf Divider for flexspi clock root.
func (r *RegisterCscmr1Type) GetFlexspipodf() RegisterCscmr1FieldFlexspi_podfEnumType {
	return RegisterCscmr1FieldFlexspi_podfEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCscmr1FieldFlexspipodfMask) >> RegisterCscmr1FieldFlexspipodfShift)
}

// SetFlexspipodf Divider for flexspi clock root.
func (r *RegisterCscmr1Type) SetFlexspipodf(value RegisterCscmr1FieldFlexspi_podfEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCscmr1FieldFlexspipodfMask)|(uint32(value)<<RegisterCscmr1FieldFlexspipodfShift))
}

type RegisterCscmr1FieldFlexspi_clk_selEnumType uint8

const (
	// RegisterCscmr1FieldFlexspiclkselEnumFlexspi_clk_sel_0 derive clock from semc_clk_root_pre
	RegisterCscmr1FieldFlexspiclkselEnumFlexspi_clk_sel_0 RegisterCscmr1FieldFlexspi_clk_selEnumType = 0x0

	// RegisterCscmr1FieldFlexspiclkselEnumFlexspi_clk_sel_1 derive clock from pll3_sw_clk
	RegisterCscmr1FieldFlexspiclkselEnumFlexspi_clk_sel_1 RegisterCscmr1FieldFlexspi_clk_selEnumType = 0x1

	// RegisterCscmr1FieldFlexspiclkselEnumFlexspi_clk_sel_2 derive clock from PLL2 PFD2
	RegisterCscmr1FieldFlexspiclkselEnumFlexspi_clk_sel_2 RegisterCscmr1FieldFlexspi_clk_selEnumType = 0x2

	// RegisterCscmr1FieldFlexspiclkselEnumFlexspi_clk_sel_3 derive clock from PLL3 PFD0
	RegisterCscmr1FieldFlexspiclkselEnumFlexspi_clk_sel_3 RegisterCscmr1FieldFlexspi_clk_selEnumType = 0x3

	RegisterCscmr1FieldFlexspiclkselShift = 29
	RegisterCscmr1FieldFlexspiclkselMask  = 0x60000000
)

// GetFlexspiclksel Selector for flexspi clock multiplexer
func (r *RegisterCscmr1Type) GetFlexspiclksel() RegisterCscmr1FieldFlexspi_clk_selEnumType {
	return RegisterCscmr1FieldFlexspi_clk_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCscmr1FieldFlexspiclkselMask) >> RegisterCscmr1FieldFlexspiclkselShift)
}

// SetFlexspiclksel Selector for flexspi clock multiplexer
func (r *RegisterCscmr1Type) SetFlexspiclksel(value RegisterCscmr1FieldFlexspi_clk_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCscmr1FieldFlexspiclkselMask)|(uint32(value)<<RegisterCscmr1FieldFlexspiclkselShift))
}

// RegisterCscmr2Type CCM Serial Clock Multiplexer Register 2
type RegisterCscmr2Type uint32

func (r *RegisterCscmr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCscmr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCscmr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCscmr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCscmr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCscmr2FieldCan_clk_podfEnumType uint8

const (
	// RegisterCscmr2FieldCanclkpodfEnumDivide_1 Divide by 1
	RegisterCscmr2FieldCanclkpodfEnumDivide_1 RegisterCscmr2FieldCan_clk_podfEnumType = 0x0

	// RegisterCscmr2FieldCanclkpodfEnumDivide_2 Divide by 2
	RegisterCscmr2FieldCanclkpodfEnumDivide_2 RegisterCscmr2FieldCan_clk_podfEnumType = 0x1

	// RegisterCscmr2FieldCanclkpodfEnumDivide_3 Divide by 3
	RegisterCscmr2FieldCanclkpodfEnumDivide_3 RegisterCscmr2FieldCan_clk_podfEnumType = 0x2

	// RegisterCscmr2FieldCanclkpodfEnumDivide_4 Divide by 4
	RegisterCscmr2FieldCanclkpodfEnumDivide_4 RegisterCscmr2FieldCan_clk_podfEnumType = 0x3

	// RegisterCscmr2FieldCanclkpodfEnumDivide_5 Divide by 5
	RegisterCscmr2FieldCanclkpodfEnumDivide_5 RegisterCscmr2FieldCan_clk_podfEnumType = 0x4

	// RegisterCscmr2FieldCanclkpodfEnumDivide_6 Divide by 6
	RegisterCscmr2FieldCanclkpodfEnumDivide_6 RegisterCscmr2FieldCan_clk_podfEnumType = 0x5

	// RegisterCscmr2FieldCanclkpodfEnumDivide_7 Divide by 7
	RegisterCscmr2FieldCanclkpodfEnumDivide_7 RegisterCscmr2FieldCan_clk_podfEnumType = 0x6

	// RegisterCscmr2FieldCanclkpodfEnumDivide_8 Divide by 8
	RegisterCscmr2FieldCanclkpodfEnumDivide_8 RegisterCscmr2FieldCan_clk_podfEnumType = 0x7

	// RegisterCscmr2FieldCanclkpodfEnumDivide_9 Divide by 9
	RegisterCscmr2FieldCanclkpodfEnumDivide_9 RegisterCscmr2FieldCan_clk_podfEnumType = 0x8

	// RegisterCscmr2FieldCanclkpodfEnumDivide_10 Divide by 10
	RegisterCscmr2FieldCanclkpodfEnumDivide_10 RegisterCscmr2FieldCan_clk_podfEnumType = 0x9

	// RegisterCscmr2FieldCanclkpodfEnumDivide_11 Divide by 11
	RegisterCscmr2FieldCanclkpodfEnumDivide_11 RegisterCscmr2FieldCan_clk_podfEnumType = 0xa

	// RegisterCscmr2FieldCanclkpodfEnumDivide_12 Divide by 12
	RegisterCscmr2FieldCanclkpodfEnumDivide_12 RegisterCscmr2FieldCan_clk_podfEnumType = 0xb

	// RegisterCscmr2FieldCanclkpodfEnumDivide_13 Divide by 13
	RegisterCscmr2FieldCanclkpodfEnumDivide_13 RegisterCscmr2FieldCan_clk_podfEnumType = 0xc

	// RegisterCscmr2FieldCanclkpodfEnumDivide_14 Divide by 14
	RegisterCscmr2FieldCanclkpodfEnumDivide_14 RegisterCscmr2FieldCan_clk_podfEnumType = 0xd

	// RegisterCscmr2FieldCanclkpodfEnumDivide_15 Divide by 15
	RegisterCscmr2FieldCanclkpodfEnumDivide_15 RegisterCscmr2FieldCan_clk_podfEnumType = 0xe

	// RegisterCscmr2FieldCanclkpodfEnumDivide_16 Divide by 16
	RegisterCscmr2FieldCanclkpodfEnumDivide_16 RegisterCscmr2FieldCan_clk_podfEnumType = 0xf

	// RegisterCscmr2FieldCanclkpodfEnumDivide_17 Divide by 17
	RegisterCscmr2FieldCanclkpodfEnumDivide_17 RegisterCscmr2FieldCan_clk_podfEnumType = 0x10

	// RegisterCscmr2FieldCanclkpodfEnumDivide_18 Divide by 18
	RegisterCscmr2FieldCanclkpodfEnumDivide_18 RegisterCscmr2FieldCan_clk_podfEnumType = 0x11

	// RegisterCscmr2FieldCanclkpodfEnumDivide_19 Divide by 19
	RegisterCscmr2FieldCanclkpodfEnumDivide_19 RegisterCscmr2FieldCan_clk_podfEnumType = 0x12

	// RegisterCscmr2FieldCanclkpodfEnumDivide_20 Divide by 20
	RegisterCscmr2FieldCanclkpodfEnumDivide_20 RegisterCscmr2FieldCan_clk_podfEnumType = 0x13

	// RegisterCscmr2FieldCanclkpodfEnumDivide_21 Divide by 21
	RegisterCscmr2FieldCanclkpodfEnumDivide_21 RegisterCscmr2FieldCan_clk_podfEnumType = 0x14

	// RegisterCscmr2FieldCanclkpodfEnumDivide_22 Divide by 22
	RegisterCscmr2FieldCanclkpodfEnumDivide_22 RegisterCscmr2FieldCan_clk_podfEnumType = 0x15

	// RegisterCscmr2FieldCanclkpodfEnumDivide_23 Divide by 23
	RegisterCscmr2FieldCanclkpodfEnumDivide_23 RegisterCscmr2FieldCan_clk_podfEnumType = 0x16

	// RegisterCscmr2FieldCanclkpodfEnumDivide_24 Divide by 24
	RegisterCscmr2FieldCanclkpodfEnumDivide_24 RegisterCscmr2FieldCan_clk_podfEnumType = 0x17

	// RegisterCscmr2FieldCanclkpodfEnumDivide_25 Divide by 25
	RegisterCscmr2FieldCanclkpodfEnumDivide_25 RegisterCscmr2FieldCan_clk_podfEnumType = 0x18

	// RegisterCscmr2FieldCanclkpodfEnumDivide_26 Divide by 26
	RegisterCscmr2FieldCanclkpodfEnumDivide_26 RegisterCscmr2FieldCan_clk_podfEnumType = 0x19

	// RegisterCscmr2FieldCanclkpodfEnumDivide_27 Divide by 27
	RegisterCscmr2FieldCanclkpodfEnumDivide_27 RegisterCscmr2FieldCan_clk_podfEnumType = 0x1a

	// RegisterCscmr2FieldCanclkpodfEnumDivide_28 Divide by 28
	RegisterCscmr2FieldCanclkpodfEnumDivide_28 RegisterCscmr2FieldCan_clk_podfEnumType = 0x1b

	// RegisterCscmr2FieldCanclkpodfEnumDivide_29 Divide by 29
	RegisterCscmr2FieldCanclkpodfEnumDivide_29 RegisterCscmr2FieldCan_clk_podfEnumType = 0x1c

	// RegisterCscmr2FieldCanclkpodfEnumDivide_30 Divide by 30
	RegisterCscmr2FieldCanclkpodfEnumDivide_30 RegisterCscmr2FieldCan_clk_podfEnumType = 0x1d

	// RegisterCscmr2FieldCanclkpodfEnumDivide_31 Divide by 31
	RegisterCscmr2FieldCanclkpodfEnumDivide_31 RegisterCscmr2FieldCan_clk_podfEnumType = 0x1e

	// RegisterCscmr2FieldCanclkpodfEnumDivide_32 Divide by 32
	RegisterCscmr2FieldCanclkpodfEnumDivide_32 RegisterCscmr2FieldCan_clk_podfEnumType = 0x1f

	// RegisterCscmr2FieldCanclkpodfEnumDivide_33 Divide by 33
	RegisterCscmr2FieldCanclkpodfEnumDivide_33 RegisterCscmr2FieldCan_clk_podfEnumType = 0x20

	// RegisterCscmr2FieldCanclkpodfEnumDivide_34 Divide by 34
	RegisterCscmr2FieldCanclkpodfEnumDivide_34 RegisterCscmr2FieldCan_clk_podfEnumType = 0x21

	// RegisterCscmr2FieldCanclkpodfEnumDivide_35 Divide by 35
	RegisterCscmr2FieldCanclkpodfEnumDivide_35 RegisterCscmr2FieldCan_clk_podfEnumType = 0x22

	// RegisterCscmr2FieldCanclkpodfEnumDivide_36 Divide by 36
	RegisterCscmr2FieldCanclkpodfEnumDivide_36 RegisterCscmr2FieldCan_clk_podfEnumType = 0x23

	// RegisterCscmr2FieldCanclkpodfEnumDivide_37 Divide by 37
	RegisterCscmr2FieldCanclkpodfEnumDivide_37 RegisterCscmr2FieldCan_clk_podfEnumType = 0x24

	// RegisterCscmr2FieldCanclkpodfEnumDivide_38 Divide by 38
	RegisterCscmr2FieldCanclkpodfEnumDivide_38 RegisterCscmr2FieldCan_clk_podfEnumType = 0x25

	// RegisterCscmr2FieldCanclkpodfEnumDivide_39 Divide by 39
	RegisterCscmr2FieldCanclkpodfEnumDivide_39 RegisterCscmr2FieldCan_clk_podfEnumType = 0x26

	// RegisterCscmr2FieldCanclkpodfEnumDivide_40 Divide by 40
	RegisterCscmr2FieldCanclkpodfEnumDivide_40 RegisterCscmr2FieldCan_clk_podfEnumType = 0x27

	// RegisterCscmr2FieldCanclkpodfEnumDivide_41 Divide by 41
	RegisterCscmr2FieldCanclkpodfEnumDivide_41 RegisterCscmr2FieldCan_clk_podfEnumType = 0x28

	// RegisterCscmr2FieldCanclkpodfEnumDivide_42 Divide by 42
	RegisterCscmr2FieldCanclkpodfEnumDivide_42 RegisterCscmr2FieldCan_clk_podfEnumType = 0x29

	// RegisterCscmr2FieldCanclkpodfEnumDivide_43 Divide by 43
	RegisterCscmr2FieldCanclkpodfEnumDivide_43 RegisterCscmr2FieldCan_clk_podfEnumType = 0x2a

	// RegisterCscmr2FieldCanclkpodfEnumDivide_44 Divide by 44
	RegisterCscmr2FieldCanclkpodfEnumDivide_44 RegisterCscmr2FieldCan_clk_podfEnumType = 0x2b

	// RegisterCscmr2FieldCanclkpodfEnumDivide_45 Divide by 45
	RegisterCscmr2FieldCanclkpodfEnumDivide_45 RegisterCscmr2FieldCan_clk_podfEnumType = 0x2c

	// RegisterCscmr2FieldCanclkpodfEnumDivide_46 Divide by 46
	RegisterCscmr2FieldCanclkpodfEnumDivide_46 RegisterCscmr2FieldCan_clk_podfEnumType = 0x2d

	// RegisterCscmr2FieldCanclkpodfEnumDivide_47 Divide by 47
	RegisterCscmr2FieldCanclkpodfEnumDivide_47 RegisterCscmr2FieldCan_clk_podfEnumType = 0x2e

	// RegisterCscmr2FieldCanclkpodfEnumDivide_48 Divide by 48
	RegisterCscmr2FieldCanclkpodfEnumDivide_48 RegisterCscmr2FieldCan_clk_podfEnumType = 0x2f

	// RegisterCscmr2FieldCanclkpodfEnumDivide_49 Divide by 49
	RegisterCscmr2FieldCanclkpodfEnumDivide_49 RegisterCscmr2FieldCan_clk_podfEnumType = 0x30

	// RegisterCscmr2FieldCanclkpodfEnumDivide_50 Divide by 50
	RegisterCscmr2FieldCanclkpodfEnumDivide_50 RegisterCscmr2FieldCan_clk_podfEnumType = 0x31

	// RegisterCscmr2FieldCanclkpodfEnumDivide_51 Divide by 51
	RegisterCscmr2FieldCanclkpodfEnumDivide_51 RegisterCscmr2FieldCan_clk_podfEnumType = 0x32

	// RegisterCscmr2FieldCanclkpodfEnumDivide_52 Divide by 52
	RegisterCscmr2FieldCanclkpodfEnumDivide_52 RegisterCscmr2FieldCan_clk_podfEnumType = 0x33

	// RegisterCscmr2FieldCanclkpodfEnumDivide_53 Divide by 53
	RegisterCscmr2FieldCanclkpodfEnumDivide_53 RegisterCscmr2FieldCan_clk_podfEnumType = 0x34

	// RegisterCscmr2FieldCanclkpodfEnumDivide_54 Divide by 54
	RegisterCscmr2FieldCanclkpodfEnumDivide_54 RegisterCscmr2FieldCan_clk_podfEnumType = 0x35

	// RegisterCscmr2FieldCanclkpodfEnumDivide_55 Divide by 55
	RegisterCscmr2FieldCanclkpodfEnumDivide_55 RegisterCscmr2FieldCan_clk_podfEnumType = 0x36

	// RegisterCscmr2FieldCanclkpodfEnumDivide_56 Divide by 56
	RegisterCscmr2FieldCanclkpodfEnumDivide_56 RegisterCscmr2FieldCan_clk_podfEnumType = 0x37

	// RegisterCscmr2FieldCanclkpodfEnumDivide_57 Divide by 57
	RegisterCscmr2FieldCanclkpodfEnumDivide_57 RegisterCscmr2FieldCan_clk_podfEnumType = 0x38

	// RegisterCscmr2FieldCanclkpodfEnumDivide_58 Divide by 58
	RegisterCscmr2FieldCanclkpodfEnumDivide_58 RegisterCscmr2FieldCan_clk_podfEnumType = 0x39

	// RegisterCscmr2FieldCanclkpodfEnumDivide_59 Divide by 59
	RegisterCscmr2FieldCanclkpodfEnumDivide_59 RegisterCscmr2FieldCan_clk_podfEnumType = 0x3a

	// RegisterCscmr2FieldCanclkpodfEnumDivide_60 Divide by 60
	RegisterCscmr2FieldCanclkpodfEnumDivide_60 RegisterCscmr2FieldCan_clk_podfEnumType = 0x3b

	// RegisterCscmr2FieldCanclkpodfEnumDivide_61 Divide by 61
	RegisterCscmr2FieldCanclkpodfEnumDivide_61 RegisterCscmr2FieldCan_clk_podfEnumType = 0x3c

	// RegisterCscmr2FieldCanclkpodfEnumDivide_62 Divide by 62
	RegisterCscmr2FieldCanclkpodfEnumDivide_62 RegisterCscmr2FieldCan_clk_podfEnumType = 0x3d

	// RegisterCscmr2FieldCanclkpodfEnumDivide_63 Divide by 63
	RegisterCscmr2FieldCanclkpodfEnumDivide_63 RegisterCscmr2FieldCan_clk_podfEnumType = 0x3e

	// RegisterCscmr2FieldCanclkpodfEnumDivide_64 Divide by 64
	RegisterCscmr2FieldCanclkpodfEnumDivide_64 RegisterCscmr2FieldCan_clk_podfEnumType = 0x3f

	RegisterCscmr2FieldCanclkpodfShift = 2
	RegisterCscmr2FieldCanclkpodfMask  = 0xfc
)

// GetCanclkpodf Divider for CAN/CANFD clock podf.
func (r *RegisterCscmr2Type) GetCanclkpodf() RegisterCscmr2FieldCan_clk_podfEnumType {
	return RegisterCscmr2FieldCan_clk_podfEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCscmr2FieldCanclkpodfMask) >> RegisterCscmr2FieldCanclkpodfShift)
}

// SetCanclkpodf Divider for CAN/CANFD clock podf.
func (r *RegisterCscmr2Type) SetCanclkpodf(value RegisterCscmr2FieldCan_clk_podfEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCscmr2FieldCanclkpodfMask)|(uint32(value)<<RegisterCscmr2FieldCanclkpodfShift))
}

type RegisterCscmr2FieldCan_clk_selEnumType uint8

const (
	// RegisterCscmr2FieldCanclkselEnumCan_clk_sel_0 derive clock from pll3_sw_clk divided clock (60M)
	RegisterCscmr2FieldCanclkselEnumCan_clk_sel_0 RegisterCscmr2FieldCan_clk_selEnumType = 0x0

	// RegisterCscmr2FieldCanclkselEnumCan_clk_sel_1 derive clock from osc_clk (24M)
	RegisterCscmr2FieldCanclkselEnumCan_clk_sel_1 RegisterCscmr2FieldCan_clk_selEnumType = 0x1

	// RegisterCscmr2FieldCanclkselEnumCan_clk_sel_2 derive clock from pll3_sw_clk divided clock (80M)
	RegisterCscmr2FieldCanclkselEnumCan_clk_sel_2 RegisterCscmr2FieldCan_clk_selEnumType = 0x2

	// RegisterCscmr2FieldCanclkselEnumCan_clk_sel_3 Disable FlexCAN clock
	RegisterCscmr2FieldCanclkselEnumCan_clk_sel_3 RegisterCscmr2FieldCan_clk_selEnumType = 0x3

	RegisterCscmr2FieldCanclkselShift = 8
	RegisterCscmr2FieldCanclkselMask  = 0x300
)

// GetCanclksel Selector for CAN/CANFD clock multiplexer
func (r *RegisterCscmr2Type) GetCanclksel() RegisterCscmr2FieldCan_clk_selEnumType {
	return RegisterCscmr2FieldCan_clk_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCscmr2FieldCanclkselMask) >> RegisterCscmr2FieldCanclkselShift)
}

// SetCanclksel Selector for CAN/CANFD clock multiplexer
func (r *RegisterCscmr2Type) SetCanclksel(value RegisterCscmr2FieldCan_clk_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCscmr2FieldCanclkselMask)|(uint32(value)<<RegisterCscmr2FieldCanclkselShift))
}

type RegisterCscmr2FieldFlexio2_clk_selEnumType uint8

const (
	// RegisterCscmr2FieldFlexio2clkselEnumFlexio2_clk_sel_0 derive clock from PLL4 divided clock
	RegisterCscmr2FieldFlexio2clkselEnumFlexio2_clk_sel_0 RegisterCscmr2FieldFlexio2_clk_selEnumType = 0x0

	// RegisterCscmr2FieldFlexio2clkselEnumFlexio2_clk_sel_1 derive clock from PLL3 PFD2 clock
	RegisterCscmr2FieldFlexio2clkselEnumFlexio2_clk_sel_1 RegisterCscmr2FieldFlexio2_clk_selEnumType = 0x1

	// RegisterCscmr2FieldFlexio2clkselEnumFlexio2_clk_sel_2 derive clock from PLL5 clock
	RegisterCscmr2FieldFlexio2clkselEnumFlexio2_clk_sel_2 RegisterCscmr2FieldFlexio2_clk_selEnumType = 0x2

	// RegisterCscmr2FieldFlexio2clkselEnumFlexio2_clk_sel_3 derive clock from pll3_sw_clk
	RegisterCscmr2FieldFlexio2clkselEnumFlexio2_clk_sel_3 RegisterCscmr2FieldFlexio2_clk_selEnumType = 0x3

	RegisterCscmr2FieldFlexio2clkselShift = 19
	RegisterCscmr2FieldFlexio2clkselMask  = 0x180000
)

// GetFlexio2clksel Selector for flexio2/flexio3 clock multiplexer
func (r *RegisterCscmr2Type) GetFlexio2clksel() RegisterCscmr2FieldFlexio2_clk_selEnumType {
	return RegisterCscmr2FieldFlexio2_clk_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCscmr2FieldFlexio2clkselMask) >> RegisterCscmr2FieldFlexio2clkselShift)
}

// SetFlexio2clksel Selector for flexio2/flexio3 clock multiplexer
func (r *RegisterCscmr2Type) SetFlexio2clksel(value RegisterCscmr2FieldFlexio2_clk_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCscmr2FieldFlexio2clkselMask)|(uint32(value)<<RegisterCscmr2FieldFlexio2clkselShift))
}

// RegisterCscdr1Type CCM Serial Clock Divider Register 1
type RegisterCscdr1Type uint32

func (r *RegisterCscdr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCscdr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCscdr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCscdr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCscdr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCscdr1FieldUart_clk_podfEnumType uint8

const (
	// RegisterCscdr1FieldUartclkpodfEnumDivide_1 Divide by 1
	RegisterCscdr1FieldUartclkpodfEnumDivide_1 RegisterCscdr1FieldUart_clk_podfEnumType = 0x0

	// RegisterCscdr1FieldUartclkpodfEnumDivide_2 Divide by 2
	RegisterCscdr1FieldUartclkpodfEnumDivide_2 RegisterCscdr1FieldUart_clk_podfEnumType = 0x1

	// RegisterCscdr1FieldUartclkpodfEnumDivide_3 Divide by 3
	RegisterCscdr1FieldUartclkpodfEnumDivide_3 RegisterCscdr1FieldUart_clk_podfEnumType = 0x2

	// RegisterCscdr1FieldUartclkpodfEnumDivide_4 Divide by 4
	RegisterCscdr1FieldUartclkpodfEnumDivide_4 RegisterCscdr1FieldUart_clk_podfEnumType = 0x3

	// RegisterCscdr1FieldUartclkpodfEnumDivide_5 Divide by 5
	RegisterCscdr1FieldUartclkpodfEnumDivide_5 RegisterCscdr1FieldUart_clk_podfEnumType = 0x4

	// RegisterCscdr1FieldUartclkpodfEnumDivide_6 Divide by 6
	RegisterCscdr1FieldUartclkpodfEnumDivide_6 RegisterCscdr1FieldUart_clk_podfEnumType = 0x5

	// RegisterCscdr1FieldUartclkpodfEnumDivide_7 Divide by 7
	RegisterCscdr1FieldUartclkpodfEnumDivide_7 RegisterCscdr1FieldUart_clk_podfEnumType = 0x6

	// RegisterCscdr1FieldUartclkpodfEnumDivide_8 Divide by 8
	RegisterCscdr1FieldUartclkpodfEnumDivide_8 RegisterCscdr1FieldUart_clk_podfEnumType = 0x7

	// RegisterCscdr1FieldUartclkpodfEnumDivide_9 Divide by 9
	RegisterCscdr1FieldUartclkpodfEnumDivide_9 RegisterCscdr1FieldUart_clk_podfEnumType = 0x8

	// RegisterCscdr1FieldUartclkpodfEnumDivide_10 Divide by 10
	RegisterCscdr1FieldUartclkpodfEnumDivide_10 RegisterCscdr1FieldUart_clk_podfEnumType = 0x9

	// RegisterCscdr1FieldUartclkpodfEnumDivide_11 Divide by 11
	RegisterCscdr1FieldUartclkpodfEnumDivide_11 RegisterCscdr1FieldUart_clk_podfEnumType = 0xa

	// RegisterCscdr1FieldUartclkpodfEnumDivide_12 Divide by 12
	RegisterCscdr1FieldUartclkpodfEnumDivide_12 RegisterCscdr1FieldUart_clk_podfEnumType = 0xb

	// RegisterCscdr1FieldUartclkpodfEnumDivide_13 Divide by 13
	RegisterCscdr1FieldUartclkpodfEnumDivide_13 RegisterCscdr1FieldUart_clk_podfEnumType = 0xc

	// RegisterCscdr1FieldUartclkpodfEnumDivide_14 Divide by 14
	RegisterCscdr1FieldUartclkpodfEnumDivide_14 RegisterCscdr1FieldUart_clk_podfEnumType = 0xd

	// RegisterCscdr1FieldUartclkpodfEnumDivide_15 Divide by 15
	RegisterCscdr1FieldUartclkpodfEnumDivide_15 RegisterCscdr1FieldUart_clk_podfEnumType = 0xe

	// RegisterCscdr1FieldUartclkpodfEnumDivide_16 Divide by 16
	RegisterCscdr1FieldUartclkpodfEnumDivide_16 RegisterCscdr1FieldUart_clk_podfEnumType = 0xf

	// RegisterCscdr1FieldUartclkpodfEnumDivide_17 Divide by 17
	RegisterCscdr1FieldUartclkpodfEnumDivide_17 RegisterCscdr1FieldUart_clk_podfEnumType = 0x10

	// RegisterCscdr1FieldUartclkpodfEnumDivide_18 Divide by 18
	RegisterCscdr1FieldUartclkpodfEnumDivide_18 RegisterCscdr1FieldUart_clk_podfEnumType = 0x11

	// RegisterCscdr1FieldUartclkpodfEnumDivide_19 Divide by 19
	RegisterCscdr1FieldUartclkpodfEnumDivide_19 RegisterCscdr1FieldUart_clk_podfEnumType = 0x12

	// RegisterCscdr1FieldUartclkpodfEnumDivide_20 Divide by 20
	RegisterCscdr1FieldUartclkpodfEnumDivide_20 RegisterCscdr1FieldUart_clk_podfEnumType = 0x13

	// RegisterCscdr1FieldUartclkpodfEnumDivide_21 Divide by 21
	RegisterCscdr1FieldUartclkpodfEnumDivide_21 RegisterCscdr1FieldUart_clk_podfEnumType = 0x14

	// RegisterCscdr1FieldUartclkpodfEnumDivide_22 Divide by 22
	RegisterCscdr1FieldUartclkpodfEnumDivide_22 RegisterCscdr1FieldUart_clk_podfEnumType = 0x15

	// RegisterCscdr1FieldUartclkpodfEnumDivide_23 Divide by 23
	RegisterCscdr1FieldUartclkpodfEnumDivide_23 RegisterCscdr1FieldUart_clk_podfEnumType = 0x16

	// RegisterCscdr1FieldUartclkpodfEnumDivide_24 Divide by 24
	RegisterCscdr1FieldUartclkpodfEnumDivide_24 RegisterCscdr1FieldUart_clk_podfEnumType = 0x17

	// RegisterCscdr1FieldUartclkpodfEnumDivide_25 Divide by 25
	RegisterCscdr1FieldUartclkpodfEnumDivide_25 RegisterCscdr1FieldUart_clk_podfEnumType = 0x18

	// RegisterCscdr1FieldUartclkpodfEnumDivide_26 Divide by 26
	RegisterCscdr1FieldUartclkpodfEnumDivide_26 RegisterCscdr1FieldUart_clk_podfEnumType = 0x19

	// RegisterCscdr1FieldUartclkpodfEnumDivide_27 Divide by 27
	RegisterCscdr1FieldUartclkpodfEnumDivide_27 RegisterCscdr1FieldUart_clk_podfEnumType = 0x1a

	// RegisterCscdr1FieldUartclkpodfEnumDivide_28 Divide by 28
	RegisterCscdr1FieldUartclkpodfEnumDivide_28 RegisterCscdr1FieldUart_clk_podfEnumType = 0x1b

	// RegisterCscdr1FieldUartclkpodfEnumDivide_29 Divide by 29
	RegisterCscdr1FieldUartclkpodfEnumDivide_29 RegisterCscdr1FieldUart_clk_podfEnumType = 0x1c

	// RegisterCscdr1FieldUartclkpodfEnumDivide_30 Divide by 30
	RegisterCscdr1FieldUartclkpodfEnumDivide_30 RegisterCscdr1FieldUart_clk_podfEnumType = 0x1d

	// RegisterCscdr1FieldUartclkpodfEnumDivide_31 Divide by 31
	RegisterCscdr1FieldUartclkpodfEnumDivide_31 RegisterCscdr1FieldUart_clk_podfEnumType = 0x1e

	// RegisterCscdr1FieldUartclkpodfEnumDivide_32 Divide by 32
	RegisterCscdr1FieldUartclkpodfEnumDivide_32 RegisterCscdr1FieldUart_clk_podfEnumType = 0x1f

	// RegisterCscdr1FieldUartclkpodfEnumDivide_33 Divide by 33
	RegisterCscdr1FieldUartclkpodfEnumDivide_33 RegisterCscdr1FieldUart_clk_podfEnumType = 0x20

	// RegisterCscdr1FieldUartclkpodfEnumDivide_34 Divide by 34
	RegisterCscdr1FieldUartclkpodfEnumDivide_34 RegisterCscdr1FieldUart_clk_podfEnumType = 0x21

	// RegisterCscdr1FieldUartclkpodfEnumDivide_35 Divide by 35
	RegisterCscdr1FieldUartclkpodfEnumDivide_35 RegisterCscdr1FieldUart_clk_podfEnumType = 0x22

	// RegisterCscdr1FieldUartclkpodfEnumDivide_36 Divide by 36
	RegisterCscdr1FieldUartclkpodfEnumDivide_36 RegisterCscdr1FieldUart_clk_podfEnumType = 0x23

	// RegisterCscdr1FieldUartclkpodfEnumDivide_37 Divide by 37
	RegisterCscdr1FieldUartclkpodfEnumDivide_37 RegisterCscdr1FieldUart_clk_podfEnumType = 0x24

	// RegisterCscdr1FieldUartclkpodfEnumDivide_38 Divide by 38
	RegisterCscdr1FieldUartclkpodfEnumDivide_38 RegisterCscdr1FieldUart_clk_podfEnumType = 0x25

	// RegisterCscdr1FieldUartclkpodfEnumDivide_39 Divide by 39
	RegisterCscdr1FieldUartclkpodfEnumDivide_39 RegisterCscdr1FieldUart_clk_podfEnumType = 0x26

	// RegisterCscdr1FieldUartclkpodfEnumDivide_40 Divide by 40
	RegisterCscdr1FieldUartclkpodfEnumDivide_40 RegisterCscdr1FieldUart_clk_podfEnumType = 0x27

	// RegisterCscdr1FieldUartclkpodfEnumDivide_41 Divide by 41
	RegisterCscdr1FieldUartclkpodfEnumDivide_41 RegisterCscdr1FieldUart_clk_podfEnumType = 0x28

	// RegisterCscdr1FieldUartclkpodfEnumDivide_42 Divide by 42
	RegisterCscdr1FieldUartclkpodfEnumDivide_42 RegisterCscdr1FieldUart_clk_podfEnumType = 0x29

	// RegisterCscdr1FieldUartclkpodfEnumDivide_43 Divide by 43
	RegisterCscdr1FieldUartclkpodfEnumDivide_43 RegisterCscdr1FieldUart_clk_podfEnumType = 0x2a

	// RegisterCscdr1FieldUartclkpodfEnumDivide_44 Divide by 44
	RegisterCscdr1FieldUartclkpodfEnumDivide_44 RegisterCscdr1FieldUart_clk_podfEnumType = 0x2b

	// RegisterCscdr1FieldUartclkpodfEnumDivide_45 Divide by 45
	RegisterCscdr1FieldUartclkpodfEnumDivide_45 RegisterCscdr1FieldUart_clk_podfEnumType = 0x2c

	// RegisterCscdr1FieldUartclkpodfEnumDivide_46 Divide by 46
	RegisterCscdr1FieldUartclkpodfEnumDivide_46 RegisterCscdr1FieldUart_clk_podfEnumType = 0x2d

	// RegisterCscdr1FieldUartclkpodfEnumDivide_47 Divide by 47
	RegisterCscdr1FieldUartclkpodfEnumDivide_47 RegisterCscdr1FieldUart_clk_podfEnumType = 0x2e

	// RegisterCscdr1FieldUartclkpodfEnumDivide_48 Divide by 48
	RegisterCscdr1FieldUartclkpodfEnumDivide_48 RegisterCscdr1FieldUart_clk_podfEnumType = 0x2f

	// RegisterCscdr1FieldUartclkpodfEnumDivide_49 Divide by 49
	RegisterCscdr1FieldUartclkpodfEnumDivide_49 RegisterCscdr1FieldUart_clk_podfEnumType = 0x30

	// RegisterCscdr1FieldUartclkpodfEnumDivide_50 Divide by 50
	RegisterCscdr1FieldUartclkpodfEnumDivide_50 RegisterCscdr1FieldUart_clk_podfEnumType = 0x31

	// RegisterCscdr1FieldUartclkpodfEnumDivide_51 Divide by 51
	RegisterCscdr1FieldUartclkpodfEnumDivide_51 RegisterCscdr1FieldUart_clk_podfEnumType = 0x32

	// RegisterCscdr1FieldUartclkpodfEnumDivide_52 Divide by 52
	RegisterCscdr1FieldUartclkpodfEnumDivide_52 RegisterCscdr1FieldUart_clk_podfEnumType = 0x33

	// RegisterCscdr1FieldUartclkpodfEnumDivide_53 Divide by 53
	RegisterCscdr1FieldUartclkpodfEnumDivide_53 RegisterCscdr1FieldUart_clk_podfEnumType = 0x34

	// RegisterCscdr1FieldUartclkpodfEnumDivide_54 Divide by 54
	RegisterCscdr1FieldUartclkpodfEnumDivide_54 RegisterCscdr1FieldUart_clk_podfEnumType = 0x35

	// RegisterCscdr1FieldUartclkpodfEnumDivide_55 Divide by 55
	RegisterCscdr1FieldUartclkpodfEnumDivide_55 RegisterCscdr1FieldUart_clk_podfEnumType = 0x36

	// RegisterCscdr1FieldUartclkpodfEnumDivide_56 Divide by 56
	RegisterCscdr1FieldUartclkpodfEnumDivide_56 RegisterCscdr1FieldUart_clk_podfEnumType = 0x37

	// RegisterCscdr1FieldUartclkpodfEnumDivide_57 Divide by 57
	RegisterCscdr1FieldUartclkpodfEnumDivide_57 RegisterCscdr1FieldUart_clk_podfEnumType = 0x38

	// RegisterCscdr1FieldUartclkpodfEnumDivide_58 Divide by 58
	RegisterCscdr1FieldUartclkpodfEnumDivide_58 RegisterCscdr1FieldUart_clk_podfEnumType = 0x39

	// RegisterCscdr1FieldUartclkpodfEnumDivide_59 Divide by 59
	RegisterCscdr1FieldUartclkpodfEnumDivide_59 RegisterCscdr1FieldUart_clk_podfEnumType = 0x3a

	// RegisterCscdr1FieldUartclkpodfEnumDivide_60 Divide by 60
	RegisterCscdr1FieldUartclkpodfEnumDivide_60 RegisterCscdr1FieldUart_clk_podfEnumType = 0x3b

	// RegisterCscdr1FieldUartclkpodfEnumDivide_61 Divide by 61
	RegisterCscdr1FieldUartclkpodfEnumDivide_61 RegisterCscdr1FieldUart_clk_podfEnumType = 0x3c

	// RegisterCscdr1FieldUartclkpodfEnumDivide_62 Divide by 62
	RegisterCscdr1FieldUartclkpodfEnumDivide_62 RegisterCscdr1FieldUart_clk_podfEnumType = 0x3d

	// RegisterCscdr1FieldUartclkpodfEnumDivide_63 Divide by 63
	RegisterCscdr1FieldUartclkpodfEnumDivide_63 RegisterCscdr1FieldUart_clk_podfEnumType = 0x3e

	// RegisterCscdr1FieldUartclkpodfEnumDivide_64 Divide by 64
	RegisterCscdr1FieldUartclkpodfEnumDivide_64 RegisterCscdr1FieldUart_clk_podfEnumType = 0x3f

	RegisterCscdr1FieldUartclkpodfShift = 0
	RegisterCscdr1FieldUartclkpodfMask  = 0x3f
)

// GetUartclkpodf Divider for uart clock podf.
func (r *RegisterCscdr1Type) GetUartclkpodf() RegisterCscdr1FieldUart_clk_podfEnumType {
	return RegisterCscdr1FieldUart_clk_podfEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCscdr1FieldUartclkpodfMask) >> RegisterCscdr1FieldUartclkpodfShift)
}

// SetUartclkpodf Divider for uart clock podf.
func (r *RegisterCscdr1Type) SetUartclkpodf(value RegisterCscdr1FieldUart_clk_podfEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCscdr1FieldUartclkpodfMask)|(uint32(value)<<RegisterCscdr1FieldUartclkpodfShift))
}

type RegisterCscdr1FieldUart_clk_selEnumType bool

const (
	// RegisterCscdr1FieldUartclkselEnumUart_clk_sel_0 derive clock from pll3_80m
	RegisterCscdr1FieldUartclkselEnumUart_clk_sel_0 RegisterCscdr1FieldUart_clk_selEnumType = false

	// RegisterCscdr1FieldUartclkselEnumUart_clk_sel_1 derive clock from osc_clk
	RegisterCscdr1FieldUartclkselEnumUart_clk_sel_1 RegisterCscdr1FieldUart_clk_selEnumType = true

	RegisterCscdr1FieldUartclkselShift = 6
	RegisterCscdr1FieldUartclkselMask  = 0x40
)

// GetUartclksel Selector for the UART clock multiplexor
func (r *RegisterCscdr1Type) GetUartclksel() RegisterCscdr1FieldUart_clk_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCscdr1FieldUartclkselMask) != 0
}

// SetUartclksel Selector for the UART clock multiplexor
func (r *RegisterCscdr1Type) SetUartclksel(value RegisterCscdr1FieldUart_clk_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCscdr1FieldUartclkselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCscdr1FieldUartclkselMask)
	}
}

type RegisterCscdr1FieldUsdhc1_podfEnumType uint8

const (
	// RegisterCscdr1FieldUsdhc1podfEnumUsdhc1_podf_0 divide by 1
	RegisterCscdr1FieldUsdhc1podfEnumUsdhc1_podf_0 RegisterCscdr1FieldUsdhc1_podfEnumType = 0x0

	// RegisterCscdr1FieldUsdhc1podfEnumUsdhc1_podf_1 divide by 2
	RegisterCscdr1FieldUsdhc1podfEnumUsdhc1_podf_1 RegisterCscdr1FieldUsdhc1_podfEnumType = 0x1

	// RegisterCscdr1FieldUsdhc1podfEnumUsdhc1_podf_2 divide by 3
	RegisterCscdr1FieldUsdhc1podfEnumUsdhc1_podf_2 RegisterCscdr1FieldUsdhc1_podfEnumType = 0x2

	// RegisterCscdr1FieldUsdhc1podfEnumUsdhc1_podf_3 divide by 4
	RegisterCscdr1FieldUsdhc1podfEnumUsdhc1_podf_3 RegisterCscdr1FieldUsdhc1_podfEnumType = 0x3

	// RegisterCscdr1FieldUsdhc1podfEnumUsdhc1_podf_4 divide by 5
	RegisterCscdr1FieldUsdhc1podfEnumUsdhc1_podf_4 RegisterCscdr1FieldUsdhc1_podfEnumType = 0x4

	// RegisterCscdr1FieldUsdhc1podfEnumUsdhc1_podf_5 divide by 6
	RegisterCscdr1FieldUsdhc1podfEnumUsdhc1_podf_5 RegisterCscdr1FieldUsdhc1_podfEnumType = 0x5

	// RegisterCscdr1FieldUsdhc1podfEnumUsdhc1_podf_6 divide by 7
	RegisterCscdr1FieldUsdhc1podfEnumUsdhc1_podf_6 RegisterCscdr1FieldUsdhc1_podfEnumType = 0x6

	// RegisterCscdr1FieldUsdhc1podfEnumUsdhc1_podf_7 divide by 8
	RegisterCscdr1FieldUsdhc1podfEnumUsdhc1_podf_7 RegisterCscdr1FieldUsdhc1_podfEnumType = 0x7

	RegisterCscdr1FieldUsdhc1podfShift = 11
	RegisterCscdr1FieldUsdhc1podfMask  = 0x3800
)

// GetUsdhc1podf Divider for usdhc1 clock podf. Divider should be updated when output clock is gated.
func (r *RegisterCscdr1Type) GetUsdhc1podf() RegisterCscdr1FieldUsdhc1_podfEnumType {
	return RegisterCscdr1FieldUsdhc1_podfEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCscdr1FieldUsdhc1podfMask) >> RegisterCscdr1FieldUsdhc1podfShift)
}

// SetUsdhc1podf Divider for usdhc1 clock podf. Divider should be updated when output clock is gated.
func (r *RegisterCscdr1Type) SetUsdhc1podf(value RegisterCscdr1FieldUsdhc1_podfEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCscdr1FieldUsdhc1podfMask)|(uint32(value)<<RegisterCscdr1FieldUsdhc1podfShift))
}

type RegisterCscdr1FieldUsdhc2_podfEnumType uint8

const (
	// RegisterCscdr1FieldUsdhc2podfEnumUsdhc2_podf_0 divide by 1
	RegisterCscdr1FieldUsdhc2podfEnumUsdhc2_podf_0 RegisterCscdr1FieldUsdhc2_podfEnumType = 0x0

	// RegisterCscdr1FieldUsdhc2podfEnumUsdhc2_podf_1 divide by 2
	RegisterCscdr1FieldUsdhc2podfEnumUsdhc2_podf_1 RegisterCscdr1FieldUsdhc2_podfEnumType = 0x1

	// RegisterCscdr1FieldUsdhc2podfEnumUsdhc2_podf_2 divide by 3
	RegisterCscdr1FieldUsdhc2podfEnumUsdhc2_podf_2 RegisterCscdr1FieldUsdhc2_podfEnumType = 0x2

	// RegisterCscdr1FieldUsdhc2podfEnumUsdhc2_podf_3 divide by 4
	RegisterCscdr1FieldUsdhc2podfEnumUsdhc2_podf_3 RegisterCscdr1FieldUsdhc2_podfEnumType = 0x3

	// RegisterCscdr1FieldUsdhc2podfEnumUsdhc2_podf_4 divide by 5
	RegisterCscdr1FieldUsdhc2podfEnumUsdhc2_podf_4 RegisterCscdr1FieldUsdhc2_podfEnumType = 0x4

	// RegisterCscdr1FieldUsdhc2podfEnumUsdhc2_podf_5 divide by 6
	RegisterCscdr1FieldUsdhc2podfEnumUsdhc2_podf_5 RegisterCscdr1FieldUsdhc2_podfEnumType = 0x5

	// RegisterCscdr1FieldUsdhc2podfEnumUsdhc2_podf_6 divide by 7
	RegisterCscdr1FieldUsdhc2podfEnumUsdhc2_podf_6 RegisterCscdr1FieldUsdhc2_podfEnumType = 0x6

	// RegisterCscdr1FieldUsdhc2podfEnumUsdhc2_podf_7 divide by 8
	RegisterCscdr1FieldUsdhc2podfEnumUsdhc2_podf_7 RegisterCscdr1FieldUsdhc2_podfEnumType = 0x7

	RegisterCscdr1FieldUsdhc2podfShift = 16
	RegisterCscdr1FieldUsdhc2podfMask  = 0x70000
)

// GetUsdhc2podf Divider for usdhc2 clock. Divider should be updated when output clock is gated.
func (r *RegisterCscdr1Type) GetUsdhc2podf() RegisterCscdr1FieldUsdhc2_podfEnumType {
	return RegisterCscdr1FieldUsdhc2_podfEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCscdr1FieldUsdhc2podfMask) >> RegisterCscdr1FieldUsdhc2podfShift)
}

// SetUsdhc2podf Divider for usdhc2 clock. Divider should be updated when output clock is gated.
func (r *RegisterCscdr1Type) SetUsdhc2podf(value RegisterCscdr1FieldUsdhc2_podfEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCscdr1FieldUsdhc2podfMask)|(uint32(value)<<RegisterCscdr1FieldUsdhc2podfShift))
}

type RegisterCscdr1FieldTrace_podfEnumType uint8

const (
	// RegisterCscdr1FieldTracepodfEnumTrace_podf_0 divide by 1
	RegisterCscdr1FieldTracepodfEnumTrace_podf_0 RegisterCscdr1FieldTrace_podfEnumType = 0x0

	// RegisterCscdr1FieldTracepodfEnumTrace_podf_1 divide by 2
	RegisterCscdr1FieldTracepodfEnumTrace_podf_1 RegisterCscdr1FieldTrace_podfEnumType = 0x1

	// RegisterCscdr1FieldTracepodfEnumTrace_podf_2 divide by 3
	RegisterCscdr1FieldTracepodfEnumTrace_podf_2 RegisterCscdr1FieldTrace_podfEnumType = 0x2

	// RegisterCscdr1FieldTracepodfEnumTrace_podf_3 divide by 4
	RegisterCscdr1FieldTracepodfEnumTrace_podf_3 RegisterCscdr1FieldTrace_podfEnumType = 0x3

	RegisterCscdr1FieldTracepodfShift = 25
	RegisterCscdr1FieldTracepodfMask  = 0x6000000
)

// GetTracepodf Divider for trace clock. Divider should be updated when output clock is gated.
func (r *RegisterCscdr1Type) GetTracepodf() RegisterCscdr1FieldTrace_podfEnumType {
	return RegisterCscdr1FieldTrace_podfEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCscdr1FieldTracepodfMask) >> RegisterCscdr1FieldTracepodfShift)
}

// SetTracepodf Divider for trace clock. Divider should be updated when output clock is gated.
func (r *RegisterCscdr1Type) SetTracepodf(value RegisterCscdr1FieldTrace_podfEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCscdr1FieldTracepodfMask)|(uint32(value)<<RegisterCscdr1FieldTracepodfShift))
}

// RegisterCs1cdrType CCM Clock Divider Register
type RegisterCs1cdrType uint32

func (r *RegisterCs1cdrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCs1cdrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCs1cdrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCs1cdrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCs1cdrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCs1cdrFieldSai1_clk_podfEnumType uint8

const (
	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_1 Divide by 1
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_1 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x0

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_2 Divide by 2
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_2 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x1

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_3 Divide by 3
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_3 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x2

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_4 Divide by 4
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_4 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x3

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_5 Divide by 5
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_5 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x4

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_6 Divide by 6
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_6 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x5

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_7 Divide by 7
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_7 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x6

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_8 Divide by 8
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_8 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x7

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_9 Divide by 9
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_9 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x8

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_10 Divide by 10
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_10 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x9

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_11 Divide by 11
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_11 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0xa

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_12 Divide by 12
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_12 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0xb

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_13 Divide by 13
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_13 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0xc

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_14 Divide by 14
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_14 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0xd

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_15 Divide by 15
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_15 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0xe

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_16 Divide by 16
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_16 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0xf

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_17 Divide by 17
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_17 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x10

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_18 Divide by 18
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_18 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x11

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_19 Divide by 19
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_19 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x12

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_20 Divide by 20
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_20 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x13

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_21 Divide by 21
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_21 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x14

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_22 Divide by 22
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_22 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x15

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_23 Divide by 23
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_23 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x16

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_24 Divide by 24
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_24 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x17

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_25 Divide by 25
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_25 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x18

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_26 Divide by 26
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_26 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x19

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_27 Divide by 27
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_27 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x1a

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_28 Divide by 28
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_28 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x1b

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_29 Divide by 29
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_29 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x1c

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_30 Divide by 30
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_30 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x1d

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_31 Divide by 31
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_31 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x1e

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_32 Divide by 32
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_32 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x1f

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_33 Divide by 33
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_33 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x20

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_34 Divide by 34
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_34 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x21

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_35 Divide by 35
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_35 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x22

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_36 Divide by 36
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_36 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x23

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_37 Divide by 37
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_37 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x24

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_38 Divide by 38
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_38 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x25

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_39 Divide by 39
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_39 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x26

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_40 Divide by 40
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_40 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x27

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_41 Divide by 41
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_41 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x28

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_42 Divide by 42
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_42 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x29

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_43 Divide by 43
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_43 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x2a

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_44 Divide by 44
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_44 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x2b

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_45 Divide by 45
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_45 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x2c

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_46 Divide by 46
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_46 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x2d

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_47 Divide by 47
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_47 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x2e

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_48 Divide by 48
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_48 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x2f

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_49 Divide by 49
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_49 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x30

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_50 Divide by 50
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_50 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x31

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_51 Divide by 51
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_51 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x32

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_52 Divide by 52
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_52 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x33

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_53 Divide by 53
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_53 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x34

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_54 Divide by 54
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_54 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x35

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_55 Divide by 55
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_55 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x36

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_56 Divide by 56
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_56 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x37

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_57 Divide by 57
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_57 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x38

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_58 Divide by 58
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_58 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x39

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_59 Divide by 59
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_59 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x3a

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_60 Divide by 60
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_60 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x3b

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_61 Divide by 61
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_61 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x3c

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_62 Divide by 62
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_62 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x3d

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_63 Divide by 63
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_63 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x3e

	// RegisterCs1cdrFieldSai1clkpodfEnumDivide_64 Divide by 64
	RegisterCs1cdrFieldSai1clkpodfEnumDivide_64 RegisterCs1cdrFieldSai1_clk_podfEnumType = 0x3f

	RegisterCs1cdrFieldSai1clkpodfShift = 0
	RegisterCs1cdrFieldSai1clkpodfMask  = 0x3f
)

// GetSai1clkpodf Divider for sai1 clock podf. The input clock to this divider should be lower than 300Mhz, the predivider can be used to achieve this.
func (r *RegisterCs1cdrType) GetSai1clkpodf() RegisterCs1cdrFieldSai1_clk_podfEnumType {
	return RegisterCs1cdrFieldSai1_clk_podfEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCs1cdrFieldSai1clkpodfMask) >> RegisterCs1cdrFieldSai1clkpodfShift)
}

// SetSai1clkpodf Divider for sai1 clock podf. The input clock to this divider should be lower than 300Mhz, the predivider can be used to achieve this.
func (r *RegisterCs1cdrType) SetSai1clkpodf(value RegisterCs1cdrFieldSai1_clk_podfEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCs1cdrFieldSai1clkpodfMask)|(uint32(value)<<RegisterCs1cdrFieldSai1clkpodfShift))
}

type RegisterCs1cdrFieldSai1_clk_predEnumType uint8

const (
	// RegisterCs1cdrFieldSai1clkpredEnumSai1_clk_pred_0 divide by 1
	RegisterCs1cdrFieldSai1clkpredEnumSai1_clk_pred_0 RegisterCs1cdrFieldSai1_clk_predEnumType = 0x0

	// RegisterCs1cdrFieldSai1clkpredEnumSai1_clk_pred_1 divide by 2
	RegisterCs1cdrFieldSai1clkpredEnumSai1_clk_pred_1 RegisterCs1cdrFieldSai1_clk_predEnumType = 0x1

	// RegisterCs1cdrFieldSai1clkpredEnumSai1_clk_pred_2 divide by 3
	RegisterCs1cdrFieldSai1clkpredEnumSai1_clk_pred_2 RegisterCs1cdrFieldSai1_clk_predEnumType = 0x2

	// RegisterCs1cdrFieldSai1clkpredEnumSai1_clk_pred_3 divide by 4
	RegisterCs1cdrFieldSai1clkpredEnumSai1_clk_pred_3 RegisterCs1cdrFieldSai1_clk_predEnumType = 0x3

	// RegisterCs1cdrFieldSai1clkpredEnumSai1_clk_pred_4 divide by 5
	RegisterCs1cdrFieldSai1clkpredEnumSai1_clk_pred_4 RegisterCs1cdrFieldSai1_clk_predEnumType = 0x4

	// RegisterCs1cdrFieldSai1clkpredEnumSai1_clk_pred_5 divide by 6
	RegisterCs1cdrFieldSai1clkpredEnumSai1_clk_pred_5 RegisterCs1cdrFieldSai1_clk_predEnumType = 0x5

	// RegisterCs1cdrFieldSai1clkpredEnumSai1_clk_pred_6 divide by 7
	RegisterCs1cdrFieldSai1clkpredEnumSai1_clk_pred_6 RegisterCs1cdrFieldSai1_clk_predEnumType = 0x6

	// RegisterCs1cdrFieldSai1clkpredEnumSai1_clk_pred_7 divide by 8
	RegisterCs1cdrFieldSai1clkpredEnumSai1_clk_pred_7 RegisterCs1cdrFieldSai1_clk_predEnumType = 0x7

	RegisterCs1cdrFieldSai1clkpredShift = 6
	RegisterCs1cdrFieldSai1clkpredMask  = 0x1c0
)

// GetSai1clkpred Divider for sai1 clock pred.
func (r *RegisterCs1cdrType) GetSai1clkpred() RegisterCs1cdrFieldSai1_clk_predEnumType {
	return RegisterCs1cdrFieldSai1_clk_predEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCs1cdrFieldSai1clkpredMask) >> RegisterCs1cdrFieldSai1clkpredShift)
}

// SetSai1clkpred Divider for sai1 clock pred.
func (r *RegisterCs1cdrType) SetSai1clkpred(value RegisterCs1cdrFieldSai1_clk_predEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCs1cdrFieldSai1clkpredMask)|(uint32(value)<<RegisterCs1cdrFieldSai1clkpredShift))
}

type RegisterCs1cdrFieldFlexio2_clk_predEnumType uint8

const (
	// RegisterCs1cdrFieldFlexio2clkpredEnumFlexio2_clk_pred_0 divide by 1
	RegisterCs1cdrFieldFlexio2clkpredEnumFlexio2_clk_pred_0 RegisterCs1cdrFieldFlexio2_clk_predEnumType = 0x0

	// RegisterCs1cdrFieldFlexio2clkpredEnumFlexio2_clk_pred_1 divide by 2
	RegisterCs1cdrFieldFlexio2clkpredEnumFlexio2_clk_pred_1 RegisterCs1cdrFieldFlexio2_clk_predEnumType = 0x1

	// RegisterCs1cdrFieldFlexio2clkpredEnumFlexio2_clk_pred_2 divide by 3
	RegisterCs1cdrFieldFlexio2clkpredEnumFlexio2_clk_pred_2 RegisterCs1cdrFieldFlexio2_clk_predEnumType = 0x2

	// RegisterCs1cdrFieldFlexio2clkpredEnumFlexio2_clk_pred_3 divide by 4
	RegisterCs1cdrFieldFlexio2clkpredEnumFlexio2_clk_pred_3 RegisterCs1cdrFieldFlexio2_clk_predEnumType = 0x3

	// RegisterCs1cdrFieldFlexio2clkpredEnumFlexio2_clk_pred_4 divide by 5
	RegisterCs1cdrFieldFlexio2clkpredEnumFlexio2_clk_pred_4 RegisterCs1cdrFieldFlexio2_clk_predEnumType = 0x4

	// RegisterCs1cdrFieldFlexio2clkpredEnumFlexio2_clk_pred_5 divide by 6
	RegisterCs1cdrFieldFlexio2clkpredEnumFlexio2_clk_pred_5 RegisterCs1cdrFieldFlexio2_clk_predEnumType = 0x5

	// RegisterCs1cdrFieldFlexio2clkpredEnumFlexio2_clk_pred_6 divide by 7
	RegisterCs1cdrFieldFlexio2clkpredEnumFlexio2_clk_pred_6 RegisterCs1cdrFieldFlexio2_clk_predEnumType = 0x6

	// RegisterCs1cdrFieldFlexio2clkpredEnumFlexio2_clk_pred_7 divide by 8
	RegisterCs1cdrFieldFlexio2clkpredEnumFlexio2_clk_pred_7 RegisterCs1cdrFieldFlexio2_clk_predEnumType = 0x7

	RegisterCs1cdrFieldFlexio2clkpredShift = 9
	RegisterCs1cdrFieldFlexio2clkpredMask  = 0xe00
)

// GetFlexio2clkpred Divider for flexio2/flexio3 clock.
func (r *RegisterCs1cdrType) GetFlexio2clkpred() RegisterCs1cdrFieldFlexio2_clk_predEnumType {
	return RegisterCs1cdrFieldFlexio2_clk_predEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCs1cdrFieldFlexio2clkpredMask) >> RegisterCs1cdrFieldFlexio2clkpredShift)
}

// SetFlexio2clkpred Divider for flexio2/flexio3 clock.
func (r *RegisterCs1cdrType) SetFlexio2clkpred(value RegisterCs1cdrFieldFlexio2_clk_predEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCs1cdrFieldFlexio2clkpredMask)|(uint32(value)<<RegisterCs1cdrFieldFlexio2clkpredShift))
}

type RegisterCs1cdrFieldSai3_clk_podfEnumType uint8

const (
	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_1 Divide by 1
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_1 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x0

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_2 Divide by 2
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_2 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x1

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_3 Divide by 3
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_3 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x2

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_4 Divide by 4
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_4 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x3

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_5 Divide by 5
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_5 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x4

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_6 Divide by 6
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_6 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x5

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_7 Divide by 7
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_7 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x6

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_8 Divide by 8
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_8 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x7

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_9 Divide by 9
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_9 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x8

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_10 Divide by 10
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_10 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x9

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_11 Divide by 11
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_11 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0xa

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_12 Divide by 12
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_12 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0xb

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_13 Divide by 13
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_13 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0xc

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_14 Divide by 14
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_14 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0xd

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_15 Divide by 15
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_15 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0xe

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_16 Divide by 16
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_16 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0xf

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_17 Divide by 17
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_17 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x10

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_18 Divide by 18
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_18 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x11

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_19 Divide by 19
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_19 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x12

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_20 Divide by 20
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_20 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x13

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_21 Divide by 21
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_21 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x14

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_22 Divide by 22
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_22 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x15

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_23 Divide by 23
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_23 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x16

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_24 Divide by 24
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_24 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x17

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_25 Divide by 25
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_25 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x18

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_26 Divide by 26
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_26 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x19

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_27 Divide by 27
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_27 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x1a

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_28 Divide by 28
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_28 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x1b

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_29 Divide by 29
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_29 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x1c

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_30 Divide by 30
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_30 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x1d

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_31 Divide by 31
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_31 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x1e

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_32 Divide by 32
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_32 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x1f

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_33 Divide by 33
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_33 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x20

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_34 Divide by 34
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_34 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x21

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_35 Divide by 35
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_35 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x22

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_36 Divide by 36
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_36 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x23

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_37 Divide by 37
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_37 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x24

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_38 Divide by 38
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_38 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x25

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_39 Divide by 39
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_39 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x26

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_40 Divide by 40
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_40 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x27

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_41 Divide by 41
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_41 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x28

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_42 Divide by 42
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_42 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x29

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_43 Divide by 43
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_43 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x2a

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_44 Divide by 44
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_44 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x2b

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_45 Divide by 45
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_45 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x2c

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_46 Divide by 46
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_46 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x2d

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_47 Divide by 47
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_47 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x2e

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_48 Divide by 48
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_48 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x2f

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_49 Divide by 49
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_49 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x30

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_50 Divide by 50
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_50 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x31

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_51 Divide by 51
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_51 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x32

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_52 Divide by 52
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_52 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x33

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_53 Divide by 53
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_53 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x34

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_54 Divide by 54
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_54 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x35

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_55 Divide by 55
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_55 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x36

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_56 Divide by 56
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_56 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x37

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_57 Divide by 57
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_57 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x38

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_58 Divide by 58
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_58 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x39

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_59 Divide by 59
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_59 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x3a

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_60 Divide by 60
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_60 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x3b

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_61 Divide by 61
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_61 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x3c

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_62 Divide by 62
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_62 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x3d

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_63 Divide by 63
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_63 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x3e

	// RegisterCs1cdrFieldSai3clkpodfEnumDivide_64 Divide by 64
	RegisterCs1cdrFieldSai3clkpodfEnumDivide_64 RegisterCs1cdrFieldSai3_clk_podfEnumType = 0x3f

	RegisterCs1cdrFieldSai3clkpodfShift = 16
	RegisterCs1cdrFieldSai3clkpodfMask  = 0x3f0000
)

// GetSai3clkpodf Divider for sai3 clock podf. The input clock to this divider should be lower than 300Mhz, the predivider can be used to achieve this.
func (r *RegisterCs1cdrType) GetSai3clkpodf() RegisterCs1cdrFieldSai3_clk_podfEnumType {
	return RegisterCs1cdrFieldSai3_clk_podfEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCs1cdrFieldSai3clkpodfMask) >> RegisterCs1cdrFieldSai3clkpodfShift)
}

// SetSai3clkpodf Divider for sai3 clock podf. The input clock to this divider should be lower than 300Mhz, the predivider can be used to achieve this.
func (r *RegisterCs1cdrType) SetSai3clkpodf(value RegisterCs1cdrFieldSai3_clk_podfEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCs1cdrFieldSai3clkpodfMask)|(uint32(value)<<RegisterCs1cdrFieldSai3clkpodfShift))
}

type RegisterCs1cdrFieldSai3_clk_predEnumType uint8

const (
	// RegisterCs1cdrFieldSai3clkpredEnumSai3_clk_pred_0 divide by 1
	RegisterCs1cdrFieldSai3clkpredEnumSai3_clk_pred_0 RegisterCs1cdrFieldSai3_clk_predEnumType = 0x0

	// RegisterCs1cdrFieldSai3clkpredEnumSai3_clk_pred_1 divide by 2
	RegisterCs1cdrFieldSai3clkpredEnumSai3_clk_pred_1 RegisterCs1cdrFieldSai3_clk_predEnumType = 0x1

	// RegisterCs1cdrFieldSai3clkpredEnumSai3_clk_pred_2 divide by 3
	RegisterCs1cdrFieldSai3clkpredEnumSai3_clk_pred_2 RegisterCs1cdrFieldSai3_clk_predEnumType = 0x2

	// RegisterCs1cdrFieldSai3clkpredEnumSai3_clk_pred_3 divide by 4
	RegisterCs1cdrFieldSai3clkpredEnumSai3_clk_pred_3 RegisterCs1cdrFieldSai3_clk_predEnumType = 0x3

	// RegisterCs1cdrFieldSai3clkpredEnumSai3_clk_pred_4 divide by 5
	RegisterCs1cdrFieldSai3clkpredEnumSai3_clk_pred_4 RegisterCs1cdrFieldSai3_clk_predEnumType = 0x4

	// RegisterCs1cdrFieldSai3clkpredEnumSai3_clk_pred_5 divide by 6
	RegisterCs1cdrFieldSai3clkpredEnumSai3_clk_pred_5 RegisterCs1cdrFieldSai3_clk_predEnumType = 0x5

	// RegisterCs1cdrFieldSai3clkpredEnumSai3_clk_pred_6 divide by 7
	RegisterCs1cdrFieldSai3clkpredEnumSai3_clk_pred_6 RegisterCs1cdrFieldSai3_clk_predEnumType = 0x6

	// RegisterCs1cdrFieldSai3clkpredEnumSai3_clk_pred_7 divide by 8
	RegisterCs1cdrFieldSai3clkpredEnumSai3_clk_pred_7 RegisterCs1cdrFieldSai3_clk_predEnumType = 0x7

	RegisterCs1cdrFieldSai3clkpredShift = 22
	RegisterCs1cdrFieldSai3clkpredMask  = 0x1c00000
)

// GetSai3clkpred Divider for sai3/adc1/adc2 clock pred.
func (r *RegisterCs1cdrType) GetSai3clkpred() RegisterCs1cdrFieldSai3_clk_predEnumType {
	return RegisterCs1cdrFieldSai3_clk_predEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCs1cdrFieldSai3clkpredMask) >> RegisterCs1cdrFieldSai3clkpredShift)
}

// SetSai3clkpred Divider for sai3/adc1/adc2 clock pred.
func (r *RegisterCs1cdrType) SetSai3clkpred(value RegisterCs1cdrFieldSai3_clk_predEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCs1cdrFieldSai3clkpredMask)|(uint32(value)<<RegisterCs1cdrFieldSai3clkpredShift))
}

type RegisterCs1cdrFieldFlexio2_clk_podfEnumType uint8

const (
	// RegisterCs1cdrFieldFlexio2clkpodfEnumDivide_1 Divide by 1
	RegisterCs1cdrFieldFlexio2clkpodfEnumDivide_1 RegisterCs1cdrFieldFlexio2_clk_podfEnumType = 0x0

	// RegisterCs1cdrFieldFlexio2clkpodfEnumDivide_2 Divide by 2
	RegisterCs1cdrFieldFlexio2clkpodfEnumDivide_2 RegisterCs1cdrFieldFlexio2_clk_podfEnumType = 0x1

	// RegisterCs1cdrFieldFlexio2clkpodfEnumDivide_3 Divide by 3
	RegisterCs1cdrFieldFlexio2clkpodfEnumDivide_3 RegisterCs1cdrFieldFlexio2_clk_podfEnumType = 0x2

	// RegisterCs1cdrFieldFlexio2clkpodfEnumDivide_4 Divide by 4
	RegisterCs1cdrFieldFlexio2clkpodfEnumDivide_4 RegisterCs1cdrFieldFlexio2_clk_podfEnumType = 0x3

	// RegisterCs1cdrFieldFlexio2clkpodfEnumDivide_5 Divide by 5
	RegisterCs1cdrFieldFlexio2clkpodfEnumDivide_5 RegisterCs1cdrFieldFlexio2_clk_podfEnumType = 0x4

	// RegisterCs1cdrFieldFlexio2clkpodfEnumDivide_6 Divide by 6
	RegisterCs1cdrFieldFlexio2clkpodfEnumDivide_6 RegisterCs1cdrFieldFlexio2_clk_podfEnumType = 0x5

	// RegisterCs1cdrFieldFlexio2clkpodfEnumDivide_7 Divide by 7
	RegisterCs1cdrFieldFlexio2clkpodfEnumDivide_7 RegisterCs1cdrFieldFlexio2_clk_podfEnumType = 0x6

	// RegisterCs1cdrFieldFlexio2clkpodfEnumDivide_8 Divide by 8
	RegisterCs1cdrFieldFlexio2clkpodfEnumDivide_8 RegisterCs1cdrFieldFlexio2_clk_podfEnumType = 0x7

	RegisterCs1cdrFieldFlexio2clkpodfShift = 25
	RegisterCs1cdrFieldFlexio2clkpodfMask  = 0xe000000
)

// GetFlexio2clkpodf Divider for flexio2/flexio3 clock. Divider should be updated when output clock is gated.
func (r *RegisterCs1cdrType) GetFlexio2clkpodf() RegisterCs1cdrFieldFlexio2_clk_podfEnumType {
	return RegisterCs1cdrFieldFlexio2_clk_podfEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCs1cdrFieldFlexio2clkpodfMask) >> RegisterCs1cdrFieldFlexio2clkpodfShift)
}

// SetFlexio2clkpodf Divider for flexio2/flexio3 clock. Divider should be updated when output clock is gated.
func (r *RegisterCs1cdrType) SetFlexio2clkpodf(value RegisterCs1cdrFieldFlexio2_clk_podfEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCs1cdrFieldFlexio2clkpodfMask)|(uint32(value)<<RegisterCs1cdrFieldFlexio2clkpodfShift))
}

// RegisterCs2cdrType CCM Clock Divider Register
type RegisterCs2cdrType uint32

func (r *RegisterCs2cdrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCs2cdrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCs2cdrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCs2cdrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCs2cdrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCs2cdrFieldSai2_clk_podfEnumType uint8

const (
	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_1 Divide by 1
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_1 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x0

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_2 Divide by 2
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_2 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x1

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_3 Divide by 3
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_3 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x2

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_4 Divide by 4
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_4 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x3

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_5 Divide by 5
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_5 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x4

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_6 Divide by 6
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_6 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x5

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_7 Divide by 7
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_7 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x6

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_8 Divide by 8
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_8 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x7

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_9 Divide by 9
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_9 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x8

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_10 Divide by 10
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_10 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x9

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_11 Divide by 11
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_11 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0xa

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_12 Divide by 12
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_12 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0xb

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_13 Divide by 13
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_13 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0xc

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_14 Divide by 14
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_14 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0xd

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_15 Divide by 15
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_15 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0xe

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_16 Divide by 16
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_16 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0xf

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_17 Divide by 17
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_17 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x10

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_18 Divide by 18
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_18 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x11

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_19 Divide by 19
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_19 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x12

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_20 Divide by 20
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_20 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x13

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_21 Divide by 21
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_21 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x14

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_22 Divide by 22
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_22 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x15

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_23 Divide by 23
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_23 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x16

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_24 Divide by 24
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_24 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x17

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_25 Divide by 25
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_25 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x18

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_26 Divide by 26
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_26 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x19

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_27 Divide by 27
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_27 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x1a

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_28 Divide by 28
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_28 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x1b

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_29 Divide by 29
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_29 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x1c

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_30 Divide by 30
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_30 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x1d

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_31 Divide by 31
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_31 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x1e

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_32 Divide by 32
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_32 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x1f

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_33 Divide by 33
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_33 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x20

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_34 Divide by 34
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_34 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x21

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_35 Divide by 35
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_35 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x22

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_36 Divide by 36
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_36 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x23

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_37 Divide by 37
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_37 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x24

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_38 Divide by 38
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_38 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x25

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_39 Divide by 39
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_39 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x26

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_40 Divide by 40
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_40 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x27

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_41 Divide by 41
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_41 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x28

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_42 Divide by 42
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_42 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x29

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_43 Divide by 43
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_43 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x2a

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_44 Divide by 44
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_44 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x2b

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_45 Divide by 45
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_45 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x2c

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_46 Divide by 46
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_46 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x2d

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_47 Divide by 47
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_47 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x2e

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_48 Divide by 48
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_48 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x2f

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_49 Divide by 49
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_49 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x30

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_50 Divide by 50
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_50 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x31

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_51 Divide by 51
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_51 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x32

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_52 Divide by 52
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_52 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x33

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_53 Divide by 53
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_53 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x34

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_54 Divide by 54
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_54 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x35

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_55 Divide by 55
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_55 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x36

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_56 Divide by 56
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_56 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x37

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_57 Divide by 57
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_57 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x38

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_58 Divide by 58
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_58 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x39

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_59 Divide by 59
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_59 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x3a

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_60 Divide by 60
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_60 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x3b

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_61 Divide by 61
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_61 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x3c

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_62 Divide by 62
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_62 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x3d

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_63 Divide by 63
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_63 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x3e

	// RegisterCs2cdrFieldSai2clkpodfEnumDivide_64 Divide by 64
	RegisterCs2cdrFieldSai2clkpodfEnumDivide_64 RegisterCs2cdrFieldSai2_clk_podfEnumType = 0x3f

	RegisterCs2cdrFieldSai2clkpodfShift = 0
	RegisterCs2cdrFieldSai2clkpodfMask  = 0x3f
)

// GetSai2clkpodf Divider for sai2 clock podf. The input clock to this divider should be lower than 300Mhz, the predivider can be used to achieve this.
func (r *RegisterCs2cdrType) GetSai2clkpodf() RegisterCs2cdrFieldSai2_clk_podfEnumType {
	return RegisterCs2cdrFieldSai2_clk_podfEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCs2cdrFieldSai2clkpodfMask) >> RegisterCs2cdrFieldSai2clkpodfShift)
}

// SetSai2clkpodf Divider for sai2 clock podf. The input clock to this divider should be lower than 300Mhz, the predivider can be used to achieve this.
func (r *RegisterCs2cdrType) SetSai2clkpodf(value RegisterCs2cdrFieldSai2_clk_podfEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCs2cdrFieldSai2clkpodfMask)|(uint32(value)<<RegisterCs2cdrFieldSai2clkpodfShift))
}

type RegisterCs2cdrFieldSai2_clk_predEnumType uint8

const (
	// RegisterCs2cdrFieldSai2clkpredEnumSai2_clk_pred_0 divide by 1
	RegisterCs2cdrFieldSai2clkpredEnumSai2_clk_pred_0 RegisterCs2cdrFieldSai2_clk_predEnumType = 0x0

	// RegisterCs2cdrFieldSai2clkpredEnumSai2_clk_pred_1 divide by 2
	RegisterCs2cdrFieldSai2clkpredEnumSai2_clk_pred_1 RegisterCs2cdrFieldSai2_clk_predEnumType = 0x1

	// RegisterCs2cdrFieldSai2clkpredEnumSai2_clk_pred_2 divide by 3
	RegisterCs2cdrFieldSai2clkpredEnumSai2_clk_pred_2 RegisterCs2cdrFieldSai2_clk_predEnumType = 0x2

	// RegisterCs2cdrFieldSai2clkpredEnumSai2_clk_pred_3 divide by 4
	RegisterCs2cdrFieldSai2clkpredEnumSai2_clk_pred_3 RegisterCs2cdrFieldSai2_clk_predEnumType = 0x3

	// RegisterCs2cdrFieldSai2clkpredEnumSai2_clk_pred_4 divide by 5
	RegisterCs2cdrFieldSai2clkpredEnumSai2_clk_pred_4 RegisterCs2cdrFieldSai2_clk_predEnumType = 0x4

	// RegisterCs2cdrFieldSai2clkpredEnumSai2_clk_pred_5 divide by 6
	RegisterCs2cdrFieldSai2clkpredEnumSai2_clk_pred_5 RegisterCs2cdrFieldSai2_clk_predEnumType = 0x5

	// RegisterCs2cdrFieldSai2clkpredEnumSai2_clk_pred_6 divide by 7
	RegisterCs2cdrFieldSai2clkpredEnumSai2_clk_pred_6 RegisterCs2cdrFieldSai2_clk_predEnumType = 0x6

	// RegisterCs2cdrFieldSai2clkpredEnumSai2_clk_pred_7 divide by 8
	RegisterCs2cdrFieldSai2clkpredEnumSai2_clk_pred_7 RegisterCs2cdrFieldSai2_clk_predEnumType = 0x7

	RegisterCs2cdrFieldSai2clkpredShift = 6
	RegisterCs2cdrFieldSai2clkpredMask  = 0x1c0
)

// GetSai2clkpred Divider for sai2 clock pred.Divider should be updated when output clock is gated.
func (r *RegisterCs2cdrType) GetSai2clkpred() RegisterCs2cdrFieldSai2_clk_predEnumType {
	return RegisterCs2cdrFieldSai2_clk_predEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCs2cdrFieldSai2clkpredMask) >> RegisterCs2cdrFieldSai2clkpredShift)
}

// SetSai2clkpred Divider for sai2 clock pred.Divider should be updated when output clock is gated.
func (r *RegisterCs2cdrType) SetSai2clkpred(value RegisterCs2cdrFieldSai2_clk_predEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCs2cdrFieldSai2clkpredMask)|(uint32(value)<<RegisterCs2cdrFieldSai2clkpredShift))
}

// RegisterCdcdrType CCM D1 Clock Divider Register
type RegisterCdcdrType uint32

func (r *RegisterCdcdrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCdcdrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCdcdrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCdcdrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCdcdrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCdcdrFieldFlexio1_clk_selEnumType uint8

const (
	// RegisterCdcdrFieldFlexio1clkselEnumFlexio1_clk_sel_0 derive clock from PLL4
	RegisterCdcdrFieldFlexio1clkselEnumFlexio1_clk_sel_0 RegisterCdcdrFieldFlexio1_clk_selEnumType = 0x0

	// RegisterCdcdrFieldFlexio1clkselEnumFlexio1_clk_sel_1 derive clock from PLL3 PFD2
	RegisterCdcdrFieldFlexio1clkselEnumFlexio1_clk_sel_1 RegisterCdcdrFieldFlexio1_clk_selEnumType = 0x1

	// RegisterCdcdrFieldFlexio1clkselEnumFlexio1_clk_sel_2 derive clock from PLL5
	RegisterCdcdrFieldFlexio1clkselEnumFlexio1_clk_sel_2 RegisterCdcdrFieldFlexio1_clk_selEnumType = 0x2

	// RegisterCdcdrFieldFlexio1clkselEnumFlexio1_clk_sel_3 derive clock from pll3_sw_clk
	RegisterCdcdrFieldFlexio1clkselEnumFlexio1_clk_sel_3 RegisterCdcdrFieldFlexio1_clk_selEnumType = 0x3

	RegisterCdcdrFieldFlexio1clkselShift = 7
	RegisterCdcdrFieldFlexio1clkselMask  = 0x180
)

// GetFlexio1clksel Selector for flexio1 clock multiplexer
func (r *RegisterCdcdrType) GetFlexio1clksel() RegisterCdcdrFieldFlexio1_clk_selEnumType {
	return RegisterCdcdrFieldFlexio1_clk_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCdcdrFieldFlexio1clkselMask) >> RegisterCdcdrFieldFlexio1clkselShift)
}

// SetFlexio1clksel Selector for flexio1 clock multiplexer
func (r *RegisterCdcdrType) SetFlexio1clksel(value RegisterCdcdrFieldFlexio1_clk_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCdcdrFieldFlexio1clkselMask)|(uint32(value)<<RegisterCdcdrFieldFlexio1clkselShift))
}

type RegisterCdcdrFieldFlexio1_clk_podfEnumType uint8

const (
	// RegisterCdcdrFieldFlexio1clkpodfEnumDivide_1 Divide by 1
	RegisterCdcdrFieldFlexio1clkpodfEnumDivide_1 RegisterCdcdrFieldFlexio1_clk_podfEnumType = 0x0

	// RegisterCdcdrFieldFlexio1clkpodfEnumDivide_2 Divide by 2
	RegisterCdcdrFieldFlexio1clkpodfEnumDivide_2 RegisterCdcdrFieldFlexio1_clk_podfEnumType = 0x1

	// RegisterCdcdrFieldFlexio1clkpodfEnumDivide_3 Divide by 3
	RegisterCdcdrFieldFlexio1clkpodfEnumDivide_3 RegisterCdcdrFieldFlexio1_clk_podfEnumType = 0x2

	// RegisterCdcdrFieldFlexio1clkpodfEnumDivide_4 Divide by 4
	RegisterCdcdrFieldFlexio1clkpodfEnumDivide_4 RegisterCdcdrFieldFlexio1_clk_podfEnumType = 0x3

	// RegisterCdcdrFieldFlexio1clkpodfEnumDivide_5 Divide by 5
	RegisterCdcdrFieldFlexio1clkpodfEnumDivide_5 RegisterCdcdrFieldFlexio1_clk_podfEnumType = 0x4

	// RegisterCdcdrFieldFlexio1clkpodfEnumDivide_6 Divide by 6
	RegisterCdcdrFieldFlexio1clkpodfEnumDivide_6 RegisterCdcdrFieldFlexio1_clk_podfEnumType = 0x5

	// RegisterCdcdrFieldFlexio1clkpodfEnumDivide_7 Divide by 7
	RegisterCdcdrFieldFlexio1clkpodfEnumDivide_7 RegisterCdcdrFieldFlexio1_clk_podfEnumType = 0x6

	// RegisterCdcdrFieldFlexio1clkpodfEnumDivide_8 Divide by 8
	RegisterCdcdrFieldFlexio1clkpodfEnumDivide_8 RegisterCdcdrFieldFlexio1_clk_podfEnumType = 0x7

	RegisterCdcdrFieldFlexio1clkpodfShift = 9
	RegisterCdcdrFieldFlexio1clkpodfMask  = 0xe00
)

// GetFlexio1clkpodf Divider for flexio1 clock podf. Divider should be updated when output clock is gated.
func (r *RegisterCdcdrType) GetFlexio1clkpodf() RegisterCdcdrFieldFlexio1_clk_podfEnumType {
	return RegisterCdcdrFieldFlexio1_clk_podfEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCdcdrFieldFlexio1clkpodfMask) >> RegisterCdcdrFieldFlexio1clkpodfShift)
}

// SetFlexio1clkpodf Divider for flexio1 clock podf. Divider should be updated when output clock is gated.
func (r *RegisterCdcdrType) SetFlexio1clkpodf(value RegisterCdcdrFieldFlexio1_clk_podfEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCdcdrFieldFlexio1clkpodfMask)|(uint32(value)<<RegisterCdcdrFieldFlexio1clkpodfShift))
}

type RegisterCdcdrFieldFlexio1_clk_predEnumType uint8

const (
	// RegisterCdcdrFieldFlexio1clkpredEnumDivide_1 Divide by 1
	RegisterCdcdrFieldFlexio1clkpredEnumDivide_1 RegisterCdcdrFieldFlexio1_clk_predEnumType = 0x0

	// RegisterCdcdrFieldFlexio1clkpredEnumDivide_2 Divide by 2
	RegisterCdcdrFieldFlexio1clkpredEnumDivide_2 RegisterCdcdrFieldFlexio1_clk_predEnumType = 0x1

	// RegisterCdcdrFieldFlexio1clkpredEnumDivide_3 Divide by 3
	RegisterCdcdrFieldFlexio1clkpredEnumDivide_3 RegisterCdcdrFieldFlexio1_clk_predEnumType = 0x2

	// RegisterCdcdrFieldFlexio1clkpredEnumDivide_4 Divide by 4
	RegisterCdcdrFieldFlexio1clkpredEnumDivide_4 RegisterCdcdrFieldFlexio1_clk_predEnumType = 0x3

	// RegisterCdcdrFieldFlexio1clkpredEnumDivide_5 Divide by 5
	RegisterCdcdrFieldFlexio1clkpredEnumDivide_5 RegisterCdcdrFieldFlexio1_clk_predEnumType = 0x4

	// RegisterCdcdrFieldFlexio1clkpredEnumDivide_6 Divide by 6
	RegisterCdcdrFieldFlexio1clkpredEnumDivide_6 RegisterCdcdrFieldFlexio1_clk_predEnumType = 0x5

	// RegisterCdcdrFieldFlexio1clkpredEnumDivide_7 Divide by 7
	RegisterCdcdrFieldFlexio1clkpredEnumDivide_7 RegisterCdcdrFieldFlexio1_clk_predEnumType = 0x6

	// RegisterCdcdrFieldFlexio1clkpredEnumDivide_8 Divide by 8
	RegisterCdcdrFieldFlexio1clkpredEnumDivide_8 RegisterCdcdrFieldFlexio1_clk_predEnumType = 0x7

	RegisterCdcdrFieldFlexio1clkpredShift = 12
	RegisterCdcdrFieldFlexio1clkpredMask  = 0x7000
)

// GetFlexio1clkpred Divider for flexio1 clock pred. Divider should be updated when output clock is gated.
func (r *RegisterCdcdrType) GetFlexio1clkpred() RegisterCdcdrFieldFlexio1_clk_predEnumType {
	return RegisterCdcdrFieldFlexio1_clk_predEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCdcdrFieldFlexio1clkpredMask) >> RegisterCdcdrFieldFlexio1clkpredShift)
}

// SetFlexio1clkpred Divider for flexio1 clock pred. Divider should be updated when output clock is gated.
func (r *RegisterCdcdrType) SetFlexio1clkpred(value RegisterCdcdrFieldFlexio1_clk_predEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCdcdrFieldFlexio1clkpredMask)|(uint32(value)<<RegisterCdcdrFieldFlexio1clkpredShift))
}

type RegisterCdcdrFieldSpdif0_clk_selEnumType uint8

const (
	// RegisterCdcdrFieldSpdif0clkselEnumSpdif0_clk_sel_0 derive clock from PLL4
	RegisterCdcdrFieldSpdif0clkselEnumSpdif0_clk_sel_0 RegisterCdcdrFieldSpdif0_clk_selEnumType = 0x0

	// RegisterCdcdrFieldSpdif0clkselEnumSpdif0_clk_sel_1 derive clock from PLL3 PFD2
	RegisterCdcdrFieldSpdif0clkselEnumSpdif0_clk_sel_1 RegisterCdcdrFieldSpdif0_clk_selEnumType = 0x1

	// RegisterCdcdrFieldSpdif0clkselEnumSpdif0_clk_sel_2 derive clock from PLL5
	RegisterCdcdrFieldSpdif0clkselEnumSpdif0_clk_sel_2 RegisterCdcdrFieldSpdif0_clk_selEnumType = 0x2

	// RegisterCdcdrFieldSpdif0clkselEnumSpdif0_clk_sel_3 derive clock from pll3_sw_clk
	RegisterCdcdrFieldSpdif0clkselEnumSpdif0_clk_sel_3 RegisterCdcdrFieldSpdif0_clk_selEnumType = 0x3

	RegisterCdcdrFieldSpdif0clkselShift = 20
	RegisterCdcdrFieldSpdif0clkselMask  = 0x300000
)

// GetSpdif0clksel Selector for spdif0 clock multiplexer
func (r *RegisterCdcdrType) GetSpdif0clksel() RegisterCdcdrFieldSpdif0_clk_selEnumType {
	return RegisterCdcdrFieldSpdif0_clk_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCdcdrFieldSpdif0clkselMask) >> RegisterCdcdrFieldSpdif0clkselShift)
}

// SetSpdif0clksel Selector for spdif0 clock multiplexer
func (r *RegisterCdcdrType) SetSpdif0clksel(value RegisterCdcdrFieldSpdif0_clk_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCdcdrFieldSpdif0clkselMask)|(uint32(value)<<RegisterCdcdrFieldSpdif0clkselShift))
}

type RegisterCdcdrFieldSpdif0_clk_podfEnumType uint8

const (
	// RegisterCdcdrFieldSpdif0clkpodfEnumDivide_1 Divide by 1
	RegisterCdcdrFieldSpdif0clkpodfEnumDivide_1 RegisterCdcdrFieldSpdif0_clk_podfEnumType = 0x0

	// RegisterCdcdrFieldSpdif0clkpodfEnumDivide_2 Divide by 2
	RegisterCdcdrFieldSpdif0clkpodfEnumDivide_2 RegisterCdcdrFieldSpdif0_clk_podfEnumType = 0x1

	// RegisterCdcdrFieldSpdif0clkpodfEnumDivide_3 Divide by 3
	RegisterCdcdrFieldSpdif0clkpodfEnumDivide_3 RegisterCdcdrFieldSpdif0_clk_podfEnumType = 0x2

	// RegisterCdcdrFieldSpdif0clkpodfEnumDivide_4 Divide by 4
	RegisterCdcdrFieldSpdif0clkpodfEnumDivide_4 RegisterCdcdrFieldSpdif0_clk_podfEnumType = 0x3

	// RegisterCdcdrFieldSpdif0clkpodfEnumDivide_5 Divide by 5
	RegisterCdcdrFieldSpdif0clkpodfEnumDivide_5 RegisterCdcdrFieldSpdif0_clk_podfEnumType = 0x4

	// RegisterCdcdrFieldSpdif0clkpodfEnumDivide_6 Divide by 6
	RegisterCdcdrFieldSpdif0clkpodfEnumDivide_6 RegisterCdcdrFieldSpdif0_clk_podfEnumType = 0x5

	// RegisterCdcdrFieldSpdif0clkpodfEnumDivide_7 Divide by 7
	RegisterCdcdrFieldSpdif0clkpodfEnumDivide_7 RegisterCdcdrFieldSpdif0_clk_podfEnumType = 0x6

	// RegisterCdcdrFieldSpdif0clkpodfEnumDivide_8 Divide by 8
	RegisterCdcdrFieldSpdif0clkpodfEnumDivide_8 RegisterCdcdrFieldSpdif0_clk_podfEnumType = 0x7

	RegisterCdcdrFieldSpdif0clkpodfShift = 22
	RegisterCdcdrFieldSpdif0clkpodfMask  = 0x1c00000
)

// GetSpdif0clkpodf Divider for spdif0 clock podf. Divider should be updated when output clock is gated.
func (r *RegisterCdcdrType) GetSpdif0clkpodf() RegisterCdcdrFieldSpdif0_clk_podfEnumType {
	return RegisterCdcdrFieldSpdif0_clk_podfEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCdcdrFieldSpdif0clkpodfMask) >> RegisterCdcdrFieldSpdif0clkpodfShift)
}

// SetSpdif0clkpodf Divider for spdif0 clock podf. Divider should be updated when output clock is gated.
func (r *RegisterCdcdrType) SetSpdif0clkpodf(value RegisterCdcdrFieldSpdif0_clk_podfEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCdcdrFieldSpdif0clkpodfMask)|(uint32(value)<<RegisterCdcdrFieldSpdif0clkpodfShift))
}

type RegisterCdcdrFieldSpdif0_clk_predEnumType uint8

const (
	// RegisterCdcdrFieldSpdif0clkpredEnumDivide_1 Divide by 1
	RegisterCdcdrFieldSpdif0clkpredEnumDivide_1 RegisterCdcdrFieldSpdif0_clk_predEnumType = 0x0

	// RegisterCdcdrFieldSpdif0clkpredEnumDivide_2 Divide by 2
	RegisterCdcdrFieldSpdif0clkpredEnumDivide_2 RegisterCdcdrFieldSpdif0_clk_predEnumType = 0x1

	// RegisterCdcdrFieldSpdif0clkpredEnumDivide_3 Divide by 3
	RegisterCdcdrFieldSpdif0clkpredEnumDivide_3 RegisterCdcdrFieldSpdif0_clk_predEnumType = 0x2

	// RegisterCdcdrFieldSpdif0clkpredEnumDivide_4 Divide by 4
	RegisterCdcdrFieldSpdif0clkpredEnumDivide_4 RegisterCdcdrFieldSpdif0_clk_predEnumType = 0x3

	// RegisterCdcdrFieldSpdif0clkpredEnumDivide_5 Divide by 5
	RegisterCdcdrFieldSpdif0clkpredEnumDivide_5 RegisterCdcdrFieldSpdif0_clk_predEnumType = 0x4

	// RegisterCdcdrFieldSpdif0clkpredEnumDivide_6 Divide by 6
	RegisterCdcdrFieldSpdif0clkpredEnumDivide_6 RegisterCdcdrFieldSpdif0_clk_predEnumType = 0x5

	// RegisterCdcdrFieldSpdif0clkpredEnumDivide_7 Divide by 7
	RegisterCdcdrFieldSpdif0clkpredEnumDivide_7 RegisterCdcdrFieldSpdif0_clk_predEnumType = 0x6

	// RegisterCdcdrFieldSpdif0clkpredEnumDivide_8 Divide by 8
	RegisterCdcdrFieldSpdif0clkpredEnumDivide_8 RegisterCdcdrFieldSpdif0_clk_predEnumType = 0x7

	RegisterCdcdrFieldSpdif0clkpredShift = 25
	RegisterCdcdrFieldSpdif0clkpredMask  = 0xe000000
)

// GetSpdif0clkpred Divider for spdif0 clock pred. Divider should be updated when output clock is gated.
func (r *RegisterCdcdrType) GetSpdif0clkpred() RegisterCdcdrFieldSpdif0_clk_predEnumType {
	return RegisterCdcdrFieldSpdif0_clk_predEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCdcdrFieldSpdif0clkpredMask) >> RegisterCdcdrFieldSpdif0clkpredShift)
}

// SetSpdif0clkpred Divider for spdif0 clock pred. Divider should be updated when output clock is gated.
func (r *RegisterCdcdrType) SetSpdif0clkpred(value RegisterCdcdrFieldSpdif0_clk_predEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCdcdrFieldSpdif0clkpredMask)|(uint32(value)<<RegisterCdcdrFieldSpdif0clkpredShift))
}

// RegisterCscdr2Type CCM Serial Clock Divider Register 2
type RegisterCscdr2Type uint32

func (r *RegisterCscdr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCscdr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCscdr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCscdr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCscdr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCscdr2FieldLcdif_predEnumType uint8

const (
	// RegisterCscdr2FieldLcdifpredEnumLcdif_pred_0 divide by 1
	RegisterCscdr2FieldLcdifpredEnumLcdif_pred_0 RegisterCscdr2FieldLcdif_predEnumType = 0x0

	// RegisterCscdr2FieldLcdifpredEnumLcdif_pred_1 divide by 2
	RegisterCscdr2FieldLcdifpredEnumLcdif_pred_1 RegisterCscdr2FieldLcdif_predEnumType = 0x1

	// RegisterCscdr2FieldLcdifpredEnumLcdif_pred_2 divide by 3
	RegisterCscdr2FieldLcdifpredEnumLcdif_pred_2 RegisterCscdr2FieldLcdif_predEnumType = 0x2

	// RegisterCscdr2FieldLcdifpredEnumLcdif_pred_3 divide by 4
	RegisterCscdr2FieldLcdifpredEnumLcdif_pred_3 RegisterCscdr2FieldLcdif_predEnumType = 0x3

	// RegisterCscdr2FieldLcdifpredEnumLcdif_pred_4 divide by 5
	RegisterCscdr2FieldLcdifpredEnumLcdif_pred_4 RegisterCscdr2FieldLcdif_predEnumType = 0x4

	// RegisterCscdr2FieldLcdifpredEnumLcdif_pred_5 divide by 6
	RegisterCscdr2FieldLcdifpredEnumLcdif_pred_5 RegisterCscdr2FieldLcdif_predEnumType = 0x5

	// RegisterCscdr2FieldLcdifpredEnumLcdif_pred_6 divide by 7
	RegisterCscdr2FieldLcdifpredEnumLcdif_pred_6 RegisterCscdr2FieldLcdif_predEnumType = 0x6

	// RegisterCscdr2FieldLcdifpredEnumLcdif_pred_7 divide by 8
	RegisterCscdr2FieldLcdifpredEnumLcdif_pred_7 RegisterCscdr2FieldLcdif_predEnumType = 0x7

	RegisterCscdr2FieldLcdifpredShift = 12
	RegisterCscdr2FieldLcdifpredMask  = 0x7000
)

// GetLcdifpred Pre-divider for lcdif clock. Divider should be updated when output clock is gated.
func (r *RegisterCscdr2Type) GetLcdifpred() RegisterCscdr2FieldLcdif_predEnumType {
	return RegisterCscdr2FieldLcdif_predEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCscdr2FieldLcdifpredMask) >> RegisterCscdr2FieldLcdifpredShift)
}

// SetLcdifpred Pre-divider for lcdif clock. Divider should be updated when output clock is gated.
func (r *RegisterCscdr2Type) SetLcdifpred(value RegisterCscdr2FieldLcdif_predEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCscdr2FieldLcdifpredMask)|(uint32(value)<<RegisterCscdr2FieldLcdifpredShift))
}

type RegisterCscdr2FieldLcdif_pre_clk_selEnumType uint8

const (
	// RegisterCscdr2FieldLcdifpreclkselEnumLcdif_pre_clk_sel_0 derive clock from PLL2
	RegisterCscdr2FieldLcdifpreclkselEnumLcdif_pre_clk_sel_0 RegisterCscdr2FieldLcdif_pre_clk_selEnumType = 0x0

	// RegisterCscdr2FieldLcdifpreclkselEnumLcdif_pre_clk_sel_1 derive clock from PLL3 PFD3
	RegisterCscdr2FieldLcdifpreclkselEnumLcdif_pre_clk_sel_1 RegisterCscdr2FieldLcdif_pre_clk_selEnumType = 0x1

	// RegisterCscdr2FieldLcdifpreclkselEnumLcdif_pre_clk_sel_2 derive clock from PLL5
	RegisterCscdr2FieldLcdifpreclkselEnumLcdif_pre_clk_sel_2 RegisterCscdr2FieldLcdif_pre_clk_selEnumType = 0x2

	// RegisterCscdr2FieldLcdifpreclkselEnumLcdif_pre_clk_sel_3 derive clock from PLL2 PFD0
	RegisterCscdr2FieldLcdifpreclkselEnumLcdif_pre_clk_sel_3 RegisterCscdr2FieldLcdif_pre_clk_selEnumType = 0x3

	// RegisterCscdr2FieldLcdifpreclkselEnumLcdif_pre_clk_sel_4 derive clock from PLL2 PFD1
	RegisterCscdr2FieldLcdifpreclkselEnumLcdif_pre_clk_sel_4 RegisterCscdr2FieldLcdif_pre_clk_selEnumType = 0x4

	// RegisterCscdr2FieldLcdifpreclkselEnumLcdif_pre_clk_sel_5 derive clock from PLL3 PFD1
	RegisterCscdr2FieldLcdifpreclkselEnumLcdif_pre_clk_sel_5 RegisterCscdr2FieldLcdif_pre_clk_selEnumType = 0x5

	RegisterCscdr2FieldLcdifpreclkselShift = 15
	RegisterCscdr2FieldLcdifpreclkselMask  = 0x38000
)

// GetLcdifpreclksel Selector for lcdif root clock pre-multiplexer
func (r *RegisterCscdr2Type) GetLcdifpreclksel() RegisterCscdr2FieldLcdif_pre_clk_selEnumType {
	return RegisterCscdr2FieldLcdif_pre_clk_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCscdr2FieldLcdifpreclkselMask) >> RegisterCscdr2FieldLcdifpreclkselShift)
}

// SetLcdifpreclksel Selector for lcdif root clock pre-multiplexer
func (r *RegisterCscdr2Type) SetLcdifpreclksel(value RegisterCscdr2FieldLcdif_pre_clk_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCscdr2FieldLcdifpreclkselMask)|(uint32(value)<<RegisterCscdr2FieldLcdifpreclkselShift))
}

type RegisterCscdr2FieldLpi2c_clk_selEnumType bool

const (
	// RegisterCscdr2FieldLpi2cclkselEnumLpi2c_clk_sel_0 derive clock from pll3_60m
	RegisterCscdr2FieldLpi2cclkselEnumLpi2c_clk_sel_0 RegisterCscdr2FieldLpi2c_clk_selEnumType = false

	// RegisterCscdr2FieldLpi2cclkselEnumLpi2c_clk_sel_1 derive clock from osc_clk
	RegisterCscdr2FieldLpi2cclkselEnumLpi2c_clk_sel_1 RegisterCscdr2FieldLpi2c_clk_selEnumType = true

	RegisterCscdr2FieldLpi2cclkselShift = 18
	RegisterCscdr2FieldLpi2cclkselMask  = 0x40000
)

// GetLpi2cclksel Selector for the LPI2C clock multiplexor
func (r *RegisterCscdr2Type) GetLpi2cclksel() RegisterCscdr2FieldLpi2c_clk_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCscdr2FieldLpi2cclkselMask) != 0
}

// SetLpi2cclksel Selector for the LPI2C clock multiplexor
func (r *RegisterCscdr2Type) SetLpi2cclksel(value RegisterCscdr2FieldLpi2c_clk_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCscdr2FieldLpi2cclkselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCscdr2FieldLpi2cclkselMask)
	}
}

type RegisterCscdr2FieldLpi2c_clk_podfEnumType uint8

const (
	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_1 Divide by 1
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_1 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x0

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_2 Divide by 2
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_2 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x1

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_3 Divide by 3
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_3 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x2

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_4 Divide by 4
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_4 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x3

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_5 Divide by 5
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_5 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x4

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_6 Divide by 6
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_6 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x5

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_7 Divide by 7
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_7 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x6

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_8 Divide by 8
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_8 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x7

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_9 Divide by 9
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_9 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x8

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_10 Divide by 10
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_10 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x9

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_11 Divide by 11
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_11 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0xa

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_12 Divide by 12
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_12 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0xb

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_13 Divide by 13
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_13 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0xc

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_14 Divide by 14
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_14 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0xd

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_15 Divide by 15
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_15 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0xe

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_16 Divide by 16
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_16 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0xf

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_17 Divide by 17
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_17 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x10

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_18 Divide by 18
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_18 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x11

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_19 Divide by 19
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_19 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x12

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_20 Divide by 20
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_20 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x13

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_21 Divide by 21
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_21 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x14

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_22 Divide by 22
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_22 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x15

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_23 Divide by 23
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_23 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x16

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_24 Divide by 24
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_24 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x17

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_25 Divide by 25
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_25 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x18

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_26 Divide by 26
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_26 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x19

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_27 Divide by 27
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_27 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x1a

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_28 Divide by 28
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_28 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x1b

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_29 Divide by 29
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_29 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x1c

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_30 Divide by 30
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_30 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x1d

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_31 Divide by 31
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_31 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x1e

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_32 Divide by 32
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_32 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x1f

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_33 Divide by 33
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_33 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x20

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_34 Divide by 34
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_34 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x21

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_35 Divide by 35
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_35 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x22

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_36 Divide by 36
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_36 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x23

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_37 Divide by 37
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_37 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x24

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_38 Divide by 38
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_38 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x25

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_39 Divide by 39
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_39 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x26

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_40 Divide by 40
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_40 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x27

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_41 Divide by 41
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_41 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x28

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_42 Divide by 42
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_42 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x29

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_43 Divide by 43
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_43 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x2a

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_44 Divide by 44
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_44 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x2b

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_45 Divide by 45
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_45 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x2c

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_46 Divide by 46
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_46 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x2d

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_47 Divide by 47
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_47 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x2e

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_48 Divide by 48
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_48 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x2f

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_49 Divide by 49
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_49 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x30

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_50 Divide by 50
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_50 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x31

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_51 Divide by 51
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_51 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x32

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_52 Divide by 52
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_52 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x33

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_53 Divide by 53
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_53 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x34

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_54 Divide by 54
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_54 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x35

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_55 Divide by 55
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_55 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x36

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_56 Divide by 56
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_56 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x37

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_57 Divide by 57
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_57 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x38

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_58 Divide by 58
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_58 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x39

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_59 Divide by 59
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_59 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x3a

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_60 Divide by 60
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_60 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x3b

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_61 Divide by 61
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_61 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x3c

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_62 Divide by 62
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_62 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x3d

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_63 Divide by 63
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_63 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x3e

	// RegisterCscdr2FieldLpi2cclkpodfEnumDivide_64 Divide by 64
	RegisterCscdr2FieldLpi2cclkpodfEnumDivide_64 RegisterCscdr2FieldLpi2c_clk_podfEnumType = 0x3f

	RegisterCscdr2FieldLpi2cclkpodfShift = 19
	RegisterCscdr2FieldLpi2cclkpodfMask  = 0x1f80000
)

// GetLpi2cclkpodf Divider for lpi2c clock podf. Divider should be updated when output clock is gated. The input clock to this divider should be lower than 300Mhz, the predivider can be used to achieve this.
func (r *RegisterCscdr2Type) GetLpi2cclkpodf() RegisterCscdr2FieldLpi2c_clk_podfEnumType {
	return RegisterCscdr2FieldLpi2c_clk_podfEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCscdr2FieldLpi2cclkpodfMask) >> RegisterCscdr2FieldLpi2cclkpodfShift)
}

// SetLpi2cclkpodf Divider for lpi2c clock podf. Divider should be updated when output clock is gated. The input clock to this divider should be lower than 300Mhz, the predivider can be used to achieve this.
func (r *RegisterCscdr2Type) SetLpi2cclkpodf(value RegisterCscdr2FieldLpi2c_clk_podfEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCscdr2FieldLpi2cclkpodfMask)|(uint32(value)<<RegisterCscdr2FieldLpi2cclkpodfShift))
}

// RegisterCscdr3Type CCM Serial Clock Divider Register 3
type RegisterCscdr3Type uint32

func (r *RegisterCscdr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCscdr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCscdr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCscdr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCscdr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCscdr3FieldCsi_clk_selEnumType uint8

const (
	// RegisterCscdr3FieldCsiclkselEnumCsi_clk_sel_0 derive clock from osc_clk (24M)
	RegisterCscdr3FieldCsiclkselEnumCsi_clk_sel_0 RegisterCscdr3FieldCsi_clk_selEnumType = 0x0

	// RegisterCscdr3FieldCsiclkselEnumCsi_clk_sel_1 derive clock from PLL2 PFD2
	RegisterCscdr3FieldCsiclkselEnumCsi_clk_sel_1 RegisterCscdr3FieldCsi_clk_selEnumType = 0x1

	// RegisterCscdr3FieldCsiclkselEnumCsi_clk_sel_2 derive clock from pll3_120M
	RegisterCscdr3FieldCsiclkselEnumCsi_clk_sel_2 RegisterCscdr3FieldCsi_clk_selEnumType = 0x2

	// RegisterCscdr3FieldCsiclkselEnumCsi_clk_sel_3 derive clock from PLL3 PFD1
	RegisterCscdr3FieldCsiclkselEnumCsi_clk_sel_3 RegisterCscdr3FieldCsi_clk_selEnumType = 0x3

	RegisterCscdr3FieldCsiclkselShift = 9
	RegisterCscdr3FieldCsiclkselMask  = 0x600
)

// GetCsiclksel Selector for csi_mclk multiplexer
func (r *RegisterCscdr3Type) GetCsiclksel() RegisterCscdr3FieldCsi_clk_selEnumType {
	return RegisterCscdr3FieldCsi_clk_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCscdr3FieldCsiclkselMask) >> RegisterCscdr3FieldCsiclkselShift)
}

// SetCsiclksel Selector for csi_mclk multiplexer
func (r *RegisterCscdr3Type) SetCsiclksel(value RegisterCscdr3FieldCsi_clk_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCscdr3FieldCsiclkselMask)|(uint32(value)<<RegisterCscdr3FieldCsiclkselShift))
}

type RegisterCscdr3FieldCsi_podfEnumType uint8

const (
	// RegisterCscdr3FieldCsipodfEnumCsi_podf_0 divide by 1
	RegisterCscdr3FieldCsipodfEnumCsi_podf_0 RegisterCscdr3FieldCsi_podfEnumType = 0x0

	// RegisterCscdr3FieldCsipodfEnumCsi_podf_1 divide by 2
	RegisterCscdr3FieldCsipodfEnumCsi_podf_1 RegisterCscdr3FieldCsi_podfEnumType = 0x1

	// RegisterCscdr3FieldCsipodfEnumCsi_podf_2 divide by 3
	RegisterCscdr3FieldCsipodfEnumCsi_podf_2 RegisterCscdr3FieldCsi_podfEnumType = 0x2

	// RegisterCscdr3FieldCsipodfEnumCsi_podf_3 divide by 4
	RegisterCscdr3FieldCsipodfEnumCsi_podf_3 RegisterCscdr3FieldCsi_podfEnumType = 0x3

	// RegisterCscdr3FieldCsipodfEnumCsi_podf_4 divide by 5
	RegisterCscdr3FieldCsipodfEnumCsi_podf_4 RegisterCscdr3FieldCsi_podfEnumType = 0x4

	// RegisterCscdr3FieldCsipodfEnumCsi_podf_5 divide by 6
	RegisterCscdr3FieldCsipodfEnumCsi_podf_5 RegisterCscdr3FieldCsi_podfEnumType = 0x5

	// RegisterCscdr3FieldCsipodfEnumCsi_podf_6 divide by 7
	RegisterCscdr3FieldCsipodfEnumCsi_podf_6 RegisterCscdr3FieldCsi_podfEnumType = 0x6

	// RegisterCscdr3FieldCsipodfEnumCsi_podf_7 divide by 8
	RegisterCscdr3FieldCsipodfEnumCsi_podf_7 RegisterCscdr3FieldCsi_podfEnumType = 0x7

	RegisterCscdr3FieldCsipodfShift = 11
	RegisterCscdr3FieldCsipodfMask  = 0x3800
)

// GetCsipodf Post divider for csi_mclk. Divider should be updated when output clock is gated.
func (r *RegisterCscdr3Type) GetCsipodf() RegisterCscdr3FieldCsi_podfEnumType {
	return RegisterCscdr3FieldCsi_podfEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCscdr3FieldCsipodfMask) >> RegisterCscdr3FieldCsipodfShift)
}

// SetCsipodf Post divider for csi_mclk. Divider should be updated when output clock is gated.
func (r *RegisterCscdr3Type) SetCsipodf(value RegisterCscdr3FieldCsi_podfEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCscdr3FieldCsipodfMask)|(uint32(value)<<RegisterCscdr3FieldCsipodfShift))
}

// RegisterCdhiprType CCM Divider Handshake In-Process Register
type RegisterCdhiprType uint32

func (r *RegisterCdhiprType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCdhiprType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCdhiprType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCdhiprType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCdhiprType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCdhiprFieldSemc_podf_busyEnumType bool

const (
	// RegisterCdhiprFieldSemcpodfbusyEnumSemc_podf_busy_0 divider is not busy and its value represents the actual division.
	RegisterCdhiprFieldSemcpodfbusyEnumSemc_podf_busy_0 RegisterCdhiprFieldSemc_podf_busyEnumType = false

	// RegisterCdhiprFieldSemcpodfbusyEnumSemc_podf_busy_1 divider is busy with handshake process with module. The value read in the divider represents the previous value of the division factor, and after the handshake the written value of the semc_podf will be applied.
	RegisterCdhiprFieldSemcpodfbusyEnumSemc_podf_busy_1 RegisterCdhiprFieldSemc_podf_busyEnumType = true

	RegisterCdhiprFieldSemcpodfbusyShift = 0
	RegisterCdhiprFieldSemcpodfbusyMask  = 0x1
)

// GetSemcpodfbusy Busy indicator for semc_podf.
func (r *RegisterCdhiprType) GetSemcpodfbusy() RegisterCdhiprFieldSemc_podf_busyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCdhiprFieldSemcpodfbusyMask) != 0
}

type RegisterCdhiprFieldAhb_podf_busyEnumType bool

const (
	// RegisterCdhiprFieldAhbpodfbusyEnumAhb_podf_busy_0 divider is not busy and its value represents the actual division.
	RegisterCdhiprFieldAhbpodfbusyEnumAhb_podf_busy_0 RegisterCdhiprFieldAhb_podf_busyEnumType = false

	// RegisterCdhiprFieldAhbpodfbusyEnumAhb_podf_busy_1 divider is busy with handshake process with module. The value read in the divider represents the previous value of the division factor, and after the handshake the written value of the ahb_podf will be applied.
	RegisterCdhiprFieldAhbpodfbusyEnumAhb_podf_busy_1 RegisterCdhiprFieldAhb_podf_busyEnumType = true

	RegisterCdhiprFieldAhbpodfbusyShift = 1
	RegisterCdhiprFieldAhbpodfbusyMask  = 0x2
)

// GetAhbpodfbusy Busy indicator for ahb_podf.
func (r *RegisterCdhiprType) GetAhbpodfbusy() RegisterCdhiprFieldAhb_podf_busyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCdhiprFieldAhbpodfbusyMask) != 0
}

type RegisterCdhiprFieldPeriph2_clk_sel_busyEnumType bool

const (
	// RegisterCdhiprFieldPeriph2clkselbusyEnumPeriph2_clk_sel_busy_0 mux is not busy and its value represents the actual division.
	RegisterCdhiprFieldPeriph2clkselbusyEnumPeriph2_clk_sel_busy_0 RegisterCdhiprFieldPeriph2_clk_sel_busyEnumType = false

	// RegisterCdhiprFieldPeriph2clkselbusyEnumPeriph2_clk_sel_busy_1 mux is busy with handshake process with module. The value read in the periph2_clk_sel represents the previous value of select, and after the handshake periph2_clk_sel value will be applied.
	RegisterCdhiprFieldPeriph2clkselbusyEnumPeriph2_clk_sel_busy_1 RegisterCdhiprFieldPeriph2_clk_sel_busyEnumType = true

	RegisterCdhiprFieldPeriph2clkselbusyShift = 3
	RegisterCdhiprFieldPeriph2clkselbusyMask  = 0x8
)

// GetPeriph2clkselbusy Busy indicator for periph2_clk_sel mux control.
func (r *RegisterCdhiprType) GetPeriph2clkselbusy() RegisterCdhiprFieldPeriph2_clk_sel_busyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCdhiprFieldPeriph2clkselbusyMask) != 0
}

type RegisterCdhiprFieldPeriph_clk_sel_busyEnumType bool

const (
	// RegisterCdhiprFieldPeriphclkselbusyEnumPeriph_clk_sel_busy_0 mux is not busy and its value represents the actual division.
	RegisterCdhiprFieldPeriphclkselbusyEnumPeriph_clk_sel_busy_0 RegisterCdhiprFieldPeriph_clk_sel_busyEnumType = false

	// RegisterCdhiprFieldPeriphclkselbusyEnumPeriph_clk_sel_busy_1 mux is busy with handshake process with module. The value read in the periph_clk_sel represents the previous value of select, and after the handshake periph_clk_sel value will be applied.
	RegisterCdhiprFieldPeriphclkselbusyEnumPeriph_clk_sel_busy_1 RegisterCdhiprFieldPeriph_clk_sel_busyEnumType = true

	RegisterCdhiprFieldPeriphclkselbusyShift = 5
	RegisterCdhiprFieldPeriphclkselbusyMask  = 0x20
)

// GetPeriphclkselbusy Busy indicator for periph_clk_sel mux control.
func (r *RegisterCdhiprType) GetPeriphclkselbusy() RegisterCdhiprFieldPeriph_clk_sel_busyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCdhiprFieldPeriphclkselbusyMask) != 0
}

type RegisterCdhiprFieldArm_podf_busyEnumType bool

const (
	// RegisterCdhiprFieldArmpodfbusyEnumArm_podf_busy_0 divider is not busy and its value represents the actual division.
	RegisterCdhiprFieldArmpodfbusyEnumArm_podf_busy_0 RegisterCdhiprFieldArm_podf_busyEnumType = false

	// RegisterCdhiprFieldArmpodfbusyEnumArm_podf_busy_1 divider is busy with handshake process with module. The value read in the divider represents the previous value of the division factor, and after the handshake the written value of the arm_podf will be applied.
	RegisterCdhiprFieldArmpodfbusyEnumArm_podf_busy_1 RegisterCdhiprFieldArm_podf_busyEnumType = true

	RegisterCdhiprFieldArmpodfbusyShift = 16
	RegisterCdhiprFieldArmpodfbusyMask  = 0x10000
)

// GetArmpodfbusy Busy indicator for arm_podf.
func (r *RegisterCdhiprType) GetArmpodfbusy() RegisterCdhiprFieldArm_podf_busyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCdhiprFieldArmpodfbusyMask) != 0
}

// RegisterClpcrType CCM Low Power Control Register
type RegisterClpcrType uint32

func (r *RegisterClpcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClpcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClpcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClpcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClpcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterClpcrFieldLpmEnumType uint8

const (
	// RegisterClpcrFieldLpmEnumLpm_0 Remain in run mode
	RegisterClpcrFieldLpmEnumLpm_0 RegisterClpcrFieldLpmEnumType = 0x0

	// RegisterClpcrFieldLpmEnumLpm_1 Transfer to wait mode
	RegisterClpcrFieldLpmEnumLpm_1 RegisterClpcrFieldLpmEnumType = 0x1

	// RegisterClpcrFieldLpmEnumLpm_2 Transfer to stop mode
	RegisterClpcrFieldLpmEnumLpm_2 RegisterClpcrFieldLpmEnumType = 0x2

	RegisterClpcrFieldLpmShift = 0
	RegisterClpcrFieldLpmMask  = 0x3
)

// GetLpm Setting the low power mode that system will enter on next assertion of dsm_request signal.
func (r *RegisterClpcrType) GetLpm() RegisterClpcrFieldLpmEnumType {
	return RegisterClpcrFieldLpmEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterClpcrFieldLpmMask) >> RegisterClpcrFieldLpmShift)
}

// SetLpm Setting the low power mode that system will enter on next assertion of dsm_request signal.
func (r *RegisterClpcrType) SetLpm(value RegisterClpcrFieldLpmEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClpcrFieldLpmMask)|(uint32(value)<<RegisterClpcrFieldLpmShift))
}

type RegisterClpcrFieldArm_clk_dis_on_lpmEnumType bool

const (
	// RegisterClpcrFieldArmclkdisonlpmEnumArm_clk_dis_on_lpm_0 ARM clock enabled on wait mode.
	RegisterClpcrFieldArmclkdisonlpmEnumArm_clk_dis_on_lpm_0 RegisterClpcrFieldArm_clk_dis_on_lpmEnumType = false

	// RegisterClpcrFieldArmclkdisonlpmEnumArm_clk_dis_on_lpm_1 ARM clock disabled on wait mode. .
	RegisterClpcrFieldArmclkdisonlpmEnumArm_clk_dis_on_lpm_1 RegisterClpcrFieldArm_clk_dis_on_lpmEnumType = true

	RegisterClpcrFieldArmclkdisonlpmShift = 5
	RegisterClpcrFieldArmclkdisonlpmMask  = 0x20
)

// GetArmclkdisonlpm Define if ARM clocks (arm_clk, soc_mxclk, soc_pclk, soc_dbg_pclk, vl_wrck) will be disabled on wait mode
func (r *RegisterClpcrType) GetArmclkdisonlpm() RegisterClpcrFieldArm_clk_dis_on_lpmEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClpcrFieldArmclkdisonlpmMask) != 0
}

// SetArmclkdisonlpm Define if ARM clocks (arm_clk, soc_mxclk, soc_pclk, soc_dbg_pclk, vl_wrck) will be disabled on wait mode
func (r *RegisterClpcrType) SetArmclkdisonlpm(value RegisterClpcrFieldArm_clk_dis_on_lpmEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClpcrFieldArmclkdisonlpmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClpcrFieldArmclkdisonlpmMask)
	}
}

type RegisterClpcrFieldSbyosEnumType bool

const (
	// RegisterClpcrFieldSbyosEnumSbyos_0 On-chip oscillator will not be powered down, after next entrance to STOP mode. (CCM_REF_EN_B will remain asserted - '0' and cosc_pwrdown will remain de asserted - '0')
	RegisterClpcrFieldSbyosEnumSbyos_0 RegisterClpcrFieldSbyosEnumType = false

	// RegisterClpcrFieldSbyosEnumSbyos_1 On-chip oscillator will be powered down, after next entrance to STOP mode. (CCM_REF_EN_B will be deasserted - '1' and cosc_pwrdown will be asserted - '1'). When returning from STOP mode, external oscillator will be enabled again, on-chip oscillator will return to oscillator mode, and after oscnt count, CCM will continue with the exit from the STOP mode process.
	RegisterClpcrFieldSbyosEnumSbyos_1 RegisterClpcrFieldSbyosEnumType = true

	RegisterClpcrFieldSbyosShift = 6
	RegisterClpcrFieldSbyosMask  = 0x40
)

// GetSbyos Standby clock oscillator bit
func (r *RegisterClpcrType) GetSbyos() RegisterClpcrFieldSbyosEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClpcrFieldSbyosMask) != 0
}

// SetSbyos Standby clock oscillator bit
func (r *RegisterClpcrType) SetSbyos(value RegisterClpcrFieldSbyosEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClpcrFieldSbyosMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClpcrFieldSbyosMask)
	}
}

type RegisterClpcrFieldDis_ref_oscEnumType bool

const (
	// RegisterClpcrFieldDisrefoscEnumDis_ref_osc_0 external high frequency oscillator will be enabled, i.e. CCM_REF_EN_B = '0'.
	RegisterClpcrFieldDisrefoscEnumDis_ref_osc_0 RegisterClpcrFieldDis_ref_oscEnumType = false

	// RegisterClpcrFieldDisrefoscEnumDis_ref_osc_1 external high frequency oscillator will be disabled, i.e. CCM_REF_EN_B = '1'
	RegisterClpcrFieldDisrefoscEnumDis_ref_osc_1 RegisterClpcrFieldDis_ref_oscEnumType = true

	RegisterClpcrFieldDisrefoscShift = 7
	RegisterClpcrFieldDisrefoscMask  = 0x80
)

// GetDisrefosc dis_ref_osc - in run mode, software can manually control closing of external reference oscillator clock, i
func (r *RegisterClpcrType) GetDisrefosc() RegisterClpcrFieldDis_ref_oscEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClpcrFieldDisrefoscMask) != 0
}

// SetDisrefosc dis_ref_osc - in run mode, software can manually control closing of external reference oscillator clock, i
func (r *RegisterClpcrType) SetDisrefosc(value RegisterClpcrFieldDis_ref_oscEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClpcrFieldDisrefoscMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClpcrFieldDisrefoscMask)
	}
}

type RegisterClpcrFieldVstbyEnumType bool

const (
	// RegisterClpcrFieldVstbyEnumVstby_0 Voltage will not be changed to standby voltage after next entrance to STOP mode. ( PMIC_STBY_REQ will remain negated - '0')
	RegisterClpcrFieldVstbyEnumVstby_0 RegisterClpcrFieldVstbyEnumType = false

	// RegisterClpcrFieldVstbyEnumVstby_1 Voltage will be requested to change to standby voltage after next entrance to stop mode. ( PMIC_STBY_REQ will be asserted - '1').
	RegisterClpcrFieldVstbyEnumVstby_1 RegisterClpcrFieldVstbyEnumType = true

	RegisterClpcrFieldVstbyShift = 8
	RegisterClpcrFieldVstbyMask  = 0x100
)

// GetVstby Voltage standby request bit
func (r *RegisterClpcrType) GetVstby() RegisterClpcrFieldVstbyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClpcrFieldVstbyMask) != 0
}

// SetVstby Voltage standby request bit
func (r *RegisterClpcrType) SetVstby(value RegisterClpcrFieldVstbyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClpcrFieldVstbyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClpcrFieldVstbyMask)
	}
}

type RegisterClpcrFieldStby_countEnumType uint8

const (
	// RegisterClpcrFieldStbycountEnumStby_count_0 CCM will wait (1*pmic_delay_scaler)+1 ckil clock cycles
	RegisterClpcrFieldStbycountEnumStby_count_0 RegisterClpcrFieldStby_countEnumType = 0x0

	// RegisterClpcrFieldStbycountEnumStby_count_1 CCM will wait (3*pmic_delay_scaler)+1 ckil clock cycles
	RegisterClpcrFieldStbycountEnumStby_count_1 RegisterClpcrFieldStby_countEnumType = 0x1

	// RegisterClpcrFieldStbycountEnumStby_count_2 CCM will wait (7*pmic_delay_scaler)+1 ckil clock cycles
	RegisterClpcrFieldStbycountEnumStby_count_2 RegisterClpcrFieldStby_countEnumType = 0x2

	// RegisterClpcrFieldStbycountEnumStby_count_3 CCM will wait (15*pmic_delay_scaler)+1 ckil clock cycles
	RegisterClpcrFieldStbycountEnumStby_count_3 RegisterClpcrFieldStby_countEnumType = 0x3

	RegisterClpcrFieldStbycountShift = 9
	RegisterClpcrFieldStbycountMask  = 0x600
)

// GetStbycount Standby counter definition
func (r *RegisterClpcrType) GetStbycount() RegisterClpcrFieldStby_countEnumType {
	return RegisterClpcrFieldStby_countEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterClpcrFieldStbycountMask) >> RegisterClpcrFieldStbycountShift)
}

// SetStbycount Standby counter definition
func (r *RegisterClpcrType) SetStbycount(value RegisterClpcrFieldStby_countEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClpcrFieldStbycountMask)|(uint32(value)<<RegisterClpcrFieldStbycountShift))
}

type RegisterClpcrFieldCosc_pwrdownEnumType bool

const (
	// RegisterClpcrFieldCoscpwrdownEnumCosc_pwrdown_0 On chip oscillator will not be powered down, i.e. cosc_pwrdown = '0'.
	RegisterClpcrFieldCoscpwrdownEnumCosc_pwrdown_0 RegisterClpcrFieldCosc_pwrdownEnumType = false

	// RegisterClpcrFieldCoscpwrdownEnumCosc_pwrdown_1 On chip oscillator will be powered down, i.e. cosc_pwrdown = '1'.
	RegisterClpcrFieldCoscpwrdownEnumCosc_pwrdown_1 RegisterClpcrFieldCosc_pwrdownEnumType = true

	RegisterClpcrFieldCoscpwrdownShift = 11
	RegisterClpcrFieldCoscpwrdownMask  = 0x800
)

// GetCoscpwrdown In run mode, software can manually control powering down of on chip oscillator, i
func (r *RegisterClpcrType) GetCoscpwrdown() RegisterClpcrFieldCosc_pwrdownEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClpcrFieldCoscpwrdownMask) != 0
}

// SetCoscpwrdown In run mode, software can manually control powering down of on chip oscillator, i
func (r *RegisterClpcrType) SetCoscpwrdown(value RegisterClpcrFieldCosc_pwrdownEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClpcrFieldCoscpwrdownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClpcrFieldCoscpwrdownMask)
	}
}

const (
	RegisterClpcrFieldBypasslpmhs1Shift = 19
	RegisterClpcrFieldBypasslpmhs1Mask  = 0x80000
)

// GetBypasslpmhs1 Bypass low power mode handshake. This bit should always be set to 1'b1 by software.
func (r *RegisterClpcrType) GetBypasslpmhs1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClpcrFieldBypasslpmhs1Mask) != 0
}

// SetBypasslpmhs1 Bypass low power mode handshake. This bit should always be set to 1'b1 by software.
func (r *RegisterClpcrType) SetBypasslpmhs1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClpcrFieldBypasslpmhs1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClpcrFieldBypasslpmhs1Mask)
	}
}

const (
	RegisterClpcrFieldBypasslpmhs0Shift = 21
	RegisterClpcrFieldBypasslpmhs0Mask  = 0x200000
)

// GetBypasslpmhs0 Bypass low power mode handshake. This bit should always be set to 1'b1 by software.
func (r *RegisterClpcrType) GetBypasslpmhs0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClpcrFieldBypasslpmhs0Mask) != 0
}

// SetBypasslpmhs0 Bypass low power mode handshake. This bit should always be set to 1'b1 by software.
func (r *RegisterClpcrType) SetBypasslpmhs0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClpcrFieldBypasslpmhs0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClpcrFieldBypasslpmhs0Mask)
	}
}

type RegisterClpcrFieldMask_core0_wfiEnumType bool

const (
	// RegisterClpcrFieldMaskcore0wfiEnumMask_core0_wfi_0 WFI of core0 is not masked
	RegisterClpcrFieldMaskcore0wfiEnumMask_core0_wfi_0 RegisterClpcrFieldMask_core0_wfiEnumType = false

	// RegisterClpcrFieldMaskcore0wfiEnumMask_core0_wfi_1 WFI of core0 is masked
	RegisterClpcrFieldMaskcore0wfiEnumMask_core0_wfi_1 RegisterClpcrFieldMask_core0_wfiEnumType = true

	RegisterClpcrFieldMaskcore0wfiShift = 22
	RegisterClpcrFieldMaskcore0wfiMask  = 0x400000
)

// GetMaskcore0wfi Mask WFI of core0 for entering low power mode Assertion of all bits[27:22] will generate low power mode request
func (r *RegisterClpcrType) GetMaskcore0wfi() RegisterClpcrFieldMask_core0_wfiEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClpcrFieldMaskcore0wfiMask) != 0
}

// SetMaskcore0wfi Mask WFI of core0 for entering low power mode Assertion of all bits[27:22] will generate low power mode request
func (r *RegisterClpcrType) SetMaskcore0wfi(value RegisterClpcrFieldMask_core0_wfiEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClpcrFieldMaskcore0wfiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClpcrFieldMaskcore0wfiMask)
	}
}

type RegisterClpcrFieldMask_scu_idleEnumType bool

const (
	// RegisterClpcrFieldMaskscuidleEnumMask_scu_idle_0 SCU IDLE is not masked
	RegisterClpcrFieldMaskscuidleEnumMask_scu_idle_0 RegisterClpcrFieldMask_scu_idleEnumType = false

	// RegisterClpcrFieldMaskscuidleEnumMask_scu_idle_1 SCU IDLE is masked
	RegisterClpcrFieldMaskscuidleEnumMask_scu_idle_1 RegisterClpcrFieldMask_scu_idleEnumType = true

	RegisterClpcrFieldMaskscuidleShift = 26
	RegisterClpcrFieldMaskscuidleMask  = 0x4000000
)

// GetMaskscuidle Mask SCU IDLE for entering low power mode Assertion of all bits[27:22] will generate low power mode request
func (r *RegisterClpcrType) GetMaskscuidle() RegisterClpcrFieldMask_scu_idleEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClpcrFieldMaskscuidleMask) != 0
}

// SetMaskscuidle Mask SCU IDLE for entering low power mode Assertion of all bits[27:22] will generate low power mode request
func (r *RegisterClpcrType) SetMaskscuidle(value RegisterClpcrFieldMask_scu_idleEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClpcrFieldMaskscuidleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClpcrFieldMaskscuidleMask)
	}
}

type RegisterClpcrFieldMask_l2cc_idleEnumType bool

const (
	// RegisterClpcrFieldMaskl2ccidleEnumMask_l2cc_idle_0 L2CC IDLE is not masked
	RegisterClpcrFieldMaskl2ccidleEnumMask_l2cc_idle_0 RegisterClpcrFieldMask_l2cc_idleEnumType = false

	// RegisterClpcrFieldMaskl2ccidleEnumMask_l2cc_idle_1 L2CC IDLE is masked
	RegisterClpcrFieldMaskl2ccidleEnumMask_l2cc_idle_1 RegisterClpcrFieldMask_l2cc_idleEnumType = true

	RegisterClpcrFieldMaskl2ccidleShift = 27
	RegisterClpcrFieldMaskl2ccidleMask  = 0x8000000
)

// GetMaskl2ccidle Mask L2CC IDLE for entering low power mode
func (r *RegisterClpcrType) GetMaskl2ccidle() RegisterClpcrFieldMask_l2cc_idleEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClpcrFieldMaskl2ccidleMask) != 0
}

// SetMaskl2ccidle Mask L2CC IDLE for entering low power mode
func (r *RegisterClpcrType) SetMaskl2ccidle(value RegisterClpcrFieldMask_l2cc_idleEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClpcrFieldMaskl2ccidleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClpcrFieldMaskl2ccidleMask)
	}
}

// RegisterCisrType CCM Interrupt Status Register
type RegisterCisrType uint32

func (r *RegisterCisrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCisrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCisrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCisrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterCisrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCisrFieldLrf_pllEnumType bool

const (
	// RegisterCisrFieldLrfpllEnumLrf_pll_0 interrupt is not generated due to lock ready of all enabled and not bypaseed PLLs
	RegisterCisrFieldLrfpllEnumLrf_pll_0 RegisterCisrFieldLrf_pllEnumType = false

	// RegisterCisrFieldLrfpllEnumLrf_pll_1 interrupt generated due to lock ready of all enabled and not bypaseed PLLs
	RegisterCisrFieldLrfpllEnumLrf_pll_1 RegisterCisrFieldLrf_pllEnumType = true

	RegisterCisrFieldLrfpllShift = 0
	RegisterCisrFieldLrfpllMask  = 0x1
)

// GetLrfpll CCM interrupt request 2 generated due to lock of all enabled and not bypaseed PLLs
func (r *RegisterCisrType) GetLrfpll() RegisterCisrFieldLrf_pllEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCisrFieldLrfpllMask) != 0
}

// ClearLrfpll CCM interrupt request 2 generated due to lock of all enabled and not bypaseed PLLs
//
// ClearLrfpll clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCisrType) ClearLrfpll() {
	volatile.StoreUint32((*uint32)(r), RegisterCisrFieldLrfpllMask)
}

type RegisterCisrFieldCosc_readyEnumType bool

const (
	// RegisterCisrFieldCoscreadyEnumCosc_ready_0 interrupt is not generated due to on board oscillator ready
	RegisterCisrFieldCoscreadyEnumCosc_ready_0 RegisterCisrFieldCosc_readyEnumType = false

	// RegisterCisrFieldCoscreadyEnumCosc_ready_1 interrupt generated due to on board oscillator ready
	RegisterCisrFieldCoscreadyEnumCosc_ready_1 RegisterCisrFieldCosc_readyEnumType = true

	RegisterCisrFieldCoscreadyShift = 6
	RegisterCisrFieldCoscreadyMask  = 0x40
)

// GetCoscready CCM interrupt request 2 generated due to on board oscillator ready, i
func (r *RegisterCisrType) GetCoscready() RegisterCisrFieldCosc_readyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCisrFieldCoscreadyMask) != 0
}

// ClearCoscready CCM interrupt request 2 generated due to on board oscillator ready, i
//
// ClearCoscready clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCisrType) ClearCoscready() {
	volatile.StoreUint32((*uint32)(r), RegisterCisrFieldCoscreadyMask)
}

type RegisterCisrFieldSemc_podf_loadedEnumType bool

const (
	// RegisterCisrFieldSemcpodfloadedEnumSemc_podf_loaded_0 interrupt is not generated due to frequency change of semc_podf
	RegisterCisrFieldSemcpodfloadedEnumSemc_podf_loaded_0 RegisterCisrFieldSemc_podf_loadedEnumType = false

	// RegisterCisrFieldSemcpodfloadedEnumSemc_podf_loaded_1 interrupt generated due to frequency change of semc_podf
	RegisterCisrFieldSemcpodfloadedEnumSemc_podf_loaded_1 RegisterCisrFieldSemc_podf_loadedEnumType = true

	RegisterCisrFieldSemcpodfloadedShift = 17
	RegisterCisrFieldSemcpodfloadedMask  = 0x20000
)

// GetSemcpodfloaded CCM interrupt request 1 generated due to frequency change of semc_podf
func (r *RegisterCisrType) GetSemcpodfloaded() RegisterCisrFieldSemc_podf_loadedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCisrFieldSemcpodfloadedMask) != 0
}

// ClearSemcpodfloaded CCM interrupt request 1 generated due to frequency change of semc_podf
//
// ClearSemcpodfloaded clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCisrType) ClearSemcpodfloaded() {
	volatile.StoreUint32((*uint32)(r), RegisterCisrFieldSemcpodfloadedMask)
}

type RegisterCisrFieldPeriph2_clk_sel_loadedEnumType bool

const (
	// RegisterCisrFieldPeriph2clkselloadedEnumPeriph2_clk_sel_loaded_0 interrupt is not generated due to frequency change of periph2_clk_sel
	RegisterCisrFieldPeriph2clkselloadedEnumPeriph2_clk_sel_loaded_0 RegisterCisrFieldPeriph2_clk_sel_loadedEnumType = false

	// RegisterCisrFieldPeriph2clkselloadedEnumPeriph2_clk_sel_loaded_1 interrupt generated due to frequency change of periph2_clk_sel
	RegisterCisrFieldPeriph2clkselloadedEnumPeriph2_clk_sel_loaded_1 RegisterCisrFieldPeriph2_clk_sel_loadedEnumType = true

	RegisterCisrFieldPeriph2clkselloadedShift = 19
	RegisterCisrFieldPeriph2clkselloadedMask  = 0x80000
)

// GetPeriph2clkselloaded CCM interrupt request 1 generated due to frequency change of periph2_clk_sel
func (r *RegisterCisrType) GetPeriph2clkselloaded() RegisterCisrFieldPeriph2_clk_sel_loadedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCisrFieldPeriph2clkselloadedMask) != 0
}

// ClearPeriph2clkselloaded CCM interrupt request 1 generated due to frequency change of periph2_clk_sel
//
// ClearPeriph2clkselloaded clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCisrType) ClearPeriph2clkselloaded() {
	volatile.StoreUint32((*uint32)(r), RegisterCisrFieldPeriph2clkselloadedMask)
}

type RegisterCisrFieldAhb_podf_loadedEnumType bool

const (
	// RegisterCisrFieldAhbpodfloadedEnumAhb_podf_loaded_0 interrupt is not generated due to frequency change of ahb_podf
	RegisterCisrFieldAhbpodfloadedEnumAhb_podf_loaded_0 RegisterCisrFieldAhb_podf_loadedEnumType = false

	// RegisterCisrFieldAhbpodfloadedEnumAhb_podf_loaded_1 interrupt generated due to frequency change of ahb_podf
	RegisterCisrFieldAhbpodfloadedEnumAhb_podf_loaded_1 RegisterCisrFieldAhb_podf_loadedEnumType = true

	RegisterCisrFieldAhbpodfloadedShift = 20
	RegisterCisrFieldAhbpodfloadedMask  = 0x100000
)

// GetAhbpodfloaded CCM interrupt request 1 generated due to frequency change of ahb_podf
func (r *RegisterCisrType) GetAhbpodfloaded() RegisterCisrFieldAhb_podf_loadedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCisrFieldAhbpodfloadedMask) != 0
}

// ClearAhbpodfloaded CCM interrupt request 1 generated due to frequency change of ahb_podf
//
// ClearAhbpodfloaded clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCisrType) ClearAhbpodfloaded() {
	volatile.StoreUint32((*uint32)(r), RegisterCisrFieldAhbpodfloadedMask)
}

type RegisterCisrFieldPeriph_clk_sel_loadedEnumType bool

const (
	// RegisterCisrFieldPeriphclkselloadedEnumPeriph_clk_sel_loaded_0 interrupt is not generated due to update of periph_clk_sel.
	RegisterCisrFieldPeriphclkselloadedEnumPeriph_clk_sel_loaded_0 RegisterCisrFieldPeriph_clk_sel_loadedEnumType = false

	// RegisterCisrFieldPeriphclkselloadedEnumPeriph_clk_sel_loaded_1 interrupt generated due to update of periph_clk_sel.
	RegisterCisrFieldPeriphclkselloadedEnumPeriph_clk_sel_loaded_1 RegisterCisrFieldPeriph_clk_sel_loadedEnumType = true

	RegisterCisrFieldPeriphclkselloadedShift = 22
	RegisterCisrFieldPeriphclkselloadedMask  = 0x400000
)

// GetPeriphclkselloaded CCM interrupt request 1 generated due to update of periph_clk_sel.
func (r *RegisterCisrType) GetPeriphclkselloaded() RegisterCisrFieldPeriph_clk_sel_loadedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCisrFieldPeriphclkselloadedMask) != 0
}

// ClearPeriphclkselloaded CCM interrupt request 1 generated due to update of periph_clk_sel.
//
// ClearPeriphclkselloaded clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCisrType) ClearPeriphclkselloaded() {
	volatile.StoreUint32((*uint32)(r), RegisterCisrFieldPeriphclkselloadedMask)
}

type RegisterCisrFieldArm_podf_loadedEnumType bool

const (
	// RegisterCisrFieldArmpodfloadedEnumArm_podf_loaded_0 interrupt is not generated due to frequency change of arm_podf
	RegisterCisrFieldArmpodfloadedEnumArm_podf_loaded_0 RegisterCisrFieldArm_podf_loadedEnumType = false

	// RegisterCisrFieldArmpodfloadedEnumArm_podf_loaded_1 interrupt generated due to frequency change of arm_podf
	RegisterCisrFieldArmpodfloadedEnumArm_podf_loaded_1 RegisterCisrFieldArm_podf_loadedEnumType = true

	RegisterCisrFieldArmpodfloadedShift = 26
	RegisterCisrFieldArmpodfloadedMask  = 0x4000000
)

// GetArmpodfloaded CCM interrupt request 1 generated due to frequency change of arm_podf
func (r *RegisterCisrType) GetArmpodfloaded() RegisterCisrFieldArm_podf_loadedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCisrFieldArmpodfloadedMask) != 0
}

// ClearArmpodfloaded CCM interrupt request 1 generated due to frequency change of arm_podf
//
// ClearArmpodfloaded clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCisrType) ClearArmpodfloaded() {
	volatile.StoreUint32((*uint32)(r), RegisterCisrFieldArmpodfloadedMask)
}

// RegisterCimrType CCM Interrupt Mask Register
type RegisterCimrType uint32

func (r *RegisterCimrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCimrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCimrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCimrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCimrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCimrFieldMask_lrf_pllEnumType bool

const (
	// RegisterCimrFieldMasklrfpllEnumMask_lrf_pll_0 don't mask interrupt due to lrf of PLLs - interrupt will be created
	RegisterCimrFieldMasklrfpllEnumMask_lrf_pll_0 RegisterCimrFieldMask_lrf_pllEnumType = false

	// RegisterCimrFieldMasklrfpllEnumMask_lrf_pll_1 mask interrupt due to lrf of PLLs
	RegisterCimrFieldMasklrfpllEnumMask_lrf_pll_1 RegisterCimrFieldMask_lrf_pllEnumType = true

	RegisterCimrFieldMasklrfpllShift = 0
	RegisterCimrFieldMasklrfpllMask  = 0x1
)

// GetMasklrfpll mask interrupt generation due to lrf of PLLs
func (r *RegisterCimrType) GetMasklrfpll() RegisterCimrFieldMask_lrf_pllEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCimrFieldMasklrfpllMask) != 0
}

// SetMasklrfpll mask interrupt generation due to lrf of PLLs
func (r *RegisterCimrType) SetMasklrfpll(value RegisterCimrFieldMask_lrf_pllEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCimrFieldMasklrfpllMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCimrFieldMasklrfpllMask)
	}
}

type RegisterCimrFieldMask_cosc_readyEnumType bool

const (
	// RegisterCimrFieldMaskcoscreadyEnumMask_cosc_ready_0 don't mask interrupt due to on board oscillator ready - interrupt will be created
	RegisterCimrFieldMaskcoscreadyEnumMask_cosc_ready_0 RegisterCimrFieldMask_cosc_readyEnumType = false

	// RegisterCimrFieldMaskcoscreadyEnumMask_cosc_ready_1 mask interrupt due to on board oscillator ready
	RegisterCimrFieldMaskcoscreadyEnumMask_cosc_ready_1 RegisterCimrFieldMask_cosc_readyEnumType = true

	RegisterCimrFieldMaskcoscreadyShift = 6
	RegisterCimrFieldMaskcoscreadyMask  = 0x40
)

// GetMaskcoscready mask interrupt generation due to on board oscillator ready
func (r *RegisterCimrType) GetMaskcoscready() RegisterCimrFieldMask_cosc_readyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCimrFieldMaskcoscreadyMask) != 0
}

// SetMaskcoscready mask interrupt generation due to on board oscillator ready
func (r *RegisterCimrType) SetMaskcoscready(value RegisterCimrFieldMask_cosc_readyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCimrFieldMaskcoscreadyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCimrFieldMaskcoscreadyMask)
	}
}

type RegisterCimrFieldMask_semc_podf_loadedEnumType bool

const (
	// RegisterCimrFieldMasksemcpodfloadedEnumMask_semc_podf_loaded_0 don't mask interrupt due to frequency change of semc_podf - interrupt will be created
	RegisterCimrFieldMasksemcpodfloadedEnumMask_semc_podf_loaded_0 RegisterCimrFieldMask_semc_podf_loadedEnumType = false

	// RegisterCimrFieldMasksemcpodfloadedEnumMask_semc_podf_loaded_1 mask interrupt due to frequency change of semc_podf
	RegisterCimrFieldMasksemcpodfloadedEnumMask_semc_podf_loaded_1 RegisterCimrFieldMask_semc_podf_loadedEnumType = true

	RegisterCimrFieldMasksemcpodfloadedShift = 17
	RegisterCimrFieldMasksemcpodfloadedMask  = 0x20000
)

// GetMasksemcpodfloaded mask interrupt generation due to frequency change of semc_podf
func (r *RegisterCimrType) GetMasksemcpodfloaded() RegisterCimrFieldMask_semc_podf_loadedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCimrFieldMasksemcpodfloadedMask) != 0
}

// SetMasksemcpodfloaded mask interrupt generation due to frequency change of semc_podf
func (r *RegisterCimrType) SetMasksemcpodfloaded(value RegisterCimrFieldMask_semc_podf_loadedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCimrFieldMasksemcpodfloadedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCimrFieldMasksemcpodfloadedMask)
	}
}

type RegisterCimrFieldMask_periph2_clk_sel_loadedEnumType bool

const (
	// RegisterCimrFieldMaskperiph2clkselloadedEnumMask_periph2_clk_sel_loaded_0 don't mask interrupt due to update of periph2_clk_sel - interrupt will be created
	RegisterCimrFieldMaskperiph2clkselloadedEnumMask_periph2_clk_sel_loaded_0 RegisterCimrFieldMask_periph2_clk_sel_loadedEnumType = false

	// RegisterCimrFieldMaskperiph2clkselloadedEnumMask_periph2_clk_sel_loaded_1 mask interrupt due to update of periph2_clk_sel
	RegisterCimrFieldMaskperiph2clkselloadedEnumMask_periph2_clk_sel_loaded_1 RegisterCimrFieldMask_periph2_clk_sel_loadedEnumType = true

	RegisterCimrFieldMaskperiph2clkselloadedShift = 19
	RegisterCimrFieldMaskperiph2clkselloadedMask  = 0x80000
)

// GetMaskperiph2clkselloaded mask interrupt generation due to update of periph2_clk_sel.
func (r *RegisterCimrType) GetMaskperiph2clkselloaded() RegisterCimrFieldMask_periph2_clk_sel_loadedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCimrFieldMaskperiph2clkselloadedMask) != 0
}

// SetMaskperiph2clkselloaded mask interrupt generation due to update of periph2_clk_sel.
func (r *RegisterCimrType) SetMaskperiph2clkselloaded(value RegisterCimrFieldMask_periph2_clk_sel_loadedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCimrFieldMaskperiph2clkselloadedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCimrFieldMaskperiph2clkselloadedMask)
	}
}

type RegisterCimrFieldMask_ahb_podf_loadedEnumType bool

const (
	// RegisterCimrFieldMaskahbpodfloadedEnumMask_ahb_podf_loaded_0 don't mask interrupt due to frequency change of ahb_podf - interrupt will be created
	RegisterCimrFieldMaskahbpodfloadedEnumMask_ahb_podf_loaded_0 RegisterCimrFieldMask_ahb_podf_loadedEnumType = false

	// RegisterCimrFieldMaskahbpodfloadedEnumMask_ahb_podf_loaded_1 mask interrupt due to frequency change of ahb_podf
	RegisterCimrFieldMaskahbpodfloadedEnumMask_ahb_podf_loaded_1 RegisterCimrFieldMask_ahb_podf_loadedEnumType = true

	RegisterCimrFieldMaskahbpodfloadedShift = 20
	RegisterCimrFieldMaskahbpodfloadedMask  = 0x100000
)

// GetMaskahbpodfloaded mask interrupt generation due to frequency change of ahb_podf
func (r *RegisterCimrType) GetMaskahbpodfloaded() RegisterCimrFieldMask_ahb_podf_loadedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCimrFieldMaskahbpodfloadedMask) != 0
}

// SetMaskahbpodfloaded mask interrupt generation due to frequency change of ahb_podf
func (r *RegisterCimrType) SetMaskahbpodfloaded(value RegisterCimrFieldMask_ahb_podf_loadedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCimrFieldMaskahbpodfloadedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCimrFieldMaskahbpodfloadedMask)
	}
}

type RegisterCimrFieldMask_periph_clk_sel_loadedEnumType bool

const (
	// RegisterCimrFieldMaskperiphclkselloadedEnumMask_periph_clk_sel_loaded_0 don't mask interrupt due to update of periph_clk_sel - interrupt will be created
	RegisterCimrFieldMaskperiphclkselloadedEnumMask_periph_clk_sel_loaded_0 RegisterCimrFieldMask_periph_clk_sel_loadedEnumType = false

	// RegisterCimrFieldMaskperiphclkselloadedEnumMask_periph_clk_sel_loaded_1 mask interrupt due to update of periph_clk_sel
	RegisterCimrFieldMaskperiphclkselloadedEnumMask_periph_clk_sel_loaded_1 RegisterCimrFieldMask_periph_clk_sel_loadedEnumType = true

	RegisterCimrFieldMaskperiphclkselloadedShift = 22
	RegisterCimrFieldMaskperiphclkselloadedMask  = 0x400000
)

// GetMaskperiphclkselloaded mask interrupt generation due to update of periph_clk_sel.
func (r *RegisterCimrType) GetMaskperiphclkselloaded() RegisterCimrFieldMask_periph_clk_sel_loadedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCimrFieldMaskperiphclkselloadedMask) != 0
}

// SetMaskperiphclkselloaded mask interrupt generation due to update of periph_clk_sel.
func (r *RegisterCimrType) SetMaskperiphclkselloaded(value RegisterCimrFieldMask_periph_clk_sel_loadedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCimrFieldMaskperiphclkselloadedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCimrFieldMaskperiphclkselloadedMask)
	}
}

type RegisterCimrFieldArm_podf_loadedEnumType bool

const (
	// RegisterCimrFieldArmpodfloadedEnumArm_podf_loaded_0 don't mask interrupt due to frequency change of arm_podf - interrupt will be created
	RegisterCimrFieldArmpodfloadedEnumArm_podf_loaded_0 RegisterCimrFieldArm_podf_loadedEnumType = false

	// RegisterCimrFieldArmpodfloadedEnumArm_podf_loaded_1 mask interrupt due to frequency change of arm_podf
	RegisterCimrFieldArmpodfloadedEnumArm_podf_loaded_1 RegisterCimrFieldArm_podf_loadedEnumType = true

	RegisterCimrFieldArmpodfloadedShift = 26
	RegisterCimrFieldArmpodfloadedMask  = 0x4000000
)

// GetArmpodfloaded mask interrupt generation due to frequency change of arm_podf
func (r *RegisterCimrType) GetArmpodfloaded() RegisterCimrFieldArm_podf_loadedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCimrFieldArmpodfloadedMask) != 0
}

// SetArmpodfloaded mask interrupt generation due to frequency change of arm_podf
func (r *RegisterCimrType) SetArmpodfloaded(value RegisterCimrFieldArm_podf_loadedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCimrFieldArmpodfloadedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCimrFieldArmpodfloadedMask)
	}
}

// RegisterCcosrType CCM Clock Output Source Register
type RegisterCcosrType uint32

func (r *RegisterCcosrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCcosrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCcosrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCcosrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCcosrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCcosrFieldClko1_selEnumType uint8

const (
	// RegisterCcosrFieldClko1selEnumClko1_sel_0 USB1 PLL clock (divided by 2)
	RegisterCcosrFieldClko1selEnumClko1_sel_0 RegisterCcosrFieldClko1_selEnumType = 0x0

	// RegisterCcosrFieldClko1selEnumClko1_sel_1 SYS PLL clock (divided by 2)
	RegisterCcosrFieldClko1selEnumClko1_sel_1 RegisterCcosrFieldClko1_selEnumType = 0x1

	// RegisterCcosrFieldClko1selEnumClko1_sel_3 VIDEO PLL clock (divided by 2)
	RegisterCcosrFieldClko1selEnumClko1_sel_3 RegisterCcosrFieldClko1_selEnumType = 0x3

	// RegisterCcosrFieldClko1selEnumClko1_sel_5 semc_clk_root
	RegisterCcosrFieldClko1selEnumClko1_sel_5 RegisterCcosrFieldClko1_selEnumType = 0x5

	// RegisterCcosrFieldClko1selEnumClko1_sel_10 lcdif_pix_clk_root
	RegisterCcosrFieldClko1selEnumClko1_sel_10 RegisterCcosrFieldClko1_selEnumType = 0xa

	// RegisterCcosrFieldClko1selEnumClko1_sel_11 ahb_clk_root
	RegisterCcosrFieldClko1selEnumClko1_sel_11 RegisterCcosrFieldClko1_selEnumType = 0xb

	// RegisterCcosrFieldClko1selEnumClko1_sel_12 ipg_clk_root
	RegisterCcosrFieldClko1selEnumClko1_sel_12 RegisterCcosrFieldClko1_selEnumType = 0xc

	// RegisterCcosrFieldClko1selEnumClko1_sel_13 perclk_root
	RegisterCcosrFieldClko1selEnumClko1_sel_13 RegisterCcosrFieldClko1_selEnumType = 0xd

	// RegisterCcosrFieldClko1selEnumClko1_sel_14 ckil_sync_clk_root
	RegisterCcosrFieldClko1selEnumClko1_sel_14 RegisterCcosrFieldClko1_selEnumType = 0xe

	// RegisterCcosrFieldClko1selEnumClko1_sel_15 pll4_main_clk
	RegisterCcosrFieldClko1selEnumClko1_sel_15 RegisterCcosrFieldClko1_selEnumType = 0xf

	RegisterCcosrFieldClko1selShift = 0
	RegisterCcosrFieldClko1selMask  = 0xf
)

// GetClko1sel Selection of the clock to be generated on CCM_CLKO1
func (r *RegisterCcosrType) GetClko1sel() RegisterCcosrFieldClko1_selEnumType {
	return RegisterCcosrFieldClko1_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCcosrFieldClko1selMask) >> RegisterCcosrFieldClko1selShift)
}

// SetClko1sel Selection of the clock to be generated on CCM_CLKO1
func (r *RegisterCcosrType) SetClko1sel(value RegisterCcosrFieldClko1_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcosrFieldClko1selMask)|(uint32(value)<<RegisterCcosrFieldClko1selShift))
}

type RegisterCcosrFieldClko1_divEnumType uint8

const (
	// RegisterCcosrFieldClko1divEnumClko1_div_0 divide by 1
	RegisterCcosrFieldClko1divEnumClko1_div_0 RegisterCcosrFieldClko1_divEnumType = 0x0

	// RegisterCcosrFieldClko1divEnumClko1_div_1 divide by 2
	RegisterCcosrFieldClko1divEnumClko1_div_1 RegisterCcosrFieldClko1_divEnumType = 0x1

	// RegisterCcosrFieldClko1divEnumClko1_div_2 divide by 3
	RegisterCcosrFieldClko1divEnumClko1_div_2 RegisterCcosrFieldClko1_divEnumType = 0x2

	// RegisterCcosrFieldClko1divEnumClko1_div_3 divide by 4
	RegisterCcosrFieldClko1divEnumClko1_div_3 RegisterCcosrFieldClko1_divEnumType = 0x3

	// RegisterCcosrFieldClko1divEnumClko1_div_4 divide by 5
	RegisterCcosrFieldClko1divEnumClko1_div_4 RegisterCcosrFieldClko1_divEnumType = 0x4

	// RegisterCcosrFieldClko1divEnumClko1_div_5 divide by 6
	RegisterCcosrFieldClko1divEnumClko1_div_5 RegisterCcosrFieldClko1_divEnumType = 0x5

	// RegisterCcosrFieldClko1divEnumClko1_div_6 divide by 7
	RegisterCcosrFieldClko1divEnumClko1_div_6 RegisterCcosrFieldClko1_divEnumType = 0x6

	// RegisterCcosrFieldClko1divEnumClko1_div_7 divide by 8
	RegisterCcosrFieldClko1divEnumClko1_div_7 RegisterCcosrFieldClko1_divEnumType = 0x7

	RegisterCcosrFieldClko1divShift = 4
	RegisterCcosrFieldClko1divMask  = 0x70
)

// GetClko1div Setting the divider of CCM_CLKO1
func (r *RegisterCcosrType) GetClko1div() RegisterCcosrFieldClko1_divEnumType {
	return RegisterCcosrFieldClko1_divEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCcosrFieldClko1divMask) >> RegisterCcosrFieldClko1divShift)
}

// SetClko1div Setting the divider of CCM_CLKO1
func (r *RegisterCcosrType) SetClko1div(value RegisterCcosrFieldClko1_divEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcosrFieldClko1divMask)|(uint32(value)<<RegisterCcosrFieldClko1divShift))
}

type RegisterCcosrFieldClko1_enEnumType bool

const (
	// RegisterCcosrFieldClko1enEnumClko1_en_0 CCM_CLKO1 disabled.
	RegisterCcosrFieldClko1enEnumClko1_en_0 RegisterCcosrFieldClko1_enEnumType = false

	// RegisterCcosrFieldClko1enEnumClko1_en_1 CCM_CLKO1 enabled.
	RegisterCcosrFieldClko1enEnumClko1_en_1 RegisterCcosrFieldClko1_enEnumType = true

	RegisterCcosrFieldClko1enShift = 7
	RegisterCcosrFieldClko1enMask  = 0x80
)

// GetClko1en Enable of CCM_CLKO1 clock
func (r *RegisterCcosrType) GetClko1en() RegisterCcosrFieldClko1_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCcosrFieldClko1enMask) != 0
}

// SetClko1en Enable of CCM_CLKO1 clock
func (r *RegisterCcosrType) SetClko1en(value RegisterCcosrFieldClko1_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCcosrFieldClko1enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCcosrFieldClko1enMask)
	}
}

type RegisterCcosrFieldClk_out_selEnumType bool

const (
	// RegisterCcosrFieldClkoutselEnumClk_out_sel_0 CCM_CLKO1 output drives CCM_CLKO1 clock
	RegisterCcosrFieldClkoutselEnumClk_out_sel_0 RegisterCcosrFieldClk_out_selEnumType = false

	// RegisterCcosrFieldClkoutselEnumClk_out_sel_1 CCM_CLKO1 output drives CCM_CLKO2 clock
	RegisterCcosrFieldClkoutselEnumClk_out_sel_1 RegisterCcosrFieldClk_out_selEnumType = true

	RegisterCcosrFieldClkoutselShift = 8
	RegisterCcosrFieldClkoutselMask  = 0x100
)

// GetClkoutsel CCM_CLKO1 output to reflect CCM_CLKO1 or CCM_CLKO2 clocks
func (r *RegisterCcosrType) GetClkoutsel() RegisterCcosrFieldClk_out_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCcosrFieldClkoutselMask) != 0
}

// SetClkoutsel CCM_CLKO1 output to reflect CCM_CLKO1 or CCM_CLKO2 clocks
func (r *RegisterCcosrType) SetClkoutsel(value RegisterCcosrFieldClk_out_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCcosrFieldClkoutselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCcosrFieldClkoutselMask)
	}
}

type RegisterCcosrFieldClko2_selEnumType uint8

const (
	// RegisterCcosrFieldClko2selEnumClko2_sel_3 usdhc1_clk_root
	RegisterCcosrFieldClko2selEnumClko2_sel_3 RegisterCcosrFieldClko2_selEnumType = 0x3

	// RegisterCcosrFieldClko2selEnumClko2_sel_6 lpi2c_clk_root
	RegisterCcosrFieldClko2selEnumClko2_sel_6 RegisterCcosrFieldClko2_selEnumType = 0x6

	// RegisterCcosrFieldClko2selEnumClko2_sel_11 csi_clk_root
	RegisterCcosrFieldClko2selEnumClko2_sel_11 RegisterCcosrFieldClko2_selEnumType = 0xb

	// RegisterCcosrFieldClko2selEnumClko2_sel_14 osc_clk
	RegisterCcosrFieldClko2selEnumClko2_sel_14 RegisterCcosrFieldClko2_selEnumType = 0xe

	// RegisterCcosrFieldClko2selEnumClko2_sel_17 usdhc2_clk_root
	RegisterCcosrFieldClko2selEnumClko2_sel_17 RegisterCcosrFieldClko2_selEnumType = 0x11

	// RegisterCcosrFieldClko2selEnumClko2_sel_18 sai1_clk_root
	RegisterCcosrFieldClko2selEnumClko2_sel_18 RegisterCcosrFieldClko2_selEnumType = 0x12

	// RegisterCcosrFieldClko2selEnumClko2_sel_19 sai2_clk_root
	RegisterCcosrFieldClko2selEnumClko2_sel_19 RegisterCcosrFieldClko2_selEnumType = 0x13

	// RegisterCcosrFieldClko2selEnumClko2_sel_20 sai3_clk_root (shared with ADC1 and ADC2 alt_clk root)
	RegisterCcosrFieldClko2selEnumClko2_sel_20 RegisterCcosrFieldClko2_selEnumType = 0x14

	// RegisterCcosrFieldClko2selEnumClko2_sel_23 can_clk_root (FlexCAN, shared with CANFD)
	RegisterCcosrFieldClko2selEnumClko2_sel_23 RegisterCcosrFieldClko2_selEnumType = 0x17

	// RegisterCcosrFieldClko2selEnumClko2_sel_27 flexspi_clk_root
	RegisterCcosrFieldClko2selEnumClko2_sel_27 RegisterCcosrFieldClko2_selEnumType = 0x1b

	// RegisterCcosrFieldClko2selEnumClko2_sel_28 uart_clk_root
	RegisterCcosrFieldClko2selEnumClko2_sel_28 RegisterCcosrFieldClko2_selEnumType = 0x1c

	// RegisterCcosrFieldClko2selEnumClko2_sel_29 spdif0_clk_root
	RegisterCcosrFieldClko2selEnumClko2_sel_29 RegisterCcosrFieldClko2_selEnumType = 0x1d

	RegisterCcosrFieldClko2selShift = 16
	RegisterCcosrFieldClko2selMask  = 0x1f0000
)

// GetClko2sel Selection of the clock to be generated on CCM_CLKO2
func (r *RegisterCcosrType) GetClko2sel() RegisterCcosrFieldClko2_selEnumType {
	return RegisterCcosrFieldClko2_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCcosrFieldClko2selMask) >> RegisterCcosrFieldClko2selShift)
}

// SetClko2sel Selection of the clock to be generated on CCM_CLKO2
func (r *RegisterCcosrType) SetClko2sel(value RegisterCcosrFieldClko2_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcosrFieldClko2selMask)|(uint32(value)<<RegisterCcosrFieldClko2selShift))
}

type RegisterCcosrFieldClko2_divEnumType uint8

const (
	// RegisterCcosrFieldClko2divEnumClko2_div_0 divide by 1
	RegisterCcosrFieldClko2divEnumClko2_div_0 RegisterCcosrFieldClko2_divEnumType = 0x0

	// RegisterCcosrFieldClko2divEnumClko2_div_1 divide by 2
	RegisterCcosrFieldClko2divEnumClko2_div_1 RegisterCcosrFieldClko2_divEnumType = 0x1

	// RegisterCcosrFieldClko2divEnumClko2_div_2 divide by 3
	RegisterCcosrFieldClko2divEnumClko2_div_2 RegisterCcosrFieldClko2_divEnumType = 0x2

	// RegisterCcosrFieldClko2divEnumClko2_div_3 divide by 4
	RegisterCcosrFieldClko2divEnumClko2_div_3 RegisterCcosrFieldClko2_divEnumType = 0x3

	// RegisterCcosrFieldClko2divEnumClko2_div_4 divide by 5
	RegisterCcosrFieldClko2divEnumClko2_div_4 RegisterCcosrFieldClko2_divEnumType = 0x4

	// RegisterCcosrFieldClko2divEnumClko2_div_5 divide by 6
	RegisterCcosrFieldClko2divEnumClko2_div_5 RegisterCcosrFieldClko2_divEnumType = 0x5

	// RegisterCcosrFieldClko2divEnumClko2_div_6 divide by 7
	RegisterCcosrFieldClko2divEnumClko2_div_6 RegisterCcosrFieldClko2_divEnumType = 0x6

	// RegisterCcosrFieldClko2divEnumClko2_div_7 divide by 8
	RegisterCcosrFieldClko2divEnumClko2_div_7 RegisterCcosrFieldClko2_divEnumType = 0x7

	RegisterCcosrFieldClko2divShift = 21
	RegisterCcosrFieldClko2divMask  = 0xe00000
)

// GetClko2div Setting the divider of CCM_CLKO2
func (r *RegisterCcosrType) GetClko2div() RegisterCcosrFieldClko2_divEnumType {
	return RegisterCcosrFieldClko2_divEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCcosrFieldClko2divMask) >> RegisterCcosrFieldClko2divShift)
}

// SetClko2div Setting the divider of CCM_CLKO2
func (r *RegisterCcosrType) SetClko2div(value RegisterCcosrFieldClko2_divEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcosrFieldClko2divMask)|(uint32(value)<<RegisterCcosrFieldClko2divShift))
}

type RegisterCcosrFieldClko2_enEnumType bool

const (
	// RegisterCcosrFieldClko2enEnumClko2_en_0 CCM_CLKO2 disabled.
	RegisterCcosrFieldClko2enEnumClko2_en_0 RegisterCcosrFieldClko2_enEnumType = false

	// RegisterCcosrFieldClko2enEnumClko2_en_1 CCM_CLKO2 enabled.
	RegisterCcosrFieldClko2enEnumClko2_en_1 RegisterCcosrFieldClko2_enEnumType = true

	RegisterCcosrFieldClko2enShift = 24
	RegisterCcosrFieldClko2enMask  = 0x1000000
)

// GetClko2en Enable of CCM_CLKO2 clock
func (r *RegisterCcosrType) GetClko2en() RegisterCcosrFieldClko2_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCcosrFieldClko2enMask) != 0
}

// SetClko2en Enable of CCM_CLKO2 clock
func (r *RegisterCcosrType) SetClko2en(value RegisterCcosrFieldClko2_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCcosrFieldClko2enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCcosrFieldClko2enMask)
	}
}

// RegisterCgprType CCM General Purpose Register
type RegisterCgprType uint32

func (r *RegisterCgprType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCgprType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCgprType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCgprType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCgprType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCgprFieldPmic_delay_scalerEnumType bool

const (
	// RegisterCgprFieldPmicdelayscalerEnumPmic_delay_scaler_0 clock is not divided
	RegisterCgprFieldPmicdelayscalerEnumPmic_delay_scaler_0 RegisterCgprFieldPmic_delay_scalerEnumType = false

	// RegisterCgprFieldPmicdelayscalerEnumPmic_delay_scaler_1 clock is divided /8
	RegisterCgprFieldPmicdelayscalerEnumPmic_delay_scaler_1 RegisterCgprFieldPmic_delay_scalerEnumType = true

	RegisterCgprFieldPmicdelayscalerShift = 0
	RegisterCgprFieldPmicdelayscalerMask  = 0x1
)

// GetPmicdelayscaler Defines clock dividion of clock for stby_count (pmic delay counter)
func (r *RegisterCgprType) GetPmicdelayscaler() RegisterCgprFieldPmic_delay_scalerEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCgprFieldPmicdelayscalerMask) != 0
}

// SetPmicdelayscaler Defines clock dividion of clock for stby_count (pmic delay counter)
func (r *RegisterCgprType) SetPmicdelayscaler(value RegisterCgprFieldPmic_delay_scalerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCgprFieldPmicdelayscalerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCgprFieldPmicdelayscalerMask)
	}
}

type RegisterCgprFieldEfuse_prog_supply_gateEnumType bool

const (
	// RegisterCgprFieldEfuseprogsupplygateEnumEfuse_prog_supply_gate_0 fuse programing supply voltage is gated off to the efuse module
	RegisterCgprFieldEfuseprogsupplygateEnumEfuse_prog_supply_gate_0 RegisterCgprFieldEfuse_prog_supply_gateEnumType = false

	// RegisterCgprFieldEfuseprogsupplygateEnumEfuse_prog_supply_gate_1 allow fuse programing.
	RegisterCgprFieldEfuseprogsupplygateEnumEfuse_prog_supply_gate_1 RegisterCgprFieldEfuse_prog_supply_gateEnumType = true

	RegisterCgprFieldEfuseprogsupplygateShift = 4
	RegisterCgprFieldEfuseprogsupplygateMask  = 0x10
)

// GetEfuseprogsupplygate Defines the value of the output signal cgpr_dout[4]. Gate of program supply for efuse programing
func (r *RegisterCgprType) GetEfuseprogsupplygate() RegisterCgprFieldEfuse_prog_supply_gateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCgprFieldEfuseprogsupplygateMask) != 0
}

// SetEfuseprogsupplygate Defines the value of the output signal cgpr_dout[4]. Gate of program supply for efuse programing
func (r *RegisterCgprType) SetEfuseprogsupplygate(value RegisterCgprFieldEfuse_prog_supply_gateEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCgprFieldEfuseprogsupplygateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCgprFieldEfuseprogsupplygateMask)
	}
}

type RegisterCgprFieldSys_mem_ds_ctrlEnumType uint8

const (
	// RegisterCgprFieldSysmemdsctrlEnumSys_mem_ds_ctrl_0 Disable memory DS mode always
	RegisterCgprFieldSysmemdsctrlEnumSys_mem_ds_ctrl_0 RegisterCgprFieldSys_mem_ds_ctrlEnumType = 0x0

	// RegisterCgprFieldSysmemdsctrlEnumSys_mem_ds_ctrl_1 Enable memory (outside ARM platform) DS mode when system STOP and PLL are disabled
	RegisterCgprFieldSysmemdsctrlEnumSys_mem_ds_ctrl_1 RegisterCgprFieldSys_mem_ds_ctrlEnumType = 0x1

	RegisterCgprFieldSysmemdsctrlShift = 14
	RegisterCgprFieldSysmemdsctrlMask  = 0xc000
)

// GetSysmemdsctrl System memory DS control
func (r *RegisterCgprType) GetSysmemdsctrl() RegisterCgprFieldSys_mem_ds_ctrlEnumType {
	return RegisterCgprFieldSys_mem_ds_ctrlEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCgprFieldSysmemdsctrlMask) >> RegisterCgprFieldSysmemdsctrlShift)
}

// SetSysmemdsctrl System memory DS control
func (r *RegisterCgprType) SetSysmemdsctrl(value RegisterCgprFieldSys_mem_ds_ctrlEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCgprFieldSysmemdsctrlMask)|(uint32(value)<<RegisterCgprFieldSysmemdsctrlShift))
}

type RegisterCgprFieldFplEnumType bool

const (
	// RegisterCgprFieldFplEnumFpl_0 Engage PLL enable default way.
	RegisterCgprFieldFplEnumFpl_0 RegisterCgprFieldFplEnumType = false

	// RegisterCgprFieldFplEnumFpl_1 Engage PLL enable 3 CKIL clocks earlier at exiting low power mode (STOP). Should be used only if 24MHz OSC was active in low power mode.
	RegisterCgprFieldFplEnumFpl_1 RegisterCgprFieldFplEnumType = true

	RegisterCgprFieldFplShift = 16
	RegisterCgprFieldFplMask  = 0x10000
)

// GetFpl Fast PLL enable.
func (r *RegisterCgprType) GetFpl() RegisterCgprFieldFplEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCgprFieldFplMask) != 0
}

// SetFpl Fast PLL enable.
func (r *RegisterCgprType) SetFpl(value RegisterCgprFieldFplEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCgprFieldFplMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCgprFieldFplMask)
	}
}

type RegisterCgprFieldInt_mem_clk_lpmEnumType bool

const (
	// RegisterCgprFieldIntmemclklpmEnumInt_mem_clk_lpm_0 Disable the clock to the ARM platform memories when entering Low Power Mode
	RegisterCgprFieldIntmemclklpmEnumInt_mem_clk_lpm_0 RegisterCgprFieldInt_mem_clk_lpmEnumType = false

	// RegisterCgprFieldIntmemclklpmEnumInt_mem_clk_lpm_1 Keep the clocks to the ARM platform memories enabled only if an interrupt is pending when entering Low Power Modes (WAIT and STOP without power gating)
	RegisterCgprFieldIntmemclklpmEnumInt_mem_clk_lpm_1 RegisterCgprFieldInt_mem_clk_lpmEnumType = true

	RegisterCgprFieldIntmemclklpmShift = 17
	RegisterCgprFieldIntmemclklpmMask  = 0x20000
)

// GetIntmemclklpm Control for the Deep Sleep signal to the ARM Platform memories with additional control logic based on the ARM WFI signal
func (r *RegisterCgprType) GetIntmemclklpm() RegisterCgprFieldInt_mem_clk_lpmEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCgprFieldIntmemclklpmMask) != 0
}

// SetIntmemclklpm Control for the Deep Sleep signal to the ARM Platform memories with additional control logic based on the ARM WFI signal
func (r *RegisterCgprType) SetIntmemclklpm(value RegisterCgprFieldInt_mem_clk_lpmEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCgprFieldIntmemclklpmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCgprFieldIntmemclklpmMask)
	}
}

// RegisterCcgr0Type CCM Clock Gating Register 0
type RegisterCcgr0Type uint32

func (r *RegisterCcgr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCcgr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCcgr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCcgr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCcgr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCcgr0FieldCg0Shift = 0
	RegisterCcgr0FieldCg0Mask  = 0x3
)

// GetCg0 aips_tz1 clocks (aips_tz1_clk_enable)
func (r *RegisterCcgr0Type) GetCg0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr0FieldCg0Mask) >> RegisterCcgr0FieldCg0Shift)
}

// SetCg0 aips_tz1 clocks (aips_tz1_clk_enable)
func (r *RegisterCcgr0Type) SetCg0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr0FieldCg0Mask)|(uint32(value)<<RegisterCcgr0FieldCg0Shift))
}

const (
	RegisterCcgr0FieldCg1Shift = 2
	RegisterCcgr0FieldCg1Mask  = 0xc
)

// GetCg1 aips_tz2 clocks (aips_tz2_clk_enable)
func (r *RegisterCcgr0Type) GetCg1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr0FieldCg1Mask) >> RegisterCcgr0FieldCg1Shift)
}

// SetCg1 aips_tz2 clocks (aips_tz2_clk_enable)
func (r *RegisterCcgr0Type) SetCg1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr0FieldCg1Mask)|(uint32(value)<<RegisterCcgr0FieldCg1Shift))
}

const (
	RegisterCcgr0FieldCg2Shift = 4
	RegisterCcgr0FieldCg2Mask  = 0x30
)

// GetCg2 mqs clock ( mqs_hmclk_clock_enable)
func (r *RegisterCcgr0Type) GetCg2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr0FieldCg2Mask) >> RegisterCcgr0FieldCg2Shift)
}

// SetCg2 mqs clock ( mqs_hmclk_clock_enable)
func (r *RegisterCcgr0Type) SetCg2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr0FieldCg2Mask)|(uint32(value)<<RegisterCcgr0FieldCg2Shift))
}

const (
	RegisterCcgr0FieldCg3Shift = 6
	RegisterCcgr0FieldCg3Mask  = 0xc0
)

// GetCg3 flexspi_exsc clock (flexspi_exsc_clk_enable)
func (r *RegisterCcgr0Type) GetCg3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr0FieldCg3Mask) >> RegisterCcgr0FieldCg3Shift)
}

// SetCg3 flexspi_exsc clock (flexspi_exsc_clk_enable)
func (r *RegisterCcgr0Type) SetCg3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr0FieldCg3Mask)|(uint32(value)<<RegisterCcgr0FieldCg3Shift))
}

const (
	RegisterCcgr0FieldCg4Shift = 8
	RegisterCcgr0FieldCg4Mask  = 0x300
)

// GetCg4 sim_m or sim_main register access clock (sim_m_mainclk_r_enable)
func (r *RegisterCcgr0Type) GetCg4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr0FieldCg4Mask) >> RegisterCcgr0FieldCg4Shift)
}

// SetCg4 sim_m or sim_main register access clock (sim_m_mainclk_r_enable)
func (r *RegisterCcgr0Type) SetCg4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr0FieldCg4Mask)|(uint32(value)<<RegisterCcgr0FieldCg4Shift))
}

const (
	RegisterCcgr0FieldCg5Shift = 10
	RegisterCcgr0FieldCg5Mask  = 0xc00
)

// GetCg5 dcp clock (dcp_clk_enable)
func (r *RegisterCcgr0Type) GetCg5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr0FieldCg5Mask) >> RegisterCcgr0FieldCg5Shift)
}

// SetCg5 dcp clock (dcp_clk_enable)
func (r *RegisterCcgr0Type) SetCg5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr0FieldCg5Mask)|(uint32(value)<<RegisterCcgr0FieldCg5Shift))
}

const (
	RegisterCcgr0FieldCg6Shift = 12
	RegisterCcgr0FieldCg6Mask  = 0x3000
)

// GetCg6 lpuart3 clock (lpuart3_clk_enable)
func (r *RegisterCcgr0Type) GetCg6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr0FieldCg6Mask) >> RegisterCcgr0FieldCg6Shift)
}

// SetCg6 lpuart3 clock (lpuart3_clk_enable)
func (r *RegisterCcgr0Type) SetCg6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr0FieldCg6Mask)|(uint32(value)<<RegisterCcgr0FieldCg6Shift))
}

const (
	RegisterCcgr0FieldCg7Shift = 14
	RegisterCcgr0FieldCg7Mask  = 0xc000
)

// GetCg7 can1 clock (can1_clk_enable)
func (r *RegisterCcgr0Type) GetCg7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr0FieldCg7Mask) >> RegisterCcgr0FieldCg7Shift)
}

// SetCg7 can1 clock (can1_clk_enable)
func (r *RegisterCcgr0Type) SetCg7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr0FieldCg7Mask)|(uint32(value)<<RegisterCcgr0FieldCg7Shift))
}

const (
	RegisterCcgr0FieldCg8Shift = 16
	RegisterCcgr0FieldCg8Mask  = 0x30000
)

// GetCg8 can1_serial clock (can1_serial_clk_enable)
func (r *RegisterCcgr0Type) GetCg8() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr0FieldCg8Mask) >> RegisterCcgr0FieldCg8Shift)
}

// SetCg8 can1_serial clock (can1_serial_clk_enable)
func (r *RegisterCcgr0Type) SetCg8(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr0FieldCg8Mask)|(uint32(value)<<RegisterCcgr0FieldCg8Shift))
}

const (
	RegisterCcgr0FieldCg9Shift = 18
	RegisterCcgr0FieldCg9Mask  = 0xc0000
)

// GetCg9 can2 clock (can2_clk_enable)
func (r *RegisterCcgr0Type) GetCg9() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr0FieldCg9Mask) >> RegisterCcgr0FieldCg9Shift)
}

// SetCg9 can2 clock (can2_clk_enable)
func (r *RegisterCcgr0Type) SetCg9(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr0FieldCg9Mask)|(uint32(value)<<RegisterCcgr0FieldCg9Shift))
}

const (
	RegisterCcgr0FieldCg10Shift = 20
	RegisterCcgr0FieldCg10Mask  = 0x300000
)

// GetCg10 can2_serial clock (can2_serial_clk_enable)
func (r *RegisterCcgr0Type) GetCg10() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr0FieldCg10Mask) >> RegisterCcgr0FieldCg10Shift)
}

// SetCg10 can2_serial clock (can2_serial_clk_enable)
func (r *RegisterCcgr0Type) SetCg10(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr0FieldCg10Mask)|(uint32(value)<<RegisterCcgr0FieldCg10Shift))
}

const (
	RegisterCcgr0FieldCg11Shift = 22
	RegisterCcgr0FieldCg11Mask  = 0xc00000
)

// GetCg11 trace clock (trace_clk_enable)
func (r *RegisterCcgr0Type) GetCg11() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr0FieldCg11Mask) >> RegisterCcgr0FieldCg11Shift)
}

// SetCg11 trace clock (trace_clk_enable)
func (r *RegisterCcgr0Type) SetCg11(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr0FieldCg11Mask)|(uint32(value)<<RegisterCcgr0FieldCg11Shift))
}

const (
	RegisterCcgr0FieldCg12Shift = 24
	RegisterCcgr0FieldCg12Mask  = 0x3000000
)

// GetCg12 gpt2 bus clocks (gpt2_bus_clk_enable)
func (r *RegisterCcgr0Type) GetCg12() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr0FieldCg12Mask) >> RegisterCcgr0FieldCg12Shift)
}

// SetCg12 gpt2 bus clocks (gpt2_bus_clk_enable)
func (r *RegisterCcgr0Type) SetCg12(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr0FieldCg12Mask)|(uint32(value)<<RegisterCcgr0FieldCg12Shift))
}

const (
	RegisterCcgr0FieldCg13Shift = 26
	RegisterCcgr0FieldCg13Mask  = 0xc000000
)

// GetCg13 gpt2 serial clocks (gpt2_serial_clk_enable)
func (r *RegisterCcgr0Type) GetCg13() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr0FieldCg13Mask) >> RegisterCcgr0FieldCg13Shift)
}

// SetCg13 gpt2 serial clocks (gpt2_serial_clk_enable)
func (r *RegisterCcgr0Type) SetCg13(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr0FieldCg13Mask)|(uint32(value)<<RegisterCcgr0FieldCg13Shift))
}

const (
	RegisterCcgr0FieldCg14Shift = 28
	RegisterCcgr0FieldCg14Mask  = 0x30000000
)

// GetCg14 lpuart2 clock (lpuart2_clk_enable)
func (r *RegisterCcgr0Type) GetCg14() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr0FieldCg14Mask) >> RegisterCcgr0FieldCg14Shift)
}

// SetCg14 lpuart2 clock (lpuart2_clk_enable)
func (r *RegisterCcgr0Type) SetCg14(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr0FieldCg14Mask)|(uint32(value)<<RegisterCcgr0FieldCg14Shift))
}

const (
	RegisterCcgr0FieldCg15Shift = 30
	RegisterCcgr0FieldCg15Mask  = 0xc0000000
)

// GetCg15 gpio2_clocks (gpio2_clk_enable)
func (r *RegisterCcgr0Type) GetCg15() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr0FieldCg15Mask) >> RegisterCcgr0FieldCg15Shift)
}

// SetCg15 gpio2_clocks (gpio2_clk_enable)
func (r *RegisterCcgr0Type) SetCg15(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr0FieldCg15Mask)|(uint32(value)<<RegisterCcgr0FieldCg15Shift))
}

// RegisterCcgr1Type CCM Clock Gating Register 1
type RegisterCcgr1Type uint32

func (r *RegisterCcgr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCcgr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCcgr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCcgr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCcgr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCcgr1FieldCg0Shift = 0
	RegisterCcgr1FieldCg0Mask  = 0x3
)

// GetCg0 lpspi1 clocks (lpspi1_clk_enable)
func (r *RegisterCcgr1Type) GetCg0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr1FieldCg0Mask) >> RegisterCcgr1FieldCg0Shift)
}

// SetCg0 lpspi1 clocks (lpspi1_clk_enable)
func (r *RegisterCcgr1Type) SetCg0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr1FieldCg0Mask)|(uint32(value)<<RegisterCcgr1FieldCg0Shift))
}

const (
	RegisterCcgr1FieldCg1Shift = 2
	RegisterCcgr1FieldCg1Mask  = 0xc
)

// GetCg1 lpspi2 clocks (lpspi2_clk_enable)
func (r *RegisterCcgr1Type) GetCg1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr1FieldCg1Mask) >> RegisterCcgr1FieldCg1Shift)
}

// SetCg1 lpspi2 clocks (lpspi2_clk_enable)
func (r *RegisterCcgr1Type) SetCg1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr1FieldCg1Mask)|(uint32(value)<<RegisterCcgr1FieldCg1Shift))
}

const (
	RegisterCcgr1FieldCg2Shift = 4
	RegisterCcgr1FieldCg2Mask  = 0x30
)

// GetCg2 lpspi3 clocks (lpspi3_clk_enable)
func (r *RegisterCcgr1Type) GetCg2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr1FieldCg2Mask) >> RegisterCcgr1FieldCg2Shift)
}

// SetCg2 lpspi3 clocks (lpspi3_clk_enable)
func (r *RegisterCcgr1Type) SetCg2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr1FieldCg2Mask)|(uint32(value)<<RegisterCcgr1FieldCg2Shift))
}

const (
	RegisterCcgr1FieldCg3Shift = 6
	RegisterCcgr1FieldCg3Mask  = 0xc0
)

// GetCg3 lpspi4 clocks (lpspi4_clk_enable)
func (r *RegisterCcgr1Type) GetCg3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr1FieldCg3Mask) >> RegisterCcgr1FieldCg3Shift)
}

// SetCg3 lpspi4 clocks (lpspi4_clk_enable)
func (r *RegisterCcgr1Type) SetCg3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr1FieldCg3Mask)|(uint32(value)<<RegisterCcgr1FieldCg3Shift))
}

const (
	RegisterCcgr1FieldCg4Shift = 8
	RegisterCcgr1FieldCg4Mask  = 0x300
)

// GetCg4 adc2 clock (adc2_clk_enable)
func (r *RegisterCcgr1Type) GetCg4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr1FieldCg4Mask) >> RegisterCcgr1FieldCg4Shift)
}

// SetCg4 adc2 clock (adc2_clk_enable)
func (r *RegisterCcgr1Type) SetCg4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr1FieldCg4Mask)|(uint32(value)<<RegisterCcgr1FieldCg4Shift))
}

const (
	RegisterCcgr1FieldCg5Shift = 10
	RegisterCcgr1FieldCg5Mask  = 0xc00
)

// GetCg5 enet clock (enet_clk_enable)
func (r *RegisterCcgr1Type) GetCg5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr1FieldCg5Mask) >> RegisterCcgr1FieldCg5Shift)
}

// SetCg5 enet clock (enet_clk_enable)
func (r *RegisterCcgr1Type) SetCg5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr1FieldCg5Mask)|(uint32(value)<<RegisterCcgr1FieldCg5Shift))
}

const (
	RegisterCcgr1FieldCg6Shift = 12
	RegisterCcgr1FieldCg6Mask  = 0x3000
)

// GetCg6 pit clocks (pit_clk_enable)
func (r *RegisterCcgr1Type) GetCg6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr1FieldCg6Mask) >> RegisterCcgr1FieldCg6Shift)
}

// SetCg6 pit clocks (pit_clk_enable)
func (r *RegisterCcgr1Type) SetCg6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr1FieldCg6Mask)|(uint32(value)<<RegisterCcgr1FieldCg6Shift))
}

const (
	RegisterCcgr1FieldCg7Shift = 14
	RegisterCcgr1FieldCg7Mask  = 0xc000
)

// GetCg7 aoi2 clocks (aoi2_clk_enable)
func (r *RegisterCcgr1Type) GetCg7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr1FieldCg7Mask) >> RegisterCcgr1FieldCg7Shift)
}

// SetCg7 aoi2 clocks (aoi2_clk_enable)
func (r *RegisterCcgr1Type) SetCg7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr1FieldCg7Mask)|(uint32(value)<<RegisterCcgr1FieldCg7Shift))
}

const (
	RegisterCcgr1FieldCg8Shift = 16
	RegisterCcgr1FieldCg8Mask  = 0x30000
)

// GetCg8 adc1 clock (adc1_clk_enable)
func (r *RegisterCcgr1Type) GetCg8() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr1FieldCg8Mask) >> RegisterCcgr1FieldCg8Shift)
}

// SetCg8 adc1 clock (adc1_clk_enable)
func (r *RegisterCcgr1Type) SetCg8(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr1FieldCg8Mask)|(uint32(value)<<RegisterCcgr1FieldCg8Shift))
}

const (
	RegisterCcgr1FieldCg9Shift = 18
	RegisterCcgr1FieldCg9Mask  = 0xc0000
)

// GetCg9 semc_exsc clock (semc_exsc_clk_enable)
func (r *RegisterCcgr1Type) GetCg9() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr1FieldCg9Mask) >> RegisterCcgr1FieldCg9Shift)
}

// SetCg9 semc_exsc clock (semc_exsc_clk_enable)
func (r *RegisterCcgr1Type) SetCg9(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr1FieldCg9Mask)|(uint32(value)<<RegisterCcgr1FieldCg9Shift))
}

const (
	RegisterCcgr1FieldCg10Shift = 20
	RegisterCcgr1FieldCg10Mask  = 0x300000
)

// GetCg10 gpt1 bus clock (gpt_clk_enable)
func (r *RegisterCcgr1Type) GetCg10() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr1FieldCg10Mask) >> RegisterCcgr1FieldCg10Shift)
}

// SetCg10 gpt1 bus clock (gpt_clk_enable)
func (r *RegisterCcgr1Type) SetCg10(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr1FieldCg10Mask)|(uint32(value)<<RegisterCcgr1FieldCg10Shift))
}

const (
	RegisterCcgr1FieldCg11Shift = 22
	RegisterCcgr1FieldCg11Mask  = 0xc00000
)

// GetCg11 gpt1 serial clock (gpt_serial_clk_enable)
func (r *RegisterCcgr1Type) GetCg11() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr1FieldCg11Mask) >> RegisterCcgr1FieldCg11Shift)
}

// SetCg11 gpt1 serial clock (gpt_serial_clk_enable)
func (r *RegisterCcgr1Type) SetCg11(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr1FieldCg11Mask)|(uint32(value)<<RegisterCcgr1FieldCg11Shift))
}

const (
	RegisterCcgr1FieldCg12Shift = 24
	RegisterCcgr1FieldCg12Mask  = 0x3000000
)

// GetCg12 lpuart4 clock (lpuart4_clk_enable)
func (r *RegisterCcgr1Type) GetCg12() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr1FieldCg12Mask) >> RegisterCcgr1FieldCg12Shift)
}

// SetCg12 lpuart4 clock (lpuart4_clk_enable)
func (r *RegisterCcgr1Type) SetCg12(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr1FieldCg12Mask)|(uint32(value)<<RegisterCcgr1FieldCg12Shift))
}

const (
	RegisterCcgr1FieldCg13Shift = 26
	RegisterCcgr1FieldCg13Mask  = 0xc000000
)

// GetCg13 gpio1 clock (gpio1_clk_enable)
func (r *RegisterCcgr1Type) GetCg13() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr1FieldCg13Mask) >> RegisterCcgr1FieldCg13Shift)
}

// SetCg13 gpio1 clock (gpio1_clk_enable)
func (r *RegisterCcgr1Type) SetCg13(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr1FieldCg13Mask)|(uint32(value)<<RegisterCcgr1FieldCg13Shift))
}

const (
	RegisterCcgr1FieldCg14Shift = 28
	RegisterCcgr1FieldCg14Mask  = 0x30000000
)

// GetCg14 csu clock (csu_clk_enable)
func (r *RegisterCcgr1Type) GetCg14() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr1FieldCg14Mask) >> RegisterCcgr1FieldCg14Shift)
}

// SetCg14 csu clock (csu_clk_enable)
func (r *RegisterCcgr1Type) SetCg14(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr1FieldCg14Mask)|(uint32(value)<<RegisterCcgr1FieldCg14Shift))
}

const (
	RegisterCcgr1FieldCg15Shift = 30
	RegisterCcgr1FieldCg15Mask  = 0xc0000000
)

// GetCg15 Reserved
func (r *RegisterCcgr1Type) GetCg15() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr1FieldCg15Mask) >> RegisterCcgr1FieldCg15Shift)
}

// SetCg15 Reserved
func (r *RegisterCcgr1Type) SetCg15(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr1FieldCg15Mask)|(uint32(value)<<RegisterCcgr1FieldCg15Shift))
}

// RegisterCcgr2Type CCM Clock Gating Register 2
type RegisterCcgr2Type uint32

func (r *RegisterCcgr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCcgr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCcgr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCcgr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCcgr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCcgr2FieldCg0Shift = 0
	RegisterCcgr2FieldCg0Mask  = 0x3
)

// GetCg0 ocram_exsc clock (ocram_exsc_clk_enable)
func (r *RegisterCcgr2Type) GetCg0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr2FieldCg0Mask) >> RegisterCcgr2FieldCg0Shift)
}

// SetCg0 ocram_exsc clock (ocram_exsc_clk_enable)
func (r *RegisterCcgr2Type) SetCg0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr2FieldCg0Mask)|(uint32(value)<<RegisterCcgr2FieldCg0Shift))
}

const (
	RegisterCcgr2FieldCg1Shift = 2
	RegisterCcgr2FieldCg1Mask  = 0xc
)

// GetCg1 csi clock (csi_clk_enable)
func (r *RegisterCcgr2Type) GetCg1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr2FieldCg1Mask) >> RegisterCcgr2FieldCg1Shift)
}

// SetCg1 csi clock (csi_clk_enable)
func (r *RegisterCcgr2Type) SetCg1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr2FieldCg1Mask)|(uint32(value)<<RegisterCcgr2FieldCg1Shift))
}

const (
	RegisterCcgr2FieldCg2Shift = 4
	RegisterCcgr2FieldCg2Mask  = 0x30
)

// GetCg2 iomuxc_snvs clock (iomuxc_snvs_clk_enable)
func (r *RegisterCcgr2Type) GetCg2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr2FieldCg2Mask) >> RegisterCcgr2FieldCg2Shift)
}

// SetCg2 iomuxc_snvs clock (iomuxc_snvs_clk_enable)
func (r *RegisterCcgr2Type) SetCg2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr2FieldCg2Mask)|(uint32(value)<<RegisterCcgr2FieldCg2Shift))
}

const (
	RegisterCcgr2FieldCg3Shift = 6
	RegisterCcgr2FieldCg3Mask  = 0xc0
)

// GetCg3 lpi2c1 clock (lpi2c1_clk_enable)
func (r *RegisterCcgr2Type) GetCg3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr2FieldCg3Mask) >> RegisterCcgr2FieldCg3Shift)
}

// SetCg3 lpi2c1 clock (lpi2c1_clk_enable)
func (r *RegisterCcgr2Type) SetCg3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr2FieldCg3Mask)|(uint32(value)<<RegisterCcgr2FieldCg3Shift))
}

const (
	RegisterCcgr2FieldCg4Shift = 8
	RegisterCcgr2FieldCg4Mask  = 0x300
)

// GetCg4 lpi2c2 clock (lpi2c2_clk_enable)
func (r *RegisterCcgr2Type) GetCg4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr2FieldCg4Mask) >> RegisterCcgr2FieldCg4Shift)
}

// SetCg4 lpi2c2 clock (lpi2c2_clk_enable)
func (r *RegisterCcgr2Type) SetCg4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr2FieldCg4Mask)|(uint32(value)<<RegisterCcgr2FieldCg4Shift))
}

const (
	RegisterCcgr2FieldCg5Shift = 10
	RegisterCcgr2FieldCg5Mask  = 0xc00
)

// GetCg5 lpi2c3 clock (lpi2c3_clk_enable)
func (r *RegisterCcgr2Type) GetCg5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr2FieldCg5Mask) >> RegisterCcgr2FieldCg5Shift)
}

// SetCg5 lpi2c3 clock (lpi2c3_clk_enable)
func (r *RegisterCcgr2Type) SetCg5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr2FieldCg5Mask)|(uint32(value)<<RegisterCcgr2FieldCg5Shift))
}

const (
	RegisterCcgr2FieldCg6Shift = 12
	RegisterCcgr2FieldCg6Mask  = 0x3000
)

// GetCg6 OCOTP_CTRL clock (iim_clk_enable)
func (r *RegisterCcgr2Type) GetCg6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr2FieldCg6Mask) >> RegisterCcgr2FieldCg6Shift)
}

// SetCg6 OCOTP_CTRL clock (iim_clk_enable)
func (r *RegisterCcgr2Type) SetCg6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr2FieldCg6Mask)|(uint32(value)<<RegisterCcgr2FieldCg6Shift))
}

const (
	RegisterCcgr2FieldCg7Shift = 14
	RegisterCcgr2FieldCg7Mask  = 0xc000
)

// GetCg7 xbar3 clock (xbar3_clk_enable)
func (r *RegisterCcgr2Type) GetCg7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr2FieldCg7Mask) >> RegisterCcgr2FieldCg7Shift)
}

// SetCg7 xbar3 clock (xbar3_clk_enable)
func (r *RegisterCcgr2Type) SetCg7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr2FieldCg7Mask)|(uint32(value)<<RegisterCcgr2FieldCg7Shift))
}

const (
	RegisterCcgr2FieldCg8Shift = 16
	RegisterCcgr2FieldCg8Mask  = 0x30000
)

// GetCg8 ipmux1 clock (ipmux1_clk_enable)
func (r *RegisterCcgr2Type) GetCg8() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr2FieldCg8Mask) >> RegisterCcgr2FieldCg8Shift)
}

// SetCg8 ipmux1 clock (ipmux1_clk_enable)
func (r *RegisterCcgr2Type) SetCg8(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr2FieldCg8Mask)|(uint32(value)<<RegisterCcgr2FieldCg8Shift))
}

const (
	RegisterCcgr2FieldCg9Shift = 18
	RegisterCcgr2FieldCg9Mask  = 0xc0000
)

// GetCg9 ipmux2 clock (ipmux2_clk_enable)
func (r *RegisterCcgr2Type) GetCg9() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr2FieldCg9Mask) >> RegisterCcgr2FieldCg9Shift)
}

// SetCg9 ipmux2 clock (ipmux2_clk_enable)
func (r *RegisterCcgr2Type) SetCg9(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr2FieldCg9Mask)|(uint32(value)<<RegisterCcgr2FieldCg9Shift))
}

const (
	RegisterCcgr2FieldCg10Shift = 20
	RegisterCcgr2FieldCg10Mask  = 0x300000
)

// GetCg10 ipmux3 clock (ipmux3_clk_enable)
func (r *RegisterCcgr2Type) GetCg10() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr2FieldCg10Mask) >> RegisterCcgr2FieldCg10Shift)
}

// SetCg10 ipmux3 clock (ipmux3_clk_enable)
func (r *RegisterCcgr2Type) SetCg10(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr2FieldCg10Mask)|(uint32(value)<<RegisterCcgr2FieldCg10Shift))
}

const (
	RegisterCcgr2FieldCg11Shift = 22
	RegisterCcgr2FieldCg11Mask  = 0xc00000
)

// GetCg11 xbar1 clock (xbar1_clk_enable)
func (r *RegisterCcgr2Type) GetCg11() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr2FieldCg11Mask) >> RegisterCcgr2FieldCg11Shift)
}

// SetCg11 xbar1 clock (xbar1_clk_enable)
func (r *RegisterCcgr2Type) SetCg11(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr2FieldCg11Mask)|(uint32(value)<<RegisterCcgr2FieldCg11Shift))
}

const (
	RegisterCcgr2FieldCg12Shift = 24
	RegisterCcgr2FieldCg12Mask  = 0x3000000
)

// GetCg12 xbar2 clock (xbar2_clk_enable)
func (r *RegisterCcgr2Type) GetCg12() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr2FieldCg12Mask) >> RegisterCcgr2FieldCg12Shift)
}

// SetCg12 xbar2 clock (xbar2_clk_enable)
func (r *RegisterCcgr2Type) SetCg12(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr2FieldCg12Mask)|(uint32(value)<<RegisterCcgr2FieldCg12Shift))
}

const (
	RegisterCcgr2FieldCg13Shift = 26
	RegisterCcgr2FieldCg13Mask  = 0xc000000
)

// GetCg13 gpio3 clock (gpio3_clk_enable)
func (r *RegisterCcgr2Type) GetCg13() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr2FieldCg13Mask) >> RegisterCcgr2FieldCg13Shift)
}

// SetCg13 gpio3 clock (gpio3_clk_enable)
func (r *RegisterCcgr2Type) SetCg13(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr2FieldCg13Mask)|(uint32(value)<<RegisterCcgr2FieldCg13Shift))
}

const (
	RegisterCcgr2FieldCg14Shift = 28
	RegisterCcgr2FieldCg14Mask  = 0x30000000
)

// GetCg14 lcd clocks (lcd_clk_enable)
func (r *RegisterCcgr2Type) GetCg14() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr2FieldCg14Mask) >> RegisterCcgr2FieldCg14Shift)
}

// SetCg14 lcd clocks (lcd_clk_enable)
func (r *RegisterCcgr2Type) SetCg14(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr2FieldCg14Mask)|(uint32(value)<<RegisterCcgr2FieldCg14Shift))
}

const (
	RegisterCcgr2FieldCg15Shift = 30
	RegisterCcgr2FieldCg15Mask  = 0xc0000000
)

// GetCg15 pxp clocks (pxp_clk_enable)
func (r *RegisterCcgr2Type) GetCg15() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr2FieldCg15Mask) >> RegisterCcgr2FieldCg15Shift)
}

// SetCg15 pxp clocks (pxp_clk_enable)
func (r *RegisterCcgr2Type) SetCg15(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr2FieldCg15Mask)|(uint32(value)<<RegisterCcgr2FieldCg15Shift))
}

// RegisterCcgr3Type CCM Clock Gating Register 3
type RegisterCcgr3Type uint32

func (r *RegisterCcgr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCcgr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCcgr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCcgr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCcgr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCcgr3FieldCg0Shift = 0
	RegisterCcgr3FieldCg0Mask  = 0x3
)

// GetCg0 flexio2 clocks (flexio2_clk_enable)
func (r *RegisterCcgr3Type) GetCg0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr3FieldCg0Mask) >> RegisterCcgr3FieldCg0Shift)
}

// SetCg0 flexio2 clocks (flexio2_clk_enable)
func (r *RegisterCcgr3Type) SetCg0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr3FieldCg0Mask)|(uint32(value)<<RegisterCcgr3FieldCg0Shift))
}

const (
	RegisterCcgr3FieldCg1Shift = 2
	RegisterCcgr3FieldCg1Mask  = 0xc
)

// GetCg1 lpuart5 clock (lpuart5_clk_enable)
func (r *RegisterCcgr3Type) GetCg1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr3FieldCg1Mask) >> RegisterCcgr3FieldCg1Shift)
}

// SetCg1 lpuart5 clock (lpuart5_clk_enable)
func (r *RegisterCcgr3Type) SetCg1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr3FieldCg1Mask)|(uint32(value)<<RegisterCcgr3FieldCg1Shift))
}

const (
	RegisterCcgr3FieldCg2Shift = 4
	RegisterCcgr3FieldCg2Mask  = 0x30
)

// GetCg2 semc clocks (semc_clk_enable)
func (r *RegisterCcgr3Type) GetCg2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr3FieldCg2Mask) >> RegisterCcgr3FieldCg2Shift)
}

// SetCg2 semc clocks (semc_clk_enable)
func (r *RegisterCcgr3Type) SetCg2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr3FieldCg2Mask)|(uint32(value)<<RegisterCcgr3FieldCg2Shift))
}

const (
	RegisterCcgr3FieldCg3Shift = 6
	RegisterCcgr3FieldCg3Mask  = 0xc0
)

// GetCg3 lpuart6 clock (lpuart6_clk_enable)
func (r *RegisterCcgr3Type) GetCg3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr3FieldCg3Mask) >> RegisterCcgr3FieldCg3Shift)
}

// SetCg3 lpuart6 clock (lpuart6_clk_enable)
func (r *RegisterCcgr3Type) SetCg3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr3FieldCg3Mask)|(uint32(value)<<RegisterCcgr3FieldCg3Shift))
}

const (
	RegisterCcgr3FieldCg4Shift = 8
	RegisterCcgr3FieldCg4Mask  = 0x300
)

// GetCg4 aoi1 clock (aoi1_clk_enable)
func (r *RegisterCcgr3Type) GetCg4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr3FieldCg4Mask) >> RegisterCcgr3FieldCg4Shift)
}

// SetCg4 aoi1 clock (aoi1_clk_enable)
func (r *RegisterCcgr3Type) SetCg4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr3FieldCg4Mask)|(uint32(value)<<RegisterCcgr3FieldCg4Shift))
}

const (
	RegisterCcgr3FieldCg5Shift = 10
	RegisterCcgr3FieldCg5Mask  = 0xc00
)

// GetCg5 lcdif pix clock (lcdif_pix_clk_enable)
func (r *RegisterCcgr3Type) GetCg5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr3FieldCg5Mask) >> RegisterCcgr3FieldCg5Shift)
}

// SetCg5 lcdif pix clock (lcdif_pix_clk_enable)
func (r *RegisterCcgr3Type) SetCg5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr3FieldCg5Mask)|(uint32(value)<<RegisterCcgr3FieldCg5Shift))
}

const (
	RegisterCcgr3FieldCg6Shift = 12
	RegisterCcgr3FieldCg6Mask  = 0x3000
)

// GetCg6 gpio4 clock (gpio4_clk_enable)
func (r *RegisterCcgr3Type) GetCg6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr3FieldCg6Mask) >> RegisterCcgr3FieldCg6Shift)
}

// SetCg6 gpio4 clock (gpio4_clk_enable)
func (r *RegisterCcgr3Type) SetCg6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr3FieldCg6Mask)|(uint32(value)<<RegisterCcgr3FieldCg6Shift))
}

const (
	RegisterCcgr3FieldCg7Shift = 14
	RegisterCcgr3FieldCg7Mask  = 0xc000
)

// GetCg7 ewm clocks (ewm_clk_enable)
func (r *RegisterCcgr3Type) GetCg7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr3FieldCg7Mask) >> RegisterCcgr3FieldCg7Shift)
}

// SetCg7 ewm clocks (ewm_clk_enable)
func (r *RegisterCcgr3Type) SetCg7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr3FieldCg7Mask)|(uint32(value)<<RegisterCcgr3FieldCg7Shift))
}

const (
	RegisterCcgr3FieldCg8Shift = 16
	RegisterCcgr3FieldCg8Mask  = 0x30000
)

// GetCg8 wdog1 clock (wdog1_clk_enable)
func (r *RegisterCcgr3Type) GetCg8() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr3FieldCg8Mask) >> RegisterCcgr3FieldCg8Shift)
}

// SetCg8 wdog1 clock (wdog1_clk_enable)
func (r *RegisterCcgr3Type) SetCg8(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr3FieldCg8Mask)|(uint32(value)<<RegisterCcgr3FieldCg8Shift))
}

const (
	RegisterCcgr3FieldCg9Shift = 18
	RegisterCcgr3FieldCg9Mask  = 0xc0000
)

// GetCg9 flexram clock (flexram_clk_enable)
func (r *RegisterCcgr3Type) GetCg9() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr3FieldCg9Mask) >> RegisterCcgr3FieldCg9Shift)
}

// SetCg9 flexram clock (flexram_clk_enable)
func (r *RegisterCcgr3Type) SetCg9(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr3FieldCg9Mask)|(uint32(value)<<RegisterCcgr3FieldCg9Shift))
}

const (
	RegisterCcgr3FieldCg10Shift = 20
	RegisterCcgr3FieldCg10Mask  = 0x300000
)

// GetCg10 acmp1 clocks (acmp1_clk_enable)
func (r *RegisterCcgr3Type) GetCg10() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr3FieldCg10Mask) >> RegisterCcgr3FieldCg10Shift)
}

// SetCg10 acmp1 clocks (acmp1_clk_enable)
func (r *RegisterCcgr3Type) SetCg10(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr3FieldCg10Mask)|(uint32(value)<<RegisterCcgr3FieldCg10Shift))
}

const (
	RegisterCcgr3FieldCg11Shift = 22
	RegisterCcgr3FieldCg11Mask  = 0xc00000
)

// GetCg11 acmp2 clocks (acmp2_clk_enable)
func (r *RegisterCcgr3Type) GetCg11() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr3FieldCg11Mask) >> RegisterCcgr3FieldCg11Shift)
}

// SetCg11 acmp2 clocks (acmp2_clk_enable)
func (r *RegisterCcgr3Type) SetCg11(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr3FieldCg11Mask)|(uint32(value)<<RegisterCcgr3FieldCg11Shift))
}

const (
	RegisterCcgr3FieldCg12Shift = 24
	RegisterCcgr3FieldCg12Mask  = 0x3000000
)

// GetCg12 acmp3 clocks (acmp3_clk_enable)
func (r *RegisterCcgr3Type) GetCg12() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr3FieldCg12Mask) >> RegisterCcgr3FieldCg12Shift)
}

// SetCg12 acmp3 clocks (acmp3_clk_enable)
func (r *RegisterCcgr3Type) SetCg12(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr3FieldCg12Mask)|(uint32(value)<<RegisterCcgr3FieldCg12Shift))
}

const (
	RegisterCcgr3FieldCg13Shift = 26
	RegisterCcgr3FieldCg13Mask  = 0xc000000
)

// GetCg13 acmp4 clocks (acmp4_clk_enable)
func (r *RegisterCcgr3Type) GetCg13() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr3FieldCg13Mask) >> RegisterCcgr3FieldCg13Shift)
}

// SetCg13 acmp4 clocks (acmp4_clk_enable)
func (r *RegisterCcgr3Type) SetCg13(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr3FieldCg13Mask)|(uint32(value)<<RegisterCcgr3FieldCg13Shift))
}

const (
	RegisterCcgr3FieldCg14Shift = 28
	RegisterCcgr3FieldCg14Mask  = 0x30000000
)

// GetCg14 The OCRAM clock cannot be turned off when the CM cache is running on this device.
func (r *RegisterCcgr3Type) GetCg14() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr3FieldCg14Mask) >> RegisterCcgr3FieldCg14Shift)
}

// SetCg14 The OCRAM clock cannot be turned off when the CM cache is running on this device.
func (r *RegisterCcgr3Type) SetCg14(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr3FieldCg14Mask)|(uint32(value)<<RegisterCcgr3FieldCg14Shift))
}

const (
	RegisterCcgr3FieldCg15Shift = 30
	RegisterCcgr3FieldCg15Mask  = 0xc0000000
)

// GetCg15 iomuxc_snvs_gpr clock (iomuxc_snvs_gpr_clk_enable)
func (r *RegisterCcgr3Type) GetCg15() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr3FieldCg15Mask) >> RegisterCcgr3FieldCg15Shift)
}

// SetCg15 iomuxc_snvs_gpr clock (iomuxc_snvs_gpr_clk_enable)
func (r *RegisterCcgr3Type) SetCg15(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr3FieldCg15Mask)|(uint32(value)<<RegisterCcgr3FieldCg15Shift))
}

// RegisterCcgr4Type CCM Clock Gating Register 4
type RegisterCcgr4Type uint32

func (r *RegisterCcgr4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCcgr4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCcgr4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCcgr4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCcgr4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCcgr4FieldCg0Shift = 0
	RegisterCcgr4FieldCg0Mask  = 0x3
)

// GetCg0 sim_m7 register access clock (sim_m7_mainclk_r_enable)
func (r *RegisterCcgr4Type) GetCg0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr4FieldCg0Mask) >> RegisterCcgr4FieldCg0Shift)
}

// SetCg0 sim_m7 register access clock (sim_m7_mainclk_r_enable)
func (r *RegisterCcgr4Type) SetCg0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr4FieldCg0Mask)|(uint32(value)<<RegisterCcgr4FieldCg0Shift))
}

const (
	RegisterCcgr4FieldCg1Shift = 2
	RegisterCcgr4FieldCg1Mask  = 0xc
)

// GetCg1 iomuxc clock (iomuxc_clk_enable)
func (r *RegisterCcgr4Type) GetCg1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr4FieldCg1Mask) >> RegisterCcgr4FieldCg1Shift)
}

// SetCg1 iomuxc clock (iomuxc_clk_enable)
func (r *RegisterCcgr4Type) SetCg1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr4FieldCg1Mask)|(uint32(value)<<RegisterCcgr4FieldCg1Shift))
}

const (
	RegisterCcgr4FieldCg2Shift = 4
	RegisterCcgr4FieldCg2Mask  = 0x30
)

// GetCg2 iomuxc gpr clock (iomuxc_gpr_clk_enable)
func (r *RegisterCcgr4Type) GetCg2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr4FieldCg2Mask) >> RegisterCcgr4FieldCg2Shift)
}

// SetCg2 iomuxc gpr clock (iomuxc_gpr_clk_enable)
func (r *RegisterCcgr4Type) SetCg2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr4FieldCg2Mask)|(uint32(value)<<RegisterCcgr4FieldCg2Shift))
}

const (
	RegisterCcgr4FieldCg3Shift = 6
	RegisterCcgr4FieldCg3Mask  = 0xc0
)

// GetCg3 bee clock(bee_clk_enable)
func (r *RegisterCcgr4Type) GetCg3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr4FieldCg3Mask) >> RegisterCcgr4FieldCg3Shift)
}

// SetCg3 bee clock(bee_clk_enable)
func (r *RegisterCcgr4Type) SetCg3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr4FieldCg3Mask)|(uint32(value)<<RegisterCcgr4FieldCg3Shift))
}

const (
	RegisterCcgr4FieldCg4Shift = 8
	RegisterCcgr4FieldCg4Mask  = 0x300
)

// GetCg4 sim_m7 clock (sim_m7_clk_enable)
func (r *RegisterCcgr4Type) GetCg4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr4FieldCg4Mask) >> RegisterCcgr4FieldCg4Shift)
}

// SetCg4 sim_m7 clock (sim_m7_clk_enable)
func (r *RegisterCcgr4Type) SetCg4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr4FieldCg4Mask)|(uint32(value)<<RegisterCcgr4FieldCg4Shift))
}

const (
	RegisterCcgr4FieldCg5Shift = 10
	RegisterCcgr4FieldCg5Mask  = 0xc00
)

// GetCg5 tsc_dig clock (tsc_clk_enable)
func (r *RegisterCcgr4Type) GetCg5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr4FieldCg5Mask) >> RegisterCcgr4FieldCg5Shift)
}

// SetCg5 tsc_dig clock (tsc_clk_enable)
func (r *RegisterCcgr4Type) SetCg5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr4FieldCg5Mask)|(uint32(value)<<RegisterCcgr4FieldCg5Shift))
}

const (
	RegisterCcgr4FieldCg6Shift = 12
	RegisterCcgr4FieldCg6Mask  = 0x3000
)

// GetCg6 sim_m clocks (sim_m_clk_enable)
func (r *RegisterCcgr4Type) GetCg6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr4FieldCg6Mask) >> RegisterCcgr4FieldCg6Shift)
}

// SetCg6 sim_m clocks (sim_m_clk_enable)
func (r *RegisterCcgr4Type) SetCg6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr4FieldCg6Mask)|(uint32(value)<<RegisterCcgr4FieldCg6Shift))
}

const (
	RegisterCcgr4FieldCg7Shift = 14
	RegisterCcgr4FieldCg7Mask  = 0xc000
)

// GetCg7 sim_ems clocks (sim_ems_clk_enable)
func (r *RegisterCcgr4Type) GetCg7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr4FieldCg7Mask) >> RegisterCcgr4FieldCg7Shift)
}

// SetCg7 sim_ems clocks (sim_ems_clk_enable)
func (r *RegisterCcgr4Type) SetCg7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr4FieldCg7Mask)|(uint32(value)<<RegisterCcgr4FieldCg7Shift))
}

const (
	RegisterCcgr4FieldCg8Shift = 16
	RegisterCcgr4FieldCg8Mask  = 0x30000
)

// GetCg8 pwm1 clocks (pwm1_clk_enable)
func (r *RegisterCcgr4Type) GetCg8() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr4FieldCg8Mask) >> RegisterCcgr4FieldCg8Shift)
}

// SetCg8 pwm1 clocks (pwm1_clk_enable)
func (r *RegisterCcgr4Type) SetCg8(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr4FieldCg8Mask)|(uint32(value)<<RegisterCcgr4FieldCg8Shift))
}

const (
	RegisterCcgr4FieldCg9Shift = 18
	RegisterCcgr4FieldCg9Mask  = 0xc0000
)

// GetCg9 pwm2 clocks (pwm2_clk_enable)
func (r *RegisterCcgr4Type) GetCg9() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr4FieldCg9Mask) >> RegisterCcgr4FieldCg9Shift)
}

// SetCg9 pwm2 clocks (pwm2_clk_enable)
func (r *RegisterCcgr4Type) SetCg9(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr4FieldCg9Mask)|(uint32(value)<<RegisterCcgr4FieldCg9Shift))
}

const (
	RegisterCcgr4FieldCg10Shift = 20
	RegisterCcgr4FieldCg10Mask  = 0x300000
)

// GetCg10 pwm3 clocks (pwm3_clk_enable)
func (r *RegisterCcgr4Type) GetCg10() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr4FieldCg10Mask) >> RegisterCcgr4FieldCg10Shift)
}

// SetCg10 pwm3 clocks (pwm3_clk_enable)
func (r *RegisterCcgr4Type) SetCg10(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr4FieldCg10Mask)|(uint32(value)<<RegisterCcgr4FieldCg10Shift))
}

const (
	RegisterCcgr4FieldCg11Shift = 22
	RegisterCcgr4FieldCg11Mask  = 0xc00000
)

// GetCg11 pwm4 clocks (pwm4_clk_enable)
func (r *RegisterCcgr4Type) GetCg11() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr4FieldCg11Mask) >> RegisterCcgr4FieldCg11Shift)
}

// SetCg11 pwm4 clocks (pwm4_clk_enable)
func (r *RegisterCcgr4Type) SetCg11(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr4FieldCg11Mask)|(uint32(value)<<RegisterCcgr4FieldCg11Shift))
}

const (
	RegisterCcgr4FieldCg12Shift = 24
	RegisterCcgr4FieldCg12Mask  = 0x3000000
)

// GetCg12 enc1 clocks (enc1_clk_enable)
func (r *RegisterCcgr4Type) GetCg12() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr4FieldCg12Mask) >> RegisterCcgr4FieldCg12Shift)
}

// SetCg12 enc1 clocks (enc1_clk_enable)
func (r *RegisterCcgr4Type) SetCg12(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr4FieldCg12Mask)|(uint32(value)<<RegisterCcgr4FieldCg12Shift))
}

const (
	RegisterCcgr4FieldCg13Shift = 26
	RegisterCcgr4FieldCg13Mask  = 0xc000000
)

// GetCg13 enc2 clocks (enc2_clk_enable)
func (r *RegisterCcgr4Type) GetCg13() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr4FieldCg13Mask) >> RegisterCcgr4FieldCg13Shift)
}

// SetCg13 enc2 clocks (enc2_clk_enable)
func (r *RegisterCcgr4Type) SetCg13(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr4FieldCg13Mask)|(uint32(value)<<RegisterCcgr4FieldCg13Shift))
}

const (
	RegisterCcgr4FieldCg14Shift = 28
	RegisterCcgr4FieldCg14Mask  = 0x30000000
)

// GetCg14 enc3 clocks (enc3_clk_enable)
func (r *RegisterCcgr4Type) GetCg14() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr4FieldCg14Mask) >> RegisterCcgr4FieldCg14Shift)
}

// SetCg14 enc3 clocks (enc3_clk_enable)
func (r *RegisterCcgr4Type) SetCg14(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr4FieldCg14Mask)|(uint32(value)<<RegisterCcgr4FieldCg14Shift))
}

const (
	RegisterCcgr4FieldCg15Shift = 30
	RegisterCcgr4FieldCg15Mask  = 0xc0000000
)

// GetCg15 enc4 clocks (enc4_clk_enable)
func (r *RegisterCcgr4Type) GetCg15() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr4FieldCg15Mask) >> RegisterCcgr4FieldCg15Shift)
}

// SetCg15 enc4 clocks (enc4_clk_enable)
func (r *RegisterCcgr4Type) SetCg15(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr4FieldCg15Mask)|(uint32(value)<<RegisterCcgr4FieldCg15Shift))
}

// RegisterCcgr5Type CCM Clock Gating Register 5
type RegisterCcgr5Type uint32

func (r *RegisterCcgr5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCcgr5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCcgr5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCcgr5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCcgr5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCcgr5FieldCg0Shift = 0
	RegisterCcgr5FieldCg0Mask  = 0x3
)

// GetCg0 rom clock (rom_clk_enable)
func (r *RegisterCcgr5Type) GetCg0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr5FieldCg0Mask) >> RegisterCcgr5FieldCg0Shift)
}

// SetCg0 rom clock (rom_clk_enable)
func (r *RegisterCcgr5Type) SetCg0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr5FieldCg0Mask)|(uint32(value)<<RegisterCcgr5FieldCg0Shift))
}

const (
	RegisterCcgr5FieldCg1Shift = 2
	RegisterCcgr5FieldCg1Mask  = 0xc
)

// GetCg1 flexio1 clock (flexio1_clk_enable)
func (r *RegisterCcgr5Type) GetCg1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr5FieldCg1Mask) >> RegisterCcgr5FieldCg1Shift)
}

// SetCg1 flexio1 clock (flexio1_clk_enable)
func (r *RegisterCcgr5Type) SetCg1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr5FieldCg1Mask)|(uint32(value)<<RegisterCcgr5FieldCg1Shift))
}

const (
	RegisterCcgr5FieldCg2Shift = 4
	RegisterCcgr5FieldCg2Mask  = 0x30
)

// GetCg2 wdog3 clock (wdog3_clk_enable)
func (r *RegisterCcgr5Type) GetCg2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr5FieldCg2Mask) >> RegisterCcgr5FieldCg2Shift)
}

// SetCg2 wdog3 clock (wdog3_clk_enable)
func (r *RegisterCcgr5Type) SetCg2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr5FieldCg2Mask)|(uint32(value)<<RegisterCcgr5FieldCg2Shift))
}

const (
	RegisterCcgr5FieldCg3Shift = 6
	RegisterCcgr5FieldCg3Mask  = 0xc0
)

// GetCg3 dma clock (dma_clk_enable)
func (r *RegisterCcgr5Type) GetCg3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr5FieldCg3Mask) >> RegisterCcgr5FieldCg3Shift)
}

// SetCg3 dma clock (dma_clk_enable)
func (r *RegisterCcgr5Type) SetCg3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr5FieldCg3Mask)|(uint32(value)<<RegisterCcgr5FieldCg3Shift))
}

const (
	RegisterCcgr5FieldCg4Shift = 8
	RegisterCcgr5FieldCg4Mask  = 0x300
)

// GetCg4 kpp clock (kpp_clk_enable)
func (r *RegisterCcgr5Type) GetCg4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr5FieldCg4Mask) >> RegisterCcgr5FieldCg4Shift)
}

// SetCg4 kpp clock (kpp_clk_enable)
func (r *RegisterCcgr5Type) SetCg4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr5FieldCg4Mask)|(uint32(value)<<RegisterCcgr5FieldCg4Shift))
}

const (
	RegisterCcgr5FieldCg5Shift = 10
	RegisterCcgr5FieldCg5Mask  = 0xc00
)

// GetCg5 wdog2 clock (wdog2_clk_enable)
func (r *RegisterCcgr5Type) GetCg5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr5FieldCg5Mask) >> RegisterCcgr5FieldCg5Shift)
}

// SetCg5 wdog2 clock (wdog2_clk_enable)
func (r *RegisterCcgr5Type) SetCg5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr5FieldCg5Mask)|(uint32(value)<<RegisterCcgr5FieldCg5Shift))
}

const (
	RegisterCcgr5FieldCg6Shift = 12
	RegisterCcgr5FieldCg6Mask  = 0x3000
)

// GetCg6 aipstz4 clocks (aips_tz4_clk_enable)
func (r *RegisterCcgr5Type) GetCg6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr5FieldCg6Mask) >> RegisterCcgr5FieldCg6Shift)
}

// SetCg6 aipstz4 clocks (aips_tz4_clk_enable)
func (r *RegisterCcgr5Type) SetCg6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr5FieldCg6Mask)|(uint32(value)<<RegisterCcgr5FieldCg6Shift))
}

const (
	RegisterCcgr5FieldCg7Shift = 14
	RegisterCcgr5FieldCg7Mask  = 0xc000
)

// GetCg7 spdif clock (spdif_clk_enable)
func (r *RegisterCcgr5Type) GetCg7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr5FieldCg7Mask) >> RegisterCcgr5FieldCg7Shift)
}

// SetCg7 spdif clock (spdif_clk_enable)
func (r *RegisterCcgr5Type) SetCg7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr5FieldCg7Mask)|(uint32(value)<<RegisterCcgr5FieldCg7Shift))
}

const (
	RegisterCcgr5FieldCg8Shift = 16
	RegisterCcgr5FieldCg8Mask  = 0x30000
)

// GetCg8 sim_main clock (sim_main_clk_enable)
func (r *RegisterCcgr5Type) GetCg8() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr5FieldCg8Mask) >> RegisterCcgr5FieldCg8Shift)
}

// SetCg8 sim_main clock (sim_main_clk_enable)
func (r *RegisterCcgr5Type) SetCg8(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr5FieldCg8Mask)|(uint32(value)<<RegisterCcgr5FieldCg8Shift))
}

const (
	RegisterCcgr5FieldCg9Shift = 18
	RegisterCcgr5FieldCg9Mask  = 0xc0000
)

// GetCg9 sai1 clock (sai1_clk_enable)
func (r *RegisterCcgr5Type) GetCg9() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr5FieldCg9Mask) >> RegisterCcgr5FieldCg9Shift)
}

// SetCg9 sai1 clock (sai1_clk_enable)
func (r *RegisterCcgr5Type) SetCg9(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr5FieldCg9Mask)|(uint32(value)<<RegisterCcgr5FieldCg9Shift))
}

const (
	RegisterCcgr5FieldCg10Shift = 20
	RegisterCcgr5FieldCg10Mask  = 0x300000
)

// GetCg10 sai2 clock (sai2_clk_enable)
func (r *RegisterCcgr5Type) GetCg10() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr5FieldCg10Mask) >> RegisterCcgr5FieldCg10Shift)
}

// SetCg10 sai2 clock (sai2_clk_enable)
func (r *RegisterCcgr5Type) SetCg10(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr5FieldCg10Mask)|(uint32(value)<<RegisterCcgr5FieldCg10Shift))
}

const (
	RegisterCcgr5FieldCg11Shift = 22
	RegisterCcgr5FieldCg11Mask  = 0xc00000
)

// GetCg11 sai3 clock (sai3_clk_enable)
func (r *RegisterCcgr5Type) GetCg11() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr5FieldCg11Mask) >> RegisterCcgr5FieldCg11Shift)
}

// SetCg11 sai3 clock (sai3_clk_enable)
func (r *RegisterCcgr5Type) SetCg11(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr5FieldCg11Mask)|(uint32(value)<<RegisterCcgr5FieldCg11Shift))
}

const (
	RegisterCcgr5FieldCg12Shift = 24
	RegisterCcgr5FieldCg12Mask  = 0x3000000
)

// GetCg12 lpuart1 clock (lpuart1_clk_enable)
func (r *RegisterCcgr5Type) GetCg12() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr5FieldCg12Mask) >> RegisterCcgr5FieldCg12Shift)
}

// SetCg12 lpuart1 clock (lpuart1_clk_enable)
func (r *RegisterCcgr5Type) SetCg12(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr5FieldCg12Mask)|(uint32(value)<<RegisterCcgr5FieldCg12Shift))
}

const (
	RegisterCcgr5FieldCg13Shift = 26
	RegisterCcgr5FieldCg13Mask  = 0xc000000
)

// GetCg13 lpuart7 clock (lpuart7_clk_enable)
func (r *RegisterCcgr5Type) GetCg13() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr5FieldCg13Mask) >> RegisterCcgr5FieldCg13Shift)
}

// SetCg13 lpuart7 clock (lpuart7_clk_enable)
func (r *RegisterCcgr5Type) SetCg13(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr5FieldCg13Mask)|(uint32(value)<<RegisterCcgr5FieldCg13Shift))
}

const (
	RegisterCcgr5FieldCg14Shift = 28
	RegisterCcgr5FieldCg14Mask  = 0x30000000
)

// GetCg14 snvs_hp clock (snvs_hp_clk_enable)
func (r *RegisterCcgr5Type) GetCg14() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr5FieldCg14Mask) >> RegisterCcgr5FieldCg14Shift)
}

// SetCg14 snvs_hp clock (snvs_hp_clk_enable)
func (r *RegisterCcgr5Type) SetCg14(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr5FieldCg14Mask)|(uint32(value)<<RegisterCcgr5FieldCg14Shift))
}

const (
	RegisterCcgr5FieldCg15Shift = 30
	RegisterCcgr5FieldCg15Mask  = 0xc0000000
)

// GetCg15 snvs_lp clock (snvs_lp_clk_enable)
func (r *RegisterCcgr5Type) GetCg15() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr5FieldCg15Mask) >> RegisterCcgr5FieldCg15Shift)
}

// SetCg15 snvs_lp clock (snvs_lp_clk_enable)
func (r *RegisterCcgr5Type) SetCg15(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr5FieldCg15Mask)|(uint32(value)<<RegisterCcgr5FieldCg15Shift))
}

// RegisterCcgr6Type CCM Clock Gating Register 6
type RegisterCcgr6Type uint32

func (r *RegisterCcgr6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCcgr6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCcgr6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCcgr6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCcgr6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCcgr6FieldCg0Shift = 0
	RegisterCcgr6FieldCg0Mask  = 0x3
)

// GetCg0 usboh3 clock (usboh3_clk_enable)
func (r *RegisterCcgr6Type) GetCg0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr6FieldCg0Mask) >> RegisterCcgr6FieldCg0Shift)
}

// SetCg0 usboh3 clock (usboh3_clk_enable)
func (r *RegisterCcgr6Type) SetCg0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr6FieldCg0Mask)|(uint32(value)<<RegisterCcgr6FieldCg0Shift))
}

const (
	RegisterCcgr6FieldCg1Shift = 2
	RegisterCcgr6FieldCg1Mask  = 0xc
)

// GetCg1 usdhc1 clocks (usdhc1_clk_enable)
func (r *RegisterCcgr6Type) GetCg1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr6FieldCg1Mask) >> RegisterCcgr6FieldCg1Shift)
}

// SetCg1 usdhc1 clocks (usdhc1_clk_enable)
func (r *RegisterCcgr6Type) SetCg1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr6FieldCg1Mask)|(uint32(value)<<RegisterCcgr6FieldCg1Shift))
}

const (
	RegisterCcgr6FieldCg2Shift = 4
	RegisterCcgr6FieldCg2Mask  = 0x30
)

// GetCg2 usdhc2 clocks (usdhc2_clk_enable)
func (r *RegisterCcgr6Type) GetCg2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr6FieldCg2Mask) >> RegisterCcgr6FieldCg2Shift)
}

// SetCg2 usdhc2 clocks (usdhc2_clk_enable)
func (r *RegisterCcgr6Type) SetCg2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr6FieldCg2Mask)|(uint32(value)<<RegisterCcgr6FieldCg2Shift))
}

const (
	RegisterCcgr6FieldCg3Shift = 6
	RegisterCcgr6FieldCg3Mask  = 0xc0
)

// GetCg3 dcdc clocks (dcdc_clk_enable)
func (r *RegisterCcgr6Type) GetCg3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr6FieldCg3Mask) >> RegisterCcgr6FieldCg3Shift)
}

// SetCg3 dcdc clocks (dcdc_clk_enable)
func (r *RegisterCcgr6Type) SetCg3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr6FieldCg3Mask)|(uint32(value)<<RegisterCcgr6FieldCg3Shift))
}

const (
	RegisterCcgr6FieldCg4Shift = 8
	RegisterCcgr6FieldCg4Mask  = 0x300
)

// GetCg4 ipmux4 clock (ipmux4_clk_enable)
func (r *RegisterCcgr6Type) GetCg4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr6FieldCg4Mask) >> RegisterCcgr6FieldCg4Shift)
}

// SetCg4 ipmux4 clock (ipmux4_clk_enable)
func (r *RegisterCcgr6Type) SetCg4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr6FieldCg4Mask)|(uint32(value)<<RegisterCcgr6FieldCg4Shift))
}

const (
	RegisterCcgr6FieldCg5Shift = 10
	RegisterCcgr6FieldCg5Mask  = 0xc00
)

// GetCg5 flexspi clocks (flexspi_clk_enable) sim_ems_clk_enable must also be cleared, when flexspi_clk_enable is cleared
func (r *RegisterCcgr6Type) GetCg5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr6FieldCg5Mask) >> RegisterCcgr6FieldCg5Shift)
}

// SetCg5 flexspi clocks (flexspi_clk_enable) sim_ems_clk_enable must also be cleared, when flexspi_clk_enable is cleared
func (r *RegisterCcgr6Type) SetCg5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr6FieldCg5Mask)|(uint32(value)<<RegisterCcgr6FieldCg5Shift))
}

const (
	RegisterCcgr6FieldCg6Shift = 12
	RegisterCcgr6FieldCg6Mask  = 0x3000
)

// GetCg6 trng clock (trng_clk_enable)
func (r *RegisterCcgr6Type) GetCg6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr6FieldCg6Mask) >> RegisterCcgr6FieldCg6Shift)
}

// SetCg6 trng clock (trng_clk_enable)
func (r *RegisterCcgr6Type) SetCg6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr6FieldCg6Mask)|(uint32(value)<<RegisterCcgr6FieldCg6Shift))
}

const (
	RegisterCcgr6FieldCg7Shift = 14
	RegisterCcgr6FieldCg7Mask  = 0xc000
)

// GetCg7 lpuart8 clocks (lpuart8_clk_enable)
func (r *RegisterCcgr6Type) GetCg7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr6FieldCg7Mask) >> RegisterCcgr6FieldCg7Shift)
}

// SetCg7 lpuart8 clocks (lpuart8_clk_enable)
func (r *RegisterCcgr6Type) SetCg7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr6FieldCg7Mask)|(uint32(value)<<RegisterCcgr6FieldCg7Shift))
}

const (
	RegisterCcgr6FieldCg8Shift = 16
	RegisterCcgr6FieldCg8Mask  = 0x30000
)

// GetCg8 timer4 clocks (timer4_clk_enable)
func (r *RegisterCcgr6Type) GetCg8() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr6FieldCg8Mask) >> RegisterCcgr6FieldCg8Shift)
}

// SetCg8 timer4 clocks (timer4_clk_enable)
func (r *RegisterCcgr6Type) SetCg8(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr6FieldCg8Mask)|(uint32(value)<<RegisterCcgr6FieldCg8Shift))
}

const (
	RegisterCcgr6FieldCg9Shift = 18
	RegisterCcgr6FieldCg9Mask  = 0xc0000
)

// GetCg9 aips_tz3 clock (aips_tz3_clk_enable)
func (r *RegisterCcgr6Type) GetCg9() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr6FieldCg9Mask) >> RegisterCcgr6FieldCg9Shift)
}

// SetCg9 aips_tz3 clock (aips_tz3_clk_enable)
func (r *RegisterCcgr6Type) SetCg9(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr6FieldCg9Mask)|(uint32(value)<<RegisterCcgr6FieldCg9Shift))
}

const (
	RegisterCcgr6FieldCg10Shift = 20
	RegisterCcgr6FieldCg10Mask  = 0x300000
)

// GetCg10 sim_axbs_p_clk_enable
func (r *RegisterCcgr6Type) GetCg10() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr6FieldCg10Mask) >> RegisterCcgr6FieldCg10Shift)
}

// SetCg10 sim_axbs_p_clk_enable
func (r *RegisterCcgr6Type) SetCg10(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr6FieldCg10Mask)|(uint32(value)<<RegisterCcgr6FieldCg10Shift))
}

const (
	RegisterCcgr6FieldCg11Shift = 22
	RegisterCcgr6FieldCg11Mask  = 0xc00000
)

// GetCg11 anadig clocks (anadig_clk_enable)
func (r *RegisterCcgr6Type) GetCg11() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr6FieldCg11Mask) >> RegisterCcgr6FieldCg11Shift)
}

// SetCg11 anadig clocks (anadig_clk_enable)
func (r *RegisterCcgr6Type) SetCg11(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr6FieldCg11Mask)|(uint32(value)<<RegisterCcgr6FieldCg11Shift))
}

const (
	RegisterCcgr6FieldCg12Shift = 24
	RegisterCcgr6FieldCg12Mask  = 0x3000000
)

// GetCg12 lpi2c4 serial clock (lpi2c4_serial_clk_enable)
func (r *RegisterCcgr6Type) GetCg12() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr6FieldCg12Mask) >> RegisterCcgr6FieldCg12Shift)
}

// SetCg12 lpi2c4 serial clock (lpi2c4_serial_clk_enable)
func (r *RegisterCcgr6Type) SetCg12(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr6FieldCg12Mask)|(uint32(value)<<RegisterCcgr6FieldCg12Shift))
}

const (
	RegisterCcgr6FieldCg13Shift = 26
	RegisterCcgr6FieldCg13Mask  = 0xc000000
)

// GetCg13 timer1 clocks (timer1_clk_enable)
func (r *RegisterCcgr6Type) GetCg13() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr6FieldCg13Mask) >> RegisterCcgr6FieldCg13Shift)
}

// SetCg13 timer1 clocks (timer1_clk_enable)
func (r *RegisterCcgr6Type) SetCg13(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr6FieldCg13Mask)|(uint32(value)<<RegisterCcgr6FieldCg13Shift))
}

const (
	RegisterCcgr6FieldCg14Shift = 28
	RegisterCcgr6FieldCg14Mask  = 0x30000000
)

// GetCg14 timer2 clocks (timer2_clk_enable)
func (r *RegisterCcgr6Type) GetCg14() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr6FieldCg14Mask) >> RegisterCcgr6FieldCg14Shift)
}

// SetCg14 timer2 clocks (timer2_clk_enable)
func (r *RegisterCcgr6Type) SetCg14(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr6FieldCg14Mask)|(uint32(value)<<RegisterCcgr6FieldCg14Shift))
}

const (
	RegisterCcgr6FieldCg15Shift = 30
	RegisterCcgr6FieldCg15Mask  = 0xc0000000
)

// GetCg15 timer3 clocks (timer3_clk_enable)
func (r *RegisterCcgr6Type) GetCg15() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr6FieldCg15Mask) >> RegisterCcgr6FieldCg15Shift)
}

// SetCg15 timer3 clocks (timer3_clk_enable)
func (r *RegisterCcgr6Type) SetCg15(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr6FieldCg15Mask)|(uint32(value)<<RegisterCcgr6FieldCg15Shift))
}

// RegisterCcgr7Type CCM Clock Gating Register 7
type RegisterCcgr7Type uint32

func (r *RegisterCcgr7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCcgr7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCcgr7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCcgr7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCcgr7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCcgr7FieldCg0Shift = 0
	RegisterCcgr7FieldCg0Mask  = 0x3
)

// GetCg0 enet2_clk_enable
func (r *RegisterCcgr7Type) GetCg0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr7FieldCg0Mask) >> RegisterCcgr7FieldCg0Shift)
}

// SetCg0 enet2_clk_enable
func (r *RegisterCcgr7Type) SetCg0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr7FieldCg0Mask)|(uint32(value)<<RegisterCcgr7FieldCg0Shift))
}

const (
	RegisterCcgr7FieldCg1Shift = 2
	RegisterCcgr7FieldCg1Mask  = 0xc
)

// GetCg1 flexspi2_clk_enable
func (r *RegisterCcgr7Type) GetCg1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr7FieldCg1Mask) >> RegisterCcgr7FieldCg1Shift)
}

// SetCg1 flexspi2_clk_enable
func (r *RegisterCcgr7Type) SetCg1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr7FieldCg1Mask)|(uint32(value)<<RegisterCcgr7FieldCg1Shift))
}

const (
	RegisterCcgr7FieldCg2Shift = 4
	RegisterCcgr7FieldCg2Mask  = 0x30
)

// GetCg2 axbs_l_clk_enable
func (r *RegisterCcgr7Type) GetCg2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr7FieldCg2Mask) >> RegisterCcgr7FieldCg2Shift)
}

// SetCg2 axbs_l_clk_enable
func (r *RegisterCcgr7Type) SetCg2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr7FieldCg2Mask)|(uint32(value)<<RegisterCcgr7FieldCg2Shift))
}

const (
	RegisterCcgr7FieldCg3Shift = 6
	RegisterCcgr7FieldCg3Mask  = 0xc0
)

// GetCg3 can3_clk_enable
func (r *RegisterCcgr7Type) GetCg3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr7FieldCg3Mask) >> RegisterCcgr7FieldCg3Shift)
}

// SetCg3 can3_clk_enable
func (r *RegisterCcgr7Type) SetCg3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr7FieldCg3Mask)|(uint32(value)<<RegisterCcgr7FieldCg3Shift))
}

const (
	RegisterCcgr7FieldCg4Shift = 8
	RegisterCcgr7FieldCg4Mask  = 0x300
)

// GetCg4 can3_serial_clk_enable
func (r *RegisterCcgr7Type) GetCg4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr7FieldCg4Mask) >> RegisterCcgr7FieldCg4Shift)
}

// SetCg4 can3_serial_clk_enable
func (r *RegisterCcgr7Type) SetCg4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr7FieldCg4Mask)|(uint32(value)<<RegisterCcgr7FieldCg4Shift))
}

const (
	RegisterCcgr7FieldCg5Shift = 10
	RegisterCcgr7FieldCg5Mask  = 0xc00
)

// GetCg5 aips_lite_clk_enable
func (r *RegisterCcgr7Type) GetCg5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr7FieldCg5Mask) >> RegisterCcgr7FieldCg5Shift)
}

// SetCg5 aips_lite_clk_enable
func (r *RegisterCcgr7Type) SetCg5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr7FieldCg5Mask)|(uint32(value)<<RegisterCcgr7FieldCg5Shift))
}

const (
	RegisterCcgr7FieldCg6Shift = 12
	RegisterCcgr7FieldCg6Mask  = 0x3000
)

// GetCg6 flexio3_clk_enable
func (r *RegisterCcgr7Type) GetCg6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCcgr7FieldCg6Mask) >> RegisterCcgr7FieldCg6Shift)
}

// SetCg6 flexio3_clk_enable
func (r *RegisterCcgr7Type) SetCg6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcgr7FieldCg6Mask)|(uint32(value)<<RegisterCcgr7FieldCg6Shift))
}

// RegisterCmeorType CCM Module Enable Overide Register
type RegisterCmeorType uint32

func (r *RegisterCmeorType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmeorType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmeorType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmeorType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmeorType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCmeorFieldMod_en_ov_gptEnumType bool

const (
	// RegisterCmeorFieldModenovgptEnumMod_en_ov_gpt_0 don't override module enable signal
	RegisterCmeorFieldModenovgptEnumMod_en_ov_gpt_0 RegisterCmeorFieldMod_en_ov_gptEnumType = false

	// RegisterCmeorFieldModenovgptEnumMod_en_ov_gpt_1 override module enable signal
	RegisterCmeorFieldModenovgptEnumMod_en_ov_gpt_1 RegisterCmeorFieldMod_en_ov_gptEnumType = true

	RegisterCmeorFieldModenovgptShift = 5
	RegisterCmeorFieldModenovgptMask  = 0x20
)

// GetModenovgpt Overide clock enable signal from GPT - clock will not be gated based on GPT's signal 'ipg_enable_clk'
func (r *RegisterCmeorType) GetModenovgpt() RegisterCmeorFieldMod_en_ov_gptEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmeorFieldModenovgptMask) != 0
}

// SetModenovgpt Overide clock enable signal from GPT - clock will not be gated based on GPT's signal 'ipg_enable_clk'
func (r *RegisterCmeorType) SetModenovgpt(value RegisterCmeorFieldMod_en_ov_gptEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmeorFieldModenovgptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmeorFieldModenovgptMask)
	}
}

type RegisterCmeorFieldMod_en_ov_pitEnumType bool

const (
	// RegisterCmeorFieldModenovpitEnumMod_en_ov_pit_0 don't override module enable signal
	RegisterCmeorFieldModenovpitEnumMod_en_ov_pit_0 RegisterCmeorFieldMod_en_ov_pitEnumType = false

	// RegisterCmeorFieldModenovpitEnumMod_en_ov_pit_1 override module enable signal
	RegisterCmeorFieldModenovpitEnumMod_en_ov_pit_1 RegisterCmeorFieldMod_en_ov_pitEnumType = true

	RegisterCmeorFieldModenovpitShift = 6
	RegisterCmeorFieldModenovpitMask  = 0x40
)

// GetModenovpit Overide clock enable signal from PIT - clock will not be gated based on PIT's signal 'ipg_enable_clk'
func (r *RegisterCmeorType) GetModenovpit() RegisterCmeorFieldMod_en_ov_pitEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmeorFieldModenovpitMask) != 0
}

// SetModenovpit Overide clock enable signal from PIT - clock will not be gated based on PIT's signal 'ipg_enable_clk'
func (r *RegisterCmeorType) SetModenovpit(value RegisterCmeorFieldMod_en_ov_pitEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmeorFieldModenovpitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmeorFieldModenovpitMask)
	}
}

type RegisterCmeorFieldMod_en_usdhcEnumType bool

const (
	// RegisterCmeorFieldModenusdhcEnumMod_en_usdhc_0 don't override module enable signal
	RegisterCmeorFieldModenusdhcEnumMod_en_usdhc_0 RegisterCmeorFieldMod_en_usdhcEnumType = false

	// RegisterCmeorFieldModenusdhcEnumMod_en_usdhc_1 override module enable signal
	RegisterCmeorFieldModenusdhcEnumMod_en_usdhc_1 RegisterCmeorFieldMod_en_usdhcEnumType = true

	RegisterCmeorFieldModenusdhcShift = 7
	RegisterCmeorFieldModenusdhcMask  = 0x80
)

// GetModenusdhc overide clock enable signal from USDHC.
func (r *RegisterCmeorType) GetModenusdhc() RegisterCmeorFieldMod_en_usdhcEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmeorFieldModenusdhcMask) != 0
}

// SetModenusdhc overide clock enable signal from USDHC.
func (r *RegisterCmeorType) SetModenusdhc(value RegisterCmeorFieldMod_en_usdhcEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmeorFieldModenusdhcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmeorFieldModenusdhcMask)
	}
}

type RegisterCmeorFieldMod_en_ov_trngEnumType bool

const (
	// RegisterCmeorFieldModenovtrngEnumMod_en_ov_trng_0 don't override module enable signal
	RegisterCmeorFieldModenovtrngEnumMod_en_ov_trng_0 RegisterCmeorFieldMod_en_ov_trngEnumType = false

	// RegisterCmeorFieldModenovtrngEnumMod_en_ov_trng_1 override module enable signal
	RegisterCmeorFieldModenovtrngEnumMod_en_ov_trng_1 RegisterCmeorFieldMod_en_ov_trngEnumType = true

	RegisterCmeorFieldModenovtrngShift = 9
	RegisterCmeorFieldModenovtrngMask  = 0x200
)

// GetModenovtrng Overide clock enable signal from TRNG
func (r *RegisterCmeorType) GetModenovtrng() RegisterCmeorFieldMod_en_ov_trngEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmeorFieldModenovtrngMask) != 0
}

// SetModenovtrng Overide clock enable signal from TRNG
func (r *RegisterCmeorType) SetModenovtrng(value RegisterCmeorFieldMod_en_ov_trngEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmeorFieldModenovtrngMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmeorFieldModenovtrngMask)
	}
}

type RegisterCmeorFieldMod_en_ov_canfd_cpiEnumType bool

const (
	// RegisterCmeorFieldModenovcanfdcpiEnumMod_en_ov_canfd_cpi_0 don't override module enable signal
	RegisterCmeorFieldModenovcanfdcpiEnumMod_en_ov_canfd_cpi_0 RegisterCmeorFieldMod_en_ov_canfd_cpiEnumType = false

	// RegisterCmeorFieldModenovcanfdcpiEnumMod_en_ov_canfd_cpi_1 override module enable signal
	RegisterCmeorFieldModenovcanfdcpiEnumMod_en_ov_canfd_cpi_1 RegisterCmeorFieldMod_en_ov_canfd_cpiEnumType = true

	RegisterCmeorFieldModenovcanfdcpiShift = 10
	RegisterCmeorFieldModenovcanfdcpiMask  = 0x400
)

// GetModenovcanfdcpi Overide clock enable signal from FlexCAN3(CANFD) - clock will not be gated based on CAN's signal 'enable_clk_cpi'
func (r *RegisterCmeorType) GetModenovcanfdcpi() RegisterCmeorFieldMod_en_ov_canfd_cpiEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmeorFieldModenovcanfdcpiMask) != 0
}

// SetModenovcanfdcpi Overide clock enable signal from FlexCAN3(CANFD) - clock will not be gated based on CAN's signal 'enable_clk_cpi'
func (r *RegisterCmeorType) SetModenovcanfdcpi(value RegisterCmeorFieldMod_en_ov_canfd_cpiEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmeorFieldModenovcanfdcpiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmeorFieldModenovcanfdcpiMask)
	}
}

type RegisterCmeorFieldMod_en_ov_can2_cpiEnumType bool

const (
	// RegisterCmeorFieldModenovcan2cpiEnumMod_en_ov_can2_cpi_0 don't override module enable signal
	RegisterCmeorFieldModenovcan2cpiEnumMod_en_ov_can2_cpi_0 RegisterCmeorFieldMod_en_ov_can2_cpiEnumType = false

	// RegisterCmeorFieldModenovcan2cpiEnumMod_en_ov_can2_cpi_1 override module enable signal
	RegisterCmeorFieldModenovcan2cpiEnumMod_en_ov_can2_cpi_1 RegisterCmeorFieldMod_en_ov_can2_cpiEnumType = true

	RegisterCmeorFieldModenovcan2cpiShift = 28
	RegisterCmeorFieldModenovcan2cpiMask  = 0x10000000
)

// GetModenovcan2cpi Overide clock enable signal from CAN2 - clock will not be gated based on CAN's signal 'enable_clk_cpi'
func (r *RegisterCmeorType) GetModenovcan2cpi() RegisterCmeorFieldMod_en_ov_can2_cpiEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmeorFieldModenovcan2cpiMask) != 0
}

// SetModenovcan2cpi Overide clock enable signal from CAN2 - clock will not be gated based on CAN's signal 'enable_clk_cpi'
func (r *RegisterCmeorType) SetModenovcan2cpi(value RegisterCmeorFieldMod_en_ov_can2_cpiEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmeorFieldModenovcan2cpiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmeorFieldModenovcan2cpiMask)
	}
}

type RegisterCmeorFieldMod_en_ov_can1_cpiEnumType bool

const (
	// RegisterCmeorFieldModenovcan1cpiEnumMod_en_ov_can1_cpi_0 don't overide module enable signal
	RegisterCmeorFieldModenovcan1cpiEnumMod_en_ov_can1_cpi_0 RegisterCmeorFieldMod_en_ov_can1_cpiEnumType = false

	// RegisterCmeorFieldModenovcan1cpiEnumMod_en_ov_can1_cpi_1 overide module enable signal
	RegisterCmeorFieldModenovcan1cpiEnumMod_en_ov_can1_cpi_1 RegisterCmeorFieldMod_en_ov_can1_cpiEnumType = true

	RegisterCmeorFieldModenovcan1cpiShift = 30
	RegisterCmeorFieldModenovcan1cpiMask  = 0x40000000
)

// GetModenovcan1cpi Overide clock enable signal from CAN1 - clock will not be gated based on CAN's signal 'enable_clk_cpi'
func (r *RegisterCmeorType) GetModenovcan1cpi() RegisterCmeorFieldMod_en_ov_can1_cpiEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmeorFieldModenovcan1cpiMask) != 0
}

// SetModenovcan1cpi Overide clock enable signal from CAN1 - clock will not be gated based on CAN's signal 'enable_clk_cpi'
func (r *RegisterCmeorType) SetModenovcan1cpi(value RegisterCmeorFieldMod_en_ov_can1_cpiEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmeorFieldModenovcan1cpiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmeorFieldModenovcan1cpiMask)
	}
}
