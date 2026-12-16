//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package iomuxc_snvs

import (
	"unsafe"
	"volatile"
)

var (
	IomuxcSnvs = (*_iomuxcSnvs)(unsafe.Pointer(uintptr(0x400a8000)))
)

type _iomuxcSnvs struct {
	Swmuxctlpadwakeup      RegisterSwmuxctlpadwakeupType
	Swmuxctlpadpmiconreq   RegisterSwmuxctlpadpmiconreqType
	Swmuxctlpadpmicstbyreq RegisterSwmuxctlpadpmicstbyreqType
	Swpadctlpadtestmode    RegisterSwpadctlpadtestmodeType
	Swpadctlpadporb        RegisterSwpadctlpadporbType
	Swpadctlpadonoff       RegisterSwpadctlpadonoffType
	Swpadctlpadwakeup      RegisterSwpadctlpadwakeupType
	Swpadctlpadpmiconreq   RegisterSwpadctlpadpmiconreqType
	Swpadctlpadpmicstbyreq RegisterSwpadctlpadpmicstbyreqType
}

// RegisterSwmuxctlpadwakeupType SW_MUX_CTL_PAD_WAKEUP SW MUX Control Register
type RegisterSwmuxctlpadwakeupType uint32

func (r *RegisterSwmuxctlpadwakeupType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwmuxctlpadwakeupType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwmuxctlpadwakeupType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwmuxctlpadwakeupType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwmuxctlpadwakeupType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwmuxctlpadwakeupFieldMux_modeEnumType uint8

const (
	// RegisterSwmuxctlpadwakeupFieldMuxmodeEnumAlt5 Select mux mode: ALT5 mux port: GPIO5_IO00 of instance: gpio5
	RegisterSwmuxctlpadwakeupFieldMuxmodeEnumAlt5 RegisterSwmuxctlpadwakeupFieldMux_modeEnumType = 0x5

	// RegisterSwmuxctlpadwakeupFieldMuxmodeEnumAlt7 Select mux mode: ALT7 mux port: NMI_GLUE_NMI of instance: nmi_glue
	RegisterSwmuxctlpadwakeupFieldMuxmodeEnumAlt7 RegisterSwmuxctlpadwakeupFieldMux_modeEnumType = 0x7

	RegisterSwmuxctlpadwakeupFieldMuxmodeShift = 0
	RegisterSwmuxctlpadwakeupFieldMuxmodeMask  = 0x7
)

// GetMuxmode MUX Mode Select Field.
func (r *RegisterSwmuxctlpadwakeupType) GetMuxmode() RegisterSwmuxctlpadwakeupFieldMux_modeEnumType {
	return RegisterSwmuxctlpadwakeupFieldMux_modeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwmuxctlpadwakeupFieldMuxmodeMask) >> RegisterSwmuxctlpadwakeupFieldMuxmodeShift)
}

// SetMuxmode MUX Mode Select Field.
func (r *RegisterSwmuxctlpadwakeupType) SetMuxmode(value RegisterSwmuxctlpadwakeupFieldMux_modeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwmuxctlpadwakeupFieldMuxmodeMask)|(uint32(value)<<RegisterSwmuxctlpadwakeupFieldMuxmodeShift))
}

type RegisterSwmuxctlpadwakeupFieldSionEnumType bool

const (
	// RegisterSwmuxctlpadwakeupFieldSionEnumDisabled Input Path is determined by functionality
	RegisterSwmuxctlpadwakeupFieldSionEnumDisabled RegisterSwmuxctlpadwakeupFieldSionEnumType = false

	// RegisterSwmuxctlpadwakeupFieldSionEnumEnabled Force input path of pad WAKEUP
	RegisterSwmuxctlpadwakeupFieldSionEnumEnabled RegisterSwmuxctlpadwakeupFieldSionEnumType = true

	RegisterSwmuxctlpadwakeupFieldSionShift = 4
	RegisterSwmuxctlpadwakeupFieldSionMask  = 0x10
)

// GetSion Software Input On Field.
func (r *RegisterSwmuxctlpadwakeupType) GetSion() RegisterSwmuxctlpadwakeupFieldSionEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwmuxctlpadwakeupFieldSionMask) != 0
}

// SetSion Software Input On Field.
func (r *RegisterSwmuxctlpadwakeupType) SetSion(value RegisterSwmuxctlpadwakeupFieldSionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwmuxctlpadwakeupFieldSionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwmuxctlpadwakeupFieldSionMask)
	}
}

// RegisterSwmuxctlpadpmiconreqType SW_MUX_CTL_PAD_PMIC_ON_REQ SW MUX Control Register
type RegisterSwmuxctlpadpmiconreqType uint32

func (r *RegisterSwmuxctlpadpmiconreqType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwmuxctlpadpmiconreqType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwmuxctlpadpmiconreqType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwmuxctlpadpmiconreqType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwmuxctlpadpmiconreqType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwmuxctlpadpmiconreqFieldMux_modeEnumType uint8

const (
	// RegisterSwmuxctlpadpmiconreqFieldMuxmodeEnumAlt0 Select mux mode: ALT0 mux port: SNVS_LP_PMIC_ON_REQ of instance: snvs_lp
	RegisterSwmuxctlpadpmiconreqFieldMuxmodeEnumAlt0 RegisterSwmuxctlpadpmiconreqFieldMux_modeEnumType = 0x0

	// RegisterSwmuxctlpadpmiconreqFieldMuxmodeEnumAlt5 Select mux mode: ALT5 mux port: GPIO5_IO01 of instance: gpio5
	RegisterSwmuxctlpadpmiconreqFieldMuxmodeEnumAlt5 RegisterSwmuxctlpadpmiconreqFieldMux_modeEnumType = 0x5

	RegisterSwmuxctlpadpmiconreqFieldMuxmodeShift = 0
	RegisterSwmuxctlpadpmiconreqFieldMuxmodeMask  = 0x7
)

// GetMuxmode MUX Mode Select Field.
func (r *RegisterSwmuxctlpadpmiconreqType) GetMuxmode() RegisterSwmuxctlpadpmiconreqFieldMux_modeEnumType {
	return RegisterSwmuxctlpadpmiconreqFieldMux_modeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwmuxctlpadpmiconreqFieldMuxmodeMask) >> RegisterSwmuxctlpadpmiconreqFieldMuxmodeShift)
}

// SetMuxmode MUX Mode Select Field.
func (r *RegisterSwmuxctlpadpmiconreqType) SetMuxmode(value RegisterSwmuxctlpadpmiconreqFieldMux_modeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwmuxctlpadpmiconreqFieldMuxmodeMask)|(uint32(value)<<RegisterSwmuxctlpadpmiconreqFieldMuxmodeShift))
}

type RegisterSwmuxctlpadpmiconreqFieldSionEnumType bool

const (
	// RegisterSwmuxctlpadpmiconreqFieldSionEnumDisabled Input Path is determined by functionality
	RegisterSwmuxctlpadpmiconreqFieldSionEnumDisabled RegisterSwmuxctlpadpmiconreqFieldSionEnumType = false

	// RegisterSwmuxctlpadpmiconreqFieldSionEnumEnabled Force input path of pad PMIC_ON_REQ
	RegisterSwmuxctlpadpmiconreqFieldSionEnumEnabled RegisterSwmuxctlpadpmiconreqFieldSionEnumType = true

	RegisterSwmuxctlpadpmiconreqFieldSionShift = 4
	RegisterSwmuxctlpadpmiconreqFieldSionMask  = 0x10
)

// GetSion Software Input On Field.
func (r *RegisterSwmuxctlpadpmiconreqType) GetSion() RegisterSwmuxctlpadpmiconreqFieldSionEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwmuxctlpadpmiconreqFieldSionMask) != 0
}

// SetSion Software Input On Field.
func (r *RegisterSwmuxctlpadpmiconreqType) SetSion(value RegisterSwmuxctlpadpmiconreqFieldSionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwmuxctlpadpmiconreqFieldSionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwmuxctlpadpmiconreqFieldSionMask)
	}
}

// RegisterSwmuxctlpadpmicstbyreqType SW_MUX_CTL_PAD_PMIC_STBY_REQ SW MUX Control Register
type RegisterSwmuxctlpadpmicstbyreqType uint32

func (r *RegisterSwmuxctlpadpmicstbyreqType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwmuxctlpadpmicstbyreqType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwmuxctlpadpmicstbyreqType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwmuxctlpadpmicstbyreqType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwmuxctlpadpmicstbyreqType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwmuxctlpadpmicstbyreqFieldMux_modeEnumType uint8

const (
	// RegisterSwmuxctlpadpmicstbyreqFieldMuxmodeEnumAlt0 Select mux mode: ALT0 mux port: CCM_PMIC_VSTBY_REQ of instance: ccm
	RegisterSwmuxctlpadpmicstbyreqFieldMuxmodeEnumAlt0 RegisterSwmuxctlpadpmicstbyreqFieldMux_modeEnumType = 0x0

	// RegisterSwmuxctlpadpmicstbyreqFieldMuxmodeEnumAlt5 Select mux mode: ALT5 mux port: GPIO5_IO02 of instance: gpio5
	RegisterSwmuxctlpadpmicstbyreqFieldMuxmodeEnumAlt5 RegisterSwmuxctlpadpmicstbyreqFieldMux_modeEnumType = 0x5

	RegisterSwmuxctlpadpmicstbyreqFieldMuxmodeShift = 0
	RegisterSwmuxctlpadpmicstbyreqFieldMuxmodeMask  = 0x7
)

// GetMuxmode MUX Mode Select Field.
func (r *RegisterSwmuxctlpadpmicstbyreqType) GetMuxmode() RegisterSwmuxctlpadpmicstbyreqFieldMux_modeEnumType {
	return RegisterSwmuxctlpadpmicstbyreqFieldMux_modeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwmuxctlpadpmicstbyreqFieldMuxmodeMask) >> RegisterSwmuxctlpadpmicstbyreqFieldMuxmodeShift)
}

// SetMuxmode MUX Mode Select Field.
func (r *RegisterSwmuxctlpadpmicstbyreqType) SetMuxmode(value RegisterSwmuxctlpadpmicstbyreqFieldMux_modeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwmuxctlpadpmicstbyreqFieldMuxmodeMask)|(uint32(value)<<RegisterSwmuxctlpadpmicstbyreqFieldMuxmodeShift))
}

type RegisterSwmuxctlpadpmicstbyreqFieldSionEnumType bool

const (
	// RegisterSwmuxctlpadpmicstbyreqFieldSionEnumDisabled Input Path is determined by functionality
	RegisterSwmuxctlpadpmicstbyreqFieldSionEnumDisabled RegisterSwmuxctlpadpmicstbyreqFieldSionEnumType = false

	// RegisterSwmuxctlpadpmicstbyreqFieldSionEnumEnabled Force input path of pad PMIC_STBY_REQ
	RegisterSwmuxctlpadpmicstbyreqFieldSionEnumEnabled RegisterSwmuxctlpadpmicstbyreqFieldSionEnumType = true

	RegisterSwmuxctlpadpmicstbyreqFieldSionShift = 4
	RegisterSwmuxctlpadpmicstbyreqFieldSionMask  = 0x10
)

// GetSion Software Input On Field.
func (r *RegisterSwmuxctlpadpmicstbyreqType) GetSion() RegisterSwmuxctlpadpmicstbyreqFieldSionEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwmuxctlpadpmicstbyreqFieldSionMask) != 0
}

