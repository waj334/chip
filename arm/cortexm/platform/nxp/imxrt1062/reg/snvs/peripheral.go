//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package snvs

import (
	"unsafe"
	"volatile"
)

var (
	Snvs = (*_snvs)(unsafe.Pointer(uintptr(0x400d4000)))
)

type _snvs struct {
	Hplr              RegisterHplrType
	Hpcomr            RegisterHpcomrType
	Hpcr              RegisterHpcrType
	Hpsicr            RegisterHpsicrType
	Hpsvcr            RegisterHpsvcrType
	Hpsr              RegisterHpsrType
	Hpsvsr            RegisterHpsvsrType
	Hphacivr          RegisterHphacivrType
	Hphacr            RegisterHphacrType
	Hprtcmr           RegisterHprtcmrType
	Hprtclr           RegisterHprtclrType
	Hptamr            RegisterHptamrType
	Hptalr            RegisterHptalrType
	Lplr              RegisterLplrType
	Lpcr              RegisterLpcrType
	Lpmkcr            RegisterLpmkcrType
	Lpsvcr            RegisterLpsvcrType
	_                 [4]byte
	Lptdcr            RegisterLptdcrType
	Lpsr              RegisterLpsrType
	Lpsrtcmr          RegisterLpsrtcmrType
	Lpsrtclr          RegisterLpsrtclrType
	Lptar             RegisterLptarType
	Lpsmcmr           RegisterLpsmcmrType
	Lpsmclr           RegisterLpsmclrType
	Lppgdr            RegisterLppgdrType
	Lpgpr0legacyalias RegisterLpgpr0legacyaliasType
	Lpzmkr            [8]RegisterLpzmkrType
	_                 [4]byte
	Lpgpralias        [4]RegisterLpgpraliasType
	_                 [96]byte
	Lpgpr             [8]RegisterLpgprType
	_                 [2776]byte
	Hpvidr1           RegisterHpvidr1Type
	Hpvidr2           RegisterHpvidr2Type
}

// RegisterHplrType SNVS_HP Lock Register
type RegisterHplrType uint32

func (r *RegisterHplrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHplrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHplrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHplrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHplrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterHplrFieldZmk_wslEnumType bool

const (
	// RegisterHplrFieldZmkwslEnumZmk_wsl_0 Write access is allowed
	RegisterHplrFieldZmkwslEnumZmk_wsl_0 RegisterHplrFieldZmk_wslEnumType = false

	// RegisterHplrFieldZmkwslEnumZmk_wsl_1 Write access is not allowed
	RegisterHplrFieldZmkwslEnumZmk_wsl_1 RegisterHplrFieldZmk_wslEnumType = true

	RegisterHplrFieldZmkwslShift = 0
	RegisterHplrFieldZmkwslMask  = 0x1
)

// GetZmkwsl Zeroizable Master Key Write Soft Lock When set, prevents any writes (software and hardware) to the ZMK registers and the ZMK_HWP, ZMK_VAL, and ZMK_ECC_EN fields of the LPMKCR
func (r *RegisterHplrType) GetZmkwsl() RegisterHplrFieldZmk_wslEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHplrFieldZmkwslMask) != 0
}

// SetZmkwsl Zeroizable Master Key Write Soft Lock When set, prevents any writes (software and hardware) to the ZMK registers and the ZMK_HWP, ZMK_VAL, and ZMK_ECC_EN fields of the LPMKCR
func (r *RegisterHplrType) SetZmkwsl(value RegisterHplrFieldZmk_wslEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHplrFieldZmkwslMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHplrFieldZmkwslMask)
	}
}

type RegisterHplrFieldZmk_rslEnumType bool

const (
	// RegisterHplrFieldZmkrslEnumZmk_rsl_0 Read access is allowed (only in software Programming mode)
	RegisterHplrFieldZmkrslEnumZmk_rsl_0 RegisterHplrFieldZmk_rslEnumType = false

	// RegisterHplrFieldZmkrslEnumZmk_rsl_1 Read access is not allowed
	RegisterHplrFieldZmkrslEnumZmk_rsl_1 RegisterHplrFieldZmk_rslEnumType = true

	RegisterHplrFieldZmkrslShift = 1
	RegisterHplrFieldZmkrslMask  = 0x2
)

// GetZmkrsl Zeroizable Master Key Read Soft Lock When set, prevents any software reads to the ZMK Registers and ZMK_ECC_VALUE field of the LPMKCR
func (r *RegisterHplrType) GetZmkrsl() RegisterHplrFieldZmk_rslEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHplrFieldZmkrslMask) != 0
}

// SetZmkrsl Zeroizable Master Key Read Soft Lock When set, prevents any software reads to the ZMK Registers and ZMK_ECC_VALUE field of the LPMKCR
func (r *RegisterHplrType) SetZmkrsl(value RegisterHplrFieldZmk_rslEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHplrFieldZmkrslMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHplrFieldZmkrslMask)
	}
}

type RegisterHplrFieldSrtc_slEnumType bool

const (
	// RegisterHplrFieldSrtcslEnumSrtc_sl_0 Write access is allowed
	RegisterHplrFieldSrtcslEnumSrtc_sl_0 RegisterHplrFieldSrtc_slEnumType = false

	// RegisterHplrFieldSrtcslEnumSrtc_sl_1 Write access is not allowed
	RegisterHplrFieldSrtcslEnumSrtc_sl_1 RegisterHplrFieldSrtc_slEnumType = true

	RegisterHplrFieldSrtcslShift = 2
	RegisterHplrFieldSrtcslMask  = 0x4
)

// GetSrtcsl Secure Real Time Counter Soft Lock When set, prevents any writes to the SRTC Registers, SRTC_ENV, and SRTC_INV_EN bits
func (r *RegisterHplrType) GetSrtcsl() RegisterHplrFieldSrtc_slEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHplrFieldSrtcslMask) != 0
}

// SetSrtcsl Secure Real Time Counter Soft Lock When set, prevents any writes to the SRTC Registers, SRTC_ENV, and SRTC_INV_EN bits
func (r *RegisterHplrType) SetSrtcsl(value RegisterHplrFieldSrtc_slEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHplrFieldSrtcslMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHplrFieldSrtcslMask)
	}
}

type RegisterHplrFieldLpcalb_slEnumType bool

const (
	// RegisterHplrFieldLpcalbslEnumLpcalb_sl_0 Write access is allowed
	RegisterHplrFieldLpcalbslEnumLpcalb_sl_0 RegisterHplrFieldLpcalb_slEnumType = false

	// RegisterHplrFieldLpcalbslEnumLpcalb_sl_1 Write access is not allowed
	RegisterHplrFieldLpcalbslEnumLpcalb_sl_1 RegisterHplrFieldLpcalb_slEnumType = true

	RegisterHplrFieldLpcalbslShift = 3
	RegisterHplrFieldLpcalbslMask  = 0x8
)

// GetLpcalbsl LP Calibration Soft Lock When set, prevents any writes to the LP Calibration Value (LPCALB_VAL) and LP Calibration Enable (LPCALB_EN)
func (r *RegisterHplrType) GetLpcalbsl() RegisterHplrFieldLpcalb_slEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHplrFieldLpcalbslMask) != 0
}

// SetLpcalbsl LP Calibration Soft Lock When set, prevents any writes to the LP Calibration Value (LPCALB_VAL) and LP Calibration Enable (LPCALB_EN)
func (r *RegisterHplrType) SetLpcalbsl(value RegisterHplrFieldLpcalb_slEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHplrFieldLpcalbslMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHplrFieldLpcalbslMask)
	}
}

type RegisterHplrFieldMc_slEnumType bool

const (
	// RegisterHplrFieldMcslEnumMc_sl_0 Write access (increment) is allowed
	RegisterHplrFieldMcslEnumMc_sl_0 RegisterHplrFieldMc_slEnumType = false

	// RegisterHplrFieldMcslEnumMc_sl_1 Write access (increment) is not allowed
	RegisterHplrFieldMcslEnumMc_sl_1 RegisterHplrFieldMc_slEnumType = true

	RegisterHplrFieldMcslShift = 4
	RegisterHplrFieldMcslMask  = 0x10
)

// GetMcsl Monotonic Counter Soft Lock When set, prevents any writes (increments) to the MC Registers and MC_ENV bit
func (r *RegisterHplrType) GetMcsl() RegisterHplrFieldMc_slEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHplrFieldMcslMask) != 0
}

// SetMcsl Monotonic Counter Soft Lock When set, prevents any writes (increments) to the MC Registers and MC_ENV bit
func (r *RegisterHplrType) SetMcsl(value RegisterHplrFieldMc_slEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHplrFieldMcslMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHplrFieldMcslMask)
	}
}

type RegisterHplrFieldGpr_slEnumType bool

const (
	// RegisterHplrFieldGprslEnumGpr_sl_0 Write access is allowed
	RegisterHplrFieldGprslEnumGpr_sl_0 RegisterHplrFieldGpr_slEnumType = false

	// RegisterHplrFieldGprslEnumGpr_sl_1 Write access is not allowed
	RegisterHplrFieldGprslEnumGpr_sl_1 RegisterHplrFieldGpr_slEnumType = true

	RegisterHplrFieldGprslShift = 5
	RegisterHplrFieldGprslMask  = 0x20
)

// GetGprsl General Purpose Register Soft Lock When set, prevents any writes to the GPR
func (r *RegisterHplrType) GetGprsl() RegisterHplrFieldGpr_slEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHplrFieldGprslMask) != 0
}

// SetGprsl General Purpose Register Soft Lock When set, prevents any writes to the GPR
func (r *RegisterHplrType) SetGprsl(value RegisterHplrFieldGpr_slEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHplrFieldGprslMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHplrFieldGprslMask)
	}
}

type RegisterHplrFieldLpsvcr_slEnumType bool

const (
	// RegisterHplrFieldLpsvcrslEnumLpsvcr_sl_0 Write access is allowed
	RegisterHplrFieldLpsvcrslEnumLpsvcr_sl_0 RegisterHplrFieldLpsvcr_slEnumType = false

	// RegisterHplrFieldLpsvcrslEnumLpsvcr_sl_1 Write access is not allowed
	RegisterHplrFieldLpsvcrslEnumLpsvcr_sl_1 RegisterHplrFieldLpsvcr_slEnumType = true

	RegisterHplrFieldLpsvcrslShift = 6
	RegisterHplrFieldLpsvcrslMask  = 0x40
)

// GetLpsvcrsl LP Security Violation Control Register Soft Lock When set, prevents any writes to the LPSVCR
func (r *RegisterHplrType) GetLpsvcrsl() RegisterHplrFieldLpsvcr_slEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHplrFieldLpsvcrslMask) != 0
}

// SetLpsvcrsl LP Security Violation Control Register Soft Lock When set, prevents any writes to the LPSVCR
func (r *RegisterHplrType) SetLpsvcrsl(value RegisterHplrFieldLpsvcr_slEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHplrFieldLpsvcrslMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHplrFieldLpsvcrslMask)
	}
}

type RegisterHplrFieldLptdcr_slEnumType bool

const (
	// RegisterHplrFieldLptdcrslEnumLptdcr_sl_0 Write access is allowed
	RegisterHplrFieldLptdcrslEnumLptdcr_sl_0 RegisterHplrFieldLptdcr_slEnumType = false

	// RegisterHplrFieldLptdcrslEnumLptdcr_sl_1 Write access is not allowed
	RegisterHplrFieldLptdcrslEnumLptdcr_sl_1 RegisterHplrFieldLptdcr_slEnumType = true

	RegisterHplrFieldLptdcrslShift = 8
	RegisterHplrFieldLptdcrslMask  = 0x100
)

// GetLptdcrsl LP Tamper Detectors Configuration Register Soft Lock When set, prevents any writes to the LPTDCR
func (r *RegisterHplrType) GetLptdcrsl() RegisterHplrFieldLptdcr_slEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHplrFieldLptdcrslMask) != 0
}

// SetLptdcrsl LP Tamper Detectors Configuration Register Soft Lock When set, prevents any writes to the LPTDCR
func (r *RegisterHplrType) SetLptdcrsl(value RegisterHplrFieldLptdcr_slEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHplrFieldLptdcrslMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHplrFieldLptdcrslMask)
	}
}

type RegisterHplrFieldMks_slEnumType bool

const (
	// RegisterHplrFieldMksslEnumMks_sl_0 Write access is allowed
	RegisterHplrFieldMksslEnumMks_sl_0 RegisterHplrFieldMks_slEnumType = false

	// RegisterHplrFieldMksslEnumMks_sl_1 Write access is not allowed
	RegisterHplrFieldMksslEnumMks_sl_1 RegisterHplrFieldMks_slEnumType = true

	RegisterHplrFieldMksslShift = 9
	RegisterHplrFieldMksslMask  = 0x200
)

// GetMkssl Master Key Select Soft Lock When set, prevents any writes to the MASTER_KEY_SEL field of the LPMKCR
func (r *RegisterHplrType) GetMkssl() RegisterHplrFieldMks_slEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHplrFieldMksslMask) != 0
}

// SetMkssl Master Key Select Soft Lock When set, prevents any writes to the MASTER_KEY_SEL field of the LPMKCR
func (r *RegisterHplrType) SetMkssl(value RegisterHplrFieldMks_slEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHplrFieldMksslMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHplrFieldMksslMask)
	}
}

type RegisterHplrFieldHpsvcr_lEnumType bool

const (
	// RegisterHplrFieldHpsvcrlEnumHpsvcr_l_0 Write access is allowed
	RegisterHplrFieldHpsvcrlEnumHpsvcr_l_0 RegisterHplrFieldHpsvcr_lEnumType = false

	// RegisterHplrFieldHpsvcrlEnumHpsvcr_l_1 Write access is not allowed
	RegisterHplrFieldHpsvcrlEnumHpsvcr_l_1 RegisterHplrFieldHpsvcr_lEnumType = true

	RegisterHplrFieldHpsvcrlShift = 16
	RegisterHplrFieldHpsvcrlMask  = 0x10000
)

// GetHpsvcrl HP Security Violation Control Register Lock When set, prevents any writes to the HPSVCR
func (r *RegisterHplrType) GetHpsvcrl() RegisterHplrFieldHpsvcr_lEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHplrFieldHpsvcrlMask) != 0
}

// SetHpsvcrl HP Security Violation Control Register Lock When set, prevents any writes to the HPSVCR
func (r *RegisterHplrType) SetHpsvcrl(value RegisterHplrFieldHpsvcr_lEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHplrFieldHpsvcrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHplrFieldHpsvcrlMask)
	}
}

type RegisterHplrFieldHpsicr_lEnumType bool

const (
	// RegisterHplrFieldHpsicrlEnumHpsicr_l_0 Write access is allowed
	RegisterHplrFieldHpsicrlEnumHpsicr_l_0 RegisterHplrFieldHpsicr_lEnumType = false

	// RegisterHplrFieldHpsicrlEnumHpsicr_l_1 Write access is not allowed
	RegisterHplrFieldHpsicrlEnumHpsicr_l_1 RegisterHplrFieldHpsicr_lEnumType = true

	RegisterHplrFieldHpsicrlShift = 17
	RegisterHplrFieldHpsicrlMask  = 0x20000
)

// GetHpsicrl HP Security Interrupt Control Register Lock When set, prevents any writes to the HPSICR
func (r *RegisterHplrType) GetHpsicrl() RegisterHplrFieldHpsicr_lEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHplrFieldHpsicrlMask) != 0
}

// SetHpsicrl HP Security Interrupt Control Register Lock When set, prevents any writes to the HPSICR
func (r *RegisterHplrType) SetHpsicrl(value RegisterHplrFieldHpsicr_lEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHplrFieldHpsicrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHplrFieldHpsicrlMask)
	}
}

type RegisterHplrFieldHac_lEnumType bool

const (
	// RegisterHplrFieldHaclEnumHac_l_0 Write access is allowed
	RegisterHplrFieldHaclEnumHac_l_0 RegisterHplrFieldHac_lEnumType = false

	// RegisterHplrFieldHaclEnumHac_l_1 Write access is not allowed
	RegisterHplrFieldHaclEnumHac_l_1 RegisterHplrFieldHac_lEnumType = true

	RegisterHplrFieldHaclShift = 18
	RegisterHplrFieldHaclMask  = 0x40000
)

// GetHacl High Assurance Counter Lock When set, prevents any writes to HPHACIVR, HPHACR, and HAC_EN bit of HPCOMR
func (r *RegisterHplrType) GetHacl() RegisterHplrFieldHac_lEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHplrFieldHaclMask) != 0
}

// SetHacl High Assurance Counter Lock When set, prevents any writes to HPHACIVR, HPHACR, and HAC_EN bit of HPCOMR
func (r *RegisterHplrType) SetHacl(value RegisterHplrFieldHac_lEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHplrFieldHaclMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHplrFieldHaclMask)
	}
}

// RegisterHpcomrType SNVS_HP Command Register
type RegisterHpcomrType uint32

func (r *RegisterHpcomrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHpcomrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHpcomrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHpcomrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHpcomrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHpcomrFieldSsmstShift = 0
	RegisterHpcomrFieldSsmstMask  = 0x1
)

// SetSsmst SSM State Transition Transition state of the system security monitor
func (r *RegisterHpcomrType) SetSsmst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcomrFieldSsmstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcomrFieldSsmstMask)
	}
}

type RegisterHpcomrFieldSsm_st_disEnumType bool

const (
	// RegisterHpcomrFieldSsmstdisEnumSsm_st_dis_0 Secure to Trusted State transition is enabled
	RegisterHpcomrFieldSsmstdisEnumSsm_st_dis_0 RegisterHpcomrFieldSsm_st_disEnumType = false

	// RegisterHpcomrFieldSsmstdisEnumSsm_st_dis_1 Secure to Trusted State transition is disabled
	RegisterHpcomrFieldSsmstdisEnumSsm_st_dis_1 RegisterHpcomrFieldSsm_st_disEnumType = true

	RegisterHpcomrFieldSsmstdisShift = 1
	RegisterHpcomrFieldSsmstdisMask  = 0x2
)

// GetSsmstdis SSM Secure to Trusted State Transition Disable When set, disables the SSM transition from secure to trusted state
func (r *RegisterHpcomrType) GetSsmstdis() RegisterHpcomrFieldSsm_st_disEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpcomrFieldSsmstdisMask) != 0
}

// SetSsmstdis SSM Secure to Trusted State Transition Disable When set, disables the SSM transition from secure to trusted state
func (r *RegisterHpcomrType) SetSsmstdis(value RegisterHpcomrFieldSsm_st_disEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcomrFieldSsmstdisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcomrFieldSsmstdisMask)
	}
}

type RegisterHpcomrFieldSsm_sfns_disEnumType bool

const (
	// RegisterHpcomrFieldSsmsfnsdisEnumSsm_sfns_dis_0 Soft Fail to Non-Secure State transition is enabled
	RegisterHpcomrFieldSsmsfnsdisEnumSsm_sfns_dis_0 RegisterHpcomrFieldSsm_sfns_disEnumType = false

	// RegisterHpcomrFieldSsmsfnsdisEnumSsm_sfns_dis_1 Soft Fail to Non-Secure State transition is disabled
	RegisterHpcomrFieldSsmsfnsdisEnumSsm_sfns_dis_1 RegisterHpcomrFieldSsm_sfns_disEnumType = true

	RegisterHpcomrFieldSsmsfnsdisShift = 2
	RegisterHpcomrFieldSsmsfnsdisMask  = 0x4
)

// GetSsmsfnsdis SSM Soft Fail to Non-Secure State Transition Disable When set, it disables the SSM transition from soft fail to non-secure state
func (r *RegisterHpcomrType) GetSsmsfnsdis() RegisterHpcomrFieldSsm_sfns_disEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpcomrFieldSsmsfnsdisMask) != 0
}

// SetSsmsfnsdis SSM Soft Fail to Non-Secure State Transition Disable When set, it disables the SSM transition from soft fail to non-secure state
func (r *RegisterHpcomrType) SetSsmsfnsdis(value RegisterHpcomrFieldSsm_sfns_disEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcomrFieldSsmsfnsdisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcomrFieldSsmsfnsdisMask)
	}
}

type RegisterHpcomrFieldLp_swrEnumType bool

const (
	// RegisterHpcomrFieldLpswrEnumLp_swr_0 No Action
	RegisterHpcomrFieldLpswrEnumLp_swr_0 RegisterHpcomrFieldLp_swrEnumType = false

	// RegisterHpcomrFieldLpswrEnumLp_swr_1 Reset LP section
	RegisterHpcomrFieldLpswrEnumLp_swr_1 RegisterHpcomrFieldLp_swrEnumType = true

	RegisterHpcomrFieldLpswrShift = 4
	RegisterHpcomrFieldLpswrMask  = 0x10
)

