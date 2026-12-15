//go:build xtensa && lx7 && esp32s2

package sens

import (
	"unsafe"
	"volatile"
)

var (
	Sens = (*_sens)(unsafe.Pointer(uintptr(0x3f408800)))
)

type _sens struct {
	Sarreader1ctrl   RegisterSarreader1ctrlType
	Sarreader1status RegisterSarreader1statusType
	Sarmeas1ctrl1    RegisterSarmeas1ctrl1Type
	Sarmeas1ctrl2    RegisterSarmeas1ctrl2Type
	Sarmeas1mux      RegisterSarmeas1muxType
	Saratten1        RegisterSaratten1Type
	Sarampctrl1      RegisterSarampctrl1Type
	Sarampctrl2      RegisterSarampctrl2Type
	Sarampctrl3      RegisterSarampctrl3Type
	Sarreader2ctrl   RegisterSarreader2ctrlType
	Sarreader2status RegisterSarreader2statusType
	Sarmeas2ctrl1    RegisterSarmeas2ctrl1Type
	Sarmeas2ctrl2    RegisterSarmeas2ctrl2Type
	Sarmeas2mux      RegisterSarmeas2muxType
	Saratten2        RegisterSaratten2Type
	Sarpowerxpdsar   RegisterSarpowerxpdsarType
	Sarslaveaddr1    RegisterSarslaveaddr1Type
	Sarslaveaddr2    RegisterSarslaveaddr2Type
	Sarslaveaddr3    RegisterSarslaveaddr3Type
	Sarslaveaddr4    RegisterSarslaveaddr4Type
	Sartsensctrl     RegisterSartsensctrlType
	Sartsensctrl2    RegisterSartsensctrl2Type
	Sari2cctrl       RegisterSari2cctrlType
	Sartouchconf     RegisterSartouchconfType
	Sartouchthres1   RegisterSartouchthres1Type
	Sartouchthres2   RegisterSartouchthres2Type
	Sartouchthres3   RegisterSartouchthres3Type
	Sartouchthres4   RegisterSartouchthres4Type
	Sartouchthres5   RegisterSartouchthres5Type
	Sartouchthres6   RegisterSartouchthres6Type
	Sartouchthres7   RegisterSartouchthres7Type
	Sartouchthres8   RegisterSartouchthres8Type
	Sartouchthres9   RegisterSartouchthres9Type
	Sartouchthres10  RegisterSartouchthres10Type
	Sartouchthres11  RegisterSartouchthres11Type
	Sartouchthres12  RegisterSartouchthres12Type
	Sartouchthres13  RegisterSartouchthres13Type
	Sartouchthres14  RegisterSartouchthres14Type
	_                [60]byte
	Sartouchchnst    RegisterSartouchchnstType
	Sartouchstatus0  RegisterSartouchstatus0Type
	Sartouchstatus1  RegisterSartouchstatus1Type
	Sartouchstatus2  RegisterSartouchstatus2Type
	Sartouchstatus3  RegisterSartouchstatus3Type
	Sartouchstatus4  RegisterSartouchstatus4Type
	Sartouchstatus5  RegisterSartouchstatus5Type
	Sartouchstatus6  RegisterSartouchstatus6Type
	Sartouchstatus7  RegisterSartouchstatus7Type
	Sartouchstatus8  RegisterSartouchstatus8Type
	Sartouchstatus9  RegisterSartouchstatus9Type
	Sartouchstatus10 RegisterSartouchstatus10Type
	Sartouchstatus11 RegisterSartouchstatus11Type
	Sartouchstatus12 RegisterSartouchstatus12Type
	Sartouchstatus13 RegisterSartouchstatus13Type
	Sartouchstatus14 RegisterSartouchstatus14Type
	Sartouchstatus15 RegisterSartouchstatus15Type
	Sartouchstatus16 RegisterSartouchstatus16Type
	Sardacctrl1      RegisterSardacctrl1Type
	Sardacctrl2      RegisterSardacctrl2Type
	Sarcocpustate    RegisterSarcocpustateType
	Sarcocpuintraw   RegisterSarcocpuintrawType
	Sarcocpuintena   RegisterSarcocpuintenaType
	Sarcocpuintst    RegisterSarcocpuintstType
	Sarcocpuintclr   RegisterSarcocpuintclrType
	Sarcocpudebug    RegisterSarcocpudebugType
	Sarhallctrl      RegisterSarhallctrlType
	Sarnouse         RegisterSarnouseType
	Sariomuxconf     RegisterSariomuxconfType
	Sardate          RegisterSardateType
}

// RegisterSarreader1ctrlType RTC ADC1 data and sampling control
type RegisterSarreader1ctrlType uint32

func (r *RegisterSarreader1ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarreader1ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarreader1ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarreader1ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarreader1ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarreader1ctrlFieldSar1clkdivShift = 0
	RegisterSarreader1ctrlFieldSar1clkdivMask  = 0xff
)

// GetSar1clkdiv Clock divider.
func (r *RegisterSarreader1ctrlType) GetSar1clkdiv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarreader1ctrlFieldSar1clkdivMask) >> RegisterSarreader1ctrlFieldSar1clkdivShift)
}

// SetSar1clkdiv Clock divider.
func (r *RegisterSarreader1ctrlType) SetSar1clkdiv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarreader1ctrlFieldSar1clkdivMask)|(uint32(value)<<RegisterSarreader1ctrlFieldSar1clkdivShift))
}

const (
	RegisterSarreader1ctrlFieldSar1clkgatedShift = 18
	RegisterSarreader1ctrlFieldSar1clkgatedMask  = 0x40000
)

func (r *RegisterSarreader1ctrlType) GetSar1clkgated() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarreader1ctrlFieldSar1clkgatedMask) != 0
}

func (r *RegisterSarreader1ctrlType) SetSar1clkgated(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarreader1ctrlFieldSar1clkgatedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarreader1ctrlFieldSar1clkgatedMask)
	}
}

const (
	RegisterSarreader1ctrlFieldSar1samplenumShift = 19
	RegisterSarreader1ctrlFieldSar1samplenumMask  = 0x7f80000
)

func (r *RegisterSarreader1ctrlType) GetSar1samplenum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarreader1ctrlFieldSar1samplenumMask) >> RegisterSarreader1ctrlFieldSar1samplenumShift)
}

func (r *RegisterSarreader1ctrlType) SetSar1samplenum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarreader1ctrlFieldSar1samplenumMask)|(uint32(value)<<RegisterSarreader1ctrlFieldSar1samplenumShift))
}

const (
	RegisterSarreader1ctrlFieldSar1datainvShift = 28
	RegisterSarreader1ctrlFieldSar1datainvMask  = 0x10000000
)

// GetSar1datainv Invert SAR ADC1 data.
func (r *RegisterSarreader1ctrlType) GetSar1datainv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarreader1ctrlFieldSar1datainvMask) != 0
}

// SetSar1datainv Invert SAR ADC1 data.
func (r *RegisterSarreader1ctrlType) SetSar1datainv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarreader1ctrlFieldSar1datainvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarreader1ctrlFieldSar1datainvMask)
	}
}

const (
	RegisterSarreader1ctrlFieldSar1intenShift = 29
	RegisterSarreader1ctrlFieldSar1intenMask  = 0x20000000
)

// GetSar1inten Enable SAR ADC1 to send out interrupt.
func (r *RegisterSarreader1ctrlType) GetSar1inten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarreader1ctrlFieldSar1intenMask) != 0
}

// SetSar1inten Enable SAR ADC1 to send out interrupt.
func (r *RegisterSarreader1ctrlType) SetSar1inten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarreader1ctrlFieldSar1intenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarreader1ctrlFieldSar1intenMask)
	}
}

// RegisterSarreader1statusType saradc1 status for debug
type RegisterSarreader1statusType uint32

func (r *RegisterSarreader1statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarreader1statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarreader1statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarreader1statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarreader1statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarreader1statusFieldSar1readerstatusShift = 0
	RegisterSarreader1statusFieldSar1readerstatusMask  = 0xffffffff
)

func (r *RegisterSarreader1statusType) GetSar1readerstatus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSarreader1statusFieldSar1readerstatusMask) >> RegisterSarreader1statusFieldSar1readerstatusShift)
}

// RegisterSarmeas1ctrl1Type Configure RTC ADC1 controller
type RegisterSarmeas1ctrl1Type uint32

func (r *RegisterSarmeas1ctrl1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarmeas1ctrl1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarmeas1ctrl1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarmeas1ctrl1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarmeas1ctrl1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarmeas1ctrl1FieldRtcsaradcresetShift = 22
	RegisterSarmeas1ctrl1FieldRtcsaradcresetMask  = 0x400000
)

// GetRtcsaradcreset SAR ADC software reset.
func (r *RegisterSarmeas1ctrl1Type) GetRtcsaradcreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas1ctrl1FieldRtcsaradcresetMask) != 0
}

// SetRtcsaradcreset SAR ADC software reset.
func (r *RegisterSarmeas1ctrl1Type) SetRtcsaradcreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarmeas1ctrl1FieldRtcsaradcresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas1ctrl1FieldRtcsaradcresetMask)
	}
}

const (
	RegisterSarmeas1ctrl1FieldRtcsaradcclkgateenShift = 23
	RegisterSarmeas1ctrl1FieldRtcsaradcclkgateenMask  = 0x800000
)

// GetRtcsaradcclkgateen Enable bit of SAR ADC clock gate.
func (r *RegisterSarmeas1ctrl1Type) GetRtcsaradcclkgateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas1ctrl1FieldRtcsaradcclkgateenMask) != 0
}

// SetRtcsaradcclkgateen Enable bit of SAR ADC clock gate.
func (r *RegisterSarmeas1ctrl1Type) SetRtcsaradcclkgateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarmeas1ctrl1FieldRtcsaradcclkgateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas1ctrl1FieldRtcsaradcclkgateenMask)
	}
}

const (
	RegisterSarmeas1ctrl1FieldForcexpdampShift = 24
	RegisterSarmeas1ctrl1FieldForcexpdampMask  = 0x3000000
)

func (r *RegisterSarmeas1ctrl1Type) GetForcexpdamp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas1ctrl1FieldForcexpdampMask) >> RegisterSarmeas1ctrl1FieldForcexpdampShift)
}

func (r *RegisterSarmeas1ctrl1Type) SetForcexpdamp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas1ctrl1FieldForcexpdampMask)|(uint32(value)<<RegisterSarmeas1ctrl1FieldForcexpdampShift))
}

const (
	RegisterSarmeas1ctrl1FieldAmprstfbforceShift = 26
	RegisterSarmeas1ctrl1FieldAmprstfbforceMask  = 0xc000000
)

func (r *RegisterSarmeas1ctrl1Type) GetAmprstfbforce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas1ctrl1FieldAmprstfbforceMask) >> RegisterSarmeas1ctrl1FieldAmprstfbforceShift)
}

func (r *RegisterSarmeas1ctrl1Type) SetAmprstfbforce(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas1ctrl1FieldAmprstfbforceMask)|(uint32(value)<<RegisterSarmeas1ctrl1FieldAmprstfbforceShift))
}

const (
	RegisterSarmeas1ctrl1FieldAmpshortrefforceShift = 28
	RegisterSarmeas1ctrl1FieldAmpshortrefforceMask  = 0x30000000
)

func (r *RegisterSarmeas1ctrl1Type) GetAmpshortrefforce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas1ctrl1FieldAmpshortrefforceMask) >> RegisterSarmeas1ctrl1FieldAmpshortrefforceShift)
}

func (r *RegisterSarmeas1ctrl1Type) SetAmpshortrefforce(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas1ctrl1FieldAmpshortrefforceMask)|(uint32(value)<<RegisterSarmeas1ctrl1FieldAmpshortrefforceShift))
}

const (
	RegisterSarmeas1ctrl1FieldAmpshortrefgndforceShift = 30
	RegisterSarmeas1ctrl1FieldAmpshortrefgndforceMask  = 0xc0000000
)

func (r *RegisterSarmeas1ctrl1Type) GetAmpshortrefgndforce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas1ctrl1FieldAmpshortrefgndforceMask) >> RegisterSarmeas1ctrl1FieldAmpshortrefgndforceShift)
}

func (r *RegisterSarmeas1ctrl1Type) SetAmpshortrefgndforce(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas1ctrl1FieldAmpshortrefgndforceMask)|(uint32(value)<<RegisterSarmeas1ctrl1FieldAmpshortrefgndforceShift))
}

// RegisterSarmeas1ctrl2Type Control RTC ADC1 conversion and status
type RegisterSarmeas1ctrl2Type uint32

func (r *RegisterSarmeas1ctrl2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarmeas1ctrl2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarmeas1ctrl2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarmeas1ctrl2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarmeas1ctrl2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarmeas1ctrl2FieldMeas1datasarShift = 0
	RegisterSarmeas1ctrl2FieldMeas1datasarMask  = 0xffff
)

// GetMeas1datasar SAR ADC1 data
func (r *RegisterSarmeas1ctrl2Type) GetMeas1datasar() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas1ctrl2FieldMeas1datasarMask) >> RegisterSarmeas1ctrl2FieldMeas1datasarShift)
}

const (
	RegisterSarmeas1ctrl2FieldMeas1donesarShift = 16
	RegisterSarmeas1ctrl2FieldMeas1donesarMask  = 0x10000
)

// GetMeas1donesar Indicate SAR ADC1 conversion is done.
func (r *RegisterSarmeas1ctrl2Type) GetMeas1donesar() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas1ctrl2FieldMeas1donesarMask) != 0
}

const (
	RegisterSarmeas1ctrl2FieldMeas1startsarShift = 17
	RegisterSarmeas1ctrl2FieldMeas1startsarMask  = 0x20000
)

// GetMeas1startsar SAR ADC1 controller (in RTC) starts conversion, active only when SENS_MEAS1_START_FORCE = 1.
func (r *RegisterSarmeas1ctrl2Type) GetMeas1startsar() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas1ctrl2FieldMeas1startsarMask) != 0
}

// SetMeas1startsar SAR ADC1 controller (in RTC) starts conversion, active only when SENS_MEAS1_START_FORCE = 1.
func (r *RegisterSarmeas1ctrl2Type) SetMeas1startsar(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarmeas1ctrl2FieldMeas1startsarMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas1ctrl2FieldMeas1startsarMask)
	}
}

const (
	RegisterSarmeas1ctrl2FieldMeas1startforceShift = 18
	RegisterSarmeas1ctrl2FieldMeas1startforceMask  = 0x40000
)

// GetMeas1startforce 1: SAR ADC1 controller (in RTC) is started by software. 0: SAR ADC1 controller is started by ULP coprocessor.
func (r *RegisterSarmeas1ctrl2Type) GetMeas1startforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas1ctrl2FieldMeas1startforceMask) != 0
}

// SetMeas1startforce 1: SAR ADC1 controller (in RTC) is started by software. 0: SAR ADC1 controller is started by ULP coprocessor.
func (r *RegisterSarmeas1ctrl2Type) SetMeas1startforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarmeas1ctrl2FieldMeas1startforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas1ctrl2FieldMeas1startforceMask)
	}
}

const (
	RegisterSarmeas1ctrl2FieldSar1enpadShift = 19
	RegisterSarmeas1ctrl2FieldSar1enpadMask  = 0x7ff80000
)

// GetSar1enpad SAR ADC1 pad enable bitmap, active only when SENS_SAR1_EN_PAD_FORCE = 1.
func (r *RegisterSarmeas1ctrl2Type) GetSar1enpad() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas1ctrl2FieldSar1enpadMask) >> RegisterSarmeas1ctrl2FieldSar1enpadShift)
}

// SetSar1enpad SAR ADC1 pad enable bitmap, active only when SENS_SAR1_EN_PAD_FORCE = 1.
func (r *RegisterSarmeas1ctrl2Type) SetSar1enpad(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas1ctrl2FieldSar1enpadMask)|(uint32(value)<<RegisterSarmeas1ctrl2FieldSar1enpadShift))
}

const (
	RegisterSarmeas1ctrl2FieldSar1enpadforceShift = 31
	RegisterSarmeas1ctrl2FieldSar1enpadforceMask  = 0x80000000
)

// GetSar1enpadforce 1: SAR ADC1 pad enable bitmap is controlled by software. 0: SAR ADC1 pad enable bitmap is controlled by ULP coprocessor.
func (r *RegisterSarmeas1ctrl2Type) GetSar1enpadforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas1ctrl2FieldSar1enpadforceMask) != 0
}

// SetSar1enpadforce 1: SAR ADC1 pad enable bitmap is controlled by software. 0: SAR ADC1 pad enable bitmap is controlled by ULP coprocessor.
func (r *RegisterSarmeas1ctrl2Type) SetSar1enpadforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarmeas1ctrl2FieldSar1enpadforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas1ctrl2FieldSar1enpadforceMask)
	}
}

// RegisterSarmeas1muxType Select the controller for SAR ADC1
type RegisterSarmeas1muxType uint32

func (r *RegisterSarmeas1muxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarmeas1muxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarmeas1muxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarmeas1muxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarmeas1muxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarmeas1muxFieldSar1digforceShift = 31
	RegisterSarmeas1muxFieldSar1digforceMask  = 0x80000000
)

// GetSar1digforce 1: SAR ADC1 controlled by DIG ADC1 CTRL
func (r *RegisterSarmeas1muxType) GetSar1digforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas1muxFieldSar1digforceMask) != 0
}

// SetSar1digforce 1: SAR ADC1 controlled by DIG ADC1 CTRL
func (r *RegisterSarmeas1muxType) SetSar1digforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarmeas1muxFieldSar1digforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas1muxFieldSar1digforceMask)
	}
}

