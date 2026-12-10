//go:build xtensa && lx7 && atomics && (esp32s3 || esp32s3qemu)

package sens

import (
	"unsafe"
	"volatile"
)

var (
	Sens = (*_sens)(unsafe.Pointer(uintptr(0x60008800)))
)

type _sens struct {
	Sarreader1ctrl     RegisterSarreader1ctrlType
	Sarreader1status   RegisterSarreader1statusType
	Sarmeas1ctrl1      RegisterSarmeas1ctrl1Type
	Sarmeas1ctrl2      RegisterSarmeas1ctrl2Type
	Sarmeas1mux        RegisterSarmeas1muxType
	Saratten1          RegisterSaratten1Type
	Sarampctrl1        RegisterSarampctrl1Type
	Sarampctrl2        RegisterSarampctrl2Type
	Sarampctrl3        RegisterSarampctrl3Type
	Sarreader2ctrl     RegisterSarreader2ctrlType
	Sarreader2status   RegisterSarreader2statusType
	Sarmeas2ctrl1      RegisterSarmeas2ctrl1Type
	Sarmeas2ctrl2      RegisterSarmeas2ctrl2Type
	Sarmeas2mux        RegisterSarmeas2muxType
	Saratten2          RegisterSaratten2Type
	Sarpowerxpdsar     RegisterSarpowerxpdsarType
	Sarslaveaddr1      RegisterSarslaveaddr1Type
	Sarslaveaddr2      RegisterSarslaveaddr2Type
	Sarslaveaddr3      RegisterSarslaveaddr3Type
	Sarslaveaddr4      RegisterSarslaveaddr4Type
	Sartsensctrl       RegisterSartsensctrlType
	Sartsensctrl2      RegisterSartsensctrl2Type
	Sari2cctrl         RegisterSari2cctrlType
	Sartouchconf       RegisterSartouchconfType
	Sartouchdenoise    RegisterSartouchdenoiseType
	Sartouchthres1     RegisterSartouchthres1Type
	Sartouchthres2     RegisterSartouchthres2Type
	Sartouchthres3     RegisterSartouchthres3Type
	Sartouchthres4     RegisterSartouchthres4Type
	Sartouchthres5     RegisterSartouchthres5Type
	Sartouchthres6     RegisterSartouchthres6Type
	Sartouchthres7     RegisterSartouchthres7Type
	Sartouchthres8     RegisterSartouchthres8Type
	Sartouchthres9     RegisterSartouchthres9Type
	Sartouchthres10    RegisterSartouchthres10Type
	Sartouchthres11    RegisterSartouchthres11Type
	Sartouchthres12    RegisterSartouchthres12Type
	Sartouchthres13    RegisterSartouchthres13Type
	Sartouchthres14    RegisterSartouchthres14Type
	Sartouchchnst      RegisterSartouchchnstType
	Sartouchstatus0    RegisterSartouchstatus0Type
	Sartouchstatus1    RegisterSartouchstatus1Type
	Sartouchstatus2    RegisterSartouchstatus2Type
	Sartouchstatus3    RegisterSartouchstatus3Type
	Sartouchstatus4    RegisterSartouchstatus4Type
	Sartouchstatus5    RegisterSartouchstatus5Type
	Sartouchstatus6    RegisterSartouchstatus6Type
	Sartouchstatus7    RegisterSartouchstatus7Type
	Sartouchstatus8    RegisterSartouchstatus8Type
	Sartouchstatus9    RegisterSartouchstatus9Type
	Sartouchstatus10   RegisterSartouchstatus10Type
	Sartouchstatus11   RegisterSartouchstatus11Type
	Sartouchstatus12   RegisterSartouchstatus12Type
	Sartouchstatus13   RegisterSartouchstatus13Type
	Sartouchstatus14   RegisterSartouchstatus14Type
	Sartouchstatus15   RegisterSartouchstatus15Type
	Sartouchstatus16   RegisterSartouchstatus16Type
	Sarcocpustate      RegisterSarcocpustateType
	Sarcocpuintraw     RegisterSarcocpuintrawType
	Sarcocpuintena     RegisterSarcocpuintenaType
	Sarcocpuintst      RegisterSarcocpuintstType
	Sarcocpuintclr     RegisterSarcocpuintclrType
	Sarcocpudebug      RegisterSarcocpudebugType
	Sarhallctrl        RegisterSarhallctrlType
	Sarnouse           RegisterSarnouseType
	Sarpericlkgateconf RegisterSarpericlkgateconfType
	Sarperiresetconf   RegisterSarperiresetconfType
	Sarcocpuintenaw1ts RegisterSarcocpuintenaw1tsType
	Sarcocpuintenaw1tc RegisterSarcocpuintenaw1tcType
	Sardebugconf       RegisterSardebugconfType
	_                  [228]byte
	Sarsardate         RegisterSarsardateType
}

// RegisterSarreader1ctrlType configure saradc1 reader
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
	RegisterSarreader1ctrlFieldSarsar1clkdivShift = 0
	RegisterSarreader1ctrlFieldSarsar1clkdivMask  = 0xff
)

// GetSarsar1clkdiv clock divider
func (r *RegisterSarreader1ctrlType) GetSarsar1clkdiv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarreader1ctrlFieldSarsar1clkdivMask) >> RegisterSarreader1ctrlFieldSarsar1clkdivShift)
}

// SetSarsar1clkdiv clock divider
func (r *RegisterSarreader1ctrlType) SetSarsar1clkdiv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarreader1ctrlFieldSarsar1clkdivMask)|(uint32(value)<<RegisterSarreader1ctrlFieldSarsar1clkdivShift))
}

const (
	RegisterSarreader1ctrlFieldSarsar1clkgatedShift = 18
	RegisterSarreader1ctrlFieldSarsar1clkgatedMask  = 0x40000
)

// GetSarsar1clkgated no public
func (r *RegisterSarreader1ctrlType) GetSarsar1clkgated() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarreader1ctrlFieldSarsar1clkgatedMask) != 0
}

// SetSarsar1clkgated no public
func (r *RegisterSarreader1ctrlType) SetSarsar1clkgated(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarreader1ctrlFieldSarsar1clkgatedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarreader1ctrlFieldSarsar1clkgatedMask)
	}
}

const (
	RegisterSarreader1ctrlFieldSarsar1samplenumShift = 19
	RegisterSarreader1ctrlFieldSarsar1samplenumMask  = 0x7f80000
)

// GetSarsar1samplenum no public
func (r *RegisterSarreader1ctrlType) GetSarsar1samplenum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarreader1ctrlFieldSarsar1samplenumMask) >> RegisterSarreader1ctrlFieldSarsar1samplenumShift)
}

// SetSarsar1samplenum no public
func (r *RegisterSarreader1ctrlType) SetSarsar1samplenum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarreader1ctrlFieldSarsar1samplenumMask)|(uint32(value)<<RegisterSarreader1ctrlFieldSarsar1samplenumShift))
}

const (
	RegisterSarreader1ctrlFieldSarsar1datainvShift = 28
	RegisterSarreader1ctrlFieldSarsar1datainvMask  = 0x10000000
)

// GetSarsar1datainv Invert SAR ADC1 data
func (r *RegisterSarreader1ctrlType) GetSarsar1datainv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarreader1ctrlFieldSarsar1datainvMask) != 0
}

// SetSarsar1datainv Invert SAR ADC1 data
func (r *RegisterSarreader1ctrlType) SetSarsar1datainv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarreader1ctrlFieldSarsar1datainvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarreader1ctrlFieldSarsar1datainvMask)
	}
}

const (
	RegisterSarreader1ctrlFieldSarsar1intenShift = 29
	RegisterSarreader1ctrlFieldSarsar1intenMask  = 0x20000000
)

// GetSarsar1inten enable saradc1 to send out interrupt
func (r *RegisterSarreader1ctrlType) GetSarsar1inten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarreader1ctrlFieldSarsar1intenMask) != 0
}

// SetSarsar1inten enable saradc1 to send out interrupt
func (r *RegisterSarreader1ctrlType) SetSarsar1inten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarreader1ctrlFieldSarsar1intenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarreader1ctrlFieldSarsar1intenMask)
	}
}

// RegisterSarreader1statusType get saradc1 reader controller status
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
	RegisterSarreader1statusFieldSarsar1readerstatusShift = 0
	RegisterSarreader1statusFieldSarsar1readerstatusMask  = 0xffffffff
)

// GetSarsar1readerstatus get saradc1 reader controller status
func (r *RegisterSarreader1statusType) GetSarsar1readerstatus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSarreader1statusFieldSarsar1readerstatusMask) >> RegisterSarreader1statusFieldSarsar1readerstatusShift)
}

// RegisterSarmeas1ctrl1Type no public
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
	RegisterSarmeas1ctrl1FieldForcexpdampShift = 24
	RegisterSarmeas1ctrl1FieldForcexpdampMask  = 0x3000000
)

// GetForcexpdamp no public
func (r *RegisterSarmeas1ctrl1Type) GetForcexpdamp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas1ctrl1FieldForcexpdampMask) >> RegisterSarmeas1ctrl1FieldForcexpdampShift)
}

// SetForcexpdamp no public
func (r *RegisterSarmeas1ctrl1Type) SetForcexpdamp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas1ctrl1FieldForcexpdampMask)|(uint32(value)<<RegisterSarmeas1ctrl1FieldForcexpdampShift))
}

const (
	RegisterSarmeas1ctrl1FieldAmprstfbforceShift = 26
	RegisterSarmeas1ctrl1FieldAmprstfbforceMask  = 0xc000000
)

// GetAmprstfbforce no public
func (r *RegisterSarmeas1ctrl1Type) GetAmprstfbforce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas1ctrl1FieldAmprstfbforceMask) >> RegisterSarmeas1ctrl1FieldAmprstfbforceShift)
}

// SetAmprstfbforce no public
func (r *RegisterSarmeas1ctrl1Type) SetAmprstfbforce(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas1ctrl1FieldAmprstfbforceMask)|(uint32(value)<<RegisterSarmeas1ctrl1FieldAmprstfbforceShift))
}

const (
	RegisterSarmeas1ctrl1FieldAmpshortrefforceShift = 28
	RegisterSarmeas1ctrl1FieldAmpshortrefforceMask  = 0x30000000
)

// GetAmpshortrefforce no public
func (r *RegisterSarmeas1ctrl1Type) GetAmpshortrefforce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas1ctrl1FieldAmpshortrefforceMask) >> RegisterSarmeas1ctrl1FieldAmpshortrefforceShift)
}

// SetAmpshortrefforce no public
func (r *RegisterSarmeas1ctrl1Type) SetAmpshortrefforce(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas1ctrl1FieldAmpshortrefforceMask)|(uint32(value)<<RegisterSarmeas1ctrl1FieldAmpshortrefforceShift))
}

const (
	RegisterSarmeas1ctrl1FieldAmpshortrefgndforceShift = 30
	RegisterSarmeas1ctrl1FieldAmpshortrefgndforceMask  = 0xc0000000
)

// GetAmpshortrefgndforce no public
func (r *RegisterSarmeas1ctrl1Type) GetAmpshortrefgndforce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas1ctrl1FieldAmpshortrefgndforceMask) >> RegisterSarmeas1ctrl1FieldAmpshortrefgndforceShift)
}

// SetAmpshortrefgndforce no public
func (r *RegisterSarmeas1ctrl1Type) SetAmpshortrefgndforce(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas1ctrl1FieldAmpshortrefgndforceMask)|(uint32(value)<<RegisterSarmeas1ctrl1FieldAmpshortrefgndforceShift))
}

// RegisterSarmeas1ctrl2Type configure saradc1 controller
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

// GetMeas1donesar SAR ADC1 conversion done indication
func (r *RegisterSarmeas1ctrl2Type) GetMeas1donesar() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas1ctrl2FieldMeas1donesarMask) != 0
}

const (
	RegisterSarmeas1ctrl2FieldMeas1startsarShift = 17
	RegisterSarmeas1ctrl2FieldMeas1startsarMask  = 0x20000
)

// GetMeas1startsar SAR ADC1 controller (in RTC) starts conversion
func (r *RegisterSarmeas1ctrl2Type) GetMeas1startsar() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas1ctrl2FieldMeas1startsarMask) != 0
}

// SetMeas1startsar SAR ADC1 controller (in RTC) starts conversion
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

// GetMeas1startforce 1: SAR ADC1 controller (in RTC) is started by SW
func (r *RegisterSarmeas1ctrl2Type) GetMeas1startforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas1ctrl2FieldMeas1startforceMask) != 0
}

// SetMeas1startforce 1: SAR ADC1 controller (in RTC) is started by SW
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

// GetSar1enpad SAR ADC1 pad enable bitmap
func (r *RegisterSarmeas1ctrl2Type) GetSar1enpad() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas1ctrl2FieldSar1enpadMask) >> RegisterSarmeas1ctrl2FieldSar1enpadShift)
}

// SetSar1enpad SAR ADC1 pad enable bitmap
func (r *RegisterSarmeas1ctrl2Type) SetSar1enpad(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas1ctrl2FieldSar1enpadMask)|(uint32(value)<<RegisterSarmeas1ctrl2FieldSar1enpadShift))
}

const (
	RegisterSarmeas1ctrl2FieldSar1enpadforceShift = 31
	RegisterSarmeas1ctrl2FieldSar1enpadforceMask  = 0x80000000
)

// GetSar1enpadforce 1: SAR ADC1 pad enable bitmap is controlled by SW
func (r *RegisterSarmeas1ctrl2Type) GetSar1enpadforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas1ctrl2FieldSar1enpadforceMask) != 0
}

// SetSar1enpadforce 1: SAR ADC1 pad enable bitmap is controlled by SW
func (r *RegisterSarmeas1ctrl2Type) SetSar1enpadforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarmeas1ctrl2FieldSar1enpadforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas1ctrl2FieldSar1enpadforceMask)
	}
}

// RegisterSarmeas1muxType configure saradc1 controller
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

// RegisterSaratten1Type configure saradc1 controller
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

// GetSar1atten 2-bit attenuation for each pad
func (r *RegisterSaratten1Type) GetSar1atten() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSaratten1FieldSar1attenMask) >> RegisterSaratten1FieldSar1attenShift)
}

// SetSar1atten 2-bit attenuation for each pad
func (r *RegisterSaratten1Type) SetSar1atten(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSaratten1FieldSar1attenMask)|(uint32(value)<<RegisterSaratten1FieldSar1attenShift))
}

// RegisterSarampctrl1Type no public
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

// GetSarampwait1 no public
func (r *RegisterSarampctrl1Type) GetSarampwait1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarampctrl1FieldSarampwait1Mask) >> RegisterSarampctrl1FieldSarampwait1Shift)
}

// SetSarampwait1 no public
func (r *RegisterSarampctrl1Type) SetSarampwait1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarampctrl1FieldSarampwait1Mask)|(uint32(value)<<RegisterSarampctrl1FieldSarampwait1Shift))
}

const (
	RegisterSarampctrl1FieldSarampwait2Shift = 16
	RegisterSarampctrl1FieldSarampwait2Mask  = 0xffff0000
)

// GetSarampwait2 no public
func (r *RegisterSarampctrl1Type) GetSarampwait2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarampctrl1FieldSarampwait2Mask) >> RegisterSarampctrl1FieldSarampwait2Shift)
}

// SetSarampwait2 no public
func (r *RegisterSarampctrl1Type) SetSarampwait2(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarampctrl1FieldSarampwait2Mask)|(uint32(value)<<RegisterSarampctrl1FieldSarampwait2Shift))
}

// RegisterSarampctrl2Type no public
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
	RegisterSarampctrl2FieldSarsar1dacxpdfsmidleShift = 0
	RegisterSarampctrl2FieldSarsar1dacxpdfsmidleMask  = 0x1
)

// GetSarsar1dacxpdfsmidle no public
func (r *RegisterSarampctrl2Type) GetSarsar1dacxpdfsmidle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarampctrl2FieldSarsar1dacxpdfsmidleMask) != 0
}

// SetSarsar1dacxpdfsmidle no public
func (r *RegisterSarampctrl2Type) SetSarsar1dacxpdfsmidle(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarampctrl2FieldSarsar1dacxpdfsmidleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarampctrl2FieldSarsar1dacxpdfsmidleMask)
	}
}

const (
	RegisterSarampctrl2FieldSarxpdsarampfsmidleShift = 1
	RegisterSarampctrl2FieldSarxpdsarampfsmidleMask  = 0x2
)

// GetSarxpdsarampfsmidle no public
func (r *RegisterSarampctrl2Type) GetSarxpdsarampfsmidle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarampctrl2FieldSarxpdsarampfsmidleMask) != 0
}

// SetSarxpdsarampfsmidle no public
func (r *RegisterSarampctrl2Type) SetSarxpdsarampfsmidle(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarampctrl2FieldSarxpdsarampfsmidleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarampctrl2FieldSarxpdsarampfsmidleMask)
	}
}

const (
	RegisterSarampctrl2FieldSaramprstfbfsmidleShift = 2
	RegisterSarampctrl2FieldSaramprstfbfsmidleMask  = 0x4
)

// GetSaramprstfbfsmidle no public
func (r *RegisterSarampctrl2Type) GetSaramprstfbfsmidle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarampctrl2FieldSaramprstfbfsmidleMask) != 0
}

