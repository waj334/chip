//go:build xtensa && lx7 && atomics && (esp32s3 || esp32s3qemu)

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
	Core0areasp                      RegisterCore0areaspType
	Core0areapc                      RegisterCore0areapcType
	Core0spunstable                  RegisterCore0spunstableType
	Core0spmin                       RegisterCore0spminType
	Core0spmax                       RegisterCore0spmaxType
	Core0sppc                        RegisterCore0sppcType
	Core0rcdpdebugenable             RegisterCore0rcdpdebugenableType
	Core0rcdrecording                RegisterCore0rcdrecordingType
	Core0rcdpdebuginst               RegisterCore0rcdpdebuginstType
	Core0rcdpdebugstatus             RegisterCore0rcdpdebugstatusType
	Core0rcdpdebugdata               RegisterCore0rcdpdebugdataType
	Core0rcdpdebugpc                 RegisterCore0rcdpdebugpcType
	Core0rcdpdebugls0stat            RegisterCore0rcdpdebugls0statType
	Core0rcdpdebugls0addr            RegisterCore0rcdpdebugls0addrType
	Core0rcdpdebugls0data            RegisterCore0rcdpdebugls0dataType
	Core0rcdsp                       RegisterCore0rcdspType
	Core0iram0exceptionmonitor0      RegisterCore0iram0exceptionmonitor0Type
	Core0iram0exceptionmonitor1      RegisterCore0iram0exceptionmonitor1Type
	Core0dram0exceptionmonitor0      RegisterCore0dram0exceptionmonitor0Type
	Core0dram0exceptionmonitor1      RegisterCore0dram0exceptionmonitor1Type
	Core0dram0exceptionmonitor2      RegisterCore0dram0exceptionmonitor2Type
	Core0dram0exceptionmonitor3      RegisterCore0dram0exceptionmonitor3Type
	Core0dram0exceptionmonitor4      RegisterCore0dram0exceptionmonitor4Type
	Core0dram0exceptionmonitor5      RegisterCore0dram0exceptionmonitor5Type
	Core1montrena                    RegisterCore1montrenaType
	Core1intrraw                     RegisterCore1intrrawType
	Core1intrena                     RegisterCore1intrenaType
	Core1intrclr                     RegisterCore1intrclrType
	Core1areadram00min               RegisterCore1areadram00minType
	Core1areadram00max               RegisterCore1areadram00maxType
	Core1areadram01min               RegisterCore1areadram01minType
	Core1areadram01max               RegisterCore1areadram01maxType
	Core1areapif0min                 RegisterCore1areapif0minType
	Core1areapif0max                 RegisterCore1areapif0maxType
	Core1areapif1min                 RegisterCore1areapif1minType
	Core1areapif1max                 RegisterCore1areapif1maxType
	Core1areapc                      RegisterCore1areapcType
	Core1areasp                      RegisterCore1areaspType
	Core1spunstable                  RegisterCore1spunstableType
	Core1spmin                       RegisterCore1spminType
	Core1spmax                       RegisterCore1spmaxType
	Core1sppc                        RegisterCore1sppcType
	Core1rcdpdebugenable             RegisterCore1rcdpdebugenableType
	Core1rcdrecording                RegisterCore1rcdrecordingType
	Core1rcdpdebuginst               RegisterCore1rcdpdebuginstType
	Core1rcdpdebugstatus             RegisterCore1rcdpdebugstatusType
	Core1rcdpdebugdata               RegisterCore1rcdpdebugdataType
	Core1rcdpdebugpc                 RegisterCore1rcdpdebugpcType
	Core1rcdpdebugls0stat            RegisterCore1rcdpdebugls0statType
	Core1rcdpdebugls0addr            RegisterCore1rcdpdebugls0addrType
	Core1rcdpdebugls0data            RegisterCore1rcdpdebugls0dataType
	Core1rcdsp                       RegisterCore1rcdspType
	Core1iram0exceptionmonitor0      RegisterCore1iram0exceptionmonitor0Type
	Core1iram0exceptionmonitor1      RegisterCore1iram0exceptionmonitor1Type
	Core1dram0exceptionmonitor0      RegisterCore1dram0exceptionmonitor0Type
	Core1dram0exceptionmonitor1      RegisterCore1dram0exceptionmonitor1Type
	Core1dram0exceptionmonitor2      RegisterCore1dram0exceptionmonitor2Type
	Core1dram0exceptionmonitor3      RegisterCore1dram0exceptionmonitor3Type
	Core1dram0exceptionmonitor4      RegisterCore1dram0exceptionmonitor4Type
	Core1dram0exceptionmonitor5      RegisterCore1dram0exceptionmonitor5Type
	Corexiram0dram0exceptionmonitor0 RegisterCorexiram0dram0exceptionmonitor0Type
	Corexiram0dram0exceptionmonitor1 RegisterCorexiram0dram0exceptionmonitor1Type
	Logsetting                       RegisterLogsettingType
	Logdata0                         RegisterLogdata0Type
	Logdata1                         RegisterLogdata1Type
	Logdata2                         RegisterLogdata2Type
	Logdata3                         RegisterLogdata3Type
	Logdatamask                      RegisterLogdatamaskType
	Logmin                           RegisterLogminType
	Logmax                           RegisterLogmaxType
	Logmemstart                      RegisterLogmemstartType
	Logmemend                        RegisterLogmemendType
	Logmemwritingaddr                RegisterLogmemwritingaddrType
	Logmemfullflag                   RegisterLogmemfullflagType
	_                                [164]byte
	Date                             RegisterDateType
}

// RegisterCore0montrenaType core0 monitor enable configuration register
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

// GetCore0areadram00rdena Core0 dram0 area0 read monitor enable
func (r *RegisterCore0montrenaType) GetCore0areadram00rdena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0montrenaFieldCore0areadram00rdenaMask) != 0
}

// SetCore0areadram00rdena Core0 dram0 area0 read monitor enable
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

// GetCore0areadram00wrena Core0 dram0 area0 write monitor enable
func (r *RegisterCore0montrenaType) GetCore0areadram00wrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0montrenaFieldCore0areadram00wrenaMask) != 0
}

// SetCore0areadram00wrena Core0 dram0 area0 write monitor enable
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

// GetCore0areadram01rdena Core0 dram0 area1 read monitor enable
func (r *RegisterCore0montrenaType) GetCore0areadram01rdena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0montrenaFieldCore0areadram01rdenaMask) != 0
}

// SetCore0areadram01rdena Core0 dram0 area1 read monitor enable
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

// GetCore0areadram01wrena Core0 dram0 area1 write monitor enable
func (r *RegisterCore0montrenaType) GetCore0areadram01wrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0montrenaFieldCore0areadram01wrenaMask) != 0
}

// SetCore0areadram01wrena Core0 dram0 area1 write monitor enable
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

// GetCore0areapif0rdena Core0 PIF area0 read monitor enable
func (r *RegisterCore0montrenaType) GetCore0areapif0rdena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0montrenaFieldCore0areapif0rdenaMask) != 0
}

// SetCore0areapif0rdena Core0 PIF area0 read monitor enable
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

// GetCore0areapif0wrena Core0 PIF area0 write monitor enable
func (r *RegisterCore0montrenaType) GetCore0areapif0wrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0montrenaFieldCore0areapif0wrenaMask) != 0
}

// SetCore0areapif0wrena Core0 PIF area0 write monitor enable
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

// GetCore0areapif1rdena Core0 PIF area1 read monitor enable
func (r *RegisterCore0montrenaType) GetCore0areapif1rdena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0montrenaFieldCore0areapif1rdenaMask) != 0
}

// SetCore0areapif1rdena Core0 PIF area1 read monitor enable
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

// GetCore0areapif1wrena Core0 PIF area1 write monitor enable
func (r *RegisterCore0montrenaType) GetCore0areapif1wrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0montrenaFieldCore0areapif1wrenaMask) != 0
}

// SetCore0areapif1wrena Core0 PIF area1 write monitor enable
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

// GetCore0spspillminena Core0 stackpoint overflow monitor enable
func (r *RegisterCore0montrenaType) GetCore0spspillminena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0montrenaFieldCore0spspillminenaMask) != 0
}

// SetCore0spspillminena Core0 stackpoint overflow monitor enable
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

// GetCore0spspillmaxena Core0 stackpoint underflow monitor enable
func (r *RegisterCore0montrenaType) GetCore0spspillmaxena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0montrenaFieldCore0spspillmaxenaMask) != 0
}

// SetCore0spspillmaxena Core0 stackpoint underflow monitor enable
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

// GetCore0iram0exceptionmonitorena IBUS busy monitor enable
func (r *RegisterCore0montrenaType) GetCore0iram0exceptionmonitorena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0montrenaFieldCore0iram0exceptionmonitorenaMask) != 0
}

// SetCore0iram0exceptionmonitorena IBUS busy monitor enable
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

// GetCore0dram0exceptionmonitorena DBUS busy monitor enbale
func (r *RegisterCore0montrenaType) GetCore0dram0exceptionmonitorena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0montrenaFieldCore0dram0exceptionmonitorenaMask) != 0
}

// SetCore0dram0exceptionmonitorena DBUS busy monitor enbale
func (r *RegisterCore0montrenaType) SetCore0dram0exceptionmonitorena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0montrenaFieldCore0dram0exceptionmonitorenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0montrenaFieldCore0dram0exceptionmonitorenaMask)
	}
}

// RegisterCore0intrrawType core0 monitor interrupt status register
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

// GetCore0areadram00rdraw Core0 dram0 area0 read monitor interrupt status
func (r *RegisterCore0intrrawType) GetCore0areadram00rdraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrrawFieldCore0areadram00rdrawMask) != 0
}

const (
	RegisterCore0intrrawFieldCore0areadram00wrrawShift = 1
	RegisterCore0intrrawFieldCore0areadram00wrrawMask  = 0x2
)

// GetCore0areadram00wrraw Core0 dram0 area0 write monitor interrupt status
func (r *RegisterCore0intrrawType) GetCore0areadram00wrraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrrawFieldCore0areadram00wrrawMask) != 0
}

const (
	RegisterCore0intrrawFieldCore0areadram01rdrawShift = 2
	RegisterCore0intrrawFieldCore0areadram01rdrawMask  = 0x4
)

// GetCore0areadram01rdraw Core0 dram0 area1 read monitor interrupt status
func (r *RegisterCore0intrrawType) GetCore0areadram01rdraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrrawFieldCore0areadram01rdrawMask) != 0
}

const (
	RegisterCore0intrrawFieldCore0areadram01wrrawShift = 3
	RegisterCore0intrrawFieldCore0areadram01wrrawMask  = 0x8
)

// GetCore0areadram01wrraw Core0 dram0 area1 write monitor interrupt status
func (r *RegisterCore0intrrawType) GetCore0areadram01wrraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrrawFieldCore0areadram01wrrawMask) != 0
}

const (
	RegisterCore0intrrawFieldCore0areapif0rdrawShift = 4
	RegisterCore0intrrawFieldCore0areapif0rdrawMask  = 0x10
)

// GetCore0areapif0rdraw Core0 PIF area0 read monitor interrupt status
func (r *RegisterCore0intrrawType) GetCore0areapif0rdraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrrawFieldCore0areapif0rdrawMask) != 0
}

const (
	RegisterCore0intrrawFieldCore0areapif0wrrawShift = 5
	RegisterCore0intrrawFieldCore0areapif0wrrawMask  = 0x20
)

// GetCore0areapif0wrraw Core0 PIF area0 write monitor interrupt status
func (r *RegisterCore0intrrawType) GetCore0areapif0wrraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrrawFieldCore0areapif0wrrawMask) != 0
}

const (
	RegisterCore0intrrawFieldCore0areapif1rdrawShift = 6
	RegisterCore0intrrawFieldCore0areapif1rdrawMask  = 0x40
)

// GetCore0areapif1rdraw Core0 PIF area1 read monitor interrupt status
func (r *RegisterCore0intrrawType) GetCore0areapif1rdraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrrawFieldCore0areapif1rdrawMask) != 0
}

const (
	RegisterCore0intrrawFieldCore0areapif1wrrawShift = 7
	RegisterCore0intrrawFieldCore0areapif1wrrawMask  = 0x80
)

// GetCore0areapif1wrraw Core0 PIF area1 write monitor interrupt status
func (r *RegisterCore0intrrawType) GetCore0areapif1wrraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrrawFieldCore0areapif1wrrawMask) != 0
}

const (
	RegisterCore0intrrawFieldCore0spspillminrawShift = 8
	RegisterCore0intrrawFieldCore0spspillminrawMask  = 0x100
)

// GetCore0spspillminraw Core0 stackpoint overflow monitor interrupt status
func (r *RegisterCore0intrrawType) GetCore0spspillminraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrrawFieldCore0spspillminrawMask) != 0
}

const (
	RegisterCore0intrrawFieldCore0spspillmaxrawShift = 9
	RegisterCore0intrrawFieldCore0spspillmaxrawMask  = 0x200
)

// GetCore0spspillmaxraw Core0 stackpoint underflow monitor interrupt status
func (r *RegisterCore0intrrawType) GetCore0spspillmaxraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrrawFieldCore0spspillmaxrawMask) != 0
}

const (
	RegisterCore0intrrawFieldCore0iram0exceptionmonitorrawShift = 10
	RegisterCore0intrrawFieldCore0iram0exceptionmonitorrawMask  = 0x400
)

// GetCore0iram0exceptionmonitorraw IBUS busy monitor interrupt status
func (r *RegisterCore0intrrawType) GetCore0iram0exceptionmonitorraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrrawFieldCore0iram0exceptionmonitorrawMask) != 0
}

const (
	RegisterCore0intrrawFieldCore0dram0exceptionmonitorrawShift = 11
	RegisterCore0intrrawFieldCore0dram0exceptionmonitorrawMask  = 0x800
)

// GetCore0dram0exceptionmonitorraw DBUS busy monitor initerrupt status
func (r *RegisterCore0intrrawType) GetCore0dram0exceptionmonitorraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrrawFieldCore0dram0exceptionmonitorrawMask) != 0
}

// RegisterCore0intrenaType core0 monitor interrupt enable register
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

// GetCore0areadram00rdintrena Core0 dram0 area0 read monitor interrupt enable
func (r *RegisterCore0intrenaType) GetCore0areadram00rdintrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrenaFieldCore0areadram00rdintrenaMask) != 0
}

// SetCore0areadram00rdintrena Core0 dram0 area0 read monitor interrupt enable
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

// GetCore0areadram00wrintrena Core0 dram0 area0 write monitor interrupt enable
func (r *RegisterCore0intrenaType) GetCore0areadram00wrintrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrenaFieldCore0areadram00wrintrenaMask) != 0
}

// SetCore0areadram00wrintrena Core0 dram0 area0 write monitor interrupt enable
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

// GetCore0areadram01rdintrena Core0 dram0 area1 read monitor interrupt enable
func (r *RegisterCore0intrenaType) GetCore0areadram01rdintrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrenaFieldCore0areadram01rdintrenaMask) != 0
}

