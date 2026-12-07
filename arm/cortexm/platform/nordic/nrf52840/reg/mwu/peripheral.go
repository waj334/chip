//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package mwu

import (
	"unsafe"
	"volatile"
)

var (
	Mwu = (*_mwu)(unsafe.Pointer(uintptr(0x40020000)))
)

type _mwu struct {
	_             [256]byte
	EventsRegion  [4]_subEventsRegion
	_             [64]byte
	EventsPregion [2]_subEventsPregion
	_             [400]byte
	Inten         RegisterIntenType
	Intenset      RegisterIntensetType
	Intenclr      RegisterIntenclrType
	_             [20]byte
	Nmien         RegisterNmienType
	Nmienset      RegisterNmiensetType
	Nmienclr      RegisterNmienclrType
	_             [212]byte
	Perregion     [2]_subPerregion
	_             [256]byte
	Regionen      RegisterRegionenType
	Regionenset   RegisterRegionensetType
	Regionenclr   RegisterRegionenclrType
	_             [228]byte
	Region        [4]_subRegion
	_             [128]byte
	Pregion       [2]_subPregion
}

type _subEventsRegion struct {
	Wa RegisterWaType
	Ra RegisterRaType
}

type _subEventsPregion struct {
	Wa RegisterWaType
	Ra RegisterRaType
}

type _subPerregion struct {
	Substatwa RegisterSubstatwaType
	Substatra RegisterSubstatraType
}

type _subRegion struct {
	Start RegisterRegionstartType
	End   RegisterRegionendType
	_     [8]byte
}

type _subPregion struct {
	Start RegisterPregionstartType
	End   RegisterPregionendType
	Subs  RegisterSubsType
	_     [4]byte
}

// RegisterIntenType Enable or disable interrupt
type RegisterIntenType uint32

func (r *RegisterIntenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIntenFieldRegion0waEnumType bool

const (
	// RegisterIntenFieldRegion0waEnumDisabled Disable
	RegisterIntenFieldRegion0waEnumDisabled RegisterIntenFieldRegion0waEnumType = false

	// RegisterIntenFieldRegion0waEnumEnabled Enable
	RegisterIntenFieldRegion0waEnumEnabled RegisterIntenFieldRegion0waEnumType = true

	RegisterIntenFieldRegion0waShift = 0
	RegisterIntenFieldRegion0waMask  = 0x1
)

// GetRegion0wa Enable or disable interrupt for event REGION0WA
func (r *RegisterIntenType) GetRegion0wa() RegisterIntenFieldRegion0waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldRegion0waMask) != 0
}

// SetRegion0wa Enable or disable interrupt for event REGION0WA
func (r *RegisterIntenType) SetRegion0wa(value RegisterIntenFieldRegion0waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldRegion0waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldRegion0waMask)
	}
}

type RegisterIntenFieldRegion0raEnumType bool

const (
	// RegisterIntenFieldRegion0raEnumDisabled Disable
	RegisterIntenFieldRegion0raEnumDisabled RegisterIntenFieldRegion0raEnumType = false

	// RegisterIntenFieldRegion0raEnumEnabled Enable
	RegisterIntenFieldRegion0raEnumEnabled RegisterIntenFieldRegion0raEnumType = true

	RegisterIntenFieldRegion0raShift = 1
	RegisterIntenFieldRegion0raMask  = 0x2
)

// GetRegion0ra Enable or disable interrupt for event REGION0RA
func (r *RegisterIntenType) GetRegion0ra() RegisterIntenFieldRegion0raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldRegion0raMask) != 0
}

// SetRegion0ra Enable or disable interrupt for event REGION0RA
func (r *RegisterIntenType) SetRegion0ra(value RegisterIntenFieldRegion0raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldRegion0raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldRegion0raMask)
	}
}

type RegisterIntenFieldRegion1waEnumType bool

const (
	// RegisterIntenFieldRegion1waEnumDisabled Disable
	RegisterIntenFieldRegion1waEnumDisabled RegisterIntenFieldRegion1waEnumType = false

	// RegisterIntenFieldRegion1waEnumEnabled Enable
	RegisterIntenFieldRegion1waEnumEnabled RegisterIntenFieldRegion1waEnumType = true

	RegisterIntenFieldRegion1waShift = 2
	RegisterIntenFieldRegion1waMask  = 0x4
)

// GetRegion1wa Enable or disable interrupt for event REGION1WA
func (r *RegisterIntenType) GetRegion1wa() RegisterIntenFieldRegion1waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldRegion1waMask) != 0
}

// SetRegion1wa Enable or disable interrupt for event REGION1WA
func (r *RegisterIntenType) SetRegion1wa(value RegisterIntenFieldRegion1waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldRegion1waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldRegion1waMask)
	}
}

type RegisterIntenFieldRegion1raEnumType bool

const (
	// RegisterIntenFieldRegion1raEnumDisabled Disable
	RegisterIntenFieldRegion1raEnumDisabled RegisterIntenFieldRegion1raEnumType = false

	// RegisterIntenFieldRegion1raEnumEnabled Enable
	RegisterIntenFieldRegion1raEnumEnabled RegisterIntenFieldRegion1raEnumType = true

	RegisterIntenFieldRegion1raShift = 3
	RegisterIntenFieldRegion1raMask  = 0x8
)

// GetRegion1ra Enable or disable interrupt for event REGION1RA
func (r *RegisterIntenType) GetRegion1ra() RegisterIntenFieldRegion1raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldRegion1raMask) != 0
}

// SetRegion1ra Enable or disable interrupt for event REGION1RA
func (r *RegisterIntenType) SetRegion1ra(value RegisterIntenFieldRegion1raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldRegion1raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldRegion1raMask)
	}
}

type RegisterIntenFieldRegion2waEnumType bool

const (
	// RegisterIntenFieldRegion2waEnumDisabled Disable
	RegisterIntenFieldRegion2waEnumDisabled RegisterIntenFieldRegion2waEnumType = false

	// RegisterIntenFieldRegion2waEnumEnabled Enable
	RegisterIntenFieldRegion2waEnumEnabled RegisterIntenFieldRegion2waEnumType = true

	RegisterIntenFieldRegion2waShift = 4
	RegisterIntenFieldRegion2waMask  = 0x10
)

// GetRegion2wa Enable or disable interrupt for event REGION2WA
func (r *RegisterIntenType) GetRegion2wa() RegisterIntenFieldRegion2waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldRegion2waMask) != 0
}

// SetRegion2wa Enable or disable interrupt for event REGION2WA
func (r *RegisterIntenType) SetRegion2wa(value RegisterIntenFieldRegion2waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldRegion2waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldRegion2waMask)
	}
}

type RegisterIntenFieldRegion2raEnumType bool

const (
	// RegisterIntenFieldRegion2raEnumDisabled Disable
	RegisterIntenFieldRegion2raEnumDisabled RegisterIntenFieldRegion2raEnumType = false

	// RegisterIntenFieldRegion2raEnumEnabled Enable
	RegisterIntenFieldRegion2raEnumEnabled RegisterIntenFieldRegion2raEnumType = true

	RegisterIntenFieldRegion2raShift = 5
	RegisterIntenFieldRegion2raMask  = 0x20
)

// GetRegion2ra Enable or disable interrupt for event REGION2RA
func (r *RegisterIntenType) GetRegion2ra() RegisterIntenFieldRegion2raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldRegion2raMask) != 0
}

// SetRegion2ra Enable or disable interrupt for event REGION2RA
func (r *RegisterIntenType) SetRegion2ra(value RegisterIntenFieldRegion2raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldRegion2raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldRegion2raMask)
	}
}

type RegisterIntenFieldRegion3waEnumType bool

const (
	// RegisterIntenFieldRegion3waEnumDisabled Disable
	RegisterIntenFieldRegion3waEnumDisabled RegisterIntenFieldRegion3waEnumType = false

	// RegisterIntenFieldRegion3waEnumEnabled Enable
	RegisterIntenFieldRegion3waEnumEnabled RegisterIntenFieldRegion3waEnumType = true

	RegisterIntenFieldRegion3waShift = 6
	RegisterIntenFieldRegion3waMask  = 0x40
)

// GetRegion3wa Enable or disable interrupt for event REGION3WA
func (r *RegisterIntenType) GetRegion3wa() RegisterIntenFieldRegion3waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldRegion3waMask) != 0
}

// SetRegion3wa Enable or disable interrupt for event REGION3WA
func (r *RegisterIntenType) SetRegion3wa(value RegisterIntenFieldRegion3waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldRegion3waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldRegion3waMask)
	}
}

type RegisterIntenFieldRegion3raEnumType bool

const (
	// RegisterIntenFieldRegion3raEnumDisabled Disable
	RegisterIntenFieldRegion3raEnumDisabled RegisterIntenFieldRegion3raEnumType = false

	// RegisterIntenFieldRegion3raEnumEnabled Enable
	RegisterIntenFieldRegion3raEnumEnabled RegisterIntenFieldRegion3raEnumType = true

	RegisterIntenFieldRegion3raShift = 7
	RegisterIntenFieldRegion3raMask  = 0x80
)

// GetRegion3ra Enable or disable interrupt for event REGION3RA
func (r *RegisterIntenType) GetRegion3ra() RegisterIntenFieldRegion3raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldRegion3raMask) != 0
}

// SetRegion3ra Enable or disable interrupt for event REGION3RA
func (r *RegisterIntenType) SetRegion3ra(value RegisterIntenFieldRegion3raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldRegion3raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldRegion3raMask)
	}
}

type RegisterIntenFieldPregion0waEnumType bool

const (
	// RegisterIntenFieldPregion0waEnumDisabled Disable
	RegisterIntenFieldPregion0waEnumDisabled RegisterIntenFieldPregion0waEnumType = false

	// RegisterIntenFieldPregion0waEnumEnabled Enable
	RegisterIntenFieldPregion0waEnumEnabled RegisterIntenFieldPregion0waEnumType = true

	RegisterIntenFieldPregion0waShift = 24
	RegisterIntenFieldPregion0waMask  = 0x1000000
)

// GetPregion0wa Enable or disable interrupt for event PREGION0WA
func (r *RegisterIntenType) GetPregion0wa() RegisterIntenFieldPregion0waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldPregion0waMask) != 0
}

// SetPregion0wa Enable or disable interrupt for event PREGION0WA
func (r *RegisterIntenType) SetPregion0wa(value RegisterIntenFieldPregion0waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldPregion0waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldPregion0waMask)
	}
}

type RegisterIntenFieldPregion0raEnumType bool

const (
	// RegisterIntenFieldPregion0raEnumDisabled Disable
	RegisterIntenFieldPregion0raEnumDisabled RegisterIntenFieldPregion0raEnumType = false

	// RegisterIntenFieldPregion0raEnumEnabled Enable
	RegisterIntenFieldPregion0raEnumEnabled RegisterIntenFieldPregion0raEnumType = true

	RegisterIntenFieldPregion0raShift = 25
	RegisterIntenFieldPregion0raMask  = 0x2000000
)

// GetPregion0ra Enable or disable interrupt for event PREGION0RA
func (r *RegisterIntenType) GetPregion0ra() RegisterIntenFieldPregion0raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldPregion0raMask) != 0
}

// SetPregion0ra Enable or disable interrupt for event PREGION0RA
func (r *RegisterIntenType) SetPregion0ra(value RegisterIntenFieldPregion0raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldPregion0raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldPregion0raMask)
	}
}

type RegisterIntenFieldPregion1waEnumType bool

const (
	// RegisterIntenFieldPregion1waEnumDisabled Disable
	RegisterIntenFieldPregion1waEnumDisabled RegisterIntenFieldPregion1waEnumType = false

	// RegisterIntenFieldPregion1waEnumEnabled Enable
	RegisterIntenFieldPregion1waEnumEnabled RegisterIntenFieldPregion1waEnumType = true

	RegisterIntenFieldPregion1waShift = 26
	RegisterIntenFieldPregion1waMask  = 0x4000000
)

// GetPregion1wa Enable or disable interrupt for event PREGION1WA
func (r *RegisterIntenType) GetPregion1wa() RegisterIntenFieldPregion1waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldPregion1waMask) != 0
}

// SetPregion1wa Enable or disable interrupt for event PREGION1WA
func (r *RegisterIntenType) SetPregion1wa(value RegisterIntenFieldPregion1waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldPregion1waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldPregion1waMask)
	}
}

type RegisterIntenFieldPregion1raEnumType bool

const (
	// RegisterIntenFieldPregion1raEnumDisabled Disable
	RegisterIntenFieldPregion1raEnumDisabled RegisterIntenFieldPregion1raEnumType = false

	// RegisterIntenFieldPregion1raEnumEnabled Enable
	RegisterIntenFieldPregion1raEnumEnabled RegisterIntenFieldPregion1raEnumType = true

	RegisterIntenFieldPregion1raShift = 27
	RegisterIntenFieldPregion1raMask  = 0x8000000
)

// GetPregion1ra Enable or disable interrupt for event PREGION1RA
func (r *RegisterIntenType) GetPregion1ra() RegisterIntenFieldPregion1raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldPregion1raMask) != 0
}

// SetPregion1ra Enable or disable interrupt for event PREGION1RA
func (r *RegisterIntenType) SetPregion1ra(value RegisterIntenFieldPregion1raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldPregion1raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldPregion1raMask)
	}
}

// RegisterIntensetType Enable interrupt
type RegisterIntensetType uint32

func (r *RegisterIntensetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntensetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntensetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntensetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntensetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIntensetFieldRegion0waEnumType bool

const (
	// RegisterIntensetFieldRegion0waEnumDisabled Read: Disabled
	RegisterIntensetFieldRegion0waEnumDisabled RegisterIntensetFieldRegion0waEnumType = false

	// RegisterIntensetFieldRegion0waEnumEnabled Read: Enabled
	RegisterIntensetFieldRegion0waEnumEnabled RegisterIntensetFieldRegion0waEnumType = true

	// RegisterIntensetFieldRegion0waEnumSet Enable
	RegisterIntensetFieldRegion0waEnumSet RegisterIntensetFieldRegion0waEnumType = true

	RegisterIntensetFieldRegion0waShift = 0
	RegisterIntensetFieldRegion0waMask  = 0x1
)

// GetRegion0wa Write '1' to enable interrupt for event REGION0WA
func (r *RegisterIntensetType) GetRegion0wa() RegisterIntensetFieldRegion0waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldRegion0waMask) != 0
}

// SetRegion0wa Write '1' to enable interrupt for event REGION0WA
func (r *RegisterIntensetType) SetRegion0wa(value RegisterIntensetFieldRegion0waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldRegion0waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldRegion0waMask)
	}
}

type RegisterIntensetFieldRegion0raEnumType bool

const (
	// RegisterIntensetFieldRegion0raEnumDisabled Read: Disabled
	RegisterIntensetFieldRegion0raEnumDisabled RegisterIntensetFieldRegion0raEnumType = false

	// RegisterIntensetFieldRegion0raEnumEnabled Read: Enabled
	RegisterIntensetFieldRegion0raEnumEnabled RegisterIntensetFieldRegion0raEnumType = true

	// RegisterIntensetFieldRegion0raEnumSet Enable
	RegisterIntensetFieldRegion0raEnumSet RegisterIntensetFieldRegion0raEnumType = true

	RegisterIntensetFieldRegion0raShift = 1
	RegisterIntensetFieldRegion0raMask  = 0x2
)

// GetRegion0ra Write '1' to enable interrupt for event REGION0RA
func (r *RegisterIntensetType) GetRegion0ra() RegisterIntensetFieldRegion0raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldRegion0raMask) != 0
}

// SetRegion0ra Write '1' to enable interrupt for event REGION0RA
func (r *RegisterIntensetType) SetRegion0ra(value RegisterIntensetFieldRegion0raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldRegion0raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldRegion0raMask)
	}
}

type RegisterIntensetFieldRegion1waEnumType bool

const (
	// RegisterIntensetFieldRegion1waEnumDisabled Read: Disabled
	RegisterIntensetFieldRegion1waEnumDisabled RegisterIntensetFieldRegion1waEnumType = false

	// RegisterIntensetFieldRegion1waEnumEnabled Read: Enabled
	RegisterIntensetFieldRegion1waEnumEnabled RegisterIntensetFieldRegion1waEnumType = true

	// RegisterIntensetFieldRegion1waEnumSet Enable
	RegisterIntensetFieldRegion1waEnumSet RegisterIntensetFieldRegion1waEnumType = true

	RegisterIntensetFieldRegion1waShift = 2
	RegisterIntensetFieldRegion1waMask  = 0x4
)

// GetRegion1wa Write '1' to enable interrupt for event REGION1WA
func (r *RegisterIntensetType) GetRegion1wa() RegisterIntensetFieldRegion1waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldRegion1waMask) != 0
}

// SetRegion1wa Write '1' to enable interrupt for event REGION1WA
func (r *RegisterIntensetType) SetRegion1wa(value RegisterIntensetFieldRegion1waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldRegion1waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldRegion1waMask)
	}
}

type RegisterIntensetFieldRegion1raEnumType bool

const (
	// RegisterIntensetFieldRegion1raEnumDisabled Read: Disabled
	RegisterIntensetFieldRegion1raEnumDisabled RegisterIntensetFieldRegion1raEnumType = false

	// RegisterIntensetFieldRegion1raEnumEnabled Read: Enabled
	RegisterIntensetFieldRegion1raEnumEnabled RegisterIntensetFieldRegion1raEnumType = true

	// RegisterIntensetFieldRegion1raEnumSet Enable
	RegisterIntensetFieldRegion1raEnumSet RegisterIntensetFieldRegion1raEnumType = true

	RegisterIntensetFieldRegion1raShift = 3
	RegisterIntensetFieldRegion1raMask  = 0x8
)

// GetRegion1ra Write '1' to enable interrupt for event REGION1RA
func (r *RegisterIntensetType) GetRegion1ra() RegisterIntensetFieldRegion1raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldRegion1raMask) != 0
}

// SetRegion1ra Write '1' to enable interrupt for event REGION1RA
func (r *RegisterIntensetType) SetRegion1ra(value RegisterIntensetFieldRegion1raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldRegion1raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldRegion1raMask)
	}
}

type RegisterIntensetFieldRegion2waEnumType bool

const (
	// RegisterIntensetFieldRegion2waEnumDisabled Read: Disabled
	RegisterIntensetFieldRegion2waEnumDisabled RegisterIntensetFieldRegion2waEnumType = false

	// RegisterIntensetFieldRegion2waEnumEnabled Read: Enabled
	RegisterIntensetFieldRegion2waEnumEnabled RegisterIntensetFieldRegion2waEnumType = true

	// RegisterIntensetFieldRegion2waEnumSet Enable
	RegisterIntensetFieldRegion2waEnumSet RegisterIntensetFieldRegion2waEnumType = true

	RegisterIntensetFieldRegion2waShift = 4
	RegisterIntensetFieldRegion2waMask  = 0x10
)

// GetRegion2wa Write '1' to enable interrupt for event REGION2WA
func (r *RegisterIntensetType) GetRegion2wa() RegisterIntensetFieldRegion2waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldRegion2waMask) != 0
}

// SetRegion2wa Write '1' to enable interrupt for event REGION2WA
func (r *RegisterIntensetType) SetRegion2wa(value RegisterIntensetFieldRegion2waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldRegion2waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldRegion2waMask)
	}
}

type RegisterIntensetFieldRegion2raEnumType bool

const (
	// RegisterIntensetFieldRegion2raEnumDisabled Read: Disabled
	RegisterIntensetFieldRegion2raEnumDisabled RegisterIntensetFieldRegion2raEnumType = false

	// RegisterIntensetFieldRegion2raEnumEnabled Read: Enabled
	RegisterIntensetFieldRegion2raEnumEnabled RegisterIntensetFieldRegion2raEnumType = true

	// RegisterIntensetFieldRegion2raEnumSet Enable
	RegisterIntensetFieldRegion2raEnumSet RegisterIntensetFieldRegion2raEnumType = true

	RegisterIntensetFieldRegion2raShift = 5
	RegisterIntensetFieldRegion2raMask  = 0x20
)

// GetRegion2ra Write '1' to enable interrupt for event REGION2RA
func (r *RegisterIntensetType) GetRegion2ra() RegisterIntensetFieldRegion2raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldRegion2raMask) != 0
}

// SetRegion2ra Write '1' to enable interrupt for event REGION2RA
func (r *RegisterIntensetType) SetRegion2ra(value RegisterIntensetFieldRegion2raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldRegion2raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldRegion2raMask)
	}
}

type RegisterIntensetFieldRegion3waEnumType bool

const (
	// RegisterIntensetFieldRegion3waEnumDisabled Read: Disabled
	RegisterIntensetFieldRegion3waEnumDisabled RegisterIntensetFieldRegion3waEnumType = false

	// RegisterIntensetFieldRegion3waEnumEnabled Read: Enabled
	RegisterIntensetFieldRegion3waEnumEnabled RegisterIntensetFieldRegion3waEnumType = true

	// RegisterIntensetFieldRegion3waEnumSet Enable
	RegisterIntensetFieldRegion3waEnumSet RegisterIntensetFieldRegion3waEnumType = true

	RegisterIntensetFieldRegion3waShift = 6
	RegisterIntensetFieldRegion3waMask  = 0x40
)

// GetRegion3wa Write '1' to enable interrupt for event REGION3WA
func (r *RegisterIntensetType) GetRegion3wa() RegisterIntensetFieldRegion3waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldRegion3waMask) != 0
}

// SetRegion3wa Write '1' to enable interrupt for event REGION3WA
func (r *RegisterIntensetType) SetRegion3wa(value RegisterIntensetFieldRegion3waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldRegion3waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldRegion3waMask)
	}
}

type RegisterIntensetFieldRegion3raEnumType bool

const (
	// RegisterIntensetFieldRegion3raEnumDisabled Read: Disabled
	RegisterIntensetFieldRegion3raEnumDisabled RegisterIntensetFieldRegion3raEnumType = false

	// RegisterIntensetFieldRegion3raEnumEnabled Read: Enabled
	RegisterIntensetFieldRegion3raEnumEnabled RegisterIntensetFieldRegion3raEnumType = true

	// RegisterIntensetFieldRegion3raEnumSet Enable
	RegisterIntensetFieldRegion3raEnumSet RegisterIntensetFieldRegion3raEnumType = true

	RegisterIntensetFieldRegion3raShift = 7
	RegisterIntensetFieldRegion3raMask  = 0x80
)

// GetRegion3ra Write '1' to enable interrupt for event REGION3RA
func (r *RegisterIntensetType) GetRegion3ra() RegisterIntensetFieldRegion3raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldRegion3raMask) != 0
}

// SetRegion3ra Write '1' to enable interrupt for event REGION3RA
func (r *RegisterIntensetType) SetRegion3ra(value RegisterIntensetFieldRegion3raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldRegion3raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldRegion3raMask)
	}
}

type RegisterIntensetFieldPregion0waEnumType bool

const (
	// RegisterIntensetFieldPregion0waEnumDisabled Read: Disabled
	RegisterIntensetFieldPregion0waEnumDisabled RegisterIntensetFieldPregion0waEnumType = false

	// RegisterIntensetFieldPregion0waEnumEnabled Read: Enabled
	RegisterIntensetFieldPregion0waEnumEnabled RegisterIntensetFieldPregion0waEnumType = true

	// RegisterIntensetFieldPregion0waEnumSet Enable
	RegisterIntensetFieldPregion0waEnumSet RegisterIntensetFieldPregion0waEnumType = true

	RegisterIntensetFieldPregion0waShift = 24
	RegisterIntensetFieldPregion0waMask  = 0x1000000
)

// GetPregion0wa Write '1' to enable interrupt for event PREGION0WA
func (r *RegisterIntensetType) GetPregion0wa() RegisterIntensetFieldPregion0waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldPregion0waMask) != 0
}

// SetPregion0wa Write '1' to enable interrupt for event PREGION0WA
func (r *RegisterIntensetType) SetPregion0wa(value RegisterIntensetFieldPregion0waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldPregion0waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldPregion0waMask)
	}
}

type RegisterIntensetFieldPregion0raEnumType bool

const (
	// RegisterIntensetFieldPregion0raEnumDisabled Read: Disabled
	RegisterIntensetFieldPregion0raEnumDisabled RegisterIntensetFieldPregion0raEnumType = false

	// RegisterIntensetFieldPregion0raEnumEnabled Read: Enabled
	RegisterIntensetFieldPregion0raEnumEnabled RegisterIntensetFieldPregion0raEnumType = true

	// RegisterIntensetFieldPregion0raEnumSet Enable
	RegisterIntensetFieldPregion0raEnumSet RegisterIntensetFieldPregion0raEnumType = true

	RegisterIntensetFieldPregion0raShift = 25
	RegisterIntensetFieldPregion0raMask  = 0x2000000
)

// GetPregion0ra Write '1' to enable interrupt for event PREGION0RA
func (r *RegisterIntensetType) GetPregion0ra() RegisterIntensetFieldPregion0raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldPregion0raMask) != 0
}

// SetPregion0ra Write '1' to enable interrupt for event PREGION0RA
func (r *RegisterIntensetType) SetPregion0ra(value RegisterIntensetFieldPregion0raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldPregion0raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldPregion0raMask)
	}
}

type RegisterIntensetFieldPregion1waEnumType bool

const (
	// RegisterIntensetFieldPregion1waEnumDisabled Read: Disabled
	RegisterIntensetFieldPregion1waEnumDisabled RegisterIntensetFieldPregion1waEnumType = false

	// RegisterIntensetFieldPregion1waEnumEnabled Read: Enabled
	RegisterIntensetFieldPregion1waEnumEnabled RegisterIntensetFieldPregion1waEnumType = true

	// RegisterIntensetFieldPregion1waEnumSet Enable
	RegisterIntensetFieldPregion1waEnumSet RegisterIntensetFieldPregion1waEnumType = true

	RegisterIntensetFieldPregion1waShift = 26
	RegisterIntensetFieldPregion1waMask  = 0x4000000
)

// GetPregion1wa Write '1' to enable interrupt for event PREGION1WA
func (r *RegisterIntensetType) GetPregion1wa() RegisterIntensetFieldPregion1waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldPregion1waMask) != 0
}

// SetPregion1wa Write '1' to enable interrupt for event PREGION1WA
func (r *RegisterIntensetType) SetPregion1wa(value RegisterIntensetFieldPregion1waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldPregion1waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldPregion1waMask)
	}
}

type RegisterIntensetFieldPregion1raEnumType bool

const (
	// RegisterIntensetFieldPregion1raEnumDisabled Read: Disabled
	RegisterIntensetFieldPregion1raEnumDisabled RegisterIntensetFieldPregion1raEnumType = false

	// RegisterIntensetFieldPregion1raEnumEnabled Read: Enabled
	RegisterIntensetFieldPregion1raEnumEnabled RegisterIntensetFieldPregion1raEnumType = true

	// RegisterIntensetFieldPregion1raEnumSet Enable
	RegisterIntensetFieldPregion1raEnumSet RegisterIntensetFieldPregion1raEnumType = true

	RegisterIntensetFieldPregion1raShift = 27
	RegisterIntensetFieldPregion1raMask  = 0x8000000
)

// GetPregion1ra Write '1' to enable interrupt for event PREGION1RA
func (r *RegisterIntensetType) GetPregion1ra() RegisterIntensetFieldPregion1raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldPregion1raMask) != 0
}

// SetPregion1ra Write '1' to enable interrupt for event PREGION1RA
func (r *RegisterIntensetType) SetPregion1ra(value RegisterIntensetFieldPregion1raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldPregion1raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldPregion1raMask)
	}
}

// RegisterIntenclrType Disable interrupt
type RegisterIntenclrType uint32