// SetSaramprstfbfsmidle no public
func (r *RegisterSarampctrl2Type) SetSaramprstfbfsmidle(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarampctrl2FieldSaramprstfbfsmidleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarampctrl2FieldSaramprstfbfsmidleMask)
	}
}

const (
	RegisterSarampctrl2FieldSarampshortreffsmidleShift = 3
	RegisterSarampctrl2FieldSarampshortreffsmidleMask  = 0x8
)

// GetSarampshortreffsmidle no public
func (r *RegisterSarampctrl2Type) GetSarampshortreffsmidle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarampctrl2FieldSarampshortreffsmidleMask) != 0
}

// SetSarampshortreffsmidle no public
func (r *RegisterSarampctrl2Type) SetSarampshortreffsmidle(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarampctrl2FieldSarampshortreffsmidleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarampctrl2FieldSarampshortreffsmidleMask)
	}
}

const (
	RegisterSarampctrl2FieldSarampshortrefgndfsmidleShift = 4
	RegisterSarampctrl2FieldSarampshortrefgndfsmidleMask  = 0x10
)

// GetSarampshortrefgndfsmidle no public
func (r *RegisterSarampctrl2Type) GetSarampshortrefgndfsmidle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarampctrl2FieldSarampshortrefgndfsmidleMask) != 0
}

// SetSarampshortrefgndfsmidle no public
func (r *RegisterSarampctrl2Type) SetSarampshortrefgndfsmidle(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarampctrl2FieldSarampshortrefgndfsmidleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarampctrl2FieldSarampshortrefgndfsmidleMask)
	}
}

const (
	RegisterSarampctrl2FieldSarxpdsarfsmidleShift = 5
	RegisterSarampctrl2FieldSarxpdsarfsmidleMask  = 0x20
)

// GetSarxpdsarfsmidle no public
func (r *RegisterSarampctrl2Type) GetSarxpdsarfsmidle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarampctrl2FieldSarxpdsarfsmidleMask) != 0
}

// SetSarxpdsarfsmidle no public
func (r *RegisterSarampctrl2Type) SetSarxpdsarfsmidle(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarampctrl2FieldSarxpdsarfsmidleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarampctrl2FieldSarxpdsarfsmidleMask)
	}
}

const (
	RegisterSarampctrl2FieldSarrstbfsmidleShift = 6
	RegisterSarampctrl2FieldSarrstbfsmidleMask  = 0x40
)

// GetSarrstbfsmidle no public
func (r *RegisterSarampctrl2Type) GetSarrstbfsmidle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarampctrl2FieldSarrstbfsmidleMask) != 0
}

// SetSarrstbfsmidle no public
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

// GetSarampwait3 no public
func (r *RegisterSarampctrl2Type) GetSarampwait3() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarampctrl2FieldSarampwait3Mask) >> RegisterSarampctrl2FieldSarampwait3Shift)
}

// SetSarampwait3 no public
func (r *RegisterSarampctrl2Type) SetSarampwait3(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarampctrl2FieldSarampwait3Mask)|(uint32(value)<<RegisterSarampctrl2FieldSarampwait3Shift))
}

// RegisterSarampctrl3Type no public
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

// GetSar1dacxpdfsm no public
func (r *RegisterSarampctrl3Type) GetSar1dacxpdfsm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarampctrl3FieldSar1dacxpdfsmMask) >> RegisterSarampctrl3FieldSar1dacxpdfsmShift)
}

// SetSar1dacxpdfsm no public
func (r *RegisterSarampctrl3Type) SetSar1dacxpdfsm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarampctrl3FieldSar1dacxpdfsmMask)|(uint32(value)<<RegisterSarampctrl3FieldSar1dacxpdfsmShift))
}

const (
	RegisterSarampctrl3FieldXpdsarampfsmShift = 4
	RegisterSarampctrl3FieldXpdsarampfsmMask  = 0xf0
)

// GetXpdsarampfsm no public
func (r *RegisterSarampctrl3Type) GetXpdsarampfsm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarampctrl3FieldXpdsarampfsmMask) >> RegisterSarampctrl3FieldXpdsarampfsmShift)
}

// SetXpdsarampfsm no public
func (r *RegisterSarampctrl3Type) SetXpdsarampfsm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarampctrl3FieldXpdsarampfsmMask)|(uint32(value)<<RegisterSarampctrl3FieldXpdsarampfsmShift))
}

const (
	RegisterSarampctrl3FieldAmprstfbfsmShift = 8
	RegisterSarampctrl3FieldAmprstfbfsmMask  = 0xf00
)

// GetAmprstfbfsm no public
func (r *RegisterSarampctrl3Type) GetAmprstfbfsm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarampctrl3FieldAmprstfbfsmMask) >> RegisterSarampctrl3FieldAmprstfbfsmShift)
}

// SetAmprstfbfsm no public
func (r *RegisterSarampctrl3Type) SetAmprstfbfsm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarampctrl3FieldAmprstfbfsmMask)|(uint32(value)<<RegisterSarampctrl3FieldAmprstfbfsmShift))
}

const (
	RegisterSarampctrl3FieldAmpshortreffsmShift = 12
	RegisterSarampctrl3FieldAmpshortreffsmMask  = 0xf000
)

// GetAmpshortreffsm no public
func (r *RegisterSarampctrl3Type) GetAmpshortreffsm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarampctrl3FieldAmpshortreffsmMask) >> RegisterSarampctrl3FieldAmpshortreffsmShift)
}

// SetAmpshortreffsm no public
func (r *RegisterSarampctrl3Type) SetAmpshortreffsm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarampctrl3FieldAmpshortreffsmMask)|(uint32(value)<<RegisterSarampctrl3FieldAmpshortreffsmShift))
}

const (
	RegisterSarampctrl3FieldAmpshortrefgndfsmShift = 16
	RegisterSarampctrl3FieldAmpshortrefgndfsmMask  = 0xf0000
)

// GetAmpshortrefgndfsm no public
func (r *RegisterSarampctrl3Type) GetAmpshortrefgndfsm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarampctrl3FieldAmpshortrefgndfsmMask) >> RegisterSarampctrl3FieldAmpshortrefgndfsmShift)
}

// SetAmpshortrefgndfsm no public
func (r *RegisterSarampctrl3Type) SetAmpshortrefgndfsm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarampctrl3FieldAmpshortrefgndfsmMask)|(uint32(value)<<RegisterSarampctrl3FieldAmpshortrefgndfsmShift))
}

const (
	RegisterSarampctrl3FieldXpdsarfsmShift = 20
	RegisterSarampctrl3FieldXpdsarfsmMask  = 0xf00000
)

// GetXpdsarfsm no public
func (r *RegisterSarampctrl3Type) GetXpdsarfsm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarampctrl3FieldXpdsarfsmMask) >> RegisterSarampctrl3FieldXpdsarfsmShift)
}

// SetXpdsarfsm no public
func (r *RegisterSarampctrl3Type) SetXpdsarfsm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarampctrl3FieldXpdsarfsmMask)|(uint32(value)<<RegisterSarampctrl3FieldXpdsarfsmShift))
}

const (
	RegisterSarampctrl3FieldRstbfsmShift = 24
	RegisterSarampctrl3FieldRstbfsmMask  = 0xf000000
)

// GetRstbfsm no public
func (r *RegisterSarampctrl3Type) GetRstbfsm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarampctrl3FieldRstbfsmMask) >> RegisterSarampctrl3FieldRstbfsmShift)
}

// SetRstbfsm no public
func (r *RegisterSarampctrl3Type) SetRstbfsm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarampctrl3FieldRstbfsmMask)|(uint32(value)<<RegisterSarampctrl3FieldRstbfsmShift))
}

// RegisterSarreader2ctrlType configure saradc2 reader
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
	RegisterSarreader2ctrlFieldSarsar2clkdivShift = 0
	RegisterSarreader2ctrlFieldSarsar2clkdivMask  = 0xff
)

// GetSarsar2clkdiv clock divider
func (r *RegisterSarreader2ctrlType) GetSarsar2clkdiv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarreader2ctrlFieldSarsar2clkdivMask) >> RegisterSarreader2ctrlFieldSarsar2clkdivShift)
}

// SetSarsar2clkdiv clock divider
func (r *RegisterSarreader2ctrlType) SetSarsar2clkdiv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarreader2ctrlFieldSarsar2clkdivMask)|(uint32(value)<<RegisterSarreader2ctrlFieldSarsar2clkdivShift))
}

const (
	RegisterSarreader2ctrlFieldSarsar2waitarbcycleShift = 16
	RegisterSarreader2ctrlFieldSarsar2waitarbcycleMask  = 0x30000
)

// GetSarsar2waitarbcycle wait arbit stable after sar_done
func (r *RegisterSarreader2ctrlType) GetSarsar2waitarbcycle() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarreader2ctrlFieldSarsar2waitarbcycleMask) >> RegisterSarreader2ctrlFieldSarsar2waitarbcycleShift)
}

// SetSarsar2waitarbcycle wait arbit stable after sar_done
func (r *RegisterSarreader2ctrlType) SetSarsar2waitarbcycle(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarreader2ctrlFieldSarsar2waitarbcycleMask)|(uint32(value)<<RegisterSarreader2ctrlFieldSarsar2waitarbcycleShift))
}

const (
	RegisterSarreader2ctrlFieldSarsar2clkgatedShift = 18
	RegisterSarreader2ctrlFieldSarsar2clkgatedMask  = 0x40000
)

// GetSarsar2clkgated ******* Description ***********
func (r *RegisterSarreader2ctrlType) GetSarsar2clkgated() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarreader2ctrlFieldSarsar2clkgatedMask) != 0
}

// SetSarsar2clkgated ******* Description ***********
func (r *RegisterSarreader2ctrlType) SetSarsar2clkgated(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarreader2ctrlFieldSarsar2clkgatedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarreader2ctrlFieldSarsar2clkgatedMask)
	}
}

const (
	RegisterSarreader2ctrlFieldSarsar2samplenumShift = 19
	RegisterSarreader2ctrlFieldSarsar2samplenumMask  = 0x7f80000
)

// GetSarsar2samplenum ******* Description ***********
func (r *RegisterSarreader2ctrlType) GetSarsar2samplenum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarreader2ctrlFieldSarsar2samplenumMask) >> RegisterSarreader2ctrlFieldSarsar2samplenumShift)
}

// SetSarsar2samplenum ******* Description ***********
func (r *RegisterSarreader2ctrlType) SetSarsar2samplenum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarreader2ctrlFieldSarsar2samplenumMask)|(uint32(value)<<RegisterSarreader2ctrlFieldSarsar2samplenumShift))
}

const (
	RegisterSarreader2ctrlFieldSarsar2datainvShift = 29
	RegisterSarreader2ctrlFieldSarsar2datainvMask  = 0x20000000
)

// GetSarsar2datainv Invert SAR ADC2 data
func (r *RegisterSarreader2ctrlType) GetSarsar2datainv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarreader2ctrlFieldSarsar2datainvMask) != 0
}

// SetSarsar2datainv Invert SAR ADC2 data
func (r *RegisterSarreader2ctrlType) SetSarsar2datainv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarreader2ctrlFieldSarsar2datainvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarreader2ctrlFieldSarsar2datainvMask)
	}
}

const (
	RegisterSarreader2ctrlFieldSarsar2intenShift = 30
	RegisterSarreader2ctrlFieldSarsar2intenMask  = 0x40000000
)

// GetSarsar2inten enable saradc2 to send out interrupt
func (r *RegisterSarreader2ctrlType) GetSarsar2inten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarreader2ctrlFieldSarsar2intenMask) != 0
}

// SetSarsar2inten enable saradc2 to send out interrupt
func (r *RegisterSarreader2ctrlType) SetSarsar2inten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarreader2ctrlFieldSarsar2intenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarreader2ctrlFieldSarsar2intenMask)
	}
}

// RegisterSarreader2statusType get saradc1 reader controller status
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
	RegisterSarreader2statusFieldSarsar2readerstatusShift = 0
	RegisterSarreader2statusFieldSarsar2readerstatusMask  = 0xffffffff
)

// GetSarsar2readerstatus get saradc1 reader controller status
func (r *RegisterSarreader2statusType) GetSarsar2readerstatus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSarreader2statusFieldSarsar2readerstatusMask) >> RegisterSarreader2statusFieldSarsar2readerstatusShift)
}

// RegisterSarmeas2ctrl1Type configure saradc2 controller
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
	RegisterSarmeas2ctrl1FieldSarsar2cntlstateShift = 0
	RegisterSarmeas2ctrl1FieldSarsar2cntlstateMask  = 0x7
)

// GetSarsar2cntlstate saradc2_cntl_fsm
func (r *RegisterSarmeas2ctrl1Type) GetSarsar2cntlstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas2ctrl1FieldSarsar2cntlstateMask) >> RegisterSarmeas2ctrl1FieldSarsar2cntlstateShift)
}

const (
	RegisterSarmeas2ctrl1FieldSarsar2pwdetcalenShift = 3
	RegisterSarmeas2ctrl1FieldSarsar2pwdetcalenMask  = 0x8
)

// GetSarsar2pwdetcalen rtc control pwdet enable
func (r *RegisterSarmeas2ctrl1Type) GetSarsar2pwdetcalen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas2ctrl1FieldSarsar2pwdetcalenMask) != 0
}

// SetSarsar2pwdetcalen rtc control pwdet enable
func (r *RegisterSarmeas2ctrl1Type) SetSarsar2pwdetcalen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarmeas2ctrl1FieldSarsar2pwdetcalenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas2ctrl1FieldSarsar2pwdetcalenMask)
	}
}

const (
	RegisterSarmeas2ctrl1FieldSarsar2pkdetcalenShift = 4
	RegisterSarmeas2ctrl1FieldSarsar2pkdetcalenMask  = 0x10
)

// GetSarsar2pkdetcalen rtc control pkdet enable
func (r *RegisterSarmeas2ctrl1Type) GetSarsar2pkdetcalen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas2ctrl1FieldSarsar2pkdetcalenMask) != 0
}

// SetSarsar2pkdetcalen rtc control pkdet enable
func (r *RegisterSarmeas2ctrl1Type) SetSarsar2pkdetcalen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarmeas2ctrl1FieldSarsar2pkdetcalenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas2ctrl1FieldSarsar2pkdetcalenMask)
	}
}

const (
	RegisterSarmeas2ctrl1FieldSarsar2entestShift = 5
	RegisterSarmeas2ctrl1FieldSarsar2entestMask  = 0x20
)

// GetSarsar2entest SAR2_EN_TEST
func (r *RegisterSarmeas2ctrl1Type) GetSarsar2entest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas2ctrl1FieldSarsar2entestMask) != 0
}

// SetSarsar2entest SAR2_EN_TEST
func (r *RegisterSarmeas2ctrl1Type) SetSarsar2entest(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarmeas2ctrl1FieldSarsar2entestMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas2ctrl1FieldSarsar2entestMask)
	}
}

const (
	RegisterSarmeas2ctrl1FieldSarsar2rstbforceShift = 6
	RegisterSarmeas2ctrl1FieldSarsar2rstbforceMask  = 0xc0
)

// GetSarsar2rstbforce no public
func (r *RegisterSarmeas2ctrl1Type) GetSarsar2rstbforce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas2ctrl1FieldSarsar2rstbforceMask) >> RegisterSarmeas2ctrl1FieldSarsar2rstbforceShift)
}

// SetSarsar2rstbforce no public
func (r *RegisterSarmeas2ctrl1Type) SetSarsar2rstbforce(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas2ctrl1FieldSarsar2rstbforceMask)|(uint32(value)<<RegisterSarmeas2ctrl1FieldSarsar2rstbforceShift))
}

const (
	RegisterSarmeas2ctrl1FieldSarsar2standbywaitShift = 8
	RegisterSarmeas2ctrl1FieldSarsar2standbywaitMask  = 0xff00
)

// GetSarsar2standbywait no public
func (r *RegisterSarmeas2ctrl1Type) GetSarsar2standbywait() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas2ctrl1FieldSarsar2standbywaitMask) >> RegisterSarmeas2ctrl1FieldSarsar2standbywaitShift)
}

// SetSarsar2standbywait no public
func (r *RegisterSarmeas2ctrl1Type) SetSarsar2standbywait(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas2ctrl1FieldSarsar2standbywaitMask)|(uint32(value)<<RegisterSarmeas2ctrl1FieldSarsar2standbywaitShift))
}

const (
	RegisterSarmeas2ctrl1FieldSarsar2rstbwaitShift = 16
	RegisterSarmeas2ctrl1FieldSarsar2rstbwaitMask  = 0xff0000
)

// GetSarsar2rstbwait no public
func (r *RegisterSarmeas2ctrl1Type) GetSarsar2rstbwait() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas2ctrl1FieldSarsar2rstbwaitMask) >> RegisterSarmeas2ctrl1FieldSarsar2rstbwaitShift)
}

// SetSarsar2rstbwait no public
func (r *RegisterSarmeas2ctrl1Type) SetSarsar2rstbwait(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas2ctrl1FieldSarsar2rstbwaitMask)|(uint32(value)<<RegisterSarmeas2ctrl1FieldSarsar2rstbwaitShift))
}