// SetSion Software Input On Field.
func (r *RegisterSwmuxctlpadpmicstbyreqType) SetSion(value RegisterSwmuxctlpadpmicstbyreqFieldSionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwmuxctlpadpmicstbyreqFieldSionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwmuxctlpadpmicstbyreqFieldSionMask)
	}
}

// RegisterSwpadctlpadtestmodeType SW_PAD_CTL_PAD_TEST_MODE SW PAD Control Register
type RegisterSwpadctlpadtestmodeType uint32

func (r *RegisterSwpadctlpadtestmodeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwpadctlpadtestmodeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwpadctlpadtestmodeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwpadctlpadtestmodeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwpadctlpadtestmodeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwpadctlpadtestmodeFieldSreEnumType bool

const (
	// RegisterSwpadctlpadtestmodeFieldSreEnumSre_0_slow_slew_rate Slow Slew Rate
	RegisterSwpadctlpadtestmodeFieldSreEnumSre_0_slow_slew_rate RegisterSwpadctlpadtestmodeFieldSreEnumType = false

	// RegisterSwpadctlpadtestmodeFieldSreEnumSre_1_fast_slew_rate Fast Slew Rate
	RegisterSwpadctlpadtestmodeFieldSreEnumSre_1_fast_slew_rate RegisterSwpadctlpadtestmodeFieldSreEnumType = true

	RegisterSwpadctlpadtestmodeFieldSreShift = 0
	RegisterSwpadctlpadtestmodeFieldSreMask  = 0x1
)

// GetSre Slew Rate Field
func (r *RegisterSwpadctlpadtestmodeType) GetSre() RegisterSwpadctlpadtestmodeFieldSreEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadtestmodeFieldSreMask) != 0
}

// SetSre Slew Rate Field
func (r *RegisterSwpadctlpadtestmodeType) SetSre(value RegisterSwpadctlpadtestmodeFieldSreEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwpadctlpadtestmodeFieldSreMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadtestmodeFieldSreMask)
	}
}

type RegisterSwpadctlpadtestmodeFieldDseEnumType uint8

const (
	// RegisterSwpadctlpadtestmodeFieldDseEnumDse_0_output_driver_disabled output driver disabled;
	RegisterSwpadctlpadtestmodeFieldDseEnumDse_0_output_driver_disabled RegisterSwpadctlpadtestmodeFieldDseEnumType = 0x0

	// RegisterSwpadctlpadtestmodeFieldDseEnumDse_1_r0_260_ohm___3_3v__150_ohm_1_8v__240_ohm_for_ddr R0(260 Ohm @ 3.3V, 150 Ohm@1.8V, 240 Ohm for DDR)
	RegisterSwpadctlpadtestmodeFieldDseEnumDse_1_r0_260_ohm___3_3v__150_ohm_1_8v__240_ohm_for_ddr RegisterSwpadctlpadtestmodeFieldDseEnumType = 0x1

	// RegisterSwpadctlpadtestmodeFieldDseEnumDse_2_r0_2 R0/2
	RegisterSwpadctlpadtestmodeFieldDseEnumDse_2_r0_2 RegisterSwpadctlpadtestmodeFieldDseEnumType = 0x2

	// RegisterSwpadctlpadtestmodeFieldDseEnumDse_3_r0_3 R0/3
	RegisterSwpadctlpadtestmodeFieldDseEnumDse_3_r0_3 RegisterSwpadctlpadtestmodeFieldDseEnumType = 0x3

	// RegisterSwpadctlpadtestmodeFieldDseEnumDse_4_r0_4 R0/4
	RegisterSwpadctlpadtestmodeFieldDseEnumDse_4_r0_4 RegisterSwpadctlpadtestmodeFieldDseEnumType = 0x4

	// RegisterSwpadctlpadtestmodeFieldDseEnumDse_5_r0_5 R0/5
	RegisterSwpadctlpadtestmodeFieldDseEnumDse_5_r0_5 RegisterSwpadctlpadtestmodeFieldDseEnumType = 0x5

	// RegisterSwpadctlpadtestmodeFieldDseEnumDse_6_r0_6 R0/6
	RegisterSwpadctlpadtestmodeFieldDseEnumDse_6_r0_6 RegisterSwpadctlpadtestmodeFieldDseEnumType = 0x6

	// RegisterSwpadctlpadtestmodeFieldDseEnumDse_7_r0_7 R0/7
	RegisterSwpadctlpadtestmodeFieldDseEnumDse_7_r0_7 RegisterSwpadctlpadtestmodeFieldDseEnumType = 0x7

	RegisterSwpadctlpadtestmodeFieldDseShift = 3
	RegisterSwpadctlpadtestmodeFieldDseMask  = 0x38
)

// GetDse Drive Strength Field
func (r *RegisterSwpadctlpadtestmodeType) GetDse() RegisterSwpadctlpadtestmodeFieldDseEnumType {
	return RegisterSwpadctlpadtestmodeFieldDseEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadtestmodeFieldDseMask) >> RegisterSwpadctlpadtestmodeFieldDseShift)
}

// SetDse Drive Strength Field
func (r *RegisterSwpadctlpadtestmodeType) SetDse(value RegisterSwpadctlpadtestmodeFieldDseEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadtestmodeFieldDseMask)|(uint32(value)<<RegisterSwpadctlpadtestmodeFieldDseShift))
}

type RegisterSwpadctlpadtestmodeFieldSpeedEnumType uint8

const (
	// RegisterSwpadctlpadtestmodeFieldSpeedEnumSpeed medium(100MHz)
	RegisterSwpadctlpadtestmodeFieldSpeedEnumSpeed RegisterSwpadctlpadtestmodeFieldSpeedEnumType = 0x2

	RegisterSwpadctlpadtestmodeFieldSpeedShift = 6
	RegisterSwpadctlpadtestmodeFieldSpeedMask  = 0xc0
)

// GetSpeed Speed Field
func (r *RegisterSwpadctlpadtestmodeType) GetSpeed() RegisterSwpadctlpadtestmodeFieldSpeedEnumType {
	return RegisterSwpadctlpadtestmodeFieldSpeedEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadtestmodeFieldSpeedMask) >> RegisterSwpadctlpadtestmodeFieldSpeedShift)
}

type RegisterSwpadctlpadtestmodeFieldOdeEnumType bool

const (
	// RegisterSwpadctlpadtestmodeFieldOdeEnumOde_0_open_drain_disabled Open Drain Disabled
	RegisterSwpadctlpadtestmodeFieldOdeEnumOde_0_open_drain_disabled RegisterSwpadctlpadtestmodeFieldOdeEnumType = false

	// RegisterSwpadctlpadtestmodeFieldOdeEnumOde_1_open_drain_enabled Open Drain Enabled
	RegisterSwpadctlpadtestmodeFieldOdeEnumOde_1_open_drain_enabled RegisterSwpadctlpadtestmodeFieldOdeEnumType = true

	RegisterSwpadctlpadtestmodeFieldOdeShift = 11
	RegisterSwpadctlpadtestmodeFieldOdeMask  = 0x800
)

// GetOde Open Drain Enable Field
func (r *RegisterSwpadctlpadtestmodeType) GetOde() RegisterSwpadctlpadtestmodeFieldOdeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadtestmodeFieldOdeMask) != 0
}

// SetOde Open Drain Enable Field
func (r *RegisterSwpadctlpadtestmodeType) SetOde(value RegisterSwpadctlpadtestmodeFieldOdeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwpadctlpadtestmodeFieldOdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadtestmodeFieldOdeMask)
	}
}

type RegisterSwpadctlpadtestmodeFieldPkeEnumType bool

const (
	// RegisterSwpadctlpadtestmodeFieldPkeEnumPke_0_pull_keeper_disabled Pull/Keeper Disabled
	RegisterSwpadctlpadtestmodeFieldPkeEnumPke_0_pull_keeper_disabled RegisterSwpadctlpadtestmodeFieldPkeEnumType = false

	// RegisterSwpadctlpadtestmodeFieldPkeEnumPke_1_pull_keeper_enabled Pull/Keeper Enabled
	RegisterSwpadctlpadtestmodeFieldPkeEnumPke_1_pull_keeper_enabled RegisterSwpadctlpadtestmodeFieldPkeEnumType = true

	RegisterSwpadctlpadtestmodeFieldPkeShift = 12
	RegisterSwpadctlpadtestmodeFieldPkeMask  = 0x1000
)

// GetPke Pull / Keep Enable Field
func (r *RegisterSwpadctlpadtestmodeType) GetPke() RegisterSwpadctlpadtestmodeFieldPkeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadtestmodeFieldPkeMask) != 0
}

// SetPke Pull / Keep Enable Field
func (r *RegisterSwpadctlpadtestmodeType) SetPke(value RegisterSwpadctlpadtestmodeFieldPkeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwpadctlpadtestmodeFieldPkeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadtestmodeFieldPkeMask)
	}
}

type RegisterSwpadctlpadtestmodeFieldPueEnumType bool

const (
	// RegisterSwpadctlpadtestmodeFieldPueEnumPue_0_keeper Keeper
	RegisterSwpadctlpadtestmodeFieldPueEnumPue_0_keeper RegisterSwpadctlpadtestmodeFieldPueEnumType = false

	// RegisterSwpadctlpadtestmodeFieldPueEnumPue_1_pull Pull
	RegisterSwpadctlpadtestmodeFieldPueEnumPue_1_pull RegisterSwpadctlpadtestmodeFieldPueEnumType = true

	RegisterSwpadctlpadtestmodeFieldPueShift = 13
	RegisterSwpadctlpadtestmodeFieldPueMask  = 0x2000
)

// GetPue Pull / Keep Select Field
func (r *RegisterSwpadctlpadtestmodeType) GetPue() RegisterSwpadctlpadtestmodeFieldPueEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadtestmodeFieldPueMask) != 0
}

// SetPue Pull / Keep Select Field
func (r *RegisterSwpadctlpadtestmodeType) SetPue(value RegisterSwpadctlpadtestmodeFieldPueEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwpadctlpadtestmodeFieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadtestmodeFieldPueMask)
	}
}

type RegisterSwpadctlpadtestmodeFieldPusEnumType uint8

const (
	// RegisterSwpadctlpadtestmodeFieldPusEnumPus_0_100k_ohm_pull_down 100K Ohm Pull Down
	RegisterSwpadctlpadtestmodeFieldPusEnumPus_0_100k_ohm_pull_down RegisterSwpadctlpadtestmodeFieldPusEnumType = 0x0

	// RegisterSwpadctlpadtestmodeFieldPusEnumPus_1_47k_ohm_pull_up 47K Ohm Pull Up
	RegisterSwpadctlpadtestmodeFieldPusEnumPus_1_47k_ohm_pull_up RegisterSwpadctlpadtestmodeFieldPusEnumType = 0x1

	// RegisterSwpadctlpadtestmodeFieldPusEnumPus_2_100k_ohm_pull_up 100K Ohm Pull Up
	RegisterSwpadctlpadtestmodeFieldPusEnumPus_2_100k_ohm_pull_up RegisterSwpadctlpadtestmodeFieldPusEnumType = 0x2

	// RegisterSwpadctlpadtestmodeFieldPusEnumPus_3_22k_ohm_pull_up 22K Ohm Pull Up
	RegisterSwpadctlpadtestmodeFieldPusEnumPus_3_22k_ohm_pull_up RegisterSwpadctlpadtestmodeFieldPusEnumType = 0x3

	RegisterSwpadctlpadtestmodeFieldPusShift = 14
	RegisterSwpadctlpadtestmodeFieldPusMask  = 0xc000
)

