//go:build riscv && rv32 && rv32imc && esp32c3

package assist_debug

import (
	"unsafe"
	"volatile"
)

var (
	AssistDebug = (*_assistDebug)(unsafe.Pointer(uintptr(0x600ce000)))
)

type _assistDebug struct {
	Core0montrena                    RegisterCore0montrenaType
	Core0intrraw                     RegisterCore0intrrawType
	Core0intrena                     RegisterCore0intrenaType
	Core0intrclr                     RegisterCore0intrclrType
	Core0areadram00min               RegisterCore0areadram00minType
	Core0areadram00max               RegisterCore0areadram00maxType
	Core0areadram01min               RegisterCore0areadram01minType
	Core0areadram01max               RegisterCore0areadram01maxType
	Core0areapif0min                 RegisterCore0areapif0minType
	Core0areapif0max                 RegisterCore0areapif0maxType
	Core0areapif1min                 RegisterCore0areapif1minType
	Core0areapif1max                 RegisterCore0areapif1maxType
	Core0areapc                      RegisterCore0areapcType
	Core0areasp                      RegisterCore0areaspType
	Core0spmin                       RegisterCore0spminType
	Core0spmax                       RegisterCore0spmaxType
	Core0sppc                        RegisterCore0sppcType
	Core0rcden                       RegisterCore0rcdenType
	Core0rcdpdebugpc                 RegisterCore0rcdpdebugpcType
	Core0rcdpdebugsp                 RegisterCore0rcdpdebugspType
	Core0iram0exceptionmonitor0      RegisterCore0iram0exceptionmonitor0Type
	Core0iram0exceptionmonitor1      RegisterCore0iram0exceptionmonitor1Type
	Core0dram0exceptionmonitor0      RegisterCore0dram0exceptionmonitor0Type
	Core0dram0exceptionmonitor1      RegisterCore0dram0exceptionmonitor1Type
	Core0dram0exceptionmonitor2      RegisterCore0dram0exceptionmonitor2Type
	Core0dram0exceptionmonitor3      RegisterCore0dram0exceptionmonitor3Type
	Corexiram0dram0exceptionmonitor0 RegisterCorexiram0dram0exceptionmonitor0Type
	Corexiram0dram0exceptionmonitor1 RegisterCorexiram0dram0exceptionmonitor1Type
	Logsetting                       RegisterLogsettingType
	Logdata0                         RegisterLogdata0Type
	Logdatamask                      RegisterLogdatamaskType
	Logmin                           RegisterLogminType
	Logmax                           RegisterLogmaxType
	Logmemstart                      RegisterLogmemstartType
	Logmemend                        RegisterLogmemendType
	Logmemwritingaddr                RegisterLogmemwritingaddrType
	Logmemfullflag                   RegisterLogmemfullflagType
	C0re0lastpcbeforeexception       RegisterC0re0lastpcbeforeexceptionType
	C0re0debugmode                   RegisterC0re0debugmodeType
	_                                [352]byte
	Date                             RegisterDateType
}

// RegisterCore0montrenaType ASSIST_DEBUG_C0RE_0_MONTR_ENA_REG
type RegisterCore0montrenaType uint32

func (r *RegisterCore0montrenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0montrenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0montrenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0montrenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0montrenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0montrenaFieldCore0areadram00rdenaShift = 0
	RegisterCore0montrenaFieldCore0areadram00rdenaMask  = 0x1
)

// GetCore0areadram00rdena reg_core_0_area_dram0_0_rd_ena
func (r *RegisterCore0montrenaType) GetCore0areadram00rdena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0montrenaFieldCore0areadram00rdenaMask) != 0
}

// SetCore0areadram00rdena reg_core_0_area_dram0_0_rd_ena
func (r *RegisterCore0montrenaType) SetCore0areadram00rdena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0montrenaFieldCore0areadram00rdenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0montrenaFieldCore0areadram00rdenaMask)
	}
}

const (
	RegisterCore0montrenaFieldCore0areadram00wrenaShift = 1
	RegisterCore0montrenaFieldCore0areadram00wrenaMask  = 0x2
)

// GetCore0areadram00wrena reg_core_0_area_dram0_0_wr_ena
func (r *RegisterCore0montrenaType) GetCore0areadram00wrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0montrenaFieldCore0areadram00wrenaMask) != 0
}

// SetCore0areadram00wrena reg_core_0_area_dram0_0_wr_ena
func (r *RegisterCore0montrenaType) SetCore0areadram00wrena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0montrenaFieldCore0areadram00wrenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0montrenaFieldCore0areadram00wrenaMask)
	}
}

const (
	RegisterCore0montrenaFieldCore0areadram01rdenaShift = 2
	RegisterCore0montrenaFieldCore0areadram01rdenaMask  = 0x4
)

// GetCore0areadram01rdena reg_core_0_area_dram0_1_rd_ena
func (r *RegisterCore0montrenaType) GetCore0areadram01rdena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0montrenaFieldCore0areadram01rdenaMask) != 0
}

// SetCore0areadram01rdena reg_core_0_area_dram0_1_rd_ena
func (r *RegisterCore0montrenaType) SetCore0areadram01rdena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0montrenaFieldCore0areadram01rdenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0montrenaFieldCore0areadram01rdenaMask)
	}
}

const (
	RegisterCore0montrenaFieldCore0areadram01wrenaShift = 3
	RegisterCore0montrenaFieldCore0areadram01wrenaMask  = 0x8
)

// GetCore0areadram01wrena reg_core_0_area_dram0_1_wr_ena
func (r *RegisterCore0montrenaType) GetCore0areadram01wrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0montrenaFieldCore0areadram01wrenaMask) != 0
}

// SetCore0areadram01wrena reg_core_0_area_dram0_1_wr_ena
func (r *RegisterCore0montrenaType) SetCore0areadram01wrena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0montrenaFieldCore0areadram01wrenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0montrenaFieldCore0areadram01wrenaMask)
	}
}

const (
	RegisterCore0montrenaFieldCore0areapif0rdenaShift = 4
	RegisterCore0montrenaFieldCore0areapif0rdenaMask  = 0x10
)

// GetCore0areapif0rdena reg_core_0_area_pif_0_rd_ena
func (r *RegisterCore0montrenaType) GetCore0areapif0rdena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0montrenaFieldCore0areapif0rdenaMask) != 0
}

// SetCore0areapif0rdena reg_core_0_area_pif_0_rd_ena
func (r *RegisterCore0montrenaType) SetCore0areapif0rdena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0montrenaFieldCore0areapif0rdenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0montrenaFieldCore0areapif0rdenaMask)
	}
}

const (
	RegisterCore0montrenaFieldCore0areapif0wrenaShift = 5
	RegisterCore0montrenaFieldCore0areapif0wrenaMask  = 0x20
)

// GetCore0areapif0wrena reg_core_0_area_pif_0_wr_ena
func (r *RegisterCore0montrenaType) GetCore0areapif0wrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0montrenaFieldCore0areapif0wrenaMask) != 0
}

// SetCore0areapif0wrena reg_core_0_area_pif_0_wr_ena
func (r *RegisterCore0montrenaType) SetCore0areapif0wrena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0montrenaFieldCore0areapif0wrenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0montrenaFieldCore0areapif0wrenaMask)
	}
}

const (
	RegisterCore0montrenaFieldCore0areapif1rdenaShift = 6
	RegisterCore0montrenaFieldCore0areapif1rdenaMask  = 0x40
)

// GetCore0areapif1rdena reg_core_0_area_pif_1_rd_ena
func (r *RegisterCore0montrenaType) GetCore0areapif1rdena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0montrenaFieldCore0areapif1rdenaMask) != 0
}

// SetCore0areapif1rdena reg_core_0_area_pif_1_rd_ena
func (r *RegisterCore0montrenaType) SetCore0areapif1rdena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0montrenaFieldCore0areapif1rdenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0montrenaFieldCore0areapif1rdenaMask)
	}
}

const (
	RegisterCore0montrenaFieldCore0areapif1wrenaShift = 7
	RegisterCore0montrenaFieldCore0areapif1wrenaMask  = 0x80
)

// GetCore0areapif1wrena reg_core_0_area_pif_1_wr_ena
func (r *RegisterCore0montrenaType) GetCore0areapif1wrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0montrenaFieldCore0areapif1wrenaMask) != 0
}

// SetCore0areapif1wrena reg_core_0_area_pif_1_wr_ena
func (r *RegisterCore0montrenaType) SetCore0areapif1wrena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0montrenaFieldCore0areapif1wrenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0montrenaFieldCore0areapif1wrenaMask)
	}
}

const (
	RegisterCore0montrenaFieldCore0spspillminenaShift = 8
	RegisterCore0montrenaFieldCore0spspillminenaMask  = 0x100
)

// GetCore0spspillminena reg_core_0_sp_spill_min_ena
func (r *RegisterCore0montrenaType) GetCore0spspillminena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0montrenaFieldCore0spspillminenaMask) != 0
}

// SetCore0spspillminena reg_core_0_sp_spill_min_ena
func (r *RegisterCore0montrenaType) SetCore0spspillminena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0montrenaFieldCore0spspillminenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0montrenaFieldCore0spspillminenaMask)
	}
}

const (
	RegisterCore0montrenaFieldCore0spspillmaxenaShift = 9
	RegisterCore0montrenaFieldCore0spspillmaxenaMask  = 0x200
)