// RegisterSaratten1Type Configure SAR ADC1 attenuation
type RegisterSaratten1Type uint32

func (r *RegisterSaratten1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSaratten1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSaratten1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSaratten1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSaratten1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSaratten1FieldSar1attenShift = 0
	RegisterSaratten1FieldSar1attenMask  = 0xffffffff
)

// GetSar1atten 2-bit attenuation for each pad. [1:0] is used for channel 0, [3:2] is used for channel 1, etc.
func (r *RegisterSaratten1Type) GetSar1atten() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSaratten1FieldSar1attenMask) >> RegisterSaratten1FieldSar1attenShift)
}

// SetSar1atten 2-bit attenuation for each pad. [1:0] is used for channel 0, [3:2] is used for channel 1, etc.
func (r *RegisterSaratten1Type) SetSar1atten(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSaratten1FieldSar1attenMask)|(uint32(value)<<RegisterSaratten1FieldSar1attenShift))
}

// RegisterSarampctrl1Type AMP control
type RegisterSarampctrl1Type uint32

func (r *RegisterSarampctrl1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarampctrl1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarampctrl1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarampctrl1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarampctrl1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarampctrl1FieldSarampwait1Shift = 0
	RegisterSarampctrl1FieldSarampwait1Mask  = 0xffff
)

func (r *RegisterSarampctrl1Type) GetSarampwait1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarampctrl1FieldSarampwait1Mask) >> RegisterSarampctrl1FieldSarampwait1Shift)
}

func (r *RegisterSarampctrl1Type) SetSarampwait1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarampctrl1FieldSarampwait1Mask)|(uint32(value)<<RegisterSarampctrl1FieldSarampwait1Shift))
}

const (
	RegisterSarampctrl1FieldSarampwait2Shift = 16
	RegisterSarampctrl1FieldSarampwait2Mask  = 0xffff0000
)

func (r *RegisterSarampctrl1Type) GetSarampwait2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarampctrl1FieldSarampwait2Mask) >> RegisterSarampctrl1FieldSarampwait2Shift)
}

func (r *RegisterSarampctrl1Type) SetSarampwait2(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarampctrl1FieldSarampwait2Mask)|(uint32(value)<<RegisterSarampctrl1FieldSarampwait2Shift))
}

// RegisterSarampctrl2Type AMP control
type RegisterSarampctrl2Type uint32

func (r *RegisterSarampctrl2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarampctrl2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarampctrl2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarampctrl2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarampctrl2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarampctrl2FieldSar1dacxpdfsmidleShift = 0
	RegisterSarampctrl2FieldSar1dacxpdfsmidleMask  = 0x1
)

func (r *RegisterSarampctrl2Type) GetSar1dacxpdfsmidle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarampctrl2FieldSar1dacxpdfsmidleMask) != 0
}

func (r *RegisterSarampctrl2Type) SetSar1dacxpdfsmidle(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarampctrl2FieldSar1dacxpdfsmidleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarampctrl2FieldSar1dacxpdfsmidleMask)
	}
}

const (
	RegisterSarampctrl2FieldXpdsarampfsmidleShift = 1
	RegisterSarampctrl2FieldXpdsarampfsmidleMask  = 0x2
)

func (r *RegisterSarampctrl2Type) GetXpdsarampfsmidle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarampctrl2FieldXpdsarampfsmidleMask) != 0
}

func (r *RegisterSarampctrl2Type) SetXpdsarampfsmidle(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarampctrl2FieldXpdsarampfsmidleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarampctrl2FieldXpdsarampfsmidleMask)
	}
}

const (
	RegisterSarampctrl2FieldAmprstfbfsmidleShift = 2
	RegisterSarampctrl2FieldAmprstfbfsmidleMask  = 0x4
)

func (r *RegisterSarampctrl2Type) GetAmprstfbfsmidle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarampctrl2FieldAmprstfbfsmidleMask) != 0
}

func (r *RegisterSarampctrl2Type) SetAmprstfbfsmidle(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarampctrl2FieldAmprstfbfsmidleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarampctrl2FieldAmprstfbfsmidleMask)
	}
}

const (
	RegisterSarampctrl2FieldAmpshortreffsmidleShift = 3
	RegisterSarampctrl2FieldAmpshortreffsmidleMask  = 0x8
)

func (r *RegisterSarampctrl2Type) GetAmpshortreffsmidle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarampctrl2FieldAmpshortreffsmidleMask) != 0
}

func (r *RegisterSarampctrl2Type) SetAmpshortreffsmidle(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarampctrl2FieldAmpshortreffsmidleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarampctrl2FieldAmpshortreffsmidleMask)
	}
}

const (
	RegisterSarampctrl2FieldAmpshortrefgndfsmidleShift = 4
	RegisterSarampctrl2FieldAmpshortrefgndfsmidleMask  = 0x10
)

func (r *RegisterSarampctrl2Type) GetAmpshortrefgndfsmidle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarampctrl2FieldAmpshortrefgndfsmidleMask) != 0
}

func (r *RegisterSarampctrl2Type) SetAmpshortrefgndfsmidle(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarampctrl2FieldAmpshortrefgndfsmidleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarampctrl2FieldAmpshortrefgndfsmidleMask)
	}
}

const (
	RegisterSarampctrl2FieldXpdsarfsmidleShift = 5
	RegisterSarampctrl2FieldXpdsarfsmidleMask  = 0x20
)

func (r *RegisterSarampctrl2Type) GetXpdsarfsmidle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarampctrl2FieldXpdsarfsmidleMask) != 0
}

func (r *RegisterSarampctrl2Type) SetXpdsarfsmidle(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarampctrl2FieldXpdsarfsmidleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarampctrl2FieldXpdsarfsmidleMask)
	}
}

const (
	RegisterSarampctrl2FieldSarrstbfsmidleShift = 6
	RegisterSarampctrl2FieldSarrstbfsmidleMask  = 0x40
)

func (r *RegisterSarampctrl2Type) GetSarrstbfsmidle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarampctrl2FieldSarrstbfsmidleMask) != 0
}

func (r *RegisterSarampctrl2Type) SetSarrstbfsmidle(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarampctrl2FieldSarrstbfsmidleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarampctrl2FieldSarrstbfsmidleMask)
	}
}

const (
	RegisterSarampctrl2FieldSarampwait3Shift = 16
	RegisterSarampctrl2FieldSarampwait3Mask  = 0xffff0000
)

func (r *RegisterSarampctrl2Type) GetSarampwait3() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarampctrl2FieldSarampwait3Mask) >> RegisterSarampctrl2FieldSarampwait3Shift)
}

func (r *RegisterSarampctrl2Type) SetSarampwait3(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarampctrl2FieldSarampwait3Mask)|(uint32(value)<<RegisterSarampctrl2FieldSarampwait3Shift))
}

// RegisterSarampctrl3Type AMP control register
type RegisterSarampctrl3Type uint32

func (r *RegisterSarampctrl3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarampctrl3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarampctrl3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarampctrl3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarampctrl3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarampctrl3FieldSar1dacxpdfsmShift = 0
	RegisterSarampctrl3FieldSar1dacxpdfsmMask  = 0xf
)

// GetSar1dacxpdfsm Control of DAC. 4’b0010: disable DAC. 4’b0000: power up DAC by FSM. 4’b0011: power up DAC by software.
func (r *RegisterSarampctrl3Type) GetSar1dacxpdfsm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarampctrl3FieldSar1dacxpdfsmMask) >> RegisterSarampctrl3FieldSar1dacxpdfsmShift)
}

// SetSar1dacxpdfsm Control of DAC. 4’b0010: disable DAC. 4’b0000: power up DAC by FSM. 4’b0011: power up DAC by software.
func (r *RegisterSarampctrl3Type) SetSar1dacxpdfsm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarampctrl3FieldSar1dacxpdfsmMask)|(uint32(value)<<RegisterSarampctrl3FieldSar1dacxpdfsmShift))
}

const (
	RegisterSarampctrl3FieldXpdsarampfsmShift = 4
	RegisterSarampctrl3FieldXpdsarampfsmMask  = 0xf0
)

func (r *RegisterSarampctrl3Type) GetXpdsarampfsm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarampctrl3FieldXpdsarampfsmMask) >> RegisterSarampctrl3FieldXpdsarampfsmShift)
}

func (r *RegisterSarampctrl3Type) SetXpdsarampfsm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarampctrl3FieldXpdsarampfsmMask)|(uint32(value)<<RegisterSarampctrl3FieldXpdsarampfsmShift))
}

const (
	RegisterSarampctrl3FieldAmprstfbfsmShift = 8
	RegisterSarampctrl3FieldAmprstfbfsmMask  = 0xf00
)

func (r *RegisterSarampctrl3Type) GetAmprstfbfsm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarampctrl3FieldAmprstfbfsmMask) >> RegisterSarampctrl3FieldAmprstfbfsmShift)
}

func (r *RegisterSarampctrl3Type) SetAmprstfbfsm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarampctrl3FieldAmprstfbfsmMask)|(uint32(value)<<RegisterSarampctrl3FieldAmprstfbfsmShift))
}

const (
	RegisterSarampctrl3FieldAmpshortreffsmShift = 12
	RegisterSarampctrl3FieldAmpshortreffsmMask  = 0xf000
)

func (r *RegisterSarampctrl3Type) GetAmpshortreffsm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarampctrl3FieldAmpshortreffsmMask) >> RegisterSarampctrl3FieldAmpshortreffsmShift)
}

func (r *RegisterSarampctrl3Type) SetAmpshortreffsm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarampctrl3FieldAmpshortreffsmMask)|(uint32(value)<<RegisterSarampctrl3FieldAmpshortreffsmShift))
}

const (
	RegisterSarampctrl3FieldAmpshortrefgndfsmShift = 16
	RegisterSarampctrl3FieldAmpshortrefgndfsmMask  = 0xf0000
)

func (r *RegisterSarampctrl3Type) GetAmpshortrefgndfsm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarampctrl3FieldAmpshortrefgndfsmMask) >> RegisterSarampctrl3FieldAmpshortrefgndfsmShift)
}

func (r *RegisterSarampctrl3Type) SetAmpshortrefgndfsm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarampctrl3FieldAmpshortrefgndfsmMask)|(uint32(value)<<RegisterSarampctrl3FieldAmpshortrefgndfsmShift))
}

const (
	RegisterSarampctrl3FieldXpdsarfsmShift = 20
	RegisterSarampctrl3FieldXpdsarfsmMask  = 0xf00000
)

func (r *RegisterSarampctrl3Type) GetXpdsarfsm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarampctrl3FieldXpdsarfsmMask) >> RegisterSarampctrl3FieldXpdsarfsmShift)
}

func (r *RegisterSarampctrl3Type) SetXpdsarfsm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarampctrl3FieldXpdsarfsmMask)|(uint32(value)<<RegisterSarampctrl3FieldXpdsarfsmShift))
}

const (
	RegisterSarampctrl3FieldSarrstbfsmShift = 24
	RegisterSarampctrl3FieldSarrstbfsmMask  = 0xf000000
)

func (r *RegisterSarampctrl3Type) GetSarrstbfsm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarampctrl3FieldSarrstbfsmMask) >> RegisterSarampctrl3FieldSarrstbfsmShift)
}

func (r *RegisterSarampctrl3Type) SetSarrstbfsm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarampctrl3FieldSarrstbfsmMask)|(uint32(value)<<RegisterSarampctrl3FieldSarrstbfsmShift))
}

// RegisterSarreader2ctrlType RTC ADC2 data and sampling control
type RegisterSarreader2ctrlType uint32

func (r *RegisterSarreader2ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarreader2ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarreader2ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarreader2ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarreader2ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarreader2ctrlFieldSar2clkdivShift = 0
	RegisterSarreader2ctrlFieldSar2clkdivMask  = 0xff
)

// GetSar2clkdiv clock divider
func (r *RegisterSarreader2ctrlType) GetSar2clkdiv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarreader2ctrlFieldSar2clkdivMask) >> RegisterSarreader2ctrlFieldSar2clkdivShift)
}

// SetSar2clkdiv clock divider
func (r *RegisterSarreader2ctrlType) SetSar2clkdiv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarreader2ctrlFieldSar2clkdivMask)|(uint32(value)<<RegisterSarreader2ctrlFieldSar2clkdivShift))
}

const (
	RegisterSarreader2ctrlFieldSar2waitarbcycleShift = 16
	RegisterSarreader2ctrlFieldSar2waitarbcycleMask  = 0x30000
)

// GetSar2waitarbcycle wait arbit stable after sar_done
func (r *RegisterSarreader2ctrlType) GetSar2waitarbcycle() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarreader2ctrlFieldSar2waitarbcycleMask) >> RegisterSarreader2ctrlFieldSar2waitarbcycleShift)
}

// SetSar2waitarbcycle wait arbit stable after sar_done
func (r *RegisterSarreader2ctrlType) SetSar2waitarbcycle(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarreader2ctrlFieldSar2waitarbcycleMask)|(uint32(value)<<RegisterSarreader2ctrlFieldSar2waitarbcycleShift))
}

const (
	RegisterSarreader2ctrlFieldSar2clkgatedShift = 18
	RegisterSarreader2ctrlFieldSar2clkgatedMask  = 0x40000
)

func (r *RegisterSarreader2ctrlType) GetSar2clkgated() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarreader2ctrlFieldSar2clkgatedMask) != 0
}

func (r *RegisterSarreader2ctrlType) SetSar2clkgated(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarreader2ctrlFieldSar2clkgatedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarreader2ctrlFieldSar2clkgatedMask)
	}
}

const (
	RegisterSarreader2ctrlFieldSar2samplenumShift = 19
	RegisterSarreader2ctrlFieldSar2samplenumMask  = 0x7f80000
)

func (r *RegisterSarreader2ctrlType) GetSar2samplenum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarreader2ctrlFieldSar2samplenumMask) >> RegisterSarreader2ctrlFieldSar2samplenumShift)
}

func (r *RegisterSarreader2ctrlType) SetSar2samplenum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarreader2ctrlFieldSar2samplenumMask)|(uint32(value)<<RegisterSarreader2ctrlFieldSar2samplenumShift))
}

const (
	RegisterSarreader2ctrlFieldSar2datainvShift = 29
	RegisterSarreader2ctrlFieldSar2datainvMask  = 0x20000000
)

// GetSar2datainv Invert SAR ADC2 data
func (r *RegisterSarreader2ctrlType) GetSar2datainv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarreader2ctrlFieldSar2datainvMask) != 0
}

// SetSar2datainv Invert SAR ADC2 data
func (r *RegisterSarreader2ctrlType) SetSar2datainv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarreader2ctrlFieldSar2datainvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarreader2ctrlFieldSar2datainvMask)
	}
}

const (
	RegisterSarreader2ctrlFieldSar2intenShift = 30
	RegisterSarreader2ctrlFieldSar2intenMask  = 0x40000000
)

// GetSar2inten enable saradc2 to send out interrupt
func (r *RegisterSarreader2ctrlType) GetSar2inten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarreader2ctrlFieldSar2intenMask) != 0
}

// SetSar2inten enable saradc2 to send out interrupt
func (r *RegisterSarreader2ctrlType) SetSar2inten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarreader2ctrlFieldSar2intenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarreader2ctrlFieldSar2intenMask)
	}
}

// RegisterSarreader2statusType saradc2 status for debug
type RegisterSarreader2statusType uint32

func (r *RegisterSarreader2statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarreader2statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarreader2statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarreader2statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarreader2statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarreader2statusFieldSar2readerstatusShift = 0
	RegisterSarreader2statusFieldSar2readerstatusMask  = 0xffffffff
)

func (r *RegisterSarreader2statusType) GetSar2readerstatus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSarreader2statusFieldSar2readerstatusMask) >> RegisterSarreader2statusFieldSar2readerstatusShift)
}

// RegisterSarmeas2ctrl1Type configure rtc saradc2
type RegisterSarmeas2ctrl1Type uint32

func (r *RegisterSarmeas2ctrl1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarmeas2ctrl1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarmeas2ctrl1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarmeas2ctrl1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarmeas2ctrl1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarmeas2ctrl1FieldSar2cntlstateShift = 0
	RegisterSarmeas2ctrl1FieldSar2cntlstateMask  = 0x7
)

// GetSar2cntlstate saradc2_cntl_fsm
func (r *RegisterSarmeas2ctrl1Type) GetSar2cntlstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas2ctrl1FieldSar2cntlstateMask) >> RegisterSarmeas2ctrl1FieldSar2cntlstateShift)
}

const (
	RegisterSarmeas2ctrl1FieldSar2pwdetcalenShift = 3
	RegisterSarmeas2ctrl1FieldSar2pwdetcalenMask  = 0x8
)

// GetSar2pwdetcalen rtc control pwdet enable
func (r *RegisterSarmeas2ctrl1Type) GetSar2pwdetcalen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas2ctrl1FieldSar2pwdetcalenMask) != 0
}

// SetSar2pwdetcalen rtc control pwdet enable
func (r *RegisterSarmeas2ctrl1Type) SetSar2pwdetcalen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarmeas2ctrl1FieldSar2pwdetcalenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas2ctrl1FieldSar2pwdetcalenMask)
	}
}

const (
	RegisterSarmeas2ctrl1FieldSar2pkdetcalenShift = 4
	RegisterSarmeas2ctrl1FieldSar2pkdetcalenMask  = 0x10
)

// GetSar2pkdetcalen rtc control pkdet enable
func (r *RegisterSarmeas2ctrl1Type) GetSar2pkdetcalen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas2ctrl1FieldSar2pkdetcalenMask) != 0
}