const (
	RegisterSarmeas2ctrl1FieldSarsar2xpdwaitShift = 24
	RegisterSarmeas2ctrl1FieldSarsar2xpdwaitMask  = 0xff000000
)

// GetSarsar2xpdwait no public
func (r *RegisterSarmeas2ctrl1Type) GetSarsar2xpdwait() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas2ctrl1FieldSarsar2xpdwaitMask) >> RegisterSarmeas2ctrl1FieldSarsar2xpdwaitShift)
}

// SetSarsar2xpdwait no public
func (r *RegisterSarmeas2ctrl1Type) SetSarsar2xpdwait(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas2ctrl1FieldSarsar2xpdwaitMask)|(uint32(value)<<RegisterSarmeas2ctrl1FieldSarsar2xpdwaitShift))
}

// RegisterSarmeas2ctrl2Type configure saradc2 controller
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

// GetMeas2datasar SAR ADC2 data
func (r *RegisterSarmeas2ctrl2Type) GetMeas2datasar() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas2ctrl2FieldMeas2datasarMask) >> RegisterSarmeas2ctrl2FieldMeas2datasarShift)
}

const (
	RegisterSarmeas2ctrl2FieldMeas2donesarShift = 16
	RegisterSarmeas2ctrl2FieldMeas2donesarMask  = 0x10000
)

// GetMeas2donesar SAR ADC2 conversion done indication
func (r *RegisterSarmeas2ctrl2Type) GetMeas2donesar() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas2ctrl2FieldMeas2donesarMask) != 0
}

const (
	RegisterSarmeas2ctrl2FieldMeas2startsarShift = 17
	RegisterSarmeas2ctrl2FieldMeas2startsarMask  = 0x20000
)

// GetMeas2startsar SAR ADC2 controller (in RTC) starts conversion
func (r *RegisterSarmeas2ctrl2Type) GetMeas2startsar() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas2ctrl2FieldMeas2startsarMask) != 0
}

// SetMeas2startsar SAR ADC2 controller (in RTC) starts conversion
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

// GetMeas2startforce 1: SAR ADC2 controller (in RTC) is started by SW
func (r *RegisterSarmeas2ctrl2Type) GetMeas2startforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas2ctrl2FieldMeas2startforceMask) != 0
}

// SetMeas2startforce 1: SAR ADC2 controller (in RTC) is started by SW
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

// GetSar2enpad SAR ADC2 pad enable bitmap
func (r *RegisterSarmeas2ctrl2Type) GetSar2enpad() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas2ctrl2FieldSar2enpadMask) >> RegisterSarmeas2ctrl2FieldSar2enpadShift)
}

// SetSar2enpad SAR ADC2 pad enable bitmap
func (r *RegisterSarmeas2ctrl2Type) SetSar2enpad(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas2ctrl2FieldSar2enpadMask)|(uint32(value)<<RegisterSarmeas2ctrl2FieldSar2enpadShift))
}

const (
	RegisterSarmeas2ctrl2FieldSar2enpadforceShift = 31
	RegisterSarmeas2ctrl2FieldSar2enpadforceMask  = 0x80000000
)

// GetSar2enpadforce 1: SAR ADC2 pad enable bitmap is controlled by SW
func (r *RegisterSarmeas2ctrl2Type) GetSar2enpadforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas2ctrl2FieldSar2enpadforceMask) != 0
}

// SetSar2enpadforce 1: SAR ADC2 pad enable bitmap is controlled by SW
func (r *RegisterSarmeas2ctrl2Type) SetSar2enpadforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarmeas2ctrl2FieldSar2enpadforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas2ctrl2FieldSar2enpadforceMask)
	}
}

// RegisterSarmeas2muxType configure saradc2 controller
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

// GetSar2pwdetcct SAR2_PWDET_CCT
func (r *RegisterSarmeas2muxType) GetSar2pwdetcct() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas2muxFieldSar2pwdetcctMask) >> RegisterSarmeas2muxFieldSar2pwdetcctShift)
}

// SetSar2pwdetcct SAR2_PWDET_CCT
func (r *RegisterSarmeas2muxType) SetSar2pwdetcct(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas2muxFieldSar2pwdetcctMask)|(uint32(value)<<RegisterSarmeas2muxFieldSar2pwdetcctShift))
}

const (
	RegisterSarmeas2muxFieldSar2rtcforceShift = 31
	RegisterSarmeas2muxFieldSar2rtcforceMask  = 0x80000000
)

// GetSar2rtcforce in sleep, force to use rtc to control ADC
func (r *RegisterSarmeas2muxType) GetSar2rtcforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeas2muxFieldSar2rtcforceMask) != 0
}

// SetSar2rtcforce in sleep, force to use rtc to control ADC
func (r *RegisterSarmeas2muxType) SetSar2rtcforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarmeas2muxFieldSar2rtcforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarmeas2muxFieldSar2rtcforceMask)
	}
}

// RegisterSaratten2Type configure saradc2 controller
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

// GetSar2atten 2-bit attenuation for each pad
func (r *RegisterSaratten2Type) GetSar2atten() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSaratten2FieldSar2attenMask) >> RegisterSaratten2FieldSar2attenShift)
}

// SetSar2atten 2-bit attenuation for each pad
func (r *RegisterSaratten2Type) SetSar2atten(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSaratten2FieldSar2attenMask)|(uint32(value)<<RegisterSaratten2FieldSar2attenShift))
}

// RegisterSarpowerxpdsarType configure power of saradc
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

// GetForcexpdsar force power on/off saradc
func (r *RegisterSarpowerxpdsarType) GetForcexpdsar() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarpowerxpdsarFieldForcexpdsarMask) >> RegisterSarpowerxpdsarFieldForcexpdsarShift)
}

// SetForcexpdsar force power on/off saradc
func (r *RegisterSarpowerxpdsarType) SetForcexpdsar(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarpowerxpdsarFieldForcexpdsarMask)|(uint32(value)<<RegisterSarpowerxpdsarFieldForcexpdsarShift))
}

const (
	RegisterSarpowerxpdsarFieldSarclkenShift = 31
	RegisterSarpowerxpdsarFieldSarclkenMask  = 0x80000000
)

// GetSarclken no public
func (r *RegisterSarpowerxpdsarType) GetSarclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarpowerxpdsarFieldSarclkenMask) != 0
}

// SetSarclken no public
func (r *RegisterSarpowerxpdsarType) SetSarclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarpowerxpdsarFieldSarclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarpowerxpdsarFieldSarclkenMask)
	}
}

// RegisterSarslaveaddr1Type configure i2c slave address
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
	RegisterSarslaveaddr1FieldSari2cslaveaddr1Shift = 0
	RegisterSarslaveaddr1FieldSari2cslaveaddr1Mask  = 0x7ff
)

// GetSari2cslaveaddr1 configure i2c slave address1
func (r *RegisterSarslaveaddr1Type) GetSari2cslaveaddr1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarslaveaddr1FieldSari2cslaveaddr1Mask) >> RegisterSarslaveaddr1FieldSari2cslaveaddr1Shift)
}

// SetSari2cslaveaddr1 configure i2c slave address1
func (r *RegisterSarslaveaddr1Type) SetSari2cslaveaddr1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarslaveaddr1FieldSari2cslaveaddr1Mask)|(uint32(value)<<RegisterSarslaveaddr1FieldSari2cslaveaddr1Shift))
}

const (
	RegisterSarslaveaddr1FieldSari2cslaveaddr0Shift = 11
	RegisterSarslaveaddr1FieldSari2cslaveaddr0Mask  = 0x3ff800
)

// GetSari2cslaveaddr0 configure i2c slave address0
func (r *RegisterSarslaveaddr1Type) GetSari2cslaveaddr0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarslaveaddr1FieldSari2cslaveaddr0Mask) >> RegisterSarslaveaddr1FieldSari2cslaveaddr0Shift)
}

// SetSari2cslaveaddr0 configure i2c slave address0
func (r *RegisterSarslaveaddr1Type) SetSari2cslaveaddr0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarslaveaddr1FieldSari2cslaveaddr0Mask)|(uint32(value)<<RegisterSarslaveaddr1FieldSari2cslaveaddr0Shift))
}

const (
	RegisterSarslaveaddr1FieldSarsaradcmeasstatusShift = 22
	RegisterSarslaveaddr1FieldSarsaradcmeasstatusMask  = 0x3fc00000
)

// GetSarsaradcmeasstatus no public
func (r *RegisterSarslaveaddr1Type) GetSarsaradcmeasstatus() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarslaveaddr1FieldSarsaradcmeasstatusMask) >> RegisterSarslaveaddr1FieldSarsaradcmeasstatusShift)
}

// RegisterSarslaveaddr2Type configure i2c slave address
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
	RegisterSarslaveaddr2FieldSari2cslaveaddr3Shift = 0
	RegisterSarslaveaddr2FieldSari2cslaveaddr3Mask  = 0x7ff
)

// GetSari2cslaveaddr3 configure i2c slave address3
func (r *RegisterSarslaveaddr2Type) GetSari2cslaveaddr3() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarslaveaddr2FieldSari2cslaveaddr3Mask) >> RegisterSarslaveaddr2FieldSari2cslaveaddr3Shift)
}

// SetSari2cslaveaddr3 configure i2c slave address3
func (r *RegisterSarslaveaddr2Type) SetSari2cslaveaddr3(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarslaveaddr2FieldSari2cslaveaddr3Mask)|(uint32(value)<<RegisterSarslaveaddr2FieldSari2cslaveaddr3Shift))
}

const (
	RegisterSarslaveaddr2FieldSari2cslaveaddr2Shift = 11
	RegisterSarslaveaddr2FieldSari2cslaveaddr2Mask  = 0x3ff800
)

// GetSari2cslaveaddr2 configure i2c slave address2
func (r *RegisterSarslaveaddr2Type) GetSari2cslaveaddr2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarslaveaddr2FieldSari2cslaveaddr2Mask) >> RegisterSarslaveaddr2FieldSari2cslaveaddr2Shift)
}

// SetSari2cslaveaddr2 configure i2c slave address2
func (r *RegisterSarslaveaddr2Type) SetSari2cslaveaddr2(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarslaveaddr2FieldSari2cslaveaddr2Mask)|(uint32(value)<<RegisterSarslaveaddr2FieldSari2cslaveaddr2Shift))
}

// RegisterSarslaveaddr3Type configure i2c slave address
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
	RegisterSarslaveaddr3FieldSari2cslaveaddr5Shift = 0
	RegisterSarslaveaddr3FieldSari2cslaveaddr5Mask  = 0x7ff
)

// GetSari2cslaveaddr5 configure i2c slave address5
func (r *RegisterSarslaveaddr3Type) GetSari2cslaveaddr5() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarslaveaddr3FieldSari2cslaveaddr5Mask) >> RegisterSarslaveaddr3FieldSari2cslaveaddr5Shift)
}

// SetSari2cslaveaddr5 configure i2c slave address5
func (r *RegisterSarslaveaddr3Type) SetSari2cslaveaddr5(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarslaveaddr3FieldSari2cslaveaddr5Mask)|(uint32(value)<<RegisterSarslaveaddr3FieldSari2cslaveaddr5Shift))
}

const (
	RegisterSarslaveaddr3FieldSari2cslaveaddr4Shift = 11
	RegisterSarslaveaddr3FieldSari2cslaveaddr4Mask  = 0x3ff800
)

// GetSari2cslaveaddr4 configure i2c slave address4
func (r *RegisterSarslaveaddr3Type) GetSari2cslaveaddr4() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarslaveaddr3FieldSari2cslaveaddr4Mask) >> RegisterSarslaveaddr3FieldSari2cslaveaddr4Shift)
}

// SetSari2cslaveaddr4 configure i2c slave address4
func (r *RegisterSarslaveaddr3Type) SetSari2cslaveaddr4(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarslaveaddr3FieldSari2cslaveaddr4Mask)|(uint32(value)<<RegisterSarslaveaddr3FieldSari2cslaveaddr4Shift))
}

// RegisterSarslaveaddr4Type configure i2c slave address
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
	RegisterSarslaveaddr4FieldSari2cslaveaddr7Shift = 0
	RegisterSarslaveaddr4FieldSari2cslaveaddr7Mask  = 0x7ff
)

// GetSari2cslaveaddr7 configure i2c slave address7
func (r *RegisterSarslaveaddr4Type) GetSari2cslaveaddr7() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarslaveaddr4FieldSari2cslaveaddr7Mask) >> RegisterSarslaveaddr4FieldSari2cslaveaddr7Shift)
}

// SetSari2cslaveaddr7 configure i2c slave address7
func (r *RegisterSarslaveaddr4Type) SetSari2cslaveaddr7(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarslaveaddr4FieldSari2cslaveaddr7Mask)|(uint32(value)<<RegisterSarslaveaddr4FieldSari2cslaveaddr7Shift))
}

const (
	RegisterSarslaveaddr4FieldSari2cslaveaddr6Shift = 11
	RegisterSarslaveaddr4FieldSari2cslaveaddr6Mask  = 0x3ff800
)

// GetSari2cslaveaddr6 configure i2c slave address6
func (r *RegisterSarslaveaddr4Type) GetSari2cslaveaddr6() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarslaveaddr4FieldSari2cslaveaddr6Mask) >> RegisterSarslaveaddr4FieldSari2cslaveaddr6Shift)
}

// SetSari2cslaveaddr6 configure i2c slave address6
func (r *RegisterSarslaveaddr4Type) SetSari2cslaveaddr6(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarslaveaddr4FieldSari2cslaveaddr6Mask)|(uint32(value)<<RegisterSarslaveaddr4FieldSari2cslaveaddr6Shift))
}

// RegisterSartsensctrlType configure tsens controller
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
	RegisterSartsensctrlFieldSartsensoutShift = 0
	RegisterSartsensctrlFieldSartsensoutMask  = 0xff
)

// GetSartsensout temperature sensor data out
func (r *RegisterSartsensctrlType) GetSartsensout() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartsensctrlFieldSartsensoutMask) >> RegisterSartsensctrlFieldSartsensoutShift)
}

const (
	RegisterSartsensctrlFieldSartsensreadyShift = 8
	RegisterSartsensctrlFieldSartsensreadyMask  = 0x100
)

// GetSartsensready indicate temperature sensor out ready
func (r *RegisterSartsensctrlType) GetSartsensready() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSartsensctrlFieldSartsensreadyMask) != 0
}

const (
	RegisterSartsensctrlFieldSartsensintenShift = 12
	RegisterSartsensctrlFieldSartsensintenMask  = 0x1000
)

// GetSartsensinten enable temperature sensor to send out interrupt
func (r *RegisterSartsensctrlType) GetSartsensinten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSartsensctrlFieldSartsensintenMask) != 0
}

// SetSartsensinten enable temperature sensor to send out interrupt
func (r *RegisterSartsensctrlType) SetSartsensinten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSartsensctrlFieldSartsensintenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSartsensctrlFieldSartsensintenMask)
	}
}

const (
	RegisterSartsensctrlFieldSartsensininvShift = 13
	RegisterSartsensctrlFieldSartsensininvMask  = 0x2000
)

// GetSartsensininv invert temperature sensor data
func (r *RegisterSartsensctrlType) GetSartsensininv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSartsensctrlFieldSartsensininvMask) != 0
}

// SetSartsensininv invert temperature sensor data
func (r *RegisterSartsensctrlType) SetSartsensininv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSartsensctrlFieldSartsensininvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSartsensctrlFieldSartsensininvMask)
	}
}

const (
	RegisterSartsensctrlFieldSartsensclkdivShift = 14
	RegisterSartsensctrlFieldSartsensclkdivMask  = 0x3fc000
)

// GetSartsensclkdiv temperature sensor clock divider
func (r *RegisterSartsensctrlType) GetSartsensclkdiv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartsensctrlFieldSartsensclkdivMask) >> RegisterSartsensctrlFieldSartsensclkdivShift)
}

// SetSartsensclkdiv temperature sensor clock divider
func (r *RegisterSartsensctrlType) SetSartsensclkdiv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartsensctrlFieldSartsensclkdivMask)|(uint32(value)<<RegisterSartsensctrlFieldSartsensclkdivShift))
}

const (
	RegisterSartsensctrlFieldSartsenspowerupShift = 22
	RegisterSartsensctrlFieldSartsenspowerupMask  = 0x400000
)

// GetSartsenspowerup temperature sensor power up
func (r *RegisterSartsensctrlType) GetSartsenspowerup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSartsensctrlFieldSartsenspowerupMask) != 0
}

// SetSartsenspowerup temperature sensor power up
func (r *RegisterSartsensctrlType) SetSartsenspowerup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSartsensctrlFieldSartsenspowerupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSartsensctrlFieldSartsenspowerupMask)
	}
}

const (
	RegisterSartsensctrlFieldSartsenspowerupforceShift = 23
	RegisterSartsensctrlFieldSartsenspowerupforceMask  = 0x800000
)

// GetSartsenspowerupforce 1: dump out & power up controlled by SW 0: by FSM
func (r *RegisterSartsensctrlType) GetSartsenspowerupforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSartsensctrlFieldSartsenspowerupforceMask) != 0
}