// GetCore0spspillmaxena reg_core_0_sp_spill_max_ena
func (r *RegisterCore0montrenaType) GetCore0spspillmaxena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0montrenaFieldCore0spspillmaxenaMask) != 0
}

// SetCore0spspillmaxena reg_core_0_sp_spill_max_ena
func (r *RegisterCore0montrenaType) SetCore0spspillmaxena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0montrenaFieldCore0spspillmaxenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0montrenaFieldCore0spspillmaxenaMask)
	}
}

const (
	RegisterCore0montrenaFieldCore0iram0exceptionmonitorenaShift = 10
	RegisterCore0montrenaFieldCore0iram0exceptionmonitorenaMask  = 0x400
)

// GetCore0iram0exceptionmonitorena reg_core_0_iram0_exception_monitor_ena
func (r *RegisterCore0montrenaType) GetCore0iram0exceptionmonitorena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0montrenaFieldCore0iram0exceptionmonitorenaMask) != 0
}

// SetCore0iram0exceptionmonitorena reg_core_0_iram0_exception_monitor_ena
func (r *RegisterCore0montrenaType) SetCore0iram0exceptionmonitorena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0montrenaFieldCore0iram0exceptionmonitorenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0montrenaFieldCore0iram0exceptionmonitorenaMask)
	}
}

const (
	RegisterCore0montrenaFieldCore0dram0exceptionmonitorenaShift = 11
	RegisterCore0montrenaFieldCore0dram0exceptionmonitorenaMask  = 0x800
)

// GetCore0dram0exceptionmonitorena reg_core_0_dram0_exception_monitor_ena
func (r *RegisterCore0montrenaType) GetCore0dram0exceptionmonitorena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0montrenaFieldCore0dram0exceptionmonitorenaMask) != 0
}

// SetCore0dram0exceptionmonitorena reg_core_0_dram0_exception_monitor_ena
func (r *RegisterCore0montrenaType) SetCore0dram0exceptionmonitorena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0montrenaFieldCore0dram0exceptionmonitorenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0montrenaFieldCore0dram0exceptionmonitorenaMask)
	}
}

// RegisterCore0intrrawType ASSIST_DEBUG_CORE_0_INTR_RAW_REG
type RegisterCore0intrrawType uint32

func (r *RegisterCore0intrrawType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0intrrawType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0intrrawType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0intrrawType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0intrrawType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0intrrawFieldCore0areadram00rdrawShift = 0
	RegisterCore0intrrawFieldCore0areadram00rdrawMask  = 0x1
)

// GetCore0areadram00rdraw reg_core_0_area_dram0_0_rd_raw
func (r *RegisterCore0intrrawType) GetCore0areadram00rdraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrrawFieldCore0areadram00rdrawMask) != 0
}

const (
	RegisterCore0intrrawFieldCore0areadram00wrrawShift = 1
	RegisterCore0intrrawFieldCore0areadram00wrrawMask  = 0x2
)

// GetCore0areadram00wrraw reg_core_0_area_dram0_0_wr_raw
func (r *RegisterCore0intrrawType) GetCore0areadram00wrraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrrawFieldCore0areadram00wrrawMask) != 0
}

const (
	RegisterCore0intrrawFieldCore0areadram01rdrawShift = 2
	RegisterCore0intrrawFieldCore0areadram01rdrawMask  = 0x4
)

// GetCore0areadram01rdraw reg_core_0_area_dram0_1_rd_raw
func (r *RegisterCore0intrrawType) GetCore0areadram01rdraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrrawFieldCore0areadram01rdrawMask) != 0
}

const (
	RegisterCore0intrrawFieldCore0areadram01wrrawShift = 3
	RegisterCore0intrrawFieldCore0areadram01wrrawMask  = 0x8
)

// GetCore0areadram01wrraw reg_core_0_area_dram0_1_wr_raw
func (r *RegisterCore0intrrawType) GetCore0areadram01wrraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrrawFieldCore0areadram01wrrawMask) != 0
}

const (
	RegisterCore0intrrawFieldCore0areapif0rdrawShift = 4
	RegisterCore0intrrawFieldCore0areapif0rdrawMask  = 0x10
)

// GetCore0areapif0rdraw reg_core_0_area_pif_0_rd_raw
func (r *RegisterCore0intrrawType) GetCore0areapif0rdraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrrawFieldCore0areapif0rdrawMask) != 0
}

const (
	RegisterCore0intrrawFieldCore0areapif0wrrawShift = 5
	RegisterCore0intrrawFieldCore0areapif0wrrawMask  = 0x20
)

// GetCore0areapif0wrraw reg_core_0_area_pif_0_wr_raw
func (r *RegisterCore0intrrawType) GetCore0areapif0wrraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrrawFieldCore0areapif0wrrawMask) != 0
}

const (
	RegisterCore0intrrawFieldCore0areapif1rdrawShift = 6
	RegisterCore0intrrawFieldCore0areapif1rdrawMask  = 0x40
)

// GetCore0areapif1rdraw reg_core_0_area_pif_1_rd_raw
func (r *RegisterCore0intrrawType) GetCore0areapif1rdraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrrawFieldCore0areapif1rdrawMask) != 0
}

const (
	RegisterCore0intrrawFieldCore0areapif1wrrawShift = 7
	RegisterCore0intrrawFieldCore0areapif1wrrawMask  = 0x80
)

// GetCore0areapif1wrraw reg_core_0_area_pif_1_wr_raw
func (r *RegisterCore0intrrawType) GetCore0areapif1wrraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrrawFieldCore0areapif1wrrawMask) != 0
}

const (
	RegisterCore0intrrawFieldCore0spspillminrawShift = 8
	RegisterCore0intrrawFieldCore0spspillminrawMask  = 0x100
)

// GetCore0spspillminraw reg_core_0_sp_spill_min_raw
func (r *RegisterCore0intrrawType) GetCore0spspillminraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrrawFieldCore0spspillminrawMask) != 0
}

const (
	RegisterCore0intrrawFieldCore0spspillmaxrawShift = 9
	RegisterCore0intrrawFieldCore0spspillmaxrawMask  = 0x200
)

// GetCore0spspillmaxraw reg_core_0_sp_spill_max_raw
func (r *RegisterCore0intrrawType) GetCore0spspillmaxraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrrawFieldCore0spspillmaxrawMask) != 0
}

const (
	RegisterCore0intrrawFieldCore0iram0exceptionmonitorrawShift = 10
	RegisterCore0intrrawFieldCore0iram0exceptionmonitorrawMask  = 0x400
)

// GetCore0iram0exceptionmonitorraw reg_core_0_iram0_exception_monitor_raw
func (r *RegisterCore0intrrawType) GetCore0iram0exceptionmonitorraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrrawFieldCore0iram0exceptionmonitorrawMask) != 0
}

const (
	RegisterCore0intrrawFieldCore0dram0exceptionmonitorrawShift = 11
	RegisterCore0intrrawFieldCore0dram0exceptionmonitorrawMask  = 0x800
)

// GetCore0dram0exceptionmonitorraw reg_core_0_dram0_exception_monitor_raw
func (r *RegisterCore0intrrawType) GetCore0dram0exceptionmonitorraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrrawFieldCore0dram0exceptionmonitorrawMask) != 0
}

// RegisterCore0intrenaType ASSIST_DEBUG_CORE_0_INTR_ENA_REG
type RegisterCore0intrenaType uint32

func (r *RegisterCore0intrenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0intrenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0intrenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0intrenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0intrenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0intrenaFieldCore0areadram00rdintrenaShift = 0
	RegisterCore0intrenaFieldCore0areadram00rdintrenaMask  = 0x1
)

// GetCore0areadram00rdintrena reg_core_0_area_dram0_0_rd_intr_ena
func (r *RegisterCore0intrenaType) GetCore0areadram00rdintrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrenaFieldCore0areadram00rdintrenaMask) != 0
}

// SetCore0areadram00rdintrena reg_core_0_area_dram0_0_rd_intr_ena
func (r *RegisterCore0intrenaType) SetCore0areadram00rdintrena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0intrenaFieldCore0areadram00rdintrenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0intrenaFieldCore0areadram00rdintrenaMask)
	}
}

const (
	RegisterCore0intrenaFieldCore0areadram00wrintrenaShift = 1
	RegisterCore0intrenaFieldCore0areadram00wrintrenaMask  = 0x2
)

// GetCore0areadram00wrintrena reg_core_0_area_dram0_0_wr_intr_ena
func (r *RegisterCore0intrenaType) GetCore0areadram00wrintrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrenaFieldCore0areadram00wrintrenaMask) != 0
}

// SetCore0areadram00wrintrena reg_core_0_area_dram0_0_wr_intr_ena
func (r *RegisterCore0intrenaType) SetCore0areadram00wrintrena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0intrenaFieldCore0areadram00wrintrenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0intrenaFieldCore0areadram00wrintrenaMask)
	}
}

const (
	RegisterCore0intrenaFieldCore0areadram01rdintrenaShift = 2
	RegisterCore0intrenaFieldCore0areadram01rdintrenaMask  = 0x4
)

// GetCore0areadram01rdintrena reg_core_0_area_dram0_1_rd_intr_ena
func (r *RegisterCore0intrenaType) GetCore0areadram01rdintrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrenaFieldCore0areadram01rdintrenaMask) != 0
}