// GetPus Pull Up / Down Config. Field
func (r *RegisterSwpadctlpadtestmodeType) GetPus() RegisterSwpadctlpadtestmodeFieldPusEnumType {
	return RegisterSwpadctlpadtestmodeFieldPusEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadtestmodeFieldPusMask) >> RegisterSwpadctlpadtestmodeFieldPusShift)
}

// SetPus Pull Up / Down Config. Field
func (r *RegisterSwpadctlpadtestmodeType) SetPus(value RegisterSwpadctlpadtestmodeFieldPusEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadtestmodeFieldPusMask)|(uint32(value)<<RegisterSwpadctlpadtestmodeFieldPusShift))
}

type RegisterSwpadctlpadtestmodeFieldHysEnumType bool

const (
	// RegisterSwpadctlpadtestmodeFieldHysEnumHys_0_hysteresis_disabled Hysteresis Disabled
	RegisterSwpadctlpadtestmodeFieldHysEnumHys_0_hysteresis_disabled RegisterSwpadctlpadtestmodeFieldHysEnumType = false

	// RegisterSwpadctlpadtestmodeFieldHysEnumHys_1_hysteresis_enabled Hysteresis Enabled
	RegisterSwpadctlpadtestmodeFieldHysEnumHys_1_hysteresis_enabled RegisterSwpadctlpadtestmodeFieldHysEnumType = true

	RegisterSwpadctlpadtestmodeFieldHysShift = 16
	RegisterSwpadctlpadtestmodeFieldHysMask  = 0x10000
)

// GetHys Hyst. Enable Field
func (r *RegisterSwpadctlpadtestmodeType) GetHys() RegisterSwpadctlpadtestmodeFieldHysEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadtestmodeFieldHysMask) != 0
}

// SetHys Hyst. Enable Field
func (r *RegisterSwpadctlpadtestmodeType) SetHys(value RegisterSwpadctlpadtestmodeFieldHysEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwpadctlpadtestmodeFieldHysMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadtestmodeFieldHysMask)
	}
}

// RegisterSwpadctlpadporbType SW_PAD_CTL_PAD_POR_B SW PAD Control Register
type RegisterSwpadctlpadporbType uint32

func (r *RegisterSwpadctlpadporbType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwpadctlpadporbType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwpadctlpadporbType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwpadctlpadporbType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwpadctlpadporbType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwpadctlpadporbFieldSreEnumType bool

const (
	// RegisterSwpadctlpadporbFieldSreEnumSre_0_slow_slew_rate Slow Slew Rate
	RegisterSwpadctlpadporbFieldSreEnumSre_0_slow_slew_rate RegisterSwpadctlpadporbFieldSreEnumType = false

	// RegisterSwpadctlpadporbFieldSreEnumSre_1_fast_slew_rate Fast Slew Rate
	RegisterSwpadctlpadporbFieldSreEnumSre_1_fast_slew_rate RegisterSwpadctlpadporbFieldSreEnumType = true

	RegisterSwpadctlpadporbFieldSreShift = 0
	RegisterSwpadctlpadporbFieldSreMask  = 0x1
)

// GetSre Slew Rate Field
func (r *RegisterSwpadctlpadporbType) GetSre() RegisterSwpadctlpadporbFieldSreEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadporbFieldSreMask) != 0
}

// SetSre Slew Rate Field
func (r *RegisterSwpadctlpadporbType) SetSre(value RegisterSwpadctlpadporbFieldSreEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwpadctlpadporbFieldSreMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadporbFieldSreMask)
	}
}

type RegisterSwpadctlpadporbFieldDseEnumType uint8

const (
	// RegisterSwpadctlpadporbFieldDseEnumDse_0_output_driver_disabled output driver disabled;
	RegisterSwpadctlpadporbFieldDseEnumDse_0_output_driver_disabled RegisterSwpadctlpadporbFieldDseEnumType = 0x0

	// RegisterSwpadctlpadporbFieldDseEnumDse_1_r0_260_ohm___3_3v__150_ohm_1_8v__240_ohm_for_ddr R0(260 Ohm @ 3.3V, 150 Ohm@1.8V, 240 Ohm for DDR)
	RegisterSwpadctlpadporbFieldDseEnumDse_1_r0_260_ohm___3_3v__150_ohm_1_8v__240_ohm_for_ddr RegisterSwpadctlpadporbFieldDseEnumType = 0x1

	// RegisterSwpadctlpadporbFieldDseEnumDse_2_r0_2 R0/2
	RegisterSwpadctlpadporbFieldDseEnumDse_2_r0_2 RegisterSwpadctlpadporbFieldDseEnumType = 0x2

	// RegisterSwpadctlpadporbFieldDseEnumDse_3_r0_3 R0/3
	RegisterSwpadctlpadporbFieldDseEnumDse_3_r0_3 RegisterSwpadctlpadporbFieldDseEnumType = 0x3

	// RegisterSwpadctlpadporbFieldDseEnumDse_4_r0_4 R0/4
	RegisterSwpadctlpadporbFieldDseEnumDse_4_r0_4 RegisterSwpadctlpadporbFieldDseEnumType = 0x4

	// RegisterSwpadctlpadporbFieldDseEnumDse_5_r0_5 R0/5
	RegisterSwpadctlpadporbFieldDseEnumDse_5_r0_5 RegisterSwpadctlpadporbFieldDseEnumType = 0x5

	// RegisterSwpadctlpadporbFieldDseEnumDse_6_r0_6 R0/6
	RegisterSwpadctlpadporbFieldDseEnumDse_6_r0_6 RegisterSwpadctlpadporbFieldDseEnumType = 0x6

	// RegisterSwpadctlpadporbFieldDseEnumDse_7_r0_7 R0/7
	RegisterSwpadctlpadporbFieldDseEnumDse_7_r0_7 RegisterSwpadctlpadporbFieldDseEnumType = 0x7

	RegisterSwpadctlpadporbFieldDseShift = 3
	RegisterSwpadctlpadporbFieldDseMask  = 0x38
)

// GetDse Drive Strength Field
func (r *RegisterSwpadctlpadporbType) GetDse() RegisterSwpadctlpadporbFieldDseEnumType {
	return RegisterSwpadctlpadporbFieldDseEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadporbFieldDseMask) >> RegisterSwpadctlpadporbFieldDseShift)
}

// SetDse Drive Strength Field
func (r *RegisterSwpadctlpadporbType) SetDse(value RegisterSwpadctlpadporbFieldDseEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadporbFieldDseMask)|(uint32(value)<<RegisterSwpadctlpadporbFieldDseShift))
}

type RegisterSwpadctlpadporbFieldSpeedEnumType uint8

const (
	// RegisterSwpadctlpadporbFieldSpeedEnumSpeed medium(100MHz)
	RegisterSwpadctlpadporbFieldSpeedEnumSpeed RegisterSwpadctlpadporbFieldSpeedEnumType = 0x2

	RegisterSwpadctlpadporbFieldSpeedShift = 6
	RegisterSwpadctlpadporbFieldSpeedMask  = 0xc0
)

// GetSpeed Speed Field
func (r *RegisterSwpadctlpadporbType) GetSpeed() RegisterSwpadctlpadporbFieldSpeedEnumType {
	return RegisterSwpadctlpadporbFieldSpeedEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadporbFieldSpeedMask) >> RegisterSwpadctlpadporbFieldSpeedShift)
}

type RegisterSwpadctlpadporbFieldOdeEnumType bool

const (
	// RegisterSwpadctlpadporbFieldOdeEnumOde_0_open_drain_disabled Open Drain Disabled
	RegisterSwpadctlpadporbFieldOdeEnumOde_0_open_drain_disabled RegisterSwpadctlpadporbFieldOdeEnumType = false

	// RegisterSwpadctlpadporbFieldOdeEnumOde_1_open_drain_enabled Open Drain Enabled
	RegisterSwpadctlpadporbFieldOdeEnumOde_1_open_drain_enabled RegisterSwpadctlpadporbFieldOdeEnumType = true

	RegisterSwpadctlpadporbFieldOdeShift = 11
	RegisterSwpadctlpadporbFieldOdeMask  = 0x800
)

// GetOde Open Drain Enable Field
func (r *RegisterSwpadctlpadporbType) GetOde() RegisterSwpadctlpadporbFieldOdeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadporbFieldOdeMask) != 0
}

// SetOde Open Drain Enable Field
func (r *RegisterSwpadctlpadporbType) SetOde(value RegisterSwpadctlpadporbFieldOdeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwpadctlpadporbFieldOdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadporbFieldOdeMask)
	}
}

type RegisterSwpadctlpadporbFieldPkeEnumType bool

const (
	// RegisterSwpadctlpadporbFieldPkeEnumPke_0_pull_keeper_disabled Pull/Keeper Disabled
	RegisterSwpadctlpadporbFieldPkeEnumPke_0_pull_keeper_disabled RegisterSwpadctlpadporbFieldPkeEnumType = false

	// RegisterSwpadctlpadporbFieldPkeEnumPke_1_pull_keeper_enabled Pull/Keeper Enabled
	RegisterSwpadctlpadporbFieldPkeEnumPke_1_pull_keeper_enabled RegisterSwpadctlpadporbFieldPkeEnumType = true

	RegisterSwpadctlpadporbFieldPkeShift = 12
	RegisterSwpadctlpadporbFieldPkeMask  = 0x1000
)

// GetPke Pull / Keep Enable Field
func (r *RegisterSwpadctlpadporbType) GetPke() RegisterSwpadctlpadporbFieldPkeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadporbFieldPkeMask) != 0
}

// SetPke Pull / Keep Enable Field
func (r *RegisterSwpadctlpadporbType) SetPke(value RegisterSwpadctlpadporbFieldPkeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwpadctlpadporbFieldPkeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadporbFieldPkeMask)
	}
}

type RegisterSwpadctlpadporbFieldPueEnumType bool

const (
	// RegisterSwpadctlpadporbFieldPueEnumPue_0_keeper Keeper
	RegisterSwpadctlpadporbFieldPueEnumPue_0_keeper RegisterSwpadctlpadporbFieldPueEnumType = false

	// RegisterSwpadctlpadporbFieldPueEnumPue_1_pull Pull
	RegisterSwpadctlpadporbFieldPueEnumPue_1_pull RegisterSwpadctlpadporbFieldPueEnumType = true

	RegisterSwpadctlpadporbFieldPueShift = 13
	RegisterSwpadctlpadporbFieldPueMask  = 0x2000
)

// GetPue Pull / Keep Select Field
func (r *RegisterSwpadctlpadporbType) GetPue() RegisterSwpadctlpadporbFieldPueEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadporbFieldPueMask) != 0
}

// SetPue Pull / Keep Select Field
func (r *RegisterSwpadctlpadporbType) SetPue(value RegisterSwpadctlpadporbFieldPueEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwpadctlpadporbFieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadporbFieldPueMask)
	}
}

type RegisterSwpadctlpadporbFieldPusEnumType uint8