// SetSartsenspowerupforce 1: dump out & power up controlled by SW 0: by FSM
func (r *RegisterSartsensctrlType) SetSartsenspowerupforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSartsensctrlFieldSartsenspowerupforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSartsensctrlFieldSartsenspowerupforceMask)
	}
}

const (
	RegisterSartsensctrlFieldSartsensdumpoutShift = 24
	RegisterSartsensctrlFieldSartsensdumpoutMask  = 0x1000000
)

// GetSartsensdumpout temperature sensor dump out only active when reg_tsens_power_up_force = 1
func (r *RegisterSartsensctrlType) GetSartsensdumpout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSartsensctrlFieldSartsensdumpoutMask) != 0
}

// SetSartsensdumpout temperature sensor dump out only active when reg_tsens_power_up_force = 1
func (r *RegisterSartsensctrlType) SetSartsensdumpout(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSartsensctrlFieldSartsensdumpoutMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSartsensctrlFieldSartsensdumpoutMask)
	}
}

// RegisterSartsensctrl2Type configure tsens controller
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
	RegisterSartsensctrl2FieldSartsensxpdwaitShift = 0
	RegisterSartsensctrl2FieldSartsensxpdwaitMask  = 0xfff
)

// GetSartsensxpdwait no public
func (r *RegisterSartsensctrl2Type) GetSartsensxpdwait() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSartsensctrl2FieldSartsensxpdwaitMask) >> RegisterSartsensctrl2FieldSartsensxpdwaitShift)
}

// SetSartsensxpdwait no public
func (r *RegisterSartsensctrl2Type) SetSartsensxpdwait(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartsensctrl2FieldSartsensxpdwaitMask)|(uint32(value)<<RegisterSartsensctrl2FieldSartsensxpdwaitShift))
}

const (
	RegisterSartsensctrl2FieldSartsensxpdforceShift = 12
	RegisterSartsensctrl2FieldSartsensxpdforceMask  = 0x3000
)

// GetSartsensxpdforce no public
func (r *RegisterSartsensctrl2Type) GetSartsensxpdforce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartsensctrl2FieldSartsensxpdforceMask) >> RegisterSartsensctrl2FieldSartsensxpdforceShift)
}

// SetSartsensxpdforce no public
func (r *RegisterSartsensctrl2Type) SetSartsensxpdforce(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartsensctrl2FieldSartsensxpdforceMask)|(uint32(value)<<RegisterSartsensctrl2FieldSartsensxpdforceShift))
}

const (
	RegisterSartsensctrl2FieldSartsensclkinvShift = 14
	RegisterSartsensctrl2FieldSartsensclkinvMask  = 0x4000
)

// GetSartsensclkinv no public
func (r *RegisterSartsensctrl2Type) GetSartsensclkinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSartsensctrl2FieldSartsensclkinvMask) != 0
}

// SetSartsensclkinv no public
func (r *RegisterSartsensctrl2Type) SetSartsensclkinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSartsensctrl2FieldSartsensclkinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSartsensctrl2FieldSartsensclkinvMask)
	}
}

// RegisterSari2cctrlType configure rtc i2c controller by sw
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

// GetSari2cctrl I2C control data only active when reg_sar_i2c_start_force = 1
func (r *RegisterSari2cctrlType) GetSari2cctrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSari2cctrlFieldSari2cctrlMask) >> RegisterSari2cctrlFieldSari2cctrlShift)
}

// SetSari2cctrl I2C control data only active when reg_sar_i2c_start_force = 1
func (r *RegisterSari2cctrlType) SetSari2cctrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSari2cctrlFieldSari2cctrlMask)|(uint32(value)<<RegisterSari2cctrlFieldSari2cctrlShift))
}

const (
	RegisterSari2cctrlFieldSari2cstartShift = 28
	RegisterSari2cctrlFieldSari2cstartMask  = 0x10000000
)

// GetSari2cstart start I2C only active when reg_sar_i2c_start_force = 1
func (r *RegisterSari2cctrlType) GetSari2cstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSari2cctrlFieldSari2cstartMask) != 0
}

// SetSari2cstart start I2C only active when reg_sar_i2c_start_force = 1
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

// GetSari2cstartforce 1: I2C started by SW 0: I2C started by FSM
func (r *RegisterSari2cctrlType) GetSari2cstartforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSari2cctrlFieldSari2cstartforceMask) != 0
}

// SetSari2cstartforce 1: I2C started by SW 0: I2C started by FSM
func (r *RegisterSari2cctrlType) SetSari2cstartforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSari2cctrlFieldSari2cstartforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSari2cctrlFieldSari2cstartforceMask)
	}
}

// RegisterSartouchconfType configure touch controller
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
	RegisterSartouchconfFieldSartouchoutenShift = 0
	RegisterSartouchconfFieldSartouchoutenMask  = 0x7fff
)

// GetSartouchouten touch controller output enable
func (r *RegisterSartouchconfType) GetSartouchouten() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchconfFieldSartouchoutenMask) >> RegisterSartouchconfFieldSartouchoutenShift)
}

// SetSartouchouten touch controller output enable
func (r *RegisterSartouchconfType) SetSartouchouten(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchconfFieldSartouchoutenMask)|(uint32(value)<<RegisterSartouchconfFieldSartouchoutenShift))
}

const (
	RegisterSartouchconfFieldSartouchstatusclrShift = 15
	RegisterSartouchconfFieldSartouchstatusclrMask  = 0x8000
)

// SetSartouchstatusclr clear all touch active status
func (r *RegisterSartouchconfType) SetSartouchstatusclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSartouchconfFieldSartouchstatusclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSartouchconfFieldSartouchstatusclrMask)
	}
}

const (
	RegisterSartouchconfFieldSartouchdataselShift = 16
	RegisterSartouchconfFieldSartouchdataselMask  = 0x30000
)

// GetSartouchdatasel 3: smooth data 2: baseline 1,0: raw_data
func (r *RegisterSartouchconfType) GetSartouchdatasel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchconfFieldSartouchdataselMask) >> RegisterSartouchconfFieldSartouchdataselShift)
}

// SetSartouchdatasel 3: smooth data 2: baseline 1,0: raw_data
func (r *RegisterSartouchconfType) SetSartouchdatasel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchconfFieldSartouchdataselMask)|(uint32(value)<<RegisterSartouchconfFieldSartouchdataselShift))
}

const (
	RegisterSartouchconfFieldSartouchdenoiseendShift = 18
	RegisterSartouchconfFieldSartouchdenoiseendMask  = 0x40000
)

// GetSartouchdenoiseend touch_denoise_done
func (r *RegisterSartouchconfType) GetSartouchdenoiseend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSartouchconfFieldSartouchdenoiseendMask) != 0
}

const (
	RegisterSartouchconfFieldSartouchunitendShift = 19
	RegisterSartouchconfFieldSartouchunitendMask  = 0x80000
)

// GetSartouchunitend touch_unit_done
func (r *RegisterSartouchconfType) GetSartouchunitend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSartouchconfFieldSartouchunitendMask) != 0
}

const (
	RegisterSartouchconfFieldSartouchapproachpad2Shift = 20
	RegisterSartouchconfFieldSartouchapproachpad2Mask  = 0xf00000
)

// GetSartouchapproachpad2 indicate which pad is approach pad2
func (r *RegisterSartouchconfType) GetSartouchapproachpad2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchconfFieldSartouchapproachpad2Mask) >> RegisterSartouchconfFieldSartouchapproachpad2Shift)
}

// SetSartouchapproachpad2 indicate which pad is approach pad2
func (r *RegisterSartouchconfType) SetSartouchapproachpad2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchconfFieldSartouchapproachpad2Mask)|(uint32(value)<<RegisterSartouchconfFieldSartouchapproachpad2Shift))
}

const (
	RegisterSartouchconfFieldSartouchapproachpad1Shift = 24
	RegisterSartouchconfFieldSartouchapproachpad1Mask  = 0xf000000
)

// GetSartouchapproachpad1 indicate which pad is approach pad1
func (r *RegisterSartouchconfType) GetSartouchapproachpad1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchconfFieldSartouchapproachpad1Mask) >> RegisterSartouchconfFieldSartouchapproachpad1Shift)
}

// SetSartouchapproachpad1 indicate which pad is approach pad1
func (r *RegisterSartouchconfType) SetSartouchapproachpad1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchconfFieldSartouchapproachpad1Mask)|(uint32(value)<<RegisterSartouchconfFieldSartouchapproachpad1Shift))
}

const (
	RegisterSartouchconfFieldSartouchapproachpad0Shift = 28
	RegisterSartouchconfFieldSartouchapproachpad0Mask  = 0xf0000000
)

// GetSartouchapproachpad0 indicate which pad is approach pad0
func (r *RegisterSartouchconfType) GetSartouchapproachpad0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchconfFieldSartouchapproachpad0Mask) >> RegisterSartouchconfFieldSartouchapproachpad0Shift)
}

// SetSartouchapproachpad0 indicate which pad is approach pad0
func (r *RegisterSartouchconfType) SetSartouchapproachpad0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchconfFieldSartouchapproachpad0Mask)|(uint32(value)<<RegisterSartouchconfFieldSartouchapproachpad0Shift))
}

// RegisterSartouchdenoiseType configure touch controller
type RegisterSartouchdenoiseType uint32

func (r *RegisterSartouchdenoiseType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchdenoiseType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchdenoiseType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchdenoiseType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchdenoiseType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchdenoiseFieldDataShift = 0
	RegisterSartouchdenoiseFieldDataMask  = 0x3fffff
)

// GetData configure touch controller
func (r *RegisterSartouchdenoiseType) GetData() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchdenoiseFieldDataMask) >> RegisterSartouchdenoiseFieldDataShift)
}

// RegisterSartouchthres1Type configure touch thres of touch pad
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
	RegisterSartouchthres1FieldSartouchoutth1Shift = 0
	RegisterSartouchthres1FieldSartouchoutth1Mask  = 0x3fffff
)

// GetSartouchoutth1 Finger threshold for touch pad 1
func (r *RegisterSartouchthres1Type) GetSartouchoutth1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchthres1FieldSartouchoutth1Mask) >> RegisterSartouchthres1FieldSartouchoutth1Shift)
}

// SetSartouchoutth1 Finger threshold for touch pad 1
func (r *RegisterSartouchthres1Type) SetSartouchoutth1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchthres1FieldSartouchoutth1Mask)|(uint32(value)<<RegisterSartouchthres1FieldSartouchoutth1Shift))
}

// RegisterSartouchthres2Type configure touch thres of touch pad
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
	RegisterSartouchthres2FieldSartouchoutth2Shift = 0
	RegisterSartouchthres2FieldSartouchoutth2Mask  = 0x3fffff
)

// GetSartouchoutth2 Finger threshold for touch pad 2
func (r *RegisterSartouchthres2Type) GetSartouchoutth2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchthres2FieldSartouchoutth2Mask) >> RegisterSartouchthres2FieldSartouchoutth2Shift)
}

// SetSartouchoutth2 Finger threshold for touch pad 2
func (r *RegisterSartouchthres2Type) SetSartouchoutth2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchthres2FieldSartouchoutth2Mask)|(uint32(value)<<RegisterSartouchthres2FieldSartouchoutth2Shift))
}

// RegisterSartouchthres3Type configure touch thres of touch pad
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
	RegisterSartouchthres3FieldSartouchoutth3Shift = 0
	RegisterSartouchthres3FieldSartouchoutth3Mask  = 0x3fffff
)

// GetSartouchoutth3 Finger threshold for touch pad 3
func (r *RegisterSartouchthres3Type) GetSartouchoutth3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchthres3FieldSartouchoutth3Mask) >> RegisterSartouchthres3FieldSartouchoutth3Shift)
}

// SetSartouchoutth3 Finger threshold for touch pad 3
func (r *RegisterSartouchthres3Type) SetSartouchoutth3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchthres3FieldSartouchoutth3Mask)|(uint32(value)<<RegisterSartouchthres3FieldSartouchoutth3Shift))
}

// RegisterSartouchthres4Type configure touch thres of touch pad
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
	RegisterSartouchthres4FieldSartouchoutth4Shift = 0
	RegisterSartouchthres4FieldSartouchoutth4Mask  = 0x3fffff
)

// GetSartouchoutth4 Finger threshold for touch pad 4
func (r *RegisterSartouchthres4Type) GetSartouchoutth4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchthres4FieldSartouchoutth4Mask) >> RegisterSartouchthres4FieldSartouchoutth4Shift)
}

// SetSartouchoutth4 Finger threshold for touch pad 4
func (r *RegisterSartouchthres4Type) SetSartouchoutth4(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchthres4FieldSartouchoutth4Mask)|(uint32(value)<<RegisterSartouchthres4FieldSartouchoutth4Shift))
}

// RegisterSartouchthres5Type configure touch thres of touch pad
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
	RegisterSartouchthres5FieldSartouchoutth5Shift = 0
	RegisterSartouchthres5FieldSartouchoutth5Mask  = 0x3fffff
)

// GetSartouchoutth5 Finger threshold for touch pad 5
func (r *RegisterSartouchthres5Type) GetSartouchoutth5() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchthres5FieldSartouchoutth5Mask) >> RegisterSartouchthres5FieldSartouchoutth5Shift)
}

// SetSartouchoutth5 Finger threshold for touch pad 5
func (r *RegisterSartouchthres5Type) SetSartouchoutth5(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchthres5FieldSartouchoutth5Mask)|(uint32(value)<<RegisterSartouchthres5FieldSartouchoutth5Shift))
}

// RegisterSartouchthres6Type configure touch thres of touch pad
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
	RegisterSartouchthres6FieldSartouchoutth6Shift = 0
	RegisterSartouchthres6FieldSartouchoutth6Mask  = 0x3fffff
)

// GetSartouchoutth6 Finger threshold for touch pad 6
func (r *RegisterSartouchthres6Type) GetSartouchoutth6() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchthres6FieldSartouchoutth6Mask) >> RegisterSartouchthres6FieldSartouchoutth6Shift)
}

// SetSartouchoutth6 Finger threshold for touch pad 6
func (r *RegisterSartouchthres6Type) SetSartouchoutth6(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchthres6FieldSartouchoutth6Mask)|(uint32(value)<<RegisterSartouchthres6FieldSartouchoutth6Shift))
}

// RegisterSartouchthres7Type configure touch thres of touch pad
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
	RegisterSartouchthres7FieldSartouchoutth7Shift = 0
	RegisterSartouchthres7FieldSartouchoutth7Mask  = 0x3fffff
)

// GetSartouchoutth7 Finger threshold for touch pad 7
func (r *RegisterSartouchthres7Type) GetSartouchoutth7() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchthres7FieldSartouchoutth7Mask) >> RegisterSartouchthres7FieldSartouchoutth7Shift)
}

// SetSartouchoutth7 Finger threshold for touch pad 7
func (r *RegisterSartouchthres7Type) SetSartouchoutth7(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchthres7FieldSartouchoutth7Mask)|(uint32(value)<<RegisterSartouchthres7FieldSartouchoutth7Shift))
}

// RegisterSartouchthres8Type configure touch thres of touch pad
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
	RegisterSartouchthres8FieldSartouchoutth8Shift = 0
	RegisterSartouchthres8FieldSartouchoutth8Mask  = 0x3fffff
)

// GetSartouchoutth8 Finger threshold for touch pad 8
func (r *RegisterSartouchthres8Type) GetSartouchoutth8() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchthres8FieldSartouchoutth8Mask) >> RegisterSartouchthres8FieldSartouchoutth8Shift)
}

// SetSartouchoutth8 Finger threshold for touch pad 8
func (r *RegisterSartouchthres8Type) SetSartouchoutth8(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchthres8FieldSartouchoutth8Mask)|(uint32(value)<<RegisterSartouchthres8FieldSartouchoutth8Shift))
}

// RegisterSartouchthres9Type configure touch thres of touch pad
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
	RegisterSartouchthres9FieldSartouchoutth9Shift = 0
	RegisterSartouchthres9FieldSartouchoutth9Mask  = 0x3fffff
)

// GetSartouchoutth9 Finger threshold for touch pad 9
func (r *RegisterSartouchthres9Type) GetSartouchoutth9() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchthres9FieldSartouchoutth9Mask) >> RegisterSartouchthres9FieldSartouchoutth9Shift)
}

// SetSartouchoutth9 Finger threshold for touch pad 9
func (r *RegisterSartouchthres9Type) SetSartouchoutth9(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchthres9FieldSartouchoutth9Mask)|(uint32(value)<<RegisterSartouchthres9FieldSartouchoutth9Shift))
}

// RegisterSartouchthres10Type configure touch thres of touch pad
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
	RegisterSartouchthres10FieldSartouchoutth10Shift = 0
	RegisterSartouchthres10FieldSartouchoutth10Mask  = 0x3fffff
)

// GetSartouchoutth10 Finger threshold for touch pad 10
func (r *RegisterSartouchthres10Type) GetSartouchoutth10() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchthres10FieldSartouchoutth10Mask) >> RegisterSartouchthres10FieldSartouchoutth10Shift)
}

// SetSartouchoutth10 Finger threshold for touch pad 10
func (r *RegisterSartouchthres10Type) SetSartouchoutth10(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchthres10FieldSartouchoutth10Mask)|(uint32(value)<<RegisterSartouchthres10FieldSartouchoutth10Shift))
}

