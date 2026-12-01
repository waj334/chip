//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && (atsamd21j18a || atsamd21e15a || atsamd21e15b || atsamd21e15bu || atsamd21e15cu || atsamd21e15l || atsamd21e16a || atsamd21e16b || atsamd21e16bu || atsamd21e16cu || atsamd21e16l || atsamd21e17a || atsamd21e17d || atsamd21e17du || atsamd21e17l || atsamd21e18a || atsamd21g15a || atsamd21g15b || atsamd21g15l || atsamd21g16a || atsamd21g16b || atsamd21g16l || atsamd21g17a || atsamd21g17au || atsamd21g17d || atsamd21g17l || atsamd21g18a || atsamd21g18au || atsamd21j15a || atsamd21j15b || atsamd21j16a || atsamd21j16b || atsamd21j17a || atsamd21j17d)

package sysctrl

import (
	"unsafe"
	"volatile"
)

var (
	Sysctrl = (*_sysctrl)(unsafe.Pointer(uintptr(0x40000800)))
)

type _sysctrl struct {
	Intenclr   RegisterIntenclrType
	Intenset   RegisterIntensetType
	Intflag    RegisterIntflagType
	Pclksr     RegisterPclksrType
	Xosc       RegisterXoscType
	_          [2]byte
	Xosc32k    RegisterXosc32kType
	_          [2]byte
	Osc32k     RegisterOsc32kType
	Osculp32k  RegisterOsculp32kType
	_          [3]byte
	Osc8m      RegisterOsc8mType
	Dfllctrl   RegisterDfllctrlType
	_          [2]byte
	Dfllval    RegisterDfllvalType
	Dfllmul    RegisterDfllmulType
	Dfllsync   RegisterDfllsyncType
	_          [3]byte
	Bod33      RegisterBod33Type
	_          [4]byte
	Vreg       RegisterVregType
	_          [2]byte
	Vref       RegisterVrefType
	Dpllctrla  RegisterDpllctrlaType
	_          [3]byte
	Dpllratio  RegisterDpllratioType
	Dpllctrlb  RegisterDpllctrlbType
	Dpllstatus RegisterDpllstatusType
}

// RegisterIntenclrType Interrupt Enable Clear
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

const (
	RegisterIntenclrFieldXoscrdyShift = 0
	RegisterIntenclrFieldXoscrdyMask  = 0x1
)

// GetXoscrdy XOSC Ready Interrupt Enable
func (r *RegisterIntenclrType) GetXoscrdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldXoscrdyMask) != 0
}

// SetXoscrdy XOSC Ready Interrupt Enable
func (r *RegisterIntenclrType) SetXoscrdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldXoscrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldXoscrdyMask)
	}
}

const (
	RegisterIntenclrFieldXosc32krdyShift = 1
	RegisterIntenclrFieldXosc32krdyMask  = 0x2
)

// GetXosc32krdy XOSC32K Ready Interrupt Enable
func (r *RegisterIntenclrType) GetXosc32krdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldXosc32krdyMask) != 0
}

// SetXosc32krdy XOSC32K Ready Interrupt Enable
func (r *RegisterIntenclrType) SetXosc32krdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldXosc32krdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldXosc32krdyMask)
	}
}

const (
	RegisterIntenclrFieldOsc32krdyShift = 2
	RegisterIntenclrFieldOsc32krdyMask  = 0x4
)

// GetOsc32krdy OSC32K Ready Interrupt Enable
func (r *RegisterIntenclrType) GetOsc32krdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldOsc32krdyMask) != 0
}

// SetOsc32krdy OSC32K Ready Interrupt Enable
func (r *RegisterIntenclrType) SetOsc32krdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldOsc32krdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldOsc32krdyMask)
	}
}

const (
	RegisterIntenclrFieldOsc8mrdyShift = 3
	RegisterIntenclrFieldOsc8mrdyMask  = 0x8
)

// GetOsc8mrdy OSC8M Ready Interrupt Enable
func (r *RegisterIntenclrType) GetOsc8mrdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldOsc8mrdyMask) != 0
}

// SetOsc8mrdy OSC8M Ready Interrupt Enable
func (r *RegisterIntenclrType) SetOsc8mrdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldOsc8mrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldOsc8mrdyMask)
	}
}

const (
	RegisterIntenclrFieldDfllrdyShift = 4
	RegisterIntenclrFieldDfllrdyMask  = 0x10
)

// GetDfllrdy DFLL Ready Interrupt Enable
func (r *RegisterIntenclrType) GetDfllrdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldDfllrdyMask) != 0
}

// SetDfllrdy DFLL Ready Interrupt Enable
func (r *RegisterIntenclrType) SetDfllrdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldDfllrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldDfllrdyMask)
	}
}

const (
	RegisterIntenclrFieldDflloobShift = 5
	RegisterIntenclrFieldDflloobMask  = 0x20
)

// GetDflloob DFLL Out Of Bounds Interrupt Enable
func (r *RegisterIntenclrType) GetDflloob() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldDflloobMask) != 0
}

// SetDflloob DFLL Out Of Bounds Interrupt Enable
func (r *RegisterIntenclrType) SetDflloob(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldDflloobMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldDflloobMask)
	}
}

const (
	RegisterIntenclrFieldDflllckfShift = 6
	RegisterIntenclrFieldDflllckfMask  = 0x40
)

// GetDflllckf DFLL Lock Fine Interrupt Enable
func (r *RegisterIntenclrType) GetDflllckf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldDflllckfMask) != 0
}

// SetDflllckf DFLL Lock Fine Interrupt Enable
func (r *RegisterIntenclrType) SetDflllckf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldDflllckfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldDflllckfMask)
	}
}

const (
	RegisterIntenclrFieldDflllckcShift = 7
	RegisterIntenclrFieldDflllckcMask  = 0x80
)

// GetDflllckc DFLL Lock Coarse Interrupt Enable
func (r *RegisterIntenclrType) GetDflllckc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldDflllckcMask) != 0
}

// SetDflllckc DFLL Lock Coarse Interrupt Enable
func (r *RegisterIntenclrType) SetDflllckc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldDflllckcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldDflllckcMask)
	}
}

const (
	RegisterIntenclrFieldDfllrcsShift = 8
	RegisterIntenclrFieldDfllrcsMask  = 0x100
)

// GetDfllrcs DFLL Reference Clock Stopped Interrupt Enable
func (r *RegisterIntenclrType) GetDfllrcs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldDfllrcsMask) != 0
}

// SetDfllrcs DFLL Reference Clock Stopped Interrupt Enable
func (r *RegisterIntenclrType) SetDfllrcs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldDfllrcsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldDfllrcsMask)
	}
}

const (
	RegisterIntenclrFieldBod33rdyShift = 9
	RegisterIntenclrFieldBod33rdyMask  = 0x200
)

// GetBod33rdy BOD33 Ready Interrupt Enable
func (r *RegisterIntenclrType) GetBod33rdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldBod33rdyMask) != 0
}

// SetBod33rdy BOD33 Ready Interrupt Enable
func (r *RegisterIntenclrType) SetBod33rdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldBod33rdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldBod33rdyMask)
	}
}

const (
	RegisterIntenclrFieldBod33detShift = 10
	RegisterIntenclrFieldBod33detMask  = 0x400
)

// GetBod33det BOD33 Detection Interrupt Enable
func (r *RegisterIntenclrType) GetBod33det() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldBod33detMask) != 0
}

// SetBod33det BOD33 Detection Interrupt Enable
func (r *RegisterIntenclrType) SetBod33det(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldBod33detMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldBod33detMask)
	}
}

const (
	RegisterIntenclrFieldB33srdyShift = 11
	RegisterIntenclrFieldB33srdyMask  = 0x800
)

// GetB33srdy BOD33 Synchronization Ready Interrupt Enable
func (r *RegisterIntenclrType) GetB33srdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldB33srdyMask) != 0
}

// SetB33srdy BOD33 Synchronization Ready Interrupt Enable
func (r *RegisterIntenclrType) SetB33srdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldB33srdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldB33srdyMask)
	}
}

const (
	RegisterIntenclrFieldDplllckrShift = 15
	RegisterIntenclrFieldDplllckrMask  = 0x8000
)

// GetDplllckr DPLL Lock Rise Interrupt Enable
func (r *RegisterIntenclrType) GetDplllckr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldDplllckrMask) != 0
}

// SetDplllckr DPLL Lock Rise Interrupt Enable
func (r *RegisterIntenclrType) SetDplllckr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldDplllckrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldDplllckrMask)
	}
}

const (
	RegisterIntenclrFieldDplllckfShift = 16
	RegisterIntenclrFieldDplllckfMask  = 0x10000
)

// GetDplllckf DPLL Lock Fall Interrupt Enable
func (r *RegisterIntenclrType) GetDplllckf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldDplllckfMask) != 0
}

// SetDplllckf DPLL Lock Fall Interrupt Enable
func (r *RegisterIntenclrType) SetDplllckf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldDplllckfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldDplllckfMask)
	}
}

const (
	RegisterIntenclrFieldDpllltoShift = 17
	RegisterIntenclrFieldDpllltoMask  = 0x20000
)

// GetDplllto DPLL Lock Timeout Interrupt Enable
func (r *RegisterIntenclrType) GetDplllto() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldDpllltoMask) != 0
}

// SetDplllto DPLL Lock Timeout Interrupt Enable
func (r *RegisterIntenclrType) SetDplllto(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldDpllltoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldDpllltoMask)
	}
}

// RegisterIntensetType Interrupt Enable Set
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

const (
	RegisterIntensetFieldXoscrdyShift = 0
	RegisterIntensetFieldXoscrdyMask  = 0x1
)

// GetXoscrdy XOSC Ready Interrupt Enable
func (r *RegisterIntensetType) GetXoscrdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldXoscrdyMask) != 0
}

// SetXoscrdy XOSC Ready Interrupt Enable
func (r *RegisterIntensetType) SetXoscrdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldXoscrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldXoscrdyMask)
	}
}

const (
	RegisterIntensetFieldXosc32krdyShift = 1
	RegisterIntensetFieldXosc32krdyMask  = 0x2
)

// GetXosc32krdy XOSC32K Ready Interrupt Enable
func (r *RegisterIntensetType) GetXosc32krdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldXosc32krdyMask) != 0
}

// SetXosc32krdy XOSC32K Ready Interrupt Enable
func (r *RegisterIntensetType) SetXosc32krdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldXosc32krdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldXosc32krdyMask)
	}
}

const (
	RegisterIntensetFieldOsc32krdyShift = 2
	RegisterIntensetFieldOsc32krdyMask  = 0x4
)