func (r *RegisterIntenclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntenclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntenclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntenclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntenclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIntenclrFieldRegion0waEnumType bool

const (
	// RegisterIntenclrFieldRegion0waEnumDisabled Read: Disabled
	RegisterIntenclrFieldRegion0waEnumDisabled RegisterIntenclrFieldRegion0waEnumType = false

	// RegisterIntenclrFieldRegion0waEnumEnabled Read: Enabled
	RegisterIntenclrFieldRegion0waEnumEnabled RegisterIntenclrFieldRegion0waEnumType = true

	// RegisterIntenclrFieldRegion0waEnumClear Disable
	RegisterIntenclrFieldRegion0waEnumClear RegisterIntenclrFieldRegion0waEnumType = true

	RegisterIntenclrFieldRegion0waShift = 0
	RegisterIntenclrFieldRegion0waMask  = 0x1
)

// GetRegion0wa Write '1' to disable interrupt for event REGION0WA
func (r *RegisterIntenclrType) GetRegion0wa() RegisterIntenclrFieldRegion0waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldRegion0waMask) != 0
}

// SetRegion0wa Write '1' to disable interrupt for event REGION0WA
func (r *RegisterIntenclrType) SetRegion0wa(value RegisterIntenclrFieldRegion0waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldRegion0waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldRegion0waMask)
	}
}

type RegisterIntenclrFieldRegion0raEnumType bool

const (
	// RegisterIntenclrFieldRegion0raEnumDisabled Read: Disabled
	RegisterIntenclrFieldRegion0raEnumDisabled RegisterIntenclrFieldRegion0raEnumType = false

	// RegisterIntenclrFieldRegion0raEnumEnabled Read: Enabled
	RegisterIntenclrFieldRegion0raEnumEnabled RegisterIntenclrFieldRegion0raEnumType = true

	// RegisterIntenclrFieldRegion0raEnumClear Disable
	RegisterIntenclrFieldRegion0raEnumClear RegisterIntenclrFieldRegion0raEnumType = true

	RegisterIntenclrFieldRegion0raShift = 1
	RegisterIntenclrFieldRegion0raMask  = 0x2
)

// GetRegion0ra Write '1' to disable interrupt for event REGION0RA
func (r *RegisterIntenclrType) GetRegion0ra() RegisterIntenclrFieldRegion0raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldRegion0raMask) != 0
}

// SetRegion0ra Write '1' to disable interrupt for event REGION0RA
func (r *RegisterIntenclrType) SetRegion0ra(value RegisterIntenclrFieldRegion0raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldRegion0raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldRegion0raMask)
	}
}

type RegisterIntenclrFieldRegion1waEnumType bool

const (
	// RegisterIntenclrFieldRegion1waEnumDisabled Read: Disabled
	RegisterIntenclrFieldRegion1waEnumDisabled RegisterIntenclrFieldRegion1waEnumType = false

	// RegisterIntenclrFieldRegion1waEnumEnabled Read: Enabled
	RegisterIntenclrFieldRegion1waEnumEnabled RegisterIntenclrFieldRegion1waEnumType = true

	// RegisterIntenclrFieldRegion1waEnumClear Disable
	RegisterIntenclrFieldRegion1waEnumClear RegisterIntenclrFieldRegion1waEnumType = true

	RegisterIntenclrFieldRegion1waShift = 2
	RegisterIntenclrFieldRegion1waMask  = 0x4
)

// GetRegion1wa Write '1' to disable interrupt for event REGION1WA
func (r *RegisterIntenclrType) GetRegion1wa() RegisterIntenclrFieldRegion1waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldRegion1waMask) != 0
}

// SetRegion1wa Write '1' to disable interrupt for event REGION1WA
func (r *RegisterIntenclrType) SetRegion1wa(value RegisterIntenclrFieldRegion1waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldRegion1waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldRegion1waMask)
	}
}

type RegisterIntenclrFieldRegion1raEnumType bool

const (
	// RegisterIntenclrFieldRegion1raEnumDisabled Read: Disabled
	RegisterIntenclrFieldRegion1raEnumDisabled RegisterIntenclrFieldRegion1raEnumType = false

	// RegisterIntenclrFieldRegion1raEnumEnabled Read: Enabled
	RegisterIntenclrFieldRegion1raEnumEnabled RegisterIntenclrFieldRegion1raEnumType = true

	// RegisterIntenclrFieldRegion1raEnumClear Disable
	RegisterIntenclrFieldRegion1raEnumClear RegisterIntenclrFieldRegion1raEnumType = true

	RegisterIntenclrFieldRegion1raShift = 3
	RegisterIntenclrFieldRegion1raMask  = 0x8
)

// GetRegion1ra Write '1' to disable interrupt for event REGION1RA
func (r *RegisterIntenclrType) GetRegion1ra() RegisterIntenclrFieldRegion1raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldRegion1raMask) != 0
}

// SetRegion1ra Write '1' to disable interrupt for event REGION1RA
func (r *RegisterIntenclrType) SetRegion1ra(value RegisterIntenclrFieldRegion1raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldRegion1raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldRegion1raMask)
	}
}

type RegisterIntenclrFieldRegion2waEnumType bool

const (
	// RegisterIntenclrFieldRegion2waEnumDisabled Read: Disabled
	RegisterIntenclrFieldRegion2waEnumDisabled RegisterIntenclrFieldRegion2waEnumType = false

	// RegisterIntenclrFieldRegion2waEnumEnabled Read: Enabled
	RegisterIntenclrFieldRegion2waEnumEnabled RegisterIntenclrFieldRegion2waEnumType = true

	// RegisterIntenclrFieldRegion2waEnumClear Disable
	RegisterIntenclrFieldRegion2waEnumClear RegisterIntenclrFieldRegion2waEnumType = true

	RegisterIntenclrFieldRegion2waShift = 4
	RegisterIntenclrFieldRegion2waMask  = 0x10
)

// GetRegion2wa Write '1' to disable interrupt for event REGION2WA
func (r *RegisterIntenclrType) GetRegion2wa() RegisterIntenclrFieldRegion2waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldRegion2waMask) != 0
}

// SetRegion2wa Write '1' to disable interrupt for event REGION2WA
func (r *RegisterIntenclrType) SetRegion2wa(value RegisterIntenclrFieldRegion2waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldRegion2waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldRegion2waMask)
	}
}

type RegisterIntenclrFieldRegion2raEnumType bool

const (
	// RegisterIntenclrFieldRegion2raEnumDisabled Read: Disabled
	RegisterIntenclrFieldRegion2raEnumDisabled RegisterIntenclrFieldRegion2raEnumType = false

	// RegisterIntenclrFieldRegion2raEnumEnabled Read: Enabled
	RegisterIntenclrFieldRegion2raEnumEnabled RegisterIntenclrFieldRegion2raEnumType = true

	// RegisterIntenclrFieldRegion2raEnumClear Disable
	RegisterIntenclrFieldRegion2raEnumClear RegisterIntenclrFieldRegion2raEnumType = true

	RegisterIntenclrFieldRegion2raShift = 5
	RegisterIntenclrFieldRegion2raMask  = 0x20
)

// GetRegion2ra Write '1' to disable interrupt for event REGION2RA
func (r *RegisterIntenclrType) GetRegion2ra() RegisterIntenclrFieldRegion2raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldRegion2raMask) != 0
}

// SetRegion2ra Write '1' to disable interrupt for event REGION2RA
func (r *RegisterIntenclrType) SetRegion2ra(value RegisterIntenclrFieldRegion2raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldRegion2raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldRegion2raMask)
	}
}

type RegisterIntenclrFieldRegion3waEnumType bool

const (
	// RegisterIntenclrFieldRegion3waEnumDisabled Read: Disabled
	RegisterIntenclrFieldRegion3waEnumDisabled RegisterIntenclrFieldRegion3waEnumType = false

	// RegisterIntenclrFieldRegion3waEnumEnabled Read: Enabled
	RegisterIntenclrFieldRegion3waEnumEnabled RegisterIntenclrFieldRegion3waEnumType = true

	// RegisterIntenclrFieldRegion3waEnumClear Disable
	RegisterIntenclrFieldRegion3waEnumClear RegisterIntenclrFieldRegion3waEnumType = true

	RegisterIntenclrFieldRegion3waShift = 6
	RegisterIntenclrFieldRegion3waMask  = 0x40
)

// GetRegion3wa Write '1' to disable interrupt for event REGION3WA
func (r *RegisterIntenclrType) GetRegion3wa() RegisterIntenclrFieldRegion3waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldRegion3waMask) != 0
}

// SetRegion3wa Write '1' to disable interrupt for event REGION3WA
func (r *RegisterIntenclrType) SetRegion3wa(value RegisterIntenclrFieldRegion3waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldRegion3waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldRegion3waMask)
	}
}

type RegisterIntenclrFieldRegion3raEnumType bool

const (
	// RegisterIntenclrFieldRegion3raEnumDisabled Read: Disabled
	RegisterIntenclrFieldRegion3raEnumDisabled RegisterIntenclrFieldRegion3raEnumType = false

	// RegisterIntenclrFieldRegion3raEnumEnabled Read: Enabled
	RegisterIntenclrFieldRegion3raEnumEnabled RegisterIntenclrFieldRegion3raEnumType = true

	// RegisterIntenclrFieldRegion3raEnumClear Disable
	RegisterIntenclrFieldRegion3raEnumClear RegisterIntenclrFieldRegion3raEnumType = true

	RegisterIntenclrFieldRegion3raShift = 7
	RegisterIntenclrFieldRegion3raMask  = 0x80
)

// GetRegion3ra Write '1' to disable interrupt for event REGION3RA
func (r *RegisterIntenclrType) GetRegion3ra() RegisterIntenclrFieldRegion3raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldRegion3raMask) != 0
}

// SetRegion3ra Write '1' to disable interrupt for event REGION3RA
func (r *RegisterIntenclrType) SetRegion3ra(value RegisterIntenclrFieldRegion3raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldRegion3raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldRegion3raMask)
	}
}

type RegisterIntenclrFieldPregion0waEnumType bool

const (
	// RegisterIntenclrFieldPregion0waEnumDisabled Read: Disabled
	RegisterIntenclrFieldPregion0waEnumDisabled RegisterIntenclrFieldPregion0waEnumType = false

	// RegisterIntenclrFieldPregion0waEnumEnabled Read: Enabled
	RegisterIntenclrFieldPregion0waEnumEnabled RegisterIntenclrFieldPregion0waEnumType = true

	// RegisterIntenclrFieldPregion0waEnumClear Disable
	RegisterIntenclrFieldPregion0waEnumClear RegisterIntenclrFieldPregion0waEnumType = true

	RegisterIntenclrFieldPregion0waShift = 24
	RegisterIntenclrFieldPregion0waMask  = 0x1000000
)

// GetPregion0wa Write '1' to disable interrupt for event PREGION0WA
func (r *RegisterIntenclrType) GetPregion0wa() RegisterIntenclrFieldPregion0waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldPregion0waMask) != 0
}

// SetPregion0wa Write '1' to disable interrupt for event PREGION0WA
func (r *RegisterIntenclrType) SetPregion0wa(value RegisterIntenclrFieldPregion0waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldPregion0waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldPregion0waMask)
	}
}

type RegisterIntenclrFieldPregion0raEnumType bool

const (
	// RegisterIntenclrFieldPregion0raEnumDisabled Read: Disabled
	RegisterIntenclrFieldPregion0raEnumDisabled RegisterIntenclrFieldPregion0raEnumType = false

	// RegisterIntenclrFieldPregion0raEnumEnabled Read: Enabled
	RegisterIntenclrFieldPregion0raEnumEnabled RegisterIntenclrFieldPregion0raEnumType = true

	// RegisterIntenclrFieldPregion0raEnumClear Disable
	RegisterIntenclrFieldPregion0raEnumClear RegisterIntenclrFieldPregion0raEnumType = true

	RegisterIntenclrFieldPregion0raShift = 25
	RegisterIntenclrFieldPregion0raMask  = 0x2000000
)

// GetPregion0ra Write '1' to disable interrupt for event PREGION0RA
func (r *RegisterIntenclrType) GetPregion0ra() RegisterIntenclrFieldPregion0raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldPregion0raMask) != 0
}

// SetPregion0ra Write '1' to disable interrupt for event PREGION0RA
func (r *RegisterIntenclrType) SetPregion0ra(value RegisterIntenclrFieldPregion0raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldPregion0raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldPregion0raMask)
	}
}

type RegisterIntenclrFieldPregion1waEnumType bool

const (
	// RegisterIntenclrFieldPregion1waEnumDisabled Read: Disabled
	RegisterIntenclrFieldPregion1waEnumDisabled RegisterIntenclrFieldPregion1waEnumType = false

	// RegisterIntenclrFieldPregion1waEnumEnabled Read: Enabled
	RegisterIntenclrFieldPregion1waEnumEnabled RegisterIntenclrFieldPregion1waEnumType = true

	// RegisterIntenclrFieldPregion1waEnumClear Disable
	RegisterIntenclrFieldPregion1waEnumClear RegisterIntenclrFieldPregion1waEnumType = true

	RegisterIntenclrFieldPregion1waShift = 26
	RegisterIntenclrFieldPregion1waMask  = 0x4000000
)

// GetPregion1wa Write '1' to disable interrupt for event PREGION1WA
func (r *RegisterIntenclrType) GetPregion1wa() RegisterIntenclrFieldPregion1waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldPregion1waMask) != 0
}

// SetPregion1wa Write '1' to disable interrupt for event PREGION1WA
func (r *RegisterIntenclrType) SetPregion1wa(value RegisterIntenclrFieldPregion1waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldPregion1waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldPregion1waMask)
	}
}

type RegisterIntenclrFieldPregion1raEnumType bool

const (
	// RegisterIntenclrFieldPregion1raEnumDisabled Read: Disabled
	RegisterIntenclrFieldPregion1raEnumDisabled RegisterIntenclrFieldPregion1raEnumType = false

	// RegisterIntenclrFieldPregion1raEnumEnabled Read: Enabled
	RegisterIntenclrFieldPregion1raEnumEnabled RegisterIntenclrFieldPregion1raEnumType = true

	// RegisterIntenclrFieldPregion1raEnumClear Disable
	RegisterIntenclrFieldPregion1raEnumClear RegisterIntenclrFieldPregion1raEnumType = true

	RegisterIntenclrFieldPregion1raShift = 27
	RegisterIntenclrFieldPregion1raMask  = 0x8000000
)

// GetPregion1ra Write '1' to disable interrupt for event PREGION1RA
func (r *RegisterIntenclrType) GetPregion1ra() RegisterIntenclrFieldPregion1raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldPregion1raMask) != 0
}

// SetPregion1ra Write '1' to disable interrupt for event PREGION1RA
func (r *RegisterIntenclrType) SetPregion1ra(value RegisterIntenclrFieldPregion1raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldPregion1raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldPregion1raMask)
	}
}

// RegisterNmienType Enable or disable interrupt
type RegisterNmienType uint32

func (r *RegisterNmienType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNmienType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNmienType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNmienType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNmienType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterNmienFieldRegion0waEnumType bool

const (
	// RegisterNmienFieldRegion0waEnumDisabled Disable
	RegisterNmienFieldRegion0waEnumDisabled RegisterNmienFieldRegion0waEnumType = false

	// RegisterNmienFieldRegion0waEnumEnabled Enable
	RegisterNmienFieldRegion0waEnumEnabled RegisterNmienFieldRegion0waEnumType = true

	RegisterNmienFieldRegion0waShift = 0
	RegisterNmienFieldRegion0waMask  = 0x1
)

// GetRegion0wa Enable or disable interrupt for event REGION0WA
func (r *RegisterNmienType) GetRegion0wa() RegisterNmienFieldRegion0waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNmienFieldRegion0waMask) != 0
}

// SetRegion0wa Enable or disable interrupt for event REGION0WA
func (r *RegisterNmienType) SetRegion0wa(value RegisterNmienFieldRegion0waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNmienFieldRegion0waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNmienFieldRegion0waMask)
	}
}

type RegisterNmienFieldRegion0raEnumType bool

const (
	// RegisterNmienFieldRegion0raEnumDisabled Disable
	RegisterNmienFieldRegion0raEnumDisabled RegisterNmienFieldRegion0raEnumType = false

	// RegisterNmienFieldRegion0raEnumEnabled Enable
	RegisterNmienFieldRegion0raEnumEnabled RegisterNmienFieldRegion0raEnumType = true

	RegisterNmienFieldRegion0raShift = 1
	RegisterNmienFieldRegion0raMask  = 0x2
)

// GetRegion0ra Enable or disable interrupt for event REGION0RA
func (r *RegisterNmienType) GetRegion0ra() RegisterNmienFieldRegion0raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNmienFieldRegion0raMask) != 0
}

// SetRegion0ra Enable or disable interrupt for event REGION0RA
func (r *RegisterNmienType) SetRegion0ra(value RegisterNmienFieldRegion0raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNmienFieldRegion0raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNmienFieldRegion0raMask)
	}
}

type RegisterNmienFieldRegion1waEnumType bool

const (
	// RegisterNmienFieldRegion1waEnumDisabled Disable
	RegisterNmienFieldRegion1waEnumDisabled RegisterNmienFieldRegion1waEnumType = false

	// RegisterNmienFieldRegion1waEnumEnabled Enable
	RegisterNmienFieldRegion1waEnumEnabled RegisterNmienFieldRegion1waEnumType = true

	RegisterNmienFieldRegion1waShift = 2
	RegisterNmienFieldRegion1waMask  = 0x4
)

// GetRegion1wa Enable or disable interrupt for event REGION1WA
func (r *RegisterNmienType) GetRegion1wa() RegisterNmienFieldRegion1waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNmienFieldRegion1waMask) != 0
}

// SetRegion1wa Enable or disable interrupt for event REGION1WA
func (r *RegisterNmienType) SetRegion1wa(value RegisterNmienFieldRegion1waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNmienFieldRegion1waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNmienFieldRegion1waMask)
	}
}

type RegisterNmienFieldRegion1raEnumType bool

const (
	// RegisterNmienFieldRegion1raEnumDisabled Disable
	RegisterNmienFieldRegion1raEnumDisabled RegisterNmienFieldRegion1raEnumType = false

	// RegisterNmienFieldRegion1raEnumEnabled Enable
	RegisterNmienFieldRegion1raEnumEnabled RegisterNmienFieldRegion1raEnumType = true

	RegisterNmienFieldRegion1raShift = 3
	RegisterNmienFieldRegion1raMask  = 0x8
)

// GetRegion1ra Enable or disable interrupt for event REGION1RA
func (r *RegisterNmienType) GetRegion1ra() RegisterNmienFieldRegion1raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNmienFieldRegion1raMask) != 0
}

// SetRegion1ra Enable or disable interrupt for event REGION1RA
func (r *RegisterNmienType) SetRegion1ra(value RegisterNmienFieldRegion1raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNmienFieldRegion1raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNmienFieldRegion1raMask)
	}
}

type RegisterNmienFieldRegion2waEnumType bool

const (
	// RegisterNmienFieldRegion2waEnumDisabled Disable
	RegisterNmienFieldRegion2waEnumDisabled RegisterNmienFieldRegion2waEnumType = false

	// RegisterNmienFieldRegion2waEnumEnabled Enable
	RegisterNmienFieldRegion2waEnumEnabled RegisterNmienFieldRegion2waEnumType = true

	RegisterNmienFieldRegion2waShift = 4
	RegisterNmienFieldRegion2waMask  = 0x10
)

// GetRegion2wa Enable or disable interrupt for event REGION2WA
func (r *RegisterNmienType) GetRegion2wa() RegisterNmienFieldRegion2waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNmienFieldRegion2waMask) != 0
}

// SetRegion2wa Enable or disable interrupt for event REGION2WA
func (r *RegisterNmienType) SetRegion2wa(value RegisterNmienFieldRegion2waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNmienFieldRegion2waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNmienFieldRegion2waMask)
	}
}

type RegisterNmienFieldRegion2raEnumType bool

const (
	// RegisterNmienFieldRegion2raEnumDisabled Disable
	RegisterNmienFieldRegion2raEnumDisabled RegisterNmienFieldRegion2raEnumType = false

	// RegisterNmienFieldRegion2raEnumEnabled Enable
	RegisterNmienFieldRegion2raEnumEnabled RegisterNmienFieldRegion2raEnumType = true

	RegisterNmienFieldRegion2raShift = 5
	RegisterNmienFieldRegion2raMask  = 0x20
)

// GetRegion2ra Enable or disable interrupt for event REGION2RA
func (r *RegisterNmienType) GetRegion2ra() RegisterNmienFieldRegion2raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNmienFieldRegion2raMask) != 0
}

// SetRegion2ra Enable or disable interrupt for event REGION2RA
func (r *RegisterNmienType) SetRegion2ra(value RegisterNmienFieldRegion2raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNmienFieldRegion2raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNmienFieldRegion2raMask)
	}
}

type RegisterNmienFieldRegion3waEnumType bool

const (
	// RegisterNmienFieldRegion3waEnumDisabled Disable
	RegisterNmienFieldRegion3waEnumDisabled RegisterNmienFieldRegion3waEnumType = false

	// RegisterNmienFieldRegion3waEnumEnabled Enable
	RegisterNmienFieldRegion3waEnumEnabled RegisterNmienFieldRegion3waEnumType = true

	RegisterNmienFieldRegion3waShift = 6
	RegisterNmienFieldRegion3waMask  = 0x40
)

// GetRegion3wa Enable or disable interrupt for event REGION3WA
func (r *RegisterNmienType) GetRegion3wa() RegisterNmienFieldRegion3waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNmienFieldRegion3waMask) != 0
}

// SetRegion3wa Enable or disable interrupt for event REGION3WA
func (r *RegisterNmienType) SetRegion3wa(value RegisterNmienFieldRegion3waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNmienFieldRegion3waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNmienFieldRegion3waMask)
	}
}

type RegisterNmienFieldRegion3raEnumType bool

const (
	// RegisterNmienFieldRegion3raEnumDisabled Disable
	RegisterNmienFieldRegion3raEnumDisabled RegisterNmienFieldRegion3raEnumType = false

	// RegisterNmienFieldRegion3raEnumEnabled Enable
	RegisterNmienFieldRegion3raEnumEnabled RegisterNmienFieldRegion3raEnumType = true

	RegisterNmienFieldRegion3raShift = 7
	RegisterNmienFieldRegion3raMask  = 0x80
)

// GetRegion3ra Enable or disable interrupt for event REGION3RA
func (r *RegisterNmienType) GetRegion3ra() RegisterNmienFieldRegion3raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNmienFieldRegion3raMask) != 0
}

// SetRegion3ra Enable or disable interrupt for event REGION3RA
func (r *RegisterNmienType) SetRegion3ra(value RegisterNmienFieldRegion3raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNmienFieldRegion3raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNmienFieldRegion3raMask)
	}
}

type RegisterNmienFieldPregion0waEnumType bool

const (
	// RegisterNmienFieldPregion0waEnumDisabled Disable
	RegisterNmienFieldPregion0waEnumDisabled RegisterNmienFieldPregion0waEnumType = false

	// RegisterNmienFieldPregion0waEnumEnabled Enable
	RegisterNmienFieldPregion0waEnumEnabled RegisterNmienFieldPregion0waEnumType = true

	RegisterNmienFieldPregion0waShift = 24
	RegisterNmienFieldPregion0waMask  = 0x1000000
)

// GetPregion0wa Enable or disable interrupt for event PREGION0WA
func (r *RegisterNmienType) GetPregion0wa() RegisterNmienFieldPregion0waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNmienFieldPregion0waMask) != 0
}

// SetPregion0wa Enable or disable interrupt for event PREGION0WA
func (r *RegisterNmienType) SetPregion0wa(value RegisterNmienFieldPregion0waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNmienFieldPregion0waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNmienFieldPregion0waMask)
	}
}

type RegisterNmienFieldPregion0raEnumType bool

const (
	// RegisterNmienFieldPregion0raEnumDisabled Disable
	RegisterNmienFieldPregion0raEnumDisabled RegisterNmienFieldPregion0raEnumType = false

	// RegisterNmienFieldPregion0raEnumEnabled Enable
	RegisterNmienFieldPregion0raEnumEnabled RegisterNmienFieldPregion0raEnumType = true

	RegisterNmienFieldPregion0raShift = 25
	RegisterNmienFieldPregion0raMask  = 0x2000000
)

// GetPregion0ra Enable or disable interrupt for event PREGION0RA
func (r *RegisterNmienType) GetPregion0ra() RegisterNmienFieldPregion0raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNmienFieldPregion0raMask) != 0
}

// SetPregion0ra Enable or disable interrupt for event PREGION0RA
func (r *RegisterNmienType) SetPregion0ra(value RegisterNmienFieldPregion0raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNmienFieldPregion0raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNmienFieldPregion0raMask)
	}
}

type RegisterNmienFieldPregion1waEnumType bool

const (
	// RegisterNmienFieldPregion1waEnumDisabled Disable
	RegisterNmienFieldPregion1waEnumDisabled RegisterNmienFieldPregion1waEnumType = false

	// RegisterNmienFieldPregion1waEnumEnabled Enable
	RegisterNmienFieldPregion1waEnumEnabled RegisterNmienFieldPregion1waEnumType = true

	RegisterNmienFieldPregion1waShift = 26
	RegisterNmienFieldPregion1waMask  = 0x4000000
)

// GetPregion1wa Enable or disable interrupt for event PREGION1WA
func (r *RegisterNmienType) GetPregion1wa() RegisterNmienFieldPregion1waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNmienFieldPregion1waMask) != 0
}

// SetPregion1wa Enable or disable interrupt for event PREGION1WA
func (r *RegisterNmienType) SetPregion1wa(value RegisterNmienFieldPregion1waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNmienFieldPregion1waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNmienFieldPregion1waMask)
	}
}

type RegisterNmienFieldPregion1raEnumType bool

const (
	// RegisterNmienFieldPregion1raEnumDisabled Disable
	RegisterNmienFieldPregion1raEnumDisabled RegisterNmienFieldPregion1raEnumType = false

	// RegisterNmienFieldPregion1raEnumEnabled Enable
	RegisterNmienFieldPregion1raEnumEnabled RegisterNmienFieldPregion1raEnumType = true

	RegisterNmienFieldPregion1raShift = 27
	RegisterNmienFieldPregion1raMask  = 0x8000000
)

// GetPregion1ra Enable or disable interrupt for event PREGION1RA
func (r *RegisterNmienType) GetPregion1ra() RegisterNmienFieldPregion1raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNmienFieldPregion1raMask) != 0
}

// SetPregion1ra Enable or disable interrupt for event PREGION1RA
func (r *RegisterNmienType) SetPregion1ra(value RegisterNmienFieldPregion1raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNmienFieldPregion1raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNmienFieldPregion1raMask)
	}
}

// RegisterNmiensetType Enable interrupt
type RegisterNmiensetType uint32

func (r *RegisterNmiensetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNmiensetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNmiensetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNmiensetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNmiensetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterNmiensetFieldRegion0waEnumType bool

const (
	// RegisterNmiensetFieldRegion0waEnumDisabled Read: Disabled
	RegisterNmiensetFieldRegion0waEnumDisabled RegisterNmiensetFieldRegion0waEnumType = false

	// RegisterNmiensetFieldRegion0waEnumEnabled Read: Enabled
	RegisterNmiensetFieldRegion0waEnumEnabled RegisterNmiensetFieldRegion0waEnumType = true

	// RegisterNmiensetFieldRegion0waEnumSet Enable
	RegisterNmiensetFieldRegion0waEnumSet RegisterNmiensetFieldRegion0waEnumType = true

	RegisterNmiensetFieldRegion0waShift = 0
	RegisterNmiensetFieldRegion0waMask  = 0x1
)

// GetRegion0wa Write '1' to enable interrupt for event REGION0WA
func (r *RegisterNmiensetType) GetRegion0wa() RegisterNmiensetFieldRegion0waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNmiensetFieldRegion0waMask) != 0
}

// SetRegion0wa Write '1' to enable interrupt for event REGION0WA
func (r *RegisterNmiensetType) SetRegion0wa(value RegisterNmiensetFieldRegion0waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNmiensetFieldRegion0waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNmiensetFieldRegion0waMask)
	}
}

type RegisterNmiensetFieldRegion0raEnumType bool