// SetLpswr LP Software Reset When set to 1, most registers in the SNVS_LP section are reset, but the following registers are not reset by an LP software reset: Secure Real Time Counter Time Alarm Register This bit cannot be set when the LP_SWR_DIS bit is set
func (r *RegisterHpcomrType) SetLpswr(value RegisterHpcomrFieldLp_swrEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcomrFieldLpswrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcomrFieldLpswrMask)
	}
}

type RegisterHpcomrFieldLp_swr_disEnumType bool

const (
	// RegisterHpcomrFieldLpswrdisEnumLp_swr_dis_0 LP software reset is enabled
	RegisterHpcomrFieldLpswrdisEnumLp_swr_dis_0 RegisterHpcomrFieldLp_swr_disEnumType = false

	// RegisterHpcomrFieldLpswrdisEnumLp_swr_dis_1 LP software reset is disabled
	RegisterHpcomrFieldLpswrdisEnumLp_swr_dis_1 RegisterHpcomrFieldLp_swr_disEnumType = true

	RegisterHpcomrFieldLpswrdisShift = 5
	RegisterHpcomrFieldLpswrdisMask  = 0x20
)

// GetLpswrdis LP Software Reset Disable When set, disables the LP software reset
func (r *RegisterHpcomrType) GetLpswrdis() RegisterHpcomrFieldLp_swr_disEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpcomrFieldLpswrdisMask) != 0
}

// SetLpswrdis LP Software Reset Disable When set, disables the LP software reset
func (r *RegisterHpcomrType) SetLpswrdis(value RegisterHpcomrFieldLp_swr_disEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcomrFieldLpswrdisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcomrFieldLpswrdisMask)
	}
}

const (
	RegisterHpcomrFieldSwsvShift = 8
	RegisterHpcomrFieldSwsvMask  = 0x100
)

// GetSwsv Software Security Violation When set, the system security monitor treats this bit as a non-fatal security violation
func (r *RegisterHpcomrType) GetSwsv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpcomrFieldSwsvMask) != 0
}

// SetSwsv Software Security Violation When set, the system security monitor treats this bit as a non-fatal security violation
func (r *RegisterHpcomrType) SetSwsv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcomrFieldSwsvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcomrFieldSwsvMask)
	}
}

const (
	RegisterHpcomrFieldSwfsvShift = 9
	RegisterHpcomrFieldSwfsvMask  = 0x200
)

// GetSwfsv Software Fatal Security Violation When set, the system security monitor treats this bit as a fatal security violation
func (r *RegisterHpcomrType) GetSwfsv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpcomrFieldSwfsvMask) != 0
}

// SetSwfsv Software Fatal Security Violation When set, the system security monitor treats this bit as a fatal security violation
func (r *RegisterHpcomrType) SetSwfsv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcomrFieldSwfsvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcomrFieldSwfsvMask)
	}
}

const (
	RegisterHpcomrFieldSwlpsvShift = 10
	RegisterHpcomrFieldSwlpsvMask  = 0x400
)

// GetSwlpsv LP Software Security Violation When set, SNVS_LP treats this bit as a security violation
func (r *RegisterHpcomrType) GetSwlpsv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpcomrFieldSwlpsvMask) != 0
}

// SetSwlpsv LP Software Security Violation When set, SNVS_LP treats this bit as a security violation
func (r *RegisterHpcomrType) SetSwlpsv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcomrFieldSwlpsvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcomrFieldSwlpsvMask)
	}
}

type RegisterHpcomrFieldProg_zmkEnumType bool

const (
	// RegisterHpcomrFieldProgzmkEnumProg_zmk_0 No Action
	RegisterHpcomrFieldProgzmkEnumProg_zmk_0 RegisterHpcomrFieldProg_zmkEnumType = false

	// RegisterHpcomrFieldProgzmkEnumProg_zmk_1 Activate hardware key programming mechanism
	RegisterHpcomrFieldProgzmkEnumProg_zmk_1 RegisterHpcomrFieldProg_zmkEnumType = true

	RegisterHpcomrFieldProgzmkShift = 12
	RegisterHpcomrFieldProgzmkMask  = 0x1000
)

// SetProgzmk Program Zeroizable Master Key This bit activates ZMK hardware programming mechanism
func (r *RegisterHpcomrType) SetProgzmk(value RegisterHpcomrFieldProg_zmkEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcomrFieldProgzmkMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcomrFieldProgzmkMask)
	}
}

type RegisterHpcomrFieldMks_enEnumType bool

const (
	// RegisterHpcomrFieldMksenEnumMks_en_0 OTP master key is selected as an SNVS master key
	RegisterHpcomrFieldMksenEnumMks_en_0 RegisterHpcomrFieldMks_enEnumType = false

	// RegisterHpcomrFieldMksenEnumMks_en_1 SNVS master key is selected according to the setting of the MASTER_KEY_SEL field of LPMKCR
	RegisterHpcomrFieldMksenEnumMks_en_1 RegisterHpcomrFieldMks_enEnumType = true

	RegisterHpcomrFieldMksenShift = 13
	RegisterHpcomrFieldMksenMask  = 0x2000
)

// GetMksen Master Key Select Enable When not set, the one time programmable (OTP) master key is selected by default
func (r *RegisterHpcomrType) GetMksen() RegisterHpcomrFieldMks_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpcomrFieldMksenMask) != 0
}

// SetMksen Master Key Select Enable When not set, the one time programmable (OTP) master key is selected by default
func (r *RegisterHpcomrType) SetMksen(value RegisterHpcomrFieldMks_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcomrFieldMksenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcomrFieldMksenMask)
	}
}

type RegisterHpcomrFieldHac_enEnumType bool

const (
	// RegisterHpcomrFieldHacenEnumHac_en_0 High Assurance Counter is disabled
	RegisterHpcomrFieldHacenEnumHac_en_0 RegisterHpcomrFieldHac_enEnumType = false

	// RegisterHpcomrFieldHacenEnumHac_en_1 High Assurance Counter is enabled
	RegisterHpcomrFieldHacenEnumHac_en_1 RegisterHpcomrFieldHac_enEnumType = true

	RegisterHpcomrFieldHacenShift = 16
	RegisterHpcomrFieldHacenMask  = 0x10000
)

// GetHacen High Assurance Counter Enable This bit controls the SSM transition from the soft fail to the hard fail state
func (r *RegisterHpcomrType) GetHacen() RegisterHpcomrFieldHac_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpcomrFieldHacenMask) != 0
}

// SetHacen High Assurance Counter Enable This bit controls the SSM transition from the soft fail to the hard fail state
func (r *RegisterHpcomrType) SetHacen(value RegisterHpcomrFieldHac_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcomrFieldHacenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcomrFieldHacenMask)
	}
}

type RegisterHpcomrFieldHac_loadEnumType bool

const (
	// RegisterHpcomrFieldHacloadEnumHac_load_0 No Action
	RegisterHpcomrFieldHacloadEnumHac_load_0 RegisterHpcomrFieldHac_loadEnumType = false

	// RegisterHpcomrFieldHacloadEnumHac_load_1 Load the HAC
	RegisterHpcomrFieldHacloadEnumHac_load_1 RegisterHpcomrFieldHac_loadEnumType = true

	RegisterHpcomrFieldHacloadShift = 17
	RegisterHpcomrFieldHacloadMask  = 0x20000
)

// SetHacload High Assurance Counter Load When set, it loads the High Assurance Counter Register with the value of the High Assurance Counter Load Register
func (r *RegisterHpcomrType) SetHacload(value RegisterHpcomrFieldHac_loadEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcomrFieldHacloadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcomrFieldHacloadMask)
	}
}

type RegisterHpcomrFieldHac_clearEnumType bool

const (
	// RegisterHpcomrFieldHacclearEnumHac_clear_0 No Action
	RegisterHpcomrFieldHacclearEnumHac_clear_0 RegisterHpcomrFieldHac_clearEnumType = false

	// RegisterHpcomrFieldHacclearEnumHac_clear_1 Clear the HAC
	RegisterHpcomrFieldHacclearEnumHac_clear_1 RegisterHpcomrFieldHac_clearEnumType = true

	RegisterHpcomrFieldHacclearShift = 18
	RegisterHpcomrFieldHacclearMask  = 0x40000
)

// SetHacclear High Assurance Counter Clear When set, it clears the High Assurance Counter Register
func (r *RegisterHpcomrType) SetHacclear(value RegisterHpcomrFieldHac_clearEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcomrFieldHacclearMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcomrFieldHacclearMask)
	}
}

const (
	RegisterHpcomrFieldHacstopShift = 19
	RegisterHpcomrFieldHacstopMask  = 0x80000
)

// GetHacstop High Assurance Counter Stop This bit can be set only when SSM is in soft fail state
func (r *RegisterHpcomrType) GetHacstop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpcomrFieldHacstopMask) != 0
}

// SetHacstop High Assurance Counter Stop This bit can be set only when SSM is in soft fail state
func (r *RegisterHpcomrType) SetHacstop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcomrFieldHacstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcomrFieldHacstopMask)
	}
}

const (
	RegisterHpcomrFieldNpswaenShift = 31
	RegisterHpcomrFieldNpswaenMask  = 0x80000000
)

// GetNpswaen Non-Privileged Software Access Enable When set, allows non-privileged software to access all SNVS registers, including those that are privileged software read/write access only
func (r *RegisterHpcomrType) GetNpswaen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpcomrFieldNpswaenMask) != 0
}

// SetNpswaen Non-Privileged Software Access Enable When set, allows non-privileged software to access all SNVS registers, including those that are privileged software read/write access only
func (r *RegisterHpcomrType) SetNpswaen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcomrFieldNpswaenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcomrFieldNpswaenMask)
	}
}

// RegisterHpcrType SNVS_HP Control Register
type RegisterHpcrType uint32

func (r *RegisterHpcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHpcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHpcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHpcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHpcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterHpcrFieldRtc_enEnumType bool

const (
	// RegisterHpcrFieldRtcenEnumRtc_en_0 RTC is disabled
	RegisterHpcrFieldRtcenEnumRtc_en_0 RegisterHpcrFieldRtc_enEnumType = false

	// RegisterHpcrFieldRtcenEnumRtc_en_1 RTC is enabled
	RegisterHpcrFieldRtcenEnumRtc_en_1 RegisterHpcrFieldRtc_enEnumType = true

	RegisterHpcrFieldRtcenShift = 0
	RegisterHpcrFieldRtcenMask  = 0x1
)

// GetRtcen HP Real Time Counter Enable
func (r *RegisterHpcrType) GetRtcen() RegisterHpcrFieldRtc_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpcrFieldRtcenMask) != 0
}

// SetRtcen HP Real Time Counter Enable
func (r *RegisterHpcrType) SetRtcen(value RegisterHpcrFieldRtc_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcrFieldRtcenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcrFieldRtcenMask)
	}
}

type RegisterHpcrFieldHpta_enEnumType bool

const (
	// RegisterHpcrFieldHptaenEnumHpta_en_0 HP Time Alarm Interrupt is disabled
	RegisterHpcrFieldHptaenEnumHpta_en_0 RegisterHpcrFieldHpta_enEnumType = false

	// RegisterHpcrFieldHptaenEnumHpta_en_1 HP Time Alarm Interrupt is enabled
	RegisterHpcrFieldHptaenEnumHpta_en_1 RegisterHpcrFieldHpta_enEnumType = true

	RegisterHpcrFieldHptaenShift = 1
	RegisterHpcrFieldHptaenMask  = 0x2
)

// GetHptaen HP Time Alarm Enable When set, the time alarm interrupt is generated if the value in the HP Time Alarm Registers is equal to the value of the HP Real Time Counter
func (r *RegisterHpcrType) GetHptaen() RegisterHpcrFieldHpta_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpcrFieldHptaenMask) != 0
}

// SetHptaen HP Time Alarm Enable When set, the time alarm interrupt is generated if the value in the HP Time Alarm Registers is equal to the value of the HP Real Time Counter
func (r *RegisterHpcrType) SetHptaen(value RegisterHpcrFieldHpta_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcrFieldHptaenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcrFieldHptaenMask)
	}
}

type RegisterHpcrFieldDis_piEnumType bool

const (
	// RegisterHpcrFieldDispiEnumDis_pi_0 Periodic interrupt will trigger a functional interrupt
	RegisterHpcrFieldDispiEnumDis_pi_0 RegisterHpcrFieldDis_piEnumType = false

	// RegisterHpcrFieldDispiEnumDis_pi_1 Disable periodic interrupt in the function interrupt
	RegisterHpcrFieldDispiEnumDis_pi_1 RegisterHpcrFieldDis_piEnumType = true

	RegisterHpcrFieldDispiShift = 2
	RegisterHpcrFieldDispiMask  = 0x4
)

// GetDispi Disable periodic interrupt in the functional interrupt
func (r *RegisterHpcrType) GetDispi() RegisterHpcrFieldDis_piEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpcrFieldDispiMask) != 0
}

// SetDispi Disable periodic interrupt in the functional interrupt
func (r *RegisterHpcrType) SetDispi(value RegisterHpcrFieldDis_piEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcrFieldDispiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcrFieldDispiMask)
	}
}

type RegisterHpcrFieldPi_enEnumType bool

const (
	// RegisterHpcrFieldPienEnumPi_en_0 HP Periodic Interrupt is disabled
	RegisterHpcrFieldPienEnumPi_en_0 RegisterHpcrFieldPi_enEnumType = false

	// RegisterHpcrFieldPienEnumPi_en_1 HP Periodic Interrupt is enabled
	RegisterHpcrFieldPienEnumPi_en_1 RegisterHpcrFieldPi_enEnumType = true

	RegisterHpcrFieldPienShift = 3
	RegisterHpcrFieldPienMask  = 0x8
)

// GetPien HP Periodic Interrupt Enable The periodic interrupt can be generated only if the HP Real Time Counter is enabled
func (r *RegisterHpcrType) GetPien() RegisterHpcrFieldPi_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpcrFieldPienMask) != 0
}

// SetPien HP Periodic Interrupt Enable The periodic interrupt can be generated only if the HP Real Time Counter is enabled
func (r *RegisterHpcrType) SetPien(value RegisterHpcrFieldPi_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcrFieldPienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcrFieldPienMask)
	}
}

type RegisterHpcrFieldPi_freqEnumType uint8

const (
	// RegisterHpcrFieldPifreqEnumPi_freq_0 - bit 0 of the HPRTCLR is selected as a source of the periodic interrupt
	RegisterHpcrFieldPifreqEnumPi_freq_0 RegisterHpcrFieldPi_freqEnumType = 0x0

	// RegisterHpcrFieldPifreqEnumPi_freq_1 - bit 1 of the HPRTCLR is selected as a source of the periodic interrupt
	RegisterHpcrFieldPifreqEnumPi_freq_1 RegisterHpcrFieldPi_freqEnumType = 0x1

	// RegisterHpcrFieldPifreqEnumPi_freq_2 - bit 2 of the HPRTCLR is selected as a source of the periodic interrupt
	RegisterHpcrFieldPifreqEnumPi_freq_2 RegisterHpcrFieldPi_freqEnumType = 0x2

	// RegisterHpcrFieldPifreqEnumPi_freq_3 - bit 3 of the HPRTCLR is selected as a source of the periodic interrupt
	RegisterHpcrFieldPifreqEnumPi_freq_3 RegisterHpcrFieldPi_freqEnumType = 0x3

	// RegisterHpcrFieldPifreqEnumPi_freq_4 - bit 4 of the HPRTCLR is selected as a source of the periodic interrupt
	RegisterHpcrFieldPifreqEnumPi_freq_4 RegisterHpcrFieldPi_freqEnumType = 0x4

	// RegisterHpcrFieldPifreqEnumPi_freq_5 - bit 5 of the HPRTCLR is selected as a source of the periodic interrupt
	RegisterHpcrFieldPifreqEnumPi_freq_5 RegisterHpcrFieldPi_freqEnumType = 0x5

	// RegisterHpcrFieldPifreqEnumPi_freq_6 - bit 6 of the HPRTCLR is selected as a source of the periodic interrupt
	RegisterHpcrFieldPifreqEnumPi_freq_6 RegisterHpcrFieldPi_freqEnumType = 0x6

	// RegisterHpcrFieldPifreqEnumPi_freq_7 - bit 7 of the HPRTCLR is selected as a source of the periodic interrupt
	RegisterHpcrFieldPifreqEnumPi_freq_7 RegisterHpcrFieldPi_freqEnumType = 0x7

	// RegisterHpcrFieldPifreqEnumPi_freq_8 - bit 8 of the HPRTCLR is selected as a source of the periodic interrupt
	RegisterHpcrFieldPifreqEnumPi_freq_8 RegisterHpcrFieldPi_freqEnumType = 0x8

	// RegisterHpcrFieldPifreqEnumPi_freq_9 - bit 9 of the HPRTCLR is selected as a source of the periodic interrupt
	RegisterHpcrFieldPifreqEnumPi_freq_9 RegisterHpcrFieldPi_freqEnumType = 0x9

	// RegisterHpcrFieldPifreqEnumPi_freq_10 - bit 10 of the HPRTCLR is selected as a source of the periodic interrupt
	RegisterHpcrFieldPifreqEnumPi_freq_10 RegisterHpcrFieldPi_freqEnumType = 0xa

	// RegisterHpcrFieldPifreqEnumPi_freq_11 - bit 11 of the HPRTCLR is selected as a source of the periodic interrupt
	RegisterHpcrFieldPifreqEnumPi_freq_11 RegisterHpcrFieldPi_freqEnumType = 0xb

	// RegisterHpcrFieldPifreqEnumPi_freq_12 - bit 12 of the HPRTCLR is selected as a source of the periodic interrupt
	RegisterHpcrFieldPifreqEnumPi_freq_12 RegisterHpcrFieldPi_freqEnumType = 0xc

	// RegisterHpcrFieldPifreqEnumPi_freq_13 - bit 13 of the HPRTCLR is selected as a source of the periodic interrupt
	RegisterHpcrFieldPifreqEnumPi_freq_13 RegisterHpcrFieldPi_freqEnumType = 0xd

	// RegisterHpcrFieldPifreqEnumPi_freq_14 - bit 14 of the HPRTCLR is selected as a source of the periodic interrupt
	RegisterHpcrFieldPifreqEnumPi_freq_14 RegisterHpcrFieldPi_freqEnumType = 0xe

	// RegisterHpcrFieldPifreqEnumPi_freq_15 - bit 15 of the HPRTCLR is selected as a source of the periodic interrupt
	RegisterHpcrFieldPifreqEnumPi_freq_15 RegisterHpcrFieldPi_freqEnumType = 0xf

	RegisterHpcrFieldPifreqShift = 4
	RegisterHpcrFieldPifreqMask  = 0xf0
)

// GetPifreq Periodic Interrupt Frequency Defines frequency of the periodic interrupt
func (r *RegisterHpcrType) GetPifreq() RegisterHpcrFieldPi_freqEnumType {
	return RegisterHpcrFieldPi_freqEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterHpcrFieldPifreqMask) >> RegisterHpcrFieldPifreqShift)
}

// SetPifreq Periodic Interrupt Frequency Defines frequency of the periodic interrupt
func (r *RegisterHpcrType) SetPifreq(value RegisterHpcrFieldPi_freqEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHpcrFieldPifreqMask)|(uint32(value)<<RegisterHpcrFieldPifreqShift))
}

type RegisterHpcrFieldHpcalb_enEnumType bool

const (
	// RegisterHpcrFieldHpcalbenEnumHpcalb_en_0 HP Timer calibration disabled
	RegisterHpcrFieldHpcalbenEnumHpcalb_en_0 RegisterHpcrFieldHpcalb_enEnumType = false

	// RegisterHpcrFieldHpcalbenEnumHpcalb_en_1 HP Timer calibration enabled
	RegisterHpcrFieldHpcalbenEnumHpcalb_en_1 RegisterHpcrFieldHpcalb_enEnumType = true

	RegisterHpcrFieldHpcalbenShift = 8
	RegisterHpcrFieldHpcalbenMask  = 0x100
)

// GetHpcalben HP Real Time Counter Calibration Enabled Indicates that the time calibration mechanism is enabled.
func (r *RegisterHpcrType) GetHpcalben() RegisterHpcrFieldHpcalb_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpcrFieldHpcalbenMask) != 0
}