// SetCore0areadram01rdintrena reg_core_0_area_dram0_1_rd_intr_ena
func (r *RegisterCore0intrenaType) SetCore0areadram01rdintrena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0intrenaFieldCore0areadram01rdintrenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0intrenaFieldCore0areadram01rdintrenaMask)
	}
}

const (
	RegisterCore0intrenaFieldCore0areadram01wrintrenaShift = 3
	RegisterCore0intrenaFieldCore0areadram01wrintrenaMask  = 0x8
)

// GetCore0areadram01wrintrena reg_core_0_area_dram0_1_wr_intr_ena
func (r *RegisterCore0intrenaType) GetCore0areadram01wrintrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrenaFieldCore0areadram01wrintrenaMask) != 0
}

// SetCore0areadram01wrintrena reg_core_0_area_dram0_1_wr_intr_ena
func (r *RegisterCore0intrenaType) SetCore0areadram01wrintrena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0intrenaFieldCore0areadram01wrintrenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0intrenaFieldCore0areadram01wrintrenaMask)
	}
}

const (
	RegisterCore0intrenaFieldCore0areapif0rdintrenaShift = 4
	RegisterCore0intrenaFieldCore0areapif0rdintrenaMask  = 0x10
)

// GetCore0areapif0rdintrena reg_core_0_area_pif_0_rd_intr_ena
func (r *RegisterCore0intrenaType) GetCore0areapif0rdintrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrenaFieldCore0areapif0rdintrenaMask) != 0
}

// SetCore0areapif0rdintrena reg_core_0_area_pif_0_rd_intr_ena
func (r *RegisterCore0intrenaType) SetCore0areapif0rdintrena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0intrenaFieldCore0areapif0rdintrenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0intrenaFieldCore0areapif0rdintrenaMask)
	}
}

const (
	RegisterCore0intrenaFieldCore0areapif0wrintrenaShift = 5
	RegisterCore0intrenaFieldCore0areapif0wrintrenaMask  = 0x20
)

// GetCore0areapif0wrintrena reg_core_0_area_pif_0_wr_intr_ena
func (r *RegisterCore0intrenaType) GetCore0areapif0wrintrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrenaFieldCore0areapif0wrintrenaMask) != 0
}

// SetCore0areapif0wrintrena reg_core_0_area_pif_0_wr_intr_ena
func (r *RegisterCore0intrenaType) SetCore0areapif0wrintrena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0intrenaFieldCore0areapif0wrintrenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0intrenaFieldCore0areapif0wrintrenaMask)
	}
}

const (
	RegisterCore0intrenaFieldCore0areapif1rdintrenaShift = 6
	RegisterCore0intrenaFieldCore0areapif1rdintrenaMask  = 0x40
)

// GetCore0areapif1rdintrena reg_core_0_area_pif_1_rd_intr_ena
func (r *RegisterCore0intrenaType) GetCore0areapif1rdintrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrenaFieldCore0areapif1rdintrenaMask) != 0
}

// SetCore0areapif1rdintrena reg_core_0_area_pif_1_rd_intr_ena
func (r *RegisterCore0intrenaType) SetCore0areapif1rdintrena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0intrenaFieldCore0areapif1rdintrenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0intrenaFieldCore0areapif1rdintrenaMask)
	}
}

const (
	RegisterCore0intrenaFieldCore0areapif1wrintrenaShift = 7
	RegisterCore0intrenaFieldCore0areapif1wrintrenaMask  = 0x80
)

// GetCore0areapif1wrintrena reg_core_0_area_pif_1_wr_intr_ena
func (r *RegisterCore0intrenaType) GetCore0areapif1wrintrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrenaFieldCore0areapif1wrintrenaMask) != 0
}

// SetCore0areapif1wrintrena reg_core_0_area_pif_1_wr_intr_ena
func (r *RegisterCore0intrenaType) SetCore0areapif1wrintrena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0intrenaFieldCore0areapif1wrintrenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0intrenaFieldCore0areapif1wrintrenaMask)
	}
}

const (
	RegisterCore0intrenaFieldCore0spspillminintrenaShift = 8
	RegisterCore0intrenaFieldCore0spspillminintrenaMask  = 0x100
)

// GetCore0spspillminintrena reg_core_0_sp_spill_min_intr_ena
func (r *RegisterCore0intrenaType) GetCore0spspillminintrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrenaFieldCore0spspillminintrenaMask) != 0
}

// SetCore0spspillminintrena reg_core_0_sp_spill_min_intr_ena
func (r *RegisterCore0intrenaType) SetCore0spspillminintrena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0intrenaFieldCore0spspillminintrenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0intrenaFieldCore0spspillminintrenaMask)
	}
}

const (
	RegisterCore0intrenaFieldCore0spspillmaxintrenaShift = 9
	RegisterCore0intrenaFieldCore0spspillmaxintrenaMask  = 0x200
)

// GetCore0spspillmaxintrena reg_core_0_sp_spill_max_intr_ena
func (r *RegisterCore0intrenaType) GetCore0spspillmaxintrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrenaFieldCore0spspillmaxintrenaMask) != 0
}

// SetCore0spspillmaxintrena reg_core_0_sp_spill_max_intr_ena
func (r *RegisterCore0intrenaType) SetCore0spspillmaxintrena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0intrenaFieldCore0spspillmaxintrenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0intrenaFieldCore0spspillmaxintrenaMask)
	}
}

const (
	RegisterCore0intrenaFieldCore0iram0exceptionmonitorrlsShift = 10
	RegisterCore0intrenaFieldCore0iram0exceptionmonitorrlsMask  = 0x400
)

// GetCore0iram0exceptionmonitorrls reg_core_0_iram0_exception_monitor_ena
func (r *RegisterCore0intrenaType) GetCore0iram0exceptionmonitorrls() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrenaFieldCore0iram0exceptionmonitorrlsMask) != 0
}

// SetCore0iram0exceptionmonitorrls reg_core_0_iram0_exception_monitor_ena
func (r *RegisterCore0intrenaType) SetCore0iram0exceptionmonitorrls(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0intrenaFieldCore0iram0exceptionmonitorrlsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0intrenaFieldCore0iram0exceptionmonitorrlsMask)
	}
}

const (
	RegisterCore0intrenaFieldCore0dram0exceptionmonitorrlsShift = 11
	RegisterCore0intrenaFieldCore0dram0exceptionmonitorrlsMask  = 0x800
)

// GetCore0dram0exceptionmonitorrls reg_core_0_dram0_exception_monitor_ena
func (r *RegisterCore0intrenaType) GetCore0dram0exceptionmonitorrls() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrenaFieldCore0dram0exceptionmonitorrlsMask) != 0
}

// SetCore0dram0exceptionmonitorrls reg_core_0_dram0_exception_monitor_ena
func (r *RegisterCore0intrenaType) SetCore0dram0exceptionmonitorrls(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0intrenaFieldCore0dram0exceptionmonitorrlsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0intrenaFieldCore0dram0exceptionmonitorrlsMask)
	}
}

// RegisterCore0intrclrType ASSIST_DEBUG_CORE_0_INTR_CLR_REG
type RegisterCore0intrclrType uint32

func (r *RegisterCore0intrclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0intrclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0intrclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0intrclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0intrclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0intrclrFieldCore0areadram00rdclrShift = 0
	RegisterCore0intrclrFieldCore0areadram00rdclrMask  = 0x1
)

// GetCore0areadram00rdclr reg_core_0_area_dram0_0_rd_clr
func (r *RegisterCore0intrclrType) GetCore0areadram00rdclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrclrFieldCore0areadram00rdclrMask) != 0
}

// SetCore0areadram00rdclr reg_core_0_area_dram0_0_rd_clr
func (r *RegisterCore0intrclrType) SetCore0areadram00rdclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0intrclrFieldCore0areadram00rdclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0intrclrFieldCore0areadram00rdclrMask)
	}
}

const (
	RegisterCore0intrclrFieldCore0areadram00wrclrShift = 1
	RegisterCore0intrclrFieldCore0areadram00wrclrMask  = 0x2
)

// GetCore0areadram00wrclr reg_core_0_area_dram0_0_wr_clr
func (r *RegisterCore0intrclrType) GetCore0areadram00wrclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrclrFieldCore0areadram00wrclrMask) != 0
}

// SetCore0areadram00wrclr reg_core_0_area_dram0_0_wr_clr
func (r *RegisterCore0intrclrType) SetCore0areadram00wrclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0intrclrFieldCore0areadram00wrclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0intrclrFieldCore0areadram00wrclrMask)
	}
}

const (
	RegisterCore0intrclrFieldCore0areadram01rdclrShift = 2
	RegisterCore0intrclrFieldCore0areadram01rdclrMask  = 0x4
)

// GetCore0areadram01rdclr reg_core_0_area_dram0_1_rd_clr
func (r *RegisterCore0intrclrType) GetCore0areadram01rdclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrclrFieldCore0areadram01rdclrMask) != 0
}

// SetCore0areadram01rdclr reg_core_0_area_dram0_1_rd_clr
func (r *RegisterCore0intrclrType) SetCore0areadram01rdclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0intrclrFieldCore0areadram01rdclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0intrclrFieldCore0areadram01rdclrMask)
	}
}