// GetOsc32krdy OSC32K Ready Interrupt Enable
func (r *RegisterIntensetType) GetOsc32krdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldOsc32krdyMask) != 0
}

// SetOsc32krdy OSC32K Ready Interrupt Enable
func (r *RegisterIntensetType) SetOsc32krdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldOsc32krdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldOsc32krdyMask)
	}
}

const (
	RegisterIntensetFieldOsc8mrdyShift = 3
	RegisterIntensetFieldOsc8mrdyMask  = 0x8
)

// GetOsc8mrdy OSC8M Ready Interrupt Enable
func (r *RegisterIntensetType) GetOsc8mrdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldOsc8mrdyMask) != 0
}

// SetOsc8mrdy OSC8M Ready Interrupt Enable
func (r *RegisterIntensetType) SetOsc8mrdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldOsc8mrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldOsc8mrdyMask)
	}
}

const (
	RegisterIntensetFieldDfllrdyShift = 4
	RegisterIntensetFieldDfllrdyMask  = 0x10
)

// GetDfllrdy DFLL Ready Interrupt Enable
func (r *RegisterIntensetType) GetDfllrdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldDfllrdyMask) != 0
}

// SetDfllrdy DFLL Ready Interrupt Enable
func (r *RegisterIntensetType) SetDfllrdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldDfllrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldDfllrdyMask)
	}
}

const (
	RegisterIntensetFieldDflloobShift = 5
	RegisterIntensetFieldDflloobMask  = 0x20
)

// GetDflloob DFLL Out Of Bounds Interrupt Enable
func (r *RegisterIntensetType) GetDflloob() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldDflloobMask) != 0
}

// SetDflloob DFLL Out Of Bounds Interrupt Enable
func (r *RegisterIntensetType) SetDflloob(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldDflloobMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldDflloobMask)
	}
}

const (
	RegisterIntensetFieldDflllckfShift = 6
	RegisterIntensetFieldDflllckfMask  = 0x40
)

// GetDflllckf DFLL Lock Fine Interrupt Enable
func (r *RegisterIntensetType) GetDflllckf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldDflllckfMask) != 0
}

// SetDflllckf DFLL Lock Fine Interrupt Enable
func (r *RegisterIntensetType) SetDflllckf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldDflllckfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldDflllckfMask)
	}
}

const (
	RegisterIntensetFieldDflllckcShift = 7
	RegisterIntensetFieldDflllckcMask  = 0x80
)

// GetDflllckc DFLL Lock Coarse Interrupt Enable
func (r *RegisterIntensetType) GetDflllckc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldDflllckcMask) != 0
}

// SetDflllckc DFLL Lock Coarse Interrupt Enable
func (r *RegisterIntensetType) SetDflllckc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldDflllckcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldDflllckcMask)
	}
}

const (
	RegisterIntensetFieldDfllrcsShift = 8
	RegisterIntensetFieldDfllrcsMask  = 0x100
)

// GetDfllrcs DFLL Reference Clock Stopped Interrupt Enable
func (r *RegisterIntensetType) GetDfllrcs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldDfllrcsMask) != 0
}

// SetDfllrcs DFLL Reference Clock Stopped Interrupt Enable
func (r *RegisterIntensetType) SetDfllrcs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldDfllrcsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldDfllrcsMask)
	}
}

const (
	RegisterIntensetFieldBod33rdyShift = 9
	RegisterIntensetFieldBod33rdyMask  = 0x200
)

// GetBod33rdy BOD33 Ready Interrupt Enable
func (r *RegisterIntensetType) GetBod33rdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldBod33rdyMask) != 0
}

// SetBod33rdy BOD33 Ready Interrupt Enable
func (r *RegisterIntensetType) SetBod33rdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldBod33rdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldBod33rdyMask)
	}
}

const (
	RegisterIntensetFieldBod33detShift = 10
	RegisterIntensetFieldBod33detMask  = 0x400
)

// GetBod33det BOD33 Detection Interrupt Enable
func (r *RegisterIntensetType) GetBod33det() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldBod33detMask) != 0
}

// SetBod33det BOD33 Detection Interrupt Enable
func (r *RegisterIntensetType) SetBod33det(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldBod33detMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldBod33detMask)
	}
}

const (
	RegisterIntensetFieldB33srdyShift = 11
	RegisterIntensetFieldB33srdyMask  = 0x800
)

// GetB33srdy BOD33 Synchronization Ready Interrupt Enable
func (r *RegisterIntensetType) GetB33srdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldB33srdyMask) != 0
}

// SetB33srdy BOD33 Synchronization Ready Interrupt Enable
func (r *RegisterIntensetType) SetB33srdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldB33srdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldB33srdyMask)
	}
}

const (
	RegisterIntensetFieldDplllckrShift = 15
	RegisterIntensetFieldDplllckrMask  = 0x8000
)

// GetDplllckr DPLL Lock Rise Interrupt Enable
func (r *RegisterIntensetType) GetDplllckr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldDplllckrMask) != 0
}

// SetDplllckr DPLL Lock Rise Interrupt Enable
func (r *RegisterIntensetType) SetDplllckr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldDplllckrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldDplllckrMask)
	}
}

const (
	RegisterIntensetFieldDplllckfShift = 16
	RegisterIntensetFieldDplllckfMask  = 0x10000
)

// GetDplllckf DPLL Lock Fall Interrupt Enable
func (r *RegisterIntensetType) GetDplllckf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldDplllckfMask) != 0
}

// SetDplllckf DPLL Lock Fall Interrupt Enable
func (r *RegisterIntensetType) SetDplllckf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldDplllckfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldDplllckfMask)
	}
}

const (
	RegisterIntensetFieldDpllltoShift = 17
	RegisterIntensetFieldDpllltoMask  = 0x20000
)

// GetDplllto DPLL Lock Timeout Interrupt Enable
func (r *RegisterIntensetType) GetDplllto() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldDpllltoMask) != 0
}

// SetDplllto DPLL Lock Timeout Interrupt Enable
func (r *RegisterIntensetType) SetDplllto(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldDpllltoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldDpllltoMask)
	}
}

// RegisterIntflagType Interrupt Flag Status and Clear
type RegisterIntflagType uint32

func (r *RegisterIntflagType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntflagType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntflagType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntflagType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntflagType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntflagFieldXoscrdyShift = 0
	RegisterIntflagFieldXoscrdyMask  = 0x1
)

// GetXoscrdy XOSC Ready
func (r *RegisterIntflagType) GetXoscrdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldXoscrdyMask) != 0
}

// SetXoscrdy XOSC Ready
func (r *RegisterIntflagType) SetXoscrdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldXoscrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldXoscrdyMask)
	}
}

const (
	RegisterIntflagFieldXosc32krdyShift = 1
	RegisterIntflagFieldXosc32krdyMask  = 0x2
)

// GetXosc32krdy XOSC32K Ready
func (r *RegisterIntflagType) GetXosc32krdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldXosc32krdyMask) != 0
}

// SetXosc32krdy XOSC32K Ready
func (r *RegisterIntflagType) SetXosc32krdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldXosc32krdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldXosc32krdyMask)
	}
}

const (
	RegisterIntflagFieldOsc32krdyShift = 2
	RegisterIntflagFieldOsc32krdyMask  = 0x4
)

// GetOsc32krdy OSC32K Ready
func (r *RegisterIntflagType) GetOsc32krdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldOsc32krdyMask) != 0
}

// SetOsc32krdy OSC32K Ready
func (r *RegisterIntflagType) SetOsc32krdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldOsc32krdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldOsc32krdyMask)
	}
}

const (
	RegisterIntflagFieldOsc8mrdyShift = 3
	RegisterIntflagFieldOsc8mrdyMask  = 0x8
)

// GetOsc8mrdy OSC8M Ready
func (r *RegisterIntflagType) GetOsc8mrdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldOsc8mrdyMask) != 0
}

// SetOsc8mrdy OSC8M Ready
func (r *RegisterIntflagType) SetOsc8mrdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldOsc8mrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldOsc8mrdyMask)
	}
}

const (
	RegisterIntflagFieldDfllrdyShift = 4
	RegisterIntflagFieldDfllrdyMask  = 0x10
)

// GetDfllrdy DFLL Ready
func (r *RegisterIntflagType) GetDfllrdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldDfllrdyMask) != 0
}

// SetDfllrdy DFLL Ready
func (r *RegisterIntflagType) SetDfllrdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldDfllrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldDfllrdyMask)
	}
}

const (
	RegisterIntflagFieldDflloobShift = 5
	RegisterIntflagFieldDflloobMask  = 0x20
)

// GetDflloob DFLL Out Of Bounds
func (r *RegisterIntflagType) GetDflloob() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldDflloobMask) != 0
}

// SetDflloob DFLL Out Of Bounds
func (r *RegisterIntflagType) SetDflloob(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldDflloobMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldDflloobMask)
	}
}

const (
	RegisterIntflagFieldDflllckfShift = 6
	RegisterIntflagFieldDflllckfMask  = 0x40
)

// GetDflllckf DFLL Lock Fine
func (r *RegisterIntflagType) GetDflllckf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldDflllckfMask) != 0
}

// SetDflllckf DFLL Lock Fine
func (r *RegisterIntflagType) SetDflllckf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldDflllckfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldDflllckfMask)
	}
}

const (
	RegisterIntflagFieldDflllckcShift = 7
	RegisterIntflagFieldDflllckcMask  = 0x80
)

// GetDflllckc DFLL Lock Coarse
func (r *RegisterIntflagType) GetDflllckc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldDflllckcMask) != 0
}

// SetDflllckc DFLL Lock Coarse
func (r *RegisterIntflagType) SetDflllckc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldDflllckcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldDflllckcMask)
	}
}

const (
	RegisterIntflagFieldDfllrcsShift = 8
	RegisterIntflagFieldDfllrcsMask  = 0x100
)

// GetDfllrcs DFLL Reference Clock Stopped
func (r *RegisterIntflagType) GetDfllrcs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldDfllrcsMask) != 0
}

// SetDfllrcs DFLL Reference Clock Stopped
func (r *RegisterIntflagType) SetDfllrcs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldDfllrcsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldDfllrcsMask)
	}
}

const (
	RegisterIntflagFieldBod33rdyShift = 9
	RegisterIntflagFieldBod33rdyMask  = 0x200
)

// GetBod33rdy BOD33 Ready
func (r *RegisterIntflagType) GetBod33rdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldBod33rdyMask) != 0
}