// SetHpcalben HP Real Time Counter Calibration Enabled Indicates that the time calibration mechanism is enabled.
func (r *RegisterHpcrType) SetHpcalben(value RegisterHpcrFieldHpcalb_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcrFieldHpcalbenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcrFieldHpcalbenMask)
	}
}

type RegisterHpcrFieldHpcalb_valEnumType uint8

const (
	// RegisterHpcrFieldHpcalbvalEnumHpcalb_val_0 +0 counts per each 32768 ticks of the counter
	RegisterHpcrFieldHpcalbvalEnumHpcalb_val_0 RegisterHpcrFieldHpcalb_valEnumType = 0x0

	// RegisterHpcrFieldHpcalbvalEnumHpcalb_val_1 +1 counts per each 32768 ticks of the counter
	RegisterHpcrFieldHpcalbvalEnumHpcalb_val_1 RegisterHpcrFieldHpcalb_valEnumType = 0x1

	// RegisterHpcrFieldHpcalbvalEnumHpcalb_val_2 +2 counts per each 32768 ticks of the counter
	RegisterHpcrFieldHpcalbvalEnumHpcalb_val_2 RegisterHpcrFieldHpcalb_valEnumType = 0x2

	// RegisterHpcrFieldHpcalbvalEnumHpcalb_val_15 +15 counts per each 32768 ticks of the counter
	RegisterHpcrFieldHpcalbvalEnumHpcalb_val_15 RegisterHpcrFieldHpcalb_valEnumType = 0xf

	// RegisterHpcrFieldHpcalbvalEnumHpcalb_val_16 -16 counts per each 32768 ticks of the counter
	RegisterHpcrFieldHpcalbvalEnumHpcalb_val_16 RegisterHpcrFieldHpcalb_valEnumType = 0x10

	// RegisterHpcrFieldHpcalbvalEnumHpcalb_val_17 -15 counts per each 32768 ticks of the counter
	RegisterHpcrFieldHpcalbvalEnumHpcalb_val_17 RegisterHpcrFieldHpcalb_valEnumType = 0x11

	// RegisterHpcrFieldHpcalbvalEnumHpcalb_val_30 -2 counts per each 32768 ticks of the counter
	RegisterHpcrFieldHpcalbvalEnumHpcalb_val_30 RegisterHpcrFieldHpcalb_valEnumType = 0x1e

	// RegisterHpcrFieldHpcalbvalEnumHpcalb_val_31 -1 counts per each 32768 ticks of the counter
	RegisterHpcrFieldHpcalbvalEnumHpcalb_val_31 RegisterHpcrFieldHpcalb_valEnumType = 0x1f

	RegisterHpcrFieldHpcalbvalShift = 10
	RegisterHpcrFieldHpcalbvalMask  = 0x7c00
)

// GetHpcalbval HP Calibration Value Defines signed calibration value for the HP Real Time Counter
func (r *RegisterHpcrType) GetHpcalbval() RegisterHpcrFieldHpcalb_valEnumType {
	return RegisterHpcrFieldHpcalb_valEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterHpcrFieldHpcalbvalMask) >> RegisterHpcrFieldHpcalbvalShift)
}

// SetHpcalbval HP Calibration Value Defines signed calibration value for the HP Real Time Counter
func (r *RegisterHpcrType) SetHpcalbval(value RegisterHpcrFieldHpcalb_valEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHpcrFieldHpcalbvalMask)|(uint32(value)<<RegisterHpcrFieldHpcalbvalShift))
}

type RegisterHpcrFieldHp_tsEnumType bool

const (
	// RegisterHpcrFieldHptsEnumHp_ts_0 No Action
	RegisterHpcrFieldHptsEnumHp_ts_0 RegisterHpcrFieldHp_tsEnumType = false

	// RegisterHpcrFieldHptsEnumHp_ts_1 Synchronize the HP Time Counter to the LP Time Counter
	RegisterHpcrFieldHptsEnumHp_ts_1 RegisterHpcrFieldHp_tsEnumType = true

	RegisterHpcrFieldHptsShift = 16
	RegisterHpcrFieldHptsMask  = 0x10000
)

// GetHpts HP Time Synchronize
func (r *RegisterHpcrType) GetHpts() RegisterHpcrFieldHp_tsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpcrFieldHptsMask) != 0
}

// SetHpts HP Time Synchronize
func (r *RegisterHpcrType) SetHpts(value RegisterHpcrFieldHp_tsEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcrFieldHptsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcrFieldHptsMask)
	}
}

const (
	RegisterHpcrFieldBtnconfigShift = 24
	RegisterHpcrFieldBtnconfigMask  = 0x7000000
)

// GetBtnconfig Button Configuration
func (r *RegisterHpcrType) GetBtnconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHpcrFieldBtnconfigMask) >> RegisterHpcrFieldBtnconfigShift)
}

// SetBtnconfig Button Configuration
func (r *RegisterHpcrType) SetBtnconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHpcrFieldBtnconfigMask)|(uint32(value)<<RegisterHpcrFieldBtnconfigShift))
}

const (
	RegisterHpcrFieldBtnmaskShift = 27
	RegisterHpcrFieldBtnmaskMask  = 0x8000000
)

// GetBtnmask Button interrupt mask
func (r *RegisterHpcrType) GetBtnmask() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpcrFieldBtnmaskMask) != 0
}

// SetBtnmask Button interrupt mask
func (r *RegisterHpcrType) SetBtnmask(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpcrFieldBtnmaskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpcrFieldBtnmaskMask)
	}
}

// RegisterHpsicrType SNVS_HP Security Interrupt Control Register
type RegisterHpsicrType uint32

func (r *RegisterHpsicrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHpsicrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHpsicrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHpsicrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHpsicrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterHpsicrFieldSv0_enEnumType bool

const (
	// RegisterHpsicrFieldSv0enEnumSv0_en_0 Security Violation 0 Interrupt is Disabled
	RegisterHpsicrFieldSv0enEnumSv0_en_0 RegisterHpsicrFieldSv0_enEnumType = false

	// RegisterHpsicrFieldSv0enEnumSv0_en_1 Security Violation 0 Interrupt is Enabled
	RegisterHpsicrFieldSv0enEnumSv0_en_1 RegisterHpsicrFieldSv0_enEnumType = true

	RegisterHpsicrFieldSv0enShift = 0
	RegisterHpsicrFieldSv0enMask  = 0x1
)

// GetSv0en Security Violation 0 Interrupt Enable Setting this bit to 1 enables generation of the security interrupt to the host processor upon detection of the Security Violation 0 security violation
func (r *RegisterHpsicrType) GetSv0en() RegisterHpsicrFieldSv0_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpsicrFieldSv0enMask) != 0
}

// SetSv0en Security Violation 0 Interrupt Enable Setting this bit to 1 enables generation of the security interrupt to the host processor upon detection of the Security Violation 0 security violation
func (r *RegisterHpsicrType) SetSv0en(value RegisterHpsicrFieldSv0_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpsicrFieldSv0enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpsicrFieldSv0enMask)
	}
}

type RegisterHpsicrFieldSv1_enEnumType bool

const (
	// RegisterHpsicrFieldSv1enEnumSv1_en_0 Security Violation 1 Interrupt is Disabled
	RegisterHpsicrFieldSv1enEnumSv1_en_0 RegisterHpsicrFieldSv1_enEnumType = false

	// RegisterHpsicrFieldSv1enEnumSv1_en_1 Security Violation 1 Interrupt is Enabled
	RegisterHpsicrFieldSv1enEnumSv1_en_1 RegisterHpsicrFieldSv1_enEnumType = true

	RegisterHpsicrFieldSv1enShift = 1
	RegisterHpsicrFieldSv1enMask  = 0x2
)

// GetSv1en Security Violation 1 Interrupt Enable Setting this bit to 1 enables generation of the security interrupt to the host processor upon detection of the Security Violation 1 security violation
func (r *RegisterHpsicrType) GetSv1en() RegisterHpsicrFieldSv1_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpsicrFieldSv1enMask) != 0
}

// SetSv1en Security Violation 1 Interrupt Enable Setting this bit to 1 enables generation of the security interrupt to the host processor upon detection of the Security Violation 1 security violation
func (r *RegisterHpsicrType) SetSv1en(value RegisterHpsicrFieldSv1_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpsicrFieldSv1enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpsicrFieldSv1enMask)
	}
}

type RegisterHpsicrFieldSv2_enEnumType bool

const (
	// RegisterHpsicrFieldSv2enEnumSv2_en_0 Security Violation 2 Interrupt is Disabled
	RegisterHpsicrFieldSv2enEnumSv2_en_0 RegisterHpsicrFieldSv2_enEnumType = false

	// RegisterHpsicrFieldSv2enEnumSv2_en_1 Security Violation 2 Interrupt is Enabled
	RegisterHpsicrFieldSv2enEnumSv2_en_1 RegisterHpsicrFieldSv2_enEnumType = true

	RegisterHpsicrFieldSv2enShift = 2
	RegisterHpsicrFieldSv2enMask  = 0x4
)

// GetSv2en Security Violation 2 Interrupt Enable Setting this bit to 1 enables generation of the security interrupt to the host processor upon detection of the Security Violation 2 security violation
func (r *RegisterHpsicrType) GetSv2en() RegisterHpsicrFieldSv2_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpsicrFieldSv2enMask) != 0
}

// SetSv2en Security Violation 2 Interrupt Enable Setting this bit to 1 enables generation of the security interrupt to the host processor upon detection of the Security Violation 2 security violation
func (r *RegisterHpsicrType) SetSv2en(value RegisterHpsicrFieldSv2_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpsicrFieldSv2enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpsicrFieldSv2enMask)
	}
}

type RegisterHpsicrFieldSv3_enEnumType bool

const (
	// RegisterHpsicrFieldSv3enEnumSv3_en_0 Security Violation 3 Interrupt is Disabled
	RegisterHpsicrFieldSv3enEnumSv3_en_0 RegisterHpsicrFieldSv3_enEnumType = false

	// RegisterHpsicrFieldSv3enEnumSv3_en_1 Security Violation 3 Interrupt is Enabled
	RegisterHpsicrFieldSv3enEnumSv3_en_1 RegisterHpsicrFieldSv3_enEnumType = true

	RegisterHpsicrFieldSv3enShift = 3
	RegisterHpsicrFieldSv3enMask  = 0x8
)

// GetSv3en Security Violation 3 Interrupt Enable Setting this bit to 1 enables generation of the security interrupt to the host processor upon detection of the Security Violation 3 security violation
func (r *RegisterHpsicrType) GetSv3en() RegisterHpsicrFieldSv3_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpsicrFieldSv3enMask) != 0
}

// SetSv3en Security Violation 3 Interrupt Enable Setting this bit to 1 enables generation of the security interrupt to the host processor upon detection of the Security Violation 3 security violation
func (r *RegisterHpsicrType) SetSv3en(value RegisterHpsicrFieldSv3_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpsicrFieldSv3enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpsicrFieldSv3enMask)
	}
}

type RegisterHpsicrFieldSv4_enEnumType bool

const (
	// RegisterHpsicrFieldSv4enEnumSv4_en_0 Security Violation 4 Interrupt is Disabled
	RegisterHpsicrFieldSv4enEnumSv4_en_0 RegisterHpsicrFieldSv4_enEnumType = false

	// RegisterHpsicrFieldSv4enEnumSv4_en_1 Security Violation 4 Interrupt is Enabled
	RegisterHpsicrFieldSv4enEnumSv4_en_1 RegisterHpsicrFieldSv4_enEnumType = true

	RegisterHpsicrFieldSv4enShift = 4
	RegisterHpsicrFieldSv4enMask  = 0x10
)

// GetSv4en Security Violation 4 Interrupt Enable Setting this bit to 1 enables generation of the security interrupt to the host processor upon detection of the Security Violation 4 security violation
func (r *RegisterHpsicrType) GetSv4en() RegisterHpsicrFieldSv4_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpsicrFieldSv4enMask) != 0
}

// SetSv4en Security Violation 4 Interrupt Enable Setting this bit to 1 enables generation of the security interrupt to the host processor upon detection of the Security Violation 4 security violation
func (r *RegisterHpsicrType) SetSv4en(value RegisterHpsicrFieldSv4_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpsicrFieldSv4enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpsicrFieldSv4enMask)
	}
}

type RegisterHpsicrFieldSv5_enEnumType bool

const (
	// RegisterHpsicrFieldSv5enEnumSv5_en_0 Security Violation 5 Interrupt is Disabled
	RegisterHpsicrFieldSv5enEnumSv5_en_0 RegisterHpsicrFieldSv5_enEnumType = false

	// RegisterHpsicrFieldSv5enEnumSv5_en_1 Security Violation 5 Interrupt is Enabled
	RegisterHpsicrFieldSv5enEnumSv5_en_1 RegisterHpsicrFieldSv5_enEnumType = true

	RegisterHpsicrFieldSv5enShift = 5
	RegisterHpsicrFieldSv5enMask  = 0x20
)

// GetSv5en Security Violation 5 Interrupt Enable Setting this bit to 1 enables generation of the security interrupt to the host processor upon detection of the Security Violation 5 security violation
func (r *RegisterHpsicrType) GetSv5en() RegisterHpsicrFieldSv5_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpsicrFieldSv5enMask) != 0
}

// SetSv5en Security Violation 5 Interrupt Enable Setting this bit to 1 enables generation of the security interrupt to the host processor upon detection of the Security Violation 5 security violation
func (r *RegisterHpsicrType) SetSv5en(value RegisterHpsicrFieldSv5_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpsicrFieldSv5enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpsicrFieldSv5enMask)
	}
}

type RegisterHpsicrFieldLpsvi_enEnumType bool

const (
	// RegisterHpsicrFieldLpsvienEnumLpsvi_en_0 LP Security Violation Interrupt is Disabled
	RegisterHpsicrFieldLpsvienEnumLpsvi_en_0 RegisterHpsicrFieldLpsvi_enEnumType = false

	// RegisterHpsicrFieldLpsvienEnumLpsvi_en_1 LP Security Violation Interrupt is Enabled
	RegisterHpsicrFieldLpsvienEnumLpsvi_en_1 RegisterHpsicrFieldLpsvi_enEnumType = true

	RegisterHpsicrFieldLpsvienShift = 31
	RegisterHpsicrFieldLpsvienMask  = 0x80000000
)

// GetLpsvien LP Security Violation Interrupt Enable This bit enables generating of the security interrupt to the host processor upon security violation signal from the LP section
func (r *RegisterHpsicrType) GetLpsvien() RegisterHpsicrFieldLpsvi_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpsicrFieldLpsvienMask) != 0
}

// SetLpsvien LP Security Violation Interrupt Enable This bit enables generating of the security interrupt to the host processor upon security violation signal from the LP section
func (r *RegisterHpsicrType) SetLpsvien(value RegisterHpsicrFieldLpsvi_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpsicrFieldLpsvienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpsicrFieldLpsvienMask)
	}
}

// RegisterHpsvcrType SNVS_HP Security Violation Control Register
type RegisterHpsvcrType uint32

func (r *RegisterHpsvcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHpsvcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHpsvcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHpsvcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHpsvcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterHpsvcrFieldSv0_cfgEnumType bool

const (
	// RegisterHpsvcrFieldSv0cfgEnumSv0_cfg_0 Security Violation 0 is a non-fatal violation
	RegisterHpsvcrFieldSv0cfgEnumSv0_cfg_0 RegisterHpsvcrFieldSv0_cfgEnumType = false

	// RegisterHpsvcrFieldSv0cfgEnumSv0_cfg_1 Security Violation 0 is a fatal violation
	RegisterHpsvcrFieldSv0cfgEnumSv0_cfg_1 RegisterHpsvcrFieldSv0_cfgEnumType = true

	RegisterHpsvcrFieldSv0cfgShift = 0
	RegisterHpsvcrFieldSv0cfgMask  = 0x1
)

// GetSv0cfg Security Violation 0 Security Violation Configuration This field configures the Security Violation 0 Security Violation Input
func (r *RegisterHpsvcrType) GetSv0cfg() RegisterHpsvcrFieldSv0_cfgEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpsvcrFieldSv0cfgMask) != 0
}

// SetSv0cfg Security Violation 0 Security Violation Configuration This field configures the Security Violation 0 Security Violation Input
func (r *RegisterHpsvcrType) SetSv0cfg(value RegisterHpsvcrFieldSv0_cfgEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpsvcrFieldSv0cfgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpsvcrFieldSv0cfgMask)
	}
}

type RegisterHpsvcrFieldSv1_cfgEnumType bool

const (
	// RegisterHpsvcrFieldSv1cfgEnumSv1_cfg_0 Security Violation 1 is a non-fatal violation
	RegisterHpsvcrFieldSv1cfgEnumSv1_cfg_0 RegisterHpsvcrFieldSv1_cfgEnumType = false

	// RegisterHpsvcrFieldSv1cfgEnumSv1_cfg_1 Security Violation 1 is a fatal violation
	RegisterHpsvcrFieldSv1cfgEnumSv1_cfg_1 RegisterHpsvcrFieldSv1_cfgEnumType = true

	RegisterHpsvcrFieldSv1cfgShift = 1
	RegisterHpsvcrFieldSv1cfgMask  = 0x2
)

// GetSv1cfg Security Violation 1 Security Violation Configuration This field configures the Security Violation 1 Security Violation Input
func (r *RegisterHpsvcrType) GetSv1cfg() RegisterHpsvcrFieldSv1_cfgEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpsvcrFieldSv1cfgMask) != 0
}

// SetSv1cfg Security Violation 1 Security Violation Configuration This field configures the Security Violation 1 Security Violation Input
func (r *RegisterHpsvcrType) SetSv1cfg(value RegisterHpsvcrFieldSv1_cfgEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpsvcrFieldSv1cfgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpsvcrFieldSv1cfgMask)
	}
}

type RegisterHpsvcrFieldSv2_cfgEnumType bool

const (
	// RegisterHpsvcrFieldSv2cfgEnumSv2_cfg_0 Security Violation 2 is a non-fatal violation
	RegisterHpsvcrFieldSv2cfgEnumSv2_cfg_0 RegisterHpsvcrFieldSv2_cfgEnumType = false

	// RegisterHpsvcrFieldSv2cfgEnumSv2_cfg_1 Security Violation 2 is a fatal violation
	RegisterHpsvcrFieldSv2cfgEnumSv2_cfg_1 RegisterHpsvcrFieldSv2_cfgEnumType = true

	RegisterHpsvcrFieldSv2cfgShift = 2
	RegisterHpsvcrFieldSv2cfgMask  = 0x4
)

// GetSv2cfg Security Violation 2 Security Violation Configuration This field configures the Security Violation 2 Security Violation Input
func (r *RegisterHpsvcrType) GetSv2cfg() RegisterHpsvcrFieldSv2_cfgEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpsvcrFieldSv2cfgMask) != 0
}

// SetSv2cfg Security Violation 2 Security Violation Configuration This field configures the Security Violation 2 Security Violation Input
func (r *RegisterHpsvcrType) SetSv2cfg(value RegisterHpsvcrFieldSv2_cfgEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpsvcrFieldSv2cfgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpsvcrFieldSv2cfgMask)
	}
}

type RegisterHpsvcrFieldSv3_cfgEnumType bool

const (
	// RegisterHpsvcrFieldSv3cfgEnumSv3_cfg_0 Security Violation 3 is a non-fatal violation
	RegisterHpsvcrFieldSv3cfgEnumSv3_cfg_0 RegisterHpsvcrFieldSv3_cfgEnumType = false

	// RegisterHpsvcrFieldSv3cfgEnumSv3_cfg_1 Security Violation 3 is a fatal violation
	RegisterHpsvcrFieldSv3cfgEnumSv3_cfg_1 RegisterHpsvcrFieldSv3_cfgEnumType = true

	RegisterHpsvcrFieldSv3cfgShift = 3
	RegisterHpsvcrFieldSv3cfgMask  = 0x8
)

// GetSv3cfg Security Violation 3 Security Violation Configuration This field configures the Security Violation 3 Security Violation Input
func (r *RegisterHpsvcrType) GetSv3cfg() RegisterHpsvcrFieldSv3_cfgEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpsvcrFieldSv3cfgMask) != 0
}

// SetSv3cfg Security Violation 3 Security Violation Configuration This field configures the Security Violation 3 Security Violation Input
func (r *RegisterHpsvcrType) SetSv3cfg(value RegisterHpsvcrFieldSv3_cfgEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpsvcrFieldSv3cfgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpsvcrFieldSv3cfgMask)
	}
}

type RegisterHpsvcrFieldSv4_cfgEnumType bool