const (
	RegisterCore0intrclrFieldCore0areadram01wrclrShift = 3
	RegisterCore0intrclrFieldCore0areadram01wrclrMask  = 0x8
)

// GetCore0areadram01wrclr reg_core_0_area_dram0_1_wr_clr
func (r *RegisterCore0intrclrType) GetCore0areadram01wrclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrclrFieldCore0areadram01wrclrMask) != 0
}

// SetCore0areadram01wrclr reg_core_0_area_dram0_1_wr_clr
func (r *RegisterCore0intrclrType) SetCore0areadram01wrclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0intrclrFieldCore0areadram01wrclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0intrclrFieldCore0areadram01wrclrMask)
	}
}

const (
	RegisterCore0intrclrFieldCore0areapif0rdclrShift = 4
	RegisterCore0intrclrFieldCore0areapif0rdclrMask  = 0x10
)

// GetCore0areapif0rdclr reg_core_0_area_pif_0_rd_clr
func (r *RegisterCore0intrclrType) GetCore0areapif0rdclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrclrFieldCore0areapif0rdclrMask) != 0
}

// SetCore0areapif0rdclr reg_core_0_area_pif_0_rd_clr
func (r *RegisterCore0intrclrType) SetCore0areapif0rdclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0intrclrFieldCore0areapif0rdclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0intrclrFieldCore0areapif0rdclrMask)
	}
}

const (
	RegisterCore0intrclrFieldCore0areapif0wrclrShift = 5
	RegisterCore0intrclrFieldCore0areapif0wrclrMask  = 0x20
)

// GetCore0areapif0wrclr reg_core_0_area_pif_0_wr_clr
func (r *RegisterCore0intrclrType) GetCore0areapif0wrclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrclrFieldCore0areapif0wrclrMask) != 0
}

// SetCore0areapif0wrclr reg_core_0_area_pif_0_wr_clr
func (r *RegisterCore0intrclrType) SetCore0areapif0wrclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0intrclrFieldCore0areapif0wrclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0intrclrFieldCore0areapif0wrclrMask)
	}
}

const (
	RegisterCore0intrclrFieldCore0areapif1rdclrShift = 6
	RegisterCore0intrclrFieldCore0areapif1rdclrMask  = 0x40
)

// GetCore0areapif1rdclr reg_core_0_area_pif_1_rd_clr
func (r *RegisterCore0intrclrType) GetCore0areapif1rdclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrclrFieldCore0areapif1rdclrMask) != 0
}

// SetCore0areapif1rdclr reg_core_0_area_pif_1_rd_clr
func (r *RegisterCore0intrclrType) SetCore0areapif1rdclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0intrclrFieldCore0areapif1rdclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0intrclrFieldCore0areapif1rdclrMask)
	}
}

const (
	RegisterCore0intrclrFieldCore0areapif1wrclrShift = 7
	RegisterCore0intrclrFieldCore0areapif1wrclrMask  = 0x80
)

// GetCore0areapif1wrclr reg_core_0_area_pif_1_wr_clr
func (r *RegisterCore0intrclrType) GetCore0areapif1wrclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrclrFieldCore0areapif1wrclrMask) != 0
}

// SetCore0areapif1wrclr reg_core_0_area_pif_1_wr_clr
func (r *RegisterCore0intrclrType) SetCore0areapif1wrclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0intrclrFieldCore0areapif1wrclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0intrclrFieldCore0areapif1wrclrMask)
	}
}

const (
	RegisterCore0intrclrFieldCore0spspillminclrShift = 8
	RegisterCore0intrclrFieldCore0spspillminclrMask  = 0x100
)

// GetCore0spspillminclr reg_core_0_sp_spill_min_clr
func (r *RegisterCore0intrclrType) GetCore0spspillminclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrclrFieldCore0spspillminclrMask) != 0
}

// SetCore0spspillminclr reg_core_0_sp_spill_min_clr
func (r *RegisterCore0intrclrType) SetCore0spspillminclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0intrclrFieldCore0spspillminclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0intrclrFieldCore0spspillminclrMask)
	}
}

const (
	RegisterCore0intrclrFieldCore0spspillmaxclrShift = 9
	RegisterCore0intrclrFieldCore0spspillmaxclrMask  = 0x200
)

// GetCore0spspillmaxclr reg_core_0_sp_spill_max_clr
func (r *RegisterCore0intrclrType) GetCore0spspillmaxclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrclrFieldCore0spspillmaxclrMask) != 0
}

// SetCore0spspillmaxclr reg_core_0_sp_spill_max_clr
func (r *RegisterCore0intrclrType) SetCore0spspillmaxclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0intrclrFieldCore0spspillmaxclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0intrclrFieldCore0spspillmaxclrMask)
	}
}

const (
	RegisterCore0intrclrFieldCore0iram0exceptionmonitorclrShift = 10
	RegisterCore0intrclrFieldCore0iram0exceptionmonitorclrMask  = 0x400
)

// GetCore0iram0exceptionmonitorclr reg_core_0_iram0_exception_monitor_clr
func (r *RegisterCore0intrclrType) GetCore0iram0exceptionmonitorclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrclrFieldCore0iram0exceptionmonitorclrMask) != 0
}

// SetCore0iram0exceptionmonitorclr reg_core_0_iram0_exception_monitor_clr
func (r *RegisterCore0intrclrType) SetCore0iram0exceptionmonitorclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0intrclrFieldCore0iram0exceptionmonitorclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0intrclrFieldCore0iram0exceptionmonitorclrMask)
	}
}

const (
	RegisterCore0intrclrFieldCore0dram0exceptionmonitorclrShift = 11
	RegisterCore0intrclrFieldCore0dram0exceptionmonitorclrMask  = 0x800
)

// GetCore0dram0exceptionmonitorclr reg_core_0_dram0_exception_monitor_clr
func (r *RegisterCore0intrclrType) GetCore0dram0exceptionmonitorclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrclrFieldCore0dram0exceptionmonitorclrMask) != 0
}

// SetCore0dram0exceptionmonitorclr reg_core_0_dram0_exception_monitor_clr
func (r *RegisterCore0intrclrType) SetCore0dram0exceptionmonitorclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0intrclrFieldCore0dram0exceptionmonitorclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0intrclrFieldCore0dram0exceptionmonitorclrMask)
	}
}

// RegisterCore0areadram00minType ASSIST_DEBUG_CORE_0_AREA_DRAM0_0_MIN_REG
type RegisterCore0areadram00minType uint32

func (r *RegisterCore0areadram00minType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0areadram00minType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0areadram00minType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0areadram00minType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0areadram00minType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0areadram00minFieldCore0areadram00minShift = 0
	RegisterCore0areadram00minFieldCore0areadram00minMask  = 0xffffffff
)

// GetCore0areadram00min reg_core_0_area_dram0_0_min
func (r *RegisterCore0areadram00minType) GetCore0areadram00min() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0areadram00minFieldCore0areadram00minMask) >> RegisterCore0areadram00minFieldCore0areadram00minShift)
}

// SetCore0areadram00min reg_core_0_area_dram0_0_min
func (r *RegisterCore0areadram00minType) SetCore0areadram00min(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0areadram00minFieldCore0areadram00minMask)|(uint32(value)<<RegisterCore0areadram00minFieldCore0areadram00minShift))
}

// RegisterCore0areadram00maxType ASSIST_DEBUG_CORE_0_AREA_DRAM0_0_MAX_REG
type RegisterCore0areadram00maxType uint32

func (r *RegisterCore0areadram00maxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0areadram00maxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0areadram00maxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0areadram00maxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0areadram00maxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0areadram00maxFieldCore0areadram00maxShift = 0
	RegisterCore0areadram00maxFieldCore0areadram00maxMask  = 0xffffffff
)

// GetCore0areadram00max reg_core_0_area_dram0_0_max
func (r *RegisterCore0areadram00maxType) GetCore0areadram00max() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0areadram00maxFieldCore0areadram00maxMask) >> RegisterCore0areadram00maxFieldCore0areadram00maxShift)
}

// SetCore0areadram00max reg_core_0_area_dram0_0_max
func (r *RegisterCore0areadram00maxType) SetCore0areadram00max(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0areadram00maxFieldCore0areadram00maxMask)|(uint32(value)<<RegisterCore0areadram00maxFieldCore0areadram00maxShift))
}

// RegisterCore0areadram01minType ASSIST_DEBUG_CORE_0_AREA_DRAM0_1_MIN_REG
type RegisterCore0areadram01minType uint32

func (r *RegisterCore0areadram01minType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0areadram01minType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0areadram01minType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0areadram01minType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0areadram01minType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0areadram01minFieldCore0areadram01minShift = 0
	RegisterCore0areadram01minFieldCore0areadram01minMask  = 0xffffffff
)

// GetCore0areadram01min reg_core_0_area_dram0_1_min
func (r *RegisterCore0areadram01minType) GetCore0areadram01min() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0areadram01minFieldCore0areadram01minMask) >> RegisterCore0areadram01minFieldCore0areadram01minShift)
}

// SetCore0areadram01min reg_core_0_area_dram0_1_min
func (r *RegisterCore0areadram01minType) SetCore0areadram01min(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0areadram01minFieldCore0areadram01minMask)|(uint32(value)<<RegisterCore0areadram01minFieldCore0areadram01minShift))
}