// RegisterSartouchthres11Type configure touch thres of touch pad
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
	RegisterSartouchthres11FieldSartouchoutth11Shift = 0
	RegisterSartouchthres11FieldSartouchoutth11Mask  = 0x3fffff
)

// GetSartouchoutth11 Finger threshold for touch pad 11
func (r *RegisterSartouchthres11Type) GetSartouchoutth11() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchthres11FieldSartouchoutth11Mask) >> RegisterSartouchthres11FieldSartouchoutth11Shift)
}

// SetSartouchoutth11 Finger threshold for touch pad 11
func (r *RegisterSartouchthres11Type) SetSartouchoutth11(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchthres11FieldSartouchoutth11Mask)|(uint32(value)<<RegisterSartouchthres11FieldSartouchoutth11Shift))
}

// RegisterSartouchthres12Type configure touch thres of touch pad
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
	RegisterSartouchthres12FieldSartouchoutth12Shift = 0
	RegisterSartouchthres12FieldSartouchoutth12Mask  = 0x3fffff
)

// GetSartouchoutth12 Finger threshold for touch pad 12
func (r *RegisterSartouchthres12Type) GetSartouchoutth12() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchthres12FieldSartouchoutth12Mask) >> RegisterSartouchthres12FieldSartouchoutth12Shift)
}

// SetSartouchoutth12 Finger threshold for touch pad 12
func (r *RegisterSartouchthres12Type) SetSartouchoutth12(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchthres12FieldSartouchoutth12Mask)|(uint32(value)<<RegisterSartouchthres12FieldSartouchoutth12Shift))
}

// RegisterSartouchthres13Type configure touch thres of touch pad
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
	RegisterSartouchthres13FieldSartouchoutth13Shift = 0
	RegisterSartouchthres13FieldSartouchoutth13Mask  = 0x3fffff
)

// GetSartouchoutth13 Finger threshold for touch pad 13
func (r *RegisterSartouchthres13Type) GetSartouchoutth13() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchthres13FieldSartouchoutth13Mask) >> RegisterSartouchthres13FieldSartouchoutth13Shift)
}

// SetSartouchoutth13 Finger threshold for touch pad 13
func (r *RegisterSartouchthres13Type) SetSartouchoutth13(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchthres13FieldSartouchoutth13Mask)|(uint32(value)<<RegisterSartouchthres13FieldSartouchoutth13Shift))
}

// RegisterSartouchthres14Type configure touch thres of touch pad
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
	RegisterSartouchthres14FieldSartouchoutth14Shift = 0
	RegisterSartouchthres14FieldSartouchoutth14Mask  = 0x3fffff
)

// GetSartouchoutth14 Finger threshold for touch pad 14
func (r *RegisterSartouchthres14Type) GetSartouchoutth14() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchthres14FieldSartouchoutth14Mask) >> RegisterSartouchthres14FieldSartouchoutth14Shift)
}

// SetSartouchoutth14 Finger threshold for touch pad 14
func (r *RegisterSartouchthres14Type) SetSartouchoutth14(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchthres14FieldSartouchoutth14Mask)|(uint32(value)<<RegisterSartouchthres14FieldSartouchoutth14Shift))
}

// RegisterSartouchchnstType Get touch channel status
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
	RegisterSartouchchnstFieldSartouchpadactiveShift = 0
	RegisterSartouchchnstFieldSartouchpadactiveMask  = 0x7fff
)

// GetSartouchpadactive touch active status
func (r *RegisterSartouchchnstType) GetSartouchpadactive() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchchnstFieldSartouchpadactiveMask) >> RegisterSartouchchnstFieldSartouchpadactiveShift)
}

const (
	RegisterSartouchchnstFieldSartouchchannelclrShift = 15
	RegisterSartouchchnstFieldSartouchchannelclrMask  = 0x3fff8000
)

// SetSartouchchannelclr Clear touch channel
func (r *RegisterSartouchchnstType) SetSartouchchannelclr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchchnstFieldSartouchchannelclrMask)|(uint32(value)<<RegisterSartouchchnstFieldSartouchchannelclrShift))
}

const (
	RegisterSartouchchnstFieldSartouchmeasdoneShift = 31
	RegisterSartouchchnstFieldSartouchmeasdoneMask  = 0x80000000
)

// GetSartouchmeasdone get touch meas done
func (r *RegisterSartouchchnstType) GetSartouchmeasdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSartouchchnstFieldSartouchmeasdoneMask) != 0
}

// RegisterSartouchstatus0Type get touch scan status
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
	RegisterSartouchstatus0FieldSartouchscancurrShift = 22
	RegisterSartouchstatus0FieldSartouchscancurrMask  = 0x3c00000
)

// GetSartouchscancurr current sample channel
func (r *RegisterSartouchstatus0Type) GetSartouchscancurr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus0FieldSartouchscancurrMask) >> RegisterSartouchstatus0FieldSartouchscancurrShift)
}

// RegisterSartouchstatus1Type touch channel status of touch pad 1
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
	RegisterSartouchstatus1FieldSartouchpad1dataShift = 0
	RegisterSartouchstatus1FieldSartouchpad1dataMask  = 0x3fffff
)

// GetSartouchpad1data touch data debounce of touch pad 1
func (r *RegisterSartouchstatus1Type) GetSartouchpad1data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus1FieldSartouchpad1dataMask) >> RegisterSartouchstatus1FieldSartouchpad1dataShift)
}

const (
	RegisterSartouchstatus1FieldSartouchpad1debounceShift = 29
	RegisterSartouchstatus1FieldSartouchpad1debounceMask  = 0xe0000000
)

// GetSartouchpad1debounce touch current debounce of touch pad 1
func (r *RegisterSartouchstatus1Type) GetSartouchpad1debounce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus1FieldSartouchpad1debounceMask) >> RegisterSartouchstatus1FieldSartouchpad1debounceShift)
}

// RegisterSartouchstatus2Type touch channel status of touch pad 2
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
	RegisterSartouchstatus2FieldSartouchpad2dataShift = 0
	RegisterSartouchstatus2FieldSartouchpad2dataMask  = 0x3fffff
)

// GetSartouchpad2data touch data debounce of touch pad 2
func (r *RegisterSartouchstatus2Type) GetSartouchpad2data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus2FieldSartouchpad2dataMask) >> RegisterSartouchstatus2FieldSartouchpad2dataShift)
}

const (
	RegisterSartouchstatus2FieldSartouchpad2debounceShift = 29
	RegisterSartouchstatus2FieldSartouchpad2debounceMask  = 0xe0000000
)

// GetSartouchpad2debounce touch current debounce of touch pad 2
func (r *RegisterSartouchstatus2Type) GetSartouchpad2debounce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus2FieldSartouchpad2debounceMask) >> RegisterSartouchstatus2FieldSartouchpad2debounceShift)
}

// RegisterSartouchstatus3Type touch channel status of touch pad 3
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
	RegisterSartouchstatus3FieldSartouchpad3dataShift = 0
	RegisterSartouchstatus3FieldSartouchpad3dataMask  = 0x3fffff
)

// GetSartouchpad3data touch data debounce of touch pad 3
func (r *RegisterSartouchstatus3Type) GetSartouchpad3data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus3FieldSartouchpad3dataMask) >> RegisterSartouchstatus3FieldSartouchpad3dataShift)
}

const (
	RegisterSartouchstatus3FieldSartouchpad3debounceShift = 29
	RegisterSartouchstatus3FieldSartouchpad3debounceMask  = 0xe0000000
)

// GetSartouchpad3debounce touch current debounce of touch pad 3
func (r *RegisterSartouchstatus3Type) GetSartouchpad3debounce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus3FieldSartouchpad3debounceMask) >> RegisterSartouchstatus3FieldSartouchpad3debounceShift)
}

// RegisterSartouchstatus4Type touch channel status of touch pad 4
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
	RegisterSartouchstatus4FieldSartouchpad4dataShift = 0
	RegisterSartouchstatus4FieldSartouchpad4dataMask  = 0x3fffff
)

// GetSartouchpad4data touch data debounce of touch pad 4
func (r *RegisterSartouchstatus4Type) GetSartouchpad4data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus4FieldSartouchpad4dataMask) >> RegisterSartouchstatus4FieldSartouchpad4dataShift)
}

const (
	RegisterSartouchstatus4FieldSartouchpad4debounceShift = 29
	RegisterSartouchstatus4FieldSartouchpad4debounceMask  = 0xe0000000
)

// GetSartouchpad4debounce touch current debounce of touch pad 4
func (r *RegisterSartouchstatus4Type) GetSartouchpad4debounce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus4FieldSartouchpad4debounceMask) >> RegisterSartouchstatus4FieldSartouchpad4debounceShift)
}

// RegisterSartouchstatus5Type touch channel status of touch pad 5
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
	RegisterSartouchstatus5FieldSartouchpad5dataShift = 0
	RegisterSartouchstatus5FieldSartouchpad5dataMask  = 0x3fffff
)

// GetSartouchpad5data touch data debounce of touch pad 5
func (r *RegisterSartouchstatus5Type) GetSartouchpad5data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus5FieldSartouchpad5dataMask) >> RegisterSartouchstatus5FieldSartouchpad5dataShift)
}

const (
	RegisterSartouchstatus5FieldSartouchpad5debounceShift = 29
	RegisterSartouchstatus5FieldSartouchpad5debounceMask  = 0xe0000000
)

// GetSartouchpad5debounce touch current debounce of touch pad 5
func (r *RegisterSartouchstatus5Type) GetSartouchpad5debounce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus5FieldSartouchpad5debounceMask) >> RegisterSartouchstatus5FieldSartouchpad5debounceShift)
}

// RegisterSartouchstatus6Type touch channel status of touch pad 6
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
	RegisterSartouchstatus6FieldSartouchpad6dataShift = 0
	RegisterSartouchstatus6FieldSartouchpad6dataMask  = 0x3fffff
)

// GetSartouchpad6data touch data debounce of touch pad 6
func (r *RegisterSartouchstatus6Type) GetSartouchpad6data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus6FieldSartouchpad6dataMask) >> RegisterSartouchstatus6FieldSartouchpad6dataShift)
}

const (
	RegisterSartouchstatus6FieldSartouchpad6debounceShift = 29
	RegisterSartouchstatus6FieldSartouchpad6debounceMask  = 0xe0000000
)

// GetSartouchpad6debounce touch current debounce of touch pad 6
func (r *RegisterSartouchstatus6Type) GetSartouchpad6debounce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus6FieldSartouchpad6debounceMask) >> RegisterSartouchstatus6FieldSartouchpad6debounceShift)
}

// RegisterSartouchstatus7Type touch channel status of touch pad 7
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
	RegisterSartouchstatus7FieldSartouchpad7dataShift = 0
	RegisterSartouchstatus7FieldSartouchpad7dataMask  = 0x3fffff
)

// GetSartouchpad7data touch data debounce of touch pad 7
func (r *RegisterSartouchstatus7Type) GetSartouchpad7data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus7FieldSartouchpad7dataMask) >> RegisterSartouchstatus7FieldSartouchpad7dataShift)
}

const (
	RegisterSartouchstatus7FieldSartouchpad7debounceShift = 29
	RegisterSartouchstatus7FieldSartouchpad7debounceMask  = 0xe0000000
)

// GetSartouchpad7debounce touch current debounce of touch pad 7
func (r *RegisterSartouchstatus7Type) GetSartouchpad7debounce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus7FieldSartouchpad7debounceMask) >> RegisterSartouchstatus7FieldSartouchpad7debounceShift)
}

// RegisterSartouchstatus8Type touch channel status of touch pad 8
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
	RegisterSartouchstatus8FieldSartouchpad8dataShift = 0
	RegisterSartouchstatus8FieldSartouchpad8dataMask  = 0x3fffff
)

// GetSartouchpad8data touch data debounce of touch pad 8
func (r *RegisterSartouchstatus8Type) GetSartouchpad8data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus8FieldSartouchpad8dataMask) >> RegisterSartouchstatus8FieldSartouchpad8dataShift)
}

const (
	RegisterSartouchstatus8FieldSartouchpad8debounceShift = 29
	RegisterSartouchstatus8FieldSartouchpad8debounceMask  = 0xe0000000
)

// GetSartouchpad8debounce touch current debounce of touch pad 8
func (r *RegisterSartouchstatus8Type) GetSartouchpad8debounce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus8FieldSartouchpad8debounceMask) >> RegisterSartouchstatus8FieldSartouchpad8debounceShift)
}

// RegisterSartouchstatus9Type touch channel status of touch pad 9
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
	RegisterSartouchstatus9FieldSartouchpad9dataShift = 0
	RegisterSartouchstatus9FieldSartouchpad9dataMask  = 0x3fffff
)

// GetSartouchpad9data touch data debounce of touch pad 9
func (r *RegisterSartouchstatus9Type) GetSartouchpad9data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus9FieldSartouchpad9dataMask) >> RegisterSartouchstatus9FieldSartouchpad9dataShift)
}

const (
	RegisterSartouchstatus9FieldSartouchpad9debounceShift = 29
	RegisterSartouchstatus9FieldSartouchpad9debounceMask  = 0xe0000000
)

// GetSartouchpad9debounce touch current debounce of touch pad 9
func (r *RegisterSartouchstatus9Type) GetSartouchpad9debounce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus9FieldSartouchpad9debounceMask) >> RegisterSartouchstatus9FieldSartouchpad9debounceShift)
}

// RegisterSartouchstatus10Type touch channel status of touch pad 10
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
	RegisterSartouchstatus10FieldSartouchpad10dataShift = 0
	RegisterSartouchstatus10FieldSartouchpad10dataMask  = 0x3fffff
)

// GetSartouchpad10data touch data debounce of touch pad 10
func (r *RegisterSartouchstatus10Type) GetSartouchpad10data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus10FieldSartouchpad10dataMask) >> RegisterSartouchstatus10FieldSartouchpad10dataShift)
}

const (
	RegisterSartouchstatus10FieldSartouchpad10debounceShift = 29
	RegisterSartouchstatus10FieldSartouchpad10debounceMask  = 0xe0000000
)

// GetSartouchpad10debounce touch current debounce of touch pad 10
func (r *RegisterSartouchstatus10Type) GetSartouchpad10debounce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus10FieldSartouchpad10debounceMask) >> RegisterSartouchstatus10FieldSartouchpad10debounceShift)
}

// RegisterSartouchstatus11Type touch channel status of touch pad 11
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
	RegisterSartouchstatus11FieldSartouchpad11dataShift = 0
	RegisterSartouchstatus11FieldSartouchpad11dataMask  = 0x3fffff
)

// GetSartouchpad11data touch data debounce of touch pad 11
func (r *RegisterSartouchstatus11Type) GetSartouchpad11data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus11FieldSartouchpad11dataMask) >> RegisterSartouchstatus11FieldSartouchpad11dataShift)
}

const (
	RegisterSartouchstatus11FieldSartouchpad11debounceShift = 29
	RegisterSartouchstatus11FieldSartouchpad11debounceMask  = 0xe0000000
)

// GetSartouchpad11debounce touch current debounce of touch pad 11
func (r *RegisterSartouchstatus11Type) GetSartouchpad11debounce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus11FieldSartouchpad11debounceMask) >> RegisterSartouchstatus11FieldSartouchpad11debounceShift)
}

// RegisterSartouchstatus12Type touch channel status of touch pad 12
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
	RegisterSartouchstatus12FieldSartouchpad12dataShift = 0
	RegisterSartouchstatus12FieldSartouchpad12dataMask  = 0x3fffff
)

// GetSartouchpad12data touch data debounce of touch pad 12
func (r *RegisterSartouchstatus12Type) GetSartouchpad12data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus12FieldSartouchpad12dataMask) >> RegisterSartouchstatus12FieldSartouchpad12dataShift)
}

const (
	RegisterSartouchstatus12FieldSartouchpad12debounceShift = 29
	RegisterSartouchstatus12FieldSartouchpad12debounceMask  = 0xe0000000
)

// GetSartouchpad12debounce touch current debounce of touch pad 12
func (r *RegisterSartouchstatus12Type) GetSartouchpad12debounce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus12FieldSartouchpad12debounceMask) >> RegisterSartouchstatus12FieldSartouchpad12debounceShift)
}

// RegisterSartouchstatus13Type touch channel status of touch pad 13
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
	RegisterSartouchstatus13FieldSartouchpad13dataShift = 0
	RegisterSartouchstatus13FieldSartouchpad13dataMask  = 0x3fffff
)

// GetSartouchpad13data touch data debounce of touch pad 13
func (r *RegisterSartouchstatus13Type) GetSartouchpad13data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus13FieldSartouchpad13dataMask) >> RegisterSartouchstatus13FieldSartouchpad13dataShift)
}

const (
	RegisterSartouchstatus13FieldSartouchpad13debounceShift = 29
	RegisterSartouchstatus13FieldSartouchpad13debounceMask  = 0xe0000000
)

// GetSartouchpad13debounce touch current debounce of touch pad 13
func (r *RegisterSartouchstatus13Type) GetSartouchpad13debounce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus13FieldSartouchpad13debounceMask) >> RegisterSartouchstatus13FieldSartouchpad13debounceShift)
}