const (
	// RegisterHpsvcrFieldSv4cfgEnumSv4_cfg_0 Security Violation 4 is a non-fatal violation
	RegisterHpsvcrFieldSv4cfgEnumSv4_cfg_0 RegisterHpsvcrFieldSv4_cfgEnumType = false

	// RegisterHpsvcrFieldSv4cfgEnumSv4_cfg_1 Security Violation 4 is a fatal violation
	RegisterHpsvcrFieldSv4cfgEnumSv4_cfg_1 RegisterHpsvcrFieldSv4_cfgEnumType = true

	RegisterHpsvcrFieldSv4cfgShift = 4
	RegisterHpsvcrFieldSv4cfgMask  = 0x10
)

// GetSv4cfg Security Violation 4 Security Violation Configuration This field configures the Security Violation 4 Security Violation Input
func (r *RegisterHpsvcrType) GetSv4cfg() RegisterHpsvcrFieldSv4_cfgEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpsvcrFieldSv4cfgMask) != 0
}

// SetSv4cfg Security Violation 4 Security Violation Configuration This field configures the Security Violation 4 Security Violation Input
func (r *RegisterHpsvcrType) SetSv4cfg(value RegisterHpsvcrFieldSv4_cfgEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHpsvcrFieldSv4cfgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHpsvcrFieldSv4cfgMask)
	}
}

type RegisterHpsvcrFieldSv5_cfgEnumType uint8

const (
	// RegisterHpsvcrFieldSv5cfgEnumSv5_cfg_0 Security Violation 5 is disabled
	RegisterHpsvcrFieldSv5cfgEnumSv5_cfg_0 RegisterHpsvcrFieldSv5_cfgEnumType = 0x0

	// RegisterHpsvcrFieldSv5cfgEnumSv5_cfg_1 Security Violation 5 is a non-fatal violation
	RegisterHpsvcrFieldSv5cfgEnumSv5_cfg_1 RegisterHpsvcrFieldSv5_cfgEnumType = 0x1

	RegisterHpsvcrFieldSv5cfgShift = 5
	RegisterHpsvcrFieldSv5cfgMask  = 0x60
)

// GetSv5cfg Security Violation 5 Security Violation Configuration This field configures the Security Violation 5 Security Violation Input
func (r *RegisterHpsvcrType) GetSv5cfg() RegisterHpsvcrFieldSv5_cfgEnumType {
	return RegisterHpsvcrFieldSv5_cfgEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterHpsvcrFieldSv5cfgMask) >> RegisterHpsvcrFieldSv5cfgShift)
}

// SetSv5cfg Security Violation 5 Security Violation Configuration This field configures the Security Violation 5 Security Violation Input
func (r *RegisterHpsvcrType) SetSv5cfg(value RegisterHpsvcrFieldSv5_cfgEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHpsvcrFieldSv5cfgMask)|(uint32(value)<<RegisterHpsvcrFieldSv5cfgShift))
}

type RegisterHpsvcrFieldLpsv_cfgEnumType uint8

const (
	// RegisterHpsvcrFieldLpsvcfgEnumLpsv_cfg_0 LP security violation is disabled
	RegisterHpsvcrFieldLpsvcfgEnumLpsv_cfg_0 RegisterHpsvcrFieldLpsv_cfgEnumType = 0x0

	// RegisterHpsvcrFieldLpsvcfgEnumLpsv_cfg_1 LP security violation is a non-fatal violation
	RegisterHpsvcrFieldLpsvcfgEnumLpsv_cfg_1 RegisterHpsvcrFieldLpsv_cfgEnumType = 0x1

	RegisterHpsvcrFieldLpsvcfgShift = 30
	RegisterHpsvcrFieldLpsvcfgMask  = 0xc0000000
)

// GetLpsvcfg LP Security Violation Configuration This field configures the LP security violation source.
func (r *RegisterHpsvcrType) GetLpsvcfg() RegisterHpsvcrFieldLpsv_cfgEnumType {
	return RegisterHpsvcrFieldLpsv_cfgEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterHpsvcrFieldLpsvcfgMask) >> RegisterHpsvcrFieldLpsvcfgShift)
}

// SetLpsvcfg LP Security Violation Configuration This field configures the LP security violation source.
func (r *RegisterHpsvcrType) SetLpsvcfg(value RegisterHpsvcrFieldLpsv_cfgEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHpsvcrFieldLpsvcfgMask)|(uint32(value)<<RegisterHpsvcrFieldLpsvcfgShift))
}

// RegisterHpsrType SNVS_HP Status Register
type RegisterHpsrType uint32

func (r *RegisterHpsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHpsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterHpsrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterHpsrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterHpsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterHpsrFieldHptaEnumType bool

const (
	// RegisterHpsrFieldHptaEnumHpta_0 No time alarm interrupt occurred.
	RegisterHpsrFieldHptaEnumHpta_0 RegisterHpsrFieldHptaEnumType = false

	// RegisterHpsrFieldHptaEnumHpta_1 A time alarm interrupt occurred.
	RegisterHpsrFieldHptaEnumHpta_1 RegisterHpsrFieldHptaEnumType = true

	RegisterHpsrFieldHptaShift = 0
	RegisterHpsrFieldHptaMask  = 0x1
)

// GetHpta HP Time Alarm Indicates that the HP Time Alarm has occurred since this bit was last cleared.
func (r *RegisterHpsrType) GetHpta() RegisterHpsrFieldHptaEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpsrFieldHptaMask) != 0
}

// ClearHpta HP Time Alarm Indicates that the HP Time Alarm has occurred since this bit was last cleared.
//
// ClearHpta clears the field, leaving the other action fields of the register as they are.
func (r *RegisterHpsrType) ClearHpta() {
	volatile.StoreUint32((*uint32)(r), RegisterHpsrFieldHptaMask)
}

type RegisterHpsrFieldPiEnumType bool

const (
	// RegisterHpsrFieldPiEnumPi_0 No periodic interrupt occurred.
	RegisterHpsrFieldPiEnumPi_0 RegisterHpsrFieldPiEnumType = false

	// RegisterHpsrFieldPiEnumPi_1 A periodic interrupt occurred.
	RegisterHpsrFieldPiEnumPi_1 RegisterHpsrFieldPiEnumType = true

	RegisterHpsrFieldPiShift = 1
	RegisterHpsrFieldPiMask  = 0x2
)

// GetPi Periodic Interrupt Indicates that periodic interrupt has occurred since this bit was last cleared.
func (r *RegisterHpsrType) GetPi() RegisterHpsrFieldPiEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpsrFieldPiMask) != 0
}

// ClearPi Periodic Interrupt Indicates that periodic interrupt has occurred since this bit was last cleared.
//
// ClearPi clears the field, leaving the other action fields of the register as they are.
func (r *RegisterHpsrType) ClearPi() {
	volatile.StoreUint32((*uint32)(r), RegisterHpsrFieldPiMask)
}

const (
	RegisterHpsrFieldLpdisShift = 4
	RegisterHpsrFieldLpdisMask  = 0x10
)

// GetLpdis Low Power Disable If 1, the low power section has been disabled by means of an input signal to SNVS
func (r *RegisterHpsrType) GetLpdis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpsrFieldLpdisMask) != 0
}

const (
	RegisterHpsrFieldBtnShift = 6
	RegisterHpsrFieldBtnMask  = 0x40
)

// GetBtn Button Value of the BTN input
func (r *RegisterHpsrType) GetBtn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpsrFieldBtnMask) != 0
}

const (
	RegisterHpsrFieldBiShift = 7
	RegisterHpsrFieldBiMask  = 0x80
)

// GetBi Button Interrupt Signal ipi_snvs_btn_int_b was asserted.
func (r *RegisterHpsrType) GetBi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpsrFieldBiMask) != 0
}

// ClearBi Button Interrupt Signal ipi_snvs_btn_int_b was asserted.
//
// ClearBi clears the field, leaving the other action fields of the register as they are.
func (r *RegisterHpsrType) ClearBi() {
	volatile.StoreUint32((*uint32)(r), RegisterHpsrFieldBiMask)
}

type RegisterHpsrFieldSsm_stateEnumType uint8

const (
	// RegisterHpsrFieldSsmstateEnumSsm_state_0 Init
	RegisterHpsrFieldSsmstateEnumSsm_state_0 RegisterHpsrFieldSsm_stateEnumType = 0x0

	// RegisterHpsrFieldSsmstateEnumSsm_state_1 Hard Fail
	RegisterHpsrFieldSsmstateEnumSsm_state_1 RegisterHpsrFieldSsm_stateEnumType = 0x1

	// RegisterHpsrFieldSsmstateEnumSsm_state_3 Soft Fail
	RegisterHpsrFieldSsmstateEnumSsm_state_3 RegisterHpsrFieldSsm_stateEnumType = 0x3

	// RegisterHpsrFieldSsmstateEnumSsm_state_8 Init Intermediate (transition state between Init and Check - SSM stays in this state only one clock cycle)
	RegisterHpsrFieldSsmstateEnumSsm_state_8 RegisterHpsrFieldSsm_stateEnumType = 0x8

	// RegisterHpsrFieldSsmstateEnumSsm_state_9 Check
	RegisterHpsrFieldSsmstateEnumSsm_state_9 RegisterHpsrFieldSsm_stateEnumType = 0x9

	// RegisterHpsrFieldSsmstateEnumSsm_state_11 Non-Secure
	RegisterHpsrFieldSsmstateEnumSsm_state_11 RegisterHpsrFieldSsm_stateEnumType = 0xb

	// RegisterHpsrFieldSsmstateEnumSsm_state_13 Trusted
	RegisterHpsrFieldSsmstateEnumSsm_state_13 RegisterHpsrFieldSsm_stateEnumType = 0xd

	// RegisterHpsrFieldSsmstateEnumSsm_state_15 Secure
	RegisterHpsrFieldSsmstateEnumSsm_state_15 RegisterHpsrFieldSsm_stateEnumType = 0xf

	RegisterHpsrFieldSsmstateShift = 8
	RegisterHpsrFieldSsmstateMask  = 0xf00
)

// GetSsmstate System Security Monitor State This field contains the encoded state of the SSM's state machine
func (r *RegisterHpsrType) GetSsmstate() RegisterHpsrFieldSsm_stateEnumType {
	return RegisterHpsrFieldSsm_stateEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterHpsrFieldSsmstateMask) >> RegisterHpsrFieldSsmstateShift)
}

type RegisterHpsrFieldSecurity_configEnumType uint8

const (
	// RegisterHpsrFieldSecurityconfigEnumFab_config FAB configuration
	RegisterHpsrFieldSecurityconfigEnumFab_config RegisterHpsrFieldSecurity_configEnumType = 0x0

	// RegisterHpsrFieldSecurityconfigEnumOpen_config OPEN configuration
	RegisterHpsrFieldSecurityconfigEnumOpen_config RegisterHpsrFieldSecurity_configEnumType = 0x1

	// RegisterHpsrFieldSecurityconfigEnumOpen_config_2 OPEN configuration
	RegisterHpsrFieldSecurityconfigEnumOpen_config_2 RegisterHpsrFieldSecurity_configEnumType = 0x2

	// RegisterHpsrFieldSecurityconfigEnumOpen_config_3 OPEN configuration
	RegisterHpsrFieldSecurityconfigEnumOpen_config_3 RegisterHpsrFieldSecurity_configEnumType = 0x3

	// RegisterHpsrFieldSecurityconfigEnumFab_config_8 FAB configuration
	RegisterHpsrFieldSecurityconfigEnumFab_config_8 RegisterHpsrFieldSecurity_configEnumType = 0x8

	// RegisterHpsrFieldSecurityconfigEnumClosed_config CLOSED configuration
	RegisterHpsrFieldSecurityconfigEnumClosed_config RegisterHpsrFieldSecurity_configEnumType = 0x9

	// RegisterHpsrFieldSecurityconfigEnumClosed_config_10 CLOSED configuration
	RegisterHpsrFieldSecurityconfigEnumClosed_config_10 RegisterHpsrFieldSecurity_configEnumType = 0xa

	// RegisterHpsrFieldSecurityconfigEnumClosed_config_11 CLOSED configuration
	RegisterHpsrFieldSecurityconfigEnumClosed_config_11 RegisterHpsrFieldSecurity_configEnumType = 0xb

	RegisterHpsrFieldSecurityconfigShift = 12
	RegisterHpsrFieldSecurityconfigMask  = 0xf000
)

// GetSecurityconfig Security Configuration This field reflects the settings of the sys_secure_boot input and the three security configuration inputs to SNVS
func (r *RegisterHpsrType) GetSecurityconfig() RegisterHpsrFieldSecurity_configEnumType {
	return RegisterHpsrFieldSecurity_configEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterHpsrFieldSecurityconfigMask) >> RegisterHpsrFieldSecurityconfigShift)
}

const (
	RegisterHpsrFieldOtpmksyndromeShift = 16
	RegisterHpsrFieldOtpmksyndromeMask  = 0x1ff0000
)

// GetOtpmksyndrome One Time Programmable Master Key Syndrome In the case of a single-bit error, the eight lower bits of this value indicate the bit number of error location
func (r *RegisterHpsrType) GetOtpmksyndrome() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHpsrFieldOtpmksyndromeMask) >> RegisterHpsrFieldOtpmksyndromeShift)
}

type RegisterHpsrFieldOtpmk_zeroEnumType bool

const (
	// RegisterHpsrFieldOtpmkzeroEnumOtpmk_zero_0 The OTPMK is not zero.
	RegisterHpsrFieldOtpmkzeroEnumOtpmk_zero_0 RegisterHpsrFieldOtpmk_zeroEnumType = false

	// RegisterHpsrFieldOtpmkzeroEnumOtpmk_zero_1 The OTPMK is zero.
	RegisterHpsrFieldOtpmkzeroEnumOtpmk_zero_1 RegisterHpsrFieldOtpmk_zeroEnumType = true

	RegisterHpsrFieldOtpmkzeroShift = 27
	RegisterHpsrFieldOtpmkzeroMask  = 0x8000000
)

// GetOtpmkzero One Time Programmable Master Key is Equal to Zero
func (r *RegisterHpsrType) GetOtpmkzero() RegisterHpsrFieldOtpmk_zeroEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpsrFieldOtpmkzeroMask) != 0
}

type RegisterHpsrFieldZmk_zeroEnumType bool

const (
	// RegisterHpsrFieldZmkzeroEnumZmk_zero_0 The ZMK is not zero.
	RegisterHpsrFieldZmkzeroEnumZmk_zero_0 RegisterHpsrFieldZmk_zeroEnumType = false

	// RegisterHpsrFieldZmkzeroEnumZmk_zero_1 The ZMK is zero.
	RegisterHpsrFieldZmkzeroEnumZmk_zero_1 RegisterHpsrFieldZmk_zeroEnumType = true

	RegisterHpsrFieldZmkzeroShift = 31
	RegisterHpsrFieldZmkzeroMask  = 0x80000000
)

// GetZmkzero Zeroizable Master Key is Equal to Zero
func (r *RegisterHpsrType) GetZmkzero() RegisterHpsrFieldZmk_zeroEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpsrFieldZmkzeroMask) != 0
}

// RegisterHpsvsrType SNVS_HP Security Violation Status Register
type RegisterHpsvsrType uint32

func (r *RegisterHpsvsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHpsvsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterHpsvsrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterHpsvsrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterHpsvsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterHpsvsrFieldSv0EnumType bool

const (
	// RegisterHpsvsrFieldSv0EnumSv0_0 No Security Violation 0 security violation was detected.
	RegisterHpsvsrFieldSv0EnumSv0_0 RegisterHpsvsrFieldSv0EnumType = false

	// RegisterHpsvsrFieldSv0EnumSv0_1 Security Violation 0 security violation was detected.
	RegisterHpsvsrFieldSv0EnumSv0_1 RegisterHpsvsrFieldSv0EnumType = true

	RegisterHpsvsrFieldSv0Shift = 0
	RegisterHpsvsrFieldSv0Mask  = 0x1
)

// GetSv0 Security Violation 0 security violation was detected.
func (r *RegisterHpsvsrType) GetSv0() RegisterHpsvsrFieldSv0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpsvsrFieldSv0Mask) != 0
}

// ClearSv0 Security Violation 0 security violation was detected.
//
// ClearSv0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterHpsvsrType) ClearSv0() {
	volatile.StoreUint32((*uint32)(r), RegisterHpsvsrFieldSv0Mask)
}

type RegisterHpsvsrFieldSv1EnumType bool

const (
	// RegisterHpsvsrFieldSv1EnumSv1_0 No Security Violation 1 security violation was detected.
	RegisterHpsvsrFieldSv1EnumSv1_0 RegisterHpsvsrFieldSv1EnumType = false

	// RegisterHpsvsrFieldSv1EnumSv1_1 Security Violation 1 security violation was detected.
	RegisterHpsvsrFieldSv1EnumSv1_1 RegisterHpsvsrFieldSv1EnumType = true

	RegisterHpsvsrFieldSv1Shift = 1
	RegisterHpsvsrFieldSv1Mask  = 0x2
)

// GetSv1 Security Violation 1 security violation was detected.
func (r *RegisterHpsvsrType) GetSv1() RegisterHpsvsrFieldSv1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpsvsrFieldSv1Mask) != 0
}

// ClearSv1 Security Violation 1 security violation was detected.
//
// ClearSv1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterHpsvsrType) ClearSv1() {
	volatile.StoreUint32((*uint32)(r), RegisterHpsvsrFieldSv1Mask)
}

type RegisterHpsvsrFieldSv2EnumType bool

const (
	// RegisterHpsvsrFieldSv2EnumSv2_0 No Security Violation 2 security violation was detected.
	RegisterHpsvsrFieldSv2EnumSv2_0 RegisterHpsvsrFieldSv2EnumType = false

	// RegisterHpsvsrFieldSv2EnumSv2_1 Security Violation 2 security violation was detected.
	RegisterHpsvsrFieldSv2EnumSv2_1 RegisterHpsvsrFieldSv2EnumType = true

	RegisterHpsvsrFieldSv2Shift = 2
	RegisterHpsvsrFieldSv2Mask  = 0x4
)

// GetSv2 Security Violation 2 security violation was detected.
func (r *RegisterHpsvsrType) GetSv2() RegisterHpsvsrFieldSv2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpsvsrFieldSv2Mask) != 0
}

// ClearSv2 Security Violation 2 security violation was detected.
//
// ClearSv2 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterHpsvsrType) ClearSv2() {
	volatile.StoreUint32((*uint32)(r), RegisterHpsvsrFieldSv2Mask)
}

type RegisterHpsvsrFieldSv3EnumType bool

const (
	// RegisterHpsvsrFieldSv3EnumSv3_0 No Security Violation 3 security violation was detected.
	RegisterHpsvsrFieldSv3EnumSv3_0 RegisterHpsvsrFieldSv3EnumType = false

	// RegisterHpsvsrFieldSv3EnumSv3_1 Security Violation 3 security violation was detected.
	RegisterHpsvsrFieldSv3EnumSv3_1 RegisterHpsvsrFieldSv3EnumType = true

	RegisterHpsvsrFieldSv3Shift = 3
	RegisterHpsvsrFieldSv3Mask  = 0x8
)

// GetSv3 Security Violation 3 security violation was detected.
func (r *RegisterHpsvsrType) GetSv3() RegisterHpsvsrFieldSv3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpsvsrFieldSv3Mask) != 0
}

// ClearSv3 Security Violation 3 security violation was detected.
//
// ClearSv3 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterHpsvsrType) ClearSv3() {
	volatile.StoreUint32((*uint32)(r), RegisterHpsvsrFieldSv3Mask)
}

type RegisterHpsvsrFieldSv4EnumType bool

const (
	// RegisterHpsvsrFieldSv4EnumSv4_0 No Security Violation 4 security violation was detected.
	RegisterHpsvsrFieldSv4EnumSv4_0 RegisterHpsvsrFieldSv4EnumType = false

	// RegisterHpsvsrFieldSv4EnumSv4_1 Security Violation 4 security violation was detected.
	RegisterHpsvsrFieldSv4EnumSv4_1 RegisterHpsvsrFieldSv4EnumType = true

	RegisterHpsvsrFieldSv4Shift = 4
	RegisterHpsvsrFieldSv4Mask  = 0x10
)

// GetSv4 Security Violation 4 security violation was detected.
func (r *RegisterHpsvsrType) GetSv4() RegisterHpsvsrFieldSv4EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpsvsrFieldSv4Mask) != 0
}

// ClearSv4 Security Violation 4 security violation was detected.
//
// ClearSv4 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterHpsvsrType) ClearSv4() {
	volatile.StoreUint32((*uint32)(r), RegisterHpsvsrFieldSv4Mask)
}