const (
	// RegisterNmiensetFieldRegion0raEnumDisabled Read: Disabled
	RegisterNmiensetFieldRegion0raEnumDisabled RegisterNmiensetFieldRegion0raEnumType = false

	// RegisterNmiensetFieldRegion0raEnumEnabled Read: Enabled
	RegisterNmiensetFieldRegion0raEnumEnabled RegisterNmiensetFieldRegion0raEnumType = true

	// RegisterNmiensetFieldRegion0raEnumSet Enable
	RegisterNmiensetFieldRegion0raEnumSet RegisterNmiensetFieldRegion0raEnumType = true

	RegisterNmiensetFieldRegion0raShift = 1
	RegisterNmiensetFieldRegion0raMask  = 0x2
)

// GetRegion0ra Write '1' to enable interrupt for event REGION0RA
func (r *RegisterNmiensetType) GetRegion0ra() RegisterNmiensetFieldRegion0raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNmiensetFieldRegion0raMask) != 0
}

// SetRegion0ra Write '1' to enable interrupt for event REGION0RA
func (r *RegisterNmiensetType) SetRegion0ra(value RegisterNmiensetFieldRegion0raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNmiensetFieldRegion0raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNmiensetFieldRegion0raMask)
	}
}

type RegisterNmiensetFieldRegion1waEnumType bool

const (
	// RegisterNmiensetFieldRegion1waEnumDisabled Read: Disabled
	RegisterNmiensetFieldRegion1waEnumDisabled RegisterNmiensetFieldRegion1waEnumType = false

	// RegisterNmiensetFieldRegion1waEnumEnabled Read: Enabled
	RegisterNmiensetFieldRegion1waEnumEnabled RegisterNmiensetFieldRegion1waEnumType = true

	// RegisterNmiensetFieldRegion1waEnumSet Enable
	RegisterNmiensetFieldRegion1waEnumSet RegisterNmiensetFieldRegion1waEnumType = true

	RegisterNmiensetFieldRegion1waShift = 2
	RegisterNmiensetFieldRegion1waMask  = 0x4
)

// GetRegion1wa Write '1' to enable interrupt for event REGION1WA
func (r *RegisterNmiensetType) GetRegion1wa() RegisterNmiensetFieldRegion1waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNmiensetFieldRegion1waMask) != 0
}

// SetRegion1wa Write '1' to enable interrupt for event REGION1WA
func (r *RegisterNmiensetType) SetRegion1wa(value RegisterNmiensetFieldRegion1waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNmiensetFieldRegion1waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNmiensetFieldRegion1waMask)
	}
}

type RegisterNmiensetFieldRegion1raEnumType bool

const (
	// RegisterNmiensetFieldRegion1raEnumDisabled Read: Disabled
	RegisterNmiensetFieldRegion1raEnumDisabled RegisterNmiensetFieldRegion1raEnumType = false

	// RegisterNmiensetFieldRegion1raEnumEnabled Read: Enabled
	RegisterNmiensetFieldRegion1raEnumEnabled RegisterNmiensetFieldRegion1raEnumType = true

	// RegisterNmiensetFieldRegion1raEnumSet Enable
	RegisterNmiensetFieldRegion1raEnumSet RegisterNmiensetFieldRegion1raEnumType = true

	RegisterNmiensetFieldRegion1raShift = 3
	RegisterNmiensetFieldRegion1raMask  = 0x8
)

// GetRegion1ra Write '1' to enable interrupt for event REGION1RA
func (r *RegisterNmiensetType) GetRegion1ra() RegisterNmiensetFieldRegion1raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNmiensetFieldRegion1raMask) != 0
}

// SetRegion1ra Write '1' to enable interrupt for event REGION1RA
func (r *RegisterNmiensetType) SetRegion1ra(value RegisterNmiensetFieldRegion1raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNmiensetFieldRegion1raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNmiensetFieldRegion1raMask)
	}
}

type RegisterNmiensetFieldRegion2waEnumType bool

const (
	// RegisterNmiensetFieldRegion2waEnumDisabled Read: Disabled
	RegisterNmiensetFieldRegion2waEnumDisabled RegisterNmiensetFieldRegion2waEnumType = false

	// RegisterNmiensetFieldRegion2waEnumEnabled Read: Enabled
	RegisterNmiensetFieldRegion2waEnumEnabled RegisterNmiensetFieldRegion2waEnumType = true

	// RegisterNmiensetFieldRegion2waEnumSet Enable
	RegisterNmiensetFieldRegion2waEnumSet RegisterNmiensetFieldRegion2waEnumType = true

	RegisterNmiensetFieldRegion2waShift = 4
	RegisterNmiensetFieldRegion2waMask  = 0x10
)

// GetRegion2wa Write '1' to enable interrupt for event REGION2WA
func (r *RegisterNmiensetType) GetRegion2wa() RegisterNmiensetFieldRegion2waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNmiensetFieldRegion2waMask) != 0
}

// SetRegion2wa Write '1' to enable interrupt for event REGION2WA
func (r *RegisterNmiensetType) SetRegion2wa(value RegisterNmiensetFieldRegion2waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNmiensetFieldRegion2waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNmiensetFieldRegion2waMask)
	}
}

type RegisterNmiensetFieldRegion2raEnumType bool

const (
	// RegisterNmiensetFieldRegion2raEnumDisabled Read: Disabled
	RegisterNmiensetFieldRegion2raEnumDisabled RegisterNmiensetFieldRegion2raEnumType = false

	// RegisterNmiensetFieldRegion2raEnumEnabled Read: Enabled
	RegisterNmiensetFieldRegion2raEnumEnabled RegisterNmiensetFieldRegion2raEnumType = true

	// RegisterNmiensetFieldRegion2raEnumSet Enable
	RegisterNmiensetFieldRegion2raEnumSet RegisterNmiensetFieldRegion2raEnumType = true

	RegisterNmiensetFieldRegion2raShift = 5
	RegisterNmiensetFieldRegion2raMask  = 0x20
)

// GetRegion2ra Write '1' to enable interrupt for event REGION2RA
func (r *RegisterNmiensetType) GetRegion2ra() RegisterNmiensetFieldRegion2raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNmiensetFieldRegion2raMask) != 0
}

// SetRegion2ra Write '1' to enable interrupt for event REGION2RA
func (r *RegisterNmiensetType) SetRegion2ra(value RegisterNmiensetFieldRegion2raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNmiensetFieldRegion2raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNmiensetFieldRegion2raMask)
	}
}

type RegisterNmiensetFieldRegion3waEnumType bool

const (
	// RegisterNmiensetFieldRegion3waEnumDisabled Read: Disabled
	RegisterNmiensetFieldRegion3waEnumDisabled RegisterNmiensetFieldRegion3waEnumType = false

	// RegisterNmiensetFieldRegion3waEnumEnabled Read: Enabled
	RegisterNmiensetFieldRegion3waEnumEnabled RegisterNmiensetFieldRegion3waEnumType = true

	// RegisterNmiensetFieldRegion3waEnumSet Enable
	RegisterNmiensetFieldRegion3waEnumSet RegisterNmiensetFieldRegion3waEnumType = true

	RegisterNmiensetFieldRegion3waShift = 6
	RegisterNmiensetFieldRegion3waMask  = 0x40
)

// GetRegion3wa Write '1' to enable interrupt for event REGION3WA
func (r *RegisterNmiensetType) GetRegion3wa() RegisterNmiensetFieldRegion3waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNmiensetFieldRegion3waMask) != 0
}

// SetRegion3wa Write '1' to enable interrupt for event REGION3WA
func (r *RegisterNmiensetType) SetRegion3wa(value RegisterNmiensetFieldRegion3waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNmiensetFieldRegion3waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNmiensetFieldRegion3waMask)
	}
}

type RegisterNmiensetFieldRegion3raEnumType bool

const (
	// RegisterNmiensetFieldRegion3raEnumDisabled Read: Disabled
	RegisterNmiensetFieldRegion3raEnumDisabled RegisterNmiensetFieldRegion3raEnumType = false

	// RegisterNmiensetFieldRegion3raEnumEnabled Read: Enabled
	RegisterNmiensetFieldRegion3raEnumEnabled RegisterNmiensetFieldRegion3raEnumType = true

	// RegisterNmiensetFieldRegion3raEnumSet Enable
	RegisterNmiensetFieldRegion3raEnumSet RegisterNmiensetFieldRegion3raEnumType = true

	RegisterNmiensetFieldRegion3raShift = 7
	RegisterNmiensetFieldRegion3raMask  = 0x80
)

// GetRegion3ra Write '1' to enable interrupt for event REGION3RA
func (r *RegisterNmiensetType) GetRegion3ra() RegisterNmiensetFieldRegion3raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNmiensetFieldRegion3raMask) != 0
}

// SetRegion3ra Write '1' to enable interrupt for event REGION3RA
func (r *RegisterNmiensetType) SetRegion3ra(value RegisterNmiensetFieldRegion3raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNmiensetFieldRegion3raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNmiensetFieldRegion3raMask)
	}
}

type RegisterNmiensetFieldPregion0waEnumType bool

const (
	// RegisterNmiensetFieldPregion0waEnumDisabled Read: Disabled
	RegisterNmiensetFieldPregion0waEnumDisabled RegisterNmiensetFieldPregion0waEnumType = false

	// RegisterNmiensetFieldPregion0waEnumEnabled Read: Enabled
	RegisterNmiensetFieldPregion0waEnumEnabled RegisterNmiensetFieldPregion0waEnumType = true

	// RegisterNmiensetFieldPregion0waEnumSet Enable
	RegisterNmiensetFieldPregion0waEnumSet RegisterNmiensetFieldPregion0waEnumType = true

	RegisterNmiensetFieldPregion0waShift = 24
	RegisterNmiensetFieldPregion0waMask  = 0x1000000
)

// GetPregion0wa Write '1' to enable interrupt for event PREGION0WA
func (r *RegisterNmiensetType) GetPregion0wa() RegisterNmiensetFieldPregion0waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNmiensetFieldPregion0waMask) != 0
}

// SetPregion0wa Write '1' to enable interrupt for event PREGION0WA
func (r *RegisterNmiensetType) SetPregion0wa(value RegisterNmiensetFieldPregion0waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNmiensetFieldPregion0waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNmiensetFieldPregion0waMask)
	}
}

type RegisterNmiensetFieldPregion0raEnumType bool

const (
	// RegisterNmiensetFieldPregion0raEnumDisabled Read: Disabled
	RegisterNmiensetFieldPregion0raEnumDisabled RegisterNmiensetFieldPregion0raEnumType = false

	// RegisterNmiensetFieldPregion0raEnumEnabled Read: Enabled
	RegisterNmiensetFieldPregion0raEnumEnabled RegisterNmiensetFieldPregion0raEnumType = true

	// RegisterNmiensetFieldPregion0raEnumSet Enable
	RegisterNmiensetFieldPregion0raEnumSet RegisterNmiensetFieldPregion0raEnumType = true

	RegisterNmiensetFieldPregion0raShift = 25
	RegisterNmiensetFieldPregion0raMask  = 0x2000000
)

// GetPregion0ra Write '1' to enable interrupt for event PREGION0RA
func (r *RegisterNmiensetType) GetPregion0ra() RegisterNmiensetFieldPregion0raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNmiensetFieldPregion0raMask) != 0
}

// SetPregion0ra Write '1' to enable interrupt for event PREGION0RA
func (r *RegisterNmiensetType) SetPregion0ra(value RegisterNmiensetFieldPregion0raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNmiensetFieldPregion0raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNmiensetFieldPregion0raMask)
	}
}

type RegisterNmiensetFieldPregion1waEnumType bool

const (
	// RegisterNmiensetFieldPregion1waEnumDisabled Read: Disabled
	RegisterNmiensetFieldPregion1waEnumDisabled RegisterNmiensetFieldPregion1waEnumType = false

	// RegisterNmiensetFieldPregion1waEnumEnabled Read: Enabled
	RegisterNmiensetFieldPregion1waEnumEnabled RegisterNmiensetFieldPregion1waEnumType = true

	// RegisterNmiensetFieldPregion1waEnumSet Enable
	RegisterNmiensetFieldPregion1waEnumSet RegisterNmiensetFieldPregion1waEnumType = true

	RegisterNmiensetFieldPregion1waShift = 26
	RegisterNmiensetFieldPregion1waMask  = 0x4000000
)

// GetPregion1wa Write '1' to enable interrupt for event PREGION1WA
func (r *RegisterNmiensetType) GetPregion1wa() RegisterNmiensetFieldPregion1waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNmiensetFieldPregion1waMask) != 0
}

// SetPregion1wa Write '1' to enable interrupt for event PREGION1WA
func (r *RegisterNmiensetType) SetPregion1wa(value RegisterNmiensetFieldPregion1waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNmiensetFieldPregion1waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNmiensetFieldPregion1waMask)
	}
}

type RegisterNmiensetFieldPregion1raEnumType bool

const (
	// RegisterNmiensetFieldPregion1raEnumDisabled Read: Disabled
	RegisterNmiensetFieldPregion1raEnumDisabled RegisterNmiensetFieldPregion1raEnumType = false

	// RegisterNmiensetFieldPregion1raEnumEnabled Read: Enabled
	RegisterNmiensetFieldPregion1raEnumEnabled RegisterNmiensetFieldPregion1raEnumType = true

	// RegisterNmiensetFieldPregion1raEnumSet Enable
	RegisterNmiensetFieldPregion1raEnumSet RegisterNmiensetFieldPregion1raEnumType = true

	RegisterNmiensetFieldPregion1raShift = 27
	RegisterNmiensetFieldPregion1raMask  = 0x8000000
)

// GetPregion1ra Write '1' to enable interrupt for event PREGION1RA
func (r *RegisterNmiensetType) GetPregion1ra() RegisterNmiensetFieldPregion1raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNmiensetFieldPregion1raMask) != 0
}

// SetPregion1ra Write '1' to enable interrupt for event PREGION1RA
func (r *RegisterNmiensetType) SetPregion1ra(value RegisterNmiensetFieldPregion1raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNmiensetFieldPregion1raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNmiensetFieldPregion1raMask)
	}
}

// RegisterNmienclrType Disable interrupt
type RegisterNmienclrType uint32

func (r *RegisterNmienclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNmienclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNmienclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNmienclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNmienclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterNmienclrFieldRegion0waEnumType bool

const (
	// RegisterNmienclrFieldRegion0waEnumDisabled Read: Disabled
	RegisterNmienclrFieldRegion0waEnumDisabled RegisterNmienclrFieldRegion0waEnumType = false

	// RegisterNmienclrFieldRegion0waEnumEnabled Read: Enabled
	RegisterNmienclrFieldRegion0waEnumEnabled RegisterNmienclrFieldRegion0waEnumType = true

	// RegisterNmienclrFieldRegion0waEnumClear Disable
	RegisterNmienclrFieldRegion0waEnumClear RegisterNmienclrFieldRegion0waEnumType = true

	RegisterNmienclrFieldRegion0waShift = 0
	RegisterNmienclrFieldRegion0waMask  = 0x1
)

// GetRegion0wa Write '1' to disable interrupt for event REGION0WA
func (r *RegisterNmienclrType) GetRegion0wa() RegisterNmienclrFieldRegion0waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNmienclrFieldRegion0waMask) != 0
}

// SetRegion0wa Write '1' to disable interrupt for event REGION0WA
func (r *RegisterNmienclrType) SetRegion0wa(value RegisterNmienclrFieldRegion0waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNmienclrFieldRegion0waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNmienclrFieldRegion0waMask)
	}
}

type RegisterNmienclrFieldRegion0raEnumType bool

const (
	// RegisterNmienclrFieldRegion0raEnumDisabled Read: Disabled
	RegisterNmienclrFieldRegion0raEnumDisabled RegisterNmienclrFieldRegion0raEnumType = false

	// RegisterNmienclrFieldRegion0raEnumEnabled Read: Enabled
	RegisterNmienclrFieldRegion0raEnumEnabled RegisterNmienclrFieldRegion0raEnumType = true

	// RegisterNmienclrFieldRegion0raEnumClear Disable
	RegisterNmienclrFieldRegion0raEnumClear RegisterNmienclrFieldRegion0raEnumType = true

	RegisterNmienclrFieldRegion0raShift = 1
	RegisterNmienclrFieldRegion0raMask  = 0x2
)

// GetRegion0ra Write '1' to disable interrupt for event REGION0RA
func (r *RegisterNmienclrType) GetRegion0ra() RegisterNmienclrFieldRegion0raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNmienclrFieldRegion0raMask) != 0
}

// SetRegion0ra Write '1' to disable interrupt for event REGION0RA
func (r *RegisterNmienclrType) SetRegion0ra(value RegisterNmienclrFieldRegion0raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNmienclrFieldRegion0raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNmienclrFieldRegion0raMask)
	}
}

type RegisterNmienclrFieldRegion1waEnumType bool

const (
	// RegisterNmienclrFieldRegion1waEnumDisabled Read: Disabled
	RegisterNmienclrFieldRegion1waEnumDisabled RegisterNmienclrFieldRegion1waEnumType = false

	// RegisterNmienclrFieldRegion1waEnumEnabled Read: Enabled
	RegisterNmienclrFieldRegion1waEnumEnabled RegisterNmienclrFieldRegion1waEnumType = true

	// RegisterNmienclrFieldRegion1waEnumClear Disable
	RegisterNmienclrFieldRegion1waEnumClear RegisterNmienclrFieldRegion1waEnumType = true

	RegisterNmienclrFieldRegion1waShift = 2
	RegisterNmienclrFieldRegion1waMask  = 0x4
)

// GetRegion1wa Write '1' to disable interrupt for event REGION1WA
func (r *RegisterNmienclrType) GetRegion1wa() RegisterNmienclrFieldRegion1waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNmienclrFieldRegion1waMask) != 0
}

// SetRegion1wa Write '1' to disable interrupt for event REGION1WA
func (r *RegisterNmienclrType) SetRegion1wa(value RegisterNmienclrFieldRegion1waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNmienclrFieldRegion1waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNmienclrFieldRegion1waMask)
	}
}

type RegisterNmienclrFieldRegion1raEnumType bool

const (
	// RegisterNmienclrFieldRegion1raEnumDisabled Read: Disabled
	RegisterNmienclrFieldRegion1raEnumDisabled RegisterNmienclrFieldRegion1raEnumType = false

	// RegisterNmienclrFieldRegion1raEnumEnabled Read: Enabled
	RegisterNmienclrFieldRegion1raEnumEnabled RegisterNmienclrFieldRegion1raEnumType = true

	// RegisterNmienclrFieldRegion1raEnumClear Disable
	RegisterNmienclrFieldRegion1raEnumClear RegisterNmienclrFieldRegion1raEnumType = true

	RegisterNmienclrFieldRegion1raShift = 3
	RegisterNmienclrFieldRegion1raMask  = 0x8
)

// GetRegion1ra Write '1' to disable interrupt for event REGION1RA
func (r *RegisterNmienclrType) GetRegion1ra() RegisterNmienclrFieldRegion1raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNmienclrFieldRegion1raMask) != 0
}

// SetRegion1ra Write '1' to disable interrupt for event REGION1RA
func (r *RegisterNmienclrType) SetRegion1ra(value RegisterNmienclrFieldRegion1raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNmienclrFieldRegion1raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNmienclrFieldRegion1raMask)
	}
}

type RegisterNmienclrFieldRegion2waEnumType bool

const (
	// RegisterNmienclrFieldRegion2waEnumDisabled Read: Disabled
	RegisterNmienclrFieldRegion2waEnumDisabled RegisterNmienclrFieldRegion2waEnumType = false

	// RegisterNmienclrFieldRegion2waEnumEnabled Read: Enabled
	RegisterNmienclrFieldRegion2waEnumEnabled RegisterNmienclrFieldRegion2waEnumType = true

	// RegisterNmienclrFieldRegion2waEnumClear Disable
	RegisterNmienclrFieldRegion2waEnumClear RegisterNmienclrFieldRegion2waEnumType = true

	RegisterNmienclrFieldRegion2waShift = 4
	RegisterNmienclrFieldRegion2waMask  = 0x10
)

// GetRegion2wa Write '1' to disable interrupt for event REGION2WA
func (r *RegisterNmienclrType) GetRegion2wa() RegisterNmienclrFieldRegion2waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNmienclrFieldRegion2waMask) != 0
}

// SetRegion2wa Write '1' to disable interrupt for event REGION2WA
func (r *RegisterNmienclrType) SetRegion2wa(value RegisterNmienclrFieldRegion2waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNmienclrFieldRegion2waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNmienclrFieldRegion2waMask)
	}
}

type RegisterNmienclrFieldRegion2raEnumType bool

const (
	// RegisterNmienclrFieldRegion2raEnumDisabled Read: Disabled
	RegisterNmienclrFieldRegion2raEnumDisabled RegisterNmienclrFieldRegion2raEnumType = false

	// RegisterNmienclrFieldRegion2raEnumEnabled Read: Enabled
	RegisterNmienclrFieldRegion2raEnumEnabled RegisterNmienclrFieldRegion2raEnumType = true

	// RegisterNmienclrFieldRegion2raEnumClear Disable
	RegisterNmienclrFieldRegion2raEnumClear RegisterNmienclrFieldRegion2raEnumType = true

	RegisterNmienclrFieldRegion2raShift = 5
	RegisterNmienclrFieldRegion2raMask  = 0x20
)

// GetRegion2ra Write '1' to disable interrupt for event REGION2RA
func (r *RegisterNmienclrType) GetRegion2ra() RegisterNmienclrFieldRegion2raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNmienclrFieldRegion2raMask) != 0
}

// SetRegion2ra Write '1' to disable interrupt for event REGION2RA
func (r *RegisterNmienclrType) SetRegion2ra(value RegisterNmienclrFieldRegion2raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNmienclrFieldRegion2raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNmienclrFieldRegion2raMask)
	}
}

type RegisterNmienclrFieldRegion3waEnumType bool

const (
	// RegisterNmienclrFieldRegion3waEnumDisabled Read: Disabled
	RegisterNmienclrFieldRegion3waEnumDisabled RegisterNmienclrFieldRegion3waEnumType = false

	// RegisterNmienclrFieldRegion3waEnumEnabled Read: Enabled
	RegisterNmienclrFieldRegion3waEnumEnabled RegisterNmienclrFieldRegion3waEnumType = true

	// RegisterNmienclrFieldRegion3waEnumClear Disable
	RegisterNmienclrFieldRegion3waEnumClear RegisterNmienclrFieldRegion3waEnumType = true

	RegisterNmienclrFieldRegion3waShift = 6
	RegisterNmienclrFieldRegion3waMask  = 0x40
)

// GetRegion3wa Write '1' to disable interrupt for event REGION3WA
func (r *RegisterNmienclrType) GetRegion3wa() RegisterNmienclrFieldRegion3waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNmienclrFieldRegion3waMask) != 0
}

// SetRegion3wa Write '1' to disable interrupt for event REGION3WA
func (r *RegisterNmienclrType) SetRegion3wa(value RegisterNmienclrFieldRegion3waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNmienclrFieldRegion3waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNmienclrFieldRegion3waMask)
	}
}

type RegisterNmienclrFieldRegion3raEnumType bool

const (
	// RegisterNmienclrFieldRegion3raEnumDisabled Read: Disabled
	RegisterNmienclrFieldRegion3raEnumDisabled RegisterNmienclrFieldRegion3raEnumType = false

	// RegisterNmienclrFieldRegion3raEnumEnabled Read: Enabled
	RegisterNmienclrFieldRegion3raEnumEnabled RegisterNmienclrFieldRegion3raEnumType = true

	// RegisterNmienclrFieldRegion3raEnumClear Disable
	RegisterNmienclrFieldRegion3raEnumClear RegisterNmienclrFieldRegion3raEnumType = true

	RegisterNmienclrFieldRegion3raShift = 7
	RegisterNmienclrFieldRegion3raMask  = 0x80
)

// GetRegion3ra Write '1' to disable interrupt for event REGION3RA
func (r *RegisterNmienclrType) GetRegion3ra() RegisterNmienclrFieldRegion3raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNmienclrFieldRegion3raMask) != 0
}

// SetRegion3ra Write '1' to disable interrupt for event REGION3RA
func (r *RegisterNmienclrType) SetRegion3ra(value RegisterNmienclrFieldRegion3raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNmienclrFieldRegion3raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNmienclrFieldRegion3raMask)
	}
}

type RegisterNmienclrFieldPregion0waEnumType bool

const (
	// RegisterNmienclrFieldPregion0waEnumDisabled Read: Disabled
	RegisterNmienclrFieldPregion0waEnumDisabled RegisterNmienclrFieldPregion0waEnumType = false

	// RegisterNmienclrFieldPregion0waEnumEnabled Read: Enabled
	RegisterNmienclrFieldPregion0waEnumEnabled RegisterNmienclrFieldPregion0waEnumType = true

	// RegisterNmienclrFieldPregion0waEnumClear Disable
	RegisterNmienclrFieldPregion0waEnumClear RegisterNmienclrFieldPregion0waEnumType = true

	RegisterNmienclrFieldPregion0waShift = 24
	RegisterNmienclrFieldPregion0waMask  = 0x1000000
)

// GetPregion0wa Write '1' to disable interrupt for event PREGION0WA
func (r *RegisterNmienclrType) GetPregion0wa() RegisterNmienclrFieldPregion0waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNmienclrFieldPregion0waMask) != 0
}

// SetPregion0wa Write '1' to disable interrupt for event PREGION0WA
func (r *RegisterNmienclrType) SetPregion0wa(value RegisterNmienclrFieldPregion0waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNmienclrFieldPregion0waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNmienclrFieldPregion0waMask)
	}
}

type RegisterNmienclrFieldPregion0raEnumType bool

const (
	// RegisterNmienclrFieldPregion0raEnumDisabled Read: Disabled
	RegisterNmienclrFieldPregion0raEnumDisabled RegisterNmienclrFieldPregion0raEnumType = false

	// RegisterNmienclrFieldPregion0raEnumEnabled Read: Enabled
	RegisterNmienclrFieldPregion0raEnumEnabled RegisterNmienclrFieldPregion0raEnumType = true

	// RegisterNmienclrFieldPregion0raEnumClear Disable
	RegisterNmienclrFieldPregion0raEnumClear RegisterNmienclrFieldPregion0raEnumType = true

	RegisterNmienclrFieldPregion0raShift = 25
	RegisterNmienclrFieldPregion0raMask  = 0x2000000
)

// GetPregion0ra Write '1' to disable interrupt for event PREGION0RA
func (r *RegisterNmienclrType) GetPregion0ra() RegisterNmienclrFieldPregion0raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNmienclrFieldPregion0raMask) != 0
}

// SetPregion0ra Write '1' to disable interrupt for event PREGION0RA
func (r *RegisterNmienclrType) SetPregion0ra(value RegisterNmienclrFieldPregion0raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNmienclrFieldPregion0raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNmienclrFieldPregion0raMask)
	}
}

type RegisterNmienclrFieldPregion1waEnumType bool

const (
	// RegisterNmienclrFieldPregion1waEnumDisabled Read: Disabled
	RegisterNmienclrFieldPregion1waEnumDisabled RegisterNmienclrFieldPregion1waEnumType = false

	// RegisterNmienclrFieldPregion1waEnumEnabled Read: Enabled
	RegisterNmienclrFieldPregion1waEnumEnabled RegisterNmienclrFieldPregion1waEnumType = true

	// RegisterNmienclrFieldPregion1waEnumClear Disable
	RegisterNmienclrFieldPregion1waEnumClear RegisterNmienclrFieldPregion1waEnumType = true

	RegisterNmienclrFieldPregion1waShift = 26
	RegisterNmienclrFieldPregion1waMask  = 0x4000000
)

// GetPregion1wa Write '1' to disable interrupt for event PREGION1WA
func (r *RegisterNmienclrType) GetPregion1wa() RegisterNmienclrFieldPregion1waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNmienclrFieldPregion1waMask) != 0
}

// SetPregion1wa Write '1' to disable interrupt for event PREGION1WA
func (r *RegisterNmienclrType) SetPregion1wa(value RegisterNmienclrFieldPregion1waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNmienclrFieldPregion1waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNmienclrFieldPregion1waMask)
	}
}