// RegisterSartouchstatus14Type touch channel status of touch pad 14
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
	RegisterSartouchstatus14FieldSartouchpad14dataShift = 0
	RegisterSartouchstatus14FieldSartouchpad14dataMask  = 0x3fffff
)

// GetSartouchpad14data touch data debounce of touch pad 14
func (r *RegisterSartouchstatus14Type) GetSartouchpad14data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus14FieldSartouchpad14dataMask) >> RegisterSartouchstatus14FieldSartouchpad14dataShift)
}

const (
	RegisterSartouchstatus14FieldSartouchpad14debounceShift = 29
	RegisterSartouchstatus14FieldSartouchpad14debounceMask  = 0xe0000000
)

// GetSartouchpad14debounce touch current debounce of touch pad 14
func (r *RegisterSartouchstatus14Type) GetSartouchpad14debounce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus14FieldSartouchpad14debounceMask) >> RegisterSartouchstatus14FieldSartouchpad14debounceShift)
}

// RegisterSartouchstatus15Type touch channel status of sleep pad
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
	RegisterSartouchstatus15FieldSartouchslpdataShift = 0
	RegisterSartouchstatus15FieldSartouchslpdataMask  = 0x3fffff
)

// GetSartouchslpdata touch data debounce of sleep pad
func (r *RegisterSartouchstatus15Type) GetSartouchslpdata() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus15FieldSartouchslpdataMask) >> RegisterSartouchstatus15FieldSartouchslpdataShift)
}

const (
	RegisterSartouchstatus15FieldSartouchslpdebounceShift = 29
	RegisterSartouchstatus15FieldSartouchslpdebounceMask  = 0xe0000000
)

// GetSartouchslpdebounce touch current debounce of sleep pad
func (r *RegisterSartouchstatus15Type) GetSartouchslpdebounce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus15FieldSartouchslpdebounceMask) >> RegisterSartouchstatus15FieldSartouchslpdebounceShift)
}

// RegisterSartouchstatus16Type touch channel status of approach mode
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
	RegisterSartouchstatus16FieldSartouchapproachpad2cntShift = 0
	RegisterSartouchstatus16FieldSartouchapproachpad2cntMask  = 0xff
)

// GetSartouchapproachpad2cnt touch current approach count of approach pad2
func (r *RegisterSartouchstatus16Type) GetSartouchapproachpad2cnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus16FieldSartouchapproachpad2cntMask) >> RegisterSartouchstatus16FieldSartouchapproachpad2cntShift)
}

const (
	RegisterSartouchstatus16FieldSartouchapproachpad1cntShift = 8
	RegisterSartouchstatus16FieldSartouchapproachpad1cntMask  = 0xff00
)

// GetSartouchapproachpad1cnt touch current approach count of approach pad1
func (r *RegisterSartouchstatus16Type) GetSartouchapproachpad1cnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus16FieldSartouchapproachpad1cntMask) >> RegisterSartouchstatus16FieldSartouchapproachpad1cntShift)
}

const (
	RegisterSartouchstatus16FieldSartouchapproachpad0cntShift = 16
	RegisterSartouchstatus16FieldSartouchapproachpad0cntMask  = 0xff0000
)

// GetSartouchapproachpad0cnt touch current approach count of approach pad0
func (r *RegisterSartouchstatus16Type) GetSartouchapproachpad0cnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus16FieldSartouchapproachpad0cntMask) >> RegisterSartouchstatus16FieldSartouchapproachpad0cntShift)
}

const (
	RegisterSartouchstatus16FieldSartouchslpapproachcntShift = 24
	RegisterSartouchstatus16FieldSartouchslpapproachcntMask  = 0xff000000
)

// GetSartouchslpapproachcnt touch current approach count of slp pad
func (r *RegisterSartouchstatus16Type) GetSartouchslpapproachcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchstatus16FieldSartouchslpapproachcntMask) >> RegisterSartouchstatus16FieldSartouchslpapproachcntShift)
}

// RegisterSarcocpustateType get cocpu status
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
	RegisterSarcocpustateFieldSarcocpudbgtriggerShift = 25
	RegisterSarcocpustateFieldSarcocpudbgtriggerMask  = 0x2000000
)

// SetSarcocpudbgtrigger trigger cocpu debug registers
func (r *RegisterSarcocpustateType) SetSarcocpudbgtrigger(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpustateFieldSarcocpudbgtriggerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpustateFieldSarcocpudbgtriggerMask)
	}
}

const (
	RegisterSarcocpustateFieldSarcocpuclkenstShift = 26
	RegisterSarcocpustateFieldSarcocpuclkenstMask  = 0x4000000
)

// GetSarcocpuclkenst check cocpu whether clk on
func (r *RegisterSarcocpustateType) GetSarcocpuclkenst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpustateFieldSarcocpuclkenstMask) != 0
}

const (
	RegisterSarcocpustateFieldSarcocpuresetnShift = 27
	RegisterSarcocpustateFieldSarcocpuresetnMask  = 0x8000000
)

// GetSarcocpuresetn check cocpu whether in reset state
func (r *RegisterSarcocpustateType) GetSarcocpuresetn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpustateFieldSarcocpuresetnMask) != 0
}

const (
	RegisterSarcocpustateFieldSarcocpueoiShift = 28
	RegisterSarcocpustateFieldSarcocpueoiMask  = 0x10000000
)

// GetSarcocpueoi check cocpu whether in interrupt state
func (r *RegisterSarcocpustateType) GetSarcocpueoi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpustateFieldSarcocpueoiMask) != 0
}

const (
	RegisterSarcocpustateFieldSarcocputrapShift = 29
	RegisterSarcocpustateFieldSarcocputrapMask  = 0x20000000
)

// GetSarcocputrap check cocpu whether in trap state
func (r *RegisterSarcocpustateType) GetSarcocputrap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpustateFieldSarcocputrapMask) != 0
}

const (
	RegisterSarcocpustateFieldSarcocpuebreakShift = 30
	RegisterSarcocpustateFieldSarcocpuebreakMask  = 0x40000000
)

// GetSarcocpuebreak check cocpu whether in ebreak
func (r *RegisterSarcocpustateType) GetSarcocpuebreak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpustateFieldSarcocpuebreakMask) != 0
}

// RegisterSarcocpuintrawType the interrupt raw of ulp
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
	RegisterSarcocpuintrawFieldSarcocputouchdoneintrawShift = 0
	RegisterSarcocpuintrawFieldSarcocputouchdoneintrawMask  = 0x1
)

// GetSarcocputouchdoneintraw int from touch done
func (r *RegisterSarcocpuintrawType) GetSarcocputouchdoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintrawFieldSarcocputouchdoneintrawMask) != 0
}

const (
	RegisterSarcocpuintrawFieldSarcocputouchinactiveintrawShift = 1
	RegisterSarcocpuintrawFieldSarcocputouchinactiveintrawMask  = 0x2
)

// GetSarcocputouchinactiveintraw int from touch inactive
func (r *RegisterSarcocpuintrawType) GetSarcocputouchinactiveintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintrawFieldSarcocputouchinactiveintrawMask) != 0
}

const (
	RegisterSarcocpuintrawFieldSarcocputouchactiveintrawShift = 2
	RegisterSarcocpuintrawFieldSarcocputouchactiveintrawMask  = 0x4
)

// GetSarcocputouchactiveintraw int from touch active
func (r *RegisterSarcocpuintrawType) GetSarcocputouchactiveintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintrawFieldSarcocputouchactiveintrawMask) != 0
}

const (
	RegisterSarcocpuintrawFieldSarcocpusaradc1intrawShift = 3
	RegisterSarcocpuintrawFieldSarcocpusaradc1intrawMask  = 0x8
)

// GetSarcocpusaradc1intraw int from saradc1
func (r *RegisterSarcocpuintrawType) GetSarcocpusaradc1intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintrawFieldSarcocpusaradc1intrawMask) != 0
}

const (
	RegisterSarcocpuintrawFieldSarcocpusaradc2intrawShift = 4
	RegisterSarcocpuintrawFieldSarcocpusaradc2intrawMask  = 0x10
)

// GetSarcocpusaradc2intraw int from saradc2
func (r *RegisterSarcocpuintrawType) GetSarcocpusaradc2intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintrawFieldSarcocpusaradc2intrawMask) != 0
}

const (
	RegisterSarcocpuintrawFieldSarcocputsensintrawShift = 5
	RegisterSarcocpuintrawFieldSarcocputsensintrawMask  = 0x20
)

// GetSarcocputsensintraw int from tsens
func (r *RegisterSarcocpuintrawType) GetSarcocputsensintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintrawFieldSarcocputsensintrawMask) != 0
}

const (
	RegisterSarcocpuintrawFieldSarcocpustartintrawShift = 6
	RegisterSarcocpuintrawFieldSarcocpustartintrawMask  = 0x40
)

// GetSarcocpustartintraw int from start
func (r *RegisterSarcocpuintrawType) GetSarcocpustartintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintrawFieldSarcocpustartintrawMask) != 0
}

const (
	RegisterSarcocpuintrawFieldSarcocpuswintrawShift = 7
	RegisterSarcocpuintrawFieldSarcocpuswintrawMask  = 0x80
)

// GetSarcocpuswintraw int from software
func (r *RegisterSarcocpuintrawType) GetSarcocpuswintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintrawFieldSarcocpuswintrawMask) != 0
}

const (
	RegisterSarcocpuintrawFieldSarcocpuswdintrawShift = 8
	RegisterSarcocpuintrawFieldSarcocpuswdintrawMask  = 0x100
)

// GetSarcocpuswdintraw int from super watch dog
func (r *RegisterSarcocpuintrawType) GetSarcocpuswdintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintrawFieldSarcocpuswdintrawMask) != 0
}

const (
	RegisterSarcocpuintrawFieldSarcocputouchtimeoutintrawShift = 9
	RegisterSarcocpuintrawFieldSarcocputouchtimeoutintrawMask  = 0x200
)

// GetSarcocputouchtimeoutintraw int from timeout done
func (r *RegisterSarcocpuintrawType) GetSarcocputouchtimeoutintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintrawFieldSarcocputouchtimeoutintrawMask) != 0
}

const (
	RegisterSarcocpuintrawFieldSarcocputouchapproachloopdoneintrawShift = 10
	RegisterSarcocpuintrawFieldSarcocputouchapproachloopdoneintrawMask  = 0x400
)

// GetSarcocputouchapproachloopdoneintraw int from approach loop done
func (r *RegisterSarcocpuintrawType) GetSarcocputouchapproachloopdoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintrawFieldSarcocputouchapproachloopdoneintrawMask) != 0
}

const (
	RegisterSarcocpuintrawFieldSarcocputouchscandoneintrawShift = 11
	RegisterSarcocpuintrawFieldSarcocputouchscandoneintrawMask  = 0x800
)

// GetSarcocputouchscandoneintraw int from touch scan done
func (r *RegisterSarcocpuintrawType) GetSarcocputouchscandoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintrawFieldSarcocputouchscandoneintrawMask) != 0
}

// RegisterSarcocpuintenaType the interrupt enable of ulp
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
	RegisterSarcocpuintenaFieldSarcocputouchdoneintenaShift = 0
	RegisterSarcocpuintenaFieldSarcocputouchdoneintenaMask  = 0x1
)

// GetSarcocputouchdoneintena int enable of touch done
func (r *RegisterSarcocpuintenaType) GetSarcocputouchdoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintenaFieldSarcocputouchdoneintenaMask) != 0
}

// SetSarcocputouchdoneintena int enable of touch done
func (r *RegisterSarcocpuintenaType) SetSarcocputouchdoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaFieldSarcocputouchdoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaFieldSarcocputouchdoneintenaMask)
	}
}

const (
	RegisterSarcocpuintenaFieldSarcocputouchinactiveintenaShift = 1
	RegisterSarcocpuintenaFieldSarcocputouchinactiveintenaMask  = 0x2
)

// GetSarcocputouchinactiveintena int enable of from touch inactive
func (r *RegisterSarcocpuintenaType) GetSarcocputouchinactiveintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintenaFieldSarcocputouchinactiveintenaMask) != 0
}

// SetSarcocputouchinactiveintena int enable of from touch inactive
func (r *RegisterSarcocpuintenaType) SetSarcocputouchinactiveintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaFieldSarcocputouchinactiveintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaFieldSarcocputouchinactiveintenaMask)
	}
}

const (
	RegisterSarcocpuintenaFieldSarcocputouchactiveintenaShift = 2
	RegisterSarcocpuintenaFieldSarcocputouchactiveintenaMask  = 0x4
)

// GetSarcocputouchactiveintena int enable of touch active
func (r *RegisterSarcocpuintenaType) GetSarcocputouchactiveintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintenaFieldSarcocputouchactiveintenaMask) != 0
}

// SetSarcocputouchactiveintena int enable of touch active
func (r *RegisterSarcocpuintenaType) SetSarcocputouchactiveintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaFieldSarcocputouchactiveintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaFieldSarcocputouchactiveintenaMask)
	}
}

const (
	RegisterSarcocpuintenaFieldSarcocpusaradc1intenaShift = 3
	RegisterSarcocpuintenaFieldSarcocpusaradc1intenaMask  = 0x8
)

// GetSarcocpusaradc1intena int enable of from saradc1
func (r *RegisterSarcocpuintenaType) GetSarcocpusaradc1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintenaFieldSarcocpusaradc1intenaMask) != 0
}

// SetSarcocpusaradc1intena int enable of from saradc1
func (r *RegisterSarcocpuintenaType) SetSarcocpusaradc1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaFieldSarcocpusaradc1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaFieldSarcocpusaradc1intenaMask)
	}
}

const (
	RegisterSarcocpuintenaFieldSarcocpusaradc2intenaShift = 4
	RegisterSarcocpuintenaFieldSarcocpusaradc2intenaMask  = 0x10
)

// GetSarcocpusaradc2intena int enable of from saradc2
func (r *RegisterSarcocpuintenaType) GetSarcocpusaradc2intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintenaFieldSarcocpusaradc2intenaMask) != 0
}

// SetSarcocpusaradc2intena int enable of from saradc2
func (r *RegisterSarcocpuintenaType) SetSarcocpusaradc2intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaFieldSarcocpusaradc2intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaFieldSarcocpusaradc2intenaMask)
	}
}

const (
	RegisterSarcocpuintenaFieldSarcocputsensintenaShift = 5
	RegisterSarcocpuintenaFieldSarcocputsensintenaMask  = 0x20
)

// GetSarcocputsensintena int enable of tsens
func (r *RegisterSarcocpuintenaType) GetSarcocputsensintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintenaFieldSarcocputsensintenaMask) != 0
}

// SetSarcocputsensintena int enable of tsens
func (r *RegisterSarcocpuintenaType) SetSarcocputsensintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaFieldSarcocputsensintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaFieldSarcocputsensintenaMask)
	}
}

const (
	RegisterSarcocpuintenaFieldSarcocpustartintenaShift = 6
	RegisterSarcocpuintenaFieldSarcocpustartintenaMask  = 0x40
)

// GetSarcocpustartintena int enable of start
func (r *RegisterSarcocpuintenaType) GetSarcocpustartintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintenaFieldSarcocpustartintenaMask) != 0
}

// SetSarcocpustartintena int enable of start
func (r *RegisterSarcocpuintenaType) SetSarcocpustartintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaFieldSarcocpustartintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaFieldSarcocpustartintenaMask)
	}
}

const (
	RegisterSarcocpuintenaFieldSarcocpuswintenaShift = 7
	RegisterSarcocpuintenaFieldSarcocpuswintenaMask  = 0x80
)

// GetSarcocpuswintena int enable of software
func (r *RegisterSarcocpuintenaType) GetSarcocpuswintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintenaFieldSarcocpuswintenaMask) != 0
}

// SetSarcocpuswintena int enable of software
func (r *RegisterSarcocpuintenaType) SetSarcocpuswintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaFieldSarcocpuswintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaFieldSarcocpuswintenaMask)
	}
}

const (
	RegisterSarcocpuintenaFieldSarcocpuswdintenaShift = 8
	RegisterSarcocpuintenaFieldSarcocpuswdintenaMask  = 0x100
)

// GetSarcocpuswdintena int enable of super watch dog
func (r *RegisterSarcocpuintenaType) GetSarcocpuswdintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintenaFieldSarcocpuswdintenaMask) != 0
}

// SetSarcocpuswdintena int enable of super watch dog
func (r *RegisterSarcocpuintenaType) SetSarcocpuswdintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaFieldSarcocpuswdintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaFieldSarcocpuswdintenaMask)
	}
}

const (
	RegisterSarcocpuintenaFieldSarcocputouchtimeoutintenaShift = 9
	RegisterSarcocpuintenaFieldSarcocputouchtimeoutintenaMask  = 0x200
)

// GetSarcocputouchtimeoutintena int enable of timeout done
func (r *RegisterSarcocpuintenaType) GetSarcocputouchtimeoutintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintenaFieldSarcocputouchtimeoutintenaMask) != 0
}

// SetSarcocputouchtimeoutintena int enable of timeout done
func (r *RegisterSarcocpuintenaType) SetSarcocputouchtimeoutintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaFieldSarcocputouchtimeoutintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaFieldSarcocputouchtimeoutintenaMask)
	}
}