type RegisterHpsvsrFieldSv5EnumType bool

const (
	// RegisterHpsvsrFieldSv5EnumSv5_0 No Security Violation 5 security violation was detected.
	RegisterHpsvsrFieldSv5EnumSv5_0 RegisterHpsvsrFieldSv5EnumType = false

	// RegisterHpsvsrFieldSv5EnumSv5_1 Security Violation 5 security violation was detected.
	RegisterHpsvsrFieldSv5EnumSv5_1 RegisterHpsvsrFieldSv5EnumType = true

	RegisterHpsvsrFieldSv5Shift = 5
	RegisterHpsvsrFieldSv5Mask  = 0x20
)

// GetSv5 Security Violation 5 security violation was detected.
func (r *RegisterHpsvsrType) GetSv5() RegisterHpsvsrFieldSv5EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpsvsrFieldSv5Mask) != 0
}

// ClearSv5 Security Violation 5 security violation was detected.
//
// ClearSv5 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterHpsvsrType) ClearSv5() {
	volatile.StoreUint32((*uint32)(r), RegisterHpsvsrFieldSv5Mask)
}

const (
	RegisterHpsvsrFieldSwsvShift = 13
	RegisterHpsvsrFieldSwsvMask  = 0x2000
)

// GetSwsv Software Security Violation This bit is a read-only copy of the SW_SV bit in the HP Command Register
func (r *RegisterHpsvsrType) GetSwsv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpsvsrFieldSwsvMask) != 0
}

const (
	RegisterHpsvsrFieldSwfsvShift = 14
	RegisterHpsvsrFieldSwfsvMask  = 0x4000
)

// GetSwfsv Software Fatal Security Violation This bit is a read-only copy of the SW_FSV bit in the HP Command Register
func (r *RegisterHpsvsrType) GetSwfsv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpsvsrFieldSwfsvMask) != 0
}

const (
	RegisterHpsvsrFieldSwlpsvShift = 15
	RegisterHpsvsrFieldSwlpsvMask  = 0x8000
)

// GetSwlpsv LP Software Security Violation This bit is a read-only copy of the SW_LPSV bit in the HP Command Register
func (r *RegisterHpsvsrType) GetSwlpsv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpsvsrFieldSwlpsvMask) != 0
}

const (
	RegisterHpsvsrFieldZmksyndromeShift = 16
	RegisterHpsvsrFieldZmksyndromeMask  = 0x1ff0000
)

// GetZmksyndrome Zeroizable Master Key Syndrome The ZMK syndrome indicates the single-bit error location and parity for the ZMK register
func (r *RegisterHpsvsrType) GetZmksyndrome() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHpsvsrFieldZmksyndromeMask) >> RegisterHpsvsrFieldZmksyndromeShift)
}

type RegisterHpsvsrFieldZmk_ecc_failEnumType bool

const (
	// RegisterHpsvsrFieldZmkeccfailEnumZmk_ecc_fail_0 ZMK ECC Failure was not detected.
	RegisterHpsvsrFieldZmkeccfailEnumZmk_ecc_fail_0 RegisterHpsvsrFieldZmk_ecc_failEnumType = false

	// RegisterHpsvsrFieldZmkeccfailEnumZmk_ecc_fail_1 ZMK ECC Failure was detected.
	RegisterHpsvsrFieldZmkeccfailEnumZmk_ecc_fail_1 RegisterHpsvsrFieldZmk_ecc_failEnumType = true

	RegisterHpsvsrFieldZmkeccfailShift = 27
	RegisterHpsvsrFieldZmkeccfailMask  = 0x8000000
)

// GetZmkeccfail Zeroizable Master Key Error Correcting Code Check Failure When set, this bit triggers a bad key violation to the SSM and a security violation to the SNVS_LP section, which clears security sensitive data
func (r *RegisterHpsvsrType) GetZmkeccfail() RegisterHpsvsrFieldZmk_ecc_failEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpsvsrFieldZmkeccfailMask) != 0
}

// ClearZmkeccfail Zeroizable Master Key Error Correcting Code Check Failure When set, this bit triggers a bad key violation to the SSM and a security violation to the SNVS_LP section, which clears security sensitive data
//
// ClearZmkeccfail clears the field, leaving the other action fields of the register as they are.
func (r *RegisterHpsvsrType) ClearZmkeccfail() {
	volatile.StoreUint32((*uint32)(r), RegisterHpsvsrFieldZmkeccfailMask)
}

const (
	RegisterHpsvsrFieldLpsecvioShift = 31
	RegisterHpsvsrFieldLpsecvioMask  = 0x80000000
)

// GetLpsecvio LP Security Violation A security volation was detected in the SNVS low power section.
func (r *RegisterHpsvsrType) GetLpsecvio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHpsvsrFieldLpsecvioMask) != 0
}

// RegisterHphacivrType SNVS_HP High Assurance Counter IV Register
type RegisterHphacivrType uint32

func (r *RegisterHphacivrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHphacivrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHphacivrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHphacivrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHphacivrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHphacivrFieldHaccounterivShift = 0
	RegisterHphacivrFieldHaccounterivMask  = 0xffffffff
)

// GetHaccounteriv High Assurance Counter Initial Value This register is used to set the starting count value to the high assurance counter
func (r *RegisterHphacivrType) GetHaccounteriv() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHphacivrFieldHaccounterivMask) >> RegisterHphacivrFieldHaccounterivShift)
}

// SetHaccounteriv High Assurance Counter Initial Value This register is used to set the starting count value to the high assurance counter
func (r *RegisterHphacivrType) SetHaccounteriv(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHphacivrFieldHaccounterivMask)|(uint32(value)<<RegisterHphacivrFieldHaccounterivShift))
}

// RegisterHphacrType SNVS_HP High Assurance Counter Register
type RegisterHphacrType uint32

func (r *RegisterHphacrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHphacrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHphacrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHphacrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHphacrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHphacrFieldHaccounterShift = 0
	RegisterHphacrFieldHaccounterMask  = 0xffffffff
)

// GetHaccounter High Assurance Counter When the HAC_EN bit is set and the SSM is in the soft fail state, this counter starts to count down with the system clock
func (r *RegisterHphacrType) GetHaccounter() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHphacrFieldHaccounterMask) >> RegisterHphacrFieldHaccounterShift)
}

// RegisterHprtcmrType SNVS_HP Real Time Counter MSB Register
type RegisterHprtcmrType uint32

func (r *RegisterHprtcmrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHprtcmrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHprtcmrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHprtcmrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHprtcmrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHprtcmrFieldRtcShift = 0
	RegisterHprtcmrFieldRtcMask  = 0x7fff
)

// GetRtc HP Real Time Counter The most-significant 15 bits of the RTC
func (r *RegisterHprtcmrType) GetRtc() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHprtcmrFieldRtcMask) >> RegisterHprtcmrFieldRtcShift)
}

// SetRtc HP Real Time Counter The most-significant 15 bits of the RTC
func (r *RegisterHprtcmrType) SetRtc(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHprtcmrFieldRtcMask)|(uint32(value)<<RegisterHprtcmrFieldRtcShift))
}

// RegisterHprtclrType SNVS_HP Real Time Counter LSB Register
type RegisterHprtclrType uint32

func (r *RegisterHprtclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHprtclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHprtclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHprtclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHprtclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHprtclrFieldRtcShift = 0
	RegisterHprtclrFieldRtcMask  = 0xffffffff
)

// GetRtc HP Real Time Counter least-significant 32 bits
func (r *RegisterHprtclrType) GetRtc() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHprtclrFieldRtcMask) >> RegisterHprtclrFieldRtcShift)
}

// SetRtc HP Real Time Counter least-significant 32 bits
func (r *RegisterHprtclrType) SetRtc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHprtclrFieldRtcMask)|(uint32(value)<<RegisterHprtclrFieldRtcShift))
}

// RegisterHptamrType SNVS_HP Time Alarm MSB Register
type RegisterHptamrType uint32

func (r *RegisterHptamrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHptamrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHptamrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHptamrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHptamrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHptamrFieldHptamsShift = 0
	RegisterHptamrFieldHptamsMask  = 0x7fff
)

// GetHptams HP Time Alarm, most-significant 15 bits
func (r *RegisterHptamrType) GetHptams() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHptamrFieldHptamsMask) >> RegisterHptamrFieldHptamsShift)
}

// SetHptams HP Time Alarm, most-significant 15 bits
func (r *RegisterHptamrType) SetHptams(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHptamrFieldHptamsMask)|(uint32(value)<<RegisterHptamrFieldHptamsShift))
}

// RegisterHptalrType SNVS_HP Time Alarm LSB Register
type RegisterHptalrType uint32

func (r *RegisterHptalrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHptalrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHptalrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHptalrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHptalrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHptalrFieldHptalsShift = 0
	RegisterHptalrFieldHptalsMask  = 0xffffffff
)

// GetHptals HP Time Alarm, 32 least-significant bits
func (r *RegisterHptalrType) GetHptals() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHptalrFieldHptalsMask) >> RegisterHptalrFieldHptalsShift)
}

// SetHptals HP Time Alarm, 32 least-significant bits
func (r *RegisterHptalrType) SetHptals(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHptalrFieldHptalsMask)|(uint32(value)<<RegisterHptalrFieldHptalsShift))
}

// RegisterLplrType SNVS_LP Lock Register
type RegisterLplrType uint32

func (r *RegisterLplrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLplrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLplrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLplrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLplrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterLplrFieldZmk_whlEnumType bool

const (
	// RegisterLplrFieldZmkwhlEnumZmk_whl_0 Write access is allowed.
	RegisterLplrFieldZmkwhlEnumZmk_whl_0 RegisterLplrFieldZmk_whlEnumType = false

	// RegisterLplrFieldZmkwhlEnumZmk_whl_1 Write access is not allowed.
	RegisterLplrFieldZmkwhlEnumZmk_whl_1 RegisterLplrFieldZmk_whlEnumType = true

	RegisterLplrFieldZmkwhlShift = 0
	RegisterLplrFieldZmkwhlMask  = 0x1
)

// GetZmkwhl Zeroizable Master Key Write Hard Lock When set, prevents any writes (software and hardware) to the ZMK registers and ZMK_HWP, ZMK_VAL, and ZMK_ECC_EN fields of the LPMKCR
func (r *RegisterLplrType) GetZmkwhl() RegisterLplrFieldZmk_whlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLplrFieldZmkwhlMask) != 0
}

// SetZmkwhl Zeroizable Master Key Write Hard Lock When set, prevents any writes (software and hardware) to the ZMK registers and ZMK_HWP, ZMK_VAL, and ZMK_ECC_EN fields of the LPMKCR
func (r *RegisterLplrType) SetZmkwhl(value RegisterLplrFieldZmk_whlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLplrFieldZmkwhlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLplrFieldZmkwhlMask)
	}
}

type RegisterLplrFieldZmk_rhlEnumType bool

const (
	// RegisterLplrFieldZmkrhlEnumZmk_rhl_0 Read access is allowed (only in software programming mode).
	RegisterLplrFieldZmkrhlEnumZmk_rhl_0 RegisterLplrFieldZmk_rhlEnumType = false

	// RegisterLplrFieldZmkrhlEnumZmk_rhl_1 Read access is not allowed.
	RegisterLplrFieldZmkrhlEnumZmk_rhl_1 RegisterLplrFieldZmk_rhlEnumType = true

	RegisterLplrFieldZmkrhlShift = 1
	RegisterLplrFieldZmkrhlMask  = 0x2
)

// GetZmkrhl Zeroizable Master Key Read Hard Lock When set, prevents any software reads to the ZMK registers and ZMK_ECC_VALUE field of the LPMKCR
func (r *RegisterLplrType) GetZmkrhl() RegisterLplrFieldZmk_rhlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLplrFieldZmkrhlMask) != 0
}

// SetZmkrhl Zeroizable Master Key Read Hard Lock When set, prevents any software reads to the ZMK registers and ZMK_ECC_VALUE field of the LPMKCR
func (r *RegisterLplrType) SetZmkrhl(value RegisterLplrFieldZmk_rhlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLplrFieldZmkrhlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLplrFieldZmkrhlMask)
	}
}

type RegisterLplrFieldSrtc_hlEnumType bool

const (
	// RegisterLplrFieldSrtchlEnumSrtc_hl_0 Write access is allowed.
	RegisterLplrFieldSrtchlEnumSrtc_hl_0 RegisterLplrFieldSrtc_hlEnumType = false

	// RegisterLplrFieldSrtchlEnumSrtc_hl_1 Write access is not allowed.
	RegisterLplrFieldSrtchlEnumSrtc_hl_1 RegisterLplrFieldSrtc_hlEnumType = true

	RegisterLplrFieldSrtchlShift = 2
	RegisterLplrFieldSrtchlMask  = 0x4
)

// GetSrtchl Secure Real Time Counter Hard Lock When set, prevents any writes to the SRTC registers, SRTC_ENV, and SRTC_INV_EN bits
func (r *RegisterLplrType) GetSrtchl() RegisterLplrFieldSrtc_hlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLplrFieldSrtchlMask) != 0
}

// SetSrtchl Secure Real Time Counter Hard Lock When set, prevents any writes to the SRTC registers, SRTC_ENV, and SRTC_INV_EN bits
func (r *RegisterLplrType) SetSrtchl(value RegisterLplrFieldSrtc_hlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLplrFieldSrtchlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLplrFieldSrtchlMask)
	}
}

type RegisterLplrFieldLpcalb_hlEnumType bool

const (
	// RegisterLplrFieldLpcalbhlEnumLpcalb_hl_0 Write access is allowed.
	RegisterLplrFieldLpcalbhlEnumLpcalb_hl_0 RegisterLplrFieldLpcalb_hlEnumType = false

	// RegisterLplrFieldLpcalbhlEnumLpcalb_hl_1 Write access is not allowed.
	RegisterLplrFieldLpcalbhlEnumLpcalb_hl_1 RegisterLplrFieldLpcalb_hlEnumType = true

	RegisterLplrFieldLpcalbhlShift = 3
	RegisterLplrFieldLpcalbhlMask  = 0x8
)

// GetLpcalbhl LP Calibration Hard Lock When set, prevents any writes to the LP Calibration Value (LPCALB_VAL) and LP Calibration Enable (LPCALB_EN)
func (r *RegisterLplrType) GetLpcalbhl() RegisterLplrFieldLpcalb_hlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLplrFieldLpcalbhlMask) != 0
}

// SetLpcalbhl LP Calibration Hard Lock When set, prevents any writes to the LP Calibration Value (LPCALB_VAL) and LP Calibration Enable (LPCALB_EN)
func (r *RegisterLplrType) SetLpcalbhl(value RegisterLplrFieldLpcalb_hlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLplrFieldLpcalbhlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLplrFieldLpcalbhlMask)
	}
}

type RegisterLplrFieldMc_hlEnumType bool

const (
	// RegisterLplrFieldMchlEnumMc_hl_0 Write access (increment) is allowed.
	RegisterLplrFieldMchlEnumMc_hl_0 RegisterLplrFieldMc_hlEnumType = false

	// RegisterLplrFieldMchlEnumMc_hl_1 Write access (increment) is not allowed.
	RegisterLplrFieldMchlEnumMc_hl_1 RegisterLplrFieldMc_hlEnumType = true

	RegisterLplrFieldMchlShift = 4
	RegisterLplrFieldMchlMask  = 0x10
)

// GetMchl Monotonic Counter Hard Lock When set, prevents any writes (increments) to the MC Registers and MC_ENV bit
func (r *RegisterLplrType) GetMchl() RegisterLplrFieldMc_hlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLplrFieldMchlMask) != 0
}

// SetMchl Monotonic Counter Hard Lock When set, prevents any writes (increments) to the MC Registers and MC_ENV bit
func (r *RegisterLplrType) SetMchl(value RegisterLplrFieldMc_hlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLplrFieldMchlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLplrFieldMchlMask)
	}
}

type RegisterLplrFieldGpr_hlEnumType bool

const (
	// RegisterLplrFieldGprhlEnumGpr_hl_0 Write access is allowed.
	RegisterLplrFieldGprhlEnumGpr_hl_0 RegisterLplrFieldGpr_hlEnumType = false

	// RegisterLplrFieldGprhlEnumGpr_hl_1 Write access is not allowed.
	RegisterLplrFieldGprhlEnumGpr_hl_1 RegisterLplrFieldGpr_hlEnumType = true

	RegisterLplrFieldGprhlShift = 5
	RegisterLplrFieldGprhlMask  = 0x20
)

// GetGprhl General Purpose Register Hard Lock When set, prevents any writes to the GPR
func (r *RegisterLplrType) GetGprhl() RegisterLplrFieldGpr_hlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLplrFieldGprhlMask) != 0
}

// SetGprhl General Purpose Register Hard Lock When set, prevents any writes to the GPR
func (r *RegisterLplrType) SetGprhl(value RegisterLplrFieldGpr_hlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLplrFieldGprhlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLplrFieldGprhlMask)
	}
}

type RegisterLplrFieldLpsvcr_hlEnumType bool

const (
	// RegisterLplrFieldLpsvcrhlEnumLpsvcr_hl_0 Write access is allowed.
	RegisterLplrFieldLpsvcrhlEnumLpsvcr_hl_0 RegisterLplrFieldLpsvcr_hlEnumType = false

	// RegisterLplrFieldLpsvcrhlEnumLpsvcr_hl_1 Write access is not allowed.
	RegisterLplrFieldLpsvcrhlEnumLpsvcr_hl_1 RegisterLplrFieldLpsvcr_hlEnumType = true

	RegisterLplrFieldLpsvcrhlShift = 6
	RegisterLplrFieldLpsvcrhlMask  = 0x40
)

// GetLpsvcrhl LP Security Violation Control Register Hard Lock When set, prevents any writes to the LPSVCR
func (r *RegisterLplrType) GetLpsvcrhl() RegisterLplrFieldLpsvcr_hlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLplrFieldLpsvcrhlMask) != 0
}

// SetLpsvcrhl LP Security Violation Control Register Hard Lock When set, prevents any writes to the LPSVCR
func (r *RegisterLplrType) SetLpsvcrhl(value RegisterLplrFieldLpsvcr_hlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLplrFieldLpsvcrhlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLplrFieldLpsvcrhlMask)
	}
}

type RegisterLplrFieldLptdcr_hlEnumType bool

const (
	// RegisterLplrFieldLptdcrhlEnumLptdcr_hl_0 Write access is allowed.
	RegisterLplrFieldLptdcrhlEnumLptdcr_hl_0 RegisterLplrFieldLptdcr_hlEnumType = false

	// RegisterLplrFieldLptdcrhlEnumLptdcr_hl_1 Write access is not allowed.
	RegisterLplrFieldLptdcrhlEnumLptdcr_hl_1 RegisterLplrFieldLptdcr_hlEnumType = true

	RegisterLplrFieldLptdcrhlShift = 8
	RegisterLplrFieldLptdcrhlMask  = 0x100
)

// GetLptdcrhl LP Tamper Detectors Configuration Register Hard Lock When set, prevents any writes to the LPTDCR
func (r *RegisterLplrType) GetLptdcrhl() RegisterLplrFieldLptdcr_hlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLplrFieldLptdcrhlMask) != 0
}

// SetLptdcrhl LP Tamper Detectors Configuration Register Hard Lock When set, prevents any writes to the LPTDCR
func (r *RegisterLplrType) SetLptdcrhl(value RegisterLplrFieldLptdcr_hlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLplrFieldLptdcrhlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLplrFieldLptdcrhlMask)
	}
}

type RegisterLplrFieldMks_hlEnumType bool

const (
	// RegisterLplrFieldMkshlEnumMks_hl_0 Write access is allowed.
	RegisterLplrFieldMkshlEnumMks_hl_0 RegisterLplrFieldMks_hlEnumType = false

	// RegisterLplrFieldMkshlEnumMks_hl_1 Write access is not allowed.
	RegisterLplrFieldMkshlEnumMks_hl_1 RegisterLplrFieldMks_hlEnumType = true

	RegisterLplrFieldMkshlShift = 9
	RegisterLplrFieldMkshlMask  = 0x200
)

// GetMkshl Master Key Select Hard Lock When set, prevents any writes to the MASTER_KEY_SEL field of the LP Master Key Control Register
func (r *RegisterLplrType) GetMkshl() RegisterLplrFieldMks_hlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLplrFieldMkshlMask) != 0
}