type RegisterNmienclrFieldPregion1raEnumType bool

const (
	// RegisterNmienclrFieldPregion1raEnumDisabled Read: Disabled
	RegisterNmienclrFieldPregion1raEnumDisabled RegisterNmienclrFieldPregion1raEnumType = false

	// RegisterNmienclrFieldPregion1raEnumEnabled Read: Enabled
	RegisterNmienclrFieldPregion1raEnumEnabled RegisterNmienclrFieldPregion1raEnumType = true

	// RegisterNmienclrFieldPregion1raEnumClear Disable
	RegisterNmienclrFieldPregion1raEnumClear RegisterNmienclrFieldPregion1raEnumType = true

	RegisterNmienclrFieldPregion1raShift = 27
	RegisterNmienclrFieldPregion1raMask  = 0x8000000
)

// GetPregion1ra Write '1' to disable interrupt for event PREGION1RA
func (r *RegisterNmienclrType) GetPregion1ra() RegisterNmienclrFieldPregion1raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNmienclrFieldPregion1raMask) != 0
}

// SetPregion1ra Write '1' to disable interrupt for event PREGION1RA
func (r *RegisterNmienclrType) SetPregion1ra(value RegisterNmienclrFieldPregion1raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNmienclrFieldPregion1raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNmienclrFieldPregion1raMask)
	}
}

// RegisterRegionenType Enable/disable regions watch
type RegisterRegionenType uint32

func (r *RegisterRegionenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegionenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegionenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegionenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegionenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRegionenFieldRgn0waEnumType bool

const (
	// RegisterRegionenFieldRgn0waEnumDisable Disable write access watch in this region
	RegisterRegionenFieldRgn0waEnumDisable RegisterRegionenFieldRgn0waEnumType = false

	// RegisterRegionenFieldRgn0waEnumEnable Enable write access watch in this region
	RegisterRegionenFieldRgn0waEnumEnable RegisterRegionenFieldRgn0waEnumType = true

	RegisterRegionenFieldRgn0waShift = 0
	RegisterRegionenFieldRgn0waMask  = 0x1
)

// GetRgn0wa Enable/disable write access watch in region[0]
func (r *RegisterRegionenType) GetRgn0wa() RegisterRegionenFieldRgn0waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegionenFieldRgn0waMask) != 0
}

// SetRgn0wa Enable/disable write access watch in region[0]
func (r *RegisterRegionenType) SetRgn0wa(value RegisterRegionenFieldRgn0waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegionenFieldRgn0waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegionenFieldRgn0waMask)
	}
}

type RegisterRegionenFieldRgn0raEnumType bool

const (
	// RegisterRegionenFieldRgn0raEnumDisable Disable read access watch in this region
	RegisterRegionenFieldRgn0raEnumDisable RegisterRegionenFieldRgn0raEnumType = false

	// RegisterRegionenFieldRgn0raEnumEnable Enable read access watch in this region
	RegisterRegionenFieldRgn0raEnumEnable RegisterRegionenFieldRgn0raEnumType = true

	RegisterRegionenFieldRgn0raShift = 1
	RegisterRegionenFieldRgn0raMask  = 0x2
)

// GetRgn0ra Enable/disable read access watch in region[0]
func (r *RegisterRegionenType) GetRgn0ra() RegisterRegionenFieldRgn0raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegionenFieldRgn0raMask) != 0
}

// SetRgn0ra Enable/disable read access watch in region[0]
func (r *RegisterRegionenType) SetRgn0ra(value RegisterRegionenFieldRgn0raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegionenFieldRgn0raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegionenFieldRgn0raMask)
	}
}

type RegisterRegionenFieldRgn1waEnumType bool

const (
	// RegisterRegionenFieldRgn1waEnumDisable Disable write access watch in this region
	RegisterRegionenFieldRgn1waEnumDisable RegisterRegionenFieldRgn1waEnumType = false

	// RegisterRegionenFieldRgn1waEnumEnable Enable write access watch in this region
	RegisterRegionenFieldRgn1waEnumEnable RegisterRegionenFieldRgn1waEnumType = true

	RegisterRegionenFieldRgn1waShift = 2
	RegisterRegionenFieldRgn1waMask  = 0x4
)

// GetRgn1wa Enable/disable write access watch in region[1]
func (r *RegisterRegionenType) GetRgn1wa() RegisterRegionenFieldRgn1waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegionenFieldRgn1waMask) != 0
}

// SetRgn1wa Enable/disable write access watch in region[1]
func (r *RegisterRegionenType) SetRgn1wa(value RegisterRegionenFieldRgn1waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegionenFieldRgn1waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegionenFieldRgn1waMask)
	}
}

type RegisterRegionenFieldRgn1raEnumType bool

const (
	// RegisterRegionenFieldRgn1raEnumDisable Disable read access watch in this region
	RegisterRegionenFieldRgn1raEnumDisable RegisterRegionenFieldRgn1raEnumType = false

	// RegisterRegionenFieldRgn1raEnumEnable Enable read access watch in this region
	RegisterRegionenFieldRgn1raEnumEnable RegisterRegionenFieldRgn1raEnumType = true

	RegisterRegionenFieldRgn1raShift = 3
	RegisterRegionenFieldRgn1raMask  = 0x8
)

// GetRgn1ra Enable/disable read access watch in region[1]
func (r *RegisterRegionenType) GetRgn1ra() RegisterRegionenFieldRgn1raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegionenFieldRgn1raMask) != 0
}

// SetRgn1ra Enable/disable read access watch in region[1]
func (r *RegisterRegionenType) SetRgn1ra(value RegisterRegionenFieldRgn1raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegionenFieldRgn1raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegionenFieldRgn1raMask)
	}
}

type RegisterRegionenFieldRgn2waEnumType bool

const (
	// RegisterRegionenFieldRgn2waEnumDisable Disable write access watch in this region
	RegisterRegionenFieldRgn2waEnumDisable RegisterRegionenFieldRgn2waEnumType = false

	// RegisterRegionenFieldRgn2waEnumEnable Enable write access watch in this region
	RegisterRegionenFieldRgn2waEnumEnable RegisterRegionenFieldRgn2waEnumType = true

	RegisterRegionenFieldRgn2waShift = 4
	RegisterRegionenFieldRgn2waMask  = 0x10
)

// GetRgn2wa Enable/disable write access watch in region[2]
func (r *RegisterRegionenType) GetRgn2wa() RegisterRegionenFieldRgn2waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegionenFieldRgn2waMask) != 0
}

// SetRgn2wa Enable/disable write access watch in region[2]
func (r *RegisterRegionenType) SetRgn2wa(value RegisterRegionenFieldRgn2waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegionenFieldRgn2waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegionenFieldRgn2waMask)
	}
}

type RegisterRegionenFieldRgn2raEnumType bool

const (
	// RegisterRegionenFieldRgn2raEnumDisable Disable read access watch in this region
	RegisterRegionenFieldRgn2raEnumDisable RegisterRegionenFieldRgn2raEnumType = false

	// RegisterRegionenFieldRgn2raEnumEnable Enable read access watch in this region
	RegisterRegionenFieldRgn2raEnumEnable RegisterRegionenFieldRgn2raEnumType = true

	RegisterRegionenFieldRgn2raShift = 5
	RegisterRegionenFieldRgn2raMask  = 0x20
)

// GetRgn2ra Enable/disable read access watch in region[2]
func (r *RegisterRegionenType) GetRgn2ra() RegisterRegionenFieldRgn2raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegionenFieldRgn2raMask) != 0
}

// SetRgn2ra Enable/disable read access watch in region[2]
func (r *RegisterRegionenType) SetRgn2ra(value RegisterRegionenFieldRgn2raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegionenFieldRgn2raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegionenFieldRgn2raMask)
	}
}

type RegisterRegionenFieldRgn3waEnumType bool

const (
	// RegisterRegionenFieldRgn3waEnumDisable Disable write access watch in this region
	RegisterRegionenFieldRgn3waEnumDisable RegisterRegionenFieldRgn3waEnumType = false

	// RegisterRegionenFieldRgn3waEnumEnable Enable write access watch in this region
	RegisterRegionenFieldRgn3waEnumEnable RegisterRegionenFieldRgn3waEnumType = true

	RegisterRegionenFieldRgn3waShift = 6
	RegisterRegionenFieldRgn3waMask  = 0x40
)

// GetRgn3wa Enable/disable write access watch in region[3]
func (r *RegisterRegionenType) GetRgn3wa() RegisterRegionenFieldRgn3waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegionenFieldRgn3waMask) != 0
}

// SetRgn3wa Enable/disable write access watch in region[3]
func (r *RegisterRegionenType) SetRgn3wa(value RegisterRegionenFieldRgn3waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegionenFieldRgn3waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegionenFieldRgn3waMask)
	}
}

type RegisterRegionenFieldRgn3raEnumType bool

const (
	// RegisterRegionenFieldRgn3raEnumDisable Disable read access watch in this region
	RegisterRegionenFieldRgn3raEnumDisable RegisterRegionenFieldRgn3raEnumType = false

	// RegisterRegionenFieldRgn3raEnumEnable Enable read access watch in this region
	RegisterRegionenFieldRgn3raEnumEnable RegisterRegionenFieldRgn3raEnumType = true

	RegisterRegionenFieldRgn3raShift = 7
	RegisterRegionenFieldRgn3raMask  = 0x80
)

// GetRgn3ra Enable/disable read access watch in region[3]
func (r *RegisterRegionenType) GetRgn3ra() RegisterRegionenFieldRgn3raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegionenFieldRgn3raMask) != 0
}

// SetRgn3ra Enable/disable read access watch in region[3]
func (r *RegisterRegionenType) SetRgn3ra(value RegisterRegionenFieldRgn3raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegionenFieldRgn3raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegionenFieldRgn3raMask)
	}
}

type RegisterRegionenFieldPrgn0waEnumType bool

const (
	// RegisterRegionenFieldPrgn0waEnumDisable Disable write access watch in this PREGION
	RegisterRegionenFieldPrgn0waEnumDisable RegisterRegionenFieldPrgn0waEnumType = false

	// RegisterRegionenFieldPrgn0waEnumEnable Enable write access watch in this PREGION
	RegisterRegionenFieldPrgn0waEnumEnable RegisterRegionenFieldPrgn0waEnumType = true

	RegisterRegionenFieldPrgn0waShift = 24
	RegisterRegionenFieldPrgn0waMask  = 0x1000000
)

// GetPrgn0wa Enable/disable write access watch in PREGION[0]
func (r *RegisterRegionenType) GetPrgn0wa() RegisterRegionenFieldPrgn0waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegionenFieldPrgn0waMask) != 0
}

// SetPrgn0wa Enable/disable write access watch in PREGION[0]
func (r *RegisterRegionenType) SetPrgn0wa(value RegisterRegionenFieldPrgn0waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegionenFieldPrgn0waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegionenFieldPrgn0waMask)
	}
}

type RegisterRegionenFieldPrgn0raEnumType bool

const (
	// RegisterRegionenFieldPrgn0raEnumDisable Disable read access watch in this PREGION
	RegisterRegionenFieldPrgn0raEnumDisable RegisterRegionenFieldPrgn0raEnumType = false

	// RegisterRegionenFieldPrgn0raEnumEnable Enable read access watch in this PREGION
	RegisterRegionenFieldPrgn0raEnumEnable RegisterRegionenFieldPrgn0raEnumType = true

	RegisterRegionenFieldPrgn0raShift = 25
	RegisterRegionenFieldPrgn0raMask  = 0x2000000
)

// GetPrgn0ra Enable/disable read access watch in PREGION[0]
func (r *RegisterRegionenType) GetPrgn0ra() RegisterRegionenFieldPrgn0raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegionenFieldPrgn0raMask) != 0
}

// SetPrgn0ra Enable/disable read access watch in PREGION[0]
func (r *RegisterRegionenType) SetPrgn0ra(value RegisterRegionenFieldPrgn0raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegionenFieldPrgn0raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegionenFieldPrgn0raMask)
	}
}

type RegisterRegionenFieldPrgn1waEnumType bool

const (
	// RegisterRegionenFieldPrgn1waEnumDisable Disable write access watch in this PREGION
	RegisterRegionenFieldPrgn1waEnumDisable RegisterRegionenFieldPrgn1waEnumType = false

	// RegisterRegionenFieldPrgn1waEnumEnable Enable write access watch in this PREGION
	RegisterRegionenFieldPrgn1waEnumEnable RegisterRegionenFieldPrgn1waEnumType = true

	RegisterRegionenFieldPrgn1waShift = 26
	RegisterRegionenFieldPrgn1waMask  = 0x4000000
)

// GetPrgn1wa Enable/disable write access watch in PREGION[1]
func (r *RegisterRegionenType) GetPrgn1wa() RegisterRegionenFieldPrgn1waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegionenFieldPrgn1waMask) != 0
}

// SetPrgn1wa Enable/disable write access watch in PREGION[1]
func (r *RegisterRegionenType) SetPrgn1wa(value RegisterRegionenFieldPrgn1waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegionenFieldPrgn1waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegionenFieldPrgn1waMask)
	}
}

type RegisterRegionenFieldPrgn1raEnumType bool

const (
	// RegisterRegionenFieldPrgn1raEnumDisable Disable read access watch in this PREGION
	RegisterRegionenFieldPrgn1raEnumDisable RegisterRegionenFieldPrgn1raEnumType = false

	// RegisterRegionenFieldPrgn1raEnumEnable Enable read access watch in this PREGION
	RegisterRegionenFieldPrgn1raEnumEnable RegisterRegionenFieldPrgn1raEnumType = true

	RegisterRegionenFieldPrgn1raShift = 27
	RegisterRegionenFieldPrgn1raMask  = 0x8000000
)

// GetPrgn1ra Enable/disable read access watch in PREGION[1]
func (r *RegisterRegionenType) GetPrgn1ra() RegisterRegionenFieldPrgn1raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegionenFieldPrgn1raMask) != 0
}

// SetPrgn1ra Enable/disable read access watch in PREGION[1]
func (r *RegisterRegionenType) SetPrgn1ra(value RegisterRegionenFieldPrgn1raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegionenFieldPrgn1raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegionenFieldPrgn1raMask)
	}
}

// RegisterRegionensetType Enable regions watch
type RegisterRegionensetType uint32

func (r *RegisterRegionensetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegionensetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegionensetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegionensetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegionensetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRegionensetFieldRgn0waEnumType bool

const (
	// RegisterRegionensetFieldRgn0waEnumDisabled Write access watch in this region is disabled
	RegisterRegionensetFieldRgn0waEnumDisabled RegisterRegionensetFieldRgn0waEnumType = false

	// RegisterRegionensetFieldRgn0waEnumEnabled Write access watch in this region is enabled
	RegisterRegionensetFieldRgn0waEnumEnabled RegisterRegionensetFieldRgn0waEnumType = true

	// RegisterRegionensetFieldRgn0waEnumSet Enable write access watch in this region
	RegisterRegionensetFieldRgn0waEnumSet RegisterRegionensetFieldRgn0waEnumType = true

	RegisterRegionensetFieldRgn0waShift = 0
	RegisterRegionensetFieldRgn0waMask  = 0x1
)

// GetRgn0wa Enable write access watch in region[0]
func (r *RegisterRegionensetType) GetRgn0wa() RegisterRegionensetFieldRgn0waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegionensetFieldRgn0waMask) != 0
}

// SetRgn0wa Enable write access watch in region[0]
func (r *RegisterRegionensetType) SetRgn0wa(value RegisterRegionensetFieldRgn0waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegionensetFieldRgn0waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegionensetFieldRgn0waMask)
	}
}

type RegisterRegionensetFieldRgn0raEnumType bool

const (
	// RegisterRegionensetFieldRgn0raEnumDisabled Read access watch in this region is disabled
	RegisterRegionensetFieldRgn0raEnumDisabled RegisterRegionensetFieldRgn0raEnumType = false

	// RegisterRegionensetFieldRgn0raEnumEnabled Read access watch in this region is enabled
	RegisterRegionensetFieldRgn0raEnumEnabled RegisterRegionensetFieldRgn0raEnumType = true

	// RegisterRegionensetFieldRgn0raEnumSet Enable read access watch in this region
	RegisterRegionensetFieldRgn0raEnumSet RegisterRegionensetFieldRgn0raEnumType = true

	RegisterRegionensetFieldRgn0raShift = 1
	RegisterRegionensetFieldRgn0raMask  = 0x2
)

// GetRgn0ra Enable read access watch in region[0]
func (r *RegisterRegionensetType) GetRgn0ra() RegisterRegionensetFieldRgn0raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegionensetFieldRgn0raMask) != 0
}

// SetRgn0ra Enable read access watch in region[0]
func (r *RegisterRegionensetType) SetRgn0ra(value RegisterRegionensetFieldRgn0raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegionensetFieldRgn0raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegionensetFieldRgn0raMask)
	}
}

type RegisterRegionensetFieldRgn1waEnumType bool

const (
	// RegisterRegionensetFieldRgn1waEnumDisabled Write access watch in this region is disabled
	RegisterRegionensetFieldRgn1waEnumDisabled RegisterRegionensetFieldRgn1waEnumType = false

	// RegisterRegionensetFieldRgn1waEnumEnabled Write access watch in this region is enabled
	RegisterRegionensetFieldRgn1waEnumEnabled RegisterRegionensetFieldRgn1waEnumType = true

	// RegisterRegionensetFieldRgn1waEnumSet Enable write access watch in this region
	RegisterRegionensetFieldRgn1waEnumSet RegisterRegionensetFieldRgn1waEnumType = true

	RegisterRegionensetFieldRgn1waShift = 2
	RegisterRegionensetFieldRgn1waMask  = 0x4
)

// GetRgn1wa Enable write access watch in region[1]
func (r *RegisterRegionensetType) GetRgn1wa() RegisterRegionensetFieldRgn1waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegionensetFieldRgn1waMask) != 0
}

// SetRgn1wa Enable write access watch in region[1]
func (r *RegisterRegionensetType) SetRgn1wa(value RegisterRegionensetFieldRgn1waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegionensetFieldRgn1waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegionensetFieldRgn1waMask)
	}
}

type RegisterRegionensetFieldRgn1raEnumType bool

const (
	// RegisterRegionensetFieldRgn1raEnumDisabled Read access watch in this region is disabled
	RegisterRegionensetFieldRgn1raEnumDisabled RegisterRegionensetFieldRgn1raEnumType = false

	// RegisterRegionensetFieldRgn1raEnumEnabled Read access watch in this region is enabled
	RegisterRegionensetFieldRgn1raEnumEnabled RegisterRegionensetFieldRgn1raEnumType = true

	// RegisterRegionensetFieldRgn1raEnumSet Enable read access watch in this region
	RegisterRegionensetFieldRgn1raEnumSet RegisterRegionensetFieldRgn1raEnumType = true

	RegisterRegionensetFieldRgn1raShift = 3
	RegisterRegionensetFieldRgn1raMask  = 0x8
)

// GetRgn1ra Enable read access watch in region[1]
func (r *RegisterRegionensetType) GetRgn1ra() RegisterRegionensetFieldRgn1raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegionensetFieldRgn1raMask) != 0
}

// SetRgn1ra Enable read access watch in region[1]
func (r *RegisterRegionensetType) SetRgn1ra(value RegisterRegionensetFieldRgn1raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegionensetFieldRgn1raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegionensetFieldRgn1raMask)
	}
}

type RegisterRegionensetFieldRgn2waEnumType bool

const (
	// RegisterRegionensetFieldRgn2waEnumDisabled Write access watch in this region is disabled
	RegisterRegionensetFieldRgn2waEnumDisabled RegisterRegionensetFieldRgn2waEnumType = false

	// RegisterRegionensetFieldRgn2waEnumEnabled Write access watch in this region is enabled
	RegisterRegionensetFieldRgn2waEnumEnabled RegisterRegionensetFieldRgn2waEnumType = true

	// RegisterRegionensetFieldRgn2waEnumSet Enable write access watch in this region
	RegisterRegionensetFieldRgn2waEnumSet RegisterRegionensetFieldRgn2waEnumType = true

	RegisterRegionensetFieldRgn2waShift = 4
	RegisterRegionensetFieldRgn2waMask  = 0x10
)

// GetRgn2wa Enable write access watch in region[2]
func (r *RegisterRegionensetType) GetRgn2wa() RegisterRegionensetFieldRgn2waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegionensetFieldRgn2waMask) != 0
}

// SetRgn2wa Enable write access watch in region[2]
func (r *RegisterRegionensetType) SetRgn2wa(value RegisterRegionensetFieldRgn2waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegionensetFieldRgn2waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegionensetFieldRgn2waMask)
	}
}

type RegisterRegionensetFieldRgn2raEnumType bool

const (
	// RegisterRegionensetFieldRgn2raEnumDisabled Read access watch in this region is disabled
	RegisterRegionensetFieldRgn2raEnumDisabled RegisterRegionensetFieldRgn2raEnumType = false

	// RegisterRegionensetFieldRgn2raEnumEnabled Read access watch in this region is enabled
	RegisterRegionensetFieldRgn2raEnumEnabled RegisterRegionensetFieldRgn2raEnumType = true

	// RegisterRegionensetFieldRgn2raEnumSet Enable read access watch in this region
	RegisterRegionensetFieldRgn2raEnumSet RegisterRegionensetFieldRgn2raEnumType = true

	RegisterRegionensetFieldRgn2raShift = 5
	RegisterRegionensetFieldRgn2raMask  = 0x20
)

// GetRgn2ra Enable read access watch in region[2]
func (r *RegisterRegionensetType) GetRgn2ra() RegisterRegionensetFieldRgn2raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegionensetFieldRgn2raMask) != 0
}

// SetRgn2ra Enable read access watch in region[2]
func (r *RegisterRegionensetType) SetRgn2ra(value RegisterRegionensetFieldRgn2raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegionensetFieldRgn2raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegionensetFieldRgn2raMask)
	}
}

type RegisterRegionensetFieldRgn3waEnumType bool

const (
	// RegisterRegionensetFieldRgn3waEnumDisabled Write access watch in this region is disabled
	RegisterRegionensetFieldRgn3waEnumDisabled RegisterRegionensetFieldRgn3waEnumType = false

	// RegisterRegionensetFieldRgn3waEnumEnabled Write access watch in this region is enabled
	RegisterRegionensetFieldRgn3waEnumEnabled RegisterRegionensetFieldRgn3waEnumType = true

	// RegisterRegionensetFieldRgn3waEnumSet Enable write access watch in this region
	RegisterRegionensetFieldRgn3waEnumSet RegisterRegionensetFieldRgn3waEnumType = true

	RegisterRegionensetFieldRgn3waShift = 6
	RegisterRegionensetFieldRgn3waMask  = 0x40
)

// GetRgn3wa Enable write access watch in region[3]
func (r *RegisterRegionensetType) GetRgn3wa() RegisterRegionensetFieldRgn3waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegionensetFieldRgn3waMask) != 0
}

// SetRgn3wa Enable write access watch in region[3]
func (r *RegisterRegionensetType) SetRgn3wa(value RegisterRegionensetFieldRgn3waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegionensetFieldRgn3waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegionensetFieldRgn3waMask)
	}
}

type RegisterRegionensetFieldRgn3raEnumType bool

const (
	// RegisterRegionensetFieldRgn3raEnumDisabled Read access watch in this region is disabled
	RegisterRegionensetFieldRgn3raEnumDisabled RegisterRegionensetFieldRgn3raEnumType = false

	// RegisterRegionensetFieldRgn3raEnumEnabled Read access watch in this region is enabled
	RegisterRegionensetFieldRgn3raEnumEnabled RegisterRegionensetFieldRgn3raEnumType = true

	// RegisterRegionensetFieldRgn3raEnumSet Enable read access watch in this region
	RegisterRegionensetFieldRgn3raEnumSet RegisterRegionensetFieldRgn3raEnumType = true

	RegisterRegionensetFieldRgn3raShift = 7
	RegisterRegionensetFieldRgn3raMask  = 0x80
)

// GetRgn3ra Enable read access watch in region[3]
func (r *RegisterRegionensetType) GetRgn3ra() RegisterRegionensetFieldRgn3raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegionensetFieldRgn3raMask) != 0
}

// SetRgn3ra Enable read access watch in region[3]
func (r *RegisterRegionensetType) SetRgn3ra(value RegisterRegionensetFieldRgn3raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegionensetFieldRgn3raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegionensetFieldRgn3raMask)
	}
}

type RegisterRegionensetFieldPrgn0waEnumType bool

const (
	// RegisterRegionensetFieldPrgn0waEnumDisabled Write access watch in this PREGION is disabled
	RegisterRegionensetFieldPrgn0waEnumDisabled RegisterRegionensetFieldPrgn0waEnumType = false

	// RegisterRegionensetFieldPrgn0waEnumEnabled Write access watch in this PREGION is enabled
	RegisterRegionensetFieldPrgn0waEnumEnabled RegisterRegionensetFieldPrgn0waEnumType = true

	// RegisterRegionensetFieldPrgn0waEnumSet Enable write access watch in this PREGION
	RegisterRegionensetFieldPrgn0waEnumSet RegisterRegionensetFieldPrgn0waEnumType = true

	RegisterRegionensetFieldPrgn0waShift = 24
	RegisterRegionensetFieldPrgn0waMask  = 0x1000000
)

// GetPrgn0wa Enable write access watch in PREGION[0]
func (r *RegisterRegionensetType) GetPrgn0wa() RegisterRegionensetFieldPrgn0waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegionensetFieldPrgn0waMask) != 0
}

// SetPrgn0wa Enable write access watch in PREGION[0]
func (r *RegisterRegionensetType) SetPrgn0wa(value RegisterRegionensetFieldPrgn0waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegionensetFieldPrgn0waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegionensetFieldPrgn0waMask)
	}
}

type RegisterRegionensetFieldPrgn0raEnumType bool

const (
	// RegisterRegionensetFieldPrgn0raEnumDisabled Read access watch in this PREGION is disabled
	RegisterRegionensetFieldPrgn0raEnumDisabled RegisterRegionensetFieldPrgn0raEnumType = false

	// RegisterRegionensetFieldPrgn0raEnumEnabled Read access watch in this PREGION is enabled
	RegisterRegionensetFieldPrgn0raEnumEnabled RegisterRegionensetFieldPrgn0raEnumType = true

	// RegisterRegionensetFieldPrgn0raEnumSet Enable read access watch in this PREGION
	RegisterRegionensetFieldPrgn0raEnumSet RegisterRegionensetFieldPrgn0raEnumType = true

	RegisterRegionensetFieldPrgn0raShift = 25
	RegisterRegionensetFieldPrgn0raMask  = 0x2000000
)

// GetPrgn0ra Enable read access watch in PREGION[0]
func (r *RegisterRegionensetType) GetPrgn0ra() RegisterRegionensetFieldPrgn0raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegionensetFieldPrgn0raMask) != 0
}

// SetPrgn0ra Enable read access watch in PREGION[0]
func (r *RegisterRegionensetType) SetPrgn0ra(value RegisterRegionensetFieldPrgn0raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegionensetFieldPrgn0raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegionensetFieldPrgn0raMask)
	}
}

type RegisterRegionensetFieldPrgn1waEnumType bool

const (
	// RegisterRegionensetFieldPrgn1waEnumDisabled Write access watch in this PREGION is disabled
	RegisterRegionensetFieldPrgn1waEnumDisabled RegisterRegionensetFieldPrgn1waEnumType = false

	// RegisterRegionensetFieldPrgn1waEnumEnabled Write access watch in this PREGION is enabled
	RegisterRegionensetFieldPrgn1waEnumEnabled RegisterRegionensetFieldPrgn1waEnumType = true

	// RegisterRegionensetFieldPrgn1waEnumSet Enable write access watch in this PREGION
	RegisterRegionensetFieldPrgn1waEnumSet RegisterRegionensetFieldPrgn1waEnumType = true

	RegisterRegionensetFieldPrgn1waShift = 26
	RegisterRegionensetFieldPrgn1waMask  = 0x4000000
)