// SetBod33rdy BOD33 Ready
func (r *RegisterIntflagType) SetBod33rdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldBod33rdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldBod33rdyMask)
	}
}

const (
	RegisterIntflagFieldBod33detShift = 10
	RegisterIntflagFieldBod33detMask  = 0x400
)

// GetBod33det BOD33 Detection
func (r *RegisterIntflagType) GetBod33det() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldBod33detMask) != 0
}

// SetBod33det BOD33 Detection
func (r *RegisterIntflagType) SetBod33det(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldBod33detMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldBod33detMask)
	}
}

const (
	RegisterIntflagFieldB33srdyShift = 11
	RegisterIntflagFieldB33srdyMask  = 0x800
)

// GetB33srdy BOD33 Synchronization Ready
func (r *RegisterIntflagType) GetB33srdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldB33srdyMask) != 0
}

// SetB33srdy BOD33 Synchronization Ready
func (r *RegisterIntflagType) SetB33srdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldB33srdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldB33srdyMask)
	}
}

const (
	RegisterIntflagFieldDplllckrShift = 15
	RegisterIntflagFieldDplllckrMask  = 0x8000
)

// GetDplllckr DPLL Lock Rise
func (r *RegisterIntflagType) GetDplllckr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldDplllckrMask) != 0
}

// SetDplllckr DPLL Lock Rise
func (r *RegisterIntflagType) SetDplllckr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldDplllckrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldDplllckrMask)
	}
}

const (
	RegisterIntflagFieldDplllckfShift = 16
	RegisterIntflagFieldDplllckfMask  = 0x10000
)

// GetDplllckf DPLL Lock Fall
func (r *RegisterIntflagType) GetDplllckf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldDplllckfMask) != 0
}

// SetDplllckf DPLL Lock Fall
func (r *RegisterIntflagType) SetDplllckf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldDplllckfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldDplllckfMask)
	}
}

const (
	RegisterIntflagFieldDpllltoShift = 17
	RegisterIntflagFieldDpllltoMask  = 0x20000
)

// GetDplllto DPLL Lock Timeout
func (r *RegisterIntflagType) GetDplllto() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldDpllltoMask) != 0
}

// SetDplllto DPLL Lock Timeout
func (r *RegisterIntflagType) SetDplllto(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldDpllltoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldDpllltoMask)
	}
}

// RegisterPclksrType Power and Clocks Status
type RegisterPclksrType uint32

func (r *RegisterPclksrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPclksrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPclksrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPclksrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPclksrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPclksrFieldXoscrdyShift = 0
	RegisterPclksrFieldXoscrdyMask  = 0x1
)

// GetXoscrdy XOSC Ready
func (r *RegisterPclksrType) GetXoscrdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPclksrFieldXoscrdyMask) != 0
}

const (
	RegisterPclksrFieldXosc32krdyShift = 1
	RegisterPclksrFieldXosc32krdyMask  = 0x2
)

// GetXosc32krdy XOSC32K Ready
func (r *RegisterPclksrType) GetXosc32krdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPclksrFieldXosc32krdyMask) != 0
}

const (
	RegisterPclksrFieldOsc32krdyShift = 2
	RegisterPclksrFieldOsc32krdyMask  = 0x4
)

// GetOsc32krdy OSC32K Ready
func (r *RegisterPclksrType) GetOsc32krdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPclksrFieldOsc32krdyMask) != 0
}

const (
	RegisterPclksrFieldOsc8mrdyShift = 3
	RegisterPclksrFieldOsc8mrdyMask  = 0x8
)

// GetOsc8mrdy OSC8M Ready
func (r *RegisterPclksrType) GetOsc8mrdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPclksrFieldOsc8mrdyMask) != 0
}

const (
	RegisterPclksrFieldDfllrdyShift = 4
	RegisterPclksrFieldDfllrdyMask  = 0x10
)

// GetDfllrdy DFLL Ready
func (r *RegisterPclksrType) GetDfllrdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPclksrFieldDfllrdyMask) != 0
}

const (
	RegisterPclksrFieldDflloobShift = 5
	RegisterPclksrFieldDflloobMask  = 0x20
)

// GetDflloob DFLL Out Of Bounds
func (r *RegisterPclksrType) GetDflloob() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPclksrFieldDflloobMask) != 0
}

const (
	RegisterPclksrFieldDflllckfShift = 6
	RegisterPclksrFieldDflllckfMask  = 0x40
)

// GetDflllckf DFLL Lock Fine
func (r *RegisterPclksrType) GetDflllckf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPclksrFieldDflllckfMask) != 0
}

const (
	RegisterPclksrFieldDflllckcShift = 7
	RegisterPclksrFieldDflllckcMask  = 0x80
)

// GetDflllckc DFLL Lock Coarse
func (r *RegisterPclksrType) GetDflllckc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPclksrFieldDflllckcMask) != 0
}

const (
	RegisterPclksrFieldDfllrcsShift = 8
	RegisterPclksrFieldDfllrcsMask  = 0x100
)

// GetDfllrcs DFLL Reference Clock Stopped
func (r *RegisterPclksrType) GetDfllrcs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPclksrFieldDfllrcsMask) != 0
}

const (
	RegisterPclksrFieldBod33rdyShift = 9
	RegisterPclksrFieldBod33rdyMask  = 0x200
)

// GetBod33rdy BOD33 Ready
func (r *RegisterPclksrType) GetBod33rdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPclksrFieldBod33rdyMask) != 0
}

const (
	RegisterPclksrFieldBod33detShift = 10
	RegisterPclksrFieldBod33detMask  = 0x400
)

// GetBod33det BOD33 Detection
func (r *RegisterPclksrType) GetBod33det() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPclksrFieldBod33detMask) != 0
}

const (
	RegisterPclksrFieldB33srdyShift = 11
	RegisterPclksrFieldB33srdyMask  = 0x800
)

// GetB33srdy BOD33 Synchronization Ready
func (r *RegisterPclksrType) GetB33srdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPclksrFieldB33srdyMask) != 0
}

const (
	RegisterPclksrFieldDplllckrShift = 15
	RegisterPclksrFieldDplllckrMask  = 0x8000
)

// GetDplllckr DPLL Lock Rise
func (r *RegisterPclksrType) GetDplllckr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPclksrFieldDplllckrMask) != 0
}

const (
	RegisterPclksrFieldDplllckfShift = 16
	RegisterPclksrFieldDplllckfMask  = 0x10000
)

// GetDplllckf DPLL Lock Fall
func (r *RegisterPclksrType) GetDplllckf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPclksrFieldDplllckfMask) != 0
}

const (
	RegisterPclksrFieldDpllltoShift = 17
	RegisterPclksrFieldDpllltoMask  = 0x20000
)

// GetDplllto DPLL Lock Timeout
func (r *RegisterPclksrType) GetDplllto() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPclksrFieldDpllltoMask) != 0
}

// RegisterXoscType External Multipurpose Crystal Oscillator (XOSC) Control
type RegisterXoscType uint16

func (r *RegisterXoscType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterXoscType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterXoscType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterXoscType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterXoscType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterXoscFieldEnableShift = 1
	RegisterXoscFieldEnableMask  = 0x2
)

// GetEnable Oscillator Enable
func (r *RegisterXoscType) GetEnable() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterXoscFieldEnableMask) != 0
}

// SetEnable Oscillator Enable
func (r *RegisterXoscType) SetEnable(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterXoscFieldEnableMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterXoscFieldEnableMask)
	}
}

const (
	RegisterXoscFieldXtalenShift = 2
	RegisterXoscFieldXtalenMask  = 0x4
)

// GetXtalen Crystal Oscillator Enable
func (r *RegisterXoscType) GetXtalen() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterXoscFieldXtalenMask) != 0
}

// SetXtalen Crystal Oscillator Enable
func (r *RegisterXoscType) SetXtalen(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterXoscFieldXtalenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterXoscFieldXtalenMask)
	}
}

const (
	RegisterXoscFieldRunstdbyShift = 6
	RegisterXoscFieldRunstdbyMask  = 0x40
)

// GetRunstdby Run in Standby
func (r *RegisterXoscType) GetRunstdby() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterXoscFieldRunstdbyMask) != 0
}

// SetRunstdby Run in Standby
func (r *RegisterXoscType) SetRunstdby(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterXoscFieldRunstdbyMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterXoscFieldRunstdbyMask)
	}
}

const (
	RegisterXoscFieldOndemandShift = 7
	RegisterXoscFieldOndemandMask  = 0x80
)

// GetOndemand On Demand Control
func (r *RegisterXoscType) GetOndemand() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterXoscFieldOndemandMask) != 0
}

// SetOndemand On Demand Control
func (r *RegisterXoscType) SetOndemand(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterXoscFieldOndemandMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterXoscFieldOndemandMask)
	}
}

type RegisterXoscFieldGainEnumType uint8

const (
	// RegisterXoscFieldGainEnumV_0 2MHz
	RegisterXoscFieldGainEnumV_0 RegisterXoscFieldGainEnumType = 0x0

	// RegisterXoscFieldGainEnumV_1 4MHz
	RegisterXoscFieldGainEnumV_1 RegisterXoscFieldGainEnumType = 0x1

	// RegisterXoscFieldGainEnumV_2 8MHz
	RegisterXoscFieldGainEnumV_2 RegisterXoscFieldGainEnumType = 0x2

	// RegisterXoscFieldGainEnumV_3 16MHz
	RegisterXoscFieldGainEnumV_3 RegisterXoscFieldGainEnumType = 0x3

	// RegisterXoscFieldGainEnumV_4 30MHz
	RegisterXoscFieldGainEnumV_4 RegisterXoscFieldGainEnumType = 0x4

	RegisterXoscFieldGainShift = 8
	RegisterXoscFieldGainMask  = 0x700
)

// GetGain Oscillator Gain
func (r *RegisterXoscType) GetGain() RegisterXoscFieldGainEnumType {
	return RegisterXoscFieldGainEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterXoscFieldGainMask) >> RegisterXoscFieldGainShift)
}

// SetGain Oscillator Gain
func (r *RegisterXoscType) SetGain(value RegisterXoscFieldGainEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterXoscFieldGainMask)|(uint16(value)<<RegisterXoscFieldGainShift))
}

const (
	RegisterXoscFieldAmpgcShift = 11
	RegisterXoscFieldAmpgcMask  = 0x800
)

// GetAmpgc Automatic Amplitude Gain Control
func (r *RegisterXoscType) GetAmpgc() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterXoscFieldAmpgcMask) != 0
}

// SetAmpgc Automatic Amplitude Gain Control
func (r *RegisterXoscType) SetAmpgc(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterXoscFieldAmpgcMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterXoscFieldAmpgcMask)
	}
}