// SetMkshl Master Key Select Hard Lock When set, prevents any writes to the MASTER_KEY_SEL field of the LP Master Key Control Register
func (r *RegisterLplrType) SetMkshl(value RegisterLplrFieldMks_hlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLplrFieldMkshlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLplrFieldMkshlMask)
	}
}

// RegisterLpcrType SNVS_LP Control Register
type RegisterLpcrType uint32

func (r *RegisterLpcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLpcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLpcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLpcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLpcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterLpcrFieldSrtc_envEnumType bool

const (
	// RegisterLpcrFieldSrtcenvEnumSrtc_env_0 SRTC is disabled or invalid.
	RegisterLpcrFieldSrtcenvEnumSrtc_env_0 RegisterLpcrFieldSrtc_envEnumType = false

	// RegisterLpcrFieldSrtcenvEnumSrtc_env_1 SRTC is enabled and valid.
	RegisterLpcrFieldSrtcenvEnumSrtc_env_1 RegisterLpcrFieldSrtc_envEnumType = true

	RegisterLpcrFieldSrtcenvShift = 0
	RegisterLpcrFieldSrtcenvMask  = 0x1
)

// GetSrtcenv Secure Real Time Counter Enabled and Valid When set, the SRTC becomes operational
func (r *RegisterLpcrType) GetSrtcenv() RegisterLpcrFieldSrtc_envEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLpcrFieldSrtcenvMask) != 0
}

// SetSrtcenv Secure Real Time Counter Enabled and Valid When set, the SRTC becomes operational
func (r *RegisterLpcrType) SetSrtcenv(value RegisterLpcrFieldSrtc_envEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLpcrFieldSrtcenvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLpcrFieldSrtcenvMask)
	}
}

type RegisterLpcrFieldLpta_enEnumType bool

const (
	// RegisterLpcrFieldLptaenEnumLpta_en_0 LP time alarm interrupt is disabled.
	RegisterLpcrFieldLptaenEnumLpta_en_0 RegisterLpcrFieldLpta_enEnumType = false

	// RegisterLpcrFieldLptaenEnumLpta_en_1 LP time alarm interrupt is enabled.
	RegisterLpcrFieldLptaenEnumLpta_en_1 RegisterLpcrFieldLpta_enEnumType = true

	RegisterLpcrFieldLptaenShift = 1
	RegisterLpcrFieldLptaenMask  = 0x2
)

// GetLptaen LP Time Alarm Enable When set, the SNVS functional interrupt is asserted if the LP Time Alarm Register is equal to the 32 MSBs of the secure real time counter
func (r *RegisterLpcrType) GetLptaen() RegisterLpcrFieldLpta_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLpcrFieldLptaenMask) != 0
}

// SetLptaen LP Time Alarm Enable When set, the SNVS functional interrupt is asserted if the LP Time Alarm Register is equal to the 32 MSBs of the secure real time counter
func (r *RegisterLpcrType) SetLptaen(value RegisterLpcrFieldLpta_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLpcrFieldLptaenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLpcrFieldLptaenMask)
	}
}

type RegisterLpcrFieldMc_envEnumType bool

const (
	// RegisterLpcrFieldMcenvEnumMc_env_0 MC is disabled or invalid.
	RegisterLpcrFieldMcenvEnumMc_env_0 RegisterLpcrFieldMc_envEnumType = false

	// RegisterLpcrFieldMcenvEnumMc_env_1 MC is enabled and valid.
	RegisterLpcrFieldMcenvEnumMc_env_1 RegisterLpcrFieldMc_envEnumType = true

	RegisterLpcrFieldMcenvShift = 2
	RegisterLpcrFieldMcenvMask  = 0x4
)

// GetMcenv Monotonic Counter Enabled and Valid When set, the MC can be incremented (by write transaction to the LPSMCMR or LPSMCLR)
func (r *RegisterLpcrType) GetMcenv() RegisterLpcrFieldMc_envEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLpcrFieldMcenvMask) != 0
}

// SetMcenv Monotonic Counter Enabled and Valid When set, the MC can be incremented (by write transaction to the LPSMCMR or LPSMCLR)
func (r *RegisterLpcrType) SetMcenv(value RegisterLpcrFieldMc_envEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLpcrFieldMcenvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLpcrFieldMcenvMask)
	}
}

const (
	RegisterLpcrFieldLpwuienShift = 3
	RegisterLpcrFieldLpwuienMask  = 0x8
)

// GetLpwuien LP Wake-Up Interrupt Enable This interrupt line should be connected to the external pin and is intended to inform the external chip about an SNVS_LP event (tamper event, MC rollover, SRTC rollover, or time alarm )
func (r *RegisterLpcrType) GetLpwuien() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLpcrFieldLpwuienMask) != 0
}

// SetLpwuien LP Wake-Up Interrupt Enable This interrupt line should be connected to the external pin and is intended to inform the external chip about an SNVS_LP event (tamper event, MC rollover, SRTC rollover, or time alarm )
func (r *RegisterLpcrType) SetLpwuien(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLpcrFieldLpwuienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLpcrFieldLpwuienMask)
	}
}

type RegisterLpcrFieldSrtc_inv_enEnumType bool

const (
	// RegisterLpcrFieldSrtcinvenEnumSrtc_inv_en_0 SRTC stays valid in the case of security violation.
	RegisterLpcrFieldSrtcinvenEnumSrtc_inv_en_0 RegisterLpcrFieldSrtc_inv_enEnumType = false

	// RegisterLpcrFieldSrtcinvenEnumSrtc_inv_en_1 SRTC is invalidated in the case of security violation.
	RegisterLpcrFieldSrtcinvenEnumSrtc_inv_en_1 RegisterLpcrFieldSrtc_inv_enEnumType = true

	RegisterLpcrFieldSrtcinvenShift = 4
	RegisterLpcrFieldSrtcinvenMask  = 0x10
)

// GetSrtcinven If this bit is 1, in the case of a security violation the SRTC stops counting and the SRTC is invalidated (SRTC_ENV bit is cleared)
func (r *RegisterLpcrType) GetSrtcinven() RegisterLpcrFieldSrtc_inv_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLpcrFieldSrtcinvenMask) != 0
}

// SetSrtcinven If this bit is 1, in the case of a security violation the SRTC stops counting and the SRTC is invalidated (SRTC_ENV bit is cleared)
func (r *RegisterLpcrType) SetSrtcinven(value RegisterLpcrFieldSrtc_inv_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLpcrFieldSrtcinvenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLpcrFieldSrtcinvenMask)
	}
}

type RegisterLpcrFieldDp_enEnumType bool

const (
	// RegisterLpcrFieldDpenEnumDp_en_0 Smart PMIC enabled.
	RegisterLpcrFieldDpenEnumDp_en_0 RegisterLpcrFieldDp_enEnumType = false

	// RegisterLpcrFieldDpenEnumDp_en_1 Dumb PMIC enabled.
	RegisterLpcrFieldDpenEnumDp_en_1 RegisterLpcrFieldDp_enEnumType = true

	RegisterLpcrFieldDpenShift = 5
	RegisterLpcrFieldDpenMask  = 0x20
)

// GetDpen Dumb PMIC Enabled When set, software can control the system power
func (r *RegisterLpcrType) GetDpen() RegisterLpcrFieldDp_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLpcrFieldDpenMask) != 0
}

// SetDpen Dumb PMIC Enabled When set, software can control the system power
func (r *RegisterLpcrType) SetDpen(value RegisterLpcrFieldDp_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLpcrFieldDpenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLpcrFieldDpenMask)
	}
}

type RegisterLpcrFieldTopEnumType bool

const (
	// RegisterLpcrFieldTopEnumTop_0 Leave system power on.
	RegisterLpcrFieldTopEnumTop_0 RegisterLpcrFieldTopEnumType = false

	// RegisterLpcrFieldTopEnumTop_1 Turn off system power.
	RegisterLpcrFieldTopEnumTop_1 RegisterLpcrFieldTopEnumType = true

	RegisterLpcrFieldTopShift = 6
	RegisterLpcrFieldTopMask  = 0x40
)

// GetTop Turn off System Power Asserting this bit causes a signal to be sent to the Power Management IC to turn off the system power
func (r *RegisterLpcrType) GetTop() RegisterLpcrFieldTopEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLpcrFieldTopMask) != 0
}

// SetTop Turn off System Power Asserting this bit causes a signal to be sent to the Power Management IC to turn off the system power
func (r *RegisterLpcrType) SetTop(value RegisterLpcrFieldTopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLpcrFieldTopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLpcrFieldTopMask)
	}
}

const (
	RegisterLpcrFieldPwrglitchenShift = 7
	RegisterLpcrFieldPwrglitchenMask  = 0x80
)

// GetPwrglitchen Power Glitch Enable By default the detection of a power glitch does not cause the pmic_en_b signal to be asserted
func (r *RegisterLpcrType) GetPwrglitchen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLpcrFieldPwrglitchenMask) != 0
}

// SetPwrglitchen Power Glitch Enable By default the detection of a power glitch does not cause the pmic_en_b signal to be asserted
func (r *RegisterLpcrType) SetPwrglitchen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLpcrFieldPwrglitchenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLpcrFieldPwrglitchenMask)
	}
}

type RegisterLpcrFieldLpcalb_enEnumType bool

const (
	// RegisterLpcrFieldLpcalbenEnumLpcalb_en_0 SRTC Time calibration is disabled.
	RegisterLpcrFieldLpcalbenEnumLpcalb_en_0 RegisterLpcrFieldLpcalb_enEnumType = false

	// RegisterLpcrFieldLpcalbenEnumLpcalb_en_1 SRTC Time calibration is enabled.
	RegisterLpcrFieldLpcalbenEnumLpcalb_en_1 RegisterLpcrFieldLpcalb_enEnumType = true

	RegisterLpcrFieldLpcalbenShift = 8
	RegisterLpcrFieldLpcalbenMask  = 0x100
)

// GetLpcalben LP Calibration Enable When set, enables the SRTC calibration mechanism
func (r *RegisterLpcrType) GetLpcalben() RegisterLpcrFieldLpcalb_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLpcrFieldLpcalbenMask) != 0
}

// SetLpcalben LP Calibration Enable When set, enables the SRTC calibration mechanism
func (r *RegisterLpcrType) SetLpcalben(value RegisterLpcrFieldLpcalb_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLpcrFieldLpcalbenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLpcrFieldLpcalbenMask)
	}
}

type RegisterLpcrFieldLpcalb_valEnumType uint8

const (
	// RegisterLpcrFieldLpcalbvalEnumLpcalb_val_0 +0 counts per each 32768 ticks of the counter clock
	RegisterLpcrFieldLpcalbvalEnumLpcalb_val_0 RegisterLpcrFieldLpcalb_valEnumType = 0x0

	// RegisterLpcrFieldLpcalbvalEnumLpcalb_val_1 +1 counts per each 32768 ticks of the counter clock
	RegisterLpcrFieldLpcalbvalEnumLpcalb_val_1 RegisterLpcrFieldLpcalb_valEnumType = 0x1

	// RegisterLpcrFieldLpcalbvalEnumLpcalb_val_2 +2 counts per each 32768 ticks of the counter clock
	RegisterLpcrFieldLpcalbvalEnumLpcalb_val_2 RegisterLpcrFieldLpcalb_valEnumType = 0x2

	// RegisterLpcrFieldLpcalbvalEnumLpcalb_val_15 +15 counts per each 32768 ticks of the counter clock
	RegisterLpcrFieldLpcalbvalEnumLpcalb_val_15 RegisterLpcrFieldLpcalb_valEnumType = 0xf

	// RegisterLpcrFieldLpcalbvalEnumLpcalb_val_16 -16 counts per each 32768 ticks of the counter clock
	RegisterLpcrFieldLpcalbvalEnumLpcalb_val_16 RegisterLpcrFieldLpcalb_valEnumType = 0x10

	// RegisterLpcrFieldLpcalbvalEnumLpcalb_val_17 -15 counts per each 32768 ticks of the counter clock
	RegisterLpcrFieldLpcalbvalEnumLpcalb_val_17 RegisterLpcrFieldLpcalb_valEnumType = 0x11

	// RegisterLpcrFieldLpcalbvalEnumLpcalb_val_30 -2 counts per each 32768 ticks of the counter clock
	RegisterLpcrFieldLpcalbvalEnumLpcalb_val_30 RegisterLpcrFieldLpcalb_valEnumType = 0x1e

	// RegisterLpcrFieldLpcalbvalEnumLpcalb_val_31 -1 counts per each 32768 ticks of the counter clock
	RegisterLpcrFieldLpcalbvalEnumLpcalb_val_31 RegisterLpcrFieldLpcalb_valEnumType = 0x1f

	RegisterLpcrFieldLpcalbvalShift = 10
	RegisterLpcrFieldLpcalbvalMask  = 0x7c00
)

// GetLpcalbval LP Calibration Value Defines signed calibration value for SRTC
func (r *RegisterLpcrType) GetLpcalbval() RegisterLpcrFieldLpcalb_valEnumType {
	return RegisterLpcrFieldLpcalb_valEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterLpcrFieldLpcalbvalMask) >> RegisterLpcrFieldLpcalbvalShift)
}

// SetLpcalbval LP Calibration Value Defines signed calibration value for SRTC
func (r *RegisterLpcrType) SetLpcalbval(value RegisterLpcrFieldLpcalb_valEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLpcrFieldLpcalbvalMask)|(uint32(value)<<RegisterLpcrFieldLpcalbvalShift))
}

const (
	RegisterLpcrFieldBtnpresstimeShift = 16
	RegisterLpcrFieldBtnpresstimeMask  = 0x30000
)

// GetBtnpresstime This field configures the button press time out values for the PMIC Logic
func (r *RegisterLpcrType) GetBtnpresstime() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLpcrFieldBtnpresstimeMask) >> RegisterLpcrFieldBtnpresstimeShift)
}

// SetBtnpresstime This field configures the button press time out values for the PMIC Logic
func (r *RegisterLpcrType) SetBtnpresstime(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLpcrFieldBtnpresstimeMask)|(uint32(value)<<RegisterLpcrFieldBtnpresstimeShift))
}

const (
	RegisterLpcrFieldDebounceShift = 18
	RegisterLpcrFieldDebounceMask  = 0xc0000
)

// GetDebounce This field configures the amount of debounce time for the BTN input signal
func (r *RegisterLpcrType) GetDebounce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLpcrFieldDebounceMask) >> RegisterLpcrFieldDebounceShift)
}

// SetDebounce This field configures the amount of debounce time for the BTN input signal
func (r *RegisterLpcrType) SetDebounce(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLpcrFieldDebounceMask)|(uint32(value)<<RegisterLpcrFieldDebounceShift))
}

const (
	RegisterLpcrFieldOntimeShift = 20
	RegisterLpcrFieldOntimeMask  = 0x300000
)

// GetOntime The ON_TIME field is used to configure the period of time after BTN is asserted before pmic_en_b is asserted to turn on the SoC power
func (r *RegisterLpcrType) GetOntime() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLpcrFieldOntimeMask) >> RegisterLpcrFieldOntimeShift)
}

// SetOntime The ON_TIME field is used to configure the period of time after BTN is asserted before pmic_en_b is asserted to turn on the SoC power
func (r *RegisterLpcrType) SetOntime(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLpcrFieldOntimeMask)|(uint32(value)<<RegisterLpcrFieldOntimeShift))
}

const (
	RegisterLpcrFieldPkenShift = 22
	RegisterLpcrFieldPkenMask  = 0x400000
)

// GetPken PMIC On Request Enable The value written to PK_EN will be asserted on output signal snvs_lp_pk_en
func (r *RegisterLpcrType) GetPken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLpcrFieldPkenMask) != 0
}

// SetPken PMIC On Request Enable The value written to PK_EN will be asserted on output signal snvs_lp_pk_en
func (r *RegisterLpcrType) SetPken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLpcrFieldPkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLpcrFieldPkenMask)
	}
}

const (
	RegisterLpcrFieldPkoverrideShift = 23
	RegisterLpcrFieldPkoverrideMask  = 0x800000
)

// GetPkoverride PMIC On Request Override The value written to PK_OVERRIDE will be asserted on output signal snvs_lp_pk_override
func (r *RegisterLpcrType) GetPkoverride() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLpcrFieldPkoverrideMask) != 0
}

// SetPkoverride PMIC On Request Override The value written to PK_OVERRIDE will be asserted on output signal snvs_lp_pk_override
func (r *RegisterLpcrType) SetPkoverride(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLpcrFieldPkoverrideMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLpcrFieldPkoverrideMask)
	}
}

const (
	RegisterLpcrFieldGprzdisShift = 24
	RegisterLpcrFieldGprzdisMask  = 0x1000000
)

// GetGprzdis General Purpose Registers Zeroization Disable
func (r *RegisterLpcrType) GetGprzdis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLpcrFieldGprzdisMask) != 0
}

// SetGprzdis General Purpose Registers Zeroization Disable
func (r *RegisterLpcrType) SetGprzdis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLpcrFieldGprzdisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLpcrFieldGprzdisMask)
	}
}

// RegisterLpmkcrType SNVS_LP Master Key Control Register
type RegisterLpmkcrType uint32

func (r *RegisterLpmkcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLpmkcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLpmkcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLpmkcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLpmkcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterLpmkcrFieldMaster_key_selEnumType uint8

const (
	// RegisterLpmkcrFieldMasterkeyselEnumMaster_key_sel_2 Select zeroizable master key when MKS_EN bit is set .
	RegisterLpmkcrFieldMasterkeyselEnumMaster_key_sel_2 RegisterLpmkcrFieldMaster_key_selEnumType = 0x2

	// RegisterLpmkcrFieldMasterkeyselEnumMaster_key_sel_3 Select combined master key when MKS_EN bit is set .
	RegisterLpmkcrFieldMasterkeyselEnumMaster_key_sel_3 RegisterLpmkcrFieldMaster_key_selEnumType = 0x3

	RegisterLpmkcrFieldMasterkeyselShift = 0
	RegisterLpmkcrFieldMasterkeyselMask  = 0x3
)

// GetMasterkeysel Master Key Select These bits select the SNVS Master Key output when Master Key Select bits are enabled by MKS_EN bit in the HPCOMR
func (r *RegisterLpmkcrType) GetMasterkeysel() RegisterLpmkcrFieldMaster_key_selEnumType {
	return RegisterLpmkcrFieldMaster_key_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterLpmkcrFieldMasterkeyselMask) >> RegisterLpmkcrFieldMasterkeyselShift)
}

// SetMasterkeysel Master Key Select These bits select the SNVS Master Key output when Master Key Select bits are enabled by MKS_EN bit in the HPCOMR
func (r *RegisterLpmkcrType) SetMasterkeysel(value RegisterLpmkcrFieldMaster_key_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLpmkcrFieldMasterkeyselMask)|(uint32(value)<<RegisterLpmkcrFieldMasterkeyselShift))
}

type RegisterLpmkcrFieldZmk_hwpEnumType bool

const (
	// RegisterLpmkcrFieldZmkhwpEnumZmk_hwp_0 ZMK is in the software programming mode.
	RegisterLpmkcrFieldZmkhwpEnumZmk_hwp_0 RegisterLpmkcrFieldZmk_hwpEnumType = false

	// RegisterLpmkcrFieldZmkhwpEnumZmk_hwp_1 ZMK is in the hardware programming mode.
	RegisterLpmkcrFieldZmkhwpEnumZmk_hwp_1 RegisterLpmkcrFieldZmk_hwpEnumType = true

	RegisterLpmkcrFieldZmkhwpShift = 2
	RegisterLpmkcrFieldZmkhwpMask  = 0x4
)

// GetZmkhwp Zeroizable Master Key hardware Programming mode When set, only the hardware key programming mechanism can set the ZMK and software cannot read it
func (r *RegisterLpmkcrType) GetZmkhwp() RegisterLpmkcrFieldZmk_hwpEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLpmkcrFieldZmkhwpMask) != 0
}

// SetZmkhwp Zeroizable Master Key hardware Programming mode When set, only the hardware key programming mechanism can set the ZMK and software cannot read it
func (r *RegisterLpmkcrType) SetZmkhwp(value RegisterLpmkcrFieldZmk_hwpEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLpmkcrFieldZmkhwpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLpmkcrFieldZmkhwpMask)
	}
}

type RegisterLpmkcrFieldZmk_valEnumType bool