// GetPrgn1wa Enable write access watch in PREGION[1]
func (r *RegisterRegionensetType) GetPrgn1wa() RegisterRegionensetFieldPrgn1waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegionensetFieldPrgn1waMask) != 0
}

// SetPrgn1wa Enable write access watch in PREGION[1]
func (r *RegisterRegionensetType) SetPrgn1wa(value RegisterRegionensetFieldPrgn1waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegionensetFieldPrgn1waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegionensetFieldPrgn1waMask)
	}
}

type RegisterRegionensetFieldPrgn1raEnumType bool

const (
	// RegisterRegionensetFieldPrgn1raEnumDisabled Read access watch in this PREGION is disabled
	RegisterRegionensetFieldPrgn1raEnumDisabled RegisterRegionensetFieldPrgn1raEnumType = false

	// RegisterRegionensetFieldPrgn1raEnumEnabled Read access watch in this PREGION is enabled
	RegisterRegionensetFieldPrgn1raEnumEnabled RegisterRegionensetFieldPrgn1raEnumType = true

	// RegisterRegionensetFieldPrgn1raEnumSet Enable read access watch in this PREGION
	RegisterRegionensetFieldPrgn1raEnumSet RegisterRegionensetFieldPrgn1raEnumType = true

	RegisterRegionensetFieldPrgn1raShift = 27
	RegisterRegionensetFieldPrgn1raMask  = 0x8000000
)

// GetPrgn1ra Enable read access watch in PREGION[1]
func (r *RegisterRegionensetType) GetPrgn1ra() RegisterRegionensetFieldPrgn1raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegionensetFieldPrgn1raMask) != 0
}

// SetPrgn1ra Enable read access watch in PREGION[1]
func (r *RegisterRegionensetType) SetPrgn1ra(value RegisterRegionensetFieldPrgn1raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegionensetFieldPrgn1raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegionensetFieldPrgn1raMask)
	}
}

// RegisterRegionenclrType Disable regions watch
type RegisterRegionenclrType uint32

func (r *RegisterRegionenclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegionenclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegionenclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegionenclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegionenclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRegionenclrFieldRgn0waEnumType bool

const (
	// RegisterRegionenclrFieldRgn0waEnumDisabled Write access watch in this region is disabled
	RegisterRegionenclrFieldRgn0waEnumDisabled RegisterRegionenclrFieldRgn0waEnumType = false

	// RegisterRegionenclrFieldRgn0waEnumEnabled Write access watch in this region is enabled
	RegisterRegionenclrFieldRgn0waEnumEnabled RegisterRegionenclrFieldRgn0waEnumType = true

	// RegisterRegionenclrFieldRgn0waEnumClear Disable write access watch in this region
	RegisterRegionenclrFieldRgn0waEnumClear RegisterRegionenclrFieldRgn0waEnumType = true

	RegisterRegionenclrFieldRgn0waShift = 0
	RegisterRegionenclrFieldRgn0waMask  = 0x1
)

// GetRgn0wa Disable write access watch in region[0]
func (r *RegisterRegionenclrType) GetRgn0wa() RegisterRegionenclrFieldRgn0waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegionenclrFieldRgn0waMask) != 0
}

// SetRgn0wa Disable write access watch in region[0]
func (r *RegisterRegionenclrType) SetRgn0wa(value RegisterRegionenclrFieldRgn0waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegionenclrFieldRgn0waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegionenclrFieldRgn0waMask)
	}
}

type RegisterRegionenclrFieldRgn0raEnumType bool

const (
	// RegisterRegionenclrFieldRgn0raEnumDisabled Read access watch in this region is disabled
	RegisterRegionenclrFieldRgn0raEnumDisabled RegisterRegionenclrFieldRgn0raEnumType = false

	// RegisterRegionenclrFieldRgn0raEnumEnabled Read access watch in this region is enabled
	RegisterRegionenclrFieldRgn0raEnumEnabled RegisterRegionenclrFieldRgn0raEnumType = true

	// RegisterRegionenclrFieldRgn0raEnumClear Disable read access watch in this region
	RegisterRegionenclrFieldRgn0raEnumClear RegisterRegionenclrFieldRgn0raEnumType = true

	RegisterRegionenclrFieldRgn0raShift = 1
	RegisterRegionenclrFieldRgn0raMask  = 0x2
)

// GetRgn0ra Disable read access watch in region[0]
func (r *RegisterRegionenclrType) GetRgn0ra() RegisterRegionenclrFieldRgn0raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegionenclrFieldRgn0raMask) != 0
}

// SetRgn0ra Disable read access watch in region[0]
func (r *RegisterRegionenclrType) SetRgn0ra(value RegisterRegionenclrFieldRgn0raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegionenclrFieldRgn0raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegionenclrFieldRgn0raMask)
	}
}

type RegisterRegionenclrFieldRgn1waEnumType bool

const (
	// RegisterRegionenclrFieldRgn1waEnumDisabled Write access watch in this region is disabled
	RegisterRegionenclrFieldRgn1waEnumDisabled RegisterRegionenclrFieldRgn1waEnumType = false

	// RegisterRegionenclrFieldRgn1waEnumEnabled Write access watch in this region is enabled
	RegisterRegionenclrFieldRgn1waEnumEnabled RegisterRegionenclrFieldRgn1waEnumType = true

	// RegisterRegionenclrFieldRgn1waEnumClear Disable write access watch in this region
	RegisterRegionenclrFieldRgn1waEnumClear RegisterRegionenclrFieldRgn1waEnumType = true

	RegisterRegionenclrFieldRgn1waShift = 2
	RegisterRegionenclrFieldRgn1waMask  = 0x4
)

// GetRgn1wa Disable write access watch in region[1]
func (r *RegisterRegionenclrType) GetRgn1wa() RegisterRegionenclrFieldRgn1waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegionenclrFieldRgn1waMask) != 0
}

// SetRgn1wa Disable write access watch in region[1]
func (r *RegisterRegionenclrType) SetRgn1wa(value RegisterRegionenclrFieldRgn1waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegionenclrFieldRgn1waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegionenclrFieldRgn1waMask)
	}
}

type RegisterRegionenclrFieldRgn1raEnumType bool

const (
	// RegisterRegionenclrFieldRgn1raEnumDisabled Read access watch in this region is disabled
	RegisterRegionenclrFieldRgn1raEnumDisabled RegisterRegionenclrFieldRgn1raEnumType = false

	// RegisterRegionenclrFieldRgn1raEnumEnabled Read access watch in this region is enabled
	RegisterRegionenclrFieldRgn1raEnumEnabled RegisterRegionenclrFieldRgn1raEnumType = true

	// RegisterRegionenclrFieldRgn1raEnumClear Disable read access watch in this region
	RegisterRegionenclrFieldRgn1raEnumClear RegisterRegionenclrFieldRgn1raEnumType = true

	RegisterRegionenclrFieldRgn1raShift = 3
	RegisterRegionenclrFieldRgn1raMask  = 0x8
)

// GetRgn1ra Disable read access watch in region[1]
func (r *RegisterRegionenclrType) GetRgn1ra() RegisterRegionenclrFieldRgn1raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegionenclrFieldRgn1raMask) != 0
}

// SetRgn1ra Disable read access watch in region[1]
func (r *RegisterRegionenclrType) SetRgn1ra(value RegisterRegionenclrFieldRgn1raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegionenclrFieldRgn1raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegionenclrFieldRgn1raMask)
	}
}

type RegisterRegionenclrFieldRgn2waEnumType bool

const (
	// RegisterRegionenclrFieldRgn2waEnumDisabled Write access watch in this region is disabled
	RegisterRegionenclrFieldRgn2waEnumDisabled RegisterRegionenclrFieldRgn2waEnumType = false

	// RegisterRegionenclrFieldRgn2waEnumEnabled Write access watch in this region is enabled
	RegisterRegionenclrFieldRgn2waEnumEnabled RegisterRegionenclrFieldRgn2waEnumType = true

	// RegisterRegionenclrFieldRgn2waEnumClear Disable write access watch in this region
	RegisterRegionenclrFieldRgn2waEnumClear RegisterRegionenclrFieldRgn2waEnumType = true

	RegisterRegionenclrFieldRgn2waShift = 4
	RegisterRegionenclrFieldRgn2waMask  = 0x10
)

// GetRgn2wa Disable write access watch in region[2]
func (r *RegisterRegionenclrType) GetRgn2wa() RegisterRegionenclrFieldRgn2waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegionenclrFieldRgn2waMask) != 0
}

// SetRgn2wa Disable write access watch in region[2]
func (r *RegisterRegionenclrType) SetRgn2wa(value RegisterRegionenclrFieldRgn2waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegionenclrFieldRgn2waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegionenclrFieldRgn2waMask)
	}
}

type RegisterRegionenclrFieldRgn2raEnumType bool

const (
	// RegisterRegionenclrFieldRgn2raEnumDisabled Read access watch in this region is disabled
	RegisterRegionenclrFieldRgn2raEnumDisabled RegisterRegionenclrFieldRgn2raEnumType = false

	// RegisterRegionenclrFieldRgn2raEnumEnabled Read access watch in this region is enabled
	RegisterRegionenclrFieldRgn2raEnumEnabled RegisterRegionenclrFieldRgn2raEnumType = true

	// RegisterRegionenclrFieldRgn2raEnumClear Disable read access watch in this region
	RegisterRegionenclrFieldRgn2raEnumClear RegisterRegionenclrFieldRgn2raEnumType = true

	RegisterRegionenclrFieldRgn2raShift = 5
	RegisterRegionenclrFieldRgn2raMask  = 0x20
)

// GetRgn2ra Disable read access watch in region[2]
func (r *RegisterRegionenclrType) GetRgn2ra() RegisterRegionenclrFieldRgn2raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegionenclrFieldRgn2raMask) != 0
}

// SetRgn2ra Disable read access watch in region[2]
func (r *RegisterRegionenclrType) SetRgn2ra(value RegisterRegionenclrFieldRgn2raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegionenclrFieldRgn2raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegionenclrFieldRgn2raMask)
	}
}

type RegisterRegionenclrFieldRgn3waEnumType bool

const (
	// RegisterRegionenclrFieldRgn3waEnumDisabled Write access watch in this region is disabled
	RegisterRegionenclrFieldRgn3waEnumDisabled RegisterRegionenclrFieldRgn3waEnumType = false

	// RegisterRegionenclrFieldRgn3waEnumEnabled Write access watch in this region is enabled
	RegisterRegionenclrFieldRgn3waEnumEnabled RegisterRegionenclrFieldRgn3waEnumType = true

	// RegisterRegionenclrFieldRgn3waEnumClear Disable write access watch in this region
	RegisterRegionenclrFieldRgn3waEnumClear RegisterRegionenclrFieldRgn3waEnumType = true

	RegisterRegionenclrFieldRgn3waShift = 6
	RegisterRegionenclrFieldRgn3waMask  = 0x40
)

// GetRgn3wa Disable write access watch in region[3]
func (r *RegisterRegionenclrType) GetRgn3wa() RegisterRegionenclrFieldRgn3waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegionenclrFieldRgn3waMask) != 0
}

// SetRgn3wa Disable write access watch in region[3]
func (r *RegisterRegionenclrType) SetRgn3wa(value RegisterRegionenclrFieldRgn3waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegionenclrFieldRgn3waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegionenclrFieldRgn3waMask)
	}
}

type RegisterRegionenclrFieldRgn3raEnumType bool

const (
	// RegisterRegionenclrFieldRgn3raEnumDisabled Read access watch in this region is disabled
	RegisterRegionenclrFieldRgn3raEnumDisabled RegisterRegionenclrFieldRgn3raEnumType = false

	// RegisterRegionenclrFieldRgn3raEnumEnabled Read access watch in this region is enabled
	RegisterRegionenclrFieldRgn3raEnumEnabled RegisterRegionenclrFieldRgn3raEnumType = true

	// RegisterRegionenclrFieldRgn3raEnumClear Disable read access watch in this region
	RegisterRegionenclrFieldRgn3raEnumClear RegisterRegionenclrFieldRgn3raEnumType = true

	RegisterRegionenclrFieldRgn3raShift = 7
	RegisterRegionenclrFieldRgn3raMask  = 0x80
)

// GetRgn3ra Disable read access watch in region[3]
func (r *RegisterRegionenclrType) GetRgn3ra() RegisterRegionenclrFieldRgn3raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegionenclrFieldRgn3raMask) != 0
}

// SetRgn3ra Disable read access watch in region[3]
func (r *RegisterRegionenclrType) SetRgn3ra(value RegisterRegionenclrFieldRgn3raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegionenclrFieldRgn3raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegionenclrFieldRgn3raMask)
	}
}

type RegisterRegionenclrFieldPrgn0waEnumType bool

const (
	// RegisterRegionenclrFieldPrgn0waEnumDisabled Write access watch in this PREGION is disabled
	RegisterRegionenclrFieldPrgn0waEnumDisabled RegisterRegionenclrFieldPrgn0waEnumType = false

	// RegisterRegionenclrFieldPrgn0waEnumEnabled Write access watch in this PREGION is enabled
	RegisterRegionenclrFieldPrgn0waEnumEnabled RegisterRegionenclrFieldPrgn0waEnumType = true

	// RegisterRegionenclrFieldPrgn0waEnumClear Disable write access watch in this PREGION
	RegisterRegionenclrFieldPrgn0waEnumClear RegisterRegionenclrFieldPrgn0waEnumType = true

	RegisterRegionenclrFieldPrgn0waShift = 24
	RegisterRegionenclrFieldPrgn0waMask  = 0x1000000
)

// GetPrgn0wa Disable write access watch in PREGION[0]
func (r *RegisterRegionenclrType) GetPrgn0wa() RegisterRegionenclrFieldPrgn0waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegionenclrFieldPrgn0waMask) != 0
}

// SetPrgn0wa Disable write access watch in PREGION[0]
func (r *RegisterRegionenclrType) SetPrgn0wa(value RegisterRegionenclrFieldPrgn0waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegionenclrFieldPrgn0waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegionenclrFieldPrgn0waMask)
	}
}

type RegisterRegionenclrFieldPrgn0raEnumType bool

const (
	// RegisterRegionenclrFieldPrgn0raEnumDisabled Read access watch in this PREGION is disabled
	RegisterRegionenclrFieldPrgn0raEnumDisabled RegisterRegionenclrFieldPrgn0raEnumType = false

	// RegisterRegionenclrFieldPrgn0raEnumEnabled Read access watch in this PREGION is enabled
	RegisterRegionenclrFieldPrgn0raEnumEnabled RegisterRegionenclrFieldPrgn0raEnumType = true

	// RegisterRegionenclrFieldPrgn0raEnumClear Disable read access watch in this PREGION
	RegisterRegionenclrFieldPrgn0raEnumClear RegisterRegionenclrFieldPrgn0raEnumType = true

	RegisterRegionenclrFieldPrgn0raShift = 25
	RegisterRegionenclrFieldPrgn0raMask  = 0x2000000
)

// GetPrgn0ra Disable read access watch in PREGION[0]
func (r *RegisterRegionenclrType) GetPrgn0ra() RegisterRegionenclrFieldPrgn0raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegionenclrFieldPrgn0raMask) != 0
}

// SetPrgn0ra Disable read access watch in PREGION[0]
func (r *RegisterRegionenclrType) SetPrgn0ra(value RegisterRegionenclrFieldPrgn0raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegionenclrFieldPrgn0raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegionenclrFieldPrgn0raMask)
	}
}

type RegisterRegionenclrFieldPrgn1waEnumType bool

const (
	// RegisterRegionenclrFieldPrgn1waEnumDisabled Write access watch in this PREGION is disabled
	RegisterRegionenclrFieldPrgn1waEnumDisabled RegisterRegionenclrFieldPrgn1waEnumType = false

	// RegisterRegionenclrFieldPrgn1waEnumEnabled Write access watch in this PREGION is enabled
	RegisterRegionenclrFieldPrgn1waEnumEnabled RegisterRegionenclrFieldPrgn1waEnumType = true

	// RegisterRegionenclrFieldPrgn1waEnumClear Disable write access watch in this PREGION
	RegisterRegionenclrFieldPrgn1waEnumClear RegisterRegionenclrFieldPrgn1waEnumType = true

	RegisterRegionenclrFieldPrgn1waShift = 26
	RegisterRegionenclrFieldPrgn1waMask  = 0x4000000
)

// GetPrgn1wa Disable write access watch in PREGION[1]
func (r *RegisterRegionenclrType) GetPrgn1wa() RegisterRegionenclrFieldPrgn1waEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegionenclrFieldPrgn1waMask) != 0
}

// SetPrgn1wa Disable write access watch in PREGION[1]
func (r *RegisterRegionenclrType) SetPrgn1wa(value RegisterRegionenclrFieldPrgn1waEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegionenclrFieldPrgn1waMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegionenclrFieldPrgn1waMask)
	}
}

type RegisterRegionenclrFieldPrgn1raEnumType bool

const (
	// RegisterRegionenclrFieldPrgn1raEnumDisabled Read access watch in this PREGION is disabled
	RegisterRegionenclrFieldPrgn1raEnumDisabled RegisterRegionenclrFieldPrgn1raEnumType = false

	// RegisterRegionenclrFieldPrgn1raEnumEnabled Read access watch in this PREGION is enabled
	RegisterRegionenclrFieldPrgn1raEnumEnabled RegisterRegionenclrFieldPrgn1raEnumType = true

	// RegisterRegionenclrFieldPrgn1raEnumClear Disable read access watch in this PREGION
	RegisterRegionenclrFieldPrgn1raEnumClear RegisterRegionenclrFieldPrgn1raEnumType = true

	RegisterRegionenclrFieldPrgn1raShift = 27
	RegisterRegionenclrFieldPrgn1raMask  = 0x8000000
)

// GetPrgn1ra Disable read access watch in PREGION[1]
func (r *RegisterRegionenclrType) GetPrgn1ra() RegisterRegionenclrFieldPrgn1raEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegionenclrFieldPrgn1raMask) != 0
}

// SetPrgn1ra Disable read access watch in PREGION[1]
func (r *RegisterRegionenclrType) SetPrgn1ra(value RegisterRegionenclrFieldPrgn1raEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegionenclrFieldPrgn1raMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegionenclrFieldPrgn1raMask)
	}
}

// RegisterWaType Description cluster: Write access to region n detected
type RegisterWaType uint32

func (r *RegisterWaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterWaFieldWaEnumType bool

const (
	// RegisterWaFieldWaEnumNotgenerated Event not generated
	RegisterWaFieldWaEnumNotgenerated RegisterWaFieldWaEnumType = false

	// RegisterWaFieldWaEnumGenerated Event generated
	RegisterWaFieldWaEnumGenerated RegisterWaFieldWaEnumType = true

	RegisterWaFieldWaShift = 0
	RegisterWaFieldWaMask  = 0x1
)

// GetWa Write access to region n detected
func (r *RegisterWaType) GetWa() RegisterWaFieldWaEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWaFieldWaMask) != 0
}

// SetWa Write access to region n detected
func (r *RegisterWaType) SetWa(value RegisterWaFieldWaEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWaFieldWaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWaFieldWaMask)
	}
}

// RegisterRaType Description cluster: Read access to region n detected
type RegisterRaType uint32

func (r *RegisterRaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRaFieldRaEnumType bool

const (
	// RegisterRaFieldRaEnumNotgenerated Event not generated
	RegisterRaFieldRaEnumNotgenerated RegisterRaFieldRaEnumType = false

	// RegisterRaFieldRaEnumGenerated Event generated
	RegisterRaFieldRaEnumGenerated RegisterRaFieldRaEnumType = true

	RegisterRaFieldRaShift = 0
	RegisterRaFieldRaMask  = 0x1
)

// GetRa Read access to region n detected
func (r *RegisterRaType) GetRa() RegisterRaFieldRaEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRaFieldRaMask) != 0
}

// SetRa Read access to region n detected
func (r *RegisterRaType) SetRa(value RegisterRaFieldRaEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRaFieldRaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRaFieldRaMask)
	}
}

// RegisterSubstatwaType Description cluster: Source of event/interrupt in region n, write access detected while corresponding subregion was enabled for watching
type RegisterSubstatwaType uint32

func (r *RegisterSubstatwaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSubstatwaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSubstatwaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSubstatwaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSubstatwaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSubstatwaFieldSr0EnumType bool

const (
	// RegisterSubstatwaFieldSr0EnumNoaccess No write access occurred in this subregion
	RegisterSubstatwaFieldSr0EnumNoaccess RegisterSubstatwaFieldSr0EnumType = false

	// RegisterSubstatwaFieldSr0EnumAccess Write access(es) occurred in this subregion
	RegisterSubstatwaFieldSr0EnumAccess RegisterSubstatwaFieldSr0EnumType = true

	RegisterSubstatwaFieldSr0Shift = 0
	RegisterSubstatwaFieldSr0Mask  = 0x1
)

// GetSr0 Subregion 0 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) GetSr0() RegisterSubstatwaFieldSr0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatwaFieldSr0Mask) != 0
}

// SetSr0 Subregion 0 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) SetSr0(value RegisterSubstatwaFieldSr0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatwaFieldSr0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatwaFieldSr0Mask)
	}
}

type RegisterSubstatwaFieldSr1EnumType bool

const (
	// RegisterSubstatwaFieldSr1EnumNoaccess No write access occurred in this subregion
	RegisterSubstatwaFieldSr1EnumNoaccess RegisterSubstatwaFieldSr1EnumType = false

	// RegisterSubstatwaFieldSr1EnumAccess Write access(es) occurred in this subregion
	RegisterSubstatwaFieldSr1EnumAccess RegisterSubstatwaFieldSr1EnumType = true

	RegisterSubstatwaFieldSr1Shift = 1
	RegisterSubstatwaFieldSr1Mask  = 0x2
)

// GetSr1 Subregion 1 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) GetSr1() RegisterSubstatwaFieldSr1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatwaFieldSr1Mask) != 0
}

// SetSr1 Subregion 1 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) SetSr1(value RegisterSubstatwaFieldSr1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatwaFieldSr1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatwaFieldSr1Mask)
	}
}

type RegisterSubstatwaFieldSr2EnumType bool

const (
	// RegisterSubstatwaFieldSr2EnumNoaccess No write access occurred in this subregion
	RegisterSubstatwaFieldSr2EnumNoaccess RegisterSubstatwaFieldSr2EnumType = false

	// RegisterSubstatwaFieldSr2EnumAccess Write access(es) occurred in this subregion
	RegisterSubstatwaFieldSr2EnumAccess RegisterSubstatwaFieldSr2EnumType = true

	RegisterSubstatwaFieldSr2Shift = 2
	RegisterSubstatwaFieldSr2Mask  = 0x4
)

// GetSr2 Subregion 2 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) GetSr2() RegisterSubstatwaFieldSr2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatwaFieldSr2Mask) != 0
}

// SetSr2 Subregion 2 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) SetSr2(value RegisterSubstatwaFieldSr2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatwaFieldSr2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatwaFieldSr2Mask)
	}
}

type RegisterSubstatwaFieldSr3EnumType bool

const (
	// RegisterSubstatwaFieldSr3EnumNoaccess No write access occurred in this subregion
	RegisterSubstatwaFieldSr3EnumNoaccess RegisterSubstatwaFieldSr3EnumType = false

	// RegisterSubstatwaFieldSr3EnumAccess Write access(es) occurred in this subregion
	RegisterSubstatwaFieldSr3EnumAccess RegisterSubstatwaFieldSr3EnumType = true

	RegisterSubstatwaFieldSr3Shift = 3
	RegisterSubstatwaFieldSr3Mask  = 0x8
)

// GetSr3 Subregion 3 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) GetSr3() RegisterSubstatwaFieldSr3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatwaFieldSr3Mask) != 0
}

// SetSr3 Subregion 3 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) SetSr3(value RegisterSubstatwaFieldSr3EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatwaFieldSr3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatwaFieldSr3Mask)
	}
}

type RegisterSubstatwaFieldSr4EnumType bool

const (
	// RegisterSubstatwaFieldSr4EnumNoaccess No write access occurred in this subregion
	RegisterSubstatwaFieldSr4EnumNoaccess RegisterSubstatwaFieldSr4EnumType = false

	// RegisterSubstatwaFieldSr4EnumAccess Write access(es) occurred in this subregion
	RegisterSubstatwaFieldSr4EnumAccess RegisterSubstatwaFieldSr4EnumType = true

	RegisterSubstatwaFieldSr4Shift = 4
	RegisterSubstatwaFieldSr4Mask  = 0x10
)

// GetSr4 Subregion 4 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) GetSr4() RegisterSubstatwaFieldSr4EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatwaFieldSr4Mask) != 0
}

// SetSr4 Subregion 4 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) SetSr4(value RegisterSubstatwaFieldSr4EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatwaFieldSr4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatwaFieldSr4Mask)
	}
}

type RegisterSubstatwaFieldSr5EnumType bool

const (
	// RegisterSubstatwaFieldSr5EnumNoaccess No write access occurred in this subregion
	RegisterSubstatwaFieldSr5EnumNoaccess RegisterSubstatwaFieldSr5EnumType = false

	// RegisterSubstatwaFieldSr5EnumAccess Write access(es) occurred in this subregion
	RegisterSubstatwaFieldSr5EnumAccess RegisterSubstatwaFieldSr5EnumType = true

	RegisterSubstatwaFieldSr5Shift = 5
	RegisterSubstatwaFieldSr5Mask  = 0x20
)

// GetSr5 Subregion 5 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) GetSr5() RegisterSubstatwaFieldSr5EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatwaFieldSr5Mask) != 0
}

// SetSr5 Subregion 5 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) SetSr5(value RegisterSubstatwaFieldSr5EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatwaFieldSr5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatwaFieldSr5Mask)
	}
}

type RegisterSubstatwaFieldSr6EnumType bool

const (
	// RegisterSubstatwaFieldSr6EnumNoaccess No write access occurred in this subregion
	RegisterSubstatwaFieldSr6EnumNoaccess RegisterSubstatwaFieldSr6EnumType = false

	// RegisterSubstatwaFieldSr6EnumAccess Write access(es) occurred in this subregion
	RegisterSubstatwaFieldSr6EnumAccess RegisterSubstatwaFieldSr6EnumType = true

	RegisterSubstatwaFieldSr6Shift = 6
	RegisterSubstatwaFieldSr6Mask  = 0x40
)

// GetSr6 Subregion 6 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) GetSr6() RegisterSubstatwaFieldSr6EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatwaFieldSr6Mask) != 0
}

// SetSr6 Subregion 6 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) SetSr6(value RegisterSubstatwaFieldSr6EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatwaFieldSr6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatwaFieldSr6Mask)
	}
}

type RegisterSubstatwaFieldSr7EnumType bool

const (
	// RegisterSubstatwaFieldSr7EnumNoaccess No write access occurred in this subregion
	RegisterSubstatwaFieldSr7EnumNoaccess RegisterSubstatwaFieldSr7EnumType = false

	// RegisterSubstatwaFieldSr7EnumAccess Write access(es) occurred in this subregion
	RegisterSubstatwaFieldSr7EnumAccess RegisterSubstatwaFieldSr7EnumType = true

	RegisterSubstatwaFieldSr7Shift = 7
	RegisterSubstatwaFieldSr7Mask  = 0x80
)

// GetSr7 Subregion 7 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) GetSr7() RegisterSubstatwaFieldSr7EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatwaFieldSr7Mask) != 0
}

// SetSr7 Subregion 7 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) SetSr7(value RegisterSubstatwaFieldSr7EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatwaFieldSr7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatwaFieldSr7Mask)
	}
}

type RegisterSubstatwaFieldSr8EnumType bool

const (
	// RegisterSubstatwaFieldSr8EnumNoaccess No write access occurred in this subregion
	RegisterSubstatwaFieldSr8EnumNoaccess RegisterSubstatwaFieldSr8EnumType = false

	// RegisterSubstatwaFieldSr8EnumAccess Write access(es) occurred in this subregion
	RegisterSubstatwaFieldSr8EnumAccess RegisterSubstatwaFieldSr8EnumType = true

	RegisterSubstatwaFieldSr8Shift = 8
	RegisterSubstatwaFieldSr8Mask  = 0x100
)

// GetSr8 Subregion 8 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) GetSr8() RegisterSubstatwaFieldSr8EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatwaFieldSr8Mask) != 0
}