// SetSar2pkdetcalen rtc control pkdet enable
func (r *RegisterSarmeas2ctrl1Type) SetSar2pkdetcalen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarmeas2ctrl1FieldSar2pkdetcalenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas2ctrl1FieldSar2pkdetcalenMask)
	}
}

const (
	RegisterSarmeas2ctrl1FieldSar2entestShift = 5
	RegisterSarmeas2ctrl1FieldSar2entestMask  = 0x20
)

// GetSar2entest SAR2_EN_TEST
func (r *RegisterSarmeas2ctrl1Type) GetSar2entest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas2ctrl1FieldSar2entestMask) != 0
}

// SetSar2entest SAR2_EN_TEST
func (r *RegisterSarmeas2ctrl1Type) SetSar2entest(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarmeas2ctrl1FieldSar2entestMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas2ctrl1FieldSar2entestMask)
	}
}

const (
	RegisterSarmeas2ctrl1FieldSar2rstbforceShift = 6
	RegisterSarmeas2ctrl1FieldSar2rstbforceMask  = 0xc0
)

func (r *RegisterSarmeas2ctrl1Type) GetSar2rstbforce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas2ctrl1FieldSar2rstbforceMask) >> RegisterSarmeas2ctrl1FieldSar2rstbforceShift)
}

func (r *RegisterSarmeas2ctrl1Type) SetSar2rstbforce(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas2ctrl1FieldSar2rstbforceMask)|(uint32(value)<<RegisterSarmeas2ctrl1FieldSar2rstbforceShift))
}

const (
	RegisterSarmeas2ctrl1FieldSar2standbywaitShift = 8
	RegisterSarmeas2ctrl1FieldSar2standbywaitMask  = 0xff00
)

func (r *RegisterSarmeas2ctrl1Type) GetSar2standbywait() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas2ctrl1FieldSar2standbywaitMask) >> RegisterSarmeas2ctrl1FieldSar2standbywaitShift)
}

func (r *RegisterSarmeas2ctrl1Type) SetSar2standbywait(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas2ctrl1FieldSar2standbywaitMask)|(uint32(value)<<RegisterSarmeas2ctrl1FieldSar2standbywaitShift))
}

const (
	RegisterSarmeas2ctrl1FieldSar2rstbwaitShift = 16
	RegisterSarmeas2ctrl1FieldSar2rstbwaitMask  = 0xff0000
)

func (r *RegisterSarmeas2ctrl1Type) GetSar2rstbwait() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas2ctrl1FieldSar2rstbwaitMask) >> RegisterSarmeas2ctrl1FieldSar2rstbwaitShift)
}

func (r *RegisterSarmeas2ctrl1Type) SetSar2rstbwait(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas2ctrl1FieldSar2rstbwaitMask)|(uint32(value)<<RegisterSarmeas2ctrl1FieldSar2rstbwaitShift))
}

const (
	RegisterSarmeas2ctrl1FieldSar2xpdwaitShift = 24
	RegisterSarmeas2ctrl1FieldSar2xpdwaitMask  = 0xff000000
)

func (r *RegisterSarmeas2ctrl1Type) GetSar2xpdwait() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas2ctrl1FieldSar2xpdwaitMask) >> RegisterSarmeas2ctrl1FieldSar2xpdwaitShift)
}

func (r *RegisterSarmeas2ctrl1Type) SetSar2xpdwait(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas2ctrl1FieldSar2xpdwaitMask)|(uint32(value)<<RegisterSarmeas2ctrl1FieldSar2xpdwaitShift))
}

// RegisterSarmeas2ctrl2Type Control RTC ADC2 conversion and status
type RegisterSarmeas2ctrl2Type uint32

func (r *RegisterSarmeas2ctrl2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarmeas2ctrl2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarmeas2ctrl2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarmeas2ctrl2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarmeas2ctrl2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarmeas2ctrl2FieldMeas2datasarShift = 0
	RegisterSarmeas2ctrl2FieldMeas2datasarMask  = 0xffff
)

// GetMeas2datasar SAR ADC2 data.
func (r *RegisterSarmeas2ctrl2Type) GetMeas2datasar() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas2ctrl2FieldMeas2datasarMask) >> RegisterSarmeas2ctrl2FieldMeas2datasarShift)
}

const (
	RegisterSarmeas2ctrl2FieldMeas2donesarShift = 16
	RegisterSarmeas2ctrl2FieldMeas2donesarMask  = 0x10000
)

// GetMeas2donesar Indicate SAR ADC2 conversion is done.
func (r *RegisterSarmeas2ctrl2Type) GetMeas2donesar() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas2ctrl2FieldMeas2donesarMask) != 0
}

const (
	RegisterSarmeas2ctrl2FieldMeas2startsarShift = 17
	RegisterSarmeas2ctrl2FieldMeas2startsarMask  = 0x20000
)

// GetMeas2startsar SAR ADC2 controller (in RTC) starts conversion, active only when SENS_MEAS2_START_FORCE = 1.
func (r *RegisterSarmeas2ctrl2Type) GetMeas2startsar() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas2ctrl2FieldMeas2startsarMask) != 0
}

// SetMeas2startsar SAR ADC2 controller (in RTC) starts conversion, active only when SENS_MEAS2_START_FORCE = 1.
func (r *RegisterSarmeas2ctrl2Type) SetMeas2startsar(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarmeas2ctrl2FieldMeas2startsarMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas2ctrl2FieldMeas2startsarMask)
	}
}

const (
	RegisterSarmeas2ctrl2FieldMeas2startforceShift = 18
	RegisterSarmeas2ctrl2FieldMeas2startforceMask  = 0x40000
)

// GetMeas2startforce 1: SAR ADC2 controller (in RTC) is started by software. 0: SAR ADC2 controller is started by ULP coprocessor.
func (r *RegisterSarmeas2ctrl2Type) GetMeas2startforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas2ctrl2FieldMeas2startforceMask) != 0
}

// SetMeas2startforce 1: SAR ADC2 controller (in RTC) is started by software. 0: SAR ADC2 controller is started by ULP coprocessor.
func (r *RegisterSarmeas2ctrl2Type) SetMeas2startforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarmeas2ctrl2FieldMeas2startforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas2ctrl2FieldMeas2startforceMask)
	}
}

const (
	RegisterSarmeas2ctrl2FieldSar2enpadShift = 19
	RegisterSarmeas2ctrl2FieldSar2enpadMask  = 0x7ff80000
)

// GetSar2enpad SAR ADC2 pad enable bitmap, active only whenSENS_SAR2_EN_PAD_FORCE = 1.
func (r *RegisterSarmeas2ctrl2Type) GetSar2enpad() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas2ctrl2FieldSar2enpadMask) >> RegisterSarmeas2ctrl2FieldSar2enpadShift)
}

// SetSar2enpad SAR ADC2 pad enable bitmap, active only whenSENS_SAR2_EN_PAD_FORCE = 1.
func (r *RegisterSarmeas2ctrl2Type) SetSar2enpad(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas2ctrl2FieldSar2enpadMask)|(uint32(value)<<RegisterSarmeas2ctrl2FieldSar2enpadShift))
}

const (
	RegisterSarmeas2ctrl2FieldSar2enpadforceShift = 31
	RegisterSarmeas2ctrl2FieldSar2enpadforceMask  = 0x80000000
)

// GetSar2enpadforce 1: SAR ADC2 pad enable bitmap is controlled by software. 0: SAR ADC2 pad enable bitmap is controlled by ULP coprocessor.
func (r *RegisterSarmeas2ctrl2Type) GetSar2enpadforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas2ctrl2FieldSar2enpadforceMask) != 0
}

// SetSar2enpadforce 1: SAR ADC2 pad enable bitmap is controlled by software. 0: SAR ADC2 pad enable bitmap is controlled by ULP coprocessor.
func (r *RegisterSarmeas2ctrl2Type) SetSar2enpadforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarmeas2ctrl2FieldSar2enpadforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas2ctrl2FieldSar2enpadforceMask)
	}
}

// RegisterSarmeas2muxType Select the controller for SAR ADC2
type RegisterSarmeas2muxType uint32

func (r *RegisterSarmeas2muxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarmeas2muxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarmeas2muxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarmeas2muxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarmeas2muxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarmeas2muxFieldSar2pwdetcctShift = 28
	RegisterSarmeas2muxFieldSar2pwdetcctMask  = 0x70000000
)

// GetSar2pwdetcct SAR2_PWDET_CCT, PA power detector capacitance tuning.
func (r *RegisterSarmeas2muxType) GetSar2pwdetcct() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas2muxFieldSar2pwdetcctMask) >> RegisterSarmeas2muxFieldSar2pwdetcctShift)
}

// SetSar2pwdetcct SAR2_PWDET_CCT, PA power detector capacitance tuning.
func (r *RegisterSarmeas2muxType) SetSar2pwdetcct(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas2muxFieldSar2pwdetcctMask)|(uint32(value)<<RegisterSarmeas2muxFieldSar2pwdetcctShift))
}

const (
	RegisterSarmeas2muxFieldSar2rtcforceShift = 31
	RegisterSarmeas2muxFieldSar2rtcforceMask  = 0x80000000
)

// GetSar2rtcforce In sleep, force to use RTC to control ADC.
func (r *RegisterSarmeas2muxType) GetSar2rtcforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas2muxFieldSar2rtcforceMask) != 0
}

// SetSar2rtcforce In sleep, force to use RTC to control ADC.
func (r *RegisterSarmeas2muxType) SetSar2rtcforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarmeas2muxFieldSar2rtcforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas2muxFieldSar2rtcforceMask)
	}
}

// RegisterSaratten2Type Configure SAR ADC2 attenuation
type RegisterSaratten2Type uint32

func (r *RegisterSaratten2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSaratten2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSaratten2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSaratten2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSaratten2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSaratten2FieldSar2attenShift = 0
	RegisterSaratten2FieldSar2attenMask  = 0xffffffff
)

// GetSar2atten 2-bit attenuation for each pad. [1:0] is used for channel 0, [3:2] is used for channel 1, etc.
func (r *RegisterSaratten2Type) GetSar2atten() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSaratten2FieldSar2attenMask) >> RegisterSaratten2FieldSar2attenShift)
}

// SetSar2atten 2-bit attenuation for each pad. [1:0] is used for channel 0, [3:2] is used for channel 1, etc.
func (r *RegisterSaratten2Type) SetSar2atten(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSaratten2FieldSar2attenMask)|(uint32(value)<<RegisterSaratten2FieldSar2attenShift))
}

// RegisterSarpowerxpdsarType configure saradc’s power by sw
type RegisterSarpowerxpdsarType uint32

func (r *RegisterSarpowerxpdsarType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarpowerxpdsarType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarpowerxpdsarType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarpowerxpdsarType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarpowerxpdsarType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarpowerxpdsarFieldForcexpdsarShift = 29
	RegisterSarpowerxpdsarFieldForcexpdsarMask  = 0x60000000
)

func (r *RegisterSarpowerxpdsarType) GetForcexpdsar() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarpowerxpdsarFieldForcexpdsarMask) >> RegisterSarpowerxpdsarFieldForcexpdsarShift)
}

func (r *RegisterSarpowerxpdsarType) SetForcexpdsar(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarpowerxpdsarFieldForcexpdsarMask)|(uint32(value)<<RegisterSarpowerxpdsarFieldForcexpdsarShift))
}

const (
	RegisterSarpowerxpdsarFieldSarclkenShift = 31
	RegisterSarpowerxpdsarFieldSarclkenMask  = 0x80000000
)

func (r *RegisterSarpowerxpdsarType) GetSarclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarpowerxpdsarFieldSarclkenMask) != 0
}

func (r *RegisterSarpowerxpdsarType) SetSarclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarpowerxpdsarFieldSarclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarpowerxpdsarFieldSarclkenMask)
	}
}

// RegisterSarslaveaddr1Type Configure slave addresses 0-1 of RTC I2C
type RegisterSarslaveaddr1Type uint32

func (r *RegisterSarslaveaddr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarslaveaddr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarslaveaddr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarslaveaddr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarslaveaddr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarslaveaddr1FieldI2cslaveaddr1Shift = 0
	RegisterSarslaveaddr1FieldI2cslaveaddr1Mask  = 0x7ff
)

// GetI2cslaveaddr1 RTC I2C slave address 1
func (r *RegisterSarslaveaddr1Type) GetI2cslaveaddr1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarslaveaddr1FieldI2cslaveaddr1Mask) >> RegisterSarslaveaddr1FieldI2cslaveaddr1Shift)
}

// SetI2cslaveaddr1 RTC I2C slave address 1
func (r *RegisterSarslaveaddr1Type) SetI2cslaveaddr1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarslaveaddr1FieldI2cslaveaddr1Mask)|(uint32(value)<<RegisterSarslaveaddr1FieldI2cslaveaddr1Shift))
}

const (
	RegisterSarslaveaddr1FieldI2cslaveaddr0Shift = 11
	RegisterSarslaveaddr1FieldI2cslaveaddr0Mask  = 0x3ff800
)

// GetI2cslaveaddr0 RTC I2C slave address 0
func (r *RegisterSarslaveaddr1Type) GetI2cslaveaddr0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarslaveaddr1FieldI2cslaveaddr0Mask) >> RegisterSarslaveaddr1FieldI2cslaveaddr0Shift)
}

// SetI2cslaveaddr0 RTC I2C slave address 0
func (r *RegisterSarslaveaddr1Type) SetI2cslaveaddr0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarslaveaddr1FieldI2cslaveaddr0Mask)|(uint32(value)<<RegisterSarslaveaddr1FieldI2cslaveaddr0Shift))
}

const (
	RegisterSarslaveaddr1FieldMeasstatusShift = 22
	RegisterSarslaveaddr1FieldMeasstatusMask  = 0x3fc00000
)

func (r *RegisterSarslaveaddr1Type) GetMeasstatus() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarslaveaddr1FieldMeasstatusMask) >> RegisterSarslaveaddr1FieldMeasstatusShift)
}

// RegisterSarslaveaddr2Type Configure slave addresses 2-3 of RTC I2C
type RegisterSarslaveaddr2Type uint32

func (r *RegisterSarslaveaddr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarslaveaddr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarslaveaddr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarslaveaddr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarslaveaddr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarslaveaddr2FieldI2cslaveaddr3Shift = 0
	RegisterSarslaveaddr2FieldI2cslaveaddr3Mask  = 0x7ff
)

// GetI2cslaveaddr3 RTC I2C slave address 3
func (r *RegisterSarslaveaddr2Type) GetI2cslaveaddr3() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarslaveaddr2FieldI2cslaveaddr3Mask) >> RegisterSarslaveaddr2FieldI2cslaveaddr3Shift)
}

// SetI2cslaveaddr3 RTC I2C slave address 3
func (r *RegisterSarslaveaddr2Type) SetI2cslaveaddr3(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarslaveaddr2FieldI2cslaveaddr3Mask)|(uint32(value)<<RegisterSarslaveaddr2FieldI2cslaveaddr3Shift))
}

const (
	RegisterSarslaveaddr2FieldI2cslaveaddr2Shift = 11
	RegisterSarslaveaddr2FieldI2cslaveaddr2Mask  = 0x3ff800
)

// GetI2cslaveaddr2 RTC I2C slave address 2
func (r *RegisterSarslaveaddr2Type) GetI2cslaveaddr2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarslaveaddr2FieldI2cslaveaddr2Mask) >> RegisterSarslaveaddr2FieldI2cslaveaddr2Shift)
}

// SetI2cslaveaddr2 RTC I2C slave address 2
func (r *RegisterSarslaveaddr2Type) SetI2cslaveaddr2(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarslaveaddr2FieldI2cslaveaddr2Mask)|(uint32(value)<<RegisterSarslaveaddr2FieldI2cslaveaddr2Shift))
}

// RegisterSarslaveaddr3Type Configure slave addresses 4-5 of RTC I2C
type RegisterSarslaveaddr3Type uint32

func (r *RegisterSarslaveaddr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarslaveaddr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarslaveaddr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarslaveaddr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarslaveaddr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarslaveaddr3FieldI2cslaveaddr5Shift = 0
	RegisterSarslaveaddr3FieldI2cslaveaddr5Mask  = 0x7ff
)

// GetI2cslaveaddr5 RTC I2C slave address 5
func (r *RegisterSarslaveaddr3Type) GetI2cslaveaddr5() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarslaveaddr3FieldI2cslaveaddr5Mask) >> RegisterSarslaveaddr3FieldI2cslaveaddr5Shift)
}

// SetI2cslaveaddr5 RTC I2C slave address 5
func (r *RegisterSarslaveaddr3Type) SetI2cslaveaddr5(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarslaveaddr3FieldI2cslaveaddr5Mask)|(uint32(value)<<RegisterSarslaveaddr3FieldI2cslaveaddr5Shift))
}

const (
	RegisterSarslaveaddr3FieldI2cslaveaddr4Shift = 11
	RegisterSarslaveaddr3FieldI2cslaveaddr4Mask  = 0x3ff800
)

// GetI2cslaveaddr4 RTC I2C slave address 4
func (r *RegisterSarslaveaddr3Type) GetI2cslaveaddr4() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarslaveaddr3FieldI2cslaveaddr4Mask) >> RegisterSarslaveaddr3FieldI2cslaveaddr4Shift)
}

// SetI2cslaveaddr4 RTC I2C slave address 4
func (r *RegisterSarslaveaddr3Type) SetI2cslaveaddr4(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarslaveaddr3FieldI2cslaveaddr4Mask)|(uint32(value)<<RegisterSarslaveaddr3FieldI2cslaveaddr4Shift))
}

// RegisterSarslaveaddr4Type Configure slave addresses 6-7 of RTC I2C
type RegisterSarslaveaddr4Type uint32