const (
	// RegisterSwpadctlpadporbFieldPusEnumPus_0_100k_ohm_pull_down 100K Ohm Pull Down
	RegisterSwpadctlpadporbFieldPusEnumPus_0_100k_ohm_pull_down RegisterSwpadctlpadporbFieldPusEnumType = 0x0

	// RegisterSwpadctlpadporbFieldPusEnumPus_1_47k_ohm_pull_up 47K Ohm Pull Up
	RegisterSwpadctlpadporbFieldPusEnumPus_1_47k_ohm_pull_up RegisterSwpadctlpadporbFieldPusEnumType = 0x1

	// RegisterSwpadctlpadporbFieldPusEnumPus_2_100k_ohm_pull_up 100K Ohm Pull Up
	RegisterSwpadctlpadporbFieldPusEnumPus_2_100k_ohm_pull_up RegisterSwpadctlpadporbFieldPusEnumType = 0x2

	// RegisterSwpadctlpadporbFieldPusEnumPus_3_22k_ohm_pull_up 22K Ohm Pull Up
	RegisterSwpadctlpadporbFieldPusEnumPus_3_22k_ohm_pull_up RegisterSwpadctlpadporbFieldPusEnumType = 0x3

	RegisterSwpadctlpadporbFieldPusShift = 14
	RegisterSwpadctlpadporbFieldPusMask  = 0xc000
)

// GetPus Pull Up / Down Config. Field
func (r *RegisterSwpadctlpadporbType) GetPus() RegisterSwpadctlpadporbFieldPusEnumType {
	return RegisterSwpadctlpadporbFieldPusEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadporbFieldPusMask) >> RegisterSwpadctlpadporbFieldPusShift)
}

// SetPus Pull Up / Down Config. Field
func (r *RegisterSwpadctlpadporbType) SetPus(value RegisterSwpadctlpadporbFieldPusEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadporbFieldPusMask)|(uint32(value)<<RegisterSwpadctlpadporbFieldPusShift))
}

type RegisterSwpadctlpadporbFieldHysEnumType bool

const (
	// RegisterSwpadctlpadporbFieldHysEnumHys_0_hysteresis_disabled Hysteresis Disabled
	RegisterSwpadctlpadporbFieldHysEnumHys_0_hysteresis_disabled RegisterSwpadctlpadporbFieldHysEnumType = false

	// RegisterSwpadctlpadporbFieldHysEnumHys_1_hysteresis_enabled Hysteresis Enabled
	RegisterSwpadctlpadporbFieldHysEnumHys_1_hysteresis_enabled RegisterSwpadctlpadporbFieldHysEnumType = true

	RegisterSwpadctlpadporbFieldHysShift = 16
	RegisterSwpadctlpadporbFieldHysMask  = 0x10000
)

// GetHys Hyst. Enable Field
func (r *RegisterSwpadctlpadporbType) GetHys() RegisterSwpadctlpadporbFieldHysEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadporbFieldHysMask) != 0
}

// SetHys Hyst. Enable Field
func (r *RegisterSwpadctlpadporbType) SetHys(value RegisterSwpadctlpadporbFieldHysEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwpadctlpadporbFieldHysMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadporbFieldHysMask)
	}
}

// RegisterSwpadctlpadonoffType SW_PAD_CTL_PAD_ONOFF SW PAD Control Register
type RegisterSwpadctlpadonoffType uint32

func (r *RegisterSwpadctlpadonoffType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwpadctlpadonoffType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwpadctlpadonoffType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwpadctlpadonoffType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwpadctlpadonoffType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwpadctlpadonoffFieldSreEnumType bool

const (
	// RegisterSwpadctlpadonoffFieldSreEnumSre_0_slow_slew_rate Slow Slew Rate
	RegisterSwpadctlpadonoffFieldSreEnumSre_0_slow_slew_rate RegisterSwpadctlpadonoffFieldSreEnumType = false

	// RegisterSwpadctlpadonoffFieldSreEnumSre_1_fast_slew_rate Fast Slew Rate
	RegisterSwpadctlpadonoffFieldSreEnumSre_1_fast_slew_rate RegisterSwpadctlpadonoffFieldSreEnumType = true

	RegisterSwpadctlpadonoffFieldSreShift = 0
	RegisterSwpadctlpadonoffFieldSreMask  = 0x1
)

// GetSre Slew Rate Field
func (r *RegisterSwpadctlpadonoffType) GetSre() RegisterSwpadctlpadonoffFieldSreEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadonoffFieldSreMask) != 0
}

// SetSre Slew Rate Field
func (r *RegisterSwpadctlpadonoffType) SetSre(value RegisterSwpadctlpadonoffFieldSreEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwpadctlpadonoffFieldSreMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadonoffFieldSreMask)
	}
}

type RegisterSwpadctlpadonoffFieldDseEnumType uint8

const (
	// RegisterSwpadctlpadonoffFieldDseEnumDse_0_output_driver_disabled output driver disabled;
	RegisterSwpadctlpadonoffFieldDseEnumDse_0_output_driver_disabled RegisterSwpadctlpadonoffFieldDseEnumType = 0x0

	// RegisterSwpadctlpadonoffFieldDseEnumDse_1_r0_260_ohm___3_3v__150_ohm_1_8v__240_ohm_for_ddr R0(260 Ohm @ 3.3V, 150 Ohm@1.8V, 240 Ohm for DDR)
	RegisterSwpadctlpadonoffFieldDseEnumDse_1_r0_260_ohm___3_3v__150_ohm_1_8v__240_ohm_for_ddr RegisterSwpadctlpadonoffFieldDseEnumType = 0x1

	// RegisterSwpadctlpadonoffFieldDseEnumDse_2_r0_2 R0/2
	RegisterSwpadctlpadonoffFieldDseEnumDse_2_r0_2 RegisterSwpadctlpadonoffFieldDseEnumType = 0x2

	// RegisterSwpadctlpadonoffFieldDseEnumDse_3_r0_3 R0/3
	RegisterSwpadctlpadonoffFieldDseEnumDse_3_r0_3 RegisterSwpadctlpadonoffFieldDseEnumType = 0x3

	// RegisterSwpadctlpadonoffFieldDseEnumDse_4_r0_4 R0/4
	RegisterSwpadctlpadonoffFieldDseEnumDse_4_r0_4 RegisterSwpadctlpadonoffFieldDseEnumType = 0x4

	// RegisterSwpadctlpadonoffFieldDseEnumDse_5_r0_5 R0/5
	RegisterSwpadctlpadonoffFieldDseEnumDse_5_r0_5 RegisterSwpadctlpadonoffFieldDseEnumType = 0x5

	// RegisterSwpadctlpadonoffFieldDseEnumDse_6_r0_6 R0/6
	RegisterSwpadctlpadonoffFieldDseEnumDse_6_r0_6 RegisterSwpadctlpadonoffFieldDseEnumType = 0x6

	// RegisterSwpadctlpadonoffFieldDseEnumDse_7_r0_7 R0/7
	RegisterSwpadctlpadonoffFieldDseEnumDse_7_r0_7 RegisterSwpadctlpadonoffFieldDseEnumType = 0x7

	RegisterSwpadctlpadonoffFieldDseShift = 3
	RegisterSwpadctlpadonoffFieldDseMask  = 0x38
)

// GetDse Drive Strength Field
func (r *RegisterSwpadctlpadonoffType) GetDse() RegisterSwpadctlpadonoffFieldDseEnumType {
	return RegisterSwpadctlpadonoffFieldDseEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadonoffFieldDseMask) >> RegisterSwpadctlpadonoffFieldDseShift)
}

// SetDse Drive Strength Field
func (r *RegisterSwpadctlpadonoffType) SetDse(value RegisterSwpadctlpadonoffFieldDseEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadonoffFieldDseMask)|(uint32(value)<<RegisterSwpadctlpadonoffFieldDseShift))
}

type RegisterSwpadctlpadonoffFieldSpeedEnumType uint8

const (
	// RegisterSwpadctlpadonoffFieldSpeedEnumSpeed medium(100MHz)
	RegisterSwpadctlpadonoffFieldSpeedEnumSpeed RegisterSwpadctlpadonoffFieldSpeedEnumType = 0x2

	RegisterSwpadctlpadonoffFieldSpeedShift = 6
	RegisterSwpadctlpadonoffFieldSpeedMask  = 0xc0
)

// GetSpeed Speed Field
func (r *RegisterSwpadctlpadonoffType) GetSpeed() RegisterSwpadctlpadonoffFieldSpeedEnumType {
	return RegisterSwpadctlpadonoffFieldSpeedEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadonoffFieldSpeedMask) >> RegisterSwpadctlpadonoffFieldSpeedShift)
}

type RegisterSwpadctlpadonoffFieldOdeEnumType bool

const (
	// RegisterSwpadctlpadonoffFieldOdeEnumOde_0_open_drain_disabled Open Drain Disabled
	RegisterSwpadctlpadonoffFieldOdeEnumOde_0_open_drain_disabled RegisterSwpadctlpadonoffFieldOdeEnumType = false

	// RegisterSwpadctlpadonoffFieldOdeEnumOde_1_open_drain_enabled Open Drain Enabled
	RegisterSwpadctlpadonoffFieldOdeEnumOde_1_open_drain_enabled RegisterSwpadctlpadonoffFieldOdeEnumType = true

	RegisterSwpadctlpadonoffFieldOdeShift = 11
	RegisterSwpadctlpadonoffFieldOdeMask  = 0x800
)

// GetOde Open Drain Enable Field
func (r *RegisterSwpadctlpadonoffType) GetOde() RegisterSwpadctlpadonoffFieldOdeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadonoffFieldOdeMask) != 0
}

// SetOde Open Drain Enable Field
func (r *RegisterSwpadctlpadonoffType) SetOde(value RegisterSwpadctlpadonoffFieldOdeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwpadctlpadonoffFieldOdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadonoffFieldOdeMask)
	}
}

type RegisterSwpadctlpadonoffFieldPkeEnumType bool

const (
	// RegisterSwpadctlpadonoffFieldPkeEnumPke_0_pull_keeper_disabled Pull/Keeper Disabled
	RegisterSwpadctlpadonoffFieldPkeEnumPke_0_pull_keeper_disabled RegisterSwpadctlpadonoffFieldPkeEnumType = false

	// RegisterSwpadctlpadonoffFieldPkeEnumPke_1_pull_keeper_enabled Pull/Keeper Enabled
	RegisterSwpadctlpadonoffFieldPkeEnumPke_1_pull_keeper_enabled RegisterSwpadctlpadonoffFieldPkeEnumType = true

	RegisterSwpadctlpadonoffFieldPkeShift = 12
	RegisterSwpadctlpadonoffFieldPkeMask  = 0x1000
)

// GetPke Pull / Keep Enable Field
func (r *RegisterSwpadctlpadonoffType) GetPke() RegisterSwpadctlpadonoffFieldPkeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadonoffFieldPkeMask) != 0
}

// SetPke Pull / Keep Enable Field
func (r *RegisterSwpadctlpadonoffType) SetPke(value RegisterSwpadctlpadonoffFieldPkeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwpadctlpadonoffFieldPkeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadonoffFieldPkeMask)
	}
}

type RegisterSwpadctlpadonoffFieldPueEnumType bool