// SetSr8 Subregion 8 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) SetSr8(value RegisterSubstatwaFieldSr8EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatwaFieldSr8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatwaFieldSr8Mask)
	}
}

type RegisterSubstatwaFieldSr9EnumType bool

const (
	// RegisterSubstatwaFieldSr9EnumNoaccess No write access occurred in this subregion
	RegisterSubstatwaFieldSr9EnumNoaccess RegisterSubstatwaFieldSr9EnumType = false

	// RegisterSubstatwaFieldSr9EnumAccess Write access(es) occurred in this subregion
	RegisterSubstatwaFieldSr9EnumAccess RegisterSubstatwaFieldSr9EnumType = true

	RegisterSubstatwaFieldSr9Shift = 9
	RegisterSubstatwaFieldSr9Mask  = 0x200
)

// GetSr9 Subregion 9 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) GetSr9() RegisterSubstatwaFieldSr9EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatwaFieldSr9Mask) != 0
}

// SetSr9 Subregion 9 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) SetSr9(value RegisterSubstatwaFieldSr9EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatwaFieldSr9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatwaFieldSr9Mask)
	}
}

type RegisterSubstatwaFieldSr10EnumType bool

const (
	// RegisterSubstatwaFieldSr10EnumNoaccess No write access occurred in this subregion
	RegisterSubstatwaFieldSr10EnumNoaccess RegisterSubstatwaFieldSr10EnumType = false

	// RegisterSubstatwaFieldSr10EnumAccess Write access(es) occurred in this subregion
	RegisterSubstatwaFieldSr10EnumAccess RegisterSubstatwaFieldSr10EnumType = true

	RegisterSubstatwaFieldSr10Shift = 10
	RegisterSubstatwaFieldSr10Mask  = 0x400
)

// GetSr10 Subregion 10 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) GetSr10() RegisterSubstatwaFieldSr10EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatwaFieldSr10Mask) != 0
}

// SetSr10 Subregion 10 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) SetSr10(value RegisterSubstatwaFieldSr10EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatwaFieldSr10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatwaFieldSr10Mask)
	}
}

type RegisterSubstatwaFieldSr11EnumType bool

const (
	// RegisterSubstatwaFieldSr11EnumNoaccess No write access occurred in this subregion
	RegisterSubstatwaFieldSr11EnumNoaccess RegisterSubstatwaFieldSr11EnumType = false

	// RegisterSubstatwaFieldSr11EnumAccess Write access(es) occurred in this subregion
	RegisterSubstatwaFieldSr11EnumAccess RegisterSubstatwaFieldSr11EnumType = true

	RegisterSubstatwaFieldSr11Shift = 11
	RegisterSubstatwaFieldSr11Mask  = 0x800
)

// GetSr11 Subregion 11 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) GetSr11() RegisterSubstatwaFieldSr11EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatwaFieldSr11Mask) != 0
}

// SetSr11 Subregion 11 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) SetSr11(value RegisterSubstatwaFieldSr11EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatwaFieldSr11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatwaFieldSr11Mask)
	}
}

type RegisterSubstatwaFieldSr12EnumType bool

const (
	// RegisterSubstatwaFieldSr12EnumNoaccess No write access occurred in this subregion
	RegisterSubstatwaFieldSr12EnumNoaccess RegisterSubstatwaFieldSr12EnumType = false

	// RegisterSubstatwaFieldSr12EnumAccess Write access(es) occurred in this subregion
	RegisterSubstatwaFieldSr12EnumAccess RegisterSubstatwaFieldSr12EnumType = true

	RegisterSubstatwaFieldSr12Shift = 12
	RegisterSubstatwaFieldSr12Mask  = 0x1000
)

// GetSr12 Subregion 12 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) GetSr12() RegisterSubstatwaFieldSr12EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatwaFieldSr12Mask) != 0
}

// SetSr12 Subregion 12 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) SetSr12(value RegisterSubstatwaFieldSr12EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatwaFieldSr12Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatwaFieldSr12Mask)
	}
}

type RegisterSubstatwaFieldSr13EnumType bool

const (
	// RegisterSubstatwaFieldSr13EnumNoaccess No write access occurred in this subregion
	RegisterSubstatwaFieldSr13EnumNoaccess RegisterSubstatwaFieldSr13EnumType = false

	// RegisterSubstatwaFieldSr13EnumAccess Write access(es) occurred in this subregion
	RegisterSubstatwaFieldSr13EnumAccess RegisterSubstatwaFieldSr13EnumType = true

	RegisterSubstatwaFieldSr13Shift = 13
	RegisterSubstatwaFieldSr13Mask  = 0x2000
)

// GetSr13 Subregion 13 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) GetSr13() RegisterSubstatwaFieldSr13EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatwaFieldSr13Mask) != 0
}

// SetSr13 Subregion 13 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) SetSr13(value RegisterSubstatwaFieldSr13EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatwaFieldSr13Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatwaFieldSr13Mask)
	}
}

type RegisterSubstatwaFieldSr14EnumType bool

const (
	// RegisterSubstatwaFieldSr14EnumNoaccess No write access occurred in this subregion
	RegisterSubstatwaFieldSr14EnumNoaccess RegisterSubstatwaFieldSr14EnumType = false

	// RegisterSubstatwaFieldSr14EnumAccess Write access(es) occurred in this subregion
	RegisterSubstatwaFieldSr14EnumAccess RegisterSubstatwaFieldSr14EnumType = true

	RegisterSubstatwaFieldSr14Shift = 14
	RegisterSubstatwaFieldSr14Mask  = 0x4000
)

// GetSr14 Subregion 14 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) GetSr14() RegisterSubstatwaFieldSr14EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatwaFieldSr14Mask) != 0
}

// SetSr14 Subregion 14 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) SetSr14(value RegisterSubstatwaFieldSr14EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatwaFieldSr14Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatwaFieldSr14Mask)
	}
}

type RegisterSubstatwaFieldSr15EnumType bool

const (
	// RegisterSubstatwaFieldSr15EnumNoaccess No write access occurred in this subregion
	RegisterSubstatwaFieldSr15EnumNoaccess RegisterSubstatwaFieldSr15EnumType = false

	// RegisterSubstatwaFieldSr15EnumAccess Write access(es) occurred in this subregion
	RegisterSubstatwaFieldSr15EnumAccess RegisterSubstatwaFieldSr15EnumType = true

	RegisterSubstatwaFieldSr15Shift = 15
	RegisterSubstatwaFieldSr15Mask  = 0x8000
)

// GetSr15 Subregion 15 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) GetSr15() RegisterSubstatwaFieldSr15EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatwaFieldSr15Mask) != 0
}

// SetSr15 Subregion 15 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) SetSr15(value RegisterSubstatwaFieldSr15EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatwaFieldSr15Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatwaFieldSr15Mask)
	}
}

type RegisterSubstatwaFieldSr16EnumType bool

const (
	// RegisterSubstatwaFieldSr16EnumNoaccess No write access occurred in this subregion
	RegisterSubstatwaFieldSr16EnumNoaccess RegisterSubstatwaFieldSr16EnumType = false

	// RegisterSubstatwaFieldSr16EnumAccess Write access(es) occurred in this subregion
	RegisterSubstatwaFieldSr16EnumAccess RegisterSubstatwaFieldSr16EnumType = true

	RegisterSubstatwaFieldSr16Shift = 16
	RegisterSubstatwaFieldSr16Mask  = 0x10000
)

// GetSr16 Subregion 16 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) GetSr16() RegisterSubstatwaFieldSr16EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatwaFieldSr16Mask) != 0
}

// SetSr16 Subregion 16 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) SetSr16(value RegisterSubstatwaFieldSr16EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatwaFieldSr16Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatwaFieldSr16Mask)
	}
}

type RegisterSubstatwaFieldSr17EnumType bool

const (
	// RegisterSubstatwaFieldSr17EnumNoaccess No write access occurred in this subregion
	RegisterSubstatwaFieldSr17EnumNoaccess RegisterSubstatwaFieldSr17EnumType = false

	// RegisterSubstatwaFieldSr17EnumAccess Write access(es) occurred in this subregion
	RegisterSubstatwaFieldSr17EnumAccess RegisterSubstatwaFieldSr17EnumType = true

	RegisterSubstatwaFieldSr17Shift = 17
	RegisterSubstatwaFieldSr17Mask  = 0x20000
)

// GetSr17 Subregion 17 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) GetSr17() RegisterSubstatwaFieldSr17EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatwaFieldSr17Mask) != 0
}

// SetSr17 Subregion 17 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) SetSr17(value RegisterSubstatwaFieldSr17EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatwaFieldSr17Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatwaFieldSr17Mask)
	}
}

type RegisterSubstatwaFieldSr18EnumType bool

const (
	// RegisterSubstatwaFieldSr18EnumNoaccess No write access occurred in this subregion
	RegisterSubstatwaFieldSr18EnumNoaccess RegisterSubstatwaFieldSr18EnumType = false

	// RegisterSubstatwaFieldSr18EnumAccess Write access(es) occurred in this subregion
	RegisterSubstatwaFieldSr18EnumAccess RegisterSubstatwaFieldSr18EnumType = true

	RegisterSubstatwaFieldSr18Shift = 18
	RegisterSubstatwaFieldSr18Mask  = 0x40000
)

// GetSr18 Subregion 18 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) GetSr18() RegisterSubstatwaFieldSr18EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatwaFieldSr18Mask) != 0
}

// SetSr18 Subregion 18 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) SetSr18(value RegisterSubstatwaFieldSr18EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatwaFieldSr18Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatwaFieldSr18Mask)
	}
}

type RegisterSubstatwaFieldSr19EnumType bool

const (
	// RegisterSubstatwaFieldSr19EnumNoaccess No write access occurred in this subregion
	RegisterSubstatwaFieldSr19EnumNoaccess RegisterSubstatwaFieldSr19EnumType = false

	// RegisterSubstatwaFieldSr19EnumAccess Write access(es) occurred in this subregion
	RegisterSubstatwaFieldSr19EnumAccess RegisterSubstatwaFieldSr19EnumType = true

	RegisterSubstatwaFieldSr19Shift = 19
	RegisterSubstatwaFieldSr19Mask  = 0x80000
)

// GetSr19 Subregion 19 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) GetSr19() RegisterSubstatwaFieldSr19EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatwaFieldSr19Mask) != 0
}

// SetSr19 Subregion 19 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) SetSr19(value RegisterSubstatwaFieldSr19EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatwaFieldSr19Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatwaFieldSr19Mask)
	}
}

type RegisterSubstatwaFieldSr20EnumType bool

const (
	// RegisterSubstatwaFieldSr20EnumNoaccess No write access occurred in this subregion
	RegisterSubstatwaFieldSr20EnumNoaccess RegisterSubstatwaFieldSr20EnumType = false

	// RegisterSubstatwaFieldSr20EnumAccess Write access(es) occurred in this subregion
	RegisterSubstatwaFieldSr20EnumAccess RegisterSubstatwaFieldSr20EnumType = true

	RegisterSubstatwaFieldSr20Shift = 20
	RegisterSubstatwaFieldSr20Mask  = 0x100000
)

// GetSr20 Subregion 20 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) GetSr20() RegisterSubstatwaFieldSr20EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatwaFieldSr20Mask) != 0
}

// SetSr20 Subregion 20 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) SetSr20(value RegisterSubstatwaFieldSr20EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatwaFieldSr20Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatwaFieldSr20Mask)
	}
}

type RegisterSubstatwaFieldSr21EnumType bool

const (
	// RegisterSubstatwaFieldSr21EnumNoaccess No write access occurred in this subregion
	RegisterSubstatwaFieldSr21EnumNoaccess RegisterSubstatwaFieldSr21EnumType = false

	// RegisterSubstatwaFieldSr21EnumAccess Write access(es) occurred in this subregion
	RegisterSubstatwaFieldSr21EnumAccess RegisterSubstatwaFieldSr21EnumType = true

	RegisterSubstatwaFieldSr21Shift = 21
	RegisterSubstatwaFieldSr21Mask  = 0x200000
)

// GetSr21 Subregion 21 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) GetSr21() RegisterSubstatwaFieldSr21EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatwaFieldSr21Mask) != 0
}

// SetSr21 Subregion 21 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) SetSr21(value RegisterSubstatwaFieldSr21EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatwaFieldSr21Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatwaFieldSr21Mask)
	}
}

type RegisterSubstatwaFieldSr22EnumType bool

const (
	// RegisterSubstatwaFieldSr22EnumNoaccess No write access occurred in this subregion
	RegisterSubstatwaFieldSr22EnumNoaccess RegisterSubstatwaFieldSr22EnumType = false

	// RegisterSubstatwaFieldSr22EnumAccess Write access(es) occurred in this subregion
	RegisterSubstatwaFieldSr22EnumAccess RegisterSubstatwaFieldSr22EnumType = true

	RegisterSubstatwaFieldSr22Shift = 22
	RegisterSubstatwaFieldSr22Mask  = 0x400000
)

// GetSr22 Subregion 22 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) GetSr22() RegisterSubstatwaFieldSr22EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatwaFieldSr22Mask) != 0
}

// SetSr22 Subregion 22 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) SetSr22(value RegisterSubstatwaFieldSr22EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatwaFieldSr22Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatwaFieldSr22Mask)
	}
}

type RegisterSubstatwaFieldSr23EnumType bool

const (
	// RegisterSubstatwaFieldSr23EnumNoaccess No write access occurred in this subregion
	RegisterSubstatwaFieldSr23EnumNoaccess RegisterSubstatwaFieldSr23EnumType = false

	// RegisterSubstatwaFieldSr23EnumAccess Write access(es) occurred in this subregion
	RegisterSubstatwaFieldSr23EnumAccess RegisterSubstatwaFieldSr23EnumType = true

	RegisterSubstatwaFieldSr23Shift = 23
	RegisterSubstatwaFieldSr23Mask  = 0x800000
)

// GetSr23 Subregion 23 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) GetSr23() RegisterSubstatwaFieldSr23EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatwaFieldSr23Mask) != 0
}

// SetSr23 Subregion 23 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) SetSr23(value RegisterSubstatwaFieldSr23EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatwaFieldSr23Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatwaFieldSr23Mask)
	}
}

type RegisterSubstatwaFieldSr24EnumType bool

const (
	// RegisterSubstatwaFieldSr24EnumNoaccess No write access occurred in this subregion
	RegisterSubstatwaFieldSr24EnumNoaccess RegisterSubstatwaFieldSr24EnumType = false

	// RegisterSubstatwaFieldSr24EnumAccess Write access(es) occurred in this subregion
	RegisterSubstatwaFieldSr24EnumAccess RegisterSubstatwaFieldSr24EnumType = true

	RegisterSubstatwaFieldSr24Shift = 24
	RegisterSubstatwaFieldSr24Mask  = 0x1000000
)

// GetSr24 Subregion 24 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) GetSr24() RegisterSubstatwaFieldSr24EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatwaFieldSr24Mask) != 0
}

// SetSr24 Subregion 24 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) SetSr24(value RegisterSubstatwaFieldSr24EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatwaFieldSr24Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatwaFieldSr24Mask)
	}
}

type RegisterSubstatwaFieldSr25EnumType bool

const (
	// RegisterSubstatwaFieldSr25EnumNoaccess No write access occurred in this subregion
	RegisterSubstatwaFieldSr25EnumNoaccess RegisterSubstatwaFieldSr25EnumType = false

	// RegisterSubstatwaFieldSr25EnumAccess Write access(es) occurred in this subregion
	RegisterSubstatwaFieldSr25EnumAccess RegisterSubstatwaFieldSr25EnumType = true

	RegisterSubstatwaFieldSr25Shift = 25
	RegisterSubstatwaFieldSr25Mask  = 0x2000000
)

// GetSr25 Subregion 25 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) GetSr25() RegisterSubstatwaFieldSr25EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatwaFieldSr25Mask) != 0
}

// SetSr25 Subregion 25 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) SetSr25(value RegisterSubstatwaFieldSr25EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatwaFieldSr25Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatwaFieldSr25Mask)
	}
}

type RegisterSubstatwaFieldSr26EnumType bool

const (
	// RegisterSubstatwaFieldSr26EnumNoaccess No write access occurred in this subregion
	RegisterSubstatwaFieldSr26EnumNoaccess RegisterSubstatwaFieldSr26EnumType = false

	// RegisterSubstatwaFieldSr26EnumAccess Write access(es) occurred in this subregion
	RegisterSubstatwaFieldSr26EnumAccess RegisterSubstatwaFieldSr26EnumType = true

	RegisterSubstatwaFieldSr26Shift = 26
	RegisterSubstatwaFieldSr26Mask  = 0x4000000
)

// GetSr26 Subregion 26 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) GetSr26() RegisterSubstatwaFieldSr26EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatwaFieldSr26Mask) != 0
}

// SetSr26 Subregion 26 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) SetSr26(value RegisterSubstatwaFieldSr26EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatwaFieldSr26Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatwaFieldSr26Mask)
	}
}

type RegisterSubstatwaFieldSr27EnumType bool

const (
	// RegisterSubstatwaFieldSr27EnumNoaccess No write access occurred in this subregion
	RegisterSubstatwaFieldSr27EnumNoaccess RegisterSubstatwaFieldSr27EnumType = false

	// RegisterSubstatwaFieldSr27EnumAccess Write access(es) occurred in this subregion
	RegisterSubstatwaFieldSr27EnumAccess RegisterSubstatwaFieldSr27EnumType = true

	RegisterSubstatwaFieldSr27Shift = 27
	RegisterSubstatwaFieldSr27Mask  = 0x8000000
)

// GetSr27 Subregion 27 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) GetSr27() RegisterSubstatwaFieldSr27EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatwaFieldSr27Mask) != 0
}

// SetSr27 Subregion 27 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) SetSr27(value RegisterSubstatwaFieldSr27EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatwaFieldSr27Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatwaFieldSr27Mask)
	}
}

type RegisterSubstatwaFieldSr28EnumType bool

const (
	// RegisterSubstatwaFieldSr28EnumNoaccess No write access occurred in this subregion
	RegisterSubstatwaFieldSr28EnumNoaccess RegisterSubstatwaFieldSr28EnumType = false

	// RegisterSubstatwaFieldSr28EnumAccess Write access(es) occurred in this subregion
	RegisterSubstatwaFieldSr28EnumAccess RegisterSubstatwaFieldSr28EnumType = true

	RegisterSubstatwaFieldSr28Shift = 28
	RegisterSubstatwaFieldSr28Mask  = 0x10000000
)

// GetSr28 Subregion 28 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) GetSr28() RegisterSubstatwaFieldSr28EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatwaFieldSr28Mask) != 0
}

// SetSr28 Subregion 28 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) SetSr28(value RegisterSubstatwaFieldSr28EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatwaFieldSr28Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatwaFieldSr28Mask)
	}
}

type RegisterSubstatwaFieldSr29EnumType bool

const (
	// RegisterSubstatwaFieldSr29EnumNoaccess No write access occurred in this subregion
	RegisterSubstatwaFieldSr29EnumNoaccess RegisterSubstatwaFieldSr29EnumType = false

	// RegisterSubstatwaFieldSr29EnumAccess Write access(es) occurred in this subregion
	RegisterSubstatwaFieldSr29EnumAccess RegisterSubstatwaFieldSr29EnumType = true

	RegisterSubstatwaFieldSr29Shift = 29
	RegisterSubstatwaFieldSr29Mask  = 0x20000000
)

// GetSr29 Subregion 29 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) GetSr29() RegisterSubstatwaFieldSr29EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatwaFieldSr29Mask) != 0
}

// SetSr29 Subregion 29 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) SetSr29(value RegisterSubstatwaFieldSr29EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatwaFieldSr29Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatwaFieldSr29Mask)
	}
}

type RegisterSubstatwaFieldSr30EnumType bool

const (
	// RegisterSubstatwaFieldSr30EnumNoaccess No write access occurred in this subregion
	RegisterSubstatwaFieldSr30EnumNoaccess RegisterSubstatwaFieldSr30EnumType = false

	// RegisterSubstatwaFieldSr30EnumAccess Write access(es) occurred in this subregion
	RegisterSubstatwaFieldSr30EnumAccess RegisterSubstatwaFieldSr30EnumType = true

	RegisterSubstatwaFieldSr30Shift = 30
	RegisterSubstatwaFieldSr30Mask  = 0x40000000
)

// GetSr30 Subregion 30 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) GetSr30() RegisterSubstatwaFieldSr30EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatwaFieldSr30Mask) != 0
}

// SetSr30 Subregion 30 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) SetSr30(value RegisterSubstatwaFieldSr30EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatwaFieldSr30Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatwaFieldSr30Mask)
	}
}

type RegisterSubstatwaFieldSr31EnumType bool

const (
	// RegisterSubstatwaFieldSr31EnumNoaccess No write access occurred in this subregion
	RegisterSubstatwaFieldSr31EnumNoaccess RegisterSubstatwaFieldSr31EnumType = false

	// RegisterSubstatwaFieldSr31EnumAccess Write access(es) occurred in this subregion
	RegisterSubstatwaFieldSr31EnumAccess RegisterSubstatwaFieldSr31EnumType = true

	RegisterSubstatwaFieldSr31Shift = 31
	RegisterSubstatwaFieldSr31Mask  = 0x80000000
)

// GetSr31 Subregion 31 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) GetSr31() RegisterSubstatwaFieldSr31EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatwaFieldSr31Mask) != 0
}

// SetSr31 Subregion 31 in region n (write '1' to clear)
func (r *RegisterSubstatwaType) SetSr31(value RegisterSubstatwaFieldSr31EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatwaFieldSr31Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatwaFieldSr31Mask)
	}
}

// RegisterSubstatraType Description cluster: Source of event/interrupt in region n, read access detected while corresponding subregion was enabled for watching
type RegisterSubstatraType uint32

func (r *RegisterSubstatraType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSubstatraType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSubstatraType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSubstatraType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSubstatraType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSubstatraFieldSr0EnumType bool

const (
	// RegisterSubstatraFieldSr0EnumNoaccess No read access occurred in this subregion
	RegisterSubstatraFieldSr0EnumNoaccess RegisterSubstatraFieldSr0EnumType = false

	// RegisterSubstatraFieldSr0EnumAccess Read access(es) occurred in this subregion
	RegisterSubstatraFieldSr0EnumAccess RegisterSubstatraFieldSr0EnumType = true

	RegisterSubstatraFieldSr0Shift = 0
	RegisterSubstatraFieldSr0Mask  = 0x1
)

// GetSr0 Subregion 0 in region n (write '1' to clear)
func (r *RegisterSubstatraType) GetSr0() RegisterSubstatraFieldSr0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatraFieldSr0Mask) != 0
}

// SetSr0 Subregion 0 in region n (write '1' to clear)
func (r *RegisterSubstatraType) SetSr0(value RegisterSubstatraFieldSr0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatraFieldSr0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatraFieldSr0Mask)
	}
}

type RegisterSubstatraFieldSr1EnumType bool

const (
	// RegisterSubstatraFieldSr1EnumNoaccess No read access occurred in this subregion
	RegisterSubstatraFieldSr1EnumNoaccess RegisterSubstatraFieldSr1EnumType = false

	// RegisterSubstatraFieldSr1EnumAccess Read access(es) occurred in this subregion
	RegisterSubstatraFieldSr1EnumAccess RegisterSubstatraFieldSr1EnumType = true

	RegisterSubstatraFieldSr1Shift = 1
	RegisterSubstatraFieldSr1Mask  = 0x2
)

// GetSr1 Subregion 1 in region n (write '1' to clear)
func (r *RegisterSubstatraType) GetSr1() RegisterSubstatraFieldSr1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatraFieldSr1Mask) != 0
}

// SetSr1 Subregion 1 in region n (write '1' to clear)
func (r *RegisterSubstatraType) SetSr1(value RegisterSubstatraFieldSr1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatraFieldSr1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatraFieldSr1Mask)
	}
}

type RegisterSubstatraFieldSr2EnumType bool

const (
	// RegisterSubstatraFieldSr2EnumNoaccess No read access occurred in this subregion
	RegisterSubstatraFieldSr2EnumNoaccess RegisterSubstatraFieldSr2EnumType = false

	// RegisterSubstatraFieldSr2EnumAccess Read access(es) occurred in this subregion
	RegisterSubstatraFieldSr2EnumAccess RegisterSubstatraFieldSr2EnumType = true

	RegisterSubstatraFieldSr2Shift = 2
	RegisterSubstatraFieldSr2Mask  = 0x4
)

// GetSr2 Subregion 2 in region n (write '1' to clear)
func (r *RegisterSubstatraType) GetSr2() RegisterSubstatraFieldSr2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatraFieldSr2Mask) != 0
}

// SetSr2 Subregion 2 in region n (write '1' to clear)
func (r *RegisterSubstatraType) SetSr2(value RegisterSubstatraFieldSr2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatraFieldSr2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatraFieldSr2Mask)
	}
}

type RegisterSubstatraFieldSr3EnumType bool

const (
	// RegisterSubstatraFieldSr3EnumNoaccess No read access occurred in this subregion
	RegisterSubstatraFieldSr3EnumNoaccess RegisterSubstatraFieldSr3EnumType = false

	// RegisterSubstatraFieldSr3EnumAccess Read access(es) occurred in this subregion
	RegisterSubstatraFieldSr3EnumAccess RegisterSubstatraFieldSr3EnumType = true

	RegisterSubstatraFieldSr3Shift = 3
	RegisterSubstatraFieldSr3Mask  = 0x8
)

// GetSr3 Subregion 3 in region n (write '1' to clear)
func (r *RegisterSubstatraType) GetSr3() RegisterSubstatraFieldSr3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatraFieldSr3Mask) != 0
}

// SetSr3 Subregion 3 in region n (write '1' to clear)
func (r *RegisterSubstatraType) SetSr3(value RegisterSubstatraFieldSr3EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatraFieldSr3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatraFieldSr3Mask)
	}
}

type RegisterSubstatraFieldSr4EnumType bool

const (
	// RegisterSubstatraFieldSr4EnumNoaccess No read access occurred in this subregion
	RegisterSubstatraFieldSr4EnumNoaccess RegisterSubstatraFieldSr4EnumType = false

	// RegisterSubstatraFieldSr4EnumAccess Read access(es) occurred in this subregion
	RegisterSubstatraFieldSr4EnumAccess RegisterSubstatraFieldSr4EnumType = true

	RegisterSubstatraFieldSr4Shift = 4
	RegisterSubstatraFieldSr4Mask  = 0x10
)

// GetSr4 Subregion 4 in region n (write '1' to clear)
func (r *RegisterSubstatraType) GetSr4() RegisterSubstatraFieldSr4EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatraFieldSr4Mask) != 0
}

// SetSr4 Subregion 4 in region n (write '1' to clear)
func (r *RegisterSubstatraType) SetSr4(value RegisterSubstatraFieldSr4EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatraFieldSr4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatraFieldSr4Mask)
	}
}

type RegisterSubstatraFieldSr5EnumType bool

const (
	// RegisterSubstatraFieldSr5EnumNoaccess No read access occurred in this subregion
	RegisterSubstatraFieldSr5EnumNoaccess RegisterSubstatraFieldSr5EnumType = false

	// RegisterSubstatraFieldSr5EnumAccess Read access(es) occurred in this subregion
	RegisterSubstatraFieldSr5EnumAccess RegisterSubstatraFieldSr5EnumType = true

	RegisterSubstatraFieldSr5Shift = 5
	RegisterSubstatraFieldSr5Mask  = 0x20
)

// GetSr5 Subregion 5 in region n (write '1' to clear)
func (r *RegisterSubstatraType) GetSr5() RegisterSubstatraFieldSr5EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatraFieldSr5Mask) != 0
}

// SetSr5 Subregion 5 in region n (write '1' to clear)
func (r *RegisterSubstatraType) SetSr5(value RegisterSubstatraFieldSr5EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatraFieldSr5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatraFieldSr5Mask)
	}
}

type RegisterSubstatraFieldSr6EnumType bool

const (
	// RegisterSubstatraFieldSr6EnumNoaccess No read access occurred in this subregion
	RegisterSubstatraFieldSr6EnumNoaccess RegisterSubstatraFieldSr6EnumType = false

	// RegisterSubstatraFieldSr6EnumAccess Read access(es) occurred in this subregion
	RegisterSubstatraFieldSr6EnumAccess RegisterSubstatraFieldSr6EnumType = true

	RegisterSubstatraFieldSr6Shift = 6
	RegisterSubstatraFieldSr6Mask  = 0x40
)