func (r *RegisterSarslaveaddr4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarslaveaddr4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarslaveaddr4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarslaveaddr4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarslaveaddr4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarslaveaddr4FieldI2cslaveaddr7Shift = 0
	RegisterSarslaveaddr4FieldI2cslaveaddr7Mask  = 0x7ff
)

// GetI2cslaveaddr7 RTC I2C slave address 7
func (r *RegisterSarslaveaddr4Type) GetI2cslaveaddr7() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarslaveaddr4FieldI2cslaveaddr7Mask) >> RegisterSarslaveaddr4FieldI2cslaveaddr7Shift)
}

// SetI2cslaveaddr7 RTC I2C slave address 7
func (r *RegisterSarslaveaddr4Type) SetI2cslaveaddr7(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarslaveaddr4FieldI2cslaveaddr7Mask)|(uint32(value)<<RegisterSarslaveaddr4FieldI2cslaveaddr7Shift))
}

const (
	RegisterSarslaveaddr4FieldI2cslaveaddr6Shift = 11
	RegisterSarslaveaddr4FieldI2cslaveaddr6Mask  = 0x3ff800
)

// GetI2cslaveaddr6 RTC I2C slave address 6
func (r *RegisterSarslaveaddr4Type) GetI2cslaveaddr6() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarslaveaddr4FieldI2cslaveaddr6Mask) >> RegisterSarslaveaddr4FieldI2cslaveaddr6Shift)
}

// SetI2cslaveaddr6 RTC I2C slave address 6
func (r *RegisterSarslaveaddr4Type) SetI2cslaveaddr6(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarslaveaddr4FieldI2cslaveaddr6Mask)|(uint32(value)<<RegisterSarslaveaddr4FieldI2cslaveaddr6Shift))
}

// RegisterSartsensctrlType Temperature sensor data control
type RegisterSartsensctrlType uint32

func (r *RegisterSartsensctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartsensctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartsensctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartsensctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartsensctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartsensctrlFieldTsensoutShift = 0
	RegisterSartsensctrlFieldTsensoutMask  = 0xff
)

// GetTsensout Temperature sensor data out.
func (r *RegisterSartsensctrlType) GetTsensout() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartsensctrlFieldTsensoutMask) >> RegisterSartsensctrlFieldTsensoutShift)
}

const (
	RegisterSartsensctrlFieldTsensreadyShift = 8
	RegisterSartsensctrlFieldTsensreadyMask  = 0x100
)

// GetTsensready Indicate temperature sensor out ready.
func (r *RegisterSartsensctrlType) GetTsensready() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSartsensctrlFieldTsensreadyMask) != 0
}

const (
	RegisterSartsensctrlFieldTsensintenShift = 12
	RegisterSartsensctrlFieldTsensintenMask  = 0x1000
)

// GetTsensinten Enable temperature sensor to send out interrupt.
func (r *RegisterSartsensctrlType) GetTsensinten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSartsensctrlFieldTsensintenMask) != 0
}

// SetTsensinten Enable temperature sensor to send out interrupt.
func (r *RegisterSartsensctrlType) SetTsensinten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSartsensctrlFieldTsensintenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSartsensctrlFieldTsensintenMask)
	}
}

const (
	RegisterSartsensctrlFieldTsensininvShift = 13
	RegisterSartsensctrlFieldTsensininvMask  = 0x2000
)

// GetTsensininv Invert temperature sensor data.
func (r *RegisterSartsensctrlType) GetTsensininv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSartsensctrlFieldTsensininvMask) != 0
}

// SetTsensininv Invert temperature sensor data.
func (r *RegisterSartsensctrlType) SetTsensininv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSartsensctrlFieldTsensininvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSartsensctrlFieldTsensininvMask)
	}
}

const (
	RegisterSartsensctrlFieldTsensclkdivShift = 14
	RegisterSartsensctrlFieldTsensclkdivMask  = 0x3fc000
)

// GetTsensclkdiv Temperature sensor clock divider.
func (r *RegisterSartsensctrlType) GetTsensclkdiv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartsensctrlFieldTsensclkdivMask) >> RegisterSartsensctrlFieldTsensclkdivShift)
}

// SetTsensclkdiv Temperature sensor clock divider.
func (r *RegisterSartsensctrlType) SetTsensclkdiv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartsensctrlFieldTsensclkdivMask)|(uint32(value)<<RegisterSartsensctrlFieldTsensclkdivShift))
}

const (
	RegisterSartsensctrlFieldTsenspowerupShift = 22
	RegisterSartsensctrlFieldTsenspowerupMask  = 0x400000
)

// GetTsenspowerup Temperature sensor power up.
func (r *RegisterSartsensctrlType) GetTsenspowerup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSartsensctrlFieldTsenspowerupMask) != 0
}

// SetTsenspowerup Temperature sensor power up.
func (r *RegisterSartsensctrlType) SetTsenspowerup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSartsensctrlFieldTsenspowerupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSartsensctrlFieldTsenspowerupMask)
	}
}

const (
	RegisterSartsensctrlFieldTsenspowerupforceShift = 23
	RegisterSartsensctrlFieldTsenspowerupforceMask  = 0x800000
)

// GetTsenspowerupforce 1: dump out and power up controlled by software. 0: by FSM.
func (r *RegisterSartsensctrlType) GetTsenspowerupforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSartsensctrlFieldTsenspowerupforceMask) != 0
}

// SetTsenspowerupforce 1: dump out and power up controlled by software. 0: by FSM.
func (r *RegisterSartsensctrlType) SetTsenspowerupforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSartsensctrlFieldTsenspowerupforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSartsensctrlFieldTsenspowerupforceMask)
	}
}

const (
	RegisterSartsensctrlFieldTsensdumpoutShift = 24
	RegisterSartsensctrlFieldTsensdumpoutMask  = 0x1000000
)

// GetTsensdumpout Temperature sensor dump out only active when SENS_TSENS_POWER_UP_FORCE = 1.
func (r *RegisterSartsensctrlType) GetTsensdumpout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSartsensctrlFieldTsensdumpoutMask) != 0
}

// SetTsensdumpout Temperature sensor dump out only active when SENS_TSENS_POWER_UP_FORCE = 1.
func (r *RegisterSartsensctrlType) SetTsensdumpout(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSartsensctrlFieldTsensdumpoutMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSartsensctrlFieldTsensdumpoutMask)
	}
}

// RegisterSartsensctrl2Type Temperature sensor control
type RegisterSartsensctrl2Type uint32

func (r *RegisterSartsensctrl2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartsensctrl2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartsensctrl2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartsensctrl2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartsensctrl2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartsensctrl2FieldTsensxpdwaitShift = 0
	RegisterSartsensctrl2FieldTsensxpdwaitMask  = 0xfff
)

func (r *RegisterSartsensctrl2Type) GetTsensxpdwait() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSartsensctrl2FieldTsensxpdwaitMask) >> RegisterSartsensctrl2FieldTsensxpdwaitShift)
}

func (r *RegisterSartsensctrl2Type) SetTsensxpdwait(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartsensctrl2FieldTsensxpdwaitMask)|(uint32(value)<<RegisterSartsensctrl2FieldTsensxpdwaitShift))
}

const (
	RegisterSartsensctrl2FieldTsensxpdforceShift = 12
	RegisterSartsensctrl2FieldTsensxpdforceMask  = 0x3000
)

func (r *RegisterSartsensctrl2Type) GetTsensxpdforce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartsensctrl2FieldTsensxpdforceMask) >> RegisterSartsensctrl2FieldTsensxpdforceShift)
}

func (r *RegisterSartsensctrl2Type) SetTsensxpdforce(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartsensctrl2FieldTsensxpdforceMask)|(uint32(value)<<RegisterSartsensctrl2FieldTsensxpdforceShift))
}

const (
	RegisterSartsensctrl2FieldTsensclkinvShift = 14
	RegisterSartsensctrl2FieldTsensclkinvMask  = 0x4000
)

func (r *RegisterSartsensctrl2Type) GetTsensclkinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSartsensctrl2FieldTsensclkinvMask) != 0
}

func (r *RegisterSartsensctrl2Type) SetTsensclkinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSartsensctrl2FieldTsensclkinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSartsensctrl2FieldTsensclkinvMask)
	}
}

const (
	RegisterSartsensctrl2FieldTsensclkgateenShift = 15
	RegisterSartsensctrl2FieldTsensclkgateenMask  = 0x8000
)

// GetTsensclkgateen Enable temperature sensor clock.
func (r *RegisterSartsensctrl2Type) GetTsensclkgateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSartsensctrl2FieldTsensclkgateenMask) != 0
}

// SetTsensclkgateen Enable temperature sensor clock.
func (r *RegisterSartsensctrl2Type) SetTsensclkgateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSartsensctrl2FieldTsensclkgateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSartsensctrl2FieldTsensclkgateenMask)
	}
}

const (
	RegisterSartsensctrl2FieldTsensresetShift = 16
	RegisterSartsensctrl2FieldTsensresetMask  = 0x10000
)

// GetTsensreset Reset temperature sensor.
func (r *RegisterSartsensctrl2Type) GetTsensreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSartsensctrl2FieldTsensresetMask) != 0
}

// SetTsensreset Reset temperature sensor.
func (r *RegisterSartsensctrl2Type) SetTsensreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSartsensctrl2FieldTsensresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSartsensctrl2FieldTsensresetMask)
	}
}

// RegisterSari2cctrlType Configure RTC I2C transmission
type RegisterSari2cctrlType uint32

func (r *RegisterSari2cctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSari2cctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSari2cctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSari2cctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSari2cctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSari2cctrlFieldSari2cctrlShift = 0
	RegisterSari2cctrlFieldSari2cctrlMask  = 0xfffffff
)

// GetSari2cctrl RTC I2C control data. Active only when SENS_SAR_I2C_START_FORCE = 1.
func (r *RegisterSari2cctrlType) GetSari2cctrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSari2cctrlFieldSari2cctrlMask) >> RegisterSari2cctrlFieldSari2cctrlShift)
}

// SetSari2cctrl RTC I2C control data. Active only when SENS_SAR_I2C_START_FORCE = 1.
func (r *RegisterSari2cctrlType) SetSari2cctrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSari2cctrlFieldSari2cctrlMask)|(uint32(value)<<RegisterSari2cctrlFieldSari2cctrlShift))
}

const (
	RegisterSari2cctrlFieldSari2cstartShift = 28
	RegisterSari2cctrlFieldSari2cstartMask  = 0x10000000
)

// GetSari2cstart Start RTC I2C. Active only when SENS_SAR_I2C_START_FORCE = 1
func (r *RegisterSari2cctrlType) GetSari2cstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSari2cctrlFieldSari2cstartMask) != 0
}

// SetSari2cstart Start RTC I2C. Active only when SENS_SAR_I2C_START_FORCE = 1
func (r *RegisterSari2cctrlType) SetSari2cstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSari2cctrlFieldSari2cstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSari2cctrlFieldSari2cstartMask)
	}
}

const (
	RegisterSari2cctrlFieldSari2cstartforceShift = 29
	RegisterSari2cctrlFieldSari2cstartforceMask  = 0x20000000
)

// GetSari2cstartforce 0: RTC I2C started by FSM. 1: RTC I2C started by software.
func (r *RegisterSari2cctrlType) GetSari2cstartforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSari2cctrlFieldSari2cstartforceMask) != 0
}

// SetSari2cstartforce 0: RTC I2C started by FSM. 1: RTC I2C started by software.
func (r *RegisterSari2cctrlType) SetSari2cstartforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSari2cctrlFieldSari2cstartforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSari2cctrlFieldSari2cstartforceMask)
	}
}

// RegisterSartouchconfType Touch sensor configuration register
type RegisterSartouchconfType uint32

func (r *RegisterSartouchconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchconfFieldTouchoutenShift = 0
	RegisterSartouchconfFieldTouchoutenMask  = 0x7fff
)

// GetTouchouten Enable touch controller output.
func (r *RegisterSartouchconfType) GetTouchouten() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchconfFieldTouchoutenMask) >> RegisterSartouchconfFieldTouchoutenShift)
}

// SetTouchouten Enable touch controller output.
func (r *RegisterSartouchconfType) SetTouchouten(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchconfFieldTouchoutenMask)|(uint32(value)<<RegisterSartouchconfFieldTouchoutenShift))
}

const (
	RegisterSartouchconfFieldTouchstatusclrShift = 15
	RegisterSartouchconfFieldTouchstatusclrMask  = 0x8000
)

// SetTouchstatusclr Clear all touch active status.
func (r *RegisterSartouchconfType) SetTouchstatusclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSartouchconfFieldTouchstatusclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSartouchconfFieldTouchstatusclrMask)
	}
}

const (
	RegisterSartouchconfFieldTouchdataselShift = 16
	RegisterSartouchconfFieldTouchdataselMask  = 0x30000
)

// GetTouchdatasel 0 and 1: touch_raw_data; 2: base_line; 3: touch_smooth_data.
func (r *RegisterSartouchconfType) GetTouchdatasel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchconfFieldTouchdataselMask) >> RegisterSartouchconfFieldTouchdataselShift)
}

// SetTouchdatasel 0 and 1: touch_raw_data; 2: base_line; 3: touch_smooth_data.
func (r *RegisterSartouchconfType) SetTouchdatasel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchconfFieldTouchdataselMask)|(uint32(value)<<RegisterSartouchconfFieldTouchdataselShift))
}

const (
	RegisterSartouchconfFieldTouchdenoiseendShift = 18
	RegisterSartouchconfFieldTouchdenoiseendMask  = 0x40000
)

// GetTouchdenoiseend Touch denoise done.
func (r *RegisterSartouchconfType) GetTouchdenoiseend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSartouchconfFieldTouchdenoiseendMask) != 0
}

const (
	RegisterSartouchconfFieldTouchunitendShift = 19
	RegisterSartouchconfFieldTouchunitendMask  = 0x80000
)

// GetTouchunitend Indicate the completion of sampling.
func (r *RegisterSartouchconfType) GetTouchunitend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSartouchconfFieldTouchunitendMask) != 0
}

const (
	RegisterSartouchconfFieldTouchapproachpad2Shift = 20
	RegisterSartouchconfFieldTouchapproachpad2Mask  = 0xf00000
)

// GetTouchapproachpad2 Indicate which pad is selected as proximity pad2
func (r *RegisterSartouchconfType) GetTouchapproachpad2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchconfFieldTouchapproachpad2Mask) >> RegisterSartouchconfFieldTouchapproachpad2Shift)
}

// SetTouchapproachpad2 Indicate which pad is selected as proximity pad2
func (r *RegisterSartouchconfType) SetTouchapproachpad2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchconfFieldTouchapproachpad2Mask)|(uint32(value)<<RegisterSartouchconfFieldTouchapproachpad2Shift))
}

const (
	RegisterSartouchconfFieldTouchapproachpad1Shift = 24
	RegisterSartouchconfFieldTouchapproachpad1Mask  = 0xf000000
)

// GetTouchapproachpad1 Indicate which pad is selected as proximity pad1
func (r *RegisterSartouchconfType) GetTouchapproachpad1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchconfFieldTouchapproachpad1Mask) >> RegisterSartouchconfFieldTouchapproachpad1Shift)
}

// SetTouchapproachpad1 Indicate which pad is selected as proximity pad1
func (r *RegisterSartouchconfType) SetTouchapproachpad1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchconfFieldTouchapproachpad1Mask)|(uint32(value)<<RegisterSartouchconfFieldTouchapproachpad1Shift))
}

const (
	RegisterSartouchconfFieldTouchapproachpad0Shift = 28
	RegisterSartouchconfFieldTouchapproachpad0Mask  = 0xf0000000
)

// GetTouchapproachpad0 Indicate which pad is selected as proximity pad0
func (r *RegisterSartouchconfType) GetTouchapproachpad0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchconfFieldTouchapproachpad0Mask) >> RegisterSartouchconfFieldTouchapproachpad0Shift)
}

// SetTouchapproachpad0 Indicate which pad is selected as proximity pad0
func (r *RegisterSartouchconfType) SetTouchapproachpad0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchconfFieldTouchapproachpad0Mask)|(uint32(value)<<RegisterSartouchconfFieldTouchapproachpad0Shift))
}

// RegisterSartouchthres1Type Finger threshold for touch pad 1
type RegisterSartouchthres1Type uint32

func (r *RegisterSartouchthres1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchthres1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchthres1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchthres1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchthres1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchthres1FieldTouchoutth1Shift = 0
	RegisterSartouchthres1FieldTouchoutth1Mask  = 0x3fffff
)

// GetTouchoutth1 Finger threshold for touch pad 1
func (r *RegisterSartouchthres1Type) GetTouchoutth1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchthres1FieldTouchoutth1Mask) >> RegisterSartouchthres1FieldTouchoutth1Shift)
}

// SetTouchoutth1 Finger threshold for touch pad 1
func (r *RegisterSartouchthres1Type) SetTouchoutth1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchthres1FieldTouchoutth1Mask)|(uint32(value)<<RegisterSartouchthres1FieldTouchoutth1Shift))
}

// RegisterSartouchthres2Type Finger threshold for touch pad 2
type RegisterSartouchthres2Type uint32

func (r *RegisterSartouchthres2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchthres2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchthres2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchthres2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchthres2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchthres2FieldTouchoutth2Shift = 0
	RegisterSartouchthres2FieldTouchoutth2Mask  = 0x3fffff
)

// GetTouchoutth2 Finger threshold for touch pad 2
func (r *RegisterSartouchthres2Type) GetTouchoutth2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchthres2FieldTouchoutth2Mask) >> RegisterSartouchthres2FieldTouchoutth2Shift)
}