// RegisterCore0areadram01maxType ASSIST_DEBUG_CORE_0_AREA_DRAM0_1_MAX_REG
type RegisterCore0areadram01maxType uint32

func (r *RegisterCore0areadram01maxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0areadram01maxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0areadram01maxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0areadram01maxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0areadram01maxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0areadram01maxFieldCore0areadram01maxShift = 0
	RegisterCore0areadram01maxFieldCore0areadram01maxMask  = 0xffffffff
)

// GetCore0areadram01max reg_core_0_area_dram0_1_max
func (r *RegisterCore0areadram01maxType) GetCore0areadram01max() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0areadram01maxFieldCore0areadram01maxMask) >> RegisterCore0areadram01maxFieldCore0areadram01maxShift)
}

// SetCore0areadram01max reg_core_0_area_dram0_1_max
func (r *RegisterCore0areadram01maxType) SetCore0areadram01max(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0areadram01maxFieldCore0areadram01maxMask)|(uint32(value)<<RegisterCore0areadram01maxFieldCore0areadram01maxShift))
}

// RegisterCore0areapif0minType ASSIST_DEBUG_CORE_0_AREA_PIF_0_MIN_REG
type RegisterCore0areapif0minType uint32

func (r *RegisterCore0areapif0minType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0areapif0minType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0areapif0minType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0areapif0minType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0areapif0minType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0areapif0minFieldCore0areapif0minShift = 0
	RegisterCore0areapif0minFieldCore0areapif0minMask  = 0xffffffff
)

// GetCore0areapif0min reg_core_0_area_pif_0_min
func (r *RegisterCore0areapif0minType) GetCore0areapif0min() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0areapif0minFieldCore0areapif0minMask) >> RegisterCore0areapif0minFieldCore0areapif0minShift)
}

// SetCore0areapif0min reg_core_0_area_pif_0_min
func (r *RegisterCore0areapif0minType) SetCore0areapif0min(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0areapif0minFieldCore0areapif0minMask)|(uint32(value)<<RegisterCore0areapif0minFieldCore0areapif0minShift))
}

// RegisterCore0areapif0maxType ASSIST_DEBUG_CORE_0_AREA_PIF_0_MAX_REG
type RegisterCore0areapif0maxType uint32

func (r *RegisterCore0areapif0maxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0areapif0maxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0areapif0maxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0areapif0maxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0areapif0maxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0areapif0maxFieldCore0areapif0maxShift = 0
	RegisterCore0areapif0maxFieldCore0areapif0maxMask  = 0xffffffff
)

// GetCore0areapif0max reg_core_0_area_pif_0_max
func (r *RegisterCore0areapif0maxType) GetCore0areapif0max() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0areapif0maxFieldCore0areapif0maxMask) >> RegisterCore0areapif0maxFieldCore0areapif0maxShift)
}

// SetCore0areapif0max reg_core_0_area_pif_0_max
func (r *RegisterCore0areapif0maxType) SetCore0areapif0max(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0areapif0maxFieldCore0areapif0maxMask)|(uint32(value)<<RegisterCore0areapif0maxFieldCore0areapif0maxShift))
}

// RegisterCore0areapif1minType ASSIST_DEBUG_CORE_0_AREA_PIF_1_MIN_REG
type RegisterCore0areapif1minType uint32

func (r *RegisterCore0areapif1minType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0areapif1minType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0areapif1minType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0areapif1minType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0areapif1minType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0areapif1minFieldCore0areapif1minShift = 0
	RegisterCore0areapif1minFieldCore0areapif1minMask  = 0xffffffff
)

// GetCore0areapif1min reg_core_0_area_pif_1_min
func (r *RegisterCore0areapif1minType) GetCore0areapif1min() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0areapif1minFieldCore0areapif1minMask) >> RegisterCore0areapif1minFieldCore0areapif1minShift)
}

// SetCore0areapif1min reg_core_0_area_pif_1_min
func (r *RegisterCore0areapif1minType) SetCore0areapif1min(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0areapif1minFieldCore0areapif1minMask)|(uint32(value)<<RegisterCore0areapif1minFieldCore0areapif1minShift))
}

// RegisterCore0areapif1maxType ASSIST_DEBUG_CORE_0_AREA_PIF_1_MAX_REG
type RegisterCore0areapif1maxType uint32

func (r *RegisterCore0areapif1maxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0areapif1maxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0areapif1maxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0areapif1maxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0areapif1maxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0areapif1maxFieldCore0areapif1maxShift = 0
	RegisterCore0areapif1maxFieldCore0areapif1maxMask  = 0xffffffff
)

// GetCore0areapif1max reg_core_0_area_pif_1_max
func (r *RegisterCore0areapif1maxType) GetCore0areapif1max() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0areapif1maxFieldCore0areapif1maxMask) >> RegisterCore0areapif1maxFieldCore0areapif1maxShift)
}

// SetCore0areapif1max reg_core_0_area_pif_1_max
func (r *RegisterCore0areapif1maxType) SetCore0areapif1max(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0areapif1maxFieldCore0areapif1maxMask)|(uint32(value)<<RegisterCore0areapif1maxFieldCore0areapif1maxShift))
}

// RegisterCore0areapcType ASSIST_DEBUG_CORE_0_AREA_PC_REG
type RegisterCore0areapcType uint32

func (r *RegisterCore0areapcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0areapcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0areapcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0areapcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0areapcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0areapcFieldCore0areapcShift = 0
	RegisterCore0areapcFieldCore0areapcMask  = 0xffffffff
)

// GetCore0areapc reg_core_0_area_pc
func (r *RegisterCore0areapcType) GetCore0areapc() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0areapcFieldCore0areapcMask) >> RegisterCore0areapcFieldCore0areapcShift)
}

// RegisterCore0areaspType ASSIST_DEBUG_CORE_0_AREA_SP_REG
type RegisterCore0areaspType uint32

func (r *RegisterCore0areaspType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0areaspType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0areaspType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0areaspType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0areaspType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0areaspFieldCore0areaspShift = 0
	RegisterCore0areaspFieldCore0areaspMask  = 0xffffffff
)

// GetCore0areasp reg_core_0_area_sp
func (r *RegisterCore0areaspType) GetCore0areasp() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0areaspFieldCore0areaspMask) >> RegisterCore0areaspFieldCore0areaspShift)
}

// RegisterCore0spminType ASSIST_DEBUG_CORE_0_SP_MIN_REG
type RegisterCore0spminType uint32

func (r *RegisterCore0spminType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0spminType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0spminType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0spminType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0spminType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0spminFieldCore0spminShift = 0
	RegisterCore0spminFieldCore0spminMask  = 0xffffffff
)

// GetCore0spmin reg_core_0_sp_min
func (r *RegisterCore0spminType) GetCore0spmin() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0spminFieldCore0spminMask) >> RegisterCore0spminFieldCore0spminShift)
}

// SetCore0spmin reg_core_0_sp_min
func (r *RegisterCore0spminType) SetCore0spmin(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0spminFieldCore0spminMask)|(uint32(value)<<RegisterCore0spminFieldCore0spminShift))
}

// RegisterCore0spmaxType ASSIST_DEBUG_CORE_0_SP_MAX_REG
type RegisterCore0spmaxType uint32

func (r *RegisterCore0spmaxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0spmaxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0spmaxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0spmaxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0spmaxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0spmaxFieldCore0spmaxShift = 0
	RegisterCore0spmaxFieldCore0spmaxMask  = 0xffffffff
)

// GetCore0spmax reg_core_0_sp_max
func (r *RegisterCore0spmaxType) GetCore0spmax() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0spmaxFieldCore0spmaxMask) >> RegisterCore0spmaxFieldCore0spmaxShift)
}

// SetCore0spmax reg_core_0_sp_max
func (r *RegisterCore0spmaxType) SetCore0spmax(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0spmaxFieldCore0spmaxMask)|(uint32(value)<<RegisterCore0spmaxFieldCore0spmaxShift))
}

// RegisterCore0sppcType ASSIST_DEBUG_CORE_0_SP_PC_REG
type RegisterCore0sppcType uint32

func (r *RegisterCore0sppcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0sppcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0sppcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0sppcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0sppcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0sppcFieldCore0sppcShift = 0
	RegisterCore0sppcFieldCore0sppcMask  = 0xffffffff
)

// GetCore0sppc reg_core_0_sp_pc
func (r *RegisterCore0sppcType) GetCore0sppc() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0sppcFieldCore0sppcMask) >> RegisterCore0sppcFieldCore0sppcShift)
}

// RegisterCore0rcdenType ASSIST_DEBUG_CORE_0_RCD_EN_REG
type RegisterCore0rcdenType uint32

func (r *RegisterCore0rcdenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0rcdenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0rcdenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0rcdenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0rcdenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0rcdenFieldCore0rcdrecordenShift = 0
	RegisterCore0rcdenFieldCore0rcdrecordenMask  = 0x1
)

// GetCore0rcdrecorden reg_core_0_rcd_recorden
func (r *RegisterCore0rcdenType) GetCore0rcdrecorden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0rcdenFieldCore0rcdrecordenMask) != 0
}