// SetCore0areadram01rdintrena Core0 dram0 area1 read monitor interrupt enable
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

// GetCore0areadram01wrintrena Core0 dram0 area1 write monitor interrupt enable
func (r *RegisterCore0intrenaType) GetCore0areadram01wrintrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrenaFieldCore0areadram01wrintrenaMask) != 0
}

// SetCore0areadram01wrintrena Core0 dram0 area1 write monitor interrupt enable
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

// GetCore0areapif0rdintrena Core0 PIF area0 read monitor interrupt enable
func (r *RegisterCore0intrenaType) GetCore0areapif0rdintrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrenaFieldCore0areapif0rdintrenaMask) != 0
}

// SetCore0areapif0rdintrena Core0 PIF area0 read monitor interrupt enable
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

// GetCore0areapif0wrintrena Core0 PIF area0 write monitor interrupt enable
func (r *RegisterCore0intrenaType) GetCore0areapif0wrintrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrenaFieldCore0areapif0wrintrenaMask) != 0
}

// SetCore0areapif0wrintrena Core0 PIF area0 write monitor interrupt enable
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

// GetCore0areapif1rdintrena Core0 PIF area1 read monitor interrupt enable
func (r *RegisterCore0intrenaType) GetCore0areapif1rdintrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrenaFieldCore0areapif1rdintrenaMask) != 0
}

// SetCore0areapif1rdintrena Core0 PIF area1 read monitor interrupt enable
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

// GetCore0areapif1wrintrena Core0 PIF area1 write monitor interrupt enable
func (r *RegisterCore0intrenaType) GetCore0areapif1wrintrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrenaFieldCore0areapif1wrintrenaMask) != 0
}

// SetCore0areapif1wrintrena Core0 PIF area1 write monitor interrupt enable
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

// GetCore0spspillminintrena Core0 stackpoint overflow monitor interrupt enable
func (r *RegisterCore0intrenaType) GetCore0spspillminintrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrenaFieldCore0spspillminintrenaMask) != 0
}

// SetCore0spspillminintrena Core0 stackpoint overflow monitor interrupt enable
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

// GetCore0spspillmaxintrena Core0 stackpoint underflow monitor interrupt enable
func (r *RegisterCore0intrenaType) GetCore0spspillmaxintrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrenaFieldCore0spspillmaxintrenaMask) != 0
}

// SetCore0spspillmaxintrena Core0 stackpoint underflow monitor interrupt enable
func (r *RegisterCore0intrenaType) SetCore0spspillmaxintrena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0intrenaFieldCore0spspillmaxintrenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0intrenaFieldCore0spspillmaxintrenaMask)
	}
}

const (
	RegisterCore0intrenaFieldCore0iram0exceptionmonitorintrenaShift = 10
	RegisterCore0intrenaFieldCore0iram0exceptionmonitorintrenaMask  = 0x400
)

// GetCore0iram0exceptionmonitorintrena IBUS busy monitor interrupt enable
func (r *RegisterCore0intrenaType) GetCore0iram0exceptionmonitorintrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrenaFieldCore0iram0exceptionmonitorintrenaMask) != 0
}

// SetCore0iram0exceptionmonitorintrena IBUS busy monitor interrupt enable
func (r *RegisterCore0intrenaType) SetCore0iram0exceptionmonitorintrena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0intrenaFieldCore0iram0exceptionmonitorintrenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0intrenaFieldCore0iram0exceptionmonitorintrenaMask)
	}
}

const (
	RegisterCore0intrenaFieldCore0dram0exceptionmonitorintrenaShift = 11
	RegisterCore0intrenaFieldCore0dram0exceptionmonitorintrenaMask  = 0x800
)

// GetCore0dram0exceptionmonitorintrena DBUS busy monitor interrupt enbale
func (r *RegisterCore0intrenaType) GetCore0dram0exceptionmonitorintrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrenaFieldCore0dram0exceptionmonitorintrenaMask) != 0
}

// SetCore0dram0exceptionmonitorintrena DBUS busy monitor interrupt enbale
func (r *RegisterCore0intrenaType) SetCore0dram0exceptionmonitorintrena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0intrenaFieldCore0dram0exceptionmonitorintrenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0intrenaFieldCore0dram0exceptionmonitorintrenaMask)
	}
}

// RegisterCore0intrclrType core0 monitor interrupt clr register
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

// GetCore0areadram00rdclr Core0 dram0 area0 read monitor interrupt clr
func (r *RegisterCore0intrclrType) GetCore0areadram00rdclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrclrFieldCore0areadram00rdclrMask) != 0
}

// SetCore0areadram00rdclr Core0 dram0 area0 read monitor interrupt clr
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

// GetCore0areadram00wrclr Core0 dram0 area0 write monitor interrupt clr
func (r *RegisterCore0intrclrType) GetCore0areadram00wrclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrclrFieldCore0areadram00wrclrMask) != 0
}

// SetCore0areadram00wrclr Core0 dram0 area0 write monitor interrupt clr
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

// GetCore0areadram01rdclr Core0 dram0 area1 read monitor interrupt clr
func (r *RegisterCore0intrclrType) GetCore0areadram01rdclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrclrFieldCore0areadram01rdclrMask) != 0
}

// SetCore0areadram01rdclr Core0 dram0 area1 read monitor interrupt clr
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

// GetCore0areadram01wrclr Core0 dram0 area1 write monitor interrupt clr
func (r *RegisterCore0intrclrType) GetCore0areadram01wrclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrclrFieldCore0areadram01wrclrMask) != 0
}

// SetCore0areadram01wrclr Core0 dram0 area1 write monitor interrupt clr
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

// GetCore0areapif0rdclr Core0 PIF area0 read monitor interrupt clr
func (r *RegisterCore0intrclrType) GetCore0areapif0rdclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrclrFieldCore0areapif0rdclrMask) != 0
}

// SetCore0areapif0rdclr Core0 PIF area0 read monitor interrupt clr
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

// GetCore0areapif0wrclr Core0 PIF area0 write monitor interrupt clr
func (r *RegisterCore0intrclrType) GetCore0areapif0wrclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrclrFieldCore0areapif0wrclrMask) != 0
}

// SetCore0areapif0wrclr Core0 PIF area0 write monitor interrupt clr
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

// GetCore0areapif1rdclr Core0 PIF area1 read monitor interrupt clr
func (r *RegisterCore0intrclrType) GetCore0areapif1rdclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrclrFieldCore0areapif1rdclrMask) != 0
}

// SetCore0areapif1rdclr Core0 PIF area1 read monitor interrupt clr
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

// GetCore0areapif1wrclr Core0 PIF area1 write monitor interrupt clr
func (r *RegisterCore0intrclrType) GetCore0areapif1wrclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrclrFieldCore0areapif1wrclrMask) != 0
}

// SetCore0areapif1wrclr Core0 PIF area1 write monitor interrupt clr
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

// GetCore0spspillminclr Core0 stackpoint overflow monitor interrupt clr
func (r *RegisterCore0intrclrType) GetCore0spspillminclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrclrFieldCore0spspillminclrMask) != 0
}

// SetCore0spspillminclr Core0 stackpoint overflow monitor interrupt clr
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

// GetCore0spspillmaxclr Core0 stackpoint underflow monitor interrupt clr
func (r *RegisterCore0intrclrType) GetCore0spspillmaxclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrclrFieldCore0spspillmaxclrMask) != 0
}

// SetCore0spspillmaxclr Core0 stackpoint underflow monitor interrupt clr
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

// GetCore0iram0exceptionmonitorclr IBUS busy monitor interrupt clr
func (r *RegisterCore0intrclrType) GetCore0iram0exceptionmonitorclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrclrFieldCore0iram0exceptionmonitorclrMask) != 0
}

// SetCore0iram0exceptionmonitorclr IBUS busy monitor interrupt clr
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

// GetCore0dram0exceptionmonitorclr DBUS busy monitor interrupt clr
func (r *RegisterCore0intrclrType) GetCore0dram0exceptionmonitorclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0intrclrFieldCore0dram0exceptionmonitorclrMask) != 0
}

// SetCore0dram0exceptionmonitorclr DBUS busy monitor interrupt clr
func (r *RegisterCore0intrclrType) SetCore0dram0exceptionmonitorclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0intrclrFieldCore0dram0exceptionmonitorclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0intrclrFieldCore0dram0exceptionmonitorclrMask)
	}
}

// RegisterCore0areadram00minType core0 dram0 region0 addr configuration register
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

// GetCore0areadram00min Core0 dram0 region0 start addr
func (r *RegisterCore0areadram00minType) GetCore0areadram00min() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0areadram00minFieldCore0areadram00minMask) >> RegisterCore0areadram00minFieldCore0areadram00minShift)
}

// SetCore0areadram00min Core0 dram0 region0 start addr
func (r *RegisterCore0areadram00minType) SetCore0areadram00min(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0areadram00minFieldCore0areadram00minMask)|(uint32(value)<<RegisterCore0areadram00minFieldCore0areadram00minShift))
}

// RegisterCore0areadram00maxType core0 dram0 region0 addr configuration register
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

// GetCore0areadram00max Core0 dram0 region0 end addr
func (r *RegisterCore0areadram00maxType) GetCore0areadram00max() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0areadram00maxFieldCore0areadram00maxMask) >> RegisterCore0areadram00maxFieldCore0areadram00maxShift)
}

// SetCore0areadram00max Core0 dram0 region0 end addr
func (r *RegisterCore0areadram00maxType) SetCore0areadram00max(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0areadram00maxFieldCore0areadram00maxMask)|(uint32(value)<<RegisterCore0areadram00maxFieldCore0areadram00maxShift))
}

// RegisterCore0areadram01minType core0 dram0 region1 addr configuration register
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

// GetCore0areadram01min Core0 dram0 region1 start addr
func (r *RegisterCore0areadram01minType) GetCore0areadram01min() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0areadram01minFieldCore0areadram01minMask) >> RegisterCore0areadram01minFieldCore0areadram01minShift)
}

// SetCore0areadram01min Core0 dram0 region1 start addr
func (r *RegisterCore0areadram01minType) SetCore0areadram01min(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0areadram01minFieldCore0areadram01minMask)|(uint32(value)<<RegisterCore0areadram01minFieldCore0areadram01minShift))
}

// RegisterCore0areadram01maxType core0 dram0 region1 addr configuration register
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

// GetCore0areadram01max Core0 dram0 region1 end addr
func (r *RegisterCore0areadram01maxType) GetCore0areadram01max() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0areadram01maxFieldCore0areadram01maxMask) >> RegisterCore0areadram01maxFieldCore0areadram01maxShift)
}

// SetCore0areadram01max Core0 dram0 region1 end addr
func (r *RegisterCore0areadram01maxType) SetCore0areadram01max(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0areadram01maxFieldCore0areadram01maxMask)|(uint32(value)<<RegisterCore0areadram01maxFieldCore0areadram01maxShift))
}

// RegisterCore0areapif0minType core0 PIF region0 addr configuration register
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

// GetCore0areapif0min Core0 PIF region0 start addr
func (r *RegisterCore0areapif0minType) GetCore0areapif0min() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0areapif0minFieldCore0areapif0minMask) >> RegisterCore0areapif0minFieldCore0areapif0minShift)
}

// SetCore0areapif0min Core0 PIF region0 start addr
func (r *RegisterCore0areapif0minType) SetCore0areapif0min(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0areapif0minFieldCore0areapif0minMask)|(uint32(value)<<RegisterCore0areapif0minFieldCore0areapif0minShift))
}

// RegisterCore0areapif0maxType core0 PIF region0 addr configuration register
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

// GetCore0areapif0max Core0 PIF region0 end addr
func (r *RegisterCore0areapif0maxType) GetCore0areapif0max() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0areapif0maxFieldCore0areapif0maxMask) >> RegisterCore0areapif0maxFieldCore0areapif0maxShift)
}

// SetCore0areapif0max Core0 PIF region0 end addr
func (r *RegisterCore0areapif0maxType) SetCore0areapif0max(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0areapif0maxFieldCore0areapif0maxMask)|(uint32(value)<<RegisterCore0areapif0maxFieldCore0areapif0maxShift))
}

// RegisterCore0areapif1minType core0 PIF region1 addr configuration register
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

// GetCore0areapif1min Core0 PIF region1 start addr
func (r *RegisterCore0areapif1minType) GetCore0areapif1min() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0areapif1minFieldCore0areapif1minMask) >> RegisterCore0areapif1minFieldCore0areapif1minShift)
}

// SetCore0areapif1min Core0 PIF region1 start addr
func (r *RegisterCore0areapif1minType) SetCore0areapif1min(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0areapif1minFieldCore0areapif1minMask)|(uint32(value)<<RegisterCore0areapif1minFieldCore0areapif1minShift))
}

// RegisterCore0areapif1maxType core0 PIF region1 addr configuration register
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

// GetCore0areapif1max Core0 PIF region1 end addr
func (r *RegisterCore0areapif1maxType) GetCore0areapif1max() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0areapif1maxFieldCore0areapif1maxMask) >> RegisterCore0areapif1maxFieldCore0areapif1maxShift)
}

// SetCore0areapif1max Core0 PIF region1 end addr
func (r *RegisterCore0areapif1maxType) SetCore0areapif1max(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0areapif1maxFieldCore0areapif1maxMask)|(uint32(value)<<RegisterCore0areapif1maxFieldCore0areapif1maxShift))
}

// RegisterCore0areaspType core0 area sp status register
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

// GetCore0areasp the stackpointer when first touch region monitor interrupt
func (r *RegisterCore0areaspType) GetCore0areasp() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0areaspFieldCore0areaspMask) >> RegisterCore0areaspFieldCore0areaspShift)
}

// RegisterCore0areapcType core0 area pc status register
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

// GetCore0areapc the PC when first touch region monitor interrupt
func (r *RegisterCore0areapcType) GetCore0areapc() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0areapcFieldCore0areapcMask) >> RegisterCore0areapcFieldCore0areapcShift)
}

// RegisterCore0spunstableType core0 sp unstable configuration register
type RegisterCore0spunstableType uint32

func (r *RegisterCore0spunstableType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0spunstableType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0spunstableType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0spunstableType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0spunstableType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0spunstableFieldCore0spunstableShift = 0
	RegisterCore0spunstableFieldCore0spunstableMask  = 0xff
)

// GetCore0spunstable unstable period when window change,during this period no check stackpointer
func (r *RegisterCore0spunstableType) GetCore0spunstable() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0spunstableFieldCore0spunstableMask) >> RegisterCore0spunstableFieldCore0spunstableShift)
}

// SetCore0spunstable unstable period when window change,during this period no check stackpointer
func (r *RegisterCore0spunstableType) SetCore0spunstable(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0spunstableFieldCore0spunstableMask)|(uint32(value)<<RegisterCore0spunstableFieldCore0spunstableShift))
}