type RegisterXoscFieldStartupEnumType uint8

const (
	// RegisterXoscFieldStartupEnumCycle1 31 us
	RegisterXoscFieldStartupEnumCycle1 RegisterXoscFieldStartupEnumType = 0x0

	// RegisterXoscFieldStartupEnumCycle2 61 us
	RegisterXoscFieldStartupEnumCycle2 RegisterXoscFieldStartupEnumType = 0x1

	// RegisterXoscFieldStartupEnumCycle4 122 us
	RegisterXoscFieldStartupEnumCycle4 RegisterXoscFieldStartupEnumType = 0x2

	// RegisterXoscFieldStartupEnumCycle8 244 us
	RegisterXoscFieldStartupEnumCycle8 RegisterXoscFieldStartupEnumType = 0x3

	// RegisterXoscFieldStartupEnumCycle16 488 us
	RegisterXoscFieldStartupEnumCycle16 RegisterXoscFieldStartupEnumType = 0x4

	// RegisterXoscFieldStartupEnumCycle32 977 us
	RegisterXoscFieldStartupEnumCycle32 RegisterXoscFieldStartupEnumType = 0x5

	// RegisterXoscFieldStartupEnumCycle64 1953 us
	RegisterXoscFieldStartupEnumCycle64 RegisterXoscFieldStartupEnumType = 0x6

	// RegisterXoscFieldStartupEnumCycle128 3906 us
	RegisterXoscFieldStartupEnumCycle128 RegisterXoscFieldStartupEnumType = 0x7

	// RegisterXoscFieldStartupEnumCycle256 7813 us
	RegisterXoscFieldStartupEnumCycle256 RegisterXoscFieldStartupEnumType = 0x8

	// RegisterXoscFieldStartupEnumCycle512 15625 us
	RegisterXoscFieldStartupEnumCycle512 RegisterXoscFieldStartupEnumType = 0x9

	// RegisterXoscFieldStartupEnumCycle1024 31250 us
	RegisterXoscFieldStartupEnumCycle1024 RegisterXoscFieldStartupEnumType = 0xa

	// RegisterXoscFieldStartupEnumCycle2048 62500 us
	RegisterXoscFieldStartupEnumCycle2048 RegisterXoscFieldStartupEnumType = 0xb

	// RegisterXoscFieldStartupEnumCycle4096 125000 us
	RegisterXoscFieldStartupEnumCycle4096 RegisterXoscFieldStartupEnumType = 0xc

	// RegisterXoscFieldStartupEnumCycle8192 250000 us
	RegisterXoscFieldStartupEnumCycle8192 RegisterXoscFieldStartupEnumType = 0xd

	// RegisterXoscFieldStartupEnumCycle16384 500000 us
	RegisterXoscFieldStartupEnumCycle16384 RegisterXoscFieldStartupEnumType = 0xe

	// RegisterXoscFieldStartupEnumCycle32768 1000000 us
	RegisterXoscFieldStartupEnumCycle32768 RegisterXoscFieldStartupEnumType = 0xf

	RegisterXoscFieldStartupShift = 12
	RegisterXoscFieldStartupMask  = 0xf000
)

// GetStartup Start-Up Time
func (r *RegisterXoscType) GetStartup() RegisterXoscFieldStartupEnumType {
	return RegisterXoscFieldStartupEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterXoscFieldStartupMask) >> RegisterXoscFieldStartupShift)
}

// SetStartup Start-Up Time
func (r *RegisterXoscType) SetStartup(value RegisterXoscFieldStartupEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterXoscFieldStartupMask)|(uint16(value)<<RegisterXoscFieldStartupShift))
}

// RegisterXosc32kType 32kHz External Crystal Oscillator (XOSC32K) Control
type RegisterXosc32kType uint16

func (r *RegisterXosc32kType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterXosc32kType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterXosc32kType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterXosc32kType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterXosc32kType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterXosc32kFieldEnableShift = 1
	RegisterXosc32kFieldEnableMask  = 0x2
)

// GetEnable Oscillator Enable
func (r *RegisterXosc32kType) GetEnable() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterXosc32kFieldEnableMask) != 0
}

// SetEnable Oscillator Enable
func (r *RegisterXosc32kType) SetEnable(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterXosc32kFieldEnableMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterXosc32kFieldEnableMask)
	}
}

const (
	RegisterXosc32kFieldXtalenShift = 2
	RegisterXosc32kFieldXtalenMask  = 0x4
)

// GetXtalen Crystal Oscillator Enable
func (r *RegisterXosc32kType) GetXtalen() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterXosc32kFieldXtalenMask) != 0
}

// SetXtalen Crystal Oscillator Enable
func (r *RegisterXosc32kType) SetXtalen(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterXosc32kFieldXtalenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterXosc32kFieldXtalenMask)
	}
}

const (
	RegisterXosc32kFieldEn32kShift = 3
	RegisterXosc32kFieldEn32kMask  = 0x8
)

// GetEn32k 32kHz Output Enable
func (r *RegisterXosc32kType) GetEn32k() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterXosc32kFieldEn32kMask) != 0
}

// SetEn32k 32kHz Output Enable
func (r *RegisterXosc32kType) SetEn32k(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterXosc32kFieldEn32kMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterXosc32kFieldEn32kMask)
	}
}

const (
	RegisterXosc32kFieldEn1kShift = 4
	RegisterXosc32kFieldEn1kMask  = 0x10
)

// GetEn1k 1kHz Output Enable
func (r *RegisterXosc32kType) GetEn1k() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterXosc32kFieldEn1kMask) != 0
}

// SetEn1k 1kHz Output Enable
func (r *RegisterXosc32kType) SetEn1k(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterXosc32kFieldEn1kMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterXosc32kFieldEn1kMask)
	}
}

const (
	RegisterXosc32kFieldAampenShift = 5
	RegisterXosc32kFieldAampenMask  = 0x20
)

// GetAampen Automatic Amplitude Control Enable
func (r *RegisterXosc32kType) GetAampen() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterXosc32kFieldAampenMask) != 0
}

// SetAampen Automatic Amplitude Control Enable
func (r *RegisterXosc32kType) SetAampen(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterXosc32kFieldAampenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterXosc32kFieldAampenMask)
	}
}

const (
	RegisterXosc32kFieldRunstdbyShift = 6
	RegisterXosc32kFieldRunstdbyMask  = 0x40
)

// GetRunstdby Run in Standby
func (r *RegisterXosc32kType) GetRunstdby() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterXosc32kFieldRunstdbyMask) != 0
}

// SetRunstdby Run in Standby
func (r *RegisterXosc32kType) SetRunstdby(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterXosc32kFieldRunstdbyMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterXosc32kFieldRunstdbyMask)
	}
}

const (
	RegisterXosc32kFieldOndemandShift = 7
	RegisterXosc32kFieldOndemandMask  = 0x80
)

// GetOndemand On Demand Control
func (r *RegisterXosc32kType) GetOndemand() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterXosc32kFieldOndemandMask) != 0
}

// SetOndemand On Demand Control
func (r *RegisterXosc32kType) SetOndemand(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterXosc32kFieldOndemandMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterXosc32kFieldOndemandMask)
	}
}

type RegisterXosc32kFieldStartupEnumType uint8

const (
	// RegisterXosc32kFieldStartupEnumCycle1 0.122 ms
	RegisterXosc32kFieldStartupEnumCycle1 RegisterXosc32kFieldStartupEnumType = 0x0

	// RegisterXosc32kFieldStartupEnumCycle32 1.068 ms
	RegisterXosc32kFieldStartupEnumCycle32 RegisterXosc32kFieldStartupEnumType = 0x1

	// RegisterXosc32kFieldStartupEnumCycle2048 62.592 ms
	RegisterXosc32kFieldStartupEnumCycle2048 RegisterXosc32kFieldStartupEnumType = 0x2

	// RegisterXosc32kFieldStartupEnumCycle4096 125.092 ms
	RegisterXosc32kFieldStartupEnumCycle4096 RegisterXosc32kFieldStartupEnumType = 0x3

	// RegisterXosc32kFieldStartupEnumCycle16384 500.092 ms
	RegisterXosc32kFieldStartupEnumCycle16384 RegisterXosc32kFieldStartupEnumType = 0x4

	// RegisterXosc32kFieldStartupEnumCycle32768 1000.092 ms
	RegisterXosc32kFieldStartupEnumCycle32768 RegisterXosc32kFieldStartupEnumType = 0x5

	// RegisterXosc32kFieldStartupEnumCycle65536 2000.092 ms
	RegisterXosc32kFieldStartupEnumCycle65536 RegisterXosc32kFieldStartupEnumType = 0x6

	// RegisterXosc32kFieldStartupEnumCycle131072 4000.092 ms
	RegisterXosc32kFieldStartupEnumCycle131072 RegisterXosc32kFieldStartupEnumType = 0x7

	RegisterXosc32kFieldStartupShift = 8
	RegisterXosc32kFieldStartupMask  = 0x700
)

// GetStartup Oscillator Start-Up Time
func (r *RegisterXosc32kType) GetStartup() RegisterXosc32kFieldStartupEnumType {
	return RegisterXosc32kFieldStartupEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterXosc32kFieldStartupMask) >> RegisterXosc32kFieldStartupShift)
}

// SetStartup Oscillator Start-Up Time
func (r *RegisterXosc32kType) SetStartup(value RegisterXosc32kFieldStartupEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterXosc32kFieldStartupMask)|(uint16(value)<<RegisterXosc32kFieldStartupShift))
}

const (
	RegisterXosc32kFieldWrtlockShift = 12
	RegisterXosc32kFieldWrtlockMask  = 0x1000
)

// GetWrtlock Write Lock
func (r *RegisterXosc32kType) GetWrtlock() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterXosc32kFieldWrtlockMask) != 0
}

// SetWrtlock Write Lock
func (r *RegisterXosc32kType) SetWrtlock(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterXosc32kFieldWrtlockMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterXosc32kFieldWrtlockMask)
	}
}

// RegisterOsc32kType 32kHz Internal Oscillator (OSC32K) Control
type RegisterOsc32kType uint32

func (r *RegisterOsc32kType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOsc32kType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOsc32kType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOsc32kType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOsc32kType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOsc32kFieldEnableShift = 1
	RegisterOsc32kFieldEnableMask  = 0x2
)

// GetEnable Oscillator Enable
func (r *RegisterOsc32kType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOsc32kFieldEnableMask) != 0
}

// SetEnable Oscillator Enable
func (r *RegisterOsc32kType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOsc32kFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOsc32kFieldEnableMask)
	}
}

const (
	RegisterOsc32kFieldEn32kShift = 2
	RegisterOsc32kFieldEn32kMask  = 0x4
)