// SetCore0rcdrecorden reg_core_0_rcd_recorden
func (r *RegisterCore0rcdenType) SetCore0rcdrecorden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0rcdenFieldCore0rcdrecordenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0rcdenFieldCore0rcdrecordenMask)
	}
}

const (
	RegisterCore0rcdenFieldCore0rcdpdebugenShift = 1
	RegisterCore0rcdenFieldCore0rcdpdebugenMask  = 0x2
)

// GetCore0rcdpdebugen reg_core_0_rcd_pdebugen
func (r *RegisterCore0rcdenType) GetCore0rcdpdebugen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0rcdenFieldCore0rcdpdebugenMask) != 0
}

// SetCore0rcdpdebugen reg_core_0_rcd_pdebugen
func (r *RegisterCore0rcdenType) SetCore0rcdpdebugen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0rcdenFieldCore0rcdpdebugenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0rcdenFieldCore0rcdpdebugenMask)
	}
}

// RegisterCore0rcdpdebugpcType ASSIST_DEBUG_CORE_0_RCD_PDEBUGPC_REG
type RegisterCore0rcdpdebugpcType uint32

func (r *RegisterCore0rcdpdebugpcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0rcdpdebugpcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0rcdpdebugpcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0rcdpdebugpcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0rcdpdebugpcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0rcdpdebugpcFieldCore0rcdpdebugpcShift = 0
	RegisterCore0rcdpdebugpcFieldCore0rcdpdebugpcMask  = 0xffffffff
)

// GetCore0rcdpdebugpc reg_core_0_rcd_pdebugpc
func (r *RegisterCore0rcdpdebugpcType) GetCore0rcdpdebugpc() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0rcdpdebugpcFieldCore0rcdpdebugpcMask) >> RegisterCore0rcdpdebugpcFieldCore0rcdpdebugpcShift)
}

// RegisterCore0rcdpdebugspType ASSIST_DEBUG_CORE_0_RCD_PDEBUGSP_REG
type RegisterCore0rcdpdebugspType uint32

func (r *RegisterCore0rcdpdebugspType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0rcdpdebugspType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0rcdpdebugspType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0rcdpdebugspType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0rcdpdebugspType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0rcdpdebugspFieldCore0rcdpdebugspShift = 0
	RegisterCore0rcdpdebugspFieldCore0rcdpdebugspMask  = 0xffffffff
)

// GetCore0rcdpdebugsp reg_core_0_rcd_pdebugsp
func (r *RegisterCore0rcdpdebugspType) GetCore0rcdpdebugsp() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0rcdpdebugspFieldCore0rcdpdebugspMask) >> RegisterCore0rcdpdebugspFieldCore0rcdpdebugspShift)
}

// RegisterCore0iram0exceptionmonitor0Type ASSIST_DEBUG_CORE_0_RCD_PDEBUGSP_REG
type RegisterCore0iram0exceptionmonitor0Type uint32

func (r *RegisterCore0iram0exceptionmonitor0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0iram0exceptionmonitor0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0iram0exceptionmonitor0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0iram0exceptionmonitor0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0iram0exceptionmonitor0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0iram0exceptionmonitor0FieldCore0iram0recordingaddr0Shift = 0
	RegisterCore0iram0exceptionmonitor0FieldCore0iram0recordingaddr0Mask  = 0xffffff
)

// GetCore0iram0recordingaddr0 reg_core_0_iram0_recording_addr_0
func (r *RegisterCore0iram0exceptionmonitor0Type) GetCore0iram0recordingaddr0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0iram0exceptionmonitor0FieldCore0iram0recordingaddr0Mask) >> RegisterCore0iram0exceptionmonitor0FieldCore0iram0recordingaddr0Shift)
}

const (
	RegisterCore0iram0exceptionmonitor0FieldCore0iram0recordingwr0Shift = 24
	RegisterCore0iram0exceptionmonitor0FieldCore0iram0recordingwr0Mask  = 0x1000000
)

// GetCore0iram0recordingwr0 reg_core_0_iram0_recording_wr_0
func (r *RegisterCore0iram0exceptionmonitor0Type) GetCore0iram0recordingwr0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0iram0exceptionmonitor0FieldCore0iram0recordingwr0Mask) != 0
}

const (
	RegisterCore0iram0exceptionmonitor0FieldCore0iram0recordingloadstore0Shift = 25
	RegisterCore0iram0exceptionmonitor0FieldCore0iram0recordingloadstore0Mask  = 0x2000000
)

// GetCore0iram0recordingloadstore0 reg_core_0_iram0_recording_loadstore_0
func (r *RegisterCore0iram0exceptionmonitor0Type) GetCore0iram0recordingloadstore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0iram0exceptionmonitor0FieldCore0iram0recordingloadstore0Mask) != 0
}

// RegisterCore0iram0exceptionmonitor1Type ASSIST_DEBUG_CORE_0_IRAM0_EXCEPTION_MONITOR_1_REG
type RegisterCore0iram0exceptionmonitor1Type uint32

func (r *RegisterCore0iram0exceptionmonitor1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0iram0exceptionmonitor1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0iram0exceptionmonitor1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0iram0exceptionmonitor1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0iram0exceptionmonitor1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0iram0exceptionmonitor1FieldCore0iram0recordingaddr1Shift = 0
	RegisterCore0iram0exceptionmonitor1FieldCore0iram0recordingaddr1Mask  = 0xffffff
)

// GetCore0iram0recordingaddr1 reg_core_0_iram0_recording_addr_1
func (r *RegisterCore0iram0exceptionmonitor1Type) GetCore0iram0recordingaddr1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0iram0exceptionmonitor1FieldCore0iram0recordingaddr1Mask) >> RegisterCore0iram0exceptionmonitor1FieldCore0iram0recordingaddr1Shift)
}

const (
	RegisterCore0iram0exceptionmonitor1FieldCore0iram0recordingwr1Shift = 24
	RegisterCore0iram0exceptionmonitor1FieldCore0iram0recordingwr1Mask  = 0x1000000
)

// GetCore0iram0recordingwr1 reg_core_0_iram0_recording_wr_1
func (r *RegisterCore0iram0exceptionmonitor1Type) GetCore0iram0recordingwr1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0iram0exceptionmonitor1FieldCore0iram0recordingwr1Mask) != 0
}

const (
	RegisterCore0iram0exceptionmonitor1FieldCore0iram0recordingloadstore1Shift = 25
	RegisterCore0iram0exceptionmonitor1FieldCore0iram0recordingloadstore1Mask  = 0x2000000
)

// GetCore0iram0recordingloadstore1 reg_core_0_iram0_recording_loadstore_1
func (r *RegisterCore0iram0exceptionmonitor1Type) GetCore0iram0recordingloadstore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0iram0exceptionmonitor1FieldCore0iram0recordingloadstore1Mask) != 0
}

// RegisterCore0dram0exceptionmonitor0Type ASSIST_DEBUG_CORE_0_DRAM0_EXCEPTION_MONITOR_0_REG
type RegisterCore0dram0exceptionmonitor0Type uint32

func (r *RegisterCore0dram0exceptionmonitor0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0dram0exceptionmonitor0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0dram0exceptionmonitor0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0dram0exceptionmonitor0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0dram0exceptionmonitor0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0dram0exceptionmonitor0FieldCore0dram0recordingaddr0Shift = 0
	RegisterCore0dram0exceptionmonitor0FieldCore0dram0recordingaddr0Mask  = 0xffffff
)

// GetCore0dram0recordingaddr0 reg_core_0_dram0_recording_addr_0
func (r *RegisterCore0dram0exceptionmonitor0Type) GetCore0dram0recordingaddr0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0dram0exceptionmonitor0FieldCore0dram0recordingaddr0Mask) >> RegisterCore0dram0exceptionmonitor0FieldCore0dram0recordingaddr0Shift)
}

const (
	RegisterCore0dram0exceptionmonitor0FieldCore0dram0recordingwr0Shift = 24
	RegisterCore0dram0exceptionmonitor0FieldCore0dram0recordingwr0Mask  = 0x1000000
)

// GetCore0dram0recordingwr0 reg_core_0_dram0_recording_wr_0
func (r *RegisterCore0dram0exceptionmonitor0Type) GetCore0dram0recordingwr0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0dram0exceptionmonitor0FieldCore0dram0recordingwr0Mask) != 0
}

const (
	RegisterCore0dram0exceptionmonitor0FieldCore0dram0recordingbyteen0Shift = 25
	RegisterCore0dram0exceptionmonitor0FieldCore0dram0recordingbyteen0Mask  = 0x1e000000
)

// GetCore0dram0recordingbyteen0 reg_core_0_dram0_recording_byteen_0
func (r *RegisterCore0dram0exceptionmonitor0Type) GetCore0dram0recordingbyteen0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0dram0exceptionmonitor0FieldCore0dram0recordingbyteen0Mask) >> RegisterCore0dram0exceptionmonitor0FieldCore0dram0recordingbyteen0Shift)
}

// RegisterCore0dram0exceptionmonitor1Type ASSIST_DEBUG_CORE_0_DRAM0_EXCEPTION_MONITOR_1_REG
type RegisterCore0dram0exceptionmonitor1Type uint32