// RegisterCore0spminType core0 sp region configuration regsiter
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

// GetCore0spmin stack min value
func (r *RegisterCore0spminType) GetCore0spmin() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0spminFieldCore0spminMask) >> RegisterCore0spminFieldCore0spminShift)
}

// SetCore0spmin stack min value
func (r *RegisterCore0spminType) SetCore0spmin(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0spminFieldCore0spminMask)|(uint32(value)<<RegisterCore0spminFieldCore0spminShift))
}

// RegisterCore0spmaxType core0 sp region configuration regsiter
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

// GetCore0spmax stack max value
func (r *RegisterCore0spmaxType) GetCore0spmax() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0spmaxFieldCore0spmaxMask) >> RegisterCore0spmaxFieldCore0spmaxShift)
}

// SetCore0spmax stack max value
func (r *RegisterCore0spmaxType) SetCore0spmax(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0spmaxFieldCore0spmaxMask)|(uint32(value)<<RegisterCore0spmaxFieldCore0spmaxShift))
}

// RegisterCore0sppcType core0 sp pc status register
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

// GetCore0sppc the PC when first touch stack monitor interrupt
func (r *RegisterCore0sppcType) GetCore0sppc() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0sppcFieldCore0sppcMask) >> RegisterCore0sppcFieldCore0sppcShift)
}

// RegisterCore0rcdpdebugenableType core0 pdebug configuration register
type RegisterCore0rcdpdebugenableType uint32

func (r *RegisterCore0rcdpdebugenableType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0rcdpdebugenableType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0rcdpdebugenableType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0rcdpdebugenableType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0rcdpdebugenableType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0rcdpdebugenableFieldCore0rcdpdebugenableShift = 0
	RegisterCore0rcdpdebugenableFieldCore0rcdpdebugenableMask  = 0x1
)

// GetCore0rcdpdebugenable Core0 Pdebugenable,set 1 to open core0 Pdebug interface,then can get core0 PC
func (r *RegisterCore0rcdpdebugenableType) GetCore0rcdpdebugenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0rcdpdebugenableFieldCore0rcdpdebugenableMask) != 0
}

// SetCore0rcdpdebugenable Core0 Pdebugenable,set 1 to open core0 Pdebug interface,then can get core0 PC
func (r *RegisterCore0rcdpdebugenableType) SetCore0rcdpdebugenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0rcdpdebugenableFieldCore0rcdpdebugenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0rcdpdebugenableFieldCore0rcdpdebugenableMask)
	}
}

// RegisterCore0rcdrecordingType core0 pdebug status register
type RegisterCore0rcdrecordingType uint32

func (r *RegisterCore0rcdrecordingType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0rcdrecordingType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0rcdrecordingType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0rcdrecordingType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0rcdrecordingType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0rcdrecordingFieldCore0rcdrecordingShift = 0
	RegisterCore0rcdrecordingFieldCore0rcdrecordingMask  = 0x1
)

// GetCore0rcdrecording Pdebug record enable,set 1 to record core0 pdebug interface signal
func (r *RegisterCore0rcdrecordingType) GetCore0rcdrecording() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0rcdrecordingFieldCore0rcdrecordingMask) != 0
}

// SetCore0rcdrecording Pdebug record enable,set 1 to record core0 pdebug interface signal
func (r *RegisterCore0rcdrecordingType) SetCore0rcdrecording(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0rcdrecordingFieldCore0rcdrecordingMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0rcdrecordingFieldCore0rcdrecordingMask)
	}
}

// RegisterCore0rcdpdebuginstType core0 pdebug status register
type RegisterCore0rcdpdebuginstType uint32

func (r *RegisterCore0rcdpdebuginstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0rcdpdebuginstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0rcdpdebuginstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0rcdpdebuginstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0rcdpdebuginstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0rcdpdebuginstFieldCore0rcdpdebuginstShift = 0
	RegisterCore0rcdpdebuginstFieldCore0rcdpdebuginstMask  = 0xffffffff
)

// GetCore0rcdpdebuginst core0 pdebuginst
func (r *RegisterCore0rcdpdebuginstType) GetCore0rcdpdebuginst() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0rcdpdebuginstFieldCore0rcdpdebuginstMask) >> RegisterCore0rcdpdebuginstFieldCore0rcdpdebuginstShift)
}

// RegisterCore0rcdpdebugstatusType core0 pdebug status register
type RegisterCore0rcdpdebugstatusType uint32

func (r *RegisterCore0rcdpdebugstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0rcdpdebugstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0rcdpdebugstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0rcdpdebugstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0rcdpdebugstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0rcdpdebugstatusFieldCore0rcdpdebugstatusShift = 0
	RegisterCore0rcdpdebugstatusFieldCore0rcdpdebugstatusMask  = 0xff
)

// GetCore0rcdpdebugstatus core0 pdebugstatus
func (r *RegisterCore0rcdpdebugstatusType) GetCore0rcdpdebugstatus() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0rcdpdebugstatusFieldCore0rcdpdebugstatusMask) >> RegisterCore0rcdpdebugstatusFieldCore0rcdpdebugstatusShift)
}

// RegisterCore0rcdpdebugdataType core0 pdebug status register
type RegisterCore0rcdpdebugdataType uint32

func (r *RegisterCore0rcdpdebugdataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0rcdpdebugdataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0rcdpdebugdataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0rcdpdebugdataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0rcdpdebugdataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0rcdpdebugdataFieldCore0rcdpdebugdataShift = 0
	RegisterCore0rcdpdebugdataFieldCore0rcdpdebugdataMask  = 0xffffffff
)

// GetCore0rcdpdebugdata core0_pdebugdata
func (r *RegisterCore0rcdpdebugdataType) GetCore0rcdpdebugdata() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0rcdpdebugdataFieldCore0rcdpdebugdataMask) >> RegisterCore0rcdpdebugdataFieldCore0rcdpdebugdataShift)
}

// RegisterCore0rcdpdebugpcType core0 pdebug status register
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

// GetCore0rcdpdebugpc core0_pdebugPC
func (r *RegisterCore0rcdpdebugpcType) GetCore0rcdpdebugpc() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0rcdpdebugpcFieldCore0rcdpdebugpcMask) >> RegisterCore0rcdpdebugpcFieldCore0rcdpdebugpcShift)
}

// RegisterCore0rcdpdebugls0statType core0 pdebug status register
type RegisterCore0rcdpdebugls0statType uint32

func (r *RegisterCore0rcdpdebugls0statType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0rcdpdebugls0statType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0rcdpdebugls0statType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0rcdpdebugls0statType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0rcdpdebugls0statType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0rcdpdebugls0statFieldCore0rcdpdebugls0statShift = 0
	RegisterCore0rcdpdebugls0statFieldCore0rcdpdebugls0statMask  = 0xffffffff
)

// GetCore0rcdpdebugls0stat core0_pdebug_s0stat
func (r *RegisterCore0rcdpdebugls0statType) GetCore0rcdpdebugls0stat() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0rcdpdebugls0statFieldCore0rcdpdebugls0statMask) >> RegisterCore0rcdpdebugls0statFieldCore0rcdpdebugls0statShift)
}

// RegisterCore0rcdpdebugls0addrType core0 pdebug status register
type RegisterCore0rcdpdebugls0addrType uint32

func (r *RegisterCore0rcdpdebugls0addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0rcdpdebugls0addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0rcdpdebugls0addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0rcdpdebugls0addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0rcdpdebugls0addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0rcdpdebugls0addrFieldCore0rcdpdebugls0addrShift = 0
	RegisterCore0rcdpdebugls0addrFieldCore0rcdpdebugls0addrMask  = 0xffffffff
)

// GetCore0rcdpdebugls0addr core0_pdebug_s0addr
func (r *RegisterCore0rcdpdebugls0addrType) GetCore0rcdpdebugls0addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0rcdpdebugls0addrFieldCore0rcdpdebugls0addrMask) >> RegisterCore0rcdpdebugls0addrFieldCore0rcdpdebugls0addrShift)
}

// RegisterCore0rcdpdebugls0dataType core0 pdebug status register
type RegisterCore0rcdpdebugls0dataType uint32

func (r *RegisterCore0rcdpdebugls0dataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0rcdpdebugls0dataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0rcdpdebugls0dataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0rcdpdebugls0dataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0rcdpdebugls0dataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0rcdpdebugls0dataFieldCore0rcdpdebugls0dataShift = 0
	RegisterCore0rcdpdebugls0dataFieldCore0rcdpdebugls0dataMask  = 0xffffffff
)

// GetCore0rcdpdebugls0data core0_pdebug_s0data
func (r *RegisterCore0rcdpdebugls0dataType) GetCore0rcdpdebugls0data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0rcdpdebugls0dataFieldCore0rcdpdebugls0dataMask) >> RegisterCore0rcdpdebugls0dataFieldCore0rcdpdebugls0dataShift)
}

// RegisterCore0rcdspType core0 pdebug status register
type RegisterCore0rcdspType uint32

func (r *RegisterCore0rcdspType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0rcdspType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0rcdspType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0rcdspType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0rcdspType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0rcdspFieldCore0rcdspShift = 0
	RegisterCore0rcdspFieldCore0rcdspMask  = 0xffffffff
)

// GetCore0rcdsp core0_stack pointer
func (r *RegisterCore0rcdspType) GetCore0rcdsp() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0rcdspFieldCore0rcdspMask) >> RegisterCore0rcdspFieldCore0rcdspShift)
}

// RegisterCore0iram0exceptionmonitor0Type core0 bus busy status regsiter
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

// GetCore0iram0recordingaddr0 The first iram0's addr[25:2] status when trigger IRAM busy interrupt
func (r *RegisterCore0iram0exceptionmonitor0Type) GetCore0iram0recordingaddr0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0iram0exceptionmonitor0FieldCore0iram0recordingaddr0Mask) >> RegisterCore0iram0exceptionmonitor0FieldCore0iram0recordingaddr0Shift)
}

const (
	RegisterCore0iram0exceptionmonitor0FieldCore0iram0recordingwr0Shift = 24
	RegisterCore0iram0exceptionmonitor0FieldCore0iram0recordingwr0Mask  = 0x1000000
)

// GetCore0iram0recordingwr0 The first iram0's wr status when trigger IRAM busy interrupt
func (r *RegisterCore0iram0exceptionmonitor0Type) GetCore0iram0recordingwr0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0iram0exceptionmonitor0FieldCore0iram0recordingwr0Mask) != 0
}

const (
	RegisterCore0iram0exceptionmonitor0FieldCore0iram0recordingloadstore0Shift = 25
	RegisterCore0iram0exceptionmonitor0FieldCore0iram0recordingloadstore0Mask  = 0x2000000
)

// GetCore0iram0recordingloadstore0 The first iram0's loadstore status when trigger IRAM busy interrupt
func (r *RegisterCore0iram0exceptionmonitor0Type) GetCore0iram0recordingloadstore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0iram0exceptionmonitor0FieldCore0iram0recordingloadstore0Mask) != 0
}

// RegisterCore0iram0exceptionmonitor1Type core0 bus busy status regsiter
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

// GetCore0iram0recordingaddr1 The second iram0's addr[25:2] status when trigger IRAM busy interrupt
func (r *RegisterCore0iram0exceptionmonitor1Type) GetCore0iram0recordingaddr1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0iram0exceptionmonitor1FieldCore0iram0recordingaddr1Mask) >> RegisterCore0iram0exceptionmonitor1FieldCore0iram0recordingaddr1Shift)
}

const (
	RegisterCore0iram0exceptionmonitor1FieldCore0iram0recordingwr1Shift = 24
	RegisterCore0iram0exceptionmonitor1FieldCore0iram0recordingwr1Mask  = 0x1000000
)

// GetCore0iram0recordingwr1 The second iram0's wr status when trigger IRAM busy interrupt
func (r *RegisterCore0iram0exceptionmonitor1Type) GetCore0iram0recordingwr1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0iram0exceptionmonitor1FieldCore0iram0recordingwr1Mask) != 0
}

const (
	RegisterCore0iram0exceptionmonitor1FieldCore0iram0recordingloadstore1Shift = 25
	RegisterCore0iram0exceptionmonitor1FieldCore0iram0recordingloadstore1Mask  = 0x2000000
)

// GetCore0iram0recordingloadstore1 The second iram0's loadstore status when trigger IRAM busy interrupt
func (r *RegisterCore0iram0exceptionmonitor1Type) GetCore0iram0recordingloadstore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0iram0exceptionmonitor1FieldCore0iram0recordingloadstore1Mask) != 0
}

// RegisterCore0dram0exceptionmonitor0Type core0 bus busy status regsiter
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
	RegisterCore0dram0exceptionmonitor0FieldCore0dram0recordingaddr0Mask  = 0x3fffff
)

// GetCore0dram0recordingaddr0 The first dram0's addr[25:4] status when trigger DRAM busy interrupt
func (r *RegisterCore0dram0exceptionmonitor0Type) GetCore0dram0recordingaddr0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0dram0exceptionmonitor0FieldCore0dram0recordingaddr0Mask) >> RegisterCore0dram0exceptionmonitor0FieldCore0dram0recordingaddr0Shift)
}

const (
	RegisterCore0dram0exceptionmonitor0FieldCore0dram0recordingwr0Shift = 22
	RegisterCore0dram0exceptionmonitor0FieldCore0dram0recordingwr0Mask  = 0x400000
)

// GetCore0dram0recordingwr0 The first dram0's wr status when trigger DRAM busy interrupt
func (r *RegisterCore0dram0exceptionmonitor0Type) GetCore0dram0recordingwr0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0dram0exceptionmonitor0FieldCore0dram0recordingwr0Mask) != 0
}

// RegisterCore0dram0exceptionmonitor1Type core0 bus busy status regsiter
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
	RegisterCore0dram0exceptionmonitor1FieldCore0dram0recordingbyteen0Shift = 0
	RegisterCore0dram0exceptionmonitor1FieldCore0dram0recordingbyteen0Mask  = 0xffff
)

// GetCore0dram0recordingbyteen0 The first dram0's byteen status when trigger DRAM busy interrupt
func (r *RegisterCore0dram0exceptionmonitor1Type) GetCore0dram0recordingbyteen0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCore0dram0exceptionmonitor1FieldCore0dram0recordingbyteen0Mask) >> RegisterCore0dram0exceptionmonitor1FieldCore0dram0recordingbyteen0Shift)
}

// RegisterCore0dram0exceptionmonitor2Type core0 bus busy status regsiter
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
	RegisterCore0dram0exceptionmonitor2FieldCore0dram0recordingpc0Shift = 0
	RegisterCore0dram0exceptionmonitor2FieldCore0dram0recordingpc0Mask  = 0xffffffff
)

// GetCore0dram0recordingpc0 The first dram0's PC status when trigger DRAM busy interrupt
func (r *RegisterCore0dram0exceptionmonitor2Type) GetCore0dram0recordingpc0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0dram0exceptionmonitor2FieldCore0dram0recordingpc0Mask) >> RegisterCore0dram0exceptionmonitor2FieldCore0dram0recordingpc0Shift)
}