// GetEn32k 32kHz Output Enable
func (r *RegisterOsc32kType) GetEn32k() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOsc32kFieldEn32kMask) != 0
}

// SetEn32k 32kHz Output Enable
func (r *RegisterOsc32kType) SetEn32k(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOsc32kFieldEn32kMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOsc32kFieldEn32kMask)
	}
}

const (
	RegisterOsc32kFieldEn1kShift = 3
	RegisterOsc32kFieldEn1kMask  = 0x8
)

// GetEn1k 1kHz Output Enable
func (r *RegisterOsc32kType) GetEn1k() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOsc32kFieldEn1kMask) != 0
}

// SetEn1k 1kHz Output Enable
func (r *RegisterOsc32kType) SetEn1k(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOsc32kFieldEn1kMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOsc32kFieldEn1kMask)
	}
}

const (
	RegisterOsc32kFieldRunstdbyShift = 6
	RegisterOsc32kFieldRunstdbyMask  = 0x40
)

// GetRunstdby Run in Standby
func (r *RegisterOsc32kType) GetRunstdby() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOsc32kFieldRunstdbyMask) != 0
}

// SetRunstdby Run in Standby
func (r *RegisterOsc32kType) SetRunstdby(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOsc32kFieldRunstdbyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOsc32kFieldRunstdbyMask)
	}
}

const (
	RegisterOsc32kFieldOndemandShift = 7
	RegisterOsc32kFieldOndemandMask  = 0x80
)

// GetOndemand On Demand Control
func (r *RegisterOsc32kType) GetOndemand() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOsc32kFieldOndemandMask) != 0
}

// SetOndemand On Demand Control
func (r *RegisterOsc32kType) SetOndemand(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOsc32kFieldOndemandMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOsc32kFieldOndemandMask)
	}
}

type RegisterOsc32kFieldStartupEnumType uint8

const (
	// RegisterOsc32kFieldStartupEnumCycle3 0.092 ms
	RegisterOsc32kFieldStartupEnumCycle3 RegisterOsc32kFieldStartupEnumType = 0x0

	// RegisterOsc32kFieldStartupEnumCycle4 0.122 ms
	RegisterOsc32kFieldStartupEnumCycle4 RegisterOsc32kFieldStartupEnumType = 0x1

	// RegisterOsc32kFieldStartupEnumCycle6 0.183 ms
	RegisterOsc32kFieldStartupEnumCycle6 RegisterOsc32kFieldStartupEnumType = 0x2

	// RegisterOsc32kFieldStartupEnumCycle10 0.305 ms
	RegisterOsc32kFieldStartupEnumCycle10 RegisterOsc32kFieldStartupEnumType = 0x3

	// RegisterOsc32kFieldStartupEnumCycle18 0.549 ms
	RegisterOsc32kFieldStartupEnumCycle18 RegisterOsc32kFieldStartupEnumType = 0x4

	// RegisterOsc32kFieldStartupEnumCycle34 1.038 ms
	RegisterOsc32kFieldStartupEnumCycle34 RegisterOsc32kFieldStartupEnumType = 0x5

	// RegisterOsc32kFieldStartupEnumCycle66 2.014 ms
	RegisterOsc32kFieldStartupEnumCycle66 RegisterOsc32kFieldStartupEnumType = 0x6

	// RegisterOsc32kFieldStartupEnumCycle130 3.967 ms
	RegisterOsc32kFieldStartupEnumCycle130 RegisterOsc32kFieldStartupEnumType = 0x7

	RegisterOsc32kFieldStartupShift = 8
	RegisterOsc32kFieldStartupMask  = 0x700
)

// GetStartup Oscillator Start-Up Time
func (r *RegisterOsc32kType) GetStartup() RegisterOsc32kFieldStartupEnumType {
	return RegisterOsc32kFieldStartupEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterOsc32kFieldStartupMask) >> RegisterOsc32kFieldStartupShift)
}

// SetStartup Oscillator Start-Up Time
func (r *RegisterOsc32kType) SetStartup(value RegisterOsc32kFieldStartupEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOsc32kFieldStartupMask)|(uint32(value)<<RegisterOsc32kFieldStartupShift))
}

const (
	RegisterOsc32kFieldWrtlockShift = 12
	RegisterOsc32kFieldWrtlockMask  = 0x1000
)

// GetWrtlock Write Lock
func (r *RegisterOsc32kType) GetWrtlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOsc32kFieldWrtlockMask) != 0
}

// SetWrtlock Write Lock
func (r *RegisterOsc32kType) SetWrtlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOsc32kFieldWrtlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOsc32kFieldWrtlockMask)
	}
}

const (
	RegisterOsc32kFieldCalibShift = 16
	RegisterOsc32kFieldCalibMask  = 0x7f0000
)

// GetCalib Oscillator Calibration
func (r *RegisterOsc32kType) GetCalib() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOsc32kFieldCalibMask) >> RegisterOsc32kFieldCalibShift)
}

// SetCalib Oscillator Calibration
func (r *RegisterOsc32kType) SetCalib(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOsc32kFieldCalibMask)|(uint32(value)<<RegisterOsc32kFieldCalibShift))
}

// RegisterOsculp32kType 32kHz Ultra Low Power Internal Oscillator (OSCULP32K) Control
type RegisterOsculp32kType uint8

func (r *RegisterOsculp32kType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterOsculp32kType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterOsculp32kType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterOsculp32kType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterOsculp32kType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterOsculp32kFieldCalibShift = 0
	RegisterOsculp32kFieldCalibMask  = 0x1f
)

// GetCalib Oscillator Calibration
func (r *RegisterOsculp32kType) GetCalib() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterOsculp32kFieldCalibMask) >> RegisterOsculp32kFieldCalibShift)
}

// SetCalib Oscillator Calibration
func (r *RegisterOsculp32kType) SetCalib(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterOsculp32kFieldCalibMask)|(uint8(value)<<RegisterOsculp32kFieldCalibShift))
}

const (
	RegisterOsculp32kFieldWrtlockShift = 7
	RegisterOsculp32kFieldWrtlockMask  = 0x80
)

// GetWrtlock Write Lock
func (r *RegisterOsculp32kType) GetWrtlock() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterOsculp32kFieldWrtlockMask) != 0
}

// SetWrtlock Write Lock
func (r *RegisterOsculp32kType) SetWrtlock(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterOsculp32kFieldWrtlockMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterOsculp32kFieldWrtlockMask)
	}
}

// RegisterOsc8mType 8MHz Internal Oscillator (OSC8M) Control
type RegisterOsc8mType uint32

func (r *RegisterOsc8mType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOsc8mType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOsc8mType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOsc8mType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOsc8mType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOsc8mFieldEnableShift = 1
	RegisterOsc8mFieldEnableMask  = 0x2
)

// GetEnable Oscillator Enable
func (r *RegisterOsc8mType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOsc8mFieldEnableMask) != 0
}

// SetEnable Oscillator Enable
func (r *RegisterOsc8mType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOsc8mFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOsc8mFieldEnableMask)
	}
}

const (
	RegisterOsc8mFieldRunstdbyShift = 6
	RegisterOsc8mFieldRunstdbyMask  = 0x40
)

// GetRunstdby Run in Standby
func (r *RegisterOsc8mType) GetRunstdby() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOsc8mFieldRunstdbyMask) != 0
}

// SetRunstdby Run in Standby
func (r *RegisterOsc8mType) SetRunstdby(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOsc8mFieldRunstdbyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOsc8mFieldRunstdbyMask)
	}
}

const (
	RegisterOsc8mFieldOndemandShift = 7
	RegisterOsc8mFieldOndemandMask  = 0x80
)

// GetOndemand On Demand Control
func (r *RegisterOsc8mType) GetOndemand() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOsc8mFieldOndemandMask) != 0
}

// SetOndemand On Demand Control
func (r *RegisterOsc8mType) SetOndemand(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOsc8mFieldOndemandMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOsc8mFieldOndemandMask)
	}
}

type RegisterOsc8mFieldPrescEnumType uint8

const (
	// RegisterOsc8mFieldPrescEnumV_0 1
	RegisterOsc8mFieldPrescEnumV_0 RegisterOsc8mFieldPrescEnumType = 0x0

	// RegisterOsc8mFieldPrescEnumV_1 2
	RegisterOsc8mFieldPrescEnumV_1 RegisterOsc8mFieldPrescEnumType = 0x1

	// RegisterOsc8mFieldPrescEnumV_2 4
	RegisterOsc8mFieldPrescEnumV_2 RegisterOsc8mFieldPrescEnumType = 0x2

	// RegisterOsc8mFieldPrescEnumV_3 8
	RegisterOsc8mFieldPrescEnumV_3 RegisterOsc8mFieldPrescEnumType = 0x3

	RegisterOsc8mFieldPrescShift = 8
	RegisterOsc8mFieldPrescMask  = 0x300
)

// GetPresc Oscillator Prescaler
func (r *RegisterOsc8mType) GetPresc() RegisterOsc8mFieldPrescEnumType {
	return RegisterOsc8mFieldPrescEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterOsc8mFieldPrescMask) >> RegisterOsc8mFieldPrescShift)
}

// SetPresc Oscillator Prescaler
func (r *RegisterOsc8mType) SetPresc(value RegisterOsc8mFieldPrescEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOsc8mFieldPrescMask)|(uint32(value)<<RegisterOsc8mFieldPrescShift))
}

const (
	RegisterOsc8mFieldCalibShift = 16
	RegisterOsc8mFieldCalibMask  = 0xfff0000
)

// GetCalib Oscillator Calibration
func (r *RegisterOsc8mType) GetCalib() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOsc8mFieldCalibMask) >> RegisterOsc8mFieldCalibShift)
}

// SetCalib Oscillator Calibration
func (r *RegisterOsc8mType) SetCalib(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOsc8mFieldCalibMask)|(uint32(value)<<RegisterOsc8mFieldCalibShift))
}

type RegisterOsc8mFieldFrangeEnumType uint8

const (
	// RegisterOsc8mFieldFrangeEnumV_0 4 to 6MHz
	RegisterOsc8mFieldFrangeEnumV_0 RegisterOsc8mFieldFrangeEnumType = 0x0

	// RegisterOsc8mFieldFrangeEnumV_1 6 to 8MHz
	RegisterOsc8mFieldFrangeEnumV_1 RegisterOsc8mFieldFrangeEnumType = 0x1

	// RegisterOsc8mFieldFrangeEnumV_2 8 to 11MHz
	RegisterOsc8mFieldFrangeEnumV_2 RegisterOsc8mFieldFrangeEnumType = 0x2

	// RegisterOsc8mFieldFrangeEnumV_3 11 to 15MHz
	RegisterOsc8mFieldFrangeEnumV_3 RegisterOsc8mFieldFrangeEnumType = 0x3

	RegisterOsc8mFieldFrangeShift = 30
	RegisterOsc8mFieldFrangeMask  = 0xc0000000
)