const (
	// RegisterLpmkcrFieldZmkvalEnumZmk_val_0 ZMK is not valid.
	RegisterLpmkcrFieldZmkvalEnumZmk_val_0 RegisterLpmkcrFieldZmk_valEnumType = false

	// RegisterLpmkcrFieldZmkvalEnumZmk_val_1 ZMK is valid.
	RegisterLpmkcrFieldZmkvalEnumZmk_val_1 RegisterLpmkcrFieldZmk_valEnumType = true

	RegisterLpmkcrFieldZmkvalShift = 3
	RegisterLpmkcrFieldZmkvalMask  = 0x8
)

// GetZmkval Zeroizable Master Key Valid When set, the ZMK value can be selected by the master key control block for use by cryptographic modules
func (r *RegisterLpmkcrType) GetZmkval() RegisterLpmkcrFieldZmk_valEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLpmkcrFieldZmkvalMask) != 0
}

// SetZmkval Zeroizable Master Key Valid When set, the ZMK value can be selected by the master key control block for use by cryptographic modules
func (r *RegisterLpmkcrType) SetZmkval(value RegisterLpmkcrFieldZmk_valEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLpmkcrFieldZmkvalMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLpmkcrFieldZmkvalMask)
	}
}

type RegisterLpmkcrFieldZmk_ecc_enEnumType bool

const (
	// RegisterLpmkcrFieldZmkeccenEnumZmk_ecc_en_0 ZMK ECC check is disabled.
	RegisterLpmkcrFieldZmkeccenEnumZmk_ecc_en_0 RegisterLpmkcrFieldZmk_ecc_enEnumType = false

	// RegisterLpmkcrFieldZmkeccenEnumZmk_ecc_en_1 ZMK ECC check is enabled.
	RegisterLpmkcrFieldZmkeccenEnumZmk_ecc_en_1 RegisterLpmkcrFieldZmk_ecc_enEnumType = true

	RegisterLpmkcrFieldZmkeccenShift = 4
	RegisterLpmkcrFieldZmkeccenMask  = 0x10
)

// GetZmkeccen Zeroizable Master Key Error Correcting Code Check Enable Writing one to this field automatically calculates and sets the ZMK ECC value in the ZMK_ECC_VALUE field of this register
func (r *RegisterLpmkcrType) GetZmkeccen() RegisterLpmkcrFieldZmk_ecc_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLpmkcrFieldZmkeccenMask) != 0
}

// SetZmkeccen Zeroizable Master Key Error Correcting Code Check Enable Writing one to this field automatically calculates and sets the ZMK ECC value in the ZMK_ECC_VALUE field of this register
func (r *RegisterLpmkcrType) SetZmkeccen(value RegisterLpmkcrFieldZmk_ecc_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLpmkcrFieldZmkeccenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLpmkcrFieldZmkeccenMask)
	}
}

const (
	RegisterLpmkcrFieldZmkeccvalueShift = 7
	RegisterLpmkcrFieldZmkeccvalueMask  = 0xff80
)

// GetZmkeccvalue Zeroizable Master Key Error Correcting Code Value This field is automatically calculated and set when one is written into ZMK_ECC_EN bit of this register
func (r *RegisterLpmkcrType) GetZmkeccvalue() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLpmkcrFieldZmkeccvalueMask) >> RegisterLpmkcrFieldZmkeccvalueShift)
}

// RegisterLpsvcrType SNVS_LP Security Violation Control Register
type RegisterLpsvcrType uint32

func (r *RegisterLpsvcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLpsvcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLpsvcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLpsvcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLpsvcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterLpsvcrFieldSv0_enEnumType bool

const (
	// RegisterLpsvcrFieldSv0enEnumSv0_en_0 Security Violation 0 is disabled in the LP domain.
	RegisterLpsvcrFieldSv0enEnumSv0_en_0 RegisterLpsvcrFieldSv0_enEnumType = false

	// RegisterLpsvcrFieldSv0enEnumSv0_en_1 Security Violation 0 is enabled in the LP domain.
	RegisterLpsvcrFieldSv0enEnumSv0_en_1 RegisterLpsvcrFieldSv0_enEnumType = true

	RegisterLpsvcrFieldSv0enShift = 0
	RegisterLpsvcrFieldSv0enMask  = 0x1
)

// GetSv0en Security Violation 0 Enable This bit enables Security Violation 0 Input
func (r *RegisterLpsvcrType) GetSv0en() RegisterLpsvcrFieldSv0_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLpsvcrFieldSv0enMask) != 0
}

// SetSv0en Security Violation 0 Enable This bit enables Security Violation 0 Input
func (r *RegisterLpsvcrType) SetSv0en(value RegisterLpsvcrFieldSv0_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLpsvcrFieldSv0enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLpsvcrFieldSv0enMask)
	}
}

type RegisterLpsvcrFieldSv1_enEnumType bool

const (
	// RegisterLpsvcrFieldSv1enEnumSv1_en_0 Security Violation 1 is disabled in the LP domain.
	RegisterLpsvcrFieldSv1enEnumSv1_en_0 RegisterLpsvcrFieldSv1_enEnumType = false

	// RegisterLpsvcrFieldSv1enEnumSv1_en_1 Security Violation 1 is enabled in the LP domain.
	RegisterLpsvcrFieldSv1enEnumSv1_en_1 RegisterLpsvcrFieldSv1_enEnumType = true

	RegisterLpsvcrFieldSv1enShift = 1
	RegisterLpsvcrFieldSv1enMask  = 0x2
)

// GetSv1en Security Violation 1 Enable This bit enables Security Violation 1 Input
func (r *RegisterLpsvcrType) GetSv1en() RegisterLpsvcrFieldSv1_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLpsvcrFieldSv1enMask) != 0
}

// SetSv1en Security Violation 1 Enable This bit enables Security Violation 1 Input
func (r *RegisterLpsvcrType) SetSv1en(value RegisterLpsvcrFieldSv1_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLpsvcrFieldSv1enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLpsvcrFieldSv1enMask)
	}
}

type RegisterLpsvcrFieldSv2_enEnumType bool

const (
	// RegisterLpsvcrFieldSv2enEnumSv2_en_0 Security Violation 2 is disabled in the LP domain.
	RegisterLpsvcrFieldSv2enEnumSv2_en_0 RegisterLpsvcrFieldSv2_enEnumType = false

	// RegisterLpsvcrFieldSv2enEnumSv2_en_1 Security Violation 2 is enabled in the LP domain.
	RegisterLpsvcrFieldSv2enEnumSv2_en_1 RegisterLpsvcrFieldSv2_enEnumType = true

	RegisterLpsvcrFieldSv2enShift = 2
	RegisterLpsvcrFieldSv2enMask  = 0x4
)

// GetSv2en Security Violation 2 Enable This bit enables Security Violation 2 Input
func (r *RegisterLpsvcrType) GetSv2en() RegisterLpsvcrFieldSv2_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLpsvcrFieldSv2enMask) != 0
}

// SetSv2en Security Violation 2 Enable This bit enables Security Violation 2 Input
func (r *RegisterLpsvcrType) SetSv2en(value RegisterLpsvcrFieldSv2_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLpsvcrFieldSv2enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLpsvcrFieldSv2enMask)
	}
}

type RegisterLpsvcrFieldSv3_enEnumType bool

const (
	// RegisterLpsvcrFieldSv3enEnumSv3_en_0 Security Violation 3 is disabled in the LP domain.
	RegisterLpsvcrFieldSv3enEnumSv3_en_0 RegisterLpsvcrFieldSv3_enEnumType = false

	// RegisterLpsvcrFieldSv3enEnumSv3_en_1 Security Violation 3 is enabled in the LP domain.
	RegisterLpsvcrFieldSv3enEnumSv3_en_1 RegisterLpsvcrFieldSv3_enEnumType = true

	RegisterLpsvcrFieldSv3enShift = 3
	RegisterLpsvcrFieldSv3enMask  = 0x8
)

// GetSv3en Security Violation 3 Enable This bit enables Security Violation 3 Input
func (r *RegisterLpsvcrType) GetSv3en() RegisterLpsvcrFieldSv3_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLpsvcrFieldSv3enMask) != 0
}

// SetSv3en Security Violation 3 Enable This bit enables Security Violation 3 Input
func (r *RegisterLpsvcrType) SetSv3en(value RegisterLpsvcrFieldSv3_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLpsvcrFieldSv3enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLpsvcrFieldSv3enMask)
	}
}

type RegisterLpsvcrFieldSv4_enEnumType bool

const (
	// RegisterLpsvcrFieldSv4enEnumSv4_en_0 Security Violation 4 is disabled in the LP domain.
	RegisterLpsvcrFieldSv4enEnumSv4_en_0 RegisterLpsvcrFieldSv4_enEnumType = false

	// RegisterLpsvcrFieldSv4enEnumSv4_en_1 Security Violation 4 is enabled in the LP domain.
	RegisterLpsvcrFieldSv4enEnumSv4_en_1 RegisterLpsvcrFieldSv4_enEnumType = true

	RegisterLpsvcrFieldSv4enShift = 4
	RegisterLpsvcrFieldSv4enMask  = 0x10
)

// GetSv4en Security Violation 4 Enable This bit enables Security Violation 4 Input
func (r *RegisterLpsvcrType) GetSv4en() RegisterLpsvcrFieldSv4_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLpsvcrFieldSv4enMask) != 0
}

// SetSv4en Security Violation 4 Enable This bit enables Security Violation 4 Input
func (r *RegisterLpsvcrType) SetSv4en(value RegisterLpsvcrFieldSv4_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLpsvcrFieldSv4enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLpsvcrFieldSv4enMask)
	}
}

type RegisterLpsvcrFieldSv5_enEnumType bool

const (
	// RegisterLpsvcrFieldSv5enEnumSv5_en_0 Security Violation 5 is disabled in the LP domain.
	RegisterLpsvcrFieldSv5enEnumSv5_en_0 RegisterLpsvcrFieldSv5_enEnumType = false

	// RegisterLpsvcrFieldSv5enEnumSv5_en_1 Security Violation 5 is enabled in the LP domain.
	RegisterLpsvcrFieldSv5enEnumSv5_en_1 RegisterLpsvcrFieldSv5_enEnumType = true

	RegisterLpsvcrFieldSv5enShift = 5
	RegisterLpsvcrFieldSv5enMask  = 0x20
)

// GetSv5en Security Violation 5 Enable This bit enables Security Violation 5 Input
func (r *RegisterLpsvcrType) GetSv5en() RegisterLpsvcrFieldSv5_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLpsvcrFieldSv5enMask) != 0
}

// SetSv5en Security Violation 5 Enable This bit enables Security Violation 5 Input
func (r *RegisterLpsvcrType) SetSv5en(value RegisterLpsvcrFieldSv5_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLpsvcrFieldSv5enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLpsvcrFieldSv5enMask)
	}
}

// RegisterLptdcrType SNVS_LP Tamper Detectors Configuration Register
type RegisterLptdcrType uint32

func (r *RegisterLptdcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLptdcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLptdcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLptdcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLptdcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterLptdcrFieldSrtcr_enEnumType bool

const (
	// RegisterLptdcrFieldSrtcrenEnumSrtcr_en_0 SRTC rollover is disabled.
	RegisterLptdcrFieldSrtcrenEnumSrtcr_en_0 RegisterLptdcrFieldSrtcr_enEnumType = false

	// RegisterLptdcrFieldSrtcrenEnumSrtcr_en_1 SRTC rollover is enabled.
	RegisterLptdcrFieldSrtcrenEnumSrtcr_en_1 RegisterLptdcrFieldSrtcr_enEnumType = true

	RegisterLptdcrFieldSrtcrenShift = 1
	RegisterLptdcrFieldSrtcrenMask  = 0x2
)

// GetSrtcren SRTC Rollover Enable When set, an SRTC rollover event generates an LP security violation.
func (r *RegisterLptdcrType) GetSrtcren() RegisterLptdcrFieldSrtcr_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLptdcrFieldSrtcrenMask) != 0
}

// SetSrtcren SRTC Rollover Enable When set, an SRTC rollover event generates an LP security violation.
func (r *RegisterLptdcrType) SetSrtcren(value RegisterLptdcrFieldSrtcr_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLptdcrFieldSrtcrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLptdcrFieldSrtcrenMask)
	}
}

type RegisterLptdcrFieldMcr_enEnumType bool

const (
	// RegisterLptdcrFieldMcrenEnumMcr_en_0 MC rollover is disabled.
	RegisterLptdcrFieldMcrenEnumMcr_en_0 RegisterLptdcrFieldMcr_enEnumType = false

	// RegisterLptdcrFieldMcrenEnumMcr_en_1 MC rollover is enabled.
	RegisterLptdcrFieldMcrenEnumMcr_en_1 RegisterLptdcrFieldMcr_enEnumType = true

	RegisterLptdcrFieldMcrenShift = 2
	RegisterLptdcrFieldMcrenMask  = 0x4
)

// GetMcren MC Rollover Enable When set, an MC Rollover event generates an LP security violation.
func (r *RegisterLptdcrType) GetMcren() RegisterLptdcrFieldMcr_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLptdcrFieldMcrenMask) != 0
}

// SetMcren MC Rollover Enable When set, an MC Rollover event generates an LP security violation.
func (r *RegisterLptdcrType) SetMcren(value RegisterLptdcrFieldMcr_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLptdcrFieldMcrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLptdcrFieldMcrenMask)
	}
}

type RegisterLptdcrFieldEt1_enEnumType bool

const (
	// RegisterLptdcrFieldEt1enEnumEt1_en_0 External tamper 1 is disabled.
	RegisterLptdcrFieldEt1enEnumEt1_en_0 RegisterLptdcrFieldEt1_enEnumType = false

	// RegisterLptdcrFieldEt1enEnumEt1_en_1 External tamper 1 is enabled.
	RegisterLptdcrFieldEt1enEnumEt1_en_1 RegisterLptdcrFieldEt1_enEnumType = true

	RegisterLptdcrFieldEt1enShift = 9
	RegisterLptdcrFieldEt1enMask  = 0x200
)

// GetEt1en External Tampering 1 Enable When set, external tampering 1 detection generates an LP security violation
func (r *RegisterLptdcrType) GetEt1en() RegisterLptdcrFieldEt1_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLptdcrFieldEt1enMask) != 0
}

// SetEt1en External Tampering 1 Enable When set, external tampering 1 detection generates an LP security violation
func (r *RegisterLptdcrType) SetEt1en(value RegisterLptdcrFieldEt1_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLptdcrFieldEt1enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLptdcrFieldEt1enMask)
	}
}

type RegisterLptdcrFieldEt1pEnumType bool

const (
	// RegisterLptdcrFieldEt1pEnumEt1p_0 External tamper 1 is active low.
	RegisterLptdcrFieldEt1pEnumEt1p_0 RegisterLptdcrFieldEt1pEnumType = false

	// RegisterLptdcrFieldEt1pEnumEt1p_1 External tamper 1 is active high.
	RegisterLptdcrFieldEt1pEnumEt1p_1 RegisterLptdcrFieldEt1pEnumType = true

	RegisterLptdcrFieldEt1pShift = 11
	RegisterLptdcrFieldEt1pMask  = 0x800
)

// GetEt1p External Tampering 1 Polarity This bit is used to determine the polarity of external tamper 1.
func (r *RegisterLptdcrType) GetEt1p() RegisterLptdcrFieldEt1pEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLptdcrFieldEt1pMask) != 0
}

// SetEt1p External Tampering 1 Polarity This bit is used to determine the polarity of external tamper 1.
func (r *RegisterLptdcrType) SetEt1p(value RegisterLptdcrFieldEt1pEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLptdcrFieldEt1pMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLptdcrFieldEt1pMask)
	}
}

const (
	RegisterLptdcrFieldPfdobservShift = 14
	RegisterLptdcrFieldPfdobservMask  = 0x4000
)

// GetPfdobserv System Power Fail Detector (PFD) Observability Flop The asynchronous reset input of this flop is connected directly to the inverted output of the PFD analog circuitry (external to the SNVS block)
func (r *RegisterLptdcrType) GetPfdobserv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLptdcrFieldPfdobservMask) != 0
}

// SetPfdobserv System Power Fail Detector (PFD) Observability Flop The asynchronous reset input of this flop is connected directly to the inverted output of the PFD analog circuitry (external to the SNVS block)
func (r *RegisterLptdcrType) SetPfdobserv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLptdcrFieldPfdobservMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLptdcrFieldPfdobservMask)
	}
}

const (
	RegisterLptdcrFieldPorobservShift = 15
	RegisterLptdcrFieldPorobservMask  = 0x8000
)

// GetPorobserv Power On Reset (POR) Observability Flop The asynchronous reset input of this flop is connected directly to the output of the POR analog circuitry (external to the SNVS
func (r *RegisterLptdcrType) GetPorobserv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLptdcrFieldPorobservMask) != 0
}

// SetPorobserv Power On Reset (POR) Observability Flop The asynchronous reset input of this flop is connected directly to the output of the POR analog circuitry (external to the SNVS
func (r *RegisterLptdcrType) SetPorobserv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLptdcrFieldPorobservMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLptdcrFieldPorobservMask)
	}
}

type RegisterLptdcrFieldOscbEnumType bool

const (
	// RegisterLptdcrFieldOscbEnumOscb_0 Normal SRTC clock oscillator not bypassed.
	RegisterLptdcrFieldOscbEnumOscb_0 RegisterLptdcrFieldOscbEnumType = false

	// RegisterLptdcrFieldOscbEnumOscb_1 Normal SRTC clock oscillator bypassed. Alternate clock can drive the SRTC clock source.
	RegisterLptdcrFieldOscbEnumOscb_1 RegisterLptdcrFieldOscbEnumType = true

	RegisterLptdcrFieldOscbShift = 28
	RegisterLptdcrFieldOscbMask  = 0x10000000
)

// GetOscb Oscillator Bypass When OSCB=1 the osc_bypass signal is asserted
func (r *RegisterLptdcrType) GetOscb() RegisterLptdcrFieldOscbEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLptdcrFieldOscbMask) != 0
}

// SetOscb Oscillator Bypass When OSCB=1 the osc_bypass signal is asserted
func (r *RegisterLptdcrType) SetOscb(value RegisterLptdcrFieldOscbEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLptdcrFieldOscbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLptdcrFieldOscbMask)
	}
}

// RegisterLpsrType SNVS_LP Status Register
type RegisterLpsrType uint32

func (r *RegisterLpsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLpsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterLpsrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterLpsrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterLpsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterLpsrFieldLptaEnumType bool

const (
	// RegisterLpsrFieldLptaEnumLpta_0 No time alarm interrupt occurred.
	RegisterLpsrFieldLptaEnumLpta_0 RegisterLpsrFieldLptaEnumType = false

	// RegisterLpsrFieldLptaEnumLpta_1 A time alarm interrupt occurred.
	RegisterLpsrFieldLptaEnumLpta_1 RegisterLpsrFieldLptaEnumType = true

	RegisterLpsrFieldLptaShift = 0
	RegisterLpsrFieldLptaMask  = 0x1
)

// GetLpta LP Time Alarm
func (r *RegisterLpsrType) GetLpta() RegisterLpsrFieldLptaEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLpsrFieldLptaMask) != 0
}

// ClearLpta LP Time Alarm
//
// ClearLpta clears the field, leaving the other action fields of the register as they are.
func (r *RegisterLpsrType) ClearLpta() {
	volatile.StoreUint32((*uint32)(r), RegisterLpsrFieldLptaMask)
}

type RegisterLpsrFieldSrtcrEnumType bool

const (
	// RegisterLpsrFieldSrtcrEnumSrtcr_0 SRTC has not reached its maximum value.
	RegisterLpsrFieldSrtcrEnumSrtcr_0 RegisterLpsrFieldSrtcrEnumType = false

	// RegisterLpsrFieldSrtcrEnumSrtcr_1 SRTC has reached its maximum value.
	RegisterLpsrFieldSrtcrEnumSrtcr_1 RegisterLpsrFieldSrtcrEnumType = true

	RegisterLpsrFieldSrtcrShift = 1
	RegisterLpsrFieldSrtcrMask  = 0x2
)

// GetSrtcr Secure Real Time Counter Rollover
func (r *RegisterLpsrType) GetSrtcr() RegisterLpsrFieldSrtcrEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLpsrFieldSrtcrMask) != 0
}

// ClearSrtcr Secure Real Time Counter Rollover
//
// ClearSrtcr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterLpsrType) ClearSrtcr() {
	volatile.StoreUint32((*uint32)(r), RegisterLpsrFieldSrtcrMask)
}

type RegisterLpsrFieldMcrEnumType bool