// RegisterCore0dram0exceptionmonitor3Type core0 bus busy status regsiter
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
	RegisterCore0dram0exceptionmonitor3FieldCore0dram0recordingaddr1Shift = 0
	RegisterCore0dram0exceptionmonitor3FieldCore0dram0recordingaddr1Mask  = 0x3fffff
)

// GetCore0dram0recordingaddr1 The second dram0's addr[25:4] status when trigger DRAM busy interrupt
func (r *RegisterCore0dram0exceptionmonitor3Type) GetCore0dram0recordingaddr1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0dram0exceptionmonitor3FieldCore0dram0recordingaddr1Mask) >> RegisterCore0dram0exceptionmonitor3FieldCore0dram0recordingaddr1Shift)
}

const (
	RegisterCore0dram0exceptionmonitor3FieldCore0dram0recordingwr1Shift = 22
	RegisterCore0dram0exceptionmonitor3FieldCore0dram0recordingwr1Mask  = 0x400000
)

// GetCore0dram0recordingwr1 The second dram0's wr status when trigger DRAM busy interrupt
func (r *RegisterCore0dram0exceptionmonitor3Type) GetCore0dram0recordingwr1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0dram0exceptionmonitor3FieldCore0dram0recordingwr1Mask) != 0
}

// RegisterCore0dram0exceptionmonitor4Type core0 bus busy configuration regsiter
type RegisterCore0dram0exceptionmonitor4Type uint32

func (r *RegisterCore0dram0exceptionmonitor4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0dram0exceptionmonitor4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0dram0exceptionmonitor4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0dram0exceptionmonitor4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0dram0exceptionmonitor4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0dram0exceptionmonitor4FieldCore0dram0recordingbyteen1Shift = 0
	RegisterCore0dram0exceptionmonitor4FieldCore0dram0recordingbyteen1Mask  = 0xffff
)

// GetCore0dram0recordingbyteen1 The second dram0's byteen status when trigger DRAM busy interrupt
func (r *RegisterCore0dram0exceptionmonitor4Type) GetCore0dram0recordingbyteen1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCore0dram0exceptionmonitor4FieldCore0dram0recordingbyteen1Mask) >> RegisterCore0dram0exceptionmonitor4FieldCore0dram0recordingbyteen1Shift)
}

// RegisterCore0dram0exceptionmonitor5Type core0 bus busy configuration regsiter
type RegisterCore0dram0exceptionmonitor5Type uint32

func (r *RegisterCore0dram0exceptionmonitor5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0dram0exceptionmonitor5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0dram0exceptionmonitor5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0dram0exceptionmonitor5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0dram0exceptionmonitor5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0dram0exceptionmonitor5FieldCore0dram0recordingpc1Shift = 0
	RegisterCore0dram0exceptionmonitor5FieldCore0dram0recordingpc1Mask  = 0xffffffff
)

// GetCore0dram0recordingpc1 The second dram0's PC status when trigger DRAM busy interrupt
func (r *RegisterCore0dram0exceptionmonitor5Type) GetCore0dram0recordingpc1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0dram0exceptionmonitor5FieldCore0dram0recordingpc1Mask) >> RegisterCore0dram0exceptionmonitor5FieldCore0dram0recordingpc1Shift)
}

// RegisterCore1montrenaType Core1 monitor enable configuration register
type RegisterCore1montrenaType uint32

func (r *RegisterCore1montrenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1montrenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1montrenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1montrenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1montrenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1montrenaFieldCore1areadram00rdenaShift = 0
	RegisterCore1montrenaFieldCore1areadram00rdenaMask  = 0x1
)

// GetCore1areadram00rdena Core1 dram0 area0 read monitor enable
func (r *RegisterCore1montrenaType) GetCore1areadram00rdena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1montrenaFieldCore1areadram00rdenaMask) != 0
}

// SetCore1areadram00rdena Core1 dram0 area0 read monitor enable
func (r *RegisterCore1montrenaType) SetCore1areadram00rdena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1montrenaFieldCore1areadram00rdenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1montrenaFieldCore1areadram00rdenaMask)
	}
}

const (
	RegisterCore1montrenaFieldCore1areadram00wrenaShift = 1
	RegisterCore1montrenaFieldCore1areadram00wrenaMask  = 0x2
)

// GetCore1areadram00wrena Core1 dram0 area0 write monitor enable
func (r *RegisterCore1montrenaType) GetCore1areadram00wrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1montrenaFieldCore1areadram00wrenaMask) != 0
}

// SetCore1areadram00wrena Core1 dram0 area0 write monitor enable
func (r *RegisterCore1montrenaType) SetCore1areadram00wrena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1montrenaFieldCore1areadram00wrenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1montrenaFieldCore1areadram00wrenaMask)
	}
}

const (
	RegisterCore1montrenaFieldCore1areadram01rdenaShift = 2
	RegisterCore1montrenaFieldCore1areadram01rdenaMask  = 0x4
)

// GetCore1areadram01rdena Core1 dram0 area1 read monitor enable
func (r *RegisterCore1montrenaType) GetCore1areadram01rdena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1montrenaFieldCore1areadram01rdenaMask) != 0
}

// SetCore1areadram01rdena Core1 dram0 area1 read monitor enable
func (r *RegisterCore1montrenaType) SetCore1areadram01rdena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1montrenaFieldCore1areadram01rdenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1montrenaFieldCore1areadram01rdenaMask)
	}
}

const (
	RegisterCore1montrenaFieldCore1areadram01wrenaShift = 3
	RegisterCore1montrenaFieldCore1areadram01wrenaMask  = 0x8
)

// GetCore1areadram01wrena Core1 dram0 area1 write monitor enable
func (r *RegisterCore1montrenaType) GetCore1areadram01wrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1montrenaFieldCore1areadram01wrenaMask) != 0
}

// SetCore1areadram01wrena Core1 dram0 area1 write monitor enable
func (r *RegisterCore1montrenaType) SetCore1areadram01wrena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1montrenaFieldCore1areadram01wrenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1montrenaFieldCore1areadram01wrenaMask)
	}
}

const (
	RegisterCore1montrenaFieldCore1areapif0rdenaShift = 4
	RegisterCore1montrenaFieldCore1areapif0rdenaMask  = 0x10
)

// GetCore1areapif0rdena Core1 PIF area0 read monitor enable
func (r *RegisterCore1montrenaType) GetCore1areapif0rdena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1montrenaFieldCore1areapif0rdenaMask) != 0
}

// SetCore1areapif0rdena Core1 PIF area0 read monitor enable
func (r *RegisterCore1montrenaType) SetCore1areapif0rdena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1montrenaFieldCore1areapif0rdenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1montrenaFieldCore1areapif0rdenaMask)
	}
}

const (
	RegisterCore1montrenaFieldCore1areapif0wrenaShift = 5
	RegisterCore1montrenaFieldCore1areapif0wrenaMask  = 0x20
)

// GetCore1areapif0wrena Core1 PIF area0 write monitor enable
func (r *RegisterCore1montrenaType) GetCore1areapif0wrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1montrenaFieldCore1areapif0wrenaMask) != 0
}

// SetCore1areapif0wrena Core1 PIF area0 write monitor enable
func (r *RegisterCore1montrenaType) SetCore1areapif0wrena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1montrenaFieldCore1areapif0wrenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1montrenaFieldCore1areapif0wrenaMask)
	}
}

const (
	RegisterCore1montrenaFieldCore1areapif1rdenaShift = 6
	RegisterCore1montrenaFieldCore1areapif1rdenaMask  = 0x40
)

// GetCore1areapif1rdena Core1 PIF area1 read monitor enable
func (r *RegisterCore1montrenaType) GetCore1areapif1rdena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1montrenaFieldCore1areapif1rdenaMask) != 0
}

// SetCore1areapif1rdena Core1 PIF area1 read monitor enable
func (r *RegisterCore1montrenaType) SetCore1areapif1rdena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1montrenaFieldCore1areapif1rdenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1montrenaFieldCore1areapif1rdenaMask)
	}
}

const (
	RegisterCore1montrenaFieldCore1areapif1wrenaShift = 7
	RegisterCore1montrenaFieldCore1areapif1wrenaMask  = 0x80
)

// GetCore1areapif1wrena Core1 PIF area1 write monitor enable
func (r *RegisterCore1montrenaType) GetCore1areapif1wrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1montrenaFieldCore1areapif1wrenaMask) != 0
}

// SetCore1areapif1wrena Core1 PIF area1 write monitor enable
func (r *RegisterCore1montrenaType) SetCore1areapif1wrena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1montrenaFieldCore1areapif1wrenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1montrenaFieldCore1areapif1wrenaMask)
	}
}

const (
	RegisterCore1montrenaFieldCore1spspillminenaShift = 8
	RegisterCore1montrenaFieldCore1spspillminenaMask  = 0x100
)

// GetCore1spspillminena Core1 stackpoint overflow monitor enable
func (r *RegisterCore1montrenaType) GetCore1spspillminena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1montrenaFieldCore1spspillminenaMask) != 0
}

// SetCore1spspillminena Core1 stackpoint overflow monitor enable
func (r *RegisterCore1montrenaType) SetCore1spspillminena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1montrenaFieldCore1spspillminenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1montrenaFieldCore1spspillminenaMask)
	}
}

const (
	RegisterCore1montrenaFieldCore1spspillmaxenaShift = 9
	RegisterCore1montrenaFieldCore1spspillmaxenaMask  = 0x200
)

// GetCore1spspillmaxena Core1 stackpoint underflow monitor enable
func (r *RegisterCore1montrenaType) GetCore1spspillmaxena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1montrenaFieldCore1spspillmaxenaMask) != 0
}

// SetCore1spspillmaxena Core1 stackpoint underflow monitor enable
func (r *RegisterCore1montrenaType) SetCore1spspillmaxena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1montrenaFieldCore1spspillmaxenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1montrenaFieldCore1spspillmaxenaMask)
	}
}

const (
	RegisterCore1montrenaFieldCore1iram0exceptionmonitorenaShift = 10
	RegisterCore1montrenaFieldCore1iram0exceptionmonitorenaMask  = 0x400
)

// GetCore1iram0exceptionmonitorena IBUS busy monitor enable
func (r *RegisterCore1montrenaType) GetCore1iram0exceptionmonitorena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1montrenaFieldCore1iram0exceptionmonitorenaMask) != 0
}

// SetCore1iram0exceptionmonitorena IBUS busy monitor enable
func (r *RegisterCore1montrenaType) SetCore1iram0exceptionmonitorena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1montrenaFieldCore1iram0exceptionmonitorenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1montrenaFieldCore1iram0exceptionmonitorenaMask)
	}
}

const (
	RegisterCore1montrenaFieldCore1dram0exceptionmonitorenaShift = 11
	RegisterCore1montrenaFieldCore1dram0exceptionmonitorenaMask  = 0x800
)

// GetCore1dram0exceptionmonitorena DBUS busy monitor enbale
func (r *RegisterCore1montrenaType) GetCore1dram0exceptionmonitorena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1montrenaFieldCore1dram0exceptionmonitorenaMask) != 0
}

// SetCore1dram0exceptionmonitorena DBUS busy monitor enbale
func (r *RegisterCore1montrenaType) SetCore1dram0exceptionmonitorena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1montrenaFieldCore1dram0exceptionmonitorenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1montrenaFieldCore1dram0exceptionmonitorenaMask)
	}
}

// RegisterCore1intrrawType Core1 monitor interrupt status register
type RegisterCore1intrrawType uint32

func (r *RegisterCore1intrrawType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1intrrawType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1intrrawType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1intrrawType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1intrrawType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1intrrawFieldCore1areadram00rdrawShift = 0
	RegisterCore1intrrawFieldCore1areadram00rdrawMask  = 0x1
)

// GetCore1areadram00rdraw Core1 dram0 area0 read monitor interrupt status
func (r *RegisterCore1intrrawType) GetCore1areadram00rdraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1intrrawFieldCore1areadram00rdrawMask) != 0
}

const (
	RegisterCore1intrrawFieldCore1areadram00wrrawShift = 1
	RegisterCore1intrrawFieldCore1areadram00wrrawMask  = 0x2
)

// GetCore1areadram00wrraw Core1 dram0 area0 write monitor interrupt status
func (r *RegisterCore1intrrawType) GetCore1areadram00wrraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1intrrawFieldCore1areadram00wrrawMask) != 0
}

const (
	RegisterCore1intrrawFieldCore1areadram01rdrawShift = 2
	RegisterCore1intrrawFieldCore1areadram01rdrawMask  = 0x4
)

// GetCore1areadram01rdraw Core1 dram0 area1 read monitor interrupt status
func (r *RegisterCore1intrrawType) GetCore1areadram01rdraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1intrrawFieldCore1areadram01rdrawMask) != 0
}

const (
	RegisterCore1intrrawFieldCore1areadram01wrrawShift = 3
	RegisterCore1intrrawFieldCore1areadram01wrrawMask  = 0x8
)

// GetCore1areadram01wrraw Core1 dram0 area1 write monitor interrupt status
func (r *RegisterCore1intrrawType) GetCore1areadram01wrraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1intrrawFieldCore1areadram01wrrawMask) != 0
}

const (
	RegisterCore1intrrawFieldCore1areapif0rdrawShift = 4
	RegisterCore1intrrawFieldCore1areapif0rdrawMask  = 0x10
)

// GetCore1areapif0rdraw Core1 PIF area0 read monitor interrupt status
func (r *RegisterCore1intrrawType) GetCore1areapif0rdraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1intrrawFieldCore1areapif0rdrawMask) != 0
}

const (
	RegisterCore1intrrawFieldCore1areapif0wrrawShift = 5
	RegisterCore1intrrawFieldCore1areapif0wrrawMask  = 0x20
)

// GetCore1areapif0wrraw Core1 PIF area0 write monitor interrupt status
func (r *RegisterCore1intrrawType) GetCore1areapif0wrraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1intrrawFieldCore1areapif0wrrawMask) != 0
}

const (
	RegisterCore1intrrawFieldCore1areapif1rdrawShift = 6
	RegisterCore1intrrawFieldCore1areapif1rdrawMask  = 0x40
)

// GetCore1areapif1rdraw Core1 PIF area1 read monitor interrupt status
func (r *RegisterCore1intrrawType) GetCore1areapif1rdraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1intrrawFieldCore1areapif1rdrawMask) != 0
}

const (
	RegisterCore1intrrawFieldCore1areapif1wrrawShift = 7
	RegisterCore1intrrawFieldCore1areapif1wrrawMask  = 0x80
)

// GetCore1areapif1wrraw Core1 PIF area1 write monitor interrupt status
func (r *RegisterCore1intrrawType) GetCore1areapif1wrraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1intrrawFieldCore1areapif1wrrawMask) != 0
}

const (
	RegisterCore1intrrawFieldCore1spspillminrawShift = 8
	RegisterCore1intrrawFieldCore1spspillminrawMask  = 0x100
)