// GetSr6 Subregion 6 in region n (write '1' to clear)
func (r *RegisterSubstatraType) GetSr6() RegisterSubstatraFieldSr6EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatraFieldSr6Mask) != 0
}

// SetSr6 Subregion 6 in region n (write '1' to clear)
func (r *RegisterSubstatraType) SetSr6(value RegisterSubstatraFieldSr6EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatraFieldSr6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatraFieldSr6Mask)
	}
}

type RegisterSubstatraFieldSr7EnumType bool

const (
	// RegisterSubstatraFieldSr7EnumNoaccess No read access occurred in this subregion
	RegisterSubstatraFieldSr7EnumNoaccess RegisterSubstatraFieldSr7EnumType = false

	// RegisterSubstatraFieldSr7EnumAccess Read access(es) occurred in this subregion
	RegisterSubstatraFieldSr7EnumAccess RegisterSubstatraFieldSr7EnumType = true

	RegisterSubstatraFieldSr7Shift = 7
	RegisterSubstatraFieldSr7Mask  = 0x80
)

// GetSr7 Subregion 7 in region n (write '1' to clear)
func (r *RegisterSubstatraType) GetSr7() RegisterSubstatraFieldSr7EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatraFieldSr7Mask) != 0
}

// SetSr7 Subregion 7 in region n (write '1' to clear)
func (r *RegisterSubstatraType) SetSr7(value RegisterSubstatraFieldSr7EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatraFieldSr7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatraFieldSr7Mask)
	}
}

type RegisterSubstatraFieldSr8EnumType bool

const (
	// RegisterSubstatraFieldSr8EnumNoaccess No read access occurred in this subregion
	RegisterSubstatraFieldSr8EnumNoaccess RegisterSubstatraFieldSr8EnumType = false

	// RegisterSubstatraFieldSr8EnumAccess Read access(es) occurred in this subregion
	RegisterSubstatraFieldSr8EnumAccess RegisterSubstatraFieldSr8EnumType = true

	RegisterSubstatraFieldSr8Shift = 8
	RegisterSubstatraFieldSr8Mask  = 0x100
)

// GetSr8 Subregion 8 in region n (write '1' to clear)
func (r *RegisterSubstatraType) GetSr8() RegisterSubstatraFieldSr8EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatraFieldSr8Mask) != 0
}

// SetSr8 Subregion 8 in region n (write '1' to clear)
func (r *RegisterSubstatraType) SetSr8(value RegisterSubstatraFieldSr8EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatraFieldSr8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatraFieldSr8Mask)
	}
}

type RegisterSubstatraFieldSr9EnumType bool

const (
	// RegisterSubstatraFieldSr9EnumNoaccess No read access occurred in this subregion
	RegisterSubstatraFieldSr9EnumNoaccess RegisterSubstatraFieldSr9EnumType = false

	// RegisterSubstatraFieldSr9EnumAccess Read access(es) occurred in this subregion
	RegisterSubstatraFieldSr9EnumAccess RegisterSubstatraFieldSr9EnumType = true

	RegisterSubstatraFieldSr9Shift = 9
	RegisterSubstatraFieldSr9Mask  = 0x200
)

// GetSr9 Subregion 9 in region n (write '1' to clear)
func (r *RegisterSubstatraType) GetSr9() RegisterSubstatraFieldSr9EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatraFieldSr9Mask) != 0
}

// SetSr9 Subregion 9 in region n (write '1' to clear)
func (r *RegisterSubstatraType) SetSr9(value RegisterSubstatraFieldSr9EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatraFieldSr9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatraFieldSr9Mask)
	}
}

type RegisterSubstatraFieldSr10EnumType bool

const (
	// RegisterSubstatraFieldSr10EnumNoaccess No read access occurred in this subregion
	RegisterSubstatraFieldSr10EnumNoaccess RegisterSubstatraFieldSr10EnumType = false

	// RegisterSubstatraFieldSr10EnumAccess Read access(es) occurred in this subregion
	RegisterSubstatraFieldSr10EnumAccess RegisterSubstatraFieldSr10EnumType = true

	RegisterSubstatraFieldSr10Shift = 10
	RegisterSubstatraFieldSr10Mask  = 0x400
)

// GetSr10 Subregion 10 in region n (write '1' to clear)
func (r *RegisterSubstatraType) GetSr10() RegisterSubstatraFieldSr10EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatraFieldSr10Mask) != 0
}

// SetSr10 Subregion 10 in region n (write '1' to clear)
func (r *RegisterSubstatraType) SetSr10(value RegisterSubstatraFieldSr10EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatraFieldSr10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatraFieldSr10Mask)
	}
}

type RegisterSubstatraFieldSr11EnumType bool

const (
	// RegisterSubstatraFieldSr11EnumNoaccess No read access occurred in this subregion
	RegisterSubstatraFieldSr11EnumNoaccess RegisterSubstatraFieldSr11EnumType = false

	// RegisterSubstatraFieldSr11EnumAccess Read access(es) occurred in this subregion
	RegisterSubstatraFieldSr11EnumAccess RegisterSubstatraFieldSr11EnumType = true

	RegisterSubstatraFieldSr11Shift = 11
	RegisterSubstatraFieldSr11Mask  = 0x800
)

// GetSr11 Subregion 11 in region n (write '1' to clear)
func (r *RegisterSubstatraType) GetSr11() RegisterSubstatraFieldSr11EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatraFieldSr11Mask) != 0
}

// SetSr11 Subregion 11 in region n (write '1' to clear)
func (r *RegisterSubstatraType) SetSr11(value RegisterSubstatraFieldSr11EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatraFieldSr11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatraFieldSr11Mask)
	}
}

type RegisterSubstatraFieldSr12EnumType bool

const (
	// RegisterSubstatraFieldSr12EnumNoaccess No read access occurred in this subregion
	RegisterSubstatraFieldSr12EnumNoaccess RegisterSubstatraFieldSr12EnumType = false

	// RegisterSubstatraFieldSr12EnumAccess Read access(es) occurred in this subregion
	RegisterSubstatraFieldSr12EnumAccess RegisterSubstatraFieldSr12EnumType = true

	RegisterSubstatraFieldSr12Shift = 12
	RegisterSubstatraFieldSr12Mask  = 0x1000
)

// GetSr12 Subregion 12 in region n (write '1' to clear)
func (r *RegisterSubstatraType) GetSr12() RegisterSubstatraFieldSr12EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatraFieldSr12Mask) != 0
}

// SetSr12 Subregion 12 in region n (write '1' to clear)
func (r *RegisterSubstatraType) SetSr12(value RegisterSubstatraFieldSr12EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatraFieldSr12Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatraFieldSr12Mask)
	}
}

type RegisterSubstatraFieldSr13EnumType bool

const (
	// RegisterSubstatraFieldSr13EnumNoaccess No read access occurred in this subregion
	RegisterSubstatraFieldSr13EnumNoaccess RegisterSubstatraFieldSr13EnumType = false

	// RegisterSubstatraFieldSr13EnumAccess Read access(es) occurred in this subregion
	RegisterSubstatraFieldSr13EnumAccess RegisterSubstatraFieldSr13EnumType = true

	RegisterSubstatraFieldSr13Shift = 13
	RegisterSubstatraFieldSr13Mask  = 0x2000
)

// GetSr13 Subregion 13 in region n (write '1' to clear)
func (r *RegisterSubstatraType) GetSr13() RegisterSubstatraFieldSr13EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatraFieldSr13Mask) != 0
}

// SetSr13 Subregion 13 in region n (write '1' to clear)
func (r *RegisterSubstatraType) SetSr13(value RegisterSubstatraFieldSr13EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatraFieldSr13Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatraFieldSr13Mask)
	}
}

type RegisterSubstatraFieldSr14EnumType bool

const (
	// RegisterSubstatraFieldSr14EnumNoaccess No read access occurred in this subregion
	RegisterSubstatraFieldSr14EnumNoaccess RegisterSubstatraFieldSr14EnumType = false

	// RegisterSubstatraFieldSr14EnumAccess Read access(es) occurred in this subregion
	RegisterSubstatraFieldSr14EnumAccess RegisterSubstatraFieldSr14EnumType = true

	RegisterSubstatraFieldSr14Shift = 14
	RegisterSubstatraFieldSr14Mask  = 0x4000
)

// GetSr14 Subregion 14 in region n (write '1' to clear)
func (r *RegisterSubstatraType) GetSr14() RegisterSubstatraFieldSr14EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatraFieldSr14Mask) != 0
}

// SetSr14 Subregion 14 in region n (write '1' to clear)
func (r *RegisterSubstatraType) SetSr14(value RegisterSubstatraFieldSr14EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatraFieldSr14Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatraFieldSr14Mask)
	}
}

type RegisterSubstatraFieldSr15EnumType bool

const (
	// RegisterSubstatraFieldSr15EnumNoaccess No read access occurred in this subregion
	RegisterSubstatraFieldSr15EnumNoaccess RegisterSubstatraFieldSr15EnumType = false

	// RegisterSubstatraFieldSr15EnumAccess Read access(es) occurred in this subregion
	RegisterSubstatraFieldSr15EnumAccess RegisterSubstatraFieldSr15EnumType = true

	RegisterSubstatraFieldSr15Shift = 15
	RegisterSubstatraFieldSr15Mask  = 0x8000
)

// GetSr15 Subregion 15 in region n (write '1' to clear)
func (r *RegisterSubstatraType) GetSr15() RegisterSubstatraFieldSr15EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatraFieldSr15Mask) != 0
}

// SetSr15 Subregion 15 in region n (write '1' to clear)
func (r *RegisterSubstatraType) SetSr15(value RegisterSubstatraFieldSr15EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatraFieldSr15Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatraFieldSr15Mask)
	}
}

type RegisterSubstatraFieldSr16EnumType bool

const (
	// RegisterSubstatraFieldSr16EnumNoaccess No read access occurred in this subregion
	RegisterSubstatraFieldSr16EnumNoaccess RegisterSubstatraFieldSr16EnumType = false

	// RegisterSubstatraFieldSr16EnumAccess Read access(es) occurred in this subregion
	RegisterSubstatraFieldSr16EnumAccess RegisterSubstatraFieldSr16EnumType = true

	RegisterSubstatraFieldSr16Shift = 16
	RegisterSubstatraFieldSr16Mask  = 0x10000
)

// GetSr16 Subregion 16 in region n (write '1' to clear)
func (r *RegisterSubstatraType) GetSr16() RegisterSubstatraFieldSr16EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatraFieldSr16Mask) != 0
}

// SetSr16 Subregion 16 in region n (write '1' to clear)
func (r *RegisterSubstatraType) SetSr16(value RegisterSubstatraFieldSr16EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatraFieldSr16Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatraFieldSr16Mask)
	}
}

type RegisterSubstatraFieldSr17EnumType bool

const (
	// RegisterSubstatraFieldSr17EnumNoaccess No read access occurred in this subregion
	RegisterSubstatraFieldSr17EnumNoaccess RegisterSubstatraFieldSr17EnumType = false

	// RegisterSubstatraFieldSr17EnumAccess Read access(es) occurred in this subregion
	RegisterSubstatraFieldSr17EnumAccess RegisterSubstatraFieldSr17EnumType = true

	RegisterSubstatraFieldSr17Shift = 17
	RegisterSubstatraFieldSr17Mask  = 0x20000
)

// GetSr17 Subregion 17 in region n (write '1' to clear)
func (r *RegisterSubstatraType) GetSr17() RegisterSubstatraFieldSr17EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatraFieldSr17Mask) != 0
}

// SetSr17 Subregion 17 in region n (write '1' to clear)
func (r *RegisterSubstatraType) SetSr17(value RegisterSubstatraFieldSr17EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatraFieldSr17Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatraFieldSr17Mask)
	}
}

type RegisterSubstatraFieldSr18EnumType bool

const (
	// RegisterSubstatraFieldSr18EnumNoaccess No read access occurred in this subregion
	RegisterSubstatraFieldSr18EnumNoaccess RegisterSubstatraFieldSr18EnumType = false

	// RegisterSubstatraFieldSr18EnumAccess Read access(es) occurred in this subregion
	RegisterSubstatraFieldSr18EnumAccess RegisterSubstatraFieldSr18EnumType = true

	RegisterSubstatraFieldSr18Shift = 18
	RegisterSubstatraFieldSr18Mask  = 0x40000
)

// GetSr18 Subregion 18 in region n (write '1' to clear)
func (r *RegisterSubstatraType) GetSr18() RegisterSubstatraFieldSr18EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatraFieldSr18Mask) != 0
}

// SetSr18 Subregion 18 in region n (write '1' to clear)
func (r *RegisterSubstatraType) SetSr18(value RegisterSubstatraFieldSr18EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatraFieldSr18Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatraFieldSr18Mask)
	}
}

type RegisterSubstatraFieldSr19EnumType bool

const (
	// RegisterSubstatraFieldSr19EnumNoaccess No read access occurred in this subregion
	RegisterSubstatraFieldSr19EnumNoaccess RegisterSubstatraFieldSr19EnumType = false

	// RegisterSubstatraFieldSr19EnumAccess Read access(es) occurred in this subregion
	RegisterSubstatraFieldSr19EnumAccess RegisterSubstatraFieldSr19EnumType = true

	RegisterSubstatraFieldSr19Shift = 19
	RegisterSubstatraFieldSr19Mask  = 0x80000
)

// GetSr19 Subregion 19 in region n (write '1' to clear)
func (r *RegisterSubstatraType) GetSr19() RegisterSubstatraFieldSr19EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatraFieldSr19Mask) != 0
}

// SetSr19 Subregion 19 in region n (write '1' to clear)
func (r *RegisterSubstatraType) SetSr19(value RegisterSubstatraFieldSr19EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatraFieldSr19Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatraFieldSr19Mask)
	}
}

type RegisterSubstatraFieldSr20EnumType bool

const (
	// RegisterSubstatraFieldSr20EnumNoaccess No read access occurred in this subregion
	RegisterSubstatraFieldSr20EnumNoaccess RegisterSubstatraFieldSr20EnumType = false

	// RegisterSubstatraFieldSr20EnumAccess Read access(es) occurred in this subregion
	RegisterSubstatraFieldSr20EnumAccess RegisterSubstatraFieldSr20EnumType = true

	RegisterSubstatraFieldSr20Shift = 20
	RegisterSubstatraFieldSr20Mask  = 0x100000
)

// GetSr20 Subregion 20 in region n (write '1' to clear)
func (r *RegisterSubstatraType) GetSr20() RegisterSubstatraFieldSr20EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatraFieldSr20Mask) != 0
}

// SetSr20 Subregion 20 in region n (write '1' to clear)
func (r *RegisterSubstatraType) SetSr20(value RegisterSubstatraFieldSr20EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatraFieldSr20Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatraFieldSr20Mask)
	}
}

type RegisterSubstatraFieldSr21EnumType bool

const (
	// RegisterSubstatraFieldSr21EnumNoaccess No read access occurred in this subregion
	RegisterSubstatraFieldSr21EnumNoaccess RegisterSubstatraFieldSr21EnumType = false

	// RegisterSubstatraFieldSr21EnumAccess Read access(es) occurred in this subregion
	RegisterSubstatraFieldSr21EnumAccess RegisterSubstatraFieldSr21EnumType = true

	RegisterSubstatraFieldSr21Shift = 21
	RegisterSubstatraFieldSr21Mask  = 0x200000
)

// GetSr21 Subregion 21 in region n (write '1' to clear)
func (r *RegisterSubstatraType) GetSr21() RegisterSubstatraFieldSr21EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatraFieldSr21Mask) != 0
}

// SetSr21 Subregion 21 in region n (write '1' to clear)
func (r *RegisterSubstatraType) SetSr21(value RegisterSubstatraFieldSr21EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatraFieldSr21Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatraFieldSr21Mask)
	}
}

type RegisterSubstatraFieldSr22EnumType bool

const (
	// RegisterSubstatraFieldSr22EnumNoaccess No read access occurred in this subregion
	RegisterSubstatraFieldSr22EnumNoaccess RegisterSubstatraFieldSr22EnumType = false

	// RegisterSubstatraFieldSr22EnumAccess Read access(es) occurred in this subregion
	RegisterSubstatraFieldSr22EnumAccess RegisterSubstatraFieldSr22EnumType = true

	RegisterSubstatraFieldSr22Shift = 22
	RegisterSubstatraFieldSr22Mask  = 0x400000
)

// GetSr22 Subregion 22 in region n (write '1' to clear)
func (r *RegisterSubstatraType) GetSr22() RegisterSubstatraFieldSr22EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatraFieldSr22Mask) != 0
}

// SetSr22 Subregion 22 in region n (write '1' to clear)
func (r *RegisterSubstatraType) SetSr22(value RegisterSubstatraFieldSr22EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatraFieldSr22Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatraFieldSr22Mask)
	}
}

type RegisterSubstatraFieldSr23EnumType bool

const (
	// RegisterSubstatraFieldSr23EnumNoaccess No read access occurred in this subregion
	RegisterSubstatraFieldSr23EnumNoaccess RegisterSubstatraFieldSr23EnumType = false

	// RegisterSubstatraFieldSr23EnumAccess Read access(es) occurred in this subregion
	RegisterSubstatraFieldSr23EnumAccess RegisterSubstatraFieldSr23EnumType = true

	RegisterSubstatraFieldSr23Shift = 23
	RegisterSubstatraFieldSr23Mask  = 0x800000
)

// GetSr23 Subregion 23 in region n (write '1' to clear)
func (r *RegisterSubstatraType) GetSr23() RegisterSubstatraFieldSr23EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatraFieldSr23Mask) != 0
}

// SetSr23 Subregion 23 in region n (write '1' to clear)
func (r *RegisterSubstatraType) SetSr23(value RegisterSubstatraFieldSr23EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatraFieldSr23Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatraFieldSr23Mask)
	}
}

type RegisterSubstatraFieldSr24EnumType bool

const (
	// RegisterSubstatraFieldSr24EnumNoaccess No read access occurred in this subregion
	RegisterSubstatraFieldSr24EnumNoaccess RegisterSubstatraFieldSr24EnumType = false

	// RegisterSubstatraFieldSr24EnumAccess Read access(es) occurred in this subregion
	RegisterSubstatraFieldSr24EnumAccess RegisterSubstatraFieldSr24EnumType = true

	RegisterSubstatraFieldSr24Shift = 24
	RegisterSubstatraFieldSr24Mask  = 0x1000000
)

// GetSr24 Subregion 24 in region n (write '1' to clear)
func (r *RegisterSubstatraType) GetSr24() RegisterSubstatraFieldSr24EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatraFieldSr24Mask) != 0
}

// SetSr24 Subregion 24 in region n (write '1' to clear)
func (r *RegisterSubstatraType) SetSr24(value RegisterSubstatraFieldSr24EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatraFieldSr24Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatraFieldSr24Mask)
	}
}

type RegisterSubstatraFieldSr25EnumType bool

const (
	// RegisterSubstatraFieldSr25EnumNoaccess No read access occurred in this subregion
	RegisterSubstatraFieldSr25EnumNoaccess RegisterSubstatraFieldSr25EnumType = false

	// RegisterSubstatraFieldSr25EnumAccess Read access(es) occurred in this subregion
	RegisterSubstatraFieldSr25EnumAccess RegisterSubstatraFieldSr25EnumType = true

	RegisterSubstatraFieldSr25Shift = 25
	RegisterSubstatraFieldSr25Mask  = 0x2000000
)

// GetSr25 Subregion 25 in region n (write '1' to clear)
func (r *RegisterSubstatraType) GetSr25() RegisterSubstatraFieldSr25EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatraFieldSr25Mask) != 0
}

// SetSr25 Subregion 25 in region n (write '1' to clear)
func (r *RegisterSubstatraType) SetSr25(value RegisterSubstatraFieldSr25EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatraFieldSr25Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatraFieldSr25Mask)
	}
}

type RegisterSubstatraFieldSr26EnumType bool

const (
	// RegisterSubstatraFieldSr26EnumNoaccess No read access occurred in this subregion
	RegisterSubstatraFieldSr26EnumNoaccess RegisterSubstatraFieldSr26EnumType = false

	// RegisterSubstatraFieldSr26EnumAccess Read access(es) occurred in this subregion
	RegisterSubstatraFieldSr26EnumAccess RegisterSubstatraFieldSr26EnumType = true

	RegisterSubstatraFieldSr26Shift = 26
	RegisterSubstatraFieldSr26Mask  = 0x4000000
)

// GetSr26 Subregion 26 in region n (write '1' to clear)
func (r *RegisterSubstatraType) GetSr26() RegisterSubstatraFieldSr26EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatraFieldSr26Mask) != 0
}

// SetSr26 Subregion 26 in region n (write '1' to clear)
func (r *RegisterSubstatraType) SetSr26(value RegisterSubstatraFieldSr26EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatraFieldSr26Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatraFieldSr26Mask)
	}
}

type RegisterSubstatraFieldSr27EnumType bool

const (
	// RegisterSubstatraFieldSr27EnumNoaccess No read access occurred in this subregion
	RegisterSubstatraFieldSr27EnumNoaccess RegisterSubstatraFieldSr27EnumType = false

	// RegisterSubstatraFieldSr27EnumAccess Read access(es) occurred in this subregion
	RegisterSubstatraFieldSr27EnumAccess RegisterSubstatraFieldSr27EnumType = true

	RegisterSubstatraFieldSr27Shift = 27
	RegisterSubstatraFieldSr27Mask  = 0x8000000
)

// GetSr27 Subregion 27 in region n (write '1' to clear)
func (r *RegisterSubstatraType) GetSr27() RegisterSubstatraFieldSr27EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatraFieldSr27Mask) != 0
}

// SetSr27 Subregion 27 in region n (write '1' to clear)
func (r *RegisterSubstatraType) SetSr27(value RegisterSubstatraFieldSr27EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatraFieldSr27Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatraFieldSr27Mask)
	}
}

type RegisterSubstatraFieldSr28EnumType bool

const (
	// RegisterSubstatraFieldSr28EnumNoaccess No read access occurred in this subregion
	RegisterSubstatraFieldSr28EnumNoaccess RegisterSubstatraFieldSr28EnumType = false

	// RegisterSubstatraFieldSr28EnumAccess Read access(es) occurred in this subregion
	RegisterSubstatraFieldSr28EnumAccess RegisterSubstatraFieldSr28EnumType = true

	RegisterSubstatraFieldSr28Shift = 28
	RegisterSubstatraFieldSr28Mask  = 0x10000000
)

// GetSr28 Subregion 28 in region n (write '1' to clear)
func (r *RegisterSubstatraType) GetSr28() RegisterSubstatraFieldSr28EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatraFieldSr28Mask) != 0
}

// SetSr28 Subregion 28 in region n (write '1' to clear)
func (r *RegisterSubstatraType) SetSr28(value RegisterSubstatraFieldSr28EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatraFieldSr28Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatraFieldSr28Mask)
	}
}

type RegisterSubstatraFieldSr29EnumType bool

const (
	// RegisterSubstatraFieldSr29EnumNoaccess No read access occurred in this subregion
	RegisterSubstatraFieldSr29EnumNoaccess RegisterSubstatraFieldSr29EnumType = false

	// RegisterSubstatraFieldSr29EnumAccess Read access(es) occurred in this subregion
	RegisterSubstatraFieldSr29EnumAccess RegisterSubstatraFieldSr29EnumType = true

	RegisterSubstatraFieldSr29Shift = 29
	RegisterSubstatraFieldSr29Mask  = 0x20000000
)

// GetSr29 Subregion 29 in region n (write '1' to clear)
func (r *RegisterSubstatraType) GetSr29() RegisterSubstatraFieldSr29EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatraFieldSr29Mask) != 0
}

// SetSr29 Subregion 29 in region n (write '1' to clear)
func (r *RegisterSubstatraType) SetSr29(value RegisterSubstatraFieldSr29EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatraFieldSr29Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatraFieldSr29Mask)
	}
}

type RegisterSubstatraFieldSr30EnumType bool

const (
	// RegisterSubstatraFieldSr30EnumNoaccess No read access occurred in this subregion
	RegisterSubstatraFieldSr30EnumNoaccess RegisterSubstatraFieldSr30EnumType = false

	// RegisterSubstatraFieldSr30EnumAccess Read access(es) occurred in this subregion
	RegisterSubstatraFieldSr30EnumAccess RegisterSubstatraFieldSr30EnumType = true

	RegisterSubstatraFieldSr30Shift = 30
	RegisterSubstatraFieldSr30Mask  = 0x40000000
)

// GetSr30 Subregion 30 in region n (write '1' to clear)
func (r *RegisterSubstatraType) GetSr30() RegisterSubstatraFieldSr30EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatraFieldSr30Mask) != 0
}

// SetSr30 Subregion 30 in region n (write '1' to clear)
func (r *RegisterSubstatraType) SetSr30(value RegisterSubstatraFieldSr30EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatraFieldSr30Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatraFieldSr30Mask)
	}
}

type RegisterSubstatraFieldSr31EnumType bool

const (
	// RegisterSubstatraFieldSr31EnumNoaccess No read access occurred in this subregion
	RegisterSubstatraFieldSr31EnumNoaccess RegisterSubstatraFieldSr31EnumType = false

	// RegisterSubstatraFieldSr31EnumAccess Read access(es) occurred in this subregion
	RegisterSubstatraFieldSr31EnumAccess RegisterSubstatraFieldSr31EnumType = true

	RegisterSubstatraFieldSr31Shift = 31
	RegisterSubstatraFieldSr31Mask  = 0x80000000
)

// GetSr31 Subregion 31 in region n (write '1' to clear)
func (r *RegisterSubstatraType) GetSr31() RegisterSubstatraFieldSr31EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubstatraFieldSr31Mask) != 0
}

// SetSr31 Subregion 31 in region n (write '1' to clear)
func (r *RegisterSubstatraType) SetSr31(value RegisterSubstatraFieldSr31EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubstatraFieldSr31Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubstatraFieldSr31Mask)
	}
}

// RegisterRegionstartType Description cluster: Start address for region n
type RegisterRegionstartType uint32

func (r *RegisterRegionstartType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegionstartType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegionstartType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegionstartType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegionstartType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegionstartFieldStartShift = 0
	RegisterRegionstartFieldStartMask  = 0xffffffff
)

// GetStart Start address for region
func (r *RegisterRegionstartType) GetStart() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRegionstartFieldStartMask) >> RegisterRegionstartFieldStartShift)
}

// SetStart Start address for region
func (r *RegisterRegionstartType) SetStart(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegionstartFieldStartMask)|(uint32(value)<<RegisterRegionstartFieldStartShift))
}

// RegisterRegionendType Description cluster: End address of region n
type RegisterRegionendType uint32

func (r *RegisterRegionendType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegionendType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegionendType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegionendType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegionendType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegionendFieldEndShift = 0
	RegisterRegionendFieldEndMask  = 0xffffffff
)

// GetEnd End address of region.
func (r *RegisterRegionendType) GetEnd() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRegionendFieldEndMask) >> RegisterRegionendFieldEndShift)
}

// SetEnd End address of region.
func (r *RegisterRegionendType) SetEnd(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegionendFieldEndMask)|(uint32(value)<<RegisterRegionendFieldEndShift))
}

// RegisterPregionstartType Description cluster: Reserved for future use
type RegisterPregionstartType uint32

func (r *RegisterPregionstartType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPregionstartType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPregionstartType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPregionstartType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPregionstartType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPregionstartFieldStartShift = 0
	RegisterPregionstartFieldStartMask  = 0xffffffff
)

// GetStart Reserved for future use
func (r *RegisterPregionstartType) GetStart() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPregionstartFieldStartMask) >> RegisterPregionstartFieldStartShift)
}

// RegisterPregionendType Description cluster: Reserved for future use
type RegisterPregionendType uint32

func (r *RegisterPregionendType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPregionendType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPregionendType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPregionendType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPregionendType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPregionendFieldEndShift = 0
	RegisterPregionendFieldEndMask  = 0xffffffff
)

// GetEnd Reserved for future use
func (r *RegisterPregionendType) GetEnd() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPregionendFieldEndMask) >> RegisterPregionendFieldEndShift)
}