const (
	// RegisterSwpadctlpadonoffFieldPueEnumPue_0_keeper Keeper
	RegisterSwpadctlpadonoffFieldPueEnumPue_0_keeper RegisterSwpadctlpadonoffFieldPueEnumType = false

	// RegisterSwpadctlpadonoffFieldPueEnumPue_1_pull Pull
	RegisterSwpadctlpadonoffFieldPueEnumPue_1_pull RegisterSwpadctlpadonoffFieldPueEnumType = true

	RegisterSwpadctlpadonoffFieldPueShift = 13
	RegisterSwpadctlpadonoffFieldPueMask  = 0x2000
)

// GetPue Pull / Keep Select Field
func (r *RegisterSwpadctlpadonoffType) GetPue() RegisterSwpadctlpadonoffFieldPueEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadonoffFieldPueMask) != 0
}

// SetPue Pull / Keep Select Field
func (r *RegisterSwpadctlpadonoffType) SetPue(value RegisterSwpadctlpadonoffFieldPueEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwpadctlpadonoffFieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadonoffFieldPueMask)
	}
}

type RegisterSwpadctlpadonoffFieldPusEnumType uint8

const (
	// RegisterSwpadctlpadonoffFieldPusEnumPus_0_100k_ohm_pull_down 100K Ohm Pull Down
	RegisterSwpadctlpadonoffFieldPusEnumPus_0_100k_ohm_pull_down RegisterSwpadctlpadonoffFieldPusEnumType = 0x0

	// RegisterSwpadctlpadonoffFieldPusEnumPus_1_47k_ohm_pull_up 47K Ohm Pull Up
	RegisterSwpadctlpadonoffFieldPusEnumPus_1_47k_ohm_pull_up RegisterSwpadctlpadonoffFieldPusEnumType = 0x1

	// RegisterSwpadctlpadonoffFieldPusEnumPus_2_100k_ohm_pull_up 100K Ohm Pull Up
	RegisterSwpadctlpadonoffFieldPusEnumPus_2_100k_ohm_pull_up RegisterSwpadctlpadonoffFieldPusEnumType = 0x2

	// RegisterSwpadctlpadonoffFieldPusEnumPus_3_22k_ohm_pull_up 22K Ohm Pull Up
	RegisterSwpadctlpadonoffFieldPusEnumPus_3_22k_ohm_pull_up RegisterSwpadctlpadonoffFieldPusEnumType = 0x3

	RegisterSwpadctlpadonoffFieldPusShift = 14
	RegisterSwpadctlpadonoffFieldPusMask  = 0xc000
)

// GetPus Pull Up / Down Config. Field
func (r *RegisterSwpadctlpadonoffType) GetPus() RegisterSwpadctlpadonoffFieldPusEnumType {
	return RegisterSwpadctlpadonoffFieldPusEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadonoffFieldPusMask) >> RegisterSwpadctlpadonoffFieldPusShift)
}

// SetPus Pull Up / Down Config. Field
func (r *RegisterSwpadctlpadonoffType) SetPus(value RegisterSwpadctlpadonoffFieldPusEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadonoffFieldPusMask)|(uint32(value)<<RegisterSwpadctlpadonoffFieldPusShift))
}

type RegisterSwpadctlpadonoffFieldHysEnumType bool

const (
	// RegisterSwpadctlpadonoffFieldHysEnumHys_0_hysteresis_disabled Hysteresis Disabled
	RegisterSwpadctlpadonoffFieldHysEnumHys_0_hysteresis_disabled RegisterSwpadctlpadonoffFieldHysEnumType = false

	// RegisterSwpadctlpadonoffFieldHysEnumHys_1_hysteresis_enabled Hysteresis Enabled
	RegisterSwpadctlpadonoffFieldHysEnumHys_1_hysteresis_enabled RegisterSwpadctlpadonoffFieldHysEnumType = true

	RegisterSwpadctlpadonoffFieldHysShift = 16
	RegisterSwpadctlpadonoffFieldHysMask  = 0x10000
)

// GetHys Hyst. Enable Field
func (r *RegisterSwpadctlpadonoffType) GetHys() RegisterSwpadctlpadonoffFieldHysEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadonoffFieldHysMask) != 0
}

// SetHys Hyst. Enable Field
func (r *RegisterSwpadctlpadonoffType) SetHys(value RegisterSwpadctlpadonoffFieldHysEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwpadctlpadonoffFieldHysMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadonoffFieldHysMask)
	}
}

// RegisterSwpadctlpadwakeupType SW_PAD_CTL_PAD_WAKEUP SW PAD Control Register
type RegisterSwpadctlpadwakeupType uint32

func (r *RegisterSwpadctlpadwakeupType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwpadctlpadwakeupType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwpadctlpadwakeupType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwpadctlpadwakeupType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwpadctlpadwakeupType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwpadctlpadwakeupFieldSreEnumType bool

const (
	// RegisterSwpadctlpadwakeupFieldSreEnumSre_0_slow_slew_rate Slow Slew Rate
	RegisterSwpadctlpadwakeupFieldSreEnumSre_0_slow_slew_rate RegisterSwpadctlpadwakeupFieldSreEnumType = false

	// RegisterSwpadctlpadwakeupFieldSreEnumSre_1_fast_slew_rate Fast Slew Rate
	RegisterSwpadctlpadwakeupFieldSreEnumSre_1_fast_slew_rate RegisterSwpadctlpadwakeupFieldSreEnumType = true

	RegisterSwpadctlpadwakeupFieldSreShift = 0
	RegisterSwpadctlpadwakeupFieldSreMask  = 0x1
)

// GetSre Slew Rate Field
func (r *RegisterSwpadctlpadwakeupType) GetSre() RegisterSwpadctlpadwakeupFieldSreEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadwakeupFieldSreMask) != 0
}

// SetSre Slew Rate Field
func (r *RegisterSwpadctlpadwakeupType) SetSre(value RegisterSwpadctlpadwakeupFieldSreEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwpadctlpadwakeupFieldSreMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadwakeupFieldSreMask)
	}
}

type RegisterSwpadctlpadwakeupFieldDseEnumType uint8

const (
	// RegisterSwpadctlpadwakeupFieldDseEnumDse_0_output_driver_disabled output driver disabled;
	RegisterSwpadctlpadwakeupFieldDseEnumDse_0_output_driver_disabled RegisterSwpadctlpadwakeupFieldDseEnumType = 0x0

	// RegisterSwpadctlpadwakeupFieldDseEnumDse_1_r0_260_ohm___3_3v__150_ohm_1_8v__240_ohm_for_ddr R0(260 Ohm @ 3.3V, 150 Ohm@1.8V, 240 Ohm for DDR)
	RegisterSwpadctlpadwakeupFieldDseEnumDse_1_r0_260_ohm___3_3v__150_ohm_1_8v__240_ohm_for_ddr RegisterSwpadctlpadwakeupFieldDseEnumType = 0x1

	// RegisterSwpadctlpadwakeupFieldDseEnumDse_2_r0_2 R0/2
	RegisterSwpadctlpadwakeupFieldDseEnumDse_2_r0_2 RegisterSwpadctlpadwakeupFieldDseEnumType = 0x2

	// RegisterSwpadctlpadwakeupFieldDseEnumDse_3_r0_3 R0/3
	RegisterSwpadctlpadwakeupFieldDseEnumDse_3_r0_3 RegisterSwpadctlpadwakeupFieldDseEnumType = 0x3

	// RegisterSwpadctlpadwakeupFieldDseEnumDse_4_r0_4 R0/4
	RegisterSwpadctlpadwakeupFieldDseEnumDse_4_r0_4 RegisterSwpadctlpadwakeupFieldDseEnumType = 0x4

	// RegisterSwpadctlpadwakeupFieldDseEnumDse_5_r0_5 R0/5
	RegisterSwpadctlpadwakeupFieldDseEnumDse_5_r0_5 RegisterSwpadctlpadwakeupFieldDseEnumType = 0x5

	// RegisterSwpadctlpadwakeupFieldDseEnumDse_6_r0_6 R0/6
	RegisterSwpadctlpadwakeupFieldDseEnumDse_6_r0_6 RegisterSwpadctlpadwakeupFieldDseEnumType = 0x6

	// RegisterSwpadctlpadwakeupFieldDseEnumDse_7_r0_7 R0/7
	RegisterSwpadctlpadwakeupFieldDseEnumDse_7_r0_7 RegisterSwpadctlpadwakeupFieldDseEnumType = 0x7

	RegisterSwpadctlpadwakeupFieldDseShift = 3
	RegisterSwpadctlpadwakeupFieldDseMask  = 0x38
)

// GetDse Drive Strength Field
func (r *RegisterSwpadctlpadwakeupType) GetDse() RegisterSwpadctlpadwakeupFieldDseEnumType {
	return RegisterSwpadctlpadwakeupFieldDseEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadwakeupFieldDseMask) >> RegisterSwpadctlpadwakeupFieldDseShift)
}

// SetDse Drive Strength Field
func (r *RegisterSwpadctlpadwakeupType) SetDse(value RegisterSwpadctlpadwakeupFieldDseEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadwakeupFieldDseMask)|(uint32(value)<<RegisterSwpadctlpadwakeupFieldDseShift))
}

type RegisterSwpadctlpadwakeupFieldSpeedEnumType uint8

const (
	// RegisterSwpadctlpadwakeupFieldSpeedEnumSpeed medium(100MHz)
	RegisterSwpadctlpadwakeupFieldSpeedEnumSpeed RegisterSwpadctlpadwakeupFieldSpeedEnumType = 0x2

	RegisterSwpadctlpadwakeupFieldSpeedShift = 6
	RegisterSwpadctlpadwakeupFieldSpeedMask  = 0xc0
)

// GetSpeed Speed Field
func (r *RegisterSwpadctlpadwakeupType) GetSpeed() RegisterSwpadctlpadwakeupFieldSpeedEnumType {
	return RegisterSwpadctlpadwakeupFieldSpeedEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadwakeupFieldSpeedMask) >> RegisterSwpadctlpadwakeupFieldSpeedShift)
}

type RegisterSwpadctlpadwakeupFieldOdeEnumType bool

const (
	// RegisterSwpadctlpadwakeupFieldOdeEnumOde_0_open_drain_disabled Open Drain Disabled
	RegisterSwpadctlpadwakeupFieldOdeEnumOde_0_open_drain_disabled RegisterSwpadctlpadwakeupFieldOdeEnumType = false

	// RegisterSwpadctlpadwakeupFieldOdeEnumOde_1_open_drain_enabled Open Drain Enabled
	RegisterSwpadctlpadwakeupFieldOdeEnumOde_1_open_drain_enabled RegisterSwpadctlpadwakeupFieldOdeEnumType = true

	RegisterSwpadctlpadwakeupFieldOdeShift = 11
	RegisterSwpadctlpadwakeupFieldOdeMask  = 0x800
)

// GetOde Open Drain Enable Field
func (r *RegisterSwpadctlpadwakeupType) GetOde() RegisterSwpadctlpadwakeupFieldOdeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadwakeupFieldOdeMask) != 0
}

// SetOde Open Drain Enable Field
func (r *RegisterSwpadctlpadwakeupType) SetOde(value RegisterSwpadctlpadwakeupFieldOdeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwpadctlpadwakeupFieldOdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadwakeupFieldOdeMask)
	}
}

type RegisterSwpadctlpadwakeupFieldPkeEnumType bool