// SetTouchoutth2 Finger threshold for touch pad 2
func (r *RegisterSartouchthres2Type) SetTouchoutth2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchthres2FieldTouchoutth2Mask)|(uint32(value)<<RegisterSartouchthres2FieldTouchoutth2Shift))
}

// RegisterSartouchthres3Type Finger threshold for touch pad 3
type RegisterSartouchthres3Type uint32

func (r *RegisterSartouchthres3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchthres3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchthres3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchthres3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchthres3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchthres3FieldTouchoutth3Shift = 0
	RegisterSartouchthres3FieldTouchoutth3Mask  = 0x3fffff
)

// GetTouchoutth3 Finger threshold for touch pad 3
func (r *RegisterSartouchthres3Type) GetTouchoutth3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchthres3FieldTouchoutth3Mask) >> RegisterSartouchthres3FieldTouchoutth3Shift)
}

// SetTouchoutth3 Finger threshold for touch pad 3
func (r *RegisterSartouchthres3Type) SetTouchoutth3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchthres3FieldTouchoutth3Mask)|(uint32(value)<<RegisterSartouchthres3FieldTouchoutth3Shift))
}

// RegisterSartouchthres4Type Finger threshold for touch pad 4
type RegisterSartouchthres4Type uint32

func (r *RegisterSartouchthres4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchthres4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchthres4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchthres4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchthres4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchthres4FieldTouchoutth4Shift = 0
	RegisterSartouchthres4FieldTouchoutth4Mask  = 0x3fffff
)

// GetTouchoutth4 Finger threshold for touch pad 4
func (r *RegisterSartouchthres4Type) GetTouchoutth4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchthres4FieldTouchoutth4Mask) >> RegisterSartouchthres4FieldTouchoutth4Shift)
}

// SetTouchoutth4 Finger threshold for touch pad 4
func (r *RegisterSartouchthres4Type) SetTouchoutth4(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchthres4FieldTouchoutth4Mask)|(uint32(value)<<RegisterSartouchthres4FieldTouchoutth4Shift))
}

// RegisterSartouchthres5Type Finger threshold for touch pad 5
type RegisterSartouchthres5Type uint32

func (r *RegisterSartouchthres5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchthres5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchthres5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchthres5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchthres5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchthres5FieldTouchoutth5Shift = 0
	RegisterSartouchthres5FieldTouchoutth5Mask  = 0x3fffff
)

// GetTouchoutth5 Finger threshold for touch pad 5
func (r *RegisterSartouchthres5Type) GetTouchoutth5() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchthres5FieldTouchoutth5Mask) >> RegisterSartouchthres5FieldTouchoutth5Shift)
}

// SetTouchoutth5 Finger threshold for touch pad 5
func (r *RegisterSartouchthres5Type) SetTouchoutth5(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchthres5FieldTouchoutth5Mask)|(uint32(value)<<RegisterSartouchthres5FieldTouchoutth5Shift))
}

// RegisterSartouchthres6Type Finger threshold for touch pad 6
type RegisterSartouchthres6Type uint32

func (r *RegisterSartouchthres6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchthres6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchthres6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchthres6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchthres6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchthres6FieldTouchoutth6Shift = 0
	RegisterSartouchthres6FieldTouchoutth6Mask  = 0x3fffff
)

// GetTouchoutth6 Finger threshold for touch pad 6
func (r *RegisterSartouchthres6Type) GetTouchoutth6() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchthres6FieldTouchoutth6Mask) >> RegisterSartouchthres6FieldTouchoutth6Shift)
}

// SetTouchoutth6 Finger threshold for touch pad 6
func (r *RegisterSartouchthres6Type) SetTouchoutth6(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchthres6FieldTouchoutth6Mask)|(uint32(value)<<RegisterSartouchthres6FieldTouchoutth6Shift))
}

// RegisterSartouchthres7Type Finger threshold for touch pad 7
type RegisterSartouchthres7Type uint32

func (r *RegisterSartouchthres7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchthres7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchthres7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchthres7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchthres7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchthres7FieldTouchoutth7Shift = 0
	RegisterSartouchthres7FieldTouchoutth7Mask  = 0x3fffff
)

// GetTouchoutth7 Finger threshold for touch pad 7
func (r *RegisterSartouchthres7Type) GetTouchoutth7() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchthres7FieldTouchoutth7Mask) >> RegisterSartouchthres7FieldTouchoutth7Shift)
}

// SetTouchoutth7 Finger threshold for touch pad 7
func (r *RegisterSartouchthres7Type) SetTouchoutth7(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchthres7FieldTouchoutth7Mask)|(uint32(value)<<RegisterSartouchthres7FieldTouchoutth7Shift))
}

// RegisterSartouchthres8Type Finger threshold for touch pad 8
type RegisterSartouchthres8Type uint32

func (r *RegisterSartouchthres8Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchthres8Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchthres8Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchthres8Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchthres8Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchthres8FieldTouchoutth8Shift = 0
	RegisterSartouchthres8FieldTouchoutth8Mask  = 0x3fffff
)

// GetTouchoutth8 Finger threshold for touch pad 8
func (r *RegisterSartouchthres8Type) GetTouchoutth8() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchthres8FieldTouchoutth8Mask) >> RegisterSartouchthres8FieldTouchoutth8Shift)
}

// SetTouchoutth8 Finger threshold for touch pad 8
func (r *RegisterSartouchthres8Type) SetTouchoutth8(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchthres8FieldTouchoutth8Mask)|(uint32(value)<<RegisterSartouchthres8FieldTouchoutth8Shift))
}

// RegisterSartouchthres9Type Finger threshold for touch pad 9
type RegisterSartouchthres9Type uint32

func (r *RegisterSartouchthres9Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchthres9Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchthres9Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchthres9Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchthres9Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchthres9FieldTouchoutth9Shift = 0
	RegisterSartouchthres9FieldTouchoutth9Mask  = 0x3fffff
)

// GetTouchoutth9 Finger threshold for touch pad 9
func (r *RegisterSartouchthres9Type) GetTouchoutth9() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchthres9FieldTouchoutth9Mask) >> RegisterSartouchthres9FieldTouchoutth9Shift)
}

// SetTouchoutth9 Finger threshold for touch pad 9
func (r *RegisterSartouchthres9Type) SetTouchoutth9(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchthres9FieldTouchoutth9Mask)|(uint32(value)<<RegisterSartouchthres9FieldTouchoutth9Shift))
}

// RegisterSartouchthres10Type Finger threshold for touch pad 10
type RegisterSartouchthres10Type uint32

func (r *RegisterSartouchthres10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchthres10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchthres10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchthres10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchthres10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchthres10FieldTouchoutth10Shift = 0
	RegisterSartouchthres10FieldTouchoutth10Mask  = 0x3fffff
)

// GetTouchoutth10 Finger threshold for touch pad 10
func (r *RegisterSartouchthres10Type) GetTouchoutth10() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchthres10FieldTouchoutth10Mask) >> RegisterSartouchthres10FieldTouchoutth10Shift)
}

// SetTouchoutth10 Finger threshold for touch pad 10
func (r *RegisterSartouchthres10Type) SetTouchoutth10(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchthres10FieldTouchoutth10Mask)|(uint32(value)<<RegisterSartouchthres10FieldTouchoutth10Shift))
}

// RegisterSartouchthres11Type Finger threshold for touch pad 11
type RegisterSartouchthres11Type uint32

func (r *RegisterSartouchthres11Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchthres11Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchthres11Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchthres11Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchthres11Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchthres11FieldTouchoutth11Shift = 0
	RegisterSartouchthres11FieldTouchoutth11Mask  = 0x3fffff
)

// GetTouchoutth11 Finger threshold for touch pad 11
func (r *RegisterSartouchthres11Type) GetTouchoutth11() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchthres11FieldTouchoutth11Mask) >> RegisterSartouchthres11FieldTouchoutth11Shift)
}

// SetTouchoutth11 Finger threshold for touch pad 11
func (r *RegisterSartouchthres11Type) SetTouchoutth11(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchthres11FieldTouchoutth11Mask)|(uint32(value)<<RegisterSartouchthres11FieldTouchoutth11Shift))
}

// RegisterSartouchthres12Type Finger threshold for touch pad 12
type RegisterSartouchthres12Type uint32

func (r *RegisterSartouchthres12Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchthres12Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchthres12Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchthres12Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchthres12Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchthres12FieldTouchoutth12Shift = 0
	RegisterSartouchthres12FieldTouchoutth12Mask  = 0x3fffff
)

// GetTouchoutth12 Finger threshold for touch pad 12
func (r *RegisterSartouchthres12Type) GetTouchoutth12() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchthres12FieldTouchoutth12Mask) >> RegisterSartouchthres12FieldTouchoutth12Shift)
}

// SetTouchoutth12 Finger threshold for touch pad 12
func (r *RegisterSartouchthres12Type) SetTouchoutth12(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchthres12FieldTouchoutth12Mask)|(uint32(value)<<RegisterSartouchthres12FieldTouchoutth12Shift))
}

// RegisterSartouchthres13Type Finger threshold for touch pad 13
type RegisterSartouchthres13Type uint32

func (r *RegisterSartouchthres13Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchthres13Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchthres13Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchthres13Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchthres13Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchthres13FieldTouchoutth13Shift = 0
	RegisterSartouchthres13FieldTouchoutth13Mask  = 0x3fffff
)

// GetTouchoutth13 Finger threshold for touch pad 13
func (r *RegisterSartouchthres13Type) GetTouchoutth13() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchthres13FieldTouchoutth13Mask) >> RegisterSartouchthres13FieldTouchoutth13Shift)
}

// SetTouchoutth13 Finger threshold for touch pad 13
func (r *RegisterSartouchthres13Type) SetTouchoutth13(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchthres13FieldTouchoutth13Mask)|(uint32(value)<<RegisterSartouchthres13FieldTouchoutth13Shift))
}

// RegisterSartouchthres14Type Finger threshold for touch pad 14
type RegisterSartouchthres14Type uint32

func (r *RegisterSartouchthres14Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchthres14Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchthres14Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchthres14Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchthres14Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchthres14FieldTouchoutth14Shift = 0
	RegisterSartouchthres14FieldTouchoutth14Mask  = 0x3fffff
)

// GetTouchoutth14 Finger threshold for touch pad 14
func (r *RegisterSartouchthres14Type) GetTouchoutth14() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchthres14FieldTouchoutth14Mask) >> RegisterSartouchthres14FieldTouchoutth14Shift)
}

// SetTouchoutth14 Finger threshold for touch pad 14
func (r *RegisterSartouchthres14Type) SetTouchoutth14(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchthres14FieldTouchoutth14Mask)|(uint32(value)<<RegisterSartouchthres14FieldTouchoutth14Shift))
}

// RegisterSartouchchnstType Touch channel status register
type RegisterSartouchchnstType uint32

func (r *RegisterSartouchchnstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchchnstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchchnstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchchnstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchchnstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchchnstFieldTouchpadactiveShift = 0
	RegisterSartouchchnstFieldTouchpadactiveMask  = 0x7fff
)

// GetTouchpadactive Touch active status
func (r *RegisterSartouchchnstType) GetTouchpadactive() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchchnstFieldTouchpadactiveMask) >> RegisterSartouchchnstFieldTouchpadactiveShift)
}

const (
	RegisterSartouchchnstFieldTouchchannelclrShift = 15
	RegisterSartouchchnstFieldTouchchannelclrMask  = 0x3fff8000
)

// SetTouchchannelclr Clear touch channel
func (r *RegisterSartouchchnstType) SetTouchchannelclr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchchnstFieldTouchchannelclrMask)|(uint32(value)<<RegisterSartouchchnstFieldTouchchannelclrShift))
}

const (
	RegisterSartouchchnstFieldTouchmeasdoneShift = 31
	RegisterSartouchchnstFieldTouchmeasdoneMask  = 0x80000000
)

// GetTouchmeasdone Signal flag that indicates one touch pad is done.
func (r *RegisterSartouchchnstType) GetTouchmeasdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSartouchchnstFieldTouchmeasdoneMask) != 0
}

// RegisterSartouchstatus0Type Status of touch controller
type RegisterSartouchstatus0Type uint32

func (r *RegisterSartouchstatus0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchstatus0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchstatus0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchstatus0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchstatus0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchstatus0FieldTouchdenoisedataShift = 0
	RegisterSartouchstatus0FieldTouchdenoisedataMask  = 0x3fffff
)

// GetTouchdenoisedata Denoise measure value from touch sensor 0.
func (r *RegisterSartouchstatus0Type) GetTouchdenoisedata() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus0FieldTouchdenoisedataMask) >> RegisterSartouchstatus0FieldTouchdenoisedataShift)
}

const (
	RegisterSartouchstatus0FieldTouchscancurrShift = 22
	RegisterSartouchstatus0FieldTouchscancurrMask  = 0x3c00000
)

// GetTouchscancurr Current pad in scan status
func (r *RegisterSartouchstatus0Type) GetTouchscancurr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus0FieldTouchscancurrMask) >> RegisterSartouchstatus0FieldTouchscancurrShift)
}

// RegisterSartouchstatus1Type Touch pad 1 status
type RegisterSartouchstatus1Type uint32

func (r *RegisterSartouchstatus1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchstatus1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchstatus1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchstatus1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchstatus1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchstatus1FieldTouchpad1dataShift = 0
	RegisterSartouchstatus1FieldTouchpad1dataMask  = 0x3fffff
)

// GetTouchpad1data The data of touch pad 1, depending on the setting of SENS_TOUCH_DATA_SEL.
func (r *RegisterSartouchstatus1Type) GetTouchpad1data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus1FieldTouchpad1dataMask) >> RegisterSartouchstatus1FieldTouchpad1dataShift)
}

const (
	RegisterSartouchstatus1FieldTouchpad1debounceShift = 29
	RegisterSartouchstatus1FieldTouchpad1debounceMask  = 0xe0000000
)

// GetTouchpad1debounce Touch pad 1 debounce value.
func (r *RegisterSartouchstatus1Type) GetTouchpad1debounce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus1FieldTouchpad1debounceMask) >> RegisterSartouchstatus1FieldTouchpad1debounceShift)
}

// RegisterSartouchstatus2Type Touch pad 2 status
type RegisterSartouchstatus2Type uint32

func (r *RegisterSartouchstatus2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchstatus2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchstatus2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchstatus2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchstatus2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchstatus2FieldTouchpad2dataShift = 0
	RegisterSartouchstatus2FieldTouchpad2dataMask  = 0x3fffff
)

// GetTouchpad2data The data of touch pad 2, depending on the setting of SENS_TOUCH_DATA_SEL.
func (r *RegisterSartouchstatus2Type) GetTouchpad2data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus2FieldTouchpad2dataMask) >> RegisterSartouchstatus2FieldTouchpad2dataShift)
}

const (
	RegisterSartouchstatus2FieldTouchpad2debounceShift = 29
	RegisterSartouchstatus2FieldTouchpad2debounceMask  = 0xe0000000
)

// GetTouchpad2debounce Touch pad 2 debounce value.
func (r *RegisterSartouchstatus2Type) GetTouchpad2debounce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus2FieldTouchpad2debounceMask) >> RegisterSartouchstatus2FieldTouchpad2debounceShift)
}

// RegisterSartouchstatus3Type Touch pad 3 status
type RegisterSartouchstatus3Type uint32

func (r *RegisterSartouchstatus3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchstatus3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchstatus3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchstatus3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchstatus3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchstatus3FieldTouchpad3dataShift = 0
	RegisterSartouchstatus3FieldTouchpad3dataMask  = 0x3fffff
)

// GetTouchpad3data The data of touch pad 3, depending on the setting of SENS_TOUCH_DATA_SEL.
func (r *RegisterSartouchstatus3Type) GetTouchpad3data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus3FieldTouchpad3dataMask) >> RegisterSartouchstatus3FieldTouchpad3dataShift)
}

const (
	RegisterSartouchstatus3FieldTouchpad3debounceShift = 29
	RegisterSartouchstatus3FieldTouchpad3debounceMask  = 0xe0000000
)

// GetTouchpad3debounce Touch pad 3 debounce value.
func (r *RegisterSartouchstatus3Type) GetTouchpad3debounce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus3FieldTouchpad3debounceMask) >> RegisterSartouchstatus3FieldTouchpad3debounceShift)
}

// RegisterSartouchstatus4Type Touch pad 4 status
type RegisterSartouchstatus4Type uint32

func (r *RegisterSartouchstatus4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchstatus4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchstatus4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchstatus4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchstatus4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchstatus4FieldTouchpad4dataShift = 0
	RegisterSartouchstatus4FieldTouchpad4dataMask  = 0x3fffff
)

// GetTouchpad4data The data of touch pad 4, depending on the setting of SENS_TOUCH_DATA_SEL.
func (r *RegisterSartouchstatus4Type) GetTouchpad4data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus4FieldTouchpad4dataMask) >> RegisterSartouchstatus4FieldTouchpad4dataShift)
}

const (
	RegisterSartouchstatus4FieldTouchpad4debounceShift = 29
	RegisterSartouchstatus4FieldTouchpad4debounceMask  = 0xe0000000
)

// GetTouchpad4debounce Touch pad 4 debounce value.
func (r *RegisterSartouchstatus4Type) GetTouchpad4debounce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus4FieldTouchpad4debounceMask) >> RegisterSartouchstatus4FieldTouchpad4debounceShift)
}

// RegisterSartouchstatus5Type Touch pad 5 status
type RegisterSartouchstatus5Type uint32