func (r *RegisterCore0dram0exceptionmonitor1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0dram0exceptionmonitor1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0dram0exceptionmonitor1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0dram0exceptionmonitor1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0dram0exceptionmonitor1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0dram0exceptionmonitor1FieldCore0dram0recordingpc0Shift = 0
	RegisterCore0dram0exceptionmonitor1FieldCore0dram0recordingpc0Mask  = 0xffffffff
)

// GetCore0dram0recordingpc0 reg_core_0_dram0_recording_pc_0
func (r *RegisterCore0dram0exceptionmonitor1Type) GetCore0dram0recordingpc0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0dram0exceptionmonitor1FieldCore0dram0recordingpc0Mask) >> RegisterCore0dram0exceptionmonitor1FieldCore0dram0recordingpc0Shift)
}

// RegisterCore0dram0exceptionmonitor2Type ASSIST_DEBUG_CORE_0_DRAM0_EXCEPTION_MONITOR_1_REG
type RegisterCore0dram0exceptionmonitor2Type uint32

func (r *RegisterCore0dram0exceptionmonitor2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0dram0exceptionmonitor2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0dram0exceptionmonitor2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0dram0exceptionmonitor2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0dram0exceptionmonitor2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0dram0exceptionmonitor2FieldCore0dram0recordingaddr1Shift = 0
	RegisterCore0dram0exceptionmonitor2FieldCore0dram0recordingaddr1Mask  = 0xffffff
)

// GetCore0dram0recordingaddr1 reg_core_0_dram0_recording_addr_1
func (r *RegisterCore0dram0exceptionmonitor2Type) GetCore0dram0recordingaddr1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0dram0exceptionmonitor2FieldCore0dram0recordingaddr1Mask) >> RegisterCore0dram0exceptionmonitor2FieldCore0dram0recordingaddr1Shift)
}

const (
	RegisterCore0dram0exceptionmonitor2FieldCore0dram0recordingwr1Shift = 24
	RegisterCore0dram0exceptionmonitor2FieldCore0dram0recordingwr1Mask  = 0x1000000
)

// GetCore0dram0recordingwr1 reg_core_0_dram0_recording_wr_1
func (r *RegisterCore0dram0exceptionmonitor2Type) GetCore0dram0recordingwr1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0dram0exceptionmonitor2FieldCore0dram0recordingwr1Mask) != 0
}

const (
	RegisterCore0dram0exceptionmonitor2FieldCore0dram0recordingbyteen1Shift = 25
	RegisterCore0dram0exceptionmonitor2FieldCore0dram0recordingbyteen1Mask  = 0x1e000000
)

// GetCore0dram0recordingbyteen1 reg_core_0_dram0_recording_byteen_1
func (r *RegisterCore0dram0exceptionmonitor2Type) GetCore0dram0recordingbyteen1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0dram0exceptionmonitor2FieldCore0dram0recordingbyteen1Mask) >> RegisterCore0dram0exceptionmonitor2FieldCore0dram0recordingbyteen1Shift)
}

// RegisterCore0dram0exceptionmonitor3Type ASSIST_DEBUG_CORE_0_DRAM0_EXCEPTION_MONITOR_3_REG
type RegisterCore0dram0exceptionmonitor3Type uint32

func (r *RegisterCore0dram0exceptionmonitor3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0dram0exceptionmonitor3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0dram0exceptionmonitor3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0dram0exceptionmonitor3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0dram0exceptionmonitor3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0dram0exceptionmonitor3FieldCore0dram0recordingpc1Shift = 0
	RegisterCore0dram0exceptionmonitor3FieldCore0dram0recordingpc1Mask  = 0xffffffff
)

// GetCore0dram0recordingpc1 reg_core_0_dram0_recording_pc_1
func (r *RegisterCore0dram0exceptionmonitor3Type) GetCore0dram0recordingpc1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0dram0exceptionmonitor3FieldCore0dram0recordingpc1Mask) >> RegisterCore0dram0exceptionmonitor3FieldCore0dram0recordingpc1Shift)
}

// RegisterCorexiram0dram0exceptionmonitor0Type ASSIST_DEBUG_CORE_X_IRAM0_DRAM0_EXCEPTION_MONITOR_0_REG
type RegisterCorexiram0dram0exceptionmonitor0Type uint32

func (r *RegisterCorexiram0dram0exceptionmonitor0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCorexiram0dram0exceptionmonitor0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCorexiram0dram0exceptionmonitor0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCorexiram0dram0exceptionmonitor0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCorexiram0dram0exceptionmonitor0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCorexiram0dram0exceptionmonitor0FieldCorexiram0dram0limitcycle0Shift = 0
	RegisterCorexiram0dram0exceptionmonitor0FieldCorexiram0dram0limitcycle0Mask  = 0xfffff
)

// GetCorexiram0dram0limitcycle0 reg_core_x_iram0_dram0_limit_cycle_0
func (r *RegisterCorexiram0dram0exceptionmonitor0Type) GetCorexiram0dram0limitcycle0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0exceptionmonitor0FieldCorexiram0dram0limitcycle0Mask) >> RegisterCorexiram0dram0exceptionmonitor0FieldCorexiram0dram0limitcycle0Shift)
}

// SetCorexiram0dram0limitcycle0 reg_core_x_iram0_dram0_limit_cycle_0
func (r *RegisterCorexiram0dram0exceptionmonitor0Type) SetCorexiram0dram0limitcycle0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0exceptionmonitor0FieldCorexiram0dram0limitcycle0Mask)|(uint32(value)<<RegisterCorexiram0dram0exceptionmonitor0FieldCorexiram0dram0limitcycle0Shift))
}

// RegisterCorexiram0dram0exceptionmonitor1Type ASSIST_DEBUG_CORE_X_IRAM0_DRAM0_EXCEPTION_MONITOR_1_REG
type RegisterCorexiram0dram0exceptionmonitor1Type uint32

func (r *RegisterCorexiram0dram0exceptionmonitor1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCorexiram0dram0exceptionmonitor1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCorexiram0dram0exceptionmonitor1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCorexiram0dram0exceptionmonitor1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCorexiram0dram0exceptionmonitor1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCorexiram0dram0exceptionmonitor1FieldCorexiram0dram0limitcycle1Shift = 0
	RegisterCorexiram0dram0exceptionmonitor1FieldCorexiram0dram0limitcycle1Mask  = 0xfffff
)

// GetCorexiram0dram0limitcycle1 reg_core_x_iram0_dram0_limit_cycle_1
func (r *RegisterCorexiram0dram0exceptionmonitor1Type) GetCorexiram0dram0limitcycle1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0exceptionmonitor1FieldCorexiram0dram0limitcycle1Mask) >> RegisterCorexiram0dram0exceptionmonitor1FieldCorexiram0dram0limitcycle1Shift)
}

// SetCorexiram0dram0limitcycle1 reg_core_x_iram0_dram0_limit_cycle_1
func (r *RegisterCorexiram0dram0exceptionmonitor1Type) SetCorexiram0dram0limitcycle1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0exceptionmonitor1FieldCorexiram0dram0limitcycle1Mask)|(uint32(value)<<RegisterCorexiram0dram0exceptionmonitor1FieldCorexiram0dram0limitcycle1Shift))
}

// RegisterLogsettingType ASSIST_DEBUG_LOG_SETTING
type RegisterLogsettingType uint32

func (r *RegisterLogsettingType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLogsettingType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLogsettingType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLogsettingType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLogsettingType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLogsettingFieldLogenaShift = 0
	RegisterLogsettingFieldLogenaMask  = 0x7
)

// GetLogena reg_log_ena
func (r *RegisterLogsettingType) GetLogena() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLogsettingFieldLogenaMask) >> RegisterLogsettingFieldLogenaShift)
}

// SetLogena reg_log_ena
func (r *RegisterLogsettingType) SetLogena(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLogsettingFieldLogenaMask)|(uint32(value)<<RegisterLogsettingFieldLogenaShift))
}

const (
	RegisterLogsettingFieldLogmodeShift = 3
	RegisterLogsettingFieldLogmodeMask  = 0x78
)

// GetLogmode reg_log_mode
func (r *RegisterLogsettingType) GetLogmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLogsettingFieldLogmodeMask) >> RegisterLogsettingFieldLogmodeShift)
}

// SetLogmode reg_log_mode
func (r *RegisterLogsettingType) SetLogmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLogsettingFieldLogmodeMask)|(uint32(value)<<RegisterLogsettingFieldLogmodeShift))
}

const (
	RegisterLogsettingFieldLogmemloopenableShift = 7
	RegisterLogsettingFieldLogmemloopenableMask  = 0x80
)

// GetLogmemloopenable reg_log_mem_loop_enable
func (r *RegisterLogsettingType) GetLogmemloopenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLogsettingFieldLogmemloopenableMask) != 0
}

// SetLogmemloopenable reg_log_mem_loop_enable
func (r *RegisterLogsettingType) SetLogmemloopenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLogsettingFieldLogmemloopenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLogsettingFieldLogmemloopenableMask)
	}
}

// RegisterLogdata0Type ASSIST_DEBUG_LOG_DATA_0_REG
type RegisterLogdata0Type uint32

func (r *RegisterLogdata0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLogdata0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLogdata0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLogdata0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLogdata0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLogdata0FieldLogdata0Shift = 0
	RegisterLogdata0FieldLogdata0Mask  = 0xffffffff
)