const (
	// RegisterSwpadctlpadwakeupFieldPkeEnumPke_0_pull_keeper_disabled Pull/Keeper Disabled
	RegisterSwpadctlpadwakeupFieldPkeEnumPke_0_pull_keeper_disabled RegisterSwpadctlpadwakeupFieldPkeEnumType = false

	// RegisterSwpadctlpadwakeupFieldPkeEnumPke_1_pull_keeper_enabled Pull/Keeper Enabled
	RegisterSwpadctlpadwakeupFieldPkeEnumPke_1_pull_keeper_enabled RegisterSwpadctlpadwakeupFieldPkeEnumType = true

	RegisterSwpadctlpadwakeupFieldPkeShift = 12
	RegisterSwpadctlpadwakeupFieldPkeMask  = 0x1000
)

// GetPke Pull / Keep Enable Field
func (r *RegisterSwpadctlpadwakeupType) GetPke() RegisterSwpadctlpadwakeupFieldPkeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadwakeupFieldPkeMask) != 0
}

// SetPke Pull / Keep Enable Field
func (r *RegisterSwpadctlpadwakeupType) SetPke(value RegisterSwpadctlpadwakeupFieldPkeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwpadctlpadwakeupFieldPkeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadwakeupFieldPkeMask)
	}
}

type RegisterSwpadctlpadwakeupFieldPueEnumType bool

const (
	// RegisterSwpadctlpadwakeupFieldPueEnumPue_0_keeper Keeper
	RegisterSwpadctlpadwakeupFieldPueEnumPue_0_keeper RegisterSwpadctlpadwakeupFieldPueEnumType = false

	// RegisterSwpadctlpadwakeupFieldPueEnumPue_1_pull Pull
	RegisterSwpadctlpadwakeupFieldPueEnumPue_1_pull RegisterSwpadctlpadwakeupFieldPueEnumType = true

	RegisterSwpadctlpadwakeupFieldPueShift = 13
	RegisterSwpadctlpadwakeupFieldPueMask  = 0x2000
)

// GetPue Pull / Keep Select Field
func (r *RegisterSwpadctlpadwakeupType) GetPue() RegisterSwpadctlpadwakeupFieldPueEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadwakeupFieldPueMask) != 0
}

// SetPue Pull / Keep Select Field
func (r *RegisterSwpadctlpadwakeupType) SetPue(value RegisterSwpadctlpadwakeupFieldPueEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwpadctlpadwakeupFieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadwakeupFieldPueMask)
	}
}

type RegisterSwpadctlpadwakeupFieldPusEnumType uint8

const (
	// RegisterSwpadctlpadwakeupFieldPusEnumPus_0_100k_ohm_pull_down 100K Ohm Pull Down
	RegisterSwpadctlpadwakeupFieldPusEnumPus_0_100k_ohm_pull_down RegisterSwpadctlpadwakeupFieldPusEnumType = 0x0

	// RegisterSwpadctlpadwakeupFieldPusEnumPus_1_47k_ohm_pull_up 47K Ohm Pull Up
	RegisterSwpadctlpadwakeupFieldPusEnumPus_1_47k_ohm_pull_up RegisterSwpadctlpadwakeupFieldPusEnumType = 0x1

	// RegisterSwpadctlpadwakeupFieldPusEnumPus_2_100k_ohm_pull_up 100K Ohm Pull Up
	RegisterSwpadctlpadwakeupFieldPusEnumPus_2_100k_ohm_pull_up RegisterSwpadctlpadwakeupFieldPusEnumType = 0x2

	// RegisterSwpadctlpadwakeupFieldPusEnumPus_3_22k_ohm_pull_up 22K Ohm Pull Up
	RegisterSwpadctlpadwakeupFieldPusEnumPus_3_22k_ohm_pull_up RegisterSwpadctlpadwakeupFieldPusEnumType = 0x3

	RegisterSwpadctlpadwakeupFieldPusShift = 14
	RegisterSwpadctlpadwakeupFieldPusMask  = 0xc000
)

// GetPus Pull Up / Down Config. Field
func (r *RegisterSwpadctlpadwakeupType) GetPus() RegisterSwpadctlpadwakeupFieldPusEnumType {
	return RegisterSwpadctlpadwakeupFieldPusEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadwakeupFieldPusMask) >> RegisterSwpadctlpadwakeupFieldPusShift)
}

// SetPus Pull Up / Down Config. Field
func (r *RegisterSwpadctlpadwakeupType) SetPus(value RegisterSwpadctlpadwakeupFieldPusEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadwakeupFieldPusMask)|(uint32(value)<<RegisterSwpadctlpadwakeupFieldPusShift))
}

type RegisterSwpadctlpadwakeupFieldHysEnumType bool

const (
	// RegisterSwpadctlpadwakeupFieldHysEnumHys_0_hysteresis_disabled Hysteresis Disabled
	RegisterSwpadctlpadwakeupFieldHysEnumHys_0_hysteresis_disabled RegisterSwpadctlpadwakeupFieldHysEnumType = false

	// RegisterSwpadctlpadwakeupFieldHysEnumHys_1_hysteresis_enabled Hysteresis Enabled
	RegisterSwpadctlpadwakeupFieldHysEnumHys_1_hysteresis_enabled RegisterSwpadctlpadwakeupFieldHysEnumType = true

	RegisterSwpadctlpadwakeupFieldHysShift = 16
	RegisterSwpadctlpadwakeupFieldHysMask  = 0x10000
)

// GetHys Hyst. Enable Field
func (r *RegisterSwpadctlpadwakeupType) GetHys() RegisterSwpadctlpadwakeupFieldHysEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadwakeupFieldHysMask) != 0
}

// SetHys Hyst. Enable Field
func (r *RegisterSwpadctlpadwakeupType) SetHys(value RegisterSwpadctlpadwakeupFieldHysEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwpadctlpadwakeupFieldHysMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadwakeupFieldHysMask)
	}
}

// RegisterSwpadctlpadpmiconreqType SW_PAD_CTL_PAD_PMIC_ON_REQ SW PAD Control Register
type RegisterSwpadctlpadpmiconreqType uint32

func (r *RegisterSwpadctlpadpmiconreqType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwpadctlpadpmiconreqType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwpadctlpadpmiconreqType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwpadctlpadpmiconreqType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwpadctlpadpmiconreqType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwpadctlpadpmiconreqFieldSreEnumType bool

const (
	// RegisterSwpadctlpadpmiconreqFieldSreEnumSre_0_slow_slew_rate Slow Slew Rate
	RegisterSwpadctlpadpmiconreqFieldSreEnumSre_0_slow_slew_rate RegisterSwpadctlpadpmiconreqFieldSreEnumType = false

	// RegisterSwpadctlpadpmiconreqFieldSreEnumSre_1_fast_slew_rate Fast Slew Rate
	RegisterSwpadctlpadpmiconreqFieldSreEnumSre_1_fast_slew_rate RegisterSwpadctlpadpmiconreqFieldSreEnumType = true

	RegisterSwpadctlpadpmiconreqFieldSreShift = 0
	RegisterSwpadctlpadpmiconreqFieldSreMask  = 0x1
)

// GetSre Slew Rate Field
func (r *RegisterSwpadctlpadpmiconreqType) GetSre() RegisterSwpadctlpadpmiconreqFieldSreEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadpmiconreqFieldSreMask) != 0
}

// SetSre Slew Rate Field
func (r *RegisterSwpadctlpadpmiconreqType) SetSre(value RegisterSwpadctlpadpmiconreqFieldSreEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwpadctlpadpmiconreqFieldSreMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadpmiconreqFieldSreMask)
	}
}

type RegisterSwpadctlpadpmiconreqFieldDseEnumType uint8

const (
	// RegisterSwpadctlpadpmiconreqFieldDseEnumDse_0_output_driver_disabled output driver disabled;
	RegisterSwpadctlpadpmiconreqFieldDseEnumDse_0_output_driver_disabled RegisterSwpadctlpadpmiconreqFieldDseEnumType = 0x0

	// RegisterSwpadctlpadpmiconreqFieldDseEnumDse_1_r0_260_ohm___3_3v__150_ohm_1_8v__240_ohm_for_ddr R0(260 Ohm @ 3.3V, 150 Ohm@1.8V, 240 Ohm for DDR)
	RegisterSwpadctlpadpmiconreqFieldDseEnumDse_1_r0_260_ohm___3_3v__150_ohm_1_8v__240_ohm_for_ddr RegisterSwpadctlpadpmiconreqFieldDseEnumType = 0x1

	// RegisterSwpadctlpadpmiconreqFieldDseEnumDse_2_r0_2 R0/2
	RegisterSwpadctlpadpmiconreqFieldDseEnumDse_2_r0_2 RegisterSwpadctlpadpmiconreqFieldDseEnumType = 0x2

	// RegisterSwpadctlpadpmiconreqFieldDseEnumDse_3_r0_3 R0/3
	RegisterSwpadctlpadpmiconreqFieldDseEnumDse_3_r0_3 RegisterSwpadctlpadpmiconreqFieldDseEnumType = 0x3

	// RegisterSwpadctlpadpmiconreqFieldDseEnumDse_4_r0_4 R0/4
	RegisterSwpadctlpadpmiconreqFieldDseEnumDse_4_r0_4 RegisterSwpadctlpadpmiconreqFieldDseEnumType = 0x4

	// RegisterSwpadctlpadpmiconreqFieldDseEnumDse_5_r0_5 R0/5
	RegisterSwpadctlpadpmiconreqFieldDseEnumDse_5_r0_5 RegisterSwpadctlpadpmiconreqFieldDseEnumType = 0x5

	// RegisterSwpadctlpadpmiconreqFieldDseEnumDse_6_r0_6 R0/6
	RegisterSwpadctlpadpmiconreqFieldDseEnumDse_6_r0_6 RegisterSwpadctlpadpmiconreqFieldDseEnumType = 0x6

	// RegisterSwpadctlpadpmiconreqFieldDseEnumDse_7_r0_7 R0/7
	RegisterSwpadctlpadpmiconreqFieldDseEnumDse_7_r0_7 RegisterSwpadctlpadpmiconreqFieldDseEnumType = 0x7

	RegisterSwpadctlpadpmiconreqFieldDseShift = 3
	RegisterSwpadctlpadpmiconreqFieldDseMask  = 0x38
)

// GetDse Drive Strength Field
func (r *RegisterSwpadctlpadpmiconreqType) GetDse() RegisterSwpadctlpadpmiconreqFieldDseEnumType {
	return RegisterSwpadctlpadpmiconreqFieldDseEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadpmiconreqFieldDseMask) >> RegisterSwpadctlpadpmiconreqFieldDseShift)
}

// SetDse Drive Strength Field
func (r *RegisterSwpadctlpadpmiconreqType) SetDse(value RegisterSwpadctlpadpmiconreqFieldDseEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadpmiconreqFieldDseMask)|(uint32(value)<<RegisterSwpadctlpadpmiconreqFieldDseShift))
}

type RegisterSwpadctlpadpmiconreqFieldSpeedEnumType uint8

const (
	// RegisterSwpadctlpadpmiconreqFieldSpeedEnumSpeed medium(100MHz)
	RegisterSwpadctlpadpmiconreqFieldSpeedEnumSpeed RegisterSwpadctlpadpmiconreqFieldSpeedEnumType = 0x2

	RegisterSwpadctlpadpmiconreqFieldSpeedShift = 6
	RegisterSwpadctlpadpmiconreqFieldSpeedMask  = 0xc0
)