func (r *RegisterSartouchstatus5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchstatus5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchstatus5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchstatus5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchstatus5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchstatus5FieldTouchpad5dataShift = 0
	RegisterSartouchstatus5FieldTouchpad5dataMask  = 0x3fffff
)

// GetTouchpad5data The data of touch pad 5, depending on the setting of SENS_TOUCH_DATA_SEL.
func (r *RegisterSartouchstatus5Type) GetTouchpad5data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus5FieldTouchpad5dataMask) >> RegisterSartouchstatus5FieldTouchpad5dataShift)
}

const (
	RegisterSartouchstatus5FieldTouchpad5debounceShift = 29
	RegisterSartouchstatus5FieldTouchpad5debounceMask  = 0xe0000000
)

// GetTouchpad5debounce Touch pad 5 debounce value.
func (r *RegisterSartouchstatus5Type) GetTouchpad5debounce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus5FieldTouchpad5debounceMask) >> RegisterSartouchstatus5FieldTouchpad5debounceShift)
}

// RegisterSartouchstatus6Type Touch pad 6 status
type RegisterSartouchstatus6Type uint32

func (r *RegisterSartouchstatus6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchstatus6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchstatus6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchstatus6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchstatus6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchstatus6FieldTouchpad6dataShift = 0
	RegisterSartouchstatus6FieldTouchpad6dataMask  = 0x3fffff
)

// GetTouchpad6data The data of touch pad 6, depending on the setting of SENS_TOUCH_DATA_SEL.
func (r *RegisterSartouchstatus6Type) GetTouchpad6data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus6FieldTouchpad6dataMask) >> RegisterSartouchstatus6FieldTouchpad6dataShift)
}

const (
	RegisterSartouchstatus6FieldTouchpad6debounceShift = 29
	RegisterSartouchstatus6FieldTouchpad6debounceMask  = 0xe0000000
)

// GetTouchpad6debounce Touch pad 6 debounce value.
func (r *RegisterSartouchstatus6Type) GetTouchpad6debounce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus6FieldTouchpad6debounceMask) >> RegisterSartouchstatus6FieldTouchpad6debounceShift)
}

// RegisterSartouchstatus7Type Touch pad 7 status
type RegisterSartouchstatus7Type uint32

func (r *RegisterSartouchstatus7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchstatus7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchstatus7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchstatus7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchstatus7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchstatus7FieldTouchpad7dataShift = 0
	RegisterSartouchstatus7FieldTouchpad7dataMask  = 0x3fffff
)

// GetTouchpad7data The data of touch pad 7, depending on the setting of SENS_TOUCH_DATA_SEL.
func (r *RegisterSartouchstatus7Type) GetTouchpad7data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus7FieldTouchpad7dataMask) >> RegisterSartouchstatus7FieldTouchpad7dataShift)
}

const (
	RegisterSartouchstatus7FieldTouchpad7debounceShift = 29
	RegisterSartouchstatus7FieldTouchpad7debounceMask  = 0xe0000000
)

// GetTouchpad7debounce Touch pad 7 debounce value.
func (r *RegisterSartouchstatus7Type) GetTouchpad7debounce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus7FieldTouchpad7debounceMask) >> RegisterSartouchstatus7FieldTouchpad7debounceShift)
}

// RegisterSartouchstatus8Type Touch pad 8 status
type RegisterSartouchstatus8Type uint32

func (r *RegisterSartouchstatus8Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchstatus8Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchstatus8Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchstatus8Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchstatus8Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchstatus8FieldTouchpad8dataShift = 0
	RegisterSartouchstatus8FieldTouchpad8dataMask  = 0x3fffff
)

// GetTouchpad8data The data of touch pad 8, depending on the setting of SENS_TOUCH_DATA_SEL.
func (r *RegisterSartouchstatus8Type) GetTouchpad8data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus8FieldTouchpad8dataMask) >> RegisterSartouchstatus8FieldTouchpad8dataShift)
}

const (
	RegisterSartouchstatus8FieldTouchpad8debounceShift = 29
	RegisterSartouchstatus8FieldTouchpad8debounceMask  = 0xe0000000
)

// GetTouchpad8debounce Touch pad 8 debounce value.
func (r *RegisterSartouchstatus8Type) GetTouchpad8debounce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus8FieldTouchpad8debounceMask) >> RegisterSartouchstatus8FieldTouchpad8debounceShift)
}

// RegisterSartouchstatus9Type Touch pad 9 status
type RegisterSartouchstatus9Type uint32

func (r *RegisterSartouchstatus9Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchstatus9Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchstatus9Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchstatus9Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchstatus9Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchstatus9FieldTouchpad9dataShift = 0
	RegisterSartouchstatus9FieldTouchpad9dataMask  = 0x3fffff
)

// GetTouchpad9data The data of touch pad 9, depending on the setting of SENS_TOUCH_DATA_SEL.
func (r *RegisterSartouchstatus9Type) GetTouchpad9data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus9FieldTouchpad9dataMask) >> RegisterSartouchstatus9FieldTouchpad9dataShift)
}

const (
	RegisterSartouchstatus9FieldTouchpad9debounceShift = 29
	RegisterSartouchstatus9FieldTouchpad9debounceMask  = 0xe0000000
)

// GetTouchpad9debounce Touch pad 9 debounce value.
func (r *RegisterSartouchstatus9Type) GetTouchpad9debounce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus9FieldTouchpad9debounceMask) >> RegisterSartouchstatus9FieldTouchpad9debounceShift)
}

// RegisterSartouchstatus10Type Touch pad 10 status
type RegisterSartouchstatus10Type uint32

func (r *RegisterSartouchstatus10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchstatus10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchstatus10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchstatus10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchstatus10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchstatus10FieldTouchpad10dataShift = 0
	RegisterSartouchstatus10FieldTouchpad10dataMask  = 0x3fffff
)

// GetTouchpad10data The data of touch pad 10, depending on the setting of SENS_TOUCH_DATA_SEL.
func (r *RegisterSartouchstatus10Type) GetTouchpad10data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus10FieldTouchpad10dataMask) >> RegisterSartouchstatus10FieldTouchpad10dataShift)
}

const (
	RegisterSartouchstatus10FieldTouchpad10debounceShift = 29
	RegisterSartouchstatus10FieldTouchpad10debounceMask  = 0xe0000000
)

// GetTouchpad10debounce Touch pad 10 debounce value.
func (r *RegisterSartouchstatus10Type) GetTouchpad10debounce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus10FieldTouchpad10debounceMask) >> RegisterSartouchstatus10FieldTouchpad10debounceShift)
}

// RegisterSartouchstatus11Type Touch pad 11 status
type RegisterSartouchstatus11Type uint32

func (r *RegisterSartouchstatus11Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchstatus11Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchstatus11Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchstatus11Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchstatus11Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchstatus11FieldTouchpad11dataShift = 0
	RegisterSartouchstatus11FieldTouchpad11dataMask  = 0x3fffff
)

// GetTouchpad11data The data of touch pad 11, depending on the setting of SENS_TOUCH_DATA_SEL.
func (r *RegisterSartouchstatus11Type) GetTouchpad11data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus11FieldTouchpad11dataMask) >> RegisterSartouchstatus11FieldTouchpad11dataShift)
}

const (
	RegisterSartouchstatus11FieldTouchpad11debounceShift = 29
	RegisterSartouchstatus11FieldTouchpad11debounceMask  = 0xe0000000
)

// GetTouchpad11debounce Touch pad 11 debounce value.
func (r *RegisterSartouchstatus11Type) GetTouchpad11debounce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus11FieldTouchpad11debounceMask) >> RegisterSartouchstatus11FieldTouchpad11debounceShift)
}

// RegisterSartouchstatus12Type Touch pad 12 status
type RegisterSartouchstatus12Type uint32

func (r *RegisterSartouchstatus12Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchstatus12Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchstatus12Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchstatus12Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchstatus12Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchstatus12FieldTouchpad12dataShift = 0
	RegisterSartouchstatus12FieldTouchpad12dataMask  = 0x3fffff
)

// GetTouchpad12data The data of touch pad 12, depending on the setting of SENS_TOUCH_DATA_SEL.
func (r *RegisterSartouchstatus12Type) GetTouchpad12data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus12FieldTouchpad12dataMask) >> RegisterSartouchstatus12FieldTouchpad12dataShift)
}

const (
	RegisterSartouchstatus12FieldTouchpad12debounceShift = 29
	RegisterSartouchstatus12FieldTouchpad12debounceMask  = 0xe0000000
)

// GetTouchpad12debounce Touch pad 12 debounce value.
func (r *RegisterSartouchstatus12Type) GetTouchpad12debounce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus12FieldTouchpad12debounceMask) >> RegisterSartouchstatus12FieldTouchpad12debounceShift)
}

// RegisterSartouchstatus13Type Touch pad 13 status
type RegisterSartouchstatus13Type uint32

func (r *RegisterSartouchstatus13Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchstatus13Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchstatus13Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchstatus13Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchstatus13Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchstatus13FieldTouchpad13dataShift = 0
	RegisterSartouchstatus13FieldTouchpad13dataMask  = 0x3fffff
)

// GetTouchpad13data The data of touch pad 13, depending on the setting of SENS_TOUCH_DATA_SEL.
func (r *RegisterSartouchstatus13Type) GetTouchpad13data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus13FieldTouchpad13dataMask) >> RegisterSartouchstatus13FieldTouchpad13dataShift)
}

const (
	RegisterSartouchstatus13FieldTouchpad13debounceShift = 29
	RegisterSartouchstatus13FieldTouchpad13debounceMask  = 0xe0000000
)

// GetTouchpad13debounce Touch pad 13 debounce value.
func (r *RegisterSartouchstatus13Type) GetTouchpad13debounce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus13FieldTouchpad13debounceMask) >> RegisterSartouchstatus13FieldTouchpad13debounceShift)
}

// RegisterSartouchstatus14Type Touch pad 14 status
type RegisterSartouchstatus14Type uint32

func (r *RegisterSartouchstatus14Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchstatus14Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchstatus14Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchstatus14Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchstatus14Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchstatus14FieldTouchpad14dataShift = 0
	RegisterSartouchstatus14FieldTouchpad14dataMask  = 0x3fffff
)

// GetTouchpad14data The data of touch pad 14, depending on the setting of SENS_TOUCH_DATA_SEL.
func (r *RegisterSartouchstatus14Type) GetTouchpad14data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus14FieldTouchpad14dataMask) >> RegisterSartouchstatus14FieldTouchpad14dataShift)
}

const (
	RegisterSartouchstatus14FieldTouchpad14debounceShift = 29
	RegisterSartouchstatus14FieldTouchpad14debounceMask  = 0xe0000000
)

// GetTouchpad14debounce Touch pad 14 debounce value.
func (r *RegisterSartouchstatus14Type) GetTouchpad14debounce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus14FieldTouchpad14debounceMask) >> RegisterSartouchstatus14FieldTouchpad14debounceShift)
}

// RegisterSartouchstatus15Type Touch sleep pad status
type RegisterSartouchstatus15Type uint32

func (r *RegisterSartouchstatus15Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchstatus15Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchstatus15Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchstatus15Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchstatus15Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchstatus15FieldTouchslpdataShift = 0
	RegisterSartouchstatus15FieldTouchslpdataMask  = 0x3fffff
)

// GetTouchslpdata The data of touch sleep pad, depending on the setting of SENS_TOUCH_DATA_SEL.
func (r *RegisterSartouchstatus15Type) GetTouchslpdata() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus15FieldTouchslpdataMask) >> RegisterSartouchstatus15FieldTouchslpdataShift)
}

const (
	RegisterSartouchstatus15FieldTouchslpdebounceShift = 29
	RegisterSartouchstatus15FieldTouchslpdebounceMask  = 0xe0000000
)

// GetTouchslpdebounce Touch sleep pad debouce value.
func (r *RegisterSartouchstatus15Type) GetTouchslpdebounce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus15FieldTouchslpdebounceMask) >> RegisterSartouchstatus15FieldTouchslpdebounceShift)
}

// RegisterSartouchstatus16Type Touch approach count status
type RegisterSartouchstatus16Type uint32

func (r *RegisterSartouchstatus16Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchstatus16Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchstatus16Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchstatus16Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchstatus16Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchstatus16FieldTouchapproachpad2cntShift = 0
	RegisterSartouchstatus16FieldTouchapproachpad2cntMask  = 0xff
)

// GetTouchapproachpad2cnt Count status of proximity pad 2.
func (r *RegisterSartouchstatus16Type) GetTouchapproachpad2cnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus16FieldTouchapproachpad2cntMask) >> RegisterSartouchstatus16FieldTouchapproachpad2cntShift)
}

const (
	RegisterSartouchstatus16FieldTouchapproachpad1cntShift = 8
	RegisterSartouchstatus16FieldTouchapproachpad1cntMask  = 0xff00
)

// GetTouchapproachpad1cnt Count status of proximity pad 1.
func (r *RegisterSartouchstatus16Type) GetTouchapproachpad1cnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus16FieldTouchapproachpad1cntMask) >> RegisterSartouchstatus16FieldTouchapproachpad1cntShift)
}

const (
	RegisterSartouchstatus16FieldTouchapproachpad0cntShift = 16
	RegisterSartouchstatus16FieldTouchapproachpad0cntMask  = 0xff0000
)

// GetTouchapproachpad0cnt Count status of proximity pad 0.
func (r *RegisterSartouchstatus16Type) GetTouchapproachpad0cnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus16FieldTouchapproachpad0cntMask) >> RegisterSartouchstatus16FieldTouchapproachpad0cntShift)
}

const (
	RegisterSartouchstatus16FieldTouchslpapproachcntShift = 24
	RegisterSartouchstatus16FieldTouchslpapproachcntMask  = 0xff000000
)

// GetTouchslpapproachcnt Count status of sleep pad in proximity mode.
func (r *RegisterSartouchstatus16Type) GetTouchslpapproachcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus16FieldTouchslpapproachcntMask) >> RegisterSartouchstatus16FieldTouchslpapproachcntShift)
}

// RegisterSardacctrl1Type DAC control
type RegisterSardacctrl1Type uint32

func (r *RegisterSardacctrl1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSardacctrl1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSardacctrl1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSardacctrl1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSardacctrl1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSardacctrl1FieldSwfstepShift = 0
	RegisterSardacctrl1FieldSwfstepMask  = 0xffff
)

// GetSwfstep Frequency step for CW generator can be used to adjust the frequency.
func (r *RegisterSardacctrl1Type) GetSwfstep() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSardacctrl1FieldSwfstepMask) >> RegisterSardacctrl1FieldSwfstepShift)
}

// SetSwfstep Frequency step for CW generator can be used to adjust the frequency.
func (r *RegisterSardacctrl1Type) SetSwfstep(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSardacctrl1FieldSwfstepMask)|(uint32(value)<<RegisterSardacctrl1FieldSwfstepShift))
}

const (
	RegisterSardacctrl1FieldSwtoneenShift = 16
	RegisterSardacctrl1FieldSwtoneenMask  = 0x10000
)

// GetSwtoneen 0: disable CW generator. 1: enable CW generator.
func (r *RegisterSardacctrl1Type) GetSwtoneen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSardacctrl1FieldSwtoneenMask) != 0
}

// SetSwtoneen 0: disable CW generator. 1: enable CW generator.
func (r *RegisterSardacctrl1Type) SetSwtoneen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSardacctrl1FieldSwtoneenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSardacctrl1FieldSwtoneenMask)
	}
}

const (
	RegisterSardacctrl1FieldDebugbitselShift = 17
	RegisterSardacctrl1FieldDebugbitselMask  = 0x3e0000
)

func (r *RegisterSardacctrl1Type) GetDebugbitsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSardacctrl1FieldDebugbitselMask) >> RegisterSardacctrl1FieldDebugbitselShift)
}

func (r *RegisterSardacctrl1Type) SetDebugbitsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSardacctrl1FieldDebugbitselMask)|(uint32(value)<<RegisterSardacctrl1FieldDebugbitselShift))
}

const (
	RegisterSardacctrl1FieldDacdigforceShift = 22
	RegisterSardacctrl1FieldDacdigforceMask  = 0x400000
)

// GetDacdigforce 0: DAC1 and DAC2 do not use DMA. 1: DAC1 and DAC2 use DMA.
func (r *RegisterSardacctrl1Type) GetDacdigforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSardacctrl1FieldDacdigforceMask) != 0
}

// SetDacdigforce 0: DAC1 and DAC2 do not use DMA. 1: DAC1 and DAC2 use DMA.
func (r *RegisterSardacctrl1Type) SetDacdigforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSardacctrl1FieldDacdigforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSardacctrl1FieldDacdigforceMask)
	}
}

const (
	RegisterSardacctrl1FieldDacclkforcelowShift = 23
	RegisterSardacctrl1FieldDacclkforcelowMask  = 0x800000
)

// GetDacclkforcelow 1: force PDAC_CLK to low
func (r *RegisterSardacctrl1Type) GetDacclkforcelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSardacctrl1FieldDacclkforcelowMask) != 0
}

// SetDacclkforcelow 1: force PDAC_CLK to low
func (r *RegisterSardacctrl1Type) SetDacclkforcelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSardacctrl1FieldDacclkforcelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSardacctrl1FieldDacclkforcelowMask)
	}
}

const (
	RegisterSardacctrl1FieldDacclkforcehighShift = 24
	RegisterSardacctrl1FieldDacclkforcehighMask  = 0x1000000
)

// GetDacclkforcehigh 1: force PDAC_CLK to high
func (r *RegisterSardacctrl1Type) GetDacclkforcehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSardacctrl1FieldDacclkforcehighMask) != 0
}

// SetDacclkforcehigh 1: force PDAC_CLK to high
func (r *RegisterSardacctrl1Type) SetDacclkforcehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSardacctrl1FieldDacclkforcehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSardacctrl1FieldDacclkforcehighMask)
	}
}