// RegisterSubsType Description cluster: Subregions of region n
type RegisterSubsType uint32

func (r *RegisterSubsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSubsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSubsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSubsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSubsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSubsFieldSr0EnumType bool

const (
	// RegisterSubsFieldSr0EnumExclude Exclude
	RegisterSubsFieldSr0EnumExclude RegisterSubsFieldSr0EnumType = false

	// RegisterSubsFieldSr0EnumInclude Include
	RegisterSubsFieldSr0EnumInclude RegisterSubsFieldSr0EnumType = true

	RegisterSubsFieldSr0Shift = 0
	RegisterSubsFieldSr0Mask  = 0x1
)

// GetSr0 Include or exclude subregion 0 in region
func (r *RegisterSubsType) GetSr0() RegisterSubsFieldSr0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubsFieldSr0Mask) != 0
}

// SetSr0 Include or exclude subregion 0 in region
func (r *RegisterSubsType) SetSr0(value RegisterSubsFieldSr0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubsFieldSr0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubsFieldSr0Mask)
	}
}

type RegisterSubsFieldSr1EnumType bool

const (
	// RegisterSubsFieldSr1EnumExclude Exclude
	RegisterSubsFieldSr1EnumExclude RegisterSubsFieldSr1EnumType = false

	// RegisterSubsFieldSr1EnumInclude Include
	RegisterSubsFieldSr1EnumInclude RegisterSubsFieldSr1EnumType = true

	RegisterSubsFieldSr1Shift = 1
	RegisterSubsFieldSr1Mask  = 0x2
)

// GetSr1 Include or exclude subregion 1 in region
func (r *RegisterSubsType) GetSr1() RegisterSubsFieldSr1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubsFieldSr1Mask) != 0
}

// SetSr1 Include or exclude subregion 1 in region
func (r *RegisterSubsType) SetSr1(value RegisterSubsFieldSr1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubsFieldSr1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubsFieldSr1Mask)
	}
}

type RegisterSubsFieldSr2EnumType bool

const (
	// RegisterSubsFieldSr2EnumExclude Exclude
	RegisterSubsFieldSr2EnumExclude RegisterSubsFieldSr2EnumType = false

	// RegisterSubsFieldSr2EnumInclude Include
	RegisterSubsFieldSr2EnumInclude RegisterSubsFieldSr2EnumType = true

	RegisterSubsFieldSr2Shift = 2
	RegisterSubsFieldSr2Mask  = 0x4
)

// GetSr2 Include or exclude subregion 2 in region
func (r *RegisterSubsType) GetSr2() RegisterSubsFieldSr2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubsFieldSr2Mask) != 0
}

// SetSr2 Include or exclude subregion 2 in region
func (r *RegisterSubsType) SetSr2(value RegisterSubsFieldSr2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubsFieldSr2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubsFieldSr2Mask)
	}
}

type RegisterSubsFieldSr3EnumType bool

const (
	// RegisterSubsFieldSr3EnumExclude Exclude
	RegisterSubsFieldSr3EnumExclude RegisterSubsFieldSr3EnumType = false

	// RegisterSubsFieldSr3EnumInclude Include
	RegisterSubsFieldSr3EnumInclude RegisterSubsFieldSr3EnumType = true

	RegisterSubsFieldSr3Shift = 3
	RegisterSubsFieldSr3Mask  = 0x8
)

// GetSr3 Include or exclude subregion 3 in region
func (r *RegisterSubsType) GetSr3() RegisterSubsFieldSr3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubsFieldSr3Mask) != 0
}

// SetSr3 Include or exclude subregion 3 in region
func (r *RegisterSubsType) SetSr3(value RegisterSubsFieldSr3EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubsFieldSr3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubsFieldSr3Mask)
	}
}

type RegisterSubsFieldSr4EnumType bool

const (
	// RegisterSubsFieldSr4EnumExclude Exclude
	RegisterSubsFieldSr4EnumExclude RegisterSubsFieldSr4EnumType = false

	// RegisterSubsFieldSr4EnumInclude Include
	RegisterSubsFieldSr4EnumInclude RegisterSubsFieldSr4EnumType = true

	RegisterSubsFieldSr4Shift = 4
	RegisterSubsFieldSr4Mask  = 0x10
)

// GetSr4 Include or exclude subregion 4 in region
func (r *RegisterSubsType) GetSr4() RegisterSubsFieldSr4EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubsFieldSr4Mask) != 0
}

// SetSr4 Include or exclude subregion 4 in region
func (r *RegisterSubsType) SetSr4(value RegisterSubsFieldSr4EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubsFieldSr4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubsFieldSr4Mask)
	}
}

type RegisterSubsFieldSr5EnumType bool

const (
	// RegisterSubsFieldSr5EnumExclude Exclude
	RegisterSubsFieldSr5EnumExclude RegisterSubsFieldSr5EnumType = false

	// RegisterSubsFieldSr5EnumInclude Include
	RegisterSubsFieldSr5EnumInclude RegisterSubsFieldSr5EnumType = true

	RegisterSubsFieldSr5Shift = 5
	RegisterSubsFieldSr5Mask  = 0x20
)

// GetSr5 Include or exclude subregion 5 in region
func (r *RegisterSubsType) GetSr5() RegisterSubsFieldSr5EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubsFieldSr5Mask) != 0
}

// SetSr5 Include or exclude subregion 5 in region
func (r *RegisterSubsType) SetSr5(value RegisterSubsFieldSr5EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubsFieldSr5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubsFieldSr5Mask)
	}
}

type RegisterSubsFieldSr6EnumType bool

const (
	// RegisterSubsFieldSr6EnumExclude Exclude
	RegisterSubsFieldSr6EnumExclude RegisterSubsFieldSr6EnumType = false

	// RegisterSubsFieldSr6EnumInclude Include
	RegisterSubsFieldSr6EnumInclude RegisterSubsFieldSr6EnumType = true

	RegisterSubsFieldSr6Shift = 6
	RegisterSubsFieldSr6Mask  = 0x40
)

// GetSr6 Include or exclude subregion 6 in region
func (r *RegisterSubsType) GetSr6() RegisterSubsFieldSr6EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubsFieldSr6Mask) != 0
}

// SetSr6 Include or exclude subregion 6 in region
func (r *RegisterSubsType) SetSr6(value RegisterSubsFieldSr6EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubsFieldSr6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubsFieldSr6Mask)
	}
}

type RegisterSubsFieldSr7EnumType bool

const (
	// RegisterSubsFieldSr7EnumExclude Exclude
	RegisterSubsFieldSr7EnumExclude RegisterSubsFieldSr7EnumType = false

	// RegisterSubsFieldSr7EnumInclude Include
	RegisterSubsFieldSr7EnumInclude RegisterSubsFieldSr7EnumType = true

	RegisterSubsFieldSr7Shift = 7
	RegisterSubsFieldSr7Mask  = 0x80
)

// GetSr7 Include or exclude subregion 7 in region
func (r *RegisterSubsType) GetSr7() RegisterSubsFieldSr7EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubsFieldSr7Mask) != 0
}

// SetSr7 Include or exclude subregion 7 in region
func (r *RegisterSubsType) SetSr7(value RegisterSubsFieldSr7EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubsFieldSr7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubsFieldSr7Mask)
	}
}

type RegisterSubsFieldSr8EnumType bool

const (
	// RegisterSubsFieldSr8EnumExclude Exclude
	RegisterSubsFieldSr8EnumExclude RegisterSubsFieldSr8EnumType = false

	// RegisterSubsFieldSr8EnumInclude Include
	RegisterSubsFieldSr8EnumInclude RegisterSubsFieldSr8EnumType = true

	RegisterSubsFieldSr8Shift = 8
	RegisterSubsFieldSr8Mask  = 0x100
)

// GetSr8 Include or exclude subregion 8 in region
func (r *RegisterSubsType) GetSr8() RegisterSubsFieldSr8EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubsFieldSr8Mask) != 0
}

// SetSr8 Include or exclude subregion 8 in region
func (r *RegisterSubsType) SetSr8(value RegisterSubsFieldSr8EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubsFieldSr8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubsFieldSr8Mask)
	}
}

type RegisterSubsFieldSr9EnumType bool

const (
	// RegisterSubsFieldSr9EnumExclude Exclude
	RegisterSubsFieldSr9EnumExclude RegisterSubsFieldSr9EnumType = false

	// RegisterSubsFieldSr9EnumInclude Include
	RegisterSubsFieldSr9EnumInclude RegisterSubsFieldSr9EnumType = true

	RegisterSubsFieldSr9Shift = 9
	RegisterSubsFieldSr9Mask  = 0x200
)

// GetSr9 Include or exclude subregion 9 in region
func (r *RegisterSubsType) GetSr9() RegisterSubsFieldSr9EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubsFieldSr9Mask) != 0
}

// SetSr9 Include or exclude subregion 9 in region
func (r *RegisterSubsType) SetSr9(value RegisterSubsFieldSr9EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubsFieldSr9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubsFieldSr9Mask)
	}
}

type RegisterSubsFieldSr10EnumType bool

const (
	// RegisterSubsFieldSr10EnumExclude Exclude
	RegisterSubsFieldSr10EnumExclude RegisterSubsFieldSr10EnumType = false

	// RegisterSubsFieldSr10EnumInclude Include
	RegisterSubsFieldSr10EnumInclude RegisterSubsFieldSr10EnumType = true

	RegisterSubsFieldSr10Shift = 10
	RegisterSubsFieldSr10Mask  = 0x400
)

// GetSr10 Include or exclude subregion 10 in region
func (r *RegisterSubsType) GetSr10() RegisterSubsFieldSr10EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubsFieldSr10Mask) != 0
}

// SetSr10 Include or exclude subregion 10 in region
func (r *RegisterSubsType) SetSr10(value RegisterSubsFieldSr10EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubsFieldSr10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubsFieldSr10Mask)
	}
}

type RegisterSubsFieldSr11EnumType bool

const (
	// RegisterSubsFieldSr11EnumExclude Exclude
	RegisterSubsFieldSr11EnumExclude RegisterSubsFieldSr11EnumType = false

	// RegisterSubsFieldSr11EnumInclude Include
	RegisterSubsFieldSr11EnumInclude RegisterSubsFieldSr11EnumType = true

	RegisterSubsFieldSr11Shift = 11
	RegisterSubsFieldSr11Mask  = 0x800
)

// GetSr11 Include or exclude subregion 11 in region
func (r *RegisterSubsType) GetSr11() RegisterSubsFieldSr11EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubsFieldSr11Mask) != 0
}

// SetSr11 Include or exclude subregion 11 in region
func (r *RegisterSubsType) SetSr11(value RegisterSubsFieldSr11EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubsFieldSr11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubsFieldSr11Mask)
	}
}

type RegisterSubsFieldSr12EnumType bool

const (
	// RegisterSubsFieldSr12EnumExclude Exclude
	RegisterSubsFieldSr12EnumExclude RegisterSubsFieldSr12EnumType = false

	// RegisterSubsFieldSr12EnumInclude Include
	RegisterSubsFieldSr12EnumInclude RegisterSubsFieldSr12EnumType = true

	RegisterSubsFieldSr12Shift = 12
	RegisterSubsFieldSr12Mask  = 0x1000
)

// GetSr12 Include or exclude subregion 12 in region
func (r *RegisterSubsType) GetSr12() RegisterSubsFieldSr12EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubsFieldSr12Mask) != 0
}

// SetSr12 Include or exclude subregion 12 in region
func (r *RegisterSubsType) SetSr12(value RegisterSubsFieldSr12EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubsFieldSr12Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubsFieldSr12Mask)
	}
}

type RegisterSubsFieldSr13EnumType bool

const (
	// RegisterSubsFieldSr13EnumExclude Exclude
	RegisterSubsFieldSr13EnumExclude RegisterSubsFieldSr13EnumType = false

	// RegisterSubsFieldSr13EnumInclude Include
	RegisterSubsFieldSr13EnumInclude RegisterSubsFieldSr13EnumType = true

	RegisterSubsFieldSr13Shift = 13
	RegisterSubsFieldSr13Mask  = 0x2000
)

// GetSr13 Include or exclude subregion 13 in region
func (r *RegisterSubsType) GetSr13() RegisterSubsFieldSr13EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubsFieldSr13Mask) != 0
}

// SetSr13 Include or exclude subregion 13 in region
func (r *RegisterSubsType) SetSr13(value RegisterSubsFieldSr13EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubsFieldSr13Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubsFieldSr13Mask)
	}
}

type RegisterSubsFieldSr14EnumType bool

const (
	// RegisterSubsFieldSr14EnumExclude Exclude
	RegisterSubsFieldSr14EnumExclude RegisterSubsFieldSr14EnumType = false

	// RegisterSubsFieldSr14EnumInclude Include
	RegisterSubsFieldSr14EnumInclude RegisterSubsFieldSr14EnumType = true

	RegisterSubsFieldSr14Shift = 14
	RegisterSubsFieldSr14Mask  = 0x4000
)

// GetSr14 Include or exclude subregion 14 in region
func (r *RegisterSubsType) GetSr14() RegisterSubsFieldSr14EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubsFieldSr14Mask) != 0
}

// SetSr14 Include or exclude subregion 14 in region
func (r *RegisterSubsType) SetSr14(value RegisterSubsFieldSr14EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubsFieldSr14Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubsFieldSr14Mask)
	}
}

type RegisterSubsFieldSr15EnumType bool

const (
	// RegisterSubsFieldSr15EnumExclude Exclude
	RegisterSubsFieldSr15EnumExclude RegisterSubsFieldSr15EnumType = false

	// RegisterSubsFieldSr15EnumInclude Include
	RegisterSubsFieldSr15EnumInclude RegisterSubsFieldSr15EnumType = true

	RegisterSubsFieldSr15Shift = 15
	RegisterSubsFieldSr15Mask  = 0x8000
)

// GetSr15 Include or exclude subregion 15 in region
func (r *RegisterSubsType) GetSr15() RegisterSubsFieldSr15EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubsFieldSr15Mask) != 0
}

// SetSr15 Include or exclude subregion 15 in region
func (r *RegisterSubsType) SetSr15(value RegisterSubsFieldSr15EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubsFieldSr15Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubsFieldSr15Mask)
	}
}

type RegisterSubsFieldSr16EnumType bool

const (
	// RegisterSubsFieldSr16EnumExclude Exclude
	RegisterSubsFieldSr16EnumExclude RegisterSubsFieldSr16EnumType = false

	// RegisterSubsFieldSr16EnumInclude Include
	RegisterSubsFieldSr16EnumInclude RegisterSubsFieldSr16EnumType = true

	RegisterSubsFieldSr16Shift = 16
	RegisterSubsFieldSr16Mask  = 0x10000
)

// GetSr16 Include or exclude subregion 16 in region
func (r *RegisterSubsType) GetSr16() RegisterSubsFieldSr16EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubsFieldSr16Mask) != 0
}

// SetSr16 Include or exclude subregion 16 in region
func (r *RegisterSubsType) SetSr16(value RegisterSubsFieldSr16EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubsFieldSr16Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubsFieldSr16Mask)
	}
}

type RegisterSubsFieldSr17EnumType bool

const (
	// RegisterSubsFieldSr17EnumExclude Exclude
	RegisterSubsFieldSr17EnumExclude RegisterSubsFieldSr17EnumType = false

	// RegisterSubsFieldSr17EnumInclude Include
	RegisterSubsFieldSr17EnumInclude RegisterSubsFieldSr17EnumType = true

	RegisterSubsFieldSr17Shift = 17
	RegisterSubsFieldSr17Mask  = 0x20000
)

// GetSr17 Include or exclude subregion 17 in region
func (r *RegisterSubsType) GetSr17() RegisterSubsFieldSr17EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubsFieldSr17Mask) != 0
}

// SetSr17 Include or exclude subregion 17 in region
func (r *RegisterSubsType) SetSr17(value RegisterSubsFieldSr17EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubsFieldSr17Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubsFieldSr17Mask)
	}
}

type RegisterSubsFieldSr18EnumType bool

const (
	// RegisterSubsFieldSr18EnumExclude Exclude
	RegisterSubsFieldSr18EnumExclude RegisterSubsFieldSr18EnumType = false

	// RegisterSubsFieldSr18EnumInclude Include
	RegisterSubsFieldSr18EnumInclude RegisterSubsFieldSr18EnumType = true

	RegisterSubsFieldSr18Shift = 18
	RegisterSubsFieldSr18Mask  = 0x40000
)

// GetSr18 Include or exclude subregion 18 in region
func (r *RegisterSubsType) GetSr18() RegisterSubsFieldSr18EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubsFieldSr18Mask) != 0
}

// SetSr18 Include or exclude subregion 18 in region
func (r *RegisterSubsType) SetSr18(value RegisterSubsFieldSr18EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubsFieldSr18Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubsFieldSr18Mask)
	}
}

type RegisterSubsFieldSr19EnumType bool

const (
	// RegisterSubsFieldSr19EnumExclude Exclude
	RegisterSubsFieldSr19EnumExclude RegisterSubsFieldSr19EnumType = false

	// RegisterSubsFieldSr19EnumInclude Include
	RegisterSubsFieldSr19EnumInclude RegisterSubsFieldSr19EnumType = true

	RegisterSubsFieldSr19Shift = 19
	RegisterSubsFieldSr19Mask  = 0x80000
)

// GetSr19 Include or exclude subregion 19 in region
func (r *RegisterSubsType) GetSr19() RegisterSubsFieldSr19EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubsFieldSr19Mask) != 0
}

// SetSr19 Include or exclude subregion 19 in region
func (r *RegisterSubsType) SetSr19(value RegisterSubsFieldSr19EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubsFieldSr19Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubsFieldSr19Mask)
	}
}

type RegisterSubsFieldSr20EnumType bool

const (
	// RegisterSubsFieldSr20EnumExclude Exclude
	RegisterSubsFieldSr20EnumExclude RegisterSubsFieldSr20EnumType = false

	// RegisterSubsFieldSr20EnumInclude Include
	RegisterSubsFieldSr20EnumInclude RegisterSubsFieldSr20EnumType = true

	RegisterSubsFieldSr20Shift = 20
	RegisterSubsFieldSr20Mask  = 0x100000
)

// GetSr20 Include or exclude subregion 20 in region
func (r *RegisterSubsType) GetSr20() RegisterSubsFieldSr20EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubsFieldSr20Mask) != 0
}

// SetSr20 Include or exclude subregion 20 in region
func (r *RegisterSubsType) SetSr20(value RegisterSubsFieldSr20EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubsFieldSr20Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubsFieldSr20Mask)
	}
}

type RegisterSubsFieldSr21EnumType bool

const (
	// RegisterSubsFieldSr21EnumExclude Exclude
	RegisterSubsFieldSr21EnumExclude RegisterSubsFieldSr21EnumType = false

	// RegisterSubsFieldSr21EnumInclude Include
	RegisterSubsFieldSr21EnumInclude RegisterSubsFieldSr21EnumType = true

	RegisterSubsFieldSr21Shift = 21
	RegisterSubsFieldSr21Mask  = 0x200000
)

// GetSr21 Include or exclude subregion 21 in region
func (r *RegisterSubsType) GetSr21() RegisterSubsFieldSr21EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubsFieldSr21Mask) != 0
}

// SetSr21 Include or exclude subregion 21 in region
func (r *RegisterSubsType) SetSr21(value RegisterSubsFieldSr21EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubsFieldSr21Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubsFieldSr21Mask)
	}
}

type RegisterSubsFieldSr22EnumType bool

const (
	// RegisterSubsFieldSr22EnumExclude Exclude
	RegisterSubsFieldSr22EnumExclude RegisterSubsFieldSr22EnumType = false

	// RegisterSubsFieldSr22EnumInclude Include
	RegisterSubsFieldSr22EnumInclude RegisterSubsFieldSr22EnumType = true

	RegisterSubsFieldSr22Shift = 22
	RegisterSubsFieldSr22Mask  = 0x400000
)

// GetSr22 Include or exclude subregion 22 in region
func (r *RegisterSubsType) GetSr22() RegisterSubsFieldSr22EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubsFieldSr22Mask) != 0
}

// SetSr22 Include or exclude subregion 22 in region
func (r *RegisterSubsType) SetSr22(value RegisterSubsFieldSr22EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubsFieldSr22Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubsFieldSr22Mask)
	}
}

type RegisterSubsFieldSr23EnumType bool

const (
	// RegisterSubsFieldSr23EnumExclude Exclude
	RegisterSubsFieldSr23EnumExclude RegisterSubsFieldSr23EnumType = false

	// RegisterSubsFieldSr23EnumInclude Include
	RegisterSubsFieldSr23EnumInclude RegisterSubsFieldSr23EnumType = true

	RegisterSubsFieldSr23Shift = 23
	RegisterSubsFieldSr23Mask  = 0x800000
)

// GetSr23 Include or exclude subregion 23 in region
func (r *RegisterSubsType) GetSr23() RegisterSubsFieldSr23EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubsFieldSr23Mask) != 0
}

// SetSr23 Include or exclude subregion 23 in region
func (r *RegisterSubsType) SetSr23(value RegisterSubsFieldSr23EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubsFieldSr23Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubsFieldSr23Mask)
	}
}

type RegisterSubsFieldSr24EnumType bool

const (
	// RegisterSubsFieldSr24EnumExclude Exclude
	RegisterSubsFieldSr24EnumExclude RegisterSubsFieldSr24EnumType = false

	// RegisterSubsFieldSr24EnumInclude Include
	RegisterSubsFieldSr24EnumInclude RegisterSubsFieldSr24EnumType = true

	RegisterSubsFieldSr24Shift = 24
	RegisterSubsFieldSr24Mask  = 0x1000000
)

// GetSr24 Include or exclude subregion 24 in region
func (r *RegisterSubsType) GetSr24() RegisterSubsFieldSr24EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubsFieldSr24Mask) != 0
}

// SetSr24 Include or exclude subregion 24 in region
func (r *RegisterSubsType) SetSr24(value RegisterSubsFieldSr24EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubsFieldSr24Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubsFieldSr24Mask)
	}
}

type RegisterSubsFieldSr25EnumType bool

const (
	// RegisterSubsFieldSr25EnumExclude Exclude
	RegisterSubsFieldSr25EnumExclude RegisterSubsFieldSr25EnumType = false

	// RegisterSubsFieldSr25EnumInclude Include
	RegisterSubsFieldSr25EnumInclude RegisterSubsFieldSr25EnumType = true

	RegisterSubsFieldSr25Shift = 25
	RegisterSubsFieldSr25Mask  = 0x2000000
)

// GetSr25 Include or exclude subregion 25 in region
func (r *RegisterSubsType) GetSr25() RegisterSubsFieldSr25EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubsFieldSr25Mask) != 0
}

// SetSr25 Include or exclude subregion 25 in region
func (r *RegisterSubsType) SetSr25(value RegisterSubsFieldSr25EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubsFieldSr25Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubsFieldSr25Mask)
	}
}

type RegisterSubsFieldSr26EnumType bool

const (
	// RegisterSubsFieldSr26EnumExclude Exclude
	RegisterSubsFieldSr26EnumExclude RegisterSubsFieldSr26EnumType = false

	// RegisterSubsFieldSr26EnumInclude Include
	RegisterSubsFieldSr26EnumInclude RegisterSubsFieldSr26EnumType = true

	RegisterSubsFieldSr26Shift = 26
	RegisterSubsFieldSr26Mask  = 0x4000000
)

// GetSr26 Include or exclude subregion 26 in region
func (r *RegisterSubsType) GetSr26() RegisterSubsFieldSr26EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubsFieldSr26Mask) != 0
}

// SetSr26 Include or exclude subregion 26 in region
func (r *RegisterSubsType) SetSr26(value RegisterSubsFieldSr26EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubsFieldSr26Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubsFieldSr26Mask)
	}
}

type RegisterSubsFieldSr27EnumType bool

const (
	// RegisterSubsFieldSr27EnumExclude Exclude
	RegisterSubsFieldSr27EnumExclude RegisterSubsFieldSr27EnumType = false

	// RegisterSubsFieldSr27EnumInclude Include
	RegisterSubsFieldSr27EnumInclude RegisterSubsFieldSr27EnumType = true

	RegisterSubsFieldSr27Shift = 27
	RegisterSubsFieldSr27Mask  = 0x8000000
)

// GetSr27 Include or exclude subregion 27 in region
func (r *RegisterSubsType) GetSr27() RegisterSubsFieldSr27EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubsFieldSr27Mask) != 0
}

// SetSr27 Include or exclude subregion 27 in region
func (r *RegisterSubsType) SetSr27(value RegisterSubsFieldSr27EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubsFieldSr27Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubsFieldSr27Mask)
	}
}

type RegisterSubsFieldSr28EnumType bool

const (
	// RegisterSubsFieldSr28EnumExclude Exclude
	RegisterSubsFieldSr28EnumExclude RegisterSubsFieldSr28EnumType = false

	// RegisterSubsFieldSr28EnumInclude Include
	RegisterSubsFieldSr28EnumInclude RegisterSubsFieldSr28EnumType = true

	RegisterSubsFieldSr28Shift = 28
	RegisterSubsFieldSr28Mask  = 0x10000000
)

// GetSr28 Include or exclude subregion 28 in region
func (r *RegisterSubsType) GetSr28() RegisterSubsFieldSr28EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubsFieldSr28Mask) != 0
}

// SetSr28 Include or exclude subregion 28 in region
func (r *RegisterSubsType) SetSr28(value RegisterSubsFieldSr28EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubsFieldSr28Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubsFieldSr28Mask)
	}
}

type RegisterSubsFieldSr29EnumType bool

const (
	// RegisterSubsFieldSr29EnumExclude Exclude
	RegisterSubsFieldSr29EnumExclude RegisterSubsFieldSr29EnumType = false

	// RegisterSubsFieldSr29EnumInclude Include
	RegisterSubsFieldSr29EnumInclude RegisterSubsFieldSr29EnumType = true

	RegisterSubsFieldSr29Shift = 29
	RegisterSubsFieldSr29Mask  = 0x20000000
)

// GetSr29 Include or exclude subregion 29 in region
func (r *RegisterSubsType) GetSr29() RegisterSubsFieldSr29EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubsFieldSr29Mask) != 0
}

// SetSr29 Include or exclude subregion 29 in region
func (r *RegisterSubsType) SetSr29(value RegisterSubsFieldSr29EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubsFieldSr29Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubsFieldSr29Mask)
	}
}

type RegisterSubsFieldSr30EnumType bool

const (
	// RegisterSubsFieldSr30EnumExclude Exclude
	RegisterSubsFieldSr30EnumExclude RegisterSubsFieldSr30EnumType = false

	// RegisterSubsFieldSr30EnumInclude Include
	RegisterSubsFieldSr30EnumInclude RegisterSubsFieldSr30EnumType = true

	RegisterSubsFieldSr30Shift = 30
	RegisterSubsFieldSr30Mask  = 0x40000000
)

// GetSr30 Include or exclude subregion 30 in region
func (r *RegisterSubsType) GetSr30() RegisterSubsFieldSr30EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubsFieldSr30Mask) != 0
}

// SetSr30 Include or exclude subregion 30 in region
func (r *RegisterSubsType) SetSr30(value RegisterSubsFieldSr30EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubsFieldSr30Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubsFieldSr30Mask)
	}
}

type RegisterSubsFieldSr31EnumType bool

const (
	// RegisterSubsFieldSr31EnumExclude Exclude
	RegisterSubsFieldSr31EnumExclude RegisterSubsFieldSr31EnumType = false

	// RegisterSubsFieldSr31EnumInclude Include
	RegisterSubsFieldSr31EnumInclude RegisterSubsFieldSr31EnumType = true

	RegisterSubsFieldSr31Shift = 31
	RegisterSubsFieldSr31Mask  = 0x80000000
)

// GetSr31 Include or exclude subregion 31 in region
func (r *RegisterSubsType) GetSr31() RegisterSubsFieldSr31EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSubsFieldSr31Mask) != 0
}

// SetSr31 Include or exclude subregion 31 in region
func (r *RegisterSubsType) SetSr31(value RegisterSubsFieldSr31EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSubsFieldSr31Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSubsFieldSr31Mask)
	}
}