// GetSpeed Speed Field
func (r *RegisterSwpadctlpadpmiconreqType) GetSpeed() RegisterSwpadctlpadpmiconreqFieldSpeedEnumType {
	return RegisterSwpadctlpadpmiconreqFieldSpeedEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadpmiconreqFieldSpeedMask) >> RegisterSwpadctlpadpmiconreqFieldSpeedShift)
}

type RegisterSwpadctlpadpmiconreqFieldOdeEnumType bool

const (
	// RegisterSwpadctlpadpmiconreqFieldOdeEnumOde_0_open_drain_disabled Open Drain Disabled
	RegisterSwpadctlpadpmiconreqFieldOdeEnumOde_0_open_drain_disabled RegisterSwpadctlpadpmiconreqFieldOdeEnumType = false

	// RegisterSwpadctlpadpmiconreqFieldOdeEnumOde_1_open_drain_enabled Open Drain Enabled
	RegisterSwpadctlpadpmiconreqFieldOdeEnumOde_1_open_drain_enabled RegisterSwpadctlpadpmiconreqFieldOdeEnumType = true

	RegisterSwpadctlpadpmiconreqFieldOdeShift = 11
	RegisterSwpadctlpadpmiconreqFieldOdeMask  = 0x800
)

// GetOde Open Drain Enable Field
func (r *RegisterSwpadctlpadpmiconreqType) GetOde() RegisterSwpadctlpadpmiconreqFieldOdeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadpmiconreqFieldOdeMask) != 0
}

// SetOde Open Drain Enable Field
func (r *RegisterSwpadctlpadpmiconreqType) SetOde(value RegisterSwpadctlpadpmiconreqFieldOdeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwpadctlpadpmiconreqFieldOdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadpmiconreqFieldOdeMask)
	}
}

type RegisterSwpadctlpadpmiconreqFieldPkeEnumType bool

const (
	// RegisterSwpadctlpadpmiconreqFieldPkeEnumPke_0_pull_keeper_disabled Pull/Keeper Disabled
	RegisterSwpadctlpadpmiconreqFieldPkeEnumPke_0_pull_keeper_disabled RegisterSwpadctlpadpmiconreqFieldPkeEnumType = false

	// RegisterSwpadctlpadpmiconreqFieldPkeEnumPke_1_pull_keeper_enabled Pull/Keeper Enabled
	RegisterSwpadctlpadpmiconreqFieldPkeEnumPke_1_pull_keeper_enabled RegisterSwpadctlpadpmiconreqFieldPkeEnumType = true

	RegisterSwpadctlpadpmiconreqFieldPkeShift = 12
	RegisterSwpadctlpadpmiconreqFieldPkeMask  = 0x1000
)

// GetPke Pull / Keep Enable Field
func (r *RegisterSwpadctlpadpmiconreqType) GetPke() RegisterSwpadctlpadpmiconreqFieldPkeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadpmiconreqFieldPkeMask) != 0
}

// SetPke Pull / Keep Enable Field
func (r *RegisterSwpadctlpadpmiconreqType) SetPke(value RegisterSwpadctlpadpmiconreqFieldPkeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwpadctlpadpmiconreqFieldPkeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadpmiconreqFieldPkeMask)
	}
}

type RegisterSwpadctlpadpmiconreqFieldPueEnumType bool

const (
	// RegisterSwpadctlpadpmiconreqFieldPueEnumPue_0_keeper Keeper
	RegisterSwpadctlpadpmiconreqFieldPueEnumPue_0_keeper RegisterSwpadctlpadpmiconreqFieldPueEnumType = false

	// RegisterSwpadctlpadpmiconreqFieldPueEnumPue_1_pull Pull
	RegisterSwpadctlpadpmiconreqFieldPueEnumPue_1_pull RegisterSwpadctlpadpmiconreqFieldPueEnumType = true

	RegisterSwpadctlpadpmiconreqFieldPueShift = 13
	RegisterSwpadctlpadpmiconreqFieldPueMask  = 0x2000
)

// GetPue Pull / Keep Select Field
func (r *RegisterSwpadctlpadpmiconreqType) GetPue() RegisterSwpadctlpadpmiconreqFieldPueEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadpmiconreqFieldPueMask) != 0
}

// SetPue Pull / Keep Select Field
func (r *RegisterSwpadctlpadpmiconreqType) SetPue(value RegisterSwpadctlpadpmiconreqFieldPueEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwpadctlpadpmiconreqFieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadpmiconreqFieldPueMask)
	}
}

type RegisterSwpadctlpadpmiconreqFieldPusEnumType uint8

const (
	// RegisterSwpadctlpadpmiconreqFieldPusEnumPus_0_100k_ohm_pull_down 100K Ohm Pull Down
	RegisterSwpadctlpadpmiconreqFieldPusEnumPus_0_100k_ohm_pull_down RegisterSwpadctlpadpmiconreqFieldPusEnumType = 0x0

	// RegisterSwpadctlpadpmiconreqFieldPusEnumPus_1_47k_ohm_pull_up 47K Ohm Pull Up
	RegisterSwpadctlpadpmiconreqFieldPusEnumPus_1_47k_ohm_pull_up RegisterSwpadctlpadpmiconreqFieldPusEnumType = 0x1

	// RegisterSwpadctlpadpmiconreqFieldPusEnumPus_2_100k_ohm_pull_up 100K Ohm Pull Up
	RegisterSwpadctlpadpmiconreqFieldPusEnumPus_2_100k_ohm_pull_up RegisterSwpadctlpadpmiconreqFieldPusEnumType = 0x2

	// RegisterSwpadctlpadpmiconreqFieldPusEnumPus_3_22k_ohm_pull_up 22K Ohm Pull Up
	RegisterSwpadctlpadpmiconreqFieldPusEnumPus_3_22k_ohm_pull_up RegisterSwpadctlpadpmiconreqFieldPusEnumType = 0x3

	RegisterSwpadctlpadpmiconreqFieldPusShift = 14
	RegisterSwpadctlpadpmiconreqFieldPusMask  = 0xc000
)

// GetPus Pull Up / Down Config. Field
func (r *RegisterSwpadctlpadpmiconreqType) GetPus() RegisterSwpadctlpadpmiconreqFieldPusEnumType {
	return RegisterSwpadctlpadpmiconreqFieldPusEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadpmiconreqFieldPusMask) >> RegisterSwpadctlpadpmiconreqFieldPusShift)
}

// SetPus Pull Up / Down Config. Field
func (r *RegisterSwpadctlpadpmiconreqType) SetPus(value RegisterSwpadctlpadpmiconreqFieldPusEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadpmiconreqFieldPusMask)|(uint32(value)<<RegisterSwpadctlpadpmiconreqFieldPusShift))
}

type RegisterSwpadctlpadpmiconreqFieldHysEnumType bool

const (
	// RegisterSwpadctlpadpmiconreqFieldHysEnumHys_0_hysteresis_disabled Hysteresis Disabled
	RegisterSwpadctlpadpmiconreqFieldHysEnumHys_0_hysteresis_disabled RegisterSwpadctlpadpmiconreqFieldHysEnumType = false

	// RegisterSwpadctlpadpmiconreqFieldHysEnumHys_1_hysteresis_enabled Hysteresis Enabled
	RegisterSwpadctlpadpmiconreqFieldHysEnumHys_1_hysteresis_enabled RegisterSwpadctlpadpmiconreqFieldHysEnumType = true

	RegisterSwpadctlpadpmiconreqFieldHysShift = 16
	RegisterSwpadctlpadpmiconreqFieldHysMask  = 0x10000
)

// GetHys Hyst. Enable Field
func (r *RegisterSwpadctlpadpmiconreqType) GetHys() RegisterSwpadctlpadpmiconreqFieldHysEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadpmiconreqFieldHysMask) != 0
}

// SetHys Hyst. Enable Field
func (r *RegisterSwpadctlpadpmiconreqType) SetHys(value RegisterSwpadctlpadpmiconreqFieldHysEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwpadctlpadpmiconreqFieldHysMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadpmiconreqFieldHysMask)
	}
}

// RegisterSwpadctlpadpmicstbyreqType SW_PAD_CTL_PAD_PMIC_STBY_REQ SW PAD Control Register
type RegisterSwpadctlpadpmicstbyreqType uint32

func (r *RegisterSwpadctlpadpmicstbyreqType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwpadctlpadpmicstbyreqType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwpadctlpadpmicstbyreqType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwpadctlpadpmicstbyreqType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwpadctlpadpmicstbyreqType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwpadctlpadpmicstbyreqFieldSreEnumType bool

const (
	// RegisterSwpadctlpadpmicstbyreqFieldSreEnumSre_0_slow_slew_rate Slow Slew Rate
	RegisterSwpadctlpadpmicstbyreqFieldSreEnumSre_0_slow_slew_rate RegisterSwpadctlpadpmicstbyreqFieldSreEnumType = false

	// RegisterSwpadctlpadpmicstbyreqFieldSreEnumSre_1_fast_slew_rate Fast Slew Rate
	RegisterSwpadctlpadpmicstbyreqFieldSreEnumSre_1_fast_slew_rate RegisterSwpadctlpadpmicstbyreqFieldSreEnumType = true

	RegisterSwpadctlpadpmicstbyreqFieldSreShift = 0
	RegisterSwpadctlpadpmicstbyreqFieldSreMask  = 0x1
)

// GetSre Slew Rate Field
func (r *RegisterSwpadctlpadpmicstbyreqType) GetSre() RegisterSwpadctlpadpmicstbyreqFieldSreEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadpmicstbyreqFieldSreMask) != 0
}

// SetSre Slew Rate Field
func (r *RegisterSwpadctlpadpmicstbyreqType) SetSre(value RegisterSwpadctlpadpmicstbyreqFieldSreEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwpadctlpadpmicstbyreqFieldSreMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadpmicstbyreqFieldSreMask)
	}
}

type RegisterSwpadctlpadpmicstbyreqFieldDseEnumType uint8