const (
	RegisterSarcocpuintenaFieldSarcocputouchapproachloopdoneintenaShift = 10
	RegisterSarcocpuintenaFieldSarcocputouchapproachloopdoneintenaMask  = 0x400
)

// GetSarcocputouchapproachloopdoneintena int enable of approach loop done
func (r *RegisterSarcocpuintenaType) GetSarcocputouchapproachloopdoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintenaFieldSarcocputouchapproachloopdoneintenaMask) != 0
}

// SetSarcocputouchapproachloopdoneintena int enable of approach loop done
func (r *RegisterSarcocpuintenaType) SetSarcocputouchapproachloopdoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaFieldSarcocputouchapproachloopdoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaFieldSarcocputouchapproachloopdoneintenaMask)
	}
}

const (
	RegisterSarcocpuintenaFieldSarcocputouchscandoneintenaShift = 11
	RegisterSarcocpuintenaFieldSarcocputouchscandoneintenaMask  = 0x800
)

// GetSarcocputouchscandoneintena int enable of touch scan done
func (r *RegisterSarcocpuintenaType) GetSarcocputouchscandoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintenaFieldSarcocputouchscandoneintenaMask) != 0
}

// SetSarcocputouchscandoneintena int enable of touch scan done
func (r *RegisterSarcocpuintenaType) SetSarcocputouchscandoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaFieldSarcocputouchscandoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaFieldSarcocputouchscandoneintenaMask)
	}
}

// RegisterSarcocpuintstType the interrupt state of ulp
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
	RegisterSarcocpuintstFieldSarcocputouchdoneintstShift = 0
	RegisterSarcocpuintstFieldSarcocputouchdoneintstMask  = 0x1
)

// GetSarcocputouchdoneintst int state of touch done
func (r *RegisterSarcocpuintstType) GetSarcocputouchdoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintstFieldSarcocputouchdoneintstMask) != 0
}

const (
	RegisterSarcocpuintstFieldSarcocputouchinactiveintstShift = 1
	RegisterSarcocpuintstFieldSarcocputouchinactiveintstMask  = 0x2
)

// GetSarcocputouchinactiveintst int state of from touch inactive
func (r *RegisterSarcocpuintstType) GetSarcocputouchinactiveintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintstFieldSarcocputouchinactiveintstMask) != 0
}

const (
	RegisterSarcocpuintstFieldSarcocputouchactiveintstShift = 2
	RegisterSarcocpuintstFieldSarcocputouchactiveintstMask  = 0x4
)

// GetSarcocputouchactiveintst int state of touch active
func (r *RegisterSarcocpuintstType) GetSarcocputouchactiveintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintstFieldSarcocputouchactiveintstMask) != 0
}

const (
	RegisterSarcocpuintstFieldSarcocpusaradc1intstShift = 3
	RegisterSarcocpuintstFieldSarcocpusaradc1intstMask  = 0x8
)

// GetSarcocpusaradc1intst int state of from saradc1
func (r *RegisterSarcocpuintstType) GetSarcocpusaradc1intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintstFieldSarcocpusaradc1intstMask) != 0
}

const (
	RegisterSarcocpuintstFieldSarcocpusaradc2intstShift = 4
	RegisterSarcocpuintstFieldSarcocpusaradc2intstMask  = 0x10
)

// GetSarcocpusaradc2intst int state of from saradc2
func (r *RegisterSarcocpuintstType) GetSarcocpusaradc2intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintstFieldSarcocpusaradc2intstMask) != 0
}

const (
	RegisterSarcocpuintstFieldSarcocputsensintstShift = 5
	RegisterSarcocpuintstFieldSarcocputsensintstMask  = 0x20
)

// GetSarcocputsensintst int state of tsens
func (r *RegisterSarcocpuintstType) GetSarcocputsensintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintstFieldSarcocputsensintstMask) != 0
}

const (
	RegisterSarcocpuintstFieldSarcocpustartintstShift = 6
	RegisterSarcocpuintstFieldSarcocpustartintstMask  = 0x40
)

// GetSarcocpustartintst int state of start
func (r *RegisterSarcocpuintstType) GetSarcocpustartintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintstFieldSarcocpustartintstMask) != 0
}

const (
	RegisterSarcocpuintstFieldSarcocpuswintstShift = 7
	RegisterSarcocpuintstFieldSarcocpuswintstMask  = 0x80
)

// GetSarcocpuswintst int state of software
func (r *RegisterSarcocpuintstType) GetSarcocpuswintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintstFieldSarcocpuswintstMask) != 0
}

const (
	RegisterSarcocpuintstFieldSarcocpuswdintstShift = 8
	RegisterSarcocpuintstFieldSarcocpuswdintstMask  = 0x100
)

// GetSarcocpuswdintst int state of super watch dog
func (r *RegisterSarcocpuintstType) GetSarcocpuswdintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintstFieldSarcocpuswdintstMask) != 0
}

const (
	RegisterSarcocpuintstFieldSarcocputouchtimeoutintstShift = 9
	RegisterSarcocpuintstFieldSarcocputouchtimeoutintstMask  = 0x200
)

// GetSarcocputouchtimeoutintst int state of timeout done
func (r *RegisterSarcocpuintstType) GetSarcocputouchtimeoutintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintstFieldSarcocputouchtimeoutintstMask) != 0
}

const (
	RegisterSarcocpuintstFieldSarcocputouchapproachloopdoneintstShift = 10
	RegisterSarcocpuintstFieldSarcocputouchapproachloopdoneintstMask  = 0x400
)

// GetSarcocputouchapproachloopdoneintst int state of approach loop done
func (r *RegisterSarcocpuintstType) GetSarcocputouchapproachloopdoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintstFieldSarcocputouchapproachloopdoneintstMask) != 0
}

const (
	RegisterSarcocpuintstFieldSarcocputouchscandoneintstShift = 11
	RegisterSarcocpuintstFieldSarcocputouchscandoneintstMask  = 0x800
)

// GetSarcocputouchscandoneintst int state of touch scan done
func (r *RegisterSarcocpuintstType) GetSarcocputouchscandoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpuintstFieldSarcocputouchscandoneintstMask) != 0
}

// RegisterSarcocpuintclrType the interrupt clear of ulp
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
	RegisterSarcocpuintclrFieldSarcocputouchdoneintclrShift = 0
	RegisterSarcocpuintclrFieldSarcocputouchdoneintclrMask  = 0x1
)

// SetSarcocputouchdoneintclr int clear of touch done
func (r *RegisterSarcocpuintclrType) SetSarcocputouchdoneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintclrFieldSarcocputouchdoneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintclrFieldSarcocputouchdoneintclrMask)
	}
}

const (
	RegisterSarcocpuintclrFieldSarcocputouchinactiveintclrShift = 1
	RegisterSarcocpuintclrFieldSarcocputouchinactiveintclrMask  = 0x2
)

// SetSarcocputouchinactiveintclr int clear of from touch inactive
func (r *RegisterSarcocpuintclrType) SetSarcocputouchinactiveintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintclrFieldSarcocputouchinactiveintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintclrFieldSarcocputouchinactiveintclrMask)
	}
}

const (
	RegisterSarcocpuintclrFieldSarcocputouchactiveintclrShift = 2
	RegisterSarcocpuintclrFieldSarcocputouchactiveintclrMask  = 0x4
)

// SetSarcocputouchactiveintclr int clear of touch active
func (r *RegisterSarcocpuintclrType) SetSarcocputouchactiveintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintclrFieldSarcocputouchactiveintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintclrFieldSarcocputouchactiveintclrMask)
	}
}

const (
	RegisterSarcocpuintclrFieldSarcocpusaradc1intclrShift = 3
	RegisterSarcocpuintclrFieldSarcocpusaradc1intclrMask  = 0x8
)

// SetSarcocpusaradc1intclr int clear of from saradc1
func (r *RegisterSarcocpuintclrType) SetSarcocpusaradc1intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintclrFieldSarcocpusaradc1intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintclrFieldSarcocpusaradc1intclrMask)
	}
}

const (
	RegisterSarcocpuintclrFieldSarcocpusaradc2intclrShift = 4
	RegisterSarcocpuintclrFieldSarcocpusaradc2intclrMask  = 0x10
)

// SetSarcocpusaradc2intclr int clear of from saradc2
func (r *RegisterSarcocpuintclrType) SetSarcocpusaradc2intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintclrFieldSarcocpusaradc2intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintclrFieldSarcocpusaradc2intclrMask)
	}
}

const (
	RegisterSarcocpuintclrFieldSarcocputsensintclrShift = 5
	RegisterSarcocpuintclrFieldSarcocputsensintclrMask  = 0x20
)

// SetSarcocputsensintclr int clear of tsens
func (r *RegisterSarcocpuintclrType) SetSarcocputsensintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintclrFieldSarcocputsensintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintclrFieldSarcocputsensintclrMask)
	}
}

const (
	RegisterSarcocpuintclrFieldSarcocpustartintclrShift = 6
	RegisterSarcocpuintclrFieldSarcocpustartintclrMask  = 0x40
)

// SetSarcocpustartintclr int clear of start
func (r *RegisterSarcocpuintclrType) SetSarcocpustartintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintclrFieldSarcocpustartintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintclrFieldSarcocpustartintclrMask)
	}
}

const (
	RegisterSarcocpuintclrFieldSarcocpuswintclrShift = 7
	RegisterSarcocpuintclrFieldSarcocpuswintclrMask  = 0x80
)

// SetSarcocpuswintclr int clear of software
func (r *RegisterSarcocpuintclrType) SetSarcocpuswintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintclrFieldSarcocpuswintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintclrFieldSarcocpuswintclrMask)
	}
}

const (
	RegisterSarcocpuintclrFieldSarcocpuswdintclrShift = 8
	RegisterSarcocpuintclrFieldSarcocpuswdintclrMask  = 0x100
)

// SetSarcocpuswdintclr int clear of super watch dog
func (r *RegisterSarcocpuintclrType) SetSarcocpuswdintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintclrFieldSarcocpuswdintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintclrFieldSarcocpuswdintclrMask)
	}
}

const (
	RegisterSarcocpuintclrFieldSarcocputouchtimeoutintclrShift = 9
	RegisterSarcocpuintclrFieldSarcocputouchtimeoutintclrMask  = 0x200
)

// SetSarcocputouchtimeoutintclr int clear of timeout done
func (r *RegisterSarcocpuintclrType) SetSarcocputouchtimeoutintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintclrFieldSarcocputouchtimeoutintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintclrFieldSarcocputouchtimeoutintclrMask)
	}
}

const (
	RegisterSarcocpuintclrFieldSarcocputouchapproachloopdoneintclrShift = 10
	RegisterSarcocpuintclrFieldSarcocputouchapproachloopdoneintclrMask  = 0x400
)

// SetSarcocputouchapproachloopdoneintclr int clear of approach loop done
func (r *RegisterSarcocpuintclrType) SetSarcocputouchapproachloopdoneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintclrFieldSarcocputouchapproachloopdoneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintclrFieldSarcocputouchapproachloopdoneintclrMask)
	}
}

const (
	RegisterSarcocpuintclrFieldSarcocputouchscandoneintclrShift = 11
	RegisterSarcocpuintclrFieldSarcocputouchscandoneintclrMask  = 0x800
)

// SetSarcocputouchscandoneintclr int clear of touch scan done
func (r *RegisterSarcocpuintclrType) SetSarcocputouchscandoneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintclrFieldSarcocputouchscandoneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintclrFieldSarcocputouchscandoneintclrMask)
	}
}

// RegisterSarcocpudebugType Ulp-riscv debug signal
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
	RegisterSarcocpudebugFieldSarcocpupcShift = 0
	RegisterSarcocpudebugFieldSarcocpupcMask  = 0x1fff
)

// GetSarcocpupc cocpu Program counter
func (r *RegisterSarcocpudebugType) GetSarcocpupc() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpudebugFieldSarcocpupcMask) >> RegisterSarcocpudebugFieldSarcocpupcShift)
}

const (
	RegisterSarcocpudebugFieldSarcocpumemvldShift = 13
	RegisterSarcocpudebugFieldSarcocpumemvldMask  = 0x2000
)

// GetSarcocpumemvld cocpu mem valid output
func (r *RegisterSarcocpudebugType) GetSarcocpumemvld() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpudebugFieldSarcocpumemvldMask) != 0
}

const (
	RegisterSarcocpudebugFieldSarcocpumemrdyShift = 14
	RegisterSarcocpudebugFieldSarcocpumemrdyMask  = 0x4000
)

// GetSarcocpumemrdy cocpu mem ready input
func (r *RegisterSarcocpudebugType) GetSarcocpumemrdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpudebugFieldSarcocpumemrdyMask) != 0
}

const (
	RegisterSarcocpudebugFieldSarcocpumemwenShift = 15
	RegisterSarcocpudebugFieldSarcocpumemwenMask  = 0x78000
)

// GetSarcocpumemwen cocpu mem write enable output
func (r *RegisterSarcocpudebugType) GetSarcocpumemwen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpudebugFieldSarcocpumemwenMask) >> RegisterSarcocpudebugFieldSarcocpumemwenShift)
}

const (
	RegisterSarcocpudebugFieldSarcocpumemaddrShift = 19
	RegisterSarcocpudebugFieldSarcocpumemaddrMask  = 0xfff80000
)

// GetSarcocpumemaddr cocpu mem address output
func (r *RegisterSarcocpudebugType) GetSarcocpumemaddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarcocpudebugFieldSarcocpumemaddrMask) >> RegisterSarcocpudebugFieldSarcocpumemaddrShift)
}

// RegisterSarhallctrlType no public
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

// RegisterSarnouseType no public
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

// GetSarnouse no public
func (r *RegisterSarnouseType) GetSarnouse() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSarnouseFieldSarnouseMask) >> RegisterSarnouseFieldSarnouseShift)
}

// SetSarnouse no public
func (r *RegisterSarnouseType) SetSarnouse(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarnouseFieldSarnouseMask)|(uint32(value)<<RegisterSarnouseFieldSarnouseShift))
}

// RegisterSarpericlkgateconfType the peri clock gate of rtc peri
type RegisterSarpericlkgateconfType uint32

func (r *RegisterSarpericlkgateconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarpericlkgateconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarpericlkgateconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarpericlkgateconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarpericlkgateconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarpericlkgateconfFieldRtci2cclkenShift = 27
	RegisterSarpericlkgateconfFieldRtci2cclkenMask  = 0x8000000
)

// GetRtci2cclken enable rtc i2c clock
func (r *RegisterSarpericlkgateconfType) GetRtci2cclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarpericlkgateconfFieldRtci2cclkenMask) != 0
}

// SetRtci2cclken enable rtc i2c clock
func (r *RegisterSarpericlkgateconfType) SetRtci2cclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarpericlkgateconfFieldRtci2cclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarpericlkgateconfFieldRtci2cclkenMask)
	}
}

const (
	RegisterSarpericlkgateconfFieldTsensclkenShift = 29
	RegisterSarpericlkgateconfFieldTsensclkenMask  = 0x20000000
)

// GetTsensclken enable tsens clock
func (r *RegisterSarpericlkgateconfType) GetTsensclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarpericlkgateconfFieldTsensclkenMask) != 0
}

// SetTsensclken enable tsens clock
func (r *RegisterSarpericlkgateconfType) SetTsensclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarpericlkgateconfFieldTsensclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarpericlkgateconfFieldTsensclkenMask)
	}
}

const (
	RegisterSarpericlkgateconfFieldSaradcclkenShift = 30
	RegisterSarpericlkgateconfFieldSaradcclkenMask  = 0x40000000
)

// GetSaradcclken enbale saradc clock
func (r *RegisterSarpericlkgateconfType) GetSaradcclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarpericlkgateconfFieldSaradcclkenMask) != 0
}

// SetSaradcclken enbale saradc clock
func (r *RegisterSarpericlkgateconfType) SetSaradcclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarpericlkgateconfFieldSaradcclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarpericlkgateconfFieldSaradcclkenMask)
	}
}

const (
	RegisterSarpericlkgateconfFieldIomuxclkenShift = 31
	RegisterSarpericlkgateconfFieldIomuxclkenMask  = 0x80000000
)

// GetIomuxclken enable io_mux clock
func (r *RegisterSarpericlkgateconfType) GetIomuxclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarpericlkgateconfFieldIomuxclkenMask) != 0
}

// SetIomuxclken enable io_mux clock
func (r *RegisterSarpericlkgateconfType) SetIomuxclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarpericlkgateconfFieldIomuxclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarpericlkgateconfFieldIomuxclkenMask)
	}
}

// RegisterSarperiresetconfType the peri reset of rtc peri
type RegisterSarperiresetconfType uint32

func (r *RegisterSarperiresetconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarperiresetconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarperiresetconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarperiresetconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarperiresetconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarperiresetconfFieldSarcocpuresetShift = 25
	RegisterSarperiresetconfFieldSarcocpuresetMask  = 0x2000000
)

// GetSarcocpureset enable ulp-riscv reset
func (r *RegisterSarperiresetconfType) GetSarcocpureset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarperiresetconfFieldSarcocpuresetMask) != 0
}