// GetFrange Oscillator Frequency Range
func (r *RegisterOsc8mType) GetFrange() RegisterOsc8mFieldFrangeEnumType {
	return RegisterOsc8mFieldFrangeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterOsc8mFieldFrangeMask) >> RegisterOsc8mFieldFrangeShift)
}

// SetFrange Oscillator Frequency Range
func (r *RegisterOsc8mType) SetFrange(value RegisterOsc8mFieldFrangeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOsc8mFieldFrangeMask)|(uint32(value)<<RegisterOsc8mFieldFrangeShift))
}

// RegisterDfllctrlType DFLL48M Control
type RegisterDfllctrlType uint16

func (r *RegisterDfllctrlType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterDfllctrlType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterDfllctrlType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterDfllctrlType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterDfllctrlType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterDfllctrlFieldEnableShift = 1
	RegisterDfllctrlFieldEnableMask  = 0x2
)

// GetEnable DFLL Enable
func (r *RegisterDfllctrlType) GetEnable() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterDfllctrlFieldEnableMask) != 0
}

// SetEnable DFLL Enable
func (r *RegisterDfllctrlType) SetEnable(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterDfllctrlFieldEnableMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterDfllctrlFieldEnableMask)
	}
}

const (
	RegisterDfllctrlFieldModeShift = 2
	RegisterDfllctrlFieldModeMask  = 0x4
)

// GetMode Operating Mode Selection
func (r *RegisterDfllctrlType) GetMode() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterDfllctrlFieldModeMask) != 0
}

// SetMode Operating Mode Selection
func (r *RegisterDfllctrlType) SetMode(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterDfllctrlFieldModeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterDfllctrlFieldModeMask)
	}
}

const (
	RegisterDfllctrlFieldStableShift = 3
	RegisterDfllctrlFieldStableMask  = 0x8
)

// GetStable Stable DFLL Frequency
func (r *RegisterDfllctrlType) GetStable() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterDfllctrlFieldStableMask) != 0
}

// SetStable Stable DFLL Frequency
func (r *RegisterDfllctrlType) SetStable(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterDfllctrlFieldStableMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterDfllctrlFieldStableMask)
	}
}

const (
	RegisterDfllctrlFieldLlawShift = 4
	RegisterDfllctrlFieldLlawMask  = 0x10
)

// GetLlaw Lose Lock After Wake
func (r *RegisterDfllctrlType) GetLlaw() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterDfllctrlFieldLlawMask) != 0
}

// SetLlaw Lose Lock After Wake
func (r *RegisterDfllctrlType) SetLlaw(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterDfllctrlFieldLlawMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterDfllctrlFieldLlawMask)
	}
}

const (
	RegisterDfllctrlFieldUsbcrmShift = 5
	RegisterDfllctrlFieldUsbcrmMask  = 0x20
)

// GetUsbcrm USB Clock Recovery Mode
func (r *RegisterDfllctrlType) GetUsbcrm() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterDfllctrlFieldUsbcrmMask) != 0
}

// SetUsbcrm USB Clock Recovery Mode
func (r *RegisterDfllctrlType) SetUsbcrm(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterDfllctrlFieldUsbcrmMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterDfllctrlFieldUsbcrmMask)
	}
}

const (
	RegisterDfllctrlFieldRunstdbyShift = 6
	RegisterDfllctrlFieldRunstdbyMask  = 0x40
)

// GetRunstdby Run in Standby
func (r *RegisterDfllctrlType) GetRunstdby() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterDfllctrlFieldRunstdbyMask) != 0
}

// SetRunstdby Run in Standby
func (r *RegisterDfllctrlType) SetRunstdby(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterDfllctrlFieldRunstdbyMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterDfllctrlFieldRunstdbyMask)
	}
}

const (
	RegisterDfllctrlFieldOndemandShift = 7
	RegisterDfllctrlFieldOndemandMask  = 0x80
)

// GetOndemand On Demand Control
func (r *RegisterDfllctrlType) GetOndemand() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterDfllctrlFieldOndemandMask) != 0
}

// SetOndemand On Demand Control
func (r *RegisterDfllctrlType) SetOndemand(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterDfllctrlFieldOndemandMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterDfllctrlFieldOndemandMask)
	}
}

const (
	RegisterDfllctrlFieldCcdisShift = 8
	RegisterDfllctrlFieldCcdisMask  = 0x100
)

// GetCcdis Chill Cycle Disable
func (r *RegisterDfllctrlType) GetCcdis() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterDfllctrlFieldCcdisMask) != 0
}

// SetCcdis Chill Cycle Disable
func (r *RegisterDfllctrlType) SetCcdis(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterDfllctrlFieldCcdisMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterDfllctrlFieldCcdisMask)
	}
}

const (
	RegisterDfllctrlFieldQldisShift = 9
	RegisterDfllctrlFieldQldisMask  = 0x200
)

// GetQldis Quick Lock Disable
func (r *RegisterDfllctrlType) GetQldis() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterDfllctrlFieldQldisMask) != 0
}

// SetQldis Quick Lock Disable
func (r *RegisterDfllctrlType) SetQldis(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterDfllctrlFieldQldisMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterDfllctrlFieldQldisMask)
	}
}

const (
	RegisterDfllctrlFieldBplckcShift = 10
	RegisterDfllctrlFieldBplckcMask  = 0x400
)

// GetBplckc Bypass Coarse Lock
func (r *RegisterDfllctrlType) GetBplckc() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterDfllctrlFieldBplckcMask) != 0
}

// SetBplckc Bypass Coarse Lock
func (r *RegisterDfllctrlType) SetBplckc(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterDfllctrlFieldBplckcMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterDfllctrlFieldBplckcMask)
	}
}

const (
	RegisterDfllctrlFieldWaitlockShift = 11
	RegisterDfllctrlFieldWaitlockMask  = 0x800
)

// GetWaitlock Wait Lock
func (r *RegisterDfllctrlType) GetWaitlock() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterDfllctrlFieldWaitlockMask) != 0
}

// SetWaitlock Wait Lock
func (r *RegisterDfllctrlType) SetWaitlock(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterDfllctrlFieldWaitlockMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterDfllctrlFieldWaitlockMask)
	}
}

// RegisterDfllvalType DFLL48M Value
type RegisterDfllvalType uint32

func (r *RegisterDfllvalType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDfllvalType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDfllvalType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDfllvalType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDfllvalType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDfllvalFieldFineShift = 0
	RegisterDfllvalFieldFineMask  = 0x3ff
)

// GetFine Fine Value
func (r *RegisterDfllvalType) GetFine() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDfllvalFieldFineMask) >> RegisterDfllvalFieldFineShift)
}

// SetFine Fine Value
func (r *RegisterDfllvalType) SetFine(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDfllvalFieldFineMask)|(uint32(value)<<RegisterDfllvalFieldFineShift))
}

const (
	RegisterDfllvalFieldCoarseShift = 10
	RegisterDfllvalFieldCoarseMask  = 0xfc00
)

// GetCoarse Coarse Value
func (r *RegisterDfllvalType) GetCoarse() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDfllvalFieldCoarseMask) >> RegisterDfllvalFieldCoarseShift)
}

// SetCoarse Coarse Value
func (r *RegisterDfllvalType) SetCoarse(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDfllvalFieldCoarseMask)|(uint32(value)<<RegisterDfllvalFieldCoarseShift))
}

const (
	RegisterDfllvalFieldDiffShift = 16
	RegisterDfllvalFieldDiffMask  = 0xffff0000
)

// GetDiff Multiplication Ratio Difference
func (r *RegisterDfllvalType) GetDiff() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDfllvalFieldDiffMask) >> RegisterDfllvalFieldDiffShift)
}

// SetDiff Multiplication Ratio Difference
func (r *RegisterDfllvalType) SetDiff(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDfllvalFieldDiffMask)|(uint32(value)<<RegisterDfllvalFieldDiffShift))
}

// RegisterDfllmulType DFLL48M Multiplier
type RegisterDfllmulType uint32

func (r *RegisterDfllmulType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDfllmulType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDfllmulType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDfllmulType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDfllmulType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDfllmulFieldMulShift = 0
	RegisterDfllmulFieldMulMask  = 0xffff
)

// GetMul DFLL Multiply Factor
func (r *RegisterDfllmulType) GetMul() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDfllmulFieldMulMask) >> RegisterDfllmulFieldMulShift)
}

// SetMul DFLL Multiply Factor
func (r *RegisterDfllmulType) SetMul(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDfllmulFieldMulMask)|(uint32(value)<<RegisterDfllmulFieldMulShift))
}

const (
	RegisterDfllmulFieldFstepShift = 16
	RegisterDfllmulFieldFstepMask  = 0x3ff0000
)

// GetFstep Fine Maximum Step
func (r *RegisterDfllmulType) GetFstep() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDfllmulFieldFstepMask) >> RegisterDfllmulFieldFstepShift)
}

// SetFstep Fine Maximum Step
func (r *RegisterDfllmulType) SetFstep(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDfllmulFieldFstepMask)|(uint32(value)<<RegisterDfllmulFieldFstepShift))
}

const (
	RegisterDfllmulFieldCstepShift = 26
	RegisterDfllmulFieldCstepMask  = 0xfc000000
)

// GetCstep Coarse Maximum Step
func (r *RegisterDfllmulType) GetCstep() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDfllmulFieldCstepMask) >> RegisterDfllmulFieldCstepShift)
}

// SetCstep Coarse Maximum Step
func (r *RegisterDfllmulType) SetCstep(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDfllmulFieldCstepMask)|(uint32(value)<<RegisterDfllmulFieldCstepShift))
}

// RegisterDfllsyncType DFLL48M Synchronization
type RegisterDfllsyncType uint8

func (r *RegisterDfllsyncType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterDfllsyncType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterDfllsyncType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterDfllsyncType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterDfllsyncType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterDfllsyncFieldReadreqShift = 7
	RegisterDfllsyncFieldReadreqMask  = 0x80
)

// GetReadreq Read Request
func (r *RegisterDfllsyncType) GetReadreq() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDfllsyncFieldReadreqMask) != 0
}

// SetReadreq Read Request
func (r *RegisterDfllsyncType) SetReadreq(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDfllsyncFieldReadreqMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDfllsyncFieldReadreqMask)
	}
}

// RegisterBod33Type 3.3V Brown-Out Detector (BOD33) Control
type RegisterBod33Type uint32