const (
	// RegisterSwpadctlpadpmicstbyreqFieldDseEnumDse_0_output_driver_disabled output driver disabled;
	RegisterSwpadctlpadpmicstbyreqFieldDseEnumDse_0_output_driver_disabled RegisterSwpadctlpadpmicstbyreqFieldDseEnumType = 0x0

	// RegisterSwpadctlpadpmicstbyreqFieldDseEnumDse_1_r0_260_ohm___3_3v__150_ohm_1_8v__240_ohm_for_ddr R0(260 Ohm @ 3.3V, 150 Ohm@1.8V, 240 Ohm for DDR)
	RegisterSwpadctlpadpmicstbyreqFieldDseEnumDse_1_r0_260_ohm___3_3v__150_ohm_1_8v__240_ohm_for_ddr RegisterSwpadctlpadpmicstbyreqFieldDseEnumType = 0x1

	// RegisterSwpadctlpadpmicstbyreqFieldDseEnumDse_2_r0_2 R0/2
	RegisterSwpadctlpadpmicstbyreqFieldDseEnumDse_2_r0_2 RegisterSwpadctlpadpmicstbyreqFieldDseEnumType = 0x2

	// RegisterSwpadctlpadpmicstbyreqFieldDseEnumDse_3_r0_3 R0/3
	RegisterSwpadctlpadpmicstbyreqFieldDseEnumDse_3_r0_3 RegisterSwpadctlpadpmicstbyreqFieldDseEnumType = 0x3

	// RegisterSwpadctlpadpmicstbyreqFieldDseEnumDse_4_r0_4 R0/4
	RegisterSwpadctlpadpmicstbyreqFieldDseEnumDse_4_r0_4 RegisterSwpadctlpadpmicstbyreqFieldDseEnumType = 0x4

	// RegisterSwpadctlpadpmicstbyreqFieldDseEnumDse_5_r0_5 R0/5
	RegisterSwpadctlpadpmicstbyreqFieldDseEnumDse_5_r0_5 RegisterSwpadctlpadpmicstbyreqFieldDseEnumType = 0x5

	// RegisterSwpadctlpadpmicstbyreqFieldDseEnumDse_6_r0_6 R0/6
	RegisterSwpadctlpadpmicstbyreqFieldDseEnumDse_6_r0_6 RegisterSwpadctlpadpmicstbyreqFieldDseEnumType = 0x6

	// RegisterSwpadctlpadpmicstbyreqFieldDseEnumDse_7_r0_7 R0/7
	RegisterSwpadctlpadpmicstbyreqFieldDseEnumDse_7_r0_7 RegisterSwpadctlpadpmicstbyreqFieldDseEnumType = 0x7

	RegisterSwpadctlpadpmicstbyreqFieldDseShift = 3
	RegisterSwpadctlpadpmicstbyreqFieldDseMask  = 0x38
)

// GetDse Drive Strength Field
func (r *RegisterSwpadctlpadpmicstbyreqType) GetDse() RegisterSwpadctlpadpmicstbyreqFieldDseEnumType {
	return RegisterSwpadctlpadpmicstbyreqFieldDseEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadpmicstbyreqFieldDseMask) >> RegisterSwpadctlpadpmicstbyreqFieldDseShift)
}

// SetDse Drive Strength Field
func (r *RegisterSwpadctlpadpmicstbyreqType) SetDse(value RegisterSwpadctlpadpmicstbyreqFieldDseEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadpmicstbyreqFieldDseMask)|(uint32(value)<<RegisterSwpadctlpadpmicstbyreqFieldDseShift))
}

type RegisterSwpadctlpadpmicstbyreqFieldSpeedEnumType uint8

const (
	// RegisterSwpadctlpadpmicstbyreqFieldSpeedEnumSpeed medium(100MHz)
	RegisterSwpadctlpadpmicstbyreqFieldSpeedEnumSpeed RegisterSwpadctlpadpmicstbyreqFieldSpeedEnumType = 0x2

	RegisterSwpadctlpadpmicstbyreqFieldSpeedShift = 6
	RegisterSwpadctlpadpmicstbyreqFieldSpeedMask  = 0xc0
)

// GetSpeed Speed Field
func (r *RegisterSwpadctlpadpmicstbyreqType) GetSpeed() RegisterSwpadctlpadpmicstbyreqFieldSpeedEnumType {
	return RegisterSwpadctlpadpmicstbyreqFieldSpeedEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadpmicstbyreqFieldSpeedMask) >> RegisterSwpadctlpadpmicstbyreqFieldSpeedShift)
}

type RegisterSwpadctlpadpmicstbyreqFieldOdeEnumType bool

const (
	// RegisterSwpadctlpadpmicstbyreqFieldOdeEnumOde_0_open_drain_disabled Open Drain Disabled
	RegisterSwpadctlpadpmicstbyreqFieldOdeEnumOde_0_open_drain_disabled RegisterSwpadctlpadpmicstbyreqFieldOdeEnumType = false

	// RegisterSwpadctlpadpmicstbyreqFieldOdeEnumOde_1_open_drain_enabled Open Drain Enabled
	RegisterSwpadctlpadpmicstbyreqFieldOdeEnumOde_1_open_drain_enabled RegisterSwpadctlpadpmicstbyreqFieldOdeEnumType = true

	RegisterSwpadctlpadpmicstbyreqFieldOdeShift = 11
	RegisterSwpadctlpadpmicstbyreqFieldOdeMask  = 0x800
)

// GetOde Open Drain Enable Field
func (r *RegisterSwpadctlpadpmicstbyreqType) GetOde() RegisterSwpadctlpadpmicstbyreqFieldOdeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadpmicstbyreqFieldOdeMask) != 0
}

// SetOde Open Drain Enable Field
func (r *RegisterSwpadctlpadpmicstbyreqType) SetOde(value RegisterSwpadctlpadpmicstbyreqFieldOdeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwpadctlpadpmicstbyreqFieldOdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadpmicstbyreqFieldOdeMask)
	}
}

type RegisterSwpadctlpadpmicstbyreqFieldPkeEnumType bool

const (
	// RegisterSwpadctlpadpmicstbyreqFieldPkeEnumPke_0_pull_keeper_disabled Pull/Keeper Disabled
	RegisterSwpadctlpadpmicstbyreqFieldPkeEnumPke_0_pull_keeper_disabled RegisterSwpadctlpadpmicstbyreqFieldPkeEnumType = false

	// RegisterSwpadctlpadpmicstbyreqFieldPkeEnumPke_1_pull_keeper_enabled Pull/Keeper Enabled
	RegisterSwpadctlpadpmicstbyreqFieldPkeEnumPke_1_pull_keeper_enabled RegisterSwpadctlpadpmicstbyreqFieldPkeEnumType = true

	RegisterSwpadctlpadpmicstbyreqFieldPkeShift = 12
	RegisterSwpadctlpadpmicstbyreqFieldPkeMask  = 0x1000
)

// GetPke Pull / Keep Enable Field
func (r *RegisterSwpadctlpadpmicstbyreqType) GetPke() RegisterSwpadctlpadpmicstbyreqFieldPkeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadpmicstbyreqFieldPkeMask) != 0
}

// SetPke Pull / Keep Enable Field
func (r *RegisterSwpadctlpadpmicstbyreqType) SetPke(value RegisterSwpadctlpadpmicstbyreqFieldPkeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwpadctlpadpmicstbyreqFieldPkeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadpmicstbyreqFieldPkeMask)
	}
}

type RegisterSwpadctlpadpmicstbyreqFieldPueEnumType bool

const (
	// RegisterSwpadctlpadpmicstbyreqFieldPueEnumPue_0_keeper Keeper
	RegisterSwpadctlpadpmicstbyreqFieldPueEnumPue_0_keeper RegisterSwpadctlpadpmicstbyreqFieldPueEnumType = false

	// RegisterSwpadctlpadpmicstbyreqFieldPueEnumPue_1_pull Pull
	RegisterSwpadctlpadpmicstbyreqFieldPueEnumPue_1_pull RegisterSwpadctlpadpmicstbyreqFieldPueEnumType = true

	RegisterSwpadctlpadpmicstbyreqFieldPueShift = 13
	RegisterSwpadctlpadpmicstbyreqFieldPueMask  = 0x2000
)

// GetPue Pull / Keep Select Field
func (r *RegisterSwpadctlpadpmicstbyreqType) GetPue() RegisterSwpadctlpadpmicstbyreqFieldPueEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadpmicstbyreqFieldPueMask) != 0
}

// SetPue Pull / Keep Select Field
func (r *RegisterSwpadctlpadpmicstbyreqType) SetPue(value RegisterSwpadctlpadpmicstbyreqFieldPueEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwpadctlpadpmicstbyreqFieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadpmicstbyreqFieldPueMask)
	}
}

type RegisterSwpadctlpadpmicstbyreqFieldPusEnumType uint8

const (
	// RegisterSwpadctlpadpmicstbyreqFieldPusEnumPus_0_100k_ohm_pull_down 100K Ohm Pull Down
	RegisterSwpadctlpadpmicstbyreqFieldPusEnumPus_0_100k_ohm_pull_down RegisterSwpadctlpadpmicstbyreqFieldPusEnumType = 0x0

	// RegisterSwpadctlpadpmicstbyreqFieldPusEnumPus_1_47k_ohm_pull_up 47K Ohm Pull Up
	RegisterSwpadctlpadpmicstbyreqFieldPusEnumPus_1_47k_ohm_pull_up RegisterSwpadctlpadpmicstbyreqFieldPusEnumType = 0x1

	// RegisterSwpadctlpadpmicstbyreqFieldPusEnumPus_2_100k_ohm_pull_up 100K Ohm Pull Up
	RegisterSwpadctlpadpmicstbyreqFieldPusEnumPus_2_100k_ohm_pull_up RegisterSwpadctlpadpmicstbyreqFieldPusEnumType = 0x2

	// RegisterSwpadctlpadpmicstbyreqFieldPusEnumPus_3_22k_ohm_pull_up 22K Ohm Pull Up
	RegisterSwpadctlpadpmicstbyreqFieldPusEnumPus_3_22k_ohm_pull_up RegisterSwpadctlpadpmicstbyreqFieldPusEnumType = 0x3

	RegisterSwpadctlpadpmicstbyreqFieldPusShift = 14
	RegisterSwpadctlpadpmicstbyreqFieldPusMask  = 0xc000
)

// GetPus Pull Up / Down Config. Field
func (r *RegisterSwpadctlpadpmicstbyreqType) GetPus() RegisterSwpadctlpadpmicstbyreqFieldPusEnumType {
	return RegisterSwpadctlpadpmicstbyreqFieldPusEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadpmicstbyreqFieldPusMask) >> RegisterSwpadctlpadpmicstbyreqFieldPusShift)
}

// SetPus Pull Up / Down Config. Field
func (r *RegisterSwpadctlpadpmicstbyreqType) SetPus(value RegisterSwpadctlpadpmicstbyreqFieldPusEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadpmicstbyreqFieldPusMask)|(uint32(value)<<RegisterSwpadctlpadpmicstbyreqFieldPusShift))
}

type RegisterSwpadctlpadpmicstbyreqFieldHysEnumType bool

const (
	// RegisterSwpadctlpadpmicstbyreqFieldHysEnumHys_0_hysteresis_disabled Hysteresis Disabled
	RegisterSwpadctlpadpmicstbyreqFieldHysEnumHys_0_hysteresis_disabled RegisterSwpadctlpadpmicstbyreqFieldHysEnumType = false

	// RegisterSwpadctlpadpmicstbyreqFieldHysEnumHys_1_hysteresis_enabled Hysteresis Enabled
	RegisterSwpadctlpadpmicstbyreqFieldHysEnumHys_1_hysteresis_enabled RegisterSwpadctlpadpmicstbyreqFieldHysEnumType = true

	RegisterSwpadctlpadpmicstbyreqFieldHysShift = 16
	RegisterSwpadctlpadpmicstbyreqFieldHysMask  = 0x10000
)

// GetHys Hyst. Enable Field
func (r *RegisterSwpadctlpadpmicstbyreqType) GetHys() RegisterSwpadctlpadpmicstbyreqFieldHysEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwpadctlpadpmicstbyreqFieldHysMask) != 0
}

// SetHys Hyst. Enable Field
func (r *RegisterSwpadctlpadpmicstbyreqType) SetHys(value RegisterSwpadctlpadpmicstbyreqFieldHysEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwpadctlpadpmicstbyreqFieldHysMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwpadctlpadpmicstbyreqFieldHysMask)
	}
}