// GetCore1spspillminraw Core1 stackpoint overflow monitor interrupt status
func (r *RegisterCore1intrrawType) GetCore1spspillminraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1intrrawFieldCore1spspillminrawMask) != 0
}

const (
	RegisterCore1intrrawFieldCore1spspillmaxrawShift = 9
	RegisterCore1intrrawFieldCore1spspillmaxrawMask  = 0x200
)

// GetCore1spspillmaxraw Core1 stackpoint underflow monitor interrupt status
func (r *RegisterCore1intrrawType) GetCore1spspillmaxraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1intrrawFieldCore1spspillmaxrawMask) != 0
}

const (
	RegisterCore1intrrawFieldCore1iram0exceptionmonitorrawShift = 10
	RegisterCore1intrrawFieldCore1iram0exceptionmonitorrawMask  = 0x400
)

// GetCore1iram0exceptionmonitorraw IBUS busy monitor interrupt status
func (r *RegisterCore1intrrawType) GetCore1iram0exceptionmonitorraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1intrrawFieldCore1iram0exceptionmonitorrawMask) != 0
}

const (
	RegisterCore1intrrawFieldCore1dram0exceptionmonitorrawShift = 11
	RegisterCore1intrrawFieldCore1dram0exceptionmonitorrawMask  = 0x800
)

// GetCore1dram0exceptionmonitorraw DBUS busy monitor initerrupt status
func (r *RegisterCore1intrrawType) GetCore1dram0exceptionmonitorraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1intrrawFieldCore1dram0exceptionmonitorrawMask) != 0
}

// RegisterCore1intrenaType Core1 monitor interrupt enable register
type RegisterCore1intrenaType uint32

func (r *RegisterCore1intrenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1intrenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1intrenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1intrenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1intrenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1intrenaFieldCore1areadram00rdintrenaShift = 0
	RegisterCore1intrenaFieldCore1areadram00rdintrenaMask  = 0x1
)

// GetCore1areadram00rdintrena Core1 dram0 area0 read monitor interrupt enable
func (r *RegisterCore1intrenaType) GetCore1areadram00rdintrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1intrenaFieldCore1areadram00rdintrenaMask) != 0
}

// SetCore1areadram00rdintrena Core1 dram0 area0 read monitor interrupt enable
func (r *RegisterCore1intrenaType) SetCore1areadram00rdintrena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1intrenaFieldCore1areadram00rdintrenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1intrenaFieldCore1areadram00rdintrenaMask)
	}
}

const (
	RegisterCore1intrenaFieldCore1areadram00wrintrenaShift = 1
	RegisterCore1intrenaFieldCore1areadram00wrintrenaMask  = 0x2
)

// GetCore1areadram00wrintrena Core1 dram0 area0 write monitor interrupt enable
func (r *RegisterCore1intrenaType) GetCore1areadram00wrintrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1intrenaFieldCore1areadram00wrintrenaMask) != 0
}

// SetCore1areadram00wrintrena Core1 dram0 area0 write monitor interrupt enable
func (r *RegisterCore1intrenaType) SetCore1areadram00wrintrena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1intrenaFieldCore1areadram00wrintrenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1intrenaFieldCore1areadram00wrintrenaMask)
	}
}

const (
	RegisterCore1intrenaFieldCore1areadram01rdintrenaShift = 2
	RegisterCore1intrenaFieldCore1areadram01rdintrenaMask  = 0x4
)

// GetCore1areadram01rdintrena Core1 dram0 area1 read monitor interrupt enable
func (r *RegisterCore1intrenaType) GetCore1areadram01rdintrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1intrenaFieldCore1areadram01rdintrenaMask) != 0
}

// SetCore1areadram01rdintrena Core1 dram0 area1 read monitor interrupt enable
func (r *RegisterCore1intrenaType) SetCore1areadram01rdintrena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1intrenaFieldCore1areadram01rdintrenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1intrenaFieldCore1areadram01rdintrenaMask)
	}
}

const (
	RegisterCore1intrenaFieldCore1areadram01wrintrenaShift = 3
	RegisterCore1intrenaFieldCore1areadram01wrintrenaMask  = 0x8
)

// GetCore1areadram01wrintrena Core1 dram0 area1 write monitor interrupt enable
func (r *RegisterCore1intrenaType) GetCore1areadram01wrintrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1intrenaFieldCore1areadram01wrintrenaMask) != 0
}

// SetCore1areadram01wrintrena Core1 dram0 area1 write monitor interrupt enable
func (r *RegisterCore1intrenaType) SetCore1areadram01wrintrena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1intrenaFieldCore1areadram01wrintrenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1intrenaFieldCore1areadram01wrintrenaMask)
	}
}

const (
	RegisterCore1intrenaFieldCore1areapif0rdintrenaShift = 4
	RegisterCore1intrenaFieldCore1areapif0rdintrenaMask  = 0x10
)

// GetCore1areapif0rdintrena Core1 PIF area0 read monitor interrupt enable
func (r *RegisterCore1intrenaType) GetCore1areapif0rdintrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1intrenaFieldCore1areapif0rdintrenaMask) != 0
}

// SetCore1areapif0rdintrena Core1 PIF area0 read monitor interrupt enable
func (r *RegisterCore1intrenaType) SetCore1areapif0rdintrena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1intrenaFieldCore1areapif0rdintrenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1intrenaFieldCore1areapif0rdintrenaMask)
	}
}

const (
	RegisterCore1intrenaFieldCore1areapif0wrintrenaShift = 5
	RegisterCore1intrenaFieldCore1areapif0wrintrenaMask  = 0x20
)

// GetCore1areapif0wrintrena Core1 PIF area0 write monitor interrupt enable
func (r *RegisterCore1intrenaType) GetCore1areapif0wrintrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1intrenaFieldCore1areapif0wrintrenaMask) != 0
}

// SetCore1areapif0wrintrena Core1 PIF area0 write monitor interrupt enable
func (r *RegisterCore1intrenaType) SetCore1areapif0wrintrena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1intrenaFieldCore1areapif0wrintrenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1intrenaFieldCore1areapif0wrintrenaMask)
	}
}

const (
	RegisterCore1intrenaFieldCore1areapif1rdintrenaShift = 6
	RegisterCore1intrenaFieldCore1areapif1rdintrenaMask  = 0x40
)

// GetCore1areapif1rdintrena Core1 PIF area1 read monitor interrupt enable
func (r *RegisterCore1intrenaType) GetCore1areapif1rdintrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1intrenaFieldCore1areapif1rdintrenaMask) != 0
}

// SetCore1areapif1rdintrena Core1 PIF area1 read monitor interrupt enable
func (r *RegisterCore1intrenaType) SetCore1areapif1rdintrena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1intrenaFieldCore1areapif1rdintrenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1intrenaFieldCore1areapif1rdintrenaMask)
	}
}

const (
	RegisterCore1intrenaFieldCore1areapif1wrintrenaShift = 7
	RegisterCore1intrenaFieldCore1areapif1wrintrenaMask  = 0x80
)

// GetCore1areapif1wrintrena Core1 PIF area1 write monitor interrupt enable
func (r *RegisterCore1intrenaType) GetCore1areapif1wrintrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1intrenaFieldCore1areapif1wrintrenaMask) != 0
}

// SetCore1areapif1wrintrena Core1 PIF area1 write monitor interrupt enable
func (r *RegisterCore1intrenaType) SetCore1areapif1wrintrena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1intrenaFieldCore1areapif1wrintrenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1intrenaFieldCore1areapif1wrintrenaMask)
	}
}

const (
	RegisterCore1intrenaFieldCore1spspillminintrenaShift = 8
	RegisterCore1intrenaFieldCore1spspillminintrenaMask  = 0x100
)

// GetCore1spspillminintrena Core1 stackpoint overflow monitor interrupt enable
func (r *RegisterCore1intrenaType) GetCore1spspillminintrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1intrenaFieldCore1spspillminintrenaMask) != 0
}

// SetCore1spspillminintrena Core1 stackpoint overflow monitor interrupt enable
func (r *RegisterCore1intrenaType) SetCore1spspillminintrena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1intrenaFieldCore1spspillminintrenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1intrenaFieldCore1spspillminintrenaMask)
	}
}

const (
	RegisterCore1intrenaFieldCore1spspillmaxintrenaShift = 9
	RegisterCore1intrenaFieldCore1spspillmaxintrenaMask  = 0x200
)

// GetCore1spspillmaxintrena Core1 stackpoint underflow monitor interrupt enable
func (r *RegisterCore1intrenaType) GetCore1spspillmaxintrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1intrenaFieldCore1spspillmaxintrenaMask) != 0
}

// SetCore1spspillmaxintrena Core1 stackpoint underflow monitor interrupt enable
func (r *RegisterCore1intrenaType) SetCore1spspillmaxintrena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1intrenaFieldCore1spspillmaxintrenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1intrenaFieldCore1spspillmaxintrenaMask)
	}
}

const (
	RegisterCore1intrenaFieldCore1iram0exceptionmonitorintrenaShift = 10
	RegisterCore1intrenaFieldCore1iram0exceptionmonitorintrenaMask  = 0x400
)

// GetCore1iram0exceptionmonitorintrena IBUS busy monitor interrupt enable
func (r *RegisterCore1intrenaType) GetCore1iram0exceptionmonitorintrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1intrenaFieldCore1iram0exceptionmonitorintrenaMask) != 0
}

// SetCore1iram0exceptionmonitorintrena IBUS busy monitor interrupt enable
func (r *RegisterCore1intrenaType) SetCore1iram0exceptionmonitorintrena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1intrenaFieldCore1iram0exceptionmonitorintrenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1intrenaFieldCore1iram0exceptionmonitorintrenaMask)
	}
}

const (
	RegisterCore1intrenaFieldCore1dram0exceptionmonitorintrenaShift = 11
	RegisterCore1intrenaFieldCore1dram0exceptionmonitorintrenaMask  = 0x800
)

// GetCore1dram0exceptionmonitorintrena DBUS busy monitor interrupt enbale
func (r *RegisterCore1intrenaType) GetCore1dram0exceptionmonitorintrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1intrenaFieldCore1dram0exceptionmonitorintrenaMask) != 0
}

// SetCore1dram0exceptionmonitorintrena DBUS busy monitor interrupt enbale
func (r *RegisterCore1intrenaType) SetCore1dram0exceptionmonitorintrena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1intrenaFieldCore1dram0exceptionmonitorintrenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1intrenaFieldCore1dram0exceptionmonitorintrenaMask)
	}
}

// RegisterCore1intrclrType Core1 monitor interrupt clr register
type RegisterCore1intrclrType uint32

func (r *RegisterCore1intrclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1intrclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1intrclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1intrclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1intrclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1intrclrFieldCore1areadram00rdclrShift = 0
	RegisterCore1intrclrFieldCore1areadram00rdclrMask  = 0x1
)

// GetCore1areadram00rdclr Core1 dram0 area0 read monitor interrupt clr
func (r *RegisterCore1intrclrType) GetCore1areadram00rdclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1intrclrFieldCore1areadram00rdclrMask) != 0
}

// SetCore1areadram00rdclr Core1 dram0 area0 read monitor interrupt clr
func (r *RegisterCore1intrclrType) SetCore1areadram00rdclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1intrclrFieldCore1areadram00rdclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1intrclrFieldCore1areadram00rdclrMask)
	}
}

const (
	RegisterCore1intrclrFieldCore1areadram00wrclrShift = 1
	RegisterCore1intrclrFieldCore1areadram00wrclrMask  = 0x2
)

// GetCore1areadram00wrclr Core1 dram0 area0 write monitor interrupt clr
func (r *RegisterCore1intrclrType) GetCore1areadram00wrclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1intrclrFieldCore1areadram00wrclrMask) != 0
}

// SetCore1areadram00wrclr Core1 dram0 area0 write monitor interrupt clr
func (r *RegisterCore1intrclrType) SetCore1areadram00wrclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1intrclrFieldCore1areadram00wrclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1intrclrFieldCore1areadram00wrclrMask)
	}
}

const (
	RegisterCore1intrclrFieldCore1areadram01rdclrShift = 2
	RegisterCore1intrclrFieldCore1areadram01rdclrMask  = 0x4
)

// GetCore1areadram01rdclr Core1 dram0 area1 read monitor interrupt clr
func (r *RegisterCore1intrclrType) GetCore1areadram01rdclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1intrclrFieldCore1areadram01rdclrMask) != 0
}

// SetCore1areadram01rdclr Core1 dram0 area1 read monitor interrupt clr
func (r *RegisterCore1intrclrType) SetCore1areadram01rdclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1intrclrFieldCore1areadram01rdclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1intrclrFieldCore1areadram01rdclrMask)
	}
}

const (
	RegisterCore1intrclrFieldCore1areadram01wrclrShift = 3
	RegisterCore1intrclrFieldCore1areadram01wrclrMask  = 0x8
)

// GetCore1areadram01wrclr Core1 dram0 area1 write monitor interrupt clr
func (r *RegisterCore1intrclrType) GetCore1areadram01wrclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1intrclrFieldCore1areadram01wrclrMask) != 0
}

// SetCore1areadram01wrclr Core1 dram0 area1 write monitor interrupt clr
func (r *RegisterCore1intrclrType) SetCore1areadram01wrclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1intrclrFieldCore1areadram01wrclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1intrclrFieldCore1areadram01wrclrMask)
	}
}

const (
	RegisterCore1intrclrFieldCore1areapif0rdclrShift = 4
	RegisterCore1intrclrFieldCore1areapif0rdclrMask  = 0x10
)

// GetCore1areapif0rdclr Core1 PIF area0 read monitor interrupt clr
func (r *RegisterCore1intrclrType) GetCore1areapif0rdclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1intrclrFieldCore1areapif0rdclrMask) != 0
}

// SetCore1areapif0rdclr Core1 PIF area0 read monitor interrupt clr
func (r *RegisterCore1intrclrType) SetCore1areapif0rdclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1intrclrFieldCore1areapif0rdclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1intrclrFieldCore1areapif0rdclrMask)
	}
}

const (
	RegisterCore1intrclrFieldCore1areapif0wrclrShift = 5
	RegisterCore1intrclrFieldCore1areapif0wrclrMask  = 0x20
)

// GetCore1areapif0wrclr Core1 PIF area0 write monitor interrupt clr
func (r *RegisterCore1intrclrType) GetCore1areapif0wrclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1intrclrFieldCore1areapif0wrclrMask) != 0
}

// SetCore1areapif0wrclr Core1 PIF area0 write monitor interrupt clr
func (r *RegisterCore1intrclrType) SetCore1areapif0wrclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1intrclrFieldCore1areapif0wrclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1intrclrFieldCore1areapif0wrclrMask)
	}
}

const (
	RegisterCore1intrclrFieldCore1areapif1rdclrShift = 6
	RegisterCore1intrclrFieldCore1areapif1rdclrMask  = 0x40
)