func (r *RegisterBod33Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBod33Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBod33Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBod33Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBod33Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBod33FieldEnableShift = 1
	RegisterBod33FieldEnableMask  = 0x2
)

// GetEnable Enable
func (r *RegisterBod33Type) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBod33FieldEnableMask) != 0
}

// SetEnable Enable
func (r *RegisterBod33Type) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBod33FieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBod33FieldEnableMask)
	}
}

const (
	RegisterBod33FieldHystShift = 2
	RegisterBod33FieldHystMask  = 0x4
)

// GetHyst Hysteresis
func (r *RegisterBod33Type) GetHyst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBod33FieldHystMask) != 0
}

// SetHyst Hysteresis
func (r *RegisterBod33Type) SetHyst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBod33FieldHystMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBod33FieldHystMask)
	}
}

type RegisterBod33FieldActionEnumType uint8

const (
	// RegisterBod33FieldActionEnumNone No action
	RegisterBod33FieldActionEnumNone RegisterBod33FieldActionEnumType = 0x0

	// RegisterBod33FieldActionEnumReset The BOD33 generates a reset
	RegisterBod33FieldActionEnumReset RegisterBod33FieldActionEnumType = 0x1

	// RegisterBod33FieldActionEnumInterrupt The BOD33 generates an interrupt
	RegisterBod33FieldActionEnumInterrupt RegisterBod33FieldActionEnumType = 0x2

	RegisterBod33FieldActionShift = 3
	RegisterBod33FieldActionMask  = 0x18
)

// GetAction BOD33 Action
func (r *RegisterBod33Type) GetAction() RegisterBod33FieldActionEnumType {
	return RegisterBod33FieldActionEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterBod33FieldActionMask) >> RegisterBod33FieldActionShift)
}

// SetAction BOD33 Action
func (r *RegisterBod33Type) SetAction(value RegisterBod33FieldActionEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBod33FieldActionMask)|(uint32(value)<<RegisterBod33FieldActionShift))
}

const (
	RegisterBod33FieldRunstdbyShift = 6
	RegisterBod33FieldRunstdbyMask  = 0x40
)

// GetRunstdby Run in Standby
func (r *RegisterBod33Type) GetRunstdby() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBod33FieldRunstdbyMask) != 0
}

// SetRunstdby Run in Standby
func (r *RegisterBod33Type) SetRunstdby(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBod33FieldRunstdbyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBod33FieldRunstdbyMask)
	}
}

const (
	RegisterBod33FieldModeShift = 8
	RegisterBod33FieldModeMask  = 0x100
)

// GetMode Operation Mode
func (r *RegisterBod33Type) GetMode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBod33FieldModeMask) != 0
}

// SetMode Operation Mode
func (r *RegisterBod33Type) SetMode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBod33FieldModeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBod33FieldModeMask)
	}
}

const (
	RegisterBod33FieldCenShift = 9
	RegisterBod33FieldCenMask  = 0x200
)

// GetCen Clock Enable
func (r *RegisterBod33Type) GetCen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBod33FieldCenMask) != 0
}

// SetCen Clock Enable
func (r *RegisterBod33Type) SetCen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBod33FieldCenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBod33FieldCenMask)
	}
}

type RegisterBod33FieldPselEnumType uint8

const (
	// RegisterBod33FieldPselEnumDiv2 Divide clock by 2
	RegisterBod33FieldPselEnumDiv2 RegisterBod33FieldPselEnumType = 0x0

	// RegisterBod33FieldPselEnumDiv4 Divide clock by 4
	RegisterBod33FieldPselEnumDiv4 RegisterBod33FieldPselEnumType = 0x1

	// RegisterBod33FieldPselEnumDiv8 Divide clock by 8
	RegisterBod33FieldPselEnumDiv8 RegisterBod33FieldPselEnumType = 0x2

	// RegisterBod33FieldPselEnumDiv16 Divide clock by 16
	RegisterBod33FieldPselEnumDiv16 RegisterBod33FieldPselEnumType = 0x3

	// RegisterBod33FieldPselEnumDiv32 Divide clock by 32
	RegisterBod33FieldPselEnumDiv32 RegisterBod33FieldPselEnumType = 0x4

	// RegisterBod33FieldPselEnumDiv64 Divide clock by 64
	RegisterBod33FieldPselEnumDiv64 RegisterBod33FieldPselEnumType = 0x5

	// RegisterBod33FieldPselEnumDiv128 Divide clock by 128
	RegisterBod33FieldPselEnumDiv128 RegisterBod33FieldPselEnumType = 0x6

	// RegisterBod33FieldPselEnumDiv256 Divide clock by 256
	RegisterBod33FieldPselEnumDiv256 RegisterBod33FieldPselEnumType = 0x7

	// RegisterBod33FieldPselEnumDiv512 Divide clock by 512
	RegisterBod33FieldPselEnumDiv512 RegisterBod33FieldPselEnumType = 0x8

	// RegisterBod33FieldPselEnumDiv1k Divide clock by 1024
	RegisterBod33FieldPselEnumDiv1k RegisterBod33FieldPselEnumType = 0x9

	// RegisterBod33FieldPselEnumDiv2k Divide clock by 2048
	RegisterBod33FieldPselEnumDiv2k RegisterBod33FieldPselEnumType = 0xa

	// RegisterBod33FieldPselEnumDiv4k Divide clock by 4096
	RegisterBod33FieldPselEnumDiv4k RegisterBod33FieldPselEnumType = 0xb

	// RegisterBod33FieldPselEnumDiv8k Divide clock by 8192
	RegisterBod33FieldPselEnumDiv8k RegisterBod33FieldPselEnumType = 0xc

	// RegisterBod33FieldPselEnumDiv16k Divide clock by 16384
	RegisterBod33FieldPselEnumDiv16k RegisterBod33FieldPselEnumType = 0xd

	// RegisterBod33FieldPselEnumDiv32k Divide clock by 32768
	RegisterBod33FieldPselEnumDiv32k RegisterBod33FieldPselEnumType = 0xe

	// RegisterBod33FieldPselEnumDiv64k Divide clock by 65536
	RegisterBod33FieldPselEnumDiv64k RegisterBod33FieldPselEnumType = 0xf

	RegisterBod33FieldPselShift = 12
	RegisterBod33FieldPselMask  = 0xf000
)

// GetPsel Prescaler Select
func (r *RegisterBod33Type) GetPsel() RegisterBod33FieldPselEnumType {
	return RegisterBod33FieldPselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterBod33FieldPselMask) >> RegisterBod33FieldPselShift)
}

// SetPsel Prescaler Select
func (r *RegisterBod33Type) SetPsel(value RegisterBod33FieldPselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBod33FieldPselMask)|(uint32(value)<<RegisterBod33FieldPselShift))
}

const (
	RegisterBod33FieldLevelShift = 16
	RegisterBod33FieldLevelMask  = 0x3f0000
)

// GetLevel BOD33 Threshold Level
func (r *RegisterBod33Type) GetLevel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBod33FieldLevelMask) >> RegisterBod33FieldLevelShift)
}

// SetLevel BOD33 Threshold Level
func (r *RegisterBod33Type) SetLevel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBod33FieldLevelMask)|(uint32(value)<<RegisterBod33FieldLevelShift))
}

// RegisterVregType Voltage Regulator System (VREG) Control
type RegisterVregType uint16

func (r *RegisterVregType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterVregType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterVregType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterVregType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterVregType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterVregFieldRunstdbyShift = 6
	RegisterVregFieldRunstdbyMask  = 0x40
)

// GetRunstdby Run in Standby
func (r *RegisterVregType) GetRunstdby() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterVregFieldRunstdbyMask) != 0
}

// SetRunstdby Run in Standby
func (r *RegisterVregType) SetRunstdby(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterVregFieldRunstdbyMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterVregFieldRunstdbyMask)
	}
}

const (
	RegisterVregFieldForceldoShift = 13
	RegisterVregFieldForceldoMask  = 0x2000
)

// GetForceldo Force LDO Voltage Regulator
func (r *RegisterVregType) GetForceldo() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterVregFieldForceldoMask) != 0
}

// SetForceldo Force LDO Voltage Regulator
func (r *RegisterVregType) SetForceldo(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterVregFieldForceldoMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterVregFieldForceldoMask)
	}
}

// RegisterVrefType Voltage References System (VREF) Control
type RegisterVrefType uint32

func (r *RegisterVrefType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterVrefType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterVrefType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterVrefType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterVrefType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterVrefFieldTsenShift = 1
	RegisterVrefFieldTsenMask  = 0x2
)

// GetTsen Temperature Sensor Enable
func (r *RegisterVrefType) GetTsen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVrefFieldTsenMask) != 0
}

// SetTsen Temperature Sensor Enable
func (r *RegisterVrefType) SetTsen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVrefFieldTsenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVrefFieldTsenMask)
	}
}

const (
	RegisterVrefFieldBgoutenShift = 2
	RegisterVrefFieldBgoutenMask  = 0x4
)

// GetBgouten Bandgap Output Enable
func (r *RegisterVrefType) GetBgouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVrefFieldBgoutenMask) != 0
}

// SetBgouten Bandgap Output Enable
func (r *RegisterVrefType) SetBgouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVrefFieldBgoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVrefFieldBgoutenMask)
	}
}

const (
	RegisterVrefFieldCalibShift = 16
	RegisterVrefFieldCalibMask  = 0x7ff0000
)

// GetCalib Bandgap Voltage Generator Calibration
func (r *RegisterVrefType) GetCalib() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterVrefFieldCalibMask) >> RegisterVrefFieldCalibShift)
}

// SetCalib Bandgap Voltage Generator Calibration
func (r *RegisterVrefType) SetCalib(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterVrefFieldCalibMask)|(uint32(value)<<RegisterVrefFieldCalibShift))
}

// RegisterDpllctrlaType DPLL Control A
type RegisterDpllctrlaType uint8

func (r *RegisterDpllctrlaType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterDpllctrlaType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterDpllctrlaType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterDpllctrlaType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterDpllctrlaType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterDpllctrlaFieldEnableShift = 1
	RegisterDpllctrlaFieldEnableMask  = 0x2
)

// GetEnable DPLL Enable
func (r *RegisterDpllctrlaType) GetEnable() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDpllctrlaFieldEnableMask) != 0
}

// SetEnable DPLL Enable
func (r *RegisterDpllctrlaType) SetEnable(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDpllctrlaFieldEnableMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDpllctrlaFieldEnableMask)
	}
}

const (
	RegisterDpllctrlaFieldRunstdbyShift = 6
	RegisterDpllctrlaFieldRunstdbyMask  = 0x40
)

// GetRunstdby Run in Standby
func (r *RegisterDpllctrlaType) GetRunstdby() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDpllctrlaFieldRunstdbyMask) != 0
}