// GetLogdata0 reg_log_data_0
func (r *RegisterLogdata0Type) GetLogdata0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLogdata0FieldLogdata0Mask) >> RegisterLogdata0FieldLogdata0Shift)
}

// SetLogdata0 reg_log_data_0
func (r *RegisterLogdata0Type) SetLogdata0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLogdata0FieldLogdata0Mask)|(uint32(value)<<RegisterLogdata0FieldLogdata0Shift))
}

// RegisterLogdatamaskType ASSIST_DEBUG_LOG_DATA_MASK_REG
type RegisterLogdatamaskType uint32

func (r *RegisterLogdatamaskType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLogdatamaskType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLogdatamaskType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLogdatamaskType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLogdatamaskType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLogdatamaskFieldLogdatasizeShift = 0
	RegisterLogdatamaskFieldLogdatasizeMask  = 0xffff
)

// GetLogdatasize reg_log_data_size
func (r *RegisterLogdatamaskType) GetLogdatasize() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLogdatamaskFieldLogdatasizeMask) >> RegisterLogdatamaskFieldLogdatasizeShift)
}

// SetLogdatasize reg_log_data_size
func (r *RegisterLogdatamaskType) SetLogdatasize(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLogdatamaskFieldLogdatasizeMask)|(uint32(value)<<RegisterLogdatamaskFieldLogdatasizeShift))
}

// RegisterLogminType ASSIST_DEBUG_LOG_MIN_REG
type RegisterLogminType uint32

func (r *RegisterLogminType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLogminType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLogminType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLogminType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLogminType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLogminFieldLogminShift = 0
	RegisterLogminFieldLogminMask  = 0xffffffff
)

// GetLogmin reg_log_min
func (r *RegisterLogminType) GetLogmin() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLogminFieldLogminMask) >> RegisterLogminFieldLogminShift)
}

// SetLogmin reg_log_min
func (r *RegisterLogminType) SetLogmin(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLogminFieldLogminMask)|(uint32(value)<<RegisterLogminFieldLogminShift))
}

// RegisterLogmaxType ASSIST_DEBUG_LOG_MAX_REG
type RegisterLogmaxType uint32

func (r *RegisterLogmaxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLogmaxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLogmaxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLogmaxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLogmaxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLogmaxFieldLogmaxShift = 0
	RegisterLogmaxFieldLogmaxMask  = 0xffffffff
)

// GetLogmax reg_log_max
func (r *RegisterLogmaxType) GetLogmax() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLogmaxFieldLogmaxMask) >> RegisterLogmaxFieldLogmaxShift)
}

// SetLogmax reg_log_max
func (r *RegisterLogmaxType) SetLogmax(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLogmaxFieldLogmaxMask)|(uint32(value)<<RegisterLogmaxFieldLogmaxShift))
}

// RegisterLogmemstartType ASSIST_DEBUG_LOG_MEM_START_REG
type RegisterLogmemstartType uint32

func (r *RegisterLogmemstartType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLogmemstartType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLogmemstartType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLogmemstartType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLogmemstartType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLogmemstartFieldLogmemstartShift = 0
	RegisterLogmemstartFieldLogmemstartMask  = 0xffffffff
)

// GetLogmemstart reg_log_mem_start
func (r *RegisterLogmemstartType) GetLogmemstart() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLogmemstartFieldLogmemstartMask) >> RegisterLogmemstartFieldLogmemstartShift)
}

// SetLogmemstart reg_log_mem_start
func (r *RegisterLogmemstartType) SetLogmemstart(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLogmemstartFieldLogmemstartMask)|(uint32(value)<<RegisterLogmemstartFieldLogmemstartShift))
}

// RegisterLogmemendType ASSIST_DEBUG_LOG_MEM_END_REG
type RegisterLogmemendType uint32

func (r *RegisterLogmemendType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLogmemendType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLogmemendType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLogmemendType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLogmemendType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLogmemendFieldLogmemendShift = 0
	RegisterLogmemendFieldLogmemendMask  = 0xffffffff
)

// GetLogmemend reg_log_mem_end
func (r *RegisterLogmemendType) GetLogmemend() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLogmemendFieldLogmemendMask) >> RegisterLogmemendFieldLogmemendShift)
}

// SetLogmemend reg_log_mem_end
func (r *RegisterLogmemendType) SetLogmemend(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLogmemendFieldLogmemendMask)|(uint32(value)<<RegisterLogmemendFieldLogmemendShift))
}

// RegisterLogmemwritingaddrType ASSIST_DEBUG_LOG_MEM_WRITING_ADDR_REG
type RegisterLogmemwritingaddrType uint32

func (r *RegisterLogmemwritingaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLogmemwritingaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLogmemwritingaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLogmemwritingaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLogmemwritingaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLogmemwritingaddrFieldLogmemwritingaddrShift = 0
	RegisterLogmemwritingaddrFieldLogmemwritingaddrMask  = 0xffffffff
)

// GetLogmemwritingaddr reg_log_mem_writing_addr
func (r *RegisterLogmemwritingaddrType) GetLogmemwritingaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLogmemwritingaddrFieldLogmemwritingaddrMask) >> RegisterLogmemwritingaddrFieldLogmemwritingaddrShift)
}

// RegisterLogmemfullflagType ASSIST_DEBUG_LOG_MEM_FULL_FLAG_REG
type RegisterLogmemfullflagType uint32

func (r *RegisterLogmemfullflagType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLogmemfullflagType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLogmemfullflagType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLogmemfullflagType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLogmemfullflagType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLogmemfullflagFieldLogmemfullflagShift = 0
	RegisterLogmemfullflagFieldLogmemfullflagMask  = 0x1
)

// GetLogmemfullflag reg_log_mem_full_flag
func (r *RegisterLogmemfullflagType) GetLogmemfullflag() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLogmemfullflagFieldLogmemfullflagMask) != 0
}

const (
	RegisterLogmemfullflagFieldClrlogmemfullflagShift = 1
	RegisterLogmemfullflagFieldClrlogmemfullflagMask  = 0x2
)

// GetClrlogmemfullflag reg_clr_log_mem_full_flag
func (r *RegisterLogmemfullflagType) GetClrlogmemfullflag() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLogmemfullflagFieldClrlogmemfullflagMask) != 0
}

// SetClrlogmemfullflag reg_clr_log_mem_full_flag
func (r *RegisterLogmemfullflagType) SetClrlogmemfullflag(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLogmemfullflagFieldClrlogmemfullflagMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLogmemfullflagFieldClrlogmemfullflagMask)
	}
}

// RegisterC0re0lastpcbeforeexceptionType ASSIST_DEBUG_C0RE_0_LASTPC_BEFORE_EXCEPTION
type RegisterC0re0lastpcbeforeexceptionType uint32

func (r *RegisterC0re0lastpcbeforeexceptionType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterC0re0lastpcbeforeexceptionType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterC0re0lastpcbeforeexceptionType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterC0re0lastpcbeforeexceptionType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterC0re0lastpcbeforeexceptionType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterC0re0lastpcbeforeexceptionFieldCore0lastpcbeforeexcShift = 0
	RegisterC0re0lastpcbeforeexceptionFieldCore0lastpcbeforeexcMask  = 0xffffffff
)

// GetCore0lastpcbeforeexc reg_core_0_lastpc_before_exc
func (r *RegisterC0re0lastpcbeforeexceptionType) GetCore0lastpcbeforeexc() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterC0re0lastpcbeforeexceptionFieldCore0lastpcbeforeexcMask) >> RegisterC0re0lastpcbeforeexceptionFieldCore0lastpcbeforeexcShift)
}

// RegisterC0re0debugmodeType ASSIST_DEBUG_C0RE_0_DEBUG_MODE
type RegisterC0re0debugmodeType uint32

func (r *RegisterC0re0debugmodeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterC0re0debugmodeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterC0re0debugmodeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterC0re0debugmodeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterC0re0debugmodeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterC0re0debugmodeFieldCore0debugmodeShift = 0
	RegisterC0re0debugmodeFieldCore0debugmodeMask  = 0x1
)

// GetCore0debugmode reg_core_0_debug_mode
func (r *RegisterC0re0debugmodeType) GetCore0debugmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterC0re0debugmodeFieldCore0debugmodeMask) != 0
}

const (
	RegisterC0re0debugmodeFieldCore0debugmoduleactiveShift = 1
	RegisterC0re0debugmodeFieldCore0debugmoduleactiveMask  = 0x2
)

// GetCore0debugmoduleactive reg_core_0_debug_module_active
func (r *RegisterC0re0debugmodeType) GetCore0debugmoduleactive() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterC0re0debugmodeFieldCore0debugmoduleactiveMask) != 0
}

// RegisterDateType ASSIST_DEBUG_DATE_REG
type RegisterDateType uint32

func (r *RegisterDateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDateFieldAssistdebugdateShift = 0
	RegisterDateFieldAssistdebugdateMask  = 0xfffffff
)

// GetAssistdebugdate reg_assist_debug_date
func (r *RegisterDateType) GetAssistdebugdate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldAssistdebugdateMask) >> RegisterDateFieldAssistdebugdateShift)
}

// SetAssistdebugdate reg_assist_debug_date
func (r *RegisterDateType) SetAssistdebugdate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldAssistdebugdateMask)|(uint32(value)<<RegisterDateFieldAssistdebugdateShift))
}