const (
	RegisterSardacctrl1FieldDacclkinvShift = 25
	RegisterSardacctrl1FieldDacclkinvMask  = 0x2000000
)

// GetDacclkinv 1: invert PDAC_CLK.
func (r *RegisterSardacctrl1Type) GetDacclkinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSardacctrl1FieldDacclkinvMask) != 0
}

// SetDacclkinv 1: invert PDAC_CLK.
func (r *RegisterSardacctrl1Type) SetDacclkinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSardacctrl1FieldDacclkinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSardacctrl1FieldDacclkinvMask)
	}
}

const (
	RegisterSardacctrl1FieldDacresetShift = 26
	RegisterSardacctrl1FieldDacresetMask  = 0x4000000
)

// GetDacreset Reset DAC by software.
func (r *RegisterSardacctrl1Type) GetDacreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSardacctrl1FieldDacresetMask) != 0
}

// SetDacreset Reset DAC by software.
func (r *RegisterSardacctrl1Type) SetDacreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSardacctrl1FieldDacresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSardacctrl1FieldDacresetMask)
	}
}

const (
	RegisterSardacctrl1FieldDacclkgateenShift = 27
	RegisterSardacctrl1FieldDacclkgateenMask  = 0x8000000
)

// GetDacclkgateen DAC clock gate enable bit.
func (r *RegisterSardacctrl1Type) GetDacclkgateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSardacctrl1FieldDacclkgateenMask) != 0
}

// SetDacclkgateen DAC clock gate enable bit.
func (r *RegisterSardacctrl1Type) SetDacclkgateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSardacctrl1FieldDacclkgateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSardacctrl1FieldDacclkgateenMask)
	}
}

// RegisterSardacctrl2Type DAC output control
type RegisterSardacctrl2Type uint32

func (r *RegisterSardacctrl2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSardacctrl2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSardacctrl2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSardacctrl2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSardacctrl2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSardacctrl2FieldDacdc1Shift = 0
	RegisterSardacctrl2FieldDacdc1Mask  = 0xff
)

// GetDacdc1 DC offset for DAC1 CW generator.
func (r *RegisterSardacctrl2Type) GetDacdc1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSardacctrl2FieldDacdc1Mask) >> RegisterSardacctrl2FieldDacdc1Shift)
}

// SetDacdc1 DC offset for DAC1 CW generator.
func (r *RegisterSardacctrl2Type) SetDacdc1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSardacctrl2FieldDacdc1Mask)|(uint32(value)<<RegisterSardacctrl2FieldDacdc1Shift))
}

const (
	RegisterSardacctrl2FieldDacdc2Shift = 8
	RegisterSardacctrl2FieldDacdc2Mask  = 0xff00
)

// GetDacdc2 DC offset for DAC2 CW generator.
func (r *RegisterSardacctrl2Type) GetDacdc2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSardacctrl2FieldDacdc2Mask) >> RegisterSardacctrl2FieldDacdc2Shift)
}

// SetDacdc2 DC offset for DAC2 CW generator.
func (r *RegisterSardacctrl2Type) SetDacdc2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSardacctrl2FieldDacdc2Mask)|(uint32(value)<<RegisterSardacctrl2FieldDacdc2Shift))
}

const (
	RegisterSardacctrl2FieldDacscale1Shift = 16
	RegisterSardacctrl2FieldDacscale1Mask  = 0x30000
)

// GetDacscale1 DAC1 scaling. 00: no scale. 01: scale to 1/2. 10: scale to 1/4. 11: scale to 1/8.
func (r *RegisterSardacctrl2Type) GetDacscale1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSardacctrl2FieldDacscale1Mask) >> RegisterSardacctrl2FieldDacscale1Shift)
}

// SetDacscale1 DAC1 scaling. 00: no scale. 01: scale to 1/2. 10: scale to 1/4. 11: scale to 1/8.
func (r *RegisterSardacctrl2Type) SetDacscale1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSardacctrl2FieldDacscale1Mask)|(uint32(value)<<RegisterSardacctrl2FieldDacscale1Shift))
}

const (
	RegisterSardacctrl2FieldDacscale2Shift = 18
	RegisterSardacctrl2FieldDacscale2Mask  = 0xc0000
)

// GetDacscale2 DAC2 scaling. 00: no scale. 01: scale to 1/2. 10: scale to 1/4. 11: scale to 1/8.
func (r *RegisterSardacctrl2Type) GetDacscale2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSardacctrl2FieldDacscale2Mask) >> RegisterSardacctrl2FieldDacscale2Shift)
}

// SetDacscale2 DAC2 scaling. 00: no scale. 01: scale to 1/2. 10: scale to 1/4. 11: scale to 1/8.
func (r *RegisterSardacctrl2Type) SetDacscale2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSardacctrl2FieldDacscale2Mask)|(uint32(value)<<RegisterSardacctrl2FieldDacscale2Shift))
}

const (
	RegisterSardacctrl2FieldDacinv1Shift = 20
	RegisterSardacctrl2FieldDacinv1Mask  = 0x300000
)

// GetDacinv1 Invert DAC1. 00: do not invert any bits. 01: invert all bits. 10: invert MSB. 11: invert all bits except MSB.
func (r *RegisterSardacctrl2Type) GetDacinv1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSardacctrl2FieldDacinv1Mask) >> RegisterSardacctrl2FieldDacinv1Shift)
}

// SetDacinv1 Invert DAC1. 00: do not invert any bits. 01: invert all bits. 10: invert MSB. 11: invert all bits except MSB.
func (r *RegisterSardacctrl2Type) SetDacinv1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSardacctrl2FieldDacinv1Mask)|(uint32(value)<<RegisterSardacctrl2FieldDacinv1Shift))
}

const (
	RegisterSardacctrl2FieldDacinv2Shift = 22
	RegisterSardacctrl2FieldDacinv2Mask  = 0xc00000
)

// GetDacinv2 Invert DAC2. 00: do not invert any bits. 01: invert all bits. 10: invert MSB. 11: invert all bits except MSB.
func (r *RegisterSardacctrl2Type) GetDacinv2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSardacctrl2FieldDacinv2Mask) >> RegisterSardacctrl2FieldDacinv2Shift)
}

// SetDacinv2 Invert DAC2. 00: do not invert any bits. 01: invert all bits. 10: invert MSB. 11: invert all bits except MSB.
func (r *RegisterSardacctrl2Type) SetDacinv2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSardacctrl2FieldDacinv2Mask)|(uint32(value)<<RegisterSardacctrl2FieldDacinv2Shift))
}

const (
	RegisterSardacctrl2FieldDaccwen1Shift = 24
	RegisterSardacctrl2FieldDaccwen1Mask  = 0x1000000
)

// GetDaccwen1 1: select CW generator as source for PDAC1_DAC. 0: select register RT- CIO_PDAC1_DAC as source for PDAC1_DAC.
func (r *RegisterSardacctrl2Type) GetDaccwen1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSardacctrl2FieldDaccwen1Mask) != 0
}

// SetDaccwen1 1: select CW generator as source for PDAC1_DAC. 0: select register RT- CIO_PDAC1_DAC as source for PDAC1_DAC.
func (r *RegisterSardacctrl2Type) SetDaccwen1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSardacctrl2FieldDaccwen1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSardacctrl2FieldDaccwen1Mask)
	}
}

const (
	RegisterSardacctrl2FieldDaccwen2Shift = 25
	RegisterSardacctrl2FieldDaccwen2Mask  = 0x2000000
)

// GetDaccwen2 1: select CW generator as source for PDAC2_DAC. 0: select register RT- CIO_PDAC2_DAC as source for PDAC2_DAC.
func (r *RegisterSardacctrl2Type) GetDaccwen2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSardacctrl2FieldDaccwen2Mask) != 0
}

// SetDaccwen2 1: select CW generator as source for PDAC2_DAC. 0: select register RT- CIO_PDAC2_DAC as source for PDAC2_DAC.
func (r *RegisterSardacctrl2Type) SetDaccwen2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSardacctrl2FieldDaccwen2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSardacctrl2FieldDaccwen2Mask)
	}
}

// RegisterSarcocpustateType ULP-RISCV status
type RegisterSarcocpustateType uint32

func (r *RegisterSarcocpustateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarcocpustateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarcocpustateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarcocpustateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarcocpustateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarcocpustateFieldCocpudbgtriggerShift = 25
	RegisterSarcocpustateFieldCocpudbgtriggerMask  = 0x2000000
)

// SetCocpudbgtrigger Trigger ULP-RISCV debug registers
func (r *RegisterSarcocpustateType) SetCocpudbgtrigger(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpustateFieldCocpudbgtriggerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpustateFieldCocpudbgtriggerMask)
	}
}

const (
	RegisterSarcocpustateFieldCocpuclkenShift = 26
	RegisterSarcocpustateFieldCocpuclkenMask  = 0x4000000
)

// GetCocpuclken Check ULP-RISCV whether clk on
func (r *RegisterSarcocpustateType) GetCocpuclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpustateFieldCocpuclkenMask) != 0
}

const (
	RegisterSarcocpustateFieldCocpuresetnShift = 27
	RegisterSarcocpustateFieldCocpuresetnMask  = 0x8000000
)

// GetCocpuresetn Check ULP-RISCV whether in reset state
func (r *RegisterSarcocpustateType) GetCocpuresetn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpustateFieldCocpuresetnMask) != 0
}

const (
	RegisterSarcocpustateFieldCocpueoiShift = 28
	RegisterSarcocpustateFieldCocpueoiMask  = 0x10000000
)

// GetCocpueoi Check ULP-RISCV whether in interrupt state
func (r *RegisterSarcocpustateType) GetCocpueoi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpustateFieldCocpueoiMask) != 0
}

const (
	RegisterSarcocpustateFieldCocputrapShift = 29
	RegisterSarcocpustateFieldCocputrapMask  = 0x20000000
)

// GetCocputrap Check ULP-RISCV whether in trap state
func (r *RegisterSarcocpustateType) GetCocputrap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpustateFieldCocputrapMask) != 0
}

const (
	RegisterSarcocpustateFieldCocpuebreakShift = 30
	RegisterSarcocpustateFieldCocpuebreakMask  = 0x40000000
)

// GetCocpuebreak Check ULP-RISCV whether in ebreak
func (r *RegisterSarcocpustateType) GetCocpuebreak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpustateFieldCocpuebreakMask) != 0
}

// RegisterSarcocpuintrawType Interrupt raw bit of ULP-RISCV
type RegisterSarcocpuintrawType uint32

func (r *RegisterSarcocpuintrawType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarcocpuintrawType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarcocpuintrawType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarcocpuintrawType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarcocpuintrawType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarcocpuintrawFieldCocputouchdoneintrawShift = 0
	RegisterSarcocpuintrawFieldCocputouchdoneintrawMask  = 0x1
)

// GetCocputouchdoneintraw TOUCH_DONE_INT interrupt raw bit
func (r *RegisterSarcocpuintrawType) GetCocputouchdoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintrawFieldCocputouchdoneintrawMask) != 0
}

const (
	RegisterSarcocpuintrawFieldCocputouchinactiveintrawShift = 1
	RegisterSarcocpuintrawFieldCocputouchinactiveintrawMask  = 0x2
)

// GetCocputouchinactiveintraw TOUCH_INACTIVE_INT interrupt raw bit
func (r *RegisterSarcocpuintrawType) GetCocputouchinactiveintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintrawFieldCocputouchinactiveintrawMask) != 0
}

const (
	RegisterSarcocpuintrawFieldCocputouchactiveintrawShift = 2
	RegisterSarcocpuintrawFieldCocputouchactiveintrawMask  = 0x4
)

// GetCocputouchactiveintraw TOUCH_ACTIVE_INT interrupt raw bit
func (r *RegisterSarcocpuintrawType) GetCocputouchactiveintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintrawFieldCocputouchactiveintrawMask) != 0
}

const (
	RegisterSarcocpuintrawFieldCocpusaradc1intrawShift = 3
	RegisterSarcocpuintrawFieldCocpusaradc1intrawMask  = 0x8
)

// GetCocpusaradc1intraw SARADC1_DONE_INT interrupt raw bit
func (r *RegisterSarcocpuintrawType) GetCocpusaradc1intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintrawFieldCocpusaradc1intrawMask) != 0
}

const (
	RegisterSarcocpuintrawFieldCocpusaradc2intrawShift = 4
	RegisterSarcocpuintrawFieldCocpusaradc2intrawMask  = 0x10
)

// GetCocpusaradc2intraw SARADC2_DONE_INT interrupt raw bit
func (r *RegisterSarcocpuintrawType) GetCocpusaradc2intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintrawFieldCocpusaradc2intrawMask) != 0
}

const (
	RegisterSarcocpuintrawFieldCocputsensintrawShift = 5
	RegisterSarcocpuintrawFieldCocputsensintrawMask  = 0x20
)

// GetCocputsensintraw TSENS_DONE_INT interrupt raw bit
func (r *RegisterSarcocpuintrawType) GetCocputsensintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintrawFieldCocputsensintrawMask) != 0
}

const (
	RegisterSarcocpuintrawFieldCocpustartintrawShift = 6
	RegisterSarcocpuintrawFieldCocpustartintrawMask  = 0x40
)

// GetCocpustartintraw RISCV_START_INT interrupt raw bit
func (r *RegisterSarcocpuintrawType) GetCocpustartintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintrawFieldCocpustartintrawMask) != 0
}

const (
	RegisterSarcocpuintrawFieldCocpuswintrawShift = 7
	RegisterSarcocpuintrawFieldCocpuswintrawMask  = 0x80
)

// GetCocpuswintraw SW_INT interrupt raw bit
func (r *RegisterSarcocpuintrawType) GetCocpuswintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintrawFieldCocpuswintrawMask) != 0
}

const (
	RegisterSarcocpuintrawFieldCocpuswdintrawShift = 8
	RegisterSarcocpuintrawFieldCocpuswdintrawMask  = 0x100
)

// GetCocpuswdintraw SWD_INT interrupt raw bit
func (r *RegisterSarcocpuintrawType) GetCocpuswdintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintrawFieldCocpuswdintrawMask) != 0
}

// RegisterSarcocpuintenaType Interrupt enable bit of ULP-RISCV
type RegisterSarcocpuintenaType uint32

func (r *RegisterSarcocpuintenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarcocpuintenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarcocpuintenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarcocpuintenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarcocpuintenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarcocpuintenaFieldCocputouchdoneintenaShift = 0
	RegisterSarcocpuintenaFieldCocputouchdoneintenaMask  = 0x1
)

// GetCocputouchdoneintena TOUCH_DONE_INT interrupt enable bit
func (r *RegisterSarcocpuintenaType) GetCocputouchdoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintenaFieldCocputouchdoneintenaMask) != 0
}

// SetCocputouchdoneintena TOUCH_DONE_INT interrupt enable bit
func (r *RegisterSarcocpuintenaType) SetCocputouchdoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaFieldCocputouchdoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaFieldCocputouchdoneintenaMask)
	}
}

const (
	RegisterSarcocpuintenaFieldCocputouchinactiveintenaShift = 1
	RegisterSarcocpuintenaFieldCocputouchinactiveintenaMask  = 0x2
)

// GetCocputouchinactiveintena TOUCH_INACTIVE_INT interrupt enable bit
func (r *RegisterSarcocpuintenaType) GetCocputouchinactiveintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintenaFieldCocputouchinactiveintenaMask) != 0
}

// SetCocputouchinactiveintena TOUCH_INACTIVE_INT interrupt enable bit
func (r *RegisterSarcocpuintenaType) SetCocputouchinactiveintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaFieldCocputouchinactiveintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaFieldCocputouchinactiveintenaMask)
	}
}

const (
	RegisterSarcocpuintenaFieldCocputouchactiveintenaShift = 2
	RegisterSarcocpuintenaFieldCocputouchactiveintenaMask  = 0x4
)

// GetCocputouchactiveintena TOUCH_ACTIVE_INT interrupt enable bit
func (r *RegisterSarcocpuintenaType) GetCocputouchactiveintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintenaFieldCocputouchactiveintenaMask) != 0
}

// SetCocputouchactiveintena TOUCH_ACTIVE_INT interrupt enable bit
func (r *RegisterSarcocpuintenaType) SetCocputouchactiveintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaFieldCocputouchactiveintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaFieldCocputouchactiveintenaMask)
	}
}

const (
	RegisterSarcocpuintenaFieldCocpusaradc1intenaShift = 3
	RegisterSarcocpuintenaFieldCocpusaradc1intenaMask  = 0x8
)

// GetCocpusaradc1intena SARADC1_DONE_INT interrupt enable bit
func (r *RegisterSarcocpuintenaType) GetCocpusaradc1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintenaFieldCocpusaradc1intenaMask) != 0
}

// SetCocpusaradc1intena SARADC1_DONE_INT interrupt enable bit
func (r *RegisterSarcocpuintenaType) SetCocpusaradc1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaFieldCocpusaradc1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaFieldCocpusaradc1intenaMask)
	}
}

const (
	RegisterSarcocpuintenaFieldCocpusaradc2intenaShift = 4
	RegisterSarcocpuintenaFieldCocpusaradc2intenaMask  = 0x10
)

// GetCocpusaradc2intena SARADC2_DONE_INT interrupt enable bit
func (r *RegisterSarcocpuintenaType) GetCocpusaradc2intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintenaFieldCocpusaradc2intenaMask) != 0
}