// SetRunstdby Run in Standby
func (r *RegisterDpllctrlaType) SetRunstdby(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDpllctrlaFieldRunstdbyMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDpllctrlaFieldRunstdbyMask)
	}
}

const (
	RegisterDpllctrlaFieldOndemandShift = 7
	RegisterDpllctrlaFieldOndemandMask  = 0x80
)

// GetOndemand On Demand Clock Activation
func (r *RegisterDpllctrlaType) GetOndemand() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDpllctrlaFieldOndemandMask) != 0
}

// SetOndemand On Demand Clock Activation
func (r *RegisterDpllctrlaType) SetOndemand(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDpllctrlaFieldOndemandMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDpllctrlaFieldOndemandMask)
	}
}

// RegisterDpllratioType DPLL Ratio Control
type RegisterDpllratioType uint32

func (r *RegisterDpllratioType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDpllratioType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDpllratioType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDpllratioType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDpllratioType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDpllratioFieldLdrShift = 0
	RegisterDpllratioFieldLdrMask  = 0xfff
)

// GetLdr Loop Divider Ratio
func (r *RegisterDpllratioType) GetLdr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDpllratioFieldLdrMask) >> RegisterDpllratioFieldLdrShift)
}

// SetLdr Loop Divider Ratio
func (r *RegisterDpllratioType) SetLdr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDpllratioFieldLdrMask)|(uint32(value)<<RegisterDpllratioFieldLdrShift))
}

const (
	RegisterDpllratioFieldLdrfracShift = 16
	RegisterDpllratioFieldLdrfracMask  = 0xf0000
)

// GetLdrfrac Loop Divider Ratio Fractional Part
func (r *RegisterDpllratioType) GetLdrfrac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDpllratioFieldLdrfracMask) >> RegisterDpllratioFieldLdrfracShift)
}

// SetLdrfrac Loop Divider Ratio Fractional Part
func (r *RegisterDpllratioType) SetLdrfrac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDpllratioFieldLdrfracMask)|(uint32(value)<<RegisterDpllratioFieldLdrfracShift))
}

// RegisterDpllctrlbType DPLL Control B
type RegisterDpllctrlbType uint32

func (r *RegisterDpllctrlbType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDpllctrlbType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDpllctrlbType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDpllctrlbType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDpllctrlbType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterDpllctrlbFieldFilterEnumType uint8

const (
	// RegisterDpllctrlbFieldFilterEnumDefault Default filter mode
	RegisterDpllctrlbFieldFilterEnumDefault RegisterDpllctrlbFieldFilterEnumType = 0x0

	// RegisterDpllctrlbFieldFilterEnumLbfilt Low bandwidth filter
	RegisterDpllctrlbFieldFilterEnumLbfilt RegisterDpllctrlbFieldFilterEnumType = 0x1

	// RegisterDpllctrlbFieldFilterEnumHbfilt High bandwidth filter
	RegisterDpllctrlbFieldFilterEnumHbfilt RegisterDpllctrlbFieldFilterEnumType = 0x2

	// RegisterDpllctrlbFieldFilterEnumHdfilt High damping filter
	RegisterDpllctrlbFieldFilterEnumHdfilt RegisterDpllctrlbFieldFilterEnumType = 0x3

	RegisterDpllctrlbFieldFilterShift = 0
	RegisterDpllctrlbFieldFilterMask  = 0x3
)

// GetFilter Proportional Integral Filter Selection
func (r *RegisterDpllctrlbType) GetFilter() RegisterDpllctrlbFieldFilterEnumType {
	return RegisterDpllctrlbFieldFilterEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterDpllctrlbFieldFilterMask) >> RegisterDpllctrlbFieldFilterShift)
}

// SetFilter Proportional Integral Filter Selection
func (r *RegisterDpllctrlbType) SetFilter(value RegisterDpllctrlbFieldFilterEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDpllctrlbFieldFilterMask)|(uint32(value)<<RegisterDpllctrlbFieldFilterShift))
}

const (
	RegisterDpllctrlbFieldLpenShift = 2
	RegisterDpllctrlbFieldLpenMask  = 0x4
)

// GetLpen Low-Power Enable
func (r *RegisterDpllctrlbType) GetLpen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDpllctrlbFieldLpenMask) != 0
}

// SetLpen Low-Power Enable
func (r *RegisterDpllctrlbType) SetLpen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDpllctrlbFieldLpenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDpllctrlbFieldLpenMask)
	}
}

const (
	RegisterDpllctrlbFieldWufShift = 3
	RegisterDpllctrlbFieldWufMask  = 0x8
)

// GetWuf Wake Up Fast
func (r *RegisterDpllctrlbType) GetWuf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDpllctrlbFieldWufMask) != 0
}

// SetWuf Wake Up Fast
func (r *RegisterDpllctrlbType) SetWuf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDpllctrlbFieldWufMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDpllctrlbFieldWufMask)
	}
}

type RegisterDpllctrlbFieldRefclkEnumType uint8

const (
	// RegisterDpllctrlbFieldRefclkEnumRef0 CLK_DPLL_REF0 clock reference
	RegisterDpllctrlbFieldRefclkEnumRef0 RegisterDpllctrlbFieldRefclkEnumType = 0x0

	// RegisterDpllctrlbFieldRefclkEnumRef1 CLK_DPLL_REF1 clock reference
	RegisterDpllctrlbFieldRefclkEnumRef1 RegisterDpllctrlbFieldRefclkEnumType = 0x1

	// RegisterDpllctrlbFieldRefclkEnumGclk GCLK_DPLL clock reference
	RegisterDpllctrlbFieldRefclkEnumGclk RegisterDpllctrlbFieldRefclkEnumType = 0x2

	RegisterDpllctrlbFieldRefclkShift = 4
	RegisterDpllctrlbFieldRefclkMask  = 0x30
)

// GetRefclk Reference Clock Selection
func (r *RegisterDpllctrlbType) GetRefclk() RegisterDpllctrlbFieldRefclkEnumType {
	return RegisterDpllctrlbFieldRefclkEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterDpllctrlbFieldRefclkMask) >> RegisterDpllctrlbFieldRefclkShift)
}

// SetRefclk Reference Clock Selection
func (r *RegisterDpllctrlbType) SetRefclk(value RegisterDpllctrlbFieldRefclkEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDpllctrlbFieldRefclkMask)|(uint32(value)<<RegisterDpllctrlbFieldRefclkShift))
}

type RegisterDpllctrlbFieldLtimeEnumType uint8

const (
	// RegisterDpllctrlbFieldLtimeEnumDefault No time-out
	RegisterDpllctrlbFieldLtimeEnumDefault RegisterDpllctrlbFieldLtimeEnumType = 0x0

	// RegisterDpllctrlbFieldLtimeEnumV_8ms Time-out if no lock within 8 ms
	RegisterDpllctrlbFieldLtimeEnumV_8ms RegisterDpllctrlbFieldLtimeEnumType = 0x4

	// RegisterDpllctrlbFieldLtimeEnumV_9ms Time-out if no lock within 9 ms
	RegisterDpllctrlbFieldLtimeEnumV_9ms RegisterDpllctrlbFieldLtimeEnumType = 0x5

	// RegisterDpllctrlbFieldLtimeEnumV_10ms Time-out if no lock within 10 ms
	RegisterDpllctrlbFieldLtimeEnumV_10ms RegisterDpllctrlbFieldLtimeEnumType = 0x6

	// RegisterDpllctrlbFieldLtimeEnumV_11ms Time-out if no lock within 11 ms
	RegisterDpllctrlbFieldLtimeEnumV_11ms RegisterDpllctrlbFieldLtimeEnumType = 0x7

	RegisterDpllctrlbFieldLtimeShift = 8
	RegisterDpllctrlbFieldLtimeMask  = 0x700
)

// GetLtime Lock Time
func (r *RegisterDpllctrlbType) GetLtime() RegisterDpllctrlbFieldLtimeEnumType {
	return RegisterDpllctrlbFieldLtimeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterDpllctrlbFieldLtimeMask) >> RegisterDpllctrlbFieldLtimeShift)
}

// SetLtime Lock Time
func (r *RegisterDpllctrlbType) SetLtime(value RegisterDpllctrlbFieldLtimeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDpllctrlbFieldLtimeMask)|(uint32(value)<<RegisterDpllctrlbFieldLtimeShift))
}

const (
	RegisterDpllctrlbFieldLbypassShift = 12
	RegisterDpllctrlbFieldLbypassMask  = 0x1000
)

// GetLbypass Lock Bypass
func (r *RegisterDpllctrlbType) GetLbypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDpllctrlbFieldLbypassMask) != 0
}

// SetLbypass Lock Bypass
func (r *RegisterDpllctrlbType) SetLbypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDpllctrlbFieldLbypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDpllctrlbFieldLbypassMask)
	}
}

const (
	RegisterDpllctrlbFieldDivShift = 16
	RegisterDpllctrlbFieldDivMask  = 0x7ff0000
)

// GetDiv Clock Divider
func (r *RegisterDpllctrlbType) GetDiv() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDpllctrlbFieldDivMask) >> RegisterDpllctrlbFieldDivShift)
}

// SetDiv Clock Divider
func (r *RegisterDpllctrlbType) SetDiv(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDpllctrlbFieldDivMask)|(uint32(value)<<RegisterDpllctrlbFieldDivShift))
}

// RegisterDpllstatusType DPLL Status
type RegisterDpllstatusType uint8

func (r *RegisterDpllstatusType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterDpllstatusType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterDpllstatusType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterDpllstatusType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterDpllstatusType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterDpllstatusFieldLockShift = 0
	RegisterDpllstatusFieldLockMask  = 0x1
)

// GetLock DPLL Lock Status
func (r *RegisterDpllstatusType) GetLock() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDpllstatusFieldLockMask) != 0
}

const (
	RegisterDpllstatusFieldClkrdyShift = 1
	RegisterDpllstatusFieldClkrdyMask  = 0x2
)

// GetClkrdy Output Clock Ready
func (r *RegisterDpllstatusType) GetClkrdy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDpllstatusFieldClkrdyMask) != 0
}

const (
	RegisterDpllstatusFieldEnableShift = 2
	RegisterDpllstatusFieldEnableMask  = 0x4
)

// GetEnable DPLL Enable
func (r *RegisterDpllstatusType) GetEnable() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDpllstatusFieldEnableMask) != 0
}

const (
	RegisterDpllstatusFieldDivShift = 3
	RegisterDpllstatusFieldDivMask  = 0x8
)

// GetDiv Divider Enable
func (r *RegisterDpllstatusType) GetDiv() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDpllstatusFieldDivMask) != 0
}