// GetCore1areapif1rdclr Core1 PIF area1 read monitor interrupt clr
func (r *RegisterCore1intrclrType) GetCore1areapif1rdclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1intrclrFieldCore1areapif1rdclrMask) != 0
}

// SetCore1areapif1rdclr Core1 PIF area1 read monitor interrupt clr
func (r *RegisterCore1intrclrType) SetCore1areapif1rdclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1intrclrFieldCore1areapif1rdclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1intrclrFieldCore1areapif1rdclrMask)
	}
}

const (
	RegisterCore1intrclrFieldCore1areapif1wrclrShift = 7
	RegisterCore1intrclrFieldCore1areapif1wrclrMask  = 0x80
)

// GetCore1areapif1wrclr Core1 PIF area1 write monitor interrupt clr
func (r *RegisterCore1intrclrType) GetCore1areapif1wrclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1intrclrFieldCore1areapif1wrclrMask) != 0
}

// SetCore1areapif1wrclr Core1 PIF area1 write monitor interrupt clr
func (r *RegisterCore1intrclrType) SetCore1areapif1wrclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1intrclrFieldCore1areapif1wrclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1intrclrFieldCore1areapif1wrclrMask)
	}
}

const (
	RegisterCore1intrclrFieldCore1spspillminclrShift = 8
	RegisterCore1intrclrFieldCore1spspillminclrMask  = 0x100
)

// GetCore1spspillminclr Core1 stackpoint overflow monitor interrupt clr
func (r *RegisterCore1intrclrType) GetCore1spspillminclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1intrclrFieldCore1spspillminclrMask) != 0
}

// SetCore1spspillminclr Core1 stackpoint overflow monitor interrupt clr
func (r *RegisterCore1intrclrType) SetCore1spspillminclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1intrclrFieldCore1spspillminclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1intrclrFieldCore1spspillminclrMask)
	}
}

const (
	RegisterCore1intrclrFieldCore1spspillmaxclrShift = 9
	RegisterCore1intrclrFieldCore1spspillmaxclrMask  = 0x200
)

// GetCore1spspillmaxclr Core1 stackpoint underflow monitor interrupt clr
func (r *RegisterCore1intrclrType) GetCore1spspillmaxclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1intrclrFieldCore1spspillmaxclrMask) != 0
}

// SetCore1spspillmaxclr Core1 stackpoint underflow monitor interrupt clr
func (r *RegisterCore1intrclrType) SetCore1spspillmaxclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1intrclrFieldCore1spspillmaxclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1intrclrFieldCore1spspillmaxclrMask)
	}
}

const (
	RegisterCore1intrclrFieldCore1iram0exceptionmonitorclrShift = 10
	RegisterCore1intrclrFieldCore1iram0exceptionmonitorclrMask  = 0x400
)

// GetCore1iram0exceptionmonitorclr IBUS busy monitor interrupt clr
func (r *RegisterCore1intrclrType) GetCore1iram0exceptionmonitorclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1intrclrFieldCore1iram0exceptionmonitorclrMask) != 0
}

// SetCore1iram0exceptionmonitorclr IBUS busy monitor interrupt clr
func (r *RegisterCore1intrclrType) SetCore1iram0exceptionmonitorclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1intrclrFieldCore1iram0exceptionmonitorclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1intrclrFieldCore1iram0exceptionmonitorclrMask)
	}
}

const (
	RegisterCore1intrclrFieldCore1dram0exceptionmonitorclrShift = 11
	RegisterCore1intrclrFieldCore1dram0exceptionmonitorclrMask  = 0x800
)

// GetCore1dram0exceptionmonitorclr DBUS busy monitor interrupt clr
func (r *RegisterCore1intrclrType) GetCore1dram0exceptionmonitorclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1intrclrFieldCore1dram0exceptionmonitorclrMask) != 0
}

// SetCore1dram0exceptionmonitorclr DBUS busy monitor interrupt clr
func (r *RegisterCore1intrclrType) SetCore1dram0exceptionmonitorclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1intrclrFieldCore1dram0exceptionmonitorclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1intrclrFieldCore1dram0exceptionmonitorclrMask)
	}
}

// RegisterCore1areadram00minType Core1 dram0 region0 addr configuration register
type RegisterCore1areadram00minType uint32

func (r *RegisterCore1areadram00minType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1areadram00minType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1areadram00minType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1areadram00minType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1areadram00minType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1areadram00minFieldCore1areadram00minShift = 0
	RegisterCore1areadram00minFieldCore1areadram00minMask  = 0xffffffff
)

// GetCore1areadram00min Core1 dram0 region0 start addr
func (r *RegisterCore1areadram00minType) GetCore1areadram00min() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1areadram00minFieldCore1areadram00minMask) >> RegisterCore1areadram00minFieldCore1areadram00minShift)
}

// SetCore1areadram00min Core1 dram0 region0 start addr
func (r *RegisterCore1areadram00minType) SetCore1areadram00min(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1areadram00minFieldCore1areadram00minMask)|(uint32(value)<<RegisterCore1areadram00minFieldCore1areadram00minShift))
}

// RegisterCore1areadram00maxType Core1 dram0 region0 addr configuration register
type RegisterCore1areadram00maxType uint32

func (r *RegisterCore1areadram00maxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1areadram00maxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1areadram00maxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1areadram00maxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1areadram00maxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1areadram00maxFieldCore1areadram00maxShift = 0
	RegisterCore1areadram00maxFieldCore1areadram00maxMask  = 0xffffffff
)

// GetCore1areadram00max Core1 dram0 region0 end addr
func (r *RegisterCore1areadram00maxType) GetCore1areadram00max() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1areadram00maxFieldCore1areadram00maxMask) >> RegisterCore1areadram00maxFieldCore1areadram00maxShift)
}

// SetCore1areadram00max Core1 dram0 region0 end addr
func (r *RegisterCore1areadram00maxType) SetCore1areadram00max(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1areadram00maxFieldCore1areadram00maxMask)|(uint32(value)<<RegisterCore1areadram00maxFieldCore1areadram00maxShift))
}

// RegisterCore1areadram01minType Core1 dram0 region1 addr configuration register
type RegisterCore1areadram01minType uint32

func (r *RegisterCore1areadram01minType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1areadram01minType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1areadram01minType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1areadram01minType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1areadram01minType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1areadram01minFieldCore1areadram01minShift = 0
	RegisterCore1areadram01minFieldCore1areadram01minMask  = 0xffffffff
)

// GetCore1areadram01min Core1 dram0 region1 start addr
func (r *RegisterCore1areadram01minType) GetCore1areadram01min() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1areadram01minFieldCore1areadram01minMask) >> RegisterCore1areadram01minFieldCore1areadram01minShift)
}

// SetCore1areadram01min Core1 dram0 region1 start addr
func (r *RegisterCore1areadram01minType) SetCore1areadram01min(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1areadram01minFieldCore1areadram01minMask)|(uint32(value)<<RegisterCore1areadram01minFieldCore1areadram01minShift))
}

// RegisterCore1areadram01maxType Core1 dram0 region1 addr configuration register
type RegisterCore1areadram01maxType uint32

func (r *RegisterCore1areadram01maxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1areadram01maxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1areadram01maxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1areadram01maxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1areadram01maxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1areadram01maxFieldCore1areadram01maxShift = 0
	RegisterCore1areadram01maxFieldCore1areadram01maxMask  = 0xffffffff
)

// GetCore1areadram01max Core1 dram0 region1 end addr
func (r *RegisterCore1areadram01maxType) GetCore1areadram01max() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1areadram01maxFieldCore1areadram01maxMask) >> RegisterCore1areadram01maxFieldCore1areadram01maxShift)
}

// SetCore1areadram01max Core1 dram0 region1 end addr
func (r *RegisterCore1areadram01maxType) SetCore1areadram01max(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1areadram01maxFieldCore1areadram01maxMask)|(uint32(value)<<RegisterCore1areadram01maxFieldCore1areadram01maxShift))
}

// RegisterCore1areapif0minType Core1 PIF region0 addr configuration register
type RegisterCore1areapif0minType uint32

func (r *RegisterCore1areapif0minType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1areapif0minType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1areapif0minType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1areapif0minType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1areapif0minType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1areapif0minFieldCore1areapif0minShift = 0
	RegisterCore1areapif0minFieldCore1areapif0minMask  = 0xffffffff
)

// GetCore1areapif0min Core1 PIF region0 start addr
func (r *RegisterCore1areapif0minType) GetCore1areapif0min() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1areapif0minFieldCore1areapif0minMask) >> RegisterCore1areapif0minFieldCore1areapif0minShift)
}

// SetCore1areapif0min Core1 PIF region0 start addr
func (r *RegisterCore1areapif0minType) SetCore1areapif0min(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1areapif0minFieldCore1areapif0minMask)|(uint32(value)<<RegisterCore1areapif0minFieldCore1areapif0minShift))
}

// RegisterCore1areapif0maxType Core1 PIF region0 addr configuration register
type RegisterCore1areapif0maxType uint32

func (r *RegisterCore1areapif0maxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1areapif0maxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1areapif0maxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1areapif0maxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1areapif0maxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1areapif0maxFieldCore1areapif0maxShift = 0
	RegisterCore1areapif0maxFieldCore1areapif0maxMask  = 0xffffffff
)

// GetCore1areapif0max Core1 PIF region0 end addr
func (r *RegisterCore1areapif0maxType) GetCore1areapif0max() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1areapif0maxFieldCore1areapif0maxMask) >> RegisterCore1areapif0maxFieldCore1areapif0maxShift)
}

// SetCore1areapif0max Core1 PIF region0 end addr
func (r *RegisterCore1areapif0maxType) SetCore1areapif0max(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1areapif0maxFieldCore1areapif0maxMask)|(uint32(value)<<RegisterCore1areapif0maxFieldCore1areapif0maxShift))
}

// RegisterCore1areapif1minType Core1 PIF region1 addr configuration register
type RegisterCore1areapif1minType uint32

func (r *RegisterCore1areapif1minType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1areapif1minType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1areapif1minType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1areapif1minType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1areapif1minType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1areapif1minFieldCore1areapif1minShift = 0
	RegisterCore1areapif1minFieldCore1areapif1minMask  = 0xffffffff
)

// GetCore1areapif1min Core1 PIF region1 start addr
func (r *RegisterCore1areapif1minType) GetCore1areapif1min() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1areapif1minFieldCore1areapif1minMask) >> RegisterCore1areapif1minFieldCore1areapif1minShift)
}

// SetCore1areapif1min Core1 PIF region1 start addr
func (r *RegisterCore1areapif1minType) SetCore1areapif1min(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1areapif1minFieldCore1areapif1minMask)|(uint32(value)<<RegisterCore1areapif1minFieldCore1areapif1minShift))
}

// RegisterCore1areapif1maxType Core1 PIF region1 addr configuration register
type RegisterCore1areapif1maxType uint32

func (r *RegisterCore1areapif1maxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1areapif1maxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1areapif1maxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1areapif1maxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1areapif1maxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1areapif1maxFieldCore1areapif1maxShift = 0
	RegisterCore1areapif1maxFieldCore1areapif1maxMask  = 0xffffffff
)

// GetCore1areapif1max Core1 PIF region1 end addr
func (r *RegisterCore1areapif1maxType) GetCore1areapif1max() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1areapif1maxFieldCore1areapif1maxMask) >> RegisterCore1areapif1maxFieldCore1areapif1maxShift)
}

// SetCore1areapif1max Core1 PIF region1 end addr
func (r *RegisterCore1areapif1maxType) SetCore1areapif1max(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1areapif1maxFieldCore1areapif1maxMask)|(uint32(value)<<RegisterCore1areapif1maxFieldCore1areapif1maxShift))
}

// RegisterCore1areapcType Core1 area sp status register
type RegisterCore1areapcType uint32

func (r *RegisterCore1areapcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1areapcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1areapcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1areapcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1areapcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1areapcFieldCore1areapcShift = 0
	RegisterCore1areapcFieldCore1areapcMask  = 0xffffffff
)

// GetCore1areapc the stackpointer when first touch region monitor interrupt
func (r *RegisterCore1areapcType) GetCore1areapc() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1areapcFieldCore1areapcMask) >> RegisterCore1areapcFieldCore1areapcShift)
}

// RegisterCore1areaspType Core1 area pc status register
type RegisterCore1areaspType uint32

func (r *RegisterCore1areaspType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1areaspType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1areaspType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1areaspType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1areaspType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1areaspFieldCore1areaspShift = 0
	RegisterCore1areaspFieldCore1areaspMask  = 0xffffffff
)

// GetCore1areasp the PC when first touch region monitor interrupt
func (r *RegisterCore1areaspType) GetCore1areasp() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1areaspFieldCore1areaspMask) >> RegisterCore1areaspFieldCore1areaspShift)
}

// RegisterCore1spunstableType Core1 sp unstable configuration register
type RegisterCore1spunstableType uint32

func (r *RegisterCore1spunstableType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1spunstableType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1spunstableType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1spunstableType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1spunstableType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1spunstableFieldCore1spunstableShift = 0
	RegisterCore1spunstableFieldCore1spunstableMask  = 0xff
)

// GetCore1spunstable unstable period when window change,during this period no check stackpointer
func (r *RegisterCore1spunstableType) GetCore1spunstable() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1spunstableFieldCore1spunstableMask) >> RegisterCore1spunstableFieldCore1spunstableShift)
}

// SetCore1spunstable unstable period when window change,during this period no check stackpointer
func (r *RegisterCore1spunstableType) SetCore1spunstable(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1spunstableFieldCore1spunstableMask)|(uint32(value)<<RegisterCore1spunstableFieldCore1spunstableShift))
}

// RegisterCore1spminType Core1 sp region configuration regsiter
type RegisterCore1spminType uint32

func (r *RegisterCore1spminType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1spminType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1spminType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1spminType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1spminType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1spminFieldCore1spminShift = 0
	RegisterCore1spminFieldCore1spminMask  = 0xffffffff
)

// GetCore1spmin stack min value
func (r *RegisterCore1spminType) GetCore1spmin() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1spminFieldCore1spminMask) >> RegisterCore1spminFieldCore1spminShift)
}

// SetCore1spmin stack min value
func (r *RegisterCore1spminType) SetCore1spmin(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1spminFieldCore1spminMask)|(uint32(value)<<RegisterCore1spminFieldCore1spminShift))
}

// RegisterCore1spmaxType Core1 sp region configuration regsiter
type RegisterCore1spmaxType uint32

func (r *RegisterCore1spmaxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1spmaxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1spmaxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1spmaxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1spmaxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1spmaxFieldCore1spmaxShift = 0
	RegisterCore1spmaxFieldCore1spmaxMask  = 0xffffffff
)

// GetCore1spmax stack max value
func (r *RegisterCore1spmaxType) GetCore1spmax() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1spmaxFieldCore1spmaxMask) >> RegisterCore1spmaxFieldCore1spmaxShift)
}