// SetCocpusaradc2intena SARADC2_DONE_INT interrupt enable bit
func (r *RegisterSarcocpuintenaType) SetCocpusaradc2intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaFieldCocpusaradc2intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaFieldCocpusaradc2intenaMask)
	}
}

const (
	RegisterSarcocpuintenaFieldCocputsensintenaShift = 5
	RegisterSarcocpuintenaFieldCocputsensintenaMask  = 0x20
)

// GetCocputsensintena TSENS_DONE_INT interrupt enable bit
func (r *RegisterSarcocpuintenaType) GetCocputsensintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintenaFieldCocputsensintenaMask) != 0
}

// SetCocputsensintena TSENS_DONE_INT interrupt enable bit
func (r *RegisterSarcocpuintenaType) SetCocputsensintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaFieldCocputsensintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaFieldCocputsensintenaMask)
	}
}

const (
	RegisterSarcocpuintenaFieldCocpustartintenaShift = 6
	RegisterSarcocpuintenaFieldCocpustartintenaMask  = 0x40
)

// GetCocpustartintena RISCV_START_INT interrupt enable bit
func (r *RegisterSarcocpuintenaType) GetCocpustartintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintenaFieldCocpustartintenaMask) != 0
}

// SetCocpustartintena RISCV_START_INT interrupt enable bit
func (r *RegisterSarcocpuintenaType) SetCocpustartintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaFieldCocpustartintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaFieldCocpustartintenaMask)
	}
}

const (
	RegisterSarcocpuintenaFieldCocpuswintenaShift = 7
	RegisterSarcocpuintenaFieldCocpuswintenaMask  = 0x80
)

// GetCocpuswintena SW_INT interrupt enable bit
func (r *RegisterSarcocpuintenaType) GetCocpuswintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintenaFieldCocpuswintenaMask) != 0
}

// SetCocpuswintena SW_INT interrupt enable bit
func (r *RegisterSarcocpuintenaType) SetCocpuswintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaFieldCocpuswintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaFieldCocpuswintenaMask)
	}
}

const (
	RegisterSarcocpuintenaFieldCocpuswdintenaShift = 8
	RegisterSarcocpuintenaFieldCocpuswdintenaMask  = 0x100
)

// GetCocpuswdintena SWD_INT interrupt enable bit
func (r *RegisterSarcocpuintenaType) GetCocpuswdintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintenaFieldCocpuswdintenaMask) != 0
}

// SetCocpuswdintena SWD_INT interrupt enable bit
func (r *RegisterSarcocpuintenaType) SetCocpuswdintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaFieldCocpuswdintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaFieldCocpuswdintenaMask)
	}
}

// RegisterSarcocpuintstType Interrupt status bit of ULP-RISCV
type RegisterSarcocpuintstType uint32

func (r *RegisterSarcocpuintstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarcocpuintstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarcocpuintstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarcocpuintstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarcocpuintstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarcocpuintstFieldCocputouchdoneintstShift = 0
	RegisterSarcocpuintstFieldCocputouchdoneintstMask  = 0x1
)

// GetCocputouchdoneintst TOUCH_DONE_INT interrupt status bit
func (r *RegisterSarcocpuintstType) GetCocputouchdoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintstFieldCocputouchdoneintstMask) != 0
}

const (
	RegisterSarcocpuintstFieldCocputouchinactiveintstShift = 1
	RegisterSarcocpuintstFieldCocputouchinactiveintstMask  = 0x2
)

// GetCocputouchinactiveintst TOUCH_INACTIVE_INT interrupt status bit
func (r *RegisterSarcocpuintstType) GetCocputouchinactiveintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintstFieldCocputouchinactiveintstMask) != 0
}

const (
	RegisterSarcocpuintstFieldCocputouchactiveintstShift = 2
	RegisterSarcocpuintstFieldCocputouchactiveintstMask  = 0x4
)

// GetCocputouchactiveintst TOUCH_ACTIVE_INT interrupt status bit
func (r *RegisterSarcocpuintstType) GetCocputouchactiveintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintstFieldCocputouchactiveintstMask) != 0
}

const (
	RegisterSarcocpuintstFieldCocpusaradc1intstShift = 3
	RegisterSarcocpuintstFieldCocpusaradc1intstMask  = 0x8
)

// GetCocpusaradc1intst SARADC1_DONE_INT interrupt status bit
func (r *RegisterSarcocpuintstType) GetCocpusaradc1intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintstFieldCocpusaradc1intstMask) != 0
}

const (
	RegisterSarcocpuintstFieldCocpusaradc2intstShift = 4
	RegisterSarcocpuintstFieldCocpusaradc2intstMask  = 0x10
)

// GetCocpusaradc2intst SARADC2_DONE_INT interrupt status bit
func (r *RegisterSarcocpuintstType) GetCocpusaradc2intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintstFieldCocpusaradc2intstMask) != 0
}

const (
	RegisterSarcocpuintstFieldCocputsensintstShift = 5
	RegisterSarcocpuintstFieldCocputsensintstMask  = 0x20
)

// GetCocputsensintst TSENS_DONE_INT interrupt status bit
func (r *RegisterSarcocpuintstType) GetCocputsensintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintstFieldCocputsensintstMask) != 0
}

const (
	RegisterSarcocpuintstFieldCocpustartintstShift = 6
	RegisterSarcocpuintstFieldCocpustartintstMask  = 0x40
)

// GetCocpustartintst RISCV_START_INT interrupt status bit
func (r *RegisterSarcocpuintstType) GetCocpustartintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintstFieldCocpustartintstMask) != 0
}

const (
	RegisterSarcocpuintstFieldCocpuswintstShift = 7
	RegisterSarcocpuintstFieldCocpuswintstMask  = 0x80
)

// GetCocpuswintst SW_INT interrupt status bit
func (r *RegisterSarcocpuintstType) GetCocpuswintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintstFieldCocpuswintstMask) != 0
}

const (
	RegisterSarcocpuintstFieldCocpuswdintstShift = 8
	RegisterSarcocpuintstFieldCocpuswdintstMask  = 0x100
)

// GetCocpuswdintst SWD_INT interrupt status bit
func (r *RegisterSarcocpuintstType) GetCocpuswdintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintstFieldCocpuswdintstMask) != 0
}

// RegisterSarcocpuintclrType Interrupt clear bit of ULP-RISCV
type RegisterSarcocpuintclrType uint32

func (r *RegisterSarcocpuintclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarcocpuintclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarcocpuintclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarcocpuintclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarcocpuintclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarcocpuintclrFieldCocputouchdoneintclrShift = 0
	RegisterSarcocpuintclrFieldCocputouchdoneintclrMask  = 0x1
)

// SetCocputouchdoneintclr TOUCH_DONE_INT interrupt clear bit
func (r *RegisterSarcocpuintclrType) SetCocputouchdoneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintclrFieldCocputouchdoneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintclrFieldCocputouchdoneintclrMask)
	}
}

const (
	RegisterSarcocpuintclrFieldCocputouchinactiveintclrShift = 1
	RegisterSarcocpuintclrFieldCocputouchinactiveintclrMask  = 0x2
)

// SetCocputouchinactiveintclr TOUCH_INACTIVE_INT interrupt clear bit
func (r *RegisterSarcocpuintclrType) SetCocputouchinactiveintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintclrFieldCocputouchinactiveintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintclrFieldCocputouchinactiveintclrMask)
	}
}

const (
	RegisterSarcocpuintclrFieldCocputouchactiveintclrShift = 2
	RegisterSarcocpuintclrFieldCocputouchactiveintclrMask  = 0x4
)

// SetCocputouchactiveintclr TOUCH_ACTIVE_INT interrupt clear bit
func (r *RegisterSarcocpuintclrType) SetCocputouchactiveintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintclrFieldCocputouchactiveintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintclrFieldCocputouchactiveintclrMask)
	}
}

const (
	RegisterSarcocpuintclrFieldCocpusaradc1intclrShift = 3
	RegisterSarcocpuintclrFieldCocpusaradc1intclrMask  = 0x8
)

// SetCocpusaradc1intclr SARADC1_DONE_INT interrupt clear bit
func (r *RegisterSarcocpuintclrType) SetCocpusaradc1intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintclrFieldCocpusaradc1intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintclrFieldCocpusaradc1intclrMask)
	}
}

const (
	RegisterSarcocpuintclrFieldCocpusaradc2intclrShift = 4
	RegisterSarcocpuintclrFieldCocpusaradc2intclrMask  = 0x10
)

// SetCocpusaradc2intclr SARADC2_DONE_INT interrupt clear bit
func (r *RegisterSarcocpuintclrType) SetCocpusaradc2intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintclrFieldCocpusaradc2intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintclrFieldCocpusaradc2intclrMask)
	}
}

const (
	RegisterSarcocpuintclrFieldCocputsensintclrShift = 5
	RegisterSarcocpuintclrFieldCocputsensintclrMask  = 0x20
)

// SetCocputsensintclr TSENS_DONE_INT interrupt clear bit
func (r *RegisterSarcocpuintclrType) SetCocputsensintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintclrFieldCocputsensintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintclrFieldCocputsensintclrMask)
	}
}

const (
	RegisterSarcocpuintclrFieldCocpustartintclrShift = 6
	RegisterSarcocpuintclrFieldCocpustartintclrMask  = 0x40
)

// SetCocpustartintclr RISCV_START_INT interrupt clear bit
func (r *RegisterSarcocpuintclrType) SetCocpustartintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintclrFieldCocpustartintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintclrFieldCocpustartintclrMask)
	}
}

const (
	RegisterSarcocpuintclrFieldCocpuswintclrShift = 7
	RegisterSarcocpuintclrFieldCocpuswintclrMask  = 0x80
)

// SetCocpuswintclr SW_INT interrupt clear bit
func (r *RegisterSarcocpuintclrType) SetCocpuswintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintclrFieldCocpuswintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintclrFieldCocpuswintclrMask)
	}
}

const (
	RegisterSarcocpuintclrFieldCocpuswdintclrShift = 8
	RegisterSarcocpuintclrFieldCocpuswdintclrMask  = 0x100
)

// SetCocpuswdintclr SWD_INT interrupt clear bit
func (r *RegisterSarcocpuintclrType) SetCocpuswdintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintclrFieldCocpuswdintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintclrFieldCocpuswdintclrMask)
	}
}

// RegisterSarcocpudebugType ULP-RISCV debug register
type RegisterSarcocpudebugType uint32

func (r *RegisterSarcocpudebugType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarcocpudebugType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarcocpudebugType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarcocpudebugType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarcocpudebugType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarcocpudebugFieldCocpupcShift = 0
	RegisterSarcocpudebugFieldCocpupcMask  = 0x1fff
)

// GetCocpupc ULP-RISCV Program counter
func (r *RegisterSarcocpudebugType) GetCocpupc() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpudebugFieldCocpupcMask) >> RegisterSarcocpudebugFieldCocpupcShift)
}

const (
	RegisterSarcocpudebugFieldCocpumemvldShift = 13
	RegisterSarcocpudebugFieldCocpumemvldMask  = 0x2000
)

// GetCocpumemvld ULP-RISCV memory valid output
func (r *RegisterSarcocpudebugType) GetCocpumemvld() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpudebugFieldCocpumemvldMask) != 0
}

const (
	RegisterSarcocpudebugFieldCocpumemrdyShift = 14
	RegisterSarcocpudebugFieldCocpumemrdyMask  = 0x4000
)

// GetCocpumemrdy ULP-RISCV memory ready input
func (r *RegisterSarcocpudebugType) GetCocpumemrdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpudebugFieldCocpumemrdyMask) != 0
}

const (
	RegisterSarcocpudebugFieldCocpumemwenShift = 15
	RegisterSarcocpudebugFieldCocpumemwenMask  = 0x78000
)

// GetCocpumemwen ULP-RISCV memory write enable output
func (r *RegisterSarcocpudebugType) GetCocpumemwen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpudebugFieldCocpumemwenMask) >> RegisterSarcocpudebugFieldCocpumemwenShift)
}

const (
	RegisterSarcocpudebugFieldCocpumemaddrShift = 19
	RegisterSarcocpudebugFieldCocpumemaddrMask  = 0xfff80000
)

// GetCocpumemaddr ULP-RISCV memory address output
func (r *RegisterSarcocpudebugType) GetCocpumemaddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpudebugFieldCocpumemaddrMask) >> RegisterSarcocpudebugFieldCocpumemaddrShift)
}

// RegisterSarhallctrlType hall control
type RegisterSarhallctrlType uint32

func (r *RegisterSarhallctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarhallctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarhallctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarhallctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarhallctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarhallctrlFieldXpdhallShift = 28
	RegisterSarhallctrlFieldXpdhallMask  = 0x10000000
)

// GetXpdhall Power on hall sensor and connect to VP and VN
func (r *RegisterSarhallctrlType) GetXpdhall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarhallctrlFieldXpdhallMask) != 0
}

// SetXpdhall Power on hall sensor and connect to VP and VN
func (r *RegisterSarhallctrlType) SetXpdhall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarhallctrlFieldXpdhallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarhallctrlFieldXpdhallMask)
	}
}

const (
	RegisterSarhallctrlFieldXpdhallforceShift = 29
	RegisterSarhallctrlFieldXpdhallforceMask  = 0x20000000
)

// GetXpdhallforce 1: XPD HALL is controlled by SW. 0: XPD HALL is controlled by FSM in ULP-coprocessor
func (r *RegisterSarhallctrlType) GetXpdhallforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarhallctrlFieldXpdhallforceMask) != 0
}

// SetXpdhallforce 1: XPD HALL is controlled by SW. 0: XPD HALL is controlled by FSM in ULP-coprocessor
func (r *RegisterSarhallctrlType) SetXpdhallforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarhallctrlFieldXpdhallforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarhallctrlFieldXpdhallforceMask)
	}
}

const (
	RegisterSarhallctrlFieldHallphaseShift = 30
	RegisterSarhallctrlFieldHallphaseMask  = 0x40000000
)

// GetHallphase Reverse phase of hall sensor
func (r *RegisterSarhallctrlType) GetHallphase() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarhallctrlFieldHallphaseMask) != 0
}

// SetHallphase Reverse phase of hall sensor
func (r *RegisterSarhallctrlType) SetHallphase(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarhallctrlFieldHallphaseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarhallctrlFieldHallphaseMask)
	}
}

const (
	RegisterSarhallctrlFieldHallphaseforceShift = 31
	RegisterSarhallctrlFieldHallphaseforceMask  = 0x80000000
)

// GetHallphaseforce 1: HALL PHASE is controlled by SW 0: HALL PHASE is controlled by FSM in ULP-coprocessor
func (r *RegisterSarhallctrlType) GetHallphaseforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarhallctrlFieldHallphaseforceMask) != 0
}

// SetHallphaseforce 1: HALL PHASE is controlled by SW 0: HALL PHASE is controlled by FSM in ULP-coprocessor
func (r *RegisterSarhallctrlType) SetHallphaseforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarhallctrlFieldHallphaseforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarhallctrlFieldHallphaseforceMask)
	}
}

// RegisterSarnouseType sar nouse
type RegisterSarnouseType uint32

func (r *RegisterSarnouseType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarnouseType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarnouseType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarnouseType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarnouseType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarnouseFieldSarnouseShift = 0
	RegisterSarnouseFieldSarnouseMask  = 0xffffffff
)

// GetSarnouse sar nouse
func (r *RegisterSarnouseType) GetSarnouse() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSarnouseFieldSarnouseMask) >> RegisterSarnouseFieldSarnouseShift)
}

// SetSarnouse sar nouse
func (r *RegisterSarnouseType) SetSarnouse(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarnouseFieldSarnouseMask)|(uint32(value)<<RegisterSarnouseFieldSarnouseShift))
}

// RegisterSariomuxconfType Configure and reset IO MUX
type RegisterSariomuxconfType uint32

func (r *RegisterSariomuxconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSariomuxconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSariomuxconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSariomuxconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSariomuxconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSariomuxconfFieldIomuxresetShift = 30
	RegisterSariomuxconfFieldIomuxresetMask  = 0x40000000
)

// GetIomuxreset Reset IO MUX by software
func (r *RegisterSariomuxconfType) GetIomuxreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSariomuxconfFieldIomuxresetMask) != 0
}

// SetIomuxreset Reset IO MUX by software
func (r *RegisterSariomuxconfType) SetIomuxreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSariomuxconfFieldIomuxresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSariomuxconfFieldIomuxresetMask)
	}
}

const (
	RegisterSariomuxconfFieldIomuxclkgateenShift = 31
	RegisterSariomuxconfFieldIomuxclkgateenMask  = 0x80000000
)

// GetIomuxclkgateen IO MUX clock gate enable bit
func (r *RegisterSariomuxconfType) GetIomuxclkgateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSariomuxconfFieldIomuxclkgateenMask) != 0
}

// SetIomuxclkgateen IO MUX clock gate enable bit
func (r *RegisterSariomuxconfType) SetIomuxclkgateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSariomuxconfFieldIomuxclkgateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSariomuxconfFieldIomuxclkgateenMask)
	}
}

// RegisterSardateType Version Control Register
type RegisterSardateType uint32

func (r *RegisterSardateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSardateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSardateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSardateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSardateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSardateFieldSardateShift = 0
	RegisterSardateFieldSardateMask  = 0xfffffff
)

// GetSardate Version Control Register
func (r *RegisterSardateType) GetSardate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSardateFieldSardateMask) >> RegisterSardateFieldSardateShift)
}

// SetSardate Version Control Register
func (r *RegisterSardateType) SetSardate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSardateFieldSardateMask)|(uint32(value)<<RegisterSardateFieldSardateShift))
}