const (
	// RegisterLpsrFieldMcrEnumMcr_0 MC has not reached its maximum value.
	RegisterLpsrFieldMcrEnumMcr_0 RegisterLpsrFieldMcrEnumType = false

	// RegisterLpsrFieldMcrEnumMcr_1 MC has reached its maximum value.
	RegisterLpsrFieldMcrEnumMcr_1 RegisterLpsrFieldMcrEnumType = true

	RegisterLpsrFieldMcrShift = 2
	RegisterLpsrFieldMcrMask  = 0x4
)

// GetMcr Monotonic Counter Rollover
func (r *RegisterLpsrType) GetMcr() RegisterLpsrFieldMcrEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLpsrFieldMcrMask) != 0
}

// ClearMcr Monotonic Counter Rollover
//
// ClearMcr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterLpsrType) ClearMcr() {
	volatile.StoreUint32((*uint32)(r), RegisterLpsrFieldMcrMask)
}

const (
	RegisterLpsrFieldPgdShift = 3
	RegisterLpsrFieldPgdMask  = 0x8
)

// GetPgd Power Supply Glitch Detected 0 No power supply glitch. 1 Power supply glitch is detected.
func (r *RegisterLpsrType) GetPgd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLpsrFieldPgdMask) != 0
}

// ClearPgd Power Supply Glitch Detected 0 No power supply glitch. 1 Power supply glitch is detected.
//
// ClearPgd clears the field, leaving the other action fields of the register as they are.
func (r *RegisterLpsrType) ClearPgd() {
	volatile.StoreUint32((*uint32)(r), RegisterLpsrFieldPgdMask)
}

type RegisterLpsrFieldEt1dEnumType bool

const (
	// RegisterLpsrFieldEt1dEnumEt1d_0 External tampering 1 not detected.
	RegisterLpsrFieldEt1dEnumEt1d_0 RegisterLpsrFieldEt1dEnumType = false

	// RegisterLpsrFieldEt1dEnumEt1d_1 External tampering 1 detected.
	RegisterLpsrFieldEt1dEnumEt1d_1 RegisterLpsrFieldEt1dEnumType = true

	RegisterLpsrFieldEt1dShift = 9
	RegisterLpsrFieldEt1dMask  = 0x200
)

// GetEt1d External Tampering 1 Detected
func (r *RegisterLpsrType) GetEt1d() RegisterLpsrFieldEt1dEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLpsrFieldEt1dMask) != 0
}

// ClearEt1d External Tampering 1 Detected
//
// ClearEt1d clears the field, leaving the other action fields of the register as they are.
func (r *RegisterLpsrType) ClearEt1d() {
	volatile.StoreUint32((*uint32)(r), RegisterLpsrFieldEt1dMask)
}

type RegisterLpsrFieldEsvdEnumType bool

const (
	// RegisterLpsrFieldEsvdEnumEsvd_0 No external security violation.
	RegisterLpsrFieldEsvdEnumEsvd_0 RegisterLpsrFieldEsvdEnumType = false

	// RegisterLpsrFieldEsvdEnumEsvd_1 External security violation is detected.
	RegisterLpsrFieldEsvdEnumEsvd_1 RegisterLpsrFieldEsvdEnumType = true

	RegisterLpsrFieldEsvdShift = 16
	RegisterLpsrFieldEsvdMask  = 0x10000
)

// GetEsvd External Security Violation Detected Indicates that a security violation is detected on one of the HP security violation ports
func (r *RegisterLpsrType) GetEsvd() RegisterLpsrFieldEsvdEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLpsrFieldEsvdMask) != 0
}

// ClearEsvd External Security Violation Detected Indicates that a security violation is detected on one of the HP security violation ports
//
// ClearEsvd clears the field, leaving the other action fields of the register as they are.
func (r *RegisterLpsrType) ClearEsvd() {
	volatile.StoreUint32((*uint32)(r), RegisterLpsrFieldEsvdMask)
}

type RegisterLpsrFieldEoEnumType bool

const (
	// RegisterLpsrFieldEoEnumEo_0 Emergency off was not detected.
	RegisterLpsrFieldEoEnumEo_0 RegisterLpsrFieldEoEnumType = false

	// RegisterLpsrFieldEoEnumEo_1 Emergency off was detected.
	RegisterLpsrFieldEoEnumEo_1 RegisterLpsrFieldEoEnumType = true

	RegisterLpsrFieldEoShift = 17
	RegisterLpsrFieldEoMask  = 0x20000
)

// GetEo Emergency Off This bit is set when a power off is requested.
func (r *RegisterLpsrType) GetEo() RegisterLpsrFieldEoEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLpsrFieldEoMask) != 0
}

// ClearEo Emergency Off This bit is set when a power off is requested.
//
// ClearEo clears the field, leaving the other action fields of the register as they are.
func (r *RegisterLpsrType) ClearEo() {
	volatile.StoreUint32((*uint32)(r), RegisterLpsrFieldEoMask)
}

type RegisterLpsrFieldSpoEnumType bool

const (
	// RegisterLpsrFieldSpoEnumSpo_0 Set Power Off was not detected.
	RegisterLpsrFieldSpoEnumSpo_0 RegisterLpsrFieldSpoEnumType = false

	// RegisterLpsrFieldSpoEnumSpo_1 Set Power Off was detected.
	RegisterLpsrFieldSpoEnumSpo_1 RegisterLpsrFieldSpoEnumType = true

	RegisterLpsrFieldSpoShift = 18
	RegisterLpsrFieldSpoMask  = 0x40000
)

// GetSpo Set Power Off The SPO bit is set when the power button is pressed longer than the configured debounce time
func (r *RegisterLpsrType) GetSpo() RegisterLpsrFieldSpoEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLpsrFieldSpoMask) != 0
}

// ClearSpo Set Power Off The SPO bit is set when the power button is pressed longer than the configured debounce time
//
// ClearSpo clears the field, leaving the other action fields of the register as they are.
func (r *RegisterLpsrType) ClearSpo() {
	volatile.StoreUint32((*uint32)(r), RegisterLpsrFieldSpoMask)
}

type RegisterLpsrFieldSedEnumType bool

const (
	// RegisterLpsrFieldSedEnumSed_0 Scan exit was not detected.
	RegisterLpsrFieldSedEnumSed_0 RegisterLpsrFieldSedEnumType = false

	// RegisterLpsrFieldSedEnumSed_1 Scan exit was detected.
	RegisterLpsrFieldSedEnumSed_1 RegisterLpsrFieldSedEnumType = true

	RegisterLpsrFieldSedShift = 20
	RegisterLpsrFieldSedMask  = 0x100000
)

// GetSed Scan Exit Detected
func (r *RegisterLpsrType) GetSed() RegisterLpsrFieldSedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLpsrFieldSedMask) != 0
}

// ClearSed Scan Exit Detected
//
// ClearSed clears the field, leaving the other action fields of the register as they are.
func (r *RegisterLpsrType) ClearSed() {
	volatile.StoreUint32((*uint32)(r), RegisterLpsrFieldSedMask)
}

type RegisterLpsrFieldLpnsEnumType bool

const (
	// RegisterLpsrFieldLpnsEnumLpns_0 LP section was not programmed in the non-secure state.
	RegisterLpsrFieldLpnsEnumLpns_0 RegisterLpsrFieldLpnsEnumType = false

	// RegisterLpsrFieldLpnsEnumLpns_1 LP section was programmed in the non-secure state.
	RegisterLpsrFieldLpnsEnumLpns_1 RegisterLpsrFieldLpnsEnumType = true

	RegisterLpsrFieldLpnsShift = 30
	RegisterLpsrFieldLpnsMask  = 0x40000000
)

// GetLpns LP Section is Non-Secured Indicates that LP section was provisioned/programmed in the non-secure state
func (r *RegisterLpsrType) GetLpns() RegisterLpsrFieldLpnsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLpsrFieldLpnsMask) != 0
}

type RegisterLpsrFieldLpsEnumType bool

const (
	// RegisterLpsrFieldLpsEnumLps_0 LP section was not programmed in secure or trusted state.
	RegisterLpsrFieldLpsEnumLps_0 RegisterLpsrFieldLpsEnumType = false

	// RegisterLpsrFieldLpsEnumLps_1 LP section was programmed in secure or trusted state.
	RegisterLpsrFieldLpsEnumLps_1 RegisterLpsrFieldLpsEnumType = true

	RegisterLpsrFieldLpsShift = 31
	RegisterLpsrFieldLpsMask  = 0x80000000
)

// GetLps LP Section is Secured Indicates that the LP section is provisioned/programmed in the secure or trusted state
func (r *RegisterLpsrType) GetLps() RegisterLpsrFieldLpsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLpsrFieldLpsMask) != 0
}

// RegisterLpsrtcmrType SNVS_LP Secure Real Time Counter MSB Register
type RegisterLpsrtcmrType uint32

func (r *RegisterLpsrtcmrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLpsrtcmrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLpsrtcmrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLpsrtcmrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLpsrtcmrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLpsrtcmrFieldSrtcShift = 0
	RegisterLpsrtcmrFieldSrtcMask  = 0x7fff
)

// GetSrtc LP Secure Real Time Counter The most-significant 15 bits of the SRTC
func (r *RegisterLpsrtcmrType) GetSrtc() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLpsrtcmrFieldSrtcMask) >> RegisterLpsrtcmrFieldSrtcShift)
}

// SetSrtc LP Secure Real Time Counter The most-significant 15 bits of the SRTC
func (r *RegisterLpsrtcmrType) SetSrtc(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLpsrtcmrFieldSrtcMask)|(uint32(value)<<RegisterLpsrtcmrFieldSrtcShift))
}

// RegisterLpsrtclrType SNVS_LP Secure Real Time Counter LSB Register
type RegisterLpsrtclrType uint32

func (r *RegisterLpsrtclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLpsrtclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLpsrtclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLpsrtclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLpsrtclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLpsrtclrFieldSrtcShift = 0
	RegisterLpsrtclrFieldSrtcMask  = 0xffffffff
)

// GetSrtc LP Secure Real Time Counter least-significant 32 bits This register can be programmed only when SRTC is not active and not locked, meaning the SRTC_ENV, SRTC_SL, and SRTC_HL bits are not set
func (r *RegisterLpsrtclrType) GetSrtc() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLpsrtclrFieldSrtcMask) >> RegisterLpsrtclrFieldSrtcShift)
}

// SetSrtc LP Secure Real Time Counter least-significant 32 bits This register can be programmed only when SRTC is not active and not locked, meaning the SRTC_ENV, SRTC_SL, and SRTC_HL bits are not set
func (r *RegisterLpsrtclrType) SetSrtc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLpsrtclrFieldSrtcMask)|(uint32(value)<<RegisterLpsrtclrFieldSrtcShift))
}

// RegisterLptarType SNVS_LP Time Alarm Register
type RegisterLptarType uint32

func (r *RegisterLptarType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLptarType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLptarType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLptarType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLptarType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLptarFieldLptaShift = 0
	RegisterLptarFieldLptaMask  = 0xffffffff
)

// GetLpta LP Time Alarm This register can be programmed only when the LP time alarm is disabled (LPTA_EN bit is not set)
func (r *RegisterLptarType) GetLpta() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLptarFieldLptaMask) >> RegisterLptarFieldLptaShift)
}

// SetLpta LP Time Alarm This register can be programmed only when the LP time alarm is disabled (LPTA_EN bit is not set)
func (r *RegisterLptarType) SetLpta(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLptarFieldLptaMask)|(uint32(value)<<RegisterLptarFieldLptaShift))
}

// RegisterLpsmcmrType SNVS_LP Secure Monotonic Counter MSB Register
type RegisterLpsmcmrType uint32

func (r *RegisterLpsmcmrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLpsmcmrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLpsmcmrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLpsmcmrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLpsmcmrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLpsmcmrFieldMoncounterShift = 0
	RegisterLpsmcmrFieldMoncounterMask  = 0xffff
)

// GetMoncounter Monotonic Counter most-significant 16 Bits The MC is incremented by one when: A write transaction to the LPSMCMR or LPSMCLR register is detected
func (r *RegisterLpsmcmrType) GetMoncounter() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLpsmcmrFieldMoncounterMask) >> RegisterLpsmcmrFieldMoncounterShift)
}

const (
	RegisterLpsmcmrFieldMcerabitsShift = 16
	RegisterLpsmcmrFieldMcerabitsMask  = 0xffff0000
)

// GetMcerabits Monotonic Counter Era Bits These bits are inputs to the module and typically connect to fuses
func (r *RegisterLpsmcmrType) GetMcerabits() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLpsmcmrFieldMcerabitsMask) >> RegisterLpsmcmrFieldMcerabitsShift)
}

// RegisterLpsmclrType SNVS_LP Secure Monotonic Counter LSB Register
type RegisterLpsmclrType uint32

func (r *RegisterLpsmclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLpsmclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLpsmclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLpsmclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLpsmclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLpsmclrFieldMoncounterShift = 0
	RegisterLpsmclrFieldMoncounterMask  = 0xffffffff
)

// GetMoncounter Monotonic Counter bits The MC is incremented by one when: A write transaction to the LPSMCMR or LPSMCLR Register is detected
func (r *RegisterLpsmclrType) GetMoncounter() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLpsmclrFieldMoncounterMask) >> RegisterLpsmclrFieldMoncounterShift)
}

// RegisterLppgdrType SNVS_LP Power Glitch Detector Register
type RegisterLppgdrType uint32

func (r *RegisterLppgdrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLppgdrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLppgdrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLppgdrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLppgdrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLppgdrFieldPgdShift = 0
	RegisterLppgdrFieldPgdMask  = 0xffffffff
)

// GetPgd Power Glitch Detector Value
func (r *RegisterLppgdrType) GetPgd() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLppgdrFieldPgdMask) >> RegisterLppgdrFieldPgdShift)
}

// SetPgd Power Glitch Detector Value
func (r *RegisterLppgdrType) SetPgd(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLppgdrFieldPgdMask)|(uint32(value)<<RegisterLppgdrFieldPgdShift))
}

// RegisterLpgpr0legacyaliasType SNVS_LP General Purpose Register 0 (legacy alias)
type RegisterLpgpr0legacyaliasType uint32

func (r *RegisterLpgpr0legacyaliasType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLpgpr0legacyaliasType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLpgpr0legacyaliasType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLpgpr0legacyaliasType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLpgpr0legacyaliasType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLpgpr0legacyaliasFieldGprShift = 0
	RegisterLpgpr0legacyaliasFieldGprMask  = 0xffffffff
)

// GetGpr General Purpose Register When GPR_SL or GPR_HL bit is set, the register cannot be programmed.
func (r *RegisterLpgpr0legacyaliasType) GetGpr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLpgpr0legacyaliasFieldGprMask) >> RegisterLpgpr0legacyaliasFieldGprShift)
}

// SetGpr General Purpose Register When GPR_SL or GPR_HL bit is set, the register cannot be programmed.
func (r *RegisterLpgpr0legacyaliasType) SetGpr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLpgpr0legacyaliasFieldGprMask)|(uint32(value)<<RegisterLpgpr0legacyaliasFieldGprShift))
}

// RegisterLpzmkrType SNVS_LP Zeroizable Master Key Register
type RegisterLpzmkrType uint32

func (r *RegisterLpzmkrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLpzmkrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLpzmkrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLpzmkrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLpzmkrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLpzmkrFieldZmkShift = 0
	RegisterLpzmkrFieldZmkMask  = 0xffffffff
)

// GetZmk Zeroizable Master Key Each of these registers contains 32 bits of the 256-bit ZMK value
func (r *RegisterLpzmkrType) GetZmk() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLpzmkrFieldZmkMask) >> RegisterLpzmkrFieldZmkShift)
}

// SetZmk Zeroizable Master Key Each of these registers contains 32 bits of the 256-bit ZMK value
func (r *RegisterLpzmkrType) SetZmk(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLpzmkrFieldZmkMask)|(uint32(value)<<RegisterLpzmkrFieldZmkShift))
}

// RegisterLpgpraliasType SNVS_LP General Purpose Registers 0 .. 3
type RegisterLpgpraliasType uint32

func (r *RegisterLpgpraliasType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLpgpraliasType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLpgpraliasType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLpgpraliasType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLpgpraliasType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLpgpraliasFieldGprShift = 0
	RegisterLpgpraliasFieldGprMask  = 0xffffffff
)

// GetGpr General Purpose Register When GPR_SL or GPR_HL bit is set, the register cannot be programmed.
func (r *RegisterLpgpraliasType) GetGpr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLpgpraliasFieldGprMask) >> RegisterLpgpraliasFieldGprShift)
}

// SetGpr General Purpose Register When GPR_SL or GPR_HL bit is set, the register cannot be programmed.
func (r *RegisterLpgpraliasType) SetGpr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLpgpraliasFieldGprMask)|(uint32(value)<<RegisterLpgpraliasFieldGprShift))
}

// RegisterLpgprType SNVS_LP General Purpose Registers 0 .. 7
type RegisterLpgprType uint32

func (r *RegisterLpgprType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLpgprType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLpgprType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLpgprType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLpgprType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLpgprFieldGprShift = 0
	RegisterLpgprFieldGprMask  = 0xffffffff
)

// GetGpr General Purpose Register When GPR_SL or GPR_HL bit is set, the register cannot be programmed.
func (r *RegisterLpgprType) GetGpr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLpgprFieldGprMask) >> RegisterLpgprFieldGprShift)
}

// SetGpr General Purpose Register When GPR_SL or GPR_HL bit is set, the register cannot be programmed.
func (r *RegisterLpgprType) SetGpr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLpgprFieldGprMask)|(uint32(value)<<RegisterLpgprFieldGprShift))
}

// RegisterHpvidr1Type SNVS_HP Version ID Register 1
type RegisterHpvidr1Type uint32

func (r *RegisterHpvidr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHpvidr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHpvidr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHpvidr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHpvidr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHpvidr1FieldMinorrevShift = 0
	RegisterHpvidr1FieldMinorrevMask  = 0xff
)

// GetMinorrev SNVS block minor version number
func (r *RegisterHpvidr1Type) GetMinorrev() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHpvidr1FieldMinorrevMask) >> RegisterHpvidr1FieldMinorrevShift)
}

const (
	RegisterHpvidr1FieldMajorrevShift = 8
	RegisterHpvidr1FieldMajorrevMask  = 0xff00
)

// GetMajorrev SNVS block major version number
func (r *RegisterHpvidr1Type) GetMajorrev() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHpvidr1FieldMajorrevMask) >> RegisterHpvidr1FieldMajorrevShift)
}

const (
	RegisterHpvidr1FieldIpidShift = 16
	RegisterHpvidr1FieldIpidMask  = 0xffff0000
)

// GetIpid SNVS block ID
func (r *RegisterHpvidr1Type) GetIpid() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHpvidr1FieldIpidMask) >> RegisterHpvidr1FieldIpidShift)
}

// RegisterHpvidr2Type SNVS_HP Version ID Register 2
type RegisterHpvidr2Type uint32

func (r *RegisterHpvidr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHpvidr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHpvidr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHpvidr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHpvidr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHpvidr2FieldConfigoptShift = 0
	RegisterHpvidr2FieldConfigoptMask  = 0xff
)

// GetConfigopt SNVS Configuration Options
func (r *RegisterHpvidr2Type) GetConfigopt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHpvidr2FieldConfigoptMask) >> RegisterHpvidr2FieldConfigoptShift)
}

const (
	RegisterHpvidr2FieldEcorevShift = 8
	RegisterHpvidr2FieldEcorevMask  = 0xff00
)

// GetEcorev SNVS ECO Revision
func (r *RegisterHpvidr2Type) GetEcorev() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHpvidr2FieldEcorevMask) >> RegisterHpvidr2FieldEcorevShift)
}

const (
	RegisterHpvidr2FieldIntgoptShift = 16
	RegisterHpvidr2FieldIntgoptMask  = 0xff0000
)

// GetIntgopt SNVS Integration Options
func (r *RegisterHpvidr2Type) GetIntgopt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHpvidr2FieldIntgoptMask) >> RegisterHpvidr2FieldIntgoptShift)
}

const (
	RegisterHpvidr2FieldIperaShift = 24
	RegisterHpvidr2FieldIperaMask  = 0xff000000
)

// GetIpera IP Era 00h - Era 1 or 2 03h - Era 3 04h - Era 4 05h - Era 5
func (r *RegisterHpvidr2Type) GetIpera() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHpvidr2FieldIperaMask) >> RegisterHpvidr2FieldIperaShift)
}