// SetCore1spmax stack max value
func (r *RegisterCore1spmaxType) SetCore1spmax(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1spmaxFieldCore1spmaxMask)|(uint32(value)<<RegisterCore1spmaxFieldCore1spmaxShift))
}

// RegisterCore1sppcType Core1 sp pc status register
type RegisterCore1sppcType uint32

func (r *RegisterCore1sppcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1sppcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1sppcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1sppcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1sppcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1sppcFieldCore1sppcShift = 0
	RegisterCore1sppcFieldCore1sppcMask  = 0xffffffff
)

// GetCore1sppc the PC when first touch stack monitor interrupt
func (r *RegisterCore1sppcType) GetCore1sppc() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1sppcFieldCore1sppcMask) >> RegisterCore1sppcFieldCore1sppcShift)
}

// RegisterCore1rcdpdebugenableType Core1 pdebug configuration register
type RegisterCore1rcdpdebugenableType uint32

func (r *RegisterCore1rcdpdebugenableType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1rcdpdebugenableType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1rcdpdebugenableType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1rcdpdebugenableType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1rcdpdebugenableType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1rcdpdebugenableFieldCore1rcdpdebugenableShift = 0
	RegisterCore1rcdpdebugenableFieldCore1rcdpdebugenableMask  = 0x1
)

// GetCore1rcdpdebugenable Core1 Pdebugenable,set 1 to open Core1 Pdebug interface, then can get Core1 PC
func (r *RegisterCore1rcdpdebugenableType) GetCore1rcdpdebugenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1rcdpdebugenableFieldCore1rcdpdebugenableMask) != 0
}

// SetCore1rcdpdebugenable Core1 Pdebugenable,set 1 to open Core1 Pdebug interface, then can get Core1 PC
func (r *RegisterCore1rcdpdebugenableType) SetCore1rcdpdebugenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1rcdpdebugenableFieldCore1rcdpdebugenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1rcdpdebugenableFieldCore1rcdpdebugenableMask)
	}
}

// RegisterCore1rcdrecordingType Core1 pdebug status register
type RegisterCore1rcdrecordingType uint32

func (r *RegisterCore1rcdrecordingType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1rcdrecordingType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1rcdrecordingType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1rcdrecordingType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1rcdrecordingType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1rcdrecordingFieldCore1rcdrecordingShift = 0
	RegisterCore1rcdrecordingFieldCore1rcdrecordingMask  = 0x1
)

// GetCore1rcdrecording Pdebug record enable,set 1 to record Core1 pdebug interface signal
func (r *RegisterCore1rcdrecordingType) GetCore1rcdrecording() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1rcdrecordingFieldCore1rcdrecordingMask) != 0
}

// SetCore1rcdrecording Pdebug record enable,set 1 to record Core1 pdebug interface signal
func (r *RegisterCore1rcdrecordingType) SetCore1rcdrecording(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1rcdrecordingFieldCore1rcdrecordingMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1rcdrecordingFieldCore1rcdrecordingMask)
	}
}

// RegisterCore1rcdpdebuginstType Core1 pdebug status register
type RegisterCore1rcdpdebuginstType uint32

func (r *RegisterCore1rcdpdebuginstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1rcdpdebuginstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1rcdpdebuginstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1rcdpdebuginstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1rcdpdebuginstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1rcdpdebuginstFieldCore1rcdpdebuginstShift = 0
	RegisterCore1rcdpdebuginstFieldCore1rcdpdebuginstMask  = 0xffffffff
)

// GetCore1rcdpdebuginst Core1 pdebuginst
func (r *RegisterCore1rcdpdebuginstType) GetCore1rcdpdebuginst() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1rcdpdebuginstFieldCore1rcdpdebuginstMask) >> RegisterCore1rcdpdebuginstFieldCore1rcdpdebuginstShift)
}

// RegisterCore1rcdpdebugstatusType Core1 pdebug status register
type RegisterCore1rcdpdebugstatusType uint32

func (r *RegisterCore1rcdpdebugstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1rcdpdebugstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1rcdpdebugstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1rcdpdebugstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1rcdpdebugstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1rcdpdebugstatusFieldCore1rcdpdebugstatusShift = 0
	RegisterCore1rcdpdebugstatusFieldCore1rcdpdebugstatusMask  = 0xff
)

// GetCore1rcdpdebugstatus Core1 pdebugstatus
func (r *RegisterCore1rcdpdebugstatusType) GetCore1rcdpdebugstatus() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1rcdpdebugstatusFieldCore1rcdpdebugstatusMask) >> RegisterCore1rcdpdebugstatusFieldCore1rcdpdebugstatusShift)
}

// RegisterCore1rcdpdebugdataType Core1 pdebug status register
type RegisterCore1rcdpdebugdataType uint32

func (r *RegisterCore1rcdpdebugdataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1rcdpdebugdataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1rcdpdebugdataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1rcdpdebugdataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1rcdpdebugdataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1rcdpdebugdataFieldCore1rcdpdebugdataShift = 0
	RegisterCore1rcdpdebugdataFieldCore1rcdpdebugdataMask  = 0xffffffff
)

// GetCore1rcdpdebugdata Core1_pdebugdata
func (r *RegisterCore1rcdpdebugdataType) GetCore1rcdpdebugdata() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1rcdpdebugdataFieldCore1rcdpdebugdataMask) >> RegisterCore1rcdpdebugdataFieldCore1rcdpdebugdataShift)
}

// RegisterCore1rcdpdebugpcType Core1 pdebug status register
type RegisterCore1rcdpdebugpcType uint32

func (r *RegisterCore1rcdpdebugpcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1rcdpdebugpcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1rcdpdebugpcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1rcdpdebugpcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1rcdpdebugpcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1rcdpdebugpcFieldCore1rcdpdebugpcShift = 0
	RegisterCore1rcdpdebugpcFieldCore1rcdpdebugpcMask  = 0xffffffff
)

// GetCore1rcdpdebugpc Core1_pdebugPC
func (r *RegisterCore1rcdpdebugpcType) GetCore1rcdpdebugpc() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1rcdpdebugpcFieldCore1rcdpdebugpcMask) >> RegisterCore1rcdpdebugpcFieldCore1rcdpdebugpcShift)
}

// RegisterCore1rcdpdebugls0statType Core1 pdebug status register
type RegisterCore1rcdpdebugls0statType uint32

func (r *RegisterCore1rcdpdebugls0statType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1rcdpdebugls0statType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1rcdpdebugls0statType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1rcdpdebugls0statType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1rcdpdebugls0statType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1rcdpdebugls0statFieldCore1rcdpdebugls0statShift = 0
	RegisterCore1rcdpdebugls0statFieldCore1rcdpdebugls0statMask  = 0xffffffff
)

// GetCore1rcdpdebugls0stat Core1_pdebug_s0stat
func (r *RegisterCore1rcdpdebugls0statType) GetCore1rcdpdebugls0stat() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1rcdpdebugls0statFieldCore1rcdpdebugls0statMask) >> RegisterCore1rcdpdebugls0statFieldCore1rcdpdebugls0statShift)
}

// RegisterCore1rcdpdebugls0addrType Core1 pdebug status register
type RegisterCore1rcdpdebugls0addrType uint32

func (r *RegisterCore1rcdpdebugls0addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1rcdpdebugls0addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1rcdpdebugls0addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1rcdpdebugls0addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1rcdpdebugls0addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1rcdpdebugls0addrFieldCore1rcdpdebugls0addrShift = 0
	RegisterCore1rcdpdebugls0addrFieldCore1rcdpdebugls0addrMask  = 0xffffffff
)

// GetCore1rcdpdebugls0addr Core1_pdebug_s0addr
func (r *RegisterCore1rcdpdebugls0addrType) GetCore1rcdpdebugls0addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1rcdpdebugls0addrFieldCore1rcdpdebugls0addrMask) >> RegisterCore1rcdpdebugls0addrFieldCore1rcdpdebugls0addrShift)
}

// RegisterCore1rcdpdebugls0dataType Core1 pdebug status register
type RegisterCore1rcdpdebugls0dataType uint32

func (r *RegisterCore1rcdpdebugls0dataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1rcdpdebugls0dataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1rcdpdebugls0dataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1rcdpdebugls0dataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1rcdpdebugls0dataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1rcdpdebugls0dataFieldCore1rcdpdebugls0dataShift = 0
	RegisterCore1rcdpdebugls0dataFieldCore1rcdpdebugls0dataMask  = 0xffffffff
)

// GetCore1rcdpdebugls0data Core1_pdebug_s0data
func (r *RegisterCore1rcdpdebugls0dataType) GetCore1rcdpdebugls0data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1rcdpdebugls0dataFieldCore1rcdpdebugls0dataMask) >> RegisterCore1rcdpdebugls0dataFieldCore1rcdpdebugls0dataShift)
}

// RegisterCore1rcdspType Core1 pdebug status register
type RegisterCore1rcdspType uint32

func (r *RegisterCore1rcdspType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1rcdspType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1rcdspType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1rcdspType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1rcdspType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1rcdspFieldCore1rcdspShift = 0
	RegisterCore1rcdspFieldCore1rcdspMask  = 0xffffffff
)

// GetCore1rcdsp Core1_stack pointer
func (r *RegisterCore1rcdspType) GetCore1rcdsp() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1rcdspFieldCore1rcdspMask) >> RegisterCore1rcdspFieldCore1rcdspShift)
}

// RegisterCore1iram0exceptionmonitor0Type Core1 bus busy status regsiter
type RegisterCore1iram0exceptionmonitor0Type uint32

func (r *RegisterCore1iram0exceptionmonitor0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1iram0exceptionmonitor0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1iram0exceptionmonitor0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1iram0exceptionmonitor0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1iram0exceptionmonitor0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1iram0exceptionmonitor0FieldCore1iram0recordingaddr0Shift = 0
	RegisterCore1iram0exceptionmonitor0FieldCore1iram0recordingaddr0Mask  = 0xffffff
)

// GetCore1iram0recordingaddr0 The first iram0's addr[25:2] status when trigger IRAM busy interrupt
func (r *RegisterCore1iram0exceptionmonitor0Type) GetCore1iram0recordingaddr0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1iram0exceptionmonitor0FieldCore1iram0recordingaddr0Mask) >> RegisterCore1iram0exceptionmonitor0FieldCore1iram0recordingaddr0Shift)
}

const (
	RegisterCore1iram0exceptionmonitor0FieldCore1iram0recordingwr0Shift = 24
	RegisterCore1iram0exceptionmonitor0FieldCore1iram0recordingwr0Mask  = 0x1000000
)

// GetCore1iram0recordingwr0 The first iram0's wr status when trigger IRAM busy interrupt
func (r *RegisterCore1iram0exceptionmonitor0Type) GetCore1iram0recordingwr0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1iram0exceptionmonitor0FieldCore1iram0recordingwr0Mask) != 0
}

const (
	RegisterCore1iram0exceptionmonitor0FieldCore1iram0recordingloadstore0Shift = 25
	RegisterCore1iram0exceptionmonitor0FieldCore1iram0recordingloadstore0Mask  = 0x2000000
)

// GetCore1iram0recordingloadstore0 The first iram0's loadstore status when trigger IRAM busy interrupt
func (r *RegisterCore1iram0exceptionmonitor0Type) GetCore1iram0recordingloadstore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1iram0exceptionmonitor0FieldCore1iram0recordingloadstore0Mask) != 0
}

// RegisterCore1iram0exceptionmonitor1Type Core1 bus busy status regsiter
type RegisterCore1iram0exceptionmonitor1Type uint32

func (r *RegisterCore1iram0exceptionmonitor1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1iram0exceptionmonitor1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1iram0exceptionmonitor1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1iram0exceptionmonitor1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1iram0exceptionmonitor1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1iram0exceptionmonitor1FieldCore1iram0recordingaddr1Shift = 0
	RegisterCore1iram0exceptionmonitor1FieldCore1iram0recordingaddr1Mask  = 0xffffff
)

// GetCore1iram0recordingaddr1 The second iram0's addr[25:2] status when trigger IRAM busy interrupt
func (r *RegisterCore1iram0exceptionmonitor1Type) GetCore1iram0recordingaddr1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1iram0exceptionmonitor1FieldCore1iram0recordingaddr1Mask) >> RegisterCore1iram0exceptionmonitor1FieldCore1iram0recordingaddr1Shift)
}

const (
	RegisterCore1iram0exceptionmonitor1FieldCore1iram0recordingwr1Shift = 24
	RegisterCore1iram0exceptionmonitor1FieldCore1iram0recordingwr1Mask  = 0x1000000
)

// GetCore1iram0recordingwr1 The second iram0's wr status when trigger IRAM busy interrupt
func (r *RegisterCore1iram0exceptionmonitor1Type) GetCore1iram0recordingwr1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1iram0exceptionmonitor1FieldCore1iram0recordingwr1Mask) != 0
}

const (
	RegisterCore1iram0exceptionmonitor1FieldCore1iram0recordingloadstore1Shift = 25
	RegisterCore1iram0exceptionmonitor1FieldCore1iram0recordingloadstore1Mask  = 0x2000000
)

// GetCore1iram0recordingloadstore1 The second iram0's loadstore status when trigger IRAM busy interrupt
func (r *RegisterCore1iram0exceptionmonitor1Type) GetCore1iram0recordingloadstore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1iram0exceptionmonitor1FieldCore1iram0recordingloadstore1Mask) != 0
}

// RegisterCore1dram0exceptionmonitor0Type Core1 bus busy status regsiter
type RegisterCore1dram0exceptionmonitor0Type uint32

func (r *RegisterCore1dram0exceptionmonitor0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1dram0exceptionmonitor0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1dram0exceptionmonitor0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1dram0exceptionmonitor0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1dram0exceptionmonitor0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1dram0exceptionmonitor0FieldCore1dram0recordingaddr0Shift = 0
	RegisterCore1dram0exceptionmonitor0FieldCore1dram0recordingaddr0Mask  = 0x3fffff
)

// GetCore1dram0recordingaddr0 The first dram0's addr[25:4] status when trigger DRAM busy interrupt
func (r *RegisterCore1dram0exceptionmonitor0Type) GetCore1dram0recordingaddr0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1dram0exceptionmonitor0FieldCore1dram0recordingaddr0Mask) >> RegisterCore1dram0exceptionmonitor0FieldCore1dram0recordingaddr0Shift)
}

const (
	RegisterCore1dram0exceptionmonitor0FieldCore1dram0recordingwr0Shift = 22
	RegisterCore1dram0exceptionmonitor0FieldCore1dram0recordingwr0Mask  = 0x400000
)

// GetCore1dram0recordingwr0 The first dram0's wr status when trigger DRAM busy interrupt
func (r *RegisterCore1dram0exceptionmonitor0Type) GetCore1dram0recordingwr0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1dram0exceptionmonitor0FieldCore1dram0recordingwr0Mask) != 0
}

// RegisterCore1dram0exceptionmonitor1Type Core1 bus busy status regsiter
type RegisterCore1dram0exceptionmonitor1Type uint32