// SetSarcocpureset enable ulp-riscv reset
func (r *RegisterSarperiresetconfType) SetSarcocpureset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarperiresetconfFieldSarcocpuresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarperiresetconfFieldSarcocpuresetMask)
	}
}

const (
	RegisterSarperiresetconfFieldSarrtci2cresetShift = 27
	RegisterSarperiresetconfFieldSarrtci2cresetMask  = 0x8000000
)

// GetSarrtci2creset Reserved.
func (r *RegisterSarperiresetconfType) GetSarrtci2creset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarperiresetconfFieldSarrtci2cresetMask) != 0
}

// SetSarrtci2creset Reserved.
func (r *RegisterSarperiresetconfType) SetSarrtci2creset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarperiresetconfFieldSarrtci2cresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarperiresetconfFieldSarrtci2cresetMask)
	}
}

const (
	RegisterSarperiresetconfFieldSartsensresetShift = 29
	RegisterSarperiresetconfFieldSartsensresetMask  = 0x20000000
)

// GetSartsensreset enbale saradc reset
func (r *RegisterSarperiresetconfType) GetSartsensreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarperiresetconfFieldSartsensresetMask) != 0
}

// SetSartsensreset enbale saradc reset
func (r *RegisterSarperiresetconfType) SetSartsensreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarperiresetconfFieldSartsensresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarperiresetconfFieldSartsensresetMask)
	}
}

const (
	RegisterSarperiresetconfFieldSarsaradcresetShift = 30
	RegisterSarperiresetconfFieldSarsaradcresetMask  = 0x40000000
)

// GetSarsaradcreset enable io_mux reset
func (r *RegisterSarperiresetconfType) GetSarsaradcreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarperiresetconfFieldSarsaradcresetMask) != 0
}

// SetSarsaradcreset enable io_mux reset
func (r *RegisterSarperiresetconfType) SetSarsaradcreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarperiresetconfFieldSarsaradcresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarperiresetconfFieldSarsaradcresetMask)
	}
}

// RegisterSarcocpuintenaw1tsType the interrupt enable of ulp
type RegisterSarcocpuintenaw1tsType uint32

func (r *RegisterSarcocpuintenaw1tsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarcocpuintenaw1tsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarcocpuintenaw1tsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarcocpuintenaw1tsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarcocpuintenaw1tsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarcocpuintenaw1tsFieldSarcocputouchdoneintenaw1tsShift = 0
	RegisterSarcocpuintenaw1tsFieldSarcocputouchdoneintenaw1tsMask  = 0x1
)

// SetSarcocputouchdoneintenaw1ts int enable of touch done
func (r *RegisterSarcocpuintenaw1tsType) SetSarcocputouchdoneintenaw1ts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaw1tsFieldSarcocputouchdoneintenaw1tsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaw1tsFieldSarcocputouchdoneintenaw1tsMask)
	}
}

const (
	RegisterSarcocpuintenaw1tsFieldSarcocputouchinactiveintenaw1tsShift = 1
	RegisterSarcocpuintenaw1tsFieldSarcocputouchinactiveintenaw1tsMask  = 0x2
)

// SetSarcocputouchinactiveintenaw1ts int enable of from touch inactive
func (r *RegisterSarcocpuintenaw1tsType) SetSarcocputouchinactiveintenaw1ts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaw1tsFieldSarcocputouchinactiveintenaw1tsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaw1tsFieldSarcocputouchinactiveintenaw1tsMask)
	}
}

const (
	RegisterSarcocpuintenaw1tsFieldSarcocputouchactiveintenaw1tsShift = 2
	RegisterSarcocpuintenaw1tsFieldSarcocputouchactiveintenaw1tsMask  = 0x4
)

// SetSarcocputouchactiveintenaw1ts int enable of touch active
func (r *RegisterSarcocpuintenaw1tsType) SetSarcocputouchactiveintenaw1ts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaw1tsFieldSarcocputouchactiveintenaw1tsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaw1tsFieldSarcocputouchactiveintenaw1tsMask)
	}
}

const (
	RegisterSarcocpuintenaw1tsFieldSarcocpusaradc1intenaw1tsShift = 3
	RegisterSarcocpuintenaw1tsFieldSarcocpusaradc1intenaw1tsMask  = 0x8
)

// SetSarcocpusaradc1intenaw1ts int enable of from saradc1
func (r *RegisterSarcocpuintenaw1tsType) SetSarcocpusaradc1intenaw1ts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaw1tsFieldSarcocpusaradc1intenaw1tsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaw1tsFieldSarcocpusaradc1intenaw1tsMask)
	}
}

const (
	RegisterSarcocpuintenaw1tsFieldSarcocpusaradc2intenaw1tsShift = 4
	RegisterSarcocpuintenaw1tsFieldSarcocpusaradc2intenaw1tsMask  = 0x10
)

// SetSarcocpusaradc2intenaw1ts int enable of from saradc2
func (r *RegisterSarcocpuintenaw1tsType) SetSarcocpusaradc2intenaw1ts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaw1tsFieldSarcocpusaradc2intenaw1tsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaw1tsFieldSarcocpusaradc2intenaw1tsMask)
	}
}

const (
	RegisterSarcocpuintenaw1tsFieldSarcocputsensintenaw1tsShift = 5
	RegisterSarcocpuintenaw1tsFieldSarcocputsensintenaw1tsMask  = 0x20
)

// SetSarcocputsensintenaw1ts int enable of tsens
func (r *RegisterSarcocpuintenaw1tsType) SetSarcocputsensintenaw1ts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaw1tsFieldSarcocputsensintenaw1tsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaw1tsFieldSarcocputsensintenaw1tsMask)
	}
}

const (
	RegisterSarcocpuintenaw1tsFieldSarcocpustartintenaw1tsShift = 6
	RegisterSarcocpuintenaw1tsFieldSarcocpustartintenaw1tsMask  = 0x40
)

// SetSarcocpustartintenaw1ts int enable of start
func (r *RegisterSarcocpuintenaw1tsType) SetSarcocpustartintenaw1ts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaw1tsFieldSarcocpustartintenaw1tsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaw1tsFieldSarcocpustartintenaw1tsMask)
	}
}

const (
	RegisterSarcocpuintenaw1tsFieldSarcocpuswintenaw1tsShift = 7
	RegisterSarcocpuintenaw1tsFieldSarcocpuswintenaw1tsMask  = 0x80
)

// SetSarcocpuswintenaw1ts int enable of software
func (r *RegisterSarcocpuintenaw1tsType) SetSarcocpuswintenaw1ts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaw1tsFieldSarcocpuswintenaw1tsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaw1tsFieldSarcocpuswintenaw1tsMask)
	}
}

const (
	RegisterSarcocpuintenaw1tsFieldSarcocpuswdintenaw1tsShift = 8
	RegisterSarcocpuintenaw1tsFieldSarcocpuswdintenaw1tsMask  = 0x100
)

// SetSarcocpuswdintenaw1ts int enable of super watch dog
func (r *RegisterSarcocpuintenaw1tsType) SetSarcocpuswdintenaw1ts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaw1tsFieldSarcocpuswdintenaw1tsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaw1tsFieldSarcocpuswdintenaw1tsMask)
	}
}

const (
	RegisterSarcocpuintenaw1tsFieldSarcocputouchtimeoutintenaw1tsShift = 9
	RegisterSarcocpuintenaw1tsFieldSarcocputouchtimeoutintenaw1tsMask  = 0x200
)

// SetSarcocputouchtimeoutintenaw1ts int enable of timeout done
func (r *RegisterSarcocpuintenaw1tsType) SetSarcocputouchtimeoutintenaw1ts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaw1tsFieldSarcocputouchtimeoutintenaw1tsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaw1tsFieldSarcocputouchtimeoutintenaw1tsMask)
	}
}

const (
	RegisterSarcocpuintenaw1tsFieldSarcocputouchapproachloopdoneintenaw1tsShift = 10
	RegisterSarcocpuintenaw1tsFieldSarcocputouchapproachloopdoneintenaw1tsMask  = 0x400
)

// SetSarcocputouchapproachloopdoneintenaw1ts int enable of approach loop done
func (r *RegisterSarcocpuintenaw1tsType) SetSarcocputouchapproachloopdoneintenaw1ts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaw1tsFieldSarcocputouchapproachloopdoneintenaw1tsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaw1tsFieldSarcocputouchapproachloopdoneintenaw1tsMask)
	}
}

const (
	RegisterSarcocpuintenaw1tsFieldSarcocputouchscandoneintenaw1tsShift = 11
	RegisterSarcocpuintenaw1tsFieldSarcocputouchscandoneintenaw1tsMask  = 0x800
)

// SetSarcocputouchscandoneintenaw1ts int enable of touch scan done
func (r *RegisterSarcocpuintenaw1tsType) SetSarcocputouchscandoneintenaw1ts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaw1tsFieldSarcocputouchscandoneintenaw1tsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaw1tsFieldSarcocputouchscandoneintenaw1tsMask)
	}
}

// RegisterSarcocpuintenaw1tcType the interrupt enable clear of ulp
type RegisterSarcocpuintenaw1tcType uint32

func (r *RegisterSarcocpuintenaw1tcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarcocpuintenaw1tcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarcocpuintenaw1tcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarcocpuintenaw1tcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarcocpuintenaw1tcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarcocpuintenaw1tcFieldSarcocputouchdoneintenaw1tcShift = 0
	RegisterSarcocpuintenaw1tcFieldSarcocputouchdoneintenaw1tcMask  = 0x1
)

// SetSarcocputouchdoneintenaw1tc Clear int enable of touch done
func (r *RegisterSarcocpuintenaw1tcType) SetSarcocputouchdoneintenaw1tc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaw1tcFieldSarcocputouchdoneintenaw1tcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaw1tcFieldSarcocputouchdoneintenaw1tcMask)
	}
}

const (
	RegisterSarcocpuintenaw1tcFieldSarcocputouchinactiveintenaw1tcShift = 1
	RegisterSarcocpuintenaw1tcFieldSarcocputouchinactiveintenaw1tcMask  = 0x2
)

// SetSarcocputouchinactiveintenaw1tc Clear int enable of from touch inactive
func (r *RegisterSarcocpuintenaw1tcType) SetSarcocputouchinactiveintenaw1tc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaw1tcFieldSarcocputouchinactiveintenaw1tcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaw1tcFieldSarcocputouchinactiveintenaw1tcMask)
	}
}

const (
	RegisterSarcocpuintenaw1tcFieldSarcocputouchactiveintenaw1tcShift = 2
	RegisterSarcocpuintenaw1tcFieldSarcocputouchactiveintenaw1tcMask  = 0x4
)

// SetSarcocputouchactiveintenaw1tc Clear int enable of touch active
func (r *RegisterSarcocpuintenaw1tcType) SetSarcocputouchactiveintenaw1tc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaw1tcFieldSarcocputouchactiveintenaw1tcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaw1tcFieldSarcocputouchactiveintenaw1tcMask)
	}
}

const (
	RegisterSarcocpuintenaw1tcFieldSarcocpusaradc1intenaw1tcShift = 3
	RegisterSarcocpuintenaw1tcFieldSarcocpusaradc1intenaw1tcMask  = 0x8
)

// SetSarcocpusaradc1intenaw1tc Clear int enable of from saradc1
func (r *RegisterSarcocpuintenaw1tcType) SetSarcocpusaradc1intenaw1tc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaw1tcFieldSarcocpusaradc1intenaw1tcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaw1tcFieldSarcocpusaradc1intenaw1tcMask)
	}
}

const (
	RegisterSarcocpuintenaw1tcFieldSarcocpusaradc2intenaw1tcShift = 4
	RegisterSarcocpuintenaw1tcFieldSarcocpusaradc2intenaw1tcMask  = 0x10
)

// SetSarcocpusaradc2intenaw1tc Clear int enable of from saradc2
func (r *RegisterSarcocpuintenaw1tcType) SetSarcocpusaradc2intenaw1tc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaw1tcFieldSarcocpusaradc2intenaw1tcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaw1tcFieldSarcocpusaradc2intenaw1tcMask)
	}
}

const (
	RegisterSarcocpuintenaw1tcFieldSarcocputsensintenaw1tcShift = 5
	RegisterSarcocpuintenaw1tcFieldSarcocputsensintenaw1tcMask  = 0x20
)

// SetSarcocputsensintenaw1tc Clear int enable of tsens
func (r *RegisterSarcocpuintenaw1tcType) SetSarcocputsensintenaw1tc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaw1tcFieldSarcocputsensintenaw1tcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaw1tcFieldSarcocputsensintenaw1tcMask)
	}
}

const (
	RegisterSarcocpuintenaw1tcFieldSarcocpustartintenaw1tcShift = 6
	RegisterSarcocpuintenaw1tcFieldSarcocpustartintenaw1tcMask  = 0x40
)

// SetSarcocpustartintenaw1tc Clear int enable of start
func (r *RegisterSarcocpuintenaw1tcType) SetSarcocpustartintenaw1tc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaw1tcFieldSarcocpustartintenaw1tcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaw1tcFieldSarcocpustartintenaw1tcMask)
	}
}

const (
	RegisterSarcocpuintenaw1tcFieldSarcocpuswintenaw1tcShift = 7
	RegisterSarcocpuintenaw1tcFieldSarcocpuswintenaw1tcMask  = 0x80
)

// SetSarcocpuswintenaw1tc Clear int enable of software
func (r *RegisterSarcocpuintenaw1tcType) SetSarcocpuswintenaw1tc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaw1tcFieldSarcocpuswintenaw1tcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaw1tcFieldSarcocpuswintenaw1tcMask)
	}
}

const (
	RegisterSarcocpuintenaw1tcFieldSarcocpuswdintenaw1tcShift = 8
	RegisterSarcocpuintenaw1tcFieldSarcocpuswdintenaw1tcMask  = 0x100
)

// SetSarcocpuswdintenaw1tc Clear int enable of super watch dog
func (r *RegisterSarcocpuintenaw1tcType) SetSarcocpuswdintenaw1tc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaw1tcFieldSarcocpuswdintenaw1tcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaw1tcFieldSarcocpuswdintenaw1tcMask)
	}
}

const (
	RegisterSarcocpuintenaw1tcFieldSarcocputouchtimeoutintenaw1tcShift = 9
	RegisterSarcocpuintenaw1tcFieldSarcocputouchtimeoutintenaw1tcMask  = 0x200
)

// SetSarcocputouchtimeoutintenaw1tc Clear int enable of timeout done
func (r *RegisterSarcocpuintenaw1tcType) SetSarcocputouchtimeoutintenaw1tc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaw1tcFieldSarcocputouchtimeoutintenaw1tcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaw1tcFieldSarcocputouchtimeoutintenaw1tcMask)
	}
}

const (
	RegisterSarcocpuintenaw1tcFieldSarcocputouchapproachloopdoneintenaw1tcShift = 10
	RegisterSarcocpuintenaw1tcFieldSarcocputouchapproachloopdoneintenaw1tcMask  = 0x400
)

// SetSarcocputouchapproachloopdoneintenaw1tc Clear int enable of approach loop done
func (r *RegisterSarcocpuintenaw1tcType) SetSarcocputouchapproachloopdoneintenaw1tc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaw1tcFieldSarcocputouchapproachloopdoneintenaw1tcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaw1tcFieldSarcocputouchapproachloopdoneintenaw1tcMask)
	}
}

const (
	RegisterSarcocpuintenaw1tcFieldSarcocputouchscandoneintenaw1tcShift = 11
	RegisterSarcocpuintenaw1tcFieldSarcocputouchscandoneintenaw1tcMask  = 0x800
)

// SetSarcocputouchscandoneintenaw1tc Clear int enable of touch scan done
func (r *RegisterSarcocpuintenaw1tcType) SetSarcocputouchscandoneintenaw1tc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarcocpuintenaw1tcFieldSarcocputouchscandoneintenaw1tcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarcocpuintenaw1tcFieldSarcocputouchscandoneintenaw1tcMask)
	}
}

// RegisterSardebugconfType rtc peri debug configure
type RegisterSardebugconfType uint32

func (r *RegisterSardebugconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSardebugconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSardebugconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSardebugconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSardebugconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSardebugconfFieldSardebugbitselShift = 0
	RegisterSardebugconfFieldSardebugbitselMask  = 0x1f
)

// GetSardebugbitsel no public
func (r *RegisterSardebugconfType) GetSardebugbitsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSardebugconfFieldSardebugbitselMask) >> RegisterSardebugconfFieldSardebugbitselShift)
}

// SetSardebugbitsel no public
func (r *RegisterSardebugconfType) SetSardebugbitsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSardebugconfFieldSardebugbitselMask)|(uint32(value)<<RegisterSardebugconfFieldSardebugbitselShift))
}

// RegisterSarsardateType version
type RegisterSarsardateType uint32

func (r *RegisterSarsardateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarsardateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarsardateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarsardateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarsardateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarsardateFieldSardateShift = 0
	RegisterSarsardateFieldSardateMask  = 0xfffffff
)

// GetSardate version
func (r *RegisterSarsardateType) GetSardate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSarsardateFieldSardateMask) >> RegisterSarsardateFieldSardateShift)
}

// SetSardate version
func (r *RegisterSarsardateType) SetSardate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarsardateFieldSardateMask)|(uint32(value)<<RegisterSarsardateFieldSardateShift))
}