func (r *RegisterCore1dram0exceptionmonitor1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1dram0exceptionmonitor1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1dram0exceptionmonitor1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1dram0exceptionmonitor1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1dram0exceptionmonitor1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1dram0exceptionmonitor1FieldCore1dram0recordingbyteen0Shift = 0
	RegisterCore1dram0exceptionmonitor1FieldCore1dram0recordingbyteen0Mask  = 0xffff
)

// GetCore1dram0recordingbyteen0 The first dram0's byteen status when trigger DRAM busy interrupt
func (r *RegisterCore1dram0exceptionmonitor1Type) GetCore1dram0recordingbyteen0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCore1dram0exceptionmonitor1FieldCore1dram0recordingbyteen0Mask) >> RegisterCore1dram0exceptionmonitor1FieldCore1dram0recordingbyteen0Shift)
}

// RegisterCore1dram0exceptionmonitor2Type Core1 bus busy status regsiter
type RegisterCore1dram0exceptionmonitor2Type uint32

func (r *RegisterCore1dram0exceptionmonitor2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1dram0exceptionmonitor2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1dram0exceptionmonitor2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1dram0exceptionmonitor2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1dram0exceptionmonitor2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1dram0exceptionmonitor2FieldCore1dram0recordingpc0Shift = 0
	RegisterCore1dram0exceptionmonitor2FieldCore1dram0recordingpc0Mask  = 0xffffffff
)

// GetCore1dram0recordingpc0 The first dram0's PC status when trigger DRAM busy interrupt
func (r *RegisterCore1dram0exceptionmonitor2Type) GetCore1dram0recordingpc0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1dram0exceptionmonitor2FieldCore1dram0recordingpc0Mask) >> RegisterCore1dram0exceptionmonitor2FieldCore1dram0recordingpc0Shift)
}

// RegisterCore1dram0exceptionmonitor3Type Core1 bus busy status regsiter
type RegisterCore1dram0exceptionmonitor3Type uint32

func (r *RegisterCore1dram0exceptionmonitor3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1dram0exceptionmonitor3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1dram0exceptionmonitor3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1dram0exceptionmonitor3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1dram0exceptionmonitor3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1dram0exceptionmonitor3FieldCore1dram0recordingaddr1Shift = 0
	RegisterCore1dram0exceptionmonitor3FieldCore1dram0recordingaddr1Mask  = 0x3fffff
)

// GetCore1dram0recordingaddr1 The second dram0's addr[25:4] status when trigger DRAM busy interrupt
func (r *RegisterCore1dram0exceptionmonitor3Type) GetCore1dram0recordingaddr1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1dram0exceptionmonitor3FieldCore1dram0recordingaddr1Mask) >> RegisterCore1dram0exceptionmonitor3FieldCore1dram0recordingaddr1Shift)
}

const (
	RegisterCore1dram0exceptionmonitor3FieldCore1dram0recordingwr1Shift = 22
	RegisterCore1dram0exceptionmonitor3FieldCore1dram0recordingwr1Mask  = 0x400000
)

// GetCore1dram0recordingwr1 The second dram0's wr status when trigger DRAM busy interrupt
func (r *RegisterCore1dram0exceptionmonitor3Type) GetCore1dram0recordingwr1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1dram0exceptionmonitor3FieldCore1dram0recordingwr1Mask) != 0
}

// RegisterCore1dram0exceptionmonitor4Type Core1 bus busy status regsiter
type RegisterCore1dram0exceptionmonitor4Type uint32

func (r *RegisterCore1dram0exceptionmonitor4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1dram0exceptionmonitor4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1dram0exceptionmonitor4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1dram0exceptionmonitor4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1dram0exceptionmonitor4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1dram0exceptionmonitor4FieldCore1dram0recordingbyteen1Shift = 0
	RegisterCore1dram0exceptionmonitor4FieldCore1dram0recordingbyteen1Mask  = 0xffff
)

// GetCore1dram0recordingbyteen1 The second dram0's byteen status when trigger DRAM busy interrupt
func (r *RegisterCore1dram0exceptionmonitor4Type) GetCore1dram0recordingbyteen1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCore1dram0exceptionmonitor4FieldCore1dram0recordingbyteen1Mask) >> RegisterCore1dram0exceptionmonitor4FieldCore1dram0recordingbyteen1Shift)
}

// RegisterCore1dram0exceptionmonitor5Type Core1 bus busy status regsiter
type RegisterCore1dram0exceptionmonitor5Type uint32

func (r *RegisterCore1dram0exceptionmonitor5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1dram0exceptionmonitor5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1dram0exceptionmonitor5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1dram0exceptionmonitor5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1dram0exceptionmonitor5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1dram0exceptionmonitor5FieldCore1dram0recordingpc1Shift = 0
	RegisterCore1dram0exceptionmonitor5FieldCore1dram0recordingpc1Mask  = 0xffffffff
)

// GetCore1dram0recordingpc1 The second dram0's PC status when trigger DRAM busy interrupt
func (r *RegisterCore1dram0exceptionmonitor5Type) GetCore1dram0recordingpc1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1dram0exceptionmonitor5FieldCore1dram0recordingpc1Mask) >> RegisterCore1dram0exceptionmonitor5FieldCore1dram0recordingpc1Shift)
}

// RegisterCorexiram0dram0exceptionmonitor0Type bus busy configuration register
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

// GetCorexiram0dram0limitcycle0 busy monitor window cycle
func (r *RegisterCorexiram0dram0exceptionmonitor0Type) GetCorexiram0dram0limitcycle0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0exceptionmonitor0FieldCorexiram0dram0limitcycle0Mask) >> RegisterCorexiram0dram0exceptionmonitor0FieldCorexiram0dram0limitcycle0Shift)
}

// SetCorexiram0dram0limitcycle0 busy monitor window cycle
func (r *RegisterCorexiram0dram0exceptionmonitor0Type) SetCorexiram0dram0limitcycle0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0exceptionmonitor0FieldCorexiram0dram0limitcycle0Mask)|(uint32(value)<<RegisterCorexiram0dram0exceptionmonitor0FieldCorexiram0dram0limitcycle0Shift))
}

// RegisterCorexiram0dram0exceptionmonitor1Type bus busy configuration register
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

// GetCorexiram0dram0limitcycle1 non busy cycle,for example: when cycle=100 and cycle=10,it means that in 100 cycle, if busy access success time less than 10, it will trigger interrutpt
func (r *RegisterCorexiram0dram0exceptionmonitor1Type) GetCorexiram0dram0limitcycle1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0exceptionmonitor1FieldCorexiram0dram0limitcycle1Mask) >> RegisterCorexiram0dram0exceptionmonitor1FieldCorexiram0dram0limitcycle1Shift)
}

// SetCorexiram0dram0limitcycle1 non busy cycle,for example: when cycle=100 and cycle=10,it means that in 100 cycle, if busy access success time less than 10, it will trigger interrutpt
func (r *RegisterCorexiram0dram0exceptionmonitor1Type) SetCorexiram0dram0limitcycle1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0exceptionmonitor1FieldCorexiram0dram0limitcycle1Mask)|(uint32(value)<<RegisterCorexiram0dram0exceptionmonitor1FieldCorexiram0dram0limitcycle1Shift))
}

// RegisterLogsettingType log set register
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

// GetLogena bus moniter enable: [0]Core1,[1]core1,[2]dma
func (r *RegisterLogsettingType) GetLogena() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLogsettingFieldLogenaMask) >> RegisterLogsettingFieldLogenaShift)
}

// SetLogena bus moniter enable: [0]Core1,[1]core1,[2]dma
func (r *RegisterLogsettingType) SetLogena(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLogsettingFieldLogenaMask)|(uint32(value)<<RegisterLogsettingFieldLogenaShift))
}

const (
	RegisterLogsettingFieldLogmodeShift = 3
	RegisterLogsettingFieldLogmodeMask  = 0x38
)

// GetLogmode check_mode:0:write,1:word,2:halword,3:byte,4:doubleword,5:4word
func (r *RegisterLogsettingType) GetLogmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLogsettingFieldLogmodeMask) >> RegisterLogsettingFieldLogmodeShift)
}

// SetLogmode check_mode:0:write,1:word,2:halword,3:byte,4:doubleword,5:4word
func (r *RegisterLogsettingType) SetLogmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLogsettingFieldLogmodeMask)|(uint32(value)<<RegisterLogsettingFieldLogmodeShift))
}

const (
	RegisterLogsettingFieldLogmemloopenableShift = 6
	RegisterLogsettingFieldLogmemloopenableMask  = 0x40
)

// GetLogmemloopenable mem_loop enable,1 means that loop write
func (r *RegisterLogsettingType) GetLogmemloopenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLogsettingFieldLogmemloopenableMask) != 0
}

// SetLogmemloopenable mem_loop enable,1 means that loop write
func (r *RegisterLogsettingType) SetLogmemloopenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLogsettingFieldLogmemloopenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLogsettingFieldLogmemloopenableMask)
	}
}

// RegisterLogdata0Type log check data register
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

// GetLogdata0 check data0
func (r *RegisterLogdata0Type) GetLogdata0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLogdata0FieldLogdata0Mask) >> RegisterLogdata0FieldLogdata0Shift)
}

// SetLogdata0 check data0
func (r *RegisterLogdata0Type) SetLogdata0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLogdata0FieldLogdata0Mask)|(uint32(value)<<RegisterLogdata0FieldLogdata0Shift))
}

// RegisterLogdata1Type log check data register
type RegisterLogdata1Type uint32

func (r *RegisterLogdata1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLogdata1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLogdata1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLogdata1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLogdata1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLogdata1FieldLogdata1Shift = 0
	RegisterLogdata1FieldLogdata1Mask  = 0xffffffff
)

// GetLogdata1 check data1
func (r *RegisterLogdata1Type) GetLogdata1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLogdata1FieldLogdata1Mask) >> RegisterLogdata1FieldLogdata1Shift)
}

// SetLogdata1 check data1
func (r *RegisterLogdata1Type) SetLogdata1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLogdata1FieldLogdata1Mask)|(uint32(value)<<RegisterLogdata1FieldLogdata1Shift))
}

// RegisterLogdata2Type log check data register
type RegisterLogdata2Type uint32

func (r *RegisterLogdata2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLogdata2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLogdata2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLogdata2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLogdata2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLogdata2FieldLogdata2Shift = 0
	RegisterLogdata2FieldLogdata2Mask  = 0xffffffff
)

// GetLogdata2 check data2
func (r *RegisterLogdata2Type) GetLogdata2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLogdata2FieldLogdata2Mask) >> RegisterLogdata2FieldLogdata2Shift)
}

// SetLogdata2 check data2
func (r *RegisterLogdata2Type) SetLogdata2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLogdata2FieldLogdata2Mask)|(uint32(value)<<RegisterLogdata2FieldLogdata2Shift))
}

// RegisterLogdata3Type log check data register
type RegisterLogdata3Type uint32

func (r *RegisterLogdata3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLogdata3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLogdata3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLogdata3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLogdata3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLogdata3FieldLogdata3Shift = 0
	RegisterLogdata3FieldLogdata3Mask  = 0xffffffff
)

// GetLogdata3 check data3
func (r *RegisterLogdata3Type) GetLogdata3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLogdata3FieldLogdata3Mask) >> RegisterLogdata3FieldLogdata3Shift)
}

// SetLogdata3 check data3
func (r *RegisterLogdata3Type) SetLogdata3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLogdata3FieldLogdata3Mask)|(uint32(value)<<RegisterLogdata3FieldLogdata3Shift))
}

// RegisterLogdatamaskType log check data mask register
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

// GetLogdatasize data mask
func (r *RegisterLogdatamaskType) GetLogdatasize() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLogdatamaskFieldLogdatasizeMask) >> RegisterLogdatamaskFieldLogdatasizeShift)
}

// SetLogdatasize data mask
func (r *RegisterLogdatamaskType) SetLogdatasize(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLogdatamaskFieldLogdatasizeMask)|(uint32(value)<<RegisterLogdatamaskFieldLogdatasizeShift))
}

// RegisterLogminType log check region configuration register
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

// GetLogmin check region min addr
func (r *RegisterLogminType) GetLogmin() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLogminFieldLogminMask) >> RegisterLogminFieldLogminShift)
}

// SetLogmin check region min addr
func (r *RegisterLogminType) SetLogmin(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLogminFieldLogminMask)|(uint32(value)<<RegisterLogminFieldLogminShift))
}

// RegisterLogmaxType log check region configuration register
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

// GetLogmax check region max addr
func (r *RegisterLogmaxType) GetLogmax() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLogmaxFieldLogmaxMask) >> RegisterLogmaxFieldLogmaxShift)
}

// SetLogmax check region max addr
func (r *RegisterLogmaxType) SetLogmax(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLogmaxFieldLogmaxMask)|(uint32(value)<<RegisterLogmaxFieldLogmaxShift))
}

// RegisterLogmemstartType log mem region configuration register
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

// GetLogmemstart mem start addr
func (r *RegisterLogmemstartType) GetLogmemstart() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLogmemstartFieldLogmemstartMask) >> RegisterLogmemstartFieldLogmemstartShift)
}

// SetLogmemstart mem start addr
func (r *RegisterLogmemstartType) SetLogmemstart(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLogmemstartFieldLogmemstartMask)|(uint32(value)<<RegisterLogmemstartFieldLogmemstartShift))
}

// RegisterLogmemendType log mem region configuration register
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

// GetLogmemend mem end addr
func (r *RegisterLogmemendType) GetLogmemend() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLogmemendFieldLogmemendMask) >> RegisterLogmemendFieldLogmemendShift)
}

// SetLogmemend mem end addr
func (r *RegisterLogmemendType) SetLogmemend(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLogmemendFieldLogmemendMask)|(uint32(value)<<RegisterLogmemendFieldLogmemendShift))
}

// RegisterLogmemwritingaddrType log mem addr status register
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

// GetLogmemwritingaddr mem current addr, it means next writing addr
func (r *RegisterLogmemwritingaddrType) GetLogmemwritingaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLogmemwritingaddrFieldLogmemwritingaddrMask) >> RegisterLogmemwritingaddrFieldLogmemwritingaddrShift)
}

// RegisterLogmemfullflagType log mem status register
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

// GetLogmemfullflag when it's 1,show that mem write loop morte than one time.
func (r *RegisterLogmemfullflagType) GetLogmemfullflag() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLogmemfullflagFieldLogmemfullflagMask) != 0
}

// SetLogmemfullflag when it's 1,show that mem write loop morte than one time.
func (r *RegisterLogmemfullflagType) SetLogmemfullflag(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLogmemfullflagFieldLogmemfullflagMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLogmemfullflagFieldLogmemfullflagMask)
	}
}

// RegisterDateType version register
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
	RegisterDateFieldDateShift = 0
	RegisterDateFieldDateMask  = 0xfffffff
)

// GetDate version register
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate version register
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
